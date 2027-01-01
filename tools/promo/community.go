package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const communityDuration = 48

var mint = s.Hex("#88E6D1")
var pearl = s.Hex("#CBD6DF")

var silk = shader.MustCompile(`package main
var Time float
var Power float

func noise(point vec2) float {
	vec := fract(point.xyx*vec3(.123,.116,.091))
	vec += dot(vec,vec.zxy+27.84)
	return fract((vec.x+vec.z)*vec.y)
}

func Fragment(dst vec4,pos vec2) vec4 {
	uv := (pos-.5*rectSize())/rectSize().y
	tick := Time*.32
	sea := vec3(.12,.71,.67)
	copper := vec3(1,.62,.33)
	base := vec3(.016,.027,.043)
	for index:=0;index<2;index++ {
		signDir:=float(index)*2-1
		point:=uv*signDir
		angle:=tick*.7+signDir
		axis:=point.y+point.x*.28+.19*sin(2.8*point.x+angle)+.28
		crest:=axis+.082*cos(4*point.x-tick)
		color:=mix(sea,copper,float(index))
		mask:=exp(-abs(point.x+.86)*1.79)
		glass:=.14*exp(-abs(axis)*5)+.085*exp(-abs(crest)*19)
		glass+=smoothstep(-.004,0,axis)*.19*exp(-abs(axis)*16)
		glass+=.58*exp(-abs(axis)*420)+.33*exp(-abs(crest)*640)
		glass+=.014*pow(.5+.5*cos(crest*550),6)*exp(-abs(axis)*7)
		base+=mask*color*glass*Power
	}
	base+=sea*.07*exp(-length(uv-vec2(sin(tick)*.79,.22))*2)
	base+=.016*(noise(dst.xy+fract(Time)*200)-.5)
	return vec4(base,1)
}
`)

type stage struct {
	*ui.Painter
	assets images
	rect   ui.Rect
	now    float64
}

func box(left, top, width, height float64) ui.Rect {
	return ui.Rect{X: float32(left), Y: float32(top), W: float32(width), H: float32(height)}
}

func blend(from, to, progress float64) float64 {
	return from + (to-from)*progress
}

func (view stage) caption(left, top, alpha float64, eyebrow, heading, sub, extra string) {
	if alpha <= 0 {
		return
	}
	top += 15 * (1 - alpha)
	label(view.Painter, eyebrow, left, top, 13, 2, alpha, mint, 600, false)
	title(view.Painter, heading, left-2, top+57, 52, alpha, false)
	label(view.Painter, sub, left, top+121, 22, -.35, alpha, pearl, 450, false)
	label(view.Painter, extra, left, top+153, 22, -.35, alpha, pearl, 450, false)
}

func (view stage) plane(name string, left, top, width, yaw, roll, opacity float64) {
	if opacity <= 0 {
		return
	}
	bitmap := view.assets[name]
	pixels, rows := bitmap.Size()
	height := width * float64(rows) / float64(pixels)
	screen.Draw(view.Painter, view.rect, shader.Options{
		Images: [4]*ui.Bitmap{bitmap, bitmap},
		Uniforms: map[string]any{
			"Center": [2]float64{left, top}, "Size": [2]float64{width, height},
			"Angle": [3]float64{.18 * yaw, yaw, roll}, "Radius": min(18, .043*width),
			"Alpha": opacity, "Sweep": math.Mod(view.now*.43, 3) - .7, "Wipe": 0., "Inset": 0.,
		},
	})
}

func (view stage) card(area ui.Rect, draw func()) {
	view.Shadow(area, 16, 0, 24, 49, 2, s.RGBA(0, 0, 0, .64))
	view.Fill(area, s.Hex("#141518"), 16)
	view.Clip(area, 16, draw)
	view.Border(area, s.RGBA(215, 232, 255, .31), 1, 16)
}

func (view stage) tap(left, top, at float64) {
	elapsed := view.now - at
	fade := window(elapsed, -.86, .49, .22)
	if fade <= 0 {
		return
	}
	if elapsed >= 0 {
		progress := ease(elapsed, 0, .48)
		radius := 9 + 30*progress
		ring := box(left-radius, top-radius, 2*radius, 2*radius)
		view.Fill(ring, mint.Alpha(float32(.27*(1-progress))), float32(radius))
		view.Border(ring, mint.Alpha(float32(1-progress)), 2, float32(radius))
	}
	travel := 1 - ease(elapsed, -.86, -.12)
	left += travel * 82
	top += travel*51 + math.Sin(travel*math.Pi)*13
	scale := 1 - .21*window(elapsed, -.09, .13, .09)
	var arrow ui.Path
	for index, vertex := range [][2]float64{{0, 0}, {2, 22}, {7.6, 16.5}, {12.1, 26}, {16.3, 24}, {11.8, 14.7}, {20, 14}} {
		horizontal, vertical := float32(left+scale*vertex[0]), float32(top+scale*vertex[1])
		if index == 0 {
			arrow.MoveTo(horizontal, vertical)
		} else {
			arrow.LineTo(horizontal, vertical)
		}
	}
	arrow.Close()
	view.StrokePath(&arrow, 3.4, s.Hex("#070B12").Alpha(float32(fade)))
	view.FillPath(&arrow, white.Alpha(float32(fade)))
}

