package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"scriptboard/src/internal/engine"
)

// Six rich non-plot component types:
//   - donut:     multi-slice share breakdown with center total and legend
//   - checklist: task / habit list with completion circles and badges
//   - kv:        key-value status panel with status dots and pills
//   - countdown: target date countdown / anniversary with optional progress bar
//   - clock:     analog dial (with optional neon glow), digital or world clock
//   - contrib:   7-row GitHub-style activity / habit contribution grid
//
// None of these (nor progressBar / progress / progressRing) show plot chart
// style pickers, 大图 toggles or hover crosshair readouts.

func isDonut(ch *engine.Chart) bool     { return ch != nil && ch.Type == "donut" }
func isChecklist(ch *engine.Chart) bool { return ch != nil && ch.Type == "checklist" }
func isKV(ch *engine.Chart) bool        { return ch != nil && ch.Type == "kv" }
func isCountdown(ch *engine.Chart) bool { return ch != nil && ch.Type == "countdown" }
func isClock(ch *engine.Chart) bool     { return ch != nil && ch.Type == "clock" }
func isContrib(ch *engine.Chart) bool   { return ch != nil && ch.Type == "contrib" }

// isWidget reports whether ch is one of the non-plot widget components drawn by
// this file.
func isWidget(ch *engine.Chart) bool {
	return isDonut(ch) || isChecklist(ch) || isKV(ch) || isCountdown(ch) || isClock(ch) || isContrib(ch)
}

// isPlotChart reports whether ch is a coordinate plot (line, dot, candle,
// combo, panels) that supports chart styles (折线/面积/柱状…), 大图 and
// hover crosshairs. progressBar and all widget components return false.
func isPlotChart(ch *engine.Chart) bool {
	if ch == nil {
		return false
	}
	switch ch.Type {
	case "", "line", "dot", "candle", "combo", "panels":
		return true
	}
	return false
}

// hasChartDetail reports whether Detail(...) should be shown under ch.
// progressBar, progress, progressRing and non-interactive widgets have none.
func hasChartDetail(ch *engine.Chart) bool {
	return isPlotChart(ch) || isCalendar(ch)
}

// readableTextColor adapts text and chip ink colors for dark or light surfaces
// while keeping vibrant neon accents vivid when contrast permits.
func readableTextColor(col style.Color, dark bool) style.Color {
	return adaptTextColor(col, dark)
}

// widgetView draws any of the six widget components in this file.
func widgetView(ch *engine.Chart, h float32, sel *int, full bool, now time.Time, limit int) ui.Element {
	return widgetViewWith(nil, "", ch, "", 0, h, sel, full, now, limit)
}

// widgetViewWith draws a widget component with optional app context, script ID,
// and runtime sub-style override (for interactive checklist toggles, KV copy
// feedback, donut slice selection, and clock style switching).
func widgetViewWith(a *app, scriptID string, ch *engine.Chart, subStyle string, width, h float32, sel *int, full bool, now time.Time, limit int) ui.Element {
	if now.IsZero() {
		now = time.Now()
	}
	switch ch.Type {
	case "donut":
		if subStyle == "classic" || subStyle == "matrix" {
			cp := *ch
			var d engine.DonutStyle
			if ch.Donut != nil {
				d = *ch.Donut
			}
			if subStyle == "classic" {
				d.Style = ""
			} else {
				d.Style = subStyle
			}
			cp.Donut = &d
			ch = &cp
		}
		return donutWidgetView(a, ch, width, h, sel, full)
	case "checklist":
		return checklistViewWith(a, scriptID, ch.Checklist, limit, full)
	case "kv":
		return kvViewWith(a, ch.KV, width, limit, full)
	case "countdown":
		return countdownView(ch.Countdown, now, width, limit, full)
	case "clock":
		spec := ch.Clock
		if subStyle == "analog" || subStyle == "digital" || subStyle == "matrix" || subStyle == "world" {
			var cp engine.ClockSpec
			if spec != nil {
				cp = *spec
			}
			cp.Style = subStyle
			spec = &cp
		}
		return clockView(spec, now, width, h, full)
	case "contrib":
		spec := ch.Contrib
		if spec != nil && (subStyle == "classic" || subStyle == "matrix") {
			cp := *spec
			if subStyle == "classic" {
				cp.Style = ""
			} else {
				cp.Style = subStyle
			}
			spec = &cp
		}
		return contribView(a, spec, width, sel, full)
	}
	return ui.Text("")
}

// ---------------------------------------------------------------------------
// 1. donut: multi-slice share breakdown
// ---------------------------------------------------------------------------

var donutPalette = []style.Color{
	style.Hex("#23537A"), style.Hex("#2A7B62"), style.Hex("#C26D2D"),
	style.Hex("#B84A4A"), style.Hex("#5B5F97"), style.Hex("#3D7A80"), style.Hex("#8C6A5D"),
}

