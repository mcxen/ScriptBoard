package main

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFloatingBarWindowShape(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		opts := floatingBarWindowOptions(platform)
		if !opts.Transparent || !opts.Frameless || !opts.DisableResize || opts.Height != floatingBarHeight {
			t.Fatalf("%s: expected fixed transparent frameless window", platform)
		}
		if platform == "darwin" {
			if opts.CornerRadius != floatingBarHeight/2 || opts.Vibrancy != mygo.VibrancyPopover {
				t.Fatal("macOS should clip its material to the capsule")
			}
		} else if opts.CornerRadius != 0 || !opts.DisableShadow || opts.Vibrancy != mygo.VibrancyNone {
			t.Fatalf("%s: native frame interferes with capsule edges", platform)
		}
	}
}

func TestFloatingBarAntialiasing(t *testing.T) {
	host := newTestApp(t)
	previous := curThemeMode()
	t.Cleanup(func() { setThemeMode(previous) })
	tt := ui.NewTester(host.floatingBarView, 275, floatingBarHeight)
	for _, mode := range []string{themeLight, themeDark} {
		setThemeMode(mode)
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			tt.SetScale(scale)
			settle(tt)
			img := tt.Image()
			width, height := img.Bounds().Dx(), img.Bounds().Dy()
			for _, corner := range [][2]int{{0, 0}, {width - 1, 0}, {0, height - 1}, {width - 1, height - 1}} {
				if img.RGBAAt(corner[0], corner[1]).A != 0 {
					t.Fatalf("%s %.2fx: corner %v is not transparent", mode, scale, corner)
				}
				transitions := 0
				for row := range height / 2 {
					for col := range height / 2 {
						alpha := img.RGBAAt(absInt(corner[0]-col), absInt(corner[1]-row)).A
						if alpha > 0 && alpha < 240 {
							transitions++
						}
					}
				}
				if transitions < height/4 {
					t.Fatalf("%s %.2fx: only %d antialiased pixels at %v", mode, scale, transitions, corner)
				}
			}
			if img.RGBAAt(width/2, height/2).A < 240 {
				t.Fatalf("%s %.2fx: missing capsule fill", mode, scale)
			}
		}
	}
}

func TestFloatingPanelHeightKeepsAnchorInWorkArea(t *testing.T) {
	work := mygo.Rectangle{X: 100, Y: 30, Width: 1000, Height: 700}
	anchor := mygo.Rectangle{X: 930, Y: 650, Width: 160, Height: 38}
	for _, height := range []int{100, 420, 1200, 100} {
		bounds := floatingPanelBounds(anchor, work, 300, height)
		if bounds.Y+bounds.Height != anchor.Y-6 || bounds.Y < work.Y || bounds.X+bounds.Width > work.X+work.Width {
			t.Fatalf("above anchor at height %d: %+v", height, bounds)
		}
	}
	anchor.Y = 60
	bounds := floatingPanelBounds(anchor, work, 300, 1200)
	if bounds.Y != anchor.Y+anchor.Height+6 || bounds.Y+bounds.Height != work.Y+work.Height {
		t.Fatalf("below anchor: %+v", bounds)
	}
}

