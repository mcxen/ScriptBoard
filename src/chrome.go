package main

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/sba"
)

// The window's title row. On macOS the window keeps its traffic lights, inset
// into the row; on Windows and Linux the system buttons are hidden and the page
// draws minimize, maximize and close at the top right of the row.

const (
	// titleRow is the height of the fused title/tool row at the top of the window.
	titleRow = 44
	// trafficInset is the room the macOS traffic lights take on the left.
	trafficInset = 78
	// captionWidth is the width of one Windows caption button.
	captionWidth = 46
)

// ownControls is true where the page draws the window's buttons itself.
var ownControls = runtime.GOOS != "darwin" && runtime.GOOS != "android" && runtime.GOOS != "ios"

func hasWindowControls() bool { return ownControls && !isMobile() }
func hasTrafficInset() bool   { return !ownControls && !isMobile() }

// framedOptions adapts the main window's options to the platform: the title
// bar is hidden, and on macOS the traffic lights sit in the title row.
func framedOptions(o mygo.WindowOptions) mygo.WindowOptions {
	if isMobile() {
		return o
	}
	if ownControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = titleRow
	o.TrafficLightPosition = &mygo.Point{X: 14, Y: titleRow/2 - 7}
	return o
}

// titleBar draws the title row across the top of the window and fills it with
// body.
func titleBar(a *app, body func()) { titleBarIn(a, a.win, body) }

// titleBarIn is titleBar for the window w: its buttons act on that window.
func titleBarIn(a *app, w *mygo.Window, body func()) {
	bar := ui.Row().Style(s.Height(titleRow), s.Align(s.Center)).DragWindow()
	bar = skinTitleBar(bar)
	bar.Children(func() {
		if hasTrafficInset() {
			ui.Box().Style(s.Width(trafficInset), s.NoShrink(true))
		}
		body()
		ui.Spacer()
		if hasWindowControls() {
			a.windowButtons(w)
		}
	})
}

// desktopTopBar renders the fused Paper & Ink top bar across the main window.
func desktopTopBar(a *app, p palette, path string) {
	if !a.set.SidebarCollapsed {
		ui.Row().Style(s.Height(titleRow), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			sideAttrs := []s.Attr{
				s.Width(sidebarWidth), s.Height(titleRow),
				s.Background(p.sidebar), s.BorderColor(p.hairline),
				s.Align(s.Center), s.Gap(8), s.BorderWidth(0, 1, 0, 0),
			}
			if isMac() {
				sideAttrs = append(sideAttrs,
					s.Background(macSidebarBG),
					s.BorderWidth(0, 1, 1, 0),
					s.BorderColor(macBlack),
					s.Shadow(s.BoxShadow{X: 0, Y: 1, Inset: true, Color: macWhite}),
				)
			}
			if hasTrafficInset() {
				sideAttrs = append(sideAttrs, s.Padding(0, 10, 0, 0))
			} else {
				sideAttrs = append(sideAttrs, s.Padding(0, 10, 0, 14))
			}
			sideBarTop := ui.Row().Style(sideAttrs...).DragWindow()
			sideBarTop.Children(func() {
				if hasTrafficInset() {
					ui.Box().Style(s.Width(trafficInset), s.NoShrink(true))
				}
				if isMac() {
					brandMark(14, macBlack)
					ui.Text(appName()).Style(s.FontSize(fsCaption), s.FontWeight(s.Bold), s.TextColor(macBlack), s.NoWrap(true))
				} else {
					brandMark(15, p.text)
					ui.Text(appName()).Style(s.FontSize(13.5), s.FontWeight(650), s.LetterSpacing(-0.3), s.TextColor(p.text), s.NoWrap(true))
				}
				ui.Spacer()
				sidebarToggle("panel-left", tr("收起侧栏")).OnClick(func() {
					a.toggleSidebar()
				})
			})

			mainTop := ui.Row().Style(
				s.Grow(1), s.MinWidth(0), s.Height(titleRow),
				s.Background(p.canvas), s.BorderColor(p.hairline),
				s.Padding(0, 14, 0, 16), s.Gap(10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0),
			).DragWindow()
			if isMac() {
				mainTop = macChromeFill(mainTop)
			}
			mainTop.Children(func() {
				a.topBarMainContent(p, path)
				if hasWindowControls() {
					a.windowButtons(a.win)
				}
			})
		})
		return
	}

	barAttrs := []s.Attr{
		s.Width(s.Fill), s.Height(titleRow),
		s.Background(p.canvas), s.BorderColor(p.hairline),
		s.Align(s.Center), s.Gap(10), s.BorderWidth(0, 0, 1, 0),
	}
	if hasTrafficInset() {
		barAttrs = append(barAttrs, s.Padding(0, 14, 0, 0))
	} else {
		barAttrs = append(barAttrs, s.Padding(0, 14, 0, 10))
	}
	bar := ui.Row().Style(barAttrs...).DragWindow()
	if isMac() {
		bar = macChromeFill(bar)
	}
	bar.Children(func() {
		if hasTrafficInset() {
			ui.Box().Style(s.Width(trafficInset), s.NoShrink(true))
		}
		sidebarToggle("panel-left", tr("展开侧栏")).OnClick(func() {
			a.toggleSidebar()
		})
		ui.Box().Style(s.Width(1), s.Height(16), s.Background(p.hairline), s.NoShrink(true))
		a.topBarMainContent(p, path)
		if hasWindowControls() {
			a.windowButtons(a.win)
		}
	})
}

