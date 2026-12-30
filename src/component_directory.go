package main

import (
	"net/url"
	"strings"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

func componentEditorURL(id, surface string) string {
	path := "/edit/" + url.PathEscape(id)
	if surface != "" {
		return path + "?surface=" + url.QueryEscape(surface)
	}
	return path
}

// A tab is not a new visit: Back returns to the directory (and its filter).
func (a *app) replaceComponentSurface(id, surface string) {
	a.router.Replace(componentEditorURL(id, surface))
}

// Top bar and page may mount in either order. Never show a previous draft for
// a missing bookmark; a freshly created, unsaved draft is valid in its own URL.
func (a *app) prepareComponentEditor(id string) bool {
	if id == "" {
		return false
	}
	if a.editorRouteID == id && a.draft.ID == id {
		return true
	}
	if a.draft.ID != id {
		if _, exists := a.store.Script(id); !exists {
			return false
		}
	}
	a.openEditor(id)
	a.editorRouteID = id
	return a.draft.ID == id
}

// One contract for the directory, stage and context menus. Reading
// capabilities never starts an instance or solicits an OS/permission grant.
// Explicit surfaces coexist with installed, older components that returned
// panels without a surfaces attribute. A panel can be shown as a Home card.
func (a *app) componentSurfaceReason(sc store.Script, surface string) string {
	if surface == "master" {
		return ""
	}
	if isMobile() && (surface == "menubar" || surface == "desktop" || surface == "dock") {
		return tr("仅电脑")
	}
	if _, _, pure := a.scriptDataCap(sc); pure {
		return tr("纯数据，无视图")
	}
	meta, err := a.metaOf(sc)
	if err != nil {
		return tr("无法读取组件声明")
	}
	resolved := a.specOf(sc)
	// Match the actual preview/runtime gate, including legacy menu-only
	// declarations and community platform restrictions. A panel preview
	// needs no system tray, but cannot run an unsupported component.
	if !resolved.SupportsOS(caps.OS()) {
		return tr("此设备不支持")
	}
	hasCard, hasPanel := sc.SBAWindows.Allows("home"), sc.SBAWindows.Allows("panel") && !sc.IsTable() && meta.Menubar
	hasDesktop, hasDock := sc.SBAWindows.Allows("desktop") && hasCard, sc.SBAWindows.Allows("dock") && hasPanel
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		if err != nil {
			return tr("无法读取组件声明")
		}
		hasPanel = sc.SBAWindows.Allows("panel") && (len(sp.Surfaces) == 0 || sp.DeclaresSurface("panel"))
		hasCard = sc.SBAWindows.Allows("home") && (hasPanel || sp.DeclaresSurface("card"))
		hasDesktop = sc.SBAWindows.Allows("desktop") && (hasCard || sp.DeclaresSurface("desktop"))
		hasDock = sc.SBAWindows.Allows("dock") && (hasPanel || sp.DeclaresSurface("dock"))
		if inst := a.barInsts[sc.ID]; inst != nil {
			snap := inst.Snapshot()
			hasPanel = hasPanel || (sc.SBAWindows.Allows("panel") && snap.Panel != nil)
			hasCard = hasCard || (sc.SBAWindows.Allows("home") && (hasPanel || snap.Card != nil))
			hasDesktop = hasDesktop || (sc.SBAWindows.Allows("desktop") && snap.WindowNode("desktop") != nil)
			hasDock = hasDock || (sc.SBAWindows.Allows("dock") && snap.WindowNode("dock") != nil)
		}
	}
	switch surface {
	case "home":
		if !sc.SBAWindows.Allows("home") || !a.supportsCard(sc) || !hasCard {
			return tr("无首页卡片")
		}
	case "menubar":
		if !sc.SBAWindows.Allows("menubar") || !resolved.SupportsTray(caps.OS()) {
			return tr("无菜单栏入口")
		}
	case "desktop":
		if !sc.SBAWindows.Allows("desktop") || !a.supportsDesktopWidget(sc) || !hasDesktop {
			return tr("无桌面视图")
		}
	case "dock":
		if !sc.SBAWindows.Allows("dock") || !resolved.SupportsDock(caps.OS()) || !hasDock {
			return tr("无停靠面板")
		}
	case "panel":
		if !sc.SBAWindows.Allows("panel") || !hasPanel {
			return tr("无应用内面板")
		}
	case "detail":
		if !sc.SBAWindows.Allows("detail") || !a.detailAvailable(sc) {
			return tr("无详情视图")
		}
	default:
		return tr("不支持此视图")
	}
	return ""
}

