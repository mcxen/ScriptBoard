package main

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
)

// The look of the app. One palette per appearance, one theme per palette, and
// a few building blocks that every page uses, so that spacing, radius, type
// sizes and colors are decided in one place.

// Spacing and type scale, in DIPs.
const (
	padPage    = 24 // padding around a page on a wide window
	padPhone   = 16 // and on a phone
	gapSection = 20 // between the blocks of a page
	gapItem    = 12 // between items inside a block
	radCard    = 14
	formMaxW   = 440 // the widest a form of fields grows
	radControl = 7
)

// Type sizes, in DIPs. The default skin has a scale; Mac OS 9 has its pixel
// grid of 12 DIPs, and 24 for counts (setTypeScale).
var (
	fsTitle, fsHeading, fsBody, fsSmall, fsTiny float32
	fsCaption, fsLabel, fsSubtitle, fsEmphasis  float32
	fsBodyLarge, fsCount                        float32
)

// Semantic tag colors and alert kinds (replacing lobe-mygo/pkg/display & feedback).
type tagColor uint8

const (
	tagDefault tagColor = iota
	tagSuccess
	tagWarning
	tagError
)

type alertKind uint8

const (
	alertInfo alertKind = iota
	alertWarning
)

// palette is the handful of colors the building blocks use, read from the
// active skin tokens.
type palette struct {
	dark                         bool
	canvas, sidebar, card, hover s.Color
	border, hairline             s.Color
	text, muted, faint           s.Color
	chip                         s.Color // soft panels and tags
	rowSel, rowSelBorder         s.Color // the chosen row of a list
	accent, accentSoft           s.Color
	up, down, warn               s.Color
	shadow, shadow2              s.Color
}

func pal() palette {
	c := ui.Current()
	tk := activeTokens()
	sidebar := s.Hex("#ECEAE4")
	if tk.Dark {
		sidebar = s.Hex("#18181A")
	}
	if c != nil && c.Vibrancy().Peek() && !isMac() {
		sidebar = s.Transparent
	}
	rowSel := s.RGBA(255, 255, 255, 0.90)
	if tk.Dark {
		rowSel = s.RGBA(255, 255, 255, 0.085)
	}
	if isMac() {
		sidebar = s.Hex("#E4E4E4")
		rowSel = macAccent
	}
	return palette{
		dark:         tk.Dark,
		canvas:       tk.BgLayout,
		sidebar:      sidebar,
		card:         tk.BgContainer,
		hover:        tk.FillQuaternary,
		border:       tk.BorderSecondary,
		hairline:     tk.BorderSecondary,
		text:         tk.Text,
		muted:        tk.TextSecondary,
		faint:        tk.TextTertiary,
		chip:         tk.FillTertiary,
		rowSel:       rowSel,
		rowSelBorder: tk.BorderSecondary,
		accent:       tk.Primary,
		accentSoft:   tk.Primary.Alpha(0.12),
		up:           tk.Error,
		down:         tk.Success,
		warn:         tk.Warning,
	}
}

// btn renders a compact Paper & Ink secondary button (or Mac OS 9 button).
func btn(text string) ui.Element {
	if isMac() {
		return macButton(text, false)
	}
	p := pal()
	return ui.ButtonBase().Style(
		s.Height(28), s.Padding(0, 11), s.Radius(radControl),
		s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.hover)),
		s.Pressed(s.Background(p.chip)),
	).Label(text).Children(func() {
		ui.Text(text).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(p.text), s.NoWrap(true))
	})
}

// primaryBtn renders a compact Paper & Ink primary button.
func primaryBtn(text string) ui.Element {
	if isMac() {
		return macButton(text, true)
	}
	tk := activeTokens()
	return ui.ButtonBase().Style(
		s.Height(28), s.Padding(0, 12), s.Radius(radControl),
		s.Background(tk.Primary),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(tk.PrimaryHover)),
		s.Pressed(s.Background(tk.PrimaryActive)),
	).Label(text).Children(func() {
		ui.Text(text).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(tk.PrimaryFG), s.NoWrap(true))
	})
}

