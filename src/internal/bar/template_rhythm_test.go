package bar

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func containsText(texts []string, want string) bool {
	for _, text := range texts {
		if strings.Contains(text, want) {
			return true
		}
	}
	return false
}

func actionByText(actions []ActionInfo, text string) string {
	for _, action := range actions {
		if action.Text == text {
			return action.ID
		}
	}
	return ""
}

func TestRhythmTrackerLogsAndDetailPages(t *testing.T) {
	sp, warnings, err := CompileCheck(BuiltinRhythmBar)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if !sp.DeclaresSurface("panel") || !sp.DeclaresSurface("detail") {
		t.Fatalf("surfaces = %v, want panel and detail", sp.Surfaces)
	}
	if sp.DetailLayout != "split" {
		t.Fatalf("detail layout = %q, want split", sp.DetailLayout)
	}

	store, err := NewKVStore(filepath.Join(t.TempDir(), "storage.json"))
	if err != nil {
		t.Fatal(err)
	}
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	fourDaysAgo := time.Now().AddDate(0, 0, -4).Format("2006-01-02")
	twoDaysAgo := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	seed, err := json.Marshal(map[string]any{
		"v": 1,
		"days": map[string]any{
			yesterday:   map[string]any{"w": 2000, "s": 6, "ev": []any{}},
			fourDaysAgo: map[string]any{"w": 2250, "s": 7, "ev": []any{}},
			twoDaysAgo:  map[string]any{"w": 2250, "s": 7, "ev": []any{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set("rhythm_v1", string(seed)); err != nil {
		t.Fatal(err)
	}

	inst, err := NewInstance(sp, Options{
		DataDir: t.TempDir(),
		Storage: store,
		Offline: true,
		Theme:   "dark",
		Lang:    "zh",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}

	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("runtime error: %s", snap.Error)
	}
	if snap.Detail == nil {
		t.Fatal("expected a custom detail page")
	}
	if snap.Detail.Type != "Split" {
		t.Fatalf("detail root = %q, want Split", snap.Detail.Type)
	}
	detailTexts := CollectTexts(snap.Detail)
	for _, want := range []string{"节律统计", "喝水曲线", "站立节律", "连续达标", "近 7 天节奏", "最佳 2 天"} {
		if !containsText(detailTexts, want) {
			t.Fatalf("detail page missing %q: %v", want, detailTexts)
		}
	}

	plusWater := actionByText(CollectActions(snap), "+250")
	if plusWater == "" {
		t.Fatalf("missing +250 water action: %+v", CollectActions(snap))
	}
	snap, ok := inst.InvokeActionSync(plusWater, 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("log water failed: ok=%v err=%s", ok, snap.Error)
	}
	if got := snap.Tray.Title; got != "1/8 · 0/6" {
		t.Fatalf("tray title after water = %q, want 1/8 · 0/6", got)
	}

	plusStand := actionByText(CollectActions(snap), "+1")
	if plusStand == "" {
		t.Fatalf("missing +1 stand action: %+v", CollectActions(snap))
	}
	snap, ok = inst.InvokeActionSync(plusStand, 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("log stand failed: ok=%v err=%s", ok, snap.Error)
	}
	if got := snap.Tray.Title; got != "1/8 · 1/6" {
		t.Fatalf("tray title after stand = %q, want 1/8 · 1/6", got)
	}

	// A correction and undo must affect the same day and restore both projections.
	for _, step := range []struct{ key, want string }{{"rhythm-minus-water", "0/8 · 1/6"}, {"rhythm-undo", "1/8 · 1/6"}} {
		var id string
		for _, act := range CollectActions(snap) {
			if act.Surface == "panel" && act.Key == step.key {
				id = act.ID
				break
			}
		}
		if id == "" {
			t.Fatalf("missing %s", step.key)
		}
		snap, ok = inst.InvokeActionSync(id, 3*time.Second)
		if !ok || snap.Error != "" || snap.Tray.Title != step.want {
			t.Fatalf("%s tray=%q error=%s", step.key, snap.Tray.Title, snap.Error)
		}
	}

	// The detail page keeps logging too: its own +250 ml / +1 buttons are
	// collected from the detail subtree.
	plusWaterDetail := ""
	for _, action := range CollectActions(snap) {
		if action.Text == "+250 ml" {
			plusWaterDetail = action.ID
			break
		}
	}
	if plusWaterDetail == "" {
		t.Fatalf("missing detail +250 ml action: %+v", CollectActions(snap))
	}
	snap, ok = inst.InvokeActionSync(plusWaterDetail, 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("detail log water failed: ok=%v err=%s", ok, snap.Error)
	}
	if got := snap.Tray.Title; got != "2/8 · 1/6" {
		t.Fatalf("tray title after detail water = %q, want 2/8 · 1/6", got)
	}

	// More than one statistics style: calendar and log are authored by the
	// component itself, not by a generic host page.
	viewSeg := ""
	for _, action := range CollectActions(snap) {
		if action.Type == "Segmented.onChange" && action.Text == "视图" {
			viewSeg = action.ID
			break
		}
	}
	if viewSeg == "" {
		t.Fatalf("missing view segmented control: %+v", CollectActions(snap))
	}
	snap, ok = inst.InvokeActionSyncWithArg(viewSeg, "calendar", 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("switch to calendar failed: ok=%v err=%s", ok, snap.Error)
	}
	if !containsText(CollectTexts(snap.Detail), "本月节律") {
		t.Fatalf("calendar view missing month grid: %v", CollectTexts(snap.Detail))
	}

	viewSeg = ""
	for _, action := range CollectActions(snap) {
		if action.Type == "Segmented.onChange" && action.Text == "视图" {
			viewSeg = action.ID
			break
		}
	}
	snap, ok = inst.InvokeActionSyncWithArg(viewSeg, "log", 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("switch to log failed: ok=%v err=%s", ok, snap.Error)
	}
	if !containsText(CollectTexts(snap.Detail), "最近 14 天记录") {
		t.Fatalf("log view missing daily rows: %v", CollectTexts(snap.Detail))
	}

	rangeSeg := ""
	for _, action := range CollectActions(snap) {
		if action.Type == "Segmented.onChange" && action.Text == "范围" {
			rangeSeg = action.ID
			break
		}
	}
	if rangeSeg == "" {
		t.Fatalf("missing range segmented control: %+v", CollectActions(snap))
	}
	snap, ok = inst.InvokeActionSyncWithArg(rangeSeg, "30", 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("switch range to 30 days failed: ok=%v err=%s", ok, snap.Error)
	}
	if !containsText(CollectTexts(snap.Detail), "最近 30 天记录") {
		t.Fatalf("30-day log missing: %v", CollectTexts(snap.Detail))
	}

	guideAction := ""
	for _, action := range CollectActions(snap) {
		if action.Type == "ListRow" && action.Text == "补水节奏" {
			guideAction = action.ID
			break
		}
	}
	if guideAction == "" {
		t.Fatalf("missing hydration guide row: %+v", CollectActions(snap))
	}
	snap, ok = inst.InvokeActionSync(guideAction, 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("open hydration guide failed: ok=%v err=%s", ok, snap.Error)
	}
	for _, want := range []string{"补水节奏", "先固定触发点", "面板负责快速记录"} {
		if !containsText(CollectTexts(snap.Detail), want) {
			t.Fatalf("hydration guide missing %q: %v", want, CollectTexts(snap.Detail))
		}
	}
	seen := map[string]bool{}
	var walkTypes func(n *Node)
	walkTypes = func(n *Node) {
		if n == nil {
			return
		}
		seen[n.Type] = true
		for _, child := range n.Children {
			walkTypes(child)
		}
	}
	walkTypes(snap.Detail)
	for _, want := range []string{"Markdown", "Gallery"} {
		if !seen[want] {
			t.Fatalf("hydration guide missing %s node: %+v", want, seen)
		}
	}
}
