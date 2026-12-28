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

// ChartTooltipItem is one row inside a structured chart popover (for example,
// one source breakdown entry on a given day).
type ChartTooltipItem struct {
	Label    string
	Value    string
	RawValue float64
	HasRaw   bool
	Color    string
	Share    string
	Tone     string
}

// ChartTooltip describes structured content shown in a chart's click/hover
// popover when custom VDOM is not used.
type ChartTooltip struct {
	Text     string
	Title    string
	Subtitle string
	Value    string
	Items    []ChartTooltipItem
	Footer   string
}

// ChartPoint and ChartSeries are the shared XY chart data contract.
type ChartPoint struct {
	X       float64
	Y       float64
	Label   string
	Tooltip *ChartTooltip
}

type ChartSeries struct {
	ID       string
	Name     string
	Color    string
	Points   []ChartPoint
	Values   []float64
	Offset   int
	Dashed   bool
	FillFrom float64
	FillTo   float64
	Total    string
	Avg      string
}

type Domain struct {
	Min float64
	Max float64
	Set bool
}

type ReferenceLine struct {
	Value float64
	Color string
	Label string
}

// ChartGrid configures vertical/horizontal guide lines or a geometric
// micro-square block field ("blocks") in a chart plot.
type ChartGrid struct {
	Style          string // "" / "lines" | "blocks"
	Vertical       bool
	Horizontal     bool
	Count          int
	Dashed         bool
	CellSize       float64
	Gap            float64
	Motion         string // "shimmer" | "twinkle" | "scan" | "pulse" | "none"
	Speed          float64
	FillUnderCurve *bool
	FadeEdges      *bool
	BaseOpacity    float64
	PeakOpacity    float64
	Set            bool
}

// ChartEndDot configures the emphasized terminal point marker on line/area charts.
type ChartEndDot struct {
	Show     bool
	Set      bool
	Radius   float64
	Halo     bool
	Pulse    bool
	HasPulse bool
}

// ChartMotion configures alive motion on a chart (such as square-grid shimmer
// and breathing terminal end-dot pulse).
type ChartMotion struct {
	Animate     bool
	Set         bool
	Mode        string // "shimmer" | "twinkle" | "scan" | "pulse" | "none"
	Speed       float64
	EndDotPulse bool
}

// ChartSummary configures the automatic trend summary header (selected series
// name, cumulative total, and daily average).
type ChartSummary struct {
	Show       bool
	Set        bool
	ShowSeries bool
	ShowTotal  bool
	ShowAvg    bool
	TotalLabel string
	AvgLabel   string
	Total      string
	Avg        string
}

// ChartLegend configures interactive legend items for switching or filtering series.
type ChartLegend struct {
	Show        bool
	Set         bool
	Interactive bool
	Mode        string // "switch" | "focus" | "toggle"
	Position    string // "bottom" | "top"
}

type Chart struct {
	Type                 string
	Series               []ChartSeries
	Labels               []string
	XLabels              []string
	ShowAxes             *bool
	Grid                 ChartGrid
	EndDot               ChartEndDot
	Motion               ChartMotion
	Summary              ChartSummary
	Legend               ChartLegend
	Interactive          *bool
	PopoverTrigger       string // "click" | "hover" | "none"
	Tooltips             []*ChartTooltip
	ActiveSeries         string
	HasActiveSeries      bool
	DefaultActiveSeries  string
	SelectedIndex        *int
	DefaultSelectedIndex *int
	ValuePrefix          string
	ValueSuffix          string
	Decimals             int // <0 means auto
	CompactNumbers       bool
	XDomain              Domain
	YDomain              Domain
	ReferenceLine        *ReferenceLine
}

