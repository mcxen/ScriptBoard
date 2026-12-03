package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

func newMockMarketServer(t *testing.T) *httptest.Server {
	t.Helper()
	jsSrc := `export function meta() { return { name: "社区金价", icon: "coins", sources: {} }; }
export function render(ctx) { return { title: "社区金价", big: "¥1508", sub: "实时参考", lines: [], chart: null }; }`
	barSrc := `<bar protocol-version="0" version="1.0.0" id="comm-ping-demo" title="社区 Ping" category="network" icon="activity" description="轻量延迟检测" refresh="30s">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "18ms", icon: "lucide:activity" },
          panel: h("Column", { padding: 12, gap: 6 }, [h("Text", {}, "18ms")])
        };
      }
    };
  ]]></script>
</bar>`

	widgets := []community.Widget{
		{
			ID:          "comm-gold",
			Kind:        "js",
			Name:        "社区金价",
			Version:     "1.0.0",
			Author:      "ScriptBoard 官方",
			Category:    "finance",
			Icon:        "coins",
			Description: "实时金价走势与参考卡片",
			Permissions: []string{"network"},
			GitHubURL:   "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/comm-gold",
		},
		{
			ID:          "comm-ping-demo",
			Kind:        "bar",
			Name:        "社区 Ping",
			Version:     "1.0.0",
			Author:      "网络极客",
			Category:    "network",
			Icon:        "activity",
			Description: "状态栏实时延迟监控",
			Permissions: []string{"network", "shell"},
			GitHubURL:   "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/comm-ping-demo",
		},
	}
	sources := map[string]string{
		"comm-gold":      jsSrc,
		"comm-ping-demo": barSrc,
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/market/index":
			_ = json.NewEncoder(w).Encode(community.IndexResponse{
				Version: 1,
				Repo:    "mcxen/ScriptBoard-Market",
				Widgets: widgets,
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/market/widgets/"):
			id := strings.TrimPrefix(r.URL.Path, "/api/market/widgets/")
			for _, item := range widgets {
				if item.ID == id {
					_ = json.NewEncoder(w).Encode(community.WidgetDetail{
						Manifest:  item,
						Source:    sources[id],
						GitHubURL: item.GitHubURL,
					})
					return
				}
			}
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/api/market/publish":
			var req community.PublishRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			id := req.ID
			if id == "" {
				id = "published-widget"
			}
			author := req.Author
			if author == "" {
				author = "匿名开发者"
			}
			item := community.Widget{
				ID:          id,
				Kind:        req.Kind,
				Name:        req.Name,
				Version:     "1.0.0",
				Author:      author,
				Category:    req.Category,
				Icon:        req.Icon,
				Description: req.Description,
				Permissions: []string{"network"},
				GitHubURL:   "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/" + id,
			}
			widgets = append([]community.Widget{item}, widgets...)
			sources[id] = req.Source
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(community.PublishResult{
				OK:        true,
				ID:        id,
				Mode:      "direct",
				Widget:    item,
				GitHubURL: item.GitHubURL,
				Message:   "已直接发布到开放社区仓库",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestCommunityMarketEndToEnd(t *testing.T) {
	srv := newMockMarketServer(t)
	defer srv.Close()

	a := newTestApp(t)
	a.set.CommunityURL = srv.URL
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "社区")
	settle(tt)

	// Both .js and .bar widgets should appear immediately without login.
	requireText(t, tt, "社区金价")
	requireText(t, tt, "社区 Ping")
	savePNG(t, tt, "26-community-market")

	// Filter by kind: .bar only.
	click(t, tt, "状态栏 .bar")
	settle(tt)
	requireText(t, tt, "社区 Ping")
	for _, txt := range tt.Texts() {
		if txt == "社区金价" {
			t.Fatalf("expected .js widget to be filtered out under 状态栏 .bar")
		}
	}

	// Open detail preview for .bar widget and check Shell permission notice.
	click(t, tt, "详情")
	settle(tt)
	requireText(t, tt, "提示：该组件声明了本地命令或文件权限，建议先审阅下方源码再安装。")

	// Install .bar widget and verify no duplicate when updating.
	beforeCount := len(a.store.Scripts())
	click(t, tt, "安装到本地")
	settle(tt)
	if got := len(a.store.Scripts()); got != beforeCount+1 {
		t.Fatalf("expected +1 script after installing .bar, got %d -> %d", beforeCount, got)
	}
	sc, ok := a.installedCommunityScript("comm-ping-demo")
	if !ok || !sc.IsBar() || sc.Origin != store.OriginCommunity {
		t.Fatalf("installed .bar script mismatch: ok=%v sc=%+v", ok, sc)
	}
	// Update in-place should not duplicate.
	click(t, tt, "更新到最新")
	settle(tt)
	if got := len(a.store.Scripts()); got != beforeCount+1 {
		t.Fatalf("update duplicated .bar script: got %d want %d", got, beforeCount+1)
	}
	click(t, tt, "关闭")
	settle(tt)

	// Switch back to all and install the .js widget too.
	click(t, tt, "全部")
	settle(tt)
	a.installCommunityWidget(a.comm.items[0])
	settle(tt)
	if _, ok := a.installedCommunityScript("comm-gold"); !ok {
		t.Fatalf("expected comm-gold to be installed")
	}

	// Zero-login direct publish flow.
	click(t, tt, "发布组件")
	settle(tt)
	requireText(t, tt, "直接发布组件到开放社区")
	a.comm.pubID = "my-custom-js"
	a.comm.pubName = "自定义测试组件"
	a.comm.pubAuthor = "极客测试"
	a.comm.pubDesc = "免登录直接发布测试"
	a.comm.pubKindIdx = 0
	a.comm.pubSource = `export function meta(){ return { name: "自定义测试组件", icon: "zap", sources: {} }; }
export function render(){ return { title: "自定义测试组件", big: "OK", sub: "", lines: [] }; }`
	click(t, tt, "直接发布")
	settle(tt)

	// Newly published widget should appear immediately in the catalog.
	requireText(t, tt, "自定义测试组件")
	if a.set.Username != "极客测试" {
		t.Fatalf("expected author nickname saved, got %q", a.set.Username)
	}
}

func TestCommunityMarketEnglishAndMac9(t *testing.T) {
	srv := newMockMarketServer(t)
	defer srv.Close()

	t.Cleanup(func() {
		setLang(langZH)
		setSkin("")
	})

	// English check (including publish panel open).
	a := newTestApp(t)
	a.set.CommunityURL = srv.URL
	a.set.Lang = langEN
	setLang(langEN)
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Community")
	settle(tt)
	click(t, tt, "Publish")
	settle(tt)
	// Clear mock Chinese items before running strict onlyEnglish on UI chrome.
	a.comm.items = nil
	a.comm.pubName = "Demo"
	a.comm.pubAuthor = "Tester"
	a.comm.pubDesc = "Desc"
	a.comm.pubSourceID = ""
	settle(tt)
	for _, s := range tt.Texts() {
		if cjk.MatchString(s) {
			// Skip built-in Chinese script names in the quick-fill strip (user data).
			isScriptName := false
			for _, sc := range a.store.Scripts() {
				if strings.HasPrefix(s, sc.Name) {
					isScriptName = true
					break
				}
			}
			if !isScriptName {
				t.Errorf("community english UI leaked Chinese: %q", s)
			}
		}
	}

	// Mac OS 9 skin check.
	setLang(langZH)
	a2 := newTestApp(t)
	a2.set.CommunityURL = srv.URL
	a2.set.Skin = skinMac9
	setSkin(skinMac9)
	tt2 := ui.NewTester(a2.view, 1180, 780)
	click(t, tt2, "社区")
	settle(tt2)
	requireText(t, tt2, "社区金价")
	savePNG(t, tt2, "26-community-market-mac9")
}
