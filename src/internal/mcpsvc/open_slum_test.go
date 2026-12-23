package mcpsvc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenSlumBar(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "open-slum.bar"))
	if err != nil {
		t.Fatal(err)
	}
	server := Server{DataDir: t.TempDir()}
	now := time.Now().UTC().Truncate(time.Second)
	page := func(stamp time.Time, status string) string {
		return fmt.Sprintf(`<div class="site-card-header">
<a href="alpha.html" class="site-card-title">Alpha&#39;s Archive</a><span class="status-badge degraded">DEGRADED</span></div>
<div class="site-mini-summary"><span>3 domains</span></div>
<li class="domain-item-dense"><a class="domain-link">one.test</a><div class="mini-timeline-inline"><span class="up"></span></div><a class="status-badge compact up">%s</a></li>
<li class="domain-item-dense"><a class="domain-link">two.test</a><a class="status-badge compact protected">PROTECTED</a></li>
<li class="domain-item-dense"><a class="domain-link">three.test</a><a class="status-badge compact collecting">COLLECTING</a></li>
<div class="site-card-header"><a class="site-card-title" href="other.html">Other</a><span class="status-badge down">DOWN</span></div>
<span>1 domain</span><li class="domain-item-dense"><a class="domain-link">four.test</a><a class="status-badge compact down">DOWN</a></li>
<p>Generated at %s | Test</p>`, status, stamp.Format("2006-01-02T15:04:05.000000+00:00"))
	}
	type result struct {
		Tray          struct{ Title string }
		Notifications []struct{ Body string }
		Storage       map[string]string
		PanelTexts    []string
		Requests      []struct{ URL string }
		Error         string
	}
	run := func(body string, storage map[string]string, steps ...map[string]string) result {
		t.Helper()
		args := map[string]any{
			"source":  string(source),
			"lang":    "en",
			"inputs":  map[string]any{"groups": "Alpha's Archive", "alerts": true},
			"storage": storage,
		}
		if body != "" {
			args["mockFetch"] = map[string]any{"https://open-slum.org/": map[string]any{"body": body}}
		}
		if len(steps) > 0 {
			args["steps"] = steps
		}
		out, failed := callMCPTool(t, server, "bar_run", args)
		var got result
		if failed || json.Unmarshal([]byte(out), &got) != nil || got.Error != "" {
			t.Fatalf("bar_run failed: %s", out)
		}
		if body != "" && (len(got.Requests) != 1 || got.Requests[0].URL != "https://open-slum.org/") {
			t.Fatalf("unexpected requests: %v", got.Requests)
		}
		return got
	}
	initial := run(page(now.Add(-2*time.Minute), "UP"), nil, map[string]string{"key": "alpha"})
	if initial.Tray.Title != "2/3" || len(initial.Notifications) != 0 || !strings.Contains(strings.Join(initial.PanelTexts, " "), "two.test Protected") {
		t.Fatalf("initial view: %+v", initial)
	}
	down := run(page(now.Add(-time.Minute), "TIMEOUT"), initial.Storage)
	if down.Tray.Title != "1/3" || len(down.Notifications) != 1 || !strings.Contains(down.Notifications[0].Body, "one.test") {
		t.Fatalf("incident: %+v", down)
	}
	for _, body := range []string{"", "<html>Unavailable</html>", strings.Replace(page(now, "UP"), "3 domains", "4 domains", 1), page(now.Add(-time.Hour), "UP")} {
		got := run(body, down.Storage)
		if got.Tray.Title != "--" || len(got.Notifications) != 0 || got.Storage["slum-v1"] != down.Storage["slum-v1"] || !strings.Contains(strings.Join(got.PanelTexts, " "), "Stale") {
			t.Fatalf("stale data: %+v", got)
		}
	}
	recovered := run(page(now, "PROTECTED"), down.Storage)
	if len(recovered.Notifications) != 1 || !strings.Contains(recovered.Notifications[0].Body, "Recovered") {
		t.Fatalf("recovery: %+v", recovered)
	}
	if repeated := run(page(now, "PROTECTED"), recovered.Storage); len(repeated.Notifications) != 0 {
		t.Fatalf("duplicate notifications: %v", repeated.Notifications)
	}
}

