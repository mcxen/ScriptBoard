package main

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
)

func (a *app) openWelcomeGuide() {
	a.welcomeStep = 0
	if a.welcomeSelected == nil {
		a.welcomeSelected = map[string]bool{}
	}
	a.router.Replace("/welcome")
	if !a.set.Offline && len(a.comm.items) == 0 && !a.comm.loading {
		a.refreshCommunity()
	}
	a.bump()
	if a.win != nil {
		a.win.Show()
		a.win.Update(func() {})
	}
}

func (a *app) completeOnboarding(installSelected bool) {
	a.set.Onboarded = true
	a.persistSettings()
	if installSelected && len(a.welcomeSelected) > 0 && !a.set.Offline {
		var picked []community.Widget
		for _, w := range a.comm.items {
			if a.welcomeSelected[w.ID] {
				picked = append(picked, w)
			}
		}
		a.welcomeSelected = map[string]bool{}
		a.router.Replace("/")
		a.bump()
		for _, w := range picked {
			a.installCommunityWidget(w)
		}
		return
	}
	a.welcomeSelected = map[string]bool{}
	a.router.Replace("/")
	a.bump()
}

func (a *app) applyAccentChoice(key string) {
	resolved := normalizeAccentColor(key)
	a.set.AccentColor = resolved
	setAccentColor(resolved)
	a.saveSettings()
	a.syncAppearance()
	a.bump()
}

// accentColorRow renders compact Paper & Ink accent swatches for both Settings
// and the first-run onboarding flow.
func (a *app) accentColorRow(cards bool) {
	p := pal()
	cur := curAccentColor()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
		for _, ap := range accentPresets {
			ap := ap
			selected := cur == ap.key
			swatch := ap.light
			checkFG := ap.lightFG
			if p.dark {
				swatch = ap.dark
				checkFG = ap.darkFG
			}
			key := "accent-choice-" + ap.key
			if ap.key == "" {
				key = "accent-choice-prussian"
			}
			if !cards {
				r := float32(12)
				border := swatch.Alpha(0.3)
				bw := float32(1)
				if isMac() {
					r = 0
					border = macBlack
				}
				if selected {
					border = p.text
					bw = 2
				}
				b := ui.ButtonBase().Key(key).Style(
					s.Width(24), s.Height(24), s.Radius(r),
					s.Background(swatch), s.BorderWidth(bw), s.BorderColor(border),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				).Tooltip(tr(ap.label)).Label(tr(ap.label)).OnClick(func() {
					a.applyAccentChoice(ap.key)
				})
				if selected {
					b.Children(func() {
						ui.Icon(icon("check")).Style(s.FontSize(12), s.TextColor(checkFG))
					})
				}
				continue
			}
			if isMac() {
				b := macBevel(ui.ButtonBase().Key(key).Style(
					s.Height(26), s.Padding(0, 10), s.Gap(6), s.Radius(0),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if selected {
							return macAccent
						}
						return macFace
					}()),
				).Label(tr(ap.label)), selected).OnClick(func() {
					a.applyAccentChoice(ap.key)
				})
				b.Children(func() {
					ui.Box().Style(s.Width(10), s.Height(10), s.Background(swatch), s.BorderWidth(1), s.BorderColor(macBlack))
					fg := macBlack
					if selected {
						fg = macWhite
					}
					ui.Text(tr(ap.label)).Style(s.FontSize(fsCaption), s.TextColor(fg), s.NoWrap(true))
				})
				continue
			}

			padV, padH := float32(9), float32(13)
			bg, border := p.card, p.border
			bw := float32(1)
			fg := p.text
			if selected {
				bg = swatch.Alpha(0.11)
				border = swatch
				bw = 1.5
			}
			ui.ButtonBase().Key(key).Style(
				s.Padding(padV, padH), s.Radius(radControl), s.Gap(7),
				s.Background(bg), s.BorderWidth(bw), s.BorderColor(border),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(p.hover)),
			).Label(tr(ap.label)).OnClick(func() {
				a.applyAccentChoice(ap.key)
			}).Children(func() {
				ui.Box().Style(
					s.Width(12), s.Height(12), s.Radius(6),
					s.Background(swatch), s.NoShrink(true),
				)
				ui.Text(tr(ap.label)).Style(
					s.FontSize(fsSmall),
					s.FontWeight(func() int {
						if selected {
							return 600
						}
						return 500
					}()),
					s.TextColor(fg),
					s.NoWrap(true),
				)
			})
		}
		if !cards {
			ui.Text(tr(accentPresetFor(cur).label)).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.NoWrap(true))
		}
	})
}

