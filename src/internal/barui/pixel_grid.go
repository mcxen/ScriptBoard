package barui

import (
	"math"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

// PixelGridSpec configures the geometric micro-square grid and alive motion
// engine shared by standalone PixelGrid nodes, container patterns, and Chart
// block-grid trend backdrops.
type PixelGridSpec struct {
	CellSize            float32
	Gap                 float32
	Radius              float32
	Color               mygostyle.Color
	AccentColor         mygostyle.Color
	BaseAlpha           float32
	PeakAlpha           float32
	UnderCurveBaseAlpha float32
	UnderCurvePeakAlpha float32
	Motion              string  // "shimmer" | "twinkle" | "scan" | "pulse" | "none"
	Speed               float64 // 0.2..4.0
	FadeEdges           bool
	Clearing            bool
	Animate             bool
	// CurveYAt optionally maps normalized horizontal coordinate fx in [0, 1]
	// to normalized curve height fy in [0, 1] (0=bottom, 1=top). When set,
	// blocks underneath the curve illuminate in AccentColor with a crisp crest.
	CurveYAt func(fx float32) float32
}

// NormalizePixelGridMotion canonicalizes a square-grid motion mode name.
func NormalizePixelGridMotion(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "shimmer", "wave", "diagonal", "alive":
		return "shimmer"
	case "twinkle", "spark", "flicker", "random":
		return "twinkle"
	case "scan", "sweep", "scanner":
		return "scan"
	case "pulse", "breathe":
		return "pulse"
	case "none", "static", "off", "false":
		return "none"
	default:
		return "shimmer"
	}
}

func defaultPixelGridSpec(th Theme, accent mygostyle.Color) PixelGridSpec {
	base := float32(0.055)
	peak := float32(0.24)
	underBase := float32(0.085)
	underPeak := float32(0.36)
	if th.Dark {
		base = 0.08
		peak = 0.34
		underBase = 0.11
		underPeak = 0.46
	}
	if accent.A == 0 {
		accent = th.Accent
	}
	return PixelGridSpec{
		CellSize:            3,
		Gap:                 3,
		Radius:              0.5,
		Color:               th.Text,
		AccentColor:         accent,
		BaseAlpha:           base,
		PeakAlpha:           peak,
		UnderCurveBaseAlpha: underBase,
		UnderCurvePeakAlpha: underPeak,
		Motion:              "shimmer",
		Speed:               1.0,
		FadeEdges:           true,
		Animate:             true,
	}
}

// cellHash01 returns a deterministic pseudo-random float in [0, 1) for (col, row)
// with zero allocations.
func cellHash01(col, row int) float64 {
	h := uint32(col*73856093) ^ uint32(row*19349663) ^ 0x9e3779b9
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	h ^= h >> 16
	return float64(h&0xFFFF) / 65536.0
}

