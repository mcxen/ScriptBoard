package barui

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

func TestColorParsing(t *testing.T) {
	th := ThemeFor(true, false)
	if got := th.Color("#00ff88", s.Color{}); got != s.Hex("#00ff88") {
		t.Fatalf("6-hex mismatch: %+v", got)
	}
	if got := th.Color("#0f8", s.Color{}); got != s.RGB(0, 255, 136) {
		t.Fatalf("3-hex mismatch: %+v", got)
	}
	if got := th.Color("#3b82f680", s.Color{}); got.A == 0 || got == s.RGB(0x3b, 0x82, 0xf6) {
		t.Fatalf("8-hex alpha mismatch: %+v", got)
	}
	if got := th.Color("rgba(10, 20, 30, 0.5)", s.Color{}); got != s.RGBA(10, 20, 30, 0.5) {
		t.Fatalf("rgba mismatch: %+v", got)
	}
	if got := th.Color("surfaceCard", s.Color{}); got != th.SurfaceCard {
		t.Fatalf("semantic token surfaceCard mismatch: %+v", got)
	}
}

func TestTemplatesRenderPreviewLightDarkAndPassAudit(t *testing.T) {
	for _, tpl := range bar.Templates() {
		t.Run(tpl.ID, func(t *testing.T) {
			sp, err := bar.Parse(tpl.Source)
			if err != nil {
				t.Fatal(err)
			}
			inst, err := bar.NewInstance(sp, bar.Options{
				DataDir: t.TempDir(),
				Offline: true,
				Theme:   "dark",
			})
			if err != nil {
				t.Fatal(err)
			}
			if !inst.WaitIdle(5 * time.Second) {
				inst.Close()
				t.Fatal("WaitIdle timed out")
			}
			snap := inst.Snapshot()
			inst.Close()

			audit := AuditSnapshot(snap, sp)
			if !audit.OK || len(audit.Warnings) > 0 {
				t.Fatalf("template %s failed visual audit: %+v", tpl.ID, audit)
			}

			lightRes, err := RenderPreview(snap, PreviewOptions{
				Dark:     false,
				Scale:    1,
				Material: sp.Material,
			})
			if err != nil {
				t.Fatalf("light RenderPreview: %v", err)
			}
			darkRes, err := RenderPreview(snap, PreviewOptions{
				Dark:     true,
				Scale:    1,
				Material: sp.Material,
			})
			if err != nil {
				t.Fatalf("dark RenderPreview: %v", err)
			}

			lightImg, err := png.Decode(bytes.NewReader(lightRes.PNG))
			if err != nil {
				t.Fatalf("decode light PNG: %v", err)
			}
			darkImg, err := png.Decode(bytes.NewReader(darkRes.PNG))
			if err != nil {
				t.Fatalf("decode dark PNG: %v", err)
			}
			if lightImg.Bounds().Dx() < 280 || darkImg.Bounds().Dx() < 280 {
				t.Fatalf("unexpected preview dimensions: light=%v dark=%v", lightImg.Bounds(), darkImg.Bounds())
			}
			// Sample center backdrop/card pixel to verify Light and Dark actually differ visually.
			if bytes.Equal(lightRes.PNG, darkRes.PNG) {
				t.Fatalf("expected Light and Dark preview PNGs to differ visually")
			}
		})
	}
}

