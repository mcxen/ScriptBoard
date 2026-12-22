package barui

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/controlmodel"
)

func imageDiffPixels(a, b *image.RGBA) int {
	if a == nil || b == nil {
		return 0
	}
	r := a.Bounds().Intersect(b.Bounds())
	diff := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			pa := a.RGBAAt(x, y)
			pb := b.RGBAAt(x, y)
			if pa != pb {
				diff++
			}
		}
	}
	return diff
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func TestChartBlockGridModelParsing(t *testing.T) {
	c1 := controlmodel.ParseChart(map[string]any{
		"type":   "trend",
		"grid":   "blocks",
		"series": []any{map[string]any{"name": "Tokens", "points": []any{10, 20, 15, 32}}},
	})
	if c1.Grid.Style != "blocks" || c1.Grid.Motion != "shimmer" || !c1.Motion.Animate || !c1.EndDot.Pulse {
		t.Fatalf("grid=blocks parsed unexpectedly: grid=%+v motion=%+v endDot=%+v", c1.Grid, c1.Motion, c1.EndDot)
	}

	c2 := controlmodel.ParseChart(map[string]any{
		"type": "trend",
		"grid": map[string]any{
			"style":          "blocks",
			"cellSize":       4,
			"gap":            2,
			"motion":         "scan",
			"speed":          1.5,
			"fillUnderCurve": false,
		},
		"endDot": map[string]any{"pulse": false},
		"series": []any{map[string]any{"name": "Spend", "points": []any{1, 2, 3}}},
	})
	if c2.Grid.Style != "blocks" || c2.Grid.CellSize != 4 || c2.Grid.Gap != 2 || c2.Grid.Motion != "scan" {
		t.Fatalf("object grid parsed unexpectedly: %+v", c2.Grid)
	}
	if c2.Grid.FillUnderCurve == nil || *c2.Grid.FillUnderCurve {
		t.Fatalf("expected fillUnderCurve=false, got %v", c2.Grid.FillUnderCurve)
	}
	if c2.EndDot.Pulse {
		t.Fatal("explicit endDot.pulse=false should override default")
	}

	// Default trend chart without grid="blocks" stays calm (not animated by default).
	cDefault := controlmodel.ParseChart(map[string]any{
		"type":   "trend",
		"series": []any{map[string]any{"name": "Calm", "points": []any{1, 2, 3}}},
	})
	if cDefault.Grid.Style != "" || cDefault.Motion.Animate || cDefault.EndDot.Pulse {
		t.Fatalf("default trend chart should stay static unless opted in: grid=%+v motion=%+v endDot=%+v", cDefault.Grid, cDefault.Motion, cDefault.EndDot)
	}
}

func TestPixelGridAliveMotionAndReduceMotion(t *testing.T) {
	render := func(reduceMotion bool) int {
		snap := bar.Snapshot{Panel: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"preferredWidth": 260, "padding": 10},
			Children: []*bar.Node{
				{Type: "PixelGrid", Props: map[string]any{
					"height":      56,
					"cellSize":    3,
					"gap":         3,
					"motion":      "shimmer",
					"color":       "accent",
					"baseOpacity": 0.08,
					"peakOpacity": 0.42,
				}},
			},
		}}
		tt := ui.NewTester(func() {
			RenderPanel(snap, ThemeFor(false, false), RenderOptions{Width: 260})
		}, 260, 84)
		tt.SetReduceMotion(reduceMotion)
		tt.Frame()
		first := cloneRGBA(tt.Image())
		tt.Advance(450 * time.Millisecond)
		second := tt.Image()
		return imageDiffPixels(first, second)
	}

	if diff := render(false); diff < 40 {
		t.Fatalf("expected PixelGrid shimmer motion to animate across frames, diff pixels = %d", diff)
	}
	if diff := render(true); diff != 0 {
		t.Fatalf("expected ReduceMotion to freeze PixelGrid, diff pixels = %d", diff)
	}
}

