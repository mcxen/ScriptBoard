package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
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
	a.barCookieOpen = false
	a.barCookieURL = ""
	a.barCookieInput = ""
	a.barCookieNote = ""
}

func (a *app) barView(c *ui.Context, compact bool) {
	p := pal(c)
	all := a.menuManageScripts()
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

	// Filter component list by search query.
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
		if strings.Contains(hay, q) {
			filtered = append(filtered, sc)
		}
	}

	renderSelected := func(isCompact bool) {
		if selected == nil {
			return
		}
		if selected.IsBar() {
			a.barWorkspace(c, p, *selected, isCompact)
		} else {
			a.scriptMenuWorkspace(c, p, *selected, isCompact)
		}
	}

	if compact {
		sc := ui.Scroll(c).Fill()
		if isMobile() {
			sc = sc.Scrollbars(false)
		}
		sc.Children(func() {
			ui.Column(c).FillWidth().Padding(pad(true)).Gap(12).Children(func() {
				a.barRail(c, p, filtered, len(all), true)
				a.barImportBox(c, p)
				renderSelected(true)
			})
		})
		return
	}

	if a.barRailWidth <= 0 {
		a.barRailWidth = 220
	}
	ui.Split(c, &a.barRailWidth, func() {
		ui.Column(c).
			Fill().
			Background(p.sidebar).
			BorderWidth(0, 1, 0, 0).
			BorderColor(p.hairline).
			Padding(14, 12).
			Gap(10).
			Children(func() {
				a.barRail(c, p, filtered, len(all), false)
			})
	}, func() {
		ui.Column(c).Fill().Children(func() {
			if a.barImportOpen {
				ui.Column(c).Padding(16, 20, 0, 20).Children(func() {
					a.barImportBox(c, p)
				})
			}
			if selected == nil {
				ui.Column(c).Grow(1).Center().Padding(24).Children(func() {
					empty(c, "gauge", tr("还没有组件"), tr("点击左上角 + 导入 .bar 组件文件。"))
				})
				return
			}
			renderSelected(false)
		})
	}).SplitReset(220).Fill()
}

func (a *app) barRail(c *ui.Context, p palette, filtered []store.Script, total int, compact bool) {
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		textInput(c, &a.barSearch, tr("搜索")).Grow(1).MinWidth(0)
		if compact {
			if action.ActionIcon(c, icon("plus"), action.ActionIconProps{
				Size:  theme.Small,
				Title: tr("导入 .bar 组件"),
			}).Clicked() {
				a.barImportOpen = !a.barImportOpen
				a.barImportErr = ""
			}
		}
	})

	ui.Row(c).AlignItems(ui.Center).Padding(4, 6).Gap(6).Children(func() {
		ui.Text(c, tr("概览")).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
		ui.Spacer(c)
		ui.Text(c, fmt.Sprintf("%d", total)).FontSize(fsTiny).TextColor(p.faint)
	})

	listBody := func() {
		var bars, scripts []store.Script
		for _, sc := range filtered {
			if sc.IsBar() {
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

			row := ui.Row(c.Key("bar-item:"+sc.ID)).
				FillWidth().
				AlignItems(ui.Center).
				Gap(8).
				Padding(8, 10).
				Radius(radControl).
				Cursor(ui.CursorPointer)
			switch {
			case active:
				row = row.Background(p.rowSel)
				if !p.dark {
					row = row.BorderWidth(1).BorderColor(p.hairline)
				}
			case row.Hovered():
				row = row.Background(p.hover)
			}
			if row.Children(func() {
				ui.Icon(c, icon(iconName)).FontSize(15).TextColor(p.text)
				ui.Text(c, title).FontSize(fsSmall).FontWeight(500).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				dotCol := p.faint.Alpha(0.45)
				if a.menuItemActive(sc) {
					dotCol = p.accent
				}
				ui.Box(c).Size(7, 7).Radius(3.5).Background(dotCol)
			}).Clicked() {
				a.selectBarComponent(sc.ID)
			}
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
			disc := ui.CollapsibleBase(c.Key("bar-cat:"+key), openPtr)
			hdr := disc.Trigger.
				FillWidth().
				Padding(5, 6).
				Radius(radControl).
				AlignItems(ui.Center).
				Gap(5)
			if hdr.Hovered() {
				hdr.Background(p.hover)
			}
			hdr.Children(func() {
				ui.Icon(c, icon("chevron-right")).FontSize(11).TextColor(p.muted).Rotate(90 * disc.Progress())
				ui.Text(c, label).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
				ui.Spacer(c)
				ui.Text(c, fmt.Sprintf("%d", len(list))).FontSize(fsTiny).TextColor(p.faint)
			})
			disc.Panel(func() {
				for _, sc := range list {
					renderItem(sc)
				}
			})
		}
		renderGroup("bar", tr(".bar 组件"), bars)
		renderGroup("script", tr("脚本菜单"), scripts)
		if len(filtered) == 0 {
			ui.Text(c, tr("没有匹配的组件")).FontSize(fsTiny).TextColor(p.faint).Padding(8)
		}
	}

	if compact {
		ui.Column(c).FillWidth().Gap(4).Children(listBody)
		return
	}
	ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(3).Children(listBody)
	})
}

