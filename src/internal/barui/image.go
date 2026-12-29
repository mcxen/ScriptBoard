package barui

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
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
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/colortheme"
)

const (
	barImageMaxBytes             = 6 << 20  // 6 MiB max download per remote image
	barImageCacheLimit           = 48       // max decoded images in RAM LRU (desktop)
	barImageCacheLimitMobile     = 24       // max decoded images in RAM LRU (mobile)
	barImageCacheMaxBytes        = 24 << 20 // 24 MiB max decoded pixel memory in RAM LRU (desktop)
	barImageCacheMaxBytesMobile  = 10 << 20 // 10 MiB max decoded pixel memory in RAM LRU (mobile)
	barImageDiskMaxFiles         = 120      // max cached files on disk
	barImageDiskMaxBytes         = 64 << 20 // 64 MiB max cached files on disk
	barImageDiskTTL              = 7 * 24 * time.Hour
	barImageTimeout              = 10 * time.Second
	barImageFailBackoff          = 30 * time.Second
	barImageFailCacheLimit       = 512 // cap failed-URL backoff map
	barImageMaxConcurrent        = 4   // max simultaneous network/disk decode workers
	barImageMaxSide              = 640
	barImageFullMaxSide          = 1600
	barImageSyncDataMaxLen       = 4 * 1024 // larger data URLs decode asynchronously off UI thread
	barImageDefaultUA            = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
	barImageSlotLimit            = 24
	barImageSlotLimitMobile      = 12
	barImageSlotMaxBytes         = 8 << 20 // 8 MiB max decoded pixel memory in slots (desktop)
	barImageSlotMaxBytesMobile   = 4 << 20 // 4 MiB max decoded pixel memory in slots (mobile)
)

func activeBarImageCacheLimit() (int, int64) {
	if caps.Platform() == caps.Mobile {
		return barImageCacheLimitMobile, barImageCacheMaxBytesMobile
	}
	return barImageCacheLimit, barImageCacheMaxBytes
}

func activeBarImageSlotLimit() (int, int64) {
	if caps.Platform() == caps.Mobile {
		return barImageSlotLimitMobile, barImageSlotMaxBytesMobile
	}
	return barImageSlotLimit, barImageSlotMaxBytes
}

// normalizeImageKey turns potentially large inline data:image/ URLs into a
// fixed-size SHA-256 digest so maps never retain hundreds of KB of base64 keys.
func normalizeImageKey(src string) string {
	if strings.HasPrefix(src, "data:image/") {
		sum := sha256.Sum256([]byte(src))
		return "data-sha256:" + hex.EncodeToString(sum[:16])
	}
	return src
}

type cachedBarImage struct {
	src   ui.ImageSource
	bytes int64
}

// imageSlot remembers what one image slot showed last, so an uncached source
// can keep the previous picture on screen until its replacement decodes.
type imageSlot struct {
	src   string
	img   ui.ImageSource
	bytes int64
}

type imageFrame struct {
	src    ui.ImageSource
	seq    uint64
	failed bool
}

var imageFrameCounter atomic.Uint64

var (
	imageSlotMu    sync.Mutex
	imageSlots     = map[string]imageSlot{}
	imageSlotOrder []string
	// imageSlotBytes is what the slots hold decoded, counted like imgCache:
	// counting them alone let a component that shuffles artwork pin tens of
	// megabytes of bitmaps under the size the cache would allow.
	imageSlotBytes int64
)

func lookupImageSlot(key string) (imageSlot, bool) {
	if key == "" {
		return imageSlot{}, false
	}
	imageSlotMu.Lock()
	defer imageSlotMu.Unlock()
	s, ok := imageSlots[key]
	return s, ok
}

func putImageSlot(key string, src string, img ui.ImageSource) {
	if key == "" || img == nil {
		return
	}
	src = normalizeImageKey(src)
	imageSlotMu.Lock()
	defer imageSlotMu.Unlock()
	bytes := estimateImageBytes(img)
	if old, exists := imageSlots[key]; exists {
		imageSlotBytes -= old.bytes
	} else {
		imageSlotOrder = append(imageSlotOrder, key)
	}
	imageSlots[key] = imageSlot{src: src, img: img, bytes: bytes}
	imageSlotBytes += bytes
	slotLimit, slotMaxBytes := activeBarImageSlotLimit()
	for len(imageSlotOrder) > 1 && (len(imageSlotOrder) > slotLimit || imageSlotBytes > slotMaxBytes) {
		ev := imageSlotOrder[0]
		imageSlotOrder = imageSlotOrder[1:]
		if entry, ok := imageSlots[ev]; ok {
			imageSlotBytes -= entry.bytes
			delete(imageSlots, ev)
		}
	}
}

