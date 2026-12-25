package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// stats is what a chart says about itself: its latest value, the range, the
// average and the change, with the labels of the points they happened at.
type stats struct {
	ok                    bool
	count                 int
	first, last           float64
	max, min, avg         float64
	maxLabel, minLabel    string
	firstLabel, lastLabel string
	change, pct           float64
}

// summarize reads the statistics of a chart. For a candle chart the values are
// the closes, and the high and low are the extremes of the candles.
func summarize(ch *engine.Chart) stats {
	var st stats
	if ch == nil {
		return st
	}
	var vals []float64
	hiV, loV := math.Inf(-1), math.Inf(1)
	var hiI, loI int
	consider := func(i int, high, low float64) {
		if high > hiV {
			hiV, hiI = high, i
		}
		if low < loV {
			loV, loI = low, i
		}
	}
	switch {
	case ch.Type == "candle":
		for i, cd := range ch.Candles {
			vals = append(vals, cd.C)
			consider(i, cd.H, cd.L)
		}
	case isPanels(ch) && len(ch.Panels[0].Series) > 0:
		for i, v := range ch.Panels[0].Series[0].Points {
			vals = append(vals, v)
			consider(i, v, v)
		}
	case len(ch.Series) > 0:
		for i, v := range ch.Series[0].Points {
			vals = append(vals, v)
			consider(i, v, v)
		}
	}
	if len(vals) == 0 {
		return st
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	st.ok = true
	st.count = len(vals)
	st.first, st.last = vals[0], vals[len(vals)-1]
	st.max, st.min = hiV, loV
	st.avg = sum / float64(len(vals))
	st.maxLabel = labelOf(ch, hiI)
	st.minLabel = labelOf(ch, loI)
	st.firstLabel = labelOf(ch, 0)
	st.lastLabel = labelOf(ch, len(vals)-1)
	st.change = st.last - st.first
	if st.first != 0 {
		st.pct = st.change / st.first * 100
	}
	return st
}

// labelOf is the label of point i, or its number when it has none.
func labelOf(ch *engine.Chart, i int) string {
	if i >= 0 && i < len(ch.Labels) && ch.Labels[i] != "" {
		return ch.Labels[i]
	}
	return fmt.Sprintf(tr("第 %d 个"), i+1)
}

// precision is how many decimals a value of this size is shown with.
func precision(v float64) int {
	if math.Abs(v) < 10 {
		return 4
	}
	return 2
}

// statTiles shows the statistics as a grid of tiles of equal width: two
// across on a phone, six on a wide window.
func (a *app) statTiles(st stats) {
	p := pal()
	if !st.ok {
		return
	}
	prec := precision(st.last)
	cols := 6
	if a.compact {
		cols = 2
	}
	trend := p.text
	if st.change > 0 {
		trend = p.up
	} else if st.change < 0 {
		trend = p.down
	}
	a.tileRow(cols, []tileData{
		{tr("最新"), fmt.Sprintf("%.*f", prec, st.last), st.lastLabel, p.text},
		{tr("涨跌"), fmt.Sprintf("%+.*f", prec, st.change), fmt.Sprintf(tr("%+.2f%% · 自 %s"), st.pct, st.firstLabel), trend},
		{tr("最高"), fmt.Sprintf("%.*f", prec, st.max), st.maxLabel, p.text},
		{tr("最低"), fmt.Sprintf("%.*f", prec, st.min), st.minLabel, p.text},
		{tr("平均"), fmt.Sprintf("%.*f", prec, st.avg), fmt.Sprintf(tr("共 %d 个点"), st.count), p.text},
		{tr("振幅"), fmt.Sprintf("%.*f", prec, st.max-st.min), tr("最高减最低"), p.text},
	})
}

// tileData is one tile of a row of statistics: a name, its value, a line under
// it, and the color of the value.
type tileData struct {
	name, value, sub string
	color            s.Color
}

// tileRow draws tiles of equal width, adapting column count to the measured
// container width so standalone detail windows and preview overlays never
// overflow or rely on the main window's width.
func (a *app) tileRow(cols int, tiles []tileData) {
	if len(tiles) == 0 {
		return
	}
	if cols < 1 {
		cols = 1
	}
	p := pal()
	const gap = float32(12)
	const minTileW = float32(128)
	outer := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	measured := outer.Size()
	outer.Children(func() {
		ui.Dynamic(func() {
			availW := measured.Get().Width
			if availW <= 0 {
				if c := ui.Current(); c != nil {
					if w := c.Size().Peek().Width; w > 0 {
						availW = w
					}
				}
			}
			if availW <= 0 {
				availW = a.contentW()
			}
			effCols := cols
			if availW < compactWidth && effCols > 2 {
				effCols = 2
			}
			maxFit := max(1, int((availW+gap)/(minTileW+gap)))
			if effCols > maxFit {
				effCols = maxFit
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(func() {
				for start := 0; start < len(tiles); start += effCols {
					end := min(len(tiles), start+effCols)
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap), s.Align(s.Stretch)).Children(func() {
						for i := start; i < end; i++ {
							t := tiles[i]
							card().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.Clip), s.Padding(14), s.Gap(3)).Children(func() {
								ui.Text(t.name).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
								ui.Text(t.value).Style(s.FontSize(fsCount), s.FontWeight(500), s.LetterSpacing(-0.5), s.FontFeatures("tnum"), s.TextColor(t.color), s.SingleLine(true), s.Ellipsis("…"))
								ui.Text(t.sub).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
							})
						}
						for pad := end - start; pad < effCols; pad++ {
							ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
						}
					})
				}
			})
		})
	})
}

// statStrip is a result's figures in a row under its headline: each a small
// name over a bold value, with its line under that. A card shows the strip;
// the full view shows the same figures as tiles (statsTiles).
func statStrip(stats []engine.Stat) {
	if len(stats) == 0 {
		return
	}
	p := pal()
	ui.Row().Style(s.Wrap(true), s.Gap(18), s.Align(s.Start)).Children(func() {
		for _, st := range stats {
			ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
				ui.Text(st.Label).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
				ui.Text(st.Value).Style(s.FontSize(fsBody), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"))
				if st.Sub != "" {
					ui.Text(st.Sub).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"))
				}
			})
		}
	})
}

// statsTiles is a result's figures as tiles of equal width, two across on a
// phone and four on a window: the full view's statistics for a live result.
func (a *app) statsTiles(stats []engine.Stat) {
	cols := 4
	if a.compact {
		cols = 2
	}
	tiles := make([]tileData, 0, len(stats))
	p := pal()
	for _, st := range stats {
		tiles = append(tiles, tileData{name: st.Label, value: st.Value, sub: st.Sub, color: p.text})
	}
	a.tileRow(cols, tiles)
}
