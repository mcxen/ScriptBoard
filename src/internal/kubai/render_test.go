package kubai

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCatalogFrames(t *testing.T) {
	for variant, count := range map[string]int{"line": 1450, "duotone": 814, "color": 3166} {
		items := Search("", variant, "")
		if len(items) != count {
			t.Fatalf("%s: %d", variant, len(items))
		}
		for _, item := range items {
			if !Has(item.Name) {
				t.Fatal(item.Name)
			}
			if testing.Short() {
				continue
			}
			motion := newPlayer(item.Name, Options{})
			now := time.Unix(100, 0)
			for _, offset := range []time.Duration{0, time.Millisecond, 163 * time.Millisecond} {
				if svg, _ := motion.frame(now.Add(offset), offset > 0, false); svg == nil {
					t.Fatalf("invalid frame %s at %v", item.Name, offset)
				}
			}
		}
	}
	if Has("kubai:unknown-name-here") || Has("camera") || !Has("kubai:camera") || len(Search("相机", "", "")) == 0 {
		t.Fatal("lookup mismatch")
	}
}

func TestMotionAndRest(t *testing.T) {
	for _, name := range []string{"kubai:download", "kubai:camera", "kubai:sync", "kubai:duotone:folder", "kubai:color:folder", "kubai:soft:folder"} {
		motion := newPlayer(name, Options{})
		if motion == nil {
			t.Fatal(name)
		}
		now := time.Unix(100, 0)
		rest, moving := motion.frame(now, false, false)
		if rest == nil || moving {
			t.Fatalf("%s did not rest", name)
		}
		motion.frame(now, true, false)
		mid, _ := motion.frame(now.Add(170*time.Millisecond), true, false)
		if mid == nil || bytes.Equal(rest.Image(48, 48, color.Black).Pix, mid.Image(48, 48, color.Black).Pix) {
			t.Errorf("%s did not move", name)
		}
		if _, moving := motion.frame(now.Add(180*time.Millisecond), true, true); moving {
			t.Errorf("%s ignored reduced motion", name)
		}
	}
}

func TestParentHoverAndClick(t *testing.T) {
	clicks := 0
	tester := ui.NewTester(func() {
		button := ui.ButtonBase().Style(style.Width(140), style.Height(42)).Label("Download").OnClick(func() { clicks++ })
		button.Children(func() {
			InButton(button, "kubai:download", Options{Size: 32})
		})
	}, 160, 80)
	tester.Frame()
	original := bytes.Clone(tester.Image().Pix)
	tester.MoveTo(ui.Point{X: 110, Y: 20})
	tester.Frame()
	tester.Advance(166 * time.Millisecond)
	if bytes.Equal(original, tester.Image().Pix) {
		t.Fatal("hovering the parent did not animate the icon")
	}
	if err := tester.Click("Download"); err != nil || clicks != 1 {
		t.Fatalf("%v with %d clicks", err, clicks)
	}
}

func TestLoopAndReducedMotion(t *testing.T) {
	for _, mode := range []string{"hover", "loop", "none"} {
		tester := ui.NewTester(func() {
			View("kubai:download", Options{Size: 46, Animation: mode})
		}, 64, 64)
		tester.Frame()
		before := bytes.Clone(tester.Image().Pix)
		if mode != "loop" {
			tester.MoveTo(ui.Point{X: 20, Y: 20})
			tester.Frame()
		}
		tester.Advance(160 * time.Millisecond)
		if changed := !bytes.Equal(before, tester.Image().Pix); changed != (mode != "none") {
			t.Errorf("mode %s changed=%v", mode, changed)
		}
		tester.SetReduceMotion(true)
		tester.Frame()
		settled := bytes.Clone(tester.Image().Pix)
		tester.Advance(time.Second)
		if !bytes.Equal(settled, tester.Image().Pix) {
			t.Errorf("mode %s still moving after ReduceMotion", mode)
		}
	}
}