// dangerBtn is the button that carries out a destructive action, such as the
// delete a confirmation dialog asks about.
func dangerBtn(text string) ui.Element {
	if isMac() {
		return macButton(text, true)
	}
	p := pal()
	return ui.ButtonBase().Style(
		s.Height(28), s.Padding(0, 12), s.Radius(radControl),
		s.Background(p.up.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(p.up.Alpha(0.45)),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.up.Alpha(0.20))),
		s.Pressed(s.Background(p.up.Alpha(0.28))),
	).Label(text).Children(func() {
		ui.Text(text).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(p.up), s.NoWrap(true))
	})
}

// actionIcon renders a compact square icon button (replacing lobe action.ActionIcon).
func actionIcon(svg *ui.SVG, tip string, active bool) ui.Element {
	p := pal()
	if isMac() {
		bg, fg := macFace, macBlack
		if active {
			bg, fg = macAccent, macWhite
		}
		b := macBevel(ui.ButtonBase().Style(
			s.Width(24), s.Height(24), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Background(bg),
		).Label(tip).Tooltip(tip), active)
		return b.Children(func() {
			ui.Icon(svg).Style(s.FontSize(13), s.TextColor(fg))
		})
	}
	fg := p.muted
	attrs := []s.Attr{
		s.Width(28), s.Height(28), s.Radius(radControl),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	}
	if active {
		attrs = append(attrs, s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accent.Alpha(0.45)))
		fg = p.accent
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	return ui.ButtonBase().Style(attrs...).Label(tip).Tooltip(tip).Children(func() {
		ui.Icon(svg).Style(s.FontSize(14), s.TextColor(fg))
	})
}

// tagBadge renders a small status pill (replacing lobe display.Tag).
func tagBadge(text string, color tagColor) ui.Element {
	p := pal()
	fg, bg := p.muted, p.chip
	switch color {
	case tagSuccess:
		fg, bg = p.down, p.down.Alpha(0.12)
	case tagWarning:
		fg, bg = p.warn, p.warn.Alpha(0.14)
	case tagError:
		fg, bg = p.up, p.up.Alpha(0.12)
	}
	return chip(text, fg, bg)
}

func segmented(sel *int, onChange func(), labels ...string) ui.Element {
	if isMac() {
		return macSegmented(sel, onChange, labels...)
	}
	initVal := 0
	if sel != nil {
		initVal = *sel
	}
	sig := ui.NewSignal(initVal)
	return ui.Segmented(sig, labels...).OnChange(func() {
		if sel != nil {
			*sel = sig.Peek()
		}
		if onChange != nil {
			onChange()
		}
	}).Style(s.Height(28))
}

func sw(on *bool, onChange ...func()) ui.Element {
	if isMac() {
		return macCheck(on, onChange...)
	}
	initVal := false
	if on != nil {
		initVal = *on
	}
	sig := ui.NewSignal(initVal)
	return ui.Switch(sig, "").OnChange(func() {
		if on != nil {
			*on = sig.Peek()
		}
		callAll(onChange)
	})
}

// dropdown is a select that shows the chosen label and opens the others below
// it: for a long list of choices, which a row of segments cannot hold on a
// phone.
func dropdown(sel *int, onChange func(), labels ...string) ui.Element {
	if isMac() {
		return macSegmented(sel, onChange, labels...)
	}
	idx := 0
	if sel != nil && *sel >= 0 && *sel < len(labels) {
		idx = *sel
	}
	initLabel := ""
	if idx < len(labels) {
		initLabel = labels[idx]
	}
	sig := ui.NewSignal(initLabel)
	return ui.Select(sig, labels).OnChange(func() {
		picked := sig.Peek()
		for i, lbl := range labels {
			if lbl == picked {
				if sel != nil && *sel != i {
					*sel = i
					if onChange != nil {
						onChange()
					}
				}
				break
			}
		}
	}).Style(s.Height(28))
}

