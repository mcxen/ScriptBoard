package main

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

// Deleting a script from the menu manager has to clean up everything the app
// remembers about it: the menu bar list, the home cards, the placements and the
// page that was showing it. It used to only delete the file.
func TestDeleteComponentCleansEveryPlace(t *testing.T) {
	a := newTestApp(t)
	a.store.SaveScript(store.Script{
		ID: "del-target", Name: "Del Target", Origin: store.OriginUser, Home: true,
		Source: `export function meta() { return { name: "Del Target", menubar: true, platform: ["desktop"], needs: [], sources: {} }; }
export function render() { return { title: "Del Target", big: "1", sub: "", lines: [], chart: null }; }`,
	})
	sc, _ := a.store.Script("del-target")
	a.setComponentInMenuBar(sc, true)
	// A custom view that lists it, so the cleanup has something to clean.
	a.set.HomeViews = append(a.set.HomeViews, store.HomeView{ID: "v-del-test", Name: "Del test", Scripts: []string{"del-target"}})
	a.persistSettings()
	if !a.componentInMenuBar(sc) {
		t.Fatalf("componentInMenuBar = false after switching it on")
	}

	a.router.Push("/edit/del-target")
	a.askDelete(sc)
	if _, ok := a.store.Script("del-target"); !ok {
		t.Fatalf("askDelete deleted before the confirmation")
	}
	a.confirmDeleteComponent()

	if _, ok := a.store.Script("del-target"); ok {
		t.Fatalf("script still in the store after the confirmation")
	}
	for _, id := range a.set.MenuBar {
		if id == "del-target" {
			t.Fatalf("script left in the menu bar list")
		}
	}
	if _, ok := a.set.BarPlacements["del-target"]; ok {
		t.Fatalf("script left in the placements")
	}
	for _, v := range a.set.HomeViews {
		for _, id := range v.Scripts {
			if id == "del-target" {
				t.Fatalf("script left in home view %q", v.ID)
			}
		}
	}
	if path := a.router.Path(); path != "/edit" {
		t.Fatalf("route after deleting the edited script = %q, want /edit", path)
	}
}

// A .bar component goes through the same door, so its data folder, tray and
// placement go with it.
func TestDeleteBarComponentTakesItsDataAndPlacement(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	sc, err := a.importBarSource(bar.BuiltinWeatherBar)
	if err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	pl := a.barPlacement(sc.ID)
	pl.Enabled, pl.MenuBar = true, true
	a.setBarPlacement(sc.ID, pl)

	dir := bar.ComponentDataDir(a.dataDir, sc.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}

	a.router.Push("/bar/" + sc.ID)
	a.selectBarComponent(sc.ID)
	cur, _ := a.store.Script(sc.ID)
	a.askDelete(cur)
	a.confirmDeleteComponent()

	if _, ok := a.store.Script(sc.ID); ok {
		t.Fatalf("component still in the store")
	}
	if _, ok := a.set.BarPlacements[sc.ID]; ok {
		t.Fatalf("component left in the placements")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("data folder still there: %v", err)
	}
	if path := a.router.Path(); path != "/bar" {
		t.Fatalf("route after deleting the component = %q, want /bar", path)
	}
}

