package main

import (
	"fmt"
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

func (a *app) componentStorageAndCommunityRow(sc store.Script) {
	if sc.ID == "" {
		return
	}
	p := pal()
	cacheBytes := a.componentCacheSize(sc)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(fmt.Sprintf(tr("缓存 %s"), formatBytes(cacheBytes))).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Grow(1))
			btn(tr("清理缓存")).OnClick(func() {
				if err := a.clearComponentCache(sc); err != nil {
					a.pushToast(tr("清除失败：")+err.Error(), "", "error", "", nil)
				} else {
					a.pushToast(tr("已清理组件缓存"), "", "success", "", nil)
				}
				a.bump()
			})
		})
		if sc.CommunityID != "" {
			marketByID := a.communityWidgetMap()
			installedByComm := a.installedCommunityMap()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Spacer()
				if w, ok := marketByID[sc.CommunityID]; ok {
					st, _, _ := a.communityWidgetState(w, installedByComm)
					switch st {
					case commStatusUpdating:
						chip(tr("更新中…"), p.accent, p.accentSoft)
					case commStatusUpdateAvailable:
						primaryBtn(tr("立即更新")).OnClick(func() {
							a.installCommunityWidget(w)
						})
					}
				}
				btn(tr("在社区中查看")).OnClick(func() {
					a.openCommunityDetailPage(sc.CommunityID)
				})
			})
		}
	})
}

func sameDraftContent(a, b store.Script) bool {
	return a.Name == b.Name && a.Source == b.Source && reflect.DeepEqual(a.Table, b.Table)
}
func (a *app) resetEditorBaseline(sc store.Script) {
	a.draft = sc
	a.draft.Table = sc.Table.Clone()
	a.loadBound(&a.draft)
	a.editorBase = a.draft
	a.editorBase.Table = a.draft.Table.Clone()
}
func (a *app) markDraftSaved() { a.editorBase = a.draft; a.editorBase.Table = a.draft.Table.Clone() }

// draftDirty reports whether a.draft differs from the saved script in store.
func (a *app) draftDirty() bool {
	if a.draft.ID == "" || isPluginScript(a.draft.ID) {
		return false
	}
	saved, ok := a.store.Script(a.draft.ID)
	if !ok {
		return true
	}
	a.loadBound(&saved)
	return !sameDraftContent(saved, a.draft)
}

// closeBarDraftInst stops any isolated preview instance created for an unsaved
// .bar draft in the editor.
func (a *app) closeBarDraftInst() {
	if a.barDraftInst != nil {
		a.barDraftInst.Close()
		a.barDraftInst = nil
	}
}

// draftHasLocalEdits reports whether a.draft has diverged from the baseline
// loaded or saved by the editor, as distinct from external updates via MCP.
func (a *app) draftHasLocalEdits() bool {
	if a.draft.ID == "" || isPluginScript(a.draft.ID) {
		return false
	}
	return !sameDraftContent(a.draft, a.editorBase)
}

// openEditor selects script id in the detail editor. It does nothing when id is
// already selected and edited locally, while refreshing unedited drafts if the
// backing store changed (e.g. via MCP bar_save).
func (a *app) openEditor(id string) {
	if id == "" {
		return
	}
	if id == a.editorID {
		if !a.draftHasLocalEdits() {
			if sc, ok := a.store.Script(id); ok {
				a.loadBound(&sc)
				if sameDraftContent(sc, a.draft) {
					return
				}
				a.resetEditorBaseline(sc)
				a.closeBarDraftInst()
			}
		}
		return
	}
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	a.editorID = id
	a.resetEditorBaseline(sc)
	a.closeBarDraftInst()
	a.status = ""
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = false
	a.visual.tab = 0
	a.visual.previewSize = 0
	a.visual.layoutOpen = false
	a.visual.advOpen = false
	a.barDetailTab = 0
	a.editorPreviewData = false
	a.editMode = 0
	a.resetCookieEditor(id)
	a.afterOpenTable()
}