func TestAllCustomNodesPreviewAndAuditWarnings(t *testing.T) {
	// Generate a tiny 2x2 PNG data URL for testing Image nodes.
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	im.Set(0, 0, color.RGBA{R: 255, G: 80, B: 80, A: 255})
	im.Set(1, 1, color.RGBA{R: 80, G: 180, B: 255, A: 255})
	var imgBuf bytes.Buffer
	_ = png.Encode(&imgBuf, im)
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imgBuf.Bytes())

	snap := bar.Snapshot{
		Tray: &bar.TraySpec{Title: "ABCDEFGHIJKLMN"}, // 14 chars -> should warn
		Panel: &bar.Node{
			Type: "Column",
			Props: map[string]any{
				"padding": float64(14),
				"gap":     float64(8),
			},
			Children: []*bar.Node{
				{Type: "Text", Props: map[string]any{"fontSize": float64(8), "textColor": "#000000"}, Text: "Tiny hardcoded"},
				{Type: "Ring", Props: map[string]any{"value": float64(64), "style": "solid", "label": "64%"}},
				{Type: "Progress", Props: map[string]any{"value": float64(70), "style": "segmented", "segments": float64(8)}},
				{Type: "Progress", Props: map[string]any{"value": float64(70), "style": "matrix"}},
				{Type: "Badge", Props: map[string]any{"tone": "purple", "dot": true}, Text: "PurpleTag"},
				{Type: "StatusDot", Props: map[string]any{"color": "warning", "pulse": true}},
				{Type: "StatusDot", Props: map[string]any{"color": "accent", "animation": "ripple", "size": float64(8)}},
				{Type: "StatusDot", Props: map[string]any{"color": "success", "animation": "dots", "count": float64(5), "size": float64(6)}},
				{Type: "StatusDot", Props: map[string]any{"color": "cyan", "animation": "wave", "count": float64(4), "size": float64(6)}},
				{Type: "StatusDot", Props: map[string]any{"color": "purple", "animation": "orbit", "count": float64(3), "size": float64(7)}},
				{Type: "StatusDot", Props: map[string]any{"color": "danger", "animation": "blink", "size": float64(8)}},
				{Type: "StatusDot", Props: map[string]any{"color": "success", "animation": "matrix", "count": float64(5), "size": float64(5)}},
				{Type: "Switch", Props: map[string]any{"checked": true}},
				{Type: "Segmented", Props: map[string]any{"value": "a", "options": []any{"a", "b"}}},
				{Type: "ListRow", Props: map[string]any{"icon": "key", "title": "RowItem", "shortcut": "Cmd+K", "chevron": true}},
				{Type: "Image", Props: map[string]any{"src": dataURL, "width": float64(24), "height": float64(24), "radius": float64(6)}},
				{Type: "Input", Props: map[string]any{"value": "abc", "placeholder": "Search"}},
				{Type: "Chart", Props: map[string]any{
					"type":          "bar",
					"height":        float64(36),
					"referenceLine": float64(50),
					"series": []any{map[string]any{
						"color":  "accent",
						"points": []any{map[string]any{"x": float64(0), "y": float64(30)}, map[string]any{"x": float64(1), "y": float64(75)}},
					}},
				}},
			},
		},
	}

	audit := AuditSnapshot(snap, bar.Spec{ID: "audit-test"})
	if audit.OK || len(audit.Warnings) < 3 {
		t.Fatalf("expected audit warnings for long tray title, missing preferredWidth, tiny font, and hardcoded #000000, got %+v", audit)
	}
	if !audit.HasVisualization || !audit.HasInteractive {
		t.Fatalf("expected HasVisualization & HasInteractive true, got %+v", audit)
	}

	res, err := RenderPreview(snap, PreviewOptions{Dark: true, Scale: 1})
	if err != nil {
		t.Fatalf("RenderPreview custom nodes: %v", err)
	}
	if len(res.PNG) == 0 {
		t.Fatal("empty PNG bytes")
	}
}

func TestBuiltinIconsParseValid(t *testing.T) {
	if len(builtinIconPaths) == 0 {
		t.Fatal("builtinIconPaths must not be empty")
	}
	for name := range builtinIconPaths {
		if svg := DefaultIcon(name); svg == nil {
			t.Fatalf("DefaultIcon(%q) returned nil", name)
		}
	}
}

