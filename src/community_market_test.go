package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
          panel: h("Column", { padding: 12, gap: 6 }, [h("Text", {}, "18ms 延迟正常")])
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
			SHA256:      "aaaa11112222333344445555666677778888",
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
			SHA256:      "bbbb11112222333344445555666677778888",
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
				SHA256:      "cccc11112222333344445555666677778888",
				GitHubURL:   "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/" + id,
			}
			if req.PreviewPNG != "" {
				item.Preview = "preview.png"
			}
			if req.PreviewDarkPNG != "" {
				item.PreviewDark = "preview-dark.png"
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
	settle(tt)

	// Both .js and .bar widgets should appear immediately with local rendered disk cache.
	requireText(t, tt, "社区金价")
	requireText(t, tt, "社区 Ping")
	savePNG(t, tt, "26-community-market")

	// Verify local cache files were created autonomously (index.json + source json + light/dark PNGs).
	cacheDir := filepath.Join(a.dataDir, "community-cache")
	entries, err := os.ReadDir(cacheDir)
	if err != nil || len(entries) < 5 {
		t.Fatalf("expected disk cache files in %s, got err=%v count=%d", cacheDir, err, len(entries))
	}

	// Measure filter chip row Y position before installing (must NOT shift down after install!).
	filterBefore, ok := tt.Access("全部分类")
	if !ok {
		t.Fatalf("missing 全部分类 filter chip on /community")
	}

	// Filter by kind: .bar only, then click card/details to navigate to dedicated detail page /community/{id}.
	click(t, tt, "状态栏 .bar")
	settle(tt)
	requireText(t, tt, "社区 Ping")
	for _, txt := range tt.Texts() {
		if txt == "社区金价" {
			t.Fatalf("expected .js widget to be filtered out under 状态栏 .bar")
		}
	}

	// Click 详情 -> should navigate router to dedicated /community/comm-ping-demo detail page.
	click(t, tt, "详情")
	settle(tt)
	settle(tt)
	if got := a.router.Path(); got != "/community/comm-ping-demo" {
		t.Fatalf("expected route /community/comm-ping-demo, got %q", got)
	}
	// Detail page shows live interactive sandbox output AND permission risk warning before installing.
	requireText(t, tt, "18ms 延迟正常")
	requireText(t, tt, "提示：该组件声明了本地命令或文件权限，建议先在左侧审阅源码再安装。")
	savePNG(t, tt, "26-community-detail")

	// Switch to cached screenshot tab on detail page.
	click(t, tt, "本地渲染截图")
	settle(tt)
	requireText(t, tt, "由本机缓存自主渲染（无需原作者上传图片）")

	// Switch to Markdown docs tab -> renders Front Matter and Markdown table.
	click(t, tt, "说明文档")
	settle(tt)
	requireText(t, tt, "组件规格与权限")

	// Install .bar widget from detail page -> emits unified Toast, does not duplicate on update.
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
	// Navigate back to /community catalog and verify top filter bar Y position was NOT squeezed!
	a.router.Back()
	settle(tt)
	click(t, tt, "全部")
	settle(tt)
	filterAfter, ok := tt.Access("全部分类")
	if !ok {
		t.Fatalf("missing 全部分类 filter chip after returning to /community")
	}
	if filterAfter.Bounds.Y != filterBefore.Bounds.Y {
		t.Fatalf("top layout shifted after install notification: before=%.1f after=%.1f", filterBefore.Bounds.Y, filterAfter.Bounds.Y)
	}

	// Install the .js widget directly from catalog & verify update doesn't duplicate.
	a.installCommunityWidget(a.comm.items[0])
	settle(tt)
	if _, ok := a.installedCommunityScript("comm-gold"); !ok {
		t.Fatalf("expected comm-gold to be installed")
	}
	a.installCommunityWidget(a.comm.items[0])
	settle(tt)
	if got := len(a.store.Scripts()); got != beforeCount+2 {
		t.Fatalf("update duplicated script: got %d want %d", got, beforeCount+2)
	}

	// Navigate to /community/publish -> capture Light/Dark screenshots autonomously -> direct publish.
	click(t, tt, "发布组件")
	settle(tt)
	if got := a.router.Path(); got != "/community/publish" {
		t.Fatalf("expected route /community/publish, got %q", got)
	}
	requireText(t, tt, "效果截图（可选）")
	a.comm.pubID = "my-custom-js"
	a.comm.pubName = "自定义测试组件"
	a.comm.pubAuthor = "极客测试"
	a.comm.pubDesc = "免登录直接发布测试"
	a.comm.pubKindIdx = 0
	a.comm.pubSource = `export function meta(){ return { name: "自定义测试组件", icon: "zap", sources: {} }; }
export function render(){ return { title: "自定义测试组件", big: "OK", sub: "沙箱测试", lines: [] }; }`
	click(t, tt, "自主截取预览图")
	settle(tt)
	if len(a.comm.pubPreviewLightPNG) == 0 || len(a.comm.pubPreviewDarkPNG) == 0 {
		t.Fatalf("expected autonomous Light/Dark preview PNGs to be captured")
	}
	savePNG(t, tt, "26-community-publish")

	click(t, tt, "直接发布")
	settle(tt)
	settle(tt)

	// Should return to /community and show the newly published widget.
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

	// English check across /community and /community/publish.
	a := newTestApp(t)
	a.set.CommunityURL = srv.URL
	a.set.Lang = langEN
	setLang(langEN)
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Community")
	settle(tt)
	click(t, tt, "Publish")
	settle(tt)
	a.comm.items = nil
	a.comm.pubName = "Demo"
	a.comm.pubAuthor = "Tester"
	a.comm.pubDesc = "Desc"
	a.comm.pubSourceID = ""
	settle(tt)
	for _, s := range tt.Texts() {
		if cjk.MatchString(s) {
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
	settle(tt2)
	requireText(t, tt2, "社区金价")
	savePNG(t, tt2, "26-community-market-mac9")
}
