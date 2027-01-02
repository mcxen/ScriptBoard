package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComponentDirectoryMultiRowAndUnifiedDetailSettings(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t, "fx", "sb-ping")
	seedOptionalBuiltin(t, a, "weight")
	seedOptionalBuiltin(t, a, "weather")
	t.Cleanup(a.closeBarInstances)

	tt := ui.NewTester(a.view, 1320, 1020)
	settle(tt)

	// 1. Clicking "组件" opens the multi-row, multi-section directory (/edit)
	// showing every widget without cramping the editor form beside it.
	click(t, tt, "组件")
	if a.router.Path() != "/edit" {
		t.Fatalf("path = %q, want /edit", a.router.Path())
	}
	for _, want := range []string{"金融行情", "生活与天气", "网络与监控", "数据表", "实时汇率", "七日天气", trMeta("Ping Monitor"), "体重数据", "菜单栏"} {
		requireText(t, tt, want)
	}
	absent(t, tt, "编辑脚本", "保存")
	savePNG(t, tt, "36-component-list-light")

	// Dark mode visual check on the component directory.
	setThemeMode(themeDark)
	settle(tt)
	savePNG(t, tt, "36-component-list-dark")
	setThemeMode(themeLight)
	settle(tt)

	// 2. Clicking a .bar widget opens its dedicated detail settings screen (/edit/{id})
	// with unified Basics/Placements/Source tabs and live panel preview.
	click(t, tt, trMeta("Ping Monitor"))
	if a.router.Path() != "/edit/sb-ping" {
		t.Fatalf("path after clicking Ping Monitor = %q, want /edit/sb-ping", a.router.Path())
	}
	requireText(t, tt, trMeta("Ping Monitor"))
	requireText(t, tt, "配置")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "启用组件")
	requireText(t, tt, "首页卡片")
	requireText(t, tt, "数据源与权限")
	savePNG(t, tt, "36-component-detail-bar")

	// Switch to 源码 tab inside /edit/sb-ping cleanly.
	click(t, tt, "源码")
	requireText(t, tt, "组件源码")

	// 3. Navigate back to /edit and click a menubar JS script -> opens /edit/fx
	// with BOTH script editing AND menu bar / dock placement + Menu panel preview.
	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("expected Back to return to /edit, got %q", a.router.Path())
	}
	click(t, tt, "实时汇率")
	if a.router.Path() != "/edit/fx" {
		t.Fatalf("path after clicking 实时汇率 = %q, want /edit/fx", a.router.Path())
	}
	requireText(t, tt, "实时汇率")
	requireText(t, tt, "显示位置")
	requireText(t, tt, tr("应用内面板"))
	stageClick(t, tt, "panel")
	savePNG(t, tt, "36-component-detail-menubar-script")

	// 4. English parity across /edit and /edit/{id} with zero leaked Chinese text.
	setLang(langEN)
	a.invalidateAll()
	settle(tt)
	requireStageSelection(t, tt, "panel")
	requireText(t, tt, "Display locations")
	requireText(t, tt, tr("应用内面板"))
	onlyEnglish(t, tt, "component-detail:menubar-script")

	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("expected Back in EN to return to /edit, got %q", a.router.Path())
	}
	requireText(t, tt, tr("组件"))
	requireText(t, tt, tr("Finance & markets"))
	absent(t, tt, "Placement matrix")
	onlyEnglish(t, tt, "component-directory")
}

