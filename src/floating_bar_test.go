package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestFloatingBarWindowShapeIsCrossPlatformCapsule(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		opts := floatingBarWindowOptions(platform)
		if !opts.Transparent || !opts.Frameless || !opts.DisableResize || opts.Height != floatingBarHeight {
			t.Fatalf("%s: expected fixed transparent frameless capsule", platform)
		}
		if opts.Panel != (platform == "windows") {
			t.Fatalf("%s: unexpected panel setting", platform)
		}
		if !opts.AlwaysOnTop || !opts.SkipTaskbar || !opts.Hidden || !opts.DisableShadow {
			t.Fatalf("%s: expected always-on-top, skip-taskbar, hidden-first no-focus flash options", platform)
		}
		if platform != "darwin" && opts.CornerRadius != 0 {
			t.Fatalf("%s: native frame interferes with the painted capsule", platform)
		}
		if platform == "darwin" {
			if opts.Vibrancy != mygo.VibrancyPopover || opts.CornerRadius != floatingBarHeight/2 || !opts.DisableFocus {
				t.Fatal("darwin: expected native popover vibrancy behind capsule")
			}
		} else if opts.Vibrancy != mygo.VibrancyNone {
			t.Fatalf("%s: unexpected vibrancy %q", platform, opts.Vibrancy)
		}
	}
}

