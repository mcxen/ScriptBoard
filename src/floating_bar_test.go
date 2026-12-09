package main

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFloatingBarItemsWidthAndPosition(t *testing.T) {
	a := newTestApp(t)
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
	if w0 != floatingBarMinWidth {
		t.Errorf("empty width = %d, want %d", w0, floatingBarMinWidth)
	}
	w2 := floatingBarDesiredWidth(items, 800)
	if w2 < floatingBarMinWidth || w2 > 800 {
		t.Errorf("multi-item width = %d, out of [%d, 800]", w2, floatingBarMinWidth)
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
