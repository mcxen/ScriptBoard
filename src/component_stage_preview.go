package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// All saved surfaces use presentComponent's identity, run/cache and instance.
// Only an explicitly edited source gets a private draft preview; the live
// widget never sees an unsaved XML/JS module.
func (a *app) stageModel(sc store.Script, surface string, draft bool) componentWindowModel {
	window := componentWindowRequest{Surface: surface, Theme: a.barPreviewTheme}
	if !draft {
		return a.presentComponent(sc, window)
	}
	m := componentWindowModel{ComponentID: sc.ID, Surface: surface, DataKey: draftKey}
	if sc.IsBar() {
		m.BarSpec, m.BarTheme, m.BarSnapshot, m.Err = a.barEditorSnapshot(sc, window.Theme)
		m.BarInstance = a.barStageInst(sc)
	} else {
		m.Meta, m.Err = a.metaOf(sc)
		m.Dimensions, m.Values = a.viewOf(sc.ID, m.Meta.Dims)
		if m.Err != nil {
			m.Run = &runState{err: m.Err}
		} else {
			m.DataKey = a.runKeyOf(draftKey, sc, m.Meta, m.Values)
			m.Run = a.ensure(m.DataKey, sc, m.Values)
		}
	}
	return m
}

func (a *app) stageScriptResult(sc store.Script, draft bool) (engine.Meta, *runState) {
	m := a.stageModel(sc, "menubar", draft)
	return m.Meta, m.Run
}

func (a *app) stagePreviewTools(sc store.Script, outlet string, compact bool) {
	// Desktop refresh and draft runs live in the editor toolbar.
	if _, saved := a.store.Script(sc.ID); compact && saved && outlet != "data" {
		ui.DynamicOn(func() refreshState {
			if sc.IsBar() {
				a.trackBarComponentUI(sc.ID)
			} else {
				a.trackUI()
			}
			return a.refreshStateOf(sc.ID)
		}, func(st refreshState) {
			if st.phase != refreshIdle {
				ui.Text(refreshButtonLabel(st)).Style(s.FontSize(fsTiny), s.TextColor(pal().muted))
			}
			a.refreshGhostButton("stage-refresh:"+sc.ID, sc.ID, func() {
				cur, ok := a.store.Script(sc.ID)
				if !ok {
					return
				}
				if cur.IsBar() {
					a.refreshBar(cur.ID)
				} else {
					a.refreshScript(cur)
				}
			})
		})
	}
	if outlet != "data" && (sc.IsBar() || outlet == "panel" || outlet == "menubar") {
		ui.Dynamic(func() { a.trackUI(); a.barThemeSwitcher(pal()) })
	}
}