func (a *app) barImportBox(c *ui.Context, p palette) {
	if !a.barImportOpen {
		return
	}
	card(c).FillWidth().Padding(14).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, tr("导入 .bar 组件")).FontSize(fsBody).FontWeight(600)
			ui.Spacer(c)
			if a.win != nil {
				if btn(c, tr("选择 .bar 文件")).Clicked() {
					a.openBarFileDialog()
				}
			}
		})
		hint(c, tr("选择一个标杆样式一键创建，或粘贴/导入自定义 .bar XML。"))
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, tr("参考样式模板")).FontSize(fsSmall).FontWeight(500).TextColor(p.muted)
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for _, tpl := range bar.Templates() {
					tpl := tpl
					box := ui.Column(c.Key("bar-tpl:" + tpl.ID)).
						Grow(1).MinWidth(180).Padding(12).Gap(6).
						Radius(10).Background(p.chip)
					if box.Hovered() {
						box = box.Background(p.hover)
					}
					box.Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Icon(c, icon(barIconName(tpl.Icon))).FontSize(14).TextColor(p.accent)
							ui.Text(c, tpl.Name).FontSize(fsSmall).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
							ui.Text(c, tpl.Style).FontSize(fsTiny).TextColor(p.faint).SingleLine()
						})
						ui.Text(c, tpl.Description).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Spacer(c)
							if btn(c, tr("使用模板")).Clicked() {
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
							}
						})
					})
				}
			})
		})
		textArea(c, &a.barImportText, "<bar id=\"...\" title=\"...\">...</bar>", 6).Font("monospace").FontSize(fsSmall)
		if a.barImportErr != "" {
			ui.Text(c, a.barImportErr).FontSize(fsSmall).TextColor(p.up)
		}
		ui.Row(c).Gap(8).Children(func() {
			if primaryBtn(c, tr("导入")).Clicked() {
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
			}
			if btn(c, tr("关闭")).Clicked() {
				a.barImportOpen = false
				a.barImportErr = ""
			}
		})
	})
}

func (a *app) barWorkspace(c *ui.Context, p palette, sc store.Script, compact bool) {
	sp, _, snap, _ := a.barSnapshotForTheme(c, sc, a.barPreviewTheme)
	pl := a.barPlacement(sc.ID)

	title := a.scriptDisplayName(sc)
	if title == "" {
		title = trMeta(sp.Title)
	}
	ver := sp.Version
	if ver == "" {
		ver = "1.0.0"
	}
	subParts := []string{}
	if cat := barCategoryLabel(sp.Category); cat != "" {
		subParts = append(subParts, cat)
	}
	subParts = append(subParts, "v"+ver)
	switch st := a.refreshStateOf(sc.ID); st.phase {
	case refreshRunning:
		subParts = append(subParts, tr("刷新中…"))
	case refreshOK:
		subParts = append(subParts, tr("已刷新"))
	case refreshError:
		subParts = append(subParts, tr("刷新失败"))
	default:
		subParts = append(subParts, fmt.Sprintf(tr("更新于 %s"), barRelativeTime(snap.UpdatedAt, a.now())))
	}
	subtitle := strings.Join(subParts, " · ")

	// On desktop, the fused traffic-light top bar owns the component title,
	// enabled toggle, theme switcher, refresh, home pin, edit, and more menu
	// so the component name and controls never appear twice.
	if compact {
		ui.Column(c).
			FillWidth().
			BorderWidth(0, 0, 1, 0).
			BorderColor(p.hairline).
			Padding(14, 20).
			Gap(8).
			Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Icon(c, icon(barIconName(sp.Icon))).FontSize(18).TextColor(p.accent)
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, title).FontSize(15).FontWeight(650).SingleLine().Ellipsis("…")
						ui.Text(c, subtitle).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.muted).SingleLine().Ellipsis("…")
					})

					enabled := pl.Enabled
					if sw(c, &enabled).Changed() {
						pl.Enabled = enabled
						a.setBarPlacement(sc.ID, pl)
					}
					a.refreshGhostButton(c, "bar-ws-ref:"+sc.ID, sc.ID, func() {
						a.refreshBar(sc.ID)
					})
					moreBtn := ghostIconBtn(c, barMoreSVG, tr("更多操作"), a.barMoreOpen)
					if moreBtn.Clicked() {
						a.barMoreOpen = !a.barMoreOpen
					}
					ui.PopoverBase(c, moreBtn, &a.barMoreOpen, func(panel ui.Element) {
						paperPopoverPanel(p, panel, 188).Children(func() {
							if paperMenuRow(c, "pencil-line", nil, tr("在组件管理中编辑"), false, false).Clicked() {
								a.barMoreOpen = false
								a.router.Push("/edit/" + sc.ID)
							}
							homeLbl := tr("显示在首页")
							if sc.Home {
								homeLbl = tr("从首页移除")
							}
							if paperMenuRow(c, "layout-grid", nil, homeLbl, sc.Home, false).Clicked() {
								a.toggleScriptHome(sc)
								a.barMoreOpen = false
							}
							if paperMenuRow(c, "download", nil, tr("导出 .bar 源码"), false, false).Clicked() {
								a.barImportOpen = true
								a.barImportText = sc.Source
								a.barImportErr = ""
								a.barMoreOpen = false
							}
							if a.originOf(sc) != store.OriginBuiltin {
								paperMenuDivider(c, p)
								if paperMenuRow(c, "trash-2", nil, tr("删除组件"), false, true).Clicked() {
									_ = a.deleteBarComponent(sc.ID)
									a.barMoreOpen = false
								}
							}
						})
					})
				})
			})
	}

	// Workspace body: Preview stage + Right inspector
	previewStage := func() {
		a.barPreviewStageWithMeta(c, p, sc, sp, snap, pl, subtitle, compact)
	}

	inspector := func() {
		a.barInspectorSections(c, p, sc, sp, pl)
	}

	if compact {
		ui.Column(c).FillWidth().Padding(14).Gap(16).Children(func() {
			previewStage()
			inspector()
		})
		return
	}

	if a.barStagePercent <= 0 {
		a.barStagePercent = 68
	}
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Padding(16, 20).Children(func() {
		ui.SplitPercent(c, &a.barStagePercent, func() {
			ui.Column(c).Fill().Gap(10).Padding(0, 14, 0, 0).Children(previewStage)
		}, func() {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().Gap(14).Padding(0, 0, 16, 14).Children(inspector)
			})
		}).SplitReset(68).Fill()
	})
}

// barPreviewStage renders the themed interactive preview stage for a .bar component.
func (a *app) barPreviewStage(c *ui.Context, p palette, sc store.Script, sp bar.Spec, snap bar.Snapshot, pl store.BarPlacement, compact bool) {
	a.barPreviewStageWithMeta(c, p, sc, sp, snap, pl, "", compact)
}

