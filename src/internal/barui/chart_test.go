package barui

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestTrendChartSummaryLegendSwitchAndPopoverInteraction(t *testing.T) {
	tpl, ok := bar.TemplateByID("usage-trend")
	if !ok {
		t.Fatal("missing usage-trend template")
	}
	sp, err := bar.Parse(tpl.Source)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Offline: true,
		Theme:   "light",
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
		t.Fatalf("snapshot error: %s", snap.Error)
	}
	if audit := AuditSnapshot(snap, sp); !audit.OK {
		t.Fatalf("usage-trend audit warnings: %+v", audit.Warnings)
	}

	chartStates := map[string]*ChartState{}
	getChartState := func(key string) *ChartState {
		if chartStates[key] == nil {
			chartStates[key] = NewChartState()
		}
		return chartStates[key]
	}

	var lastRange string
	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderPanel(snap, th, RenderOptions{
			Width:      320,
			Lang:       "zh",
			ChartState: getChartState,
			OnActionArg: func(id string, arg any) {
				if v, ok := arg.(string); ok {
					lastRange = v
				}
			},
		})
	}, 360, 480)
	tt.Frame()
	tt.Frame()

	texts := tt.Texts()
	for _, want := range []string{"全部", "累计", "日均", "12-09", "12-22", "Claude", "OpenAI", "Gemini", "7D", "14D", "30D"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("expected initial render to contain %q, got texts=%v", want, texts)
		}
	}

	// Capture initial cumulative total text (for "全部" over 14 days).
	var initialTotal string
	for i, txt := range texts {
		if txt == "累计" && i+1 < len(texts) {
			initialTotal = texts[i+1]
			break
		}
	}
	if !strings.HasPrefix(initialTotal, "$") {
		t.Fatalf("expected formatted cumulative total after 累计, got %q (texts=%v)", initialTotal, texts)
	}

	// Find the chart state and click inside the plot area to open the custom breakdown popover.
	var cs *ChartState
	for _, st := range chartStates {
		cs = st
		break
	}
	if cs == nil {
		t.Fatal("expected ChartState to be allocated")
	}

	// Locate the date row ("12-09") to calculate the plot vertical center just above it.
	dateRect, okDate := tt.Find("12-09")
	if !okDate {
		t.Fatalf("could not locate start date 12-09 in layout")
	}
	plotY := dateRect.Y - 40
	if plotY < 20 {
		t.Fatalf("unexpected plotY=%.1f from dateRect=%+v", plotY, dateRect)
	}

	// Hover over the plot -> subtle hover readout pill appears without pinning popover.
	tt.MoveTo(ui.Point{X: dateRect.X + 90, Y: plotY})
	tt.Frame()
	if cs.hoverIndex.Peek() < 0 || cs.popoverOpen.Peek() {
		t.Fatalf("expected hoverIndex >= 0 and popover closed on hover, got hover=%d open=%v", cs.hoverIndex.Peek(), cs.popoverOpen.Peek())
	}

	// Click near the left-middle point on the plot -> custom popover opens.
	tt.ClickAt(ui.Point{X: dateRect.X + 90, Y: plotY})
	tt.Frame()
	if !cs.popoverOpen.Peek() || cs.pinnedIndex.Peek() < 0 {
		t.Fatalf("expected click popover to open, got open=%v pinned=%d", cs.popoverOpen.Peek(), cs.pinnedIndex.Peek())
	}
	firstPinned := cs.pinnedIndex.Peek()
	popTexts := tt.Texts()
	if !slices.Contains(popTexts, "点击下方图例可切换单个来源趋势") {
		t.Fatalf("expected custom breakdown popover footer in texts, got %v", popTexts)
	}

	// Click a different point further right -> popover moves to the new day.
	tt.ClickAt(ui.Point{X: dateRect.X + 220, Y: plotY})
	tt.Frame()
	if !cs.popoverOpen.Peek() || cs.pinnedIndex.Peek() == firstPinned {
		t.Fatalf("expected popover to move to a new point, first=%d now=%d open=%v", firstPinned, cs.pinnedIndex.Peek(), cs.popoverOpen.Peek())
	}
	secondPinned := cs.pinnedIndex.Peek()

	// Click the same point again -> popover toggles closed.
	tt.ClickAt(ui.Point{X: dateRect.X + 220, Y: plotY})
	tt.Frame()
	if cs.popoverOpen.Peek() || cs.pinnedIndex.Peek() != -1 {
		t.Fatalf("expected clicking same point (%d) to close popover, got open=%v pinned=%d", secondPinned, cs.popoverOpen.Peek(), cs.pinnedIndex.Peek())
	}

	// Re-open popover and dismiss via Escape key.
	tt.ClickAt(ui.Point{X: dateRect.X + 140, Y: plotY})
	tt.Frame()
	if !cs.popoverOpen.Peek() {
		t.Fatal("expected popover to reopen")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if cs.popoverOpen.Peek() || cs.pinnedIndex.Peek() != -1 {
		t.Fatalf("expected Escape to dismiss popover, got open=%v pinned=%d", cs.popoverOpen.Peek(), cs.pinnedIndex.Peek())
	}

	// Click the "Claude" legend chip -> active series switches, summary total updates without dropdown!
	if err := tt.Click("Claude"); err != nil {
		t.Fatalf("clicking Claude legend failed: %v", err)
	}
	tt.Frame()
	if cs.activeSeries.Peek() != 1 {
		t.Fatalf("expected activeSeries=1 (Claude), got %d", cs.activeSeries.Peek())
	}
	afterTexts := tt.Texts()
	var claudeTotal string
	for i, txt := range afterTexts {
		if txt == "累计" && i+1 < len(afterTexts) {
			claudeTotal = afterTexts[i+1]
			break
		}
	}
	if claudeTotal == "" || claudeTotal == initialTotal {
		t.Fatalf("expected cumulative total to update after switching legend to Claude (before=%q after=%q)", initialTotal, claudeTotal)
	}

	// Click fine-text Segmented "7D" option -> fires onChange("7D").
	if err := tt.Click("7D"); err != nil {
		t.Fatalf("clicking text Segmented 7D failed: %v", err)
	}
	tt.Frame()
	if lastRange != "7D" {
		t.Fatalf("expected clicking text Segmented 7D to fire action arg '7D', got %q", lastRange)
	}
}