func (a *app) curatedWelcomeWidgets() []community.Widget {
	if len(a.comm.items) == 0 {
		return nil
	}
	installed := a.installedCommunityMap()
	var list []community.Widget
	for _, w := range a.comm.items {
		if !communityIndexSpec(w).SupportsOS(caps.OS()) {
			continue
		}
		if _, ok := installed[w.ID]; ok {
			continue
		}
		list = append(list, w)
	}
	if len(list) == 0 {
		for _, w := range a.comm.items {
			if communityIndexSpec(w).SupportsOS(caps.OS()) {
				list = append(list, w)
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		si := isCommunitySBA(list[i])
		sj := isCommunitySBA(list[j])
		if si != sj {
			return si
		}
		return list[i].Name < list[j].Name
	})
	if len(list) > 6 {
		list = list[:6]
	}
	return list
}

func isCommunitySBA(w community.Widget) bool {
	return w.SBAListing != nil || strings.HasSuffix(strings.ToLower(w.File), ".sba")
}

func (a *app) welcomePage(compact bool) {
	if a.welcomeStep < 0 {
		a.welcomeStep = 0
	}
	if a.welcomeStep > 2 {
		a.welcomeStep = 2
	}
	if a.welcomeSelected == nil {
		a.welcomeSelected = map[string]bool{}
	}
	p := pal()
	pad := float32(28)
	if compact {
		pad = 16
	}
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(pad), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(20)).Children(func() {
				// Top hero: Monochrome Bento emblem + title + 3-step indicator.
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
						badgeR := float32(10)
						badgeBG, badgeBorder, badgeInk := p.card, p.border, p.accent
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
						ui.Column().Style(s.Gap(2)).Children(func() {
							ui.Text(tr("欢迎使用 ScriptBoard")).Style(s.FontSize(fsSubtitle), s.FontWeight(650), s.TextColor(p.text))
							ui.Text(tr("花 30 秒定制配色、组件与外观，立刻开始。")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
						})
					})
					btn(tr("跳过引导")).Key("welcome-skip-all").OnClick(func() {
						a.completeOnboarding(false)
					})
				})

				// Step rail.
				stepTitles := []string{tr("1. 主题配色"), tr("2. 社区组件"), tr("3. 界面外观")}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
					for idx, title := range stepTitles {
						idx, title := idx, title
						active := a.welcomeStep == idx
						bg, border, fg := p.card, p.hairline, p.muted
						if active {
							bg, border, fg = p.accentSoft, p.accent.Alpha(0.45), p.accent
						} else if idx < a.welcomeStep {
							fg = p.text
						}
						if isMac() {
							bg, border, fg = macFace, macBlack, macBlack
							if active {
								bg, fg = macAccent, macWhite
							}
						}
						ui.ButtonBase().Key(fmt.Sprintf("welcome-step-tab-%d", idx)).Style(
							s.Grow(1), s.Height(30), s.Padding(0, 10), s.Radius(radControl),
							s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
							s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						).Label(title).OnClick(func() {
							a.welcomeStep = idx
							if idx == 1 && !a.set.Offline && len(a.comm.items) == 0 && !a.comm.loading {
								a.refreshCommunity()
							}
							a.bump()
						}).Children(func() {
							ui.Text(title).Style(
								s.FontSize(fsCaption),
								s.FontWeight(func() int {
									if active {
										return 600
									}
									return 500
								}()),
								s.TextColor(fg),
								s.NoWrap(true),
							)
						})
					}
				})

				// Step body inside a clean skinCard.
				skinCard().Style(s.Width(s.Fill), s.Padding(22), s.Gap(18)).Children(func() {
					switch a.welcomeStep {
					case 0:
						a.welcomeStepAccent(p)
					case 1:
						a.welcomeStepCommunity(p, compact)
					case 2:
						a.welcomeStepAppearance(p)
					}
				})
			})
		})
	})
}

