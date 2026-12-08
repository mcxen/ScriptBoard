package main

import (
	"fmt"
	"math"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"scriptboard/src/internal/engine"
)

// Two charts that are not plots: a gauge, which shows how much of a quantity
// is left, and horizontal bars, which compare a few named things.

// isGaugeOrBars reports whether a chart is drawn by this file.
// isCombo reports whether ch is a curve with rings beside it.
func isCombo(ch *engine.Chart) bool { return ch != nil && ch.Type == "combo" }

func isGaugeOrBars(ch *engine.Chart) bool {
	return ch != nil && (ch.Type == "gauge" || ch.Type == "barh")
}

// remaining is how much of a gauge's limit is left, and its share of it.
func remaining(g *engine.Gauge) (left, frac float64) {
	if g == nil || g.Limit <= 0 {
		return 0, 0
	}
	left = g.Limit - g.Used
	frac = math.Min(1, math.Max(0, left/g.Limit))
	return left, frac
}

// gaugeColor is green while plenty is left, amber when it runs low and red
// when it is nearly gone.
func gaugeColor(p palette, frac float64) mygostyle.Color {
	switch {
	case frac <= 0.10:
		return p.up
	case frac <= 0.30:
		return p.warn
	}
	return p.down
}

// formatAmount prints an amount in a short form: 1.2K, 3.4M, 12.5 or 640.
func formatAmount(v float64) string {
	a := math.Abs(v)
	switch {
	case a >= 1e9:
		return fmt.Sprintf("%.1fB", v/1e9)
	case a >= 1e6:
		return fmt.Sprintf("%.1fM", v/1e6)
	case a >= 1e4:
		return fmt.Sprintf("%.1fK", v/1e3)
	case a >= 100:
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

// donut paints the ring: what is left in color from twelve o'clock, what is
// used on the track.
func donut(p *ui.Painter, r ui.Rect, frac float64, color, track mygostyle.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	outer := min(r.W, r.H) / 2
	inner := outer * 0.76
	switch {
	case frac >= 0.999:
		for _, s := range chart.Pie([]float64{1, 1}, 0) {
			p.FillPath(chart.Sector(cx, cy, inner, outer, s), color)
		}
	case frac <= 0.001:
		for _, s := range chart.Pie([]float64{1, 1}, 0) {
			p.FillPath(chart.Sector(cx, cy, inner, outer, s), track)
		}
	default:
		slices := chart.Pie([]float64{frac, 1 - frac}, 0)
		p.FillPath(chart.Sector(cx, cy, inner, outer, slices[0]), color)
		p.FillPath(chart.Sector(cx, cy, inner, outer, slices[1]), track)
	}
}

// gaugeView draws a gauge: the ring, and beside it how much is left, how much
// is used and when it renews. h is the ring's size.
func gaugeView(ch *engine.Chart, h float32) ui.Element {
	return gaugeViewWith(ch, "", h)
}

func gaugeViewWith(ch *engine.Chart, style string, h float32) ui.Element {
	p := pal()
	g := ch.Gauge
	if g == nil {
		return ui.Text(tr("没有额度数据")).Style(mygostyle.TextColor(p.muted))
	}
	left, frac := remaining(g)
	color := gaugeColor(p, frac)
	size := clampF(h*0.62, 64, 200)
	isMatrix := style == "matrix" || (style == "" && g.Style == "matrix")
	if isMatrix {
		size = clampF(h*0.72, 88, 210)
	}
	gap := float32(18)
	if size < 100 {
		gap = 12
	}
	return ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(gap)).Children(func() {
		if isMatrix {
			ui.Column().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
				Draw(func(pt *ui.Painter, r ui.Rect) {
					paintMatrixGauge(pt, r, frac, color)
				}).Children(func() {
				ui.Textf("%.0f%%", math.Round(frac*100)).Style(mygostyle.FontSize(clampF(size*0.21, 13, 24)), mygostyle.FontWeight(700), mygostyle.TextColor(mygostyle.Hex("#F8FAFC")), mygostyle.NoWrap(true))
			})
		} else {
			ui.Box().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
				donut(pt, r, frac, color, p.chip)
			})
		}
		ui.Column().Style(mygostyle.Gap(3), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.ClipX)).Children(func() {
			ui.Textf(tr("剩余 %.0f%%"), frac*100).Style(mygostyle.FontSize(fsCount), mygostyle.FontWeight(650), mygostyle.TextColor(color), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			ui.Textf("%s %s", formatAmount(left), g.Unit).Style(mygostyle.FontSize(fsBody), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			ui.Textf(tr("已用 %s / %s"), formatAmount(g.Used), formatAmount(g.Limit)).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			if g.Reset != "" {
				ui.Text(g.Reset).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.faint), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			}
		})
	})
}

