package community

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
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
