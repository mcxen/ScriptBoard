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
	paperModal(&a.createOpen, a.bump, 620, 0, tr("新建组件"), compact, func(panel ui.Element) {
		panel.Style(s.Height(600))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(14, pad, 10, pad), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Text(tr("新建组件")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
				ui.Spacer()
				toolbarIconBtn("create-close", "x", tr("关闭"), false, false).OnClick(func() { a.createOpen = false; a.bump() })
			})
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(4, pad, 14, pad), s.Gap(14)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
						for _, opt := range []struct {
							key, icon, title string
							create           func()
						}{
							{"script", "package", tr("新建 SBA 组件"), a.newSBADraft},
							{"table", "table", tr("新建数据表"), a.newTable},
							{"data", "database", tr("纯数据组件"), a.newDataComponent},
						} {
							paperToolbarIconBtn("create-"+opt.key, opt.icon, opt.title, "").Style(s.Grow(1), s.Height(36)).OnClick(func() { start(opt.create) })
						}
					})
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						paperSegmented(&a.createGroup, a.bump, tr("卡片模板"), tr("面板模板"))
					})
					if a.createGroup == 0 {
						cardTemplates(compact, "", func(key string) {
							start(func() {
								a.newScript()
								a.applyTemplate(key)
								a.stage = componentEditorStage{id: a.draft.ID, visual: true, lastSurface: "home"}
							})
						})
					} else {
						templates := bar.Templates()
						componentTemplateGrid(compact, len(templates), func(index int) {
							tpl := templates[index]
							labels := panelTemplateText(tpl)
							componentTemplateTile(tpl.ID, barIconName(tpl.Icon), labels.title, labels.style, labels.title+" · "+labels.description, p.accent, false, func() { a.newPanelDraft(tpl) })
						})
					}
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(12, pad), s.Align(s.Center), s.Wrap(true), s.Gap(8),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline), s.Background(p.sidebar)).Children(func() {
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

func componentTemplateGrid(compact bool, count int, render func(index int)) {
	cols := 2
	if compact {
		cols = 1
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		for i := 0; i < count; i += cols {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for j := i; j < i+cols; j++ {
					if j < count {
						render(j)
					} else {
						ui.Box().Style(s.Grow(1), s.Basis(0))
					}
				}
			})
		}
	})
}

func componentTemplateTile(key, ic, title, desc, tooltip string, color s.Color, active bool, selectTile func()) {
	p := pal()
	lastIcon := "chevron-right"
	button := ui.ButtonBase().Key("template:"+key).Label(title).Tooltip(tooltip).
		Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(56), s.Padding(8, 10), s.Gap(10),
			s.Align(s.Center), s.Radius(radControl), s.Cursor(s.CursorPointer), s.Background(p.card),
			s.BorderWidth(1), s.BorderColor(p.hairline), s.Hover(s.Of(s.Background(p.hover), s.BorderColor(p.border))))
	if active {
		button.Style(s.BorderColor(color), s.Background(color.Alpha(.08)))
		lastIcon = "check"
	}
	button.OnClick(selectTile).Children(func() {
		iconBadge(ic, color, 30)
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
			ui.Text(desc).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
		})
		ui.Icon(icon(lastIcon)).Style(s.FontSize(12), s.TextColor(p.faint), s.NoShrink(true))
	})
}
