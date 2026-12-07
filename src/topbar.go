package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/feed"
	"scriptboard/src/internal/store"
)

// topBarScene describes one route's controls inside the fused traffic-light
// top control bar (desktopTopBar). New routes or future extensions register a
// scene here so the top bar dynamically adapts its capabilities per screen.
type topBarScene struct {
	name  string
	match func(path string) bool
	build func(a *app, c *ui.Context, p palette, path string)
}

func (a *app) topBarScenes() []topBarScene {
	return []topBarScene{
		{
			name:  "home",
			match: func(path string) bool { return path == "/" },
			build: (*app).topBarHomeScene,
		},
		{
			name:  "full",
			match: func(path string) bool { return strings.HasPrefix(path, "/full/") },
			build: (*app).topBarFullScene,
		},
		{
			name:  "edit-list",
			match: func(path string) bool { return path == "/edit" },
			build: (*app).topBarEditListScene,
		},
		{
			name:  "edit-detail",
			match: func(path string) bool { return strings.HasPrefix(path, "/edit/") },
			build: (*app).topBarEditDetailScene,
		},
		{
			name:  "bar",
			match: func(path string) bool { return path == "/bar" || strings.HasPrefix(path, "/bar/") },
			build: (*app).topBarBarScene,
		},
		{
			name:  "community-publish",
			match: func(path string) bool { return path == "/community/publish" },
			build: (*app).topBarCommunityPublishScene,
		},
		{
			name:  "community-detail",
			match: func(path string) bool { return strings.HasPrefix(path, "/community/") },
			build: (*app).topBarCommunityDetailScene,
		},
		{
			name:  "community",
			match: func(path string) bool { return path == "/community" },
			build: (*app).topBarCommunityScene,
		},
		{
			name:  "feeds",
			match: func(path string) bool { return path == "/feeds" },
			build: (*app).topBarFeedsScene,
		},
		{
			name:  "commands",
			match: func(path string) bool { return path == "/commands" },
			build: (*app).topBarCommandsScene,
		},
		{
			name:  "credentials",
			match: func(path string) bool { return path == "/credentials" },
			build: (*app).topBarCredentialsScene,
		},
		{
			name:  "settings",
			match: func(path string) bool { return path == "/settings" },
			build: (*app).topBarSettingsScene,
		},
	}
}

func (a *app) topBarMainContent(c *ui.Context, p palette, path string) {
	for _, sc := range a.topBarScenes() {
		if sc.match(path) {
			sc.build(a, c, p, path)
			return
		}
	}
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, appName()).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		ui.Spacer(c)
	})
}

func topBarDivider(c *ui.Context, p palette) {
	ui.Box(c).Width(1).Height(14).Background(p.hairline).Shrink(0)
}

func topBarSVGIconBtn(c *ui.Context, key string, svg *ui.SVG, tip string, danger, active bool) ui.Element {
	p := pal(c)
	if isMac() {
		b := ui.ButtonBase(c.Key(key)).
			Size(26, 26).
			Radius(0).
			Center().
			Cursor(ui.CursorPointer).
			Tooltip(tip).
			Label(tip)
		fg := macBlack
		if active {
			b = b.Background(macAccent).BorderWidth(1).BorderColor(macBlack)
			fg = macWhite
		} else {
			bg := macFace
			if b.Hovered() {
				bg = macWhite
				if danger {
					fg = p.up
				}
			}
			b = macBevel(b.Background(bg), false)
		}
		return b.Children(func() {
			ui.Icon(c, svg).FontSize(13).TextColor(fg)
		})
	}
	b := ui.ButtonBase(c.Key(key)).
		Size(28, 28).
		Radius(radControl).
		Center().
		Cursor(ui.CursorPointer).
		Tooltip(tip).
		Label(tip)
	fg := p.muted
	if active {
		b = b.Background(p.card).BorderWidth(1).BorderColor(p.accent)
		fg = p.accent
	} else if b.Hovered() {
		if danger {
			b = b.Background(p.up.Alpha(0.12)).BorderWidth(1).BorderColor(p.up.Alpha(0.28))
			fg = p.up
		} else {
			b = b.Background(p.hover).BorderWidth(1).BorderColor(p.hairline)
			fg = p.text
		}
	}
	return b.Children(func() {
		ui.Icon(c, svg).FontSize(14).TextColor(fg)
	})
}