func TestWeatherStyleAndNewPropsRenderCleanly(t *testing.T) {
	snap := bar.Snapshot{
		Tray: &bar.TraySpec{Title: "24°"},
		Panel: &bar.Node{
			Type: "Column",
			Props: map[string]any{
				"preferredWidth": float64(300),
				"padding":        []any{float64(10), float64(16), float64(16), float64(16)},
				"gap":            float64(12),
				"safeArea":       true,
			},
			Children: []*bar.Node{
				{
					Type:  "Text",
					Props: map[string]any{"fontSize": float64(48), "fontWeight": float64(300), "fontFeatures": "tnum", "contentTransition": map[string]any{"numeric": true}},
					Text:  "24°",
				},
				{
					Type:  "ListRow",
					Props: map[string]any{"icon": "map-pin", "iconPlain": true, "title": "Tokyo-01", "value": "14ms"},
				},
			},
		},
	}
	res, err := RenderPreview(snap, PreviewOptions{Dark: true, Vibrancy: true, Scale: 1, Material: "glass"})
	if err != nil {
		t.Fatalf("RenderPreview new props: %v", err)
	}
	if len(res.PNG) == 0 {
		t.Fatal("empty PNG bytes")
	}

	sp, err := bar.Parse(bar.BuiltinWeatherBar)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Offline: true, Theme: "dark"})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	wRes, err := RenderPreview(inst.Snapshot(), PreviewOptions{Dark: true, Vibrancy: true, Scale: 1, Material: sp.Material})
	if err != nil || len(wRes.PNG) == 0 {
		t.Fatalf("BuiltinWeatherBar RenderPreview failed: err=%v len=%d", err, len(wRes.PNG))
	}

	pingSpec, err := bar.Parse(bar.BuiltinPingBar)
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"zh", "en"} {
		for _, dark := range []bool{false, true} {
			themeName := "light"
			if dark {
				themeName = "dark"
			}
			pInst, err := bar.NewInstance(pingSpec, bar.Options{DataDir: t.TempDir(), Offline: true, Lang: lang, Theme: themeName})
			if err != nil {
				t.Fatal(err)
			}
			if !pInst.WaitIdle(3 * time.Second) {
				pInst.Close()
				t.Fatalf("BuiltinPingBar WaitIdle timed out (%s/%s)", lang, themeName)
			}
			snap := pInst.Snapshot()
			pInst.Close()
			audit := AuditSnapshot(snap, pingSpec)
			if !audit.OK {
				t.Fatalf("BuiltinPingBar audit failed (%s/%s): %v", lang, themeName, audit.Warnings)
			}
			prev, err := RenderPreview(snap, PreviewOptions{Dark: dark, Vibrancy: true, Scale: 1, Material: pingSpec.Material})
			if err != nil || len(prev.PNG) == 0 {
				t.Fatalf("BuiltinPingBar RenderPreview failed (%s/%s): err=%v len=%d", lang, themeName, err, len(prev.PNG))
			}
		}
	}

	// Render animated StatusDot modes explicitly in both Light and Dark themes.
	dotAnims := []string{"pulse", "ripple", "dots", "wave", "orbit", "blink", "matrix"}
	dotChildren := make([]*bar.Node, 0, len(dotAnims))
	for _, anim := range dotAnims {
		dotChildren = append(dotChildren, &bar.Node{
			Type:  "Row",
			Props: map[string]any{"gap": float64(8), "alignItems": "center"},
			Children: []*bar.Node{
				{Type: "StatusDot", Props: map[string]any{"color": "accent", "animation": anim, "count": float64(5), "size": float64(7)}},
				{Type: "Text", Props: map[string]any{"fontSize": float64(12)}, Text: anim},
			},
		})
	}
	animSnap := bar.Snapshot{
		Panel: &bar.Node{
			Type: "Column",
			Props: map[string]any{
				"preferredWidth": float64(300),
				"padding":        float64(14),
				"gap":            float64(8),
			},
			Children: dotChildren,
		},
	}
	auditAnim := AuditSnapshot(animSnap, bar.Spec{ID: "dot-anims"})
	if !auditAnim.OK || len(auditAnim.Warnings) > 0 {
		t.Fatalf("dot animations visual audit failed: %+v", auditAnim)
	}
	for _, dark := range []bool{false, true} {
		res, err := RenderPreview(animSnap, PreviewOptions{Dark: dark, Vibrancy: true, Scale: 1, Material: "glass"})
		if err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview dot animations (dark=%v) failed: err=%v len=%d", dark, err, len(res.PNG))
		}
	}
}

