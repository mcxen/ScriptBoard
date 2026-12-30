package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

// navItem is one place the app can go to.
type navItem struct {
	path, icon, label string
	// also lists the paths that belong to the same place, so that it stays
	// lit on them.
	also []string
}

var navItems = []navItem{
	{path: "/", icon: "layout-grid", label: "首页", also: []string{"/full/"}},
	{path: "/edit", icon: "puzzle", label: "组件", also: []string{"/bar"}},
	{path: "/devices", icon: "kubai:monitor-smartphone", label: "设备"},
	{path: "/community", icon: "users", label: "社区", also: []string{"/community/"}},
	{path: "/settings", icon: "settings", label: "设置", also: []string{"/feeds", "/commands", "/credentials"}},
}

// mainNavItems are the pages that live inside the main window; settings opens
// in its own window on desktop and sits apart in the sidebar footer.
var (
	mainNavItems    = navItems[:len(navItems)-1]
	settingsNavItem = navItems[len(navItems)-1]
)

// active reports whether the page at path belongs to the item.
func (n navItem) active(path string) bool {
	if n.path == "/" {
		if path == "/" {
			return true
		}
	} else if path == n.path || strings.HasPrefix(path, n.path+"/") {
		return true
	}
	for _, p := range n.also {
		base := strings.TrimSuffix(p, "/")
		if path == base || strings.HasPrefix(path, base+"/") {
			return true
		}
	}
	return false
}

