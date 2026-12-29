package barui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

type FieldFocus struct {
	key        string
	start, end int
}

func formatNumericReadout(v float64, unit string) string {
	txt := strconv.FormatFloat(v, 'f', -1, 64)
	if unit != "" {
		return txt + " " + unit
	}
	return txt
}

func snapSteppedValue(v, lo, hi, step float64) float64 {
	if step > 0 {
		steps := math.Round((v - lo) / step)
		v = lo + steps*step
		// Avoid IEEE-754 trailing artifacts like 0.30000000000000004.
		v = math.Round(v*1e9) / 1e9
	}
	return max(lo, min(hi, v))
}

func renderField(node *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := node.Props
	key, _ := PropString(props, "key")
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")
	value := node.InputValue()
	placeholder, _ := PropString(props, "placeholder")
	disabled := propBool(props, "disabled", false)
	baseTh := st.themeFor(th)
	change := func(next any) { opts.fireActionArg(node.OnChangeID, next) }

	fieldWrapper(node, true).Children(func() {
		trailing := ""
		if node.Type == "Slider" {
			unit, _ := PropString(props, "unit")
			if propBool(props, "showValue", false) || unit != "" {
				lo, _ := toFloat64(props["min"])
				hi, ok := toFloat64(props["max"])
				if !ok || hi <= lo {
					hi = lo + 100
				}
				current, _ := toFloat64(props["value"])
				trailing = formatNumericReadout(max(lo, min(hi, current)), unit)
			}
		}
		if node.Type != "Checkbox" {
			renderFieldHeader(label, description, trailing, st)
		}
		var field ui.Element
		switch node.Type {
		case "Checkbox":
			checked := ui.NewSignal(propBool(props, "checked", false))
			field = ui.Checkbox(checked, label).OnChange(func() { change(checked.Peek()) })
			if description != "" {
				ui.Text(description).Style(s.FontSize(DetailFontCaption), s.TextColor(st.pal.TextMuted), s.Wrap(true))
			}
		case "Select":
			field = renderSelectField(node, baseTh, opts, st, value, placeholder, disabled, change)
		case "NumberInput", "Slider":
			lo, _ := toFloat64(props["min"])
			hi, ok := toFloat64(props["max"])
			if !ok || hi <= lo {
				hi = lo + 100
			}
			step, _ := toFloat64(props["step"])
			current, _ := toFloat64(props["value"])
			number := ui.NewSignal(max(lo, min(hi, current)))
			if node.Type == "Slider" {
				if step > 0 {
					field = ui.StepSlider(number, lo, hi, step)
				} else {
					field = ui.Slider(number, lo, hi)
				}
				dragging := false
				initial := number.Peek()
				field.DragAxis(s.Horizontal).OnPointer(func(event ui.PointerEvent) {
					switch event.Kind {
					case ui.PointerPress:
						dragging, initial = true, number.Peek()
					case ui.PointerRelease:
						dragging = false
						if number.Peek() != initial {
							change(number.Peek())
						}
					case ui.PointerCancel:
						dragging = false
						number.Set(initial)
					}
				}).OnChange(func() {
					if !dragging {
						change(number.Peek())
					}
				})
			} else {
				if step <= 0 {
					step = 1
				}
				committed := number.Peek()
				commit := func() {
					if next := number.Peek(); next != committed {
						committed = next
						change(next)
					}
				}
				field = ui.NumberInput(number, lo, hi, step).OnChange(func() {
					if !ui.Current().FocusTakesText() {
						commit()
					}
				}).OnFocusLeave(commit).OnShortcut(0, ui.KeyEnter, commit)
			}
		default:
			text := ui.NewSignal(value)
			limit, _ := PropFloat(props, "maxLength")
			focusKey := key
			if focusKey == "" {
				focusKey = node.OnChangeID + ":" + node.OnSubmitID + ":" + placeholder
			}
			focusKey = opts.pageScrollKey(node.Type + ":" + focusKey)
			focus := opts.FieldFocus
			restore := focus != nil && focus.key == focusKey && !disabled
			var selection func() (int, int)
			onChange := func() {
				if focus != nil {
					focus.key = focusKey
					focus.start, focus.end = selection()
				}
				change(text.Peek())
			}
			submit := func() { opts.fireActionArg(node.OnSubmitID, text.Peek()) }
			if node.Type == "TextArea" {
				lines, ok := PropFloat(props, "rows")
				if !ok {
					lines = 3
				}
				count := int(clampF(lines, 1, 12))
				area := ui.TextArea(text).Lines(count, count).Placeholder(placeholder).MaxLength(int(limit)).OnChange(onChange)
				selection = area.TextSelection
				if restore {
					area.SetTextSelection(focus.start, focus.end)
				}
				if node.OnSubmitID != "" {
					area.OnSubmit(submit)
				}
				field = area.Element
			} else {
				input := ui.TextInput(text).Placeholder(placeholder).MaxLength(int(limit)).OnChange(onChange)
				selection = input.TextSelection
				if restore {
					input.SetTextSelection(focus.start, focus.end)
				}
				input.Password(props["type"] == "password" || propBool(props, "password", false))
				if node.OnSubmitID != "" {
					input.OnSubmit(submit)
				}
				field = input.Element
			}
			if focus != nil {
				field.OnFocus(func(active bool) {
					if active {
						focus.key = focusKey
						focus.start, focus.end = selection()
					} else if focus.key == focusKey {
						*focus = FieldFocus{}
					}
				})
			}
			if restore {
				field.AutoFocus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if key != "" {
			field.Key(key)
		}
		if label != "" {
			field.Label(label)
		}
		field.Disabled(disabled || (node.Type == "Select" && len(parseSelectOptions(props)) == 0)).
			Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(DetailFontControl), s.TextColor(st.pal.Text))
	})
}

func parseSelectOptions(props map[string]any) []bar.ChoiceOption {
	options, _ := bar.ParseChoiceOptions(props["options"])
	return options
}

func renderSelectField(node *bar.Node, baseTh Theme, opts RenderOptions, st renderState, value, placeholder string, disabled bool, change func(any)) ui.Element {
	options := parseSelectOptions(node.Props)
	labelByVal := make(map[string]string, len(options))
	disabledByVal := make(map[string]bool, len(options))
	for _, opt := range options {
		labelByVal[opt.Value] = opt.Label
		disabledByVal[opt.Value] = opt.Disabled
	}
	selectedVal := ""
	if _, exists := labelByVal[value]; exists {
		selectedVal = value
	}
	choice := ui.NewSignal(selectedVal)
	sel := ui.SelectBase(choice)

	triggerBG := baseTh.SurfaceElevated
	if baseTh.Dark {
		triggerBG = baseTh.SurfaceSubtle
	}
	triggerAttrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(DetailControlMinHeight),
		s.Padding(6, 10),
		s.Gap(DetailItemGap),
		s.Radius(DetailRadiusControl),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(triggerBG),
		s.BorderWidth(1),
		s.BorderColor(st.pal.Border),
	}
	if !disabled && len(options) > 0 {
		triggerAttrs = append(triggerAttrs,
			s.Cursor(s.CursorPointer),
			s.Hover(s.BorderColor(baseTh.BorderStrong), s.Background(baseTh.SurfaceHover)),
			s.Focused(s.BorderColor(baseTh.Accent)),
		)
	} else {
		triggerAttrs = append(triggerAttrs, s.Opacity(0.5))
	}

	trigger := sel.Trigger.Style(triggerAttrs...)
	trigger.OnChange(func() {
		next := choice.Peek()
		if next != "" && !disabledByVal[next] {
			change(next)
		}
	})
	trigger.Children(func() {
		shown := func() string {
			cur := choice.Get()
			if lbl, ok := labelByVal[cur]; ok && lbl != "" {
				return lbl
			}
			return placeholder
		}
		ui.Text(shown).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontSize(DetailFontControl),
			s.Dynamic(func() s.Attr {
				if _, ok := labelByVal[choice.Get()]; !ok {
					return s.TextColor(st.pal.TextMuted)
				}
				return s.TextColor(st.pal.Text)
			}),
		)
		if chev := opts.lookupIcon("chevron-down"); chev != nil {
			ui.Icon(chev).Style(s.FontSize(13), s.TextColor(st.pal.TextMuted), s.NoShrink(true))
		} else {
			ui.Text("▾").Style(s.FontSize(11), s.TextColor(st.pal.TextMuted), s.NoShrink(true))
		}
	})

	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Padding(4),
			s.Gap(2),
			s.Radius(DetailRadiusControl),
			s.Background(baseTh.Surface),
			s.BorderWidth(1),
			s.BorderColor(baseTh.BorderStrong),
			s.MinWidth(148),
			s.MaxWidth(420),
			s.MaxHeight(280),
			s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.22)}),
		)
		for _, opt := range options {
			opt := opt
			item := sel.Item(opt.Value).Label(opt.Label)
			itemAttrs := []s.Attr{
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(6, 8),
				s.Gap(DetailItemGap),
				s.Radius(DetailRadiusItem),
				s.Align(s.Center),
			}
			if opt.Disabled {
				item.Disabled(true)
				itemAttrs = append(itemAttrs, s.Opacity(0.45))
			} else {
				itemAttrs = append(itemAttrs,
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(baseTh.SurfaceHover)),
					s.Focused(s.Background(baseTh.SurfaceHover)),
				)
			}
			item.Style(itemAttrs...).Children(func() {
				ui.Text(func() string {
					if choice.Get() == opt.Value {
						return "✓"
					}
					return ""
				}).Style(
					s.Width(12),
					s.NoShrink(true),
					s.FontSize(DetailFontLabel),
					s.FontWeight(600),
					s.TextColor(baseTh.Accent),
				)
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(opt.Label).Style(
						s.FontSize(DetailFontControl),
						s.FontWeight(500),
						s.TextColor(st.pal.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if opt.Description != "" {
						ui.Text(opt.Description).Style(
							s.FontSize(DetailFontCaption),
							s.TextColor(st.pal.TextMuted),
							s.Wrap(true),
						)
					}
				})
			})
		}
	})
	return trigger
}

