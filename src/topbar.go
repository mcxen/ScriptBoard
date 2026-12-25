package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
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
	build func(a *app, p palette, path string)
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

func (a *app) topBarMainContent(p palette, path string) {
	for _, sc := range a.topBarScenes() {
		if sc.match(path) {
			sc.build(a, p, path)
			return
		}
	}
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text(appName()).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		ui.Spacer()
	})
}

func topBarDivider(p palette) {
	ui.Box().Style(style.Width(1), style.Height(14), style.Background(p.hairline), style.NoShrink(true))
}

func topBarSVGIconBtn(key string, svg *ui.SVG, tip string, danger, active bool) ui.Element {
	p := pal()
	if isMac() {
		fg := macBlack
		attrs := []style.Attr{
			style.Width(26), style.Height(26), style.Radius(0),
			style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
		}
		if active {
			fg = macWhite
			attrs = append(attrs, style.Background(macAccent), style.BorderWidth(1), style.BorderColor(macBlack))
			return ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip).Children(func() {
				ui.Icon(svg).Style(style.FontSize(13), style.TextColor(fg))
			})
		}
		attrs = append(attrs, style.Background(macFace), style.Hover(style.Background(macWhite)))
		return macBevel(ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip), false).Children(func() {
			ui.Icon(svg).Style(style.FontSize(13), style.TextColor(fg))
		})
	}
	fg := p.muted
	attrs := []style.Attr{
		style.Width(28), style.Height(28), style.Radius(radControl),
		style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
	}
	if active {
		attrs = append(attrs, style.Background(p.card), style.BorderWidth(1), style.BorderColor(p.accent))
		fg = p.accent
	} else if danger {
		attrs = append(attrs, style.Hover(style.Of(style.Background(p.up.Alpha(0.12)), style.BorderWidth(1), style.BorderColor(p.up.Alpha(0.28)))))
	} else {
		attrs = append(attrs, style.Hover(style.Of(style.Background(p.hover), style.BorderWidth(1), style.BorderColor(p.hairline))))
	}
	return ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip).Children(func() {
		ui.Icon(svg).Style(style.FontSize(14), style.TextColor(fg))
	})
}

func topBarPillToggle(key string, svg *ui.SVG, text string, active, warn bool) ui.Element {
	p := pal()
	if isMac() {
		fg, bg := macBlack, macFace
		attrs := []style.Attr{
			style.Height(26), style.Padding(0, 9), style.Gap(5), style.Radius(0),
			style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
		}
		if active {
			fg, bg = macWhite, macAccent
			attrs = append(attrs, style.Background(bg))
		} else {
			attrs = append(attrs, style.Background(bg), style.Hover(style.Background(macWhite)))
		}
		b := macBevel(ui.ButtonBase().Key(key).Style(attrs...).Label(text), active)
		return b.Children(func() {
			if svg != nil {
				ui.Icon(svg).Style(style.FontSize(12), style.TextColor(fg))
			}
			ui.Text(text).Style(style.FontSize(fsCaption), style.TextColor(fg), style.NoWrap(true))
		})
	}
	fg := p.text
	weight := style.Weight(500)
	attrs := []style.Attr{
		style.Height(28), style.Padding(0, 9), style.Gap(5), style.Radius(radControl),
		style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
	}
	if active {
		tone := p.accent
		if warn {
			tone = p.warn
		}
		attrs = append(attrs, style.Background(tone.Alpha(0.12)), style.BorderWidth(1), style.BorderColor(tone.Alpha(0.42)))
		fg = tone
		weight = style.Weight(600)
	} else {
		attrs = append(attrs,
			style.Background(p.card), style.BorderWidth(1), style.BorderColor(p.border),
			style.Hover(style.Background(p.hover)),
		)
	}
	return ui.ButtonBase().Key(key).Style(attrs...).Label(text).Children(func() {
		if svg != nil {
			ui.Icon(svg).Style(style.FontSize(13), style.TextColor(fg))
		}
		ui.Text(text).Style(style.FontSize(12), style.FontWeight(weight), style.TextColor(fg), style.NoWrap(true))
	})
}

