package main

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"scriptboard/src/internal/store"
	"slices"
	"testing"
	"time"
)

func TestSurfaceConfigImmediateWhileSourceDraftStaysIndependent(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{ID: "surface-js-test", Name: "saved", Home: true, Source: `export function meta(){return {name:"Scope",menubar:true,vars:[],sources:{}}} export function render(){return {title:"Scope",big:"7"}}`}
	if e := a.store.SaveScript(sc); e != nil {
		t.Fatal(e)
	}
	a.openEditor(sc.ID)
	if a.draftDirty() {
		t.Fatal("opened clean source is dirty")
	}
	a.setComponentHome(sc, false)
	a.setComponentEnabled(sc, false)
	if a.draftDirty() || a.componentActive(sc) {
		t.Fatal("placement dirtied source or remained active")
	}
	a.draft.Name = "new name"
	if !a.draftDirty() {
		t.Fatal("name was not dirty")
	}
	a.setComponentEnabled(sc, true)
	a.setComponentInMenuBar(sc, true)
	reopened, e := store.Open(filepath.Dir(a.store.Path()))
	if e != nil {
		t.Fatal(e)
	}
	s, _ := reopened.Script(sc.ID)
	c := reopened.Settings().Config(s)
	if s.Name != "saved" || c.Home.Visible || !c.Enabled || !c.MenuBar.Visible {
		t.Fatalf("incorrect immediate state: %+v %+v", s, c)
	}
	a.saveDraft()
	s, _ = a.store.Script(sc.ID)
	if s.Name != "new name" || s.Home || a.draftDirty() {
		t.Fatal("stale draft overwrote config")
	}
	// A master pause keeps each selected target; re-enabling does not invent a target.
	a.setComponentEnabled(s, false)
	c = a.componentConfig(s)
	if !c.MenuBar.Visible || a.componentInMenuBar(s) || a.componentActive(s) {
		t.Fatal(c)
	}
	a.setComponentEnabled(s, true)
	if !a.componentInMenuBar(s) || a.componentConfig(s).Home.Visible {
		t.Fatal("did not restore selected outlet")
	}
}
func TestTableDraftContentIsDetachedAndDirty(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{ID: "surface-table-test", Kind: store.KindTable, Name: "rows", Table: &store.Table{Columns: []string{"a"}, Rows: [][]string{{"one"}}}}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	a.openEditor(sc.ID)
	a.draft.Table.Rows[0][0] = "two"
	if !a.draftDirty() || !a.draftHasLocalEdits() || a.editorBase.Table.Rows[0][0] != "one" {
		t.Fatal("table edit lost or edited the saved baseline")
	}
	a.setComponentHome(sc, true)
	a.openEditor(sc.ID)
	if a.draft.Table.Rows[0][0] != "two" {
		t.Fatal("config reload discarded uncommitted table edit")
	}
	a.saveTable()
	stored, _ := a.store.Script(sc.ID)
	if a.draftDirty() || a.draftHasLocalEdits() || stored.Table.Rows[0][0] != "two" || !stored.Home {
		t.Fatal("table did not commit independently")
	}
}
func TestWindowBindingsReuseOneProviderAcrossEverySurface(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{ID: "window-sharing", Name: "Offline", Source: `export function meta(){return {name:"Offline",menubar:true,sources:{}}} export function render(){return {title:"One provider",big:"42"}}`}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	var first *runState
	var key string
	for _, surface := range []string{"home", "panel", "detail", "desktop", "dock", "menubar", "home"} {
		m := a.presentComponent(sc, componentWindowRequest{Surface: surface})
		if m.Err != nil || m.Run == nil {
			t.Fatal(surface, m.Err)
		}
		if first == nil {
			first, key = m.Run, m.DataKey
		}
		if m.Run != first || m.DataKey != key || m.ComponentID != sc.ID || m.Surface != surface {
			t.Fatal("window spawned a separate provider", surface)
		}
	}
	if first.res.Big != "42" {
		t.Fatalf("unexpected shared value: %#v", first.res)
	}
	a.setComponentEnabled(sc, false)
	a.refreshScript(sc)
	if state := a.presentComponent(sc, componentWindowRequest{Surface: "home"}); state.Err == nil {
		t.Fatal("disabled provider still executing")
	}
}
func TestMenuSortCrossFormatAndRestore(t *testing.T) {
	a := newTestApp(t)
	x := store.Script{ID: "sort-js", Name: "x", Source: `export function meta(){return {name:"Sort",menubar:true,sources:{}}} export function render(){return {big:"1"}}`}
	y := store.Script{ID: "sort-bar", Kind: store.KindBar, Name: "y", Source: `<bar id="sort-bar" title="Sort"><script><![CDATA[export default {render(){return {tray:{title:"T"}}} }]]></script></bar>`}
	for _, s := range []store.Script{x, y} {
		if e := a.store.SaveScript(s); e != nil {
			t.Fatal(e)
		}
	}
	a.setComponentInMenuBar(x, true)
	next := a.set
	next.UpdateComponent(y, func(c *store.ComponentConfig) { c.MenuBar.Visible = true; c.MenuBar.Order = 1000 })
	if !a.commitSurfaceSettings(next) {
		t.Fatal("setup")
	}
	ids := func() []string {
		var ids []string
		for _, sc := range a.orderedMenuComponents() {
			ids = append(ids, sc.ID)
		}
		return ids
	}
	before := ids()
	delta := slices.Index(before, x.ID) - slices.Index(before, y.ID)
	if delta == 0 {
		t.Fatal(before)
	}
	a.moveMenuComponent(y.ID, delta)
	now := ids()
	if slices.Index(now, y.ID) >= slices.Index(now, x.ID) {
		t.Fatal(now)
	}
	re, e := store.Open(filepath.Dir(a.store.Path()))
	if e != nil {
		t.Fatal(e)
	}
	s := re.Settings()
	if s.Config(y).MenuBar.Order >= s.Config(x).MenuBar.Order {
		t.Fatal("ordering did not persist")
	}
}

