package main

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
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
					ui.Box().Style(s.Width(9), s.Height(9), s.Radius(0), s.Background(macBlack), s.NoShrink(true))
					ui.Text(appName()).Style(s.FontSize(fsCaption), s.FontWeight(s.Bold), s.TextColor(macBlack), s.NoWrap(true))
				} else {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2.5), s.Background(p.text), s.NoShrink(true))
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
	save := func(write func()) {
		_, source := a.stageLocation(a.draft)
		if !source && !a.draftDirty() {
			return
		}
		paperToolbarBtn(tr("保存"), true).OnClick(func() {
			write()
			if a.status == tr("已保存") {
				c.Toast(tr("已保存"))
			}
			a.bump()
		})
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
		if saved, ok := a.store.Script(a.draft.ID); ok && !a.draftDirty() && a.hasDataDetail(saved) {
			topBarSVGIconBtn("tb-data:"+saved.ID, lucideDatabase(), tr("数据详情"), false, false).OnClick(func() {
				a.openDataDetail(saved.ID)
			})
		}
		switch {
		case a.draft.IsTable():
			if saved, ok := a.store.Script(a.draft.ID); ok {
				a.detailEntryButton("tb-table-detail", saved)
			}
			a.editorTopBarDeleteBtn(p)
			if a.canDelete(a.draft) {
				ui.Box().Style(s.Width(1), s.Height(16), s.Background(p.hairline))
			}
			save(a.saveTable)
		case a.draft.IsBar():
			// Keep the detail entry visible even when the draft has unsaved edits:
			// /full/{id} reads the saved component from store while preserving local
			// draft edits in the editor when navigating back.
			if saved, ok := a.store.Script(a.draft.ID); ok {
				a.detailEntryButton("tb-bar-detail", saved)
			}
			toolbarIconBtn("tb-bar-ref:"+a.draft.ID, "refresh-cw", tr("刷新"), false, false).OnClick(func() {
				a.refreshBar(a.draft.ID)
				a.bump()
			})
			toolbarIconBtn("tb-bar-dup:"+a.draft.ID, "copy", tr("复制"), false, false).OnClick(func() {
				a.duplicateDraft()
				c.Toast(tr("已复制"))
				a.bump()
			})
			toolbarIconBtn("tb-bar-exp:"+a.draft.ID, "download", tr("导出"), false, a.panel == "export").OnClick(func() {
				if a.panel == "export" {
					a.panel = ""
				} else {
					a.panel, a.transferText, a.transferErr = "export", a.draft.Source, ""
				}
				a.bump()
			})
			if a.canRestoreBuiltin(a.draft) {
				toolbarIconBtn("tb-bar-restore:"+a.draft.ID, "rotate-ccw", tr("还原"), false, false).OnClick(func() {
					a.restoreDraft()
					if a.status == tr("已还原") || a.status == tr("已还原为内置版本") {
						c.Toast(tr("已还原"))
					}
					a.bump()
				})
			}
			a.editorTopBarDeleteBtn(p)
			ui.Box().Style(s.Width(1), s.Height(16), s.Background(p.hairline))
			save(a.saveDraft)
		default:
			decl, _, isDataOnly := a.scriptDataCap(a.draft)
			toolbarIconBtn("tb-run:"+a.draft.ID, "play", tr("运行"), false, false).OnClick(func() {
				if isDataOnly && decl != nil {
					compID := firstNonEmpty(strings.TrimSpace(decl.ID), a.draft.ID)
					opName := a.activeFabricOp(a.draft, decl)
					a.invokeFabricOpAsync(a.draft, compID, opName, true)
					return
				}
				a.invalidate(draftKey)
			})
			if !isDataOnly {
				if saved, ok := a.store.Script(a.draft.ID); ok {
					a.detailEntryButton("tb-script-detail", saved)
				}
			}
			toolbarIconBtn("tb-dup:"+a.draft.ID, "copy", tr("复制"), false, false).OnClick(func() {
				a.duplicateDraft()
				c.Toast(tr("已复制"))
				a.bump()
			})
			toolbarIconBtn("tb-exp:"+a.draft.ID, "download", tr("导出"), false, a.panel == "export").OnClick(func() {
				if a.panel == "export" {
					a.panel = ""
				} else {
					a.panel, a.transferText, a.transferErr = "export", exportScript(a.draft), ""
				}
				a.bump()
			})
			if a.originOf(a.draft) == store.OriginBuiltin {
				toolbarIconBtn("tb-restore:"+a.draft.ID, "rotate-ccw", tr("还原"), false, false).OnClick(func() {
					a.restoreDraft()
					if a.status == tr("已还原") || a.status == tr("已还原为内置版本") {
						c.Toast(tr("已还原"))
					}
					a.bump()
				})
			}
			if !isDataOnly {
				a.topBarResetBtn(p, a.draft)
			}
			a.editorTopBarDeleteBtn(p)
			ui.Box().Style(s.Width(1), s.Height(16), s.Background(p.hairline))
			save(a.saveDraft)
		}
	})
}

func (a *app) editorTopBarDeleteBtn(p palette) {
	if !a.canDelete(a.draft) {
		return
	}
	toolbarIconBtn("tb-del:"+a.draft.ID, "trash-2", tr("删除"), true, false).OnClick(func() {
		a.askDelete(a.draft)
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
