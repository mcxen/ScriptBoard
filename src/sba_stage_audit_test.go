package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

func TestSBADeclaredWindowsRestrictStageAndRefuseForcedDetail(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Bundled sb-status declares presentation.windows = ["menuBar", "panel", "home"].
	status, ok := a.store.Script(boardStatusID)
	if !ok {
		t.Fatal("missing bundled sb-status")
	}
	for _, allowed := range []string{"home", "menubar", "panel"} {
		if reason := a.componentSurfaceReason(status, allowed); reason != "" {
			t.Fatalf("sb-status should allow %s, got %q", allowed, reason)
		}
	}
	for _, forbidden := range []string{"desktop", "dock", "detail"} {
		if reason := a.componentSurfaceReason(status, forbidden); reason == "" {
			t.Fatalf("sb-status should disallow %s, got empty reason", forbidden)
		}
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
	for _, forbidden := range []string{"desktop", "dock", "detail"} {
		out, _ := stageOutletFor(forbidden)
		if _, exists := tt.AccessNamed(fmt.Sprintf(tr("预览：%s"), tr(out.label))); exists {
			t.Fatalf("disallowed SBA surface tab %q appeared on stage", forbidden)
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

	// 2. Native Rhythm SBA declares ["menuBar", "panel", "detail"] — no home/desktop/dock.
	rhythm := installPreviewExample(t, a, rhythmContents(t))
	for _, allowed := range []string{"menubar", "panel", "detail"} {
		if reason := a.componentSurfaceReason(rhythm, allowed); reason != "" {
			t.Fatalf("rhythm SBA should allow %s, got %q", allowed, reason)
		}
	}
	for _, forbidden := range []string{"home", "desktop", "dock"} {
		if reason := a.componentSurfaceReason(rhythm, forbidden); reason == "" {
			t.Fatalf("rhythm SBA should disallow %s, got empty reason", forbidden)
		}
	}
	if !a.detailAvailable(rhythm) {
		t.Fatal("rhythm SBA should allow detail view")
	}
}

func TestSBADetailCapabilitiesRollbackDesktopAndDockSettings(t *testing.T) {
	a := newTestApp(t)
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
	requireText(t, tt, tr("SBA 组件包"))
	requireText(t, tt, tr("已适配展示位置："))
	requireText(t, tt, tr("删除组件"))
	requireText(t, tt, tr("回退到上一版"))
	requireText(t, tt, tr("浮动面板模式"))
	requireText(t, tt, tr("鼠标穿透"))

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

	// Dock inspector: editable shortcut key.
	stageClick(t, tt, "dock")
	requireText(t, tt, tr("快捷键组合"))
	if err := tt.Focus(tr("快捷键") + " · " + tr("快捷键组合")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	tt.Type("Alt+K")
	settle(tt)
	if got := a.set.Placement(sc.ID, sc.IsBar()).ShortcutKey; got != "Alt+K" {
		t.Fatalf("ShortcutKey = %q, want Alt+K", got)
	}

	// One-click rollback from UI button restores v1.0.0.
	click(t, tt, tr("数据源与权限"))
	click(t, tt, tr("回退到上一版"))
	rolled, ok := a.installedCommunityScript("waterlog-example")
	if !ok || rolled.CommunityVersion != "1.0.0" {
		t.Fatalf("rollback failed, version = %q", rolled.CommunityVersion)
	}

	// Built-in .bar restore works too.
	ping, ok := a.store.Script("sb-ping")
	if !ok || !a.canRestoreBuiltin(ping) {
		t.Fatal("sb-ping should be restorable as a built-in .bar")
	}
	origPing := ping.Source
	ping.Source = strings.Replace(origPing, "Ping Monitor", "Edited Ping", 1)
	if err := a.store.SaveScript(ping); err != nil {
		t.Fatal(err)
	}
	if !a.restoreComponent(ping) {
		t.Fatal("restoreComponent failed for sb-ping")
	}
	restoredPing, _ := a.store.Script("sb-ping")
	if restoredPing.Source != origPing {
		t.Fatalf("sb-ping source was not restored to bundled version (status=%q, orig=%d, got=%d)", a.status, len(origPing), len(restoredPing.Source))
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
	requireText(t, tt, tr("停靠到侧栏"))
	requireText(t, tt, tr("清理缓存"))
	requireText(t, tt, tr("删除组件"))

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

	// 3. SBA filter in component list isolates SBA packages.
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
