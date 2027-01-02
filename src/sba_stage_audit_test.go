package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestSBADeclaredWindowsRestrictStageAndRefuseForcedDetail(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Bundled sb-status v1.1.0 declares presentation.windows = ["menuBar", "panel", "home", "desktop"].
	status, ok := a.store.Script(boardStatusID)
	if !ok {
		t.Fatal("missing bundled sb-status")
	}
	for _, allowed := range []string{"home", "menubar", "panel", "desktop"} {
		if reason := a.componentSurfaceReason(status, allowed); reason != "" {
			t.Fatalf("sb-status should allow %s, got %q", allowed, reason)
		}
	}
	if reason := a.componentSurfaceReason(status, "detail"); reason == "" {
		t.Fatal("sb-status should disallow detail, got empty reason")
	}
	if a.detailAvailable(status) {
		t.Fatal("sb-status must not advertise detail view")
	}

	// Deep-linking ?surface=detail on an SBA without detail lands on its primary allowed surface.
	tt := ui.NewTester(a.view, 1280, 900)
	a.router.Push(componentEditorURL(status.ID, "detail"))
	settle(tt)
	if got, _ := a.stageLocation(status); got != "panel" {
		t.Fatalf("sb-status ?surface=detail resolved to %q, want panel", got)
	}
	if out, ok := stageOutletFor("detail"); ok {
		if _, exists := tt.AccessNamed(fmt.Sprintf(tr("预览：%s"), tr(out.label))); exists {
			t.Fatal("disallowed SBA surface tab detail appeared on stage")
		}
	}

	// Direct /full/{id} does not force-open an enlarged panel for sb-status.
	a.router.Push("/full/" + status.ID)
	settle(tt)
	requireText(t, tt, tr("此组件未适配详情视图"))
	requireText(t, tt, tr("前往组件设置"))

	// Tray menu omits "打开组件详情" and openTrayDetail routes to settings instead of detail hook.
	menu := a.barTrayMenu(status.ID, nil, false)
	for _, it := range menu.Items() {
		if it.Label == tr("打开组件详情") {
			t.Fatal("barTrayMenu should omit detail item when detail is unsupported")
		}
	}
	hookCalled := false
	a.openDetailHook = func(string) { hookCalled = true }
	a.openTrayDetail(status.ID)
	if hookCalled || a.router.Path() != "/edit/"+status.ID {
		t.Fatalf("openTrayDetail should route to editor when detail unsupported: hook=%v path=%q", hookCalled, a.router.Path())
	}

	// 2. Native Rhythm SBA declares ["menuBar", "panel", "detail"] — no home/desktop.
	rhythm := installPreviewExample(t, a, rhythmContents(t))
	for _, allowed := range []string{"menubar", "panel", "detail"} {
		if reason := a.componentSurfaceReason(rhythm, allowed); reason != "" {
			t.Fatalf("rhythm SBA should allow %s, got %q", allowed, reason)
		}
	}
	for _, forbidden := range []string{"home", "desktop"} {
		if reason := a.componentSurfaceReason(rhythm, forbidden); reason == "" {
			t.Fatalf("rhythm SBA should disallow %s, got empty reason", forbidden)
		}
	}
	if !a.detailAvailable(rhythm) {
		t.Fatal("rhythm SBA should allow detail view")
	}
}

