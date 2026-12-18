package kubai

import (
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"io"
	"time"

	"github.com/egoist/mygo/style"
)

func Preview(output io.Writer, name, variant string, size int, dark bool) (int, error) {
	ink, paper := style.Hex("#23537A"), color.RGBA{245, 244, 240, 255}
	if dark {
		ink, paper = style.Hex("#91BDEA"), color.RGBA{28, 28, 31, 255}
	}
	motion := newPlayer(name, Options{Variant: variant, Color: ink})
	if motion == nil {
		return 0, fmt.Errorf("unknown Kubai icon or variant %q %q", name, variant)
	}
	size = max(16, min(128, size))
	colors := append(color.Palette{paper, color.RGBA{ink.R, ink.G, ink.B, 255}}, palette.WebSafe...)
	var animation gif.GIF
	start := time.Unix(1, 0)
	for index := range 33 {
		svg, _ := motion.frame(start.Add(time.Duration(index)*50*time.Millisecond), index >= 1 && index < 21, false)
		if svg == nil {
			return 0, fmt.Errorf("invalid frame for %q", name)
		}
		canvas := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.Draw(canvas, canvas.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
		draw.Draw(canvas, canvas.Bounds(), svg.Image(size, size, color.Black), image.Point{}, draw.Over)
		frame := image.NewPaletted(canvas.Bounds(), colors)
		draw.Draw(frame, frame.Bounds(), canvas, image.Point{}, draw.Src)
		animation.Image = append(animation.Image, frame)
		animation.Delay = append(animation.Delay, 5)
	}
	animation.Delay[0] = 30
	return len(animation.Image), gif.EncodeAll(output, &animation)
}
