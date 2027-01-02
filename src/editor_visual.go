package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/iconcat"
	"scriptboard/src/internal/kubai"
)

// visualEditor holds UI state for the script visual configuration editor.
type visualEditor struct {
	formRev       uint64
	sourceSig     string
	cfg           *visualConfig
	tab           int // 0 内容, 1 样式, 2 更多 (for visual components)
	layoutOpen    bool
	advOpen       bool
	filter        string // quick filter for the editor's left script list
	previewSize   int    // 0 中卡, 1 大卡
	iconOpen      bool
	iconOpenSig   *ui.Signal[bool]
	iconCat       int
	iconLibrary   int
	iconQuery     string
	lucideQuery   string
	tplOpen       bool
	metaDesc      string
	metaIcon      string
	metaMenubar   bool
	metaPlat      int // 0 all, 1 desktop, 2 mobile
	layoutTitle   int // 0 hide, 1 show
	layoutSummary int // 0 top, 1 hide
	layoutActions int // 0 hover, 1 always
	layoutLegend  int // 0 show, 1 hide
	layoutStats   int // 0 bottom, 1 hide
}

// syncVisualFromDraft keeps a.visual aligned with a.draft.Source whenever the
// user switches scripts or edits the raw source tab.
func (a *app) syncVisualFromDraft() {
	if a.visual.sourceSig == a.draft.Source {
		return
	}
	a.visual.sourceSig = a.draft.Source
	if cfg, ok := parseVisualConfig(a.draft.Source); ok {
		a.visual.cfg = cfg
		a.syncLayoutIndices(cfg.Layout)
		a.visual.metaIcon = cfg.Icon
		a.visual.metaDesc = cfg.Description
		a.visual.metaMenubar = cfg.Menubar
		switch cfg.Platform {
		case "desktop":
			a.visual.metaPlat = 1
		case "mobile":
			a.visual.metaPlat = 2
		default:
			a.visual.metaPlat = 0
		}
		return
	}
	a.visual.cfg = nil
	meta, err := a.metaOf(a.draft)
	if err == nil {
		a.visual.metaIcon = meta.Icon
		a.visual.metaDesc = meta.Description
		a.visual.metaMenubar = meta.Menubar
		a.visual.metaPlat = 0
		if len(meta.Platforms) == 1 && meta.Platforms[0] == "desktop" {
			a.visual.metaPlat = 1
		} else if len(meta.Platforms) == 1 && meta.Platforms[0] == "mobile" {
			a.visual.metaPlat = 2
		}
	}
	a.syncLayoutIndices(parseLayoutFromSource(a.draft.Source))
}

func (a *app) syncLayoutIndices(l engine.Layout) {
	a.visual.layoutTitle = boolIdx(l.Title == "show")
	a.visual.layoutSummary = boolIdx(l.Summary == "hide")
	a.visual.layoutActions = boolIdx(l.Actions == "always")
	a.visual.layoutLegend = boolIdx(l.Legend == "hide")
	a.visual.layoutStats = boolIdx(l.Stats == "hide")
}

