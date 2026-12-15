package main

import (
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
)

const (
	floatingBarHeight   = 38
	floatingBarMinWidth = 176
	floatingBarMaxWidth = 860
)

// floatingBarItem is one live ticker pill inside the desktop floating bar.
type floatingBarItem struct {
	Script       store.Script
	Title        string
	Tooltip      string
	Icon         string
	IconTemplate bool
	Degraded     bool
	IsBar        bool
	Material     string
}

// floatingBarEnabled reports whether the always-on-top desktop status capsule
// should be shown. When unset (nil), it defaults to true on Windows (where the
// system tray does not display text titles beside icons) and false elsewhere.
func (a *app) floatingBarEnabled() bool {
	if isMobile() {
		return false
	}
	if a.set.FloatingBar != nil {
		return *a.set.FloatingBar
	}
	return runtime.GOOS == "windows"
}

func (a *app) setFloatingBarEnabled(on bool) {
	v := on
	a.set.FloatingBar = &v
	a.persistSettings()
	a.syncFloatingBar()
}

func (a *app) resetFloatingBarPosition() {
	a.set.FloatingBarHasXY = false
	a.set.FloatingBarX = 0
	a.set.FloatingBarY = 0
	a.persistSettings()
	if a.floatingBarWin != nil {
		w := a.floatingBarW
		if w <= 0 {
			w = floatingBarMinWidth
		}
		x, y := a.resolveFloatingBarPos(connectedDisplays(), w, floatingBarHeight)
		a.floatingBarWin.SetPosition(x, y)
	}
}

// floatingBarItems collects every active .bar and menubar script item in order.
func (a *app) floatingBarItems() []floatingBarItem {
	var out []floatingBarItem
	for _, sc := range a.barScripts() {
		pl := a.barPlacement(sc.ID)
		if !pl.Enabled || !pl.MenuBar {
			continue
		}
		inst, sp, err := a.ensureBarInstance(sc)
		title := sp.Title
		if title == "" {
			title = sc.Name
		}
		tip := title
		degraded := err != nil
		if err == nil && inst != nil {
			snap := inst.Snapshot()
			if snap.Error != "" {
				degraded = true
				tip = title + ": " + snap.Error
			}
			iconSpec := sp.Icon
			isTemplate := true
			if snap.Tray != nil {
				if t := strings.TrimSpace(snap.Tray.Title); t != "" {
					title = cutTitle(t, menuBarTitleMax)
				}
				if snap.Tray.Tooltip != "" {
					tip = snap.Tray.Tooltip
				}
				if strings.TrimSpace(snap.Tray.Icon) != "" {
					iconSpec = snap.Tray.Icon
				}
				isTemplate = snap.Tray.IconTemplate
			}
			out = append(out, floatingBarItem{
				Script:       sc,
				Title:        title,
				Tooltip:      tip,
				Icon:         iconSpec,
				IconTemplate: isTemplate,
				Degraded:     degraded,
				IsBar:        true,
				Material:     sp.Material,
			})
			continue
		}
		out = append(out, floatingBarItem{
			Script:       sc,
			Title:        title,
			Tooltip:      tip,
			Icon:         barIconName(sp.Icon),
			IconTemplate: true,
			Degraded:     degraded,
			IsBar:        true,
			Material:     sp.Material,
		})
	}
	for _, sc := range a.store.Scripts() {
		if sc.IsBar() || !a.menuBarOn(sc.ID) {
			continue
		}
		meta, err := a.metaOf(sc)
		if err != nil || !meta.Menubar {
			continue
		}
		_, vals := a.viewOf(sc.ID, meta.Dims)
		st := a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
		sum := a.resolveScriptMenuBar(sc, meta, st)
		iconName := meta.Icon
		if st != nil && st.res.Icon != "" {
			iconName = st.res.Icon
		}
		out = append(out, floatingBarItem{
			Script:   sc,
			Title:    cutTitle(sum.Title, menuBarTitleMax),
			Tooltip:  sum.Tooltip,
			Icon:     iconName,
			Degraded: sum.Degraded,
		})
	}
	return out
}

