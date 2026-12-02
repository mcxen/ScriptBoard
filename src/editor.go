package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// draftDirty reports whether a.draft differs from the saved script in store.
func (a *app) draftDirty() bool {
	if a.draft.ID == "" || isPluginScript(a.draft.ID) {
		return false
	}
	saved, ok := a.store.Script(a.draft.ID)
	if !ok {
		return true
	}
	return saved.Name != a.draft.Name || saved.Source != a.draft.Source || saved.Home != a.draft.Home
}

// openEditor selects script id in the detail editor. It does nothing when id is
// already selected, so the view may call it every frame.
func (a *app) openEditor(id string) {
	if id == "" || id == a.editorID {
		return
	}
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	a.editorID = id
	a.draft = sc
	a.status = ""
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = false
	a.visual.tab = 0
	a.visual.previewSize = 0
	a.visual.layoutOpen = false
	a.visual.advOpen = false
	a.barDetailTab = 0
	a.editorMoreOpen = false
	a.barCookieOpen = false
	a.barCookieURL = ""
	a.barCookieInput = ""
	a.barCookieNote = ""
	a.confirmDelete = ""
	a.loadBound(&a.draft)
	a.afterOpenTable()
}

// newScript starts a new script in the editor. It is stored on Save.
func (a *app) newScript() {
	id := fmt.Sprintf("script-%d", a.now().UnixNano())
	a.editorID = id
	a.editorRouteID = id
	a.draft = store.Script{ID: id, Name: tr("新脚本"), Source: engine.DefaultSourceFor(curLang()), Origin: store.OriginUser}
	a.status = tr("未保存")
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = true
	a.visual.tab = 0
	a.visual.previewSize = 0
	a.visual.layoutOpen = false
	a.visual.advOpen = false
	a.barDetailTab = 0
	a.editMode = 0
	a.afterOpenTable()
}

// duplicateDraft saves a copy of the draft as a new script, on the home page,
// and opens it: a copy of the weather with another place is one edit away.
func (a *app) duplicateDraft() {
	sc := store.Script{
		ID:     fmt.Sprintf("script-%d", a.now().UnixNano()),
		Name:   a.draft.Name + " " + tr("副本"),
		Source: a.draft.Source,
		Home:   true,
		// A copy is the user's own, whatever it was copied from.
		Origin: store.OriginUser,
		Kind:   a.draft.Kind,
		Table:  a.draft.Table.Clone(),
	}
	if err := a.store.SaveScript(sc); err != nil {
		a.status = tr("复制失败：") + err.Error()
		return
	}
	a.editorID = sc.ID
	a.editorRouteID = sc.ID
	a.draft = sc
	a.afterOpenTable()
	a.invalidate(sc.ID)
	a.status = tr("已复制，可以修改后保存")
	if strings.HasPrefix(a.router.Path(), "/edit/") {
		a.router.Replace("/edit/" + sc.ID)
	}
}

// saveDraft stores the draft and drops the cards' runs of it. A plugin's
// script is changed in its folder, or with the MCP tools, not here.
func (a *app) saveDraft() {
	if isPluginScript(a.draft.ID) {
		a.status = tr("插件的脚本请在插件文件夹里修改，或用 MCP 工具修改")
		return
	}
	if a.draft.IsBar() {
		if _, err := bar.Parse(a.draft.Source); err != nil {
			a.status = tr("保存失败：") + err.Error()
			return
		}
		if inst, ok := a.barInsts[a.draft.ID]; ok {
			inst.Close()
			delete(a.barInsts, a.draft.ID)
		}
	}
	if err := a.store.SaveScript(a.draft); err != nil {
		a.status = tr("保存失败：") + err.Error()
		return
	}
	a.invalidate(a.draft.ID)
	a.invalidate(draftKey)
	if a.draft.IsBar() {
		a.syncBarMenuBar()
	}
	a.status = tr("已保存")
}

