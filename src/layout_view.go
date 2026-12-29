package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// layoutOf is a result's layout with the defaults filled in: the legend shows,
// the summary sits at the top, the stats at the bottom, the buttons show on
// hover, a picture fills its card, and a card has no title row.
func layoutOf(res engine.Result) engine.Layout {
	l := engine.Layout{Legend: "show", Summary: "top", Stats: "bottom", Actions: "hover", Image: "cover", Title: "hide", Delta: "show"}
	if res.Layout == nil {
		return l
	}
	if res.Layout.Delta != "" {
		l.Delta = res.Layout.Delta
	}
	if res.Layout.Legend != "" {
		l.Legend = res.Layout.Legend
	}
	if res.Layout.Summary != "" {
		l.Summary = res.Layout.Summary
	}
	if res.Layout.Stats != "" {
		l.Stats = res.Layout.Stats
	}
	if res.Layout.Actions != "" {
		l.Actions = res.Layout.Actions
	}
	if res.Layout.Image != "" {
		l.Image = res.Layout.Image
	}
	if res.Layout.Title != "" {
		l.Title = res.Layout.Title
	}
	return l
}

// legendShown is whether a card's legend shows: the script's layout may hide
// it, and so may the user, from the card's menu.
func (a *app) legendShown(id string, lay engine.Layout) bool {
	return lay.Legend != "hide" && !a.set.Components[id].Home.LegendHidden
}

// toggleLegend shows or hides a card's legend, and keeps the choice.
func (a *app) toggleLegend(id string) {
	sc := a.configScript(id)
	a.prepareHomeConfig(&a.set, sc)
	a.set.UpdateComponent(sc, func(c *store.ComponentConfig) {
		c.Home.LegendHidden = !c.Home.LegendHidden
	})
	a.persistSettings()
	a.bump()
}

// cardStats is the card's figures in their own block under the chart, set off
// by a hairline, so that they never run into the headline or the chart.
func cardStats(stats []engine.Stat) {
	if len(stats) == 0 {
		return
	}
	p := pal()
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Box().Style(s.Height(1), s.Background(p.hairline))
		statStrip(stats)
	})
}
