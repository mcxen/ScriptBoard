package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTopBarDynamicScenes(t *testing.T) {
	t.Cleanup(func() {
		setThemeMode(themeSystem)
		setLang(langZH)
	})

	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "goldk")
	seedOptionalBuiltin(t, a, "weight")
	t.Cleanup(a.closeBarInstances)
	setThemeMode(themeDark)

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)

	requireTexts := func(wants ...string) {
		t.Helper()
		for _, w := range wants {
			requireText(t, tt, w)
		}
	}

	// 1. Open a Home widget (/full/goldk): fused top bar controls view modes,
	// Big mode, widget switcher, refresh, reset, and Edit with zero duplicate header.
	a.router.Push("/full/goldk")
	settle(tt)
	requireTexts("金价 K 线", "可视化", "数据表", "原始数据", "大图", "编辑")
	savePNG(t, tt, "39-topbar-full-dark")

	// Switch to Data Table mode directly from the traffic-light control bar.
	click(t, tt, "数据表")
	settle(tt)
	if got := a.fullModeOf("goldk"); got != 1 {
		t.Fatalf("fullModeOf(goldk) = %d, want 1", got)
	}
	click(t, tt, "可视化")
	settle(tt)

	// Open the top-bar widget switcher popover and jump directly to weight.
	click(t, tt, "金价 K 线")
	settle(tt)
	requireTexts("切换组件", "体重记录")
	savePNG(t, tt, "39-topbar-full-switcher")
	click(t, tt, "体重记录")
	settle(tt)
	if got := a.router.Path(); got != "/full/weight" {
		t.Fatalf("router path after top-bar widget switch = %q, want /full/weight", got)
	}

	// English localization parity on /full/{id} top bar.
	a.set.Lang = langEN
	setLang(langEN)
	a.invalidateAll()
	settle(tt)
	onlyEnglish(t, tt, "topbar-full-en")
	a.set.Lang = langZH
	setLang(langZH)
	a.invalidateAll()
	settle(tt)

	// Jump to Edit from the top bar, verify bidirectional Full View shortcut exists.
	click(t, tt, "编辑")
	settle(tt)
	if got := a.router.Path(); got != "/edit/weight" {
		t.Fatalf("router path after clicking Edit = %q, want /edit/weight", got)
	}
	if _, ok := tt.AccessNamed("详情"); !ok {
		t.Errorf("expected 详情 button in /edit/{id} top bar")
	}

	// 2. Component Directory (/edit): top bar hosts kind filter & creation actions.
	setThemeMode(themeLight)
	a.router.Push("/edit")
	settle(tt)
	requireTexts("组件", "新建组件")
	absent(t, tt, "+ 脚本", "+ 数据表", "+ .bar")
	savePNG(t, tt, "39-topbar-edit-list")

	// 3. A previous menu manager bookmark lands in the shared directory.
	a.router.Push("/bar")
	settle(tt)
	requireTexts("组件", "新建组件")
	absent(t, tt, "投放矩阵")
	savePNG(t, tt, "39-topbar-bar")

	// 4. Data Sources (/feeds): top bar opens Add Data Source form.
	a.router.Push("/feeds")
	settle(tt)
	requireTexts("数据源", "+ 添加数据源")
	click(t, tt, "+ 添加数据源")
	settle(tt)
	if !a.feedForm.open {
		t.Errorf("expected feedForm.open to be true after clicking top-bar + 添加数据源")
	}

	// 5. Commands (/commands): top bar toggles AllowExec and opens new command form.
	a.router.Push("/commands")
	settle(tt)
	requireTexts("命令任务", "允许执行自定义本机命令", "+ 新建命令")
	savePNG(t, tt, "39-topbar-commands")
	beforeExec := a.set.AllowExec
	click(t, tt, "允许执行自定义本机命令")
	settle(tt)
	if a.set.AllowExec == beforeExec {
		t.Errorf("expected AllowExec to toggle from top bar")
	}

	// 6. Credentials (/credentials): top bar opens new credential form.
	a.router.Push("/credentials")
	settle(tt)
	requireTexts("凭据管理", "+ 新建凭据")
	click(t, tt, "+ 新建凭据")
	settle(tt)
	if !a.credForm.open {
		t.Errorf("expected credForm.open to be true after clicking top-bar + 新建凭据")
	}

	// 7. Settings (/settings): top bar shows active tab context and quick theme/offline toggles.
	a.router.Push("/settings")
	settle(tt)
	if _, ok := tt.AccessNamed("切换为深色"); !ok {
		t.Errorf("expected quick theme toggle in /settings top bar")
	}
	if _, ok := tt.AccessNamed("关闭离线模式"); !ok {
		t.Errorf("expected quick offline toggle in /settings top bar")
	}
}