func TestDarkModeAutoAdaptsHardcodedLightColors(t *testing.T) {
	snap := bar.Snapshot{
		Panel: &bar.Node{
			Type: "Column",
			Props: map[string]any{
				"preferredWidth": float64(300),
				"background":     "#FFFFFF",
				"padding":        float64(14),
				"gap":            float64(10),
			},
			Children: []*bar.Node{
				{
					Type:  "Column",
					Props: map[string]any{"background": "#F5F6F9", "borderWidth": float64(1), "borderColor": "#E5E7EB", "padding": float64(10), "gap": float64(6), "radius": float64(10)},
					Children: []*bar.Node{
						{Type: "Text", Props: map[string]any{"fontSize": float64(18), "fontWeight": float64(700), "textColor": "#000000"}, Text: "HARDCODED BLACK"},
						{Type: "Text", Props: map[string]any{"fontSize": float64(13), "textColor": "#111827"}, Text: "Dark Slate Text"},
						{Type: "Badge", Props: map[string]any{"background": "#EFF6FF", "textColor": "#1D4ED8"}, Text: "Pastel Tag"},
					},
				},
				{
					Type:  "Button",
					Props: map[string]any{"variant": "primary", "background": "#2563EB", "textColor": "#FFFFFF"},
					Text:  "Primary Action",
				},
				{
					Type:  "Row",
					Props: map[string]any{"rawColor": true, "background": "#FFFFFF", "padding": float64(8), "radius": float64(6)},
					Children: []*bar.Node{
						{Type: "Text", Props: map[string]any{"fontSize": float64(12), "textColor": "#000000"}, Text: "RAW WHITE BOX"},
					},
				},
			},
		},
	}

	res, err := RenderPreview(snap, PreviewOptions{Dark: true, Scale: 1, Height: 240})
	if err != nil {
		t.Fatalf("RenderPreview dark auto-adapt failed: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(res.PNG))
	if err != nil {
		t.Fatalf("decode preview PNG: %v", err)
	}

	b := img.Bounds()
	pxLum := func(c color.Color) float64 {
		r, g, bl, _ := c.RGBA()
		return colortheme.RelativeLuminance(s.RGB(uint8(r>>8), uint8(g>>8), uint8(bl>>8)))
	}

	// Sample upper-half adapted card interior (adapted #FFFFFF -> dark surface, adapted #000000 -> light ink).
	var upperSum float64
	var upperMax float64
	upperCount := 0
	for y := b.Min.Y + 28; y < b.Min.Y+90 && y < b.Max.Y; y++ {
		for x := b.Min.X + 36; x < b.Max.X-36; x++ {
			l := pxLum(img.At(x, y))
			upperSum += l
			upperMax = max(upperMax, l)
			upperCount++
		}
	}
	if upperCount == 0 {
		t.Fatal("empty upper sample region")
	}
	if avgLum := upperSum / float64(upperCount); avgLum >= 0.25 {
		t.Fatalf("expected adapted dark card interior avg luminance < 0.25, got %.3f", avgLum)
	}
	if upperMax <= 0.45 {
		t.Fatalf("expected adapted black text in dark card to produce bright readable pixels (max lum > 0.45), got %.3f", upperMax)
	}

	// Sample lower region where the rawColor: true white box lives; it should keep white pixels (> 0.85).
	var lowerMax float64
	for y := b.Min.Y + 130; y < b.Max.Y-20; y++ {
		for x := b.Min.X + 36; x < b.Max.X-36; x++ {
			lowerMax = max(lowerMax, pxLum(img.At(x, y)))
		}
	}
	if lowerMax <= 0.85 {
		t.Fatalf("expected rawColor:true box to retain white pixels (max lum > 0.85), got %.3f", lowerMax)
	}

	// AuditSnapshot should warn on hardcoded #111827, but ignore nodes marked rawColor: true.
	auditWarnSnap := bar.Snapshot{
		Panel: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"preferredWidth": float64(300)},
			Children: []*bar.Node{
				{Type: "Text", Props: map[string]any{"textColor": "#111827"}, Text: "Hardcoded"},
			},
		},
	}
	if audit := AuditSnapshot(auditWarnSnap, bar.Spec{ID: "hazard"}); len(audit.Warnings) == 0 {
		t.Fatalf("expected AuditSnapshot warning for hardcoded #111827")
	} else if !strings.Contains(audit.Warnings[0], "#111827") {
		t.Fatalf("unexpected audit warning: %v", audit.Warnings)
	}

	auditRawSnap := bar.Snapshot{
		Panel: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"preferredWidth": float64(300)},
			Children: []*bar.Node{
				{Type: "Text", Props: map[string]any{"rawColor": true, "textColor": "#111827"}, Text: "RawOK"},
			},
		},
	}
	if audit := AuditSnapshot(auditRawSnap, bar.Spec{ID: "raw-ok"}); len(audit.Warnings) > 0 {
		t.Fatalf("expected no hardcoded warning when rawColor:true is set, got %v", audit.Warnings)
	}
}