// newScript starts a new script in the editor. It is stored on Save.
func (a *app) newScript() {
	id := fmt.Sprintf("script-%d", a.now().UnixNano())
	a.editorID = id
	a.editorRouteID = id
	a.draft = store.Script{ID: id, Name: tr("新脚本"), Home: true, Source: engine.DefaultSourceFor(curLang()), Origin: store.OriginUser}
	a.editorBase = store.Script{}
	a.closeBarDraftInst()
	a.status = tr("未保存")
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = false
	a.visual.tab = 0
	a.visual.previewSize = 0
	a.visual.layoutOpen = false
	a.visual.advOpen = false
	a.barDetailTab = 0
	a.editMode = 0
	a.afterOpenTable()
}

// duplicateDraft saves a copy of the draft as a new component, keeping its Home
// visibility, and opens it: a copy of the weather with another place is one edit away.
func (a *app) duplicateDraft() {
	sc := store.Script{
		ID:     fmt.Sprintf("script-%d", a.now().UnixNano()),
		Name:   a.draft.Name + " " + tr("副本"),
		Source: a.draft.Source,
		Home:   a.componentConfig(a.draft).Home.Visible && a.supportsCard(a.draft),
		// A copy is the user's own, whatever it was copied from.
		Origin: store.OriginUser,
		Kind:   a.draft.Kind,
		Table:  a.draft.Table.Clone(),
	}
	if sba.IsModule(sc.Source) {
		m, body, err := sba.ParseModule(sc.Source)
		if err != nil {
			a.status = err.Error()
			return
		}
		m.ID, m.Name = sc.ID, sc.Name
		sc.Source, err = m.Source(body)
		if err != nil {
			a.status = err.Error()
			return
		}
		sc.SBAWindows = m.Definition.WindowSet()
		sc.SBASQLite = a.draft.SBASQLite
		if sc.SBASQLite {
			sc.CommunityID = sc.ID
		}
	}
	if err := a.store.SaveScript(sc); err != nil {
		a.status = tr("复制失败：") + err.Error()
		return
	}
	if sc.Home {
		a.syncScriptToActiveCustomView(sc.ID)
	}
	a.editorID = sc.ID
	a.editorRouteID = sc.ID
	a.resetEditorBaseline(sc)
	a.closeBarDraftInst()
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
	_, existed := a.store.Script(a.draft.ID)
	var err error
	if a.draft.IsBar() {
		if a.draft.SBAPackage == "" && sba.IsModule(a.draft.Source) {
			m, body, e := sba.ParseModule(a.draft.Source)
			if e == nil && m.Name != a.draft.Name {
				m.Name = a.draft.Name
				if source, e := m.Source(body); e == nil {
					a.draft.Source = source
				} else {
					a.status = tr("保存失败：") + e.Error()
					return
				}
			}
		}
		var spec bar.Spec
		if spec, _, err = bar.CompileCheck(a.draft.Source); err == nil {
			err = a.saveBarScript(a.draft, spec)
		}
	} else {
		err = a.store.SaveScript(a.draft)
	}
	if err != nil {
		a.status = tr("保存失败：") + err.Error()
		return
	}
	if !existed && a.draft.Home && a.supportsCard(a.draft) {
		a.syncScriptToActiveCustomView(a.draft.ID)
	}
	a.invalidate(a.draft.ID)
	a.invalidate(draftKey)
	if a.draft.IsBar() {
		a.syncBarMenuBar()
	}
	a.syncDesktopWidgets()
	a.markDraftSaved()
	a.closeBarDraftInst()
	a.status = tr("已保存")
}

func (a *app) saveActiveDraft(c *ui.Context) {
	if a.draft.ID == "" || isPluginScript(a.draft.ID) {
		return
	}
	if a.draft.IsTable() {
		a.saveTable()
	} else {
		a.saveDraft()
	}
	if a.status == tr("已保存") && c != nil {
		c.Toast(tr("已保存"))
	}
}

func (a *app) runEditorPreviewInPlace() {
	if a.draft.ID == "" || a.draft.IsTable() {
		return
	}
	decl, _, pure := a.scriptDataCap(a.draft)
	if pure && decl != nil {
		compID := firstNonEmpty(strings.TrimSpace(decl.ID), a.draft.ID)
		a.invokeFabricOpAsync(a.draft, compID, a.activeFabricOp(a.draft, decl), true)
		return
	}
	if a.draftHasLocalEdits() {
		a.closeBarDraftInst()
		a.invalidate(draftKey)
	} else if saved, ok := a.store.Script(a.draft.ID); ok {
		if saved.IsBar() {
			a.refreshBar(saved.ID)
		} else {
			a.refreshScript(saved)
		}
	}
	a.bump()
}

