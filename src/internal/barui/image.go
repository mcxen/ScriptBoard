package barui

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

const (
	barImageMaxBytes        = 6 << 20 // 6 MiB max download per remote image
	barImageCacheLimit      = 64      // max decoded images in RAM LRU
	barImageCacheMaxBytes   = 24 << 20 // 24 MiB max decoded pixel memory in RAM LRU
	barImageDiskMaxFiles    = 120     // max cached files on disk
	barImageDiskTTL         = 7 * 24 * time.Hour
	barImageTimeout         = 10 * time.Second
	barImageFailBackoff     = 30 * time.Second
	barImageMaxConcurrent   = 4 // max simultaneous network/disk decode workers
	barImageMaxSide         = 640
	barImageSyncDataMaxLen  = 24 * 1024 // larger data URLs decode asynchronously off UI thread
	barImageDefaultUA       = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
)

type cachedBarImage struct {
	src   ui.ImageSource
	bytes int64
}

type imgWaiter struct {
	alive atomic.Bool
	fn    func(ui.ImageSource)
}

type imgInFlightEntry struct {
	waiters []*imgWaiter
	cancel  context.CancelFunc
}

var (
	errOfflineCacheMiss = errors.New("offline cache miss")

	imgCacheMu     sync.Mutex
	imgCache       = map[string]cachedBarImage{}
	imgCacheOrder  []string // oldest at index 0, most-recently-used at end
	imgCacheBytes  int64
	imgInFlight    = map[string]*imgInFlightEntry{}
	imgFailedAt    = map[string]time.Time{}
	imgDiskWrites  int
	imgFetchSem    = make(chan struct{}, barImageMaxConcurrent)

	defaultImageTransport = &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   6 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
	}
	defaultImageClient = &http.Client{
		Transport: defaultImageTransport,
		Timeout:   barImageTimeout,
	}
)

// ClearImageCache resets the in-memory decoded image cache (primarily for tests).
func ClearImageCache() {
	imgCacheMu.Lock()
	defer imgCacheMu.Unlock()
	imgCache = map[string]cachedBarImage{}
	imgCacheOrder = nil
	imgCacheBytes = 0
	imgFailedAt = map[string]time.Time{}
}

func isRemoteImageURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func imageRequestReferer(rawURL string, props map[string]any) string {
	if ref, ok := PropString(props, "referer"); ok && strings.TrimSpace(ref) != "" {
		return strings.TrimSpace(ref)
	}
	if props != nil {
		if hm, ok := props["headers"].(map[string]any); ok {
			for k, v := range hm {
				if strings.EqualFold(k, "referer") {
					if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
						return strings.TrimSpace(s)
					}
				}
			}
		}
	}
	// Douban CDN images reject requests without a Douban Referer (HTTP 418).
	if u, err := url.Parse(rawURL); err == nil {
		host := strings.ToLower(u.Hostname())
		if host == "doubanio.com" || strings.HasSuffix(host, ".doubanio.com") {
			return "https://movie.douban.com/"
		}
	}
	return ""
}

func imageRequestHeaders(props map[string]any) map[string]string {
	if props == nil {
		return nil
	}
	hm, ok := props["headers"].(map[string]any)
	if !ok || len(hm) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range hm {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		lk := strings.ToLower(k)
		if lk == "host" || lk == "content-length" || lk == "cookie" || lk == "authorization" {
			continue
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out[k] = strings.TrimSpace(s)
		}
	}
	return out
}

func imageCacheKey(rawURL, referer string, maxSide int) string {
	return rawURL + "\x00" + referer + "\x00" + strconv.Itoa(maxSide)
}

func estimateImageBytes(src ui.ImageSource) int64 {
	if src == nil {
		return 0
	}
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return 16 * 1024
	}
	return int64(w) * int64(h) * 4
}

func promoteImageCacheLocked(key string) {
	n := len(imgCacheOrder)
	if n > 0 && imgCacheOrder[n-1] == key {
		return
	}
	for i := n - 2; i >= 0; i-- {
		if imgCacheOrder[i] == key {
			copy(imgCacheOrder[i:], imgCacheOrder[i+1:])
			imgCacheOrder[n-1] = key
			return
		}
	}
	imgCacheOrder = append(imgCacheOrder, key)
}

