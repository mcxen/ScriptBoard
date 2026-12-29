package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

func TestRhythmFlyoutHeight(t *testing.T) {
	board := newTestApp(t)
	t.Cleanup(board.closeBarInstances)
	script, _ := board.store.Script("sb-rhythm")
	inst, spec, err := board.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("Rhythm did not settle")
	}
	view := newBarViewport(inst, 512)
	for _, vibrant := range []bool{true, false} {
		measured := 0
		view.resize = func(height int) { measured = height }
		tester := ui.NewTester(func() {
			board.barRenderFlyout(inst.Snapshot(), barui.ThemeFor(true, vibrant), view, spec.Material, "barui:sb-rhythm:flyout", inst)
		}, float32(view.width), 512)
		settle(tester)
		if measured <= 0 || measured >= 512 {
			t.Fatalf("vibrancy=%v: expected content height below 512, got %d", vibrant, measured)
		}
		height := measured
		tester.Resize(float32(view.width), float32(height))
		settle(tester)
		scroll := board.scrollState("barui:sb-rhythm:flyout:panel")
		if measured != height || scroll.MaxY() > 0 {
			t.Fatalf("vibrancy=%v: panel did not fit after resizing to %d", vibrant, height)
		}
		tester.Resize(float32(view.width), float32(height-2))
		settle(tester)
		if scroll.MaxY() == 0 {
			t.Fatalf("vibrancy=%v: panel had at least 2 points of unused height", vibrant)
		}
	}
}

func TestRhythmBuiltinUpgrade(t *testing.T) {
	board := newTestApp(t)
	script, _ := board.store.Script("sb-rhythm")
	source113, err := os.ReadFile("testdata/legacy/sb-rhythm-1.1.3.bar")
	if err != nil {
		t.Fatal(err)
	}
	shipped := strings.Replace(string(source113), `version="1.1.3"`, `version="1.1.2"`, 1)
	shipped = strings.Replace(shipped, `          key: "rhythm-range",`+"\n", "", 1)
	shipped = strings.Replace(shipped, `          key: "rhythm-view",`+"\n", "", 1)
	shipped = strings.Replace(shipped, "        detailKey: guideKey,\n", "", 1)
	viewStart := strings.Index(shipped, `        h("Segmented", {`)
	rangeStart := strings.Index(shipped, `        viewMode === "calendar" ? null : h("Segmented", {`)
	if viewStart < 0 || rangeStart <= viewStart {
		t.Fatal("expected the view switch above the optional date range")
	}
	rangeEnd := strings.Index(shipped[rangeStart:], `        h("Spacer"),`)
	if rangeEnd < 0 {
		t.Fatal("missing end of range control")
	}
	shipped = shipped[:viewStart] + shipped[rangeStart:rangeStart+rangeEnd] + shipped[viewStart:rangeStart] + shipped[rangeStart+rangeEnd:]
	previous := strings.Replace(shipped, `version="1.1.2"`, `version="1.1.0"`, 1)
	previous = strings.Replace(previous, "        preferredHeight: 387,\n        dynamicHeight: true,\n", "", 1)
	previous = strings.Replace(previous, `lang = !env || !env.lang || env.lang === "zh" ? "zh" : "en";`, `lang = env && env.lang === "en" ? "en" : "zh";`, 1)
	for _, source := range []string{previous, shipped, string(source113), string(source113) + "\n", strings.Replace(previous, "Daily rhythm", "My rhythm", 1), shipped + "\n"} {
		script.Source = source
		script.Name = "My Rhythm"
		if err := board.store.SaveScript(script); err != nil {
			t.Fatal(err)
		}
		if err := board.ensureBuiltinBars(); err != nil {
			t.Fatal(err)
		}
		got, _ := board.store.Script(script.ID)
		want := source
		if source == previous || source == shipped || source == string(source113) {
			want = bar.BuiltinRhythmBar
		}
		if got.Source != want || got.Name != script.Name {
			t.Fatalf("unexpected Rhythm upgrade result for customized=%v", source != previous)
		}
	}
}

func waitForText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !tt.HasText(want) {
		time.Sleep(10 * time.Millisecond)
		settle(tt)
	}
	requireText(t, tt, want)
}

