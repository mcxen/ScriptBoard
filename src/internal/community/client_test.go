package community

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientListGetPublish(t *testing.T) {
	var widgets []Widget
	sources := map[string]string{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/market/index":
			_ = json.NewEncoder(w).Encode(IndexResponse{
				Version: 1,
				Repo:    "mcxen/ScriptBoard-Market",
				Widgets: widgets,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/market/publish":
			var req PublishRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			id := req.ID
			if id == "" {
				id = "demo-widget"
			}
			m := Widget{
				ID:          id,
				Kind:        req.Kind,
				Name:        req.Name,
				Version:     "1.0.0",
				Author:      req.Author,
				Category:    req.Category,
				Icon:        req.Icon,
				Description: req.Description,
				GitHubURL:   "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/" + id,
			}
			widgets = append([]Widget{m}, widgets...)
			sources[id] = req.Source
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(PublishResult{
				OK:        true,
				ID:        id,
				Mode:      "direct",
				Widget:    m,
				GitHubURL: m.GitHubURL,
				Message:   "已直接发布到开放社区仓库",
			})
		case r.Method == http.MethodGet && len(r.URL.Path) > len("/api/market/widgets/"):
			id := r.URL.Path[len("/api/market/widgets/"):]
			for _, item := range widgets {
				if item.ID == id {
					_ = json.NewEncoder(w).Encode(WidgetDetail{
						Manifest:  item,
						Source:    sources[id],
						GitHubURL: item.GitHubURL,
					})
					return
				}
			}
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cl := New(srv.URL)
	if !cl.Configured() || !cl.CanPublish() {
		t.Fatalf("expected configured publishable client")
	}

	ctx := context.Background()
	res, err := cl.Publish(ctx, PublishRequest{
		ID:          "demo-js",
		Kind:        "js",
		Name:        "Demo JS",
		Author:      "tester",
		Category:    "dev",
		Icon:        "code",
		Description: "test widget",
		Source:      "export function meta(){return {name:'Demo JS'};}\nexport function render(){return {title:'ok'};}",
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if !res.OK || res.ID != "demo-js" {
		t.Fatalf("unexpected publish result: %+v", res)
	}

	idx, err := cl.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(idx.Widgets) != 1 || idx.Widgets[0].ID != "demo-js" {
		t.Fatalf("unexpected index: %+v", idx)
	}

	detail, err := cl.Get(ctx, "demo-js")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.Manifest.Name != "Demo JS" || detail.Source == "" {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestGitHubRepoDetection(t *testing.T) {
	gateway := New(DefaultBaseURL)
	if repo, ok := gateway.readRepo(); !ok || repo != DefaultRepo || !gateway.CanPublish() {
		t.Fatal("official market reads must use GitHub without disabling publishing")
	}
	cl := New("https://github.com/mcxen/ScriptBoard-Market")
	if cl.CanPublish() {
		t.Fatalf("direct github repo url should be read-only")
	}
	repo, ok := cl.githubRepo()
	if !ok || repo != "mcxen/ScriptBoard-Market" {
		t.Fatalf("got repo=%q ok=%v", repo, ok)
	}
}

func TestClientGetParallelRawFetch(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond)
		switch r.URL.Path {
		case "/mcxen/ScriptBoard-Market/main/widgets/demo/manifest.json":
			_, _ = w.Write([]byte(`{"id":"demo","kind":"js","name":"Demo","version":"1.2.0","file":"widget.js"}`))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo/widget.js":
			_, _ = w.Write([]byte(`export function meta(){return {name:"Demo"};}`))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo/README.md":
			_, _ = w.Write([]byte(`# Demo`))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo/CHANGELOG.md":
			_, _ = w.Write([]byte(`## v1.2.0`))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo/mock.json":
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cl := New(DefaultBaseURL)
	cl.RawBaseURL = srv.URL

	start := time.Now()
	detail, err := cl.Get(context.Background(), "demo")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if detail.Manifest.Version != "1.2.0" || detail.Source == "" || detail.Readme != "# Demo" || detail.Changelog != "## v1.2.0" || len(detail.Mock) == 0 {
		t.Fatalf("incomplete detail: %+v", detail)
	}
	if elapsed >= 210*time.Millisecond {
		t.Fatalf("expected parallel Get (<210ms), took %v", elapsed)
	}

	hits.Store(0)
	detail2, err := cl.GetForInstall(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetForInstall: %v", err)
	}
	if detail2.Source == "" {
		t.Fatalf("GetForInstall missing source")
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("GetForInstall made %d HTTP requests, want 2", got)
	}
}

func TestClientListAndGetSBAWidgets(t *testing.T) {
	manifestJSON := `{
		"format": "scriptboard.package",
		"formatVersion": 1,
		"entry": "component.ir.json",
		"hostApi": {"min": 1},
		"id": "demo-bar",
		"kind": "bar",
		"name": "Demo SBA",
		"version": "1.1.0",
		"author": "ScriptBoard",
		"category": "life",
		"icon": "sun",
		"description": "Demo SBA widget",
		"file": "widget.bar",
		"presentation": {
			"windows": ["menuBar", "panel", "detail"],
			"primaryWindow": "panel",
			"detailLayout": "split"
		}
	}`
	irJSON := `{"irVersion":1,"provider":{"adapter":"bar","entry":"widget.bar"}}`
	barSrc := `<bar id="demo-bar" title="Demo SBA" version="1.1.0"><script><![CDATA[export default { render(){ return { panel: h("Text", {}, "ok") }; } };]]></script></bar>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mcxen/ScriptBoard-Market/main/index.json":
			_, _ = w.Write([]byte(`{"version":1,"repo":"mcxen/ScriptBoard-Market","widgets":[` + manifestJSON + `]}`))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo-bar/manifest.json":
			_, _ = w.Write([]byte(manifestJSON))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo-bar/component.ir.json":
			_, _ = w.Write([]byte(irJSON))
		case "/mcxen/ScriptBoard-Market/main/widgets/demo-bar/widget.bar":
			_, _ = w.Write([]byte(barSrc))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cl := New(DefaultBaseURL)
	cl.RawBaseURL = srv.URL

	idx, err := cl.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(idx.Widgets) != 1 || idx.Widgets[0].SBAListing == nil {
		t.Fatalf("expected SBA listing on index widget, got %+v", idx.Widgets)
	}
	if idx.Widgets[0].SBAListing.PrimaryWindow != "panel" || idx.Widgets[0].SBAListing.DetailLayout != "split" {
		t.Fatalf("unexpected SBAListing: %+v", idx.Widgets[0].SBAListing)
	}

	detail, err := cl.GetForInstall(context.Background(), "demo-bar")
	if err != nil {
		t.Fatalf("GetForInstall: %v", err)
	}
	if detail.SBA == nil || detail.Manifest.SBAListing == nil {
		t.Fatalf("expected populated detail.SBA and SBAListing, got %+v", detail)
	}
	raw, err := PackSBA(WidgetBundle{Detail: detail})
	if err != nil {
		t.Fatalf("PackSBA: %v", err)
	}
	opened, err := OpenComponentPackage(raw)
	if err != nil || opened.Detail.SBA == nil || opened.Detail.Manifest.ID != "demo-bar" {
		t.Fatalf("OpenComponentPackage: %v %+v", err, opened)
	}
}

func TestAppVersionCompatible(t *testing.T) {
	cases := []struct {
		cur, min string
		want     bool
	}{
		{"0.3.16", "", true},
		{"dev", "0.3.17-beta.2", true},
		{"", "0.3.17", true},
		{"0.3.16", "0.3.17-beta.2", false},
		{"v0.3.17-beta.1", "0.3.17-beta.2", false},
		{"0.3.17-beta.2", "0.3.17-beta.2", true},
		{"0.3.17-beta.3", "0.3.17-beta.2", true},
		{"0.3.17", "0.3.17-beta.2", true},
		{"0.4.0", "v0.3.17", true},
		{"0.3.17-beta.2", "0.3.17", false},
	}
	for _, tc := range cases {
		if got := AppVersionCompatible(tc.cur, tc.min); got != tc.want {
			t.Errorf("AppVersionCompatible(%q, %q) = %v, want %v", tc.cur, tc.min, got, tc.want)
		}
	}
}

// TestLiveMarket checks a live market gateway when SB_COMMUNITY_URL is set.
func TestLiveMarket(t *testing.T) {
	base := os.Getenv("SB_COMMUNITY_URL")
	if base == "" {
		t.Skip("set SB_COMMUNITY_URL to run against a live market gateway")
	}
	cl := New(base)
	idx, err := cl.List(context.Background())
	if err != nil {
		t.Fatalf("live list: %v", err)
	}
	t.Logf("live market %s has %d widgets", idx.Repo, len(idx.Widgets))
}
