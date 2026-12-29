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
	"scriptboard/src/internal/store"
)

func (a *app) componentStorageAndCommunityRow(sc store.Script) {
	if sc.ID == "" {
		return
	}
	p := pal()
	cacheBytes := a.componentCacheSize(sc)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8, 10), s.Radius(radControl), s.Background(p.chip.Alpha(0.55))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(fmt.Sprintf(tr("组件缓存：%s"), formatBytes(cacheBytes))).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Grow(1))
			btn(tr("清理组件缓存")).OnClick(func() {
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
				ver := a.localCommunityVersion(sc)
				lbl := tr("来自社区")
				if ver != "" {
					lbl = fmt.Sprintf(tr("来自社区 · v%s"), ver)
				}
				ui.Text(lbl).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Grow(1))
				if w, ok := marketByID[sc.CommunityID]; ok {
					st, _, _ := a.communityWidgetState(w, installedByComm)
					switch st {
					case commStatusUpdating:
						chip(tr("更新中…"), p.accent, p.accentSoft)
					case commStatusUpdateAvailable:
						primaryBtn(tr("立即更新")).OnClick(func() {
							a.installCommunityWidget(w)
						})
					case commStatusUpToDate:
						chip(tr("已最新"), p.down, p.down.Alpha(0.14))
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
	a.editorMoreOpen = false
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
	a.visual.tplOpen = true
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
		case 4:
			if decl, _, _ := a.scriptDataCap(sc); decl == nil {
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
		a.pageFullTracked("edit:list", false, func() {
			// On desktop, the fused traffic-light top control bar owns the page title,
			// component count, + Script / + Table / + .bar / Import actions, and (on
			// wide windows) kind filter tabs.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
				textInput(&a.editorSearch, tr("搜索组件…"), func() { a.bump() }).Style(s.Width(280))
				ui.Text(tr("点击任意组件打开组件设置")).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.NoWrap(true))
				ui.Spacer()
				ui.Dynamic(func() {
					a.trackUI()
					if c != nil {
						if sz := c.Size().Get(); sz.Width > 0 {
							a.width, a.height = sz.Width, sz.Height
						}
					}
					if a.width < 1120 {
						choose(&a.editorKind, func() { a.bump() }, tr("全部"), tr("脚本"), tr("数据表"), ".bar", tr("数据"))
					}
				})
			})

			ui.Dynamic(func() {
				a.trackUI()
				if c != nil {
					if sz := c.Size().Get(); sz.Width > 0 {
						a.width, a.height = sz.Width, sz.Height
					}
				}
				filtered := a.filteredComponents()
				groups := a.categorizeScripts(filtered)
				marketByID := a.communityWidgetMap()
				installedByComm := a.installedCommunityMap()

				a.transferPanel()

				if len(groups) == 0 {
					card().Children(func() {
						empty("search", tr("没有匹配的组件"), tr("点击任意组件打开组件设置"))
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

				ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
					for _, g := range groups {
						g := g
						openPtr := catOpenPtr(&a.editorCatOpen, g.key, true)
						if strings.TrimSpace(a.editorSearch) != "" {
							always := true
							openPtr = &always
						}
						openSig := bindBoolSig(openPtr, func() { a.bump() })
						disc := ui.CollapsibleBase(openSig)
						disc.Trigger.Key("ecat:"+g.key).Style(
							s.Width(s.Fill), s.Padding(5, 8), s.Radius(radControl),
							s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline),
							s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer),
							s.Hover(s.Background(p.hover)),
						).Children(func() {
							deg := float32(0)
							if openSig.Peek() {
								deg = 90
							}
							ui.Icon(icon("chevron-right")).Style(s.FontSize(12), s.TextColor(p.muted), s.Rotate(deg))
							ui.Text(tr(g.label)).Style(s.FontSize(fsSmall), s.FontWeight(650), s.TextColor(p.text))
							ui.Textf("%d", len(g.scripts)).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.faint))
							ui.Spacer()
						})
						disc.Panel(func(panel ui.Element) {
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
								for i := 0; i < len(g.scripts); i += cols {
									i := i
									ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
										for j := 0; j < cols; j++ {
											if i+j < len(g.scripts) {
												a.componentGridCard(p, g.scripts[i+j], marketByID, installedByComm)
											} else {
												ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
											}
										}
									})
								}
							})
						})
					}
				})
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
	if sub == "" {
		sub = a.scriptNote(sc)
	}

	cardRad := float32(radCard - 2)
	if isMac() {
		cardRad = 0
	}
	cardAttrs := []s.Attr{
		s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0),
		s.Padding(12, 14), s.Radius(cardRad), s.Background(p.card),
		s.BorderWidth(1), s.BorderColor(p.hairline), s.Align(s.Stretch), s.Cursor(s.CursorPointer),
	}
	if isMac() {
		cardAttrs = append(cardAttrs, s.Background(macPanel))
	} else {
		cardAttrs = append(cardAttrs, s.Hover(s.Background(p.hover), s.BorderColor(p.border)))
	}
	b := ui.ButtonBase().Key("ecard:" + sc.ID).Style(cardAttrs...)
	if isMac() {
		b = macBevel(b, false)
	}
	b.OnClick(func() {
		a.openEditor(sc.ID)
		a.editorRouteID = sc.ID
		a.router.Push("/edit/" + sc.ID)
		a.bump()
	})
	el := b.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				widgetIcon(iconName, 16, p.accent).Style(s.NoShrink(true))
				titleAttrs := []s.Attr{s.FontSize(fsBody), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)}
				if !a.supported(sc) {
					titleAttrs = append(titleAttrs, s.TextColor(p.warn))
				}
				ui.Text(a.scriptDisplayName(sc)).Style(titleAttrs...)
				ui.Icon(icon("chevron-right")).Style(s.FontSize(14), s.TextColor(p.faint), s.NoShrink(true))
			})
			ui.Text(sub).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				ui.Text(a.scriptNote(sc)).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
				decl, hasUI, isDataOnly := a.scriptDataCap(sc)
				if isDataOnly {
					chip(tr("纯数据"), p.accent, p.accentSoft)
				} else {
					if sc.Home && a.supportsCard(sc) {
						chip(tr("首页"), p.down, p.down.Alpha(0.11))
					}
					if sc.IsBar() {
						chip(".bar", p.accent, p.accentSoft)
						if hasDetail, _, _ := a.barDetailInfo(sc); hasDetail {
							chip(tr("详情页"), p.down, p.down.Alpha(0.11))
						}
						if a.componentInMenuBar(sc) {
							chip(tr("菜单栏"), p.accent, p.accentSoft)
						}
					} else if meta.Menubar && !isMobile() && a.supported(sc) {
						fg, bg := p.muted, p.chip
						if a.menuBarOn(sc.ID) {
							fg, bg = p.accent, p.accentSoft
						}
						chip(tr("菜单栏"), fg, bg)
					} else if sc.IsTable() {
						chip(tr("数据表"), p.muted, p.chip)
					}
					if decl != nil && hasUI {
						chip(tr("数据接口"), p.muted, p.chip)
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
						default:
							chip(tr("已最新"), p.muted, p.chip)
						}
					} else {
						chip(tr("社区"), p.muted, p.chip)
					}
				}
			})
		})
	})
	a.editorCardContextMenu(sc, meta, el, marketByID, installedByComm)
}

