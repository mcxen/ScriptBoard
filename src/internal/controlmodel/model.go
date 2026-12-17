package controlmodel

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Dimensions is the shared size contract for host-rendered controls. Values
// are DIPs; zero means "not specified".
type Dimensions struct {
	Width         float64
	Height        float64
	MinWidth      float64
	MinHeight     float64
	MaxWidth      float64
	MaxHeight     float64
	Fill          bool
	FillWidth     bool
	FillHeight    bool
	DynamicHeight bool
}

func DimensionsFromProps(props map[string]any) Dimensions {
	d := Dimensions{
		Width:         numberProp(props, "width"),
		Height:        numberProp(props, "height"),
		MinWidth:      numberProp(props, "minWidth"),
		MinHeight:     numberProp(props, "minHeight"),
		MaxWidth:      numberProp(props, "maxWidth"),
		MaxHeight:     numberProp(props, "maxHeight"),
		Fill:          boolProp(props, "fill", false),
		FillWidth:     boolProp(props, "fillWidth", false),
		FillHeight:    boolProp(props, "fillHeight", false),
		DynamicHeight: boolProp(props, "dynamicHeight", false),
	}
	return d.Normalize()
}

func (d Dimensions) Normalize() Dimensions {
	d.Width = finiteNonNegative(d.Width)
	d.Height = finiteNonNegative(d.Height)
	d.MinWidth = finiteNonNegative(d.MinWidth)
	d.MinHeight = finiteNonNegative(d.MinHeight)
	d.MaxWidth = finiteNonNegative(d.MaxWidth)
	d.MaxHeight = finiteNonNegative(d.MaxHeight)
	if d.MaxWidth > 0 {
		d.MaxWidth = math.Max(d.MinWidth, d.MaxWidth)
	}
	if d.MaxHeight > 0 {
		d.MaxHeight = math.Max(d.MinHeight, d.MaxHeight)
	}
	if d.Width > 0 {
		d.Width = clamp(d.MinWidth, d.Width, d.MaxWidth)
	}
	if d.Height > 0 {
		d.Height = clamp(d.MinHeight, d.Height, d.MaxHeight)
	}
	return d
}

// Progress is the normalized state shared by progress bars, task boards and
// menu-bar status indicators.
type Progress struct {
	Name          string
	Value         float64
	Max           float64
	Percent       float64
	Fraction      float64
	RawPercent    float64
	Unit          string
	Color         string
	To            string
	Segments      int
	Indeterminate bool
	Label         string
	ValueText     string
}

func NewProgress(value, max float64) Progress {
	return NormalizeProgress(Progress{Value: value, Max: max})
}

func ParseProgress(props map[string]any) Progress {
	p := Progress{
		Name:          stringProp(props, "label"),
		Value:         numberProp(props, "value"),
		Max:           numberProp(props, "max"),
		Unit:          stringProp(props, "unit"),
		Color:         stringProp(props, "color"),
		To:            stringProp(props, "toColor"),
		Segments:      int(numberProp(props, "segments")),
		Indeterminate: boolProp(props, "indeterminate", false),
		Label:         firstString(props, "ariaLabel", "accessibilityLabel"),
		ValueText:     stringProp(props, "valueText"),
	}
	if pct, ok := numberValue(props, "percent"); ok {
		p.Value = pct
		p.Max = 100
	}
	return NormalizeProgress(p)
}

func NormalizeProgress(p Progress) Progress {
	p.Name = strings.TrimSpace(p.Name)
	p.Unit = strings.TrimSpace(p.Unit)
	p.Color = strings.TrimSpace(p.Color)
	p.To = strings.TrimSpace(p.To)
	p.Label = strings.TrimSpace(p.Label)
	p.ValueText = strings.TrimSpace(p.ValueText)
	if !finite(p.Value) {
		p.Value = 0
	}
	if !finite(p.Max) {
		p.Max = 0
	}
	if p.Max <= 0 {
		p.RawPercent = clamp(0, p.Value, math.Inf(1))
		p.Value = p.RawPercent
		p.Max = 100
	} else {
		p.RawPercent = p.Value / p.Max * 100
	}
	if math.IsNaN(p.RawPercent) || math.IsInf(p.RawPercent, 0) || p.RawPercent < 0 {
		p.RawPercent = 0
	}
	p.Percent = math.Min(p.RawPercent, 100)
	p.Fraction = p.Percent / 100
	if p.Segments == 0 {
		p.Segments = 10
	}
	p.Segments = int(clamp(2, float64(p.Segments), 64))
	return p
}

