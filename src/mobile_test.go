package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestMobileTabBarHidesForKeyboard(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	settle(tt)
	requireText(t, tt, "组件")
	absent(t, tt, "菜单管理")

	// Opening the on-screen keyboard raises the bottom safe-area inset above 120 DIPs.
	tt.SetInsets(0, 0, 260, 0)
	settle(tt)
	if tt.HasExactText("组件") || tt.HasExactText("社区") {
		t.Errorf("bottom tabBar still visible while software keyboard inset is active: %v", tt.Texts())
	}

	// Dismissing the keyboard back to the home-indicator inset restores the tab bar.
	tt.SetInsets(0, 0, 34, 0)
	settle(tt)
	requireText(t, tt, "组件")
	absent(t, tt, "菜单管理")
}

func TestMobileCardLongPressActionSheet(t *testing.T) {
	t.Cleanup(func() { caps.SetPlatform("") })
	caps.SetPlatform(caps.Mobile)

	a := newTestApp(t, "fx")
	a.set.SetHomeOrder([]string{"cal", "fx"})
	var shared []mygo.ShareOptions
	a.shareFn = func(opts mygo.ShareOptions) error {
		shared = append(shared, opts)
		return nil
	}

	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	settle(tt)

	// Locate a visible text node inside the fx card body on phone home.
	var fxPos ui.Rect
	found := false
	for _, s := range tt.Texts() {
		if len(s) >= 5 && s[:5] == "USD /" {
			if info, ok := tt.AccessNamed(s); ok {
				fxPos = info.Bounds
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("missing fx card text on phone home: %v", tt.Texts())
	}
	cx := fxPos.X + fxPos.W/2
	cy := fxPos.Y + fxPos.H/2

	tt.FingerDown(ui.Point{X: cx, Y: cy})
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.FingerUp(ui.Point{X: cx, Y: cy})
	settle(tt)

	if !a.sheetOpen {
		t.Fatalf("expected long-press action sheet to open; path=%s", a.router.Path())
	}
	if got := a.router.Path(); got != "/" {
		t.Fatalf("long press navigated to %q instead of staying on home", got)
	}
	requireText(t, tt, "刷新数据")
	requireText(t, tt, "分享脚本")
	requireText(t, tt, "从总览移除")

	click(t, tt, "分享脚本")
	if a.sheetOpen {
		t.Errorf("expected action sheet to close after tapping action")
	}
	if len(shared) != 1 || shared[0].Text == "" {
		t.Fatalf("expected Share callback with script export, got %+v", shared)
	}
}

func TestMobileZoomableGalleryAndReset(t *testing.T) {
	t.Cleanup(func() {
		caps.SetPlatform("")
		setLang(langZH)
	})
	caps.SetPlatform(caps.Mobile)

	a := newTestApp(t)
	sc := store.Script{
		ID:     "gallery-mob",
		Name:   "必应壁纸",
		Home:   false,
		Origin: store.OriginUser,
		Source: `export function meta() { return { name: "必应壁纸", sources: {} }; }
export function render(ctx) { return { title: "必应壁纸", big: "2", sub: "", lines: [], chart: null, images: [] }; }`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"http://x/1.png", "http://x/2.png"} {
		if _, err := a.cache.PutBlob(sc.ID, u, pngBytes(t)); err != nil {
			t.Fatal(err)
		}
	}
	a.keepImages(sc, []engine.Image{
		{URL: "http://x/1.png", Caption: "one"},
		{URL: "http://x/2.png", Caption: "two"},
	}, time.Now())

	tt := ui.NewTester(a.view, 390, 844)
	a.router.Push("/full/gallery-mob")
	settle(tt)
	settle(tt)

	if a.galleryZoom.Peek().Scale != 1 {
		t.Fatalf("initial zoom scale = %v, want 1", a.galleryZoom.Peek().Scale)
	}
	requireText(t, tt, "分享")

	// Zoom in via double-click / state and reset via the floating scale pill.
	z := a.galleryZoom.Peek()
	z.Scale = 2
	a.galleryZoom.Set(z)
	settle(tt)
	requireText(t, tt, "2.0×")
	click(t, tt, "2.0×")
	if a.galleryZoom.Peek().Scale != 1 {
		t.Errorf("scale after tapping reset pill = %v, want 1", a.galleryZoom.Peek().Scale)
	}

	// Switching images also resets active zoom back to 1x.
	z = a.galleryZoom.Peek()
	z.Scale = 2.5
	a.galleryZoom.Set(z)
	settle(tt)
	click(t, tt, "›")
	requireText(t, tt, "2 / 2")
	if a.galleryZoom.Peek().Scale != 1 {
		t.Errorf("scale after switching photo = %v, want 1", a.galleryZoom.Peek().Scale)
	}

	// Verify English localization on mobile gallery & ActionSheet labels.
	a.set.Lang = langEN
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Share")
	onlyEnglish(t, tt, "mobile:gallery")

	aEn := newTestApp(t, "fx")
	aEn.set.Lang = langEN
	setLang(langEN)
	ttEn := ui.NewTester(aEn.view, 390, 844)
	settle(ttEn)
	settle(ttEn)
	aEn.sheetScriptID = "fx"
	aEn.sheetOpen = true
	aEn.bump()
	settle(ttEn)
	requireText(t, ttEn, "Refresh data")
	requireText(t, ttEn, "Share script")
	requireText(t, ttEn, "Remove from Overview")
	if mobile.Current() == mobile.Cupertino {
		requireText(t, ttEn, "Cancel")
	}
	onlyEnglish(t, ttEn, "mobile:actionsheet")
}

func TestMobilePlatformAndSystemBarsAndState(t *testing.T) {
	t.Cleanup(func() { caps.SetPlatform("") })
	caps.SetPlatform(caps.Mobile)

	a := newTestApp(t)
	if !isMobile() || !a.touchUI() {
		t.Errorf("expected isMobile() and touchUI() to be true when caps platform is Mobile")
	}

	hooked := false
	a.openSettingsHook = func() { hooked = true }
	a.goTo("/settings")
	if hooked {
		t.Errorf("mobile goTo(/settings) invoked desktop openSettingsHook")
	}
	if got := a.router.Path(); got != "/settings" {
		t.Errorf("router path = %q, want /settings", got)
	}

	tt := ui.NewTester(a.view, 390, 844)
	a.router.Push("/bar")
	settle(tt)
	if got := a.router.Location(); got != "/edit" {
		t.Fatalf("mobile component directory alias = %q", got)
	}
	requireText(t, tt, tr("新建组件"))
	absent(t, tt, "投放矩阵")

	// SystemBars style mapping across modes & skins.
	cases := []struct {
		mode string
		mac  bool
		dark bool
		want mygo.BarStyle
	}{
		{themeSystem, false, false, mygo.BarStyleAuto},
		{themeSystem, false, true, mygo.BarStyleAuto},
		{themeSystem, true, false, mygo.BarStyleDark},
		{themeLight, false, false, mygo.BarStyleDark},
		{themeDark, false, true, mygo.BarStyleLight},
	}
	for _, tc := range cases {
		if got := systemBarStyle(tc.mode, tc.mac, tc.dark); got != tc.want {
			t.Errorf("systemBarStyle(%q, %v, %v) = %q, want %q", tc.mode, tc.mac, tc.dark, got, tc.want)
		}
	}

	// Mobile background-kill state encoding & restoration.
	a.router.Push("/full/weight")
	a.settingsTab = "about"
	a.editTab = 2
	raw := a.encodeAppState()

	a2 := newTestApp(t)
	a2.restoreAppState(raw)
	if a2.router.Path() != "/full/weight" || a2.settingsTab != "about" || a2.editTab != 2 {
		t.Errorf("restored state mismatch: path=%q tab=%q editTab=%d", a2.router.Path(), a2.settingsTab, a2.editTab)
	}

	a3 := newTestApp(t)
	a3.restoreAppState([]byte(`{"path":"/unknown-route","settingsTab":"nope","editTab":99}`))
	if a3.router.Path() != "/" || a3.editTab != 0 {
		t.Errorf("invalid restored state should be ignored: path=%q editTab=%d", a3.router.Path(), a3.editTab)
	}
}

func TestPullToRefreshStateLifecycle(t *testing.T) {
	a := newTestApp(t, "fx")
	scripts := a.homeScripts()
	if len(scripts) == 0 {
		t.Fatal("expected built-in home scripts")
	}
	if a.anyHomeRefreshing(scripts) {
		t.Fatal("unexpected refreshing state initially")
	}

	// Render Home, FullView, and Community with stale Refreshing=true and verify
	// headless frames clear them cleanly instead of looping AnimationFrame.
	a.homeRefresh.Set(true)
	a.fullRefresh.Set(true)
	a.commRefresh.Set(true)

	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if a.homeRefresh.Peek() {
		t.Errorf("homeRefresh.Refreshing did not clear after synchronous settle")
	}

	a.router.Push("/full/fx")
	settle(tt)
	if a.fullRefresh.Peek() {
		t.Errorf("fullRefresh.Refreshing did not clear after synchronous settle")
	}

	a.router.Push("/community")
	settle(tt)
	if a.commRefresh.Peek() {
		t.Errorf("commRefresh.Refreshing did not clear after synchronous settle")
	}

	// Synchronous refreshAllHome triggers all home cards safely without panic.
	a.refreshAllHome(scripts)
	if a.anyHomeRefreshing(scripts) {
		t.Errorf("expected offline synchronous refreshAllHome to settle immediately")
	}
}

func TestMobilePerformanceLifecycleAndCache(t *testing.T) {
	t.Cleanup(func() {
		caps.SetPlatform("")
		setLang(langZH)
	})
	caps.SetPlatform(caps.Mobile)

	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	a.now = func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, time.Local) }

	// 1. Mobile Home (caps.Mobile) renders cleanly without stamping floating hover
	// toolbars over narrow 2-column cards.
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	settle(tt)
	savePNG(t, tt, "38-mobile-home")

	// 2. Mobile decode limits & bounded LRU bitmap eviction.
	if got := cardImageMaxSide(); got != mobileImageMaxSide {
		t.Fatalf("cardImageMaxSide() on mobile = %d, want %d", got, mobileImageMaxSide)
	}
	if got := fullImageMaxSide(); got != mobileImageFullMaxSide {
		t.Fatalf("fullImageMaxSide() on mobile = %d, want %d", got, mobileImageFullMaxSide)
	}
	if got := bitmapCacheLimit(); got != mobileBitmapCacheLimit {
		t.Fatalf("bitmapCacheLimit() on mobile = %d, want %d", got, mobileBitmapCacheLimit)
	}
	for i := 0; i < mobileBitmapCacheLimit+6; i++ {
		a.storeBitmap("img-"+string(rune('a'+i%26))+string(rune('0'+i/26)), nil)
	}
	if got := len(a.bitmaps); got != mobileBitmapCacheLimit {
		t.Fatalf("LRU bitmap cache size = %d, want capped at %d", got, mobileBitmapCacheLimit)
	}

	// 3. Memory warning releases decoded bitmaps and preview caches cleanly.
	a.comm.previews = map[string]*commPreviewEntry{
		"demo": {loading: false},
	}
	a.onMemoryWarning()
	if len(a.bitmaps) != 0 || len(a.bitmapOrder) != 0 {
		t.Fatalf("expected onMemoryWarning to clear bitmaps, got len=%d order=%d", len(a.bitmaps), len(a.bitmapOrder))
	}
	if len(a.comm.previews) != 0 {
		t.Fatalf("expected onMemoryWarning to clear community previews, got %d", len(a.comm.previews))
	}

	// 4. Pause state suppresses background live/bar work until resumed.
	a.setPaused(true)
	if !a.isPaused() {
		t.Fatal("expected isPaused() to be true")
	}
	a.live.on.Store(true)
	a.liveCheck()
	if a.live.on.Load() {
		t.Fatal("expected liveCheck to clear active flag when paused")
	}
	a.setPaused(false)
	if a.isPaused() {
		t.Fatal("expected isPaused() to be false after resume")
	}

	// 5. metaOf caches per (id, lang, source) and invalidates when source or lang changes.
	sc, ok := a.store.Script("weight")
	if !ok {
		t.Fatal("missing weight script")
	}
	m1, err := a.metaOf(sc)
	if err != nil || m1.Name == "" {
		t.Fatalf("metaOf(weight) failed: %v", err)
	}
	scEdited := sc
	scEdited.Source = `export function meta() { return { name: "新体重", icon: "scale", sources: {} }; }
export function render() { return { title: "新体重", big: "60", sub: "", lines: [], chart: null }; }`
	m2, err := a.metaOf(scEdited)
	if err != nil || m2.Name != "新体重" {
		t.Fatalf("metaOf after source change = %q (err=%v), want 新体重", m2.Name, err)
	}
}