func donutWidgetView(a *app, ch *engine.Chart, width, h float32, sel *int, full bool) ui.Element {
	p := pal()
	var items []engine.Slice
	total := 0.0
	for _, sl := range ch.Slices {
		if sl.Value > 0 {
			items = append(items, sl)
			total += sl.Value
		}
	}
	if len(items) == 0 {
		return ui.Text(tr("暂无分布数据")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	var st engine.DonutStyle
	if ch.Donut != nil {
		st = *ch.Donut
	}
	thick := st.Thickness
	if thick <= 0 {
		thick = 0.26
	}
	thick = clampF(thick, 0.12, 0.45)

	narrow := !full && width > 0 && width < 210
	d := clampF(h*0.86, 92, 210)
	if narrow {
		d = clampF(min(h*0.56, width*0.54), 58, 86)
	} else if !full {
		d = clampF(h*0.95, 92, 148)
	}
	activeIdx := -1
	if full && sel != nil && *sel >= 0 && *sel < len(items) {
		activeIdx = *sel
	}
	center := st.Center
	centerSub := st.Sub
	if activeIdx >= 0 {
		it := items[activeIdx]
		center = fmt.Sprintf("%.0f%%", math.Round(it.Value/total*100))
		centerSub = it.Name
	} else if center == "" {
		center = formatAmount(total)
	}
	centerFS := clampF(d*0.17, 11, 22)
	if n := len([]rune(center)); n >= 6 {
		centerFS = clampF(d*0.13, 10, 18)
	} else if n >= 5 {
		centerFS = clampF(d*0.145, 10.5, 20)
	}
	isMatrix := st.Style == "matrix"
	vals := make([]float64, len(items))
	cols := make([]style.Color, len(items))
	for i, it := range items {
		vals[i] = it.Value
		defCol := donutPalette[i%len(donutPalette)]
		if isMatrix {
			defCol = matrixPalette[i%len(matrixPalette)]
		}
		cols[i] = adaptAccentColor(parseColor(it.Color, defCol), p.dark || isMatrix)
	}
	maxLegend := len(items)
	if narrow && maxLegend > 3 {
		maxLegend = 3
	} else if !full && maxLegend > 4 {
		maxLegend = 4
	}
	rowGap := float32(18)
	legendMinW := float32(110)
	if narrow {
		rowGap = 8
		legendMinW = 0
	} else if width > 0 && width < 340 {
		rowGap = 12
		legendMinW = 96
	}
	return ui.Row().Style(style.Align(style.Center), style.Gap(rowGap), style.Wrap(true)).Children(func() {
		ui.Column().Style(style.Width(d), style.Height(d), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).
			Draw(func(pt *ui.Painter, r ui.Rect) {
				if isMatrix {
					paintMatrixDonut(pt, r, vals, cols, thick, activeIdx)
					return
				}
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				outer := min(r.W, r.H)/2 - 5
				inner := outer * (1 - thick)
				slices := chart.Pie(vals, 0.016)
				for i, sl := range slices {
					col := cols[i]
					outR := outer
					if activeIdx >= 0 {
						if i == activeIdx {
							outR = outer + 3.5
						} else {
							col = col.Alpha(0.38)
						}
					}
					if st.Neon || i == activeIdx {
						pt.FillPath(chart.Sector(cx, cy, inner-2, outR+2.5, sl), cols[i].Alpha(0.24))
					}
					pt.FillPath(chart.Sector(cx, cy, inner, outR, sl), col)
				}
			}).Children(func() {
			tAttrs := []style.Attr{style.FontSize(centerFS), style.FontWeight(700), style.SingleLine(true), style.Ellipsis("…")}
			if isMatrix {
				tAttrs = append(tAttrs, style.TextColor(style.Hex("#F8FAFC")))
			}
			ui.Text(center).Style(tAttrs...)
			if centerSub != "" {
				subColor := p.muted
				if isMatrix {
					subColor = style.Hex("#94A3B8")
				}
				ui.Text(centerSub).Style(style.FontSize(fsTiny), style.TextColor(subColor), style.SingleLine(true), style.Ellipsis("…"))
			}
		})
		ui.Column().Style(style.Gap(4), style.Grow(1), style.MinWidth(legendMinW)).Children(func() {
			for i := 0; i < maxLegend; i++ {
				i := i
				it := items[i]
				pct := it.Value / total * 100
				rowAttrs := []style.Attr{style.Align(style.Center), style.Gap(6), style.Padding(3, 4), style.Radius(6)}
				if full && sel != nil {
					if i == activeIdx {
						rowAttrs = append(rowAttrs, style.Background(p.rowSel))
					} else {
						rowAttrs = append(rowAttrs, style.Hover(style.Background(p.hover)))
					}
					rowAttrs = append(rowAttrs, style.Cursor(style.CursorPointer))
				}
				built := ui.Row().Style(rowAttrs...).Children(func() {
					ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(cols[i]), style.NoShrink(true))
					ui.Text(it.Name).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
					valStr := trimNum(it.Value) + it.Unit
					ui.Textf("%s · %.0f%%", valStr, math.Round(pct)).Style(style.FontSize(fsSmall), style.FontWeight(600), style.NoWrap(true), style.NoShrink(true))
				})
				if full && sel != nil {
					built.OnClick(func() {
						if *sel == i {
							*sel = -1
						} else {
							*sel = i
						}
						if a != nil {
							a.bump()
						}
					})
				}
			}
			if len(items) > maxLegend {
				ui.Textf(tr("另外 %d 项"), len(items)-maxLegend).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
			}
		})
	})
}

// ---------------------------------------------------------------------------
// 2. checklist: task / habit check list
// ---------------------------------------------------------------------------

func checklistView(items []engine.CheckItem, limit int) ui.Element {
	return checklistViewWith(nil, "", items, limit, false)
}

func checklistViewWith(a *app, scriptID string, items []engine.CheckItem, limit int, interactive bool) ui.Element {
	p := pal()
	if len(items) == 0 {
		return ui.Text(tr("暂无待办项")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	isDone := func(idx int, orig bool) bool {
		if a != nil && scriptID != "" && a.checkOverrides != nil {
			if m := a.checkOverrides[scriptID]; m != nil {
				if v, ok := m[idx]; ok {
					return v
				}
			}
		}
		return orig
	}
	done := 0
	for i, it := range items {
		if isDone(i, it.Done) {
			done++
		}
	}
	shown, more := items, 0
	if limit > 0 && len(items) > limit {
		shown, more = items[:limit], len(items)-limit
	}
	return ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			pct := float64(done) / float64(len(items)) * 100
			chip(fmt.Sprintf(tr("已完成 %d / %d · %.0f%%"), done, len(items), math.Round(pct)), p.text, p.chip)
		})
		for i, it := range shown {
			i, it := i, it
			checked := isDone(i, it.Done)
			col := adaptAccentColor(parseColor(it.Color, p.down), p.dark)
			rowAttrs := []style.Attr{style.Align(style.Center), style.Gap(9), style.Padding(3, 4), style.Radius(6)}
			if interactive && a != nil && scriptID != "" {
				rowAttrs = append(rowAttrs, style.Hover(style.Background(p.hover)), style.Cursor(style.CursorPointer))
			}
			built := ui.Row().Style(rowAttrs...).Children(func() {
				if checked {
					ui.Row().Style(style.Width(18), style.Height(18), style.Radius(9), style.Background(col), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text("✓").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(onColor(col)), style.NoWrap(true))
					})
				} else {
					ui.Box().Style(style.Width(18), style.Height(18), style.Radius(9), style.BorderWidth(1.5), style.BorderColor(p.border), style.NoShrink(true))
				}
				ui.Column().Style(style.Gap(1), style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
					tAttrs := []style.Attr{style.FontSize(fsSmall), style.SingleLine(true), style.Ellipsis("…")}
					if checked {
						tAttrs = append(tAttrs, style.TextColor(p.muted))
					} else {
						tAttrs = append(tAttrs, style.FontWeight(500))
					}
					ui.Text(it.Label).Style(tAttrs...)
					if it.Note != "" {
						ui.Text(it.Note).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.SingleLine(true), style.Ellipsis("…"))
					}
				})
				if it.Badge != "" {
					bc := adaptTextColor(parseColor(it.Color, p.muted), p.dark)
					chip(it.Badge, bc, bc.Alpha(0.10)).Style(style.NoShrink(true))
				}
			})
			if interactive && a != nil && scriptID != "" {
				built.OnClick(func() {
					if a.checkOverrides == nil {
						a.checkOverrides = map[string]map[int]bool{}
					}
					if a.checkOverrides[scriptID] == nil {
						a.checkOverrides[scriptID] = map[int]bool{}
					}
					a.checkOverrides[scriptID][i] = !checked
					a.bump()
				})
			}
		}
		if more > 0 {
			ui.Textf(tr("另外 %d 项"), more).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
		}
	})
}