func (a *app) stagePreview(sc store.Script, outlet string, compact, split bool) {
	p := pal()
	if reason := a.stageSurfaceReason(sc, outlet); reason != "" {
		card().Style(s.Padding(20)).Children(func() { empty("layout-grid", tr("此位置不可用"), reason) })
		return
	}
	if outlet == "data" {
		if d, _, _ := a.scriptDataCap(sc); d != nil {
			data := func() {
				ui.Dynamic(func() {
					a.trackUI()
					a.fabricDataStage(p, sc, d, compact)
				})
			}
			if split {
				ui.ScrollView().TrackScroll(a.scrollState("stage:preview:"+sc.ID+":data")).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(data)
			} else {
				data()
			}
		}
		return
	}
	frame := ui.Column().Key("stage-frame:"+outlet).Label(tr("组件预览窗口")).Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Radius(radControl+3), s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline))
	if split {
		frame.Style(s.Grow(1), s.Basis(0), s.MinHeight(0))
	} else {
		h := float32(332)
		switch {
		case outlet == "detail":
			h = 440
		case sc.IsBar() && (outlet == "panel" || outlet == "menubar"):
			h = max(300, min(504, a.height-390))
		case compact:
			h = 276
		}
		frame.Style(s.Height(h))
	}
	size := frame.Size()
	frame.Children(func() {
		type paintKey struct {
			width, height                              float32
			theme                                      int
			enabled, dirty, offline, loading, updating bool
			item, global, draftItem                    uint64
			live                                       *runState
			source, err                                string
			box                                        store.CardBox
			placement                                  store.BarPlacement
			desktop                                    store.DesktopWidget
		}
		previewScript := func() (store.Script, bool) {
			saved, ok := a.store.Script(sc.ID)
			return a.stagePreviewScript(saved, ok)
		}
		ui.DynamicOn(func() paintKey {
			a.trackUI()
			script, dirty := previewScript()
			bounds := size.Get()
			k := paintKey{width: bounds.Width, height: bounds.Height, theme: a.barPreviewTheme, enabled: a.componentConfig(sc).Enabled, dirty: dirty, offline: a.set.Offline, source: script.Source, box: a.boxOf(sc.ID), placement: a.placementFor(sc), desktop: a.desktopWidgetOf(sc.ID)}
			if k.width <= 0 {
				return k
			}
			if sc.IsBar() {
				k.item = a.ensureBarItemRev(sc.ID).Get()
				k.global = a.ensureBarRev().Get()
				if dirty {
					k.draftItem = a.ensureBarItemRev(draftKey).Get()
				}
			} else {
				m := a.stageModel(script, outlet, dirty || !k.enabled)
				if m.Err != nil {
					k.err = m.Err.Error()
				} else if m.Run != nil {
					k.live = m.Run
					k.loading = m.Run.loading
					k.updating = m.Run.updating
				}
			}
			return k
		}, func(k paintKey) {
			if k.width <= 0 || k.height <= 0 {
				return
			}
			if !k.enabled {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 12), s.Background(p.warn.Alpha(0.1)), s.NoShrink(true)).Children(func() {
					ui.Text(tr("组件已停用，启用后才会出现在设定的位置。")).Style(s.FontSize(fsTiny), s.TextColor(p.warn), s.Grow(1), s.MinWidth(0))
					if _, saved := a.store.Script(sc.ID); saved {
						btn(tr("立即启用")).Key("stage-quick-enable:" + sc.ID).OnClick(func() {
							a.setComponentSurface(sc, "master", true)
						})
					}
				})
			}
			script, dirty := previewScript()
			useDraft := dirty || (!k.enabled && !sc.IsBar())
			m := a.stageModel(script, outlet, useDraft)
			if m.Err != nil {
				hint(m.Err.Error())
				return
			}
			// Match each native host's card/panel/detail selection. The test
			// renderer sizes this very box, not the application's outer window.
			w := max(float32(96), k.width-20)
			h := k.height
			if !k.enabled {
				h = max(80, h-44)
			}
			if sc.IsBar() && m.BarSnapshot.Error != "" {
				ui.Column().Style(s.Padding(12), s.Width(s.Fill)).Children(func() { notice(m.BarSnapshot.Error, alertWarning) })
				return
			}
			renderContent := func(target string, width, height float32) {
				if sc.IsBar() {
					a.stageBarContent(script, m, target, width, height, dirty)
					return
				}
				switch target {
				case "detail":
					a.fullViewBodySized(script, m.Meta, m.Run, max(100, width-24), height, 145, width < compactWidth, false)
				case "home", "desktop":
					b := k.box
					if target == "desktop" {
						b = store.CardBox{Span: 4, Height: height / a.scale()}
						if width >= 420 {
							b.Span = 6
						}
					}
					if useDraft {
						a.stageDraftCard(script, m, width, b)
					} else {
						a.cardIn(script, b, b.Span, width, target == "desktop")
					}
				default:
					a.renderScriptMenuCardWidth(script, m.Run, m.Meta, barThemeFor(k.theme), false, min(300, width))
				}
			}
			scroll := func(key string, body func()) {
				ui.ScrollView().TrackScroll(a.scrollState("stage:preview:"+sc.ID+":"+key)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
			}
			renderOutlet := func() {
				switch outlet {
				case "menubar":
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(7)).Children(func() {
						mode := k.placement.MenuBarMode
						if sc.IsBar() {
							sp, snap := m.BarSpec, m.BarSnapshot
							title, tip, ic, template := sp.Title, sp.Title, sp.Icon, true
							if t := snap.Tray; t != nil {
								title = firstNonEmpty(t.Title, title)
								tip = firstNonEmpty(t.Tooltip, tip)
								ic = firstNonEmpty(t.Icon, ic)
								template = t.IconTemplate
							}
							renderTrayPreviewBarWithIcon(p, ic, template, title, tip, snap.Error != "", 0, a.barRenderOptions("stage:tray:"+sc.ID, nil, nil))
						} else {
							sum := a.resolveScriptMenuBar(sc, m.Meta, m.Run)
							mode = sum.ClickMode
							renderTrayPreviewBar(p, firstNonEmpty(m.Run.res.Icon, m.Meta.Icon), sum.Title, sum.Tooltip, sum.Degraded, sum.RefreshSec)
						}
						scroll(outlet+mode, func() {
							switch mode {
							case "open":
								renderContent("detail", w, h-54)
							case "menu":
								if sc.IsBar() {
									var entries []engine.MenuEntry
									if tray := m.BarSnapshot.Tray; tray != nil {
										for _, e := range tray.Menu {
											entries = append(entries, engine.MenuEntry{Label: e.Label, Separator: e.Separator, Action: e.Action})
										}
									}
									if len(entries) == 0 {
										entries = []engine.MenuEntry{{Label: tr("立即刷新")}}
										if a.detailAvailable(sc) {
											entries = append(entries, engine.MenuEntry{Label: tr("打开组件详情")})
										}
									}
									renderMenuEntriesPreview(p, desktopPreviewEntries(entries, a.menuDesktopControl(sc), k.desktop.Enabled))
								} else {
									entries := a.resolveScriptMenuBar(sc, m.Meta, m.Run).Entries
									renderMenuEntriesPreview(p, desktopPreviewEntries(entries, a.menuDesktopControl(sc), k.desktop.Enabled))
								}
							default:
								panelWidth := float32(300)
								if sc.IsBar() {
									if width := barui.NodeSizing(m.BarSnapshot.Panel).Width; width > 0 {
										panelWidth = width
									}
								}
								panelWidth = min(w, panelWidth)
								renderContent("panel", panelWidth, h-54)
								if !useDraft && k.enabled && a.menuDesktopControl(sc) != "" {
									ui.Column().Style(s.Width(panelWidth), s.Radius(10), s.Overflow(s.Clip)).Children(func() {
										a.desktopControlRow(sc, k.placement.DesktopControl)
									})
								}
							}
						})
					})
				case "desktop":
					cfg := k.desktop
					dw, dh := a.desktopWidgetSize(sc.ID, cfg)
					pw := min(w, float32(dw))
					ph := min(h-18, float32(dh))
					bg, bd := a.desktopWidgetSurfaceColors(p, cfg.Material)
					if sc.IsBar() && p.dark != m.BarTheme.Dark {
						bg, bd = m.BarTheme.SurfaceCard, m.BarTheme.Border
					}
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Column().Style(s.Width(pw), s.Height(ph), s.Radius(desktopWidgetCornerRadius), s.Background(bg), s.Opacity(float32(cfg.Opacity)), s.BorderWidth(1), s.BorderColor(bd), s.Overflow(s.Clip)).Children(func() {
							scroll(outlet, func() { renderContent("desktop", pw, ph) })
						})
					})
				case "detail":
					if sc.IsBar() {
						if m.BarSnapshot.Detail == nil {
							scroll(outlet, func() { renderContent("detail", w, h) })
							return
						}
						ds := barui.DetailSizing(m.BarSnapshot, m.BarSpec)
						a.detailPreview(k.width-2, h-2, ds.Width, ds.Height, func(dw, dh float32) {
							renderContent("detail", dw, dh)
						})
						return
					}
					dw, dh := a.detailWindowDimensions(script)
					a.detailPreview(k.width-2, h-2, float32(dw), float32(dh), func(width, height float32) {
						scroll(outlet, func() {
							ui.Column().Style(s.Width(s.Fill), s.MinHeight(height), s.Padding(12), s.Gap(gapSection), s.Background(p.canvas)).Children(func() {
								renderContent("detail", width, height)
							})
						})
					})
				case "home", "panel":
					scroll(outlet, func() {
						canvas := ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Align(s.Center))
						if split {
							// Center short previews but let a taller native panel scroll from its top.
							canvas.Style(s.MinHeight(h-2), s.Justify(s.Center))
						}
						canvas.Children(func() {
							if outlet != "home" {
								renderContent(outlet, min(w, 440), h-16)
								return
							}
							// The inspector does not occupy space on Home. Apply the
							// actual grid breakpoint before fitting the card into this pane.
							gridWidth := w
							if split {
								gridWidth = a.contentWidthFor("/")
							}
							cw := min(w, stageHomeCardWidth(gridWidth, k.box.Span, compact, a.gridGap()))
							ui.Column().Key("stage-home-card:"+sc.ID).Label(tr("首页卡片预览")).Style(s.Width(cw), s.MaxWidth(s.Fill)).Children(func() { renderContent("home", cw, h-16) })
						})
					})
				}
			}
			if !k.enabled {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Opacity(0.55)).Children(renderOutlet)
			} else {
				renderOutlet()
			}
		})
	})
}

