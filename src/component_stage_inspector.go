package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func (a *app) stageInspector(sc store.Script, surface string, saved bool) {
	out, _ := stageOutletFor(surface)
	sectionTitle(tr(out.label))
	if why := a.stageSurfaceReason(sc, surface); why != "" {
		hint(why)
		return
	}
	if !saved {
		hint(tr("先保存组件，再设置显示位置。"))
		return
	}
	p := pal()
	read := func() store.BarPlacement { return a.set.Placement(sc.ID, sc.IsBar()) }
	change := func(update func(*store.BarPlacement)) {
		next := read()
		update(&next)
		a.setBarPlacement(sc.ID, next)
		a.bump()
	}
	choice := func(key, title string, labels []string, get func() int, set func(int)) {
		field(title, "", func() {
			a.boundSelect("stage-"+key, labels, func() int { a.trackUI(); return get() }, set).Key("stage-setting:" + key).Label(title)
		})
	}
	check := func(key, title string, get func() bool, set func(bool)) {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall))
			a.boundSwitch("stage-"+key, func() bool { a.trackUI(); return get() }, set).Key("stage-setting:" + key).Label(title)
		})
	}

	switch surface {
	case "home":
		choice("card-size", tr("卡片尺寸"), sizeNames(), func() int { return classOf(a.boxOf(sc.ID)) }, func(i int) { a.setSize(sc.ID, i); a.bump() })
		label(tr("首页视图"))
		for _, view := range a.set.HomeViews {
			if view.All {
				continue
			}
			view := view
			check("view:"+view.ID, homeViewTitle(view), func() bool { return a.componentConfig(sc).Home.Views[view.ID].Position > 0 }, func(on bool) { a.setComponentHomeView(sc, view.ID, on) })
		}
		if view := a.activeHomeView(); view != nil {
			hint(fmt.Sprintf(tr("尺寸预设：%s"), homeViewTitle(*view)))
		}
	case "menubar":
		if !isBuiltinMirror(sc) {
			modes := []string{"panel", "menu", "open"}
			choice("click", tr("点击菜单栏图标"), []string{tr("浮动面板"), tr("下拉菜单"), tr("打开详情")}, func() int {
				mode := read().MenuBarMode
				if mode == "" && !sc.IsBar() {
					_, st := a.stageScriptResult(sc, false)
					mode, _ = a.scriptMenuBarKind(sc, st.res)
				}
				return max(0, slices.Index(modes, mode))
			}, func(i int) { change(func(pl *store.BarPlacement) { pl.MenuBarMode = modes[i] }) })
		}
		field(tr("显示器"), "", func() { a.barDisplaySelect(sc.ID, read) })
		a.barDisplayNote(p)
	case "desktop":
		get := func() store.DesktopWidget { return a.desktopWidgetOf(sc.ID) }
		save := func(edit func(*store.DesktopWidget)) { cfg := get(); edit(&cfg); a.setDesktopWidget(sc.ID, cfg) }
		materials := []string{"paper", "vibrancy", "glass"}
		choice("material", tr("窗口材质"), []string{tr("纸墨"), tr("毛玻璃"), tr("液态玻璃")}, func() int { return max(0, slices.Index(materials, get().Material)) }, func(i int) { save(func(c *store.DesktopWidget) { c.Material = materials[i] }) })
		sizes := [][2]int{{300, 220}, {344, 396}, {460, 300}}
		choice("window-size", tr("窗口尺寸"), []string{tr("自定义"), "300 × 220", "344 × 396", "460 × 300"}, func() int {
			dw, dh := a.desktopWidgetSize(sc.ID, get())
			return slices.Index(sizes, [2]int{dw, dh}) + 1
		}, func(i int) {
			if i > 0 {
				save(func(c *store.DesktopWidget) { c.Width, c.Height = sizes[i-1][0], sizes[i-1][1] })
			}
		})
		check("on-top", tr("置顶显示"), func() bool { return get().AlwaysOnTop }, func(on bool) { save(func(c *store.DesktopWidget) { c.AlwaysOnTop = on }) })
		check("all-workspaces", tr("跨桌面跟随"), func() bool { return get().AllWorkspaces }, func(on bool) { save(func(c *store.DesktopWidget) { c.AllWorkspaces = on }) })
		check("locked", tr("锁定位置"), func() bool { return get().Locked }, func(on bool) { save(func(c *store.DesktopWidget) { c.Locked = on }) })
	case "dock":
		// Existing installations may already use more than one slot. Keep
		// displaying those slots until the user explicitly chooses a new one.
		setSlot := func(idx int) {
			change(func(pl *store.BarPlacement) {
				pl.LeftSidebar = idx == 1
				pl.RightSidebar = idx == 2
				pl.BottomBar = idx == 3
			})
		}
		choice("dock-slot", tr("停靠位置"), []string{tr("不显示"), tr("左侧栏"), tr("右侧栏"), tr("底部侧栏"), tr("多个位置")}, func() int {
			pl := read()
			idx := 0
			for i, on := range []bool{pl.LeftSidebar, pl.RightSidebar, pl.BottomBar} {
				if on {
					if idx != 0 {
						return 4
					}
					idx = i + 1
				}
			}
			return idx
		}, func(i int) {
			if i < 4 {
				setSlot(i)
			}
		})
		check("shortcut", tr("快捷键"), func() bool { return read().Shortcut }, func(on bool) { change(func(pl *store.BarPlacement) { pl.Shortcut = on }) })
		hint(firstNonEmpty(read().ShortcutKey, "Alt+W"))
	case "detail":
		_, mode, layout := a.barDetailInfo(sc)
		if mode == "panel-fallback" {
			hint(tr("该组件未提供自定义详情页，当前显示菜单栏面板的放大视图。"))
		} else if layout != "" {
			label(tr("详情布局"))
			hint(layout)
		}
		a.detailEntryButton("stage-open-full", sc)
	case "panel":
		hint(tr("应用内预览不会在系统菜单栏添加图标。"))
	case "data":
		if d, _, _ := a.scriptDataCap(sc); d != nil {
			hint(fmt.Sprintf(tr("%d 个操作"), len(d.Operations)))
			a.dataDetailButton(sc)
		}
	}
}

