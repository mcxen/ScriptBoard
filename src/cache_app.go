package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

// sourceTTL is how long a response counts as fresh: opening a card again
// within it does not ask the network again. The refresh button always asks.
const sourceTTL = 60 * time.Second

// defaultHistory is how many past responses a script gets when it asks for the
// history of a source without saying how many.
const defaultHistory = 120

// cacheAdapter lets the engine use the on-disk cache.
type cacheAdapter struct{ s *cache.Store }

func (c cacheAdapter) Get(url string) (engine.CachedBody, bool) {
	e, ok := c.s.Get(url)
	return engine.CachedBody{At: e.At, Body: e.Body}, ok
}

func (c cacheAdapter) Put(url string, body []byte, at time.Time) { _ = c.s.Put(url, body, at) }

func (c cacheAdapter) History(url string, limit int) []engine.CachedBody {
	es := c.s.History(url, limit)
	out := make([]engine.CachedBody, len(es))
	for i, e := range es {
		out[i] = engine.CachedBody{At: e.At, Body: e.Body}
	}
	return out
}

// historyWanted is the sources a script wants the history of, and how many
// responses of each.
func historyWanted(m engine.Meta) ([]string, int) {
	names := append([]string(nil), m.History...)
	if m.Live != nil {
		// A live source's history is what its line is drawn from.
		for _, name := range m.Live.Sources {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	if len(names) == 0 {
		return nil, 0
	}
	n := m.HistoryLimit
	if n <= 0 {
		n = defaultHistory
	}
	return names, min(n, cache.MaxHistoryEntries)
}

// dataTimes says how old the data of a run is: when it was fetched, and
// whether the run had to fall back entirely to stale cached responses because
// the network requests did not work (or the app is offline).
func dataTimes(info map[string]engine.SourceInfo) (at int64, stale bool) {
	var freshAt, staleAt int64
	hasFresh, hasStale := false, false
	for _, in := range info {
		if in.At <= 0 {
			continue
		}
		if in.Stale {
			hasStale = true
			if staleAt == 0 || in.At < staleAt {
				staleAt = in.At
			}
		} else {
			hasFresh = true
			if freshAt == 0 || in.At < freshAt {
				freshAt = in.At
			}
		}
	}
	if hasFresh {
		return freshAt, false
	}
	if hasStale {
		return staleAt, true
	}
	return 0, false
}

// resultKey names the saved result of a run: the card and its dimensions, the
// language and the script, so that a changed script never shows an old result.
func resultKey(sc store.Script, run, lang string) string {
	h := sha1.Sum([]byte(run + "\x00" + lang + "\x00" + sc.Source))
	return hex.EncodeToString(h[:])
}

// savedResult is the result a run last gave, kept on disk so that a card shows
// something at once when the app opens, before the network answers. Only
// scripts that read the network keep one: the others are quick, and the values
// they show can change under the user's hand.
func (a *app) savedResult(sc store.Script, run string, m engine.Meta) (engine.Result, bool) {
	if a.cache == nil || (len(m.Sources) == 0 && m.NetProbe == nil) || strings.HasPrefix(run, draftKey) {
		return engine.Result{}, false
	}
	data, at, ok := a.cache.GetResultOf(sc.ID, resultKey(sc, run, curLang()))
	if !ok {
		return engine.Result{}, false
	}
	var res engine.Result
	if json.Unmarshal(data, &res) != nil || !hasResult(res) {
		return engine.Result{}, false
	}
	if res.DataAt == 0 {
		res.DataAt = at.UnixMilli()
	}
	return res, true
}

// saveResult keeps a result that worked.
func (a *app) saveResult(sc store.Script, run string, m engine.Meta, res engine.Result) {
	if a.cache == nil || (len(m.Sources) == 0 && m.NetProbe == nil) || strings.HasPrefix(run, draftKey) || !hasResult(res) {
		return
	}
	if data, err := json.Marshal(res); err == nil {
		_ = a.cache.PutResultOf(sc.ID, resultKey(sc, run, curLang()), data, a.now())
	}
}

func formatBytes(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}

func dirBytes(dir string) int64 {
	if strings.TrimSpace(dir) == "" {
		return 0
	}
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

type cacheBreakdown struct {
	scriptBytes    int64
	communityBytes int64
	mediaBytes     int64
	feedBytes      int64
	totalBytes     int64
}

func (a *app) mediaCacheSize() int64 {
	var total int64
	if dir := a.barImageCacheDir(); dir != "" {
		total += dirBytes(dir)
	}
	if a.dataDir != "" {
		barsDir := filepath.Join(a.dataDir, "bars")
		if entries, err := os.ReadDir(barsDir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					total += dirBytes(filepath.Join(barsDir, e.Name(), "media-cache"))
				}
			}
		}
	}
	return total
}

func (a *app) feedHistorySize() int64 {
	if a.dataDir == "" {
		return 0
	}
	return dirBytes(filepath.Join(a.dataDir, "feeds"))
}

func (a *app) cacheStats() cacheBreakdown {
	var cb cacheBreakdown
	if a.cache != nil {
		cb.scriptBytes = a.cache.Size()
	}
	cb.communityBytes = a.communityCacheSize()
	cb.mediaBytes = a.mediaCacheSize()
	cb.feedBytes = a.feedHistorySize()
	cb.totalBytes = cb.scriptBytes + cb.communityBytes + cb.mediaBytes + cb.feedBytes
	return cb
}

// cacheSize says how much the cache takes in total, for the settings.
func (a *app) cacheSize() string {
	return formatBytes(a.cacheStats().totalBytes)
}

func (a *app) clearScriptCache() error {
	var err error
	if a.cache != nil {
		err = a.cache.Clear()
	}
	a.clearBitmapCache()
	a.forgetNetProbe()
	a.invalidateAll()
	return err
}

func (a *app) clearMediaCache() error {
	var firstErr error
	if dir := a.barImageCacheDir(); dir != "" {
		if err := os.RemoveAll(dir); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if a.dataDir != "" {
		barsDir := filepath.Join(a.dataDir, "bars")
		if entries, err := os.ReadDir(barsDir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					if err := os.RemoveAll(filepath.Join(barsDir, e.Name(), "media-cache")); err != nil && firstErr == nil {
						firstErr = err
					}
				}
			}
		}
	}
	barui.ClearImageCache()
	a.bumpBar()
	return firstErr
}

