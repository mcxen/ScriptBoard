package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const barDetailMaxWidth float32 = 1120

// barFullDetailView is the full-window page of a .bar component. A component
// that returns `detail` owns the whole page; otherwise its panel is centered as
// a useful fallback.
func (a *app) barFullDetailView(id string, compact bool) {
	a.pageFullTracked("full:bar:"+id, compact, func() {
		ui.Dynamic(func() {
			a.trackBarComponentUI(id)
			_ = a.ensureRev().Get()
			sc, ok := a.store.Script(id)
			if !ok {
				card().Children(func() {
					empty("layout-grid", tr("没有这个脚本"), "")
				})
				return
			}
			if compact {
				subheader(a, a.scriptDisplayName(sc), tr("组件详情"), nil)
			}
			if !a.barPlacement(id).Enabled {
				a.pausedBarView(sc)
				return
			}
			inst, sp, err := a.ensureBarInstance(sc)
			if err != nil {
				card().Children(func() {
					empty("activity", tr("组件加载失败"), err.Error())
				})
				return
			}
			snap := inst.Snapshot()
			th := barThemeFor(barThemeAuto)

			detail := snap.Detail
			if detail == nil && snap.Panel == nil {
				detail = snap.Card
			}
			if detail != nil {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					ui.Column().Style(
						style.Width(style.Fill),
						style.MaxWidth(barDetailMaxWidth),
						style.Gap(gapSection),
					).Children(func() {
						a.barRenderNode(detail, th, "barui:"+id+":detail", inst.ActionsFor(snap))
					})
				})
				return
			}

			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.Gap(gapItem)).Children(func() {
					ui.Text(tr("这个组件还没有自定义详情页，先显示它的菜单栏面板。")).
						Style(style.FontSize(fsCaption), style.TextColor(pal().muted), style.TextAlign(style.Center))
					a.barRenderPanel(snap, th, 0, sp.Material, "barui:"+id+":fullpanel", inst)
				})
			})
		})
	})
}