func (a *app) revertDraft() {
	saved, ok := a.store.Script(a.draft.ID)
	if !ok {
		return
	}
	a.resetEditorBaseline(saved)
	a.closeBarDraftInst()
	a.visual.sourceSig = ""
	a.visual.iconOpen = false
	a.visual.tplOpen = false
	a.stage.sourceRev++
	a.invalidate(draftKey)
	a.status = tr("已放弃未保存修改")
	a.refreshVisualForm()
}

func (a *app) requestRevertDraft() {
	if !a.draftDirty() {
		return
	}
	if _, ok := a.store.Script(a.draft.ID); !ok {
		return
	}
	a.discardKind = ""
	a.discardTarget = ""
	a.discardOpen = true
	a.bump()
}

func (a *app) requestEditorSwitch(targetURL string) {
	if a.draftDirty() && a.draftHasLocalEdits() {
		a.discardKind = "nav"
		a.discardTarget = targetURL
		a.discardOpen = true
		a.bump()
		return
	}
	a.router.Replace(targetURL)
	a.bump()
}

func (a *app) requestApplyTemplate(key string) {
	if a.visual.cfg != nil && a.draftHasLocalEdits() {
		a.discardKind = "tpl"
		a.discardTarget = key
		a.discardOpen = true
		a.bump()
		return
	}
	a.visual.tab = 0
	a.applyTemplate(key)
}

