package main

import (
	"encoding/json"
	"fmt"
	"sort"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

// fullView is the full-screen view of one script: its chart in the style and
// with the dimensions the user picks, the statistics, and what the script
// says about itself. 大图 gives the chart the whole window.
func (a *app) fullView(id string, compact bool) {
	a.fullViewWithContext(nil, id, compact)
}

func (a *app) fullViewWithContext(c *ui.Context, id string, compact bool) {
	type fullShellKey struct {
		skin     string
		mode     string
		lang     string
		compact  bool
		id       string
		fullMode int
		missing  bool
		pure     bool
		bar      bool
		noDetail bool
	}
	ui.DynamicOn(func() fullShellKey {
		a.trackUI()
		if c != nil {
			if sz := c.Size().Get(); sz.Width > 0 {
				a.width, a.height = sz.Width, sz.Height
			}
		}
		sc, ok := a.store.Script(id)
		fm := 0
		pure := false
		noDetail := false
		if ok {
			fm = a.fullModeOf(sc.ID)
			_, _, pure = a.scriptDataCap(sc)
			noDetail = !pure && !a.detailAvailable(sc)
		}
		return fullShellKey{
			skin:     skinSig.Get(),
			mode:     themeModeSig.Get(),
			lang:     langSig.Get(),
			compact:  compact,
			id:       id,
			fullMode: fm,
			missing:  !ok,
			pure:     pure,
			bar:      sc.IsBar(),
			noDetail: noDetail,
		}
	}, func(k fullShellKey) {
		if k.missing {
			a.pageTracked("full:missing", k.compact, func() {
				ui.Dynamic(func() {
					a.trackUI()
					subheader(a, tr("没有这个脚本"), "", nil)
				})
			})
			return
		}
		if k.pure {
			a.dataDetailPage(id, k.compact)
			return
		}
		if k.noDetail {
			a.pageTracked("full:nodetail:"+id, k.compact, func() {
				ui.Dynamic(func() {
					a.trackUI()
					sc, _ := a.store.Script(id)
					if k.compact {
						subheader(a, a.scriptDisplayName(sc), tr("无详情视图"), nil)
					}
					card().Style(mygostyle.Padding(20), mygostyle.Gap(12)).Children(func() {
						empty("layout-grid", tr("此组件未适配详情视图"), tr("该组件未声明详情窗口，请在组件配置页查看已适配的展示位置。"))
						ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
							primaryBtn(tr("前往组件设置")).OnClick(func() {
								a.router.Replace(componentEditorURL(id, ""))
							})
						})
					})
				})
			})
			return
		}
		if k.bar {
			a.barFullDetailView(id, k.compact)
			return
		}
		gap := float32(gapSection)
		if k.compact {
			gap = 12
		}
		fullRef := ensureBoolSig(&a.fullRefresh)
		switched := a.fullRefreshID != id
		a.fullRefreshID = id
		ui.Watch(func() bool {
			return fullRef.Get() && (switched || !a.isRefreshing(id))
		}, func(stale, _ bool) {
			if stale {
				fullRef.Set(false)
			}
		})

		// The whole window, as the home page: the tiles and the chart are sized to it.
		pageEl := a.pageFullTracked(fmt.Sprintf("full:%s:%d", id, k.fullMode), k.compact, func() {
			ui.Dynamic(func() {
				a.trackUI()
				if c != nil {
					if sz := c.Size().Get(); sz.Width > 0 {
						a.width, a.height = sz.Width, sz.Height
					}
				}
				sc, ok := a.store.Script(id)
				if !ok {
					subheader(a, tr("没有这个脚本"), "", nil)
					return
				}
				model := a.presentComponent(sc, componentWindowRequest{Surface: "detail"})
				meta, st := model.Meta, model.Run
				bodyCol := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(gap))
				bodyCol.Children(func() {
					// On desktop, the fused traffic-light top control bar owns Back, title,
					// view-mode tabs, Big mode, Refresh, Menu Bar pin, Reset, and Edit.
					// Compact/mobile renders its own in-page subheader and mode bar.
					if k.compact {
						_, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
						cal := isCalendar(st.res.Chart)
						_, hasPB := progressBarOf(viewRes)
						shown := shownImages(st.res.Images)
						gallery := len(shown) > 0 && !hasPB && st.res.Chart == nil
						sub := st.res.Title
						if cal || sub == tr(sc.Name) {
							sub = ""
						} else if gallery {
							sub = fmt.Sprintf(tr("共 %d 张"), len(shown))
						}
						subheader(a, tr(sc.Name), sub, func() {
							a.dataDetailButton(sc)
							if cal {
								actionIcon(icon("pencil-line"), tr("编辑"), false).OnClick(func() {
									a.router.Push("/edit/" + sc.ID)
									a.bump()
								})
								return
							}
							// A phone has room for icons, not for a row of buttons; 大图 gives
							// the chart the window's height, which a phone has none to spare.
							a.refreshButton(sc, true)
							a.resetIcon(sc)
							if isMobile() && !sc.IsTable() {
								actionIcon(lucideShare2(), tr("分享"), false).OnClick(func() {
									a.shareScript(sc)
								})
							}
							actionIcon(icon("pencil-line"), tr("编辑"), false).OnClick(func() {
								a.router.Push("/edit/" + sc.ID)
								a.bump()
							})
						})
					}

					a.fullViewBodyIn(sc, meta, st, a.contentW()-2*compactPad(k.compact), 0, k.compact, k.compact)
				})
				a.handleFullViewChartKeys(bodyCol, sc, st)
			})
		})
		pageEl.PullToRefresh(fullRef, func() {
			if sc, ok := a.store.Script(id); ok {
				a.refreshScript(sc)
			}
			if !a.isRefreshing(id) {
				fullRef.Set(false)
			}
			a.bump()
		})
	})
}

