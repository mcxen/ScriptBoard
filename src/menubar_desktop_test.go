package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestDesktopControlIsOptInAndPerComponent(t *testing.T) {
	host := newTestApp(t)
	component, script := directoryFixtures(t, host)
	find := func(menu *mygo.Menu, label string) *mygo.MenuItem {
		for _, entry := range menu.Items() {
			if entry.Label == label {
				return entry
			}
		}
		return nil
	}
	menu := func() *mygo.Menu { return host.barTrayMenu(component.ID, nil, false) }
	if find(menu(), tr("固定到桌面")) != nil || find(menu(), tr("桌面悬浮窗")) != nil {
		t.Fatal("desktop action appeared by default")
	}
	placement := host.placementFor(component)
	placement.DesktopControl = "button"
	host.setBarPlacement(component.ID, placement)
	if host.isDesktopWidgetEnabled(component.ID) || host.store.Settings().Config(component).MenuBar.DesktopControl != "button" {
		t.Fatal("choosing a control must only save its presentation")
	}
	button := find(menu(), tr("固定到桌面"))
	if button == nil || button.Click == nil || button.Disabled {
		t.Fatal("missing native desktop button")
	}
	button.Click(button, nil)
	if !host.isDesktopWidgetEnabled(component.ID) || host.isDesktopWidgetEnabled(script.ID) || host.set.FloatingBar != nil {
		t.Fatal("desktop pin affected another component or the shared capsule")
	}
	cfg := host.desktopWidgetOf(component.ID)
	cfg.HasXY, cfg.X, cfg.Y, cfg.Width = true, 288, 315, 410
	host.setDesktopWidget(component.ID, cfg)
	placement.DesktopControl = "switch"
	host.setBarPlacement(component.ID, placement)
	control := find(menu(), tr("桌面悬浮窗"))
	if control == nil || control.Type != mygo.MenuItemCheckbox || !control.Checked {
		t.Fatal("switch did not reflect the existing window")
	}
	control.Click(control, nil)
	if host.isDesktopWidgetEnabled(component.ID) || find(menu(), tr("桌面悬浮窗")).Checked {
		t.Fatal("unpin did not update the menu")
	}
	control.Click(control, nil)
	if got := host.desktopWidgetOf(component.ID); got != cfg {
		t.Fatalf("reopening lost settings: %+v", got)
	}
	placement.DesktopControl = ""
	host.setBarPlacement(component.ID, placement)
	if !host.isDesktopWidgetEnabled(component.ID) || find(menu(), tr("桌面悬浮窗")) != nil {
		t.Fatal("removing the control changed the desktop placement")
	}
	entries := []engine.MenuEntry{{Label: "Custom desktop", Action: "toggle_desktop"}}
	scriptMenu := host.menuBarMenu(script, &runState{res: engine.Result{Menu: entries}})
	custom := find(scriptMenu, "Custom desktop")
	if custom == nil || custom.Click == nil || custom.Checked {
		t.Fatal("custom script action missing")
	}
	custom.Click(custom, nil)
	if !host.isDesktopWidgetEnabled(script.ID) {
		t.Fatal("script action did not pin its own widget")
	}
	host.setComponentEnabled(script, false)
	custom.Click(custom, nil)
	if saved, _ := host.set.DesktopFor(script.ID); !saved.Enabled {
		t.Fatal("stale action changed a paused component")
	}
	caps.SetOS(caps.Android)
	t.Cleanup(func() { caps.SetOS("") })
	if host.supportsDesktopControl(component) || !host.desktopMenuItem(component, "button", "", false).Disabled {
		t.Fatal("mobile exposed a desktop control")
	}
}

