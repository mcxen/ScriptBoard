package barui

import (
	"math"
	"strings"
	"time"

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
	// Declination angle δ in degrees.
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

// worldLandmasses holds simplified but crisp vector coastline polygons in
// [lon, lat] degree pairs for offline native rendering.
var worldLandmasses = [][][2]float64{
	// North America
	{
		{-168, 65}, {-161, 70}, {-141, 70}, {-128, 70}, {-110, 69}, {-94, 69},
		{-82, 64}, {-78, 53}, {-66, 58}, {-55, 52}, {-60, 46}, {-67, 45},
		{-70, 42}, {-76, 36}, {-81, 31}, {-80, 25}, {-83, 29}, {-90, 29},
		{-97, 26}, {-96, 19}, {-90, 21}, {-87, 19}, {-83, 15}, {-83, 10},
		{-78, 8}, {-80, 7}, {-85, 10}, {-92, 14}, {-104, 19}, {-110, 24},
		{-117, 32}, {-124, 40}, {-124, 49}, {-132, 54}, {-140, 60}, {-152, 60},
		{-162, 55}, {-166, 60},
	},
	// Greenland
	{
		{-52, 60}, {-42, 60}, {-32, 68}, {-20, 74}, {-18, 80}, {-40, 80},
		{-62, 78}, {-56, 70},
	},
	// Baffin / Arctic islands
	{
		{-84, 73}, {-70, 72}, {-64, 65}, {-75, 64}, {-82, 68},
	},
	// Cuba
	{{-85, 22}, {-79, 23}, {-74, 20}, {-79, 21}},
	// South America
	{
		{-78, 9}, {-72, 12}, {-62, 10}, {-50, 2}, {-35, -6}, {-38, -14},
		{-41, -22}, {-49, -27}, {-54, -34}, {-62, -39}, {-66, -46}, {-68, -54},
		{-73, -53}, {-74, -44}, {-72, -34}, {-71, -18}, {-81, -5}, {-79, 2},
	},
	// Europe (mainland)
	{
		{-9, 37}, {-9, 43}, {-2, 44}, {-4, 48}, {2, 51}, {8, 54},
		{10, 58}, {6, 62}, {16, 69}, {28, 71}, {32, 66}, {24, 60},
		{28, 60}, {21, 55}, {14, 54}, {18, 49}, {28, 46}, {29, 41},
		{24, 38}, {19, 40}, {16, 38}, {12, 42}, {13, 45}, {8, 44},
		{3, 42}, {-5, 36},
	},
	// UK & Ireland
	{{-6, 50}, {1, 51}, {1, 55}, {-3, 58}, {-6, 56}, {-4, 52}},
	{{-10, 52}, {-6, 52}, {-6, 55}, {-10, 54}},
	// Iceland
	{{-24, 64}, {-14, 64}, {-14, 66}, {-23, 66}},
	// Africa
	{
		{-17, 15}, {-13, 28}, {-6, 36}, {10, 37}, {15, 32}, {25, 32},
		{33, 31}, {39, 22}, {43, 12}, {51, 11}, {46, 3}, {40, -5},
		{40, -15}, {35, -24}, {28, -33}, {18, -34}, {14, -22}, {12, -12},
		{9, -2}, {9, 4}, {2, 6}, {-8, 5}, {-15, 11},
	},
	// Madagascar
	{{44, -25}, {47, -25}, {50, -13}, {47, -15}, {44, -20}},
	// Asia (mainland)
	{
		{28, 41}, {36, 41}, {41, 46}, {50, 47}, {60, 55}, {68, 68},
		{85, 73}, {108, 75}, {135, 72}, {162, 69}, {178, 66}, {168, 60},
		{160, 53}, {155, 58}, {142, 55}, {140, 47}, {132, 43}, {129, 35},
		{126, 38}, {122, 40}, {118, 39}, {122, 31}, {120, 24}, {114, 22},
		{108, 21}, {109, 12}, {104, 10}, {103, 1}, {100, 6}, {98, 16},
		{92, 22}, {86, 21}, {80, 14}, {77, 8}, {73, 19}, {68, 24},
		{60, 25}, {56, 26}, {50, 29}, {59, 22}, {52, 16}, {44, 13},
		{35, 29}, {36, 36},
	},
	// Sri Lanka
	{{80, 6}, {82, 7}, {81, 10}, {79, 8}},
	// Taiwan
	{{120, 22}, {122, 25}, {121, 25}, {120, 23}},
	// Japan
	{{130, 31}, {133, 34}, {139, 35}, {141, 41}, {145, 44}, {141, 45}, {139, 39}, {135, 36}, {130, 34}},
	// Philippines
	{{120, 14}, {122, 18}, {124, 14}, {126, 7}, {122, 7}},
	// Sumatra
	{{95, 5}, {99, 3}, {105, -6}, {102, -4}, {96, 1}},
	// Java
	{{106, -6}, {114, -8}, {114, -7}, {106, -7}},
	// Borneo
	{{109, 1}, {117, 6}, {118, 1}, {116, -3}, {110, -2}},
	// New Guinea
	{{132, -2}, {141, -3}, {150, -10}, {143, -8}, {136, -5}},
	// Australia
	{
		{114, -22}, {122, -17}, {131, -12}, {136, -12}, {142, -11}, {146, -18},
		{153, -27}, {150, -37}, {141, -38}, {135, -34}, {124, -34}, {115, -34},
		{113, -27},
	},
	// Tasmania
	{{145, -41}, {148, -41}, {147, -43}, {145, -43}},
	// New Zealand
	{{167, -46}, {172, -43}, {174, -41}, {178, -37}, {173, -35}, {173, -40}, {168, -44}},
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

func renderWorldMap(c *ui.Context, n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	height := float32(148)
	if hv, ok := PropFloat(props, "height"); ok && hv >= 72 {
		height = hv
	}
	radius := float32(10)
	if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		radius = rv
	}
	showDayNight := propBool(props, "showDayNight", true)
	showGrid := propBool(props, "showGrid", true)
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
	var oceanBg, landFill, landStroke, gridCol, nightShade, twilightCol ui.Color
	if th.Dark {
		oceanBg = ui.RGBA(18, 22, 30, 0.36)
		landFill = ui.RGBA(185, 200, 220, 0.20)
		landStroke = ui.RGBA(210, 224, 242, 0.24)
		gridCol = ui.RGBA(255, 255, 255, 0.05)
		nightShade = ui.RGBA(4, 7, 15, 0.34)
		twilightCol = ui.RGBA(217, 155, 67, 0.34)
	} else {
		oceanBg = ui.RGBA(35, 83, 122, 0.035)
		landFill = ui.RGBA(35, 83, 122, 0.14)
		landStroke = ui.RGBA(35, 83, 122, 0.24)
		gridCol = ui.RGBA(28, 25, 23, 0.055)
		nightShade = ui.RGBA(18, 28, 46, 0.13)
		twilightCol = ui.RGBA(180, 105, 20, 0.35)
	}
	if frameless {
		oceanBg = ui.Transparent
	}
	if bgStr, ok := PropString(props, "background"); ok {
		oceanBg = th.Resolve(bgStr, colortheme.RoleSurface, st.pal, st.rawColor, oceanBg)
	}
	if landStr, ok := PropString(props, "landColor"); ok {
		landFill = th.Resolve(landStr, colortheme.RoleAccent, st.pal, st.rawColor, landFill)
	}

	box := ui.Box(c).FillWidth().Height(height).Radius(radius).
		Background(oceanBg).
		Clip()
	if !frameless {
		box = box.BorderWidth(1).BorderColor(baseTh.Border)
	}
	box = applySizeProps(box, props)

	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		if r.W < 24 || r.H < 24 {
			return
		}
		pt.Clip(r, radius, func() {
			// 1. Subtle cartographic graticule.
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

			// 2. Vector landmasses.
			for _, poly := range worldLandmasses {
				if len(poly) < 3 {
					continue
				}
				p := &ui.Path{}
				for i, ptDeg := range poly {
					px, py := projectWorld(ptDeg[0], ptDeg[1], r)
					if i == 0 {
						p.MoveTo(px, py)
					} else {
						p.LineTo(px, py)
					}
				}
				p.Close()
				pt.FillPath(p, landFill)
				pt.StrokePath(p, 0.65, landStroke)
			}

			// 3. Real-time solar day/night terminator.
			if showDayNight {
				subLat, subLon := subsolarPoint(utcTime)
				decRad := subLat * math.Pi / 180.0
				tanDec := math.Tan(decRad)
				if math.Abs(tanDec) < 0.015 {
					if tanDec >= 0 {
						tanDec = 0.015
					} else {
						tanDec = -0.015
					}
				}
				steps := 90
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
				// Close night polygon toward whichever pole is in darkness.
				darkPoleY := r.Y + r.H // south pole dark when northern summer (subLat > 0)
				if subLat < 0 {
					darkPoleY = r.Y // north pole dark when northern winter
				}
				shadePath.LineTo(r.X+r.W, darkPoleY)
				shadePath.LineTo(r.X, darkPoleY)
				shadePath.Close()
				pt.FillPath(shadePath, nightShade)
				pt.StrokePath(termPath, 0.9, twilightCol)

				if showSun {
					sx, sy := projectWorld(subLon, subLat, r)
					sunCol := baseTh.Warning
					pt.FillPath((&ui.Path{}).Circle(sx, sy, 5.5), sunCol.Alpha(0.22))
					pt.FillPath((&ui.Path{}).Circle(sx, sy, 2.3), sunCol.Alpha(0.85))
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
				pt.FillPath((&ui.Path{}).Circle(mx, my, 4.2), baseTh.Surface.Alpha(0.75))
				pt.FillPath((&ui.Path{}).Circle(mx, my, 2.3), mc.Alpha(0.85))
			}

			for _, m := range activeMarkers {
				mx, my := projectWorld(m.Lon, m.Lat, r)
				mc := baseTh.Accent
				if m.Color != "" {
					mc = th.Resolve(m.Color, colortheme.RoleAccent, st.pal, st.rawColor, mc)
				}
				if showCrosshair {
					pt.Line(r.X, my, r.X+r.W, my, 0.75, mc.Alpha(0.24))
					pt.Line(mx, r.Y, mx, r.Y+r.H, 0.75, mc.Alpha(0.24))
				}
				if m.Pulse {
					pt.FillPath((&ui.Path{}).Circle(mx, my, 10.5), mc.Alpha(0.16))
					pt.StrokePath((&ui.Path{}).Circle(mx, my, 7.2), 1.0, mc.Alpha(0.45))
				}
				pt.FillPath((&ui.Path{}).Circle(mx, my, 4.6), baseTh.Surface)
				pt.FillPath((&ui.Path{}).Circle(mx, my, 3.3), mc)

				if m.Label != "" {
					span := ui.Span{
						Text:   m.Label,
						Size:   10,
						Weight: 600,
						Color:  baseTh.Text,
					}
					tw, thTxt := pt.MeasureText(140, span)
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
					pt.RichText(lx+5, ly+2, tw+2, span)
				}
			}
		})
	})

	// Optional interactive hit targets for clicking markers on the map.
	if n.OnChangeID != "" && len(markers) > 0 {
		mapW := box.Bounds().W
		if mapW <= 0 {
			if pw, ok := PropFloat(props, "width"); ok && pw > 0 {
				mapW = pw
			} else {
				mapW = 280
			}
		}
		box.Children(func() {
			for i, m := range markers {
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
				hit := ui.ButtonBase(c.Key(key)).
					Absolute().
					Left(float32(u)*mapW - 10).
					Top(float32(v)*height - 10).
					Size(20, 20).
					Cursor(ui.CursorPointer).
					Label(m.Label)
				if hit.Clicked() {
					opts.fireActionArg(n.OnChangeID, m.ID)
				}
			}
		})
	}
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
