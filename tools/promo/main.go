package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const fps = 30
const duration = 30

type images map[string]*ui.Bitmap

var white = s.Hex("#F5F6FA")
var ice = s.Hex("#9BCFFF")
var gold = s.Hex("#F4BC80")

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func ease(time, from, to float64) float64 {
	amount := min(1, max(0, (time-from)/(to-from)))
	return amount * amount * (3 - 2*amount)
}

func window(time, from, to, fade float64) float64 {
	return ease(time, from, from+fade) * (1 - ease(time, to-fade, to))
}

func label(painter *ui.Painter, text string, left, center, size, tracking, opacity float64, color s.Color, weight s.Weight, alignCenter bool) {
	if opacity <= 0 || text == "" {
		return
	}
	style := s.Of(s.FontSize(float32(size)), s.FontWeight(weight), s.LetterSpacing(float32(tracking)))
	layout := painter.ShapeText(text, style, 0)
	origin := float32(left)
	if alignCenter {
		origin -= layout.Width * .5
	}
	painter.Text(layout, origin, float32(center)-layout.Height*.5, color.Alpha(float32(opacity)))
}

func title(painter *ui.Painter, text string, left, center, size, opacity float64, centered bool) {
	label(painter, text, left, center+12*(1-opacity), size, -size*.026, opacity, white, 600, centered)
}

type panel struct {
	name                 string
	left, top, width     float64
	yaw, pitch, roll     float64
	sweep, wipe, opacity float64
}

func (assets images) project(painter *ui.Painter, rect ui.Rect, shot panel) {
	if shot.opacity <= 0 {
		return
	}
	bitmap := assets[shot.name]
	width, height := bitmap.Size()
	inset := 0
	if width < 1500 {
		inset = 48
	}
	panelHeight := shot.width * float64(height-2*inset) / float64(width-2*inset)
	screen.Draw(painter, rect, shader.Options{
		Images: [4]*ui.Bitmap{bitmap, assets["home-light"]},
		Uniforms: map[string]any{
			"Center": [2]float64{shot.left, shot.top}, "Size": [2]float64{shot.width, panelHeight},
			"Angle":  [3]float64{shot.pitch, shot.yaw, shot.roll},
			"Radius": min(22, shot.width*.046), "Inset": float64(inset),
			"Alpha": shot.opacity, "Sweep": shot.sweep, "Wipe": shot.wipe,
		},
	})
}

func mark(painter *ui.Painter, rect ui.Rect, time float64, ending bool) {
	arrive := 1 - math.Pow(1-ease(time, 0, 1.95), 2)
	size, offset := 540., -72.*arrive
	distance := 1.08 + 3.78*arrive + .14*time
	if ending {
		offset = -77 * arrive
		distance = 1.7 + 4.3*arrive + .05*time
	}
	rect.Y = float32(offset)
	rect.H = float32(size)
	bento.Draw(painter, rect, shader.Options{Uniforms: map[string]any{
		"Distance": distance, "Spread": .85 * (1 - arrive),
		"Spin": [3]float64{.83 * (1 - arrive), -.82 * (1 - arrive), .5 * (1 - arrive)},
		"Key":  1.26 - .86*time,
	}})
	title(painter, "ScriptBoard", 640, 330, 82, ease(time, .94, 1.78), true)
	if ending {
		label(painter, "Your desktop, scripted.", 640, 398, 24, -.35, ease(time, 1.5, 2.18), white, 400, true)
		label(painter, "scriptboard.pages.dev", 640, 484, 14, .8, ease(time, 1.98, 2.56), ice, 500, true)
	}
}