func slider(v *float64, lo, hi float64, onChange ...func()) ui.Element {
	initVal := lo
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	return ui.Slider(sig, lo, hi).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	})
}

func textInput(v *string, placeholder string, onChange ...func()) *ui.TextInputElement {
	initVal := ""
	if v != nil {
		initVal = *v
	}
	return textInputWithSignal(ui.NewSignal(initVal), v, placeholder, onChange...)
}

func textInputWithSignal(sig *ui.Signal[string], v *string, placeholder string, onChange ...func()) *ui.TextInputElement {
	if isMac() {
		return macTextInputWithSignal(sig, v, placeholder, onChange...)
	}
	inp := ui.TextInput(sig).Placeholder(placeholder).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	})
	return inp
}

func passwordInput(v *string, placeholder string, onChange ...func()) *ui.TextInputElement {
	initVal := ""
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	return ui.TextInput(sig).Password(true).Placeholder(placeholder).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	})
}

func textArea(v *string, placeholder string, rows int, onChange ...func()) *ui.TextAreaElement {
	initVal := ""
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	return ui.TextArea(sig).Placeholder(placeholder).Lines(rows, rows).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	})
}

func numberInput(v *float64, lo, hi, step float64, onChange ...func()) ui.Element {
	initVal := lo
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	return ui.NumberInput(sig, lo, hi, step).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	})
}

func numberInputCompact(v *float64, lo, hi, step float64, onChange ...func()) ui.Element {
	initVal := lo
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	return ui.NumberInput(sig, lo, hi, step).OnChange(func() {
		if v != nil {
			*v = sig.Peek()
		}
		callAll(onChange)
	}).Style(s.Height(28))
}

// notice shows a line of feedback as a restrained Paper & Ink alert strip.
func notice(text string, kind alertKind) ui.Element {
	p := pal()
	fg, bg, bdr := p.accent, p.accent.Alpha(0.08), p.accent.Alpha(0.22)
	if kind == alertWarning {
		fg, bg, bdr = p.warn, p.warn.Alpha(0.10), p.warn.Alpha(0.28)
	}
	return ui.Row().Style(
		s.Padding(9, 12), s.Radius(radControl+1), s.Gap(8),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(bdr),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(fsSmall), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.LineHeight(1.4))
	})
}

// card is an outlined rounded surface with a soft paper shadow (or Mac OS 9 bevel).
func card() ui.Element { return skinCard() }

// pad is the padding around a page.
func pad(compact bool) float32 {
	if compact {
		return padPhone
	}
	return padPage
}

// page is the scrolling body of a page of text or forms: padded, with its
// blocks a section apart, and no wider than a line of text stays readable,
// unless the user chose otherwise (pagewidth.go).
func page(compact bool, body func()) ui.Element {
	return pageIn(compact, false, body)
}

// pageFull is the body of a page of data, the home page's grid and the detail
// page: it fills the window, unless the user chose a width.
func pageFull(compact bool, body func()) ui.Element {
	return pageIn(compact, true, body)
}

func (a *app) pageTracked(key string, compact bool, body func()) ui.Element {
	return pageInTracked(a.scrollState(key), compact, false, body)
}

func (a *app) pageFullTracked(key string, compact bool, body func()) ui.Element {
	return pageInTracked(a.scrollState(key), compact, true, body)
}

// header is the top of a page: a title with a line of context under it, and
// the page's actions at the right.
func header(title, subtitle string, actions func()) {
	pageHead(nil, fsTitle, title, subtitle, actions)
}

// subheader is a page header with a back button, for pages inside a page.
func subheader(a *app, title, subtitle string, actions func()) {
	pageHead(a, fsSubtitle, title, subtitle, actions)
}