// PaintPixelGrid renders a restrained geometric micro-square field with
// optional alive motion (diagonal shimmer, deterministic per-cell twinkle,
// horizontal telemetry scan, or ambient pulse) and optional trend-curve masking.
func PaintPixelGrid(p *ui.Painter, r ui.Rect, spec PixelGridSpec) {
	if r.W <= 2 || r.H <= 2 {
		return
	}
	cell := spec.CellSize
	if cell <= 0 {
		cell = 3
	}
	cell = clampF(cell, 2, 10)

	gap := spec.Gap
	if gap <= 0 {
		gap = 3
	}
	gap = clampF(gap, 1, 14)

	step := cell + gap
	cols := int((r.W + gap) / step)
	rows := int((r.H + gap) / step)
	if cols < 1 || rows < 1 {
		return
	}

	// Keep frame cost bounded even on oversized panels.
	const maxCells = 1600
	if cols*rows > maxCells {
		scale := float32(math.Sqrt(float64(cols*rows) / float64(maxCells)))
		step *= scale
		gap = max(1, step-cell)
		cols = max(1, int((r.W+gap)/step))
		rows = max(1, int((r.H+gap)/step))
	}

	rad := clampF(spec.Radius, 0, cell/2)
	speed := spec.Speed
	if speed <= 0 {
		speed = 1.0
	}
	speed = math.Max(0.2, math.Min(4.0, speed))

	motion := NormalizePixelGridMotion(spec.Motion)
	live := spec.Animate && motion != "none" && !p.Preferences().ReduceMotion
	var sec float64
	if live {
		p.AnimationFrameRate(20)
		sec = (float64(p.Now().UnixNano()) / 1e9) * speed
	} else {
		// Deterministic pleasing phase for static snapshots & Reduce Motion.
		sec = 0.65
	}

	baseCol := spec.Color
	if baseCol.A == 0 {
		baseCol = mygostyle.Hex("#181715")
	}
	accentCol := spec.AccentColor
	if accentCol.A == 0 {
		accentCol = baseCol
	}

	baseA := clampF(spec.BaseAlpha, 0, 1)
	peakA := clampF(spec.PeakAlpha, baseA, 1)
	underBaseA := clampF(spec.UnderCurveBaseAlpha, 0, 1)
	underPeakA := clampF(spec.UnderCurvePeakAlpha, underBaseA, 1)

	totalW := float32(cols)*step - gap
	totalH := float32(rows)*step - gap
	startX := r.X + (r.W-totalW)/2
	startY := r.Y + (r.H-totalH)/2

	// Precompute sweep positions per frame.
	shimmerPos := float32(math.Mod(sec*0.36, 1.8) - 0.4)
	scanPos := float32(math.Mod(sec*0.42, 1.5) - 0.25)
	ambientBreath := float32(0.5 + 0.5*math.Sin(sec*1.7))

	for c := 0; c < cols; c++ {
		fx := float32(0.5)
		if cols > 1 {
			fx = float32(c) / float32(cols-1)
		}
		edgeX := float32(1)
		if spec.FadeEdges && cols >= 6 {
			d := min(fx, 1-fx)
			if d < 0.14 {
				edgeX = clampF(d/0.14, 0.25, 1)
			}
		}

		hasCurve := spec.CurveYAt != nil
		curveY := float32(-1)
		if hasCurve {
			curveY = clampF(spec.CurveYAt(fx), 0, 1)
		}

		cx := startX + float32(c)*step
		for row := 0; row < rows; row++ {
			fyTop := float32(0.5)
			if rows > 1 {
				fyTop = float32(row) / float32(rows-1)
			}
			// Normalized Y from bottom (0) to top (1) matching chart coordinates.
			fy := 1 - fyTop

			edge := edgeX
			if spec.FadeEdges && rows >= 5 {
				d := min(fyTop, 1-fyTop)
				if d < 0.16 {
					edge *= clampF(d/0.16, 0.28, 1)
				}
			}
			if spec.Clearing {
				// Soft OpenCode-style elliptical clearing around the primary text zone.
				dx := (fx - 0.38) / 0.36
				dy := (fyTop - 0.50) / 0.44
				dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
				if dist < 1 {
					edge *= clampF(0.28+0.72*dist*dist, 0.28, 1)
				}
			}

			// Compute alive energy w in [0, 1] according to motion mode.
			var w float32
			switch motion {
			case "none":
				w = 0.18
			case "shimmer":
				// 105° diagonal light band + quiet per-cell organic micro-twinkle.
				diag := fx*0.86 + fyTop*0.26
				dist := float32(math.Abs(float64(diag - shimmerPos)))
				band := clampF(1-dist/0.24, 0, 1)
				band = band * band * (3 - 2*band)
				h0 := cellHash01(c, row)
				tw := float32(0.5 + 0.5*math.Sin(sec*(1.5+h0*1.9)+h0*6.28318))
				// Only a crisp subset of cells glints softly at any moment.
				tw = tw * tw * tw
				w = clampF(band*0.76+tw*0.36, 0, 1)
			case "twinkle":
				h0 := cellHash01(c, row)
				h1 := cellHash01(c+17, row+31)
				s0 := math.Sin(sec*(1.35+h0*2.1) + h1*6.28318)
				if s0 > 0 {
					w = float32(s0 * s0 * s0)
				}
			case "scan":
				dist := fx - scanPos
				if dist <= 0 && dist > -0.34 {
					// Crisp forward head with trailing fade behind scan line.
					t := 1 + dist/0.34
					w = t * t
				} else if dist > 0 && dist < 0.06 {
					t := 1 - dist/0.06
					w = t * 0.75
				}
				h0 := cellHash01(c, row)
				w = clampF(w*(0.68+0.32*float32(h0)), 0, 1)
			case "pulse":
				h0 := cellHash01(c, row)
				local := float32(0.5 + 0.5*math.Sin(sec*1.7+h0*1.6))
				w = clampF(ambientBreath*0.55+local*0.45, 0, 1)
			}

			cy := startY + float32(row)*step
			var col mygostyle.Color
			var alpha float32

			if hasCurve && fy <= curveY+0.025 {
				// Underneath (and along the crest of) the trend line: illuminate in series accent.
				depth := clampF((curveY-fy)/max(curveY, 0.25), 0, 1)
				vertWeight := 1 - depth*0.62
				crestBoost := float32(0)
				if math.Abs(float64(curveY-fy)) < 0.085 {
					crestBoost = 0.22
				}
				eff := clampF(w*(0.65+0.35*vertWeight)+crestBoost, 0, 1)
				alpha = (underBaseA + (underPeakA-underBaseA)*eff) * (0.45 + 0.55*vertWeight) * edge
				col = accentCol
			} else if hasCurve {
				// Above the curve: whisper-quiet neutral architectural grid.
				alpha = (baseA*0.75 + (peakA-baseA)*0.40*w) * edge
				col = baseCol
			} else {
				alpha = (baseA + (peakA-baseA)*w) * edge
				col = baseCol
				if accentCol != baseCol && w > 0.45 {
					col = baseCol.Mix(accentCol, clampF((w-0.45)/0.55, 0, 1))
				}
			}

			if alpha < 0.012 {
				continue
			}
			p.Fill(ui.Rect{X: cx, Y: cy, W: cell, H: cell}, col.Alpha(alpha), rad)
		}
	}
}

