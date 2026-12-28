package barui

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/kubai"
)

// TrayIconKind classifies the source format of a .bar tray icon specification.
type TrayIconKind string

const (
	TrayIconEmpty   TrayIconKind = "empty"
	TrayIconLucide  TrayIconKind = "lucide"
	TrayIconKubai   TrayIconKind = "kubai"
	TrayIconSVG     TrayIconKind = "svg"
	TrayIconDataURL TrayIconKind = "data-url"
	TrayIconRemote  TrayIconKind = "remote"
)

const (
	trayIconDefaultSize = 36 // 2x Retina for 18pt macOS menubar
	trayIconMinSize     = 16
	trayIconMaxSize     = 128
	trayIconCacheLimit  = 128
)

// TrayIconOptions configures menubar tray icon rasterization and async loading.
type TrayIconOptions struct {
	Size         int
	Template     bool
	Ink          color.NRGBA
	IconLookup   func(name string) *ui.SVG
	Client       *http.Client
	CacheDir     string
	Referer      string
	Offline      bool
	AllowNetwork bool // When true (headless MCP preview/prepare), wait synchronously for remote URLs.
	OnReady      func(pngBytes []byte)
}

// TrayIconResult describes the outcome of rendering or validating a tray icon.
type TrayIconResult struct {
	PNG      []byte
	Kind     TrayIconKind
	Width    int
	Height   int
	Template bool
	Pending  bool
	Err      error
}

type trayIconWaiter struct {
	fn func([]byte)
}

var (
	trayIconMu         sync.Mutex
	trayIconCache      = map[string][]byte{}
	trayIconCacheOrder []string
	trayIconInFlight   = map[string][]*trayIconWaiter{}
	trayIconFailedAt   = map[string]time.Time{}
)

// ClearTrayIconCache clears the in-memory tray icon PNG cache (primarily for tests).
func ClearTrayIconCache() {
	trayIconMu.Lock()
	defer trayIconMu.Unlock()
	trayIconCache = map[string][]byte{}
	trayIconCacheOrder = nil
	trayIconFailedAt = map[string]time.Time{}
}

// ClassifyTrayIcon determines whether raw is empty, inline SVG, raster data URL,
// remote http(s) URL, or a Lucide icon name.
func ClassifyTrayIcon(raw string) TrayIconKind {
	s := strings.TrimSpace(raw)
	if s == "" {
		return TrayIconEmpty
	}
	if strings.HasPrefix(s, "kubai:") {
		return TrayIconKubai
	}
	ls := strings.ToLower(s)
	if strings.HasPrefix(ls, "<svg") || strings.HasPrefix(ls, "svg:") || strings.HasPrefix(ls, "data:image/svg+xml") {
		return TrayIconSVG
	}
	if strings.HasPrefix(ls, "data:image/") {
		return TrayIconDataURL
	}
	if isRemoteImageURL(s) {
		return TrayIconRemote
	}
	return TrayIconLucide
}

// ExtractTraySVG extracts raw SVG markup from inline <svg>, svg:..., or
// data:image/svg+xml strings.
func ExtractTraySVG(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	ls := strings.ToLower(s)
	switch {
	case strings.HasPrefix(ls, "<svg"):
		return s, true
	case strings.HasPrefix(ls, "svg:"):
		inner := strings.TrimSpace(s[4:])
		if strings.HasPrefix(strings.ToLower(inner), "<svg") {
			return inner, true
		}
		return "", false
	case strings.HasPrefix(ls, "data:image/svg+xml"):
		comma := strings.IndexByte(s, ',')
		if comma < 0 {
			return "", false
		}
		header := strings.ToLower(s[:comma])
		payload := s[comma+1:]
		if strings.Contains(header, ";base64") {
			b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(payload))
			if err != nil || len(b) == 0 {
				return "", false
			}
			return strings.TrimSpace(string(b)), true
		}
		if unesc, err := url.PathUnescape(payload); err == nil {
			return strings.TrimSpace(unesc), true
		}
		return strings.TrimSpace(payload), true
	default:
		return "", false
	}
}