// ---------------------------------------------------------------------------
// 3. kv: key-value status panel
// ---------------------------------------------------------------------------

func kvStatusColor(p palette, status, custom string) (style.Color, bool) {
	if col, ok := parseCustomColor(custom); ok {
		return adaptAccentColor(col, p.dark), true
	}
	switch status {
	case "ok":
		return p.down, true
	case "warn":
		return p.warn, true
	case "err":
		return p.up, true
	case "info":
		return p.accent, true
	}
	return style.Color{}, false
}

func kvView(items []engine.KVItem, limit int, full bool) ui.Element {
	return kvViewWith(nil, items, 0, limit, full)
}

func kvViewWith(a *app, items []engine.KVItem, width float32, limit int, full bool) ui.Element {
	p := pal()
	if len(items) == 0 {
		return ui.Text(tr("暂无指标")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	shown, more := items, 0
	if limit > 0 && len(items) > limit {
		shown, more = items[:limit], len(items)-limit
	}
	narrow := !full && width > 0 && width < 210
	rowPadY, rowPadX := float32(10), float32(6)
	rowGap := float32(10)
	valFS := fsBody
	if !full {
		rowPadY, rowPadX = 4.5, 2
	}
	if narrow {
		rowGap = 6
		valFS = 12
	}
	return ui.Column().Style(style.Gap(0)).Children(func() {
		for i, it := range shown {
			it := it
			rowAttrs := []style.Attr{style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPadY, rowPadX), style.Radius(6)}
			if i > 0 {
				rowAttrs = append(rowAttrs, style.BorderWidth(1, 0, 0, 0), style.BorderColor(p.hairline))
			}
			if full {
				rowAttrs = append(rowAttrs, style.Hover(style.Background(p.hover)), style.Cursor(style.CursorPointer))
			}
			col, hasDot := kvStatusColor(p, it.Status, it.Color)
			built := ui.Row().Style(rowAttrs...).Children(func() {
				if hasDot {
					ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(col), style.NoShrink(true))
				}
				ui.Column().Style(style.Gap(1), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
					ui.Text(it.Label).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
					if it.Sub != "" && (full || (limit != 1 && len(shown) <= 2)) {
						ui.Text(it.Sub).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.SingleLine(true), style.Ellipsis("…"))
					}
				})
				if it.Badge != "" {
					bc := p.accent
					if hasDot {
						bc = adaptTextColor(col, p.dark)
					}
					chip(it.Badge, bc, bc.Alpha(0.10)).Style(style.NoShrink(true))
				}
				vtAttrs := []style.Attr{style.FontSize(valFS), style.FontWeight(650), style.FontFeatures("tnum"), style.NoWrap(true), style.NoShrink(true)}
				if hasDot && (it.Status == "err" || it.Status == "warn") {
					vtAttrs = append(vtAttrs, style.TextColor(adaptTextColor(col, p.dark)))
				}
				ui.Text(it.Value).Style(vtAttrs...)
			})
			if full {
				built.OnClick(func() {
					copyText(it.Value)
					if a != nil {
						a.status = tr("已复制：") + it.Value
						a.bump()
					}
				})
			}
		}
		if more > 0 {
			ui.Textf(tr("另外 %d 项"), more).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Padding(3, 0, 0, 0))
		}
	})
}