func (a *app) topBarResetBtn(p palette, sc store.Script) {
	if a.confirmReset == sc.ID {
		b := ui.ButtonBase().Key("tb-reset:"+sc.ID).
			Style(
				style.Height(28), style.Padding(0, 9), style.Radius(radControl),
				style.Background(p.warn.Alpha(0.14)), style.BorderWidth(1), style.BorderColor(p.warn.Alpha(0.45)),
				style.Align(style.Center), style.Gap(5), style.Cursor(style.CursorPointer),
			).
			Tooltip(tr("确认重置")).Label(tr("确认重置"))
		b.Children(func() {
			ui.Icon(icon("eraser")).Style(style.FontSize(13), style.TextColor(p.warn))
			ui.Text(tr("确认重置")).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(p.warn), style.NoWrap(true))
		}).OnClick(func() {
			a.clickReset(sc)
			a.bump()
		})
		return
	}
	toolbarIconBtn("tb-reset:"+sc.ID, "eraser", tr("重置数据"), false, false).OnClick(func() {
		a.clickReset(sc)
		a.bump()
	})
}

func (a *app) topBarRefreshControl(p palette, key, stateKey, tip string, onClick func()) {
	st := a.refreshStateOf(stateKey)
	a.refreshIconButton(key, stateKey, tip, 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, onClick)
	switch st.phase {
	case refreshRunning:
		ui.Text(tr("刷新中…")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.accent), style.NoWrap(true))
	case refreshOK:
		ui.Text(tr("已刷新")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.down), style.NoWrap(true))
	case refreshError:
		ui.Text(tr("刷新失败")).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(p.up), style.NoWrap(true))
	}
}

func (a *app) topBarQuickThemeBtn(p palette) {
	dark := p.dark
	name := "moon"
	tip := tr("切换为深色")
	if dark {
		name = "sun"
		tip = tr("切换为浅色")
	}
	toolbarIconBtn("tb-quick-theme", name, tip, false, false).OnClick(func() {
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
	})
}

func (a *app) topBarOfflineToggle(p palette) {
	name := "wifi"
	tip := tr("切换为离线模式")
	if a.set.Offline {
		name = "wifi-off"
		tip = tr("关闭离线模式")
	}
	toolbarIconBtn("tb-quick-offline", name, tip, false, a.set.Offline).OnClick(func() {
		a.set.Offline = !a.set.Offline
		a.saveSettings()
		a.invalidateAll()
	})
}

// --- Scene 1: Home ("/") ---