// ParseTraySVG parses an inline SVG / data:image/svg+xml tray icon into a *ui.SVG.
func ParseTraySVG(raw string) (*ui.SVG, error) {
	markup, ok := ExtractTraySVG(raw)
	if !ok || markup == "" {
		return nil, errors.New("not a valid inline SVG or SVG data URL")
	}
	svg := ParseSVG(markup)
	if svg == nil {
		return nil, errors.New("failed to parse custom SVG markup")
	}
	return svg, nil
}

func normalizeTraySize(size int) int {
	if size <= 0 {
		return trayIconDefaultSize
	}
	if size < trayIconMinSize {
		return trayIconMinSize
	}
	if size > trayIconMaxSize {
		return trayIconMaxSize
	}
	return size
}

func normalizeTrayInk(ink color.NRGBA) color.NRGBA {
	if ink.A == 0 {
		return color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	}
	return ink
}

func trayIconCacheKey(raw string, size int, template bool, ink color.NRGBA) string {
	return raw + "\x00" + strconv.Itoa(size) + "\x00" + strconv.FormatBool(template) + "\x00" +
		fmt.Sprintf("%02x%02x%02x%02x", ink.R, ink.G, ink.B, ink.A)
}

func lookupTrayIconCache(key string) ([]byte, bool) {
	trayIconMu.Lock()
	defer trayIconMu.Unlock()
	if b, ok := trayIconCache[key]; ok {
		return b, true
	}
	return nil, false
}

func putTrayIconCache(key string, pngBytes []byte) {
	if len(pngBytes) == 0 {
		return
	}
	trayIconMu.Lock()
	defer trayIconMu.Unlock()
	if _, exists := trayIconCache[key]; !exists {
		trayIconCacheOrder = append(trayIconCacheOrder, key)
	}
	trayIconCache[key] = pngBytes
	for len(trayIconCacheOrder) > trayIconCacheLimit {
		ev := trayIconCacheOrder[0]
		trayIconCacheOrder = trayIconCacheOrder[1:]
		delete(trayIconCache, ev)
	}
}

