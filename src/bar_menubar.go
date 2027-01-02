package main

import (
	"context"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

func barTrayInk(template bool) color.NRGBA {
	if !template && runtime.GOOS != "darwin" {
		return color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	}
	return color.NRGBA{A: 255}
}

func (a *app) barTrayIconPNG(scID, iconSpec, fallbackName, iconSig string, template bool) []byte {
	ink := barTrayInk(template)
	lookup := func(name string) *ui.SVG { return icon(barIconName(name)) }

	res := barui.RenderTrayIcon(context.Background(), iconSpec, barui.TrayIconOptions{
		Size:       36,
		Template:   template,
		Ink:        ink,
		IconLookup: lookup,
		Client:     a.client,
		CacheDir:   a.barImageCacheDir(),
		Offline:    a.set.Offline,
		OnReady: func(pngBytes []byte) {
			if len(pngBytes) == 0 || scID == "" {
				return
			}
			a.post(func() {
				if t := a.barTrays[scID]; t != nil && a.barTrayIconSig[scID] == iconSig {
					_ = t.SetIcon(pngBytes, template)
				}
			})
		},
	})
	if res.Err == nil && len(res.PNG) > 0 {
		return res.PNG
	}

	// Fallback while async remote icon is loading or if custom icon failed to parse.
	if fallbackName != "" && fallbackName != iconSpec {
		fb := barui.RenderTrayIcon(context.Background(), barIconName(fallbackName), barui.TrayIconOptions{
			Size:       36,
			Template:   template,
			Ink:        ink,
			IconLookup: lookup,
		})
		if fb.Err == nil && len(fb.PNG) > 0 {
			return fb.PNG
		}
	}
	return menuBarIcon()
}

func (a *app) barMenuBarActive() bool {
	for _, sc := range a.barScripts() {
		pl := a.placementFor(sc)
		if pl.Enabled && pl.MenuBar {
			return true
		}
	}
	return false
}

func (a *app) removeBarTray(id string) {
	a.closeComponentFlyout(id)
	if tray := a.barTrays[id]; tray != nil {
		tray.Destroy()
	}
	delete(a.barTrays, id)
	delete(a.barTraySig, id)
	delete(a.barTrayIconSig, id)
}

func (a *app) syncBarMenuBar() {
	if a.win == nil || isMobile() {
		return
	}

	live := map[string]bool{}
	for _, sc := range a.barScripts() {
		pl := a.placementFor(sc)
		if !pl.Enabled || !pl.MenuBar {
			continue
		}
		live[sc.ID] = true
		a.showBarInMenuBar(sc, pl)
	}

	for id := range a.barTrays {
		if !live[id] {
			a.removeBarTray(id)
		}
	}
	a.syncFloatingBar()
}

// syncBarMenuBarFor refreshes the menu bar item of one component after it
// reported a new snapshot. The full pass above runs when the set of placed
// components changes; a component that refreshes on a timer or a slow network
// must not walk every component's tray, nor redraw the icons of the others.
func (a *app) syncBarMenuBarFor(id string) {
	if a.win == nil || isMobile() || id == "" {
		return
	}
	sc, ok := a.store.Script(id)
	if ok && sc.IsBar() {
		pl := a.placementFor(sc)
		if pl.Enabled && pl.MenuBar {
			a.showBarInMenuBar(sc, pl)
			a.updateFloatingBarItem(sc, nil)
			return
		}
	}
	a.removeBarTray(id)
	if a.floatingBarState.byID[id] != nil {
		a.syncFloatingBar()
	}
}

func (a *app) menuBarSnapshot(sc store.Script) (bar.Spec, bar.Snapshot, bool) {
	if inst := a.barInsts[sc.ID]; inst != nil && inst.Spec().MatchesSource(sc.Source) {
		return inst.Spec(), inst.Snapshot(), true
	}
	sp, err := a.barSpecOf(sc)
	if err != nil {
		return sp, bar.Snapshot{Error: err.Error()}, true
	}
	cached, ok := a.cachedBarSnapshot(sc, a.effectiveThemeName(), curLang())
	return sp, cached, ok
}

func (a *app) effectiveMenuClickMode(sc store.Script, mode string) string {
	if mode == "" || mode == "open" && !a.detailAvailable(sc) {
		mode = "panel"
	}
	if mode == "panel" && !sc.SBAWindows.Allows("panel") {
		return "menu"
	}
	return mode
}

func (a *app) showBarInMenuBar(sc store.Script, pl store.BarPlacement) {
	sp, snap, ready := a.menuBarSnapshot(sc)
	if !ready {
		if inst, parsed, err := a.ensureBarInstance(sc); err == nil {
			sp, snap = parsed, inst.Snapshot()
		} else {
			snap.Error = err.Error()
		}
	}
	mode := a.effectiveMenuClickMode(sc, pl.MenuBarMode)

	title := ""
	tip := sp.Title
	if tip == "" {
		tip = sc.Name
	}
	iconName := sp.Icon
	isTemplate := true
	var menuSig strings.Builder

	if snap.Tray != nil {
		title = cutTitle(snap.Tray.Title, menuBarTitleMax)
		if snap.Tray.Tooltip != "" {
			tip = snap.Tray.Tooltip
		}
		if snap.Tray.Icon != "" {
			iconName = snap.Tray.Icon
		}
		isTemplate = snap.Tray.IconTemplate
		for _, m := range snap.Tray.Menu {
			menuSig.WriteString(fmt.Sprintf("%v|%s|%s|%v|%s|%s|%v;", m.Separator, m.Label, m.ActionID, m.Disabled, m.Action, m.Key, m.Checked))
		}
	}

	kind := mode + "\x00"
	if pl.DesktopControl != "" && !barSnapshotHasDesktopAction(snap) {
		menuSig.WriteString(fmt.Sprintf("desktop:%s:%t", pl.DesktopControl, a.isDesktopWidgetEnabled(sc.ID)))
	}
	sig := fmt.Sprintf("%s%q|%q|%q|%v|%s|%v", kind, title, tip, iconName, isTemplate, menuSig.String(), a.set.Offline)
	// iconSig covers the icon alone: a component whose title or tooltip follows
	// its data (a rating, a quote) would otherwise rebuild the status item's
	// image on every refresh, which is native memory the app never gets back.
	iconSig := fmt.Sprintf("%q|%v|%v", iconName, isTemplate, a.set.Offline)

	if t, ok := a.barTrays[sc.ID]; ok {
		if !strings.HasPrefix(a.barTraySig[sc.ID], kind) {
			a.removeBarTray(sc.ID)
		} else {
			if a.barTraySig[sc.ID] == sig {
				return
			}
			if a.barTrayIconSig[sc.ID] != iconSig {
				_ = t.SetIcon(a.barTrayIconPNG(sc.ID, iconName, sp.Icon, iconSig, isTemplate), isTemplate)
				a.barTrayIconSig[sc.ID] = iconSig
			}
			t.SetTitle(title)
			t.SetToolTip(tip)
			if mode == "menu" || runtime.GOOS == "linux" {
				t.SetMenu(a.barTrayMenu(sc.ID, t, mode == "panel"))
			}
			a.barTraySig[sc.ID] = sig
			return
		}
	}

	opts := mygo.TrayOptions{
		ID:             "bar-" + sc.ID,
		Icon:           a.barTrayIconPNG(sc.ID, iconName, sp.Icon, iconSig, isTemplate),
		IconIsTemplate: isTemplate,
		Title:          title,
		ToolTip:        tip,
	}
	t, err := mygo.NewTray(opts)
	if err != nil {
		log.Printf("bar menu bar: %v", err)
		return
	}
	if mode == "menu" || runtime.GOOS == "linux" {
		// Linux AppIndicator only supports menus (no click callbacks).
		t.SetMenu(a.barTrayMenu(sc.ID, t, mode == "panel"))
	} else {
		id := sc.ID
		if mode == "open" {
			t.OnClick(func() { a.openTrayDetail(id) })
		} else {
			t.OnClick(func() { a.toggleBarFlyout(id, t) })
		}
		t.OnRightClick(func() {
			if f, ok := a.barFlyouts[id]; ok {
				f.Close()
			}
			t.SetMenu(a.barTrayMenu(id, t, false))
			defer t.SetMenu(nil)
			t.PopUpMenu()
		})
	}
	a.barTrays[sc.ID] = t
	a.barTraySig[sc.ID] = sig
	a.barTrayIconSig[sc.ID] = iconSig
}

func (a *app) barTrayMenu(id string, t *mygo.Tray, includeOpenPanel bool) *mygo.Menu {
	var items []*mygo.MenuItem
	sc, ok := a.store.Script(id)
	if !ok {
		return mygo.NewMenu(nil)
	}
	sp, snap, _ := a.menuBarSnapshot(sc)
	heading := sp.Title
	if heading == "" {
		heading = sc.Name
	}
	var menu []bar.MenuItemSpec
	dispatch := a.barActionHandler(id, snap)
	if tray := snap.Tray; tray != nil {
		menu = tray.Menu
		if tray.Tooltip != "" {
			heading = tray.Tooltip
		}
	}
	items = append(items, &mygo.MenuItem{Label: heading, Disabled: true})
	if includeOpenPanel && t != nil {
		items = append(items, &mygo.MenuItem{
			Label: tr("打开浮动面板"),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.toggleBarFlyout(id, t) },
		})
	}
	if len(menu) > 0 {
		items = append(items, mygo.Separator())
	}
	hasDesktop := false
	for _, item := range menu {
		if item.Separator {
			items = append(items, mygo.Separator())
			continue
		}
		if item.Action == bar.DesktopAction {
			hasDesktop = true
			items = append(items, a.desktopMenuItem(sc, "switch", item.Label, item.Disabled))
			continue
		}
		items = append(items, &mygo.MenuItem{
			Label:    item.Label,
			Disabled: item.Disabled || item.ActionID == "",
			Click:    func(*mygo.MenuItem, *mygo.Window) { dispatch(item.ActionID, nil) },
		})
	}

	if mode := a.menuDesktopControl(sc); mode != "" && !hasDesktop {
		items = append(items, a.desktopMenuItem(sc, mode, "", false))
	}
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			Label: tr("刷新"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.refreshBar(id)
			},
		},
	)
	if a.detailAvailable(sc) {
		items = append(items, &mygo.MenuItem{
			Label: tr("打开组件详情"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.openTrayDetail(id)
			},
		})
	}
	items = append(items,
		&mygo.MenuItem{
			Label: tr("配置菜单栏"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.goTo(componentEditorURL(id, "menubar"))
				a.showWindow()
			},
		},
		&mygo.MenuItem{
			Label: tr("显示主窗口"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.showWindow()
			},
		},
		mygo.Separator(),
		&mygo.MenuItem{
			Label: tr("退出"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				quitApp()
			},
		},
	)
	return mygo.NewMenu(items)
}