// pageHead draws both: the back button when a is given, and the title in the
// size it is passed.
func pageHead(a *app, titleSize float32, title, subtitle string, actions func()) {
	if isMac() {
		if a == nil {
			macHeader(title, subtitle, actions)
			return
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.BackButton(a.router)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				macHeader(title, subtitle, actions)
			})
		})
		return
	}
	p := pal()
	ui.Row().Style(s.Align(s.Center), s.Gap(gapItem), s.Wrap(true)).Children(func() {
		if a != nil {
			ui.BackButton(a.router)
		}
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(titleSize), s.FontWeight(650), s.LetterSpacing(-0.4))
			if subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(fsCaption), s.FontFeatures("tnum"), s.TextColor(p.muted))
			}
		})
		ui.Spacer()
		if actions != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(actions)
		}
	})
}

// sectionTitle is the heading of a block on a page, such as "预览".
func sectionTitle(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(fsHeading), s.FontWeight(650))
}

// homeSwitch is the switch that puts a script or table on the home page.
func homeSwitch(on *bool, onChange ...func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(tr("显示在总览")).Style(s.FontSize(fsBody), s.Grow(1))
		sw(on, onChange...)
	})
}

// label is the small heading over a group or a field.
func label(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(pal().muted))
}

// hint is a line of explanation in muted type.
func hint(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(fsSmall), s.TextColor(pal().muted))
}

// field puts a visible label over a control, and an explanation under it.
func field(name, note string, control func()) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		label(name)
		control()
		if note != "" {
			ui.Text(note).Style(s.FontSize(fsTiny), s.TextColor(pal().muted))
		}
	})
}

// row is one line of a settings group: a title with an optional explanation at
// the left and a control at the right.
type row struct {
	title, note string
	control     func()
	// stack puts the control under the title on a phone, for a control too wide
	// to sit beside a line of explanation (a row of segments).
	stack bool
	// swOn/swChange describe a toggle row: the switch gets the row's title as
	// its accessible label, and clicking the row text toggles it too.
	swOn     *bool
	swChange func()
	// onClick makes the entire row clickable as a navigation item (with a
	// trailing chevron when control and swOn are omitted).
	onClick func()
	// tooltip puts secondary help text in a hover tooltip instead of on-page prose.
	tooltip string
}

// group draws a small heading and a soft panel of rows with hairlines between
// them.
func group(title string, compact bool, rows ...row) {
	p := pal()
	ui.Column().Style(s.Gap(8)).Children(func() {
		if title != "" && isMac() {
			macCategory(title)
		} else if title != "" {
			ui.Text(title).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted), s.Padding(0, 4))
		}
		var panel ui.Element
		if isMac() {
			panel = macBevel(ui.Column().Style(s.Radius(0), s.Background(macPanel), s.Padding(2, 16)), false)
		} else {
			panel = ui.Column().Style(s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(2, 16))
		}
		panel.Children(func() {
			for i, r := range rows {
				r := r
				if i > 0 {
					ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
				}
				body := func() {
					textCol := ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0))
					if r.swOn != nil {
						textCol.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
							*r.swOn = !*r.swOn
							if r.swChange != nil {
								r.swChange()
							}
						})
					}
					textCol.Children(func() {
						ui.Text(r.title).Style(s.FontSize(fsBody), s.FontWeight(500))
						if r.note != "" {
							ui.Text(r.note).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.LineHeight(1.4))
						}
					})
					if r.swOn != nil || (r.control != nil && !(compact && r.stack)) {
						ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
							if r.swOn != nil {
								sw(r.swOn, r.swChange).Label(r.title)
							} else {
								r.control()
							}
						})
					} else if r.onClick != nil && r.control == nil {
						ui.Icon(icon("chevron-right")).Style(s.FontSize(14), s.TextColor(p.faint), s.NoShrink(true))
					}
				}
				var line ui.Element
				if r.onClick != nil && r.control == nil && r.swOn == nil {
					line = ui.ButtonBase().Style(
						s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(12, 4), s.Radius(radControl),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
					).Label(r.title).OnClick(r.onClick).Children(body)
				} else if compact && r.stack && r.control != nil {
					line = ui.Column().Style(s.Gap(10), s.Padding(12, 0)).Children(func() {
						ui.Row().Children(body)
						ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(r.control)
					})
				} else {
					line = ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(12, 0)).Children(body)
				}
				if r.tooltip != "" {
					line.Tooltip(r.tooltip)
				}
			}
		})
	})
}

