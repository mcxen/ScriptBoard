package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

func (a *app) componentCreateButton() {
	paperToolbarBtn(tr("新建组件"), true).Key("edit-create").Style(s.NoShrink(true)).OnClick(a.openComponentCreator)
}

func (a *app) openComponentCreator() {
	a.createGroup = 0
	a.createOpen = true
	a.bump()
}

// Templates are drafts. Picking one must never overwrite a previous creation
// or put a live component in the system menu before Save.
func (a *app) newPanelDraft(tpl bar.Template) {
	sp, err := bar.Parse(tpl.Source)
	if err != nil {
		a.pushToast(err.Error(), "", "error", "", nil)
		return
	}
	id := fmt.Sprintf("%s-%d", sp.ID, a.now().UnixNano())
	source := strings.Replace(tpl.Source, "id=\""+sp.ID+"\"", "id=\""+id+"\"", 1)
	a.closeBarDraftInst()
	a.editorID, a.editorRouteID = id, id
	a.draft = store.Script{ID: id, Name: sp.Title, Kind: store.KindBar, Origin: store.OriginUser, Source: source, Home: isMobile()}
	a.editorBase = store.Script{}
	a.editMode, a.barDetailTab = 0, 0
	a.status = tr("未保存")
	a.resetCookieEditor(id)
	a.afterOpenTable()
	a.createOpen = false
	a.router.Push(componentEditorURL(id, "panel"))
	a.bump()
}

func (a *app) componentCreator(compact bool) {
	if !a.createOpen {
		return
	}
	p := pal()
	pad := float32(20)
	if compact {
		pad = 12
	}
	start := func(create func()) {
		a.createOpen = false
		create()
		a.router.Push(componentEditorURL(a.editorID, "source"))
		a.bump()
	}
	paperModal(&a.createOpen, a.bump, 760, 0, tr("新建组件"), compact, func(panel ui.Element) {
		modalH := float32(566)
		if compact {
			modalH = 600
		}
		panel.Style(s.Height(modalH))
		borderCol := p.hairline
		if isMac() {
			borderCol = macBlack
		}

		blankOpts := []struct {
			key, icon, title string
			create           func()
		}{
			{"script", "package", tr("新建 SBA 组件"), a.newSBADraft},
			{"table", "table", tr("新建数据表"), a.newTable},
			{"data", "database", tr("纯数据组件"), a.newDataComponent},
		}
		panelTemplates := bar.Templates()

		renderTemplates := func() {
			if a.createGroup == 0 {
				cardTemplates(compact, "", func(key string) {
					start(func() {
						a.newScript()
						a.applyTemplate(key)
						a.stage = componentEditorStage{id: a.draft.ID, visual: true, lastSurface: "home"}
					})
				})
				return
			}
			componentTemplateGrid(compact, len(panelTemplates), func(index int) {
				tpl := panelTemplates[index]
				labels := panelTemplateText(tpl)
				componentTemplateTile(tpl.ID, barIconName(tpl.Icon), labels.title, labels.style, labels.title+" · "+labels.description, p.accent, false, func() { a.newPanelDraft(tpl) })
			})
		}

		renderGroupHeader := func(text string, topPad float32) {
			col := p.faint
			if isMac() {
				col = p.muted
			}
			ui.Text(text).Style(s.FontSize(fsTiny), s.FontWeight(500), s.TextColor(col), s.Padding(topPad, 10, 4, 10))
		}

		railItem := func(key, iconName, text string, active bool, count int, onClick func()) {
			var trailing func()
			if count >= 0 {
				trailCol := p.faint
				if isMac() && active {
					trailCol = macWhite
				} else if isMac() {
					trailCol = p.muted
				}
				trailing = func() {
					ui.Text(fmt.Sprintf("%d", count)).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(trailCol), s.NoWrap(true))
				}
			}
			const railInnerW = 216
			if isMac() {
				macSidebarItem(text, iconName, active, railInnerW, trailing, onClick)
				return
			}
			navRow(key, iconName, text, active, railInnerW, trailing, onClick)
		}

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			// Fixed modal header.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(12, pad, 10, pad), s.Gap(8), s.NoShrink(true),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(borderCol)).Children(func() {
				ui.Text(tr("新建组件")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
				ui.Spacer()
				toolbarIconBtn("create-close", "x", tr("关闭"), false, false).OnClick(func() { a.createOpen = false; a.bump() })
			})

			if compact {
				// Compact / phone: segmented switcher at top, templates immediately above the fold,
				// and a slim anchored footer with one horizontal row for blank starters plus import actions.
				ui.Box().Style(s.Width(s.Fill), s.Padding(8, pad), s.NoShrink(true),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(borderCol)).Children(func() {
					ui.ScrollView().Scrollbars(false).Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
						paperSegmented(&a.createGroup, a.bump, tr("卡片模板"), tr("面板模板"))
					})
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(4, pad-4, 10, pad-4), s.Gap(0)).Children(func() {
						renderTemplates()
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(8, pad, 10, pad), s.Gap(8),
					s.BorderWidth(1, 0, 0, 0), s.BorderColor(borderCol), s.Background(p.sidebar)).Children(func() {
					ui.ScrollView().Scrollbars(false).Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							for _, opt := range blankOpts {
								opt := opt
								paperToolbarIconBtn("create-"+opt.key, opt.icon, opt.title, "").Style(s.NoShrink(true)).OnClick(func() { start(opt.create) })
							}
						})
					})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(6)).Children(func() {
						if !isMobile() {
							paperToolbarIconBtn("create-import-package", "package", tr("导入组件包"), ".sba / .zip").OnClick(func() {
								a.createOpen = false
								a.bump()
								a.pickImportWidgetZip()
							})
						}
						paperToolbarIconBtn("create-import-text", "upload", tr("导入脚本 / .bar"), "").OnClick(func() {
							a.createOpen = false
							a.homeImportOpen, a.homeImportErr = true, ""
							a.bump()
						})
					})
				})
				return
			}

			// Desktop / wide: calm two-pane picker matching Settings rail structure.
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(s.Width(236), s.NoShrink(true), s.Background(p.sidebar),
					s.BorderWidth(0, 1, 0, 0), s.BorderColor(borderCol), s.Padding(12, 10), s.Gap(2)).Children(func() {
					renderGroupHeader(tr("从模板开始"), 0)
					railItem("create-tab-card", "layout-grid", tr("卡片模板"), a.createGroup == 0, len(visualTemplates), func() {
						a.createGroup = 0
						a.bump()
					})
					railItem("create-tab-panel", "panels-top-left", tr("面板模板"), a.createGroup == 1, len(panelTemplates), func() {
						a.createGroup = 1
						a.bump()
					})

					renderGroupHeader(tr("从空白开始"), 14)
					for _, opt := range blankOpts {
						opt := opt
						railItem("create-"+opt.key, opt.icon, opt.title, false, -1, func() {
							start(opt.create)
						})
					}

					ui.Spacer()
					ui.Column().Style(s.Width(s.Fill), s.Padding(10, 0, 0, 0), s.Gap(2),
						s.BorderWidth(1, 0, 0, 0), s.BorderColor(borderCol)).Children(func() {
						renderGroupHeader(tr("导入"), 0)
						if !isMobile() {
							railItem("create-import-package", "package", tr("导入组件包"), false, -1, func() {
								a.createOpen = false
								a.bump()
								a.pickImportWidgetZip()
							})
						}
						railItem("create-import-text", "upload", tr("导入脚本 / .bar"), false, -1, func() {
							a.createOpen = false
							a.homeImportOpen, a.homeImportErr = true, ""
							a.bump()
						})
					})
				})

				paneTitle := tr("卡片模板")
				if a.createGroup == 1 {
					paneTitle = tr("面板模板")
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(14, 20, 8, 20), s.NoShrink(true)).Children(func() {
						ui.Text(paneTitle).Style(s.FontSize(fsBody), s.FontWeight(600), s.TextColor(p.text))
					})
					ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12, 16, 12)).Children(func() {
							renderTemplates()
						})
					})
				})
			})
		})
	})
}

