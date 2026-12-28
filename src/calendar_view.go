package main

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/calendar"
	"scriptboard/src/internal/engine"
)

func isCalendar(ch *engine.Chart) bool { return ch != nil && ch.Type == "calendar" }

func ymdOf(t time.Time) int {
	y, m, d := t.Date()
	return y*10000 + int(m)*100 + d
}

func parseYMD(n int, loc *time.Location) (time.Time, bool) {
	if n < 19000131 || n > 21001231 {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.Local
	}
	y, m, d := n/10000, time.Month((n/100)%100), n%100
	t := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if t.Year() != y || t.Month() != m || t.Day() != d {
		return time.Time{}, false
	}
	return t, true
}

func civilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	loc := t.Location()
	if loc == nil {
		loc = time.Local
	}
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func monthWeeks(month time.Time) int {
	start := int(month.Weekday())
	days := time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, month.Location()).Day()
	n := (start + days + 6) / 7
	if n < 1 {
		return 1
	}
	return n
}

func chosenDay(sel *int, now time.Time) time.Time {
	today := civilDay(now)
	if sel != nil && *sel > 0 {
		if t, ok := parseYMD(*sel, today.Location()); ok {
			return t
		}
	}
	return today
}

func moveSel(sel *int, now time.Time, years, months, days int) {
	if sel == nil {
		return
	}
	n := chosenDay(sel, now).AddDate(years, months, days)
	if _, ok := parseYMD(ymdOf(n), n.Location()); ok {
		*sel = ymdOf(n)
	}
}

// calView is how a month is drawn: a card is a quiet grid, the full page
// turns days into buttons and shows the lunar line under each date.
type calView struct {
	Sel                 *int
	OnChange            func()
	Now                 time.Time
	Height              float32
	Nav, Headers        bool
	Captions, Clickable bool
	Compact             bool
}

var (
	weekdaysCompactZH = []string{"日", "一", "二", "三", "四", "五", "六"}
	weekdaysCompactEN = []string{"S", "M", "T", "W", "T", "F", "S"}
)

func calendarOpts(full bool, h float32) calView {
	return calView{
		Height:    h,
		Nav:       full,
		Headers:   full || h >= 200,
		Captions:  full || h >= 110,
		Clickable: full,
	}
}

