package barui

import (
	"fmt"
	"math"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

// RailSectionAnchor describes the vertical layout position of one section
// inside a CategoryRail's scrollable content area.
type RailSectionAnchor struct {
	ID     string
	Top    float32
	Height float32
}

// RailCategoryGroup groups categories sharing a Group label (or consecutive
// ungrouped categories when Name is empty).
type RailCategoryGroup struct {
	Name       string
	Categories []bar.RailCategory
}

// BuildRailGroups groups categories by Group name while preserving declaration
// order. Ungrouped entries (Group == "") remain in consecutive ungrouped bands
// with Name == ""; named groups collect all entries sharing that group name at
// the position of the group's first occurrence.
func BuildRailGroups(cats []bar.RailCategory) []RailCategoryGroup {
	if len(cats) == 0 {
		return nil
	}
	var out []RailCategoryGroup
	groupIdx := make(map[string]int)
	for _, c := range cats {
		if c.Group == "" {
			if len(out) > 0 && out[len(out)-1].Name == "" {
				out[len(out)-1].Categories = append(out[len(out)-1].Categories, c)
			} else {
				out = append(out, RailCategoryGroup{Name: "", Categories: []bar.RailCategory{c}})
			}
			continue
		}
		if idx, exists := groupIdx[c.Group]; exists {
			out[idx].Categories = append(out[idx].Categories, c)
		} else {
			groupIdx[c.Group] = len(out)
			out = append(out, RailCategoryGroup{Name: c.Group, Categories: []bar.RailCategory{c}})
		}
	}
	return out
}

// ShouldCollapseRail reports whether a CategoryRail should collapse its left
// navigation rail into a top horizontal strip at availW.
func ShouldCollapseRail(availW, collapseW float32) bool {
	if collapseW <= 0 {
		collapseW = DetailRailCollapseWidth
	}
	return availW > 0 && availW < collapseW
}

// ComputeRailScrollSpy determines which section ID should be highlighted for
// the given vertical scroll offset, viewport height, total content height, and
// section anchor offsets.
func ComputeRailScrollSpy(scrollY, viewportH, contentH float32, anchors []RailSectionAnchor, threshold float32) string {
	if len(anchors) == 0 {
		return ""
	}
	if threshold < 0 {
		threshold = DetailRailSpyThreshold
	}
	if scrollY <= 1 {
		return anchors[0].ID
	}
	if viewportH > 0 && contentH > viewportH {
		maxY := contentH - viewportH
		if maxY > 0 && scrollY >= maxY-6 {
			return anchors[len(anchors)-1].ID
		}
	}
	active := anchors[0].ID
	triggerY := scrollY + threshold
	for _, a := range anchors {
		if a.Top <= triggerY {
			active = a.ID
		}
	}
	return active
}

// ComputeRailScrollTarget returns the vertical scroll offset to align
// sectionID to the top of the content viewport, clamped to [0, maxScrollY]
// when maxScrollY > 0.
func ComputeRailScrollTarget(sectionID string, anchors []RailSectionAnchor, maxScrollY float32) (float32, bool) {
	for _, a := range anchors {
		if a.ID == sectionID {
			y := a.Top
			if y < 0 {
				y = 0
			}
			if maxScrollY > 0 && y > maxScrollY {
				y = maxScrollY
			}
			return y, true
		}
	}
	return 0, false
}

// ComputeCardRailWidth calculates a responsive horizontal card width that
// guarantees the next offscreen card peeks by peek DIPs when more items exist
// than fit across availW.
func ComputeCardRailWidth(availW, explicitW, peek, gap float32, itemCount int, variant string) float32 {
	if availW <= 0 {
		availW = 640
	}
	peek = clampF(peek, 0, 120)
	gap = clampF(gap, 0, 64)

	if explicitW > 0 {
		w := clampF(explicitW, DetailCardRailMinWidth, DetailCardRailMaxWidth)
		if itemCount > 1 && availW > DetailCardRailMinWidth+peek+gap && w > availW-peek {
			w = clampF(availW-peek-gap, DetailCardRailMinWidth, DetailCardRailMaxWidth)
		} else if itemCount <= 1 && w > availW {
			w = clampF(availW, DetailCardRailMinWidth, DetailCardRailMaxWidth)
		}
		return w
	}

	target := float32(188)
	singleMax := float32(260)
	switch variant {
	case "rank":
		target = 268
		singleMax = 340
	case "overlay":
		target = 172
		singleMax = 240
	}

	if itemCount <= 1 {
		return clampF(min(availW, singleMax), DetailCardRailMinWidth, DetailCardRailMaxWidth)
	}

	usable := max(DetailCardRailMinWidth, availW-peek)
	visible := int((usable + gap) / (target + gap))
	if visible < 1 {
		visible = 1
	}
	if visible > itemCount {
		visible = itemCount
	}

	if itemCount > visible {
		w := (availW - peek - gap*float32(visible)) / float32(visible)
		if w > target*1.25 && visible+1 < itemCount {
			visible++
			w = (availW - peek - gap*float32(visible)) / float32(visible)
		}
		return clampF(w, DetailCardRailMinWidth, DetailCardRailMaxWidth)
	}

	w := (availW - gap*float32(itemCount-1)) / float32(itemCount)
	return clampF(min(w, target*1.25), DetailCardRailMinWidth, DetailCardRailMaxWidth)
}

func encodeCollapsedGroups(m map[string]bool) string {
	var b strings.Builder
	b.WriteString("1:")
	first := true
	for k, v := range m {
		if !v || k == "" {
			continue
		}
		if !first {
			b.WriteByte('\x1f')
		}
		first = false
		b.WriteString(k)
	}
	return b.String()
}

func decodeCollapsedGroups(raw string) (map[string]bool, bool) {
	if !strings.HasPrefix(raw, "1:") {
		return nil, false
	}
	out := map[string]bool{}
	body := strings.TrimPrefix(raw, "1:")
	if body == "" {
		return out, true
	}
	for _, part := range strings.Split(body, "\x1f") {
		if part != "" {
			out[part] = true
		}
	}
	return out, true
}

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// railScrollLock suppresses scroll-spy while a click/controlled jump-scroll
// is in flight, so intermediate offsets do not flicker the rail highlight.
//
// Lifecycle: scrollToCategory arms it (targetID/targetY/startY/until). It is
// released once the scroll is no longer moving (or the deadline passes):
//   - landed on targetY: the clicked category stays active and hasRest guards
//     against re-evaluating at that same resting offset (the clicked section
//     may be clamped by maxScrollY, where pure spy would pick another one);
//   - landed elsewhere (user/programmatic scroll interrupted the animation):
//     the lock is dropped and scroll-spy evaluates the current offset at once.
type railScrollLock struct {
	targetID     string
	targetY      float32
	startY       float32
	started      bool
	until        time.Time
	hasRest      bool
	restScrollY  float32
	lastFiredID  string
	lastSyncedID string
}

func renderCategoryRail(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	cats, _ := bar.ParseRailCategories(props["categories"])
	secs, _ := bar.ParseRailSections(props["sections"])

	if len(cats) == 0 && len(secs) > 0 {
		cats = make([]bar.RailCategory, 0, len(secs))
		for _, sec := range secs {
			cats = append(cats, bar.RailCategory{
				ID:       sec.ID,
				Label:    firstNonEmpty(sec.Title, sec.ID),
				Badge:    sec.Badge,
				Subtitle: sec.Subtitle,
			})
		}
	}
	if len(cats) == 0 && len(secs) == 0 {
		def := "暂无分类内容"
		if isEnglishLang(opts.Lang) {
			def = "No categories"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	baseTh := st.themeFor(th)
	key := "rail"
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		key = strings.TrimSpace(k)
	}

	railW := DetailRailWidth
	if rw, ok := PropFloat(props, "railWidth"); ok && rw > 0 {
		railW = clampF(rw, DetailRailMinWidth, DetailRailMaxWidth)
	}
	collapseW := DetailRailCollapseWidth
	if cw, ok := PropFloat(props, "collapseWidth"); ok && cw > 0 {
		collapseW = clampF(cw, 360, 1200)
	}
	sectionGap := resolveDetailGap(props, "sectionGap", DetailRailSectionGap)
	scrollSpyEnabled := propBool(props, "scrollSpy", true)

	accentToken := "accent"
	if ac, ok := PropString(props, "accentColor"); ok && strings.TrimSpace(ac) != "" {
		accentToken = strings.TrimSpace(ac)
	}
	accentCol, accentBg, isTone := baseTh.lookupTone(accentToken)
	if !isTone {
		accentCol = th.Resolve(accentToken, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
		accentBg = accentCol.Alpha(0.14)
	}

	catValid := make(map[string]bool, len(cats))
	firstEnabledCat := ""
	for _, c := range cats {
		catValid[c.ID] = true
		if firstEnabledCat == "" && !c.Disabled {
			firstEnabledCat = c.ID
		}
	}
	if firstEnabledCat == "" && len(cats) > 0 {
		firstEnabledCat = cats[0].ID
	}
	if firstEnabledCat == "" && len(secs) > 0 {
		firstEnabledCat = secs[0].ID
	}

	// Active category: controlled (activeCategory/selected/value) vs platform-managed.
	controlledActive := ""
	hasControlled := false
	for _, pk := range []string{"activeCategory", "selected", "value"} {
		if s, ok := PropString(props, pk); ok && strings.TrimSpace(s) != "" {
			controlledActive = strings.TrimSpace(s)
			hasControlled = true
			break
		}
	}
	defaultActive := firstEnabledCat
	for _, pk := range []string{"defaultCategory", "defaultSelected"} {
		if s, ok := PropString(props, pk); ok && strings.TrimSpace(s) != "" && catValid[strings.TrimSpace(s)] {
			defaultActive = strings.TrimSpace(s)
			break
		}
	}

	var activeSig *ui.Signal[string]
	if opts.SelectionState != nil {
		activeSig = opts.SelectionState("rail:" + key)
	}
	if activeSig == nil {
		activeSig = ui.NewSignal(defaultActive)
	}
	if hasControlled {
		if activeSig.Peek() != controlledActive {
			activeSig.Set(controlledActive)
		}
	} else if activeSig.Peek() == "" || !catValid[activeSig.Peek()] {
		activeSig.Set(defaultActive)
	}

	// Track last scroll-spy synced ID across controlled re-renders so scroll-spy
	// updates do not trigger a feedback jump-scroll on re-render.
	var spySyncSig *ui.Signal[string]
	if opts.ViewState != nil {
		spySyncSig = opts.ViewState("rail-spy:" + key)
	}
	if spySyncSig == nil {
		spySyncSig = ui.NewSignal("")
	}

	// Collapsible category groups state (persisted across re-renders).
	var collapsedSig *ui.Signal[string]
	if opts.ViewState != nil {
		collapsedSig = opts.ViewState("rail-groups:" + key)
	}
	if collapsedSig == nil {
		collapsedSig = ui.NewSignal("")
	}
	if _, initialized := decodeCollapsedGroups(collapsedSig.Peek()); !initialized {
		initMap := map[string]bool{}
		if rawList, ok := props["defaultCollapsedGroups"].([]any); ok {
			for _, raw := range rawList {
				if g := strings.TrimSpace(asPropStr(raw)); g != "" {
					initMap[g] = true
				}
			}
		}
		collapsedSig.Set(encodeCollapsedGroups(initMap))
	}

	toggleGroup := func(name string) {
		m, _ := decodeCollapsedGroups(collapsedSig.Peek())
		if m == nil {
			m = map[string]bool{}
		}
		if m[name] {
			delete(m, name)
		} else {
			m[name] = true
		}
		collapsedSig.Set(encodeCollapsedGroups(m))
	}

	// Scroll states for right content and left/top category navigation.
	var contentScroll *ui.ScrollState
	if opts.ScrollState != nil {
		contentScroll = opts.ScrollState(opts.pageScrollKey("rail-content:" + key))
	}
	if contentScroll == nil {
		contentScroll = ui.NewScrollState()
	}
	var navScroll *ui.ScrollState
	if opts.ScrollState != nil {
		navScroll = opts.ScrollState(opts.pageScrollKey("rail-nav:" + key))
	}
	if navScroll == nil {
		navScroll = ui.NewScrollState()
	}

	groups := BuildRailGroups(cats)
	fallbackW := resolveContainerWidth(opts)

	outerAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(0),
	}
	outer := ui.Box().Key("category-rail:" + key).Style(outerAttrs...)
	if h, ok := PropFloat(props, "height"); ok && h > 0 {
		outer = outer.Style(mygostyle.Height(h))
	} else if h, ok := PropFloat(props, "preferredHeight"); ok && h > 0 {
		outer = outer.Style(mygostyle.Height(h))
	}
	outer = applySizeProps(outer, props)
	measuredOuter := outer.Size()

	childOptsBase := opts
	if childOptsBase.DefaultImageMaxSide < DefaultDetailImageSide {
		childOptsBase.DefaultImageMaxSide = DefaultDetailImageSide
	}

	outer.Children(func() {
		ui.DynamicOn(func() bool {
			availW := measuredOuter.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			return ShouldCollapseRail(availW, collapseW)
		}, func(collapsed bool) {
			padY := float32(16)
			padX := float32(18)
			if collapsed {
				padY = 12
				padX = 12
			}

			// Use the window clock (frame time; a Tester's virtual clock) rather
			// than wall time so the lock deadline follows frames deterministically.
			uiCtx := ui.Current()
			lock := &railScrollLock{
				lastFiredID:  activeSig.Peek(),
				lastSyncedID: spySyncSig.Peek(),
			}

			secSizes := make([]ui.Reader[ui.Size], len(secs))
			secEls := make([]ui.Element, len(secs))
			catEls := make(map[string]ui.Element, len(cats))
			var contentSVSize ui.Reader[ui.Size]
			var contentInnerSize ui.Reader[ui.Size]

			readAnchors := func(reactive bool) []RailSectionAnchor {
				anchors := make([]RailSectionAnchor, 0, len(secs))
				y := float32(0)
				for i, sec := range secs {
					var h float32
					if secSizes[i] != nil {
						if reactive {
							h = secSizes[i].Get().Height
						} else {
							h = secSizes[i].Peek().Height
						}
					}
					anchors = append(anchors, RailSectionAnchor{
						ID:     sec.ID,
						Top:    y,
						Height: h,
					})
					y += h + sectionGap
				}
				return anchors
			}

			scrollToCategory := func(catID string, animate bool) {
				anchors := readAnchors(false)
				maxY := contentScroll.MaxY()
				if maxY <= 0 && contentInnerSize != nil && contentSVSize != nil {
					maxY = max(0, contentInnerSize.Peek().Height-contentSVSize.Peek().Height)
				}
				targetY, found := ComputeRailScrollTarget(catID, anchors, maxY)
				if !found {
					return
				}
				// If section heights haven't settled yet, fall back to ScrollIntoView.
				hasLayout := false
				for _, a := range anchors {
					if a.Height > 0 {
						hasLayout = true
						break
					}
				}
				if !hasLayout {
					for i, sec := range secs {
						if sec.ID == catID {
							secEls[i].ScrollIntoView(ui.ScrollIntoViewOptions{Align: mygostyle.Start})
							break
						}
					}
					return
				}

				lock.targetID = catID
				lock.targetY = targetY
				lock.startY = contentScroll.Y()
				lock.started = false
				lock.until = uiCtx.Now().Add(480 * time.Millisecond)
				lock.hasRest = false

				if animate && !uiCtx.Preferences().ReduceMotion {
					contentScroll.ScrollTo(0, targetY, ui.Animation{
						Duration: 220 * time.Millisecond,
						Ease:     ui.EaseOut,
					})
				} else {
					contentScroll.ScrollTo(0, targetY)
				}
			}

			onSelectCategory := func(catID string) {
				activeSig.Set(catID)
				spySyncSig.Set(catID)
				lock.lastFiredID = catID
				scrollToCategory(catID, true)
				if n.OnChangeID != "" {
					opts.fireActionArg(n.OnChangeID, catID)
				}
			}

			renderCategoryBadge := func(badgeText, badgeTone string, active bool) {
				if badgeText == "" {
					return
				}
				var bfg, bbg mygostyle.Color
				if badgeTone != "" {
					bfg, bbg = baseTh.toneColors(badgeTone)
				} else if active {
					bfg, bbg = accentCol, accentBg
				} else {
					bfg, bbg = baseTh.Warning, baseTh.WarningSurface
				}
				ui.Row().Style(
					mygostyle.Padding(1, 5),
					mygostyle.Radius(DetailRadiusPill),
					mygostyle.Background(bbg),
					mygostyle.NoShrink(true),
				).Children(func() {
					ui.Text(badgeText).Style(
						mygostyle.FontSize(9.5),
						mygostyle.FontWeight(650),
						mygostyle.TextColor(bfg),
						mygostyle.NoWrap(true),
					)
				})
			}

			renderRailNavDesktop := func() {
				railSV := ui.ScrollView().
					TrackScroll(navScroll).
					ScrollbarAxes(false, true).
					Style(
						mygostyle.Width(railW),
						mygostyle.Height(mygostyle.Fill),
						mygostyle.MinHeight(0),
						mygostyle.NoShrink(true),
						mygostyle.Background(baseTh.SurfaceSubtle),
						mygostyle.BorderWidth(0, 1, 0, 0),
						mygostyle.BorderColor(st.pal.Border),
					)
				railSV.Children(func() {
					ui.Dynamic(func() {
						activeID := activeSig.Get()
						collapsedMap, _ := decodeCollapsedGroups(collapsedSig.Get())

						ui.Column().Role(ui.RoleList).Style(
							mygostyle.Width(mygostyle.Fill),
							mygostyle.Padding(8, 0, 14, 0),
							mygostyle.Gap(2),
						).Children(func() {
							for _, grp := range groups {
								grp := grp
								isGroupCollapsed := grp.Name != "" && collapsedMap[grp.Name]
								groupHasActive := false
								if grp.Name != "" {
									for _, c := range grp.Categories {
										if c.ID == activeID {
											groupHasActive = true
											break
										}
									}
									chevName := "chevron-down"
									if isGroupCollapsed {
										chevName = "chevron-right"
									}
									hdr := ui.ButtonBase().
										Key("rail-group-"+key+"-"+grp.Name).
										Style(
											mygostyle.Width(mygostyle.Fill),
											mygostyle.Padding(7, 10, 5, 10),
											mygostyle.Align(mygostyle.Center),
											mygostyle.Justify(mygostyle.SpaceBetween),
											mygostyle.Gap(4),
											mygostyle.Cursor(mygostyle.CursorPointer),
											mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
										).Children(func() {
										ui.Row().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).Children(func() {
											if isGroupCollapsed && groupHasActive {
												ui.Box().Style(
													mygostyle.Width(5), mygostyle.Height(5),
													mygostyle.Radius(3),
													mygostyle.Background(accentCol),
													mygostyle.NoShrink(true),
												)
											}
											ui.Text(grp.Name).Style(
												mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
												mygostyle.FontSize(DetailFontLabel),
												mygostyle.FontWeight(600),
												mygostyle.TextColor(st.pal.TextMuted),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										})
										if ic := opts.lookupIcon(chevName); ic != nil {
											ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(baseTh.TextFaint), mygostyle.NoShrink(true))
										}
									})
									gName := grp.Name
									hdr.OnClick(func() { toggleGroup(gName) })
								}

								if isGroupCollapsed {
									continue
								}

								for _, c := range grp.Categories {
									c := c
									active := c.ID == activeID
									itemBG := mygostyle.Transparent
									labelCol := st.pal.TextMuted
									labelWeight := mygostyle.Weight(500)
									if active {
										itemBG = baseTh.Surface
										if baseTh.Dark {
											itemBG = baseTh.SurfaceElevated
										}
										labelCol = accentCol
										labelWeight = mygostyle.Weight(650)
									}
									btnAttrs := []mygostyle.Attr{
										mygostyle.Width(mygostyle.Fill),
										mygostyle.MinWidth(0),
										mygostyle.Direction(mygostyle.Vertical),
										mygostyle.Padding(9, 10, 9, 12),
										mygostyle.Gap(3),
										mygostyle.Background(itemBG),
									}
									if c.Disabled {
										btnAttrs = append(btnAttrs, mygostyle.Opacity(0.45))
									} else {
										btnAttrs = append(btnAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
										if !active {
											btnAttrs = append(btnAttrs,
												mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
												mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
											)
										}
									}

									itemEl := ui.ButtonBase().
										Key("rail-cat-" + key + "-" + c.ID).
										Disabled(c.Disabled).
										Style(btnAttrs...)
									catEls[c.ID] = itemEl
									itemEl.Children(func() {
										if active {
											ui.Box().Style(
												mygostyle.Position(mygostyle.Absolute),
												mygostyle.Left(0),
												mygostyle.Top(7),
												mygostyle.Bottom(7),
												mygostyle.Width(3),
												mygostyle.Radius(2),
												mygostyle.Background(accentCol),
											)
										}
										ui.Row().Style(
											mygostyle.Width(mygostyle.Fill),
											mygostyle.MinWidth(0),
											mygostyle.Align(mygostyle.Center),
											mygostyle.Gap(5),
										).Children(func() {
											if c.Icon != "" {
												if ic := opts.lookupIcon(c.Icon); ic != nil {
													ui.Icon(ic).Style(mygostyle.FontSize(13), mygostyle.TextColor(labelCol), mygostyle.NoShrink(true))
												}
											}
											ui.Text(c.Label).Style(
												mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
												mygostyle.FontSize(DetailFontControl),
												mygostyle.FontWeight(labelWeight),
												mygostyle.TextColor(labelCol),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										})
										if c.Badge != "" || c.Subtitle != "" {
											ui.Row().Style(
												mygostyle.Width(mygostyle.Fill),
												mygostyle.MinWidth(0),
												mygostyle.Align(mygostyle.Center),
												mygostyle.Gap(4),
											).Children(func() {
												renderCategoryBadge(c.Badge, c.BadgeTone, active)
												if c.Subtitle != "" {
													subCol := baseTh.TextFaint
													if active {
														subCol = accentCol.Alpha(0.82)
													}
													ui.Text(c.Subtitle).Style(
														mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
														mygostyle.FontSize(10),
														mygostyle.TextColor(subCol),
														mygostyle.SingleLine(true),
														mygostyle.Ellipsis("…"),
													)
												}
											})
										}
									})
									if !c.Disabled {
										cid := c.ID
										itemEl.OnClick(func() { onSelectCategory(cid) })
									}
								}
							}
						})
					})
				})
			}

			renderRailNavNarrow := func() {
				strip := ui.Row().
					TrackScroll(navScroll).
					ScrollbarAxes(false, false).
					Style(
						mygostyle.Width(mygostyle.Fill),
						mygostyle.MinWidth(0),
						mygostyle.NoShrink(true),
						mygostyle.Overflow(mygostyle.ScrollX),
						mygostyle.Background(baseTh.SurfaceSubtle),
						mygostyle.BorderWidth(0, 0, 1, 0),
						mygostyle.BorderColor(st.pal.Border),
						mygostyle.Padding(8, 12),
						mygostyle.Gap(6),
						mygostyle.Align(mygostyle.Center),
					)
				strip.Children(func() {
					ui.Dynamic(func() {
						activeID := activeSig.Get()
						ui.Row().Role(ui.RoleList).Style(
							mygostyle.Gap(6),
							mygostyle.Align(mygostyle.Center),
						).Children(func() {
							for _, c := range cats {
								c := c
								active := c.ID == activeID
								pillBG := baseTh.SurfaceCard
								pillBorder := st.pal.Border
								pillFG := st.pal.TextMuted
								pillW := mygostyle.Weight(500)
								if active {
									pillBG = accentBg
									pillBorder = accentCol
									pillFG = accentCol
									pillW = mygostyle.Weight(650)
								}
								pAttrs := []mygostyle.Attr{
									mygostyle.Padding(5, 11),
									mygostyle.Radius(DetailRadiusPill),
									mygostyle.Background(pillBG),
									mygostyle.BorderWidth(1),
									mygostyle.BorderColor(pillBorder),
									mygostyle.Align(mygostyle.Center),
									mygostyle.Gap(4),
									mygostyle.NoShrink(true),
								}
								if c.Disabled {
									pAttrs = append(pAttrs, mygostyle.Opacity(0.45))
								} else {
									pAttrs = append(pAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
									if !active {
										pAttrs = append(pAttrs, mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)))
									}
								}
								pill := ui.ButtonBase().
									Key("rail-pill-" + key + "-" + c.ID).
									Disabled(c.Disabled).
									Style(pAttrs...)
								catEls[c.ID] = pill
								pill.Children(func() {
									if c.Icon != "" {
										if ic := opts.lookupIcon(c.Icon); ic != nil {
											ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(pillFG), mygostyle.NoShrink(true))
										}
									}
									ui.Text(c.Label).Style(
										mygostyle.FontSize(DetailFontCaption),
										mygostyle.FontWeight(pillW),
										mygostyle.TextColor(pillFG),
										mygostyle.NoWrap(true),
									)
									if c.Badge != "" {
										renderCategoryBadge(c.Badge, c.BadgeTone, active)
									}
								})
								if !c.Disabled {
									cid := c.ID
									pill.OnClick(func() { onSelectCategory(cid) })
								}
							}
						})
					})
				})
			}

			renderContentPane := func() {
				sv := ui.ScrollView().
					TrackScroll(contentScroll).
					Style(
						mygostyle.Grow(1),
						mygostyle.Shrink(1),
						mygostyle.MinWidth(0),
						mygostyle.MinHeight(0),
						mygostyle.Width(mygostyle.Fill),
						mygostyle.Height(mygostyle.Fill),
					)
				contentSVSize = sv.Size()
				sv.Children(func() {
					inner := ui.Column().Style(
						mygostyle.Width(mygostyle.Fill),
						mygostyle.MinWidth(0),
						mygostyle.Padding(padY, padX, padY+24, padX),
						mygostyle.Gap(sectionGap),
					)
					contentInnerSize = inner.Size()

					paneW := fallbackW
					if w := measuredOuter.Peek().Width; w > 0 {
						paneW = w
					}
					if !collapsed {
						paneW = max(200, paneW-railW)
					}
					childOpts := childOptsBase
					childOpts.Width = max(160, paneW-padX*2)

					inner.Children(func() {
						for i, sec := range secs {
							i, sec := i, sec
							secCol := ui.Column().
								Key("rail-sec-"+key+"-"+sec.ID).
								Style(
									mygostyle.Width(mygostyle.Fill),
									mygostyle.MinWidth(0),
									mygostyle.Gap(DetailGroupGap),
								)
							secEls[i] = secCol
							secSizes[i] = secCol.Size()
							secCol.Children(func() {
								if sec.Title != "" || sec.Subtitle != "" || sec.Badge != "" {
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(3)).Children(func() {
										if sec.Title != "" || sec.Badge != "" {
											ui.Row().Style(
												mygostyle.Width(mygostyle.Fill),
												mygostyle.MinWidth(0),
												mygostyle.Align(mygostyle.Center),
												mygostyle.Gap(DetailItemGap),
											).Children(func() {
												if sec.Title != "" {
													ui.Text(sec.Title).Style(
														mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
														mygostyle.FontSize(DetailFontSectionTitle+1),
														mygostyle.FontWeight(700),
														mygostyle.TextColor(st.pal.Text),
														mygostyle.SingleLine(true),
														mygostyle.Ellipsis("…"),
													)
												}
												if sec.Badge != "" {
													bt := sec.BadgeTone
													if bt == "" {
														bt = accentToken
													}
													bfg, bbg := baseTh.toneColors(bt)
													ui.Row().Style(
														mygostyle.Padding(2, 8),
														mygostyle.Radius(DetailRadiusPill),
														mygostyle.Background(bbg),
														mygostyle.NoShrink(true),
													).Children(func() {
														ui.Text(sec.Badge).Style(
															mygostyle.FontSize(10),
															mygostyle.FontWeight(600),
															mygostyle.TextColor(bfg),
															mygostyle.NoWrap(true),
														)
													})
												}
											})
										}
										if sec.Subtitle != "" {
											ui.Text(sec.Subtitle).Style(
												mygostyle.FontSize(DetailFontCaption),
												mygostyle.TextColor(st.pal.TextMuted),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										}
									})
								}
								if i < len(n.Children) && n.Children[i] != nil {
									renderNodeWith(n.Children[i], th, childOpts, st)
								}
							})
						}
					})
				})
			}

			if collapsed {
				ui.Column().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.MinHeight(0),
				).Children(func() {
					renderRailNavNarrow()
					renderContentPane()
				})
			} else {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.MinHeight(0),
				).Children(func() {
					renderRailNavDesktop()
					renderContentPane()
				})
			}

			// Scroll-spy reactive effect: keeps left rail highlight synchronized
			// with right content vertical scrolling without fighting click-to-scroll.
			if scrollSpyEnabled {
				type railPosition struct {
					offset, viewport, height float32
					scrolling                bool
					anchors                  []RailSectionAnchor
				}
				ui.WatchFunc(func() railPosition {
					position := railPosition{offset: contentScroll.Y(), scrolling: contentScroll.Scrolling(), anchors: readAnchors(true)}
					if contentSVSize != nil {
						position.viewport = contentSVSize.Get().Height
					}
					if contentInnerSize != nil {
						position.height = contentInnerSize.Get().Height
					}
					return position
				}, func(position, _ railPosition) {
					scrollY, vpH, contH, anchors := position.offset, position.viewport, position.height, position.anchors
					if len(anchors) == 0 || contH <= 0 {
						return
					}

					// If a controlled prop was changed externally (not by scroll-spy),
					// scroll smoothly to align that section once layout has measured.
					if hasControlled && controlledActive != "" && controlledActive != lock.lastSyncedID {
						animate := lock.lastSyncedID != ""
						lock.lastSyncedID = controlledActive
						spySyncSig.Set(controlledActive)
						if targetY, ok := ComputeRailScrollTarget(controlledActive, anchors, max(0, contH-vpH)); ok && absF32(scrollY-targetY) > 6 {
							scrollToCategory(controlledActive, animate)
							return
						}
					}

					if lock.targetID != "" {
						scrolling := position.scrolling
						atTarget := absF32(scrollY-lock.targetY) <= 4
						if scrolling || absF32(scrollY-lock.startY) > 0.5 {
							lock.started = true
						}
						expired := uiCtx.Now().After(lock.until)
						// Not settled while still animating, or while the requested
						// ScrollTo has not been applied by a frame yet.
						if !atTarget && !expired && (scrolling || !lock.started) {
							return
						}
						lock.targetID = ""
						if atTarget {
							// Landed where the click asked: keep the clicked category.
							lock.hasRest = true
							lock.restScrollY = scrollY
							return
						}
						// Interrupted (or timed out away from target): fall through
						// so scroll-spy reflects the actual offset right now; there is
						// no later signal change guaranteed to re-run this effect.
						lock.hasRest = false
					}
					if lock.hasRest {
						if absF32(scrollY-lock.restScrollY) <= 6 {
							return
						}
						lock.hasRest = false
					}

					nextID := ComputeRailScrollSpy(scrollY, vpH, contH, anchors, DetailRailSpyThreshold)
					if nextID == "" || !catValid[nextID] {
						return
					}
					if hasControlled && n.OnChangeID == "" {
						return
					}
					if nextID != activeSig.Peek() {
						activeSig.Set(nextID)
						spySyncSig.Set(nextID)
						lock.lastSyncedID = nextID
						if navItem, ok := catEls[nextID]; ok {
							navItem.ScrollIntoView(ui.ScrollIntoViewOptions{Align: mygostyle.Center})
						}
						if n.OnChangeID != "" && lock.lastFiredID != nextID {
							lock.lastFiredID = nextID
							opts.fireActionArg(n.OnChangeID, nextID)
						}
					}
				}, nil)
			}
		})
	})
}

