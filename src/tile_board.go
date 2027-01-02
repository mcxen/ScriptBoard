package main

import (
	"fmt"
	"maps"
	"strconv"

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
		return tileInk{colors("#FFF7DF", "#3A2E1B"), colors("#F5DA9B", "#6E552B"), colors("#3D2A12", "#FFEECB"), colors("#8C5108", "#FFC65A")}
	case "rose":
		return tileInk{colors("#FFF0F4", "#352129"), colors("#F7D0DC", "#633746"), colors("#48232F", "#FFE5EC"), colors("#99364D", "#FFA7BA")}
	case "mint":
		return tileInk{colors("#E7F9EF", "#1B3028"), colors("#BCE9CD", "#2E5747"), colors("#123D30", "#DAFFEC"), colors("#186547", "#79E0AF")}
	case "lilac":
		return tileInk{colors("#F2ECFF", "#2A233C"), colors("#DCCEFF", "#4D3E68"), colors("#372653", "#EDE3FF"), colors("#68479B", "#C5ACFF")}
	case "sky":
		return tileInk{colors("#EAF5FF", "#1A2B40"), colors("#C5E1FA", "#305070"), colors("#14365A", "#DEEEFF"), colors("#245D95", "#8CC9FF")}
	case "blue", "green":
		fill := colors("#2176C7", "#215D98")
		if tone == "green" {
			fill = colors("#23855E", "#216E4B")
		}
		return tileInk{fill, fill, s.Hex("#FFFFFF"), s.Hex("#FFFFFF")}
	default:
		palette := pal()
		return tileInk{palette.chip, palette.hairline, palette.text, palette.muted}
	}
}

// accessoryTileColors applies HomeKit-like on/off dimming for neutral tiles when
// Tile.State is "on"/"off"/"offline" while preserving explicit colored tones.
func accessoryTileColors(tile engine.Tile, dark bool) tileInk {
	ink := tileColors(tile.Tone, dark)
	if tile.Tone == "" || tile.Tone == "neutral" {
		p := pal()
		switch tile.State {
		case "on":
			return tileInk{p.card, ink.edge, p.text, p.accent}
		case "offline", "off":
			return tileInk{p.chip, p.hairline, p.muted, p.faint}
		}
	}
	return ink
}

