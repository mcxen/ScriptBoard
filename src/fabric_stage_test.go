package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func TestScriptDataCapCacheTracksKindAndSource(t *testing.T) {
	host := &app{}
	script := store.Script{ID: "example", Source: `export function data() {
		return {operations: {read: {kind: "source"}}}
	}`}
	check := func(wantData, wantUI bool) {
		t.Helper()
		decl, hasUI, pure := host.scriptDataCap(script)
		if (decl != nil) != wantData || hasUI != wantUI || pure == wantUI {
			t.Fatalf("kind=%q data=%v ui=%v pure=%v", script.Kind, decl != nil, hasUI, pure)
		}
	}
	check(true, false)
	script.Kind = store.KindBar
	check(false, true)
	script.Kind = ""
	check(true, false)
	script.Source += `; export function render() { return {} }`
	check(true, true)
	script.Kind = store.KindTable
	check(false, true)
}

func TestDataFabricStagePureDataAndDualMode(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Create and save a pure-data component via newDataComponent().
	a.newDataComponent()
	a.draft.Name = "内网设备桥接"
	a.saveDraft()
	pureID := a.draft.ID
	pureScript, _ := a.store.Script(pureID)

	// Pure-data component must never show on Home cards.
	for _, sc := range a.homeScripts() {
		if sc.ID == pureID {
			t.Fatalf("pure-data component %q should not appear on Home", pureID)
		}
	}

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)

	// 2. Verify in /edit: Data filter shows pure-data component with 纯数据 badge.
	a.router.Push("/edit")
	settle(tt)
	click(t, tt, "数据")
	settle(tt)
	requireText(t, tt, "内网设备桥接")
	requireText(t, tt, "纯数据")

	// 3. Open the pure-data component in the workbench Data preview:
	//    - Renders Data Fabric stage directly (no visual placement clutter)
	//    - Runs operation, caches items, filters locally, switches Table/JSON views
	a.router.Push(componentEditorURL(pureID, "data"))
	settle(tt)
	requireStageSelection(t, tt, "data")
	requireText(t, tt, "1 个操作")
	requireText(t, tt, "尚无缓存数据")
	requireText(t, tt, "数据详情")
	requireText(t, tt, "数据暴露")
	requireText(t, tt, "近期追踪")
	if a.stageSurfaceReason(pureScript, "desktop") == "" {
		t.Fatal("pure data accepted a desktop outlet")
	}

	// Run & cache the pure-data operation.
	click(t, tt, "运行并缓存")
	settle(tt)
	requireText(t, tt, "Edge Gateway")
	requireText(t, tt, "Media Bridge")
	requireText(t, tt, "Backup Relay")
	requireText(t, tt, "3 / 3")
	savePNG(t, tt, "40-fabric-pure-data-light")

	// Local instant filter narrows cached items without network I/O.
	click(t, tt, "筛选缓存条目…")
	tt.Type("Backup")
	settle(tt)
	requireText(t, tt, "Backup Relay")
	requireText(t, tt, "1 / 3")
	absent(t, tt, "Edge Gateway")
	click(t, tt, "清空筛选")
	settle(tt)

	// Switch sub-views: Table and JSON via icon buttons.
	click(t, tt, "表格视图")
	settle(tt)
	requireText(t, tt, "Edge Gateway")
	click(t, tt, "原始 JSON")
	settle(tt)
	requireText(t, tt, "Edge Gateway")
	click(t, tt, "条目视图")
	settle(tt)

	// Dark mode visual check on pure-data stage.
	setThemeMode(themeDark)
	settle(tt)
	savePNG(t, tt, "40-fabric-pure-data-dark")

	// English parity check on pure-data stage (zero leaked Chinese).
	setThemeMode(themeLight)
	setLang(langEN)
	a.invalidateAll()
	settle(tt)
	// Rename to English title for strict onlyEnglish verification.
	scPure, _ := a.store.Script(pureID)
	scPure.Name = "LAN Device Bridge"
	_ = a.store.SaveScript(scPure)
	a.router.Push("/edit")
	settle(tt)
	a.openEditor(pureID)
	a.router.Push(componentEditorURL(pureID, "data"))
	settle(tt)
	requireStageSelection(t, tt, "data")
	requireText(t, tt, "Data details")
	requireText(t, tt, "Data exposure")
	requireText(t, tt, "Recent traces")
	onlyEnglish(t, tt, "fabric-pure-data-en")

	// Switch back to ZH and verify dual-capability open-slum.bar.
	setLang(langZH)
	a.invalidateAll()
	settle(tt)

	slumPath := filepath.Join("..", "docs", "examples", "open-slum.bar")
	rawBar, err := os.ReadFile(slumPath)
	if err != nil {
		t.Fatalf("read open-slum.bar: %v", err)
	}
	sampleHTML := `<!doctype html><html><body>
<div>Generated at 2026-12-24T09:00:00Z | test</div>
<div class="site-card-header">
  <a class="site-card-title" href="libgen.html">Library Genesis</a>
  <span class="status-badge up">UP</span>
  <span>2 domains</span>
</div>
<ul>
  <li class="domain-item-dense"><a class="domain-link">libgen.is</a><span class="status-badge compact up">UP</span><span class="up"> </span></li>
  <li class="domain-item-dense"><a class="domain-link">libgen.st</a><span class="status-badge compact down">DOWN</span><span class="down"> </span></li>
</ul>
<div class="site-card-header">
  <a class="site-card-title" href="scihub.html">Sci-Hub</a>
  <span class="status-badge protected">PROTECTED</span>
  <span>1 domain</span>
</div>
<ul>
  <li class="domain-item-dense"><a class="domain-link">sci-hub.se</a><span class="status-badge compact protected">PROTECTED</span><span class="protected"> </span></li>
</ul>
</body></html>`
	a.client = &http.Client{
		Transport: testRoundTrip(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
				Body:       io.NopCloser(strings.NewReader(sampleHTML)),
			}, nil
		}),
	}
	a.set.Offline = false
	a.saveSettings()
	a.fabricSvc = nil // re-bind service with mocked HTTP client
	scBar, err := a.importBarSource(string(rawBar))
	if err != nil {
		t.Fatalf("import open-slum.bar: %v", err)
	}

	// Open dual-capability open-slum.bar in /bar/open-slum:
	// Default mode is Visual Preview, with [ 预览 | 数据 ] toggle in the top bar.
	a.router.Push(componentEditorURL(scBar.ID, "panel"))
	settle(tt)
	requireStageSelection(t, tt, "panel")
	requireText(t, tt, "数据工厂")

	// Flip to Data Fabric using the outlet in the graph.
	click(t, tt, "预览：数据工厂")
	settle(tt)
	requireText(t, tt, "snapshot")
	requireText(t, tt, "issues")

	// Run snapshot operation and verify declarative inspect metrics & items.
	click(t, tt, "运行并缓存")
	settle(tt)
	requireText(t, tt, "Library Genesis")
	requireText(t, tt, "Sci-Hub")
	requireText(t, tt, "可达域名")
	requireText(t, tt, "异常域名")
	savePNG(t, tt, "40-fabric-dual-slum-light")

	// Switch to issues transform operation (auto-fed from cached snapshot) and run.
	click(t, tt, "issues")
	settle(tt)
	click(t, tt, "运行并缓存")
	settle(tt)
	requireText(t, tt, "libgen.st")
	click(t, tt, "数据详情")
	requireText(t, tt, "libgen.st")
	absent(t, tt, "数据暴露", "近期追踪")
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.router.Path() != "/edit/"+scBar.ID {
		t.Fatalf("unexpected workbench return path %q", a.router.Path())
	}
	a.router.Push("/full/" + scBar.ID)
	settle(tt)
	click(t, tt, "数据详情")
	requireText(t, tt, "libgen.st")
	click(t, tt, "snapshot")
	requireText(t, tt, "Library Genesis")
	requireText(t, tt, "可达域名")
	savePNG(t, tt, "41-data-detail-bar")

	// Verify /edit/{id} for pure-data component opens cleanly with Data Fabric preview.
	a.router.Push(componentEditorURL(pureID, "data"))
	settle(tt)
	requireStageSelection(t, tt, "data")
	requireText(t, tt, "Edge Gateway")
	if a.stageSurfaceReason(pureScript, "home") == "" {
		t.Fatal("pure data accepted a Home outlet")
	}
	savePNG(t, tt, "40-fabric-edit-pure-data")

	// Compact phone viewport QA (390x844).
	tp := ui.NewTester(a.view, 390, 844)
	a.router.Push(componentEditorURL(scBar.ID, "panel"))
	settle(tp)
	savePNG(t, tp, "40-fabric-dual-phone")
}
