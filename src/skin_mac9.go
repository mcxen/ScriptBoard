package main

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The Mac OS 9 controls. They are drawn here rather than by the default Paper &
// Ink components: a Platinum bevel, pinstriped title bars, square checkboxes, a
// menu bar, and a dithered desk. Each wrapper in kit.go asks isMac and draws
// its own look; the default skin never reaches this file.

var (
	macFace      = s.Hex("#EEEEEE") // a button's face, as AvaMedia's AcPopupFace
	macPanel     = s.Hex("#EEEEEE") // a window's background
	macChrome    = s.Hex("#DDDDDD") // Platinum top control bar surface
	macPinstripe = s.Hex("#CBCBCB") // subtle Platinum horizontal pinstripes
	macSidebarBG = s.Hex("#E4E4E4") // Platinum Finder sidebar surface
	macBlack     = s.Hex("#111111")
	macWhite     = s.Hex("#FFFFFF")
	macShade     = s.Hex("#888888") // the shadow side of a bevel, and the hairlines
	macDesk      = s.Hex("#CCCCCC") // the desk, dithered with macDot
	macDot       = s.Hex("#AAAAAA")
	macAccent    = s.Hex("#3D4E80") // the slate accent of the skin
	macSelection = s.Hex("#CCCCFF") // a chosen row: lavender, as AvaMedia's AcSelection
	macPressed   = s.Hex("#BBBBBB")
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
	return el.Style(
		s.BorderWidth(1),
		s.BorderColor(macBlack),
		s.Shadow(
			s.BoxShadow{X: 1, Y: 1, Inset: true, Color: light},
			s.BoxShadow{X: -1, Y: -1, Inset: true, Color: shade},
		),
	)
}

// macButton is a push button: a bevelled face with its label. primary is the
// blue default button.
func macButton(text string, primary bool) ui.Element {
	face, fg := macFace, macBlack
	if primary {
		face, fg = macAccent, macWhite
	}
	return macBevel(ui.ButtonBase().Style(
		s.Height(26), s.Padding(0, 11), s.Align(s.Center), s.Justify(s.Center),
		s.Background(face), s.Radius(0), s.Cursor(s.CursorPointer),
	).Label(text), false).Children(func() {
		ui.Text(text).Style(s.FontSize(fsCaption), s.TextColor(fg), s.NoWrap(true))
	})
}

// macTab is one segment of a segmented control: the chosen one is inverted.
func macTab(text string, chosen bool) ui.Element {
	face, fg := macFace, macBlack
	if chosen {
		face, fg = macAccent, macWhite
	}
	return macBevel(ui.ButtonBase().Style(
		s.Height(26), s.Padding(0, 9), s.Align(s.Center), s.Justify(s.Center),
		s.Background(face), s.Radius(0), s.Cursor(s.CursorPointer),
	).Label(text), chosen).Children(func() {
		ui.Text(text).Style(s.FontSize(fsCaption), s.TextColor(fg), s.NoWrap(true))
	})
}

// macSegmented is a row of tabs; a click on one sets *sel and invokes onChange.
func macSegmented(sel *int, onChange func(), labels ...string) ui.Element {
	return ui.Row().Style(s.Gap(0)).Children(func() {
		for i, l := range labels {
			i := i
			chosen := sel != nil && *sel == i
			macTab(l, chosen).OnClick(func() {
				if sel != nil && *sel != i {
					*sel = i
					if onChange != nil {
						onChange()
					}
				}
			})
		}
	})
}

// choose is a segmented control that calls onChange when the user picks another option.
func choose(sel *int, onChange func(), labels ...string) ui.Element {
	if isMac() {
		return macSegmented(sel, onChange, labels...)
	}
	return segmented(sel, onChange, labels...)
}

// macCheck is a square checkbox with a check mark when on.
func macCheck(on *bool, onChange ...func()) ui.Element {
	checked := on != nil && *on
	return macBevel(ui.ButtonBase().Style(
		s.Width(15), s.Height(15), s.Align(s.Center), s.Justify(s.Center),
		s.Background(macWhite), s.Cursor(s.CursorPointer),
	), false).OnClick(func() {
		if on != nil {
			*on = !*on
		}
		callAll(onChange)
	}).Children(func() {
		if checked {
			ui.Text("✓").Style(s.FontSize(fsLabel), s.FontWeight(s.Bold), s.TextColor(macBlack))
		}
	})
}

// toggle is a switch/checkbox that calls onChange when toggled.
func toggle(on *bool, onChange func()) ui.Element {
	if isMac() {
		return macCheck(on, onChange)
	}
	return sw(on, onChange)
}

// macTextInput is a field sunk into the window: white, with the bevel turned
// in. The value is edited in place.
func macTextInput(v *string, placeholder string, onChange ...func()) *ui.TextInputElement {
	initVal := ""
	if v != nil {
		initVal = *v
	}
	return macTextInputWithSignal(ui.NewSignal(initVal), v, placeholder, onChange...)
}

func macTextInputWithSignal(sig *ui.Signal[string], v *string, placeholder string, onChange ...func()) *ui.TextInputElement {
	var inp *ui.TextInputElement
	macBevel(ui.Row().Style(s.Background(macWhite), s.Padding(0, 4), s.Height(26), s.Align(s.Center)), true).Children(func() {
		inp = ui.TextInputBase(sig).Placeholder(placeholder).OnChange(func() {
			if v != nil {
				*v = sig.Peek()
			}
			callAll(onChange)
		})
		inp.Key(fmt.Sprintf("mac-in-%p", v)).Style(s.FontSize(fsBody), s.Grow(1), s.MinWidth(0))
	})
	return inp
}

