package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
	"scriptboard/src/internal/table"
)

// A data-table plugin has no script: it is rows the user types in, pastes or
// imports from a spreadsheet, shown as a table, with a chart and a card made
// from its numbers. A table can also be a view of a recorded series (weight,
// gold), and then editing it edits what the cards of that metric show.

const (
	tablePageSize = 40
	// boundTimeFormat is how a bound table writes the time of a record.
	boundTimeFormat = "2006-01-02 15:04"
)

// tableColors are the lines of a table's chart.
var tableColors = []string{"#3B82F6", "#F59E0B", "#10B981", "#8B5CF6"}

// boundInfo is what a metric-bound table shows: its icon and the label of its
// value column.
func (a *app) boundColumns(metric string) []string {
	if metric == "weight" {
		return []string{tr("时间"), tr("体重") + "（" + a.store.Settings().WeightUnit + "）"}
	}
	return []string{tr("时间"), tr("金价") + "（" + tr("元/克") + "）"}
}

func boundIcon(metric string) string {
	if metric == "weight" {
		return "scale"
	}
	return "coins"
}

// tableMeta is the meta of a data table: it needs nothing and runs on any
// device.
var (
	tableMetaPlatforms = []string{caps.Desktop, caps.Mobile}
	tableMetaNeeds     = []string{}
)

func tableMeta(sc store.Script) engine.Meta {
	icon := "file-spreadsheet"
	if sc.Table != nil && sc.Table.Metric != "" {
		icon = boundIcon(sc.Table.Metric)
	}
	return engine.Meta{
		Name:        sc.Name,
		Description: tr("数据表：可以编辑、导入 Excel 或 CSV"),
		Version:     "1.0.0",
		Platforms:   tableMetaPlatforms,
		Needs:       tableMetaNeeds,
		Icon:        icon,
	}
}

