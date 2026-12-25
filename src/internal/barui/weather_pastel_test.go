package barui

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
)

const weatherPastelMockGeo = `{
  "results": [
    {
      "name": "杭州",
      "admin1": "浙江",
      "country_code": "CN",
      "latitude": 30.2741,
      "longitude": 120.1551
    }
  ]
}`

const weatherPastelMockForecast = `{
  "current": {
    "temperature_2m": 22.4,
    "apparent_temperature": 23.2,
    "relative_humidity_2m": 56,
    "weather_code": 1,
    "is_day": 1,
    "wind_speed_10m": 12.2,
    "wind_direction_10m": 135,
    "wind_gusts_10m": 21.0,
    "pressure_msl": 1016.2,
    "cloud_cover": 24
  },
  "hourly": {
    "time": [
      "2026-12-25T10:00","2026-12-25T11:00","2026-12-25T12:00","2026-12-25T13:00",
      "2026-12-25T14:00","2026-12-25T15:00","2026-12-25T16:00","2026-12-25T17:00",
      "2026-12-25T18:00","2026-12-25T19:00","2026-12-25T20:00","2026-12-25T21:00",
      "2026-12-25T22:00","2026-12-25T23:00","2026-12-26T00:00","2026-12-26T01:00",
      "2026-12-26T02:00","2026-12-26T03:00","2026-12-26T04:00","2026-12-26T05:00",
      "2026-12-26T06:00","2026-12-26T07:00","2026-12-26T08:00","2026-12-26T09:00"
    ],
    "temperature_2m": [22.4,23.6,24.5,25.1,25.3,24.6,23.4,21.8,20.1,18.9,17.8,16.9,16.2,15.6,15.1,14.8,14.5,14.3,14.2,14.4,15.0,16.4,18.2,20.5],
    "weather_code": [1,1,0,0,1,2,2,2,1,1,0,0,0,1,1,1,1,2,2,1,1,0,0,0],
    "is_day": [1,1,1,1,1,1,1,1,0,0,0,0,0,0,0,0,0,0,0,0,1,1,1,1],
    "precipitation_probability": [10,10,10,15,15,15,20,20,15,10,10,5,5,5,5,10,10,10,10,10,10,5,5,5],
    "uv_index": [5.2,5.8,6.1,5.9,5.0,3.8,2.2,0.8,0,0,0,0,0,0,0,0,0,0,0,0,0.4,1.5,2.9,4.3],
    "dew_point_2m": [13.1,13.3,13.5,13.4,13.2,13.0,12.9,12.6,12.2,11.9,11.6,11.4,11.2,11.0,10.9,10.8,10.7,10.6,10.5,10.6,10.8,11.2,11.8,12.5],
    "visibility": [18400,18800,19200,19500,19000,18500,17800,17200,16800,16400,16000,15800,15600,15400,15200,15000,15000,15000,15200,15600,16200,17000,17800,18200]
  },
  "daily": {
    "time": ["2026-12-25","2026-12-26","2026-12-27","2026-12-28","2026-12-29","2026-12-30","2026-12-31"],
    "weather_code": [1,0,2,61,1,0,2],
    "temperature_2m_max": [25.3,26.0,23.4,19.6,22.8,24.1,21.5],
    "temperature_2m_min": [14.2,15.0,13.8,12.1,11.9,12.6,11.4],
    "precipitation_probability_max": [15,10,25,70,15,10,35],
    "sunrise": ["2026-12-25T06:18","2026-12-26T06:18","2026-12-27T06:19","2026-12-28T06:19","2026-12-29T06:19","2026-12-30T06:20","2026-12-31T06:20"],
    "sunset": ["2026-12-25T17:42","2026-12-26T17:43","2026-12-27T17:43","2026-12-28T17:44","2026-12-29T17:44","2026-12-30T17:45","2026-12-31T17:46"],
    "uv_index_max": [6.1,6.4,4.3,2.1,5.0,5.6,3.9]
  }
}`

