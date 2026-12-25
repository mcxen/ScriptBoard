package barui

import (
	"fmt"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

func copyImageAuthProps(src map[string]any) map[string]any {
	out := make(map[string]any, 6)
	if src == nil {
		return out
	}
	for _, k := range []string{"auth", "credentials", "referer", "headers", "resolution", "maxSide"} {
		if v, ok := src[k]; ok {
			out[k] = v
		}
	}
	return out
}

func isEnglishLang(lang string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "en")
}

func renderInlineEmpty(props map[string]any, defaultTitle string, th Theme, opts RenderOptions, st renderState) {
	title, _ := PropString(props, "emptyTitle")
	if title == "" {
		title, _ = PropString(props, "emptyText")
	}
	if title == "" {
		title = defaultTitle
	}
	desc, _ := PropString(props, "emptyDescription")
	ic, _ := PropString(props, "emptyIcon")
	if ic == "" {
		ic = "inbox"
	}
	emptyNode := &bar.Node{
		Type: "EmptyState",
		Props: map[string]any{
			"icon":        ic,
			"title":       title,
			"description": desc,
			"compact":     true,
		},
	}
	renderEmptyState(emptyNode, th, opts, st)
}

func renderList(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	items, _ := bar.ParseCollectionItems(props["items"])
	selectedID, _ := PropString(props, "selected")
	onSelect := func(id string) {
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, id)
		} else if n.OnClickID != "" {
			opts.fireActionArg(n.OnClickID, id)
		}
	}
	renderListCore(items, props, selectedID, n.OnChangeID != "" || n.OnClickID != "", onSelect, th, opts, st)
}

func renderListCore(
	items []bar.CollectionItem,
	props map[string]any,
	selectedID string,
	hasCallback bool,
	onSelect func(id string),
	th Theme,
	opts RenderOptions,
	st renderState,
) {
	if len(items) == 0 {
		def := "暂无条目"
		if isEnglishLang(opts.Lang) {
			def = "No items"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	baseTh := st.themeFor(th)
	spec := densitySpecFor(props["density"])
	showDividers := propBool(props, "dividers", true)
	bordered := propBool(props, "bordered", false) || propBool(props, "card", false)
	defaultChevron := propBool(props, "chevron", false)
	thumbBase := spec.ThumbSize
	if ts, ok := PropFloat(props, "thumbSize"); ok && ts >= 20 {
		thumbBase = clampF(ts, 20, 120)
	}
	thumbAspect := float32(1.0)
	if r, _, ok := bar.ParseAspectRatio(props["thumbAspect"]); ok && r > 0 {
		thumbAspect = float32(r)
	}
	thumbH := thumbBase
	thumbW := clampF(thumbH*thumbAspect, 20, 160)
	imgBase := copyImageAuthProps(props)
	chevSVG := opts.lookupIcon("chevron-right")

	containerAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
	}
	if bordered {
		containerAttrs = append(containerAttrs,
			mygostyle.Background(baseTh.SurfaceCard),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Radius(DetailRadiusCard),
			mygostyle.Overflow(mygostyle.Clip),
		)
	} else {
		containerAttrs = append(containerAttrs, mygostyle.Gap(2))
	}

	col := applySizeProps(ui.Column().Role(ui.RoleList).Style(containerAttrs...), props)
	col.Children(func() {
		for idx, it := range items {
			it := it
			isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
			clickable := !it.Disabled && hasCallback
			showCh := defaultChevron
			if it.Chevron != nil {
				showCh = *it.Chevron
			}

			rowRadius := DetailRadiusControl
			if bordered {
				rowRadius = 0
			}
			rowAttrs := []mygostyle.Attr{
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(spec.MinHeight),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(spec.Gap),
				mygostyle.Padding(spec.PadY, spec.PadX),
				mygostyle.Radius(rowRadius),
			}
			if clickable {
				rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
			}
			if isSelected {
				rowAttrs = append(rowAttrs, mygostyle.Background(baseTh.AccentSurface))
			} else if clickable {
				rowAttrs = append(rowAttrs,
					mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
					mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
				)
			}
			if it.Disabled {
				rowAttrs = append(rowAttrs, mygostyle.Opacity(0.48))
			}

			row := ui.Row().Key("list-item-" + it.ID).Style(rowAttrs...)
			res := row.Children(func() {
				if isSelected {
					ui.Box().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Left(0),
						mygostyle.Top(6),
						mygostyle.Bottom(6),
						mygostyle.Width(3),
						mygostyle.Radius(2),
						mygostyle.Background(baseTh.Accent),
					)
				}
				if it.Dot != "" {
					dotCol := th.Resolve(it.Dot, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Success)
					effAnim := NormalizeDotAnimation(it.DotAnim, it.Pulse)
					dw, dh := DotAnimationBoxSize(effAnim, 7, 0)
					ui.Box().Style(mygostyle.Width(dw), mygostyle.Height(dh), mygostyle.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
						PaintDotAnimation(pt, r, effAnim, dotCol, 7, 0, 1, true)
					})
				}
				if it.Thumb != "" {
					imgProps := make(map[string]any, len(imgBase)+7)
					for k, v := range imgBase {
						imgProps[k] = v
					}
					imgProps["key"] = "list-thumb:" + it.ID
					imgProps["src"] = it.Thumb
					imgProps["width"] = thumbW
					imgProps["height"] = thumbH
					imgProps["fit"] = "cover"
					imgProps["radius"] = DetailRadiusItem
					imgProps["borderWidth"] = float32(1)
					imgProps["borderColor"] = "border"
					imgProps["placeholderStatus"] = true
					if it.Alt != "" {
						imgProps["alt"] = it.Alt
					}
					ui.Box().Style(mygostyle.Width(thumbW), mygostyle.Height(thumbH), mygostyle.NoShrink(true)).Children(func() {
						renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
					})
				} else if it.Icon != "" {
					icFg, icBg := baseTh.toneColors(it.IconColor)
					if it.IconColor != "" {
						if _, _, ok := baseTh.lookupTone(it.IconColor); !ok {
							icFg = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
							icBg = icFg.Alpha(0.15)
						}
					}
					if it.IconPlain {
						if it.IconColor == "" {
							icFg = st.pal.TextMuted
						}
						ui.Box().Style(mygostyle.Width(spec.IconBox), mygostyle.Height(spec.IconBox), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.NoShrink(true)).Children(func() {
							renderControlIcon(row, it.Icon, opts, spec.IconSize+1, icFg, clickable)
						})
					} else {
						if it.IconBg != "" {
							icBg = th.Resolve(it.IconBg, colortheme.RoleSurface, st.pal, st.rawColor, icBg)
						}
						ui.Box().Style(
							mygostyle.Width(spec.IconBox), mygostyle.Height(spec.IconBox),
							mygostyle.Radius(DetailRadiusItem),
							mygostyle.Background(icBg),
							mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
							mygostyle.NoShrink(true),
						).Children(func() {
							renderControlIcon(row, it.Icon, opts, spec.IconSize, icFg, clickable)
						})
					}
				}

				ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
					titleCol := st.pal.Text
					if isSelected {
						titleCol = baseTh.Accent
					}
					ui.Text(it.Title).Style(
						mygostyle.FontSize(spec.TitleSize),
						mygostyle.FontWeight(550),
						mygostyle.TextColor(titleCol),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					)
					sub := it.Subtitle
					if sub == "" {
						sub = it.Caption
					}
					if sub != "" {
						ui.Text(sub).Style(
							mygostyle.FontSize(spec.SubSize),
							mygostyle.TextColor(st.pal.TextMuted),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					}
					if it.Description != "" && it.Description != sub {
						ui.Text(it.Description).Style(
							mygostyle.FontSize(DetailFontLabel),
							mygostyle.TextColor(baseTh.TextFaint),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					}
				})

				trailingText := it.Trailing
				if trailingText == "" {
					trailingText = it.Value
				}
				if it.Badge != "" || trailingText != "" || it.Meta != "" || (showCh && chevSVG != nil) {
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(DetailControlGap), mygostyle.NoShrink(true)).Children(func() {
						if it.Badge != "" {
							bt := it.BadgeTone
							if bt == "" {
								bt = "accent"
							}
							bfg, bbg := baseTh.toneColors(bt)
							ui.Row().Style(
								mygostyle.Padding(2, 7),
								mygostyle.Radius(DetailRadiusPill),
								mygostyle.Background(bbg),
								mygostyle.Align(mygostyle.Center),
							).Children(func() {
								ui.Text(it.Badge).Style(
									mygostyle.FontSize(10.5),
									mygostyle.FontWeight(600),
									mygostyle.TextColor(bfg),
									mygostyle.NoWrap(true),
								)
							})
						}
						if trailingText != "" || it.Meta != "" {
							ui.Column().Style(mygostyle.Align(mygostyle.End), mygostyle.Gap(1)).Children(func() {
								if trailingText != "" {
									valCol := st.pal.Text
									if it.TrailingCol != "" {
										valCol = th.Resolve(it.TrailingCol, colortheme.RoleText, st.pal, st.rawColor, valCol)
									}
									valAttrs := []mygostyle.Attr{
										mygostyle.FontSize(DetailFontControl),
										mygostyle.FontWeight(600),
										mygostyle.FontFeatures("tnum"),
										mygostyle.TextColor(valCol),
										mygostyle.NoWrap(true),
									}
									if it.Mono {
										valAttrs = append(valAttrs, mygostyle.Font("monospace"))
									}
									ui.Text(trailingText).Style(valAttrs...)
								}
								if it.Meta != "" {
									ui.Text(it.Meta).Style(
										mygostyle.FontSize(DetailFontLabel),
										mygostyle.FontFeatures("tnum"),
										mygostyle.TextColor(st.pal.TextMuted),
										mygostyle.NoWrap(true),
									)
								}
							})
						}
						if showCh && chevSVG != nil {
							ui.Icon(chevSVG).Style(mygostyle.FontSize(13), mygostyle.TextColor(baseTh.TextFaint))
						}
					})
				}
			})
			if clickable {
				id := it.ID
				res.OnClick(func() {
					if onSelect != nil {
						onSelect(id)
					}
				})
			}

			if showDividers && idx < len(items)-1 {
				padL := float32(0)
				if bordered {
					padL = spec.PadX
				}
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, padL)).Children(func() {
					ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(st.pal.Border))
				})
			}
		}
	})
}

