package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/community"
)

// Advertise the views that actually rendered. Native scripts may return a
// different set after an interaction. Never invent a view by starting another
// provider, or expose the installed component's actions here.
func communityBarOutlets(snap bar.Snapshot) []stageOutlet {
	var out []stageOutlet
	for _, o := range stageOutlets {
		switch o.key {
		case "data":
			continue
		case "menubar":
			if snap.Tray == nil {
				continue
			}
		case "home":
			if snap.Card == nil {
				continue
			}
		case "desktop":
			if snap.Desktop == nil {
				continue
			}
		case "detail":
			if snap.Detail == nil {
				continue
			}
		case "panel":
			if snap.Panel == nil {
				continue
			}
		}
		out = append(out, o)
	}
	return out
}

func selectCommunityOutlet(opts []stageOutlet, selected string, detail community.WidgetDetail) string {
	primary := ""
	if detail.SBA != nil {
		primary = strings.ToLower(detail.SBA.Listing().PrimaryWindow)
	}
	for _, want := range []string{selected, primary, "home", "panel", "detail", "menubar", "desktop"} {
		for _, o := range opts {
			if want == o.key {
				return o.key
			}
		}
	}
	return ""
}

func (a *app) communityBarStage(d community.WidgetDetail, compact bool) {
	inst := a.comm.sandboxBarInst
	if inst == nil {
		hint(tr("正在启动沙箱预览…"))
		return
	}
	th := barThemeFor(a.comm.detailTheme)
	theme := "light"
	if th.Dark {
		theme = "dark"
	}
	inst.SetAppearance(theme, false)
	snap := inst.Snapshot()
	if snap.Error != "" {
		notice(snap.Error, alertWarning)
		return
	}
	opts := communityBarOutlets(snap)
	selected := selectCommunityOutlet(opts, a.comm.detailSurface, d)
	if selected == "" {
		if snap.UpdatedAt.IsZero() {
			hint(tr("正在启动沙箱预览…"))
		} else {
			hint(tr("暂无数据"))
		}
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.Wrap(true)).Children(func() {
		for _, o := range opts {
			previewButton("community-window:", o, o.key == selected, "").OnClick(func() {
				a.comm.detailSurface = o.key
				a.bump()
			})
		}
	})
	h := float32(362)
	if compact {
		h = 304
	}
	switch selected {
	case "detail":
		h = max(400, min(660, a.height-286))
	case "menubar", "panel":
		h = max(h, min(520, barui.PanelSizing(snap).Height+32))
		if selected == "menubar" {
			if snap.Panel == nil {
				h = 108
			} else {
				h += 46
			}
		}
	}
	p := pal()
	bg := p.sidebar
	if th.Dark != p.dark {
		bg = th.SurfaceSubtle
	}
	stage := ui.Column().Key("community-stage:"+selected).Label(tr("组件预览窗口")).Style(s.Width(s.Fill), s.Height(h), s.MinWidth(0), s.Radius(radControl+3), s.Background(bg), s.BorderWidth(1), s.BorderColor(p.hairline), s.Overflow(s.Clip))
	size := stage.Size()
	// Isolate renderer state (scroll, fields, popovers, actions and media)
	// from the live host. A new sandbox owns a new scratch renderer.
	scratch := a.comm.sandboxUI
	sp := a.comm.sandboxBarSpec
	m := componentWindowModel{BarSpec: sp, BarTheme: th, BarSnapshot: snap, BarInstance: inst}
	prefix := "community-preview:" + selected
	stage.Children(func() {
		ui.DynamicOn(func() float32 { return size.Get().Width }, func(width float32) {
			if width <= 0 {
				return
			}
			w := max(1, width-26)
			draw := func(key string, w, h float32) {
				scratch.renderBarProjection(m, key, prefix, w, h, min(238, h), inst.ActionsFor(snap), func() {
					// Preview navigation must not open or change an installed component.
					if a.comm.sandboxBarInst == inst {
						a.comm.detailSurface = "detail"
						a.bump()
					}
				})
			}
			if selected == "detail" {
				ds := barui.DetailSizing(snap, sp)
				scratch.detailPreview(width-2, h-2, ds.Width, ds.Height, func(w, h float32) {
					draw("detail", w, h)
				})
				return
			}
			ui.ScrollView().TrackScroll(scratch.scrollState(prefix)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinHeight(h-2), s.Padding(12), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					switch selected {
					case "menubar":
						t := snap.Tray
						p.dark = th.Dark
						renderTrayPreviewBarWithIcon(p, firstNonEmpty(t.Icon, sp.Icon), t.IconTemplate, firstNonEmpty(t.Title, sp.Title), firstNonEmpty(t.Tooltip, sp.Title), false, 0, scratch.barRenderOptions(prefix, nil, nil))
						if snap.Panel != nil {
							draw("panel", min(w, 440), h-72)
						}
					case "desktop":
						pw := min(w, 338)
						ui.Column().Style(s.Width(pw), s.MinHeight(h-28), s.Background(th.SurfaceCard), s.Radius(radCard), s.BorderWidth(1), s.BorderColor(th.Border), s.Overflow(s.Clip)).Children(func() {
							draw(selected, pw-2, h-30)
						})
					case "home":
						draw(selected, min(w, 404), h-26)
					default:
						draw(selected, min(w, 440), h-26)
					}
				})
			})
		})
	})
}

func sbaWindowLabels(d community.WidgetDetail) string {
	if d.SBA == nil {
		return ""
	}
	var labels []string
	for _, name := range d.SBA.Listing().Windows {
		if out, ok := stageOutletFor(strings.ToLower(name)); ok {
			labels = append(labels, tr(out.label))
		}
	}
	return strings.Join(labels, " · ")
}

func communityKindLabel(w community.Widget) string {
	if w.SBAListing != nil {
		return "SBA"
	}
	switch w.Kind {
	case "bar":
		return ".bar"
	case "table":
		return tr("数据表")
	}
	return ".js"
}

// A table package contains its schema only. It must not be run as JavaScript
// or read any rows from a previously installed version.
func communityTablePreview(detail community.WidgetDetail) {
	tbl, err := community.ReadTableTemplate(detail.Source)
	if err != nil {
		notice(err.Error(), alertWarning)
		return
	}
	p := pal()
	ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Radius(radControl), s.Background(p.sidebar), s.Gap(12)).Children(func() {
		label(tr("数据表"))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, col := range tbl.Columns {
				chip(col, p.text, p.card)
			}
		})
		hint(tr("仅包含列模板，安装后可填写数据。"))
	})
}

func communityPlacementLabel(detail community.WidgetDetail) string {
	m := detail.Manifest
	if detail.SBA != nil && (detail.SBA.Definition.Unified() || detail.SBA.Definition.Provider.Adapter == "model-js") {
		if detail.SBA.Definition.Unified() && detail.SBA.Definition.WindowSet().Allows("home") {
			return tr("首页卡片看板")
		}
		windows := detail.SBA.Definition.WindowSet()
		if !isMobile() && windows.Allows("menuBar") {
			return tr("系统顶部菜单栏")
		}
		if windows.Allows("home") {
			return tr("首页卡片看板")
		}
		return tr("组件")
	}
	if m.Kind == "bar" || bar.IsBarSource(detail.Source) || m.MenuOnly {
		if isMobile() {
			return tr("首页卡片看板")
		}
		return tr("系统顶部菜单栏")
	}
	return tr("首页卡片看板")
}
