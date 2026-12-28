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

type listAsyncCallbacks struct {
	onRetry    func()
	onLoadMore func()
}

func renderAsyncRefreshingStrip(label string, baseTh Theme, opts RenderOptions, st renderState) {
	if strings.TrimSpace(label) == "" {
		if isEnglishLang(opts.Lang) {
			label = "Refreshing…"
		} else {
			label = "刷新中…"
		}
	}
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Padding(5, 10),
		mygostyle.Radius(DetailRadiusControl),
		mygostyle.Background(baseTh.SurfaceSubtle),
		mygostyle.BorderWidth(1),
		mygostyle.BorderColor(st.pal.Border),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Gap(6),
		mygostyle.NoShrink(true),
	).Children(func() {
		if ic := opts.lookupIcon("refresh-cw"); ic != nil {
			ui.Icon(ic).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(baseTh.Accent), mygostyle.NoShrink(true))
		}
		ui.Text(label).Style(
			mygostyle.FontSize(DetailFontLabel),
			mygostyle.FontWeight(550),
			mygostyle.TextColor(st.pal.TextMuted),
			mygostyle.NoWrap(true),
		)
	})
}

func renderAsyncStaleErrorBanner(errMsg, retryLabel string, onRetry func(), baseTh Theme, opts RenderOptions, st renderState) {
	if strings.TrimSpace(retryLabel) == "" {
		if isEnglishLang(opts.Lang) {
			retryLabel = "Retry"
		} else {
			retryLabel = "重试"
		}
	}
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Padding(7, 10),
		mygostyle.Radius(DetailRadiusControl),
		mygostyle.Background(baseTh.DangerSurface),
		mygostyle.BorderWidth(1),
		mygostyle.BorderColor(baseTh.Danger.Alpha(0.32)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.SpaceBetween),
		mygostyle.Gap(8),
		mygostyle.NoShrink(true),
	).Children(func() {
		ui.Row().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
			if ic := opts.lookupIcon("alert-circle"); ic != nil {
				ui.Icon(ic).Style(mygostyle.FontSize(13), mygostyle.TextColor(baseTh.Danger), mygostyle.NoShrink(true))
			}
			ui.Text(errMsg).Style(
				mygostyle.Grow(1),
				mygostyle.Shrink(1),
				mygostyle.MinWidth(0),
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(st.pal.Text),
				mygostyle.Wrap(true),
			)
		})
		if onRetry != nil {
			btn := ui.ButtonBase().Style(
				mygostyle.Padding(4, 10),
				mygostyle.Radius(DetailRadiusItem),
				mygostyle.Background(baseTh.SurfaceElevated),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(st.pal.Border),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.NoShrink(true),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
				mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
			).Children(func() {
				ui.Text(retryLabel).Style(
					mygostyle.FontSize(DetailFontLabel),
					mygostyle.FontWeight(600),
					mygostyle.TextColor(st.pal.Text),
					mygostyle.NoWrap(true),
				)
			})
			btn.OnClick(onRetry)
		}
	})
}

func renderAsyncErrorEmpty(errMsg, retryLabel string, onRetry func(), th Theme, opts RenderOptions, st renderState) {
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)
	title := "加载失败"
	if isEn {
		title = "Failed to load"
	}
	if strings.TrimSpace(retryLabel) == "" {
		if isEn {
			retryLabel = "Retry"
		} else {
			retryLabel = "重试"
		}
	}
	ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Padding(22, 16),
		mygostyle.Gap(DetailItemGap),
	).Children(func() {
		if ic := opts.lookupIcon("alert-circle"); ic != nil {
			ui.Box().Style(
				mygostyle.Width(38), mygostyle.Height(38),
				mygostyle.Radius(DetailRadiusMedia),
				mygostyle.Background(baseTh.DangerSurface),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(baseTh.Danger.Alpha(0.28)),
				mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
			).Children(func() {
				ui.Icon(ic).Style(mygostyle.FontSize(18), mygostyle.TextColor(baseTh.Danger))
			})
		}
		ui.Text(title).Style(
			mygostyle.FontSize(DetailFontSectionTitle),
			mygostyle.FontWeight(600),
			mygostyle.TextColor(st.pal.Text),
			mygostyle.TextAlign(mygostyle.Center),
		)
		if errMsg != "" {
			ui.Text(errMsg).Style(
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(st.pal.TextMuted),
				mygostyle.TextAlign(mygostyle.Center),
				mygostyle.MaxWidth(420),
				mygostyle.Wrap(true),
			)
		}
		if onRetry != nil {
			btn := ui.ButtonBase().Style(
				mygostyle.Padding(6, 14),
				mygostyle.Radius(DetailRadiusControl),
				mygostyle.Background(baseTh.AccentSurface),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(baseTh.Accent.Alpha(0.28)),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
				mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
			).Children(func() {
				ui.Text(retryLabel).Style(
					mygostyle.FontSize(DetailFontControl),
					mygostyle.FontWeight(600),
					mygostyle.TextColor(baseTh.Accent),
					mygostyle.NoWrap(true),
				)
			})
			btn.OnClick(onRetry)
		}
	})
}

func renderAsyncLoadMoreFooter(loadingMore, hasMore bool, loadMoreLabel, endText string, onLoadMore func(), th Theme, opts RenderOptions, st renderState) {
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)
	if loadingMore {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Padding(4, 0), mygostyle.Gap(4)).Children(func() {
			renderSkeleton(&bar.Node{
				Type: "Skeleton",
				Props: map[string]any{
					"variant": "list",
					"count":   2,
					"gap":     float64(4),
				},
			}, th, opts, st)
		})
		return
	}
	if hasMore && onLoadMore != nil {
		lbl := strings.TrimSpace(loadMoreLabel)
		if lbl == "" {
			if isEn {
				lbl = "Load more"
			} else {
				lbl = "加载更多"
			}
		}
		btn := ui.ButtonBase().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(32),
			mygostyle.Radius(DetailRadiusControl),
			mygostyle.Background(baseTh.SurfaceSubtle),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
			mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
		).Children(func() {
			ui.Text(lbl).Style(
				mygostyle.FontSize(DetailFontControl),
				mygostyle.FontWeight(550),
				mygostyle.TextColor(st.pal.Text),
				mygostyle.NoWrap(true),
			)
		})
		btn.OnClick(onLoadMore)
		return
	}
	if strings.TrimSpace(endText) != "" {
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Padding(6, 4),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
		).Children(func() {
			ui.Text(strings.TrimSpace(endText)).Style(
				mygostyle.FontSize(DetailFontLabel),
				mygostyle.TextColor(baseTh.TextFaint),
				mygostyle.NoWrap(true),
			)
		})
	}
}

type colorCardStyle struct {
	bg          mygostyle.Color
	hasGradient bool
	gradient    ui.LinearGradient
	border      mygostyle.Color
	wmColor     mygostyle.Color
	vivid       bool
	fg          mygostyle.Color
	subFg       mygostyle.Color
	faintFg     mygostyle.Color
}

var defaultPastelCycle = []string{"sky", "mint", "cream", "lavender", "pink", "sand"}

func resolveColorCardStyle(it bar.CollectionItem, idx int, th Theme, st renderState) colorCardStyle {
	baseTh := st.themeFor(th)
	preset := strings.ToLower(strings.TrimSpace(it.Preset))
	if preset == "" && it.Background == "" {
		switch strings.ToLower(strings.TrimSpace(it.Tone)) {
		case "success":
			preset = "mint"
		case "warning":
			preset = "cream"
		case "danger", "error":
			preset = "pink"
		case "purple":
			preset = "lavender"
		case "cyan", "accent", "primary":
			preset = "sky"
		default:
			preset = defaultPastelCycle[idx%len(defaultPastelCycle)]
		}
	}

	out := colorCardStyle{
		bg:      baseTh.PastelSand,
		border:  baseTh.PastelSandBorder,
		wmColor: baseTh.PastelSandInk,
		fg:      st.pal.Text,
		subFg:   st.pal.TextMuted,
		faintFg: baseTh.TextFaint,
	}

	setVivid := func(fromTok, toTok, borderTok string) {
		fromCol := baseTh.Color(fromTok, baseTh.Accent)
		toCol := baseTh.Color(toTok, baseTh.Accent)
		out.hasGradient = true
		out.gradient = ui.LinearGradient{
			From:  fromCol,
			To:    toCol,
			Angle: 145,
			Oklab: true,
		}
		out.bg = fromCol
		out.border = baseTh.Color(borderTok, fromCol)
		out.wmColor = mygostyle.Hex("#FFFFFF")
		out.vivid = true
		out.fg = mygostyle.Hex("#FFFFFF")
		out.subFg = mygostyle.RGBA(255, 255, 255, 0.86)
		out.faintFg = mygostyle.RGBA(255, 255, 255, 0.72)
	}

	switch preset {
	case "pink", "rose", "pastelpink", "pastelrose":
		out.bg, out.border, out.wmColor = baseTh.PastelPink, baseTh.PastelPinkBorder, baseTh.PastelPinkInk
	case "cream", "amber", "yellow", "pastelcream", "pastelamber", "pastelyellow":
		out.bg, out.border, out.wmColor = baseTh.PastelCream, baseTh.PastelCreamBorder, baseTh.PastelCreamInk
	case "mint", "green", "pastelmint", "pastelgreen":
		out.bg, out.border, out.wmColor = baseTh.PastelMint, baseTh.PastelMintBorder, baseTh.PastelMintInk
	case "lavender", "purple", "pastellavender", "pastelpurple":
		out.bg, out.border, out.wmColor = baseTh.PastelLavender, baseTh.PastelLavenderBorder, baseTh.PastelLavenderInk
	case "sky", "blue", "pastelsky", "pastelblue":
		out.bg, out.border, out.wmColor = baseTh.PastelSky, baseTh.PastelSkyBorder, baseTh.PastelSkyInk
	case "sand", "neutral", "pastelsand", "pastelneutral":
		out.bg, out.border, out.wmColor = baseTh.PastelSand, baseTh.PastelSandBorder, baseTh.PastelSandInk
	case "blue-vivid", "vivid-blue":
		setVivid("vividBlueFrom", "vividBlueTo", "vividBlueBorder")
	case "green-vivid", "vivid-green":
		setVivid("vividGreenFrom", "vividGreenTo", "vividGreenBorder")
	case "amber-vivid", "vivid-amber":
		setVivid("vividAmberFrom", "vividAmberTo", "vividAmberBorder")
	case "rose-vivid", "vivid-rose":
		setVivid("vividRoseFrom", "vividRoseTo", "vividRoseBorder")
	case "purple-vivid", "vivid-purple":
		setVivid("vividPurpleFrom", "vividPurpleTo", "vividPurpleBorder")
	}

	if it.Background != "" {
		out.hasGradient = false
		out.bg = th.Resolve(it.Background, colortheme.RoleSurface, st.pal, st.rawColor, out.bg)
		if !out.vivid {
			out.border = st.pal.Border
		}
	}
	if it.BorderColor != "" {
		out.border = th.Resolve(it.BorderColor, colortheme.RoleBorder, st.pal, st.rawColor, out.border)
	}
	if it.WatermarkColor != "" {
		out.wmColor = th.Resolve(it.WatermarkColor, colortheme.RoleAccent, st.pal, st.rawColor, out.wmColor)
	}
	return out
}

