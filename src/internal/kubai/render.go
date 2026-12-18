package kubai

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/kubai/internal/flat"
	"scriptboard/src/internal/kubai/internal/layered"
)

type Options struct {
	Size      float32
	Color     style.Color
	Variant   string
	Animation string
	Active    bool
	Label     string
}

type player struct {
	item         *definition
	flat         flat.Player
	layered      layered.Player
	paint        flat.Paint
	options      Options
	start        time.Time
	loopStart    time.Time
	from, target float64
	last         *ui.SVG
	moving       bool
}

func hex(ink style.Color) string { return fmt.Sprintf("#%02X%02X%02X", ink.R, ink.G, ink.B) }

func newPlayer(name string, options Options) *player {
	item := lookup(name, options.Variant)
	if item == nil {
		return nil
	}
	ink := options.Color
	if ink.A == 0 {
		ink = style.Hex("#23537A")
	}
	result := &player{item: item, options: options}
	if item.flat != nil {
		flat.Load(item.flat, item.Name, item.blob)
		result.paint = flat.Paint{Ink: hex(ink), Badge: hex(ink), Light: hex(ink.Mix(style.Hex("#FFFFFF"), 0.6)), Fill: hex(ink.Mix(style.Hex("#FFFFFF"), 0.8))}
	} else {
		result.layered = item.family.Player(item.blob, item.Name, hex(ink), options.Variant == "soft" || strings.HasPrefix(name, "kubai:soft:"))
	}
	return result
}

const duration = 460 * time.Millisecond

var ease = ui.CubicBezier(0.22, 1, 0.36, 1)

func (motion *player) position(now time.Time) (float64, bool) {
	if motion.from == motion.target || now.Sub(motion.start) >= duration {
		return motion.target, false
	}
	progress := float32(max(0, now.Sub(motion.start))) / float32(duration)
	return motion.from + (motion.target-motion.from)*float64(ease(progress)), true
}

func (motion *player) frame(now time.Time, on, still bool) (*ui.SVG, bool) {
	target := 0.0
	if on && !still {
		target = 1
	}
	if motion.last != nil && !motion.moving && target == motion.target {
		return motion.last, false
	}
	if motion.target != target {
		motion.from, _ = motion.position(now)
		motion.target, motion.start = target, now
	}
	if still {
		motion.from = target
	}
	var markup []byte
	if motion.item.flat != nil {
		motion.flat.Set(motion.item.flat, flat.Outline, 2, target == 1, still, now)
		markup, motion.moving = motion.flat.Frame(now, motion.paint)
	} else {
		position, moving := motion.position(now)
		markup = motion.layered.Frame(position, target == 0, motion.options.Active)
		motion.moving = moving
	}
	motion.last, _ = ui.ParseSVG(markup)
	return motion.last, motion.moving
}

func SVG(name string, ink style.Color) *ui.SVG {
	motion := newPlayer(name, Options{Color: ink})
	if motion == nil {
		return nil
	}
	svg, _ := motion.frame(time.Time{}, false, true)
	return svg
}

func (motion *player) draw(hovered bool) func(*ui.Painter, ui.Rect) {
	return func(painter *ui.Painter, box ui.Rect) {
		now := painter.Now()
		still := painter.ReduceMotion() || painter.Disabled() || motion.options.Animation == "none"
		on := hovered || painter.Hovered() || painter.Pressed()
		loop := motion.options.Animation == "loop" && !still
		var wait time.Duration
		if loop {
			if motion.loopStart.IsZero() {
				motion.loopStart = now
			}
			const cycle = 1600 * time.Millisecond
			phase := now.Sub(motion.loopStart) % cycle
			on = phase < time.Second
			wait = cycle - phase
			if on {
				wait = time.Second - phase
			}
			if motion.item.flat != nil && motion.last != nil {
				if _, continuous := motion.flat.Timing(); continuous {
					on = true
				}
			}
		}
		svg, moving := motion.frame(now, on, still)
		if svg != nil {
			painter.Image(svg, box, ui.Contain)
		}
		if moving {
			painter.AnimationFrameRate(30)
		} else if loop {
			painter.RepaintAfter(wait)
		}
	}
}

func (motion *player) view(hovered bool) ui.Element {
	size := motion.options.Size
	if size <= 0 {
		size = 16
	}
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	if motion.options.Label != "" {
		box.Role(ui.RoleImage).Label(motion.options.Label)
	}
	return box.Draw(motion.draw(hovered))
}

func View(name string, options Options) ui.Element {
	if motion := newPlayer(name, options); motion != nil {
		return motion.view(false)
	}
	return ui.Element{}
}

func InButton(button ui.Element, name string, options Options) bool {
	motion := newPlayer(name, options)
	if motion == nil {
		return false
	}
	hover, press := ui.NewSignal(false), ui.NewSignal(false)
	button.OnHover(hover.Set).OnPress(press.Set)
	ui.Dynamic(func() { motion.view(hover.Get() || press.Get()) })
	return true
}