func ParseChart(props map[string]any) Chart {
	chart := Chart{
		Type:     strings.ToLower(strings.TrimSpace(stringProp(props, "type"))),
		Decimals: -1,
	}
	if chart.Type == "" {
		chart.Type = "line"
	}
	isTrend := chart.Type == "trend"

	chart.Labels = parseStringSlice(props["labels"])
	if len(chart.Labels) == 0 {
		chart.Labels = parseStringSlice(props["dates"])
	}
	chart.XLabels = parseStringSlice(props["xLabels"])
	if len(chart.XLabels) == 0 {
		if xAxis, ok := props["xAxis"].(map[string]any); ok {
			start := firstString(xAxis, "start", "from", "first")
			end := firstString(xAxis, "end", "to", "last")
			if start != "" || end != "" {
				chart.XLabels = []string{start, end}
			}
		}
	}

	if v, ok := props["axes"].(bool); ok {
		chart.ShowAxes = &v
	} else if v, ok := props["showAxisLabels"].(bool); ok {
		chart.ShowAxes = &v
	} else if v, ok := props["showDates"].(bool); ok {
		chart.ShowAxes = &v
	}

	chart.ValuePrefix = firstString(props, "valuePrefix", "prefix")
	chart.ValueSuffix = firstString(props, "valueSuffix", "suffix", "unit")
	if dec, ok := numberValue(props, "decimals"); ok {
		chart.Decimals = int(clamp(0, dec, 6))
	}
	chart.CompactNumbers = boolProp(props, "compactNumbers", boolProp(props, "compact", false))

	rawSeries, _ := props["series"].([]any)
	for _, raw := range rawSeries {
		spec, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name := stringProp(spec, "name")
		id := firstString(spec, "id", "key")
		if id == "" {
			id = name
		}
		series := ChartSeries{
			ID:     id,
			Name:   name,
			Color:  stringProp(spec, "color"),
			Dashed: boolProp(spec, "dashed", false),
			Total:  stringProp(spec, "total"),
			Avg:    stringProp(spec, "avg"),
		}
		if fill, ok := spec["fill"].(map[string]any); ok {
			if from, ok := numberValue(fill, "from"); ok {
				series.FillFrom = from
			} else {
				series.FillFrom = 0.18
			}
			series.FillTo = numberProp(fill, "to")
		} else if chart.Type == "area" || chart.Type == "sparkline" || isTrend {
			series.FillFrom = 0.18
		}
		points, _ := spec["points"].([]any)
		if len(points) == 0 {
			points, _ = spec["values"].([]any)
		}
		series.Points = make([]ChartPoint, 0, len(points))
		for index, rawPoint := range points {
			point, ok := rawPoint.(map[string]any)
			if !ok {
				if value, valid := numberAny(rawPoint); valid {
					series.Points = append(series.Points, ChartPoint{X: float64(index), Y: value})
				}
				continue
			}
			var x float64
			if _, hasX := point["x"]; hasX {
				var okX bool
				x, okX = numberValue(point, "x")
				if !okX {
					continue
				}
			} else {
				x = float64(index)
			}
			y, okY := numberValue(point, "y")
			if !okY {
				y, okY = numberValue(point, "value")
			}
			if !okY {
				continue
			}
			pt := ChartPoint{
				X:     x,
				Y:     y,
				Label: firstString(point, "label", "date", "xLabel"),
			}
			if rawTip, exists := point["tooltip"]; exists && rawTip != nil {
				pt.Tooltip = parseChartTooltip(rawTip)
			} else if rawDetail, exists := point["detail"]; exists && rawDetail != nil {
				pt.Tooltip = parseChartTooltip(rawDetail)
			}
			series.Points = append(series.Points, pt)
		}
		if len(series.Points) > 0 {
			series.FillFrom = clamp(0, series.FillFrom, 1)
			series.FillTo = clamp(0, series.FillTo, 1)
			chart.Series = append(chart.Series, series)
		}
	}

	if rawTips, ok := props["tooltips"].([]any); ok && len(rawTips) > 0 {
		chart.Tooltips = make([]*ChartTooltip, len(rawTips))
		for i, rawTip := range rawTips {
			chart.Tooltips[i] = parseChartTooltip(rawTip)
		}
	}

	chart.Grid = parseChartGrid(props, isTrend)
	chart.EndDot = parseChartEndDot(props, chart.Type)
	chart.Motion = parseChartMotion(props, chart.Grid, chart.EndDot)
	if !chart.EndDot.HasPulse && chart.Motion.EndDotPulse {
		chart.EndDot.Pulse = true
	}
	chart.Summary = parseChartSummary(props, isTrend)
	chart.Legend = parseChartLegend(props, isTrend, len(chart.Series))

	if v, ok := props["interactive"].(bool); ok {
		chart.Interactive = &v
	} else if v, ok := props["hover"].(bool); ok {
		chart.Interactive = &v
	} else if v, ok := props["clickable"].(bool); ok {
		chart.Interactive = &v
	}

	chart.PopoverTrigger = strings.ToLower(strings.TrimSpace(firstString(props, "popoverTrigger", "tooltipTrigger")))
	if chart.PopoverTrigger == "" {
		chart.PopoverTrigger = "click"
	}

	if rawActive, exists := props["activeSeries"]; exists && rawActive != nil {
		chart.ActiveSeries = strings.TrimSpace(stringProp(props, "activeSeries"))
		chart.HasActiveSeries = true
	}
	chart.DefaultActiveSeries = strings.TrimSpace(stringProp(props, "defaultActiveSeries"))

	if sel, ok := numberValue(props, "selectedIndex"); ok {
		idx := int(sel)
		chart.SelectedIndex = &idx
	} else if sel, ok := numberValue(props, "pinnedIndex"); ok {
		idx := int(sel)
		chart.SelectedIndex = &idx
	}
	if sel, ok := numberValue(props, "defaultSelectedIndex"); ok {
		idx := int(sel)
		chart.DefaultSelectedIndex = &idx
	}

	chart.XDomain = parseDomain(props["xDomain"])
	chart.YDomain = parseDomain(props["yDomain"])
	if ref, ok := numberValue(props, "referenceLine"); ok {
		chart.ReferenceLine = &ReferenceLine{Value: ref}
	} else if ref, ok := props["referenceLine"].(map[string]any); ok {
		if value, ok := numberValue(ref, "value"); ok {
			chart.ReferenceLine = &ReferenceLine{
				Value: value,
				Color: stringProp(ref, "color"),
				Label: stringProp(ref, "label"),
			}
		}
	}
	return chart
}