func (a *app) topBarHomeScene(p palette, _ string) {
	c := ui.Current()
	scripts := a.activeHomeScripts()
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
		a.homeViewTabs(p, true)
		if a.width >= 1160 {
			cntAttrs := []style.Attr{style.Align(style.Center), style.NoShrink(true)}
			if isMac() {
				cntAttrs = append(cntAttrs, style.Background(macChrome), style.Padding(2, 6))
			}
			ui.Row().Style(cntAttrs...).Children(func() {
				ui.Text(fmt.Sprintf(tr("%d 个组件"), len(scripts))).
					Style(style.FontSize(11.5), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(p.muted), style.NoWrap(true))
			})
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		paperSegmented(&a.cardSize, func() {
			a.switchSizePreset(a.cardSize)
		}, tr("小"), tr("中"), tr("大"))
		topBarDivider(p)
		a.homeScaleControl(false)
		if isMac() {
			toolbarIconBtn("home-bar-ref", "refresh-cw", tr("刷新当前视图"), false, false).OnClick(func() {
				a.refreshAllHome(scripts)
			})
		} else {
			a.refreshIconButton("home-bar-ref", "__home_view__", tr("刷新当前视图"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
				a.refreshAllHome(scripts)
			})
		}
		topBarDivider(p)
		if a.editing {
			paperToolbarBtn(tr("重置本尺寸"), false).OnClick(func() {
				a.resetActivePresetSizes()
				c.Toast(tr("已重置布局"))
				a.bump()
			})
			paperToolbarBtn(tr("完成"), true).OnClick(func() {
				a.editing = false
				a.rz = nil
				a.bump()
			})
		} else {
			paperToolbarBtn(tr("编辑布局"), false).OnClick(func() {
				a.editing = true
				a.bump()
			})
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

func (a *app) topBarFullScene(p palette, path string) {
	id, dataPage := strings.CutSuffix(strings.TrimPrefix(path, "/full/"), "/data")
	sc, ok := a.store.Script(id)
	if !ok {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.BackButton(a.router)
			ui.Text(id).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
			ui.Spacer()
		})
		return
	}
	if _, _, pure := a.scriptDataCap(sc); dataPage || pure {
		a.dataDetailTopBar(p, sc)
		return
	}
	if sc.IsBar() {
		sp, _ := a.barSpecOf(sc)
		title := a.scriptDisplayName(sc)
		iconName := barIconName(sp.Icon)
		hasCreds := len(sp.Credentials) > 0
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.BackButton(a.router)
				if iconName != "" {
					widgetIcon(iconName, 14, p.muted).Style(style.NoShrink(true))
				}
				ui.Text(title).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
				ui.Spacer()
			})
			ui.Dynamic(func() {
				a.trackBarComponentUI(sc.ID)
				inst, snap, ok := a.barDetailChromeState(sc)
				if !ok || snap.DetailChrome == nil || snap.DetailChrome.TopCapsule == nil {
					return
				}
				if len(snap.DetailChrome.TopCapsule.Items) == 0 && snap.DetailChrome.TopCapsule.Label == "" {
					return
				}
				th := barThemeFor(barThemeAuto)
				opts := a.barDetailChromeOptions(sc.ID, "main", snap, inst)
				ui.Row().Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
					barui.RenderDetailCapsule(snap.DetailChrome.TopCapsule, th, opts, "tb-main-"+sc.ID)
				})
				ui.Spacer()
			})
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Dynamic(func() {
					a.trackBarComponentUI(sc.ID)
					if hasCreds {
						_ = a.ensureRev().Get()
					}
					if inst, snap, ok := a.barDetailChromeState(sc); ok && snap.DetailChrome != nil && len(snap.DetailChrome.TopActions) > 0 {
						th := barThemeFor(barThemeAuto)
						opts := a.barDetailChromeOptions(sc.ID, "main", snap, inst)
						ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(5)).Children(func() {
							barui.RenderDetailChromeActions(snap.DetailChrome.TopActions, th, opts, "tb-main-"+sc.ID)
						})
					}
					if hasCreds {
						a.barCredentialHealthPill(sc, "tb-main-"+sc.ID)
					}
				})
				a.dataDetailButton(sc)
				toolbarIconBtn("full-bar-ref:"+sc.ID, "refresh-cw", tr("刷新数据"), false, false).OnClick(func() {
					a.refreshBar(sc.ID)
				})
				toolbarIconBtn("full-bar-studio:"+sc.ID, "settings", tr("组件管理"), false, false).OnClick(func() {
					a.router.Push("/bar/" + sc.ID)
					a.bump()
				})
			})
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
	viewMode, extractedTable := a.resultDetailMode(sc.ID, st)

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

	homeAll := a.activeHomeScripts()
	var switchable []store.Script
	nameCounts := make(map[string]int, len(homeAll))
	for _, hs := range homeAll {
		if !hs.IsBar() {
			switchable = append(switchable, hs)
			nameCounts[strings.ToLower(strings.TrimSpace(a.scriptDisplayName(hs)))]++
		}
	}

	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		if len(switchable) > 1 {
			var swBtn ui.Element
			if isMac() {
				swBtn = macBevel(ui.ButtonBase().Key("full-sw:"+sc.ID).
					Style(
						style.Height(26), style.Padding(0, 8), style.Gap(6), style.Radius(0),
						style.Background(macFace), style.Align(style.Center), style.Shrink(1), style.MinWidth(0),
						style.Cursor(style.CursorPointer),
					).Tooltip(tr("切换组件")).Label(title), a.fullSwitcherOpen)
			} else {
				swAttrs := []style.Attr{
					style.Height(28), style.Padding(0, 8), style.Gap(6), style.Radius(radControl),
					style.Align(style.Center), style.Shrink(1), style.MinWidth(0), style.Cursor(style.CursorPointer),
				}
				if a.fullSwitcherOpen {
					swAttrs = append(swAttrs, style.Background(p.card), style.BorderWidth(1), style.BorderColor(p.accent))
				} else {
					swAttrs = append(swAttrs, style.Hover(style.Background(p.hover)))
				}
				swBtn = ui.ButtonBase().Key("full-sw:" + sc.ID).Style(swAttrs...).Tooltip(tr("切换组件")).Label(title)
			}
			swBtn.Children(func() {
				if icName != "" {
					widgetIcon(icName, 13.5, p.muted).Style(style.NoShrink(true))
				}
				ui.Text(title).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
				ui.Icon(lucideChevronDown()).Style(style.FontSize(12), style.TextColor(p.faint), style.NoShrink(true))
			})
			swBtn.OnClick(func() {
				a.fullSwitcherOpen = !a.fullSwitcherOpen
				a.bump()
			})
			swOpenSig := bindOpenSig(&a.fullSwitcherOpen, a.bump)
			ui.PopoverBase(swBtn, swOpenSig, func(panel ui.Element) {
				paperPopoverPanel(p, panel, 224).Children(func() {
					ui.Text(tr("切换组件")).Style(style.FontSize(fsTiny), style.FontWeight(600), style.TextColor(p.faint), style.Padding(4, 10, 4, 10))
					for _, item := range switchable {
						item := item
						im, _ := a.metaOf(item)
						disp := a.scriptDisplayName(item)
						if nameCounts[strings.ToLower(strings.TrimSpace(disp))] > 1 {
							disp = disp + " (" + item.ID + ")"
						}
						paperMenuRow(im.Icon, nil, disp, item.ID == sc.ID, false).OnClick(func() {
							a.fullSwitcherOpen = false
							a.bump()
							if item.ID != sc.ID {
								a.router.Replace("/full/" + item.ID)
							}
						})
					}
				})
			})
		} else {
			if icName != "" {
				widgetIcon(icName, 14, p.muted).Style(style.NoShrink(true))
			}
			ui.Text(title).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
		}
		if sub != "" {
			ui.Text("·").Style(style.FontSize(12), style.TextColor(p.faint), style.NoShrink(true))
			ui.Text(sub).Style(style.FontSize(12), style.TextColor(p.muted), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
		}
		ui.Spacer()
	})

	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		a.dataDetailButton(sc)
		if !cal && st.err == nil && !st.loading {
			a.fullViewModeBar(sc.ID, viewMode, extractedTable != nil, true)
			topBarDivider(p)
		}
		if !cal {
			if plot && viewMode == 0 {
				topBarPillToggle("full-top-big:"+sc.ID, icon("maximize-2"), tr("大图"), a.big, false).OnClick(func() {
					a.big = !a.big
					a.bump()
				})
			}
			if isMac() {
				toolbarIconBtn("full-top-ref:"+sc.ID, "refresh-cw", tr("刷新数据"), false, false).OnClick(func() {
					a.refreshScript(sc)
				})
			} else {
				a.topBarRefreshControl(p, "full-top-ref:"+sc.ID, sc.ID, tr("刷新数据"), func() {
					a.refreshScript(sc)
				})
			}
			if menuBarOffered(meta) && !isMobile() && a.supported(sc) {
				inBar := a.menuBarOn(sc.ID)
				tip := tr("在菜单栏显示")
				if inBar {
					tip = tr("从菜单栏移除")
				}
				toolbarIconBtn("full-top-menubar:"+sc.ID, "gauge", tip, false, inBar).OnClick(func() {
					a.toggleMenuBar(sc.ID)
				})
			}
			a.topBarResetBtn(p, sc)
			topBarDivider(p)
		}
		paperToolbarBtn(tr("编辑"), false).Key("full-top-edit:" + sc.ID).OnClick(func() {
			a.router.Push("/edit/" + sc.ID)
		})
	})
}