func (a *app) barPreviewStageWithMeta(c *ui.Context, p palette, sc store.Script, sp bar.Spec, snap bar.Snapshot, pl store.BarPlacement, metaLine string, compact bool) {
	th := barThemeFor(c, a.barPreviewTheme)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, tr("预览")).FontSize(fsSmall).FontWeight(500).TextColor(p.muted)
		if !compact && metaLine != "" {
			ui.Text(c, "· "+metaLine).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.faint).SingleLine().Ellipsis("…")
		}
		ui.Spacer(c)
		if compact {
			a.barThemeSwitcher(c, p)
		}
	})

	stageBG := ui.Hex("#0E1117")
	if !p.dark {
		stageBG = ui.Hex("#ECEFF5")
	}
	stage := ui.Column(c).
		FillWidth().
		Background(stageBG).
		Radius(16).
		BorderWidth(1).
		BorderColor(p.hairline).
		Padding(24).
		Center()
	if !compact {
		stage = stage.Grow(1).MinHeight(460)
	}
	stage.Children(func() {
		trayTitle := sp.Title
		trayTip := sp.Title
		if snap.Tray != nil {
			if strings.TrimSpace(snap.Tray.Title) != "" {
				trayTitle = snap.Tray.Title
			}
			if strings.TrimSpace(snap.Tray.Tooltip) != "" {
				trayTip = snap.Tray.Tooltip
			}
		}
		ui.Column(c).Width(300).Gap(10).Children(func() {
			renderTrayPreviewBar(c, p, barIconName(sp.Icon), trayTitle, trayTip, snap.Error != "", 0)
			renderBarPanelInteractive(c, snap, th, 300, sp.Material, func(aid string) {
				a.invokeBarAction(sc.ID, aid)
			}, func(aid string, arg any) {
				a.invokeBarActionWithArg(sc.ID, aid, arg)
			})
		})
		if !pl.Enabled {
			ui.Text(c, tr("组件已停用，开启右上角开关后在对应位置显示")).
				FontSize(fsTiny).TextColor(p.muted).Padding(10, 0, 0, 0)
		}
	})
}

// barInspectorSections renders placement, inputs, credentials, cookies, and source sections for a .bar component.
func (a *app) barInspectorSections(c *ui.Context, p palette, sc store.Script, sp bar.Spec, pl store.BarPlacement) {
	if pl.Enabled {
		a.barPlacementSection(c, p, sc.ID, pl)
	}
	if len(sp.Inputs) > 0 {
		a.barInputsSection(c, p, sc.ID, sp)
	}
	if len(sp.Credentials) > 0 {
		a.barCredentialsSection(c, p, sc.ID, sp)
	}
	if len(sp.Permissions) > 0 || a.barCookieCount(sc.ID) > 0 {
		a.barCookiesSection(c, p, sc.ID, sp)
	}
	a.barSourceSection(c, p, sc, sp)
}

func (a *app) barThemeSwitcher(c *ui.Context, p palette) {
	items := []struct {
		mode int
		svg  *ui.SVG
		tip  string
	}{
		{barThemeAuto, barThemeAutoSVG, tr("跟随系统")},
		{barThemeLight, barThemeLightSVG, tr("浅色")},
		{barThemeDark, barThemeDarkSVG, tr("深色")},
	}
	ui.Row(c).
		Padding(2).
		Radius(14).
		Background(p.chip).
		BorderWidth(1).
		BorderColor(p.border).
		Gap(2).
		Children(func() {
			for _, it := range items {
				it := it
				sel := a.barPreviewTheme == it.mode
				b := ui.Row(c.Key("bar-theme-"+it.tip)).
					Size(24, 22).
					Radius(11).
					Center().
					Cursor(ui.CursorPointer).
					Tooltip(it.tip)
				fg := p.muted
				if sel {
					b = b.Background(p.rowSel)
					fg = p.text
				} else if b.Hovered() {
					b = b.Background(p.hover)
				}
				if b.Children(func() {
					ui.Icon(c, it.svg).FontSize(13).TextColor(fg)
				}).Clicked() {
					a.barPreviewTheme = it.mode
				}
			}
		})
}

func (a *app) barPlacementSection(c *ui.Context, p palette, id string, pl store.BarPlacement) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, tr("显示位置")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
		box := ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border)
		if isMobile() {
			box.Padding(12).Children(func() {
				ui.Text(c, tr("移动端在应用内「菜单管理」与首页卡片中显示")).FontSize(fsSmall).TextColor(p.muted)
			})
			return
		}
		box.Children(func() {
			// Menu bar row with mode selector (mode picker only shown when enabled).
			a.barPlacementRow(c, p, barMenuBarSVG, tr("菜单栏"), true, func() {
				if pl.MenuBar {
					modeIdx := 0
					if pl.MenuBarMode == "menu" {
						modeIdx = 1
					}
					if dropdown(c, &modeIdx, tr("浮动面板"), tr("下拉菜单")) {
						if modeIdx == 1 {
							pl.MenuBarMode = "menu"
						} else {
							pl.MenuBarMode = "panel"
						}
						a.setBarPlacement(id, pl)
					}
				}
				on := pl.MenuBar
				if sw(c, &on).Changed() {
					pl.MenuBar = on
					a.setBarPlacement(id, pl)
				}
			})

			a.barSecondaryPlacements(c, p, id, pl, false, nil)
		})
	})
}

