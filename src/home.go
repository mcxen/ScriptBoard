package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// cardSizes are the base widths and heights of the home cards: small shows
// the headline only, medium adds a curve, large a chart you can hover over.
var cardSizes = [5][2]float32{
	{170, 128},
	{300, 208},
	{620, 400},
	{0, 208}, // wide: the width is the whole row's
	{0, 96},  // mini: only the number, the smallest card
}

const cardGap = 16

var weekdays = []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

// scale is the card scale the user chose, from 0.7 to 1.6.
func (a *app) scale() float32 {
	s := a.set.CardScale
	if s <= 0 {
		s = 1
	}
	return float32(math.Min(1.6, math.Max(0.7, s)))
}

// contentW is the width a page has for its content.
func (a *app) contentW() float32 {
	// Match pageIn's width cap using the main window's active route rather than shared cross-window globals.
	path := "/"
	if a.router != nil {
		path = a.router.Path()
	}
	return a.contentWidthFor(path)
}

// The split editor can project a Home card at its native grid width even
// though its own route and available preview area differ from Home.
func (a *app) contentWidthFor(path string) float32 {
	w := float32(960)
	if a.width > 0 {
		w = a.width
	}
	if !a.compact {
		w -= a.sidebarW()
	}
	w -= 2 * pad(a.compact)
	if limit := pageCap(a.set.ContentWidth, isDataRoute(path)); limit > 0 && w > limit {
		w = limit
	}
	return max(w, 120)
}

// sizeOf is the size of a home card: its own when the user gave it one, else
// the default.
func (a *app) sizeOf(id string) int {
	if n := a.set.Components[id].Home.Size; n != nil && *n >= 0 && *n <= sizeMini {
		return *n
	}
	return a.cardSize
}

func (a *app) homeScaleControl(compact bool) {
	if compact {
		return
	}
	p := pal()
	triggerH := float32(28)
	rad := float32(radControl)
	if isMac() {
		triggerH = 26
		rad = 0
	}
	scaleTrigger := ui.ButtonBase().
		Style(style.Height(triggerH), style.Padding(0, 9), style.Radius(rad), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
		Tooltip(tr("缩放比例"))
	if isMac() {
		bg := macFace
		if a.scalePopoverOpen {
			bg = macWhite
		}
		scaleTrigger = macBevel(scaleTrigger.Style(style.Background(bg), style.Hover(style.Background(macWhite))), a.scalePopoverOpen).Children(func() {
			ui.Text(fmtScale(a.scale())).Style(style.FontSize(fsCaption), style.FontFeatures("tnum"), style.TextColor(macBlack), style.NoWrap(true))
		})
	} else {
		bg := p.card
		bc := p.border
		fg := p.muted
		attrs := []style.Attr{style.Background(bg), style.BorderWidth(1), style.BorderColor(bc)}
		if a.scalePopoverOpen {
			bc = p.accent
			fg = p.accent
			attrs = []style.Attr{style.Background(bg), style.BorderWidth(1), style.BorderColor(bc)}
		} else {
			attrs = append(attrs, style.Hover(style.Background(p.hover)))
		}
		scaleTrigger = scaleTrigger.Style(attrs...).Children(func() {
			ui.Text(fmtScale(a.scale())).Style(style.FontSize(12), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(fg), style.NoWrap(true))
		})
	}
	scaleTrigger.OnClick(func() {
		a.scalePopoverOpen = !a.scalePopoverOpen
		a.bump()
	})
	openSig := bindOpenSig(&a.scalePopoverOpen, a.bump)
	ui.PopoverBase(scaleTrigger, openSig, func(panel ui.Element) {
		var pop ui.Element
		if isMac() {
			pop = macBevel(panel.Style(style.Width(220), style.Padding(12), style.Gap(10), style.Radius(0), style.Background(macPanel)), false)
		} else {
			sh := style.RGBA(28, 25, 23, 0.12)
			if p.dark {
				sh = style.RGBA(0, 0, 0, 0.42)
			}
			pop = panel.Style(
				style.Width(220), style.Padding(14), style.Gap(10), style.Radius(12),
				style.Background(elevatedBG(p)), style.BorderWidth(1), style.BorderColor(p.border),
				style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 28, Color: sh}),
			)
		}
		pop.Children(func() {
			ui.Row().Style(style.Align(style.Center)).Children(func() {
				ui.Text(tr("缩放比例")).Style(style.FontSize(fsSmall), style.FontWeight(600), style.TextColor(p.text))
				ui.Spacer()
				ui.Text(fmtScale(a.scale())).Style(style.FontSize(fsSmall), style.FontFeatures("tnum"), style.TextColor(p.muted))
			})
			slider(&a.set.CardScale, 0.7, 1.6, func() {
				a.set.CardScale = float64(a.scale())
				a.persistSettings()
				a.bump()
			}).Style(style.Width(192))
			if math.Abs(float64(a.scale())-1) > 0.01 {
				paperOutlineBtn(tr("恢复默认"), false).Style(style.Width(style.Fill)).OnClick(func() {
					a.set.CardScale = 1
					a.persistSettings()
					a.bump()
				})
			}
		})
	})
}

// homeView keeps the home scroll container and keyed card slots mounted across
// active resize drags and state bumps while rebuilding the outer shell when skin,
// palette darkness, language, compact mode, or empty state changes.
func (a *app) homeView(c *ui.Context, compact bool) {
	type homeShellKey struct {
		skin    string
		mode    string
		lang    string
		compact bool
		empty   bool
	}
	ui.DynamicOn(func() homeShellKey {
		a.trackUI()
		if c != nil {
			if sz := c.Size().Get(); sz.Width > 0 {
				a.width, a.height = sz.Width, sz.Height
			}
		}
		return homeShellKey{
			skin:    skinSig.Get(),
			mode:    themeModeSig.Get(),
			lang:    langSig.Get(),
			compact: compact,
			empty:   len(a.activeHomeScripts()) == 0,
		}
	}, func(_ homeShellKey) {
		a.homeWithContext(c, compact)
	})
}

// home renders the home dashboard (convenience entry point used by tests).
func (a *app) home(compact bool) {
	a.homeWithContext(nil, compact)
}