func TestFloatingBarAntialiasing(t *testing.T) {
	host := newTestApp(t)
	host.publishFloatingBar(host.floatingBarItems())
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
		byID[it.ID] = it
		if it.Title == "" {
			t.Errorf("item %q has empty title", it.ID)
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

	a.publishFloatingBar(nil)
	w0 := a.floatingBarWidth()
	if w0 < floatingBarMinWidth || w0 > 800 {
		t.Errorf("empty width = %d, outside [%d, 800]", w0, floatingBarMinWidth)
	}
	a.publishFloatingBar(a.floatingBarItems())
	w2 := a.floatingBarWidth()
	if w2 < floatingBarMinWidth || w2 > 800 {
		t.Errorf("multi-item width = %d, out of [%d, 800]", w2, floatingBarMinWidth)
	}
	tt := ui.NewTester(a.floatingBarView, float32(w2), floatingBarHeight)
	settle(tt)
	before := tt.Image()
	a.floatingBarFlyoutID.Set(items[0].ID)
	settle(tt)
	if bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Error("active flyout signal did not highlight capsule item")
	}
	a.floatingBarFlyoutID.Set("")
	settle(tt)
	savePNG(t, tt, "floating-capsule-dark-check")
	tt.Resize(160, floatingBarHeight)
	settle(tt)
	savePNG(t, tt, "floating-capsule-narrow")
	home, homeVisible := tt.Find(tr("打开主窗口"))
	scroll := a.scrollState("floating-bar:items")
	click(t, tt, tr("下一页"))
	settle(tt)
	after, _ := tt.Find(tr("打开主窗口"))
	if !homeVisible || home != after || home.X+home.W > 160 || scroll.X() <= 0 {
		t.Errorf("narrow bar home button shifted or clipped: home=%v after=%v", home, after)
	}
	click(t, tt, tr("上一页"))
	tt.Scroll(ui.Point{X: 70, Y: 18}, 0, 50)
	settle(tt)
	if scroll.X() <= 0 {
		t.Fatal("vertical mouse wheel did not scroll the capsule horizontally")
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

func TestFloatingBarHibernationAndEligibility(t *testing.T) {
	caps.SetOS(caps.MacOS)
	t.Cleanup(func() { caps.SetOS("") })
	host := newTestApp(t)
	component, script := directoryFixtures(t, host)
	tool, err := host.importBarComponent(menuOnlySource, store.OriginUser, "", true)
	if err != nil {
		t.Fatal(err)
	}
	host.setComponentInMenuBar(tool, true)
	host.setMenuBarOn("sb-mirror", true)
	instance, _, err := host.ensureBarInstance(component)
	if err != nil || !instance.WaitIdle(2*time.Second) {
		t.Fatalf("prepare component: %v", err)
	}
	host.router.Push("/")
	host.publishFloatingBar(host.floatingBarItems())
	entries := host.floatingBarState.items.Peek()
	if len(entries) != 2 || entries[0].item.Peek().ID != component.ID || entries[1].item.Peek().ID != script.ID {
		t.Fatalf("unexpected floating bar order or restricted item: %+v", host.floatingBarItems())
	}
	if !host.hibernateBar(component.ID) {
		t.Fatal("expected idle component to hibernate")
	}
	tester := ui.NewTester(host.floatingBarView, 500, floatingBarHeight)
	settle(tester)
	host.bumpBarFor("unrelated")
	host.bump()
	host.publishFloatingBar(host.floatingBarItems())
	settle(tester)
	if host.barInsts[component.ID] != nil {
		t.Fatal("passive capsule update woke a sleeping component")
	}
	if host.floatingBarState.byID[component.ID] != entries[0] {
		t.Fatal("unchanged component lost its retained identity")
	}
	host.moveMenuComponent(script.ID, -1)
	host.publishFloatingBar(host.floatingBarItems())
	if host.floatingBarState.items.Peek()[0] != entries[1] {
		t.Fatal("menu order did not follow the stored placement")
	}
	script.CommunityMenuOnly = true
	if _, ok := host.floatingBarItemFor(script, nil); ok {
		t.Fatal("community menu-only script leaked into the capsule")
	}
	component.SBAWindows = "menuBar"
	item, ok := host.floatingBarItemFor(component, nil)
	if !ok || item.CanPanel || item.ClickMode != "menu" {
		t.Fatalf("menu-only SBA window declaration: %+v", item)
	}
	component.SBAWindows = "home panel"
	if _, ok := host.floatingBarItemFor(component, nil); ok {
		t.Fatal("component without menuBar window appeared")
	}
}

func TestFloatingBarIncrementalWidthAndRetainedItems(t *testing.T) {
	host := newTestApp(t)
	component, script := directoryFixtures(t, host)
	host.publishFloatingBar(host.floatingBarItems())
	entries := host.floatingBarState.items.Peek()
	tester := ui.NewTester(host.floatingBarView, 540, floatingBarHeight)
	settle(tester)
	other := entries[0].item.Peek()
	short := &runState{res: engine.Result{Big: "1"}}
	host.updateFloatingBarItem(script, short)
	settle(tester)
	initial := host.floatingBarWidth()
	long := &runState{res: engine.Result{Big: "123456789012", Icon: "clock"}}
	host.updateFloatingBarItem(script, long)
	settle(tester)
	requireText(t, tester, "123456789012")
	if host.floatingBarWidth() <= initial || host.floatingBarState.byID[component.ID] != entries[0] || entries[0].item.Peek() != other {
		t.Fatal("changing one script should grow the bar and retain its neighbor")
	}
	host.updateFloatingBarItem(script, short)
	settle(tester)
	if host.floatingBarWidth() != initial {
		t.Fatal("width did not return after the shorter result")
	}
	host.publishFloatingBar(nil)
	settle(tester)
	requireText(t, tester, tr("点击配置菜单组件"))
	host.publishFloatingBar(host.floatingBarItems())
	settle(tester)
	absent(t, tester, tr("点击配置菜单组件"))
}

func TestFloatingBarDisplayPlacement(t *testing.T) {
	primary := mygo.Rectangle{Width: 1920, Height: 1040}
	secondary := mygo.Rectangle{X: -360, Y: -120, Width: 360, Height: 700}
	displays := []displayInfo{{Bounds: secondary}, {Primary: true, WorkArea: primary}}
	saved := mygo.Rectangle{X: 1880, Y: 50, Width: 420, Height: 38}
	got := floatingBarPlacement(displays, saved, 420, 38)
	if got.X != 1500 || got.Y != 50 || got.Width != 420 {
		t.Fatalf("right edge: %+v", got)
	}
	saved = mygo.Rectangle{X: -330, Y: 560, Width: 220, Height: 38}
	got = floatingBarPlacement(displays, saved, 800, 38)
	if got.X != -344 || got.Y != 542 || got.Width != 344 {
		t.Fatalf("negative coordinates and width cap: %+v", got)
	}
	got = floatingBarPlacement(displays[1:], saved, 420, 38)
	if got.X != 750 || got.Y != 10 {
		t.Fatalf("disconnected display: %+v", got)
	}
	panel := floatingPanelBounds(mygo.Rectangle{X: -300, Y: -100, Width: 1, Height: 38}, secondary, 372, 470)
	if panel.X != -352 || panel.Width != 344 || panel.Y != -56 {
		t.Fatalf("narrow secondary display panel: %+v", panel)
	}
}

func TestFloatingBarMoveAndImmediateClose(t *testing.T) {
	host := newTestApp(t)
	host.floatingBarBounds = mygo.Rectangle{X: 500, Y: 40, Width: 320, Height: floatingBarHeight}
	host.floatingBarMoved(host.floatingBarBounds)
	if host.set.FloatingBarHasXY || host.floatingBarMoveTimer != nil {
		t.Fatal("programmatic placement was recorded as a drag")
	}
	moved := host.floatingBarBounds
	moved.X, moved.Y = -120, 160
	host.floatingBarMoved(moved)
	host.closeFloatingBar()
	saved := host.store.Settings()
	if !saved.FloatingBarHasXY || saved.FloatingBarX != moved.X || saved.FloatingBarY != moved.Y || host.floatingBarMoveTimer != nil {
		t.Fatal("immediate close lost the last drag position")
	}
	host.floatingBarMoved(mygo.Rectangle{X: 320, Y: 80, Width: 250, Height: floatingBarHeight})
	host.resetFloatingBarPosition()
	if host.store.Settings().FloatingBarHasXY || host.floatingBarMoveTimer != nil {
		t.Fatal("reset left a pending drag write")
	}
}

func TestFloatingBarAnchorAndClickMode(t *testing.T) {
	host := newTestApp(t)
	component, script := directoryFixtures(t, host)
	host.setBarPlacement(component.ID, store.BarPlacement{Enabled: true, MenuBar: true, MenuBarMode: "open"})
	host.publishFloatingBar(host.floatingBarItems())
	host.floatingBarBounds = mygo.Rectangle{X: -500, Y: 40, Width: 360, Height: floatingBarHeight}
	first := host.floatingBarAnchor(component.ID, 40)
	second := host.floatingBarAnchor(script.ID, 190)
	if first.X != -460 || second.X != -310 || first.Y != 40 || second.Height != floatingBarHeight {
		t.Fatalf("pointer anchors: %+v %+v", first, second)
	}
	if host.floatingBarAnchor(script.ID, 0).X <= host.floatingBarAnchor(component.ID, 0).X {
		t.Fatal("keyboard anchors ignored item order")
	}
	var opened string
	host.openDetailHook = func(id string) { opened = id }
	host.floatingBarWin = &mygo.Window{}
	defer func() { host.floatingBarWin = nil }()
	tester := ui.NewTester(host.floatingBarView, 360, floatingBarHeight)
	click(t, tester, host.floatingBarState.byID[component.ID].item.Peek().Title)
	if opened != component.ID || host.barInsts[component.ID] == nil {
		t.Fatalf("open click: detail=%q runtime=%v", opened, host.barInsts[component.ID] != nil)
	}
}

func TestFloatingBarFlyoutPinsRuntimeAndOpensStandaloneDetail(t *testing.T) {
	host := newTestApp(t)
	component, err := host.importBarSource(`<bar id="capsule-review" title="Review" surfaces="panel,detail">
	<script><![CDATA[export default {render(){return {tray:{title:"Test"},panel:h("Button",{onClick:()=>$metrix.openDetail()},"Open"),detail:h("Text",{},"Review")}}}]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	host.router.Push("/")
	host.setBarPlacement(component.ID, store.BarPlacement{Enabled: true, MenuBar: true, MenuBarMode: "panel"})
	instance, _, err := host.ensureBarInstance(component)
	if err != nil || !instance.WaitIdle(2*time.Second) {
		t.Fatalf("prepare component: %v", err)
	}
	host.barFlyouts[component.ID] = &mygo.Window{}
	host.floatingBarFlyoutID.Set(component.ID)
	host.barFlyoutActive[component.ID] = true
	if !host.barPinnedInWarmPool(component.ID) {
		t.Fatal("open capsule panel was eligible for eviction")
	}
	host.hibernateIdleBackgroundBars()
	if host.barInsts[component.ID] != instance {
		t.Fatal("memory trim closed an interactive runtime")
	}
	var opened string
	host.openDetailHook = func(id string) { opened = id }
	panel := ui.NewTester(func() {
		host.barFlyoutView(component.ID, barViewport{width: 300, height: 180}, nil)
	}, 300, 180)
	settle(panel)
	if _, ok := instance.InvokeActionSync(instance.Snapshot().Panel.OnClickID, 2*time.Second); !ok {
		t.Fatal("open detail action failed")
	}
	host.drainHeadlessPosts()
	if opened != component.ID || host.router.Path() != "/" {
		t.Fatalf("standalone=%q main=%q", opened, host.router.Path())
	}
	if host.floatingBarFlyoutID.Peek() != "" || host.barFlyoutActive[component.ID] || host.barFlyouts[component.ID] != nil {
		t.Fatal("closing a flyout left stale state")
	}
}
