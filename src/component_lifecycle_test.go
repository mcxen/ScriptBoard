package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

const lifecycleSource = `<bar id="lifecycle" title="Lifecycle" refresh="30s">
<permissions><task/></permissions>
<script><![CDATA[
let count = 0;
export default {
  render() {
    const task = $metrix.task.read();
    const label = "Task " + (task ? task.progress : 0) + "% " + count;
    return {tray:{title:label},
      panel:h("Column", {preferredWidth:300, padding:12},
        h("Text", {}, label), h("Button", {key:"add", onClick:()=>count++}, "Add")),
      detail:h("Text", {}, "Task details")};
  }
};
]]></script></bar>`

func TestSharedBarSurfacesAndPause(t *testing.T) {
	host := newTestApp(t)
	script, err := host.importBarSource(lifecycleSource)
	if err != nil {
		t.Fatal(err)
	}
	host.set.HomeViews = nil
	host.set.SetViewLayout(store.HomeView{ID: "custom", Name: "Demo", SizeMode: 1})
	host.setComponentHomeView(script, "custom", true)
	host.set.ActiveHomeView = "custom"
	inst, _, err := host.ensureBarInstance(script)
	if err != nil || !inst.WaitIdle(time.Second) {
		t.Fatal("startup", err)
	}
	home := ui.NewTester(host.view, 1120, 720)
	flyout := ui.NewTester(func() {
		host.barFlyoutView(script.ID, newBarViewport(inst, 320), nil)
	}, 300, 320)
	wait := func(label string) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			settle(home)
			settle(flyout)
			if home.HasExactText(label) && flyout.HasExactText(label) {
				return
			}
			time.Sleep(15 * time.Millisecond)
		}
		t.Fatalf("missing %q on home %v or panel %v", label, home.Texts(), flyout.Texts())
	}
	wait("Task 0% 0")
	dir := bar.ComponentDataDir(host.dataDir, script.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task.json"), []byte(`{"runId":"run","status":"waiting","completed":2,"total":5,"requestId":"one"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	wait("Task 40% 0")
	click(t, home, "Add")
	wait("Task 40% 1")
	click(t, flyout, "Add")
	wait("Task 40% 2")
	if host.router.Path() != "/" {
		t.Fatal("embedded button opened the card")
	}
	placement := host.barPlacement(script.ID)
	placement.Enabled = false
	host.setBarPlacement(script.ID, placement)
	settle(home)
	if !inst.Snapshot().Retired() || host.barInsts[script.ID] != nil || host.componentInMenuBar(script) {
		t.Fatal("stopped instance or tray survived")
	}
	absent(t, home, "Task 40% 0")
	if !slices.Contains(host.set.ViewLayout(*host.activeHomeView()).Scripts, script.ID) {
		t.Fatal("pausing erased custom view membership")
	}
	host.refreshAllHome(host.activeHomeScripts())
	preview := ui.NewTester(func() {
		host.barSnapshotForTheme(script, barThemeAuto)
	}, 340, 240)
	settle(preview)
	if host.barInsts[script.ID] != nil {
		t.Fatal("preview or refresh restarted stopped instance")
	}
	host.setComponentEnabled(script, true)
	wait("Task 40% 0")
	if !host.componentInMenuBar(script) || host.barInsts[script.ID] == inst {
		t.Fatal("resume did not restore placement and a fresh instance")
	}
	click(t, home, "Task 40% 0")
	if host.router.Path() != "/full/"+script.ID {
		t.Fatalf("card opened %s", host.router.Path())
	}
	requireText(t, home, "Task details")
}

func TestComponentRefreshPlacementPolicy(t *testing.T) {
	host := newTestApp(t)
	// Keep the first tick's finite wake budget available to the card under test.
	for _, sc := range host.barScripts() {
		host.setComponentEnabled(sc, false)
	}
	script, err := host.importBarSource(lifecycleSource)
	if err != nil {
		t.Fatal(err)
	}
	host.setComponentInMenuBar(script, false)
	host.set.HomeViews = nil
	host.set.SetViewLayout(store.HomeView{ID: "active"})
	host.setComponentHomeView(script, "active", true)
	host.set.ActiveHomeView = "active"
	now := time.Now()
	last := map[string]time.Time{}
	host.refreshBarsDue(now, last)
	if last[script.ID] != now {
		t.Fatal("custom-only card skipped")
	}
	host.setPaused(true)
	now = now.Add(time.Minute)
	host.refreshBarsDue(now, last)
	if last[script.ID] == now {
		t.Fatal("hidden main window refreshed a foreground-only card")
	}
	host.set.SetDesktop(script, store.DesktopWidget{Enabled: true})
	if !host.barInsts[script.ID].WaitIdle(time.Second) {
		t.Fatal("startup did not settle")
	}
	host.refreshBarsDue(now, last)
	if last[script.ID] != now {
		t.Fatal("desktop-only widget skipped")
	}
	host.set.UpdateComponent(script, func(c *store.ComponentConfig) { c.Desktop = nil })
	host.setComponentInMenuBar(script, true)
	now = now.Add(time.Minute)
	host.barInsts[script.ID].WaitIdle(time.Second)
	host.refreshBarsDue(now, last)
	if last[script.ID] != now {
		t.Fatal("background tray skipped")
	}
}

