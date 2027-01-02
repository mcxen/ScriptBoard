package main

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/feed"
	"scriptboard/src/internal/plugins"
)

// appVersion is what a build that did not get a version reports (versionString).
const appVersion = "dev"

// settingsNavWidth is the width of the left tab list in the settings UI.
const settingsNavWidth = 184

type settingsTabItem struct {
	key, icon, label string
}

// settingsTabs are the sections shown in the left tab list of Settings.
var settingsTabs = []settingsTabItem{
	{key: "appearance", icon: "sun", label: "外观"},
	{key: "data", icon: "database", label: "数据"},
	{key: "feeds", icon: "globe", label: "数据源"},
	{key: "fabric", icon: "server", label: "数据网关"},
	{key: "mcp", icon: "bot", label: "MCP 服务器"},
	{key: "community", icon: "users", label: "社区"},
	{key: "about", icon: "info", label: "关于"},
}

func settingsTabByKey(key string) settingsTabItem {
	for _, t := range settingsTabs {
		if t.key == key {
			return t
		}
	}
	return settingsTabs[0]
}

// applyLangChoice switches the active language at runtime, clears stale
// results, and refreshes all windows, menu bar items, and running .bar instances.
func (a *app) applyLangChoice(choice string) {
	a.set.Lang = choice
	switch choice {
	case langZH:
		a.langIdx = 1
	case langEN:
		a.langIdx = 2
	case langJA:
		a.langIdx = 3
	case langRU:
		a.langIdx = 4
	default:
		a.langIdx = 0
	}
	setLang(choice)
	if a.set.UpdateSource == updateSourceAuto {
		applyUpdateSource(updateSourceAuto)
	}
	a.invalidateForLang()
	a.persistSettings()
	a.syncMonitorOffline()
	cur := curLang()
	for _, inst := range a.barInsts {
		if inst != nil {
			inst.SetLang(cur)
		}
	}
	if a.barDraftInst != nil {
		a.barDraftInst.SetLang(cur)
	}
	a.syncMenuBar()
	if a.appTray != nil {
		a.appTray.SetToolTip(appName())
	}
	if a.win != nil {
		a.win.SetTitle(appName())
	}
	if a.settingsWin != nil {
		a.settingsWin.SetTitle(tr("设置"))
		a.settingsWin.Update(func() {})
	}
	for id, w := range a.detailWins {
		if w != nil {
			if sc, ok := a.store.Script(id); ok {
				w.SetTitle(a.scriptDisplayName(sc))
			}
			w.Update(func() {})
		}
	}
	for id, w := range a.desktopWins {
		if w != nil {
			if sc, ok := a.store.Script(id); ok {
				w.SetTitle(a.scriptDisplayName(sc))
			}
			w.Update(func() {})
		}
	}
}

// settings is the settings page: a left list of tabs beside the active tab's
// groups of rows (or a horizontal tab strip on phones). On desktop the fused
// traffic-light top bar already renders "设置", so only compact shows an
// in-page heading.
func (a *app) settings(compact bool) { a.settingsBody(compact, compact) }

// settingsBody builds the settings UI; titled says whether it renders its own
// page heading (the standalone settings window puts "设置" in its title row).
func (a *app) settingsBody(compact, titled bool) {
	c := ui.Current()
	p := pal()
	tab := settingsTabByKey(a.settingsTab)
	a.settingsTab = tab.key

	winW := c.Size().Get().Width
	sideNav := !compact && (winW == 0 || winW >= 540)

	if sideNav {
		// Inside the main window (tests/fallback), the main sidebar already
		// uses sidebarWidth, so estimate the pane width from what remains.
		availW := winW
		if titled && availW > sidebarWidth {
			availW -= sidebarWidth
		}
		paneCompact := availW > 0 && (availW-settingsNavWidth) < 520

		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			a.settingsNav(p, tab.key)
			skinSurface(ui.Column().Style(s.Grow(1), s.MinWidth(0))).Children(func() {
				a.pageTracked("settings:"+tab.key, paneCompact, func() {
					if titled {
						header(tr("设置"), "", nil)
					}
					a.settingsTabContent(tab, paneCompact, true)
				}).Key("settings-pane:" + tab.key)
			})
		})
		return
	}

	// Narrow window or phone: horizontal scrollable tab bar over the active tab.
	skinSurface(ui.Column().Style(s.Grow(1))).Children(func() {
		if titled {
			ui.Column().Style(s.Padding(padPhone, padPhone, 6, padPhone)).Children(func() {
				header(tr("设置"), "", nil)
			})
		}
		a.settingsTabStrip(p, tab.key)
		a.pageTracked("settings:"+tab.key, true, func() {
			a.settingsTabContent(tab, true, false)
		}).Key("settings-pane:" + tab.key)
	})
}