// pixelGridMaterial paints an optional base fill + animated micro-square grid
// inside any rounded container behind its children.
type pixelGridMaterial struct {
	bg   mygostyle.Color
	spec PixelGridSpec
}

func (m pixelGridMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if m.bg.A > 0 {
		p.FillRadii(box, radii, m.bg)
	}
	PaintPixelGrid(p, box, m.spec)
	if m.spec.Animate && NormalizePixelGridMotion(m.spec.Motion) != "none" && !p.Preferences().ReduceMotion {
		p.RepaintNext()
	}
}

func parsePixelGridSpecFromMap(props map[string]any, th Theme, st renderState) PixelGridSpec {
	baseTh := st.themeFor(th)
	spec := defaultPixelGridSpec(baseTh, baseTh.Accent)
	if props == nil {
		return spec
	}
	if v, ok := PropFloat(props, "cellSize"); ok && v > 0 {
		spec.CellSize = clampF(v, 2, 10)
	} else if v, ok := PropFloat(props, "size"); ok && v > 0 {
		spec.CellSize = clampF(v, 2, 10)
	}
	if v, ok := PropFloat(props, "gap"); ok && v > 0 {
		spec.Gap = clampF(v, 1, 14)
	}
	if v, ok := PropFloat(props, "cellRadius"); ok && v >= 0 {
		spec.Radius = v
	}
	if cs, ok := PropString(props, "color"); ok && strings.TrimSpace(cs) != "" {
		col := th.Resolve(cs, colortheme.RoleAccent, st.pal, st.rawColor, spec.Color)
		spec.Color = col
		spec.AccentColor = col
	}
	if cs, ok := PropString(props, "accentColor"); ok && strings.TrimSpace(cs) != "" {
		spec.AccentColor = th.Resolve(cs, colortheme.RoleAccent, st.pal, st.rawColor, spec.AccentColor)
	}
	if v, ok := PropFloat(props, "baseOpacity"); ok && v >= 0 {
		spec.BaseAlpha = clampF(v, 0, 1)
	}
	if v, ok := PropFloat(props, "peakOpacity"); ok && v >= 0 {
		spec.PeakAlpha = clampF(v, 0, 1)
	}
	if m, ok := PropString(props, "motion"); ok && strings.TrimSpace(m) != "" {
		spec.Motion = NormalizePixelGridMotion(m)
	} else if m, ok := PropString(props, "animation"); ok && strings.TrimSpace(m) != "" {
		spec.Motion = NormalizePixelGridMotion(m)
	}
	if v, ok := PropFloat(props, "speed"); ok && v > 0 {
		spec.Speed = float64(v)
	}
	spec.FadeEdges = propBool(props, "fadeEdges", spec.FadeEdges)
	spec.Clearing = propBool(props, "clearing", spec.Clearing)
	spec.Animate = propBool(props, "animate", spec.Animate)
	return spec
}

