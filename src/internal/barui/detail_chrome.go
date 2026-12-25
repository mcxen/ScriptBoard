package barui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

const (
	// DefaultScrollEdgeHeight is the default height of automatic top/bottom
	// scroll-edge overlays on Scroll nodes (DIP).
	DefaultScrollEdgeHeight float32 = 28
	// DefaultFloatingBarHeight is the default reserved height for FloatingBar
	// content padding when height is not specified (DIP).
	DefaultFloatingBarHeight float32 = 72
	// scrollEdgeFadeDuration matches the smooth fade timing used for scroll
	// edges in AppKit / egoist/mygo-music (180ms).
	scrollEdgeFadeDuration = 180 * time.Millisecond
)

// scrollEdgeShown returns an animated opacity for a scroll-edge strip: fully
// visible while content is scrolled beneath the edge, hidden at rest.
func scrollEdgeShown(under func() bool) *ui.Animated {
	return ui.AnimateTo(func() float32 {
		if under() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: scrollEdgeFadeDuration, NonMotion: true})
}

// applyContainerMaterial attaches native MyGo Liquid Glass or ScrollEdge
// materials declared via the container `material` prop. Returns true if a
// material was attached (callers may avoid overriding it with a flat fill).
func applyContainerMaterial(el ui.Element, props map[string]any, bg mygostyle.Color) (ui.Element, bool) {
	raw, ok := PropString(props, "material")
	if !ok {
		return el, false
	}
	mat := strings.ToLower(strings.TrimSpace(raw))
	edgeHard := propBool(props, "edgeHard", true)
	switch mat {
	case "", "none":
		return el, false
	case "glass":
		g := glass.Glass{}
		if bg.A > 0 {
			g.Tint = bg
		}
		return el.Material(g), true
	case "glassclear":
		g := glass.Glass{Style: glass.Clear}
		if bg.A > 0 {
			g.Tint = bg
		}
		return el.Material(g), true
	case "scrolledgetop":
		se := glass.ScrollEdge{Hard: edgeHard}
		if bg.A > 0 {
			se.Background = bg
		}
		return el.Material(se), true
	case "scrolledgebottom":
		se := glass.ScrollEdge{Hard: edgeHard, Bottom: true}
		if bg.A > 0 {
			se.Background = bg
		}
		return el.Material(se), true
	default:
		return el, false
	}
}

// resolveScrollState retrieves or creates a ui.ScrollState bound to the Scroll
// or FloatingBar node's key.
func resolveScrollState(props map[string]any, opts RenderOptions, st renderState) *ui.ScrollState {
	key := ""
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		key = strings.TrimSpace(k)
	} else if k, ok := PropString(props, "id"); ok && strings.TrimSpace(k) != "" {
		key = strings.TrimSpace(k)
	} else {
		seq := 0
		if st.scrollSeq != nil {
			*st.scrollSeq++
			seq = *st.scrollSeq
		}
		key = fmt.Sprintf("scroll:%d", seq)
	}
	if opts.ScrollState != nil {
		if ss := opts.ScrollState(opts.pageScrollKey(key)); ss != nil {
			return ss
		}
	}
	return nil
}

// renderScrollWithEdges renders a Scroll node with optional macOS-style soft
// fading or hard frosted scroll edges that appear automatically while content
// scrolls beneath the top or bottom boundary.
func renderScrollWithEdges(n *bar.Node, th Theme, opts RenderOptions, st renderState, edgeMode string) {
	props := n.Props
	baseTh := st.themeFor(th)
	hard := edgeMode == "hard"
	edgeH := DefaultScrollEdgeHeight
	if h, ok := PropFloat(props, "edgeHeight"); ok && h > 0 {
		edgeH = clampF(h, 12, 96)
	}

	ss := resolveScrollState(props, opts, st)
	if ss == nil {
		ss = ui.NewScrollState()
	}

	edgeBG := baseTh.Surface
	if th.Vibrancy && !hard {
		edgeBG = baseTh.Surface.Alpha(0.72)
	}
	if bs, ok := PropString(props, "background"); ok {
		edgeBG = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, edgeBG)
	}

	outer := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(0))
	if propBool(props, "fillHeight", false) {
		outer = outer.Style(mygostyle.Grow(1), mygostyle.Height(mygostyle.Fill))
	}
	outer = applySizeProps(outer, props)

	outer.Children(func() {
		sv := ui.ScrollView().TrackScroll(ss).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(0))
		sv, childPal := applyBoxProps(sv, props, th, st, n.OnClickID != "")
		childState := renderState{pal: childPal, rawColor: st.rawColor, scrollSeq: st.scrollSeq, imgSeq: st.imgSeq, chartSeq: st.chartSeq}
		res := sv.Children(func() {
			for _, ch := range n.Children {
				renderNodeWith(ch, th, opts, childState)
			}
		})
		if n.OnClickID != "" {
			res.OnClick(func() { opts.fireAction(n.OnClickID) })
		}

		topShown := scrollEdgeShown(func() bool { return ss.Y() > 0.5 })
		ui.Box().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Top(0), mygostyle.Left(0), mygostyle.Right(0),
			mygostyle.Height(edgeH),
			ui.LiveOpacity(topShown),
		).PassThrough(true).Material(glass.ScrollEdge{Hard: hard, Background: edgeBG})

		botShown := scrollEdgeShown(func() bool { return ss.MaxY()-ss.Y() > 0.5 })
		ui.Box().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0),
			mygostyle.Height(edgeH),
			ui.LiveOpacity(botShown),
		).PassThrough(true).Material(glass.ScrollEdge{Hard: hard, Bottom: true, Background: edgeBG})
	})
}

