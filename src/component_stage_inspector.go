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

func (a *app) stageInspector(sc store.Script, surface string, saved, split bool) {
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
	slot := func(render func()) {
		col := ui.Column().Style(s.Width(s.Fill), s.Gap(5))
		if !split {
			col.Style(s.MaxWidth(214))
		}
		col.Children(render)
	}
	choice := func(key, title string, labels []string, get func() int, set func(int)) {
		slot(func() {
			field(title, "", func() {
				a.boundSelect("stage-"+key, labels, func() int { a.trackUI(); return get() }, set).Key("stage-setting:" + key).Label(title)
			})
		})
	}
	check := func(key, title string, get func() bool, set func(bool)) {
		slot(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall))
				a.boundSwitch("stage-"+key, func() bool { a.trackUI(); return get() }, set).Key("stage-setting:" + key).Label(title)
			})
		})
	}

	render := func() {
		switch surface {
		case "home":
			choice("card-size", tr("卡片尺寸"), sizeNames(), func() int { return classOf(a.boxOf(sc.ID)) }, func(i int) { a.setSize(sc.ID, i); a.bump() })
			custom := false
			for _, v := range a.set.HomeViews {
				if !v.All {
					custom = true
				}
			}
			if custom {
				label(tr("首页视图"))
			}
			for _, view := range a.set.HomeViews {
				if view.All {
					continue
				}
				view := view
				check("view:"+view.ID, homeViewTitle(view), func() bool { return a.componentConfig(sc).Home.Views[view.ID].Position > 0 }, func(on bool) { a.setComponentHomeView(sc, view.ID, on) })
			}
			if view := a.activeHomeView(); view != nil {
				hint(homeViewTitle(*view) + " · " + fmt.Sprintf(tr("尺寸预设：%s"), sizePresetLabel(a.cardSize)))
			}
		case "menubar":
			if !isBuiltinMirror(sc) {
				var modes, labels []string
				for _, m := range []struct{ mode, window, label string }{{"panel", "panel", "浮动面板"}, {"menu", "menuBar", "下拉菜单"}, {"open", "detail", "打开详情"}} {
					if sc.SBAWindows.Allows(m.window) {
						modes = append(modes, m.mode)
						labels = append(labels, tr(m.label))
					}
				}
				choice("click", tr("点击菜单栏图标"), labels, func() int {
					mode := a.placementFor(sc).MenuBarMode
					if mode == "" && !sc.IsBar() {
						_, st := a.stageScriptResult(sc, false)
						mode, _ = a.scriptMenuBarKind(sc, st.res)
					}
					return max(0, slices.Index(modes, mode))
				}, func(i int) { change(func(pl *store.BarPlacement) { pl.MenuBarMode = modes[i] }) })
			}
			slot(func() { field(tr("显示器"), "", func() { a.barDisplaySelect(sc.ID, read) }) })
			a.barDisplayNote(p)
			a.stageMenuOrder(sc)
		case "desktop":
			get := func() store.DesktopWidget { return a.desktopWidgetOf(sc.ID) }
			save := func(edit func(*store.DesktopWidget)) { cfg := get(); edit(&cfg); a.setDesktopWidget(sc.ID, cfg) }
			materials := []string{"paper", "vibrancy", "glass"}
			choice("material", tr("窗口材质"), []string{tr("纸墨"), tr("毛玻璃"), tr("液态玻璃")}, func() int { return max(0, slices.Index(materials, get().Material)) }, func(i int) { save(func(c *store.DesktopWidget) { c.Material = materials[i] }) })
			dw, dh := a.desktopWidgetSize(sc.ID, get())
			metric := func(key, labelText string, value, lo, hi, step float64, update func(*store.DesktopWidget, float64)) {
				slot(func() {
					field(labelText, "", func() {
						v := value
						numberInput(&v, lo, hi, step, func() { save(func(cfg *store.DesktopWidget) { update(cfg, v) }) }).Key("stage-setting:" + key).Label(labelText)
					})
				})
			}
			metric("window-width", tr("窗口宽度"), float64(dw), 200, 960, 8, func(c *store.DesktopWidget, v float64) { c.Width = int(v) })
			metric("window-height", tr("窗口高度"), float64(dh), 110, 840, 8, func(c *store.DesktopWidget, v float64) { c.Height = int(v) })
			metric("opacity", tr("不透明度"), get().Opacity, 0.35, 1, 0.05, func(c *store.DesktopWidget, v float64) { c.Opacity = v })
			displays := []string{"", "internal", "external"}
			choice("desktop-display", tr("显示器"), []string{tr("主显示器"), tr("内接显示器"), tr("外接显示器")}, func() int { return max(0, slices.Index(displays, get().Display)) }, func(i int) { save(func(c *store.DesktopWidget) { c.Display = displays[i] }) })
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
			slotIndex := func() int {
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
			}
			ui.DynamicOn(func() bool { a.trackUI(); return slotIndex() == 4 }, func(multiple bool) {
				labels := []string{tr("不显示"), tr("左侧栏"), tr("右侧栏"), tr("底部侧栏")}
				if multiple {
					labels = append(labels, tr("多个位置"))
				}
				choice("dock-slot", tr("停靠位置"), labels, slotIndex, func(i int) {
					if i < 4 {
						setSlot(i)
					}
				})
			})
			if sc.SBAWindows.Allows("panel") {
				check("shortcut", tr("快捷键"), func() bool { return read().Shortcut }, func(on bool) { change(func(pl *store.BarPlacement) { pl.Shortcut = on }) })
				hint(firstNonEmpty(read().ShortcutKey, "Alt+W"))
			}
		case "detail":
			_, mode, layout := a.barDetailInfo(sc)
			if mode == "panel-fallback" {
				hint(tr("该组件未提供自定义详情页，当前显示菜单栏面板的放大视图。"))
			} else if layout != "" {
				label(tr("详情布局"))
				switch layout {
				case "split":
					layout = tr("左右分栏")
				case "centered":
					layout = tr("居中显示")
				case "full":
					layout = tr("铺满窗口")
				}
				hint(layout)
			}
			a.detailEntryButton("stage-open-full", sc)
		case "panel":
			hint(tr("应用内预览不会在系统菜单栏添加图标。"))
		case "data":
			if d, _, _ := a.scriptDataCap(sc); d != nil {
				hint(fmt.Sprintf(tr("%d 个操作"), len(d.Operations)))
				a.dataDetailButton(sc)
				ui.Dynamic(func() {
					a.trackUI()
					id := firstNonEmpty(strings.TrimSpace(d.ID), sc.ID)
					op := a.activeFabricOp(sc, d)
					_, mount, ok := a.findAdapterMount(id, op)
					label(tr("数据暴露"))
					if ok && mount.Enabled {
						hint(tr("已桥接暴露"))
					} else {
						hint(tr("未启用"))
					}
					btn(tr("数据工厂设置")).OnClick(a.openFabricSettings)
					a.fabricRecentTraces(p, id)
				})
			}
		}
	}
	if surface == "home" || surface == "menubar" || surface == "desktop" || surface == "dock" {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(14)).Children(render)
	} else if !sc.IsTable() {
		render()
	}
}

