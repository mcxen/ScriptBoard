package main

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

// The window's title row, as notes and Kero draw it. On macOS the window keeps
// its traffic lights, inset into the row; on Windows and Linux the system
// buttons are hidden and the page draws minimize, maximize and close at the top
// right of the row. The row drags the window everywhere. Every skin uses the
// same height, so the lights stay where the window put them when a skin changes.

const (
	// titleRow is the height of the fused title/tool row at the top of the window.
	titleRow = 44
	// trafficInset is the room the macOS traffic lights take on the left.
	trafficInset = 78
	// captionWidth is the width of one Windows caption button.
	captionWidth = 46
)

// ownControls is true where the page draws the window's buttons itself.
var ownControls = runtime.GOOS != "darwin"

// framedOptions adapts the main window's options to the platform: the title
// bar is hidden, and on macOS the traffic lights sit in the title row.
func framedOptions(o mygo.WindowOptions) mygo.WindowOptions {
	if ownControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = titleRow
	// The lights are about 16 high and MyGo raises them by 1: their center
	// lands on the row's middle.
	o.TrafficLightPosition = &mygo.Point{X: 14, Y: titleRow/2 - 7}
	return o
}

// titleBar draws the title row across the top of the window and fills it with
// body. The row keeps clear of the macOS lights and, on Windows and Linux, ends
// in the window's own buttons.
func titleBar(c *ui.Context, a *app, body func()) { titleBarIn(c, a, a.win, body) }

// titleBarIn is titleBar for the window w: its buttons act on that window, so
// the settings window's close does not close the main one.
func titleBarIn(c *ui.Context, a *app, w *mygo.Window, body func()) {
	bar := ui.Row(c).Height(titleRow).AlignItems(ui.Center).DragWindow()
	bar = skinTitleBar(c, bar)
	bar.Children(func() {
		if !ownControls {
			ui.Box(c).Width(trafficInset).Shrink(0)
		}
		body()
		ui.Spacer(c)
		if ownControls {
			a.windowButtons(c, w)
		}
	})
}

// desktopTopBar renders the fused Paper & Ink top bar across the main window:
// on desktop it merges the app wordmark + sidebar toggle beside the macOS
// traffic lights (when expanded) with active Home view tabs, S/M/L preset
// switcher, scale pill, refresh, and edit-layout controls on the right.
func desktopTopBar(c *ui.Context, a *app, p palette, path string) {
	if !a.set.SidebarCollapsed {
		ui.Row(c).Height(titleRow).FillWidth().AlignItems(ui.Center).Children(func() {
			sideBarTop := ui.Row(c).
				Width(sidebarWidth).
				Height(titleRow).
				Background(p.sidebar).
				BorderWidth(0, 1, 0, 0).
				BorderColor(p.hairline).
				AlignItems(ui.Center).
				Gap(8).
				DragWindow()
			if isMac() {
				sideBarTop = sideBarTop.
					Background(macSidebarBG).
					BorderWidth(0, 1, 1, 0).
					BorderColor(macBlack).
					InsetShadow(0, 1, 0, 0, macWhite)
			}
			if !ownControls {
				sideBarTop = sideBarTop.Padding(0, 10, 0, 0)
			} else {
				sideBarTop = sideBarTop.Padding(0, 10, 0, 14)
			}
			sideBarTop.Children(func() {
				if !ownControls {
					ui.Box(c).Width(trafficInset).Shrink(0)
				}
				if isMac() {
					ui.Box(c).Size(9, 9).Radius(0).Background(macBlack).Shrink(0)
					ui.Text(c, appName()).FontSize(fsCaption).Bold().TextColor(macBlack).NoWrap()
				} else {
					ui.Box(c).Size(8, 8).Radius(2.5).Background(p.text).Shrink(0)
					ui.Text(c, appName()).FontSize(13.5).FontWeight(650).LetterSpacing(-0.3).TextColor(p.text).NoWrap()
				}
				ui.Spacer(c)
				if sidebarToggle(c, "panel-left", tr("收起侧栏")).Clicked() {
					a.toggleSidebar()
				}
			})

			mainTop := ui.Row(c).
				Grow(1).
				MinWidth(0).
				Height(titleRow).
				Background(p.canvas).
				BorderWidth(0, 0, 1, 0).
				BorderColor(p.hairline).
				Padding(0, 14, 0, 16).
				Gap(10).
				AlignItems(ui.Center).
				DragWindow()
			if isMac() {
				mainTop = macChromeFill(mainTop)
			}
			mainTop.Children(func() {
				a.topBarMainContent(c, p, path)
				if ownControls {
					a.windowButtons(c, a.win)
				}
			})
		})
		return
	}

	bar := ui.Row(c).
		FillWidth().
		Height(titleRow).
		Background(p.canvas).
		BorderWidth(0, 0, 1, 0).
		BorderColor(p.hairline).
		AlignItems(ui.Center).
		Gap(10).
		DragWindow()
	if isMac() {
		bar = macChromeFill(bar)
	}
	if !ownControls {
		bar = bar.Padding(0, 14, 0, 0)
	} else {
		bar = bar.Padding(0, 14, 0, 10)
	}
	bar.Children(func() {
		if !ownControls {
			ui.Box(c).Width(trafficInset).Shrink(0)
		}
		if sidebarToggle(c, "panel-left", tr("展开侧栏")).Clicked() {
			a.toggleSidebar()
		}
		ui.Box(c).Width(1).Height(16).Background(p.hairline).Shrink(0)
		a.topBarMainContent(c, p, path)
		if ownControls {
			a.windowButtons(c, a.win)
		}
	})
}