// view builds the window. A wide window has a sidebar beside the page; a
// narrow one, the phone layout, has a bar of tabs under it.
func (a *app) view() {
	a.ensureRev()
	c := ui.Current()
	applySkin()

	ui.Effect(func() {
		_ = skinSig.Get()
		_ = themeModeSig.Get()
		applySkin()
	})
	ui.Effect(func() {
		a.trackUI()
		a.flushToasts()
		setPageWidth(a.set.ContentWidth)
	})
	ui.Effect(func() {
		sz := c.Size().Get()
		if sz.Width > 0 {
			a.width, a.height = sz.Width, sz.Height
		}
	})
	ui.Effect(func() {
		path := a.router.Path()
		if path != "/community" && !strings.HasPrefix(path, "/community/") {
			a.releaseCommunityPreviews()
		}
		if !strings.HasPrefix(path, "/community/") || path == "/community/publish" {
			a.comm.detailScreenshot = nil
			a.closeCommunitySandbox()
		}
	})

	compactMemo := ui.NewMemo(func() bool {
		sz := c.Size().Get()
		w := sz.Width
		if w <= 0 {
			w = a.width
		}
		if w <= 0 {
			return caps.Platform() == caps.Mobile
		}
		return w < compactWidth
	})

	// Android has no updater: the app looks for a newer APK once, when it starts.
	if isAndroid() && a.win != nil && !a.apkChecked && !a.apkBusy {
		a.checkAPK()
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	a.bindSBADrop(root)
	// Escape closes active overlays first, or goes back one page.
	root.OverlayShortcut(0, ui.KeyEscape, func() {
		switch {
		case a.barOverlayID != "":
			a.barOverlayID = ""
			a.bump()
		case a.homePreviewID != "":
			a.homePreviewID = ""
			a.bump()
		case a.viewEdit.open:
			a.viewEdit.open = false
			a.viewEdit.confirmDel = ""
			a.bump()
		case a.homeImportOpen:
			a.homeImportOpen = false
			a.homeImportErr = ""
			a.bump()
		case a.homeAddMenuOpen:
			a.homeAddMenuOpen = false
			a.bump()
		case a.credForm.open:
			a.credForm.open = false
			a.credForm.editing = ""
			a.bump()
		case a.fullSwitcherOpen:
			a.fullSwitcherOpen = false
			a.bump()
		default:
			a.router.Back()
		}
	})
	if !isMobile() {
		root.OverlayShortcut(ui.Alt, ui.KeyW, func() {
			if a.compact {
				return
			}
			docks := a.collectDockGroups()
			if len(docks.shortcut) == 0 {
				return
			}
			if a.barOverlayID != "" {
				a.barOverlayID = ""
			} else {
				a.barOverlayID = docks.shortcut[0].ID
			}
			a.bump()
		})
		// Cmd+, (macOS) or Ctrl+, (Windows/Linux) opens the settings window.
		root.OverlayShortcut(ui.Cmd, ui.KeyComma, func() {
			a.goTo(settingsNavItem.path)
		})
		// The shortcuts act on the component in the URL, not the last
		// item selected in the retired menu workbench.
		root.OverlayShortcut(ui.Cmd, ui.Key1, func() {
			if strings.HasPrefix(a.router.Path(), "/edit/") {
				a.selectStageMode(false)
			}
		})
		root.OverlayShortcut(ui.Cmd, ui.Key2, func() {
			if strings.HasPrefix(a.router.Path(), "/edit/") {
				a.selectStageMode(true)
			}
		})
	}
	// Closing the window only minimizes it, and Windows and Linux have no menu
	// with a Quit: Ctrl+Q quits there, as Cmd-Q does on a Mac.
	if hasWindowControls() {
		root.OverlayShortcut(ui.Ctrl, ui.KeyQ, func() {
			quitApp()
		})
	}

	root.Children(func() {
		ui.Dynamic(func() {
			_ = skinSig.Get()
			_ = themeModeSig.Get()
			_ = c.Vibrancy().Get()
			compact := compactMemo.Get()
			a.compact = compact
			pShell := pal()
			a.lastDark = pShell.dark
			a.syncSystemBars(pShell.dark)

			shell := skinBackground(ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)))
			shell.Children(func() {
				if !compact {
					ui.Dynamic(func() {
						a.trackUI()
						path := a.router.Path()
						p := pal()
						a.lastDark = p.dark
						a.syncSystemBars(p.dark)
						if !strings.HasPrefix(path, "/full/") {
							a.fullSwitcherOpen = false
						}
						if path != "/credentials" {
							a.credForm.open = false
						}
						if !strings.HasPrefix(path, "/edit/") && (a.editorRouteID != "" || a.editorLastRoute != "") {
							a.editorRouteID = ""
							a.editorLastRoute = ""
							a.status = ""
						}
						desktopTopBar(a, p, path)
					})
				}

				pages := func() {
					skinSurface(ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))).Children(func() {
						a.router.View(func(r *ui.Route) {
							routePath := r.Path()
							a.routeMountSeq++
							mountSeq := a.routeMountSeq
							if a.routeLatestMount == nil {
								a.routeLatestMount = map[string]uint64{}
							}
							a.routeLatestMount[routePath] = mountSeq
							activeRoute := func(tracked bool, body func()) {
								ui.Dynamic(func() {
									if a.router.Path() != routePath {
										return
									}
									if !a.router.CanGoForward() && a.routeLatestMount[routePath] != mountSeq {
										return
									}
									if tracked {
										a.trackUI()
									}
									body()
								})
							}

							switch {
							case r.Match("/"):
								r.Title(func() string { _ = langSig.Get(); return tr("首页") })
								activeRoute(false, func() { a.homeView(c, compact) })
							case r.Match("/bar/{id}"):
								// Replace, don't push: Back must return to the page before
								// the bookmark, not loop through the obsolete URL.
								id := r.Param("id")
								activeRoute(false, func() {
									surface := r.Query("surface")
									if surface == "" {
										surface = "panel"
										if sc, ok := a.store.Script(id); ok {
											if _, _, pure := a.scriptDataCap(sc); pure {
												surface = "data"
											}
										}
									}
									a.router.Replace(componentEditorURL(id, surface))
								})
							case r.Match("/bar"):
								activeRoute(false, func() { a.router.Replace("/edit") })
							case r.Match("/devices"):
								r.Title(func() string { _ = langSig.Get(); return tr("设备") })
								activeRoute(false, func() { a.devicesPage(compact) })
							case r.Match("/edit/{id}"):
								id := r.Param("id")
								r.Title(func() string {
									a.trackUI()
									if a.draft.ID == id && a.draft.Name != "" {
										return a.scriptDisplayName(a.draft)
									}
									return tr("组件设置")
								})
								activeRoute(false, func() {
									if !a.prepareComponentEditor(id) {
										subheader(a, tr("找不到组件"), "", func() { btn(tr("组件")).OnClick(func() { a.router.Replace("/edit") }) })
										return
									}
									a.componentDetailPage(compact)
								})
							case r.Match("/edit"):
								r.Title(func() string { _ = langSig.Get(); return tr("组件") })
								activeRoute(false, func() {
									a.editorRouteID = ""
									// Drop the retired directory mode even for same-path navigation.
									if a.router.Query("view") == "matrix" {
										a.router.Replace("/edit")
									}
									a.componentListPage(compact)
								})
							case r.Match("/full/{id}/data"):
								r.Title(func() string { _ = langSig.Get(); return tr("数据详情") })
								id := r.Param("id")
								activeRoute(false, func() { a.dataDetailPage(id, compact) })
							case r.Match("/full/{id}"):
								r.Title(func() string { _ = langSig.Get(); return tr("查看") })
								id := r.Param("id")
								activeRoute(false, func() { a.fullViewWithContext(c, id, compact) })
							case r.Match("/feeds"):
								r.Title(func() string { _ = langSig.Get(); return tr("数据源") })
								activeRoute(true, func() { a.feedsPage(compact) })
							case r.Match("/commands"):
								r.Title(func() string { _ = langSig.Get(); return tr("命令任务") })
								activeRoute(true, func() { a.commandsPage(compact) })
							case r.Match("/credentials"):
								r.Title(func() string { _ = langSig.Get(); return tr("凭据管理") })
								activeRoute(true, func() { a.credentialsPage(compact) })
							case r.Match("/community/publish"):
								r.Title(func() string { _ = langSig.Get(); return tr("发布组件") })
								activeRoute(true, func() { a.communityPublishPage(compact) })
							case r.Match("/community/{id}"):
								id := r.Param("id")
								r.Title(func() string {
									a.trackUI()
									if w, ok := a.findCommunityWidget(id); ok && w.Name != "" {
										return w.Name
									}
									if a.comm.detail != nil && a.comm.detail.Manifest.ID == id && a.comm.detail.Manifest.Name != "" {
										return a.comm.detail.Manifest.Name
									}
									return tr("组件详情")
								})
								activeRoute(true, func() { a.communityDetailPage(id, compact) })
							case r.Match("/community"):
								r.Title(func() string { _ = langSig.Get(); return tr("社区") })
								activeRoute(true, func() { a.community(compact) })
							case r.Match("/settings"):
								r.Title(func() string { _ = langSig.Get(); return tr("设置") })
								activeRoute(true, func() { a.settings(compact) })
							default:
								ui.Text(tr("页面不存在"))
							}
						})
					})
				}

				if compact {
					ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						pages()
						ui.Dynamic(func() {
							a.trackUI()
							a.tabBar(pal(), a.router.Path())
						})
					})
					ui.Dynamic(func() {
						a.trackUI()
						a.barShortcutOverlay(pal())
						a.homeOverlays(compact)
						a.componentDeleteDialog(compact)
						a.communityPermConfirmDialog(compact)
						a.widgetShareDialog(compact)
					})
					return
				}

				ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					ui.Dynamic(func() {
						a.trackUI()
						a.sidebar(pal(), a.router.Path())
					})
					ui.Dynamic(func() {
						a.trackUI()
						if !isMobile() {
							docks := a.collectDockGroups()
							if len(docks.left) > 0 {
								a.renderBarDockSide(pal(), docks.left, false)
							}
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(pages)
						ui.Dynamic(func() {
							a.trackUI()
							if !isMobile() {
								docks := a.collectDockGroups()
								if len(docks.bottom) > 0 {
									a.renderBarDockBottom(pal(), docks.bottom)
								}
							}
						})
					})
					ui.Dynamic(func() {
						a.trackUI()
						if !isMobile() {
							docks := a.collectDockGroups()
							if len(docks.right) > 0 {
								a.renderBarDockSide(pal(), docks.right, true)
							}
						}
					})
				})
				ui.Dynamic(func() {
					a.trackUI()
					a.barShortcutOverlay(pal())
					a.homeOverlays(compact)
					a.componentDeleteDialog(compact)
					a.communityPermConfirmDialog(compact)
					a.widgetShareDialog(compact)
					if a.router.Path() == "/credentials" {
						a.credEditFormCard(compact)
					}
				})
			})
		})
	})
}