// recordMetric stores a value typed in by hand under metric, now, and drops
// every run so that cards show it. Weight is typed in the unit of the
// settings and stored in kg.
func (a *app) recordMetric(metric string, v float64) error {
	if metric == "weight" && a.store.Settings().WeightUnit == "斤" {
		v /= 2
	}
	if err := a.store.Append(metric, engine.Point{T: a.now().UnixMilli(), V: v}); err != nil {
		return err
	}
	a.invalidateMetric(metric)
	return nil
}

// shownValue converts a stored value of metric key to the unit the editor
// shows it in.
func (a *app) shownValue(key string, v float64) float64 {
	if key == "weight" && a.store.Settings().WeightUnit == "斤" {
		return v * 2
	}
	return v
}

type scriptGroup struct {
	key     string
	label   string
	scripts []store.Script
}

func catOpenPtr(m *map[string]*bool, key string, def bool) *bool {
	if *m == nil {
		*m = map[string]*bool{}
	}
	if p, ok := (*m)[key]; ok {
		return p
	}
	v := def
	(*m)[key] = &v
	return &v
}

func (a *app) scriptCategoryKey(sc store.Script) string {
	if a.originOf(sc) != store.OriginBuiltin {
		return "custom"
	}
	if sc.IsTable() {
		return "tables"
	}
	var declared string
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil {
			declared = sp.Category
		}
	} else if meta, err := a.metaOf(sc); err == nil {
		declared = meta.Category
	}
	switch strings.ToLower(strings.TrimSpace(declared)) {
	case "finance":
		return "finance"
	case "network", "system", "monitor", "dev", "developer":
		return "network"
	case "life", "weather", "productivity":
		return "life"
	}
	switch sc.ID {
	case "fx", "gold-kv", "goldk", "hs300", "btc":
		return "finance"
	case "ip-dashboard", "sb-ping":
		return "network"
	default:
		return "life"
	}
}

func (a *app) categorizeScripts(list []store.Script) []scriptGroup {
	defs := []struct{ key, label string }{
		{"custom", "自定义与插件"},
		{"finance", "金融行情"},
		{"life", "生活与天气"},
		{"network", "网络与监控"},
		{"tables", "数据表"},
	}
	buckets := make(map[string][]store.Script, len(defs))
	for _, sc := range list {
		k := a.scriptCategoryKey(sc)
		buckets[k] = append(buckets[k], sc)
	}
	var out []scriptGroup
	for _, d := range defs {
		if len(buckets[d.key]) > 0 {
			out = append(out, scriptGroup{key: d.key, label: d.label, scripts: buckets[d.key]})
		}
	}
	return out
}