func parseChartGrid(props map[string]any, isTrend bool) ChartGrid {
	g := ChartGrid{Dashed: true}
	if props != nil {
		if vg, ok := props["verticalGrid"].(bool); ok {
			g.Vertical = vg
			g.Set = true
		}
		if gc, ok := numberValue(props, "gridCount"); ok && gc > 0 {
			g.Count = int(clamp(2, gc, 12))
		}
		if raw, exists := props["grid"]; exists && raw != nil {
			g.Set = true
			switch v := raw.(type) {
			case bool:
				g.Vertical = v
			case string:
				switch strings.ToLower(strings.TrimSpace(v)) {
				case "false", "none", "off":
					g.Vertical = false
					g.Horizontal = false
				case "horizontal", "h", "y":
					g.Horizontal = true
				case "both", "xy", "all":
					g.Vertical = true
					g.Horizontal = true
				case "blocks", "pixel", "pixels", "squares", "square", "grid", "blocks-shimmer":
					g.Style = "blocks"
					g.Motion = "shimmer"
				case "blocks-twinkle", "twinkle":
					g.Style = "blocks"
					g.Motion = "twinkle"
				case "blocks-scan", "scan":
					g.Style = "blocks"
					g.Motion = "scan"
				case "blocks-pulse":
					g.Style = "blocks"
					g.Motion = "pulse"
				case "blocks-static":
					g.Style = "blocks"
					g.Motion = "none"
				default: // "vertical", "v", "x", "true"
					g.Vertical = true
				}
			case map[string]any:
				if st := strings.ToLower(strings.TrimSpace(stringProp(v, "style"))); st != "" {
					switch st {
					case "blocks", "pixel", "pixels", "squares", "square":
						g.Style = "blocks"
					default:
						g.Style = st
					}
				}
				g.Vertical = boolProp(v, "vertical", g.Vertical)
				g.Horizontal = boolProp(v, "horizontal", g.Horizontal)
				g.Dashed = boolProp(v, "dashed", true)
				if c, ok := numberValue(v, "count"); ok && c > 0 {
					g.Count = int(clamp(2, c, 12))
				}
				if cs, ok := numberValue(v, "cellSize"); ok && cs > 0 {
					g.CellSize = clamp(2, cs, 10)
				}
				if gp, ok := numberValue(v, "gap"); ok && gp > 0 {
					g.Gap = clamp(1, gp, 14)
				}
				if m := strings.TrimSpace(firstString(v, "motion", "animation")); m != "" {
					g.Motion = m
				}
				if sp, ok := numberValue(v, "speed"); ok && sp > 0 {
					g.Speed = clamp(0.2, sp, 4.0)
				}
				if f, ok := v["fillUnderCurve"].(bool); ok {
					g.FillUnderCurve = &f
				} else if f, ok := v["underCurve"].(bool); ok {
					g.FillUnderCurve = &f
				}
				if fe, ok := v["fadeEdges"].(bool); ok {
					g.FadeEdges = &fe
				}
				if bo, ok := numberValue(v, "baseOpacity"); ok && bo >= 0 {
					g.BaseOpacity = clamp(0, bo, 1)
				}
				if po, ok := numberValue(v, "peakOpacity"); ok && po >= 0 {
					g.PeakOpacity = clamp(0, po, 1)
				}
			}
		}
	}
	if !g.Set && isTrend {
		g.Vertical = true
	}
	if g.Style == "blocks" && g.Motion == "" {
		g.Motion = "shimmer"
	}
	return g
}