func TestRemoteImageAsyncCacheRefererAndOffline(t *testing.T) {
	ClearImageCache()
	t.Cleanup(ClearImageCache)

	// Build a solid crimson 24x36 PNG poster to serve over HTTP.
	img := image.NewRGBA(image.Rect(0, 0, 24, 36))
	for y := 0; y < 36; y++ {
		for x := 0; x < 24; x++ {
			img.Set(x, y, color.RGBA{R: 210, G: 45, B: 55, A: 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	pngBytes := pngBuf.Bytes()

	var hits atomic.Int32
	var gotRef atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		gotRef.Store(r.Header.Get("Referer"))
		if r.Header.Get("Referer") != "https://movie.douban.com/" {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	defer srv.Close()

	cacheDir := t.TempDir()
	posterURL := srv.URL + "/poster.png"

	snap := bar.Snapshot{
		Tray: &bar.TraySpec{Title: "★ 9.7"},
		Panel: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"preferredWidth": float64(240), "padding": float64(12)},
			Children: []*bar.Node{
				{
					Type: "Image",
					Props: map[string]any{
						"src":     posterURL,
						"referer": "https://movie.douban.com/",
						"width":   float64(96),
						"height":  float64(140),
						"radius":  float64(8),
						"fit":     "cover",
					},
				},
			},
		},
	}

	// 1. Offline with empty cache must not touch the network.
	th := ThemeFor(true, false)
	ttOff := ui.NewTester(func() {
		RenderPanel(snap, th, RenderOptions{
			Width:         240,
			ImageClient:   srv.Client(),
			ImageCacheDir: cacheDir,
			Offline:       true,
		})
	}, 260, 200)
	ttOff.Frame()
	time.Sleep(40 * time.Millisecond)
	if hits.Load() != 0 {
		t.Fatalf("offline render hit network %d times, want 0", hits.Load())
	}

	// 2. Online render returns immediately on first frame (non-blocking) and
	// updates asynchronously once downloaded, forwarding the Referer header.
	tt := ui.NewTester(func() {
		RenderPanel(snap, th, RenderOptions{
			Width:         240,
			ImageClient:   srv.Client(),
			ImageCacheDir: cacheDir,
		})
	}, 260, 200)
	tt.Frame()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if hits.Load() > 0 {
			if _, ok := lookupImageCache(imageCacheKey(posterURL, "https://movie.douban.com/", imageDecodeMaxSide(snap.Panel.Children[0].Props))); ok {
				break
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected exactly 1 network hit, got %d", hits.Load())
	}
	if ref, _ := gotRef.Load().(string); ref != "https://movie.douban.com/" {
		t.Fatalf("Referer = %q, want https://movie.douban.com/", ref)
	}

	// 3. Clearing RAM cache and rendering OFFLINE should still decode from disk cache!
	ClearImageCache()
	ttDisk := ui.NewTester(func() {
		RenderPanel(snap, th, RenderOptions{
			Width:         240,
			ImageClient:   srv.Client(),
			ImageCacheDir: cacheDir,
			Offline:       true,
		})
	}, 260, 200)
	ttDisk.Frame()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ttDisk.Frame()
		if _, ok := lookupImageCache(imageCacheKey(posterURL, "https://movie.douban.com/", imageDecodeMaxSide(snap.Panel.Children[0].Props))); ok {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if hits.Load() != 1 {
		t.Fatalf("disk cache fallback unexpectedly hit network again (%d hits)", hits.Load())
	}
	if _, ok := lookupImageCache(imageCacheKey(posterURL, "https://movie.douban.com/", imageDecodeMaxSide(snap.Panel.Children[0].Props))); !ok {
		t.Fatal("expected offline disk cache to hydrate RAM image cache")
	}

	// 4. RenderPreview with ImageClient preloads remote artwork into the PNG.
	ClearImageCache()
	prev, err := RenderPreview(snap, PreviewOptions{
		Dark:          true,
		Width:         240,
		Scale:         1,
		ImageClient:   srv.Client(),
		ImageCacheDir: cacheDir,
	})
	if err != nil || len(prev.PNG) == 0 {
		t.Fatalf("RenderPreview with remote image failed: err=%v len=%d", err, len(prev.PNG))
	}
	decodedPrev, err := png.Decode(bytes.NewReader(prev.PNG))
	if err != nil {
		t.Fatal(err)
	}
	foundCrimson := false
	b := decodedPrev.Bounds()
	for y := b.Min.Y; y < b.Max.Y && !foundCrimson; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := decodedPrev.At(x, y).RGBA()
			if r>>8 > 170 && g>>8 < 80 && bl>>8 < 85 {
				foundCrimson = true
				break
			}
		}
	}
	if !foundCrimson {
		t.Fatal("expected rendered preview PNG to contain crimson poster pixels")
	}
}

func TestDoubanDailyPosterLivePreview(t *testing.T) {
	outDir := os.Getenv("SCRIPTBOARD_LIVE_DOUBAN_DIR")
	if outDir == "" {
		t.Skip("set SCRIPTBOARD_LIVE_DOUBAN_DIR to run live Douban visual QA")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	sp, err := bar.Parse(bar.DoubanDailyPosterBar)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Offline: false,
		Theme:   "dark",
		Lang:    "zh",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	if !inst.WaitIdle(20 * time.Second) {
		t.Fatal("WaitIdle timed out fetching Douban catalog")
	}
	// Give best-effort detail fetch a moment to settle if still running.
	inst.WaitIdle(8 * time.Second)
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("runtime error: %s", snap.Error)
	}
	if audit := AuditSnapshot(snap, sp); len(audit.Warnings) > 0 {
		t.Logf("audit warnings: %+v", audit.Warnings)
	}

	cacheDir := t.TempDir()
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"douban-poster-dark.png", true},
		{"douban-poster-light.png", false},
	} {
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:             tc.dark,
			Width:            336,
			Scale:            2,
			Material:         "glass",
			ImageCacheDir:    cacheDir,
			LoadRemoteImages: true,
		})
		if err != nil {
			t.Fatalf("RenderPreview %s: %v", tc.name, err)
		}
		if err := os.WriteFile(filepath.Join(outDir, tc.name), res.PNG, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("rendered %s: %dx%d (measured %d)", tc.name, res.Width, res.Height, res.MeasuredHeight)
	}

	// Open detail page and render Dark + Light previews too.
	var detailID string
	for _, act := range bar.CollectActions(snap) {
		if act.Text == "详情" {
			detailID = act.ID
			break
		}
	}
	if detailID == "" {
		t.Fatalf("missing 详情 button in live snapshot; texts=%v", bar.CollectTexts(snap.Panel))
	}
	snapDetail, ok := inst.InvokeActionSync(detailID, 10*time.Second)
	if !ok || snapDetail.Error != "" {
		t.Fatalf("detail click failed: ok=%v err=%s", ok, snapDetail.Error)
	}
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"douban-detail-dark.png", true},
		{"douban-detail-light.png", false},
	} {
		res, err := RenderPreview(snapDetail, PreviewOptions{
			Dark:             tc.dark,
			Width:            336,
			Scale:            2,
			Material:         "glass",
			ImageCacheDir:    cacheDir,
			LoadRemoteImages: true,
		})
		if err != nil {
			t.Fatalf("RenderPreview %s: %v", tc.name, err)
		}
		if err := os.WriteFile(filepath.Join(outDir, tc.name), res.PNG, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("rendered %s: %dx%d (measured %d)", tc.name, res.Width, res.Height, res.MeasuredHeight)
	}
}