func TestSBADetailCapabilitiesRollbackAndDesktopSettings(t *testing.T) {
	a := newTestApp(t, "sb-ping")
	t.Cleanup(a.closeBarInstances)

	b, err := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if err != nil {
		t.Fatal(err)
	}
	b.Detail.SBA.Manifest.Version = "1.0.0"
	v1Raw, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.importWidgetZipBytes(v1Raw); err != nil {
		t.Fatal(err)
	}
	b.Detail.SBA.Manifest.Version = "1.1.0"
	b.Detail.SBA.ProviderSource = strings.ReplaceAll(b.Detail.SBA.ProviderSource, "const cups = 3", "const cups = 4")
	v2Raw, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.importWidgetZipBytes(v2Raw); err != nil {
		t.Fatal(err)
	}
	sc, ok := a.installedCommunityScript("waterlog-example")
	if !ok || sc.CommunityVersion != "1.1.0" || sc.SBAPrevious == "" {
		t.Fatalf("expected v1.1.0 with previous archive, got %+v", sc)
	}

	// Desktop inspector: Panel, ClickThrough, and reset position.
	tt := ui.NewTester(a.view, 1280, 960)
	a.router.Push(componentEditorURL(sc.ID, "desktop"))
	settle(tt)
	requireText(t, tt, tr("存储与更新"))
	requireText(t, tt, tr("包详情"))
	click(t, tt, tr("数据源与权限"))
	click(t, tt, tr("包详情"))
	requireText(t, tt, tr("支持位置"))
	click(t, tt, tr("包详情"))
	requireText(t, tt, tr("回退到上一版"))
	requireText(t, tt, tr("浮动面板模式"))
	requireText(t, tt, tr("鼠标穿透"))
	click(t, tt, tr("更多操作"))
	requireText(t, tt, tr("删除"))
	click(t, tt, tr("更多操作"))

	clickSwitch := func(name string) {
		t.Helper()
		settle(tt)
		for _, n := range tt.Access().Nodes {
			if n.Label == name && (n.Role == ui.RoleSwitch || n.Role == ui.RoleCheckBox) {
				tt.ClickAt(ui.Point{X: float32(n.Bounds.X + n.Bounds.W/2), Y: float32(n.Bounds.Y + n.Bounds.H/2)})
				settle(tt)
				return
			}
		}
		t.Fatalf("no switch labeled %q", name)
	}
	cfg := a.desktopWidgetOf(sc.ID)
	cfg.HasXY, cfg.X, cfg.Y = true, 120, 240
	a.setDesktopWidget(sc.ID, cfg)
	settle(tt)
	clickSwitch(tr("浮动面板模式"))
	clickSwitch(tr("鼠标穿透"))
	click(t, tt, tr("重置窗口位置"))
	afterDesk := a.desktopWidgetOf(sc.ID)
	if !afterDesk.Panel || !afterDesk.ClickThrough || afterDesk.HasXY {
		t.Fatalf("desktop controls did not persist: %+v", afterDesk)
	}

	// One-click rollback from UI button restores v1.0.0.
	click(t, tt, tr("数据源与权限"))
	click(t, tt, tr("回退到上一版"))
	rolled, ok := a.installedCommunityScript("waterlog-example")
	if !ok || rolled.CommunityVersion != "1.0.0" {
		t.Fatalf("rollback failed, version = %q", rolled.CommunityVersion)
	}

	// Built-in .bar / SBA restore works for sb-ping and sb-weather.
	for _, id := range []string{"sb-ping", "sb-weather"} {
		orig, ok := a.store.Script(id)
		if !ok || !a.canRestoreBuiltin(orig) || orig.SBAPackage == "" {
			t.Fatalf("%s should be a restorable built-in SBA", id)
		}
		savedSrc := orig.Source
		orig.Source = strings.Replace(savedSrc, orig.Name, "Edited "+orig.Name, 1)
		if err := a.store.SaveScript(orig); err != nil {
			t.Fatal(err)
		}
		if !a.restoreComponent(orig) {
			t.Fatalf("restoreComponent failed for %s", id)
		}
		restored, _ := a.store.Script(id)
		if restored.Source != savedSrc {
			t.Fatalf("%s source was not restored to bundled version", id)
		}
	}
}

