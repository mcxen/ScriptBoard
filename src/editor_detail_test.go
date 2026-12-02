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
	for _, want := range []string{"金融行情", "生活与天气", "网络与监控", "数据表", "汇率", "世界时钟", "Ping Monitor", "体重数据", "菜单栏"} {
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
	click(t, tt, "Ping Monitor")
	if a.router.Path() != "/edit/sb-ping" {
		t.Fatalf("path after clicking Ping Monitor = %q, want /edit/sb-ping", a.router.Path())
	}
	requireText(t, tt, "组件设置")
	requireText(t, tt, "基本设置")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "启用菜单栏与停靠能力")
	requireText(t, tt, "来源")
	savePNG(t, tt, "36-component-detail-bar")

	// Switch to 源码 tab inside /edit/sb-ping cleanly.
	click(t, tt, "源码")
	requireText(t, tt, ".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本")

	// 3. Navigate back to /edit and click a menubar JS script -> opens /edit/world-clock
	// with BOTH script editing AND menu bar / dock placement + Menu panel preview.
	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("expected Back to return to /edit, got %q", a.router.Path())
	}
	click(t, tt, "世界时钟")
	if a.router.Path() != "/edit/world-clock" {
		t.Fatalf("path after clicking 世界时钟 = %q, want /edit/world-clock", a.router.Path())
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