func TestTrendChartBlockGridAliveMotionAndPreview(t *testing.T) {
	const src = `<bar id="block-trend-demo" title="Block Trend" material="glass">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "$48.2" },
          panel: h("Column", { preferredWidth: 320, padding: [12, 16, 16, 16], gap: 12 },
            h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
              h("StatusDot", { animation: "scanner", color: "accent", count: 6, size: 6 }),
              h("Text", { fontSize: 13, fontWeight: 600, grow: 1 }, "Token Spend · 7D"),
              h("StatusDot", { animation: "bars", color: "success", count: 5, size: 6 })
            ),
            $ui.trendChart({
              key: "spend-blocks",
              height: 112,
              grid: "blocks",
              valuePrefix: "$",
              decimals: 1,
              labels: ["12-16", "12-17", "12-18", "12-19", "12-20", "12-21", "12-22"],
              series: [
                { id: "total", name: "Total", points: [5.4, 7.2, 6.1, 8.9, 7.6, 6.8, 9.4] },
                { id: "claude", name: "Claude", points: [3.2, 4.5, 3.6, 5.4, 4.8, 4.1, 5.9] }
              ]
            }),
            $ui.pixelGrid({
              radius: 10,
              padding: [10, 12],
              motion: "twinkle",
              clearing: true,
              borderWidth: 1,
              borderColor: "border",
              background: "surfaceCard"
            },
              h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
                h("StatusDot", { animation: "twinkle", color: "accent", count: 4, size: 6 }),
                h("Text", { fontSize: 11.5, textColor: "textMuted", grow: 1 }, "Live telemetry stream · 3 active agents"),
                h("Text", { fontSize: 11.5, fontWeight: 600, fontFeatures: "tnum" }, "99.9%")
              )
            )
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := bar.Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Offline: true, Lang: "zh"})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	defer inst.Close()
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()

	// 1. Live motion check: advancing time animates the block-grid trend + pulsing end dot + scanner/twinkle/bars.
	tt := ui.NewTester(func() {
		RenderPanel(snap, ThemeFor(false, true), RenderOptions{Width: 320, Material: sp.Material, Lang: "zh"})
	}, 320, 290)
	tt.SetDark(false)
	tt.SetVibrancy(true)
	tt.Frame()
	f1 := cloneRGBA(tt.Image())
	tt.Advance(500 * time.Millisecond)
	f2 := tt.Image()
	if diff := imageDiffPixels(f1, f2); diff < 80 {
		t.Fatalf("expected live motion across block-grid trend + status indicators, diff=%d", diff)
	}

	// 2. Render both Light & Dark previews (and verify AuditSnapshot marks HasVisualization).
	audit := AuditSnapshot(snap, sp)
	if !audit.HasVisualization {
		t.Fatal("expected AuditSnapshot.HasVisualization=true")
	}
	for _, dark := range []bool{false, true} {
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:     dark,
			Vibrancy: true,
			Material: sp.Material,
			Scale:    2,
		})
		if err != nil {
			t.Fatalf("RenderPreview(dark=%v): %v", dark, err)
		}
		if len(res.PNG) == 0 {
			t.Fatalf("empty PNG for dark=%v", dark)
		}
		if dir := os.Getenv("SCRIPTBOARD_TEST_PREVIEW_DIR"); dir != "" {
			name := "block-trend-light.png"
			if dark {
				name = "block-trend-dark.png"
			}
			_ = os.WriteFile(filepath.Join(dir, name), res.PNG, 0o644)
		}
	}
}

func TestBlockDotAnimationPresetsAndSizing(t *testing.T) {
	for _, preset := range []string{"block-scanner", "block-twinkle", "block-bars"} {
		ds, ok := cmdrun.PresetDisplayStyle(preset)
		if !ok || ds == nil {
			t.Fatalf("PresetDisplayStyle(%q) not found", preset)
		}
		if err := ds.NormalizeAndValidate(); err != nil {
			t.Fatalf("PresetDisplayStyle(%q) invalid: %v", preset, err)
		}
		w, h := DotAnimationBoxSize(ds.Animation, float32(ds.DotSize), ds.DotCount)
		if w <= 0 || h <= 0 {
			t.Fatalf("DotAnimationBoxSize(%q) = %vx%v, want positive", ds.Animation, w, h)
		}
		tt := ui.NewTester(func() {
			ui.Box().Style(mygostyle.Width(w), mygostyle.Height(h)).Draw(func(pt *ui.Painter, r ui.Rect) {
				PaintDotAnimation(pt, r, ds.Animation, mygostyle.Hex("#23537A"), float32(ds.DotSize), ds.DotCount, ds.Speed, true)
			})
		}, w+4, h+4)
		tt.Frame()
		first := cloneRGBA(tt.Image())
		tt.Advance(380 * time.Millisecond)
		if diff := imageDiffPixels(first, tt.Image()); diff < 4 {
			t.Fatalf("animation %q did not change across frames (diff=%d)", ds.Animation, diff)
		}
	}
}
