package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

func countExactText(texts []string, want string) int {
	count := 0
	for _, text := range texts {
		if text == want {
			count++
		}
	}
	return count
}

func clickTableChevron(t *testing.T, tester *ui.Tester, title string) {
	t.Helper()
	bounds, found := tester.Find(title)
	if !found {
		t.Fatalf("missing table row %q", title)
	}
	tester.ClickAt(ui.Point{X: bounds.X + bounds.W - 16, Y: bounds.Y + bounds.H/2})
	settle(tester)
}

func tableDetailTester(t *testing.T, board *app, width float32, body func()) *ui.Tester {
	previous := copyText
	copyText = func(string) { t.Error("row expansion changed the clipboard") }
	t.Cleanup(func() { copyText = previous })
	tester := ui.NewTester(func() {
		applySkin()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Gap(12)).Children(func() {
			ui.Dynamic(func() {
				board.trackUI()
				body()
			})
		})
	}, width, 830)
	settle(tester)
	return tester
}

func TestTableWidgetDetailExpandsAllFieldsAndSingleSelection(t *testing.T) {
	a := newTestApp(t)
	longText := strings.Repeat("完整长文本", 36)
	spec := &engine.TableSpec{
		Searchable: true,
		Striped:    true,
		Columns: []engine.TableColumn{
			{Title: "Name"},
			{Title: "Description"},
			{Title: "Amount", Align: "right", Format: "number"},
			{Title: "Status", Format: "status"},
		},
		Rows: [][]string{
			{"Alpha", longText, "", "ok", "extra-field-value"},
			{"Beta", "Beta description", "42", "warn"},
			{"Gamma", "Gamma description", "7", "ok"},
		},
	}
	tt := tableDetailTester(t, a, 900, func() {
		a.tableWidgetView("detail-single", spec, true, 0)
	})

	if got := countExactText(tt.Texts(), longText); got != 1 {
		t.Fatalf("collapsed long text count = %d, want 1", got)
	}
	if tt.HasText("详情") {
		t.Fatal("detail panel rendered before a row was selected")
	}

	clickTableChevron(t, tt, "Alpha")
	if a.tableViews["detail-single"].selectedRow == nil {
		t.Fatal("Alpha row was not selected")
	}
	if got := countExactText(tt.Texts(), longText); got != 2 {
		t.Fatalf("expanded long text count = %d, want 2", got)
	}
	if got := countExactText(tt.Texts(), "—"); got != 2 {
		t.Fatalf("expanded empty-value count = %d, want 2", got)
	}
	if got := countExactText(tt.Texts(), "extra-field-value"); got != 1 {
		t.Fatalf("extra field detail count = %d, want 1", got)
	}
	for _, title := range []string{"Name", "Description", "Amount", "Status"} {
		if got := countExactText(tt.Texts(), title); got != 2 {
			t.Fatalf("%q header/detail count = %d, want 2", title, got)
		}
	}

	clickTableChevron(t, tt, "Beta")
	if got := countExactText(tt.Texts(), "详情"); got != 1 {
		t.Fatalf("detail panel count after switching rows = %d, want 1", got)
	}
	if got := countExactText(tt.Texts(), longText); got != 1 {
		t.Fatalf("old row long text count after switching = %d, want 1", got)
	}
	if got := countExactText(tt.Texts(), "Beta description"); got != 2 {
		t.Fatalf("new row detail count after switching = %d, want 2", got)
	}

	clickTableChevron(t, tt, "Beta")
	if a.tableViews["detail-single"].selectedRow != nil {
		t.Fatalf("second row click did not collapse: %+v", a.tableViews["detail-single"])
	}
	if tt.HasText("详情") {
		t.Fatal("detail panel remained after collapse")
	}
	tt.Resize(390, 844)
	settle(tt)
	clickTableChevron(t, tt, "Alpha")
	savePNG(t, tt, "41-table-detail-phone")
}

