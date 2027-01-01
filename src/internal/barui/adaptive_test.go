package barui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
)

func TestAdaptiveSurfaceBreakpoints(t *testing.T) {
	small := &bar.Node{Type: "Text", Text: "small"}
	wide := &bar.Node{Type: "Text", Text: "wide", Props: map[string]any{"atWidth": 300.0}}
	tall := &bar.Node{Type: "Text", Text: "large", Props: map[string]any{"atWidth": 300.0, "atHeight": 200.0}}
	n := &bar.Node{Type: "Adaptive", Children: []*bar.Node{small, wide, tall}}
	for _, c := range []struct {
		width, height float32
		expected      *bar.Node
	}{{299, 400, small}, {300, 0, wide}, {300, 199, wide}, {300, 200, tall}} {
		if got := ResolveAdaptive(n, c.width, c.height); got != c.expected {
			t.Fatalf("at %vx%v got %v", c.width, c.height, got)
		}
		for _, panel := range []bool{true, false} {
			tt := ui.NewTester(func() {
				opts := RenderOptions{Width: c.width, Height: c.height}
				th := ThemeFor(false, false)
				if panel {
					RenderPanel(bar.Snapshot{Panel: n}, th, opts)
				} else {
					RenderNode(n, th, opts)
				}
			}, 800, 500)
			tt.Frame()
			for _, child := range n.Children {
				if tt.HasText(child.Text) != (child == c.expected) {
					t.Fatalf("at %vx%v, panel=%v, visible %v", c.width, c.height, panel, tt.Texts())
				}
			}
		}
	}
}

func TestSummaryAvoidsOverflowRows(t *testing.T) {
	n := &bar.Node{Type: "Summary", Props: map[string]any{"title": "Metric", "big": "123", "sub": "subtitle"}, Children: []*bar.Node{{Type: "Text", Text: "a long line"}, {Type: "Text", Text: "last row"}}}
	for _, cardHeight := range []float32{86, 0} {
		tt := ui.NewTester(func() { RenderNode(n, ThemeFor(false, false), RenderOptions{Width: 180, CardHeight: cardHeight}) }, 900, 600)
		tt.Frame()
		if !tt.HasText("123") || !tt.HasText("Metric") || tt.HasText("last row") != (cardHeight == 0) {
			t.Fatalf("height %v: %v", cardHeight, tt.Texts())
		}
	}
}