func topBarPillToggle(c *ui.Context, key string, svg *ui.SVG, text string, active, warn bool) ui.Element {
	p := pal(c)
	if isMac() {
		b := macBevel(ui.ButtonBase(c.Key(key)).
			Height(26).Padding(0, 9).Gap(5).Radius(0).
			AlignItems(ui.Center).Justify(ui.Center).
			Cursor(ui.CursorPointer).Label(text), active)
		fg, bg := macBlack, macFace
		if active {
			fg, bg = macWhite, macAccent
		} else if b.Hovered() {
			bg = macWhite
		}
		return b.Background(bg).Children(func() {
			if svg != nil {
				ui.Icon(c, svg).FontSize(12).TextColor(fg)
			}
			ui.Text(c, text).FontSize(fsCaption).TextColor(fg).NoWrap()
		})
	}
	b := ui.ButtonBase(c.Key(key)).
		Height(28).
		Padding(0, 9).
		Gap(5).
		Radius(radControl).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer).
		Label(text)
	fg := p.muted
	weight := 500
	if active {
		tone := p.accent
		if warn {
			tone = p.warn
		}
		b = b.Background(tone.Alpha(0.12)).BorderWidth(1).BorderColor(tone.Alpha(0.42))
		fg = tone
		weight = 600
	} else if b.Hovered() {
		b = b.Background(p.hover).BorderWidth(1).BorderColor(p.border)
		fg = p.text
	} else {
		b = b.Background(p.card).BorderWidth(1).BorderColor(p.border)
		fg = p.text
	}
	return b.Children(func() {
		if svg != nil {
			ui.Icon(c, svg).FontSize(13).TextColor(fg)
		}
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg).NoWrap()
	})
}

func (a *app) topBarResetBtn(c *ui.Context, p palette, sc store.Script) {
	if a.confirmReset == sc.ID {
		b := ui.ButtonBase(c.Key("tb-reset:"+sc.ID)).
			Height(28).Padding(0, 9).Radius(radControl).
			Background(p.warn.Alpha(0.14)).BorderWidth(1).BorderColor(p.warn.Alpha(0.45)).
			AlignItems(ui.Center).Gap(5).Cursor(ui.CursorPointer).
			Tooltip(tr("确认重置")).Label(tr("确认重置"))
		if b.Children(func() {
			ui.Icon(c, icon("eraser")).FontSize(13).TextColor(p.warn)
			ui.Text(c, tr("确认重置")).FontSize(11.5).FontWeight(600).TextColor(p.warn).NoWrap()
		}).Clicked() {
			a.clickReset(sc)
		}
		return
	}
	if toolbarIconBtn(c, "tb-reset:"+sc.ID, "eraser", tr("重置数据"), false, false).Clicked() {
		a.clickReset(sc)
	}
}

func (a *app) topBarRefreshControl(c *ui.Context, p palette, key, stateKey, tip string, onClick func()) {
	st := a.refreshStateOf(stateKey)
	a.refreshIconButton(c, key, stateKey, tip, 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, onClick)
	switch st.phase {
	case refreshRunning:
		ui.Text(c, tr("刷新中…")).FontSize(11.5).FontWeight(500).TextColor(p.accent).NoWrap()
	case refreshOK:
		ui.Text(c, tr("已刷新")).FontSize(11.5).FontWeight(500).TextColor(p.down).NoWrap()
	case refreshError:
		ui.Text(c, tr("刷新失败")).FontSize(11.5).FontWeight(500).TextColor(p.up).NoWrap()
	}
}

func (a *app) topBarQuickThemeBtn(c *ui.Context, p palette) {
	dark := p.dark
	svg := lucide.Moon()
	tip := tr("切换为深色")
	if dark {
		svg = lucide.Sun()
		tip = tr("切换为浅色")
	}
	if topBarSVGIconBtn(c, "tb-quick-theme", svg, tip, false, false).Clicked() {
		if dark {
			a.themeIdx = 1
			a.set.ThemeMode = themeLight
		} else {
			a.themeIdx = 2
			a.set.ThemeMode = themeDark
		}
		setThemeMode(a.set.ThemeMode)
		a.saveSettings()
		a.syncAppearance()
	}
}

