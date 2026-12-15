package main

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

// barTheme carries resolved colors for rendering a .bar virtual DOM tree in
// Auto, Light, or Dark preview/display mode.
type barTheme struct {
	dark           bool
	surface        style.Color
	surfaceHover   style.Color
	surfacePressed style.Color
	text           style.Color
	textMuted      style.Color
	accent         style.Color
	warning        style.Color
	danger         style.Color
	success        style.Color
	border         style.Color
}

const (
	barThemeAuto  = 0
	barThemeLight = 1
	barThemeDark  = 2
)

func barThemeFor(mode int) barTheme {
	dark := pal().dark
	switch mode {
	case barThemeLight:
		dark = false
	case barThemeDark:
		dark = true
	}
	t := barui.ThemeFor(dark, false)
	return barTheme{
		dark:           t.Dark,
		surface:        t.Surface,
		surfaceHover:   t.SurfaceHover,
		surfacePressed: t.SurfacePressed,
		text:           t.Text,
		textMuted:      t.TextMuted,
		accent:         t.Accent,
		warning:        t.Warning,
		danger:         t.Danger,
		success:        t.Success,
		border:         t.Border,
	}
}

func (th barTheme) toBarUI(vibrancy bool) barui.Theme {
	out := barui.ThemeFor(th.dark, vibrancy)
	out.Surface = th.surface
	if !vibrancy {
		out.SurfaceHover = th.surfaceHover
		out.SurfacePressed = th.surfacePressed
		out.Border = th.border
	}
	out.Text = th.text
	out.TextMuted = th.textMuted
	out.Accent = th.accent
	out.Warning = th.warning
	out.Danger = th.danger
	out.Success = th.success
	return out
}

func (th barTheme) color(name string, fallback style.Color) style.Color {
	return th.toBarUI(false).Color(name, fallback)
}

func (a *app) barImageCacheDir() string {
	if a == nil || a.dataDir == "" {
		return ""
	}
	return filepath.Join(a.dataDir, "cache", "bar-images")
}

func (a *app) barRenderPanel(snap bar.Snapshot, th barTheme, width float32, material string, scrollPrefix string, onAction func(string), onActionArg func(string, any)) ui.Element {
	return a.barRenderPanelSized(snap, th, width, 0, false, material, scrollPrefix, onAction, onActionArg)
}

// barRenderPanelSized renders a panel into a card of an explicit height. A
// stable panel keeps that height across refreshes and scrolls its overflow.
func (a *app) barRenderPanelSized(snap bar.Snapshot, th barTheme, width, height float32, stable bool, material string, scrollPrefix string, onAction func(string), onActionArg func(string, any)) ui.Element {
	reqW := float32(0)
	if width != 300 && width > 0 {
		reqW = width
	}
	var scrollFn func(string) *ui.ScrollState
	if a != nil && scrollPrefix != "" {
		scrollFn = func(k string) *ui.ScrollState {
			return a.scrollState(scrollPrefix + ":" + k)
		}
	}
	opts := barui.RenderOptions{
		Width:         reqW,
		PanelHeight:   height,
		StableSize:    stable,
		KeyPrefix:     scrollPrefix,
		PageKey:       barui.PanelPageKey(snap),
		Material:      material,
		LoadingText:   tr("加载中…"),
		IconLookup:    icon,
		OnAction:      onAction,
		OnActionArg:   onActionArg,
		ScrollState:   scrollFn,
		ImageCacheDir: a.barImageCacheDir(),
	}
	if a != nil {
		opts.ImageClient = a.client
		opts.Offline = a.set.Offline
	}
	return barui.RenderPanel(snap, th.toBarUI(false), opts)
}