func calendarMonth(v calView) ui.Element {
	now := v.Now
	if now.IsZero() {
		now = time.Now()
	}
	today := civilDay(now)
	loc := today.Location()
	chosen := chosenDay(v.Sel, now)
	view := chosen
	month := time.Date(view.Year(), view.Month(), 1, 0, 0, 0, 0, loc)
	lang := curLang()
	p := pal()
	h := v.Height
	notify := func() {
		if v.OnChange != nil {
			v.OnChange()
		}
	}

	if v.Clickable && v.Sel != nil {
		ui.Shortcut(0, ui.KeyLeft, func() { moveSel(v.Sel, now, 0, 0, -1); notify() })
		ui.Shortcut(0, ui.KeyRight, func() { moveSel(v.Sel, now, 0, 0, 1); notify() })
		ui.Shortcut(0, ui.KeyUp, func() { moveSel(v.Sel, now, 0, 0, -7); notify() })
		ui.Shortcut(0, ui.KeyDown, func() { moveSel(v.Sel, now, 0, 0, 7); notify() })
		ui.Shortcut(0, ui.KeyHome, func() { *v.Sel = -1; notify() })
	}

	colGap := float32(8)
	tightDesktop := !v.Compact && !v.Clickable && v.Height > 0 && v.Height < 140
	if v.Compact {
		colGap = 3
	} else if tightDesktop {
		colGap = 4
	}
	colAttrs := []style.Attr{style.Gap(colGap)}
	if h > 0 {
		colAttrs = append(colAttrs, style.Height(h))
	} else {
		colAttrs = append(colAttrs, style.Grow(1))
	}
	col := ui.Column().Key("cal:" + month.Format("2006-01")).Style(colAttrs...)
	return col.Children(func() {
		if v.Nav {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				btn(tr("上月")).OnClick(func() {
					if v.Sel != nil {
						moveSel(v.Sel, now, 0, -1, 0)
						notify()
					}
				})
				ui.Spacer()
				ui.Text(calendar.MonthTitle(month, lang)).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold), style.NoWrap(true))
				ui.Spacer()
				btn(tr("今天")).OnClick(func() {
					if v.Sel != nil {
						*v.Sel = -1
						notify()
					}
				})
				btn(tr("下月")).OnClick(func() {
					if v.Sel != nil {
						moveSel(v.Sel, now, 0, 1, 0)
						notify()
					}
				})
			})
		}
		weeks := 6
		gap := float32(2)
		if v.Compact {
			gap = 1
		} else if tightDesktop {
			gap = 2
		} else if v.Nav || v.Headers {
			gap = 4
		}
		if !v.Nav {
			weeks = monthWeeks(month)
		}
		gridAttrs := []style.Attr{style.Columns(style.Repeat(7, style.Fr(1))), style.Gap(gap), style.Grow(1)}
		if v.Headers {
			tracks := make([]style.Track, 1+weeks)
			tracks[0] = style.FitContent()
			for i := 1; i < len(tracks); i++ {
				tracks[i] = style.Fr(1)
			}
			gridAttrs = append(gridAttrs, style.Rows(style.Tracks(tracks...)))
		} else if h >= 80 || h <= 0 {
			tracks := make([]style.Track, weeks)
			for i := range tracks {
				tracks[i] = style.Fr(1)
			}
			gridAttrs = append(gridAttrs, style.Rows(style.Tracks(tracks...)))
		}
		ui.Box().Style(gridAttrs...).Children(func() {
			if v.Headers {
				switch {
				case v.Compact:
					names := weekdaysCompactZH
					if lang == "en" {
						names = weekdaysCompactEN
					}
					for _, name := range names {
						ui.Text(name).Style(style.FontSize(9.5), style.FontWeight(600), style.TextColor(p.muted), style.TextAlign(style.Center), style.NoWrap(true), style.Padding(0, 0, 1, 0))
					}
				case tightDesktop:
					for _, name := range weekdays {
						ui.Text(tr(name)).Style(style.FontSize(fsTiny), style.FontWeight(600), style.TextColor(p.muted), style.TextAlign(style.Center), style.NoWrap(true), style.Padding(0, 0, 2, 0))
					}
				default:
					for _, name := range weekdays {
						ui.Text(tr(name)).Style(style.FontSize(fsTiny), style.FontWeight(600), style.TextColor(p.muted), style.TextAlign(style.Center), style.NoWrap(true), style.Padding(0, 0, 4, 0))
					}
				}
			}
			start := int(month.Weekday())
			for r := 0; r < weeks; r++ {
				for col := 0; col < 7; col++ {
					dayNum := r*7 + col - start + 1
					cell := month.AddDate(0, 0, dayNum-1)
					calendarCell(cell, month, today, chosen, v)
				}
			}
		})
	})
}

func calendarCell(cell, month, today, chosen time.Time, v calView) {
	p := pal()
	inMonth := cell.Month() == month.Month() && cell.Year() == month.Year()
	iso := cell.Format("2006-01-02")
	isToday := cell.Equal(today)
	isChosen := v.Clickable && cell.Equal(chosen)
	day := calendar.Lookup(cell)
	fg := p.text
	switch {
	case !inMonth:
		fg = p.faint
	case isToday:
		fg = p.accent
	case len(day.Holidays) > 0:
		fg = p.accent
	}

	boxRad := float32(8)
	if v.Compact {
		boxRad = 5
	}
	if isMac() {
		boxRad = 0
	}
	boxAttrs := []style.Attr{style.Radius(boxRad)}
	if isToday {
		if isMac() {
			boxAttrs = append(boxAttrs, style.Background(macSelection), style.BorderWidth(1), style.BorderColor(macBlack))
		} else {
			boxAttrs = append(boxAttrs, style.Background(p.accentSoft))
		}
	} else if isChosen {
		boxAttrs = append(boxAttrs, style.Background(p.chip))
	}
	if isChosen {
		boxAttrs = append(boxAttrs, style.BorderWidth(1.5), style.BorderColor(p.accent))
	}
	ui.Column().Style(boxAttrs...).Children(func() {
		face := func() {
			calendarCellFace(cell, day, fg, inMonth, isToday, v)
		}
		if v.Clickable && v.Sel != nil {
			bAttrs := []style.Attr{style.Width(style.Fill), style.Height(style.Fill), style.Radius(boxRad), style.Cursor(style.CursorPointer)}
			if !isToday && !isChosen {
				bAttrs = append(bAttrs, style.Hover(style.Background(p.hover)))
			}
			b := ui.ButtonBase().Key("cal-day-" + iso).Style(bAttrs...).Label(iso)
			b.OnClick(func() {
				*v.Sel = ymdOf(cell)
				if v.OnChange != nil {
					v.OnChange()
				}
			})
			b.Children(face)
			return
		}
		face()
	})
}

