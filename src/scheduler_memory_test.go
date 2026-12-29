package main

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/kubai"
	"scriptboard/src/internal/store"
)

func makeCounterBarXML(id, title string) string {
	return fmt.Sprintf(`<bar id=%q title=%q refresh="10m"><script><![CDATA[
export default {
  render() {
    const n = Number($metrix.storage.get("count") || "0");
    return {
      tray: { title: "%s:" + n },
      card: h("Column", { gap: 4 },
        h("Text", { key: "val" }, "count=" + n),
        h("Button", { key: "inc", onClick: () => {
          $metrix.storage.set("count", String(n + 1));
          $metrix.invalidate();
        } }, "Inc")
      ),
      panel: h("Column", { gap: 4 },
        h("Text", { key: "pval" }, "count=" + n)
      )
    };
  }
};
]]></script></bar>`, id, title, title)
}

func TestUnifiedComponentSchedulerLifecycle(t *testing.T) {
	a := newTestApp(t)
	defer a.closeBarInstances()

	before := runtime.NumGoroutine()
	a.sched = newComponentScheduler(a)
	a.sched.Start()
	a.sched.Wake()
	time.Sleep(20 * time.Millisecond)

	// Starting the unified scheduler adds at most 1 scheduler goroutine (instead of 5 separate loops).
	during := runtime.NumGoroutine()
	if during > before+2 {
		t.Fatalf("expected unified scheduler to add 1 goroutine, before=%d during=%d", before, during)
	}

	a.sched.Stop()
	// Calling Stop twice must be safe and idempotent.
	a.sched.Stop()
}

