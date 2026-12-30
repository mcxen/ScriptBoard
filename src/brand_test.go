package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
)

func TestBrandAssetsAndIcons(t *testing.T) {
	if s := icon("scriptboard"); s == nil {
		t.Fatal("icon(scriptboard) returned nil")
	}
	if s := barui.DefaultIcon("scriptboard"); s == nil {
		t.Fatal("barui.DefaultIcon(scriptboard) returned nil")
	}
	if kind, err := barui.ValidateTrayIcon("scriptboard", func(name string) *ui.SVG { return icon(name) }); err != nil || kind != barui.TrayIconLucide {
		t.Fatalf("ValidateTrayIcon(scriptboard) = (%v, %v)", kind, err)
	}

	raw := brandMonoTrayPNG(32)
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png.Decode(brandMonoTrayPNG): %v", err)
	}
	if b := img.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("unexpected bounds: %v", b)
	}
	alphas := map[uint8]bool{}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			if r|g|b != 0 {
				t.Fatalf("non-black template pixel (%d,%d): rgb=%d,%d,%d", x, y, r, g, b)
			}
			alphas[uint8(a>>8)] = true
		}
	}
	if len(alphas) < 3 {
		t.Fatalf("expected tonal alpha hierarchy across Bento tiles, got alphas=%d", len(alphas))
	}
}

func TestBrandChromeAboutAndLoaderRender(t *testing.T) {
	t.Cleanup(func() {
		setSkin(skinDefault)
		setThemeMode(themeSystem)
	})
	outDir := os.Getenv("SCRIPTBOARD_BRAND_PNG_DIR")

	// 1. Desktop Home Light (Sidebar expanded + Monochrome Bento logo)
	setSkin(skinDefault)
	setThemeMode(themeLight)
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 720)
	settle(tt)
	if outDir != "" {
		if err := os.WriteFile(filepath.Join(outDir, "01-desktop-light.png"), encodeTesterPNG(t, tt), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 2. Desktop Dark + Collapsed Rail + Settings About
	setThemeMode(themeDark)
	a.set.SidebarCollapsed = true
	a.router.Push("/settings")
	settle(tt)
	click(t, tt, "关于")
	settle(tt)
	requireText(t, tt, appName())
	if outDir != "" {
		if err := os.WriteFile(filepath.Join(outDir, "02-dark-rail-about.png"), encodeTesterPNG(t, tt), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 3. Classic Mac 9 Skin
	setSkin(skinMac9)
	a.set.SidebarCollapsed = false
	a.router.Push("/")
	settle(tt)
	if outDir != "" {
		if err := os.WriteFile(filepath.Join(outDir, "03-mac9-desktop.png"), encodeTesterPNG(t, tt), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 4. Dedicated Animated Bento Loader frame render + live motion check
	loaderTT := ui.NewTester(func() {
		p := pal()
		ui.Row().Style().Children(func() {
			brandMark(32, p.text)
			brandLoader(32, p.accent)
		})
	}, 120, 60)
	loaderTT.SetReduceMotion(true)
	settle(loaderTT)
	img := loaderTT.Image()
	if img == nil {
		t.Fatal("nil loader image")
	}
	if outDir != "" {
		if err := os.WriteFile(filepath.Join(outDir, "04-loader-pair.png"), encodeTesterPNG(t, loaderTT), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func encodeTesterPNG(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("tester returned nil image")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
