package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// homeOverlays renders floating Home interactions (the centered large preview modal,
// view editor modal, import modal, and edit-mode floating pill) at window scope so
// they never push the dashboard grid down.
func (a *app) homeOverlays(c *ui.Context, compact bool) {
	if a.editing && a.router.Path() == "/" && !a.viewEdit.open && a.homePreviewID == "" && !a.homeImportOpen {
		a.homeEditFloatingBar(c, compact)
	}
	a.homePreviewModal(c, compact)
	a.homeViewEditorModal(c, compact)
	a.homeImportModal(c, compact)
}

func (a *app) homeEditFloatingBar(c *ui.Context, compact bool) {
	p := pal(c)
	ui.Overlay(c, func() {
		wrap := ui.Column(c).Absolute().Left(0).Right(0).Bottom(16).AlignItems(ui.Center).PassThrough()
		if compact {
			_, _, safeBottom, _ := c.SafeArea()
			bottomOffset := float32(16)
			if safeBottom <= 120 {
				bottomOffset = max(68, 66+safeBottom)
			}
			wrap = wrap.Bottom(bottomOffset).Padding(0, 12)
		} else {
			leftDockW, rightDockW, bottomDockH := a.dockInsets()
			wrap = wrap.Left(a.sidebarW() + leftDockW).Right(rightDockW).Bottom(16 + bottomDockH)
		}
		wrap.Children(func() {
			var pill ui.Element
			if isMac() {
				pill = macBevel(ui.Row(c).MaxWidthPercent(100).Padding(6, 12).Gap(10).AlignItems(ui.Center).Background(macPanel).Radius(0), false)
			} else {
				sh := ui.RGBA(28, 25, 23, 0.14)
				if p.dark {
					sh = ui.RGBA(0, 0, 0, 0.44)
				}
				pill = ui.Row(c).MaxWidthPercent(100).Padding(6, 8, 6, 14).Gap(10).AlignItems(ui.Center).
					Radius(99).Background(elevatedBG(p)).BorderWidth(1).BorderColor(p.border).Shadow(0, 8, 24, 0, sh)
			}
			pill.Children(func() {
				msg := fmt.Sprintf(tr("拖动换位置 · 拖右下角调大小 · 按「%s」预设记住"), sizePresetLabel(a.cardSize))
				if compact {
					msg = fmt.Sprintf(tr("拖动换位置 · 按「%s」预设记住"), sizePresetLabel(a.cardSize))
				}
				ui.Text(c, msg).FontSize(fsSmall).TextColor(p.muted).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…")
				if paperToolbarBtn(c.Key("edit-float-done"), tr("完成"), true).Shrink(0).Clicked() {
					a.editing = false
					a.rz = nil
				}
			})
		})
	})
}

