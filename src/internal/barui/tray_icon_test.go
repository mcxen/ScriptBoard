package barui

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

const testTraySVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8"/><path d="M12 8v8"/></svg>`

func TestClassifyTrayIcon(t *testing.T) {
	cases := []struct {
		raw  string
		want TrayIconKind
	}{
		{"", TrayIconEmpty},
		{"   ", TrayIconEmpty},
		{testTraySVG, TrayIconSVG},
		{"svg:" + testTraySVG, TrayIconSVG},
		{"data:image/svg+xml," + testTraySVG, TrayIconSVG},
		{"data:image/png;base64,AAAA", TrayIconDataURL},
		{"https://example.com/icon.png", TrayIconRemote},
		{"http://example.com/icon.png", TrayIconRemote},
		{"lucide:film", TrayIconLucide},
		{"film", TrayIconLucide},
	}
	for _, tc := range cases {
		if got := ClassifyTrayIcon(tc.raw); got != tc.want {
			t.Errorf("ClassifyTrayIcon(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestExtractTraySVG(t *testing.T) {
	if got, ok := ExtractTraySVG(testTraySVG); !ok || got != testTraySVG {
		t.Fatalf("inline svg extract failed: ok=%v got=%q", ok, got)
	}
	if got, ok := ExtractTraySVG("svg:" + testTraySVG); !ok || got != testTraySVG {
		t.Fatalf("svg: prefix extract failed: ok=%v got=%q", ok, got)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(testTraySVG))
	if got, ok := ExtractTraySVG("data:image/svg+xml;base64," + encoded); !ok || got != testTraySVG {
		t.Fatalf("svg data url extract failed: ok=%v got=%q", ok, got)
	}
	if _, ok := ExtractTraySVG("data:image/png;base64,AAAA"); ok {
		t.Fatal("raster data URL should not extract as SVG")
	}
}

func TestRenderTrayIconSVGTemplate(t *testing.T) {
	ClearTrayIconCache()
	res := RenderTrayIcon(context.Background(), testTraySVG, TrayIconOptions{
		Size:     36,
		Template: true,
		Ink:      color.NRGBA{A: 255},
	})
	if res.Err != nil {
		t.Fatalf("render tray svg: %v", res.Err)
	}
	if res.Kind != TrayIconSVG || res.Width != 36 || res.Height != 36 || !res.Template {
		t.Fatalf("unexpected result: %+v", res)
	}
	img := decodeTrayPNG(t, res.PNG)
	if b := img.Bounds(); b.Dx() != 36 || b.Dy() != 36 {
		t.Fatalf("unexpected PNG bounds: %v", b)
	}
	opaque, transparent := countTrayAlpha(t, img)
	if opaque == 0 || transparent == 0 {
		t.Fatalf("template icon should keep glyph alpha on a transparent canvas: opaque=%d transparent=%d", opaque, transparent)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatalf("canvas corner should be transparent, got %d", a)
	}

	// Non-template render must preserve the ink color passed in.
	colored := RenderTrayIcon(context.Background(), testTraySVG, TrayIconOptions{
		Size:     24,
		Template: false,
		Ink:      color.NRGBA{R: 0x3f, G: 0x76, B: 0xad, A: 255},
	})
	if colored.Err != nil {
		t.Fatalf("render colored tray svg: %v", colored.Err)
	}
	coloredImg := decodeTrayPNG(t, colored.PNG)
	if !hasTrayPixel(coloredImg, func(c color.NRGBA) bool { return c.A > 200 && c.B > c.R }) {
		t.Fatal("expected blue-ish ink pixels in non-template render")
	}
}

func TestRenderTrayIconOpaqueRasterToTemplateMask(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	for y := 16; y < 48; y++ {
		for x := 16; x < 48; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 20, G: 20, B: 20, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	res := RenderTrayIcon(context.Background(), dataURL, TrayIconOptions{
		Size:     32,
		Template: true,
		Ink:      color.NRGBA{A: 255},
	})
	if res.Err != nil {
		t.Fatalf("render raster tray icon: %v", res.Err)
	}
	img := decodeTrayPNG(t, res.PNG)
	// Center ink should be opaque; outer background should have been keyed out.
	center := color.NRGBAModel.Convert(img.At(16, 16)).(color.NRGBA)
	corner := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if center.A < 200 {
		t.Fatalf("center glyph should be opaque, got %+v", center)
	}
	if corner.A > 40 {
		t.Fatalf("light background should be keyed out, got %+v", corner)
	}
}

func TestValidateTrayIcon(t *testing.T) {
	if kind, err := ValidateTrayIcon(testTraySVG, nil); err != nil || kind != TrayIconSVG {
		t.Fatalf("valid svg rejected: kind=%q err=%v", kind, err)
	}
	if _, err := ValidateTrayIcon("<svg><not-closed>", nil); err == nil {
		t.Fatal("broken svg should fail validation")
	}
	if kind, err := ValidateTrayIcon("lucide:film", DefaultIcon); err != nil || kind != TrayIconLucide {
		t.Fatalf("lucide icon rejected: kind=%q err=%v", kind, err)
	}
	if _, err := ValidateTrayIcon("data:image/png;base64,bm90LWFuLWltYWdl", nil); err == nil {
		t.Fatal("invalid raster data URL should fail validation")
	}
	if kind, err := ValidateTrayIcon("https://example.com/icon.png", nil); err != nil || kind != TrayIconRemote {
		t.Fatalf("remote URL rejected: kind=%q err=%v", kind, err)
	}
}

func decodeTrayPNG(t *testing.T, raw []byte) image.Image {
	t.Helper()
	if len(raw) == 0 {
		t.Fatal("empty PNG bytes")
	}
	if !bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("not a PNG payload: %q", string(raw[:min(len(raw), 16)]))
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	return img
}

func countTrayAlpha(t *testing.T, img image.Image) (opaque, transparent int) {
	t.Helper()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			switch {
			case a == 0:
				transparent++
			case a > 0x8000:
				opaque++
			}
		}
	}
	return opaque, transparent
}

func hasTrayPixel(img image.Image, match func(color.NRGBA) bool) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if match(color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)) {
				return true
			}
		}
	}
	return false
}

func TestRenderTrayIconInlineClassifiesTrimmedIcon(t *testing.T) {
	// Whitespace around an inline SVG must not fall back to the lucide branch.
	if kind := ClassifyTrayIcon("  \n\t" + strings.TrimSpace(testTraySVG)); kind != TrayIconSVG {
		t.Fatalf("trimmed svg misclassified as %q", kind)
	}
}
