package main

import (
	"math"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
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

type floatingBarItem struct {
	ID           string
	Title        string
	Tooltip      string
	Icon         string
	IconTemplate bool
	Degraded     bool
	IsBar        bool
	ClickMode    string
	CanPanel     bool
}

type floatingBarEntry struct {
	item  *ui.Signal[floatingBarItem]
	width int
}

type floatingBarState struct {
	items        *ui.Signal[[]*floatingBarEntry]
	byID         map[string]*floatingBarEntry
	contentWidth *ui.Signal[int]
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
	a.cancelFloatingBarMove()
	a.set.FloatingBarHasXY = false
	a.set.FloatingBarX, a.set.FloatingBarY = 0, 0
	a.persistSettings()
	a.layoutFloatingBar()
}

func (a *app) floatingBarItemFor(sc store.Script, st *runState) (floatingBarItem, bool) {
	if sc.IsTable() || !a.specOf(sc).SupportsFloatingBar(caps.OS()) {
		return floatingBarItem{}, false
	}
	pl := a.placementFor(sc)
	if !pl.Enabled || !pl.MenuBar {
		return floatingBarItem{}, false
	}
	item := floatingBarItem{ID: sc.ID, IsBar: sc.IsBar(), CanPanel: sc.SBAWindows.Allows("panel")}
	if !sc.IsBar() {
		meta, err := a.metaOf(sc)
		if err != nil || !meta.Menubar {
			return floatingBarItem{}, false
		}
		if st == nil {
			_, vals := a.viewOf(sc.ID, meta.Dims)
			st = a.runs[a.runKeyOf(sc.ID, sc, meta, vals)]
		}
		item.Icon = meta.Icon
		if st == nil {
			item.Title, item.Tooltip = "…", sc.Name
			item.ClickMode = pl.ClickMode(nil)
		} else {
			item.Title, item.Tooltip = menuBarText(sc, st)
			item.Degraded = scriptMenuBarDegraded(st, item.Title)
			item.ClickMode, _ = a.scriptMenuBarKind(sc, st.res)
			if st.res.Icon != "" {
				item.Icon = st.res.Icon
			}
		}
		item.ClickMode = a.effectiveMenuClickMode(sc, item.ClickMode)
		return item, true
	}
	sp, snap, _ := a.menuBarSnapshot(sc)
	item.ClickMode = a.effectiveMenuClickMode(sc, pl.MenuBarMode)
	item.Title, item.Icon, item.IconTemplate = sp.Title, sp.Icon, true
	if item.Title == "" {
		item.Title = sc.Name
	}
	item.Tooltip = item.Title
	if tray := snap.Tray; tray != nil {
		if title := strings.TrimSpace(tray.Title); title != "" {
			item.Title = title
		}
		if tray.Tooltip != "" {
			item.Tooltip = tray.Tooltip
		}
		if strings.TrimSpace(tray.Icon) != "" {
			item.Icon = tray.Icon
		}
		item.IconTemplate = tray.IconTemplate
		if tray.Error != "" {
			item.Degraded = true
			item.Tooltip += "\n" + tray.Error
		}
	}
	if snap.Error != "" {
		item.Degraded = true
		item.Tooltip += "\n" + snap.Error
	}
	return item, true
}

func (a *app) floatingBarItems() []floatingBarItem {
	if a.store == nil || isMobile() {
		return nil
	}
	var items []floatingBarItem
	for _, sc := range a.orderedMenuComponents() {
		if item, ok := a.floatingBarItemFor(sc, nil); ok {
			items = append(items, item)
		}
	}
	return items
}

func (a *app) updateFloatingBarItem(sc store.Script, st *runState) {
	state := &a.floatingBarState
	entry := state.byID[sc.ID]
	if entry == nil {
		return
	}
	item, ok := a.floatingBarItemFor(sc, st)
	if !ok {
		a.syncFloatingBar()
		return
	}
	previous := entry.item.Peek()
	if item == previous {
		return
	}
	if item.ClickMode != "panel" && a.floatingBarFlyoutID.Peek() == sc.ID {
		a.closeFloatingBarFlyout()
	}
	entry.item.Set(item)
	if item.Title == previous.Title && item.Icon == previous.Icon && item.Degraded == previous.Degraded {
		return
	}
	width := floatingItemWidth(item)
	if width != entry.width {
		previousWidth := a.floatingBarWidth()
		state.contentWidth.Set(state.contentWidth.Peek() + width - entry.width)
		entry.width = width
		if a.floatingBarWidth() != previousWidth {
			a.layoutFloatingBar()
		}
	}
}

func floatingTitleStyle() s.Attr {
	return s.Of(s.FontSize(12.5), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true))
}

