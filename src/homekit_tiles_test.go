package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/egoist/mygo/style"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestHomeKitTileMenuAndNestedTray(t *testing.T) {
	meta := engine.Meta{Menubar: true, Name: "米家智控", Vars: []engine.Var{{Key: "targetDid"}}}
	res := engine.Result{
		Title:   "米家智控",
		MenuBar: &engine.MenuBar{Title: "22/36", Click: "panel"},
		Menu: []engine.MenuEntry{
			{Label: "打开 HomeKit 配件面板", Action: "panel"},
			{Label: "房间与设备", Items: []engine.MenuEntry{
				{Label: "客厅", Items: []engine.MenuEntry{
					{Label: "台灯", Items: []engine.MenuEntry{
						{Label: "开关切换", Action: "fabric:self/setProperty", Params: map[string]any{"targetDid": "1001", "propName": "toggle"}},
						{Label: "亮度 50%", Action: "fabric:self/setProperty", Params: map[string]any{"targetDid": "1001", "propName": "brightness", "propValue": "50"}},
						{Label: "设为当前", Action: "set_var:targetDid=1001"},
					}},
				}},
			}},
		},
	}
	problems := engine.MenuBarProblems(meta, res)
	if len(problems) != 0 {
		t.Fatalf("expected valid HomeKit nested menu, got problems: %v", problems)
	}
	if got := (store.BarPlacement{}).ClickMode(res.MenuBar); got != "panel" {
		t.Fatalf("click mode = %q, want panel", got)
	}

	// 5th level (depth 5) should be flagged
	leaf := engine.MenuEntry{Label: "leaf", Action: "refresh"}
	rootMenu := leaf
	for i := 5; i >= 1; i-- {
		rootMenu = engine.MenuEntry{Label: "level", Items: []engine.MenuEntry{rootMenu}}
	}
	bad := engine.Result{MenuBar: &engine.MenuBar{Click: "panel"}, Menu: []engine.MenuEntry{rootMenu}}
	badMeta := engine.Meta{Menubar: true}
	if len(engine.MenuBarProblems(badMeta, bad)) == 0 {
		t.Fatal("expected depth > 4 menu nesting warning")
	}

	a := newTestApp(t)
	sc := store.Script{ID: "hk-tiles", Name: "米家智控", Origin: store.OriginUser, Source: `export function meta() { return { name: "米家智控", menubar: true }; }
export function render() { return { title: "米家智控", big: "1", sub: "22/36 在线", tiles: { hero: { title: "台灯", value: "97%", icon: "lamp", tone: "amber" }, items: [{ title: "客厅灯", value: "已开启", icon: "lightbulb", tone: "amber", state: "on", detail: { label: "调节客厅灯", action: "set_var:targetDid=L1" } }], options: [], ranges: [], groups: [{ title: "客厅", items: [{ title: "台灯", value: "已关闭", icon: "lamp" }] }] } }; }`}
	_ = a.store.SaveScript(sc)
	a.setComponentHome(sc, true)
	compiled, _ := engine.CompileLang(sc.Name, sc.Source, "zh")
	res, err := compiled.Run(t.Context(), engine.Input{Lang: "zh"})
	if err != nil || res.Tiles == nil || len(res.Tiles.Groups) != 1 {
		t.Fatalf("expected groups in tile board: err=%v", err)
	}
	run := &runState{res: res}
	meta, _ = a.metaOf(sc)
	tt := ui.NewTester(func() {
		applySkin()
		ui.Column().Style(style.Width(720)).Children(func() { a.tileBoard(sc, run, meta, 720, 500, true) })
	}, 760, 560)
	settle(tt)
	requireText(t, tt, "台灯")
	requireText(t, tt, "客厅")
	requireText(t, tt, "调节客厅灯")
}