func (a *app) barSecondaryPlacements(c *ui.Context, p palette, id string, pl store.BarPlacement, enableOnToggle bool, displayExtra func()) {
	activeCount := 0
	if pl.Display != "" {
		activeCount++
	}
	for _, on := range []bool{pl.LeftSidebar, pl.RightSidebar, pl.BottomBar, pl.Shortcut} {
		if (!enableOnToggle || pl.Enabled) && on {
			activeCount++
		}
	}
	disc := ui.CollapsibleBase(c.Key("bar-place-more:"+id), &a.barPlacementsMoreOpen)
	moreRow := disc.Trigger.
		FillWidth().
		AlignItems(ui.Center).
		Padding(9, 12).
		Gap(8).
		Cursor(ui.CursorPointer)
	if a.barPlacementsMoreOpen || disc.Progress() > 0 {
		moreRow.BorderWidth(0, 0, 1, 0).BorderColor(p.hairline)
	}
	if moreRow.Hovered() {
		moreRow.Background(p.hover)
	}
	moreRow.Children(func() {
		ui.Icon(c, icon("chevron-right")).FontSize(11).TextColor(p.muted).Rotate(90 * disc.Progress())
		ui.Text(c, tr("显示器、侧栏与快捷键")).FontSize(fsSmall).FontWeight(500).TextColor(p.muted)
		ui.Spacer(c)
		if activeCount > 0 {
			chip(c, fmt.Sprintf(tr("已启用 %d 项"), activeCount), p.accent, p.accentSoft)
		}
		toggleLbl := tr("展开")
		if a.barPlacementsMoreOpen {
			toggleLbl = tr("收起")
		}
		ui.Text(c, toggleLbl).FontSize(fsTiny).TextColor(p.faint)
	})
	disc.Panel(func() {
		a.barDisplayRow(c, p, id, pl, displayExtra)
		a.barPlacementRow(c, p, barDockLeftSVG, tr("左侧栏"), true, func() {
			on := pl.LeftSidebar
			if enableOnToggle {
				on = pl.Enabled && pl.LeftSidebar
			}
			if sw(c, &on).Changed() {
				if enableOnToggle {
					pl.Enabled = true
				}
				pl.LeftSidebar = on
				a.setBarPlacement(id, pl)
			}
		})
		a.barPlacementRow(c, p, barDockRightSVG, tr("右侧栏"), true, func() {
			on := pl.RightSidebar
			if enableOnToggle {
				on = pl.Enabled && pl.RightSidebar
			}
			if sw(c, &on).Changed() {
				if enableOnToggle {
					pl.Enabled = true
				}
				pl.RightSidebar = on
				a.setBarPlacement(id, pl)
			}
		})
		a.barPlacementRow(c, p, barDockBottomSVG, tr("底部侧栏"), true, func() {
			on := pl.BottomBar
			if enableOnToggle {
				on = pl.Enabled && pl.BottomBar
			}
			if sw(c, &on).Changed() {
				if enableOnToggle {
					pl.Enabled = true
				}
				pl.BottomBar = on
				a.setBarPlacement(id, pl)
			}
		})
		a.barPlacementRow(c, p, barKeySVG, tr("快捷键"), false, func() {
			chip(c, "Alt+W", p.muted, p.chip)
			on := pl.Shortcut
			if enableOnToggle {
				on = pl.Enabled && pl.Shortcut
			}
			if sw(c, &on).Changed() {
				if enableOnToggle {
					pl.Enabled = true
				}
				pl.Shortcut = on
				a.setBarPlacement(id, pl)
			}
		})
		if a.win != nil {
			if sum := displaysSummary(connectedDisplays()); sum != "" {
				ui.Row(c).FillWidth().Padding(0, 12, 10, 12).Children(func() {
					ui.Text(c, sum).FontSize(fsTiny).TextColor(p.faint)
				})
			}
		}
	})
}

func (a *app) barDisplayRow(c *ui.Context, p palette, id string, pl store.BarPlacement, extra func()) {
	dispIdx := 0
	switch pl.Display {
	case "internal":
		dispIdx = 1
	case "external":
		dispIdx = 2
	}
	a.barPlacementRow(c, p, barDisplaySVG, tr("显示器"), true, func() {
		if dropdown(c, &dispIdx, tr("跟随点击"), tr("内接显示器"), tr("外接显示器")) {
			switch dispIdx {
			case 1:
				pl.Display = "internal"
			case 2:
				pl.Display = "external"
			default:
				pl.Display = ""
			}
			a.setBarPlacement(id, pl)
			if extra != nil {
				extra()
			}
		}
	})
}

func (a *app) barDisplayNote(c *ui.Context, p palette) {
	if a.win == nil {
		return
	}
	if sum := displaysSummary(connectedDisplays()); sum != "" {
		ui.Text(c, sum).FontSize(fsTiny).TextColor(p.faint)
	}
}

func (a *app) barPlacementRow(c *ui.Context, p palette, svg *ui.SVG, lbl string, divider bool, right func()) {
	r := ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(10, 12).Gap(8)
	if divider {
		r = r.BorderWidth(0, 0, 1, 0).BorderColor(p.hairline)
	}
	r.Children(func() {
		ui.Icon(c, svg).FontSize(15).TextColor(p.muted)
		ui.Text(c, lbl).FontSize(fsSmall).FontWeight(500)
		ui.Spacer(c)
		right()
	})
}

func (a *app) barInputsSection(c *ui.Context, p palette, id string, sp bar.Spec) {
	saved := a.barInputs(id, sp)
	if a.barInputDrafts == nil {
		a.barInputDrafts = map[string]map[string]string{}
	}
	if a.barInputDrafts[id] == nil {
		a.barInputDrafts[id] = map[string]string{}
	}
	drafts := a.barInputDrafts[id]

	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, tr("输入参数")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
		ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(12).Gap(12).Children(func() {
			for _, in := range sp.Inputs {
				in := in
				curVal := saved[in.Name]
				ui.Column(c.Key("bar-in:" + id + ":" + in.Name)).FillWidth().Gap(5).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, trMeta(in.Label)).FontSize(fsSmall).FontWeight(500).Shrink(1).MinWidth(0)
						if in.Required {
							ui.Text(c, tr("必填")).FontSize(fsTiny).TextColor(p.faint).Shrink(0)
						}
					})

					switch in.Type {
					case "select":
						if len(in.Options) > 0 {
							selIdx := 0
							labels := make([]string, len(in.Options))
							for i, opt := range in.Options {
								labels[i] = trMeta(opt.Label)
								if opt.Value == curVal {
									selIdx = i
								}
							}
							if dropdown(c, &selIdx, labels...) {
								a.setBarInput(id, in.Name, in.Options[selIdx].Value)
							}
						}
					case "boolean":
						on := strings.EqualFold(curVal, "true") || curVal == "1"
						if sw(c, &on).Changed() {
							v := "false"
							if on {
								v = "true"
							}
							a.setBarInput(id, in.Name, v)
						}
					default:
						if _, ok := drafts[in.Name]; !ok {
							drafts[in.Name] = curVal
						}
						dVal := drafts[in.Name]
						dirty := dVal != curVal
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
							var ti ui.Element
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								if in.Type == "password" {
									ti = passwordInput(c, &dVal, in.Default).FillWidth()
								} else {
									ti = textInput(c, &dVal, in.Default).FillWidth()
								}
							})
							drafts[in.Name] = dVal
							if ti.Submitted() {
								a.setBarInput(id, in.Name, dVal)
							}
							if dirty {
								if primaryBtn(c, tr("应用")).Clicked() {
									a.setBarInput(id, in.Name, dVal)
								}
							}
						})
					}

					if in.Help != "" {
						ui.Text(c, trMeta(in.Help)).FontSize(fsTiny).TextColor(p.faint)
					}
				})
			}
		})
	})
}