func renderCardWatermark(it bar.CollectionItem, wmColor mygostyle.Color, size float32, opts RenderOptions) {
	if it.WatermarkSvg == "" && it.WatermarkIcon == "" {
		return
	}
	var svg *ui.SVG
	if it.WatermarkSvg != "" {
		svg = ParseSVG(it.WatermarkSvg)
	}
	if svg == nil && it.WatermarkIcon != "" {
		svg = opts.lookupIcon(it.WatermarkIcon)
	}
	if svg == nil {
		return
	}
	op := float32(0.18)
	if it.WatermarkOpacity > 0 {
		op = clampF(float32(it.WatermarkOpacity), 0.04, 0.85)
	}
	boxAttrs := []mygostyle.Attr{
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Right(-6),
		mygostyle.Bottom(-8),
		mygostyle.Opacity(op),
	}
	if it.WatermarkRotate != 0 {
		boxAttrs = append(boxAttrs, mygostyle.Rotate(float32(it.WatermarkRotate)))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		ui.Icon(svg).Style(mygostyle.FontSize(size), mygostyle.TextColor(wmColor))
	})
}

func renderTagPills(tags []string, maxTags int, vivid bool, baseTh Theme, st renderState) {
	if len(tags) == 0 {
		return
	}
	n := len(tags)
	if maxTags > 0 && n > maxTags {
		n = maxTags
	}
	pillBg := baseTh.SurfaceSubtle
	pillBorder := st.pal.Border
	pillFg := st.pal.TextMuted
	if vivid {
		pillBg = mygostyle.RGBA(255, 255, 255, 0.18)
		pillBorder = mygostyle.RGBA(255, 255, 255, 0.24)
		pillFg = mygostyle.Hex("#FFFFFF")
	}
	ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(5), mygostyle.Wrap(true)).Children(func() {
		for i := 0; i < n; i++ {
			tag := strings.TrimSpace(tags[i])
			if tag == "" {
				continue
			}
			ui.Row().Style(
				mygostyle.Padding(2, 7),
				mygostyle.Radius(DetailRadiusPill),
				mygostyle.Background(pillBg),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(pillBorder),
				mygostyle.Align(mygostyle.Center),
			).Children(func() {
				ui.Text(tag).Style(
					mygostyle.FontSize(10.5),
					mygostyle.FontWeight(500),
					mygostyle.TextColor(pillFg),
					mygostyle.NoWrap(true),
				)
			})
		}
	})
}

func normalizeListVariant(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "icon", "icons", "iconlist":
		return "icon"
	case "colorcard", "colorcards", "cards", "pastel":
		return "colorCard"
	case "feed", "posts":
		return "feed"
	case "table":
		return "table"
	default:
		return "default"
	}
}

type listTableColumn struct {
	Key   string
	Label string
	Width float32
	Align string
}

func parseListTableColumns(raw any, items []bar.CollectionItem, isEn bool) []listTableColumn {
	if list, ok := raw.([]any); ok && len(list) > 0 {
		cols := make([]listTableColumn, 0, len(list))
		for _, entry := range list {
			switch v := entry.(type) {
			case string:
				k := strings.TrimSpace(v)
				if k != "" {
					cols = append(cols, listTableColumn{Key: k, Label: k, Align: "start"})
				}
			case map[string]any:
				k, _ := PropString(v, "key")
				k = strings.TrimSpace(k)
				lbl, _ := PropString(v, "label")
				lbl = strings.TrimSpace(lbl)
				if lbl == "" {
					lbl, _ = PropString(v, "title")
					lbl = strings.TrimSpace(lbl)
				}
				if k == "" {
					k = lbl
				}
				if lbl == "" {
					lbl = k
				}
				if k == "" {
					continue
				}
				var w float32
				if wf, ok := PropFloat(v, "width"); ok && wf > 0 {
					w = clampF(wf, 36, 400)
				}
				al, _ := PropString(v, "align")
				al = strings.ToLower(strings.TrimSpace(al))
				if al == "" {
					al = "start"
				}
				cols = append(cols, listTableColumn{Key: k, Label: lbl, Width: w, Align: al})
			}
		}
		if len(cols) > 0 {
			return cols
		}
	}

	// Auto-columns derived from populated item fields.
	titleLbl, subLbl, badgeLbl, valLbl, metaLbl := "名称", "说明", "状态", "数值", "备注"
	if isEn {
		titleLbl, subLbl, badgeLbl, valLbl, metaLbl = "Title", "Subtitle", "Status", "Value", "Meta"
	}
	cols := []listTableColumn{{Key: "title", Label: titleLbl, Align: "start"}}
	var hasSub, hasBadge, hasVal, hasMeta bool
	for _, it := range items {
		if it.Subtitle != "" || it.Description != "" || it.Caption != "" {
			hasSub = true
		}
		if it.Badge != "" {
			hasBadge = true
		}
		if it.Value != "" || it.Trailing != "" {
			hasVal = true
		}
		if it.Meta != "" || it.Timestamp != "" {
			hasMeta = true
		}
	}
	if hasSub {
		cols = append(cols, listTableColumn{Key: "subtitle", Label: subLbl, Align: "start"})
	}
	if hasBadge {
		cols = append(cols, listTableColumn{Key: "badge", Label: badgeLbl, Width: 88, Align: "center"})
	}
	if hasVal {
		cols = append(cols, listTableColumn{Key: "value", Label: valLbl, Width: 92, Align: "end"})
	}
	if hasMeta {
		cols = append(cols, listTableColumn{Key: "meta", Label: metaLbl, Width: 96, Align: "end"})
	}
	return cols
}

func collectionItemCellValue(it bar.CollectionItem, key string) string {
	if it.Cells != nil {
		if v, ok := it.Cells[key]; ok {
			return v
		}
	}
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "title", "name", "label":
		return it.Title
	case "subtitle", "description", "caption":
		return firstNonEmpty(it.Subtitle, it.Description, it.Caption)
	case "badge", "status":
		return it.Badge
	case "value", "trailing":
		v := firstNonEmpty(it.Trailing, it.Value)
		if v != "" && it.Unit != "" && !strings.HasSuffix(v, it.Unit) {
			return v + " " + it.Unit
		}
		return v
	case "meta", "timestamp", "time":
		return firstNonEmpty(it.Meta, it.Timestamp)
	case "author":
		return it.Author
	case "footer":
		return it.Footer
	case "delta":
		return it.Delta
	case "rank":
		return it.Rank
	case "tags":
		return strings.Join(it.Tags, ", ")
	default:
		return ""
	}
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
	var async listAsyncCallbacks
	if n.OnRetryID != "" {
		async.onRetry = func() { opts.fireAction(n.OnRetryID) }
	}
	if n.OnLoadMoreID != "" {
		async.onLoadMore = func() { opts.fireAction(n.OnLoadMoreID) }
	}
	renderListCore(items, props, selectedID, n.OnChangeID != "" || n.OnClickID != "", onSelect, async, th, opts, st)
}