func TestMobileTraySyncDoesNotStartBarRuntime(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })

	for _, tc := range []struct {
		name string
		sync func(*app, string)
	}{
		{"placement or import", func(a *app, _ string) { a.syncBarMenuBar() }},
		{"component snapshot", func(a *app, id string) { a.syncBarMenuBarFor(id) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t)
			sc, err := a.importBarSource(`<bar id="mobile-tray-fixture" title="Fixture"><script><![CDATA[
				export default { render() { return { panel: h("Text", null, "Mobile fixture") }; } };
			]]></script></bar>`)
			if err != nil {
				t.Fatal(err)
			}
			if pl := a.barPlacement(sc.ID); !pl.Enabled || !pl.MenuBar {
				t.Fatal("test must retain an enabled desktop placement")
			}
			a.win = new(mygo.Window) // Startup's desktop-only guard cannot protect a running app.
			tc.sync(a, sc.ID)
			a.win = nil
			if a.barInsts[sc.ID] != nil {
				t.Fatal("a mobile tray sync created a .bar instance")
			}
			a.refreshBar(sc.ID)
			if a.barInsts[sc.ID] == nil {
				t.Fatal("in-app refresh did not start the .bar runtime")
			}
		})
	}
}

func TestMobileScriptMenuSyncDoesNotInitializeDesktopTrays(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })
	a := newTestApp(t)
	a.win = new(mygo.Window)
	a.syncMenuBar()
	a.win = nil
	if a.bars != nil || a.barSig != nil {
		t.Fatal("mobile script menu sync initialized desktop tray state")
	}
}

