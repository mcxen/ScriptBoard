package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

// This file holds the actions every component — .bar or script — shares, so
// that each of them has one behaviour and one wording no matter which page the
// user reaches it from: deleting it, exporting its source, and putting it in
// the system menu bar.

// componentInMenuBar reports whether a component shows an icon in the system
// menu bar. A .bar component keeps that in its placement (it also needs to be
// enabled); a script keeps it in the menu bar list. Callers use this instead of
// reading the two stores themselves, so every switch agrees with every other.
func (a *app) componentInMenuBar(sc store.Script) bool {
	pl := a.set.Placement(sc.ID, sc.IsBar())
	return pl.Enabled && pl.MenuBar && !isMobile() && a.supported(sc)
}

// setComponentInMenuBar puts a component in the menu bar or takes it out, and
// keeps the choice. Turning it on for a stopped .bar component also starts it,
// so that the switch the user just flipped actually shows something.
func (a *app) setComponentInMenuBar(sc store.Script, on bool) {
	if on && (isMobile() || !a.supported(sc)) {
		return
	}
	if sc.IsBar() {
		pl := a.barPlacement(sc.ID)
		if pl.MenuBar == on && (!on || pl.Enabled) {
			return
		}
		pl.MenuBar = on
		if on {
			pl.Enabled = true
		}
		a.setBarPlacement(sc.ID, pl)
		a.bump()
		return
	}
	a.setMenuBarOn(sc.ID, on)
	a.bump()
}

// componentStatus names, in one line, where a component shows. The rail's dot
// and the menu manager use it so that "is it on, and where" is readable without
// opening the component.
func (a *app) componentStatus(sc store.Script) (label string, live bool) {
	if decl, _, isDataOnly := a.scriptDataCap(sc); isDataOnly && decl != nil {
		compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
		opName := a.activeFabricOp(sc, decl)
		if _, m, ok := a.findAdapterMount(compID, opName); ok && m.Enabled {
			return tr("已桥接暴露"), true
		}
		return tr("纯数据组件"), a.store.Settings().Fabric.Enabled
	}
	pl := a.placementFor(sc)
	var places []string
	if sc.IsBar() && !pl.Enabled {
		return tr("已停用"), false
	}
	if sc.Home && a.supportsCard(sc) {
		places = append(places, tr("总览"))
	}
	for _, view := range a.set.HomeViews {
		if !view.All && slices.Contains(view.Scripts, sc.ID) && a.supportsCard(sc) {
			places = append(places, homeViewTitle(view))
		}
	}
	if pl.MenuBar {
		places = append(places, tr("菜单栏"))
	}
	if pl.LeftSidebar {
		places = append(places, tr("左侧栏"))
	}
	if pl.RightSidebar {
		places = append(places, tr("右侧栏"))
	}
	if pl.BottomBar {
		places = append(places, tr("底部侧栏"))
	}
	if pl.Shortcut {
		places = append(places, tr("快捷键"))
	}
	if a.isDesktopWidgetEnabled(sc.ID) {
		places = append(places, tr("桌面悬浮窗"))
	}
	if len(places) == 0 {
		return tr("未设置显示位置"), false
	}
	return strings.Join(places, " · "), true
}

// menuBarSwitch is the menu bar switch of a header, with its name in front of
// it: a bare switch does not say what it switches, and the same switch meant
// different things for a .bar component and for a script.
func (a *app) menuBarSwitch(on *bool, sc store.Script, key string, onChange func()) {
	if isMobile() || !a.supported(sc) {
		return
	}
	p := pal()
	ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
		ui.Text(tr("菜单栏")).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.NoShrink(true), s.NoWrap(true))
		sw(on, func() {
			a.setComponentInMenuBar(sc, *on)
			if onChange != nil {
				onChange()
			}
		})
	})
}