// boundRows are the records of a metric as rows of a table: the time and the
// value in the unit the settings use.
func (a *app) boundRows(metric string) [][]string {
	pts := a.store.Series(metric)
	rows := make([][]string, len(pts))
	for i, pt := range pts {
		rows[i] = []string{
			time.UnixMilli(pt.T).Format(boundTimeFormat),
			table.FormatNumber(round2(a.shownValue(metric, pt.V))),
		}
	}
	return rows
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// tableData is the columns and rows a table shows. A bound table that has no
// rows of its own (the stored one) reads them from the records.
func (a *app) tableData(sc store.Script) ([]string, [][]string) {
	t := sc.Table
	if t == nil {
		return nil, nil
	}
	if t.Metric == "" {
		return t.Columns, t.Rows
	}
	if t.Rows != nil {
		return a.boundColumns(t.Metric), t.Rows
	}
	return a.boundColumns(t.Metric), a.boundRows(t.Metric)
}

// loadBound puts the records of a bound table's metric into the draft, to edit.
func (a *app) loadBound(sc *store.Script) {
	if sc.Table == nil || sc.Table.Metric == "" {
		return
	}
	sc.Table.Columns = a.boundColumns(sc.Table.Metric)
	sc.Table.Rows = a.boundRows(sc.Table.Metric)
}

// column says what a column holds.
type column struct {
	numeric bool // most of its cells are numbers
	dates   bool // most of its cells are dates
}

func kindOfColumn(rows [][]string, j int) column {
	var n, nums, times int
	for _, r := range rows {
		if j >= len(r) || strings.TrimSpace(r[j]) == "" {
			continue
		}
		n++
		if _, ok := table.Number(r[j]); ok {
			nums++
		}
		if _, ok := table.Time(r[j]); ok {
			times++
		}
	}
	if n == 0 {
		return column{}
	}
	return column{numeric: float64(nums) >= 0.6*float64(n), dates: float64(times) >= 0.6*float64(n)}
}

// tableResult makes the result of a data table: the card and the chart. The
// first column labels the points when it holds text or dates; every other
// column of numbers is a line.
func (a *app) tableResult(sc store.Script) engine.Result {
	cols, rows := a.tableData(sc)
	res := engine.Result{Title: tr(sc.Name), Icon: tableMeta(sc).Icon, Lines: []string{}}
	if len(rows) == 0 {
		res.Big, res.Sub = "—", tr("还没有数据")
		return res
	}
	width := len(cols)
	kinds := make([]column, width)
	for j := range kinds {
		kinds[j] = kindOfColumn(rows, j)
	}
	label := -1
	if width > 0 && (!kinds[0].numeric || kinds[0].dates) {
		label = 0
	}
	var vals []int
	for j := range kinds {
		if j != label && kinds[j].numeric && !kinds[j].dates && len(vals) < len(tableColors) {
			vals = append(vals, j)
		}
	}
	res.Sub = fmt.Sprintf(tr("%d 行 · %d 列"), len(rows), width)
	if len(vals) == 0 {
		res.Big = fmt.Sprintf("%d", len(rows))
		return res
	}

	// Dates in the first column put the rows in time order.
	ordered := rows
	if label == 0 && kinds[0].dates {
		ordered = append([][]string(nil), rows...)
		sort.SliceStable(ordered, func(i, k int) bool {
			ti, _ := table.Time(cell(ordered[i], 0))
			tk, _ := table.Time(cell(ordered[k], 0))
			return ti.Before(tk)
		})
	}
	const maxPoints = 240
	if len(ordered) > maxPoints {
		ordered = ordered[len(ordered)-maxPoints:]
	}
	ch := &engine.Chart{Type: "line"}
	prev := make([]float64, len(vals))
	for i, j := range vals {
		ch.Series = append(ch.Series, engine.Series{Name: cols[j], Color: tableColors[i%len(tableColors)]})
		for _, r := range ordered {
			if v, ok := table.Number(cell(r, j)); ok {
				prev[i] = v
				break
			}
		}
	}
	for n, r := range ordered {
		if label >= 0 {
			ch.Labels = append(ch.Labels, cell(r, label))
		} else {
			ch.Labels = append(ch.Labels, fmt.Sprintf("%d", n+1))
		}
		for i, j := range vals {
			if v, ok := table.Number(cell(r, j)); ok {
				prev[i] = v // a gap keeps the last value
			}
			ch.Series[i].Points = append(ch.Series[i].Points, prev[i])
		}
	}
	if len(ch.Labels) > 1 {
		ch.XLabels = []string{ch.Labels[0], ch.Labels[len(ch.Labels)-1]}
	}
	res.Chart = ch
	last := ch.Series[0].Points
	res.Big = table.FormatNumber(round2(last[len(last)-1]))
	if label >= 0 {
		res.Sub = ch.Labels[len(ch.Labels)-1] + " · " + res.Sub
	}
	return res
}

func cell(r []string, j int) string {
	if j < len(r) {
		return r[j]
	}
	return ""
}

// newTable starts a new data table in the editor. It is stored on Save.
func (a *app) newTable() {
	id := fmt.Sprintf("table-%d", a.now().UnixNano())
	a.editorID = id
	a.editorRouteID = id
	a.draft = store.Script{
		ID: id, Name: tr("新数据表"), Kind: store.KindTable, Origin: store.OriginUser, Home: true,
		Table: &store.Table{Columns: []string{tr("日期"), tr("数值")}, Rows: [][]string{{"", ""}}},
	}
	a.editorBase = store.Script{}
	a.closeBarDraftInst()
	a.afterOpenTable()
	a.status = tr("未保存")
}

// afterOpenTable resets what belongs to the table that was open.
func (a *app) afterOpenTable() {
	a.tablePage = 0
	a.tableAppend = 0
	a.tableCols = false
	a.tableFilter = ""
	a.tableSortCol = -1
	a.tableSortDesc = false
	a.editTab = 0
	if a.draft.Table != nil && a.draft.Table.Metric != "" {
		a.tableAppend = 1 // what is imported joins the records
	}
	if a.panel == "paste" {
		a.panel = ""
	}
	delete(a.dims, draftKey)
	a.invalidate(draftKey)
}

// pointsOf reads a bound table's rows as records. Rows whose time or number
// cannot be read are left out, and counted.
func (a *app) pointsOf(t *store.Table) (pts []engine.Point, skipped int) {
	for _, r := range t.Rows {
		if strings.TrimSpace(cell(r, 0)) == "" && strings.TrimSpace(cell(r, 1)) == "" {
			continue
		}
		tm, ok1 := table.Time(cell(r, 0))
		v, ok2 := table.Number(cell(r, 1))
		if !ok1 || !ok2 {
			skipped++
			continue
		}
		if t.Metric == "weight" && a.store.Settings().WeightUnit == "斤" {
			v /= 2
		}
		pts = append(pts, engine.Point{T: tm.UnixMilli(), V: v})
	}
	sort.SliceStable(pts, func(i, k int) bool { return pts[i].T < pts[k].T })
	return pts, skipped
}

// saveTable stores the draft table. A bound table writes its rows to the
// records and keeps none itself.
func (a *app) saveTable() {
	t := a.draft.Table
	if t == nil {
		return
	}
	_, existed := a.store.Script(a.draft.ID)
	if t.Metric == "" {
		if err := a.store.SaveScript(a.draft); err != nil {
			a.status = tr("保存失败：") + err.Error()
			return
		}
		if !existed && a.draft.Home {
			a.syncScriptToActiveCustomView(a.draft.ID)
		}
		a.invalidate(a.draft.ID)
		a.invalidate(draftKey)
		a.status = tr("已保存")
		a.markDraftSaved()
		return
	}
	pts, skipped := a.pointsOf(t)
	if err := a.store.SetSeries(t.Metric, pts); err != nil {
		a.status = tr("保存失败：") + err.Error()
		return
	}
	stored := a.draft
	stored.Table = &store.Table{Metric: t.Metric}
	if err := a.store.SaveScript(stored); err != nil {
		a.status = tr("保存失败：") + err.Error()
		return
	}
	if !existed && a.draft.Home {
		a.syncScriptToActiveCustomView(a.draft.ID)
	}
	a.loadBound(&a.draft)
	a.markDraftSaved()
	a.invalidateMetric(t.Metric)
	a.invalidate(a.draft.ID)
	a.status = tr("已保存")
	if skipped > 0 {
		a.status = fmt.Sprintf(tr("已保存，%d 行的时间或数值读不出，已跳过"), skipped)
	}
}

// importRows puts imported rows into the draft table: replacing what is there,
// or joining it (a bound table joins by time, so that a row typed again takes
// the new value). It says what happened.
func (a *app) importRows(rows [][]string) error {
	t := a.draft.Table
	if t == nil {
		return fmt.Errorf("%s", tr("这不是数据表"))
	}
	cols, body := table.Header(table.Rect(rows))
	if len(body) == 0 {
		return fmt.Errorf("%s", tr("没有数据行"))
	}
	if len(body) > table.MaxRows {
		body = body[:table.MaxRows]
	}
	if t.Metric != "" {
		return a.importBound(t, body)
	}
	if a.tableAppend == 1 && len(t.Columns) > 0 {
		if len(cols) != len(t.Columns) {
			return fmt.Errorf(tr("列数不一样：表有 %d 列，文件有 %d 列"), len(t.Columns), len(cols))
		}
		t.Rows = append(t.Rows, body...)
	} else {
		t.Columns, t.Rows = cols, body
	}
	a.tablePage = 0
	a.invalidate(draftKey)
	a.status = fmt.Sprintf(tr("已导入 %d 行，点「保存」才会存下"), len(body))
	return nil
}

func (a *app) importBound(t *store.Table, body [][]string) error {
	have := map[string]int{}
	rows := t.Rows
	if a.tableAppend == 0 {
		rows = nil
	}
	for i, r := range rows {
		if tm, ok := table.Time(cell(r, 0)); ok {
			have[tm.Format(boundTimeFormat)] = i
		}
	}
	added, skipped := 0, 0
	for _, r := range body {
		tm, ok1 := table.Time(cell(r, 0))
		v, ok2 := table.Number(cell(r, 1))
		if !ok1 || !ok2 {
			skipped++
			continue
		}
		row := []string{tm.Format(boundTimeFormat), table.FormatNumber(v)}
		if i, ok := have[row[0]]; ok {
			rows[i] = row
		} else {
			have[row[0]] = len(rows)
			rows = append(rows, row)
		}
		added++
	}
	if added == 0 {
		return fmt.Errorf("%s", tr("没有读出时间和数值：第一列要是日期，第二列要是数字"))
	}
	sort.SliceStable(rows, func(i, k int) bool { return cell(rows[i], 0) < cell(rows[k], 0) })
	t.Rows = rows
	a.tablePage = 0
	a.invalidate(draftKey)
	a.status = fmt.Sprintf(tr("已导入 %d 行，点「保存」才会存下"), added)
	if skipped > 0 {
		a.status = fmt.Sprintf(tr("已导入 %d 行，%d 行读不出，已跳过。点「保存」才会存下"), added, skipped)
	}
	return nil
}

// importFile reads a spreadsheet or CSV file into the draft table.
func (a *app) importFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows, err := table.Parse(filepath.Base(path), data)
	if err != nil {
		return err
	}
	return a.importRows(rows)
}