func (view stage) gallery() {
	time := view.now
	open := ease(time, .05, 1.46)
	exit := ease(time, 3.5, 4.48)
	for index, name := range []string{"weather", "map", "edge", "clock", "cool", "read0", "tokyo", "panel"} {
		side := float64(index%2*2 - 1)
		row := float64(index / 2)
		depth := 1 + row*.18
		left := 640 + side*(443+136*math.Sin(row*2.4)+129*(1-open)-21*time+550*exit)
		top := 22 + row*174 + side*(100-38*time)
		width := 229 * depth
		if name == "map" || name == "read0" {
			width = 520
		}
		view.plane(name, left, top, width, -side*.55, side*.13, .76*open)
	}
	shade := .62 * window(time, -.5, 4.5, .65)
	view.Fill(view.rect, s.Hex("#040B10").Alpha(float32(shade)), 0)
	alpha := window(time, .16, 4.16, .6)
	label(view.Painter, "SCRIPTBOARD", 640, 166, 16, 5, alpha, mint, 600, true)
	title(view.Painter, "Community widgets.", 640, 247, 78, alpha, true)
	label(view.Painter, "One widget. Three ways to use it.", 640, 336, 26, -.3, window(time, 1.1, 4.12, .5), white, 450, true)
}

func (view stage) reader() {
	time := view.now
	enter := ease(time, 4.25, 5.18)
	panelOpen := ease(time, 7.18, 8.06)
	wide := ease(time, 10.6, 11.6)
	push := ease(time, 14.1, 15.8)
	fold := ease(time, 16.05, 17.27)
	exit := ease(time, 19.46, 20)
	left := blend(369+75*(1-enter), 465, wide) + 155*push + 285*fold + 560*exit
	top := blend(277, 292, panelOpen) - 22*wide + 30*(1-enter)
	width := blend(436, 409, panelOpen) + 425*wide + 177*push - 710*fold
	height := blend(436*184./338, 409*329./338, panelOpen)
	height = blend(height, (834+177*push)*552/1100, wide)
	height = blend(height, 301*590./390, fold)
	area := box(left-width/2, top-height/2, width, height)
	chrome := window(time, 5.91, 10.89, .44)
	if chrome > 0 {
		strip := box(169, 21, 400, 42)
		view.Fill(strip, s.RGBA(24, 34, 41, float32(chrome)), 12)
		view.Border(strip, mint.Alpha(float32(chrome*.17)), 1, 12)
		view.Fill(box(344, 26, 85, 32), mint.Alpha(float32(.15*panelOpen*chrome)), 8)
		label(view.Painter, "World Clock", 194, 42, 15, 0, chrome, pearl, 500, false)
		label(view.Painter, "V2EX", 386, 42, 16, .2, chrome, white, 650, true)
		label(view.Painter, "12:45", 526, 42, 15, 0, chrome, pearl, 500, true)
		view.tap(386, 45, 7.18)
	}
	if enter < 1 {
		view.plane("card", left-560*(1-enter), top, width, .56*(1-enter), .16*(1-enter), enter)
	} else {
		view.card(area, func() {
			if wide < 1 {
				if panelOpen == 0 {
					view.ImageRegion(view.assets["card"], ui.Rect{}, area)
				} else {
					scale := blend(436, 409, panelOpen)
					full := box(float64(area.X), float64(area.Y), scale, scale*329/338)
					view.ImageRegion(view.assets["panel"], ui.Rect{}, full)
					if panelOpen < 1 {
						footer := full
						footer.H = full.H * 42 / 329
						footer.Y = area.Y + area.H - footer.H
						view.ImageRegion(view.assets["panel"], box(0, 861, 1014, 126), footer)
					}
				}
			}
			if wide > 0 {
				spread := 834 + 177*push
				detail := box(left-width/2+409*(1-wide), top-spread*276/1100, spread, spread*552/1100)
				if fold > 0 {
					detail.X = area.X + area.W - detail.W
				}
				view.ImageRegion(view.assets["read0"], ui.Rect{}, detail)
				if time > 13.6 {
					change := ease(time, 13.6, 13.96)
					clip := detail
					clip.W *= float32(change)
					view.Clip(clip, 0, func() { view.ImageRegion(view.assets["read1"], ui.Rect{}, detail) })
				}
				if fold > .47 {
					narrow := box(left+width/2-301, top-301*295/390, 301, 301*590/390)
					narrow.X += float32(301 * (1 - ease(fold, .47, 1)))
					view.ImageRegion(view.assets["narrow"], ui.Rect{}, narrow)
				}
			}
		})
	}
	view.tap(338, 172, 10.6)
	view.tap(342, 206, 13.6)
	view.caption(704, 185, window(time, 4.68, 7.46, .45), "V2EX READER    /    01", "Card", "Two headlines on Home.", "A glance is enough.")
	view.caption(704, 185, window(time, 7.43, 10.98, .38), "V2EX READER    /    02", "Panel", "Five topics in the menu bar.", "Pick one to open the thread.")
	view.caption(937, 183, window(time, 11.17, 14.68, .48), "V2EX READER    /    03", "Detail", "Channels, topics, replies.", "Read without signing in.")
	view.caption(148, 178, window(time, 16.76, 19.96, .46), "V2EX    /    LIGHTWEIGHT READING", "Room to read.", "Narrow the window.", "Keep the same conversation.")
}

