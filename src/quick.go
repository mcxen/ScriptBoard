package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// quickEntry is the row on a home card for a value the user types in by hand,
// a weight or a price: a number field that starts at the latest value, and a
// button that records it. A script declares such values in meta().inputs.
func (a *app) quickEntry(scriptID string, in engine.ManualInput) {
	a.quickEntryWidth(scriptID, in, 0)
}

func (a *app) quickEntryWidth(scriptID string, in engine.ManualInput, width float32) {
	p := pal()
	key := scriptID + "|" + in.Metric
	v, ok := a.quick[key]
	if !ok {
		v = new(float64)
		if pts := a.store.Series(in.Metric); len(pts) > 0 {
			*v = a.shownValue(in.Metric, pts[len(pts)-1].V)
		}
		a.quick[key] = v
	}
	unit := in.Unit
	if in.Metric == "weight" {
		unit = a.store.Settings().WeightUnit
	}
	step := in.Step
	if step <= 0 {
		step = 0.1
	}
	narrow := width > 0 && width < 210
	recordBtn := func() {
		btn(tr("记录")).Style(s.NoShrink(true)).OnClick(func() {
			if err := a.recordMetric(in.Metric, *v); err != nil {
				msg := tr("记录失败：") + err.Error()
				a.quickNote = msg
				a.pushToast(msg, "", "error", "", nil)
				a.hapticError()
			} else {
				msg := fmt.Sprintf(tr("已记录 %s %.2f"), in.Label, *v)
				a.quickNote = msg
				a.pushToast(msg, "", "success", "", nil)
				a.hapticSuccess()
			}
			a.bump()
		})
	}
	if narrow {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Grow(1), s.Shrink(0), s.MinWidth(0)).Children(func() {
				numberInputCompact(v, 0, 1e6, step)
			})
			recordBtn()
		})
		return
	}
	// The label gives way first, so the field and the button stay on the card.
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		// A text keeps its width, so the label sits in a box that can shrink.
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX)).Children(func() {
			ui.Text(in.Label+"（"+unit+"）").Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0))
		})
		// mygo's NumberInput sizes itself from its fixed-width text field and
		// NoShrink step buttons; never pin it narrower or clip it, or its step
		// buttons end up covering the digits.
		ui.Row().Style(s.NoShrink(true)).Children(func() {
			numberInput(v, 0, 1e6, step)
		})
		recordBtn()
	})
}