func boolIdx(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (a *app) currentVisualLayout() engine.Layout {
	l := engine.Layout{
		Title:   "hide",
		Summary: "top",
		Actions: "hover",
		Legend:  "show",
		Stats:   "bottom",
	}
	if a.visual.layoutTitle == 1 {
		l.Title = "show"
	}
	if a.visual.layoutSummary == 1 {
		l.Summary = "hide"
	}
	if a.visual.layoutActions == 1 {
		l.Actions = "always"
	}
	if a.visual.layoutLegend == 1 {
		l.Legend = "hide"
	}
	if a.visual.layoutStats == 1 {
		l.Stats = "hide"
	}
	return l
}

// Rebuild form controls only for structural changes, e.g. a new row,
// style or template. Keystrokes invalidate the live preview without
// replacing the focused input or cancelling an IME composition.
func (a *app) refreshVisualForm() {
	a.visual.formRev++
	a.bump()
}

// applyVisualConfig writes a.visual.cfg back to a.draft.Source and refreshes preview.
func (a *app) applyVisualConfig() {
	if a.visual.cfg == nil {
		return
	}
	cfg := *a.visual.cfg
	cfg.Layout = a.currentVisualLayout()
	if strings.TrimSpace(cfg.Name) != "" {
		a.draft.Name = cfg.Name
	} else {
		cfg.Name = a.draft.Name
	}
	src := renderVisualScript(cfg)
	a.draft.Source = src
	a.visual.sourceSig = src
	*a.visual.cfg = cfg
	a.visual.metaMenubar = cfg.Menubar
	a.invalidate(draftKey)
}

// applyTemplate replaces a.draft.Source with a visual component template.
func (a *app) applyTemplate(key string) {
	cfg := a.defaultVisualConfig(key)
	a.visual.cfg = &cfg
	a.visual.tplOpen = false
	a.visual.metaIcon = cfg.Icon
	a.visual.metaDesc = cfg.Description
	a.visual.metaMenubar = cfg.Menubar
	a.visual.metaPlat = 0
	a.syncLayoutIndices(cfg.Layout)
	a.draft.Name = cfg.Name
	a.applyVisualConfig()
	a.status = tr("未保存")
	a.refreshVisualForm()
}

// visualScriptEditor draws the visual configuration & visual editing form for
// the currently selected script.
func (a *app) visualScriptEditor(compact bool) {
	a.syncVisualFromDraft()
	p := pal()
	ro := isPluginScript(a.draft.ID)
	if ro {
		notice(tr("本地插件在插件文件夹里修改，此处仅供查看"), alertInfo)
	}

	if a.visual.cfg != nil && !ro {
		a.visualComponentEditor(compact)
		return
	}

	// A template replaces this source only after an explicit selection.
	if !ro && a.visual.tplOpen {
		ui.Column().Style(s.Gap(8), s.Padding(10, 0)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				label(tr("选择组件模板快速开始"))
				ui.Spacer()
				btn(tr("收起模板")).OnClick(func() {
					a.visual.tplOpen = false
					a.refreshVisualForm()
				})
			})
			a.visualTemplateGrid(compact)
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
	}

	a.visualBasicFields(ro)

	if !ro {
		a.visualLayoutControls(false)
		a.visualCodeAdvancedSection()
	}
}

func visualHasCustomStyle(typ string) bool {
	switch typ {
	case "checklist", "kv", "countdown", "bento":
		return false
	default:
		return true
	}
}

// visualComponentEditor renders the 3-tab editor (内容 / 样式 / 更多) for a
// declarative @visual-config component.
func (a *app) visualComponentEditor(compact bool) {
	p := pal()
	cfg := a.visual.cfg

	if a.visual.tab < 0 || a.visual.tab > 2 {
		a.visual.tab = 0
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		paperSegmented(&a.visual.tab, a.bump, tr("内容"), tr("样式"), tr("更多"))
		ui.Spacer()
		targets := visualSwapTargets(cfg.Type)
		if len(targets) == 0 {
			chip(templateLabel(cfg.Type), p.accent, p.accentSoft)
			return
		}
		open := ui.NewSignal(false)
		trigger := paperToolbarIconBtn("visual-type", "chevron-down", templateLabel(cfg.Type), tr("原地转换")).Label(tr("原地转换"))
		trigger.OnClick(func() { open.Set(!open.Peek()) })
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			paperPopoverPanel(p, panel, 210).Children(func() {
				for _, target := range targets {
					paperMenuRow("arrow-right", nil, tr("转为 ")+templateLabel(target), false, false).Key("vswap:" + target).OnClick(func() {
						open.Set(false)
						a.swapVisualType(target)
						a.refreshVisualForm()
					})
				}
			})
		})
	})

	switch a.visual.tab {
	case 0:
		a.visualBasicFields(false)
		// Only show Big/Sub inputs for components that actually display them
		// (clock, countdown, and bento draw their own hero display).
		if cfg.Type != "clock" && cfg.Type != "countdown" && cfg.Type != "bento" {
			ui.Row().Style(s.Gap(10), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(140)).Children(func() {
					field(tr("主数值（可选）"), "", func() {
						textInput(&cfg.Big, tr("例如 78%"), a.applyVisualConfig).Label(tr("主数值")).Key("visual-big")
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(140)).Children(func() {
					field(tr("摘要文字（可选）"), "", func() {
						textInput(&cfg.Sub, tr("例如 本周目标"), a.applyVisualConfig).Label(tr("摘要文字")).Key("visual-sub")
					})
				})
			})
		}
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
		a.visualComponentContent(compact)
	case 1:
		hasStyle := visualHasCustomStyle(cfg.Type)
		if hasStyle {
			a.visualComponentStyle(compact)
		}
		a.visualLayoutControls(!hasStyle)
	case 2:
		a.visualPlatformAndMenubar()
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				label(tr("更换为其他模板"))
				ui.Spacer()
				toggle := tr("选择模板")
				if a.visual.tplOpen {
					toggle = tr("收起模板")
				}
				btn(toggle).OnClick(func() {
					a.visual.tplOpen = !a.visual.tplOpen
					a.refreshVisualForm()
				})
			})
			if a.visual.tplOpen {
				a.visualTemplateGrid(compact)
			}
		})
	}
}