func (a *app) welcomeStepAccent(p palette) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(tr("选择你喜欢的主题强调色")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
		ui.Text(tr("主按钮、选中状态与品牌标记将随强调色实时变化，之后随时可在设置中调整。")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
	})

	a.accentColorRow(true)

	// Live miniature preview strip.
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(14, 16), s.Radius(radControl),
		s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(10),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				brandMark(16, p.accent)
				ui.Text(tr("实时预览")).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text))
			})
			chip(tr("Paper & Ink"), p.accent, p.accentSoft)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Text(tr("强调色仅作用于重点操作与焦点状态，保持画面克制耐看。")).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Grow(1), s.MinWidth(0))
			primaryBtn(tr("主按钮示例"))
		})
	})

	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
		primaryBtn(tr("下一步：精选组件")).Key("welcome-next-1").OnClick(func() {
			a.welcomeStep = 1
			if !a.set.Offline && len(a.comm.items) == 0 && !a.comm.loading {
				a.refreshCommunity()
			}
			a.bump()
		})
	})
}

func (a *app) welcomeStepCommunity(p palette, compact bool) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(tr("挑选精选社区组件")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
			ui.Text(tr("从开放市场快速装好常用组件；如果当前网络不畅或暂不安装，可直接跳过。")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
		})
		if !a.set.Offline && !a.comm.loading {
			btn(tr("刷新")).Key("welcome-comm-refresh").OnClick(func() {
				a.refreshCommunity()
			})
		}
	})

	curated := a.curatedWelcomeWidgets()
	selectedCount := 0
	for _, w := range curated {
		if a.welcomeSelected[w.ID] {
			selectedCount++
		}
	}

	switch {
	case a.comm.loading && len(curated) == 0:
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(24, 16), s.Radius(radControl),
			s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(10),
		).Children(func() {
			brandLoader(28, p.accent)
			ui.Text(tr("正在连接社区市场…")).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text))
			ui.Text(tr("无需等待加载完成，你可以随时点击下方「跳过此步」。")).Style(s.FontSize(fsCaption), s.TextColor(p.muted))
		})
	case len(curated) == 0:
		msg := tr("当前无法连接社区市场，你仍可先完成界面配置，稍后再去社区市场逛逛。")
		if a.set.Offline {
			msg = tr("当前处于离线模式，已为你准备好跳过社区下载并继续。")
		} else if a.comm.err != "" {
			msg = tr("社区加载未完成，可能是网络不畅：") + a.comm.err
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(18, 16), s.Radius(radControl),
			s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(10),
		).Children(func() {
			ui.Text(msg).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			if !a.set.Offline {
				ui.Row().Style(s.Gap(8)).Children(func() {
					btn(tr("重试加载")).Key("welcome-comm-retry").OnClick(func() {
						a.refreshCommunity()
					})
				})
			}
		})
	default:
		cols := 2
		if compact {
			cols = 1
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for i := 0; i < len(curated); i += cols {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Stretch)).Children(func() {
					for j := 0; j < cols; j++ {
						if i+j >= len(curated) {
							ui.Box().Style(s.Grow(1), s.MinWidth(0))
							continue
						}
						w := curated[i+j]
						picked := a.welcomeSelected[w.ID]
						bg, border := p.card, p.border
						bw := float32(1)
						if picked {
							bg, border, bw = p.accentSoft, p.accent, 1.5
						}
						ui.ButtonBase().Key("welcome-pick-"+w.ID).Style(
							s.Grow(1), s.MinWidth(0), s.Padding(10, 12), s.Radius(radControl),
							s.Background(bg), s.BorderWidth(bw), s.BorderColor(border),
							s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
						).Label(w.Name).OnClick(func() {
							a.welcomeSelected[w.ID] = !a.welcomeSelected[w.ID]
							a.bump()
						}).Children(func() {
							ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
								icName := firstNonEmpty(w.Icon, defaultIcon)
								widgetIcon(icName, 16, p.accent)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
										ui.Text(w.Name).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
										if isCommunitySBA(w) {
											chip("SBA", p.muted, p.chip)
										}
									})
									if w.Description != "" {
										ui.Text(w.Description).Style(s.FontSize(fsCaption), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
									}
								})
							})
							checkBox := ui.Box().Style(
								s.Width(16), s.Height(16), s.Radius(4), s.NoShrink(true),
								s.Align(s.Center), s.Justify(s.Center),
								s.BorderWidth(1),
								s.BorderColor(func() s.Color {
									if picked {
										return p.accent
									}
									return p.border
								}()),
								s.Background(func() s.Color {
									if picked {
										return p.accent
									}
									return p.card
								}()),
							)
							if picked {
								checkBox.Children(func() {
									ui.Icon(icon("check")).Style(s.FontSize(11), s.TextColor(activeTokens().PrimaryFG))
								})
							}
						})
					}
				})
			}
		})
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
		btn(tr("上一步")).Key("welcome-back-0").OnClick(func() {
			a.welcomeStep = 0
			a.bump()
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			btn(tr("跳过此步")).Key("welcome-skip-step").OnClick(func() {
				a.welcomeSelected = map[string]bool{}
				a.welcomeStep = 2
				a.bump()
			})
			nextLabel := tr("下一步：界面外观")
			if selectedCount > 0 {
				nextLabel = fmt.Sprintf(tr("已选 %d 个 · 下一步"), selectedCount)
			}
			primaryBtn(nextLabel).Key("welcome-next-2").OnClick(func() {
				a.welcomeStep = 2
				a.bump()
			})
		})
	})
}

