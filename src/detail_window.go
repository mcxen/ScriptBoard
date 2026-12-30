package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

const (
	detailWindowWidth  = 860
	detailWindowHeight = 640
)

// openTrayDetail shows a component's detail view from a menu bar or tray action
// without raising or opening the main app window.
func (a *app) openTrayDetail(id string) {
	if f, ok := a.barFlyouts[id]; ok && f != nil {
		f.Close()
	}
	if a.floatingBarFlyout != nil && a.floatingBarFlyoutID.Peek() == id {
		a.floatingBarFlyout.Close()
	}
	if sc, ok := a.store.Script(id); ok && !a.detailAvailable(sc) {
		a.goTo(componentEditorURL(id, ""))
		if a.win != nil {
			a.showWindow()
		}
		return
	}
	if a.openDetailHook != nil {
		a.openDetailHook(id)
		return
	}
	if isMobile() || a.win == nil {
		a.router.Push("/full/" + id)
		return
	}
	a.openDetailWindow(id)
}

func (a *app) detailWindowDimensions(sc store.Script) (int, int) {
	winW, winH := detailWindowWidth, detailWindowHeight
	if sc.IsBar() {
		sp, spErr := a.barSpecOf(sc)
		var snap bar.Snapshot
		if inst := a.barInsts[sc.ID]; inst != nil {
			snap = inst.Snapshot()
		} else if inst, _, err := a.ensureBarInstance(sc); err == nil && inst != nil {
			snap = inst.Snapshot()
		}
		if spErr == nil {
			ds := barui.DetailSizing(snap, sp)
			if ds.Width > 0 {
				winW = int(math.Ceil(float64(ds.Width)))
			}
			if ds.Height > 0 {
				winH = int(math.Ceil(float64(ds.Height)))
			}
			return winW, winH
		}
	}
	if _, _, layout := a.barDetailInfo(sc); layout == "split" || layout == "full" {
		winW, winH = 980, 680
	}
	return winW, winH
}

// markDetailWinOpen records whether a standalone detail window is showing for id
// so bar runtime callbacks can read it synchronously off the UI thread.
func (a *app) markDetailWinOpen(id string, open bool) {
	a.detailWinOpenMu.Lock()
	defer a.detailWinOpenMu.Unlock()
	if a.detailWinOpen == nil {
		a.detailWinOpen = map[string]bool{}
	}
	if open {
		a.detailWinOpen[id] = true
	} else {
		delete(a.detailWinOpen, id)
	}
}

func (a *app) isDetailWinOpen(id string) bool {
	a.detailWinOpenMu.Lock()
	defer a.detailWinOpenMu.Unlock()
	return a.detailWinOpen[id]
}

func (a *app) openDetailWindow(id string) {
	if a.detailWins == nil {
		a.detailWins = map[string]*mygo.Window{}
	}
	if w, ok := a.detailWins[id]; ok && w != nil {
		if w.IsMinimized() {
			w.Restore()
		}
		w.Show()
		w.Focus()
		return
	}
	sc, ok := a.store.Script(id)
	if !ok || !a.detailAvailable(sc) {
		return
	}
	winW, winH := a.detailWindowDimensions(sc)
	w := mygo.NewWindow(framedOptions(mygo.WindowOptions{
		Title:     a.scriptDisplayName(sc),
		Width:     winW,
		Height:    winH,
		MinWidth:  420,
		MinHeight: 320,
		Vibrancy:  mygo.VibrancySidebar,
		Content:   ui.View(func() { a.detailWindowView(id) }),
	}))
	a.detailWins[id] = w
	a.markDetailWinOpen(id, true)
	a.post(func() {})
	w.OnClosed(func() {
		if a.detailWins[id] == w {
			delete(a.detailWins, id)
			a.markDetailWinOpen(id, false)
			a.post(func() {})
		}
	})
}

func (a *app) closeDetailWindow(id string) {
	if w, ok := a.detailWins[id]; ok {
		delete(a.detailWins, id)
		a.markDetailWinOpen(id, false)
		if w != nil {
			w.Close()
		}
	}
}

func (a *app) closeDetailWindows() {
	for id, w := range a.detailWins {
		delete(a.detailWins, id)
		a.markDetailWinOpen(id, false)
		if w != nil {
			w.Close()
		}
	}
}

func (a *app) redrawDetailWindows() {
	for _, w := range a.detailWins {
		if w != nil {
			w.Update(func() {})
		}
	}
}