func (a *app) visualTemplateGrid(compact bool) {
	current := ""
	if a.visual.cfg != nil {
		current = a.visual.cfg.Type
	}
	cardTemplates(compact, current, func(key string) {
		a.requestApplyTemplate(key)
	})
}

func (a *app) ensureIconOpenSig() *ui.Signal[bool] {
	if a.visual.iconOpenSig == nil {
		a.visual.iconOpenSig = ui.NewSignal(a.visual.iconOpen)
	}
	return a.visual.iconOpenSig
}

func (a *app) setIconOpen(open bool) {
	a.visual.iconOpen = open
	a.ensureIconOpenSig().Set(open)
}

func (a *app) visualBasicFields(ro bool) {
	p := pal()
	ui.Row().Style(s.Align(s.Start), s.Gap(12), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(180)).Children(func() {
			field(tr("名称"), "", func() {
				textInput(&a.draft.Name, tr("脚本名称"), func() {
					if !ro && a.visual.cfg != nil {
						a.visual.cfg.Name = a.draft.Name
						a.applyVisualConfig()
					}
				})
			})
		})
		curIcon := a.visual.metaIcon
		if curIcon == "" {
			curIcon = "layout-grid"
		}
		ui.Column().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
			label(tr("图标"))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Height(32)).Children(func() {
				iconBadge(curIcon, p.accent, 30)
				if !ro {
					openSig := a.ensureIconOpenSig()
					openSig.Set(a.visual.iconOpen)
					trigger := btn(tr("更换图标")).Key("visual-icon-btn")
					trigger.OnClick(func() {
						a.setIconOpen(!openSig.Peek())
					})
					ui.PopoverBase(trigger, openSig, func(panel ui.Element) {
						paperPopoverPanel(p, panel, 320).Style(s.MaxWidth(360), s.Padding(12), s.Gap(10)).Children(func() {
							a.iconPickerPanel()
						})
					})
				}
			})
		})
	})
}