func (assets images) script(painter *ui.Painter, rect ui.Rect, time float64) {
	enter := ease(time, .05, .72)
	exit := ease(time, 3.57, 4)
	left := 136 + 25*(1-enter) - 100*exit
	label(painter, "SCRIPTBOARD    /    .BAR", left, 106, 13, 2, enter*(1-exit), ice, 550, false)
	title(painter, "From script to widget.", left, 167, 52, enter*(1-exit), false)
	lines := []string{"return {", `  tray: {`, `    title: number(value(-1, 0)) + " req/s"`, `  },`, `  panel, detail`, `}`}
	for index, line := range lines {
		start := .28 + .245*float64(index)
		count := int(math.Ceil(float64(len(line)) * ease(time, start, start+.32)))
		if count == 0 {
			continue
		}
		color := white
		if index == 0 || index == 5 {
			color = ice
		}
		if index == 2 {
			color = gold
		}
		layout := painter.ShapeText(line[:count], s.Of(s.Font("monospace"), s.FontSize(17)), 0)
		painter.Text(layout, float32(left), float32(244+index*30), color.Alpha(float32((1-exit)*.91)))
	}
	open := 1 - math.Pow(1-ease(time, .42, 1.85), 3)
	index := min(3, max(0, int((time-1.25)*1.6)))
	assets.project(painter, rect, panel{
		name: fmt.Sprintf("pulse%d", index), left: 959 + 367*(1-open) - 210*exit, top: 268 + 49*(1-open),
		width: 345 + time*6 + 236*exit, yaw: -.56 + .53*open - .24*exit, pitch: .12 - .036*time,
		roll: .15 * (1 - open), opacity: open * (1 - exit), sweep: 1.88 - .55*time,
	})
}

func (assets images) cities(painter *ui.Painter, rect ui.Rect, time float64) {
	index := 0
	if time >= 1.5 {
		index = 1
	}
	if time >= 2.5 {
		index = 2
	}
	start := []float64{0, 1.5, 2.5}[index]
	place := []string{"Shanghai", "Tokyo", "Singapore"}[index]
	code := []string{"SHA", "TYO", "SIN"}[index]
	ink := []s.Color{ice, s.Hex("#65D4BA"), gold}[index]
	kick := math.Exp(-5 * (time - start))
	exit := ease(time, 3.53, 4)
	progress := time / 4
	assets.project(painter, rect, panel{
		name: fmt.Sprintf("region%d", index), left: 389 + 32*progress - 360*exit, top: 270 + 8*progress,
		width: 588 + 23*kick - 18*progress, yaw: .26 - .32*progress, pitch: -.087 + .16*progress, roll: .018 - .04*progress,
		opacity: 1 - exit, sweep: -.26 + 1.52*(time-start),
	})
	fade := (1 - kick*kick) * (1 - exit)
	label(painter, "PULSE    /    "+code, 799, 193, 14, 2.4, fade, ink, 600, false)
	title(painter, place, 796, 257, 69, fade, false)
	label(painter, "Traffic by region", 800, 324, 23, -.4, fade, white, 400, false)
}

func (assets images) menu(painter *ui.Painter, rect ui.Rect, time float64) {
	fade := window(time, 0, 3.4, .42)
	title(painter, "In your menu bar.", 640, 61, 47, fade, true)
	for _, index := range []int{-2, 2, -1, 1, 0} {
		depth := float64(index)
		side := math.Abs(depth)
		enter := 1 - math.Pow(1-ease(time, side*.13, .98+side*.13), 3)
		exit := ease(time, 3.35+side*.11, 4)
		name := []string{"world-clock-map", "native-glass", "matrix-minimal", "pulse0", "bento-glass"}[index+2]
		assets.project(painter, rect, panel{
			name: name, left: 640 + depth*(249-14*side+48*(1-enter)+4*time) + 20*(time-2),
			top:   301 + 4*side + 350*(1-enter) - 530*exit,
			width: 292 - 53*side + 2*time, yaw: -.23 * depth, pitch: .19 * (1 - enter), roll: -.036 * depth,
			opacity: enter * (1 - exit), sweep: time*.57 - .2 - depth*.2,
		})
	}
}

func (assets images) dashboard(painter *ui.Painter, rect ui.Rect, time float64) {
	open := 1 - math.Pow(1-ease(time, 0, 1.78), 2)
	exit := ease(time, 4, 4.62)
	wipe := 1.32 * ease(time, 1.7, 2.72)
	title(painter, "On your desktop.", 640, 57, 47, window(time, .85, 4.08, .45), true)
	assets.project(painter, rect, panel{
		name: "home-dark", left: 640 + 198*(1-open), top: 304 + 93*(1-open),
		width: 1460 - 569*open + time*6 + 350*exit, yaw: .48*(1-open) - .035*time, pitch: .35*(1-open) + .048,
		roll: -.15 * (1 - open), sweep: time*.46 - .15, wipe: wipe, opacity: (1 - exit) * ease(time, 0, .24),
	})
}