// ---------------------------------------------------------------------------
// 4. countdown: target date countdown / anniversary with optional progress bar
// ---------------------------------------------------------------------------

func parseTargetTime(s string, loc *time.Location) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.Local
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > 1e11 {
			return time.UnixMilli(n).In(loc), true
		}
		return time.Unix(n, 0).In(loc), true
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if layout == time.RFC3339 {
			if t, err := time.Parse(layout, s); err == nil {
				return t.In(loc), true
			}
			continue
		}
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func countdownParts(now, target time.Time) (days int, hours int, mins int, past bool) {
	diff := target.Sub(now)
	if diff < 0 {
		past = true
		diff = -diff
	}
	totalMins := int(diff.Minutes())
	days = totalMins / (60 * 24)
	rem := totalMins % (60 * 24)
	hours = rem / 60
	mins = rem % 60
	return days, hours, mins, past
}

func shortDateRange(start, target string) string {
	parse := func(raw string) (time.Time, bool) {
		raw = strings.TrimSpace(raw)
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
			if t, err := time.Parse(layout, raw); err == nil {
				return t, true
			}
		}
		return time.Time{}, false
	}
	st, ok1 := parse(start)
	tg, ok2 := parse(target)
	if !ok1 || !ok2 {
		return start + " → " + target
	}
	if st.Month() == 1 && st.Day() == 1 && tg.Month() == 1 && tg.Day() == 1 {
		return fmt.Sprintf("%d → %d", st.Year(), tg.Year())
	}
	if st.Year() == tg.Year() {
		return st.Format("01-02") + " → " + tg.Format("01-02")
	}
	return st.Format("06.01") + " → " + tg.Format("06.01")
}

func countdownView(items []engine.CountdownItem, now time.Time, width float32, limit int, full bool) ui.Element {
	p := pal()
	if len(items) == 0 {
		return ui.Text(tr("暂无倒计时")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	shown, more := items, 0
	if limit > 0 && len(items) > limit {
		shown, more = items[:limit], len(items)-limit
	}
	narrow := !full && width > 0 && width < 210
	// Single-item hero layout: clean hairline-divided Swiss typographic columns + slim progress bar.
	if len(shown) == 1 && more == 0 {
		it := shown[0]
		target, ok := parseTargetTime(it.Target, now.Location())
		if !ok {
			return ui.Text(tr("目标日期格式不对")).Style(style.FontSize(fsSmall), style.TextColor(p.up))
		}
		days, hrs, mins, past := countdownParts(now, target)
		tag := tr("距离目标")
		if past {
			tag = tr("已过去")
		} else if days == 0 && hrs == 0 && mins == 0 {
			tag = tr("就是今天")
		}
		numFS := float32(26)
		divH := float32(26)
		colMinW := float32(48)
		colGap := float32(14)
		rowGap := float32(14)
		titleFS := fsBody
		topGap := float32(8)
		if full {
			numFS = 38
			divH = 34
			colMinW = 72
			rowGap = 24
			titleFS = fsHeading
		} else if narrow {
			titleFS = 12.5
			topGap = 6
			colGap = 10
		}
		return ui.Column().Style(style.Gap(colGap)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(topGap)).Children(func() {
				ui.Text(it.Label).Style(style.FontSize(titleFS), style.FontWeight(600), style.TextColor(p.text), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
				tagEl := ui.Row().Style(style.Padding(2, 8), style.Radius(6), style.Background(p.chip), style.Align(style.Center), style.NoShrink(true))
				if isMac() {
					tagEl = ui.Row().Style(style.Padding(1, 7), style.Radius(0), style.Background(macWhite), style.BorderWidth(1), style.BorderColor(macShade), style.Align(style.Center), style.NoShrink(true))
				}
				tagEl.Children(func() {
					ui.Text(tag).Style(style.FontSize(10.5), style.FontWeight(550), style.TextColor(p.muted), style.NoWrap(true))
				})
			})
			if narrow {
				ui.Row().Style(style.Width(style.Fill), style.Gap(4), style.Align(style.Center)).Children(func() {
					unitCol := func(val int, unit string) {
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1), style.Align(style.Center)).Children(func() {
							ui.Textf("%d", val).Style(style.FontSize(17), style.FontWeight(350), style.LetterSpacing(-0.5), style.FontFeatures("tnum"), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
							ui.Text(unit).Style(style.FontSize(10.5), style.TextColor(p.muted), style.NoWrap(true))
						})
					}
					unitCol(days, tr("天"))
					ui.Box().Style(style.Width(1), style.Height(22), style.Background(p.hairline), style.NoShrink(true))
					unitCol(hrs, tr("时"))
					ui.Box().Style(style.Width(1), style.Height(22), style.Background(p.hairline), style.NoShrink(true))
					unitCol(mins, tr("分"))
				})
			} else {
				ui.Row().Style(style.Gap(rowGap), style.Align(style.Center)).Children(func() {
					unitCol := func(val int, unit string) {
						ui.Column().Style(style.MinWidth(colMinW), style.Gap(2), style.Align(style.Center)).Children(func() {
							ui.Textf("%d", val).Style(style.FontSize(numFS), style.FontWeight(350), style.LetterSpacing(-0.8), style.FontFeatures("tnum"), style.TextColor(p.text), style.NoWrap(true))
							ui.Text(unit).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.NoWrap(true))
						})
					}
					unitCol(days, tr("天"))
					ui.Box().Style(style.Width(1), style.Height(divH), style.Background(p.hairline), style.NoShrink(true))
					unitCol(hrs, tr("时"))
					ui.Box().Style(style.Width(1), style.Height(divH), style.Background(p.hairline), style.NoShrink(true))
					unitCol(mins, tr("分"))
				})
			}
			if start, ok := parseTargetTime(it.Start, now.Location()); ok && target.After(start) {
				total := target.Sub(start).Seconds()
				elapsed := clampF(float32(now.Sub(start).Seconds()/total*100), 0, 100)
				st := it.Style
				if st == "" {
					st = "solid"
				}
				rangeName := it.Start + " → " + it.Target
				if narrow {
					rangeName = shortDateRange(it.Start, it.Target)
				}
				pb := &engine.ProgressBar{
					BarStyle: engine.BarStyle{Style: st, Height: 5},
					Items:    []engine.Progress{{Name: rangeName, Value: float64(elapsed), Max: 0, Color: it.Color, To: it.To}},
				}
				progressBarView(pb, 1)
			} else if it.Note != "" || full {
				sub := target.Format("2006-01-02")
				if it.Note != "" {
					sub += " · " + it.Note
				}
				ui.Text(sub).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
			}
		})
	}

	// Multi-item list layout.
	return ui.Column().Style(style.Gap(8)).Children(func() {
		for _, it := range shown {
			target, ok := parseTargetTime(it.Target, now.Location())
			col := adaptAccentColor(parseColor(it.Color, p.accent), p.dark)
			badgeText := "—"
			if ok {
				days, hrs, _, past := countdownParts(now, target)
				switch {
				case !past && days == 0:
					badgeText = fmt.Sprintf(tr("%d 小时"), max(hrs, 1))
				case !past:
					badgeText = fmt.Sprintf(tr("剩 %d 天"), days)
				case days == 0:
					badgeText = tr("今天")
				default:
					badgeText = fmt.Sprintf(tr("已过 %d 天"), days)
				}
			}
			ui.Column().Style(style.Gap(4)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Box().Style(style.Width(6), style.Height(18), style.Radius(3), style.Background(col), style.NoShrink(true))
					ui.Column().Style(style.Gap(1), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
						ui.Text(it.Label).Style(style.FontSize(fsSmall), style.FontWeight(550), style.SingleLine(true), style.Ellipsis("…"))
						sub := it.Target
						if it.Note != "" {
							sub += " · " + it.Note
						}
						ui.Text(sub).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.SingleLine(true), style.Ellipsis("…"))
					})
					chip(badgeText, readableTextColor(col, p.dark), col.Alpha(0.14)).Style(style.NoShrink(true))
				})
				if start, ok2 := parseTargetTime(it.Start, now.Location()); ok && ok2 && target.After(start) {
					elapsed := clampF(float32(now.Sub(start).Seconds()/target.Sub(start).Seconds()*100), 0, 100)
					st := it.Style
					if st == "" {
						st = "solid"
					}
					pb := &engine.ProgressBar{
						BarStyle: engine.BarStyle{Style: st, Height: 4, HideLabel: true},
						Items:    []engine.Progress{{Value: float64(elapsed), Max: 100, Color: it.Color, To: it.To}},
					}
					progressBarView(pb, 1)
				}
			})
		}
		if more > 0 {
			ui.Textf(tr("另外 %d 项"), more).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
		}
	})
}

