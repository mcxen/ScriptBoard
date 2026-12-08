package barui

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

type worldMarker struct {
	ID     string
	Lat    float64
	Lon    float64
	Label  string
	Active bool
	Pulse  bool
	Color  string
}

type worldArc struct {
	FromLat float64
	FromLon float64
	ToLat   float64
	ToLon   float64
	Color   string
}

// Equirectangular projection bounds tuned to frame habitable continents cleanly
// (trims uninhabited Antarctic ice shelf so land fills the card gracefully).
const (
	worldMapMinLon = -180.0
	worldMapMaxLon = 180.0
	worldMapMaxLat = 80.0
	worldMapMinLat = -58.0
)

func projectWorld(lon, lat float64, r ui.Rect) (float32, float32) {
	u := (lon - worldMapMinLon) / (worldMapMaxLon - worldMapMinLon)
	v := (worldMapMaxLat - lat) / (worldMapMaxLat - worldMapMinLat)
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	return r.X + float32(u)*r.W, r.Y + float32(v)*r.H
}

// subsolarPoint returns the approximate subsolar latitude and longitude (in
// degrees) for UTC time t, accurate to ~1 degree for day/night shading.
func subsolarPoint(t time.Time) (latDeg, lonDeg float64) {
	utc := t.UTC()
	dayOfYear := float64(utc.YearDay())
	latDeg = -23.44 * math.Cos(2*math.Pi*(dayOfYear+10.0)/365.24)
	utcHours := float64(utc.Hour()) + float64(utc.Minute())/60.0 + float64(utc.Second())/3600.0
	lonDeg = (12.0 - utcHours) * 15.0
	for lonDeg > 180 {
		lonDeg -= 360
	}
	for lonDeg < -180 {
		lonDeg += 360
	}
	return latDeg, lonDeg
}

func parseWorldMarkers(raw any) []worldMarker {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]worldMarker, 0, len(list))
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		lat, okLat := PropFloat(m, "lat")
		lon, okLon := PropFloat(m, "lon")
		if !okLat || !okLon {
			continue
		}
		id, _ := PropString(m, "id")
		lbl, _ := PropString(m, "label")
		if id == "" {
			id = lbl
		}
		col, _ := PropString(m, "color")
		out = append(out, worldMarker{
			ID:     id,
			Lat:    float64(lat),
			Lon:    float64(lon),
			Label:  lbl,
			Active: propBool(m, "active", false),
			Pulse:  propBool(m, "pulse", propBool(m, "active", false)),
			Color:  col,
		})
	}
	return out
}

func parseWorldArcs(raw any) []worldArc {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]worldArc, 0, len(list))
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		fLat, ok1 := PropFloat(m, "fromLat")
		fLon, ok2 := PropFloat(m, "fromLon")
		tLat, ok3 := PropFloat(m, "toLat")
		tLon, ok4 := PropFloat(m, "toLon")
		if !ok1 || !ok2 || !ok3 || !ok4 {
			continue
		}
		col, _ := PropString(m, "color")
		out = append(out, worldArc{
			FromLat: float64(fLat),
			FromLon: float64(fLon),
			ToLat:   float64(tLat),
			ToLon:   float64(tLon),
			Color:   col,
		})
	}
	return out
}