func (a *app) discardDialog(compact bool) {
	if !a.discardOpen {
		return
	}
	p := pal()
	open := a.discardOpen
	closeDlg := func() {
		a.discardOpen = false
		a.discardKind = ""
		a.discardTarget = ""
		a.bump()
	}
	title := tr("放弃未保存修改")
	body := tr("将还原为上次保存的内容，当前未保存的修改会丢失。")
	confirmLabel := tr("放弃修改")
	if a.discardKind == "nav" {
		title = tr("切换前未保存")
		body = tr("当前组件有未保存的修改，切换后将丢弃这些修改。")
		confirmLabel = tr("丢弃并切换")
	} else if a.discardKind == "tpl" {
		title = tr("替换当前模板")
		body = tr("更换模板会覆盖当前已编辑的内容，是否继续？")
		confirmLabel = tr("确认替换")
	}
	paperModal(&open, closeDlg, 400, 0, title, compact, func(panel ui.Element) {
		panel.Style(s.Gap(14), s.Padding(20, 22)).Children(func() {
			ui.Text(title).Style(s.FontSize(fsBody), s.FontWeight(600), s.TextColor(p.text))
			ui.Text(body).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true), s.LineHeight(1.5))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(func() {
				btn(tr("取消")).OnClick(closeDlg)
				dangerBtn(confirmLabel).OnClick(func() {
					kind, target := a.discardKind, a.discardTarget
					a.discardOpen = false
					a.discardKind = ""
					a.discardTarget = ""
					switch kind {
					case "nav":
						a.resetEditorBaseline(a.editorBase)
						a.closeBarDraftInst()
						a.invalidate(draftKey)
						a.router.Replace(target)
					case "tpl":
						a.visual.tab = 0
						a.applyTemplate(target)
					default:
						a.revertDraft()
					}
					a.bump()
				})
			})
		})
	})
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
			if a.componentSurfaceReason(sc, "home") != "" {
				continue
			}
		case 2:
			if !sc.IsTable() {
				continue
			}
		case 3:
			if a.componentSurfaceReason(sc, "panel") != "" {
				continue
			}
		case 4:
			if decl, _, _ := a.scriptDataCap(sc); decl == nil {
				continue
			}
		case 5:
			if sc.SBAPackage == "" && !sba.IsModule(sc.Source) {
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

func (a *app) allEditorGroupsExpanded(groups []scriptGroup) bool {
	if len(groups) == 0 {
		return false
	}
	for _, g := range groups {
		if !a.editorGroupOpenSignal(g.key).Get() {
			return false
		}
	}
	return true
}

func (a *app) setAllEditorGroupsExpanded(groups []scriptGroup, open bool) {
	for _, g := range groups {
		a.editorGroupOpenSignal(g.key).Set(open)
	}
}

// componentListPage is /edit: a dedicated multi-row, multi-section directory of
// every script, data table, and .bar widget. Clicking any item opens its
// dedicated detail settings screen (/edit/{id}).
func (a *app) componentListPage(compact bool) {
	type listShellKey struct {
		skin    string
		mode    string
		lang    string
		compact bool
	}
	c := ui.Current()
	ui.DynamicOn(func() listShellKey {
		a.trackUI()
		if c != nil {
			if sz := c.Size().Get(); sz.Width > 0 {
				a.width, a.height = sz.Width, sz.Height
			}
		}
		return listShellKey{
			skin:    skinSig.Get(),
			mode:    themeModeSig.Get(),
			lang:    langSig.Get(),
			compact: compact,
		}
	}, func(k listShellKey) {
		if k.compact {
			a.phoneList()
			return
		}
		p := pal()
		searchSig := ui.NewSignal(a.editorSearch)
		ui.Watch(func() string {
			a.trackUI()
			return a.editorSearch
		}, func(cur, _ string) {
			if searchSig.Peek() != cur {
				searchSig.Set(cur)
			}
		})
		dirMenuSig := a.contextMenuSignal("edit:canvas")
		scrollEl := a.pageFullTracked("edit:list", false, func() {
			// On desktop, the fused traffic-light top control bar owns the page title,
			// component count, + Script / + Table / + .bar / Import actions, and (on
			// wide windows) kind filter tabs.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					textInputWithSignal(searchSig, &a.editorSearch, tr("搜索组件…"), func() { a.bump() }).Style(s.Width(280))
					ui.DynamicOn(func() bool {
						a.trackUI()
						return strings.TrimSpace(a.editorSearch) != ""
					}, func(hasQuery bool) {
						if hasQuery {
							toolbarIconBtn("edit-search-clear", "x", tr("清除搜索"), false, false).OnClick(func() {
								a.editorSearch = ""
								searchSig.Set("")
								a.bump()
							})
						}
					})
				})
				ui.Spacer()
				ui.Dynamic(func() {
					a.trackUI()
					if c != nil {
						if sz := c.Size().Get(); sz.Width > 0 {
							a.width, a.height = sz.Width, sz.Height
						}
					}
					if a.width < 1120 {
						choose(&a.editorKind, func() { a.bump() }, tr("全部"), tr("卡片"), tr("数据表"), tr("面板"), tr("数据"), "SBA")
					}
					if strings.TrimSpace(a.editorSearch) == "" {
						groups := a.categorizeScripts(a.filteredComponents())
						if len(groups) > 0 {
							allOpen := a.allEditorGroupsExpanded(groups)
							lbl, ic := tr("全部展开"), "chevrons-up-down"
							if allOpen {
								lbl, ic = tr("全部收起"), "chevrons-down-up"
							}
							paperToolbarIconBtn("edit-toggle-groups", ic, lbl, lbl).OnClick(func() {
								a.setAllEditorGroupsExpanded(groups, !allOpen)
							})
						}
					}
				})
			})

			ui.DynamicOn(func() bool {
				a.trackUI()
				return a.store.ScriptCount() == 0
			}, func(emptyStore bool) {
				if emptyStore {
					a.emptyComponentLibrary()
				}
			})
			ui.DynamicOn(func() bool {
				a.trackUI()
				return a.store.ScriptCount() > 0 && len(a.categorizeScripts(a.filteredComponents())) == 0
			}, func(noMatch bool) {
				if noMatch {
					card().Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(14)).Children(func() {
							empty("search", tr("没有匹配的组件"), "")
							btn(tr("重置筛选")).Key("edit-reset-filter").OnClick(func() {
								a.editorSearch = ""
								searchSig.Set("")
								a.editorKind = 0
								a.bump()
							})
						})
					})
				}
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.For(func() []string {
					a.trackUI()
					if a.store.ScriptCount() == 0 {
						return nil
					}
					groups := a.categorizeScripts(a.filteredComponents())
					keys := make([]string, 0, len(groups))
					for _, g := range groups {
						keys = append(keys, g.key)
					}
					return keys
				}, func(k string) string { return k }, func(groupKey string) {
					a.editorGroupSection(c, groupKey)
				})
			})
		})
		ui.ContextMenuBase(scrollEl, dirMenuSig).Popup(func(panel ui.Element) {
			paperPopoverPanel(p, panel, 204).Children(func() {
				closeDirMenu := func() {
					dirMenuSig.Set(false)
				}
				ui.Dynamic(func() {
					a.trackUI()
					paperMenuRow("", lucideFilePlus2(), tr("新建组件"), false, false).OnClick(func() {
						closeDirMenu()
						a.openComponentCreator()
					})
					paperMenuRow("upload", nil, tr("导入脚本 / .bar"), false, false).OnClick(func() {
						closeDirMenu()
						a.homeImportErr = ""
						a.homeImportOpen = true
						a.bump()
					})
					groups := a.categorizeScripts(a.filteredComponents())
					if len(groups) > 0 && strings.TrimSpace(a.editorSearch) == "" {
						paperMenuDivider(p)
						allOpen := a.allEditorGroupsExpanded(groups)
						lbl, ic := tr("全部展开"), "chevrons-up-down"
						if allOpen {
							lbl, ic = tr("全部收起"), "chevrons-down-up"
						}
						paperMenuRow(ic, nil, lbl, false, false).OnClick(func() {
							closeDirMenu()
							a.setAllEditorGroupsExpanded(groups, !allOpen)
						})
					}
					if strings.TrimSpace(a.editorSearch) != "" || a.editorKind != 0 {
						paperMenuDivider(p)
						paperMenuRow("rotate-ccw", nil, tr("重置筛选"), false, false).OnClick(func() {
							closeDirMenu()
							a.editorSearch = ""
							searchSig.Set("")
							a.editorKind = 0
							a.bump()
						})
					}
				})
			})
		})
	})
}

