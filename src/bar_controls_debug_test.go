package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func TestBarMenuDropdownsAndSwitchesClickable(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true

	raw, err := os.ReadFile(filepath.Join("..", "docs", "examples", "magpie-quotas.bar"))
	if err != nil {
		t.Fatalf("read magpie-quotas.bar: %v", err)
	}
	if _, err := a.importBarSource(string(raw)); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	a.selectBarComponent("magpie-quotas")

	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push(componentEditorURL("magpie-quotas", "menubar"))
	settle(tt)

	// 1. Open MenuBar mode dropdown and trigger a background bumpBar() while popup is open.
	click(t, tt, "浮动面板")
	settle(tt)
	a.bumpBar()
	tt.Frame()
	if err := tt.Click("下拉菜单"); err != nil {
		t.Fatalf("click 下拉菜单 after bumpBar failed: %v", err)
	}
	settle(tt)
	if got := a.barPlacement("magpie-quotas").MenuBarMode; got != "menu" {
		t.Fatalf("MenuBarMode = %q, want %q", got, "menu")
	}

	// 2. Open bar input select dropdown ("排序方式") and trigger bumpBar() while popup is open.
	click(t, tt, "组件参数")
	settle(tt)
	click(t, tt, "Magpie 默认顺序")
	settle(tt)
	a.bumpBar()
	tt.Frame()
	if err := tt.Click("剩余额度从低到高"); err != nil {
		t.Fatalf("click 剩余额度从低到高 after bumpBar failed: %v", err)
	}
	settle(tt)
	if got := a.set.ParamsFor("magpie-quotas")["sortBy"]; got != "remaining_asc" {
		t.Fatalf("sortBy = %q, want %q", got, "remaining_asc")
	}

	// 3. Test SetAppearance vibrancy conflict loop: if barFlyout sets vibrancy=true while
	// barSnapshotForTheme runs, bumpBar must not spin unboundedly.
	inst := a.barInsts["magpie-quotas"]
	if inst != nil {
		inst.SetAppearance("dark", true)
		time.Sleep(30 * time.Millisecond)
		a.drainHeadlessPosts()
		before := a.ensureBarRev().Peek()
		settle(tt)
		time.Sleep(30 * time.Millisecond)
		a.drainHeadlessPosts()
		after := a.ensureBarRev().Peek()
		if after-before > 2 {
			t.Fatalf("SetAppearance ping-pong caused excessive barRev bumps: %d -> %d", before, after)
		}
	}

	// 4. Verify the Debug Logs section auto-expands on error and displays both
	// error details and captured logs.
	requireText(t, tt, "调试日志")
	requireText(t, tt, "报错")
	requireText(t, tt, "错误详情")
	requireText(t, tt, "复制日志")
	requireText(t, tt, "offline mode is enabled")
	if inst != nil {
		snap := inst.Snapshot()
		if len(snap.Logs) == 0 {
			t.Fatalf("expected debug logs to be captured, got none")
		}
	}

	// 5. Scroll the settings pane back up to the display selector.
	pane, ok := tt.AccessNamed(tr("显示位置设置"))
	if !ok {
		t.Fatal("missing display settings")
	}
	tt.Scroll(ui.Point{X: pane.Bounds.X + pane.Bounds.W/2, Y: 420}, 0, -1400)
	settle(tt)
	click(t, tt, "跟随点击")
	settle(tt)
	a.bumpBar()
	tt.Frame()
	if err := tt.Click("外接显示器"); err != nil {
		t.Fatalf("click 外接显示器 after bumpBar failed: %v", err)
	}
	settle(tt)
	if got := a.barPlacement("magpie-quotas").Display; got != "external" {
		t.Fatalf("Display = %q, want %q", got, "external")
	}
}

func TestScriptMenuDropdownAndDebugLogs(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true

	js := `export function meta() {
  return { name: "JS Debug", icon: "gauge", menubar: true };
}
export function render(ctx) {
  log("[error] sample gateway failure");
  return { title: "JS Debug", big: "--", sub: "err", menubar: { title: "ERR" } };
}`
	if err := a.store.SaveScript(store.Script{
		ID: "js-dbg", Name: "JS Debug", Source: js, Origin: store.OriginUser,
	}); err != nil {
		t.Fatalf("SaveScript: %v", err)
	}
	a.toggleMenuBar("js-dbg")
	a.selectBarComponent("js-dbg")

	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push(componentEditorURL("js-dbg", "menubar"))
	settle(tt)

	click(t, tt, "下拉菜单")
	settle(tt)
	a.bumpBar()
	tt.Frame()
	if err := tt.Click("浮动面板"); err != nil {
		t.Fatalf("script menu dropdown click failed: %v", err)
	}
	settle(tt)
	if got := a.scriptDockPlacement("js-dbg").MenuBarMode; got != "panel" {
		t.Fatalf("script MenuBarMode = %q, want %q", got, "panel")
	}

	requireText(t, tt, "调试日志")
	requireText(t, tt, "报错")
	requireText(t, tt, "sample gateway failure")
}