func (a *app) homePreviewModal(c *ui.Context, compact bool) {
	if a.homePreviewID == "" {
		return
	}
	sc, ok := a.store.Script(a.homePreviewID)
	if !ok {
		a.homePreviewID = ""
		return
	}
	p := pal(c)
	open := true

	winW, winH := a.width, a.height
	if winW <= 0 {
		winW = 960
	}
	if winH <= 0 {
		winH = 760
	}
	modalW := clampF(winW-64, 340, 920)
	maxH := clampF(winH-56, 360, 780)
	padX := float32(20)
	if compact {
		modalW = max(winW-24, 280)
		maxH = max(winH-32, 320)
		padX = 14
	}

	if sc.IsBar() {
		a.barPreviewModal(c, p, &open, sc, modalW, maxH, padX, compact)
		if !open {
			a.homePreviewID = ""
		}
		return
	}

	meta, metaErr := a.metaOf(sc)
	_, vals := a.viewOf(sc.ID, meta.Dims)
	st := &runState{err: metaErr}
	if metaErr == nil {
		st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
		a.watchLive(sc.ID, meta)
	}
	comp, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
	compSpec := engine.WidgetSpec{}
	if comp != nil {
		compSpec = comp.Spec()
	}
	cal := isCalendar(st.res.Chart)
	_, hasPB := progressBarOf(viewRes)
	shown := shownImages(st.res.Images)
	gallery := len(shown) > 0 && !hasPB && st.res.Chart == nil
	plot := !hasPB && compSpec.Capabilities.Plot
	viewMode := a.fullModeOf(sc.ID)

	title := a.scriptDisplayName(sc)
	sub := st.res.Title
	if cal || sub == title {
		sub = ""
	} else if gallery {
		sub = fmt.Sprintf(tr("共 %d 张"), len(shown))
	}
	icName := firstNonEmpty(st.res.Icon, meta.Icon)

	paperModal(c, &open, modalW, maxH, title, compact, func(panel ui.Element) {
		ui.Column(c).FillWidth().Shrink(1).MinHeight(0).Children(func() {
			// Modal Header
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Padding(14, padX).Children(func() {
				ui.Icon(c, icon(icName)).FontSize(16).TextColor(p.accent).Shrink(0)
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(p.text).SingleLine().Ellipsis("…")
					if sub != "" {
						ui.Text(c, sub).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
					}
				})
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
					if !cal && !compact && plot && viewMode == 0 {
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							if ui.Text(c, tr("大图")).FontSize(fsSmall).TextColor(p.muted).Cursor(ui.CursorPointer).Clicked() {
								a.big = !a.big
							}
							sw(c, &a.big)
						})
					}
					if !cal {
						if isMac() {
							if toolbarIconBtn(c, "modal-ref:"+sc.ID, "refresh-cw", tr("刷新数据"), false, false).Clicked() {
								a.refreshScript(sc)
							}
						} else {
							a.refreshIconButton(c, "modal-ref:"+sc.ID, sc.ID, tr("刷新数据"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
								a.refreshScript(sc)
							})
						}
					}
					if !compact {
						openBtn := ui.ButtonBase(c.Key("modal-open-page:" + sc.ID)).
							Height(28).Padding(0, 10).Radius(radControl).Gap(5).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
							Background(p.card).BorderWidth(1).BorderColor(p.border).
							Tooltip(tr("新页面打开")).Label(tr("新页面打开"))
						if isMac() {
							openBtn = macBevel(openBtn.Height(26).Radius(0).Background(macFace), false)
						} else if openBtn.Hovered() {
							openBtn = openBtn.Background(p.hover)
						}
						if openBtn.Children(func() {
							ui.Icon(c, lucide.ExternalLink()).FontSize(13).TextColor(p.text)
							ui.Text(c, tr("新页面打开")).FontSize(12).FontWeight(500).TextColor(p.text).NoWrap()
						}).Clicked() {
							a.homePreviewID = ""
							a.router.Push("/full/" + sc.ID)
						}
					} else {
						b := ui.ButtonBase(c.Key("modal-open-page:"+sc.ID)).Size(28, 28).Radius(radControl).Center().
							Cursor(ui.CursorPointer).Tooltip(tr("新页面打开")).Label(tr("新页面打开"))
						if b.Hovered() {
							b = b.Background(p.hover)
						}
						if b.Children(func() {
							ui.Icon(c, lucide.ExternalLink()).FontSize(14).TextColor(p.muted)
						}).Clicked() {
							a.homePreviewID = ""
							a.router.Push("/full/" + sc.ID)
						}
					}
					if toolbarIconBtn(c, "modal-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).Clicked() {
						a.homePreviewID = ""
						a.router.Push("/edit/" + sc.ID)
					}
					if toolbarIconBtn(c, "modal-close:"+sc.ID, "x", tr("关闭"), false, false).Clicked() {
						open = false
					}
				})
			})
			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)

			// Modal Scrollable Body
			bodyW := max(modalW-2*padX-2*compactPad(compact), 220)
			chartH := float32(340)
			if a.big && plot {
				chartH = clampF(maxH-260, 340, 520)
			}
			ui.Scroll(c.Key("modal-scroll:" + sc.ID)).Grow(1).Shrink(1).MinHeight(0).FillWidth().Background(p.canvas).Children(func() {
				ui.Column(c).FillWidth().Padding(16, padX, 20, padX).Gap(gapSection).Children(func() {
					a.fullViewBody(c, sc, meta, st, bodyW, chartH, compact)
				})
			})
		})
		a.handleFullViewChartKeys(panel, sc, st)
	})
	if !open {
		a.homePreviewID = ""
	}
}

