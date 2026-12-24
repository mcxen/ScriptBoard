package main

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/table"
)

// tableWidgetState stores per-instance sort and search state for interactive
// table widgets and the detail page's tabular view mode.
type tableWidgetState struct {
	query       string
	sortCol     int // -1 none, 0..N-1 column index
	desc        bool
	initSet     bool
	note        string
	selectedRow *tableSelection
}

type tableSelection struct {
	columns    []engine.TableColumn
	values     []string
	occurrence int
}

func (a *app) tableWidgetStateOf(key string, spec *engine.TableSpec) *tableWidgetState {
	if a.tableViews == nil {
		a.tableViews = map[string]*tableWidgetState{}
	}
	st, ok := a.tableViews[key]
	if !ok {
		st = &tableWidgetState{sortCol: -1}
		a.tableViews[key] = st
	}
	if !st.initSet && spec != nil {
		st.initSet = true
		if spec.SortBy > 0 && spec.SortBy <= len(spec.Columns) {
			st.sortCol = spec.SortBy - 1
			st.desc = spec.Desc
		}
	}
	return st
}

// isTableWidget reports whether ch is a native "table" widget.
func isTableWidget(ch *engine.Chart) bool { return ch != nil && ch.Type == "table" }

func (selection *tableSelection) index(rows [][]string) int {
	remaining := selection.occurrence
	for index, row := range rows {
		if slices.Equal(row, selection.values) {
			if remaining == 0 {
				return index
			}
			remaining--
		}
	}
	return -1
}

func (st *tableWidgetState) selectedIndex(spec *engine.TableSpec, rows [][]string) int {
	if st.selectedRow == nil {
		return -1
	}
	if !slices.Equal(st.selectedRow.columns, spec.Columns) {
		st.selectedRow = nil
		return -1
	}
	index := st.selectedRow.index(rows)
	if index < 0 && st.selectedRow.index(spec.Rows) < 0 {
		st.selectedRow = nil
	}
	return index
}

func (st *tableWidgetState) selectRow(columns []engine.TableColumn, rows [][]string, index int) {
	selection := &tableSelection{columns: slices.Clone(columns), values: slices.Clone(rows[index])}
	for _, prior := range rows[:index] {
		if slices.Equal(prior, selection.values) {
			selection.occurrence++
		}
	}
	st.selectedRow = selection
}

// filterAndSortTableRows applies search filtering and smart column sorting
// (numeric -> time -> case-insensitive text) without mutating spec.Rows.
func filterAndSortTableRows(rows [][]string, query string, sortCol int, desc bool) [][]string {
	q := strings.ToLower(strings.TrimSpace(query))
	var out [][]string
	if q == "" {
		out = append([][]string(nil), rows...)
	} else {
		for _, r := range rows {
			matched := false
			for _, cell := range r {
				if strings.Contains(strings.ToLower(cell), q) {
					matched = true
					break
				}
			}
			if matched {
				out = append(out, r)
			}
		}
	}
	if sortCol >= 0 && len(out) > 1 {
		sort.SliceStable(out, func(i, j int) bool {
			cmp := compareTableCells(cell(out[i], sortCol), cell(out[j], sortCol))
			if desc {
				return cmp > 0
			}
			return cmp < 0
		})
	}
	return out
}

// compareTableCells orders two cell strings naturally by number, date/time, or
// case-insensitive text.
func compareTableCells(a, b string) int {
	sa, sb := strings.TrimSpace(a), strings.TrimSpace(b)
	if sa == sb {
		return 0
	}
	// Strip common percent/currency/unit suffixes for numeric comparison.
	na, oka := parseSortableNumber(sa)
	nb, okb := parseSortableNumber(sb)
	if oka && okb {
		switch {
		case na < nb:
			return -1
		case na > nb:
			return 1
		default:
			return 0
		}
	}
	ta, oka := table.Time(sa)
	tb, okb := table.Time(sb)
	if oka && okb {
		switch {
		case ta.Before(tb):
			return -1
		case ta.After(tb):
			return 1
		default:
			return 0
		}
	}
	la, lb := strings.ToLower(sa), strings.ToLower(sb)
	switch {
	case la < lb:
		return -1
	case la > lb:
		return 1
	default:
		return 0
	}
}

func parseSortableNumber(s string) (float64, bool) {
	cleaned := strings.TrimSpace(s)
	cleaned = strings.TrimPrefix(cleaned, "+")
	cleaned = strings.TrimPrefix(cleaned, "$")
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.TrimPrefix(cleaned, "€")
	cleaned = strings.TrimSuffix(cleaned, "%")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return 0, false
	}
	return table.Number(cleaned)
}

func tableSpecToCSV(spec *engine.TableSpec, rows [][]string) string {
	cols := make([]string, len(spec.Columns))
	for i, col := range spec.Columns {
		cols[i] = col.Title
	}
	return table.WriteCSV(cols, rows)
}

