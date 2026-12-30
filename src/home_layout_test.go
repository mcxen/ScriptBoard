package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// Recording a value refreshes only the cards that read it: the weight card
// runs again, and the others keep their runs.
func TestRecordRefreshesOnlyItsCards(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	a.runs["weight"] = &runState{}
	a.runs["fx"] = &runState{}
	if err := a.recordMetric("weight", 65.2); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.runs["weight"]; ok {
		t.Errorf("the weight card kept its run after a weight was recorded")
	}
	if _, ok := a.runs["fx"]; !ok {
		t.Errorf("an unrelated card lost its run")
	}
}

// The card's own right-click menu is the system's native menu, which the Tester
// cannot open, so the choice is made directly here.
func TestRightClickChangesOnlyThatCard(t *testing.T) {
	a := newTestApp(t, "fx")
	seedOptionalBuiltin(t, a, "weight")
	a.set.SetHomeOrder([]string{"weight", "fx"})
	tt := ui.NewTester(a.view, 1100, 760)
	settle(tt)
	// The headline: a card has no title row.
	if err := tt.RightClick("65.3 kg"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	settle(tt)
	click(t, tt, "宽")
	if got := a.boxOf("weight").Span; got != gridSpans[3] {
		t.Fatalf("weight card span %d after choosing wide, want %d", got, gridSpans[3])
	}
	if got := a.boxOf("fx").Span; got == gridSpans[3] {
		t.Errorf("another card changed size with it")
	}
}

// Dragging the corner of a card changes its width and height, and the snapped
// result is kept when the drag ends.
func TestResizeCorner(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	a.cols = gridCols
	a.unit = 60
	a.rz = &resize{id: "weight", span: 4, height: 208, dx: 200, dy: 40}
	a.applyResize()
	b := a.set.Components["weight"].Home.Box
	if b == nil {
		t.Fatal("resizing did not set a box")
	}
	if b.Span <= 4 {
		t.Errorf("span %d after dragging the corner right, want more than 4", b.Span)
	}
	if math.Mod(float64(b.Height), heightStep) != 0 || b.Height <= 208 {
		t.Errorf("height %v, want a step above 208", b.Height)
	}
}

// Moving a card puts it before the card it is dropped on, and the order is
// kept.
func TestMoveCard(t *testing.T) {
	a := newTestApp(t)
	a.homeIDs = []string{"weight", "fx", "weather"}
	a.moveCard("weather", "weight")
	want := []string{"weather", "weight", "fx"}
	for i, id := range want {
		if a.set.HomeOrder()[i] != id {
			t.Fatalf("order %v, want %v", a.set.HomeOrder(), want)
		}
	}
	if got := a.orderedHome([]store.Script{{ID: "fx"}, {ID: "weight"}, {ID: "weather"}}); got[0].ID != "weather" || got[2].ID != "fx" {
		t.Errorf("home order %v does not follow the arrangement", got)
	}
}

// Dragging a card's corner in edit mode resizes it, with the pointer as the
// user does it: press, move, let go.
func TestEditModeDragResizesACard(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	a.editing = true
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	settle(tt)
	before := a.boxOf("weight").Span
	h, ok := tt.AccessNamed("resize:weight")
	if !ok {
		t.Fatal("no corner handle on the weight card in edit mode")
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	settle(tt)
	for i := 1; i <= 10; i++ {
		tt.MoveTo(ui.Point{X: x + float32(i)*25, Y: y + float32(i)*3})
		settle(tt)
	}
	tt.Release(ui.Point{X: x + 250, Y: y + 30})
	settle(tt)
	settle(tt)
	if got := a.boxOf("weight").Span; got <= before {
		t.Errorf("span %d after dragging the corner right, was %d", got, before)
	}
	if a.rz != nil {
		t.Error("the resize did not end with the release")
	}
	if got := a.store.Settings().Components["weight"].Home.Box.Span; got != a.boxOf("weight").Span {
		t.Errorf("the resize was not saved: store %d, page %d", got, a.boxOf("weight").Span)
	}
}

// A trailing card on the bottom row keeps its own width and can be resized
// horizontally via its corner handle instead of being forced to full row width.
func TestEditModeDragResizesBottomRowCard(t *testing.T) {
	a := newTestApp(t, "fx")
	seedOptionalBuiltin(t, a, "weight")
	seedOptionalBuiltin(t, a, "weather")
	keep := map[string]bool{"weight": true, "fx": true, "weather": true}
	for _, sc := range a.store.Scripts() {
		a.setComponentHome(sc, keep[sc.ID])
	}
	a.set.SetHomeOrder([]string{"weight", "fx", "weather"})
	a.setSize("weight", 1)  // 4 cols (row 0)
	a.setSize("fx", 2)      // 8 cols (row 0)
	a.setSize("weather", 1) // 4 cols (row 1, bottom row)
	a.editing = true

	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	settle(tt)

	cardBefore, ok := tt.AccessNamed("card:weather")
	if !ok {
		t.Fatal("missing bottom-row card:weather")
	}
	if cardBefore.Bounds.W > a.contentW()*0.5 {
		t.Fatalf("bottom-row 4-col card stretched too wide: %v of %v", cardBefore.Bounds.W, a.contentW())
	}

	h, ok := tt.AccessNamed("resize:weather")
	if !ok {
		t.Fatal("no corner handle on bottom-row card:weather")
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	settle(tt)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x + float32(i)*35, Y: y})
		settle(tt)
	}
	tt.Release(ui.Point{X: x + 280, Y: y})
	settle(tt)
	settle(tt)

	if got := a.boxOf("weather").Span; got <= 4 {
		t.Fatalf("bottom-row card span %d after dragging right, want > 4", got)
	}
	cardAfter, ok := tt.AccessNamed("card:weather")
	if !ok {
		t.Fatal("missing card:weather after resize")
	}
	if cardAfter.Bounds.W <= cardBefore.Bounds.W+100 {
		t.Fatalf("bottom-row card rendered width did not grow: before=%v after=%v", cardBefore.Bounds.W, cardAfter.Bounds.W)
	}
}

