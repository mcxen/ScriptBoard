package main

import (
	"encoding/json"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

func (a *app) hasDataDetail(sc store.Script) bool {
	decl, _, _ := a.scriptDataCap(sc)
	return decl != nil && len(decl.Operations) > 0
}

func recordDetailField(p palette, title, value string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
		ui.Text(title).Style(s.Width(s.Percent(30)), s.MaxWidth(160), s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true))
		ui.Text(firstNonEmpty(value, "—")).Style(s.Grow(1), s.MinWidth(0), s.FontFeatures("tnum"), s.FontSize(fsSmall), s.TextColor(p.text), s.Wrap(true), s.LineHeight(1.4))
	})
}

func (a *app) openDataDetail(id string) {
	a.homePreviewID = ""
	a.router.Push("/full/" + id + "/data")
	a.bump()
}

func (a *app) dataDetailMenuItem(sc store.Script, closeMenu func()) {
	if a.hasDataDetail(sc) {
		paperMenuRow("", lucideDatabase(), tr("数据详情"), false, false).OnClick(func() {
			closeMenu()
			a.openDataDetail(sc.ID)
		})
	}
}

func (a *app) dataDetailButton(sc store.Script) {
	if a.hasDataDetail(sc) {
		paperToolbarBtn(tr("数据详情"), false).Key("data-detail:" + sc.ID).OnClick(func() {
			a.openDataDetail(sc.ID)
		})
	}
}

func (a *app) previewDataButton(sc store.Script) {
	if a.hasDataDetail(sc) {
		topBarSVGIconBtn("preview-data:"+sc.ID, lucideDatabase(), tr("数据详情"), false, false).OnClick(func() {
			a.openDataDetail(sc.ID)
		})
	}
}

func (a *app) dataDetailTopBar(p palette, sc store.Script) {
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.BackButton(a.router)
		ui.Icon(lucideDatabase()).Style(s.FontSize(14), s.TextColor(p.muted), s.NoShrink(true))
		ui.Text(a.scriptDisplayName(sc)).Style(s.FontSize(13.5), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		ui.Text(tr("数据详情")).Style(s.FontSize(fsCaption), s.TextColor(p.muted), s.NoShrink(true))
		ui.Spacer()
		paperToolbarBtn(tr("编辑"), false).OnClick(func() { a.router.Push("/edit/" + sc.ID) })
	})
}

func (a *app) dataDetailPage(id string, compact bool) {
	a.pageFullTracked("full:data:"+id, compact, func() {
		ui.Dynamic(func() {
			a.trackUI()
			sc, ok := a.store.Script(id)
			if !ok {
				subheader(a, tr("没有这个脚本"), "", nil)
				return
			}
			if compact {
				subheader(a, a.scriptDisplayName(sc), tr("数据详情"), func() {
					actionIcon(icon("pencil-line"), tr("编辑"), false).OnClick(func() { a.router.Push("/edit/" + id) })
				})
			}
			decl, _, _ := a.scriptDataCap(sc)
			if decl == nil || len(decl.Operations) == 0 {
				empty("database", tr("暂无数据操作"), "")
				return
			}
			a.fabricStage(pal(), sc, decl, compact, true)
		})
	})
}

func (a *app) operationDetailHeader(sc store.Script, component, operation string, spec fabric.OperationSpec, snap fabric.OperationSnapshot, busy bool) {
	p := pal()
	ctx := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(12), s.Padding(14, 16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(140), s.Gap(4)).Children(func() {
			reference := component + "." + operation
			description := strings.TrimSpace(spec.Description)
			ui.Text(firstNonEmpty(description, reference)).Style(s.FontSize(fsBody), s.FontWeight(600), s.FontFeatures("tnum"), s.Wrap(true))
			if description != "" {
				ui.Text(reference).Style(s.FontSize(fsSmall), s.FontFeatures("tnum"), s.TextColor(p.muted), s.Wrap(true))
			}
			if !snap.FetchedAt.IsZero() {
				ui.Text(tr("数据时间")+" · "+fmtTime(snap.FetchedAt.UnixMilli())).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.FontFeatures("tnum"))
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			if snap.Data != nil && snap.Error == nil {
				btn(tr("复制 JSON")).OnClick(func() {
					data, err := json.MarshalIndent(snap.Data, "", "  ")
					if err != nil {
						ctx.Toast(err.Error())
						return
					}
					copyText(string(data))
					ctx.Toast(tr("已复制 JSON"))
				})
			}
			if spec.IsWrite() {
				chip(tr("手动写操作"), p.accent, p.chip).Style(s.NoShrink(true))
			} else if !busy && len(spec.InputFields) == 0 {
				btn(tr("运行并缓存")).Key("data-run:" + sc.ID).OnClick(func() {
					a.invokeFabricOpAsync(sc, component, operation, true)
				})
			}
		})
	})
}