func (a *app) topBarOfflineToggle(c *ui.Context, p palette) {
	svg := lucide.Wifi()
	tip := tr("切换为离线模式")
	if a.set.Offline {
		svg = lucide.WifiOff()
		tip = tr("关闭离线模式")
	}
	if topBarSVGIconBtn(c, "tb-quick-offline", svg, tip, false, a.set.Offline).Clicked() {
		a.set.Offline = !a.set.Offline
		a.saveSettings()
		a.invalidateAll()
	}
}

// --- Scene 1: Home ("/") ---

func (a *app) topBarHomeScene(c *ui.Context, p palette, _ string) {
	scripts := a.activeHomeScripts()
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
		a.homeViewTabs(c, p, true)
		if a.width >= 1160 {
			cnt := ui.Row(c).AlignItems(ui.Center).Shrink(0)
			if isMac() {
				cnt = cnt.Background(macChrome).Padding(2, 6)
			}
			cnt.Children(func() {
				ui.Text(c, fmt.Sprintf(tr("%d 个组件"), len(scripts))).
					FontSize(11.5).FontWeight(500).FontFeatures("tnum").TextColor(p.muted).NoWrap()
			})
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if paperSegmented(c, &a.cardSize, tr("小"), tr("中"), tr("大")) {
			a.switchSizePreset(a.cardSize)
		}
		topBarDivider(c, p)
		a.homeScaleControl(c, false)
		if isMac() {
			if toolbarIconBtn(c, "home-bar-ref", "refresh-cw", tr("刷新当前视图"), false, false).Clicked() {
				a.refreshAllHome(scripts)
			}
		} else {
			a.refreshIconButton(c, "home-bar-ref", "__home_view__", tr("刷新当前视图"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
				a.refreshAllHome(scripts)
			})
		}
		topBarDivider(c, p)
		if a.editing {
			if paperToolbarBtn(c, tr("重置本尺寸"), false).Clicked() {
				a.resetActivePresetSizes()
				c.Toast(tr("已重置布局"))
			}
			if paperToolbarBtn(c, tr("完成"), true).Clicked() {
				a.editing = false
				a.rz = nil
			}
		} else if paperToolbarBtn(c, tr("编辑布局"), false).Clicked() {
			a.editing = true
		}
	})
}

func dedupeFullSubtitle(title, rawName, sub string) string {
	s := strings.TrimSpace(sub)
	if s == "" {
		return ""
	}
	for _, prefix := range []string{title, rawName, tr(rawName)} {
		p := strings.TrimSpace(prefix)
		if p == "" {
			continue
		}
		if strings.EqualFold(s, p) {
			return ""
		}
		for _, sep := range []string{" · ", "·", " - ", " — ", "：", ": "} {
			if len(s) > len(p)+len(sep) && strings.EqualFold(s[:len(p)], p) && strings.HasPrefix(s[len(p):], sep) {
				s = strings.TrimSpace(s[len(p)+len(sep):])
			}
		}
	}
	return s
}

// --- Scene 2: Full Component View ("/full/{id}") ---