// pickFile asks for a spreadsheet and imports it. The dialog blocks, so it
// runs off the main thread.
func (a *app) pickFile() {
	a.background(func() (string, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   tr("导入表格"),
			Filters: []mygo.FileFilter{{Name: tr("表格"), Extensions: []string{"xlsx", "csv", "tsv", "txt", "json"}}},
		})
		if err != nil || len(paths) == 0 {
			return "", err
		}
		return paths[0], nil
	}, func(path string, err error) {
		switch {
		case err != nil:
			a.status = trErr(err)
		case path != "":
			if err := a.importFile(path); err != nil {
				a.status = trErr(err)
			}
		}
		a.bump()
	})
}

// csvOf is the draft table as CSV, in the unit and order it is shown.
func (a *app) csvOf() string {
	cols, rows := a.tableData(a.draft)
	return table.WriteCSV(cols, rows)
}

// jsonOf is the draft table as a JSON array of objects.
func (a *app) jsonOf() string {
	cols, rows := a.tableData(a.draft)
	return table.WriteJSON(cols, rows)
}

// saveFile writes the draft table to a CSV file the user picks.
func (a *app) saveFile() {
	text := a.csvOf()
	name := strings.ReplaceAll(a.draft.Name, "/", "-") + ".csv"
	a.background(func() (string, error) {
		// A byte-order mark makes Excel read the Chinese text as UTF-8.
		return saveDialogBytes(mygo.SaveDialogOptions{
			Title: tr("导出 CSV"), DefaultPath: name,
			Filters: []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}},
		}, []byte("\xef\xbb\xbf"+text))
	}, func(path string, err error) {
		switch {
		case err != nil:
			a.status = trErr(err)
		case path != "":
			a.status = tr("已导出到 ") + path
		}
		a.bump()
	})
}