func TestFloatingBarItemsWidthAndPosition(t *testing.T) {
	a := newTestApp(t)
	a.ensureRev()
	t.Cleanup(a.closeBarInstances)
	seedOptionalBuiltin(t, a, "gold-kv")
	seedOptionalBuiltin(t, a, "world-clock")

	// Enable gold-kv and world-clock in menu bar.
	a.toggleMenuBar("gold-kv")
	a.toggleMenuBar("world-clock")

	items := a.floatingBarItems()
	found := map[string]bool{}
	for _, it := range items {
		found[it.Script.ID] = true
		if it.Title == "" {
			t.Errorf("floatingBarItem %q has empty title", it.Script.ID)
		}
	}
	if !found["gold-kv"] || !found["world-clock"] {
		t.Fatalf("floatingBarItems missing expected scripts: %+v", found)
	}

	w0 := floatingBarDesiredWidth(nil, 800)
	if w0 < floatingBarMinWidth || w0 > 800 {
		t.Errorf("empty width = %d, outside [%d, 800]", w0, floatingBarMinWidth)
	}
	w2 := floatingBarDesiredWidth(items, 800)
	if w2 < floatingBarMinWidth || w2 > 800 {
		t.Errorf("multi-item width = %d, out of [%d, 800]", w2, floatingBarMinWidth)
	}
	tt := ui.NewTester(a.floatingBarView, float32(w2), floatingBarHeight)
	settle(tt)
	scroll := a.scrollState("floating-bar:items")
	if scroll.MaxX() > 1 {
		t.Errorf("items overflow measured width by %v", scroll.MaxX())
	}
	before := tt.Image()
	a.floatingBarFlyoutID.Set(items[0].Script.ID)
	settle(tt)
	if bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Error("opening a flyout did not highlight its item")
	}
	a.floatingBarFlyoutID.Set("")
	settle(tt)
	tt.Resize(160, floatingBarHeight)
	settle(tt)
	home, homeVisible := tt.Find(tr("打开主窗口"))
	tt.Scroll(ui.Point{X: 70, Y: 18}, 80, 0)
	settle(tt)
	after, _ := tt.Find(tr("打开主窗口"))
	if !homeVisible || home != after || home.X+home.W > 160 || scroll.X() <= 0 {
		t.Errorf("narrow bar: home=%v after=%v scroll=%v", home, after, scroll.X())
	}

	displays := []displayInfo{
		{Primary: true, WorkArea: mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1040}},
	}
	x, y := a.resolveFloatingBarPos(displays, 300, floatingBarHeight)
	if x != (1920-300)/2 || y != 10 {
		t.Errorf("default pos = (%d,%d), want (%d,10)", x, y, (1920-300)/2)
	}

	// Saved in-bounds coordinates are restored.
	a.set.FloatingBarHasXY = true
	a.set.FloatingBarX = 120
	a.set.FloatingBarY = 240
	sx, sy := a.resolveFloatingBarPos(displays, 300, floatingBarHeight)
	if sx != 120 || sy != 240 {
		t.Errorf("saved pos = (%d,%d), want (120,240)", sx, sy)
	}

	// Out-of-bounds saved coordinates fall back to top-center.
	a.set.FloatingBarX = 5000
	a.set.FloatingBarY = 5000
	fx, fy := a.resolveFloatingBarPos(displays, 300, floatingBarHeight)
	if fx != (1920-300)/2 || fy != 10 {
		t.Errorf("out-of-bounds fallback = (%d,%d), want (%d,10)", fx, fy, (1920-300)/2)
	}
}

func TestFloatingBarViewAndSettingsToggleEnglish(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// Explicitly enable floating bar and verify persistence.
	a.setFloatingBarEnabled(true)
	if !a.floatingBarEnabled() {
		t.Fatal("expected floatingBarEnabled() == true")
	}
	if got := a.store.Settings().FloatingBar; got == nil || !*got {
		t.Fatalf("persisted FloatingBar = %v, want true", got)
	}

	// Empty state (turn off the default menu bar components).
	for _, id := range []string{"sb-ping", "sb-rhythm"} {
		pl := a.barPlacement(id)
		pl.MenuBar = false
		a.setBarPlacement(id, pl)
	}
	tt := ui.NewTester(a.floatingBarView, 240, floatingBarHeight)
	settle(tt)
	requireText(t, tt, "点击配置菜单组件")

	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Click to configure menu widgets")
	onlyEnglish(t, tt, "floatingBar:empty")

	// With active menu script.
	seedOptionalBuiltin(t, a, "world-clock")
	a.toggleMenuBar("world-clock")
	tt2 := ui.NewTester(a.floatingBarView, 320, floatingBarHeight)
	settle(tt2)
	onlyEnglish(t, tt2, "floatingBar:active")

	// Verify Settings Appearance tab shows Floating status bar cleanly in English.
	stWin := ui.NewTester(a.settingsView, 780, 640)
	settle(stWin)
	requireText(t, stWin, "Floating status bar")
	onlyEnglish(t, stWin, "settings:floatingBar")
}