// componentMoreItems is the "more" menu a component shares across the menu
// manager, the card and the editor: edit, home, menu bar, export, delete. One
// builder keeps the wording and the order the same everywhere, so a user who
// learnt it on one page finds it on the next.
func (a *app) componentMoreItems(p palette, sc store.Script, close func()) {
	_, _, isDataOnly := a.scriptDataCap(sc)
	a.dataDetailMenuItem(sc, close)
	paperMenuRow("pencil-line", nil, tr("在组件管理中编辑"), false, false).OnClick(func() {
		close()
		a.router.Push("/edit/" + sc.ID)
		a.bump()
	})
	if !isDataOnly {
		if hasDetail, mode, _ := a.barDetailInfo(sc); mode == "custom" && hasDetail {
			paperMenuRow("", lucideExternalLink(), tr("打开详情页"), false, false).OnClick(func() {
				close()
				a.router.Push("/full/" + sc.ID)
				a.bump()
			})
		} else if mode == "panel-fallback" {
			paperMenuRow("", lucideExternalLink(), tr("放大显示面板"), false, false).OnClick(func() {
				close()
				a.router.Push("/full/" + sc.ID)
				a.bump()
			})
		}
	}
	if a.supportsCard(sc) {
		homeLbl := tr("显示在总览")
		if sc.Home {
			homeLbl = tr("从总览移除")
		}
		paperMenuRow("layout-grid", nil, homeLbl, false, false).OnClick(func() {
			close()
			a.toggleScriptHome(sc)
			a.bump()
		})
	}

	if !isDataOnly && !isMobile() && a.supported(sc) {
		inBar := a.componentInMenuBar(sc)
		barLbl := tr("在菜单栏显示")
		if inBar {
			barLbl = tr("从菜单栏移除")
		}
		paperMenuRow("", barMenuBarSVG, barLbl, false, false).OnClick(func() {
			close()
			a.setComponentInMenuBar(sc, !inBar)
			a.bump()
		})
	}

	a.widgetShareMenuItem(sc.CommunityID, close)
	exportLbl := tr("导出脚本")
	if sc.IsBar() {
		exportLbl = tr("导出 .bar 源码")
	}
	paperMenuRow("download", nil, exportLbl, false, false).OnClick(func() {
		close()
		a.exportComponent(sc)
	})

	if a.canDelete(sc) {
		paperMenuDivider(p)
		paperMenuRow("trash-2", nil, tr("删除组件"), false, true).OnClick(func() {
			close()
			a.askDelete(sc)
		})
	}
}

// deleteComponent removes a component and everything the app still remembers
// about it. Every delete entry point goes through here: a .bar component also
// takes its data folder, trays and flyouts with it, and a script leaves the
// menu bar, the home views and the cached runs.
func (a *app) deleteComponent(id string) error {
	sc, ok := a.store.Script(id)
	if !ok {
		return fmt.Errorf("%s", tr("找不到组件"))
	}
	if !a.canDelete(sc) {
		return fmt.Errorf("%s", tr("内置组件不能删除，可以还原它"))
	}
	if sc.IsBar() {
		if err := a.deleteBarComponent(id); err != nil {
			return err
		}
	} else {
		if err := a.store.DeleteScript(id); err != nil {
			return err
		}
		a.cleanupDeletedScript(id)
	}
	a.bump()
	// Both trays and cards are rewritten, so neither keeps a ghost icon.
	a.syncMenuBar()
	a.bumpBar()
	return nil
}

// askDelete opens the confirmation for a component. A destructive action gets
// the same dialog wherever it is started from, instead of a second click on a
// toolbar button that is easy to miss.
func (a *app) askDelete(sc store.Script) {
	a.deleteConfirmID = sc.ID
	a.barMoreOpen = false
	a.deleteOpen = true
	a.bump()
}

// confirmDeleteComponent runs the delete the dialog asked about.
func (a *app) confirmDeleteComponent() {
	id := a.deleteConfirmID
	a.deleteConfirmID = ""
	a.deleteOpen = false
	sc, ok := a.store.Script(id)
	if !ok {
		a.bump()
		return
	}
	if err := a.deleteComponent(id); err != nil {
		a.pushToast(tr("删除失败：")+err.Error(), "", "error", "", nil)
		a.bump()
		return
	}
	a.afterComponentDeleted(sc)
	a.pushToast(tr("已删除"), "", "success", "", nil)
	a.bump()
}