// imageSlotKey names one Image in a render tree: its explicit key when the
// component sets one, else its order among the images of the panel. Unscoped
// renders (empty KeyPrefix, e.g. headless previews) skip the shared slot map
// so separate renders never crossfade against each other's images.
func imageSlotKey(opts RenderOptions, st renderState, props map[string]any) string {
	prefix := strings.TrimSpace(opts.KeyPrefix)
	if prefix == "" {
		return ""
	}
	if k, ok := props["key"]; ok && k != nil && fmt.Sprint(k) != "" {
		return prefix + "|key:" + fmt.Sprint(k)
	}
	seq := 0
	if st.imgSeq != nil {
		*st.imgSeq++
		seq = *st.imgSeq
	}
	return prefix + "|img:" + strconv.Itoa(seq)
}

type imgWaiter struct {
	alive atomic.Bool
	fn    func(ui.ImageSource, error)
}

type imgInFlightEntry struct {
	waiters []*imgWaiter
	cancel  context.CancelFunc
}

var (
	errOfflineCacheMiss = errors.New("offline cache miss")

	imgCacheMu    sync.Mutex
	imgCache      = map[string]cachedBarImage{}
	imgCacheOrder []string // oldest at index 0, most-recently-used at end
	imgCacheBytes int64
	imgInFlight   = map[string]*imgInFlightEntry{}
	imgFailedAt   = map[string]time.Time{}
	imgDimCache   = map[string][2]int{}
	imgDiskWrites int
	imgFetchSem   = make(chan struct{}, barImageMaxConcurrent)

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

func recordImageFailLocked(key string, now time.Time) {
	if len(imgFailedAt) >= barImageFailCacheLimit {
		for k, at := range imgFailedAt {
			if now.Sub(at) >= barImageFailBackoff {
				delete(imgFailedAt, k)
			}
		}
		if len(imgFailedAt) >= barImageFailCacheLimit {
			// Evict oldest entry when still at cap.
			var oldestKey string
			var oldestAt time.Time
			for k, at := range imgFailedAt {
				if oldestKey == "" || at.Before(oldestAt) {
					oldestKey = k
					oldestAt = at
				}
			}
			if oldestKey != "" {
				delete(imgFailedAt, oldestKey)
			}
		}
	}
	imgFailedAt[key] = now
}

// ClearImageCache resets the in-memory decoded image cache (primarily for tests).
func ClearImageCache() {
	imgCacheMu.Lock()
	imgCache = map[string]cachedBarImage{}
	imgCacheOrder = nil
	imgCacheBytes = 0
	imgFailedAt = map[string]time.Time{}
	imgDimCache = map[string][2]int{}
	imgCacheMu.Unlock()
	imageSlotMu.Lock()
	imageSlots = map[string]imageSlot{}
	imageSlotOrder = nil
	imageSlotBytes = 0
	imageSlotMu.Unlock()
}

func recordImageDimensions(src string, img ui.ImageSource) (int, int) {
	if img == nil {
		return 0, 0
	}
	wf, hf := ui.ImageSize(img)
	w, h := int(wf), int(hf)
	if w <= 0 || h <= 0 || src == "" {
		return w, h
	}
	norm := normalizeImageKey(src)
	imgCacheMu.Lock()
	if len(imgDimCache) > 512 {
		clear(imgDimCache)
	}
	imgDimCache[norm] = [2]int{w, h}
	imgCacheMu.Unlock()
	return w, h
}

// lookupImageDimensions returns cached or synchronously decodable natural pixel
// dimensions for src so Gallery can preserve aspect ratios without distortion.
func lookupImageDimensions(src string, props map[string]any, opts RenderOptions) (int, int, bool) {
	src = strings.TrimSpace(src)
	if src == "" {
		return 0, 0, false
	}
	norm := normalizeImageKey(src)
	imgCacheMu.Lock()
	if d, ok := imgDimCache[norm]; ok && d[0] > 0 && d[1] > 0 {
		imgCacheMu.Unlock()
		return d[0], d[1], true
	}
	imgCacheMu.Unlock()

	maxSide := imageDecodeMaxSideWithDefault(props, opts.DefaultImageMaxSide)
	if strings.HasPrefix(src, "data:image/") && len(src) <= barImageSyncDataMaxLen {
		if decoded := decodeDataURLImageSync(src, maxSide); decoded != nil {
			w, h := recordImageDimensions(src, decoded)
			if w > 0 && h > 0 {
				return w, h, true
			}
		}
		return 0, 0, false
	}
	if isRemoteImageURL(src) {
		referer := imageRequestReferer(src, props)
		_, _, scope, err := resolveImageAccess(src, props, opts)
		if err == nil {
			key := imageCacheKeyScoped(scope, src, referer, maxSide)
			if cached, ok := lookupImageCache(key); ok {
				w, h := recordImageDimensions(src, cached)
				if w > 0 && h > 0 {
					return w, h, true
				}
			}
		}
	}
	return 0, 0, false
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

func nodeUsesAuth(props map[string]any) bool {
	if props == nil {
		return false
	}
	if b, ok := props["auth"].(bool); ok && b {
		return true
	}
	if s, ok := PropString(props, "auth"); ok {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "component", "cookies", "credential", "credentials", "true":
			return true
		}
	}
	if cid, ok := PropString(props, "credentials"); ok && strings.TrimSpace(cid) != "" {
		return true
	}
	return false
}

func nodeCredentialID(props map[string]any) string {
	if props == nil {
		return ""
	}
	if cid, ok := PropString(props, "credentials"); ok {
		return strings.TrimSpace(cid)
	}
	return ""
}

func imageCacheKey(rawURL, referer string, maxSide int) string {
	return imageCacheKeyScoped("", rawURL, referer, maxSide)
}

func imageCacheKeyPrefix(scope, rawURL, referer string) string {
	norm := normalizeImageKey(rawURL)
	if scope == "" {
		return norm + "\x00" + referer + "\x00"
	}
	return scope + "\x00" + norm + "\x00" + referer + "\x00"
}

func imageCacheKeyScoped(scope, rawURL, referer string, maxSide int) string {
	return imageCacheKeyPrefix(scope, rawURL, referer) + strconv.Itoa(maxSide)
}

// lookupCachedImageAnyRes returns the highest-resolution cached decoded bitmap
// for (scope, rawURL, referer) regardless of maxSide, so high-res views like
// the lightbox can show an already-decoded grid/thumb bitmap immediately while
// the full-resolution decode finishes in the background.
func lookupCachedImageAnyRes(scope, rawURL, referer string) (ui.ImageSource, bool) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, false
	}
	prefix := imageCacheKeyPrefix(scope, rawURL, referer)
	imgCacheMu.Lock()
	defer imgCacheMu.Unlock()
	var best ui.ImageSource
	var bestPixels int64
	for k, entry := range imgCache {
		if !strings.HasPrefix(k, prefix) || entry.src == nil {
			continue
		}
		if entry.bytes >= bestPixels {
			best = entry.src
			bestPixels = entry.bytes
		}
	}
	return best, best != nil
}