// homeWithContext is the overview or any user-customized dashboard view: the cards on a grid,
// in the order the user arranged them. In edit mode a card moves by its body and
// is resized by its corner, remembered independently per S/M/L preset.
func (a *app) homeWithContext(c *ui.Context, compact bool) {
	p := pal()
	homeHeader := func(actions func()) {
		activeView := a.activeHomeView()
		viewTitle := tr("总览")
		if activeView != nil {
			viewTitle = homeViewTitle(*activeView)
		}
		if isMac() {
			macHeader(viewTitle, "", actions)
			return
		}
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
			if compact {
				brandMark(18, p.text)
			}
			titleSize := float32(26)
			if compact {
				titleSize = 22
			}
			ui.Text(viewTitle).Style(style.FontSize(titleSize), style.FontWeight(600), style.LetterSpacing(-0.65), style.TextColor(p.text), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
			if actions != nil {
				ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(actions)
			}
		})
	}
	emptyNow := len(a.activeHomeScripts()) == 0
	homeScrollKey := "home"
	if v := a.activeHomeView(); v != nil && v.ID != "" {
		homeScrollKey = "home:" + v.ID
	}
	scrollEl := a.pageFullTracked(homeScrollKey, compact, func() {
		if compact {
			ui.Dynamic(func() {
				a.trackUI()
				scripts := a.activeHomeScripts()
				homeHeader(func() {
					a.refreshIconButton("mob-home-ref", "__home_view__", tr("刷新当前视图"), 28, 14, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
						a.refreshAllHome(scripts)
					})
					a.homeAddComponentButton(p, true)
					if a.editing {
						paperToolbarBtn(tr("完成"), true).OnClick(func() {
							a.editing = false
							a.rz = nil
							a.bump()
						})
					} else {
						paperToolbarBtn(tr("编辑布局"), false).OnClick(func() {
							a.editing = true
							a.bump()
						})
					}
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				a.homeViewTabs(p, false)
				ui.Spacer()
				ui.Dynamic(func() {
					a.trackUI()
					ui.Row().Style(style.NoShrink(true)).Children(func() {
						paperSegmented(&a.cardSize, func() {
							a.switchSizePreset(a.cardSize)
						}, tr("小"), tr("中"), tr("大"))
					})
				})
			})
		}
		if emptyNow {
			ui.Dynamic(func() {
				a.trackUI()
				if a.store.ScriptCount() == 0 {
					a.emptyComponentLibrary()
					return
				}
				activeView := a.activeHomeView()
				activeID := ""
				ic := "layout-grid"
				if activeView != nil {
					activeID = activeView.ID
					ic = homeViewIcon(*activeView)
				}
				card().Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12), style.Padding(28)).Children(func() {
						empty(ic, tr("当前视图还没有组件"), "")
						ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Gap(8)).Children(func() {
							primaryBtn(tr("添加组件")).OnClick(func() { a.openEditHomeViewEditor(activeID) })
							btn(tr("新建组件")).OnClick(a.openComponentCreator)
						})
					})
				})
			})
			return
		}
		a.homeGrid(c)
	})
	if a.store != nil {
		canvasMenuSig := a.contextMenuSignal("home:canvas")
		ui.ContextMenuBase(scrollEl, canvasMenuSig).Popup(func(panel ui.Element) {
			paperPopoverPanel(p, panel, 208).Children(func() {
				ui.Dynamic(func() {
					a.trackUI()
					closeCanvas := func() {
						canvasMenuSig.Set(false)
						a.bump()
					}
					activeID := ""
					isAll := true
					if activeView := a.activeHomeView(); activeView != nil {
						activeID = activeView.ID
						isAll = activeView.All
					}
					paperMenuRow("refresh-cw", nil, tr("刷新当前视图"), false, false).OnClick(func() {
						closeCanvas()
						a.refreshAllHome(a.activeHomeScripts())
					})
					editLbl := tr("编辑布局")
					if a.editing {
						editLbl = tr("完成")
					}
					paperMenuRow("layout-grid", nil, editLbl, a.editing, false).OnClick(func() {
						a.editing = !a.editing
						if !a.editing {
							a.rz = nil
						}
						closeCanvas()
					})
					paperMenuDivider(p)
					paperMenuRow("layout-grid", nil, tr("从组件库添加"), false, false).OnClick(func() {
						closeCanvas()
						a.openEditHomeViewEditor(activeID)
					})
					paperMenuRow("", lucideFilePlus2(), tr("新建组件"), false, false).OnClick(func() {
						closeCanvas()
						a.openComponentCreator()
					})
					paperMenuRow("upload", nil, tr("导入脚本 / .bar"), false, false).OnClick(func() {
						a.homeImportErr = ""
						a.homeImportOpen = true
						closeCanvas()
					})
					paperMenuDivider(p)
					paperMenuRow("", lucideFolderPlus(), tr("新建视图"), false, false).OnClick(func() {
						closeCanvas()
						a.openNewHomeViewEditor()
					})
					if !isAll {
						paperMenuRow("pencil-line", nil, tr("编辑视图"), false, false).OnClick(func() {
							closeCanvas()
							a.openEditHomeViewEditor(activeID)
						})
					}
				})
			})
		})
	}
	if a.homeRefresh == nil {
		a.homeRefresh = ui.NewSignal(false)
	}
	ui.Watch(func() bool {
		return a.homeRefresh.Get() && !a.anyHomeRefreshing(a.activeHomeScripts())
	}, func(stale, _ bool) {
		if stale {
			a.homeRefresh.Set(false)
		}
	})
	scrollEl.PullToRefresh(a.homeRefresh, func() {
		scripts := a.activeHomeScripts()
		a.refreshAllHome(scripts)
		if !a.anyHomeRefreshing(scripts) {
			a.homeRefresh.Set(false)
		}
	})
	ui.Dynamic(func() {
		a.trackUI()
		a.cardActionSheet()
	})
}

// fmtScale shows a scale as a percentage, such as 120%.
func fmtScale(s float32) string {
	return fmt.Sprintf("%d%%", int(math.Round(float64(s)*100)))
}

// card draws one script as a widget in its box: span is its columns on the
// page, w its width in DIPs.
func (a *app) card(sc store.Script, b store.CardBox, span int, w float32) {
	a.cardIn(sc, b, span, w, false)
}