// settingsNav is the left tab sidebar of Settings on desktop.
func (a *app) settingsNav(p palette, activeKey string) {
	borderColor := p.hairline
	if isMac() {
		borderColor = macBlack
	}
	ui.Column().
		Style(s.Width(settingsNavWidth), s.NoShrink(true), s.Background(p.sidebar), s.BorderColor(borderColor), s.Padding(14, 10), s.Gap(2), s.BorderWidth(0, 1, 0, 0)).
		Children(func() {
			if isMac() {
				for _, t := range settingsTabs {
					t := t
					macSidebarItem(tr(t.label), t.icon, t.key == activeKey, settingsNavWidth-20, nil, func() {
						a.settingsTab = t.key
						a.bump()
					})
				}
				return
			}
			for _, t := range settingsTabs {
				t := t
				navRow("stab:"+t.key, t.icon, tr(t.label), t.key == activeKey, settingsNavWidth-20, nil, func() {
					a.settingsTab = t.key
					a.bump()
				})
			}
		})
}

// settingsTabStrip is the horizontal tab bar used on phones and narrow windows.
func (a *app) settingsTabStrip(p palette, activeKey string) {
	ui.ScrollView().Scrollbars(false).Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.NoShrink(true), s.BorderColor(p.hairline), s.Padding(6, padPhone, 8, padPhone), s.BorderWidth(0, 0, 1, 0)).
		Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				for _, t := range settingsTabs {
					t := t
					chosen := t.key == activeKey
					fg, icFg := p.muted, p.muted
					if chosen {
						fg, icFg = p.text, p.accent
					}
					attrs := []s.Attr{s.Padding(6, 11), s.Radius(radControl), s.Gap(6), s.Align(s.Center), s.NoShrink(true)}
					if chosen {
						attrs = append(attrs, s.Background(p.rowSel))
						if !p.dark {
							attrs = append(attrs, s.BorderWidth(1), s.BorderColor(p.hairline))
						}
					} else {
						attrs = append(attrs, s.Hover(s.Background(p.hover)))
					}
					el := ui.ButtonBase().Key("stab:" + t.key).Style(attrs...)
					el.Children(func() {
						ui.Icon(icon(t.icon)).Style(s.FontSize(14), s.TextColor(icFg))
						ui.Text(tr(t.label)).Style(s.FontSize(fsSmall), s.TextColor(fg), s.NoWrap(true))
					}).OnClick(func() {
						if a.settingsTab != t.key {
							a.hapticSelection()
						}
						a.settingsTab = t.key
						a.bump()
					})
				}
			})
		})
}

