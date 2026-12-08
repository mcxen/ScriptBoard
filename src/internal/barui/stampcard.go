package barui

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
)

// renderStampCard draws an archival postage-stamp / passport-entry-permission
// card container with serrated zigzag outer edges, subtle monochrome guilloché
// concentric contour security lines, and an optional crisp inner frame.
func renderStampCard(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	perforated := propBool(props, "perforated", true)
	frame := propBool(props, "frame", false)
	patternStr, _ := PropString(props, "pattern")
	pattern := strings.ToLower(strings.TrimSpace(patternStr))
	if pattern == "" {
		pattern = "guilloche"
	}

	tooth := float32(6.5)
	if tv, ok := PropFloat(props, "tooth"); ok && tv >= 4 && tv <= 14 {
		tooth = tv
	}
	toothDepth := float32(3.2)
	if dv, ok := PropFloat(props, "toothDepth"); ok && dv >= 1.5 && dv <= 8 {
		toothDepth = dv
	}

	// Paper & Ink monochrome tokens (adapts cleanly to Light & Dark modes).
	var paperCol, edgeCol, lineCol, frameCol s.Color
	if th.Dark {
		paperCol = s.Hex("#1A1A1D")
		edgeCol = s.RGBA(255, 255, 255, 0.22)
		lineCol = s.RGBA(240, 239, 234, 0.085)
		frameCol = s.RGBA(240, 239, 234, 0.72)
	} else {
		paperCol = s.Hex("#FAFAF7")
		edgeCol = s.RGBA(24, 23, 21, 0.24)
		lineCol = s.RGBA(24, 23, 21, 0.085)
		frameCol = s.RGBA(24, 23, 21, 0.88)
	}
	if pStr, ok := PropString(props, "paper"); ok && strings.TrimSpace(pStr) != "" {
		paperCol = baseTh.Color(pStr, paperCol)
	}
	if lStr, ok := PropString(props, "lineColor"); ok && strings.TrimSpace(lStr) != "" {
		lineCol = baseTh.Color(lStr, lineCol)
	}

	var attrs []s.Attr
	attrs = append(attrs, s.Width(s.Fill))
	if gap, ok := PropFloat(props, "gap"); ok {
		attrs = append(attrs, s.Gap(gap))
	} else {
		attrs = append(attrs, s.Gap(6))
	}
	if pad, ok := PropFloatSlice(props, "padding"); ok && len(pad) > 0 {
		attrs = append(attrs, s.Padding(pad[0], pad[1:]...))
	} else {
		attrs = append(attrs, s.Padding(10))
	}
	if n.OnClickID != "" {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	el := ui.Column().Style(attrs...)
	el = applySizeProps(el, props)

	el = el.Draw(func(pt *ui.Painter, r ui.Rect) {
		if r.W < 32 || r.H < 32 {
			return
		}
		// 1. Serrated postal-stamp / visa-sticker outer silhouette.
		var outer ui.Path
		if perforated {
			buildZigzagStampPath(&outer, r, tooth, toothDepth)
		} else {
			outer.MoveTo(r.X, r.Y)
			outer.LineTo(r.X+r.W, r.Y)
			outer.LineTo(r.X+r.W, r.Y+r.H)
			outer.LineTo(r.X, r.Y+r.H)
			outer.Close()
		}
		pt.FillPath(&outer, paperCol)
		pt.StrokePath(&outer, 0.75, edgeCol)

		// 2. Monochrome guilloché / concentric hexagonal topographic security lines.
		inner := ui.Rect{
			X: r.X + toothDepth + 2,
			Y: r.Y + toothDepth + 2,
			W: r.W - (toothDepth+2)*2,
			H: r.H - (toothDepth+2)*2,
		}
		if inner.W > 20 && inner.H > 20 && pattern != "none" {
			pt.Clip(inner, 0, func() {
				drawGuillochePattern(pt, inner, lineCol)
			})
		}

		// 3. Optional outer ink border frame.
		if frame && inner.W > 12 && inner.H > 12 {
			var fp ui.Path
			fp.MoveTo(inner.X, inner.Y)
			fp.LineTo(inner.X+inner.W, inner.Y)
			fp.LineTo(inner.X+inner.W, inner.Y+inner.H)
			fp.LineTo(inner.X, inner.Y+inner.H)
			fp.Close()
			pt.StrokePath(&fp, 1.25, frameCol)
		}
	})

	childState := renderState{pal: st.pal, rawColor: st.rawColor}
	if n.OnClickID != "" {
		clickID := n.OnClickID
		el = el.OnClick(func() { opts.fireAction(clickID) })
	}
	el.Children(func() {
		for _, ch := range n.Children {
			renderNodeWith(ch, th, opts, childState)
		}
	})
}

// buildZigzagStampPath builds a crisp serrated postage-stamp perimeter around r.
func buildZigzagStampPath(p *ui.Path, r ui.Rect, pitch, depth float32) {
	inX0 := r.X + depth
	inY0 := r.Y + depth
	inX1 := r.X + r.W - depth
	inY1 := r.Y + r.H - depth
	if inX1 <= inX0+pitch || inY1 <= inY0+pitch {
		p.MoveTo(r.X, r.Y)
		p.LineTo(r.X+r.W, r.Y)
		p.LineTo(r.X+r.W, r.Y+r.H)
		p.LineTo(r.X, r.Y+r.H)
		p.Close()
		return
	}

	nx := int(math.Round(float64((inX1 - inX0) / pitch)))
	if nx < 6 {
		nx = 6
	}
	ny := int(math.Round(float64((inY1 - inY0) / pitch)))
	if ny < 6 {
		ny = 6
	}
	stepX := (inX1 - inX0) / float32(nx)
	stepY := (inY1 - inY0) / float32(ny)

	// Start at top-left outer corner.
	p.MoveTo(r.X, r.Y)
	// Top edge: left -> right
	for i := 0; i < nx; i++ {
		midX := inX0 + (float32(i)+0.5)*stepX
		endX := inX0 + float32(i+1)*stepX
		p.LineTo(midX, inY0)
		if i == nx-1 {
			p.LineTo(r.X+r.W, r.Y)
		} else {
			p.LineTo(endX, r.Y)
		}
	}
	// Right edge: top -> bottom
	for i := 0; i < ny; i++ {
		midY := inY0 + (float32(i)+0.5)*stepY
		endY := inY0 + float32(i+1)*stepY
		p.LineTo(inX1, midY)
		if i == ny-1 {
			p.LineTo(r.X+r.W, r.Y+r.H)
		} else {
			p.LineTo(r.X+r.W, endY)
		}
	}
	// Bottom edge: right -> left
	for i := 0; i < nx; i++ {
		midX := inX1 - (float32(i)+0.5)*stepX
		endX := inX1 - float32(i+1)*stepX
		p.LineTo(midX, inY1)
		if i == nx-1 {
			p.LineTo(r.X, r.Y+r.H)
		} else {
			p.LineTo(endX, r.Y+r.H)
		}
	}
	// Left edge: bottom -> top
	for i := 0; i < ny; i++ {
		midY := inY1 - (float32(i)+0.5)*stepY
		endY := inY1 - float32(i+1)*stepY
		p.LineTo(inX0, midY)
		if i == ny-1 {
			p.LineTo(r.X, r.Y)
		} else {
			p.LineTo(r.X, endY)
		}
	}
	p.Close()
}

// drawGuillochePattern draws two interlocking families of concentric hexagonal
// contour rings reminiscent of passport visa / banknote engraving security lines.
func drawGuillochePattern(pt *ui.Painter, r ui.Rect, col s.Color) {
	centers := [][2]float32{
		{r.X + r.W*0.74, r.Y + r.H*0.44},
		{r.X + r.W*0.18, r.Y + r.H*0.28},
	}
	maxRad := float32(math.Hypot(float64(r.W), float64(r.H))) * 0.72
	var combined ui.Path
	for idx, ctr := range centers {
		cx, cy := ctr[0], ctr[1]
		step := float32(6.5)
		rot := float64(math.Pi / 6.0)
		if idx == 1 {
			step = 7.2
			rot = math.Pi / 12.0
		}
		for rad := float32(16); rad < maxRad; rad += step {
			for k := 0; k < 6; k++ {
				ang := rot + float64(k)*math.Pi/3.0
				px := cx + rad*float32(math.Cos(ang))
				py := cy + rad*1.12*float32(math.Sin(ang))
				if k == 0 {
					combined.MoveTo(px, py)
				} else {
					combined.LineTo(px, py)
				}
			}
			combined.Close()
		}
	}
	pt.StrokePath(&combined, 0.55, col)
}