func toolbarIconBtn(key, iconName, tip string, danger, active bool) ui.Element {
	p := pal()
	if isMac() {
		fg := macBlack
		attrs := []s.Attr{
			s.Width(26), s.Height(26), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		}
		if active {
			attrs = append(attrs, s.Background(macAccent), s.BorderWidth(1), s.BorderColor(macBlack))
			fg = macWhite
		} else {
			attrs = append(attrs, s.Background(macFace), s.Hover(s.Background(macWhite)))
		}
		button := ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip)
		if !active {
			button = macBevel(button, false)
		}
		return button.Children(func() {
			buttonIcon(button, iconName, 13, fg)
		})
	}
	fg := p.muted
	attrs := []s.Attr{
		s.Width(28), s.Height(28), s.Radius(radControl),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	}
	if active {
		attrs = append(attrs, s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.accent))
		fg = p.accent
	} else if danger {
		attrs = append(attrs, s.Hover(s.Of(s.Background(p.up.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(p.up.Alpha(0.28)))))
	} else {
		attrs = append(attrs, s.Hover(s.Of(s.Background(p.hover), s.BorderWidth(1), s.BorderColor(p.hairline))))
	}
	button := ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip)
	return button.Children(func() {
		buttonIcon(button, iconName, 14, fg)
	})
}

func (a *app) editorTopBarActions(p palette) {
	c := ui.Current()
	sc := a.draft
	saved, exists := a.store.Script(sc.ID)
	_, source := a.stageLocation(sc)
	dirty := a.draftDirty()
	decl, _, pure := a.scriptDataCap(sc)
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(5)).Children(func() {
		if !a.editorModeBelowTitle(c.Size().Get().Width) {
			a.editorModeBar(sc)
			topBarDivider(p)
		}
		if !sc.IsTable() {
			if pure || source || dirty {
				toolbarIconBtn("tb-run:"+sc.ID, "play", tr("运行"), false, false).Tooltip(tr("运行 (⌘/Ctrl+Enter)")).OnClick(func() {
					if pure && decl != nil {
						compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
						a.invokeFabricOpAsync(a.draft, compID, a.activeFabricOp(a.draft, decl), true)
						return
					}
					if source {
						a.selectStageMode(false)
					}
					if a.draftHasLocalEdits() {
						a.closeBarDraftInst()
						a.invalidate(draftKey)
					} else {
						a.refreshScript(sc)
					}
				})
			} else if exists {
				a.topBarRefreshControl(p, "tb-refresh:"+sc.ID, sc.ID, tr("刷新"), func() { a.refreshScript(saved) })
			}
		}
		if exists {
			if !dirty && a.hasDataDetail(saved) {
				topBarSVGIconBtn("tb-data:"+sc.ID, lucideDatabase(), tr("数据详情"), false, false).OnClick(func() {
					a.openDataDetail(saved.ID)
				})
			}
			a.detailEntryButton("tb-detail", saved)
			if a.confirmReset == saved.ID {
				a.topBarResetBtn(p, saved)
			}
		}
		if exists || !sc.IsTable() {
			open := ui.NewSignal(false)
			trigger := toolbarIconBtn("tb-more:"+sc.ID, "more-horizontal", tr("更多操作"), false, false)
			trigger.OnClick(func() { open.Set(!open.Peek()) })
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				paperPopoverPanel(p, panel, 224).Children(func() {
					item := func(iconName, label string, danger bool, run func()) {
						paperMenuRow(iconName, nil, label, false, danger).OnClick(func() {
							open.Set(false)
							run()
							a.bump()
						})
					}
					if exists && dirty && !isPluginScript(sc.ID) {
						item("undo-2", tr("放弃修改"), false, func() {
							a.requestRevertDraft()
						})
					}
					item("copy", tr("复制组件"), false, func() {
						a.duplicateDraft()
						if a.draft.ID != sc.ID {
							c.Toast(tr("已复制"))
						}
					})
					if sba.IsModule(sc.Source) {
						item("package", componentExportLabel(sc), false, func() { a.exportComponent(a.draft) })
					} else if !sc.IsTable() {
						item("download", tr("导出源码"), false, func() {
							text := a.draft.Source
							if !sc.IsBar() {
								text = exportScript(a.draft)
							}
							a.panel, a.transferText, a.transferErr = "export", text, ""
						})
					}
					if exists && saved.SBAPackage != "" && !isMobile() {
						item("package", tr("导出安装时的原包 (.sba)"), false, func() { a.exportInstalledSBA(saved, false) })
					}
					if exists && !sc.IsTable() && !sc.IsBar() && !pure {
						item("eraser", tr("重置数据"), false, func() { a.clickReset(saved) })
					}
					if a.canRestoreBuiltin(sc) {
						item("rotate-ccw", tr("还原内置版本"), false, a.restoreDraft)
					}
					if exists && a.canDelete(saved) {
						paperMenuDivider(p)
						item("trash-2", tr("删除"), true, func() { a.askDelete(saved) })
					}
				})
			})
		}
		if (source || dirty) && !isPluginScript(sc.ID) {
			if dirty && c.Size().Get().Width >= 900 {
				chip(tr("未保存"), p.warn, p.warn.Alpha(0.14))
			}
			if exists && dirty {
				toolbarIconBtn("tb-revert:"+sc.ID, "undo-2", tr("放弃修改"), false, false).OnClick(func() {
					a.requestRevertDraft()
				})
			}
			paperToolbarBtn(tr("保存"), true).Key("tb-save:" + sc.ID).Tooltip(tr("保存 (⌘/Ctrl+S)")).OnClick(func() {
				a.saveActiveDraft(c)
				a.bump()
			})
		}
	})
}

