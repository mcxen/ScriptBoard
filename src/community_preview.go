package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

var commRenderMu sync.Mutex

type commPreviewEntry struct {
	loading   bool
	err       string
	light     ui.ImageSource
	dark      ui.ImageSource
	lightPNG  []byte
	darkPNG   []byte
	fromCache bool
}

func commSourceDigest(w community.Widget) string {
	if len(w.SHA256) >= 12 {
		return w.SHA256[:12]
	}
	sum := sha256.Sum256([]byte(w.ID + "|" + w.Version + "|" + fmt.Sprintf("%d", w.UpdatedAt)))
	return hex.EncodeToString(sum[:6])
}

func commBytesDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:6])
}

func sanitizeCacheKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "item"
	}
	return b.String()
}

func (a *app) commCacheDir() string {
	if strings.TrimSpace(a.dataDir) == "" {
		return ""
	}
	dir := filepath.Join(a.dataDir, "community-cache")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *app) readCommCacheIndex() (community.IndexResponse, bool) {
	dir := a.commCacheDir()
	if dir == "" {
		return community.IndexResponse{}, false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return community.IndexResponse{}, false
	}
	var idx community.IndexResponse
	if err := json.Unmarshal(raw, &idx); err != nil {
		return community.IndexResponse{}, false
	}
	return idx, len(idx.Widgets) > 0
}

func (a *app) writeCommCacheIndex(idx community.IndexResponse) {
	dir := a.commCacheDir()
	if dir == "" {
		return
	}
	b, err := json.Marshal(idx)
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "index.json"), b, 0o644)
}

func (a *app) commDetailCachePath(id, digest string) string {
	dir := a.commCacheDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%s.json", sanitizeCacheKey(id), sanitizeCacheKey(digest)))
}

func (a *app) readCommCacheDetail(id, digest string) (community.WidgetDetail, bool) {
	p := a.commDetailCachePath(id, digest)
	if p == "" {
		return community.WidgetDetail{}, false
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return community.WidgetDetail{}, false
	}
	var d community.WidgetDetail
	if err := json.Unmarshal(raw, &d); err != nil || strings.TrimSpace(d.Source) == "" {
		return community.WidgetDetail{}, false
	}
	return d, true
}

func (a *app) writeCommCacheDetail(detail community.WidgetDetail, digest string) {
	p := a.commDetailCachePath(detail.Manifest.ID, digest)
	if p == "" || strings.TrimSpace(detail.Source) == "" {
		return
	}
	b, err := json.Marshal(detail)
	if err != nil {
		return
	}
	_ = os.WriteFile(p, b, 0o644)
}

