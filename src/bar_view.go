package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

var (
	barThemeAutoSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 3v18"/><path d="M12 8l5-3"/><path d="M12 13l7-4"/><path d="M12 18l5-3"/></svg>`))
	barThemeLightSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32l1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>`))
	barThemeDarkSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"/></svg>`))
	barMoreSVG       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
	barDockLeftSVG   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/></svg>`))
	barDockRightSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/></svg>`))
	barDockBottomSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 15h18"/></svg>`))
	barKeySVG        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="20" height="14" x="2" y="5" rx="2"/><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M8 14h8"/></svg>`))
	barMenuBarSVG    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 8h18"/></svg>`))
	barDisplaySVG    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="20" height="14" x="2" y="3" rx="2"/><path d="M8 21h8m-4-4v4"/></svg>`))
)

func (a *app) selectBarComponent(id string) {
	if a.barSelectedID == id {
		return
	}
	a.barSelectedID = id
	a.barMoreOpen = false
	a.barPlacementsMoreOpen = false
	a.barSourceOpen = false
	a.resetCookieEditor(id)
	// The import box and the debug panel belong to the component that was
	// showing: carrying another component's source, or its logs, into this one
	// reads as a bug.
	a.barImportText = ""
	a.barImportErr = ""
	a.barDebugOpen = false
	a.bump()
}

func (a *app) barView(compact bool) {
	type barShellKey struct {
		skin       string
		mode       string
		lang       string
		compact    bool
		selectedID string
		isBar      bool
		isDataOnly bool
		stageMode  int
		empty      bool
	}
	resolveSelection := func() ([]store.Script, *store.Script) {
		all := a.workbenchScripts()
		if a.barSelectedID == "" && len(all) > 0 {
			a.barSelectedID = all[0].ID
		}
		var selected *store.Script
		for i := range all {
			if all[i].ID == a.barSelectedID {
				selected = &all[i]
				break
			}
		}
		if selected == nil && len(all) > 0 {
			selected = &all[0]
			a.barSelectedID = selected.ID
		}
		return all, selected
	}
	filterScripts := func(all []store.Script) []store.Script {
		q := strings.ToLower(strings.TrimSpace(a.barSearch))
		var filtered []store.Script
		for _, sc := range all {
			if q == "" {
				filtered = append(filtered, sc)
				continue
			}
			meta, _ := a.metaOf(sc)
			hay := strings.ToLower(sc.Name + " " + tr(sc.Name) + " " + sc.ID + " " + meta.Name + " " + meta.Description)
			if sc.IsBar() {
				if sp, err := a.barSpecOf(sc); err == nil {
					hay += " " + strings.ToLower(sp.Title+" "+sp.Category+" "+sp.Description)
				}
			}
			if decl, _, _ := a.scriptDataCap(sc); decl != nil {
				hay += " " + strings.ToLower(decl.ID+" "+decl.Description)
			}
			if strings.Contains(hay, q) {
				filtered = append(filtered, sc)
			}
		}
		return filtered
	}

	workspace := newBarMotion()
	ui.Watch(func() barPage {
		_ = a.ensureRev().Get()
		id := a.barSelectedID
		return barPage{ready: id != "", key: id, depth: a.barStageMode[id]}
	}, workspace.change)
	ui.DynamicOn(func() barShellKey {
		a.trackBarUI()
		_, selected := resolveSelection()
		k := barShellKey{
			skin:    skinSig.Get(),
			mode:    themeModeSig.Get(),
			lang:    langSig.Get(),
			compact: compact,
			empty:   selected == nil,
		}
		if selected != nil {
			k.selectedID = selected.ID
			k.isBar = selected.IsBar()
			_, _, k.isDataOnly = a.scriptDataCap(*selected)
			k.stageMode = a.effectiveBarStageMode(*selected)
		}
		return k
	}, func(k barShellKey) {
		p := pal()
		var panelMotion s.Attr
		if k.isBar && k.stageMode == 0 {
			panelMotion = a.barPageMotion(k.selectedID, false, 0)
		}
		renderSelected := func(isCompact bool) {
			_, selected := resolveSelection()
			if selected == nil {
				return
			}
			if decl, _, isDataOnly := a.scriptDataCap(*selected); isDataOnly && decl != nil {
				a.dataOnlyWorkspace(p, *selected, decl, isCompact)
				return
			}
			if selected.IsBar() {
				a.barWorkspace(p, *selected, isCompact, panelMotion)
			} else {
				a.scriptMenuWorkspace(p, *selected, isCompact)
			}
		}

		if k.compact {
			sc := ui.ScrollView().TrackScroll(a.scrollState("bar:compact:" + k.selectedID))
			if isMobile() {
				sc = sc.Scrollbars(false)
			}
			sc.Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(pad(true)), s.Gap(12)).Children(func() {
					// The rail reflects placement, search and selection, not the latest
					// snapshot. Keep its mounts separate from the active preview.
					a.barCompactRail(p, resolveSelection, filterScripts)
					ui.Dynamic(func() {
						a.trackUI()
						a.barImportBox(p)
					})
					if k.isBar && !k.isDataOnly {
						type workspaceKey struct {
							script    store.Script
							placement store.BarPlacement
							moreOpen  bool
						}
						// A snapshot or unrelated app tick may cause the key to be
						// checked, but must not remount the entire selected workspace.
						ui.DynamicOn(func() workspaceKey {
							a.trackUI()
							a.trackBarComponentUI(k.selectedID)
							script, _ := a.store.Script(k.selectedID)
							return workspaceKey{script, a.barPlacement(k.selectedID), a.barMoreOpen}
						}, func(workspaceKey) { renderSelected(true) })
					} else {
						ui.Dynamic(func() {
							a.trackUI()
							renderSelected(true)
						})
					}
				})
			})
			return
		}

		if a.barRailWidth <= 0 {
			a.barRailWidth = 220
		}
		ui.Split(bindFloat32Sig(&a.barRailWidth, nil), func() {
			ui.Column().
				Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.sidebar), s.BorderColor(p.hairline), s.Padding(14, 12), s.Gap(10), s.BorderWidth(0, 1, 0, 0)).
				Children(func() {
					a.barRailShell(p, resolveSelection, filterScripts)
				})
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), workspace.style()).Children(func() {
				ui.Dynamic(func() {
					a.trackBarUI()
					if a.barImportOpen {
						ui.Column().Style(s.Padding(16, 20, 0, 20)).Children(func() {
							a.barImportBox(p)
						})
					}
				})
				if k.empty {
					ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
						empty("gauge", tr("还没有组件"), tr("点击左上角 + 导入 .bar 组件文件。"))
					})
					return
				}
				renderSelected(false)
			})
		}).Reset(220).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (a *app) barRailShell(p palette, resolveSelection func() ([]store.Script, *store.Script), filterScripts func([]store.Script) []store.Script) {
	ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
		textInput(&a.barSearch, tr("搜索"), a.bump).Style(s.Grow(1), s.MinWidth(0))
	})

	ui.Row().Style(s.Align(s.Center), s.Padding(4, 6), s.Gap(6)).Children(func() {
		ui.Text(tr("概览")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted))
		ui.Spacer()
		ui.Dynamic(func() {
			a.trackBarUI()
			all, _ := resolveSelection()
			ui.Textf("%d", len(all)).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		})
	})

	ui.ScrollView().TrackScroll(a.scrollState("bar:rail")).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			a.trackBarUI()
			all, _ := resolveSelection()
			filtered := filterScripts(all)
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				a.barRailListBody(p, filtered)
			})
		})
	})
}

// barCompactRail keeps the text field mounted while the list responds to
// search/placement changes. Typing and unrelated app ticks must not replace
// the focused search field.
func (a *app) barCompactRail(p palette, resolveSelection func() ([]store.Script, *store.Script), filterScripts func([]store.Script) []store.Script) {
	ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
		textInput(&a.barSearch, tr("搜索"), a.bump).Style(s.Grow(1), s.MinWidth(0))
		ui.DynamicOn(func() bool {
			a.trackUI()
			return a.barImportOpen
		}, func(open bool) {
			actionIcon(icon("plus"), tr("导入 .bar 组件"), open).OnClick(func() {
				a.barImportOpen = !a.barImportOpen
				a.barImportErr = ""
				a.bump()
			})
		})
	})

	ui.Row().Style(s.Align(s.Center), s.Padding(4, 6), s.Gap(6)).Children(func() {
		ui.Text(tr("概览")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted))
		ui.Spacer()
		ui.DynamicOn(func() int {
			a.trackUI()
			all, _ := resolveSelection()
			return len(all)
		}, func(total int) {
			ui.Textf("%d", total).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Dynamic(func() {
			a.trackUI()
			all, _ := resolveSelection()
			a.barRailListBody(p, filterScripts(all))
		})
	})
}

func (a *app) barRailListBody(p palette, filtered []store.Script) {
	var bars, scripts, dataComps []store.Script
	for _, sc := range filtered {
		if _, _, isDataOnly := a.scriptDataCap(sc); isDataOnly {
			dataComps = append(dataComps, sc)
		} else if sc.IsBar() {
			bars = append(bars, sc)
		} else {
			scripts = append(scripts, sc)
		}
	}
	renderItem := func(sc store.Script) {
		meta, _ := a.metaOf(sc)
		active := sc.ID == a.barSelectedID
		iconName := meta.Icon
		title := a.scriptDisplayName(sc)
		if sc.IsBar() {
			if sp, err := a.barSpecOf(sc); err == nil {
				if sc.Name == "" && sp.Title != "" {
					title = trMeta(sp.Title)
				}
				iconName = barIconName(sp.Icon)
			}
		} else if sc.Name == "" && meta.Name != "" {
			title = trMeta(meta.Name)
		}

		rowAttrs := []s.Attr{
			s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 10),
			s.Radius(radControl), s.Cursor(s.CursorPointer),
		}
		if active {
			rowAttrs = append(rowAttrs, s.Background(p.rowSel))
			if !p.dark {
				rowAttrs = append(rowAttrs, s.BorderWidth(1), s.BorderColor(p.hairline))
			}
		} else {
			rowAttrs = append(rowAttrs, s.Hover(s.Background(p.hover)))
		}
		row := ui.Row().Key("bar-item:" + sc.ID).
			Style(rowAttrs...).
			Children(func() {
				widgetIcon(iconName, 15, p.text)
				ui.Text(title).Style(s.FontSize(fsSmall), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
				// The dot said nothing on its own: it now names the places
				// the component takes, on hover.
				type statusKey struct {
					label string
					live  bool
				}
				ui.DynamicOn(func() statusKey {
					if sc.IsBar() {
						a.trackBarComponentUI(sc.ID)
					}
					a.trackUI()
					cur, ok := a.store.Script(sc.ID)
					if !ok {
						cur = sc
					}
					label, live := a.componentStatus(cur)
					return statusKey{label, live}
				}, func(k statusKey) {
					dotCol := p.faint.Alpha(0.45)
					if k.live {
						dotCol = p.accent
					}
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(3.5), s.Background(dotCol)).Tooltip(k.label)
				})
			}).OnClick(func() {
			a.selectBarComponent(sc.ID)
		})
		// Right-clicking an item is where most people look for edit and
		// delete; the rail used to offer nothing at all.
		ctxOpen := a.cardMenuOpen("baritem:" + sc.ID)
		ui.ContextMenuBase(row, bindOpenSig(ctxOpen, a.bump)).Popup(func(panel ui.Element) {
			paperPopoverPanel(p, panel, 196).Children(func() {
				a.componentMoreItems(p, sc, func() {
					*ctxOpen = false
					a.bump()
				})
			})
		})
	}
	renderGroup := func(key, label string, list []store.Script) {
		if len(list) == 0 {
			return
		}
		openPtr := catOpenPtr(&a.barCatOpen, key, true)
		if a.barSearch != "" {
			always := true
			openPtr = &always
		}
		openSig := bindBoolSig(openPtr, a.bump)
		disc := ui.CollapsibleBase(openSig)
		disc.Trigger.Key("bar-cat:"+key).Style(
			s.Width(s.Fill), s.Padding(5, 6), s.Radius(radControl),
			s.Align(s.Center), s.Gap(5), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.hover)),
		).Children(func() {
			deg := float32(0)
			if openSig.Peek() {
				deg = 90
			}
			ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(p.muted), s.Rotate(deg))
			ui.Text(label).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted))
			ui.Spacer()
			ui.Textf("%d", len(list)).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		})
		disc.Panel(func(panel ui.Element) {
			for _, sc := range list {
				renderItem(sc)
			}
		})
	}
	renderGroup("bar", tr(".bar 组件"), bars)
	renderGroup("script", tr("脚本菜单"), scripts)
	renderGroup("data", tr("数据组件"), dataComps)
	if len(filtered) == 0 {
		ui.Text(tr("没有匹配的组件")).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.Padding(8))
	}
	// Say why a script the user wrote is not here, instead of leaving them
	// to wonder where it went.
	ui.Text(tr("脚本需在 meta() 里声明 menubar: true 或导出 data() 才会出现在这里")).
		Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.Padding(10, 8, 4, 8), s.LineHeight(1.4))
}

func (a *app) barImportBox(p palette) {
	if !a.barImportOpen {
		return
	}
	card().Style(s.Width(s.Fill), s.Padding(14), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(tr("导入 .bar 组件")).Style(s.FontSize(fsBody), s.FontWeight(600))
			ui.Spacer()
			if a.win != nil {
				btn(tr("选择 .bar 文件")).OnClick(func() {
					a.openBarFileDialog()
				})
			}
		})
		hint(tr("选择一个标杆样式一键创建，或粘贴/导入自定义 .bar XML。"))
		// Say where a new component lands before it lands there.
		if isMobile() {
			hint(tr("移动端在应用内「菜单管理」与首页卡片中显示"))
		} else {
			hint(tr("导入后会立即出现在菜单栏，可在「显示位置」里改。"))
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(tr("参考样式模板")).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				for _, tpl := range bar.Templates() {
					tpl := tpl
					ui.Column().Key("bar-tpl:"+tpl.ID).
						Style(s.Grow(1), s.MinWidth(180), s.Padding(12), s.Gap(6), s.Radius(10), s.Background(p.chip), s.Hover(s.Background(p.hover))).
						Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Icon(icon(barIconName(tpl.Icon))).Style(s.FontSize(14), s.TextColor(p.accent))
								ui.Text(tpl.Name).Style(s.FontSize(fsSmall), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
								ui.Text(tpl.Style).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true))
							})
							ui.Text(tpl.Description).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
								ui.Spacer()
								btn(tr("使用模板")).OnClick(func() {
									sc, impErr := a.importBarSource(tpl.Source)
									if impErr != nil {
										a.barImportErr = impErr.Error()
									} else {
										a.barImportErr = ""
										a.barImportText = ""
										a.barImportOpen = false
										a.router.Push("/bar/" + sc.ID)
										a.syncBarMenuBar()
									}
									a.bump()
								})
							})
						})
				}
			})
		})
		textArea(&a.barImportText, "<bar id=\"...\" title=\"...\">...</bar>", 6).Style(s.Font("monospace"), s.FontSize(fsSmall))
		if a.barImportErr != "" {
			ui.Text(a.barImportErr).Style(s.FontSize(fsSmall), s.TextColor(p.up))
		}
		ui.Row().Style(s.Gap(8)).Children(func() {
			primaryBtn(tr("导入")).OnClick(func() {
				sc, err := a.importBarSource(a.barImportText)
				if err != nil {
					a.barImportErr = err.Error()
				} else {
					a.barImportErr = ""
					a.barImportText = ""
					a.barImportOpen = false
					a.selectBarComponent(sc.ID)
					a.syncBarMenuBar()
				}
				a.bump()
			})
			btn(tr("关闭")).OnClick(func() {
				a.barImportOpen = false
				a.barImportErr = ""
				a.bump()
			})
		})
	})
}

func (a *app) barWorkspace(p palette, sc store.Script, compact bool, panelMotion s.Attr) {
	sp, _, _, _ := a.barSnapshotForTheme(sc, a.barPreviewTheme)
	pl := a.barPlacement(sc.ID)

	title := a.scriptDisplayName(sc)
	if title == "" {
		title = trMeta(sp.Title)
	}
	ver := sp.Version
	if ver == "" {
		ver = "1.0.0"
	}
	// On desktop, the fused traffic-light top bar owns the component title,
	// enabled toggle, theme switcher, refresh, home pin, edit, and more menu
	// so the component name and controls never appear twice.
	if compact {
		ui.Column().
			Style(s.Width(s.Fill), s.BorderColor(p.hairline), s.Padding(14, 20), s.Gap(8), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					widgetIcon(barIconName(sp.Icon), 18, p.accent)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.FontSize(15), s.FontWeight(650), s.SingleLine(true), s.Ellipsis("…"))
						ui.Dynamic(func() {
							a.trackBarComponentUI(sc.ID)
							parts := []string{"v" + ver}
							if cat := barCategoryLabel(sp.Category); cat != "" {
								parts = []string{cat, "v" + ver}
							}
							switch a.refreshStateOf(sc.ID).phase {
							case refreshRunning:
								parts = append(parts, tr("刷新中…"))
							case refreshOK:
								parts = append(parts, tr("已刷新"))
							case refreshError:
								parts = append(parts, tr("刷新失败"))
							default:
								var updated time.Time
								if inst := a.barInsts[sc.ID]; inst != nil {
									updated = inst.Snapshot().UpdatedAt
								}
								parts = append(parts, fmt.Sprintf(tr("更新于 %s"), barRelativeTime(updated, a.now())))
							}
							ui.Text(strings.Join(parts, " · ")).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
						})
					})

					enabled := pl.Enabled
					sw(&enabled, func() {
						pl.Enabled = enabled
						a.setBarPlacement(sc.ID, pl)
						a.bump()
					}).Tooltip(tr("启用组件"))
					ui.Dynamic(func() {
						a.trackBarComponentUI(sc.ID)
						a.refreshGhostButton("bar-ws-ref:"+sc.ID, sc.ID, func() {
							a.refreshBar(sc.ID)
						})
					})
					moreBtn := ghostIconBtn(barMoreSVG, tr("更多操作"), a.barMoreOpen)
					moreBtn.OnClick(func() {
						a.barMoreOpen = !a.barMoreOpen
						a.bump()
					})
					ui.PopoverBase(moreBtn, bindOpenSig(&a.barMoreOpen, a.bump), func(panel ui.Element) {
						paperPopoverPanel(p, panel, 196).Children(func() {
							a.componentMoreItems(p, sc, func() {
								a.barMoreOpen = false
								a.bump()
							})
						})
					})
				})
			})
	}

	decl, hasUI, _ := a.scriptDataCap(sc)
	stageMode := a.effectiveBarStageMode(sc)
	inDataMode := stageMode == 1 && decl != nil

	// Workspace body: Preview stage (or Data Fabric stage) + Contextual right inspector.
	previewStage := func() {
		curSC, ok := a.store.Script(sc.ID)
		if !ok {
			curSC = sc
		}
		if inDataMode {
			a.fabricDataStage(p, curSC, decl, compact)
			return
		}
		curSp, _, curSnap, _ := a.barSnapshotForTheme(curSC, a.barPreviewTheme)
		curPl := a.barPlacement(curSC.ID)
		curVer := curSp.Version
		if curVer == "" {
			curVer = "1.0.0"
		}
		curSub := strings.Join([]string{".bar", "v" + curVer, originLabel(a.originOf(curSC))}, " · ")
		a.barPreviewStageWithMeta(p, curSC, curSp, curSnap, curPl, curSub, compact, panelMotion)
	}
	renderInspector := func() {
		if inDataMode {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricDataInspector(pal(), sc, decl)
			})
			return
		}
		a.barInspectorSections(sc.ID, false)
		if decl != nil {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricQuickBridgeSummary(pal(), sc, decl)
			})
		}
	}

	if compact {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(16)).Children(func() {
			if hasUI && decl != nil {
				m := stageMode
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					paperSegmented(&m, func() { a.setBarStageMode(sc.ID, m) }, tr("预览"), tr("数据"))
					ui.Spacer()
				})
			}
			if inDataMode {
				ui.Dynamic(func() {
					a.trackBarComponentUI(sc.ID)
					_ = a.ensureRev().Get()
					previewStage()
				})
			} else {
				type previewKey struct {
					item, global     uint64
					skin, mode, lang string
					choice           int
					offline          bool
				}
				ui.DynamicOn(func() previewKey {
					_ = a.ensureRev().Get()
					return previewKey{
						a.ensureBarItemRev(sc.ID).Get(), a.ensureBarRev().Get(),
						skinSig.Get(), themeModeSig.Get(), langSig.Get(),
						a.barPreviewTheme, a.set.Offline,
					}
				}, func(previewKey) { previewStage() })
			}
			renderInspector()
		})
		return
	}

	if a.barStagePercent <= 0 {
		a.barStagePercent = 68
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16, 20)).Children(func() {
		ui.SplitPercent(bindFloat32Sig(&a.barStagePercent, nil), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Padding(0, 14, 0, 0)).Children(func() {
				ui.Dynamic(func() {
					a.trackBarComponentUI(sc.ID)
					_ = a.ensureRev().Get()
					previewStage()
				})
			})
		}, func() {
			ui.ScrollView().TrackScroll(a.scrollState("bar:inspector:"+sc.ID)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(0, 0, 16, 14)).Children(func() {
					renderInspector()
				})
			})
		}).Reset(68).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (a *app) barCardPreviewStage(p palette, sc store.Script, snap bar.Snapshot, compact bool) {
	if !a.supportsCard(sc) {
		if a.supported(sc) {
			hint(tr("仅菜单栏"))
		} else {
			hint(errUnsupported(a.specOf(sc)).Error())
		}
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Text(tr("首页卡片样式")).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted))
		ui.Spacer()
		a.barThemeSwitcher(p)
	})
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		if !a.barPlacement(sc.ID).Enabled {
			hint(tr("组件已停用：打开后才会出现在设定的位置"))
			return
		}
		width := float32(300)
		if compact {
			width = min(width, max(160, a.width-64))
		}
		opts := a.barRenderOptions("barui:"+sc.ID+":edit-card", snap.CardNode(), a.barStageInst(sc).ActionsFor(snap))
		opts.Width = width
		snap.Panel = snap.CardNode()
		if snap.Panel == nil && snap.Error == "" && snap.Tray != nil {
			hint(tr("暂无数据"))
			return
		}
		barui.RenderPanel(snap, barThemeFor(a.barPreviewTheme), opts)
	})
}

func (a *app) barPreviewStageWithMeta(p palette, sc store.Script, sp bar.Spec, snap bar.Snapshot, pl store.BarPlacement, metaLine string, compact bool, panelMotion s.Attr) {
	th := barThemeFor(a.barPreviewTheme)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(tr("预览")).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted))
		if !compact && metaLine != "" {
			ui.Text("· "+metaLine).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"))
		}
		ui.Spacer()
		if compact {
			a.barThemeSwitcher(p)
		}
	})

	stageBG := s.Hex("#0E1117")
	if !p.dark {
		stageBG = s.Hex("#ECEFF5")
	}
	stageAttrs := []s.Attr{
		s.Width(s.Fill), s.Background(stageBG), s.Radius(16), s.BorderWidth(1),
		s.BorderColor(p.hairline), s.Padding(24), s.Align(s.Center), s.Justify(s.Center),
	}
	if !compact {
		stageAttrs = append(stageAttrs, s.Grow(1), s.MinHeight(460))
	}
	ui.Column().Style(stageAttrs...).Children(func() {
		if !pl.Enabled {
			ui.Text(tr("组件已停用：打开后才会出现在设定的位置")).
				Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Padding(10, 0, 0, 0))
			return
		}
		trayTitle := sp.Title
		trayTip := sp.Title
		trayIcon := sp.Icon
		trayTemplate := true
		if snap.Tray != nil {
			if strings.TrimSpace(snap.Tray.Title) != "" {
				trayTitle = snap.Tray.Title
			}
			if strings.TrimSpace(snap.Tray.Tooltip) != "" {
				trayTip = snap.Tray.Tooltip
			}
			if strings.TrimSpace(snap.Tray.Icon) != "" {
				trayIcon = snap.Tray.Icon
			}
			trayTemplate = snap.Tray.IconTemplate
		}
		previewWidth := float32(300)
		if compact && a.width > 0 {
			previewWidth = min(previewWidth, max(float32(180), a.width-80))
		}
		mirror := isBuiltinMirror(sc)
		if mirror && !compact {
			previewWidth += float32(a.mirrorViewport().width-372) * 0.5
		}
		ui.Column().Style(s.Width(previewWidth), s.MaxWidth(s.Fill), s.Gap(10)).Children(func() {
			if !isMobile() {
				renderTrayPreviewBarWithIcon(p, trayIcon, trayTemplate, trayTitle, trayTip, snap.Error != "", 0, barui.RenderOptions{
					ImageClient:   a.client,
					ImageCacheDir: a.barImageCacheDir(),
					Offline:       a.set.Offline,
				})
			}
			if mirror {
				height := 376 + float32(a.mirrorViewport().height-488)*0.5
				ui.Themed(brandDefault.theme(th.Dark)).Style(s.Height(height), s.Radius(14), s.Background(th.Surface)).Children(func() {
					mirrorPanel(nil, nil, nil)
				})
			} else {
				a.barRenderPanel(snap, th, previewWidth, sp.Material, "barui:"+sc.ID+":stage", a.barStageInst(sc)).Style(panelMotion)
			}
		})
	})
}

func (a *app) barInspectorSections(scID string, editing bool) {
	resolveSpec := func() (store.Script, bar.Spec, bool) {
		curSC, ok := a.store.Script(scID)
		if !ok && editing && a.draft.ID == scID {
			curSC, ok = a.draft, true
		}
		if !ok {
			return store.Script{}, bar.Spec{}, false
		}
		curSp, err := a.barSpecOf(curSC)
		if err != nil {
			return store.Script{}, bar.Spec{}, false
		}
		return curSC, curSp, true
	}

	type barPlacementKey struct {
		skin    string
		mode    string
		lang    string
		id      string
		enabled bool
	}
	ui.DynamicOn(func() barPlacementKey {
		a.trackUI()
		pl := a.barPlacement(scID)
		return barPlacementKey{
			skin:    skinSig.Get(),
			mode:    themeModeSig.Get(),
			lang:    langSig.Get(),
			id:      scID,
			enabled: pl.Enabled,
		}
	}, func(k barPlacementKey) {
		if !editing {
			a.barPlacementSection(pal(), scID, a.barPlacement(scID))
		}
	})
	if editing {
		ui.Dynamic(func() {
			a.trackUI()
			a.componentPlacementSummary(pal(), scID)
		})
	}

	type barInputsKey struct {
		skin   string
		mode   string
		lang   string
		id     string
		schema string
	}
	ui.DynamicOn(func() barInputsKey {
		a.trackUI()
		_, curSp, ok := resolveSpec()
		k := barInputsKey{
			skin: skinSig.Get(),
			mode: themeModeSig.Get(),
			lang: langSig.Get(),
			id:   scID,
		}
		if ok {
			k.schema = barInputsSchemaKey(curSp.Inputs)
		}
		return k
	}, func(k barInputsKey) {
		if k.schema == "" {
			return
		}
		curSC, curSp, ok := resolveSpec()
		if ok && len(curSp.Inputs) > 0 {
			a.barInputsSection(pal(), curSC.ID, curSp)
		}
	})

	ui.Dynamic(func() {
		a.trackUI()
		curSC, curSp, ok := resolveSpec()
		if !ok {
			return
		}
		cp := pal()
		if len(curSp.Credentials) > 0 {
			a.barCredentialsSection(cp, curSC.ID, curSp)
		}
		if !editing {
			version := curSp.Version
			if version == "" {
				version = "1.0.0"
			}
			a.componentSourceSummary(cp, curSC, version, ".bar", trMeta(curSp.Description), func() {
				a.refreshBar(curSC.ID)
			})
			return
		}
		target, needed := barCookieTarget(curSp)
		a.componentCookiesSection(cp, curSC.ID, target, needed)
		a.barSourceSection(cp, curSC, curSp)
	})
	ui.Dynamic(func() {
		a.trackBarComponentUI(scID)
		_ = a.ensureRev().Get()
		a.barDebugSection(pal(), scID)
	})
}

func (a *app) componentPlacementSummary(p palette, id string) {
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	if !a.supported(sc) {
		hint(errUnsupported(a.specOf(sc)).Error())
		return
	}
	if !sc.IsBar() {
		if meta, err := a.metaOf(sc); err != nil || !meta.Menubar {
			return
		}
	}
	status, _ := a.componentStatus(sc)
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("显示位置")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(status).Style(s.FontSize(fsSmall), s.TextColor(p.text), s.Grow(1), s.MinWidth(80), s.SingleLine(true), s.Ellipsis("…")).Tooltip(status)
			btn(tr("在菜单管理中配置")).OnClick(func() {
				a.router.Push("/bar/" + id)
				a.bump()
			})
		})
	})
}

func barInputsSchemaKey(inputs []bar.InputSpec) string {
	if len(inputs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, in := range inputs {
		fmt.Fprintf(&b, "%s|%s|%s|%s|%s|%v|%d;", in.Name, in.Type, in.Label, in.Default, in.Help, in.Required, len(in.Options))
		for _, o := range in.Options {
			fmt.Fprintf(&b, "%s=%s,", o.Value, o.Label)
		}
	}
	return b.String()
}

func (a *app) barThemeSwitcher(p palette) {
	items := []struct {
		mode int
		svg  *ui.SVG
		tip  string
	}{
		{barThemeAuto, barThemeAutoSVG, tr("跟随系统")},
		{barThemeLight, barThemeLightSVG, tr("浅色")},
		{barThemeDark, barThemeDarkSVG, tr("深色")},
	}
	ui.Row().
		Style(s.Padding(2), s.Radius(14), s.Background(p.chip), s.BorderWidth(1), s.BorderColor(p.border), s.Gap(2)).
		Children(func() {
			for _, it := range items {
				it := it
				sel := a.barPreviewTheme == it.mode
				bAttrs := []s.Attr{
					s.Width(24), s.Height(22), s.Radius(11),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				}
				fg := p.muted
				if sel {
					bAttrs = append(bAttrs, s.Background(p.rowSel))
					fg = p.text
				} else {
					bAttrs = append(bAttrs, s.Hover(s.Background(p.hover)))
				}
				ui.Row().Key("bar-theme-" + it.tip).
					Style(bAttrs...).
					Tooltip(it.tip).
					Children(func() {
						ui.Icon(it.svg).Style(s.FontSize(13), s.TextColor(fg))
					}).OnClick(func() {
					a.barPreviewTheme = it.mode
					a.bump()
				})
			}
		})
}

func (a *app) barPlacementSection(p palette, id string, pl store.BarPlacement) {
	script, _ := a.store.Script(id)
	mirror := isBuiltinMirror(script)
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("显示位置")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		if isMobile() {
			ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12)).Children(func() {
				ui.Text(tr("移动端在应用内「菜单管理」与首页卡片中显示")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
			return
		}
		if !pl.Enabled {
			// Short enough for a narrow inspector: a long sentence here was
			// cut off at the panel edge.
			ui.Text(tr("组件已停用，下列位置暂不生效")).
				Style(s.FontSize(fsTiny), s.TextColor(p.warn), s.Padding(0, 2))
		}
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border)).Children(func() {
			// Menu bar row; the mode selector sits under it while it is on.
			a.barPlacementToggleRow(p, barMenuBarSVG, tr("菜单栏"), !mirror, func() bool {
				a.trackUI()
				saved := a.barPlacement(id)
				return saved.Enabled && saved.MenuBar
			}, func(on bool) {
				if sc, ok := a.store.Script(id); ok {
					a.setComponentInMenuBar(sc, on)
					return
				}
				next := a.barPlacement(id)
				next.MenuBar = on
				if on {
					next.Enabled = true
				}
				a.setBarPlacement(id, next)
				a.bump()
			}, func() {
				if mirror {
					label(tr("显示器"))
					a.barDisplaySelect(id, func() store.BarPlacement { return a.barPlacement(id) })
					return
				}
				labels := []string{tr("浮动面板"), tr("下拉菜单"), tr("打开详情")}
				a.boundSelect("bar-mode:"+id, labels, func() int {
					a.trackUI()
					switch a.barPlacement(id).MenuBarMode {
					case "menu":
						return 1
					case "open":
						return 2
					}
					return 0
				}, func(modeIdx int) {
					next := a.barPlacement(id)
					next.MenuBarMode = []string{"panel", "menu", "open"}[clampIndex(modeIdx, len(labels))]
					a.setBarPlacement(id, next)
					a.bump()
				})
			})

			if !a.supportsDesktopWidget(script) {
				return
			}
			a.desktopWidgetPlacementRow(p, id)

			a.barSecondaryPlacements(p, id, pl, false)
		})
	})
}

func (a *app) desktopWidgetPlacementRow(p palette, id string) {
	a.barPlacementToggleRow(p, desktopPinSVG, tr("桌面悬浮窗"), true, func() bool {
		a.trackUI()
		return a.isDesktopWidgetEnabled(id)
	}, func(on bool) {
		if on != a.isDesktopWidgetEnabled(id) {
			a.toggleDesktopWidget(id)
		}
	}, func() {
		{
			labels := []string{tr("纸墨"), tr("毛玻璃"), tr("液态玻璃")}
			a.boundSelect("dw-mat:"+id, labels, func() int {
				a.trackUI()
				switch a.desktopWidgetOf(id).Material {
				case "vibrancy":
					return 1
				case "glass":
					return 2
				default:
					return 0
				}
			}, func(matIdx int) {
				next := a.desktopWidgetOf(id)
				switch matIdx {
				case 1:
					next.Material = "vibrancy"
				case 2:
					next.Material = "glass"
				default:
					next.Material = "paper"
				}
				a.setDesktopWidget(id, next)
			})
		}
	})
}

func (a *app) barSecondaryPlacements(p palette, id string, pl store.BarPlacement, script bool) {
	// Count what is saved, not what is live: a stopped component still shows
	// how many places it is set to take.
	activeCount := 0
	if pl.Display != "" {
		activeCount++
	}
	for _, on := range []bool{pl.LeftSidebar, pl.RightSidebar, pl.BottomBar, pl.Shortcut} {
		if on {
			activeCount++
		}
	}
	openSig := ui.NewSignal(a.barPlacementsMoreOpen)
	ui.Watch(openSig.Get, func(v, _ bool) {
		a.barPlacementsMoreOpen = v
	})
	disc := ui.CollapsibleBase(openSig)
	hdrAttrs := []s.Attr{
		s.Width(s.Fill), s.Align(s.Center), s.Padding(9, 12), s.Gap(8),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
	}
	disc.Trigger.Key("bar-place-more:" + id).Style(hdrAttrs...).Children(func() {
		ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(p.muted), s.Dynamic(func() s.Attr {
			if openSig.Get() {
				return s.Rotate(90)
			}
			return s.Rotate(0)
		}))
		// A short title: the row also carries the saved count and 展开.
		ui.Text(tr("更多位置")).
			Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted), s.NoWrap(true), s.Shrink(1), s.MinWidth(0))
		ui.Spacer()
		if activeCount > 0 {
			// A stopped component has places saved, not running.
			countLbl := tr("已保存 %d 项")
			if pl.Enabled {
				countLbl = tr("已启用 %d 项")
			}
			chip(fmt.Sprintf(countLbl, activeCount), p.accent, p.accentSoft)
		}
		ui.Text(func() string {
			if openSig.Get() {
				return tr("收起")
			}
			return tr("展开")
		}).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.NoShrink(true), s.NoWrap(true))
	})
	disc.Panel(func(panel ui.Element) {
		readPl := func() store.BarPlacement {
			if script {
				return a.scriptDockPlacement(id)
			}
			return a.barPlacement(id)
		}
		a.barDisplayRow(p, id, readPl)
		a.barPlacementRow(p, barDockLeftSVG, tr("左侧栏"), true, func() {
			a.boundSwitch("bar-left:"+id, func() bool {
				a.trackUI()
				// The saved value, whatever the master switch says: otherwise a
				// stopped component looks like it has no places at all.
				return readPl().LeftSidebar
			}, func(on bool) {
				next := readPl()
				if on {
					// Choosing a place is also starting the component, so the
					// switch the user just flipped shows something at once.
					next.Enabled = true
				}
				next.LeftSidebar = on
				a.setBarPlacement(id, next)
				a.bump()
			})
		})
		a.barPlacementRow(p, barDockRightSVG, tr("右侧栏"), true, func() {
			a.boundSwitch("bar-right:"+id, func() bool {
				a.trackUI()
				// The saved value, whatever the master switch says: otherwise a
				// stopped component looks like it has no places at all.
				return readPl().RightSidebar
			}, func(on bool) {
				next := readPl()
				if on {
					// Choosing a place is also starting the component, so the
					// switch the user just flipped shows something at once.
					next.Enabled = true
				}
				next.RightSidebar = on
				a.setBarPlacement(id, next)
				a.bump()
			})
		})
		a.barPlacementRow(p, barDockBottomSVG, tr("底部侧栏"), true, func() {
			a.boundSwitch("bar-bottom:"+id, func() bool {
				a.trackUI()
				// The saved value, whatever the master switch says: otherwise a
				// stopped component looks like it has no places at all.
				return readPl().BottomBar
			}, func(on bool) {
				next := readPl()
				if on {
					// Choosing a place is also starting the component, so the
					// switch the user just flipped shows something at once.
					next.Enabled = true
				}
				next.BottomBar = on
				a.setBarPlacement(id, next)
				a.bump()
			})
		})
		a.barPlacementRow(p, barKeySVG, tr("快捷键"), false, func() {
			chip("Alt+W", p.muted, p.chip)
			a.boundSwitch("bar-shortcut:"+id, func() bool {
				a.trackUI()
				// The saved value, whatever the master switch says: otherwise a
				// stopped component looks like it has no places at all.
				return readPl().Shortcut
			}, func(on bool) {
				next := readPl()
				if on {
					// Choosing a place is also starting the component, so the
					// switch the user just flipped shows something at once.
					next.Enabled = true
				}
				next.Shortcut = on
				a.setBarPlacement(id, next)
				a.bump()
			})
		})
		if a.win != nil {
			if sum := displaysSummary(connectedDisplays()); sum != "" {
				ui.Row().Style(s.Width(s.Fill), s.Padding(0, 12, 10, 12)).Children(func() {
					ui.Text(sum).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
				})
			}
		}
	})
}

func (a *app) barDisplayRow(p palette, id string, readPl func() store.BarPlacement) {
	a.barPlacementRow(p, barDisplaySVG, tr("显示器"), true, func() {
		a.barDisplaySelect(id, readPl)
	})
}

func (a *app) barDisplaySelect(id string, readPl func() store.BarPlacement) {
	labels := []string{tr("跟随点击"), tr("内接显示器"), tr("外接显示器")}
	a.boundSelect("bar-disp:"+id, labels, func() int {
		a.trackUI()
		switch readPl().Display {
		case "internal":
			return 1
		case "external":
			return 2
		default:
			return 0
		}
	}, func(dispIdx int) {
		next := readPl()
		next.Display = []string{"", "internal", "external"}[clampIndex(dispIdx, len(labels))]
		a.setBarPlacement(id, next)
		a.bump()
	})
}

func (a *app) barDisplayNote(p palette) {
	if a.win == nil {
		return
	}
	if sum := displaysSummary(connectedDisplays()); sum != "" {
		ui.Text(sum).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
	}
}

func (a *app) barPlacementRow(p palette, svg *ui.SVG, lbl string, divider bool, right func()) {
	rAttrs := []s.Attr{s.Width(s.Fill), s.Align(s.Center), s.Padding(10, 12), s.Gap(8)}
	if divider {
		rAttrs = append(rAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline))
	}
	ui.Row().Style(rAttrs...).Children(func() {
		ui.Icon(svg).Style(s.FontSize(15), s.TextColor(p.muted), s.NoShrink(true))
		ui.Text(lbl).Style(s.FontSize(fsSmall), s.FontWeight(500), s.NoWrap(true), s.Shrink(1))
		ui.Spacer()
		right()
	})
}

// barPlacementToggleRow is one place a component can take: its name and switch
// on a line, and the options of that place underneath while it is on. Putting
// the options beside the name turned the name into a vertical strip a character
// wide on a narrow inspector, and pushed the switch off the edge.
func (a *app) barPlacementToggleRow(p palette, svg *ui.SVG, lbl string, divider bool, read func() bool, write func(bool), extra func()) {
	rAttrs := []s.Attr{s.Width(s.Fill), s.Padding(10, 12), s.Gap(8)}
	if divider {
		rAttrs = append(rAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline))
	}
	ui.Column().Style(rAttrs...).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(svg).Style(s.FontSize(15), s.TextColor(p.muted), s.NoShrink(true))
			ui.Text(lbl).Style(s.FontSize(fsSmall), s.FontWeight(500), s.NoWrap(true), s.Shrink(1))
			ui.Spacer()
			on := read()
			sw(&on, func() {
				write(on)
			})
		})
		if extra != nil {
			ui.Show(read, extra)
		}
	})
}

func (a *app) barInputsSection(p palette, id string, sp bar.Spec) {
	saved := a.barInputs(id, sp)
	if a.barInputDrafts == nil {
		a.barInputDrafts = map[string]map[string]string{}
	}
	if a.barInputDrafts[id] == nil {
		a.barInputDrafts[id] = map[string]string{}
	}
	drafts := a.barInputDrafts[id]

	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("输入参数")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(12)).Children(func() {
			for _, in := range sp.Inputs {
				in := in
				curVal := saved[in.Name]
				ui.Column().Key("bar-in:"+id+":"+in.Name).Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(trMeta(in.Label)).Style(s.FontSize(fsSmall), s.FontWeight(500), s.Shrink(1), s.MinWidth(0))
						if in.Required {
							ui.Text(tr("必填")).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.NoShrink(true))
						}
					})

					switch in.Type {
					case "select":
						if len(in.Options) > 0 {
							labels := make([]string, len(in.Options))
							for i, opt := range in.Options {
								labels[i] = trMeta(opt.Label)
							}
							a.boundSelect("bar-in-sel:"+id+":"+in.Name, labels, func() int {
								a.trackBarComponentUI(id)
								a.trackUI()
								liveVal := a.barInputs(id, sp)[in.Name]
								for i, opt := range in.Options {
									if opt.Value == liveVal {
										return i
									}
								}
								return 0
							}, func(selIdx int) {
								a.setBarInput(id, in.Name, in.Options[selIdx].Value)
								a.bump()
							})
						}
					case "boolean":
						a.boundSwitch("bar-in-sw:"+id+":"+in.Name, func() bool {
							a.trackBarComponentUI(id)
							a.trackUI()
							liveVal := a.barInputs(id, sp)[in.Name]
							return strings.EqualFold(liveVal, "true") || liveVal == "1"
						}, func(on bool) {
							v := "false"
							if on {
								v = "true"
							}
							a.setBarInput(id, in.Name, v)
							a.bump()
						})
					default:
						scopeKey := "bar:" + id + ":" + in.Name
						st := a.ensureInputDraft(scopeKey, curVal)
						a.syncInputDraft(scopeKey, curVal)
						drafts[in.Name] = st.draft.Peek()
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
							onCh := func() {
								drafts[in.Name] = st.draft.Peek()
							}
							onSub := func() {
								val := st.draft.Peek()
								drafts[in.Name] = val
								st.committed.Set(val)
								a.setBarInput(id, in.Name, val)
								a.bump()
							}
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								boundTextInput(st.draft, in.Default, in.Type == "password", onCh).
									OnSubmit(onSub).
									Key("bar-in-field:" + id + ":" + in.Name).
									Style(s.Width(s.Fill))
							})
							ui.Show(func() bool {
								return st.draft.Get() != st.committed.Get()
							}, func() {
								primaryBtn(tr("应用")).OnClick(onSub)
							})
						})
					}

					if in.Help != "" {
						ui.Text(trMeta(in.Help)).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
					}
				})
			}
		})
	})
}

func (a *app) barCredentialsSection(p palette, id string, sp bar.Spec) {
	if a.credMgr == nil {
		return
	}
	a.ensureBarCredsRegistered(id, sp.Credentials)
	statuses := a.credMgr.StatusMap(sp.Credentials)
	ui.Column().Key("bar-creds:"+id).Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("凭据提供器")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(10)).Children(func() {
			for _, cs := range sp.Credentials {
				cs := cs
				st := statuses[cs.ID]
				rec, _ := a.credMgr.Get(cs.ID)
				if rec.Spec.ID == "" {
					rec.Spec = cs
					rec.Status = st.Status
				}
				effSpec := rec.Spec
				exp, _ := a.credMgr.Explain(cs.ID)
				stLbl, stCol := a.credStatusBadge(p, st.Status)
				expLbl, expKind := credExpirySummary(st.Expired, st.ExpiringSoon, st.EarliestExpiresAt, time.Now())
				uiBusy := a.isRefreshing("cred:" + cs.ID)
				authBusy := a.credMgr.IsAuthenticating(cs.ID)
				busy := uiBusy || authBusy
				ui.Column().Key("bar-cred-item:"+cs.ID).Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
						ui.Text(credDisplayName(effSpec)).Style(s.FontSize(fsSmall), s.FontWeight(600), s.Grow(1), s.MinWidth(0))
						chip(stLbl, stCol, stCol.Alpha(0.13))
						if expLbl != "" {
							ec := credExpiryColor(p, expKind)
							c := chip(expLbl, ec, ec.Alpha(0.13))
							if len(st.ExpiredCookieNames) > 0 {
								c.Tooltip(fmt.Sprintf(tr("过期 Cookie：%s"), strings.Join(st.ExpiredCookieNames, ", ")))
							}
						}
					})
					if effSpec.Origin != "" {
						ui.Text(effSpec.Origin).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(p.muted))
					}
					if st.Status == cred.StatusPendingLogin || st.Status == cred.StatusExpired || st.Status == cred.StatusError || exp.BackoffRemainingSec > 0 {
						if why, _ := credExplainText(rec, exp); why != "" {
							diagCol := p.warn
							if st.Status == cred.StatusError || st.Status == cred.StatusExpired || st.Expired {
								diagCol = p.up
							}
							ui.Text(why).Style(s.FontSize(fsTiny), s.TextColor(diagCol))
						}
					} else if st.LastError != "" {
						ui.Text(st.LastError).Style(s.FontSize(fsTiny), s.TextColor(p.up))
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						if !isMobile() {
							if exp.BackoffRemainingSec > 0 {
								primaryBtn(tr("立即重试")).OnClick(func() {
									a.clearBackoffAndRetry(effSpec)
									a.bump()
								})
							}
							useEgoPrimary := effSpec.Provider == cred.ProviderEgo || effSpec.Provider == cred.ProviderCDP
							if useEgoPrimary {
								egoLbl := tr("Ego/CDP 同步")
								if uiBusy {
									egoLbl = tr("登录中…")
								}
								primaryBtn(egoLbl).OnClick(func() {
									if !uiBusy {
										a.acquireCredentialAsync(effSpec, effSpec.Provider)
										a.bump()
									}
								})
							}
							lbl := tr("内置登录")
							if uiBusy && !useEgoPrimary {
								lbl = tr("登录中…")
							}
							wvBtn := btn(lbl)
							if !useEgoPrimary && exp.BackoffRemainingSec == 0 && effSpec.Provider != cred.ProviderManual {
								wvBtn = primaryBtn(lbl)
							}
							wvBtn.OnClick(func() {
								if !uiBusy {
									a.acquireCredentialAsync(effSpec, cred.ProviderWebView)
									a.bump()
								}
							})
							btn(tr("浏览器授权")).OnClick(func() {
								if !uiBusy {
									a.acquireCredentialAsync(effSpec, cred.ProviderBrowser)
									a.bump()
								}
							})
							if !useEgoPrimary && (effSpec.Type == "" || effSpec.Type == cred.TypeCookie) {
								btn(tr("Ego/CDP 同步")).OnClick(func() {
									if !uiBusy {
										a.acquireCredentialAsync(effSpec, cred.ProviderEgo)
										a.bump()
									}
								})
							}
						}
						if busy {
							btn(tr("终止")).OnClick(func() {
								a.cancelCredential(effSpec)
								a.bump()
							})
						}
						impLbl := tr("手动导入")
						if a.credForm.importID == cs.ID {
							impLbl = tr("收起导入")
						}
						impBtn := btn(impLbl)
						if effSpec.Provider == cred.ProviderManual && exp.BackoffRemainingSec == 0 {
							impBtn = primaryBtn(impLbl)
						}
						impBtn.OnClick(func() {
							if a.credForm.importID == cs.ID {
								a.credForm.importID = ""
							} else {
								a.credForm.importID = cs.ID
								a.credForm.importFmtIdx = 0
								a.credForm.importText = ""
								a.credForm.importUser = ""
								a.credForm.importPass = ""
								a.credForm.importHName = effSpec.HeaderName
								a.credForm.importHPref = effSpec.HeaderPrefix
							}
							a.bump()
						})
						btn(tr("去凭据管理")).OnClick(func() {
							a.openCredentials()
						})
					})
					if a.credForm.importID == cs.ID {
						a.credImportPanel(p, effSpec, true)
					}
				})
			}
		})
	})
}

func (a *app) resetCookieEditor(id string) {
	a.barCookieOwner = id
	a.barCookieOpen = false
	a.barCookieURL = ""
	a.barCookieInput = ""
	a.barCookieNote = ""
}

func (a *app) componentSourceSummary(p palette, sc store.Script, version, kind, description string, refresh func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("来源")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Textf("%s · v%s", originLabel(a.originOf(sc)), version).
					Style(s.FontSize(fsSmall), s.FontWeight(500), s.Grow(1), s.MinWidth(0))
				chip(kind, p.muted, p.chip)
				toggleLbl := tr("展开")
				if a.barSourceOpen {
					toggleLbl = tr("收起")
				}
				btn(toggleLbl).OnClick(func() {
					a.barSourceOpen = !a.barSourceOpen
					a.bump()
				})
			})
			if !a.barSourceOpen {
				return
			}
			if description != "" {
				ui.Text(description).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(2, 0, 0, 0)).Children(func() {
				btn(tr("在组件管理中编辑")).OnClick(func() {
					a.router.Push("/edit/" + sc.ID)
					a.bump()
				})
				ui.Spacer()
				if refresh != nil {
					if sc.IsBar() {
						ui.Dynamic(func() {
							a.trackBarComponentUI(sc.ID)
							a.refreshGhostButton("component-src-ref:"+sc.ID, sc.ID, refresh)
						})
					} else {
						a.refreshGhostButton("component-src-ref:"+sc.ID, sc.ID, refresh)
					}
				}
			})
		})
	})
}

// componentCookiesSection renders the unified Cookie session manager for both
// .bar components and regular JS scripts.
func (a *app) componentCookiesSection(p palette, id, defaultURL string, needed bool) {
	count := a.barCookieCount(id)
	if !needed && count == 0 {
		return
	}
	if a.barCookieOwner != id {
		a.resetCookieEditor(id)
	}
	c := ui.Current()
	statusText := tr("未保存 Cookie")
	if count > 0 {
		statusText = fmt.Sprintf(tr("已保存 %d 条 Cookie"), count)
	}
	if a.barCookieURL == "" && defaultURL != "" {
		a.barCookieURL = defaultURL
	}

	ui.Column().Key("bar-cookies:"+id).Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(10, 12), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(tr("Cookie 会话")).Style(s.FontSize(fsSmall), s.FontWeight(550))
				ui.Text(statusText).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
			})
			toggleLbl := tr("管理 Cookie")
			if a.barCookieOpen {
				toggleLbl = tr("收起")
			}
			btn(toggleLbl).OnClick(func() {
				a.barCookieOpen = !a.barCookieOpen
				a.barCookieNote = ""
				a.bump()
			})
		})

		if a.barCookieOpen {
			textInput(&a.barCookieURL, tr("目标地址（粘贴 curl 时可留空）"), nil).Key("bar-cookie-url:" + id).Style(s.Width(s.Fill))
			textArea(&a.barCookieInput, tr("粘贴 curl 命令或 Cookie 字符串（如 a=1; b=2）"), 3, nil).Key("bar-cookie-in:"+id).Style(s.Font("monospace"), s.FontSize(fsSmall))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				primaryBtn(tr("导入并刷新")).OnClick(func() {
					n, err := a.importBarCookies(id, a.barCookieURL, a.barCookieInput)
					if err != nil {
						a.barCookieNote = err.Error()
					} else {
						a.barCookieInput = ""
						a.barCookieNote = fmt.Sprintf(tr("已导入 %d 条 Cookie"), n)
						c.Toast(a.barCookieNote)
					}
					a.bump()
				})
				if count > 0 {
					btn(tr("清空 Cookie")).OnClick(func() {
						if err := a.clearBarCookies(id); err != nil {
							a.barCookieNote = err.Error()
						} else {
							a.barCookieNote = tr("已清空 Cookie")
							c.Toast(a.barCookieNote)
						}
						a.bump()
					})
				}
			})
			if a.barCookieNote != "" {
				ui.Text(trMsg(a.barCookieNote)).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			}
		}
	})
}

func (a *app) barSourceSection(p palette, sc store.Script, sp bar.Spec) {
	origin := originLabel(a.originOf(sc))
	ver := sp.Version
	if ver == "" {
		ver = "1.0.0"
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("来源")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Textf("%s · v%s", origin, ver).Style(s.FontSize(fsSmall), s.FontWeight(500), s.Grow(1), s.MinWidth(0))
				if sp.License != "" {
					chip(sp.License, p.muted, p.chip)
				}
				toggleLbl := tr("展开")
				if a.barSourceOpen {
					toggleLbl = tr("收起")
				}
				btn(toggleLbl).OnClick(func() {
					a.barSourceOpen = !a.barSourceOpen
					a.bump()
				})
			})
			if sp.NotificationPerm {
				a.grantRows(sc)
			}
			if !a.barSourceOpen {
				return
			}
			if sp.Description != "" {
				ui.Text(trMeta(sp.Description)).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			}
			if len(sp.Permissions) > 0 {
				var hosts []string
				for _, perm := range sp.Permissions {
					if u, err := url.Parse(perm); err == nil && u.Host != "" {
						hosts = append(hosts, u.Host)
					} else {
						hosts = append(hosts, perm)
					}
				}
				ui.Text(tr("联网权限：")+strings.Join(hosts, ", ")).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
			}
			if len(sp.CommandPerms) > 0 {
				ui.Text(tr("命令权限：")+strings.Join(sp.CommandPerms, ", ")).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(2, 0, 0, 0)).Children(func() {
				ui.Spacer()
				if safeURL(sp.Homepage) {
					ghostIconBtn(icon("globe"), sp.Homepage, false).OnClick(func() {
						_ = mygo.Shell.OpenExternal(sp.Homepage)
					})
				}
				a.refreshGhostButton("bar-src-ref:"+sc.ID, sc.ID, func() {
					a.refreshBar(sc.ID)
				})
			})
		})
	})
}

func (a *app) barDebugSection(p palette, scID string) {
	var snap bar.Snapshot
	var instErr string
	curSC, ok := a.store.Script(scID)
	if ok && !a.barPlacement(scID).Enabled {
		return
	}
	if ok {
		if inst, _, err := a.ensureBarInstance(curSC); err != nil {
			instErr = err.Error()
		} else if inst != nil {
			snap = inst.Snapshot()
		}
	} else if a.draft.ID == scID {
		curSC = a.draft
		_, _, snap, _ = a.barEditorSnapshot(a.draft, a.barPreviewTheme)
		instErr = snap.Error
	}
	errs := []string{}
	for _, candidate := range []string{instErr, snap.Error} {
		c := strings.TrimSpace(candidate)
		if c != "" && !containsString(errs, c) {
			errs = append(errs, c)
		}
	}
	if st := a.refreshStateOf(scID); st.phase == refreshError && strings.TrimSpace(st.errMsg) != "" {
		c := strings.TrimSpace(st.errMsg)
		if !containsString(errs, c) {
			errs = append(errs, c)
		}
	}
	if len(errs) == 0 {
		if logErr := latestLogError(snap.Logs); logErr != "" {
			errs = append(errs, logErr)
		}
	}
	errMsg := strings.Join(errs, "\n")
	var clearFn func()
	if inst, ok := a.barInsts[scID]; ok && inst != nil && len(snap.Logs) > 0 {
		clearFn = func() {
			inst.ClearLogs()
			a.bumpBar()
		}
	}
	a.componentDebugSection(p, "bar:"+scID, errMsg != "", errMsg, snap.Logs, func() {
		a.refreshBar(scID)
	}, clearFn)
}

func (a *app) scriptDebugSection(p palette, sc store.Script, st *runState) {
	errs := []string{}
	if st != nil && st.err != nil {
		errs = append(errs, st.err.Error())
	}
	if rf := a.refreshStateOf(sc.ID); rf.phase == refreshError && strings.TrimSpace(rf.errMsg) != "" {
		if !containsString(errs, strings.TrimSpace(rf.errMsg)) {
			errs = append(errs, strings.TrimSpace(rf.errMsg))
		}
	}
	var logs []string
	if st != nil {
		logs = st.res.Logs
	}
	if len(errs) == 0 {
		if logErr := latestLogError(logs); logErr != "" {
			errs = append(errs, logErr)
		}
	}
	errMsg := strings.Join(errs, "\n")
	a.componentDebugSection(p, "sc:"+sc.ID, errMsg != "", errMsg, logs, func() {
		a.refreshScript(sc)
		a.syncMenuBar()
	}, nil)
}

func latestLogError(logs []string) string {
	for i := len(logs) - 1; i >= 0; i-- {
		line := strings.TrimSpace(logs[i])
		if len(line) >= 11 && line[0] == '[' && line[3] == ':' && line[6] == ':' && line[9] == ']' {
			line = strings.TrimSpace(line[10:])
		}
		if strings.HasPrefix(line, "OK ") {
			return ""
		}
		if strings.HasPrefix(line, "[error]") {
			return strings.TrimSpace(strings.TrimPrefix(line, "[error]"))
		}
	}
	return ""
}

func containsString(list []string, target string) bool {
	for _, it := range list {
		if it == target {
			return true
		}
	}
	return false
}

// componentDebugSection renders runtime errors and captured console/$metrix.log
// lines for a Menubar component so users can diagnose fetch or script failures.
func (a *app) componentDebugSection(p palette, keyPrefix string, hasErr bool, errMsg string, logs []string, onRefresh func(), onClearLogs func()) {
	c := ui.Current()
	openSig := ui.NewSignal(a.barDebugOpen || hasErr)
	ui.Watch(openSig.Get, func(v, _ bool) {
		a.barDebugOpen = v
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("调试日志")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				if hasErr {
					chip(tr("报错"), p.up, p.up.Alpha(0.14))
				} else {
					chip(tr("正常"), p.down, p.down.Alpha(0.12))
				}
				if len(logs) > 0 {
					chip(fmt.Sprintf(tr("%d 条日志"), len(logs)), p.muted, p.chip)
				}
				ui.Spacer()
				ui.Dynamic(func() {
					lbl := tr("展开")
					if openSig.Get() {
						lbl = tr("收起")
					}
					btn(lbl).OnClick(func() {
						openSig.Set(!openSig.Peek())
					})
				})
			})

			ui.Show(openSig.Get, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					if errMsg != "" {
						ui.Column().Style(s.Width(s.Fill), s.Radius(8), s.Padding(8, 10), s.Background(p.up.Alpha(0.08)), s.BorderWidth(1), s.BorderColor(p.up.Alpha(0.28)), s.Gap(3)).Children(func() {
							ui.Text(tr("错误详情")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.up))
							ui.Text(errMsg).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(p.up))
						})
					}
					if len(logs) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Radius(8), s.Padding(8, 10), s.Background(p.hover), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(3)).Children(func() {
							start := 0
							if len(logs) > 40 {
								start = len(logs) - 40
							}
							for i := start; i < len(logs); i++ {
								line := logs[i]
								col := p.muted
								if strings.HasPrefix(line, "[error]") || strings.Contains(strings.ToLower(line), "error") {
									col = p.up
								}
								ui.Text(line).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(col))
							}
						})
					} else if errMsg == "" {
						ui.Text(tr("暂无运行日志")).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
					}

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
						if errMsg != "" || len(logs) > 0 {
							btn(tr("复制日志")).OnClick(func() {
								var b strings.Builder
								if errMsg != "" {
									b.WriteString("ERROR:\n")
									b.WriteString(errMsg)
									b.WriteString("\n")
								}
								if len(logs) > 0 {
									if b.Len() > 0 {
										b.WriteString("\nLOGS:\n")
									}
									for _, l := range logs {
										b.WriteString(l)
										b.WriteByte('\n')
									}
								}
								copyText(strings.TrimSpace(b.String()))
								if c != nil {
									c.Toast(tr("已复制调试日志"))
								}
							})
						}
						if onClearLogs != nil {
							btn(tr("清空")).OnClick(onClearLogs)
						}
						ui.Spacer()
						if onRefresh != nil {
							btn(tr("重试刷新")).OnClick(onRefresh)
						}
					})
				})
			})
		})
	})
}

func barCategoryLabel(cat string) string {
	switch strings.ToLower(strings.TrimSpace(cat)) {
	case "":
		return ""
	case "weather":
		return tr("天气")
	case "finance":
		return tr("财经")
	case "system":
		return tr("系统")
	case "developer", "dev":
		return tr("开发")
	case "productivity":
		return tr("效率")
	default:
		return cat
	}
}

func barRelativeTime(updated, now time.Time) string {
	if updated.IsZero() {
		return tr("未更新")
	}
	d := now.Sub(updated)
	if d < time.Minute {
		return tr("刚刚")
	}
	mins := int(d.Minutes())
	if mins < 60 {
		return fmt.Sprintf(tr("%d 分钟前"), mins)
	}
	hrs := int(d.Hours())
	return fmt.Sprintf(tr("%d 小时前"), hrs)
}

const (
	dockSideWidth    = 324
	dockBottomHeight = 250
)

type dockGroups struct {
	left, right, bottom, shortcut []store.Script
}

// collectDockGroups gathers all enabled .bar and menubar dock targets in a single pass.
func (a *app) collectDockGroups() dockGroups {
	var g dockGroups
	if a.store == nil {
		return g
	}
	for _, sc := range a.menuManageScripts() {
		pl := a.placementFor(sc)
		if !pl.Enabled {
			continue
		}
		if pl.LeftSidebar {
			g.left = append(g.left, sc)
		}
		if pl.RightSidebar {
			g.right = append(g.right, sc)
		}
		if pl.BottomBar {
			g.bottom = append(g.bottom, sc)
		}
		if pl.Shortcut {
			g.shortcut = append(g.shortcut, sc)
		}
	}
	return g
}

func (a *app) placementFor(sc store.Script) store.BarPlacement {
	return a.specOf(sc).Placement(caps.OS(), a.set.Placement(sc.ID, sc.IsBar()))
}

// dockInsets returns the desktop widths/heights currently occupied by enabled docked panels.
func (a *app) dockInsets() (leftW, rightW, bottomH float32) {
	if a.compact || len(a.set.Components) == 0 || a.store == nil {
		return 0, 0, 0
	}
	for id, c := range a.set.Components {
		if !c.Enabled || c.Dock.Slot == "" {
			continue
		}
		sc, ok := a.store.Script(id)
		if !ok {
			continue
		}
		pl := a.placementFor(sc)
		if !pl.Enabled {
			continue
		}
		if pl.LeftSidebar {
			leftW = dockSideWidth
		}
		if pl.RightSidebar {
			rightW = dockSideWidth
		}
		if pl.BottomBar {
			bottomH = dockBottomHeight
		}
	}
	return leftW, rightW, bottomH
}

// barThemeLockedByLiveSurface reports whether another active live surface (such
// as a menu bar flyout, desktop widget, or floating bar popover) owns the
// shared runtime's env.theme so an in-app preview override or light-mode HUD
// mismatch must not ping-pong SetTheme against SetAppearance.
func (a *app) barThemeLockedByLiveSurface(id string, sp bar.Spec, themeChoice int) bool {
	flyoutVisible := false
	if f := a.barFlyouts[id]; f != nil && f.IsVisible() {
		flyoutVisible = true
	}
	if strings.EqualFold(strings.TrimSpace(sp.Material), "hud") && (flyoutVisible || a.barFlyoutActive[id]) {
		return true
	}
	if themeChoice == barThemeAuto {
		return flyoutVisible
	}
	pl := a.barPlacement(id)
	return flyoutVisible || a.desktopWins[id] != nil || pl.LeftSidebar || pl.RightSidebar || pl.BottomBar ||
		a.homePreviewID == id || (a.floatingBarFlyout != nil && a.floatingBarFlyoutID.Peek() == id)
}

func (a *app) barStageInst(sc store.Script) *bar.Instance {
	if a.barDraftInst != nil && a.draft.ID == sc.ID && !a.barDraftInst.Snapshot().Retired() && a.barDraftInst.Spec().MatchesSource(sc.Source) {
		return a.barDraftInst
	}
	return a.barInsts[sc.ID]
}

// barSnapshotForTheme ensures the .bar runtime matches themeChoice and returns its latest snapshot.
func (a *app) barSnapshotForTheme(sc store.Script, themeChoice int) (bar.Spec, barui.Theme, bar.Snapshot, error) {
	th := barThemeFor(themeChoice)
	if !a.barPlacement(sc.ID).Enabled {
		sp, err := a.barSpecOf(sc)
		return sp, th, bar.Snapshot{Error: tr("已停用")}, err
	}
	themeStr := "dark"
	if !th.Dark {
		themeStr = "light"
	}
	if a.barInsts[sc.ID] == nil && !a.barPinnedInWarmPool(sc.ID) {
		if snap, ok := a.cachedBarSnapshot(sc, themeStr, curLang()); ok {
			sp, err := a.barSpecOf(sc)
			return sp, th, snap, err
		}
	}
	inst, sp, err := a.ensureBarInstance(sc)
	var snap bar.Snapshot
	if err == nil && inst != nil {
		if !a.barThemeLockedByLiveSurface(sc.ID, sp, themeChoice) {
			inst.SetTheme(themeStr)
		}
		snap = inst.Snapshot()
	} else if err != nil {
		snap.Error = err.Error()
	}
	return sp, th, snap, err
}

// barEditorSnapshot returns a preview snapshot for a.draft without replacing the
// live menu bar runtime in a.barInsts when the draft is unsaved or stale.
func (a *app) barEditorSnapshot(sc store.Script, themeChoice int) (bar.Spec, barui.Theme, bar.Snapshot, error) {
	if !a.barPlacement(sc.ID).Enabled {
		a.closeBarDraftInst()
		return a.barSnapshotForTheme(sc, themeChoice)
	}
	if saved, ok := a.store.Script(sc.ID); ok && saved.Source == sc.Source {
		a.closeBarDraftInst()
		return a.barSnapshotForTheme(saved, themeChoice)
	}
	th := barThemeFor(themeChoice)
	themeStr := "dark"
	if !th.Dark {
		themeStr = "light"
	}
	sp, err := bar.Parse(sc.Source)
	if err == nil {
		if resolved := spec.Resolve(spec.BarMeta(sp)).ForScript(sc); !resolved.SupportsOS(caps.OS()) {
			err = errUnsupported(resolved)
		}
	}
	if err != nil {
		a.closeBarDraftInst()
		return bar.Spec{}, th, bar.Snapshot{Error: err.Error()}, err
	}
	if a.barDraftInst != nil && !a.barDraftInst.Snapshot().Retired() && a.barDraftInst.Spec().ID == sp.ID && a.barDraftInst.Spec().MatchesSource(sc.Source) {
		a.barDraftInst.SetLang(curLang())
		a.barDraftInst.SetTheme(themeStr)
		return sp, th, a.barDraftInst.Snapshot(), nil
	}
	a.closeBarDraftInst()
	var inst *bar.Instance
	inst, err = bar.NewInstance(sp, bar.Options{
		Client:      a.client,
		Inputs:      a.barInputs(sc.ID, sp),
		Lang:        curLang(),
		Theme:       themeStr,
		Offline:     a.set.Offline,
		DataDir:     bar.ComponentDataDir(a.dataDir, sc.ID),
		Commands:    appCommandBridge{a},
		Credentials: a.credMgr,
		OnUpdate: func(snap bar.Snapshot) {
			a.postBarFor(draftKey, func() {
				if a.barDraftInst != inst || snap.Retired() {
					return
				}
			})
		},
	})
	if err != nil {
		return sp, th, bar.Snapshot{Error: err.Error()}, err
	}
	a.barDraftInst = inst
	return sp, th, inst.Snapshot(), nil
}

func (a *app) scriptMenuWorkspace(p palette, sc store.Script, compact bool) {
	resolveScriptState := func() (store.Script, engine.Meta, error, []int, map[string]float64, *runState, store.BarPlacement, bool, string, string) {
		curSC, ok := a.store.Script(sc.ID)
		if !ok {
			curSC = sc
		}
		meta, metaErr := a.metaOf(curSC)
		idx, vals := a.viewOf(curSC.ID, meta.Dims)
		st := &runState{err: metaErr}
		if metaErr == nil {
			st = a.ensure(a.runKeyOf(curSC.ID, curSC, meta, vals), curSC, vals)
		}
		pl := a.scriptDockPlacement(curSC.ID)
		inBar := a.menuBarOn(curSC.ID)

		title := a.scriptDisplayName(curSC)
		if curSC.Name == "" && meta.Name != "" {
			title = trMeta(meta.Name)
		}
		ver := meta.Version
		if ver == "" {
			ver = "1.0"
		}
		subtitle := strings.Join([]string{tr("脚本"), "v" + ver, originLabel(a.originOf(curSC))}, " · ")
		return curSC, meta, metaErr, idx, vals, st, pl, inBar, title, subtitle
	}

	if compact {
		curSC, _, _, _, _, _, _, inBar, title, subtitle := resolveScriptState()
		meta, _ := a.metaOf(curSC)
		ui.Column().
			Style(s.Width(s.Fill), s.BorderColor(p.hairline), s.Padding(14, 20), s.Gap(8), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					widgetIcon(meta.Icon, 18, p.accent)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.FontSize(15), s.FontWeight(650), s.SingleLine(true), s.Ellipsis("…"))
						ui.Text(subtitle).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
					})
					if !isMobile() {
						enabled := inBar
						a.menuBarSwitch(&enabled, curSC, "sc-ws-menu:"+curSC.ID, func() {
							a.bump()
						})
					}
					a.refreshGhostButton("sc-ws-ref:"+curSC.ID, curSC.ID, func() {
						a.refreshScript(curSC)
						a.syncMenuBar()
					})
					moreBtn := ghostIconBtn(barMoreSVG, tr("更多操作"), a.barMoreOpen)
					moreBtn.OnClick(func() {
						a.barMoreOpen = !a.barMoreOpen
						a.bump()
					})
					ui.PopoverBase(moreBtn, bindOpenSig(&a.barMoreOpen, a.bump), func(panel ui.Element) {
						paperPopoverPanel(p, panel, 196).Children(func() {
							a.componentMoreItems(p, curSC, func() {
								a.barMoreOpen = false
								a.bump()
							})
						})
					})
				})
			})
	}

	decl, hasUI, _ := a.scriptDataCap(sc)
	stageMode := a.effectiveBarStageMode(sc)
	inDataMode := stageMode == 1 && decl != nil

	previewStage := func() {
		curSC, meta, _, _, _, st, _, _, _, subtitle := resolveScriptState()
		if inDataMode {
			a.fabricDataStage(p, curSC, decl, compact)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(tr("预览")).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted))
			if !compact && subtitle != "" {
				ui.Text("· "+subtitle).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"))
			}
			ui.Spacer()
			if compact {
				a.barThemeSwitcher(p)
			}
		})

		stageBG := s.Hex("#0E1117")
		if !p.dark {
			stageBG = s.Hex("#ECEFF5")
		}
		stageAttrs := []s.Attr{
			s.Width(s.Fill), s.Background(stageBG), s.Radius(16), s.BorderWidth(1),
			s.BorderColor(p.hairline), s.Padding(24), s.Align(s.Center), s.Justify(s.Center),
		}
		if !compact {
			stageAttrs = append(stageAttrs, s.Grow(1), s.MinHeight(560))
		}
		ui.Column().Style(stageAttrs...).Children(func() {
			th := barThemeFor(a.barPreviewTheme)
			a.renderScriptMenuCard(curSC, st, meta, th, false)
		})
	}
	renderInspector := func() {
		if inDataMode {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricDataInspector(pal(), sc, decl)
			})
			return
		}
		a.scriptMenuInspectorSplit(p, sc.ID)
		if decl != nil {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricQuickBridgeSummary(pal(), sc, decl)
			})
		}
	}

	if compact {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(16)).Children(func() {
			if hasUI && decl != nil {
				m := stageMode
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					paperSegmented(&m, func() { a.setBarStageMode(sc.ID, m) }, tr("预览"), tr("数据"))
					ui.Spacer()
				})
			}
			ui.Dynamic(func() {
				a.trackUI()
				previewStage()
			})
			renderInspector()
		})
		return
	}

	if a.barStagePercent <= 0 {
		a.barStagePercent = 68
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16, 20)).Children(func() {
		ui.SplitPercent(bindFloat32Sig(&a.barStagePercent, nil), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Padding(0, 14, 0, 0)).Children(func() {
				ui.Dynamic(func() {
					a.trackUI()
					previewStage()
				})
			})
		}, func() {
			ui.ScrollView().TrackScroll(a.scrollState("bar:inspector:"+sc.ID)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(0, 0, 16, 14)).Children(func() {
					renderInspector()
				})
			})
		}).Reset(68).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// scriptMenuInspectorSplit isolates varRow from background bar UI refreshes so
// typing into script parameter fields never loses focus.
func (a *app) scriptMenuInspectorSplit(p palette, scID string) {
	resolve := func() (store.Script, engine.Meta, []int, *runState, store.BarPlacement, bool, bool) {
		curSC, ok := a.store.Script(scID)
		if !ok {
			return store.Script{}, engine.Meta{}, nil, nil, store.BarPlacement{}, false, false
		}
		meta, metaErr := a.metaOf(curSC)
		idx, vals := a.viewOf(curSC.ID, meta.Dims)
		st := &runState{err: metaErr}
		if metaErr == nil {
			st = a.ensure(a.runKeyOf(curSC.ID, curSC, meta, vals), curSC, vals)
		}
		pl := a.scriptDockPlacement(curSC.ID)
		inBar := a.menuBarOn(curSC.ID)
		return curSC, meta, idx, st, pl, inBar, true
	}

	type scriptPlacementKey struct {
		skin string
		mode string
		lang string
		id   string
	}
	ui.DynamicOn(func() scriptPlacementKey {
		a.trackUI()
		return scriptPlacementKey{
			skin: skinSig.Get(),
			mode: themeModeSig.Get(),
			lang: langSig.Get(),
			id:   scID,
		}
	}, func(k scriptPlacementKey) {
		curSC, _, _, st, pl, inBar, ok := resolve()
		if !ok {
			return
		}
		var res engine.Result
		if st != nil {
			res = st.res
		}
		a.scriptMenuPlacementSection(pal(), curSC, res, pl, inBar)
	})

	resolveMeta := func() (store.Script, engine.Meta, bool) {
		curSC, ok := a.store.Script(scID)
		if !ok {
			return store.Script{}, engine.Meta{}, false
		}
		meta, _ := a.metaOf(curSC)
		return curSC, meta, true
	}

	type varsBlockKey struct {
		skin    string
		mode    string
		lang    string
		id      string
		schema  string
		hasDims bool
	}
	ui.DynamicOn(func() varsBlockKey {
		a.trackUI()
		_, meta, ok := resolveMeta()
		k := varsBlockKey{
			skin: skinSig.Get(),
			mode: themeModeSig.Get(),
			lang: langSig.Get(),
			id:   scID,
		}
		if ok {
			k.schema = varsSchemaKey(meta.Vars)
			k.hasDims = len(meta.Dims) > 0
		}
		return k
	}, func(k varsBlockKey) {
		if k.schema == "" && !k.hasDims {
			return
		}
		cp := pal()
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(tr("输入参数")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(cp.muted))
			ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(cp.card), s.BorderWidth(1), s.BorderColor(cp.border), s.Padding(12), s.Gap(10)).Children(func() {
				if k.schema != "" {
					curSC, meta, _, _, _, _, ok := resolve()
					if ok && len(meta.Vars) > 0 {
						a.varRow(curSC, meta)
					}
				}
				if k.hasDims {
					ui.Dynamic(func() {
						a.trackUI()
						_, meta, idx, _, _, _, ok := resolve()
						if ok && len(meta.Dims) > 0 {
							a.dimRow(idx, meta.Dims)
						}
					})
				}
			})
		})
	})

	ui.Dynamic(func() {
		a.trackUI()
		curSC, meta, _, st, _, _, ok := resolve()
		if !ok {
			return
		}
		cp := pal()
		ver := meta.Version
		if ver == "" {
			ver = "1.0"
		}
		a.componentSourceSummary(cp, curSC, ver, tr("脚本"), trMeta(meta.Description), func() {
			a.refreshScript(curSC)
			a.syncMenuBar()
		})
		a.scriptDebugSection(cp, curSC, st)
	})
}

func (a *app) scriptMenuPlacementSection(p palette, sc store.Script, res engine.Result, pl store.BarPlacement, inBar bool) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("显示位置")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		if isMobile() {
			ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12)).Children(func() {
				ui.Text(tr("移动端在应用内「菜单管理」与首页卡片中显示")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border)).Children(func() {
			labels := []string{tr("浮动面板"), tr("下拉菜单"), tr("打开详情")}
			a.barPlacementRow(p, barMenuBarSVG, tr("菜单栏"), true, func() {
				ui.Show(func() bool {
					a.trackUI()
					return a.menuBarOn(sc.ID)
				}, func() {
					a.boundSelect("sc-mode:"+sc.ID, labels, func() int {
						a.trackUI()
						modeStr, _ := a.scriptMenuBarKind(sc, res)
						switch modeStr {
						case "menu":
							return 1
						case "open":
							return 2
						default:
							return 0
						}
					}, func(modeIdx int) {
						next := a.scriptDockPlacement(sc.ID)
						switch modeIdx {
						case 0:
							next.MenuBarMode = "panel"
						case 1:
							next.MenuBarMode = "menu"
						case 2:
							next.MenuBarMode = "open"
						}
						a.setBarPlacement(sc.ID, next)
						a.bump()
					})
				})
				a.boundSwitch("sc-menu-on:"+sc.ID, func() bool {
					a.trackUI()
					return a.menuBarOn(sc.ID)
				}, func(on bool) {
					if on != a.menuBarOn(sc.ID) {
						a.toggleMenuBar(sc.ID)
						a.bump()
					}
				})
			})
			if a.supportsDesktopWidget(sc) {
				a.desktopWidgetPlacementRow(p, sc.ID)
				a.barSecondaryPlacements(p, sc.ID, pl, true)
			}
		})
	})
}

func renderScriptMenuItems(items []*mygo.MenuItem, th barui.Theme) {
	for index, item := range items {
		if item.Type == mygo.MenuItemSeparator {
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Border))
			continue
		}
		active := !item.Disabled && (item.Click != nil || len(item.Submenu) > 0)
		row := ui.ButtonBase().Key(fmt.Sprintf("scm-%d", index)).Label(item.Label).Disabled(!active).
			Style(s.Width(s.Fill), s.Padding(6, 8), s.Radius(7), s.Align(s.Center), s.Gap(6))
		ink := th.TextMuted
		if active {
			ink = th.Text
			row.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(th.SurfaceHover)), s.Pressed(s.Background(th.SurfacePressed)))
		}
		row.Children(func() {
			if item.Checked {
				ui.Text("✓").Style(s.FontSize(12), s.TextColor(th.Accent))
			}
			ui.Text(item.Label).Style(s.FontSize(12), s.Grow(1), s.MinWidth(0), s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…"))
			if item.Badge != "" {
				ui.Text(item.Badge).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(th.TextMuted))
			}
			if len(item.Submenu) > 0 {
				ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(th.TextMuted))
			}
		})
		if !active {
			continue
		}
		if len(item.Submenu) > 0 {
			open := ui.NewSignal(false)
			row.OnClick(func() { open.Set(!open.Peek()) })
			ui.Show(open.Get, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, 12)).Children(func() {
					renderScriptMenuItems(item.Submenu, th)
				})
			})
		} else {
			row.OnClick(func() { item.Click(item, nil) })
		}
	}
}

func (a *app) renderScriptMenuCard(sc store.Script, st *runState, meta engine.Meta, th barui.Theme, vibrant bool) {
	iconName := meta.Icon
	title := tr(sc.Name)
	if st.res.Icon != "" {
		iconName = st.res.Icon
	}
	if st.res.Title != "" {
		title = st.res.Title
	}
	cardAttrs := []s.Attr{s.Width(300), s.Padding(10, 16, 16, 16), s.Gap(14)}
	if vibrant {
		cardAttrs = append(cardAttrs, s.Background(s.Transparent))
	} else {
		cardAttrs = append(cardAttrs, s.Background(th.Surface), s.Radius(14), s.BorderWidth(1), s.BorderColor(th.Border))
	}
	ui.Themed(brandDefault.theme(th.Dark)).
		Style(cardAttrs...).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Align(s.Center), s.Gap(6)).Children(func() {
				widgetIcon(iconName, 13, th.Accent)
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(th.Text), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
				if st.res.MenuBar != nil && st.res.MenuBar.Title != "" {
					chip(st.res.MenuBar.Title, th.Accent, th.Accent.Alpha(0.14))
				}
				a.refreshIconButton("sc-ref:"+sc.ID, sc.ID, tr("刷新"), 26, 13, true, th.SurfaceHover, th.TextMuted, th.Accent, th.Success, th.Danger, func() {
					a.refreshScript(sc)
				})
			})
			switch {
			case st.loading:
				ui.Text(tr("加载中…")).Style(s.FontSize(12), s.TextColor(th.TextMuted))
			case st.err != nil:
				ui.Text(st.err.Error()).Style(s.FontSize(12), s.TextColor(th.Danger))
			default:
				comp, viewRes, subStyle := resolveComponent(st.res, a.styles[sc.ID])
				selfHero := isSelfHeroResult(comp, viewRes, -1)
				if !selfHero {
					if st.res.Big != "" {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
								ui.Text(st.res.Big).
									ContentTransition(ui.ContentTransition{Numeric: true}).
									Style(s.FontSize(46), s.FontWeight(300), s.LetterSpacing(-2), s.FontFeatures("tnum"), s.TextColor(th.Text), s.SingleLine(true), s.Ellipsis("…"))

								if st.res.Sub != "" {
									ui.Text(st.res.Sub).Style(s.FontSize(12.5), s.TextColor(th.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
								}
							})
							widgetIcon(iconName, 40, th.Accent)
						})
					} else if st.res.Sub != "" {
						ui.Text(st.res.Sub).Style(s.FontSize(12.5), s.TextColor(th.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
					}
				}
				if comp != nil {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Border))
					comp.RenderCard(ComponentRenderReq{
						App: a, Script: sc, Result: viewRes, Style: subStyle,
						Size: 1, Width: 268, Height: 140, Selected: a.selOf(sc.ID), Now: a.now(),
					})
				}
				if len(st.res.Menu) > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Border))
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						renderScriptMenuItems(a.menuEntryItemsWithState(sc, st, st.res.Menu, 0), th)
					})
				} else if len(st.res.Lines) > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(th.Border))
					ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
						for i, line := range st.res.Lines {
							if i >= 4 {
								break
							}
							ui.Text(line).Style(s.FontSize(12), s.TextColor(th.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
						}
					})
				}
			}
		})
}

func (a *app) renderDockedBarPanel(sc store.Script, p palette, onClose func()) {
	title := a.scriptDisplayName(sc)
	iconName := "gauge"
	th := barThemeFor(barThemeAuto)
	if sc.IsBar() {
		sp, _ := a.barSpecOf(sc)
		if sc.Name == "" && sp.Title != "" {
			title = trMeta(sp.Title)
		}
		iconName = barIconName(sp.Icon)
	} else {
		meta, _ := a.metaOf(sc)
		iconName = meta.Icon
		if sc.Name == "" && meta.Name != "" {
			title = trMeta(meta.Name)
		}
	}

	ui.Column().Key("dock:" + sc.ID).Style(s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(300), s.Align(s.Center), s.Gap(6)).Children(func() {
			widgetIcon(iconName, 13, p.muted).Style(s.NoShrink(true))
			ui.Text(title).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.Shrink(1), s.MinWidth(0))
			ghostIconBtn(icon("maximize-2"), tr("打开组件详情"), false).OnClick(func() {
				a.router.Push("/full/" + sc.ID)
			})
			ghostIconBtn(icon("x"), tr("关闭"), false).OnClick(func() {
				onClose()
			})
		})
		if sc.IsBar() {
			a.liveBarPanel(sc, "dock")
		} else {
			meta, metaErr := a.metaOf(sc)
			_, vals := a.viewOf(sc.ID, meta.Dims)
			st := &runState{err: metaErr}
			if metaErr == nil {
				st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
			}
			a.renderScriptMenuCard(sc, st, meta, th, false)
		}
	})
}

func (a *app) liveBarPanel(sc store.Script, surface string) {
	ui.Dynamic(func() {
		a.trackBarComponentUI(sc.ID)
		m := a.presentComponent(sc, componentWindowRequest{Surface: "dock", Theme: barThemeAuto})
		sp, th, snap := m.BarSpec, m.BarTheme, m.BarSnapshot
		a.barRenderPanel(snap, th, 300, sp.Material, "barui:"+sc.ID+":"+surface, a.barInsts[sc.ID])
	})
}

func (a *app) barShortcutOverlay(p palette) {
	if a.barOverlayID == "" {
		return
	}
	sc, ok := a.store.Script(a.barOverlayID)
	if !ok {
		a.barOverlayID = ""
		return
	}
	if pl := a.placementFor(sc); !pl.Enabled || !pl.Shortcut {
		a.barOverlayID = ""
		return
	}

	open := true
	openSig := bindOpenSig(&open, func() {
		a.barOverlayID = ""
		a.bump()
	})
	ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(24), s.Background(s.Hex("#000000").Alpha(0.38)))
		panel.Style(s.Gap(8), s.Align(s.End)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(10), s.Background(p.card.Alpha(0.92)), s.BorderWidth(1), s.BorderColor(p.border)).Children(func() {
				btn(tr("打开组件详情")).OnClick(func() {
					a.barOverlayID = ""
					a.router.Push("/full/" + sc.ID)
					a.bump()
				})
				btn(tr("关闭")).OnClick(func() {
					a.barOverlayID = ""
					a.bump()
				})
			})
			if sc.IsBar() {
				a.liveBarPanel(sc, "overlay")
			} else {
				meta, metaErr := a.metaOf(sc)
				_, vals := a.viewOf(sc.ID, meta.Dims)
				st := &runState{err: metaErr}
				if metaErr == nil {
					st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
				}
				a.renderScriptMenuCard(sc, st, meta, barThemeFor(barThemeAuto), false)
			}
		})
	})
}