func floatingItemWidth(item floatingBarItem) int {
	width := min(int(math.Ceil(float64(ui.ShapeText(item.Title, floatingTitleStyle(), 0).Width))), floatingTitleLimit)
	width += 2 * floatingItemPadding
	if strings.TrimSpace(item.Icon) != "" {
		width += floatingItemIcon + floatingItemGap
	}
	if item.Degraded {
		width += floatingWarningSize + floatingItemGap
	}
	return width
}

func floatingBarBaseWidth(count int) int {
	width := 2*floatingBarPadding + floatingBarGrip + floatingBarHome + 3*floatingBarGap
	if count == 0 {
		width += floatingItemWidth(floatingBarItem{Title: tr("点击配置菜单组件"), Icon: "gauge"})
	}
	return width + max(0, count-1)*(1+2*floatingBarGap)
}

func (a *app) syncFloatingBar() {
	if a.win == nil || a.quitting {
		return
	}
	if !a.floatingBarEnabled() {
		a.closeFloatingBar()
		return
	}
	items := a.floatingBarItems()
	if a.set.FloatingBar == nil && len(items) == 0 {
		a.closeFloatingBar()
		return
	}
	a.publishFloatingBar(items)
	a.layoutFloatingBar()
}

func (a *app) publishFloatingBar(items []floatingBarItem) {
	state := &a.floatingBarState
	entries := make([]*floatingBarEntry, 0, len(items))
	byID := make(map[string]*floatingBarEntry, len(items))
	for _, item := range items {
		entry := state.byID[item.ID]
		if entry == nil {
			entry = &floatingBarEntry{item: ui.NewSignal(item)}
			entry.width = floatingItemWidth(item)
		} else if item != entry.item.Peek() {
			entry.item.Set(item)
			entry.width = floatingItemWidth(item)
		}
		entries = append(entries, entry)
		byID[item.ID] = entry
	}
	if active := a.floatingBarFlyoutID.Peek(); active != "" {
		if entry := byID[active]; entry == nil || entry.item.Peek().ClickMode != "panel" {
			a.closeFloatingBarFlyout()
		}
	}
	width := floatingBarBaseWidth(len(entries))
	for _, entry := range entries {
		width += entry.width
	}
	state.byID = byID
	state.contentWidth.Set(width)
	state.items.Set(entries)
}

func (a *app) closeFloatingBar() {
	a.closeFloatingBarFlyout()
	if a.floatingBarMoveTimer != nil {
		a.cancelFloatingBarMove()
		a.persistSettings()
	}
	if a.floatingBarDisplayOff != nil {
		a.floatingBarDisplayOff()
		a.floatingBarDisplayOff = nil
	}
	if win := a.floatingBarWin; win != nil {
		a.floatingBarWin = nil
		a.floatingBarBounds = mygo.Rectangle{}
		win.Close()
	}
	if a.floatingBarState.items != nil {
		a.floatingBarState.items.Set(nil)
		a.floatingBarState.byID = nil
		a.floatingBarState.contentWidth.Set(0)
	}
}

func (a *app) closeFloatingBarFlyout() {
	if a.floatingBarFlyoutID == nil {
		return
	}
	id := a.floatingBarFlyoutID.Peek()
	if id == "" {
		return
	}
	a.closeComponentFlyout(id)
}

