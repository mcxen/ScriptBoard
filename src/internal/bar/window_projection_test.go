package bar

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const windowProjectionSource = `<bar id="window-projection" surfaces="card,panel,desktop,dock,detail"><script><![CDATA[
let renders = 0;
export default {
	render() {
		const value = ++renders;
		const view = (title) => h("Text",{pageKey:title,preferredWidth:180,onClick:()=>{}},title+":"+value);
		return {
			tray:{title:String(value)},
			panel:view("Panel"),
			card:view("Home"),
			desktop:view("Desktop"),
			dock:view("Dock"),
			detail:view("Detail")
		};
	}
};
]]></script></bar>`

func TestWindowProjectionIndependentSnapshots(t *testing.T) {
	sp, snap, warnings, err := CheckRender(windowProjectionSource, "zh")
	if err != nil || len(warnings) != 0 {
		t.Fatalf("check: %v warnings=%v", err, warnings)
	}
	if snap.Tray == nil || snap.Tray.Title != "1" {
		t.Fatalf("shared provider should run once: %+v", snap.Tray)
	}
	for name, want := range map[string]string{
		"panel": "Panel:1", "home": "Home:1", "desktop": "Desktop:1",
		"dock": "Dock:1", "detail": "Detail:1", "overlay": "Panel:1",
	} {
		if got := CollectTexts(snap.WindowNode(name)); !slices.Contains(got, want) {
			t.Errorf("%s: %v, want %s", name, got, want)
		}
	}
	summary := snap.SurfacesSummary(sp)
	for _, st := range []SurfaceStatus{summary.Card, summary.Panel, summary.Desktop, summary.Dock, summary.Detail} {
		if !st.Present || !st.Declared || st.Fallback != "" || st.Width != 180 {
			t.Errorf("explicit surface status: %+v", st)
		}
	}
	seen := map[string]bool{}
	for _, action := range CollectActions(snap) {
		seen[action.scope] = true
	}
	for _, scope := range []string{"panel:Panel", "card:Home", "desktop:Desktop", "dock:Dock", "detail:Detail"} {
		if !seen[scope] {
			t.Errorf("missing scope %q: %v", scope, seen)
		}
	}
	h := snap.ForHibernation()
	if h.Desktop != snap.Desktop || h.Dock != snap.Dock || h.Detail != nil {
		t.Fatal("hibernation must retain independent persistent surface projections")
	}
}

func TestWindowProjectionLegacyFallbacks(t *testing.T) {
	panel := &Node{Type: "Text", Text: "panel"}
	card := &Node{Type: "Text", Text: "card"}
	snap := Snapshot{Panel: panel, Card: card}
	if snap.WindowNode("home") != card || snap.WindowNode("desktop") != panel ||
		snap.WindowNode("dock") != panel || snap.WindowNode("detail") != panel ||
		snap.WindowNode("overlay") != panel {
		t.Fatal("legacy window priority changed")
	}
	summary := snap.SurfacesSummary(Spec{})
	if summary.Desktop.Present || summary.Desktop.Fallback != "panel" ||
		summary.Dock.Present || summary.Dock.Fallback != "panel" {
		t.Fatalf("incorrect legacy statuses: %+v", summary)
	}
	snap.Panel = nil
	if snap.WindowNode("desktop") != card || snap.WindowNode("detail") != card ||
		snap.WindowNode("home") != card || snap.WindowNode("dock") != nil || snap.WindowNode("overlay") != nil {
		t.Fatal("card-only fallback changed")
	}
	if snap.SurfacesSummary(Spec{}).Desktop.Fallback != "card" {
		t.Fatal("desktop should fall back to card only after panel")
	}
	snap.Panel, snap.Card = panel, nil
	if snap.WindowNode("home") != panel {
		t.Fatal("legacy home must use panel when card absent")
	}
}

func TestWindowProjectionDesktopAndDockOnly(t *testing.T) {
	for _, role := range []string{"desktop", "dock"} {
		t.Run(role, func(t *testing.T) {
			source := `<bar id="only-window" surfaces="` + role + `"><script><![CDATA[
export default {
	render() { return {` + role + `:h("Text",{},"Only window")} }
};
]]></script></bar>`
			sp, snap, warnings, err := CheckRender(source, "en")
			if err != nil || len(warnings) != 0 {
				t.Fatalf("%s: %v warnings=%v", role, err, warnings)
			}
			if !sp.DeclaresSurface(role) || !slices.Contains(CollectTexts(snap.WindowNode(role)), "Only window") {
				t.Fatalf("missing %s projection: %+v", role, snap)
			}
			for _, absent := range []string{"home", "panel", "detail"} {
				if snap.WindowNode(absent) != nil {
					t.Errorf("%s-only source rendered unexpected %s", role, absent)
				}
			}
			missing := strings.Replace(source, "return {"+role, "return {panel", 1)
			_, _, warnings, err = CheckRender(missing, "en")
			if err != nil || !strings.Contains(strings.Join(warnings, "\n"), "no "+role+" output") {
				t.Fatalf("missing declared %s warning: %v %v", role, warnings, err)
			}
		})
	}
}

func TestWindowProjectionLiveActionsRemainScopedAcrossRenders(t *testing.T) {
	inst, err := NewInstance(Spec{ID: "window-actions", Script: `
let desktop = 0, dock = 0, panel = 0;
export default {
	render() {
		return {
			tray:{title:[desktop,dock,panel].join("/")},
			panel:h("Button",{key:"same",onClick:()=>{panel++}},"Panel"),
			desktop: desktop === 0 ? h("Button",{key:"same",onClick:()=>{desktop++}},"Desktop") : null,
			dock:h("Button",{key:"same",onClick:()=>{dock++}},"Dock")
		};
	}
};`}, Options{Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(time.Second) {
		t.Fatal("startup timed out")
	}
	first := inst.Snapshot()
	dispatch := inst.ActionsFor(first)
	dispatch(first.Desktop.OnClickID, nil)
	if !inst.WaitIdle(time.Second) {
		t.Fatal("desktop callback timed out")
	}
	next := inst.Snapshot()
	if next.Desktop != nil || next.Dock == nil || next.Panel == nil || next.Tray.Title != "1/0/0" {
		t.Fatalf("unexpected first action result: %+v", next)
	}
	if first.RemapAction(next, first.Desktop.OnClickID) != "" {
		t.Fatal("removed desktop action remapped to another surface")
	}
	if first.ForHibernation().RemapAction(next, first.Dock.OnClickID) != next.Dock.OnClickID {
		t.Fatal("dock action not remapped on shared snapshot")
	}
	dispatch(first.Desktop.OnClickID, nil)
	dispatch(first.Dock.OnClickID, nil)
	if !inst.WaitIdle(time.Second) {
		t.Fatal("stale callback timed out")
	}
	if got := inst.Snapshot().Tray.Title; got != "1/1/0" {
		t.Fatalf("stale callback moved between windows: %q", got)
	}
}
