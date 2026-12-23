package barui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func saveBarTestPNG(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestNavStackAndWorldMapDrillDown(t *testing.T) {
	tpl, ok := bar.TemplateByID("world-clock-map")
	if !ok {
		t.Fatal("missing world-clock-map built-in template")
	}
	sp, warnings, err := bar.CompileCheck(tpl.Source)
	if err != nil {
		t.Fatalf("CompileCheck(world-clock-map): %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Offline: true,
		Theme:   "dark",
		Lang:    "zh",
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}

	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	renderWithTheme := func(dark bool) *ui.Tester {
		th := ThemeFor(dark, false)
		return ui.NewTester(func() {
			ui.Dynamic(func() {
				_ = rev.Get()
				snap := inst.Snapshot()
				RenderPanel(snap, th, RenderOptions{
					Width:    320,
					Material: "glass",
					OnAction: func(aid string) {
						_, _ = inst.InvokeActionSync(aid, 3*time.Second)
						bump()
					},
					OnActionArg: func(aid string, arg any) {
						_, _ = inst.InvokeActionSyncWithArg(aid, arg, 3*time.Second)
						bump()
					},
				})
			})
		}, 340, 480)
	}

	// 1. Level 1 (Root list) renders cleanly in Light & Dark.
	ttLight := renderWithTheme(false)
	ttLight.Frame()
	ttLight.Frame()
	saveBarTestPNG(t, ttLight, "27-bar-worldclock-list-light")

	ttDark := renderWithTheme(true)
	ttDark.Frame()
	ttDark.Frame()
	saveBarTestPNG(t, ttDark, "27-bar-worldclock-list-dark")

	// Verify root page shows city list and has NO Escape shortcut yet.
	snap1 := inst.Snapshot()
	if snap1.Panel == nil {
		t.Fatal("missing root panel")
	}
	if _, hasEsc := snap1.Panel.Shortcuts["Escape"]; hasEsc {
		t.Fatalf("root page should not register Escape shortcut")
	}

	// 2. Click "东京" row to push Level 2 (WorldMap detail page).
	if err := ttDark.Click("东京"); err != nil {
		t.Fatalf("click 东京: %v; texts=%v", err, ttDark.Texts())
	}
	ttDark.Frame()
	ttDark.Frame()

	snap2 := inst.Snapshot()
	if snap2.Panel == nil {
		t.Fatal("missing detail panel after clicking 东京")
	}
	if _, hasEsc := snap2.Panel.Shortcuts["Escape"]; !hasEsc {
		t.Fatalf("sub-page must register Escape shortcut to pop navigation stack")
	}
	if _, hasBack := snap2.Panel.Shortcuts["Back"]; !hasBack {
		t.Fatalf("sub-page must register Back shortcut to pop navigation stack")
	}

	// Verify WorldMap detail page text & capture Light/Dark screenshots.
	foundBack, foundTokyo, foundRegion := false, false, false
	for _, txt := range ttDark.Texts() {
		if txt == "返回" {
			foundBack = true
		}
		if txt == "东京" {
			foundTokyo = true
		}
		if txt == "日本" {
			foundRegion = true
		}
	}
	if !foundBack || !foundTokyo || !foundRegion {
		t.Fatalf("expected 返回, 东京, 日本 on detail page, got texts=%v", ttDark.Texts())
	}
	saveBarTestPNG(t, ttDark, "27-bar-worldclock-map-dots-dark")

	ttLight.Frame()
	ttLight.Frame()
	saveBarTestPNG(t, ttLight, "27-bar-worldclock-map-dots-light")

	// 2b. Toggle style to Natural Earth 1:110m vector coastlines via tray menu action and verify.
	var styleActID string
	for _, m := range snap2.Tray.Menu {
		if m.Label == "切换为矢量轮廓地图" {
			styleActID = m.ActionID
			break
		}
	}
	if styleActID == "" {
		t.Fatalf("missing style toggle menu action")
	}
	if _, ok := inst.InvokeActionSync(styleActID, 3*time.Second); !ok {
		t.Fatalf("invoke style toggle failed")
	}
	bump()
	ttDark.Frame()
	ttDark.Frame()
	saveBarTestPNG(t, ttDark, "27-bar-worldclock-map-vector-dark")
	ttLight.Frame()
	ttLight.Frame()
	saveBarTestPNG(t, ttLight, "27-bar-worldclock-map-vector-light")
	snap2 = inst.Snapshot()

	// 3. Clicking another city on WorldMap (via onSelect -> OnChangeID) switches detail to London.
	var mapActionID string
	for _, act := range bar.CollectActions(snap2) {
		if act.Type == "WorldMap.onChange" {
			mapActionID = act.ID
			break
		}
	}
	if mapActionID == "" {
		t.Fatalf("expected WorldMap.onChange action in detail snapshot, got %+v", bar.CollectActions(snap2))
	}
	if _, ok := inst.InvokeActionSyncWithArg(mapActionID, "london", 3*time.Second); !ok {
		t.Fatal("failed to invoke WorldMap onSelect(london)")
	}
	bump()
	ttDark.Frame()
	ttDark.Frame()
	foundLondon := false
	for _, txt := range ttDark.Texts() {
		if txt == "伦敦" {
			foundLondon = true
			break
		}
	}
	if !foundLondon {
		t.Fatalf("expected 伦敦 after map pin select, got %v", ttDark.Texts())
	}

	// 4. Press Escape -> pops back to Level 1 list!
	ttDark.Key(0, ui.KeyEscape)
	ttDark.Frame()
	ttDark.Frame()
	if _, hasEsc := inst.Snapshot().Panel.Shortcuts["Escape"]; hasEsc {
		t.Fatalf("Escape should have popped back to root list")
	}

	// 5. Re-enter 纽约 and click visible 返回 button -> pops back to Level 1 list!
	if err := ttDark.Click("纽约"); err != nil {
		t.Fatalf("click 纽约: %v", err)
	}
	ttDark.Frame()
	ttDark.Frame()

	if err := ttDark.Click("返回"); err != nil {
		t.Fatalf("click 返回: %v", err)
	}
	ttDark.Frame()
	ttDark.Frame()
	if _, hasEsc := inst.Snapshot().Panel.Shortcuts["Escape"]; hasEsc {
		t.Fatalf("clicking 返回 should have popped back to root list")
	}
}
