package barui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
)

const magpieMockHello = `{"name":"magpie","version":"0.1.5885"}`

const magpieMockQuotas = `{
  "object": "list",
  "data": [
    {
      "provider": "codex",
      "name": "ChatGPT",
      "kind": "subscription",
      "plan": "team",
      "user": "team-acct@example.com",
      "last": true,
      "lastServedAt": "2026-12-14T07:20:00Z",
      "until": "2027-01-10T03:55:01Z",
      "readAt": "2026-12-14T15:21:58+08:00",
      "pin": "codex/a519df92",
      "windows": [
        {
          "name": "5 hours",
          "used": 77,
          "remaining": 23,
          "resetsAt": "2026-12-14T19:30:38+08:00",
          "holds": {
            "tokens": 416709,
            "cost": 17.27,
            "priced": true,
            "used": 77,
            "routed": { "calls": 156, "tokens": 320866, "cacheRead": 21820928, "cost": 13.29 },
            "since": "2026-12-14T14:30:38+08:00"
          }
        },
        {
          "name": "7 days",
          "used": 12,
          "remaining": 88,
          "resetsAt": "2026-12-21T14:30:38+08:00"
        }
      ]
    },
    {
      "provider": "workbuddy",
      "name": "WorkBuddy",
      "kind": "subscription",
      "plan": "Enterprise",
      "user": "ent-user-01",
      "readAt": "2026-12-14T15:21:34+08:00",
      "pin": "workbuddy/c4cf2124",
      "windows": [
        {
          "name": "Credits",
          "used": 12.76,
          "remaining": 87.24,
          "resetsAt": "2026-12-31T16:00:00Z",
          "display": "255.2 / 2000",
          "amount": 255.2,
          "limit": 2000,
          "unit": "credits"
        }
      ]
    },
    {
      "provider": "workbuddy",
      "name": "WorkBuddy",
      "kind": "subscription",
      "plan": "Free plan",
      "user": "184****4702",
      "readAt": "2026-12-14T15:21:34+08:00",
      "pin": "workbuddy/45ef0c47",
      "windows": [
        { "name": "Credits", "used": 0, "remaining": 100, "resetsAt": "2026-12-31T15:59:59Z", "display": "0 / 500", "limit": 500, "unit": "credits", "aside": true },
        { "name": "Extra credits", "used": 19.63, "remaining": 80.37, "display": "588.8 / 3000", "limit": 3000, "unit": "credits", "runsOutAt": "2026-12-19T16:00:21Z", "aside": true },
        { "name": "Total credits", "used": 16.82, "remaining": 83.18, "resetsAt": "2026-12-31T15:59:59Z", "display": "588.8 / 3500", "limit": 3500, "unit": "credits", "runsOutAt": "2026-12-19T16:00:21Z", "outlasts": 1400, "holdsWhy": "credits" }
      ]
    },
    {
      "provider": "deepseek",
      "name": "DeepSeek",
      "kind": "balance",
      "user": "ds-main",
      "balance": "$12.40",
      "balanceSplit": [
        { "label": "Topped up", "amount": "$10.00" },
        { "label": "Granted", "amount": "$2.40" }
      ],
      "readAt": "2026-12-14T15:20:00+08:00",
      "windows": []
    }
  ]
}`

const magpieMockConcurrency = `{"active":[{"id":386,"agent":"codex","model":"codex/gpt-6.3-astra","provider":"codex","ms":4200,"phase":"upstream"}],"requests":1,"tools":0,"waiting":0}`

const magpieMockUsage = `{"period":"30d","calls":6296,"errors":12,"input":25632307,"output":2968792,"cost":144.78,"credits":2269.7}`

const magpieMockHistory = `{
  "object": "list",
  "data": [
    {
      "provider": "codex",
      "user": "team-acct@example.com",
      "lines": [
        {
          "name": "5 hours",
          "points": [
            {"at": "2026-12-14T06:30:00Z", "left": 100},
            {"at": "2026-12-14T06:45:00Z", "left": 89},
            {"at": "2026-12-14T07:00:00Z", "left": 68},
            {"at": "2026-12-14T07:15:00Z", "left": 45},
            {"at": "2026-12-14T07:22:00Z", "left": 23}
          ]
        }
      ]
    }
  ]
}`