// RenderTrayIcon converts a Lucide icon name, custom inline SVG, raster data URL,
// or remote http(s) URL into a menubar-ready PNG byte slice.
//
// In live UI mode (AllowNetwork == false), remote URLs never block the caller:
// they return Pending=true immediately and deliver the rendered PNG via OnReady
// on a background goroutine (backed by both RAM and persistent disk cache).
func RenderTrayIcon(ctx context.Context, raw string, opts TrayIconOptions) TrayIconResult {
	kind := ClassifyTrayIcon(raw)
	size := normalizeTraySize(opts.Size)
	ink := normalizeTrayInk(opts.Ink)
	res := TrayIconResult{
		Kind:     kind,
		Width:    size,
		Height:   size,
		Template: opts.Template,
	}
	if kind == TrayIconEmpty {
		res.Err = errors.New("empty tray icon")
		return res
	}

	key := trayIconCacheKey(strings.TrimSpace(raw), size, opts.Template, ink)
	if cached, ok := lookupTrayIconCache(key); ok {
		res.PNG = cached
		return res
	}

	switch kind {
	case TrayIconLucide, TrayIconKubai:
		name := strings.TrimPrefix(strings.TrimSpace(raw), "lucide:")
		var svg *ui.SVG
		if kind == TrayIconKubai {
			tint := mygostyle.RGB(ink.R, ink.G, ink.B)
			if !opts.Template && tint == mygostyle.RGB(0, 0, 0) {
				tint = mygostyle.Hex("#23537A")
			}
			svg = kubai.SVG(name, tint)
		} else if opts.IconLookup != nil {
			svg = opts.IconLookup(name)
		}
		if svg == nil {
			svg = DefaultIcon(name)
		}
		if svg == nil {
			res.Err = fmt.Errorf("unknown icon %q", raw)
			return res
		}
		pngBytes, err := renderSVGToTrayPNG(svg, size, opts.Template, ink)
		if err != nil {
			res.Err = err
			return res
		}
		putTrayIconCache(key, pngBytes)
		res.PNG = pngBytes
		return res

	case TrayIconSVG:
		svg, err := ParseTraySVG(raw)
		if err != nil {
			res.Err = err
			return res
		}
		pngBytes, err := renderSVGToTrayPNG(svg, size, opts.Template, ink)
		if err != nil {
			res.Err = err
			return res
		}
		putTrayIconCache(key, pngBytes)
		res.PNG = pngBytes
		return res

	case TrayIconDataURL:
		rawBytes := decodeDataURLBytes(strings.TrimSpace(raw))
		if len(rawBytes) == 0 {
			res.Err = errors.New("invalid base64 image data URL")
			return res
		}
		pngBytes, err := RenderRawBytesToTrayPNG(rawBytes, size, opts.Template, ink)
		if err != nil {
			res.Err = err
			return res
		}
		putTrayIconCache(key, pngBytes)
		res.PNG = pngBytes
		return res

	case TrayIconRemote:
		rawURL := strings.TrimSpace(raw)
		referer := opts.Referer
		if referer == "" {
			referer = imageRequestReferer(rawURL, nil)
		}
		if opts.AllowNetwork {
			if ctx == nil {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(context.Background(), barImageTimeout)
				defer cancel()
			}
			pngBytes, err := fetchAndRenderRemoteTrayIcon(ctx, opts.Client, opts.CacheDir, rawURL, referer, size, opts.Template, ink, opts.Offline)
			if err != nil {
				res.Err = err
				return res
			}
			putTrayIconCache(key, pngBytes)
			res.PNG = pngBytes
			return res
		}

		// Live UI path: never block on disk or network; fetch asynchronously and
		// notify opts.OnReady once decoded.
		if opts.Offline && opts.CacheDir == "" {
			res.Err = errOfflineCacheMiss
			return res
		}
		started := requestAsyncTrayIcon(key, func() ([]byte, error) {
			bctx, cancel := context.WithTimeout(context.Background(), barImageTimeout)
			defer cancel()
			return fetchAndRenderRemoteTrayIcon(bctx, opts.Client, opts.CacheDir, rawURL, referer, size, opts.Template, ink, opts.Offline)
		}, opts.OnReady)
		if started {
			res.Pending = true
		}
		return res
	}

	res.Err = errors.New("unsupported tray icon format")
	return res
}

func requestAsyncTrayIcon(key string, work func() ([]byte, error), onReady func([]byte)) bool {
	trayIconMu.Lock()
	if cached, ok := trayIconCache[key]; ok {
		trayIconMu.Unlock()
		if onReady != nil {
			onReady(cached)
		}
		return false
	}
	if failedAt, failed := trayIconFailedAt[key]; failed && time.Since(failedAt) < barImageFailBackoff {
		trayIconMu.Unlock()
		return false
	}
	var w *trayIconWaiter
	if onReady != nil {
		w = &trayIconWaiter{fn: onReady}
	}
	if waiters, pending := trayIconInFlight[key]; pending {
		if w != nil {
			trayIconInFlight[key] = append(waiters, w)
		}
		trayIconMu.Unlock()
		return true
	}
	if w != nil {
		trayIconInFlight[key] = []*trayIconWaiter{w}
	} else {
		trayIconInFlight[key] = nil
	}
	trayIconMu.Unlock()

	go func() {
		imgFetchSem <- struct{}{}
		pngBytes, err := work()
		<-imgFetchSem

		trayIconMu.Lock()
		waiters := trayIconInFlight[key]
		delete(trayIconInFlight, key)
		if err == nil && len(pngBytes) > 0 {
			delete(trayIconFailedAt, key)
			if _, exists := trayIconCache[key]; !exists {
				trayIconCacheOrder = append(trayIconCacheOrder, key)
			}
			trayIconCache[key] = pngBytes
			for len(trayIconCacheOrder) > trayIconCacheLimit {
				ev := trayIconCacheOrder[0]
				trayIconCacheOrder = trayIconCacheOrder[1:]
				delete(trayIconCache, ev)
			}
		} else if !errors.Is(err, errOfflineCacheMiss) {
			trayIconFailedAt[key] = time.Now()
		}
		trayIconMu.Unlock()

		if err == nil && len(pngBytes) > 0 {
			for _, w := range waiters {
				if w != nil && w.fn != nil {
					w.fn(pngBytes)
				}
			}
		}
	}()
	return true
}

