package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// componentSurfaceCaps describes the unified surfaces and reliability features
// a component supports, bridging regular JS widgets and .bar components.
type componentSurfaceCaps struct {
	HasCard        bool
	HasMenuBar     bool
	HasLive        bool
	HasInputs      bool
	HasCredentials bool
}

func (a *app) capabilitiesOf(sc store.Script, meta engine.Meta) componentSurfaceCaps {
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		return componentSurfaceCaps{
			HasCard:        true,
			HasMenuBar:     true,
			HasLive:        true,
			HasInputs:      err == nil && len(sp.Inputs) > 0,
			HasCredentials: err == nil && len(sp.Credentials) > 0,
		}
	}
	if sc.IsTable() {
		return componentSurfaceCaps{HasCard: true}
	}
	return componentSurfaceCaps{
		HasCard:        true,
		HasMenuBar:     meta.Menubar,
		HasLive:        meta.Live != nil,
		HasInputs:      len(meta.Vars) > 0 || len(meta.Dims) > 0,
		HasCredentials: len(meta.Credentials) > 0,
	}
}

// menuBarSummary is the normalized, fault-tolerant presentation of a script's
// menu bar state used by both the live OS tray and the editor preview.
type menuBarSummary struct {
	Title         string
	Tooltip       string
	RefreshSec    int
	Mono          bool
	ClickMode     string
	Entries       []engine.MenuEntry
	Degraded      bool
	DegradeReason string
}

// resolveScriptMenuBar normalizes a script's runState into a guaranteed-valid
// menu bar summary so minimal scripts, offline states, and transient errors
// degrade gracefully with reliable fallback titles and recovery actions.
func (a *app) resolveScriptMenuBar(sc store.Script, meta engine.Meta, st *runState) menuBarSummary {
	out := menuBarSummary{
		ClickMode: "panel",
		Mono:      true,
	}
	if st == nil {
		out.Title = "--"
		out.Tooltip = tr(sc.Name)
		out.Degraded = true
		out.DegradeReason = tr("等待运行")
		out.Entries = defaultFallbackMenu(false)
		return out
	}

	out.ClickMode, out.Mono = a.scriptMenuBarKind(sc, st.res)
	if st.res.MenuBar != nil {
		out.Title = strings.TrimSpace(st.res.MenuBar.Title)
		out.Tooltip = strings.TrimSpace(st.res.MenuBar.Tooltip)
		out.RefreshSec = st.res.MenuBar.RefreshSec
	}

	if st.err != nil {
		out.Degraded = true
		out.DegradeReason = st.err.Error()
		if out.Title == "" {
			out.Title = "--"
		}
		if out.Tooltip == "" {
			out.Tooltip = tr(sc.Name) + ": " + st.err.Error()
		}
	} else if st.loading {
		if out.Title == "" {
			out.Title = "…"
		}
		if out.Tooltip == "" {
			out.Tooltip = tr(sc.Name) + " · " + tr("加载中…")
		}
	} else {
		if out.Title == "" {
			if big := strings.TrimSpace(st.res.Big); big != "" {
				out.Title = big
			} else {
				out.Title = tr(sc.Name)
			}
		}
		if out.Title == "--" || strings.TrimSpace(st.res.Big) == "--" {
			out.Degraded = true
			if st.res.Sub != "" {
				out.DegradeReason = st.res.Sub
			}
		}
		if out.Tooltip == "" {
			base := st.res.Title
			if base == "" {
				base = tr(sc.Name)
			}
			if st.res.Sub != "" {
				out.Tooltip = base + " · " + st.res.Sub
			} else {
				out.Tooltip = base
			}
		}
	}

	if len(st.res.Menu) > 0 {
		out.Entries = st.res.Menu
	} else {
		canCopy := !out.Degraded && strings.TrimSpace(st.res.Big) != "" && strings.TrimSpace(st.res.Big) != "--"
		out.Entries = defaultFallbackMenu(canCopy)
	}
	return out
}

func defaultFallbackMenu(canCopy bool) []engine.MenuEntry {
	var out []engine.MenuEntry
	if canCopy {
		out = append(out, engine.MenuEntry{Label: tr("复制读数"), Action: "copy_headline"})
	}
	out = append(out, engine.MenuEntry{Label: tr("立即刷新"), Action: "refresh"})
	return out
}

func formatRefreshCadence(sec int) string {
	if sec <= 0 {
		return ""
	}
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	if sec%60 == 0 {
		return fmt.Sprintf("%dm", sec/60)
	}
	return fmt.Sprintf("%dm%ds", sec/60, sec%60)
}

// renderTrayPreviewBar draws a compact simulated macOS menu bar pill showing
// the live tray icon, title, health dot, and refresh cadence.
func renderTrayPreviewBar(c *ui.Context, p palette, iconName, title, tooltip string, degraded bool, refreshSec int) {
	if strings.TrimSpace(title) == "" {
		title = "--"
	}
	barBG := ui.Hex("#1C1F26")
	barFG := ui.Hex("#F3F4F6")
	barMuted := ui.Hex("#9CA3AF")
	pillBG := ui.Hex("#2B303B")
	if !p.dark {
		barBG = ui.Hex("#E7EAF0")
		barFG = ui.Hex("#18181B")
		barMuted = ui.Hex("#6B7280")
		pillBG = ui.Hex("#FFFFFF")
	}
	dotCol := p.accent
	if degraded {
		dotCol = p.warn
	}

	ui.Row(c).
		FillWidth().
		Height(32).
		Padding(0, 10).
		Radius(10).
		Background(barBG).
		BorderWidth(1).
		BorderColor(p.hairline).
		AlignItems(ui.Center).
		Gap(8).
		Tooltip(tooltip).
		Children(func() {
			ui.Text(c, tr("菜单栏预览")).FontSize(fsTiny).FontWeight(500).TextColor(barMuted)
			ui.Spacer(c)
			if cad := formatRefreshCadence(refreshSec); cad != "" {
				ui.Text(c, cad).FontSize(fsTiny).FontFeatures("tnum").TextColor(barMuted)
			}
			ui.Row(c).
				Height(22).
				Padding(0, 8).
				Radius(6).
				Background(pillBG).
				AlignItems(ui.Center).
				Gap(5).
				Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(dotCol)
					if iconName != "" {
						ui.Icon(c, icon(iconName)).FontSize(12).TextColor(barFG)
					}
					ui.Text(c, title).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(barFG).SingleLine().Ellipsis("…")
				})
		})
}

// renderMenuEntriesPreview shows a compact read-only preview of dropdown menu
// entries declared by a script (or synthesized by resolveScriptMenuBar).
func renderMenuEntriesPreview(c *ui.Context, p palette, entries []engine.MenuEntry) {
	if len(entries) == 0 {
		return
	}
	ui.Column(c).
		FillWidth().
		Padding(10, 12).
		Radius(10).
		Background(p.chip).
		BorderWidth(1).
		BorderColor(p.hairline).
		Gap(4).
		Children(func() {
			ui.Text(c, tr("下拉菜单项")).FontSize(fsTiny).FontWeight(600).TextColor(p.muted)
			for _, it := range entries {
				if it.Separator {
					ui.Box(c).FillWidth().Height(1).Background(p.hairline)
					continue
				}
				if strings.TrimSpace(it.Label) == "" {
					continue
				}
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, it.Label).FontSize(fsTiny).TextColor(p.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					if it.Action != "" {
						ui.Text(c, it.Action).Font("monospace").FontSize(10).TextColor(p.faint).SingleLine()
					}
				})
			}
		})
}