func (a *app) editorGroupSection(c *ui.Context, groupKey string) {
	p := pal()
	openSig := a.editorGroupOpenSignal(groupKey)
	ui.Watch(func() string {
		a.trackUI()
		return strings.TrimSpace(a.editorSearch)
	}, func(query, _ string) {
		if query != "" {
			openSig.Set(true)
		}
	})
	disc := ui.CollapsibleBase(openSig)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		disc.Trigger.Key("ecat:"+groupKey).Style(
			s.Width(s.Fill), s.Padding(5, 8), s.Radius(radControl),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline),
			s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.hover)),
		).Children(func() {
			ui.Dynamic(func() {
				ui.Icon(icon("chevron-right")).Style(s.FontSize(12), s.TextColor(p.muted), s.Rotate(degForOpen(openSig.Get())))
				label, count := groupKey, 0
				for _, g := range a.categorizeScripts(a.filteredComponents()) {
					if g.key == groupKey {
						label, count = tr(g.label), len(g.scripts)
						break
					}
				}
				ui.Text(label).Style(s.FontSize(fsSmall), s.FontWeight(650), s.TextColor(p.text))
				ui.Textf("%d", count).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.faint))
			})
			ui.Spacer()
		})
		disc.Panel(func(panel ui.Element) {
			ui.DynamicOn(func() int {
				a.trackUI()
				if c != nil {
					if sz := c.Size().Get(); sz.Width > 0 {
						a.width, a.height = sz.Width, sz.Height
					}
				}
				avail := a.width - a.sidebarW() - padPage*2
				switch {
				case avail < 600:
					return 1
				case avail < 960:
					return 2
				default:
					return 3
				}
			}, func(cols int) {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
					ui.For(func() []string {
						a.trackUI()
						var scripts []store.Script
						for _, g := range a.categorizeScripts(a.filteredComponents()) {
							if g.key == groupKey {
								scripts = g.scripts
								break
							}
						}
						keys := make([]string, 0, (len(scripts)+cols-1)/cols)
						for i := 0; i < len(scripts); i += cols {
							end := min(i+cols, len(scripts))
							ids := make([]string, 0, end-i)
							for _, sc := range scripts[i:end] {
								ids = append(ids, sc.ID)
							}
							keys = append(keys, strings.Join(ids, "\x1f"))
						}
						return keys
					}, func(rowKey string) string { return rowKey }, func(rowKey string) {
						ids := strings.Split(rowKey, "\x1f")
						ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
							for j := 0; j < cols; j++ {
								if j >= len(ids) {
									ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
									continue
								}
								a.editorCardSlot(ids[j])
							}
						})
					})
				})
			})
		})
	})
}