func renderCollectionView(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)

	views, _ := bar.ParseCollectionViews(props["views"])
	if len(views) == 0 {
		views = []bar.ChoiceOption{
			{Value: "grid", Label: "Grid", Icon: "layout-grid"},
			{Value: "list", Label: "List", Icon: "list"},
		}
	}
	// Localize default view labels when user didn't pass explicit custom labels.
	if props["views"] == nil {
		for i := range views {
			if !isEn {
				if views[i].Value == "grid" {
					views[i].Label = "网格"
				} else if views[i].Value == "list" {
					views[i].Label = "列表"
				}
			}
		}
	}

	key := "collection"
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		key = strings.TrimSpace(k)
	}

	controlledViewStr, hasControlledView := PropString(props, "view")
	if !hasControlledView {
		controlledViewStr, hasControlledView = PropString(props, "mode")
	}
	controlledViewStr = strings.ToLower(strings.TrimSpace(controlledViewStr))
	if controlledViewStr == "" {
		hasControlledView = false
	}

	defaultView := views[0].Value
	if dv, ok := PropString(props, "defaultView"); ok && strings.TrimSpace(dv) != "" {
		dv = strings.ToLower(strings.TrimSpace(dv))
		for _, v := range views {
			if v.Value == dv {
				defaultView = dv
				break
			}
		}
	}

	var viewSig *ui.Signal[string]
	if !hasControlledView {
		if opts.ViewState != nil {
			viewSig = opts.ViewState(key)
		}
		if viewSig == nil {
			viewSig = ui.NewSignal(defaultView)
		}
		if viewSig.Peek() == "" {
			viewSig.Set(defaultView)
		}
	}

	controlledSel, hasControlledSel := PropString(props, "selected")
	defaultSel, _ := PropString(props, "defaultSelected")
	var selSig *ui.Signal[string]
	if !hasControlledSel {
		if opts.SelectionState != nil {
			selSig = opts.SelectionState(key)
		}
		if selSig == nil {
			selSig = ui.NewSignal(defaultSel)
		}
		if selSig.Peek() == "" && defaultSel != "" {
			selSig.Set(defaultSel)
		}
	}

	currentView := func() string {
		if hasControlledView {
			return controlledViewStr
		}
		return viewSig.Get()
	}
	currentSelection := func() string {
		if hasControlledSel {
			return controlledSel
		}
		return selSig.Get()
	}
	setView := func(next string) {
		if !hasControlledView && viewSig != nil {
			viewSig.Set(next)
		}
		if n.OnViewChangeID != "" {
			opts.fireActionArg(n.OnViewChangeID, next)
		}
	}
	setSelection := func(id string) {
		if !hasControlledSel && selSig != nil {
			selSig.Set(id)
		}
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, id)
		}
	}

	items, _ := bar.ParseCollectionItems(props["items"])
	hasCustomChildren := props["items"] == nil && len(n.Children) >= 2
	title, _ := PropString(props, "title")
	subtitle, _ := PropString(props, "subtitle")
	showCount := propBool(props, "showCount", props["items"] != nil)
	isLoading := propBool(props, "loading", false)

	// Prepare shared lightbox state for grid view if items have images.
	gridCfg, _ := props["grid"].(map[string]any)
	listCfg, _ := props["list"].(map[string]any)
	imgBase := copyImageAuthProps(props)
	lightboxOpen := ui.NewSignal(false)
	lightboxIdx := ui.NewSignal(0)
	var galleryItems []galleryItem
	galleryIndexOf := make([]int, len(items))
	for i := range galleryIndexOf {
		galleryIndexOf[i] = -1
	}
	if !hasCustomChildren {
		for i, it := range items {
			if it.Src != "" || it.Thumb != "" {
				galleryIndexOf[i] = len(galleryItems)
				galleryItems = append(galleryItems, galleryItem{
					Src:     firstNonEmpty(it.Src, it.Thumb),
					Thumb:   firstNonEmpty(it.Thumb, it.Src),
					Title:   it.Title,
					Caption: firstNonEmpty(it.Caption, it.Subtitle, it.Description),
					Alt:     firstNonEmpty(it.Alt, it.Title),
				})
			}
		}
	}

	// Determine whether CollectionView manages its own persistent scroll viewport.
	_, hasH := PropFloat(props, "height")
	_, hasMaxH := PropFloat(props, "maxHeight")
	internalScroll := hasH || hasMaxH || propBool(props, "fillHeight", false) || propBool(props, "scrollable", false)

	wrapAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(DetailGroupGap),
	}
	if propBool(props, "fillHeight", false) {
		wrapAttrs = append(wrapAttrs, mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0))
	}
	outer := applySizeProps(ui.Column().Key("collection:"+key).Style(wrapAttrs...), props)
	measured := outer.Size()

	renderBody := func() {
		ui.Dynamic(func() {
			mode := currentView()
			selID := currentSelection()

			if hasCustomChildren {
				child := n.Children[0]
				if mode == "list" && len(n.Children) > 1 {
					child = n.Children[1]
				}
				renderNodeWith(child, th, opts, st)
				return
			}

			if isLoading && len(items) == 0 {
				skVariant := "grid"
				if mode == "list" {
					skVariant = "list"
				}
				renderSkeleton(&bar.Node{
					Type: "Skeleton",
					Props: map[string]any{
						"variant": skVariant,
						"count":   6,
					},
				}, th, opts, st)
				return
			}

			if len(items) == 0 {
				def := "暂无内容"
				if isEn {
					def = "Nothing here"
				}
				renderInlineEmpty(props, def, th, opts, st)
				return
			}

			if mode == "list" {
				mergedList := map[string]any{
					"density":  "standard",
					"dividers": true,
				}
				for k, v := range imgBase {
					mergedList[k] = v
				}
				for k, v := range listCfg {
					mergedList[k] = v
				}
				renderListCore(items, mergedList, selID, true, setSelection, th, opts, st)
				return
			}

			// Grid mode: responsive image/media card grid sharing selection + optional lightbox.
			gridGap := resolveDetailGap(gridCfg, "gap", DetailGroupGap)
			radius := DetailRadiusMedia
			if r, ok := PropFloat(gridCfg, "radius"); ok && r >= 0 {
				radius = r
			}
			explicitCols := 0
			if c, ok := PropFloat(gridCfg, "columns"); ok && c >= 1 {
				explicitCols = int(clampF(c, 1, 6))
			}
			minColW := DetailGalleryMinColWidth
			if explicitCols > 0 {
				minColW = 120
			}
			if mw, ok := PropFloat(gridCfg, "minColumnWidth"); ok && mw >= 60 {
				minColW = clampF(mw, 60, 600)
			}
			aspectVal := float32(4.0 / 3.0)
			if r, _, ok := bar.ParseAspectRatio(gridCfg["aspectRatio"]); ok && r > 0 {
				aspectVal = float32(r)
			}
			fitMode := "cover"
			if f, ok := PropString(gridCfg, "fit"); ok && (f == "cover" || f == "contain" || f == "fill") {
				fitMode = f
			}
			openLBOnClick := propBool(gridCfg, "lightbox", n.OnChangeID == "")
			showCaption := propBool(gridCfg, "showCaption", true)
			cardStyle := propBool(gridCfg, "card", true)

			availW := measured.Get().Width
			if availW <= 0 {
				availW = resolveContainerWidth(opts)
			}
			cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gridGap)
			tileW := max(float32(80), (availW-gridGap*float32(cols-1))/float32(cols))
			imgH := clampF(tileW/aspectVal, 84, 380)

			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gridGap)).Children(func() {
				for start := 0; start < len(items); start += cols {
					end := min(len(items), start+cols)
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gridGap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
						for idx := start; idx < end; idx++ {
							idx, it := idx, items[idx]
							isSelected := it.Active || (selID != "" && it.ID == selID)
							borderCol := st.pal.Border
							borderW := float32(1)
							bg := baseTh.SurfaceCard
							if !cardStyle {
								bg = mygostyle.Transparent
							}
							if isSelected {
								borderCol = baseTh.Accent
								borderW = 2
								if cardStyle {
									bg = baseTh.AccentSurface
								}
							}
							cardAttrs := []mygostyle.Attr{
								mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
								mygostyle.Direction(mygostyle.Vertical),
								mygostyle.Justify(mygostyle.Start),
								mygostyle.Align(mygostyle.Stretch),
								mygostyle.Radius(radius),
								mygostyle.Overflow(mygostyle.Clip),
								mygostyle.Background(bg),
								mygostyle.BorderWidth(borderW),
								mygostyle.BorderColor(borderCol),
							}
							if it.Disabled {
								cardAttrs = append(cardAttrs, mygostyle.Opacity(0.48))
							} else {
								cardAttrs = append(cardAttrs,
									mygostyle.Cursor(mygostyle.CursorPointer),
									mygostyle.Hover(mygostyle.BorderColor(baseTh.Accent)),
								)
							}

							tile := ui.ButtonBase().Key("col-grid-" + it.ID).Style(cardAttrs...)
							if !it.Disabled {
								tile.OnClick(func() {
									setSelection(it.ID)
									if openLBOnClick && idx < len(galleryIndexOf) && galleryIndexOf[idx] >= 0 {
										lightboxIdx.Set(galleryIndexOf[idx])
										lightboxOpen.Set(true)
									}
								})
							}
							hasMediaGrid := len(galleryItems) > 0
							tile.Children(func() {
								if it.Thumb != "" || it.Src != "" {
									imgProps := make(map[string]any, len(imgBase)+7)
									for k, v := range imgBase {
										imgProps[k] = v
									}
									imgProps["key"] = "col-thumb:" + it.ID
									imgProps["src"] = firstNonEmpty(it.Thumb, it.Src)
									imgProps["fillWidth"] = true
									imgProps["height"] = imgH
									imgProps["fit"] = fitMode
									imgProps["radius"] = float32(0)
									imgProps["placeholderStatus"] = true
									imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
									ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(imgH), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
										renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
										if it.Badge != "" {
											chrome := detailChrome()
											ui.Row().Style(
												mygostyle.Position(mygostyle.Absolute),
												mygostyle.Top(8), mygostyle.Right(8),
												mygostyle.Padding(2, 8),
												mygostyle.Radius(DetailRadiusPill),
												mygostyle.Background(chrome.OverlayStrong),
												mygostyle.BorderWidth(1),
												mygostyle.BorderColor(chrome.OverlayBorder),
											).Children(func() {
												ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
											})
										}
									})
								} else if hasMediaGrid {
									// Keep text-only cards aligned with image cards in mixed media grids.
									ui.Box().Style(
										mygostyle.Width(mygostyle.Fill),
										mygostyle.Height(imgH),
										mygostyle.Background(baseTh.SurfaceSubtle),
										mygostyle.BorderWidth(0, 0, 1, 0),
										mygostyle.BorderColor(st.pal.Border),
										mygostyle.Overflow(mygostyle.Clip),
									).Children(func() {
										ui.Column().Style(
											mygostyle.Width(mygostyle.Fill),
											mygostyle.Height(mygostyle.Fill),
											mygostyle.Padding(12, 12),
											mygostyle.Align(mygostyle.Center),
											mygostyle.Justify(mygostyle.Center),
											mygostyle.Gap(6),
										).Children(func() {
											icName := firstNonEmpty(it.Icon, "layers")
											renderControlIcon(tile, icName, opts, 22, baseTh.TextFaint, false)
										})
										if it.Badge != "" {
											bt := it.BadgeTone
											if bt == "" {
												bt = "neutral"
											}
											bfg, bbg := baseTh.toneColors(bt)
											ui.Row().Style(
												mygostyle.Position(mygostyle.Absolute),
												mygostyle.Top(8), mygostyle.Right(8),
												mygostyle.Padding(2, 8),
												mygostyle.Radius(DetailRadiusPill),
												mygostyle.Background(bbg),
											).Children(func() {
												ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
											})
										}
									})
								}
								if showCaption {
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Padding(8, 10), mygostyle.Gap(3)).Children(func() {
										ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
											if it.Icon != "" && it.Thumb == "" && it.Src == "" && !hasMediaGrid {
												if ic := opts.lookupIcon(it.Icon); ic != nil {
													ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(baseTh.Accent), mygostyle.NoShrink(true))
												}
											}
											ui.Text(it.Title).Style(
												mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
												mygostyle.FontSize(DetailFontControl),
												mygostyle.FontWeight(600),
												mygostyle.TextColor(st.pal.Text),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
											trailing := firstNonEmpty(it.Trailing, it.Value)
											if trailing != "" {
												tCol := st.pal.TextMuted
												if it.TrailingCol != "" {
													tCol = th.Resolve(it.TrailingCol, colortheme.RoleText, st.pal, st.rawColor, tCol)
												}
												ui.Text(trailing).Style(
													mygostyle.FontSize(DetailFontLabel),
													mygostyle.FontWeight(600),
													mygostyle.FontFeatures("tnum"),
													mygostyle.TextColor(tCol),
													mygostyle.NoWrap(true),
													mygostyle.NoShrink(true),
												)
											}
										})
										sub := firstNonEmpty(it.Subtitle, it.Caption, it.Description)
										if sub != "" {
											ui.Text(sub).Style(
												mygostyle.FontSize(DetailFontLabel),
												mygostyle.TextColor(st.pal.TextMuted),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										}
									})
								}
							})
						}
						for pad := end - start; pad < cols; pad++ {
							ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
						}
					})
				}
			})
		})
	}

	outer.Children(func() {
		// Toolbar: optional title/subtitle/count on the left, segmented view switcher on the right.
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.SpaceBetween),
			mygostyle.Gap(DetailItemGap),
			mygostyle.Wrap(true),
		).Children(func() {
			if title != "" || subtitle != "" || showCount {
				ui.Row().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(DetailItemGap)).Children(func() {
					if title != "" {
						ui.Text(title).Style(
							mygostyle.FontSize(DetailFontSectionTitle),
							mygostyle.FontWeight(600),
							mygostyle.TextColor(st.pal.Text),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					}
					if subtitle != "" {
						ui.Text(subtitle).Style(
							mygostyle.FontSize(DetailFontCaption),
							mygostyle.TextColor(st.pal.TextMuted),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
					}
					if showCount && !hasCustomChildren {
						cntText := fmt.Sprintf("%d 项", len(items))
						if isEn {
							cntText = fmt.Sprintf("%d items", len(items))
						}
						ui.Row().Style(
							mygostyle.Padding(2, 8),
							mygostyle.Radius(DetailRadiusPill),
							mygostyle.Background(baseTh.SurfaceSubtle),
							mygostyle.NoShrink(true),
						).Children(func() {
							ui.Text(cntText).Style(
								mygostyle.FontSize(DetailFontLabel),
								mygostyle.FontFeatures("tnum"),
								mygostyle.TextColor(st.pal.TextMuted),
								mygostyle.NoWrap(true),
							)
						})
					}
				})
			} else {
				ui.Spacer()
			}

			// Built-in segmented view switcher.
			if len(views) > 1 {
				ui.Dynamic(func() {
					activeView := currentView()
					tray := ui.Row().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal).Style(
						mygostyle.Padding(2),
						mygostyle.Radius(9),
						mygostyle.Gap(2),
						mygostyle.Background(baseTh.SurfaceSubtle),
						mygostyle.BorderWidth(1),
						mygostyle.BorderColor(st.pal.Border),
						mygostyle.NoShrink(true),
					)
					tray.Children(func() {
						for _, v := range views {
							v := v
							active := v.Value == activeView
							btnAttrs := []mygostyle.Attr{
								mygostyle.Padding(4, 10),
								mygostyle.Radius(DetailRadiusItem),
								mygostyle.Align(mygostyle.Center),
								mygostyle.Justify(mygostyle.Center),
								mygostyle.Gap(5),
							}
							fg := st.pal.TextMuted
							if v.Disabled {
								btnAttrs = append(btnAttrs, mygostyle.Opacity(0.42))
							} else {
								btnAttrs = append(btnAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
							}
							if active {
								btnAttrs = append(btnAttrs,
									mygostyle.Background(baseTh.SurfaceElevated),
									mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 1, Blur: 3, Color: mygostyle.RGBA(0, 0, 0, 0.14)}),
								)
								fg = st.pal.Text
							} else if !v.Disabled {
								btnAttrs = append(btnAttrs, mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)))
							}
							btn := ui.ButtonBase().
								Key("collection-view-" + key + "-" + v.Value).
								Role(ui.RoleRadio).
								Label(v.Label).
								Disabled(v.Disabled).
								Style(btnAttrs...).Children(func() {
								if v.Icon != "" {
									if ic := opts.lookupIcon(v.Icon); ic != nil {
										ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(fg), mygostyle.NoShrink(true))
									}
								}
								ui.Text(v.Label).Style(
									mygostyle.FontSize(DetailFontLabel),
									mygostyle.FontWeight(600),
									mygostyle.TextColor(fg),
									mygostyle.NoWrap(true),
								)
							})
							if !active && !v.Disabled {
								btn.OnClick(func() { setView(v.Value) })
							}
						}
					})
				})
			}
		})

		// Persistent scroll container wraps the dynamic body so switching
		// between Grid and List preserves scroll position.
		if internalScroll {
			sv := ui.ScrollView().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Grow(1),
				mygostyle.Shrink(1),
				mygostyle.MinHeight(0),
				mygostyle.MinWidth(0),
			)
			if opts.ScrollState != nil {
				if ss := opts.ScrollState(opts.pageScrollKey("collection:" + key)); ss != nil {
					sv = sv.TrackScroll(ss)
				}
			}
			sv.Children(renderBody)
		} else {
			renderBody()
		}
	})

	if len(galleryItems) > 0 {
		renderGalleryLightbox(lightboxOpen, galleryItems, lightboxIdx, nil, th, opts, st, imgBase)
	}
}