// renderFloatingBar lays out a floating top or bottom bar over scrolling
// content, adapted from the floating playerBar + ScrollEdge pattern in
// egoist/mygo-music. Content scrolls underneath the bar and pads its edge by
// the bar height so nothing rests obscured.
func renderFloatingBar(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	var contentNode, barNode *bar.Node
	if len(n.Children) > 0 {
		contentNode = n.Children[0]
	}
	if len(n.Children) > 1 {
		barNode = n.Children[1]
	}

	pos := "bottom"
	if p, ok := PropString(props, "position"); ok && strings.EqualFold(strings.TrimSpace(p), "top") {
		pos = "top"
	}
	edge := "hard"
	if e, ok := PropString(props, "edge"); ok {
		switch strings.ToLower(strings.TrimSpace(e)) {
		case "hard", "soft", "glass", "none":
			edge = strings.ToLower(strings.TrimSpace(e))
		}
	}
	barH := DefaultFloatingBarHeight
	if h, ok := PropFloat(props, "height"); ok && h > 0 {
		barH = clampF(h, 32, 240)
	}
	scrollContent := propBool(props, "scrollContent", true)

	ss := resolveScrollState(props, opts, st)
	if ss == nil {
		ss = ui.NewScrollState()
	}

	outer := ui.Box().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(0),
	)
	if propBool(props, "fillHeight", true) {
		outer = outer.Style(mygostyle.Grow(1), mygostyle.Height(mygostyle.Fill))
	}
	outer = applySizeProps(outer, props)
	if key, ok := PropString(props, "key"); ok && key != "" {
		outer = outer.Key("floating-bar:" + key)
	}

	edgeBG := baseTh.Surface
	if th.Vibrancy {
		edgeBG = baseTh.Surface.Alpha(0.76)
	}

	outer.Children(func() {
		if contentNode != nil {
			if scrollContent {
				padTop, padBot := float32(0), barH
				if pos == "top" {
					padTop, padBot = barH, 0
				}
				ui.ScrollView().TrackScroll(ss).Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.MinHeight(0),
					mygostyle.Padding(padTop, 0, padBot, 0),
				).Children(func() {
					renderNodeWith(contentNode, th, opts, st)
				})
			} else {
				ui.Box().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.MinHeight(0),
				).Children(func() {
					renderNodeWith(contentNode, th, opts, st)
				})
			}
		}

		if barNode == nil {
			return
		}

		barPosAttrs := []mygostyle.Attr{
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Left(0), mygostyle.Right(0),
			mygostyle.Height(barH),
		}
		if pos == "top" {
			barPosAttrs = append(barPosAttrs, mygostyle.Top(0))
		} else {
			barPosAttrs = append(barPosAttrs, mygostyle.Bottom(0))
		}

		// Backdrop frost/glass layer whose opacity fades in when content scrolls
		// underneath (always visible for glass or when scrollContent is false).
		if edge != "none" {
			under := func() bool {
				if !scrollContent || edge == "glass" {
					return true
				}
				if pos == "top" {
					return ss.Y() > 0.5
				}
				return ss.MaxY()-ss.Y() > 0.5
			}
			shown := scrollEdgeShown(under)
			bgLayer := ui.Box().Style(append(append([]mygostyle.Attr{}, barPosAttrs...), ui.LiveOpacity(shown))...).PassThrough(true)
			switch edge {
			case "glass":
				bgLayer.Material(glass.Glass{Tint: baseTh.SurfaceCard})
			case "soft":
				bgLayer.Material(glass.ScrollEdge{Hard: false, Bottom: pos == "bottom", Background: edgeBG})
			default:
				bgLayer.Material(glass.ScrollEdge{Hard: true, Bottom: pos == "bottom", Background: edgeBG})
			}
		}

		barContainer := ui.Row().Style(append(append([]mygostyle.Attr{}, barPosAttrs...),
			mygostyle.Align(mygostyle.Center),
			mygostyle.MinWidth(0),
		)...)
		barContainer.Children(func() {
			renderNodeWith(barNode, th, opts, st)
		})
	})
}

