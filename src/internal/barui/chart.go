package barui

import (
	"fmt"
	"math"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
	"scriptboard/src/internal/controlmodel"
)

// ChartState persists interactive UI state (selected legend series, pinned
// click popover point, hover crosshair, and toggled series visibility) across
// frame rebuilds and background data refreshes for a single .bar Chart node.
type ChartState struct {
	activeSeries    *ui.Signal[int]
	activeInit      bool
	pinnedIndex     *ui.Signal[int]
	pinnedInit      bool
	popoverOpen     *ui.Signal[bool]
	hoverIndex      *ui.Signal[int]
	hiddenMask      *ui.Signal[uint64]
	lastDismissedAt time.Time
	lastDismissed   int
}

// NewChartState constructs an empty persistent ChartState.
func NewChartState() *ChartState {
	return &ChartState{
		activeSeries:  ui.NewSignal(0),
		pinnedIndex:   ui.NewSignal(-1),
		popoverOpen:   ui.NewSignal(false),
		hoverIndex:    ui.NewSignal(-1),
		hiddenMask:    ui.NewSignal(uint64(0)),
		lastDismissed: -1,
	}
}

// chartArchivalPalette returns ScriptBoard's canonical Paper & Ink Archival
// Data Palette (DESIGN.md), adapted for dark charcoal obsidian surfaces.
func chartArchivalPalette(dark bool) []mygostyle.Color {
	if dark {
		return []mygostyle.Color{
			mygostyle.Hex("#4E89BF"), // Muted Prussian Blue
			mygostyle.Hex("#4AA884"), // Pine Sage
			mygostyle.Hex("#D98C4A"), // Burnt Ochre
			mygostyle.Hex("#DC6B6B"), // Terracotta
			mygostyle.Hex("#8B8EC4"), // Muted Indigo
			mygostyle.Hex("#5EA3AA"), // Mineral Teal
			mygostyle.Hex("#B59487"), // Warm Taupe
		}
	}
	return []mygostyle.Color{
		mygostyle.Hex("#23537A"), // Prussian Blue
		mygostyle.Hex("#2A7B62"), // Pine Sage
		mygostyle.Hex("#C26D2D"), // Burnt Ochre
		mygostyle.Hex("#B84A4A"), // Terracotta
		mygostyle.Hex("#5B5F97"), // Muted Indigo
		mygostyle.Hex("#3D7A80"), // Mineral Teal
		mygostyle.Hex("#8C6A5D"), // Warm Taupe
	}
}

type resolvedChartSeries struct {
	index    int
	id       string
	name     string
	col      mygostyle.Color
	fillFrom float32
	fillTo   float32
	hasFill  bool
	pts      []controlmodel.ChartPoint
	dashed   bool
	total    string
	avg      string
}

type chartPlotGeom struct {
	xMin, xMax float64
	yMin, yMax float64
	xSpan      float64
	ySpan      float64
	visible    []int
	primaryIdx int
}

func chartStateKey(opts RenderOptions, st renderState, props map[string]any) string {
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		return opts.pageScrollKey("chart:" + strings.TrimSpace(k))
	}
	seq := 0
	if st.chartSeq != nil {
		*st.chartSeq++
		seq = *st.chartSeq
	}
	return opts.pageScrollKey(fmt.Sprintf("chart:%d", seq))
}

