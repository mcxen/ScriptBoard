package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// homeOverlays renders floating Home interactions (the centered large preview modal,
// view editor modal, import modal, and edit-mode floating pill) at window scope so
// they never push the dashboard grid down.
func (a *app) homeOverlays(compact bool) {
	if a.editing && a.router.Path() == "/" && !a.viewEdit.open && a.homePreviewID == "" && !a.homeImportOpen {
		a.homeEditFloatingBar(compact)
	}
	a.homePreviewModal(compact)
	a.homeViewEditorModal(compact)
	a.homeImportModal(compact)
}

func (a *app) homeEditFloatingBar(compact bool) {
	c := ui.Current()
	p := pal()
	ui.Overlay(func() {
		wrapAttrs := []s.Attr{s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(16), s.Align(s.Center)}
		if compact {
			safeBottom := c.SafeArea().Peek().Bottom
			bottomOffset := float32(16)
			if safeBottom <= 120 {
				bottomOffset = max(68, 66+safeBottom)
			}
			wrapAttrs = append(wrapAttrs, s.Bottom(bottomOffset), s.Padding(0, 12))
		} else {
			leftDockW, rightDockW, bottomDockH := a.dockInsets()
			wrapAttrs = append(wrapAttrs, s.Left(a.sidebarW()+leftDockW), s.Right(rightDockW), s.Bottom(16+bottomDockH))
		}
		ui.Column().Style(wrapAttrs...).PassThrough(true).Children(func() {
			var pill ui.Element
			if isMac() {
				pill = macBevel(ui.Row().Style(s.MaxWidth(s.Percent(100)), s.Padding(6, 12), s.Gap(10), s.Align(s.Center), s.Background(macPanel), s.Radius(0)), false)
			} else {
				sh := s.RGBA(28, 25, 23, 0.14)
				if p.dark {
					sh = s.RGBA(0, 0, 0, 0.44)
				}
				pill = ui.Row().Style(
					s.MaxWidth(s.Percent(100)), s.Padding(6, 8, 6, 14), s.Gap(10),
					s.Align(s.Center), s.Radius(99), s.Background(elevatedBG(p)),
					s.BorderWidth(1), s.BorderColor(p.border),
					s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Color: sh}),
				)
			}
			pill.Children(func() {
				msg := fmt.Sprintf(tr("拖动换位置，拖右下角调大小，按「%s」预设记住"), sizePresetLabel(a.cardSize))
				if compact {
					msg = fmt.Sprintf(tr("拖动换位置，按「%s」预设记住"), sizePresetLabel(a.cardSize))
				}
				ui.Text(msg).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				paperToolbarBtn(tr("完成"), true).Key("home-edit-done").Style(s.NoShrink(true)).OnClick(func() {
					a.editing = false
					a.rz = nil
					a.bump()
				})
			})
		})
	})
}

