package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func runBuiltinWithViewJS(t *testing.T, id, lang, viewJS string, in Input) Result {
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
	marker := "export function render(ctx) {"
	if !strings.Contains(src, marker) {
		t.Fatalf("render marker missing in %s", id)
	}
	src = strings.Replace(src, marker, marker+"\n"+viewJS, 1)
	sc, err := CompileLang(id+".js", src, lang)
	if err != nil {
		t.Fatalf("compile %s: %v", id, err)
	}
	in.Lang = lang
	if in.Now.IsZero() {
		in.Now = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	}
	res, err := sc.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("run %s: %v", id, err)
	}
	return res
}

func TestIPDashboardRound3CategoryAndGroupDim(t *testing.T) {
	np := map[string]any{
		"hero": map[string]any{"ip": "1.2.3.4"},
		"splits": []map[string]any{
			{"type": "international", "category": "static", "name": "节点甲", "status": "ok", "latencyMs": 10},
			{"type": "international", "category": "dev", "name": "节点乙", "status": "ok", "latencyMs": 12},
			{"type": "international", "category": "ai", "name": "节点丙", "status": "ok", "latencyMs": 15},
			{"type": "domestic", "category": "social", "name": "国内节点", "status": "ok", "latencyMs": 5},
		},
	}
	zh := runBuiltinWithViewJS(t, "ip-dashboard", "zh", `ctx.view.group = "2";`, Input{NetProbe: np})
	b, _ := json.Marshal(zh)
	s := string(b)
	if strings.Contains(s, "Static") || strings.Contains(s, "Dev") {
		t.Fatalf("zh category labels leaked English: %s", s[:600])
	}
	if !strings.Contains(s, "静态") || !strings.Contains(s, "开发") {
		t.Fatalf("zh category labels missing: %s", s[:600])
	}
	if strings.Contains(s, "国内节点") {
		t.Fatalf("string group=2 did not filter domestic rows")
	}
	ja := runBuiltinRound2(t, "ip-dashboard", "ja", nil, Input{View: map[string]float64{"group": 0}, NetProbe: np})
	jb, _ := json.Marshal(ja)
	if !strings.Contains(string(jb), "静的") {
		t.Fatalf("ja static label missing: %s", string(jb)[:500])
	}
}

func TestGoldkRound3StringPeriodDoesNotBreakRender(t *testing.T) {
	res := runBuiltinWithViewJS(t, "goldk", "zh", `ctx.view.period = "3600"; ctx.view.range = "7";`, Input{
		Metrics: map[string][]Point{"gold": {{T: 1798440000000 - 60000, V: 450}, {T: 1798440000000, V: 452.5}}},
	})
	if res.Big != "452.50" || res.Chart == nil || res.Chart.Type != "candle" || res.Chart.Period != 3600 {
		t.Fatalf("goldk string period failed: big=%q chart=%+v", res.Big, res.Chart)
	}
}

func TestBTCRound3StringLiveRange(t *testing.T) {
	res := runBuiltinWithViewJS(t, "btc", "zh", `ctx.view.range = "0";`, Input{
		Sources: map[string]json.RawMessage{
			"ticker": json.RawMessage(`{"lastPrice":"65000.50"}`),
			"klines": json.RawMessage(`{"data":[]}`),
		},
	})
	if res.Big != "65000.50" {
		t.Fatalf("unexpected btc big: %q", res.Big)
	}
	if res.Chart != nil && res.Chart.Type == "candle" {
		t.Fatalf("string range=0 fell back to daily candles instead of live line: %+v", res.Chart)
	}
}
