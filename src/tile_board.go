package main

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

type tileInk struct {
	background, edge, foreground, accent s.Color
}

func tileColors(tone string, dark bool) tileInk {
	colors := func(light, night string) s.Color {
		if dark {
			return s.Hex(night)
		}
		return s.Hex(light)
	}
	switch tone {
	case "amber":
		return tileInk{colors("#FAF4E6", "#262118"), colors("#E8D9B5", "#453A24"), colors("#261F14", "#F2E7D0"), colors("#9A631B", "#DDA650")}
	case "sky":
		return tileInk{colors("#EEF3F8", "#1A232E"), colors("#CBD9E6", "#2E4156"), colors("#172533", "#E2ECF5"), colors("#23537A", "#6FA3D6")}
	case "mint":
		return tileInk{colors("#EDF5F1", "#192722"), colors("#C7DFD3", "#2B463C"), colors("#142921", "#DCEEE6"), colors("#2A7B62", "#5EBC97")}
	case "rose":
		return tileInk{colors("#F8EFEF", "#2A1E20"), colors("#E5CBCB", "#483033"), colors("#2E1B1B", "#F2E2E2"), colors("#B84A4A", "#DC7C7C")}
	case "lilac":
		return tileInk{colors("#F1F0F7", "#21212F"), colors("#D7D5E8", "#383852"), colors("#222138", "#E6E5F4"), colors("#5B5F97", "#9A9ED6")}
	case "blue":
		return tileInk{colors("#EDF3F8", "#1B2532"), colors("#C7D8E6", "#314459"), colors("#17283A", "#E4EEF7"), colors("#23537A", "#6FA3D6")}
	case "green":
		return tileInk{colors("#EDF5F1", "#1A2823"), colors("#C5DFD2", "#2E473D"), colors("#142B22", "#DFF0E8"), colors("#2A7B62", "#5EBC97")}
	default:
		palette := pal()
		return tileInk{palette.chip, palette.hairline, palette.text, palette.muted}
	}
}

// accessoryTileColors applies Paper & Ink on/off dimming for neutral tiles when
// Tile.State is "on"/"off"/"offline" while preserving explicit colored tones.
func accessoryTileColors(tile engine.Tile, dark bool) tileInk {
	ink := tileColors(tile.Tone, dark)
	if tile.Tone == "" || tile.Tone == "neutral" {
		p := pal()
		switch tile.State {
		case "on":
			return tileInk{p.card, p.border, p.text, p.accent}
		case "offline", "off":
			return tileInk{p.chip, p.hairline, p.muted, p.faint}
		}
	}
	return ink
}

