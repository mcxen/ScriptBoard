package main

import (
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/caps"
)

func TestMobileUnrelatedBarRefreshIsolated(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })
	if caps.OS() != caps.Android {
		t.Fatal("not Android mode")
	}
	a := newTestApp(t)
	a.set.Offline = true
	other, err := a.importBarSource(`<bar id="android-review-other" title="Other"><script><![CDATA[
    let n=0; export default {render(){n++;return {panel:h("Text", {}, "Other panel "+n)};}};
    ]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := a.importBarSource(`<bar id="android-review-main" title="Review selected" surfaces="panel,detail"><script><![CDATA[
    let count=0;
    export default {render(){return {
      panel:h("Column",{},
        h("Text",{},"Review count "+count),
        h("Button",{onClick:()=>{count++;$metrix.invalidate();}},"Review increment"),
        h("Button",{onClick:()=>$metrix.openDetail()},"Review open detail")),
      detail:h("Column",{},h("Text",{},"Review detail"),h("Text",{},"Detail count "+count))};}};
    ]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	// Mobile import defaults changed between historical draft and latest main.
	for _, s := range []string{other.ID, sc.ID} {
		v, ok := a.store.Script(s)
		if !ok {
			t.Fatal("missing fixture")
		}
		a.setComponentHome(v, false)
		if got := a.componentConfig(v).Home.Visible; got {
			t.Fatalf("overview visibility for %s = %v", v.ID, got)
		}
	}
	a.router.Push("/bar/" + sc.ID)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	inst := a.barInsts[sc.ID]
	if inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatal("initial preview failed")
	}
	settle(tt)
	tt.Scroll(ui.Point{X: 18, Y: 320}, 0, 75)
	settle(tt)
	ss := a.scrollState("stage:" + sc.ID + ":false")
	if ss.Y() <= 0 {
		t.Fatal("preview did not scroll")
	}
	btnID := func() uint64 {
		for _, n := range tt.Access().Nodes {
			if n.Label == "Review increment" {
				return n.ID
			}
		}
		return 0
	}
	prev := btnID()
	if prev == 0 {
		t.Fatal("preview button not mounted")
	}
	initialY := ss.Y()
	for i := 0; i < 5; i++ {
		a.bumpBarFor(other.ID)
		settle(tt)
	}
	prev = btnID()
	startStats := tt.Stats()
	samples := make([]float64, 0, 30)
	changes := 0
	for i := 0; i < 30; i++ {
		start := time.Now()
		a.bumpBarFor(other.ID)
		settle(tt)
		samples = append(samples, float64(time.Since(start).Microseconds())/1000)
		now := btnID()
		if now == 0 {
			t.Fatal("preview button disappeared")
		}
		if now != prev {
			changes++
		}
		prev = now
		if ss.Y() != initialY {
			t.Fatalf("scroll changed %.1f -> %.1f", initialY, ss.Y())
		}
	}
	endStats := tt.Stats()
	if changes != 0 || endStats.Made != startStats.Made || endStats.Frames != startStats.Frames {
		t.Errorf("unrelated component revision rebuilt or rendered selected view: identities=%d nodes=%d frames=%d", changes, endStats.Made-startStats.Made, endStats.Frames-startStats.Frames)
	}
	sort.Float64s(samples)
	t.Logf("METRIC n=30 p50_ms=%.3f p95_ms=%.3f max_ms=%.3f identity_transitions=%d nodes_made=%d measured=%d frames=%d bindings=%d scroll_y=%.1f", (samples[14]+samples[15])/2, samples[28], samples[29], changes, endStats.Made-startStats.Made, endStats.Measured-startStats.Measured, endStats.Frames-startStats.Frames, endStats.Bindings-startStats.Bindings, initialY)

	otherInst, _, err := a.ensureBarInstance(other)
	if err != nil || otherInst == nil || !otherInst.WaitIdle(3*time.Second) {
		t.Fatal("other preview initial render unavailable")
	}
	settle(tt)
	prev = btnID()
	runPhase := func(label string, n int, request func()) {
		t.Helper()
		samples := make([]float64, 0, n)
		changes := 0
		from := tt.Stats()
		for i := 0; i < n; i++ {
			before := otherInst.Snapshot().UpdatedAt
			start := time.Now()
			request()
			if !otherInst.WaitIdle(3 * time.Second) {
				t.Fatal("unrelated refresh did not settle")
			}
			settle(tt)
			if otherInst.Snapshot().UpdatedAt.Equal(before) {
				t.Fatal("unrelated render did not publish new snapshot")
			}
			samples = append(samples, float64(time.Since(start).Microseconds())/1000)
			after := btnID()
			if after == 0 {
				t.Fatal("selected preview button disappeared")
			}
			if after != prev {
				changes++
			}
			prev = after
		}
		end := tt.Stats()
		if changes != 0 || end.Made != from.Made || end.Frames != from.Frames {
			t.Errorf("unrelated %s refresh rebuilt or rendered selected view: identities=%d nodes=%d frames=%d", label, changes, end.Made-from.Made, end.Frames-from.Frames)
		}
		sort.Float64s(samples)
		t.Logf("RUNTIME %s n=%d p50_ms=%.3f p95_ms=%.3f identity_transitions=%d nodes_made=%d measured=%d frames=%d", label, n, (samples[n/2-1]+samples[n/2])/2, samples[n-1], changes, end.Made-from.Made, end.Measured-from.Measured, end.Frames-from.Frames)
	}
	runPhase("snapshot", 10, func() { otherInst.Refresh() })
	runPhase("manual", 10, func() { a.refreshBar(other.ID) })

	start := time.Now()
	if err := tt.Click("Review increment"); err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("increment did not settle")
	}
	settle(tt)
	requireText(t, tt, "Review count 1")
	t.Logf("ACTION increment_to_confirm_ms=%.3f", float64(time.Since(start).Microseconds())/1000)

	start = time.Now()
	if err := tt.Click("Review open detail"); err != nil {
		t.Fatal(err)
	}
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) && a.router.Path() != "/full/"+sc.ID {
		settle(tt)
		time.Sleep(5 * time.Millisecond)
	}
	if a.router.Path() != "/full/"+sc.ID {
		t.Fatalf("detail navigation path %s", a.router.Path())
	}
	settle(tt)
	requireText(t, tt, "Review detail")
	requireText(t, tt, "Detail count 1")
	t.Logf("ACTION open_detail_to_confirm_ms=%.3f", float64(time.Since(start).Microseconds())/1000)
	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit/"+sc.ID {
		t.Fatalf("back path=%s", a.router.Path())
	}
	requireText(t, tt, "Review count 1")
	if ss.Y() != initialY {
		t.Fatalf("back lost prior menu scroll: %v vs %v", ss.Y(), initialY)
	}
	t.Logf("NAV back_to_menu pass, prior count retained, new scroll_y=%.1f", ss.Y())
}

