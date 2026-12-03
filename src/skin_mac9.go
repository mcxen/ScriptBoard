package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The Mac OS 9 controls. They are drawn here rather than by Lobe's components,
// whose looks are rounded and flat: a Platinum bevel, pinstriped title bars,
// square checkboxes, a menu bar, and a dithered desk. Each wrapper in kit.go
// asks isMac and draws its own look; the default skin never reaches this file.

var (
	macFace      = ui.Hex("#EEEEEE") // a button's face, as AvaMedia's AcPopupFace
	macPanel     = ui.Hex("#EEEEEE") // a window's background
	macChrome    = ui.Hex("#DDDDDD") // Platinum top control bar surface
	macPinstripe = ui.Hex("#CBCBCB") // subtle Platinum horizontal pinstripes
	macSidebarBG = ui.Hex("#E4E4E4") // Platinum Finder sidebar surface
	macBlack     = ui.Hex("#111111")
	macWhite     = ui.Hex("#FFFFFF")
	macShade     = ui.Hex("#888888") // the shadow side of a bevel, and the hairlines
	macDesk      = ui.Hex("#CCCCCC") // the desk, dithered with macDot
	macDot       = ui.Hex("#AAAAAA")
	macAccent    = ui.Hex("#3D4E80") // the slate accent of the skin
	macSelection = ui.Hex("#CCCCFF") // a chosen row: lavender, as AvaMedia's AcSelection
	macPressed   = ui.Hex("#BBBBBB")
)

// isMac reports whether the Mac OS 9 skin is in use.
func isMac() bool { return curSkin() == skinMac9 }

// macBevel gives el the Platinum edge: a black outline, a white light on the
// top and left and a gray shade on the bottom and right. Pressed swaps the
// light and the shade.
func macBevel(el ui.Element, pressed bool) ui.Element {
	light, shade := macWhite, macShade
	if pressed {
		light, shade = macShade, macWhite
	}
	return el.BorderWidth(1).BorderColor(macBlack).
		InsetShadow(1, 1, 0, 0, light).InsetShadow(-1, -1, 0, 0, shade)
}

// macButton is a push button: a bevelled face with its label. primary is the
// blue default button.
func macButton(c *ui.Context, text string, primary bool) ui.Element {
	face, fg := macFace, macBlack
	if primary {
		face, fg = macAccent, macWhite
	}
	return macBevel(ui.ButtonBase(c).Height(26).Padding(0, 11).AlignItems(ui.Center).Justify(ui.Center).Background(face).Radius(0), false).Children(func() {
		ui.Text(c, text).FontSize(fsCaption).TextColor(fg).NoWrap()
	})
}

// macTab is one segment of a segmented control: the chosen one is inverted.
func macTab(c *ui.Context, text string, chosen bool) ui.Element {
	face, fg := macFace, macBlack
	if chosen {
		face, fg = macAccent, macWhite
	}
	return macBevel(ui.ButtonBase(c).Height(26).Padding(0, 9).AlignItems(ui.Center).Justify(ui.Center).Background(face).Radius(0), chosen).Children(func() {
		ui.Text(c, text).FontSize(fsCaption).TextColor(fg).NoWrap()
	})
}

// macSegmented is a row of tabs; a click on one sets *sel.
func macSegmented(c *ui.Context, sel *int, labels ...string) ui.Element {
	return ui.Row(c).Gap(0).Children(func() {
		for i, l := range labels {
			i := i
			if macTab(c, l, *sel == i).Clicked() {
				*sel = i
			}
		}
	})
}

// choose is a segmented control that reports whether the user changed it.
func choose(c *ui.Context, sel *int, labels ...string) bool {
	if isMac() {
		before := *sel
		macSegmented(c, sel, labels...)
		return *sel != before
	}
	return segmented(c, sel, labels...).Changed()
}

// macCheck is a square checkbox with a check mark when on.
func macCheck(c *ui.Context, on *bool) ui.Element {
	return macBevel(ui.ButtonBase(c).Size(15, 15).Background(macWhite), false).Children(func() {
		if *on {
			ui.Text(c, "✓").FontSize(fsLabel).Bold().TextColor(macBlack)
		}
	})
}

// toggle is a checkbox that reports whether the user changed it.
func toggle(c *ui.Context, on *bool) bool {
	if isMac() {
		if macCheck(c, on).Clicked() {
			*on = !*on
			return true
		}
		return false
	}
	return sw(c, on).Changed()
}

// macTextInput is a field sunk into the window: white, with the bevel turned
// in. The value is edited in place.
func macTextInput(c *ui.Context, v *string, placeholder string) ui.Element {
	return macBevel(ui.Row(c).Background(macWhite).Padding(0, 4), true).Children(func() {
		ui.TextInputBase(c.Key(fmt.Sprintf("mac-in-%p", v)), v).Placeholder(placeholder).
			FontSize(fsBody).Grow(1).MinWidth(0)
	})
}

// macMenuBar is the Mac OS 9 menu bar: the title row of the window, with the
// app's name and the menus the classic Mac had. The macOS lights sit at its
// left, as they sat in the menu bar's corner.
func macMenuBar(c *ui.Context, a *app) { macMenuBarIn(c, a, a.win) }