func (a *app) toggleBarFlyout(id string, t *mygo.Tray) {
	if a.barFlyouts == nil {
		a.barFlyouts = map[string]*mygo.Window{}
	}
	if f, ok := a.barFlyouts[id]; ok {
		f.Close()
		return
	}
	if a.recentlyClosedFlyout(id) {
		return
	}

	pl := a.barPlacement(id)
	script, _ := a.store.Script(id)
	inst := a.barInsts[id]
	if inst == nil && script.IsBar() {
		inst, _, _ = a.ensureBarInstance(script)
	} else if inst != nil && a.updateBoardSnapshot(script, inst) {
		inst.RefreshRender()
	}
	material := ""
	var blurRadius *float64
	if inst != nil {
		sp := inst.Spec()
		material = sp.Material
		blurRadius = barui.PanelBlurRadius(inst.Snapshot(), sp.BlurRadius)
	}

	view := a.barFlyoutViewport(inst, material, barui.DefaultPanelHeight)
	mirror := isBuiltinMirror(script)
	var grantCamera func()
	if mirror && !a.granted(script, caps.CameraPreview) {
		grantCamera = func() {
			a.setGrant(id, caps.CameraPreview, true)
			if panel := a.barFlyouts[id]; panel != nil {
				panel.Close()
			}
			a.pushToast(tr("已授权本机摄像头预览，请重新打开化妆镜"), "", "success", "", nil)
		}
	}
	if mirror {
		view = a.mirrorViewport()
	}
	if a.barFlyoutActive == nil {
		a.barFlyoutActive = map[string]bool{}
	}
	a.barFlyoutActive[id] = barPanelVibrancy(material, blurRadius) != mygo.VibrancyNone
	a.barFlyouts[id] = a.openTrayPanelWindowWithBackdrop(id, t, pl.Display, view, material, blurRadius, func(view barViewport) {
		if mirror {
			mirrorFlyout(func() {
				if panel := a.barFlyouts[id]; panel != nil {
					panel.Close()
				}
			}, grantCamera)
			return
		}
		a.barFlyoutView(id, view, nil)
	})
}