func TestRhythmBarFullDetailView(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)

	sc, ok := a.store.Script("sb-rhythm")
	if !ok {
		t.Fatal("missing seeded sb-rhythm bar")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	openID := ""
	for _, action := range bar.CollectActions(inst.Snapshot()) {
		if action.Type == "Button" && action.Text == "统计详情" {
			openID = action.ID
			break
		}
	}
	if openID == "" {
		t.Fatalf("missing custom detail action: %+v", bar.CollectActions(inst.Snapshot()))
	}
	inst.ActionsFor(inst.Snapshot())(openID, nil)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.router.Path() != "/full/sb-rhythm" {
		time.Sleep(10 * time.Millisecond)
		settle(tt)
	}
	if a.router.Path() != "/full/sb-rhythm" {
		t.Fatalf("openDetail path = %q, want /full/sb-rhythm", a.router.Path())
	}
	settle(tt)
	settle(tt)

	requireText(t, tt, "节律统计")
	requireText(t, tt, "喝水曲线")
	requireText(t, tt, "站立节律")
	requireText(t, tt, "连续达标")
	requireText(t, tt, "近 7 天节奏")

	click(t, tt, "+250 ml")
	if inst, ok := a.barInsts["sb-rhythm"]; !ok || inst == nil {
		t.Fatal("missing rhythm bar instance")
	} else {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && inst.Snapshot().Tray.Title != "1/8 · 0/6" {
			time.Sleep(10 * time.Millisecond)
			settle(tt)
		}
		if got := inst.Snapshot().Tray.Title; got != "1/8 · 0/6" {
			t.Fatalf("tray title after logging from full detail = %q, want 1/8 · 0/6", got)
		}
	}

	tabs, ok := tt.Find("月历")
	if !ok {
		t.Fatal("missing calendar tab")
	}
	click(t, tt, "月历")
	waitForText(t, tt, "本月节律")
	if current, found := tt.Find("月历"); !found || current != tabs {
		t.Fatalf("calendar tab moved from %v to %v", tabs, current)
	}
	savePNG(t, tt, "37-rhythm-calendar")
	click(t, tt, "明细")
	waitForText(t, tt, "最近 14 天记录")
	savePNG(t, tt, "37-rhythm-detail")

	click(t, tt, "曲线")
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Rhythm insights")
	requireText(t, tt, "Water curve")
	savePNG(t, tt, "37-rhythm-detail-en")
}

func TestRhythmBarFullDetailPhone(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	a.router.Push("/full/sb-rhythm")
	settle(tt)
	settle(tt)
	requireText(t, tt, "节律统计")
	requireText(t, tt, "喝水曲线")
	requireText(t, tt, "站立节律")
	savePNG(t, tt, "37-rhythm-detail-phone")
}

func makeGalleryDetailBarSource(banner string) string {
	return `<bar id="test-gallery-detail" title="Gallery Detail" icon="image" surfaces="panel,detail">
  <script><![CDATA[
    let count = 0;
    const slides = [
      { src: "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", title: "Slide Alpha", caption: "Carousel Caption Alpha" },
      { src: "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", title: "Slide Beta", caption: "Carousel Caption Beta" }
    ];
    const gridPhotos = [
      { src: slides[0].src, title: "Grid Photo 1", caption: "Lightbox Caption Alpha" },
      { src: slides[1].src, title: "Grid Photo 2", caption: "Lightbox Caption Beta" }
    ];
    export default {
      render() {
        return {
          tray: { title: "G:" + count },
          panel: h("Column", {}, h("Text", {}, "Panel " + count)),
          detail: h("Column", { gap: 12 },
            h("Text", {}, "` + banner + `"),
            h("Text", {}, "Count: " + count),
            h("Button", { onClick: () => { count++; $metrix.invalidate(); } }, "Increment"),
            h("Gallery", { layout: "carousel", height: 200, items: slides }),
            h("Gallery", { layout: "grid", columns: 2, items: gridPhotos })
          )
        };
      }
    };
  ]]></script>
</bar>`
}