// These are the user's saved choices, not whether a surface happens to be
// visible right now. Pausing a component does not erase its checked outlets.
func (a *app) componentSurfaceOn(sc store.Script, surface string) bool {
	cfg := a.componentConfig(sc)
	switch surface {
	case "master":
		return cfg.Enabled
	case "home":
		return cfg.Home.Visible
	case "menubar":
		return cfg.MenuBar.Visible
	case "desktop":
		return cfg.Desktop != nil && cfg.Desktop.Visible
	case "dock":
		return cfg.Dock.Slot != "" || len(cfg.Dock.AdditionalSlots) != 0
	}
	return false
}

func (a *app) setComponentSurface(sc store.Script, surface string, on bool) {
	// Re-read by id: a cached row may no longer be installed or have the same
	// capabilities after a community update.
	sc, ok := a.store.Script(sc.ID)
	if !ok || a.componentSurfaceReason(sc, surface) != "" || a.componentSurfaceOn(sc, surface) == on {
		return
	}
	switch surface {
	case "master":
		a.setComponentEnabled(sc, on)
	case "home":
		a.setComponentHome(sc, on)
	case "menubar":
		a.setComponentInMenuBar(sc, on)
	case "desktop":
		w := a.desktopWidgetOf(sc.ID)
		if on && a.componentConfig(sc).Desktop == nil {
			w = a.defaultDesktopWidgetFor(sc)
		}
		w.Enabled = on
		a.setDesktopWidget(sc.ID, w)
	case "dock":
		// Write the stored settings, NOT a capability-filtered live projection.
		// Preserve shortcut, display, mode, menu choice and master. The switch
		// defaults to the left edge until the user chooses a specific slot.
		pl := a.set.Placement(sc.ID, sc.IsBar())
		pl.LeftSidebar, pl.RightSidebar, pl.BottomBar = on, false, false
		a.setBarPlacement(sc.ID, pl)
	default:
		return
	}
	a.bump()
}

// On mobile no system tray exists; changes to .bar snapshots can update
// only the component's own preview. Directory inputs should never remount.
func inComponentDirectoryOrStage(path string) bool {
	return path == "/edit" || strings.HasPrefix(path, "/edit/") ||
		path == "/bar" || strings.HasPrefix(path, "/bar/")
}

// All widths use the same creation actions. Only their presentation changes.
type directoryAction struct{ key, label, icon string }

var directoryActions = []directoryAction{
	{"new-script", "+ 脚本", "file-plus"}, {"new-table", "+ 数据表", "table"},
	{"new-bar", "+ .bar", "panels-top-left"}, {"new-data", "新建纯数据组件", "server"}, {"import", "导入脚本", "download"},
}

func (a *app) runDirectoryAction(key string) {
	switch key {
	case "new-script", "new-table", "new-data":
		switch key {
		case "new-script":
			a.newScript()
		case "new-table":
			a.newTable()
		default:
			a.newDataComponent()
		}
		a.router.Push(componentEditorURL(a.editorID, "source"))
	case "new-bar":
		a.barImportOpen = !a.barImportOpen
		a.barImportErr = ""
		if a.barImportOpen {
			a.panel = ""
		}
	case "import":
		a.barImportOpen = false
		if a.panel == "import" {
			a.panel = ""
		} else {
			a.panel, a.transferText, a.transferErr = "import", "", ""
		}
	}
	a.bump()
}