func (a *app) cardIn(sc store.Script, b store.CardBox, span int, w float32, desktop bool) {
	p := pal()
	s := a.scale()
	if sc.IsBar() {
		a.barHomeCard(sc, b, span, w, s)
		return
	}
	surface := "home"
	if desktop {
		surface = "desktop"
	}
	m := a.presentComponent(sc, componentWindowRequest{Surface: surface})
	meta, idx, st := m.Meta, m.Dimensions, m.Run

	size := classOf(b)
	// A card with values to type in has room for them.
	inputs := meta.Inputs
	if size == 1 && len(inputs) > 1 {
		inputs = inputs[:1]
	}
	if size == 0 {
		inputs = nil
	}
	ready := st.err == nil && !st.loading
	var comp ComponentView
	var viewRes engine.Result
	var subStyle string
	if ready {
		comp, viewRes, subStyle = resolveComponent(st.res, a.styles[sc.ID])
	}
	pb, hasPB := progressBarOf(viewRes)
	hasPB = ready && hasPB
	// A card keeps the height its box gives it: a size is what the user chose.
	hasChart := ready && viewRes.Chart != nil && !hasPB
	compSpec := engine.WidgetSpec{}
	if comp != nil {
		compSpec = comp.Spec()
	}
	// Card box height is the card's actual target height (including any quick-entry inputs)
	// so cards with and without inputs share the exact same row baseline and snap grid.
	h := b.Height * s
	inputReserve := float32(len(inputs)) * 40
	// Reserve room at the foot for declarative card buttons (CardAction list) so
	// fixed-height KV/table lists never push the buttons past the clipped edge.
	var actionReserve float32
	actionListLimit := 3
	if ready && size > 0 && len(st.res.Actions) > 0 {
		actionReserve = 34
		actionListLimit = cardActionListLimitForHeight(b.Height)
	}
	title, iconName := tr(sc.Name), meta.Icon
	if ready {
		if st.res.Title != "" {
			title = st.res.Title
		}
		if st.res.Icon != "" {
			iconName = st.res.Icon
		}
	}
	narrow := w > 0 && w < 220
	bigSize := clampF(34*s, 24, 46)
	if narrow {
		bigSize = clampF(28*s, 22, 34)
	}
	// Compute chip state once so title width only reserves badge space when a
	// delta/gauge tag actually renders, and avoid calling summarize() twice per frame.
	var chartSum stats
	lay := layoutOf(st.res)
	chipOK := false
	if g := st.res.Chart; ready && g != nil && g.Type == "gauge" && g.Gauge != nil {
		chipOK = true
	} else if ready && size > 0 && lay.Delta != "hide" && len(st.res.Stats) == 0 {
		chartSum = summarize(st.res.Chart)
		chipOK = chartSum.ok
	}
	// What is left of the header for the title: the card less its padding, the
	// icon, the always-visible detail button (when available), a tag when there
	// is one, and the gaps. Secondary hover buttons float beside the detail button.
	hasDetailEntry, _, detailLabel, _, _ := a.detailEntryMeta(sc)
	detailReserve := float32(0)
	if !a.editing && hasDetailEntry {
		detailReserve = approxTextWidth(detailLabel, 11.5) + 34
	}
	padSide := 18 * s
	if narrow {
		padSide = 12 * s
	}
	titleW := w - 2*padSide - 13 - 8
	if detailReserve > 0 {
		titleW -= detailReserve + 6
	}
	if chipOK {
		if curLang() != langZH {
			titleW -= 64
		} else {
			titleW -= 52
		}
	}
	title = fitText(title, max(titleW, 44), fsCaption)

	showTitle := lay.Title == "show"
	// A wide card is a strip with a chart in it: the chart takes what the rest
	// of the content (the headline, the selectors, the detail line, the values to
	// type in) leaves, and the card grows when that is under 96, rather than the
	// content spilling out of it over the next card.
	wideChart := 120 * s
	if size == 3 && ready && !isCalendar(st.res.Chart) && st.res.Tiles == nil {
		if isBento(viewRes.Chart) {
			needBento := bentoWideHeight(viewRes.Chart.Bento, max(w-32*s, 200), s)
			if showTitle {
				needBento += 36 * s
			}
			if len(meta.Dims) > 0 && viewRes.Chart.Bento.DetailTable == nil {
				needBento += 34 * s
			}
			if len(meta.Vars) > 0 {
				needBento += 34 * s
			}
			needBento += float32(len(inputs)) * 44 * s
			h = max(h, needBento)
		} else {
			need := 32*s + 36*s // its padding, and the gaps between its parts
			if showTitle {
				need += 36 * s
			}
			if st.res.Big != "" {
				need += bigSize * 1.3
			}
			if st.res.Sub != "" || hasChart {
				need += 22 * s
			}
			if len(meta.Dims) > 0 {
				need += 34 * s
			}
			if len(meta.Vars) > 0 {
				need += 34 * s
			}
			if hasChart && hasChartDetail(st.res.Chart) {
				need += 22 * s // the detail line under the chart
			}
			if len(st.res.Stats) > 0 {
				need += 60 * s
			}
			need += float32(len(inputs)) * 44 * s
			if hasChart {
				wideChart = max(h-need, 96*s)
				h = need + wideChart
			} else if hasPB && len(pb.Items) > 0 {
				barNeed := float32(len(pb.Items)) * 44 * s
				h = max(h, need+barNeed)
			}
		}
	}
	if ready && isCalendar(st.res.Chart) && size >= 1 {
		// A month grid with lunar captions needs enough row height for two
		// lines per day (and up to 6 weeks in a month); never squeeze it into
		// the default card height where captions touch the next week's digits.
		needCal := float32(262)
		if showTitle {
			needCal += 32
		}
		h = max(h, needCal*s)
	}
	base := card().Style(style.Width(w), style.Overflow(style.Clip))
	if h > 0 {
		base = base.Style(style.Height(h))
	}
	// A card with a picture is the picture, edge to edge, unless its layout says
	// inline: its text and buttons are over it while the pointer is on it.
	cv := a.coverOf(sc, st.res, ready && !a.editing && lay.Image != "inline")
	var inline *imageDeck
	if cv == nil && ready && size > 0 && size != sizeMini {
		inline = a.imageDeck(sc, st.res)
	}
	padding := 18 * s
	if isMac() {
		padding = 13 * s
	} else if narrow {
		padding = 12 * s
	}
	if st.res.Tiles != nil {
		padding = min(padding, 12)
	}
	if cv != nil {
		padding = 0
	}
	availCalH := h - 2*padding - 6*s
	if showTitle {
		availCalH -= 32 * s
	}
	innerW := max(w-2*padding, 80)
	hovered := ui.NewSignal(false)
	hb := style.RGBA(28, 25, 23, 0.20)
	if p.dark {
		hb = style.RGBA(255, 255, 255, 0.20)
	}
	box := base.Style(
		style.Padding(padding), style.Gap(6*s), style.Cursor(style.CursorPointer),
		style.Hover(style.BorderWidth(1), style.BorderColor(hb)),
	).OnHover(func(in bool) {
		hovered.Set(in)
	})
	// The buttons show while the pointer is on the card (or while the card's
	// "..." popover menu is open). On narrow touch cards, long-press opens the
	// native ActionSheet instead of permanently stamping a floating toolbar over
	// the title and delta chip.
	moreOpen := a.cardMenuOpen("more:" + sc.ID)
	touchInline := a.touchUI() && (!narrow || cv != nil)
	alwaysShow := !a.editing && (*moreOpen || lay.Actions == "always" || touchInline || a.refreshActive(sc.ID))
	cardMenuItems := func(closeMenu func()) {
		a.renderHomeCardMenuItems(sc, closeMenu)
	}
	// A card is its content: its name is in a row of its own only when the layout
	// asks (title: "show"), and shows over it, with the buttons, on hover. The
	// height the row would take goes to the chart.
	lift := float32(0)
	if !showTitle {
		lift = 36 * s
	}
	// chip is the change of a curve, or what is left of a gauge: beside the
	// title, or on the summary line when there is no title (the hover panel is
	// at the top right, over the headline's line).
	chip := func() {
		if !chipOK {
			return
		}
		if g := st.res.Chart; g != nil && g.Type == "gauge" && g.Gauge != nil {
			_, frac := remaining(g.Gauge)
			tagBadge(fmt.Sprintf(tr("剩余 %.0f%%"), frac*100), tagFor(frac)).Style(style.NoShrink(true))
		} else {
			deltaChip(chartSum.pct).Style(style.NoShrink(true))
		}
	}
	el := box.Children(func() {
		if cv != nil {
			a.coverCard(sc, cv, st.res, coverLayout{w, h, desktop}, alwaysShow, hovered, cardMenuItems)
			return
		}
		if size == sizeMini {
			// The smallest card: its number and nothing else. A click opens the
			// full view and the right-click menu still picks a size.
			if ready && isCalendar(st.res.Chart) {
				a.calendarHomeCard(size, s, availCalH, innerW)
			} else {
				ui.Spacer()
				ui.Text(tickText("card:"+sc.ID, st.res.Big)).
					Style(style.FontSize(clampF(44*s, 28, 60)), style.FontWeight(350), style.LetterSpacing(-1.6), style.FontFeatures("tnum"), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…")).ContentTransition(ui.ContentTransition{Numeric: true})
			}
		} else {
			if showTitle {
				ui.Row().Style(style.MinHeight(24), style.Align(style.Center), style.Gap(6)).Children(func() {
					widgetIcon(iconName, 13, p.muted)
					// The title gives way, with an ellipsis, so the tag and detail
					// entry stay whole on a small card.
					ui.Row().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
						ui.Text(title).Style(style.FontSize(12), style.FontWeight(550), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
					})
					chip()
					if detailReserve > 0 {
						ui.Box().Style(style.Width(detailReserve), style.Height(1), style.NoShrink(true))
					}
				})
			}
			switch {
			case st.loading:
				ui.Spacer()
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					brandLoader(14, p.muted)
					ui.Text(tr("加载中…")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
				})
			case st.err != nil:
				ui.Text(st.err.Error()).Style(style.FontSize(fsTiny), style.TextColor(p.up))
			default:
				if st.res.QR != nil && st.res.QR.Value != "" {
					ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
						footerReserve := float32(0)
						if size > 0 && !a.editing && inline == nil && len(st.res.Actions) > 0 {
							footerReserve = 42
						}
						sz := min(min(innerW*0.8, float32(240)), max(100, h-2*padding-110-footerReserve))
						barui.NativeQRCode(st.res.QR.Value, sz)
						if st.res.QR.Label != "" {
							ui.Text(st.res.QR.Label).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true))
						}
						if footerReserve > 0 {
							a.renderCardActions(p, sc, st.res.Actions, nil, st.res.Pager)
						}
					})
					break
				}
				if st.res.Tiles != nil {
					available := h - 2*padding - 2
					if showTitle {
						available -= 24 + 6*s
					}
					a.tileBoard(sc, st, meta, innerW, available, false)
					break
				}
				if isCalendar(st.res.Chart) {
					a.calendarHomeCard(size, s, availCalH, innerW)
					break
				}
				// A card with no headline, or no summary, does not keep a line empty.
				// SelfHero widgets (clock, single-target countdown, and hero Bento boards) already draw a hero
				// display, so avoid duplicating Big above them.
				selfHero := hasChart && isSelfHeroResult(comp, viewRes, size)
				if st.res.Big != "" && !selfHero {
					renderHeroBig(p, sc.ID, st.res.Big, bigSize, s)
				}
				hasSub := lay.Summary != "hide" && st.res.Sub != "" && !isBentoHero(viewRes.Chart)
				subColor := p.muted
				subFS := fsSmall
				if st.res.Big == "--" {
					subColor = p.faint
					subFS = fsTiny
				}
				switch {
				case showTitle && hasSub:
					if st.res.Big == "--" {
						ui.Text(st.res.Sub).Style(style.FontSize(subFS), style.TextColor(subColor), style.LineHeight(1.45))
					} else {
						ui.Text(st.res.Sub).Style(style.FontSize(subFS), style.TextColor(subColor), style.SingleLine(true), style.Ellipsis("…"))
					}
				case !showTitle && hasSub && !chipOK:
					if st.res.Big == "--" {
						ui.Text(st.res.Sub).Style(style.FontSize(subFS), style.TextColor(subColor), style.LineHeight(1.45))
					} else {
						ui.Text(st.res.Sub).Style(style.FontSize(subFS), style.TextColor(subColor))
					}
				case !showTitle && (hasSub || chipOK):
					subGap := float32(8)
					if narrow {
						subGap = 6
					}
					// The summary, with the change beside it.
					ui.Row().Style(style.Align(style.Center), style.Gap(subGap)).Children(func() {
						if hasSub {
							ui.Row().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(func() {
								ui.Text(st.res.Sub).Style(style.FontSize(subFS), style.TextColor(subColor), style.SingleLine(true), style.Ellipsis("…"))
							})
						}
						chip()
					})
				}
				showLegend := a.legendShown(sc.ID, lay)
				if size > 0 {
					a.freshness(st, size)
					if inline != nil {
						a.imageCarousel(sc, st.res, inline, innerW, 120*s)
					}
				}
				renderBody := func() {
					switch size {
					case 0:
						if comp != nil && ((hasPB && len(pb.Items) > 0) || isBento(viewRes.Chart)) {
							comp.RenderCard(ComponentRenderReq{
								App: a, Script: sc, Result: viewRes, Style: subStyle,
								Size: 0, Width: innerW, Limit: 1, Now: a.now(),
							})
						}
					case 1:
						if hasPB {
							comp.RenderCard(ComponentRenderReq{
								App: a, Script: sc, Result: viewRes, Style: subStyle,
								Size: 1, Width: innerW, Limit: 2, Now: a.now(),
							})
							for _, in := range inputs {
								a.quickEntryWidth(sc.ID, in, innerW)
							}
							break
						}
						if comp == nil || !hasChart || (len(inputs) > 0 && b.Height-inputReserve < 152) {
							for _, in := range inputs {
								a.quickEntryWidth(sc.ID, in, innerW)
							}
							break
						}
						if !compSpec.Capabilities.TopAligned || ringVAlign(viewRes.Chart) == "middle" || ringVAlign(viewRes.Chart) == "bottom" {
							ui.Spacer()
						}
						sparkH := max(32, b.Height-154-inputReserve-actionReserve)*s + lift
						if !compSpec.Capabilities.TopAligned && len(st.res.Stats) > 0 && !isCalendar(viewRes.Chart) {
							// The stat strip takes the room a curve would have had.
							sparkH = max(24, b.Height-210-inputReserve-actionReserve)*s + lift
						}
						comp.RenderCard(ComponentRenderReq{
							App: a, Script: sc, Result: viewRes, Style: subStyle,
							Size: 1, Width: innerW, Height: sparkH, Limit: actionListLimit, Now: a.now(),
						})
						for _, in := range inputs {
							a.quickEntryWidth(sc.ID, in, innerW)
						}
					case 2, 3:
						if hasPB {
							a.dimRow(idx, meta.Dims)
							a.varRow(sc, meta)
							comp.RenderCard(ComponentRenderReq{
								App: a, Script: sc, Result: viewRes, Style: subStyle,
								Size: size, Width: innerW, Limit: 0, Now: a.now(),
							})
							for _, in := range inputs {
								a.quickEntryWidth(sc.ID, in, innerW)
							}
							break
						}
						// A completion chart or widget sits right under the summary; a curve is
						// pushed down to fill the card.
						if !hasChart || !compSpec.Capabilities.TopAligned || ringVAlign(viewRes.Chart) == "middle" || ringVAlign(viewRes.Chart) == "bottom" {
							ui.Spacer()
						}
						if !isBento(viewRes.Chart) || viewRes.Chart.Bento.DetailTable == nil {
							a.dimRow(idx, meta.Dims)
						}
						a.varRow(sc, meta)
						// A wide card is a strip: its chart is shorter than a large card's.
						chartH := max(96, b.Height-210-inputReserve-actionReserve)*s + lift
						if size == 3 {
							chartH = wideChart
						}
						if comp != nil && hasChart {
							sel := a.selOf("card:" + sc.ID)
							comp.RenderCard(ComponentRenderReq{
								App: a, Script: sc, Result: viewRes, Style: subStyle,
								Size: size, Width: innerW, Height: chartH, Selected: sel, Now: a.now(), Legend: showLegend,
							})
							if compSpec.Capabilities.HasDetail && !isCalendar(viewRes.Chart) {
								Detail(viewRes.Chart, sel)
							}
							if showLegend && compSpec.Capabilities.Plot {
								legendRow(viewRes.Chart)
							}
							if isProgress(viewRes.Chart) && ringVAlign(viewRes.Chart) != "bottom" {
								ui.Spacer()
							}
						}
						for _, in := range inputs {
							a.quickEntryWidth(sc.ID, in, innerW)
						}
					}
				}
				if actionReserve > 0 {
					ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Overflow(style.Clip)).Children(renderBody)
				} else {
					renderBody()
				}
				// The stats are their own block at the foot of the card, when the
				// layout keeps them. A medium card with bars or widgets has no room for them;
				// its full view has them.
				barsOnMedium := size == 1 && (hasPB || (hasChart && compSpec.Capabilities.TopAligned))
				if size > 0 && lay.Stats != "hide" && !barsOnMedium {
					cardStats(st.res.Stats)
				}
				if size > 0 && !a.editing && inline == nil {
					if st.res.Pager != nil {
						a.renderCardPager(p, sc, *st.res.Pager)
					}
					if len(st.res.Actions) > 0 {
						a.renderCardActions(p, sc, st.res.Actions, nil, st.res.Pager)
					}
				}
			}
		}
		if !a.editing && size != sizeMini {
			if !showTitle {
				a.hoverBar(sc, title, alwaysShow, hovered, w, true, cardMenuItems)
			} else {
				topOff := max(float32(4), padding-1)
				rightOff := max(float32(6), padding)
				ui.Row().Style(
					style.Position(style.Absolute), style.Top(topOff), style.Right(rightOff),
					style.Align(style.Center), style.Gap(4),
				).PassThrough(true).Children(func() {
					var hoverBox ui.Element
					if isMac() {
						hoverBox = macBevel(ui.Row().Style(style.Align(style.Center), style.Gap(2), style.Padding(1, 3), style.Radius(0), style.Background(macPanel)), false)
					} else {
						hoverBox = ui.Row().Style(
							style.Align(style.Center), style.Gap(2), style.Padding(1, 3), style.Radius(radControl),
							style.Background(elevatedBG(p).Alpha(0.95)), style.BorderWidth(1), style.BorderColor(p.border),
						)
					}
					revealOnHover(hoverBox, alwaysShow, hovered).Children(func() {
						a.refreshButton(sc, true)
						a.previewButton(sc, true)
						a.cardMoreButton(sc, true, cardMenuItems)
					})
					a.cardDetailButton(sc, false)
				})
			}
		}
		if a.editing {
			a.removeRow(sc)
		}
	})
	a.recordCardRenderedH(sc.ID, h/s)
	if !a.editing {
		el.OnLongPress(func() {
			a.hapticMedium()
			a.sheetScriptID = sc.ID
			a.sheetOpen = true
			a.bump()
		})
	}
	if a.editing {
		el = el.Drag(cardRef{sc.ID}).Style(style.Cursor(style.CursorGrab)).Label("card:" + sc.ID)
		applyEditCardBorder(el, p, a.rz != nil && a.rz.id == sc.ID)
		el.OnDrop(func(ref cardRef, _ ui.Point) {
			if ref.id != sc.ID {
				a.moveCard(ref.id, sc.ID)
			}
		})
	}
	var consumeSwipe func() bool
	if !a.editing {
		deck := cv
		if deck == nil {
			deck = inline
		}
		if deck != nil && deck.drag && len(deck.shown) > 1 {
			consumeSwipe = handleCardPagerDrag(el, deck.turn)
		} else if pager := st.res.Pager; deck == nil && pager != nil && pager.Drag && pager.Total > 1 {
			consumeSwipe = handleCardPagerDrag(el, func(delta int) {
				a.stepPageIndex(sc.ID, delta, pager.Total, pager.Wrap)
			})
		}
	}
	el.OnClick(func() {
		if !a.editing && (consumeSwipe == nil || !consumeSwipe()) {
			a.router.Push("/full/" + sc.ID)
		}
	})
}

