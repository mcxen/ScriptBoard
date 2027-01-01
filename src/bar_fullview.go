package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
)

const barDetailMaxWidth float32 = 1120

type barDetailHost struct {
	scope       string // "main" or "win"
	scrollKey   string // per-host outer scroll state key
	compact     bool
	showSubhead bool    // compact main window renders subheader; detail window has its own title bar
	availW      float32 // 0 = derive from current context / main window contentW
	availH      float32 // 0 = derive from current context / main window height
}

// barFullDetailView is the full-window page of a .bar component in the main
// window. A component that returns `detail` owns the page (split/full layouts
// use the whole viewport; centered defaults to 1120px maxWidth); otherwise its
// panel is clearly labeled as an enlarged fallback.
func (a *app) barFullDetailView(id string, compact bool) {
	a.barFullDetailViewIn(id, barDetailHost{
		scope:       "main",
		scrollKey:   "full:bar:" + id,
		compact:     compact,
		showSubhead: compact,
	})
}

func (a *app) barFullDetailViewIn(id string, host barDetailHost) {
	a.ensureRev()
	if host.scope == "" {
		host.scope = "main"
	}
	if host.scrollKey == "" {
		host.scrollKey = "full:bar:" + id
	}
	prefix := "barui:" + id + ":detail:" + host.scope
	motion := a.barPageMotion(id, true, 9)

	resolveHostDims := func(compact bool) (float32, float32) {
		var ctxW, ctxH float32
		if c := ui.Current(); c != nil {
			if sz := c.Size().Get(); sz.Width > 0 {
				ctxW, ctxH = sz.Width, sz.Height
			}
		}
		w := host.availW
		if w <= 0 {
			if host.scope == "win" && ctxW > 0 {
				w = ctxW
			} else if a.width > 0 {
				w = a.contentW()
			} else if ctxW > 0 {
				w = max(240, ctxW-2*pad(compact))
			} else {
				w = 860
			}
		}
		h := host.availH
		if h <= 0 {
			if host.scope == "win" && ctxH > 0 {
				h = max(240, ctxH-titleRow)
			} else if ctxH > 0 {
				h = ctxH
			} else if a.height > 0 {
				h = a.height
			} else {
				h = 640
			}
		}
		return w, h
	}

	renderBody := func(fullViewport bool) {
		ui.Dynamic(func() {
			a.trackBarComponentUI(id)
			sc, ok := a.store.Script(id)
			if !ok {
				card().Children(func() {
					empty("layout-grid", tr("没有这个脚本"), "")
				})
				return
			}
			if host.showSubhead {
				subheader(a, a.scriptDisplayName(sc), tr("组件详情"), func() { a.dataDetailButton(sc) })
			}
			if !a.detailAvailable(sc) {
				card().Style(style.Padding(20), style.Gap(12)).Children(func() {
					empty("layout-grid", tr("此组件未适配详情视图"), tr("该组件未声明详情窗口，请在组件配置页查看已适配的展示位置。"))
					ui.Row().Style(style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						primaryBtn(tr("前往组件设置")).OnClick(func() {
							if host.scope == "win" {
								a.closeDetailWindow(id)
								a.goTo(componentEditorURL(id, ""))
								a.showWindow()
							} else {
								a.router.Replace(componentEditorURL(id, ""))
							}
						})
					})
				})
				return
			}
			if !a.barPlacement(id).Enabled {
				a.pausedBarView(sc)
				return
			}
			model := a.presentComponent(sc, componentWindowRequest{Surface: "detail", Theme: barThemeAuto, Interactive: true})
			inst, sp, err := model.BarInstance, model.BarSpec, model.Err
			if err != nil {
				card().Children(func() {
					empty("activity", tr("组件加载失败"), err.Error())
				})
				return
			}
			snap, th := model.BarSnapshot, model.BarTheme
			ds := barui.DetailSizing(snap, sp)
			availW, availH := resolveHostDims(host.compact)
			hasBottom := snap.DetailChrome.HasBottom()

			if len(sp.Credentials) > 0 {
				a.barCredentialRecoveryStrip(sc, sp, host.scope, host.compact)
			}

			detail := snap.Detail
			if detail == nil && snap.Panel == nil {
				detail = snap.Card
			}
			if detail != nil {
				bodyMotion, splitMotion := motion, style.Attr{}
				if detail.Type == "Split" {
					bodyMotion, splitMotion = style.Attr{}, motion
				}
				renderDetail := func(width float32) {
					a.barRenderDetailNode(detail, th, prefix, width, availH, inst.ActionsFor(snap), splitMotion)
				}
				if ds.Layout == "split" || ds.Layout == "full" {
					if fullViewport {
						ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), bodyMotion).Children(func() {
							renderDetail(availW)
						})
						return
					}
					chromeH := float32(110)
					if host.compact {
						chromeH = 130
					}
					boxH := max(float32(320), availH-chromeH)
					if !host.compact {
						boxH = max(float32(360), boxH)
					}
					ui.Column().Style(style.Width(style.Fill), style.Height(boxH), style.MinHeight(0), bodyMotion).Children(func() {
						renderDetail(availW)
					})
					return
				}
				maxW := ds.MaxWidth
				if maxW <= 0 {
					maxW = barDetailMaxWidth
				}
				contentW := min(availW, maxW)
				if fullViewport {
					ui.ScrollView().TrackScroll(a.scrollState(host.scrollKey)).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(pad(host.compact))).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
							ui.Column().Style(
								bodyMotion,
								style.Width(style.Fill),
								style.MaxWidth(maxW),
								style.Gap(gapSection),
							).Children(func() {
								renderDetail(max(240, contentW-2*pad(host.compact)))
								if hasBottom {
									ui.Box().Style(style.Height(72), style.NoShrink(true))
								}
							})
						})
					})
					return
				}
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					ui.Column().Style(
						bodyMotion,
						style.Width(style.Fill),
						style.MaxWidth(maxW),
						style.Gap(gapSection),
					).Children(func() {
						renderDetail(contentW)
						if hasBottom {
							ui.Box().Style(style.Height(72), style.NoShrink(true))
						}
					})
				})
				return
			}

			ps := barui.PanelSizing(snap)
			fallbackMaxW := max(float32(420), ps.Width)
			fallbackContent := func() {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.MaxWidth(fallbackMaxW), style.Gap(gapItem)).Children(func() {
						ui.Text(tr("该组件未提供自定义详情页，当前显示菜单栏面板的放大视图。")).
							Style(style.FontSize(fsCaption), style.TextColor(pal().muted), style.TextAlign(style.Center))
						a.barRenderPanel(snap, th, 0, sp.Material, "barui:"+id+":fullpanel:"+host.scope, inst).Style(motion)
						if hasBottom {
							ui.Box().Style(style.Height(72), style.NoShrink(true))
						}
					})
				})
			}
			if fullViewport {
				ui.ScrollView().TrackScroll(a.scrollState(host.scrollKey)).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(pad(host.compact))).Children(fallbackContent)
				return
			}
			fallbackContent()
		})
	}

	viewport := ui.Column().Style(
		style.Position(style.Relative),
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
	)
	size := viewport.Size()
	viewport.Children(func() {
		if host.scope == "win" {
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
				renderBody(true)
			})
		} else {
			a.pageFullTracked(host.scrollKey, host.compact, func() {
				renderBody(false)
			})
		}
		ui.Dynamic(func() {
			a.trackBarComponentUI(id)
			sc, ok := a.store.Script(id)
			if !ok {
				return
			}
			inst, snap, ok := a.barDetailChromeState(sc)
			if !ok || snap.DetailChrome == nil {
				return
			}
			th := barThemeFor(barThemeAuto)
			chromeOpts := a.barDetailChromeOptions(id, host.scope, snap, inst)
			barui.RenderDetailBottomDock(snap.DetailChrome, th, chromeOpts, prefix)
			if f := snap.DetailChrome.Floating; f != nil {
				ui.Dynamic(func() {
					sz := size.Get()
					barui.RenderDetailFloating(f, th, chromeOpts, sz.Width, sz.Height, snap.DetailChrome.HasBottom())
				})
			}
		})
	})
}