// renderCollapsible renders an accessible disclosure section with a header
// toggle and chevron indicator, adapted from the collapsible sidebar groups in
// egoist/mygo-music (RoleDisclosure + Expanded). Supports both controlled
// (open + onChange) and uncontrolled (defaultOpen) operation.
func renderCollapsible(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	title, _ := PropString(props, "title")
	subtitle, _ := PropString(props, "subtitle")
	badge, _ := PropString(props, "badge")
	badgeTone, _ := PropString(props, "badgeTone")
	if badgeTone == "" {
		badgeTone = "neutral"
	}
	iconName, _ := PropString(props, "icon")
	variant := "plain"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "plain", "card", "sidebar":
			variant = strings.ToLower(strings.TrimSpace(v))
		}
	}
	disabled := propBool(props, "disabled", false)
	defaultOpen := propBool(props, "defaultOpen", true)

	controlledVal, isControlled := props["open"].(bool)
	initOpen := defaultOpen
	if isControlled {
		initOpen = controlledVal
	}
	openSig := ui.NewSignal(initOpen)
	if isControlled {
		openSig.Set(controlledVal)
	}

	wrapAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
	}
	if variant == "card" {
		wrapAttrs = append(wrapAttrs,
			mygostyle.Background(baseTh.SurfaceCard),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(st.pal.Border),
			mygostyle.Radius(DetailRadiusCard),
			mygostyle.Overflow(mygostyle.Clip),
		)
	}
	wrap := ui.Column().Style(wrapAttrs...)
	if key, ok := PropString(props, "key"); ok && key != "" {
		wrap = wrap.Key("collapsible:" + key)
	}
	wrap = applySizeProps(wrap, props)

	hdrPadY, hdrPadX := float32(6), float32(4)
	titleSize := DetailFontControl
	titleWeight := 600
	titleCol := st.pal.Text
	switch variant {
	case "card":
		hdrPadY, hdrPadX = 10, 12
		titleSize = DetailFontBody
	case "sidebar":
		hdrPadY, hdrPadX = 4, 6
		titleSize = DetailFontLabel
		titleCol = st.pal.TextMuted
	}

	wrap.Children(func() {
		hdr := ui.ButtonBase().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Padding(hdrPadY, hdrPadX),
			mygostyle.Gap(DetailItemGap),
			mygostyle.Radius(DetailRadiusItem),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Start),
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
		).Role(ui.RoleDisclosure).Label(title).Expanded(func() bool {
			return openSig.Get()
		})
		if disabled {
			hdr.Disabled(true)
		} else {
			hdr.OnClick(func() {
				next := !openSig.Peek()
				if n.OnChangeID != "" {
					opts.fireActionArg(n.OnChangeID, next)
				}
				if !isControlled || n.OnChangeID == "" {
					openSig.Set(next)
				}
			})
		}
		hdr.Children(func() {
			if iconName != "" {
				if ic := opts.lookupIcon(iconName); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(titleSize+2), mygostyle.TextColor(st.pal.TextMuted), mygostyle.NoShrink(true))
				}
			}
			ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
				ui.Text(title).Style(
					mygostyle.FontSize(titleSize),
					mygostyle.FontWeight(titleWeight),
					mygostyle.TextColor(titleCol),
					mygostyle.SingleLine(true),
					mygostyle.Ellipsis("…"),
				)
				if subtitle != "" {
					ui.Text(subtitle).Style(
						mygostyle.FontSize(DetailFontLabel),
						mygostyle.TextColor(st.pal.TextMuted),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					)
				}
			})
			if badge != "" {
				bfg, bbg := baseTh.toneColors(badgeTone)
				ui.Row().Style(
					mygostyle.Padding(1, 6),
					mygostyle.Radius(DetailRadiusPill),
					mygostyle.Background(bbg),
					mygostyle.NoShrink(true),
				).Children(func() {
					ui.Text(badge).Style(
						mygostyle.FontSize(10.5),
						mygostyle.FontWeight(600),
						mygostyle.TextColor(bfg),
						mygostyle.NoWrap(true),
					)
				})
			}
			ui.Dynamic(func() {
				chevName := "chevron-right"
				if openSig.Get() {
					chevName = "chevron-down"
				}
				if chev := opts.lookupIcon(chevName); chev != nil {
					ui.Icon(chev).Style(mygostyle.FontSize(13), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoShrink(true))
				}
			})
		})

		ui.Show(func() bool { return openSig.Get() }, func() {
			bodyAttrs := []mygostyle.Attr{
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Gap(DetailControlGap),
			}
			if variant == "card" {
				bodyAttrs = append(bodyAttrs,
					mygostyle.BorderWidth(1, 0, 0, 0),
					mygostyle.BorderColor(st.pal.Border),
					mygostyle.Padding(10, 12, 12, 12),
				)
			} else {
				bodyAttrs = append(bodyAttrs, mygostyle.Padding(4, 0, 4, 0))
			}
			ui.Column().Style(bodyAttrs...).Children(func() {
				for _, ch := range n.Children {
					renderNodeWith(ch, th, opts, st)
				}
			})
		})
	})
}

