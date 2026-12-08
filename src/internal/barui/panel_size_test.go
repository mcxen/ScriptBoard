package barui

import (
	"testing"
	"time"

	"scriptboard/src/internal/bar"
)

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