// preloadBarImageAsync warms the in-memory decoded image cache asynchronously
// (e.g. for adjacent lightbox slides) without blocking the UI thread.
func preloadBarImageAsync(srcStr string, props map[string]any, opts RenderOptions) {
	srcStr = strings.TrimSpace(srcStr)
	if srcStr == "" {
		return
	}
	maxSide := imageDecodeMaxSideWithDefault(props, opts.DefaultImageMaxSide)
	isDataURL := strings.HasPrefix(srcStr, "data:image/")
	isRemote := !isDataURL && isRemoteImageURL(srcStr)
	if !isDataURL && !isRemote {
		return
	}
	if isDataURL && len(srcStr) <= barImageSyncDataMaxLen {
		return
	}
	var key, referer string
	var extra map[string]string
	var client *http.Client
	var cacheDir string
	if isRemote {
		referer = imageRequestReferer(srcStr, props)
		extra = imageRequestHeaders(props)
		var scope string
		var authErr error
		client, cacheDir, scope, authErr = resolveImageAccess(srcStr, props, opts)
		if authErr != nil {
			return
		}
		if opts.Offline && cacheDir == "" {
			return
		}
		key = imageCacheKeyScoped(scope, srcStr, referer, maxSide)
	} else {
		key = imageCacheKey(srcStr, "", maxSide)
	}
	if _, ok := lookupImageCache(key); ok {
		return
	}
	if isRemote {
		offline := opts.Offline
		_ = requestAsyncBarImage(key, func(ctx context.Context) (ui.ImageSource, error) {
			return loadRemoteOrDiskBarImage(ctx, client, cacheDir, srcStr, referer, extra, maxSide, offline)
		}, false, nil)
	} else {
		_ = requestAsyncBarImage(key, func(ctx context.Context) (ui.ImageSource, error) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			raw := decodeDataURLBytes(srcStr)
			if len(raw) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			return decodeBarImageBytes(raw, maxSide)
		}, false, nil)
	}
}