func (p Progress) AccessibilityLabel() string {
	if p.Label != "" {
		return p.Label
	}
	if p.Name != "" {
		return p.Name
	}
	if p.ValueText != "" {
		return p.ValueText
	}
	if p.Indeterminate {
		return ""
	}
	return fmt.Sprintf("%.0f%%", p.Percent)
}

// TableColumn, TableRow and Table describe the common sortable table contract.
type TableColumn struct {
	Key      string
	Label    string
	Align    string
	Format   string
	Weight   float64
	Sortable bool
}

type TableRow struct {
	ID    string
	Cells []string
}

type SortState struct {
	Key        string
	Descending bool
}

type Table struct {
	Columns   []TableColumn
	Rows      []TableRow
	Empty     string
	Sort      SortState
	Selected  string
	Disabled  bool
	ScrollKey string
}

func ParseTable(props map[string]any) Table {
	table := Table{
		Empty:     stringProp(props, "emptyText"),
		Selected:  stringProp(props, "selected"),
		Disabled:  boolProp(props, "disabled", false),
		ScrollKey: firstString(props, "scrollKey", "key"),
		Sort: SortState{
			Key:        stringProp(props, "sortKey"),
			Descending: boolProp(props, "sortDesc", false),
		},
	}
	columns, _ := props["columns"].([]any)
	for _, raw := range columns[:min(12, len(columns))] {
		column := TableColumn{Weight: 1, Sortable: true}
		if spec, ok := raw.(map[string]any); ok {
			column.Key = firstString(spec, "key", "id", "title", "label")
			column.Label = firstString(spec, "label", "title")
			column.Align = stringProp(spec, "align")
			column.Format = stringProp(spec, "format")
			if weight, ok := numberValue(spec, "weight"); ok && weight > 0 && weight <= 100 {
				column.Weight = weight
			} else if width := numberProp(spec, "width"); width > 0 && width <= 100 {
				column.Weight = width
			}
			column.Sortable = boolProp(spec, "sortable", true)
		} else if raw != nil {
			column.Key = fmt.Sprint(raw)
		}
		if column.Label == "" {
			column.Label = column.Key
		}
		table.Columns = append(table.Columns, column)
	}
	if len(table.Columns) == 0 {
		return table
	}
	rows, _ := props["rows"].([]any)
	for index, raw := range rows[:min(200, len(rows))] {
		values, array := raw.([]any)
		fields, object := raw.(map[string]any)
		if !array && !object {
			continue
		}
		row := TableRow{ID: stringProp(fields, "id")}
		if row.ID == "" {
			row.ID = strconv.Itoa(index)
		}
		for pos, column := range table.Columns {
			cell := fields[column.Key]
			if pos < len(values) {
				cell = values[pos]
			}
			text := ""
			if cell != nil {
				text = fmt.Sprint(cell)
			}
			row.Cells = append(row.Cells, text)
		}
		table.Rows = append(table.Rows, row)
	}
	return table
}

// ChartPoint and ChartSeries are the shared XY chart data contract.
type ChartPoint struct {
	X float64
	Y float64
}

type ChartSeries struct {
	Name     string
	Color    string
	Points   []ChartPoint
	Values   []float64
	Offset   int
	Dashed   bool
	FillFrom float64
	FillTo   float64
}

type Domain struct {
	Min float64
	Max float64
	Set bool
}

type ReferenceLine struct {
	Value float64
	Color string
}

type Chart struct {
	Type          string
	Series        []ChartSeries
	XDomain       Domain
	YDomain       Domain
	ReferenceLine *ReferenceLine
}

