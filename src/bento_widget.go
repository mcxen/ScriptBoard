package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// bentoViewState holds per-instance interactive UI state for a Bento dashboard.
type bentoViewState struct {
	masked        bool
	selectedPill  int // -1 none, -2 hero, >=0 pill index
	selectedProbe int // -1 none, >=0 probe index
	showAllProbes bool
	copiedNote    string
}

func (a *app) bentoViewStateOf(key string) *bentoViewState {
	if a == nil {
		return &bentoViewState{selectedPill: -1, selectedProbe: -1}
	}
	if a.bentoViews == nil {
		a.bentoViews = map[string]*bentoViewState{}
	}
	st, ok := a.bentoViews[key]
	if !ok {
		st = &bentoViewState{selectedPill: -1, selectedProbe: -1}
		a.bentoViews[key] = st
	}
	return st
}

func isBento(ch *engine.Chart) bool {
	return ch != nil && ch.Type == "bento" && ch.Bento != nil
}

func isBentoHero(ch *engine.Chart) bool {
	return isBento(ch) && ch.Bento.Hero != nil
}

type bentoColors struct {
	dark       bool
	subBg      style.Color
	subHover   style.Color
	subBorder  style.Color
	text       style.Color
	soft       style.Color
	muted      style.Color
	good       style.Color
	warn       style.Color
	slow       style.Color
	failText   style.Color
	failDot    style.Color
	pendingDot style.Color
}

func bentoPalette(themeOverride string) bentoColors {
	p := pal()
	dark := p.dark
	switch strings.ToLower(strings.TrimSpace(themeOverride)) {
	case "dark":
		dark = true
	case "light":
		dark = false
	}
	if isMac() && themeOverride == "" {
		return bentoColors{
			dark:       false,
			subBg:      style.Hex("#FFFFFF"),
			subHover:   style.Hex("#E6E6E6"),
			subBorder:  p.border,
			text:       p.text,
			soft:       p.muted,
			muted:      p.faint,
			good:       style.Hex("#1B8A2D"),
			warn:       style.Hex("#2EA043"),
			slow:       style.Hex("#D97706"),
			failText:   style.Hex("#CF222E"),
			failDot:    style.Hex("#999999"),
			pendingDot: style.Hex("#CCCCCC"),
		}
	}
	if dark {
		return bentoColors{
			dark:       true,
			subBg:      style.Hex("#15181F"),
			subHover:   style.Hex("#222631"),
			subBorder:  style.RGBA(255, 255, 255, 0.08),
			text:       style.Hex("#F2F4F8"),
			soft:       style.Hex("#C9D1D9"),
			muted:      style.Hex("#9BA3B4"),
			good:       style.Hex("#22C55E"),
			warn:       style.Hex("#6FCF7C"),
			slow:       style.Hex("#F0C040"),
			failText:   style.Hex("#E17055"),
			failDot:    style.Hex("#6E7681"),
			pendingDot: style.Hex("#30363D"),
		}
	}
	return bentoColors{
		dark:       false,
		subBg:      style.Hex("#F5F6F9"),
		subHover:   style.Hex("#ECEFF5"),
		subBorder:  style.RGBA(15, 23, 42, 0.075),
		text:       style.Hex("#141821"),
		soft:       style.Hex("#57606A"),
		muted:      style.Hex("#646C7E"),
		good:       style.Hex("#1B8A2D"),
		warn:       style.Hex("#2EA043"),
		slow:       style.Hex("#D97706"),
		failText:   style.Hex("#E17055"),
		failDot:    style.Hex("#B2BEC3"),
		pendingDot: style.Hex("#DFE6E9"),
	}
}

// maskIP obfuscates the lower segments of an IPv4 or IPv6 address (keeping an
// optional country prefix such as "JP 54.65.230.180" -> "JP 54.65.*.*").
func maskIP(s string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return ""
	}
	if idx := strings.IndexByte(t, ' '); idx > 0 && idx <= 4 {
		prefix := t[:idx]
		rest := strings.TrimSpace(t[idx+1:])
		if masked := maskRawIP(rest); masked != rest {
			return prefix + " " + masked
		}
	}
	return maskRawIP(t)
}

func maskRawIP(t string) string {
	parts := strings.Split(t, ".")
	if len(parts) == 4 && isAllDigits(parts) {
		return parts[0] + "." + parts[1] + ".*.*"
	}
	if i := strings.LastIndex(t, "…"); i >= 0 {
		return t[:i+len("…")] + "*"
	}
	if strings.Contains(t, ":") {
		hextets := strings.Split(t, ":")
		if len(hextets) >= 2 {
			return hextets[0] + ":" + hextets[1] + ":*"
		}
	}
	return t
}