func tileText(text string, size float32, weight s.Weight, color s.Color) ui.Element {
	return ui.Text(text).Style(s.FontSize(size), s.FontWeight(weight), s.TextColor(color), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
}

func tileRangeIcon(control engine.TileRange) string {
	if control.Icon != "" {
		return control.Icon
	}
	switch strings.TrimSpace(control.Unit) {
	case "°C", "°F":
		return "thermometer"
	case "K":
		return "sun"
	case "%":
		if strings.Contains(control.Label, "湿") || strings.Contains(strings.ToLower(control.Label), "humid") {
			return "droplet"
		}
		return "sun"
	}
	return ""
}

func flattenGroupTiles(groups []engine.TileGroup, heroTitle string) []engine.Tile {
	var flat []engine.Tile
	for _, g := range groups {
		for _, item := range g.Items {
			if item.Note == "" {
				item.Note = g.Title
			}
			flat = append(flat, item)
		}
	}
	if len(flat) > 4 && heroTitle != "" {
		filtered := make([]engine.Tile, 0, len(flat))
		skipped := false
		for _, item := range flat {
			if !skipped && item.Title == heroTitle {
				skipped = true
				continue
			}
			filtered = append(filtered, item)
		}
		if len(filtered) > 0 {
			flat = filtered
		}
	}
	return flat
}

func groupsFitBudget(groups []engine.TileGroup, width, gap, availH float32) bool {
	columns := 2
	if width >= 560 {
		columns = min(4, int(width/170))
	} else if width < 212 {
		columns = 1
	}
	const minGroupRowH = float32(56)
	const groupHeaderH = float32(22)
	needed := float32(0)
	nonEmpty := 0
	for _, g := range groups {
		if len(g.Items) == 0 {
			continue
		}
		nonEmpty++
		rows := (len(g.Items) + columns - 1) / columns
		if needed > 0 {
			needed += gap
		}
		needed += groupHeaderH + gap + float32(rows)*minGroupRowH + float32(rows-1)*gap
	}
	return nonEmpty > 0 && needed <= availH
}

func (host *app) tileBoard(script store.Script, state *runState, meta engine.Meta, width, height float32, detail bool) {
	board := state.res.Tiles
	palette := pal()
	// Flyout menu-bar panels pass detail=false with fixed panel height; use scroll when requested.
	small := !detail && (height < 120 || width < 215)
	live := host.store != nil && !host.editing
	if live {
		saved, found := host.store.Script(script.ID)
		live = found && saved.Source == script.Source && host.componentConfig(saved).Enabled
	}
	var vars map[string]string
	if live && len(host.fabricStageBusy) > 0 {
		vars = host.varsOf(script, meta)
	}
	blocked := func(action *engine.CardAction) bool {
		if !live || action.Disabled || host.set.Offline || state.res.Stale {
			return true
		}
		if len(host.fabricStageBusy) > 0 {
			trigger, err := host.resolveTriggerForScript(script, action.Action, action.Params, action.Input)
			if err == nil && trigger.Kind == "fabric" {
				return host.fabricStageBusy[trigger.Expand(vars).LockKey()]
			}
		}
		return false
	}
	activate := func(button ui.Element, action *engine.CardAction) {
		button.Label(action.Label)
		if blocked(action) {
			button.Disabled(true)
			return
		}
		button.Style(s.Cursor(s.CursorPointer), s.Hover(s.Opacity(.86))).OnClick(func() {
			host.dispatchCardAction(script, *action, nil, nil)
		})
	}
	renderOptionPills := func(opts []engine.TileOption, keyPrefix string, compact bool) {
		if len(opts) == 0 {
			return
		}
		rowH := float32(26)
		if compact {
			rowH = 24
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(5)).Children(func() {
			for i, opt := range opts {
				bg, fg, edge := palette.chip, palette.muted, palette.hairline
				if opt.Checked {
					bg, fg, edge = palette.text, palette.card, palette.text
				}
				b := ui.ButtonBase().Key(fmt.Sprintf("%s-opt:%d", keyPrefix, i)).Label(opt.Label).
					Style(s.Height(rowH), s.Padding(0, 9), s.Radius(rowH/2), s.Background(bg), s.BorderWidth(1), s.BorderColor(edge), s.Align(s.Center), s.Justify(s.Center))
				b.Children(func() {
					ui.Text(opt.Label).Style(s.FontSize(11.5), s.FontWeight(550), s.TextColor(fg), s.SingleLine(true))
				})
				action := opt.Action
				action.Label = opt.Label
				activate(b, &action)
			}
		})
	}

	gap := float32(7)
	if detail {
		gap = 12
	}

	renderHeroCard := func(hero engine.Tile, heroHeight, heroWidth float32) {
		if hero.Value == "" && hero.Title == "" {
			return
		}
		ink := accessoryTileColors(hero, palette.dark)
		padV := float32(10)
		innerGap := float32(5)
		if heroHeight < 76 {
			padV = 8
			innerGap = 4
		} else if heroHeight < 82 {
			innerGap = 4
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(heroHeight), s.NoShrink(true), s.Radius(14), s.Background(ink.background), s.BorderWidth(1), s.BorderColor(ink.edge), s.Overflow(s.Clip), s.Justify(s.Center), s.Padding(padV, 14), s.Gap(innerGap)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						if heroWidth >= 180 && hero.Icon != "" {
							widgetIcon(hero.Icon, 14, ink.accent)
						}
						tileText(hero.Title, 12.5, 600, ink.accent)
					})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
						fontSize := float32(22)
						if heroHeight >= 80 && heroWidth >= 220 {
							fontSize = 28
						}
						ui.Text(hero.Value).Style(s.FontSize(fontSize), s.FontWeight(600), s.LetterSpacing(-0.6), s.TextColor(ink.foreground), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"), s.NoShrink(true))
						if hero.Note != "" && heroWidth >= 210 && (heroHeight >= 74 || hero.Progress == nil) {
							tileText(hero.Note, 12, 500, ink.accent.Alpha(0.85))
						}
					})
				})
				if hero.Action != nil && heroWidth >= 138 {
					button := ui.ButtonBase().Key("tile-hero:" + script.ID).Tooltip(hero.Action.Label)
					activate(button, hero.Action)
					button.Style(s.Width(36), s.Height(36), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(18), s.Background(ink.accent.Alpha(.13)), s.BorderWidth(1), s.BorderColor(ink.accent.Alpha(.22))).Children(func() {
						widgetIcon(firstNonEmpty(hero.Action.Icon, "power"), 17, ink.accent)
					})
				}
			})
			if hero.Progress != nil && heroHeight >= 74 {
				ui.Box().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(ink.accent.Alpha(.14))).Children(func() {
					ui.Box().Style(s.Width(s.Percent(float32(max(0, min(100, *hero.Progress))))), s.Height(4), s.Radius(2), s.Background(ink.accent))
				})
			}
		})
	}

	renderRangeControl := func(control engine.TileRange, index int, compactCard bool) {
		if control.Min >= control.Max || control.Step <= 0 || control.Param == "" {
			return
		}
		value := ui.NewSignal(max(control.Min, min(control.Max, control.Value)))
		disabled := blocked(&control.Action)
		apply := func() {
			action := control.Action
			action.Params = maps.Clone(action.Params)
			if action.Params == nil {
				action.Params = map[string]any{}
			}
			action.Params[control.Param] = value.Peek()
			host.dispatchCardAction(script, action, nil, nil)
		}
		rangeIcon := tileRangeIcon(control)
		if compactCard {
			ui.Column().Key(fmt.Sprintf("tile-range-card:%s:%d", script.ID, index)).Style(s.Width(s.Fill), s.Radius(12), s.Background(palette.card), s.BorderWidth(1), s.BorderColor(palette.hairline), s.Padding(9, 12), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
					if rangeIcon != "" {
						widgetIcon(rangeIcon, 14, palette.muted)
					}
					tileText(control.Label, 12, 600, palette.muted).Style(s.Grow(1))
					ui.Dynamic(func() {
						tileText(strconv.FormatFloat(value.Get(), 'f', -1, 64)+control.Unit, 14, 650, palette.text).Style(s.NoShrink(true))
					})
					b := btn(tr("应用")).Label(control.Action.Label).Disabled(disabled).Style(s.Height(24), s.Padding(0, 9), s.Radius(6), s.NoShrink(true))
					b.OnClick(func() {
						if value.Peek() != control.Value {
							apply()
						}
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					tileText(strconv.FormatFloat(control.Min, 'f', -1, 64)+control.Unit, 11, 500, palette.faint).Style(s.NoShrink(true))
					ui.StepSlider(value, control.Min, control.Max, control.Step).Label(control.Label).Disabled(disabled).Style(s.Grow(1), s.MinWidth(60))
					tileText(strconv.FormatFloat(control.Max, 'f', -1, 64)+control.Unit, 11, 500, palette.faint).Style(s.NoShrink(true))
				})
			})
			return
		}
		ui.Row().Key(fmt.Sprintf("tile-range:%s:%d", script.ID, index)).Style(s.Height(32), s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
			if rangeIcon != "" {
				widgetIcon(rangeIcon, 13, palette.muted)
			}
			tileText(control.Label, 12, 500, palette.muted)
			ui.StepSlider(value, control.Min, control.Max, control.Step).Label(control.Label).Disabled(disabled).Style(s.Grow(1), s.MinWidth(36))
			ui.Dynamic(func() {
				tileText(strconv.FormatFloat(value.Get(), 'f', -1, 64)+control.Unit, 12, 600, palette.text).Style(s.MinWidth(40))
			})
			b := btn(tr("应用")).Label(control.Action.Label).Disabled(disabled)
			b.OnClick(func() {
				if value.Peek() != control.Value {
					apply()
				}
			})
		})
	}

	renderGrid := func(items []engine.Tile, rowHeight float32, rows int, shortcuts bool, tag string, gridWidth float32) {
		columns := 2
		if gridWidth >= 560 {
			columns = min(4, int(gridWidth/170))
		} else if gridWidth >= 470 && detail {
			columns = 3
		} else if gridWidth < 212 {
			columns = 1
		}
		cellWidth := (gridWidth+gap)/float32(columns) - gap
		if !detail {
			items = items[:min(len(items), max(0, rows*columns))]
		}
		tileRadius := float32(14)
		if shortcuts {
			tileRadius = 10
		}
		compactCell := cellWidth < 200
		for start := 0; start < len(items); start += columns {
			rowEnd := min(start+columns, len(items))
			rowItems := items[start:rowEnd]
			ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.MinHeight(rowHeight)).Children(func() {
				for offset, tile := range rowItems {
					colors := accessoryTileColors(tile, palette.dark)
					hasDetailBtn := tile.Detail != nil
					hasOpts := len(tile.Options) > 0 && detail

					drawTileBox := func() {
						padX := float32(12)
						rowGap := float32(9)
						if compactCell {
							padX = 10
							rowGap = 7
						}
						if cellWidth < 145 {
							padX = 8
							rowGap = 6
						}
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(rowGap), s.Padding(0, padX)).Children(func() {
							if tile.Icon != "" && (shortcuts || cellWidth >= 120) {
								if !shortcuts && hasDetailBtn && cellWidth < 170 {
									widgetIcon(tile.Icon, 15, colors.accent).Style(s.NoShrink(true))
								} else {
									iconSz := float32(32)
									svgSz := float32(16)
									if compactCell || rowHeight < 64 {
										iconSz = 26
										svgSz = 14
									}
									ui.Box().Style(s.Width(iconSz), s.Height(iconSz), s.Radius(iconSz/2), s.Background(colors.accent.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
										widgetIcon(tile.Icon, svgSz, colors.accent)
									})
								}
							}
							if shortcuts {
								tileText(tile.Title, 12.5, 600, colors.foreground).Style(s.Grow(1))
								return
							}
							titleSize := float32(13)
							if cellWidth < 190 {
								titleSize = 12.5
							}
							showNote := tile.Note != "" && cellWidth >= 165
							hasSubRow := tile.State == "on" || tile.State == "off" || tile.State == "offline" || tile.Value != "" || showNote
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								tileText(tile.Title, titleSize, 600, colors.foreground)
								if hasSubRow {
									ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
										if tile.State == "on" || tile.State == "off" || tile.State == "offline" {
											dotColor := colors.accent
											if tile.State != "on" {
												dotColor = palette.faint.Alpha(0.55)
											}
											ui.Box().Style(s.Width(5), s.Height(5), s.Radius(2.5), s.Background(dotColor), s.NoShrink(true))
										}
										if tile.Value != "" {
											tileText(tile.Value, 11.5, 500, colors.accent).Style(s.NoShrink(true))
										}
										if showNote {
											noteColor := colors.accent.Alpha(.72)
											if tile.Tone == "" || tile.Tone == "neutral" {
												noteColor = palette.faint
											}
											tileText(tile.Note, 11, 450, noteColor)
										}
									})
								}
							})
							if hasDetailBtn {
								btnSz := float32(26)
								btnSvg := float32(13)
								if compactCell {
									btnSz = 24
									btnSvg = 12
								}
								db := ui.ButtonBase().Key(fmt.Sprintf("tile-detail:%s:%s:%d", script.ID, tag, start+offset)).Tooltip(tile.Detail.Label).Label(tile.Detail.Label)
								activate(db, tile.Detail)
								db.Style(s.Width(btnSz), s.Height(btnSz), s.Radius(btnSz/2), s.Background(colors.accent.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
									widgetIcon(firstNonEmpty(tile.Detail.Icon, "sliders-horizontal"), btnSvg, colors.accent)
								})
							}
						})
					}

					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
						cell := ui.Box()
						if tile.Action != nil {
							cell = ui.ButtonBase().Key(fmt.Sprintf("tile:%s:%s:%d", script.ID, tag, start+offset))
							activate(cell, tile.Action)
						}
						cell.Style(s.Width(s.Fill), s.Height(rowHeight), s.NoShrink(true), s.Radius(tileRadius), s.Overflow(s.Clip), s.Background(colors.background), s.BorderWidth(1), s.BorderColor(colors.edge)).Children(drawTileBox)
						if hasOpts {
							renderOptionPills(tile.Options, fmt.Sprintf("tileopt:%s:%s:%d", script.ID, tag, start+offset), !detail)
						}
					})
				}
			})
		}
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap))
	if !detail {
		root.Style(s.Height(max(0, height)), s.Overflow(s.Clip))
	}
	root.Children(func() {
		// Compact height budget accounting (only applied to fixed-height card surface).
		// Subtract 4px when !detail && !small because the card header pill ("详情") is 28px tall.
		remainingH := height
		if !detail && !small {
			remainingH = max(0, height-4)
		}
		if !small {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(26), s.Gap(8)).Children(func() {
				tileText(state.res.Sub, 12, 500, palette.muted).Style(s.Grow(1))
				if len(meta.Dims) > 0 && width >= 245 {
					indices, _ := host.viewOf(script.ID, meta.Dims)
					choices := meta.Dims[0].Options
					labels := make([]string, len(choices))
					for index, choice := range choices {
						labels[index] = choice.Label
					}
					if len(labels) > 1 {
						selected := indices[0]
						segmented(&selected, func() {
							if live {
								host.setDimIndex(script.ID, meta.Dims, 0, selected)
								host.bump()
							}
						}, labels...).Style(s.Height(26))
					}
				}
			})
			remainingH -= 26 + gap
		}
		if len(board.Filters) > 0 && !small {
			renderOptionPills(board.Filters, "board-filters:"+script.ID, true)
			if !detail {
				remainingH -= 24 + gap
			}
		}

		hero := board.Hero
		hasHero := hero.Value != "" || hero.Title != ""
		wideMode := !detail && !small && width >= 480 && height < 230
		if wideMode {
			wideItems := board.Items
			if len(wideItems) == 0 && len(board.Groups) > 0 {
				wideItems = flattenGroupTiles(board.Groups, hero.Title)
			}
			if hasHero && (len(wideItems) > 0 || len(board.Ranges) > 0) {
				colGap := float32(10)
				availW := max(0, width-2)
				leftW := (availW - colGap) * 0.41
				rightW := availW - colGap - leftW
				ui.Row().Style(s.Width(s.Fill), s.Height(max(0, remainingH)), s.Gap(colGap)).Children(func() {
					ui.Column().Style(s.Width(leftW), s.NoShrink(true), s.Height(max(0, remainingH)), s.Gap(gap)).Children(func() {
						showWideSC := len(board.Shortcuts) > 0 && remainingH >= 104
						scH := float32(34)
						heroH := remainingH
						if showWideSC {
							heroH = max(68, remainingH-scH-gap)
						}
						renderHeroCard(hero, heroH, leftW)
						if showWideSC {
							renderGrid(board.Shortcuts, scH, 1, true, "sc", leftW)
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(max(0, remainingH)), s.Gap(gap)).Children(func() {
						rightRem := remainingH
						if len(board.Ranges) > 0 {
							maxR := min(len(board.Ranges), max(0, int((rightRem+gap)/(32+gap))))
							for i := 0; i < maxR; i++ {
								renderRangeControl(board.Ranges[i], i, false)
								rightRem -= 32 + gap
							}
						}
						if len(wideItems) > 0 && rightRem >= 48 {
							rows := 1
							rowH := min(66, rightRem)
							if rightRem >= 115 {
								rows = 2
								rowH = min(66, (rightRem-gap)/2)
							}
							renderGrid(wideItems, rowH, rows, false, "wide", rightW)
						}
					})
				})
				return
			}
		}

		ranges := board.Ranges
		// Home card with room groups shows summary + room tiles; sliders live in detail/flyout.
		if !detail && len(board.Groups) > 0 {
			ranges = nil
		}
		showHeroOpts := hasHero && len(hero.Options) > 0 && (detail || len(board.Groups) == 0)
		if !detail && showHeroOpts {
			remainingH -= 24 + gap
		}
		if !detail {
			ranges = ranges[:min(len(ranges), max(0, int((remainingH-68)/40)))]
		}
		remainingH -= float32(len(ranges)) * (32 + gap)

		shortcutHeight := float32(38)
		if detail {
			shortcutHeight = 42
		} else if remainingH < 130 {
			shortcutHeight = 36
		}
		showShortcuts := !small && len(board.Shortcuts) > 0 && (detail || remainingH >= 110)
		if showShortcuts {
			remainingH -= shortcutHeight + gap
		}

		heroHeight := float32(86)
		if detail {
			heroHeight = 104
		}
		if !detail && hasHero {
			heroHeight = min(heroHeight, remainingH)
			if !small && remainingH >= 129 && (len(board.Items) > 0 || len(board.Groups) > 0) {
				heroHeight = max(68, min(heroHeight, remainingH-54-gap))
			}
		}

		if hasHero {
			renderHeroCard(hero, heroHeight, width)
			remainingH -= heroHeight + gap
			if showHeroOpts {
				renderOptionPills(hero.Options, "hero-pills:"+script.ID, !detail)
			}
		}

		// Ranges: compact inline on small cards; crisp Paper & Ink slider cards in detail/flyout.
		for index, control := range ranges {
			renderRangeControl(control, index, detail)
		}

		// Device / scene items & room groups
		effectiveItems := board.Items
		showGroups := len(board.Groups) > 0 && (detail || (len(board.Items) == 0 && groupsFitBudget(board.Groups, width, gap, remainingH)))
		if !detail && len(effectiveItems) == 0 && len(board.Groups) > 0 && !showGroups {
			effectiveItems = flattenGroupTiles(board.Groups, hero.Title)
		}

		if len(effectiveItems) > 0 && (detail || remainingH >= 54) {
			rows := 0
			rowHeight := float32(76)
			if detail {
				rows = 999
			} else {
				rows = min(2, max(0, int((remainingH+gap)/(54+gap))))
				if rows > 0 {
					rowHeight = max(54, min(70, (remainingH-float32(rows-1)*gap)/float32(rows)))
				}
			}
			if rows > 0 {
				renderGrid(effectiveItems, rowHeight, rows, false, "items", width)
			}
		}

		if showGroups {
			for index, group := range board.Groups {
				if len(group.Items) == 0 {
					continue
				}
				groupRows := (len(group.Items) + 1) / 2
				groupHeight := float32(76)
				if !detail {
					columns := 2
					if width >= 560 {
						columns = min(4, int(width/170))
					} else if width < 212 {
						columns = 1
					}
					groupRows = (len(group.Items) + columns - 1) / columns
					groupHeight = 58
					remainingH -= 22 + gap
					groupRows = min(groupRows, int((remainingH+gap)/(groupHeight+gap)))
					if groupRows < 1 {
						break
					}
					remainingH -= float32(groupRows)*(groupHeight+gap) - gap
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(22), s.Padding(0, 4)).Children(func() {
					ui.Text(group.Title).Style(s.FontSize(12.5), s.FontWeight(650), s.TextColor(palette.muted), s.Grow(1))
					tileText(strconv.Itoa(len(group.Items)), 11.5, 500, palette.faint)
				})
				renderGrid(group.Items, groupHeight, groupRows, false, fmt.Sprintf("group:%d", index), width)
			}
		}

		if showShortcuts {
			renderGrid(board.Shortcuts, shortcutHeight, 1, true, "sc", width)
		}
		if detail && len(board.Controls) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				for index, action := range board.Controls {
					button := btn(action.Label).Key(fmt.Sprintf("tile-control:%s:%d", script.ID, index))
					activate(button, &action)
				}
			})
		}
		if detail && len(meta.Vars) > 0 {
			btn(tr("组件参数")).Key("tile-settings:" + script.ID).OnClick(func() {
				host.tileSettings[script.ID] = !host.tileSettings[script.ID]
				host.bump()
			})
			if host.tileSettings[script.ID] {
				host.varRow(script, meta)
			}
		}
	})
}