func TestDesktopControlCustomPanelAndMenu(t *testing.T) {
	host := newTestApp(t)
	component, err := host.importBarSource(`<bar id="optional-float" title="Optional"><script><![CDATA[
	export default {render() { return {
		tray:{title:"One",menu:[{key:"pin-menu",label:"Float this",action:"toggle_desktop"}]},
		panel:h("Column",{preferredWidth:300},h("Text",{},"Panel"),
			h("Switch",{key:"pin-switch",action:"toggle_desktop",label:"Float on desktop"}),
			h("Button",{key:"pin-button",action:"toggle_desktop"},"Toggle window")),
		desktop:h("Text",{},"Desktop only")
	}}}
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	placement := host.placementFor(component)
	placement.DesktopControl = "switch"
	host.setBarPlacement(component.ID, placement)
	instance, _, err := host.ensureBarInstance(component)
	if err != nil || !instance.WaitIdle(time.Second) {
		t.Fatal(err)
	}
	if host.menuDesktopControl(component) != "" {
		t.Fatal("explicit controls must suppress an extra host row")
	}
	menu := host.barTrayMenu(component.ID, nil, false)
	for _, entry := range menu.Items() {
		if entry.Label == tr("桌面悬浮窗") {
			t.Fatal("duplicate tray control")
		}
	}
	if host.isDesktopWidgetEnabled(component.ID) {
		t.Fatal("render triggered a window")
	}
	view := ui.NewTester(func() { host.barFlyoutView(component.ID, barViewport{width: 300, height: 180}, nil) }, 300, 180)
	settle(view)
	savePNG(t, view, "menubar-desktop-custom")
	click(t, view, "Toggle window")
	if !instance.WaitIdle(time.Second) {
		t.Fatal("button timeout")
	}
	settle(view)
	if !host.isDesktopWidgetEnabled(component.ID) {
		t.Fatal("button did not open the current widget")
	}
	if !instance.WaitIdle(time.Second) {
		t.Fatal("desktop state timeout")
	}
	settle(view)
	if instance.Snapshot().Panel.Children[1].Props["checked"] != true {
		t.Fatal("switch did not follow pin")
	}
	if got := bar.CollectTexts(instance.Snapshot().WindowNode("desktop")); len(got) != 1 || got[0] != "Desktop only" {
		t.Fatalf("wrong desktop content: %v", got)
	}
	action := instance.Snapshot().Panel.Children[1].OnChangeID
	if _, ok := instance.InvokeActionSyncWithArg(action, false, time.Second); !ok {
		t.Fatal("switch action failed")
	}
	settle(view)
	if host.isDesktopWidgetEnabled(component.ID) {
		t.Fatal("switch did not unpin")
	}
}

func TestDesktopControlInspectorAndFlyout(t *testing.T) {
	host := newTestApp(t)
	component := stageFixture(t, host)
	host.router.Push(componentEditorURL(component.ID, "menubar"))
	stage := ui.NewTester(host.view, 1280, 930)
	settle(stage)
	requireText(t, stage, tr("桌面悬浮入口"))
	click(t, stage, tr("不显示"))
	click(t, stage, tr("开关"))
	if host.placementFor(component).DesktopControl != "switch" || host.isDesktopWidgetEnabled(component.ID) {
		t.Fatal("inspector did not save an opt-in switch")
	}
	savePNG(t, stage, "menubar-desktop-inspector")
	viewport, build := host.withDesktopControl(component.ID, barViewport{width: 320, height: 130}, func(inner barViewport) {
		if inner.height != 130 {
			t.Errorf("expected preserved panel height, got %d", inner.height)
		}
		ui.Text("Flyout")
	})
	if viewport.height != 130+desktopControlHeight {
		t.Fatalf("footer not measured: %v", viewport)
	}
	tester := ui.NewTester(func() { build(viewport) }, 320, float32(viewport.height))
	settle(tester)
	savePNG(t, tester, "menubar-desktop-switch")
	click(t, tester, tr("桌面悬浮窗"))
	if !host.isDesktopWidgetEnabled(component.ID) {
		t.Fatal("switch did not pin current component")
	}
	tool, err := host.importBarComponent(menuOnlySource, store.OriginUser, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if host.supportsDesktopControl(tool) {
		t.Fatal("menu-only tool exposed desktop controls")
	}
}

func desktopMenuLabels(menu *mygo.Menu) map[string]*mygo.MenuItem {
	out := map[string]*mygo.MenuItem{}
	for _, entry := range menu.Items() {
		out[entry.Label] = entry
	}
	return out
}

func TestDesktopControlAuthoredDisabledSuppressesHost(t *testing.T) {
	for _, mode := range []string{"switch", "button"} {
		t.Run("bar-"+mode, func(t *testing.T) {
			host := newTestApp(t)
			component, err := host.importBarSource(`<bar id="disabled-pin" title="Disabled pin"><script><![CDATA[
			export default {render(){return {
				tray:{title:"One"},
				panel:h("Column",{padding:10},
					h("Text",{},"Panel body"),
					h("Switch",{key:"pin-switch",label:"Author switch",action:"toggle_desktop",disabled:true}),
					h("Button",{key:"pin-button",action:"toggle_desktop",disabled:true},"Author button")),
				desktop:h("Text",{},"Desktop only")
			}}}
			]]></script></bar>`)
			if err != nil {
				t.Fatal(err)
			}
			placement := host.placementFor(component)
			placement.DesktopControl = mode
			host.setBarPlacement(component.ID, placement)
			instance, _, err := host.ensureBarInstance(component)
			if err != nil || !instance.WaitIdle(time.Second) {
				t.Fatal(err)
			}
			for _, action := range bar.CollectActions(instance.Snapshot()) {
				if action.HostAction == bar.DesktopAction {
					t.Fatal("disabled authored desktop controls were collected as executable")
				}
			}
			if host.menuDesktopControl(component) != "" {
				t.Fatal("host desktop control duplicated disabled authored controls")
			}
			menu := desktopMenuLabels(host.barTrayMenu(component.ID, nil, false))
			if menu[tr("桌面悬浮窗")] != nil || menu[tr("固定到桌面")] != nil {
				t.Fatal("tray menu added a second desktop control")
			}
			if host.isDesktopWidgetEnabled(component.ID) {
				t.Fatal("rendering an authored control pinned the widget")
			}
			view := ui.NewTester(func() {
				host.barFlyoutView(component.ID, barViewport{width: 320, height: 320}, nil)
			}, 320, 320)
			settle(view)
			requireText(t, view, "Author switch")
			requireText(t, view, "Author button")
			absent(t, view, tr("桌面悬浮窗"), tr("固定到桌面"))
			_ = view.Click("Author switch")
			_ = view.Click("Author button")
			settle(view)
			if host.isDesktopWidgetEnabled(component.ID) {
				t.Fatal("disabled authored controls or a host row pinned the widget")
			}
			if got := host.placementFor(component).DesktopControl; got != mode {
				t.Fatalf("saved host choice changed from %q to %q", mode, got)
			}
		})
	}
}

func TestDesktopControlOnlyDeduplicatesMenuSurfaces(t *testing.T) {
	control := &bar.Node{Type: "Switch", Props: map[string]any{"action": bar.DesktopAction}}
	snapshot := bar.Snapshot{Panel: &bar.Node{Type: "Text", Text: "Panel"}, Desktop: control, Detail: control}
	if barSnapshotHasDesktopAction(snapshot) {
		t.Fatal("controls on separate windows suppressed the configured menu entry")
	}
	snapshot.Panel = &bar.Node{Type: "Column", Children: []*bar.Node{control}}
	if !barSnapshotHasDesktopAction(snapshot) {
		t.Fatal("nested panel switch was missed")
	}
	if !hasDesktopMenuEntry([]engine.MenuEntry{{Label: "More", Items: []engine.MenuEntry{{Label: "Pin", Action: bar.DesktopAction, Disabled: true}}}}) {
		t.Fatal("disabled submenu entry was missed")
	}
}

func TestDesktopControlScriptAuthoredActionsSuppressHost(t *testing.T) {
	cases := []struct {
		name string
		res  engine.Result
	}{
		{
			name: "menu",
			res: engine.Result{Title: "Menu", Big: "1", MenuBar: &engine.MenuBar{Title: "Menu"},
				Menu: []engine.MenuEntry{{Label: "Menu desktop", Action: "toggle_desktop", Disabled: true}}},
		},
		{
			name: "menu-with-tiles",
			res: engine.Result{Title: "Menu tiles", Big: "1", MenuBar: &engine.MenuBar{Title: "Menu tiles"},
				Menu:  []engine.MenuEntry{{Label: "Menu desktop", Action: "toggle_desktop", Disabled: true}},
				Tiles: &engine.TileBoard{Hero: engine.Tile{Title: "Roof", Value: "1"}}},
		},
		{
			name: "tile-hero",
			res: engine.Result{Title: "Hero tile", Big: "1", MenuBar: &engine.MenuBar{Title: "Hero tile"},
				Tiles: &engine.TileBoard{Hero: engine.Tile{Title: "Roof", Value: "1",
					Action: &engine.CardAction{Label: "Hero desktop", Action: "toggle_desktop", Disabled: true}}}},
		},
		{
			name: "tile-items",
			res: engine.Result{Title: "Tile items", Big: "1", MenuBar: &engine.MenuBar{Title: "Tile items"},
				Tiles: &engine.TileBoard{Items: []engine.Tile{{
					Title:  "Lamp",
					Detail: &engine.CardAction{Label: "Detail desktop", Action: "toggle_desktop", Disabled: true},
					Options: []engine.TileOption{{Label: "Preset",
						Action: engine.CardAction{Label: "Preset desktop", Action: "toggle_desktop", Disabled: true}}},
				}}}},
		},
		{
			name: "tile-controls",
			res: engine.Result{Title: "Tile controls", Big: "1", MenuBar: &engine.MenuBar{Title: "Tile controls"},
				Tiles: &engine.TileBoard{Controls: []engine.CardAction{
					{Label: "Control desktop", Action: "toggle_desktop", Disabled: true},
				}}},
		},
		{
			name: "card-actions",
			res: engine.Result{Title: "Card actions", Big: "1", MenuBar: &engine.MenuBar{Title: "Card actions"},
				Actions: []engine.CardAction{{Label: "Card desktop", Action: "toggle_desktop", Disabled: true}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := newTestApp(t)
			script := store.Script{ID: "js-" + tc.name, Name: tc.name, Origin: store.OriginUser,
				Source: `export function meta(){return {name:"Authored",menubar:true}}; export function render(){return {title:"Authored",big:"1",menubar:{title:"Authored"}}}`}
			if err := host.store.SaveScript(script); err != nil {
				t.Fatal(err)
			}
			host.setComponentInMenuBar(script, true)
			placement := host.placementFor(script)
			placement.DesktopControl = "switch"
			host.setBarPlacement(script.ID, placement)
			if !host.supportsDesktopControl(script) {
				t.Fatal("fixture does not support desktop control")
			}
			meta, err := host.metaOf(script)
			if err != nil {
				t.Fatal(err)
			}
			_, vals := host.viewOf(script.ID, meta.Dims)
			run := &runState{res: tc.res}
			host.runs[host.runKeyOf(script.ID, script, meta, vals)] = run
			if host.menuDesktopControl(script) != "" {
				t.Fatal("host desktop control duplicated authored script actions")
			}
			items := desktopMenuLabels(host.menuBarMenu(script, run))
			if items[tr("桌面悬浮窗")] != nil || items[tr("固定到桌面")] != nil {
				t.Fatal("script menu added a second desktop control")
			}
			if entry := items["Menu desktop"]; entry != nil && (entry.Click != nil || !entry.Disabled) {
				t.Fatal("disabled authored menu entry lost its disabled state")
			}
			viewport, build := host.withDesktopControl(script.ID, barViewport{width: 300, height: 130}, func(inner barViewport) {
				if inner.height != 130 {
					t.Errorf("panel height changed without a footer: %d", inner.height)
				}
				ui.Text("Script body")
			})
			if viewport.height != 130 {
				t.Fatalf("host added a desktop footer to an authored panel: %v", viewport)
			}
			view := ui.NewTester(func() { build(viewport) }, 300, 130)
			settle(view)
			requireText(t, view, "Script body")
			absent(t, view, tr("桌面悬浮窗"), tr("固定到桌面"))
			host.dispatchCardAction(script, engine.CardAction{Label: "Disabled", Action: "toggle_desktop", Disabled: true}, nil, nil)
			if host.isDesktopWidgetEnabled(script.ID) {
				t.Fatal("disabled authored action pinned the widget")
			}
		})
	}
}

func TestDesktopControlScriptTileActionStillPinsOnlyCurrent(t *testing.T) {
	host := newTestApp(t)
	script := store.Script{ID: "js-tile-pin", Name: "Tile pin", Origin: store.OriginUser,
		Source: `export function meta(){return {name:"Tile pin",menubar:true}}; export function render(){return {title:"Tile pin",big:"1",menubar:{title:"Tile pin"}}}`}
	other := store.Script{ID: "js-other", Name: "Other", Origin: store.OriginUser,
		Source: `export function meta(){return {name:"Other",menubar:true}}; export function render(){return {title:"Other",big:"2",menubar:{title:"Other"}}}`}
	for _, sc := range []store.Script{script, other} {
		if err := host.store.SaveScript(sc); err != nil {
			t.Fatal(err)
		}
	}
	host.setComponentInMenuBar(script, true)
	placement := host.placementFor(script)
	placement.DesktopControl = "switch"
	host.setBarPlacement(script.ID, placement)
	meta, err := host.metaOf(script)
	if err != nil {
		t.Fatal(err)
	}
	_, vals := host.viewOf(script.ID, meta.Dims)
	action := engine.CardAction{Label: "Tile desktop", Action: "toggle_desktop"}
	run := &runState{res: engine.Result{Title: "Tile pin", Big: "1", MenuBar: &engine.MenuBar{Title: "Tile pin"},
		Tiles: &engine.TileBoard{Items: []engine.Tile{{Title: "Lamp", Action: &action}}}}}
	host.runs[host.runKeyOf(script.ID, script, meta, vals)] = run
	if host.menuDesktopControl(script) != "" {
		t.Fatal("host desktop footer duplicated the tile action")
	}
	host.dispatchCardAction(script, action, nil, nil)
	if !host.isDesktopWidgetEnabled(script.ID) || host.isDesktopWidgetEnabled(other.ID) {
		t.Fatal("tile action did not pin only its own component")
	}
	host.dispatchCardAction(script, action, nil, nil)
	if host.isDesktopWidgetEnabled(script.ID) {
		t.Fatal("tile action did not unpin its own component")
	}
}
