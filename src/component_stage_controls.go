package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

// Preview formats and deployment targets are independent. A desktop or tray
// host may supply a custom rendering, but it isn't an extra format tab.
// Read the current instance only. Never start a runtime to populate the bar.
func (a *app) stageEffects(sc store.Script) [3]bool {
	card := a.componentSurfaceReason(sc, "home") == ""
	panel := a.componentSurfaceReason(sc, "panel") == ""
	detail := a.componentSurfaceReason(sc, "detail") == ""
	if sc.IsBar() {
		sp, _ := a.barSpecOf(sc)
		customCard, customDetail := sp.DeclaresSurface("card"), sp.HasDeclaredDetail()
		if inst := a.barStageInst(sc); inst != nil {
			snap := inst.Snapshot()
			customCard = customCard || snap.Card != nil
			customDetail = customDetail || snap.Detail != nil
			if snap.Card != nil && snap.Panel == nil && !sp.DeclaresSurface("panel") {
				panel = false
			}
		}
		// Home can host a panel and the full window can enlarge one. Keep
		// both host capabilities, but don't repeat that panel as two tabs.
		card = card && (customCard || !panel)
		detail = detail && customDetail
	}
	return [3]bool{card, panel, detail}
}

func (a *app) stageEffectSelector(sc store.Script, surface string, visual bool) {
	ui.DynamicOn(func() [3]bool {
		if sc.IsBar() {
			a.trackBarComponentUI(sc.ID)
			if a.draftHasLocalEdits() {
				_ = a.ensureBarItemRev(draftKey).Get()
			}
		}
		if visual {
			a.trackUI()
			return a.stageEffects(a.draft)
		}
		return a.stageEffects(sc)
	}, func(available [3]bool) {
		selected := surface
		switch surface {
		case "desktop":
			selected = "home"
		case "menubar":
			selected = "panel"
		}
		if selected == "home" && !available[0] || selected == "detail" && !available[2] {
			selected = "panel"
		}
		for i, key := range []string{"home", "panel", "detail"} {
			if available[i] {
				out, _ := stageOutletFor(key)
				a.stagePreviewButton(out, selected, visual)
			}
		}
	})
}

func (a *app) stagePreviewButton(out stageOutlet, selected string, visual bool) {
	title := tr(out.label)
	b := previewButtonTitle("stage-node:", out, title, out.key == selected, "")
	if a.stage.pendingFocus == out.key {
		b.AutoFocus(ui.FocusOptions{PreventScroll: true})
		a.stage.pendingFocus = ""
	}
	b.OnClick(func() {
		if visual {
			a.stage.lastSurface, a.stage.pendingFocus = out.key, out.key
			a.bump()
			return
		}
		a.showStageSurface(out.key)
	})
}

// Opening a host's settings is deliberately separate from switching it on.
// This keeps desktop sizing, tray click behaviour and custom windows reachable
// without presenting them as additional Card / Panel / Detail tabs.
func (a *app) stagePlacementRows(sc store.Script, surface string) {
	if _, _, pure := a.scriptDataCap(sc); pure {
		return
	}
	p := pal()
	menuOnly := a.specOf(sc).MenuOnly
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		for _, out := range stageOutlets {
			if !stageCanShow(out.key) || !sc.SBAWindows.Allows(out.key) || menuOnly && out.key != "menubar" {
				continue
			}
			reason := a.componentSurfaceReason(sc, out.key)
			title := tr(out.label)
			visibility := fmt.Sprintf(tr("显示位置：%s"), title)
			if reason != "" {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 0, 4, 8)).Children(func() {
					ui.Text(title).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.MinWidth(0), s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
					ui.Text(reason).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.MinWidth(0), s.Shrink(1), s.Wrap(true))
					a.stageVisibility(sc, out.key, visibility, false)
				})
				continue
			}
			active := surface == out.key
			enabled := a.componentSurfaceOn(sc, out.key)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				tip := fmt.Sprintf(tr("位置设置：%s"), title)
				b := ui.ButtonBase().Key("stage-placement:"+out.key).Label(tip).Tooltip(tip).
					Role(ui.RoleToggleButton).Checked(active).
					Style(s.Grow(1), s.MinWidth(0), s.Height(32), s.Padding(0, 8), s.Gap(8), s.Align(s.Center),
						s.Radius(radControl), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)))
				fg, txtCol := p.muted, p.muted
				if enabled {
					fg, txtCol = p.accent, p.text
				}
				if active {
					b.Style(s.Background(p.chip))
					txtCol = p.text
				}
				if a.stage.pendingFocus == "placement:"+out.key {
					b.AutoFocus(ui.FocusOptions{PreventScroll: true})
					a.stage.pendingFocus = ""
				}
				b.Children(func() {
					ic := icon(out.icon)
					switch out.key {
					case "menubar":
						ic = barMenuBarSVG
					case "desktop":
						ic = barDisplaySVG
					}
					ui.Icon(ic).Style(s.FontSize(14), s.TextColor(fg))
					ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(txtCol), s.SingleLine(true), s.Ellipsis("…"))
					ui.Icon(icon("chevron-right")).Style(s.FontSize(12), s.TextColor(p.faint))
				}).OnClick(func() {
					a.showStageSurface(out.key)
					a.stage.pendingFocus = "placement:" + out.key
				})
				a.stageVisibility(sc, out.key, visibility, true)
			})
		}
	})
}