func (a *app) visualPlatformAndMenubar() {
	p := pal()
	ui.Row().Style(s.Align(s.Start), s.Gap(16), s.Wrap(true)).Children(func() {
		field(tr("适用平台"), "", func() {
			choose(&a.visual.metaPlat, func() {
				a.applyPlatformChange()
				a.refreshVisualForm()
			}, tr("全部设备"), tr("仅电脑"), tr("仅手机"))
		})
		field(tr("允许放进菜单栏"), "", func() {
			ui.Row().Style(s.Align(s.Center), s.Height(28)).Children(func() {
				toggle(&a.visual.metaMenubar, func() {
					a.applyMenubarChange()
					a.refreshVisualForm()
				})
			})
		})
	})
	if a.visual.cfg == nil {
		hint(tr("此处仅控制菜单栏能力声明；实际是否显示请在「配置 → 显示位置」开关。"))
	}
	if cfg := a.visual.cfg; cfg != nil && cfg.Menubar {
		if cfg.MenuBarCfg == nil {
			cfg.MenuBarCfg = &engine.MenuBar{}
		}
		mb := cfg.MenuBarCfg
		clickModes := []string{"menu", "open"}
		clickIdx := indexOf(clickModes, mb.Click, 0)
		applyMB := func() {
			a.applyVisualConfig()
			a.refreshVisualForm()
		}
		ui.Column().Style(s.Gap(8), s.Padding(10, 12), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			label(tr("菜单栏显示配置"))
			ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Start)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(140)).Children(func() {
					field(tr("菜单栏短标题"), "", func() {
						textInput(&mb.Title, tr("最多 12 字"), a.applyVisualConfig)
					})
				})
				field(tr("点击菜单栏图标"), "", func() {
					choose(&clickIdx, func() {
						mb.Click = clickModes[clickIdx]
						applyMB()
					}, tr("展开菜单"), tr("打开详情"))
				})
				field(tr("等宽数字"), "", func() {
					ui.Row().Style(s.Align(s.Center), s.Height(28)).Children(func() {
						toggle(&mb.Mono, applyMB)
					})
				})
			})
		})
	}
}

func (a *app) visualCodeAdvancedSection() {
	p := pal()
	summary := tr("平台 / 菜单栏 / 模板")
	ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline), s.Padding(6, 0, 0, 0)).Children(func() {
		openSig := bindBoolSig(&a.visual.advOpen, func() { a.refreshVisualForm() })
		disc := ui.CollapsibleBase(openSig)
		hdrAttrs := []s.Attr{
			s.Width(s.Fill), s.Padding(8, 2), s.Align(s.Center), s.Gap(8),
			s.Radius(radControl), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
		}
		disc.Trigger.Key("vis-adv:" + a.draft.ID).Style(hdrAttrs...).Children(func() {
			deg := float32(0)
			if a.visual.advOpen {
				deg = 90
			}
			ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(p.muted), s.Rotate(deg))
			ui.Text(tr("高级设置")).Style(s.FontSize(fsSmall), s.FontWeight(550))
			ui.Text(summary).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			lbl := tr("展开")
			if a.visual.advOpen {
				lbl = tr("收起")
			}
			ui.Text(lbl).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		})
		disc.Panel(func(panel ui.Element) {
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 2, 4, 2), s.Gap(12)).Children(func() {
				a.visualPlatformAndMenubar()
				a.specInfoChips(a.draft)
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					btn(tr("改用可视化模板…")).OnClick(func() {
						a.visual.tplOpen = !a.visual.tplOpen
						a.refreshVisualForm()
					})
				})
			})
		})
	})
}

func (a *app) iconPickerPanel() {
	p := pal()
	lang := curLang()
	cats := iconcat.Categories
	if a.visual.iconCat < 0 || a.visual.iconCat >= len(cats) {
		a.visual.iconCat = 0
	}
	libSig := ui.NewSignal(a.visual.iconLibrary)
	catSig := ui.NewSignal(a.visual.iconCat)
	lucideQ := ui.NewSignal(a.visual.lucideQuery)
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Dynamic(func() {
			lib := libSig.Get()
			choose(&lib, func() {
				a.visual.iconLibrary = lib
				libSig.Set(lib)
			}, "Lucide", tr("线性"), tr("双色"), tr("彩色"))
			if lib > 0 {
				a.kubaiPicker([]string{"", "line", "duotone", "color"}[lib])
				return
			}
			boundTextInput(lucideQ, tr("搜索 Lucide 图标"), false, func() {
				a.visual.lucideQuery = lucideQ.Peek()
			}).Key("lucide-search").Style(s.Width(s.Fill))
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(lucideQ.Get()))
				if q != "" {
					var matches []iconcat.Item
					for _, g := range cats {
						for _, it := range g.Items {
							hay := strings.ToLower(it.Name + " " + it.Zh + " " + it.En + " " + it.Ja + " " + it.Ru)
							if strings.Contains(hay, q) {
								matches = append(matches, it)
							}
						}
					}
					if len(matches) == 0 {
						hint(tr("没有匹配的图标"))
						return
					}
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(220)).Children(func() {
						a.lucideIconGrid(matches, lang, p)
					})
					return
				}
				activeCat := catSig.Get()
				ui.Row().Style(s.Wrap(true), s.Gap(5)).Children(func() {
					for i, g := range cats {
						i := i
						lbl := g.Label(lang)
						bg := p.chip
						if i == activeCat {
							bg = p.text
						}
						b := ui.ButtonBase().Style(s.Padding(4, 9), s.Radius(99), s.Background(bg), s.Cursor(s.CursorPointer))
						b.OnClick(func() {
							a.visual.iconCat = i
							catSig.Set(i)
						})
						b.Children(func() {
							tAttrs := []s.Attr{s.FontSize(fsTiny), s.NoWrap(true)}
							if i == activeCat {
								tAttrs = append(tAttrs, s.TextColor(p.card), s.FontWeight(600))
							} else {
								tAttrs = append(tAttrs, s.TextColor(p.muted))
							}
							ui.Text(lbl).Style(tAttrs...)
						})
					}
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(200)).Children(func() {
					a.lucideIconGrid(cats[activeCat].Items, lang, p)
				})
			})
		})
	})
}