// afterComponentDeleted leaves any page that was showing the component, and
// forgets it in the editor.
func (a *app) afterComponentDeleted(sc store.Script) {
	if a.draft.ID == sc.ID {
		a.draft = store.Script{}
		a.editorBase = store.Script{}
		a.closeBarDraftInst()
		a.editorID = ""
		a.editorRouteID = ""
		a.editorLastRoute = ""
		a.status = ""
	}
	if a.barSelectedID == sc.ID {
		a.barSelectedID = ""
		if list := a.menuManageScripts(); len(list) > 0 {
			a.barSelectedID = list[0].ID
		}
	}
	path := a.router.Path()
	switch {
	case strings.HasPrefix(path, "/edit/"+sc.ID):
		a.router.Replace("/edit")
	case strings.HasPrefix(path, "/bar/"+sc.ID):
		a.router.Replace("/bar")
	case strings.HasPrefix(path, "/full/"+sc.ID):
		a.router.Replace("/")
	}
}

// componentDeleteDialog draws the confirmation of a delete: what goes away,
// and the two buttons. It lives at window scope so it covers whatever page the
// delete was started from.
func (a *app) componentDeleteDialog(compact bool) {
	if a.deleteConfirmID == "" {
		a.deleteOpen = false
		return
	}
	sc, ok := a.store.Script(a.deleteConfirmID)
	if !ok {
		a.deleteConfirmID = ""
		a.deleteOpen = false
		return
	}
	p := pal()
	name := a.scriptDisplayName(sc)
	open := a.deleteOpen
	paperModal(&open, func() {
		a.deleteConfirmID = ""
		a.deleteOpen = false
		a.bump()
	}, 420, 0, tr("删除组件"), compact, func(panel ui.Element) {
		panel.Style(s.Gap(14), s.Padding(20, 22)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Icon(icon("trash-2")).Style(s.FontSize(18), s.TextColor(p.up), s.NoShrink(true))
				ui.Text(fmt.Sprintf(tr("确定删除「%s」？"), name)).
					Style(s.FontSize(fsBody), s.FontWeight(600), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			})
			ui.Text(tr("删除组件后，它的菜单栏图标、侧栏位置、首页卡片与本地数据会一并移除，无法恢复。")).
				Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true), s.LineHeight(1.5))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(func() {
				btn(tr("取消")).OnClick(func() {
					a.deleteConfirmID = ""
					a.deleteOpen = false
					a.bump()
				})
				dangerBtn(tr("确认删除")).OnClick(func() {
					a.confirmDeleteComponent()
				})
			})
		})
	})
}

// exportComponent writes a component's source to a file the user picks. It is
// the real export: the import box is for importing, and piling the source into
// it made "导出" look broken.
func (a *app) exportComponent(sc store.Script) {
	text := exportScript(sc)
	ext := "js"
	filterName := "JavaScript"
	if sc.IsBar() {
		ext, filterName = "bar", "Bar Component"
	}
	name := strings.TrimSpace(a.scriptDisplayName(sc))
	if name == "" {
		name = sc.ID
	}
	name = strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(name) + "." + ext
	if a.win == nil {
		// No file dialog without a window: hand over the text instead.
		copyText(text)
		a.status = tr("已复制到剪贴板")
		return
	}
	a.background(func() (string, error) {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出组件源码"),
			DefaultPath: filepath.Join(os.Getenv("HOME"), name),
			Filters:     []mygo.FileFilter{{Name: filterName, Extensions: []string{ext}}},
		})
		if err != nil || path == "" {
			return "", err
		}
		return path, os.WriteFile(path, []byte(text), 0o644)
	}, func(path string, err error) {
		switch {
		case err != nil:
			a.status = trErr(err)
			a.pushToast(tr("导出失败：")+err.Error(), "", "error", "", nil)
		case path != "":
			a.status = tr("已导出到 ") + path
			a.pushToast(tr("已导出到 ")+path, "", "success", "", nil)
		}
		a.bump()
	})
}