// The active .bar header retains truthful phase feedback and the selected
// parameter input remains mounted through refreshes of another component.
func TestMobileBarRefreshFeedbackAndInputFocus(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform(""); setLang(langZH) })
	setLang(langZH)
	a := newTestApp(t)
	a.set.Offline = true
	other, err := a.importBarSource(`<bar id="focus-other" title="Other"><script><![CDATA[
      export default {render(){return {panel:h("Text",{},"Other")}}}
    ]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := a.importBarSource(`<bar id="focus-selected" title="Selected">
       <inputs><input name="note" type="string" label="Note" default="initial-note"/></inputs>
       <script><![CDATA[
         export default {render(env){return {panel:h("Text",{},"Preview note "+env.inputs.note)}}}
       ]]></script>
    </bar>`)
	if err != nil {
		t.Fatal(err)
	}
	a.router.Push("/bar/" + sc.ID)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	inst := a.barInsts[sc.ID]
	if inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatal("selected runtime missing")
	}
	settle(tt)
	// Own refresh state must update lightweight controls despite no broad app wake.
	appRev := a.ensureRev().Peek()
	a.beginRefresh(sc.ID, 1)
	settle(tt)
	requireText(t, tt, "刷新中…")
	if appRev != a.ensureRev().Peek() {
		t.Fatal("own mobile refresh phase invalidated app instead of component")
	}
	a.finishRefresh(sc.ID, true, "")
	settle(tt)
	requireText(t, tt, "已刷新")
	done := a.refreshStateOf(sc.ID)
	a.clearExpiredRefresh(sc.ID, done.gen-1)
	settle(tt)
	requireText(t, tt, "已刷新")
	a.clearExpiredRefresh(sc.ID, done.gen)
	settle(tt)
	if a.refreshStateOf(sc.ID).phase != refreshIdle {
		t.Fatal("expiry did not clear own status")
	}
	// Click the actual compact header refresh button and confirm the selected
	// runtime executes and its status is visible.
	if err := tt.Click("刷新"); err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("own manual refresh timed out")
	}
	settle(tt)
	requireText(t, tt, "已刷新")

	// Find selected component's real inspector text input; test a partially
	// edited value and actual MyGo focus identity through both refresh paths.
	click(t, tt, "组件参数")
	settle(tt)
	if err := tt.Focus(parameterControlLabel("Note")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	tt.Type("abc")
	tt.Frame()
	focusID := tt.Access().Focus
	if focusID == 0 {
		t.Fatal("text input did not retain focus")
	}
	if got := a.store.Settings().Components[sc.ID].Params["note"]; got != "abc" {
		t.Fatalf("partial input not immediately saved: %q", got)
	}
	a.bumpBarFor(other.ID)
	settle(tt)
	if tt.Access().Focus != focusID {
		t.Fatal("automatic unrelated update lost input focus")
	}
	a.refreshBar(other.ID)
	settle(tt)
	if tt.Access().Focus != focusID {
		t.Fatal("manual unrelated update lost input focus")
	}
	// Global app updates (such as legacy script status) still occur. They
	// must not discard the active component's field value or focus.
	a.bump()
	settle(tt)
	if tt.Access().Focus != focusID {
		t.Fatal("unrelated app tick lost input focus")
	}
	tt.Type("def")
	tt.Frame()
	absent(t, tt, "应用")
	if got := a.store.Settings().Components[sc.ID].Params["note"]; got != "abcdef" {
		t.Fatalf("saved text=%q, want abcdef", got)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("own input change did not reach runtime")
	}
	settle(tt)
	tt.Scroll(ui.Point{X: 195, Y: 470}, 0, -1200)
	settle(tt)
	if !tt.HasText("Preview note abcdef") {
		// Scroll just to the active preview, below the component rail.
		tt.Scroll(ui.Point{X: 195, Y: 470}, 0, 440)
		settle(tt)
	}
	requireText(t, tt, "Preview note abcdef")

	// Home continues to observe the original whole-app refresh notification,
	// which is needed for its aggregate pull-to-refresh indicator.
	a.router.Push("/")
	settle(tt)
	appRev = a.ensureRev().Peek()
	a.beginRefresh(sc.ID, 1)
	if a.ensureRev().Peek() <= appRev {
		t.Fatal("home refresh did not wake existing app consumer")
	}
	a.finishRefresh(sc.ID, true, "")
}

// Narrow desktops continue to offer their tray toggle; real Android mode
// should not present the desktop-only control in the same compact workspace.
func TestMobileLegacyMenuWorkspaceHidesTrayToggle(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform(""); setLang(langZH) })
	setLang(langZH)
	a := newTestApp(t)
	a.set.Offline = true
	other, err := a.importBarSource(`<bar id="legacy-other" title="Other"><script><![CDATA[
      export default {render(){return {panel:h("Text",{},"Other")}}}
    ]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	a.selectBarComponent("fx")
	a.router.Push("/bar/fx")
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if field, ok := tt.AccessNamed("显示位置：菜单栏"); !ok || !field.Disabled {
		t.Fatal("the editor must explain the unavailable system tray and disable its switch on mobile")
	}
	requireText(t, tt, "实时汇率")
	refreshID := func() uint64 {
		for _, n := range tt.Access().Nodes {
			if n.Label == "刷新" {
				return n.ID
			}
		}
		return 0
	}
	before := refreshID()
	if before == 0 {
		t.Fatal("legacy refresh control missing")
	}
	a.bumpBarFor(other.ID)
	settle(tt)
	if got := refreshID(); got != before {
		t.Fatalf("unrelated .bar snapshot remounted legacy refresh control: %d -> %d", before, got)
	}
	a.refreshBar(other.ID)
	settle(tt)
	if got := refreshID(); got != before {
		t.Fatalf("unrelated .bar manual refresh remounted legacy refresh control: %d -> %d", before, got)
	}
}

// A search edit invalidates the filtered list but not its focused field.
func TestMobileMenuSearchKeepsFocusAcrossRefreshAndTyping(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform(""); setLang(langZH) })
	setLang(langZH)
	a := newTestApp(t)
	a.set.Offline = true
	other, err := a.importBarSource(`<bar id="search-other" title="Other"><script><![CDATA[
      export default {render(){return {panel:h("Text",{},"Other")}}}
    ]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	a.router.Push(componentMatrixURL)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if err := tt.Focus("搜索组件…"); err != nil {
		t.Fatal(err)
	}
	focus := tt.Access().Focus
	if focus == 0 {
		t.Fatal("search not focused")
	}
	tt.Type("O")
	tt.Frame()
	settle(tt)
	if got := tt.Access().Focus; got != focus {
		t.Fatalf("typing remounted search %v -> %v", focus, got)
	}
	a.refreshBar(other.ID)
	settle(tt)
	if got := tt.Access().Focus; got != focus {
		t.Fatalf("refresh lost search focus %v -> %v", focus, got)
	}
	a.bump()
	settle(tt)
	if got := tt.Access().Focus; got != focus {
		t.Fatalf("global update lost search focus %v -> %v", focus, got)
	}
	tt.Type("ther")
	tt.Frame()
	settle(tt)
	if a.editorSearch != "Other" {
		t.Fatalf("search text=%q", a.editorSearch)
	}
}
