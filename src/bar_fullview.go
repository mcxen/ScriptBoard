package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
)

const barDetailMaxWidth float32 = 1120

// barFullDetailView is the full-window page of a .bar component. A component
// that returns `detail` owns the page (split/full layouts use the whole
// viewport; centered defaults to 1120px maxWidth); otherwise its panel is
// clearly labeled as an enlarged fallback.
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
				subheader(a, a.scriptDisplayName(sc), tr("组件详情"), func() { a.dataDetailButton(sc) })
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
			ds := barui.DetailSizing(snap, sp)

			detail := snap.Detail
			if detail == nil && snap.Panel == nil {
				detail = snap.Card
			}
			if detail != nil {
				if ds.Layout == "split" || ds.Layout == "full" {
					boxH := max(float32(360), a.height-110)
					if compact {
						boxH = max(float32(320), a.height-130)
					}
					ui.Column().Style(style.Width(style.Fill), style.Height(boxH), style.MinHeight(0)).Children(func() {
						a.barRenderDetailNode(detail, th, "barui:"+id+":detail", inst.ActionsFor(snap))
					})
					return
				}
				maxW := ds.MaxWidth
				if maxW <= 0 {
					maxW = barDetailMaxWidth
				}
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					ui.Column().Style(
						style.Width(style.Fill),
						style.MaxWidth(maxW),
						style.Gap(gapSection),
					).Children(func() {
						a.barRenderDetailNode(detail, th, "barui:"+id+":detail", inst.ActionsFor(snap))
					})
				})
				return
			}

			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.Gap(gapItem)).Children(func() {
					ui.Text(tr("该组件未提供自定义详情页，当前显示菜单栏面板的放大视图。")).
						Style(style.FontSize(fsCaption), style.TextColor(pal().muted), style.TextAlign(style.Center))
					a.barRenderPanel(snap, th, 0, sp.Material, "barui:"+id+":fullpanel", inst)
				})
			})
		})
	})
}
