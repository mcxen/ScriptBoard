package main

import (
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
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
		OnOpenURL: func(rawURL string) {
			if safeURL(rawURL) {
				go func(u string) { _ = mygo.Shell.OpenExternal(u) }(rawURL)
			}
		},
	}
	if prefix != "" {
		if strings.HasPrefix(prefix, "barui:") {
			rest := strings.TrimPrefix(prefix, "barui:")
			if barID, _, ok := strings.Cut(rest, ":"); ok && barID != "" {
				opts.AuthImageClient = func(rawURL, credID string) (*http.Client, string, error) {
					return a.barAuthMediaClient(barID, rawURL, credID)
				}
			}
		}
		opts.ScrollState = func(key string) *ui.ScrollState { return a.scrollState(prefix + ":" + key) }
		opts.SplitState = func(key string) *ui.Signal[float32] {
			full := prefix + ":" + key
			if a.barSplitStates == nil {
				a.barSplitStates = map[string]*ui.Signal[float32]{}
			}
			if a.barSplitStates[full] == nil {
				a.barSplitStates[full] = ui.NewSignal[float32](0)
			}
			return a.barSplitStates[full]
		}
		opts.ViewState = func(key string) *ui.Signal[string] {
			full := prefix + ":" + key
			if a.barViewStates == nil {
				a.barViewStates = map[string]*ui.Signal[string]{}
			}
			if a.barViewStates[full] == nil {
				a.barViewStates[full] = ui.NewSignal[string]("")
			}
			return a.barViewStates[full]
		}
		opts.SelectionState = func(key string) *ui.Signal[string] {
			full := prefix + ":" + key
			if a.barSelectionStates == nil {
				a.barSelectionStates = map[string]*ui.Signal[string]{}
			}
			if a.barSelectionStates[full] == nil {
				a.barSelectionStates[full] = ui.NewSignal[string]("")
			}
			return a.barSelectionStates[full]
		}
		opts.PopoverState = func(key string) *ui.Signal[bool] {
			full := prefix + ":" + key
			if a.barPopoverStates == nil {
				a.barPopoverStates = map[string]*ui.Signal[bool]{}
			}
			if a.barPopoverStates[full] == nil {
				a.barPopoverStates[full] = ui.NewSignal[bool](false)
			}
			return a.barPopoverStates[full]
		}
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
		opts.GalleryState = func(key string) *barui.GalleryState {
			full := prefix + ":" + key
			if a.barGalleryStates == nil {
				a.barGalleryStates = map[string]*barui.GalleryState{}
			}
			if a.barGalleryStates[full] == nil {
				a.barGalleryStates[full] = barui.NewGalleryState()
			}
			return a.barGalleryStates[full]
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
	return a.barRenderWindowPanel(snap, th, width, material, prefix, inst, "panel")
}

func (a *app) barRenderWindowPanel(snap bar.Snapshot, th barui.Theme, width float32, material, prefix string, inst *bar.Instance, surface string) ui.Element {
	node := snap.WindowNode(surface)
	// Bind actions to the original shared snapshot. Only alias the projected
	// node into Panel after the callback captures its actual window scope.
	opts := a.barRenderOptions(prefix, node, inst.ActionsFor(snap))
	if width > 0 && width != 300 {
		opts.Width = width
	}
	opts.Material = material
	applyBarSpecBackdrop(&opts, inst)
	snap.Panel = node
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
	cacheKey := fmt.Sprintf("%s|%d|%d|%d|%v|%v|%s", inst.Spec().ID, snap.RefreshSeq, snap.UpdatedAt.UnixNano(), view.width, dark, vibrant, material)
	if a.barFlyoutHeightCache != nil {
		if cachedH, ok := a.barFlyoutHeightCache[cacheKey]; ok && cachedH > 0 {
			view.height = cachedH
			return view
		}
	}
	opts := a.barRenderOptions("", snap.Panel, nil)
	opts.Width = float32(view.width)
	opts.PanelHeader = sbaPanelEntry(snap, th, "measure", func() {})
	opts.Material = material
	opts.Frameless = vibrant
	opts.Offline = true
	opts.ImageClient = nil
	applyBarSpecBackdrop(&opts, inst)
	if measured := barui.MeasurePanelHeight(snap, th, opts); measured > 0 {
		view.height = measured
		if a.barFlyoutHeightCache == nil || len(a.barFlyoutHeightCache) >= 64 {
			a.barFlyoutHeightCache = map[string]int{}
		}
		a.barFlyoutHeightCache[cacheKey] = measured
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
	a.barRenderFlyoutWithBackdrop(snap, th, view, material, prefix, inst, false, nil)
}

func (a *app) barRenderFlyoutWithBackdrop(snap bar.Snapshot, th barui.Theme, view barViewport, material, prefix string, inst *bar.Instance, skipBackdrop bool, openDetail func()) {
	size := view.panelSizing(snap)
	opts := a.barRenderOptions(prefix, snap.Panel, inst.ActionsFor(snap))
	opts.Width = float32(view.width)
	opts.Material = material
	opts.SkipBackdrop = skipBackdrop
	opts.PanelHeader = sbaPanelEntry(snap, th, prefix, openDetail)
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
			renderBody := func() {
				if opts.PanelHeader != nil {
					opts.PanelHeader()
				}
				barui.RenderNode(content, th, opts)
			}
			if skipBackdrop {
				renderBody()
				return
			}
			opts.Frameless = true
			backdrop := barui.ResolvePanelBackdrop(snap, th, opts)
			box := backdrop.Apply(ui.Column().Style(
				s.Width(float32(view.width)),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			))
			box.Children(renderBody)
			return
		}
		if size.Stable || size.Bounded() {
			size.Height = height
		}
	}
	size.Render(snap, th, opts)
}

