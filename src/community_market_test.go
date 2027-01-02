package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if err := a.store.SetSettings(a.set); err != nil {
		t.Fatal(err)
	}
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
	filterBefore, ok := tt.AccessNamed("全部分类")
	if !ok {
		t.Fatalf("missing 全部分类 filter chip on /community")
	}

	// Filter by the panel surface, then click card/details to navigate to dedicated detail page /community/{id}.
	click(t, tt, "面板")
	settle(tt)
	requireText(t, tt, "社区 Ping")
	for _, txt := range tt.Texts() {
		if txt == "社区金价" {
			t.Fatalf("expected .js widget to be filtered out under 面板")
		}
	}

	// Click the card body -> should navigate router to dedicated /community/comm-ping-demo detail page.
	click(t, tt, "社区 Ping")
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
	requireText(t, tt, "由本机缓存或市场预渲染提供（离线也可查看）")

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
	filterAfter, ok := tt.AccessNamed("全部分类")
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

	for _, raw := range [][]byte{a.comm.pubPreviewLightPNG, a.comm.pubPreviewDarkPNG} {
		if _, err := png.Decode(bytes.NewReader(raw)); err != nil || len(raw) > 512*1024 {
			t.Fatalf("invalid publish preview: %d bytes, %v", len(raw), err)
		}
	}
	if a.effectiveCommunityURL() != srv.URL {
		t.Fatal("lost mock server during installation")
	}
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