func (a *app) fullViewBody(sc store.Script, meta engine.Meta, st *runState, chartW, chartHOverride float32, compact bool) {
	a.fullViewBodySized(sc, meta, st, chartW, 0, chartHOverride, compact, true)
}

func (a *app) fullViewBodyIn(sc store.Script, meta engine.Meta, st *runState, chartW, chartHOverride float32, compact, showModeBar bool) {
	a.fullViewBodySized(sc, meta, st, chartW, a.height, chartHOverride, compact, showModeBar)
}

func (a *app) fullViewBodySized(sc store.Script, meta engine.Meta, st *runState, chartW, containerH, chartHOverride float32, compact, showModeBar bool) {
	p := pal()
	idx, _ := a.viewOf(sc.ID, meta.Dims)
	sel := a.selOf("full:" + sc.ID)
	pinned := a.pinnedSelOf(sc.ID)

	comp, viewRes, subStyle := resolveComponent(st.res, a.styles[sc.ID])
	compSpec := engine.WidgetSpec{}
	if comp != nil {
		compSpec = comp.Spec()
	}
	// Apply interactive series visibility filter for multi-series plots.
	rawChart := viewRes.Chart
	if compSpec.Capabilities.Plot && rawChart != nil && len(rawChart.Series) >= 2 {
		viewRes.Chart = a.filterVisibleSeries(sc.ID, rawChart)
	}
	_, hasPB := progressBarOf(viewRes)
	shown := shownImages(st.res.Images)
	gallery := len(shown) > 0 && !hasPB && st.res.Chart == nil
	plot := !hasPB && compSpec.Capabilities.Plot
	viewMode, extractedTable := a.resultDetailMode(sc.ID, st)
	// Keep selection synchronized with pinned index when pointer is outside.
	if plot && viewMode == 0 && *pinned >= 0 {
		if n := count(viewRes.Chart); *pinned >= n {
			*pinned = n - 1
		}
		if *sel < 0 && *pinned >= 0 {
			*sel = *pinned
		}
	}

	switch {
	case st.loading:
		card().Children(func() { loadingBlock(tr("加载中…"), "") })
		return
	case st.err != nil:
		card().Style(mygostyle.Padding(16)).Children(func() {
			ui.Text(st.err.Error()).Style(mygostyle.TextColor(p.up))
		})
		return
	}
	res := st.res
	bodyW := chartW + 2*compactPad(compact)
	if isCalendar(res.Chart) {
		a.calendarPageIn(sel, bodyW, containerH, compact)
		a.infoBlock(sc, meta, compact)
		return
	}

	// Data view mode switcher: Visual | Data Table | Raw Data Inspector.
	// On desktop /full/{id}, the fused top bar renders this control instead.
	if showModeBar {
		a.fullViewModeBar(sc.ID, viewMode, extractedTable != nil, false)
	}

	if viewMode == 1 && extractedTable != nil {
		card().Style(mygostyle.Padding(compactPad(compact)), mygostyle.Gap(gapItem)).Children(func() {
			if len(meta.Dims) > 0 || len(meta.Vars) > 0 {
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(18), mygostyle.Wrap(true)).Children(func() {
					a.dimRow(idx, meta.Dims)
					a.varRow(sc, meta)
				})
			}
			a.tableWidgetView("fullmode:"+sc.ID, extractedTable, true, 0)
		})
		a.infoBlock(sc, meta, compact)
		return
	}
	if viewMode == 2 {
		a.rawInspectorCard(sc, meta, res, compact)
		a.infoBlock(sc, meta, compact)
		return
	}

	if res.QR != nil && res.QR.Value != "" {
		card().Style(mygostyle.Padding(18), mygostyle.Align(mygostyle.Center), mygostyle.Gap(10)).Children(func() {
			barui.NativeQRCode(res.QR.Value, 220)
			if res.QR.Label != "" {
				ui.Text(res.QR.Label).Style(mygostyle.FontSize(fsBody), mygostyle.FontWeight(600))
			}
			if res.QR.Sub != "" {
				ui.Text(res.QR.Sub).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
			}
		})
		return
	}
	if res.Tiles != nil {
		card().Style(mygostyle.Padding(16), mygostyle.Gap(12), mygostyle.Width(mygostyle.Fill)).Children(func() {
			a.tileBoard(sc, st, meta, chartW-32, 0, true)
		})
		a.infoBlock(sc, meta, compact)
		return
	}
	if gallery {
		// Image-centric script (such as Bing wallpapers): photo-first
		// gallery layout with text as quiet secondary metadata and Save.
		a.imageGalleryFullIn(sc, res, bodyW, containerH, compact)
		if len(res.Stats) > 0 {
			a.statsTiles(res.Stats)
		}
		if len(res.Lines) > 0 || len(res.Logs) > 0 {
			card().Style(mygostyle.Padding(16), mygostyle.Gap(4)).Children(func() {
				for _, line := range res.Lines {
					ui.Text(line).Style(mygostyle.FontSize(fsCaption))
				}
				for _, l := range res.Logs {
					ui.Text("log: "+l).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.muted))
				}
			})
		}
		a.infoBlock(sc, meta, compact)
		return
	}
	accent := accentFor(res, p.accent, p.dark)

	// The hero: the headline number, the controls, and the component or chart.
	card().Style(mygostyle.Padding(compactPad(compact)), mygostyle.Gap(gapItem)).Children(func() {
		selfHero := isSelfHeroResult(comp, viewRes, -1)
		showHeroHead := !selfHero && (res.Big != "" || res.Sub != "" || plot)
		if showHeroHead {
			heroFS := float32(46)
			heroIconFS := float32(42)
			if compact {
				heroFS = 38
				heroIconFS = 34
			}
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(12)).Children(func() {
				ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(4)).Children(func() {
					if res.Big != "" || plot {
						ui.Text(tickText("hero:"+sc.ID, heroText(viewRes, sel))).
							Style(mygostyle.FontSize(heroFS), mygostyle.FontWeight(300), mygostyle.LetterSpacing(-1.8), mygostyle.FontFeatures("tnum"), mygostyle.SingleLine(true), mygostyle.Ellipsis("…")).ContentTransition(ui.ContentTransition{Numeric: true})

					} else if res.Title != "" {
						ui.Text(res.Title).Style(mygostyle.FontSize(fsHeading), mygostyle.FontWeight(650), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
					}
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
						if plot {
							if cs := summarize(viewRes.Chart); cs.ok && len(res.Stats) == 0 && layoutOf(res).Delta != "hide" {
								deltaChip(cs.pct)
							}
						}
						if plot {
							if i := hoveredIndex(viewRes.Chart, sel); i >= 0 {
								detailRow(viewRes.Chart, i)
							} else if res.Sub != "" {
								ui.Text(res.Sub).Style(mygostyle.FontSize(fsCaption), mygostyle.TextColor(p.muted))
							}
						} else if res.Sub != "" {
							ui.Text(res.Sub).Style(mygostyle.FontSize(fsCaption), mygostyle.TextColor(p.muted))
						}
					})
				})
				widgetIcon(firstNonEmpty(res.Icon, meta.Icon), heroIconFS, accent)
			})
		}
		if a.status != "" {
			ui.Text(a.status).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.accent))
		}

		swaps := visualSwapOptions(res)
		plotOpts := []styleOpt(nil)
		if plot {
			plotOpts = stylesFor(viewRes.Chart)
		}
		showPlotStylePicker := len(plotOpts) > 1
		showBarStylePicker := hasPB
		showClockStylePicker := isClock(viewRes.Chart)
		showMatrixStylePicker := !plot && !showBarStylePicker && !showClockStylePicker && hasMatrixStyleOption(viewRes.Chart)
		if showPlotStylePicker || showBarStylePicker || showClockStylePicker || showMatrixStylePicker || len(swaps) > 1 || len(meta.Dims) > 0 || len(meta.Vars) > 0 {
			if showHeroHead {
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(p.hairline))
			}
			ctrlGap := float32(18)
			if compact {
				ctrlGap = 10
			}
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(ctrlGap), mygostyle.Wrap(true)).Children(func() {
				if len(swaps) > 1 {
					a.componentSwapPicker(sc.ID, swaps, compSpec.Type, compact)
				}
				if showPlotStylePicker {
					labels := make([]string, len(plotOpts))
					cur := 0
					want := resolveStyle(viewRes.Chart, subStyle)
					for i, o := range plotOpts {
						labels[i] = tr(o.label)
						if o.key == want {
							cur = i
						}
					}
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
						ui.Text(tr("样式")).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
						pick := choose
						if compact && len(labels) > 3 {
							pick = dropdown
						}
						pick(&cur, func() {
							a.setCardStyle(sc.ID, plotOpts[cur].key)
							a.bump()
						}, labels...)
					})
				} else if showBarStylePicker {
					a.progressBarStylePicker(sc.ID, viewRes, subStyle)
				} else if showClockStylePicker {
					a.clockStylePicker(sc.ID, viewRes.Chart.Clock, subStyle)
				} else if showMatrixStylePicker {
					a.matrixWidgetStylePicker(sc.ID, viewRes.Chart, subStyle)
				}
				a.dimRow(idx, meta.Dims)
				a.varRow(sc, meta)
			})
		}

		h := float32(340)
		if chartHOverride > 0 {
			h = chartHOverride
		} else if a.big && plot {
			h = max(340, a.height-340)
		}
		if compact {
			h = min(h, 300)
		}
		if comp != nil {
			comp.RenderFull(ComponentRenderReq{
				App: a, Script: sc, Result: viewRes, Style: subStyle,
				Size: -1, Width: max(chartW, 200), Height: h, Selected: sel, Pinned: pinned, Now: a.now(), Full: true,
			})
			if compSpec.Capabilities.HasDetail {
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(10), mygostyle.Wrap(true)).Children(func() {
					Detail(viewRes.Chart, sel)
					if plot && *pinned >= 0 {
						btn(tr("取消固定")).Key("unpin:" + sc.ID).OnClick(func() {
							*pinned = -1
							*sel = -1
							a.bump()
						})
					} else if plot && !compact && count(viewRes.Chart) > 1 {
						ui.Text(tr("←/→ 逐点查看 · 点击固定")).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.faint))
					}
				})
			}
			if plot && rawChart != nil && len(rawChart.Series) >= 2 {
				a.interactiveLegendRow(sc.ID, rawChart)
			}
		}
		if len(meta.Inputs) > 0 {
			ui.Box().Style(mygostyle.Height(1), mygostyle.NoShrink(true), mygostyle.Background(p.hairline))
			ui.Column().Style(mygostyle.Gap(8), mygostyle.MaxWidth(420)).Children(func() {
				for _, in := range meta.Inputs {
					a.quickEntry(sc.ID, in)
				}
			})
		}
	})

	// The pictures of the script, as a carousel, with the history cleared by the
	// button under them.
	if shown := shownImages(res.Images); len(shown) > 0 {
		card().Style(mygostyle.Padding(compactPad(compact)), mygostyle.Gap(gapItem)).Children(func() {
			a.imageCarousel(sc, res, a.imageDeck(sc, res), max(chartW, 200), 360)
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				ui.Spacer()
				btn(tr("清空图片历史")).OnClick(func() {
					a.clearImages(sc)
					a.bump()
				})
			})
		})
	}

	switch {
	case len(res.Stats) > 0:
		a.statsTiles(res.Stats)
	case comp != nil && comp.SummaryTiles(a, viewRes):
	case hasPB:
		// progressBar has no chart statistics tiles.
	case a.widgetTiles(viewRes.Chart):
	case !a.kindTiles(viewRes.Chart):
		a.statTiles(summarize(viewRes.Chart))
	}

	if len(res.Lines) > 0 || len(res.Logs) > 0 {
		card().Style(mygostyle.Padding(16), mygostyle.Gap(4)).Children(func() {
			for _, line := range res.Lines {
				ui.Text(line).Style(mygostyle.FontSize(fsCaption))
			}
			for _, l := range res.Logs {
				ui.Text("log: "+l).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.muted))
			}
		})
	}
	a.infoBlock(sc, meta, compact)
}