func (a *app) topBarFullScene(c *ui.Context, p palette, path string) {
	id := strings.TrimPrefix(path, "/full/")
	sc, ok := a.store.Script(id)
	if !ok {
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.BackButton(c, a.router)
			ui.Text(c, id).FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine().Ellipsis("…")
			ui.Spacer(c)
		})
		return
	}

	meta, metaErr := a.metaOf(sc)
	_, vals := a.viewOf(sc.ID, meta.Dims)
	st := &runState{err: metaErr}
	if metaErr == nil {
		st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
	}
	comp, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
	compSpec := engine.WidgetSpec{}
	if comp != nil {
		compSpec = comp.Spec()
	}
	cal := isCalendar(st.res.Chart)
	_, hasPB := progressBarOf(viewRes)
	shown := shownImages(st.res.Images)
	gallery := len(shown) > 0 && !hasPB && st.res.Chart == nil
	plot := !hasPB && compSpec.Capabilities.Plot
	viewMode := a.fullModeOf(sc.ID)
	extractedTable := engine.ExtractTable(st.res, curLang())
	canTableMode := !cal && !isTableWidget(st.res.Chart) && extractedTable != nil

	title := a.scriptDisplayName(sc)
	icName := firstNonEmpty(st.res.Icon, meta.Icon)
	sub := ""
	if !cal {
		if gallery {
			sub = fmt.Sprintf(tr("共 %d 张"), len(shown))
		} else {
			sub = dedupeFullSubtitle(title, sc.Name, st.res.Title)
		}
	}

	// Collect switchable Home scripts (excluding .bar which opens /bar/{id}).
	homeAll := a.activeHomeScripts()
	var switchable []store.Script
	nameCounts := make(map[string]int, len(homeAll))
	for _, hs := range homeAll {
		if !hs.IsBar() {
			switchable = append(switchable, hs)
			nameCounts[strings.ToLower(strings.TrimSpace(a.scriptDisplayName(hs)))]++
		}
	}

	// Left: Back + quick widget switcher + quiet context subtitle.
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		if len(switchable) > 1 {
			swBtn := ui.ButtonBase(c.Key("full-sw:"+sc.ID)).
				Height(28).
				Padding(0, 8).
				Gap(6).
				Radius(radControl).
				AlignItems(ui.Center).
				Shrink(1).
				MinWidth(0).
				Cursor(ui.CursorPointer).
				Tooltip(tr("切换组件")).
				Label(title)
			if isMac() {
				swBtn = macBevel(swBtn.Height(26).Radius(0).Background(macFace), a.fullSwitcherOpen)
			} else if a.fullSwitcherOpen {
				swBtn = swBtn.Background(p.card).BorderWidth(1).BorderColor(p.accent)
			} else if swBtn.Hovered() {
				swBtn = swBtn.Background(p.hover)
			}
			swBtn.Children(func() {
				if icName != "" {
					ui.Icon(c, icon(icName)).FontSize(13.5).TextColor(p.muted).Shrink(0)
				}
				ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine().Ellipsis("…")
				ui.Icon(c, lucide.ChevronDown()).FontSize(12).TextColor(p.faint).Shrink(0)
			})
			if swBtn.Clicked() {
				a.fullSwitcherOpen = !a.fullSwitcherOpen
			}
			ui.PopoverBase(c, swBtn, &a.fullSwitcherOpen, func(panel ui.Element) {
				paperPopoverPanel(p, panel, 224).Children(func() {
					ui.Text(c, tr("切换组件")).FontSize(fsTiny).FontWeight(600).TextColor(p.faint).Padding(4, 10, 4, 10)
					for _, item := range switchable {
						item := item
						im, _ := a.metaOf(item)
						disp := a.scriptDisplayName(item)
						if nameCounts[strings.ToLower(strings.TrimSpace(disp))] > 1 {
							disp = disp + " (" + item.ID + ")"
						}
						if paperMenuRow(c, im.Icon, nil, disp, item.ID == sc.ID, false).Clicked() {
							a.fullSwitcherOpen = false
							if item.ID != sc.ID {
								a.router.Replace("/full/" + item.ID)
							}
						}
					}
				})
			})
		} else {
			if icName != "" {
				ui.Icon(c, icon(icName)).FontSize(14).TextColor(p.muted).Shrink(0)
			}
			ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine().Ellipsis("…")
		}
		if sub != "" {
			ui.Text(c, "·").FontSize(12).TextColor(p.faint).Shrink(0)
			ui.Text(c, sub).FontSize(12).TextColor(p.muted).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…")
		}
		ui.Spacer(c)
	})

	// Right: view mode switcher + chart/data controls + Edit.
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if !cal && (!gallery || viewMode > 0) && st.err == nil && !st.loading {
			labels := []string{tr("可视化")}
			modes := []int{0}
			if canTableMode {
				labels = append(labels, tr("数据表"))
				modes = append(modes, 1)
			}
			labels = append(labels, tr("原始数据"))
			modes = append(modes, 2)
			cur := 0
			for i, m := range modes {
				if m == viewMode {
					cur = i
				}
			}
			if paperSegmented(c, &cur, labels...) {
				a.setFullMode(sc.ID, modes[cur])
			}
			topBarDivider(c, p)
		}
		if !cal {
			if plot && viewMode == 0 {
				if topBarPillToggle(c, "full-top-big:"+sc.ID, icon("maximize-2"), tr("大图"), a.big, false).Clicked() {
					a.big = !a.big
				}
			}
			if isMac() {
				if toolbarIconBtn(c, "full-top-ref:"+sc.ID, "refresh-cw", tr("刷新数据"), false, false).Clicked() {
					a.refreshScript(sc)
				}
			} else {
				a.topBarRefreshControl(c, p, "full-top-ref:"+sc.ID, sc.ID, tr("刷新数据"), func() {
					a.refreshScript(sc)
				})
			}
			if menuBarOffered(meta) {
				inBar := a.menuBarOn(sc.ID)
				tip := tr("在菜单栏显示")
				if inBar {
					tip = tr("从菜单栏移除")
				}
				if toolbarIconBtn(c, "full-top-menubar:"+sc.ID, "gauge", tip, false, inBar).Clicked() {
					a.toggleMenuBar(sc.ID)
				}
			}
			a.topBarResetBtn(c, p, sc)
			topBarDivider(c, p)
		}
		if paperToolbarBtn(c.Key("full-top-edit:"+sc.ID), tr("编辑"), false).Clicked() {
			a.router.Push("/edit/" + sc.ID)
		}
	})
}

