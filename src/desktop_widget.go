package main

import (
	"fmt"
	"runtime"
	"sort"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
)

const (
	desktopWidgetCornerRadius = 16
	desktopWidgetDefaultBarW  = 344
	desktopWidgetDefaultBarH  = 436
	desktopWidgetDefaultCardW = 340
	desktopWidgetDefaultCardH = 296
)

var desktopPinSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/></svg>`))

func (a *app) desktopWidgetOf(id string) store.DesktopWidget {
	if a.set.DesktopWidgets != nil {
		if cfg, ok := a.set.DesktopWidgets[id]; ok {
			return store.NormalizeDesktopWidget(cfg)
		}
	}
	return store.NormalizeDesktopWidget(store.DesktopWidget{AlwaysOnTop: true, AllWorkspaces: true})
}

func (a *app) isDesktopWidgetEnabled(id string) bool {
	if isMobile() || a.set.DesktopWidgets == nil {
		return false
	}
	cfg, ok := a.set.DesktopWidgets[id]
	return ok && cfg.Enabled
}

func (a *app) defaultDesktopWidgetFor(sc store.Script) store.DesktopWidget {
	cfg := store.DesktopWidget{
		Enabled:       true,
		AlwaysOnTop:   true,
		AllWorkspaces: true,
		Material:      "paper",
		Opacity:       1,
	}
	if sc.IsBar() {
		cfg.Width = desktopWidgetDefaultBarW
		cfg.Height = desktopWidgetDefaultBarH
		if sp, err := a.barSpecOf(sc); err == nil {
			if sp.Material == "glass" {
				cfg.Material = "glass"
			}
			if sc.ID != "agy-resets" && sc.ID != "agy-resets-desktop" {
				cfg.Width = 324
				cfg.Height = 368
			}
		}
		return store.NormalizeDesktopWidget(cfg)
	}
	box := a.boxOf(sc.ID)
	cfg.Width = desktopWidgetDefaultCardW
	cfg.Height = max(desktopWidgetDefaultCardH, int(box.Height)+16)
	if box.Span >= 6 {
		cfg.Width = 440
	}
	return store.NormalizeDesktopWidget(cfg)
}

func (a *app) setDesktopWidget(id string, cfg store.DesktopWidget) {
	if id == "" {
		return
	}
	cfg = store.NormalizeDesktopWidget(cfg)
	if a.set.DesktopWidgets == nil {
		a.set.DesktopWidgets = map[string]store.DesktopWidget{}
	}
	a.set.DesktopWidgets[id] = cfg
	a.persistSettings()
	a.syncDesktopWidgets()
	a.bump()
}

func (a *app) toggleDesktopWidget(id string) {
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	if a.isDesktopWidgetEnabled(id) {
		cfg := a.desktopWidgetOf(id)
		cfg.Enabled = false
		a.setDesktopWidget(id, cfg)
		return
	}
	var cfg store.DesktopWidget
	if a.set.DesktopWidgets != nil {
		if existing, exists := a.set.DesktopWidgets[id]; exists {
			cfg = existing
			cfg.Enabled = true
			if cfg.Width <= 0 || cfg.Height <= 0 {
				def := a.defaultDesktopWidgetFor(sc)
				if cfg.Width <= 0 {
					cfg.Width = def.Width
				}
				if cfg.Height <= 0 {
					cfg.Height = def.Height
				}
			}
		} else {
			cfg = a.defaultDesktopWidgetFor(sc)
		}
	} else {
		cfg = a.defaultDesktopWidgetFor(sc)
	}
	a.setDesktopWidget(id, cfg)
}

func (a *app) resetDesktopWidgetPosition(id string) {
	cfg := a.desktopWidgetOf(id)
	cfg.HasXY = false
	cfg.X = 0
	cfg.Y = 0
	a.setDesktopWidget(id, cfg)
	if w := a.desktopWins[id]; w != nil {
		dw, dh := a.desktopWidgetSize(id, cfg)
		x, y := a.resolveDesktopWidgetPos(connectedDisplays(), cfg, dw, dh, 0)
		w.SetPosition(x, y)
	}
}

func (a *app) desktopWidgetSize(id string, cfg store.DesktopWidget) (int, int) {
	w, h := cfg.Width, cfg.Height
	if w <= 0 || h <= 0 {
		if sc, ok := a.store.Script(id); ok {
			def := a.defaultDesktopWidgetFor(sc)
			if w <= 0 {
				w = def.Width
			}
			if h <= 0 {
				h = def.Height
			}
		} else {
			if w <= 0 {
				w = desktopWidgetDefaultCardW
			}
			if h <= 0 {
				h = desktopWidgetDefaultCardH
			}
		}
	}
	return w, h
}

func desktopWidgetVibrancy(material string) mygo.Vibrancy {
	switch material {
	case "glass":
		return mygo.VibrancyGlass
	case "vibrancy":
		return mygo.VibrancyPopover
	default:
		return mygo.VibrancyNone
	}
}

func (a *app) resolveDesktopWidgetPos(displays []displayInfo, cfg store.DesktopWidget, w, h, idx int) (int, int) {
	if len(displays) == 0 {
		if cfg.HasXY {
			return cfg.X, cfg.Y
		}
		return 820 - idx*24, 64 + idx*24
	}
	if cfg.HasXY {
		for _, d := range displays {
			wa := d.WorkArea
			if cfg.X >= wa.X-w/2 && cfg.X <= wa.X+wa.Width-32 && cfg.Y >= wa.Y-8 && cfg.Y <= wa.Y+wa.Height-24 {
				return cfg.X, cfg.Y
			}
		}
	}
	target := displays[0]
	for _, d := range displays {
		if d.Primary {
			target = d
			break
		}
	}
	if cfg.Display == "internal" || cfg.Display == "external" {
		wantInternal := cfg.Display == "internal"
		for _, d := range displays {
			if d.Internal == wantInternal {
				target = d
				break
			}
		}
	}
	wa := target.WorkArea
	x := wa.X + wa.Width - w - 24 - idx*28
	y := wa.Y + 24 + idx*28
	if x < wa.X+12 {
		x = wa.X + 12
	}
	if y+h > wa.Y+wa.Height-12 {
		y = max(wa.Y+12, wa.Y+wa.Height-h-12)
	}
	return x, y
}

func desktopWidgetStructSig(cfg store.DesktopWidget) string {
	return fmt.Sprintf("panel=%v", cfg.Panel)
}

// syncDesktopWidgets reconciles all pinned floating desktop widget windows with
// current settings and installed scripts.
func (a *app) syncDesktopWidgets() {
	if a.win == nil || isMobile() {
		return
	}
	if a.desktopWins == nil {
		a.desktopWins = map[string]*mygo.Window{}
	}
	if a.desktopWinSig == nil {
		a.desktopWinSig = map[string]string{}
	}

	desired := map[string]store.DesktopWidget{}
	var orderedIDs []string
	for id, raw := range a.set.DesktopWidgets {
		cfg := store.NormalizeDesktopWidget(raw)
		if !cfg.Enabled {
			continue
		}
		if _, ok := a.store.Script(id); !ok {
			continue
		}
		desired[id] = cfg
		orderedIDs = append(orderedIDs, id)
	}
	sort.Strings(orderedIDs)

	// Close windows that are no longer enabled or whose script was removed.
	for id := range a.desktopWins {
		if _, ok := desired[id]; !ok {
			a.closeDesktopWidget(id)
		}
	}

	displays := connectedDisplays()
	for idx, id := range orderedIDs {
		cfg := desired[id]
		a.syncOneDesktopWidget(id, cfg, displays, idx)
	}
}

func (a *app) syncOneDesktopWidget(id string, cfg store.DesktopWidget, displays []displayInfo, idx int) {
	sc, ok := a.store.Script(id)
	if !ok {
		a.closeDesktopWidget(id)
		return
	}
	w, h := a.desktopWidgetSize(id, cfg)
	sig := desktopWidgetStructSig(cfg)
	vib := desktopWidgetVibrancy(cfg.Material)

	if existing := a.desktopWins[id]; existing != nil {
		if a.desktopWinSig[id] != sig {
			a.closeDesktopWidget(id)
		} else {
			existing.SetAlwaysOnTop(cfg.AlwaysOnTop || cfg.Panel)
			existing.SetIgnoreMouseEvents(cfg.ClickThrough)
			existing.SetOpacity(cfg.Opacity)
			existing.SetVibrancy(vib)
			if cfg.Material == "glass" {
				existing.SetActiveAppearance(true)
			}
			if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
				existing.SetVisibleOnAllWorkspaces(cfg.AllWorkspaces || cfg.Panel)
			}
			b := existing.Bounds()
			if b.Width != w || b.Height != h {
				existing.SetSize(w, h)
			}
			if cfg.HasXY && (b.X != cfg.X || b.Y != cfg.Y) {
				existing.SetPosition(cfg.X, cfg.Y)
			}
			existing.Update(func() {})
			return
		}
	}

	x, y := a.resolveDesktopWidgetPos(displays, cfg, w, h, idx)
	title := a.scriptDisplayName(sc)
	if title == "" {
		title = sc.ID
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             title,
		Width:             w,
		Height:            h,
		MinWidth:          200,
		MinHeight:         110,
		X:                 x,
		Y:                 y,
		Frameless:         true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       cfg.AlwaysOnTop || cfg.Panel,
		Panel:             cfg.Panel,
		SkipTaskbar:       true,
		Transparent:       true,
		Vibrancy:          vib,
		CornerRadius:      desktopWidgetCornerRadius,
		Opacity:           cfg.Opacity,
		IgnoreMouseEvents: cfg.ClickThrough,
		Content:           ui.View(func() { a.desktopWidgetView(id) }),
	})
	if cfg.Material == "glass" {
		win.SetActiveAppearance(true)
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		win.SetVisibleOnAllWorkspaces(cfg.AllWorkspaces || cfg.Panel)
	}
	win.SetPosition(x, y)

	win.OnMove(func() {
		b := win.Bounds()
		cur := a.desktopWidgetOf(id)
		if !cur.Enabled {
			return
		}
		if b.X != cur.X || b.Y != cur.Y || !cur.HasXY {
			cur.X, cur.Y, cur.HasXY = b.X, b.Y, true
			a.set.DesktopWidgets[id] = cur
			a.persistSettings()
		}
	})
	win.OnResize(func() {
		b := win.Bounds()
		cur := a.desktopWidgetOf(id)
		if !cur.Enabled || b.Width < 200 || b.Height < 110 {
			return
		}
		if b.Width != cur.Width || b.Height != cur.Height {
			cur.Width, cur.Height = b.Width, b.Height
			a.set.DesktopWidgets[id] = cur
			a.persistSettings()
			a.bump()
		}
	})
	win.OnClosed(func() {
		if a.desktopWins[id] == win {
			delete(a.desktopWins, id)
			delete(a.desktopWinSig, id)
			if !a.quitting && a.isDesktopWidgetEnabled(id) {
				cur := a.desktopWidgetOf(id)
				cur.Enabled = false
				a.set.DesktopWidgets[id] = cur
				a.persistSettings()
				a.bump()
			}
		}
	})

	a.desktopWins[id] = win
	a.desktopWinSig[id] = sig
}

func (a *app) closeDesktopWidget(id string) {
	if a.desktopWins == nil {
		return
	}
	if w, ok := a.desktopWins[id]; ok {
		delete(a.desktopWins, id)
		delete(a.desktopWinSig, id)
		if w != nil {
			w.Close()
		}
	}
}

func (a *app) closeDesktopWidgets() {
	for id, w := range a.desktopWins {
		delete(a.desktopWins, id)
		delete(a.desktopWinSig, id)
		if w != nil {
			w.Close()
		}
	}
}

func (a *app) redrawDesktopWidgets() {
	for _, w := range a.desktopWins {
		if w != nil {
			w.Update(func() {})
		}
	}
}

// desktopWidgetStatusMap returns live window status keyed by widget ID for MCP.
func (a *app) desktopWidgetStatusMap() map[string]map[string]any {
	out := map[string]map[string]any{}
	if a.win == nil {
		return out
	}
	ch := make(chan map[string]map[string]any, 1)
	a.win.Update(func() {
		res := map[string]map[string]any{}
		for id, w := range a.desktopWins {
			if w == nil {
				continue
			}
			b := w.Bounds()
			res[id] = map[string]any{
				"open":   true,
				"x":      b.X,
				"y":      b.Y,
				"width":  b.Width,
				"height": b.Height,
			}
		}
		ch <- res
	})
	return <-ch
}

func (a *app) desktopWidgetSurfaceColors(p palette, material string) (bg s.Color, border s.Color) {
	switch material {
	case "glass":
		if p.dark {
			return s.RGBA(20, 20, 24, 0.72), s.RGBA(255, 255, 255, 0.16)
		}
		return s.RGBA(255, 255, 255, 0.74), s.RGBA(28, 25, 23, 0.12)
	case "vibrancy":
		if p.dark {
			return s.RGBA(24, 24, 28, 0.84), s.RGBA(255, 255, 255, 0.14)
		}
		return s.RGBA(250, 249, 246, 0.86), s.RGBA(28, 25, 23, 0.12)
	default: // "paper"
		return p.card, p.border
	}
}

// desktopWidgetView builds the frameless Paper & Ink / Glass UI for a pinned
// floating desktop widget window. Used both by native MyGo windows and by
// headless ui.NewTester verification tests.
func (a *app) desktopWidgetView(id string) {
	a.ensureRev()
	c := ui.Current()
	hovered := ui.NewSignal(false)

	ui.Dynamic(func() {
		a.trackBarUI()
		applySkin()
		p := pal()
		sc, ok := a.store.Script(id)
		if !ok {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Align(s.Center), s.Justify(s.Center), s.Background(p.card), s.Radius(desktopWidgetCornerRadius), s.BorderWidth(1), s.BorderColor(p.border)).Children(func() {
				ui.Text(tr("组件不存在")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
			return
		}
		cfg := a.desktopWidgetOf(id)
		dw, dh := a.desktopWidgetSize(id, cfg)
		if c != nil {
			if sz := c.Size().Get(); sz.Width > 0 && sz.Height > 0 {
				dw, dh = int(sz.Width), int(sz.Height)
			}
		}

		bg, border := a.desktopWidgetSurfaceColors(p, cfg.Material)
		rootAttrs := []s.Attr{
			s.Width(s.Fill), s.Height(s.Fill),
			s.Radius(desktopWidgetCornerRadius),
			s.Overflow(s.Clip),
		}
		if sc.IsBar() {
			rootAttrs = append(rootAttrs, s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
		} else if cfg.Material != "paper" {
			rootAttrs = append(rootAttrs, s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
		}

		root := ui.Box().Key("desktop-widget:" + id).Style(rootAttrs...).OnHover(func(in bool) {
			hovered.Set(in)
		})
		if !cfg.Locked {
			root = root.DragWindow()
		}

		// Native right-click context menu for fast desktop pin management.
		root.ContextMenu(func(m *ui.Menu) {
			m.Item(tr("刷新数据")).OnClick(func() {
				if sc.IsBar() {
					a.refreshBar(sc.ID)
				} else {
					a.refreshScript(sc)
				}
			})
			m.Separator()
			m.Item(tr("紧凑尺寸 (300×220)")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Width, next.Height = 300, 220
				a.setDesktopWidget(id, next)
			})
			m.Item(tr("标准尺寸 (344×396)")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Width, next.Height = 344, 396
				a.setDesktopWidget(id, next)
			})
			m.Item(tr("宽屏尺寸 (460×300)")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Width, next.Height = 460, 300
				a.setDesktopWidget(id, next)
			})
			m.Separator()
			m.Item(tr("材质：纸墨卡片")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Material = "paper"
				a.setDesktopWidget(id, next)
			})
			m.Item(tr("材质：毛玻璃")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Material = "vibrancy"
				a.setDesktopWidget(id, next)
			})
			m.Item(tr("材质：液态玻璃")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Material = "glass"
				a.setDesktopWidget(id, next)
			})
			m.Separator()
			pinLbl := tr("置顶显示")
			if cfg.AlwaysOnTop {
				pinLbl = tr("取消置顶")
			}
			m.Item(pinLbl).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.AlwaysOnTop = !next.AlwaysOnTop
				a.setDesktopWidget(id, next)
			})
			lockLbl := tr("锁定位置")
			if cfg.Locked {
				lockLbl = tr("解锁位置")
			}
			m.Item(lockLbl).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Locked = !next.Locked
				a.setDesktopWidget(id, next)
			})
			wsLbl := tr("跨桌面跟随")
			if cfg.AllWorkspaces {
				wsLbl = tr("仅当前桌面显示")
			}
			m.Item(wsLbl).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.AllWorkspaces = !next.AllWorkspaces
				a.setDesktopWidget(id, next)
			})
			m.Separator()
			m.Item(tr("重置位置")).OnClick(func() {
				a.resetDesktopWidgetPosition(id)
			})
			m.Item(tr("在主窗口打开")).OnClick(func() {
				a.showMain()
				if sc.IsBar() {
					a.router.Push("/bar/" + sc.ID)
				} else {
					a.router.Push("/full/" + sc.ID)
				}
			})
			m.Item(tr("关闭桌面组件")).OnClick(func() {
				next := a.desktopWidgetOf(id)
				next.Enabled = false
				a.setDesktopWidget(id, next)
			})
		})

		root.Children(func() {
			if sc.IsBar() {
				_, th, snap, _ := a.barSnapshotForTheme(sc, barThemeAuto)
				// Root owns the single window surface + hairline border, so render
				// the .bar panel frameless ("glass") to avoid nested card-in-card borders.
				deskScrollKey := "desktop:bar:" + sc.ID
				if pk := barui.PanelPageKey(snap); pk != "" {
					deskScrollKey += ":" + pk
				}
				ui.ScrollView().TrackScroll(a.scrollState(deskScrollKey)).Style(s.Width(s.Fill), s.Height(s.Fill)).Scrollbars(false).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						a.barRenderPanel(snap, th, float32(dw), "glass", "barui:"+sc.ID+":desktop", func(aid string) {
							a.invokeBarAction(sc.ID, aid)
						}, func(aid string, arg any) {
							a.invokeBarActionWithArg(sc.ID, aid, arg)
						})
					})
				})
			} else {
				// Render JS script or data table directly as the single card surface
				// (no nested card-within-card).
				span := 4
				if dw >= 420 {
					span = 6
				}
				box := store.CardBox{Span: span, Height: float32(dh) / a.scale()}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					a.card(sc, box, span, float32(dw))
				})
			}

			// Quiet hover-only floating control pill (top-right): hidden when idle
			// so data remains the unmistakable hero per Paper & Ink discipline.
			if !cfg.ClickThrough {
				pillBG := elevatedBG(p).Alpha(0.94)
				ctrlBar := revealOnHover(
					ui.Row().Style(
						s.Position(s.Absolute), s.Top(8), s.Right(8),
						s.Align(s.Center), s.Gap(2), s.Padding(2, 4),
						s.Radius(radControl+2), s.Background(pillBG),
						s.BorderWidth(1), s.BorderColor(p.border),
					),
					false, hovered,
				)
				ctrlBar.Children(func() {
					a.desktopMiniIconBtn("dw-ref:"+id, "refresh-cw", tr("刷新数据"), false, func() {
						if sc.IsBar() {
							a.refreshBar(sc.ID)
						} else {
							a.refreshScript(sc)
						}
					})
					pinTip := tr("置顶显示")
					if cfg.AlwaysOnTop {
						pinTip = tr("取消置顶")
					}
					a.desktopMiniIconBtn("dw-pin:"+id, "pin", pinTip, cfg.AlwaysOnTop, func() {
						next := a.desktopWidgetOf(id)
						next.AlwaysOnTop = !next.AlwaysOnTop
						a.setDesktopWidget(id, next)
					})
					a.desktopMiniIconBtn("dw-open:"+id, "maximize-2", tr("在主窗口打开"), false, func() {
						a.showMain()
						if sc.IsBar() {
							a.router.Push("/bar/" + sc.ID)
						} else {
							a.router.Push("/full/" + sc.ID)
						}
					})
					a.desktopMiniIconBtn("dw-close:"+id, "x", tr("关闭桌面组件"), false, func() {
						next := a.desktopWidgetOf(id)
						next.Enabled = false
						a.setDesktopWidget(id, next)
					})
				})
			}
		})
	})
}

func (a *app) desktopMiniIconBtn(key, iconName, tip string, active bool, onClick func()) {
	p := pal()
	fg := p.muted
	bg := s.Transparent
	if active {
		fg = p.accent
		bg = p.accentSoft
	}
	b := ui.ButtonBase().Key(key).Style(
		s.Width(22), s.Height(22), s.Radius(5),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(bg), s.Hover(s.Background(p.hover)),
		s.Cursor(s.CursorPointer),
	).Tooltip(tip).Label(tip)
	b.Children(func() {
		svg := icon(iconName)
		if iconName == "pin" {
			svg = desktopPinSVG
		}
		ui.Icon(svg).Style(s.FontSize(12), s.TextColor(fg))
	})
	b.OnClick(onClick)
}
