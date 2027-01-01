package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

const (
	commCacheMaxBytes           = 32 << 20 // 32 MiB max disk budget for community-cache/
	commCacheMaxAge             = 30 * 24 * time.Hour
	commPreviewCacheLimit       = 18         // max decoded community card previews in RAM LRU (desktop)
	commPreviewCacheLimitMobile = 10         // lower RAM budget on mobile devices
	commPreviewMaxBytes         = 5 << 20    // 5 MiB max decoded card preview pixel RAM (desktop)
	commPreviewMaxBytesMobile   = 2560 << 10 // 2.5 MiB max decoded card preview pixel RAM (mobile)
	commPreviewMaxSideDesktop   = 280        // crisp ~2x for 148px tall card slot while halving RGBA RAM
	commPreviewMaxSideMobile    = 220
)

func commPreviewLimit() int {
	if isMobile() {
		return commPreviewCacheLimitMobile
	}
	return commPreviewCacheLimit
}

func commPreviewMaxByteBudget() int64 {
	if isMobile() {
		return commPreviewMaxBytesMobile
	}
	return commPreviewMaxBytes
}

func commPreviewMaxSide() int {
	if isMobile() {
		return commPreviewMaxSideMobile
	}
	return commPreviewMaxSideDesktop
}

func estimateCommImageBytes(src ui.ImageSource) int64 {
	if src == nil {
		return 0
	}
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return 16 * 1024
	}
	return int64(w) * int64(h) * 4
}

type commPreviewEntry struct {
	loading               bool
	err                   string
	light                 ui.ImageSource
	dark                  ui.ImageSource
	bytes                 int64
	fromCache             bool
	triedLight, triedDark bool
	changed               *ui.Signal[uint64]
	cancel                context.CancelFunc
	viewers               int
	running               bool
}

type mockRoundTripFunc func(*http.Request) (*http.Response, error)

func (f mockRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type barMockHTTPRule struct {
	Match  string          `json:"match"`
	Status int             `json:"status,omitempty"`
	Body   json.RawMessage `json:"body"`
}

type barMockConfig struct {
	HTTP    []barMockHTTPRule `json:"http,omitempty"`
	Storage map[string]string `json:"storage,omitempty"`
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
	if !a.comm.cacheDirReady || a.comm.cacheDirPath != dir {
		_ = os.MkdirAll(dir, 0o755)
		a.comm.cacheDirReady = true
		a.comm.cacheDirPath = dir
	}
	return dir
}

func (a *app) readCommCacheIndex() (community.IndexResponse, time.Time, bool) {
	dir := a.commCacheDir()
	if dir == "" {
		return community.IndexResponse{}, time.Time{}, false
	}
	p := filepath.Join(dir, "index.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		return community.IndexResponse{}, time.Time{}, false
	}
	var idx community.IndexResponse
	if err := json.Unmarshal(raw, &idx); err != nil {
		return community.IndexResponse{}, time.Time{}, false
	}
	var fetchedAt time.Time
	if idx.FetchedAt > 0 {
		fetchedAt = time.Unix(idx.FetchedAt, 0)
	} else if fi, err := os.Stat(p); err == nil {
		fetchedAt = fi.ModTime()
	}
	return idx, fetchedAt, len(idx.Widgets) > 0
}

func (a *app) writeCommCacheIndex(idx community.IndexResponse) {
	dir := a.commCacheDir()
	if dir == "" {
		return
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	if idx.FetchedAt <= 0 {
		idx.FetchedAt = now.Unix()
	}
	b, err := json.Marshal(idx)
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "index.json"), b, 0o644)
}

