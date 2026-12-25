package main

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/feed"
	"scriptboard/src/internal/store"
)

func TestCompareSemverAndCommunityStatusMachine(t *testing.T) {
	if compareSemver("1.0.0", "1.2.0") >= 0 {
		t.Fatalf("expected 1.0.0 < 1.2.0")
	}
	if compareSemver("v1.10.0", "v1.2.0") <= 0 {
		t.Fatalf("expected v1.10.0 > v1.2.0")
	}
	if compareSemver("1.2.0-beta.1", "1.2.0") >= 0 {
		t.Fatalf("expected prerelease < release")
	}
	if compareSemver("v1.2.0", "1.2.0") != 0 {
		t.Fatalf("expected v1.2.0 == 1.2.0")
	}

	a := newTestApp(t)
	srcV1 := `export function meta(){ return { name: "Demo", version: "1.0.0", sources: {} }; }
export function render(){ return { title: "Demo", big: "1", sub: "", lines: [] }; }`
	shaV1 := sourceSHA256(srcV1)

	wV1 := community.Widget{ID: "demo", Kind: "js", Name: "Demo", Version: "1.0.0", SHA256: shaV1}
	wV2 := community.Widget{ID: "demo", Kind: "js", Name: "Demo", Version: "1.2.0", SHA256: "deadbeef11223344556677889900aabb"}

	// 1. Not installed
	st, _, _ := a.communityWidgetState(wV1, a.installedCommunityMap())
	if st != commStatusNotInstalled {
		t.Fatalf("want notInstalled, got %v", st)
	}

	// 2. Legacy installed script (no CommunitySHA256/CommunityVersion) whose source matches market SHA-256 => upToDate!
	legacy := store.Script{ID: "comm-demo-legacy", Name: "Demo", Source: srcV1, Origin: store.OriginCommunity, CommunityID: "demo"}
	if err := a.store.SaveScript(legacy); err != nil {
		t.Fatal(err)
	}
	st, _, localVer := a.communityWidgetState(wV1, a.installedCommunityMap())
	if st != commStatusUpToDate || localVer != "1.0.0" {
		t.Fatalf("legacy matching SHA want upToDate v1.0.0, got status=%v ver=%q", st, localVer)
	}

	// 3. Market upgrades to v1.2.0 => updateAvailable!
	st, _, _ = a.communityWidgetState(wV2, a.installedCommunityMap())
	if st != commStatusUpdateAvailable {
		t.Fatalf("outdated want updateAvailable, got %v", st)
	}

	// 4. Busy state per item => updating!
	a.setCommWidgetBusy("demo", true)
	st, _, _ = a.communityWidgetState(wV2, a.installedCommunityMap())
	if st != commStatusUpdating {
		t.Fatalf("busy item want updating, got %v", st)
	}
	// Sibling widget is NOT blocked by demo being busy!
	wOther := community.Widget{ID: "other", Kind: "js", Name: "Other", Version: "1.0.0"}
	if stOther, _, _ := a.communityWidgetState(wOther, a.installedCommunityMap()); stOther != commStatusNotInstalled {
		t.Fatalf("sibling widget should not be blocked, got %v", stOther)
	}
	a.setCommWidgetBusy("demo", false)

	// 5. After saving v1.2.0 with recorded version/SHA => immediately upToDate!
	srcV2 := `export function meta(){ return { name: "Demo", version: "1.2.0", sources: {} }; }
export function render(){ return { title: "Demo", big: "2", sub: "", lines: [] }; }`
	if _, updated, err := a.saveCommunityWidget(community.WidgetDetail{Manifest: wV2, Source: srcV2}); err != nil || !updated {
		t.Fatalf("saveCommunityWidget v2: updated=%v err=%v", updated, err)
	}
	st, scSaved, localVer := a.communityWidgetState(wV2, a.installedCommunityMap())
	if st != commStatusUpToDate || localVer != "1.2.0" || scSaved.CommunitySHA256 != wV2.SHA256 {
		t.Fatalf("after upgrade want upToDate v1.2.0, got st=%v ver=%q sha=%q", st, localVer, scSaved.CommunitySHA256)
	}
}