// ---------------------------------------------------------------------------
// 5. clock: analog dial / digital / world clock
// ---------------------------------------------------------------------------

func zoneDuration(offset float64) time.Duration {
	if math.Abs(offset) > 14 {
		return time.Duration(offset) * time.Minute
	}
	return time.Duration(math.Round(offset*60)) * time.Minute
}

func zoneOffsetLabel(offset float64) string {
	mins := int(math.Round(zoneDuration(offset).Minutes()))
	sign := "+"
	if mins < 0 {
		sign = "-"
		mins = -mins
	}
	if mins%60 == 0 {
		return fmt.Sprintf("UTC%s%d", sign, mins/60)
	}
	return fmt.Sprintf("UTC%s%d:%02d", sign, mins/60, mins%60)
}

func shortZoneOffsetLabel(offset float64) string {
	mins := int(math.Round(zoneDuration(offset).Minutes()))
	sign := "+"
	if mins < 0 {
		sign = "-"
		mins = -mins
	}
	if mins%60 == 0 {
		return fmt.Sprintf("%s%d", sign, mins/60)
	}
	return fmt.Sprintf("%s%d:%02d", sign, mins/60, mins%60)
}

func clockView(spec *engine.ClockSpec, now time.Time, width, h float32, full bool) ui.Element {
	p := pal()
	var st engine.ClockSpec
	if spec != nil {
		st = *spec
	}
	darkFace := p.dark || st.Neon || st.Style == "matrix"
	col := adaptAccentColor(parseColor(st.Color, p.accent), darkFace)
	if st.Neon && !hexColor.MatchString(st.Color) {
		col = style.Hex("#00F5D4")
	}
	txtCol := readableTextColor(col, p.dark)
	timeFmt := "15:04"
	if st.Seconds {
		timeFmt = "15:04:05"
	}
	narrow := !full && width > 0 && width < 210

	if st.Style == "world" && len(st.Zones) > 0 {
		localDay := now.Format("2006-01-02")
		shown := st.Zones
		more := 0
		if !full && len(shown) > 4 {
			shown, more = shown[:4], len(shown)-4
		}
		rowPad := float32(10)
		rowGap := float32(10)
		rowTimeFmt := timeFmt
		labelFS := fsSmall
		subFS := fsTiny
		if !full {
			rowPad = 4
		}
		if narrow {
			rowPad = 3.5
			rowGap = 6
			rowTimeFmt = "15:04"
			labelFS = 11.5
			subFS = 10
		}
		return ui.Column().Style(style.Gap(0)).Children(func() {
			for i, z := range shown {
				zt := now.UTC().Add(zoneDuration(z.Offset))
				dayDiff := tr("今天")
				if zDay := zt.Format("2006-01-02"); zDay > localDay {
					dayDiff = tr("明天")
				} else if zDay < localDay {
					dayDiff = tr("昨天")
				}
				offsetLbl := zoneOffsetLabel(z.Offset)
				if narrow {
					offsetLbl = shortZoneOffsetLabel(z.Offset)
				}
				rowAttrs := []style.Attr{style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPad, 0)}
				if i > 0 {
					rowAttrs = append(rowAttrs, style.BorderWidth(1, 0, 0, 0), style.BorderColor(p.hairline))
				}
				ui.Row().Style(rowAttrs...).Children(func() {
					ui.Column().Style(style.Gap(1), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
						ui.Text(z.Label).Style(style.FontSize(labelFS), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"))
						ui.Text(dayDiff+" · "+offsetLbl).Style(style.FontSize(subFS), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
					})
					valColor := p.text
					if st.Neon {
						valColor = txtCol
					}
					if narrow {
						ui.Text(zt.Format(rowTimeFmt)).Style(style.FontSize(14), style.FontWeight(550), style.FontFeatures("tnum"), style.TextColor(valColor), style.NoWrap(true), style.NoShrink(true))
					} else {
						ui.Text(zt.Format(rowTimeFmt)).Style(style.Font("monospace"), style.FontSize(fsCount), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(valColor), style.NoWrap(true), style.NoShrink(true))
					}
				})
			}
			if more > 0 {
				ui.Textf(tr("另外 %d 个时区"), more).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Padding(2, 0, 0, 0))
			}
		})
	}

	if st.Style == "matrix" {
		return matrixClockView(st, now, width, h, full)
	}

	if st.Style == "digital" {
		padY := float32(0)
		if full {
			padY = 28
		}
		numFS := clampF(h*0.32, 28, 56)
		if narrow {
			numFS = clampF(min(h*0.30, width*0.18), 18, 32)
		}
		return ui.Column().Style(style.Grow(1), style.Padding(padY, 0), style.Gap(6), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			tAttrs := []style.Attr{style.Font("monospace"), style.FontSize(numFS), style.FontWeight(700), style.SingleLine(true), style.Ellipsis("…")}
			if st.Neon {
				tAttrs = append(tAttrs, style.TextColor(txtCol))
			}
			ui.Text(now.Format(timeFmt)).Style(tAttrs...)
			ui.Textf("%s · %s", now.Format("2006-01-02"), tr(weekdays[now.Weekday()])).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		})
	}

	var dateStr string
	switch curLang() {
	case langZH, langJA:
		dateStr = fmt.Sprintf("%d月%d日 %s", int(now.Month()), now.Day(), tr(weekdays[now.Weekday()]))
	case langRU:
		dateStr = fmt.Sprintf("%02d.%02d · %s", now.Day(), int(now.Month()), tr(weekdays[now.Weekday()]))
	default:
		dateStr = fmt.Sprintf("%s · %s", now.Format("Jan 2"), tr(weekdays[now.Weekday()]))
	}
	if narrow {
		d := clampF(min(h*0.52, width*0.56), 58, 86)
		return ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
				paintAnalogClock(pt, r, now, p, col, st.Seconds, st.Neon)
			})
			tAttrs := []style.Attr{style.FontSize(15), style.FontWeight(700), style.FontFeatures("tnum"), style.SingleLine(true), style.Ellipsis("…")}
			if st.Neon {
				tAttrs = append(tAttrs, style.TextColor(txtCol))
			}
			ui.Text(now.Format(timeFmt)).Style(tAttrs...)
			ui.Text(dateStr).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		})
	}

	// Analog dial + digital readout beside it.
	d := clampF(h*0.86, 80, 200)
	if !full {
		d = clampF(h*0.86, 76, 136)
	}
	return ui.Row().Style(style.Align(style.Center), style.Gap(22), style.Wrap(true)).Children(func() {
		ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
			paintAnalogClock(pt, r, now, p, col, st.Seconds, st.Neon)
		})
		ui.Column().Style(style.Gap(6), style.MinWidth(0)).Children(func() {
			tAttrs := []style.Attr{style.Font("monospace"), style.FontSize(clampF(d*0.24, 20, 36)), style.FontWeight(700), style.NoWrap(true)}
			if st.Neon {
				tAttrs = append(tAttrs, style.TextColor(txtCol))
			}
			ui.Text(now.Format(timeFmt)).Style(tAttrs...)
			ui.Text(dateStr).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
			if len(st.Zones) > 0 {
				limitZones := 1
				if full {
					limitZones = min(len(st.Zones), 5)
				}
				ui.Row().Style(style.Gap(10), style.Wrap(true), style.Padding(4, 0, 0, 0)).Children(func() {
					for i := 0; i < limitZones; i++ {
						z := st.Zones[i]
						zt := now.UTC().Add(zoneDuration(z.Offset))
						chip(fmt.Sprintf("%s %s", z.Label, zt.Format("15:04")), p.muted, p.chip)
					}
				})
			}
		})
	})
}