func isAllDigits(parts []string) bool {
	for _, p := range parts {
		if p == "" || len(p) > 3 {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	return true
}

func bentoWideHeight(b *engine.BentoSpec, contentW, scale float32) float32 {
	if b == nil {
		return 208 * scale
	}
	if contentW <= 0 {
		contentW = 880
	}
	innerH := float32(0)
	if b.Probes != nil && len(b.Probes.Items) > 0 {
		probeW := contentW*0.68 - 24
		if contentW < 640 {
			probeW = contentW
		}
		cols := 3
		if probeW < 420 {
			cols = 2
		}
		rows := (len(b.Probes.Items) + cols - 1) / cols
		probeH := float32(22) + float32(rows)*50 + float32(max(rows-1, 0))*8
		innerH = max(probeH, 128)
		if contentW < 640 && b.Hero != nil {
			innerH += 104 + 14
		}
	} else if b.Hero != nil {
		innerH = 104
	}
	if b.Pills != nil && len(b.Pills.Items) > 0 {
		cols := 4
		if contentW < 760 {
			cols = 3
		}
		if contentW < 520 {
			cols = 2
		}
		rows := (len(b.Pills.Items) + cols - 1) / cols
		innerH += 14 + 24 + float32(rows)*38 + float32(max(rows-1, 0))*8
	}
	if len(b.Cells) > 0 {
		rows := (len(b.Cells) + 2) / 3
		innerH += 14 + float32(rows)*66
	}
	// Card padding (32) + top/bottom action buffer (16).
	return max(260*scale, (innerH+46)*scale)
}

func (a *app) bentoWidgetView(key string, b *engine.BentoSpec, width float32, size int, full bool) ui.Element {
	p := pal()
	if b == nil {
		return ui.Text(tr("暂无看板数据")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	bp := bentoPalette(b.Theme)
	st := a.bentoViewStateOf(key)

	renderContent := func(availW float32) ui.Element {
		if !full && size == 0 {
			return bentoSmallView(b, bp, st.masked)
		}
		if !full && (size == 1 || (availW > 0 && availW < 520)) {
			return bentoMediumView(b, bp, availW, st.masked)
		}
		return a.bentoFullOrWideView(key, b, bp, st, availW, full)
	}
	if bp.dark != p.dark {
		surfBG := style.Hex("#FFFFFF")
		if bp.dark {
			surfBG = style.Hex("#1A1D24")
		}
		innerW := width
		if innerW > 24 {
			innerW -= 24
		}
		return ui.Themed(brandDefault.theme(bp.dark)).
			Style(style.Width(style.Fill), style.Background(surfBG), style.BorderWidth(1), style.BorderColor(bp.subBorder), style.Radius(radControl+4), style.Padding(12)).
			Children(func() {
				renderContent(innerW)
			})
	}
	return renderContent(width)
}

func bentoSmallView(b *engine.BentoSpec, bp bentoColors, masked bool) ui.Element {
	return ui.Column().Style(style.Gap(6)).Children(func() {
		if b.Hero != nil {
			ip := b.Hero.Value
			if masked {
				ip = firstNonEmpty(b.Hero.Masked, maskIP(ip))
			}
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				if b.Hero.Flag != "" {
					flagIcon(b.Hero.Flag, 18, 12)
				}
				ui.Text(ip).Style(style.FontSize(fsBody), style.FontWeight(style.Bold), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.Shrink(1), style.MinWidth(0))
			})
			if b.Hero.Location != "" {
				ui.Text(b.Hero.Location).Style(style.FontSize(fsTiny), style.TextColor(bp.muted), style.SingleLine(true), style.Ellipsis("…"))
			}
		}
		if b.Probes != nil && len(b.Probes.Items) > 0 {
			okN := 0
			for _, pr := range b.Probes.Items {
				if pr.Latency >= 0 {
					okN++
				}
			}
			ui.Textf(tr("连通 %d/%d"), okN, len(b.Probes.Items)).Style(style.FontSize(fsTiny), style.TextColor(bp.good))
		}
	})
}

func bentoMediumView(b *engine.BentoSpec, bp bentoColors, width float32, masked bool) ui.Element {
	narrow := width > 0 && width < 220
	return ui.Column().Style(style.Gap(6)).Children(func() {
		if b.Hero != nil {
			ip := b.Hero.Value
			if masked {
				ip = firstNonEmpty(b.Hero.Masked, maskIP(ip))
			}
			heroFS := float32(16)
			if narrow {
				heroFS = 13.5
			}
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				if b.Hero.Flag != "" {
					flagIcon(b.Hero.Flag, 18, 12)
				}
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
					ui.Text(ip).Style(style.FontSize(heroFS), style.FontWeight(style.Bold), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
				})
				if b.Hero.Meta != "" && !narrow {
					chip(b.Hero.Meta, bp.muted, bp.subBorder.Alpha(0.5))
				}
			})
			if b.Hero.Location != "" {
				ui.Row().Style(style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
					ui.Text(b.Hero.Location).Style(style.FontSize(fsTiny), style.TextColor(bp.soft), style.SingleLine(true), style.Ellipsis("…"))
				})
			}
		}
		if b.Probes != nil && len(b.Probes.Items) > 0 {
			items := b.Probes.Items
			if narrow {
				if len(items) > 3 {
					items = items[:3]
				}
				for _, it := range items {
					latText, latCol := probeLatencyDisplay(it, bp)
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(5), style.Padding(3.5, 6), style.Radius(6), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder)).
						Children(func() {
							probeBrandIcon(it.Icon, it.Name, pal().accent, bp.dark, 12)
							ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
								ui.Text(it.Name).Style(style.FontSize(11), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
							})
							ui.Text(latText).Style(style.FontSize(11), style.FontWeight(650), style.TextColor(latCol), style.NoWrap(true), style.NoShrink(true))
						})
				}
			} else {
				if len(items) > 6 {
					items = items[:6]
				}
				for r := 0; r < len(items); r += 2 {
					ui.Row().Style(style.Gap(6)).Children(func() {
						for col := 0; col < 2; col++ {
							idx := r + col
							if idx >= len(items) {
								ui.Box().Style(style.Grow(1), style.MinWidth(0))
								continue
							}
							it := items[idx]
							latText, latCol := probeLatencyDisplay(it, bp)
							ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(5), style.Padding(4, 6), style.Radius(6), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder)).
								Children(func() {
									probeBrandIcon(it.Icon, it.Name, pal().accent, bp.dark, 13)
									ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
										ui.Text(it.Name).Style(style.FontSize(11), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
									})
									ui.Text(latText).Style(style.FontSize(11), style.FontWeight(650), style.TextColor(latCol), style.NoWrap(true), style.NoShrink(true))
								})
						}
					})
				}
			}
		}
		if b.Pills != nil && len(b.Pills.Items) > 0 {
			items := b.Pills.Items
			maxPills := min(len(items), 2)
			if narrow {
				maxPills = min(len(items), 1)
			}
			ui.Row().Style(style.Gap(6)).Children(func() {
				for i := 0; i < maxPills; i++ {
					pl := items[i]
					val := pl.Value
					if masked {
						val = firstNonEmpty(pl.Masked, maskIP(val))
					}
					ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(5), style.Padding(4, 7), style.Radius(6), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder)).
						Children(func() {
							if pl.Flag != "" {
								flagIcon(pl.Flag, 14, 10)
							}
							ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
								ui.Text(val).Style(style.FontSize(11), style.TextColor(bp.soft), style.SingleLine(true), style.Ellipsis("…"))
							})
						})
				}
				if len(items) > maxPills {
					ui.Row().Style(style.Align(style.Center), style.Padding(4, 6), style.Radius(6), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder), style.NoShrink(true)).Children(func() {
						ui.Textf("+%d", len(items)-maxPills).Style(style.FontSize(11), style.TextColor(bp.muted), style.NoWrap(true))
					})
				}
			})
		}
	})
}