// tableForm is the editor of a data table: the name, the buttons that import
// and export, and the rows as a grid of inputs, a page at a time.
func (a *app) tableForm(compact bool, gridW float32) {
	p := pal()
	t := a.draft.Table
	if t == nil {
		return
	}
	bound := t.Metric != ""

	if compact {
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
			ui.Column().Style(style.Gap(2)).Children(func() {
				sectionTitle(tr("编辑数据表"))
				if a.status != "" {
					ui.Text(a.status).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
				}
			})
			ui.Spacer()
			if a.canDelete(a.draft) {
				btn(tr("删除")).OnClick(func() {
					a.askDelete(a.draft)
				})
			}
			primaryBtn(tr("保存")).OnClick(func() {
				a.saveTable()
				a.bump()
			})
		})
	} else {
		sectionTitle(tr("编辑数据表"))
	}
	if !bound {
		field(tr("名称"), "", func() { textInput(&a.draft.Name, tr("数据表名称")) })
	} else {
		hint(fmt.Sprintf(tr("这张表就是「%s」的记录：保存后，首页的卡片和图表都用这里的数据。"), tr(metricName(t.Metric))))
	}
	a.specInfo(a.draft)

	a.importBar(t)
	a.pastePanel()

	a.tableGrid(t, bound, gridW)
}

