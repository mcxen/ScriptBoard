package main

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func TestFloatingBarWindowShapeIsCrossPlatformCapsule(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		opts := floatingBarWindowOptions(platform)
		if !opts.Transparent || !opts.Frameless || !opts.DisableResize || opts.Height != floatingBarHeight {
			t.Fatalf("%s: expected fixed transparent frameless capsule", platform)
		}
		if opts.Panel {
			t.Fatalf("%s: capsule bar itself must not be Panel (Windows DWM frame / Linux layer-shell conflict)", platform)
		}
		if !opts.AlwaysOnTop || !opts.SkipTaskbar || !opts.Hidden || !opts.DisableShadow {
			t.Fatalf("%s: expected always-on-top, skip-taskbar, hidden-first no-focus flash options", platform)
		}
		if opts.CornerRadius != floatingBarHeight/2 {
			t.Fatalf("%s: CornerRadius = %d, want %d for MyGo contentCorners + native clip", platform, opts.CornerRadius, floatingBarHeight/2)
		}
		if platform == "darwin" {
			if opts.Vibrancy != mygo.VibrancyPopover {
				t.Fatal("darwin: expected native popover vibrancy behind capsule")
			}
		} else if opts.Vibrancy != mygo.VibrancyNone {
			t.Fatalf("%s: unexpected vibrancy %q", platform, opts.Vibrancy)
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

func TestFloatingBarItemCollectionModesAndSizing(t *testing.T) {
	a := newTestApp(t)
	a.ensureRev()
	t.Cleanup(a.closeFloatingBar)

	seedOptionalBuiltin(t, a, "sb-weather")
	seedOptionalBuiltin(t, a, "world-clock")
	a.setComponentInMenuBar(mustScript(t, a, "world-clock"), true)
	weather := mustScript(t, a, "sb-weather")
	pl := a.placementFor(weather)
	pl.Enabled, pl.MenuBar, pl.MenuBarMode = true, true, "open"
	a.setBarPlacement(weather.ID, pl)

	items := a.floatingBarItems()
	byID := map[string]floatingBarItem{}
	for _, it := range items {
		byID[it.Script.ID] = it
		if it.Title == "" {
			t.Errorf("item %q has empty title", it.Script.ID)
		}
	}
	wItem, ok := byID["world-clock"]
	if !ok {
		t.Fatalf("floatingBarItems missing menu bar script world-clock: %+v", byID)
	}
	if wItem.IsBar || wItem.ClickMode == "" {
		t.Fatalf("unexpected script item metadata: %+v", wItem)
	}
	bItem, ok := byID["sb-weather"]
	if !ok {
		t.Fatalf("floatingBarItems missing menu bar .bar component sb-weather: %+v", byID)
	}
	if bItem.ClickMode != "open" && a.detailAvailable(weather) {
		t.Fatalf("expected open click mode for detail-capable .bar, got %+v", bItem)
	}
	// Items without a desktop widget surface must still appear in the capsule.
	pl.MenuBarMode = "panel"
	if !a.detailAvailable(weather) {
		pl.MenuBarMode = "menu"
	}
	a.setBarPlacement(weather.ID, pl)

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
	before := tt.Image()
	a.floatingBarFlyoutID.Set(items[0].Script.ID)
	settle(tt)
	if bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Error("active flyout signal did not highlight capsule item")
	}
	a.floatingBarFlyoutID.Set("")
	settle(tt)
	savePNG(t, tt, "floating-capsule-dark-check")
	tt.Resize(160, floatingBarHeight)
	settle(tt)
	home, homeVisible := tt.Find(tr("打开主窗口"))
	a.scrollState("floating-bar:items").ScrollTo(80, 0)
	settle(tt)
	after, _ := tt.Find(tr("打开主窗口"))
	if !homeVisible || home != after || home.X+home.W > 160 {
		t.Errorf("narrow bar home button shifted or clipped: home=%v after=%v", home, after)
	}
}

func mustScript(t *testing.T, a *app, id string) store.Script {
	t.Helper()
	v, ok := a.store.Script(id)
	if !ok {
		t.Fatalf("script %q not found", id)
	}
	return v
}

func TestFloatingBarPositionAndSettingsToggle(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)

	for _, plat := range []string{"windows", "linux", "darwin"} {
		a.set.FloatingBar = nil
		if got := floatingBarDefaultEnabled(plat); got != (plat == "windows" || plat == "linux") {
			t.Fatalf("%s: auto default = %v", plat, got)
		}
		on := true
		a.set.FloatingBar = &on
		if !a.floatingBarEnabled() {
			t.Fatalf("%s: explicit enable ignored", plat)
		}
		on = false
		a.set.FloatingBar = &on
		if a.floatingBarEnabled() {
			t.Fatalf("%s: explicit disable ignored", plat)
		}
	}
	a.setFloatingBarEnabled(true)
	if got := a.store.Settings().FloatingBar; got == nil || !*got {
		t.Fatalf("persisted FloatingBar = %v, want true", got)
	}

	displays := []displayInfo{
		{Primary: true, WorkArea: mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1040}},
	}
	x, y := a.resolveFloatingBarPos(displays, 300, floatingBarHeight)
	if x != (1920-300)/2 || y != 10 {
		t.Errorf("default pos = (%d,%d)", x, y)
	}
	a.set.FloatingBarHasXY, a.set.FloatingBarX, a.set.FloatingBarY = true, 120, 240
	if sx, sy := a.resolveFloatingBarPos(displays, 300, floatingBarHeight); sx != 120 || sy != 240 {
		t.Errorf("saved pos = (%d,%d)", sx, sy)
	}
	a.set.FloatingBarX, a.set.FloatingBarY = 5000, 5000
	if fx, _ := a.resolveFloatingBarPos(displays, 300, floatingBarHeight); fx != (1920-300)/2 {
		t.Errorf("out-of-bounds pos not reset: %d", fx)
	}

	for _, sc := range a.menuManageScripts() {
		a.setComponentInMenuBar(sc, false)
	}
	setLang(langEN)
	tt := ui.NewTester(a.floatingBarView, 260, floatingBarHeight)
	settle(tt)
	requireText(t, tt, "Click to configure menu widgets")
	onlyEnglish(t, tt, "floatingBar:empty")

	stWin := ui.NewTester(a.settingsView, 780, 640)
	settle(stWin)
	requireText(t, stWin, "Floating status bar")
	onlyEnglish(t, stWin, "settings:floatingBar")
}

func TestFloatingPanelBoundsFlipsAboveNearBottom(t *testing.T) {
	work := mygo.Rectangle{X: 100, Y: 30, Width: 1000, Height: 700}
	anchor := mygo.Rectangle{X: 930, Y: 650, Width: 160, Height: 38}
	bounds := floatingPanelBounds(anchor, work, 300, 1200)
	if bounds.Y+bounds.Height != anchor.Y-6 || bounds.Y < work.Y || bounds.X+bounds.Width > work.X+work.Width {
		t.Fatalf("above anchor bounds = %+v", bounds)
	}
}