func (a *app) editorCardContextMenu(sc store.Script, meta engine.Meta, el ui.Element, marketByID map[string]community.Widget, installedByComm map[string]store.Script) {
	c := ui.Current()
	p := pal()
	open := a.cardMenuOpen("edit:" + sc.ID)
	openSig := bindBoolSig(open, func() { a.bump() })
	item := func(label string, checked bool, onClick func()) {
		var row ui.Element
		if isMac() {
			row = btn(label)
		} else {
			row = popoverMenuRow(label, checked, false)
		}
		row.OnClick(func() {
			*open = false
			openSig.Set(false)
			onClick()
			a.bump()
		})
	}
	ui.ContextMenuBase(el, openSig).Popup(func(panel ui.Element) {
		pop := paperPopoverPanel(p, panel, 176)
		pop.Children(func() {
			item(tr("编辑"), false, func() {
				a.openEditor(sc.ID)
				a.editorRouteID = sc.ID
				a.router.Push("/edit/" + sc.ID)
			})
			if ok, _, _, menuLabel, _ := a.detailEntryMeta(sc); ok {
				item(menuLabel, false, func() {
					a.router.Push("/full/" + sc.ID)
				})
			}
			if !sc.IsTable() {
				item(tr("编辑源码"), false, func() {
					a.openEditor(sc.ID)
					if sc.IsBar() {
						a.barDetailTab = 1
					} else {
						a.editMode = 1
					}
					a.editorRouteID = sc.ID
					a.router.Push("/edit/" + sc.ID)
				})
			}
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
			if a.supportsCard(sc) {
				item(tr("显示在总览"), sc.Home, func() {
					a.toggleScriptHome(sc)
				})
			}
			if (sc.IsBar() || meta.Menubar) && a.supported(sc) && !isMobile() {
				// Checked means "in the menu bar" — the same state the menu
				// manager and the card show. It used to count the sidebars too,
				// so unchecking it also switched off places it never showed.
				inBar := a.componentInMenuBar(sc)
				item(tr("在菜单栏显示"), inBar, func() {
					a.setComponentInMenuBar(sc, !inBar)
				})
				item(tr("在菜单管理中配置"), false, func() {
					a.router.Push("/bar/" + sc.ID)
				})
			}
			if decl, _, _ := a.scriptDataCap(sc); decl != nil {
				item(tr("在数据工厂中打开"), false, func() {
					a.setBarStageMode(sc.ID, 1)
					a.router.Push("/bar/" + sc.ID)
				})
			}
			if sc.CommunityID != "" {
				if w, ok := marketByID[sc.CommunityID]; ok {
					if st, _, _ := a.communityWidgetState(w, installedByComm); st == commStatusUpdateAvailable {
						item(tr("立即更新"), false, func() {
							a.installCommunityWidget(w)
						})
					}
				}
				item(tr("在社区中查看"), false, func() {
					a.openCommunityDetailPage(sc.CommunityID)
				})
			}
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
			item(tr("复制"), false, func() {
				a.openEditor(sc.ID)
				a.duplicateDraft()
				c.Toast(tr("已复制"))
			})
			item(tr("导出"), false, func() {
				a.exportComponent(sc)
			})
			if a.originOf(sc) == store.OriginBuiltin && !sc.IsBar() && !sc.IsTable() {
				item(tr("还原"), false, func() {
					a.openEditor(sc.ID)
					a.restoreDraft()
					c.Toast(tr("已还原"))
				})
			}
			if a.canDelete(sc) {
				item(tr("删除组件"), false, func() {
					// Through the same confirmation as every other delete: the
					// old one deleted at once and left the menu bar, the home
					// views and the caches pointing at a script that was gone.
					a.askDelete(sc)
				})
			}
		})
	})
}