func paintAnalogClock(pt *ui.Painter, r ui.Rect, now time.Time, p palette, accent style.Color, seconds, neon bool) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H)/2 - 4
	if rad <= 8 {
		return
	}
	face := p.chip
	if neon {
		face = style.Hex("#0F172A").Alpha(0.92)
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad+2), 5, accent.Alpha(0.18))
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), 2, accent)
	} else {
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), 1.5, p.border)
	}
	pt.FillPath((&ui.Path{}).Circle(cx, cy, rad-1), face)

	tickCol := p.muted
	handCol := p.text
	if neon {
		tickCol = accent.Alpha(0.55)
		handCol = style.Hex("#FFFFFF")
	}
	strokeSeg := func(x0, y0, x1, y1, w float32, col style.Color) {
		seg := &ui.Path{}
		seg.MoveTo(x0, y0)
		seg.LineTo(x1, y1)
		seg.Cap(ui.RoundCap)
		pt.StrokePath(seg, w, col)
	}
	for i := 0; i < 12; i++ {
		ang := float64(i)*math.Pi/6 - math.Pi/2
		inner := rad * 0.84
		w := float32(1.4)
		if i%3 == 0 {
			inner = rad * 0.76
			w = 2.2
		}
		cos, sin := float32(math.Cos(ang)), float32(math.Sin(ang))
		strokeSeg(cx+cos*inner, cy+sin*inner, cx+cos*(rad-4), cy+sin*(rad-4), w, tickCol)
	}
	hr := float64(now.Hour()%12) + float64(now.Minute())/60
	mn := float64(now.Minute()) + float64(now.Second())/60
	sc := float64(now.Second())

	drawHand := func(angle, length, tail, width float32, col style.Color) {
		cos, sin := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
		x0, y0 := cx-cos*tail, cy-sin*tail
		x1, y1 := cx+cos*length, cy+sin*length
		if neon {
			strokeSeg(x0, y0, x1, y1, width+3.5, col.Alpha(0.24))
		}
		strokeSeg(x0, y0, x1, y1, width, col)
	}
	drawHand(float32(hr*math.Pi/6-math.Pi/2), rad*0.50, rad*0.10, 3.6, handCol)
	drawHand(float32(mn*math.Pi/30-math.Pi/2), rad*0.72, rad*0.12, 2.5, handCol)
	if seconds {
		drawHand(float32(sc*math.Pi/30-math.Pi/2), rad*0.80, rad*0.16, 1.5, accent)
	}
	pt.Fill(ui.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}, accent, 4)
	pt.Fill(ui.Rect{X: cx - 1.8, Y: cy - 1.8, W: 3.6, H: 3.6}, style.Hex("#FFFFFF"), 1.8)
}