func TestTopBarNoDuplicateElements(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Subtitle prefix deduplication prevents "七日天气 · 七日天气 · 上海".
	if got := dedupeFullSubtitle("七日天气", "七日天气", "七日天气 · 上海"); got != "上海" {
		t.Fatalf("dedupeFullSubtitle(七日天气) = %q, want 上海", got)
	}
	if got := dedupeFullSubtitle("体重记录", "体重记录", "体重记录"); got != "" {
		t.Fatalf("dedupeFullSubtitle(exact match) = %q, want empty", got)
	}
	if got := dedupeFullSubtitle("实时金价", "实时金价", "金价 · 按小时"); got != "金价 · 按小时" {
		t.Fatalf("dedupeFullSubtitle(distinct) = %q, want 金价 · 按小时", got)
	}

	tt := ui.NewTester(a.view, 1280, 820)
	// assertOnlyInTopBar verifies label exists in the fused top control bar
	// (Y < titleRow) and is not duplicated inside the page body (Y >= titleRow).
	assertOnlyInTopBar := func(label string) {
		t.Helper()
		info, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("missing %q on screen", label)
		}
		if info.Bounds.Y >= titleRow {
			t.Errorf("%q found at Y=%.1f (>= titleRow=%d), expected only in top bar", label, info.Bounds.Y, titleRow)
		}
		// Count occurrences in tt.Texts(): a single paperToolbarBtn emits its
		// ButtonBase Label + inner Text (2 entries); a duplicate body button emits >= 3.
		n := 0
		for _, s := range tt.Texts() {
			if s == label {
				n++
			}
		}
		if n > 2 {
			t.Errorf("%q appears %d times in Texts(), indicating duplicate top-bar + body rendering", label, n)
		}
	}

	// 2. /bar aliases the component directory; creation actions are not duplicated in the body.
	a.router.Push("/bar")
	settle(tt)
	assertOnlyInTopBar("新建组件")
	absent(t, tt, "点击任意组件打开组件设置")
	absent(t, tt, "菜单管理", "投放矩阵")
	savePNG(t, tt, "39-topbar-directory-clean")

	// 3. /commands: no duplicate AllowExec card or duplicate bottom + 新建命令 button on desktop.
	a.router.Push("/commands")
	settle(tt)
	assertOnlyInTopBar("允许执行自定义本机命令")
	assertOnlyInTopBar("+ 新建命令")
	savePNG(t, tt, "39-topbar-commands")

	// 4. /feeds: + 添加数据源 appears only in top bar (not duplicated at page bottom).
	a.router.Push("/feeds")
	settle(tt)
	assertOnlyInTopBar("+ 添加数据源")

	// 5. /settings (in main window): no duplicate in-page "设置" heading under top bar.
	a.router.Push("/settings")
	settle(tt)
	// Sidebar button (Label+Text=2) + top bar Text (1) + route title (1) = 4;
	// an extra in-page header would be >= 5.
	nSettings := 0
	for _, s := range tt.Texts() {
		if s == "设置" {
			nSettings++
		}
	}
	if nSettings > 4 {
		t.Errorf("设置 appears %d times in Texts(), indicating duplicate in-page heading", nSettings)
	}
}