func ParseChart(props map[string]any) Chart {
	chart := Chart{Type: strings.ToLower(strings.TrimSpace(stringProp(props, "type")))}
	if chart.Type == "" {
		chart.Type = "line"
	}
	rawSeries, _ := props["series"].([]any)
	for _, raw := range rawSeries {
		spec, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		series := ChartSeries{
			Name:   stringProp(spec, "name"),
			Color:  stringProp(spec, "color"),
			Dashed: boolProp(spec, "dashed", false),
		}
		if fill, ok := spec["fill"].(map[string]any); ok {
			if from, ok := numberValue(fill, "from"); ok {
				series.FillFrom = from
			} else {
				series.FillFrom = 0.18
			}
			series.FillTo = numberProp(fill, "to")
		} else if chart.Type == "area" || chart.Type == "sparkline" {
			series.FillFrom = 0.18
		}
		points, _ := spec["points"].([]any)
		series.Points = make([]ChartPoint, 0, len(points))
		for index, rawPoint := range points {
			point, ok := rawPoint.(map[string]any)
			if !ok {
				if value, valid := numberAny(rawPoint); valid {
					series.Points = append(series.Points, ChartPoint{X: float64(index), Y: value})
				}
				continue
			}
			x, okX := numberValue(point, "x")
			y, okY := numberValue(point, "y")
			if okX && okY {
				series.Points = append(series.Points, ChartPoint{X: x, Y: y})
			}
		}
		if len(series.Points) > 0 {
			series.FillFrom = clamp(0, series.FillFrom, 1)
			series.FillTo = clamp(0, series.FillTo, 1)
			chart.Series = append(chart.Series, series)
		}
	}
	chart.XDomain = parseDomain(props["xDomain"])
	chart.YDomain = parseDomain(props["yDomain"])
	if ref, ok := numberValue(props, "referenceLine"); ok {
		chart.ReferenceLine = &ReferenceLine{Value: ref}
	} else if ref, ok := props["referenceLine"].(map[string]any); ok {
		if value, ok := numberValue(ref, "value"); ok {
			chart.ReferenceLine = &ReferenceLine{Value: value, Color: stringProp(ref, "color")}
		}
	}
	return chart
}

func (c Chart) ValueRange() (float64, float64, bool) {
	if c.YDomain.Set {
		return c.YDomain.Min, c.YDomain.Max, true
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, series := range c.Series {
		for _, value := range series.Values {
			if finite(value) {
				lo = math.Min(lo, value)
				hi = math.Max(hi, value)
			}
		}
		for _, point := range series.Points {
			lo = math.Min(lo, point.Y)
			hi = math.Max(hi, point.Y)
		}
	}
	if c.ReferenceLine != nil && finite(c.ReferenceLine.Value) {
		lo = math.Min(lo, c.ReferenceLine.Value)
		hi = math.Max(hi, c.ReferenceLine.Value)
	}
	if math.IsInf(lo, 1) || math.IsInf(hi, -1) {
		return 0, 0, false
	}
	return lo, hi, true
}

func parseDomain(raw any) Domain {
	values, ok := raw.([]any)
	if !ok || len(values) < 2 {
		return Domain{}
	}
	minValue, okMin := numberAny(values[0])
	maxValue, okMax := numberAny(values[1])
	if !okMin || !okMax || !finite(minValue) || !finite(maxValue) || maxValue <= minValue {
		return Domain{}
	}
	return Domain{Min: minValue, Max: maxValue, Set: true}
}

func numberValue(props map[string]any, key string) (float64, bool) {
	if props == nil {
		return 0, false
	}
	return numberAny(props[key])
}

func numberAny(value any) (float64, bool) {
	switch n := value.(type) {
	case float64:
		return n, finite(n)
	case float32:
		return float64(n), finite(float64(n))
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return parsed, err == nil && finite(parsed)
	}
	return 0, false
}

func numberProp(props map[string]any, key string) float64 {
	value, ok := numberValue(props, key)
	if !ok {
		return 0
	}
	return value
}

func stringProp(props map[string]any, key string) string {
	if props == nil {
		return ""
	}
	switch value := props[key].(type) {
	case string:
		return value
	case fmt.Stringer:
		return value.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(value)
	}
}

func firstString(props map[string]any, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(stringProp(props, key)); value != "" {
			return value
		}
	}
	return ""
}

func boolProp(props map[string]any, key string, fallback bool) bool {
	if props == nil {
		return fallback
	}
	if value, ok := props[key].(bool); ok {
		return value
	}
	return fallback
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func finiteNonNegative(value float64) float64 {
	if !finite(value) || value < 0 {
		return 0
	}
	return value
}

func clamp(minValue, value, maxValue float64) float64 {
	if !finite(value) {
		return minValue
	}
	if maxValue > 0 && maxValue >= minValue {
		value = math.Min(value, maxValue)
	}
	return math.Max(minValue, value)
}