// barFlyoutScrollKey scopes the flyout's outer scroll container to the page the
// component is showing, so a sub page opens at its own offset and going back
// restores the previous page's offset. Components without $ui.navStack keep the
// plain key and behave exactly as before.
func barFlyoutScrollKey(id, pageKey string) string {
	if pageKey == "" {
		return "barui:" + id + ":flyout:panel"
	}
	return "barui:" + id + ":flyout:" + pageKey + ":panel"
}

// barFlyoutView builds the reactive UI inside a .bar menu bar flyout window.
// The outer scroll container lives outside the inner content ui.Dynamic via
// ui.DynamicOn AND attaches a persistent ScrollState via TrackScroll so
// background refreshes never destroy or reset the user's scroll position.
func (a *app) barFlyoutView(id string, view barViewport, vibOverride ui.Reader[bool]) {
	c := ui.Current()
	vib := vibOverride
	if c != nil {
		if vib == nil {
			vib = c.Vibrancy()
		}
		c.Root().Style(s.Background(s.Transparent), a.barPageMotion(id, false, -5))
	}

	type flyoutShellKey struct {
		skin        string
		mode        string
		lang        string
		hasVib      bool
		dark        bool
		material    string
		hasPanel    bool
		stable      bool
		outerScroll bool
		pageKey     string
		shellBG     s.Color
		shellBlur   float32
	}

	ui.DynamicOn(func() flyoutShellKey {
		a.trackBarComponentUI(id)
		hasVib := vib != nil && vib.Get()
		sk := skinSig.Get()
		mode := themeModeSig.Get()
		lang := langSig.Get()
		dark := a.effectiveDark()
		if sk != skinMac9 && mode == themeSystem && c != nil {
			dark = c.Theme().Dark
		}
		sc, ok := a.store.Script(id)
		if !ok {
			return flyoutShellKey{
				skin:   sk,
				mode:   mode,
				lang:   lang,
				hasVib: hasVib,
				dark:   dark,
			}
		}
		inst, sp, err := a.ensureBarInstance(sc)
		if err != nil {
			return flyoutShellKey{
				skin:   sk,
				mode:   mode,
				lang:   lang,
				hasVib: hasVib,
				dark:   dark,
			}
		}
		mat := strings.ToLower(strings.TrimSpace(sp.Material))
		if hasVib && mat == "hud" {
			dark = true
		}
		snap := inst.Snapshot()
		size := view.panelSizing(snap)
		outerScroll := size.NeedsOuterScroll(snap.Panel)
		var shellBG s.Color
		var shellBlur float32
		if hasVib && snap.Panel != nil && mat != "solid" && outerScroll {
			bdOpts := barui.RenderOptions{
				Material:       sp.Material,
				Frameless:      true,
				PanelOpacity:   sp.Opacity,
				BackgroundTint: sp.BackgroundTint,
				BlurRadius:     sp.BlurRadius,
			}
			bd := barui.ResolvePanelBackdrop(snap, barui.ThemeFor(dark, true), bdOpts)
			shellBG = bd.Surface
			shellBlur = bd.BlurRadius
		}
		return flyoutShellKey{
			skin:        sk,
			mode:        mode,
			lang:        lang,
			hasVib:      hasVib,
			dark:        dark,
			material:    mat,
			hasPanel:    snap.Panel != nil,
			stable:      size.Stable || size.Bounded(),
			outerScroll: outerScroll,
			pageKey:     barui.PanelPageKey(snap),
			shellBG:     shellBG,
			shellBlur:   shellBlur,
		}
	}, func(k flyoutShellKey) {
		applySkin()
		renderContent := func(vibrant, skipBackdrop bool) {
			sc, ok := a.store.Script(id)
			if !ok {
				return
			}
			inst, sp, err := a.ensureBarInstance(sc)
			if err != nil {
				return
			}
			th := barThemeFor(barThemeAuto)
			if vibrant && strings.EqualFold(strings.TrimSpace(sp.Material), "hud") {
				th = barThemeFor(barThemeDark)
			}
			themeStr := "dark"
			if !th.Dark {
				themeStr = "light"
			}
			inst.SetAppearance(themeStr, vibrant)
			snap := inst.Snapshot()
			if vibrant && snap.Panel != nil {
				th = barui.ThemeFor(th.Dark, true)
			}
			a.barRenderFlyoutWithBackdrop(snap, th, view, sp.Material, "barui:"+id+":flyout", inst, skipBackdrop)
		}

		if k.hasVib && k.hasPanel && k.material != "solid" {
			uiTh := ui.LightTheme()
			if k.dark {
				uiTh = ui.DarkTheme()
			}
			shell := ui.Themed(uiTh).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Height(s.Fill))
			if k.outerScroll {
				shell = (barui.PanelBackdrop{Surface: k.shellBG, BlurRadius: k.shellBlur}).Apply(shell)
			}
			shell.Children(func() {
				if k.outerScroll {
					ui.ScrollView().
						TrackScroll(a.scrollState(barFlyoutScrollKey(id, k.pageKey))).
						Style(s.Width(s.Fill), s.Height(s.Fill)).
						Children(func() {
							ui.Dynamic(func() {
								a.trackBarComponentUI(id)
								applySkin()
								renderContent(true, true)
							})
						})
					return
				}
				ui.Dynamic(func() {
					a.trackBarComponentUI(id)
					applySkin()
					renderContent(true, false)
				})
			})
			return
		}
		if !k.stable && k.outerScroll {
			ui.ScrollView().
				TrackScroll(a.scrollState(barFlyoutScrollKey(id, k.pageKey))).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Children(func() {
					ui.Dynamic(func() {
						a.trackBarComponentUI(id)
						applySkin()
						renderContent(false, false)
					})
				})
			return
		}
		ui.Dynamic(func() {
			a.trackBarComponentUI(id)
			applySkin()
			renderContent(false, false)
		})
	})
}
