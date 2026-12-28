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
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	tt := ui.NewTester(a.view, 1320, 1020)
	settle(tt)

	// 1. Clicking "组件管理" opens the multi-row, multi-section directory (/edit)
	// showing every widget without cramping the editor form beside it.
	click(t, tt, "组件管理")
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
	requireText(t, tt, "组件设置")
	requireText(t, tt, "基本设置")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "启用组件")
	requireText(t, tt, "显示在总览")
	requireText(t, tt, "来源")
	savePNG(t, tt, "36-component-detail-bar")

	// Switch to 源码 tab inside /edit/sb-ping cleanly.
	click(t, tt, "源码")
	requireText(t, tt, ".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本")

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
	requireText(t, tt, "编辑脚本")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "菜单面板")
	click(t, tt, "菜单面板")
	savePNG(t, tt, "36-component-detail-menubar-script")

	// 4. English parity across /edit and /edit/{id} with zero leaked Chinese text.
	setLang(langEN)
	a.invalidateAll()
	settle(tt)
	requireText(t, tt, "Widget settings")
	requireText(t, tt, "Display locations")
	requireText(t, tt, "Menu panel")
	onlyEnglish(t, tt, "component-detail:menubar-script")

	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("expected Back in EN to return to /edit, got %q", a.router.Path())
	}
	requireText(t, tt, "Widgets")
	requireText(t, tt, "Select any widget to configure its details")
	onlyEnglish(t, tt, "component-directory")
}

func TestEditorProgressiveDisclosureSourceSpaceAndDirectDelete(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// Built-in menubar script: secondary controls are collapsed by default;
	// switching to 源码 tab hides form clutter to give the code editor clean space.
	tt := ui.NewTester(a.view, 1320, 960)
	a.router.Push("/edit/fx")
	settle(tt)
	requireText(t, tt, "显示位置")
	requireText(t, tt, "卡片显示")
	requireText(t, tt, "高级设置")
	absent(t, tt, "卡片标题行", "操作按钮", "适用平台", "左侧栏", "未保存 Cookie")

	// Expanding 卡片显示 reveals layout controls on demand.
	click(t, tt, "卡片显示")
	requireText(t, tt, "卡片标题行")
	requireText(t, tt, "操作按钮")

	// Switching to 源码 tab hides unrelated form sections so editing code is clean.
	click(t, tt, "源码")
	requireText(t, tt, "ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里")
	absent(t, tt, "显示在总览", "卡片显示", "显示位置", "适用平台")
	savePNG(t, tt, "36-component-detail-source")

	// User script: 删除 is immediately visible in the top toolbar (not buried in 更多操作)
	// and two-click confirmation deletes the script and returns to /edit.
	a.newScript()
	a.draft.Name = "我的临时组件"
	a.saveDraft()
	id := a.draft.ID
	a.router.Push("/edit/" + id)
	settle(tt)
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
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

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

	// 2. /edit/{id} detail settings preserves form scroll across bumps & progressive disclosure.
	a.router.Push("/edit/sb-ping")
	settle(tt)
	tt.Scroll(ui.Point{X: 420, Y: 260}, 0, 180)
	settle(tt)
	formScroll := a.scrollState("edit:form:sb-ping:0:0")
	formY := formScroll.Y()
	if formY <= 0 {
		t.Fatalf("expected /edit/sb-ping form pane to scroll down, got Y=%v (maxY=%v)", formY, formScroll.MaxY())
	}
	a.bump()
	settle(tt)
	if got := formScroll.Y(); got != formY {
		t.Fatalf("/edit/sb-ping form scroll jumped after bump: got Y=%v, want %v", got, formY)
	}

	// 3. /bar/{id} bar management preserves rail and inspector scroll across bumps.
	a.router.Push("/bar/sb-ping")
	settle(tt)
	tt.Scroll(ui.Point{X: 280, Y: 260}, 0, 140)
	settle(tt)
	railScroll := a.scrollState("bar:rail")
	railY := railScroll.Y()
	if railY > 0 {
		a.bump()
		settle(tt)
		if got := railScroll.Y(); got != railY {
			t.Fatalf("/bar/sb-ping rail scroll jumped after bump: got Y=%v, want %v", got, railY)
		}
	}
	tt.Scroll(ui.Point{X: 860, Y: 260}, 0, 160)
	settle(tt)
	inspScroll := a.scrollState("bar:inspector:sb-ping")
	inspY := inspScroll.Y()
	if inspY <= 0 {
		t.Fatalf("expected /bar/sb-ping inspector to scroll down, got Y=%v (maxY=%v)", inspY, inspScroll.MaxY())
	}
	a.bump()
	settle(tt)
	if got := inspScroll.Y(); got != inspY {
		t.Fatalf("/bar/sb-ping inspector scroll jumped after bump: got Y=%v, want %v", got, inspY)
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