func (a *app) bentoFullOrWideView(key string, b *engine.BentoSpec, bp bentoColors, st *bentoViewState, width float32, full bool) ui.Element {
	p := pal()
	if width <= 0 {
		width = 900
	}
	return ui.Column().Style(style.Gap(14)).Children(func() {
		// Full view top toolbar: copy feedback + Hide IP toggle.
		if full && (b.Maskable || st.copiedNote != "") {
			ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
				if st.copiedNote != "" {
					chip(st.copiedNote, p.accent, p.accentSoft)
				}
				ui.Spacer()
				if b.Maskable {
					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(tr("隐藏 IP")).Style(style.FontSize(fsSmall), style.TextColor(bp.muted), style.Cursor(style.CursorPointer)).OnClick(func() {
							st.masked = !st.masked
							a.bump()
						})
						sw(&st.masked, func() { a.bump() }).Key("bento-mask:" + key)
					})
				}
			})
		}

		// Top Bento row (Hero on left + Probes grid on right), stacking below 640 DIPs.
		hasHero := b.Hero != nil
		hasProbes := b.Probes != nil && len(b.Probes.Items) > 0
		if hasHero || hasProbes {
			stackTop := width < 640
			heroBlock := func(heroW float32) {
				if !hasHero {
					return
				}
				h := b.Hero
				ipVal := h.Value
				if st.masked {
					ipVal = firstNonEmpty(h.Masked, maskIP(ipVal))
				}
				colAttrs := []style.Attr{style.Gap(6)}
				if heroW > 0 {
					colAttrs = append(colAttrs, style.Width(heroW), style.Shrink(0))
				}
				ui.Column().Style(colAttrs...).Children(func() {
					if h.Label != "" {
						ui.Text(strings.ToUpper(h.Label)).Style(style.FontSize(11.5), style.FontWeight(550), style.TextColor(bp.muted), style.NoWrap(true))
					}
					ipAttrs := []style.Attr{style.Align(style.Center), style.Gap(10), style.Padding(2, 4), style.Radius(6)}
					if full && len(h.Details) > 0 {
						if st.selectedPill == -2 {
							ipAttrs = append(ipAttrs, style.Background(bp.subHover))
						} else {
							ipAttrs = append(ipAttrs, style.Hover(style.Background(bp.subHover.Alpha(0.65))))
						}
						ipAttrs = append(ipAttrs, style.Cursor(style.CursorPointer))
					}
					builtIP := ui.Row().Style(ipAttrs...).Children(func() {
						if h.Flag != "" {
							flagIcon(h.Flag, 22, 15)
						}
						ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
							ui.Text(ipVal).Style(style.FontSize(22), style.FontWeight(style.Bold), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
						})
					})
					if full && len(h.Details) > 0 {
						builtIP.OnClick(func() {
							if st.selectedPill == -2 {
								st.selectedPill = -1
							} else {
								st.selectedPill = -2
							}
							a.bump()
						})
					}
					if h.Location != "" {
						ui.Row().Style(style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
							ui.Text(h.Location).Style(style.FontSize(14.5), style.FontWeight(550), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
						})
					}
					if h.Meta != "" || h.Badge != "" {
						ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
							if h.Meta != "" {
								ui.Text(h.Meta).Style(style.FontSize(12), style.TextColor(bp.muted), style.SingleLine(true), style.Ellipsis("…"))
							}
							if h.Badge != "" {
								bc := adaptTextColor(parseColor(h.BadgeColor, bp.good), bp.dark)
								chip(h.Badge, bc, bc.Alpha(0.14))
							}
						})
					}
				})
			}

			probesBlock := func(probeAreaW float32) {
				if !hasProbes {
					return
				}
				pg := b.Probes
				cols := pg.Columns
				if cols <= 0 {
					cols = 3
				}
				if probeAreaW < 420 && cols > 2 {
					cols = 2
				}
				if probeAreaW < 250 {
					cols = 1
				}
				ui.Column().Style(style.Gap(8), style.Grow(1), style.MinWidth(0)).Children(func() {
					if pg.Title != "" || pg.ActionText != "" {
						ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
							if pg.Title != "" {
								ui.Text(pg.Title).Style(style.FontSize(12.5), style.TextColor(bp.muted), style.NoWrap(true))
							}
							ui.Spacer()
							if pg.ActionText != "" {
								actAttrs := []style.Attr{style.FontSize(12), style.TextColor(bp.soft), style.NoWrap(true)}
								if full {
									actAttrs = append(actAttrs, style.Cursor(style.CursorPointer))
								}
								act := ui.Text(pg.ActionText).Style(actAttrs...)
								if full {
									act.OnClick(func() {
										st.showAllProbes = !st.showAllProbes
										a.bump()
									})
								}
							}
						})
					}
					items := pg.Items
					for r := 0; r < len(items); r += cols {
						ui.Row().Style(style.Gap(8)).Children(func() {
							for col := 0; col < cols; col++ {
								idx := r + col
								if idx >= len(items) {
									ui.Box().Style(style.Grow(1), style.MinWidth(0))
									continue
								}
								it := items[idx]
								latText, latCol := probeLatencyDisplay(it, bp)
								selected := full && st.selectedProbe == idx
								borderCol := bp.subBorder
								bgCol := bp.subBg
								if selected {
									borderCol = p.accent
									bgCol = bp.subHover
								}
								tileAttrs := []style.Attr{
									style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(7),
									style.Padding(7, 10), style.Radius(8), style.Background(bgCol),
									style.BorderWidth(1), style.BorderColor(borderCol),
								}
								if full {
									if !selected {
										tileAttrs = append(tileAttrs, style.Hover(style.Background(bp.subHover)))
									}
									tileAttrs = append(tileAttrs, style.Cursor(style.CursorPointer))
								}
								built := ui.Row().Key(fmt.Sprintf("bento-probe:%s:%d", key, idx)).Style(tileAttrs...).Children(func() {
									probeBrandIcon(it.Icon, it.Name, p.accent, bp.dark, 18)
									ui.Column().Style(style.Gap(3), style.Grow(1), style.MinWidth(0)).Children(func() {
										ui.Row().Style(style.Align(style.Center), style.Gap(5), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
											ui.Text(it.Name).Style(style.FontSize(12.5), style.FontWeight(550), style.TextColor(bp.text), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
											if it.Flag != "" {
												flagIcon(it.Flag, 14, 10)
											}
										})
										latencyDotsView(it.Dots, bp, -1)
									})
									ui.Text(latText).Style(style.FontSize(12.5), style.FontWeight(650), style.TextColor(latCol), style.NoWrap(true), style.NoShrink(true))
								})
								if full {
									built.OnClick(func() {
										if st.selectedProbe == idx {
											st.selectedProbe = -1
										} else {
											st.selectedProbe = idx
										}
										a.bump()
									})
								}
							}
						})
					}
				})
			}

			if stackTop {
				ui.Column().Style(style.Gap(14)).Children(func() {
					heroBlock(0)
					probesBlock(width)
				})
			} else {
				heroW := clampF(width*0.28, 210, 268)
				ui.Row().Style(style.Align(style.Start), style.Gap(22)).Children(func() {
					heroBlock(heroW)
					probesBlock(width - heroW - 22)
				})
			}
		}

		// Expanded Probe Latency Breakdown (in Full View when clicking "More ›" or a probe sub-card).
		if full && hasProbes && (st.showAllProbes || (st.selectedProbe >= 0 && st.selectedProbe < len(b.Probes.Items))) {
			a.bentoProbeBreakdownPanel(b.Probes.Items, st, bp, p)
		}

		// Bottom Exit IP Pills section.
		if b.Pills != nil && len(b.Pills.Items) > 0 {
			pg := b.Pills
			cols := pg.Columns
			if cols <= 0 {
				cols = 4
			}
			if width < 760 && cols > 3 {
				cols = 3
			}
			if width < 520 && cols > 2 {
				cols = 2
			}
			ui.Column().Style(style.Gap(8)).Children(func() {
				if pg.Title != "" {
					ui.Text(pg.Title).Style(style.FontSize(13), style.TextColor(bp.soft))
				}
				items := pg.Items
				for r := 0; r < len(items); r += cols {
					ui.Row().Style(style.Gap(8)).Children(func() {
						for col := 0; col < cols; col++ {
							idx := r + col
							if idx >= len(items) {
								ui.Box().Style(style.Grow(1), style.MinWidth(0))
								continue
							}
							pl := items[idx]
							val := pl.Value
							if st.masked {
								val = firstNonEmpty(pl.Masked, maskIP(val))
							}
							selected := full && st.selectedPill == idx
							borderCol := bp.subBorder
							bgCol := bp.subBg
							if selected {
								borderCol = p.accent
								bgCol = bp.subHover
							}
							pillAttrs := []style.Attr{
								style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(7),
								style.Padding(8, 10), style.Radius(7), style.Background(bgCol),
								style.BorderWidth(1), style.BorderColor(borderCol),
							}
							if full {
								if !selected {
									pillAttrs = append(pillAttrs, style.Hover(style.Background(bp.subHover)))
								}
								pillAttrs = append(pillAttrs, style.Cursor(style.CursorPointer))
							}
							built := ui.Row().Key(fmt.Sprintf("bento-pill:%s:%d", key, idx)).Style(pillAttrs...).Children(func() {
								if pl.Flag != "" {
									flagIcon(pl.Flag, 20, 14)
								}
								ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
									ipTxtAttrs := []style.Attr{style.FontSize(13.5), style.FontWeight(550), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…")}
									if pl.Mono && !isMac() {
										ipTxtAttrs = append(ipTxtAttrs, style.Font("monospace"))
									}
									ui.Text(val).Style(ipTxtAttrs...)
								})
								if pl.Badge != "" && width >= 660 {
									ui.Text(pl.Badge).Style(style.FontSize(11), style.TextColor(bp.muted), style.NoWrap(true), style.NoShrink(true))
								}
							})
							if full {
								built.OnClick(func() {
									if st.selectedPill == idx {
										st.selectedPill = -1
									} else {
										st.selectedPill = idx
									}
									a.bump()
								})
							}
						}
					})
				}
			})
		}

		// Selected IP Quality Inspector (when Hero or an Exit Pill is clicked in Full View).
		if full && (st.selectedPill == -2 || (b.Pills != nil && st.selectedPill >= 0 && st.selectedPill < len(b.Pills.Items))) {
			a.bentoIPInspector(key, b, st, bp, p)
		}

		// Optional generic Bento sub-cells (for user/visual custom Bento boards).
		if len(b.Cells) > 0 {
			bentoCellsGrid(b.Cells, width, bp, p)
		}

		// Full View Split-Routing Detail Table.
		if full && b.DetailTable != nil && len(b.DetailTable.Columns) > 0 {
			ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(p.hairline))
			ui.Column().Style(style.Gap(6)).Children(func() {
				if b.DetailTitle != "" {
					ui.Text(b.DetailTitle).Style(style.FontSize(fsHeading), style.FontWeight(650), style.TextColor(bp.text))
				}
				if b.DetailDesc != "" {
					ui.Text(b.DetailDesc).Style(style.FontSize(fsSmall), style.TextColor(bp.muted))
				}
				tb := b.DetailTable
				if st.masked {
					tb = maskDetailTableIPs(b.DetailTable)
				}
				a.tableWidgetView("bento-detail:"+key, tb, true, 0)
			})
		}
	})
}