func (a *app) handleFullViewChartKeys(el ui.Element, sc store.Script, st *runState) {
	if a.fullModeOf(sc.ID) != 0 || st.err != nil || st.loading {
		return
	}
	comp, viewRes, _ := resolveComponent(st.res, a.styles[sc.ID])
	if comp == nil || !comp.Spec().Capabilities.Plot {
		return
	}
	n := count(viewRes.Chart)
	if n <= 0 {
		return
	}
	sel := a.selOf("full:" + sc.ID)
	pinned := a.pinnedSelOf(sc.ID)
	stepTo := func(idx int) {
		idx = min(max(idx, 0), n-1)
		*pinned = idx
		*sel = idx
		a.bump()
	}
	el.OverlayShortcut(0, ui.KeyLeft, func() {
		cur := *sel
		if cur < 0 {
			cur = n - 1
		} else {
			cur--
		}
		stepTo(cur)
	})
	el.OverlayShortcut(0, ui.KeyRight, func() {
		cur := *sel
		if cur < 0 {
			cur = 0
		} else {
			cur++
		}
		stepTo(cur)
	})
	el.OverlayShortcut(0, ui.KeyHome, func() {
		stepTo(0)
	})
	el.OverlayShortcut(0, ui.KeyEnd, func() {
		stepTo(n - 1)
	})
}