func parseChartEndDot(props map[string]any, chartType string) ChartEndDot {
	d := ChartEndDot{
		Show:   chartType != "bar",
		Radius: 2.6,
		Halo:   true,
	}
	if props == nil {
		return d
	}
	raw, exists := props["endDot"]
	if !exists {
		raw, exists = props["showEndDot"]
	}
	if !exists || raw == nil {
		return d
	}
	d.Set = true
	switch v := raw.(type) {
	case bool:
		d.Show = v
	case map[string]any:
		d.Show = boolProp(v, "show", true)
		d.Halo = boolProp(v, "halo", true)
		if r, ok := numberValue(v, "radius"); ok && r > 0 {
			d.Radius = clamp(1.5, r, 6)
		}
		if p, ok := v["pulse"].(bool); ok {
			d.Pulse = p
			d.HasPulse = true
		} else if p, ok := v["animate"].(bool); ok {
			d.Pulse = p
			d.HasPulse = true
		}
	}
	return d
}

func parseChartMotion(props map[string]any, grid ChartGrid, endDot ChartEndDot) ChartMotion {
	m := ChartMotion{
		Speed: 1.0,
	}
	if grid.Speed > 0 {
		m.Speed = grid.Speed
	}
	if grid.Style == "blocks" && grid.Motion != "none" {
		m.Animate = true
		m.Mode = grid.Motion
		m.EndDotPulse = true
	}
	if endDot.HasPulse {
		m.EndDotPulse = endDot.Pulse
		if endDot.Pulse {
			m.Animate = true
		}
	}
	if props == nil {
		return m
	}
	raw, exists := props["animate"]
	if !exists {
		raw, exists = props["motion"]
	}
	if !exists || raw == nil {
		return m
	}
	m.Set = true
	switch v := raw.(type) {
	case bool:
		m.Animate = v
		if !endDot.HasPulse {
			m.EndDotPulse = v
		}
		if v && m.Mode == "" {
			m.Mode = "shimmer"
		}
	case string:
		key := strings.ToLower(strings.TrimSpace(v))
		if key == "" || key == "false" || key == "none" || key == "off" || key == "static" {
			m.Animate = false
			m.Mode = "none"
			if !endDot.HasPulse {
				m.EndDotPulse = false
			}
		} else {
			m.Animate = true
			m.Mode = key
			if !endDot.HasPulse {
				m.EndDotPulse = true
			}
		}
	case map[string]any:
		m.Animate = boolProp(v, "enabled", boolProp(v, "animate", true))
		if mode := strings.TrimSpace(firstString(v, "mode", "motion")); mode != "" {
			m.Mode = mode
		}
		if sp, ok := numberValue(v, "speed"); ok && sp > 0 {
			m.Speed = clamp(0.2, sp, 4.0)
		}
		if ep, ok := v["endDotPulse"].(bool); ok {
			m.EndDotPulse = ep
		} else if !endDot.HasPulse {
			m.EndDotPulse = m.Animate
		}
	}
	return m
}

