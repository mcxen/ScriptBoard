package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A home card draws its chart in the style chosen in the full view: choosing
// a style there changes the card too. Offline cache holds a real daily FX payload
// (USD offline never fabricates a sample curve).
func TestHomeCardFollowsChosenStyle(t *testing.T) {
	a := newTestApp(t, "fx")
	ts := make([]int64, 40)
	closes := make([]float64, 40)
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).Unix()
	for i := 0; i < 40; i++ {
		ts[i] = base + int64(i)*86400
		closes[i] = 7.05 + float64(i%7)*0.01
	}
	body := fmt.Sprintf(`{"chart":{"result":[{"meta":{"regularMarketPrice":7.12,"chartPreviousClose":7.08},"timestamp":%s,"indicators":{"quote":[{"close":%s}]}}]}}`,
		mustJSONStr(ts), mustJSONStr(closes))
	_ = a.cache.Put("https://query1.finance.yahoo.com/v8/finance/chart/USDCNY=X?range=3mo&interval=1d", []byte(body), time.Now())

	a.styles["fx"] = "bar"
	tt := ui.NewTester(func() {
		applySkin()
		a.home(false)
	}, 960, 640)
	settle(tt)
	requireText(t, tt, "USD / CNY · 近 7 天")
	savePNG(t, tt, "22-home-chosen-style")
}

func mustJSONStr(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
