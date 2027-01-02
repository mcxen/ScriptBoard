package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

func (a *app) hasStageInspector(sc store.Script, surface string) bool {
	if stageCanShow(surface) || surface == "data" {
		return true
	}
	if surface == "detail" {
		return !isMobile() && a.win != nil
	}
	if surface != "panel" {
		return false
	}
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil && strings.TrimSpace(sp.Material) != "" {
			return true
		}
	}
	return false
}

func (a *app) stageInspector(sc store.Script, surface string, saved, split bool) {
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
				hint(fmt.Sprintf(tr("当前视图：%s"), homeViewTitle(*view)))
				hint(fmt.Sprintf(tr("尺寸预设：%s"), sizePresetLabel(a.cardSize)))
			}
			ui.DynamicOn(func() [2]bool {
				a.trackUI()
				return [2]bool{a.componentConfig(sc).Home.Style != "", a.componentSurfaceOn(sc, "home")}
			}, func(st [2]bool) {
				if !st[0] && !st[1] {
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
					if st[0] {
						btn(tr("重置卡片样式")).OnClick(func() { a.setCardStyle(sc.ID, "") })
					}
					if st[1] {
						btn(tr("在首页查看")).OnClick(func() { a.router.Push("/") })
					}
				})
			})
		case "menubar":
			if !isBuiltinMirror(sc) {
				var modes, labels []string
				for _, m := range []struct{ mode, window, label string }{{"panel", "panel", "浮动面板"}, {"menu", "menuBar", "下拉菜单"}, {"open", "detail", "打开详情"}} {
					if sc.SBAWindows.Allows(m.window) && (m.mode != "open" || a.detailAvailable(sc)) {
						modes = append(modes, m.mode)
						labels = append(labels, tr(m.label))
					}
				}
				if len(modes) > 0 {
					choice("click", tr("点击菜单栏图标"), labels, func() int {
						mode := a.placementFor(sc).MenuBarMode
						if mode == "" && !sc.IsBar() {
							_, st := a.stageScriptResult(sc, false)
							mode, _ = a.scriptMenuBarKind(sc, st.res)
						}
						return max(0, slices.Index(modes, mode))
					}, func(i int) { change(func(pl *store.BarPlacement) { pl.MenuBarMode = modes[i] }) })
				}
			}
			if a.supportsDesktopControl(sc) {
				controls := []string{"", "button", "switch"}
				choice("desktop-control", tr("桌面悬浮入口"), []string{tr("不显示"), tr("按钮"), tr("开关")}, func() int {
					return max(0, slices.Index(controls, read().DesktopControl))
				}, func(index int) { change(func(pl *store.BarPlacement) { pl.DesktopControl = controls[index] }) })
			}
			slot(func() { field(tr("显示器"), "", func() { a.barDisplaySelect(sc.ID, read) }) })
			a.barDisplayNote(p)
			a.stageMenuOrder(sc)
		case "panel":
			if sc.IsBar() {
				if sp, err := a.barSpecOf(sc); err == nil && strings.TrimSpace(sp.Material) != "" {
					hint(fmt.Sprintf(tr("面板材质：%s"), sp.Material))
				}
			}
		case "detail":
			if !isMobile() && a.win != nil {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
					btn(tr("独立窗口打开")).OnClick(func() { a.openDetailWindow(sc.ID) })
				})
			}
		case "desktop":
			get := func() store.DesktopWidget { return a.desktopWidgetOf(sc.ID) }
			save := func(edit func(*store.DesktopWidget)) { cfg := get(); edit(&cfg); a.setDesktopWidget(sc.ID, cfg) }
			materials := []string{"paper", "vibrancy", "glass"}
			dw, dh := a.desktopWidgetSize(sc.ID, get())
			metricInline := func(key, labelText string, value, lo, hi, step float64, update func(*store.DesktopWidget, float64)) {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(110), s.Gap(5)).Children(func() {
					field(labelText, "", func() {
						v := value
						numberInput(&v, lo, hi, step, func() { save(func(cfg *store.DesktopWidget) { update(cfg, v) }) }).Key("stage-setting:" + key).Label(labelText)
					})
				})
			}
			switchRow := func(key, title string, getVal func() bool, setVal func(bool), divider bool) {
				if divider {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 0)).Children(func() {
					ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall), s.Cursor(s.CursorPointer)).OnClick(func() {
						setVal(!getVal())
					})
					a.boundSwitch("stage-"+key, func() bool { a.trackUI(); return getVal() }, setVal).Key("stage-setting:" + key).Label(title)
				})
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Wrap(true)).Children(func() {
					metricInline("window-width", tr("窗口宽度"), float64(dw), 200, 960, 8, func(c *store.DesktopWidget, v float64) { c.Width = int(v) })
					metricInline("window-height", tr("窗口高度"), float64(dh), 110, 840, 8, func(c *store.DesktopWidget, v float64) { c.Height = int(v) })
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Wrap(true)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(120), s.Gap(5)).Children(func() {
						field(tr("窗口材质"), "", func() {
							a.boundSelect("stage-material", []string{tr("纸墨"), tr("毛玻璃"), tr("液态玻璃")}, func() int { a.trackUI(); return max(0, slices.Index(materials, get().Material)) }, func(i int) { save(func(c *store.DesktopWidget) { c.Material = materials[i] }) }).Key("stage-setting:material").Label(tr("窗口材质"))
						})
					})
					metricInline("opacity", tr("不透明度"), get().Opacity, 0.35, 1, 0.05, func(c *store.DesktopWidget, v float64) { c.Opacity = v })
				})
				displays := []string{"", "internal", "external"}
				field(tr("显示器"), "", func() {
					a.boundSelect("stage-desktop-display", []string{tr("主显示器"), tr("内接显示器"), tr("外接显示器")}, func() int { a.trackUI(); return max(0, slices.Index(displays, get().Display)) }, func(i int) { save(func(c *store.DesktopWidget) { c.Display = displays[i] }) }).Key("stage-setting:desktop-display").Label(tr("显示器"))
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					switchRow("on-top", tr("置顶显示"), func() bool { return get().AlwaysOnTop }, func(on bool) { save(func(c *store.DesktopWidget) { c.AlwaysOnTop = on }) }, false)
					switchRow("panel-mode", tr("浮动面板模式"), func() bool { return get().Panel }, func(on bool) { save(func(c *store.DesktopWidget) { c.Panel = on }) }, true)
					switchRow("all-workspaces", tr("跨桌面跟随"), func() bool { return get().AllWorkspaces }, func(on bool) { save(func(c *store.DesktopWidget) { c.AllWorkspaces = on }) }, true)
					switchRow("click-through", tr("鼠标穿透"), func() bool { return get().ClickThrough }, func(on bool) { save(func(c *store.DesktopWidget) { c.ClickThrough = on }) }, true)
					switchRow("locked", tr("锁定位置"), func() bool { return get().Locked }, func(on bool) { save(func(c *store.DesktopWidget) { c.Locked = on }) }, true)
				})
				ui.DynamicOn(func() bool { a.trackUI(); return get().HasXY }, func(hasXY bool) {
					if !hasXY {
						return
					}
					btn(tr("重置窗口位置")).OnClick(func() {
						save(func(c *store.DesktopWidget) { c.HasXY, c.X, c.Y = false, 0, 0 })
					})
				})
			})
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
	if surface == "home" || surface == "menubar" {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(14)).Children(render)
	} else if surface == "desktop" || surface == "panel" || surface == "detail" || !sc.IsTable() {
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

func (a *app) hasStageParameters(sc store.Script) bool {
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		return err == nil && len(sp.Inputs) > 0
	}
	meta, err := a.metaOf(sc)
	return err == nil && len(meta.Vars)+len(meta.Dims) > 0
}