func floatingBarDesiredWidth(items []floatingBarItem, maxW int) int {
	if maxW <= 0 || maxW > floatingBarMaxWidth {
		maxW = floatingBarMaxWidth
	}
	if len(items) == 0 {
		return floatingBarMinWidth
	}
	// Drag grip (24) + right action (28) + outer padding (16)
	w := 68
	for i, it := range items {
		runes := utf8.RuneCountInString(it.Title)
		itemW := runes*8 + 42
		if itemW < 68 {
			itemW = 68
		}
		if itemW > 152 {
			itemW = 152
		}
		w += itemW
		if i > 0 {
			w += 7 // separator + gap
		}
	}
	if w < floatingBarMinWidth {
		w = floatingBarMinWidth
	}
	if w > maxW {
		w = maxW
	}
	return w
}

func (a *app) resolveFloatingBarPos(displays []displayInfo, w, h int) (int, int) {
	if len(displays) == 0 {
		if a.set.FloatingBarHasXY {
			return a.set.FloatingBarX, a.set.FloatingBarY
		}
		return 400, 12
	}
	if a.set.FloatingBarHasXY {
		x, y := a.set.FloatingBarX, a.set.FloatingBarY
		for _, d := range displays {
			wa := d.WorkArea
			if x >= wa.X-w/2 && x <= wa.X+wa.Width-32 && y >= wa.Y-8 && y <= wa.Y+wa.Height-20 {
				return x, y
			}
		}
	}
	primary := displays[0]
	for _, d := range displays {
		if d.Primary {
			primary = d
			break
		}
	}
	wa := primary.WorkArea
	x := wa.X + (wa.Width-w)/2
	y := wa.Y + 10
	if x < wa.X+8 {
		x = wa.X + 8
	}
	return x, y
}

// syncFloatingBar creates, updates, resizes, or closes the desktop floating
// status bar window to reflect current settings and live menu items.
func (a *app) syncFloatingBar() {
	if a.win == nil || isMobile() {
		return
	}
	if !a.floatingBarEnabled() {
		a.closeFloatingBar()
		return
	}
	items := a.floatingBarItems()
	// When in auto mode (FloatingBar == nil) on Windows, only show the floating
	// bar once at least one menu bar component is active.
	if a.set.FloatingBar == nil && len(items) == 0 {
		a.closeFloatingBar()
		return
	}

	displays := connectedDisplays()
	maxW := floatingBarMaxWidth
	if len(displays) > 0 && displays[0].WorkArea.Width > 80 {
		if waMax := displays[0].WorkArea.Width - 40; waMax < maxW {
			maxW = waMax
		}
	}
	w := floatingBarDesiredWidth(items, maxW)

	if a.floatingBarWin != nil {
		if w != a.floatingBarW {
			a.floatingBarW = w
			a.floatingBarWin.SetSize(w, floatingBarHeight)
		}
		a.floatingBarWin.Update(func() {})
		return
	}

	x, y := a.resolveFloatingBarPos(displays, w, floatingBarHeight)
	a.floatingBarW = w
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             appName(),
		Width:             w,
		Height:            floatingBarHeight,
		X:                 x,
		Y:                 y,
		Frameless:         true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Transparent:       true,
		Vibrancy:          mygo.VibrancyPopover,
		CornerRadius:      19,
		Content:           ui.View(a.floatingBarView),
	})
	win.OnMove(func() {
		b := win.Bounds()
		if b.X != a.set.FloatingBarX || b.Y != a.set.FloatingBarY || !a.set.FloatingBarHasXY {
			a.set.FloatingBarX = b.X
			a.set.FloatingBarY = b.Y
			a.set.FloatingBarHasXY = true
			a.persistSettings()
		}
	})
	win.OnClosed(func() {
		if a.floatingBarWin == win {
			a.floatingBarWin = nil
			a.floatingBarW = 0
		}
		if a.floatingBarFlyout != nil {
			a.floatingBarFlyout.Close()
		}
	})
	if runtime.GOOS == "darwin" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.SetPosition(x, y)
	a.floatingBarWin = win
}