// tableWidgetView renders a structured TableSpec as either a compact home card
// preview or a full interactive sortable/searchable table with CSV copy/export.
func (a *app) tableWidgetView(key string, spec *engine.TableSpec, full bool, limit int) ui.Element {
	return a.tableWidgetViewWidth(key, spec, 0, full, limit)
}

func (a *app) tableWidgetViewWidth(key string, spec *engine.TableSpec, width float32, full bool, limit int) ui.Element {
	p := pal()
	if spec == nil || len(spec.Columns) == 0 {
		return ui.Text(tr("暂无数据")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
	}
	st := a.tableWidgetStateOf(key, spec)
	query := ""
	if full {
		query = st.query
	}
	rows := filterAndSortTableRows(spec.Rows, query, st.sortCol, st.desc)
	selectedIndex := st.selectedIndex(spec, rows)

	maxRows := len(rows)
	if !full {
		capRows := spec.Compact
		if capRows <= 0 {
			capRows = 4
		}
		if limit > 0 && limit < capRows {
			capRows = limit
		}
		if maxRows > capRows {
			maxRows = capRows
		}
	}

	return ui.Column().Style(style.Gap(8)).Children(func() {
		if full {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
				if spec.Searchable || len(spec.Rows) > 4 {
					textInput(&st.query, tr("筛选表格行…"), func() { a.bump() }).Key("tsearch:" + key).Style(style.Width(220))
				}
				if st.query != "" {
					btn(tr("清空筛选")).Key("tclear:" + key).OnClick(func() {
						st.query = ""
						a.bump()
					})
				}
				ui.Textf(tr("共 %d 行"), len(rows)).Style(style.FontSize(fsSmall), style.FontFeatures("tnum"), style.TextColor(p.muted))
				if st.note != "" {
					ui.Text(st.note).Style(style.FontSize(fsTiny), style.TextColor(p.accent))
				}
				ui.Spacer()
				btn(tr("复制 CSV")).Key("tcopy:" + key).OnClick(func() {
					copyText(tableSpecToCSV(spec, rows))
					st.note = tr("已复制 CSV")
					a.bump()
				})
				if caps.Platform() == caps.Desktop {
					btn(tr("导出 CSV")).Key("texp:" + key).OnClick(func() {
						csvText := tableSpecToCSV(spec, rows)
						a.background(func() (string, error) {
							path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
								Title: tr("导出 CSV"), DefaultPath: "data.csv",
								Filters: []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}},
							})
							if err != nil || path == "" {
								return "", err
							}
							return path, os.WriteFile(path, []byte("\xef\xbb\xbf"+csvText), 0o644)
						}, func(path string, err error) {
							if err != nil {
								st.note = err.Error()
							} else if path != "" {
								st.note = tr("已导出到 ") + path
							}
							a.bump()
						})
					})
				}
			})
		}

		// Column header row (clickable to sort in full view).
		narrow := !full && width > 0 && width < 220
		cols := spec.ModelColumns()
		if narrow && len(cols) > 2 {
			cols = cols[:2]
		}
		rowGap := float32(14)
		rowPadV, rowPadH := float32(6), float32(10)
		if narrow {
			rowGap = 6
			rowPadV, rowPadH = 4, 6
		}
		ui.Row().Style(style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPadV, rowPadH), style.Radius(radControl), style.Background(p.chip)).Children(func() {
			for j, col := range cols {
				j, col := j, col
				weight := float32(col.Weight)
				align := tableCellAlign(col.Align)
				title := col.Label
				if full && st.sortCol == j {
					if st.desc {
						title += " ↓"
					} else {
						title += " ↑"
					}
				}
				if full {
					hdr := ui.ButtonBase().Key(fmt.Sprintf("thdr:%s:%d", key, j)).
						Style(style.Grow(weight), style.MinWidth(0), style.Justify(align), style.Padding(2, 0), style.Cursor(style.CursorPointer))
					hdr.Children(func() {
						ui.Text(title).Style(style.FontSize(fsTiny), style.FontWeight(650), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
					}).OnClick(func() {
						if st.sortCol == j {
							if !st.desc {
								st.desc = true
							} else {
								st.sortCol = -1
								st.desc = false
							}
						} else {
							st.sortCol = j
							st.desc = false
						}
						a.bump()
					})
				} else {
					ui.Row().Style(style.Grow(weight), style.MinWidth(0), style.Justify(align), style.Overflow(style.ClipX)).Children(func() {
						ui.Text(title).Style(style.FontSize(fsTiny), style.FontWeight(650), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
					})
				}
			}
			if full {
				ui.Box().Style(style.Width(14), style.NoShrink(true))
			}
		})

		if len(rows) == 0 {
			ui.Text(tr("没有匹配的行")).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.Padding(8, 8))
			return
		}

		// Data rows.
		for i := 0; i < maxRows; i++ {
			r := rows[i]
			selected := full && selectedIndex == i
			rowAttrs := []style.Attr{
				style.Width(style.Fill), style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPadV, rowPadH), style.Radius(6),
			}
			if selected {
				rowAttrs = append(rowAttrs, style.Background(p.accentSoft))
			} else if spec.Striped && i%2 == 1 {
				rowAttrs = append(rowAttrs, style.Background(p.chip.Alpha(0.45)))
			}
			if full {
				if selected {
					rowAttrs = append(rowAttrs, style.Hover(style.Background(p.accent.Alpha(0.14))))
				} else {
					rowAttrs = append(rowAttrs, style.Hover(style.Background(p.hover)))
				}
				rowAttrs = append(rowAttrs, style.Cursor(style.CursorPointer))
			}
			var row ui.Element
			if full {
				row = ui.ButtonBase().Key(fmt.Sprintf("trow:%s:%d", key, i)).Label(tableRowLabel(r))
			} else {
				row = ui.Row()
			}
			row.Style(rowAttrs...).Children(func() {
				for j, col := range cols {
					val := cell(r, j)
					weight := float32(col.Weight)
					align := tableCellAlign(col.Align)
					ui.Row().Style(style.Grow(weight), style.MinWidth(0), style.Justify(align), style.Align(style.Center), style.Overflow(style.ClipX)).Children(func() {
						renderTableCell(p, spec.Columns[j], val, full, func(copied string) {
							copyText(copied)
							st.note = tr("已复制：") + copied
							a.bump()
						})
					})
				}
				if full {
					chevron, tooltip := icon("chevron-right"), tr("展开")
					if selected {
						chevron, tooltip = lucideChevronDown(), tr("收起")
					}
					ui.Icon(chevron).
						Style(style.FontSize(14), style.TextColor(p.faint), style.NoShrink(true)).
						Tooltip(tooltip)
				}
			})
			if full {
				row.OnClick(func() {
					if selected {
						st.selectedRow = nil
					} else {
						st.selectRow(spec.Columns, rows, i)
					}
					a.bump()
				})
			}
			if selected {
				renderTableWidgetDetail(p, spec.Columns, r)
			}
			if i < maxRows-1 {
				ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(p.hairline))
			}
		}

		if !full && len(rows) > maxRows {
			ui.Textf(tr("另外 %d 行"), len(rows)-maxRows).Style(style.FontSize(fsTiny), style.FontFeatures("tnum"), style.TextColor(p.muted), style.Padding(2, 8))
		}
	})
}