func isHexDigest12(s string) bool {
	if len(s) != 12 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// cleanOldCommCacheDigest removes cached detail JSON and preview images of older
// digests for widget id while keeping keepDigest and never colliding with other
// widget IDs that share a prefix (e.g. "gold" vs "gold-kv").
func (a *app) cleanOldCommCacheDigest(id, keepDigest string) {
	dir := a.commCacheDir()
	if dir == "" || id == "" || keepDigest == "" {
		return
	}
	prefix := sanitizeCacheKey(id) + "-"
	keepSan := sanitizeCacheKey(keepDigest)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(name, prefix)
		var digestPart string
		switch {
		case strings.HasSuffix(rest, ".json"):
			digestPart = strings.TrimSuffix(rest, ".json")
		case strings.Contains(rest, "-light."):
			digestPart, _, _ = strings.Cut(rest, "-light.")
		case strings.Contains(rest, "-dark."):
			digestPart, _, _ = strings.Cut(rest, "-dark.")
		default:
			continue
		}
		if isHexDigest12(digestPart) && digestPart != keepSan {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

func (a *app) communityCacheSize() int64 {
	if strings.TrimSpace(a.dataDir) == "" {
		return 0
	}
	return dirBytes(filepath.Join(a.dataDir, "community-cache"))
}

func (a *app) releaseCommunityPreviews() {
	a.comm.detailScreenshot = nil
	for key, e := range a.comm.previewLoading {
		a.cancelCommPreview(key, e)
	}
	a.comm.previewQueue.dropCanceled()
	if len(a.comm.previews) > 0 {
		clear(a.comm.previews)
	}
	a.comm.previewOrder = a.comm.previewOrder[:0]
	a.comm.previewBytes = 0
	community.ClearEmbeddedCache()
}

func (a *app) clearCommunityCache() error {
	a.releaseCommunityPreviews()
	a.comm.cacheDirReady = false
	a.comm.lastFetchedAt = time.Time{}
	if strings.TrimSpace(a.dataDir) == "" {
		return nil
	}
	return os.RemoveAll(filepath.Join(a.dataDir, "community-cache"))
}

// pruneCommunityCache deletes community-cache files older than maxAge and trims
// oldest files (excluding index.json) until total size is at most maxBytes.
func (a *app) pruneCommunityCache(maxBytes int64, maxAge time.Duration) {
	if strings.TrimSpace(a.dataDir) == "" {
		return
	}
	dir := filepath.Join(a.dataDir, "community-cache")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	type item struct {
		path string
		size int64
		mod  time.Time
	}
	var items []item
	var total int64
	for _, e := range entries {
		if e.IsDir() || e.Name() == "index.json" {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if maxAge > 0 && now.Sub(fi.ModTime()) > maxAge {
			_ = os.Remove(p)
			continue
		}
		items = append(items, item{path: p, size: fi.Size(), mod: fi.ModTime()})
		total += fi.Size()
	}
	if maxBytes <= 0 || total <= maxBytes {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.Before(items[j].mod) })
	for _, it := range items {
		if total <= maxBytes {
			break
		}
		if os.Remove(it.path) == nil {
			total -= it.size
		}
	}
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
	if os.WriteFile(p, b, 0o644) == nil {
		a.cleanOldCommCacheDigest(detail.Manifest.ID, digest)
	}
}

func detectPreviewImageExt(raw []byte) string {
	if len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF {
		return ".jpg"
	}
	if len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		return ".webp"
	}
	return ".png"
}

func (a *app) commPreviewPath(id, digest string, dark bool, ext string) string {
	dir := a.commCacheDir()
	if dir == "" {
		return ""
	}
	mode := "light"
	if dark {
		mode = "dark"
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%s-%s%s", sanitizeCacheKey(id), sanitizeCacheKey(digest), mode, ext))
}

func (a *app) commPreviewPNGPath(id, digest string, dark bool) string {
	return a.commPreviewPath(id, digest, dark, ".png")
}

func (a *app) readCommPreviewMode(id, digest string, darkMode bool) []byte {
	for _, ext := range []string{".jpg", ".webp", ".png"} {
		if p := a.commPreviewPath(id, digest, darkMode, ext); p != "" {
			if b, err := os.ReadFile(p); err == nil && len(b) >= 32 {
				return b
			}
		}
	}
	return nil
}
func (a *app) readCommCachePreviewPNGs(id, digest string) (light, dark []byte, ok bool) {
	lb := a.readCommPreviewMode(id, digest, false)
	db := a.readCommPreviewMode(id, digest, true)
	if len(lb) < 32 || len(db) < 32 {
		return nil, nil, false
	}
	return lb, db, true
}

func (a *app) writeCommCachePreviewPNGs(id, digest string, light, dark []byte) {
	wrote := false
	if len(light) > 0 {
		if lp := a.commPreviewPath(id, digest, false, detectPreviewImageExt(light)); lp != "" {
			if os.WriteFile(lp, light, 0o644) == nil {
				wrote = true
			}
		}
	}
	if len(dark) > 0 {
		if dp := a.commPreviewPath(id, digest, true, detectPreviewImageExt(dark)); dp != "" {
			if os.WriteFile(dp, dark, 0o644) == nil {
				wrote = true
			}
		}
	}
	if wrote {
		a.cleanOldCommCacheDigest(id, digest)
	}
}

func (a *app) clearCommCachePreviewImages(id, digest string) {
	for _, darkMode := range []bool{false, true} {
		for _, ext := range []string{".jpg", ".webp", ".png"} {
			if p := a.commPreviewPath(id, digest, darkMode, ext); p != "" {
				_ = os.Remove(p)
			}
		}
	}
}

func decodePreviewScaled(raw []byte, maxSide int) ui.ImageSource {
	if len(raw) == 0 {
		return nil
	}
	if maxSide > 0 {
		if bm, err := ui.DecodeBitmapScaled(raw, maxSide); err == nil && bm != nil {
			return bm
		}
	}
	img, err := ui.DecodeImage(raw)
	if err != nil {
		return nil
	}
	return img
}

func decodePNGImage(raw []byte) ui.ImageSource {
	return decodePreviewScaled(raw, commPreviewMaxSide())
}

// compressPreviewBytes normalizes any decoded preview image to a compact JPEG
// (max width 480px, quality 84) so market bundles and offline snapshots stay small.
func compressPreviewBytes(raw []byte, maxWidth int, quality int) ([]byte, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty image")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return encodeCompressedJPEG(img, maxWidth, quality)
}

func resizePreview(img image.Image, maxWidth int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	target := img
	if w > maxWidth && w > 0 && h > 0 {
		newW := maxWidth
		newH := max(1, h*newW/w)
		dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
		target = dst
	}
	return target
}

// The publish gateway requires PNG. The catalog's JPEGs are only thumbnails.
func (a *app) publishScreenshots(kind, name, src string, mock []byte, live bool) ([]byte, []byte, error) {
	var l, d image.Image
	var err error
	if kind == "bar" {
		lb, db, e := a.renderBarSandboxPNGs(src, mock, live)
		if e != nil {
			return nil, nil, e
		}
		l, err = png.Decode(bytes.NewReader(lb))
		if err == nil {
			d, err = png.Decode(bytes.NewReader(db))
		}
	} else {
		l, d, err = a.renderJSSandboxImages(name, src, mock, live)
	}
	if err != nil {
		return nil, nil, err
	}
	encode := func(img image.Image) ([]byte, error) {
		var buf bytes.Buffer
		for _, w := range []int{640, 480, 320, 240} {
			buf.Reset()
			if err := png.Encode(&buf, resizePreview(img, w)); err != nil {
				return nil, err
			}
			if buf.Len() <= 512*1024 {
				return buf.Bytes(), nil
			}
		}
		return nil, fmt.Errorf("%s", tr("图片不能超过 512 KB"))
	}
	lb, err := encode(l)
	if err != nil {
		return nil, nil, err
	}
	db, err := encode(d)
	return lb, db, err
}

func encodeCompressedJPEG(img image.Image, maxWidth int, quality int) ([]byte, error) {
	if img == nil {
		return nil, fmt.Errorf("nil image")
	}
	if maxWidth <= 0 {
		maxWidth = 480
	}
	if quality <= 0 || quality > 95 {
		quality = 84
	}
	target := resizePreview(img, maxWidth)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, target, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func parseJSMockSources(mockJSON []byte) (map[string]json.RawMessage, bool) {
	if len(bytes.TrimSpace(mockJSON)) == 0 {
		return nil, false
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(mockJSON, &top); err != nil || len(top) == 0 {
		return nil, false
	}
	if rawSources, ok := top["sources"]; ok {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(rawSources, &nested); err == nil && len(nested) > 0 {
			return nested, true
		}
	}
	out := make(map[string]json.RawMessage, len(top))
	for k, v := range top {
		if k == "http" || k == "storage" || k == "netprobe" {
			continue
		}
		out[k] = v
	}
	return out, len(out) > 0
}

func parseJSMockNetProbe(mockJSON []byte) any {
	if len(bytes.TrimSpace(mockJSON)) == 0 {
		return nil
	}
	var top map[string]any
	if err := json.Unmarshal(mockJSON, &top); err != nil {
		return nil
	}
	return top["netprobe"]
}

func parseBarMockConfig(mockJSON []byte) (barMockConfig, bool) {
	if len(bytes.TrimSpace(mockJSON)) == 0 {
		return barMockConfig{}, false
	}
	var cfg barMockConfig
	if err := json.Unmarshal(mockJSON, &cfg); err != nil {
		return barMockConfig{}, false
	}
	return cfg, len(cfg.HTTP) > 0 || len(cfg.Storage) > 0
}

func buildBarMockHTTPClient(cfg barMockConfig) *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: mockRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			u := req.URL.String()
			for _, rule := range cfg.HTTP {
				if rule.Match == "" || strings.Contains(u, rule.Match) {
					status := rule.Status
					if status <= 0 {
						status = http.StatusOK
					}
					bodyBytes := []byte("{}")
					if len(rule.Body) > 0 {
						var asStr string
						if json.Unmarshal(rule.Body, &asStr) == nil {
							bodyBytes = []byte(asStr)
						} else {
							bodyBytes = rule.Body
						}
					}
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(bytes.NewReader(bodyBytes)),
						Request:    req,
					}, nil
				}
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"error":"mock endpoint not configured"}`)),
				Request:    req,
			}, nil
		}),
	}
}

func seedBarMockStorage(tmpDir string, storage map[string]string) {
	if len(storage) == 0 || tmpDir == "" {
		return
	}
	kv, err := bar.NewKVStore(filepath.Join(tmpDir, "storage.json"))
	if err != nil {
		return
	}
	for k, v := range storage {
		_ = kv.Set(k, v)
	}
}

func widgetNeedsExternalAccess(w community.Widget, src string) bool {
	if w.Kind == "bar" || bar.IsBarSource(src) {
		if sp, err := bar.Parse(src); err == nil && len(sp.Permissions) > 0 {
			return true
		}
		return strings.Contains(src, "fetch(") || strings.Contains(src, "<network") || strings.Contains(src, "<command") || strings.Contains(src, "$metrix.exec")
	}
	if s, err := engine.CompileLang(w.Name, src, curLang()); err == nil {
		if len(s.Meta.Sources) > 0 {
			return true
		}
		for _, n := range s.Meta.Needs {
			switch strings.ToLower(strings.TrimSpace(n)) {
			case "network", "exec", "shell", "files", "cookies":
				return true
			}
		}
		return false
	}
	return strings.Contains(src, "sources:")
}

// hydrateCommunitySnapshot extracts the built-in offline market-snapshot.zip into
// <dataDir>/community-cache so catalog cards, previews, changelogs, and mock
// sandboxes work even with zero network connectivity.
func (a *app) hydrateCommunitySnapshot(force bool) bool {
	idx, ok := community.EmbeddedIndex()
	if !ok || len(idx.Widgets) == 0 {
		return false
	}

	if existingIdx, _, ok := a.readCommCacheIndex(); !ok || force {
		a.writeCommCacheIndex(idx)
	} else if len(existingIdx.Widgets) == 0 {
		a.writeCommCacheIndex(idx)
	}

	community.ForEachEmbeddedWidget(func(b community.WidgetBundle) bool {
		w := b.Detail.Manifest
		if w.ID == "" {
			return true
		}
		digest := commSourceDigest(w)
		if _, ok := a.readCommCacheDetail(w.ID, digest); !ok || force {
			a.writeCommCacheDetail(b.Detail, digest)
		}
		if len(b.PreviewLight) > 0 {
			dark := b.PreviewDark
			if len(dark) == 0 {
				dark = b.PreviewLight
			}
			if _, _, ok := a.readCommCachePreviewPNGs(w.ID, digest); !ok || force {
				a.writeCommCachePreviewPNGs(w.ID, digest, b.PreviewLight, dark)
			}
		}
		return true
	})
	if len(a.comm.items) == 0 || force {
		a.comm.repo = idx.Repo
		a.comm.items = communityCatalog(idx.Widgets)
	}
	return true
}

func (a *app) hydrateWidgetFromSnapshot(id, digest string) (light, dark []byte, ok bool) {
	b, found := community.EmbeddedWidget(id)
	if !found || commSourceDigest(b.Detail.Manifest) != digest {
		return nil, nil, false
	}
	if strings.TrimSpace(b.Detail.Source) != "" {
		if _, hasDetail := a.readCommCacheDetail(id, digest); !hasDetail {
			a.writeCommCacheDetail(b.Detail, digest)
		}
	}
	if len(b.PreviewLight) > 0 {
		d := b.PreviewDark
		if len(d) == 0 {
			d = b.PreviewLight
		}
		a.writeCommCachePreviewPNGs(id, digest, b.PreviewLight, d)
		return b.PreviewLight, d, true
	}
	return nil, nil, false
}

// renderSandboxWidgetPNGs autonomously renders both Light and Dark compressed
// previews directly from widget source (.js or .bar) with optional offline mock data.
func (a *app) renderSandboxWidgetPNGs(kind, name, src string, live bool) (lightImg, darkImg []byte, err error) {
	return a.renderSandboxWidgetWithMock(kind, name, src, nil, live)
}

func (a *app) renderSandboxWidgetWithMock(kind, name, src string, mockJSON []byte, live bool) (lightImg, darkImg []byte, err error) {
	if kind == "bar" || bar.IsBarSource(src) {
		rawL, rawD, err := a.renderBarSandboxPNGs(src, mockJSON, live)
		if err != nil {
			return nil, nil, err
		}
		if compL, cErr := compressPreviewBytes(rawL, 480, 84); cErr == nil && len(compL) > 0 {
			rawL = compL
		}
		if compD, cErr := compressPreviewBytes(rawD, 480, 84); cErr == nil && len(compD) > 0 {
			rawD = compD
		}
		return rawL, rawD, nil
	}
	imgL, imgD, err := a.renderJSSandboxImages(name, src, mockJSON, live)
	if err != nil {
		return nil, nil, err
	}
	compL, err := encodeCompressedJPEG(imgL, 480, 84)
	if err != nil {
		return nil, nil, err
	}
	compD, err := encodeCompressedJPEG(imgD, 480, 84)
	if err != nil {
		return nil, nil, err
	}
	return compL, compD, nil
}

func (a *app) renderBarSandboxPNGs(src string, mockJSON []byte, live bool) ([]byte, []byte, error) {
	sp, err := bar.Parse(src)
	if err != nil {
		return nil, nil, err
	}
	tmpDir, err := os.MkdirTemp("", "sb-comm-bar-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(tmpDir)

	var mockClient *http.Client
	offline := !live || a.set.Offline
	if cfg, ok := parseBarMockConfig(mockJSON); ok && !live {
		seedBarMockStorage(tmpDir, cfg.Storage)
		if len(cfg.HTTP) > 0 {
			mockClient = buildBarMockHTTPClient(cfg)
			// Safe offline mock client handles all HTTP without touching network.
			offline = false
		}
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		Client:  mockClient,
		DataDir: tmpDir,
		Offline: offline,
		Lang:    curLang(),
		Theme:   "light",
	})
	if err != nil {
		return nil, nil, err
	}
	defer inst.Close()

	wait := 1200 * time.Millisecond
	if mockClient != nil {
		wait = 2500 * time.Millisecond
	} else if live && !a.set.Offline {
		wait = 3500 * time.Millisecond
	}
	inst.WaitIdle(wait)

	vibrant := sp.Material == "glass" || sp.Material == "vibrancy"
	inst.SetAppearance("light", vibrant)
	lightSnap := inst.Snapshot()
	lightRes, err := barui.RenderPreview(lightSnap, barui.PreviewOptions{
		Dark:        false,
		Vibrancy:    vibrant,
		Scale:       2,
		Material:    sp.Material,
		LoadingText: tr("加载中…"),
		IconLookup:  icon,
	})
	if err != nil {
		return nil, nil, err
	}

	inst.SetAppearance("dark", vibrant)
	darkSnap := inst.Snapshot()
	darkRes, err := barui.RenderPreview(darkSnap, barui.PreviewOptions{
		Dark:        true,
		Vibrancy:    vibrant,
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

func (a *app) renderJSSandboxImages(name, src string, mockJSON []byte, live bool) (image.Image, image.Image, error) {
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

	// Use mock data when provided offline, else engine.Offline unless live opt-in.
	off := engine.Offline(meta.Sources)
	var netProbeData any
	if live && !a.set.Offline {
		off = a.fetchSandboxSources(ctx, meta)
	} else {
		if mocked, ok := parseJSMockSources(mockJSON); ok {
			off = mocked
		}
		netProbeData = parseJSMockNetProbe(mockJSON)
	}

	sc := store.Script{
		ID:     "preview-sandbox-" + commBytesDigest([]byte(src)),
		Name:   name,
		Source: src,
		Home:   true,
	}
	themeDependent := strings.Contains(src, "theme")
	var sharedRes engine.Result
	var sharedVals map[string]float64
	hasSharedRes := false

	renderOne := func(dark bool) (image.Image, error) {
		themeStr := "light"
		if dark {
			themeStr = "dark"
		}
		scratch := newSandboxApp(time.Now, true)
		var res engine.Result
		var vals map[string]float64
		if !themeDependent && hasSharedRes {
			res = sharedRes
			vals = sharedVals
		} else {
			_, vals = scratch.viewOf(sc.ID, meta.Dims)
			_, tzOff := time.Now().Zone()
			var runErr error
			res, runErr = s.Run(ctx, engine.Input{
				Sources:  off,
				NetProbe: netProbeData,
				Now:      time.Now(),
				TZOffset: tzOff,
				Lang:     lang,
				Theme:    themeStr,
				View:     vals,
			})
			if runErr != nil {
				return nil, runErr
			}
			if !themeDependent {
				sharedRes = res
				sharedVals = vals
				hasSharedRes = true
			}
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
		if res.Tiles != nil {
			cardW, cardH, span = 392, 400, 8
		}
		stageW := int(cardW) + 32
		stageH := int(cardH) + 32

		metaKey := lang + "\x00" + sc.ID + "\x00" + sc.Source
		scratch.metas[metaKey] = metaEntry{meta: meta}
		runKey := scratch.runKeyOf(sc.ID, sc, meta, vals)
		scratch.runs[runKey] = &runState{res: res}

		stageBG := style.Hex("#EAEFF6")
		if dark {
			stageBG = style.Hex("#0B0E14")
		}
		box := store.CardBox{Span: span, Height: cardH}

		var img image.Image
		barui.RunPreviewTester(func() {
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(brandDefault.theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(stageBG), style.Padding(16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					scratch.card(sc, box, span, cardW)
				})
			}, float32(stageW), float32(stageH))
			tt.SetDark(dark)
			tt.SetScale(2)
			tt.Frame()
			tt.Frame()
			img = tt.Image()
		})
		if img == nil {
			return nil, fmt.Errorf("failed to encode preview image")
		}
		return img, nil
	}

	lightImg, err := renderOne(false)
	if err != nil {
		return nil, nil, err
	}
	darkImg, err := renderOne(true)
	if err != nil {
		return nil, nil, err
	}
	return lightImg, darkImg, nil
}

func (a *app) updateCommPreviewBytes(key string, e *commPreviewEntry) {
	if e == nil {
		return
	}
	nextBytes := estimateCommImageBytes(e.light) + estimateCommImageBytes(e.dark)
	if a.comm.previews[key] == e {
		a.comm.previewBytes += nextBytes - e.bytes
		if a.comm.previewBytes < 0 {
			a.comm.previewBytes = 0
		}
	}
	e.bytes = nextBytes
	a.evictCommPreviewsLocked()
}

func (a *app) evictCommPreviewsLocked() {
	limit := commPreviewLimit()
	maxBytes := commPreviewMaxByteBudget()
	for len(a.comm.previewOrder) > 1 && (len(a.comm.previewOrder) > limit || a.comm.previewBytes > maxBytes) {
		ev := a.comm.previewOrder[0]
		copy(a.comm.previewOrder, a.comm.previewOrder[1:])
		a.comm.previewOrder = a.comm.previewOrder[:len(a.comm.previewOrder)-1]
		if old := a.comm.previews[ev]; old != nil {
			a.comm.previewBytes -= old.bytes
			if a.comm.previewBytes < 0 {
				a.comm.previewBytes = 0
			}
			delete(a.comm.previews, ev)
		}
	}
}

func (a *app) touchCommPreviewKey(key string) {
	for i, k := range a.comm.previewOrder {
		if k == key {
			copy(a.comm.previewOrder[i:], a.comm.previewOrder[i+1:])
			a.comm.previewOrder[len(a.comm.previewOrder)-1] = key
			a.evictCommPreviewsLocked()
			return
		}
	}
	a.comm.previewOrder = append(a.comm.previewOrder, key)
	a.evictCommPreviewsLocked()
}

func decodeThemePreview(lb, db []byte, wantDark, both bool) (lightImg, darkImg ui.ImageSource) {
	if both {
		return decodePNGImage(lb), decodePNGImage(db)
	}
	if wantDark {
		if len(db) > 0 {
			darkImg = decodePNGImage(db)
		}
		if darkImg == nil && len(lb) > 0 {
			lightImg = decodePNGImage(lb)
		}
		return lightImg, darkImg
	}
	if len(lb) > 0 {
		lightImg = decodePNGImage(lb)
	}
	if lightImg == nil && len(db) > 0 {
		darkImg = decodePNGImage(db)
	}
	return lightImg, darkImg
}

// Each mounted stage observes only its own entry. A thumbnail becoming ready
// must never invalidate the catalog (and start thumbnail work on unrelated cards).
func (a *app) communityPreviewView(w community.Widget, dark bool, draw func(*commPreviewEntry)) {
	e := a.ensureCommunityPreviewTheme(w, dark)
	if e == nil {
		draw(nil)
		return
	}
	e.viewers++
	ui.OnCleanup(func() {
		e.viewers--
		// A rapid scroll may unmount waiting work before a worker reaches it.
		// Let the bounded number already decoding finish and warm the LRU.
		if e.viewers == 0 && !e.running && e.cancel != nil {
			a.cancelCommPreview(w.ID+"@"+commSourceDigest(w), e)
			a.comm.previewQueue.dropCanceled()
		}
	})
	ui.DynamicOn(e.changed.Get, func(_ uint64) {
		// A theme switch during the first decode must also resolve the requested
		// variant. Never re-request just because a visible bitmap left the LRU.
		if e.fromCache && !e.loading && !e.attempted(dark) {
			a.fetchCommPreview(w, dark, true, e)
		}
		draw(e)
	})
}

func (e *commPreviewEntry) attempted(dark bool) bool {
	if dark {
		return e.triedDark
	}
	return e.triedLight
}

func (e *commPreviewEntry) image(dark bool) ui.ImageSource {
	if e == nil {
		return nil
	}
	if dark && e.dark != nil {
		return e.dark
	}
	if e.light != nil {
		return e.light
	}
	return e.dark
}

// An executor returns its result on the owning UI thread. Native windows use
// background work and postQuiet; headless callers may supply a deterministic dispatcher.
type commPreviewExecutor func(work func() commPreviewResult, apply func(commPreviewResult))

type commPreviewResult struct {
	light, dark ui.ImageSource
	err         string
}

const commPreviewWorkers = 4

// The queue is owned by the UI thread. Waiting for an available worker costs
// a small cancellable job, not one goroutine per card or per layout pass.
type commPreviewJob struct {
	ctx   context.Context
	start func(done func())
}
type commPreviewQueue struct {
	active int
	jobs   []commPreviewJob
}

func (q *commPreviewQueue) dropCanceled() {
	live := q.jobs[:0]
	for _, j := range q.jobs {
		if j.ctx.Err() == nil {
			live = append(live, j)
		}
	}
	clear(q.jobs[len(live):])
	q.jobs = live
}
func (q *commPreviewQueue) add(ctx context.Context, start func(func())) {
	q.jobs = append(q.jobs, commPreviewJob{ctx, start})
	q.pump()
}
func (q *commPreviewQueue) pump() {
	for q.active < commPreviewWorkers && len(q.jobs) > 0 {
		j := q.jobs[0]
		q.jobs[0] = commPreviewJob{}
		q.jobs = q.jobs[1:]
		if j.ctx.Err() != nil {
			continue
		}
		q.active++
		j.start(func() { q.active--; q.pump() })
	}
}

func (a *app) cancelCommPreview(key string, e *commPreviewEntry) {
	if e == nil || e.cancel == nil {
		return
	}
	e.cancel()
	e.cancel = nil
	e.loading = false
	if a.comm.previewLoading[key] == e {
		delete(a.comm.previewLoading, key)
	}
}
func (a *app) forgetCommPreview(key string) {
	a.cancelCommPreview(key, a.comm.previewLoading[key])
	a.comm.previewQueue.dropCanceled()
	if e := a.comm.previews[key]; e != nil {
		a.comm.previewBytes -= e.bytes
		e.bytes = 0
		delete(a.comm.previews, key)
	}
	for i, k := range a.comm.previewOrder {
		if k == key {
			a.comm.previewOrder = append(a.comm.previewOrder[:i], a.comm.previewOrder[i+1:]...)
			break
		}
	}
}

// Pending entries are distinct from the ready bitmap LRU. A resize/remount
// reattaches to the same decode even if other images have evicted their pixels.
func (a *app) ensureCommunityPreview(w community.Widget) *commPreviewEntry {
	return a.ensureCommunityPreviewTheme(w, pal().dark)
}
func (a *app) ensureCommunityPreviewTheme(w community.Widget, dark bool) *commPreviewEntry {
	if w.ID == "" {
		return nil
	}
	key := w.ID + "@" + commSourceDigest(w)
	if e := a.comm.previewLoading[key]; e != nil {
		return e
	}
	if e := a.comm.previews[key]; e != nil {
		a.touchCommPreviewKey(key)
		if e.fromCache && !e.attempted(dark) {
			a.fetchCommPreview(w, dark, true, e)
		}
		return e
	}
	e := &commPreviewEntry{changed: ui.NewSignal(uint64(0))}
	a.fetchCommPreview(w, dark, false, e)
	return e
}

func (a *app) fetchCommPreview(w community.Widget, dark, variant bool, e *commPreviewEntry) {
	digest := commSourceDigest(w)
	key := w.ID + "@" + digest
	if a.comm.previewLoading == nil {
		a.comm.previewLoading = make(map[string]*commPreviewEntry)
	}
	if a.comm.previewLoading[key] != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.loading = true
	e.cancel = cancel
	a.comm.previewLoading[key] = e
	cl, offline := a.communityClient(), a.communityOfflineBlocked()
	_ = a.commCacheDir() // initialize the cache path before dispatch
	work := func() commPreviewResult { return a.loadCommPreview(ctx, cl, offline, w, digest, dark, variant) }
	commit := func(r commPreviewResult) {
		// A route exit, explicitly regenerated image, or canceled waiter may
		// leave a completion on the main queue. Never revive the old bitmap.
		if ctx.Err() != nil || a.comm.previewLoading[key] != e {
			return
		}
		delete(a.comm.previewLoading, key)
		cancel()
		e.cancel = nil
		e.loading = false
		if dark {
			e.triedDark = true
		} else {
			e.triedLight = true
		}
		if r.light != nil {
			e.light = r.light
			e.triedLight = true
		}
		if r.dark != nil {
			e.dark = r.dark
			e.triedDark = true
		}
		e.fromCache = e.light != nil || e.dark != nil
		e.err = r.err
		if a.comm.previews == nil {
			a.comm.previews = make(map[string]*commPreviewEntry)
		}
		// A variant may have finished after its older ready bitmap was evicted.
		if a.comm.previews[key] != e {
			e.bytes = 0
		}
		a.comm.previews[key] = e
		a.touchCommPreviewKey(key)
		a.updateCommPreviewBytes(key, e)
		e.changed.Set(e.changed.Peek() + 1)
	}
	execute := a.comm.previewExecutor
	if execute == nil {
		if a.win == nil {
			commit(work())
			return
		}
		execute = func(work func() commPreviewResult, apply func(commPreviewResult)) {
			go func() { r := work(); a.postQuiet(func() { apply(r) }) }()
		}
	}
	a.comm.previewQueue.add(ctx, func(done func()) {
		e.running = true
		execute(work, func(r commPreviewResult) { e.running = false; commit(r); done() })
	})
}

func (a *app) loadCommPreview(ctx context.Context, cl *community.Client, offline bool, w community.Widget, digest string, wantDark, variant bool) commPreviewResult {
	if ctx.Err() != nil {
		return commPreviewResult{}
	}
	// Read only the requested cached file in the common case.
	if raw := a.readCommPreviewMode(w.ID, digest, wantDark); len(raw) > 0 && ctx.Err() == nil {
		if src := decodePNGImage(raw); src != nil {
			if wantDark {
				return commPreviewResult{dark: src}
			}
			return commPreviewResult{light: src}
		}
	}
	if ctx.Err() != nil {
		return commPreviewResult{}
	}
	if !variant {
		if raw := a.readCommPreviewMode(w.ID, digest, !wantDark); len(raw) > 0 && ctx.Err() == nil {
			if src := decodePNGImage(raw); src != nil {
				if wantDark {
					return commPreviewResult{light: src}
				}
				return commPreviewResult{dark: src}
			}
		}
	}
	if ctx.Err() != nil {
		return commPreviewResult{}
	}
	if lb, db, ok := a.hydrateWidgetFromSnapshot(w.ID, digest); ok && ctx.Err() == nil {
		light, dark := decodeThemePreview(lb, db, wantDark, false)
		if light != nil || dark != nil {
			return commPreviewResult{light: light, dark: dark}
		}
	}
	if variant || offline || ctx.Err() != nil || w.SBAListing != nil && w.PreviewURL == "" {
		return commPreviewResult{}
	}
	// At most two expensive render/fetch fallbacks in the four-worker pool.
	select {
	case commWorkerSlots <- struct{}{}:
		defer func() { <-commWorkerSlots }()
	case <-ctx.Done():
		return commPreviewResult{}
	}
	fetchRemotePreviews := func() (rawL, rawD []byte, ok bool) {
		if w.PreviewURL == "" {
			return nil, nil, false
		}
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		lBytes, errL := cl.FetchBytes(ctx, w.PreviewURL)
		if errL != nil || len(lBytes) < 32 {
			return nil, nil, false
		}
		var dBytes []byte
		if w.PreviewDarkURL != "" {
			if d2, errD := cl.FetchBytes(ctx, w.PreviewDarkURL); errD == nil && len(d2) >= 32 {
				dBytes = d2
			}
		}
		if w.SBAListing != nil {
			// These are authored resources used again at install/export.
			return lBytes, dBytes, true
		}
		if len(dBytes) == 0 {
			dBytes = lBytes
		}
		if detectPreviewImageExt(lBytes) != ".jpg" || len(lBytes) > 128*1024 {
			if compL, cErr := compressPreviewBytes(lBytes, 480, 84); cErr == nil && len(compL) > 0 && len(compL) < len(lBytes) {
				lBytes = compL
			}
		}
		if detectPreviewImageExt(dBytes) != ".jpg" || len(dBytes) > 128*1024 {
			if compD, cErr := compressPreviewBytes(dBytes, 480, 84); cErr == nil && len(compD) > 0 && len(compD) < len(dBytes) {
				dBytes = compD
			}
		}
		return lBytes, dBytes, true
	}

	cacheResult := func(lb, db []byte) commPreviewResult {
		if ctx.Err() != nil {
			return commPreviewResult{}
		}
		a.writeCommCachePreviewPNGs(w.ID, digest, lb, db)
		light, dark := decodeThemePreview(lb, db, wantDark, false)
		return commPreviewResult{light: light, dark: dark}
	}
	if lb, db, ok := fetchRemotePreviews(); ok {
		return cacheResult(lb, db)
	}
	if ctx.Err() != nil {
		return commPreviewResult{}
	}
	detail, ok := a.readCommCacheDetail(w.ID, digest)
	if !ok {
		fetchCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		var err error
		detail, err = cl.Get(fetchCtx, w.ID)
		if err != nil {
			return commPreviewResult{err: err.Error()}
		}
		if ctx.Err() != nil {
			return commPreviewResult{}
		}
		a.writeCommCacheDetail(detail, digest)
	}
	if detail.SBA != nil {
		return commPreviewResult{}
	}
	resolved, err := communitySourceSpec(detail)
	if ctx.Err() != nil || err != nil || !resolved.SupportsOS(caps.OS()) || len(detail.Mock) == 0 && widgetNeedsExternalAccess(w, detail.Source) {
		return commPreviewResult{}
	}
	lb, db, err := a.renderSandboxWidgetWithMock(w.Kind, w.Name, detail.Source, detail.Mock, false)
	if err != nil {
		return commPreviewResult{err: err.Error()}
	}
	return cacheResult(lb, db)
}

var commWorkerSlots = make(chan struct{}, 2)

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
	a.comm.sandboxUI = nil
	a.comm.sandboxDataOnly = false
	a.comm.sandboxJSScript = nil
	a.comm.sandboxJSRes = engine.Result{}
	a.comm.sandboxJSErr = ""
	a.comm.sandboxJSLoading = false
}

// ensureDetailSandbox boots an isolated local preview instance for /community/{id}
// so users can interact with .bar / .js components live BEFORE installing (using
// live network when opted in, else mock.json demo data when available).
func (a *app) ensureDetailSandbox(detail community.WidgetDetail) {
	liveStr := "offline"
	if a.comm.detailLiveNet && !a.set.Offline {
		liveStr = "live"
	} else if len(detail.Mock) > 0 {
		liveStr = "mock"
	}
	digest := commSourceDigest(detail.Manifest)
	key := fmt.Sprintf("%s|%s|%s|%d|%d|%s", caps.OS(), detail.Manifest.ID, digest, len(detail.Source), len(detail.Mock), liveStr)
	if a.comm.sandboxKey == key && (a.comm.sandboxDataOnly || a.comm.sandboxBarInst != nil || a.comm.sandboxJSScript != nil || a.comm.sandboxJSLoading || a.comm.sandboxJSErr != "") {
		return
	}
	a.closeCommunitySandbox()
	a.comm.sandboxKey = key
	if _, pure := sbaDataOnlyMeta(detail); pure {
		a.comm.sandboxDataOnly = true
		return
	}
	resolved, err := communitySourceSpec(detail)
	if err != nil {
		a.comm.sandboxJSErr = err.Error()
		return
	}
	if !resolved.SupportsOS(caps.OS()) {
		a.comm.sandboxJSErr = errUnsupported(resolved).Error()
		return
	}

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
		live := a.comm.detailLiveNet && !a.set.Offline
		offline := !live
		client := a.client
		if !live {
			if cfg, ok := parseBarMockConfig(detail.Mock); ok {
				seedBarMockStorage(tmpDir, cfg.Storage)
				if len(cfg.HTTP) > 0 {
					client = buildBarMockHTTPClient(cfg)
					offline = false
				}
			}
		}
		inst, err := bar.NewInstance(sp, bar.Options{
			Client:  client,
			DataDir: tmpDir,
			Offline: offline,
			Lang:    curLang(),
			Theme:   "light",
			OnUpdate: func(bar.Snapshot) {
				a.post(func() {})
			},
			OnDetailParams: func(any) bool {
				// Stay inside the preview, including when this package is installed.
				a.post(func() {
					if a.comm.sandboxTmpDir == tmpDir && a.comm.sandboxKey == key {
						a.comm.detailSurface = "detail"
					}
				})
				return true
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
		a.comm.sandboxUI = newSandboxApp(a.now, !live)
		a.comm.sandboxUI.client = client
		a.comm.sandboxUI.set.Lang = a.set.Lang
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
	var mockBytes []byte
	if a.comm.detail != nil {
		mockBytes = a.comm.detail.Mock
	}
	a.comm.sandboxJSLoading = true
	a.comm.sandboxJSErr = ""
	key := a.comm.sandboxKey
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		var sources map[string]json.RawMessage
		var netProbeData any
		if live && len(s.Meta.Sources) > 0 {
			sources = a.fetchSandboxSources(ctx, s.Meta)
		} else {
			if mocked, ok := parseJSMockSources(mockBytes); ok {
				sources = mocked
			} else {
				sources = engine.Offline(s.Meta.Sources)
			}
			netProbeData = parseJSMockNetProbe(mockBytes)
		}
		themeName := "light"
		if curThemeMode() == themeDark {
			themeName = "dark"
		}
		_, tzOff := a.now().Zone()
		res, err := s.Run(ctx, engine.Input{
			Sources:  sources,
			NetProbe: netProbeData,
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

// capturePublishPreviews renders compressed Light + Dark previews directly from
// the source currently in the publish form, without touching any files or installed state.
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
	var mockBytes []byte
	if rawMock := strings.TrimSpace(a.comm.pubMock); rawMock != "" && json.Valid([]byte(rawMock)) {
		mockBytes = []byte(rawMock)
	}
	a.comm.pubCapBusy = true
	run := func() {
		lb, db, err := a.publishScreenshots(kind, name, src, mockBytes, !a.set.Offline && len(mockBytes) == 0)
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

// Detail uses one larger bitmap outside the thumbnail LRU. Resizing the
// window reuses it. Late completions cannot replace a newer theme or route.
type communityScreenshot struct {
	key   string
	image *ui.Signal[ui.ImageSource]
}

func (a *app) detailScreenshot(m community.Widget, dark bool, thumb ui.ImageSource) ui.ImageSource {
	digest := commSourceDigest(m)
	key := fmt.Sprintf("%s@%s:%t", m.ID, digest, dark)
	if shot := a.comm.detailScreenshot; shot != nil && shot.key == key {
		return shot.image.Get()
	}
	shot := &communityScreenshot{key, ui.NewSignal[ui.ImageSource](thumb)}
	a.comm.detailScreenshot = shot
	work := func() ui.ImageSource {
		raw := a.readCommPreviewMode(m.ID, digest, dark)
		if len(raw) == 0 {
			raw = a.readCommPreviewMode(m.ID, digest, !dark)
		}
		return decodePreviewScaled(raw, 1280)
	}
	apply := func(src ui.ImageSource) {
		if src != nil && a.comm.detailScreenshot == shot {
			shot.image.Set(src)
		}
	}
	if a.win == nil {
		apply(work())
	} else {
		go func() { src := work(); a.postQuiet(func() { apply(src) }) }()
	}
	return shot.image.Get()
}