func TestColorTileAndPastelTokensLightDark(t *testing.T) {
	// Verify semantic pastel & vivid tokens resolve distinctly in Light vs Dark themes.
	light := ThemeFor(false, false)
	dark := ThemeFor(true, false)
	for _, token := range []string{
		"pastelPink", "pastelPinkBorder", "pastelPinkInk",
		"pastelCream", "pastelCreamBorder", "pastelCreamInk",
		"pastelMint", "pastelMintBorder", "pastelMintInk",
		"pastelLavender", "pastelLavenderBorder", "pastelLavenderInk",
		"pastelSky", "pastelSkyBorder", "pastelSkyInk",
		"pastelSand", "pastelSandBorder", "pastelSandInk",
		"vividBlueFrom", "vividBlueTo", "vividGreenFrom", "vividGreenTo",
	} {
		lc, lok := light.semanticColor(token)
		dc, dok := dark.semanticColor(token)
		if !lok || !dok {
			t.Fatalf("expected semantic token %q in both light and dark themes", token)
		}
		if lc == dc {
			t.Fatalf("expected %q to adapt between light (%v) and dark (%v)", token, lc, dc)
		}
	}

	const sampleBar = `<bar protocol-version="0" version="1.0.0" id="tile-kit-test" title="Tile Kit" category="life" icon="sun" material="glass" surfaces="panel,detail" detail-layout="full">
  <script><![CDATA[
    export default {
      render() {
        const tiles = [
          { preset: "pink", value: "23°", label: "体感温度", sub: "温暖舒适", watermarkIcon: "thermometer", watermarkRotate: 8 },
          { preset: "cream", value: "5.2", unit: "中等", label: "紫外线", sub: "建议防晒", watermarkIcon: "sun", watermarkRotate: -10 },
          { preset: "mint", value: "56%", label: "空气湿度", sub: "清爽宜人", watermarkIcon: "droplets", watermarkRotate: -6 },
          { preset: "lavender", value: "12", unit: "km/h", label: "东南风", sub: "轻风拂面", watermarkIcon: "compass" }
        ];
        const vividRow = $ui.tileGrid([
          { preset: "blue-vivid", kicker: "今日降水", value: "15%", sub: "无需带伞", watermarkIcon: "umbrella", watermarkRotate: -10 },
          { preset: "green-vivid", kicker: "日照时长", value: "11h 24m", sub: "06:18 — 17:42", watermarkIcon: "sun" }
        ], 2);
        const horizTile = $ui.colorTile({
          preset: "sky",
          fillWidth: true,
          layout: "horizontal",
          value: "22°",
          label: "晴间多云",
          sub: "横向宽卡测试",
          watermarkIcon: "cloud-sun",
          watermarkSize: 64,
          watermarkRotate: -8
        });
        const statPastel = $ui.statGrid([
          { preset: "pink", value: "98%", label: "达标率", watermarkIcon: "check" },
          { preset: "mint", value: "42", label: "活跃数", watermarkIcon: "activity" }
        ], 2);
        return {
          tray: { title: "22°", icon: "lucide:sun" },
          panel: h("Column", { preferredWidth: 320, padding: 12, gap: 10 },
            horizTile,
            $ui.tileGrid(tiles, 2),
            vividRow,
            statPastel,
            h("Icon", { name: "sun", size: 20, opacity: 0.4, rotate: 15, scale: 1.1 })
          ),
          detail: h("Column", { layout: "full", preferredWidth: 960, preferredHeight: 540, padding: 20, gap: 12 },
            horizTile,
            $ui.tileGrid(tiles, 4),
            vividRow
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, snap, warnings, err := bar.CheckRender(sampleBar, "zh")
	if err != nil {
		t.Fatalf("CheckRender tile-kit-test: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if audit := AuditSnapshot(snap, sp); !audit.OK {
		t.Fatalf("AuditSnapshot warnings: %v", audit.Warnings)
	}
	if audit := AuditDetailSnapshot(snap, sp); !audit.OK {
		t.Fatalf("AuditDetailSnapshot warnings: %v", audit.Warnings)
	}
	if res := bar.ValidateDetailTree(sp, snap); !res.OK {
		t.Fatalf("ValidateDetailTree errors: %v", res.Errors)
	}
	for _, darkMode := range []bool{false, true} {
		if res, err := RenderPreview(snap, PreviewOptions{Dark: darkMode, Vibrancy: true, Material: "glass", Scale: 1}); err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview panel (dark=%v): err=%v len=%d", darkMode, err, len(res.PNG))
		}
		if res, err := RenderPreview(snap, PreviewOptions{Dark: darkMode, Surface: "detail", Spec: sp, Scale: 1}); err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview detail (dark=%v): err=%v len=%d", darkMode, err, len(res.PNG))
		}
	}
}

func TestWeatherPastelCardsExamplePreviewAndAudit(t *testing.T) {
	srcBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "weather-pastel-cards.bar"))
	if err != nil {
		t.Fatalf("read weather-pastel-cards.bar: %v", err)
	}
	src := string(srcBytes)

	sp, snap0, warnings, err := bar.CheckRender(src, "zh")
	if err != nil {
		t.Fatalf("CheckRender: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("CheckRender warnings: %v", warnings)
	}
	if snap0.Panel == nil || snap0.Detail == nil {
		t.Fatal("expected non-nil panel and detail")
	}

	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := "{}"
			switch {
			case strings.Contains(req.URL.Host, "geocoding-api.open-meteo.com"):
				body = weatherPastelMockGeo
			case strings.Contains(req.URL.Host, "api.open-meteo.com"):
				body = weatherPastelMockForecast
			}
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(body)),
			}, nil
		}),
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Client:  mockClient,
		Lang:    "zh",
		Theme:   "light",
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	defer inst.Close()

	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}

	lightSnap := inst.Snapshot()
	if audit := AuditSnapshot(lightSnap, sp); !audit.OK {
		t.Fatalf("Light Panel AuditSnapshot warnings: %v", audit.Warnings)
	}
	if audit := AuditDetailSnapshot(lightSnap, sp); !audit.OK {
		t.Fatalf("Light Detail AuditDetailSnapshot warnings: %v", audit.Warnings)
	}
	if val := bar.ValidateDetailTree(sp, lightSnap); !val.OK {
		t.Fatalf("Light Detail ValidateDetailTree errors: %v", val.Errors)
	}

	lightRes, err := RenderPreview(lightSnap, PreviewOptions{
		Dark:     false,
		Vibrancy: true,
		Material: sp.Material,
		Scale:    2,
	})
	if err != nil {
		t.Fatalf("RenderPreview light panel: %v", err)
	}
	detailLightRes, err := RenderPreview(lightSnap, PreviewOptions{
		Dark:    false,
		Surface: "detail",
		Spec:    sp,
		Scale:   2,
	})
	if err != nil {
		t.Fatalf("RenderPreview light detail: %v", err)
	}

	darkInst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Client:  mockClient,
		Lang:    "zh",
		Theme:   "dark",
	})
	if err != nil {
		t.Fatalf("NewInstance dark: %v", err)
	}
	defer darkInst.Close()
	if !darkInst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle dark timed out")
	}
	darkSnap := darkInst.Snapshot()
	if audit := AuditSnapshot(darkSnap, sp); !audit.OK {
		t.Fatalf("Dark Panel AuditSnapshot warnings: %v", audit.Warnings)
	}
	if audit := AuditDetailSnapshot(darkSnap, sp); !audit.OK {
		t.Fatalf("Dark Detail AuditDetailSnapshot warnings: %v", audit.Warnings)
	}

	darkRes, err := RenderPreview(darkSnap, PreviewOptions{
		Dark:     true,
		Vibrancy: true,
		Material: sp.Material,
		Scale:    2,
	})
	if err != nil {
		t.Fatalf("RenderPreview dark panel: %v", err)
	}
	detailDarkRes, err := RenderPreview(darkSnap, PreviewOptions{
		Dark:    true,
		Surface: "detail",
		Spec:    sp,
		Scale:   2,
	})
	if err != nil {
		t.Fatalf("RenderPreview dark detail: %v", err)
	}

	// Verify interactive tab switch on Panel (5日) and Detail (降水).
	dailyActionID := findActionByKey(inst.Snapshot().Panel, "tab:daily")
	if dailyActionID == "" {
		t.Fatal("missing tab:daily action")
	}
	if _, ok := inst.InvokeActionSync(dailyActionID, 3*time.Second); !ok {
		t.Fatal("InvokeActionSync(tab:daily) timed out")
	}
	rainActionID := findActionByKey(inst.Snapshot().Detail, "detail:metric:rain")
	if rainActionID == "" {
		t.Fatal("missing detail:metric:rain action")
	}
	if _, ok := inst.InvokeActionSync(rainActionID, 3*time.Second); !ok {
		t.Fatal("InvokeActionSync(detail:metric:rain) timed out")
	}
	if !strings.Contains(strings.Join(detailLightRes.Texts, " "), "24 小时气象趋势") {
		t.Fatalf("expected wide detail texts to include 24 小时气象趋势, got: %v", detailLightRes.Texts)
	}

	if outDir := os.Getenv("WEATHER_PREVIEW_DIR"); outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", outDir, err)
		}
		for name, pngBytes := range map[string][]byte{
			"weather_pastel_light.png":        lightRes.PNG,
			"weather_pastel_dark.png":         darkRes.PNG,
			"weather_pastel_detail_light.png": detailLightRes.PNG,
			"weather_pastel_detail_dark.png":  detailDarkRes.PNG,
		} {
			if err := os.WriteFile(filepath.Join(outDir, name), pngBytes, 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
	}
	t.Logf("panel=%dx%d(measured=%d) detail=%dx%d",
		lightRes.Width, lightRes.Height, lightRes.MeasuredHeight,
		detailLightRes.Width, detailLightRes.Height)
}

func findActionByKey(n *bar.Node, wantKey string) string {
	if n == nil {
		return ""
	}
	if k, ok := PropString(n.Props, "key"); ok && k == wantKey && n.OnClickID != "" {
		return n.OnClickID
	}
	for _, ch := range n.Children {
		if id := findActionByKey(ch, wantKey); id != "" {
			return id
		}
	}
	return ""
}
