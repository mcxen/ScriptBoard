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
			RenderPanel(inst.Snapshot(), th, RenderOptions{
				Width:    324,
				Material: "glass",
				OnAction: func(id string) {
					_, _ = inst.InvokeActionSync(id, 3*time.Second)
				},
				OnActionArg: func(id string, arg any) {
					_, _ = inst.InvokeActionSyncWithArg(id, arg, 3*time.Second)
				},
			})
		}, 360, 560)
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
}