func TestComponentListQuickMenuDeleteAndCompactStageDelete(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	sc := store.Script{
		ID:     "user-removable",
		Name:   "Removable Widget",
		Home:   true,
		Origin: store.OriginUser,
		Source: `export function meta(){return {name:"Removable Widget",menubar:true}}; export function render(){return {title:"Removable",big:"9"}}`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}

	// 1. Compact detail page shows delete button in Config mode (not only Source mode).
	a.router.Push(componentEditorURL(sc.ID, "home"))
	compactTT := ui.NewTester(a.view, 390, 844)
	settle(compactTT)
	if _, ok := compactTT.AccessNamed(tr("删除")); !ok {
		t.Fatal("compact config mode is missing the delete button")
	}
	requireText(t, compactTT, tr("删除组件"))

	// 2. Desktop component list card exposes visible quick-action menu ("…") with full controls and Delete.
	a.editorSearch = "Removable"
	a.router.Push("/edit")
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	click(t, tt, fmt.Sprintf(tr("更多操作：%s"), sc.Name))
	requireText(t, tt, tr("启用组件"))
	requireText(t, tt, tr("固定到桌面"))
	requireText(t, tt, tr("清理缓存"))
	requireText(t, tt, tr("删除组件"))
	absent(t, tt, tr("停靠到侧栏"))

	// Toggle master enabled right from the list quick menu.
	click(t, tt, tr("启用组件"))
	if a.componentSurfaceOn(sc, "master") {
		t.Fatal("quick menu did not disable component")
	}

	// Re-open menu and delete component through confirmation dialog.
	click(t, tt, fmt.Sprintf(tr("更多操作：%s"), sc.Name))
	click(t, tt, tr("删除组件"))
	if !a.deleteOpen || a.deleteConfirmID != sc.ID {
		t.Fatal("delete confirmation dialog did not open from list quick menu")
	}
	click(t, tt, tr("确认删除"))
	if _, stillExists := a.store.Script(sc.ID); stillExists {
		t.Fatal("component still exists after confirming delete")
	}

	// 3. SBA filter in component list isolates SBA packages (sb-weather, sb-status).
	a.editorSearch = ""
	a.editorKind = 5
	filtered := a.filteredComponents()
	if len(filtered) == 0 {
		t.Fatal("SBA filter returned no components (expected bundled sb-status)")
	}
	for _, item := range filtered {
		if item.SBAPackage == "" {
			t.Fatalf("SBA filter included non-SBA component %s", item.ID)
		}
	}
}

