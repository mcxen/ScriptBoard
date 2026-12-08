package main

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
	"scriptboard/src/internal/table"
)

// The editor on a phone is two screens, as a phone's settings are: a list of
// what can be edited, and the thing itself. The thing is a script (source, or
// its preview) or a data table (rows as cards, or its preview), one at a time,
// with Save always at the top.

// phoneList is the list of scripts and data tables.
func (a *app) phoneList() {
	p := pal()
	a.pageTracked("edit:list", true, func() {
		ui.Dynamic(func() {
			a.trackUI()
			header(tr("组件管理"), tr("脚本与数据表"), nil)
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				primaryBtn(tr("+ 脚本")).OnClick(func() {
					a.newScript()
					a.router.Push("/edit/" + a.editorID)
					a.bump()
				})
				btn(tr("+ 数据表")).OnClick(func() {
					a.newTable()
					a.router.Push("/edit/" + a.editorID)
					a.bump()
				})
				btn(tr("导入脚本")).OnClick(func() {
					a.panel, a.transferText, a.transferErr = "import", "", ""
					a.bump()
				})
			})
			a.transferPanel()

			for _, g := range a.categorizeScripts(a.store.Scripts()) {
				label(fmt.Sprintf("%s · %d", tr(g.label), len(g.scripts)))
				card().Style(s.Padding(4, 0)).Children(func() {
					for i, sc := range g.scripts {
						a.phoneRow(p, sc, i < len(g.scripts)-1)
					}
				})
			}
		})
	})
}

// phoneRow is one line of the list: its icon, name and where it is from.
func (a *app) phoneRow(p palette, sc store.Script, line bool) {
	meta, _ := a.metaOf(sc)
	rowAttrs := []s.Attr{s.Align(s.Center), s.Gap(12), s.Padding(11, 14), s.Cursor(s.CursorPointer)}
	if line {
		rowAttrs = append(rowAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		ui.Icon(icon(meta.Icon)).Style(s.FontSize(18), s.TextColor(p.accent), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(tr(sc.Name)).Style(s.FontSize(fsBody), s.NoWrap(true))
				if sc.Home {
					chip(tr("首页"), p.down, p.down.Alpha(0.11))
				}
				if sc.IsBar() || meta.Menubar {
					chip(tr("菜单栏"), p.accent, p.accentSoft)
				}
			})
			noteColor := p.muted
			if !a.supported(sc) {
				noteColor = p.warn
			}
			ui.Text(a.scriptNote(sc)).Style(s.FontSize(fsTiny), s.TextColor(noteColor), s.NoWrap(true))
		})
		ui.Icon(icon("chevron-right")).Style(s.FontSize(16), s.TextColor(p.faint))
	})
	row.OnClick(func() {
		a.openEditor(sc.ID)
		a.editorRouteID = sc.ID
		a.router.Push("/edit/" + sc.ID)
		a.bump()
	})
}

// phoneEditor is the thing being edited: a title with Save, a switch between
// the editor and the preview, and one of them under it.
func (a *app) phoneEditor(preview func()) {
	p := pal()
	isTable := a.draft.IsTable()
	a.pageTracked(fmt.Sprintf("edit:phone:%s:%d", a.draft.ID, a.editTab), true, func() {
		ui.Dynamic(func() {
			a.trackUI()
			subheader(a, tr(a.draft.Name), a.scriptNote(a.draft), func() {
				primaryBtn(tr("保存")).OnClick(func() {
					if isTable {
						a.saveTable()
					} else {
						a.saveDraft()
					}
					a.bump()
				})
			})
			if a.status != "" {
				ui.Text(a.status).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			}
			if isTable {
				if a.editTab > 1 {
					a.editTab = 0
				}
				choose(&a.editTab, func() {
					a.invalidate(draftKey)
					a.bump()
				}, tr("表格"), tr("预览"))
			} else {
				choose(&a.editTab, func() {
					a.invalidate(draftKey)
					a.bump()
				}, tr("可视化"), tr("源码"), tr("预览"))
			}
			switch {
			case isTable && a.editTab == 1:
				card().Style(s.Padding(16), s.Gap(10)).Children(preview)
			case isTable:
				card().Style(s.Padding(14), s.Gap(gapItem)).Children(func() { a.phoneTable() })
			case a.editTab == 2:
				card().Style(s.Padding(16), s.Gap(10)).Children(preview)
			case a.editTab == 0:
				card().Style(s.Padding(14), s.Gap(gapItem)).Children(func() {
					draftMeta, draftMetaErr := a.metaOf(a.draft)
					a.specSummaryCaption(a.draft)
					a.specInfoAlerts(a.draft)
					a.visualScriptEditor(true, draftMeta, draftMetaErr)
					a.phoneScriptActions()
				})
			default:
				card().Style(s.Padding(14), s.Gap(gapItem)).Children(func() { a.phoneScript() })
			}
		})
	})
}