func TestEditorProgressiveDisclosureSourceSpaceAndDirectDelete(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t, "fx")
	t.Cleanup(a.closeBarInstances)

	// Built-in menubar script: secondary controls are collapsed by default;
	// switching to 源码 tab hides form clutter to give the code editor clean space.
	tt := ui.NewTester(a.view, 1320, 960)
	a.router.Push("/edit/fx")
	settle(tt)
	requireText(t, tt, "显示位置")
	requireText(t, tt, "组件参数")
	click(t, tt, "源码")
	click(t, tt, "可视化")
	requireText(t, tt, "卡片显示")
	requireText(t, tt, "高级设置")
	absent(t, tt, "卡片标题行", "操作按钮", "适用平台", "左侧栏", "未保存 Cookie")

	// Expanding 卡片显示 reveals layout controls on demand.
	click(t, tt, "卡片显示")
	requireText(t, tt, "卡片标题行")
	requireText(t, tt, "操作按钮")

	// Switching from the visual author to the code editor hides unrelated settings.
	click(t, tt, "源码")
	requireText(t, tt, "组件源码")
	absent(t, tt, "显示在总览", "卡片显示", "显示位置", "适用平台")
	savePNG(t, tt, "36-component-detail-source")

	// Secondary and destructive actions share the toolbar menu.
	// and two-click confirmation deletes the script and returns to /edit.
	a.router.Push("/edit")
	settle(tt)
	click(t, tt, "新建组件")
	click(t, tt, "新建 SBA 组件")
	id := a.draft.ID
	click(t, tt, "保存")
	if sc, ok := a.store.Script(id); !ok || !a.canDelete(sc) {
		t.Fatalf("new component was not saved as user authoring: %q", id)
	}
	click(t, tt, "更多操作")
	requireText(t, tt, "删除")
	click(t, tt, "删除")
	requireText(t, tt, "确认删除")
	click(t, tt, "确认删除")
	if _, ok := a.store.Script(id); ok {
		t.Fatalf("expected user script %q to be deleted after confirmation", id)
	}
	if a.router.Path() != "/edit" {
		t.Fatalf("expected redirect to /edit after delete, got %q", a.router.Path())
	}
}

func TestComponentPagesPreserveScrollOnBump(t *testing.T) {
	a := newTestApp(t, "sb-ping")
	t.Cleanup(a.closeBarInstances)
	seedOptionalBuiltin(t, a, "weight")

	tt := ui.NewTester(a.view, 960, 480)
	settle(tt)

	// 1. /edit component directory preserves scroll offset across background bumps.
	a.router.Push("/edit")
	settle(tt)
	tt.Scroll(ui.Point{X: 520, Y: 260}, 0, 260)
	settle(tt)
	listScroll := a.scrollState("edit:list")
	listY := listScroll.Y()
	if listY <= 0 {
		t.Fatalf("expected /edit to scroll down, got Y=%v (maxY=%v)", listY, listScroll.MaxY())
	}
	a.bump()
	settle(tt)
	a.bump()
	settle(tt)
	if got := listScroll.Y(); got != listY {
		t.Fatalf("/edit scroll jumped after bump: got Y=%v, want %v", got, listY)
	}

	// Parameters and access shortcuts scroll the current settings pane. A
	// regular bump must not reset the user's position, including from a legacy link.
	for _, loc := range []string{"/edit/sb-ping", "/bar/sb-ping"} {
		a.router.Push(loc)
		settle(tt)
		scroll := a.scrollState("stage:sb-ping:false")
		scroll.ScrollTo(0, 0)
		settle(tt)
		click(t, tt, "数据源与权限")
		y := scroll.Y()
		if y <= 0 {
			t.Fatalf("%s: graph node did not lead to access controls", loc)
		}
		a.bump()
		settle(tt)
		if got := scroll.Y(); got != y {
			t.Fatalf("stage scroll jumped from %v to %v", y, got)
		}
	}
	// 4. /full/{id} full view preserves scroll across live bumps.
	a.router.Push("/full/weight")
	settle(tt)
	tt.Scroll(ui.Point{X: 520, Y: 260}, 0, 180)
	settle(tt)
	fullScroll := a.scrollState("full:weight:0")
	fullY := fullScroll.Y()
	if fullY <= 0 {
		t.Fatalf("expected /full/weight to scroll down, got Y=%v (maxY=%v)", fullY, fullScroll.MaxY())
	}
	a.bump()
	settle(tt)
	if got := fullScroll.Y(); got != fullY {
		t.Fatalf("/full/weight scroll jumped after bump: got Y=%v, want %v", got, fullY)
	}
}