// floatingBarView builds the translucent desktop status capsule UI.
func (a *app) floatingBarView() {
	ui.Current().Root().Style(s.Background(s.Transparent))
	ui.Dynamic(func() {
		_ = skinSig.Get()
		_ = themeModeSig.Get()
		_ = accentSig.Get()
		_ = langSig.Get()
		applySkin()
		p := pal()
		items := a.floatingBarState.items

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

			ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
				ui.Row().Key("fb-empty").
					Style(floatingItemStyle(p), s.Grow(1), s.MinWidth(0)).
					Children(func() {
						ui.Icon(icon("gauge")).Style(s.FontSize(floatingItemIcon), s.TextColor(p.accent))
						ui.Text(tr("点击配置菜单组件")).Style(floatingTitleStyle(), s.TextColor(p.muted), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
					}).OnClick(func() {
					a.showWindow()
					a.router.Push("/edit")
				})
			}, func() {
				scroll := a.scrollState("floating-bar:items")
				overflow := func() bool { return float32(a.floatingBarState.contentWidth.Get()) > c.Size().Get().Width }
				ui.Show(overflow, func() { floatingScrollButton(scroll, p, -1) })
				ui.ScrollView().Key("fb-items").TrackScroll(scroll).Scrollbars(false).
					OnScroll(func(event ui.ScrollEvent) bool {
						if event.DX != 0 || event.DY == 0 || scroll.MaxX() <= 0 {
							return false
						}
						scroll.ScrollTo(max(0, min(scroll.MaxX(), scroll.X()+event.DY)), 0)
						return true
					}).
					Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Shrink(1), s.MinWidth(0),
						s.Height(floatingItemHeight), s.Align(s.Center), s.Gap(floatingBarGap)).Children(func() {
					ui.For(items, func(entry *floatingBarEntry) string { return entry.item.Peek().ID }, func(entry *floatingBarEntry) {
						ui.Show(func() bool {
							current := items.Get()
							return len(current) > 0 && current[0] != entry
						}, func() {
							ui.Box().Style(s.Width(1), s.Height(14), s.NoShrink(true), s.Background(activeTokens().Border))
						})
						ui.DynamicOn(func() bool { return a.floatingBarFlyoutID.Get() == entry.item.Peek().ID }, func(active bool) {
							ui.Dynamic(func() { a.floatingBarPill(entry.item.Get(), p, active) })
						})
					})
				})
				ui.Show(overflow, func() { floatingScrollButton(scroll, p, 1) })
			})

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

func floatingScrollButton(scroll *ui.ScrollState, colors palette, direction float32) {
	name, label := "chevron-right", tr("下一页")
	if direction < 0 {
		name, label = "chevron-left", tr("上一页")
	}
	button := ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(20), s.Height(floatingItemHeight), s.NoShrink(true), s.Radius(10),
		s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(colors.hover)),
	).Disabled(func() bool {
		return direction < 0 && scroll.X() <= 0 || direction > 0 && scroll.X() >= scroll.MaxX()
	})
	button.Children(func() {
		ui.Icon(icon(name)).Style(s.TextColor(colors.muted), s.FontSize(13))
	}).OnClick(func() {
		scroll.ScrollTo(max(0, min(scroll.MaxX(), scroll.X()+direction*120)), 0)
	})
}

func floatingItemStyle(colors palette) s.Attr {
	return s.Of(s.Height(floatingItemHeight), s.Padding(0, floatingItemPadding), s.Radius(floatingItemHeight/2),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(floatingItemGap), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colors.hover)), s.Pressed(s.Background(colors.chip)))
}

func (a *app) floatingBarPill(item floatingBarItem, colors palette, active bool) {
	pill := ui.ButtonBase().Key("fb-item:"+item.ID).Label(item.Title).Tooltip(item.Tooltip).
		Style(floatingItemStyle(colors), s.NoShrink(true))
	ink := colors.muted
	if active {
		pill.Style(s.Background(colors.accentSoft), s.Hover(s.Background(colors.accentSoft)))
		ink = colors.accent
	}
	var anchorX int
	pill.OnPointer(func(event ui.PointerEvent) {
		if event.Kind == ui.PointerPress && event.Button == 0 {
			anchorX = int(math.Round(float64(event.Window.X)))
		} else if event.Kind == ui.PointerCancel {
			anchorX = 0
		}
	}).Children(func() {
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
		a.activateFloatingBarItem(item, anchorX)
		anchorX = 0
	})
}

func floatingPanelBounds(anchor, work mygo.Rectangle, width, height int) mygo.Rectangle {
	bounds := mygo.Rectangle{X: anchor.X + (anchor.Width-width)/2, Y: anchor.Y + anchor.Height + 6, Width: width, Height: height}
	if work.Width <= 0 || work.Height <= 0 {
		return bounds
	}
	margin := min(8, (work.Width-1)/2)
	bounds.Width = min(width, work.Width-2*margin)
	bounds.X = max(work.X+margin, min(anchor.X+(anchor.Width-bounds.Width)/2, work.X+work.Width-bounds.Width-margin))
	below := work.Y + work.Height - bounds.Y
	above := anchor.Y - 6 - work.Y
	if height > below && above > below {
		bounds.Height = min(height, above)
		bounds.Y = anchor.Y - 6 - bounds.Height
	} else {
		bounds.Height = min(height, below)
	}
	if bounds.Height <= 0 {
		bounds.Height = min(height, work.Height)
		bounds.Y = work.Y
	}
	return bounds
}