func renderRadioGroup(node *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := node.Props
	options, _ := bar.ParseChoiceOptions(props["options"])
	if len(options) == 0 {
		return
	}
	key, _ := PropString(props, "key")
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")
	curVal, _ := PropString(props, "value")
	disabled := propBool(props, "disabled", false)
	dirRaw, _ := PropString(props, "direction")
	if dirRaw == "" {
		dirRaw, _ = PropString(props, "orientation")
	}
	horizontal := strings.EqualFold(strings.TrimSpace(dirRaw), "horizontal")
	variantRaw, _ := PropString(props, "variant")
	isCard := strings.EqualFold(strings.TrimSpace(variantRaw), "card")

	baseTh := st.themeFor(th)
	selected := ui.NewSignal(curVal)
	fire := func(next string) {
		if node.OnChangeID != "" {
			opts.fireActionArg(node.OnChangeID, next)
		} else if node.OnClickID != "" {
			opts.fireActionArg(node.OnClickID, next)
		}
	}

	fieldWrapper(node, true).Children(func() {
		renderFieldHeader(label, description, "", st)
		groupAttrs := []s.Attr{
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(DetailItemGap),
		}
		if horizontal {
			groupAttrs = append(groupAttrs, s.Direction(s.Horizontal), s.Wrap(true))
		}
		if disabled {
			groupAttrs = append(groupAttrs, s.Opacity(0.5))
		}
		group := ui.RadioGroup(func() {
			for idx, opt := range options {
				opt := opt
				optDisabled := disabled || opt.Disabled
				rb := ui.RadioBase(selected, opt.Value).
					Key(fmt.Sprintf("radio-%d-%s", idx, opt.Value)).
					Label(opt.Label).
					Disabled(optDisabled)

				rowAttrs := []s.Attr{
					s.Align(s.Center),
					s.Gap(DetailItemGap),
					s.MinWidth(0),
				}
				if !horizontal {
					rowAttrs = append(rowAttrs, s.Width(s.Fill))
				}
				if isCard {
					rowAttrs = append(rowAttrs,
						s.Padding(9, 11),
						s.Radius(DetailRadiusControl),
						s.BorderWidth(1),
						s.BorderColor(st.pal.Border),
						s.Background(baseTh.SurfaceSubtle),
						s.Checked(s.BorderColor(baseTh.Accent), s.Background(baseTh.AccentSurface)),
					)
				} else {
					rowAttrs = append(rowAttrs,
						s.Padding(5, 6),
						s.Radius(DetailRadiusItem),
					)
				}
				if optDisabled {
					if !disabled {
						rowAttrs = append(rowAttrs, s.Opacity(0.45))
					}
				} else {
					rowAttrs = append(rowAttrs,
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(baseTh.SurfaceHover)),
					)
				}
				rb.Style(rowAttrs...).OnChange(func() {
					if !optDisabled && selected.Peek() == opt.Value {
						fire(opt.Value)
					}
				}).Children(func() {
					ui.Dynamic(func() {
						active := selected.Get() == opt.Value
						ringBorder := baseTh.BorderStrong
						ringBG := s.Transparent
						if active {
							ringBorder = baseTh.Accent
							ringBG = baseTh.Accent
						}
						ui.Box().Style(
							s.Width(DetailRadioDotSize),
							s.Height(DetailRadioDotSize),
							s.Radius(DetailRadioDotSize/2),
							s.BorderWidth(1.5),
							s.BorderColor(ringBorder),
							s.Background(ringBG),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.NoShrink(true),
						).Children(func() {
							if active {
								ui.Box().Style(
									s.Width(DetailRadioInnerSize-2),
									s.Height(DetailRadioInnerSize-2),
									s.Radius((DetailRadioInnerSize-2)/2),
									s.Background(s.Hex("#FFFFFF")),
								)
							}
						})
					})
					ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Gap(1)).Children(func() {
						ui.Text(opt.Label).Style(
							s.FontSize(DetailFontControl),
							s.FontWeight(500),
							s.TextColor(st.pal.Text),
							s.Wrap(true),
						)
						if opt.Description != "" {
							ui.Text(opt.Description).Style(
								s.FontSize(DetailFontCaption),
								s.TextColor(st.pal.TextMuted),
								s.Wrap(true),
							)
						}
					})
				})
			}
		}).Style(groupAttrs...)
		if key != "" {
			group.Key(key)
		}
		if label != "" {
			group.Label(label)
		}
	})
}

