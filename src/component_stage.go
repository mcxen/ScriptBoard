package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

// Only presentation state belongs here. Neither selecting a viewport nor moving
// around the graph writes a preference, starts a second saved runtime, or
// copies the source into settings.
type componentEditorStage struct {
	id, lastSurface, pendingFocus                string
	visual, sourcePreviewHidden                  bool
	sourceRev                                    uint64
	previewPercent, visualPercent, sourcePercent *ui.Signal[float32]
	detailZoom                                   *ui.Signal[float32]
	detailPan                                    *ui.ScrollState
}

type stageOutlet struct{ key, label, icon string }

var stageOutlets = []stageOutlet{
	{"home", "首页卡片", "layout-grid"},
	{"menubar", "菜单栏", "panel-top"},
	{"panel", "应用内面板", "panels-top-left"},
	{"desktop", "桌面悬浮窗", "monitor"},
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
	return key == "home" || key == "menubar" || key == "desktop"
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
	if query == "source" && sc.ID == a.stage.id && a.stage.visual {
		// An edit can remove the active format, e.g. turning off menu bar
		// support while previewing Panel. Stay on an available draft view.
		if surface == "desktop" || surface == "menubar" || surface == "data" || a.componentSurfaceReason(a.draft, surface) != "" {
			for _, key := range []string{"home", "panel", "detail"} {
				if a.componentSurfaceReason(a.draft, key) == "" {
					surface = key
					break
				}
			}
		}
	}
	if surface == "" {
		switch {
		case a.effectiveBarStageMode(sc) == 1:
			surface = "data"
		case strings.HasPrefix(a.router.Path(), "/bar/") && a.componentSurfaceReason(sc, "panel") == "":
			surface = "panel"
		case sc.SBAPackage != "" || sc.IsBar():
			first := strings.ToLower(sc.SBAPrimary)
			if first == "" && sc.IsBar() {
				if sp, err := a.barSpecOf(sc); err == nil && !sp.DeclaresSurface("card") && sp.DeclaresSurface("panel") {
					first = "panel"
				}
			}
			for _, key := range []string{first, "home", "panel", "detail", "menubar", "desktop"} {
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

// Move the mode selector below the title on a narrow desktop. Leave room
// for system controls, a translated Save button and an editable name.
func (a *app) editorModeBelowTitle(width float32) bool {
	if width <= 0 {
		width = a.width
	}
	return width-a.sidebarW() < 700
}

// One mode selector for the whole editor. Visual controls edit the same
// draft as Source and share the preview pane with Configuration.
func (a *app) editorModeBar(sc store.Script) {
	_, source := a.stageLocation(sc)
	_, _, pure := a.scriptDataCap(sc)
	labels := []string{tr("配置"), tr("源码")}
	idx := boolIdx(source)
	if sc.IsTable() {
		labels[1] = tr("表格")
	} else if !sc.IsBar() && !pure && !isPluginScript(sc.ID) {
		labels = []string{tr("配置"), tr("可视化"), tr("源码")}
		if source && (a.stage.id != sc.ID || !a.stage.visual) {
			idx = 2
		}
	}
	paperSegmented(&idx, func() {
		a.stage.visual = len(labels) == 3 && idx == 1
		a.selectStageMode(idx != 0)
	}, labels...)
}

func (a *app) selectStageMode(source bool) {
	if a.draft.ID == "" {
		return
	}
	surface, _ := a.stageLocation(a.draft)
	if !source {
		a.stage.visual = false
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

// stagePreviewScript returns the script driving the live preview: the edited
// draft when its source differs from the saved definition, else the saved
// component. Placement and enablement keep using stageComponent (saved state).
func (a *app) stagePreviewScript(saved store.Script, savedOK bool) (store.Script, bool) {
	if !savedOK || a.draft.ID == saved.ID && a.draftHasLocalEdits() && a.draft.Source != saved.Source {
		return a.draft, true
	}
	return saved, false
}

func (a *app) componentDetailPage(compact bool) {
	type shell struct {
		id, surface, skin, mode, lang, schema, archive                    string
		sourceRev                                                         uint64
		compact, source, visual, saved, split, lowerMode, hideSourcePrev bool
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
			skin: skinSig.Get(), mode: themeModeSig.Get(), lang: langSig.Get(),
			sourceRev: a.stage.sourceRev, hideSourcePrev: a.stage.sourcePreviewHidden}
		key.lowerMode = compact || a.editorModeBelowTitle(a.width)
		key.visual = source && a.stage.id == sc.ID && a.stage.visual && !sc.IsTable() && !sc.IsBar()
		_, _, pure := a.scriptDataCap(sc)
		if !source || key.visual || (!sc.IsTable() && !pure && !key.hideSourcePrev) {
			if !source {
				key.schema, key.archive = sc.Source, sc.SBAPackage
			}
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
			a.stage = componentEditorStage{id: k.id}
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
					if (k.source || !k.saved || a.draftDirty()) && !isPluginScript(sc.ID) {
						primaryBtn(tr("保存")).Key("stage-save:" + k.id).OnClick(func() {
							a.saveActiveDraft(c)
							a.bump()
						})
					}
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() { a.editorModeBar(sc) })
				ui.Dynamic(func() {
					a.trackUI()
					if a.status != "" {
						hint(a.status)
					}
				})
			})
		}
		scrollKey := fmt.Sprintf("stage:%s:%t", k.id, k.source)
		if k.visual {
			scrollKey += ":visual"
		}
		build := func() {
			if k.lowerMode && !compact {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true)).Children(func() { a.editorModeBar(sc) })
			}
			var params, access ui.Element
			transfer := func() { ui.Dynamic(func() { a.trackUI(); a.transferPanel() }) }
			_, _, pure := a.scriptDataCap(sc)
			sourceMode := k.source && !k.visual
			if sourceMode && (!k.split || sc.IsTable() || pure) {
				transfer()
				a.stageSource(sc, compact, !sc.IsTable() && !pure && !compact && a.contentW() >= 670 && a.height >= 440)
				return
			}

			previewSc, isDraft := a.stagePreviewScript(sc, k.saved)
			showParams := (k.saved || !previewSc.IsTable() && previewSc.ID != "") && !k.visual && !sourceMode && a.hasStageParameters(previewSc)
			previewToolbar := func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(6), s.NoShrink(true)).Children(func() {
					a.stageEffectSelector(sc, k.surface, k.visual || sourceMode)
					if !k.visual && !sourceMode {
						if d, _, _ := a.scriptDataCap(sc); d != nil {
							out, _ := stageOutletFor("data")
							a.stagePreviewButton(out, k.surface, false)
						}
					}
					ui.Spacer()
					ui.Row().Style(s.Align(s.Center), s.Gap(5), s.MaxWidth(s.Fill), s.Wrap(true)).Children(func() {
						a.stagePreviewTools(previewSc, k.surface, compact)
					})
				})
			}
			preview := func() {
				script := sc
				if k.visual || sourceMode {
					script = a.draft
				}
				a.stagePreview(script, k.surface, compact, k.split)
			}
			settings := func() {
				transfer()
				if sourceMode {
					a.stageSource(sc, compact, true)
					return
				}
				if k.visual {
					card().Style(s.Width(s.Fill), s.Padding(14), s.Gap(12)).Children(func() {
						type formState struct {
							rev uint64
							tab int
						}
						ui.DynamicOn(func() formState {
							a.trackUI()
							return formState{a.visual.formRev, a.visual.tab}
						}, func(formState) {
							a.visualScriptEditor(compact)
						})
					})
					return
				}
				if isDraft {
					msg := tr("预览为未保存草稿，保存后应用到组件。")
					if !k.saved {
						msg = tr("未保存草稿，保存后可设置显示位置与参数。")
					}
					notice(msg, alertInfo)
				}
				if !a.trusted(sc) {
					ui.Dynamic(func() { a.trackUI(); a.grantRows(sc) })
				}
				card().Key("stage-inspector:"+k.surface).Label(tr("显示位置设置")).Style(s.Width(s.Fill), s.Padding(14), s.Gap(12)).Children(func() {
					if !isPluginScript(sc.ID) && k.saved {
						field(tr("名称"), "", func() {
							textInput(&a.draft.Name, tr("组件名称")).Key("stage-config-name:" + sc.ID).Label(tr("组件名称"))
						})
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
						sectionTitle(tr("显示位置"))
						ui.Spacer()
						label(tr("启用组件"))
						a.stageVisibility(sc, "master", tr("切换组件启用状态"), k.saved)
					})
					if !k.saved {
						hint(tr("先保存组件，再设置显示位置。"))
						return
					}
					a.stagePlacementRows(sc, k.surface)
					// The preview already shows a disabled surface's reason.
					if a.stageSurfaceReason(sc, k.surface) == "" && a.hasStageInspector(sc, k.surface) {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
						if out, found := stageOutletFor(k.surface); found {
							label(fmt.Sprintf(tr("%s设置"), tr(out.label)))
						}
						a.stageInspector(sc, k.surface, k.saved, k.split)
					}
				})

				if showParams {
					params = card().Key("stage-parameters:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(9))
					params.Children(func() {
						a.stageParameters(previewSc, !k.saved)
					})
				}
				access = card().Key("stage-access:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(10))
				access.Children(func() {
					if isDraft {
						a.stageDraftAccess(previewSc)
					} else {
						a.stageAccess(sc)
					}
				})
				if k.saved && !isDraft {
					card().Key("stage-storage:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(10)).Children(func() {
						sectionTitle(tr("存储与更新"))
						a.componentStorageAndCommunityRow(sc)
						if sc.SBAPackage != "" {
							a.stageSBAPackageInfo(sc)
							if !isMobile() || sc.SBAPrevious != "" {
								ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() { a.installedSBAExportButtons(sc) })
							}
						}
						if compact || isMobile() {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
							a.stageManageSection(sc, compact)
						}
					})
					if !sc.IsTable() {
						if sc.IsBar() {
							ui.Dynamic(func() { a.trackBarComponentUI(sc.ID); _ = a.ensureRev().Get(); a.barDebugSection(pal(), sc.ID) })
						} else {
							ui.Dynamic(func() {
								a.trackUI()
								if !a.componentConfig(sc).Enabled {
									return
								}
								_, st := a.stageScriptResult(sc, false)
								a.scriptDebugSection(pal(), sc, st)
							})
						}
					}
				} else if k.saved && (compact || isMobile()) {
					card().Key("stage-manage:"+k.id).Style(s.Width(s.Fill), s.Padding(14), s.Gap(9)).Children(func() {
						a.stageManageSection(sc, compact)
					})
				}
			}
			viewport := func() ui.Element {
				return ui.Column().Key("stage-viewport:"+k.surface).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(9))
			}
			inspectorJumpBar := func() {
				if k.visual || sourceMode || !k.saved {
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.MinHeight(28), s.Align(s.Center), s.Gap(6), s.Wrap(true), s.NoShrink(true)).Children(func() {
					if showParams {
						paperToolbarIconBtn("stage-node:parameters", "sliders-horizontal", tr("组件参数"), tr("组件参数")).OnClick(func() {
							params.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
						})
					}
					paperToolbarIconBtn("stage-node:sources", "shield", tr("数据源与权限"), tr("数据源与权限")).OnClick(func() {
						access.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
					})
				})
			}
			if !k.split {
				previewToolbar()
				viewport().Children(preview)
				inspectorJumpBar()
				settings()
				return
			}
			// Keep the preview in place while the user scrolls to permissions,
			// session controls, storage or logs in the inspector.
			const gap = 18
			initialShare, share := float32(60), &a.stage.previewPercent
			limits := ui.SplitLimits{FirstMin: 310, SecondMin: 300, SecondMax: 540}
			switch {
			case k.visual:
				initialShare, share = 48, &a.stage.visualPercent
			case sourceMode:
				initialShare, share = 44, &a.stage.sourcePercent
				limits = ui.SplitLimits{FirstMin: 280, SecondMin: 360}
			}
			if *share == nil {
				*share = ui.NewSignal(initialShare)
			}
			var left ui.Element
			panes := ui.SplitPercent(*share, func() {
				left = viewport().Style(s.Height(s.Fill)).Children(func() {
					previewToolbar()
					preview()
				})
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(9)).Children(func() {
					inspectorJumpBar()
					ui.ScrollView().TrackScroll(a.scrollState(scrollKey)).
						Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
						Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Padding(0, 3, 6, 1), s.Gap(12)).Children(settings)
						})
				})
			}).Gap(gap).Reset(initialShare).Limits(limits)
			panes.Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0))
			panes.Draw(func(canvas *ui.Painter, r ui.Rect) {
				// Keep a clear grip visible between the panes even before hover.
				x := r.X + left.Bounds().W + gap/2
				canvas.Fill(ui.Rect{X: x - 0.5, Y: r.Y + 8, W: 1, H: max(0, r.H-16)}, p.hairline, 0.5)
				canvas.Fill(ui.Rect{X: x - 2, Y: r.Y + r.H/2 - 18, W: 4, H: 36}, p.muted.Alpha(.5), 2)
			})
		}
		if !k.split {
			a.pageFullTracked(scrollKey, compact, build)
			return
		}
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(padPage), s.Align(s.Center)).Children(func() {
			page := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(12))
			if limit := pageCap(widthMode.Load().(string), true); limit > 0 {
				page.Style(s.MaxWidth(limit))
			}
			page.Children(build)
		})
	})
}