func (a *app) lucideIconGrid(items []iconcat.Item, lang string, p palette) {
	ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
		for _, it := range items {
			it := it
			sel := a.visual.metaIcon == it.Name
			bAttrs := []s.Attr{
				s.Padding(5, 8), s.Radius(radControl), s.Background(p.card),
				s.BorderWidth(1), s.BorderColor(p.hairline), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(p.hover)),
			}
			if sel {
				bAttrs = append(bAttrs, s.BorderColor(p.accent), s.Background(p.accentSoft))
			}
			b := ui.ButtonBase().Style(bAttrs...).Tooltip(it.Name)
			b.OnClick(func() {
				a.applyIconChange(it.Name)
				a.setIconOpen(false)
				a.refreshVisualForm()
			})
			b.Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					ui.Icon(icon(it.Name)).Style(s.FontSize(14), s.TextColor(p.text))
					ui.Text(it.Label(lang)).Style(s.FontSize(fsTiny), s.NoWrap(true))
				})
			})
		}
	})
}

func (a *app) kubaiPicker(variant string) {
	colors := pal()
	query := ui.NewSignal(a.visual.iconQuery)
	pageIndex := ui.NewSignal(0)
	boundTextInput(query, tr("搜索 Kubai 图标"), false, func() {
		a.visual.iconQuery = query.Peek()
		pageIndex.Set(0)
	}).Key("kubai-search").Style(s.Width(s.Fill))
	ui.Dynamic(func() {
		entries := kubai.Search(query.Get(), variant, "")
		if len(entries) == 0 {
			hint(tr("没有匹配的图标"))
			return
		}
		const pageSize = 30
		last := (len(entries) - 1) / pageSize
		ui.Dynamic(func() {
			current := min(pageIndex.Get(), last)
			start := current * pageSize
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Wrap(true)).Children(func() {
				for _, entry := range entries[start:min(start+pageSize, len(entries))] {
					name := strings.TrimPrefix(entry.Name, "kubai:"+variant+":")
					tip := name
					if curLang() == langZH && entry.Label != "" {
						tip = entry.Label + " (" + name + ")"
					}
					button := ui.ButtonBase().Key("pick-"+entry.Name).Label(entry.Name).Tooltip(tip).
						Style(s.Width(38), s.Height(38), s.Align(s.Center), s.Justify(s.Center), s.Radius(radControl), s.Cursor(s.CursorPointer), s.Hover(s.Background(colors.hover)))
					ink := colors.text
					if variant != "line" {
						ink = colors.accent
					}
					if a.visual.metaIcon == entry.Name || variant == "line" && a.visual.metaIcon == "kubai:"+name {
						button.Style(s.Background(colors.accentSoft))
						ink = colors.accent
					}
					button.Children(func() { buttonIcon(button, entry.Name, 23, ink) }).OnClick(func() {
						a.applyIconChange(entry.Name)
						a.setIconOpen(false)
						a.refreshVisualForm()
					})
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				btn(tr("上一页")).Disabled(current == 0).OnClick(func() { pageIndex.Set(current - 1) })
				ui.Textf("%d / %d", current+1, last+1).Style(s.FontFeatures("tnum"), s.FontSize(fsSmall), s.TextColor(colors.muted))
				btn(tr("下一页")).Disabled(current == last).OnClick(func() { pageIndex.Set(current + 1) })
			})
		})
	})
}

