package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func runBuiltinRound2(t *testing.T, id, lang string, rawSources map[string]string, in Input) Result {
	t.Helper()
	src := ""
	for _, b := range Builtins() {
		if b.ID == id {
			src = b.Source
		}
	}
	if src == "" {
		t.Fatalf("builtin %s not found", id)
	}
	sc, err := CompileLang(id+".js", src, lang)
	if err != nil {
		t.Fatalf("compile %s: %v", id, err)
	}
	in.Lang = lang
	if in.Now.IsZero() {
		in.Now = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	}
	sources := map[string]json.RawMessage{}
	for k, v := range rawSources {
		sources[k] = json.RawMessage(v)
	}
	in.Sources = sources
	res, err := sc.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("run %s (%s): %v", id, lang, err)
	}
	return res
}

func TestTokenHubUsageRound2(t *testing.T) {
	quotaJSON := `{"total":1000,"used":320,"remaining":680,"models":[{"id":"gpt-4o","used":120}]}`
	zh := runBuiltinRound2(t, "token-hub-usage", "zh", map[string]string{"quota": quotaJSON}, Input{})
	if zh.Big != "680" || len(zh.Lines) < 3 || !strings.Contains(zh.Lines[0], "320") {
		t.Fatalf("unexpected zh render: %+v", zh)
	}
	if zh.MenuBar.Title != "TH 68%" || zh.MenuBar.Click != "menu" {
		t.Fatalf("unexpected menubar: %+v", zh.MenuBar)
	}
	en := runBuiltinRound2(t, "token-hub-usage", "en", map[string]string{"quota": quotaJSON}, Input{})
	if !strings.Contains(en.Lines[0], "Used") || !strings.Contains(en.Sub, "68% left") {
		t.Fatalf("en localization broken: %+v", en)
	}
	ja := runBuiltinRound2(t, "token-hub-usage", "ja", map[string]string{"quota": quotaJSON}, Input{})
	if !strings.Contains(ja.Lines[0], "使用済み") {
		t.Fatalf("ja localization broken: %+v", ja)
	}
	errRes := runBuiltinRound2(t, "token-hub-usage", "en", nil, Input{})
	if errRes.Big != "--" || errRes.MenuBar == nil || errRes.MenuBar.Title != "TH --" {
		t.Fatalf("empty branch menubar not surfaced: %+v", errRes.MenuBar)
	}
}

func TestWeatherRound2HonestErrorAndNullFill(t *testing.T) {
	errRes := runBuiltinRound2(t, "weather", "zh", map[string]string{"wx": `{"error":"timeout"}`}, Input{})
	if errRes.Big != "--" || errRes.Chart != nil || !strings.Contains(errRes.Sub, "timeout") {
		t.Fatalf("weather fabricated data on error: %+v", errRes)
	}
	okRes := runBuiltinRound2(t, "weather", "zh", map[string]string{
		"wx": `{"daily":{"time":["12-28","12-29","12-30"],"temperature_2m_max":[null,12,14],"temperature_2m_min":[null,2,4]}}`,
	}, Input{})
	if okRes.Big != "12°" || okRes.Chart == nil || okRes.Chart.Series[0].Points[0] != 12 {
		t.Fatalf("leading null not backfilled with first valid: %+v big=%v", okRes.Chart, okRes.Big)
	}
}

func TestFXRound2NoFakeUSDAndValidClick(t *testing.T) {
	errAll := map[string]string{"intraday": `{"error":"timeout"}`, "daily": `{"error":"timeout"}`, "basket": `{"error":"timeout"}`}
	res := runBuiltinRound2(t, "fx", "zh", errAll, Input{})
	if res.Big != "--" || res.Chart != nil || res.MenuBar == nil || strings.HasPrefix(res.MenuBar.Title, "USD 7") {
		t.Fatalf("fx USD still fabricates data: %+v", res)
	}
	if res.MenuBar == nil || res.MenuBar.Click != "menu" {
		t.Fatalf("fx error menubar click = %+v, want menu", res.MenuBar)
	}
	// area type is now a first-class widget type.
	if UnknownChartType("area") {
		t.Fatal("area must be a registered chart type")
	}
}

func TestGoldKVRound2FallbackAndClick(t *testing.T) {
	ctf := `{"data":{"todayPriceHK":0,"todayPriceTzjt":760}}`
	raw := map[string]string{
		"jd": `{"error":"timeout"}`, "jdms": `{"error":"timeout"}`, "stores": `{"error":"timeout"}`, "ctf": ctf,
	}
	res := runBuiltinRound2(t, "gold-kv", "zh", raw, Input{})
	if res.Big == "0.00" || res.Big == "--" {
		t.Fatalf("expected CTF bar fallback price, got big=%q", res.Big)
	}
	if res.MenuBar == nil || res.MenuBar.Click != "menu" {
		t.Fatalf("gold-kv click = %+v", res.MenuBar)
	}
}

func TestAQINeonRound2MissingAQIUsesPM(t *testing.T) {
	res := runBuiltinRound2(t, "aqi-neon", "zh", map[string]string{
		"air": `{"current":{"us_aqi":0,"pm2_5":60,"pm10":80}}`,
	}, Input{})
	if strings.Contains(res.Sub, "优") || !strings.Contains(res.Sub, "污染") {
		t.Fatalf("misleading AQI label for missing AQI with PM60: %q", res.Sub)
	}
	sc, err := CompileLang("aqi.js", mustBuiltinSource("aqi-neon"), "zh")
	if err != nil || len(sc.Meta.Dims) == 0 || sc.Meta.Dims[0].Key != "style" {
		t.Fatalf("aqi-neon style dim not declared: %+v err=%v", sc.Meta.Dims, err)
	}
}

func mustBuiltinSource(id string) string {
	for _, b := range Builtins() {
		if b.ID == id {
			return b.Source
		}
	}
	return ""
}

func TestWeightAndWorldClockRound2(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	nowMs := now.UnixMilli()
	day := int64(86400000)
	w := runBuiltinRound2(t, "weight", "zh", nil, Input{
		Now: now,
		Metrics: map[string][]Point{
			"weight": {{T: nowMs - 20*day, V: 70}, {T: nowMs - 2*day, V: 64}, {T: nowMs, V: 65}},
		},
	})
	if !strings.Contains(w.Sub, "+1.0 kg") {
		t.Fatalf("weight week delta should use 7d window (+1.0 kg), got %q", w.Sub)
	}

	summer := runBuiltinRound2(t, "world-clock", "zh", nil, Input{
		Now: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC),
	})
	if len(summer.Chart.Clock.Zones) != 5 {
		t.Fatalf("expected 5 zones: %+v", summer.Chart.Clock)
	}
	offs := summer.Chart.Clock.Zones
	if offs[2].Offset != 1 || offs[3].Offset != -4 || offs[4].Offset != -7 {
		t.Fatalf("summer DST offsets wrong: %+v", offs)
	}
	winter := runBuiltinRound2(t, "world-clock", "zh", nil, Input{
		Now: time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
	})
	offs = winter.Chart.Clock.Zones
	if offs[2].Offset != 0 || offs[3].Offset != -5 || offs[4].Offset != -8 {
		t.Fatalf("winter offsets wrong: %+v", offs)
	}
}