// --- Scene 3: Component Directory ("/edit") ---

func (a *app) topBarEditListScene(p palette, _ string) {
	filtered := a.filteredComponents()
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
		ui.Text(tr("组件管理")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		ui.Text(fmt.Sprintf(tr("%d 个组件"), len(filtered))).
			Style(style.FontSize(11.5), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(p.muted), style.NoWrap(true))
		if a.width >= 1120 {
			topBarDivider(p)
			paperSegmented(&a.editorKind, a.bump, tr("全部"), tr("脚本"), tr("数据表"), ".bar", tr("数据"))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		paperToolbarBtn(tr("+ 脚本"), true).Key("edit-top-new-script").OnClick(func() {
			a.newScript()
			a.bump()
			a.router.Push("/edit/" + a.editorID)
		})
		paperToolbarBtn(tr("+ 数据表"), false).Key("edit-top-new-table").OnClick(func() {
			a.newTable()
			a.bump()
			a.router.Push("/edit/" + a.editorID)
		})
		paperToolbarBtn("+ .bar", false).Key("edit-top-new-bar").OnClick(func() {
			if a.win != nil {
				a.openBarFileDialog()
			} else {
				a.panel, a.transferText, a.transferErr = "import", "", ""
				a.bump()
			}
		})
		toolbarIconBtn("edit-top-new-data", "server", tr("新建纯数据组件"), false, false).OnClick(func() {
			a.newDataComponent()
			a.bump()
			a.router.Push("/edit/" + a.editorID)
		})
		toolbarIconBtn("edit-top-import", "download", tr("导入脚本"), false, a.panel == "import").OnClick(func() {
			if a.panel == "import" {
				a.panel = ""
			} else {
				a.panel, a.transferText, a.transferErr = "import", "", ""
			}
			a.bump()
		})
	})
}