func putImageCacheLocked(key string, src ui.ImageSource) {
	if src == nil {
		return
	}
	sz := estimateImageBytes(src)
	if old, exists := imgCache[key]; exists {
		imgCacheBytes -= old.bytes
	}
	imgCache[key] = cachedBarImage{src: src, bytes: sz}
	imgCacheBytes += sz
	promoteImageCacheLocked(key)

	for len(imgCacheOrder) > 1 && (len(imgCacheOrder) > barImageCacheLimit || imgCacheBytes > barImageCacheMaxBytes) {
		evict := imgCacheOrder[0]
		imgCacheOrder = imgCacheOrder[1:]
		if entry, ok := imgCache[evict]; ok {
			imgCacheBytes -= entry.bytes
			delete(imgCache, evict)
		}
	}
}

func lookupImageCache(key string) (ui.ImageSource, bool) {
	imgCacheMu.Lock()
	defer imgCacheMu.Unlock()
	if cached, ok := imgCache[key]; ok {
		promoteImageCacheLocked(key)
		return cached.src, true
	}
	return nil, false
}

func decodeBarImageBytes(raw []byte, maxSide int) (ui.ImageSource, error) {
	if maxSide <= 0 {
		maxSide = barImageMaxSide
	}
	if bm, err := ui.DecodeBitmapScaled(raw, maxSide); err == nil {
		return bm, nil
	}
	return ui.DecodeImage(raw)
}

func decodeDataURLBytes(src string) []byte {
	if !strings.HasPrefix(src, "data:image/") {
		return nil
	}
	idx := strings.Index(src, ";base64,")
	if idx < 0 {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(src[idx+8:])
	if err != nil || len(raw) == 0 {
		return nil
	}
	return raw
}

func decodeDataURLImageSync(src string, maxSide int) ui.ImageSource {
	key := imageCacheKey(src, "", maxSide)
	if cached, ok := lookupImageCache(key); ok {
		return cached
	}
	raw := decodeDataURLBytes(src)
	if len(raw) == 0 {
		return nil
	}
	decoded, err := decodeBarImageBytes(raw, maxSide)
	if err != nil {
		return nil
	}
	imgCacheMu.Lock()
	putImageCacheLocked(key, decoded)
	imgCacheMu.Unlock()
	return decoded
}

func diskCachePath(cacheDir, rawURL, referer string) string {
	if strings.TrimSpace(cacheDir) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(rawURL + "\x00" + referer))
	return filepath.Join(cacheDir, hex.EncodeToString(sum[:16])+".img")
}

func readDiskCache(cacheDir, rawURL, referer string, allowExpired bool) []byte {
	p := diskCachePath(cacheDir, rawURL, referer)
	if p == "" {
		return nil
	}
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() || fi.Size() <= 0 || fi.Size() > barImageMaxBytes {
		return nil
	}
	if !allowExpired && time.Since(fi.ModTime()) > barImageDiskTTL {
		return nil
	}
	raw, err := os.ReadFile(p)
	if err != nil || len(raw) == 0 {
		return nil
	}
	return raw
}

func writeDiskCache(cacheDir, rawURL, referer string, raw []byte) {
	p := diskCachePath(cacheDir, rawURL, referer)
	if p == "" || len(raw) == 0 || len(raw) > barImageMaxBytes {
		return
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return
	}
	f, err := os.CreateTemp(cacheDir, ".bar-img-*.tmp")
	if err != nil {
		return
	}
	tmp := f.Name()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return
	}

	imgCacheMu.Lock()
	imgDiskWrites++
	shouldPrune := imgDiskWrites%20 == 0
	imgCacheMu.Unlock()
	if shouldPrune {
		pruneDiskCache(cacheDir)
	}
}

func pruneDiskCache(cacheDir string) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil || len(entries) <= barImageDiskMaxFiles {
		return
	}
	type item struct {
		path string
		mod  time.Time
	}
	var items []item
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".img") {
			continue
		}
		if fi, err := e.Info(); err == nil {
			items = append(items, item{
				path: filepath.Join(cacheDir, e.Name()),
				mod:  fi.ModTime(),
			})
		}
	}
	if len(items) <= barImageDiskMaxFiles {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.Before(items[j].mod) })
	for i := 0; i < len(items)-barImageDiskMaxFiles; i++ {
		_ = os.Remove(items[i].path)
	}
}

