package barui

import (
	"image/color"
	"math"
	"testing"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func f64ptr(v float64) *float64 { return &v }

func TestParseBarBackdropAttributes(t *testing.T) {
	src := `<bar id="backdrop-spec" title="Backdrop" material="glass" opacity="0.86" background-tint="light-dark(rgba(255,255,255,0.88), rgba(20,24,30,0.72))" blur-radius="18">
  <script><![CDATA[
    export default { render() { return { panel: h("Text", {}, "ok") }; } };
  ]]></script>
</bar>`
	sp, err := bar.Parse(src)
	if err != nil {
		t.Fatalf("Parse valid backdrop attrs: %v", err)
	}
	if sp.Opacity == nil || math.Abs(*sp.Opacity-0.86) > 1e-6 {
		t.Fatalf("Opacity = %v, want 0.86", sp.Opacity)
	}
	if sp.BackgroundTint != "light-dark(rgba(255,255,255,0.88), rgba(20,24,30,0.72))" {
		t.Fatalf("BackgroundTint = %q", sp.BackgroundTint)
	}
	if sp.BlurRadius == nil || math.Abs(*sp.BlurRadius-18) > 1e-6 {
		t.Fatalf("BlurRadius = %v, want 18", sp.BlurRadius)
	}

	bad := `<bar id="bad-op" title="Bad" opacity="not-a-number"><script><![CDATA[export default { render() { return {}; } };]]></script></bar>`
	if _, err := bar.Parse(bad); err == nil {
		t.Fatal("expected parse error for invalid opacity")
	}
	badBlur := `<bar id="bad-blur" title="Bad" blur-radius="abc"><script><![CDATA[export default { render() { return {}; } };]]></script></bar>`
	if _, err := bar.Parse(badBlur); err == nil {
		t.Fatal("expected parse error for invalid blur-radius")
	}
}

func TestMeasurePanelHeightDynamicStartsAtContentHeight(t *testing.T) {
	snap := bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"preferredWidth": 300, "padding": 12},
		Children: []*bar.Node{
			{Type: "Box", Props: map[string]any{"height": 120}},
		},
	}}
	size := PanelSizing(snap)
	if !size.DynamicHeight || size.Height != 0 {
		t.Fatalf("expected dynamic height=0 panel, got %+v", size)
	}

	// Vibrancy frameless (0 border): 120 + 24 padding = 144.
	hVib := MeasurePanelHeight(snap, ThemeFor(false, true), RenderOptions{
		Width:     300,
		Material:  "glass",
		Frameless: true,
	})
	if hVib != 144 {
		t.Fatalf("MeasurePanelHeight(vibrancy) = %d, want 144 (never 512)", hVib)
	}

	// Solid framed (+2 border): 144 + 2 = 146.
	hSolid := MeasurePanelHeight(snap, ThemeFor(false, false), RenderOptions{
		Width:     300,
		Material:  "solid",
		Frameless: false,
	})
	if hSolid != 146 {
		t.Fatalf("MeasurePanelHeight(solid) = %d, want 146", hSolid)
	}

	// Bounded minHeight / maxHeight clamping.
	bounded := bar.Snapshot{Panel: &bar.Node{
		Type:     "Column",
		Props:    map[string]any{"preferredWidth": 300, "minHeight": 180, "maxHeight": 260},
		Children: []*bar.Node{{Type: "Box", Props: map[string]any{"height": 40}}},
	}}
	if got := MeasurePanelHeight(bounded, ThemeFor(false, true), RenderOptions{Width: 300, Frameless: true}); got != 180 {
		t.Fatalf("bounded minHeight measure = %d, want 180", got)
	}
}

func TestResolvePanelBackdropDefaultsAndOverrides(t *testing.T) {
	plainSnap := bar.Snapshot{Panel: &bar.Node{Type: "Column", Props: map[string]any{"preferredWidth": 300}}}

	// 1. Default vibrant Light panel adds frosted white surface veil even when Frameless.
	lightBD := ResolvePanelBackdrop(plainSnap, ThemeFor(false, true), RenderOptions{Material: "glass", Frameless: true})
	if lightBD.Surface.R != 255 || lightBD.Surface.G != 255 || lightBD.Surface.B != 255 || lightBD.Surface.A < 190 {
		t.Fatalf("default vibrant light surface = %+v, want frosted white veil", lightBD.Surface)
	}

	// 2. Default vibrant Dark panel adds translucent dark surface veil.
	darkBD := ResolvePanelBackdrop(plainSnap, ThemeFor(true, true), RenderOptions{Material: "glass", Frameless: true})
	if darkBD.Surface.A < 160 || darkBD.Surface.R > 40 {
		t.Fatalf("default vibrant dark surface = %+v, want dark translucent veil", darkBD.Surface)
	}

	// 3. Manifest opacity & blurRadius.
	specBD := ResolvePanelBackdrop(plainSnap, ThemeFor(false, true), RenderOptions{
		Material:     "glass",
		Frameless:    true,
		PanelOpacity: f64ptr(0.5),
		BlurRadius:   f64ptr(16),
	})
	if specBD.Surface.A < 120 || specBD.Surface.A > 135 {
		t.Fatalf("spec opacity 0.5 alpha = %d, want ~128", specBD.Surface.A)
	}
	if specBD.BlurRadius != 16 {
		t.Fatalf("spec blurRadius = %v, want 16", specBD.BlurRadius)
	}

	// 4. Root panel props override manifest & support light-dark() tint + opacity composition.
	overrideSnap := bar.Snapshot{Panel: &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"preferredWidth": 300,
			"backgroundTint": "light-dark(#F5F7FA, #11151D)",
			"opacity":        0.9,
			"blurRadius":     24,
		},
	}}
	ovLight := ResolvePanelBackdrop(overrideSnap, ThemeFor(false, true), RenderOptions{
		Material:     "glass",
		Frameless:    true,
		PanelOpacity: f64ptr(0.4),
		BlurRadius:   f64ptr(8),
	})
	if ovLight.Surface.R != 0xF5 || ovLight.Surface.G != 0xF7 || ovLight.Surface.B != 0xFA || ovLight.Surface.A < 225 {
		t.Fatalf("light-dark light branch = %+v", ovLight.Surface)
	}
	if ovLight.BlurRadius != 24 {
		t.Fatalf("root blurRadius = %v, want 24", ovLight.BlurRadius)
	}
	ovDark := ResolvePanelBackdrop(overrideSnap, ThemeFor(true, true), RenderOptions{Material: "glass", Frameless: true})
	if ovDark.Surface.R != 0x11 || ovDark.Surface.G != 0x15 || ovDark.Surface.B != 0x1D || ovDark.Surface.A < 225 {
		t.Fatalf("light-dark dark branch = %+v", ovDark.Surface)
	}

	// 5. Explicit opacity=0 clears veil completely.
	zeroSnap := bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"opacity": 0.0},
	}}
	zeroBD := ResolvePanelBackdrop(zeroSnap, ThemeFor(false, true), RenderOptions{Material: "glass", Frameless: true})
	if zeroBD.Surface.A != 0 {
		t.Fatalf("opacity=0 alpha = %d, want 0", zeroBD.Surface.A)
	}

	// 6. Root panel with explicit gradient (e.g. HUD Rhythm) keeps Frameless container transparent unless overridden.
	gradSnap := bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"gradient": map[string]any{"from": "#101218", "to": "#080A0E"}},
	}}
	gradBD := ResolvePanelBackdrop(gradSnap, ThemeFor(true, true), RenderOptions{Material: "hud", Frameless: true})
	if gradBD.Surface.A != 0 {
		t.Fatalf("explicit root gradient should keep frameless container transparent, got alpha=%d", gradBD.Surface.A)
	}
}