func (a *app) commPreviewPNGPath(id, digest string, dark bool) string {
	dir := a.commCacheDir()
	if dir == "" {
		return ""
	}
	mode := "light"
	if dark {
		mode = "dark"
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%s-%s.png", sanitizeCacheKey(id), sanitizeCacheKey(digest), mode))
}

func (a *app) readCommCachePreviewPNGs(id, digest string) (light, dark []byte, ok bool) {
	lp := a.commPreviewPNGPath(id, digest, false)
	dp := a.commPreviewPNGPath(id, digest, true)
	if lp == "" || dp == "" {
		return nil, nil, false
	}
	lb, errL := os.ReadFile(lp)
	db, errD := os.ReadFile(dp)
	if errL != nil || errD != nil || len(lb) < 32 || len(db) < 32 {
		return nil, nil, false
	}
	return lb, db, true
}

func (a *app) writeCommCachePreviewPNGs(id, digest string, light, dark []byte) {
	if lp := a.commPreviewPNGPath(id, digest, false); lp != "" && len(light) > 0 {
		_ = os.WriteFile(lp, light, 0o644)
	}
	if dp := a.commPreviewPNGPath(id, digest, true); dp != "" && len(dark) > 0 {
		_ = os.WriteFile(dp, dark, 0o644)
	}
}

func decodePNGImage(raw []byte) ui.ImageSource {
	if len(raw) == 0 {
		return nil
	}
	img, err := ui.DecodeImage(raw)
	if err != nil {
		return nil
	}
	return img
}

// renderSandboxWidgetPNGs autonomously renders both Light and Dark 2x Retina
// previews directly from widget source (.js or .bar) with zero external images.
func (a *app) renderSandboxWidgetPNGs(kind, name, src string, live bool) (lightPNG, darkPNG []byte, err error) {
	if kind == "bar" || bar.IsBarSource(src) {
		return a.renderBarSandboxPNGs(src, live)
	}
	return a.renderJSSandboxPNGs(name, src, live)
}

func (a *app) renderBarSandboxPNGs(src string, live bool) ([]byte, []byte, error) {
	sp, err := bar.Parse(src)
	if err != nil {
		return nil, nil, err
	}
	tmpDir, err := os.MkdirTemp("", "sb-comm-bar-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(tmpDir)

	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: tmpDir,
		Offline: !live || a.set.Offline,
		Theme:   "light",
	})
	if err != nil {
		return nil, nil, err
	}
	defer inst.Close()

	wait := 1200 * time.Millisecond
	if live && !a.set.Offline {
		wait = 3500 * time.Millisecond
	}
	inst.WaitIdle(wait)

	inst.SetAppearance("light", false)
	lightSnap := inst.Snapshot()
	lightRes, err := barui.RenderPreview(lightSnap, barui.PreviewOptions{
		Dark:        false,
		Width:       300,
		Scale:       2,
		Material:    sp.Material,
		LoadingText: tr("加载中…"),
		IconLookup:  icon,
	})
	if err != nil {
		return nil, nil, err
	}

	inst.SetAppearance("dark", false)
	darkSnap := inst.Snapshot()
	darkRes, err := barui.RenderPreview(darkSnap, barui.PreviewOptions{
		Dark:        true,
		Width:       300,
		Scale:       2,
		Material:    sp.Material,
		LoadingText: tr("加载中…"),
		IconLookup:  icon,
	})
	if err != nil {
		return nil, nil, err
	}
	return lightRes.PNG, darkRes.PNG, nil
}