func renderStepper(node *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := node.Props
	key, _ := PropString(props, "key")
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")
	unit, _ := PropString(props, "unit")
	disabled := propBool(props, "disabled", false)
	lo, _ := toFloat64(props["min"])
	hi, hasMax := toFloat64(props["max"])
	if !hasMax || hi <= lo {
		hi = lo + 100
	}
	step, _ := toFloat64(props["step"])
	if step <= 0 {
		step = 1
	}
	current, _ := toFloat64(props["value"])
	current = snapSteppedValue(current, lo, hi, step)
	baseTh := st.themeFor(th)

	fire := func(next float64) {
		clamped := snapSteppedValue(next, lo, hi, step)
		if clamped == current {
			return
		}
		if node.OnChangeID != "" {
			opts.fireActionArg(node.OnChangeID, clamped)
		} else if node.OnClickID != "" {
			opts.fireActionArg(node.OnClickID, clamped)
		}
	}

	canDec := !disabled && current > lo+1e-9
	canInc := !disabled && current < hi-1e-9
	decLabel := "减少"
	incLabel := "增加"
	langLower := strings.ToLower(opts.Lang)
	if strings.HasPrefix(langLower, "en") {
		decLabel = "Decrease"
		incLabel = "Increase"
	} else if strings.HasPrefix(langLower, "ja") {
		decLabel = "減らす"
		incLabel = "増やす"
	} else if strings.HasPrefix(langLower, "ru") {
		decLabel = "Уменьшить"
		incLabel = "Увеличить"
	}
	if label != "" {
		decLabel = label + " " + decLabel
		incLabel = label + " " + incLabel
	}

	renderControl := func() {
		ctrlBG := baseTh.SurfaceSubtle
		ctrlAttrs := []s.Attr{
			s.Align(s.Center),
			s.Gap(2),
			s.Padding(2),
			s.Radius(DetailRadiusControl),
			s.Background(ctrlBG),
			s.BorderWidth(1),
			s.BorderColor(st.pal.Border),
			s.NoShrink(true),
		}
		if disabled {
			ctrlAttrs = append(ctrlAttrs, s.Opacity(0.5))
		}
		ctrl := ui.Row().Style(ctrlAttrs...)
		if key != "" {
			ctrl.Key(key)
		}
		if label != "" {
			ctrl.Label(label)
		}
		if !disabled {
			ctrl.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				switch ev.Key {
				case ui.KeyLeft, ui.KeyDown:
					if canDec {
						fire(current - step)
					}
					return true
				case ui.KeyRight, ui.KeyUp:
					if canInc {
						fire(current + step)
					}
					return true
				case ui.KeyHome:
					fire(lo)
					return true
				case ui.KeyEnd:
					fire(hi)
					return true
				default:
					return false
				}
			})
		}
		stepBtn := func(symbol, a11y string, enabled bool, delta float64) {
			btnAttrs := []s.Attr{
				s.Width(DetailStepperBtnSize),
				s.Height(DetailStepperBtnSize),
				s.Radius(DetailRadiusItem - 1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(baseTh.SurfaceElevated),
				s.BorderWidth(1),
				s.BorderColor(st.pal.Border),
			}
			if enabled {
				btnAttrs = append(btnAttrs,
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(baseTh.SurfaceHover)),
					s.Pressed(s.Background(baseTh.SurfacePressed)),
				)
			} else {
				btnAttrs = append(btnAttrs, s.Opacity(0.4))
			}
			btn := ui.ButtonBase().Label(a11y).Disabled(!enabled).Style(btnAttrs...)
			if enabled {
				btn.OnClick(func() { fire(current + delta) })
			}
			btn.Children(func() {
				ui.Text(symbol).Style(
					s.FontSize(14),
					s.FontWeight(600),
					s.TextColor(st.pal.Text),
					s.NoWrap(true),
				)
			})
		}
		ctrl.Children(func() {
			stepBtn("−", decLabel, canDec, -step)
			ui.Text(formatNumericReadout(current, unit)).Style(
				s.MinWidth(44),
				s.Padding(0, 8),
				s.FontSize(DetailFontControl),
				s.FontWeight(600),
				s.FontFeatures("tnum"),
				s.TextAlign(s.Center),
				s.TextColor(st.pal.Text),
				s.NoWrap(true),
			)
			stepBtn("+", incLabel, canInc, step)
		})
	}

	if label == "" && description == "" {
		wrap := ui.Row().Style(s.Align(s.Center), s.MinWidth(0))
		if key != "" {
			wrap.Key("field:" + key)
		}
		applySizeProps(wrap, props).Children(renderControl)
		return
	}

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(DetailGroupGap),
		s.Wrap(true),
	)
	if key != "" {
		row.Key("field:" + key)
	}
	applySizeProps(row, props).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(120), s.Gap(2)).Children(func() {
			if label != "" {
				ui.Text(label).Style(
					s.FontSize(DetailFontControl),
					s.FontWeight(500),
					s.TextColor(st.pal.Text),
					s.Wrap(true),
				)
			}
			if description != "" {
				ui.Text(description).Style(
					s.FontSize(DetailFontCaption),
					s.TextColor(st.pal.TextMuted),
					s.Wrap(true),
				)
			}
		})
		renderControl()
	})
}