func tableRowLabel(row []string) string {
	for _, val := range row {
		if strings.TrimSpace(val) != "" {
			return val
		}
	}
	return tr("暂无数据")
}

func renderTableWidgetDetail(p palette, cols []engine.TableColumn, row []string) {
	fieldCount := max(len(cols), len(row))
	if fieldCount == 0 {
		return
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Padding(8, 12, 10, 12),
		style.Gap(6),
	).Children(func() {
		ui.Text(tr("详情")).Style(style.FontSize(fsTiny), style.FontWeight(650), style.TextColor(p.muted))
		for j := 0; j < fieldCount; j++ {
			title := fmt.Sprintf("#%d", j+1)
			if j < len(cols) && cols[j].Title != "" {
				title = cols[j].Title
			}
			recordDetailField(p, title, cell(row, j))
		}
	})
}

func tableCellAlign(align string) style.Alignment {
	switch align {
	case "right":
		return style.End
	case "center":
		return style.Center
	default:
		return style.Start
	}
}

func renderTableCell(p palette, col engine.TableColumn, val string, clickable bool, onCopy func(string)) {
	if val == "" {
		ui.Text("—").Style(style.FontSize(fsSmall), style.TextColor(p.faint), style.NoWrap(true))
		return
	}
	var el ui.Element
	switch col.Format {
	case "delta":
		fg := p.muted
		if strings.HasPrefix(val, "+") && val != "+0.00%" && val != "+0%" {
			fg = p.up
		} else if strings.HasPrefix(val, "-") && val != "-0.00%" && val != "-0%" {
			fg = p.down
		}
		el = ui.Text(val).Style(style.FontSize(fsSmall), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(fg), style.SingleLine(true), style.Ellipsis("…"))
	case "badge":
		el = chip(val, p.accent, p.accent.Alpha(0.14))
	case "status":
		dotCol := p.muted
		switch strings.ToLower(strings.TrimSpace(val)) {
		case "ok", "online", "up", "正常", "在线":
			dotCol = p.down
		case "warn", "warning", "偏高", "警告":
			dotCol = p.warn
		case "err", "error", "down", "异常", "离线":
			dotCol = p.up
		case "info":
			dotCol = p.accent
		}
		el = ui.Row().Style(style.Align(style.Center), style.Gap(5)).Children(func() {
			ui.Box().Style(style.Width(7), style.Height(7), style.Radius(3.5), style.Background(dotCol), style.NoShrink(true))
			ui.Text(val).Style(style.FontSize(fsSmall), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
		})
	case "number":
		el = ui.Text(val).Style(style.FontSize(fsSmall), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
	default:
		el = ui.Text(val).Style(style.FontSize(fsSmall), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
	}
	if clickable {
		el.Style(style.Cursor(style.CursorPointer)).OnClick(func() {
			onCopy(val)
		})
	}
}
