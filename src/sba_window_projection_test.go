package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/store"
)

// Exercise actual window content across home, panel, desktop, and detail
// surfaces without creating duplicate runtimes.
func TestSBAWindowProjectionHostRenderers(t *testing.T) {
	a := newTestApp(t)
	source := `<bar id="projection-host" title="Window projection" surfaces="card,panel,desktop,detail"><script><![CDATA[
let count = 0;
export default {
	render() {
		return {
			tray:{title:"one"},
			panel:h("Button",{key:"panel-action",onClick:()=>{count++}},"Panel Window "+count),
			card:h("Text",{},"Home Window "+count),
			desktop:h("Text",{},"Desktop Window "+count),
			detail:h("Text",{},"Detail Window "+count)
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
	if desktop.HasText("Panel Window 0") || desktop.HasText("Home Window 0") {
		t.Fatal("desktop used wrong presentation")
	}

	home := ui.NewTester(func() {
		_, th, snap, _ := a.barSnapshotForTheme(sc, barThemeAuto)
		a.embeddedBarContent(sc.ID, snap, th, "home", 344, 436)
	}, 344, 436)
	settle(home)
	requireText(t, home, "Home Window 0")

	// The unified editor projects each window from the same shared runtime.
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	stage := ui.NewTester(a.view, 1200, 900)
	settle(stage)
	requireText(t, stage, "Panel Window 0")
	click(t, stage, "Panel Window 0")
	if !inst.WaitIdle(time.Second) {
		t.Fatal("stage panel action timed out")
	}
	stageClick(t, stage, "desktop")
	requireText(t, stage, "Desktop Window 1")
	stageClick(t, stage, "detail")
	requireText(t, stage, "Detail Window 1")
	if a.barInsts[sc.ID] != inst {
		t.Fatal("stage forked the live window model")
	}
}
