package main

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

func TestTrayPanelHeightLimits(t *testing.T) {
	display := displayInfo{Bounds: mygo.Rectangle{Height: 720}, WorkArea: mygo.Rectangle{Height: 480}}
	if display.panelHeight(900) != 466 || display.panelHeight(320) != 320 {
		t.Fatal("tray height must fit the work area without stretching short panels")
	}
	display.WorkArea.Height = 0
	if display.panelHeight(900) != 706 {
		t.Fatal("missing work area should fall back to screen bounds")
	}
	display.Bounds.Height = 0
	if display.panelHeight(900) != 900 || display.panelHeight(0) != 1 {
		t.Fatal("invalid display metrics should preserve a positive height")
	}
}

func TestStableFlyoutKeepsHeightOnImplicitPage(t *testing.T) {
	view := barViewport{width: 320, height: 580, stable: true}
	panel := &bar.Node{Type: "Column"}
	size := view.panelSizing(bar.Snapshot{Panel: panel})
	if size.DynamicHeight || !size.NeedsOuterScroll(panel) || size.CardHeight() != 580 {
		t.Fatalf("stable viewport lost its height on page change: %+v", size)
	}
}

func TestResolveTargetDisplayBuiltInAndExternal(t *testing.T) {
	internal := displayInfo{
		ID:       1,
		Label:    "Built-in Retina Display",
		Internal: true,
		Primary:  true,
		Bounds:   mygo.Rectangle{X: 0, Y: 0, Width: 1512, Height: 982},
		WorkArea: mygo.Rectangle{X: 0, Y: 38, Width: 1512, Height: 944},
	}
	external := displayInfo{
		ID:       2,
		Label:    "Studio Display",
		Internal: false,
		Primary:  false,
		Bounds:   mygo.Rectangle{X: 1512, Y: 0, Width: 2560, Height: 1440},
		WorkArea: mygo.Rectangle{X: 1512, Y: 25, Width: 2560, Height: 1415},
	}
	displays := []displayInfo{internal, external}
	trayOnInternal := mygo.Rectangle{X: 1200, Y: 4, Width: 60, Height: 24}
	trayOnExternal := mygo.Rectangle{X: 3600, Y: 4, Width: 60, Height: 24}

	// 1. Default ("cursor"): clicking on external opens on external with native popover when tray is on external
	target, pop, _ := resolveTargetDisplay(displays, "", mygo.Point{X: 3620, Y: 12}, trayOnExternal, 300, 512)
	if target.ID != 2 || !pop {
		t.Fatalf("cursor on external: got target=%d pop=%v, want target=2 pop=true", target.ID, pop)
	}

	// 2. Default ("cursor"): clicking on external while trayBounds still reports internal -> switches to external window
	target, pop, pos := resolveTargetDisplay(displays, "cursor", mygo.Point{X: 2800, Y: 10}, trayOnInternal, 300, 512)
	if target.ID != 2 || pop {
		t.Fatalf("cursor on external with internal tray: got target=%d pop=%v, want target=2 pop=false", target.ID, pop)
	}
	if pos.X < external.WorkArea.X || pos.X+300 > external.WorkArea.X+external.WorkArea.Width {
		t.Fatalf("pos.X=%d out of external work area %+v", pos.X, external.WorkArea)
	}

	// 3. Forced "external" while clicked on internal -> opens on external display clamped inside external work area
	target, pop, pos = resolveTargetDisplay(displays, "external", mygo.Point{X: 1220, Y: 12}, trayOnInternal, 300, 512)
	if target.ID != 2 || pop {
		t.Fatalf("forced external: got target=%d pop=%v, want target=2 pop=false", target.ID, pop)
	}
	if pos.X < external.WorkArea.X || pos.Y < external.WorkArea.Y {
		t.Fatalf("pos=%+v not inside external work area %+v", pos, external.WorkArea)
	}

	// 4. Forced "internal" while clicked on external -> opens on internal display
	target, pop, pos = resolveTargetDisplay(displays, "internal", mygo.Point{X: 3620, Y: 12}, trayOnExternal, 300, 512)
	if target.ID != 1 || pop {
		t.Fatalf("forced internal: got target=%d pop=%v, want target=1 pop=false", target.ID, pop)
	}
	if pos.X < internal.WorkArea.X || pos.X+300 > internal.WorkArea.X+internal.WorkArea.Width {
		t.Fatalf("pos.X=%d out of internal work area %+v", pos.X, internal.WorkArea)
	}

	// 5. Displays summary labels built-in vs external
	summary := displaysSummary(displays)
	if !strings.Contains(summary, "内接") || !strings.Contains(summary, "外接") {
		t.Fatalf("unexpected displaysSummary: %q", summary)
	}
}

