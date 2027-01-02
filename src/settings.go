package main

import (
	"fmt"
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
	{key: "data", icon: "file-spreadsheet", label: "数据"},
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
					a.settingsTabContent(tab, paneCompact)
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
			a.settingsTabContent(tab, true)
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
func (a *app) settingsTabContent(tab settingsTabItem, compact bool) {
	c := ui.Current()
	inputW := float32(260)
	if compact {
		inputW = 180
	}

	// Default skin shows a crisp tab heading once at the top of the right pane
	// so single-group tabs do not repeat the label directly underneath it.
	// Mac OS 9 keeps its classic category bar on every group.
	groupTitled := isMac()
	if !isMac() {
		ui.Text(tr(tab.label)).Style(s.FontSize(18), s.FontWeight(650), s.LetterSpacing(-0.3), s.Padding(0, 4))
	}
	singleTitle := func(name string) string {
		if groupTitled {
			return tr(name)
		}
		return ""
	}

	switch tab.key {
	case "appearance":
		appearRows := []row{
			{stack: true, title: tr("风格"), note: tr("切换后所有页面立即换成所选的风格。"), control: func() {
				choose(&a.skinIdx, func() {
					a.set.Skin = skinNames[a.skinIdx]
					setSkin(a.set.Skin)
					a.saveSettings()
					a.syncAppearance()
				}, tr("默认"), "Mac OS 9")
			}},
			{stack: true, title: tr("明暗"), note: tr("跟随系统，或固定为浅色或深色。"), control: func() {
				choose(&a.themeIdx, func() {
					a.set.ThemeMode = themeModes[a.themeIdx]
					setThemeMode(a.set.ThemeMode)
					a.saveSettings()
					a.syncAppearance()
				}, tr("跟随系统"), tr("浅色"), tr("深色"))
			}},
			{stack: true, title: tr("强调色"), note: tr("设置默认风格下的品牌强调色与主按钮色调。"), control: func() {
				a.accentColorRow(false)
			}},
			{stack: true, title: tr("语言"), control: func() {
				pick := choose
				if compact {
					pick = dropdown
				}
				pick(&a.langIdx, func() {
					a.applyLangChoice([]string{"", langZH, langEN, langJA, langRU}[a.langIdx])
				}, tr("自动"), "中文", "English", "日本語", "Русский")
			}},
			{stack: true, title: tr("内容宽度"), note: tr("自动：首页和详情页铺满窗口，设置等文字页保持易读的宽度；也可以固定为舒适、宽，或始终铺满。"), control: func() {
				idx := widthIndex(a.set.ContentWidth)
				choose(&idx, func() {
					a.set.ContentWidth = widthModes[idx]
					a.persistSettings()
				}, tr("自动"), tr("舒适"), tr("宽"), tr("铺满"))
			}},
			{title: tr("引导设置"), note: tr("重新体验主题配色、精选组件与外观配置向导。"), control: func() {
				btn(tr("打开欢迎引导")).Key("settings-open-welcome").OnClick(func() {
					a.openWelcomeGuide()
				})
			}},
		}
		if !isMobile() {
			appearRows = append(appearRows, row{title: tr("桌面悬浮条"), note: tr("在桌面置顶显示精简胶囊条，实时展示已开启的菜单栏组件（Windows / Linux 默认开启，macOS 也可启用）"), control: func() {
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
		group(singleTitle("外观"), compact, appearRows...)

	case "data":
		cb := a.cacheStats()
		group(singleTitle("数据"), compact,
			row{title: tr("离线模式"), note: tr("不请求网络，用缓存的数据，没有缓存就显示示例"), swOn: &a.set.Offline, swChange: func() {
				a.saveSettings()
			}},
			row{title: tr("本地缓存"), note: fmt.Sprintf(tr("本机缓存总占用 %s；支持自动清理过期与超限文件"), formatBytes(cb.totalBytes)), control: func() {
				btn(tr("全部清除")).OnClick(func() {
					if err := a.clearCache(); err != nil {
						a.status = err.Error()
						c.Toast(a.status)
					} else {
						a.status = tr("已清除")
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}},
			row{title: tr("脚本与结果缓存"), note: fmt.Sprintf(tr("接口响应、历史与卡片快照（上限 64 MB），当前占用 %s"), formatBytes(cb.scriptBytes)), control: func() {
				btn(tr("清除")).OnClick(func() {
					if err := a.clearScriptCache(); err != nil {
						c.Toast(err.Error())
					} else {
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}},
			row{title: tr("社区市场缓存"), note: fmt.Sprintf(tr("组件源码与明暗缩略图（30 天 / 32 MB 自动清理），当前占用 %s"), formatBytes(cb.communityBytes)), control: func() {
				btn(tr("清除")).OnClick(func() {
					if err := a.clearCommunityCache(); err != nil {
						c.Toast(err.Error())
					} else {
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}},
			row{title: tr("媒体与图片缓存"), note: fmt.Sprintf(tr(".bar 图片与鉴权视频缓存（7 天 / 24h 自动清理），当前占用 %s"), formatBytes(cb.mediaBytes)), control: func() {
				btn(tr("清除")).OnClick(func() {
					if err := a.clearMediaCache(); err != nil {
						c.Toast(err.Error())
					} else {
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}},
			row{title: tr("数据源历史"), note: fmt.Sprintf(tr("curl / tcp / 命令采样记录（自动保留近 35 天），当前占用 %s"), formatBytes(cb.feedBytes)), control: func() {
				btn(tr("清除")).OnClick(func() {
					if err := a.clearFeedHistory(); err != nil {
						c.Toast(err.Error())
					} else {
						c.Toast(tr("已清除"))
					}
					a.bump()
				})
			}},
		)

	case "feeds":
		group(singleTitle("数据源"), compact,
			row{title: tr("允许 exec 协议"), note: tr("数据源可以运行本机程序取数（exec:）。只在你信任的数据源上开启"), swOn: &a.set.AllowExec, swChange: func() {
				a.saveSettings()
			}},
			row{title: tr("curl 数据源"), note: tr("每隔一段时间请求接口，存下数字，画按小时或按天的曲线") + "（" + tr("支持的协议：") + strings.Join(feed.Schemes(), " ") + "）", control: func() {
				btn(tr("管理")).OnClick(func() {
					a.openFeeds()
				})
			}},
			row{title: tr("命令任务"), note: tr("配置 macOS / Linux Shell 或 PSH 命令，提取字段并支持手动或定时运行"), control: func() {
				btn(tr("管理")).OnClick(func() {
					a.openCommands()
				})
			}},
			row{title: tr("凭据管理"), note: tr("统一管理登录态、Cookie 与 Token，使用系统钥匙串加密并支持 401/403 自动登录刷新"), control: func() {
				btn(tr("管理")).OnClick(func() {
					a.openCredentials()
				})
			}},
		)

	case "fabric":
		a.fabricGroups(compact, groupTitled)

	case "mcp":
		a.mcpGroups(compact, groupTitled)

	case "community":
		group(singleTitle("社区"), compact,
			row{title: tr("社区地址"), note: tr("留空默认连接官方开放 GitHub 市场；也可填写自建网关或 GitHub 仓库地址"), control: func() {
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
			row{title: tr("默认发布署名"), note: tr("免登录发布组件时默认显示的作者昵称（可选）"), control: func() {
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
		p := pal()
		brandCard := card().Style(s.Padding(14, 16)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				badgeR := float32(10)
				badgeBG, badgeBorder, badgeInk := p.sidebar, p.hairline, p.text
				if isMac() {
					badgeR = 0
					badgeBG, badgeBorder, badgeInk = macFace, macBlack, macBlack
				}
				ui.Box().Style(
					s.Width(42), s.Height(42), s.Radius(badgeR),
					s.Background(badgeBG), s.BorderWidth(1), s.BorderColor(badgeBorder),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					brandMark(24, badgeInk)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(appName()).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text), s.NoWrap(true))
					ui.Text(versionString()).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.FontFeatures("tnum"))
				})
			})
		})
		_ = brandCard
		aboutRows := []row{
			{title: tr("数据文件"), note: a.store.Path()},
			{title: tr("插件目录"), note: plugins.PluginDir(a.dataDir)},
			{title: tr("崩溃日志"), note: crashLogPath, control: func() {
				btn(tr("复制路径")).OnClick(func() {
					copyText(crashLogPath)
					c.Toast(tr("已复制崩溃日志路径"))
				})
			}},
		}
		if a.pluginNote != "" {
			aboutRows = append(aboutRows, row{title: tr("有插件没能加载"), note: a.pluginNote})
		}
		if !isMobile() {
			aboutRows = append(aboutRows, row{title: tr("退出"), note: tr("关闭窗口只是最小化，应用继续在后台运行；从这里、菜单栏的「退出」或快捷键才会真的退出。"), control: func() {
				btn(tr("退出应用")).OnClick(func() {
					quitApp()
				})
			}})
		}
		group(singleTitle("关于"), compact, aboutRows...)
		a.updateGroup(compact)
	}
}