func (a *app) detailWindowView(id string) {
	a.ensureRev()
	applySkin()
	ui.Effect(func() {
		_ = skinSig.Get()
		_ = themeModeSig.Get()
		applySkin()
	})
	w := a.detailWins[id]
	showData := ui.NewSignal(false)
	ui.Watch(func() uint64 {
		_ = a.ensureBarItemRev(id).Get()
		if inst := a.barInsts[id]; inst != nil {
			return inst.Snapshot().DetailSeq
		}
		return 0
	}, func(seq, prev uint64) {
		if seq > prev && showData.Peek() {
			showData.Set(false)
		}
	})
	dataMotion := newBarMotion()
	ui.Watch(showData.Get, func(visible, _ bool) {
		if visible {
			dataMotion.reveal(16, 0, 0.5)
		}
	})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.OverlayShortcut(0, ui.KeyEscape, func() {
		if showData.Peek() {
			showData.Set(false)
			return
		}
		if w != nil {
			w.Close()
		}
	})
	if ownControls {
		root.OverlayShortcut(ui.Ctrl, ui.KeyQ, func() {
			quitApp()
		})
	}
	root.Children(func() {
		c := ui.Current()
		type detailWinShellKey struct {
			skin          string
			mode          string
			lang          string
			id            string
			missing       bool
			title         string
			icName        string
			isBar         bool
			dataPage      bool
			hasDataToggle bool
		}
		ui.DynamicOn(func() detailWinShellKey {
			a.trackUI()
			_ = a.ensureBarItemRev(id).Get()
			_ = a.ensureBarRev().Get()
			sc, ok := a.store.Script(id)
			if !ok {
				return detailWinShellKey{
					skin:    skinSig.Get(),
					mode:    themeModeSig.Get(),
					lang:    langSig.Get(),
					id:      id,
					missing: true,
				}
			}
			title := a.scriptDisplayName(sc)
			decl, hasUI, pure := a.scriptDataCap(sc)
			dataPage := pure || (showData.Get() && decl != nil)
			icName := "layout-grid"
			if sc.IsBar() {
				if sp, err := a.barSpecOf(sc); err == nil {
					icName = barIconName(sp.Icon)
				}
			} else if !pure {
				if meta, err := a.metaOf(sc); err == nil && meta.Icon != "" {
					icName = meta.Icon
				}
			}
			return detailWinShellKey{
				skin:          skinSig.Get(),
				mode:          themeModeSig.Get(),
				lang:          langSig.Get(),
				id:            id,
				title:         title,
				icName:        icName,
				isBar:         sc.IsBar(),
				dataPage:      dataPage,
				hasDataToggle: hasUI && decl != nil && len(decl.Operations) > 0,
			}
		}, func(k detailWinShellKey) {
			p := pal()
			if k.missing {
				skinBackground(ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))).Children(func() {
					empty("layout-grid", tr("没有这个脚本"), "")
				})
				return
			}

			skinBackground(ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
				bar := skinTitleBar(ui.Row().Style(s.Width(s.Fill), s.Height(titleRow), s.Align(s.Center)).DragWindow())
				bar.Children(func() {
					if !ownControls {
						ui.Box().Style(s.Width(trafficInset), s.NoShrink(true))
					}
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 14, 0, 10), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
							widgetIcon(k.icName, 14, p.muted).Style(s.NoShrink(true))
							ui.Text(k.title).Style(s.FontSize(13.5), s.FontWeight(600), s.TextColor(p.text), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
							ui.Spacer()
						})
						if !k.dataPage && k.isBar {
							ui.Dynamic(func() {
								a.trackBarComponentUI(id)
								sc, ok := a.store.Script(id)
								if !ok {
									return
								}
								inst, snap, ok := a.barDetailChromeState(sc)
								if !ok || snap.DetailChrome == nil || snap.DetailChrome.TopCapsule == nil {
									return
								}
								if len(snap.DetailChrome.TopCapsule.Items) == 0 && snap.DetailChrome.TopCapsule.Label == "" {
									return
								}
								th := barThemeFor(barThemeAuto)
								opts := a.barDetailChromeOptions(id, "win", snap, inst)
								ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
									barui.RenderDetailCapsule(snap.DetailChrome.TopCapsule, th, opts, "detwin-"+id)
								})
								ui.Spacer()
							})
						}
						ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
							if !k.dataPage && k.isBar {
								ui.Dynamic(func() {
									a.trackBarComponentUI(id)
									sc, ok := a.store.Script(id)
									if !ok {
										return
									}
									sp, _ := a.barSpecOf(sc)
									hasCreds := len(sp.Credentials) > 0
									if hasCreds {
										_ = a.ensureRev().Get()
									}
									if inst, snap, ok := a.barDetailChromeState(sc); ok && snap.DetailChrome != nil && len(snap.DetailChrome.TopActions) > 0 {
										th := barThemeFor(barThemeAuto)
										opts := a.barDetailChromeOptions(id, "win", snap, inst)
										ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(5)).Children(func() {
											barui.RenderDetailChromeActions(snap.DetailChrome.TopActions, th, opts, "detwin-"+id)
										})
									}
									if hasCreds {
										a.barCredentialHealthPill(sc, "detwin-"+id)
									}
								})
							}
							if k.hasDataToggle {
								label := tr("数据详情")
								if k.dataPage {
									label = tr("组件详情")
								}
								paperToolbarBtn(label, false).OnClick(func() { showData.Set(!k.dataPage) })
							}
							if !k.dataPage && k.isBar {
								toolbarIconBtn("detwin-ref:"+id, "refresh-cw", tr("刷新数据"), false, false).OnClick(func() {
									a.refreshBar(id)
								})
							} else if !k.dataPage {
								toolbarIconBtn("detwin-ref:"+id, "refresh-cw", tr("刷新数据"), false, false).OnClick(func() {
									if sc, ok := a.store.Script(id); ok {
										a.refreshScript(sc)
									}
								})
							}
							toolbarIconBtn("detwin-main:"+id, "maximize-2", tr("在主窗口打开"), false, false).OnClick(func() {
								if w != nil {
									w.Close()
								}
								if k.dataPage {
									a.openDataDetail(id)
									a.showWindow()
								} else {
									a.openCard(id)
								}
							})
						})
					})
					if ownControls {
						a.windowButtons(w)
					}
				})

				if k.dataPage {
					ui.ScrollView().TrackScroll(a.scrollState("detwin:data:"+id)).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), dataMotion.style()).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
							ui.Dynamic(func() {
								a.trackUI()
								winW := float32(detailWindowWidth)
								if c != nil {
									if sz := c.Size().Get(); sz.Width > 0 {
										winW = sz.Width
									}
								}
								sc, ok := a.store.Script(id)
								if !ok {
									return
								}
								decl, _, _ := a.scriptDataCap(sc)
								a.fabricStage(pal(), sc, decl, winW < compactWidth, true)
							})
						})
					})
					return
				}
				if k.isBar {
					ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.DynamicOn(func() bool {
							if c != nil {
								if sz := c.Size().Get(); sz.Width > 0 {
									return sz.Width < compactWidth
								}
							}
							return false
						}, func(winCompact bool) {
							a.barFullDetailViewIn(id, barDetailHost{
								scope:       "win",
								scrollKey:   "detwin:bar:" + id,
								compact:     winCompact,
								showSubhead: false,
							})
						})
					})
					return
				}

				scroll := ui.ScrollView().Key(fmt.Sprintf("detwin-scroll:%s", id)).TrackScroll(a.scrollState("detwin:full:"+id)).
					Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
				scroll.Children(func() {
					ui.Dynamic(func() {
						a.trackUI()
						winW := float32(detailWindowWidth)
						winH := float32(detailWindowHeight)
						if c != nil {
							if sz := c.Size().Get(); sz.Width > 0 {
								winW, winH = sz.Width, sz.Height
							}
						}
						winCompact := winW < compactWidth
						sc, ok := a.store.Script(id)
						if !ok {
							return
						}
						meta, metaErr := a.metaOf(sc)
						_, vals := a.viewOf(sc.ID, meta.Dims)
						st := &runState{err: metaErr}
						if metaErr == nil {
							st = a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
							a.watchLive(sc.ID, meta)
						}
						padX := float32(24)
						if winCompact {
							padX = 14
						}
						bodyW := max(winW-2*padX, 240)
						bodyH := max(winH-titleRow, 240)
						chartH := clampF(bodyH-220, 240, 480)
						comp, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
						compSpec := engine.WidgetSpec{}
						if comp != nil {
							compSpec = comp.Spec()
						}
						_, hasPB := progressBarOf(viewRes)
						plot := !hasPB && compSpec.Capabilities.Plot
						if !plot {
							chartH = 300
						}
						ui.Column().Style(s.Width(s.Fill), s.Padding(16, padX, 24, padX), s.Gap(gapSection)).Children(func() {
							a.fullViewBodySized(sc, meta, st, bodyW, bodyH, chartH, winCompact, true)
						})
						a.handleFullViewChartKeys(root, sc, st)
					})
				})
			})
		})
	})
}