func fetchAndRenderRemoteTrayIcon(ctx context.Context, client *http.Client, cacheDir, rawURL, referer string, size int, template bool, ink color.NRGBA, offline bool) ([]byte, error) {
	if raw := readDiskCache(cacheDir, rawURL, referer, offline); len(raw) > 0 {
		if pngBytes, err := RenderRawBytesToTrayPNG(raw, size, template, ink); err == nil {
			return pngBytes, nil
		}
	}
	if offline {
		return nil, errOfflineCacheMiss
	}
	raw, err := fetchRemoteBarImageBytes(ctx, client, rawURL, referer, nil)
	if err != nil {
		if stale := readDiskCache(cacheDir, rawURL, referer, true); len(stale) > 0 {
			if pngBytes, derr := RenderRawBytesToTrayPNG(stale, size, template, ink); derr == nil {
				return pngBytes, nil
			}
		}
		return nil, err
	}
	pngBytes, err := RenderRawBytesToTrayPNG(raw, size, template, ink)
	if err != nil {
		return nil, err
	}
	writeDiskCache(cacheDir, rawURL, referer, raw)
	return pngBytes, nil
}

// RenderRawBytesToTrayPNG converts raw SVG, PNG, JPEG, GIF, or WebP bytes into
// a menubar-sized PNG (normalized to monochrome alpha mask when template=true).
func RenderRawBytesToTrayPNG(raw []byte, size int, template bool, ink color.NRGBA) ([]byte, error) {
	size = normalizeTraySize(size)
	ink = normalizeTrayInk(ink)
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errors.New("empty icon bytes")
	}
	// Sniff SVG payload (supports XML prolog or direct <svg tag).
	head := trimmed
	if len(head) > 256 {
		head = head[:256]
	}
	lowerHead := strings.ToLower(string(head))
	if strings.Contains(lowerHead, "<svg") {
		svg := ParseSVG(string(trimmed))
		if svg == nil {
			return nil, errors.New("failed to parse SVG bytes")
		}
		return renderSVGToTrayPNG(svg, size, template, ink)
	}
	img, _, err := image.Decode(bytes.NewReader(trimmed))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	dst := rasterToTrayNRGBA(img, size, template, ink)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderSVGToTrayPNG(svg *ui.SVG, size int, template bool, ink color.NRGBA) ([]byte, error) {
	if svg == nil {
		return nil, errors.New("nil SVG")
	}
	rgba := svg.Image(size, size, ink)
	if rgba == nil {
		return nil, errors.New("SVG rasterization returned nil image")
	}
	var out image.Image = rgba
	if template {
		out = normalizeTemplateAlpha(rgba, ink)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// normalizeTemplateAlpha turns any non-transparent pixels of img into solid ink
// while preserving anti-aliased alpha edges, ensuring macOS template mode renders
// crisp monochrome glyphs even if the source SVG used colored fills/strokes.
func normalizeTemplateAlpha(img image.Image, ink color.NRGBA) *image.NRGBA {
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			_, _, _, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			a := uint8(a16 >> 8)
			if a == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: a})
		}
	}
	return dst
}

