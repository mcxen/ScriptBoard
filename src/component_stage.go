package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

// Only presentation state belongs here. Neither selecting a viewport nor moving
// around the graph writes a preference, starts a second saved runtime, or
// copies the source into settings.
type componentEditorStage struct {
	id, lastSurface, pendingFocus string
	visual                        bool
	previewPercent                *ui.Signal[float32]
	detailZoom                    *ui.Signal[float32]
	detailPan                     *ui.ScrollState
}

type stageOutlet struct{ key, label, icon string }

var stageOutlets = []stageOutlet{
	{"home", "首页卡片", "layout-grid"},
	{"menubar", "菜单栏", "panel-top"},
	{"panel", "应用内面板", "panels-top-left"},
	{"desktop", "桌面悬浮窗", "monitor"},
	{"dock", "停靠栏", "panel-left"},
	{"detail", "详情", "maximize-2"},
	{"data", "数据工厂", "database"},
}

func stageOutletFor(key string) (stageOutlet, bool) {
	for _, outlet := range stageOutlets {
		if outlet.key == key {
			return outlet, true
		}
	}
	return stageOutlet{}, false
}

func stageCanShow(key string) bool {
	return key == "home" || key == "menubar" || key == "desktop" || key == "dock"
}

// Entry points that preselected the source tab before URL query support remain
// usable. Explicit URLs always win. Changing tabs replaces rather than stacks
// history: Back returns to the component list.
func (a *app) stageLocation(sc store.Script) (surface string, source bool) {
	query := a.router.Query("surface")
	if outlet, ok := stageOutletFor(strings.ToLower(query)); ok {
		if outlet.key == "data" || sc.SBAWindows == "" || sc.SBAWindows.Allows(outlet.key) {
			return outlet.key, false
		}
	}
	if query == "source" && sc.ID == a.stage.id {
		surface = a.stage.lastSurface
		if surface != "" && surface != "data" && sc.SBAWindows != "" && !sc.SBAWindows.Allows(surface) {
			surface = ""
		}
	}
	if surface == "" {
		switch {
		case a.effectiveBarStageMode(sc) == 1:
			surface = "data"
		case strings.HasPrefix(a.router.Path(), "/bar/") && a.componentSurfaceReason(sc, "panel") == "":
			surface = "panel"
		case sc.SBAPackage != "" || sc.IsBar():
			for _, key := range []string{strings.ToLower(sc.SBAPrimary), "home", "panel", "detail", "menubar", "desktop", "dock"} {
				if key != "" && a.componentSurfaceReason(sc, key) == "" {
					surface = key
					break
				}
			}
			if surface == "" {
				surface = "home"
			}
		default:
			surface = "home"
		}
	}
	_, saved := a.store.Script(sc.ID)
	source = query == "source" || (query == "" && (a.editMode == 1 || sc.IsBar() && a.barDetailTab == 1 || !saved))
	return
}

func (a *app) showStageSurface(key string) {
	if a.draft.ID == "" {
		return
	}
	a.stage.id, a.stage.lastSurface, a.stage.pendingFocus = a.draft.ID, key, key
	a.editMode, a.barDetailTab = 0, 0
	a.replaceComponentSurface(a.draft.ID, key)
	a.bump()
}

func (a *app) selectStageMode(source bool) {
	if a.draft.ID == "" {
		return
	}
	surface, _ := a.stageLocation(a.draft)
	if !source {
		a.showStageSurface(surface)
		return
	}
	a.openEditor(a.draft.ID) // reload only a clean draft if its source was updated elsewhere
	a.stage.id, a.stage.lastSurface = a.draft.ID, surface
	a.editMode = 1
	if a.draft.IsBar() {
		a.barDetailTab = 1
	}
	a.replaceComponentSurface(a.draft.ID, "source")
	a.bump()
}

// Stage controls always inspect the latest saved component, never a retained
// or partially edited source snapshot. An unsaved component may be previewed
// but does not create orphan configuration in the store.
func (a *app) stageComponent() (store.Script, bool) {
	if saved, ok := a.store.Script(a.draft.ID); ok {
		return saved, true
	}
	return a.draft, false
}

