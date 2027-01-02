package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHomeAddMenuAndCenteredViewModal(t *testing.T) {
	t.Cleanup(func() { setThemeMode(themeSystem); setLang(langZH) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	t.Cleanup(a.closeBarInstances)

	setThemeMode(themeLight)
	tt := ui.NewTester(a.view, 1280, 860)
	settle(tt)
	settle(tt)

	// Measure the first card's Y coordinate before entering edit mode or opening modals.
	weightCardBefore, ok := tt.Find("体重 · kg")
	if !ok {
		t.Fatal("missing weight card on Home")
	}

	// 1. Entering layout edit mode must NOT shift the cards down via a top banner,
	//    and the Add Component button stays visible during layout editing.
	click(t, tt, "编辑布局")
	settle(tt)
	requireText(t, tt, "添加组件")
	weightCardEdit, ok := tt.Find("体重 · kg")
	if !ok {
		t.Fatal("missing weight card in edit mode")
	}
	if weightCardEdit.Y != weightCardBefore.Y {
		t.Fatalf("edit mode shifted card Y from %.1f to %.1f; expected zero vertical shift", weightCardBefore.Y, weightCardEdit.Y)
	}
	click(t, tt, "完成")
	settle(tt)

	// 2. Clicking "添加组件" opens a floating menu focused on adding/creating components.
	click(t, tt, "添加组件")
	settle(tt)
	for _, item := range []string{"从组件库添加", "新建组件", "导入脚本 / .bar", "去社区市场"} {
		requireText(t, tt, item)
	}
	savePNG(t, tt, "37-home-add-menu")

	// 3. Choosing "从组件库添加" on Overview opens the picker modal focused on components.
	click(t, tt, "从组件库添加")
	settle(tt)
	if !a.viewEdit.open {
		t.Fatal("expected view editor modal to open")
	}
	requireText(t, tt, "添加组件到「总览」")
	absent(t, tt, "视图名称", "视图图标")
	savePNG(t, tt, "37-home-view-modal-light")

	// Escape closes the modal cleanly without leaving Home.
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.viewEdit.open || a.router.Path() != "/" {
		t.Fatalf("expected Escape to close modal and stay on /, got open=%v path=%q", a.viewEdit.open, a.router.Path())
	}

	// Re-open "添加组件" menu and verify "导入脚本 / .bar" opens the centered Import Modal.
	click(t, tt, "添加组件")
	settle(tt)
	click(t, tt, "导入脚本 / .bar")
	settle(tt)
	if !a.homeImportOpen {
		t.Fatal("expected import modal to open")
	}
	requireText(t, tt, "导入并打开")
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.homeImportOpen {
		t.Fatal("expected Escape to close import modal")
	}
}

func TestHomeCenteredPreviewModalAndDualNavigation(t *testing.T) {
	t.Cleanup(func() { setThemeMode(themeSystem); setLang(langZH) })
	a := newTestApp(t, homeViewNetworkID)
	seedOptionalBuiltin(t, a, "weight")
	t.Cleanup(a.closeBarInstances)

	setThemeMode(themeLight)
	tt := ui.NewTester(a.view, 1280, 860)
	settle(tt)
	settle(tt)

	// Hover the weight card so its unified action buttons appear, then click the centered preview button.
	hover(t, tt, "体重 · kg")
	click(t, tt, "悬浮大图预览")
	settle(tt)
	settle(tt)
	if a.homePreviewID != "weight" {
		t.Fatalf("homePreviewID = %q, want weight", a.homePreviewID)
	}
	requireText(t, tt, "新页面打开")
	requireText(t, tt, "数据表")
	requireText(t, tt, "原始数据")
	savePNG(t, tt, "37-home-preview-modal-light")

	// Dark mode visual check on the centered large preview modal.
	setThemeMode(themeDark)
	settle(tt)
	savePNG(t, tt, "37-home-preview-modal-dark")
	setThemeMode(themeLight)
	settle(tt)

	// Clicking "新页面打开" closes the modal and navigates to /full/weight.
	click(t, tt, "新页面打开")
	settle(tt)
	if a.homePreviewID != "" {
		t.Fatalf("expected modal closed after opening full page, got %q", a.homePreviewID)
	}
	if a.router.Path() != "/full/weight" {
		t.Fatalf("path = %q, want /full/weight", a.router.Path())
	}

	// Return home and verify .bar card preview modal works via right-click context menu.
	a.router.Back()
	settle(tt)
	click(t, tt, "网络排查")
	settle(tt)
	settle(tt)
	if err := tt.RightClick("网络 Ping"); err != nil {
		t.Fatalf("right click bar card: %v", err)
	}
	settle(tt)
	click(t, tt, "悬浮大图预览")
	settle(tt)
	if a.homePreviewID != "sb-ping" {
		t.Fatalf("homePreviewID = %q, want sb-ping", a.homePreviewID)
	}
	requireText(t, tt, "配置面板")
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.homePreviewID != "" {
		t.Fatalf("expected Escape to close bar preview modal")
	}
}

func TestHomeUpgradedInteractionsEnglishAndPhone(t *testing.T) {
	t.Cleanup(func() { setThemeMode(themeSystem); setLang(langZH) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	t.Cleanup(a.closeBarInstances)
	a.set.Lang = langEN
	setLang(langEN)

	// Desktop EN parity on "Add widget" menu and centered preview modal.
	tt := ui.NewTester(a.view, 1280, 860)
	settle(tt)
	click(t, tt, "Add widget")
	settle(tt)
	requireText(t, tt, "Add from library")
	requireText(t, tt, "New component")
	onlyEnglish(t, tt, "home-add-menu-en")
	tt.Key(0, ui.KeyEscape)
	settle(tt)

	a.openHomePreview("weight")
	settle(tt)
	requireText(t, tt, "Open in full page")
	onlyEnglish(t, tt, "home-preview-modal-en")
	a.homePreviewID = ""

	// Phone (390x844) Light check on Home + Add menu + View Modal.
	setLang(langZH)
	a.set.Lang = langZH
	a.invalidateAll()
	ttPhone := ui.NewTester(a.view, 390, 844)
	settle(ttPhone)
	savePNG(t, ttPhone, "37-home-phone")
	click(t, ttPhone, "添加组件")
	settle(ttPhone)
	click(t, ttPhone, "从组件库添加")
	settle(ttPhone)
	savePNG(t, ttPhone, "37-home-phone-modal")
}