func renderHeroBig(p palette, scriptID, raw string, bigSize, s float32) {
	if raw == "--" {
		ui.Text(raw).
			Style(style.FontSize(clampF(26*s, 20, 32)), style.FontWeight(350), style.TextColor(p.faint), style.SingleLine(true))
		return
	}
	if num, unit, ok := splitHeroUnit(raw); ok {
		unitFS := clampF(bigSize*0.44, 12, 16)
		ui.Row().Style(style.Align(style.Baseline), style.Gap(4)).Label(raw).Children(func() {
			ui.Text(tickText("card:"+scriptID, num)).
				Style(style.FontSize(bigSize), style.FontWeight(350), style.LetterSpacing(-1.3), style.FontFeatures("tnum"), style.TextColor(p.text), style.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			ui.Text(unit).
				Style(style.FontSize(unitFS), style.FontWeight(450), style.TextColor(p.muted), style.NoWrap(true))
		})
		return
	}
	ui.Text(tickText("card:"+scriptID, raw)).
		Style(style.FontSize(bigSize), style.FontWeight(350), style.LetterSpacing(-1.3), style.FontFeatures("tnum"), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis("…")).ContentTransition(ui.ContentTransition{Numeric: true})
}

func splitHeroUnit(raw string) (num, unit string, ok bool) {
	s := strings.TrimSpace(raw)
	idx := strings.LastIndexByte(s, ' ')
	if idx <= 0 || idx >= len(s)-1 {
		return "", "", false
	}
	num = strings.TrimSpace(s[:idx])
	unit = strings.TrimSpace(s[idx+1:])
	if num == "" || unit == "" {
		return "", "", false
	}
	first := num[0]
	if (first < '0' || first > '9') && first != '+' && first != '-' {
		return "", "", false
	}
	runes := 0
	for _, r := range unit {
		runes++
		if runes > 6 || (r >= '0' && r <= '9') || r == ':' || r == '/' {
			return "", "", false
		}
	}
	return num, unit, true
}

// renderHomeCardMenuItems draws the single unified menu shared by right-click,
// hover "..." popover, and cover cards for JS, table, and .bar widgets on Home.
func (a *app) renderHomeCardMenuItems(sc store.Script, closeMenu func()) {
	p := pal()
	curSize := classOf(a.boxOf(sc.ID))

	// Group 1: Inspect, refresh, and edit (consistent order for every card kind).
	if ok, _, _, menuLabel, _ := a.detailEntryMeta(sc); ok {
		paperMenuRow("", lucideExternalLink(), menuLabel, false, false).OnClick(func() {
			closeMenu()
			a.router.Push("/full/" + sc.ID)
		})
	}
	paperMenuRow("maximize-2", nil, tr("悬浮大图预览"), false, false).OnClick(func() {
		closeMenu()
		a.openHomePreview(sc.ID)
	})
	a.dataDetailMenuItem(sc, closeMenu)
	if !sc.IsTable() {
		paperMenuRow("refresh-cw", nil, tr("刷新数据"), false, false).OnClick(func() {
			closeMenu()
			if sc.IsBar() {
				a.refreshBar(sc.ID)
			} else {
				a.refreshScript(sc)
			}
		})
	}
	paperMenuRow("pencil-line", nil, tr("编辑组件"), false, false).OnClick(func() {
		closeMenu()
		a.router.Push("/edit/" + sc.ID)
	})

	// Group 2: Compact horizontal size selector (replaces 5 vertical menu rows).
	paperMenuDivider(p)
	ui.Column().Style(style.Width(style.Fill), style.Padding(4, 8, 5, 8), style.Gap(5)).Children(func() {
		ui.Text(tr("卡片尺寸")).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(p.muted))
		ui.Row().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
			for i, name := range sizeNames() {
				i, name := i, name
				selected := i == curSize
				fg, bg, bc := p.muted, p.chip, style.Transparent
				if selected {
					fg, bg, bc = p.accent, p.accentSoft, p.accent.Alpha(0.45)
				}
				if isMac() {
					fg, bg, bc = macBlack, macFace, macShade
					if selected {
						fg, bg, bc = macWhite, macAccent, macBlack
					}
				}
				rad := float32(6)
				if isMac() {
					rad = 0
				}
				ui.ButtonBase().Key(fmt.Sprintf("hcard-sz:%s:%d", sc.ID, i)).Style(
					style.Grow(1), style.MinWidth(0), style.Height(24), style.Padding(0, 2),
					style.Radius(rad), style.Background(bg), style.BorderWidth(1), style.BorderColor(bc),
					style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
					style.Hover(style.Background(func() style.Color {
						if selected {
							return bg
						}
						if isMac() {
							return macWhite
						}
						return p.hover
					}())),
				).Label(name).Children(func() {
					ui.Text(name).Style(style.FontSize(11), style.FontWeight(550), style.TextColor(fg), style.NoWrap(true))
				}).OnClick(func() {
					a.setSize(sc.ID, i)
					closeMenu()
				})
			}
		})
	})

	// Group 3: Placements, chart display options, and share.
	var hasLegend bool
	var viewRes engine.Result
	var compSpec engine.WidgetSpec
	var runSt *runState
	if !sc.IsBar() {
		m := a.presentComponent(sc, componentWindowRequest{Surface: "home"})
		runSt = m.Run
		if runSt != nil && runSt.err == nil && !runSt.loading {
			if comp, res, _ := resolveComponent(runSt.res, a.styles[sc.ID]); comp != nil {
				viewRes, compSpec = res, comp.Spec()
				hasLegend = compSpec.Capabilities.Plot && viewRes.Chart != nil && len(viewRes.Chart.Series) > 1
			}
		}
	}
	hasMenu := !isMobile() && a.componentSurfaceReason(sc, "menubar") == ""
	hasDesktop := !isMobile() && a.componentSurfaceReason(sc, "desktop") == ""
	var swaps []string
	if runSt != nil {
		swaps = visualSwapOptions(runSt.res)
	}
	if hasMenu || hasDesktop || hasLegend || sc.CommunityID != "" {
		paperMenuDivider(p)
	}
	if hasMenu {
		inBar := a.componentSurfaceOn(sc, "menubar")
		paperMenuRow("", barMenuBarSVG, tr("在菜单栏显示"), inBar, false).OnClick(func() {
			closeMenu()
			a.setComponentSurface(sc, "menubar", !inBar)
		})
	}
	if hasDesktop {
		deskOn := a.componentSurfaceOn(sc, "desktop")
		paperMenuRow("", desktopPinSVG, tr("固定到桌面"), deskOn, false).OnClick(func() {
			closeMenu()
			a.setComponentSurface(sc, "desktop", !deskOn)
		})
	}
	if hasLegend {
		legend := tr("隐藏图例")
		if a.componentConfig(sc).Home.LegendHidden {
			legend = tr("显示图例")
		}
		paperMenuRow("", nil, legend, false, false).OnClick(func() {
			a.toggleLegend(sc.ID)
			closeMenu()
		})
	}
	a.widgetShareMenuItem(sc.CommunityID, closeMenu)
	if len(swaps) > 1 && runSt != nil {
		paperMenuDivider(p)
		baseType := engine.ResultWidgetType(runSt.res)
		for _, target := range swaps {
			target := target
			if target == compSpec.Type {
				continue
			}
			label := tr("切换为 ") + widgetDisplayName(target)
			paperMenuRow("", nil, label, false, false).OnClick(func() {
				if target == baseType {
					a.setCardStyle(sc.ID, "")
				} else {
					a.setCardStyle(sc.ID, "view:"+target)
				}
				closeMenu()
			})
		}
	}

	// Group 4: Reversible removal (neutral) separated from permanent deletion (danger).
	paperMenuDivider(p)
	paperMenuRow("x", nil, a.removeFromHomeLabel(), false, false).OnClick(func() {
		closeMenu()
		a.removeFromHome(sc)
	})
	if a.canDelete(sc) {
		paperMenuDivider(p)
		paperMenuRow("trash-2", nil, tr("删除组件"), false, true).OnClick(func() {
			closeMenu()
			a.askDelete(sc)
		})
	}
}