func (a *app) barCredentialsSection(c *ui.Context, p palette, id string, sp bar.Spec) {
	if a.credMgr == nil {
		return
	}
	a.credMgr.RegisterSpecs(sp.ID, sp.Credentials)
	statuses := a.credMgr.StatusMap(sp.Credentials)
	ui.Column(c.Key("bar-creds:" + id)).FillWidth().Gap(6).Children(func() {
		ui.Text(c, tr("凭据提供器")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
		ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(12).Gap(10).Children(func() {
			for _, cs := range sp.Credentials {
				cs := cs
				st := statuses[cs.ID]
				stLbl, stCol := a.credStatusBadge(p, st.Status)
				busy := a.isRefreshing("cred:"+cs.ID) || (a.credMgr != nil && a.credMgr.IsAuthenticating(cs.ID))
				ui.Column(c.Key("bar-cred-item:" + cs.ID)).FillWidth().Gap(6).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
						ui.Text(c, credDisplayName(cs)).FontSize(fsSmall).FontWeight(600).Grow(1).MinWidth(0)
						chip(c, stLbl, stCol, stCol.Alpha(0.13))
					})
					ui.Text(c, cs.Origin).Font("monospace").FontSize(fsTiny).TextColor(p.muted)
					if st.LastError != "" {
						ui.Text(c, st.LastError).FontSize(fsTiny).TextColor(p.up)
					}
					ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
						if !isMobile() {
							lbl := tr("内置登录")
							if busy {
								lbl = tr("登录中…")
							}
							if primaryBtn(c, lbl).Clicked() && !busy {
								a.acquireCredentialAsync(cs, "webview")
							}
							if btn(c, tr("浏览器授权")).Clicked() && !busy {
								a.acquireCredentialAsync(cs, "browser")
							}
						}
						if busy {
							if btn(c.Key("bar-cred-stop:"+cs.ID), tr("终止")).Clicked() {
								a.cancelCredential(cs)
							}
						}
						if btn(c, tr("去凭据管理")).Clicked() {
							a.openCredentials()
						}
					})
				})
			}
		})
	})
}

func (a *app) barCookiesSection(c *ui.Context, p palette, id string, sp bar.Spec) {
	defaultURL := ""
	if len(sp.Permissions) > 0 {
		defaultURL = strings.Replace(sp.Permissions[0], "*.", "", 1)
	}
	a.componentCookiesSection(c, p, id, defaultURL)
}

func firstSourceURL(meta engine.Meta) string {
	for _, src := range meta.Sources {
		if u := strings.TrimSpace(src.URL); u != "" {
			return u
		}
	}
	return ""
}

// componentCookiesSection renders the unified Cookie session manager for both
// .bar components and regular JS scripts.
func (a *app) componentCookiesSection(c *ui.Context, p palette, id, defaultURL string) {
	count := a.barCookieCount(id)
	statusText := tr("未保存 Cookie")
	if count > 0 {
		statusText = fmt.Sprintf(tr("已保存 %d 条 Cookie"), count)
	}
	if a.barCookieURL == "" && defaultURL != "" {
		a.barCookieURL = defaultURL
	}

	ui.Column(c.Key("bar-cookies:" + id)).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(10, 12).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, tr("Cookie 会话")).FontSize(fsSmall).FontWeight(550)
				ui.Text(c, statusText).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
			})
			toggleLbl := tr("管理 Cookie")
			if a.barCookieOpen {
				toggleLbl = tr("收起")
			}
			if btn(c, toggleLbl).Clicked() {
				a.barCookieOpen = !a.barCookieOpen
				a.barCookieNote = ""
			}
		})

		if a.barCookieOpen {
			textInput(c.Key("bar-ck-url:"+id), &a.barCookieURL, tr("目标地址（粘贴 curl 时可留空）")).FillWidth()
			textArea(c.Key("bar-ck-in:"+id), &a.barCookieInput, tr("粘贴 curl 命令或 Cookie 字符串（如 a=1; b=2）"), 3).Font("monospace").FontSize(fsSmall)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
				if primaryBtn(c, tr("导入并刷新")).Clicked() {
					n, err := a.importBarCookies(id, a.barCookieURL, a.barCookieInput)
					if err != nil {
						a.barCookieNote = err.Error()
					} else {
						a.barCookieInput = ""
						a.barCookieNote = fmt.Sprintf(tr("已导入 %d 条 Cookie"), n)
						c.Toast(a.barCookieNote)
					}
				}
				if count > 0 {
					if btn(c, tr("清空 Cookie")).Clicked() {
						if err := a.clearBarCookies(id); err != nil {
							a.barCookieNote = err.Error()
						} else {
							a.barCookieNote = tr("已清空 Cookie")
							c.Toast(a.barCookieNote)
						}
					}
				}
			})
			if a.barCookieNote != "" {
				ui.Text(c, trMsg(a.barCookieNote)).FontSize(fsTiny).TextColor(p.muted)
			}
		}
	})
}