func parseChartSummary(props map[string]any, isTrend bool) ChartSummary {
	s := ChartSummary{
		Show:       isTrend,
		ShowSeries: true,
		ShowTotal:  true,
		ShowAvg:    true,
	}
	if props == nil {
		return s
	}
	if tl := stringProp(props, "totalLabel"); tl != "" {
		s.TotalLabel = tl
	}
	if al := stringProp(props, "avgLabel"); al != "" {
		s.AvgLabel = al
	}
	raw, exists := props["summary"]
	if !exists || raw == nil {
		return s
	}
	s.Set = true
	switch v := raw.(type) {
	case bool:
		s.Show = v
	case map[string]any:
		s.Show = boolProp(v, "show", true)
		s.ShowSeries = boolProp(v, "showSeries", true)
		s.ShowTotal = boolProp(v, "showTotal", true)
		s.ShowAvg = boolProp(v, "showAvg", true)
		if tl := stringProp(v, "totalLabel"); tl != "" {
			s.TotalLabel = tl
		}
		if al := stringProp(v, "avgLabel"); al != "" {
			s.AvgLabel = al
		}
		s.Total = stringProp(v, "total")
		s.Avg = stringProp(v, "avg")
	}
	return s
}

func parseChartLegend(props map[string]any, isTrend bool, seriesCount int) ChartLegend {
	l := ChartLegend{
		Show:        seriesCount > 1,
		Interactive: true,
		Mode:        "switch",
		Position:    "bottom",
	}
	if !isTrend && seriesCount <= 1 {
		l.Show = false
	}
	if props == nil {
		return l
	}
	if mode := strings.ToLower(strings.TrimSpace(firstString(props, "seriesMode", "legendMode"))); mode != "" {
		l.Mode = normalizeLegendMode(mode)
	}
	if pos := strings.ToLower(strings.TrimSpace(stringProp(props, "legendPosition"))); pos == "top" || pos == "bottom" {
		l.Position = pos
	}
	if inter, ok := props["legendInteractive"].(bool); ok {
		l.Interactive = inter
	}
	if raw, exists := props["legend"]; exists && raw != nil {
		l.Set = true
		switch v := raw.(type) {
		case bool:
			l.Show = v
		case string:
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "false", "none", "off":
				l.Show = false
			case "top":
				l.Show = seriesCount > 0
				l.Position = "top"
			case "bottom":
				l.Show = seriesCount > 0
				l.Position = "bottom"
			case "auto":
				l.Show = seriesCount > 1
			default:
				l.Show = seriesCount > 0
			}
		case map[string]any:
			l.Show = boolProp(v, "show", seriesCount > 1)
			l.Interactive = boolProp(v, "interactive", l.Interactive)
			if mode := strings.ToLower(strings.TrimSpace(stringProp(v, "mode"))); mode != "" {
				l.Mode = normalizeLegendMode(mode)
			}
			if pos := strings.ToLower(strings.TrimSpace(stringProp(v, "position"))); pos == "top" || pos == "bottom" {
				l.Position = pos
			}
		}
	}
	return l
}