// importBar is the buttons that import and export a table, and how an import
// joins the rows.
func (a *app) importBar(t *store.Table) {
	p := pal()
	desktop := caps.Platform() == caps.Desktop
	ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
		if desktop {
			btn(tr("导入 Excel / CSV")).OnClick(func() {
				a.pickFile()
			})
		}
		btn(tr("粘贴导入")).OnClick(func() {
			if a.panel == "paste" {
				a.panel = ""
			} else {
				a.panel, a.transferText, a.transferErr = "paste", "", ""
			}
			a.bump()
		})
		if desktop {
			btn(tr("导出 CSV")).OnClick(func() {
				a.saveFile()
			})
		}
		btn(tr("复制 CSV")).OnClick(func() {
			copyText(a.csvOf())
			a.status = tr("已复制")
			a.bump()
		})
		btn(tr("复制 JSON")).OnClick(func() {
			copyText(a.jsonOf())
			a.status = tr("已复制 JSON")
			a.bump()
		})
		ui.Spacer()
		if len(t.Columns) > 0 {
			ui.Text(tr("导入时")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
			segmented(&a.tableAppend, func() { a.bump() }, tr("替换"), tr("追加"))
		}
	})
}

// pastePanel is the box that imports pasted cells, when it is open.
func (a *app) pastePanel() {
	p := pal()
	if a.panel == "paste" {
		ui.Column().Style(style.Padding(14), style.Gap(10), style.Radius(radControl+2), style.Background(p.chip)).Children(func() {
			hint(tr("从 Excel 复制一块单元格，或粘贴 CSV；第一行是表头"))
			textArea(&a.transferText, "", 6).Style(style.Font("monospace"), style.FontSize(fsSmall))
			if a.transferErr != "" {
				ui.Text(a.transferErr).Style(style.FontSize(fsSmall), style.TextColor(p.up))
			}
			ui.Row().Style(style.Gap(8)).Children(func() {
				primaryBtn(tr("导入")).OnClick(func() {
					var rows [][]string
					var err error
					trimmed := strings.TrimSpace(a.transferText)
					if strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") {
						rows, err = table.ParseJSON([]byte(trimmed))
					} else {
						rows, err = table.ParseText(a.transferText)
					}
					if err == nil {
						err = a.importRows(rows)
					}
					if err != nil {
						a.transferErr = err.Error()
					} else {
						a.transferErr, a.transferText, a.panel = "", "", ""
					}
					a.bump()
				})
				btn(tr("关闭")).OnClick(func() {
					a.panel, a.transferErr = "", ""
					a.bump()
				})
			})
		})
	}
}

func metricName(metric string) string {
	if metric == "weight" {
		return "体重"
	}
	return "金价"
}

