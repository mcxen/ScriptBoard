package barui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

func avatarInitials(name string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return ""
	}
	return strings.ToUpper(string(r))
}

func renderAvatar(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	size := float32(28)
	if sz, ok := PropFloat(props, "size"); ok && sz > 0 {
		size = clampF(sz, 18, 72)
	}
	shape := "circle"
	if sh, ok := PropString(props, "shape"); ok && strings.EqualFold(strings.TrimSpace(sh), "rounded") {
		shape = "rounded"
	}
	radius := size / 2
	if shape == "rounded" {
		radius = min(10, size*0.28)
	}

	src, _ := PropString(props, "src")
	src = strings.TrimSpace(src)
	name, _ := PropString(props, "name")
	iconName, _ := PropString(props, "icon")
	status, _ := PropString(props, "status")
	if status == "" {
		status, _ = PropString(props, "badgeDot")
	}
	status = strings.ToLower(strings.TrimSpace(status))

	bg := baseTh.SurfaceSubtle
	fg := st.pal.TextMuted
	if name != "" && src == "" {
		bg = baseTh.AccentSurface
		fg = baseTh.Accent
	}
	if bs, ok := PropString(props, "background"); ok && strings.TrimSpace(bs) != "" {
		bg = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, bg)
	}

	outerAttrs := []mygostyle.Attr{
		mygostyle.Width(size),
		mygostyle.Height(size),
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	}
	clickable := n.OnClickID != ""
	if clickable {
		outerAttrs = append(outerAttrs,
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Pressed(mygostyle.Scale(0.94)),
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true}),
		)
	}
	outer := ui.Box().Style(outerAttrs...)
	if tip, ok := PropString(props, "tooltip"); ok && strings.TrimSpace(tip) != "" {
		outer = outer.Tooltip(strings.TrimSpace(tip))
	}

	res := outer.Children(func() {
		inner := ui.Box().Style(
			mygostyle.Width(size),
			mygostyle.Height(size),
			mygostyle.Radius(radius),
			mygostyle.Background(bg),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Overflow(mygostyle.Clip),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
		)
		inner.Children(func() {
			if src != "" {
				imgProps := copyImageAuthProps(props)
				imgProps["src"] = src
				imgProps["width"] = size
				imgProps["height"] = size
				imgProps["fit"] = "cover"
				imgProps["radius"] = radius
				if k, ok := PropString(props, "key"); ok && k != "" {
					imgProps["key"] = "avatar:" + k
				}
				renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
				return
			}
			if init := avatarInitials(name); init != "" {
				ui.Text(init).Style(
					mygostyle.FontSize(max(10, size*0.44)),
					mygostyle.FontWeight(600),
					mygostyle.TextColor(fg),
				)
				return
			}
			icName := iconName
			if icName == "" {
				icName = "user"
			}
			if ic := opts.lookupIcon(icName); ic != nil {
				ui.Icon(ic).Style(mygostyle.FontSize(max(12, size*0.52)), mygostyle.TextColor(fg))
			}
		})

		if status != "" && status != "none" {
			var dotCol mygostyle.Color
			switch status {
			case "online", "success", "ready":
				dotCol = baseTh.Success
			case "warning", "pending", "authenticating":
				dotCol = baseTh.Warning
			case "danger", "error":
				dotCol = baseTh.Danger
			default:
				dotCol = baseTh.TextFaint
			}
			dotSize := clampF(size*0.28, 7, 11)
			ui.Box().Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Right(-1),
				mygostyle.Bottom(-1),
				mygostyle.Width(dotSize),
				mygostyle.Height(dotSize),
				mygostyle.Radius(dotSize/2),
				mygostyle.Background(dotCol),
				mygostyle.BorderWidth(1.5),
				mygostyle.BorderColor(baseTh.Surface),
			)
		}
	})
	if clickable {
		res.OnClick(func() { opts.fireAction(n.OnClickID) })
	}
}

func parsePopoverPlacement(raw string) ui.Placement {
	p := ui.Placement{Side: ui.SideBottom, Align: mygostyle.End, Offset: 6, EdgeMargin: 8}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "bottom-start":
		p.Side, p.Align = ui.SideBottom, mygostyle.Start
	case "bottom":
		p.Side, p.Align = ui.SideBottom, mygostyle.Center
	case "bottom-end", "":
		p.Side, p.Align = ui.SideBottom, mygostyle.End
	case "top-start":
		p.Side, p.Align = ui.SideTop, mygostyle.Start
	case "top":
		p.Side, p.Align = ui.SideTop, mygostyle.Center
	case "top-end":
		p.Side, p.Align = ui.SideTop, mygostyle.End
	case "left":
		p.Side, p.Align = ui.SideLeft, mygostyle.Center
	case "right":
		p.Side, p.Align = ui.SideRight, mygostyle.Center
	}
	return p
}