func TestChartCustomVDOMTooltipFromRenderTooltip(t *testing.T) {
	src := `<bar protocol-version="0" version="1.0.0" id="custom-vdom-tip" title="Custom Tip" material="glass">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "Tip" },
          panel: h("Column", { preferredWidth: 300, padding: 14, gap: 10 },
            $ui.trendChart({
              key: "vdom-tip-chart",
              height: 100,
              labels: ["Mon", "Tue", "Wed", "Thu"],
              defaultSelectedIndex: 2,
              series: [{ name: "Requests", points: [120, 180, 260, 210] }],
              renderTooltip: ({ label, value }) => h("Column", { gap: 4 },
                h("Row", { alignItems: "center", gap: 6 },
                  $ui.badge("CUSTOM", "accent"),
                  h("Text", { fontSize: 11.5, fontWeight: 600 }, label + " Breakdown")
                ),
                $ui.kv("API Gateway", String(value - 60)),
                $ui.kv("Worker", "60")
              )
            })
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := bar.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Offline: true, Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("snapshot error: %s", snap.Error)
	}

	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderPanel(snap, th, RenderOptions{Width: 300, Lang: "en"})
	}, 340, 320)
	tt.Frame()
	tt.Frame()

	texts := tt.Texts()
	for _, want := range []string{"Requests", "Total", "Avg/d", "Mon", "Thu", "CUSTOM", "Wed Breakdown", "API Gateway", "200", "Worker", "60"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("expected custom VDOM popover text %q, got texts=%v", want, texts)
		}
	}
}

func TestChartTextSegmentedAndVisualQA(t *testing.T) {
	tpl, ok := bar.TemplateByID("usage-trend")
	if !ok {
		t.Fatal("missing usage-trend template")
	}
	sp, err := bar.Parse(tpl.Source)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Offline: true, Theme: "light", Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()

	outDir := os.Getenv("SCRIPTBOARD_CHART_QA_DIR")
	for _, dark := range []bool{false, true} {
		themeName := "light"
		if dark {
			themeName = "dark"
		}
		// 1. Default trend view (summary + vertical grid + end dot + start/end dates + legend + fine text Segmented).
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:     dark,
			Width:    320,
			Scale:    2,
			Material: sp.Material,
		})
		if err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview(%s) failed: err=%v len=%d", themeName, err, len(res.PNG))
		}
		if outDir != "" {
			_ = os.MkdirAll(outDir, 0o755)
			_ = os.WriteFile(filepath.Join(outDir, "trend-"+themeName+".png"), res.PNG, 0o644)
		}

		// 2. Interactive view with click popover open on day 9 (12-18 peak) + switched series.
		th := ThemeFor(dark, false)
		stageBG := s.Hex("#EAEFF6")
		if dark {
			stageBG = s.Hex("#0B0E14")
		}
		chartStates := map[string]*ChartState{}
		tt := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(stageBG), s.Padding(16), s.Align(s.Center)).Children(func() {
				RenderPanel(snap, th, RenderOptions{
					Width: 320,
					Lang:  "zh",
					ChartState: func(key string) *ChartState {
						if chartStates[key] == nil {
							chartStates[key] = NewChartState()
						}
						return chartStates[key]
					},
				})
			})
		}, 352, 400)
		tt.SetDark(dark)
		tt.SetScale(2)
		tt.Frame()
		tt.Frame()

		dateRect, okDate := tt.Find("12-09")
		if !okDate {
			t.Fatalf("missing 12-09 in %s interactive render", themeName)
		}
		tt.ClickAt(ui.Point{X: dateRect.X + 195, Y: dateRect.Y - 40})
		tt.Frame()
		tt.Frame()

		img := tt.Image()
		if img == nil {
			t.Fatalf("nil image in %s interactive render", themeName)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		if outDir != "" {
			_ = os.WriteFile(filepath.Join(outDir, "trend-popover-"+themeName+".png"), buf.Bytes(), 0o644)
		}
	}
}
