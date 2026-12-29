//go:build linux && !android

package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLinuxFontPreviewApp(t *testing.T) {
	resetSkin(t)
	want := os.Getenv("SCRIPTBOARD_LINUX_FONT") == "board-sans"
	if linuxPreviewReady != want {
		t.Fatalf("registered=%v, wanted=%v", linuxPreviewReady, want)
	}
	if (skinFont() == "Board Sans, system-ui") != want {
		t.Fatalf("unexpected skin family: %q", skinFont())
	}
	// Mount the same a.view callback used by the shipping main window (not a mock-up).
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 960, 800)
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		tt.SetScale(scale)
		settle(tt)
		requireText(t, tt, "首页")
		if err := os.MkdirAll(shotDir(), 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(shotDir(), fmt.Sprintf("home-%g.png", scale)))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	click(t, tt, "设置")
	requireText(t, tt, "外观")
	click(t, tt, "Mac OS 9")
	if skinFont() != "Fusion Pixel 12px Prop zh-Hans, Geneva, system-ui" {
		t.Fatal("pixel skin changed")
	}
}

func TestLinuxFontPreviewRealGlyphs(t *testing.T) {
	if os.Getenv("SCRIPTBOARD_LINUX_FONT") != "board-sans" {
		t.Skip("opt-in test")
	}
	// Explicitly compare native MyGo/Pango pixels on one diagnostic surface.
	render := func(sample, family, locale string, w int) []byte {
		tt := ui.NewTester(func() { ui.Text(sample).Style(s.Font(family), s.FontSize(32), s.FontWeight(w)) }, 400, 65)
		tt.SetLocale(locale)
		tt.Frame()
		return bytes.Clone(tt.Image().Pix)
	}
	a := render("ScriptBoard 0841", "Board Sans, system-ui", "en", 400)
	b := render("ScriptBoard 0841", "system-ui", "en", 400)
	if bytes.Equal(a, b) {
		t.Fatal("candidate and system produced identical Latin pixels")
	}
	bold := render("ScriptBoard 0841", "Board Sans, system-ui", "en", 700)
	if bytes.Equal(a, bold) {
		t.Fatal("400/700 were identical")
	}
	cn := render("直骨", "Board Sans, system-ui", "zh-Hans", 400)
	jp := render("直骨", "Board Sans, system-ui", "ja", 400)
	if bytes.Equal(cn, jp) {
		t.Fatalf("Chinese/Japanese produced the same diagnostic glyphs")
	}
	// The Latin derivative must not override language-specific Han fallback.
	for _, lang := range []string{"zh-Hans", "zh-Hant", "ja", "ko"} {
		if !bytes.Equal(render("直骨", "Board Sans, system-ui", lang, 400), render("直骨", "system-ui", lang, 400)) {
			t.Fatalf("regional Han fallback changed: %s", lang)
		}
	}
}