// rasterToTrayNRGBA scales src proportionally with bilinear filtering into a
// size×size transparent canvas with subtle optical padding, and optionally
// converts it into a monochrome template mask.
func rasterToTrayNRGBA(src image.Image, size int, template bool, ink color.NRGBA) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	if sw <= 0 || sh <= 0 {
		return dst
	}

	pad := size / 18
	if pad < 1 && size >= 24 {
		pad = 1
	}
	avail := size - 2*pad
	if avail < 1 {
		avail = size
		pad = 0
	}
	scale := math.Min(float64(avail)/float64(sw), float64(avail)/float64(sh))
	dw := int(math.Round(float64(sw) * scale))
	dh := int(math.Round(float64(sh) * scale))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	ox := (size - dw) / 2
	oy := (size - dh) / 2

	// Sample source into resized NRGBA using bilinear interpolation.
	for dy := 0; dy < dh; dy++ {
		fy := (float64(dy)+0.5)*float64(sh)/float64(dh) - 0.5
		y0 := int(math.Floor(fy))
		y1 := y0 + 1
		wy := fy - float64(y0)
		if y0 < 0 {
			y0 = 0
		}
		if y1 >= sh {
			y1 = sh - 1
		}
		for dx := 0; dx < dw; dx++ {
			fx := (float64(dx)+0.5)*float64(sw)/float64(dw) - 0.5
			x0 := int(math.Floor(fx))
			x1 := x0 + 1
			wx := fx - float64(x0)
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= sw {
				x1 = sw - 1
			}
			c00 := color.NRGBAModel.Convert(src.At(sb.Min.X+x0, sb.Min.Y+y0)).(color.NRGBA)
			c10 := color.NRGBAModel.Convert(src.At(sb.Min.X+x1, sb.Min.Y+y0)).(color.NRGBA)
			c01 := color.NRGBAModel.Convert(src.At(sb.Min.X+x0, sb.Min.Y+y1)).(color.NRGBA)
			c11 := color.NRGBAModel.Convert(src.At(sb.Min.X+x1, sb.Min.Y+y1)).(color.NRGBA)

			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy

			a := w00*float64(c00.A) + w10*float64(c10.A) + w01*float64(c01.A) + w11*float64(c11.A)
			if a < 0.5 {
				continue
			}
			// Premultiply-weighted RGB blend to avoid dark halos around transparent edges.
			wa00 := w00 * float64(c00.A)
			wa10 := w10 * float64(c10.A)
			wa01 := w01 * float64(c01.A)
			wa11 := w11 * float64(c11.A)
			r := (wa00*float64(c00.R) + wa10*float64(c10.R) + wa01*float64(c01.R) + wa11*float64(c11.R)) / a
			g := (wa00*float64(c00.G) + wa10*float64(c10.G) + wa01*float64(c01.G) + wa11*float64(c11.G)) / a
			bl := (wa00*float64(c00.B) + wa10*float64(c10.B) + wa01*float64(c01.B) + wa11*float64(c11.B)) / a

			dst.SetNRGBA(ox+dx, oy+dy, color.NRGBA{
				R: clampByte(r),
				G: clampByte(g),
				B: clampByte(bl),
				A: clampByte(a),
			})
		}
	}

	if !template {
		return dst
	}

	// Determine whether the scaled image already uses transparency.
	transparentCount := 0
	total := dw * dh
	for y := oy; y < oy+dh; y++ {
		for x := ox; x < ox+dw; x++ {
			if dst.NRGBAAt(x, y).A < 230 {
				transparentCount++
			}
		}
	}
	hasAlpha := total > 0 && float64(transparentCount)/float64(total) >= 0.05

	if hasAlpha {
		return normalizeTemplateAlpha(dst, ink)
	}

	// Opaque raster logo (e.g. JPEG or solid-background PNG): derive alpha mask
	// from luminance relative to the corner background tone.
	corners := []color.NRGBA{
		dst.NRGBAAt(ox, oy),
		dst.NRGBAAt(ox+dw-1, oy),
		dst.NRGBAAt(ox, oy+dh-1),
		dst.NRGBAAt(ox+dw-1, oy+dh-1),
	}
	var cornerLuma float64
	for _, c := range corners {
		cornerLuma += 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	cornerLuma /= 4.0
	lightBG := cornerLuma >= 128

	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := oy; y < oy+dh; y++ {
		for x := ox; x < ox+dw; x++ {
			c := dst.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			luma := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
			var mask float64
			if lightBG {
				// White/light background becomes transparent; darker foreground becomes opaque ink.
				mask = (246.0 - luma) * 1.18
			} else {
				// Dark background becomes transparent; brighter foreground becomes opaque ink.
				mask = (luma - 12.0) * 1.18
			}
			a := clampByte(mask * float64(c.A) / 255.0)
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: a})
			}
		}
	}
	return out
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// ValidateTrayIcon checks whether raw is a syntactically valid tray icon
// specification without performing network I/O.
func ValidateTrayIcon(raw string, iconLookup func(string) *ui.SVG) (TrayIconKind, error) {
	kind := ClassifyTrayIcon(raw)
	switch kind {
	case TrayIconEmpty:
		return kind, nil
	case TrayIconSVG:
		_, err := ParseTraySVG(raw)
		return kind, err
	case TrayIconDataURL:
		b := decodeDataURLBytes(strings.TrimSpace(raw))
		if len(b) == 0 {
			return kind, errors.New("invalid base64 image data URL")
		}
		if _, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil {
			return kind, fmt.Errorf("invalid raster image data URL: %w", err)
		}
		return kind, nil
	case TrayIconRemote:
		return kind, nil
	case TrayIconKubai:
		if !kubai.Has(raw) {
			return kind, fmt.Errorf("unknown Kubai icon %q", raw)
		}
		return kind, nil
	case TrayIconLucide:
		name := strings.TrimPrefix(strings.TrimSpace(raw), "lucide:")
		if iconLookup != nil && iconLookup(name) != nil {
			return kind, nil
		}
		if DefaultIcon(name) != nil {
			return kind, nil
		}
		return kind, fmt.Errorf("unknown icon %q", name)
	default:
		return kind, errors.New("unsupported tray icon format")
	}
}