// --- Scene 4: Component Detail Editor ("/edit/{id}") ---

func (a *app) topBarEditDetailScene(p palette, path string) {
	if a.editorLastRoute != path {
		a.editorLastRoute = path
		if id := strings.TrimPrefix(path, "/edit/"); id != "" && id != a.editorRouteID {
			a.editorRouteID = id
			a.openEditor(id)
		}
	}
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Text(tr("组件设置")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if a.draft.Name != "" {
			ui.Text("· "+a.scriptDisplayName(a.draft)).Style(style.FontSize(12.5), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		}
		if a.draftDirty() {
			chip(tr("未保存"), p.warn, p.warn.Alpha(0.14))
		}
		if a.status != "" {
			ui.Text(a.status).Style(style.FontSize(11.5), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
		}
		ui.Spacer()
	})
	if a.draft.ID != "" {
		a.editorTopBarActions(p)
	}
}

// --- Scene 5: Menu Bar Manager ("/bar", "/bar/{id}") ---

func (a *app) topBarBarScene(p palette, _ string) {
	var selected *store.Script
	if a.barSelectedID == "" {
		if all := a.workbenchScripts(); len(all) > 0 {
			a.barSelectedID = all[0].ID
		}
	}
	if a.barSelectedID != "" {
		if sc, ok := a.store.Script(a.barSelectedID); ok {
			selected = &sc
		}
	}
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text(tr("菜单管理")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if selected != nil {
			sc := *selected
			_, _, isDataOnly := a.scriptDataCap(sc)
			ui.Text("·").Style(style.FontSize(12.5), style.TextColor(p.faint), style.NoShrink(true))
			ui.Text(a.scriptDisplayName(sc)).Style(style.FontSize(13), style.FontWeight(550), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
			if isDataOnly {
				chip(tr("纯数据"), p.accent, p.accentSoft)
			} else if sc.IsBar() {
				pl := a.barPlacement(sc.ID)
				lbl := tr("已停用")
				if pl.Enabled {
					lbl = tr("已启用")
				}
				topBarPillToggle("bar-top-en:"+sc.ID, nil, lbl, pl.Enabled, false).OnClick(func() {
					pl.Enabled = !pl.Enabled
					a.setBarPlacement(sc.ID, pl)
					a.bump()
				})
			} else {
				inBar := a.componentInMenuBar(sc)
				lbl := tr("不在菜单栏")
				if inBar {
					lbl = tr("菜单栏")
				}
				topBarPillToggle("bar-top-pin:"+sc.ID, nil, lbl, inBar, false).OnClick(func() {
					a.setComponentInMenuBar(sc, !inBar)
				})
			}
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		if selected != nil {
			sc := *selected
			decl, hasUI, isDataOnly := a.scriptDataCap(sc)
			stageMode := a.effectiveBarStageMode(sc)
			inDataMode := stageMode == 1 && decl != nil

			// Dual-capability components get a crisp [ 预览 | 数据 ] switcher in the top bar.
			if hasUI && decl != nil {
				m := stageMode
				paperSegmented(&m, func() {
					a.setBarStageMode(sc.ID, m)
				}, tr("预览"), tr("数据"))
				topBarDivider(p)
			}

			if inDataMode {
				a.dataDetailButton(sc)
				compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
				opName := a.activeFabricOp(sc, decl)
				busy := a.isFabricOpBusy(compID, opName)
				toolbarIconBtn("bar-top-data-run:"+sc.ID, "play", tr("立即运行（绕过缓存）"), false, busy).OnClick(func() {
					a.invokeFabricOpAsync(sc, compID, opName, true)
				})
				toolbarIconBtn("bar-top-data-ref:"+sc.ID, "refresh-cw", tr("读取或刷新数据"), false, false).OnClick(func() {
					a.invokeFabricOpAsync(sc, compID, opName, false)
				})
			} else if !isDataOnly {
				a.barThemeSwitcher(p)
				topBarDivider(p)
				if sc.IsBar() {
					if isMac() {
						toolbarIconBtn("bar-top-ref:"+sc.ID, "refresh-cw", tr("刷新"), false, false).OnClick(func() {
							a.refreshBar(sc.ID)
						})
					} else {
						a.refreshIconButton("bar-top-ref:"+sc.ID, sc.ID, tr("刷新"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
							a.refreshBar(sc.ID)
						})
					}
					if a.supportsCard(sc) {
						homeTip := tr("显示在总览")
						if sc.Home {
							homeTip = tr("从总览移除")
						}
						toolbarIconBtn("bar-top-home:"+sc.ID, "layout-grid", homeTip, false, sc.Home).OnClick(func() {
							a.toggleScriptHome(sc)
							a.bump()
						})
					}
					a.detailEntryButton("bar-top-detail", sc)
				} else {
					if isMac() {
						toolbarIconBtn("bar-top-ref:"+sc.ID, "refresh-cw", tr("刷新"), false, false).OnClick(func() {
							a.refreshScript(sc)
							a.syncMenuBar()
						})
					} else {
						a.refreshIconButton("bar-top-ref:"+sc.ID, sc.ID, tr("刷新"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
							a.refreshScript(sc)
							a.syncMenuBar()
						})
					}
					a.detailEntryButton("bar-top-detail", sc)
				}
			}
			toolbarIconBtn("bar-top-edit:"+sc.ID, "pencil-line", tr("编辑"), false, false).OnClick(func() {
				a.router.Push("/edit/" + sc.ID)
			})
			// The same "more" menu on both kinds, so a script can be exported
			// and deleted here too instead of only in the editor.
			moreBtn := topBarSVGIconBtn("bar-top-more:"+sc.ID, barMoreSVG, tr("更多操作"), false, a.barMoreOpen)
			moreBtn.OnClick(func() {
				a.barMoreOpen = !a.barMoreOpen
				a.bump()
			})
			moreOpenSig := bindOpenSig(&a.barMoreOpen, a.bump)
			ui.PopoverBase(moreBtn, moreOpenSig, func(panel ui.Element) {
				paperPopoverPanel(p, panel, 196).Children(func() {
					a.componentMoreItems(p, sc, func() {
						a.barMoreOpen = false
						a.bump()
					})
				})
			})
			topBarDivider(p)
		}
		toolbarIconBtn("bar-top-import", "plus", tr("导入 .bar 组件"), false, a.barImportOpen).OnClick(func() {
			a.barImportOpen = !a.barImportOpen
			a.barImportErr = ""
			a.bump()
		})
	})
}

// --- Scene 6: Community Market ("/community", "/community/{id}", "/community/publish") ---

func (a *app) topBarCommunityScene(p palette, _ string) {
	_, updatable := a.communityCounts()
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text(tr("社区市场")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if len(a.comm.items) > 0 {
			chip(fmt.Sprintf(tr("%d 个组件"), len(a.comm.items)), p.muted, p.chip)
		}
		if updatable > 0 {
			chip(fmt.Sprintf(tr("可更新 %d"), updatable), p.warn, p.warn.Alpha(0.16))
		}
		if a.communityOfflineBlocked() && len(a.comm.items) > 0 {
			chip(tr("离线快照"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		if a.comm.batchUpdating {
			paperToolbarBtn(fmt.Sprintf(tr("更新中 %d/%d"), a.comm.batchDone, a.comm.batchTotal), false).Key("comm-top-updating")
		} else if updatable > 0 {
			paperToolbarBtn(fmt.Sprintf(tr("全部更新 (%d)"), updatable), false).Key("comm-top-update-all").OnClick(func() {
				a.updateAllCommunityWidgets()
			})
		}
		if !isMobile() {
			toolbarIconBtn("comm-top-zip", "download", tr("导入组件包"), false, false).OnClick(func() {
				a.pickImportWidgetZip()
			})
		}
		toolbarIconBtn("comm-top-refresh", "refresh-cw", tr("刷新市场"), false, false).OnClick(func() {
			a.refreshCommunity()
		})
		paperToolbarBtn(tr("发布组件"), true).Key("comm-top-publish").OnClick(func() {
			a.openPublishPage()
		})
	})
}

func (a *app) topBarCommunityDetailScene(p palette, path string) {
	id := strings.TrimPrefix(path, "/community/")
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		title := id
		if w, ok := a.findCommunityWidget(id); ok && w.Name != "" {
			title = w.Name
		} else if a.comm.detail != nil && a.comm.detail.Manifest.ID == id && a.comm.detail.Manifest.Name != "" {
			title = a.comm.detail.Manifest.Name
		}
		ui.Text(title).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…"))
		if w, ok := a.findCommunityWidget(id); ok {
			tag := ".js"
			if w.Kind == "bar" {
				tag = ".bar"
			}
			chip(tag, p.accent, p.accentSoft)
		}
		ui.Spacer()
	})
	if a.comm.detail != nil && a.comm.detail.Manifest.ID == id {
		w := a.comm.detail.Manifest
		if idxW, ok := a.findCommunityWidget(id); ok {
			w = idxW
		}
		ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
			if a.canShareWidget(id) {
				actionIcon(lucideShare2(), tr("分享组件"), false).OnClick(func() { a.showWidgetShare(w) })
			}
			if !isMobile() && a.comm.detail != nil && a.comm.detail.Manifest.ID == id {
				toolbarIconBtn("comm-top-expzip:"+id, "download", tr("导出组件包 (.zip)"), false, false).OnClick(func() {
					a.exportCommunityWidgetZip(*a.comm.detail)
				})
			}
			if a.comm.detailUnavailable != "" {
				hint(tr("此设备不支持"))
				return
			}
			status, localSc, _ := a.communityWidgetState(w, a.installedCommunityMap())
			switch status {
			case commStatusUpdating:
				paperToolbarBtn(tr("更新中…"), false).Key("comm-top-busy:" + id)
			case commStatusUpdateAvailable:
				paperToolbarBtn(tr("打开"), false).Key("comm-top-open:" + id).OnClick(func() {
					if localSc.IsBar() {
						a.router.Push("/bar/" + localSc.ID)
					} else {
						a.router.Push("/edit/" + localSc.ID)
					}
				})
				paperToolbarBtn(tr("更新"), true).Key("comm-top-update:" + id).OnClick(func() {
					a.installCommunityWidget(w)
				})
			case commStatusUpToDate:
				chip(tr("已最新"), p.down, p.down.Alpha(0.14))
				paperToolbarBtn(tr("打开"), false).Key("comm-top-open:" + id).OnClick(func() {
					if localSc.IsBar() {
						a.router.Push("/bar/" + localSc.ID)
					} else {
						a.router.Push("/edit/" + localSc.ID)
					}
				})
			default:
				paperToolbarBtn(tr("安装到本地"), true).Key("comm-top-install:" + id).OnClick(func() {
					a.installCommunityWidget(w)
				})
			}
		})
	}
}