func TestMagpieQuotasBarExample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "magpie-quotas.bar"))
	if err != nil {
		t.Fatalf("read magpie-quotas.bar: %v", err)
	}
	sp, snap0, warnings, err := bar.CheckRender(string(raw), "zh")
	if err != nil {
		t.Fatalf("CheckRender magpie-quotas.bar: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if snap0.Panel == nil {
		t.Fatal("expected non-nil initial panel")
	}

	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := magpieMockQuotas
			switch {
			case strings.Contains(req.URL.Path, "/api/hello"):
				body = magpieMockHello
			case strings.Contains(req.URL.Path, "/v1/magpie/concurrency"):
				body = magpieMockConcurrency
			case strings.Contains(req.URL.Path, "/v1/magpie/usage"):
				body = magpieMockUsage
			case strings.Contains(req.URL.Path, "/v1/magpie/quotas/history"):
				body = magpieMockHistory
			}
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(body)),
				Request:    req,
			}, nil
		}),
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		Client:  mockClient,
		DataDir: t.TempDir(),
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
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("unexpected runtime error: %s", snap.Error)
	}
	if snap.Panel == nil || snap.Detail == nil {
		t.Fatalf("expected non-nil Panel and Detail after fetch")
	}

	audit := AuditSnapshot(snap, sp)
	if !audit.OK || len(audit.Warnings) > 0 {
		t.Fatalf("expected zero audit warnings, got: %+v", audit.Warnings)
	}

	lightRes, err := RenderPreview(snap, PreviewOptions{
		Dark:     false,
		Vibrancy: true,
		Material: "glass",
		Scale:    2,
	})
	if err != nil {
		t.Fatalf("RenderPreview light: %v", err)
	}
	darkRes, err := RenderPreview(snap, PreviewOptions{
		Dark:     true,
		Vibrancy: true,
		Material: "glass",
		Scale:    2,
	})
	if err != nil {
		t.Fatalf("RenderPreview dark: %v", err)
	}

	joined := strings.Join(lightRes.Texts, " ")
	for _, want := range []string{"Magpie", "ChatGPT", "WorkBuddy", "DeepSeek", "23", "1 请求中"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in rendered texts, got: %s", want, joined)
		}
	}

	// Test drill-down into first account detail view.
	firstRowAction := findFirstClickableRow(snap.Panel)
	if firstRowAction == "" {
		t.Fatal("expected clickable provider row on overview")
	}
	detailSnap, ok := inst.InvokeActionSync(firstRowAction, 3*time.Second)
	if !ok {
		t.Fatal("InvokeActionSync detail timed out")
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("WaitIdle after drill-down timed out")
	}
	detailSnap = inst.Snapshot()
	detailAudit := AuditSnapshot(detailSnap, sp)
	if !detailAudit.OK || len(detailAudit.Warnings) > 0 {
		t.Fatalf("expected zero audit warnings on detail view, got: %+v", detailAudit.Warnings)
	}
	detailRes, err := RenderPreview(detailSnap, PreviewOptions{
		Dark:     false,
		Vibrancy: true,
		Material: "glass",
		Scale:    2,
	})
	if err != nil {
		t.Fatalf("RenderPreview detail: %v", err)
	}
	if !strings.Contains(strings.Join(detailRes.Texts, " "), "返回") {
		t.Fatalf("expected Back button on detail view, got: %v", detailRes.Texts)
	}

	if outDir := os.Getenv("MAGPIE_PREVIEW_DIR"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		_ = os.WriteFile(filepath.Join(outDir, "magpie-quotas-light.png"), lightRes.PNG, 0o644)
		_ = os.WriteFile(filepath.Join(outDir, "magpie-quotas-dark.png"), darkRes.PNG, 0o644)
		_ = os.WriteFile(filepath.Join(outDir, "magpie-quotas-detail.png"), detailRes.PNG, 0o644)
	}
}

func findFirstClickableRow(n *bar.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == "Column" && n.OnClickID != "" && n.Props != nil {
		if _, ok := n.Props["key"]; ok {
			return n.OnClickID
		}
	}
	for _, ch := range n.Children {
		if id := findFirstClickableRow(ch); id != "" {
			return id
		}
	}
	return ""
}

func TestMagpieQuotasJSExample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "magpie-quotas.js"))
	if err != nil {
		t.Fatalf("read magpie-quotas.js: %v", err)
	}
	sc, err := engine.CompileLang("magpie-quotas.js", string(raw), "zh")
	if err != nil {
		t.Fatalf("CompileLang: %v", err)
	}
	now := time.Date(2026, 12, 14, 7, 25, 0, 0, time.UTC)
	sources := map[string]json.RawMessage{
		"quotas":      json.RawMessage(magpieMockQuotas),
		"hello":       json.RawMessage(magpieMockHello),
		"usage":       json.RawMessage(magpieMockUsage),
		"concurrency": json.RawMessage(magpieMockConcurrency),
	}

	// View 0: Progress bars
	res0, err := sc.Run(context.Background(), engine.Input{
		Now:      now,
		TZOffset: 8 * 3600,
		Lang:     "zh",
		Sources:  sources,
	})
	if err != nil {
		t.Fatalf("Run view=0: %v", err)
	}
	if res0.ProgressBar == nil || len(res0.ProgressBar.Items) == 0 {
		t.Fatalf("expected progressBar items, got %+v", res0.ProgressBar)
	}
	if res0.Big != "23%" {
		t.Fatalf("expected Big '23%%', got %q", res0.Big)
	}

	// View 1: Table in English
	res1, err := sc.Run(context.Background(), engine.Input{
		Now:      now,
		TZOffset: 0,
		Lang:     "en",
		View:     map[string]float64{"view": 1},
		Sources:  sources,
	})
	if err != nil {
		t.Fatalf("Run view=1: %v", err)
	}
	if res1.Chart == nil || res1.Chart.Type != "table" || res1.Chart.Table == nil || len(res1.Chart.Table.Rows) < 4 {
		t.Fatalf("expected table chart with >=4 rows, got %+v", res1.Chart)
	}

	// View 2: Gateway KV
	res2, err := sc.Run(context.Background(), engine.Input{
		Now:      now,
		TZOffset: 8 * 3600,
		Lang:     "zh",
		View:     map[string]float64{"view": 2},
		Sources:  sources,
	})
	if err != nil {
		t.Fatalf("Run view=2: %v", err)
	}
	if res2.Chart == nil || res2.Chart.Type != "kv" || len(res2.Chart.KV) < 5 {
		t.Fatalf("expected kv chart with >=5 items, got %+v", res2.Chart)
	}

	// Offline/error fallback
	resErr, err := sc.Run(context.Background(), engine.Input{
		Now:     now,
		Lang:    "zh",
		Sources: map[string]json.RawMessage{"quotas": json.RawMessage(`{"error":"connection refused"}`)},
	})
	if err != nil {
		t.Fatalf("Run error fallback: %v", err)
	}
	if resErr.Big != "--" {
		t.Fatalf("expected '--' on error, got %q", resErr.Big)
	}
}

