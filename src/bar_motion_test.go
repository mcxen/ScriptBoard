package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestBarMotionDirectionInterruptionAndReducedMotion(t *testing.T) {
	root := barPage{ready: true, key: "home", depth: 1}
	next := barPage{ready: true, key: "item", depth: 2}
	page := ui.NewSignal(root)
	var motion barMotion
	tester := ui.NewTester(func() {
		motion = newBarMotion()
		ui.Watch(page.Get, motion.change)
		ui.Box().Style(style.Width(80), style.Height(50), style.Background(style.Hex("#23537A")), motion.style())
	}, 200, 80)
	still := tester.Image()
	page.Set(next)
	tester.Frame()
	if motion.x.Peek() <= 0 || motion.opacity.Peek() >= 1 || bytes.Equal(still.Pix, tester.Image().Pix) {
		t.Fatal("forward navigation did not move and fade the content")
	}
	tester.Advance(45 * time.Millisecond)
	page.Set(root)
	tester.Frame()
	if motion.x.Peek() >= 0 {
		t.Fatal("back should immediately reverse the direction")
	}
	tester.Advance(250 * time.Millisecond)
	if !bytes.Equal(still.Pix, tester.Image().Pix) || tester.FrameRequested() {
		t.Fatal("motion did not settle at the original position")
	}
	tester.SetReduceMotion(true)
	page.Set(next)
	tester.Frame()
	if motion.x.Peek() != 0 || motion.opacity.Peek() != 1 || !bytes.Equal(still.Pix, tester.Image().Pix) {
		t.Fatal("reduced motion must paint the destination immediately")
	}
}

func TestBarMotionUsesNavigationState(t *testing.T) {
	snap := bar.Snapshot{
		Panel:  &bar.Node{Type: "Column", Props: map[string]any{"pageKey": "page:home", "pageDepth": float64(1)}},
		Detail: &bar.Node{Type: "Split", Props: map[string]any{"detailKey": "first"}},
		DetailChrome: &bar.DetailChromeSpec{TopCapsule: &bar.ChromeCapsuleSpec{
			Value: "one", Items: []bar.ChromeCapsuleItem{{ID: "one"}, {ID: "two"}},
		}},
	}
	panel, detail := barPageOf(snap, false), barPageOf(snap, true)
	snap.UpdatedAt = time.Now()
	snap.RefreshSeq++
	snap.DetailChrome.TopCapsule.Items[0].Badge = "5"
	if barPageOf(snap, false) != panel || barPageOf(snap, true) != detail {
		t.Fatal("data refresh should not replay navigation")
	}
	snap.DetailChrome.TopCapsule.Value = "two"
	if barPageOf(snap, true).top <= detail.top || barPageOf(snap, false) != panel {
		t.Fatal("detail tab switch must only move the detail")
	}
	snap.Detail.Props["activeDetail"] = true
	snap.Detail.Props["detailKey"] = "second"
	if state := barPageOf(snap, true); state.depth <= detail.depth || state.selected != "second" {
		t.Fatalf("detail selection: %+v", state)
	}
}

func TestBarPanelMotionFollowsNavStack(t *testing.T) {
	host := newTestApp(t)
	t.Cleanup(host.closeBarInstances)
	script, err := host.importBarSource(navScrollInnerBarXML)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := host.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	panel := ui.NewTester(func() {
		host.barFlyoutView(script.ID, barViewport{width: 320, height: 340, stable: true}, nil)
	}, 320, 340)
	settle(panel)
	for _, action := range bar.CollectActions(inst.Snapshot()) {
		if action.Key != "row-1" {
			continue
		}
		snap, ok := inst.InvokeActionSync(action.ID, 2*time.Second)
		if !ok || barPageOf(snap, false).depth != 2 {
			t.Fatal("navStack did not expose the pushed page depth")
		}
		host.drainHeadlessPosts()
		panel.Frame()
		panel.Advance(50 * time.Millisecond)
		during := panel.Image()
		panel.Advance(250 * time.Millisecond)
		requireText(t, panel, "Inner detail")
		if bytes.Equal(during.Pix, panel.Image().Pix) {
			t.Fatal("flyout did not animate between navStack pages")
		}
		return
	}
	t.Fatal("missing first navigation row")
}

func TestBarPanelDetailLinkMotion(t *testing.T) {
	host := newTestApp(t)
	t.Cleanup(host.closeBarInstances)
	script, err := host.importBarSource(`<bar id="motion-link" title="Motion" surfaces="panel,detail" detail-layout="split">
	<script><![CDATA[
		let item = "Alpha", linked = false;
		export default {
			onDetail(params) { item = params.item; },
			render() { return {
				panel: h("Button", {onClick: () => {
					linked = $metrix.openDetail({item: "Bravo", keepPanel: true});
				}}, linked ? "Linked" : "Select"),
				detail: h("Split", {detailKey: item, sidebarWidth: 240, collapseWidth: 600},
					h("Text", {}, "Fixed sidebar"), h("Text", {}, item))
			} }
		}
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := host.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	host.markDetailWinOpen(script.ID, true)
	defer host.markDetailWinOpen(script.ID, false)
	panel := ui.NewTester(func() {
		host.barFlyoutView(script.ID, barViewport{width: 300, height: 180}, nil)
	}, 300, 180)
	detail := ui.NewTester(func() { host.detailWindowView(script.ID) }, 960, 600)
	settle(panel)
	settle(detail)
	requireText(t, detail, "Alpha")
	before := detail.Image()
	path := host.router.Path()
	if _, ok := inst.InvokeActionSync(inst.Snapshot().Panel.OnClickID, 2*time.Second); !ok {
		t.Fatal("panel selection failed")
	}
	host.drainHeadlessPosts()
	detail.Frame()
	detail.Advance(34 * time.Millisecond)
	during := detail.Image()
	detail.Advance(250 * time.Millisecond)
	after := detail.Image()
	requireText(t, detail, "Bravo")
	settle(panel)
	requireText(t, panel, "Linked")
	if host.router.Path() != path || inst.Snapshot().DetailSeq != 1 || bytes.Equal(during.Pix, after.Pix) {
		t.Fatal("linked selection should animate in place")
	}
	for row := 0; row < before.Bounds().Dy(); row++ {
		start := row * before.Stride
		if !bytes.Equal(before.Pix[start:start+200*4], during.Pix[start:start+200*4]) {
			t.Fatalf("sidebar moved on row %d", row)
		}
	}
	host.bumpBarFor(script.ID)
	detail.Frame()
	if !bytes.Equal(after.Pix, detail.Image().Pix) {
		t.Fatal("refresh replayed the selection animation")
	}
}