func (assets images) draw(painter *ui.Painter, rect ui.Rect, time float64) {
	energy := 1.32*window(time, -.3, 4, .54) + .15*window(time, 6.5, 19, .68) + 1.74*window(time, 23, 26.4, .78) + .24*window(time, 26, 30, 1)
	lift := .165*ease(time, 0, 1) - .16*ease(time, 2.6, 4) + .32*window(time, 6, 19, 1)
	light := .38 * window(time, 20.7, 23.75, .88)
	atmosphere.Draw(painter, rect, shader.Options{Uniforms: map[string]any{
		"Time": time, "Energy": energy, "Lift": lift, "Light": light,
	}})
	if time < 4.9 || time > 23 {
		flight(painter, time)
	}
	switch {
	case time < 4:
		title(painter, "A world of signals.", 640, 172, 61, window(time, .42, 3.64, .73), true)
	case time < 7:
		mark(painter, rect, time-4, false)
	case time < 11:
		assets.script(painter, rect, time-7)
	case time < 15:
		assets.cities(painter, rect, time-11)
	case time < 19:
		assets.menu(painter, rect, time-15)
	case time < 23.62:
		assets.dashboard(painter, rect, time-19)
	case time >= 26:
		mark(painter, rect, time-26, true)
	}
	for _, cut := range []float64{4, 7, 11, 15, 19, 26} {
		power := math.Exp(-math.Abs(cut-time) * 24)
		if power > .002 {
			painter.Fill(rect, ice.Alpha(float32(.19*power)), 0)
		}
	}
	dim := 1 - window(time, -.15, 30, .48)
	if dim > 0 {
		painter.Fill(rect, s.Hex("#000000").Alpha(float32(dim)), 0)
	}
}

func main() {
	out := flag.String("o", "ScriptBoard.mp4", "MP4 or still PNG path")
	still := flag.Float64("still", -1, "render one frame at this second")
	samples := flag.Int("samples", 3, "motion blur samples")
	scale := flag.Float64("scale", 2, "pixels per DIP")
	community := flag.Bool("community", false, "render the Community film")
	flag.Parse()
	assets := images{}
	folder, seconds, compose, music := "assets", duration, assets.draw, score
	if *community {
		folder, seconds, compose, music = "community", communityDuration, assets.community, communityScore
		if *out == "ScriptBoard.mp4" {
			*out = "ScriptBoard-Community-EN.mp4"
		}
	}
	paths, err := filepath.Glob(filepath.Join("tools/promo", folder, "*.png"))
	check(err)
	if len(paths) == 0 {
		log.Fatal("Run from the ScriptBoard repository root")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		check(err)
		name := filepath.Base(path)
		assets[name[:len(name)-4]], err = ui.DecodeBitmap(data)
		check(err)
	}
	var soundtrack *render.Sound
	if *still < 0 {
		soundtrack = music()
	}
	comp := render.Composition{
		Width: int(1280 * *scale), Height: int(540 * *scale), Scale: float32(*scale),
		FPS: fps, Frames: fps * seconds, Dark: true, Locale: "en",
		MotionBlur: render.MotionBlur{Samples: *samples, Shutter: 175},
		View: func(frame render.Frame) {
			if soundtrack != nil {
				frame.Audio(soundtrack)
			}
			ui.DynamicOn(frame.Seconds, func(time float64) {
				render.Layer().Draw(func(painter *ui.Painter, rect ui.Rect) { compose(painter, rect, time) })
			})
		},
	}
	options := render.Options{Bitrate: 24000000, AudioBitrate: 256000, ConstantFrameRate: true, Workers: 1,
		Progress: func(progress render.Progress) {
			if progress.Done%90 == 0 || progress.Done == progress.Frames {
				fmt.Printf("%s %d/%d in %v\n", progress.Renderer, progress.Done, progress.Frames, progress.Elapsed)
			}
		},
	}
	if *still >= 0 {
		comp.MotionBlur.Samples = 1
		picture, err := render.Still(comp, int(*still*fps), options)
		check(err)
		file, err := os.Create(*out)
		check(err)
		check(png.Encode(file, picture))
		check(file.Close())
		return
	}
	check(render.Video(context.Background(), comp, *out, options))
}
