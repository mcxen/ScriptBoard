package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"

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

// openEditor selects script id in the editor. It does nothing when id is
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
	a.visual.advOpen = false
	a.editorMoreOpen = false
	a.confirmDelete = ""
	a.loadBound(&a.draft)
	a.afterOpenTable()
}

// newScript starts a new script in the editor. It is stored on Save.
func (a *app) newScript() {
	id := fmt.Sprintf("script-%d", a.now().UnixNano())
	a.editorID = id
	a.draft = store.Script{ID: id, Name: tr("新脚本"), Source: engine.DefaultSourceFor(curLang()), Origin: store.OriginUser}
	a.status = tr("未保存")
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = true
	a.visual.tab = 0
	a.visual.advOpen = false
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
	a.draft = sc
	a.afterOpenTable()
	a.invalidate(sc.ID)
	a.status = tr("已复制，可以修改后保存")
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

// editor is the editing page: the scripts, the draft with its source, a
// preview of its output. On a phone the
// blocks stack in one column.
func (a *app) editor(c *ui.Context, compact bool) {
	p := pal(c)
	// On a phone the list and the thing are two screens: /edit is the list.
	if compact && a.router.Path() == "/edit" {
		a.phoneList(c)
		return
	}
	if a.editorID == "" {
		if list := a.store.Scripts(); len(list) > 0 {
			a.openEditor(list[0].ID)
		}
	}
	if a.draft.ID == "" {
		page(c, compact, func() {
			header(c, tr("组件管理"), "", nil)
			card(c).Children(func() { empty(c, "pencil-line", tr("还没有脚本"), tr("点「新建」写第一个脚本。")) })
		})
		return
	}
	// Three columns need room; on a narrower window the scripts become a row of
	// chips above two columns, and on a phone everything stacks.
	avail := a.width - a.sidebarW() - 32
	wide := !compact && avail >= 1000
	listRow := !wide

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

	scripts := func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			label(c, tr("组件管理"))
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%d", len(filtered))).FontSize(fsTiny).TextColor(p.faint)
		})
		textInput(c, &a.editorSearch, tr("搜索组件…")).FillWidth()
		choose(c, &a.editorKind, tr("全部"), tr("脚本"), tr("数据表"), ".bar")
		ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
			if btn(c, tr("+ 脚本")).Clicked() {
				a.newScript()
			}
			if btn(c, tr("+ 数据表")).Clicked() {
				a.newTable()
			}
			if btn(c, "+ .bar").Clicked() {
				if a.win != nil {
					a.openBarFileDialog()
				} else {
					a.panel, a.transferText, a.transferErr = "import", "", ""
				}
			}
			if btn(c, tr("导入脚本")).Clicked() {
				a.panel, a.transferText, a.transferErr = "import", "", ""
			}
		})
		groups := a.categorizeScripts(filtered)
		if !listRow {
			ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
				if len(groups) == 0 {
					ui.Text(c, tr("没有匹配的脚本")).FontSize(fsSmall).TextColor(p.muted).Padding(8)
					return
				}
				ui.Column(c).Gap(6).Children(func() {
					for _, g := range groups {
						g := g
						openPtr := catOpenPtr(&a.editorCatOpen, g.key, true)
						if q != "" {
							always := true
							openPtr = &always
						}
						disc := ui.CollapsibleBase(c.Key("ecat:"+g.key), openPtr)
						hdr := disc.Trigger.
							FillWidth().
							Padding(5, 8).
							Radius(radControl).
							AlignItems(ui.Center).
							Gap(6)
						if hdr.Hovered() {
							hdr.Background(p.hover)
						}
						hdr.Children(func() {
							ui.Icon(c, icon("chevron-right")).FontSize(11).TextColor(p.muted).Rotate(90 * disc.Progress())
							ui.Text(c, tr(g.label)).FontSize(fsSmall).FontWeight(600).TextColor(p.muted)
							ui.Spacer(c)
							ui.Text(c, fmt.Sprintf("%d", len(g.scripts))).FontSize(fsTiny).TextColor(p.faint)
						})
						disc.Panel(func() {
							items := make([]display.ListItem, 0, len(g.scripts))
							for _, sc := range g.scripts {
								meta, _ := a.metaOf(sc)
								note := a.scriptNote(sc)
								if sc.Home {
									note = tr("首页") + " · " + note
								}
								items = append(items, display.ListItem{Key: sc.ID, Label: tr(sc.Name), Icon: icon(meta.Icon), Description: note})
							}
							if key := display.List(c.Key("elist:"+g.key), display.ListProps{Items: items, Active: a.editorID}); key != "" {
								a.openEditor(key)
							}
						})
					}
				})
			})
			return
		}
		if len(groups) == 0 {
			ui.Text(c, tr("没有匹配的脚本")).FontSize(fsSmall).TextColor(p.muted).Padding(8)
			return
		}
		ui.Column(c).Gap(8).Children(func() {
			for _, g := range groups {
				g := g
				ui.Text(c, fmt.Sprintf("%s · %d", tr(g.label), len(g.scripts))).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
				ui.Row(c).Wrap().Gap(6).Children(func() {
					for _, sc := range g.scripts {
						sc := sc
						meta, _ := a.metaOf(sc)
						active := sc.ID == a.editorID
						el := ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(8, 10).Radius(radControl).Cursor(ui.CursorPointer).
							Children(func() {
								iconBadge(c, meta.Icon, p.accent, 28)
								ui.Column(c).Children(func() {
									t := ui.Text(c, tr(sc.Name)).FontSize(fsBody).NoWrap()
									if active {
										t.Bold()
									}
									note := ui.Text(c, a.scriptNote(sc)).FontSize(fsTiny).TextColor(p.muted)
									if !a.supported(sc) {
										note.TextColor(p.warn) // this device cannot run it
									}
								})
							})
						switch {
						case active:
							el.Background(p.chip)
						case el.Hovered():
							el.Background(p.hover)
						}
						if el.Clicked() {
							a.openEditor(sc.ID)
						}
					}
				})
			}
		})
	}

	sourceH := max(220, a.height-440)
	if compact {
		sourceH = 260
	}
	draft := func() {
		draftMeta, draftMetaErr := a.metaOf(a.draft)
		ui.Column(c).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				sectionTitle(c, tr("编辑脚本"))
				if a.draftDirty() {
					chip(c, tr("未保存"), p.warn, p.warn.Alpha(0.14))
				}
				if a.status != "" {
					ui.Text(c, a.status).FontSize(fsSmall).TextColor(p.muted).Grow(1).MinWidth(0).NoWrap()
				} else {
					ui.Spacer(c)
				}
				if primaryBtn(c, tr("保存")).Clicked() {
					a.saveDraft()
					if a.status == tr("已保存") {
						c.Toast(tr("已保存"))
					}
				}
			})
			ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
				if btn(c, tr("运行")).Clicked() {
					a.invalidate(draftKey)
				}
				if a.draft.IsBar() || (draftMetaErr == nil && draftMeta.Menubar) {
					if btn(c, tr("在菜单管理中配置")).Clicked() {
						a.router.Push("/bar/" + a.draft.ID)
					}
				}
				moreLbl := tr("更多操作")
				if a.editorMoreOpen {
					moreLbl = tr("收起")
				}
				if btn(c, moreLbl).Clicked() {
					a.editorMoreOpen = !a.editorMoreOpen
				}
			})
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
					if a.canDelete(a.draft) {
						label := tr("删除")
						if a.confirmDelete == a.draft.ID {
							label = tr("确认删除")
						}
						if btn(c, label).Clicked() {
							wasConfirm := a.confirmDelete == a.draft.ID
							a.deleteDraft()
							if wasConfirm {
								c.Toast(tr("已删除"))
							}
						}
					}
				})
			}
		})
		a.transferPanel(c)
		a.specInfo(c, a.draft)
		if a.draft.IsBar() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				if primaryBtn(c, tr("打开组件详情")).Clicked() {
					a.router.Push("/bar/" + a.draft.ID)
				}
			})
			field(c, tr("名称"), "", func() {
				textInput(c, &a.draft.Name, tr("组件名称"))
			})
			homeSwitch(c, &a.draft.Home)
			field(c, tr("源码"), tr(".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本"), func() {
				textArea(c, &a.draft.Source, "", int(sourceH/17)).Font("monospace").FontSize(fsSmall)
			})
			return
		}
		if choose(c, &a.editMode, tr("可视化"), tr("源码")) {
			a.invalidate(draftKey)
		}
		if a.editMode == 0 {
			a.visualScriptEditor(c, compact)
		} else {
			field(c, tr("名称"), "", func() {
				textInput(c, &a.draft.Name, tr("脚本名称"))
			})
			homeSwitch(c, &a.draft.Home)
			field(c, tr("源码"), tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里"), func() {
				textArea(c, &a.draft.Source, "", int(sourceH/17)).Font("monospace").FontSize(fsSmall)
			})
		}
	}

	preview := func() {
		if a.draft.IsBar() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				sectionTitle(c, tr("预览"))
				ui.Spacer(c)
			})
			th := barThemeFor(c, barThemeAuto)
			themeName := "dark"
			if !th.dark {
				themeName = "light"
			}
			inst, _, err := a.ensureBarInstance(a.draft)
			var snap bar.Snapshot
			if err == nil && inst != nil {
				inst.SetAppearance(themeName, false)
				snap = inst.Snapshot()
			} else if err != nil {
				snap.Error = err.Error()
			}
			renderBarPanelInteractive(c, snap, th, 300, "", func(aid string) {
				a.invokeBarAction(a.draft.ID, aid)
			}, func(aid string, arg any) {
				a.invokeBarActionWithArg(a.draft.ID, aid, arg)
			})
			return
		}
		meta, err := a.metaOf(a.draft)
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			sectionTitle(c, tr("预览"))
			ui.Spacer(c)
			choose(c, &a.visual.previewSize, tr("中卡"), tr("大卡"))
		})
		if err != nil {
			ui.Text(c, err.Error()).FontSize(fsSmall).TextColor(p.up)
			return
		}
		idx, vals := a.viewOf(draftKey, meta.Dims)
		st := a.ensure(a.runKeyOf(draftKey, a.draft, meta, vals), a.draft, vals)
		a.dimRow(c, idx, meta.Dims)
		a.varRow(c, a.draft, meta)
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
				selfHero := isClock(st.res.Chart) || (isCountdown(st.res.Chart) && len(st.res.Chart.Countdown) == 1) || isBentoHero(st.res.Chart)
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
					pSize, pHeight, pLimit := 1, float32(120), 3
					if a.visual.previewSize == 1 {
						pSize, pHeight, pLimit = 2, 185, 0
					}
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
			}
			for _, line := range st.res.Lines {
				ui.Text(c, line).FontSize(fsTiny).TextColor(p.muted)
			}
			for _, l := range st.res.Logs {
				ui.Text(c, "log: "+l).FontSize(fsTiny).TextColor(p.muted)
			}
		}
	}

	// A data table is edited as a table; a script, as source. They are not mixed.
	form := draft
	if a.draft.IsTable() {
		gridW := a.width - a.sidebarW() - 32 - 248 - 372 - 32 - 40
		switch {
		case compact:
			gridW = a.width - 32 - 32 - 32
		case !wide:
			gridW = avail - 330 - 16 - 40
		}
		form = func() { a.tableForm(c, compact, gridW) }
	}

	if compact {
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
	if a.editorRailWidth <= 0 {
		a.editorRailWidth = 244
	}
	if a.editorFormPercent <= 0 {
		a.editorFormPercent = 64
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
		if !wide {
			ui.Column(c).Grow(1).Padding(16).Gap(16).Children(func() {
				card(c).Padding(14).Gap(10).Children(scripts)
				ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Grow(1).MinHeight(0)
			})
			return
		}
		ui.Column(c).Grow(1).MinHeight(0).Padding(16).Children(func() {
			ui.Split(c, &a.editorRailWidth, func() {
				card(c).Fill().Padding(14).Gap(10).Children(scripts)
			}, func() {
				ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Fill()
			}).SplitReset(244).Fill()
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
	if !wide {
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Background(p.sidebar).BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).Padding(12, 16).Gap(8).Children(scripts)
			ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Grow(1).MinHeight(0)
		})
		return
	}
	ui.Split(c, &a.editorRailWidth, func() {
		ui.Column(c).Fill().Background(p.sidebar).BorderWidth(0, 1, 0, 0).BorderColor(p.hairline).Padding(14, 12).Gap(10).Children(scripts)
	}, func() {
		ui.SplitPercent(c, &a.editorFormPercent, formPane, previewPane).SplitReset(64).Fill()
	}).SplitReset(244).Grow(1).MinHeight(0)
}