func TestAgyResetsPreviewMockChangelogAndZipBundle(t *testing.T) {
	barSrc, err := os.ReadFile(filepath.Join("..", "docs", "examples", "agy-resets.bar"))
	if err != nil {
		t.Fatalf("read agy-resets.bar: %v", err)
	}
	jsSrc, err := os.ReadFile(filepath.Join("..", "docs", "examples", "agy-resets.js"))
	if err != nil {
		t.Fatalf("read agy-resets.js: %v", err)
	}

	barMock := json.RawMessage(`{
  "http": [
    {"match": "/api/v1/status", "body": {"data":{"latest_reset":{"id":"2129","announced_at":"2026-12-05T22:05:13Z","kind":"weekly","note":"Weekly Gemini reset","text":"Resetting Gemini quota!","source":{"author":"_mohansolo"}},"stats":{"total":19,"avg_interval_days":11,"longest_gap_days":44}},"meta":{"generated_at":"2026-12-06T15:50:00Z"}}},
    {"match": "/api/v1/resets", "body": {"data":[{"id":"2129","announced_at":"2026-12-05T22:05:13Z","kind":"weekly","note":"Weekly Gemini reset","text":"Resetting Gemini quota!","source":{"author":"_mohansolo"}}],"pagination":{"has_more":false}}}
  ]
}`)
	jsMock := json.RawMessage(`{
  "sources": {
    "status": {"data":{"latest_reset":{"id":"2129","announced_at":"2026-12-05T22:05:13Z","kind":"weekly","note":"Weekly Gemini reset"},"stats":{"total":19,"avg_interval_days":11,"longest_gap_days":44}}},
    "resets": {"data":[{"id":"2129","announced_at":"2026-12-05T22:05:13Z","kind":"weekly","note":"Weekly Gemini reset","source":{"author":"_mohansolo"}}]}
  }
}`)

	a := newTestApp(t)
	a.set.Offline = false
	a.now = func() time.Time { return time.Date(2026, 12, 6, 16, 0, 0, 0, time.UTC) }

	// 1. Both .bar and .js AgyResets render real data offline via mock.json & compress to compact JPEGs.
	lb, db, err := a.renderSandboxWidgetWithMock("bar", "AgyResets", string(barSrc), barMock, false)
	if err != nil {
		t.Fatalf("render agy-resets.bar with mock: %v", err)
	}
	if len(lb) == 0 || len(db) == 0 || len(lb) > 120*1024 {
		t.Fatalf("expected compact compressed preview bytes, got light=%d dark=%d", len(lb), len(db))
	}
	lj, dj, err := a.renderSandboxWidgetWithMock("js", "AgyResets · 卡片版", string(jsSrc), jsMock, false)
	if err != nil {
		t.Fatalf("render agy-resets.js with mock: %v", err)
	}
	if len(lj) == 0 || len(dj) == 0 {
		t.Fatalf("expected non-empty js previews")
	}

	// 2. Pack and unpack .zip widget bundle (with CHANGELOG.md, mock.json, and compressed previews).
	bundle := community.WidgetBundle{
		Detail: community.WidgetDetail{
			Manifest: community.Widget{
				ID:          "agy-resets",
				Kind:        "bar",
				Name:        "AgyResets",
				Version:     "1.0.0",
				Author:      "ScriptBoard 社区",
				Category:    "other",
				Icon:        "rotate-ccw",
				Permissions: []string{"network"},
				SHA256:      "testsha11223344",
			},
			Source:    string(barSrc),
			Changelog: "## v1.0.0\n- 新增 26 周配额重置热力图与时间线详情钻取",
			Mock:      barMock,
		},
		PreviewLight: lb,
		PreviewDark:  db,
	}
	zipBytes, err := community.PackWidgetZip(bundle)
	if err != nil {
		t.Fatalf("PackWidgetZip: %v", err)
	}
	unpacked, err := community.UnpackWidgetZip(zipBytes)
	if err != nil {
		t.Fatalf("UnpackWidgetZip: %v", err)
	}
	if unpacked.Detail.Manifest.ID != "agy-resets" || !strings.Contains(unpacked.Detail.Changelog, "热力图") || len(unpacked.PreviewLight) == 0 {
		t.Fatalf("unexpected unpacked bundle: %+v", unpacked.Detail.Manifest)
	}

	// 3. Mock market server where PreviewURL returns our compressed preview AND widget detail has mock + changelog.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/market/index":
			w.Header().Set("content-type", "application/json")
			idx := community.IndexResponse{
				Version: 1,
				Repo:    "mcxen/ScriptBoard-Market",
				Widgets: []community.Widget{
					{
						ID:             "agy-resets",
						Kind:           "bar",
						Name:           "AgyResets",
						Version:        "1.0.0",
						Author:         "ScriptBoard 社区",
						Category:       "other",
						Icon:           "rotate-ccw",
						Permissions:    []string{"network"},
						SHA256:         "testsha11223344",
						Preview:        "preview.jpg",
						PreviewDark:    "preview-dark.jpg",
						PreviewURL:     "http://" + r.Host + "/api/market/widgets/agy-resets/preview.jpg",
						PreviewDarkURL: "http://" + r.Host + "/api/market/widgets/agy-resets/preview-dark.jpg",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(idx)
		case "/api/market/widgets/agy-resets":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(bundle.Detail)
		case "/api/market/widgets/agy-resets/preview.jpg":
			w.Header().Set("content-type", "image/jpeg")
			_, _ = w.Write(lb)
		case "/api/market/widgets/agy-resets/preview-dark.jpg":
			w.Header().Set("content-type", "image/jpeg")
			_, _ = w.Write(db)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	a.set.CommunityURL = srv.URL
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "社区")
	settle(tt)
	settle(tt)

	// Cached preview must match uploaded compressed JPEG (never overwritten by offline error screen!).
	cachedL, cachedD, ok := a.readCommCachePreviewPNGs("agy-resets", "testsha11223")
	if !ok || len(cachedL) != len(lb) || len(cachedD) != len(db) {
		t.Fatalf("expected PreviewURL bytes preserved in cache (got %d/%d, want %d/%d)", len(cachedL), len(cachedD), len(lb), len(db))
	}

	// Open detail page -> interactive sandbox runs offline with mock.json (real data, not "数据获取失败").
	click(t, tt, "Antigravity Resets")
	settle(tt)
	settle(tt)
	requireText(t, tt, "离线演示数据")
	requireText(t, tt, "累计 19 次")
	absent(t, tt, "数据获取失败")

	// Docs tab includes Changelog!
	click(t, tt, "说明文档")
	settle(tt)
	requireText(t, tt, "更新日志")
	requireText(t, tt, "新增 26 周配额重置热力图与时间线详情钻取")

	// Import via .zip bundle directly.
	if err := a.importWidgetZipBytes(zipBytes); err != nil {
		t.Fatalf("importWidgetZipBytes: %v", err)
	}
	if _, ok := a.installedCommunityScript("agy-resets"); !ok {
		t.Fatalf("expected agy-resets installed from zip bundle")
	}
}

func TestCommunityOfflineSnapshotFallback(t *testing.T) {
	a := newTestApp(t)
	a.set.Offline = false
	// Point to an unreachable loopback port so live market fails completely.
	a.set.CommunityURL = "http://127.0.0.1:1"
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "社区")
	settle(tt)
	settle(tt)

	// Embedded snapshot should populate AgyResets even with zero network!
	if len(a.comm.items) == 0 {
		t.Fatalf("expected embedded snapshot to populate community items offline")
	}
	requireText(t, tt, "AgyResets")
}

func TestGenerateOfflineMarketSnapshot(t *testing.T) {
	if os.Getenv("SB_GEN_SNAPSHOT") != "1" {
		t.Skip("set SB_GEN_SNAPSHOT=1 to rebuild src/internal/community/snapshot.zip from market")
	}
	cl := community.New(community.DefaultBaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	idx, err := cl.List(ctx)
	if err != nil {
		t.Fatalf("list live market: %v", err)
	}

	a := newTestApp(t)
	a.set.Offline = false
	a.now = func() time.Time { return time.Date(2026, 12, 6, 16, 0, 0, 0, time.UTC) }

	agyBarMock := json.RawMessage(`{
  "http": [
    {"match": "/api/v1/status", "body": {"data":{"latest_reset":{"id":"2129336314948681895","announced_at":"2026-12-05T22:05:13Z","kind":"unspecified","models":["gemini"],"plans":["all"],"trigger":"none","note":"Reset announced to celebrate reaching 5 million weekly active users.","text":"Antigravity is growing quickly, just hit 5 million weekly active users! Resetting Gemini quota for everyone!","source":{"type":"x_post","author":"_mohansolo","url":"https://x.com/_mohansolo/status/2129336314948681895"}},"stats":{"total":19,"avg_interval_days":11,"longest_gap_days":44}},"meta":{"api_version":"v1","generated_at":"2026-12-06T15:50:00Z"}}},
    {"match": "/api/v1/resets", "body": {"data":[{"id":"2129336314948681895","announced_at":"2026-12-05T22:05:13Z","kind":"unspecified","models":["gemini"],"plans":["all"],"trigger":"none","note":"Reset announced to celebrate reaching 5 million weekly active users.","text":"Antigravity is growing quickly, just hit 5 million weekly active users! Resetting Gemini quota for everyone!","source":{"type":"x_post","author":"_mohansolo","url":"https://x.com/_mohansolo/status/2129336314948681895"}},{"id":"2127648858826223888","announced_at":"2026-12-01T06:19:52Z","kind":"weekly","models":["gemini"],"plans":["all"],"trigger":"product_release","note":"Weekly quota reset alongside model selector cleanup.","text":"Resetting Gemini quota on AGY for all users.","source":{"type":"x_post","author":"_mohansolo","url":"https://x.com/_mohansolo/status/2127648858826223888"}},{"id":"2124000000000000001","announced_at":"2026-11-22T18:10:00Z","kind":"rate_limit","models":["gemini"],"plans":["pro"],"trigger":"rate_limit_spike","limit_change":"+20%","note":"Emergency reset after elevated rate limit throttling.","text":"We saw elevated rate limits earlier today and have reset quotas for Pro users.","source":{"type":"x_post","author":"_anshulr","url":"https://x.com/_anshulr/status/2124000000000000001"}}],"pagination":{"has_more":false}}}
  ]
}`)
	agyJSMock := json.RawMessage(`{
  "sources": {
    "status": {"data":{"latest_reset":{"id":"2129336314948681895","announced_at":"2026-12-05T22:05:13Z","kind":"unspecified","note":"Reset announced to celebrate reaching 5 million weekly active users.","source":{"author":"_mohansolo"}},"stats":{"total":19,"avg_interval_days":11,"longest_gap_days":44}}},
    "resets": {"data":[{"id":"2129336314948681895","announced_at":"2026-12-05T22:05:13Z","kind":"unspecified","note":"Reset announced to celebrate reaching 5 million weekly active users.","source":{"author":"_mohansolo"}},{"id":"2127648858826223888","announced_at":"2026-12-01T06:19:52Z","kind":"weekly","note":"Weekly quota reset alongside model selector cleanup.","source":{"author":"_mohansolo"}},{"id":"2124000000000000001","announced_at":"2026-11-22T18:10:00Z","kind":"rate_limit","note":"Emergency reset after elevated rate limit throttling.","source":{"author":"_anshulr"}}]}
  }
}`)

	ipMock := json.RawMessage(`{"netprobe":{"fetchedAt":1795353300000,"hero":{"ip":"39.180.138.19","countryCode":"cn","country":"China","region":"Zhejiang","city":"Hangzhou","isp":"China Mobile","geoZh":"中国 浙江 杭州 移动","geoEn":"China Zhejiang Hangzhou China Mobile","source":"IP.cn","propertyZh":"家庭宽带 (ISP)","propertyEn":"Residential (ISP)","risk":{"ip":"39.180.138.19","cidr":"39.180.138.0/24","asn":56041,"asOrganization":"China Mobile","isResidential":true,"abuser_score":"0.0008 (Low)"}},"probes":[{"name":"字节跳动","enName":"ByteDance","icon":"bytedance","tag":"domestic","medianMs":19,"minMs":17,"maxMs":22,"success":12,"total":12,"dots":[19,18,20,19,21,18,19,17,20,19,18,22]},{"name":"GitHub","enName":"GitHub","icon":"github","tag":"international","medianMs":53,"minMs":49,"maxMs":62,"success":12,"total":12,"dots":[53,55,51,54,58,52,49,53,56,51,54,62]}]}}`)

	var bundles []community.WidgetBundle
	for i := range idx.Widgets {
		w := &idx.Widgets[i]
		det, err := cl.Get(ctx, w.ID)
		if err != nil {
			t.Logf("skip %s: %v", w.ID, err)
			continue
		}
		if det.Changelog == "" {
			det.Changelog = "## v" + w.Version + "\n- " + w.Description
		}
		switch w.ID {
		case "agy-resets":
			if len(det.Mock) == 0 {
				det.Mock = agyBarMock
			}
		case "agy-resets-card":
			if len(det.Mock) == 0 {
				det.Mock = agyJSMock
			}
		case "ip-dashboard":
			if len(det.Mock) == 0 {
				det.Mock = ipMock
			}
		}

		var lb, db []byte
		if w.PreviewURL != "" {
			if rawL, errL := cl.FetchBytes(ctx, w.PreviewURL); errL == nil && len(rawL) > 32 {
				if compL, cErr := compressPreviewBytes(rawL, 480, 84); cErr == nil {
					lb = compL
				} else {
					lb = rawL
				}
			}
			if w.PreviewDarkURL != "" {
				if rawD, errD := cl.FetchBytes(ctx, w.PreviewDarkURL); errD == nil && len(rawD) > 32 {
					if compD, cErr := compressPreviewBytes(rawD, 480, 84); cErr == nil {
						db = compD
					} else {
						db = rawD
					}
				}
			}
		}
		if len(lb) == 0 {
			live := len(det.Mock) == 0 && widgetNeedsExternalAccess(*w, det.Source)
			l2, d2, rErr := a.renderSandboxWidgetWithMock(w.Kind, w.Name, det.Source, det.Mock, live)
			if rErr == nil {
				lb, db = l2, d2
			} else {
				t.Logf("render %s err=%v", w.ID, rErr)
			}
		}
		if len(lb) > 0 && len(db) == 0 {
			db = lb
		}
		if len(lb) > 0 {
			w.Preview = "preview.jpg"
			w.PreviewDark = "preview-dark.jpg"
			det.Manifest.Preview = "preview.jpg"
			det.Manifest.PreviewDark = "preview-dark.jpg"
		}
		bundles = append(bundles, community.WidgetBundle{
			Detail:       det,
			PreviewLight: lb,
			PreviewDark:  db,
		})
	}
	zipBytes, err := community.PackSnapshotZip(idx, bundles)
	if err != nil {
		t.Fatalf("PackSnapshotZip: %v", err)
	}
	outPath := filepath.Join("internal", "community", "snapshot.zip")
	if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
		t.Fatalf("write snapshot.zip: %v", err)
	}
	t.Logf("wrote %s (%d bytes, %d widgets)", outPath, len(zipBytes), len(bundles))
}