func (a *app) filteredComponents() []store.Script {
	allScripts := a.store.Scripts()
	q := strings.ToLower(strings.TrimSpace(a.editorSearch))
	filtered := make([]store.Script, 0, len(allScripts))
	for _, sc := range allScripts {
		switch a.editorKind {
		case 1:
			if sc.IsTable() || sc.IsBar() {
				continue
			}
		case 2:
			if !sc.IsTable() {
				continue
			}
		case 3:
			if !sc.IsBar() {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(sc.Name + " " + tr(sc.Name) + " " + sc.ID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, sc)
	}
	return filtered
}

// componentListPage is /edit: a dedicated multi-row, multi-section directory of
// every script, data table, and .bar widget. Clicking any item opens its
// dedicated detail settings screen (/edit/{id}).
func (a *app) componentListPage(c *ui.Context, compact bool) {
	if compact {
		a.phoneList(c)
		return
	}
	p := pal(c)
	filtered := a.filteredComponents()
	groups := a.categorizeScripts(filtered)

	openNewScript := func() {
		a.newScript()
		a.router.Push("/edit/" + a.editorID)
	}
	openNewTable := func() {
		a.newTable()
		a.router.Push("/edit/" + a.editorID)
	}

	pageFull(c, false, func() {
		header(c, tr("组件管理"), fmt.Sprintf(tr("共 %d 个组件"), len(filtered))+" · "+tr("点击任意组件打开详情设置"), func() {
			if btn(c, tr("+ 脚本")).Clicked() {
				openNewScript()
			}
			if btn(c, tr("+ 数据表")).Clicked() {
				openNewTable()
			}
			if btn(c, "+ .bar").Clicked() {
				if a.win != nil {
					a.openBarFileDialog()
				} else {
					a.panel, a.transferText, a.transferErr = "import", "", ""
				}
			}
			if btn(c, tr("导入脚本")).Clicked() {
				if a.panel == "import" {
					a.panel = ""
				} else {
					a.panel, a.transferText, a.transferErr = "import", "", ""
				}
			}
		})

		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
			textInput(c, &a.editorSearch, tr("搜索组件…")).Width(280)
			ui.Spacer(c)
			choose(c, &a.editorKind, tr("全部"), tr("脚本"), tr("数据表"), ".bar")
		})

		a.transferPanel(c)

		if len(groups) == 0 {
			card(c).Children(func() {
				empty(c, "search", tr("没有匹配的组件"), tr("点击任意组件打开详情设置"))
			})
			return
		}

		avail := a.width - a.sidebarW() - padPage*2
		cols := 3
		if avail < 960 {
			cols = 2
		}
		if avail < 600 {
			cols = 1
		}

		ui.Column(c).FillWidth().Gap(14).Children(func() {
			for _, g := range groups {
				g := g
				openPtr := catOpenPtr(&a.editorCatOpen, g.key, true)
				if strings.TrimSpace(a.editorSearch) != "" {
					always := true
					openPtr = &always
				}
				disc := ui.CollapsibleBase(c.Key("ecat:"+g.key), openPtr)
				hdr := disc.Trigger.
					FillWidth().
					Padding(5, 8).
					Radius(radControl).
					BorderWidth(0, 0, 1, 0).
					BorderColor(p.hairline).
					AlignItems(ui.Center).
					Gap(8).
					Cursor(ui.CursorPointer)
				if hdr.Hovered() {
					hdr = hdr.Background(p.hover)
				}
				hdr.Children(func() {
					ui.Icon(c, icon("chevron-right")).FontSize(12).TextColor(p.muted).Rotate(90 * disc.Progress())
					ui.Text(c, tr(g.label)).FontSize(fsSmall).FontWeight(650).TextColor(p.text)
					ui.Text(c, fmt.Sprintf("%d", len(g.scripts))).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.faint)
					ui.Spacer(c)
				})
				disc.Panel(func() {
					ui.Column(c).FillWidth().Gap(8).Padding(8, 0, 0, 0).Children(func() {
						for i := 0; i < len(g.scripts); i += cols {
							i := i
							ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Stretch).Children(func() {
								for j := 0; j < cols; j++ {
									if i+j < len(g.scripts) {
										a.componentGridCard(c, p, g.scripts[i+j])
									} else {
										ui.Box(c).Grow(1).MinWidth(0)
									}
								}
							})
						}
					})
				})
			}
		})
	})
}

