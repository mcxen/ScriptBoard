package barui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

type FieldFocus struct {
	key        string
	start, end int
}

func renderField(node *bar.Node, opts RenderOptions, st renderState) {
	props := node.Props
	key, _ := PropString(props, "key")
	label, _ := PropString(props, "label")
	value := node.InputValue()
	placeholder, _ := PropString(props, "placeholder")
	disabled := propBool(props, "disabled", false)
	change := func(next any) { opts.fireActionArg(node.OnChangeID, next) }
	wrap := ui.Column().Style(s.Gap(4), s.MinWidth(0))
	if propBool(props, "fillWidth", true) {
		wrap.Style(s.Width(s.Fill))
	}
	if key != "" {
		wrap.Key("field:" + key)
	}
	applySizeProps(wrap, props).Children(func() {
		if label != "" && node.Type != "Checkbox" {
			ui.Text(label).Style(s.TextColor(st.pal.TextMuted), s.FontSize(11), s.FontWeight(500))
		}
		var field ui.Element
		switch node.Type {
		case "Checkbox":
			checked := ui.NewSignal(propBool(props, "checked", false))
			field = ui.Checkbox(checked, label).OnChange(func() { change(checked.Peek()) })
		case "Select":
			var labels []string
			values := map[string]string{}
			selected := placeholder
			raw, _ := props["options"].([]any)
			for _, option := range raw {
				text, _ := option.(string)
				id := text
				if item, ok := option.(map[string]any); ok {
					id, _ = PropString(item, "value")
					text, _ = PropString(item, "label")
					if text == "" {
						text = id
					}
				}
				if _, exists := values[text]; exists || text == "" {
					continue
				}
				values[text] = id
				labels = append(labels, text)
				if id == value {
					selected = text
				}
			}
			disabled = disabled || len(labels) == 0
			choice := ui.NewSignal(selected)
			field = ui.Select(choice, labels).OnChange(func() { change(values[choice.Peek()]) })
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
				field.OnPointer(func(event ui.PointerEvent) {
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
		field.Disabled(disabled).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(12.5), s.TextColor(st.pal.Text))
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
			attrs = append(attrs, s.FontSize(11), s.FontWeight(600), s.TextColor(st.pal.TextMuted))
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
	rowStyle := []s.Attr{s.Width(s.Fill), s.Padding(6, 5), s.Gap(8), s.Align(s.Center), s.Radius(5)}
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