type httpError struct{ status int }

func (e *httpError) Error() string { return http.StatusText(e.status) }

func fetchRemoteBarImageBytes(ctx context.Context, client *http.Client, rawURL, referer string, extra map[string]string) ([]byte, error) {
	if client == nil {
		client = defaultImageClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", barImageDefaultUA)
	req.Header.Set("Accept", "image/webp,image/png,image/jpeg,image/gif,*/*;q=0.8")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &httpError{status: resp.StatusCode}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, barImageMaxBytes+1))
	if err != nil || len(raw) == 0 || len(raw) > barImageMaxBytes {
		return nil, io.ErrUnexpectedEOF
	}
	return raw, nil
}

func loadRemoteOrDiskBarImage(ctx context.Context, client *http.Client, cacheDir, rawURL, referer string, extra map[string]string, maxSide int, offline bool) (ui.ImageSource, error) {
	// 1. Fresh disk cache hit (works offline too, zero network cost).
	if raw := readDiskCache(cacheDir, rawURL, referer, offline); len(raw) > 0 {
		if decoded, err := decodeBarImageBytes(raw, maxSide); err == nil {
			return decoded, nil
		}
	}
	if offline {
		return nil, errOfflineCacheMiss
	}
	// 2. Network fetch + persist raw bytes to disk cache + scaled decode.
	raw, err := fetchRemoteBarImageBytes(ctx, client, rawURL, referer, extra)
	if err != nil {
		// Fall back to expired disk cache if network fails.
		if stale := readDiskCache(cacheDir, rawURL, referer, true); len(stale) > 0 {
			if decoded, derr := decodeBarImageBytes(stale, maxSide); derr == nil {
				return decoded, nil
			}
		}
		return nil, err
	}
	decoded, err := decodeBarImageBytes(raw, maxSide)
	if err != nil {
		return nil, err
	}
	writeDiskCache(cacheDir, rawURL, referer, raw)
	return decoded, nil
}

func cancelImageWaiter(key string, w *imgWaiter) {
	if w == nil {
		return
	}
	w.alive.Store(false)
	imgCacheMu.Lock()
	entry, pending := imgInFlight[key]
	if !pending {
		imgCacheMu.Unlock()
		return
	}
	anyAlive := false
	for _, existing := range entry.waiters {
		if existing != nil && existing.alive.Load() {
			anyAlive = true
			break
		}
	}
	var cancel context.CancelFunc
	if !anyAlive && len(entry.waiters) > 0 {
		cancel = entry.cancel
		delete(imgInFlight, key)
	}
	imgCacheMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func requestAsyncBarImage(key string, work func(ctx context.Context) (ui.ImageSource, error), allowRetry bool, waiter *imgWaiter) ui.ImageSource {
	imgCacheMu.Lock()
	if cached, ok := imgCache[key]; ok {
		promoteImageCacheLocked(key)
		imgCacheMu.Unlock()
		return cached.src
	}
	if !allowRetry {
		if failedAt, failed := imgFailedAt[key]; failed && time.Since(failedAt) < barImageFailBackoff {
			imgCacheMu.Unlock()
			return nil
		}
	}
	if entry, pending := imgInFlight[key]; pending {
		if waiter != nil {
			entry.waiters = append(entry.waiters, waiter)
		}
		imgCacheMu.Unlock()
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), barImageTimeout)
	entry := &imgInFlightEntry{cancel: cancel}
	if waiter != nil {
		entry.waiters = []*imgWaiter{waiter}
	}
	imgInFlight[key] = entry
	imgCacheMu.Unlock()

	go func() {
		defer cancel()
		// Bound concurrency so large lists of posters never stall CPU or saturate sockets.
		// If all mounted waiters went away before a slot opened, bail out immediately.
		select {
		case imgFetchSem <- struct{}{}:
		case <-ctx.Done():
			imgCacheMu.Lock()
			if imgInFlight[key] == entry {
				delete(imgInFlight, key)
			}
			imgCacheMu.Unlock()
			return
		}
		decoded, err := work(ctx)
		<-imgFetchSem

		abandoned := errors.Is(err, context.Canceled) && ctx.Err() == context.Canceled

		imgCacheMu.Lock()
		waiters := entry.waiters
		if imgInFlight[key] == entry {
			delete(imgInFlight, key)
		}
		if err == nil && decoded != nil {
			delete(imgFailedAt, key)
			putImageCacheLocked(key, decoded)
		} else if !errors.Is(err, errOfflineCacheMiss) && !abandoned {
			imgFailedAt[key] = time.Now()
		}
		imgCacheMu.Unlock()

		if err == nil && decoded != nil {
			for _, w := range waiters {
				if w != nil && w.alive.Load() && w.fn != nil {
					w.fn(decoded)
				}
			}
		}
	}()
	return nil
}