// --- Scene 3: Component Directory ("/edit") ---

func (a *app) topBarEditListScene(c *ui.Context, p palette, _ string) {
	filtered := a.filteredComponents()
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, tr("组件管理")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		ui.Text(c, fmt.Sprintf(tr("%d 个组件"), len(filtered))).
			FontSize(11.5).FontWeight(500).FontFeatures("tnum").TextColor(p.muted).NoWrap()
		if a.width >= 1120 {
			topBarDivider(c, p)
			paperSegmented(c, &a.editorKind, tr("全部"), tr("脚本"), tr("数据表"), ".bar")
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if paperToolbarBtn(c.Key("edit-top-new-script"), tr("+ 脚本"), true).Clicked() {
			a.newScript()
			a.router.Push("/edit/" + a.editorID)
		}
		if paperToolbarBtn(c.Key("edit-top-new-table"), tr("+ 数据表"), false).Clicked() {
			a.newTable()
			a.router.Push("/edit/" + a.editorID)
		}
		if paperToolbarBtn(c.Key("edit-top-new-bar"), "+ .bar", false).Clicked() {
			if a.win != nil {
				a.openBarFileDialog()
			} else {
				a.panel, a.transferText, a.transferErr = "import", "", ""
			}
		}
		if toolbarIconBtn(c, "edit-top-import", "download", tr("导入脚本"), false, a.panel == "import").Clicked() {
			if a.panel == "import" {
				a.panel = ""
			} else {
				a.panel, a.transferText, a.transferErr = "import", "", ""
			}
		}
	})
}

// --- Scene 4: Component Detail Editor ("/edit/{id}") ---

func (a *app) topBarEditDetailScene(c *ui.Context, p palette, path string) {
	if id := strings.TrimPrefix(path, "/edit/"); id != "" && id != a.editorRouteID {
		a.editorRouteID = id
		a.openEditor(id)
	}
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		ui.Text(c, tr("组件设置")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if a.draft.Name != "" {
			ui.Text(c, "· "+a.scriptDisplayName(a.draft)).FontSize(12.5).TextColor(p.muted).SingleLine().Ellipsis("…")
		}
		if a.draftDirty() {
			chip(c, tr("未保存"), p.warn, p.warn.Alpha(0.14))
		}
		if a.status != "" {
			ui.Text(c, a.status).FontSize(11.5).TextColor(p.muted).SingleLine().Ellipsis("…")
		}
		ui.Spacer(c)
	})
	if a.draft.ID != "" {
		a.editorTopBarActions(c, p)
	}
}