func resolveImageAccess(rawURL string, props map[string]any, opts RenderOptions) (client *http.Client, cacheDir, scope string, err error) {
	if !nodeUsesAuth(props) {
		return opts.ImageClient, opts.ImageCacheDir, "", nil
	}
	if opts.AuthImageClient == nil {
		return nil, "", "", errors.New("authenticated media requested but component auth client is unavailable")
	}
	credID := nodeCredentialID(props)
	authClient, scopedDir, authErr := opts.AuthImageClient(rawURL, credID)
	if authErr != nil {
		return nil, "", "", authErr
	}
	scope = "auth:" + scopedDir + ":" + credID
	if scopedDir == "" {
		scopedDir = opts.ImageCacheDir
	}
	return authClient, scopedDir, scope, nil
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

	cacheLimit, cacheMaxBytes := activeBarImageCacheLimit()
	for len(imgCacheOrder) > 1 && (len(imgCacheOrder) > cacheLimit || imgCacheBytes > cacheMaxBytes) {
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
	comma := strings.Index(src, ",")
	if comma < 0 {
		return nil
	}
	metadata := strings.ToLower(src[len("data:image/"):comma])
	payload := src[comma+1:]
	if strings.Contains(metadata, ";base64") {
		raw, err := base64.StdEncoding.DecodeString(payload)
		if err != nil || len(raw) == 0 {
			return nil
		}
		return raw
	}
	raw, err := url.QueryUnescape(payload)
	if err != nil || len(raw) == 0 {
		return nil
	}
	return []byte(raw)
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

// PruneDiskCache removes expired .img files and enforces both maxFiles and
// maxBytes limits on cacheDir, deleting oldest files first.
func PruneDiskCache(cacheDir string, maxFiles int, maxBytes int64, ttl time.Duration) {
	if strings.TrimSpace(cacheDir) == "" {
		return
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	type item struct {
		path string
		size int64
		mod  time.Time
	}
	now := time.Now()
	var items []item
	var total int64
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".img") {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(cacheDir, e.Name())
		if ttl > 0 && now.Sub(fi.ModTime()) > ttl {
			_ = os.Remove(p)
			continue
		}
		items = append(items, item{
			path: p,
			size: fi.Size(),
			mod:  fi.ModTime(),
		})
		total += fi.Size()
	}
	if (maxFiles <= 0 || len(items) <= maxFiles) && (maxBytes <= 0 || total <= maxBytes) {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.Before(items[j].mod) })
	remaining := len(items)
	for _, it := range items {
		overFiles := maxFiles > 0 && remaining > maxFiles
		overBytes := maxBytes > 0 && total > maxBytes
		if !overFiles && !overBytes {
			break
		}
		if os.Remove(it.path) == nil {
			total -= it.size
			remaining--
		}
	}
}

func pruneDiskCache(cacheDir string) {
	PruneDiskCache(cacheDir, barImageDiskMaxFiles, barImageDiskMaxBytes, barImageDiskTTL)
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
			recordImageFailLocked(key, time.Now())
		}
		imgCacheMu.Unlock()

		if err == nil && decoded != nil {
			for _, w := range waiters {
				if w != nil && w.alive.Load() && w.fn != nil {
					w.fn(decoded, nil)
				}
			}
		} else if !abandoned {
			failErr := err
			if failErr == nil {
				failErr = errors.New("image decode failed")
			}
			for _, w := range waiters {
				if w != nil && w.alive.Load() && w.fn != nil {
					w.fn(nil, failErr)
				}
			}
		}
	}()
	return nil
}

func imageDecodeMaxSide(props map[string]any) int {
	return imageDecodeMaxSideWithDefault(props, barImageMaxSide)
}

