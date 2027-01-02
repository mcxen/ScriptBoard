package main

import (
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func (a *app) supportsDesktopControl(sc store.Script) bool {
	return a.specOf(sc).SupportsDesktopControl(caps.OS()) && a.supportsDesktopWidget(sc)
}

func (a *app) setDesktopFromMenu(sc store.Script, on bool) {
	current, ok := a.store.Script(sc.ID)
	if !ok || current.Source != sc.Source || !a.componentConfig(current).Enabled || !a.supportsDesktopControl(current) {
		return
	}
	if a.isDesktopWidgetEnabled(sc.ID) != on {
		a.toggleDesktopWidget(sc.ID)
	}
	if a.isDesktopWidgetEnabled(sc.ID) == on {
		a.closeComponentFlyout(sc.ID)
	}
}

func (a *app) syncDesktopControl(id string) {
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	if inst := a.barInsts[id]; inst != nil {
		inst.SetDesktopState(a.isDesktopWidgetEnabled(id), a.supportsDesktopControl(sc))
	}
	if a.win == nil || !a.componentInMenuBar(sc) {
		return
	}
	if sc.IsBar() {
		if tray := a.barTrays[id]; tray != nil {
			mode := a.effectiveMenuClickMode(sc, a.placementFor(sc).MenuBarMode)
			if mode == "menu" || runtime.GOOS == "linux" {
				tray.SetMenu(a.barTrayMenu(id, tray, mode == "panel"))
			}
		}
	} else if tray := a.bars[id]; tray != nil {
		if card, run, ok := a.menuBarCard(id); ok {
			mode, _ := a.scriptMenuBarKind(card, run.res)
			if mode == "menu" || runtime.GOOS == "linux" {
				tray.SetMenu(a.scriptTrayMenu(card, run, tray, mode == "panel"))
			}
		}
	}
}

func desktopControlLabel(mode string, pinned bool) string {
	if mode == "switch" {
		return tr("桌面悬浮窗")
	}
	if pinned {
		return tr("关闭桌面组件")
	}
	return tr("固定到桌面")
}

func (a *app) desktopMenuItem(sc store.Script, mode, label string, disabled bool) *mygo.MenuItem {
	pinned := a.isDesktopWidgetEnabled(sc.ID)
	if label == "" {
		label = desktopControlLabel(mode, pinned)
	}
	item := &mygo.MenuItem{Label: label, Disabled: disabled || !a.componentConfig(sc).Enabled || !a.supportsDesktopControl(sc)}
	if mode == "switch" {
		item.Type, item.Checked = mygo.MenuItemCheckbox, pinned
	}
	if !item.Disabled {
		item.Click = func(*mygo.MenuItem, *mygo.Window) { a.setDesktopFromMenu(sc, !a.isDesktopWidgetEnabled(sc.ID)) }
	}
	return item
}

func hasDesktopMenuEntry(entries []engine.MenuEntry) bool {
	return slices.ContainsFunc(entries, func(entry engine.MenuEntry) bool {
		return strings.TrimSpace(entry.Action) == bar.DesktopAction || hasDesktopMenuEntry(entry.Items)
	})
}

func isDesktopCardAction(action engine.CardAction) bool {
	return strings.TrimSpace(action.Action) == bar.DesktopAction
}

func hasDesktopCardActions(actions []engine.CardAction) bool {
	return slices.ContainsFunc(actions, isDesktopCardAction)
}

func tileHasDesktopAction(tile engine.Tile) bool {
	if tile.Action != nil && isDesktopCardAction(*tile.Action) {
		return true
	}
	if tile.Detail != nil && isDesktopCardAction(*tile.Detail) {
		return true
	}
	for _, option := range tile.Options {
		if isDesktopCardAction(option.Action) {
			return true
		}
	}
	return false
}

func tilesHaveDesktopAction(tiles []engine.Tile) bool {
	return slices.ContainsFunc(tiles, tileHasDesktopAction)
}

func hasDesktopTileActions(board *engine.TileBoard) bool {
	if board == nil {
		return false
	}
	if tileHasDesktopAction(board.Hero) || tilesHaveDesktopAction(board.Items) ||
		tilesHaveDesktopAction(board.Shortcuts) || hasDesktopCardActions(board.Controls) {
		return true
	}
	for _, group := range board.Groups {
		if tilesHaveDesktopAction(group.Items) {
			return true
		}
	}
	for _, control := range board.Ranges {
		if isDesktopCardAction(control.Action) {
			return true
		}
	}
	for _, filter := range board.Filters {
		if isDesktopCardAction(filter.Action) {
			return true
		}
	}
	return false
}

func hasAuthoredDesktopResult(res engine.Result) bool {
	return hasDesktopMenuEntry(res.Menu) || hasDesktopCardActions(res.Actions) || hasDesktopTileActions(res.Tiles)
}

func barNodeHasDesktopAction(node *bar.Node) bool {
	if node == nil {
		return false
	}
	if node.Type == "Button" || node.Type == "Switch" {
		if action, _ := node.Props["action"].(string); strings.TrimSpace(action) == bar.DesktopAction {
			return true
		}
	}
	for _, child := range node.Children {
		if barNodeHasDesktopAction(child) {
			return true
		}
	}
	return false
}

func barSnapshotHasDesktopAction(snap bar.Snapshot) bool {
	if snap.Tray != nil && slices.ContainsFunc(snap.Tray.Menu, func(item bar.MenuItemSpec) bool {
		return item.Action == bar.DesktopAction
	}) {
		return true
	}
	return barNodeHasDesktopAction(snap.Panel)
}

func (a *app) hasAuthoredDesktopControl(sc store.Script) bool {
	if sc.IsBar() {
		_, snap, ok := a.menuBarSnapshot(sc)
		return ok && barSnapshotHasDesktopAction(snap)
	}
	meta, err := a.metaOf(sc)
	if err != nil || !meta.Menubar {
		return false
	}
	_, vals := a.viewOf(sc.ID, meta.Dims)
	st := a.runs[a.runKeyOf(sc.ID, sc, meta, vals)]
	return st != nil && hasAuthoredDesktopResult(st.res)
}

func (a *app) menuDesktopControl(sc store.Script) string {
	mode := a.componentConfig(sc).MenuBar.DesktopControl
	if (mode == "button" || mode == "switch") && a.supportsDesktopControl(sc) && !a.hasAuthoredDesktopControl(sc) {
		return mode
	}
	return ""
}

const desktopControlHeight = 38

func desktopPreviewEntries(entries []engine.MenuEntry, mode string, pinned bool) []engine.MenuEntry {
	if mode == "" || hasDesktopMenuEntry(entries) {
		return entries
	}
	return append(slices.Clone(entries), engine.MenuEntry{Label: desktopControlLabel(mode, pinned), Checked: pinned && mode == "switch"})
}

func (a *app) withDesktopControl(id string, view barViewport, build func(barViewport)) (barViewport, func(barViewport)) {
	sc, ok := a.store.Script(id)
	if !ok {
		return view, build
	}
	mode := a.menuDesktopControl(sc)
	if mode == "" {
		return view, build
	}
	view.height += desktopControlHeight
	return view, func(outer barViewport) {
		inner := outer
		inner.height = max(1, outer.height-desktopControlHeight)
		if outer.resize != nil {
			inner.resize = func(height int) { outer.resize(height + desktopControlHeight) }
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
				build(inner)
			})
			a.desktopControlRow(sc, mode)
		})
	}
}

func (a *app) desktopControlRow(sc store.Script, mode string) {
	ui.DynamicOn(func() bool {
		a.trackUI()
		return a.isDesktopWidgetEnabled(sc.ID)
	}, func(pinned bool) {
		label := desktopControlLabel(mode, pinned)
		ui.Row().Key("desktop-control:"+sc.ID).Style(s.Width(s.Fill), s.Height(desktopControlHeight), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.End), s.Padding(0, 12), s.Background(pal().card),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(pal().hairline)).Children(func() {
			if mode == "switch" {
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall), s.TextColor(pal().text), s.Cursor(s.CursorPointer)).
					OnClick(func() { a.setDesktopFromMenu(sc, !pinned) })
				on := pinned
				toggle(&on, func() { a.setDesktopFromMenu(sc, on) }).Label(label)
			} else {
				btn(label).OnClick(func() { a.setDesktopFromMenu(sc, !pinned) })
			}
		})
	})
}