func toolbarIconBtn(c *ui.Context, key, iconName, tip string, danger, active bool) ui.Element {
	p := pal(c)
	if isMac() {
		b := ui.ButtonBase(c.Key(key)).
			Size(26, 26).
			Radius(0).
			Center().
			Cursor(ui.CursorPointer).
			Tooltip(tip).
			Label(tip)
		fg := macBlack
		if active {
			b = b.Background(macAccent).BorderWidth(1).BorderColor(macBlack)
			fg = macWhite
		} else {
			bg := macFace
			if b.Hovered() {
				bg = macWhite
				if danger {
					fg = p.up
				}
			}
			b = macBevel(b.Background(bg), false)
		}
		return b.Children(func() {
			ui.Icon(c, icon(iconName)).FontSize(13).TextColor(fg)
		})
	}
	b := ui.ButtonBase(c.Key(key)).
		Size(28, 28).
		Radius(radControl).
		Center().
		Cursor(ui.CursorPointer).
		Tooltip(tip).
		Label(tip)
	fg := p.muted
	if active {
		b = b.Background(p.card).BorderWidth(1).BorderColor(p.accent)
		fg = p.accent
	} else if b.Hovered() {
		if danger {
			b = b.Background(p.up.Alpha(0.12)).BorderWidth(1).BorderColor(p.up.Alpha(0.28))
			fg = p.up
		} else {
			b = b.Background(p.hover).BorderWidth(1).BorderColor(p.hairline)
			fg = p.text
		}
	} else if danger {
		fg = p.muted
	}
	return b.Children(func() {
		ui.Icon(c, icon(iconName)).FontSize(14).TextColor(fg)
	})
}

func (a *app) editorTopBarActions(c *ui.Context, p palette) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
		switch {
		case a.draft.IsTable():
			a.editorTopBarDeleteBtn(c, p)
			if a.canDelete(a.draft) {
				ui.Box(c).Width(1).Height(16).Background(p.hairline)
			}
			if paperToolbarBtn(c, tr("保存"), true).Clicked() {
				a.saveTable()
				if a.status == tr("已保存") {
					c.Toast(tr("已保存"))
				}
			}
		case a.draft.IsBar():
			if toolbarIconBtn(c, "tb-bar-ref:"+a.draft.ID, "refresh-cw", tr("刷新"), false, false).Clicked() {
				a.refreshBar(a.draft.ID)
			}
			if toolbarIconBtn(c, "tb-bar-dup:"+a.draft.ID, "copy", tr("复制"), false, false).Clicked() {
				a.duplicateDraft()
				c.Toast(tr("已复制"))
			}
			if toolbarIconBtn(c, "tb-bar-exp:"+a.draft.ID, "download", tr("导出"), false, a.panel == "export").Clicked() {
				if a.panel == "export" {
					a.panel = ""
				} else {
					a.panel, a.transferText, a.transferErr = "export", a.draft.Source, ""
				}
			}
			a.editorTopBarDeleteBtn(c, p)
			ui.Box(c).Width(1).Height(16).Background(p.hairline)
			if paperToolbarBtn(c, tr("保存"), true).Clicked() {
				a.saveDraft()
				if a.status == tr("已保存") {
					c.Toast(tr("已保存"))
				}
			}
		default:
			if toolbarIconBtn(c, "tb-run:"+a.draft.ID, "play", tr("运行"), false, false).Clicked() {
				a.invalidate(draftKey)
			}
			if _, saved := a.store.Script(a.draft.ID); saved {
				if toolbarIconBtn(c, "tb-full:"+a.draft.ID, "maximize-2", tr("全屏查看"), false, false).Clicked() {
					a.router.Push("/full/" + a.draft.ID)
				}
			}
			if toolbarIconBtn(c, "tb-dup:"+a.draft.ID, "copy", tr("复制"), false, false).Clicked() {
				a.duplicateDraft()
				c.Toast(tr("已复制"))
			}
			if toolbarIconBtn(c, "tb-exp:"+a.draft.ID, "download", tr("导出"), false, a.panel == "export").Clicked() {
				if a.panel == "export" {
					a.panel = ""
				} else {
					a.panel, a.transferText, a.transferErr = "export", exportScript(a.draft), ""
				}
			}
			if a.originOf(a.draft) == store.OriginBuiltin {
				if toolbarIconBtn(c, "tb-restore:"+a.draft.ID, "rotate-ccw", tr("还原"), false, false).Clicked() {
					a.restoreDraft()
					if a.status == tr("已还原") || a.status == tr("已还原为内置版本") {
						c.Toast(tr("已还原"))
					}
				}
			}
			a.topBarResetBtn(c, p, a.draft)
			a.editorTopBarDeleteBtn(c, p)
			ui.Box(c).Width(1).Height(16).Background(p.hairline)
			if paperToolbarBtn(c, tr("保存"), true).Clicked() {
				a.saveDraft()
				if a.status == tr("已保存") {
					c.Toast(tr("已保存"))
				}
			}
		}
	})
}