// A single card on Home keeps its own span (the last row is not stretched).
// Use the host's breakpoint/span rules and its hundredth-DIP unit rounding.
func stageHomeCardWidth(width float32, span int, compact bool, gap float32) float32 {
	cols := colsFor(width, compact)
	n := toCols(span, cols)
	raw := (width - gap*float32(cols-1)) / float32(cols)
	unit := float32(math.Floor(float64(raw)*100)) / 100
	return min(width, max(1, unit*float32(n)+gap*float32(n-1)))
}

func (a *app) stageBarContent(sc store.Script, m componentWindowModel, outlet string, w, h float32, draft bool) {
	prefix := "barui:" + sc.ID + ":editor:" + outlet
	snap := m.BarSnapshot
	action := m.BarInstance.ActionsFor(snap)
	if action == nil && !draft {
		action = a.barActionHandler(sc.ID, snap)
	}
	hasDetail, _, _, _, _ := a.detailEntryMeta(sc)
	cardHeight := cardViewportHeight(a.boxOf(sc.ID), a.scale(), hasDetail)
	a.renderBarProjection(m, outlet, prefix, w, h, cardHeight, action)
}

func previewPaper(p palette, sc store.Script, m componentWindowModel) s.Color {
	if sc.IsBar() && p.dark != m.BarTheme.Dark {
		return m.BarTheme.SurfaceCard
	}
	return p.card
}