func TestMobileBarSchedulerIgnoresLastSelectionOutsideMenu(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })
	a := newTestApp(t)
	sc, err := a.importBarSource(`<bar id="mobile-periodic-fixture" title="Fixture"><script><![CDATA[
		export default { render() { return { panel: h("Text", null, "Periodic fixture") }; } };
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}

	a.setComponentHome(sc, false)
	if got := a.componentConfig(sc).Home.Visible; got {
		t.Fatalf("overview visibility for %s = %v", sc.ID, got)
	}
	// Hold the worker offline without disabling the scheduler's own guard.
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	inst.WaitIdle(time.Second)
	a.set.Offline = false
	last := map[string]time.Time{}
	now := time.Now()

	a.refreshBarsDue(now, last)
	if !last[sc.ID].IsZero() {
		t.Fatal("last-selected non-Home component was refreshed outside Menu Management")
	}
	a.router.Push("/bar/" + sc.ID)
	a.setPaused(true)
	a.refreshBarsDue(now, last)
	if !last[sc.ID].IsZero() {
		t.Fatal("component was refreshed while app was paused")
	}
	a.setPaused(false)
	a.refreshBarsDue(now, last)
	if last[sc.ID] != now {
		t.Fatal("visible Menu Management component was not refreshed")
	}
	inst.WaitIdle(time.Second)
	a.refreshBarsDue(now.Add(time.Second), last)
	if last[sc.ID] != now {
		t.Fatal("mobile component was refreshed before its next interval")
	}

	a.setComponentHome(sc, true)
	if got := a.componentConfig(sc).Home.Visible; !got {
		t.Fatalf("overview visibility for %s = %v", sc.ID, got)
	}
	a.router.Back()
	next := now.Add(24 * time.Hour)
	a.refreshBarsDue(next, last)
	if last[sc.ID] != next {
		t.Fatal("Home component stopped refreshing after leaving Menu Management")
	}
	pl := a.barPlacement(sc.ID)
	pl.Enabled = false
	a.setBarPlacement(sc.ID, pl)
	a.refreshBarsDue(next.Add(24*time.Hour), last)
	if _, exists := last[sc.ID]; exists {
		t.Fatal("disabled Home component still has an active refresh timestamp")
	}
}

func TestMobileMenuPreviewInteractionSurvivesUnrelatedBarUpdate(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })
	a := newTestApp(t)
	sc, err := a.importBarSource(`<bar id="mobile-interaction" title="Mobile interaction"><script><![CDATA[
		let count = 0;
		export default {
			render() {
				return { panel: h("Column", null,
					...Array.from({length: 14}, (_, i) => h("Text", null, "Filler " + i)),
					h("Text", null, "Mobile count " + count),
					h("Button", { onClick: () => { count++; $metrix.invalidate(); } }, "Increase count")) };
			}
		};
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	inst := a.barInsts[sc.ID]
	if inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatal("mobile preview did not finish initial rendering")
	}
	settle(tt)
	tt.Scroll(ui.Point{X: 195, Y: 470}, 0, 120)
	settle(tt)
	ss := a.scrollState("stage:" + sc.ID + ":false")
	wantY := ss.Y()
	if wantY <= 0 {
		t.Fatal("expected the mobile workbench to scroll")
	}
	a.bumpBarFor("unrelated-component")
	settle(tt)
	if got := ss.Y(); got != wantY {
		t.Fatalf("unrelated component update changed mobile scroll offset from %v to %v", wantY, got)
	}
	requireText(t, tt, "Mobile count 0")
	click(t, tt, "Increase count")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("mobile preview action did not finish")
	}
	settle(tt)
	requireText(t, tt, "Mobile count 1")
}