// chip is a small rounded tag (square bordered tag in Mac OS 9).
func chip(text string, fg, bg s.Color) ui.Element {
	if isMac() {
		return ui.Row().Style(s.Padding(2, 7), s.Radius(0), s.Background(bg), s.BorderWidth(1), s.BorderColor(macShade), s.Align(s.Center)).Children(func() {
			ui.Text(text).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(fg), s.NoWrap(true))
		})
	}
	return ui.Row().Style(s.Padding(3, 9), s.Radius(99), s.Background(bg), s.Align(s.Center)).Children(func() {
		ui.Text(text).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(fg), s.NoWrap(true))
	})
}

// deltaChip shows a percentage change as a restrained typographic pill.
func deltaChip(pct float64) ui.Element {
	p := pal()
	var txt string
	var fg, bg s.Color
	switch {
	case math.Abs(pct) < 0.005:
		txt = "— 0.00%"
		fg = p.muted
		bg = p.chip
	case pct > 0:
		txt = "▲ " + sign(pct)
		fg = p.up
		bg = p.up.Alpha(0.09)
	default:
		txt = "▼ " + sign(pct)
		fg = p.down
		bg = p.down.Alpha(0.09)
	}
	if isMac() {
		return ui.Row().Style(s.Padding(1, 6), s.Radius(0), s.Background(macWhite), s.BorderWidth(1), s.BorderColor(fg.Alpha(0.55)), s.Align(s.Center)).Children(func() {
			ui.Text(txt).Style(s.FontSize(fsTiny), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(fg), s.NoWrap(true))
		})
	}
	return ui.Row().Style(s.Padding(2, 7), s.Radius(6), s.Background(bg), s.Align(s.Center)).Children(func() {
		ui.Text(txt).Style(s.FontSize(fsTiny), s.FontWeight(550), s.FontFeatures("tnum"), s.TextColor(fg), s.NoWrap(true))
	})
}

func sign(pct float64) string {
	return formatPct(math.Abs(pct))
}

// paperSegmented draws a calm Paper & Ink segmented selector inside a warm
// recessed capsule, falling back to Mac OS 9 styling when active.
func paperSegmented(sel *int, onChange func(), labels ...string) {
	if isMac() {
		macSegmented(sel, onChange, labels...)
		return
	}
	p := pal()
	ui.Row().Style(s.Align(s.Center), s.Gap(2), s.Padding(2), s.Height(28), s.Radius(radControl+1), s.Background(p.chip)).Children(func() {
		for i, lbl := range labels {
			i, lbl := i, lbl
			active := sel != nil && *sel == i
			attrs := []s.Attr{
				s.Height(24), s.Padding(0, 10), s.Radius(radControl - 1),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			}
			fg := p.muted
			if active {
				activeBG := p.card
				if p.dark {
					activeBG = s.Hex("#2C2C30")
				}
				attrs = append(attrs, s.Background(activeBG), s.BorderWidth(1), s.BorderColor(p.border))
				if !p.dark {
					attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(28, 25, 23, 0.05)}))
				}
				fg = p.text
			} else {
				attrs = append(attrs, s.Hover(s.Background(p.hover)))
			}
			ui.ButtonBase().Style(attrs...).Label(lbl).OnClick(func() {
				if sel != nil && *sel != i {
					*sel = i
					if onChange != nil {
						onChange()
					}
				}
			}).Children(func() {
				ui.Text(lbl).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(fg), s.NoWrap(true))
			})
		}
	})
}

