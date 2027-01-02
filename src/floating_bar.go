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
	ClickMode    string
	CanPanel     bool
}

// floatingBarEnabled reports whether the always-on-top desktop status capsule
// should be shown. When unset (nil), it defaults to true on Windows and Linux
// (where system trays cannot display text titles beside icons) and false on macOS.
func (a *app) floatingBarEnabled() bool {
	if isMobile() {
		return false
	}
	if a.set.FloatingBar != nil {
		return *a.set.FloatingBar
	}
	return floatingBarDefaultEnabled(runtime.GOOS)
}

func floatingBarDefaultEnabled(platform string) bool {
	return platform == "windows" || platform == "linux"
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
// A menu-bar status capsule shows menu bar components regardless of whether the
// component also declares a desktop widget card surface.
func (a *app) floatingBarItems() []floatingBarItem {
	if a.store == nil || isMobile() {
		return nil
	}
	var out []floatingBarItem
	for _, sc := range a.barScripts() {
		pl := a.placementFor(sc)
		if !pl.Enabled || !pl.MenuBar || !a.supported(sc) {
			continue
		}
		inst, sp, err := a.ensureBarInstance(sc)
		title := sp.Title
		if title == "" {
			title = sc.Name
		}
		tip := title
		degraded := err != nil
		material := sp.Material
		iconSpec := sp.Icon
		isTemplate := true
		if err == nil && inst != nil {
			snap := inst.Snapshot()
			if snap.Error != "" {
				degraded = true
				tip = title + ": " + snap.Error
			}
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
		} else {
			iconSpec = barIconName(sp.Icon)
		}
		mode := pl.MenuBarMode
		if mode == "" {
			mode = "panel"
		}
		if mode == "open" && !a.detailAvailable(sc) {
			mode = "panel"
		}
		canPanel := sc.SBAWindows.Allows("panel")
		if mode == "panel" && !canPanel {
			mode = "menu"
		}
		out = append(out, floatingBarItem{
			Script:       sc,
			Title:        title,
			Tooltip:      tip,
			Icon:         iconSpec,
			IconTemplate: isTemplate,
			Degraded:     degraded,
			IsBar:        true,
			Material:     material,
			ClickMode:    mode,
			CanPanel:     canPanel,
		})
	}
	for _, sc := range a.store.Scripts() {
		if sc.IsBar() || sc.IsTable() || !a.componentInMenuBar(sc) {
			continue
		}
		meta, err := a.metaOf(sc)
		if err != nil || !meta.Menubar {
			continue
		}
		m := a.presentComponent(sc, componentWindowRequest{Surface: "menubar"})
		st := m.Run
		sum := a.resolveScriptMenuBar(sc, meta, st)
		iconName := meta.Icon
		if st != nil && st.res.Icon != "" {
			iconName = st.res.Icon
		}
		mode := sum.ClickMode
		if mode == "open" && !a.detailAvailable(sc) {
			mode = "panel"
		}
		out = append(out, floatingBarItem{
			Script:    sc,
			Title:     cutTitle(sum.Title, menuBarTitleMax),
			Tooltip:   sum.Tooltip,
			Icon:      iconName,
			Degraded:  sum.Degraded,
			ClickMode: mode,
			CanPanel:  true,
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
	width := 2*floatingBarPadding + floatingBarGrip + floatingBarHome + 3*floatingBarGap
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

func floatingBarWorkAreaMaxWidth(displays []displayInfo) int {
	maxW := floatingBarMaxWidth
	for _, d := range displays {
		wa := d.WorkArea
		if wa.Width > 80 {
			maxW = min(maxW, wa.Width-40)
			break
		}
	}
	return maxW
}

// syncFloatingBar creates, updates, resizes, or closes the desktop floating
// status bar window to reflect current settings and live menu items. It runs on
// the UI thread and never steals focus from the user's foreground app.
func (a *app) syncFloatingBar() {
	if a.win == nil || isMobile() {
		return
	}
	if !a.floatingBarEnabled() {
		a.closeFloatingBar()
		return
	}
	items := a.floatingBarItems()
	// In auto mode (FloatingBar == nil), only show the floating bar once at
	// least one menu bar component is active.
	if a.set.FloatingBar == nil && len(items) == 0 {
		a.closeFloatingBar()
		return
	}

	displays := connectedDisplays()
	w := floatingBarDesiredWidth(items, floatingBarWorkAreaMaxWidth(displays))

	if a.floatingBarWin != nil {
		if w != a.floatingBarW {
			a.floatingBarW = w
			if a.set.FloatingBarHasXY {
				// Keep a right-anchored or edge-placed capsule inside its work area
				// after its width changes.
				b := a.floatingBarWin.Bounds()
				x, y := a.clampedFloatingBarPos(displays, b.X, b.Y, w, floatingBarHeight)
				a.floatingBarWin.SetBounds(mygo.Rectangle{X: x, Y: y, Width: w, Height: floatingBarHeight})
			} else {
				b := a.floatingBarWin.Bounds()
				x, _ := a.resolveFloatingBarPos(displays, w, floatingBarHeight)
				if b.X == a.floatingBarLastDefaultX {
					a.floatingBarWin.SetBounds(mygo.Rectangle{X: x, Y: b.Y, Width: w, Height: floatingBarHeight})
					a.floatingBarLastDefaultX = x
				} else {
					a.floatingBarWin.SetSize(w, floatingBarHeight)
				}
			}
		}
		a.floatingBarWin.Update(func() {})
		return
	}

	x, y := a.resolveFloatingBarPos(displays, w, floatingBarHeight)
	a.floatingBarW = w
	a.floatingBarLastDefaultX = x
	opts := floatingBarWindowOptions(runtime.GOOS)
	opts.Title = appName()
	opts.Width = w
	opts.X, opts.Y = x, y
	opts.Position = &mygo.Point{X: x, Y: y}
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
		a.closeFloatingBarFlyout()
	})
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.SetPosition(x, y)
	a.floatingBarWin = win
	win.ShowInactive()
}

func (a *app) clampedFloatingBarPos(displays []displayInfo, x, y, w, h int) (int, int) {
	for _, d := range displays {
		wa := d.WorkArea
		if x < wa.X+wa.Width-32 && x+w > wa.X+32 && y < wa.Y+wa.Height-8 && y+h > wa.Y+8 {
			return max(wa.X+4, min(x, wa.X+wa.Width-w-4)), max(wa.Y+4, min(y, wa.Y+wa.Height-h-4))
		}
	}
	return x, y
}

// floatingBarWindowOptions keeps the capsule itself a non-Panel frameless
// window: on Windows Panel forces DWM rounded tool-window chrome and on Linux
// non-Panel overlayWindow opts into layer-shell above other apps on Wayland.
// Showing inactive from Hidden avoids stealing focus on startup and updates.
func floatingBarWindowOptions(platform string) mygo.WindowOptions {
	return mygo.WindowOptions{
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
		CornerRadius:      floatingBarHeight / 2,
		DisableShadow:     true,
		Hidden:            true,
		Vibrancy:          floatingBarVibrancy(platform),
	}
}

func floatingBarVibrancy(platform string) mygo.Vibrancy {
	if platform == "darwin" {
		return mygo.VibrancyPopover
	}
	return mygo.VibrancyNone
}

func (a *app) closeFloatingBar() {
	a.closeFloatingBarFlyout()
	if a.floatingBarWin != nil {
		w := a.floatingBarWin
		a.floatingBarWin = nil
		a.floatingBarW = 0
		w.Close()
	}
}

func (a *app) closeFloatingBarFlyout() {
	if a.floatingBarFlyout != nil {
		w := a.floatingBarFlyout
		a.floatingBarFlyout = nil
		w.Close()
	}
	if a.floatingBarFlyoutID != nil && a.floatingBarFlyoutID.Peek() != "" {
		a.floatingBarFlyoutID.Set("")
	}
}

// floatingBarView builds the translucent desktop status capsule UI.
func (a *app) floatingBarView() {
	a.ensureRev()
	if a.floatingBarFlyoutID == nil {
		a.floatingBarFlyoutID = ui.NewSignal("")
	}
	ui.Current().Root().Style(s.Background(s.Transparent))
	ui.Dynamic(func() {
		a.trackBarUI()
		a.trackUI()
		applySkin()
		p := pal()
		items := a.floatingBarItems()
		activeID := a.floatingBarFlyoutID.Get()

		surface := activeTokens().BgElevated
		c := ui.Current()
		if c.Vibrancy() != nil && c.Vibrancy().Get() {
			surface = surface.Alpha(0.72)
		} else if !p.dark {
			surface = p.canvas.Mix(p.card, 0.55)
		}
		root := ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Gap(floatingBarGap), s.Align(s.Center),
			s.Radius(floatingBarHeight/2), s.Overflow(s.Clip), s.Background(surface),
			s.BorderWidth(1), s.BorderColor(activeTokens().Border), s.Padding(0, floatingBarPadding-1),
		).DragWindow()

		root.ContextMenu(func(m *ui.Menu) {
			m.Item(tr("打开主窗口")).OnClick(func() {
				a.showWindow()
			})
			m.Item(tr("组件管理")).OnClick(func() {
				a.showWindow()
				a.router.Push("/edit")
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
					Style(floatingItemStyle(p)).
					Children(func() {
						ui.Icon(icon("gauge")).Style(s.FontSize(floatingItemIcon), s.TextColor(p.accent))
						ui.Text(tr("点击配置菜单组件")).Style(floatingTitleStyle(), s.TextColor(p.muted), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
					}).OnClick(func() {
					a.showWindow()
					a.router.Push("/edit")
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
				a.showWindow()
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
		Style(floatingItemStyle(colors), s.NoShrink(true))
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
		a.activateFloatingBarItem(item)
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
		bounds.Height = max(1, min(height, below))
	}
	return bounds
}

func (a *app) activateFloatingBarItem(it floatingBarItem) {
	switch it.ClickMode {
	case "open":
		a.closeFloatingBarFlyout()
		a.openTrayDetail(it.Script.ID)
	case "menu":
		a.closeFloatingBarFlyout()
		a.popupFloatingBarMenu(it)
	default:
		a.toggleFloatingBarFlyout(it)
	}
}

func (a *app) popupFloatingBarMenu(it floatingBarItem) {
	if a.floatingBarWin == nil {
		return
	}
	var menu *mygo.Menu
	if it.IsBar {
		menu = a.barTrayMenu(it.Script.ID, nil, it.CanPanel)
	} else if sc, st, ok := a.menuBarCard(it.Script.ID); ok {
		menu = a.scriptTrayMenu(sc, st, nil, true)
	}
	if menu != nil {
		// PopupAt expects coordinates relative to the window's top-left corner.
		menu.PopupAt(a.floatingBarWin, 0, floatingBarHeight)
	}
}

func (a *app) floatingBarFlyoutMaterial(it floatingBarItem) (string, *float64) {
	if !it.IsBar {
		return "popover", nil
	}
	inst := a.barInsts[it.Script.ID]
	if inst == nil {
		if sc, ok := a.store.Script(it.Script.ID); ok {
			inst, _, _ = a.ensureBarInstance(sc)
		}
	}
	if inst != nil {
		return inst.Spec().Material, barui.PanelBlurRadius(inst.Snapshot(), inst.Spec().BlurRadius)
	}
	return it.Material, nil
}

// toggleFloatingBarFlyout opens or closes the interactive panel for a clicked
// floating bar item, anchored cleanly below (or above) the floating bar.
func (a *app) toggleFloatingBarFlyout(it floatingBarItem) {
	if !it.CanPanel {
		a.popupFloatingBarMenu(it)
		return
	}
	if a.floatingBarFlyout != nil {
		prevID := ""
		if a.floatingBarFlyoutID != nil {
			prevID = a.floatingBarFlyoutID.Peek()
		}
		a.closeFloatingBarFlyout()
		if prevID == it.Script.ID {
			return
		}
	}
	if a.recentlyClosedFlyout("floating:"+it.Script.ID) || a.floatingBarWin == nil {
		return
	}

	material, blurRadius := a.floatingBarFlyoutMaterial(it)
	view := barViewport{width: 372, height: 470}
	if it.IsBar {
		view = a.barFlyoutViewport(a.barInsts[it.Script.ID], material, barui.DefaultPanelHeight)
	}
	barBounds := a.floatingBarWin.Bounds()
	display, _ := matchingDisplay(connectedDisplays(), barBounds)
	work := display.WorkArea
	if work.Width <= 0 || work.Height <= 0 {
		work = display.Bounds
	}
	bounds := floatingPanelBounds(barBounds, work, view.width, workHeightClamp(work, view.height))
	pos := mygo.Point{X: bounds.X, Y: bounds.Y}

	id := it.Script.ID
	isBar := it.IsBar
	vib := barPanelVibrancy(material, blurRadius)
	var win *mygo.Window
	view.resize = panelHeightUpdater(bounds.Height, func(height int) {
		if win != nil && a.floatingBarFlyout == win {
			win.SetBounds(floatingPanelBounds(barBounds, work, view.width, workHeightClamp(work, height)))
		}
	})
	content := func() {
		ui.Shortcut(0, ui.KeyEscape, func() {
			if win != nil {
				win.Close()
			}
		})
		if isBar {
			a.barFlyoutView(id, view, nil)
			return
		}
		c := ui.Current()
		c.Root().Style(s.Background(s.Transparent))
		winVib := c.Vibrancy()
		ui.Dynamic(func() {
			a.trackUI()
			applySkin()
			sc, st, ok := a.menuBarCard(id)
			if !ok {
				return
			}
			meta, err := a.metaOf(sc)
			if err != nil {
				return
			}
			hasVib := winVib != nil && winVib.Get()
			th := barThemeFor(barThemeAuto)
			if !hasVib {
				ui.ScrollView().TrackScroll(a.scrollState("script:float:"+id)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					a.renderScriptMenuCardWidth(sc, st, meta, th, false, float32(view.width))
				})
				return
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
				ui.ScrollView().TrackScroll(a.scrollState("script:float:"+id)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					a.renderScriptMenuCardWidth(sc, st, meta, barui.ThemeFor(th.Dark, true), true, float32(view.width))
				})
			})
		})
	}
	opts := trayPanelWindowOptions(pos, view.width, bounds.Height, vib, ui.View(content))
	opts.Position = &pos
	win = mygo.NewWindow(opts)
	win.OnBlur(func() {
		win.Close()
	})
	win.OnClosed(func() {
		if a.floatingBarFlyout == win {
			a.floatingBarFlyout = nil
			if a.floatingBarFlyoutID != nil {
				a.floatingBarFlyoutID.Set("")
			}
			a.markFlyoutClosed("floating:" + id)
			a.bump()
		}
	})
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.SetBounds(bounds)
	a.floatingBarFlyout = win
	if a.floatingBarFlyoutID == nil {
		a.floatingBarFlyoutID = ui.NewSignal("")
	}
	a.floatingBarFlyoutID.Set(id)
	if runtime.GOOS == "darwin" {
		win.OnReadyToShow(win.Show)
	}
}

func workHeightClamp(work mygo.Rectangle, height int) int {
	available := work.Height - 14
	if available <= 0 {
		return max(1, height)
	}
	return max(1, min(height, available))
}