func normalizeLegendMode(mode string) string {
	switch mode {
	case "focus", "highlight", "dim":
		return "focus"
	case "toggle", "multi":
		return "toggle"
	default:
		return "switch"
	}
}

func parseChartTooltip(raw any) *ChartTooltip {
	if raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return nil
		}
		return &ChartTooltip{Text: text}
	case map[string]any:
		// Skip VDOM node objects; bar/vdom.go parses them into Node.ChartTooltips.
		if t, ok := v["type"].(string); ok && t != "" {
			if _, hasProps := v["props"]; hasProps {
				return nil
			}
			if _, hasChildren := v["children"]; hasChildren {
				return nil
			}
		}
		tip := &ChartTooltip{
			Text:     stringProp(v, "text"),
			Title:    firstString(v, "title", "date", "label"),
			Subtitle: stringProp(v, "subtitle"),
			Value:    firstString(v, "value", "total"),
			Footer:   firstString(v, "footer", "note"),
		}
		if rawItems, ok := v["items"].([]any); ok {
			tip.Items = make([]ChartTooltipItem, 0, len(rawItems))
			for _, rawItem := range rawItems {
				im, ok := rawItem.(map[string]any)
				if !ok {
					continue
				}
				item := ChartTooltipItem{
					Label: firstString(im, "label", "name", "source"),
					Color: firstString(im, "color", "dot"),
					Share: firstString(im, "share", "percent", "sub"),
					Tone:  stringProp(im, "tone"),
				}
				if rawVal, exists := im["value"]; exists && rawVal != nil {
					switch rv := rawVal.(type) {
					case string:
						item.Value = rv
					default:
						if num, okNum := numberAny(rv); okNum {
							item.RawValue = num
							item.HasRaw = true
						} else {
							item.Value = fmt.Sprint(rv)
						}
					}
				}
				if item.Label != "" || item.Value != "" || item.HasRaw {
					tip.Items = append(tip.Items, item)
				}
			}
		}
		if tip.Text == "" && tip.Title == "" && tip.Subtitle == "" && tip.Value == "" && len(tip.Items) == 0 && tip.Footer == "" {
			return nil
		}
		return tip
	}
	return nil
}

func parseStringSlice(raw any) []string {
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if item == nil {
			out = append(out, "")
			continue
		}
		out = append(out, strings.TrimSpace(fmt.Sprint(item)))
	}
	return out
}

// EffectiveKind maps high-level chart types (such as "trend") onto their core
// geometry ("area", "line", "bar", "sparkline").
func (c Chart) EffectiveKind() string {
	if c.Type == "trend" {
		return "area"
	}
	return c.Type
}

// ResolveActiveSeries resolves a series id, name, or 0-based numeric index into
// a valid index in c.Series (or -1 when empty).
func (c Chart) ResolveActiveSeries(raw string) int {
	if len(c.Series) == 0 {
		return -1
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0
	}
	for i, s := range c.Series {
		if s.ID != "" && s.ID == trimmed {
			return i
		}
		if s.Name != "" && s.Name == trimmed {
			return i
		}
	}
	if idx, err := strconv.Atoi(trimmed); err == nil && idx >= 0 && idx < len(c.Series) {
		return idx
	}
	return 0
}

// PointLabel returns the date/axis label for pointIdx in seriesIdx.
func (c Chart) PointLabel(seriesIdx, pointIdx int) string {
	if seriesIdx >= 0 && seriesIdx < len(c.Series) {
		pts := c.Series[seriesIdx].Points
		if pointIdx >= 0 && pointIdx < len(pts) && pts[pointIdx].Label != "" {
			return pts[pointIdx].Label
		}
	}
	if pointIdx >= 0 && pointIdx < len(c.Labels) && c.Labels[pointIdx] != "" {
		return c.Labels[pointIdx]
	}
	return ""
}