func (a *app) homePreviewModal(compact bool) {
	if a.homePreviewID == "" {
		return
	}
	sc, ok := a.store.Script(a.homePreviewID)
	if !ok {
		a.homePreviewID = ""
		return
	}
	p := pal()
	open := true
	closeModal := func() {
		open = false
		a.homePreviewID = ""
		a.bump()
	}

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
		a.barPreviewModal(p, &open, closeModal, sc, modalW, maxH, padX, compact)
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

	paperModal(&open, closeModal, modalW, maxH, title, compact, func(panel ui.Element) {
		ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			// Modal Header
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(14, padX)).Children(func() {
				ui.Icon(icon(icName)).Style(s.FontSize(16), s.TextColor(p.accent), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(title).Style(s.FontSize(15), s.FontWeight(650), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
					if sub != "" {
						ui.Text(sub).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
					}
				})
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
					a.previewDataButton(sc)
					if !cal && !compact && plot && viewMode == 0 {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text(tr("大图")).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Cursor(s.CursorPointer)).OnClick(func() {
								a.big = !a.big
								a.bump()
							})
							sw(&a.big, a.bump)
						})
					}
					if !cal {
						if isMac() {
							toolbarIconBtn("modal-ref:"+sc.ID, "refresh-cw", tr("刷新数据"), false, false).OnClick(func() {
								a.refreshScript(sc)
							})
						} else {
							a.refreshIconButton("modal-ref:"+sc.ID, sc.ID, tr("刷新数据"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
								a.refreshScript(sc)
							})
						}
					}
					if a.detailAvailable(sc) {
						if !compact {
							openBtn := ui.ButtonBase().Key("modal-open-page:" + sc.ID).
								Tooltip(tr("新页面打开")).Label(tr("新页面打开"))
							if isMac() {
								openBtn = macBevel(openBtn.Style(
									s.Height(26), s.Padding(0, 10), s.Radius(0), s.Gap(5),
									s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
									s.Background(macFace),
								), false)
							} else {
								openBtn = openBtn.Style(
									s.Height(28), s.Padding(0, 10), s.Radius(radControl), s.Gap(5),
									s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
									s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border),
									s.Hover(s.Background(p.hover)),
								)
							}
							openBtn.Children(func() {
								ui.Icon(lucideExternalLink()).Style(s.FontSize(13), s.TextColor(p.text))
								ui.Text(tr("新页面打开")).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(p.text), s.NoWrap(true))
							}).OnClick(func() {
								a.homePreviewID = ""
								a.bump()
								a.router.Push("/full/" + sc.ID)
							})
						} else {
							ui.ButtonBase().Key("modal-open-page:"+sc.ID).
								Style(
									s.Width(28), s.Height(28), s.Radius(radControl),
									s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
									s.Hover(s.Background(p.hover)),
								).
								Tooltip(tr("新页面打开")).Label(tr("新页面打开")).
								Children(func() {
									ui.Icon(lucideExternalLink()).Style(s.FontSize(14), s.TextColor(p.muted))
								}).OnClick(func() {
								a.homePreviewID = ""
								a.bump()
								a.router.Push("/full/" + sc.ID)
							})
						}
					}
					toolbarIconBtn("modal-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).OnClick(func() {
						a.homePreviewID = ""
						a.bump()
						a.router.Push("/edit/" + sc.ID)
					})
					toolbarIconBtn("modal-close:"+sc.ID, "x", tr("关闭"), false, false).OnClick(closeModal)
				})
			})
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))

			// Modal Scrollable Body
			bodyW := max(modalW-2*padX-2*compactPad(compact), 220)
			chartH := float32(340)
			if a.big && plot {
				chartH = clampF(maxH-260, 340, 520)
			}
			ui.ScrollView().Key("modal-scroll:"+sc.ID).TrackScroll(a.scrollState("modal:full:"+sc.ID)).Style(s.Grow(1), s.Shrink(1), s.MinHeight(0), s.Width(s.Fill), s.Background(p.canvas)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16, padX, 20, padX), s.Gap(gapSection)).Children(func() {
					a.fullViewBodySized(sc, meta, st, bodyW, maxH, chartH, compact, true)
				})
			})
		})
		a.handleFullViewChartKeys(panel, sc, st)
	})
}

