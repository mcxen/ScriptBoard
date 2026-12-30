package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScriptBoard Bento visual identity derived directly from resources/icon.png's
// 2x2 asymmetric grid: square left column (TL, BL) paired with short/tall right
// column (TR, BR). Monochrome Bento adapts to Paper & Ink light/dark ink, Mac
// OS 9 crisp 0px pixels, and macOS/desktop template tray rendering.

type bentoTileSpec struct {
	x, y, w, h float32 // normalized [0..1] inside inner Bento square
	alpha      float32
}

// Normalized coordinates extracted from the 551x551 inner Bento grid of resources/icon.png:
// column/row width = 241/551 = 0.4374, gap = 69/551 = 0.1252,
// TR height = 138/551 = 0.2505, BR height = 344/551 = 0.6243.
var baseBentoTiles = [4]bentoTileSpec{
	{x: 0.000, y: 0.000, w: 0.438, h: 0.438, alpha: 1.00}, // TL
	{x: 0.562, y: 0.000, w: 0.438, h: 0.252, alpha: 0.62}, // TR
	{x: 0.000, y: 0.562, w: 0.438, h: 0.438, alpha: 0.48}, // BL
	{x: 0.562, y: 0.376, w: 0.438, h: 0.624, alpha: 0.88}, // BR
}

// brandMark renders the static Monochrome Bento mark at size DIPs using ink.
func brandMark(size float32, ink s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		paintBentoLogo(pt, r, ink, isMac(), false)
	})
}

// brandLoader renders the animated Monochrome Bento loader (4 tiles sizing +
// 90-degree stepped orbit rotation) at size DIPs. Automatically settles into the
// crisp static Bento mark when ReduceMotion is enabled.
func brandLoader(size float32, ink s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		paintBentoLogo(pt, r, ink, isMac(), true)
	})
}

// brandHeroBadge renders the 2x2 Bento badge inside a rounded squircle (or
// sharp Platinum frame under Mac OS 9) for the About screen and brand heroes.
func brandHeroBadge(size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		side := min(r.W, r.H)
		if side <= 0 {
			return
		}
		box := ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
		mac := isMac()
		if mac {
			pt.Fill(box, macBlack, 0)
			inner := ui.Rect{
				X: box.X + side*0.21,
				Y: box.Y + side*0.21,
				W: side * 0.58,
				H: side * 0.58,
			}
			cols := [4]s.Color{macWhite, s.Hex("#BBBBBB"), s.Hex("#888888"), macWhite}
			for i, t := range baseBentoTiles {
				pt.Fill(ui.Rect{
					X: inner.X + t.x*inner.W,
					Y: inner.Y + t.y*inner.H,
					W: t.w * inner.W,
					H: t.h * inner.H,
				}, cols[i], 0)
			}
			return
		}
		pt.Fill(box, s.Hex("#172554"), side*0.24)
		inner := ui.Rect{
			X: box.X + side*0.22,
			Y: box.Y + side*0.22,
			W: side * 0.56,
			H: side * 0.56,
		}
		cols := [4]s.Color{s.Hex("#FFFFFF"), s.Hex("#989FB7"), s.Hex("#7F869E"), s.Hex("#DCDFE5")}
		for i, t := range baseBentoTiles {
			rad := clampF(min(t.w*inner.W, t.h*inner.H)*0.22, 1.5, side*0.07)
			pt.Fill(ui.Rect{
				X: inner.X + t.x*inner.W,
				Y: inner.Y + t.y*inner.H,
				W: t.w * inner.W,
				H: t.h * inner.H,
			}, cols[i], rad)
		}
	})
}

func bentoEaseInOutCubic(x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	if x < 0.5 {
		return 4 * x * x * x
	}
	t := -2*x + 2
	return 1 - (t*t*t)/2
}