func (a *app) floatingBarAnchor(id string, pointerX int) mygo.Rectangle {
	bounds := a.floatingBarBounds
	if pointerX <= 0 {
		offset := floatingBarPadding + floatingBarGrip + floatingBarGap
		for _, entry := range a.floatingBarState.items.Peek() {
			if entry.item.Peek().ID == id {
				pointerX = offset + entry.width/2 - int(a.scrollState("floating-bar:items").X())
				break
			}
			offset += entry.width + 1 + 2*floatingBarGap
		}
	}
	bounds.X += max(0, min(pointerX, bounds.Width-1))
	bounds.Width = 1
	return bounds
}

func (a *app) activateFloatingBarItem(item floatingBarItem, pointerX int) {
	if a.floatingBarWin == nil {
		return
	}
	if entry := a.floatingBarState.byID[item.ID]; entry == nil || entry.item.Peek() != item {
		return
	}
	id := item.ID
	previous := a.floatingBarFlyoutID.Peek()
	a.closeFloatingBarFlyout()
	if previous == id && item.ClickMode == "panel" {
		return
	}
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	if item.IsBar {
		if _, _, err := a.ensureBarInstance(sc); err != nil {
			a.pushToast(err.Error(), "", "error", "", nil)
			return
		}
	}
	switch item.ClickMode {
	case "open":
		a.openTrayDetail(id)
	case "menu":
		anchor := a.floatingBarAnchor(id, pointerX)
		var menu *mygo.Menu
		if item.IsBar {
			menu = a.barTrayMenu(id, nil, false)
		} else if card, st, ok := a.menuBarCard(id); ok {
			menu = a.menuBarMenu(card, st)
		}
		if menu != nil {
			menu.PopupAt(a.floatingBarWin, anchor.X-a.floatingBarBounds.X, anchor.Height)
		}
	case "panel":
		if item.CanPanel && !a.recentlyClosedFlyout(id) {
			a.openFloatingBarFlyout(item, a.floatingBarAnchor(id, pointerX))
		}
	}
}

func (a *app) openFloatingBarFlyout(item floatingBarItem, anchor mygo.Rectangle) {
	id := item.ID
	if previous := a.barFlyouts[id]; previous != nil {
		previous.Close()
		return
	}
	view := barViewport{width: 372, height: 470}
	vib := mygo.VibrancyPopover
	if item.IsBar {
		inst := a.barInsts[id]
		sp := inst.Spec()
		vib = barPanelVibrancy(sp.Material, barui.PanelBlurRadius(inst.Snapshot(), sp.BlurRadius))
		view = a.barFlyoutViewport(inst, sp.Material, barui.DefaultPanelHeight)
	}
	view, build := a.withDesktopControl(id, view, func(inner barViewport) {
		if item.IsBar {
			a.barFlyoutView(id, inner, nil)
		} else {
			a.scriptFlyoutView(id, inner.width)
		}
	})
	work := floatingBarWorkArea(connectedDisplays(), anchor)
	bounds := floatingPanelBounds(anchor, work, view.width, view.height)
	view.width, view.height = bounds.Width, bounds.Height
	pos := mygo.Point{X: bounds.X, Y: bounds.Y}
	var win *mygo.Window
	view.resize = panelHeightUpdater(bounds.Height, func(height int) {
		if a.barFlyouts[id] == win && win != nil {
			win.SetBounds(floatingPanelBounds(anchor, work, view.width, height))
		}
	})
	content := func() {
		ui.Shortcut(0, ui.KeyEscape, win.Close)
		build(view)
	}
	opts := trayPanelWindowOptions(pos, bounds.Width, bounds.Height, vib, ui.View(content))
	opts.Position = &pos
	win = mygo.NewWindow(opts)
	a.barFlyouts[id] = win
	a.barFlyoutActive[id] = vib != mygo.VibrancyNone
	a.floatingBarFlyoutID.Set(id)
	win.OnBlur(win.Close)
	win.OnClosed(func() {
		if a.barFlyouts[id] == win {
			a.markFlyoutClosed(id)
		}
	})
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	if opts.Hidden {
		win.OnReadyToShow(win.Show)
	}
}
