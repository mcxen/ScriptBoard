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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const agyMockStatus = `{
  "data": {
    "latest_reset": {
      "id": "2129336314948681895",
      "announced_at": "2026-12-05T22:05:13Z",
      "kind": "unspecified",
      "models": ["gemini"],
      "plans": ["all"],
      "trigger": "none",
      "limit_change": null,
      "note": "Reset announced to celebrate reaching 5 million weekly active users.",
      "text": "Antigravity is growing quickly, just hit 5 million weekly active users! Resetting Gemini quota for everyone!",
      "source": {
        "type": "x_post",
        "author": "_mohansolo",
        "url": "https://x.com/_mohansolo/status/2129336314948681895"
      }
    },
    "scheduled_reset": null,
    "active_watch": null,
    "stats": {
      "total": 19,
      "last_reset_at": "2026-12-05T22:05:13Z",
      "days_since_last": 0.7,
      "avg_interval_days": 11,
      "median_interval_days": 6,
      "longest_gap_days": 44
    }
  },
  "meta": {
    "api_version": "v1",
    "generated_at": "2026-12-06T15:50:00Z"
  }
}`

const agyMockResets = `{
  "data": [
    {
      "id": "2129336314948681895",
      "announced_at": "2026-12-05T22:05:13Z",
      "kind": "unspecified",
      "models": ["gemini"],
      "plans": ["all"],
      "trigger": "none",
      "limit_change": null,
      "note": "Reset announced to celebrate reaching 5 million weekly active users.",
      "text": "Antigravity is growing quickly, just hit 5 million weekly active users! Resetting Gemini quota for everyone!",
      "source": { "type": "x_post", "author": "_mohansolo", "url": "https://x.com/_mohansolo/status/2129336314948681895" }
    },
    {
      "id": "2127648858826223888",
      "announced_at": "2026-12-01T06:19:52Z",
      "kind": "weekly",
      "models": ["gemini"],
      "plans": ["all"],
      "trigger": "product_release",
      "limit_change": null,
      "note": "Weekly quota reset alongside model selector cleanup.",
      "text": "Resetting Gemini quota on AGY for all users.",
      "source": { "type": "x_post", "author": "_mohansolo", "url": "https://x.com/_mohansolo/status/2127648858826223888" }
    },
    {
      "id": "2124000000000000001",
      "announced_at": "2026-11-22T18:10:00Z",
      "kind": "rate_limit",
      "models": ["gemini"],
      "plans": ["pro"],
      "trigger": "rate_limit_spike",
      "limit_change": "+20%",
      "note": "Emergency reset after elevated rate limit throttling.",
      "text": "We saw elevated rate limits earlier today and have reset quotas for Pro users.",
      "source": { "type": "x_post", "author": "_anshulr", "url": "https://x.com/_anshulr/status/2124000000000000001" }
    },
    {
      "id": "2119000000000000002",
      "announced_at": "2026-11-10T17:00:00Z",
      "kind": "weekly",
      "models": ["gemini"],
      "plans": ["all"],
      "trigger": "scheduled",
      "limit_change": null,
      "note": "Regular weekly Gemini quota refresh.",
      "text": "Weekly Gemini quota reset is live.",
      "source": { "type": "x_post", "author": "_mohansolo" }
    },
    {
      "id": "2111000000000000003",
      "announced_at": "2026-10-15T19:30:00Z",
      "kind": "rate_limit",
      "models": ["gemini"],
      "plans": ["all"],
      "trigger": "outage_recovery",
      "limit_change": null,
      "note": "Post-incident quota reset.",
      "text": "Apologies for the brief disruption — Gemini quotas have been reset.",
      "source": { "type": "x_post", "author": "_mohansolo" }
    }
  ],
  "pagination": {
    "has_more": false,
    "next_cursor": null
  },
  "meta": {
    "api_version": "v1",
    "generated_at": "2026-12-06T15:50:00Z"
  }
}`

func TestAgyResetsBarExample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "agy-resets.bar"))
	if err != nil {
		t.Fatalf("read agy-resets.bar: %v", err)
	}
	sp, snap0, warnings, err := bar.CheckRender(string(raw), "zh")
	if err != nil {
		t.Fatalf("CheckRender agy-resets.bar: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if snap0.Panel == nil {
		t.Fatal("expected non-nil initial panel")
	}

	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := agyMockStatus
			if strings.Contains(req.URL.Path, "/resets") {
				body = agyMockResets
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
	if snap.Panel == nil {
		t.Fatal("expected rendered panel after scheduled fetch")
	}

	audit := AuditSnapshot(snap, sp)
	if len(audit.Warnings) > 0 {
		t.Logf("audit warnings: %v", audit.Warnings)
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
	for _, want := range []string{"AgyResets", "累计 19 次", "平均 11 天", "最长 44 天", "26 周重置热力图", "近期重置公告"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in rendered texts, got: %s", want, joined)
		}
	}

	if outDir := os.Getenv("AGY_PREVIEW_DIR"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		_ = os.WriteFile(filepath.Join(outDir, "agy-resets-light.png"), lightRes.PNG, 0o644)
		_ = os.WriteFile(filepath.Join(outDir, "agy-resets-dark.png"), darkRes.PNG, 0o644)
	}
}

func TestAgyResetsJSExample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "agy-resets.js"))
	if err != nil {
		t.Fatalf("read agy-resets.js: %v", err)
	}
	sc, err := engine.CompileLang("agy-resets.js", string(raw), "zh")
	if err != nil {
		t.Fatalf("CompileLang: %v", err)
	}
	now := time.Date(2026, 12, 6, 16, 0, 0, 0, time.UTC)
	sources := map[string]json.RawMessage{
		"status": json.RawMessage(agyMockStatus),
		"resets": json.RawMessage(agyMockResets),
	}

	// View 0: 26-week contrib heatmap
	res0, err := sc.Run(context.Background(), engine.Input{
		Now:      now,
		TZOffset: 8 * 3600,
		Lang:     "zh",
		Sources:  sources,
	})
	if err != nil {
		t.Fatalf("Run view=0: %v", err)
	}
	if res0.Chart == nil || res0.Chart.Type != "contrib" || res0.Chart.Contrib == nil {
		t.Fatalf("expected contrib chart, got %+v", res0.Chart)
	}
	if len(res0.Chart.Contrib.Cells) != 26*7 {
		t.Fatalf("expected %d cells, got %d", 26*7, len(res0.Chart.Contrib.Cells))
	}
	if len(res0.Stats) != 3 {
		t.Fatalf("expected 3 stats, got %d", len(res0.Stats))
	}

	// View 1: table timeline in English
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
	if res1.Chart == nil || res1.Chart.Type != "table" || res1.Chart.Table == nil || len(res1.Chart.Table.Rows) != 5 {
		t.Fatalf("expected 5-row table chart, got %+v", res1.Chart)
	}

	// Offline/error fallback
	resErr, err := sc.Run(context.Background(), engine.Input{
		Now:     now,
		Lang:    "zh",
		Sources: map[string]json.RawMessage{"status": json.RawMessage(`{"error":"timeout"}`)},
	})
	if err != nil {
		t.Fatalf("Run error fallback: %v", err)
	}
	if resErr.Big != "--" {
		t.Fatalf("expected '--' on error, got %q", resErr.Big)
	}
}