// componentDetailPage is /edit/{id}: a dedicated settings and live preview
// workspace for a single script, data table, or .bar component.
func (a *app) componentDetailPage(compact bool) {
	type detailShellKey struct {
		skin              string
		mode              string
		lang              string
		compact           bool
		id                string
		isBar             bool
		isTable           bool
		isDataOnly        bool
		editMode          int
		barDetailTab      int
		editTab           int
		editorPreviewData bool
	}
	c := ui.Current()
	ui.DynamicOn(func() detailShellKey {
		a.trackUI()
		if c != nil {
			if sz := c.Size().Get(); sz.Width > 0 {
				a.width, a.height = sz.Width, sz.Height
			}
		}
		_, _, isDataOnly := a.scriptDataCap(a.draft)
		return detailShellKey{
			skin:              skinSig.Get(),
			mode:              themeModeSig.Get(),
			lang:              langSig.Get(),
			compact:           compact,
			id:                a.draft.ID,
			isBar:             a.draft.IsBar(),
			isTable:           a.draft.IsTable(),
			isDataOnly:        isDataOnly,
			editMode:          a.editMode,
			barDetailTab:      a.barDetailTab,
			editTab:           a.editTab,
			editorPreviewData: a.editorPreviewData,
		}
	}, func(k detailShellKey) {
		a.componentDetailShell(k.compact)
	})
}