func (a *app) renderBarDockSide(p palette, list []store.Script, right bool) {
	bw := s.BorderWidth(0, 1, 0, 0)
	sideKey := "left"
	if right {
		bw = s.BorderWidth(0, 0, 0, 1)
		sideKey = "right"
	}
	col := ui.Column().Style(
		s.Width(dockSideWidth), s.Height(s.Fill),
		s.Background(p.sidebar), s.BorderColor(p.hairline),
		bw, s.Padding(14, 12),
	)
	col.Children(func() {
		ui.ScrollView().TrackScroll(a.scrollState("dock:"+sideKey)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				for _, sc := range list {
					sc := sc
					a.renderDockedBarPanel(sc, p, func() {
						pl := a.placementFor(sc)
						if right {
							pl.RightSidebar = false
						} else {
							pl.LeftSidebar = false
						}
						a.setBarPlacement(sc.ID, pl)
						a.bump()
					})
				}
			})
		})
	})
}

func (a *app) renderBarDockBottom(p palette, list []store.Script) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(dockBottomHeight),
		s.Background(p.sidebar), s.BorderColor(p.hairline),
		s.Padding(12, 16), s.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		ui.ScrollView().TrackScroll(a.scrollState("dock:bottom")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
				for _, sc := range list {
					sc := sc
					a.renderDockedBarPanel(sc, p, func() {
						pl := a.placementFor(sc)
						pl.BottomBar = false
						a.setBarPlacement(sc.ID, pl)
						a.bump()
					})
				}
			})
		})
	})
}