// ---------------------------------------------------------------------------
// 6. contrib: 7-row GitHub-style activity / habit contribution grid
// ---------------------------------------------------------------------------

func contribView(a *app, spec *engine.ContribSpec, width float32, sel *int, full bool) ui.Element {
	p := pal()
	if spec == nil || len(spec.Cells) == 0 {
		return ui.Text(tr("暂无打卡记录")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	if spec.Style == "matrix" {
		return matrixContribView(spec, sel, full)
	}
	narrow := !full && width > 0 && width < 210
	base := adaptAccentColor(parseColor(spec.Color, style.Hex("#2A7B62")), p.dark)
	cells := spec.Cells
	maxWeeks := spec.Weeks
	if maxWeeks <= 0 {
		maxWeeks = (len(cells) + 6) / 7
	}
	if !full && maxWeeks > 16 {
		maxWeeks = 16
	}
	if maxWeeks > 52 {
		maxWeeks = 52
	}
	if narrow {
		const bSize, gap = float32(8), float32(2)
		fitWeeks := max(6, int((width+gap)/(bSize+gap)))
		if maxWeeks > fitWeeks {
			maxWeeks = fitWeeks
		}
	}
	need := maxWeeks * 7
	if len(cells) > need {
		cells = cells[len(cells)-need:]
	}
	hi := spec.Max
	if hi <= 0 {
		for _, cell := range cells {
			if cell.Value > hi {
				hi = cell.Value
			}
		}
	}
	if hi <= 0 {
		hi = 1
	}
	levelColor := func(v float64) style.Color {
		if v <= 0 {
			return p.chip
		}
		f := v / hi
		switch {
		case f <= 0.25:
			return base.Alpha(0.28)
		case f <= 0.50:
			return base.Alpha(0.52)
		case f <= 0.75:
			return base.Alpha(0.76)
		default:
			return base
		}
	}
	chosen := -1
	if sel != nil {
		chosen = *sel
	}
	cols := (len(cells) + 6) / 7
	boxSize := float32(9)
	gap := float32(2.5)
	rad := float32(2)
	colGap := float32(6)
	if full {
		boxSize = 16
		gap = 4
		rad = 3.5
		colGap = 10
		if cols > 28 {
			boxSize = 13
			gap = 3
		}
	} else if narrow {
		boxSize = 7.5
		gap = 2
		rad = 2
	} else if cols > 12 {
		boxSize = 9
		gap = 2.5
	}
	grid := func() {
		ui.Row().Style(style.Gap(gap), style.Align(style.Start)).Children(func() {
			for col := 0; col < cols; col++ {
				col := col
				ui.Column().Style(style.Gap(gap)).Children(func() {
					for row := 0; row < 7; row++ {
						idx := col*7 + row
						if idx >= len(cells) {
							ui.Box().Style(style.Width(boxSize), style.Height(boxSize))
							continue
						}
						cell := cells[idx]
						colBg := levelColor(cell.Value)
						if full && sel != nil {
							btnAttrs := []style.Attr{
								style.Width(boxSize), style.Height(boxSize),
								style.Radius(rad), style.Background(colBg), style.Cursor(style.CursorPointer),
							}
							if idx == chosen {
								btnAttrs = append(btnAttrs, style.BorderWidth(1.5), style.BorderColor(p.text))
							}
							ui.ButtonBase().Key(fmt.Sprintf("contrib-%d", idx)).Style(btnAttrs...).OnClick(func() {
								if *sel == idx {
									*sel = -1
								} else {
									*sel = idx
								}
								if a != nil {
									a.bump()
								}
							})
						} else {
							elAttrs := []style.Attr{
								style.Width(boxSize), style.Height(boxSize),
								style.Radius(rad), style.Background(colBg),
							}
							if spec.Neon && cell.Value >= hi*0.75 {
								elAttrs = append(elAttrs, style.BorderWidth(1), style.BorderColor(base.Mix(style.Hex("#FFFFFF"), 0.35)))
							}
							ui.Box().Style(elAttrs...)
						}
					}
				})
			}
		})
	}
	return ui.Column().Style(style.Gap(colGap)).Children(func() {
		if full && cols > 20 {
			ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX)).Children(grid)
		} else {
			grid()
		}
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			if chosen >= 0 && chosen < len(cells) {
				cell := cells[chosen]
				lbl := cell.Date
				if cell.Label != "" {
					lbl = cell.Label
				}
				ui.Textf("%s · %s%s", lbl, trimNum(cell.Value), spec.Unit).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
			} else {
				active := 0
				for _, cell := range cells {
					if cell.Value > 0 {
						active++
					}
				}
				msg := fmt.Sprintf(tr("活跃 %d / %d 天"), active, len(cells))
				if full {
					msg = fmt.Sprintf(tr("活跃 %d / %d 天 · 点选格子查看当天"), active, len(cells))
				}
				ui.Text(msg).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
			}
			if !narrow {
				ui.Spacer()
				ui.Text(tr("少")).Style(style.FontSize(fsTiny), style.TextColor(p.faint))
				for _, f := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
					ui.Box().Style(style.Width(9), style.Height(9), style.Radius(2), style.Background(levelColor(f*hi)))
				}
				ui.Text(tr("多")).Style(style.FontSize(fsTiny), style.TextColor(p.faint))
			}
		})
	})
}