func compactPad(compact bool) float32 {
	if compact {
		return 14
	}
	return 20
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// infoBlock says what the script is: where it comes from and what it reads.
func (a *app) infoBlock(sc store.Script, meta engine.Meta, compact bool) {
	p := pal()
	val := func(text string) func() {
		return func() {
			ui.Text(text).Style(mygostyle.FontSize(fsCaption), mygostyle.TextColor(p.muted))
		}
	}
	kind := originLabel(a.originOf(sc))
	if isPluginScript(sc.ID) {
		kind += " · " + sc.ID
	}
	if meta.Version != "" {
		kind += " · v" + meta.Version
	}
	r := spec.Resolve(meta).ForScript(sc)
	where := tr("电脑与手机")
	if pl := platformLabel(r); pl != "" {
		where = pl
	}
	needs := make([]string, len(r.Needs))
	for i, n := range r.Needs {
		needs[i] = needLabel(n)
	}
	rows := []row{
		{title: tr("来源"), control: val(kind)},
		{title: tr("平台"), control: val(where)},
		{title: tr("图标"), control: val(meta.Icon)},
		{title: tr("首页显示"), control: val(onOff(a.componentConfig(sc).Enabled && a.componentConfig(sc).Home.Visible && a.supportsCard(sc)))},
	}
	if len(needs) > 0 {
		rows = append(rows, row{title: tr("依赖"), control: val(joinNames(needs))})
	}
	if len(meta.Dims) > 0 {
		rows = append(rows, row{title: tr("可调维度"), control: val(dimNames(meta.Dims))})
	}
	if len(meta.Sources) > 0 {
		rows = append(rows, row{title: tr("数据来源"), control: val(sourceNames(meta.Sources))})
	}
	if len(meta.Feeds) > 0 {
		rows = append(rows, row{title: tr("数据源"), control: val(joinNames(meta.Feeds))})
	}
	if meta.NetProbe != nil {
		rounds := meta.NetProbe.Rounds
		if rounds <= 0 {
			rounds = 12
		}
		rows = append(rows, row{title: tr("网络探测"), control: val(fmt.Sprintf(tr("%d 轮连通性 + 网站分流"), rounds))})
	}
	// The details fold: one line with a summary, opened by its link. Closed,
	// they take a line at the foot of the page rather than a block.
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		label(tr("关于"))
		ui.Text(kind+" · "+where).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted), mygostyle.NoWrap(true))
		ui.Spacer()
		toggle := tr("展开")
		if a.aboutOpen {
			toggle = tr("收起")
		}
		ui.Text(toggle).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.accent), mygostyle.Cursor(mygostyle.CursorPointer)).OnClick(func() {
			a.aboutOpen = !a.aboutOpen
			a.bump()
		})
	})
	if a.aboutOpen {
		rows = append(rows, row{title: tr("数据"), note: tr("清空这个脚本取过的数据和历史，下次打开重新取"), control: func() {
			a.resetButton(sc)
		}})
		group("", compact, rows...)
	}
}

