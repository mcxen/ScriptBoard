package engine

import "testing"

func TestEngineAdaptersUseControlModels(t *testing.T) {
	progress := Progress{Name: "Build", Value: 2, Max: 8}.Model()
	if progress.Percent != 25 || progress.Fraction != 0.25 {
		t.Fatalf("progress model = %+v", progress)
	}

	chart := &Chart{
		Type: "line",
		Series: []Series{
			{Name: "A", Offset: 2, Points: []float64{1, 3}},
			{Name: "B", Points: []float64{2, 4}, Dashed: true},
		},
	}
	model, ok := chart.Model()
	if !ok || len(model.Series) != 2 || model.Series[0].Offset != 2 || !model.Series[1].Dashed {
		t.Fatalf("chart model = %+v ok=%v", model, ok)
	}
	if lo, hi, hasRange := model.ValueRange(); !hasRange || lo != 1 || hi != 4 {
		t.Fatalf("chart range = %v,%v,%v", lo, hi, hasRange)
	}

	table := TableSpec{
		Columns: []TableColumn{{Title: "Name", Width: 2}, {Title: "State"}},
		Rows:    [][]string{{"Build", "running"}},
		SortBy:  2,
		Desc:    true,
	}.ModelColumns()
	if len(table) != 2 || table[1].Label != "State" || table[0].Weight != 2 || table[1].Weight != 1 {
		t.Fatalf("table model = %+v", table)
	}
}