// widgetTiles shows summary tiles in fullView for widgets that benefit from
// them (donut, checklist), and returns true for all non-plot widgets so
// fullView never falls back to plot chart statTiles.
func (a *app) widgetTiles(ch *engine.Chart) bool {
	if ch == nil {
		return false
	}
	if isProgress(ch) || isKV(ch) || isCountdown(ch) || isClock(ch) {
		return true
	}
	p := pal()
	cols := 3
	if a.compact {
		cols = 2
	}
	switch ch.Type {
	case "donut":
		total, topV, topName, unit := 0.0, 0.0, "", ""
		countPos := 0
		for _, sl := range ch.Slices {
			if sl.Value <= 0 {
				continue
			}
			countPos++
			total += sl.Value
			if sl.Value > topV {
				topV, topName, unit = sl.Value, sl.Name, sl.Unit
			}
		}
		if countPos == 0 {
			return true
		}
		a.tileRow(cols, []tileData{
			{tr("合计"), formatAmount(total) + unit, fmt.Sprintf(tr("%d 项"), countPos), p.text},
			{tr("最大项"), formatAmount(topV) + unit, topName, p.accent},
			{tr("最高占比"), fmt.Sprintf("%.1f%%", topV/total*100), topName, p.text},
		})
		return true
	case "checklist":
		if len(ch.Checklist) == 0 {
			return true
		}
		done := 0
		for _, it := range ch.Checklist {
			if it.Done {
				done++
			}
		}
		left := len(ch.Checklist) - done
		pct := float64(done) / float64(len(ch.Checklist)) * 100
		a.tileRow(cols, []tileData{
			{tr("已完成"), fmt.Sprintf("%d", done), fmt.Sprintf(tr("共 %d 项"), len(ch.Checklist)), p.down},
			{tr("待完成"), fmt.Sprintf("%d", left), "", p.text},
			{tr("完成率"), fmt.Sprintf("%.0f%%", math.Round(pct)), "", p.accent},
		})
		return true
	case "contrib":
		if ch.Contrib == nil || len(ch.Contrib.Cells) == 0 {
			return true
		}
		cells := ch.Contrib.Cells
		active, curStreak, bestStreak, run := 0, 0, 0, 0
		peakV, peakDate := 0.0, ""
		for _, cell := range cells {
			if cell.Value > 0 {
				active++
				run++
				if run > bestStreak {
					bestStreak = run
				}
				if cell.Value > peakV {
					peakV = cell.Value
					peakDate = cell.Date
					if cell.Label != "" {
						peakDate = cell.Label
					}
				}
			} else {
				run = 0
			}
		}
		for i := len(cells) - 1; i >= 0; i-- {
			if cells[i].Value > 0 {
				curStreak++
			} else if i < len(cells)-1 {
				break
			}
		}
		a.tileRow(cols, []tileData{
			{tr("活跃天数"), fmt.Sprintf("%d / %d", active, len(cells)), fmt.Sprintf("%.0f%%", float64(active)/float64(len(cells))*100), p.accent},
			{tr("当前连续"), fmt.Sprintf(tr("%d 天"), curStreak), fmt.Sprintf(tr("最长 %d 天"), bestStreak), p.down},
			{tr("最高单日"), trimNum(peakV) + ch.Contrib.Unit, peakDate, p.text},
		})
		return true
	}
	return false
}