// AxisStartEnd resolves the first and last axis date/labels for the chart.
func (c Chart) AxisStartEnd(seriesIdx int) (string, string) {
	if len(c.XLabels) >= 2 {
		return c.XLabels[0], c.XLabels[len(c.XLabels)-1]
	}
	if len(c.XLabels) == 1 {
		return c.XLabels[0], ""
	}
	if seriesIdx >= 0 && seriesIdx < len(c.Series) {
		pts := c.Series[seriesIdx].Points
		if len(pts) >= 2 && (pts[0].Label != "" || pts[len(pts)-1].Label != "") {
			return pts[0].Label, pts[len(pts)-1].Label
		}
		if len(pts) == 1 && pts[0].Label != "" {
			return pts[0].Label, ""
		}
	}
	if len(c.Labels) >= 2 {
		return c.Labels[0], c.Labels[len(c.Labels)-1]
	}
	if len(c.Labels) == 1 {
		return c.Labels[0], ""
	}
	return "", ""
}

// SeriesStats computes the cumulative sum and average for seriesIdx.
func (c Chart) SeriesStats(seriesIdx int) (total, avg float64, count int) {
	if seriesIdx < 0 || seriesIdx >= len(c.Series) {
		return 0, 0, 0
	}
	for _, pt := range c.Series[seriesIdx].Points {
		if finite(pt.Y) {
			total += pt.Y
			count++
		}
	}
	if count > 0 {
		avg = total / float64(count)
	}
	return total, avg, count
}

// ValueRangeForSeries computes the Y min/max for a subset of series indices
// (including YDomain and ReferenceLine).
func (c Chart) ValueRangeForSeries(indices []int) (float64, float64, bool) {
	if c.YDomain.Set {
		return c.YDomain.Min, c.YDomain.Max, true
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, idx := range indices {
		if idx < 0 || idx >= len(c.Series) {
			continue
		}
		series := c.Series[idx]
		for _, value := range series.Values {
			if finite(value) {
				lo = math.Min(lo, value)
				hi = math.Max(hi, value)
			}
		}
		for _, point := range series.Points {
			if finite(point.Y) {
				lo = math.Min(lo, point.Y)
				hi = math.Max(hi, point.Y)
			}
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

// FormatValue formats a numeric chart value using the chart's prefix, suffix,
// decimals, and compact settings.
func (c Chart) FormatValue(v float64) string {
	if !finite(v) {
		return "--"
	}
	sign := ""
	absV := v
	if absV < 0 {
		sign = "-"
		absV = -absV
	}
	var core string
	switch {
	case c.CompactNumbers && absV >= 1_000_000_000:
		core = trimZeroFloat(absV/1_000_000_000, 1) + "B"
	case c.CompactNumbers && absV >= 1_000_000:
		core = trimZeroFloat(absV/1_000_000, 1) + "M"
	case c.CompactNumbers && absV >= 1_000:
		core = trimZeroFloat(absV/1_000, 1) + "k"
	case c.Decimals >= 0:
		core = formatGroupedFloat(absV, c.Decimals)
	default:
		if math.Abs(absV-math.Round(absV)) < 1e-6 {
			core = formatGroupedFloat(math.Round(absV), 0)
		} else if absV >= 100 {
			core = trimZeroFloat(absV, 1)
		} else {
			core = trimZeroFloat(absV, 2)
		}
	}
	return sign + c.ValuePrefix + core + c.ValueSuffix
}

func trimZeroFloat(v float64, maxDec int) string {
	s := strconv.FormatFloat(v, 'f', maxDec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return groupIntegerPart(s)
}

func formatGroupedFloat(v float64, dec int) string {
	return groupIntegerPart(strconv.FormatFloat(v, 'f', dec, 64))
}

func groupIntegerPart(s string) string {
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if len(intPart) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(intPart) % 3
	if rem > 0 {
		b.WriteString(intPart[:rem])
	}
	for i := rem; i < len(intPart); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(intPart[i : i+3])
	}
	if hasDot {
		b.WriteByte('.')
		b.WriteString(fracPart)
	}
	return b.String()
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