func TestBackdropPreventsBlackBleedAndAppliesBlur(t *testing.T) {
	// Render a frameless vibrant Light panel over pure black (#000000).
	// Default surface veil must lighten the content area so black never bleeds directly through.
	snap := bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"preferredWidth": 240, "padding": 16},
		Children: []*bar.Node{
			{Type: "Box", Props: map[string]any{"height": 80}},
		},
	}}
	tt := ui.NewTester(func() {
		ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(mygostyle.RGB(0, 0, 0))).Children(func() {
			RenderPanel(snap, ThemeFor(false, true), RenderOptions{
				Width:         240,
				Material:      "glass",
				Frameless:     true,
				OnPanelHeight: func(int) {},
			})
		})
	}, 240, 112)
	tt.SetDark(false)
	tt.SetVibrancy(true)
	tt.Frame()
	tt.Frame()

	img := tt.Image()
	if img == nil {
		t.Fatal("nil rendered image")
	}
	px := img.RGBAAt(120, 56)
	if px.R < 190 || px.G < 190 || px.B < 190 {
		t.Fatalf("black background bled through vibrant light panel: pixel=%+v, want light frosted surface (>=190)", px)
	}

	// Verify blurRadius blurs a striped backdrop underneath an overlay panel/container.
	blurSnap := bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"preferredWidth": 200, "opacity": 0.0, "blurRadius": 12},
		Children: []*bar.Node{
			{Type: "Box", Props: map[string]any{"height": 60}},
		},
	}}
	renderStripes := func(withBlur bool) color.RGBA {
		tester := ui.NewTester(func() {
			ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Children(func() {
				// Alternating black & white 10px stripes behind the panel.
				ui.Row().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Left(0), mygostyle.Width(200), mygostyle.Height(60)).Children(func() {
					for i := 0; i < 20; i++ {
						c := mygostyle.RGB(0, 0, 0)
						if i%2 == 1 {
							c = mygostyle.RGB(255, 255, 255)
						}
						ui.Box().Style(mygostyle.Width(10), mygostyle.Height(60), mygostyle.Background(c))
					}
				})
				if withBlur {
					RenderPanel(blurSnap, ThemeFor(false, true), RenderOptions{
						Width:         200,
						Material:      "glass",
						Frameless:     true,
						OnPanelHeight: func(int) {},
					})
				}
			})
		}, 200, 60)
		tester.Frame()
		tester.Frame()
		return tester.Image().RGBAAt(5, 30) // center of a black stripe (x=0..9)
	}

	rawBlack := renderStripes(false)
	blurred := renderStripes(true)
	if rawBlack.R > 10 {
		t.Fatalf("expected raw black stripe pixel ~0, got %+v", rawBlack)
	}
	if blurred.R < 30 {
		t.Fatalf("expected blurRadius=12 to blend adjacent white stripes into black stripe, got %+v", blurred)
	}

	// Verify root opacity is stripped from the inner root node so children keep full contrast.
	content := PanelSizing(bar.Snapshot{Panel: &bar.Node{
		Type:  "Column",
		Props: map[string]any{"preferredWidth": 240, "opacity": 0.4, "backgroundTint": "#FFFFFF", "blurRadius": 10},
	}}).Content(&bar.Node{
		Type:  "Column",
		Props: map[string]any{"preferredWidth": 240, "opacity": 0.4, "backgroundTint": "#FFFFFF", "blurRadius": 10},
	})
	for _, stripped := range []string{"opacity", "backgroundTint", "blurRadius"} {
		if _, exists := content.Props[stripped]; exists {
			t.Fatalf("root panel prop %q was not stripped from content node", stripped)
		}
	}
}