func (view stage) network() {
	time := view.now
	enter := ease(time, 20, 20.85)
	full := ease(time, 22.4, 23.15)
	exit := ease(time, 28.45, 29)
	width := 784 - 34*full
	height := width * blend(.296, .626, full)
	left := 815 + 735*(1-enter) + 665*exit
	area := box(left-width/2, 270-height/2, width, height)
	view.card(area, func() {
		if full < .22 {
			view.ImageRegion(view.assets["ip-home"], ui.Rect{}, box(float64(area.X), float64(area.Y), width, width*.296))
			return
		}
		image := box(float64(area.X), float64(area.Y), width, width*.626)
		name := "ip-full"
		if time >= 24.5 {
			name = "ip-masked"
		}
		view.ImageRegion(view.assets[name], ui.Rect{}, image)
		if time >= 26.2 {
			reveal := ease(time, 26.2, 26.66)
			cover := image
			cover.Y += 220
			cover.H = 249 * float32(reveal)
			view.Clip(cover, 0, func() { view.ImageRegion(view.assets["ip-isp"], ui.Rect{}, image) })
		}
	})
	view.tap(1155, 180, 22.4)
	view.tap(1160, 89, 24.5)
	view.tap(709, 234, 26.2)
	view.caption(62, 175, window(time, 20.08, 23.41, .41), "LIGHTWEIGHT DASHBOARD", "IP & latency.", "Six sites. Twelve checks each.", "Spot a timeout at a glance.")
	opacity := window(time, 23.24, 26.06, .32)
	view.caption(62, 150, opacity, "IP DASHBOARD    /    DETAIL", "Hide your IP.", "Mask addresses before", "sharing your screen.")
	if opacity > 0 {
		hidden := ease(time, 24.49, 24.72)
		label(view.Painter, "39.180.", 62, 370, 33, -.35, opacity, white, 550, false)
		label(view.Painter, "138.19", 176, 370-17*hidden, 33, -.35, opacity*(1-hidden), white, 550, false)
		label(view.Painter, "*.*", 176, 370+17*(1-hidden), 33, 1, opacity*hidden, mint, 650, false)
	}
	view.caption(62, 175, window(time, 26, 28.94, .36), "IP DASHBOARD    /    DETAIL", "Which exit?", "See the location, provider", "and sites using that IP.")
}

func (view stage) clock() {
	time := view.now
	open := ease(time, 29, 29.63)
	city := ease(time, 30.75, 31.25)
	expand := ease(time, 31.93, 32.64)
	exit := ease(time, 33.63, 34)
	width := 244 + 98*city + 363*expand
	height := 378 + 45*city - 24*expand
	left := 318 + 104*expand - 590*(1-open) - 800*exit
	area := box(left-width/2, 270-height/2, width, height)
	view.card(area, func() {
		if city < 1 {
			view.ImageRegion(view.assets["clock"], ui.Rect{}, box(float64(area.X), float64(area.Y), 244, 451))
		}
		if city > 0 {
			top := box(float64(area.X)+244*(1-city), float64(area.Y), 342, 423)
			view.ImageRegion(view.assets["tokyo"], ui.Rect{}, top)
		}
		if expand > 0 {
			detail := box(float64(area.X)+342*(1-expand), float64(area.Y), 705, 399)
			view.ImageRegion(view.assets["map"], ui.Rect{}, detail)
		}
	})
	view.tap(291, 180, 30.75)
	view.caption(826, 188, window(time, 29.04, 33.98, .46), "WORLD CLOCK MAP", "Day or night?", "Pick Tokyo. See local time", "and daylight around the world.")
}

