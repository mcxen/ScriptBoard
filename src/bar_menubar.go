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
	"scriptboard/src/internal/store"
)

func barTrayInk(template bool) color.NRGBA {
	if !template && runtime.GOOS != "darwin" {
		return color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	}
	return color.NRGBA{A: 255}
}

func (a *app) barTrayIconPNG(scID, iconSpec, fallbackName string, template bool) []byte {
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
				if t, ok := a.barTrays[scID]; ok && t != nil {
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
		pl := a.barPlacement(sc.ID)
		if pl.Enabled && pl.MenuBar {
			return true
		}
	}
	return false
}

func (a *app) syncBarMenuBar() {
	if a.win == nil {
		return
	}
	if a.barTrays == nil {
		a.barTrays = map[string]*mygo.Tray{}
		a.barTraySig = map[string]string{}
		a.barTrayIconSig = map[string]string{}
	}
	if a.barFlyouts == nil {
		a.barFlyouts = map[string]*mygo.Window{}
	}

	live := map[string]bool{}
	for _, sc := range a.barScripts() {
		pl := a.barPlacement(sc.ID)
		if !pl.Enabled || !pl.MenuBar {
			continue
		}
		live[sc.ID] = true
		a.showBarInMenuBar(sc, pl)
	}

	for id, t := range a.barTrays {
		if !live[id] {
			t.Destroy()
			delete(a.barTrays, id)
			delete(a.barTraySig, id)
			if f, ok := a.barFlyouts[id]; ok {
				f.Close()
				delete(a.barFlyouts, id)
			}
		}
	}
	a.syncFloatingBar()
}

// syncBarMenuBarFor refreshes the menu bar item of one component after it
// reported a new snapshot. The full pass above runs when the set of placed
// components changes; a component that refreshes on a timer or a slow network
// must not walk every component's tray, nor redraw the icons of the others.
func (a *app) syncBarMenuBarFor(id string) {
	if a.win == nil || id == "" {
		return
	}
	if a.barTrays == nil {
		a.barTrays = map[string]*mygo.Tray{}
		a.barTraySig = map[string]string{}
		a.barTrayIconSig = map[string]string{}
	}
	if a.barFlyouts == nil {
		a.barFlyouts = map[string]*mygo.Window{}
	}
	sc, ok := a.store.Script(id)
	if !ok || !sc.IsBar() {
		return
	}
	pl := a.barPlacement(id)
	if !pl.Enabled || !pl.MenuBar {
		if t, ok := a.barTrays[id]; ok {
			t.Destroy()
			delete(a.barTrays, id)
			delete(a.barTraySig, id)
			if f, ok := a.barFlyouts[id]; ok {
				f.Close()
				delete(a.barFlyouts, id)
			}
		}
		return
	}
	a.showBarInMenuBar(sc, pl)
}