// paperOutlineBtn draws a restrained outline button (or solid-ink button when
// solidInk is true), falling back to Mac OS 9 styling when active.
func paperOutlineBtn(text string, solidInk bool) ui.Element {
	if isMac() {
		return macButton(text, solidInk)
	}
	p := pal()
	attrs := []s.Attr{
		s.Height(30), s.Padding(0, 12), s.Radius(radControl + 1),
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
		ui.Text(text).Style(s.FontSize(12.5), s.FontWeight(weight), s.TextColor(fg), s.NoWrap(true))
	})
}

// iconBadge is an icon on a tinted rounded square.
func iconBadge(name string, color s.Color, size float32) ui.Element {
	if isMac() {
		return macBevel(ui.Row().Style(s.Width(size), s.Height(size), s.Background(macWhite), s.Align(s.Center), s.Justify(s.Center)), false).Children(func() {
			widgetIcon(name, size*0.56, macBlack)
		})
	}
	return ui.Row().Style(s.Width(size), s.Height(size), s.Radius(size*0.26), s.Background(color.Alpha(0.11)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		widgetIcon(name, size*0.52, color)
	})
}

// navRow draws one Apple-native sidebar / settings navigation item.
func navRow(key, iconName, label string, active bool, width float32, trailing func(), onClick func()) {
	p := pal()
	icCol, txtCol := p.muted, p.text.Alpha(0.82)
	attrs := []s.Attr{
		s.Width(width), s.Height(32), s.Padding(0, 10), s.Radius(radControl),
		s.Gap(9), s.Align(s.Center), s.Cursor(s.CursorPointer),
	}
	if active {
		icCol, txtCol = p.text, p.text
		attrs = append(attrs, s.Background(p.rowSel))
		if !p.dark {
			attrs = append(attrs, s.BorderWidth(1), s.BorderColor(p.hairline))
		}
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	b := ui.ButtonBase().Key(key).Style(attrs...).Label(label)
	if onClick != nil {
		b = b.OnClick(onClick)
	}
	b.Children(func() {
		buttonIcon(b, iconName, 15, icCol)
		ui.Text(label).Style(s.FontSize(fsBody), s.FontWeight(500), s.TextColor(txtCol), s.SingleLine(true))
		ui.Spacer()
		if trailing != nil {
			trailing()
		}
	})
}

// ghostIconBtn draws a 26x26 borderless hoverable action icon matching Weather Bar.
func ghostIconBtn(svg *ui.SVG, tip string, active bool) ui.Element {
	p := pal()
	attrs := []s.Attr{
		s.Width(26), s.Height(26), s.Radius(7),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.hover)),
	}
	if active {
		attrs = append(attrs, s.Background(p.hover))
	}
	return ui.ButtonBase().Style(attrs...).Label(tip).Tooltip(tip).Children(func() {
		ui.Icon(svg).Style(s.FontSize(14), s.TextColor(p.muted))
	})
}

// elevatedBG returns the Paper & Ink elevated surface color (#FFFFFF light, #242428 dark).
func elevatedBG(p palette) s.Color {
	if p.dark {
		return s.Hex("#242428")
	}
	return p.card
}

// paperPopoverPanel styles a floating popover or context menu container.
func paperPopoverPanel(p palette, panel ui.Element, minW float32) ui.Element {
	if isMac() {
		return macBevel(panel.Style(s.MinWidth(minW), s.Padding(4), s.Gap(2), s.Radius(0), s.Background(macPanel)), false)
	}
	sh := s.RGBA(28, 25, 23, 0.12)
	if p.dark {
		sh = s.RGBA(0, 0, 0, 0.42)
	}
	return panel.Style(
		s.MinWidth(minW), s.Padding(6), s.Gap(2), s.Background(elevatedBG(p)),
		s.Radius(12), s.BorderWidth(1), s.BorderColor(p.border),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: sh}),
	)
}