func (a *app) componentDetailPage(compact bool) {
	type shell struct {
		id, surface, skin, mode, lang, schema, archive string
		compact, source, saved, split                  bool
	}
	c := ui.Current()
	ui.DynamicOn(func() shell {
		a.trackUI()
		if c != nil {
			size := c.Size().Get()
			if size.Width > 0 {
				a.width, a.height = size.Width, size.Height
			}
		}
		sc, saved := a.stageComponent()
		surface, source := a.stageLocation(sc)
		key := shell{id: sc.ID, surface: surface, source: source, saved: saved, compact: compact,
			skin: skinSig.Get(), mode: themeModeSig.Get(), lang: langSig.Get()}
		if !source {
			key.schema, key.archive = sc.Source, sc.SBAPackage
			// Leave room for a panel and a usable form after the sidebar and docks.
			key.split = !compact && a.contentW() >= 670 && a.height >= 440
		} // saved definition replaces only this component; not on source keystrokes
		return key
	}, func(k shell) {
		p := pal()
		sc, _ := a.stageComponent()
		if k.id == "" {
			a.pageTracked("edit:empty", compact, func() {
				empty("pencil-line", tr("找不到组件"), "")
				btn(tr("返回组件管理")).OnClick(func() { a.router.Replace("/edit") })
			})
			return
		}
		if a.stage.id != k.id {
			a.stage = componentEditorStage{id: k.id, visual: !k.saved && !sc.IsTable() && !sc.IsBar() && a.visual.tplOpen}
		}
		a.stage.lastSurface = k.surface
		if k.source {
			a.editMode = 1
		} // saving the first draft must not move the user out of its editor
		if compact {
			ui.Column().Style(s.Padding(8, 12), s.Gap(5), s.NoShrink(true)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.BackButton(a.router)
					ui.Text(a.scriptDisplayName(sc)).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(fsBody), s.FontWeight(600))
					if k.saved && !k.source {
						a.detailEntryButton("stage-open-full", sc)
					}
					if k.saved && a.canDelete(sc) {
						toolbarIconBtn("stage-delete:"+sc.ID, "trash-2", tr("删除"), true, false).OnClick(func() { a.askDelete(sc) })
					}
					if k.source {
						primaryBtn(tr("保存")).Key("stage-save:" + k.id).OnClick(func() {
							if sc.IsTable() {
								a.saveTable()
							} else {
								a.saveDraft()
							}
							a.bump()
						})
					}
				})
				ui.Dynamic(func() {
					a.trackUI()
					if a.status != "" {
						hint(a.status)
					}
				})
			})
		}
		scrollKey := fmt.Sprintf("stage:%s:%t", k.id, k.source)
		build := func() {
			var params, access ui.Element
			mode := func() {
				idx := boolIdx(k.source)
				author := tr("源码")
				if sc.IsTable() {
					author = tr("表格")
				}
				segmented(&idx, func() { a.selectStageMode(idx == 1) }, tr("配置"), author).Key("stage-mode:" + sc.ID)
			}
			transfer := func() { ui.Dynamic(func() { a.trackUI(); a.transferPanel() }) }
			if k.source {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(mode)
				transfer()
				a.stageSource(sc, compact)
				return
			}

			menuOnly := a.specOf(sc).MenuOnly
			_, _, pure := a.scriptDataCap(sc)
			hidden := func(key string) bool {
				return !sc.SBAWindows.Allows(key) || pure || (menuOnly && (key == "home" || key == "desktop" || key == "dock"))
			}

			// Keep related actions together so they wrap as a group on narrow screens.
			showParams := k.saved && a.hasStageParameters(sc)
			tools := func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(5), s.MaxWidth(s.Fill), s.Wrap(true)).Children(func() {
					a.stagePreviewTools(sc, k.surface, compact)
					ui.Box().Style(s.Width(1), s.Height(15), s.Margin(0, 4), s.Background(p.border))
					if showParams {
						toolbarIconBtn("stage-node:parameters", "settings", tr("组件参数"), false, false).OnClick(func() {
							params.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
						})
					}
					toolbarIconBtn("stage-node:sources", "database", tr("数据源与权限"), false, false).OnClick(func() {
						access.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
					})
					mode()
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(5), s.NoShrink(true)).Children(func() {
				for _, out := range stageOutlets {
					if out.key == "data" {
						if d, _, _ := a.scriptDataCap(sc); d == nil && k.surface != out.key {
							continue
						}
					} else if hidden(out.key) && (sc.SBAWindows != "" || k.surface != out.key) {
						continue
					}
					reason := a.stageSurfaceReason(sc, out.key)
					b := previewButton("stage-node:", out, k.surface == out.key, reason)
					if a.stage.pendingFocus == out.key && k.surface == out.key {
						b.AutoFocus(ui.FocusOptions{PreventScroll: true})
						a.stage.pendingFocus = ""
					}
					b.OnClick(func() { a.showStageSurface(out.key) })
				}
				ui.Spacer()
				tools()
			})
			preview := func() { a.stagePreview(sc, k.surface, compact, k.split) }
			settings := func() {
				transfer()
				if !a.trusted(sc) {
					ui.Dynamic(func() { a.trackUI(); a.grantRows(sc) })
				}
				card().Key("stage-inspector:"+k.surface).Label(tr("显示位置设置")).Style(s.Width(s.Fill), s.Padding(14), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
						sectionTitle(tr("显示位置"))
						ui.Spacer()
						label(tr("启用组件"))
						a.stageVisibility(sc, "master", tr("切换组件启用状态"), k.saved)
					})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
						for _, out := range stageOutlets {
							if !stageCanShow(out.key) || hidden(out.key) {
								continue
							}
							reason := a.stageSurfaceReason(sc, out.key)
							item := ui.Row().Style(s.Align(s.Center), s.Gap(7))
							if k.split {
								item.Style(s.Width(s.Percent(47)), s.Justify(s.SpaceBetween))
							}
							item.Children(func() {
								label(tr(out.label)).Style(s.MinWidth(0), s.Shrink(1), s.Wrap(true)).Tooltip(reason)
								a.stageVisibility(sc, out.key, fmt.Sprintf(tr("显示位置：%s"), tr(out.label)), k.saved && reason == "")
							})
						}
					})
					// The preview already shows a disabled surface's reason.
					if a.stageSurfaceReason(sc, k.surface) == "" && a.hasStageInspector(sc, k.surface) {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
						a.stageInspector(sc, k.surface, k.saved, k.split)
					}
				})

				if showParams {
					params = card().Key("stage-parameters:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(9))
					params.Children(func() { a.stageParameters(sc) })
				}
				access = card().Key("stage-access:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(9))
				access.Children(func() {
					a.stageAccess(sc)
					if sc.SBAPackage != "" {
						a.stageSBAPackageInfo(sc)
						if !isMobile() || sc.SBAPrevious != "" {
							ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() { a.installedSBAExportButtons(sc) })
						}
					}
					if k.saved {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
						a.stageManageSection(sc)
					}
				})
			}
			viewport := func() ui.Element {
				return ui.Column().Key("stage-viewport:"+k.surface).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(9))
			}
			if !k.split {
				viewport().Children(preview)
				settings()
				return
			}
			// Keep the preview in place while the user scrolls to permissions,
			// session controls, storage or logs in the inspector.
			const initialShare, gap = 60, 18
			if a.stage.previewPercent == nil {
				a.stage.previewPercent = ui.NewSignal[float32](initialShare)
			}
			var left ui.Element
			panes := ui.SplitPercent(a.stage.previewPercent, func() {
				left = viewport().Style(s.Height(s.Fill)).Children(preview)
			}, func() {
				ui.ScrollView().TrackScroll(a.scrollState(scrollKey)).
					Style(s.Width(s.Fill), s.Height(s.Fill)).
					Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(0, 3, 6, 1), s.Gap(12)).Children(settings)
					})
			}).Gap(gap).Reset(initialShare).Limits(ui.SplitLimits{FirstMin: 310, SecondMin: 300, SecondMax: 540})
			panes.Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0))
			panes.Draw(func(canvas *ui.Painter, r ui.Rect) {
				// Keep a grip visible between the panes even before hover.
				x := r.X + left.Bounds().W + gap/2
				canvas.Fill(ui.Rect{X: x - 1.5, Y: r.Y + r.H/2 - 16, W: 3, H: 32}, p.muted.Alpha(.45), 1.5)
			})
		}
		if !k.split {
			a.pageFullTracked(scrollKey, compact, build)
			return
		}
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(padPage), s.Align(s.Center)).Children(func() {
			page := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(16))
			if limit := pageCap(widthMode.Load().(string), true); limit > 0 {
				page.Style(s.MaxWidth(limit))
			}
			page.Children(build)
		})
	})
}