// RenderTrayIconInline renders a .bar tray icon (Lucide, inline SVG, raster
// data URL, or async remote URL) inside in-app preview strips or desktop
// floating capsules.
func RenderTrayIconInline(raw string, template bool, size float32, fg mygostyle.Color, iconLookup func(string) *ui.SVG, opts RenderOptions) {
	kind := ClassifyTrayIcon(raw)
	switch kind {
	case TrayIconKubai:
		if kubai.View(raw, kubai.Options{Size: size, Color: fg}).Valid() {
			return
		}
	case TrayIconSVG:
		if svg, err := ParseTraySVG(raw); err == nil && svg != nil {
			ui.Icon(svg).Style(mygostyle.FontSize(size), mygostyle.TextColor(fg))
			return
		}
	case TrayIconDataURL, TrayIconRemote:
		ink := color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A}
		px := int(math.Round(float64(size) * 2))
		if px < 24 {
			px = 24
		}
		if kind == TrayIconDataURL {
			cacheKey := fmt.Sprintf("tray-inline\x00%s\x00%d\x00%v\x00%02x%02x%02x", raw, px, template, ink.R, ink.G, ink.B)
			imgSrc, ok := lookupImageCache(cacheKey)
			if !ok {
				res := RenderTrayIcon(context.Background(), raw, TrayIconOptions{
					Size:     px,
					Template: template,
					Ink:      ink,
				})
				if res.Err == nil && len(res.PNG) > 0 {
					if decoded, err := ui.DecodeImage(res.PNG); err == nil {
						imgCacheMu.Lock()
						putImageCacheLocked(cacheKey, decoded)
						imgCacheMu.Unlock()
						imgSrc = decoded
						ok = true
					}
				}
			}
			if ok && imgSrc != nil {
				ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Contain).Style(
					mygostyle.Width(size), mygostyle.Height(size),
				)
				return
			}
		} else {
			// Remote icon: delegate to async cached renderImage so UI never blocks.
			th := ThemeFor(fg.R > 128, false)
			node := &bar.Node{
				Type: "Image",
				Props: map[string]any{
					"src":         strings.TrimSpace(raw),
					"width":       float64(size),
					"height":      float64(size),
					"radius":      float64(3),
					"fit":         "contain",
					"placeholder": "transparent",
				},
			}
			renderImage(node, th, opts, renderState{pal: th.Palette(), imgSeq: new(int)})
			return
		}
	}

	// Lucide or fallback icon.
	name := strings.TrimPrefix(strings.TrimSpace(raw), "lucide:")
	var svg *ui.SVG
	if iconLookup != nil {
		svg = iconLookup(name)
	}
	if svg == nil {
		svg = DefaultIcon(name)
	}
	if svg != nil {
		ui.Icon(svg).Style(mygostyle.FontSize(size), mygostyle.TextColor(fg))
	}
}
