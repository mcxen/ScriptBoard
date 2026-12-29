package main

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/kubai"
	"scriptboard/src/internal/store"
)

const (
	floatingBarHeight   = 38
	floatingBarMinWidth = 176
	floatingBarMaxWidth = 860
	floatingBarPadding  = 8
	floatingBarGrip     = 14
	floatingBarHome     = 26
	floatingBarGap      = 4
	floatingItemHeight  = 28
	floatingItemPadding = 8
	floatingItemIcon    = 14
	floatingItemGap     = 6
	floatingTitleLimit  = 120
	floatingWarningSize = 5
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
		if !pl.Enabled || !pl.MenuBar || !a.supportsDesktopWidget(sc) {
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
		if sc.IsBar() || !a.componentInMenuBar(sc) {
			continue
		}
		meta, err := a.metaOf(sc)
		if err != nil || !meta.Menubar || !a.supportsDesktopWidget(sc) {
			continue
		}
		st := a.presentComponent(sc, componentWindowRequest{Surface: "menubar"}).Run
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
	rank := map[string]int{}
	for i, sc := range a.orderedMenuComponents() {
		rank[sc.ID] = i
	}
	slices.SortStableFunc(out, func(x, y floatingBarItem) int { return cmp.Compare(rank[x.Script.ID], rank[y.Script.ID]) })
	return out
}

func floatingTitleStyle() s.Attr {
	return s.Of(s.FontSize(12.5), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true))
}

func floatingBarDesiredWidth(items []floatingBarItem, maxW int) int {
	if maxW <= 0 || maxW > floatingBarMaxWidth {
		maxW = floatingBarMaxWidth
	}
	width := 2*floatingBarPadding + floatingBarGrip + floatingBarHome + 2*floatingBarGap
	titleWidth := func(title string) int {
		return int(math.Ceil(float64(ui.ShapeText(title, floatingTitleStyle(), 0).Width)))
	}
	if len(items) == 0 {
		width += 2*floatingItemPadding + floatingItemIcon + floatingItemGap + titleWidth(tr("点击配置菜单组件"))
	}
	for index, item := range items {
		width += min(titleWidth(item.Title), floatingTitleLimit) + 2*floatingItemPadding
		if strings.TrimSpace(item.Icon) != "" {
			width += floatingItemIcon + floatingItemGap
		}
		if item.Degraded {
			width += floatingWarningSize + floatingItemGap
		}
		if index > 0 {
			width += 1 + 2*floatingBarGap
		}
	}
	return min(maxW, max(floatingBarMinWidth, width))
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
	opts := floatingBarWindowOptions(runtime.GOOS)
	opts.Title = appName()
	opts.Width = w
	opts.X, opts.Y = x, y
	opts.Content = ui.View(a.floatingBarView)
	win := mygo.NewWindow(opts)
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

func floatingBarWindowOptions(platform string) mygo.WindowOptions {
	opts := mygo.WindowOptions{
		Height:            floatingBarHeight,
		UseContentSize:    true,
		Frameless:         true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Transparent:       true,
		DisableShadow:     platform != "darwin",
	}
	if platform == "darwin" {
		opts.Vibrancy = mygo.VibrancyPopover
		opts.CornerRadius = floatingBarHeight / 2
	}
	return opts
}

func (a *app) closeFloatingBar() {
	if a.floatingBarFlyout != nil {
		a.floatingBarFlyout.Close()
		a.floatingBarFlyout = nil
		a.floatingBarFlyoutID.Set("")
	}
	if a.floatingBarWin != nil {
		w := a.floatingBarWin
		a.floatingBarWin = nil
		a.floatingBarW = 0
		w.Close()
	}
}

func (a *app) showMain() {
	a.showWindow()
}

// floatingBarView builds the translucent desktop status capsule UI.
func (a *app) floatingBarView() {
	a.ensureRev()
	ui.Current().Root().Style(s.Background(s.Transparent))
	ui.Dynamic(func() {
		a.trackBarUI()
		applySkin()
		p := pal()
		items := a.floatingBarItems()
		activeID := a.floatingBarFlyoutID.Get()

		surface := activeTokens().BgElevated
		if !p.dark {
			surface = p.canvas.Mix(p.card, 0.55)
		}
		root := ui.Row().
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(floatingBarGap), s.Align(s.Center)).
			DragWindow()
		if runtime.GOOS == "darwin" && ui.Current().Vibrancy().Get() {
			root.Style(s.Padding(0, floatingBarPadding), s.Background(surface.Alpha(0.76)))
		} else {
			root.Style(s.Padding(0, floatingBarPadding-1), s.Radius(floatingBarHeight/2),
				s.Background(surface.Alpha(0.97)), s.BorderWidth(1), s.BorderColor(activeTokens().Border))
		}

		root.ContextMenu(func(m *ui.Menu) {
			m.Item(tr("打开主窗口")).OnClick(func() {
				a.showMain()
			})
			m.Item(tr("投放矩阵")).OnClick(func() {
				a.showMain()
				a.router.Push(componentMatrixURL)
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
			ui.Column().Style(s.Width(floatingBarGrip), s.Height(floatingItemHeight), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(2)).Tooltip(tr("拖动悬浮条")).Children(func() {
				for range 3 {
					ui.Row().Style(s.Gap(2)).Children(func() {
						for range 2 {
							ui.Box().Style(s.Width(2), s.Height(2), s.Radius(1), s.Background(p.faint.Alpha(0.75)))
						}
					})
				}
			})

			if len(items) == 0 {
				ui.Row().Key("fb-empty").
					Style(floatingItemStyle(p), s.Grow(1), s.MinWidth(0)).
					Children(func() {
						ui.Icon(icon("gauge")).Style(s.FontSize(floatingItemIcon), s.TextColor(p.accent))
						ui.Text(tr("点击配置菜单组件")).Style(floatingTitleStyle(), s.TextColor(p.muted), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
					}).OnClick(func() {
					a.showMain()
					a.router.Push(componentMatrixURL)
				})
			} else {
				ui.ScrollView().Key("fb-items").TrackScroll(a.scrollState("floating-bar:items")).Scrollbars(false).
					Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Shrink(1), s.MinWidth(0),
						s.Height(floatingItemHeight), s.Align(s.Center), s.Gap(floatingBarGap)).Children(func() {
					for index, item := range items {
						if index > 0 {
							ui.Box().Style(s.Width(1), s.Height(14), s.NoShrink(true), s.Background(activeTokens().Border))
						}
						a.floatingBarPill(item, p, item.Script.ID == activeID)
					}
				})
			}

			ui.Row().Key("fb-home").
				Style(s.Width(floatingBarHome), s.Height(floatingBarHome), s.NoShrink(true), s.Radius(floatingBarHome/2),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)), s.Pressed(s.Background(p.chip))).
				Label(tr("打开主窗口")).
				Tooltip(tr("打开主窗口")).
				Children(func() {
					ui.Icon(icon("layout-grid")).Style(s.FontSize(14), s.TextColor(p.muted))
				}).OnClick(func() {
				a.showMain()
			})
		})
	})
}

