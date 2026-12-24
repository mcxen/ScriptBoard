package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func cookieCredential(specs []cred.Spec) (string, bool) {
	for _, spec := range specs {
		if spec.Normalized().Type == cred.TypeCookie || strings.EqualFold(spec.HeaderName, "Cookie") {
			return spec.Origin, true
		}
	}
	return "", false
}

func barCookieTarget(sp bar.Spec) (string, bool) {
	target, credential := cookieCredential(sp.Credentials)
	if target == "" && len(sp.CookieDomains) > 0 {
		target = strings.TrimPrefix(sp.CookieDomains[0], ".")
		if !strings.Contains(target, "://") {
			target = "https://" + target
		}
	}
	if target == "" && len(sp.Permissions) > 0 {
		target = sp.Permissions[0]
	}
	usesCookies := sp.CookiePerm || len(sp.CookieDomains) > 0 || credential ||
		slices.Contains(sp.ScriptAPIs, "cookies") || strings.Contains(sp.Script, "$metrix.cookies")
	return strings.Replace(target, "*.", "", 1), usesCookies
}

func hasCookieHeader(headers map[string]string) bool {
	for name := range headers {
		if strings.EqualFold(strings.TrimSpace(name), "Cookie") {
			return true
		}
	}
	return false
}

func scriptCookieTarget(meta engine.Meta) (string, bool) {
	target, credential := cookieCredential(meta.Credentials)
	for _, name := range slices.Sorted(maps.Keys(meta.Sources)) {
		source := meta.Sources[name]
		if target == "" {
			target = strings.TrimSpace(source.URL)
		}
		if hasCookieHeader(source.Headers) || hasCookieHeader(meta.SourceHeaders[name]) {
			return source.URL, true
		}
		for _, fallback := range source.Fallbacks {
			if hasCookieHeader(fallback.Headers) {
				return fallback.URL, true
			}
		}
	}
	return target, meta.CookieSession || credential
}

// componentSurfaceCaps describes the unified surfaces and reliability features
// a component supports, bridging regular JS widgets and .bar components.
type componentSurfaceCaps struct {
	HasCard        bool
	HasMenuBar     bool
	HasDetail      bool
	DetailMode     string // "custom" | "panel-fallback" | "data-only" | "card-only"
	DetailLayout   string // "centered" | "split" | "full"
	HasLive        bool
	HasInputs      bool
	HasCredentials bool
}

func (a *app) barDetailInfo(sc store.Script) (hasDetail bool, mode, layout string) {
	if _, hasUI, isDataOnly := a.scriptDataCap(sc); isDataOnly && !hasUI {
		return false, "data-only", ""
	}
	if !sc.IsBar() {
		return true, "custom", "full"
	}
	sp, err := a.barSpecOf(sc)
	if err == nil {
		layout = sp.DetailLayout
		if sp.HasDeclaredDetail() {
			hasDetail = true
		}
	}
	if inst := a.barInsts[sc.ID]; inst != nil {
		snap := inst.Snapshot()
		if snap.Detail != nil {
			hasDetail = true
			if layout == "" {
				layout = barui.DetailSizing(snap, sp).Layout
			}
		}
		if hasDetail {
			if layout == "" {
				layout = "centered"
			}
			return true, "custom", layout
		}
		if snap.Panel != nil {
			return false, "panel-fallback", ""
		}
		if snap.Card != nil && !sp.DeclaresSurface("panel") {
			return false, "card-only", ""
		}
	}
	if hasDetail {
		if layout == "" {
			layout = "centered"
		}
		return true, "custom", layout
	}
	if err == nil && sp.MenuOnly {
		return false, "panel-fallback", ""
	}
	if err == nil && sp.DeclaresSurface("card") && !sp.DeclaresSurface("panel") && len(sp.Surfaces) > 0 {
		return false, "card-only", ""
	}
	return false, "panel-fallback", ""
}

func (a *app) detailEntryButton(keyPrefix string, sc store.Script) {
	hasDetail, mode, _ := a.barDetailInfo(sc)
	if mode == "data-only" || mode == "card-only" {
		return
	}
	if hasDetail {
		toolbarIconBtn(keyPrefix+":"+sc.ID, "maximize-2", tr("打开详情页"), false, false).OnClick(func() {
			a.router.Push("/full/" + sc.ID)
		})
		return
	}
	toolbarIconBtn(keyPrefix+":"+sc.ID, "panel-top", tr("放大面板（未提供自定义详情页）"), false, false).OnClick(func() {
		a.router.Push("/full/" + sc.ID)
	})
}