// macMenuBarIn is macMenuBar for the window w.
func macMenuBarIn(c *ui.Context, a *app, w *mygo.Window) {
	titleBarIn(c, a, w, func() {
		ui.Text(c, appName()).FontSize(fsCaption).Bold().TextColor(macBlack).Padding(0, 8)
		for _, m := range []string{tr("文件"), tr("编辑"), tr("查看"), tr("特殊")} {
			ui.Text(c, m).FontSize(fsCaption).TextColor(macBlack).Padding(0, 8)
		}
	})
}

// skinTitleBar gives a title row its skin's look: the Mac OS 9 menu bar is
// white with a black edge below; the default row has none.
func skinTitleBar(c *ui.Context, el ui.Element) ui.Element {
	if isMac() {
		return macChromeFill(el)
	}
	return el
}

// macCategory is a settings group's heading: a gray gradient strip with the
// title on it, as AvaMedia's category bars.
func macCategory(c *ui.Context, title string) {
	ui.Row(c).Height(18).AlignItems(ui.Center).Padding(0, 8).
		BorderWidth(1).BorderColor(macShade).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{From: ui.Hex("#FFFFFF"), To: ui.Hex("#AAAAAA"), Angle: 90}, 0)
		}).Children(func() {
		ui.Text(c, title).FontSize(fsSmall).Bold().TextColor(macBlack)
	})
}

// macWindowBar is the title bar of a window: crisp Platinum pinstripes, a close
// box, and the title centered in a clean plate (no nested double boxes).
func macWindowBar(c *ui.Context, title string) {
	ui.Row(c).Height(22).AlignItems(ui.Center).Gap(8).Padding(0, 6).
		Draw(func(p *ui.Painter, r ui.Rect) {
			for y := r.Y + 4; y < r.Y+r.H-3; y += 2 {
				p.Fill(ui.Rect{X: r.X + 2, Y: y, W: r.W - 4, H: 1}, macShade, 0)
			}
		}).
		BorderWidth(1).BorderColor(macBlack).Background(macPanel).Children(func() {
		ui.Box(c).Size(12, 12).Background(macPanel).BorderWidth(1).BorderColor(macBlack)
		ui.Row(c).Background(macPanel).Padding(0, 8).Children(func() {
			ui.Text(c, title).FontSize(fsCaption).Bold().TextColor(macBlack).NoWrap()
		})
	})
}

// macHeader is a page's header in the Mac OS 9 look: a title bar, and the
// subtitle and actions under it.
func macHeader(c *ui.Context, title, subtitle string, actions func()) {
	ui.Column(c).Gap(8).Children(func() {
		macWindowBar(c, title)
		if subtitle != "" || actions != nil {
			ui.Row(c).AlignItems(ui.Center).Gap(gapItem).Wrap().Children(func() {
				if subtitle != "" {
					ui.Text(c, subtitle).FontSize(fsCaption).TextColor(pal(c).muted)
				}
				ui.Spacer(c)
				if actions != nil {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Wrap().Children(actions)
				}
			})
		}
	})
}

// macSidebarItem is a row of the Platinum Finder sidebar: flat square row,
// slate-blue inverted highlight when active, subtle face tint on hover.
func macSidebarItem(c *ui.Context, label string, iconName string, chosen bool, width float32, trailing func()) bool {
	fg := macBlack
	row := ui.ButtonBase(c).
		Width(width).
		Height(30).
		Padding(0, 9).
		Gap(8).
		Radius(0).
		AlignItems(ui.Center).
		Justify(ui.Start).
		Cursor(ui.CursorPointer)
	if chosen {
		fg = macWhite
		row = row.Background(macAccent).BorderWidth(1).BorderColor(macBlack)
	} else if row.Hovered() {
		row = row.Background(macFace)
	}
	return row.Children(func() {
		ui.Icon(c, icon(iconName)).FontSize(14).TextColor(fg)
		ui.Text(c, label).FontSize(fsBody).TextColor(fg).Grow(1).MinWidth(0).NoWrap()
		if trailing != nil {
			trailing()
		}
	}).Clicked()
}

// macChromeFill paints subtle classic Mac OS 9 Platinum horizontal pinstripes
// across the top control bar.
func macChromeFill(el ui.Element) ui.Element {
	return el.Background(macChrome).
		BorderWidth(0, 0, 1, 0).
		BorderColor(macBlack).
		InsetShadow(0, 1, 0, 0, macWhite).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, macChrome, 0)
			for y := r.Y + 4; y < r.Y+r.H-4; y += 3 {
				p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, macPinstripe, 0)
			}
		})
}

// macDesktop paints the desk: a flat gray with a fine dot pattern.
func macDesktop(c *ui.Context, el ui.Element) ui.Element {
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, macDesk, 0)
		for y := r.Y; y < r.Y+r.H; y += 4 {
			for x := r.X + float32(int(y/4)%2)*2; x < r.X+r.W; x += 4 {
				p.Fill(ui.Rect{X: x, Y: y, W: 1, H: 1}, macDot, 0)
			}
		}
	})
}

// skinSurface is a page's own background: the desk shows through in Mac OS 9.
func skinSurface(c *ui.Context, el ui.Element) ui.Element {
	if isMac() {
		return el
	}
	return el.Background(pal(c).canvas)
}

// skinPlot gives a chart's plot the white of a Mac OS 9 window's content.
func skinPlot(c *ui.Context, el ui.Element) ui.Element {
	if isMac() {
		return el.Background(macWhite)
	}
	return el
}
