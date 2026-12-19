package barui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestDynamicPanelHeight(t *testing.T) {
	props := map[string]any{"minHeight": 90, "maxHeight": 210, "fill": true, "padding": 10}
	content := &bar.Node{Type: "Box", Props: map[string]any{}}
	snap := bar.Snapshot{Panel: &bar.Node{Type: "Column", Props: props, Children: []*bar.Node{content}}}
	for _, sample := range []struct{ height, want int }{{20, 90}, {120, 142}, {500, 210}} {
		content.Props["height"] = sample.height
		result, err := RenderPreview(snap, PreviewOptions{Scale: 1})
		if err != nil {
			t.Fatal(err)
		}
		if result.MeasuredHeight != sample.want || result.PixelHeight != sample.want+32 {
			t.Errorf("content %d: measured %d, PNG %d, want %d plus padding", sample.height, result.MeasuredHeight, result.PixelHeight, sample.want)
		}
	}
	if props["fill"] != true || props["minHeight"] != 90 || props["maxHeight"] != 210 {
		t.Fatal("rendering modified root props")
	}
}

func TestPanelHeightModes(t *testing.T) {
	for _, sample := range []struct {
		props   map[string]any
		dynamic bool
		want    int
	}{
		{nil, true, 102},
		{map[string]any{"preferredWidth": 332, "fillWidth": true}, true, 102},
		{map[string]any{"minHeight": 140}, true, 140},
		{map[string]any{"maxHeight": 84}, true, 84},
		{map[string]any{"maxHeight": 480}, true, 102},
		{map[string]any{"preferredHeight": "auto"}, true, 102},
		{map[string]any{"minHeight": 150, "maxHeight": 90}, true, 150},
		{map[string]any{"preferredHeight": 250, "maxHeight": 200}, false, 200},
		{map[string]any{"preferredHeight": 180, "maxHeight": 80, "stableSize": true}, false, 80},
		{map[string]any{"preferredHeight": 180, "dynamicHeight": true, "stableSize": true}, false, 180},
		{map[string]any{"preferredHeight": 200, "fill": true, "minHeight": 0}, false, 200},
	} {
		snap := bar.Snapshot{Panel: &bar.Node{
			Type: "Column", Props: sample.props,
			Children: []*bar.Node{{Type: "Box", Props: map[string]any{"height": 100}}},
		}}
		result, err := RenderPreview(snap, PreviewOptions{Scale: 2})
		if err != nil {
			t.Fatal(err)
		}
		if size := PanelSizing(snap); size.DynamicHeight != sample.dynamic || result.MeasuredHeight != sample.want {
			t.Errorf("%v: dynamic=%v height=%d, want %v and %d", sample.props, size.DynamicHeight, result.MeasuredHeight, sample.dynamic, sample.want)
		}
	}
}

func TestPanelHeightCompatibility(t *testing.T) {
	for _, sample := range []struct {
		name    string
		props   map[string]any
		scroll  bool
		dynamic bool
		initial float32
	}{
		{"width only", map[string]any{"preferredWidth": 332}, false, true, 340},
		{"opt out", map[string]any{"dynamicHeight": false}, false, false, 340},
		{"fill", map[string]any{"fill": true}, false, false, 340},
		{"fill height", map[string]any{"fillHeight": true}, false, false, 340},
		{"grow", map[string]any{"grow": 1}, false, false, 340},
		{"inner scroll", nil, true, false, 340},
		{"explicit auto", map[string]any{"preferredHeight": "auto"}, true, true, 340},
		{"explicit bounds", map[string]any{"maxHeight": 260, "fill": true}, false, true, 260},
		{"fixed", map[string]any{"preferredHeight": 620}, false, false, 620},
		{"estimate", map[string]any{"preferredHeight": 620, "dynamicHeight": true}, false, true, 620},
		{"stable", map[string]any{"stableSize": true, "dynamicHeight": true}, false, false, 340},
	} {
		t.Run(sample.name, func(t *testing.T) {
			panel := &bar.Node{Type: "Column", Props: sample.props}
			if sample.scroll {
				panel.Children = []*bar.Node{{Type: "Scroll"}}
			}
			size := PanelSizing(bar.Snapshot{Panel: panel})
			if size.DynamicHeight != sample.dynamic || size.InitialHeight(340) != sample.initial {
				t.Fatalf("unexpected height policy: %+v", size)
			}
		})
	}
}