func TestCommunityUpdateAllAutoCheckTTLAndOldDigestCleanup(t *testing.T) {
	var indexHits atomic.Int32
	var failWidgetB atomic.Bool

	jsA1 := `export function meta(){ return { name: "金价小卡", version: "1.0.0", sources: {} }; }
export function render(){ return { title: "金价小卡", big: "¥1500", sub: "v1", lines: [] }; }`
	jsA2 := `export function meta(){ return { name: "金价小卡", version: "1.2.0", sources: {} }; }
export function render(){ return { title: "金价小卡", big: "¥1588", sub: "v2", lines: [] }; }`
	jsB1 := `export function meta(){ return { name: "汇率小卡", version: "1.0.0", sources: {} }; }
export function render(){ return { title: "汇率小卡", big: "7.21", sub: "v1", lines: [] }; }`
	jsB2 := `export function meta(){ return { name: "汇率小卡", version: "2.0.0", sources: {} }; }
export function render(){ return { title: "汇率小卡", big: "7.28", sub: "v2", lines: [] }; }`

	shaA1, shaA2 := sourceSHA256(jsA1), sourceSHA256(jsA2)
	shaB1, shaB2 := sourceSHA256(jsB1), sourceSHA256(jsB2)

	var currentVersion atomic.Int32
	currentVersion.Store(2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		v := currentVersion.Load()
		switch {
		case r.URL.Path == "/api/market/index":
			indexHits.Add(1)
			widgets := []community.Widget{
				{ID: "gold", Kind: "js", Name: "金价小卡", Version: "1.2.0", Author: "官方", Category: "finance", Icon: "coins", SHA256: shaA2},
				{ID: "fx-rate", Kind: "js", Name: "汇率小卡", Version: "2.0.0", Author: "官方", Category: "finance", Icon: "coins", SHA256: shaB2},
			}
			if v == 1 {
				widgets[0].Version, widgets[0].SHA256 = "1.0.0", shaA1
				widgets[1].Version, widgets[1].SHA256 = "1.0.0", shaB1
			}
			_ = json.NewEncoder(w).Encode(community.IndexResponse{Version: 1, Repo: "test/market", Widgets: widgets})
		case r.URL.Path == "/api/market/widgets/gold":
			_ = json.NewEncoder(w).Encode(community.WidgetDetail{
				Manifest: community.Widget{ID: "gold", Kind: "js", Name: "金价小卡", Version: "1.2.0", SHA256: shaA2},
				Source:   jsA2,
			})
		case r.URL.Path == "/api/market/widgets/fx-rate":
			if failWidgetB.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"server temporary failure"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(community.WidgetDetail{
				Manifest: community.Widget{ID: "fx-rate", Kind: "js", Name: "汇率小卡", Version: "2.0.0", SHA256: shaB2},
				Source:   jsB2,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	baseNow := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)
	curNow := baseNow

	a := newTestApp(t)
	a.now = func() time.Time { return curNow }
	a.set.Offline = false
	a.set.CommunityURL = srv.URL

	// Pre-install v1 of both widgets + seed old v1 cache files in community-cache/ plus a sibling prefix widget "gold-kv".
	_, _, err := a.saveCommunityWidget(community.WidgetDetail{
		Manifest: community.Widget{ID: "gold", Kind: "js", Name: "金价小卡", Version: "1.0.0", SHA256: shaA1},
		Source:   jsA1,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = a.saveCommunityWidget(community.WidgetDetail{
		Manifest: community.Widget{ID: "fx-rate", Kind: "js", Name: "汇率小卡", Version: "1.0.0", SHA256: shaB1},
		Source:   jsB1,
	})
	if err != nil {
		t.Fatal(err)
	}
	oldDigest := shaA1[:12]
	a.writeCommCacheDetail(community.WidgetDetail{
		Manifest: community.Widget{ID: "gold", Kind: "js", Name: "金价小卡", Version: "1.0.0", SHA256: shaA1},
		Source:   jsA1,
	}, oldDigest)
	a.writeCommCacheDetail(community.WidgetDetail{
		Manifest: community.Widget{ID: "gold-sibling", Kind: "js", Name: "Sibling", Version: "1.0.0", SHA256: "11223344556677889900aabb"},
		Source:   jsA1,
	}, "112233445566")

	// 1. Auto-check fetches index once, then skips within TTL (30m), then re-fetches after TTL expires.
	a.loadCommunity()
	if got := indexHits.Load(); got != 1 {
		t.Fatalf("expected 1 index fetch, got %d", got)
	}
	curNow = baseNow.Add(10 * time.Minute)
	a.loadCommunity()
	if got := indexHits.Load(); got != 1 {
		t.Fatalf("expected TTL cache hit without re-fetch, got %d hits", got)
	}
	curNow = baseNow.Add(31 * time.Minute)
	a.loadCommunity()
	if got := indexHits.Load(); got != 2 {
		t.Fatalf("expected auto re-fetch after TTL, got %d hits", got)
	}

	// Both installed widgets should now be detected as updatable.
	instCnt, updCnt := a.communityCounts()
	if instCnt != 2 || updCnt != 2 {
		t.Fatalf("counts = (%d, %d), want (2, 2)", instCnt, updCnt)
	}

	// 2. Per-item error feedback when fx-rate fails, while gold succeeds independently!
	failWidgetB.Store(true)
	a.installCommunityWidget(a.comm.items[1]) // fx-rate fails
	fb, ok := a.commItemFeedbackOf("fx-rate")
	if !ok || fb.status != "error" || !strings.Contains(fb.msg, "server temporary failure") {
		t.Fatalf("expected per-item error feedback on fx-rate, got ok=%v fb=%+v", ok, fb)
	}

	// 3. Clear failure and run Update All -> updates both gold and fx-rate!
	failWidgetB.Store(false)
	a.updateAllCommunityWidgets()
	_, updAfter := a.communityCounts()
	if updAfter != 0 {
		t.Fatalf("expected 0 updatable after Update All, got %d", updAfter)
	}
	// Verify old digest file for "gold" was automatically cleaned while sibling "gold-sibling" remained intact!
	if _, ok := a.readCommCacheDetail("gold", oldDigest); ok {
		t.Fatalf("expected old v1 digest cache file for gold to be cleaned")
	}
	if _, ok := a.readCommCacheDetail("gold-sibling", "112233445566"); !ok {
		t.Fatalf("sibling prefix widget gold-sibling cache was accidentally deleted")
	}
}

func TestDeleteComponentForgetsCacheOwnerAndCookies(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{
		ID:     "comm-orphan-test",
		Name:   "Orphan Test",
		Source: `export function meta(){ return { name: "Orphan Test", sources: {} }; } export function render(){ return { title: "Orphan", big: "1", sub: "", lines: [] }; }`,
		Origin: store.OriginCommunity,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if err := a.cache.PutResultOf(sc.ID, "res1", []byte(`{"big":"1"}`), a.now()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.cache.PutBlob(sc.ID, "img1", []byte("fake-image-bytes")); err != nil {
		t.Fatal(err)
	}
	cookiesPath := bar.CookiesPath(a.dataDir, sc.ID)
	if err := os.MkdirAll(filepath.Dir(cookiesPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cookiesPath, []byte(`[]`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := a.deleteComponent(sc.ID); err != nil {
		t.Fatalf("deleteComponent: %v", err)
	}
	if _, _, ok := a.cache.GetResultOf(sc.ID, "res1"); ok {
		t.Fatalf("result cache orphaned after deleteComponent")
	}
	if _, ok := a.cache.BlobPath(sc.ID, "img1"); ok {
		t.Fatalf("blob cache orphaned after deleteComponent")
	}
	if _, err := os.Stat(cookiesPath); !os.IsNotExist(err) {
		t.Fatalf("cookies.json orphaned after deleteComponent")
	}
}

func TestSettingsCacheBreakdownAndPerComponentClear(t *testing.T) {
	a := newTestApp(t)
	_ = a.cache.Put("https://example.com/data", []byte(`{"ok":1}`), a.now())
	a.writeCommCacheDetail(community.WidgetDetail{
		Manifest: community.Widget{ID: "sample", Kind: "js", Name: "Sample", Version: "1.0.0", SHA256: "1234567890abcdef"},
		Source:   `export function meta(){return {name:"Sample"};}`,
	}, "1234567890ab")
	_ = os.MkdirAll(a.barImageCacheDir(), 0o755)
	_ = os.WriteFile(filepath.Join(a.barImageCacheDir(), "img.img"), make([]byte, 2048), 0o644)
	_ = a.store.SaveFeed(feed.Source{ID: "demo-feed", Name: "Demo Feed"})
	_ = a.samples.Append("demo-feed", feed.Sample{T: a.now().UnixMilli(), Values: []float64{1}})

	stats := a.cacheStats()
	if stats.scriptBytes == 0 || stats.communityBytes == 0 || stats.mediaBytes == 0 || stats.feedBytes == 0 {
		t.Fatalf("expected non-zero breakdown in all 4 buckets, got %+v", stats)
	}

	tt := ui.NewTester(a.settingsView, 780, 720)
	settle(tt)
	click(t, tt, "数据")
	settle(tt)
	for _, want := range []string{"本地缓存", "脚本与结果缓存", "社区市场缓存", "媒体与图片缓存", "数据源历史"} {
		requireText(t, tt, want)
	}

	if err := a.clearCache(); err != nil {
		t.Fatal(err)
	}
	after := a.cacheStats()
	if after.scriptBytes != 0 || after.communityBytes != 0 || after.mediaBytes != 0 {
		t.Fatalf("expected script/community/media caches to be 0 after clearCache, got %+v", after)
	}
}

func TestRefreshScriptPollsFeedsInParallel(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(60 * time.Millisecond)
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"val":42}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)

	for _, id := range []string{"f1", "f2", "f3"} {
		if err := a.store.SaveFeed(feed.Source{
			ID:      id,
			Name:    id,
			Every:   60,
			Request: feed.Request{Method: "GET", URL: srv.URL + "/" + id},
			Extract: feed.Extract{Kind: feed.KindJSON, Path: "val"},
			Names:   []string{"v"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	sc := store.Script{
		ID:     "par-feeds",
		Name:   "Parallel Feeds",
		Source: `export function meta(){ return { name: "Parallel Feeds", feeds: ["f1","f2","f3"], sources: {} }; } export function render(){ return { title: "PF", big: "OK", sub: "", lines: [] }; }`,
		Home:   true,
	}
	_ = a.store.SaveScript(sc)

	start := time.Now()
	a.refreshScript(sc)
	elapsed := time.Since(start)
	if got := hits.Load(); got != 3 {
		meta, metaErr := a.metaOf(sc)
		t.Fatalf("expected 3 feed polls, got %d (meta.Feeds=%v metaErr=%v st=%+v feeds=%d)", got, meta.Feeds, metaErr, a.refreshStates[sc.ID], len(a.store.Feeds()))
	}
	if elapsed >= 165*time.Millisecond {
		t.Fatalf("expected 3 feeds (60ms each) to poll in parallel (<165ms), took %v", elapsed)
	}
}

func TestCommunityCachePruneAndToggleDisable(t *testing.T) {
	a := newTestApp(t)
	dir := a.commCacheDir()
	now := a.now()
	_ = os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"version":1,"widgets":[]}`), 0o644)
	oldFile := filepath.Join(dir, "old-111122223333.json")
	_ = os.WriteFile(oldFile, make([]byte, 8<<10), 0o644)
	_ = os.Chtimes(oldFile, now.Add(-40*24*time.Hour), now.Add(-40*24*time.Hour))

	for i := 0; i < 4; i++ {
		p := filepath.Join(dir, "w-"+string(rune('a'+i))+"-111122223333.json")
		_ = os.WriteFile(p, make([]byte, 10<<10), 0o644)
		mt := now.Add(time.Duration(i-4) * time.Minute)
		_ = os.Chtimes(p, mt, mt)
	}
	a.pruneCommunityCache(22<<10, 30*24*time.Hour)
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("expired community-cache file was not pruned")
	}
	if _, err := os.Stat(filepath.Join(dir, "index.json")); err != nil {
		t.Fatalf("index.json should be preserved during prune")
	}
	if sz := a.communityCacheSize(); sz > 25<<10 {
		t.Fatalf("community-cache exceeded byte budget: %d", sz)
	}

	// Test disable/enable toggle and per-component cache clear.
	sc := store.Script{
		ID:          "comm-toggle-test",
		Name:        "Toggle Test",
		Source:      `export function meta(){ return { name: "Toggle Test", sources: {} }; } export function render(){ return { title: "T", big: "1", sub: "", lines: [] }; }`,
		Home:        true,
		Origin:      store.OriginCommunity,
		CommunityID: "toggle-test",
	}
	_ = a.store.SaveScript(sc)
	_ = a.cache.PutResultOf(sc.ID, "k1", []byte(`{"big":"1"}`), now)
	if a.componentCacheSize(sc) == 0 {
		t.Fatalf("expected non-zero componentCacheSize")
	}
	if err := a.clearComponentCache(sc); err != nil {
		t.Fatal(err)
	}
	if a.componentCacheSize(sc) != 0 {
		t.Fatalf("expected 0 componentCacheSize after clearComponentCache")
	}
	if !a.isCommunityComponentEnabled(sc) {
		t.Fatalf("expected component enabled initially")
	}
	a.toggleCommunityComponentEnabled(sc)
	scAfter, _ := a.store.Script(sc.ID)
	if a.isCommunityComponentEnabled(scAfter) {
		t.Fatalf("expected component disabled after toggle")
	}
	a.toggleCommunityComponentEnabled(scAfter)
	scRe, _ := a.store.Script(sc.ID)
	if !a.isCommunityComponentEnabled(scRe) {
		t.Fatalf("expected component re-enabled after second toggle")
	}
}

func TestMarketFixScreenshots(t *testing.T) {
	if os.Getenv("MARKET_FIX_SHOTS") == "" {
		t.Skip("set MARKET_FIX_SHOTS=1 to generate screenshots into ~/workspace/proactivity/")
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(homeDir, "workspace", "proactivity")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeShot := func(name string, tt *ui.Tester) {
		t.Helper()
		img := tt.Image()
		if img == nil {
			t.Fatalf("nil image for %s", name)
		}
		p := filepath.Join(outDir, name)
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		t.Logf("saved %s", p)
	}

	goldV1 := `export function meta() { return { name: "实时金价看板", version: "1.0.0", icon: "coins", sources: {} }; }
export function render() { return { title: "实时金价", big: "¥628.4", sub: "沪金主力 · v1.0.0", lines: ["涨跌 +0.82%"], chart: null }; }`
	goldV2 := `export function meta() { return { name: "实时金价看板", version: "1.2.0", icon: "coins", sources: {} }; }
export function render() { return { title: "实时金价", big: "¥635.8", sub: "沪金主力 · v1.2.0", lines: ["涨跌 +1.18%", "新增盘中提醒"], chart: null }; }`
	pingV1 := `<bar protocol-version="0" version="1.0.0" id="comm-ping-pro" title="网络延迟 Pro" category="network" icon="activity" description="状态栏实时延迟监控" refresh="30s">
  <script><![CDATA[
    export default { render() { return { tray: { title: "18ms", icon: "lucide:activity" }, panel: h("Column", { padding: 12, gap: 6 }, [h("Text", {}, "延迟 18ms · 丢包 0%")]) }; } };
  ]]></script>
</bar>`
	pingV2 := `<bar protocol-version="0" version="1.3.0" id="comm-ping-pro" title="网络延迟 Pro" category="network" icon="activity" description="状态栏实时延迟监控（支持多节点）" refresh="30s">
  <script><![CDATA[
    export default { render() { return { tray: { title: "14ms", icon: "lucide:activity" }, panel: h("Column", { padding: 12, gap: 6 }, [h("Text", {}, "延迟 14ms · 多节点健康 · v1.3.0")]) }; } };
  ]]></script>
</bar>`
	weatherV1 := `export function meta() { return { name: "极简天气卡", version: "2.1.0", icon: "sun", sources: {} }; }
export function render() { return { title: "北京天气", big: "12°", sub: "晴 · 空气优", lines: ["湿度 38%"], chart: null }; }`
	rateV1 := `export function meta() { return { name: "美元汇率", version: "1.0.0", icon: "globe", sources: {} }; }
export function render() { return { title: "USD/CNY", big: "7.24", sub: "离岸汇率", lines: [], chart: null }; }`

	widgets := []community.Widget{
		{ID: "gold-pro", Kind: "js", Name: "实时金价看板", Version: "1.2.0", Author: "ScriptBoard 官方", Category: "finance", Icon: "coins", Description: "实时追踪黄金价格与盘中波动，v1.2.0 新增价格提醒", Permissions: []string{"network"}, SHA256: sourceSHA256(goldV2)},
		{ID: "comm-ping-pro", Kind: "bar", Name: "网络延迟 Pro", Version: "1.3.0", Author: "网络极客", Category: "network", Icon: "activity", Description: "状态栏实时延迟监控，支持多节点切换与丢包统计", Permissions: []string{"network"}, SHA256: sourceSHA256(pingV2)},
		{ID: "mini-weather", Kind: "js", Name: "极简天气卡", Version: "2.1.0", Author: "天气实验室", Category: "life", Icon: "sun", Description: "轻量本地天气卡片与空气质量指数", Permissions: []string{"network"}, SHA256: sourceSHA256(weatherV1)},
		{ID: "usd-rate", Kind: "js", Name: "美元汇率", Version: "1.0.0", Author: "金融小助手", Category: "finance", Icon: "globe", Description: "离岸人民币实时汇率追踪", Permissions: []string{"network"}, SHA256: sourceSHA256(rateV1)},
	}
	details := map[string]community.WidgetDetail{
		"gold-pro":      {Manifest: widgets[0], Source: goldV2, Changelog: "## v1.2.0\n- 新增盘中价格波动提醒\n- 优化缓存命中率与渲染帧率\n\n## v1.0.0\n- 首次发布", GitHubURL: "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/gold-pro"},
		"comm-ping-pro": {Manifest: widgets[1], Source: pingV2, Changelog: "## v1.3.0\n- 支持多节点延迟并发测速\n- 修复丢包率显示异常", GitHubURL: "https://github.com/mcxen/ScriptBoard-Market/tree/main/widgets/comm-ping-pro"},
		"mini-weather":  {Manifest: widgets[2], Source: weatherV1},
		"usd-rate":      {Manifest: widgets[3], Source: rateV1},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		switch {
		case r.URL.Path == "/api/market/index":
			_ = json.NewEncoder(w).Encode(community.IndexResponse{Version: 1, Repo: "mcxen/ScriptBoard-Market", Widgets: widgets})
		case strings.HasPrefix(r.URL.Path, "/api/market/widgets/"):
			id := strings.TrimPrefix(r.URL.Path, "/api/market/widgets/")
			if d, ok := details[id]; ok {
				_ = json.NewEncoder(w).Encode(d)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	a := newTestApp(t)
	a.set.Offline = false
	a.set.CommunityURL = srv.URL

	// Pre-install: gold-pro (v1.0.0, updatable), comm-ping-pro (v1.0.0, updatable), mini-weather (v2.1.0, up-to-date).
	_, _, _ = a.saveCommunityWidget(community.WidgetDetail{Manifest: community.Widget{ID: "gold-pro", Kind: "js", Name: "实时金价看板", Version: "1.0.0", SHA256: sourceSHA256(goldV1)}, Source: goldV1})
	_, _, _ = a.saveCommunityWidget(community.WidgetDetail{Manifest: community.Widget{ID: "comm-ping-pro", Kind: "bar", Name: "网络延迟 Pro", Version: "1.0.0", SHA256: sourceSHA256(pingV1)}, Source: pingV1})
	_, _, _ = a.saveCommunityWidget(community.WidgetDetail{Manifest: community.Widget{ID: "mini-weather", Kind: "js", Name: "极简天气卡", Version: "2.1.0", SHA256: sourceSHA256(weatherV1)}, Source: weatherV1})
	// Simulate an inline error feedback on comm-ping-pro before update-all so screenshot shows per-item feedback too.
	a.setCommItemFeedback("comm-ping-pro", "error", "网络超时，点击「更新」重试")

	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "社区")
	settle(tt)
	settle(tt)
	writeShot("market-fix-catalog-updatable.png", tt)

	// Screenshot 2: /edit component manager showing bridged "可更新" & "社区" badges.
	click(t, tt, "组件管理")
	settle(tt)
	settle(tt)
	writeShot("market-fix-edit-bridge.png", tt)

	// Screenshot 3: Community detail page for updatable widget with version diff & changelog button.
	a.openCommunityDetailPage("gold-pro")
	settle(tt)
	settle(tt)
	writeShot("market-fix-detail-updatable.png", tt)

	// Screenshot 4: Back to /community, trigger Update All -> all badges flip to 已最新 + success toast!
	a.router.Replace("/community")
	settle(tt)
	a.updateAllCommunityWidgets()
	settle(tt)
	settle(tt)
	writeShot("market-fix-after-update-all.png", tt)

	// Screenshot 5: Settings -> Data tab with per-category cache breakdown & clear buttons.
	_ = a.cache.Put("https://api.example.com/gold", []byte(`{"price":635.8,"pad":"`+strings.Repeat("x", 18000)+`"}`), a.now())
	_ = os.MkdirAll(a.barImageCacheDir(), 0o755)
	_ = os.WriteFile(filepath.Join(a.barImageCacheDir(), "cover.img"), make([]byte, 420*1024), 0o644)
	_ = a.store.SaveFeed(feed.Source{ID: "gold-feed", Name: "金价数据源"})
	for i := 0; i < 40; i++ {
		_ = a.samples.Append("gold-feed", feed.Sample{T: a.now().Add(-time.Duration(i) * time.Hour).UnixMilli(), Values: []float64{630 + float64(i)*0.1}})
	}
	stTT := ui.NewTester(a.settingsView, 780, 720)
	settle(stTT)
	click(t, stTT, "数据")
	settle(stTT)
	settle(stTT)
	writeShot("market-fix-settings-cache.png", stTT)
}