// phoneScript is the source form of a script on a phone.
func (a *app) phoneScript() {
	a.specInfoAlerts(a.draft)
	rows := int(clampF((a.height-280)/17, 12, 42))
	field(tr("源码"), tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里"), func() {
		textArea(&a.draft.Source, "", rows).
			Capitalize(ui.CapitalizeNone).
			Autocorrect(false).
			Style(s.Font("monospace"), s.FontSize(fsSmall))
	})
	a.phoneScriptActions()
}

func (a *app) phoneScriptActions() {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		btn(tr("复制")).OnClick(func() {
			a.duplicateDraft()
			a.router.Replace("/edit/" + a.editorID)
			a.bump()
		})
		btn(tr("导出")).OnClick(func() {
			a.panel, a.transferText, a.transferErr = "export", exportScript(a.draft), ""
			a.bump()
		})
		if isMobile() {
			btn(tr("分享")).OnClick(func() {
				a.shareScript(a.draft)
			})
		}
		a.resetIcon(a.draft)
		if a.originOf(a.draft) == store.OriginBuiltin {
			btn(tr("还原")).OnClick(func() {
				a.restoreDraft()
				a.bump()
			})
		}
		a.deleteButton()
	})
	a.transferPanel()
}

// deleteButton is Delete, which asks for a second click, when the draft can be
// deleted.
func (a *app) deleteButton() {
	if !a.canDelete(a.draft) {
		return
	}
	label := tr("删除")
	if a.confirmDelete == a.draft.ID {
		label = tr("确认删除")
	}
	btn(label).OnClick(func() {
		a.deleteDraft()
		a.bump()
	})
}