func TestTrayFlyoutOptionsNonActivating(t *testing.T) {
	opts := trayFlyoutOptions(nil, 300, 420, mygo.VibrancyPopover, func() {})
	if opts.Popover {
		t.Fatalf("opts.Popover = true, want false so clicking menubar does not call activateIgnoringOtherApps and raise main window")
	}
	if !opts.Focusable || !opts.Shadow || opts.CornerRadius != 14 {
		t.Fatalf("unexpected flyout presentation options: Focusable=%v Shadow=%v CornerRadius=%d", opts.Focusable, opts.Shadow, opts.CornerRadius)
	}
	if opts.Placement != mygo.PlacementBottom || opts.Gap != 4 || opts.Width != 300 || opts.Height != 420 {
		t.Fatalf("unexpected flyout geometry options: Placement=%q Gap=%d Width=%d Height=%d", opts.Placement, opts.Gap, opts.Width, opts.Height)
	}
	if opts.Vibrancy != mygo.VibrancyPopover {
		t.Fatalf("opts.Vibrancy = %q, want %q", opts.Vibrancy, mygo.VibrancyPopover)
	}
	if wantHidden := runtime.GOOS == "darwin"; opts.Hidden != wantHidden {
		t.Fatalf("opts.Hidden = %v, want %v", opts.Hidden, wantHidden)
	}
	if opts.BackgroundColor != "" {
		t.Fatalf("opts.BackgroundColor = %q, want empty for vibrancy popover", opts.BackgroundColor)
	}

	solidOpts := trayFlyoutOptions(nil, 300, 420, mygo.VibrancyNone, func() {})
	if solidOpts.BackgroundColor == "" {
		t.Fatalf("solid flyout BackgroundColor = empty, want opaque light-dark color")
	}
}

func TestTrayPanelWindowOptionsNonActivating(t *testing.T) {
	opts := trayPanelWindowOptions(mygo.Point{X: 100, Y: 40}, 300, 320, mygo.VibrancyPopover, nil)
	if !opts.Panel || !opts.Frameless || !opts.Transparent || !opts.AlwaysOnTop || !opts.SkipTaskbar {
		t.Fatalf("unexpected window panel options: %+v", opts)
	}
	if opts.Vibrancy != mygo.VibrancyPopover || opts.CornerRadius != 14 {
		t.Fatalf("unexpected vibrancy/radius: Vibrancy=%q CornerRadius=%d", opts.Vibrancy, opts.CornerRadius)
	}
	if opts.Width != 300 || opts.Height != 320 || opts.X != 100 || opts.Y != 40 {
		t.Fatalf("unexpected bounds: %dx%d at (%d,%d)", opts.Width, opts.Height, opts.X, opts.Y)
	}
	if wantHidden := runtime.GOOS == "darwin"; opts.Hidden != wantHidden {
		t.Fatalf("opts.Hidden = %v, want %v", opts.Hidden, wantHidden)
	}

	solidOpts := trayPanelWindowOptions(mygo.Point{X: 10, Y: 20}, 300, 320, mygo.VibrancyNone, nil)
	if solidOpts.Transparent {
		t.Fatalf("solid panel Transparent = true, want false when Vibrancy is VibrancyNone")
	}
}

func TestBarPanelVibrancyBlurRadius(t *testing.T) {
	low, high := 6.0, 20.0
	if got := barPanelVibrancy("glass", nil); got != mygo.VibrancyGlass {
		t.Fatalf("glass default = %q, want %q", got, mygo.VibrancyGlass)
	}
	if got := barPanelVibrancy("glass", &low); got != mygo.VibrancyGlassClear {
		t.Fatalf("glass low blur = %q, want %q", got, mygo.VibrancyGlassClear)
	}
	if got := barPanelVibrancy("glass", &high); got != mygo.VibrancyGlass {
		t.Fatalf("glass high blur = %q, want %q", got, mygo.VibrancyGlass)
	}
	if got := barPanelVibrancy("solid", &high); got != mygo.VibrancyNone {
		t.Fatalf("solid = %q, want %q", got, mygo.VibrancyNone)
	}
}

func TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening(t *testing.T) {
	const src = `<bar id="dyn-first-open" title="Dynamic First Open" material="glass">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "Dyn" },
          panel: h("Column", { preferredWidth: 312, padding: 14, gap: 8 },
            h("Text", { fontSize: 14, fontWeight: 600 }, "Compact Panel"),
            h("Box", { height: 96 })
          )
        };
      }
    };
  ]]></script>
</bar>`
	host := newTestApp(t)
	host.ensureRev()
	t.Cleanup(host.closeBarInstances)
	sc, err := host.importBarSource(src)
	if err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	inst, sp, err := host.ensureBarInstance(sc)
	if err != nil {
		t.Fatalf("ensureBarInstance: %v", err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("instance did not settle")
	}

	view := host.barFlyoutViewport(inst, sp.Material, barui.DefaultPanelHeight)
	if view.width != 312 {
		t.Fatalf("view.width = %d, want 312", view.width)
	}
	if view.height <= 96 || view.height >= 260 {
		t.Fatalf("dynamic-height panel initial height = %d, want compact measured height (not 512 default)", view.height)
	}

	// Opening the flyout directly at the measured height should need zero post-open resize
	// and must paint a light frosted surface veil over a pure black backdrop.
	resizeCalls := 0
	view.resize = panelHeightUpdater(view.height, func(int) { resizeCalls++ })
	vib := ui.NewSignal(runtime.GOOS != "linux")
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0))).Children(func() {
			host.barFlyoutView(sc.ID, view, vib)
		})
	}, float32(view.width), float32(view.height))
	tt.SetDark(false)
	tt.SetVibrancy(runtime.GOOS != "linux")
	settle(tt)
	settle(tt)

	if resizeCalls != 0 {
		t.Fatalf("expected 0 post-open resize calls when created at measured height %d, got %d", view.height, resizeCalls)
	}
	vib.Set(true)
	tt.SetVibrancy(true)
	settle(tt)
	settle(tt)
	px := tt.Image().RGBAAt(view.width/2, view.height-20)
	if px.R < 190 || px.G < 190 || px.B < 190 {
		t.Fatalf("black backdrop bled through light vibrant flyout: pixel=%+v", px)
	}

	// Verify the non-vibrant (Linux) measurement path in an isolated host so
	// two live testers do not ping-pong inst.SetAppearance on the same instance.
	t.Run("non-vibrant", func(t *testing.T) {
		nvHost := newTestApp(t)
		nvHost.ensureRev()
		t.Cleanup(nvHost.closeBarInstances)
		nvSC, err := nvHost.importBarSource(src)
		if err != nil {
			t.Fatalf("importBarSource: %v", err)
		}
		nvInst, nvSP, err := nvHost.ensureBarInstance(nvSC)
		if err != nil {
			t.Fatalf("ensureBarInstance: %v", err)
		}
		if !nvInst.WaitIdle(3 * time.Second) {
			t.Fatal("instance did not settle")
		}
		snap := nvInst.Snapshot()
		nonVibTheme := barui.ThemeFor(false, false)
		nonVibOpts := nvHost.barRenderOptions("", snap.Panel, nil)
		nonVibOpts.Width = 312
		nonVibOpts.Material = nvSP.Material
		nonVibOpts.Frameless = false
		nonVibOpts.Offline = true
		nonVibOpts.ImageClient = nil
		applyBarSpecBackdrop(&nonVibOpts, nvInst)
		nonVibH := barui.MeasurePanelHeight(snap, nonVibTheme, nonVibOpts)
		if nonVibH <= 0 {
			t.Fatalf("non-vibrant MeasurePanelHeight = %d, want > 0", nonVibH)
		}
		nonVibView := barViewport{width: 312, height: nonVibH}
		nonVibResizes := 0
		nonVibView.resize = panelHeightUpdater(nonVibH, func(int) { nonVibResizes++ })
		nonVibTT := ui.NewTester(func() {
			nvHost.barFlyoutView(nvSC.ID, nonVibView, ui.NewSignal(false))
		}, float32(nonVibView.width), float32(nonVibView.height))
		nonVibTT.SetDark(false)
		nonVibTT.SetVibrancy(false)
		settle(nonVibTT)
		settle(nonVibTT)
		if nonVibResizes != 0 {
			t.Fatalf("expected 0 post-open resize calls for non-vibrant height %d, got %d", nonVibH, nonVibResizes)
		}
	})
}