func (a *app) topBarCommunityPublishScene(p palette, _ string) {
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Text(tr("直接发布组件")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		capLbl := tr("自主截取预览图")
		if a.comm.pubCapBusy {
			capLbl = tr("正在截图…")
		}
		paperToolbarBtn(capLbl, false).Key("comm-top-cap").OnClick(func() {
			if !a.comm.pubCapBusy {
				a.capturePublishPreviews()
			}
		})
		pubLbl := tr("直接发布")
		if a.comm.pubBusy {
			pubLbl = tr("发布中…")
		}
		paperToolbarBtn(pubLbl, true).Key("comm-top-submit").OnClick(func() {
			if !a.comm.pubBusy {
				a.submitPublish()
			}
		})
	})
}

// --- Scene 7: Data Sources ("/feeds") ---

func (a *app) topBarFeedsScene(p palette, _ string) {
	c := ui.Current()
	srcs := a.store.Feeds()
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Text(tr("数据源")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if len(srcs) > 0 {
			chip(fmt.Sprintf("%d", len(srcs)), p.muted, p.chip)
		}
		if a.set.Offline {
			chip(tr("离线模式"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		if len(srcs) > 0 && !a.set.Offline {
			toolbarIconBtn("feeds-top-refresh", "refresh-cw", tr("刷新全部"), false, false).OnClick(func() {
				list := append([]feed.Source(nil), srcs...)
				go func() {
					a.runner.PollDue(context.Background(), list, 4, func(src feed.Source, _ feed.Sample, _ error) {
						id := src.ID
						a.post(func() { a.refreshFeed(id) })
					})
				}()
				c.Toast(tr("已触发刷新"))
			})
		}
		paperToolbarBtn(tr("+ 添加数据源"), true).Key("feeds-top-add").OnClick(func() {
			a.feedForm = feedForm{open: true, note: a.feedForm.note}
			a.bump()
		})
	})
}

// --- Scene 8: Commands ("/commands") ---

func (a *app) topBarCommandsScene(p palette, _ string) {
	cmds := a.store.Commands()
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Text(tr("命令任务")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if len(cmds) > 0 {
			chip(fmt.Sprintf("%d", len(cmds)), p.muted, p.chip)
		}
		if a.set.Offline {
			chip(tr("离线模式"), p.warn, p.warn.Alpha(0.14))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		topBarPillToggle("cmds-top-exec", icon("zap"), tr("允许执行自定义本机命令"), a.set.AllowExec, false).OnClick(func() {
			a.set.AllowExec = !a.set.AllowExec
			a.saveSettings()
		})
		paperToolbarBtn(tr("+ 新建命令"), true).Key("cmds-top-add").OnClick(func() {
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
			a.bump()
		})
	})
}

// --- Scene 9: Credentials ("/credentials") ---

func (a *app) topBarCredentialsScene(p palette, _ string) {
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
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Text(tr("凭据管理")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		if total > 0 {
			chip(fmt.Sprintf(tr("已就绪 %d / 共 %d"), ready, total), p.down, p.down.Alpha(0.12))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		paperToolbarBtn(tr("+ 新建凭据"), true).Key("creds-top-add").OnClick(func() {
			a.resetNewCredForm()
			a.bump()
		})
	})
}

// --- Scene 10: Settings ("/settings" and standalone Settings window) ---

func (a *app) topBarSettingsScene(p palette, _ string) {
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
		if isMac() {
			ui.Row().Style(style.Background(macChrome), style.Padding(2, 8)).Children(func() {
				ui.Text(tr("设置")).Style(style.FontSize(fsCaption), style.FontWeight(style.Bold), style.TextColor(macBlack), style.NoWrap(true))
			})
		} else {
			ui.Text(tr("设置")).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(p.text), style.NoWrap(true))
		}
		ui.Spacer()
	})
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		a.topBarOfflineToggle(p)
		a.topBarQuickThemeBtn(p)
		if v := versionString(); v != "" {
			ui.Text(v).Style(style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(p.faint), style.Padding(0, 4), style.NoWrap(true))
		}
	})
}