func (a *app) barPreviewModal(p palette, open *bool, closeModal func(), sc store.Script, modalW, maxH, padX float32, compact bool) {
	sp, _ := a.barSpecOf(sc)
	title := sp.Title
	if title == "" {
		title = a.scriptDisplayName(sc)
	}
	icName := barIconName(sp.Icon)

	paperModal(open, closeModal, min(modalW, 680), maxH, title, compact, func(_ ui.Element) {
		ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(14, padX)).Children(func() {
				ui.Icon(icon(icName)).Style(s.FontSize(16), s.TextColor(p.accent), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(title).Style(s.FontSize(15), s.FontWeight(650), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
					if strings.TrimSpace(sp.Description) != "" {
						ui.Text(sp.Description).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
					}
				})
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
					if !compact {
						a.barThemeSwitcher(p)
					}
					a.previewDataButton(sc)
					a.refreshIconButton("modal-bar-ref:"+sc.ID, sc.ID, tr("刷新数据"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
						a.refreshBar(sc.ID)
					})
					if ok, iconName, label, _, tip := a.detailEntryMeta(sc); ok {
						if !compact {
							paperToolbarIconBtn("modal-bar-full:"+sc.ID, iconName, label, tip).OnClick(func() {
								a.homePreviewID = ""
								a.router.Push("/full/" + sc.ID)
								a.bump()
							})
						} else {
							toolbarIconBtn("modal-bar-full:"+sc.ID, iconName, tip, false, false).OnClick(func() {
								a.homePreviewID = ""
								a.router.Push("/full/" + sc.ID)
								a.bump()
							})
						}
					}
					if !compact && a.componentSurfaceReason(sc, "panel") == "" {
						openBtn := ui.ButtonBase().Key("modal-bar-page:" + sc.ID).
							Tooltip(tr("配置面板")).Label(tr("配置面板"))
						if isMac() {
							openBtn = macBevel(openBtn.Style(
								s.Height(26), s.Padding(0, 10), s.Radius(0), s.Gap(5),
								s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
								s.Background(macFace),
							), false)
						} else {
							openBtn = openBtn.Style(
								s.Height(28), s.Padding(0, 10), s.Radius(radControl), s.Gap(5),
								s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
								s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border),
								s.Hover(s.Background(p.hover)),
							)
						}
						openBtn.Children(func() {
							ui.Icon(lucideExternalLink()).Style(s.FontSize(13), s.TextColor(p.text))
							ui.Text(tr("配置面板")).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(p.text), s.NoWrap(true))
						}).OnClick(func() {
							a.homePreviewID = ""
							a.bump()
							a.router.Push(componentEditorURL(sc.ID, "panel"))
						})
					}
					toolbarIconBtn("modal-bar-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).OnClick(func() {
						a.homePreviewID = ""
						a.bump()
						a.router.Push("/edit/" + sc.ID)
					})
					toolbarIconBtn("modal-bar-close:"+sc.ID, "x", tr("关闭"), false, false).OnClick(closeModal)
				})
			})
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))

			ui.ScrollView().Key("modal-bar-scroll:"+sc.ID).TrackScroll(a.scrollState("modal:bar:"+sc.ID)).Style(s.Grow(1), s.Shrink(1), s.MinHeight(0), s.Width(s.Fill), s.Background(p.canvas)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, padX), s.Gap(14), s.Align(s.Center)).Children(func() {
					if compact {
						a.barThemeSwitcher(p)
					}
					panelW := clampF(modalW-2*padX-32, 260, 420)
					ui.Dynamic(func() {
						a.trackBarComponentUI(sc.ID)
						if !a.barPlacement(sc.ID).Enabled {
							a.pausedBarView(sc)
							return
						}
						_, th, snap, _ := a.barSnapshotForTheme(sc, a.barPreviewTheme)
						a.barRenderPanel(snap, th, panelW, sp.Material, "barui:"+sc.ID+":modal", a.barInsts[sc.ID])
					})
					if !isMobile() {
						ui.Row().Style(s.Width(s.Fill), s.MaxWidth(420), s.Align(s.Center), s.Gap(10), s.Padding(10, 14), s.Radius(radControl+2), s.Background(p.chip)).Children(func() {
							ui.Text(tr("菜单栏显示")).Style(s.FontSize(fsSmall), s.TextColor(p.text), s.Grow(1))
							enabled := a.componentInMenuBar(sc)
							sw(&enabled, func() {
								a.setComponentInMenuBar(sc, enabled)
							})
						})
					}
				})
			})
		})
	})
}

func (a *app) homeImportModal(compact bool) {
	if !a.homeImportOpen {
		return
	}
	p := pal()
	paperModal(&a.homeImportOpen, func() {
		a.homeImportErr = ""
		a.bump()
	}, 560, 560, tr("导入组件"), compact, func(_ ui.Element) {
		ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(16, 20)).Children(func() {
				ui.Icon(icon("upload")).Style(s.FontSize(16), s.TextColor(p.accent), s.NoShrink(true))
				ui.Text(tr("导入脚本 / .bar")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text), s.Grow(1), s.MinWidth(0))
				if a.win != nil {
					paperOutlineBtn(tr("选择 .bar 文件"), false).OnClick(func() {
						a.homeImportOpen = false
						a.bump()
						a.openBarFileDialog()
					})
				}
				toolbarIconBtn("himp-close", "x", tr("关闭"), false, false).OnClick(func() {
					a.homeImportOpen = false
					a.homeImportErr = ""
					a.bump()
				})
			})
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))

			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Shrink(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16, 20), s.Gap(10)).Children(func() {
					hint(tr("粘贴脚本 JSON、ES 模块源码，或 .bar XML 组件定义："))
					textArea(&a.homeImportText, "<bar ...>...</bar> / export function meta() ...", 9).
						Capitalize(ui.CapitalizeNone).Autocorrect(false).
						Key("home-import-text").
						Style(s.Font("monospace"), s.FontSize(fsSmall))
					if a.homeImportErr != "" {
						ui.Text(a.homeImportErr).Style(s.FontSize(fsSmall), s.TextColor(p.up))
					}
				})
			})

			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(12, 20)).Children(func() {
				ui.Spacer()
				paperOutlineBtn(tr("取消"), false).OnClick(func() {
					a.homeImportOpen = false
					a.homeImportErr = ""
					a.bump()
				})
				paperOutlineBtn(tr("导入并打开"), true).OnClick(func() {
					if err := a.importText(a.homeImportText); err != nil {
						a.homeImportErr = err.Error()
					} else {
						a.homeImportErr = ""
						a.homeImportText = ""
						a.homeImportOpen = false
					}
					a.bump()
				})
			})
		})
	})
}