func calendarCellFace(cell time.Time, day calendar.Day, fg style.Color, inMonth, isToday bool, v calView) {
	p := pal()
	showCaption := inMonth && v.Captions
	numSize := fsTiny
	if v.Captions || v.Clickable {
		numSize = fsBody
	}
	capSize := fsTiny
	padY, padX := float32(4), float32(2)
	cellGap := float32(1)
	tightDesktop := !v.Compact && !v.Clickable && v.Height > 0 && v.Height < 140
	switch {
	case v.Compact:
		numSize = 10.5
		padY, padX = 1, 0
		cellGap = 0
	case tightDesktop:
		numSize = 11.5
		capSize = 9
		padY, padX = 0, 1
		cellGap = 0
	}
	caption := ""
	if showCaption {
		caption = day.CellCaption(curLang())
	}
	ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(cellGap), style.Padding(padY, padX)).Children(func() {
		nAttrs := []style.Attr{style.FontSize(numSize), style.LineHeight(1.12), style.TextColor(fg), style.TextAlign(style.Center), style.NoWrap(true)}
		if isToday {
			nAttrs = append(nAttrs, style.FontWeight(style.Bold))
		}
		ui.Text(strconv.Itoa(cell.Day())).Style(nAttrs...)
		if caption == "" {
			return
		}
		capColor := p.faint
		if len(day.Holidays) > 0 && !day.Holidays[0].Term {
			capColor = p.accent
		} else if len(day.Holidays) > 0 {
			capColor = p.muted
		}
		if !inMonth {
			capColor = p.faint
		}
		capAttrs := []style.Attr{style.FontSize(capSize), style.LineHeight(1.05), style.TextColor(capColor), style.TextAlign(style.Center), style.NoWrap(true)}
		if len(day.Holidays) > 0 {
			capAttrs = append(capAttrs, style.FontWeight(600))
		}
		ui.Text(caption).Style(capAttrs...)
	})
}

// calendarDetail is the panel of the chosen day: its lunar date and holidays.
func calendarDetail(sel *int, now time.Time) ui.Element {
	if now.IsZero() {
		now = time.Now()
	}
	chosen := chosenDay(sel, now)
	lang := curLang()
	day := calendar.Lookup(chosen)
	p := pal()
	return ui.Column().Style(style.Gap(12), style.Padding(20), style.Radius(12), style.Background(p.chip)).Children(func() {
		ui.Row().Style(style.Align(style.End), style.Gap(12)).Children(func() {
			nAttrs := []style.Attr{style.FontSize(44), style.FontWeight(style.Bold), style.NoWrap(true)}
			if len(day.Holidays) > 0 {
				nAttrs = append(nAttrs, style.TextColor(p.accent))
			}
			ui.Text(strconv.Itoa(chosen.Day())).Style(nAttrs...)
			ui.Column().Style(style.Gap(2)).Children(func() {
				ui.Text(day.WeekdayName(lang)).Style(style.FontSize(fsSmall), style.FontWeight(600), style.TextColor(p.muted), style.NoWrap(true))
				ui.Text(calendar.MonthTitle(chosen, lang)).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.NoWrap(true))
			})
		})
		ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(p.hairline))
		if day.Valid {
			ui.Text(day.LunarLine(lang)).Style(style.FontSize(fsBody))
			if z := zodiacLine(day, lang); z != "" {
				ui.Text(z).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
			}
		}
		if len(day.Holidays) == 0 {
			ui.Text(calendar.EmptyHoliday(lang)).Style(style.FontSize(fsSmall), style.TextColor(p.faint))
			return
		}
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			for _, h := range day.Holidays {
				fg, bg := p.accent, p.accentSoft
				if h.Term {
					fg, bg = p.text, p.hover
				}
				ui.Text(h.Name(lang)).Style(style.FontSize(fsSmall), style.FontWeight(600), style.TextColor(fg), style.Padding(5, 10), style.Radius(8), style.Background(bg))
			}
		})
	})
}