func cardTemplates(compact bool, current string, selectTemplate func(string)) {
	p := pal()
	componentTemplateGrid(compact, len(visualTemplates), func(index int) {
		tpl := visualTemplates[index]
		color := adaptAccentColor(parseColor(tpl.Color, p.accent), p.dark)
		note := tr(tpl.Note)
		componentTemplateTile(tpl.Key, tpl.Icon, tpl.DisplayName(curLang()), note, note, color, current == tpl.Key, func() { selectTemplate(tpl.Key) })
	})
}

func componentRowDivider() {
	col := pal().hairline
	if isMac() {
		col = macShade
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(col))
}

func componentTemplateGrid(_ bool, count int, render func(index int)) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
		for i := 0; i < count; i++ {
			if i > 0 {
				componentRowDivider()
			}
			render(i)
		}
	})
}

func componentTemplateTile(key, ic, title, desc, tooltip string, color s.Color, active bool, selectTile func()) {
	p := pal()
	lastIcon := "chevron-right"
	icCol := p.muted
	titleCol := p.text
	descCol := p.muted
	trailCol := p.faint
	attrs := []s.Attr{
		s.Width(s.Fill), s.MinWidth(0), s.Padding(9, 10), s.Gap(10),
		s.Align(s.Center), s.Radius(radControl), s.Cursor(s.CursorPointer),
	}
	if desc != "" {
		attrs = append(attrs, s.MinHeight(48))
	} else {
		attrs = append(attrs, s.MinHeight(38))
	}
	if isMac() {
		attrs = append(attrs, s.Radius(0))
		if active {
			icCol, titleCol, descCol, trailCol = macWhite, macWhite, macWhite, macWhite
			attrs = append(attrs, s.Background(macAccent))
			lastIcon = "check"
		} else {
			icCol, titleCol, descCol, trailCol = macBlack, macBlack, macShade, macShade
			attrs = append(attrs, s.Hover(s.Background(macChrome)))
		}
	} else if active {
		icCol = color
		trailCol = color
		attrs = append(attrs, s.Background(color.Alpha(.08)))
		lastIcon = "check"
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	button := ui.ButtonBase().Key("template:" + key).Label(title).Tooltip(tooltip).Style(attrs...)
	button.OnClick(selectTile).Children(func() {
		ui.Box().Style(s.Width(20), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Icon(icon(ic)).Style(s.FontSize(15), s.TextColor(icCol))
		})
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(titleCol), s.SingleLine(true), s.Ellipsis("…"))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(fsTiny), s.TextColor(descCol), s.SingleLine(true), s.Ellipsis("…"))
			}
		})
		ui.Icon(icon(lastIcon)).Style(s.FontSize(12), s.TextColor(trailCol), s.NoShrink(true))
	})
}
