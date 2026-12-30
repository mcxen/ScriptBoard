package main

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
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
		header(tr("组件"), tr("脚本与数据表"), func() {
			toolbarIconBtn("edit-mobile-agent-guide", "help-circle", tr("想要更多组件？查看 AI Agent 生成指南"), false, a.agentGuideOpen).OnClick(func() {
				a.openAgentGuideModal()
			})
		})
		searchSig := ui.NewSignal(a.editorSearch)
		ui.Watch(func() string {
			a.trackUI()
			return a.editorSearch
		}, func(cur, _ string) {
			if searchSig.Peek() != cur {
				searchSig.Set(cur)
			}
		})
		// Keep the input mounted on search/filter and background updates.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			textInputWithSignal(searchSig, &a.editorSearch, tr("搜索组件…"), a.bump).Style(s.Grow(1), s.MinWidth(0))
			ui.DynamicOn(func() bool {
				a.trackUI()
				return strings.TrimSpace(a.editorSearch) != ""
			}, func(hasQuery bool) {
				if hasQuery {
					toolbarIconBtn("edit-phone-search-clear", "x", tr("清除搜索"), false, false).OnClick(func() {
						a.editorSearch = ""
						searchSig.Set("")
						a.bump()
					})
				}
			})
		})
		ui.Dynamic(func() {
			a.trackUI()
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				for _, cmd := range directoryActions {
					var b ui.Element
					if cmd.key == "new-data" {
						b = actionIcon(icon(cmd.icon), tr(cmd.label), false)
					} else if cmd.key == "new-script" {
						b = primaryBtn(tr(cmd.label))
					} else {
						b = btn(tr(cmd.label))
					}
					b.Key("edit-phone-" + cmd.key).OnClick(func() { a.runDirectoryAction(cmd.key) })
				}
			})
			a.transferPanel()
			a.barImportBox(p)
			dropdown(&a.editorKind, a.bump, tr("全部"), tr("脚本"), tr("数据表"), ".bar", tr("数据"), "SBA")

			if a.store.ScriptCount() == 0 {
				a.emptyComponentLibrary()
				return
			}
			filtered := a.filteredComponents()
			if len(filtered) == 0 {
				card().Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(12)).Children(func() {
						empty("search", tr("没有匹配的组件"), "")
						btn(tr("重置筛选")).Key("edit-phone-reset-filter").OnClick(func() {
							a.editorSearch = ""
							searchSig.Set("")
							a.editorKind = 0
							a.bump()
						})
					})
				})
				return
			}
			marketByID := a.communityWidgetMap()
			installedByComm := a.installedCommunityMap()
			for _, g := range a.categorizeScripts(filtered) {
				label(fmt.Sprintf("%s · %d", tr(g.label), len(g.scripts)))
				card().Style(s.Padding(4, 0)).Children(func() {
					for i, sc := range g.scripts {
						a.phoneRow(p, sc, i < len(g.scripts)-1, marketByID, installedByComm)
					}
				})
			}
		})
	})
}

// phoneRow is one line of the list: its icon, name and where it is from.
func (a *app) phoneRow(p palette, sc store.Script, line bool, marketByID map[string]community.Widget, installedByComm map[string]store.Script) {
	meta, _ := a.metaOf(sc)
	iconName := meta.Icon
	if iconName == "" {
		iconName = "puzzle"
	}
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil {
			iconName = barIconName(sp.Icon)
		}
	}
	wrapAttrs := []s.Attr{s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 8, 0, 0)}
	if line {
		wrapAttrs = append(wrapAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline))
	}
	active := a.componentSurfaceOn(sc, "master")
	_, _, isDataOnly := a.scriptDataCap(sc)
	moreOpen := a.cardMenuOpen("edit-phone-more:" + sc.ID)
	moreSig := bindBoolSig(moreOpen, func() { a.bump() })
	ui.Row().Style(wrapAttrs...).Children(func() {
		row := ui.ButtonBase().Key("ecard:" + sc.ID).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.Padding(11, 8, 11, 14), s.Cursor(s.CursorPointer)).Label(a.scriptDisplayName(sc))
		row.Children(func() {
			iconColor := p.accent
			if !active {
				iconColor = p.muted
			}
			widgetIcon(iconName, 18, iconColor).Style(s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Row().Style(s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Gap(6)).Children(func() {
					titleAttrs := []s.Attr{s.FontSize(fsBody), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)}
					if !active {
						titleAttrs = append(titleAttrs, s.TextColor(p.muted))
					}
					ui.Text(a.scriptDisplayName(sc)).Style(titleAttrs...)
					if sc.SBAPackage != "" {
						chip("SBA", p.accent, p.accentSoft)
					}
					if !active {
						chip(tr("已停用"), p.muted, p.chip)
					}
					if isDataOnly {
						chip(tr("纯数据"), p.accent, p.accentSoft)
					}
					if a.componentSurfaceOn(sc, "home") && a.componentSurfaceReason(sc, "home") == "" {
						chip(tr("首页"), p.down, p.down.Alpha(0.11))
					}
					if a.componentSurfaceOn(sc, "menubar") && a.componentSurfaceReason(sc, "menubar") == "" {
						chip(tr("菜单栏"), p.accent, p.accentSoft)
					}
				})
				noteColor := p.muted
				if !a.supported(sc) {
					noteColor = p.warn
				}
				ui.Text(a.scriptNote(sc)).Style(s.FontSize(fsTiny), s.TextColor(noteColor), s.NoWrap(true))
			})
		})
		row.OnClick(func() {
			a.router.Push(componentEditorURL(sc.ID, ""))
		})
		moreTip := fmt.Sprintf(tr("更多操作：%s"), a.scriptDisplayName(sc))
		moreBtn := ui.ButtonBase().Key("ecard-more:" + sc.ID).Label(moreTip).Tooltip(moreTip).Style(
			s.Width(30), s.Height(30), s.Radius(radControl), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
		)
		moreBtn.Children(func() {
			ui.Icon(barMoreSVG).Style(s.FontSize(15), s.TextColor(p.muted))
		}).OnClick(func() {
			*moreOpen = !*moreOpen
			moreSig.Set(*moreOpen)
			a.bump()
		})
		ui.PopoverBase(moreBtn, moreSig, func(panel ui.Element) {
			paperPopoverPanel(p, panel, 216).Children(func() {
				a.renderEditorCardMenuItems(p, sc, marketByID, installedByComm, func() {
					*moreOpen = false
					moreSig.Set(false)
				})
			})
		})
	})
}

// deleteButton is Delete, which opens the confirmation dialog, when the draft
// can be deleted.
func (a *app) deleteButton() {
	if !a.canDelete(a.draft) {
		return
	}
	btn(tr("删除")).OnClick(func() {
		a.askDelete(a.draft)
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
