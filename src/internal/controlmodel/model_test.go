package controlmodel

import (
	"math"
	"testing"
)

func TestDimensionsNormalizeSharedBounds(t *testing.T) {
	got := DimensionsFromProps(map[string]any{
		"width":         float64(500),
		"height":        float64(50),
		"minWidth":      float64(120),
		"maxWidth":      float64(200),
		"minHeight":     float64(100),
		"maxHeight":     float64(300),
		"dynamicHeight": true,
	})
	if got.Width != 200 || got.Height != 100 || !got.DynamicHeight {
		t.Fatalf("dimensions = %+v", got)
	}
	if got = (Dimensions{MinHeight: 150, MaxHeight: 90}).Normalize(); got.MaxHeight != 150 {
		t.Fatalf("max below min was not normalized: %+v", got)
	}
}

func TestProgressNormalizesPercentAndSegments(t *testing.T) {
	fraction := NewProgress(3, 4)
	if fraction.Percent != 75 || fraction.Fraction != 0.75 || fraction.Max != 4 {
		t.Fatalf("fraction progress = %+v", fraction)
	}

	percent := ParseProgress(map[string]any{
		"percent":       float64(125),
		"segments":      float64(1),
		"ariaLabel":     "Build progress",
		"indeterminate": true,
	})
	if percent.RawPercent != 125 || percent.Percent != 100 || percent.Fraction != 1 {
		t.Fatalf("percent progress = %+v", percent)
	}
	if percent.Segments != 2 || percent.AccessibilityLabel() != "Build progress" || !percent.Indeterminate {
		t.Fatalf("normalized progress options = %+v", percent)
	}

	legacy := NewProgress(42, 0)
	if legacy.Percent != 42 || legacy.Max != 100 {
		t.Fatalf("legacy percent progress = %+v", legacy)
	}
	if got := NewProgress(4, 2); got.RawPercent != 200 || got.Percent != 100 {
		t.Fatalf("over-limit progress = %+v", got)
	}
}

func TestTableNormalizesRowsSortAndSelection(t *testing.T) {
	table := ParseTable(map[string]any{
		"columns": []any{
			map[string]any{"key": "name", "title": "Name", "width": float64(2)},
			map[string]any{"key": "state", "title": "State", "align": "right"},
		},
		"rows": []any{
			[]any{"Build", "running"},
			map[string]any{"id": "row-2", "state": "done", "name": "Test"},
		},
		"sortKey":   "state",
		"sortDesc":  true,
		"selected":  "row-2",
		"emptyText": "No rows",
	})
	if len(table.Columns) != 2 || table.Columns[0].Weight != 2 || table.Columns[1].Label != "State" {
		t.Fatalf("columns = %+v", table.Columns)
	}
	if len(table.Rows) != 2 || table.Rows[1].ID != "row-2" || table.Rows[1].Cells[0] != "Test" {
		t.Fatalf("rows = %+v", table.Rows)
	}
	if table.Sort != (SortState{Key: "state", Descending: true}) || table.Selected != "row-2" {
		t.Fatalf("table state = %+v", table)
	}
}

func TestChartNormalizesSeriesDomainsAndRange(t *testing.T) {
	chart := ParseChart(map[string]any{
		"type": "area",
		"series": []any{
			map[string]any{
				"name": "A",
				"points": []any{
					map[string]any{"x": float64(0), "y": float64(2)},
					map[string]any{"x": float64(1), "y": math.NaN()},
					map[string]any{"x": float64(2), "y": float64(8)},
				},
			},
		},
		"referenceLine": map[string]any{"value": float64(10), "color": "#C53D3D"},
		"xDomain":       []any{float64(-1), float64(4)},
	})
	if len(chart.Series) != 1 || len(chart.Series[0].Points) != 2 || chart.Series[0].FillFrom != 0.18 {
		t.Fatalf("chart series = %+v", chart.Series)
	}
	if !chart.XDomain.Set || chart.XDomain.Min != -1 || chart.XDomain.Max != 4 {
		t.Fatalf("x domain = %+v", chart.XDomain)
	}
	lo, hi, ok := chart.ValueRange()
	if !ok || lo != 2 || hi != 10 {
		t.Fatalf("value range = %v,%v,%v", lo, hi, ok)
	}
}