// tableGrid draws the rows as inputs, a page at a time, with live search,
// any-column sorting, row duplication, and numeric column summaries.
func (a *app) tableGrid(t *store.Table, bound bool, gridW float32) {
	p := pal()
	cols := t.Columns
	if bound {
		cols = a.boundColumns(t.Metric)
	}
	n := max(len(cols), 1)
	colW := clampF((gridW-176-float32(n)*6)/float32(n), 76, 220)
	markChanged := func() {
		a.invalidate(draftKey)
		a.bump()
	}

	// Live filter bar over the table rows.
	q := strings.ToLower(strings.TrimSpace(a.tableFilter))
	ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
		textInput(&a.tableFilter, tr("筛选行…"), func() { a.bump() }).Key("tfilter:" + a.draft.ID).Style(style.Width(220))
		if a.tableFilter != "" {
			btn(tr("清空筛选")).OnClick(func() {
				a.tableFilter = ""
				a.tablePage = 0
				a.bump()
			})
		}
		if a.tableSortCol >= 0 && a.tableSortCol < len(cols) {
			dir := "↑"
			if a.tableSortDesc {
				dir = "↓"
			}
			ui.Textf(tr("已按「%s」%s 排序"), cols[a.tableSortCol], dir).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
		}
	})

	// Build matching underlying row indices so edits and deletes touch the real row.
	matched := make([]int, 0, len(t.Rows))
	matchedRows := make([][]string, 0, len(t.Rows))
	for idx, r := range t.Rows {
		if q == "" {
			matched = append(matched, idx)
			matchedRows = append(matchedRows, r)
			continue
		}
		hit := false
		for _, v := range r {
			if strings.Contains(strings.ToLower(v), q) {
				hit = true
				break
			}
		}
		if hit {
			matched = append(matched, idx)
			matchedRows = append(matchedRows, r)
		}
	}

	size := a.pageSize()
	pages := max(1, (len(matched)+size-1)/size)
	a.tablePage = min(max(a.tablePage, 0), pages-1)

	sortByCol := func(j int) {
		if a.tableSortCol == j {
			a.tableSortDesc = !a.tableSortDesc
		} else {
			a.tableSortCol = j
			a.tableSortDesc = false
		}
		desc := a.tableSortDesc
		sort.SliceStable(t.Rows, func(i, k int) bool {
			cmp := compareTableCells(cell(t.Rows[i], j), cell(t.Rows[k], j))
			if desc {
				return cmp > 0
			}
			return cmp < 0
		})
		markChanged()
	}

	ui.Column().Style(style.Gap(4)).Children(func() {
		// Column names + per-column sort toggle.
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text("#").Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Width(34))
			for j := range cols {
				j := j
				arrow := "↕"
				if a.tableSortCol == j {
					if a.tableSortDesc {
						arrow = "↓"
					} else {
						arrow = "↑"
					}
				}
				ui.Row().Style(style.Width(colW), style.Align(style.Center), style.Gap(4)).Children(func() {
					if bound {
						ui.Text(cols[j]).Style(style.FontSize(fsSmall), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.NoWrap(true))
					} else {
						textInput(&t.Columns[j], tr("列名"), func() {
							a.invalidate(draftKey)
						}).Key(fmt.Sprintf("tcol:%s:%d", a.draft.ID, j)).Style(style.Grow(1), style.MinWidth(0))
					}
					ui.ButtonBase().Key(fmt.Sprintf("tsort:%s:%d", a.draft.ID, j)).
						Style(style.Width(22), style.Height(22), style.Radius(4), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
						Tooltip(tr("按此列排序")).Children(func() {
						ui.Text(arrow).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
					}).OnClick(func() {
						sortByCol(j)
					})
				})
			}
			ui.Spacer().Style(style.Width(56))
		})

		from := a.tablePage * size
		to := min(len(matched), from+size)
		for vi := from; vi < to; vi++ {
			i := matched[vi]
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Textf("%d", i+1).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Width(34))
				for len(t.Rows[i]) < n {
					t.Rows[i] = append(t.Rows[i], "")
				}
				for j := 0; j < n; j++ {
					j := j
					textInput(&t.Rows[i][j], "", func() {
						a.invalidate(draftKey)
					}).Key(fmt.Sprintf("tcell:%s:%d:%d", a.draft.ID, i, j)).Style(style.Width(colW))
				}
				actionIcon(icon("copy"), tr("复制这一行"), false).Key(fmt.Sprintf("tdup:%s:%d", a.draft.ID, i)).OnClick(func() {
					if i >= 0 && i < len(t.Rows) {
						cp := append([]string(nil), t.Rows[i]...)
						t.Rows = append(t.Rows[:i+1], append([][]string{cp}, t.Rows[i+1:]...)...)
						markChanged()
					}
				})
				actionIcon(icon("x"), tr("删除这一行"), false).Key(fmt.Sprintf("tdel:%s:%d", a.draft.ID, i)).OnClick(func() {
					if i >= 0 && i < len(t.Rows) {
						t.Rows = append(t.Rows[:i], t.Rows[i+1:]...)
						markChanged()
					}
				})
			})
		}
		if len(t.Rows) == 0 {
			hint(tr("还没有数据：点「添加一行」，或导入 Excel / CSV"))
		} else if len(matched) == 0 {
			hint(tr("没有匹配的行"))
		}

		// Live numeric column summary footer over matched rows.
		if len(matchedRows) > 0 {
			var summaries []string
			for j, col := range cols {
				st := table.SummarizeColumn(matchedRows, j)
				if st.Numeric && !kindOfColumn(matchedRows, j).dates {
					summaries = append(summaries, fmt.Sprintf("%s：%s %s · %s %s · %s~%s",
						col,
						tr("合计"), table.FormatNumber(round2(st.Sum)),
						tr("均值"), table.FormatNumber(round2(st.Avg)),
						table.FormatNumber(round2(st.Min)), table.FormatNumber(round2(st.Max)),
					))
				}
			}
			if len(summaries) > 0 {
				ui.Row().Style(style.Align(style.Center), style.Gap(12), style.Wrap(true), style.Padding(6, 10), style.Radius(radControl), style.Background(p.chip)).Children(func() {
					ui.Text(tr("列汇总")).Style(style.FontSize(fsTiny), style.FontWeight(650), style.TextColor(p.muted))
					for _, s := range summaries {
						ui.Text(s).Style(style.FontSize(fsTiny), style.TextColor(p.text))
					}
				})
			}
		}
	})
	ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
		btn(tr("+ 添加一行")).OnClick(func() {
			row := make([]string, n)
			if bound {
				row[0] = a.now().Format(boundTimeFormat)
			}
			t.Rows = append(t.Rows, row)
			a.tableFilter = ""
			a.tablePage = (len(t.Rows) - 1) / size
			markChanged()
		})
		if !bound {
			btn(tr("+ 添加一列")).OnClick(func() {
				if len(t.Columns) < table.MaxCols {
					t.Columns = append(t.Columns, fmt.Sprintf(tr("列 %d"), len(t.Columns)+1))
					markChanged()
				}
			})
			if len(t.Columns) > 1 {
				btn(tr("删除最后一列")).OnClick(func() {
					if len(t.Columns) <= 1 {
						return
					}
					k := len(t.Columns) - 1
					t.Columns = t.Columns[:k]
					for i := range t.Rows {
						if len(t.Rows[i]) > k {
							t.Rows[i] = t.Rows[i][:k]
						}
					}
					markChanged()
				})
			}
		}
		if len(t.Rows) > 1 && kindOfColumn(t.Rows, 0).dates {
			btn(tr("按时间排序")).OnClick(func() {
				sort.SliceStable(t.Rows, func(i, k int) bool {
					ti, _ := table.Time(cell(t.Rows[i], 0))
					tk, _ := table.Time(cell(t.Rows[k], 0))
					return ti.Before(tk)
				})
				a.tableSortCol, a.tableSortDesc = 0, false
				markChanged()
			})
		}
		ui.Spacer()
		if pages > 1 {
			btn(tr("上一页")).OnClick(func() {
				if a.tablePage > 0 {
					a.tablePage--
					a.bump()
				}
			})
			ui.Textf("%d / %d", a.tablePage+1, pages).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
			btn(tr("下一页")).OnClick(func() {
				if a.tablePage < pages-1 {
					a.tablePage++
					a.bump()
				}
			})
		}
		if q != "" {
			ui.Textf(tr("匹配 %d / 共 %d 行"), len(matched), len(t.Rows)).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
		} else {
			ui.Textf(tr("共 %d 行"), len(t.Rows)).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
		}
	})
}