func TestBarWarmPoolHibernationAndWakeOnAction(t *testing.T) {
	caps.SetOS(caps.MacOS)
	t.Cleanup(func() { caps.SetOS("") })

	a := newTestApp(t)
	defer a.closeBarInstances()

	const totalBars = barWarmPoolDesktop + 3
	var scripts []store.Script
	for i := 0; i < totalBars; i++ {
		id := fmt.Sprintf("pool-bar-%d", i)
		sc, err := a.importBarComponent(makeCounterBarXML(id, fmt.Sprintf("P%d", i)), store.OriginUser, "", true)
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
		scripts = append(scripts, sc)
	}
	// Navigate to Home so none of the imported bars are pinned by /bar/{id}.
	a.router.Push("/")
	a.barSelectedID = ""

	for i, sc := range scripts {
		inst, _, err := a.ensureBarInstance(sc)
		if err != nil {
			t.Fatalf("ensure %s: %v", sc.ID, err)
		}
		inst.WaitIdle(2 * time.Second)
		// Give each bar a distinct touch timestamp so LRU order is deterministic.
		a.barLastTouched[sc.ID] = time.Unix(1000+int64(i), 0)
	}

	hibernated := a.enforceBarWarmPool(time.Now())
	if hibernated < totalBars-barWarmPoolDesktop {
		t.Fatalf("expected at least %d hibernated bars, got %d (live=%d)", totalBars-barWarmPoolDesktop, hibernated, len(a.barInsts))
	}
	if len(a.barInsts) > barWarmPoolDesktop {
		t.Fatalf("warm pool exceeded cap: live=%d cap=%d", len(a.barInsts), barWarmPoolDesktop)
	}

	// The oldest bar (pool-bar-0) was hibernated, yet barSnapshotForTheme inside
	// a view frame serves its cached snapshot directly without waking a JS VM.
	oldest := scripts[0]
	if a.barInsts[oldest.ID] != nil {
		t.Fatalf("expected oldest bar %s to be hibernated", oldest.ID)
	}
	var snap bar.Snapshot
	var snapErr error
	ui.NewTester(func() {
		_, _, snap, snapErr = a.barSnapshotForTheme(oldest, barThemeAuto)
	}, 400, 300).Frame()
	if snapErr != nil || snap.Card == nil {
		t.Fatalf("hibernated barSnapshotForTheme failed: err=%v card=%v", snapErr, snap.Card)
	}
	if a.barInsts[oldest.ID] != nil {
		t.Fatalf("reading cached snapshot of hibernated bar unexpectedly woke its JS VM")
	}

	// Clicking an action on the hibernated snapshot must wake the VM transparently
	// and execute the remapped button handler.
	var incAction string
	for _, act := range bar.CollectActions(snap) {
		if act.Key == "inc" {
			incAction = act.ID
			break
		}
	}
	if incAction == "" {
		t.Fatal("missing inc action on hibernated snapshot")
	}
	handler := a.barActionHandler(oldest.ID, snap)
	handler(incAction, nil)
	woken := a.barInsts[oldest.ID]
	if woken == nil {
		t.Fatal("clicking action on hibernated bar did not wake its runtime")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(woken.Snapshot().Tray.Title, ":1") {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !strings.Contains(woken.Snapshot().Tray.Title, ":1") {
		t.Fatalf("remapped action did not persist state after wake: got tray=%q", woken.Snapshot().Tray.Title)
	}

	// Minimizing to tray hibernates idle menu-bar VMs whose flyouts are closed.
	a.setPaused(true)
	a.hibernateIdleBackgroundBars()
	if len(a.barInsts) != 0 {
		t.Fatalf("expected all idle tray bars to hibernate when minimized, got %d live", len(a.barInsts))
	}
}

func TestCommunityRouteLeaveUnmountsAndReleasesPreviews(t *testing.T) {
	a := newTestApp(t)
	defer a.closeBarInstances()

	if !a.hydrateCommunitySnapshot(true) {
		t.Skip("embedded snapshot unavailable")
	}
	tt := ui.NewTester(a.view, 1180, 760)
	a.router.Push("/community")
	settle(tt)
	settle(tt)
	if len(a.comm.previews) == 0 {
		t.Fatal("expected community page to decode preview thumbnails")
	}
	if a.comm.previewBytes > commPreviewMaxByteBudget() {
		t.Fatalf("community preview cache exceeded byte budget: %d > %d", a.comm.previewBytes, commPreviewMaxByteBudget())
	}

	// Navigating back to Home must release decoded preview bitmaps.
	a.router.Push("/")
	settle(tt)
	settle(tt)
	if len(a.comm.previews) != 0 || a.comm.previewBytes != 0 {
		t.Fatalf("leaving /community did not release previews: count=%d bytes=%d", len(a.comm.previews), a.comm.previewBytes)
	}
}

func TestStoreRevisionAndZeroAllocCounts(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r0 := st.Revision()
	if err := st.SaveScript(store.Script{ID: "s1", Name: "S1", Source: "export function meta(){return {name:'S1'}} export function render(){return {title:'S1'}}"}); err != nil {
		t.Fatal(err)
	}
	if st.Revision() <= r0 || st.ScriptCount() != 1 || st.FeedCount() != 0 || st.CommandCount() != 0 {
		t.Fatalf("unexpected store metadata after SaveScript: rev=%d scripts=%d feeds=%d cmds=%d",
			st.Revision(), st.ScriptCount(), st.FeedCount(), st.CommandCount())
	}
	allocs := testing.AllocsPerRun(100, func() {
		_ = st.Revision()
		_ = st.ScriptCount()
		_ = st.FeedCount()
		_ = st.CommandCount()
	})
	if allocs > 0 {
		t.Fatalf("expected 0 allocs for Revision/Count helpers, got %v", allocs)
	}
}

func TestCompactKubaiAndLazySnapshot(t *testing.T) {
	if !kubai.Has("kubai:line:sync") || kubai.Has("kubai:line:definitely-missing-xyz") {
		t.Fatal("compact kubai.Has mismatch")
	}
	allocs := testing.AllocsPerRun(100, func() {
		_ = kubai.Has("kubai:line:sync")
	})
	if allocs > 0 {
		t.Fatalf("expected 0 allocs for kubai.Has, got %v", allocs)
	}
	idx, ok := community.EmbeddedIndex()
	if !ok || len(idx.Widgets) == 0 {
		t.Fatal("community.EmbeddedIndex returned empty catalog")
	}
	if _, ok := community.EmbeddedWidget(idx.Widgets[0].ID); !ok {
		t.Fatalf("community.EmbeddedWidget(%q) not found", idx.Widgets[0].ID)
	}
}