func TestImplicitPanelHeightTracksContent(t *testing.T) {
	for _, frameless := range []bool{true, false} {
		height := ui.NewSignal(80)
		scroll := ui.NewScrollState()
		reported := 0
		tester := ui.NewTester(func() {
			ui.Dynamic(func() {
				panel := &bar.Node{Type: "Column", Children: []*bar.Node{{Type: "Box", Props: map[string]any{"height": height.Get()}}}}
				RenderPanel(bar.Snapshot{Panel: panel}, ThemeFor(true, frameless), RenderOptions{
					Frameless:     frameless,
					OnPanelHeight: func(value int) { reported = value },
					ScrollState:   func(string) *ui.ScrollState { return scroll },
				})
			})
		}, 300, 340)
		for _, content := range []int{80, 750, 120} {
			height.Set(content)
			tester.Frame()
			tester.Frame()
			natural := content
			if !frameless {
				natural += 2
			}
			want := min(natural, DefaultPanelHeight)
			if reported != want {
				t.Fatalf("frameless=%v content=%d: height %d, want %d", frameless, content, reported, want)
			}
			tester.Resize(300, float32(reported))
			tester.Frame()
			tester.Frame()
			if reported != want || scroll.MaxY() != float32(natural-want) {
				t.Fatalf("frameless=%v content=%d: settled height %d, scroll range %v", frameless, content, reported, scroll.MaxY())
			}
		}
	}
}

func TestDynamicPanelResizeAndScroll(t *testing.T) {
	height := ui.NewSignal(20)
	scroll := ui.NewScrollState()
	var reported int
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			snap := bar.Snapshot{Panel: &bar.Node{
				Type: "Column", Props: map[string]any{"dynamicHeight": true, "preferredHeight": 180, "minHeight": 80, "maxHeight": 200},
				Children: []*bar.Node{{Type: "Box", Props: map[string]any{"height": height.Get()}}},
			}}
			RenderPanel(snap, ThemeFor(false, false), RenderOptions{
				OnPanelHeight: func(value int) { reported = value },
				ScrollState:   func(string) *ui.ScrollState { return scroll },
			})
		})
	}, 300, 180)
	for _, sample := range []struct{ height, want int }{{20, 80}, {150, 152}, {500, 200}, {50, 80}} {
		height.Set(sample.height)
		tt.Frame()
		tt.Frame()
		if reported != sample.want {
			t.Fatalf("content %d: reported %d, want %d", sample.height, reported, sample.want)
		}
		tt.Resize(300, float32(reported))
		tt.Frame()
		tt.Frame()
		if reported != sample.want || scroll.MaxY() != float32(max(0, sample.height+2-sample.want)) {
			t.Errorf("content %d: settled height %d, scroll range %v", sample.height, reported, scroll.MaxY())
		}
	}
}

func TestPanelSizeHints(t *testing.T) {
	snap := bar.Snapshot{Panel: &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"preferredWidth":  float64(336),
			"preferredHeight": float64(512),
			"stableSize":      true,
		},
	}}
	w, h, stable := PanelSizeHints(snap)
	if w != 336 || h != 512 || !stable {
		t.Fatalf("PanelSizeHints = %v,%v,%v, want 336,512,true", w, h, stable)
	}
	if w, h, stable := PanelSizeHints(bar.Snapshot{}); w != 0 || h != 0 || stable {
		t.Fatalf("empty snapshot hints = %v,%v,%v", w, h, stable)
	}
}

func TestImageSlotKey(t *testing.T) {
	seq := 0
	st := renderState{imgSeq: &seq}
	opts := RenderOptions{KeyPrefix: "barui:demo:flyout"}
	if got := imageSlotKey(opts, st, map[string]any{"key": "poster:1"}); got != "barui:demo:flyout|key:poster:1" {
		t.Fatalf("explicit key = %q", got)
	}
	if got := imageSlotKey(opts, st, nil); got != "barui:demo:flyout|img:1" {
		t.Fatalf("first ordered slot = %q", got)
	}
	if got := imageSlotKey(opts, st, nil); got != "barui:demo:flyout|img:2" {
		t.Fatalf("second ordered slot = %q", got)
	}
}

func TestDoubanPanelDeclaresStableSize(t *testing.T) {
	sp, err := bar.Parse(bar.DoubanDailyPosterBar)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Offline: true, Theme: "light"})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("instance did not settle")
	}
	snap := inst.Snapshot()
	w, h, stable := PanelSizeHints(snap)
	if w != 336 || h != 464 || !stable {
		t.Fatalf("Douban panel size = %v,%v,stable=%v; want 336,464,true", w, h, stable)
	}
}

func TestRenderPanelStableHeightDoesNotPanic(t *testing.T) {
	snap := bar.Snapshot{Panel: &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"preferredWidth":  float64(300),
			"preferredHeight": float64(240),
			"stableSize":      true,
			"padding":         float64(12),
			"gap":             float64(8),
		},
		Children: []*bar.Node{
			{Type: "Text", Text: "stable"},
			{Type: "Divider"},
			{Type: "Text", Text: "overflow"},
		},
	}}
	res, err := RenderPreview(snap, PreviewOptions{Dark: false, Width: 300, Height: 240, Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	// RenderPreview frames the panel with 16 DIP of stage padding on each side.
	if res.Height != 240+32 {
		t.Fatalf("stable preview height = %d, want 272", res.Height)
	}
	if len(res.PNG) == 0 {
		t.Fatal("stable panel rendered no PNG")
	}
}