func (a *app) closeFloatingBar() {
	if a.floatingBarFlyout != nil {
		a.floatingBarFlyout.Close()
		a.floatingBarFlyout = nil
		a.floatingBarFlyoutID = ""
	}
	if a.floatingBarWin != nil {
		w := a.floatingBarWin
		a.floatingBarWin = nil
		a.floatingBarW = 0
		w.Close()
	}
}

func (a *app) showMain() {
	if a.win != nil {
		a.win.Show()
		a.win.Focus()
	}
}

// floatingBarView builds the translucent desktop status capsule UI.
func (a *app) floatingBarView() {
	a.ensureRev()
	ui.Dynamic(func() {
		a.trackBarUI()
		applySkin()
		p := pal()
		items := a.floatingBarItems()

		bg := s.RGBA(250, 249, 246, 0.92)
		border := s.RGBA(28, 25, 23, 0.14)
		if p.dark {
			bg = s.RGBA(24, 24, 27, 0.90)
			border = s.RGBA(255, 255, 255, 0.14)
		}

		root := ui.Row().
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 8), s.Gap(4), s.Radius(19), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Align(s.Center)).
			DragWindow()

		root.ContextMenu(func(m *ui.Menu) {
			m.Item(tr("打开主窗口")).OnClick(func() {
				a.showMain()
			})
			m.Item(tr("菜单管理")).OnClick(func() {
				a.showMain()
				a.router.Push("/bar")
			})
			m.Separator()
			m.Item(tr("重置位置")).OnClick(func() {
				a.resetFloatingBarPosition()
			})
			m.Item(tr("隐藏悬浮条")).OnClick(func() {
				a.setFloatingBarEnabled(false)
			})
		})

		root.Children(func() {
			// Subtle drag grip on the left.
			ui.Column().Style(s.Width(12), s.Align(s.Center), s.Justify(s.Center), s.Gap(2)).Tooltip(tr("拖动悬浮条")).Children(func() {
				for i := 0; i < 3; i++ {
					ui.Box().Style(s.Width(3), s.Height(3), s.Radius(1.5), s.Background(p.faint.Alpha(0.65)))
				}
			})

			if len(items) == 0 {
				ui.Row().Key("fb-empty").
					Style(s.Grow(1), s.Height(26), s.Padding(0, 8), s.Radius(13), s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover))).
					Children(func() {
						ui.Icon(icon("gauge")).Style(s.FontSize(13), s.TextColor(p.accent))
						ui.Text(tr("点击配置菜单组件")).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
					}).OnClick(func() {
					a.showMain()
					a.router.Push("/bar")
				})
			} else {
				for i, it := range items {
					it := it
					if i > 0 {
						ui.Box().Style(s.Width(1), s.Height(14), s.Background(p.hairline))
					}
					dotCol := p.accent
					if it.Degraded {
						dotCol = p.warn
					}
					pillAttrs := []s.Attr{s.Height(26), s.Padding(0, 8), s.Radius(13), s.Align(s.Center), s.Gap(5), s.Cursor(s.CursorPointer)}
					if a.floatingBarFlyoutID == it.Script.ID && a.floatingBarFlyout != nil {
						pillAttrs = append(pillAttrs, s.Background(p.rowSel))
					} else {
						pillAttrs = append(pillAttrs, s.Hover(s.Background(p.hover)))
					}
					ui.Row().Key("fb-item:" + it.Script.ID).
						Style(pillAttrs...).
						Tooltip(it.Tooltip).
						Children(func() {
							ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dotCol))
							if strings.TrimSpace(it.Icon) != "" {
								barui.RenderTrayIconInline(it.Icon, it.IconTemplate, 12, p.muted, func(name string) *ui.SVG {
									return icon(barIconName(name))
								}, barui.RenderOptions{
									ImageClient:   a.client,
									ImageCacheDir: a.barImageCacheDir(),
									Offline:       a.set.Offline,
								})
							}
							ui.Text(it.Title).Style(s.FontSize(12), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
						}).OnClick(func() {
						a.toggleFloatingBarFlyout(it)
					})
				}
				ui.Spacer()
			}

			// Compact button to open main window.
			ui.Row().Key("fb-home").
				Style(s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover))).
				Tooltip(tr("打开主窗口")).
				Children(func() {
					ui.Icon(icon("layout-grid")).Style(s.FontSize(12), s.TextColor(p.muted))
				}).OnClick(func() {
				a.showMain()
			})
		})
	})
}