func (a *app) bentoProbeBreakdownPanel(items []engine.BentoProbe, st *bentoViewState, bp bentoColors, p palette) {
	showList := items
	if !st.showAllProbes && st.selectedProbe >= 0 && st.selectedProbe < len(items) {
		showList = []engine.BentoProbe{items[st.selectedProbe]}
	}
	ui.Column().Style(style.Gap(8), style.Padding(12, 14), style.Radius(9), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(tr("连通性探针明细")).Style(style.FontSize(fsSmall), style.FontWeight(650), style.TextColor(bp.text))
			ui.Spacer()
			btn(tr("收起")).OnClick(func() {
				st.showAllProbes = false
				st.selectedProbe = -1
				a.bump()
			})
		})
		for i, it := range showList {
			if i > 0 {
				ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(bp.subBorder.Alpha(0.6)))
			}
			latText, latCol := probeLatencyDisplay(it, bp)
			ui.Column().Style(style.Gap(4)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
					probeBrandIcon(it.Icon, it.Name, p.accent, bp.dark, 15)
					ui.Text(it.Name).Style(style.FontSize(fsSmall), style.FontWeight(600), style.TextColor(bp.text))
					if it.Flag != "" {
						flagIcon(it.Flag, 16, 11)
					}
					ui.Textf(tr("中位 %s"), latText).Style(style.FontSize(fsTiny), style.FontWeight(600), style.TextColor(latCol))
					if it.MinMs >= 0 && it.MaxMs >= 0 {
						ui.Textf("Min %dms · Max %dms", it.MinMs, it.MaxMs).Style(style.FontSize(fsTiny), style.TextColor(bp.muted))
					}
					if it.Total > 0 {
						ui.Textf(tr("成功 %d/%d"), it.Success, it.Total).Style(style.FontSize(fsTiny), style.TextColor(bp.muted))
					}
				})
				if len(it.Dots) > 0 {
					var parts []string
					for rIdx, ms := range it.Dots {
						if ms < 0 {
							parts = append(parts, fmt.Sprintf("#%d:%s", rIdx+1, tr("超时")))
						} else {
							parts = append(parts, fmt.Sprintf("#%d:%dms", rIdx+1, ms))
						}
					}
					ui.Text(strings.Join(parts, "  ")).Style(style.FontSize(fsTiny), style.TextColor(bp.muted))
				}
			})
		}
	})
}