func imageDecodeMaxSideWithDefault(props map[string]any, defaultMax int) int {
	if defaultMax <= 0 {
		defaultMax = barImageMaxSide
	}
	maxCap := defaultMax
	if maxCap < barImageMaxSide {
		maxCap = barImageMaxSide
	}
	if maxCap > barImageFullMaxSide {
		maxCap = barImageFullMaxSide
	}
	if res, ok := PropString(props, "resolution"); ok {
		switch strings.ToLower(strings.TrimSpace(res)) {
		case "full", "high", "hd", "original":
			maxCap = barImageFullMaxSide
		case "thumb", "thumbnail", "compact":
			maxCap = 360
		}
	}
	if explicit, ok := PropFloat(props, "maxSide"); ok && explicit > 0 {
		px := int(explicit)
		if px < 160 {
			return 160
		}
		if px > barImageFullMaxSide {
			return barImageFullMaxSide
		}
		return px
	}
	w, _ := PropFloat(props, "width")
	h, _ := PropFloat(props, "height")
	side := max(w, h)
	if side <= 0 {
		return maxCap
	}
	px := int(side * 2.5) // sharp on Retina while keeping bitmap memory tight
	if px < 160 {
		px = 160
	}
	if px > maxCap {
		px = maxCap
	}
	return px
}

// LoadBarImageSource loads and decodes an image URL (or data URL) using the
// bar image cache, referer rules, resolution limits, and optional component
// Cookie/credential auth client.
func LoadBarImageSource(ctx context.Context, src string, props map[string]any, opts RenderOptions) (ui.ImageSource, error) {
	src = strings.TrimSpace(src)
	maxSide := imageDecodeMaxSideWithDefault(props, opts.DefaultImageMaxSide)
	if strings.HasPrefix(src, "data:image/") {
		if decoded := decodeDataURLImageSync(src, maxSide); decoded != nil {
			return decoded, nil
		}
		return nil, io.ErrUnexpectedEOF
	}
	if !isRemoteImageURL(src) {
		return nil, errors.New("unsupported image URL")
	}
	referer := imageRequestReferer(src, props)
	extra := imageRequestHeaders(props)
	client, cacheDir, scope, err := resolveImageAccess(src, props, opts)
	if err != nil {
		return nil, err
	}
	key := imageCacheKeyScoped(scope, src, referer, maxSide)
	if cached, ok := lookupImageCache(key); ok {
		return cached, nil
	}
	decoded, err := loadRemoteOrDiskBarImage(ctx, client, cacheDir, src, referer, extra, maxSide, opts.Offline)
	if err != nil {
		return nil, err
	}
	imgCacheMu.Lock()
	delete(imgFailedAt, key)
	putImageCacheLocked(key, decoded)
	imgCacheMu.Unlock()
	return decoded, nil
}

// PreloadImages downloads and decodes remote http(s) Image nodes found in root
// with bounded concurrency so offscreen headless previews include remote artwork.
func PreloadImages(ctx context.Context, root *bar.Node, client *http.Client, cacheDir string) {
	PreloadImagesWithOptions(ctx, root, RenderOptions{
		ImageClient:   client,
		ImageCacheDir: cacheDir,
	})
}