func TestOpenSlumBarDataFabricAndMCPExpose(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "open-slum.bar"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	changed := 0
	server := Server{
		DataDir:  dir,
		OnChange: func() { changed++ },
	}
	now := time.Now().UTC().Truncate(time.Second)
	htmlPage := fmt.Sprintf(`<div class="site-card-header">
<a href="alpha.html" class="site-card-title">Alpha&#39;s Archive</a><span class="status-badge degraded">DEGRADED</span></div>
<div class="site-mini-summary"><span>3 domains</span></div>
<li class="domain-item-dense"><a class="domain-link">one.test</a><div class="mini-timeline-inline"><span class="up"></span></div><a class="status-badge compact up">UP</a></li>
<li class="domain-item-dense"><a class="domain-link">two.test</a><a class="status-badge compact protected">PROTECTED</a></li>
<li class="domain-item-dense"><a class="domain-link">three.test</a><a class="status-badge compact down">DOWN</a></li>
<div class="site-card-header"><a class="site-card-title" href="other.html">Other</a><span class="status-badge down">DOWN</span></div>
<span>1 domain</span><li class="domain-item-dense"><a class="domain-link">four.test</a><a class="status-badge compact down">DOWN</a></li>
<p>Generated at %s | Test</p>`, now.Format("2006-01-02T15:04:05.000000+00:00"))

	// 1. bar_check automatically inspects data() and reports SB Data Fabric readiness.
	chkOut, chkErr := callMCPTool(t, server, "bar_check", map[string]any{
		"source": string(source),
		"lang":   "en",
	})
	if chkErr {
		t.Fatalf("bar_check failed: %s", chkOut)
	}
	if !strings.Contains(chkOut, `"open-slum.snapshot.v1"`) || !strings.Contains(chkOut, `"open-slum.issues.v1"`) {
		t.Fatalf("bar_check missing dataFabric refs: %s", chkOut)
	}

	// 2. fabric_check dry-runs snapshot with mockFetch against https://open-slum.org/.
	snapOut, snapErr := callMCPTool(t, server, "fabric_check", map[string]any{
		"source":        string(source),
		"testOperation": "snapshot",
		"mockFetch": map[string]any{
			"https://open-slum.org/": map[string]any{
				"status":      200,
				"contentType": "text/html",
				"body":        htmlPage,
			},
		},
	})
	if snapErr {
		t.Fatalf("fabric_check snapshot failed: %s", snapOut)
	}
	var snapResp struct {
		OK         bool `json:"ok"`
		TestResult struct {
			OK   bool           `json:"ok"`
			Data map[string]any `json:"data"`
		} `json:"testResult"`
	}
	if err := json.Unmarshal([]byte(snapOut), &snapResp); err != nil || !snapResp.OK || !snapResp.TestResult.OK {
		t.Fatalf("unexpected fabric_check snapshot response: %s", snapOut)
	}
	if snapResp.TestResult.Data["totalDomains"] != float64(4) || snapResp.TestResult.Data["issueCount"] != float64(2) {
		t.Fatalf("unexpected snapshot metrics: %+v", snapResp.TestResult.Data)
	}

	// 3. fabric_check dry-runs pure transform issues() on the normalized snapshot.
	issOut, issErr := callMCPTool(t, server, "fabric_check", map[string]any{
		"source":        string(source),
		"testOperation": "issues",
		"input":         snapResp.TestResult.Data,
	})
	if issErr {
		t.Fatalf("fabric_check issues failed: %s", issOut)
	}
	if !strings.Contains(issOut, `"three.test"`) || !strings.Contains(issOut, `"four.test"`) || !strings.Contains(issOut, `"issueCount": 2`) {
		t.Fatalf("unexpected issues output: %s", issOut)
	}

	// 4. Save open-slum.bar via bar_save, then one-step Data-Fabric-ify via fabric_component_expose.
	if out, failed := callMCPTool(t, server, "bar_save", map[string]any{
		"source": string(source),
	}); failed {
		t.Fatalf("bar_save failed: %s", out)
	}
	expOut, expFailed := callMCPTool(t, server, "fabric_component_expose", map[string]any{
		"component":      "open-slum",
		"operation":      "snapshot",
		"transform":      "issues",
		"cache":          "10m",
		"protocol":       "http-json",
		"prefix":         "/v1/endpoints/open-slum-issues",
		"network":        "lan",
		"auth":           "none",
		"mode":           "poll-sse",
		"pollIntervalMs": 5000,
		"dedupe":         true,
		"rawData":        true,
		"enableGateway":  true,
	})
	if expFailed {
		t.Fatalf("fabric_component_expose failed: %s", expOut)
	}
	for _, want := range []string{
		`"exposed": true`,
		`"pipeline": "open-slum-snapshot"`,
		`"/v1/endpoints/open-slum-issues"`,
		`"network": "lan"`,
		`"auth": "none"`,
		`"gatewayEnabled": true`,
	} {
		if !strings.Contains(expOut, want) {
			t.Fatalf("fabric_component_expose output missing %q:\n%s", want, expOut)
		}
	}
	if changed < 2 {
		t.Fatalf("expected OnChange to fire on bar_save + fabric_component_expose, got %d", changed)
	}

	// Verify generated pipeline exists and can be queried via pipeline_get.
	pipeOut, pipeErr := callMCPTool(t, server, "pipeline_get", map[string]any{"id": "open-slum-snapshot"})
	if pipeErr || !strings.Contains(pipeOut, "open-slum.snapshot") || !strings.Contains(pipeOut, "open-slum.issues") {
		t.Fatalf("generated pipeline invalid: err=%v out=%s", pipeErr, pipeOut)
	}
}