func (a *app) fetchSandboxSources(ctx context.Context, meta engine.Meta) map[string]json.RawMessage {
	if len(meta.Sources) == 0 || a.client == nil {
		return engine.Offline(meta.Sources)
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	vars := engine.ResolveVars(meta.Vars, nil)
	reqs := make(map[string]engine.Request, len(meta.Sources))
	for name, src := range meta.Sources {
		reqs[name] = src.Request(now, vars)
	}
	out, _ := engine.FetchRequests(ctx, a.client, reqs, now, engine.FetchOptions{
		TTL:  sourceTTL,
		Lang: curLang(),
	})
	return out
}

func newSandboxApp(nowFn func() time.Time, offline bool) *app {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &app{
		now:           nowFn,
		runs:          map[string]*runState{},
		metas:         map[string]metaEntry{},
		dims:          map[string][]int{},
		styles:        map[string]string{},
		quick:         map[string]*float64{},
		refreshing:    map[string]bool{},
		refreshStates: map[string]refreshState{},
		sels:          map[string]*int{},
		forced:        map[string]bool{},
		bentoViews:    map[string]*bentoViewState{},
		cardSize:      1,
		set: store.Settings{
			CardScale:         1,
			Offline:           offline,
			NetworkViewSeeded: true,
			ActiveHomeView:    homeViewOverviewID,
			HomeViews: []store.HomeView{
				{ID: homeViewOverviewID, Name: tr("总览"), All: true, Builtin: true, SizeMode: 1},
			},
		},
	}
}

func (a *app) renderJSSandboxPNGs(name, src string, live bool) ([]byte, []byte, error) {
	lang := curLang()
	s, err := engine.CompileLang(name, src, lang)
	if err != nil {
		return nil, nil, err
	}
	meta := s.Meta
	if name == "" {
		name = meta.Name
	}
	if name == "" {
		name = "Widget"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	// Use engine.Offline cleanly by default so untrusted catalog cards never make
	// unauthorized requests when auto-rendering local thumbnails.
	off := engine.Offline(meta.Sources)
	if live && !a.set.Offline {
		off = a.fetchSandboxSources(ctx, meta)
	}

	sc := store.Script{
		ID:     "preview-sandbox",
		Name:   name,
		Source: src,
		Home:   true,
	}

	renderOne := func(dark bool) ([]byte, error) {
		themeStr := "light"
		if dark {
			themeStr = "dark"
		}
		scratch := newSandboxApp(time.Now, true)
		_, vals := scratch.viewOf(sc.ID, meta.Dims)
		_, tzOff := time.Now().Zone()
		res, runErr := s.Run(ctx, engine.Input{
			Sources:  off,
			Now:      time.Now(),
			TZOffset: tzOff,
			Lang:     lang,
			Theme:    themeStr,
			View:     vals,
		})
		if runErr != nil {
			return nil, runErr
		}

		// Match the script's natural footprint (Bento/wide vs standard Medium card).
		cardW, cardH := float32(316), float32(216)
		span := 4
		if strings.EqualFold(meta.DefaultSize, "large") || strings.EqualFold(meta.DefaultSize, "wide") || isBento(res.Chart) {
			cardW, cardH = 440, 232
			span = 6
		}
		if res.Chart != nil && res.Chart.Type == "calendar" {
			cardW, cardH = 316, 240
		}
		if res.Chart != nil && res.Chart.Type == "progress" {
			cardH = 220
		}
		stageW := int(cardW) + 32
		stageH := int(cardH) + 32

		metaKey := lang + "\x00" + sc.ID + "\x00" + sc.Source
		scratch.metas[metaKey] = metaEntry{meta: meta}
		runKey := scratch.runKeyOf(sc.ID, sc, meta, vals)
		scratch.runs[runKey] = &runState{res: res}

		stageBG := ui.Hex("#EAEFF6")
		if dark {
			stageBG = ui.Hex("#0B0E14")
		}
		box := store.CardBox{Span: span, Height: cardH}

		commRenderMu.Lock()
		defer commRenderMu.Unlock()

		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(brandDefault.Theme(dark))
			ui.Column(c).Fill().Background(stageBG).Padding(16).Center().Children(func() {
				scratch.card(c, sc, box, span, cardW)
			})
		}, stageW, stageH)
		tt.SetDark(dark)
		tt.SetScale(2)
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		if img == nil {
			return nil, fmt.Errorf("failed to encode preview image")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}

	lightPNG, err := renderOne(false)
	if err != nil {
		return nil, nil, err
	}
	darkPNG, err := renderOne(true)
	if err != nil {
		return nil, nil, err
	}
	return lightPNG, darkPNG, nil
}

// ensureCommunityPreview fetches (or loads from local disk cache) the widget's
// source code, renders Light & Dark PNG previews locally if not cached yet, and
// stores them in memory + disk cache under <dataDir>/community-cache/.
func (a *app) ensureCommunityPreview(w community.Widget) *commPreviewEntry {
	if w.ID == "" {
		return nil
	}
	if a.comm.previews == nil {
		a.comm.previews = map[string]*commPreviewEntry{}
	}
	digest := commSourceDigest(w)
	key := w.ID + "@" + digest
	if e, ok := a.comm.previews[key]; ok {
		return e
	}

	e := &commPreviewEntry{loading: true}
	a.comm.previews[key] = e

	// Fast path: already rendered and cached on disk.
	if lb, db, ok := a.readCommCachePreviewPNGs(w.ID, digest); ok {
		e.lightPNG = lb
		e.darkPNG = db
		e.light = decodePNGImage(lb)
		e.dark = decodePNGImage(db)
		if e.light != nil || e.dark != nil {
			e.loading = false
			e.fromCache = true
			return e
		}
	}

	if a.communityOfflineBlocked() {
		e.loading = false
		return e
	}

	cl := a.communityClient()
	run := func() {
		var detail community.WidgetDetail
		cached, ok := a.readCommCacheDetail(w.ID, digest)
		if ok {
			detail = cached
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			fetched, err := cl.Get(ctx, w.ID)
			if err != nil {
				// Optional fallback: if widget provides pre-rendered remote preview URL.
				if w.PreviewURL != "" {
					if rawL, errL := cl.FetchBytes(ctx, w.PreviewURL); errL == nil && len(rawL) > 32 {
						var rawD []byte
						if w.PreviewDarkURL != "" {
							rawD, _ = cl.FetchBytes(ctx, w.PreviewDarkURL)
						}
						if len(rawD) == 0 {
							rawD = rawL
						}
						a.writeCommCachePreviewPNGs(w.ID, digest, rawL, rawD)
						a.post(func() {
							e.loading = false
							e.lightPNG = rawL
							e.darkPNG = rawD
							e.light = decodePNGImage(rawL)
							e.dark = decodePNGImage(rawD)
						})
						return
					}
				}
				a.post(func() {
					e.loading = false
					e.err = err.Error()
				})
				return
			}
			detail = fetched
			a.writeCommCacheDetail(detail, digest)
		}

		// Autonomously render Light + Dark thumbnails locally and save to disk cache.
		lb, db, err := a.renderSandboxWidgetPNGs(w.Kind, w.Name, detail.Source, false)
		if err != nil {
			// Fallback to uploaded preview PNG if local render fails.
			if w.PreviewURL != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				if rawL, errL := cl.FetchBytes(ctx, w.PreviewURL); errL == nil && len(rawL) > 32 {
					rawD := rawL
					if w.PreviewDarkURL != "" {
						if d2, errD := cl.FetchBytes(ctx, w.PreviewDarkURL); errD == nil && len(d2) > 32 {
							rawD = d2
						}
					}
					lb, db, err = rawL, rawD, nil
				}
			}
		}
		if err != nil {
			a.post(func() {
				e.loading = false
				e.err = err.Error()
			})
			return
		}
		a.writeCommCachePreviewPNGs(w.ID, digest, lb, db)
		a.post(func() {
			e.loading = false
			e.lightPNG = lb
			e.darkPNG = db
			e.light = decodePNGImage(lb)
			e.dark = decodePNGImage(db)
		})
	}

	if a.win == nil {
		run()
		return e
	}
	go func() {
		a.acquireCommRenderSlot()
		defer a.releaseCommRenderSlot()
		run()
	}()
	return e
}