func TestScriptPlacementPreservesClickAndPin(t *testing.T) {
	host := newTestApp(t)
	script := store.Script{ID: "js-placement", Name: "Test", Origin: store.OriginUser,
		Source: `export function meta(){return {name:"Test",menubar:true}} export function render(){return {big:"1",menubar:{click:"open"}}}`}
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	host.setComponentInMenuBar(script, true)
	_, run, ok := host.menuBarCard(script.ID)
	if !ok || run.err != nil {
		t.Fatal("script unavailable")
	}
	placement := host.placementFor(script)
	placement.LeftSidebar = true
	host.setBarPlacement(script.ID, placement)
	if mode, _ := host.scriptMenuBarKind(script, run.res); mode != "open" {
		t.Fatalf("sidebar changed click mode to %q", mode)
	}
	host.setComponentInMenuBar(script, false)
	if saved := host.store.Settings().Placement(script.ID, false); saved.MenuBar || !saved.LeftSidebar {
		t.Fatalf("unexpected saved placement: %+v", saved)
	}
}

func TestPanelActionsAndSubmenus(t *testing.T) {
	host := newTestApp(t)
	oldCopy := copyText
	t.Cleanup(func() { copyText = oldCopy })
	copied := ""
	copyText = func(text string) { copied = text }
	script := store.Script{ID: "demo", Name: "Demo"}
	run := &runState{res: engine.Result{Big: "42", Menu: []engine.MenuEntry{
		{Label: "First", Action: "copy_headline"},
		{Label: "Unavailable", Disabled: true, Copy: "disabled"},
		{Label: "Submenu", Items: []engine.MenuEntry{{Label: "Nested", Copy: "nested"}}},
		{Label: "A"}, {Label: "B"}, {Label: "C"}, {Label: "Seventh", Copy: "last"},
	}}}
	tt := ui.NewTester(func() {
		host.renderScriptMenuCard(script, run, engine.Meta{}, barThemeFor(barThemeAuto), false)
	}, 340, 620)
	click(t, tt, "First")
	if copied != "42" {
		t.Fatalf("copy_headline returned %q", copied)
	}
	_ = tt.Click("Unavailable")
	if copied != "42" {
		t.Fatal("disabled action executed")
	}
	click(t, tt, "Submenu")
	click(t, tt, "Nested")
	if copied != "nested" {
		t.Fatal("submenu action failed")
	}
	click(t, tt, "Seventh")
	if copied != "last" {
		t.Fatal("action past old six-row limit unavailable")
	}
}

func TestBarReimportKeepsSettingsAndDeleteClearsThem(t *testing.T) {
	host := newTestApp(t)
	script, err := host.importBarSource(lifecycleSource)
	if err != nil {
		t.Fatal(err)
	}
	host.setComponentHome(script, true)
	script.Name, script.Home = "Personal", true
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	host.set.SetParam(script, "token", "private")
	host.set.Grants = map[string][]string{script.ID: {"notifications"}}
	host.set.UpdateComponent(script, func(c *store.ComponentConfig) { c.Home.Style = "saved" })
	host.persistSettings()
	reimported, err := host.importBarSource(lifecycleSource)
	if err != nil || reimported != script {
		t.Fatalf("reimport changed metadata: %v %v", reimported, err)
	}
	if err := host.deleteComponent(script.ID); err != nil {
		t.Fatal(err)
	}
	if err := host.store.Reload(); err != nil {
		t.Fatal(err)
	}
	for _, settings := range []store.Settings{host.set, host.store.Settings()} {
		if settings.ParamsFor(script.ID) != nil || settings.Grants[script.ID] != nil || settings.Config(script).Home.Style != "" {
			t.Fatal("stale settings survived deletion")
		}
	}
}