func (a *app) stageParameters(sc store.Script, unsaved bool) {
	sectionTitle(tr("组件参数"))
	if unsaved {
		hint(tr("保存组件后可修改并持久化参数。"))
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
	}
}

func stageKVRow(key, value string) {
	p := pal()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10)).Children(func() {
		ui.Text(key).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Width(84), s.NoShrink(true))
		ui.Text(value).Style(s.FontSize(fsSmall), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.Wrap(true))
	})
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
		stageKVRow(tr("数据源"), strings.Join(sources, ", "))
	}
	if len(domains) > 0 {
		stageKVRow(tr("联网范围"), fmt.Sprintf(tr("%d 项"), len(domains)))
	}
	if len(providers) > 0 {
		stageKVRow(tr("凭据提供器"), strings.Join(providers, ", "))
	}
	// Keep credential management in a stable spot and only expand sessions on demand.
	open := ui.NewSignal(false)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
		btn(tr("凭据管理")).OnClick(func() { a.router.Push("/credentials") })
		if !sc.IsTable() {
			btn(tr("管理会话")).OnClick(func() { open.Set(!open.Peek()) })
		}
	})
	if !sc.IsTable() {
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
		})
	}
	ui.Dynamic(func() { a.trackUI(); a.componentWarnings(sc) })
}

// stageDraftAccess summarizes the previewed draft's declared sources and
// permissions without touching saved configuration or persisted credentials.
func (a *app) stageDraftAccess(sc store.Script) {
	sectionTitle(tr("数据源与权限"))
	a.specInfoChips(sc)
	meta, err := a.metaOf(sc)
	if err == nil {
		sources := slices.Sorted(maps.Keys(meta.Sources))
		if len(sources) > 0 {
			stageKVRow(tr("数据源"), strings.Join(sources, ", "))
		}
		if len(meta.Credentials) > 0 {
			names := make([]string, len(meta.Credentials))
			for i, provider := range meta.Credentials {
				names[i] = credDisplayName(provider)
			}
			stageKVRow(tr("凭据提供器"), strings.Join(names, ", "))
		}
	}
	if d, _, _ := a.scriptDataCap(sc); d != nil && len(d.Operations) > 0 {
		stageKVRow(tr("数据操作"), fmt.Sprintf(tr("%d 项"), len(d.Operations)))
	}
	ui.Dynamic(func() { a.trackUI(); a.componentWarnings(sc) })
}