func renderCardRail(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	items, _ := bar.ParseCollectionItems(props["items"])
	hasChildren := props["items"] == nil && len(n.Children) > 0
	if !hasChildren && len(items) == 0 {
		def := "暂无推荐卡片"
		if isEnglishLang(opts.Lang) {
			def = "No cards"
		}
		renderInlineEmpty(props, def, th, opts, st)
		return
	}

	baseTh := st.themeFor(th)
	chrome := detailChrome()
	variant := "image"
	if v, ok := PropString(props, "variant"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "image", "rank", "overlay":
			variant = strings.ToLower(strings.TrimSpace(v))
		}
	}
	gap := resolveDetailGap(props, "gap", DetailGroupGap)
	peek := DetailCardRailPeek
	if pk, ok := PropFloat(props, "peek"); ok && pk >= 0 {
		peek = clampF(pk, 0, 120)
	}
	explicitW := float32(0)
	if cw, ok := PropFloat(props, "cardWidth"); ok && cw > 0 {
		explicitW = clampF(cw, DetailCardRailMinWidth, DetailCardRailMaxWidth)
	}
	radius := DetailRadiusCard
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = clampF(r, 0, 32)
	}
	aspectVal := float32(4.0 / 3.0)
	if r, _, ok := bar.ParseAspectRatio(props["aspectRatio"]); ok && r > 0 {
		aspectVal = float32(r)
	}
	rowsPerCard := 1
	if rw, ok := PropFloat(props, "rows"); ok && rw >= 1 {
		rowsPerCard = int(clampF(rw, 1, 5))
	}
	selectedID, _ := PropString(props, "selected")
	key, _ := PropString(props, "key")
	clickActionID := n.OnChangeID
	if clickActionID == "" {
		clickActionID = n.OnClickID
	}
	imgBase := copyImageAuthProps(props)
	fallbackW := resolveContainerWidth(opts)

	outer := applySizeProps(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)), props)
	measured := outer.Size()

	rankBadgeColors := func(rankText string, idx int) (fg, bg mygostyle.Color) {
		r := strings.TrimLeft(strings.TrimSpace(rankText), "0")
		if r == "" {
			r = fmt.Sprintf("%d", idx+1)
		}
		switch r {
		case "1":
			return baseTh.Warning, baseTh.WarningSurface
		case "2":
			return baseTh.Accent, baseTh.AccentSurface
		case "3":
			return baseTh.Purple, baseTh.PurpleSurface
		default:
			return st.pal.TextMuted, baseTh.SurfaceSubtle
		}
	}

	outer.Children(func() {
		ui.Dynamic(func() {
			availW := measured.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			cardCount := len(items)
			if hasChildren {
				cardCount = len(n.Children)
			} else if variant == "rank" && rowsPerCard > 1 {
				cardCount = (len(items) + rowsPerCard - 1) / rowsPerCard
			}
			cardW := ComputeCardRailWidth(availW, explicitW, peek, gap, cardCount, variant)

			hScroll := ui.Row().
				ScrollSnap(mygostyle.SnapProximity).
				ScrollbarAxes(true, false).
				Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.MinWidth(0),
					mygostyle.Overflow(mygostyle.ScrollX),
					mygostyle.Gap(gap),
					mygostyle.Align(mygostyle.Stretch),
					mygostyle.Padding(2, 0, 4, 0),
				)
			if key != "" && opts.ScrollState != nil {
				if ss := opts.ScrollState(opts.pageScrollKey("cardrail:" + key)); ss != nil {
					hScroll = hScroll.TrackScroll(ss)
				}
			}

			hScroll.Children(func() {
				if hasChildren {
					childOpts := opts
					childOpts.Width = cardW
					for i, ch := range n.Children {
						ui.Column().
							Key(fmt.Sprintf("cardrail-child-%d", i)).
							Style(
								mygostyle.Width(cardW),
								mygostyle.NoShrink(true),
								mygostyle.SnapAlign(mygostyle.Start),
							).Children(func() {
							renderNodeWith(ch, th, childOpts, st)
						})
					}
					return
				}

				switch variant {
				case "rank":
					for start := 0; start < len(items); start += rowsPerCard {
						end := min(len(items), start+rowsPerCard)
						ui.Column().
							Key(fmt.Sprintf("cardrail-rank-col-%d", start)).
							Style(
								mygostyle.Width(cardW),
								mygostyle.NoShrink(true),
								mygostyle.SnapAlign(mygostyle.Start),
								mygostyle.Background(baseTh.SurfaceCard),
								mygostyle.BorderWidth(1),
								mygostyle.BorderColor(st.pal.Border),
								mygostyle.Radius(radius),
								mygostyle.Padding(8, 10),
								mygostyle.Gap(6),
							).Children(func() {
							for idx := start; idx < end; idx++ {
								idx, it := idx, items[idx]
								isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
								clickable := !it.Disabled && clickActionID != ""
								rankLabel := it.Rank
								if rankLabel == "" {
									rankLabel = fmt.Sprintf("%02d", idx+1)
								}
								rfg, rbg := rankBadgeColors(rankLabel, idx)

								rowAttrs := []mygostyle.Attr{
									mygostyle.Width(mygostyle.Fill),
									mygostyle.MinWidth(0),
									mygostyle.Align(mygostyle.Center),
									mygostyle.Gap(9),
									mygostyle.Padding(5, 6),
									mygostyle.Radius(DetailRadiusControl),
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
									rowAttrs = append(rowAttrs, mygostyle.Opacity(0.45))
								} else if clickable {
									rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
								}

								rowEl := ui.Row().Key("cardrail-rank-" + it.ID).Style(rowAttrs...)
								res := rowEl.Children(func() {
									// Rank badge (01 / 02 / 03 ...)
									ui.Box().Style(
										mygostyle.Width(26),
										mygostyle.Height(22),
										mygostyle.Radius(6),
										mygostyle.Background(rbg),
										mygostyle.Align(mygostyle.Center),
										mygostyle.Justify(mygostyle.Center),
										mygostyle.NoShrink(true),
									).Children(func() {
										ui.Text(rankLabel).Style(
											mygostyle.FontSize(11),
											mygostyle.FontWeight(700),
											mygostyle.FontFeatures("tnum"),
											mygostyle.TextColor(rfg),
											mygostyle.NoWrap(true),
										)
									})

									// Thumbnail or icon box
									if it.Thumb != "" || it.Src != "" {
										imgProps := make(map[string]any, len(imgBase)+7)
										for k, v := range imgBase {
											imgProps[k] = v
										}
										imgProps["key"] = "cardrail-rthumb:" + it.ID
										imgProps["src"] = firstNonEmpty(it.Thumb, it.Src)
										imgProps["width"] = float32(46)
										imgProps["height"] = float32(46)
										imgProps["fit"] = "cover"
										imgProps["radius"] = DetailRadiusItem
										imgProps["borderWidth"] = float32(1)
										imgProps["borderColor"] = "border"
										imgProps["placeholderStatus"] = true
										imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
										ui.Box().Style(mygostyle.Width(46), mygostyle.Height(46), mygostyle.NoShrink(true)).Children(func() {
											renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
										})
									} else if it.Icon != "" {
										icFg, icBg := baseTh.toneColors(it.IconColor)
										ui.Box().Style(
											mygostyle.Width(40), mygostyle.Height(40),
											mygostyle.Radius(DetailRadiusItem),
											mygostyle.Background(icBg),
											mygostyle.Align(mygostyle.Center),
											mygostyle.Justify(mygostyle.Center),
											mygostyle.NoShrink(true),
										).Children(func() {
											if ic := opts.lookupIcon(it.Icon); ic != nil {
												ui.Icon(ic).Style(mygostyle.FontSize(16), mygostyle.TextColor(icFg))
											}
										})
									}

									// Title + subtitle + meta/footer
									ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
										ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).Children(func() {
											tCol := st.pal.Text
											if isSelected {
												tCol = baseTh.Accent
											}
											ui.Text(it.Title).Style(
												mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
												mygostyle.FontSize(DetailFontControl),
												mygostyle.FontWeight(600),
												mygostyle.TextColor(tCol),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
											if it.Badge != "" {
												bt := it.BadgeTone
												if bt == "" {
													bt = "accent"
												}
												bfg, bbg := baseTh.toneColors(bt)
												ui.Row().Style(mygostyle.Padding(1, 5), mygostyle.Radius(DetailRadiusPill), mygostyle.Background(bbg), mygostyle.NoShrink(true)).Children(func() {
													ui.Text(it.Badge).Style(mygostyle.FontSize(9.5), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
												})
											}
										})
										if sub := firstNonEmpty(it.Subtitle, it.Caption); sub != "" {
											ui.Text(sub).Style(
												mygostyle.FontSize(DetailFontLabel),
												mygostyle.TextColor(st.pal.TextMuted),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										}
										if meta := firstNonEmpty(it.Meta, it.Footer, it.Trailing, it.Value); meta != "" {
											ui.Text(meta).Style(
												mygostyle.FontSize(10.5),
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
									res.OnClick(func() { opts.fireActionArg(clickActionID, id) })
								}
								if idx < end-1 {
									ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(st.pal.Border))
								}
							}
						})
					}

				case "overlay":
					imgH := clampF(float32(math.Round(float64(cardW/aspectVal))), 110, 240)
					for _, it := range items {
						it := it
						isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
						clickable := !it.Disabled && clickActionID != ""
						borderCol := st.pal.Border
						borderW := float32(1)
						bg := baseTh.SurfaceCard
						if isSelected {
							borderCol = baseTh.Accent
							borderW = 1.5
							bg = baseTh.AccentSurface
						}
						cardAttrs := []mygostyle.Attr{
							mygostyle.Width(cardW),
							mygostyle.NoShrink(true),
							mygostyle.SnapAlign(mygostyle.Start),
							mygostyle.Direction(mygostyle.Vertical),
							mygostyle.Background(bg),
							mygostyle.BorderWidth(borderW),
							mygostyle.BorderColor(borderCol),
							mygostyle.Radius(radius),
							mygostyle.Overflow(mygostyle.Clip),
						}
						if it.Disabled {
							cardAttrs = append(cardAttrs, mygostyle.Opacity(0.45))
						} else if clickable {
							cardAttrs = append(cardAttrs,
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.BorderColor(baseTh.Accent)),
							)
						}

						cardEl := ui.Column().Key("cardrail-overlay-" + it.ID).Style(cardAttrs...)
						res := cardEl.Children(func() {
							ui.Box().Style(
								mygostyle.Width(mygostyle.Fill),
								mygostyle.Height(imgH),
								mygostyle.Background(chrome.StageBG),
								mygostyle.Overflow(mygostyle.Clip),
							).Children(func() {
								if it.Thumb != "" || it.Src != "" {
									imgProps := make(map[string]any, len(imgBase)+7)
									for k, v := range imgBase {
										imgProps[k] = v
									}
									imgProps["key"] = "cardrail-ovimg:" + it.ID
									imgProps["src"] = firstNonEmpty(it.Thumb, it.Src)
									imgProps["fillWidth"] = true
									imgProps["height"] = imgH
									imgProps["fit"] = "cover"
									imgProps["radius"] = float32(0)
									imgProps["placeholderStatus"] = true
									imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
									renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
								}
								// Dark gradient scrim ensuring high-contrast overlaid text in Light & Dark modes.
								ui.Box().Style(
									mygostyle.Position(mygostyle.Absolute),
									mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0),
									ui.GradientFill(ui.LinearGradient{
										Angle: 180,
										Stops: []ui.GradientStop{
											{Color: mygostyle.RGBA(10, 12, 16, 0.12), At: 0},
											{Color: mygostyle.RGBA(10, 12, 16, 0.34), At: 0.45},
											{Color: mygostyle.RGBA(10, 12, 16, 0.84), At: 1},
										},
									}),
								)
								if it.Badge != "" {
									ui.Row().Style(
										mygostyle.Position(mygostyle.Absolute),
										mygostyle.Top(8), mygostyle.Right(8),
										mygostyle.Padding(2, 7),
										mygostyle.Radius(DetailRadiusPill),
										mygostyle.Background(chrome.OverlayStrong),
										mygostyle.BorderWidth(1),
										mygostyle.BorderColor(chrome.OverlayBorder),
									).Children(func() {
										ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
									})
								}
								if it.OverlayTitle != "" || it.OverlaySubtitle != "" {
									ui.Column().Style(
										mygostyle.Position(mygostyle.Absolute),
										mygostyle.Left(10), mygostyle.Right(10), mygostyle.Bottom(10),
										mygostyle.Gap(2),
									).Children(func() {
										if it.OverlayTitle != "" {
											ui.Text(it.OverlayTitle).Style(
												mygostyle.FontSize(22),
												mygostyle.FontWeight(700),
												mygostyle.FontFeatures("tnum"),
												mygostyle.TextColor(chrome.Text),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										}
										if it.OverlaySubtitle != "" {
											ui.Text(it.OverlaySubtitle).Style(
												mygostyle.FontSize(DetailFontLabel),
												mygostyle.FontWeight(500),
												mygostyle.TextColor(chrome.TextPrimary),
												mygostyle.SingleLine(true),
												mygostyle.Ellipsis("…"),
											)
										}
									})
								}
							})

							ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Padding(9, 10), mygostyle.Gap(5)).Children(func() {
								ui.Text(it.Title).Style(
									mygostyle.FontSize(DetailFontControl),
									mygostyle.FontWeight(600),
									mygostyle.TextColor(st.pal.Text),
									mygostyle.SingleLine(true),
									mygostyle.Ellipsis("…"),
								)
								if len(it.Tags) > 0 {
									ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(4), mygostyle.Wrap(true)).Children(func() {
										limit := min(len(it.Tags), 3)
										for _, tag := range it.Tags[:limit] {
											ui.Row().Style(
												mygostyle.Padding(2, 6),
												mygostyle.Radius(DetailRadiusPill),
												mygostyle.Background(baseTh.SurfaceSubtle),
											).Children(func() {
												ui.Text(tag).Style(
													mygostyle.FontSize(10),
													mygostyle.FontWeight(500),
													mygostyle.TextColor(st.pal.TextMuted),
													mygostyle.NoWrap(true),
												)
											})
										}
									})
								} else if sub := firstNonEmpty(it.Subtitle, it.Footer); sub != "" {
									ui.Text(sub).Style(
										mygostyle.FontSize(DetailFontLabel),
										mygostyle.TextColor(st.pal.TextMuted),
										mygostyle.SingleLine(true),
										mygostyle.Ellipsis("…"),
									)
								}
							})
						})
						if clickable {
							id := it.ID
							res.OnClick(func() { opts.fireActionArg(clickActionID, id) })
						}
					}

				default: // "image"
					imgH := clampF(float32(math.Round(float64(cardW/aspectVal))), 88, 220)
					for _, it := range items {
						it := it
						isSelected := it.Active || (selectedID != "" && it.ID == selectedID)
						clickable := !it.Disabled && clickActionID != ""
						borderCol := st.pal.Border
						borderW := float32(1)
						bg := baseTh.SurfaceCard
						if isSelected {
							borderCol = baseTh.Accent
							borderW = 1.5
							bg = baseTh.AccentSurface
						}
						cardAttrs := []mygostyle.Attr{
							mygostyle.Width(cardW),
							mygostyle.NoShrink(true),
							mygostyle.SnapAlign(mygostyle.Start),
							mygostyle.Direction(mygostyle.Vertical),
							mygostyle.Background(bg),
							mygostyle.BorderWidth(borderW),
							mygostyle.BorderColor(borderCol),
							mygostyle.Radius(radius),
							mygostyle.Overflow(mygostyle.Clip),
						}
						if it.Disabled {
							cardAttrs = append(cardAttrs, mygostyle.Opacity(0.45))
						} else if clickable {
							cardAttrs = append(cardAttrs,
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.BorderColor(baseTh.Accent)),
							)
						}

						cardEl := ui.Column().Key("cardrail-img-" + it.ID).Style(cardAttrs...)
						res := cardEl.Children(func() {
							if it.Thumb != "" || it.Src != "" {
								ui.Box().Style(
									mygostyle.Width(mygostyle.Fill),
									mygostyle.Height(imgH),
									mygostyle.Background(chrome.StageBG),
									mygostyle.Overflow(mygostyle.Clip),
								).Children(func() {
									imgProps := make(map[string]any, len(imgBase)+7)
									for k, v := range imgBase {
										imgProps[k] = v
									}
									imgProps["key"] = "cardrail-im:" + it.ID
									imgProps["src"] = firstNonEmpty(it.Thumb, it.Src)
									imgProps["fillWidth"] = true
									imgProps["height"] = imgH
									imgProps["fit"] = "cover"
									imgProps["radius"] = float32(0)
									imgProps["placeholderStatus"] = true
									imgProps["alt"] = firstNonEmpty(it.Alt, it.Title)
									renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)

									if it.Rank != "" {
										ui.Row().Style(
											mygostyle.Position(mygostyle.Absolute),
											mygostyle.Top(8), mygostyle.Left(8),
											mygostyle.Padding(2, 7),
											mygostyle.Radius(6),
											mygostyle.Background(chrome.OverlayStrong),
										).Children(func() {
											ui.Text(it.Rank).Style(
												mygostyle.FontSize(10.5),
												mygostyle.FontWeight(700),
												mygostyle.FontFeatures("tnum"),
												mygostyle.TextColor(chrome.Text),
												mygostyle.NoWrap(true),
											)
										})
									}
									if it.Badge != "" {
										ui.Row().Style(
											mygostyle.Position(mygostyle.Absolute),
											mygostyle.Top(8), mygostyle.Right(8),
											mygostyle.Padding(2, 7),
											mygostyle.Radius(DetailRadiusPill),
											mygostyle.Background(chrome.OverlayStrong),
											mygostyle.BorderWidth(1),
											mygostyle.BorderColor(chrome.OverlayBorder),
										).Children(func() {
											ui.Text(it.Badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
										})
									}
								})
							}
							ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Padding(9, 11), mygostyle.Gap(3)).Children(func() {
								ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
									ui.Text(it.Title).Style(
										mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0),
										mygostyle.FontSize(DetailFontControl),
										mygostyle.FontWeight(600),
										mygostyle.TextColor(st.pal.Text),
										mygostyle.SingleLine(true),
										mygostyle.Ellipsis("…"),
									)
									if trailing := firstNonEmpty(it.Trailing, it.Value); trailing != "" {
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
								if sub := firstNonEmpty(it.Subtitle, it.Caption, it.Description); sub != "" {
									ui.Text(sub).Style(
										mygostyle.FontSize(DetailFontCaption),
										mygostyle.TextColor(st.pal.TextMuted),
										mygostyle.SingleLine(true),
										mygostyle.Ellipsis("…"),
									)
								}
								if foot := firstNonEmpty(it.Footer, it.Meta); foot != "" {
									ui.Text(foot).Style(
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
							res.OnClick(func() { opts.fireActionArg(clickActionID, id) })
						}
					}
				}
			})
		})
	})
}