func (a *app) clearFeedHistory() error {
	if a.samples == nil || a.store == nil {
		return nil
	}
	var firstErr error
	for _, src := range a.store.Feeds() {
		if err := a.samples.Reset(src.ID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	a.invalidateAll()
	return firstErr
}

// clearCache forgets every saved response, history, result, community cache,
// and media cache.
func (a *app) clearCache() error {
	var firstErr error
	if err := a.clearScriptCache(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := a.clearCommunityCache(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := a.clearMediaCache(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

// componentCacheSize reports bytes of cache (results, blobs, media-cache) held
// on disk for a single component.
func (a *app) componentCacheSize(sc store.Script) int64 {
	var total int64
	if a.cache != nil {
		total += a.cache.OwnerSize(sc.ID)
	}
	if sc.IsBar() && a.dataDir != "" {
		total += dirBytes(filepath.Join(bar.ComponentDataDir(a.dataDir, sc.ID), "media-cache"))
	}
	return total
}

// clearComponentCache drops cached results, image blobs, and media cache for
// one component without touching its user settings or persistent KV storage.
func (a *app) clearComponentCache(sc store.Script) error {
	var firstErr error
	if a.cache != nil {
		if err := a.cache.ForgetOwner(sc.ID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	a.forgetBitmapsForOwner(sc.ID)
	if sc.IsBar() && a.dataDir != "" {
		mc := filepath.Join(bar.ComponentDataDir(a.dataDir, sc.ID), "media-cache")
		if err := os.RemoveAll(mc); err != nil && firstErr == nil {
			firstErr = err
		}
		barui.ClearImageCache()
		a.bumpBarFor(sc.ID)
	}
	a.invalidate(sc.ID)
	return firstErr
}

// runCacheMaintenance enforces TTL and byte budgets across all auxiliary cache
// folders (community-cache, bar-images, per-bar media-cache & videos, fabric-out,
// and feed histories).
func (a *app) runCacheMaintenance() {
	a.pruneCommunityCache(commCacheMaxBytes, commCacheMaxAge)
	if dir := a.barImageCacheDir(); dir != "" {
		barui.PruneDiskCache(dir, 120, 64<<20, 7*24*time.Hour)
	}
	if a.dataDir != "" {
		barsDir := filepath.Join(a.dataDir, "bars")
		if entries, err := os.ReadDir(barsDir); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				mc := filepath.Join(barsDir, e.Name(), "media-cache")
				barui.PruneDiskCache(mc, 80, 32<<20, 7*24*time.Hour)
				barui.PruneAuthVideoCache(filepath.Join(mc, "videos"))
			}
		}
		fabric.PruneOutputDir(a.dataDir)
	}
	a.pruneFeeds()
}

func (a *app) cacheMaintenanceLoop() {
	time.Sleep(10 * time.Second)
	if !a.isPaused() {
		a.runCacheMaintenance()
	}
	for range time.Tick(6 * time.Hour) {
		if a.isPaused() {
			continue
		}
		a.runCacheMaintenance()
	}
}

// ageText says how long ago ms was, for the chip of a card that shows old data.
func ageText(ms int64, now time.Time) string {
	d := now.Sub(time.UnixMilli(ms))
	switch {
	case ms == 0:
		return ""
	case d < time.Minute:
		return tr("刚刚")
	case d < time.Hour:
		return fmt.Sprintf(tr("%d 分钟前"), int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf(tr("%d 小时前"), int(d.Hours()))
	}
	return fmt.Sprintf(tr("%d 天前"), int(d.Hours()/24))
}

// freshness says under a card's headline that what it shows is not from a
// request made just now: saved from an earlier run, or standing in for a
// request that failed or was not made offline.
func (a *app) freshness(st *runState, size int) {
	p := pal()
	if st.res.Stale || (st.old && !st.updating) {
		if age := ageText(st.res.DataAt, a.now()); age != "" {
			ui.Textf(tr("缓存 · %s"), age).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.NoWrap(true))
		}
	}
}