func degForOpen(open bool) float32 {
	if open {
		return 90
	}
	return 0
}

func (a *app) editorGroupOpenSignal(groupKey string) *ui.Signal[bool] {
	openSig, ok := a.editorGroupSigs[groupKey]
	if !ok {
		openSig = ui.NewSignal(true)
		a.editorGroupSigs[groupKey] = openSig
	}
	return openSig
}

func (a *app) editorCardSlot(cardID string) {
	slot := ui.Row().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.Position(s.Relative))
	slot.Children(func() {
		ui.Dynamic(func() {
			a.trackUI()
			if sc, ok := a.store.Script(cardID); ok {
				a.componentGridCard(pal(), sc, a.communityWidgetMap(), a.installedCommunityMap())
			}
		})
	})
	openSig := a.contextMenuSignal("edit:" + cardID)
	ui.ContextMenuBase(slot, openSig).Popup(func(panel ui.Element) {
		p := pal()
		paperPopoverPanel(p, panel, 216).Children(func() {
			ui.Dynamic(func() {
				a.trackUI()
				if sc, ok := a.store.Script(cardID); ok {
					a.renderEditorCardMenuItems(p, sc, a.communityWidgetMap(), a.installedCommunityMap(), func() {
						openSig.Set(false)
					})
				}
			})
		})
	})
}

func (a *app) emptyComponentLibrary() {
	card().Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(14)).Children(func() {
			empty("layout-grid", tr("还没有组件"), "")
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				primaryBtn(tr("新建组件")).OnClick(a.openComponentCreator)
				btn(tr("去社区市场")).OnClick(func() { a.router.Push("/community") })
			})
		})
	})
}