func (a *app) barSourceSection(c *ui.Context, p palette, sc store.Script, sp bar.Spec) {
	origin := originLabel(a.originOf(sc))
	ver := sp.Version
	if ver == "" {
		ver = "1.0.0"
	}

	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, tr("来源")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
		ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(12).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, fmt.Sprintf("%s · v%s", origin, ver)).FontSize(fsSmall).FontWeight(500).Grow(1).MinWidth(0)
				if sp.License != "" {
					chip(c, sp.License, p.muted, p.chip)
				}
				toggleLbl := tr("展开")
				if a.barSourceOpen {
					toggleLbl = tr("收起")
				}
				if btn(c, toggleLbl).Clicked() {
					a.barSourceOpen = !a.barSourceOpen
				}
			})
			if !a.barSourceOpen {
				return
			}
			if sp.Description != "" {
				ui.Text(c, trMeta(sp.Description)).FontSize(fsTiny).TextColor(p.muted)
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
				ui.Text(c, tr("联网权限：")+strings.Join(hosts, ", ")).FontSize(fsTiny).TextColor(p.faint)
			}
			if len(sp.CommandPerms) > 0 {
				ui.Text(c, tr("命令权限：")+strings.Join(sp.CommandPerms, ", ")).FontSize(fsTiny).TextColor(p.faint)
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(2, 0, 0, 0).Children(func() {
				ui.Spacer(c)
				if safeURL(sp.Homepage) {
					if ghostIconBtn(c, icon("globe"), sp.Homepage, false).Clicked() {
						_ = mygo.Shell.OpenExternal(sp.Homepage)
					}
				}
				a.refreshGhostButton(c, "bar-src-ref:"+sc.ID, sc.ID, func() {
					a.refreshBar(sc.ID)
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
	if sc.IsBar() {
		return a.barPlacement(sc.ID)
	}
	return a.scriptDockPlacement(sc.ID)
}

// dockInsets returns the desktop widths/heights currently occupied by enabled docked panels.
func (a *app) dockInsets() (leftW, rightW, bottomH float32) {
	if a.compact || len(a.set.BarPlacements) == 0 || a.store == nil {
		return 0, 0, 0
	}
	for id, pl := range a.set.BarPlacements {
		if !pl.Enabled {
			continue
		}
		if _, ok := a.store.Script(id); !ok {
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

// barSnapshotForTheme ensures the .bar runtime matches themeChoice and returns its latest snapshot.
func (a *app) barSnapshotForTheme(c *ui.Context, sc store.Script, themeChoice int) (bar.Spec, barTheme, bar.Snapshot, error) {
	th := barThemeFor(c, themeChoice)
	themeStr := "dark"
	if !th.dark {
		themeStr = "light"
	}
	inst, sp, err := a.ensureBarInstance(sc)
	var snap bar.Snapshot
	if err == nil && inst != nil {
		inst.SetAppearance(themeStr, false)
		snap = inst.Snapshot()
	} else if err != nil {
		snap.Error = err.Error()
	}
	return sp, th, snap, err
}

func (a *app) scriptMenuWorkspace(c *ui.Context, p palette, sc store.Script, compact bool) {
	meta, metaErr := a.metaOf(sc)
	idx, vals := a.viewOf(sc.ID, meta.Dims)
	st := &runState{err: metaErr}
	if metaErr == nil {
		st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
	}
	pl := a.scriptDockPlacement(sc.ID)
	inBar := a.menuBarOn(sc.ID)

	title := a.scriptDisplayName(sc)
	if sc.Name == "" && meta.Name != "" {
		title = trMeta(meta.Name)
	}
	ver := meta.Version
	if ver == "" {
		ver = "1.0"
	}
	subtitle := strings.Join([]string{tr("脚本"), "v" + ver, originLabel(a.originOf(sc))}, " · ")

	if compact {
		ui.Column(c).
			FillWidth().
			BorderWidth(0, 0, 1, 0).
			BorderColor(p.hairline).
			Padding(14, 20).
			Gap(8).
			Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Icon(c, icon(meta.Icon)).FontSize(18).TextColor(p.accent)
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, title).FontSize(15).FontWeight(650).SingleLine().Ellipsis("…")
						ui.Text(c, subtitle).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.muted).SingleLine().Ellipsis("…")
					})
					enabled := inBar
					if sw(c, &enabled).Changed() {
						a.toggleMenuBar(sc.ID)
					}
					a.refreshGhostButton(c, "sc-ws-ref:"+sc.ID, sc.ID, func() {
						a.refreshScript(sc)
						a.syncMenuBar()
					})
					moreBtn := ghostIconBtn(c, barMoreSVG, tr("更多操作"), a.barMoreOpen)
					if moreBtn.Clicked() {
						a.barMoreOpen = !a.barMoreOpen
					}
					ui.PopoverBase(c, moreBtn, &a.barMoreOpen, func(panel ui.Element) {
						paperPopoverPanel(p, panel, 188).Children(func() {
							if paperMenuRow(c, "pencil-line", nil, tr("在组件管理中编辑"), false, false).Clicked() {
								a.barMoreOpen = false
								a.router.Push("/edit/" + sc.ID)
							}
							if paperMenuRow(c, "", lucide.ExternalLink(), tr("查看全屏详情"), false, false).Clicked() {
								a.barMoreOpen = false
								a.router.Push("/full/" + sc.ID)
							}
							homeLbl := tr("显示在首页")
							if sc.Home {
								homeLbl = tr("从首页移除")
							}
							if paperMenuRow(c, "layout-grid", nil, homeLbl, sc.Home, false).Clicked() {
								a.toggleScriptHome(sc)
								a.barMoreOpen = false
							}
						})
					})
				})
			})
	}

	previewStage := func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, tr("预览")).FontSize(fsSmall).FontWeight(500).TextColor(p.muted)
			if !compact && subtitle != "" {
				ui.Text(c, "· "+subtitle).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.faint).SingleLine().Ellipsis("…")
			}
			ui.Spacer(c)
			if compact {
				a.barThemeSwitcher(c, p)
			}
		})

		stageBG := ui.Hex("#0E1117")
		if !p.dark {
			stageBG = ui.Hex("#ECEFF5")
		}
		stage := ui.Column(c).
			FillWidth().
			Background(stageBG).
			Radius(16).
			BorderWidth(1).
			BorderColor(p.hairline).
			Padding(24).
			Center()
		if !compact {
			stage = stage.Grow(1).MinHeight(560)
		}
		stage.Children(func() {
			th := barThemeFor(c, a.barPreviewTheme)
			a.renderScriptMenuCard(c, sc, st, meta, th, false)
		})
	}

	inspector := func() {
		a.scriptMenuPlacementSection(c, p, sc, st.res, pl, inBar)

		// Inputs: script vars and dimensions
		if len(meta.Vars) > 0 || len(meta.Dims) > 0 {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, tr("输入参数")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
				ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(12).Gap(10).Children(func() {
					if len(meta.Vars) > 0 {
						a.varRow(c, sc, meta)
					}
					if len(meta.Dims) > 0 {
						a.dimRow(c, idx, meta.Dims)
					}
				})
			})
		}

		// Cookie session (unified with .bar components)
		if len(meta.Sources) > 0 || a.barCookieCount(sc.ID) > 0 {
			a.componentCookiesSection(c, p, sc.ID, firstSourceURL(meta))
		}

		// Source info
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, tr("来源")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
			ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border).Padding(12).Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · v%s", originLabel(a.originOf(sc)), ver)).FontSize(fsSmall).FontWeight(500).Grow(1).MinWidth(0)
					chip(c, tr("脚本"), p.muted, p.chip)
					toggleLbl := tr("展开")
					if a.barSourceOpen {
						toggleLbl = tr("收起")
					}
					if btn(c, toggleLbl).Clicked() {
						a.barSourceOpen = !a.barSourceOpen
					}
				})
				if !a.barSourceOpen {
					return
				}
				if meta.Description != "" {
					ui.Text(c, meta.Description).FontSize(fsTiny).TextColor(p.muted)
				}
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					if btn(c, tr("在组件管理中编辑")).Clicked() {
						a.router.Push("/edit/" + sc.ID)
					}
					ui.Spacer(c)
					a.refreshGhostButton(c, "sc-src-ref:"+sc.ID, sc.ID, func() {
						a.refreshScript(sc)
						a.syncMenuBar()
					})
				})
			})
		})
	}

	if compact {
		ui.Column(c).FillWidth().Padding(14).Gap(16).Children(func() {
			previewStage()
			inspector()
		})
		return
	}

	if a.barStagePercent <= 0 {
		a.barStagePercent = 68
	}
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Padding(16, 20).Children(func() {
		ui.SplitPercent(c, &a.barStagePercent, func() {
			ui.Column(c).Fill().Gap(10).Padding(0, 14, 0, 0).Children(previewStage)
		}, func() {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().Gap(14).Padding(0, 0, 16, 14).Children(inspector)
			})
		}).SplitReset(68).Fill()
	})
}