// macMenuBar is the Mac OS 9 menu bar: the title row of the window, with the
// app's name and the menus the classic Mac had. The macOS lights sit at its
// left, as they sat in the menu bar's corner.
func macMenuBar(a *app) { macMenuBarIn(a, a.win) }

// macMenuBarIn is macMenuBar for the window w.
func macMenuBarIn(a *app, w *mygo.Window) {
	titleBarIn(a, w, func() {
		ui.Text(appName()).Style(s.FontSize(fsCaption), s.FontWeight(s.Bold), s.TextColor(macBlack), s.Padding(0, 8))
		for _, m := range []string{tr("文件"), tr("编辑"), tr("查看"), tr("特殊")} {
			ui.Text(m).Style(s.FontSize(fsCaption), s.TextColor(macBlack), s.Padding(0, 8))
		}
	})
}

// skinTitleBar gives a title row its skin's look: the Mac OS 9 menu bar is
// pinstriped with a black edge below; the default row has none.
func skinTitleBar(el ui.Element) ui.Element {
	if isMac() {
		return macChromeFill(el)
	}
	return el
}

// macCategory is a settings group's heading: a gray gradient strip with the
// title on it, as AvaMedia's category bars.
func macCategory(title string) {
	ui.Row().Style(s.Height(18), s.Align(s.Center), s.Padding(0, 8), s.BorderWidth(1), s.BorderColor(macShade)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{From: s.Hex("#FFFFFF"), To: s.Hex("#AAAAAA"), Angle: 90}, 0)
		}).Children(func() {
		ui.Text(title).Style(s.FontSize(fsSmall), s.FontWeight(s.Bold), s.TextColor(macBlack))
	})
}

// macWindowBar is the title bar of a window: crisp Platinum pinstripes, a close
// box, and the title centered in a clean plate (no nested double boxes).
func macWindowBar(title string) {
	ui.Row().Style(s.Height(22), s.Align(s.Center), s.Gap(8), s.Padding(0, 6), s.BorderWidth(1), s.BorderColor(macBlack), s.Background(macPanel)).Draw(func(p *ui.Painter, r ui.Rect) {
		for y := r.Y + 4; y < r.Y+r.H-3; y += 2 {
			p.Fill(ui.Rect{X: r.X + 2, Y: y, W: r.W - 4, H: 1}, macShade, 0)
		}
	}).Children(func() {
		ui.Box().Style(s.Width(12), s.Height(12), s.Background(macPanel), s.BorderWidth(1), s.BorderColor(macBlack))
		ui.Row().Style(s.Background(macPanel), s.Padding(0, 8)).Children(func() {
			ui.Text(title).Style(s.FontSize(fsCaption), s.FontWeight(s.Bold), s.TextColor(macBlack), s.NoWrap(true))
		})
	})
}

// macHeader is a page's header in the Mac OS 9 look: a title bar, and the
// subtitle and actions under it.
func macHeader(title, subtitle string, actions func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		macWindowBar(title)
		if subtitle != "" || actions != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(gapItem), s.Wrap(true)).Children(func() {
				if subtitle != "" {
					ui.Text(subtitle).Style(s.FontSize(fsCaption), s.TextColor(pal().muted))
				}
				ui.Spacer()
				if actions != nil {
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(actions)
				}
			})
		}
	})
}

// macSidebarItem is a row of the Platinum Finder sidebar: flat square row,
// slate-blue inverted highlight when active, subtle face tint on hover.
func macSidebarItem(label string, iconName string, chosen bool, width float32, trailing func(), onClick func()) {
	fg := macBlack
	attrs := []s.Attr{
		s.Width(width), s.Height(30), s.Padding(0, 9), s.Gap(8), s.Radius(0),
		s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer),
	}
	if chosen {
		fg = macWhite
		attrs = append(attrs, s.Background(macAccent), s.BorderWidth(1), s.BorderColor(macBlack))
	} else {
		attrs = append(attrs, s.Hover(s.Background(macFace)))
	}
	row := ui.ButtonBase().Style(attrs...).Label(label)
	if onClick != nil {
		row = row.OnClick(onClick)
	}
	row.Children(func() {
		buttonIcon(row, iconName, 14, fg)
		ui.Text(label).Style(s.FontSize(fsBody), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.NoWrap(true))
		if trailing != nil {
			trailing()
		}
	})
}

// macChromeFill paints subtle classic Mac OS 9 Platinum horizontal pinstripes
// across the top control bar.
func macChromeFill(el ui.Element) ui.Element {
	return el.Style(
		s.Background(macChrome),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(macBlack),
		s.Shadow(s.BoxShadow{X: 0, Y: 1, Inset: true, Color: macWhite}),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, macChrome, 0)
		for y := r.Y + 4; y < r.Y+r.H-4; y += 3 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, macPinstripe, 0)
		}
	})
}

// macDesktop paints the desk: a flat gray with a fine dot pattern.
func macDesktop(el ui.Element) ui.Element {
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
func skinSurface(el ui.Element) ui.Element {
	if isMac() {
		return el
	}
	return el.Style(s.Background(pal().canvas))
}

// skinPlot gives a chart's plot the white of a Mac OS 9 window's content.
func skinPlot(el ui.Element) ui.Element {
	if isMac() {
		return el.Style(s.Background(macWhite))
	}
	return el
}