func (a *app) stageParameters(sc store.Script, saved bool) {
	sectionTitle(tr("组件参数"))
	if !saved {
		hint(tr("先保存组件，再设置输入参数。"))
		return
	}
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		if err != nil {
			hint(err.Error())
			return
		}
		if len(sp.Inputs) > 0 {
			a.barInputsSection(pal(), sc.ID, sp)
			return
		}
	} else {
		meta, err := a.metaOf(sc)
		if err != nil {
			hint(err.Error())
			return
		}
		if len(meta.Vars) > 0 {
			a.varRow(sc, meta)
		}
		if len(meta.Dims) > 0 {
			ui.Dynamic(func() { a.trackUI(); idx, _ := a.viewOf(sc.ID, meta.Dims); a.dimRow(idx, meta.Dims) })
		}
		if len(meta.Vars)+len(meta.Dims) > 0 {
			return
		}
	}
	hint(tr("此组件没有可配置参数。"))
}

func (a *app) stageAccess(sc store.Script) {
	sectionTitle(tr("数据源与权限"))
	a.specInfoChips(sc)
	var sources, providers, domains []string
	meta, err := a.metaOf(sc)
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		if err == nil {
			for _, src := range sp.Sources {
				sources = append(sources, src.Name)
			}
			for _, provider := range sp.Credentials {
				providers = append(providers, credDisplayName(provider))
			}
			domains = sp.Permissions
		}
	} else if err == nil {
		sources = slices.Sorted(maps.Keys(meta.Sources))
		for _, provider := range meta.Credentials {
			providers = append(providers, credDisplayName(provider))
		}
	}
	// Declaration names only: do not resolve provider records or display
	// secret values (headers, request arguments, user tokens) in the graph.
	if len(sources) > 0 {
		hint(tr("数据源") + " · " + strings.Join(sources, ", "))
	}
	if len(domains) > 0 {
		hint(fmt.Sprintf(tr("声明的联网范围：%d 项"), len(domains)))
	}
	if len(providers) > 0 {
		label(tr("凭据提供器"))
		hint(strings.Join(providers, ", "))
		btn(tr("凭据管理")).OnClick(func() { a.router.Push("/credentials") })
	}
	if len(sources)+len(providers)+len(domains) == 0 && len(a.specOf(sc).Needs) == 0 {
		hint(tr("没有声明额外的数据源或权限。"))
	}
	ui.Dynamic(func() { a.trackUI(); a.specInfoAlerts(sc) })
	a.componentStorageAndCommunityRow(sc)
	if sc.IsBar() {
		ui.Dynamic(func() { a.trackBarComponentUI(sc.ID); _ = a.ensureRev().Get(); a.barDebugSection(pal(), sc.ID) })
	}
}
