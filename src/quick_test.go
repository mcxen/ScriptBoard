package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// The record button of a quick entry stays inside a medium card, however long
// the input's label is.
func TestQuickEntryFitsTheCard(t *testing.T) {
	a := newTestApp(t)
	in := engine.ManualInput{Metric: "gold", Label: "金价实时报价很长的名字", Unit: "元/克", Step: 0.1}
	const cardW = 300
	view := func() {
		applySkin()
		ui.Row().Style(s.Width(cardW)).Children(func() {
			a.quickEntry("quick-test", in)
		})
	}
	tt := ui.NewTester(view, cardW+40, 80)
	settle(tt)
	info, ok := tt.AccessNamed("记录")
	if !ok {
		t.Fatal("no record button on the card")
	}
	if right := info.Bounds.X + info.Bounds.W; right > cardW {
		t.Errorf("record button ends at %.0f, past the %d DIP card", right, cardW)
	}
}

func TestQuickEntryFitsNarrowPhoneCard(t *testing.T) {
	a := newTestApp(t)
	in := engine.ManualInput{Metric: "weight", Label: "体重", Unit: "kg", Step: 0.1}
	const cardW = 149
	view := func() {
		applySkin()
		ui.Row().Style(s.Width(cardW)).Children(func() {
			a.quickEntryWidth("quick-phone-test", in, cardW)
		})
	}
	tt := ui.NewTester(view, 220, 80)
	settle(tt)
	info, ok := tt.AccessNamed("记录")
	if !ok {
		t.Fatal("no record button on narrow card")
	}
	if right := info.Bounds.X + info.Bounds.W; right > cardW {
		t.Errorf("record button ends at %.1f, past the %d DIP narrow card", right, cardW)
	}
}
