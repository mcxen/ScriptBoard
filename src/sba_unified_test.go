package main

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
)

func TestSBAUnifiedAuthorRoundTrip(t *testing.T) {
	a := newTestApp(t)
	a.newSBADraft()
	id := a.draft.ID
	a.draft.Name = "Counter"
	a.saveDraft()
	sc, ok := a.store.Script(id)
	if !ok || !sc.Home || a.barPlacement(id).MenuBar {
		t.Fatalf("draft placement: %+v %s", sc, a.status)
	}
	raw, err := a.moduleArchive(sc)
	if err != nil {
		t.Fatal(err)
	}
	b, err := community.OpenComponentPackage(raw)
	if err != nil {
		t.Fatal(err)
	}
	c := b.Detail.SBA
	if c == nil || c.Manifest.Name != "Counter" || c.Manifest.ID != id || c.ProviderSource != sbaStarter || !c.Definition.Unified() {
		t.Fatalf("lost authored module %+v", c)
	}
	var files []string
	a.shareFn = func(o mygo.ShareOptions) error { files = o.Files; return nil }
	a.shareScript(sc)
	if len(files) != 1 {
		t.Fatalf("share: %v", files)
	}
	defer os.Remove(files[0])
	payload, err := os.ReadFile(files[0])
	if err != nil || string(payload) != string(raw) {
		t.Fatal("shared file does not match package")
	}
	host := newTestApp(t)
	if err := host.importWidgetZipBytes(raw); err != nil {
		t.Fatal(err)
	}
	installed, ok := host.installedCommunityScript(id)
	if !ok || !sba.IsModule(installed.Source) || !installed.Home || host.barPlacement(installed.ID).MenuBar {
		t.Fatalf("installed %+v", installed)
	}
	inst, _, err := host.ensureBarInstance(installed)
	if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatalf("start: %v", err)
	}
	snap := inst.Snapshot()
	if snap.Card == nil || snap.Card.Props["big"] != "0" || snap.Panel == snap.Card || snap.Detail != snap.Card {
		t.Fatalf("expected shared card/detail and an independent panel: %+v", snap)
	}
	host.router.Push(componentEditorURL(installed.ID, "panel"))
	stage := ui.NewTester(host.view, 1200, 900)
	click(t, stage, "+1")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("action timed out")
	}
	stageClick(t, stage, "detail")
	requireText(t, stage, "1")
	stageClick(t, stage, "home")
	requireText(t, stage, "1")
	if host.barInsts[installed.ID] != inst || inst.Snapshot().Card.Props["big"] != "1" {
		t.Fatal("window change forked state")
	}
}

func TestSBAUnifiedAdaptiveExample(t *testing.T) {
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/focus"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	if err := a.importWidgetZipBytes(raw); err != nil {
		t.Fatal(err)
	}
	sc, ok := a.installedCommunityScript("focus-example")
	if !ok {
		t.Fatal("missing module")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatalf("start: %v", err)
	}
	start := inst.Snapshot().UpdatedAt
	for _, test := range []struct {
		w, h float32
		wide bool
	}{{200, 180, false}, {420, 130, false}, {260, 136, true}, {420, 210, true}} {
		tt := ui.NewTester(func() {
			_, th, snap, _ := a.barSnapshotForTheme(sc, barThemeAuto)
			a.embeddedBarContent(sc.ID, snap, th, "home", test.w, test.h)
		}, 900, 500)
		settle(tt)
		requireText(t, tt, "0 / 8")
		if tt.HasText("距离目标还有 8 次") != test.wide {
			t.Fatalf("wrong branch at %.0fx%.0f", test.w, test.h)
		}
	}
	if inst.Snapshot().UpdatedAt != start {
		t.Fatal("resizing re-ran module")
	}
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	stage := ui.NewTester(a.view, 1200, 900)
	click(t, stage, "记录一次")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("action timed out")
	}
	stageClick(t, stage, "detail")
	requireText(t, stage, "1 次")
	savePNG(t, stage, "sba-focus-detail")
	click(t, stage, "撤销一次")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("undo timed out")
	}
	stageClick(t, stage, "home")
	requireText(t, stage, "0 / 8")
}