// sidebar is the brand, the places to go and the state of the network.
func (a *app) sidebar(p palette, path string) {
	if a.set.SidebarCollapsed {
		a.sidebarRail(p, path)
		return
	}
	borderCol := p.hairline
	if isMac() {
		borderCol = macBlack
	}
	_, commUpdatable := a.communityCounts()
	ui.Column().Style(
		s.Width(sidebarWidth), s.Background(p.sidebar), s.BorderColor(borderCol),
		s.Padding(8, 10, 12, 10), s.Gap(3), s.BorderWidth(0, 1, 0, 0),
	).Children(func() {
		if isMac() {
			for _, n := range mainNavItems {
				n := n
				var trailing func()
				if n.path == "/community" && commUpdatable > 0 {
					cnt := commUpdatable
					active := n.active(path)
					trailing = func() {
						fg := macAccent
						if active {
							fg = macWhite
						}
						ui.Text(fmt.Sprintf("%d", cnt)).Style(s.FontSize(fsTiny), s.FontWeight(s.Bold), s.TextColor(fg))
					}
				}
				macSidebarItem(tr(n.label), n.icon, n.active(path), sidebarWidth-20, trailing, func() {
					a.goTo(n.path)
				})
			}
			ui.Spacer()
			ui.Column().Style(
				s.BorderColor(macShade),
				s.Shadow(s.BoxShadow{X: 0, Y: 1, Inset: true, Color: macWhite}),
				s.Padding(8, 0, 0, 0), s.Gap(3), s.BorderWidth(1, 0, 0, 0),
			).Children(func() {
				shortcut := "⌘,"
				if ownControls {
					shortcut = "Ctrl+,"
				}
				lit := settingsNavItem.active(path) || a.settingsWin != nil
				macSidebarItem(tr(settingsNavItem.label), settingsNavItem.icon, lit, sidebarWidth-20, func() {
					if !isMobile() {
						scFg := p.faint
						if lit {
							scFg = macWhite
						}
						ui.Text(shortcut).Style(s.FontSize(fsTiny), s.TextColor(scFg))
					}
				}, func() {
					a.goTo(settingsNavItem.path)
				})
				a.sidebarStatus(p)
			})
			return
		}
		for _, n := range mainNavItems {
			n := n
			var trailing func()
			if n.path == "/community" && commUpdatable > 0 {
				cnt := commUpdatable
				trailing = func() {
					chip(fmt.Sprintf("%d", cnt), p.warn, p.warn.Alpha(0.18))
				}
			}
			navRow("nav:"+n.path, n.icon, tr(n.label), n.active(path), sidebarWidth-20, trailing, func() {
				a.goTo(n.path)
			})
		}
		ui.Spacer()
		ui.Column().Style(s.BorderColor(p.hairline), s.Padding(8, 0, 0, 0), s.Gap(2), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			a.sidebarSettingsButton(p, settingsNavItem.active(path))
			a.sidebarStatus(p)
		})
	})
}

// sidebarSettingsButton opens the standalone settings window on desktop (or the
// /settings page in headless tests / mobile fallback).
func (a *app) sidebarSettingsButton(p palette, active bool) {
	label := tr(settingsNavItem.label)
	shortcut := "⌘,"
	if ownControls {
		shortcut = "Ctrl+,"
	}
	lit := active || a.settingsWin != nil
	navRow("nav:settings", settingsNavItem.icon, label, lit, sidebarWidth-20, func() {
		if !isMobile() {
			ui.Text(shortcut).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		}
	}, func() {
		a.goTo(settingsNavItem.path)
	})
}

