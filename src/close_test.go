package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// Closing the main window dismisses it to tray mode (hidden window + minimal
// tray icon + accessory Dock policy on macOS); once the app is quitting, the
// window actually closes.
func TestClosingTheMainWindowHidesToMinimalTray(t *testing.T) {
	a := newTestApp(t, "fx")
	var policies []mygo.ActivationPolicy
	oldPolicy := setActivationPolicy
	setActivationPolicy = func(p mygo.ActivationPolicy) { policies = append(policies, p) }
	defer func() { setActivationPolicy = oldPolicy }()

	e := &mygo.CloseEvent{}
	a.onMainClose(e, a.hideMainWindow)
	if !e.DefaultPrevented() || !a.mainHidden {
		t.Fatalf("prevented=%v mainHidden=%v, want close cancelled and main window hidden", e.DefaultPrevented(), a.mainHidden)
	}
	if runtime.GOOS == "darwin" {
		if len(policies) != 1 || policies[0] != mygo.ActivationPolicyAccessory {
			t.Fatalf("macOS policies on hide = %v, want [accessory]", policies)
		}
	}

	// Minimal app tray menu exposes Show Main Window, Settings, and Quit.
	items := a.appTrayMenu().Items()
	var labels []string
	for _, it := range items {
		if it.Label != "" {
			labels = append(labels, it.Label)
		}
	}
	wantLabels := []string{appName(), tr("显示主窗口"), tr("设置"), tr("退出")}
	for _, want := range wantLabels {
		found := false
		for _, got := range labels {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("appTrayMenu missing %q in %v", want, labels)
		}
	}

	// Removing the last widget from the menu bar while hidden must not pop the main window back open.
	a.setMenuBarOn("fx", true)
	a.setMenuBarOn("fx", false)
	if !a.mainHidden {
		t.Fatal("removing the last menubar widget unexpectedly reopened the main window")
	}

	// Reopening restores mainHidden=false and macOS regular Dock policy.
	a.showWindow()
	if a.mainHidden {
		t.Fatal("showWindow did not clear mainHidden")
	}
	if runtime.GOOS == "darwin" {
		if len(policies) < 2 || policies[len(policies)-1] != mygo.ActivationPolicyRegular {
			t.Fatalf("macOS policies after showWindow = %v, want trailing regular", policies)
		}
	}

	a.quitting = true
	e = &mygo.CloseEvent{}
	a.onMainClose(e, a.hideMainWindow)
	if e.DefaultPrevented() || a.mainHidden {
		t.Errorf("while quitting: prevented=%v mainHidden=%v: the window must close", e.DefaultPrevented(), a.mainHidden)
	}
}

// Viewing component details from a menubar item opens a standalone detail view
// without waking up the hidden main window.
func TestMenubarDetailDoesNotOpenMainWindow(t *testing.T) {
	a := newTestApp(t, "fx", "sb-ping")
	t.Cleanup(a.closeBarInstances)
	oldPolicy := setActivationPolicy
	setActivationPolicy = func(mygo.ActivationPolicy) {}
	defer func() { setActivationPolicy = oldPolicy }()

	a.hideMainWindow()
	var opened []string
	a.openDetailHook = func(id string) { opened = append(opened, id) }

	// 1. .bar tray menu "打开组件详情" opens standalone detail without showing main window.
	menu := a.barTrayMenu("sb-ping", nil, false)
	clicked := false
	for _, it := range menu.Items() {
		if it.Label == tr("打开组件详情") && it.Click != nil {
			it.Click(it, nil)
			clicked = true
			break
		}
	}
	if !clicked {
		t.Fatal("barTrayMenu missing 打开组件详情 item")
	}
	if !a.mainHidden || len(opened) != 1 || opened[0] != "sb-ping" {
		t.Fatalf("bar tray detail: mainHidden=%v opened=%v", a.mainHidden, opened)
	}

	// 2. JS script tray menu "open" action also opens standalone detail without showing main window.
	sc, ok := a.store.Script("fx")
	if !ok {
		t.Fatal("missing builtin fx")
	}
	act := a.menuActionWithState(sc, nil, "open")
	if act == nil {
		t.Fatal("missing open menu action")
	}
	act(nil, nil)
	if !a.mainHidden || len(opened) != 2 || opened[1] != "fx" {
		t.Fatalf("js tray open action: mainHidden=%v opened=%v", a.mainHidden, opened)
	}

	// 3. ClickMode honors declared click: "panel" so clicking a script icon shows a panel instead of forcing main window.
	if got := (store.BarPlacement{}).ClickMode(&engine.MenuBar{Click: "panel"}); got != "panel" {
		t.Fatalf("ClickMode(panel) = %q, want panel", got)
	}

	// 4. Standalone detail window renders both .bar and JS script cleanly.
	ttBar := ui.NewTester(func() { a.detailWindowView("sb-ping") }, 820, 600)
	settle(ttBar)
	requireText(t, ttBar, a.scriptDisplayName(store.Script{ID: "sb-ping", Name: "Ping Monitor"}))

	ttJS := ui.NewTester(func() { a.detailWindowView("fx") }, 820, 600)
	settle(ttJS)
	requireText(t, ttJS, a.scriptDisplayName(sc))
}

// The settings have a Quit, since closing the window no longer ends the app.
func TestSettingsHaveAQuit(t *testing.T) {
	a := newTestApp(t)
	quits := 0
	old := quitApp
	quitApp = func() { quits++ }
	defer func() { quitApp = old }()
	tt := ui.NewTester(a.settingsView, 780, 640)
	settle(tt)
	settle(tt)
	click(t, tt, "关于")
	click(t, tt, "退出应用")
	if quits != 1 {
		t.Errorf("quit %d times, want once", quits)
	}
}