func renderChart(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	chartModel := controlmodel.ParseChart(props)
	kind := chartModel.EffectiveKind()
	isTrend := chartModel.Type == "trend"

	h := float32(40)
	if isTrend {
		h = 104
	}
	if v, ok := PropFloat(props, "height"); ok && v > 0 {
		h = v
	}

	palette := chartArchivalPalette(baseTh.Dark)
	allSeries := make([]resolvedChartSeries, 0, len(chartModel.Series))
	for i, source := range chartModel.Series {
		col := palette[i%len(palette)]
		if i == 0 && len(chartModel.Series) == 1 {
			col = baseTh.Accent
		}
		if source.Color != "" {
			col = th.Resolve(source.Color, colortheme.RoleAccent, st.pal, st.rawColor, col)
		}
		cs := resolvedChartSeries{
			index:    i,
			id:       source.ID,
			name:     source.Name,
			col:      col,
			pts:      source.Points,
			dashed:   source.Dashed,
			fillFrom: float32(source.FillFrom),
			fillTo:   float32(source.FillTo),
			hasFill:  source.FillFrom > 0 || source.FillTo > 0 || kind == "area" || kind == "sparkline",
			total:    source.Total,
			avg:      source.Avg,
		}
		allSeries = append(allSeries, cs)
	}

	fillWidth := propBool(props, "fillWidth", true)
	if len(allSeries) == 0 {
		boxAttrs := []mygostyle.Attr{mygostyle.Height(h)}
		if fillWidth {
			boxAttrs = append(boxAttrs, mygostyle.Width(mygostyle.Fill))
		}
		applySizeProps(ui.Box().Style(boxAttrs...), props)
		return
	}

	strokeW := float32(2)
	if swv, ok := PropFloat(props, "strokeWidth"); ok && swv > 0 {
		strokeW = swv
	}
	curveKind := chart.CurveLinear
	if cv, ok := PropString(props, "curve"); ok {
		if strings.EqualFold(strings.TrimSpace(cv), "monotone") {
			curveKind = chart.CurveMonotone
		}
	} else if kind == "sparkline" || isTrend {
		curveKind = chart.CurveMonotone
	}

	// Resolve feature flags cleanly while preserving compact sparklines.
	startLbl0, endLbl0 := chartModel.AxisStartEnd(0)
	hasAnyDates := startLbl0 != "" || endLbl0 != ""
	showAxes := hasAnyDates && kind != "sparkline"
	if chartModel.ShowAxes != nil {
		showAxes = *chartModel.ShowAxes && hasAnyDates
	}

	showBlockGrid := chartModel.Grid.Style == "blocks"
	blockFillUnderCurve := true
	if chartModel.Grid.FillUnderCurve != nil {
		blockFillUnderCurve = *chartModel.Grid.FillUnderCurve
	}
	showVertGrid := chartModel.Grid.Vertical
	showHorizGrid := chartModel.Grid.Horizontal
	if !chartModel.Grid.Set && !isTrend && hasAnyDates && kind != "sparkline" && h >= 56 {
		showVertGrid = true
	}

	showEndDot := chartModel.EndDot.Show
	if !chartModel.EndDot.Set {
		showEndDot = kind != "bar" && (kind == "sparkline" || isTrend || h >= 52 || hasAnyDates)
	}
	endDotRadius := float32(chartModel.EndDot.Radius)
	if endDotRadius <= 0 {
		endDotRadius = 2.6
	}
	endDotPulse := chartModel.EndDot.Pulse
	chartAnimate := chartModel.Motion.Animate
	chartSpeed := chartModel.Motion.Speed
	if chartSpeed <= 0 {
		chartSpeed = 1.0
	}

	interactive := isTrend || hasAnyDates || len(chartModel.Tooltips) > 0 || len(n.ChartTooltips) > 0 || n.OnChangeID != "" || h >= 56
	if kind == "sparkline" {
		interactive = false
	}
	if chartModel.Interactive != nil {
		interactive = *chartModel.Interactive
	}
	if chartModel.PopoverTrigger == "none" {
		interactive = false
	}

	showSummary := chartModel.Summary.Show
	showLegend := chartModel.Legend.Show && len(allSeries) > 1
	if chartModel.Legend.Set && chartModel.Legend.Show && len(allSeries) > 0 {
		showLegend = true
	}
	legendMode := chartModel.Legend.Mode
	legendInteractive := chartModel.Legend.Interactive

	// Acquire persistent ChartState across snapshot updates when provided.
	stateKey := chartStateKey(opts, st, props)
	var state *ChartState
	if opts.ChartState != nil {
		state = opts.ChartState(stateKey)
	}
	if state == nil {
		state = NewChartState()
	}

	// Synchronize controlled or initial series / pinned point indices in a
	// Watch apply step (untracked) rather than writing signals during render.
	type chartSyncSpec struct {
		hasActive     bool
		activeTarget  int
		defaultTarget int
		nSeries       int
		hasPinned     bool
		pinnedIdx     int
		defaultPinned int
		hasDefaultPin bool
	}
	pinnedIdx, defaultPinned := -1, -1
	hasDefaultPin := chartModel.DefaultSelectedIndex != nil && *chartModel.DefaultSelectedIndex >= 0
	if hasDefaultPin {
		defaultPinned = *chartModel.DefaultSelectedIndex
	}
	hasPinned := chartModel.SelectedIndex != nil
	if hasPinned {
		pinnedIdx = *chartModel.SelectedIndex
	}
	spec := chartSyncSpec{
		hasActive:     chartModel.HasActiveSeries,
		activeTarget:  chartModel.ResolveActiveSeries(chartModel.ActiveSeries),
		defaultTarget: chartModel.ResolveActiveSeries(chartModel.DefaultActiveSeries),
		nSeries:       len(allSeries),
		hasPinned:     hasPinned,
		pinnedIdx:     pinnedIdx,
		defaultPinned: defaultPinned,
		hasDefaultPin: hasDefaultPin,
	}
	ui.Watch(func() chartSyncSpec {
		_ = state.activeSeries.Get()
		return spec
	}, func(_, _ chartSyncSpec) {
		if spec.hasActive {
			if state.activeSeries.Peek() != spec.activeTarget {
				state.activeSeries.Set(spec.activeTarget)
			}
			state.activeInit = true
		} else if !state.activeInit {
			initial := 0
			if chartModel.DefaultActiveSeries != "" {
				initial = spec.defaultTarget
			}
			state.activeSeries.Set(initial)
			state.activeInit = true
		} else if cur := state.activeSeries.Peek(); cur >= spec.nSeries {
			state.activeSeries.Set(0)
		}

		if spec.hasPinned {
			if spec.pinnedIdx >= 0 {
				if state.pinnedIndex.Peek() != spec.pinnedIdx {
					state.pinnedIndex.Set(spec.pinnedIdx)
				}
				if !state.popoverOpen.Peek() {
					state.popoverOpen.Set(true)
				}
			} else {
				if state.pinnedIndex.Peek() != -1 {
					state.pinnedIndex.Set(-1)
				}
				if state.popoverOpen.Peek() {
					state.popoverOpen.Set(false)
				}
			}
			state.pinnedInit = true
		} else if !state.pinnedInit {
			if spec.hasDefaultPin {
				state.pinnedIndex.Set(spec.defaultPinned)
				state.popoverOpen.Set(true)
			}
			state.pinnedInit = true
		}
	})

	// Reference line config.
	hasRef := chartModel.ReferenceLine != nil
	refVal := 0.0
	refLabel := ""
	refCol := baseTh.Warning.Alpha(0.65)
	if hasRef {
		refVal = chartModel.ReferenceLine.Value
		refLabel = chartModel.ReferenceLine.Label
		if chartModel.ReferenceLine.Color != "" {
			refCol = th.Resolve(chartModel.ReferenceLine.Color, colortheme.RoleAccent, st.pal, st.rawColor, refCol).Alpha(0.75)
		}
	}

	// Compute visible series and plot bounds for current selection state.
	computeGeom := func(activeIdx int, hidden uint64) chartPlotGeom {
		if activeIdx < -1 || activeIdx >= len(allSeries) {
			activeIdx = 0
		}
		var visible []int
		primary := 0
		switch {
		case len(allSeries) == 1:
			visible = []int{0}
			primary = 0
		case showLegend && legendMode == "switch":
			if activeIdx < 0 {
				activeIdx = 0
			}
			visible = []int{activeIdx}
			primary = activeIdx
		case showLegend && legendMode == "toggle":
			for i := range allSeries {
				if (hidden & (uint64(1) << uint(i))) == 0 {
					visible = append(visible, i)
				}
			}
			if len(visible) == 0 {
				visible = []int{0}
			}
			primary = visible[0]
			if activeIdx >= 0 && (hidden&(uint64(1)<<uint(activeIdx))) == 0 {
				primary = activeIdx
			}
		default: // "focus" or non-legend multi-series
			for i := range allSeries {
				visible = append(visible, i)
			}
			if activeIdx >= 0 {
				primary = activeIdx
			}
		}

		xMin, xMax := math.Inf(1), math.Inf(-1)
		for _, sIdx := range visible {
			for _, pt := range allSeries[sIdx].pts {
				xMin = math.Min(xMin, pt.X)
				xMax = math.Max(xMax, pt.X)
			}
		}
		if chartModel.XDomain.Set {
			xMin, xMax = chartModel.XDomain.Min, chartModel.XDomain.Max
		}
		if math.IsInf(xMin, 1) || math.IsInf(xMax, -1) {
			xMin, xMax = 0, 1
		}
		xSpan := xMax - xMin
		if xSpan <= 0 {
			xSpan = 1
		}

		yMin, yMax, hasY := chartModel.ValueRangeForSeries(visible)
		if !hasY {
			yMin, yMax = 0, 1
		}
		if !chartModel.YDomain.Set && kind == "bar" && yMin > 0 {
			yMin = 0
		}
		ySpan := yMax - yMin
		if ySpan <= 0 {
			yMin -= 1
			yMax += 1
			ySpan = 2
		} else if !chartModel.YDomain.Set {
			pad := ySpan * 0.14
			if kind != "bar" {
				yMin -= pad
			}
			yMax += pad
			ySpan = yMax - yMin
		}
		return chartPlotGeom{
			xMin:       xMin,
			xMax:       xMax,
			yMin:       yMin,
			yMax:       yMax,
			xSpan:      xSpan,
			ySpan:      ySpan,
			visible:    visible,
			primaryIdx: primary,
		}
	}

	// Compact bare plot path when no chrome (summary, axes, legend, interactivity) is needed.
	hasChrome := showSummary || showAxes || showLegend
	outerGap := float32(6)
	if !hasChrome {
		outerGap = 0
	}

	outerAttrs := []mygostyle.Attr{mygostyle.Gap(outerGap), mygostyle.MinWidth(0)}
	if fillWidth {
		outerAttrs = append(outerAttrs, mygostyle.Width(mygostyle.Fill))
	}
	if w, ok := PropFloat(props, "width"); ok && w > 0 {
		outerAttrs = append(outerAttrs, mygostyle.Width(w))
	}
	if mw, ok := PropFloat(props, "minWidth"); ok && mw > 0 {
		outerAttrs = append(outerAttrs, mygostyle.MinWidth(mw))
	}
	if xw, ok := PropFloat(props, "maxWidth"); ok && xw > 0 {
		outerAttrs = append(outerAttrs, mygostyle.MaxWidth(xw))
	}
	if g, ok := PropFloat(props, "grow"); ok {
		outerAttrs = append(outerAttrs, mygostyle.Grow(g))
	}
	if sh, ok := PropFloat(props, "shrink"); ok {
		outerAttrs = append(outerAttrs, mygostyle.Shrink(sh))
	}

	// Render legend helper (usable at top or bottom).
	renderLegendRow := func() {
		ui.Dynamic(func() {
			activeIdx := state.activeSeries.Get()
			hidden := state.hiddenMask.Get()
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(5), mygostyle.Align(mygostyle.Center)).Children(func() {
				for _, sr := range allSeries {
					sr := sr
					lbl := sr.name
					if lbl == "" {
						lbl = sr.id
					}
					if lbl == "" {
						lbl = fmt.Sprintf("S%d", sr.index+1)
					}
					isActive := false
					isDimmed := false
					switch legendMode {
					case "toggle":
						isDimmed = (hidden & (uint64(1) << uint(sr.index))) != 0
						isActive = !isDimmed
					case "focus":
						isActive = activeIdx == sr.index
						isDimmed = activeIdx >= 0 && activeIdx != sr.index
					default: // "switch"
						isActive = activeIdx == sr.index
						isDimmed = !isActive
					}
					chipAttrs := []mygostyle.Attr{
						mygostyle.Align(mygostyle.Center),
						mygostyle.Gap(5),
						mygostyle.Padding(2.5, 7),
						mygostyle.Radius(6),
					}
					if legendInteractive {
						chipAttrs = append(chipAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
					}
					if isActive && legendMode != "toggle" {
						chipAttrs = append(chipAttrs, mygostyle.Background(sr.col.Alpha(0.13)))
					} else if legendInteractive {
						chipAttrs = append(chipAttrs, mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)))
					}
					dotSize := float32(6)
					dotCol := sr.col
					txtCol := st.pal.Text
					txtWeight := mygostyle.FontWeight(550)
					if isDimmed {
						dotSize = 5.5
						dotCol = sr.col.Alpha(0.55)
						txtCol = st.pal.TextMuted
						txtWeight = mygostyle.FontWeight(400)
					} else if isActive {
						txtWeight = mygostyle.FontWeight(600)
					}
					chip := ui.Row().Key(fmt.Sprintf("legend-%d", sr.index)).Style(chipAttrs...).Children(func() {
						ui.Box().Style(
							mygostyle.Width(dotSize),
							mygostyle.Height(dotSize),
							mygostyle.Radius(dotSize*0.5),
							mygostyle.Background(dotCol),
							mygostyle.NoShrink(true),
						)
						ui.Text(lbl).Style(
							mygostyle.FontSize(11),
							txtWeight,
							mygostyle.TextColor(txtCol),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					})
					if legendInteractive {
						chip.OnClick(func() {
							nextIdx := sr.index
							switch legendMode {
							case "toggle":
								bit := uint64(1) << uint(sr.index)
								nextMask := state.hiddenMask.Peek() ^ bit
								// Keep at least one series visible.
								allMask := (uint64(1) << uint(len(allSeries))) - 1
								if (nextMask & allMask) == allMask {
									return
								}
								state.hiddenMask.Set(nextMask)
								if (nextMask & bit) == 0 {
									state.activeSeries.Set(sr.index)
								}
							case "focus":
								if state.activeSeries.Peek() == sr.index {
									nextIdx = -1
								}
								state.activeSeries.Set(nextIdx)
							default: // "switch"
								if state.activeSeries.Peek() == sr.index {
									return
								}
								state.activeSeries.Set(sr.index)
							}
							// Clamp pinned index to the newly active series' point count.
							if pIdx := state.pinnedIndex.Peek(); pIdx >= 0 && nextIdx >= 0 && nextIdx < len(allSeries) {
								if pIdx >= len(allSeries[nextIdx].pts) {
									state.pinnedIndex.Set(-1)
									state.popoverOpen.Set(false)
								}
							}
							if n.OnSeriesChangeID != "" {
								arg := sr.id
								if arg == "" {
									arg = sr.name
								}
								if nextIdx < 0 {
									arg = ""
								}
								opts.fireActionArg(n.OnSeriesChangeID, arg)
							}
						})
					}
				}
			})
		})
	}

	// Render automatic trend summary header (selected series name, cumulative total, daily avg).
	renderSummaryHeader := func() {
		isEn := strings.HasPrefix(strings.ToLower(strings.TrimSpace(opts.Lang)), "en")
		totalLabel := chartModel.Summary.TotalLabel
		if totalLabel == "" {
			if isEn {
				totalLabel = "Total"
			} else {
				totalLabel = "累计"
			}
		}
		avgLabel := chartModel.Summary.AvgLabel
		if avgLabel == "" {
			if isEn {
				avgLabel = "Avg/d"
			} else {
				avgLabel = "日均"
			}
		}
		ui.Dynamic(func() {
			activeIdx := state.activeSeries.Get()
			hidden := state.hiddenMask.Get()
			geom := computeGeom(activeIdx, hidden)
			sr := allSeries[geom.primaryIdx]
			seriesName := sr.name
			if seriesName == "" {
				seriesName = sr.id
			}
			totalNum, avgNum, _ := chartModel.SeriesStats(geom.primaryIdx)
			totalText := chartModel.Summary.Total
			if totalText == "" {
				totalText = sr.total
			}
			if totalText == "" {
				totalText = chartModel.FormatValue(totalNum)
			}
			avgText := chartModel.Summary.Avg
			if avgText == "" {
				avgText = sr.avg
			}
			if avgText == "" {
				avgText = chartModel.FormatValue(avgNum)
			}

			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				if chartModel.Summary.ShowSeries && seriesName != "" {
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(5), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0)).Children(func() {
						ui.Box().Style(
							mygostyle.Width(6),
							mygostyle.Height(6),
							mygostyle.Radius(3),
							mygostyle.Background(sr.col),
							mygostyle.NoShrink(true),
						)
						ui.Text(seriesName).Style(
							mygostyle.FontSize(12),
							mygostyle.FontWeight(600),
							mygostyle.TextColor(st.pal.Text),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					})
				} else {
					ui.Spacer()
				}

				if chartModel.Summary.ShowTotal || chartModel.Summary.ShowAvg {
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8), mygostyle.NoShrink(true)).Children(func() {
						if chartModel.Summary.ShowTotal {
							ui.Row().Style(mygostyle.Align(mygostyle.Baseline), mygostyle.Gap(3)).Children(func() {
								ui.Text(totalLabel).Style(mygostyle.FontSize(10.5), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoWrap(true))
								ui.Text(totalText).Style(mygostyle.FontSize(12), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(st.pal.Text), mygostyle.NoWrap(true))
							})
						}
						if chartModel.Summary.ShowTotal && chartModel.Summary.ShowAvg {
							ui.Box().Style(mygostyle.Width(1), mygostyle.Height(10), mygostyle.Background(st.pal.Border), mygostyle.NoShrink(true))
						}
						if chartModel.Summary.ShowAvg {
							ui.Row().Style(mygostyle.Align(mygostyle.Baseline), mygostyle.Gap(3)).Children(func() {
								ui.Text(avgLabel).Style(mygostyle.FontSize(10.5), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoWrap(true))
								ui.Text(avgText).Style(mygostyle.FontSize(11.5), mygostyle.FontWeight(500), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(st.pal.TextMuted), mygostyle.NoWrap(true))
							})
						}
					})
				}
			})
		})
	}

	// Render plot area + hover crosshair + click popover + axis labels.
	plotInset := func(r ui.Rect) ui.Rect {
		if r.H < 44 || (!showEndDot && !showVertGrid && !showBlockGrid && !interactive) {
			return r
		}
		padX := float32(6)
		padTop := float32(8)
		padBottom := float32(6)
		if r.W <= padX*2+4 || r.H <= padTop+padBottom+4 {
			return r
		}
		return ui.Rect{X: r.X + padX, Y: r.Y + padTop, W: r.W - padX*2, H: r.H - padTop - padBottom}
	}

	// Map a data point (seriesIdx, ptIdx) to normalized [0..1] fractions inside plotInset.
	pointCoords := func(geom chartPlotGeom, sIdx, pIdx int) (fx, fy float32, ok bool) {
		if sIdx < 0 || sIdx >= len(allSeries) {
			return 0, 0, false
		}
		pts := allSeries[sIdx].pts
		if pIdx < 0 || pIdx >= len(pts) {
			return 0, 0, false
		}
		if kind == "bar" {
			fx = (float32(pIdx) + 0.5) / float32(len(pts))
			fy = clampF(float32((pts[pIdx].Y-geom.yMin)/geom.ySpan), 0.04, 1)
			return fx, fy, true
		}
		fx = float32((pts[pIdx].X - geom.xMin) / geom.xSpan)
		fy = float32((pts[pIdx].Y - geom.yMin) / geom.ySpan)
		return fx, fy, true
	}

	// Map a pointer X in plotBox local coordinates to the nearest point index on the primary series.
	nearestPoint := func(localX, boxW float32, geom chartPlotGeom) int {
		if boxW <= 1 || geom.primaryIdx < 0 || geom.primaryIdx >= len(allSeries) {
			return -1
		}
		pts := allSeries[geom.primaryIdx].pts
		if len(pts) == 0 {
			return -1
		}
		pr := plotInset(ui.Rect{X: 0, Y: 0, W: boxW, H: h})
		if pr.W <= 1 {
			return 0
		}
		frac := clampF((localX-pr.X)/pr.W, 0, 1)
		if kind == "bar" {
			idx := int(frac * float32(len(pts)))
			if idx >= len(pts) {
				idx = len(pts) - 1
			}
			if idx < 0 {
				idx = 0
			}
			return idx
		}
		best := 0
		bestDist := float32(math.MaxFloat32)
		for i, pt := range pts {
			fx := float32((pt.X - geom.xMin) / geom.xSpan)
			d := float32(math.Abs(float64(fx - frac)))
			if d < bestDist {
				bestDist = d
				best = i
			}
		}
		return best
	}

	outer := ui.Column().Key(stateKey).Style(outerAttrs...)
	outer.Children(func() {
		if showLegend && chartModel.Legend.Position == "top" {
			renderLegendRow()
		}
		if showSummary {
			renderSummaryHeader()
		}

		plotAttrs := []mygostyle.Attr{mygostyle.Height(h), mygostyle.Width(mygostyle.Fill)}
		if chartModel.XDomain.Set || chartModel.YDomain.Set {
			plotAttrs = append(plotAttrs, mygostyle.Overflow(mygostyle.Clip))
		}
		if interactive {
			plotAttrs = append(plotAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
		}
		plotBox := ui.Box().Key("plot").Style(plotAttrs...)
		plotSize := plotBox.Size()

		// Repaint plot canvas whenever interactive signals change.
		ui.Effect(func() {
			_ = state.activeSeries.Get()
			_ = state.hoverIndex.Get()
			_ = state.pinnedIndex.Get()
			_ = state.hiddenMask.Get()
			plotBox.Repaint()
		})

		plotBox.Draw(func(p *ui.Painter, outerR ui.Rect) {
			if outerR.W <= 1 || outerR.H <= 1 {
				return
			}
			r := plotInset(outerR)
			if r.W <= 1 || r.H <= 1 {
				return
			}
			activeIdx := state.activeSeries.Peek()
			hidden := state.hiddenMask.Peek()
			geom := computeGeom(activeIdx, hidden)
			primary := allSeries[geom.primaryIdx]

			// 0. Optional geometric micro-square block field ("blocks") with alive motion.
			if showBlockGrid {
				gridSpec := defaultPixelGridSpec(baseTh, primary.col)
				if chartModel.Grid.CellSize > 0 {
					gridSpec.CellSize = float32(chartModel.Grid.CellSize)
				}
				if chartModel.Grid.Gap > 0 {
					gridSpec.Gap = float32(chartModel.Grid.Gap)
				}
				motionMode := chartModel.Grid.Motion
				if chartModel.Motion.Set && chartModel.Motion.Mode != "" {
					motionMode = chartModel.Motion.Mode
				}
				if motionMode != "" {
					gridSpec.Motion = motionMode
				}
				gridSpec.Speed = chartSpeed
				gridSpec.Animate = chartAnimate
				if chartModel.Grid.FadeEdges != nil {
					gridSpec.FadeEdges = *chartModel.Grid.FadeEdges
				}
				if chartModel.Grid.BaseOpacity > 0 {
					gridSpec.BaseAlpha = float32(chartModel.Grid.BaseOpacity)
				}
				if chartModel.Grid.PeakOpacity > 0 {
					gridSpec.PeakAlpha = float32(chartModel.Grid.PeakOpacity)
				}
				if blockFillUnderCurve && kind != "bar" && len(primary.pts) >= 2 {
					pxs := make([]float32, len(primary.pts))
					pys := make([]float32, len(primary.pts))
					for i, pt := range primary.pts {
						pxs[i] = float32((pt.X - geom.xMin) / geom.xSpan)
						pys[i] = float32((pt.Y - geom.yMin) / geom.ySpan)
					}
					gridSpec.CurveYAt = samplePolylineY(pxs, pys)
				}
				PaintPixelGrid(p, r, gridSpec)
				// Quiet bottom baseline grounding the micro-square field.
				p.Line(r.X, r.Y+r.H, r.X+r.W, r.Y+r.H, 0.85, st.pal.Border)
			}

			// 1. Subtle horizontal grid (opt-in).
			if showHorizGrid {
				gridCol := st.pal.Border.Alpha(0.55)
				for _, frac := range []float32{0, 0.5, 1} {
					gy := chart.Y(r, frac)
					if chartModel.Grid.Dashed && frac > 0 {
						gp := (&ui.Path{}).MoveTo(r.X, gy).LineTo(r.X+r.W, gy).Dash(0, 2.5, 3.5)
						p.StrokePath(gp, 0.75, gridCol)
					} else {
						p.Line(r.X, gy, r.X+r.W, gy, 0.75, gridCol)
					}
				}
			}

			// 2. Vertical grid lines (aligned to clean data intervals).
			if showVertGrid {
				gridCol := st.pal.Border
				if baseTh.Dark {
					gridCol = st.pal.Border.Alpha(0.90)
				}
				vCount := chartModel.Grid.Count
				if vCount <= 0 {
					vCount = 5
					if len(primary.pts) >= 2 && len(primary.pts) <= 6 {
						vCount = len(primary.pts)
					}
				}
				if vCount < 2 {
					vCount = 2
				}
				for i := 0; i < vCount; i++ {
					fx := float32(i) / float32(vCount-1)
					gx := chart.X(r, fx)
					if chartModel.Grid.Dashed {
						gp := (&ui.Path{}).MoveTo(gx, r.Y).LineTo(gx, r.Y+r.H).Dash(0, 2, 3)
						p.StrokePath(gp, 0.85, gridCol)
					} else {
						p.Line(gx, r.Y, gx, r.Y+r.H, 0.85, gridCol)
					}
				}
				// Whisper-light bottom baseline grounding the vertical grid.
				p.Line(r.X, r.Y+r.H, r.X+r.W, r.Y+r.H, 0.85, st.pal.Border)
			}

			// 3. Optional reference line.
			if hasRef && refVal >= geom.yMin && refVal <= geom.yMax {
				ry := chart.Y(r, float32((refVal-geom.yMin)/geom.ySpan))
				refPath := (&ui.Path{}).MoveTo(r.X, ry).LineTo(r.X+r.W, ry).Dash(0, 4, 4)
				p.StrokePath(refPath, 1, refCol)
				if refLabel != "" {
					lbl := p.ShapeText(refLabel, mygostyle.Of(mygostyle.FontSize(9.5), mygostyle.FontFeatures("tnum")), 80)
					p.Text(lbl, r.X+r.W-lbl.Width-2, ry-lbl.Height-2, refCol)
				}
			}

			focusPtIdx := state.pinnedIndex.Peek()
			if focusPtIdx < 0 {
				focusPtIdx = state.hoverIndex.Peek()
			}

			// 4. Bar rendering.
			if kind == "bar" {
				nPts := len(primary.pts)
				if nPts == 0 {
					return
				}
				slotW := r.W / float32(nPts)
				barW := clampF(slotW*0.62, 3, 28)
				for i, pt := range primary.pts {
					norm := clampF(float32((pt.Y-geom.yMin)/geom.ySpan), 0.04, 1)
					bh := r.H * norm
					bx := r.X + float32(i)*slotW + (slotW-barW)/2
					by := r.Y + r.H - bh
					col := primary.col
					switch {
					case focusPtIdx == i:
						col = col.Mix(mygostyle.Hex("#FFFFFF"), 0.10)
					case focusPtIdx >= 0:
						col = col.Alpha(0.42)
					case i == nPts-1:
						col = col.Mix(mygostyle.Hex("#FFFFFF"), 0.08)
					default:
						col = col.Alpha(0.84)
					}
					p.Fill(ui.Rect{X: bx, Y: by, W: barW, H: bh}, col, clampF(barW/3, 2, 5))
				}
				if focusPtIdx >= 0 && focusPtIdx < nPts {
					cx := r.X + (float32(focusPtIdx)+0.5)*slotW
					p.Line(cx, r.Y, cx, r.Y+r.H, 0.9, primary.col.Alpha(0.32))
				}
				return
			}

			// 5. Line / Area / Trend / Sparkline rendering.
			// Draw dimmed non-focused series first in focus mode so primary sits cleanly on top.
			drawOrder := make([]int, 0, len(geom.visible))
			for _, sIdx := range geom.visible {
				if legendMode == "focus" && activeIdx >= 0 && sIdx == activeIdx {
					continue
				}
				drawOrder = append(drawOrder, sIdx)
			}
			if legendMode == "focus" && activeIdx >= 0 && activeIdx < len(allSeries) {
				drawOrder = append(drawOrder, activeIdx)
			}

			for orderPos, sIdx := range drawOrder {
				s := allSeries[sIdx]
				if len(s.pts) < 2 {
					if len(s.pts) == 1 {
						lx := chart.X(r, float32((s.pts[0].X-geom.xMin)/geom.xSpan))
						ly := chart.Y(r, float32((s.pts[0].Y-geom.yMin)/geom.ySpan))
						paintEndDot(p, lx, ly, endDotRadius, s.col, baseTh.Surface, chartModel.EndDot.Halo, endDotPulse && sIdx == geom.primaryIdx, chartSpeed)
					}
					continue
				}
				dimmed := legendMode == "focus" && activeIdx >= 0 && sIdx != activeIdx
				xs := make([]float32, len(s.pts))
				ys := make([]float32, len(s.pts))
				for i, pt := range s.pts {
					xs[i] = float32((pt.X - geom.xMin) / geom.xSpan)
					ys[i] = float32((pt.Y - geom.yMin) / geom.ySpan)
				}
				lineCol := s.col
				lineW := strokeW
				allowFill := s.hasFill && !dimmed && (len(drawOrder) == 1 || sIdx == geom.primaryIdx || orderPos == 0)
				if dimmed {
					lineCol = s.col.Alpha(0.24)
					lineW = max(1.2, strokeW*0.72)
				}
				if allowFill {
					fromA := s.fillFrom
					toA := s.fillTo
					if showBlockGrid && blockFillUnderCurve {
						// Keep the micro-square grid crisp under the curve with only a whisper glaze.
						fromA *= 0.30
						toA *= 0.30
					}
					p.FillPathGradient(chart.Area(r, xs, nil, ys, curveKind), ui.LinearGradient{
						From: s.col.Alpha(fromA), To: s.col.Alpha(toA), Angle: 180,
					})
				}
				path := chart.Line(r, xs, ys, curveKind)
				if s.dashed {
					path.Dash(0, 4, 4)
				}
				p.StrokePath(path, lineW, lineCol)

				if showEndDot && !dimmed && (sIdx == geom.primaryIdx || len(drawOrder) <= 2) {
					lx := chart.X(r, xs[len(xs)-1])
					ly := chart.Y(r, ys[len(ys)-1])
					paintEndDot(p, lx, ly, endDotRadius, s.col, baseTh.Surface, chartModel.EndDot.Halo, endDotPulse && sIdx == geom.primaryIdx, chartSpeed)
				}
			}

			// 6. Active hover / pinned crosshair & point marker.
			if focusPtIdx >= 0 {
				if fx, fy, ok := pointCoords(geom, geom.primaryIdx, focusPtIdx); ok {
					cx := chart.X(r, fx)
					cy := chart.Y(r, fy)
					guideCol := primary.col.Alpha(0.38)
					if state.pinnedIndex.Peek() < 0 {
						guideCol = st.pal.TextMuted.Alpha(0.35)
					}
					guidePath := (&ui.Path{}).MoveTo(cx, r.Y).LineTo(cx, r.Y+r.H).Dash(0, 2.5, 2.5)
					p.StrokePath(guidePath, 1, guideCol)

					// Secondary series markers at the same index when multiple series are visible.
					for _, sIdx := range geom.visible {
						if sIdx == geom.primaryIdx {
							continue
						}
						if sfx, sfy, okS := pointCoords(geom, sIdx, focusPtIdx); okS {
							scx := chart.X(r, sfx)
							scy := chart.Y(r, sfy)
							p.FillPath((&ui.Path{}).Circle(scx, scy, 3.2), baseTh.Surface)
							p.FillPath((&ui.Path{}).Circle(scx, scy, 2.1), allSeries[sIdx].col)
						}
					}

					// Primary emphasized marker.
					markerR := endDotRadius + 0.7
					p.FillPath((&ui.Path{}).Circle(cx, cy, markerR+3.4), primary.col.Alpha(0.20))
					p.FillPath((&ui.Path{}).Circle(cx, cy, markerR+1.2), baseTh.Surface)
					p.FillPath((&ui.Path{}).Circle(cx, cy, markerR), primary.col)
				}
			}
		})

		// Interactive hover scrubbing, click popover pinning, and keyboard support.
		if interactive {
			// Watch popoverOpen closing (outside press / Escape) to clear pinnedIndex cleanly.
			ui.Watch(func() bool { return state.popoverOpen.Get() }, func(open, prev bool) {
				if prev && !open {
					if p := state.pinnedIndex.Peek(); p >= 0 {
						state.lastDismissed = p
						state.lastDismissedAt = time.Now()
						state.pinnedIndex.Set(-1)
					}
				}
			})

			plotBox.OnHover(func(in bool) {
				if !in {
					state.hoverIndex.Set(-1)
					if chartModel.PopoverTrigger == "hover" {
						state.pinnedIndex.Set(-1)
						state.popoverOpen.Set(false)
					}
				}
			})

			plotBox.OnPointerMove(func(x, _ float32) {
				boxW := plotSize.Peek().Width
				if boxW <= 1 {
					return
				}
				geom := computeGeom(state.activeSeries.Peek(), state.hiddenMask.Peek())
				idx := nearestPoint(x, boxW, geom)
				if idx < 0 {
					return
				}
				if state.hoverIndex.Peek() != idx {
					state.hoverIndex.Set(idx)
				}
				if chartModel.PopoverTrigger == "hover" {
					if state.pinnedIndex.Peek() != idx {
						state.pinnedIndex.Set(idx)
					}
					if !state.popoverOpen.Peek() {
						state.popoverOpen.Set(true)
					}
				}
			})

			plotBox.Focusable().OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				geom := computeGeom(state.activeSeries.Peek(), state.hiddenMask.Peek())
				if geom.primaryIdx < 0 || geom.primaryIdx >= len(allSeries) {
					return false
				}
				nPts := len(allSeries[geom.primaryIdx].pts)
				if nPts == 0 {
					return false
				}
				cur := state.pinnedIndex.Peek()
				if cur < 0 {
					cur = state.hoverIndex.Peek()
				}
				switch k.Key {
				case ui.KeyLeft:
					next := nPts - 1
					if cur > 0 {
						next = cur - 1
					} else if cur == 0 {
						next = 0
					}
					state.pinnedIndex.Set(next)
					state.popoverOpen.Set(true)
					return true
				case ui.KeyRight:
					next := 0
					if cur >= 0 && cur < nPts-1 {
						next = cur + 1
					} else if cur >= nPts-1 {
						next = nPts - 1
					}
					state.pinnedIndex.Set(next)
					state.popoverOpen.Set(true)
					return true
				case ui.KeyEnter, ui.KeySpace:
					if state.popoverOpen.Peek() {
						state.pinnedIndex.Set(-1)
						state.popoverOpen.Set(false)
					} else {
						target := cur
						if target < 0 {
							target = nPts - 1
						}
						state.pinnedIndex.Set(target)
						state.popoverOpen.Set(true)
					}
					return true
				}
				return false
			})

			plotBox.DragAxis(mygostyle.Horizontal).OnPointer(func(e ui.PointerEvent) {
				boxW := plotSize.Peek().Width
				if boxW <= 1 {
					return
				}
				geom := computeGeom(state.activeSeries.Peek(), state.hiddenMask.Peek())
				idx := nearestPoint(e.X, boxW, geom)
				if idx < 0 {
					return
				}
				switch e.Kind {
				case ui.PointerMove:
					if state.hoverIndex.Peek() != idx {
						state.hoverIndex.Set(idx)
					}
					if chartModel.PopoverTrigger == "hover" {
						if state.pinnedIndex.Peek() != idx {
							state.pinnedIndex.Set(idx)
						}
						if !state.popoverOpen.Peek() {
							state.popoverOpen.Set(true)
						}
					}
				case ui.PointerPress:
					if e.Button != 0 {
						return
					}
					wasOpenAt := -1
					if state.popoverOpen.Peek() {
						wasOpenAt = state.pinnedIndex.Peek()
					} else if p := state.pinnedIndex.Peek(); p >= 0 {
						wasOpenAt = p
					} else if state.lastDismissed >= 0 && time.Since(state.lastDismissedAt) < 120*time.Millisecond {
						wasOpenAt = state.lastDismissed
					}
					if wasOpenAt == idx {
						state.lastDismissed = -1
						state.pinnedIndex.Set(-1)
						state.popoverOpen.Set(false)
					} else {
						state.lastDismissed = -1
						state.pinnedIndex.Set(idx)
						state.popoverOpen.Set(true)
					}
					if n.OnChangeID != "" && geom.primaryIdx >= 0 && geom.primaryIdx < len(allSeries) {
						sr := allSeries[geom.primaryIdx]
						if idx < len(sr.pts) {
							pt := sr.pts[idx]
							opts.fireActionArg(n.OnChangeID, map[string]any{
								"index":       idx,
								"x":           pt.X,
								"y":           pt.Y,
								"label":       chartModel.PointLabel(geom.primaryIdx, idx),
								"seriesIndex": geom.primaryIdx,
								"seriesName":  sr.name,
								"seriesId":    sr.id,
							})
						}
					}
				}
			})

			plotBox.Children(func() {
				// Subtle live hover readout pill when hovering (and click popover is closed).
				if chartModel.PopoverTrigger == "click" {
					ui.Dynamic(func() {
						if state.popoverOpen.Get() {
							return
						}
						hIdx := state.hoverIndex.Get()
						if hIdx < 0 {
							return
						}
						boxSz := plotSize.Get()
						if boxSz.Width <= 4 {
							return
						}
						geom := computeGeom(state.activeSeries.Get(), state.hiddenMask.Get())
						fx, _, ok := pointCoords(geom, geom.primaryIdx, hIdx)
						if !ok {
							return
						}
						sr := allSeries[geom.primaryIdx]
						if hIdx >= len(sr.pts) {
							return
						}
						pt := sr.pts[hIdx]
						lbl := chartModel.PointLabel(geom.primaryIdx, hIdx)
						valStr := chartModel.FormatValue(pt.Y)
						pillText := valStr
						if lbl != "" {
							pillText = lbl + " · " + valStr
						}
						pr := plotInset(ui.Rect{X: 0, Y: 0, W: boxSz.Width, H: h})
						px := pr.X + fx*pr.W
						alignRight := px > boxSz.Width*0.62
						pillBg := mygostyle.Hex("#FFFFFF").Alpha(0.94)
						if baseTh.Dark {
							pillBg = mygostyle.Hex("#242428").Alpha(0.95)
						}
						attrs := []mygostyle.Attr{
							mygostyle.Position(mygostyle.Absolute),
							mygostyle.Top(2),
							mygostyle.Padding(2, 6),
							mygostyle.Radius(5),
							mygostyle.Background(pillBg),
							mygostyle.BorderWidth(1),
							mygostyle.BorderColor(st.pal.Border),
							mygostyle.Align(mygostyle.Center),
							mygostyle.Gap(4),
						}
						if alignRight {
							rightOff := max(float32(2), boxSz.Width-px+6)
							attrs = append(attrs, mygostyle.Right(rightOff))
						} else {
							leftOff := clampF(px+6, 2, max(2, boxSz.Width-100))
							attrs = append(attrs, mygostyle.Left(leftOff))
						}
						ui.Row().Style(attrs...).Children(func() {
							ui.Box().Style(mygostyle.Width(5), mygostyle.Height(5), mygostyle.Radius(2.5), mygostyle.Background(sr.col))
							ui.Text(pillText).Style(
								mygostyle.FontSize(10),
								mygostyle.FontWeight(550),
								mygostyle.FontFeatures("tnum"),
								mygostyle.TextColor(st.pal.Text),
								mygostyle.NoWrap(true),
							)
						})
					})
				}

				// Dynamic point anchor positioned directly over the clicked point for ui.PopoverBase.
				pinAnchor := ui.Box().Key("pin-anchor").Style(
					mygostyle.Position(mygostyle.Absolute),
					mygostyle.Width(10),
					mygostyle.Height(10),
					mygostyle.Dynamic(func() mygostyle.Attr {
						pIdx := state.pinnedIndex.Get()
						boxSz := plotSize.Get()
						if pIdx < 0 || boxSz.Width <= 1 {
							return mygostyle.Of(mygostyle.Left(0), mygostyle.Top(0))
						}
						geom := computeGeom(state.activeSeries.Get(), state.hiddenMask.Get())
						fx, fy, ok := pointCoords(geom, geom.primaryIdx, pIdx)
						if !ok {
							return mygostyle.Of(mygostyle.Left(0), mygostyle.Top(0))
						}
						pr := plotInset(ui.Rect{X: 0, Y: 0, W: boxSz.Width, H: h})
						cx := chart.X(pr, fx)
						cy := chart.Y(pr, fy)
						return mygostyle.Of(mygostyle.Left(cx-5), mygostyle.Top(cy-5))
					}),
				)

				// Floating click popover with Paper & Ink elevation + custom VDOM or structured breakdown content.
				ui.PopoverBase(pinAnchor, state.popoverOpen, func(panel ui.Element) {
					popBg := mygostyle.Hex("#FFFFFF")
					popBorder := mygostyle.RGBA(28, 25, 23, 0.14)
					popShadow := mygostyle.BoxShadow{X: 0, Y: 6, Blur: 20, Color: mygostyle.RGBA(28, 25, 23, 0.15)}
					if baseTh.Dark {
						popBg = mygostyle.Hex("#242428")
						popBorder = mygostyle.RGBA(255, 255, 255, 0.14)
						popShadow = mygostyle.BoxShadow{X: 0, Y: 8, Blur: 22, Color: mygostyle.RGBA(0, 0, 0, 0.42)}
					}
					panel.Style(
						mygostyle.Background(popBg),
						mygostyle.BorderWidth(1),
						mygostyle.BorderColor(popBorder),
						mygostyle.Radius(10),
						mygostyle.Padding(9, 11),
						mygostyle.MinWidth(148),
						mygostyle.MaxWidth(252),
						mygostyle.Shadow(popShadow),
					)
					popPal := st.pal.WithSurface(popBg)
					popState := renderState{pal: popPal, rawColor: st.rawColor, scrollSeq: st.scrollSeq, imgSeq: st.imgSeq, chartSeq: st.chartSeq}

					ui.Dynamic(func() {
						pIdx := state.pinnedIndex.Get()
						if pIdx < 0 {
							return
						}
						activeIdx := state.activeSeries.Get()
						hidden := state.hiddenMask.Get()
						geom := computeGeom(activeIdx, hidden)
						renderChartPopoverContent(n, chartModel, allSeries, geom, pIdx, th, opts, popState, baseTh)
					})
				}, ui.Placement{Side: ui.SideTop, Align: mygostyle.Center, Offset: 10})
			})
		}

		// Start & End Date Axis Row (首尾日期).
		if showAxes {
			ui.Dynamic(func() {
				geom := computeGeom(state.activeSeries.Get(), state.hiddenMask.Get())
				startLbl, endLbl := chartModel.AxisStartEnd(geom.primaryIdx)
				if startLbl == "" && endLbl == "" {
					return
				}
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, 2), mygostyle.Align(mygostyle.Center)).Children(func() {
					if startLbl != "" {
						ui.Text(startLbl).Style(mygostyle.FontSize(10), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoWrap(true))
					}
					ui.Spacer()
					if endLbl != "" && endLbl != startLbl {
						ui.Text(endLbl).Style(mygostyle.FontSize(10), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoWrap(true))
					}
				})
			})
		}

		if showLegend && chartModel.Legend.Position != "top" {
			renderLegendRow()
		}
	})
}

