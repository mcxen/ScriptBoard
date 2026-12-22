package main

import (
	"math"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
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

func applyBarSpecBackdrop(opts *barui.RenderOptions, inst *bar.Instance) {
	if opts == nil || inst == nil {
		return
	}
	sp := inst.Spec()
	opts.PanelOpacity = sp.Opacity
	opts.BackgroundTint = sp.BackgroundTint
	opts.BlurRadius = sp.BlurRadius
}

func (a *app) barRenderPanel(snap bar.Snapshot, th barui.Theme, width float32, material, prefix string, inst *bar.Instance) ui.Element {
	opts := a.barRenderOptions(prefix, snap.Panel, inst.ActionsFor(snap))
	if width > 0 && width != 300 {
		opts.Width = width
	}
	opts.Material = material
	applyBarSpecBackdrop(&opts, inst)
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

// barFlyoutViewport computes the initial flyout size for inst. For dynamic-
// height panels (including height=0 auto-sized panels), it measures the
// rendered content height offscreen first so the vibrancy window is created
// directly at the content height instead of falling back to 512px and flashing.
func (a *app) barFlyoutViewport(inst *bar.Instance, material string, defaultHeight int) barViewport {
	view := newBarViewport(inst, defaultHeight)
	if inst == nil {
		return view
	}
	snap := inst.Snapshot()
	if snap.Panel == nil {
		return view
	}
	size := barui.PanelSizing(snap)
	if !size.DynamicHeight {
		return view
	}
	blur := barui.PanelBlurRadius(snap, inst.Spec().BlurRadius)
	vibrant := runtime.GOOS != "linux" && barPanelVibrancy(material, blur) != mygo.VibrancyNone
	dark := a.effectiveDark()
	if vibrant && strings.EqualFold(strings.TrimSpace(material), "hud") {
		dark = true
	}
	th := barui.ThemeFor(dark, vibrant)
	opts := a.barRenderOptions("", snap.Panel, nil)
	opts.Width = float32(view.width)
	opts.Material = material
	opts.Frameless = vibrant
	opts.Offline = true
	opts.ImageClient = nil
	applyBarSpecBackdrop(&opts, inst)
	if measured := barui.MeasurePanelHeight(snap, th, opts); measured > 0 {
		view.height = measured
	}
	return view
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
	a.barRenderFlyoutWithBackdrop(snap, th, view, material, prefix, inst, false)
}

func (a *app) barRenderFlyoutWithBackdrop(snap bar.Snapshot, th barui.Theme, view barViewport, material, prefix string, inst *bar.Instance, skipBackdrop bool) {
	size := view.panelSizing(snap)
	opts := a.barRenderOptions(prefix, snap.Panel, inst.ActionsFor(snap))
	opts.Width = float32(view.width)
	opts.Material = material
	opts.SkipBackdrop = skipBackdrop
	applyBarSpecBackdrop(&opts, inst)
	if size.DynamicHeight {
		opts.Frameless = th.Vibrancy
		opts.OnPanelHeight = view.resize
	} else {
		height := size.InitialHeight(view.height)
		if view.resize != nil {
			view.resize(int(math.Ceil(float64(height))))
		}
		if th.Vibrancy && snap.Panel != nil {
			content := size.Content(snap.Panel)
			if skipBackdrop {
				barui.RenderNode(content, th, opts)
				return
			}
			opts.Frameless = true
			backdrop := barui.ResolvePanelBackdrop(snap, th, opts)
			box := backdrop.Apply(ui.Column().Style(
				s.Width(float32(view.width)),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			))
			box.Children(func() {
				barui.RenderNode(content, th, opts)
			})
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