func previewButton(prefix string, out stageOutlet, selected bool, reason string) ui.Element {
	p := pal()
	title := tr(out.label)
	b := paperToolbarIconBtn(prefix+out.key, out.icon, title, reason).Label(fmt.Sprintf(tr("预览：%s"), title))
	b.Role(ui.RoleToggleButton).Checked(selected)
	if selected {
		if isMac() {
			b.Style(s.BorderColor(macBlack), s.BorderWidth(2))
		} else {
			b.Style(s.Background(p.accentSoft), s.BorderColor(p.accent), s.BorderWidth(1))
		}
	} else {
		if !isMac() {
			b.Style(s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(p.hover)))
		}
		if reason != "" {
			b.Style(s.Opacity(.57))
		}
	}
	return b
}

func (a *app) stageSurfaceReason(sc store.Script, key string) string {
	if key == "data" {
		if d, _, _ := a.scriptDataCap(sc); d == nil {
			return tr("未声明数据操作。")
		}
		return ""
	}
	return a.componentSurfaceReason(sc, key)
}
func (a *app) stageVisibility(sc store.Script, key, title string, available bool) {
	read := func() bool {
		a.trackUI()
		current, _ := a.stageComponent()
		return a.componentSurfaceOn(current, key)
	}
	write := func(on bool) {
		if available {
			a.setComponentSurface(sc, key, on)
		}
	}
	id := "stage-visible:" + key
	decorate := func(b ui.Element) { b.Key(id).Label(title).Tooltip(title).Disabled(!available) }
	if isMac() {
		// Attach the accessible name and disabled state to the checkbox itself.
		ui.DynamicOn(read, func(on bool) {
			decorate(macCheck(&on, func() { write(on) }).Role(ui.RoleCheckBox).Checked(on))
		})
		return
	}
	decorate(a.boundSwitch(id, read, write))
}