func (a *app) barAuthMediaClient(id, rawURL, credID string) (*http.Client, string, error) {
	sc, ok := a.store.Script(id)
	if !ok || !sc.IsBar() {
		return nil, "", nil
	}
	cacheDir := filepath.Join(bar.ComponentDataDir(a.dataDir, id), "media-cache")
	if inst := a.barInsts[id]; inst != nil {
		cl, err := inst.AuthMediaClient(rawURL, credID)
		return cl, cacheDir, err
	}
	sp, err := a.barSpecOf(sc)
	if err != nil {
		return nil, "", err
	}
	jar, _ := a.componentCookieJar(id)
	cl, err := bar.AuthMediaClient(sp, jar, a.credMgr, a.client, rawURL, credID)
	return cl, cacheDir, err
}

func (a *app) barRenderDetailNode(node *bar.Node, th barui.Theme, prefix string, width, height float32, action func(string, any), splitMotion s.Attr) {
	opts := a.barRenderOptions(prefix, node, action)
	opts.SplitMotion = splitMotion
	opts.Height = height
	if width > 0 {
		opts.Width = width
	}
	opts.DefaultImageMaxSide = barui.DefaultDetailImageSide
	barui.RenderNode(node, th, opts)
}

func (a *app) barDetailChromeOptions(id, scope string, snap bar.Snapshot, inst *bar.Instance) barui.RenderOptions {
	if scope == "" {
		scope = "main"
	}
	var action func(string, any)
	if inst != nil {
		action = inst.ActionsFor(snap)
	}
	return a.barRenderOptions("barui:"+id+":chrome:"+scope, snap.Detail, action)
}

func (a *app) barDetailChromeState(sc store.Script) (*bar.Instance, bar.Snapshot, bool) {
	if !sc.IsBar() || !a.barPlacement(sc.ID).Enabled {
		return nil, bar.Snapshot{}, false
	}
	inst := a.barInsts[sc.ID]
	if inst == nil {
		var err error
		inst, _, err = a.ensureBarInstance(sc)
		if err != nil || inst == nil {
			return nil, bar.Snapshot{}, false
		}
	}
	return inst, inst.Snapshot(), true
}

// barActionHandler returns an action dispatcher for a .bar snapshot. If the
// component VM is currently hibernated in the warm pool, clicking any control
// transparently wakes the instance, remaps the action ID onto the fresh tree,
// and executes the callback.
func (a *app) barActionHandler(id string, snap bar.Snapshot) func(string, any) {
	if inst := a.barInsts[id]; inst != nil {
		if fn := inst.ActionsFor(snap); fn != nil {
			return func(actionID string, arg any) {
				a.touchBarActive(id)
				fn(actionID, arg)
			}
		}
	}
	return func(actionID string, arg any) {
		if actionID == "" {
			return
		}
		sc, ok := a.store.Script(id)
		if !ok || !sc.IsBar() {
			return
		}
		inst, _, err := a.ensureBarInstance(sc)
		if err != nil || inst == nil {
			return
		}
		a.touchBarActive(id)
		mapped := snap.RemapAction(inst.Snapshot(), actionID)
		if mapped == "" {
			mapped = actionID
		}
		inst.InvokeActionWithArg(mapped, arg)
		a.bumpBarFor(id)
	}
}

func (a *app) embeddedBarContent(id string, snap bar.Snapshot, th barui.Theme, surface string, w, h float32) {
	// Live card scroll offsets use the host's existing persistent keys.
	a.embeddedSurface(snap, th, surface, "barui:"+id+":"+surface, surface+":bar:"+id, w, h, a.barActionHandler(id, snap))
}

// The editor and the live host use the same viewport and scroll policy.
// Resolve the active branch before looking for scroll nodes in large trees.
func (a *app) embeddedSurface(snap bar.Snapshot, th barui.Theme, surface, prefix, key string, w, h float32, action func(string, any)) {
	node := barui.ResolveAdaptive(snap.WindowNode(surface), w, h)
	node = barui.NodeSizing(node).Content(node)
	if page := barui.NodePageKey(node); page != "" {
		key += ":" + page
	}
	render := func() {
		if node != nil {
			opts := a.barRenderOptions(prefix, node, action)
			opts.Width, opts.Height, opts.CardHeight = w, h, h
			barui.RenderNode(node, th, opts)
		} else if snap.Error != "" {
			ui.Text(snap.Error).Style(s.Padding(16), s.FontSize(fsSmall), s.TextColor(th.Danger))
		}
	}
	if node != nil && node.Type == "Summary" || barui.NodeFillsHeight(node) && barui.HasScrollNode(node) {
		render()
		return
	}
	ui.ScrollView().TrackScroll(a.scrollState(key)).Style(s.Width(s.Fill), s.Height(s.Fill)).
		Scrollbars(surface != "desktop").Children(render)
}