func (a *app) bentoIPInspector(key string, b *engine.BentoSpec, st *bentoViewState, bp bentoColors, p palette) {
	var flag, realVal, maskedVal, copyVal, urlStr, sub string
	var details []engine.KVItem
	if st.selectedPill == -2 && b.Hero != nil {
		flag = b.Hero.Flag
		realVal = b.Hero.Value
		maskedVal = firstNonEmpty(b.Hero.Masked, maskIP(realVal))
		copyVal = firstNonEmpty(b.Hero.Copy, realVal)
		sub = b.Hero.Location
		details = b.Hero.Details
	} else if b.Pills != nil && st.selectedPill >= 0 && st.selectedPill < len(b.Pills.Items) {
		pl := b.Pills.Items[st.selectedPill]
		flag = pl.Flag
		realVal = pl.Value
		maskedVal = firstNonEmpty(pl.Masked, maskIP(realVal))
		copyVal = firstNonEmpty(pl.Copy, realVal)
		urlStr = pl.URL
		sub = pl.Sub
		details = pl.Details
	}
	if realVal == "" {
		return
	}
	shownIP := realVal
	if st.masked {
		shownIP = maskedVal
	}

	ui.Column().Style(style.Gap(10), style.Padding(12, 14), style.Radius(9), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(p.accent.Alpha(0.55))).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
			if flag != "" {
				flagIcon(flag, 22, 15)
			}
			ui.Column().Style(style.Gap(1), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Text(shownIP).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold), style.TextColor(bp.text), style.NoWrap(true))
				if sub != "" {
					ui.Text(sub).Style(style.FontSize(fsTiny), style.TextColor(bp.muted))
				}
			})
			btn(tr("复制 IP")).Key("bento-copy:" + key).OnClick(func() {
				copyText(copyVal)
				st.copiedNote = tr("已复制：") + copyVal
				a.bump()
			})
			if strings.HasPrefix(urlStr, "https://") || strings.HasPrefix(urlStr, "http://") {
				btn(tr("打开详情页")).Key("bento-open:" + key).OnClick(func() {
					_ = mygo.Shell.OpenExternal(urlStr)
				})
			}
			btn(tr("关闭")).Key("bento-close:" + key).OnClick(func() {
				st.selectedPill = -1
				a.bump()
			})
		})

		if len(details) > 0 {
			for r := 0; r < len(details); r += 2 {
				ui.Row().Style(style.Gap(10)).Children(func() {
					for col := 0; col < 2; col++ {
						idx := r + col
						if idx >= len(details) {
							ui.Box().Style(style.Grow(1), style.MinWidth(0))
							continue
						}
						kv := details[idx]
						val := kv.Value
						if st.masked && (kv.Label == "IP 地址" || kv.Label == "IP Address") {
							val = maskIP(val)
						}
						dotCol, hasDot := kvStatusColor(p, kv.Status, kv.Color)
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2), style.Padding(6, 9), style.Radius(6), style.Background(p.card.Alpha(0.5)), style.BorderWidth(1), style.BorderColor(bp.subBorder.Alpha(0.7))).
							Children(func() {
								ui.Row().Style(style.Align(style.Center), style.Gap(5), style.MinWidth(0)).Children(func() {
									if hasDot {
										ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dotCol), style.NoShrink(true))
									}
									ui.Text(kv.Label).Style(style.FontSize(fsTiny), style.TextColor(bp.muted), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
									if kv.Badge != "" {
										chip(kv.Badge, p.accent, p.accentSoft).Style(style.NoShrink(true))
									}
								})
								ui.Text(val).Style(style.FontSize(fsSmall), style.FontWeight(550), style.TextColor(bp.text))
							})
					}
				})
			}
		}
	})
}

func bentoCellsGrid(cells []engine.BentoCell, width float32, bp bentoColors, p palette) {
	cols := 3
	if width < 640 {
		cols = 2
	}
	for r := 0; r < len(cells); r += cols {
		ui.Row().Style(style.Gap(8)).Children(func() {
			for col := 0; col < cols; col++ {
				idx := r + col
				if idx >= len(cells) {
					ui.Box().Style(style.Grow(1), style.MinWidth(0))
					continue
				}
				cl := cells[idx]
				accentCol := adaptTextColor(parseColor(cl.Color, p.accent), bp.dark)
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4), style.Padding(10, 12), style.Radius(8), style.Background(bp.subBg), style.BorderWidth(1), style.BorderColor(bp.subBorder), style.Overflow(style.Clip)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
						if cl.Flag != "" {
							flagIcon(cl.Flag, 16, 11)
						}
						if cl.Title != "" {
							ui.Text(cl.Title).Style(style.FontSize(fsTiny), style.TextColor(bp.muted), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
						}
						if cl.Badge != "" {
							chip(cl.Badge, accentCol, accentCol.Alpha(0.14)).Style(style.NoShrink(true))
						}
					})
					if cl.Value != "" {
						ui.Text(cl.Value).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold), style.TextColor(bp.text), style.SingleLine(true), style.Ellipsis("…"))
					}
					if cl.Sub != "" {
						ui.Text(cl.Sub).Style(style.FontSize(fsTiny), style.TextColor(bp.soft), style.SingleLine(true), style.Ellipsis("…"))
					}
					if len(cl.Dots) > 0 {
						latencyDotsView(cl.Dots, bp, -1)
					}
				})
			}
		})
	}
}