func renderWorldMap(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	height := float32(150)
	if hv, ok := PropFloat(props, "height"); ok && hv >= 72 {
		height = hv
	}
	radius := float32(10)
	if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		radius = rv
	}
	styleStr, _ := PropString(props, "style")
	style := strings.ToLower(strings.TrimSpace(styleStr))
	if style == "" {
		style = "dots"
	}

	showDayNight := propBool(props, "showDayNight", true)
	showGrid := propBool(props, "showGrid", style == "vector")
	showSun := propBool(props, "showSun", false)
	showCrosshair := propBool(props, "showCrosshair", true)
	frameless := propBool(props, "frameless", false)

	utcTime := time.Now().UTC()
	if ms, ok := PropFloat(props, "utcMs"); ok && ms > 0 {
		utcTime = time.UnixMilli(int64(ms)).UTC()
	}

	markers := parseWorldMarkers(props["markers"])
	arcs := parseWorldArcs(props["arcs"])

	// Theme-aware cartographic palette (Paper & Ink light / Charcoal Ink dark).
	var oceanBg, landFill, landStroke, gridCol, nightShade, twilightCol s.Color
	var dotDay, dotNight, dotTwilight s.Color
	if th.Dark {
		oceanBg = s.RGBA(18, 22, 30, 0.36)
		landFill = s.RGBA(185, 200, 220, 0.22)
		landStroke = s.RGBA(210, 224, 242, 0.28)
		gridCol = s.RGBA(255, 255, 255, 0.05)
		nightShade = s.RGBA(4, 7, 15, 0.36)
		twilightCol = s.RGBA(217, 155, 67, 0.36)
		dotDay = s.RGBA(218, 226, 238, 0.56)
		dotNight = s.RGBA(140, 154, 178, 0.20)
		dotTwilight = s.RGBA(225, 170, 92, 0.54)
	} else {
		oceanBg = s.RGBA(35, 83, 122, 0.035)
		landFill = s.RGBA(35, 83, 122, 0.16)
		landStroke = s.RGBA(35, 83, 122, 0.28)
		gridCol = s.RGBA(28, 25, 23, 0.055)
		nightShade = s.RGBA(18, 28, 46, 0.14)
		twilightCol = s.RGBA(180, 105, 20, 0.36)
		dotDay = s.RGBA(35, 83, 122, 0.50)
		dotNight = s.RGBA(35, 62, 92, 0.18)
		dotTwilight = s.RGBA(190, 118, 32, 0.52)
	}
	if frameless {
		oceanBg = s.Transparent
	}
	if bgStr, ok := PropString(props, "background"); ok {
		oceanBg = th.Resolve(bgStr, colortheme.RoleSurface, st.pal, st.rawColor, oceanBg)
	}
	if landStr, ok := PropString(props, "landColor"); ok {
		cCustom := th.Resolve(landStr, colortheme.RoleAccent, st.pal, st.rawColor, landFill)
		landFill = cCustom
		dotDay = cCustom
	}

	boxAttrs := []s.Attr{s.Width(s.Fill), s.Height(height), s.Radius(radius), s.Background(oceanBg), s.Overflow(s.Clip)}
	if !frameless {
		boxAttrs = append(boxAttrs, s.BorderWidth(1), s.BorderColor(baseTh.Border))
	}
	box := ui.Box().Style(boxAttrs...)
	box = applySizeProps(box, props)

	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		if r.W < 24 || r.H < 24 {
			return
		}
		pt.Clip(r, radius, func() {
			subLat, subLon := subsolarPoint(utcTime)
			decRad := subLat * math.Pi / 180.0
			sinDec := math.Sin(decRad)
			cosDec := math.Cos(decRad)

			// 1. Optional subtle cartographic graticule.
			if showGrid {
				for _, lat := range []float64{-30, 0, 30, 60} {
					_, y := projectWorld(0, lat, r)
					col := gridCol
					if lat == 0 {
						col = gridCol.Alpha(clampF(float32(gridCol.A)/255.0*1.5, 0, 1))
					}
					pt.Line(r.X, y, r.X+r.W, y, 0.75, col)
				}
				for _, lon := range []float64{-120, -60, 0, 60, 120} {
					x, _ := projectWorld(lon, 0, r)
					col := gridCol
					if lon == 0 {
						col = gridCol.Alpha(clampF(float32(gridCol.A)/255.0*1.4, 0, 1))
					}
					pt.Line(x, r.Y, x, r.Y+r.H, 0.75, col)
				}
			}

			// 2. Render landmasses: either Apple/Stripe dotted matrix or Natural Earth 1:110m vector polygons.
			if style == "dots" {
				cellW := r.W / float32(worldDotCols)
				cellH := r.H / float32(worldDotRows)
				dotR := clampF(minF(cellW, cellH)*0.34, 0.85, 2.2)

				dayPath := &ui.Path{}
				nightPath := &ui.Path{}
				twilightPath := &ui.Path{}

				for row := 0; row < worldDotRows; row++ {
					lat := worldMapMaxLat - (float64(row)+0.5)/float64(worldDotRows)*(worldMapMaxLat-worldMapMinLat)
					latRad := lat * math.Pi / 180.0
					sinLat := math.Sin(latRad)
					cosLat := math.Cos(latRad)
					stagger := 0.0
					if row%2 == 1 {
						stagger = 0.25
					}
					py := r.Y + (float32(row)+0.5)*cellH
					baseIdx := row * worldDotCols
					for col := 0; col < worldDotCols; col++ {
						idx := baseIdx + col
						if (worldDotBits[idx>>3] & (1 << uint(idx&7))) == 0 {
							continue
						}
						lon := worldMapMinLon + (float64(col)+0.5+stagger)/float64(worldDotCols)*(worldMapMaxLon-worldMapMinLon)
						px := r.X + (float32(col)+0.5+float32(stagger))*cellW
						if !showDayNight {
							dayPath.Circle(px, py, dotR)
							continue
						}
						dLonRad := (lon - subLon) * math.Pi / 180.0
						sinAlt := sinLat*sinDec + cosLat*cosDec*math.Cos(dLonRad)
						switch {
						case sinAlt > 0.07:
							dayPath.Circle(px, py, dotR)
						case sinAlt < -0.07:
							nightPath.Circle(px, py, dotR*0.92)
						default:
							twilightPath.Circle(px, py, dotR*1.02)
						}
					}
				}
				pt.FillPath(nightPath, dotNight)
				pt.FillPath(dayPath, dotDay)
				if showDayNight {
					pt.FillPath(twilightPath, dotTwilight)
				}
			} else {
				// Natural Earth 1:110m vector coastlines.
				off := 0
				for _, rlen := range worldLandRingLens {
					nPts := int(rlen)
					if nPts < 3 || off+nPts*2 > len(worldLandCoords) {
						off += nPts * 2
						continue
					}
					p := &ui.Path{}
					var prevLon float64
					started := false
					for i := 0; i < nPts; i++ {
						lon := float64(worldLandCoords[off+i*2]) * 0.1
						lat := float64(worldLandCoords[off+i*2+1]) * 0.1
						px, py := projectWorld(lon, lat, r)
						if !started || math.Abs(lon-prevLon) > 180 {
							p.MoveTo(px, py)
							started = true
						} else {
							p.LineTo(px, py)
						}
						prevLon = lon
					}
					p.Close()
					pt.FillPath(p, landFill)
					pt.StrokePath(p, 0.55, landStroke)
					off += nPts * 2
				}
			}

			// 3. Solar day/night terminator curve (plus shaded night polygon in vector mode).
			if showDayNight {
				tanDec := math.Tan(decRad)
				if math.Abs(tanDec) < 0.015 {
					if tanDec >= 0 {
						tanDec = 0.015
					} else {
						tanDec = -0.015
					}
				}
				steps := 96
				termPath := &ui.Path{}
				shadePath := &ui.Path{}
				for i := 0; i <= steps; i++ {
					lon := worldMapMinLon + (worldMapMaxLon-worldMapMinLon)*float64(i)/float64(steps)
					dLon := (lon - subLon) * math.Pi / 180.0
					latRad := math.Atan(-math.Cos(dLon) / tanDec)
					latDeg := latRad * 180.0 / math.Pi
					px, py := projectWorld(lon, latDeg, r)
					if i == 0 {
						termPath.MoveTo(px, py)
						shadePath.MoveTo(px, py)
					} else {
						termPath.LineTo(px, py)
						shadePath.LineTo(px, py)
					}
				}
				if style != "dots" {
					darkPoleY := r.Y + r.H
					if subLat < 0 {
						darkPoleY = r.Y
					}
					shadePath.LineTo(r.X+r.W, darkPoleY)
					shadePath.LineTo(r.X, darkPoleY)
					shadePath.Close()
					pt.FillPath(shadePath, nightShade)
					pt.StrokePath(termPath, 0.85, twilightCol)
				} else {
					pt.StrokePath(termPath, 0.65, twilightCol.Alpha(0.24))
				}

				if showSun {
					sx, sy := projectWorld(subLon, subLat, r)
					sunCol := baseTh.Warning
					pt.FillPath((&ui.Path{}).Circle(sx, sy, 5.2), sunCol.Alpha(0.20))
					pt.FillPath((&ui.Path{}).Circle(sx, sy, 2.1), sunCol.Alpha(0.85))
				}
			}

			// 4. Optional geodesic-style arcs.
			for _, a := range arcs {
				x1, y1 := projectWorld(a.FromLon, a.FromLat, r)
				x2, y2 := projectWorld(a.ToLon, a.ToLat, r)
				mx := (x1 + x2) * 0.5
				dist := float32(math.Hypot(float64(x2-x1), float64(y2-y1)))
				lift := clampF(dist*0.22, 8, 36)
				my := (y1+y2)*0.5 - lift
				arcCol := baseTh.Accent
				if a.Color != "" {
					arcCol = th.Resolve(a.Color, colortheme.RoleAccent, st.pal, st.rawColor, arcCol)
				}
				ap := (&ui.Path{}).Dash(0, 3, 2.5)
				ap.MoveTo(x1, y1).QuadTo(mx, my, x2, y2)
				pt.StrokePath(ap, 1.25, arcCol.Alpha(0.75))
			}

			// 5. Markers: draw inactive first, then active marker on top.
			var activeMarkers []worldMarker
			for _, m := range markers {
				if m.Active {
					activeMarkers = append(activeMarkers, m)
					continue
				}
				mx, my := projectWorld(m.Lon, m.Lat, r)
				mc := baseTh.TextMuted
				if m.Color != "" {
					mc = th.Resolve(m.Color, colortheme.RoleAccent, st.pal, st.rawColor, mc)
				}
				pt.FillPath((&ui.Path{}).Circle(mx, my, 3.8), baseTh.Surface.Alpha(0.80))
				pt.FillPath((&ui.Path{}).Circle(mx, my, 2.1), mc.Alpha(0.88))
			}

			for _, m := range activeMarkers {
				mx, my := projectWorld(m.Lon, m.Lat, r)
				mc := baseTh.Accent
				if m.Color != "" {
					mc = th.Resolve(m.Color, colortheme.RoleAccent, st.pal, st.rawColor, mc)
				}
				if showCrosshair {
					pt.Line(r.X, my, r.X+r.W, my, 0.7, mc.Alpha(0.22))
					pt.Line(mx, r.Y, mx, r.Y+r.H, 0.7, mc.Alpha(0.22))
				}
				if m.Pulse {
					pt.FillPath((&ui.Path{}).Circle(mx, my, 10.0), mc.Alpha(0.16))
					pt.StrokePath((&ui.Path{}).Circle(mx, my, 6.8), 1.0, mc.Alpha(0.45))
				}
				pt.FillPath((&ui.Path{}).Circle(mx, my, 4.4), baseTh.Surface)
				pt.FillPath((&ui.Path{}).Circle(mx, my, 3.1), mc)

				if m.Label != "" {
					lblLayout := pt.ShapeText(m.Label, s.Of(s.FontSize(10), s.FontWeight(600)), 140)
					tw, thTxt := lblLayout.Width, lblLayout.Height
					pw, ph := tw+10, thTxt+4
					lx := mx + 8
					ly := my - ph*0.5
					if lx+pw > r.X+r.W-4 {
						lx = mx - 8 - pw
					}
					if lx < r.X+4 {
						lx = r.X + 4
					}
					if ly < r.Y+4 {
						ly = r.Y + 4
					}
					if ly+ph > r.Y+r.H-4 {
						ly = r.Y + r.H - 4 - ph
					}
					pillBg := baseTh.SurfaceElevated.Alpha(0.92)
					pt.Fill(ui.Rect{X: lx, Y: ly, W: pw, H: ph}, pillBg, ph*0.5)
					pt.StrokePath(roundRectPath(lx, ly, pw, ph, ph*0.5), 0.75, mc.Alpha(0.45))
					pt.Text(lblLayout, lx+5, ly+2, baseTh.Text)
				}
			}
		})
	})

	// Optional interactive hit targets for clicking markers on the map.
	if n.OnChangeID != "" && len(markers) > 0 {
		fallbackW := float32(280)
		if pw, ok := PropFloat(props, "width"); ok && pw > 0 {
			fallbackW = pw
		}
		mapSize := box.Size()
		box.Children(func() {
			for i, m := range markers {
				m := m
				if m.ID == "" {
					continue
				}
				u := (m.Lon - worldMapMinLon) / (worldMapMaxLon - worldMapMinLon)
				v := (worldMapMaxLat - m.Lat) / (worldMapMaxLat - worldMapMinLat)
				if u < 0 || u > 1 || v < 0 || v > 1 {
					continue
				}
				key := "wm-pin-" + strings.ReplaceAll(m.ID, " ", "_")
				if key == "wm-pin-" {
					key = "wm-pin-" + string(rune('a'+i%26))
				}
				hit := ui.ButtonBase().Key(key).
					Style(
						s.Position(s.Absolute),
						s.Dynamic(func() s.Attr {
							mw := mapSize.Get().Width
							if mw <= 0 {
								mw = fallbackW
							}
							return s.Left(float32(u)*mw - 10)
						}),
						s.Top(float32(v)*height-10),
						s.Width(20), s.Height(20),
						s.Cursor(s.CursorPointer),
					).
					Label(m.Label)
				hit.OnClick(func() {
					opts.fireActionArg(n.OnChangeID, m.ID)
				})
			}
		})
	}
}

func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func roundRectPath(x, y, w, h, rad float32) *ui.Path {
	if rad > h*0.5 {
		rad = h * 0.5
	}
	if rad > w*0.5 {
		rad = w * 0.5
	}
	p := &ui.Path{}
	p.MoveTo(x+rad, y)
	p.LineTo(x+w-rad, y)
	p.QuadTo(x+w, y, x+w, y+rad)
	p.LineTo(x+w, y+h-rad)
	p.QuadTo(x+w, y+h, x+w-rad, y+h)
	p.LineTo(x+rad, y+h)
	p.QuadTo(x, y+h, x, y+h-rad)
	p.LineTo(x, y+rad)
	p.QuadTo(x, y, x+rad, y)
	p.Close()
	return p
}