func (a *app) componentGridCard(p palette, sc store.Script, marketByID map[string]community.Widget, installedByComm map[string]store.Script) {
	meta, _ := a.metaOf(sc)
	iconName := meta.Icon
	if iconName == "" {
		iconName = "puzzle"
	}
	desc := strings.TrimSpace(trMeta(meta.Description))
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil {
			iconName = barIconName(sp.Icon)
			if desc == "" {
				desc = strings.TrimSpace(trMeta(sp.Description))
			}
		}
	}
	sub := desc

	cardRad := float32(radCard - 2)
	if isMac() {
		cardRad = 0
	}
	cardAttrs := []s.Attr{
		s.Width(s.Fill), s.MinWidth(0),
		s.Padding(12, 14), s.Radius(cardRad), s.Background(p.card),
		s.BorderWidth(1), s.BorderColor(p.hairline), s.Align(s.Stretch), s.Cursor(s.CursorPointer),
	}
	if isMac() {
		cardAttrs = append(cardAttrs, s.Background(macPanel))
	} else {
		cardAttrs = append(cardAttrs, s.Hover(s.Background(p.hover), s.BorderColor(p.border)))
	}
	active := a.componentSurfaceOn(sc, "master")
	moreOpen := a.cardMenuOpen("edit-more:" + sc.ID)
	moreSig := bindBoolSig(moreOpen, func() { a.bump() })
	wrap := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.Position(s.Relative))
	wrap.Children(func() {
		b := ui.ButtonBase().Key("ecard:" + sc.ID).Label(a.scriptDisplayName(sc)).Style(cardAttrs...)
		if isMac() {
			b = macBevel(b, false)
		}
		b.OnClick(func() {
			a.router.Push(componentEditorURL(sc.ID, ""))
		})
		b.Children(func() {
			colAttrs := []s.Attr{s.Width(s.Fill), s.Gap(6)}
			if !active {
				colAttrs = append(colAttrs, s.Opacity(0.72))
			}
			ui.Column().Style(colAttrs...).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 26, 0, 0)).Children(func() {
					iconColor := p.accent
					if !active {
						iconColor = p.muted
					}
					widgetIcon(iconName, 16, iconColor).Style(s.NoShrink(true))
					titleAttrs := []s.Attr{s.FontSize(fsBody), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)}
					if !a.supported(sc) {
						titleAttrs = append(titleAttrs, s.TextColor(p.warn))
					} else if !active {
						titleAttrs = append(titleAttrs, s.TextColor(p.muted))
					}
					ui.Text(a.scriptDisplayName(sc)).Style(titleAttrs...)
				})
				if sub != "" {
					ui.Text(sub).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text(a.scriptNote(sc)).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
					_, _, isDataOnly := a.scriptDataCap(sc)
					if !active {
						chip(tr("已停用"), p.muted, p.chip)
					}
					if isDataOnly {
						chip(tr("纯数据"), p.muted, p.chip)
					} else {
						for _, outlet := range stageOutlets {
							if stageCanShow(outlet.key) && a.componentSurfaceOn(sc, outlet.key) && a.componentSurfaceReason(sc, outlet.key) == "" {
								chip(tr(outlet.label), p.muted, p.chip)
							}
						}
						if sc.IsTable() {
							chip(tr("数据表"), p.muted, p.chip)
						}
					}
					if sc.CommunityID != "" {
						if w, ok := marketByID[sc.CommunityID]; ok {
							st, _, _ := a.communityWidgetState(w, installedByComm)
							switch st {
							case commStatusUpdateAvailable:
								chip(tr("可更新"), p.warn, p.warn.Alpha(0.18))
							case commStatusUpdating:
								chip(tr("更新中…"), p.accent, p.accentSoft)
							}
						}
					}
				})
			})
		})
		moreTip := fmt.Sprintf(tr("更多操作：%s"), a.scriptDisplayName(sc))
		moreAttrs := []s.Attr{
			s.Position(s.Absolute), s.Top(8), s.Right(8),
			s.Width(24), s.Height(24), s.Radius(radControl),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		}
		if isMac() {
			moreAttrs = append(moreAttrs, s.Radius(0), s.Background(macFace), s.Hover(s.Background(macWhite)))
		} else {
			moreAttrs = append(moreAttrs, s.Hover(s.Background(p.chip)))
		}
		moreBtn := ui.ButtonBase().Key("ecard-more:" + sc.ID).Label(moreTip).Tooltip(moreTip).Style(moreAttrs...)
		moreBtn.Children(func() {
			ui.Icon(barMoreSVG).Style(s.FontSize(14), s.TextColor(p.muted))
		}).OnClick(func() {
			*moreOpen = !*moreOpen
			moreSig.Set(*moreOpen)
			a.bump()
		})
		ui.PopoverBase(moreBtn, moreSig, func(panel ui.Element) {
			paperPopoverPanel(p, panel, 216).Children(func() {
				a.renderEditorCardMenuItems(p, sc, marketByID, installedByComm, func() {
					*moreOpen = false
					moreSig.Set(false)
				})
			})
		})
	})
}