func (a *app) editorTopBarDeleteBtn(c *ui.Context, p palette) {
	if !a.canDelete(a.draft) {
		return
	}
	if a.confirmDelete == a.draft.ID {
		b := ui.ButtonBase(c.Key("tb-del:"+a.draft.ID)).
			Height(28).Padding(0, 9).Radius(radControl).
			Background(p.up.Alpha(0.13)).BorderWidth(1).BorderColor(p.up.Alpha(0.45)).
			AlignItems(ui.Center).Gap(5).Cursor(ui.CursorPointer).
			Tooltip(tr("确认删除")).Label(tr("确认删除"))
		if b.Children(func() {
			ui.Icon(c, icon("trash-2")).FontSize(13).TextColor(p.up)
			ui.Text(c, tr("确认删除")).FontSize(11.5).FontWeight(600).TextColor(p.up).NoWrap()
		}).Clicked() {
			a.deleteDraft()
			c.Toast(tr("已删除"))
		}
		return
	}
	if toolbarIconBtn(c, "tb-del:"+a.draft.ID, "trash-2", tr("删除"), true, false).Clicked() {
		a.deleteDraft()
	}
}

func paperToolbarBtn(c *ui.Context, text string, solidInk bool) ui.Element {
	if isMac() {
		return macButton(c, text, solidInk)
	}
	p := pal(c)
	b := ui.ButtonBase(c).
		Height(28).
		Padding(0, 11).
		Radius(radControl).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer).
		Label(text)
	fg, weight := p.text, 500
	if solidInk {
		fg, weight = p.card, 600
		bg := p.text
		if b.Hovered() {
			bg = p.text.Alpha(0.88)
		}
		b = b.Background(bg)
	} else {
		bg := p.card
		if b.Hovered() {
			bg = p.hover
		}
		b = b.Background(bg).BorderWidth(1).BorderColor(p.border)
	}
	return b.Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg).NoWrap()
	})
}

// windowButtons are the minimize, maximize and close buttons of Windows and
// Linux. Close turns red on hover, as the system's does.
func (a *app) windowButtons(c *ui.Context, w *mygo.Window) {
	p := pal(c)
	ui.Row(c).Shrink(0).Height(titleRow).Children(func() {
		if captionButton(c, "minus", p.text, p.hover, false).Clicked() && w != nil {
			w.Minimize()
		}
		maxIcon := "square"
		if w != nil && w.IsMaximized() {
			maxIcon = "copy" // two squares: restore
		}
		if captionButton(c, maxIcon, p.text, p.hover, false).Clicked() && w != nil {
			if w.IsMaximized() {
				w.Restore()
			} else {
				w.Maximize()
			}
		}
		if captionButton(c, "x", p.text, ui.Hex("#E81123"), true).Clicked() && w != nil {
			w.Close()
		}
	})
}

// captionButton is one caption button: an icon on a square that fills on
// hover. The close button's hover is red, and its icon turns white.
func captionButton(c *ui.Context, name string, fg, hover ui.Color, closeKind bool) ui.Element {
	b := ui.ButtonBase(c).Size(captionWidth, titleRow)
	if b.Hovered() {
		b = b.Background(hover)
		if closeKind {
			fg = ui.Hex("#FFFFFF")
		}
	}
	return b.Children(func() {
		ui.Icon(c, icon(name)).FontSize(16).TextColor(fg)
	})
}