func (a *app) componentDetailShell(compact bool) {
	p := pal()
	if a.draft.ID == "" {
		a.pageTracked("edit:empty", compact, func() {
			ui.Dynamic(func() {
				a.trackUI()
				header(tr("组件设置"), "", nil)
				card().Children(func() {
					empty("pencil-line", tr("找不到组件"), tr("点击任意组件打开详情设置"))
					ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Padding(8, 0, 0, 0)).Children(func() {
						primaryBtn(tr("返回组件管理")).OnClick(func() {
							a.router.Replace("/edit")
							a.bump()
						})
					})
				})
			})
		})
		return
	}

	useTopBar := !compact

	renderBarDetailFormSplit := func() {
		codeRows := max(26, int((a.height-195)/17))
		if compact {
			codeRows = 16
		}
		tabs := []string{tr("基本设置"), tr("源码")}
		if compact {
			tabs = []string{tr("基本设置"), tr("源码"), tr("预览")}
		}
		if a.barDetailTab >= len(tabs) {
			a.barDetailTab = 0
		}
		ui.Dynamic(func() {
			a.trackUI()
			cp := pal()
			barSpec, _, _, barInstErr := a.barEditorSnapshot(a.draft, a.barPreviewTheme)
			if useTopBar {
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					sectionTitle(tr("编辑组件"))
					ui.Spacer()
					choose(&a.barDetailTab, func() { a.bump() }, tabs...)
				})
			} else {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					sectionTitle(tr("组件设置"))
					if a.draftDirty() {
						chip(tr("未保存"), cp.warn, cp.warn.Alpha(0.14))
					}
					ui.Spacer()
					a.editorTopBarActions(cp)
				})
				if a.status != "" {
					ui.Text(a.status).Style(s.FontSize(fsTiny), s.TextColor(cp.muted))
				}
				choose(&a.barDetailTab, func() { a.bump() }, tabs...)
			}
			a.transferPanel()
			if barInstErr != nil {
				ui.Text(barInstErr.Error()).Style(s.FontSize(fsSmall), s.TextColor(cp.up))
			}
			a.specInfoAlerts(a.draft)
			if a.barDetailTab == 0 {
				if desc := strings.TrimSpace(barSpec.Description); desc != "" {
					hint(desc)
				}
			}
		})

		switch a.barDetailTab {
		case 1:
			field(tr("源码"), tr(".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本"), func() {
				textArea(&a.draft.Source, "", codeRows).Key("edit-bar-src:"+a.draft.ID).Style(s.Font("monospace"), s.FontSize(fsSmall))
			})
		case 2:
			if compact {
				ui.Dynamic(func() {
					a.trackBarUI()
					_, _, barSnap, _ := a.barEditorSnapshot(a.draft, a.barPreviewTheme)
					a.barCardPreviewStage(pal(), a.draft, barSnap, true)
				})
			}
		default:
			field(tr("名称"), "", func() {
				textInput(&a.draft.Name, tr("组件名称")).Key("edit-bar-name:" + a.draft.ID)
			})
			ui.Dynamic(func() {
				a.trackUI()
				if a.supportsCard(a.draft) {
					homeSwitch(&a.draft.Home, func() { a.bump() })
				}
				pl := a.barPlacement(a.draft.ID)
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text(tr("启用组件")).Style(s.FontSize(fsBody), s.Grow(1))
					enabled := pl.Enabled
					sw(&enabled, func() {
						pl.Enabled = enabled
						a.setBarPlacement(a.draft.ID, pl)
						a.bump()
					})
				})
				a.componentStorageAndCommunityRow(a.draft)
			})
			a.barInspectorSections(a.draft.ID, true)
		}
	}

	draft := func() {
		if a.draft.IsBar() {
			renderBarDetailFormSplit()
			return
		}
		codeRows := max(26, int((a.height-195)/17))
		if compact {
			codeRows = 16
		}
		if decl, _, isDataOnly := a.scriptDataCap(a.draft); isDataOnly && decl != nil {
			if useTopBar {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					sectionTitle(tr("纯数据组件"))
					chip(fmt.Sprintf(tr("%d 个操作"), len(decl.Operations)), p.accent, p.accentSoft)
					ui.Spacer()
					btn(tr("在工作台打开")).OnClick(func() {
						a.setBarStageMode(a.draft.ID, 1)
						a.router.Push("/bar/" + a.draft.ID)
					})
				})
			} else {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					sectionTitle(tr("纯数据组件"))
					if a.draftDirty() {
						chip(tr("未保存"), p.warn, p.warn.Alpha(0.14))
					}
					ui.Spacer()
					a.editorTopBarActions(p)
				})
			}
			a.transferPanel()
			field(tr("名称"), "", func() {
				textInput(&a.draft.Name, tr("组件名称")).Key("edit-data-name:" + a.draft.ID)
			})
			field(tr("源码"), tr("ES 模块：导出 data() 与操作函数；可选声明 inspect 定制缓存指标与条目筛选"), func() {
				textArea(&a.draft.Source, "", codeRows).Key("edit-data-src:"+a.draft.ID).Style(s.Font("monospace"), s.FontSize(fsSmall))
			})
			return
		}
		draftMeta, draftMetaErr := a.metaOf(a.draft)
		if useTopBar {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				sectionTitle(tr("编辑脚本"))
				ui.Spacer()
				choose(&a.editMode, func() {
					a.invalidate(draftKey)
					a.bump()
				}, tr("可视化"), tr("源码"))
			})
		} else {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				sectionTitle(tr("编辑脚本"))
				if a.draftDirty() {
					chip(tr("未保存"), p.warn, p.warn.Alpha(0.14))
				}
				ui.Spacer()
				a.editorTopBarActions(p)
			})
			if a.status != "" {
				ui.Text(a.status).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			}
			choose(&a.editMode, func() {
				a.invalidate(draftKey)
				a.bump()
			}, tr("可视化"), tr("源码"))
		}
		a.transferPanel()
		a.specInfoAlerts(a.draft)
		if a.editMode == 0 {
			a.specSummaryCaption(a.draft)
			a.componentStorageAndCommunityRow(a.draft)
			a.visualScriptEditor(compact, draftMeta, draftMetaErr)
		} else {
			field(tr("源码"), tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里"), func() {
				textArea(&a.draft.Source, "", codeRows).Style(s.Font("monospace"), s.FontSize(fsSmall))
			})
		}
	}

	renderScriptPreviewHeader := func(meta engine.Meta, err error) {
		if a.visual.previewSize >= 2 && (err != nil || !meta.Menubar) {
			a.visual.previewSize = 0
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			sectionTitle(tr("预览"))
			ui.Spacer()
			if err == nil && meta.Menubar {
				choose(&a.visual.previewSize, func() { a.bump() }, tr("中卡"), tr("大卡"), tr("菜单面板"), tr("双览"))
			} else {
				choose(&a.visual.previewSize, func() { a.bump() }, tr("中卡"), tr("大卡"))
			}
		})
		if err != nil {
			ui.Text(err.Error()).Style(s.FontSize(fsSmall), s.TextColor(pal().up))
			return
		}
		idx, _ := a.viewOf(draftKey, meta.Dims)
		a.dimRow(idx, meta.Dims)
	}

	renderScriptPreviewBody := func(meta engine.Meta, st *runState) {
		cp := pal()
		renderMenuPreview := func(showEntries bool) {
			sum := a.resolveScriptMenuBar(a.draft, meta, st)
			iconName := meta.Icon
			if st.res.Icon != "" {
				iconName = st.res.Icon
			}
			renderTrayPreviewBar(cp, iconName, sum.Title, sum.Tooltip, sum.Degraded, sum.RefreshSec)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Spacer()
				a.barThemeSwitcher(cp)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(4, 0)).Children(func() {
				a.renderScriptMenuCard(a.draft, st, meta, barThemeFor(a.barPreviewTheme), false)
			})
			if showEntries {
				renderMenuEntriesPreview(cp, sum.Entries)
			}
		}

		renderCardPreview := func(pSize int, pHeight float32, pLimit int) {
			switch {
			case st.loading:
				ui.Text(tr("运行中…")).Style(s.TextColor(cp.muted))
			case st.err != nil:
				ui.Text(st.err.Error()).Style(s.FontSize(fsSmall), s.TextColor(cp.up))
			default:
				_, hasPB := progressBarOf(st.res)
				if isCalendar(st.res.Chart) {
					a.calendarPreview(a.selOf(draftKey), 280)
				} else {
					selfHero := isSelfHeroResult(nil, st.res, pSize)
					if st.res.Title != "" && !selfHero {
						ui.Text(st.res.Title).Style(s.FontSize(fsSmall), s.TextColor(cp.muted))
					}
					if !selfHero && (st.res.Big != "" || (!hasPB && isPlotChart(st.res.Chart))) {
						ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
							if st.res.Big != "" {
								ui.Text(st.res.Big).Style(s.FontSize(36), s.FontWeight(300), s.LetterSpacing(-1.5), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"))
							}
							if !hasPB && isPlotChart(st.res.Chart) {
								if cs := summarize(st.res.Chart); cs.ok {
									deltaChip(cs.pct)
								}
							}
						})
					}
					if st.res.Sub != "" && !selfHero {
						ui.Text(st.res.Sub).Style(s.FontSize(fsSmall), s.TextColor(cp.muted))
					}
					comp, viewRes, subStyle := resolveComponent(st.res, "")
					if comp != nil {
						comp.RenderCard(ComponentRenderReq{
							App: a, Script: a.draft, Result: viewRes, Style: subStyle,
							Size: pSize, Width: 332, Height: pHeight, Limit: pLimit, Selected: a.selOf(draftKey), Now: a.now(),
						})
						if pSize >= 2 && comp.Spec().Capabilities.HasDetail {
							Detail(viewRes.Chart, a.selOf(draftKey))
						}
					}
					if len(st.res.Stats) > 0 {
						cardStats(st.res.Stats)
					}
					if st.res.Pager != nil {
						a.renderCardPager(cp, a.draft, *st.res.Pager)
					}
					if len(st.res.Actions) > 0 {
						a.renderCardActions(cp, a.draft, st.res.Actions, nil, st.res.Pager)
					}
				}
				for _, line := range st.res.Lines {
					ui.Text(line).Style(s.FontSize(fsTiny), s.TextColor(cp.muted))
				}
				for _, l := range st.res.Logs {
					ui.Text("log: "+l).Style(s.FontSize(fsTiny), s.TextColor(cp.muted))
				}
			}
		}

		if a.visual.previewSize == 2 && meta.Menubar {
			renderMenuPreview(true)
			return
		}
		if a.visual.previewSize == 3 && meta.Menubar {
			ui.Text(tr("首页卡片样式")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(cp.muted))
			renderCardPreview(1, 110, 3)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cp.hairline))
			ui.Text(tr("菜单栏样式")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(cp.muted))
			renderMenuPreview(false)
			return
		}
		pSize, pHeight, pLimit := 1, float32(120), 3
		if a.visual.previewSize == 1 {
			pSize, pHeight, pLimit = 2, 185, 0
		}
		renderCardPreview(pSize, pHeight, pLimit)
	}

	preview := func() {
		if a.draft.IsBar() {
			_, _, barSnap, _ := a.barEditorSnapshot(a.draft, a.barPreviewTheme)
			a.barCardPreviewStage(pal(), a.draft, barSnap, compact)
			return
		}
		meta, err := a.metaOf(a.draft)
		renderScriptPreviewHeader(meta, err)
		if err != nil {
			return
		}
		_, vals := a.viewOf(draftKey, meta.Dims)
		st := a.ensure(a.runKeyOf(draftKey, a.draft, meta, vals), a.draft, vals)
		a.varRow(a.draft, meta)
		renderScriptPreviewBody(meta, st)
	}

	// A data table is edited as a table; a script or .bar widget, as settings + source.
	if a.editorFormPercent <= 0 {
		a.editorFormPercent = 64
	}
	form := draft
	if a.draft.IsTable() {
		form = func() {
			avail := a.width - a.sidebarW() - 32
			gridW := avail*float32(a.editorFormPercent)/100 - 72
			if compact {
				gridW = a.width - 32 - 32 - 32
			}
			a.tableForm(compact, gridW)
		}
	}

	if compact {
		if a.draft.IsBar() {
			a.pageTracked(fmt.Sprintf("edit:bar:%s:%d", a.draft.ID, a.barDetailTab), true, func() {
				ui.Dynamic(func() {
					a.trackUI()
					subheader(a, tr(a.draft.Name), a.scriptNote(a.draft), nil)
				})
				card().Style(s.Padding(14), s.Gap(gapItem)).Children(renderBarDetailFormSplit)
			})
			return
		}
		a.phoneEditor(preview)
		return
	}

	renderPreviewStageSplit := func() {
		decl, hasUI, isDataOnly := a.scriptDataCap(a.draft)
		if isDataOnly && decl != nil {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricDataStage(pal(), a.draft, decl, false)
			})
			return
		}
		if decl != nil && hasUI {
			pvIdx := 0
			if a.editorPreviewData {
				pvIdx = 1
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(tr("调试视图")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted))
				ui.Spacer()
				paperSegmented(&pvIdx, func() {
					a.editorPreviewData = pvIdx == 1
					a.bump()
				}, tr("视觉预览"), tr("数据工厂"))
			})
			if a.editorPreviewData {
				ui.Dynamic(func() {
					a.trackUI()
					a.fabricDataStage(pal(), a.draft, decl, false)
				})
				return
			}
		}
		if a.draft.IsBar() {
			ui.Dynamic(func() {
				a.trackBarUI()
				preview()
			})
			return
		}
		card().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
			type previewVarsKey struct {
				skin   string
				mode   string
				lang   string
				id     string
				schema string
			}
			ui.Dynamic(func() {
				a.trackUI()
				meta, err := a.metaOf(a.draft)
				renderScriptPreviewHeader(meta, err)
			})

			ui.DynamicOn(func() previewVarsKey {
				a.trackUI()
				meta, err := a.metaOf(a.draft)
				k := previewVarsKey{
					skin: skinSig.Get(),
					mode: themeModeSig.Get(),
					lang: langSig.Get(),
					id:   a.draft.ID,
				}
				if err == nil {
					k.schema = varsSchemaKey(meta.Vars)
				}
				return k
			}, func(k previewVarsKey) {
				if k.schema == "" {
					return
				}
				meta, err := a.metaOf(a.draft)
				if err == nil && len(meta.Vars) > 0 {
					a.varRow(a.draft, meta)
				}
			})

			ui.Dynamic(func() {
				a.trackUI()
				meta, err := a.metaOf(a.draft)
				if err != nil {
					return
				}
				_, vals := a.viewOf(draftKey, meta.Dims)
				st := a.ensure(a.runKeyOf(draftKey, a.draft, meta, vals), a.draft, vals)
				renderScriptPreviewBody(meta, st)
			})
		})
	}

	formScroll := a.scrollState(fmt.Sprintf("edit:form:%s:%d:%d", a.draft.ID, a.editMode, a.barDetailTab))
	previewScroll := a.scrollState("edit:preview:" + a.draft.ID)
	splitSig := bindFloat32Sig(&a.editorFormPercent, nil)
	renderFormBody := func() {
		if a.draft.IsBar() {
			form()
			return
		}
		ui.Dynamic(func() {
			a.trackUI()
			form()
		})
	}
	if isMac() {
		formPane := func() {
			ui.ScrollView().TrackScroll(formScroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				card().Style(s.Padding(20), s.Gap(gapItem)).Children(renderFormBody)
			})
		}
		previewPane := func() {
			ui.ScrollView().TrackScroll(previewScroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(16)).Children(renderPreviewStageSplit)
			})
		}
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(16)).Children(func() {
			ui.SplitPercent(splitSig, formPane, previewPane).Reset(64).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		return
	}

	formPane := func() {
		ui.ScrollView().TrackScroll(formScroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(gapItem)).Children(renderFormBody)
		})
	}
	previewPane := func() {
		ui.ScrollView().TrackScroll(previewScroll).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.sidebar), s.BorderColor(p.hairline), s.BorderWidth(0, 0, 0, 1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(18, 16), s.Gap(12)).Children(renderPreviewStageSplit)
		})
	}
	ui.SplitPercent(splitSig, formPane, previewPane).Reset(64).Style(s.Grow(1), s.MinHeight(0))
}
