package barui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestMediaNodeValidationAndActionArgs(t *testing.T) {
	t.Run("valid scrubber and transport pass schema validation", func(t *testing.T) {
		root := &bar.Node{
			Type: "Column",
			Children: []*bar.Node{
				{
					Type:  "Scrubber",
					Props: map[string]any{"key": "s1", "label": "Progress", "value": 42.0, "duration": 180.0, "buffered": 120.0, "step": 5.0},
				},
				{
					Type:  "Transport",
					Props: map[string]any{"key": "t1", "playing": true, "shuffle": false, "repeat": "one", "size": 18.0},
				},
			},
		}
		res := bar.ValidateNodeTree(root, "detail")
		if !res.OK {
			t.Fatalf("expected valid tree, got errors: %+v", res.Errors)
		}
	})

	t.Run("invalid scrubber and transport props are rejected", func(t *testing.T) {
		bad := &bar.Node{
			Type: "Column",
			Children: []*bar.Node{
				{Type: "Scrubber", Props: map[string]any{"duration": 0.0}},
				{Type: "Scrubber", Props: map[string]any{"duration": 100.0, "value": 120.0, "buffered": -1.0, "step": 0.0}},
				{Type: "Transport", Props: map[string]any{"repeat": "forever", "size": 8.0}},
			},
		}
		res := bar.ValidateNodeTree(bad, "detail")
		if res.OK || len(res.Errors) < 5 {
			t.Fatalf("expected at least 5 validation errors, got ok=%v errs=%+v", res.OK, res.Errors)
		}
	})

	t.Run("ValidateArg accepts valid media args and rejects invalid ones", func(t *testing.T) {
		snap := bar.Snapshot{
			Panel: &bar.Node{
				Type: "Column",
				Children: []*bar.Node{
					{Type: "Scrubber", Props: map[string]any{"key": "s", "label": "Seek", "duration": 100.0, "value": 10.0}, OnChangeID: "act-seek"},
					{Type: "Transport", Props: map[string]any{"key": "t"}, OnClickID: "act-tr"},
				},
			},
		}
		actions := bar.CollectActions(snap)
		if len(actions) != 2 {
			t.Fatalf("expected 2 actions, got %d", len(actions))
		}
		seekAct, trAct := actions[0], actions[1]
		if err := seekAct.ValidateArg(55.0); err != nil {
			t.Fatalf("expected valid seek arg: %v", err)
		}
		if err := seekAct.ValidateArg(150.0); err == nil {
			t.Fatal("expected out-of-range seek arg to fail")
		}
		for _, role := range []string{"shuffle", "prev", "play", "next", "repeat"} {
			if err := trAct.ValidateArg(role); err != nil {
				t.Fatalf("expected valid transport role %q: %v", role, err)
			}
		}
		if err := trAct.ValidateArg("eject"); err == nil {
			t.Fatal("expected invalid transport role to fail")
		}
	})
}

func TestScrubberCommitsOnReleaseAndTransportFiresRoles(t *testing.T) {
	var seeks []any
	var roles []any

	root := &bar.Node{
		Type:  "Column",
		Props: map[string]any{"padding": 16, "gap": 12, "fillWidth": true},
		Children: []*bar.Node{
			{
				Type:       "Scrubber",
				Props:      map[string]any{"value": 20.0, "duration": 100.0, "buffered": 60.0, "showTimes": true},
				OnChangeID: "scrub",
			},
			{
				Type:      "Transport",
				Props:     map[string]any{"playing": false, "shuffle": true, "repeat": "one", "size": 18.0},
				OnClickID: "transport",
			},
		},
	}

	opts := RenderOptions{
		OnActionArg: func(id string, arg any) {
			switch id {
			case "scrub":
				seeks = append(seeks, arg)
			case "transport":
				roles = append(roles, arg)
			}
		},
	}
	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		RenderNode(root, th, opts)
	}, 420, 200)
	tt.Frame()

	// Dragging the scrubber must only preview and commit once on release.
	barRect, ok := tt.Find("Progress")
	if !ok {
		t.Fatal("scrubber Progress element not found")
	}
	y := barRect.Y + barRect.H/2
	at := func(frac float32) float32 { return barRect.X + barRect.W*frac }

	tt.Press(ui.Point{X: at(0.25), Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: at(0.75), Y: y - 24})
	tt.Frame()
	tt.MoveTo(ui.Point{X: at(1.0) + 20, Y: y + 18})
	tt.Frame()
	if len(seeks) != 0 {
		t.Fatalf("scrubber fired %d seeks during drag, expected 0", len(seeks))
	}
	tt.MoveTo(ui.Point{X: at(0.65), Y: y})
	tt.Frame()
	tt.Release(ui.Point{X: at(0.65), Y: y})
	tt.Frame()
	if len(seeks) != 1 {
		t.Fatalf("expected exactly 1 committed seek on release, got %d (%v)", len(seeks), seeks)
	}
	got, ok := seeks[0].(float64)
	if !ok || got < 50 || got > 80 {
		t.Fatalf("unexpected seek target: %#v", seeks[0])
	}

	// Clicking each transport control emits its exact role string.
	for _, label := range []string{"Shuffle", "Previous", "Play", "Next", "Repeat"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
	}
	wantRoles := []string{"shuffle", "prev", "play", "next", "repeat"}
	if len(roles) != len(wantRoles) {
		t.Fatalf("expected %d transport events, got %v", len(wantRoles), roles)
	}
	for i, want := range wantRoles {
		if got, _ := roles[i].(string); got != want {
			t.Fatalf("transport event %d = %#v, want %q", i, roles[i], want)
		}
	}
}