func zodiacLine(day calendar.Day, lang string) string {
	z := day.Zodiac(lang)
	if z == "" {
		return ""
	}
	gz := day.YearGZ(lang)
	switch lang {
	case langZH:
		if gz != "" {
			return gz + "年 · 生肖" + z
		}
		return "生肖 · " + z
	case langJA:
		if gz != "" {
			return gz + "年 · 十二支 " + z
		}
		return "十二支 · " + z
	case langRU:
		if gz != "" {
			return gz + " · Год " + z
		}
		return "Год " + z
	default:
		if gz != "" {
			return gz + " · Year of the " + z
		}
		return "Year of the " + z
	}
}

func calFullH(a *app, compact bool) float32 {
	var hostH float32
	if a != nil {
		hostH = a.height
	}
	return calFullHFor(hostH, compact)
}

func calFullHFor(hostH float32, compact bool) float32 {
	if compact {
		return 300
	}
	h := float32(420)
	if hostH > 0 {
		h = max(360, hostH-240)
	}
	return min(h, 560)
}

// calendarPage is the full-screen calendar: the month on the left, the
// chosen day on the right, with no chart chrome.
func (a *app) calendarPage(sel *int, compact bool) {
	a.calendarPageIn(sel, a.contentW(), a.height, compact)
}

func (a *app) calendarPageIn(sel *int, availW, availH float32, compact bool) {
	now := a.now()
	w := availW
	if w <= 0 {
		w = a.contentW()
	}
	hHost := availH
	if hHost <= 0 {
		if c := ui.Current(); c != nil {
			hHost = c.Size().Peek().Height
		}
	}
	if hHost <= 0 {
		hHost = a.height
	}
	side := !compact && w >= 760
	h := calFullHFor(hHost, compact)
	v := calView{Sel: sel, OnChange: a.bump, Now: now, Height: h, Nav: true, Headers: true, Captions: true, Clickable: true}
	card().Style(style.Padding(compactPad(compact)), style.Gap(gapItem)).Children(func() {
		if side {
			ui.Row().Style(style.Align(style.Stretch), style.Gap(20)).Children(func() {
				calendarMonth(v).Style(style.Grow(1), style.MinWidth(0))
				calendarDetail(sel, now).Style(style.Width(300), style.NoShrink(true))
			})
			return
		}
		calendarMonth(v)
		calendarDetail(sel, now)
	})
}

// calendarHomeCard draws the month itself on a home card, not a headline
// number with a spark under it.
func (a *app) calendarHomeCard(size int, s, availH, innerW float32) {
	now := a.now()
	lang := curLang()
	day := calendar.Lookup(now)
	p := pal()
	if size == sizeMini {
		ui.Spacer()
		ui.Text(strconv.Itoa(day.Time.Day())).Style(style.FontSize(clampF(44*s, 28, 60)), style.FontWeight(style.Bold), style.SingleLine(true), style.Ellipsis("…"))
		return
	}
	if size == 0 {
		ui.Text(strconv.Itoa(day.Time.Day())).Style(style.FontSize(clampF(30*s, 22, 44)), style.FontWeight(style.Bold), style.NoWrap(true))
		ui.Text(day.Headline(lang)).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		return
	}
	narrow := innerW > 0 && innerW < 220
	if narrow {
		sub := day.LunarDate(lang)
		if sub == "" {
			sub = day.WeekdayName(lang)
		}
		ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
			ui.Text(calendar.MonthTitle(now, lang)).Style(style.FontSize(11.5), style.FontWeight(600), style.NoWrap(true), style.NoShrink(true))
			ui.Spacer()
			ui.Row().Style(style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
				ui.Text(sub).Style(style.FontSize(10), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
			})
		})
		gridH := max(96, availH-24)
		calendarMonth(calView{
			Now:      now,
			Height:   gridH,
			Headers:  true,
			Captions: false,
			Compact:  true,
		})
		return
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text(calendar.MonthTitle(now, lang)).Style(style.FontSize(fsSmall), style.FontWeight(600), style.NoWrap(true), style.NoShrink(true))
		ui.Spacer()
		ui.Row().Style(style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
			ui.Text(day.Headline(lang)).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		})
	})
	gridH := max(96, availH-26)
	calendarMonth(calView{
		Now:      now,
		Height:   gridH,
		Headers:  true,
		Captions: true,
	})
}

// calendarPreview is the editor's live month: days are buttons, and the
// chosen day has its lunar line and holidays under the grid.
func (a *app) calendarPreview(sel *int, h float32) {
	now := a.now()
	calendarMonth(calView{
		Sel: sel, OnChange: a.bump, Now: now, Height: h,
		Nav: true, Headers: true, Captions: true, Clickable: true,
	})
	calendarDetail(sel, now)
}