func TestPausedComponentOutletTogglesNeverResumeTheProvider(t *testing.T) {
	a := newTestApp(t)
	for _, sc := range []store.Script{{ID: "outlet", Source: `export function meta(){return {name:"Outlet",menubar:true,sources:{}}}export function render(){return {big:"0"}}`}, {ID: "outlet-bar", Kind: store.KindBar, Source: `<bar id="outlet-bar" title="Outlet"><script><![CDATA[export default {render(){return {tray:{title:"hi"}}}}]]></script></bar>`}} {
		if err := a.store.SaveScript(sc); err != nil {
			t.Fatal(err)
		}
		a.setComponentEnabled(sc, false)
		for _, on := range []bool{true, false, true} {
			a.setComponentInMenuBar(sc, on)
			cfg := a.componentConfig(sc)
			if cfg.Enabled || cfg.MenuBar.Visible != on || a.componentInMenuBar(sc) {
				t.Fatal("coupled switches", sc.ID, on, cfg)
			}
		}
	}
}
func TestBarWindowBindingsUseOneMountedInstance(t *testing.T) {
	a := newTestApp(t)
	sc, err := a.importBarSource(`<bar id="window-bindings" title="Offline"><script><![CDATA[export default {render(){return {tray:{title:"ok"},detail:{type:"text",value:"shared"}}}}]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	bind := func(surface string) componentWindowModel {
		var model componentWindowModel
		tester := ui.NewTester(func() {
			model = a.presentComponent(sc, componentWindowRequest{Surface: surface, Theme: barThemeAuto})
			ui.Text("bound")
		}, 390, 240)
		settle(tester)
		return model
	}
	first := bind("panel")
	if first.Err != nil || first.BarInstance == nil {
		t.Fatal("could not mount test provider", first.Err)
	}
	if !first.BarInstance.WaitIdle(time.Second) {
		t.Fatal("offline fixture did not settle")
	}
	for _, kind := range []string{"home", "menubar", "desktop", "dock", "detail"} {
		v := bind(kind)
		if v.Err != nil || v.BarInstance != first.BarInstance || v.DataKey != first.DataKey || v.BarSnapshot.Tray == nil || v.BarSnapshot.Tray.Title != "ok" {
			t.Fatal("independent window state", kind, v.Err)
		}
	}
}