// Order is shared by native BAR and JS entries. Keep it editable in the
// menu bar inspector even while the component is paused.
func (a *app) stageMenuOrder(sc store.Script) {
	ui.DynamicOn(func() [2]int {
		a.trackUI()
		all := a.orderedMenuComponents()
		index := slices.IndexFunc(all, func(c store.Script) bool { return c.ID == sc.ID })
		return [2]int{index, len(all)}
	}, func(order [2]int) {
		i, n := order[0], order[1]
		if i < 0 || n < 2 {
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			label(tr("菜单栏顺序"))
			ui.Spacer()
			ui.Textf("%d / %d", i+1, n).Style(s.FontSize(fsSmall), s.FontFeatures("tnum"), s.TextColor(pal().muted))
			name := a.scriptDisplayName(sc)
			actionIcon(icon("chevron-up"), fmt.Sprintf(tr("上移菜单项：%s"), name), false).Disabled(i == 0).OnClick(func() { a.moveMenuComponent(sc.ID, -1) })
			actionIcon(icon("chevron-down"), fmt.Sprintf(tr("下移菜单项：%s"), name), false).Disabled(i == n-1).OnClick(func() { a.moveMenuComponent(sc.ID, 1) })
		})
	})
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
	// The legacy component-specific management panel is opened only by an
	// explicit user action. Merely mounting the graph does not read sessions.
	if !sc.IsTable() {
		open := ui.NewSignal(false)
		btn(tr("管理此组件的会话")).OnClick(func() { open.Set(!open.Peek()) })
		ui.Show(open.Get, func() {
			if sc.IsBar() {
				if sp, e := a.barSpecOf(sc); e == nil {
					if len(sp.Credentials) > 0 {
						a.barCredentialsSection(pal(), sc.ID, sp)
					}
					target, needed := barCookieTarget(sp)
					a.componentCookiesSection(pal(), sc.ID, target, needed)
				}
			} else if err == nil {
				target, needed := scriptCookieTarget(meta)
				a.componentCookiesSection(pal(), sc.ID, target, needed)
			}
			btn(tr("凭据管理")).OnClick(func() { a.router.Push("/credentials") })
		})
	}
	if len(sources)+len(providers)+len(domains) == 0 && len(a.specOf(sc).Needs) == 0 {
		hint(tr("没有声明额外的数据源或权限。"))
	}
	ui.Dynamic(func() { a.trackUI(); a.componentWarnings(sc) })
	a.componentStorageAndCommunityRow(sc)
	if sc.IsBar() {
		ui.Dynamic(func() { a.trackBarComponentUI(sc.ID); _ = a.ensureRev().Get(); a.barDebugSection(pal(), sc.ID) })
	} else {
		ui.Dynamic(func() {
			a.trackUI()
			_, st := a.stageScriptResult(sc, false)
			a.scriptDebugSection(pal(), sc, st)
		})
	}
}