// dimRow shows a row of options for each dimension, such as the range of
// days. The chosen options are kept in idx.
func (a *app) dimRow(idx []int, dims []engine.Dim) {
	p := pal()
	if len(dims) == 0 {
		return
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(14), style.Wrap(true)).Children(func() {
		for i, d := range dims {
			i, d := i, d
			labels := make([]string, len(d.Options))
			for j, o := range d.Options {
				labels[j] = o.Label
			}
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(d.Label).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
				segmented(&idx[i], a.bump, labels...)
			})
		}
	})
}

func clampF(v, lo, hi float32) float32 {
	return float32(math.Min(float64(hi), math.Max(float64(lo), float64(v))))
}

// tagFor colors a "remaining" tag: green while plenty is left, amber, then red.
func tagFor(frac float64) tagColor {
	switch {
	case frac <= 0.10:
		return tagError
	case frac <= 0.30:
		return tagWarning
	}
	return tagSuccess
}

// fitText shortens s with an ellipsis so that it is about width DIPs wide at
// font size fs, distinguishing CJK/fullwidth runes from narrow/wide Latin runes.
func fitText(s string, width, fs float32) string {
	var used float32
	ellipsisW := fs * 0.85
	for i, r := range s {
		w := runeWidthFactor(r) * fs
		if used+w > width {
			if i == 0 {
				return "…"
			}
			// Back off if needed so the ellipsis itself fits inside width.
			cut := i
			cur := used
			for cut > 0 && cur+ellipsisW > width {
				prevIdx := cut - 1
				for prevIdx > 0 && (s[prevIdx]&0xC0) == 0x80 {
					prevIdx--
				}
				pr := rune(0)
				for _, r2 := range s[prevIdx:cut] {
					pr = r2
					break
				}
				cur -= runeWidthFactor(pr) * fs
				cut = prevIdx
			}
			trimmed := strings.TrimRight(s[:cut], " ·")
			if trimmed == "" {
				return s[:i] + "…"
			}
			return trimmed + "…"
		}
		used += w
	}
	return s
}