// settingsTabContent renders the groups belonging to tab.
func (a *app) settingsTabContent(tab settingsTabItem, compact, showHeading bool) {
	c := ui.Current()
	p := pal()
	inputW := float32(260)
	if compact {
		inputW = 180
	}

	// Default skin shows a crisp tab heading once at the top of the right pane
	// on desktop so single-group tabs do not repeat the label underneath. On
	// narrow/phone screens the active tab strip pill already labels the tab.
	// Mac OS 9 keeps its classic category bar on every group.
	groupTitled := isMac()
	if !isMac() && showHeading {
		ui.Text(tr(tab.label)).Style(s.FontSize(18), s.FontWeight(650), s.LetterSpacing(-0.3), s.Padding(0, 4))
	}
	singleTitle := func(name string) string {
		if groupTitled {
			return tr(name)
		}
		return ""
	}
	copyPathBtn := func(key, path, msg string) {
		ui.ButtonBase().Key(key).Style(
			s.Width(28), s.Height(28), s.Radius(radControl),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.hover)),
		).Tooltip(tr("复制路径")).Label(tr("复制路径")).Children(func() {
			ui.Icon(icon("copy")).Style(s.FontSize(14), s.TextColor(p.muted))
		}).OnClick(func() {
			copyText(path)
			c.Toast(msg)
		})
	}

	switch tab.key {
	case "appearance":
		themeRows := []row{
			{stack: true, title: tr("风格"), control: func() {
				choose(&a.skinIdx, func() {
					a.set.Skin = skinNames[a.skinIdx]
					setSkin(a.set.Skin)
					a.saveSettings()
					a.syncAppearance()
				}, tr("默认"), "Mac OS 9")
			}},
			{stack: true, title: tr("明暗"), control: func() {
				choose(&a.themeIdx, func() {
					a.set.ThemeMode = themeModes[a.themeIdx]
					setThemeMode(a.set.ThemeMode)
					a.saveSettings()
					a.syncAppearance()
				}, tr("跟随系统"), tr("浅色"), tr("深色"))
			}},
		}
		if !isMac() {
			themeRows = append(themeRows, row{stack: true, title: tr("强调色"), control: func() {
				a.accentColorRow(false)
			}})
		}
		group(singleTitle("外观"), compact, themeRows...)

		uiRows := []row{
			{stack: true, title: tr("语言"), control: func() {
				pick := choose
				if compact {
					pick = dropdown
				}
				pick(&a.langIdx, func() {
					a.applyLangChoice([]string{"", langZH, langEN, langJA, langRU}[a.langIdx])
				}, tr("自动"), "中文", "English", "日本語", "Русский")
			}},
			{stack: true, title: tr("内容宽度"), note: tr("自动仅在首页与详情铺满窗口"), control: func() {
				idx := widthIndex(a.set.ContentWidth)
				choose(&idx, func() {
					a.set.ContentWidth = widthModes[idx]
					a.persistSettings()
				}, tr("自动"), tr("舒适"), tr("宽"), tr("铺满"))
			}},
		}
		if !isMobile() {
			uiRows = append(uiRows, row{title: tr("桌面悬浮条"), note: tr("在桌面置顶显示已开启的菜单栏组件"), control: func() {
				on := a.floatingBarEnabled()
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					if on && a.set.FloatingBarHasXY {
						btn(tr("重置位置")).OnClick(func() {
							a.resetFloatingBarPosition()
						})
					}
					toggle(&on, func() {
						a.setFloatingBarEnabled(on)
					})
				})
			}})
		}
		uiRows = append(uiRows, row{title: tr("欢迎引导"), control: func() {
			btn(tr("打开欢迎引导")).Key("settings-open-welcome").OnClick(func() {
				a.openWelcomeGuide()
			})
		}})
		group(tr("界面与语言"), compact, uiRows...)

	case "data":
		cb := a.cacheStats()
		group(singleTitle("数据"), compact,
			row{title: tr("离线模式"), note: tr("仅使用本地缓存，不发起网络请求"), swOn: &a.set.Offline, swChange: func() {
				a.saveSettings()
			}},
		)
		clearBtn := func(label string, size int64, fn func() error) func() {
			return func() {
				ui.Text(formatBytes(size)).Style(
					s.MinWidth(58), s.TextAlign(s.End), s.FontSize(fsSmall),
					s.FontFeatures("tnum"), s.TextColor(p.muted), s.NoWrap(true),
				)
				b := btn(label).Style(s.MinWidth(80))
				if size == 0 {
					b.Disabled(true)
				}
				b.OnClick(func() {
					if err := fn(); err != nil {
						a.status = err.Error()
						c.Toast(a.status)
					} else {
						a.status = tr("已清除")
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}
		}
		group(tr("缓存与历史"), compact,
			row{title: tr("本地缓存"), note: tr("自动清理过期与超限文件"), control: clearBtn(tr("全部清除"), cb.totalBytes, a.clearCache)},
			row{title: tr("脚本与结果缓存"), note: tr("上限 64 MB"), control: clearBtn(tr("清除"), cb.scriptBytes, a.clearScriptCache)},
			row{title: tr("社区市场缓存"), note: tr("30 天 / 32 MB"), control: clearBtn(tr("清除"), cb.communityBytes, a.clearCommunityCache)},
			row{title: tr("媒体与图片缓存"), note: tr("7 天 / 24 小时"), control: clearBtn(tr("清除"), cb.mediaBytes, a.clearMediaCache)},
			row{title: tr("数据源历史"), note: tr("保留 35 天"), control: clearBtn(tr("清除"), cb.feedBytes, a.clearFeedHistory)},
		)

	case "feeds":
		group(singleTitle("数据源"), compact,
			row{title: tr("允许 exec 协议"), note: tr("允许运行本机命令取数，仅在可信数据源开启"), swOn: &a.set.AllowExec, swChange: func() {
				a.saveSettings()
			}},
		)
		group(tr("管理"), compact,
			row{
				title:   tr("curl 数据源"),
				note:    tr("定时请求接口并记录历史曲线"),
				tooltip: tr("支持的协议：") + strings.Join(feed.Schemes(), " "),
				onClick: a.openFeeds,
			},
			row{
				title:   tr("命令任务"),
				note:    tr("Shell 或 PSH 定时与手动任务"),
				onClick: a.openCommands,
			},
			row{
				title:   tr("凭据管理"),
				note:    tr("钥匙串加密存储与自动刷新"),
				onClick: a.openCredentials,
			},
		)

	case "fabric":
		a.fabricGroups(compact, groupTitled)

	case "mcp":
		a.mcpGroups(compact, groupTitled)

	case "community":
		group(singleTitle("社区"), compact,
			row{stack: true, title: tr("社区地址"), note: tr("留空使用官方市场"), control: func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					textInput(&a.set.CommunityURL, "https://scriptboard.pages.dev", func() {
						a.comm.loaded = false
						a.saveSettings()
					}).
						Keyboard(ui.KeyboardURL).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false).
						ReturnKey(ui.ReturnDone).
						Style(s.Width(inputW))
					if a.set.CommunityURL != "" {
						btn(tr("恢复默认")).OnClick(func() {
							a.set.CommunityURL = ""
							a.comm.loaded = false
							a.saveSettings()
						})
					}
				})
			}},
			row{title: tr("默认发布署名"), note: tr("免登录发布时显示（可选）"), control: func() {
				textInput(&a.set.Username, tr("匿名开发者"), func() {
					a.persistSettings()
				}).
					ReturnKey(ui.ReturnDone).
					Style(s.Width(inputW))
			}},
		)

	case "about":
		crashLogPath := "crash.log"
		if logDir, err := mygo.App.Path(mygo.PathLogs); err == nil && logDir != "" {
			crashLogPath = filepath.Join(logDir, "crash.log")
		}
		card().Style(s.Padding(12, 14)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				badgeR := float32(10)
				badgeBG, badgeBorder, badgeInk := p.sidebar, p.hairline, p.text
				if isMac() {
					badgeR = 0
					badgeBG, badgeBorder, badgeInk = macFace, macBlack, macBlack
				}
				ui.Box().Style(
					s.Width(40), s.Height(40), s.Radius(badgeR),
					s.Background(badgeBG), s.BorderWidth(1), s.BorderColor(badgeBorder),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					brandMark(22, badgeInk)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(appName()).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text), s.NoWrap(true))
					ui.Text(versionString()).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.FontFeatures("tnum"))
				})
			})
		})
		a.updateGroup(compact)
		dataPath := a.store.Path()
		pluginPath := plugins.PluginDir(a.dataDir)
		aboutRows := []row{
			{title: tr("数据文件"), note: dataPath, control: func() {
				copyPathBtn("copy-data-path", dataPath, tr("已复制路径"))
			}},
			{title: tr("插件目录"), note: pluginPath, control: func() {
				copyPathBtn("copy-plugin-path", pluginPath, tr("已复制路径"))
			}},
			{title: tr("崩溃日志"), note: crashLogPath, control: func() {
				copyPathBtn("copy-crash-path", crashLogPath, tr("已复制崩溃日志路径"))
			}},
		}
		if a.pluginNote != "" {
			aboutRows = append(aboutRows, row{title: tr("有插件没能加载"), note: a.pluginNote})
		}
		if !isMobile() {
			aboutRows = append(aboutRows, row{title: tr("退出"), note: tr("关闭窗口后应用将在后台继续运行"), control: func() {
				btn(tr("退出应用")).OnClick(func() {
					quitApp()
				})
			}})
		}
		group(singleTitle("关于"), compact, aboutRows...)
	}
}