func (a *app) barRenderNode(n *bar.Node, th barTheme, vibrancy bool, scrollPrefix string, onAction func(string), onActionArg func(string, any)) {
	var scrollFn func(string) *ui.ScrollState
	if a != nil && scrollPrefix != "" {
		scrollFn = func(k string) *ui.ScrollState {
			return a.scrollState(scrollPrefix + ":" + k)
		}
	}
	opts := barui.RenderOptions{
		KeyPrefix:     scrollPrefix,
		PageKey:       barui.NodePageKey(n),
		LoadingText:   tr("加载中…"),
		IconLookup:    icon,
		OnAction:      onAction,
		OnActionArg:   onActionArg,
		ScrollState:   scrollFn,
		ImageCacheDir: a.barImageCacheDir(),
	}
	if a != nil {
		opts.ImageClient = a.client
		opts.Offline = a.set.Offline
	}
	barui.RenderNode(n, th.toBarUI(vibrancy), opts)
}

// renderBarPanel paints a .bar Snapshot panel inside a rounded card matching
// the Metrix.Bar floating panel / preview appearance.
func renderBarPanel(snap bar.Snapshot, th barTheme, width float32, onAction func(string)) ui.Element {
	return renderBarPanelInteractive(snap, th, width, "", onAction, nil)
}

func renderBarPanelInteractive(snap bar.Snapshot, th barTheme, width float32, material string, onAction func(string), onActionArg func(string, any)) ui.Element {
	return renderBarPanelTracked(snap, th, width, material, nil, onAction, onActionArg)
}

func renderBarPanelTracked(snap bar.Snapshot, th barTheme, width float32, material string, scrollState func(string) *ui.ScrollState, onAction func(string), onActionArg func(string, any)) ui.Element {
	reqW := float32(0)
	if width != 300 && width > 0 {
		reqW = width
	}
	return barui.RenderPanel(snap, th.toBarUI(false), barui.RenderOptions{
		Width:       reqW,
		PageKey:     barui.PanelPageKey(snap),
		Material:    material,
		LoadingText: tr("加载中…"),
		IconLookup:  icon,
		OnAction:    onAction,
		OnActionArg: onActionArg,
		ScrollState: scrollState,
	})
}

func renderBarNode(n *bar.Node, th barTheme, onAction func(string)) {
	renderBarNodeInteractive(n, th, false, onAction, nil)
}

func renderBarNodeInteractive(n *bar.Node, th barTheme, vibrancy bool, onAction func(string), onActionArg func(string, any)) {
	renderBarNodeTracked(n, th, vibrancy, nil, onAction, onActionArg)
}

func renderBarNodeTracked(n *bar.Node, th barTheme, vibrancy bool, scrollState func(string) *ui.ScrollState, onAction func(string), onActionArg func(string, any)) {
	barui.RenderNode(n, th.toBarUI(vibrancy), barui.RenderOptions{
		PageKey:     barui.NodePageKey(n),
		LoadingText: tr("加载中…"),
		IconLookup:  icon,
		OnAction:    onAction,
		OnActionArg: onActionArg,
		ScrollState: scrollState,
	})
}

func propFloat(m map[string]any, key string) (float32, bool) {
	return barui.PropFloat(m, key)
}

func propFloatSlice(m map[string]any, key string) ([]float32, bool) {
	return barui.PropFloatSlice(m, key)
}

func propString(m map[string]any, key string) (string, bool) {
	return barui.PropString(m, key)
}

func parseShortcutSpec(s string) (ui.Modifiers, ui.Key, bool) {
	parts := strings.Split(s, "+")
	if len(parts) == 0 {
		return 0, 0, false
	}
	var mod ui.Modifiers
	for i := 0; i < len(parts)-1; i++ {
		switch strings.ToLower(strings.TrimSpace(parts[i])) {
		case "cmdorctrl", "cmd", "ctrl", "meta", "super":
			mod |= ui.Cmd
		case "alt", "opt", "option":
			mod |= ui.Alt
		case "shift":
			mod |= ui.Shift
		}
	}
	k := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	if len(k) == 1 && k[0] >= 'A' && k[0] <= 'Z' {
		return mod, ui.KeyA + ui.Key(k[0]-'A'), true
	}
	return 0, 0, false
}

func formatShortcutDisplay(s string) string {
	_ = strconv.Itoa(0)
	return s
}