func approxTextWidth(s string, fs float32) float32 {
	var w float32
	for _, r := range s {
		w += runeWidthFactor(r) * fs
	}
	return w
}

func runeWidthFactor(r rune) float32 {
	if r >= 0x2E80 {
		return 1.0
	}
	switch r {
	case 'i', 'l', 'j', 'I', '!', '|', '.', ',', ':', ';', '\'', ' ':
		return 0.32
	case 'f', 'r', 't', '-', '/', '(', ')', '[', ']':
		return 0.40
	case 'm', 'w', 'M', 'W':
		return 0.85
	}
	if r >= 'A' && r <= 'Z' {
		return 0.68
	}
	return 0.54
}

// removeRow is the × of a card in edit mode: it takes the card off the active
// view (or Overview). The script stays in 组件管理, where it can be restored.
func (a *app) removeRow(sc store.Script) {
	p := pal()
	tip := a.removeFromHomeLabel()
	b := ui.ButtonBase().Key("remove:"+sc.ID).
		Style(style.Position(style.Absolute), style.Top(6), style.Right(6), style.Width(22), style.Height(22), style.Radius(11), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
		Tooltip(tip).Label(tip)
	fg := p.muted
	if isMac() {
		b = macBevel(b.Style(style.Radius(0), style.Background(macFace)), false)
		fg = macBlack
	} else {
		b = b.Style(
			style.Background(p.chip.Alpha(0.92)), style.BorderWidth(1), style.BorderColor(p.hairline),
			style.Hover(style.Background(p.up.Alpha(0.14)), style.BorderColor(p.up.Alpha(0.45))),
		)
	}
	b.Children(func() {
		ui.Icon(icon("x")).Style(style.FontSize(13), style.TextColor(fg))
	}).OnClick(func() {
		a.removeFromHome(sc)
	})
}

func (a *app) removeFromHomeLabel() string {
	if v := a.activeHomeView(); v != nil && !v.All {
		return tr("从当前视图移除")
	}
	return tr("从总览移除")
}

// removeFromHome takes a script off the active Home view (or Overview home=false).
func (a *app) removeFromHome(sc store.Script) {
	if idx := a.activeHomeViewIndex(); idx >= 0 && !a.set.HomeViews[idx].All {
		viewID := a.set.HomeViews[idx].ID
		a.setComponentHomeView(sc, viewID, false)
		if a.componentConfig(sc).Home.Views[viewID].Position > 0 {
			return
		}
		a.pushToast(tr("已从当前视图移除"), "", "success", "", nil)
		return
	}
	a.setComponentHome(sc, false)
	if a.componentConfig(sc).Home.Visible {
		return
	}
	a.pushToast(tr("已从首页移除，在「组件」里可以再显示"), "", "success", "", nil)
}

func (a *app) pausedBarView(sc store.Script) {
	colors := pal()
	ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.Text(a.scriptDisplayName(sc)).Style(style.FontSize(fsBody), style.FontWeight(550), style.SingleLine(true), style.Ellipsis("…"))
		status := tr("已停用")
		if title := a.pausedBarTitles[sc.ID]; title != "" {
			status += " · " + title
		}
		ui.Text(status).Style(style.FontSize(fsSmall), style.FontFeatures("tnum"), style.TextColor(colors.muted))
		btn(tr("启用组件")).OnClick(func() {
			next := a.barPlacement(sc.ID)
			next.Enabled = true
			a.setBarPlacement(sc.ID, next)
			a.bump()
		})
	})
}