func TestSBAHomeCardInvalidation(t *testing.T) {
	a := newTestApp(t)
	a.newSBADraft()
	a.saveDraft()
	id := a.draft.ID
	a.width, a.height = 1200, 900
	before := a.homeCardPaint(nil, id)
	if before.geom.sc.ID != id {
		t.Fatalf("card missing: %s", a.status)
	}
	a.bump()
	a.bumpBarFor("other")
	if a.homeCardPaint(nil, id) != before {
		t.Fatal("unrelated change rebuilt card")
	}
	a.bumpBarFor(id)
	after := a.homeCardPaint(nil, id)
	if after == before {
		t.Fatal("missed snapshot change")
	}
	a.editing = true
	a.bump()
	if a.homeCardPaint(nil, id) == after {
		t.Fatal("missed edit mode")
	}
}

// Mount real slots and trigger unrelated app changes after the runtimes settle.
func BenchmarkSBAHomeUnrelatedRefresh(b *testing.B) {
	a, err := newApp(b.TempDir(), true)
	if err != nil {
		b.Fatal(err)
	}
	registerHeadlessApp(a)
	defer unregisterHeadlessApp(a)
	defer a.closeHeadless()
	defer a.closeBarInstances()
	var ids []string
	for range 6 {
		a.newSBADraft()
		a.saveDraft()
		sc, ok := a.store.Script(a.draft.ID)
		if !ok {
			b.Fatal(a.status)
		}
		inst, _, err := a.ensureBarInstance(sc)
		if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
			b.Fatalf("start: %v", err)
		}
		ids = append(ids, sc.ID)
	}
	tt := ui.NewTester(func() {
		for _, id := range ids {
			a.homeCardSlot(ui.Current(), id)
		}
	}, 1200, 1200)
	settle(tt)
	// The warm pool may hibernate idle instances. Measure the mounted
	// output, including cards backed by their cached snapshot.
	painted := 0
	for _, label := range tt.Texts() {
		if label == "0" {
			painted++
		}
	}
	if painted != len(ids) {
		b.Fatalf("painted %d/%d cards", painted, len(ids))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.bump()
		tt.Frame()
	}
}

func TestSBAUnifiedUpgradeAndRestore(t *testing.T) {
	a := newTestApp(t)
	legacy := community.WidgetBundle{Detail: community.WidgetDetail{Manifest: community.Widget{Kind: "js", ID: "focus-example", Name: "专注计数", Version: "0.1.0"}, Source: `export function meta(){return {name:"Focus"}} export function render(){return {title:"Focus",big:"0"}}`}}
	install := func(b community.WidgetBundle) {
		t.Helper()
		raw, err := community.PackSBA(b)
		if err != nil {
			t.Fatal(err)
		}
		if err = a.importWidgetZipBytes(raw); err != nil {
			t.Fatal(err)
		}
	}
	install(legacy)
	old, ok := a.installedCommunityScript("focus-example")
	if !ok || old.IsBar() || !old.Home {
		t.Fatal("missing legacy script")
	}
	a.setComponentHome(old, false)
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/focus"))
	if err != nil {
		t.Fatal(err)
	}
	install(b)
	next, ok := a.store.Script(old.ID)
	if !ok || !sba.IsModule(next.Source) || !next.IsBar() || next.SBAPrevious != old.SBAPackage || next.Home {
		t.Fatalf("lost identity, history or placement: %+v", next)
	}
	if !communityHasWindow(b.Detail.Manifest, "home") || !communityHasWindow(b.Detail.Manifest, "panel") {
		t.Fatal("market lost multi-window listing")
	}
	if err = a.rollbackInstalledSBA(next); err != nil {
		t.Fatal(err)
	}
	prev, ok := a.store.Script(old.ID)
	if !ok || prev.Source != old.Source || prev.IsBar() || prev.Home || prev.SBAPackage != old.SBAPackage || prev.SBAWindows != "" {
		t.Fatal("failed to restore JS package")
	}
}

func TestSBAUnifiedMountedHomeCard(t *testing.T) {
	a := newTestApp(t)
	a.newSBADraft()
	a.saveDraft()
	sc, _ := a.store.Script(a.draft.ID)
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatalf("start: %v", err)
	}
	tt := ui.NewTester(a.view, 1200, 900)
	settle(tt)
	requireText(t, tt, "计数器")
	snap := inst.Snapshot()
	for _, action := range bar.CollectActions(snap) {
		if action.Surface == "panel" && action.Text == "+1" {
			if _, ok := inst.InvokeActionSync(action.ID, 3*time.Second); !ok {
				t.Fatal("increment failed")
			}
			settle(tt)
			if !tt.HasExactText("1") {
				t.Fatalf("home did not update: %v", tt.Texts())
			}
			tt.Resize(560, 780)
			settle(tt)
			if !tt.HasExactText("1") {
				t.Fatal("lost counter on resize")
			}
			return
		}
	}
	t.Fatal("counter panel action missing")
}