func maskDetailTableIPs(tb *engine.TableSpec) *engine.TableSpec {
	if tb == nil {
		return nil
	}
	ipCol := -1
	for i, col := range tb.Columns {
		if strings.EqualFold(strings.TrimSpace(col.Title), "IP") {
			ipCol = i
			break
		}
	}
	if ipCol < 0 {
		return tb
	}
	cp := *tb
	cp.Rows = make([][]string, len(tb.Rows))
	for i, row := range tb.Rows {
		nr := append([]string(nil), row...)
		if ipCol < len(nr) {
			nr[ipCol] = maskIP(nr[ipCol])
		}
		cp.Rows[i] = nr
	}
	return &cp
}

func probeLatencyDisplay(it engine.BentoProbe, bp bentoColors) (string, style.Color) {
	if it.Latency < 0 {
		txt := it.Text
		if txt == "" {
			txt = tr("超时")
		}
		return txt, bp.failText
	}
	txt := it.Text
	if txt == "" {
		txt = fmt.Sprintf("%dms", min(it.Latency, 999))
	}
	switch it.Status {
	case "err":
		return txt, bp.failText
	case "slow":
		return txt, bp.slow
	case "warn":
		return txt, bp.warn
	case "ok":
		return txt, bp.good
	default:
		if it.Latency < 100 {
			return txt, bp.good
		}
		if it.Latency < 400 {
			return txt, bp.warn
		}
		return txt, bp.slow
	}
}

// ---------------------------------------------------------------------------
// Crisp vector painters: Country Flags, Brand Badges, 12-Dot Latency Strip
// ---------------------------------------------------------------------------

func flagIcon(cc string, w, h float32) {
	code := strings.ToLower(strings.TrimSpace(cc))
	ui.Box().Style(style.Width(w), style.Height(h), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		paintCountryFlag(pt, r, code)
	})
}

func paintCountryFlag(pt *ui.Painter, r ui.Rect, cc string) {
	if r.W <= 2 || r.H <= 2 {
		return
	}
	pt.Clip(r, 2, func() {
		switch cc {
		case "cn":
			pt.Fill(r, style.Hex("#DE2910"), 0)
			// Big star
			paintStar(pt, r.X+r.W*0.21, r.Y+r.H*0.28, r.H*0.16, style.Hex("#FFDE00"))
			// 4 small stars
			for _, off := range [][2]float32{{0.38, 0.14}, {0.44, 0.25}, {0.44, 0.39}, {0.38, 0.50}} {
				paintStar(pt, r.X+r.W*off[0], r.Y+r.H*off[1], r.H*0.065, style.Hex("#FFDE00"))
			}
		case "jp":
			pt.Fill(r, style.Hex("#FFFFFF"), 0)
			rad := min(r.W, r.H) * 0.29
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			pt.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, style.Hex("#BC002D"), rad)
		case "us":
			pt.Fill(r, style.Hex("#FFFFFF"), 0)
			stripeH := r.H / 13
			for i := 0; i < 13; i += 2 {
				pt.Fill(ui.Rect{X: r.X, Y: r.Y + float32(i)*stripeH, W: r.W, H: stripeH + 0.5}, style.Hex("#B22234"), 0)
			}
			canton := ui.Rect{X: r.X, Y: r.Y, W: r.W * 0.44, H: stripeH * 7}
			pt.Fill(canton, style.Hex("#3C3B6E"), 0)
			for row := 0; row < 3; row++ {
				for col := 0; col < 4; col++ {
					sx := canton.X + canton.W*(float32(col)+0.5)/4
					sy := canton.Y + canton.H*(float32(row)+0.5)/3
					pt.Fill(ui.Rect{X: sx - 0.8, Y: sy - 0.8, W: 1.6, H: 1.6}, style.Hex("#FFFFFF"), 0.8)
				}
			}
		case "hk":
			pt.Fill(r, style.Hex("#DE2910"), 0)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			pr := min(r.W, r.H) * 0.13
			for i := 0; i < 5; i++ {
				ang := float64(i)*2*math.Pi/5 - math.Pi/2
				px := cx + float32(math.Cos(ang))*pr*1.5
				py := cy + float32(math.Sin(ang))*pr*1.5
				pt.Fill(ui.Rect{X: px - pr, Y: py - pr, W: pr * 2, H: pr * 2}, style.Hex("#FFFFFF"), pr)
			}
		case "tw":
			pt.Fill(r, style.Hex("#FE0000"), 0)
			canton := ui.Rect{X: r.X, Y: r.Y, W: r.W * 0.5, H: r.H * 0.52}
			pt.Fill(canton, style.Hex("#000095"), 0)
			rad := min(canton.W, canton.H) * 0.28
			pt.Fill(ui.Rect{X: canton.X + canton.W/2 - rad, Y: canton.Y + canton.H/2 - rad, W: rad * 2, H: rad * 2}, style.Hex("#FFFFFF"), rad)
		case "sg":
			pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * 0.5}, style.Hex("#EF3340"), 0)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.5, W: r.W, H: r.H * 0.5}, style.Hex("#FFFFFF"), 0)
			cr := r.H * 0.16
			pt.Fill(ui.Rect{X: r.X + r.W*0.18 - cr, Y: r.Y + r.H*0.25 - cr, W: cr * 2, H: cr * 2}, style.Hex("#FFFFFF"), cr)
			pt.Fill(ui.Rect{X: r.X + r.W*0.22 - cr, Y: r.Y + r.H*0.25 - cr, W: cr * 2, H: cr * 2}, style.Hex("#EF3340"), cr)
		case "kr":
			pt.Fill(r, style.Hex("#FFFFFF"), 0)
			rad := min(r.W, r.H) * 0.25
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			pt.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad}, style.Hex("#CD2E3A"), rad)
			pt.Fill(ui.Rect{X: cx - rad, Y: cy, W: rad * 2, H: rad}, style.Hex("#0047A0"), rad)
			bar := style.Hex("#111827")
			pt.Line(r.X+r.W*0.16, r.Y+r.H*0.26, r.X+r.W*0.26, r.Y+r.H*0.16, 1.4, bar)
			pt.Line(r.X+r.W*0.74, r.Y+r.H*0.16, r.X+r.W*0.84, r.Y+r.H*0.26, 1.4, bar)
			pt.Line(r.X+r.W*0.16, r.Y+r.H*0.74, r.X+r.W*0.26, r.Y+r.H*0.84, 1.4, bar)
			pt.Line(r.X+r.W*0.74, r.Y+r.H*0.84, r.X+r.W*0.84, r.Y+r.H*0.74, 1.4, bar)
		case "gb":
			pt.Fill(r, style.Hex("#012169"), 0)
			pt.Line(r.X, r.Y, r.X+r.W, r.Y+r.H, r.H*0.18, style.Hex("#FFFFFF"))
			pt.Line(r.X+r.W, r.Y, r.X, r.Y+r.H, r.H*0.18, style.Hex("#FFFFFF"))
			pt.Fill(ui.Rect{X: r.X + r.W*0.41, Y: r.Y, W: r.W * 0.18, H: r.H}, style.Hex("#FFFFFF"), 0)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.38, W: r.W, H: r.H * 0.24}, style.Hex("#FFFFFF"), 0)
			pt.Fill(ui.Rect{X: r.X + r.W*0.44, Y: r.Y, W: r.W * 0.12, H: r.H}, style.Hex("#C8102E"), 0)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.42, W: r.W, H: r.H * 0.16}, style.Hex("#C8102E"), 0)
		case "de":
			paintHBands(pt, r, "#000000", "#DD0000", "#FFCE00")
		case "nl":
			paintHBands(pt, r, "#AE1C28", "#FFFFFF", "#21468B")
		case "ru":
			paintHBands(pt, r, "#FFFFFF", "#0039A6", "#D52B1E")
		case "fr":
			paintVBands(pt, r, "#0055A4", "#FFFFFF", "#EF4135")
		case "it":
			paintVBands(pt, r, "#009246", "#FFFFFF", "#CE2B37")
		case "ca":
			pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * 0.25, H: r.H}, style.Hex("#FF0000"), 0)
			pt.Fill(ui.Rect{X: r.X + r.W*0.25, Y: r.Y, W: r.W * 0.5, H: r.H}, style.Hex("#FFFFFF"), 0)
			pt.Fill(ui.Rect{X: r.X + r.W*0.75, Y: r.Y, W: r.W * 0.25, H: r.H}, style.Hex("#FF0000"), 0)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			leaf := min(r.W, r.H) * 0.22
			pt.FillPath((&ui.Path{}).MoveTo(cx, cy-leaf).LineTo(cx+leaf, cy).LineTo(cx, cy+leaf).LineTo(cx-leaf, cy).Close(), style.Hex("#FF0000"))
		case "au":
			pt.Fill(r, style.Hex("#012169"), 0)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * 0.45, H: r.H * 0.5}, style.Hex("#C8102E"), 0)
			pt.Fill(ui.Rect{X: r.X + r.W*0.72, Y: r.Y + r.H*0.28, W: 2.2, H: 2.2}, style.Hex("#FFFFFF"), 1.1)
			pt.Fill(ui.Rect{X: r.X + r.W*0.80, Y: r.Y + r.H*0.58, W: 2.2, H: 2.2}, style.Hex("#FFFFFF"), 1.1)
		default:
			pt.Fill(r, style.Hex("#334155"), 0)
			lbl := strings.ToUpper(cc)
			if lbl == "" {
				lbl = "IP"
			}
			if len(lbl) > 2 {
				lbl = lbl[:2]
			}
			pt.Text(pt.ShapeText(lbl, style.Of(style.FontSize(clampF(r.H*0.55, 7, 10))), 0), r.X+r.W*0.22, r.Y+r.H*0.18, style.Hex("#F8FAFC"))
		}
	})
	pt.Border(r, style.Hex("#94A3B8").Alpha(0.32), 0.5, 2)
}