func (view stage) forecast() {
	time := view.now
	enter := ease(time, 33.97, 34.48)
	open := ease(time, 35.25, 36)
	out := ease(time, 37.48, 38)
	left := 867 + 624*(1-enter) - 37*open + 860*out
	width := 265 + 493*open
	height := 448 - 32*open
	area := box(left-width/2, 270-height/2, width, height)
	view.card(area, func() {
		view.ImageRegion(view.assets["weather"], ui.Rect{}, box(float64(area.X), float64(area.Y), 265, 448))
		if open > 0 {
			view.ImageRegion(view.assets["weatherwide"], ui.Rect{}, box(float64(area.X)+265*(1-open), float64(area.Y), 758, 416))
		}
	})
	view.tap(958, 65, 35.25)
	view.caption(76, 180, window(time, 34.04, 37.91, .39), "PASTEL WEATHER", "Plan the day.", "From the next hour", "to the week ahead.")
}

func (view stage) access() {
	time := view.now
	appear := ease(time, 38, 38.67)
	close := ease(time, 42.6, 43)
	alpha := appear * (1 - close)
	view.plane("cool", 337-400*(1-alpha), 268, 394, .16*(1-alpha), 0, alpha)
	view.caption(651, 100, alpha, "COOLAPK READER    /    ACCOUNT ACCESS", "Read your feeds.", "On supported sites, use your own", "account to load signed-in content.")
	for index, option := range []string{"WebView sign-in", "Your own site cookie"} {
		start := 38.7 + float64(index)*1.26
		reveal := ease(time, start, start+.48) * (1 - close)
		if reveal <= 0 {
			continue
		}
		top := 308 + 65*float64(index)
		left := 651 + 18*(1-reveal)
		color := []s.Color{mint, gold}[index]
		view.Line(float32(left), float32(top), float32(left+428*reveal), float32(top), 1, pearl.Alpha(float32(.26*reveal)))
		label(view.Painter, []string{"01", "02"}[index], left, top+31, 13, 1.4, reveal, color, 650, false)
		label(view.Painter, option, left+49, top+30, 22, -.36, reveal, white, 550, false)
		if index == 1 {
			for digit := range 7 {
				visible := ease(time, 40.45+.08*float64(digit), 40.6+.08*float64(digit)) * reveal
				view.Fill(box(left+336+12*float64(digit), top+27, 6, 6), gold.Alpha(float32(visible)), 3)
			}
		}
	}
}

func (view stage) summary() {
	time := view.now
	title(view.Painter, "One widget.", 640, 84, 50, window(time, 42.94, 44.98, .25), true)
	for index, name := range []string{"card", "panel", "read0"} {
		center := []float64{184, 482, 928}[index]
		open := window(time, 42.88+float64(index)*.13, 45, .33)
		view.plane(name, center, 274+160*(1-open), []float64{263, 267, 542}[index], .12-.12*float64(index), 0, open)
		label(view.Painter, []string{"CARD", "PANEL", "DETAIL"}[index], center, 460, 15, 3, open, mint, 600, true)
	}
}

func (assets images) community(painter *ui.Painter, rect ui.Rect, time float64) {
	view := stage{painter, assets, rect, time}
	power := .94 + .72*window(time, 0, 4.8, .8) + .83*window(time, 44, 48, 1)
	silk.Draw(painter, rect, shader.Options{Uniforms: map[string]any{"Time": time, "Power": power}})
	switch {
	case time < 4.25:
		view.gallery()
	case time < 20:
		view.reader()
	case time < 29:
		view.network()
	case time < 34:
		view.clock()
	case time < 38:
		view.forecast()
	case time < 43:
		view.access()
	case time < 45:
		view.summary()
	default:
		mark(painter, rect, (time-45)*1.36, true)
	}
	for _, cut := range []float64{4.25, 20, 29, 34, 38, 43, 45} {
		fade := math.Exp(-math.Abs(time-cut) * 19)
		if fade > .002 {
			painter.Fill(rect, mint.Alpha(float32(.14*fade)), 0)
		}
	}
	painter.Fill(rect, s.Hex("#000000").Alpha(float32(1-window(time, 0, communityDuration, .35))), 0)
}