func (a *app) componentGridCard(c *ui.Context, p palette, sc store.Script) {
	meta, _ := a.metaOf(sc)
	iconName := meta.Icon
	if iconName == "" {
		iconName = "puzzle"
	}
	desc := strings.TrimSpace(meta.Description)
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil {
			iconName = barIconName(sp.Icon)
			if desc == "" {
				desc = strings.TrimSpace(sp.Description)
			}
		}
	}
	sub := desc
	if sub == "" {
		sub = a.scriptNote(sc)
	}

	b := ui.ButtonBase(c.Key("ecard:"+sc.ID)).
		Grow(1).
		MinWidth(0).
		Padding(12, 14).
		Radius(radCard - 2).
		Background(p.card).
		BorderWidth(1).
		BorderColor(p.hairline).
		AlignItems(ui.Stretch).
		Cursor(ui.CursorPointer)
	if b.Hovered() {
		b = b.Background(p.hover).BorderColor(p.border)
	}
	if b.Clicked() {
		a.openEditor(sc.ID)
		a.editorRouteID = sc.ID
		a.router.Push("/edit/" + sc.ID)
	}
	el := b.Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Icon(c, icon(iconName)).FontSize(16).TextColor(p.accent).Shrink(0)
				title := ui.Text(c, tr(sc.Name)).FontSize(fsBody).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				if !a.supported(sc) {
					title.TextColor(p.warn)
				}
				ui.Icon(c, icon("chevron-right")).FontSize(14).TextColor(p.faint).Shrink(0)
			})
			ui.Text(c, sub).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
				ui.Text(c, a.scriptNote(sc)).FontSize(fsTiny).TextColor(p.faint).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				if sc.Home {
					chip(c, tr("首页"), p.down, p.down.Alpha(0.11))
				}
				if sc.IsBar() {
					chip(c, ".bar", p.accent, p.accentSoft)
					pl := a.barPlacement(sc.ID)
					if pl.Enabled && pl.MenuBar {
						chip(c, tr("菜单栏"), p.accent, p.accentSoft)
					}
				} else if meta.Menubar {
					fg, bg := p.muted, p.chip
					if a.menuBarOn(sc.ID) {
						fg, bg = p.accent, p.accentSoft
					}
					chip(c, tr("菜单栏"), fg, bg)
				} else if sc.IsTable() {
					chip(c, tr("数据表"), p.muted, p.chip)
				}
			})
		})
	})
	a.editorCardContextMenu(c, sc, meta, el)
}

func (a *app) editorCardContextMenu(c *ui.Context, sc store.Script, meta engine.Meta, el ui.Element) {
	p := pal(c)
	open := a.cardMenuOpen("edit:" + sc.ID)
	item := func(label string, checked bool) bool {
		if isMac() {
			return btn(c, label).Clicked()
		}
		return popoverMenuRow(c, label, checked, false).Clicked()
	}
	ui.ContextMenuBase(c, el, open).Popup(func(panel ui.Element) {
		pop := panel.MinWidth(176).Padding(6).Gap(2).Background(p.card).Radius(12).BorderWidth(1).BorderColor(p.border)
		if !isMac() {
			pop = pop.Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.24))
		}
		pop.Children(func() {
			if item(tr("编辑"), false) {
				*open = false
				a.openEditor(sc.ID)
				a.editorRouteID = sc.ID
				a.router.Push("/edit/" + sc.ID)
			}
			if !sc.IsTable() {
				if item(tr("编辑源码"), false) {
					*open = false
					a.openEditor(sc.ID)
					if sc.IsBar() {
						a.barDetailTab = 1
					} else {
						a.editMode = 1
					}
					a.editorRouteID = sc.ID
					a.router.Push("/edit/" + sc.ID)
				}
			}
			ui.Box(c).Height(1).Shrink(0).Background(p.hairline)
			if item(tr("显示在首页"), sc.Home) {
				*open = false
				sc.Home = !sc.Home
				_ = a.store.SaveScript(sc)
			}
			if sc.IsBar() || meta.Menubar {
				inBar := a.menuItemActive(sc)
				if item(tr("菜单栏显示"), inBar) {
					*open = false
					if sc.IsBar() {
						pl := a.barPlacement(sc.ID)
						pl.Enabled = !inBar
						pl.MenuBar = !inBar
						a.setBarPlacement(sc.ID, pl)
					} else {
						a.toggleMenuBar(sc.ID)
					}
				}
				if item(tr("在菜单管理中配置"), false) {
					*open = false
					a.router.Push("/bar/" + sc.ID)
				}
			}
			ui.Box(c).Height(1).Shrink(0).Background(p.hairline)
			if item(tr("复制"), false) {
				*open = false
				a.openEditor(sc.ID)
				a.duplicateDraft()
				c.Toast(tr("已复制"))
			}
			if item(tr("导出"), false) {
				*open = false
				a.panel, a.transferErr = "export", ""
				if sc.IsBar() {
					a.transferText = sc.Source
				} else {
					a.transferText = exportScript(sc)
				}
			}
			if a.originOf(sc) == store.OriginBuiltin && !sc.IsBar() && !sc.IsTable() {
				if item(tr("还原"), false) {
					*open = false
					a.openEditor(sc.ID)
					a.restoreDraft()
					c.Toast(tr("已还原"))
				}
			}
			if a.canDelete(sc) {
				if item(tr("删除"), false) {
					*open = false
					if sc.IsBar() {
						_ = a.deleteBarComponent(sc.ID)
					} else {
						_ = a.store.DeleteScript(sc.ID)
					}
					c.Toast(tr("已删除"))
				}
			}
		})
	})
}

