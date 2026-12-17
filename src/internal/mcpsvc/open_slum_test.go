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