// paperMenuDivider draws a 1px hairline separator inside floating menus.
func paperMenuDivider(p palette) {
	col := p.hairline
	if isMac() {
		col = macShade
	}
	ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(2, 4), s.Background(col))
}

// paperMenuRow draws a unified menu row with an optional leading icon, checked state, and danger tint.
func paperMenuRow(iconName string, svg *ui.SVG, label string, checked, danger bool) ui.Element {
	p := pal()
	if isMac() {
		fg := macBlack
		if danger {
			fg = p.up
		}
		b := ui.ButtonBase().Style(
			s.Width(s.Fill), s.Height(24), s.Padding(0, 8), s.Gap(6), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(macAccent)),
		).Label(label)
		return b.Children(func() {
			mark := "  "
			if checked {
				mark = "✓"
			}
			ui.Text(mark).Style(s.FontSize(fsSmall), s.TextColor(fg), s.NoWrap(true))
			ui.Text(label).Style(s.FontSize(fsCaption), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
	}
	hoverBG := p.hover
	if danger {
		hoverBG = p.up.Alpha(0.10)
	}
	b := ui.ButtonBase().Style(
		s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Radius(7), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(hoverBG)),
	).Label(label)
	fg, icFg := p.text, p.muted
	if danger {
		fg, icFg = p.up, p.up
	} else if checked {
		fg, icFg = p.accent, p.accent
	}
	leadSVG := svg
	if leadSVG == nil && iconName != "" {
		leadSVG = icon(iconName)
	}
	checkSVG := barui.DefaultIcon("check")
	return b.Children(func() {
		if leadSVG != nil {
			ui.Icon(leadSVG).Style(s.FontSize(13.5), s.TextColor(icFg), s.NoShrink(true))
		} else if checked && checkSVG != nil {
			ui.Icon(checkSVG).Style(s.FontSize(13.5), s.TextColor(p.accent), s.NoShrink(true))
		} else {
			ui.Box().Style(s.Width(13.5), s.Height(13.5), s.NoShrink(true))
		}
		ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		if leadSVG != nil && checked && checkSVG != nil {
			ui.Icon(checkSVG).Style(s.FontSize(12.5), s.TextColor(p.accent), s.NoShrink(true))
		}
	})
}

// popoverMenuRow draws a compact Apple-style menu item inside context/floating popovers.
func popoverMenuRow(label string, checked, danger bool) ui.Element {
	return paperMenuRow("", nil, label, checked, danger)
}

// cardMiniIconBtn renders a unified 24x24 icon button inside card headers and hover capsules.
func cardMiniIconBtn(key string, svg *ui.SVG, tip string, active bool) ui.Element {
	p := pal()
	if isMac() {
		bg, fg := macFace, macBlack
		if active {
			bg, fg = macAccent, macWhite
		}
		b := ui.ButtonBase().Key(key).Style(
			s.Width(22), s.Height(22), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Background(bg), s.Hover(s.Background(macWhite)),
		).Tooltip(tip).Label(tip)
		return macBevel(b, active).Children(func() {
			ui.Icon(svg).Style(s.FontSize(12), s.TextColor(fg))
		})
	}
	fg := p.muted
	attrs := []s.Attr{
		s.Width(24), s.Height(24), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	}
	if active {
		attrs = append(attrs, s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accent.Alpha(0.5)))
		fg = p.accent
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	return ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip).Children(func() {
		ui.Icon(svg).Style(s.FontSize(13), s.TextColor(fg))
	})
}