// draftWidgetType returns the component type of the currently edited draft,
// either from its visual config or from the latest preview run.
func (a *app) draftWidgetType() (typ string, hasStats bool) {
	if a.visual.cfg != nil {
		return a.visual.cfg.Type, false
	}
	meta, err := a.metaOf(a.draft)
	if err != nil {
		return "", false
	}
	_, vals := a.viewOf(draftKey, meta.Dims)
	if st, ok := a.runs[a.runKeyOf(draftKey, a.draft, meta, vals)]; ok && st != nil && !st.loading && st.err == nil {
		return engine.ResultWidgetType(st.res), len(st.res.Stats) > 0
	}
	return "", false
}

func (a *app) visualLayoutControls(alwaysOpen bool) {
	p := pal()
	wType, hasStats := a.draftWidgetType()
	showSummary := wType != "clock" && wType != "countdown" && wType != "calendar"
	showStats := hasStats

	titleSum := tr("悬浮标题")
	if a.visual.layoutTitle == 1 {
		titleSum = tr("固定标题")
	}
	actSum := tr("悬浮按钮")
	if a.visual.layoutActions == 1 {
		actSum = tr("常显按钮")
	}
	summary := titleSum + " / " + actSum

	renderControls := func() {
		applyLayout := func() {
			if a.visual.cfg != nil {
				a.applyVisualConfig()
			} else {
				a.draft.Source = patchScriptLayout(a.draft.Source, a.currentVisualLayout())
				a.visual.sourceSig = a.draft.Source
				a.invalidate(draftKey)
			}
			a.refreshVisualForm()
		}
		ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
			field(tr("卡片标题行"), "", func() {
				choose(&a.visual.layoutTitle, applyLayout, tr("悬浮显示"), tr("固定显示"))
			})
			field(tr("操作按钮"), "", func() {
				choose(&a.visual.layoutActions, applyLayout, tr("悬浮显示"), tr("常显"))
			})
			if showSummary {
				field(tr("摘要行"), "", func() {
					choose(&a.visual.layoutSummary, applyLayout, tr("显示"), tr("隐藏"))
				})
			}
			if showStats {
				field(tr("统计块"), "", func() {
					choose(&a.visual.layoutStats, applyLayout, tr("显示"), tr("隐藏"))
				})
			}
		})
	}

	if alwaysOpen {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			label(tr("卡片显示"))
			renderControls()
		})
		return
	}

	ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline), s.Padding(6, 0, 0, 0)).Children(func() {
		openSig := bindBoolSig(&a.visual.layoutOpen, func() { a.refreshVisualForm() })
		disc := ui.CollapsibleBase(openSig)
		hdrAttrs := []s.Attr{
			s.Width(s.Fill), s.Padding(8, 2), s.Align(s.Center), s.Gap(8),
			s.Radius(radControl), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
		}
		disc.Trigger.Key("vis-layout:" + a.draft.ID).Style(hdrAttrs...).Children(func() {
			deg := float32(0)
			if a.visual.layoutOpen {
				deg = 90
			}
			ui.Icon(icon("chevron-right")).Style(s.FontSize(11), s.TextColor(p.muted), s.Rotate(deg))
			ui.Text(tr("卡片显示")).Style(s.FontSize(fsSmall), s.FontWeight(550))
			ui.Text(summary).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			lbl := tr("展开")
			if a.visual.layoutOpen {
				lbl = tr("收起")
			}
			ui.Text(lbl).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
		})
		disc.Panel(func(panel ui.Element) {
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 2, 4, 2), s.Gap(10)).Children(renderControls)
		})
	})
}