func joinNames(names []string) string {
	out := ""
	for i, n := range names {
		if i > 0 {
			out += "、"
		}
		out += n
	}
	return out
}

func onOff(b bool) string {
	if b {
		return tr("是")
	}
	return tr("否")
}

func dimNames(dims []engine.Dim) string {
	out := ""
	for i, d := range dims {
		if i > 0 {
			out += "、"
		}
		out += d.Label
	}
	return out
}

func sourceNames[V any](src map[string]V) string {
	out := ""
	for k := range src {
		if out != "" {
			out += "、"
		}
		out += k
	}
	return out
}

// hoveredIndex is the point the pointer is on, or -1 when none is chosen.
func hoveredIndex(ch *engine.Chart, sel *int) int {
	if ch == nil || sel == nil || *sel < 0 || *sel >= count(ch) {
		return -1
	}
	return *sel
}

// heroText is the headline figure of a full view: the newest value, or the
// value of the point under the pointer.
func heroText(res engine.Result, sel *int) string {
	ch := res.Chart
	i := hoveredIndex(ch, sel)
	switch {
	case i < 0:
		return res.Big
	case ch.Type == "candle" && i < len(ch.Candles):
		return fmt.Sprintf("%.2f", ch.Candles[i].C)
	case isPanels(ch):
		for _, sr := range ch.Panels[0].Series {
			if i < len(sr.Points) {
				return fmt.Sprintf("%.2f", sr.Points[i])
			}
		}
	}
	for _, sr := range ch.Series {
		if i < len(sr.Points) {
			return fmt.Sprintf("%.2f", sr.Points[i])
		}
	}
	return res.Big
}

// detailRow is the readout of the point under the pointer, as a quote board
// shows it under the price: its label, then the open, high, low and close of
// a candle, or the value of each line.
func detailRow(ch *engine.Chart, i int) {
	p := pal()
	label := fmt.Sprintf(tr("第 %d 个"), i+1)
	if i < len(ch.Labels) && ch.Labels[i] != "" {
		label = ch.Labels[i]
	}
	field := func(name, value string, color mygostyle.Color) {
		ui.Text(name).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
		ui.Text(value).Style(mygostyle.FontSize(fsSmall), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(color), mygostyle.NoWrap(true))
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(10), mygostyle.Wrap(true)).Children(func() {
		ui.Text(label).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted), mygostyle.NoWrap(true))
		if ch.Type == "candle" && i < len(ch.Candles) {
			cd := ch.Candles[i]
			up := p.up
			if cd.C < cd.O {
				up = p.down
			}
			field("O", fmt.Sprintf("%.2f", cd.O), p.text)
			field("H", fmt.Sprintf("%.2f", cd.H), p.text)
			field("L", fmt.Sprintf("%.2f", cd.L), p.text)
			field("C", fmt.Sprintf("%.2f", cd.C), up)
			return
		}
		series := ch.Series
		if isPanels(ch) {
			series = ch.Panels[0].Series
		}
		for _, sr := range series {
			if i < len(sr.Points) {
				field(sr.Name, fmt.Sprintf("%.2f", sr.Points[i]), p.text)
			}
		}
	})
}