func (a *app) stageSource(sc store.Script, compact bool) {
	if sc.IsTable() {
		ui.Dynamic(func() {
			a.trackUI()
			card().Style(s.Padding(14), s.Gap(12)).Children(func() {
				if compact {
					a.phoneTable()
				} else {
					a.tableForm(false, max(280, a.contentW()-60))
				}
			})
		})
		return
	}
	barSource := sc.IsBar()
	body := func() {
		if !barSource {
			choice := boolIdx(a.stage.visual)
			segmented(&choice, func() { a.stage.visual = choice == 1; a.bump() }, tr("代码"), tr("可视化")).Key("stage-author:" + sc.ID)
		}
		if !barSource && a.stage.visual {
			ui.Dynamic(func() { a.trackUI(); m, err := a.metaOf(a.draft); a.visualScriptEditor(compact, m, err) })
			return
		}
		ro := isPluginScript(sc.ID)
		if ro {
			hint(tr("本地插件在插件文件夹里修改，此处仅供查看"))
		}
		field(tr("名称"), "", func() { textInput(&a.draft.Name, tr("组件名称")).Key("stage-name:" + sc.ID).Disabled(ro) })
		caption := tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里")
		if barSource {
			caption = tr(".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本")
		} else if _, _, pure := a.scriptDataCap(sc); pure {
			caption = tr("ES 模块：导出 data() 与操作函数；可选声明 inspect 定制缓存指标与条目筛选")
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			rows := max(16, int((a.height-268)/17))
			textArea(&a.draft.Source, "", rows, func() {
				// Invalidate only a private draft run; no persistence or live reload
				// before the user saves the source.
				a.invalidate(draftKey)
			}).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReadOnly(ro).Key("stage-source:"+sc.ID).Label(tr("组件源码")).Tooltip(caption).Style(s.Font("monospace"), s.FontSize(fsSmall))
		})
		if compact {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
				if isMobile() {
					btn(tr("分享")).OnClick(func() { a.shareScript(a.draft) })
				}
				btn(tr("复制")).OnClick(func() { a.duplicateDraft(); a.bump() })
			})
		}
	}
	card().Style(s.Padding(14), s.Gap(12)).Children(func() {
		ui.DynamicOn(func() bool { a.trackUI(); return a.stage.visual }, func(bool) { body() })
	})
}