var commWorkerSlots = make(chan struct{}, 2)

func (a *app) acquireCommRenderSlot() { commWorkerSlots <- struct{}{} }
func (a *app) releaseCommRenderSlot() { <-commWorkerSlots }

// closeCommunitySandbox shuts down any live sandboxed .bar instance on detail exit.
func (a *app) closeCommunitySandbox() {
	if a.comm.sandboxBarInst != nil {
		a.comm.sandboxBarInst.Close()
		a.comm.sandboxBarInst = nil
	}
	if a.comm.sandboxTmpDir != "" {
		_ = os.RemoveAll(a.comm.sandboxTmpDir)
		a.comm.sandboxTmpDir = ""
	}
	a.comm.sandboxKey = ""
	a.comm.sandboxJSScript = nil
	a.comm.sandboxJSRes = engine.Result{}
	a.comm.sandboxJSErr = ""
	a.comm.sandboxJSLoading = false
}

// ensureDetailSandbox boots an isolated local preview instance for /community/{id}
// so users can interact with .bar / .js components live BEFORE installing.
func (a *app) ensureDetailSandbox(detail community.WidgetDetail) {
	liveStr := "offline"
	if a.comm.detailLiveNet {
		liveStr = "live"
	}
	key := detail.Manifest.ID + "|" + commBytesDigest([]byte(detail.Source)) + "|" + liveStr
	if a.comm.sandboxKey == key && (a.comm.sandboxBarInst != nil || a.comm.sandboxJSScript != nil || a.comm.sandboxJSLoading || a.comm.sandboxJSErr != "") {
		return
	}
	a.closeCommunitySandbox()
	a.comm.sandboxKey = key

	if detail.Manifest.Kind == "bar" || bar.IsBarSource(detail.Source) {
		sp, err := bar.Parse(detail.Source)
		if err != nil {
			a.comm.sandboxJSErr = err.Error()
			return
		}
		tmpDir, err := os.MkdirTemp("", "sb-detail-bar-*")
		if err != nil {
			a.comm.sandboxJSErr = err.Error()
			return
		}
		inst, err := bar.NewInstance(sp, bar.Options{
			DataDir: tmpDir,
			Offline: !a.comm.detailLiveNet || a.set.Offline,
			Theme:   "light",
			OnUpdate: func(bar.Snapshot) {
				a.post(func() {})
			},
			OnCopyText: func(text string) {
				copyText(text)
				a.post(func() {
					a.pushToast(tr("已复制"), "", "success", "", nil)
				})
			},
		})
		if err != nil {
			_ = os.RemoveAll(tmpDir)
			a.comm.sandboxJSErr = err.Error()
			return
		}
		a.comm.sandboxTmpDir = tmpDir
		a.comm.sandboxBarInst = inst
		a.comm.sandboxBarSpec = sp
		if a.win == nil {
			inst.WaitIdle(1500 * time.Millisecond)
		}
		return
	}

	s, err := engine.CompileLang(detail.Manifest.Name, detail.Source, curLang())
	if err != nil {
		a.comm.sandboxJSErr = err.Error()
		return
	}
	a.comm.sandboxJSScript = s
	a.runCommunityJSSandbox()
}