func TestBarFullDetailIgnoresUnrelatedAppBumpAndRefreshesOnOwnUpdates(t *testing.T) {
	a := newTestApp(t)
	src := makeGalleryDetailBarSource("Initial Banner")
	sc, err := a.importBarSource(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("test gallery bar did not settle")
	}

	// 1. Main window /full/{id}: verify carousel index and open lightbox survive
	// unrelated a.bump() and another .bar component's bumpBarFor.
	tt := ui.NewTester(a.view, 1280, 900)
	a.router.Push("/full/" + sc.ID)
	settle(tt)
	requireText(t, tt, "Initial Banner")
	requireText(t, tt, "Count: 0")
	requireText(t, tt, "Slide Alpha")
	requireText(t, tt, "1 / 2")

	// Advance carousel to slide 2.
	click(t, tt, "›")
	requireText(t, tt, "Slide Beta")
	requireText(t, tt, "2 / 2")

	// Open grid lightbox on photo 2.
	click(t, tt, "Grid Photo 2")
	requireText(t, tt, "Lightbox Caption Beta")

	// Fire unrelated global app ticks and another .bar component's update.
	for i := 0; i < 5; i++ {
		a.bump()
		a.bumpBarFor("sb-rhythm")
		settle(tt)
	}
	// Neither carousel nor lightbox may be reset by unrelated updates.
	requireText(t, tt, "Slide Beta")
	requireText(t, tt, "Lightbox Caption Beta")

	// Close lightbox via Escape and verify component's own action still updates detail.
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	absent(t, tt, "Lightbox Caption Beta")

	click(t, tt, "Increment")
	waitForText(t, tt, "Count: 1")

	// Pause & resume via placement must still refresh the detail view.
	pl := a.barPlacement(sc.ID)
	pl.Enabled = false
	a.setBarPlacement(sc.ID, pl)
	settle(tt)
	requireText(t, tt, "已停用")

	pl.Enabled = true
	a.setBarPlacement(sc.ID, pl)
	settle(tt)
	waitForText(t, tt, "Initial Banner")

	// Editing and saving source via saveBarScript (editor/community path) must
	// also refresh the detail view without relying on global a.rev.
	updatedSrc := makeGalleryDetailBarSource("Updated Banner")
	sp, _, err := bar.CompileCheck(updatedSrc)
	if err != nil {
		t.Fatal(err)
	}
	sc.Source = updatedSrc
	if err := a.saveBarScript(sc, sp); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	waitForText(t, tt, "Updated Banner")

	// 2. Standalone detailWindowView(id): unrelated a.bump() must not tear down
	// barFullDetailView either.
	win := ui.NewTester(func() { a.detailWindowView(sc.ID) }, 900, 640)
	settle(win)
	requireText(t, win, "Updated Banner")
	requireText(t, win, "Slide Alpha")
	click(t, win, "›")
	requireText(t, win, "Slide Beta")
	for i := 0; i < 5; i++ {
		a.bump()
		a.bumpBarFor("sb-rhythm")
		settle(win)
	}
	requireText(t, win, "Slide Beta")
	click(t, win, "Increment")
	waitForText(t, win, "Count: 1")
}

func TestDetailWindowPreferredSizingAndHostStateIsolation(t *testing.T) {
	a := newTestApp(t)
	// 1. Verify detailWindowDimensions honors preferredWidth/Height on sb-rhythm (1120x760).
	rhythmSc, ok := a.store.Script("sb-rhythm")
	if !ok {
		t.Fatal("missing sb-rhythm")
	}
	if inst, _, err := a.ensureBarInstance(rhythmSc); err != nil {
		t.Fatal(err)
	} else if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("sb-rhythm did not settle")
	}
	rw, rh := a.detailWindowDimensions(rhythmSc)
	if rw != 1120 || rh != 760 {
		t.Fatalf("sb-rhythm detailWindowDimensions = %dx%d, want 1120x760", rw, rh)
	}

	// 2. Verify main window and standalone detail window isolate gallery/carousel/scroll state.
	src := makeGalleryDetailBarSource("Isolation Check")
	sc, err := a.importBarSource(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("gallery bar did not settle")
	}

	mainTT := ui.NewTester(a.view, 1280, 900)
	a.router.Push("/full/" + sc.ID)
	settle(mainTT)
	requireText(t, mainTT, "Slide Alpha")

	// Standalone detail window opened at compact narrow width (460x640) while
	// main window is wide (1280x900).
	winTT := ui.NewTester(func() { a.detailWindowView(sc.ID) }, 460, 640)
	settle(winTT)
	requireText(t, winTT, "Slide Alpha")

	// Advance carousel in main window -> standalone window must stay on Slide Alpha!
	click(t, mainTT, "›")
	requireText(t, mainTT, "Slide Beta")
	settle(winTT)
	requireText(t, winTT, "Slide Alpha")

	// Open lightbox in main window -> standalone window must NOT open lightbox!
	click(t, mainTT, "Grid Photo 2")
	requireText(t, mainTT, "Lightbox Caption Beta")
	settle(winTT)
	absent(t, winTT, "Lightbox Caption Beta")

	// Trigger component's own re-render while lightbox is open in main window:
	// GalleryState persistence must keep the lightbox open!
	a.bumpBarFor(sc.ID)
	settle(mainTT)
	requireText(t, mainTT, "Lightbox Caption Beta")

	// Verify distinct host state prefixes exist in app maps.
	hasMain, hasWin := false, false
	for k := range a.barGalleryStates {
		if strings.HasPrefix(k, "barui:"+sc.ID+":detail:main:") {
			hasMain = true
		}
		if strings.HasPrefix(k, "barui:"+sc.ID+":detail:win:") {
			hasWin = true
		}
	}
	if !hasMain || !hasWin {
		t.Fatalf("expected isolated barGalleryStates for main and win hosts, got keys: %v", a.barGalleryStates)
	}

	// Cleanup via retireBar must purge gallery states and scrolls.
	a.retireBar(sc.ID)
	for k := range a.barGalleryStates {
		if strings.HasPrefix(k, "barui:"+sc.ID+":") {
			t.Fatalf("retireBar leaked barGalleryStates key %q", k)
		}
	}
}