// PreloadImagesWithOptions preloads Image, Gallery, and Video poster images
// using opts (including authenticated component CookieJar access and detail
// resolution limits).
func PreloadImagesWithOptions(ctx context.Context, root *bar.Node, opts RenderOptions) {
	if root == nil {
		return
	}
	type job struct {
		url      string
		referer  string
		extra    map[string]string
		maxSide  int
		client   *http.Client
		cacheDir string
		key      string
	}
	var jobs []job
	seen := map[string]bool{}
	addJob := func(rawURL string, props map[string]any) {
		rawURL = strings.TrimSpace(rawURL)
		if !isRemoteImageURL(rawURL) {
			return
		}
		client, cacheDir, scope, err := resolveImageAccess(rawURL, props, opts)
		if err != nil {
			return
		}
		ref := imageRequestReferer(rawURL, props)
		ms := imageDecodeMaxSideWithDefault(props, opts.DefaultImageMaxSide)
		k := imageCacheKeyScoped(scope, rawURL, ref, ms)
		if seen[k] {
			return
		}
		seen[k] = true
		jobs = append(jobs, job{
			url:      rawURL,
			referer:  ref,
			extra:    imageRequestHeaders(props),
			maxSide:  ms,
			client:   client,
			cacheDir: cacheDir,
			key:      k,
		})
	}
	var walk func(n *bar.Node)
	walk = func(n *bar.Node) {
		if n == nil {
			return
		}
		switch n.Type {
		case "Image":
			if src, ok := PropString(n.Props, "src"); ok {
				addJob(src, n.Props)
			}
		case "Video":
			if poster, ok := PropString(n.Props, "poster"); ok {
				addJob(poster, n.Props)
			}
		case "Gallery":
			if items, ok := n.Props["items"].([]any); ok {
				for _, raw := range items {
					switch it := raw.(type) {
					case string:
						addJob(it, n.Props)
					case map[string]any:
						for _, k := range []string{"thumb", "thumbnail", "src", "url", "image"} {
							if u := strings.TrimSpace(asPropStr(it[k])); u != "" {
								addJob(u, n.Props)
							}
						}
					}
				}
			}
		case "List", "CollectionView", "CardGrid", "CardRail":
			if items, ok := n.Props["items"].([]any); ok {
				for _, raw := range items {
					if it, ok := raw.(map[string]any); ok {
						for _, k := range []string{"thumb", "thumbnail", "src", "url", "image"} {
							if u := strings.TrimSpace(asPropStr(it[k])); u != "" {
								addJob(u, n.Props)
							}
						}
					}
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
		if _, cached := lookupImageCache(j.key); cached {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			imgFetchSem <- struct{}{}
			decoded, err := loadRemoteOrDiskBarImage(ctx, j.client, j.cacheDir, j.url, j.referer, j.extra, j.maxSide, opts.Offline)
			<-imgFetchSem
			if err == nil && decoded != nil {
				imgCacheMu.Lock()
				delete(imgFailedAt, j.key)
				putImageCacheLocked(j.key, decoded)
				imgCacheMu.Unlock()
			}
		}()
	}
	wg.Wait()
}

func renderImage(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	renderImageWithDims(n, th, opts, st, nil)
}

func renderImageWithDims(n *bar.Node, th Theme, opts RenderOptions, st renderState, onDims func(w, h int)) {
	props := n.Props
	srcStr, _ := PropString(props, "src")
	srcStr = strings.TrimSpace(srcStr)
	maxSide := imageDecodeMaxSideWithDefault(props, opts.DefaultImageMaxSide)
	slotKey := imageSlotKey(opts, st, props)
	prevSlot, hasPrevSlot := lookupImageSlot(slotKey)

	isDataURL := strings.HasPrefix(srcStr, "data:image/")
	isRemote := !isDataURL && isRemoteImageURL(srcStr)
	asyncDecode := isRemote || (isDataURL && len(srcStr) > barImageSyncDataMaxLen)

	var initial ui.ImageSource
	var imgSig *ui.Signal[imageFrame]
	seeded := false
	initialFailed := false
	if srcStr == "" {
		initialFailed = true
	} else if isDataURL && !asyncDecode {
		initial = decodeDataURLImageSync(srcStr, maxSide)
		if initial == nil && hasPrevSlot && prevSlot.src == normalizeImageKey(srcStr) {
			initial = prevSlot.img
		}
		if initial != nil {
			w, h := recordImageDimensions(srcStr, initial)
			if onDims != nil && w > 0 && h > 0 {
				onDims(w, h)
			}
			putImageSlot(slotKey, srcStr, initial)
		} else {
			initialFailed = true
		}
	} else if asyncDecode {
		var key string
		var scope string
		var referer string
		var extra map[string]string
		var client *http.Client
		var cacheDir string
		accessOK := true
		if isRemote {
			referer = imageRequestReferer(srcStr, props)
			extra = imageRequestHeaders(props)
			var authErr error
			client, cacheDir, scope, authErr = resolveImageAccess(srcStr, props, opts)
			if authErr != nil {
				accessOK = false
			}
			key = imageCacheKeyScoped(scope, srcStr, referer, maxSide)
		} else {
			key = imageCacheKey(srcStr, "", maxSide)
		}
		if !accessOK {
			// Fail closed when authenticated image origin is not permitted.
			initialFailed = true
		} else if cached, ok := lookupImageCache(key); ok {
			initial = cached
			w, h := recordImageDimensions(srcStr, initial)
			if onDims != nil && w > 0 && h > 0 {
				onDims(w, h)
			}
			putImageSlot(slotKey, srcStr, initial)
		} else if !isRemote || !opts.Offline || cacheDir != "" {
			imgCacheMu.Lock()
			failedAt, recentlyFailed := imgFailedAt[key]
			inBackoff := recentlyFailed && time.Since(failedAt) < barImageFailBackoff
			imgCacheMu.Unlock()
			if inBackoff {
				initialFailed = true
			} else {
				var seed ui.ImageSource
				if altCached, ok := lookupCachedImageAnyRes(scope, srcStr, referer); ok {
					seed = altCached
					seeded = true
				} else if thumbSeed, ok := PropString(props, "thumbSrc"); ok && strings.TrimSpace(thumbSeed) != "" && strings.TrimSpace(thumbSeed) != srcStr {
					if altThumb, ok := lookupCachedImageAnyRes(scope, strings.TrimSpace(thumbSeed), referer); ok {
						seed = altThumb
						seeded = true
					}
				}
				if seed == nil && hasPrevSlot && prevSlot.img != nil {
					seed = prevSlot.img
					seeded = true
				}
				sig := ui.NewSignal[imageFrame](imageFrame{src: seed})
				c := ui.Current()
				var w *imgWaiter
				if c != nil {
					post := c.Post
					w = &imgWaiter{}
					w.alive.Store(true)
					w.fn = func(decoded ui.ImageSource, err error) {
						if err == nil && decoded != nil {
							dw, dh := recordImageDimensions(srcStr, decoded)
							putImageSlot(slotKey, srcStr, decoded)
							post(func() {
								if w.alive.Load() {
									sig.Set(imageFrame{src: decoded, seq: imageFrameCounter.Add(1)})
									if onDims != nil && dw > 0 && dh > 0 {
										onDims(dw, dh)
									}
								}
							})
							return
						}
						post(func() {
							if w.alive.Load() {
								sig.Set(imageFrame{failed: true, seq: imageFrameCounter.Add(1)})
							}
						})
					}
					cleanupKey := key
					cleanupW := w
					ui.OnCleanup(func() { cancelImageWaiter(cleanupKey, cleanupW) })
				}
				if isRemote {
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
				if initial != nil {
					putImageSlot(slotKey, srcStr, initial)
				} else {
					imgSig = sig
				}
			}
		} else {
			initialFailed = true
		}
	} else {
		initialFailed = true
	}

	fit := ui.Contain
	if fs, ok := PropString(props, "fit"); ok {
		switch strings.ToLower(strings.TrimSpace(fs)) {
		case "cover":
			fit = ui.Cover
		case "fill":
			fit = ui.FillBox
		}
	}

	showStatus := propBool(props, "placeholderStatus", false)
	altLabel, _ := PropString(props, "alt")
	boxH, _ := PropFloat(props, "height")
	renderImgPlaceholder := func(failed bool) {
		if !showStatus {
			return
		}
		baseTh := st.themeFor(th)
		iconName := "image"
		iconCol := baseTh.TextFaint
		if failed {
			iconName = "image-off"
			iconCol = baseTh.TextMuted
		}
		icSize := float32(18)
		if boxH > 0 && boxH < 48 {
			icSize = 14
		}
		ui.Column().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Padding(6),
			mygostyle.Gap(4),
		).Children(func() {
			if ic := opts.lookupIcon(iconName); ic != nil {
				ui.Icon(ic).Style(mygostyle.FontSize(icSize), mygostyle.TextColor(iconCol))
			} else if failed {
				ui.Text("!").Style(mygostyle.FontSize(icSize), mygostyle.FontWeight(600), mygostyle.TextColor(iconCol))
			}
			if failed && (boxH == 0 || boxH >= 72) {
				label := altLabel
				if label == "" {
					if strings.HasPrefix(strings.ToLower(opts.Lang), "en") {
						label = "Image unavailable"
					} else {
						label = "图片加载失败"
					}
				}
				ui.Text(label).Style(
					mygostyle.FontSize(DetailFontLabel),
					mygostyle.TextColor(baseTh.TextFaint),
					mygostyle.TextAlign(mygostyle.Center),
					mygostyle.SingleLine(true),
					mygostyle.Ellipsis("…"),
				)
			}
		})
	}

	placeholder := th.SurfaceSubtle
	if ph, ok := PropString(props, "placeholder"); ok {
		placeholder = th.Resolve(ph, colortheme.RoleSurface, st.pal, st.rawColor, placeholder)
	}

	zoomEnabled := propBool(props, "zoom", false) || propBool(props, "lightbox", false)
	var zoomOpen *ui.Signal[bool]
	if zoomEnabled && srcStr != "" {
		zoomOpen = ui.NewSignal(false)
	}

	var boxAttrs []mygostyle.Attr
	boxAttrs = append(boxAttrs, mygostyle.Overflow(mygostyle.Clip), mygostyle.Background(placeholder))
	if rad, ok := PropFloatSlice(props, "radius"); ok && len(rad) > 0 {
		boxAttrs = append(boxAttrs, mygostyle.Radius(rad[0], rad[1:]...))
	} else if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		boxAttrs = append(boxAttrs, mygostyle.Radius(rv))
	} else if initial == nil && !seeded {
		boxAttrs = append(boxAttrs, mygostyle.Radius(8))
	}
	if _, hasW := PropFloat(props, "width"); !hasW && !propBool(props, "fillWidth", false) && initial == nil && !seeded {
		boxAttrs = append(boxAttrs, mygostyle.Width(36))
	}
	if _, hasH := PropFloat(props, "height"); !hasH && !propBool(props, "fillHeight", false) && initial == nil && !seeded {
		boxAttrs = append(boxAttrs, mygostyle.Height(36))
	}
	if n.OnClickID != "" || zoomOpen != nil {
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
	fadeDur := imageFadeDuration(props)
	if opts.DisableLiveMedia {
		fadeDur = 0
	}

	if imgSig != nil {
		root.Children(func() {
			var last ui.ImageSource
			first := true
			ui.DynamicOn(func() uint64 { return imgSig.Get().seq }, func(_ uint64) {
				frame := imgSig.Peek()
				cur := frame.src
				if cur == nil {
					if last != nil && !frame.failed {
						imageSingle(last, fit)
						return
					}
					renderImgPlaceholder(frame.failed)
					return
				}
				switch {
				case last == nil:
					if seeded && first {
						imageSingle(cur, fit)
					} else {
						imageFadeIn(cur, fit, fadeDur)
					}
				case last != cur:
					imageCrossfade(last, cur, fit, fadeDur)
				default:
					imageSingle(cur, fit)
				}
				last = cur
				first = false
			})
		})
	} else if initial != nil {
		root.Children(func() {
			if hasPrevSlot && prevSlot.img != nil && prevSlot.img != initial && fadeDur > 0 {
				imageCrossfade(prevSlot.img, initial, fit, fadeDur)
				return
			}
			imageSingle(initial, fit)
		})
	} else if initialFailed {
		root.Children(func() {
			renderImgPlaceholder(true)
		})
	}

	if n.OnClickID != "" {
		root.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	} else if zoomOpen != nil {
		root.OnClick(func() {
			zoomOpen.Set(true)
		})
		item := galleryItem{
			Src:     srcStr,
			Caption: asPropStr(props["caption"]),
			Title:   asPropStr(props["title"]),
		}
		renderGalleryLightbox(zoomOpen, []galleryItem{item}, ui.NewSignal(0), nil, th, opts, st, props)
	}
}

// imageFadeDuration reads how long an image crossfade runs. Components can
// override it with fadeMs, pass a ContentTransition map, or turn it off with
// contentTransition: false / noTransition: true.
func imageFadeDuration(props map[string]any) time.Duration {
	if v, ok := props["contentTransition"]; ok {
		if b, isBool := v.(bool); isBool && !b {
			return 0
		}
		if ct := parseContentTransition(v); ct != nil {
			if ct.Animation.Duration > 0 {
				return ct.Animation.Duration
			}
		}
	}
	if propBool(props, "noTransition", false) {
		return 0
	}
	if ms, ok := PropFloat(props, "fadeMs"); ok {
		if ms <= 0 {
			return 0
		}
		return time.Duration(ms) * time.Millisecond
	}
	return 220 * time.Millisecond
}

func imageSingle(src ui.ImageSource, fit ui.Fit) {
	if src == nil {
		return
	}
	ui.Image(func() ui.ImageSource { return src }).Fit(fit).Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
	)
}

func imageLayer(src ui.ImageSource, fit ui.Fit, alpha func() float32) {
	ui.Box().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Top(0),
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.Dynamic(func() mygostyle.Attr {
			return mygostyle.Opacity(alpha())
		}),
	).Children(func() {
		imageSingle(src, fit)
	})
}

// imageCrossfade shows oldSrc fading out under newSrc fading in.
func imageCrossfade(oldSrc, newSrc ui.ImageSource, fit ui.Fit, dur time.Duration) {
	if oldSrc == nil || newSrc == nil || dur <= 0 {
		imageSingle(newSrc, fit)
		return
	}
	alpha := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: dur, Value: 1, Ease: ui.Linear},
	}, ui.KeyframeOptions{NonMotion: true})
	imageLayer(oldSrc, fit, func() float32 { return 1 - alpha.Get() })
	imageLayer(newSrc, fit, alpha.Get)
}

// imageFadeIn fades a first picture in over its placeholder.
func imageFadeIn(src ui.ImageSource, fit ui.Fit, dur time.Duration) {
	if src == nil || dur <= 0 {
		imageSingle(src, fit)
		return
	}
	alpha := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: dur, Value: 1, Ease: ui.Linear},
	}, ui.KeyframeOptions{NonMotion: true})
	imageLayer(src, fit, alpha.Get)
}