func (a *app) runCommunityJSSandbox() {
	s := a.comm.sandboxJSScript
	if s == nil {
		return
	}
	live := a.comm.detailLiveNet && !a.set.Offline
	a.comm.sandboxJSLoading = true
	a.comm.sandboxJSErr = ""
	key := a.comm.sandboxKey
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		var sources map[string]json.RawMessage
		if live && len(s.Meta.Sources) > 0 {
			sources = a.fetchSandboxSources(ctx, s.Meta)
		} else {
			sources = engine.Offline(s.Meta.Sources)
		}
		themeName := "light"
		if curThemeMode() == themeDark {
			themeName = "dark"
		}
		_, tzOff := a.now().Zone()
		res, err := s.Run(ctx, engine.Input{
			Sources:  sources,
			Now:      a.now(),
			TZOffset: tzOff,
			Lang:     curLang(),
			Theme:    themeName,
		})
		a.post(func() {
			if a.comm.sandboxKey != key {
				return
			}
			a.comm.sandboxJSLoading = false
			if err != nil {
				a.comm.sandboxJSErr = err.Error()
				return
			}
			a.comm.sandboxJSRes = res
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

// capturePublishPreviews renders Light + Dark PNGs directly from the source
// currently in the publish form, without touching any files or installed state.
func (a *app) capturePublishPreviews() {
	src := strings.TrimSpace(a.comm.pubSource)
	if src == "" {
		a.pushToast(tr("请先填写组件源码"), "", "error", "", nil)
		return
	}
	kind := "js"
	if a.comm.pubKindIdx == 1 || bar.IsBarSource(src) {
		kind = "bar"
	}
	name := strings.TrimSpace(a.comm.pubName)
	if name == "" {
		name = "Preview"
	}
	a.comm.pubCapBusy = true
	run := func() {
		lb, db, err := a.renderSandboxWidgetPNGs(kind, name, src, false)
		a.post(func() {
			a.comm.pubCapBusy = false
			if err != nil {
				a.pushToast(tr("截图失败：")+err.Error(), "", "error", "", nil)
				return
			}
			a.comm.pubPreviewLightPNG = lb
			a.comm.pubPreviewDarkPNG = db
			a.comm.pubPreviewLightImg = decodePNGImage(lb)
			a.comm.pubPreviewDarkImg = decodePNGImage(db)
			a.comm.pubAttachPreview = true
			a.pushToast(tr("已截取浅色与深色预览图"), "", "success", "", nil)
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}