func paintHBands(pt *ui.Painter, r ui.Rect, c1, c2, c3 string) {
	bh := r.H / 3
	pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: bh + 0.5}, style.Hex(c1), 0)
	pt.Fill(ui.Rect{X: r.X, Y: r.Y + bh, W: r.W, H: bh + 0.5}, style.Hex(c2), 0)
	pt.Fill(ui.Rect{X: r.X, Y: r.Y + bh*2, W: r.W, H: bh + 0.5}, style.Hex(c3), 0)
}

func paintVBands(pt *ui.Painter, r ui.Rect, c1, c2, c3 string) {
	bw := r.W / 3
	pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: bw + 0.5, H: r.H}, style.Hex(c1), 0)
	pt.Fill(ui.Rect{X: r.X + bw, Y: r.Y, W: bw + 0.5, H: r.H}, style.Hex(c2), 0)
	pt.Fill(ui.Rect{X: r.X + bw*2, Y: r.Y, W: bw + 0.5, H: r.H}, style.Hex(c3), 0)
}

func paintStar(pt *ui.Painter, cx, cy, outerR float32, col style.Color) {
	innerR := outerR * 0.42
	p := &ui.Path{}
	for i := 0; i < 10; i++ {
		ang := float64(i)*math.Pi/5 - math.Pi/2
		rad := outerR
		if i%2 == 1 {
			rad = innerR
		}
		x := cx + rad*float32(math.Cos(ang))
		y := cy + rad*float32(math.Sin(ang))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	pt.FillPath(p, col)
}

func probeBrandIcon(iconKey, name string, accent style.Color, dark bool, size float32) {
	key := strings.ToLower(strings.TrimSpace(iconKey))
	if key == "" {
		nl := strings.ToLower(name)
		switch {
		case strings.Contains(nl, "字节") || strings.Contains(nl, "byte"):
			key = "bytedance"
		case strings.Contains(nl, "淘宝") || strings.Contains(nl, "taobao"):
			key = "taobao"
		case strings.Contains(nl, "微信") || strings.Contains(nl, "wechat"):
			key = "weixin"
		case strings.Contains(nl, "github"):
			key = "github"
		case strings.Contains(nl, "cloudflare"):
			key = "cloudflare"
		case strings.Contains(nl, "youtube"):
			key = "youtube"
		}
	}
	ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		paintProbeBrandIcon(pt, r, key, name, accent, dark)
	})
}