func renderTable(node *bar.Node, th Theme, opts RenderOptions, st renderState) {
	table := bar.ParseTable(node.Props)
	selected := table.Selected
	hasSelection := selected != ""
	sortKey := table.Sort.Key
	base := st.themeFor(th)
	cell := func(column bar.TableColumn, text string, header bool) {
		align, _ := parseAlign(column.Align)
		if column.Align == "right" {
			align = s.End
		}
		attrs := []s.Attr{s.Grow(float32(column.Weight)), s.Basis(0), s.MinWidth(0), s.Shrink(1),
			s.TextAlign(align), s.SingleLine(true), s.Ellipsis("…"), s.FontFeatures("tnum"), s.FontSize(12), s.TextColor(st.pal.Text)}
		if header {
			attrs = append(attrs, s.FontSize(DetailFontLabel), s.FontWeight(600), s.TextColor(st.pal.TextMuted))
			if sortKey != "" && column.Key == sortKey {
				if table.Sort.Descending {
					text += " ↓"
				} else {
					text += " ↑"
				}
			}
		}
		item := ui.Text(text).Style(attrs...)
		if header && column.Sortable && node.OnSortID != "" {
			item.Style(s.Cursor(s.CursorPointer), s.Hover(s.TextColor(base.Accent))).OnClick(func() {
				opts.fireActionArg(node.OnSortID, column.Key)
			})
		}
	}
	rowStyle := []s.Attr{s.Width(s.Fill), s.Padding(6, 5), s.Gap(DetailItemGap), s.Align(s.Center), s.Radius(5)}
	wrap := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(table.Disabled)
	rows := func() {
		for index, row := range table.Rows {
			line := ui.Row().Key(fmt.Sprintf("row-%d-%s", index, row.ID)).Style(rowStyle...)
			if hasSelection && selected == row.ID {
				line.Style(s.Background(base.AccentSurface))
			}
			if node.OnChangeID != "" {
				line.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(base.SurfaceHover))).OnClick(func() {
					opts.fireActionArg(node.OnChangeID, row.ID)
				})
			}
			line.Children(func() {
				for pos, column := range table.Columns {
					cell(column, row.Cells[pos], false)
				}
			})
		}
		if len(table.Rows) == 0 && table.Empty != "" {
			ui.Text(table.Empty).Style(s.Padding(8, 5), s.FontSize(12), s.TextColor(st.pal.TextMuted))
		}
	}
	applySizeProps(wrap, node.Props).Children(func() {
		ui.Row().Style(rowStyle...).Children(func() {
			for _, column := range table.Columns {
				cell(column, column.Label, true)
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(st.pal.Border))
		height, _ := PropFloat(node.Props, "height")
		limit, _ := PropFloat(node.Props, "maxHeight")
		if height <= 0 && limit <= 0 && !NodeFillsHeight(node) {
			rows()
			return
		}
		scroll := ui.ScrollView().Style(s.MinHeight(0), s.Grow(1), s.Shrink(1), s.Width(s.Fill))
		if table.ScrollKey != "" && opts.ScrollState != nil {
			if state := opts.ScrollState(opts.pageScrollKey("table:" + table.ScrollKey)); state != nil {
				scroll.TrackScroll(state)
			}
		}
		scroll.Children(rows)
	})
}