func renderCardGrid(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	items, _ := bar.ParseCollectionItems(props["items"])
	hasChildren := props["items"] == nil && len(n.Children) > 0
	if !hasChildren && len(items) == 0 {
		def := "暂无卡片"
		if isEnglishLang(opts.Lang) {
			def = "No cards"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	baseTh := st.themeFor(th)
	gap := resolveDetailGap(props, "gap", DetailGroupGap)
	radius := DetailRadiusCard
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	explicitCols := 0
	if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
		explicitCols = int(clampF(c, 1, 6))
	}
	minColW := DetailCardMinColWidth
	if explicitCols > 0 {
		minColW = 160
	}
	if mw, ok := PropFloat(props, "minColumnWidth"); ok && mw >= 100 {
		minColW = clampF(mw, 100, 600)
	}
	variant := "card"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "card", "subtle", "outlined":
			variant = strings.ToLower(strings.TrimSpace(v))
		}
	}
	selectedID, _ := PropString(props, "selected")
	imgBase := copyImageAuthProps(props)
	fallbackW := resolveContainerWidth(opts)

	outer := applySizeProps(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)), props)
	measured := outer.Size()
	outer.Children(func() {
		ui.Dynamic(func() {
			availW := measured.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gap)

			if hasChildren {
				total := len(n.Children)
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < total; start += cols {
						end := min(total, start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
							for i := start; i < end; i++ {
								ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
									renderNodeWith(n.Children[i], th, opts, st)
								})
							}
							for pad := end - start; pad < cols; pad++ {
								ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
							}
						})
					}
				})
				return
			}

			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
				for start := 0; start < len(items); start += cols {
					end := min(len(items), start+cols)
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
						for i := start; i < end; i++ {
							it := items[i]
							isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
							clickable := !it.Disabled && n.OnChangeID != ""

							bg := baseTh.SurfaceCard
							borderW := float32(1)
							borderCol := st.pal.Border
							switch variant {
							case "subtle":
								bg = baseTh.SurfaceSubtle
								borderW = 0
							case "outlined":
								bg = mygostyle.Transparent
							}
							if isSelected {
								bg = baseTh.AccentSurface
								borderW = 1.5
								borderCol = baseTh.Accent
							}

							cAttrs := []mygostyle.Attr{
								mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
								mygostyle.Direction(mygostyle.Vertical),
								mygostyle.Background(bg),
								mygostyle.Radius(radius),
								mygostyle.Overflow(mygostyle.Clip),
							}
							if borderW > 0 {
								cAttrs = append(cAttrs, mygostyle.BorderWidth(borderW), mygostyle.BorderColor(borderCol))
							}
							if it.Disabled {
								cAttrs = append(cAttrs, mygostyle.Opacity(0.48))
							} else if clickable {
								cAttrs = append(cAttrs,
									mygostyle.Cursor(mygostyle.CursorPointer),
									mygostyle.Hover(mygostyle.BorderColor(baseTh.Accent)),
								)
							}

							cardEl := ui.Column().Key("card-grid-" + it.ID).Style(cAttrs...)
							res := cardEl.Children(func() {
								if it.Thumb != "" || it.Src != "" {
									imgProps := make(map[string]any, len(imgBase)+6)
									for k, v := range imgBase {
										imgProps[k] = v
									}
									imgProps["key"] = "card-img:" + it.ID
									imgProps["src"] = firstNonEmpty(it.Thumb, it.Src)
									imgProps["fillWidth"] = true
									imgProps["height"] = float32(124)
									imgProps["fit"] = "cover"
									imgProps["radius"] = float32(0)
									imgProps["placeholderStatus"] = true
									imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
									ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(124), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
										renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
									})
								}
								ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Padding(12, 14), mygostyle.Gap(6)).Children(func() {
									// Header row: icon + title + badge
									ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
										if it.Dot != "" {
											dotCol := th.Resolve(it.Dot, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Success)
											ui.Box().Style(mygostyle.Width(7), mygostyle.Height(7), mygostyle.Radius(4), mygostyle.Background(dotCol), mygostyle.NoShrink(true))
										}
											if it.Icon != "" {
												icCol := st.pal.TextMuted
												if it.IconColor != "" {
													icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
												} else if it.Tone != "" {
													icCol = th.Resolve(it.Tone, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
												}
												renderControlIcon(ui.Element{}, it.Icon, opts, 14, icCol, false)
											}
										ui.Text(it.Title).Style(
											mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
											mygostyle.FontSize(DetailFontControl),
											mygostyle.FontWeight(600),
											mygostyle.TextColor(st.pal.Text),
											mygostyle.SingleLine(true),
											mygostyle.Ellipsis("…"),
										)
										if it.Badge != "" {
											bt := it.BadgeTone
											if bt == "" {
												bt = "accent"
											}
											bfg, bbg := baseTh.toneColors(bt)
											ui.Row().Style(mygostyle.Padding(2, 7), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(bbg), mygostyle.NoShrink(true)).Children(func() {
												ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
											})
										}
									})

									// Optional KPI value row
									if it.Value != "" {
										valCol := st.pal.Text
										if it.Tone != "" {
											valCol = th.Resolve(it.Tone, colortheme.RoleText, st.pal, st.rawColor, valCol)
										}
										ui.Row().Style(mygostyle.Align(mygostyle.End), mygostyle.Gap(6), mygostyle.Wrap(true)).Children(func() {
											vAttrs := []mygostyle.Attr{
												mygostyle.FontSize(22),
												mygostyle.FontWeight(650),
												mygostyle.FontFeatures("tnum"),
												mygostyle.TextColor(valCol),
												mygostyle.NoWrap(true),
											}
											if it.Mono {
												vAttrs = append(vAttrs, mygostyle.Font("monospace"))
											}
											ui.Text(it.Value).Style(vAttrs...)
											if it.Unit != "" {
												ui.Text(it.Unit).Style(mygostyle.FontSize(DetailFontCaption), mygostyle.TextColor(st.pal.TextMuted), mygostyle.Padding(0, 0, 2, 0))
											}
											if it.Delta != "" {
												dt := it.DeltaTone
												if dt == "" {
													dt = "accent"
												}
												dfg, dbg := baseTh.toneColors(dt)
												ui.Row().Style(mygostyle.Padding(2, 6), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(dbg)).Children(func() {
													ui.Text(it.Delta).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(dfg), mygostyle.NoWrap(true))
												})
											}
										})
									}

									if it.Subtitle != "" {
										ui.Text(it.Subtitle).Style(
											mygostyle.FontSize(DetailFontCaption),
											mygostyle.TextColor(st.pal.TextMuted),
											mygostyle.Wrap(true),
										)
									}
									if it.Description != "" && it.Description != it.Subtitle {
										ui.Text(it.Description).Style(
											mygostyle.FontSize(DetailFontCaption),
											mygostyle.TextColor(st.pal.TextMuted),
											mygostyle.Wrap(true),
										)
									}
									if it.Footer != "" {
										ui.Text(it.Footer).Style(
											mygostyle.FontSize(DetailFontLabel),
											mygostyle.FontFeatures("tnum"),
											mygostyle.TextColor(baseTh.TextFaint),
											mygostyle.SingleLine(true),
											mygostyle.Ellipsis("…"),
										)
									}
								})
							})
							if clickable {
								id := it.ID
								res.OnClick(func() { opts.fireActionArg(n.OnChangeID, id) })
							}
						}
						for pad := end - start; pad < cols; pad++ {
							ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
						}
					})
				}
			})
		})
	})
}