// builtinTables are the optional data tables bound to legacy built-in metric
// scripts. They are only ensured when their companion script is installed.
var builtinTables = []struct{ id, name, metric, scriptID string }{
	{"weight-data", "体重数据", "weight", "weight"},
}

// ensureBuiltinTables keeps bound tables aligned with installed built-ins and
// cleans up the retired unmodified gold-data demo table on existing installs.
func (a *app) ensureBuiltinTables() error {
	if goldTable, ok := a.store.Script("gold-data"); ok {
		if _, hasGoldK := a.store.Script("goldk"); !hasGoldK &&
			(goldTable.Origin == store.OriginBuiltin || goldTable.Origin == "") &&
			goldTable.IsTable() && goldTable.Table != nil &&
			goldTable.Table.Metric == "gold" && len(goldTable.Table.Rows) == 0 {
			if err := a.store.DeleteScript("gold-data"); err != nil {
				return err
			}
		}
	}
	for _, b := range builtinTables {
		if _, ok := a.store.Script(b.id); ok {
			continue
		}
		if b.scriptID != "" {
			if _, ok := a.store.Script(b.scriptID); !ok {
				continue
			}
		}
		err := a.store.SaveScript(store.Script{
			ID: b.id, Name: b.name, Kind: store.KindTable, Origin: store.OriginBuiltin,
			Table: &store.Table{Metric: b.metric},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// pageSize is how many rows of a table show at once: fewer on a phone, where
// each row is a card.
func (a *app) pageSize() int {
	if a.compact {
		return 8
	}
	return tablePageSize
}