// parseContainerPattern inspects a container's optional `pattern` prop
// (`"blocks"` / `"shimmer"` / `"twinkle"` / `"scan"` / `{ type, motion, ... }`)
// and returns the resolved PixelGridSpec when enabled.
func parseContainerPattern(props map[string]any, th Theme, st renderState) (PixelGridSpec, bool) {
	if props == nil {
		return PixelGridSpec{}, false
	}
	raw, exists := props["pattern"]
	if !exists || raw == nil {
		return PixelGridSpec{}, false
	}
	baseTh := st.themeFor(th)
	spec := defaultPixelGridSpec(baseTh, baseTh.Accent)
	switch v := raw.(type) {
	case bool:
		if !v {
			return PixelGridSpec{}, false
		}
		return spec, true
	case string:
		key := strings.ToLower(strings.TrimSpace(v))
		switch key {
		case "", "none", "off", "false":
			return PixelGridSpec{}, false
		case "blocks", "pixel", "pixels", "pixel-grid", "squares", "grid", "shimmer", "grid-shimmer":
			spec.Motion = "shimmer"
			return spec, true
		case "twinkle", "blocks-twinkle":
			spec.Motion = "twinkle"
			return spec, true
		case "scan", "blocks-scan":
			spec.Motion = "scan"
			return spec, true
		case "pulse", "blocks-pulse":
			spec.Motion = "pulse"
			return spec, true
		case "static", "blocks-static":
			spec.Motion = "none"
			spec.Animate = false
			return spec, true
		default:
			return PixelGridSpec{}, false
		}
	case map[string]any:
		if kind, ok := PropString(v, "type"); ok {
			k := strings.ToLower(strings.TrimSpace(kind))
			if k == "none" || k == "off" || k == "false" {
				return PixelGridSpec{}, false
			}
		}
		return parsePixelGridSpecFromMap(v, th, st), true
	default:
		return PixelGridSpec{}, false
	}
}

func renderPixelGrid(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	spec := parsePixelGridSpecFromMap(props, th, st)

	el := ui.Column()
	el, childPal := applyBoxProps(el, props, th, st, n.OnClickID != "")
	var attrs []mygostyle.Attr
	if _, hasW := PropFloat(props, "width"); !hasW && !propBool(props, "fill", false) && !propBool(props, "fillWidth", false) {
		attrs = append(attrs, mygostyle.Width(mygostyle.Fill))
	}
	if _, hasH := PropFloat(props, "height"); !hasH && len(n.Children) == 0 && !propBool(props, "fill", false) && !propBool(props, "fillHeight", false) {
		attrs = append(attrs, mygostyle.Height(48))
	}
	if len(attrs) > 0 {
		el = el.Style(attrs...)
	}

	var bg mygostyle.Color
	if bs, ok := PropString(props, "background"); ok {
		bg = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, mygostyle.Transparent)
	} else if ts, ok := panelTintProp(props); ok {
		bg = parseTintColor(ts, th, mygostyle.Transparent)
	}
	el = el.Material(pixelGridMaterial{bg: bg, spec: spec})
	if n.OnClickID != "" {
		el = el.Style(mygostyle.Cursor(mygostyle.CursorPointer))
	}

	childState := renderState{pal: childPal, rawColor: st.rawColor, scrollSeq: st.scrollSeq, imgSeq: st.imgSeq, chartSeq: st.chartSeq}
	res := el.Children(func() {
		for _, ch := range n.Children {
			renderNodeWith(ch, th, opts, childState)
		}
	})
	if n.OnClickID != "" {
		res.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

// samplePolylineY returns a fast O(log N) normalized curve height sampler
// mapping fx in [0, 1] -> fy in [0, 1] for monotonic normalized series (xs, ys).
func samplePolylineY(xs, ys []float32) func(float32) float32 {
	if len(xs) == 0 || len(xs) != len(ys) {
		return nil
	}
	if len(xs) == 1 {
		v := clampF(ys[0], 0, 1)
		return func(float32) float32 { return v }
	}
	return func(fx float32) float32 {
		if fx <= xs[0] {
			return clampF(ys[0], 0, 1)
		}
		last := len(xs) - 1
		if fx >= xs[last] {
			return clampF(ys[last], 0, 1)
		}
		lo, hi := 0, last
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			if xs[mid] <= fx {
				lo = mid
			} else {
				hi = mid
			}
		}
		span := xs[hi] - xs[lo]
		if span <= 1e-6 {
			return clampF(ys[lo], 0, 1)
		}
		t := (fx - xs[lo]) / span
		return clampF(ys[lo]+(ys[hi]-ys[lo])*t, 0, 1)
	}
}