func (a *app) fullModeOf(id string) int {
	if a.fullModes == nil {
		return 0
	}
	return a.fullModes[id]
}

func (a *app) setFullMode(id string, mode int) {
	if a.fullModes == nil {
		a.fullModes = map[string]int{}
	}
	a.fullModes[id] = mode
}

func (a *app) setCardStyle(id, style string) {
	if a.styles == nil {
		a.styles = map[string]string{}
	}
	if style == "" {
		delete(a.styles, id)
	} else {
		a.styles[id] = style
	}
	sc := a.configScript(id)
	a.prepareHomeConfig(&a.set, sc)
	a.set.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Style = style })
	a.persistSettings()
}

func (a *app) pinnedSelOf(id string) *int {
	if a.pinnedSels == nil {
		a.pinnedSels = map[string]*int{}
	}
	if p, ok := a.pinnedSels[id]; ok {
		return p
	}
	v := -1
	a.pinnedSels[id] = &v
	return &v
}

// filterVisibleSeries returns a shallow copy of ch containing only series not
// hidden by the user's interactive legend toggles.
func (a *app) filterVisibleSeries(id string, ch *engine.Chart) *engine.Chart {
	if ch == nil || len(ch.Series) < 2 || a.hiddenSeries == nil {
		return ch
	}
	hidden := a.hiddenSeries[id]
	if len(hidden) == 0 {
		return ch
	}
	var kept []engine.Series
	for i, sr := range ch.Series {
		if !hidden[i] {
			kept = append(kept, sr)
		}
	}
	if len(kept) == 0 {
		return ch
	}
	cp := *ch
	cp.Series = kept
	return &cp
}

func (a *app) toggleSeriesVisible(id string, idx, total int) {
	if a.hiddenSeries == nil {
		a.hiddenSeries = map[string]map[int]bool{}
	}
	m := a.hiddenSeries[id]
	if m == nil {
		m = map[int]bool{}
		a.hiddenSeries[id] = m
	}
	if m[idx] {
		delete(m, idx)
		return
	}
	// Never hide the last visible series.
	if len(m) >= total-1 {
		return
	}
	m[idx] = true
}

// interactiveLegendRow renders clickable series pills that toggle visibility on
// multi-series charts and auto-rescale the Y axis.
func (a *app) interactiveLegendRow(id string, ch *engine.Chart) {
	if ch == nil || len(ch.Series) < 2 {
		return
	}
	p := pal()
	hidden := map[int]bool(nil)
	if a.hiddenSeries != nil {
		hidden = a.hiddenSeries[id]
	}
	ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
		for i, sr := range ch.Series {
			i, sr := i, sr
			name := sr.Name
			if name == "" {
				name = fmt.Sprintf("#%d", i+1)
			}
			isHidden := hidden[i]
			col := adaptAccentColor(parseColor(sr.Color, seriesPalette[i%len(seriesPalette)]), p.dark)
			dotCol := col
			txtCol := p.text
			bg := p.chip
			if isHidden {
				dotCol = p.faint
				txtCol = p.faint
			}
			elAttrs := []mygostyle.Attr{
				mygostyle.Padding(4, 9), mygostyle.Radius(99), mygostyle.Gap(6),
				mygostyle.Align(mygostyle.Center), mygostyle.BorderWidth(1),
				mygostyle.BorderColor(p.hairline), mygostyle.Cursor(mygostyle.CursorPointer),
			}
			if !isHidden {
				elAttrs = append(elAttrs, mygostyle.Background(bg))
			}
			el := ui.ButtonBase().Key(fmt.Sprintf("leg:%s:%d", id, i)).Style(elAttrs...)
			el.Children(func() {
				ui.Box().Style(mygostyle.Width(8), mygostyle.Height(8), mygostyle.Radius(4), mygostyle.Background(dotCol), mygostyle.NoShrink(true))
				ui.Text(name).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(txtCol), mygostyle.NoWrap(true))
			}).OnClick(func() {
				a.toggleSeriesVisible(id, i, len(ch.Series))
				a.bump()
			})
		}
		if len(hidden) > 0 {
			ui.Text(tr("全部显示")).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.accent), mygostyle.Cursor(mygostyle.CursorPointer)).OnClick(func() {
				delete(a.hiddenSeries, id)
				a.bump()
			})
		}
	})
}

