package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestFXRealTimeIntradayBidirectionalAndMenubar(t *testing.T) {
	var src string
	for _, b := range Builtins() {
		if b.ID == "fx" {
			src = b.Source
			break
		}
	}
	if src == "" {
		t.Fatal("missing fx builtin")
	}
	s, err := Compile("fx.js", src)
	if err != nil {
		t.Fatalf("compile fx.js: %v", err)
	}
	if !s.Meta.Menubar || s.Meta.Live == nil || s.Meta.Live.Every != 30 {
		t.Fatalf("fx meta should declare menubar=true and live every=30s: %+v", s.Meta)
	}

	mustRaw := func(v any) json.RawMessage {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	yahooIntraday := map[string]any{
		"chart": map[string]any{
			"result": []any{
				map[string]any{
					"meta": map[string]any{
						"regularMarketPrice":   6.649,
						"chartPreviousClose":   6.6528,
						"regularMarketDayHigh": 6.661,
						"regularMarketDayLow":  6.642,
						"regularMarketTime":    1796214000,
					},
					"timestamp": []any{1796200000, 1796203600, 1796207200, 1796210800},
					"indicators": map[string]any{
						"quote": []any{
							map[string]any{"close": []any{6.652, 6.658, 6.645, 6.649}},
						},
					},
				},
			},
		},
	}
	basketCNY := map[string]any{
		"base_code": "CNY",
		"rates": map[string]any{
			"USD": 0.1504,
			"EUR": 0.1382,
			"HKD": 1.1767,
			"JPY": 24.27,
			"GBP": 0.1152,
			"SGD": 0.1943,
		},
	}

	// 1. Live intraday USD -> CNY with area curve + dashed prev-close baseline + menubar + actions.
	res, err := s.Run(context.Background(), Input{
		Lang:     "zh",
		TZOffset: 8 * 3600,
		Vars:     map[string]string{"base": "USD"},
		View:     map[string]float64{"range": 1, "dir": 0},
		Sources: map[string]json.RawMessage{
			"intraday": mustRaw(yahooIntraday),
			"basket":   mustRaw(basketCNY),
		},
	})
	if err != nil {
		t.Fatalf("run fx intraday: %v", err)
	}
	if res.Big != "6.6490" {
		t.Errorf("big = %q, want 6.6490", res.Big)
	}
	if res.Chart == nil || res.Chart.Type != "area" || len(res.Chart.Series) != 2 || !res.Chart.Series[1].Dashed {
		t.Fatalf("expected area chart with dashed baseline, got %+v", res.Chart)
	}
	if res.MenuBar == nil || res.MenuBar.Title != "USD 6.649" || res.MenuBar.RefreshSec != 30 {
		t.Errorf("menubar = %+v", res.MenuBar)
	}
	if len(res.Menu) < 6 {
		t.Errorf("expected basket items in menu, got %+v", res.Menu)
	}
	if len(res.Actions) < 5 {
		t.Errorf("expected quick currency switch actions, got %+v", res.Actions)
	}

	// 2. Reverse direction: CNY -> USD.
	rev, err := s.Run(context.Background(), Input{
		Lang:     "en",
		TZOffset: 0,
		Vars:     map[string]string{"base": "USD"},
		View:     map[string]float64{"range": 1, "dir": 1},
		Sources: map[string]json.RawMessage{
			"intraday": mustRaw(yahooIntraday),
		},
	})
	if err != nil {
		t.Fatalf("run fx reverse: %v", err)
	}
	if !strings.HasPrefix(rev.Title, "CNY / USD") || !strings.HasPrefix(rev.Big, "0.150") {
		t.Errorf("reverse title=%q big=%q", rev.Title, rev.Big)
	}

	// 3. Multi-day Frankfurter fallback with JPY 100-unit conversion hint.
	frankfurterJPY := map[string]any{
		"rates": map[string]any{
			"2026-11-28": map[string]any{"CNY": 0.0410},
			"2026-11-29": map[string]any{"CNY": 0.0413},
			"2026-11-30": map[string]any{"CNY": 0.0412},
		},
	}
	jpy, err := s.Run(context.Background(), Input{
		Lang: "zh",
		Vars: map[string]string{"base": "JPY"},
		View: map[string]float64{"range": 30, "dir": 0},
		Sources: map[string]json.RawMessage{
			"daily": mustRaw(frankfurterJPY),
		},
	})
	if err != nil {
		t.Fatalf("run fx jpy: %v", err)
	}
	if jpy.Chart == nil || len(jpy.Chart.Series[0].Points) != 3 {
		t.Fatalf("jpy chart = %+v", jpy.Chart)
	}
	found100JPY := false
	for _, st := range jpy.Stats {
		if strings.Contains(st.Value, "100 JPY = 4.12 CNY") {
			found100JPY = true
		}
	}
	if !found100JPY {
		t.Errorf("expected 100 JPY conversion stat, got %+v", jpy.Stats)
	}
}