func renderKeyValue(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	items, _ := bar.ParseKeyValueItems(props)
	if len(items) == 0 {
		return
	}

	baseTh := st.themeFor(th)
	layout := "row"
	if l, ok := PropString(props, "layout"); ok {
		switch strings.ToLower(strings.TrimSpace(l)) {
		case "row", "stacked", "grid":
			layout = strings.ToLower(strings.TrimSpace(l))
		}
	}
	spec := densitySpecFor(props["density"])
	dividers := propBool(props, "dividers", len(items) > 1 && layout == "row")
	bordered := propBool(props, "bordered", false)
	labelW, hasLabelW := PropFloat(props, "labelWidth")

	renderRowItem := func(it bar.KeyValueItem) {
		valCol := st.pal.Text
		if it.ValueColor != "" {
			valCol = th.Resolve(it.ValueColor, colortheme.RoleText, st.pal, st.rawColor, valCol)
		}
		valAttrs := []mygostyle.Attr{
			mygostyle.FontSize(DetailFontControl),
			mygostyle.FontWeight(600),
			mygostyle.FontFeatures("tnum"),
			mygostyle.TextColor(valCol),
		}
		if it.Mono {
			valAttrs = append(valAttrs, mygostyle.Font("monospace"))
		}

		if layout == "stacked" || layout == "grid" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(3)).Children(func() {
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(5), mygostyle.MinWidth(0)).Children(func() {
					if it.Icon != "" {
						icCol := st.pal.TextMuted
						if it.IconColor != "" {
							icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, icCol)
						}
						renderControlIcon(ui.Element{}, it.Icon, opts, 12, icCol, false)
					}
					ui.Text(it.Label).Style(
						mygostyle.FontSize(DetailFontLabel),
						mygostyle.FontWeight(500),
						mygostyle.TextColor(st.pal.TextMuted),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					)
				})
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(6), mygostyle.Wrap(true), mygostyle.MinWidth(0)).Children(func() {
					ui.Text(firstNonEmpty(it.Value, "--")).Style(append(valAttrs, mygostyle.Wrap(true))...)
					if it.Secondary != "" {
						ui.Text(it.Secondary).Style(
							mygostyle.FontSize(DetailFontCaption),
							mygostyle.FontFeatures("tnum"),
							mygostyle.TextColor(st.pal.TextMuted),
							mygostyle.NoWrap(true),
						)
					}
					if it.Badge != "" {
						bt := it.BadgeTone
						if bt == "" {
							bt = "accent"
						}
						bfg, bbg := baseTh.toneColors(bt)
						ui.Row().Style(mygostyle.Padding(2, 7), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(bbg)).Children(func() {
							ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
						})
					}
				})
				if it.Description != "" {
					ui.Text(it.Description).Style(mygostyle.FontSize(DetailFontLabel), mygostyle.TextColor(baseTh.TextFaint), mygostyle.Wrap(true))
				}
			})
			return
		}

		// Standard horizontal row layout with safe narrow wrapping/truncation.
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.SpaceBetween),
			mygostyle.Gap(DetailGroupGap),
			mygostyle.Padding(spec.PadY, 0),
		).Children(func() {
			lblWrapAttrs := []mygostyle.Attr{mygostyle.Align(mygostyle.Center), mygostyle.Gap(6), mygostyle.MinWidth(0)}
			if hasLabelW && labelW > 0 {
				lblWrapAttrs = append(lblWrapAttrs, mygostyle.Width(labelW), mygostyle.NoShrink(true))
			} else {
				lblWrapAttrs = append(lblWrapAttrs, mygostyle.Grow(1), mygostyle.Shrink(1))
			}
			ui.Row().Style(lblWrapAttrs...).Children(func() {
				if it.Icon != "" {
					icCol := st.pal.TextMuted
					if it.IconColor != "" {
						icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, icCol)
					}
					renderControlIcon(ui.Element{}, it.Icon, opts, 13, icCol, false)
				}
				ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
					ui.Text(it.Label).Style(
						mygostyle.FontSize(DetailFontControl),
						mygostyle.TextColor(st.pal.TextMuted),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					)
					if it.Description != "" {
						ui.Text(it.Description).Style(
							mygostyle.FontSize(DetailFontLabel),
							mygostyle.TextColor(baseTh.TextFaint),
							mygostyle.Wrap(true),
						)
					}
				})
			})
			valWrapAttrs := []mygostyle.Attr{mygostyle.Align(mygostyle.Center), mygostyle.Gap(6), mygostyle.MinWidth(0)}
			if hasLabelW && labelW > 0 {
				valWrapAttrs = append(valWrapAttrs, mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Justify(mygostyle.End))
			} else {
				valWrapAttrs = append(valWrapAttrs, mygostyle.Shrink(1))
			}
			ui.Row().Style(valWrapAttrs...).Children(func() {
				if it.Badge != "" {
					bt := it.BadgeTone
					if bt == "" {
						bt = "accent"
					}
					bfg, bbg := baseTh.toneColors(bt)
					ui.Row().Style(mygostyle.Padding(2, 7), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(bbg), mygostyle.NoShrink(true)).Children(func() {
						ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
					})
				}
				ui.Text(firstNonEmpty(it.Value, "--")).Style(append(valAttrs, mygostyle.TextAlign(mygostyle.End), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))...)
				if it.Secondary != "" {
					ui.Text(it.Secondary).Style(
						mygostyle.FontSize(DetailFontCaption),
						mygostyle.FontFeatures("tnum"),
						mygostyle.TextColor(st.pal.TextMuted),
						mygostyle.NoWrap(true),
						mygostyle.NoShrink(true),
					)
				}
			})
		})
	}

	outerAttrs := []mygostyle.Attr{mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)}
	if bordered {
		outerAttrs = append(outerAttrs,
			mygostyle.Background(baseTh.SurfaceCard),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Radius(DetailRadiusCard),
			mygostyle.Padding(4, 14),
		)
	}
	if layout == "stacked" {
		outerAttrs = append(outerAttrs, mygostyle.Gap(DetailGroupGap))
		if bordered {
			outerAttrs = append(outerAttrs, mygostyle.Padding(12, 14))
		}
	}

	outer := applySizeProps(ui.Column().Style(outerAttrs...), props)
	if layout == "grid" {
		explicitCols := 0
		if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
			explicitCols = int(clampF(c, 1, 4))
		}
		minColW := float32(180)
		if mw, ok := PropFloat(props, "minColumnWidth"); ok && mw >= 100 {
			minColW = clampF(mw, 100, 480)
		}
		gap := resolveDetailGap(props, "gap", DetailGroupGap)
		fallbackW := resolveContainerWidth(opts)
		if bordered {
			outer = outer.Style(mygostyle.Padding(12, 14))
		}
		measured := outer.Size()
		outer.Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 4, gap)
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < len(items); start += cols {
						end := min(len(items), start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Start)).Children(func() {
							for i := start; i < end; i++ {
								ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
									renderRowItem(items[i])
								})
							}
							for pad := end - start; pad < cols; pad++ {
								ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
							}
						})
					}
				})
			})
		})
		return
	}

	outer.Children(func() {
		for idx, it := range items {
			renderRowItem(it)
			if dividers && idx < len(items)-1 {
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(st.pal.Border))
			}
		}
	})
}

