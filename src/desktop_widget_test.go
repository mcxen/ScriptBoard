package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

func TestDesktopWidgetAgyResetsAndCardVisualQA(t *testing.T) {
	t.Cleanup(func() {
		setThemeMode(themeSystem)
		setSkin(skinDefault)
		setLang(langZH)
	})

	a := newTestApp(t, "fx")
	t.Cleanup(a.closeBarInstances)

	tpl, ok := bar.TemplateByID("agy-resets-desktop")
	if !ok {
		t.Fatal("missing agy-resets-desktop template")
	}
	if err := a.store.SaveScript(store.Script{
		ID:     "agy-resets-desktop",
		Name:   "AgyResets",
		Source: tpl.Source,
		Home:   false,
		Origin: store.OriginUser,
		Kind:   store.KindBar,
	}); err != nil {
		t.Fatalf("SaveScript: %v", err)
	}

	// Pin AgyResets as a desktop floating widget.
	a.toggleDesktopWidget("agy-resets-desktop")
	if !a.isDesktopWidgetEnabled("agy-resets-desktop") {
		t.Fatal("expected agy-resets-desktop to be pinned")
	}
	cfg := a.desktopWidgetOf("agy-resets-desktop")
	if cfg.Width != desktopWidgetDefaultBarW || cfg.Height != desktopWidgetDefaultBarH {
		t.Fatalf("unexpected default size: %dx%d", cfg.Width, cfg.Height)
	}

	// Verify auto-placement across internal/external displays.
	displays := []displayInfo{
		{ID: 1, Primary: true, Internal: true, WorkArea: mygo.Rectangle{X: 0, Y: 25, Width: 1512, Height: 957}},
		{ID: 2, Primary: false, Internal: false, WorkArea: mygo.Rectangle{X: 1512, Y: 0, Width: 2560, Height: 1415}},
	}
	exX, exY := a.resolveDesktopWidgetPos(displays, store.DesktopWidget{Display: "external"}, 344, 396, 0)
	if exX < 1512 || exY < 0 {
		t.Fatalf("external display placement out of external monitor: (%d,%d)", exX, exY)
	}

	// Render Light desktop widget window (344x436) and verify content + interaction.
	setThemeMode(themeLight)
	a.setDesktopWidget("agy-resets-desktop", store.DesktopWidget{
		Enabled:       true,
		Width:         344,
		Height:        436,
		AlwaysOnTop:   true,
		AllWorkspaces: true,
		Material:      "paper",
		Opacity:       1,
	})
	tt := ui.NewTester(func() { a.desktopWidgetView("agy-resets-desktop") }, 344, 436)
	settle(tt)

	requireText(t, tt, "AgyResets")
	requireText(t, tt, "12 周")
	requireText(t, tt, "26 周")
	savePNG(t, tt, "40-desktop-widget-agy-resets-light")

	// Interactive check: switch to 12 周 segmented option and verify heatmap updates.
	if err := tt.Click("12 周"); err != nil {
		t.Fatalf("click 12 周: %v", err)
	}
	if inst := a.barInsts["agy-resets-desktop"]; inst != nil {
		inst.WaitIdle(2 * time.Second)
	}
	settle(tt)
	requireText(t, tt, "12 周重置热力图")

	// Interactive check: drill into timeline via $ui.navStack.
	if err := tt.Click("全部 19"); err != nil {
		t.Fatalf("click 全部 19: %v", err)
	}
	if inst := a.barInsts["agy-resets-desktop"]; inst != nil {
		inst.WaitIdle(2 * time.Second)
	}
	settle(tt)
	requireText(t, tt, "重置时间线")
	requireText(t, tt, "返回")
	savePNG(t, tt, "40-desktop-widget-agy-resets-timeline")

	// Render Dark Glass desktop widget window (344x396) back on overview.
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("click 返回: %v", err)
	}
	if inst := a.barInsts["agy-resets-desktop"]; inst != nil {
		inst.WaitIdle(2 * time.Second)
	}
	settle(tt)
	setThemeMode(themeDark)
	a.setDesktopWidget("agy-resets-desktop", store.DesktopWidget{
		Enabled:       true,
		Width:         344,
		Height:        436,
		AlwaysOnTop:   true,
		AllWorkspaces: true,
		Material:      "glass",
		Opacity:       1,
	})
	ttDark := ui.NewTester(func() { a.desktopWidgetView("agy-resets-desktop") }, 344, 436)
	settle(ttDark)
	savePNG(t, ttDark, "40-desktop-widget-agy-resets-dark")

	// Render a pinned JS dashboard card (fx) as a desktop widget (340x296).
	setThemeMode(themeLight)
	a.toggleDesktopWidget("fx")
	if !a.isDesktopWidgetEnabled("fx") {
		t.Fatal("expected fx to be pinned")
	}
	ttCard := ui.NewTester(func() { a.desktopWidgetView("fx") }, 340, 296)
	settle(ttCard)
	savePNG(t, ttCard, "40-desktop-widget-card-light")

	// Verify /bar placement section renders Desktop widget row cleanly in English.
	setLang(langEN)
	a.router.Replace("/bar/agy-resets-desktop")
	ttStudio := ui.NewTester(a.view, 1180, 760)
	settle(ttStudio)
	requireText(t, ttStudio, "Desktop widget")
	onlyEnglish(t, ttStudio, "barStudio:desktopWidget")

	// Reload via MCP path keeps desktop widget state intact and cleanup removes it.
	a.reloadFromMCP()
	if !a.isDesktopWidgetEnabled("agy-resets-desktop") {
		t.Fatal("reloadFromMCP lost desktop widget state")
	}
	a.cleanupDeletedScript("agy-resets-desktop")
	if a.isDesktopWidgetEnabled("agy-resets-desktop") {
		t.Fatal("cleanupDeletedScript did not clear desktop widget state")
	}
}