// paintBentoLogo draws the 4 Monochrome Bento tiles inside r. When animated is
// true and animations are enabled, the 4 tiles morph sizes and rotate 90
// degrees per beat around the grid center, landing cleanly on base proportions.
func paintBentoLogo(pt *ui.Painter, r ui.Rect, ink s.Color, mac, animated bool) {
	side := min(r.W, r.H)
	if side <= 0 || ink.A <= 0 {
		return
	}
	// Slight optical inset (~8%) so 90-degree rotated corners stay inside bounds.
	pad := side * 0.08
	if !animated {
		pad = side * 0.04
	}
	gridSize := side - 2*pad
	if gridSize <= 1 {
		return
	}
	gx := r.X + (r.W-gridSize)/2
	gy := r.Y + (r.H-gridSize)/2
	cx := r.X + r.W/2
	cy := r.Y + r.H/2

	tiles := baseBentoTiles
	var outerDeg float32

	live := animated && !pt.ReduceMotion() && !pt.Disabled()
	if live {
		pt.AnimationFrameRate(30)
		pt.AnimationFrame()

		tSec := float64(pt.Now().UnixNano()%int64(time.Hour)) / 1e9
		const beatDur = 0.92
		beatIdx := int(math.Floor(tSec / beatDur))
		frac := math.Mod(tSec, beatDur) / beatDur
		move := bentoEaseInOutCubic(math.Min(1.0, frac/0.72))

		outerDeg = float32(math.Mod((float64(beatIdx)+move)*90.0, 360.0))
		pinch := float32(math.Sin(move * math.Pi))

		// Symmetric scale breath on left tiles + vertical weight exchange on right tiles.
		scale := 1.0 - 0.16*pinch
		swap := 0.18 * pinch

		tiles[0].w *= scale
		tiles[0].h *= scale
		tiles[0].x += (baseBentoTiles[0].w - tiles[0].w) * 0.5
		tiles[0].y += (baseBentoTiles[0].h - tiles[0].h) * 0.5

		tiles[2].w *= scale
		tiles[2].h *= scale
		tiles[2].x += (baseBentoTiles[2].w - tiles[2].w) * 0.5
		tiles[2].y += (baseBentoTiles[2].h - tiles[2].h) * 0.5

		tiles[1].h += swap
		tiles[3].y += swap
		tiles[3].h -= swap

		// Sequential alpha highlight wave across the 4 tiles.
		hi := (beatIdx + int(math.Round(move))) & 3
		for i := 0; i < 4; i++ {
			dist := (i - hi + 4) & 3
			switch dist {
			case 0:
				tiles[i].alpha = 1.00
			case 3:
				tiles[i].alpha = 0.85
			case 1:
				tiles[i].alpha = 0.62
			default:
				tiles[i].alpha = 0.45
			}
		}
	} else if mac {
		tiles[1].alpha = 0.72
		tiles[2].alpha = 0.54
		tiles[3].alpha = 1.00
	}

	drawTiles := func() {
		for _, t := range tiles {
			tw := t.w * gridSize
			th := t.h * gridSize
			if tw <= 0 || th <= 0 {
				continue
			}
			var rad float32
			if !mac {
				rad = clampF(min(tw, th)*0.22, 0.8, gridSize*0.10)
			}
			pt.Fill(ui.Rect{
				X: gx + t.x*gridSize,
				Y: gy + t.y*gridSize,
				W: tw,
				H: th,
			}, ink.Alpha(t.alpha), rad)
		}
	}

	if outerDeg != 0 {
		pt.Transform(ui.Rotation(outerDeg).Around(cx, cy), drawTiles)
		return
	}
	drawTiles()
}

// brandMonoTrayPNG rasterizes a crisp size×size black-ink alpha template PNG
// of the Monochrome Bento mark for system menu bar / app tray icons.
func brandMonoTrayPNG(size int) []byte {
	if size <= 0 {
		size = 32
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	pad := float64(size) * 0.125
	grid := float64(size) - 2*pad

	type rectSpec struct {
		x, y, w, h, r, alpha float64
	}
	rects := make([]rectSpec, 0, 4)
	for _, t := range baseBentoTiles {
		rx := pad + float64(t.x)*grid
		ry := pad + float64(t.y)*grid
		rw := float64(t.w) * grid
		rh := float64(t.h) * grid
		rad := math.Min(rw, rh) * 0.22
		rects = append(rects, rectSpec{x: rx, y: ry, w: rw, h: rh, r: rad, alpha: float64(t.alpha)})
	}

	for y := 0; y < size; y++ {
		py := float64(y) + 0.5
		for x := 0; x < size; x++ {
			px := float64(x) + 0.5
			var bestA float64
			for _, rc := range rects {
				cov := roundedRectCoverage(px, py, rc.x, rc.y, rc.w, rc.h, rc.r)
				if cov > 0 {
					a := cov * rc.alpha
					if a > bestA {
						bestA = a
					}
				}
			}
			if bestA > 0 {
				a8 := uint8(math.Round(math.Min(1.0, bestA) * 255.0))
				if a8 > 0 {
					// Strictly black RGB (0, 0, 0) for macOS template tinting & TestMenuBarIconIsATemplate.
					img.SetNRGBA(x, y, color.NRGBA{A: a8})
				}
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func roundedRectCoverage(px, py, x, y, w, h, r float64) float64 {
	cx := x + w/2
	cy := y + h/2
	hw := w/2 - r
	hh := h/2 - r
	dx := math.Abs(px-cx) - hw
	dy := math.Abs(py-cy) - hh
	qx := math.Max(dx, 0)
	qy := math.Max(dy, 0)
	dist := math.Hypot(qx, qy) + math.Min(math.Max(dx, dy), 0) - r
	// 1px anti-aliased signed-distance edge.
	if dist <= -0.5 {
		return 1
	}
	if dist >= 0.5 {
		return 0
	}
	return 0.5 - dist
}