func newBenchmarkRhythmApp(b *testing.B) *app {
	b.Helper()
	a, err := newApp(b.TempDir(), true)
	if err != nil {
		b.Fatal(err)
	}
	registerHeadlessApp(a)
	b.Cleanup(func() {
		unregisterHeadlessApp(a)
		a.closeHeadless()
		a.closeBarInstances()
	})
	sc, ok := a.store.Script("sb-rhythm")
	if !ok {
		b.Fatal("missing sb-rhythm")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		b.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		b.Fatal("sb-rhythm did not settle")
	}
	return a
}

func BenchmarkRhythmBarDetailFrame(b *testing.B) {
	b.Run("bar_detail_view/idle_frame", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		det := ui.NewTester(func() { a.barFullDetailView("sb-rhythm", false) }, 1280, 900)
		settle(det)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			det.Frame()
		}
	})
	b.Run("bar_detail_view/bar_item_bump", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		det := ui.NewTester(func() { a.barFullDetailView("sb-rhythm", false) }, 1280, 900)
		settle(det)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			a.bumpBarFor("sb-rhythm")
			det.Frame()
		}
	})
	b.Run("bar_detail_view/unrelated_app_bump", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		det := ui.NewTester(func() { a.barFullDetailView("sb-rhythm", false) }, 1280, 900)
		settle(det)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			a.bump()
			det.Frame()
		}
	})
	b.Run("detail_window/unrelated_app_bump", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		win := ui.NewTester(func() { a.detailWindowView("sb-rhythm") }, 980, 680)
		settle(win)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			a.bump()
			win.Frame()
		}
	})
	b.Run("main_window/idle_frame", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		tt := ui.NewTester(a.view, 1280, 900)
		a.router.Push("/full/sb-rhythm")
		settle(tt)
		settle(tt)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})
	b.Run("main_window/bar_item_bump", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		tt := ui.NewTester(a.view, 1280, 900)
		a.router.Push("/full/sb-rhythm")
		settle(tt)
		settle(tt)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			a.bumpBarFor("sb-rhythm")
			tt.Frame()
		}
	})
	b.Run("main_window/unrelated_app_bump", func(b *testing.B) {
		a := newBenchmarkRhythmApp(b)
		tt := ui.NewTester(a.view, 1280, 900)
		a.router.Push("/full/sb-rhythm")
		settle(tt)
		settle(tt)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			a.bump()
			tt.Frame()
		}
	})
}

func TestFieldAtlasFloatingDetailHosts(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	source, err := os.ReadFile("../docs/examples/field-atlas.bar")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := a.importBarSource(string(source))
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("atlas did not settle")
	}

	main := ui.NewTester(a.view, 1280, 900)
	a.router.Push("/full/" + sc.ID)
	settle(main)
	waitForText(t, main, "Stations")
	click(t, main, "Stations")
	requireText(t, main, "Kent Ridge")
	a.bumpBarFor(sc.ID)
	settle(main)
	requireText(t, main, "Kent Ridge")

	win := ui.NewTester(func() { a.detailWindowView(sc.ID) }, 900, 640)
	settle(win)
	requireText(t, win, "Stations")
	absent(t, win, "Kent Ridge") // the detached window has its own menu state
	click(t, win, "Stations")
	click(t, win, "Kent Ridge")
	waitForText(t, win, "27.6 °C")
	win.Key(0, ui.KeyEscape)
	settle(win)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && win.HasText("27.6 °C") {
		time.Sleep(time.Millisecond * 10)
		settle(win)
	}
	absent(t, win, "27.6 °C")
	requireText(t, win, "Station atlas")
	settle(main)
	requireText(t, main, "Kent Ridge")
	click(t, main, "West Lake")
	waitForText(t, main, "18.4 °C")
}
