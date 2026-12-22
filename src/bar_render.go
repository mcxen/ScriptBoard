package main

import (
	"math"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

const (
	barThemeAuto = iota
	barThemeLight
	barThemeDark
)

func barThemeFor(mode int) barui.Theme {
	dark := pal().dark
	switch mode {
	case barThemeLight:
		dark = false
	case barThemeDark:
		dark = true
	}
	return barui.ThemeFor(dark, false)
}

func (a *app) barImageCacheDir() string {
	if a == nil || a.dataDir == "" {
		return ""
	}
	return filepath.Join(a.dataDir, "cache", "bar-images")
}

func (a *app) barRenderOptions(prefix string, node *bar.Node, action func(string, any)) barui.RenderOptions {
	opts := barui.RenderOptions{
		KeyPrefix:     prefix,
		PageKey:       barui.NodePageKey(node),
		Lang:          a.set.Lang,
		LoadingText:   tr("加载中…"),
		IconLookup:    icon,
		OnActionArg:   action,
		ImageClient:   a.client,
		ImageCacheDir: a.barImageCacheDir(),
		Offline:       a.set.Offline,
	}
	if prefix != "" {
		opts.ScrollState = func(key string) *ui.ScrollState { return a.scrollState(prefix + ":" + key) }
		opts.ChartState = func(key string) *barui.ChartState {
			full := prefix + ":" + key
			if a.barChartStates == nil {
				a.barChartStates = map[string]*barui.ChartState{}
			}
			if a.barChartStates[full] == nil {
				a.barChartStates[full] = barui.NewChartState()
			}
			return a.barChartStates[full]
		}
		if a.barFieldFocus == nil {
			a.barFieldFocus = map[string]*barui.FieldFocus{}
		}
		if a.barFieldFocus[prefix] == nil {
			a.barFieldFocus[prefix] = &barui.FieldFocus{}
		}
		opts.FieldFocus = a.barFieldFocus[prefix]
	}
	return opts
}

func (a *app) barRenderPanel(snap bar.Snapshot, th barui.Theme, width float32, material, prefix string, inst *bar.Instance) ui.Element {
	opts := a.barRenderOptions(prefix, snap.Panel, inst.ActionsFor(snap))
	if width > 0 && width != 300 {
		opts.Width = width
	}
	opts.Material = material
	return barui.RenderPanel(snap, th, opts)
}

type barViewport struct {
	width, height int
	stable        bool
	resize        func(int)
}

func newBarViewport(inst *bar.Instance, defaultHeight int) barViewport {
	var size barui.PanelSize
	if inst != nil {
		size = barui.PanelSizing(inst.Snapshot())
	}
	width := 300
	if size.Width > 0 {
		width = int(size.Width)
	}
	height := size.InitialHeight(defaultHeight)
	return barViewport{width: width, height: int(math.Ceil(float64(height))), stable: size.Stable}
}

func (view barViewport) panelSizing(snap bar.Snapshot) barui.PanelSize {
	size := barui.PanelSizing(snap)
	if view.stable {
		size.Stable = true
		size.DynamicHeight = false
		size.Height = float32(view.height)
	}
	return size
}

func (a *app) barRenderFlyout(snap bar.Snapshot, th barui.Theme, view barViewport, material, prefix string, inst *bar.Instance) {
	size := view.panelSizing(snap)
	opts := a.barRenderOptions(prefix, snap.Panel, inst.ActionsFor(snap))
	opts.Width = float32(view.width)
	opts.Material = material
	if size.DynamicHeight {
		opts.Frameless = th.Vibrancy
		opts.OnPanelHeight = view.resize
	} else {
		height := size.InitialHeight(view.height)
		if view.resize != nil {
			view.resize(int(math.Ceil(float64(height))))
		}
		if th.Vibrancy && snap.Panel != nil {
			barui.RenderNode(size.Content(snap.Panel), th, opts)
			return
		}
		if size.Stable || size.Bounded() {
			size.Height = height
		}
	}
	size.Render(snap, th, opts)
}

func (a *app) barRenderNode(node *bar.Node, th barui.Theme, prefix string, action func(string, any)) {
	barui.RenderNode(node, th, a.barRenderOptions(prefix, node, action))
}

func (a *app) embeddedBarContent(id string, snap bar.Snapshot, th barui.Theme, surface string) {
	key := surface + ":bar:" + id
	node := snap.Panel
	if surface == "home" || surface == "desktop" && node == nil {
		node = snap.CardNode()
	}
	node = barui.NodeSizing(node).Content(node)
	if page := barui.NodePageKey(node); page != "" {
		key += ":" + page
	}
	render := func() {
		if node != nil {
			a.barRenderNode(node, th, "barui:"+id+":"+surface, a.barInsts[id].ActionsFor(snap))
		} else if snap.Error != "" {
			ui.Text(snap.Error).Style(s.Padding(16), s.FontSize(fsSmall), s.TextColor(th.Danger))
		}
	}
	if barui.NodeFillsHeight(node) && barui.HasScrollNode(node) {
		render()
		return
	}
	ui.ScrollView().TrackScroll(a.scrollState(key)).Style(s.Width(s.Fill), s.Height(s.Fill)).
		Scrollbars(surface != "desktop").Children(render)
}
