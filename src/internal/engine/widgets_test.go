package engine

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func rawSources(m map[string]any) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(m))
	for k, v := range m {
		b, _ := json.Marshal(v)
		out[k] = b
	}
	return out
}

func TestProgressBarStandalone(t *testing.T) {
	// 1. Array shorthand directly on Result.progressBar (no chart field).
	arrSrc := `export function meta() { return { name: "数组进度", sources: {} }; }
export function render(ctx) {
  return {
    title: "数组进度",
    big: "50%",
    sub: "",
    lines: [],
    progressBar: [{ name: "阅读", value: 5, max: 10, unit: "章", color: "#00F5D4" }],
  };
}`
	s, err := CompileLang("pb-arr.js", arrSrc, "zh")
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run(context.Background(), Input{Now: time.Now(), Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Chart != nil {
		t.Fatalf("expected nil chart for standalone progressBar, got %+v", res.Chart)
	}
	if res.ProgressBar == nil || len(res.ProgressBar.Items) != 1 {
		t.Fatalf("progressBar %+v", res.ProgressBar)
	}
	if it := res.ProgressBar.Items[0]; it.Name != "阅读" || it.Percent() != 50 || it.Color != "#00F5D4" {
		t.Errorf("item %+v", it)
	}

	// 2. Full styled neon object directly on Result.progressBar.
	neonSrc := `export function meta() { return { name: "霓虹进度", sources: {} }; }
export function render(ctx) {
  return {
    title: "霓虹进度",
    big: "78%",
    sub: "本周目标",
    lines: [],
    progressBar: {
      style: "neon",
      height: 12,
      track: "dark",
      glow: 1.2,
      segments: 12,
      hideLabel: false,
      items: [
        { name: "季度 OKR", value: 78, max: 100, unit: "%", color: "#00F5D4", to: "#38BDF8" },
      ],
    },
  };
}`
	s2, err := CompileLang("pb-neon.js", neonSrc, "zh")
	if err != nil {
		t.Fatal(err)
	}
	res2, err := s2.Run(context.Background(), Input{Now: time.Now(), Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Chart != nil {
		t.Fatalf("expected nil chart for neon progressBar, got %+v", res2.Chart)
	}
	pb := res2.ProgressBar
	if pb == nil || pb.Style != "neon" || pb.Height != 12 || pb.Track != "dark" || pb.Glow != 1.2 || pb.Segments != 12 || len(pb.Items) != 1 {
		t.Fatalf("neon progressBar %+v", pb)
	}
	if pb.Items[0].To != "#38BDF8" {
		t.Errorf("expected gradient target #38BDF8, got %q", pb.Items[0].To)
	}

	// 3. Matrix LED dot progressBar with custom rows, total, stacked, and animate.
	matrixSrc := `export function meta() { return { name: "点阵额度", sources: {} }; }
export function render() {
  return {
    title: "点阵额度",
    big: "84%",
    sub: "本月配额",
    lines: [],
    progressBar: {
      style: "matrix",
      rows: 7,
      cols: 42,
      total: 100,
      stacked: true,
      animate: true,
      glow: 1.1,
      track: "dark",
      items: [
        { name: "Sonnet", value: 24, color: "#3B82F6" },
        { name: "Opus", value: 16, color: "#22C55E" },
        { name: "Haiku", value: 28, color: "#06B6D4" },
        { name: "Cache", value: 16, color: "#F97316" },
      ],
    },
  };
}`
	s3, err := CompileLang("pb-matrix.js", matrixSrc, "zh")
	if err != nil {
		t.Fatal(err)
	}
	res3, err := s3.Run(context.Background(), Input{Now: time.Now(), Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	mpb := res3.ProgressBar
	if mpb == nil || mpb.Style != "matrix" || mpb.Rows != 7 || mpb.Cols != 42 || mpb.Total != 100 ||
		mpb.Stacked == nil || !*mpb.Stacked || mpb.Animate == nil || !*mpb.Animate || len(mpb.Items) != 4 {
		t.Fatalf("matrix progressBar %+v", mpb)
	}
}

func TestRichWidgetsFromScript(t *testing.T) {
	for _, typ := range []string{"progressBar", "donut", "checklist", "kv", "countdown", "clock", "contrib"} {
		if UnknownChartType(typ) {
			t.Errorf("%q reported as unknown chart type", typ)
		}
	}
	if !UnknownChartType("pie") {
		t.Error("pie should remain unknown")
	}

	cases := []struct {
		name  string
		body  string
		check func(t *testing.T, res Result)
	}{
		{
			name: "donut",
			body: `{ type: "donut", donut: { center: "¥6420", sub: "总计", thickness: 0.3, neon: true }, slices: [{ name: "餐饮", value: 2180, color: "#00F5D4", unit: "元" }] }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || res.Chart.Donut == nil || !res.Chart.Donut.Neon || len(res.Chart.Slices) != 1 || res.Chart.Slices[0].Value != 2180 {
					t.Errorf("donut %+v", res.Chart)
				}
			},
		},
		{
			name: "checklist",
			body: `{ type: "checklist", checklist: [{ label: "晨间复盘", done: true, note: "09:00", badge: "工作", color: "#10B981" }] }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || len(res.Chart.Checklist) != 1 || !res.Chart.Checklist[0].Done || res.Chart.Checklist[0].Badge != "工作" {
					t.Errorf("checklist %+v", res.Chart)
				}
			},
		},
		{
			name: "kv",
			body: `{ type: "kv", kv: [{ label: "API", value: "24ms", sub: "Tokyo", badge: "OK", status: "ok" }] }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || len(res.Chart.KV) != 1 || res.Chart.KV[0].Status != "ok" || res.Chart.KV[0].Value != "24ms" {
					t.Errorf("kv %+v", res.Chart)
				}
			},
		},
		{
			name: "countdown",
			body: `{ type: "countdown", countdown: [{ label: "新年", target: "2027-01-01", start: "2026-01-01", style: "neon", color: "#00F5D4" }] }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || len(res.Chart.Countdown) != 1 || res.Chart.Countdown[0].Style != "neon" {
					t.Errorf("countdown %+v", res.Chart)
				}
			},
		},
		{
			name: "clock",
			body: `{ type: "clock", clock: { style: "world", seconds: true, neon: true, color: "#00F5D4", zones: [{ label: "上海", offset: 8 }] } }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || res.Chart.Clock == nil || res.Chart.Clock.Style != "world" || !res.Chart.Clock.Neon || len(res.Chart.Clock.Zones) != 1 {
					t.Errorf("clock %+v", res.Chart)
				}
			},
		},
		{
			name: "contrib",
			body: `{ type: "contrib", contrib: { color: "#10B981", max: 4, weeks: 12, unit: "次", neon: true, cells: [{ date: "2026-11-20", value: 3 }] } }`,
			check: func(t *testing.T, res Result) {
				if res.Chart == nil || res.Chart.Contrib == nil || res.Chart.Contrib.Weeks != 12 || len(res.Chart.Contrib.Cells) != 1 || res.Chart.Contrib.Cells[0].Value != 3 {
					t.Errorf("contrib %+v", res.Chart)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `export function meta() { return { name: "` + tc.name + `", sources: {} }; }
export function render(ctx) { return { title: "` + tc.name + `", big: "", sub: "", lines: [], chart: ` + tc.body + ` }; }`
			s, err := CompileLang(tc.name+".js", src, "zh")
			if err != nil {
				t.Fatal(err)
			}
			res, err := s.Run(context.Background(), Input{Now: time.Now(), Lang: "zh"})
			if err != nil {
				t.Fatal(err)
			}
			tc.check(t, res)
		})
	}
}

func TestNewStyleBuiltins(t *testing.T) {
	now := time.Date(2026, 11, 21, 9, 30, 0, 0, time.FixedZone("CST", 8*3600))
	byID := map[string]string{}
	for _, b := range Builtins() {
		byID[b.ID] = b.Source
	}

	run := func(t *testing.T, id, lang string, in Input) Result {
		t.Helper()
		src, ok := byID[id]
		if !ok {
			t.Fatalf("missing builtin %q", id)
		}
		s, err := CompileLang(id+".js", src, lang)
		if err != nil {
			t.Fatalf("%s (%s) compile: %v", id, lang, err)
		}
		in.Now = now
		in.Lang = lang
		res, err := s.Run(context.Background(), in)
		if err != nil {
			t.Fatalf("%s (%s) run: %v", id, lang, err)
		}
		if res.Title == "" || res.Big == "" {
			t.Errorf("%s (%s): empty title or big: %+v", id, lang, res)
		}
		return res
	}

	// 4. gold-kv: kv store gold board
	rg := run(t, "gold-kv", "zh", Input{Sources: rawSources(map[string]any{
		"gold": map[string]any{
			"date":   "2026-11-21",
			"stores": []any{map[string]any{"brand": "周大福", "price": 815}, map[string]any{"brand": "老凤祥", "price": 810}},
			"metals": []any{map[string]any{"name": "今日金价", "unit": "元/克", "sell_price": 640}},
		},
	})})
	if rg.Chart == nil || rg.Chart.Type != "kv" || len(rg.Chart.KV) != 2 || rg.Chart.KV[0].Badge != "+175" {
		t.Errorf("gold-kv: %+v", rg.Chart)
	}
	if rg.MenuBar == nil || rg.MenuBar.Title != "¥640" || len(rg.Menu) == 0 {
		t.Errorf("gold-kv menubar/menu: %+v %+v", rg.MenuBar, rg.Menu)
	}
	// JD Finance live gold + store spread
	rgJD := run(t, "gold-kv", "zh", Input{Sources: rawSources(map[string]any{
		"jd": map[string]any{
			"resultData": map[string]any{
				"datas": map[string]any{
					"price":          "779.59",
					"yesterdayPrice": "773.40",
					"upAndDownAmt":   "+6.19",
					"upAndDownRate":  "+0.80%",
					"productSku":     "21001001000001",
					"time":           "1796214693000",
				},
			},
		},
		"jdms": map[string]any{
			"resultData": map[string]any{
				"datas": map[string]any{
					"price":          "779.38",
					"yesterdayPrice": "773.35",
					"upAndDownAmt":   "+6.03",
					"upAndDownRate":  "+0.78%",
					"productSku":     "1961543816",
					"time":           "1796214714000",
				},
			},
		},
		"stores": map[string]any{
			"JO_42660": map[string]any{"q1": 1077.0, "q70": -8.0, "time": 1796177593000},
			"JO_42625": map[string]any{"q1": 1076.0, "q70": -4.0, "time": 1796177590000},
		},
		"ctf": map[string]any{
			"data": map[string]any{
				"todayDate":        "2026-12-02 14:06:57",
				"todayPriceHK":     1077.0,
				"todayPriceTzjt":   950.0,
				"todayPriceHgjShi": 910.0,
			},
		},
	})})
	if rgJD.Big != "779.59" || rgJD.MenuBar == nil || rgJD.MenuBar.Title != "¥779.59" || rgJD.MenuBar.RefreshSec != 15 {
		t.Errorf("gold-kv JD live: big=%q menubar=%+v", rgJD.Big, rgJD.MenuBar)
	}
	if rgJD.Chart == nil || len(rgJD.Chart.KV) != 4 || rgJD.Chart.KV[0].Badge != "+0.80%" || rgJD.Chart.KV[2].Badge != "-8" {
		t.Errorf("gold-kv JD+jijinhao kv: %+v", rgJD.Chart)
	}
	if got := unwrapJSON([]byte("var quote_json = {\"flag\":true};")); string(got) != `{"flag":true}` {
		t.Errorf("unwrapJSON failed: %q", string(got))
	}

	// 6. aqi-neon: standalone neon progressBar (no chart)
	raqi := run(t, "aqi-neon", "zh", Input{Sources: rawSources(map[string]any{
		"air": map[string]any{"current": map[string]any{"us_aqi": 42, "pm2_5": 14.5, "pm10": 28.0, "time": "2026-11-21T09:00"}},
	})})
	if raqi.Chart != nil || raqi.ProgressBar == nil || raqi.ProgressBar.Style != "neon" || len(raqi.ProgressBar.Items) != 3 {
		t.Errorf("aqi-neon: chart=%+v pb=%+v", raqi.Chart, raqi.ProgressBar)
	}

	// 9. year-countdown: single hero (view=0) & milestones list (view=1)
	ry0 := run(t, "year-countdown", "zh", Input{View: map[string]float64{"view": 0}})
	if ry0.Chart == nil || ry0.Chart.Type != "countdown" || len(ry0.Chart.Countdown) != 1 {
		t.Errorf("year-countdown view=0: %+v", ry0.Chart)
	}
	ry1 := run(t, "year-countdown", "en", Input{View: map[string]float64{"view": 1}})
	if ry1.Chart == nil || ry1.Chart.Type != "countdown" || len(ry1.Chart.Countdown) != 4 {
		t.Errorf("year-countdown view=1: %+v", ry1.Chart)
	}

	// 10. world-clock: world clock + menubar (style switching is handled by clockStylePicker)
	rc := run(t, "world-clock", "zh", Input{})
	if rc.Chart == nil || rc.Chart.Type != "clock" || rc.Chart.Clock == nil || rc.Chart.Clock.Style != "world" {
		t.Errorf("world-clock: %+v", rc.Chart)
	}
	if rc.MenuBar == nil || rc.MenuBar.Title == "" {
		t.Errorf("world-clock missing menubar: %+v", rc.MenuBar)
	}

	// 12. ip-dashboard: bento IP & network connectivity dashboard (zh, en, group dim, offline)
	mockProbe := map[string]any{
		"fetchedAt": now.UnixMilli(),
		"hero": map[string]any{
			"ip":          "39.180.138.19",
			"countryCode": "cn",
			"isp":         "China Mobile",
			"geoZh":       "中国 浙江 杭州 余杭 移动",
			"geoEn":       "China Zhejiang Hangzhou China Mobile",
			"propertyZh":  "家庭宽带 (ISP)",
			"propertyEn":  "Residential (ISP)",
			"risk": map[string]any{
				"asn":            56041,
				"asOrganization": "China Mobile",
				"cidr":           "39.180.138.0/24",
				"isResidential":  true,
				"abuser_score":   "0.0008 (Low)",
				"timezone":       "Asia/Shanghai",
			},
		},
		"probes": []any{
			map[string]any{"name": "字节跳动", "enName": "ByteDance", "icon": "bytedance", "flag": "cn", "tag": "domestic", "medianMs": 19, "minMs": 17, "maxMs": 22, "success": 12, "total": 12, "dots": []int{19, 18, 20, 19, 19, 21, 18, 19, 20, 18, 19, 22}},
			map[string]any{"name": "Cloudflare", "enName": "Cloudflare", "icon": "cloudflare", "tag": "international", "medianMs": -1, "minMs": -1, "maxMs": -1, "success": 0, "total": 12, "dots": []int{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1}},
		},
		"exits": []any{
			map[string]any{"ip": "39.180.138.19", "countryCode": "cn", "geoZh": "中国 浙江 杭州", "geoEn": "China Zhejiang Hangzhou", "count": 1, "sites": []string{"网易"}},
			map[string]any{"ip": "13.158.209.152", "countryCode": "jp", "geoZh": "日本 Tokyo Amazon.com", "geoEn": "Japan Tokyo Amazon.com", "count": 1, "sites": []string{"claude.ai"}},
		},
		"splits": []any{
			map[string]any{"name": "网易", "type": "domestic", "ip": "39.180.138.19", "countryCode": "cn", "geoZh": "中国 浙江 杭州", "geoEn": "China Zhejiang Hangzhou", "latencyMs": 18, "status": "ok"},
			map[string]any{"name": "claude.ai", "type": "international", "category": "ai", "ip": "13.158.209.152", "countryCode": "jp", "geoZh": "日本 Tokyo Amazon.com", "geoEn": "Japan Tokyo Amazon.com", "latencyMs": 87, "status": "ok"},
		},
	}
	rib := run(t, "ip-dashboard", "zh", Input{NetProbe: mockProbe})
	if rib.Chart == nil || rib.Chart.Type != "bento" || rib.Chart.Bento == nil || rib.Chart.Bento.Hero == nil {
		t.Fatalf("ip-dashboard failed: %+v", rib.Chart)
	}
	if rib.Chart.Bento.Hero.Value != "39.180.138.19" || len(rib.Chart.Bento.Probes.Items) != 2 || len(rib.Chart.Bento.Pills.Items) != 2 {
		t.Errorf("ip-dashboard bento mismatch: %+v", rib.Chart.Bento)
	}
	if rib.Chart.Bento.DetailTable == nil || len(rib.Chart.Bento.DetailTable.Rows) != 2 {
		t.Errorf("ip-dashboard detailTable mismatch: %+v", rib.Chart.Bento.DetailTable)
	}
	ribAI := run(t, "ip-dashboard", "en", Input{NetProbe: mockProbe, View: map[string]float64{"group": 3}})
	if ribAI.Chart == nil || ribAI.Chart.Bento == nil || ribAI.Chart.Bento.DetailTable == nil || len(ribAI.Chart.Bento.DetailTable.Rows) != 1 {
		t.Errorf("ip-dashboard group=3 AI filter mismatch: %+v", ribAI.Chart)
	}
	if ribAI.Chart.Bento.Probes.Items[1].Text != "Timeout" {
		t.Errorf("ip-dashboard en timeout label = %q, want Timeout", ribAI.Chart.Bento.Probes.Items[1].Text)
	}
	ribOff := run(t, "ip-dashboard", "zh", Input{NetProbe: map[string]any{"error": "离线模式"}})
	if ribOff.Big != "--" || ribOff.Chart != nil {
		t.Errorf("ip-dashboard offline fallback unexpected: %+v", ribOff)
	}
}
