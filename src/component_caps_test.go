package main

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestComponentCapabilitiesAndMenuBarFallback(t *testing.T) {
	a := newTestApp(t)

	// gold-kv supports both Home card and Menu bar surfaces.
	gold, ok := a.store.Script("gold-kv")
	if !ok {
		t.Fatal("missing gold-kv builtin")
	}
	goldMeta, err := a.metaOf(gold)
	if err != nil {
		t.Fatalf("gold-kv meta: %v", err)
	}
	gcaps := a.capabilitiesOf(gold, goldMeta)
	if !gcaps.HasCard || !gcaps.HasMenuBar || !gcaps.HasInputs {
		t.Fatalf("gold-kv caps = %+v, want HasCard+HasMenuBar+HasInputs", gcaps)
	}

	// Degraded error state still yields a safe tray title and refresh fallback menu.
	errSum := a.resolveScriptMenuBar(gold, goldMeta, &runState{err: errors.New("network timeout")})
	if !errSum.Degraded || errSum.Title != "--" || len(errSum.Entries) == 0 {
		t.Fatalf("degraded summary = %+v", errSum)
	}

	// Minimal script without menubar/menu fields gets auto-filled title & copy/refresh entries.
	minimal := store.Script{ID: "min", Name: "Minimal"}
	minSum := a.resolveScriptMenuBar(minimal, engine.Meta{Menubar: true}, &runState{
		res: engine.Result{Title: "Minimal", Big: "42.5", Sub: "healthy"},
	})
	if minSum.Degraded || minSum.Title != "42.5" || len(minSum.Entries) < 2 {
		t.Fatalf("minimal summary = %+v", minSum)
	}
}

func TestEditorDualPreviewForGoldAndEnglish(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1360, 900)
	a.router.Push("/edit/gold-kv")
	settle(tt)

	// Dual-capability gold-kv offers both Menu panel and Both (双览) preview modes.
	requireText(t, tt, "菜单面板")
	requireText(t, tt, "双览")

	// Switch to 双览 and verify both Home card and Menu bar styles render together.
	click(t, tt, "双览")
	requireText(t, tt, "首页卡片样式")
	requireText(t, tt, "菜单栏样式")
	requireText(t, tt, "菜单栏预览")

	// Switch to 菜单面板 and verify dropdown menu entries preview renders.
	click(t, tt, "菜单面板")
	requireText(t, tt, "菜单栏预览")
	requireText(t, tt, "下拉菜单项")

	// Verify English translation of the dual preview controls.
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Menu panel")
	requireText(t, tt, "Both")
	click(t, tt, "Both")
	requireText(t, tt, "Home card style")
	requireText(t, tt, "Menu bar style")
	requireText(t, tt, "Menu bar preview")
}