func (a *app) showBarInMenuBar(sc store.Script, pl store.BarPlacement) {
	inst, sp, err := a.ensureBarInstance(sc)
	var snap bar.Snapshot
	if err == nil {
		snap = inst.Snapshot()
	}
	mode := pl.MenuBarMode
	if mode == "" {
		mode = "panel"
	}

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
			menuSig.WriteString(fmt.Sprintf("%v|%s|%s|%v;", m.Separator, m.Label, m.ActionID, m.Disabled))
		}
	}

	kind := mode + "\x00"
	sig := fmt.Sprintf("%s%q|%q|%q|%v|%s|%v", kind, title, tip, iconName, isTemplate, menuSig.String(), a.set.Offline)
	// iconSig covers the icon alone: a component whose title or tooltip follows
	// its data (a rating, a quote) would otherwise rebuild the status item's
	// image on every refresh, which is native memory the app never gets back.
	iconSig := fmt.Sprintf("%q|%v|%v", iconName, isTemplate, a.set.Offline)

	if t, ok := a.barTrays[sc.ID]; ok {
		if !strings.HasPrefix(a.barTraySig[sc.ID], kind) {
			t.Destroy()
			delete(a.barTrays, sc.ID)
			delete(a.barTraySig, sc.ID)
			delete(a.barTrayIconSig, sc.ID)
			if f, ok := a.barFlyouts[sc.ID]; ok {
				f.Close()
				delete(a.barFlyouts, sc.ID)
			}
		} else {
			if f, ok := a.barFlyouts[sc.ID]; ok && f.IsVisible() {
				f.Update(func() {})
			}
			if a.barTraySig[sc.ID] == sig {
				return
			}
			if a.barTrayIconSig[sc.ID] != iconSig {
				_ = t.SetIcon(a.barTrayIconPNG(sc.ID, iconName, sp.Icon, isTemplate), isTemplate)
				a.barTrayIconSig[sc.ID] = iconSig
			}
			t.SetTitle(title)
			t.SetToolTip(tip)
			if mode == "menu" || runtime.GOOS == "linux" {
				t.SetMenu(a.barTrayMenu(sc.ID, t, mode != "menu"))
			}
			a.barTraySig[sc.ID] = sig
			return
		}
	}

	opts := mygo.TrayOptions{
		ID:             "bar-" + sc.ID,
		Icon:           a.barTrayIconPNG(sc.ID, iconName, sp.Icon, isTemplate),
		IconIsTemplate: isTemplate,
		Title:          title,
		ToolTip:        tip,
	}
	t, err := mygo.NewTray(opts)
	if err != nil {
		log.Printf("bar menu bar: %v", err)
		return
	}
	log.Printf("DEBUG tray created id=%s bounds=%+v", sc.ID, t.Bounds())
	if mode == "menu" || runtime.GOOS == "linux" {
		// Linux AppIndicator only supports menus (no click callbacks).
		t.SetMenu(a.barTrayMenu(sc.ID, t, mode != "menu"))
	} else {
		id := sc.ID
		t.OnClick(func() { a.toggleBarFlyout(id, t) })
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
	sp, _ := a.barSpecOf(sc)
	heading := sp.Title
	if heading == "" {
		heading = sc.Name
	}
	if inst, ok := a.barInsts[id]; ok {
		snap := inst.Snapshot()
		if snap.Tray != nil && snap.Tray.Tooltip != "" {
			heading = snap.Tray.Tooltip
		}
		items = append(items, &mygo.MenuItem{Label: heading, Disabled: true})
		if includeOpenPanel && t != nil {
			items = append(items, &mygo.MenuItem{
				Label: tr("打开浮动面板"),
				Click: func(*mygo.MenuItem, *mygo.Window) {
					a.toggleBarFlyout(id, t)
				},
			})
		}
		if snap.Tray != nil && len(snap.Tray.Menu) > 0 {
			items = append(items, mygo.Separator())
			for _, m := range snap.Tray.Menu {
				if m.Separator {
					items = append(items, mygo.Separator())
					continue
				}
				aid := m.ActionID
				items = append(items, &mygo.MenuItem{
					Label:    m.Label,
					Disabled: m.Disabled || aid == "",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.invokeBarAction(id, aid)
					},
				})
			}
		}
	} else {
		items = append(items, &mygo.MenuItem{Label: heading, Disabled: true})
		if includeOpenPanel && t != nil {
			items = append(items, &mygo.MenuItem{
				Label: tr("打开浮动面板"),
				Click: func(*mygo.MenuItem, *mygo.Window) {
					a.toggleBarFlyout(id, t)
				},
			})
		}
	}

	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			Label: tr("刷新"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.refreshBar(id)
			},
		},
		&mygo.MenuItem{
			Label: tr("打开组件详情"),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.router.Push("/bar/" + id)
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
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	log.Printf("DEBUG toggle %s existing=%v heap=%dMB goroutines=%d", id, a.barFlyouts[id] != nil, ms.HeapAlloc>>20, runtime.NumGoroutine())
	if f, ok := a.barFlyouts[id]; ok {
		f.Close()
		return
	}
	if a.recentlyClosedFlyout(id) {
		return
	}

	panelW, panelH := 300, 512
	material := ""
	stable := false
	if inst, ok := a.barInsts[id]; ok {
		material = inst.Spec().Material
		if w, h, isStable := barui.PanelSizeHints(inst.Snapshot()); w > 0 || h > 0 || isStable {
			stable = isStable
			if w > 0 {
				panelW = int(w)
			}
			if h > 0 {
				panelH = int(h)
			}
		}
	}

	pl := a.barPlacement(id)
	if a.barFlyoutActive == nil {
		a.barFlyoutActive = map[string]bool{}
	}
	a.barFlyoutActive[id] = barMaterialVibrancy(material) != mygo.VibrancyNone
	a.barFlyouts[id] = a.openTrayPanelWindowWithMaterial(id, t, pl.Display, panelW, panelH, material, func() {
		a.barFlyoutView(id, panelW, panelH, stable)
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
func (a *app) barFlyoutView(id string, panelW, panelH int, initialStable bool) {
	a.barFlyoutViewWithVibrancy(id, panelW, panelH, initialStable, nil)
}

func (a *app) barFlyoutViewWithVibrancy(id string, panelW, panelH int, initialStable bool, vibOverride ui.Reader[bool]) {
	c := ui.Current()
	vib := vibOverride
	if c != nil {
		if vib == nil {
			vib = c.Vibrancy()
		}
		c.Root().Style(s.Background(s.Transparent))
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
		_, _, snapStable := barui.PanelSizeHints(snap)
		isStable := initialStable || snapStable
		outerScroll := isStable || (snap.Panel != nil && !barui.HasScrollNode(snap.Panel) && !barui.NodeFillsHeight(snap.Panel))
		return flyoutShellKey{
			skin:        sk,
			mode:        mode,
			lang:        lang,
			hasVib:      hasVib,
			dark:        dark,
			material:    mat,
			hasPanel:    snap.Panel != nil,
			stable:      isStable,
			outerScroll: outerScroll,
			pageKey:     barui.PanelPageKey(snap),
		}
	}, func(k flyoutShellKey) {
		applySkin()
		onAct := func(aid string) { a.invokeBarAction(id, aid) }
		onActArg := func(aid string, arg any) { a.invokeBarActionWithArg(id, aid, arg) }
		renderContent := func(vibrant bool) {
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
			if !th.dark {
				themeStr = "light"
			}
			inst.SetAppearance(themeStr, vibrant)
			snap := inst.Snapshot()
			if vibrant && snap.Panel != nil {
				a.barRenderNode(snap.Panel, th, true, "barui:"+id+":flyout", onAct, onActArg)
				return
			}
			_, _, snapStable := barui.PanelSizeHints(snap)
			isStable := initialStable || snapStable
			cardH := float32(0)
			if isStable {
				cardH = float32(panelH)
			}
			a.barRenderPanelSized(snap, th, float32(panelW), cardH, isStable, sp.Material, "barui:"+id+":flyout", onAct, onActArg)
		}

		if k.hasVib && k.hasPanel && k.material != "solid" {
			uiTh := ui.LightTheme()
			if k.dark {
				uiTh = ui.DarkTheme()
			}
			ui.Themed(uiTh).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				if k.outerScroll {
					ui.ScrollView().
						TrackScroll(a.scrollState(barFlyoutScrollKey(id, k.pageKey))).
						Style(s.Width(s.Fill), s.Height(s.Fill)).
						Children(func() {
							ui.Dynamic(func() {
								a.trackBarComponentUI(id)
								applySkin()
								renderContent(true)
							})
						})
					return
				}
				ui.Dynamic(func() {
					a.trackBarComponentUI(id)
					applySkin()
					renderContent(true)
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
						renderContent(false)
					})
				})
			return
		}
		ui.Dynamic(func() {
			a.trackBarComponentUI(id)
			applySkin()
			renderContent(false)
		})
	})
}
