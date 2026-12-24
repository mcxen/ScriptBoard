package barui

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestRhythmTemplatePanelAndDetailScreenshots(t *testing.T) {
	tpl, ok := bar.TemplateByID("sb-rhythm")
	if !ok {
		t.Fatal("missing sb-rhythm bar template")
	}
	sp, _, warnings, err := bar.CheckRender(tpl.Source, "zh")
	if err != nil {
		t.Fatalf("CheckRender sb-rhythm: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	store, err := bar.NewKVStore(filepath.Join(t.TempDir(), "storage.json"))
	if err != nil {
		t.Fatal(err)
	}
	days := map[string]any{}
	now := time.Now()
	for i := 0; i < 24; i++ {
		d := now.AddDate(0, 0, -i)
		water := 1200 + (i*250)%1100
		stands := 2 + i%6
		if i%7 == 0 {
			water = 2100
			stands = 7
		}
		days[d.Format("2006-01-02")] = map[string]any{
			"w":  water,
			"s":  stands,
			"ev": []any{},
		}
	}
	raw, err := json.Marshal(map[string]any{"v": 1, "days": days})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set("rhythm_v1", string(raw)); err != nil {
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

	renderPanel := func(dark bool) *ui.Tester {
		th := ThemeFor(dark, false)
		return ui.NewTester(func() {
			bg := style.Hex("#0B0D12")
			if !dark {
				bg = style.Hex("#E7ECF3")
			}
			ui.Column().Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(bg),
				style.Padding(16),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Children(func() {
				RenderPanel(inst.Snapshot(), th, RenderOptions{
					Width:    332,
					Material: sp.Material,
					OnAction: func(id string) {
						_, _ = inst.InvokeActionSync(id, 3*time.Second)
					},
					OnActionArg: func(id string, arg any) {
						_, _ = inst.InvokeActionSyncWithArg(id, arg, 3*time.Second)
					},
				})
			})
		}, 364, 420)
	}

	inst.SetAppearance("light", false)
	inst.WaitIdle(5 * time.Second)
	light := renderPanel(false)
	light.Frame()
	light.Frame()
	saveBarTestPNG(t, light, "38-rhythm-panel-light")

	inst.SetAppearance("dark", false)
	inst.WaitIdle(5 * time.Second)
	dark := renderPanel(true)
	dark.Frame()
	dark.Frame()
	saveBarTestPNG(t, dark, "38-rhythm-panel-dark")

	// Also render an in-progress mid-day state floating directly over an
	// atmospheric desktop wallpaper gradient to verify the dark translucent
	// glass gradient (material="hud") with vibrancy active.
	midDays := map[string]any{}
	for k, v := range days {
		midDays[k] = v
	}
	midDays[now.Format("2006-01-02")] = map[string]any{
		"w": 1250,
		"s": 4,
		"ev": []any{
			map[string]any{"k": "w", "a": 250, "t": now.UnixMilli()},
		},
	}
	midRaw, err := json.Marshal(map[string]any{"v": 1, "days": midDays})
	if err != nil {
		t.Fatal(err)
	}
	midStore, err := bar.NewKVStore(filepath.Join(t.TempDir(), "storage-mid.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := midStore.Set("rhythm_v1", string(midRaw)); err != nil {
		t.Fatal(err)
	}
	midInst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Storage: midStore,
		Offline: true,
		Lang:    "zh",
		Theme:   "dark",
	})
	if err != nil {
		t.Fatalf("NewInstance mid: %v", err)
	}
	defer midInst.Close()
	midInst.SetAppearance("dark", true)
	if !midInst.WaitIdle(5 * time.Second) {
		t.Fatal("midInst WaitIdle timed out")
	}
	vib := ui.NewTester(func() {
		ui.Column().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			ui.GradientFill(ui.LinearGradient{
				From:  style.Hex("#1E3A5F"),
				To:    style.Hex("#3B1D4A"),
				Angle: 135,
				Oklab: true,
				Stops: []ui.GradientStop{
					{Color: style.Hex("#1A3B5C"), At: 0},
					{Color: style.Hex("#1F4E5F"), At: 0.42},
					{Color: style.Hex("#4A2B4C"), At: 0.78},
					{Color: style.Hex("#1B1F30"), At: 1},
				},
			}),
			style.Padding(18),
			style.Align(style.Center),
			style.Justify(style.Center),
		).Children(func() {
			ui.Box().Style(
				style.Width(332),
				style.Radius(14),
				style.Overflow(style.Clip),
				style.Shadow(style.BoxShadow{X: 0, Y: 14, Blur: 32, Color: style.RGBA(0, 0, 0, 0.42)}),
			).Children(func() {
				RenderNode(midInst.Snapshot().Panel, ThemeFor(true, true), RenderOptions{
					Material: sp.Material,
				})
			})
		})
	}, 368, 428)
	vib.Frame()
	vib.Frame()
	saveBarTestPNG(t, vib, "38-rhythm-panel-vibrancy")

	renderDetail := func(dark bool) *ui.Tester {
		th := ThemeFor(dark, false)
		return ui.NewTester(func() {
			ui.Column().Style(
				style.Width(style.Fill),
				style.Background(th.Surface),
				style.Padding(24),
			).Children(func() {
				RenderNode(inst.Snapshot().Detail, th, RenderOptions{
					OnAction: func(id string) {
						_, _ = inst.InvokeActionSync(id, 3*time.Second)
					},
					OnActionArg: func(id string, arg any) {
						_, _ = inst.InvokeActionSyncWithArg(id, arg, 3*time.Second)
					},
				})
			})
		}, 1180, 900)
	}

	inst.SetAppearance("light", false)
	inst.WaitIdle(5 * time.Second)
	detailLight := renderDetail(false)
	detailLight.Frame()
	detailLight.Frame()
	saveBarTestPNG(t, detailLight, "38-rhythm-detail-light")

	inst.SetAppearance("dark", false)
	inst.WaitIdle(5 * time.Second)
	detailDark := renderDetail(true)
	detailDark.Frame()
	detailDark.Frame()
	saveBarTestPNG(t, detailDark, "38-rhythm-detail-dark")

	hydrationAction := ""
	for _, action := range bar.CollectActions(inst.Snapshot()) {
		if action.Type == "ListRow" && action.Text == "补水节奏" {
			hydrationAction = action.ID
			break
		}
	}
	if hydrationAction == "" {
		t.Fatalf("missing hydration guide action: %+v", bar.CollectActions(inst.Snapshot()))
	}
	if _, ok := inst.InvokeActionSync(hydrationAction, 3*time.Second); !ok {
		t.Fatal("open hydration guide failed")
	}
	inst.SetAppearance("light", false)
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("hydration guide WaitIdle timed out")
	}
	guideLight := renderDetail(false)
	guideLight.Frame()
	guideLight.Frame()
	saveBarTestPNG(t, guideLight, "38-rhythm-guide-light")
}