func paintProbeBrandIcon(pt *ui.Painter, r ui.Rect, key, name string, accent style.Color, dark bool) {
	switch key {
	case "bytedance":
		cols := []string{"#325BFF", "#57C7FF", "#78E6D0", "#3C8CFF"}
		fracs := []float32{0.82, 0.54, 0.72, 0.90}
		bw := r.W * 0.17
		gap := (r.W - bw*4) / 3
		for i := 0; i < 4; i++ {
			bh := r.H * fracs[i]
			x := r.X + float32(i)*(bw+gap)
			y := r.Y + (r.H-bh)*0.55
			pt.Fill(ui.Rect{X: x, Y: y, W: bw, H: bh}, style.Hex(cols[i]), bw*0.4)
		}
	case "taobao":
		pt.Fill(r, style.Hex("#FF5000"), r.W*0.24)
		pt.Border(ui.Rect{X: r.X + r.W*0.24, Y: r.Y + r.H*0.24, W: r.W * 0.52, H: r.H * 0.52}, style.Hex("#FFFFFF"), 1.5, r.W*0.2)
		pt.Fill(ui.Rect{X: r.X + r.W*0.42, Y: r.Y + r.H*0.42, W: r.W * 0.16, H: r.H * 0.16}, style.Hex("#FFFFFF"), r.W*0.08)
	case "weixin":
		pt.Fill(ui.Rect{X: r.X + r.W*0.04, Y: r.Y + r.H*0.08, W: r.W * 0.92, H: r.H * 0.80}, style.Hex("#07C160"), r.W*0.36)
		pt.FillPath((&ui.Path{}).
			MoveTo(r.X+r.W*0.26, r.Y+r.H*0.80).
			LineTo(r.X+r.W*0.18, r.Y+r.H*0.95).
			LineTo(r.X+r.W*0.44, r.Y+r.H*0.82).Close(), style.Hex("#07C160"))
		dotR := max(r.W*0.08, 1.2)
		pt.Fill(ui.Rect{X: r.X + r.W*0.34 - dotR, Y: r.Y + r.H*0.44 - dotR, W: dotR * 2, H: dotR * 2}, style.Hex("#FFFFFF"), dotR)
		pt.Fill(ui.Rect{X: r.X + r.W*0.64 - dotR, Y: r.Y + r.H*0.44 - dotR, W: dotR * 2, H: dotR * 2}, style.Hex("#FFFFFF"), dotR)
	case "github":
		bg := style.Hex("#24292F")
		fg := style.Hex("#FFFFFF")
		if dark {
			bg = style.Hex("#E6EDF3")
			fg = style.Hex("#0D1117")
		}
		pt.Fill(r, bg, r.W/2)
		pt.Fill(ui.Rect{X: r.X + r.W*0.24, Y: r.Y + r.H*0.30, W: r.W * 0.52, H: r.H * 0.44}, fg, r.W*0.24)
		pt.FillPath((&ui.Path{}).
			MoveTo(r.X+r.W*0.26, r.Y+r.H*0.40).
			LineTo(r.X+r.W*0.28, r.Y+r.H*0.20).
			LineTo(r.X+r.W*0.42, r.Y+r.H*0.32).Close(), fg)
		pt.FillPath((&ui.Path{}).
			MoveTo(r.X+r.W*0.74, r.Y+r.H*0.40).
			LineTo(r.X+r.W*0.72, r.Y+r.H*0.20).
			LineTo(r.X+r.W*0.58, r.Y+r.H*0.32).Close(), fg)
		pt.Fill(ui.Rect{X: r.X + r.W*0.36, Y: r.Y + r.H*0.68, W: r.W * 0.28, H: r.H * 0.28}, fg, r.W*0.08)
	case "cloudflare":
		orange := style.Hex("#F38020")
		pt.Fill(ui.Rect{X: r.X + r.W*0.06, Y: r.Y + r.H*0.46, W: r.W * 0.88, H: r.H * 0.34}, orange, r.H*0.17)
		pt.Fill(ui.Rect{X: r.X + r.W*0.22, Y: r.Y + r.H*0.26, W: r.W * 0.44, H: r.W * 0.44}, orange, r.W*0.22)
		pt.Fill(ui.Rect{X: r.X + r.W*0.50, Y: r.Y + r.H*0.36, W: r.W * 0.34, H: r.W * 0.34}, orange, r.W*0.17)
	case "youtube":
		pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.14, W: r.W, H: r.H * 0.72}, style.Hex("#FF0000"), r.W*0.22)
		pt.FillPath((&ui.Path{}).
			MoveTo(r.X+r.W*0.40, r.Y+r.H*0.34).
			LineTo(r.X+r.W*0.68, r.Y+r.H*0.50).
			LineTo(r.X+r.W*0.40, r.Y+r.H*0.66).Close(), style.Hex("#FFFFFF"))
	default:
		pt.Fill(r, accent.Alpha(0.18), r.W*0.24)
		lbl := "?"
		if runes := []rune(strings.TrimSpace(name)); len(runes) > 0 {
			lbl = strings.ToUpper(string(runes[0]))
		}
		pt.Text(pt.ShapeText(lbl, style.Of(style.FontSize(r.H*0.58)), 0), r.X+r.W*0.26, r.Y+r.H*0.14, accent)
	}
}

func latencyDotsView(dots []int, bp bentoColors, activeIdx int) {
	ui.Box().Style(style.Height(9), style.Width(style.Fill)).Draw(func(pt *ui.Painter, r ui.Rect) {
		paintLatencyDots(pt, r, dots, bp, activeIdx)
	})
}

func paintLatencyDots(pt *ui.Painter, r ui.Rect, dots []int, bp bentoColors, activeIdx int) {
	n := len(dots)
	if n == 0 {
		n = 12
	}
	gap := float32(2.0)
	dotD := clampF((r.W-float32(n-1)*gap)/float32(n), 3.4, 5.8)
	if float32(n)*dotD+float32(n-1)*gap > r.W {
		gap = 1.2
		dotD = max((r.W-float32(n-1)*gap)/float32(n), 2.5)
	}
	y := r.Y + (r.H-dotD)/2
	for i := 0; i < n; i++ {
		ms := -2
		if i < len(dots) {
			ms = dots[i]
		}
		var col style.Color
		switch {
		case ms == -2:
			col = bp.pendingDot
		case ms < 0:
			col = bp.failDot
		case ms < 100:
			col = bp.good
		case ms < 400:
			col = bp.warn
		default:
			col = bp.slow
		}
		x := r.X + float32(i)*(dotD+gap)
		if x+dotD > r.X+r.W+0.5 {
			break
		}
		dr := ui.Rect{X: x, Y: y, W: dotD, H: dotD}
		if i == activeIdx {
			pt.Fill(ui.Rect{X: x - 1.5, Y: y - 1.5, W: dotD + 3, H: dotD + 3}, col.Alpha(0.32), (dotD+3)/2)
		}
		pt.Fill(dr, col, dotD/2)
	}
}