func renderPopover(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	if len(n.Children) == 0 {
		return
	}
	props := n.Props
	baseTh := st.themeFor(th)
	triggerNode := n.Children[0]
	var contentNode *bar.Node
	if len(n.Children) > 1 {
		contentNode = n.Children[1]
	}

	key, _ := PropString(props, "key")
	key = strings.TrimSpace(key)
	if key == "" && st.popoverSeq != nil {
		*st.popoverSeq++
		key = fmt.Sprintf("popover:%d", *st.popoverSeq)
	}
	hasControlled := false
	controlledOpen := false
	if props != nil {
		if b, ok := props["open"].(bool); ok {
			hasControlled = true
			controlledOpen = b
		}
	}

	var openSig *ui.Signal[bool]
	if opts.PopoverState != nil && key != "" {
		openSig = opts.PopoverState(opts.pageScrollKey(key))
	}
	if openSig == nil {
		openSig = ui.NewSignal(controlledOpen)
	}
	if hasControlled && openSig.Peek() != controlledOpen {
		openSig.Set(controlledOpen)
	}

	setOpen := func(next bool) {
		if !hasControlled {
			openSig.Set(next)
			return
		}
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, next)
		}
	}

	anchor := ui.Box().Style(
		mygostyle.Cursor(mygostyle.CursorPointer),
		mygostyle.NoShrink(true),
	)
	anchorRes := anchor.Children(func() {
		renderNodeWith(triggerNode, th, opts, st)
	})
	anchorRes.OnClick(func() {
		setOpen(!openSig.Peek())
	})

	if contentNode == nil {
		return
	}

	placeStr, _ := PropString(props, "placement")
	placement := parsePopoverPlacement(placeStr)
	panelW := float32(0)
	if w, ok := PropFloat(props, "width"); ok && w > 0 {
		panelW = clampF(w, 160, 480)
	}
	maxW := float32(320)
	if mw, ok := PropFloat(props, "maxWidth"); ok && mw > 0 {
		maxW = clampF(mw, 160, 560)
	}
	pad := float32(6)
	if p, ok := PropFloat(props, "padding"); ok && p >= 0 {
		pad = clampF(p, 0, 24)
	}

	// Observe local toggles and native dismissals once. Controlled toggles
	// request a change directly and synchronize the signal on the next render.
	if n.OnChangeID != "" {
		initial := true
		ui.Watch(openSig.Get, func(open, _ bool) {
			if !initial && (!hasControlled || !open) {
				opts.fireActionArg(n.OnChangeID, open)
			}
			initial = false
		})
	}

	ui.PopoverBase(anchor, openSig, func(panel ui.Element) {
		panelBG := baseTh.SurfaceElevated
		if baseTh.Dark {
			panelBG = mygostyle.Hex("#242428")
		}
		attrs := []mygostyle.Attr{
			mygostyle.Background(panelBG),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(baseTh.BorderStrong),
			mygostyle.Radius(DetailRadiusCard),
			mygostyle.Padding(pad),
			mygostyle.MaxWidth(maxW),
			mygostyle.Shadow(mygostyle.BoxShadow{
				Y:     8,
				Blur:  24,
				Color: mygostyle.RGBA(0, 0, 0, 0.24),
			}),
		}
		if panelW > 0 {
			attrs = append(attrs, mygostyle.Width(panelW))
		} else {
			attrs = append(attrs, mygostyle.MinWidth(220))
		}
		panel.Style(attrs...)

		childSt := st
		childSt.pal = st.pal.WithSurface(panelBG)
		childSt.popoverClose = func() {
			setOpen(false)
		}
		renderNodeWith(contentNode, th, opts, childSt)
	}, placement)
}