// One switch, one meaning: a .bar component is in the menu bar when it is both
// enabled and placed there, and turning the placement on starts it.
func TestComponentInMenuBarAgreesForBothKinds(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	sc, err := a.importBarSource(bar.BuiltinWeatherBar)
	if err != nil {
		t.Fatalf("importBarSource: %v", err)
	}

	a.setComponentInMenuBar(sc, false)
	pl := a.barPlacement(sc.ID)
	if a.componentInMenuBar(sc) || pl.MenuBar {
		t.Fatalf("component still reported in the menu bar after switching it off")
	}
	if !pl.Enabled {
		t.Fatalf("switching the menu bar off also stopped the component")
	}
	a.setComponentInMenuBar(sc, true)
	pl = a.barPlacement(sc.ID)
	if !a.componentInMenuBar(sc) || !pl.MenuBar || !pl.Enabled {
		t.Fatalf("placement = %+v after switching it on", pl)
	}
	a.setBarPlacement(sc.ID, store.BarPlacement{Enabled: false, MenuBar: true})
	if a.componentInMenuBar(sc) {
		t.Fatalf("a stopped component reported as in the menu bar")
	}

	// A script keeps its own list, and the same helper reads it.
	script, _ := a.store.Script("weather")
	a.setComponentInMenuBar(script, true)
	if !a.componentInMenuBar(script) || !a.menuBarOn("weather") {
		t.Fatalf("script not in the menu bar after switching it on")
	}
	a.setComponentInMenuBar(script, false)
	if a.componentInMenuBar(script) {
		t.Fatalf("script still in the menu bar")
	}
}

// The menu manager's "more" menu offers delete on both kinds, and it asks
// before deleting. Cancelling keeps the component.
func TestMenuManagerMoreMenuAsksBeforeDeleting(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	sc, err := a.importBarSource(bar.BuiltinWeatherBar)
	if err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	a.router.Push("/bar/" + sc.ID)
	a.selectBarComponent(sc.ID)

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)
	click(t, tt, "菜单管理")
	settle(tt)
	click(t, tt, "更多操作")
	settle(tt)
	requireText(t, tt, "删除组件")
	click(t, tt, "删除组件")
	settle(tt)
	requireText(t, tt, "确认删除")
	savePNG(t, tt, "56-delete-confirm")

	// Cancel keeps it.
	click(t, tt, "取消")
	settle(tt)
	if _, ok := a.store.Script(sc.ID); !ok {
		t.Fatalf("cancelling deleted the component")
	}
	absent(t, tt, "确认删除")

	// Confirm deletes it.
	click(t, tt, "更多操作")
	settle(tt)
	click(t, tt, "删除组件")
	settle(tt)
	click(t, tt, "确认删除")
	settle(tt)
	if _, ok := a.store.Script(sc.ID); ok {
		t.Fatalf("component survived the confirmation")
	}
	requireText(t, tt, "菜单管理")
}

// A stopped component still shows where it is set to appear, instead of hiding
// the whole section and leaving a hint about a switch that is not there.
func TestStoppedComponentStillShowsItsPlaces(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	sc, err := a.importBarSource(bar.BuiltinWeatherBar)
	if err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	pl := a.barPlacement(sc.ID)
	pl.Enabled = false
	pl.MenuBar = true
	pl.LeftSidebar = true
	a.setBarPlacement(sc.ID, pl)
	a.router.Push("/bar/" + sc.ID)
	a.selectBarComponent(sc.ID)

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)
	click(t, tt, "菜单管理")
	settle(tt)
	requireText(t, tt, "已停用")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "组件已停用，下列位置暂不生效")
	click(t, tt, "更多位置")
	settle(tt)
	requireText(t, tt, "左侧栏")
	savePNG(t, tt, "57-stopped-places")

	// Walking down the list with the component stopped still names its places.
	if status, live := a.componentStatus(sc); live || status != tr("已停用") {
		t.Fatalf("componentStatus = %q, %v; want the stopped label", status, live)
	}
}

// On a phone the header switch has its name in front of it, so it reads as the
// menu bar switch instead of a bare toggle.
func TestPhoneHeaderNamesTheMenuBarSwitch(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.selectBarComponent("fx")
	a.router.Push("/bar/fx")

	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	// The label, not the 菜单栏预览 caption of the preview card.
	if !tt.HasExactText("菜单栏") {
		t.Fatalf("the phone header has no 菜单栏 label; texts: %s", strings.Join(tt.Texts(), " | "))
	}
	savePNG(t, tt, "58-phone-menu-switch")
}