// phoneTable is the form of a data table: the name, the import and export
// buttons, the columns, and the rows, each a card of its own fields.
func (a *app) phoneTable() {
	p := pal()
	t := a.draft.Table
	if t == nil {
		return
	}
	bound := t.Metric != ""
	if !bound {
		field(tr("名称"), "", func() { textInput(&a.draft.Name, tr("数据表名称")) })
	} else {
		hint(fmt.Sprintf(tr("这张表就是「%s」的记录：保存后，首页的卡片和图表都用这里的数据。"), tr(metricName(t.Metric))))
	}
	homeSwitch(&a.draft.Home, func() { a.bump() })
	a.importBar(t)
	a.pastePanel()

	cols := t.Columns
	if bound {
		cols = a.boundColumns(t.Metric)
	}
	markChanged := func() {
		a.invalidate(draftKey)
		a.bump()
	}

	// The columns: named in a line, edited on request.
	if !bound {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				label(tr("列"))
				ui.Text(strings.Join(cols, " · ")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
			name := tr("编辑列")
			if a.tableCols {
				name = tr("完成")
			}
			btn(name).OnClick(func() {
				a.tableCols = !a.tableCols
				a.bump()
			})
		})
		if a.tableCols {
			ui.Column().Style(s.Gap(8), s.Padding(12), s.Radius(radControl+2), s.Background(p.chip)).Children(func() {
				for j := range t.Columns {
					j := j
					field(fmt.Sprintf(tr("列 %d"), j+1), "", func() {
						textInput(&t.Columns[j], tr("列名"), func() {
							a.invalidate(draftKey)
						})
					})
				}
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					btn(tr("+ 添加一列")).OnClick(func() {
						if len(t.Columns) < table.MaxCols {
							t.Columns = append(t.Columns, fmt.Sprintf(tr("列 %d"), len(t.Columns)+1))
							markChanged()
						}
					})
					if len(t.Columns) > 1 {
						btn(tr("删除最后一列")).OnClick(func() {
							if len(t.Columns) <= 1 {
								return
							}
							k := len(t.Columns) - 1
							t.Columns = t.Columns[:k]
							for i := range t.Rows {
								if len(t.Rows[i]) > k {
									t.Rows[i] = t.Rows[i][:k]
								}
							}
							markChanged()
						})
					}
				})
			})
		}
	}

	// The rows, a page at a time, newest page last.
	n := max(len(cols), 1)
	size := a.pageSize()
	pages := max(1, (len(t.Rows)+size-1)/size)
	a.tablePage = min(max(a.tablePage, 0), pages-1)
	from := a.tablePage * size
	to := min(len(t.Rows), from+size)
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		label(fmt.Sprintf(tr("共 %d 行"), len(t.Rows)))
		ui.Spacer()
		if len(t.Rows) > 1 && kindOfColumn(t.Rows, 0).dates {
			btn(tr("按时间排序")).OnClick(func() {
				sort.SliceStable(t.Rows, func(i, k int) bool {
					ti, _ := table.Time(cell(t.Rows[i], 0))
					tk, _ := table.Time(cell(t.Rows[k], 0))
					return ti.Before(tk)
				})
				markChanged()
			})
		}
	})
	if len(t.Rows) == 0 {
		hint(tr("还没有数据：点「添加一行」，或粘贴 Excel / CSV 导入"))
	}
	for i := from; i < to; i++ {
		i := i
		for len(t.Rows[i]) < n {
			t.Rows[i] = append(t.Rows[i], "")
		}
		ui.Column().Style(s.Gap(8), s.Padding(12), s.Radius(radControl+2), s.BorderWidth(1), s.BorderColor(p.hairline)).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Textf(tr("第 %d 行"), i+1).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.muted))
				ui.Spacer()
				actionIcon(icon("x"), tr("删除这一行"), false).OnClick(func() {
					if i >= 0 && i < len(t.Rows) {
						t.Rows = append(t.Rows[:i], t.Rows[i+1:]...)
						markChanged()
					}
				})
			})
			labelW := float32(86)
			if curLang() != langZH {
				labelW = 104
			}
			for j := 0; j < n; j++ {
				j := j
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Row().Style(s.Width(labelW), s.NoShrink(true), s.MinWidth(0), s.Overflow(s.ClipX)).Children(func() {
						ui.Text(cols[j]).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
					})
					ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						textInput(&t.Rows[i][j], "", func() {
							a.invalidate(draftKey)
						}).Style(s.Width(s.Fill))
					})
				})
			}
		})
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		primaryBtn(tr("+ 添加一行")).OnClick(func() {
			row := make([]string, n)
			if bound {
				row[0] = a.now().Format(boundTimeFormat)
			}
			t.Rows = append(t.Rows, row)
			a.tablePage = (len(t.Rows) - 1) / size
			markChanged()
		})
		ui.Spacer()
		if pages > 1 {
			btn(tr("上一页")).OnClick(func() {
				if a.tablePage > 0 {
					a.tablePage--
					a.bump()
				}
			})
			ui.Textf("%d / %d", a.tablePage+1, pages).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			btn(tr("下一页")).OnClick(func() {
				if a.tablePage < pages-1 {
					a.tablePage++
					a.bump()
				}
			})
		}
	})
	ui.Row().Style(s.Gap(8)).Children(func() { a.deleteButton() })
}