func TestTableWidgetDetailTracksRowsAcrossSortFilterRefresh(t *testing.T) {
	a := newTestApp(t)
	var copied string

	spec := &engine.TableSpec{
		Searchable: true,
		Columns: []engine.TableColumn{
			{Title: "ID"},
			{Title: "Name"},
			{Title: "Value", Align: "right", Format: "number"},
		},
		Rows: [][]string{
			{"202", "Selected record", "20"},
			{"101", "First record", "10"},
			{"303", "Third record", "30"},
		},
	}
	tt := tableDetailTester(t, a, 900, func() {
		a.tableWidgetView("detail-identity", spec, true, 0)
	})
	copyText = func(value string) { copied = value }

	clickTableChevron(t, tt, "202")
	selectedID := a.tableViews["detail-identity"].selectedRow
	if selectedID == nil {
		t.Fatal("selected record did not expand")
	}

	click(t, tt, "Value")
	if got := countExactText(tt.Texts(), "Selected record"); got != 2 {
		t.Fatalf("selected record count after sort = %d, want 2", got)
	}
	if got := countExactText(tt.Texts(), "First record"); got != 1 {
		t.Fatalf("wrong row expanded after sort: First record count = %d, want 1", got)
	}

	a.tableViews["detail-identity"].query = "Third record"
	a.bump()
	settle(tt)
	if tt.HasText("详情") {
		t.Fatal("hidden selected row left a visible detail panel")
	}
	if a.tableViews["detail-identity"].selectedRow != selectedID {
		t.Fatal("filtering cleared or moved the selected row identity")
	}

	a.tableViews["detail-identity"].query = ""
	a.bump()
	settle(tt)
	if got := countExactText(tt.Texts(), "Selected record"); got != 2 {
		t.Fatalf("selected record count after clearing filter = %d, want 2", got)
	}

	spec.Rows = [][]string{
		{"303", "Third record", "30"},
		{"202", "Selected record", "20"},
		{"101", "First record", "10"},
	}
	a.bump()
	settle(tt)
	if a.tableViews["detail-identity"].selectedRow != selectedID {
		t.Fatalf("row refresh changed identity: %+v", a.tableViews["detail-identity"])
	}
	if got := countExactText(tt.Texts(), "Selected record"); got != 2 {
		t.Fatalf("selected record count after refresh reorder = %d, want 2", got)
	}

	a.tableViews["detail-identity"].query = "Selected record"
	a.bump()
	settle(tt)
	click(t, tt, "复制 CSV")
	const wantCSV = "ID,Name,Value\n202,Selected record,20\n"
	if copied != wantCSV {
		t.Fatalf("filtered CSV copy = %q, want %q", copied, wantCSV)
	}

	a.tableViews["detail-identity"].query = ""
	spec.Rows = [][]string{
		{"303", "Third record", "30"},
		{"202", "Changed record", "20"},
		{"101", "First record", "10"},
	}
	a.bump()
	settle(tt)
	if a.tableViews["detail-identity"].selectedRow != nil {
		t.Fatalf("changed record reused stale row identity: %+v", a.tableViews["detail-identity"])
	}
	if tt.HasText("详情") {
		t.Fatal("changed record expanded at the old row position")
	}
}

func TestTableDetailDuplicateRowsAndSchemaChange(t *testing.T) {
	spec := &engine.TableSpec{
		Columns: []engine.TableColumn{{Title: "Name"}},
		Rows:    [][]string{{"Beta"}, {"Alpha"}, {"Beta"}},
	}
	state := &tableWidgetState{}
	state.selectRow(spec.Columns, spec.Rows, 2)
	sorted := filterAndSortTableRows(spec.Rows, "", 0, true)
	if index := state.selectedIndex(spec, sorted); index != 1 {
		t.Fatalf("selected duplicate after sorting = %d, want 1", index)
	}
	spec.Columns[0].Title = "Team"
	if state.selectedIndex(spec, sorted) != -1 || state.selectedRow != nil {
		t.Fatal("selection survived a change of column meaning")
	}
}

func TestTableWidgetDetailIsolatedAcrossExtractedAndNativeTables(t *testing.T) {
	a := newTestApp(t)
	extracted := engine.ExtractTable(engine.Result{
		ProgressBar: &engine.ProgressBar{Items: []engine.Progress{
			{Name: "Extract Alpha", Value: 1, Max: 2},
			{Name: "Extract Beta", Value: 2, Max: 2},
		}},
	}, "zh")
	if extracted == nil {
		t.Fatal("extracted table is nil")
	}
	native := &engine.TableSpec{
		Columns: []engine.TableColumn{{Title: "Name"}, {Title: "Value"}},
		Rows: [][]string{
			{"Native Alpha", "1"},
			{"Native Beta", "2"},
		},
	}
	tt := tableDetailTester(t, a, 900, func() {
		a.tableWidgetView("extracted-component", extracted, true, 0)
		a.tableWidgetView("native-component", native, true, 0)
	})

	clickTableChevron(t, tt, "Extract Alpha")
	clickTableChevron(t, tt, "Native Beta")
	if got := countExactText(tt.Texts(), "详情"); got != 2 {
		t.Fatalf("expanded component detail count = %d, want 2", got)
	}
	if a.tableViews["extracted-component"].selectedRow == nil || a.tableViews["native-component"].selectedRow == nil {
		t.Fatalf("component selections were not independent: %+v", a.tableViews)
	}

	clickTableChevron(t, tt, "Extract Alpha")
	if got := countExactText(tt.Texts(), "详情"); got != 1 {
		t.Fatalf("detail count after collapsing extracted table = %d, want 1", got)
	}
	if a.tableViews["native-component"].selectedRow == nil {
		t.Fatal("collapsing one component cleared another component's selection")
	}
}

func TestTableWidgetCompactCardStillDoesNotExpand(t *testing.T) {
	a := newTestApp(t)
	spec := &engine.TableSpec{
		Compact: 1,
		Columns: []engine.TableColumn{{Title: "Name"}, {Title: "Value"}},
		Rows: [][]string{
			{"Card Alpha", "1"},
			{"Card Beta", "2"},
		},
	}
	tt := ui.NewTester(func() {
		applySkin()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
			a.tableWidgetViewWidth("home-card", spec, 200, false, 1)
		})
	}, 200, 320)
	settle(tt)

	click(t, tt, "Card Alpha")
	if a.tableViews["home-card"].selectedRow != nil {
		t.Fatalf("compact row expanded: %+v", a.tableViews["home-card"])
	}
	if tt.HasText("详情") {
		t.Fatal("compact card rendered a detail panel")
	}
	if !tt.HasText("另外 1 行") {
		t.Fatalf("compact row limit changed; texts: %s", strings.Join(tt.Texts(), " | "))
	}
}