// barhView draws Series[0] as horizontal bars: a label, a bar as long as its
// share of the largest value, and the value. As many rows show as fit h.
func barhView(ch *engine.Chart, h float32) ui.Element {
	p := pal()
	if len(ch.Series) == 0 || len(ch.Series[0].Points) == 0 {
		return ui.Text(tr("暂无数据")).Style(mygostyle.TextColor(p.muted))
	}
	s := ch.Series[0]
	n := len(s.Points)
	if h < 240 {
		rows := max(1, int(h/26))
		n = min(n, rows)
	}
	hi := 0.0
	for _, v := range s.Points[:n] {
		hi = math.Max(hi, v)
	}
	if hi <= 0 {
		hi = 1
	}
	labelW := float32(96)
	if curLang() != langZH {
		labelW = 112
	}
	return ui.Column().Style(mygostyle.Gap(6)).Children(func() {
		for i := 0; i < n; i++ {
			i := i
			name := fmt.Sprintf("#%d", i+1)
			if i < len(ch.Labels) {
				name = ch.Labels[i]
			}
			color := adaptAccentColor(parseColor(s.Color, seriesPalette[i%len(seriesPalette)]), p.dark)
			frac := float32(s.Points[i] / hi)
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(10)).Children(func() {
				ui.Row().Style(mygostyle.Width(labelW), mygostyle.NoShrink(true), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.ClipX)).Children(func() {
					ui.Text(name).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
				})
				ui.Box().Style(mygostyle.Grow(1), mygostyle.Height(10), mygostyle.Radius(5), mygostyle.Background(p.chip)).Draw(func(pt *ui.Painter, r ui.Rect) {
					pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.W*frac, 4), H: r.H}, color, 5)
				})
				ui.Text(formatAmount(s.Points[i])).Style(mygostyle.FontSize(fsSmall), mygostyle.FontWeight(600), mygostyle.Width(68), mygostyle.NoShrink(true), mygostyle.TextAlign(mygostyle.End), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			})
		}
	})
}

// kindTiles are the statistics of a gauge or of bars; it reports whether it
// drew any.
func (a *app) kindTiles(ch *engine.Chart) bool {
	if !isGaugeOrBars(ch) {
		return false
	}
	p := pal()
	cols := 4
	if a.compact {
		cols = 2
	}
	var tiles []tileData
	switch {
	case ch.Type == "gauge" && ch.Gauge != nil:
		g := ch.Gauge
		left, frac := remaining(g)
		tiles = []tileData{
			{tr("剩余"), formatAmount(left) + " " + g.Unit, fmt.Sprintf("%.1f%%", frac*100), gaugeColor(p, frac)},
			{tr("已用"), formatAmount(g.Used) + " " + g.Unit, fmt.Sprintf("%.1f%%", 100-frac*100), p.text},
			{tr("上限"), formatAmount(g.Limit) + " " + g.Unit, g.Label, p.text},
		}
		if g.Reset != "" {
			tiles = append(tiles, tileData{tr("重置"), g.Reset, "", p.text})
		}
	case len(ch.Series) > 0 && len(ch.Series[0].Points) > 0:
		sum, top, topI, low, lowI := 0.0, math.Inf(-1), 0, math.Inf(1), 0
		for i, v := range ch.Series[0].Points {
			sum += v
			if v > top {
				top, topI = v, i
			}
			if v < low {
				low, lowI = v, i
			}
		}
		topName, lowName := "", ""
		if topI < len(ch.Labels) {
			topName = ch.Labels[topI]
		}
		if lowI < len(ch.Labels) {
			lowName = ch.Labels[lowI]
		}
		tiles = []tileData{
			{tr("合计"), formatAmount(sum), fmt.Sprintf(tr("%d 项"), len(ch.Series[0].Points)), p.text},
			{tr("最大项"), formatAmount(top), topName, p.accent},
			{tr("最小项"), formatAmount(low), lowName, p.text},
		}
	}
	a.tileRow(cols, tiles)
	return true
}

// comboView is a curve on the left and rings on the right. The curve is drawn
// as a chart is (a bare curve on a card, the full chart in full view); each
// ring is a share of 100 percent, with its label under it.
func comboView(ch *engine.Chart, style string, h float32, sel *int, pinned *int, full bool) ui.Element {
	ringSize := clampF(h*0.42, 40, 64)
	return ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(16)).Children(func() {
		if len(ch.Series) > 0 {
			sub := &engine.Chart{Type: "line", Series: ch.Series, Labels: ch.Labels, XLabels: ch.XLabels}
			ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0)).Children(func() {
				if full {
					chartWith(sub, style, h, sel, pinned, true)
				} else {
					Spark(sub, h)
				}
			})
		}
		if len(ch.Rings) > 0 {
			ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(14), mygostyle.Align(mygostyle.Center)).Children(func() {
				ringsView(ch.Rings, ringSize)
			})
		}
	})
}

// ringsView draws each ring: a donut of its share, the percent or text in it,
// and its label under it.
func ringsView(rings []engine.Ring, d float32) {
	p := pal()
	for _, rg := range rings {
		rg := rg
		frac := math.Max(0, math.Min(1, rg.Percent/100))
		color := adaptAccentColor(parseColor(rg.Color, p.accent), p.dark)
		text := rg.Text
		if text == "" {
			text = fmt.Sprintf("%.0f%%", rg.Percent)
		}
		ui.Column().Style(mygostyle.Gap(4), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Column().Style(mygostyle.Width(d), mygostyle.Height(d), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
				Draw(func(pt *ui.Painter, r ui.Rect) { donut(pt, r, frac, color, p.chip) }).Children(func() {
				ui.Text(text).Style(mygostyle.FontSize(fsTiny), mygostyle.FontWeight(650), mygostyle.TextColor(p.text), mygostyle.NoWrap(true))
			})
			ui.Text(rg.Label).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.muted), mygostyle.NoWrap(true))
		})
	}
}