// Dragging a card onto another moves it to that card's place.
func TestEditModeDragMovesACard(t *testing.T) {
	a := newTestApp(t, "fx")
	seedOptionalBuiltin(t, a, "weight")
	seedOptionalBuiltin(t, a, "weather")
	a.set.SetHomeOrder([]string{"weight", "fx", "weather"})
	a.editing = true
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	settle(tt)
	from, ok1 := tt.AccessNamed("card:weather")
	to, ok2 := tt.AccessNamed("card:weight")
	if !ok1 || !ok2 {
		t.Fatal("no card in edit mode")
	}
	x, y := from.Bounds.X+from.Bounds.W/2, from.Bounds.Y+from.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	settle(tt)
	tx, ty := to.Bounds.X+to.Bounds.W/2, to.Bounds.Y+to.Bounds.H/2
	for i := 1; i <= 12; i++ {
		tt.MoveTo(ui.Point{X: x + (tx-x)*float32(i)/12, Y: y + (ty-y)*float32(i)/12})
		settle(tt)
	}
	tt.Release(ui.Point{X: tx, Y: ty})
	settle(tt)
	settle(tt)
	if len(a.set.HomeOrder()) == 0 || a.set.HomeOrder()[0] != "weather" {
		t.Errorf("order %v after dropping weather on weight, want weather first", a.set.HomeOrder())
	}
}