func (a *app) welcomeStepAppearance(p palette) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(tr("配置界面外观与风格")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
		ui.Text(tr("自由切换明暗模式与界面风格，点击立即看到效果。")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(tr("界面风格")).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text))
				ui.Text(tr("Paper & Ink 默认风格或经典 Mac OS 9 风格")).Style(s.FontSize(fsCaption), s.TextColor(p.muted))
			})
			choose(&a.skinIdx, func() {
				a.set.Skin = skinNames[a.skinIdx]
				setSkin(a.set.Skin)
				a.saveSettings()
				a.syncAppearance()
			}, tr("默认"), "Mac OS 9")
		})

		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(tr("深浅模式")).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text))
				ui.Text(tr("跟随系统，或固定为浅色或深色")).Style(s.FontSize(fsCaption), s.TextColor(p.muted))
			})
			choose(&a.themeIdx, func() {
				a.set.ThemeMode = themeModes[a.themeIdx]
				setThemeMode(a.set.ThemeMode)
				a.saveSettings()
				a.syncAppearance()
			}, tr("跟随系统"), tr("浅色"), tr("深色"))
		})
	})

	selectedCount := 0
	for _, ok := range a.welcomeSelected {
		if ok {
			selectedCount++
		}
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
		btn(tr("上一步")).Key("welcome-back-1").OnClick(func() {
			a.welcomeStep = 1
			a.bump()
		})
		finishLabel := tr("完成并进入首页")
		if selectedCount > 0 {
			finishLabel = fmt.Sprintf(tr("安装 %d 个组件并进入首页"), selectedCount)
		}
		primaryBtn(finishLabel).Key("welcome-finish").OnClick(func() {
			a.completeOnboarding(true)
		})
	})
}