// Both stages project a single captured snapshot. The caller owns the
// instance, action routing and state namespace, including in the sandbox.
func (a *app) renderBarProjection(m componentWindowModel, outlet, prefix string, w, h, cardHeight float32, action func(string, any)) {
	sp, th, snap, inst := m.BarSpec, m.BarTheme, m.BarSnapshot, m.BarInstance
	panel := func(surface string) {
		// Project the requested window without changing the action map in the
		// captured source snapshot or starting a second instance.
		node := snap.WindowNode(surface)
		projected := snap
		projected.Panel = node
		opts := a.barRenderOptions(prefix, node, action)
		width := barui.NodeSizing(node).Width
		if width <= 0 {
			width = 300
		}
		opts.Width = min(width, w)
		opts.Material = sp.Material
		applyBarSpecBackdrop(&opts, inst)
		barui.RenderPanel(projected, th, opts)
	}
	switch outlet {
	case "home", "desktop":
		node := snap.WindowNode(outlet)
		if node == nil {
			hint(firstNonEmpty(snap.Error, tr("暂无数据")))
			return
		}
		attrs := []s.Attr{s.Width(w), s.MaxWidth(s.Fill), s.MinHeight(60), s.Overflow(s.Clip)}
		if outlet == "home" {
			attrs = append(attrs, s.Radius(radCard), s.Background(th.SurfaceCard), s.BorderWidth(1), s.BorderColor(th.Border), s.Height(cardHeight))
		} else {
			attrs = append(attrs, s.Height(h))
		}
		ui.Column().Style(attrs...).Children(func() {
			height := h
			if outlet == "home" {
				height = cardHeight
			}
			a.embeddedSurface(snap, th, outlet, prefix, prefix, w, height, action)
		})
	case "detail":
		node := snap.Detail
		if node == nil {
			if snap.Panel != nil {
				hint(tr("该组件未提供自定义详情页，当前显示菜单栏面板的放大视图。"))
				panel("panel")
			} else {
				hint(firstNonEmpty(snap.Error, tr("暂无数据")))
			}
			return
		}
		ui.Column().Style(s.Position(s.Relative), s.Width(w), s.Height(h), s.MinHeight(0), s.Background(th.Surface), s.Overflow(s.Clip)).Children(func() {
			ds := barui.DetailSizing(snap, sp)
			if ds.Layout == "split" || ds.Layout == "full" {
				// These layouts manage their own scrolling within a bounded viewport.
				a.barRenderDetailNode(node, th, prefix, w, h, action, s.Attr{})
			} else {
				bodyW := w
				if ds.Layout == "centered" && ds.MaxWidth > 0 {
					bodyW = min(w, ds.MaxWidth)
				}
				ui.ScrollView().TrackScroll(a.scrollState(prefix+":body")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Width(bodyW), s.MinHeight(h)).Children(func() { a.barRenderDetailNode(node, th, prefix, bodyW, h, action, s.Attr{}) })
					})
				})
			}
			if c := snap.DetailChrome; c != nil {
				opts := a.barRenderOptions(prefix+":chrome", node, action)
				barui.RenderDetailBottomDock(c, th, opts, prefix)
				if c.Floating != nil {
					barui.RenderDetailFloating(c.Floating, th, opts, w, h, c.HasBottom())
				}
			}
		})
	default:
		panel(outlet)
	}
}

func (a *app) stageDraftCard(sc store.Script, m componentWindowModel, w float32, box store.CardBox) {
	st := m.Run
	card().Style(s.Width(w), s.MaxWidth(s.Fill), s.Padding(12), s.Gap(6)).Children(func() {
		if st.loading {
			hint(tr("加载中…"))
			return
		}
		if st.err != nil {
			hint(st.err.Error())
			return
		}
		res := st.res
		if res.Tiles != nil {
			label(res.Title)
			a.tileBoard(sc, st, m.Meta, w-24, box.Height-52, false)
			return
		}
		comp, view, style := resolveComponent(res, a.styles[sc.ID])
		if !isSelfHeroResult(comp, view, classOf(box)) {
			if res.Title != "" {
				label(res.Title)
			}
			if res.Big != "" {
				sectionTitle(res.Big)
			}
			if res.Sub != "" {
				hint(res.Sub)
			}
		}
		if comp != nil {
			comp.RenderCard(ComponentRenderReq{App: a, Script: sc, Result: view, Style: style, Size: classOf(box), Width: w - 24, Height: max(72, box.Height-64), Selected: a.selOf(draftKey), Now: a.now()})
		}
		for _, line := range res.Lines {
			hint(line)
		}
	})
}
