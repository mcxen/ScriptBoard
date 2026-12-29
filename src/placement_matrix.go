package main

import (
	"cmp"
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/store"
)

type placementColumn struct{ surface, label string }

var placementColumns = []placementColumn{
	{"master", "总开关"}, {"home", "首页"}, {"menubar", "菜单栏"}, {"desktop", "桌面"}, {"dock", "停靠区"},
}

func (a *app) placementMatrix(filtered []store.Script, narrow bool) {
	p := pal()
	columns := placementColumns
	order := map[string]int{}
	if isMobile() {
		// Don't offer OS-tray, floating-window or dock buttons on a phone.
		columns = columns[:2]
		narrow = true
		hint(tr("手机上可设置总开关和首页；菜单栏、桌面悬浮窗和停靠区仅限电脑。"))
	} else {
		for i, sc := range a.orderedMenuComponents() {
			order[sc.ID] = i + 1
		}
		hint(tr("菜单栏组件按实际顺序排在前面。用箭头排序，点组件名或位置旁的箭头打开配置。"))
	}
	if len(filtered) == 0 {
		empty("search", tr("没有匹配的组件"), tr("试试其他名称或筛选条件"))
		return
	}
	// Keep the unpinned entries in the existing directory order. Reordering
	// always acts on the full menu, even while this directory is filtered.
	rows := slices.Clone(filtered)
	slices.SortStableFunc(rows, func(a, b store.Script) int {
		i, j := order[a.ID], order[b.ID]
		if i == 0 {
			i = len(order) + 1
		}
		if j == 0 {
			j = len(order) + 1
		}
		return cmp.Compare(i, j)
	})
	if narrow {
		ui.Column().Key("placement-matrix").Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, sc := range rows {
				sc := sc
				card().Key("matrix-row:"+sc.ID).OnClick(func() { a.router.Push(componentEditorURL(sc.ID, "")) }).Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(6)).Children(func() {
					a.matrixComponentButton(sc)
					for _, col := range columns {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinHeight(42)).Children(func() {
							ui.Text(tr(col.label)).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Grow(1), s.MinWidth(0))
							a.matrixCell(p, sc, col, order[sc.ID], len(order), true)
						})
					}
				})
			}
		})
		return
	}
	group := card().Key("placement-matrix").Role(ui.RoleTable).Label(tr("投放矩阵")).
		RowCount(len(rows)+1).ColumnCount(len(columns)+1).Style(s.Width(s.Fill), s.Padding(0), s.Gap(0))
	group.Children(func() {
		ui.Row().Role(ui.RoleRow).RowIndex(1).Style(s.Width(s.Fill), s.Align(s.Center), s.Background(p.chip), s.Padding(8, 12), s.Gap(8)).Children(func() {
			for idx, col := range append([]placementColumn{{"", "组件"}}, columns...) {
				ui.Text(tr(col.label)).Role(ui.RoleColumnHeader).ColumnIndex(idx+1).Style(matrixColumnWidth(idx), s.FontSize(fsTiny), s.FontWeight(650), s.TextColor(p.muted), s.Wrap(true))
			}
		})
		for idx, sc := range rows {
			idx, sc := idx, sc
			ui.Row().Key("matrix-row:"+sc.ID).Role(ui.RoleRow).RowIndex(idx+2).OnClick(func() { a.router.Push(componentEditorURL(sc.ID, "")) }).Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 12), s.Gap(8), s.BorderColor(p.hairline), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Column().Role(ui.RoleCell).ColumnIndex(1).Style(matrixColumnWidth(0)).Children(func() { a.matrixComponentButton(sc) })
				for i, col := range columns {
					cell := ui.Column().Role(ui.RoleCell).ColumnIndex(i + 2)
					if col.surface != "master" {
						cell.OnClick(func() { a.router.Push(componentEditorURL(sc.ID, col.surface)) })
					}
					cell.Style(matrixColumnWidth(i+1), s.Gap(2), s.Align(s.Start)).Children(func() { a.matrixCell(p, sc, col, order[sc.ID], len(order), false) })
				}
			})
		}
	})
}

func matrixColumnWidth(i int) s.Attr {
	var weight float32 = 1
	if i == 0 {
		weight = 1.9
	}
	if i == 3 {
		weight = 1.2
	}
	return s.Of(s.Grow(weight), s.Shrink(1), s.Basis(0), s.MinWidth(0))
}

func (a *app) matrixComponentButton(sc store.Script) {
	p := pal()
	name := a.scriptDisplayName(sc)
	b := ui.ButtonBase().Key("matrix-open:"+sc.ID).Label(name).Tooltip(name).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.MinHeight(30), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)))
	b.OnClick(func() { a.router.Push(componentEditorURL(sc.ID, "")) }).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(name).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
			subtitle := sc.ID
			if !a.componentSurfaceOn(sc, "master") {
				subtitle = tr("已停用") + " · " + subtitle
			}
			ui.Text(subtitle).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
		})
		buttonIcon(b, "chevron-right", 12, p.muted)
	})
}

func (a *app) matrixCell(p palette, sc store.Script, col placementColumn, position, count int, narrow bool) {
	name := a.scriptDisplayName(sc)
	key := "matrix:" + sc.ID + ":" + col.surface
	location := tr(col.label)
	if reason := a.componentSurfaceReason(sc, col.surface); reason != "" {
		// A missing surface has no switch. Its reason still leads to the
		// read-only inspector, so a keyboard/touch user can inspect the limitation.
		tip := fmt.Sprintf(tr("配置%s：%s"), location, name)
		ui.ButtonBase().Key(key+":reason").Label(tip+" · "+reason).Tooltip(reason).
			Style(s.MinWidth(0), s.Cursor(s.CursorPointer), s.Align(s.Start)).
			OnClick(func() { a.router.Push(componentEditorURL(sc.ID, col.surface)) }).Children(func() {
			ui.Text(reason).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Wrap(true))
		})
		return
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
		checked := a.componentSurfaceOn(sc, col.surface)
		title := name + " · " + location
		b := sw(&checked, func() { a.setComponentSurface(sc, col.surface, checked) }).Key(key).Label(title).Tooltip(title)
		if isMac() {
			b.Role(ui.RoleCheckBox).Checked(checked)
		}
		if col.surface != "master" {
			tip := fmt.Sprintf(tr("配置%s：%s"), location, name)
			btn := actionIcon(icon("chevron-right"), tip, false).Key(key + ":open")
			if narrow {
				btn.Style(s.Width(40), s.Height(40))
			}
			btn.OnClick(func() { a.router.Push(componentEditorURL(sc.ID, col.surface)) })
		}
	})
	if col.surface == "menubar" && position > 0 {
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			ui.Textf("%d", position).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.FontFeatures("tnum"))
			for _, step := range []struct {
				delta     int
				icon, tip string
				disabled  bool
			}{
				{-1, "chevron-up", "上移菜单项：%s", position == 1},
				{1, "chevron-down", "下移菜单项：%s", position == count},
			} {
				tip := fmt.Sprintf(tr(step.tip), name)
				b := actionIcon(icon(step.icon), tip, false).Disabled(step.disabled)
				if narrow {
					b.Style(s.Width(40), s.Height(40))
				} else {
					b.Style(s.Width(23), s.Height(23))
				}
				b.OnClick(func() { a.moveMenuComponent(sc.ID, step.delta) })
			}
		})
	}
}