func floatingItemStyle(colors palette) s.Attr {
	return s.Of(s.Height(floatingItemHeight), s.Padding(0, floatingItemPadding), s.Radius(floatingItemHeight/2),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(floatingItemGap), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colors.hover)), s.Pressed(s.Background(colors.chip)))
}

func (a *app) floatingBarPill(item floatingBarItem, colors palette, active bool) {
	pill := ui.Row().Key("fb-item:"+item.Script.ID).Tooltip(item.Tooltip).
		Style(floatingItemStyle(colors), s.Grow(1), s.NoShrink(true))
	ink := colors.muted
	if active {
		pill.Style(s.Background(colors.accentSoft), s.Hover(s.Background(colors.accentSoft)))
		ink = colors.accent
	}
	pill.Children(func() {
		if item.Degraded {
			ui.Box().Style(s.Width(floatingWarningSize), s.Height(floatingWarningSize), s.Radius(floatingWarningSize/2.0), s.Background(colors.warn))
		}
		if strings.TrimSpace(item.Icon) != "" && !kubai.InButton(pill, item.Icon, kubai.Options{Size: floatingItemIcon, Color: ink}) {
			barui.RenderTrayIconInline(item.Icon, item.IconTemplate, floatingItemIcon, ink, func(name string) *ui.SVG {
				return icon(barIconName(name))
			}, barui.RenderOptions{
				ImageClient:   a.client,
				ImageCacheDir: a.barImageCacheDir(),
				Offline:       a.set.Offline,
			})
		}
		ui.Text(item.Title).Style(floatingTitleStyle(), s.MaxWidth(floatingTitleLimit), s.TextColor(colors.text), s.Ellipsis("…"))
	}).OnClick(func() {
		a.toggleFloatingBarFlyout(item)
	})
}