func cardViewportHeight(box store.CardBox, scale float32, detail bool) float32 {
	height := max(box.Height, 128) * scale
	if detail && classOf(box) != sizeMini {
		height -= 36
	}
	return max(1, height)
}

func (a *app) barHomeCard(sc store.Script, b store.CardBox, span int, w, s float32) {
	p := pal()
	m := a.presentComponent(sc, componentWindowRequest{Surface: "home", Theme: barThemeAuto})
	sp, th, snap := m.BarSpec, m.BarTheme, m.BarSnapshot
	title := a.scriptDisplayName(sc)
	if sc.Name == "" && sp.Title != "" {
		title = trMeta(sp.Title)
	}
	size := classOf(b)
	h := max(b.Height*s, 128*s)
	hovered := ui.NewSignal(false)
	el := card().Style(style.Width(w), style.Height(h), style.Overflow(style.Clip), style.Cursor(style.CursorPointer)).OnHover(func(in bool) {
		hovered.Set(in)
	})
	hasDetailEntry, _, _, _, _ := a.detailEntryMeta(sc)
	moreOpen := a.cardMenuOpen("more:" + sc.ID)
	touchInline := a.touchUI() && w >= 220
	alwaysShow := !a.editing && (*moreOpen || touchInline || a.refreshActive(sc.ID))
	barMenuItems := func(closeMenu func()) {
		a.renderHomeCardMenuItems(sc, closeMenu)
	}
	el.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Overflow(style.Clip)).Children(func() {
			if !a.barPlacement(sc.ID).Enabled {
				a.pausedBarView(sc)
			} else {
				contentH := cardViewportHeight(b, s, hasDetailEntry && !a.editing)
				a.embeddedBarContent(sc.ID, snap, th, "home", w, contentH)
			}
		})
		if hasDetailEntry && !a.editing && size != sizeMini {
			ui.Row().Style(
				style.Width(style.Fill), style.NoShrink(true),
				style.Align(style.Center), style.Padding(5, 10),
				style.BorderWidth(1, 0, 0, 0), style.BorderColor(p.hairline),
				style.Background(p.card),
			).Children(func() {
				ui.Spacer()
				a.cardDetailButton(sc, false)
			})
		}
		if !a.editing && size != sizeMini {
			a.hoverBar(sc, title, alwaysShow, hovered, w, false, barMenuItems)
		}
		if a.editing {
			a.removeRow(sc)
		}
	})
	a.recordCardRenderedH(sc.ID, h/s)
	if !a.editing {
		el.OnLongPress(func() {
			a.hapticMedium()
			a.sheetScriptID = sc.ID
			a.sheetOpen = true
			a.bump()
		})
	}
	if a.editing {
		el = el.Drag(cardRef{sc.ID}).Style(style.Cursor(style.CursorGrab)).Label("card:" + sc.ID)
		applyEditCardBorder(el, p, a.rz != nil && a.rz.id == sc.ID)
		el.OnDrop(func(ref cardRef, _ ui.Point) {
			if ref.id != sc.ID {
				a.moveCard(ref.id, sc.ID)
			}
		})
	}
	el.OnClick(func() {
		if !a.editing && hasDetailEntry {
			a.router.Push("/full/" + sc.ID)
		}
	})
}