// stageSBAPackageInfo keeps version/rollback visible while folding adapter and
// storage implementation details behind a collapsed disclosure.
func (a *app) stageSBAPackageInfo(sc store.Script) {
	if sc.SBAPackage == "" {
		return
	}
	p := pal()
	content, ok := a.installedSBAMetadata(sc.SBAPackage)
	openSig := ui.NewSignal(false)
	ui.Column().Key("stage-sba-info:"+sc.ID).Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ver := strings.TrimSpace(sc.CommunityVersion)
		if ok && strings.TrimSpace(content.Manifest.Version) != "" {
			ver = strings.TrimSpace(content.Manifest.Version)
		}
		if ver != "" {
			stageKVRow(tr("当前版本"), "v"+ver)
		}
		if sc.SBAPrevious != "" {
			if prev, okPrev := a.installedSBAMetadata(sc.SBAPrevious); okPrev && prev.Manifest.Version != "" {
				stageKVRow(tr("上一版本"), "v"+prev.Manifest.Version)
			}
		}
		disc := ui.CollapsibleBase(openSig)
		disc.Trigger.Key("stage-sba-details:"+sc.ID).Label(tr("包详情")).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(4, 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)), s.Radius(radControl)).Children(func() {
			ui.Dynamic(func() {
				ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(p.muted), s.Rotate(degForOpen(openSig.Get())))
				ui.Text(tr("包详情")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
			ui.Spacer()
		})
		disc.Panel(func(panel ui.Element) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(5), s.Padding(4, 0, 0, 14)).Children(func() {
				if ok && (content.Definition.Provider.Adapter == "model-js" || content.Definition.Provider.Adapter == "table") {
					stageKVRow(tr("适配器"), content.Definition.Provider.Adapter)
				}
				if sc.SBASQLite || (ok && content.Definition.Storage == sba.SQLiteKV) {
					dbLabel := "SQLite KV"
					if sc.CommunityID != "" {
						if fi, err := os.Stat(a.componentSQLitePath(sc.CommunityID)); err == nil {
							dbLabel = fmt.Sprintf("SQLite (%s)", formatBytes(fi.Size()))
						}
					}
					stageKVRow(tr("本地数据库"), dbLabel)
				}
				var windows []string
				if ok {
					windows = content.Listing().Windows
				} else if sc.SBAWindows != "" {
					windows = strings.Fields(string(sc.SBAWindows))
				}
				var labels []string
				for _, w := range windows {
					if strings.EqualFold(w, "dock") {
						continue
					}
					lbl := w
					if out, found := stageOutletFor(strings.ToLower(w)); found {
						lbl = tr(out.label)
					}
					if ok && content.Definition.Provider.Adapter == "model-js" {
						if bind, hasBind := content.Definition.Windows[w]; hasBind && bind.View != "" {
							lbl += " → " + bind.View
						}
					}
					labels = append(labels, lbl)
				}
				if len(labels) > 0 {
					stageKVRow(tr("支持位置"), strings.Join(labels, ", "))
				}
			})
		})
	})
}

func (a *app) stageManageSection(sc store.Script, compact bool) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
		if compact || isMobile() {
			btn(tr("复制组件")).Key("stage-manage-dup:" + sc.ID).OnClick(func() {
				a.openEditor(sc.ID)
				a.duplicateDraft()
				a.pushToast(tr("已复制"), "", "success", "", nil)
				a.bump()
			})
			if !isMobile() {
				label := tr("导出源码")
				if sba.IsModule(sc.Source) {
					label = componentExportLabel(sc)
				}
				btn(label).Key("stage-manage-exp:" + sc.ID).OnClick(func() {
					a.exportComponent(sc)
				})
			}
		}
		if a.canRestoreBuiltin(sc) {
			btn(tr("还原内置版本")).Key("stage-manage-restore:" + sc.ID).OnClick(func() {
				if a.restoreComponent(sc) {
					a.pushToast(tr("已还原为内置版本"), "", "success", "", nil)
				}
			})
		}
		if a.canDelete(sc) {
			dangerBtn(tr("删除组件")).Key("stage-manage-delete:" + sc.ID).OnClick(func() {
				a.askDelete(sc)
			})
		}
	})
	if a.originOf(sc) == store.OriginPlugin {
		hint(tr("本地插件请在插件文件夹中移除。"))
	}
}
