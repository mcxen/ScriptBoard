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

func TestChartTrendDefaultsStatsLabelsAndTooltips(t *testing.T) {
	ch := ParseChart(map[string]any{
		"type":        "trend",
		"labels":      []any{"12-01", "12-02", "12-03"},
		"valuePrefix": "$",
		"decimals":    float64(2),
		"series": []any{
			map[string]any{
				"id":     "all",
				"name":   "全部",
				"points": []any{float64(3.0), float64(6.0), float64(9.0)},
			},
			map[string]any{
				"id":   "claude",
				"name": "Claude",
				"points": []any{
					map[string]any{"y": float64(2.0), "tooltip": map[string]any{
						"title": "12-01",
						"value": "$2.00",
						"items": []any{
							map[string]any{"label": "Opus", "value": "$1.50", "share": "75%", "color": "accent"},
							map[string]any{"label": "Sonnet", "value": float64(0.5), "share": "25%", "color": "success"},
						},
					}},
					map[string]any{"y": float64(4.0)},
					map[string]any{"y": float64(6.0)},
				},
			},
		},
	})
	if ch.EffectiveKind() != "area" {
		t.Fatalf("EffectiveKind = %q, want area", ch.EffectiveKind())
	}
	if !ch.Grid.Vertical || !ch.EndDot.Show || !ch.Summary.Show || !ch.Legend.Show || ch.Legend.Mode != "switch" {
		t.Fatalf("unexpected trend defaults: grid=%+v endDot=%+v summary=%+v legend=%+v", ch.Grid, ch.EndDot, ch.Summary, ch.Legend)
	}
	start, end := ch.AxisStartEnd(0)
	if start != "12-01" || end != "12-03" {
		t.Fatalf("AxisStartEnd = (%q, %q), want (12-01, 12-03)", start, end)
	}
	total, avg, count := ch.SeriesStats(0)
	if count != 3 || total != 18 || avg != 6 {
		t.Fatalf("SeriesStats(0) = (%v, %v, %d), want (18, 6, 3)", total, avg, count)
	}
	if got := ch.FormatValue(total); got != "$18.00" {
		t.Fatalf("FormatValue(18) = %q, want $18.00", got)
	}
	if idx := ch.ResolveActiveSeries("claude"); idx != 1 {
		t.Fatalf("ResolveActiveSeries(claude) = %d, want 1", idx)
	}
	if idx := ch.ResolveActiveSeries("Claude"); idx != 1 {
		t.Fatalf("ResolveActiveSeries(Claude) = %d, want 1", idx)
	}
	tip := ch.Series[1].Points[0].Tooltip
	if tip == nil || len(tip.Items) != 2 || tip.Items[0].Share != "75%" || !tip.Items[1].HasRaw || tip.Items[1].RawValue != 0.5 {
		t.Fatalf("parsed tooltip = %+v", tip)
	}
}