// --- Scene 5: Menu Bar Manager ("/bar", "/bar/{id}") ---

func (a *app) topBarBarScene(c *ui.Context, p palette, _ string) {
	var selected *store.Script
	if a.barSelectedID != "" {
		if sc, ok := a.store.Script(a.barSelectedID); ok {
			selected = &sc
		}
	}
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, tr("菜单管理")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if selected != nil {
			sc := *selected
			ui.Text(c, "·").FontSize(12.5).TextColor(p.faint).Shrink(0)
			ui.Text(c, a.scriptDisplayName(sc)).FontSize(13).FontWeight(550).TextColor(p.text).SingleLine().Ellipsis("…")
			if sc.IsBar() {
				pl := a.barPlacement(sc.ID)
				lbl := tr("已停用")
				if pl.Enabled {
					lbl = tr("已启用")
				}
				if topBarPillToggle(c, "bar-top-en:"+sc.ID, nil, lbl, pl.Enabled, false).Clicked() {
					pl.Enabled = !pl.Enabled
					a.setBarPlacement(sc.ID, pl)
				}
			} else {
				inBar := a.menuBarOn(sc.ID)
				lbl := tr("未固定")
				if inBar {
					lbl = tr("菜单栏")
				}
				if topBarPillToggle(c, "bar-top-pin:"+sc.ID, nil, lbl, inBar, false).Clicked() {
					a.toggleMenuBar(sc.ID)
				}
			}
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if selected != nil {
			sc := *selected
			a.barThemeSwitcher(c, p)
			topBarDivider(c, p)
			if sc.IsBar() {
				if isMac() {
					if toolbarIconBtn(c, "bar-top-ref:"+sc.ID, "refresh-cw", tr("刷新"), false, false).Clicked() {
						a.refreshBar(sc.ID)
					}
				} else {
					a.refreshIconButton(c, "bar-top-ref:"+sc.ID, sc.ID, tr("刷新"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
						a.refreshBar(sc.ID)
					})
				}
				homeTip := tr("显示在首页")
				if sc.Home {
					homeTip = tr("从首页移除")
				}
				if toolbarIconBtn(c, "bar-top-home:"+sc.ID, "layout-grid", homeTip, false, sc.Home).Clicked() {
					a.toggleScriptHome(sc)
				}
			} else {
				if isMac() {
					if toolbarIconBtn(c, "bar-top-ref:"+sc.ID, "refresh-cw", tr("刷新"), false, false).Clicked() {
						a.refreshScript(sc)
						a.syncMenuBar()
					}
				} else {
					a.refreshIconButton(c, "bar-top-ref:"+sc.ID, sc.ID, tr("刷新"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
						a.refreshScript(sc)
						a.syncMenuBar()
					})
				}
				if toolbarIconBtn(c, "bar-top-full:"+sc.ID, "maximize-2", tr("全屏查看"), false, false).Clicked() {
					a.router.Push("/full/" + sc.ID)
				}
			}
			if toolbarIconBtn(c, "bar-top-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).Clicked() {
				a.router.Push("/edit/" + sc.ID)
			}
			if sc.IsBar() {
				moreBtn := topBarSVGIconBtn(c, "bar-top-more:"+sc.ID, barMoreSVG, tr("更多操作"), false, a.barMoreOpen)
				if moreBtn.Clicked() {
					a.barMoreOpen = !a.barMoreOpen
				}
				ui.PopoverBase(c, moreBtn, &a.barMoreOpen, func(panel ui.Element) {
					paperPopoverPanel(p, panel, 188).Children(func() {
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
			}
			topBarDivider(c, p)
		}
		if toolbarIconBtn(c, "bar-top-import", "plus", tr("导入 .bar 组件"), false, a.barImportOpen).Clicked() {
			a.barImportOpen = !a.barImportOpen
			a.barImportErr = ""
		}
	})
}

// --- Scene 6: Community Market ("/community", "/community/{id}", "/community/publish") ---

func (a *app) topBarCommunityScene(c *ui.Context, p palette, _ string) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, tr("社区市场")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if len(a.comm.items) > 0 {
			chip(c, fmt.Sprintf(tr("%d 个组件"), len(a.comm.items)), p.muted, p.chip)
		}
		if a.communityOfflineBlocked() && len(a.comm.items) > 0 {
			chip(c, tr("离线快照"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if !isMobile() && toolbarIconBtn(c, "comm-top-zip", "download", tr("导入组件包"), false, false).Clicked() {
			a.pickImportWidgetZip()
		}
		if toolbarIconBtn(c, "comm-top-refresh", "refresh-cw", tr("刷新市场"), false, false).Clicked() {
			a.refreshCommunity()
		}
		if paperToolbarBtn(c.Key("comm-top-pub"), tr("发布组件"), true).Clicked() {
			a.openPublishPage()
		}
	})
}

func (a *app) topBarCommunityDetailScene(c *ui.Context, p palette, path string) {
	id := strings.TrimPrefix(path, "/community/")
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		title := id
		if w, ok := a.findCommunityWidget(id); ok && w.Name != "" {
			title = w.Name
		} else if a.comm.detail != nil && a.comm.detail.Manifest.ID == id && a.comm.detail.Manifest.Name != "" {
			title = a.comm.detail.Manifest.Name
		}
		ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine().Ellipsis("…")
		if w, ok := a.findCommunityWidget(id); ok {
			tag := ".js"
			if w.Kind == "bar" {
				tag = ".bar"
			}
			chip(c, tag, p.accent, p.accentSoft)
		}
		ui.Spacer(c)
	})
	if w, ok := a.findCommunityWidget(id); ok {
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
			if !isMobile() && a.comm.detail != nil && a.comm.detail.Manifest.ID == id {
				if toolbarIconBtn(c, "comm-top-expzip:"+id, "download", tr("导出组件包 (.zip)"), false, false).Clicked() {
					a.exportCommunityWidgetZip(*a.comm.detail)
				}
			}
			localSc, installed := a.installedCommunityScript(w.ID)
			if installed {
				if paperToolbarBtn(c.Key("comm-top-open"), tr("打开"), false).Clicked() {
					if localSc.IsBar() {
						a.router.Push("/bar/" + localSc.ID)
					} else {
						a.router.Push("/edit/" + localSc.ID)
					}
				}
				if paperToolbarBtn(c.Key("comm-top-upd"), tr("更新"), true).Clicked() && !a.comm.busy {
					a.installCommunityWidget(w)
				}
			} else {
				if paperToolbarBtn(c.Key("comm-top-ins"), tr("安装到本地"), true).Clicked() && !a.comm.busy {
					a.installCommunityWidget(w)
				}
			}
		})
	}
}