// paperModal renders a centered Paper & Ink floating dialog over a dimmed backdrop.
// Escape or clicking outside the panel sets *open to false and invokes onClose.
func paperModal(open *bool, onClose func(), width, maxHeight float32, label string, compact bool, build func(panel ui.Element)) {
	p := pal()
	openSig := bindOpenSig(open, onClose)
	ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
		padSide, padY := float32(28), float32(24)
		if compact {
			padSide, padY = 12, 16
		}
		dim := s.RGBA(28, 25, 23, 0.36)
		if p.dark {
			dim = s.RGBA(0, 0, 0, 0.56)
		}
		if isMac() {
			dim = s.RGBA(0, 0, 0, 0.34)
		}
		backdrop.Style(s.Padding(padY, padSide), s.Background(dim))

		pAttrs := []s.Attr{
			s.Width(width), s.MaxWidth(s.Percent(100)),
			s.MaxHeight(s.Percent(94)), s.Overflow(s.Clip),
		}
		if maxHeight > 0 {
			pAttrs = append(pAttrs, s.MaxHeight(maxHeight))
		}
		if isMac() {
			pAttrs = append(pAttrs, s.Radius(0), s.Background(macPanel))
			panel = macBevel(panel.Style(pAttrs...).Label(label), false)
		} else {
			sh := s.RGBA(28, 25, 23, 0.18)
			if p.dark {
				sh = s.RGBA(0, 0, 0, 0.52)
			}
			pAttrs = append(pAttrs,
				s.Radius(radCard), s.Background(elevatedBG(p)),
				s.BorderWidth(1), s.BorderColor(p.border),
				s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: sh}),
			)
			panel = panel.Style(pAttrs...).Label(label)
		}
		panel.Children(func() {
			build(panel)
		})
	})
}

// accentOf is the color a card takes: the first item's or line's color when
// the script gave one, else the app's accent.
func accentOf(res engine.Result, fallback s.Color) s.Color {
	if pb, ok := progressBarOf(res); ok && len(pb.Items) > 0 {
		if pb.Style == "neon" && !hexColor.MatchString(pb.Items[0].Color) {
			return neonPalette[0]
		}
		return parseColor(pb.Items[0].Color, fallback)
	}
	if res.Chart != nil {
		switch res.Chart.Type {
		case "donut":
			if len(res.Chart.Slices) > 0 {
				return parseColor(res.Chart.Slices[0].Color, donutPalette[0])
			}
		case "countdown":
			if len(res.Chart.Countdown) > 0 {
				return parseColor(res.Chart.Countdown[0].Color, fallback)
			}
		case "clock":
			if res.Chart.Clock != nil {
				return parseColor(res.Chart.Clock.Color, fallback)
			}
		case "contrib":
			if res.Chart.Contrib != nil {
				return parseColor(res.Chart.Contrib.Color, s.Hex("#2A7B62"))
			}
		case "candle":
		default:
			if len(res.Chart.Series) > 0 {
				return parseColor(res.Chart.Series[0].Color, fallback)
			}
		}
	}
	return fallback
}

// empty renders a centered empty-state block with icon, title, and description.
func empty(iconName, title, note string) {
	p := pal()
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(36, 20), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Icon(icon(iconName)).Style(s.FontSize(28), s.TextColor(p.faint))
		if title != "" {
			ui.Text(title).Style(s.FontSize(fsHeading), s.FontWeight(600), s.TextColor(p.text), s.TextAlign(s.Center))
		}
		if note != "" {
			ui.Text(note).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.TextAlign(s.Center), s.MaxWidth(360), s.LineHeight(1.45))
		}
	})
}

func loadingBlock(title, note string) {
	p := pal()
	ink := p.text.Alpha(0.86)
	if isMac() {
		ink = macBlack
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(36, 20), s.Gap(10),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		brandLoader(28, ink)
		if title != "" {
			ui.Text(title).Style(s.FontSize(fsHeading), s.FontWeight(600), s.TextColor(p.text), s.TextAlign(s.Center))
		}
		if note != "" {
			ui.Text(note).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.TextAlign(s.Center), s.MaxWidth(360), s.LineHeight(1.45))
		}
	})
}

func formatPct(v float64) string { return fmtFloat(v, 2) + "%" }

func fmtFloat(v float64, decimals int) string {
	return strconv.FormatFloat(v, 'f', decimals, 64)
}