func TestMyGoMusicDemoExampleAndScreenshots(t *testing.T) {
	srcBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "mygo-music-demo.bar"))
	if err != nil {
		t.Fatalf("read mygo-music-demo.bar: %v", err)
	}
	sp, _, warnings, err := bar.CheckRender(string(srcBytes), "zh")
	if err != nil {
		t.Fatalf("CheckRender mygo-music-demo.bar: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected CheckRender warnings: %v", warnings)
	}

	store, err := bar.NewKVStore(filepath.Join(t.TempDir(), "storage.json"))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Storage: store,
		Offline: true,
		Lang:    "zh",
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}

	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("snapshot error: %s", snap.Error)
	}
	if snap.Panel == nil || snap.Detail == nil {
		t.Fatalf("expected both panel and detail surfaces")
	}
	if res := bar.ValidateNodeTree(snap.Panel, "panel"); !res.OK {
		t.Fatalf("invalid panel VDOM: %+v", res.Errors)
	}
	if res := bar.ValidateNodeTree(snap.Detail, "detail"); !res.OK {
		t.Fatalf("invalid detail VDOM: %+v", res.Errors)
	}
	audit := AuditSnapshot(snap, sp)
	if len(audit.Warnings) > 0 {
		t.Fatalf("audit warnings: %v", audit.Warnings)
	}

	// Exercise panel transport next & repeat actions through the runtime.
	actions := bar.CollectActions(snap)
	var trID string
	for _, act := range actions {
		if act.Surface == "panel" && act.Key == "panel-transport" {
			trID = act.ID
			break
		}
	}
	if trID == "" {
		t.Fatal("missing panel-transport action")
	}
	snapNext, ok := inst.InvokeActionSyncWithArg(trID, "next", 5*time.Second)
	if !ok {
		t.Fatal("InvokeActionSyncWithArg next timed out")
	}
	if !containsText(bar.CollectTexts(snapNext.Panel), "迷星叫 (Mayoiuta)") {
		t.Fatalf("expected next track after transport next, got texts: %v", bar.CollectTexts(snapNext.Panel))
	}

	// Export screenshots when MYGO_MUSIC_PREVIEW_DIR is set.
	if outDir := os.Getenv("MYGO_MUSIC_PREVIEW_DIR"); outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writePreview := func(name string, opts PreviewOptions) {
			res, err := RenderPreview(snap, opts)
			if err != nil {
				t.Fatalf("RenderPreview %s: %v", name, err)
			}
			if err := os.WriteFile(filepath.Join(outDir, name), res.PNG, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		writePreview("mygo-music-panel-light.png", PreviewOptions{Dark: false, Vibrancy: true, Material: "glass", Scale: 2})
		writePreview("mygo-music-panel-dark.png", PreviewOptions{Dark: true, Vibrancy: true, Material: "glass", Scale: 2})
		writePreview("mygo-music-detail-light.png", PreviewOptions{Surface: "detail", Dark: false, Width: 960, Height: 640, Scale: 2})
		writePreview("mygo-music-detail-dark.png", PreviewOptions{Surface: "detail", Dark: true, Width: 960, Height: 640, Scale: 2})
	}
}

func containsText(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