func (a *app) capabilitiesOf(sc store.Script, meta engine.Meta) componentSurfaceCaps {
	hasDetail, detailMode, detailLayout := a.barDetailInfo(sc)
	if sc.IsBar() {
		sp, err := a.barSpecOf(sc)
		return componentSurfaceCaps{
			HasCard:        a.supportsCard(sc),
			HasMenuBar:     !isMobile() && a.supported(sc),
			HasDetail:      hasDetail,
			DetailMode:     detailMode,
			DetailLayout:   detailLayout,
			HasLive:        true,
			HasInputs:      err == nil && len(sp.Inputs) > 0,
			HasCredentials: err == nil && len(sp.Credentials) > 0,
		}
	}
	if sc.IsTable() {
		return componentSurfaceCaps{HasCard: true, HasDetail: true, DetailMode: "custom", DetailLayout: "full"}
	}
	return componentSurfaceCaps{
		HasCard:        a.supportsCard(sc),
		HasMenuBar:     meta.Menubar && !isMobile() && a.supported(sc),
		HasDetail:      hasDetail,
		DetailMode:     detailMode,
		DetailLayout:   detailLayout,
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
	out.Title, out.Tooltip = menuBarText(sc, st)
	if st.res.MenuBar != nil {
		out.RefreshSec = st.res.MenuBar.RefreshSec
	}
	if st.err != nil {
		out.Degraded = true
		out.DegradeReason = st.err.Error()
	} else if !st.loading && (out.Title == "--" || strings.TrimSpace(st.res.Big) == "--") {
		out.Degraded = true
		out.DegradeReason = st.res.Sub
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
func renderTrayPreviewBar(p palette, iconName, title, tooltip string, degraded bool, refreshSec int) {
	renderTrayPreviewBarWithIcon(p, iconName, true, title, tooltip, degraded, refreshSec, barui.RenderOptions{})
}

func renderTrayPreviewBarWithIcon(p palette, iconSpec string, isTemplate bool, title, tooltip string, degraded bool, refreshSec int, imgOpts barui.RenderOptions) {
	if strings.TrimSpace(title) == "" {
		title = "--"
	}
	barBG := s.Hex("#1C1F26")
	barFG := s.Hex("#F3F4F6")
	barMuted := s.Hex("#9CA3AF")
	pillBG := s.Hex("#2B303B")
	if !p.dark {
		barBG = s.Hex("#E7EAF0")
		barFG = s.Hex("#18181B")
		barMuted = s.Hex("#6B7280")
		pillBG = s.Hex("#FFFFFF")
	}
	dotCol := p.accent
	if degraded {
		dotCol = p.warn
	}

	ui.Row().
		Style(s.Width(s.Fill), s.Height(32), s.Padding(0, 10), s.Radius(10), s.Background(barBG), s.BorderWidth(1), s.BorderColor(p.hairline), s.Align(s.Center), s.Gap(8)).
		Tooltip(tooltip).
		Children(func() {
			ui.Text(tr("菜单栏预览")).Style(s.FontSize(fsTiny), s.FontWeight(500), s.TextColor(barMuted))
			ui.Spacer()
			if cad := formatRefreshCadence(refreshSec); cad != "" {
				ui.Text(cad).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(barMuted))
			}
			ui.Row().
				Style(s.Height(22), s.Padding(0, 8), s.Radius(6), s.Background(pillBG), s.Align(s.Center), s.Gap(5)).
				Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dotCol))
					if strings.TrimSpace(iconSpec) != "" {
						barui.RenderTrayIconInline(iconSpec, isTemplate, 12, barFG, func(name string) *ui.SVG {
							return icon(barIconName(name))
						}, imgOpts)
					}
					ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(barFG), s.SingleLine(true), s.Ellipsis("…"))
				})
		})
}

// renderMenuEntriesPreview shows a compact read-only preview of dropdown menu
// entries declared by a script (or synthesized by resolveScriptMenuBar).
func renderMenuEntriesPreview(p palette, entries []engine.MenuEntry) {
	if len(entries) == 0 {
		return
	}
	ui.Column().
		Style(s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.Background(p.chip), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(4)).
		Children(func() {
			ui.Text(tr("下拉菜单项")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.muted))
			for _, it := range entries {
				if it.Separator {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
					continue
				}
				if strings.TrimSpace(it.Label) == "" {
					continue
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Text(it.Label).Style(s.FontSize(fsTiny), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
					if it.Action != "" {
						ui.Text(it.Action).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(p.faint), s.SingleLine(true))
					}
				})
			}
		})
}
