package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// P1: Editing source and pressing Run updates the parameter and data-source
// inspector cards to describe the draft being previewed, not the saved script.
func TestSourceRunUpdatesInspectorParametersAndSources(t *testing.T) {
	a := newTestApp(t, "fx")
	tt := ui.NewTester(a.view, 1280, 800)
	a.openEditor("fx")
	a.router.Push(componentEditorURL("fx", "source"))
	settle(tt)
	requireText(t, tt, "组件源码")

	// Type a draft with different vars/sources declarations and a named source.
	draftSrc := `export function meta(){return {name:"节点延迟",icon:"activity",vars:[{key:"target",label:"探测地址",default:"1.1.1.1"}],sources:{latencyProbe:{url:"https://probe.example.test/api"}}}};export function render(ctx){return {title:"节点延迟",big:ctx.vars.target,sub:"草稿预览"}}`
	if err := tt.Focus(tr("组件源码")); err != nil {
		t.Fatalf("focus source editor: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(draftSrc)
	settle(tt)

	// Live preview while still on source tab reflects the draft; click Run to return to config stage.
	click(t, tt, "运行")
	settle(tt)

	joined := strings.Join(tt.Texts(), " | ")
	if !strings.Contains(joined, "探测地址") {
		t.Errorf("inspector did not show draft var 探测地址; texts: %s", joined)
	}
	if !strings.Contains(joined, "latencyProbe") {
		t.Errorf("inspector did not show draft source latencyProbe; texts: %s", joined)
	}
	if strings.Contains(joined, "basket, daily, intraday") {
		t.Errorf("inspector still shows old fx data sources; texts: %s", joined)
	}
	// Placement / persisted config still belongs to the saved script.
	if sc, ok := a.store.Script("fx"); !ok || sc.Source == draftSrc {
		t.Fatal("running draft must not overwrite saved component")
	}

	// Switching back to Config shows saved parameters again when draft equals saved? (draft still differs, so draft is still previewed).
	// Saving the draft commits it to the store and keeps the draft's inspector fields.
	click(t, tt, "保存")
	settle(tt)
	if sc, _ := a.store.Script("fx"); sc.Source != draftSrc {
		t.Fatal("Save after Run did not persist the draft")
	}
}

// P2: Settings switch rows expose an accessible label and toggle when clicking
// the row title text, not only the small track on the far right.
func TestSettingsSwitchRowLabelAndTitleClick(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1280, 800)
	a.router.Push("/settings")
	settle(tt)
	click(t, tt, "MCP 服务器")
	settle(tt)

	info, ok := tt.AccessByRole(ui.RoleSwitch, tr("开启 MCP 服务器"))
	if !ok {
		t.Fatalf("switch with accessible label %q not found", tr("开启 MCP 服务器"))
	}
	if info.Checked {
		t.Fatal("MCP should start disabled")
	}

	// Click the title text element (not the switch track) and confirm toggle.
	titleRect, ok := tt.Find(tr("开启 MCP 服务器"))
	if !ok {
		t.Fatal("title text not found")
	}
	before := a.store.Settings().MCP.Enabled
	tt.ClickAt(ui.Point{X: titleRect.X + 8, Y: titleRect.Y + titleRect.H/2})
	settle(tt)
	after := a.store.Settings().MCP.Enabled
	if after == before {
		t.Fatalf("clicking row title did not toggle MCP switch (still %v)", after)
	}
	// And clicking the labeled switch itself toggles back.
	click(t, tt, tr("开启 MCP 服务器"))
	settle(tt)
	if got := a.store.Settings().MCP.Enabled; got != before {
		t.Fatalf("clicking labeled switch did not toggle back: got %v want %v", got, before)
	}
}

// P3: Clicking Copy config in a headless tester must complete without hanging
// on the native clipboard main loop, and copy the expected JSON into tester clipboard.
func TestMCPCopyConfigDoesNotHangInTester(t *testing.T) {
	a := newTestApp(t)
	st := a.store.Settings()
	st.MCP.Enabled = true
	st.MCP.Key = "sbk-test-key-1234567890"
	st.MCP.Port = 47993
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	a.saveMCP(st.MCP)
	t.Cleanup(func() { a.mcp.stop(); a.fabricSrv.stop() })

	tt := ui.NewTester(a.view, 1280, 800)
	tt.SetScale(2)
	a.router.Push("/settings")
	settle(tt)
	click(t, tt, "MCP 服务器")
	settle(tt)

	// Scroll settings until 复制 JSON 配置 is visible and clickable.
	found := false
	for i := 0; i < 8; i++ {
		if _, ok := tt.Find(tr("复制 JSON 配置")); ok {
			found = true
			break
		}
		for j := 0; j < 10; j++ {
			tt.Scroll(ui.Point{X: 860, Y: 560}, 0, 24)
			settle(tt)
		}
	}
	if !found {
		t.Fatalf("复制 JSON 配置 button not visible; texts: %v", tt.Texts())
	}

	done := make(chan struct{})
	go func() {
		click(t, tt, tr("复制 JSON 配置"))
		settle(tt)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("clicking 复制 JSON 配置 hung (native clipboard main-loop deadlock)")
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "sbk-test-key-1234567890") || !strings.Contains(clip, "47993") {
		t.Errorf("tester clipboard did not receive MCP config JSON: %q", clip)
	}
}