func (a *app) resultDetailMode(id string, st *runState) (int, *engine.TableSpec) {
	if st.loading || st.err != nil || isCalendar(st.res.Chart) {
		return 0, nil
	}
	var table *engine.TableSpec
	if !isTableWidget(st.res.Chart) {
		table = engine.ExtractTable(st.res, curLang())
	}
	mode := a.fullModeOf(id)
	if mode == 1 && table == nil {
		delete(a.fullModes, id)
		mode = 0
	}
	return mode, table
}

func (a *app) fullViewModeBar(id string, mode int, hasTable, top bool) {
	labels := []string{tr("可视化")}
	modes := []int{0}
	if hasTable {
		labels = append(labels, tr("数据表"))
		modes = append(modes, 1)
	}
	labels = append(labels, tr("原始数据"))
	modes = append(modes, 2)
	cur := 0
	for i, m := range modes {
		if m == mode {
			cur = i
		}
	}
	change := func() {
		a.setFullMode(id, modes[cur])
		a.bump()
	}
	if top {
		paperSegmented(&cur, change, labels...)
		return
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		choose(&cur, change, labels...)
	})
}

// visualSwapOptions lists compatible non-table visual components for res.
func visualSwapOptions(res engine.Result) []string {
	base := engine.ResultWidgetType(res)
	if base == "" || base == "line" || base == "dot" || base == "candle" || base == "combo" || base == "panels" {
		// Plot charts already have their dedicated style switcher (折线/面积/柱状/网格…).
		return nil
	}
	all := engine.SwappableTypes(res)
	out := make([]string, 0, len(all))
	for _, t := range all {
		if t == "table" && base != "table" {
			// Table inspection already has its own top-level "数据表" mode tab.
			continue
		}
		out = append(out, t)
	}
	return out
}

func widgetDisplayName(typ string) string {
	s, ok := engine.WidgetSpecOf(typ)
	if !ok {
		return typ
	}
	return s.DisplayName(curLang())
}

// componentSwapPicker lets the user swap between compatible component views at runtime.
func (a *app) componentSwapPicker(id string, swaps []string, activeType string, compact bool) {
	p := pal()
	labels := make([]string, len(swaps))
	cur := 0
	for i, t := range swaps {
		labels[i] = widgetDisplayName(t)
		if t == activeType {
			cur = i
		}
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		ui.Text(tr("视图")).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
		pick := choose
		if compact && len(labels) > 3 {
			pick = dropdown
		}
		pick(&cur, func() {
			chosen := swaps[cur]
			if cur == 0 {
				a.setCardStyle(id, "")
			} else {
				a.setCardStyle(id, "view:"+chosen)
			}
			a.bump()
		}, labels...)
	})
}

// progressBarStylePicker switches a progressBar between neon / matrix / gradient / solid / segmented.
func (a *app) progressBarStylePicker(id string, res engine.Result, subStyle string) {
	p := pal()
	pb, ok := progressBarOf(res)
	if !ok {
		return
	}
	opts := []struct{ key, label string }{
		{"neon", "霓虹灯"},
		{"matrix", "点阵灯"},
		{"gradient", "渐变"},
		{"solid", "纯色"},
		{"segmented", "分段"},
	}
	curStyle := subStyle
	if curStyle == "" {
		curStyle = pb.Style
	}
	if curStyle == "" {
		curStyle = "solid"
	}
	cur := 0
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = tr(o.label)
		if o.key == curStyle {
			cur = i
		}
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		ui.Text(tr("进度条风格")).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
		choose(&cur, func() {
			swap, _ := parseViewOverride(a.styles[id])
			if swap != "" {
				a.setCardStyle(id, "view:"+swap+":"+opts[cur].key)
			} else {
				a.setCardStyle(id, opts[cur].key)
			}
			a.bump()
		}, labels...)
	})
}

// clockStylePicker switches a clock widget between analog, digital, matrix, and world styles.
func (a *app) clockStylePicker(id string, spec *engine.ClockSpec, subStyle string) {
	p := pal()
	opts := []struct{ key, label string }{
		{"analog", "指针表盘"},
		{"digital", "数字"},
		{"matrix", "点阵灯"},
	}
	if spec != nil && len(spec.Zones) > 0 {
		opts = append(opts, struct{ key, label string }{"world", "世界时钟"})
	}
	curStyle := subStyle
	if curStyle == "" && spec != nil {
		curStyle = spec.Style
	}
	if curStyle == "" {
		curStyle = "analog"
	}
	cur := 0
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = tr(o.label)
		if o.key == curStyle {
			cur = i
		}
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		ui.Text(tr("时钟样式")).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
		choose(&cur, func() {
			a.setCardStyle(id, opts[cur].key)
			a.bump()
		}, labels...)
	})
}

func hasMatrixStyleOption(ch *engine.Chart) bool {
	if ch == nil {
		return false
	}
	switch ch.Type {
	case "donut", "progressRing", "gauge", "contrib":
		return true
	}
	return false
}