func renderMenu(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	rawItems, _ := props["items"].([]any)
	if len(rawItems) == 0 {
		return
	}

	col := applySizeProps(ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(2),
	), props)

	col.Children(func() {
		for idx, raw := range rawItems {
			m, ok := raw.(map[string]any)
			if !ok || m == nil {
				continue
			}
			typ := strings.ToLower(strings.TrimSpace(fmt.Sprint(m["type"])))
			if m["type"] == nil {
				typ = "item"
			}
			switch typ {
			case "separator", "divider":
				ui.Box().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(1),
					mygostyle.Margin(4, 2),
					mygostyle.Background(st.pal.Border),
				)
			case "header":
				title, _ := PropString(m, "title")
				subtitle, _ := PropString(m, "subtitle")
				avatarSrc, _ := PropString(m, "avatar")
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Padding(8, 10),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Gap(10),
				).Children(func() {
					if avatarSrc != "" || title != "" {
						avProps := copyImageAuthProps(props)
						if avatarSrc != "" {
							avProps["src"] = avatarSrc
						}
						if title != "" && !strings.Contains(title, "游客") {
							avProps["name"] = title
						}
						avProps["size"] = float32(32)
						if stStr, ok := PropString(m, "status"); ok && stStr != "" {
							avProps["status"] = stStr
						}
						renderAvatar(&bar.Node{Type: "Avatar", Props: avProps}, th, opts, st)
					}
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
						if title != "" {
							ui.Text(title).Style(
								mygostyle.FontSize(13),
								mygostyle.FontWeight(600),
								mygostyle.TextColor(st.pal.Text),
								mygostyle.SingleLine(true),
								mygostyle.Ellipsis("…"),
							)
						}
						if subtitle != "" {
							ui.Text(subtitle).Style(
								mygostyle.FontSize(11),
								mygostyle.TextColor(st.pal.TextMuted),
								mygostyle.SingleLine(true),
								mygostyle.Ellipsis("…"),
							)
						}
					})
				})
			default:
				id, _ := PropString(m, "id")
				if id == "" {
					id = fmt.Sprintf("menu-%d", idx)
				}
				label, _ := PropString(m, "label")
				if label == "" {
					label, _ = PropString(m, "title")
				}
				subtitle, _ := PropString(m, "subtitle")
				iconName, _ := PropString(m, "icon")
				badgeTxt, _ := PropString(m, "badge")
				badgeTone, _ := PropString(m, "badgeTone")
				tone, _ := PropString(m, "tone")
				disabled := propBool(m, "disabled", false)
				keepOpen := propBool(m, "keepOpen", false)

				fg := st.pal.Text
				icCol := st.pal.TextMuted
				hoverBG := baseTh.SurfaceHover
				if strings.EqualFold(tone, "danger") {
					fg = baseTh.Danger
					icCol = baseTh.Danger
					hoverBG = baseTh.DangerSurface
				} else if strings.EqualFold(tone, "accent") {
					fg = baseTh.Accent
					icCol = baseTh.Accent
					hoverBG = baseTh.AccentSurface
				}

				rowAttrs := []mygostyle.Attr{
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Padding(7, 10),
					mygostyle.Radius(DetailRadiusItem),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Gap(8),
				}
				if disabled {
					rowAttrs = append(rowAttrs, mygostyle.Opacity(0.45))
				} else {
					rowAttrs = append(rowAttrs,
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.Hover(mygostyle.Background(hoverBG)),
						mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed), mygostyle.Scale(0.985)),
						ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
					)
				}
				if st.floatingMenu {
					rowAttrs = append(rowAttrs, mygostyle.MinHeight(44), mygostyle.Padding(6, 8), mygostyle.Gap(10))
				}
				row := ui.ButtonBase().Key("menu-item:" + id).Label(label).Disabled(disabled).Style(rowAttrs...)
				res := row.Children(func() {
					if iconName != "" {
						if st.floatingMenu {
							ui.Box().Style(mygostyle.Width(28), mygostyle.Height(28), mygostyle.Radius(7), mygostyle.Background(baseTh.SurfaceSubtle), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.NoShrink(true)).Children(func() {
								renderControlIcon(row, iconName, opts, 16, icCol, false)
							})
						} else {
							renderControlIcon(row, iconName, opts, 14, icCol, !disabled)
						}
					}
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
						ui.Text(label).Style(
							mygostyle.FontSize(12.5),
							mygostyle.FontWeight(500),
							mygostyle.TextColor(fg),
							mygostyle.SingleLine(true),
							mygostyle.Ellipsis("…"),
						)
						if subtitle != "" {
							ui.Text(subtitle).Style(
								mygostyle.FontSize(10.5),
								mygostyle.TextColor(st.pal.TextMuted),
								mygostyle.SingleLine(true),
								mygostyle.Ellipsis("…"),
							)
						}
					})
					if badgeTxt != "" {
						if badgeTone == "" {
							badgeTone = "neutral"
						}
						renderBadge(&bar.Node{Type: "Badge", Text: badgeTxt, Props: map[string]any{"tone": badgeTone, "fontSize": float32(10.5)}}, th, st)
					}
				})
				if !disabled {
					itemID := id
					res.OnClick(func() {
						if st.popoverClose != nil && !keepOpen {
							st.popoverClose()
						}
						if n.OnChangeID != "" {
							opts.fireActionArg(n.OnChangeID, itemID)
						} else if n.OnClickID != "" {
							opts.fireActionArg(n.OnClickID, itemID)
						}
					})
				}
			}
		}
	})
}