func renderListCore(
	items []bar.CollectionItem,
	props map[string]any,
	selectedID string,
	hasCallback bool,
	onSelect func(id string),
	async listAsyncCallbacks,
	th Theme,
	opts RenderOptions,
	st renderState,
) {
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)
	variantStr, _ := PropString(props, "variant")
	variant := normalizeListVariant(variantStr)

	isLoading := propBool(props, "loading", false)
	isRefreshing := propBool(props, "refreshing", false)
	errMsg, _ := PropString(props, "error")
	errMsg = strings.TrimSpace(errMsg)
	retryLabel, _ := PropString(props, "retryLabel")
	loadingMore := propBool(props, "loadingMore", false)
	hasMore := propBool(props, "hasMore", false)
	loadMoreLabel, _ := PropString(props, "loadMoreLabel")
	endText, _ := PropString(props, "endText")

	if len(items) == 0 {
		if isLoading {
			skVar, _ := PropString(props, "skeletonVariant")
			if strings.TrimSpace(skVar) == "" {
				switch variant {
				case "feed":
					skVar = "feedRow"
				case "colorCard":
					skVar = "colorCard"
				case "table":
					skVar = "table"
				default:
					skVar = "list"
				}
			}
			skCount := float64(5)
			if sc, ok := PropFloat(props, "skeletonCount"); ok && sc >= 1 {
				skCount = float64(clampF(sc, 1, 12))
			}
			renderSkeleton(&bar.Node{
				Type: "Skeleton",
				Props: map[string]any{
					"variant": skVar,
					"count":   skCount,
				},
			}, th, opts, st)
			return
		}
		if errMsg != "" {
			renderAsyncErrorEmpty(errMsg, retryLabel, async.onRetry, th, opts, st)
			return
		}
		def := "暂无条目"
		if isEn {
			def = "No items"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	spec := densitySpecFor(props["density"])
	showDividers := propBool(props, "dividers", true)
	bordered := propBool(props, "bordered", false) || propBool(props, "card", false)
	defaultChevron := propBool(props, "chevron", variant == "icon" && hasCallback)
	thumbW, thumbH := listThumbnailGeometry(props, spec)
	imgBase := copyImageAuthProps(props)
	chevSVG := opts.lookupIcon("chevron-right")

	hasTopStrip := errMsg != "" || isLoading || isRefreshing
	hasFooter := loadingMore || (hasMore && async.onLoadMore != nil) || strings.TrimSpace(endText) != ""

	renderBody := func(applyOuterSize bool) {
		switch variant {
		case "colorCard":
			cardGap := resolveDetailGap(props, "gap", DetailItemGap)
			col := ui.Column().Role(ui.RoleList).Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Gap(cardGap),
			)
			if applyOuterSize {
				col = applySizeProps(col, props)
			}
			col.Children(func() {
				for idx, it := range items {
					it := it
					isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
					clickable := !it.Disabled && hasCallback
					cs := resolveColorCardStyle(it, idx, th, st)

					borderCol := cs.border
					borderW := float32(1)
					if isSelected {
						borderCol = baseTh.Accent
						borderW = 2
					}
					cardAttrs := []mygostyle.Attr{
						mygostyle.Width(mygostyle.Fill),
						mygostyle.MinWidth(0),
						mygostyle.Radius(DetailRadiusCard),
						mygostyle.Overflow(mygostyle.Clip),
						mygostyle.BorderWidth(borderW),
						mygostyle.BorderColor(borderCol),
					}
					if cs.hasGradient {
						cardAttrs = append(cardAttrs, ui.GradientFill(cs.gradient))
					} else {
						cardAttrs = append(cardAttrs, mygostyle.Background(cs.bg))
					}
					if it.Disabled {
						cardAttrs = append(cardAttrs, mygostyle.Opacity(0.48))
					} else if clickable {
						cardAttrs = append(cardAttrs,
							mygostyle.Cursor(mygostyle.CursorPointer),
							mygostyle.Hover(mygostyle.BorderColor(baseTh.Accent)),
						)
					}

					card := ui.Box().Key("list-card-" + it.ID).Style(cardAttrs...)
					res := card.Children(func() {
						renderCardWatermark(it, cs.wmColor, 54, opts)
						ui.Column().Style(
							mygostyle.Width(mygostyle.Fill),
							mygostyle.MinWidth(0),
							mygostyle.Padding(spec.PadY+2, spec.PadX+2),
							mygostyle.Gap(5),
						).Children(func() {
							ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
								if it.Dot != "" {
									dotCol := th.Resolve(it.Dot, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Success)
									ui.Box().Style(mygostyle.Width(7), mygostyle.Height(7), mygostyle.Radius(4), mygostyle.Background(dotCol), mygostyle.NoShrink(true))
								}
								if it.Icon != "" {
									icCol := cs.wmColor
									if it.IconColor != "" {
										icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, icCol)
									}
									renderControlIcon(card, it.Icon, opts, 15, icCol, clickable)
								}
								ui.Text(it.Title).Style(
									mygostyle.Grow(1),
									mygostyle.Shrink(1),
									mygostyle.MinWidth(0),
									mygostyle.FontSize(spec.TitleSize+0.5),
									mygostyle.FontWeight(650),
									mygostyle.TextColor(cs.fg),
									mygostyle.SingleLine(true),
									mygostyle.Ellipsis("…"),
								)
								if it.Badge != "" {
									bfg, bbg := baseTh.toneColors(firstNonEmpty(it.BadgeTone, "accent"))
									if cs.vivid {
										bfg = mygostyle.Hex("#FFFFFF")
										bbg = mygostyle.RGBA(255, 255, 255, 0.22)
									}
									ui.Row().Style(
										mygostyle.Padding(2, 7),
										mygostyle.Radius(DetailRadiusPill),
										mygostyle.Background(bbg),
										mygostyle.NoShrink(true),
									).Children(func() {
										ui.Text(it.Badge).Style(mygostyle.FontSize(10.5), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
									})
								}
								trailingText := firstNonEmpty(it.Value, it.Trailing)
								if trailingText != "" {
									valCol := cs.fg
									if it.TrailingCol != "" && !cs.vivid {
										valCol = th.Resolve(it.TrailingCol, colortheme.RoleText, st.pal, st.rawColor, valCol)
									}
									ui.Row().Style(mygostyle.Align(mygostyle.End), mygostyle.Gap(3), mygostyle.NoShrink(true)).Children(func() {
										vAttrs := []mygostyle.Attr{
											mygostyle.FontSize(15),
											mygostyle.FontWeight(700),
											mygostyle.FontFeatures("tnum"),
											mygostyle.TextColor(valCol),
											mygostyle.NoWrap(true),
										}
										if it.Mono {
											vAttrs = append(vAttrs, mygostyle.Font("monospace"))
										}
										ui.Text(trailingText).Style(vAttrs...)
										if it.Unit != "" {
											ui.Text(it.Unit).Style(mygostyle.FontSize(DetailFontLabel), mygostyle.TextColor(cs.subFg), mygostyle.NoWrap(true))
										}
									})
								}
							})
							sub := firstNonEmpty(it.Subtitle, it.Caption)
							if sub != "" {
								ui.Text(sub).Style(
									mygostyle.FontSize(spec.SubSize),
									mygostyle.TextColor(cs.subFg),
									mygostyle.Wrap(true),
									mygostyle.MaxLines(2),
									mygostyle.Ellipsis("…"),
								)
							}
							if it.Description != "" && it.Description != sub {
								ui.Text(it.Description).Style(
									mygostyle.FontSize(DetailFontLabel),
									mygostyle.TextColor(cs.faintFg),
									mygostyle.Wrap(true),
									mygostyle.MaxLines(2),
									mygostyle.Ellipsis("…"),
								)
							}
							if len(it.Tags) > 0 {
								renderTagPills(it.Tags, 4, cs.vivid, baseTh, st)
							}
							if foot := firstNonEmpty(it.Footer, it.Meta); foot != "" {
								ui.Text(foot).Style(
									mygostyle.FontSize(DetailFontLabel),
									mygostyle.FontFeatures("tnum"),
									mygostyle.TextColor(cs.faintFg),
									mygostyle.SingleLine(true),
									mygostyle.Ellipsis("…"),
								)
							}
						})
					})
					if clickable {
						id := it.ID
						res.OnClick(func() {
							if onSelect != nil {
								onSelect(id)
							}
						})
					}
				}
			})
			return

		case "feed":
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
			col := ui.Column().Role(ui.RoleList).Style(containerAttrs...)
			if applyOuterSize {
				col = applySizeProps(col, props)
			}
			col.Children(func() {
				for idx, it := range items {
					it := it
					isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
					clickable := !it.Disabled && hasCallback
					rowRadius := DetailRadiusControl
					if bordered {
						rowRadius = 0
					}
					rowAttrs := []mygostyle.Attr{
						mygostyle.Width(mygostyle.Fill),
						mygostyle.MinWidth(0),
						mygostyle.Align(mygostyle.Start),
						mygostyle.Gap(12),
						mygostyle.Padding(spec.PadY+2, spec.PadX),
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
					row := ui.Row().Key("list-feed-" + it.ID).Style(rowAttrs...)
					res := row.Children(func() {
						if isSelected {
							ui.Box().Style(
								mygostyle.Position(mygostyle.Absolute),
								mygostyle.Left(0),
								mygostyle.Top(8),
								mygostyle.Bottom(8),
								mygostyle.Width(3),
								mygostyle.Radius(2),
								mygostyle.Background(baseTh.Accent),
							)
						}
						ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
							// Author / Timestamp / Pinned / Unread / Badge meta header
							ts := firstNonEmpty(it.Timestamp, it.Meta)
							if it.Unread || it.Avatar != "" || it.Author != "" || ts != "" || it.Pinned || it.Badge != "" {
								ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6), mygostyle.Wrap(true)).Children(func() {
									if it.Unread {
										ui.Box().Style(mygostyle.Width(6), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Background(baseTh.Accent), mygostyle.NoShrink(true))
									}
									if it.Avatar != "" || it.Author != "" {
										avProps := copyImageAuthProps(props)
										if it.Avatar != "" {
											avProps["src"] = it.Avatar
										}
										if it.Author != "" {
											avProps["name"] = it.Author
										}
										avProps["size"] = float32(20)
										avProps["key"] = "feed-av:" + it.ID
										renderAvatar(&bar.Node{Type: "Avatar", Props: avProps}, th, opts, st)
									}
									if it.Author != "" {
										ui.Text(it.Author).Style(
											mygostyle.FontSize(DetailFontCaption),
											mygostyle.FontWeight(550),
											mygostyle.TextColor(st.pal.TextMuted),
											mygostyle.SingleLine(true),
											mygostyle.Ellipsis("…"),
										)
									}
									if ts != "" {
										ui.Text(ts).Style(
											mygostyle.FontSize(DetailFontLabel),
											mygostyle.FontFeatures("tnum"),
											mygostyle.TextColor(baseTh.TextFaint),
											mygostyle.NoWrap(true),
										)
									}
									if it.Pinned {
										pfg, pbg := baseTh.toneColors("warning")
										pinLbl := "置顶"
										if isEn {
											pinLbl = "Pinned"
										}
										ui.Row().Style(
											mygostyle.Padding(1, 6),
											mygostyle.Radius(DetailRadiusPill),
											mygostyle.Background(pbg),
											mygostyle.Align(mygostyle.Center),
											mygostyle.Gap(3),
											mygostyle.NoShrink(true),
										).Children(func() {
											if ic := opts.lookupIcon("pin"); ic != nil {
												ui.Icon(ic).Style(mygostyle.FontSize(10), mygostyle.TextColor(pfg))
											}
											ui.Text(pinLbl).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(pfg), mygostyle.NoWrap(true))
										})
									}
									if it.Badge != "" {
										bfg, bbg := baseTh.toneColors(firstNonEmpty(it.BadgeTone, "accent"))
										ui.Row().Style(
											mygostyle.Padding(1, 7),
											mygostyle.Radius(DetailRadiusPill),
											mygostyle.Background(bbg),
											mygostyle.NoShrink(true),
										).Children(func() {
											ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
										})
									}
								})
							}
							// 2-line wrapped title
							titleCol := st.pal.Text
							if isSelected {
								titleCol = baseTh.Accent
							}
							ui.Text(it.Title).Style(
								mygostyle.FontSize(spec.TitleSize+0.5),
								mygostyle.FontWeight(600),
								mygostyle.LineHeight(1.35),
								mygostyle.TextColor(titleCol),
								mygostyle.Wrap(true),
								mygostyle.MaxLines(2),
								mygostyle.Ellipsis("…"),
							)
							// 2-line wrapped excerpt
							excerpt := firstNonEmpty(it.Description, it.Subtitle, it.Caption)
							if excerpt != "" {
								ui.Text(excerpt).Style(
									mygostyle.FontSize(DetailFontCaption),
									mygostyle.LineHeight(1.45),
									mygostyle.TextColor(st.pal.TextMuted),
									mygostyle.Wrap(true),
									mygostyle.MaxLines(2),
									mygostyle.Ellipsis("…"),
								)
							}
							// Tags (up to 4 pills)
							if len(it.Tags) > 0 {
								renderTagPills(it.Tags, 4, false, baseTh, st)
							}
							// Compact Stats row
							if len(it.Stats) > 0 {
								ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(12), mygostyle.Wrap(true)).Children(func() {
									for _, sItem := range it.Stats {
										sCol := st.pal.TextMuted
										if sItem.Tone != "" {
											sCol, _ = baseTh.toneColors(sItem.Tone)
										}
										ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(4), mygostyle.NoShrink(true)).Children(func() {
											if sItem.Icon != "" {
												if ic := opts.lookupIcon(sItem.Icon); ic != nil {
													ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(sCol))
												}
											}
											if sItem.Value != "" {
												ui.Text(sItem.Value).Style(
													mygostyle.FontSize(DetailFontLabel),
													mygostyle.FontWeight(550),
													mygostyle.FontFeatures("tnum"),
													mygostyle.TextColor(sCol),
													mygostyle.NoWrap(true),
												)
											}
											if sItem.Label != "" {
												ui.Text(sItem.Label).Style(
													mygostyle.FontSize(10.5),
													mygostyle.TextColor(baseTh.TextFaint),
													mygostyle.NoWrap(true),
												)
											}
										})
									}
								})
							} else if foot := firstNonEmpty(it.Footer, it.Trailing, it.Value); foot != "" {
								ui.Text(foot).Style(
									mygostyle.FontSize(DetailFontLabel),
									mygostyle.FontFeatures("tnum"),
									mygostyle.TextColor(baseTh.TextFaint),
									mygostyle.NoWrap(true),
								)
							}
						})
						// Optional right-side thumbnail
						if imgSrc := firstNonEmpty(it.Thumb, it.Src); imgSrc != "" {
							fThumbW, fThumbH := feedThumbnailGeometry(thumbH)
							imgProps := make(map[string]any, len(imgBase)+8)
							for k, v := range imgBase {
								imgProps[k] = v
							}
							imgProps["key"] = "feed-thumb:" + it.ID
							imgProps["src"] = imgSrc
							imgProps["width"] = fThumbW
							imgProps["height"] = fThumbH
							imgProps["fit"] = "cover"
							imgProps["radius"] = DetailRadiusControl
							imgProps["borderWidth"] = float32(1)
							imgProps["borderColor"] = "border"
							imgProps["placeholderStatus"] = true
							imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
							ui.Box().Style(mygostyle.Width(fThumbW), mygostyle.Height(fThumbH), mygostyle.NoShrink(true)).Children(func() {
								renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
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
			return

		case "table":
			cols := parseListTableColumns(props["columns"], items, isEn)
			containerAttrs := []mygostyle.Attr{
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Background(baseTh.SurfaceCard),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(st.pal.Border),
				mygostyle.Radius(DetailRadiusCard),
				mygostyle.Overflow(mygostyle.Clip),
			}
			col := ui.Column().Role(ui.RoleList).Style(containerAttrs...)
			if applyOuterSize {
				col = applySizeProps(col, props)
			}
			colAlign := func(al string) mygostyle.Alignment {
				switch al {
				case "right", "end":
					return mygostyle.End
				case "center":
					return mygostyle.Center
				default:
					return mygostyle.Start
				}
			}
			cellWrapAttrs := func(c listTableColumn) []mygostyle.Attr {
				al := colAlign(c.Align)
				attrs := []mygostyle.Attr{
					mygostyle.MinWidth(0),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(al),
					mygostyle.Gap(6),
				}
				if c.Width > 0 {
					attrs = append(attrs, mygostyle.Width(c.Width), mygostyle.NoShrink(true))
				} else {
					attrs = append(attrs, mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0))
				}
				return attrs
			}
			col.Children(func() {
				// Header row
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Padding(7, spec.PadX),
					mygostyle.Gap(DetailItemGap),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Background(baseTh.SurfaceSubtle),
					mygostyle.BorderWidth(0, 0, 1, 0),
					mygostyle.BorderColor(st.pal.Border),
				).Children(func() {
					for _, c := range cols {
						al := colAlign(c.Align)
						ui.Row().Style(cellWrapAttrs(c)...).Children(func() {
							ui.Text(c.Label).Style(
								mygostyle.FontSize(DetailFontLabel),
								mygostyle.FontWeight(600),
								mygostyle.TextColor(st.pal.TextMuted),
								mygostyle.TextAlign(al),
								mygostyle.SingleLine(true),
								mygostyle.Ellipsis("…"),
							)
						})
					}
				})
				// Data rows
				for idx, it := range items {
					it := it
					isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
					clickable := !it.Disabled && hasCallback
					rowAttrs := []mygostyle.Attr{
						mygostyle.Width(mygostyle.Fill),
						mygostyle.MinWidth(0),
						mygostyle.MinHeight(max(34, spec.MinHeight-8)),
						mygostyle.Padding(spec.PadY-2, spec.PadX),
						mygostyle.Gap(DetailItemGap),
						mygostyle.Align(mygostyle.Center),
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
					row := ui.Row().Key("list-table-" + it.ID).Style(rowAttrs...)
					res := row.Children(func() {
						if isSelected {
							ui.Box().Style(
								mygostyle.Position(mygostyle.Absolute),
								mygostyle.Left(0),
								mygostyle.Top(4),
								mygostyle.Bottom(4),
								mygostyle.Width(3),
								mygostyle.Radius(2),
								mygostyle.Background(baseTh.Accent),
							)
						}
						for colIdx, c := range cols {
							al := colAlign(c.Align)
							val := collectionItemCellValue(it, c.Key)
							kLower := strings.ToLower(strings.TrimSpace(c.Key))
							ui.Row().Style(cellWrapAttrs(c)...).Children(func() {
								if colIdx == 0 && it.Dot != "" {
									dotCol := th.Resolve(it.Dot, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Success)
									ui.Box().Style(mygostyle.Width(6), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Background(dotCol), mygostyle.NoShrink(true))
								}
								if colIdx == 0 && it.Icon != "" {
									icCol := st.pal.TextMuted
									if it.IconColor != "" {
										icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
									}
									renderControlIcon(row, it.Icon, opts, 13, icCol, clickable)
								}
								if (kLower == "badge" || kLower == "status") && val != "" && (it.Cells == nil || it.Cells[c.Key] == "" || val == it.Badge) {
									bfg, bbg := baseTh.toneColors(firstNonEmpty(it.BadgeTone, "accent"))
									ui.Row().Style(
										mygostyle.Padding(2, 7),
										mygostyle.Radius(DetailRadiusPill),
										mygostyle.Background(bbg),
									).Children(func() {
										ui.Text(val).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
									})
									return
								}
								txtCol := st.pal.Text
								weight := mygostyle.Weight(450)
								if colIdx == 0 {
									weight = 550
									if isSelected {
										txtCol = baseTh.Accent
									}
								} else if kLower == "subtitle" || kLower == "meta" || kLower == "timestamp" {
									txtCol = st.pal.TextMuted
								} else if (kLower == "value" || kLower == "trailing") && it.TrailingCol != "" {
									txtCol = th.Resolve(it.TrailingCol, colortheme.RoleText, st.pal, st.rawColor, txtCol)
									weight = 600
								}
								tAttrs := []mygostyle.Attr{
									mygostyle.FontSize(DetailFontControl),
									mygostyle.FontWeight(weight),
									mygostyle.FontFeatures("tnum"),
									mygostyle.TextColor(txtCol),
									mygostyle.TextAlign(al),
									mygostyle.SingleLine(true),
									mygostyle.Ellipsis("…"),
								}
								if it.Mono && (kLower == "value" || kLower == "trailing") {
									tAttrs = append(tAttrs, mygostyle.Font("monospace"))
								}
								ui.Text(val).Style(tAttrs...)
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
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(st.pal.Border))
					}
				}
			})
			return
		}

		// Standard ("default") and Icon ("icon") list variants.
		isIconList := variant == "icon"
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

		col := ui.Column().Role(ui.RoleList).Style(containerAttrs...)
		if applyOuterSize {
			col = applySizeProps(col, props)
		}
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
					renderLeadingIconBox := func(iconName string) {
						toneKey := firstNonEmpty(it.IconColor, it.Tone)
						icFg, icBg := baseTh.toneColors(toneKey)
						if toneKey != "" {
							if _, _, ok := baseTh.lookupTone(toneKey); !ok {
								icFg = th.Resolve(toneKey, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
								icBg = icFg.Alpha(0.15)
							}
						}
						boxSide := spec.IconBox
						icSz := spec.IconSize
						if isIconList {
							boxSide += 4
							icSz += 1
						}
						if it.IconPlain {
							if toneKey == "" {
								icFg = st.pal.TextMuted
							}
							ui.Box().Style(mygostyle.Width(boxSide), mygostyle.Height(boxSide), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.NoShrink(true)).Children(func() {
								renderControlIcon(row, iconName, opts, icSz+1, icFg, clickable)
							})
						} else {
							if it.IconBg != "" {
								icBg = th.Resolve(it.IconBg, colortheme.RoleSurface, st.pal, st.rawColor, icBg)
							}
							bAttrs := []mygostyle.Attr{
								mygostyle.Width(boxSide), mygostyle.Height(boxSide),
								mygostyle.Radius(DetailRadiusControl),
								mygostyle.Background(icBg),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.NoShrink(true),
							}
							if isIconList {
								bAttrs = append(bAttrs, mygostyle.BorderWidth(1), mygostyle.BorderColor(icFg.Alpha(0.20)))
							}
							ui.Box().Style(bAttrs...).Children(func() {
								renderControlIcon(row, iconName, opts, icSz, icFg, clickable)
							})
						}
					}

					if isIconList && it.Icon != "" {
						renderLeadingIconBox(it.Icon)
					} else if it.Thumb != "" {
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
						renderLeadingIconBox(it.Icon)
					} else if isIconList {
						renderLeadingIconBox("layers")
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

	if !hasTopStrip && !hasFooter {
		renderBody(true)
		return
	}

	outer := applySizeProps(ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(DetailItemGap),
	), props)
	outer.Children(func() {
		if errMsg != "" {
			renderAsyncStaleErrorBanner(errMsg, retryLabel, async.onRetry, baseTh, opts, st)
		} else if isLoading || isRefreshing {
			renderAsyncRefreshingStrip("", baseTh, opts, st)
		}
		renderBody(false)
		if hasFooter {
			renderAsyncLoadMoreFooter(loadingMore, hasMore, loadMoreLabel, endText, async.onLoadMore, th, opts, st)
		}
	})
}

func collectionViewDefaultLabel(view string, isEn bool) string {
	switch view {
	case "grid":
		if isEn {
			return "Grid"
		}
		return "网格"
	case "list":
		if isEn {
			return "List"
		}
		return "列表"
	case "cards":
		if isEn {
			return "Cards"
		}
		return "卡片"
	case "icons":
		if isEn {
			return "Icons"
		}
		return "图标"
	case "table":
		if isEn {
			return "Table"
		}
		return "表格"
	case "feed":
		if isEn {
			return "Feed"
		}
		return "动态"
	default:
		return view
	}
}

func renderCardGridItems(
	items []bar.CollectionItem,
	props map[string]any,
	selectedID string,
	hasCallback bool,
	onSelect func(id string),
	availW float32,
	th Theme,
	opts RenderOptions,
	st renderState,
) {
	baseTh := st.themeFor(th)
	gap := resolveDetailGap(props, "gap", DetailGroupGap)
	radius := DetailRadiusCard
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	variant := "card"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "card", "subtle", "outlined":
			variant = strings.ToLower(strings.TrimSpace(v))
		case "colorcard", "colorcards", "pastel", "cards":
			variant = "colorCard"
		}
	}
	imgBase := copyImageAuthProps(props)
	cols := resolveCardColumns(props, availW, gap)

	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
		for start := 0; start < len(items); start += cols {
			end := min(len(items), start+cols)
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
				for i := start; i < end; i++ {
					it := items[i]
					isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
					clickable := !it.Disabled && hasCallback
					isColorCard := variant == "colorCard" || it.Preset != "" || it.Background != "" || it.WatermarkIcon != "" || it.WatermarkSvg != ""

					var cs colorCardStyle
					bg := baseTh.SurfaceCard
					borderW := float32(1)
					borderCol := st.pal.Border
					fg := st.pal.Text
					subFg := st.pal.TextMuted
					faintFg := baseTh.TextFaint

					if isColorCard {
						cs = resolveColorCardStyle(it, i, th, st)
						bg = cs.bg
						borderCol = cs.border
						fg = cs.fg
						subFg = cs.subFg
						faintFg = cs.faintFg
					} else {
						switch variant {
						case "subtle":
							bg = baseTh.SurfaceSubtle
							borderW = 0
						case "outlined":
							bg = mygostyle.Transparent
						}
					}
					if isSelected {
						if !isColorCard {
							bg = baseTh.AccentSurface
						}
						borderW = 2
						borderCol = baseTh.Accent
					}

					cAttrs := []mygostyle.Attr{
						mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
						mygostyle.Radius(radius),
						mygostyle.Overflow(mygostyle.Clip),
					}
					if isColorCard && cs.hasGradient {
						cAttrs = append(cAttrs, ui.GradientFill(cs.gradient))
					} else {
						cAttrs = append(cAttrs, mygostyle.Background(bg))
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

					cardEl := ui.Box().Key("card-grid-" + it.ID).Style(cAttrs...)
					res := cardEl.Children(func() {
						if isColorCard {
							renderCardWatermark(it, cs.wmColor, 54, opts)
						}
						ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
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
										icCol := subFg
										if isColorCard && !cs.vivid {
											icCol = cs.wmColor
										}
										if it.IconColor != "" {
											icCol = th.Resolve(it.IconColor, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
										} else if it.Tone != "" && !isColorCard {
											icCol = th.Resolve(it.Tone, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
										}
										renderControlIcon(ui.Element{}, it.Icon, opts, 14, icCol, false)
									}
									ui.Text(it.Title).Style(
										mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
										mygostyle.FontSize(DetailFontControl),
										mygostyle.FontWeight(600),
										mygostyle.TextColor(fg),
										mygostyle.SingleLine(true),
										mygostyle.Ellipsis("…"),
									)
									if it.Badge != "" {
										bfg, bbg := baseTh.toneColors(firstNonEmpty(it.BadgeTone, "accent"))
										if isColorCard && cs.vivid {
											bfg = mygostyle.Hex("#FFFFFF")
											bbg = mygostyle.RGBA(255, 255, 255, 0.22)
										}
										ui.Row().Style(mygostyle.Padding(2, 7), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(bbg), mygostyle.NoShrink(true)).Children(func() {
											ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
										})
									}
								})

								// Optional KPI value row
								if it.Value != "" {
									valCol := fg
									if it.Tone != "" && !(isColorCard && cs.vivid) {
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
											ui.Text(it.Unit).Style(mygostyle.FontSize(DetailFontCaption), mygostyle.TextColor(subFg), mygostyle.Padding(0, 0, 2, 0))
										}
										if it.Delta != "" {
											dfg, dbg := baseTh.toneColors(firstNonEmpty(it.DeltaTone, "accent"))
											if isColorCard && cs.vivid {
												dfg = mygostyle.Hex("#FFFFFF")
												dbg = mygostyle.RGBA(255, 255, 255, 0.22)
											}
											ui.Row().Style(mygostyle.Padding(2, 6), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(dbg)).Children(func() {
												ui.Text(it.Delta).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(dfg), mygostyle.NoWrap(true))
											})
										}
									})
								}

								if it.Subtitle != "" {
									ui.Text(it.Subtitle).Style(
										mygostyle.FontSize(DetailFontCaption),
										mygostyle.TextColor(subFg),
										mygostyle.Wrap(true),
									)
								}
								if it.Description != "" && it.Description != it.Subtitle {
									ui.Text(it.Description).Style(
										mygostyle.FontSize(DetailFontCaption),
										mygostyle.TextColor(subFg),
										mygostyle.Wrap(true),
									)
								}
								if len(it.Tags) > 0 {
									renderTagPills(it.Tags, 4, isColorCard && cs.vivid, baseTh, st)
								}
								if foot := firstNonEmpty(it.Footer, it.Meta); foot != "" {
									ui.Text(foot).Style(
										mygostyle.FontSize(DetailFontLabel),
										mygostyle.FontFeatures("tnum"),
										mygostyle.TextColor(faintFg),
										mygostyle.SingleLine(true),
										mygostyle.Ellipsis("…"),
									)
								}
							})
						})
					})
					if clickable {
						id := it.ID
						res.OnClick(func() {
							if onSelect != nil {
								onSelect(id)
							}
						})
					}
				}
				for pad := end - start; pad < cols; pad++ {
					ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
				}
			})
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
	for i := range views {
		if props["views"] == nil || views[i].Label == "" || strings.EqualFold(views[i].Label, views[i].Value) {
			views[i].Label = collectionViewDefaultLabel(views[i].Value, isEn)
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
	controlledViewStr = strings.TrimSpace(controlledViewStr)
	if controlledViewStr == "" {
		hasControlledView = false
	} else if norm, ok := bar.NormalizeCollectionView(controlledViewStr); ok {
		controlledViewStr = norm
	} else {
		controlledViewStr = strings.ToLower(controlledViewStr)
	}

	defaultView := views[0].Value
	if dv, ok := PropString(props, "defaultView"); ok && strings.TrimSpace(dv) != "" {
		normDV, _ := bar.NormalizeCollectionView(dv)
		for _, v := range views {
			if v.Value == normDV {
				defaultView = normDV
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
		v := viewSig.Get()
		if norm, ok := bar.NormalizeCollectionView(v); ok {
			return norm
		}
		return v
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
		} else if n.OnClickID != "" {
			opts.fireActionArg(n.OnClickID, id)
		}
	}

	items, _ := bar.ParseCollectionItems(props["items"])
	hasCustomChildren := props["items"] == nil && len(n.Children) >= 2
	title, _ := PropString(props, "title")
	subtitle, _ := PropString(props, "subtitle")
	showCount := propBool(props, "showCount", props["items"] != nil)
	isLoading := propBool(props, "loading", false)
	isRefreshing := propBool(props, "refreshing", false)
	loadingMore := propBool(props, "loadingMore", false)
	hasMore := propBool(props, "hasMore", false)
	errMsg, _ := PropString(props, "error")
	errMsg = strings.TrimSpace(errMsg)
	retryLabel, _ := PropString(props, "retryLabel")
	loadMoreLabel, _ := PropString(props, "loadMoreLabel")
	endText, _ := PropString(props, "endText")

	var onRetry func()
	if n.OnRetryID != "" {
		onRetry = func() { opts.fireAction(n.OnRetryID) }
	}
	var onLoadMore func()
	if n.OnLoadMoreID != "" {
		onLoadMore = func() { opts.fireAction(n.OnLoadMoreID) }
	}

	// Prepare shared lightbox state for grid view if items have images.
	gridCfg, _ := props["grid"].(map[string]any)
	listCfg, _ := props["list"].(map[string]any)
	cardsCfg, _ := props["cards"].(map[string]any)
	iconsCfg, _ := props["icons"].(map[string]any)
	tableCfg, _ := props["table"].(map[string]any)
	feedCfg, _ := props["feed"].(map[string]any)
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

	mergeList := func(mode string) map[string]any {
		merged := map[string]any{
			"density":  "standard",
			"dividers": true,
		}
		for k, v := range imgBase {
			merged[k] = v
		}
		for k, v := range listCfg {
			merged[k] = v
		}
		switch mode {
		case "icons":
			for k, v := range iconsCfg {
				merged[k] = v
			}
			merged["variant"] = "icon"
		case "table":
			if props["columns"] != nil {
				merged["columns"] = props["columns"]
			}
			for k, v := range tableCfg {
				merged[k] = v
			}
			merged["variant"] = "table"
		case "feed":
			for k, v := range feedCfg {
				merged[k] = v
			}
			merged["variant"] = "feed"
		default:
			merged["variant"] = "default"
		}
		return merged
	}
	mergeCards := func() map[string]any {
		mergedCards := make(map[string]any, len(imgBase)+len(gridCfg)+len(cardsCfg)+2)
		for k, v := range imgBase {
			mergedCards[k] = v
		}
		for k, v := range gridCfg {
			mergedCards[k] = v
		}
		for k, v := range cardsCfg {
			mergedCards[k] = v
		}
		mergedCards["variant"] = "colorCard"
		return mergedCards
	}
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

			if len(items) == 0 {
				if isLoading {
					skVariant, _ := PropString(props, "skeletonVariant")
					if strings.TrimSpace(skVariant) == "" {
						switch mode {
						case "list", "icons":
							skVariant = "list"
						case "cards":
							skVariant = "colorCard"
						case "table":
							skVariant = "table"
						case "feed":
							skVariant = "feedRow"
						default:
							skVariant = "grid"
						}
					}
					skCount := float64(6)
					if sc, ok := PropFloat(props, "skeletonCount"); ok && sc >= 1 {
						skCount = float64(clampF(sc, 1, 12))
					}
					skProps := map[string]any{"variant": skVariant, "count": skCount}
					var geometryProps map[string]any
					switch mode {
					case "grid":
						if strings.EqualFold(skVariant, "grid") {
							geometryProps = gridCfg
							if geometryProps == nil {
								geometryProps = map[string]any{}
							}
						}
					case "cards":
						if strings.EqualFold(skVariant, "colorCard") {
							geometryProps = mergeCards()
						}
					case "list", "icons", "feed":
						if strings.EqualFold(skVariant, "list") || strings.EqualFold(skVariant, "feedRow") {
							geometryProps = mergeList(mode)
						}
					}
					renderSkeleton(&bar.Node{Type: "Skeleton", Props: skProps}, th, opts, st, geometryProps)
					return
				}
				if errMsg != "" {
					renderAsyncErrorEmpty(errMsg, retryLabel, onRetry, th, opts, st)
					return
				}
				def := "暂无内容"
				if isEn {
					def = "Nothing here"
				}
				renderInlineEmpty(props, def, th, opts, st)
				return
			}

			hasTop := errMsg != "" || isLoading || isRefreshing
			hasBottom := loadingMore || (hasMore && onLoadMore != nil) || strings.TrimSpace(endText) != ""

			renderActiveMode := func() {
				switch mode {
				case "list", "icons", "table", "feed":
					merged := mergeList(mode)
					// Async chrome is handled once at CollectionView level.
					delete(merged, "loading")
					delete(merged, "refreshing")
					delete(merged, "error")
					delete(merged, "loadingMore")
					delete(merged, "hasMore")
					delete(merged, "endText")
					renderListCore(items, merged, selID, true, setSelection, listAsyncCallbacks{}, th, opts, st)
					return

				case "cards":
					availW := measured.Get().Width
					if availW <= 0 {
						availW = resolveContainerWidth(opts)
					}
					mergedCards := mergeCards()
					if colsVal, ok := PropFloat(mergedCards, "columns"); ok && colsVal == 1 {
						renderListCore(items, mergedCards, selID, true, setSelection, listAsyncCallbacks{}, th, opts, st)
						return
					}
					renderCardGridItems(items, mergedCards, selID, true, setSelection, availW, th, opts, st)
					return
				}

				// Grid mode: responsive image/media card grid sharing selection + optional lightbox.
				fitMode := "cover"
				if f, ok := PropString(gridCfg, "fit"); ok && (f == "cover" || f == "contain" || f == "fill") {
					fitMode = f
				}
				openLBOnClick := propBool(gridCfg, "lightbox", n.OnChangeID == "")
				cardStyle := propBool(gridCfg, "card", true)

				availW := measured.Get().Width
				if availW <= 0 {
					availW = resolveContainerWidth(opts)
				}
				geometry := resolveCollectionGridGeometry(gridCfg, availW)
				cols, gridGap, radius, imgH, showCaption := geometry.cols, geometry.gap, geometry.radius, geometry.imgH, geometry.showCaption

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
			}

			if !hasTop && !hasBottom {
				renderActiveMode()
				return
			}
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(DetailItemGap)).Children(func() {
				if errMsg != "" {
					renderAsyncStaleErrorBanner(errMsg, retryLabel, onRetry, baseTh, opts, st)
				} else if isLoading || isRefreshing {
					renderAsyncRefreshingStrip("", baseTh, opts, st)
				}
				renderActiveMode()
				if hasBottom {
					renderAsyncLoadMoreFooter(loadingMore, hasMore, loadMoreLabel, endText, onLoadMore, th, opts, st)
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
		// between views preserves scroll position and supports infinite reach-end.
		if internalScroll {
			sv := ui.ScrollView().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Grow(1),
				mygostyle.Shrink(1),
				mygostyle.MinHeight(0),
				mygostyle.MinWidth(0),
			)
			var scrollSS *ui.ScrollState
			if opts.ScrollState != nil {
				scrollSS = opts.ScrollState(opts.pageScrollKey("collection:" + key))
			}
			wantReachEnd := n.OnReachEndID != "" || (propBool(props, "infinite", false) && n.OnLoadMoreID != "" && hasMore && !loadingMore)
			if scrollSS == nil && wantReachEnd {
				scrollSS = ui.NewScrollState()
			}
			if scrollSS != nil {
				sv = sv.TrackScroll(scrollSS)
			}
			if wantReachEnd && scrollSS != nil {
				threshold := float32(120)
				if t, ok := PropFloat(props, "reachEndThreshold"); ok && t >= 0 {
					threshold = clampF(t, 0, 600)
				} else if t, ok := PropFloat(props, "endReachedThreshold"); ok && t >= 0 {
					threshold = clampF(t, 0, 600)
				}
				ss := scrollSS
				reachID := n.OnReachEndID
				loadMoreID := n.OnLoadMoreID
				initial := true
				ui.Watch(func() float32 {
					maxY := ss.MaxY()
					if maxY > 0 && ss.Y() >= maxY-threshold {
						return maxY
					}
					return 0
				}, func(end, prev float32) {
					if !initial && end > prev {
						if reachID != "" {
							opts.fireAction(reachID)
						} else if loadMoreID != "" {
							opts.fireAction(loadMoreID)
						}
					}
					initial = false
				})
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
	baseTh := st.themeFor(th)
	items, _ := bar.ParseCollectionItems(props["items"])
	hasChildren := props["items"] == nil && len(n.Children) > 0

	isLoading := propBool(props, "loading", false)
	isRefreshing := propBool(props, "refreshing", false)
	loadingMore := propBool(props, "loadingMore", false)
	hasMore := propBool(props, "hasMore", false)
	errMsg, _ := PropString(props, "error")
	errMsg = strings.TrimSpace(errMsg)
	retryLabel, _ := PropString(props, "retryLabel")
	loadMoreLabel, _ := PropString(props, "loadMoreLabel")
	endText, _ := PropString(props, "endText")

	var onRetry func()
	if n.OnRetryID != "" {
		onRetry = func() { opts.fireAction(n.OnRetryID) }
	}
	var onLoadMore func()
	if n.OnLoadMoreID != "" {
		onLoadMore = func() { opts.fireAction(n.OnLoadMoreID) }
	}

	if !hasChildren && len(items) == 0 {
		if isLoading {
			skVar, _ := PropString(props, "skeletonVariant")
			if strings.TrimSpace(skVar) == "" {
				vStr, _ := PropString(props, "variant")
				switch strings.ToLower(strings.TrimSpace(vStr)) {
				case "colorcard", "colorcards", "pastel", "cards":
					skVar = "colorCard"
				default:
					skVar = "card"
				}
			}
			skProps := map[string]any{
				"variant": skVar,
				"count":   float64(6),
			}
			if sc, ok := PropFloat(props, "skeletonCount"); ok && sc >= 1 {
				skProps["count"] = float64(clampF(sc, 1, 12))
			}
			if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
				skProps["columns"] = float64(c)
			}
			renderSkeleton(&bar.Node{Type: "Skeleton", Props: skProps}, th, opts, st)
			return
		}
		if errMsg != "" {
			renderAsyncErrorEmpty(errMsg, retryLabel, onRetry, th, opts, st)
			return
		}
		def := "暂无卡片"
		if isEnglishLang(opts.Lang) {
			def = "No cards"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	gap := resolveDetailGap(props, "gap", DetailGroupGap)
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
	selectedID, _ := PropString(props, "selected")
	fallbackW := resolveContainerWidth(opts)
	hasSelect := n.OnChangeID != "" || n.OnClickID != ""
	onSelect := func(id string) {
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, id)
		} else if n.OnClickID != "" {
			opts.fireActionArg(n.OnClickID, id)
		}
	}

	hasTop := errMsg != "" || isLoading || isRefreshing
	hasBottom := loadingMore || (hasMore && onLoadMore != nil) || strings.TrimSpace(endText) != ""

	outer := applySizeProps(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(DetailItemGap)), props)
	measured := outer.Size()
	outer.Children(func() {
		if hasTop {
			if errMsg != "" {
				renderAsyncStaleErrorBanner(errMsg, retryLabel, onRetry, baseTh, opts, st)
			} else if isLoading || isRefreshing {
				renderAsyncRefreshingStrip("", baseTh, opts, st)
			}
		}
		ui.Dynamic(func() {
			availW := measured.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			if hasChildren {
				cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gap)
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
			renderCardGridItems(items, props, selectedID, hasSelect, onSelect, availW, th, opts, st)
		})
		if hasBottom {
			renderAsyncLoadMoreFooter(loadingMore, hasMore, loadMoreLabel, endText, onLoadMore, th, opts, st)
		}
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

func renderSkeleton(n *bar.Node, th Theme, opts RenderOptions, st renderState, target ...map[string]any) {
	var matched map[string]any
	if len(target) > 0 {
		matched = target[0]
	}
	props := n.Props
	baseTh := st.themeFor(th)
	variant := "lines"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "lines", "card", "list", "grid", "hero", "article", "reply", "comment", "feedrow",
			"post", "feedcard", "thread", "detail", "split", "table", "colorcard", "cardrail", "gallery":
			variant = strings.ToLower(strings.TrimSpace(v))
		}
	}
	hasExplicitCount := false
	count := 3
	if c, ok := PropFloat(props, "count"); ok && c >= 1 {
		count = int(clampF(c, 1, 12))
		hasExplicitCount = true
	} else if r, ok := PropFloat(props, "rows"); ok && r >= 1 {
		count = int(clampF(r, 1, 12))
		hasExplicitCount = true
	}
	if !hasExplicitCount {
		switch variant {
		case "table":
			count = 5
		case "colorcard", "cardrail":
			count = 4
		case "gallery":
			count = 6
		case "post", "feedcard":
			count = 2
		}
	}
	hasExplicitCols := false
	explicitCols := 3
	if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
		explicitCols = int(clampF(c, 1, 6))
		hasExplicitCols = true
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

	pastelTints := []struct {
		bg, border, ink mygostyle.Color
	}{
		{baseTh.PastelSky, baseTh.PastelSkyBorder, baseTh.PastelSkyInk},
		{baseTh.PastelMint, baseTh.PastelMintBorder, baseTh.PastelMintInk},
		{baseTh.PastelCream, baseTh.PastelCreamBorder, baseTh.PastelCreamInk},
		{baseTh.PastelLavender, baseTh.PastelLavenderBorder, baseTh.PastelLavenderInk},
		{baseTh.PastelPink, baseTh.PastelPinkBorder, baseTh.PastelPinkInk},
		{baseTh.PastelSand, baseTh.PastelSandBorder, baseTh.PastelSandInk},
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
		rowGap, padY, padX, thumbW, thumbH := float32(10), float32(9), float32(6), float32(44), float32(44)
		if matched != nil {
			spec := densitySpecFor(matched["density"])
			rowGap, padY, padX = 12, spec.PadY+2, spec.PadX
			_, baseH := listThumbnailGeometry(matched, spec)
			thumbW, thumbH = feedThumbnailGeometry(baseH)
		}
		wrap.Style(mygostyle.Gap(2)).Children(func() {
			for i := 0; i < count; i++ {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Gap(rowGap),
					mygostyle.Padding(padY, padX),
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
						barBox(mygostyle.Width(thumbW), mygostyle.Height(thumbH), mygostyle.Radius(DetailRadiusItem), mygostyle.NoShrink(true))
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
	case "post", "feedcard":
		wrap.Style(mygostyle.Gap(DetailGroupGap)).Children(func() {
			for i := 0; i < count; i++ {
				ui.Column().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Padding(14),
					mygostyle.Gap(10),
					mygostyle.Radius(DetailRadiusCard),
					mygostyle.Background(baseTh.SurfaceCard),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(st.pal.Border),
				).Children(func() {
					// Avatar + author bar
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(10)).Children(func() {
						barBox(mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16), mygostyle.NoShrink(true))
						ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(5)).Children(func() {
							barBox(mygostyle.Width(104), mygostyle.Height(12), mygostyle.Radius(4))
							barBox(mygostyle.Width(68), mygostyle.Height(9.5), mygostyle.Radius(4))
						})
						barBox(mygostyle.Width(48), mygostyle.Height(18), mygostyle.Radius(DetailRadiusPill), mygostyle.NoShrink(true))
					})
					// Multi-line body
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(7)).Children(func() {
						barBox(mygostyle.Width(mygostyle.Percent(94)), mygostyle.Height(13), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(86)), mygostyle.Height(12), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(62)), mygostyle.Height(12), mygostyle.Radius(4))
					})
					// Media preview
					barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(136), mygostyle.Radius(DetailRadiusMedia))
					// Stats bar
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(14)).Children(func() {
						for s := 0; s < 3; s++ {
							barBox(mygostyle.Width(52), mygostyle.Height(14), mygostyle.Radius(DetailRadiusPill))
						}
					})
				})
			}
		})
	case "thread":
		wrap.Style(mygostyle.Gap(12)).Children(func() {
			// Article title
			barBox(mygostyle.Width(mygostyle.Percent(78)), mygostyle.Height(20), mygostyle.Radius(5))
			barBox(mygostyle.Width(mygostyle.Percent(48)), mygostyle.Height(16), mygostyle.Radius(5))
			// Author row
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(10)).Children(func() {
				barBox(mygostyle.Width(30), mygostyle.Height(30), mygostyle.Radius(15), mygostyle.NoShrink(true))
				barBox(mygostyle.Width(100), mygostyle.Height(12), mygostyle.Radius(4))
				barBox(mygostyle.Width(58), mygostyle.Height(10), mygostyle.Radius(4))
			})
			// Media & paragraph
			barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(156), mygostyle.Radius(DetailRadiusMedia))
			barBox(mygostyle.Width(mygostyle.Percent(96)), mygostyle.Height(12.5), mygostyle.Radius(4))
			barBox(mygostyle.Width(mygostyle.Percent(74)), mygostyle.Height(12.5), mygostyle.Radius(4))
			// Divider
			ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Margin(4, 0), mygostyle.Background(st.pal.Border))
			// 3 comment skeletons
			for i := 0; i < 3; i++ {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Align(mygostyle.Start),
					mygostyle.Gap(10),
					mygostyle.Padding(8, 2),
				).Children(func() {
					barBox(mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(13), mygostyle.NoShrink(true))
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.SpaceBetween)).Children(func() {
							barBox(mygostyle.Width(84), mygostyle.Height(11), mygostyle.Radius(4))
							barBox(mygostyle.Width(44), mygostyle.Height(10), mygostyle.Radius(4))
						})
						barBox(mygostyle.Width(mygostyle.Percent(float32(90-(i%3)*10))), mygostyle.Height(11.5), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(float32(60-(i%2)*12))), mygostyle.Height(11.5), mygostyle.Radius(4))
					})
				})
			}
		})
	case "detail":
		measured := wrap.Size()
		wrap.Style(mygostyle.Gap(DetailGroupGap)).Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				// Wide hero banner
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Padding(16),
					mygostyle.Radius(DetailRadiusCard),
					mygostyle.Background(baseTh.SurfaceCard),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(st.pal.Border),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.SpaceBetween),
					mygostyle.Gap(14),
				).Children(func() {
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(8)).Children(func() {
						barBox(mygostyle.Width(136), mygostyle.Height(26), mygostyle.Radius(6))
						barBox(mygostyle.Width(mygostyle.Percent(62)), mygostyle.Height(13), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(40)), mygostyle.Height(11), mygostyle.Radius(4))
					})
					barBox(mygostyle.Width(64), mygostyle.Height(64), mygostyle.Radius(32), mygostyle.NoShrink(true))
				})

				// 4-col pastel metric cards
				metricCols := ComputeResponsiveColumns(availW, 4, 140, 4, gap)
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < 4; start += metricCols {
						end := min(4, start+metricCols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
							for i := start; i < end; i++ {
								tint := pastelTints[i%len(pastelTints)]
								ui.Box().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Radius(DetailRadiusCard),
									mygostyle.Background(tint.bg),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(tint.border),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									ui.Box().Style(
										mygostyle.Position(mygostyle.Absolute),
										mygostyle.Right(-8),
										mygostyle.Bottom(-8),
										mygostyle.Width(42),
										mygostyle.Height(42),
										mygostyle.Radius(21),
										mygostyle.Background(tint.ink),
										mygostyle.Opacity(0.22),
									)
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12), mygostyle.Gap(8)).Children(func() {
										barBox(mygostyle.Width(mygostyle.Percent(52)), mygostyle.Height(11), mygostyle.Radius(4))
										barBox(mygostyle.Width(mygostyle.Percent(68)), mygostyle.Height(22), mygostyle.Radius(5))
										barBox(mygostyle.Width(mygostyle.Percent(44)), mygostyle.Height(10), mygostyle.Radius(4))
									})
								})
							}
							for pad := end - start; pad < metricCols; pad++ {
								ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
							}
						})
					}
				})

				// 2-col lower panels
				panelCols := ComputeResponsiveColumns(availW, 2, 240, 2, gap)
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < 2; start += panelCols {
						end := min(2, start+panelCols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
							for i := start; i < end; i++ {
								ui.Column().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Padding(14),
									mygostyle.Gap(10),
									mygostyle.Radius(DetailRadiusCard),
									mygostyle.Background(baseTh.SurfaceCard),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(st.pal.Border),
								).Children(func() {
									barBox(mygostyle.Width(mygostyle.Percent(48)), mygostyle.Height(14), mygostyle.Radius(4))
									if i == 0 {
										barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(112), mygostyle.Radius(DetailRadiusControl))
									} else {
										for r := 0; r < 4; r++ {
											ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.SpaceBetween), mygostyle.Gap(8)).Children(func() {
												barBox(mygostyle.Width(mygostyle.Percent(42)), mygostyle.Height(12), mygostyle.Radius(4))
												barBox(mygostyle.Width(mygostyle.Percent(28)), mygostyle.Height(12), mygostyle.Radius(4))
											})
										}
									}
								})
							}
						})
					}
				})
			})
		})
	case "split":
		measured := wrap.Size()
		wrap.Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				renderMasterList := func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(4)).Children(func() {
						for i := 0; i < 5; i++ {
							ui.Row().Style(
								mygostyle.Width(mygostyle.Fill),
								mygostyle.Align(mygostyle.Center),
								mygostyle.Gap(10),
								mygostyle.Padding(8, 8),
								mygostyle.Radius(DetailRadiusControl),
							).Children(func() {
								barBox(mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(DetailRadiusItem), mygostyle.NoShrink(true))
								ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(5)).Children(func() {
									barBox(mygostyle.Width(mygostyle.Percent(float32(76-(i%3)*12))), mygostyle.Height(12), mygostyle.Radius(4))
									barBox(mygostyle.Width(mygostyle.Percent(float32(52-(i%2)*10))), mygostyle.Height(9.5), mygostyle.Radius(4))
								})
							})
						}
					})
				}
				geometry := resolveSplitGeometry(props)
				if geometry.collapsed(availW) {
					renderMasterList()
					return
				}
				sideW := geometry.first(availW, geometry.sidebar)
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Align(mygostyle.Stretch),
					mygostyle.Radius(DetailRadiusCard),
					mygostyle.Background(baseTh.SurfaceCard),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(st.pal.Border),
					mygostyle.Overflow(mygostyle.Clip),
				).Children(func() {
					ui.Column().Style(
						mygostyle.Width(sideW),
						mygostyle.NoShrink(true),
						mygostyle.Padding(10),
						mygostyle.BorderWidth(0, 1, 0, 0),
						mygostyle.BorderColor(st.pal.Border),
					).Children(renderMasterList)
					ui.Column().Style(
						mygostyle.Grow(1),
						mygostyle.Shrink(1),
						mygostyle.MinWidth(0),
						mygostyle.Padding(18),
						mygostyle.Gap(12),
					).Children(func() {
						barBox(mygostyle.Width(mygostyle.Percent(64)), mygostyle.Height(20), mygostyle.Radius(5))
						ui.Row().Style(mygostyle.Gap(10), mygostyle.Align(mygostyle.Center)).Children(func() {
							barBox(mygostyle.Width(24), mygostyle.Height(24), mygostyle.Radius(12))
							barBox(mygostyle.Width(96), mygostyle.Height(11), mygostyle.Radius(4))
							barBox(mygostyle.Width(56), mygostyle.Height(11), mygostyle.Radius(4))
						})
						barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(136), mygostyle.Radius(DetailRadiusMedia))
						barBox(mygostyle.Width(mygostyle.Percent(96)), mygostyle.Height(12.5), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(88)), mygostyle.Height(12.5), mygostyle.Radius(4))
						barBox(mygostyle.Width(mygostyle.Percent(68)), mygostyle.Height(12.5), mygostyle.Radius(4))
					})
				})
			})
		})
	case "table":
		wrap.Style(mygostyle.Gap(0)).Children(func() {
			ui.Column().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Radius(DetailRadiusCard),
				mygostyle.Background(baseTh.SurfaceCard),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(st.pal.Border),
				mygostyle.Overflow(mygostyle.Clip),
			).Children(func() {
				// Header bar
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Padding(9, 12),
					mygostyle.Gap(12),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Background(baseTh.SurfaceSubtle),
					mygostyle.BorderWidth(0, 0, 1, 0),
					mygostyle.BorderColor(st.pal.Border),
				).Children(func() {
					ui.Box().Style(mygostyle.Grow(2), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
						barBox(mygostyle.Width(64), mygostyle.Height(10), mygostyle.Radius(4))
					})
					ui.Box().Style(mygostyle.Grow(2), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
						barBox(mygostyle.Width(72), mygostyle.Height(10), mygostyle.Radius(4))
					})
					ui.Box().Style(mygostyle.Width(74), mygostyle.NoShrink(true)).Children(func() {
						barBox(mygostyle.Width(48), mygostyle.Height(10), mygostyle.Radius(4))
					})
					ui.Row().Style(mygostyle.Width(72), mygostyle.Justify(mygostyle.End), mygostyle.NoShrink(true)).Children(func() {
						barBox(mygostyle.Width(44), mygostyle.Height(10), mygostyle.Radius(4))
					})
				})
				// Structured tabular rows
				for i := 0; i < count; i++ {
					rowAttrs := []mygostyle.Attr{
						mygostyle.Width(mygostyle.Fill),
						mygostyle.Padding(10, 12),
						mygostyle.Gap(12),
						mygostyle.Align(mygostyle.Center),
					}
					if i < count-1 {
						rowAttrs = append(rowAttrs, mygostyle.BorderWidth(0, 0, 1, 0), mygostyle.BorderColor(st.pal.Border))
					}
					ui.Row().Style(rowAttrs...).Children(func() {
						ui.Box().Style(mygostyle.Grow(2), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
							barBox(mygostyle.Width(mygostyle.Percent(float32(74-(i%3)*12))), mygostyle.Height(12), mygostyle.Radius(4))
						})
						ui.Box().Style(mygostyle.Grow(2), mygostyle.Basis(0), mygostyle.MinWidth(0)).Children(func() {
							barBox(mygostyle.Width(mygostyle.Percent(float32(66-(i%2)*14))), mygostyle.Height(11), mygostyle.Radius(4))
						})
						ui.Box().Style(mygostyle.Width(74), mygostyle.NoShrink(true)).Children(func() {
							barBox(mygostyle.Width(52), mygostyle.Height(18), mygostyle.Radius(DetailRadiusPill))
						})
						ui.Row().Style(mygostyle.Width(72), mygostyle.Justify(mygostyle.End), mygostyle.NoShrink(true)).Children(func() {
							barBox(mygostyle.Width(48), mygostyle.Height(12), mygostyle.Radius(4))
						})
					})
				}
			})
		})
	case "colorcard":
		measured := wrap.Size()
		wrap.Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				targetCols := 2
				if hasExplicitCols {
					targetCols = explicitCols
				}
				cardGap, cardRadius := gap, DetailRadiusCard
				cols := ComputeResponsiveColumns(availW, targetCols, DetailCardMinColWidth, 6, gap)
				if matched != nil {
					fallbackGap := DetailGroupGap
					if c, ok := PropFloat(matched, "columns"); ok && c == 1 {
						fallbackGap = DetailItemGap
					}
					cardGap = resolveDetailGap(matched, "gap", fallbackGap)
					cols = resolveCardColumns(matched, availW, cardGap)
					if r, ok := PropFloat(matched, "radius"); ok && r >= 0 {
						cardRadius = r
					}
				}
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(cardGap)).Children(func() {
					for start := 0; start < count; start += cols {
						end := min(count, start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(cardGap)).Children(func() {
							for i := start; i < end; i++ {
								tint := pastelTints[i%len(pastelTints)]
								ui.Box().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Radius(cardRadius),
									mygostyle.Background(tint.bg),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(tint.border),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									// Bottom-right circle watermark placeholder
									ui.Box().Style(
										mygostyle.Position(mygostyle.Absolute),
										mygostyle.Right(-8),
										mygostyle.Bottom(-8),
										mygostyle.Width(48),
										mygostyle.Height(48),
										mygostyle.Radius(24),
										mygostyle.Background(tint.ink),
										mygostyle.Opacity(0.24),
									)
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12, 14), mygostyle.Gap(8)).Children(func() {
										ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.SpaceBetween), mygostyle.Align(mygostyle.Center)).Children(func() {
											barBox(mygostyle.Width(mygostyle.Percent(58)), mygostyle.Height(13), mygostyle.Radius(4))
											barBox(mygostyle.Width(42), mygostyle.Height(16), mygostyle.Radius(DetailRadiusPill))
										})
										barBox(mygostyle.Width(mygostyle.Percent(42)), mygostyle.Height(22), mygostyle.Radius(5))
										barBox(mygostyle.Width(mygostyle.Percent(72)), mygostyle.Height(10.5), mygostyle.Radius(4))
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
	case "cardrail":
		cardW := float32(168)
		if cw, ok := PropFloat(props, "cardWidth"); ok && cw >= 100 {
			cardW = clampF(cw, 100, 320)
		}
		imgH := clampF(cardW/aspectVal, 84, 180)
		wrap.Children(func() {
			ui.Row().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Overflow(mygostyle.Clip),
				mygostyle.Gap(gap),
			).Children(func() {
				for i := 0; i < count; i++ {
					ui.Column().Style(
						mygostyle.Width(cardW),
						mygostyle.NoShrink(true),
						mygostyle.Radius(radius),
						mygostyle.Background(baseTh.SurfaceCard),
						mygostyle.BorderWidth(1),
						mygostyle.BorderColor(st.pal.Border),
						mygostyle.Overflow(mygostyle.Clip),
					).Children(func() {
						barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(imgH))
						ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(10, 12), mygostyle.Gap(6)).Children(func() {
							barBox(mygostyle.Width(mygostyle.Percent(78)), mygostyle.Height(12.5), mygostyle.Radius(4))
							barBox(mygostyle.Width(mygostyle.Percent(52)), mygostyle.Height(10), mygostyle.Radius(4))
						})
					})
				}
			})
		})
	case "gallery":
		measured := wrap.Size()
		wrap.Children(func() {
			ui.Dynamic(func() {
				availW := measured.Get().Width
				if availW <= 0 {
					availW = fallbackW
				}
				cols := ComputeResponsiveColumns(availW, explicitCols, DetailGalleryMinColWidth, 6, gap)
				tileW := max(float32(80), (availW-gap*float32(cols-1))/float32(cols))
				imgH := clampF(tileW/aspectVal, 84, 260)
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
					for start := 0; start < count; start += cols {
						end := min(count, start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
							for i := start; i < end; i++ {
								ui.Box().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Height(imgH),
									mygostyle.Radius(radius),
									mygostyle.Background(baseTh.SurfaceSubtle),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(st.pal.Border),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
									ui.Box().Style(
										mygostyle.Position(mygostyle.Absolute),
										mygostyle.Left(10),
										mygostyle.Right(10),
										mygostyle.Bottom(10),
									).Children(func() {
										barBox(mygostyle.Width(mygostyle.Percent(58)), mygostyle.Height(10), mygostyle.Radius(4))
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
		rowGap, padY, padX, minH, thumbW, thumbH := float32(10), float32(8), float32(4), float32(0), float32(38), float32(38)
		if matched != nil {
			spec := densitySpecFor(matched["density"])
			rowGap, padY, padX, minH = spec.Gap, spec.PadY, spec.PadX, spec.MinHeight
			thumbW, thumbH = listThumbnailGeometry(matched, spec)
			wrap.Style(mygostyle.Gap(2))
		}
		wrap.Children(func() {
			for i := 0; i < count; i++ {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(rowGap), mygostyle.Padding(padY, padX), mygostyle.MinHeight(minH)).Children(func() {
					barBox(mygostyle.Width(thumbW), mygostyle.Height(thumbH), mygostyle.Radius(DetailRadiusItem), mygostyle.NoShrink(true))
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
				showCaption := true
				gridGap, gridRadius := gap, radius
				if variant == "grid" && matched != nil {
					g := resolveCollectionGridGeometry(matched, availW)
					cols, gridGap, gridRadius, imgH, showCaption = g.cols, g.gap, g.radius, g.imgH, g.showCaption
				}

				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gridGap)).Children(func() {
					for start := 0; start < count; start += cols {
						end := min(count, start+cols)
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gridGap)).Children(func() {
							for i := start; i < end; i++ {
								ui.Column().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Radius(gridRadius),
									mygostyle.Background(baseTh.SurfaceCard),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(st.pal.Border),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									if variant == "grid" {
										barBox(mygostyle.Width(mygostyle.Fill), mygostyle.Height(imgH))
									}
									if showCaption {
										padY, padX, capGap := float32(10), float32(12), float32(6)
										if matched != nil && variant == "grid" {
											padY, padX, capGap = 8, 10, 3
										}
										ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(padY, padX), mygostyle.Gap(capGap)).Children(func() {
											barBox(mygostyle.Width(mygostyle.Percent(72)), mygostyle.Height(13), mygostyle.Radius(4))
											barBox(mygostyle.Width(mygostyle.Percent(48)), mygostyle.Height(10), mygostyle.Radius(4))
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