func paperToolbarBtn(text string, solidInk bool) ui.Element {
	if isMac() {
		return macButton(text, solidInk)
	}
	p := pal()
	attrs := []s.Attr{
		s.Height(28), s.Padding(0, 11), s.Radius(radControl),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	}
	fg, weight := p.text, s.Weight(500)
	if solidInk {
		fg, weight = p.card, s.Weight(600)
		attrs = append(attrs, s.Background(p.text), s.Hover(s.Background(p.text.Alpha(0.88))))
	} else {
		attrs = append(attrs, s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Hover(s.Background(p.hover)))
	}
	return ui.ButtonBase().Style(attrs...).Label(text).Children(func() {
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(weight), s.TextColor(fg), s.NoWrap(true))
	})
}

func paperToolbarIconBtn(key, iconName, text, tip string) ui.Element {
	if isMac() {
		b := macBevel(ui.ButtonBase().Key(key).Style(
			s.Height(26), s.Padding(0, 9), s.Gap(5), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true),
			s.Background(macFace), s.Hover(s.Background(macWhite)),
		).Tooltip(tip).Label(text), false)
		return b.Children(func() {
			buttonIcon(b, iconName, 12, macBlack)
			ui.Text(text).Style(s.FontSize(fsCaption), s.TextColor(macBlack), s.NoWrap(true))
		})
	}
	p := pal()
	b := ui.ButtonBase().Key(key).Style(
		s.Height(28), s.Padding(0, 10), s.Gap(5), s.Radius(radControl),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border),
		s.Hover(s.Background(p.hover)),
	).Tooltip(tip).Label(text)
	return b.Children(func() {
		buttonIcon(b, iconName, 13, p.muted)
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(p.text), s.NoWrap(true))
	})
}

// windowButtons are the minimize, maximize and close buttons of Windows and
// Linux. Close turns red on hover, as the system's does.
func (a *app) windowButtons(w *mygo.Window) {
	p := pal()
	ui.Row().Style(s.NoShrink(true), s.Height(titleRow)).Children(func() {
		captionButton("minus", p.text, p.hover, false).OnClick(func() {
			if w != nil {
				w.Minimize()
			}
		})
		maxIcon := "square"
		if w != nil && w.IsMaximized() {
			maxIcon = "copy"
		}
		captionButton(maxIcon, p.text, p.hover, false).OnClick(func() {
			if w != nil {
				if w.IsMaximized() {
					w.Restore()
				} else {
					w.Maximize()
				}
			}
		})
		captionButton("x", p.text, s.Hex("#E81123"), true).OnClick(func() {
			if w != nil {
				w.Close()
			}
		})
	})
}

// captionButton is one caption button: an icon on a square that fills on hover.
func captionButton(name string, fg, hover s.Color, closeKind bool) ui.Element {
	attrs := []s.Attr{
		s.Width(captionWidth), s.Height(titleRow),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(hover)),
	}
	return ui.ButtonBase().Style(attrs...).Children(func() {
		iconAttrs := []s.Attr{s.FontSize(16), s.TextColor(fg)}
		if closeKind {
			iconAttrs = append(iconAttrs, s.GroupHover(s.TextColor(s.Hex("#FFFFFF"))))
		}
		ui.Icon(icon(name)).Style(iconAttrs...)
	}).Group()
}