func renderPagination(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)

	mode := "pagination"
	if m, ok := PropString(props, "mode"); ok && strings.TrimSpace(m) != "" {
		switch strings.ToLower(strings.TrimSpace(m)) {
		case "pagination", "pages":
			mode = "pagination"
		case "loadmore":
			mode = "loadMore"
		case "infinite":
			mode = "infinite"
		}
	}

	page := 1
	if p, ok := PropFloat(props, "page"); ok && p >= 1 {
		page = int(p)
	}
	totalPages := 0
	if tp, ok := PropFloat(props, "totalPages"); ok && tp >= 1 {
		totalPages = int(tp)
	}
	hasMore := propBool(props, "hasMore", false)
	loadedCount := 0
	if lc, ok := PropFloat(props, "loadedCount"); ok && lc >= 0 {
		loadedCount = int(lc)
	}
	loading := propBool(props, "loading", false)
	errText, _ := PropString(props, "error")
	errText = strings.TrimSpace(errText)
	compact := propBool(props, "compact", false)

	firePage := func(target int) {
		if target < 1 || loading {
			return
		}
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, target)
		}
	}
	fireMore := func() {
		if loading {
			return
		}
		if n.OnLoadMoreID != "" {
			opts.fireAction(n.OnLoadMoreID)
		} else if n.OnClickID != "" {
			opts.fireAction(n.OnClickID)
		} else if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, page+1)
		}
	}

	padY := float32(6)
	padX := float32(8)
	if compact {
		padY, padX = 4, 6
	}

	pillBtn := func(label string, active bool, disabled bool, onClick func()) {
		bg := baseTh.SurfaceSubtle
		fg := st.pal.Text
		if active {
			bg = baseTh.Accent
			fg = colortheme.OnColor(baseTh.Accent)
		}
		attrs := []mygostyle.Attr{
			mygostyle.MinWidth(26),
			mygostyle.Height(26),
			mygostyle.Padding(0, 8),
			mygostyle.Radius(DetailRadiusItem),
			mygostyle.Background(bg),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
		}
		if disabled {
			attrs = append(attrs, mygostyle.Opacity(0.42))
		} else if !active {
			attrs = append(attrs,
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
				mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed), mygostyle.Scale(0.95)),
				ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
			)
		}
		el := ui.Row().Style(attrs...)
		res := el.Children(func() {
			ui.Text(label).Style(
				mygostyle.FontSize(11.5),
				mygostyle.FontWeight(550),
				mygostyle.FontFeatures("tnum"),
				mygostyle.TextColor(fg),
				mygostyle.NoWrap(true),
			)
		})
		if !disabled && !active && onClick != nil {
			res.OnClick(onClick)
		}
	}

	renderModeSwitch := func() {
		if n.OnViewChangeID == "" {
			return
		}
		modes := []struct{ id, zh, en string }{
			{"loadMore", "展开", "More"},
			{"pagination", "翻页", "Pages"},
			{"infinite", "无限", "Auto"},
		}
		nextIdx := 0
		for i, item := range modes {
			if item.id == mode {
				nextIdx = (i + 1) % len(modes)
				break
			}
		}
		cur := modes[0]
		for _, item := range modes {
			if item.id == mode {
				cur = item
				break
			}
		}
		lbl := cur.zh
		tip := "切换分页模式（加载更多 / 经典翻页 / 无限流）"
		if isEn {
			lbl = cur.en
			tip = "Switch pagination mode"
		}
		btn := ui.Row().Style(
			mygostyle.Height(24),
			mygostyle.Padding(0, 7),
			mygostyle.Radius(DetailRadiusItem),
			mygostyle.Background(baseTh.SurfaceSubtle),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Gap(4),
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
			mygostyle.Pressed(mygostyle.Scale(0.95)),
			mygostyle.NoShrink(true),
		).Tooltip(tip)
		res := btn.Children(func() {
			if ic := opts.lookupIcon("layers"); ic != nil {
				ui.Icon(ic).Style(mygostyle.FontSize(11), mygostyle.TextColor(st.pal.TextMuted))
			}
			ui.Text(lbl).Style(mygostyle.FontSize(11), mygostyle.TextColor(st.pal.TextMuted), mygostyle.NoWrap(true))
		})
		targetMode := modes[nextIdx].id
		res.OnClick(func() {
			opts.fireActionArg(n.OnViewChangeID, targetMode)
		})
	}

	wrap := applySizeProps(ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Padding(padY, padX),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.SpaceBetween),
		mygostyle.Gap(8),
	), props)

	wrap.Children(func() {
		if errText != "" {
			ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				ui.Text(errText).Style(
					mygostyle.FontSize(11.5),
					mygostyle.TextColor(baseTh.Warning),
					mygostyle.SingleLine(true),
					mygostyle.Ellipsis("…"),
					mygostyle.Grow(1),
					mygostyle.MinWidth(0),
				)
				retryLabel := "重试"
				if isEn {
					retryLabel = "Retry"
				}
				retry := fireMore
				if mode == "pagination" && n.OnChangeID != "" {
					retry = func() { firePage(page) }
				}
				pillBtn(retryLabel, false, loading, retry)
			})
			renderModeSwitch()
			return
		}

		switch mode {
		case "pagination":
			maxPage := max(page, totalPages)
			canNext := hasMore || (totalPages > 0 && page < totalPages)
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(4), mygostyle.Wrap(true)).Children(func() {
				prevLbl := "‹"
				nextLbl := "›"
				if !compact {
					if isEn {
						prevLbl, nextLbl = "‹ Prev", "Next ›"
					} else {
						prevLbl, nextLbl = "‹ 上一页", "下一页 ›"
					}
				}
				pillBtn(prevLbl, false, page <= 1 || loading, func() { firePage(page - 1) })
				start := max(1, page-1)
				end := maxPage
				if end < page {
					end = page
				}
				if hasMore && end == page && page < 99 {
					end = page + 1
				}
				if end-start > 3 {
					end = start + 3
				}
				for p := start; p <= end; p++ {
					p := p
					pillBtn(fmt.Sprintf("%d", p), p == page, loading, func() { firePage(p) })
				}
				pillBtn(nextLbl, false, !canNext || loading, func() { firePage(page + 1) })
				if loading {
					lbl := "加载中…"
					if isEn {
						lbl = "Loading…"
					}
					ui.Text(lbl).Style(mygostyle.FontSize(11), mygostyle.TextColor(st.pal.TextMuted))
				}
			})
			renderModeSwitch()

		case "loadMore":
			ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				if loading {
					lbl := "正在加载更多…"
					if isEn {
						lbl = "Loading more…"
					}
					ui.Text(lbl).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(st.pal.TextMuted))
					return
				}
				if !hasMore {
					lbl := "已加载全部内容"
					if loadedCount > 0 {
						lbl = fmt.Sprintf("已加载全部 %d 条", loadedCount)
					}
					if isEn {
						lbl = "All caught up"
					}
					ui.Text(lbl).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(baseTh.TextFaint))
					return
				}
				lbl := "加载更多"
				if loadedCount > 0 {
					lbl = fmt.Sprintf("加载更多（已载 %d 条）", loadedCount)
				}
				if isEn {
					lbl = "Load more"
					if loadedCount > 0 {
						lbl = fmt.Sprintf("Load more (%d loaded)", loadedCount)
					}
				}
				btn := ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(30),
					mygostyle.Radius(DetailRadiusControl),
					mygostyle.Background(baseTh.SurfaceSubtle),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(st.pal.Border),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
					mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed), mygostyle.Scale(0.985)),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
				)
				btn.Children(func() {
					ui.Text(lbl).Style(mygostyle.FontSize(12), mygostyle.FontWeight(550), mygostyle.TextColor(st.pal.Text))
				}).OnClick(fireMore)
			})
			renderModeSwitch()

		default: // "infinite"
			ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				if loading {
					lbl := "滚动自动加载中…"
					if isEn {
						lbl = "Loading more…"
					}
					ui.Text(lbl).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(st.pal.TextMuted))
				} else if hasMore {
					lbl := "触底自动加载 · 点击立即加载"
					if loadedCount > 0 {
						lbl = fmt.Sprintf("已载 %d 条 · 触底自动续载", loadedCount)
					}
					if isEn {
						lbl = "Scroll to load more"
					}
					el := ui.Row().Style(
						mygostyle.Padding(4, 10),
						mygostyle.Radius(DetailRadiusItem),
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
					)
					el.Children(func() {
						ui.Text(lbl).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(st.pal.TextMuted))
					}).OnClick(fireMore)
				} else {
					lbl := "已到底部"
					if loadedCount > 0 {
						lbl = fmt.Sprintf("已到底部 · 共 %d 条", loadedCount)
					}
					if isEn {
						lbl = "End of list"
					}
					ui.Text(lbl).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(baseTh.TextFaint))
				}
			})
			renderModeSwitch()
		}
	})
}