func (a *app) renderEditorCardMenuItems(p palette, sc store.Script, marketByID map[string]community.Widget, installedByComm map[string]store.Script, closeMenu func()) {
	c := ui.Current()
	item := func(iconName string, svg *ui.SVG, label string, checked, danger bool, onClick func()) {
		paperMenuRow(iconName, svg, label, checked, danger).OnClick(func() {
			closeMenu()
			onClick()
			a.bump()
		})
	}
	divider := func() {
		paperMenuDivider(p)
	}

	// Group 1: Open & Edit
	item("pencil-line", nil, tr("编辑"), false, false, func() {
		a.openEditor(sc.ID)
		a.editorRouteID = sc.ID
		a.router.Push("/edit/" + sc.ID)
	})
	if ok, _, _, menuLabel, _ := a.detailEntryMeta(sc); ok {
		item("", lucideExternalLink(), menuLabel, false, false, func() {
			a.router.Push("/full/" + sc.ID)
		})
	}
	if !sc.IsTable() {
		item("code-2", nil, tr("编辑源码"), false, false, func() {
			a.router.Push(componentEditorURL(sc.ID, "source"))
		})
	}
	if decl, _, _ := a.scriptDataCap(sc); decl != nil {
		item("", lucideDatabase(), tr("在数据工厂中打开"), false, false, func() {
			a.router.Push(componentEditorURL(sc.ID, "data"))
		})
	}

	// Group 2: Runtime
	divider()
	enabled := a.componentSurfaceOn(sc, "master")
	item("power", nil, tr("启用组件"), enabled, false, func() {
		a.setComponentSurface(sc, "master", !enabled)
	})
	if !sc.IsTable() && enabled {
		item("refresh-cw", nil, tr("立即刷新"), false, false, func() {
			if sc.IsBar() {
				a.refreshBar(sc.ID)
			} else {
				a.refreshScript(sc)
			}
		})
	}

	// Group 3: Placements
	hasHome := a.componentSurfaceReason(sc, "home") == ""
	hasMenu := a.componentSurfaceReason(sc, "menubar") == ""
	hasDesktop := a.componentSurfaceReason(sc, "desktop") == ""
	if hasHome || hasMenu || hasDesktop {
		divider()
	}
	if hasHome {
		on := a.componentSurfaceOn(sc, "home")
		item("layout-grid", nil, tr("显示在总览"), on, false, func() { a.setComponentSurface(sc, "home", !on) })
	}
	if hasMenu {
		inBar := a.componentSurfaceOn(sc, "menubar")
		item("", barMenuBarSVG, tr("在菜单栏显示"), inBar, false, func() {
			a.setComponentSurface(sc, "menubar", !inBar)
		})
	}
	if hasDesktop {
		deskOn := a.componentSurfaceOn(sc, "desktop")
		item("", desktopPinSVG, tr("固定到桌面"), deskOn, false, func() {
			a.setComponentSurface(sc, "desktop", !deskOn)
		})
	}

	// Group 4: Community / SBA & Export (deduplicated)
	divider()
	if sc.CommunityID != "" {
		if w, ok := marketByID[sc.CommunityID]; ok {
			if st, _, _ := a.communityWidgetState(w, installedByComm); st == commStatusUpdateAvailable {
				item("arrow-up-circle", nil, tr("立即更新"), false, false, func() {
					a.installCommunityWidget(w)
				})
			}
		}
		item("users", nil, tr("在社区中查看"), false, false, func() {
			a.openCommunityDetailPage(sc.CommunityID)
		})
	}
	if sc.SBAPrevious != "" {
		item("rotate-ccw", nil, tr("回退到上一版"), false, false, func() {
			if err := a.rollbackInstalledSBA(sc); err != nil {
				a.pushToast(tr("回退失败：")+err.Error(), "", "error", "", nil)
				return
			}
			a.pushToast(tr("已回退到上一版"), a.scriptDisplayName(sc), "success", "", nil)
		})
	}
	if sba.IsModule(sc.Source) {
		item("package", nil, componentExportLabel(sc), false, false, func() { a.exportComponent(sc) })
	}
	if sc.SBAPackage != "" && !isMobile() {
		item("download", nil, tr("导出安装时的原包 (.sba)"), false, false, func() {
			a.exportInstalledSBA(sc, false)
		})
	} else if !sba.IsModule(sc.Source) {
		item("download", nil, tr("导出"), false, false, func() {
			a.exportComponent(sc)
		})
	}

	// Group 5: Maintenance & Danger
	divider()
	item("eraser", nil, tr("清理缓存"), false, false, func() {
		if err := a.clearComponentCache(sc); err != nil {
			a.pushToast(tr("清除失败：")+err.Error(), "", "error", "", nil)
		} else {
			a.pushToast(tr("已清理组件缓存"), "", "success", "", nil)
		}
	})
	item("copy", nil, tr("复制"), false, false, func() {
		a.openEditor(sc.ID)
		a.duplicateDraft()
		c.Toast(tr("已复制"))
	})
	if a.canRestoreBuiltin(sc) {
		item("rotate-ccw", nil, tr("还原"), false, false, func() {
			if a.restoreComponent(sc) {
				c.Toast(tr("已还原"))
			}
		})
	}
	if a.canDelete(sc) {
		item("trash-2", nil, tr("删除组件"), false, true, func() {
			// Through the same confirmation as every other delete: the
			// old one deleted at once and left the menu bar, the home
			// views and the caches pointing at a script that was gone.
			a.askDelete(sc)
		})
	}
}