func imageDecodeMaxSide(props map[string]any) int {
	w, _ := PropFloat(props, "width")
	h, _ := PropFloat(props, "height")
	side := max(w, h)
	if side <= 0 {
		return barImageMaxSide
	}
	px := int(side * 2.5) // sharp on Retina while keeping bitmap memory tight
	if px < 160 {
		px = 160
	}
	if px > barImageMaxSide {
		px = barImageMaxSide
	}
	return px
}

// PreloadImages downloads and decodes remote http(s) Image nodes found in root
// with bounded concurrency so offscreen headless previews include remote artwork.
func PreloadImages(ctx context.Context, root *bar.Node, client *http.Client, cacheDir string) {
	if root == nil {
		return
	}
	type job struct {
		url     string
		referer string
		extra   map[string]string
		maxSide int
	}
	var jobs []job
	seen := map[string]bool{}
	var walk func(n *bar.Node)
	walk = func(n *bar.Node) {
		if n == nil {
			return
		}
		if n.Type == "Image" {
			if src, ok := PropString(n.Props, "src"); ok && isRemoteImageURL(src) {
				ref := imageRequestReferer(src, n.Props)
				ms := imageDecodeMaxSide(n.Props)
				k := imageCacheKey(src, ref, ms)
				if !seen[k] {
					seen[k] = true
					jobs = append(jobs, job{
						url:     src,
						referer: ref,
						extra:   imageRequestHeaders(n.Props),
						maxSide: ms,
					})
				}
			}
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(root)
	if len(jobs) == 0 {
		return
	}
	var wg sync.WaitGroup
	for _, j := range jobs {
		j := j
		key := imageCacheKey(j.url, j.referer, j.maxSide)
		if _, cached := lookupImageCache(key); cached {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			imgFetchSem <- struct{}{}
			decoded, err := loadRemoteOrDiskBarImage(ctx, client, cacheDir, j.url, j.referer, j.extra, j.maxSide, false)
			<-imgFetchSem
			if err == nil && decoded != nil {
				imgCacheMu.Lock()
				delete(imgFailedAt, key)
				putImageCacheLocked(key, decoded)
				imgCacheMu.Unlock()
			}
		}()
	}
	wg.Wait()
}

func renderImage(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	srcStr, _ := PropString(props, "src")
	srcStr = strings.TrimSpace(srcStr)
	maxSide := imageDecodeMaxSide(props)

	isDataURL := strings.HasPrefix(srcStr, "data:image/")
	isRemote := !isDataURL && isRemoteImageURL(srcStr)
	asyncDecode := isRemote || (isDataURL && len(srcStr) > barImageSyncDataMaxLen)

	var initial ui.ImageSource
	var imgSig *ui.Signal[ui.ImageSource]
	if isDataURL && !asyncDecode {
		initial = decodeDataURLImageSync(srcStr, maxSide)
	} else if asyncDecode {
		var key string
		var referer string
		var extra map[string]string
		if isRemote {
			referer = imageRequestReferer(srcStr, props)
			extra = imageRequestHeaders(props)
			key = imageCacheKey(srcStr, referer, maxSide)
		} else {
			key = imageCacheKey(srcStr, "", maxSide)
		}
		if cached, ok := lookupImageCache(key); ok {
			initial = cached
		} else if !isRemote || !opts.Offline || opts.ImageCacheDir != "" {
			sig := ui.NewSignal[ui.ImageSource](nil)
			c := ui.Current()
			var w *imgWaiter
			if c != nil {
				post := c.Post
				w = &imgWaiter{}
				w.alive.Store(true)
				w.fn = func(decoded ui.ImageSource) {
					post(func() {
						if w.alive.Load() {
							sig.Set(decoded)
						}
					})
				}
				cleanupKey := key
				cleanupW := w
				ui.OnCleanup(func() { cancelImageWaiter(cleanupKey, cleanupW) })
			}
			if isRemote {
				cacheDir := opts.ImageCacheDir
				client := opts.ImageClient
				offline := opts.Offline
				initial = requestAsyncBarImage(key, func(ctx context.Context) (ui.ImageSource, error) {
					return loadRemoteOrDiskBarImage(ctx, client, cacheDir, srcStr, referer, extra, maxSide, offline)
				}, false, w)
			} else {
				initial = requestAsyncBarImage(key, func(ctx context.Context) (ui.ImageSource, error) {
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					raw := decodeDataURLBytes(srcStr)
					if len(raw) == 0 {
						return nil, io.ErrUnexpectedEOF
					}
					return decodeBarImageBytes(raw, maxSide)
				}, false, w)
			}
			if initial == nil {
				imgSig = sig
			}
		}
	}

	fit := ui.Contain
	if fs, ok := PropString(props, "fit"); ok && strings.EqualFold(fs, "cover") {
		fit = ui.Cover
	}

	placeholder := th.SurfaceSubtle
	if ph, ok := PropString(props, "placeholder"); ok {
		placeholder = th.Resolve(ph, colortheme.RoleSurface, st.pal, st.rawColor, placeholder)
	}

	var boxAttrs []mygostyle.Attr
	boxAttrs = append(boxAttrs, mygostyle.Overflow(mygostyle.Clip), mygostyle.Background(placeholder))
	if rad, ok := PropFloatSlice(props, "radius"); ok && len(rad) > 0 {
		boxAttrs = append(boxAttrs, mygostyle.Radius(rad[0], rad[1:]...))
	} else if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		boxAttrs = append(boxAttrs, mygostyle.Radius(rv))
	} else if initial == nil {
		boxAttrs = append(boxAttrs, mygostyle.Radius(8))
	}
	if _, hasW := PropFloat(props, "width"); !hasW && !propBool(props, "fillWidth", false) && initial == nil {
		boxAttrs = append(boxAttrs, mygostyle.Width(36))
	}
	if _, hasH := PropFloat(props, "height"); !hasH && !propBool(props, "fillHeight", false) && initial == nil {
		boxAttrs = append(boxAttrs, mygostyle.Height(36))
	}
	if n.OnClickID != "" {
		boxAttrs = append(boxAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}
	if bw, ok := PropFloat(props, "borderWidth"); ok && bw > 0 {
		bc := st.pal.Border
		if bs, ok := PropString(props, "borderColor"); ok {
			bc = th.Resolve(bs, colortheme.RoleBorder, st.pal, st.rawColor, bc)
		}
		boxAttrs = append(boxAttrs, mygostyle.BorderWidth(bw), mygostyle.BorderColor(bc))
	}

	root := ui.Box().Role(ui.RoleImage).Style(boxAttrs...)
	applySizeProps(root, props)

	if imgSig != nil {
		root.Children(func() {
			ui.Show(func() bool { return imgSig.Get() != nil }, func() {
				imgEl := ui.Image(imgSig.Get).Fit(fit).Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(mygostyle.Fill),
				)
				if ct := parseContentTransition(props["contentTransition"]); ct != nil {
					imgEl.ContentTransition(*ct)
				}
			})
		})
	} else if initial != nil {
		root.Children(func() {
			imgEl := ui.Image(func() ui.ImageSource { return initial }).Fit(fit).Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
			)
			if ct := parseContentTransition(props["contentTransition"]); ct != nil {
				imgEl.ContentTransition(*ct)
			}
		})
	}

	if n.OnClickID != "" {
		root.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}