// matrixWidgetStylePicker lets donut, progressRing, gauge, and contrib toggle
// between their classic appearance and the Matrix LED dot style at runtime.
func (a *app) matrixWidgetStylePicker(id string, ch *engine.Chart, subStyle string) {
	if ch == nil {
		return
	}
	p := pal()
	var opts []struct{ key, label string }
	curStyle := subStyle
	switch ch.Type {
	case "donut":
		opts = []struct{ key, label string }{{"classic", "经典"}, {"matrix", "点阵灯"}}
		if curStyle == "" {
			if ch.Donut != nil && ch.Donut.Style == "matrix" {
				curStyle = "matrix"
			} else {
				curStyle = "classic"
			}
		}
	case "progressRing":
		opts = []struct{ key, label string }{{"gradient", "渐变"}, {"solid", "纯色"}, {"matrix", "点阵灯"}}
		if curStyle == "" {
			if ch.Ring != nil && ch.Ring.Fill != "" {
				curStyle = ch.Ring.Fill
			} else {
				curStyle = "gradient"
			}
		}
	case "gauge":
		opts = []struct{ key, label string }{{"classic", "经典"}, {"matrix", "点阵灯"}}
		if curStyle == "" {
			if ch.Gauge != nil && ch.Gauge.Style == "matrix" {
				curStyle = "matrix"
			} else {
				curStyle = "classic"
			}
		}
	case "contrib":
		opts = []struct{ key, label string }{{"classic", "方块"}, {"matrix", "点阵灯"}}
		if curStyle == "" {
			if ch.Contrib != nil && ch.Contrib.Style == "matrix" {
				curStyle = "matrix"
			} else {
				curStyle = "classic"
			}
		}
	default:
		return
	}
	cur := 0
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = tr(o.label)
		if o.key == curStyle {
			cur = i
		}
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
		ui.Text(tr("风格")).Style(mygostyle.FontSize(fsSmall), mygostyle.TextColor(p.muted))
		choose(&cur, func() {
			swap, _ := parseViewOverride(a.styles[id])
			if swap != "" {
				a.setCardStyle(id, "view:"+swap+":"+opts[cur].key)
			} else {
				a.setCardStyle(id, opts[cur].key)
			}
			a.bump()
		}, labels...)
	})
}

// rawInspectorCard displays structured diagnostic metadata, source fallback
// chains, and formatted JSON output for a script's latest result.
func (a *app) rawInspectorCard(sc store.Script, meta engine.Meta, res engine.Result, compact bool) {
	p := pal()
	rawBytes, _ := json.MarshalIndent(res, "", "  ")
	rawJSON := string(rawBytes)

	typ := engine.ResultWidgetType(res)
	if typ == "" {
		typ = "—"
	} else {
		typ = fmt.Sprintf("%s (%s)", widgetDisplayName(typ), typ)
	}
	dataTime := tr("未记录")
	if res.DataAt > 0 {
		dataTime = fmtTime(res.DataAt)
	}
	cacheState := tr("实时数据")
	if res.Stale {
		cacheState = tr("缓存回退")
	}

	card().Style(mygostyle.Padding(compactPad(compact)), mygostyle.Gap(gapItem)).Children(func() {
		ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(10), mygostyle.Wrap(true)).Children(func() {
			ui.Text(tr("原始数据")).Style(mygostyle.FontSize(fsHeading), mygostyle.FontWeight(650))
			chip(typ, p.accent, p.accent.Alpha(0.14))
			chip(cacheState, p.muted, p.chip)
			ui.Text(tr("数据时间")+" · "+dataTime).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.muted))
			ui.Spacer()
			btn(tr("复制 JSON")).OnClick(func() {
				copyText(rawJSON)
				a.status = tr("已复制 JSON")
				a.bump()
			})
		})
		if a.status != "" {
			ui.Text(a.status).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.accent))
		}
		if len(meta.Sources) > 0 {
			keys := make([]string, 0, len(meta.Sources))
			for k := range meta.Sources {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			ui.Column().Style(mygostyle.Gap(4), mygostyle.Padding(10, 12), mygostyle.Radius(radControl), mygostyle.Background(p.chip)).Children(func() {
				ui.Text(tr("数据来源")).Style(mygostyle.FontSize(fsTiny), mygostyle.FontWeight(650), mygostyle.TextColor(p.muted))
				for _, k := range keys {
					src := meta.Sources[k]
					line := fmt.Sprintf("%s: %s", k, src.URL)
					if len(src.Fallbacks) > 0 {
						line += fmt.Sprintf(tr("（+%d 个备选源）"), len(src.Fallbacks))
					}
					ui.Text(line).Style(mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.text))
				}
			})
		}
		ui.ScrollView().Key("raw-json:"+sc.ID).TrackScroll(a.scrollState("full:raw:"+sc.ID)).Style(mygostyle.Height(360), mygostyle.Padding(12), mygostyle.Radius(radControl), mygostyle.Background(p.chip)).Children(func() {
			ui.Text(rawJSON).Style(mygostyle.Font("monospace"), mygostyle.FontSize(fsTiny), mygostyle.TextColor(p.text))
		})
	})
}