func renderEmptyState(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	title, _ := PropString(props, "title")
	if title == "" {
		if isEnglishLang(opts.Lang) {
			title = "Nothing here yet"
		} else {
			title = "暂无内容"
		}
	}
	desc, _ := PropString(props, "description")
	if desc == "" {
		desc, _ = PropString(props, "subtitle")
	}
	iconName, _ := PropString(props, "icon")
	actionLabel, _ := PropString(props, "actionLabel")
	actionVariant, _ := PropString(props, "actionVariant")
	if actionVariant == "" {
		actionVariant = "primary"
	}
	compact := propBool(props, "compact", false)
	bordered := propBool(props, "bordered", false)

	padY := float32(28)
	padX := float32(20)
	if compact {
		padY = 18
		padX = 14
	}
	attrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Padding(padY, padX),
		mygostyle.Gap(DetailItemGap),
	}
	if bordered {
		attrs = append(attrs,
			mygostyle.Background(baseTh.SurfaceSubtle),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Radius(DetailRadiusCard),
		)
	}
	wrap := applySizeProps(ui.Column().Style(attrs...), props)
	wrap.Children(func() {
		if iconName != "" {
			if ic := opts.lookupIcon(iconName); ic != nil {
				boxSide := float32(42)
				icSize := float32(20)
				if compact {
					boxSide = 36
					icSize = 18
				}
				ui.Box().Style(
					mygostyle.Width(boxSide), mygostyle.Height(boxSide),
					mygostyle.Radius(DetailRadiusMedia),
					mygostyle.Background(baseTh.SurfaceSubtle),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(st.pal.Border),
					mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
				).Children(func() {
					ui.Icon(ic).Style(mygostyle.FontSize(icSize), mygostyle.TextColor(st.pal.TextMuted))
				})
			}
		}
		ui.Text(title).Style(
			mygostyle.FontSize(DetailFontSectionTitle),
			mygostyle.FontWeight(600),
			mygostyle.TextColor(st.pal.Text),
			mygostyle.TextAlign(mygostyle.Center),
			mygostyle.Wrap(true),
		)
		if desc != "" {
			ui.Text(desc).Style(
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(st.pal.TextMuted),
				mygostyle.TextAlign(mygostyle.Center),
				mygostyle.MaxWidth(420),
				mygostyle.Wrap(true),
			)
		}
		if actionLabel != "" && n.OnClickID != "" {
			btnNode := &bar.Node{
				Type: "Button",
				Text: actionLabel,
				Props: map[string]any{
					"variant": actionVariant,
				},
				OnClickID: n.OnClickID,
			}
			renderButton(btnNode, th, opts, st)
		}
	})
}