// sidebarRail is the sidebar folded: one icon for each place, and the network
// state as a dot, each with its name as a tooltip.
func (a *app) sidebarRail(p palette, path string) {
	borderCol := p.hairline
	if isMac() {
		borderCol = macBlack
	}
	ui.Column().Style(
		s.Width(railWidth), s.Background(p.sidebar), s.BorderColor(borderCol),
		s.Padding(10, 6, 14, 6), s.Gap(6), s.Align(s.Center), s.BorderWidth(0, 1, 0, 0),
	).Children(func() {
		for _, n := range mainNavItems {
			n := n
			macOrRailItem(n, n.active(path), p, func() {
				a.goTo(n.path)
			})
		}
		ui.Spacer()
		ui.Box().Style(s.Width(24), s.Height(1), s.Background(p.hairline))
		macOrRailItem(settingsNavItem, settingsNavItem.active(path) || a.settingsWin != nil, p, func() {
			a.goTo(settingsNavItem.path)
		})
		color := p.down
		if a.set.Offline {
			color = p.warn
		}
		ui.Row().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(color))
	})
}

// toggleSidebar folds the sidebar or opens it again, and keeps the choice.
func (a *app) toggleSidebar() {
	a.set.SidebarCollapsed = !a.set.SidebarCollapsed
	a.persistSettings()
	a.bump()
}

// sidebarToggle is the button that folds the sidebar: a square with the
// panel's icon.
func sidebarToggle(iconName, title string) ui.Element {
	p := pal()
	if isMac() {
		b := ui.ButtonBase().Style(
			s.Width(24), s.Height(24), s.Radius(0),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Background(macFace), s.Hover(s.Background(macWhite)),
		).Label(title).Tooltip(title)
		return macBevel(b, false).Children(func() {
			buttonIcon(b, iconName, 13, macBlack)
		})
	}
	button := ui.ButtonBase().Style(
		s.Width(26), s.Height(26), s.Radius(7),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.hover)),
	).Label(title).Tooltip(title)
	return button.Children(func() {
		buttonIcon(button, iconName, 15, p.muted)
	})
}

// macOrRailItem is one place in the rail: its icon, chosen as a filled square.
func macOrRailItem(n navItem, chosen bool, p palette, onClick func()) {
	label := tr(n.label)
	rad := float32(8)
	if isMac() {
		rad = 0
	}
	attrs := []s.Attr{
		s.Width(34), s.Height(34), s.Radius(rad),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	}
	fg := p.muted
	if isMac() {
		fg = macBlack
		if chosen {
			fg = macWhite
		}
	} else if chosen {
		fg = p.text
	}
	if chosen {
		attrs = append(attrs, s.Background(p.rowSel))
		if isMac() {
			attrs = append(attrs, s.BorderWidth(1), s.BorderColor(macBlack))
		} else if !p.dark {
			attrs = append(attrs, s.BorderWidth(1), s.BorderColor(p.hairline))
		}
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	el := ui.ButtonBase().Style(attrs...).Label(label).Tooltip(label)
	if onClick != nil {
		el = el.OnClick(onClick)
	}
	el.Children(func() {
		buttonIcon(el, n.icon, 17, fg)
	})
}

// sidebarStatus is the line at the foot of the sidebar: online, or offline.
func (a *app) sidebarStatus(p palette) {
	status, color := tr("在线"), p.down
	if a.set.Offline {
		status, color = tr("离线模式"), p.warn
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(7), s.Padding(6, 10)).Children(func() {
		ui.Row().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(color))
		ui.Text(status).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
	})
}

// tabBar is the phone layout's navigation: an icon over a label for each
// place. It hides while the on-screen keyboard is open and fills the bottom
// safe-area inset when at rest.
func (a *app) tabBar(p palette, path string) {
	c := ui.Current()
	bottom := c.SafeArea().Get().Bottom
	if bottom > 120 {
		return
	}
	ui.Row().Role(ui.RoleTabList).Style(
		s.Background(p.card),
		s.Padding(7, 6, 9+bottom, 6),
		s.Margin(0, 0, -bottom, 0),
		s.BorderColor(p.hairline), s.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		for _, n := range navItems {
			n := n
			active := n.active(path)
			fg := p.muted
			attrs := []s.Attr{s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(3), s.Padding(4, 0), s.Radius(radControl)}
			if active {
				fg = p.text
				attrs = append(attrs, s.Background(p.chip))
			}
			el := ui.Column().Key("tab:" + n.path).Role(ui.RoleTab).Focusable().AccessSelected(active).Label(tr(n.label)).Style(attrs...)
			el.Children(func() {
				buttonIcon(el, n.icon, 20, fg)
				ui.Text(tr(n.label)).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(fsTiny), s.TextColor(fg), s.SingleLine(true), s.Ellipsis("…"), s.TextAlign(s.Center))
			})
			el.OnClick(func() {
				if !active {
					a.hapticSelection()
				}
				a.goTo(n.path)
			})
		}
	})
}
