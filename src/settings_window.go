package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The settings open in a window of their own on a computer: they are a page of
// rows, which is best at its own narrow width, not stretched over the main
// window, and the main window stays where it was. A phone has one screen, and
// there the settings are a page of it (/settings).

const (
	settingsWidth  = 780
	settingsHeight = 640
)

// goTo is where a click on a place of the sidebar or the tab bar goes: the page,
// or, for the settings on a computer, their window.
func (a *app) goTo(path string) {
	if path == "/settings" && !isMobile() {
		if a.openSettingsHook != nil {
			a.openSettingsHook()
			return
		}
		if a.win != nil {
			a.openSettings()
			return
		}
	}
	if a.router != nil && a.router.Path() == path {
		return
	}
	a.router.Push(path)
}

// openSettings shows the settings window, opening it the first time.
func (a *app) openSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	w := mygo.NewWindow(framedOptions(mygo.WindowOptions{
		Title:     tr("设置"),
		Width:     settingsWidth,
		Height:    settingsHeight,
		MinWidth:  560,
		MinHeight: 440,
		Vibrancy:  mygo.VibrancySidebar,
		StateKey:  "settings",
		Content:   ui.View(a.settingsView),
	}))
	a.settingsWin = w
	a.post(func() {})
	w.OnClosed(func() {
		if a.settingsWin == w {
			a.settingsWin = nil
			a.post(func() {})
		}
	})
}

// settingsView is the content of the settings window: a title row, as the main
// window has, and the settings page.
func (a *app) settingsView() {
	a.ensureRev()
	applySkin()
	ui.Effect(func() {
		_ = skinSig.Get()
		_ = themeModeSig.Get()
		_ = accentSig.Get()
		applySkin()
	})
	w := a.settingsWin
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.OverlayShortcut(0, ui.KeyEscape, func() {
		if w != nil {
			w.Close()
		}
	})
	if ownControls {
		root.OverlayShortcut(ui.Ctrl, ui.KeyQ, func() {
			quitApp()
		})
	}
	root.Children(func() {
		ui.Dynamic(func() {
			a.trackUI()
			setPageWidth(a.set.ContentWidth)
			skinBackground(ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				bar := skinTitleBar(ui.Row().Style(s.Width(s.Fill), s.Height(titleRow), s.Align(s.Center)).DragWindow())
				bar.Children(func() {
					if !ownControls {
						ui.Box().Style(s.Width(trafficInset), s.NoShrink(true))
					}
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 14, 0, 10), s.Gap(8)).Children(func() {
						a.topBarSettingsScene(pal(), "/settings")
					})
					if ownControls {
						a.windowButtons(w)
					}
				})
				a.settingsBody(false, false)
			})
		})
	})
}

// openFeeds shows the data sources page, in the main window.
func (a *app) openFeeds() {
	a.router.Push("/feeds")
	a.showWindow()
}

// openCommands shows the command tasks page in the main window.
func (a *app) openCommands() {
	a.router.Push("/commands")
	a.showWindow()
}

// openCredentials shows the unified credential manager page in the main window.
func (a *app) openCredentials() {
	if a.router.Path() != "/credentials" {
		a.router.Push("/credentials")
	}
	a.showWindow()
	a.bump()
}