func (a *app) cardActionSheet() {
	sc, ok := a.store.Script(a.sheetScriptID)
	if !ok {
		a.sheetOpen = false
		return
	}
	var actions []mobile.Action
	if a.hasDataDetail(sc) {
		actions = append(actions, mobile.Action{Label: tr("数据详情"), OnTap: func() { a.openDataDetail(sc.ID) }})
	}
	if sc.IsBar() {
		if ok, _, _, menuLabel, _ := a.detailEntryMeta(sc); ok {
			actions = append(actions, mobile.Action{Label: menuLabel, OnTap: func() { a.router.Push("/full/" + sc.ID) }})
		}
		actions = append(actions,
			mobile.Action{Label: tr("悬浮大图预览"), OnTap: func() { a.openHomePreview(sc.ID) }},
			mobile.Action{Label: tr("刷新数据"), OnTap: func() { a.refreshBar(sc.ID) }},
			mobile.Action{Label: tr("编辑"), OnTap: func() { a.router.Push("/edit/" + sc.ID) }},
		)
		if isMobile() {
			actions = append(actions, mobile.Action{Label: tr("分享脚本"), OnTap: func() { a.shareScript(sc) }})
		}
		actions = append(actions, mobile.Action{
			Label:       a.removeFromHomeLabel(),
			Destructive: true,
			OnTap:       func() { a.removeFromHome(sc) },
		})
		sheetSig := bindOpenSig(&a.sheetOpen, a.bump)
		mobile.ActionSheet(sheetSig, mobile.ActionSheetOptions{Title: tr(sc.Name), Cancel: tr("取消")}, actions...)
		return
	}

	meta, metaErr := a.metaOf(sc)
	_, vals := a.viewOf(sc.ID, meta.Dims)
	var st *runState
	if metaErr == nil {
		st = a.runs[a.runKeyOf(sc.ID, sc, meta, vals)]
	}
	curSize := classOf(a.boxOf(sc.ID))
	names := sizeNames()
	nextSize := (curSize + 1) % len(names)
	actions = append(actions,
		mobile.Action{Label: tr("悬浮大图预览"), OnTap: func() { a.openHomePreview(sc.ID) }},
		mobile.Action{Label: tr("刷新数据"), OnTap: func() { a.refreshScript(sc) }},
		mobile.Action{Label: tr("切换大小：") + names[nextSize], OnTap: func() { a.setSize(sc.ID, nextSize) }},
	)
	if st != nil && st.err == nil && !st.loading {
		comp, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
		if comp != nil && comp.Spec().Capabilities.Plot && viewRes.Chart != nil && len(viewRes.Chart.Series) > 1 {
			legendLbl := tr("隐藏图例")
			if a.componentConfig(sc).Home.LegendHidden {
				legendLbl = tr("显示图例")
			}
			actions = append(actions, mobile.Action{Label: legendLbl, OnTap: func() { a.toggleLegend(sc.ID) }})
		}
		if swaps := visualSwapOptions(st.res); len(swaps) > 1 && comp != nil {
			curType := comp.Spec().Type
			nextTarget := swaps[0]
			for i, target := range swaps {
				if target == curType {
					nextTarget = swaps[(i+1)%len(swaps)]
					break
				}
			}
			if nextTarget != curType {
				baseType := engine.ResultWidgetType(st.res)
				actions = append(actions, mobile.Action{
					Label: tr("切换为 ") + widgetDisplayName(nextTarget),
					OnTap: func() {
						if nextTarget == baseType {
							a.setCardStyle(sc.ID, "")
						} else {
							a.setCardStyle(sc.ID, "view:"+nextTarget)
						}
					},
				})
			}
		}
	}
	actions = append(actions, mobile.Action{Label: tr("编辑"), OnTap: func() { a.router.Push("/edit/" + sc.ID) }})
	if isMobile() {
		actions = append(actions, mobile.Action{Label: tr("分享脚本"), OnTap: func() { a.shareScript(sc) }})
	}
	actions = append(actions, mobile.Action{
		Label:       a.removeFromHomeLabel(),
		Destructive: true,
		OnTap:       func() { a.removeFromHome(sc) },
	})
	sheetSig := bindOpenSig(&a.sheetOpen, a.bump)
	mobile.ActionSheet(sheetSig, mobile.ActionSheetOptions{Title: tr(sc.Name), Cancel: tr("取消")}, actions...)
}