// componentDetailPage is /edit/{id}: a dedicated settings and live preview
// workspace for a single script, data table, or .bar component.
func (a *app) componentDetailPage(c *ui.Context, compact bool) {
	p := pal(c)
	if a.draft.ID == "" {
		page(c, compact, func() {
			header(c, tr("组件设置"), "", nil)
			card(c).Children(func() {
				empty(c, "pencil-line", tr("找不到组件"), tr("点击任意组件打开详情设置"))
				ui.Row(c).Center().Padding(8, 0, 0, 0).Children(func() {
					if primaryBtn(c, tr("返回组件管理")).Clicked() {
						a.router.Replace("/edit")
					}
				})
			})
		})
		return
	}

	codeRows := max(24, int((a.height-230)/17))
	if compact {
		codeRows = 16
	}

	renderDeleteBtn := func() {
		if !a.canDelete(a.draft) {
			return
		}
		confirming := a.confirmDelete == a.draft.ID
		lbl := tr("删除")
		if confirming {
			lbl = tr("确认删除")
		}
		var b ui.Element
		if confirming && !isMac() {
			b = ui.ButtonBase(c.Key("ed-del:"+a.draft.ID)).
				Padding(5, 11).
				Radius(radControl).
				Background(p.up.Alpha(0.12)).
				BorderWidth(1).
				BorderColor(p.up.Alpha(0.45)).
				Cursor(ui.CursorPointer)
			b.Children(func() {
				ui.Text(c, lbl).FontSize(fsSmall).FontWeight(600).TextColor(p.up).NoWrap()
			})
		} else {
			b = btn(c.Key("ed-del:"+a.draft.ID), lbl)
		}
		if b.Clicked() {
			a.deleteDraft()
			if confirming {
				c.Toast(tr("已删除"))
			}
		}
	}

	renderBarDetailForm := func(sc store.Script, sp bar.Spec, snap bar.Snapshot, pl store.BarPlacement, instErr error) {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
			sectionTitle(c, tr("组件设置"))
			if a.draftDirty() {
				chip(c, tr("未保存"), p.warn, p.warn.Alpha(0.14))
			}
			ui.Spacer(c)
			if btn(c, tr("刷新")).Clicked() {
				a.refreshBar(sc.ID)
			}
			renderDeleteBtn()
			moreLbl := tr("更多操作")
			if a.editorMoreOpen {
				moreLbl = tr("收起")
			}
			if btn(c, moreLbl).Clicked() {
				a.editorMoreOpen = !a.editorMoreOpen
			}
			if primaryBtn(c, tr("保存")).Clicked() {
				a.saveDraft()
				if a.status == tr("已保存") {
					c.Toast(tr("已保存"))
				}
			}
		})
		if a.status != "" {
			ui.Text(c, a.status).FontSize(fsTiny).TextColor(p.muted)
		}
		if a.editorMoreOpen {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
				if btn(c, tr("复制")).Clicked() {
					a.duplicateDraft()
					c.Toast(tr("已复制"))
				}
				if btn(c, tr("导出")).Clicked() {
					a.panel, a.transferText, a.transferErr = "export", sc.Source, ""
				}
			})
		}
		a.transferPanel(c)
		if instErr != nil {
			ui.Text(c, instErr.Error()).FontSize(fsSmall).TextColor(p.up)
		}
		a.specInfoAlerts(c, a.draft)

		tabs := []string{tr("基本设置"), tr("源码")}
		if compact {
			tabs = []string{tr("基本设置"), tr("源码"), tr("预览")}
		}
		if a.barDetailTab >= len(tabs) {
			a.barDetailTab = 0
		}
		choose(c, &a.barDetailTab, tabs...)

		switch a.barDetailTab {
		case 1:
			field(c, tr("源码"), tr(".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本"), func() {
				textArea(c, &a.draft.Source, "", codeRows).Font("monospace").FontSize(fsSmall)
			})
		case 2:
			if compact {
				a.barPreviewStage(c, p, sc, sp, snap, pl, true)
			}
		default:
			if desc := strings.TrimSpace(sp.Description); desc != "" {
				hint(c, desc)
			}
			field(c, tr("名称"), "", func() {
				textInput(c, &a.draft.Name, tr("组件名称"))
			})
			homeSwitch(c, &a.draft.Home)
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, tr("启用菜单栏与停靠能力")).FontSize(fsBody).Grow(1)
				enabled := pl.Enabled
				if sw(c, &enabled).Changed() {
					pl.Enabled = enabled
					a.setBarPlacement(sc.ID, pl)
				}
			})
			if instErr == nil {
				a.barInspectorSections(c, p, sc, sp, pl)
			}
		}
	}

	var barInstErr error
	var barSpec bar.Spec
	var barSnap bar.Snapshot
	var barPl store.BarPlacement
	if a.draft.IsBar() {
		th := barThemeFor(c, a.barPreviewTheme)
		themeName := "dark"
		if !th.dark {
			themeName = "light"
		}
		var inst *bar.Instance
		inst, barSpec, barInstErr = a.ensureBarInstance(a.draft)
		if barInstErr == nil && inst != nil {
			inst.SetAppearance(themeName, false)
			barSnap = inst.Snapshot()
		} else if barInstErr != nil {
			barSnap.Error = barInstErr.Error()
		}
		barPl = a.barPlacement(a.draft.ID)
	}

	draft := func() {
		if a.draft.IsBar() {
			renderBarDetailForm(a.draft, barSpec, barSnap, barPl, barInstErr)
			return
		}
		draftMeta, draftMetaErr := a.metaOf(a.draft)
		ui.Column(c).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
				sectionTitle(c, tr("编辑脚本"))
				if a.draftDirty() {
					chip(c, tr("未保存"), p.warn, p.warn.Alpha(0.14))
				}
				ui.Spacer(c)
				if btn(c, tr("运行")).Clicked() {
					a.invalidate(draftKey)
				}
				renderDeleteBtn()
				moreLbl := tr("更多操作")
				if a.editorMoreOpen {
					moreLbl = tr("收起")
				}
				if btn(c, moreLbl).Clicked() {
					a.editorMoreOpen = !a.editorMoreOpen
				}
				if primaryBtn(c, tr("保存")).Clicked() {
					a.saveDraft()
					if a.status == tr("已保存") {
						c.Toast(tr("已保存"))
					}
				}
			})
			if a.status != "" {
				ui.Text(c, a.status).FontSize(fsTiny).TextColor(p.muted)
			}
			if a.editorMoreOpen {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
					if btn(c, tr("复制")).Clicked() {
						a.duplicateDraft()
						c.Toast(tr("已复制"))
					}
					if a.originOf(a.draft) == store.OriginBuiltin {
						if btn(c, tr("还原")).Clicked() {
							a.restoreDraft()
							if a.status == tr("已还原") {
								c.Toast(tr("已还原"))
							}
						}
					}
					if btn(c, tr("导出")).Clicked() {
						a.panel, a.transferText, a.transferErr = "export", exportScript(a.draft), ""
					}
					a.resetButton(c, a.draft)
				})
			}
		})
		a.transferPanel(c)
		a.specInfoAlerts(c, a.draft)
		if choose(c, &a.editMode, tr("可视化"), tr("源码")) {
			a.invalidate(draftKey)
		}
		if a.editMode == 0 {
			a.specSummaryCaption(c, a.draft)
			a.visualScriptEditor(c, compact, draftMeta, draftMetaErr)
		} else {
			field(c, tr("源码"), tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里"), func() {
				textArea(c, &a.draft.Source, "", codeRows).Font("monospace").FontSize(fsSmall)
			})
		}
	}

	preview := func() {
		if a.draft.IsBar() {
			a.barPreviewStage(c, p, a.draft, barSpec, barSnap, barPl, compact)
			return
		}
		meta, err := a.metaOf(a.draft)
		if a.visual.previewSize >= 2 && (err != nil || !meta.Menubar) {
			a.visual.previewSize = 0
		}
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			sectionTitle(c, tr("预览"))
			ui.Spacer(c)
			if err == nil && meta.Menubar {
				choose(c, &a.visual.previewSize, tr("中卡"), tr("大卡"), tr("菜单面板"), tr("双览"))
			} else {
				choose(c, &a.visual.previewSize, tr("中卡"), tr("大卡"))
			}
		})
		if err != nil {
			ui.Text(c, err.Error()).FontSize(fsSmall).TextColor(p.up)
			return
		}
		idx, vals := a.viewOf(draftKey, meta.Dims)
		st := a.ensure(a.runKeyOf(draftKey, a.draft, meta, vals), a.draft, vals)
		a.dimRow(c, idx, meta.Dims)
		a.varRow(c, a.draft, meta)

		renderMenuPreview := func(showEntries bool) {
			sum := a.resolveScriptMenuBar(a.draft, meta, st)
			iconName := meta.Icon
			if st.res.Icon != "" {
				iconName = st.res.Icon
			}
			renderTrayPreviewBar(c, p, iconName, sum.Title, sum.Tooltip, sum.Degraded, sum.RefreshSec)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				a.barThemeSwitcher(c, p)
			})
			ui.Row(c).FillWidth().Center().Padding(4, 0).Children(func() {
				a.renderScriptMenuCard(c, a.draft, st, meta, barThemeFor(c, a.barPreviewTheme), false)
			})
			if showEntries {
				renderMenuEntriesPreview(c, p, sum.Entries)
			}
		}

		renderCardPreview := func(pSize int, pHeight float32, pLimit int) {
			switch {
			case st.loading:
				ui.Text(c, tr("运行中…")).TextColor(p.muted)
			case st.err != nil:
				ui.Text(c, st.err.Error()).FontSize(fsSmall).TextColor(p.up)
			default:
				_, hasPB := progressBarOf(st.res)
				if isCalendar(st.res.Chart) {
					a.calendarPreview(c, a.selOf(draftKey), 280)
				} else {
					selfHero := isSelfHeroResult(nil, st.res, pSize)
					if st.res.Title != "" && !selfHero {
						ui.Text(c, st.res.Title).FontSize(fsSmall).TextColor(p.muted)
					}
					if !selfHero && (st.res.Big != "" || (!hasPB && isPlotChart(st.res.Chart))) {
						ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
							if st.res.Big != "" {
								ui.Text(c, st.res.Big).FontSize(36).FontWeight(300).LetterSpacing(-1.5).FontFeatures("tnum").SingleLine().Ellipsis("…")
							}
							if !hasPB && isPlotChart(st.res.Chart) {
								if cs := summarize(st.res.Chart); cs.ok {
									deltaChip(c, cs.pct)
								}
							}
						})
					}
					if st.res.Sub != "" && !selfHero {
						ui.Text(c, st.res.Sub).FontSize(fsSmall).TextColor(p.muted)
					}
					comp, viewRes, subStyle := resolveComponent(st.res, "")
					if comp != nil {
						comp.RenderCard(c, ComponentRenderReq{
							App: a, Script: a.draft, Result: viewRes, Style: subStyle,
							Size: pSize, Width: 332, Height: pHeight, Limit: pLimit, Selected: a.selOf(draftKey), Now: a.now(),
						})
						if pSize >= 2 && comp.Spec().Capabilities.HasDetail {
							Detail(c, viewRes.Chart, a.selOf(draftKey))
						}
					}
					if len(st.res.Stats) > 0 {
						cardStats(c, st.res.Stats)
					}
					if st.res.Pager != nil {
						a.renderCardPager(c, p, a.draft, *st.res.Pager)
					}
					if len(st.res.Actions) > 0 {
						a.renderCardActions(c, p, a.draft, st.res.Actions, nil, st.res.Pager)
					}
				}
				for _, line := range st.res.Lines {
					ui.Text(c, line).FontSize(fsTiny).TextColor(p.muted)
				}
				for _, l := range st.res.Logs {
					ui.Text(c, "log: "+l).FontSize(fsTiny).TextColor(p.muted)
				}
			}
		}

		if a.visual.previewSize == 2 && meta.Menubar {
			renderMenuPreview(true)
			return
		}
		if a.visual.previewSize == 3 && meta.Menubar {
			ui.Text(c, tr("首页卡片样式")).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
			renderCardPreview(1, 110, 3)
			ui.Box(c).FillWidth().Height(1).Background(p.hairline)
			ui.Text(c, tr("菜单栏样式")).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
			renderMenuPreview(false)
			return
		}
		pSize, pHeight, pLimit := 1, float32(120), 3
		if a.visual.previewSize == 1 {
			pSize, pHeight, pLimit = 2, 185, 0
		}
		renderCardPreview(pSize, pHeight, pLimit)
	}

	// A data table is edited as a table; a script or .bar widget, as settings + source.
	avail := a.width - a.sidebarW() - 32
	if a.editorFormPercent <= 0 {
		a.editorFormPercent = 64
	}
	form := draft
	if a.draft.IsTable() {
		gridW := avail*float32(a.editorFormPercent)/100 - 72
		if compact {
			gridW = a.width - 32 - 32 - 32
		}
		form = func() { a.tableForm(c, compact, gridW) }
	}

	if compact {
		if a.draft.IsBar() {
			page(c, true, func() {
				subheader(c, a, tr(a.draft.Name), a.scriptNote(a.draft), nil)
				card(c).Padding(14).Gap(gapItem).Children(func() {
					renderBarDetailForm(a.draft, barSpec, barSnap, barPl, barInstErr)
				})
			})
			return
		}
		a.phoneEditor(c, preview)
		return
	}

	previewCard := func() {
		if a.draft.IsBar() {
			preview()
			return
		}
		card(c).FillWidth().Padding(16).Gap(10).Children(preview)
	}

	if isMac() {
		formPane := func() {
			ui.Scroll(c).Fill().Children(func() {
				card(c).Padding(20).Gap(gapItem).Children(form)
			})
		}
		previewPane := func() {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).Gap(16).Children(previewCard)
			})
		}
		ui.Column(c).Grow(1).MinHeight(0).Padding(16).Children(func() {
			ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Fill()
		})
		return
	}

	formPane := func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(20, 24).Gap(gapItem).Children(form)
		})
	}
	previewPane := func() {
		ui.Scroll(c).Fill().Background(p.sidebar).BorderWidth(0, 0, 0, 1).BorderColor(p.hairline).Children(func() {
			ui.Column(c).FillWidth().Padding(18, 16).Gap(12).Children(previewCard)
		})
	}
	ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Grow(1).MinHeight(0)
}
