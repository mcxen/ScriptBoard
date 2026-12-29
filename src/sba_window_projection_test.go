package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/store"
)

// Exercise the actual window content and all three dock edges. The source
// fixture has no network/OS dependencies and each edge reads the same runtime.
func TestSBAWindowProjectionHostRenderers(t *testing.T) {
	a := newTestApp(t)
	source := `<bar id="projection-host" title="Window projection" surfaces="card,panel,desktop,dock,detail"><script><![CDATA[
let dockCount = 0;
export default {
	render() {
		return {
			tray:{title:"one"},
			panel:h("Text",{},"Panel Window"),
			card:h("Text",{},"Home Window"),
			desktop:h("Text",{},"Desktop Window "+dockCount),
			dock:h("Button",{key:"dock-action",onClick:()=>{dockCount++}},"Dock Window "+dockCount),
			detail:h("Text",{},"Detail Window")
		};
	}
};
]]></script></bar>`
	sc, err := a.importBarComponent(source, store.OriginUser, "", true)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil || inst == nil || !inst.WaitIdle(time.Second) {
		t.Fatalf("runtime: %v", err)
	}

	desktop := ui.NewTester(func() { a.desktopWidgetView(sc.ID) }, 344, 436)
	settle(desktop)
	requireText(t, desktop, "Desktop Window 0")
	if desktop.HasText("Panel Window") || desktop.HasText("Home Window") {
		t.Fatal("desktop used wrong presentation")
	}

	home := ui.NewTester(func() {
		_, th, snap, _ := a.barSnapshotForTheme(sc, barThemeAuto)
		a.embeddedBarContent(sc.ID, snap, th, "home")
	}, 344, 436)
	settle(home)
	requireText(t, home, "Home Window")

	overlay := ui.NewTester(func() { a.liveBarPanel(sc, "overlay") }, 344, 436)
	settle(overlay)
	requireText(t, overlay, "Panel Window")

	for count, edge := range []string{"left", "right", "bottom"} {
		t.Run(edge, func(t *testing.T) {
			dock := ui.NewTester(func() {
				switch edge {
				case "bottom":
					a.renderBarDockBottom(pal(), []store.Script{sc})
				default:
					a.renderBarDockSide(pal(), []store.Script{sc}, edge == "right")
				}
			}, 420, 500)
			settle(dock)
			label := fmt.Sprintf("Dock Window %d", count)
			requireText(t, dock, label)
			if dock.HasText("Panel Window") || dock.HasText("Home Window") {
				t.Fatal("dock used wrong presentation")
			}
			if a.barInsts[sc.ID] != inst {
				t.Fatal("window spawned a second runtime")
			}
			click(t, dock, label)
			if !inst.WaitIdle(time.Second) {
				t.Fatal("dock click timed out")
			}
			settle(dock)
			requireText(t, dock, fmt.Sprintf("Dock Window %d", count+1))
		})
	}

	// A desktop window opened after all three dock clicks reflects identical
	// component state, even though its presentation is a separate tree.
	desktopAfter := ui.NewTester(func() { a.desktopWidgetView(sc.ID) }, 344, 436)
	settle(desktopAfter)
	requireText(t, desktopAfter, "Desktop Window 3")
	// The unified editor must project exactly what the real window showed,
	// not silently substitute the generic panel for desktop or dock.
	a.router.Push(componentEditorURL(sc.ID, "desktop"))
	stage := ui.NewTester(a.view, 1200, 900)
	settle(stage)
	requireText(t, stage, "Desktop Window 3")
	stageClick(t, stage, "dock")
	requireText(t, stage, "Dock Window 3")
	click(t, stage, "Dock Window 3")
	if !inst.WaitIdle(time.Second) {
		t.Fatal("stage dock action timed out")
	}
	stageClick(t, stage, "desktop")
	requireText(t, stage, "Desktop Window 4")
	if a.barInsts[sc.ID] != inst {
		t.Fatal("stage forked the live window model")
	}
}