func TestMagpieQuotasLiveRemote(t *testing.T) {
	liveURL := strings.TrimSpace(os.Getenv("MAGPIE_LIVE_URL"))
	if liveURL == "" {
		t.Skip("set MAGPIE_LIVE_URL to run live Magpie integration test")
	}
	liveKey := strings.TrimSpace(os.Getenv("MAGPIE_LIVE_KEY"))
	origin := strings.TrimSuffix(liveURL, "/")
	if strings.HasSuffix(strings.ToLower(origin), "/v1") {
		origin = strings.TrimSuffix(origin[:len(origin)-3], "/")
	}

	// 1. Test .bar component directly against live remote endpoint (no permission patching needed!)
	rawBar, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "magpie-quotas.bar"))
	if err != nil {
		t.Fatalf("read magpie-quotas.bar: %v", err)
	}
	sp, _, warnings, err := bar.CheckRender(string(rawBar), "zh")
	if err != nil {
		t.Fatalf("CheckRender live: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	inst, err := bar.NewInstance(sp, bar.Options{
		Client:  &http.Client{Timeout: 12 * time.Second},
		DataDir: t.TempDir(),
		Lang:    "zh",
		Theme:   "light",
		Inputs: map[string]string{
			"baseUrl": liveURL,
			"apiKey":  liveKey,
		},
	})
	if err != nil {
		t.Fatalf("NewInstance live: %v", err)
	}
	defer inst.Close()
	if !inst.WaitIdle(15 * time.Second) {
		t.Fatal("WaitIdle live timed out")
	}
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("live .bar error: %s", snap.Error)
	}
	audit := AuditSnapshot(snap, sp)
	if !audit.OK || len(audit.Warnings) > 0 {
		t.Fatalf("live audit warnings: %+v", audit.Warnings)
	}
	lightRes, err := RenderPreview(snap, PreviewOptions{Dark: false, Vibrancy: true, Material: "glass", Scale: 2})
	if err != nil {
		t.Fatalf("RenderPreview live light: %v", err)
	}
	darkRes, err := RenderPreview(snap, PreviewOptions{Dark: true, Vibrancy: true, Material: "glass", Scale: 2})
	if err != nil {
		t.Fatalf("RenderPreview live dark: %v", err)
	}
	t.Logf("live .bar texts: %v", lightRes.Texts)

	if outDir := os.Getenv("MAGPIE_PREVIEW_DIR"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		_ = os.WriteFile(filepath.Join(outDir, "magpie-live-light.png"), lightRes.PNG, 0o644)
		_ = os.WriteFile(filepath.Join(outDir, "magpie-live-dark.png"), darkRes.PNG, 0o644)
	}

	// 2. Test .js script against live endpoint via engine
	rawJS, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "magpie-quotas.js"))
	if err != nil {
		t.Fatalf("read magpie-quotas.js: %v", err)
	}
	sc, err := engine.CompileLang("magpie-quotas.js", string(rawJS), "zh")
	if err != nil {
		t.Fatalf("CompileLang live: %v", err)
	}
	now := time.Now()
	vars := map[string]string{"gateway": liveURL, "apiKey": liveKey}
	reqs := make(map[string]engine.Request, len(sc.Meta.Sources))
	for k, src := range sc.Meta.Sources {
		reqs[k] = src.Request(now, vars)
	}
	fetched, _ := engine.FetchRequests(context.Background(), &http.Client{Timeout: 12 * time.Second}, reqs, now, engine.FetchOptions{})
	res, err := sc.Run(context.Background(), engine.Input{
		Now:      now,
		TZOffset: 8 * 3600,
		Lang:     "zh",
		Vars:     vars,
		Sources:  fetched,
	})
	if err != nil {
		t.Fatalf("live .js Run: %v", err)
	}
	if res.Big == "" || res.Big == "--" {
		t.Fatalf("expected live Big value from %s, got %+v", origin, res)
	}
	t.Logf("live .js result: big=%q sub=%q stats=%v", res.Big, res.Sub, res.Stats)
}
