package barui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestImageCrossfadesOnSourceChange(t *testing.T) {
	red := solidTrayPNG(t, color.NRGBA{R: 220, G: 40, B: 40, A: 255})
	blue := solidTrayPNG(t, color.NRGBA{R: 40, G: 80, B: 220, A: 255})

	tt := ui.NewTester(func() {
		ui.Box().Style(mygostyle.Width(20), mygostyle.Height(20)).Children(func() {
			imageCrossfade(red, blue, ui.FillBox, 220*time.Millisecond)
		})
	}, 20, 20)
	tt.Frame()
	tt.Advance(110 * time.Millisecond)
	tt.Frame()
	mid := tt.Image().RGBAAt(10, 10)
	if mid.R < 48 || mid.B < 48 || mid.R > 200 || mid.B > 225 {
		t.Fatalf("mid crossfade should mix red and blue, got %+v", mid)
	}

	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if c := tt.Image().RGBAAt(10, 10); c.B < 180 || c.R > 80 {
		t.Fatalf("final frame is not the blue image: %+v", c)
	}
}

func solidTrayPNG(t *testing.T, c color.NRGBA) ui.ImageSource {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	src, err := ui.DecodeImage(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return src
}
