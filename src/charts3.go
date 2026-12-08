package main

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// Two charts that are tables and stacks, not plots: a heatmap of values (a
// retention matrix, a calendar of activity) and a stack of panels that share
// one time axis (a price with its indicators). Both are interactive: a cell is
// chosen with a click, and in a stack the chosen point is marked in every panel.

// isHeat and isPanels report the chart types of this file.
func isHeat(ch *engine.Chart) bool   { return ch != nil && ch.Type == "heat" && ch.Grid != nil }
func isPanels(ch *engine.Chart) bool { return ch != nil && ch.Type == "panels" && len(ch.Panels) > 0 }

// heatColor shades a cell of the accent: the more the value, the stronger it is.
func heatColor(accent s.Color, frac float64) s.Color {
	return accent.Alpha(float32(0.12 + 0.88*frac))
}

// heatView draws the table. sel holds the chosen cell as row*columns+column, or
// -1 for none; a click on a cell chooses it, and a second click clears it.
func heatView(ch *engine.Chart, sel *int) ui.Element {
	c := ui.Current()
	p := pal()
	g := ch.Grid
	cols := len(g.Columns)
	selSig := bindSelSig(sel)
	cell := func(r, col int, v float64, bold bool) {
		idx := r*cols + col
		if v < 0 {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(26), s.Radius(3), s.Background(p.chip)).Children(func() {})
			return
		}
		frac := math.Max(0, math.Min(1, v/100))
		fg := p.text
		if frac > 0.5 {
			fg = s.Hex("#FFFFFF")
		}
		el := ui.ButtonBase().Style(
			s.Grow(1), s.MinWidth(0), s.Height(26), s.Radius(3),
			s.Background(heatColor(p.accent, frac)),
			s.Dynamic(func() s.Attr {
				if selSig.Get() == idx {
					return s.Of(s.BorderWidth(2), s.BorderColor(p.text))
				}
				return s.Of()
			}),
		)
		if sel != nil {
			el.OnClick(func() {
				if *sel == idx {
					*sel = -1
				} else {
					*sel = idx
				}
				selSig.Set(*sel)
			})
		}
		el.Children(func() {
			attrs := []s.Attr{s.FontSize(fsSmall), s.TextColor(fg), s.NoWrap(true)}
			if bold {
				attrs = append(attrs, s.FontWeight(s.Bold))
			}
			ui.Textf("%.0f", v).Style(attrs...)
		})
	}
	labelW := float32(150)
	if w := c.Size().Get().Width; w > 0 && w < 480 {
		labelW = 104
	}
	return ui.Column().Style(s.Gap(4)).Children(func() {
		// The column names.
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text("").Style(s.Width(labelW), s.NoShrink(true))
			for _, name := range g.Columns {
				ui.Text(name).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			}
		})
		for r, row := range g.Rows {
			r, row := r, row
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Width(labelW), s.NoShrink(true), s.MinWidth(0), s.Gap(6), s.Align(s.Center), s.Overflow(s.ClipX)).Children(func() {
					ui.Text(row.Label).Style(s.FontSize(fsSmall), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
					if row.Note != "" {
						ui.Text(row.Note).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.NoShrink(true), s.NoWrap(true))
					}
				})
				for col := 0; col < cols; col++ {
					v := -1.0
					if col < len(row.Cells) {
						v = row.Cells[col]
					}
					cell(r, col, v, false)
				}
			})
		}
		if len(g.Average) > 0 {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(tr("平均")).Style(s.FontSize(fsSmall), s.FontWeight(s.Bold), s.Width(labelW), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"))
				for col := 0; col < cols; col++ {
					v := -1.0
					if col < len(g.Average) {
						v = g.Average[col]
					}
					if v < 0 {
						ui.Text("").Style(s.Grow(1))
						continue
					}
					ui.Textf("%.0f", v).Style(s.FontSize(fsSmall), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.TextAlign(s.Center))
				}
			})
		}
		ui.Dynamic(func() {
			chosen := selSig.Get()
			foot := g.Footer
			if chosen >= 0 && chosen < len(g.Rows)*cols {
				r, col := chosen/cols, chosen%cols
				row := g.Rows[r]
				v := -1.0
				if col < len(row.Cells) {
					v = row.Cells[col]
				}
				if v >= 0 {
					foot = fmt.Sprintf("%s · %s · %.1f%%", row.Label, g.Columns[col], v)
				}
			}
			if foot != "" {
				ui.Text(foot).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Padding(6, 0, 0, 0))
			}
		})
	})
}

// panelsView stacks the panels of ch. Every panel has the same time axis, so
// the chosen point (sel) is marked in each of them: a crosshair across the
// stack. Each panel is titled and takes its share of h by its weight.
func panelsView(ch *engine.Chart, style string, h float32, sel *int, pinned *int, full bool) ui.Element {
	p := pal()
	total := 0.0
	for _, pn := range ch.Panels {
		total += math.Max(pn.Weight, 1)
	}
	return ui.Column().Style(s.Gap(8)).Children(func() {
		for _, pn := range ch.Panels {
			pn := pn
			share := math.Max(pn.Weight, 1) / total
			ph := float32(float64(h) * share)
			ui.Text(strings.ToUpper(pn.Title)).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.NoWrap(true))
			sub := &engine.Chart{Type: "line", Series: pn.Series, Labels: ch.Labels, XLabels: ch.XLabels}
			st := pn.Style
			if st == "" {
				st = style
			}
			if full {
				chartWith(sub, st, ph-18, sel, pinned, true)
			} else {
				Spark(sub, ph-18)
			}
		}
	})
}