func TestUpgradedBuiltinsAndDeadSurfaceRemoval(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Fresh install omits retired/optional demo built-ins.
	for _, removed := range []string{"weight", "weather", "goldk", "weight-data", "gold-data"} {
		if _, ok := a.store.Script(removed); ok {
			t.Fatalf("fresh install should not pre-install %q", removed)
		}
	}

	// 2. Check both default SBAs and the optional Ping Monitor.
	seedOptionalBuiltin(t, a, "sb-ping")
	for _, tc := range []struct {
		id      string
		version string
		home    bool
		detail  bool
	}{
		{"sb-weather", "1.1.0", true, true},
		{"sb-ping", "1.3.0", true, true},
		{boardStatusID, "1.1.1", false, false},
	} {
		sc, ok := a.store.Script(tc.id)
		if !ok {
			t.Fatalf("missing upgraded built-in %q", tc.id)
		}
		if sc.SBAPackage == "" {
			t.Fatalf("%q should be packaged as SBA", tc.id)
		}
		def, err := bar.Parse(sc.Source)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.id, err)
		}
		if def.Version != tc.version {
			t.Fatalf("%q version = %q, want %q", tc.id, def.Version, tc.version)
		}
		if sc.Home != tc.home {
			t.Fatalf("%q Home = %v, want %v", tc.id, sc.Home, tc.home)
		}
		if got := a.detailAvailable(sc); got != tc.detail {
			t.Fatalf("%q detailAvailable = %v, want %v", tc.id, got, tc.detail)
		}
	}

	// 3. Upgraded cal v1.1.0 supports menubar and renders cleanly across all 4 languages.
	calSc, ok := a.store.Script("cal")
	if !ok {
		t.Fatal("missing built-in cal")
	}
	for _, lang := range []string{langZH, langEN, langJA, langRU} {
		setLang(lang)
		meta, err := a.metaOf(calSc)
		if err != nil {
			t.Fatalf("cal meta (%s): %v", lang, err)
		}
		if meta.Version != "1.1.0" || !meta.Menubar {
			t.Fatalf("cal meta (%s) = {Version:%q Menubar:%v}, want 1.1.0 + menubar=true", lang, meta.Version, meta.Menubar)
		}
		res, err := a.execute(calSc, nil)
		if err != nil {
			t.Fatalf("cal execute (%s): %v", lang, err)
		}
		if res.MenuBar == nil || strings.TrimSpace(res.MenuBar.Title) == "" {
			t.Fatalf("cal (%s) missing menubar title: %+v", lang, res.MenuBar)
		}
		if lang == langEN || lang == langRU {
			if cjk.MatchString(res.MenuBar.Title) || cjk.MatchString(res.Title) {
				t.Fatalf("cal (%s) leaked CJK text: title=%q menubar=%q", lang, res.Title, res.MenuBar.Title)
			}
		}
	}
	setLang(langZH)

	// 4. Retired sidebar dock UI is absent; the desktop floating capsule is supported.
	for _, o := range stageOutlets {
		if o.key == "dock" {
			t.Fatal("stageOutlets must not include removed dock outlet")
		}
	}
	stWin := ui.NewTester(a.settingsView, 780, 640)
	settle(stWin)
	requireText(t, stWin, "桌面悬浮条")
	absent(t, stWin, "停靠栏")

	a.router.Push(componentEditorURL("sb-weather", "panel"))
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	absent(t, tt, "停靠栏", "左侧栏", "右侧栏", "底部栏")

	// 5. Upgrading an existing v1.0.0 sb-weather SBA placeholder refreshes CommunityVersion to 1.1.0 and preserves Home.
	if err := a.store.DeleteScript("sb-weather"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SaveScript(store.Script{
		ID:               "sb-weather",
		Name:             "Weather",
		Kind:             store.KindBar,
		Origin:           store.OriginBuiltin,
		Source:           bar.BuiltinWeatherBar,
		Home:             false,
		SBAPackage:       "legacy-v100-sba",
		CommunityVersion: "1.0.0",
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinBars(); err != nil {
		t.Fatal(err)
	}
	upgradedWeather, ok := a.store.Script("sb-weather")
	if !ok {
		t.Fatal("missing upgraded sb-weather")
	}
	if upgradedWeather.CommunityVersion != "1.1.0" {
		t.Fatalf("upgraded sb-weather CommunityVersion = %q, want %q", upgradedWeather.CommunityVersion, "1.1.0")
	}
	if upgradedWeather.SBAPackage == "" || upgradedWeather.SBAPackage == "legacy-v100-sba" {
		t.Fatalf("upgraded sb-weather SBAPackage = %q, expected refreshed SBA package", upgradedWeather.SBAPackage)
	}
	if upgradedWeather.Home {
		t.Fatal("upgraded sb-weather should preserve existing Home=false")
	}
}

func TestRetiredBuiltinsAutoCleanupPreservesEdits(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// Seed unmodified retired scripts (goldk, legacy weather) + empty built-in gold-data table.
	for _, id := range []string{"goldk", "weather"} {
		var src string
		for _, b := range engine.Builtins() {
			if b.ID == id {
				src = b.Source
				break
			}
		}
		if src == "" {
			t.Fatalf("missing embedded source for %q", id)
		}
		if err := a.store.SaveScript(store.Script{
			ID: id, Name: id, Source: src, Home: true, Origin: store.OriginBuiltin,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.store.SaveScript(store.Script{
		ID: "gold-data", Name: "金价数据", Kind: store.KindTable, Origin: store.OriginBuiltin,
		Table: &store.Table{Metric: "gold", Columns: []string{"时间", "价格"}},
	}); err != nil {
		t.Fatal(err)
	}

	if err := a.ensureBuiltins(); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinTables(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"goldk", "weather", "gold-data"} {
		if _, ok := a.store.Script(id); ok {
			t.Fatalf("unmodified retired built-in %q should be auto-cleaned on startup", id)
		}
	}

	// User-edited goldk and populated gold-data must be preserved across startup.
	if err := a.store.SaveScript(store.Script{
		ID: "goldk", Name: "我的定制金价", Origin: store.OriginBuiltin,
		Source: `export function meta(){return {name:"我的定制金价",version:"1.1.1"}}; export function render(){return {title:"Gold",big:"700"}}`,
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SetSeries("gold", []engine.Point{{T: 1700000000000, V: 700}}); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SaveScript(store.Script{
		ID: "gold-data", Name: "金价数据", Kind: store.KindTable, Origin: store.OriginBuiltin,
		Table: &store.Table{Metric: "gold", Columns: []string{"时间", "价格"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltins(); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinTables(); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.store.Script("goldk"); !ok {
		t.Fatal("user-edited goldk should be preserved")
	}
	if _, ok := a.store.Script("gold-data"); !ok {
		t.Fatal("populated gold-data table should be preserved")
	}
}

func TestComponentManagerUIAndContextMenuPolish(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	setThemeMode(themeLight)

	weatherSc, ok := a.store.Script("sb-weather")
	if !ok {
		t.Fatal("missing bundled sb-weather")
	}
	weatherName := a.scriptDisplayName(weatherSc)

	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)

	// 1. /edit/{id} detail page deduplication: panel and detail surfaces omit
	// redundant inspector detail/duplicate/export buttons while keeping top-bar "详情".
	a.router.Push(componentEditorURL("sb-weather", "panel"))
	settle(tt)
	if _, ok := tt.AccessNamed(tr("详情")); !ok {
		t.Fatalf("expected top-bar %q button on /edit/sb-weather", tr("详情"))
	}
	absent(t, tt, tr("打开详情页"), tr("打开全屏详情"), tr("复制组件"), tr("导出源码"))
	click(t, tt, tr("更多操作"))
	requireText(t, tt, tr("还原内置版本"))
	click(t, tt, tr("更多操作"))
	savePNG(t, tt, "polish-edit-detail-weather")

	a.router.Push(componentEditorURL("sb-weather", "detail"))
	settle(tt)
	if _, ok := tt.AccessNamed(tr("详情")); !ok {
		t.Fatalf("expected top-bar %q button on /edit/sb-weather?surface=detail", tr("详情"))
	}
	absent(t, tt, tr("打开详情页"), tr("打开全屏详情"), tr("复制组件"), tr("导出源码"))

	// 2. /edit directory polish: expand/collapse all, search clear, empty reset,
	// and streamlined icon context menu on ecard-more:sb-weather.
	a.router.Push("/edit")
	settle(tt)
	savePNG(t, tt, "polish-edit-list-light")

	click(t, tt, tr("全部收起"))
	requireText(t, tt, tr("全部展开"))
	absent(t, tt, weatherName)
	click(t, tt, tr("全部展开"))
	requireText(t, tt, tr("全部收起"))
	requireText(t, tt, weatherName)

	a.editorSearch = "no-such-component-xyz"
	a.bump()
	settle(tt)
	requireText(t, tt, tr("没有匹配的组件"))
	if _, ok := tt.AccessNamed(tr("清除搜索")); !ok {
		t.Fatalf("expected search clear button %q when search is non-empty", tr("清除搜索"))
	}
	click(t, tt, tr("重置筛选"))
	if a.editorSearch != "" || a.editorKind != 0 {
		t.Fatalf("reset filter failed: search=%q kind=%d", a.editorSearch, a.editorKind)
	}
	absent(t, tt, tr("没有匹配的组件"))

	a.editorSearch = "Weather"
	a.bump()
	settle(tt)
	click(t, tt, tr("清除搜索"))
	if a.editorSearch != "" {
		t.Fatalf("clear search failed: search=%q", a.editorSearch)
	}
	if _, ok := tt.AccessNamed(tr("清除搜索")); ok {
		t.Fatalf("search clear button should hide once search is cleared")
	}

	click(t, tt, fmt.Sprintf(tr("更多操作：%s"), weatherName))
	requireText(t, tt, tr("编辑组件"))
	requireText(t, tt, tr("编辑源码"))
	requireText(t, tt, tr("启用组件"))
	requireText(t, tt, tr("显示在总览"))
	requireText(t, tt, tr("固定到桌面"))
	requireText(t, tt, tr("导出安装时的原包 (.sba)"))
	requireText(t, tt, tr("清理缓存"))
	requireText(t, tt, tr("创建副本"))
	requireText(t, tt, tr("还原内置版本"))
	absent(t, tt, tr("配置菜单栏"), tr("配置桌面悬浮窗"), tr("导出组件包 (.sba)"))
	if _, dupExport := tt.AccessNamed(tr("导出")); dupExport {
		t.Fatalf("unexpected duplicate %q menu item alongside .sba export", tr("导出"))
	}
	savePNG(t, tt, "polish-edit-card-menu")
	tt.Key(0, ui.KeyEscape)
	settle(tt)

	// 3. Home "/" with sb-weather context menu open: fixed checkmark labels.
	a.router.Push("/")
	settle(tt)
	if err := tt.RightClick(weatherName); err != nil {
		t.Fatalf("right click %q on Home: %v", weatherName, err)
	}
	settle(tt)
	requireText(t, tt, tr("固定到桌面"))
	absent(t, tt, tr("取消桌面固定"), tr("从菜单栏移除"))
	savePNG(t, tt, "polish-home-bar-menu")
}