func (a *app) topBarCommunityPublishScene(c *ui.Context, p palette, _ string) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		ui.Text(c, tr("直接发布组件")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		capLbl := tr("自主截取预览图")
		if a.comm.pubCapBusy {
			capLbl = tr("正在截图…")
		}
		if paperToolbarBtn(c.Key("comm-pub-top-cap"), capLbl, false).Clicked() && !a.comm.pubCapBusy {
			a.capturePublishPreviews()
		}
		pubLbl := tr("直接发布")
		if a.comm.busy {
			pubLbl = tr("发布中…")
		}
		if paperToolbarBtn(c.Key("comm-pub-top-sub"), pubLbl, true).Clicked() && !a.comm.busy {
			a.submitPublish()
		}
	})
}

// --- Scene 7: Data Sources ("/feeds") ---

func (a *app) topBarFeedsScene(c *ui.Context, p palette, _ string) {
	srcs := a.store.Feeds()
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		ui.Text(c, tr("数据源")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if len(srcs) > 0 {
			chip(c, fmt.Sprintf("%d", len(srcs)), p.muted, p.chip)
		}
		if a.set.Offline {
			chip(c, tr("离线模式"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if len(srcs) > 0 && !a.set.Offline {
			if toolbarIconBtn(c, "feeds-top-refresh", "refresh-cw", tr("刷新全部"), false, false).Clicked() {
				list := append([]feed.Source(nil), srcs...)
				go func() {
					a.runner.PollDue(context.Background(), list, 4, func(src feed.Source, _ feed.Sample, _ error) {
						id := src.ID
						a.post(func() { a.refreshFeed(id) })
					})
				}()
				c.Toast(tr("已触发刷新"))
			}
		}
		if paperToolbarBtn(c.Key("feeds-top-add"), tr("+ 添加数据源"), true).Clicked() {
			a.feedForm = feedForm{open: true, note: a.feedForm.note}
		}
	})
}

// --- Scene 8: Commands ("/commands") ---

func (a *app) topBarCommandsScene(c *ui.Context, p palette, _ string) {
	cmds := a.store.Commands()
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		ui.Text(c, tr("命令任务")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if len(cmds) > 0 {
			chip(c, fmt.Sprintf("%d", len(cmds)), p.muted, p.chip)
		}
		if a.set.Offline {
			chip(c, tr("离线模式"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if topBarPillToggle(c, "cmds-top-exec", icon("zap"), tr("允许执行自定义本机命令"), a.set.AllowExec, false).Clicked() {
			a.set.AllowExec = !a.set.AllowExec
			a.saveSettings()
		}
		if paperToolbarBtn(c.Key("cmds-top-add"), tr("+ 新建命令"), true).Clicked() {
			a.cmdForm.open = true
			a.cmdForm.editing = ""
			a.cmdForm.id = ""
			a.cmdForm.name = ""
			a.cmdForm.desc = ""
			a.cmdForm.shellIdx = 0
			a.cmdForm.customShell = ""
			a.cmdForm.workDir = ""
			a.cmdForm.command = ""
			a.cmdForm.paramsText = ""
			a.cmdForm.extractText = ""
			a.cmdForm.everyIdx = 0
			a.cmdForm.timeoutText = "15"
			a.cmdForm.testResult = nil
		}
	})
}

// --- Scene 9: Credentials ("/credentials") ---

func (a *app) topBarCredentialsScene(c *ui.Context, p palette, _ string) {
	var total, ready int
	if a.credMgr != nil {
		recs := a.credMgr.List()
		total = len(recs)
		for _, r := range recs {
			if r.Status == cred.StatusReady && r.HasSecret {
				ready++
			}
		}
	}
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.BackButton(c, a.router)
		ui.Text(c, tr("凭据管理")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		if total > 0 {
			chip(c, fmt.Sprintf(tr("已就绪 %d / 共 %d"), ready, total), p.down, p.down.Alpha(0.12))
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		if paperToolbarBtn(c.Key("cred-top-add"), tr("+ 新建凭据"), true).Clicked() {
			a.credForm.open = true
			a.credForm.editing = ""
			a.credForm.id = ""
			a.credForm.name = ""
			a.credForm.origin = ""
			a.credForm.domains = ""
			a.credForm.pickCookies = ""
			a.credForm.loginURL = ""
			a.credForm.readyURL = ""
			a.credForm.readyCookies = ""
			a.credForm.refreshOn = "401,403"
			a.credForm.typeIdx = 0
			a.credForm.providerIdx = 0
			a.credForm.headerName = ""
			a.credForm.headerPrefix = ""
			a.credForm.cdpURL = ""
		}
	})
}

// --- Scene 10: Settings ("/settings" and standalone Settings window) ---

func (a *app) topBarSettingsScene(c *ui.Context, p palette, _ string) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		if isMac() {
			ui.Row(c).Background(macChrome).Padding(2, 8).Children(func() {
				ui.Text(c, tr("设置")).FontSize(fsCaption).Bold().TextColor(macBlack).NoWrap()
			})
		} else {
			ui.Text(c, tr("设置")).FontSize(13.5).FontWeight(600).TextColor(p.text).NoWrap()
		}
		ui.Spacer(c)
	})
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
		a.topBarOfflineToggle(c, p)
		a.topBarQuickThemeBtn(c, p)
		if v := versionString(); v != "" {
			ui.Text(c, v).FontSize(11).FontFeatures("tnum").TextColor(p.faint).Padding(0, 4).NoWrap()
		}
	})
}