func renderSkeleton(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	variant := "lines"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "lines", "card", "list", "grid", "hero", "article", "reply", "comment", "feedrow":
			variant = strings.ToLower(strings.TrimSpace(v))
		}
	}
	count := 3
	if c, ok := PropFloat(props, "count"); ok && c >= 1 {
		count = int(clampF(c, 1, 12))
	} else if r, ok := PropFloat(props, "rows"); ok && r >= 1 {
		count = int(clampF(r, 1, 12))
	}
	explicitCols := 3
	if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
		explicitCols = int(clampF(c, 1, 6))
	}
	aspectVal := float32(4.0 / 3.0)
	if r, _, ok := bar.ParseAspectRatio(props["aspectRatio"]); ok && r > 0 {
		aspectVal = float32(r)
	}
	gap := resolveDetailGap(props, "gap", DetailItemGap)
	radius := DetailRadiusMedia
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	animate := propBool(props, "animate", true)
	if animate {
		if c := ui.Current(); c != nil && c.Preferences().ReduceMotion {
			animate = false
		}
	}

	pulseOpacity := func() mygostyle.Attr {
		return mygostyle.Opacity(1)
	}
	if animate {
		kf := ui.Keyframes([]ui.Keyframe{
			{At: 0, Value: 1},
			{At: 750 * time.Millisecond, Value: 0.45, Ease: ui.EaseInOut},
			{At: 1500 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		pulseOpacity = func() mygostyle.Attr {
			return mygostyle.Dynamic(func() mygostyle.Attr {
				return mygostyle.Opacity(kf.Get())
			})
		}
	}

	barBox := func(attrs ...mygostyle.Attr) {
		all := append([]mygostyle.Attr{
			mygostyle.Background(baseTh.SurfaceHover),
			pulseOpacity(),
		}, attrs...)
		ui.Box().Style(all...)
	}

	wrap := applySizeProps(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)), props)
	fallbackW := resolveContainerWidth(opts)

	switch variant {
	case "hero":
		wrap.Style(mygostyle.Gap(14)).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(12)).Children(func() {
				ui.Column().Style(mygostyle.Grow(1), mygostyle.Gap(10)).Children(func() {
					barBox(mygostyle.Width(96), mygostyle.Height(46), mygostyle.Radius(6))
					barBox(mygostyle.Width(140), mygostyle.Height(14), mygostyle.Radius(4))
				})
				barBox(mygostyle.Width(50), mygostyle.Height(50), mygostyle.Radius(25))
			})
			ui.Row().Style(mygostyle.Gap(12), mygostyle.Wrap(true)).Children(func() {
				for i := 0; i < 4; i++ {
					barBox(mygostyle.Width(48), mygostyle.Height(14), mygostyle.Radius(4))
				}
			})
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(10)).Children(func() {
				for i := 0; i < 4; i++ {
					barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(14), mygostyle.Radius(4))
				}
			})
		})
	case "feedrow":
		wrap.Style(mygostyle.Gap(2)).Children(func() {
			for i := 0; i < count; i++ {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Gap(10),
					mygostyle.Padding(9, 6),
					mygostyle.BorderWidth(0, 0, 1, 0),
					mygostyle.BorderColor(st.pal.Border),
				).Children(func() {
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
						w1 := float32(88 - (i%3)*10)
						w2 := float32(64 - (i%2)*14)
						barBox(mygostyle.Width(mygostyle.Percent(w1)), mygostyle.Height(13), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(w2)), mygostyle.Height(12), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(42)), mygostyle.Height(9.5), mygostyle.Radius(4))
					})
					if i%3 != 2 {
						barBox(mygostyle.Width(44), mygostyle.Height(44), mygostyle.Radius(DetailRadiusItem), mygostyle.NoShrink(true))
					}
				})
			}
		})
	case "article":
		wrap.Style(mygostyle.Gap(12)).Children(func() {
			barBox(mygostyle.Width(mygostyle.Percent(92)), mygostyle.Height(13), mygostyle.Radius(4))
			barBox(mygostyle.Width(mygostyle.Percent(100)), mygostyle.Height(13), mygostyle.Radius(4))
			barBox(mygostyle.Width(mygostyle.Percent(78)), mygostyle.Height(13), mygostyle.Radius(4))
			barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(148), mygostyle.Radius(DetailRadiusMedia))
			barBox(mygostyle.Width(mygostyle.Percent(95)), mygostyle.Height(13), mygostyle.Radius(4))
			barBox(mygostyle.Width(mygostyle.Percent(66)), mygostyle.Height(13), mygostyle.Radius(4))
		})
	case "reply", "comment":
		wrap.Style(mygostyle.Gap(4)).Children(func() {
			for i := 0; i < count; i++ {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Align(mygostyle.Start),
					mygostyle.Gap(10),
					mygostyle.Padding(10, 2),
					mygostyle.BorderWidth(0, 0, 1, 0),
					mygostyle.BorderColor(st.pal.Border),
				).Children(func() {
					barBox(mygostyle.Width(28), mygostyle.Height(28), mygostyle.Radius(14), mygostyle.NoShrink(true))
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.SpaceBetween)).Children(func() {
							barBox(mygostyle.Width(92), mygostyle.Height(11), mygostyle.Radius(4))
							barBox(mygostyle.Width(48), mygostyle.Height(10), mygostyle.Radius(4))
						})
						w1 := float32(92 - (i%3)*8)
						w2 := float32(62 - (i%2)*14)
						barBox(mygostyle.Width(mygostyle.Percent(w1)), mygostyle.Height(12), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(w2)), mygostyle.Height(12), mygostyle.Radius(4))
					})
				})
			}
		})
	case "list":
		wrap.Children(func() {
			for i := 0; i < count; i++ {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(10), mygostyle.Padding(8, 4)).Children(func() {
					barBox(mygostyle.Width(38), mygostyle.Height(38), mygostyle.Radius(DetailRadiusItem), mygostyle.NoShrink(true))
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
						wPct := float32(68 - (i%3)*12)
						barBox(mygostyle.Width(mygostyle.Percent(wPct)), mygostyle.Height(13), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(wPct-18)), mygostyle.Height(10), mygostyle.Radius(4))
					})
					barBox(mygostyle.Width(44), mygostyle.Height(14), mygostyle.Radius(6), mygostyle.NoShrink(true))
				})
			}
		})
	case "grid", "card":
		measured := wrap.Size()
		wrap.Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				minColW := DetailGalleryMinColWidth
				if variant == "card" {
					minColW = DetailCardMinColWidth
				}
				cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gap)
				tileW := max(float32(80), (availW-gap*float32(cols-1))/float32(cols))
				imgH := clampF(tileW/aspectVal, 80, 260)

				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < count; start += cols {
						end := min(count, start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
							for i := start; i < end; i++ {
								ui.Column().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Radius(radius),
									mygostyle.Background(baseTh.SurfaceCard),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(st.pal.Border),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									if variant == "grid" {
										barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(imgH))
									}
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(10, 12), mygostyle.Gap(6)).Children(func() {
										barBox(mygostyle.Width(mygostyle.Percent(72)), mygostyle.Height(13), mygostyle.Radius(4))
										barBox(mygostyle.Width(mygostyle.Percent(48)), mygostyle.Height(10), mygostyle.Radius(4))
									})
								})
							}
							for pad := end - start; pad < cols; pad++ {
								ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
							}
						})
					}
				})
			})
		})
	default:
		wrap.Children(func() {
			for i := 0; i < count; i++ {
				hgt := float32(12)
				pct := float32(100 - (i%4)*14)
				if i == 0 {
					hgt = 18
					pct = 58
				}
				barBox(mygostyle.Width(mygostyle.Percent(pct)), mygostyle.Height(hgt), mygostyle.Radius(6))
			}
		})
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