func floatingPanelBounds(anchor, work mygo.Rectangle, width, height int) mygo.Rectangle {
	bounds := mygo.Rectangle{X: anchor.X + (anchor.Width-width)/2, Y: anchor.Y + anchor.Height + 6, Width: width, Height: height}
	if work.Width <= 0 || work.Height <= 0 {
		return bounds
	}
	bounds.X = max(work.X+8, min(bounds.X, work.X+work.Width-width-8))
	below := work.Y + work.Height - bounds.Y
	above := anchor.Y - 6 - work.Y
	if height > below && above > below {
		bounds.Height = min(height, above)
		bounds.Y = anchor.Y - 6 - bounds.Height
	} else {
		bounds.Height = min(height, below)
	}
	return bounds
}

// toggleFloatingBarFlyout opens or closes the interactive panel for a clicked
// floating bar item, anchored cleanly below (or above) the floating bar.
func (a *app) toggleFloatingBarFlyout(it floatingBarItem) {
	if a.floatingBarFlyout != nil {
		prevID := a.floatingBarFlyoutID.Peek()
		a.floatingBarFlyout.Close()
		a.floatingBarFlyout = nil
		a.floatingBarFlyoutID.Set("")
		if prevID == it.Script.ID {
			return
		}
	}
	if a.floatingBarWin == nil {
		return
	}

	var inst *bar.Instance
	var blurRadius *float64
	if it.IsBar {
		inst = a.barInsts[it.Script.ID]
		if inst != nil {
			blurRadius = barui.PanelBlurRadius(inst.Snapshot(), inst.Spec().BlurRadius)
		}
	}
	view := a.barFlyoutViewport(inst, it.Material, 340)
	barBounds := a.floatingBarWin.Bounds()
	display, _ := matchingDisplay(connectedDisplays(), barBounds)
	bounds := floatingPanelBounds(barBounds, display.WorkArea, view.width, view.height)
	pos := mygo.Point{X: bounds.X, Y: bounds.Y}

	id := it.Script.ID
	vib := barPanelVibrancy(it.Material, blurRadius)
	var win *mygo.Window
	view.resize = panelHeightUpdater(bounds.Height, func(height int) {
		if win != nil && a.floatingBarFlyout == win {
			win.SetBounds(floatingPanelBounds(barBounds, display.WorkArea, view.width, height))
		}
	})
	win = mygo.NewWindow(trayPanelWindowOptions(pos, view.width, bounds.Height, vib, ui.View(func() {
		c := ui.Current()
		var winVib ui.Reader[bool]
		if c != nil {
			winVib = c.Vibrancy()
			if it.IsBar {
				c.Root().Style(a.barPageMotion(id, false, 5))
			}
			if vib != mygo.VibrancyNone {
				c.Root().Style(s.Background(s.Transparent))
			}
		}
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
			hasVib := winVib != nil && winVib.Get()
			th := barThemeFor(barThemeAuto)
			if it.IsBar {
				sc, ok := a.store.Script(id)
				if !ok {
					return
				}
				inst, sp, err := a.ensureBarInstance(sc)
				vibrant := hasVib && !strings.EqualFold(strings.TrimSpace(sp.Material), "solid")
				if vibrant && strings.EqualFold(strings.TrimSpace(sp.Material), "hud") {
					th = barThemeFor(barThemeDark)
				}
				var snap bar.Snapshot
				if err == nil && inst != nil {
					if !a.barThemeLockedByLiveSurface(id, sp, barThemeAuto) {
						themeName := "dark"
						if !th.Dark {
							themeName = "light"
						}
						inst.SetAppearance(themeName, vibrant)
					}
					snap = inst.Snapshot()
				} else if err != nil {
					snap.Error = err.Error()
				}
				if vibrant && snap.Panel != nil {
					th = barui.ThemeFor(th.Dark, true)
				}
				a.barRenderFlyout(snap, th, view, sp.Material, "barui:"+id+":float", inst)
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
			st := a.presentComponent(sc, componentWindowRequest{Surface: "panel"}).Run
			ui.ScrollView().TrackScroll(a.scrollState("script:float:"+id)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				a.renderScriptMenuCard(sc, st, meta, th, true)
			})
		})
	})))
	win.OnBlur(func() {
		win.Close()
	})
	win.OnClosed(func() {
		if a.floatingBarFlyout == win {
			a.floatingBarFlyout = nil
			a.floatingBarFlyoutID.Set("")
		}
	})
	if runtime.GOOS == "darwin" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.SetPosition(pos.X, pos.Y)
	a.floatingBarFlyout = win
	a.floatingBarFlyoutID.Set(id)
}