func previewButton(prefix string, out stageOutlet, selected bool, reason string) ui.Element {
	return previewButtonTitle(prefix, out, tr(out.label), selected, reason)
}

func previewButtonTitle(prefix string, out stageOutlet, title string, selected bool, reason string) ui.Element {
	p := pal()
	b := paperToolbarIconBtn(prefix+out.key, out.icon, title, reason).Label(fmt.Sprintf(tr("预览：%s"), tr(out.label)))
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

func (a *app) stageSource(sc store.Script, compact, canSplit bool) {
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
	card().Style(s.Width(s.Fill), s.Padding(14), s.Gap(12)).Children(func() {
		ro := isPluginScript(sc.ID)
		if ro {
			hint(tr("本地插件在插件文件夹里修改，此处仅供查看"))
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(140)).Children(func() {
				field(tr("名称"), "", func() { textInput(&a.draft.Name, tr("组件名称")).Key("stage-name:" + sc.ID).Disabled(ro) })
			})
			if canSplit {
				lbl, ic := tr("收起预览"), "maximize-2"
				if a.stage.sourcePreviewHidden {
					lbl, ic = tr("分栏预览"), "panel-left"
				}
				paperToolbarIconBtn("stage-source-split", ic, lbl, lbl).OnClick(func() {
					a.stage.sourcePreviewHidden = !a.stage.sourcePreviewHidden
					a.bump()
				})
			}
		})
		caption := tr("ES 模块：导出 meta() 与 render(ctx)；log(...) 的输出会显示在预览里")
		source := &a.draft.Source
		header := ""
		if sba.IsModule(a.draft.Source) {
			line, body, _ := strings.Cut(a.draft.Source, "\n")
			header = line + "\n"
			source = &body
			caption = tr("SBA · render(env) → { title, big, sub, lines, card, panel, detail }")
			hint(caption)
		} else if barSource {
			caption = tr(".bar XML 组件定义：包含权限、输入参数与 ES 模块脚本")
		} else if _, _, pure := a.scriptDataCap(sc); pure {
			caption = tr("ES 模块：导出 data() 与操作函数；可选声明 inspect 定制缓存指标与条目筛选")
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			rows := max(16, int((a.height-280)/17))
			if canSplit && !a.stage.sourcePreviewHidden {
				rows = max(14, int((a.height-320)/17))
			}
			textArea(source, "", rows, func() {
				if header != "" {
					a.draft.Source = header + *source
				}
				// Invalidate only a private draft run; no persistence or live reload
				// before the user saves the source.
				a.invalidate(draftKey)
			}).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReadOnly(ro).OnSubmit(a.runEditorPreviewInPlace).Key("stage-source:"+sc.ID).Label(tr("组件源码")).Tooltip(caption).Style(s.Font("monospace"), s.FontSize(fsSmall))
		})
		if compact {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
				if isMobile() {
					btn(tr("分享")).OnClick(func() { a.shareScript(a.draft) })
				}
				btn(tr("复制")).OnClick(func() { a.duplicateDraft(); a.bump() })
			})
		}
	})
}