func (a *app) scriptMenuPlacementSection(c *ui.Context, p palette, sc store.Script, res engine.Result, pl store.BarPlacement, inBar bool) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, tr("显示位置")).FontSize(fsTiny).FontWeight(600).LetterSpacing(0.3).TextColor(p.muted)
		box := ui.Column(c).FillWidth().Radius(12).Background(p.card).BorderWidth(1).BorderColor(p.border)
		if isMobile() {
			box.Padding(12).Children(func() {
				ui.Text(c, tr("移动端在应用内「菜单管理」与首页卡片中显示")).FontSize(fsSmall).TextColor(p.muted)
			})
			return
		}
		box.Children(func() {
			modeStr, _ := a.scriptMenuBarKind(sc, res)
			modeIdx := 0
			switch modeStr {
			case "menu":
				modeIdx = 1
			case "open":
				modeIdx = 2
			}
			a.barPlacementRow(c, p, barMenuBarSVG, tr("菜单栏"), true, func() {
				if inBar {
					if dropdown(c, &modeIdx, tr("浮动面板"), tr("下拉菜单"), tr("打开详情")) {
						switch modeIdx {
						case 0:
							pl.MenuBarMode = "panel"
						case 1:
							pl.MenuBarMode = "menu"
						case 2:
							pl.MenuBarMode = "open"
						}
						a.setBarPlacement(sc.ID, pl)
						a.syncMenuBar()
					}
				}
				on := inBar
				if sw(c, &on).Changed() {
					a.toggleMenuBar(sc.ID)
				}
			})
			a.barSecondaryPlacements(c, p, sc.ID, pl, true, a.syncMenuBar)
		})
	})
}