func (a *app) barPreviewModal(c *ui.Context, p palette, open *bool, sc store.Script, modalW, maxH, padX float32, compact bool) {
	sp, th, snap, _ := a.barSnapshotForTheme(c, sc, a.barPreviewTheme)
	title := sp.Title
	if title == "" {
		title = a.scriptDisplayName(sc)
	}
	icName := barIconName(sp.Icon)
	pl := a.barPlacement(sc.ID)

	paperModal(c, open, min(modalW, 680), maxH, title, compact, func(_ ui.Element) {
		ui.Column(c).FillWidth().Shrink(1).MinHeight(0).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Padding(14, padX).Children(func() {
				ui.Icon(c, icon(icName)).FontSize(16).TextColor(p.accent).Shrink(0)
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(p.text).SingleLine().Ellipsis("…")
					if strings.TrimSpace(sp.Description) != "" {
						ui.Text(c, sp.Description).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
					}
				})
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
					a.barThemeSwitcher(c, p)
					a.refreshIconButton(c, "modal-bar-ref:"+sc.ID, sc.ID, tr("刷新数据"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
						a.refreshBar(sc.ID)
					})
					if !compact {
						openBtn := ui.ButtonBase(c.Key("modal-bar-page:" + sc.ID)).
							Height(28).Padding(0, 10).Radius(radControl).Gap(5).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
							Background(p.card).BorderWidth(1).BorderColor(p.border).
							Tooltip(tr("打开菜单管理")).Label(tr("打开菜单管理"))
						if isMac() {
							openBtn = macBevel(openBtn.Height(26).Radius(0).Background(macFace), false)
						} else if openBtn.Hovered() {
							openBtn = openBtn.Background(p.hover)
						}
						if openBtn.Children(func() {
							ui.Icon(c, lucide.ExternalLink()).FontSize(13).TextColor(p.text)
							ui.Text(c, tr("菜单管理")).FontSize(12).FontWeight(500).TextColor(p.text).NoWrap()
						}).Clicked() {
							a.homePreviewID = ""
							a.router.Push("/bar/" + sc.ID)
						}
					}
					if toolbarIconBtn(c, "modal-bar-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).Clicked() {
						a.homePreviewID = ""
						a.router.Push("/edit/" + sc.ID)
					}
					if toolbarIconBtn(c, "modal-bar-close:"+sc.ID, "x", tr("关闭"), false, false).Clicked() {
						*open = false
					}
				})
			})
			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)

			ui.Scroll(c.Key("modal-bar-scroll:" + sc.ID)).Grow(1).Shrink(1).MinHeight(0).FillWidth().Background(p.canvas).Children(func() {
				ui.Column(c).FillWidth().Padding(18, padX).Gap(14).AlignItems(ui.Center).Children(func() {
					panelW := clampF(modalW-2*padX-32, 260, 420)
					if snap.Panel != nil {
						renderBarPanelInteractive(c, snap, th, panelW, "", func(aid string) {
							a.invokeBarAction(sc.ID, aid)
						}, func(aid string, arg any) {
							a.invokeBarActionWithArg(sc.ID, aid, arg)
						})
					} else if snap.Error != "" {
						card(c).FillWidth().Padding(16).Children(func() {
							ui.Text(c, snap.Error).FontSize(fsSmall).TextColor(p.up)
						})
					}
					ui.Row(c).FillWidth().MaxWidth(420).AlignItems(ui.Center).Gap(10).Padding(10, 14).
						Radius(radControl + 2).Background(p.chip).Children(func() {
						ui.Text(c, tr("菜单栏显示")).FontSize(fsSmall).TextColor(p.text).Grow(1)
						enabled := pl.Enabled
						if sw(c, &enabled).Changed() {
							pl.Enabled = enabled
							if enabled && !pl.MenuBar && !pl.LeftSidebar && !pl.RightSidebar && !pl.BottomBar {
								pl.MenuBar = true
							}
							a.setBarPlacement(sc.ID, pl)
						}
					})
				})
			})
		})
	})
}

func (a *app) homeImportModal(c *ui.Context, compact bool) {
	if !a.homeImportOpen {
		return
	}
	p := pal(c)
	paperModal(c, &a.homeImportOpen, 560, 560, tr("导入组件"), compact, func(_ ui.Element) {
		ui.Column(c).FillWidth().Shrink(1).MinHeight(0).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Padding(16, 20).Children(func() {
				ui.Icon(c, icon("upload")).FontSize(16).TextColor(p.accent).Shrink(0)
				ui.Text(c, tr("导入脚本 / .bar")).FontSize(fsHeading).FontWeight(650).TextColor(p.text).Grow(1).MinWidth(0)
				if a.win != nil {
					if paperOutlineBtn(c, tr("选择 .bar 文件"), false).Clicked() {
						a.homeImportOpen = false
						a.openBarFileDialog()
					}
				}
				if toolbarIconBtn(c, "himp-close", "x", tr("关闭"), false, false).Clicked() {
					a.homeImportOpen = false
					a.homeImportErr = ""
				}
			})
			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)

			ui.Column(c).FillWidth().Padding(16, 20).Gap(10).Children(func() {
				hint(c, tr("粘贴脚本 JSON、ES 模块源码，或 .bar XML 组件定义："))
				textArea(c.Key("himp-area"), &a.homeImportText, "<bar ...>...</bar> / export function meta() ...", 9).
					Font("monospace").FontSize(fsSmall).Capitalize(ui.CapitalizeNone).Autocorrect(false)
				if a.homeImportErr != "" {
					ui.Text(c, a.homeImportErr).FontSize(fsSmall).TextColor(p.up)
				}
			})

			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(12, 20).Children(func() {
				ui.Spacer(c)
				if paperOutlineBtn(c, tr("取消"), false).Clicked() {
					a.homeImportOpen = false
					a.homeImportErr = ""
				}
				if paperOutlineBtn(c, tr("导入并打开"), true).Clicked() {
					if err := a.importText(a.homeImportText); err != nil {
						a.homeImportErr = err.Error()
					} else {
						a.homeImportErr = ""
						a.homeImportText = ""
						a.homeImportOpen = false
					}
				}
			})
		})
	})
}