// toggleFloatingBarFlyout opens or closes the interactive panel for a clicked
// floating bar item, anchored cleanly below (or above) the floating bar.
func (a *app) toggleFloatingBarFlyout(it floatingBarItem) {
	if a.floatingBarFlyout != nil {
		prevID := a.floatingBarFlyoutID
		a.floatingBarFlyout.Close()
		a.floatingBarFlyout = nil
		a.floatingBarFlyoutID = ""
		if prevID == it.Script.ID {
			return
		}
	}
	if a.floatingBarWin == nil {
		return
	}

	panelW, panelH := 300, 340
	panelStable := false
	if inst, ok := a.barInsts[it.Script.ID]; ok {
		if w, h, stable := barui.PanelSizeHints(inst.Snapshot()); w > 0 || h > 0 || stable {
			panelStable = stable
			if w > 0 {
				panelW = int(w)
			}
			if h > 0 {
				panelH = int(h)
			}
		}
	}
	barBounds := a.floatingBarWin.Bounds()
	pos := mygo.Point{X: barBounds.X + (barBounds.Width-panelW)/2, Y: barBounds.Y + barBounds.Height + 6}
	displays := connectedDisplays()
	for _, d := range displays {
		wa := d.WorkArea
		if barBounds.X >= wa.X-barBounds.Width && barBounds.X <= wa.X+wa.Width &&
			barBounds.Y >= wa.Y-barBounds.Height && barBounds.Y <= wa.Y+wa.Height {
			if pos.Y+panelH > wa.Y+wa.Height {
				pos.Y = barBounds.Y - panelH - 6
			}
			if pos.X < wa.X+8 {
				pos.X = wa.X + 8
			}
			if pos.X+panelW > wa.X+wa.Width-8 {
				pos.X = wa.X + wa.Width - panelW - 8
			}
			break
		}
	}

	id := it.Script.ID
	vib := barMaterialVibrancy(it.Material)
	var win *mygo.Window
	win = mygo.NewWindow(trayPanelWindowOptions(pos, panelW, panelH, vib, ui.View(func() {
		ui.Shortcut(0, ui.KeyEscape, func() {
			if win != nil {
				win.Close()
			}
		})
		ui.Dynamic(func() {
			if it.IsBar {
				a.trackBarComponentUI(id)
			} else {
				a.trackUI()
			}
			applySkin()
			th := barThemeFor(barThemeAuto)
			if it.IsBar {
				sc, ok := a.store.Script(id)
				if !ok {
					return
				}
				inst, sp, err := a.ensureBarInstance(sc)
				var snap bar.Snapshot
				if err == nil && inst != nil {
					themeName := "dark"
					if !th.dark {
						themeName = "light"
					}
					inst.SetTheme(themeName)
					snap = inst.Snapshot()
				} else if err != nil {
					snap.Error = err.Error()
				}
				cardH := float32(0)
				if panelStable {
					cardH = float32(panelH)
				}
				a.barRenderPanelSized(snap, th, float32(panelW), cardH, panelStable, sp.Material, "barui:"+id+":float", func(aid string) {
					a.invokeBarAction(id, aid)
				}, func(aid string, arg any) {
					a.invokeBarActionWithArg(id, aid, arg)
				})
				return
			}
			sc, ok := a.store.Script(id)
			if !ok {
				return
			}
			meta, err := a.metaOf(sc)
			if err != nil {
				return
			}
			_, vals := a.viewOf(id, meta.Dims)
			st := a.ensure(a.runKeyOf(id, sc, meta, vals), sc, vals)
			a.renderScriptMenuCard(sc, st, meta, th, true)
		})
	})))
	win.OnBlur(func() {
		win.Close()
	})
	win.OnClosed(func() {
		if a.floatingBarFlyout == win {
			a.floatingBarFlyout = nil
			a.floatingBarFlyoutID = ""
		}
	})
	if runtime.GOOS == "darwin" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.SetPosition(pos.X, pos.Y)
	a.floatingBarFlyout = win
	a.floatingBarFlyoutID = id
}