func paintEndDot(p *ui.Painter, x, y, r float32, col, surface mygostyle.Color, halo, pulse bool, speed float64) {
	if pulse && !p.Preferences().ReduceMotion {
		p.AnimationFrameRate(20)
		if speed <= 0 {
			speed = 1.0
		}
		sec := (float64(p.Now().UnixNano()) / 1e9) * speed
		phase := float32(math.Mod(sec*0.55, 1.0))
		ringR := r + 2.2 + phase*5.2
		ringA := (1 - phase) * (1 - phase) * 0.34
		if ringA > 0.015 {
			p.StrokePath((&ui.Path{}).Circle(x, y, ringR), 1.15, col.Alpha(ringA))
		}
		breath := float32(0.5 + 0.5*math.Sin(sec*2.6))
		if halo {
			p.FillPath((&ui.Path{}).Circle(x, y, r+2.6+breath*1.4), col.Alpha(0.14+0.12*breath))
		}
	} else if halo {
		p.FillPath((&ui.Path{}).Circle(x, y, r+3.2), col.Alpha(0.18))
	}
	p.FillPath((&ui.Path{}).Circle(x, y, r+1.2), surface)
	p.FillPath((&ui.Path{}).Circle(x, y, r), col)
}

func renderChartPopoverContent(
	n *bar.Node,
	model controlmodel.Chart,
	allSeries []resolvedChartSeries,
	geom chartPlotGeom,
	pIdx int,
	th Theme,
	opts RenderOptions,
	popState renderState,
	baseTh Theme,
) {
	// 1. Custom VDOM tooltip node (series-specific first, then point-level fallback).
	if len(n.ChartTooltips) > 0 {
		if custom := n.ChartTooltips[fmt.Sprintf("%d:%d", geom.primaryIdx, pIdx)]; custom != nil {
			renderNodeWith(custom, th, opts, popState)
			return
		}
		if custom := n.ChartTooltips[fmt.Sprintf("%d", pIdx)]; custom != nil {
			renderNodeWith(custom, th, opts, popState)
			return
		}
	}

	// 2. Structured tooltip object (point-level first, then chart-level tooltips array).
	var tip *controlmodel.ChartTooltip
	if geom.primaryIdx >= 0 && geom.primaryIdx < len(allSeries) {
		pts := allSeries[geom.primaryIdx].pts
		if pIdx < len(pts) && pts[pIdx].Tooltip != nil {
			tip = pts[pIdx].Tooltip
		}
	}
	if tip == nil && pIdx < len(model.Tooltips) && model.Tooltips[pIdx] != nil {
		tip = model.Tooltips[pIdx]
	}

	if tip != nil {
		if tip.Text != "" && tip.Title == "" && len(tip.Items) == 0 && tip.Value == "" {
			ui.Text(tip.Text).Style(
				mygostyle.FontSize(11.5),
				mygostyle.FontFeatures("tnum"),
				mygostyle.TextColor(popState.pal.Text),
				mygostyle.Wrap(true),
			)
			return
		}
		title := tip.Title
		if title == "" {
			title = model.PointLabel(geom.primaryIdx, pIdx)
		}
		valText := tip.Value
		if valText == "" && len(tip.Items) == 0 && geom.primaryIdx >= 0 && geom.primaryIdx < len(allSeries) && pIdx < len(allSeries[geom.primaryIdx].pts) {
			valText = model.FormatValue(allSeries[geom.primaryIdx].pts[pIdx].Y)
		}
		palette := chartArchivalPalette(baseTh.Dark)
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6)).Children(func() {
			if title != "" || tip.Subtitle != "" || valText != "" {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
					ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
						if title != "" {
							ui.Text(title).Style(mygostyle.FontSize(11.5), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(popState.pal.Text), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
						}
						if tip.Subtitle != "" {
							ui.Text(tip.Subtitle).Style(mygostyle.FontSize(10), mygostyle.TextColor(popState.pal.TextMuted), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
						}
					})
					if valText != "" {
						ui.Text(valText).Style(mygostyle.FontSize(12), mygostyle.FontWeight(650), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(popState.pal.Text), mygostyle.NoWrap(true))
					}
				})
			}
			if len(tip.Items) > 0 {
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(popState.pal.Border))
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
					for i, item := range tip.Items {
						dotCol := palette[i%len(palette)]
						if item.Color != "" {
							dotCol = th.Resolve(item.Color, colortheme.RoleAccent, popState.pal, popState.rawColor, dotCol)
						}
						valCol := popState.pal.Text
						if item.Tone != "" {
							valCol = th.Resolve(item.Tone, colortheme.RoleText, popState.pal, popState.rawColor, valCol)
						}
						itemVal := item.Value
						if itemVal == "" && item.HasRaw {
							itemVal = model.FormatValue(item.RawValue)
						}
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
							ui.Box().Style(mygostyle.Width(6), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Background(dotCol), mygostyle.NoShrink(true))
							ui.Text(item.Label).Style(mygostyle.FontSize(11), mygostyle.TextColor(popState.pal.TextMuted), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
							if item.Share != "" {
								ui.Text(item.Share).Style(mygostyle.FontSize(10), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoWrap(true))
							}
							ui.Text(itemVal).Style(mygostyle.FontSize(11.5), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(valCol), mygostyle.NoWrap(true))
						})
					}
				})
			}
			if tip.Footer != "" {
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(popState.pal.Border))
				ui.Text(tip.Footer).Style(mygostyle.FontSize(10), mygostyle.TextColor(baseTh.TextFaint), mygostyle.Wrap(true))
			}
		})
		return
	}

	// 3. Default native readout: date header + visible series values.
	dateLbl := model.PointLabel(geom.primaryIdx, pIdx)
	if dateLbl == "" {
		dateLbl = fmt.Sprintf("#%d", pIdx+1)
	}
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(5)).Children(func() {
		ui.Text(dateLbl).Style(mygostyle.FontSize(11), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(popState.pal.Text), mygostyle.SingleLine(true))
		ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(popState.pal.Border))
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(3.5)).Children(func() {
			for _, sIdx := range geom.visible {
				sr := allSeries[sIdx]
				if pIdx >= len(sr.pts) {
					continue
				}
				sName := sr.name
				if sName == "" {
					sName = sr.id
				}
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
					ui.Box().Style(mygostyle.Width(6), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Background(sr.col), mygostyle.NoShrink(true))
					if sName != "" {
						ui.Text(sName).Style(mygostyle.FontSize(11), mygostyle.TextColor(popState.pal.TextMuted), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
					} else {
						ui.Spacer()
					}
					ui.Text(model.FormatValue(sr.pts[pIdx].Y)).Style(mygostyle.FontSize(11.5), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(popState.pal.Text), mygostyle.NoWrap(true))
				})
			}
		})
	})
}