func tileText(text string, size float32, weight s.Weight, color s.Color) ui.Element {
	return ui.Text(text).Style(s.FontSize(size), s.FontWeight(weight), s.TextColor(color), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
}

func (host *app) tileBoard(script store.Script, state *runState, meta engine.Meta, width, height float32, detail bool) {
	board := state.res.Tiles
	palette := pal()
	// Flyout menu-bar panels pass detail=false with fixed panel height; use scroll when requested.
	small := !detail && (height < 120 || width < 215)
	large := detail || height >= 260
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

	gap := float32(8)
	if detail {
		gap = 12
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap))
	if !detail {
		root.Style(s.Height(max(0, height)), s.Overflow(s.Clip))
	}
	root.Children(func() {
		// Compact height budget accounting (only applied to fixed-height card surface)
		remainingH := height
		if !small {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(29), s.Gap(8)).Children(func() {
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
						}, labels...)
					}
				}
			})
			remainingH -= 29 + gap
		}
		if len(board.Filters) > 0 && !small {
			renderOptionPills(board.Filters, "board-filters:"+script.ID, true)
			if !detail {
				remainingH -= 28 + gap
			}
		}
		ranges := board.Ranges
		// Home card with room groups shows summary + room tiles; sliders live in detail/flyout.
		if !detail && len(board.Groups) > 0 {
			ranges = nil
		}
		if !detail {
			ranges = ranges[:min(len(ranges), max(0, int((remainingH-66)/40)))]
		}
		remainingH -= float32(len(ranges)) * (32 + gap)
		showShortcuts := !small && len(board.Shortcuts) > 0 && (detail || remainingH >= 110)
		shortcutHeight := float32(42)
		if large {
			shortcutHeight = 50
		}
		if showShortcuts {
			remainingH -= shortcutHeight + gap
		}
		heroHeight := float32(108)
		if detail {
			heroHeight = 122
		}
		if !detail {
			heroHeight = min(heroHeight, remainingH)
			if !small && remainingH >= 112 && (len(board.Items) > 0 || len(board.Groups) > 0) {
				heroHeight = min(heroHeight, remainingH-55)
			}
		}

		// Hero card (HomeKit room-accessory summary)
		hero := board.Hero
		ink := accessoryTileColors(hero, palette.dark)
		if hero.Value != "" || hero.Title != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(heroHeight), s.NoShrink(true), s.Radius(16), s.Background(ink.background), s.BorderWidth(1), s.BorderColor(ink.edge), s.Overflow(s.Clip), s.Justify(s.Center), s.Padding(12, 14), s.Gap(6)).Children(func() {
				if hero.Icon != "" && width > 235 {
					right := float32(-6)
					if hero.Action != nil {
						right = 48
					}
					widgetIcon(hero.Icon, min(92, heroHeight*.88), ink.accent.Alpha(.13)).Style(s.Position(s.Absolute), s.Right(right), s.Bottom(-7)).PassThrough(true)
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
							if width >= 200 && hero.Icon != "" {
								widgetIcon(hero.Icon, 14, ink.accent)
							}
							tileText(hero.Title, 13, 600, ink.accent)
						})
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9)).Children(func() {
							fontSize := float32(22)
							if heroHeight >= 90 && width >= 245 {
								fontSize = 32
							}
							tileText(hero.Value, fontSize, 650, ink.foreground).Style(s.NoShrink(true))
							if width >= 242 && hero.Note != "" {
								tileText(hero.Note, 12, 500, ink.accent)
							}
						})
					})
					if hero.Action != nil && width >= 138 {
						button := ui.ButtonBase().Key("tile-hero:" + script.ID).Tooltip(hero.Action.Label)
						activate(button, hero.Action)
						button.Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(20), s.Background(ink.accent.Alpha(.15))).Children(func() {
							widgetIcon(firstNonEmpty(hero.Action.Icon, "power"), 20, ink.accent)
						})
					}
				})
				if hero.Progress != nil && heroHeight >= 90 {
					ui.Box().Style(s.Width(s.Fill), s.Height(5), s.Radius(3), s.Background(ink.accent.Alpha(.14))).Children(func() {
						ui.Box().Style(s.Width(s.Percent(float32(max(0, min(100, *hero.Progress))))), s.Height(5), s.Radius(3), s.Background(ink.accent))
					})
				}
			})
			remainingH -= heroHeight + gap
			if len(hero.Options) > 0 && (detail || len(board.Groups) == 0) {
				renderOptionPills(hero.Options, "hero-pills:"+script.ID, !detail)
				if !detail {
					remainingH -= 28 + gap
				}
			}
		}

		// Ranges: compact inline on small cards; large HomeKit-style rounded cards in detail/flyout.
		for index, control := range ranges {
			if control.Min >= control.Max || control.Step <= 0 || control.Param == "" {
				continue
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
			if detail {
				// HomeKit accessory slider card: label header, value readout, wide slider
				ui.Column().Key(fmt.Sprintf("tile-range-card:%s:%d", script.ID, index)).Style(s.Width(s.Fill), s.Radius(14), s.Background(palette.card), s.BorderWidth(1), s.BorderColor(palette.hairline), s.Padding(12, 14), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						tileText(control.Label, 12.5, 600, palette.muted).Style(s.Grow(1))
						ui.Dynamic(func() {
							tileText(strconv.FormatFloat(value.Get(), 'f', -1, 64)+control.Unit, 14, 650, palette.text).Style(s.NoShrink(true))
						})
						b := btn(tr("应用")).Label(control.Action.Label).Disabled(disabled).Style(s.NoShrink(true))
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
			} else {
				ui.Row().Key(fmt.Sprintf("tile-range:%s:%d", script.ID, index)).Style(s.Height(32), s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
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
		}

		columns := 2
		if width >= 560 {
			columns = min(4, int(width/170))
		} else if width >= 470 && detail {
			columns = 3
		} else if width < 212 {
			columns = 1
		}
		cellWidth := (width+gap)/float32(columns) - gap
		grid := func(items []engine.Tile, rowHeight float32, rows int, shortcuts bool, tag string) {
			if !detail {
				items = items[:min(len(items), max(0, rows*columns))]
			}
			for start := 0; start < len(items); start += columns {
				rowEnd := min(start+columns, len(items))
				rowItems := items[start:rowEnd]
				ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.MinHeight(rowHeight)).Children(func() {
					for offset, tile := range rowItems {
						colors := accessoryTileColors(tile, palette.dark)
						hasDetailBtn := tile.Detail != nil
						hasOpts := len(tile.Options) > 0 && detail

						// Build outer cell: if options exist, stack options under main tile in a group
						drawTileBox := func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(0, 12)).Children(func() {
								if tile.Icon != "" && (shortcuts || cellWidth >= 180) {
									ibg := colors.accent.Alpha(.12)
									iconSz := float32(30)
									if rowHeight >= 70 {
										iconSz = 34
									}
									ui.Box().Style(s.Width(iconSz), s.Height(iconSz), s.Radius(iconSz/2), s.Background(ibg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
										widgetIcon(tile.Icon, iconSz*.5+2, colors.accent)
									})
								}
								if shortcuts {
									tileText(tile.Title, 13, 600, colors.foreground).Style(s.Grow(1))
									return
								}
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
									tileText(tile.Title, 13, 600, colors.foreground)
									ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5)).Children(func() {
										if tile.State == "on" || tile.State == "off" || tile.State == "offline" {
											dotColor := colors.accent
											if tile.State != "on" {
												dotColor = palette.faint.Alpha(0.55)
											}
											ui.Box().Style(s.Width(5), s.Height(5), s.Radius(2.5), s.Background(dotColor), s.NoShrink(true))
										}
										tileText(tile.Value, 11.5, 500, colors.accent).Style(s.NoShrink(true))
										if tile.Note != "" && cellWidth >= 210 {
											tileText(tile.Note, 11, 450, colors.accent.Alpha(.8))
										}
									})
								})
								if hasDetailBtn {
									db := ui.ButtonBase().Key(fmt.Sprintf("tile-detail:%s:%s:%d", script.ID, tag, start+offset)).Tooltip(tile.Detail.Label).Label(tile.Detail.Label)
									activate(db, tile.Detail)
									db.Style(s.Width(26), s.Height(26), s.Radius(13), s.Background(colors.accent.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
										widgetIcon(firstNonEmpty(tile.Detail.Icon, "sliders-horizontal"), 13, colors.accent)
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
							cell.Style(s.Width(s.Fill), s.Height(rowHeight), s.NoShrink(true), s.Radius(14), s.Overflow(s.Clip), s.Background(colors.background), s.BorderWidth(1), s.BorderColor(colors.edge)).Children(drawTileBox)
							if hasOpts {
								renderOptionPills(tile.Options, fmt.Sprintf("tileopt:%s:%s:%d", script.ID, tag, start+offset), !detail)
							}
						})
					}
				})
			}
		}

		rows := min(2, max(0, int(remainingH/(64+gap))))
		rowHeight := float32(74)
		if detail {
			rowHeight = 78
		} else if rows > 0 {
			rowHeight = min(86, remainingH/float32(rows)-gap)
		}
		if len(board.Items) > 0 && (rows > 0 || detail) && (detail || len(board.Groups) == 0) {
			grid(board.Items, rowHeight, rows, false, "items")
		}

		for index, group := range board.Groups {
			if len(group.Items) == 0 {
				continue
			}
			groupRows := (len(group.Items) + columns - 1) / columns
			groupHeight := float32(78)
			if !detail {
				groupHeight = 64
				remainingH -= 24 + gap
				groupRows = min(groupRows, int(remainingH/(groupHeight+gap)))
				if groupRows < 1 {
					break
				}
				remainingH -= float32(groupRows) * (groupHeight + gap)
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(24), s.Padding(0, 4)).Children(func() {
				ui.Text(group.Title).Style(s.FontSize(12.5), s.FontWeight(650), s.TextColor(palette.muted), s.Grow(1))
				tileText(strconv.Itoa(len(group.Items)), 11.5, 500, palette.faint)
			})
			grid(group.Items, groupHeight, groupRows, false, fmt.Sprintf("group:%d", index))
		}

		if showShortcuts {
			grid(board.Shortcuts, shortcutHeight, 1, true, "sc")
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