// Dragging the bottom-right corner handle resizes cards whose handle sits
// inside the card bounds (e.g. fx, cal), and keeps working seamlessly across
// height classes (medium -> large and medium -> mini) without hoverBar
// intercepting the drag or losing handle identity.
func TestEditModeDragResizesInsideCardAndAcrossSizeClasses(t *testing.T) {
	a := newTestApp(t, "fx")
	a.set.SetHomeOrder([]string{"cal", "fx"})
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	click(t, tt, "编辑布局")
	settle(tt)
	savePNG(t, tt, "27-home-edit-mode")

	// Drag fx corner right and down: span grows AND height crosses into large (>= 300).
	before := a.boxOf("fx")
	h, ok := tt.AccessNamed("resize:fx")
	if !ok {
		t.Fatal("no corner handle on fx card in edit mode")
	}
	card, ok := tt.AccessNamed("card:fx")
	if !ok {
		t.Fatal("no fx card in edit mode")
	}
	// Handle must sit inside its card's bounds (bottom-right corner), not pushed outside.
	if h.Bounds.Y+h.Bounds.H > card.Bounds.Y+card.Bounds.H+1 {
		t.Errorf("resize:fx bottom %v overflows card bottom %v", h.Bounds.Y+h.Bounds.H, card.Bounds.Y+card.Bounds.H)
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	settle(tt)
	for i := 1; i <= 12; i++ {
		tt.MoveTo(ui.Point{X: x + float32(i)*22, Y: y + float32(i)*12})
		settle(tt)
	}
	tt.Release(ui.Point{X: x + 264, Y: y + 144})
	settle(tt)
	settle(tt)
	after := a.boxOf("fx")
	if after.Span <= before.Span {
		t.Errorf("fx span %d after dragging right, want > %d", after.Span, before.Span)
	}
	if after.Height < 300 {
		t.Errorf("fx height %v after dragging down +144, want >= 300 (large)", after.Height)
	}

	// Now drag fx corner UP across medium -> small -> mini (< 120) in one continuous drag.
	h2, ok := tt.AccessNamed("resize:fx")
	if !ok {
		t.Fatal("no corner handle on fx after first resize")
	}
	x2, y2 := h2.Bounds.X+h2.Bounds.W/2, h2.Bounds.Y+h2.Bounds.H/2
	tt.Press(ui.Point{X: x2, Y: y2}, 0)
	settle(tt)
	for i := 1; i <= 16; i++ {
		tt.MoveTo(ui.Point{X: x2, Y: y2 - float32(i)*16})
		settle(tt)
	}
	tt.Release(ui.Point{X: x2, Y: y2 - 256})
	settle(tt)
	settle(tt)
	if got := a.boxOf("fx").Height; got >= 120 {
		t.Errorf("fx height %v after dragging up across size classes, want < 120 (mini)", got)
	}
	if a.rz != nil {
		t.Error("resize state still active after release")
	}
}

// Cards with quick-entry inputs (e.g. weight) must share the exact same row
// height and snap grid as cards without inputs (e.g. fx), and resize drags
// snap to nearby sibling card heights.
func TestCardsWithInputsAlignAndSnapToSiblings(t *testing.T) {
	a := newTestApp(t, "fx")
	seedOptionalBuiltin(t, a, "weight")
	keep := map[string]bool{"weight": true, "fx": true}
	for _, sc := range a.store.Scripts() {
		a.setComponentHome(sc, keep[sc.ID])
	}
	a.set.SetHomeOrder([]string{"weight", "fx"})
	a.editing = true
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	settle(tt)

	weightCard, ok1 := tt.AccessNamed("card:weight")
	fxCard, ok2 := tt.AccessNamed("card:fx")
	if !ok1 || !ok2 {
		t.Fatalf("missing cards: weight=%v fx=%v", ok1, ok2)
	}
	if math.Abs(float64(weightCard.Bounds.H-fxCard.Bounds.H)) > 0.5 {
		t.Fatalf("weight card height %.1f != fx card height %.1f", weightCard.Bounds.H, fxCard.Bounds.H)
	}
	if entry, ok := tt.AccessNamed("体重（kg）"); ok {
		if entry.Bounds.Y+entry.Bounds.H > weightCard.Bounds.Y+weightCard.Bounds.H+0.5 {
			t.Fatalf("weight quick entry overflows card: entryBottom=%.1f > cardBottom=%.1f",
				entry.Bounds.Y+entry.Bounds.H, weightCard.Bounds.Y+weightCard.Bounds.H)
		}
	}

	// If a sibling has a non-16-multiple height (e.g. 250), dragging near it snaps to 250.
	a.recordCardRenderedH("fx", 250)
	a.cols = gridCols
	a.unit = 60
	a.rz = &resize{id: "weight", span: 4, height: 208, dx: 0, dy: 38} // 208 + 38 = 246 -> within 10 of 250
	a.applyResize()
	if got := a.boxOf("weight").Height; got != 250 {
		t.Fatalf("expected weight height to snap to sibling height 250, got %v", got)
	}
}

func TestHomeNetProbeDiskCacheAndOfflineSampleFallback(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)
	seedOptionalBuiltin(t, a, "ip-dashboard")

	tt := ui.NewTester(a.view, 1280, 960)
	settle(tt)
	settle(tt)

	// Cold offline Home must show rich sample Bento data rather than empty "-- / 离线模式".
	requireText(t, tt, "39.180.138.19")
	absent(t, tt, "未能获取网络探测结果")

	// Writing a live netprobe report to disk cache survives app restart even when offline.
	cfg := engine.NetProbeConfig{Rounds: 12}
	key := netProbeKey(cfg)
	custom := sampleNetProbeData(a.now())
	custom["hero"].(map[string]any)["ip"] = "203.0.113.88"
	a.writeDiskNetProbe(key, custom, a.now())

	a2, err := newApp(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a2.closeBarInstances)
	tt2 := ui.NewTester(a2.view, 1280, 960)
	settle(tt2)
	settle(tt2)
	requireText(t, tt2, "203.0.113.88")
}