func (a *app) renderScriptMenuCard(c *ui.Context, sc store.Script, st *runState, meta engine.Meta, th barTheme, vibrant bool) {
	iconName := meta.Icon
	title := tr(sc.Name)
	if st.res.Icon != "" {
		iconName = st.res.Icon
	}
	if st.res.Title != "" {
		title = st.res.Title
	}
	cardEl := ui.Themed(c, brandDefault.Theme(th.dark)).
		Width(300).
		Padding(10, 16, 16, 16).
		Gap(14)
	if vibrant {
		cardEl = cardEl.Background(ui.Transparent)
	} else {
		cardEl = cardEl.Background(th.surface).Radius(14).BorderWidth(1).BorderColor(th.border)
	}
	cardEl.Children(func() {
		ui.Row(c).FillWidth().Height(26).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icon(iconName)).FontSize(13).TextColor(th.accent)
			ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(th.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if st.res.MenuBar != nil && st.res.MenuBar.Title != "" {
				chip(c, st.res.MenuBar.Title, th.accent, th.accent.Alpha(0.14))
			}
			a.refreshIconButton(c, "sc-ref:"+sc.ID, sc.ID, tr("刷新"), 26, 13, true, th.surfaceHover, th.textMuted, th.accent, th.success, th.danger, func() {
				a.refreshScript(sc)
			})
		})
		switch {
		case st.loading:
			ui.Text(c, tr("加载中…")).FontSize(12).TextColor(th.textMuted)
		case st.err != nil:
			ui.Text(c, st.err.Error()).FontSize(12).TextColor(th.danger)
		default:
			comp, viewRes, subStyle := resolveComponent(st.res, a.styles[sc.ID])
			selfHero := isSelfHeroResult(comp, viewRes, -1)
			if !selfHero {
				if st.res.Big != "" {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, st.res.Big).
								FontSize(46).
								FontWeight(300).
								LetterSpacing(-2).
								FontFeatures("tnum").
								ContentTransition(ui.ContentTransition{Numeric: true}).
								TextColor(th.text).
								SingleLine().
								Ellipsis("…")
							if st.res.Sub != "" {
								ui.Text(c, st.res.Sub).FontSize(12.5).TextColor(th.textMuted).SingleLine().Ellipsis("…")
							}
						})
						ui.Icon(c, icon(iconName)).FontSize(40).TextColor(th.accent)
					})
				} else if st.res.Sub != "" {
					ui.Text(c, st.res.Sub).FontSize(12.5).TextColor(th.textMuted).SingleLine().Ellipsis("…")
				}
			}
			if comp != nil {
				ui.Box(c).FillWidth().Height(1).Background(th.border)
				comp.RenderCard(c, ComponentRenderReq{
					App: a, Script: sc, Result: viewRes, Style: subStyle,
					Size: 1, Width: 268, Height: 140, Selected: a.selOf(sc.ID), Now: a.now(),
				})
			}
			if len(st.res.Menu) > 0 {
				ui.Box(c).FillWidth().Height(1).Background(th.border)
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					for i, m := range st.res.Menu {
						if i >= 6 {
							break
						}
						if m.Separator {
							ui.Box(c).FillWidth().Height(1).Background(th.border)
							continue
						}
						mr := ui.Row(c.Key(fmt.Sprintf("scm-%d-%s", i, m.Label))).FillWidth().Padding(5, 8).Radius(7).AlignItems(ui.Center)
						if mr.Hovered() {
							mr = mr.Background(th.surfaceHover)
						}
						mr.Children(func() {
							ui.Text(c, m.Label).FontSize(12).TextColor(th.textMuted).SingleLine().Ellipsis("…")
						})
					}
				})
			} else if len(st.res.Lines) > 0 {
				ui.Box(c).FillWidth().Height(1).Background(th.border)
				ui.Column(c).FillWidth().Gap(3).Children(func() {
					for i, line := range st.res.Lines {
						if i >= 4 {
							break
						}
						ui.Text(c, line).FontSize(12).TextColor(th.textMuted).SingleLine().Ellipsis("…")
					}
				})
			}
		}
	})
}

func (a *app) renderDockedBarPanel(c *ui.Context, sc store.Script, p palette, onClose func()) {
	title := a.scriptDisplayName(sc)
	iconName := "gauge"
	th := barThemeFor(c, barThemeAuto)
	themeName := "dark"
	if !th.dark {
		themeName = "light"
	}
	var snap bar.Snapshot
	if sc.IsBar() {
		inst, sp, err := a.ensureBarInstance(sc)
		if err == nil && inst != nil {
			inst.SetAppearance(themeName, false)
			snap = inst.Snapshot()
		} else if err != nil {
			snap.Error = trErr(err)
		}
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

	ui.Column(c.Key("dock:" + sc.ID)).Gap(6).Children(func() {
		ui.Row(c).Width(300).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icon(iconName)).FontSize(13).TextColor(p.muted).Shrink(0)
			ui.Text(c, title).FontSize(fsTiny).FontWeight(600).TextColor(p.muted).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0)
			if ghostIconBtn(c, icon("maximize-2"), tr("打开组件详情"), false).Clicked() {
				a.router.Push("/bar/" + sc.ID)
			}
			if ghostIconBtn(c, icon("x"), tr("关闭"), false).Clicked() {
				onClose()
			}
		})
		if sc.IsBar() {
			renderBarPanelInteractive(c, snap, th, 300, "", func(aid string) {
				a.invokeBarAction(sc.ID, aid)
			}, func(aid string, arg any) {
				a.invokeBarActionWithArg(sc.ID, aid, arg)
			})
		} else {
			meta, metaErr := a.metaOf(sc)
			_, vals := a.viewOf(sc.ID, meta.Dims)
			st := &runState{err: metaErr}
			if metaErr == nil {
				st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
			}
			a.renderScriptMenuCard(c, sc, st, meta, th, false)
		}
	})
}

func (a *app) barShortcutOverlay(c *ui.Context, p palette) {
	if a.barOverlayID == "" {
		return
	}
	sc, ok := a.store.Script(a.barOverlayID)
	if !ok {
		a.barOverlayID = ""
		return
	}
	if pl := a.placementFor(sc); !pl.Enabled {
		a.barOverlayID = ""
		return
	}

	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Padding(24).Background(ui.Hex("#000000").Alpha(0.38))
		panel.Gap(8).AlignItems(ui.End).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(10).Background(p.card.Alpha(0.92)).BorderWidth(1).BorderColor(p.border).Children(func() {
				if btn(c, tr("打开组件详情")).Clicked() {
					open = false
					a.router.Push("/bar/" + sc.ID)
				}
				if btn(c, tr("关闭")).Clicked() {
					open = false
				}
			})
			if sc.IsBar() {
				_, th, snap, _ := a.barSnapshotForTheme(c, sc, barThemeAuto)
				renderBarPanelInteractive(c, snap, th, 300, "", func(aid string) {
					a.invokeBarAction(sc.ID, aid)
				}, func(aid string, arg any) {
					a.invokeBarActionWithArg(sc.ID, aid, arg)
				})
			} else {
				meta, metaErr := a.metaOf(sc)
				_, vals := a.viewOf(sc.ID, meta.Dims)
				st := &runState{err: metaErr}
				if metaErr == nil {
					st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
				}
				a.renderScriptMenuCard(c, sc, st, meta, barThemeFor(c, barThemeAuto), false)
			}
		})
	})
	if !open {
		a.barOverlayID = ""
	}
}