// renderPopover renders an anchored overlay panel using MyGo's native
// ui.PopoverBase (auto-flip, outside-click/Escape dismissal, focus return),
// adapted from the volume/account popovers in egoist/mygo-music.
func renderPopover(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	var triggerNode, contentNode *bar.Node
	if len(n.Children) > 0 {
		triggerNode = n.Children[0]
	}
	if len(n.Children) > 1 {
		contentNode = n.Children[1]
	}
	if triggerNode == nil {
		return
	}

	side := ui.SideTop
	if sv, ok := PropString(props, "side"); ok {
		switch strings.ToLower(strings.TrimSpace(sv)) {
		case "bottom":
			side = ui.SideBottom
		case "left":
			side = ui.SideLeft
		case "right":
			side = ui.SideRight
		case "top":
			side = ui.SideTop
		}
	}
	align := mygostyle.Center
	if av, ok := PropString(props, "align"); ok {
		switch strings.ToLower(strings.TrimSpace(av)) {
		case "start":
			align = mygostyle.Start
		case "end":
			align = mygostyle.End
		case "center":
			align = mygostyle.Center
		}
	}
	offset := float32(8)
	if v, ok := PropFloat(props, "offset"); ok {
		offset = clampF(v, 0, 32)
	}
	disabled := propBool(props, "disabled", false)

	controlledVal, isControlled := props["open"].(bool)
	openSig := ui.NewSignal(isControlled && controlledVal)
	if isControlled {
		openSig.Set(controlledVal)
	}

	anchor := ui.ButtonBase().Style(
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Cursor(mygostyle.CursorPointer),
	)
	if key, ok := PropString(props, "key"); ok && key != "" {
		anchor = anchor.Key("popover:" + key)
	}
	if disabled {
		anchor.Disabled(true)
	} else {
		anchor.OnClick(func() {
			next := !openSig.Peek()
			if n.OnChangeID != "" {
				opts.fireActionArg(n.OnChangeID, next)
			}
			if !isControlled || n.OnChangeID == "" {
				openSig.Set(next)
			}
		})
	}
	anchor.Children(func() {
		renderNodeWith(triggerNode, th, opts, st)
	})

	if contentNode == nil {
		return
	}

	lastOpen := openSig.Peek()
	ui.Watch(openSig.Get, func(now, _ bool) {
		if now == lastOpen {
			return
		}
		lastOpen = now
		if n.OnChangeID != "" && !now && !isControlled {
			opts.fireActionArg(n.OnChangeID, false)
		}
	})

	ui.PopoverBase(anchor, openSig, func(panel ui.Element) {
		pAttrs := []mygostyle.Attr{
			mygostyle.Padding(10),
			mygostyle.Radius(DetailRadiusCard),
			mygostyle.Background(baseTh.SurfaceElevated),
			mygostyle.BorderWidth(0.5),
			mygostyle.BorderColor(baseTh.BorderStrong),
			mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: -4, Color: mygostyle.RGBA(0, 0, 0, 0.22)}),
		}
		if w, ok := PropFloat(props, "width"); ok && w > 0 {
			pAttrs = append(pAttrs, mygostyle.Width(clampF(w, 48, 560)))
		}
		if mh, ok := PropFloat(props, "maxHeight"); ok && mh > 0 {
			pAttrs = append(pAttrs, mygostyle.MaxHeight(clampF(mh, 60, 600)))
		}
		panel.Style(pAttrs...)
		ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
			renderNodeWith(contentNode, th, opts, st)
		})
	}, ui.Placement{Side: side, Align: align, Offset: offset})
}
