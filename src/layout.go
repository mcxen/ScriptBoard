package main

import (
	"math"
	"slices"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// The home page lays its cards on a grid: 12 columns on a wide window, 6 on a
// middling one, and one on a phone, where every card is a row of its own. A
// card's box is kept on the 12-column grid, so that a layout keeps its shape
// as the window is resized. A row takes the cards that fit it in order; non-last
// rows expand their last card across any trailing gap, while the bottom row
// preserves each card's own span so trailing cards remain freely resizable.

const gridCols = 12

// gridSpans are the widths of the size menu's four sizes on the 12-column
// grid: small, medium, large and wide.
var gridSpans = [5]int{3, 4, 8, 12, 2}

// heightStep is the step a card's height snaps to when it is resized.
const heightStep = 16

// heightSnapThreshold is how close a dragged card's height must be to a sibling
// card's rendered height before snapping directly to match it.
const heightSnapThreshold = 10

// minCardHeight is the least a card can be resized to, in DIPs at scale 1.
const minCardHeight = 96

// sizeNames are the names of the size menu's sizes.
func sizeNames() []string { return []string{tr("小"), tr("中"), tr("大"), tr("宽"), tr("迷你")} }

// colsFor is how many columns the home page has at a width.
func colsFor(width float32, compact bool) int {
	switch {
	case compact:
		// A phone shows two columns: small, medium and mini cards take one each,
		// large and wide cards the whole row.
		return 2
	case width < 520:
		return 1
	case width < 900:
		return 6
	}
	return gridCols
}

// toCols is a span on the 12-column grid, as the columns of a page with cols.
// On a narrower page a card keeps at least half the row, so that its title
// still fits.
func toCols(span, cols int) int {
	n := int(math.Ceil(float64(span*cols) / gridCols))
	if cols < gridCols {
		n = max(n, cols/2)
	}
	return min(max(n, 1), cols)
}

// fromCols is a span of a page's columns, on the 12-column grid.
func fromCols(span, cols int) int {
	n := int(math.Round(float64(span*gridCols) / float64(cols)))
	return min(max(n, 1), gridCols)
}

// boxOf prefers this view's preset. Older overview layouts can also specify
// a medium box or a named size; these do not affect other views or presets.
func (a *app) boxOf(id string) store.CardBox {
	v := a.activeHomeView()
	h := a.set.Components[id].Home
	if v != nil {
		if b := h.Views[v.ID].Boxes[sizePresetKey(a.cardSize)]; b.Span >= 1 && b.Height > 0 {
			return b
		}
	}
	if (v == nil || v.All) && a.cardSize == 1 {
		if b := h.Box; b != nil && b.Span >= 1 && b.Height > 0 {
			return *b
		}
		if n := h.Size; n != nil && *n >= 0 && *n <= sizeMini {
			return store.CardBox{Span: gridSpans[*n], Height: cardSizes[*n][1]}
		}
	}
	if a.cardSize == 1 {
		// A plugin's default size, when the user has not chosen one.
		if sc, ok := a.store.Script(id); ok && sc.Size != "" {
			if i := sizeIndex(sc.Size); i >= 0 {
				return store.CardBox{Span: gridSpans[i], Height: cardSizes[i][1]}
			}
		}
	}
	size := clampSizePreset(a.cardSize)
	return store.CardBox{Span: gridSpans[size], Height: cardSizes[size][1]}
}

func (a *app) setCardBoxForActivePreset(id string, box store.CardBox) {
	preset := sizePresetKey(a.cardSize)
	v := a.activeHomeView()
	sc := a.configScript(id)
	a.prepareHomeConfig(&a.set, sc)
	a.set.UpdateComponent(sc, func(c *store.ComponentConfig) {
		if (v == nil || v.All) && a.cardSize == 1 {
			c.Home.Box = &box
			if v != nil {
				// A migrated medium preset may have overridden the old overview
				// fallback. A new edit replaces it, without writing the box twice.
				delete(c.Home.Views[v.ID].Boxes, preset)
			}
			return
		}
		if v == nil {
			return
		}
		if c.Home.Views == nil {
			c.Home.Views = map[string]store.HomeViewPlacement{}
		}
		entry := c.Home.Views[v.ID]
		if entry.Boxes == nil {
			entry.Boxes = map[string]store.CardBox{}
		}
		entry.Boxes[preset] = box
		c.Home.Views[v.ID] = entry
	})
}

// homeCardContextMenu mounts a card's right-click menu in the keyed For-row's
// stable owner with the persistent slot as its target, so background bumps
// (data refresh, surface toggles, canvas edits) never close or displace it.
func (a *app) homeCardContextMenu(id string, slot ui.Element) {
	open := a.cardMenuOpen(id)
	openSig := a.contextMenuSignal("home-card:"+id, open)
	ui.ContextMenuBase(slot, openSig).Popup(func(panel ui.Element) {
		ui.Dynamic(func() {
			a.trackUI()
			sc, ok := a.store.Script(id)
			if !ok {
				return
			}
			closeMenu := func() { openSig.Set(false) }
			if sc.IsBar() {
				paperPopoverPanel(pal(), panel, 180).Children(func() {
					a.renderBarCardMenuItems(sc, closeMenu)
				})
				return
			}
			m := a.presentComponent(sc, componentWindowRequest{Surface: "home"})
			meta, st := m.Meta, m.Run
			if st == nil {
				return
			}
			var viewRes engine.Result
			compSpec := engine.WidgetSpec{}
			if st.err == nil && !st.loading {
				if comp, res, _ := resolveComponent(st.res, a.styles[sc.ID]); comp != nil {
					viewRes, compSpec = res, comp.Spec()
				}
			}
			p := pal()
			paperPopoverPanel(p, panel, 184).Children(func() {
				a.renderCardMenuItems(sc, meta, st, viewRes, compSpec, closeMenu)
			})
		})
	})
}

// sizeMini is the smallest card: only its number, no title and no curve.
const sizeMini = 4

// classOf is what a card shows, by its box: the headline alone, a curve under
// it, a chart, or a strip of chart across a wide card.
func classOf(b store.CardBox) int {
	switch {
	case b.Height < 120:
		return sizeMini
	case b.Height < 170:
		return 0
	case b.Span >= gridCols && b.Height < 300:
		return 3
	case b.Span >= 8 && b.Height >= 300:
		return 2
	}
	return 1
}

// sizeIndex is the size menu's index of a size name, or -1 for an unknown name.
func sizeIndex(name string) int {
	for i, n := range []string{"small", "medium", "large", "wide", "mini"} {
		if n == name {
			return i
		}
	}
	return -1
}

// setSize gives a card one of the size menu's sizes within the active S/M/L preset.
func (a *app) setSize(id string, size int) {
	a.setCardBoxForActivePreset(id, store.CardBox{Span: gridSpans[size], Height: cardSizes[size][1]})
	a.persistSettings()
}

// setAllSizes gives every card the same size again in the chosen preset, and
// forgets custom sizes recorded for it.
func (a *app) setAllSizes(size int) {
	size = clampSizePreset(size)
	a.cardSize = size
	v := a.activeHomeView()
	if v != nil {
		layout := a.set.ViewLayout(*v)
		layout.SizeMode = size
		delete(layout.SizeBoxes, sizePresetKey(size))
		a.set.SetViewLayout(layout)
	}
	if (v == nil || v.All) && size == 1 {
		for id, c := range a.set.Components {
			if c.Home.Box != nil || c.Home.Size != nil {
				a.set.UpdateComponent(a.configScript(id), func(c *store.ComponentConfig) {
					c.Home.Box, c.Home.Size = nil, nil
				})
			}
		}
	}
	a.persistSettings()
}

// orderedHome is the scripts in the order the user arranged the home cards;
// cards not arranged yet follow, in the order of the scripts.
func (a *app) orderedHome(scripts []store.Script) []store.Script {
	order := a.set.HomeOrder()
	if v := a.activeHomeView(); v != nil && v.All && len(order) == 0 {
		order = a.set.ViewLayout(*v).Order
	}
	if len(order) == 0 {
		hasPos := false
		for _, sc := range scripts {
			if sc.Position > 0 {
				hasPos = true
				break
			}
		}
		if !hasPos {
			return scripts
		}
	}
	pos := make(map[string]int, len(order))
	for i, id := range order {
		pos[id] = i
	}
	type keyed struct {
		sc store.Script
		k  int
	}
	ks := make([]keyed, len(scripts))
	for i, sc := range scripts {
		k := len(order) + i
		if p, ok := pos[sc.ID]; ok {
			k = p
		}
		ks[i] = keyed{sc, k}
	}
	sort.SliceStable(ks, func(i, j int) bool { return ks[i].k < ks[j].k })
	out := make([]store.Script, len(ks))
	for i := range ks {
		out[i] = ks[i].sc
	}
	// A plugin that names a home position, and that the user has not arranged,
	// goes to that place: the first of them first.
	var placed []store.Script
	for _, sc := range out {
		if _, arranged := pos[sc.ID]; !arranged && sc.Position > 0 {
			placed = append(placed, sc)
		}
	}
	sort.SliceStable(placed, func(i, j int) bool { return placed[i].Position < placed[j].Position })
	for _, sc := range placed {
		rest := out[:0:0]
		for _, o := range out {
			if o.ID != sc.ID {
				rest = append(rest, o)
			}
		}
		at := min(sc.Position-1, len(rest))
		out = append(rest[:at:at], append([]store.Script{sc}, rest[at:]...)...)
	}
	return out
}

// placed is a home card with the columns it takes on the page.
type placed struct {
	sc   store.Script
	box  store.CardBox
	span int
}

// packRows lays the cards in rows of cols columns, in order. Non-last rows give
// their last card any columns left by a wrapped card so full rows align cleanly,
// while the bottom row keeps each card's own span so trailing cards can be
// resized to any width.
func packRows(items []placed, cols int) [][]placed {
	var rows [][]placed
	var cur []placed
	used := 0
	for _, it := range items {
		it.span = toCols(it.box.Span, cols)
		if used+it.span > cols && len(cur) > 0 {
			rows = append(rows, cur)
			cur, used = nil, 0
		}
		cur = append(cur, it)
		used += it.span
	}
	if len(cur) > 0 {
		rows = append(rows, cur)
	}
	for i := 0; i < len(rows)-1; i++ {
		r := rows[i]
		sum := 0
		for _, it := range r {
			sum += it.span
		}
		r[len(r)-1].span += cols - sum
	}
	return rows
}

// gridGap returns the spacing between home cards: slightly tighter on a compact
// 2-column phone grid so narrow cards keep room for their contents.
func (a *app) gridGap() float32 {
	if a.compact {
		return 12
	}
	return cardGap
}

// homeGrid draws the cards in a single wrapping row using keyed ui.For rows so
// active corner resize drags and drag-reorder preserve handle identity across
// reactive updates and row wrapping.
func (a *app) homeGrid(c *ui.Context) {
	p := pal()
	_ = p
	ui.Row().Style(
		s.Wrap(true),
		s.Dynamic(func() s.Attr {
			_ = skinSig.Get()
			return s.Gap(a.gridGap())
		}),
		s.Align(s.Start),
	).Children(func() {
		ui.For(func() []string {
			a.trackUI()
			_, ids := a.homeLayoutItems(c)
			return ids
		}, func(id string) string { return id }, func(id string) {
			a.homeCardSlot(c, id)
		})
	})
}

type homeCardGeom struct {
	sc   store.Script
	box  store.CardBox
	span int
	w    float32
}

type homeLayoutCache struct {
	valid      bool
	rev        uint64
	width      float32
	height     float32
	compact    bool
	editing    bool
	scale      float32
	gap        float32
	activeView string
	cardSize   int
	contentW   string
	storeRev   uint64
	rows       [][]placed
	ids        []string
	byID       map[string]homeCardGeom
}

func (a *app) homeLayoutItems(c *ui.Context) ([][]placed, []string) {
	if c != nil {
		if sz := c.Size().Get(); sz.Width > 0 {
			a.width, a.height = sz.Width, sz.Height
		}
	}
	gap := a.gridGap()
	scScale := a.scale()
	rev := uint64(0)
	if a.rev != nil {
		rev = a.rev.Peek()
	}
	storeRev := a.store.Revision()
	if a.rz == nil && a.homeLayout.valid &&
		a.homeLayout.rev == rev &&
		a.homeLayout.width == a.width &&
		a.homeLayout.height == a.height &&
		a.homeLayout.compact == a.compact &&
		a.homeLayout.editing == a.editing &&
		a.homeLayout.scale == scScale &&
		a.homeLayout.gap == gap &&
		a.homeLayout.activeView == a.set.ActiveHomeView &&
		a.homeLayout.cardSize == a.cardSize &&
		a.homeLayout.contentW == a.set.ContentWidth &&
		a.homeLayout.storeRev == storeRev {
		return a.homeLayout.rows, a.homeLayout.ids
	}

	scripts := a.activeHomeScripts()
	cols := colsFor(a.contentW(), a.compact)
	rawUnit := (a.contentW() - gap*float32(cols-1)) / float32(cols)
	unit := float32(math.Floor(float64(rawUnit)*100)) / 100
	a.cols = cols
	a.unit = unit
	items := make([]placed, 0, len(scripts))
	ids := make([]string, 0, len(scripts))
	for _, sc := range scripts {
		ids = append(ids, sc.ID)
		items = append(items, placed{sc: sc, box: a.boxOf(sc.ID)})
	}
	a.homeIDs = ids
	rows := packRows(items, cols)
	byID := make(map[string]homeCardGeom, len(scripts))
	for _, row := range rows {
		for _, it := range row {
			w := unit*float32(it.span) + gap*float32(it.span-1)
			byID[it.sc.ID] = homeCardGeom{sc: it.sc, box: it.box, span: it.span, w: w}
		}
	}
	a.homeLayout = homeLayoutCache{
		valid:      a.rz == nil,
		rev:        rev,
		width:      a.width,
		height:     a.height,
		compact:    a.compact,
		editing:    a.editing,
		scale:      scScale,
		gap:        gap,
		activeView: a.set.ActiveHomeView,
		cardSize:   a.cardSize,
		contentW:   a.set.ContentWidth,
		storeRev:   storeRev,
		rows:       rows,
		ids:        ids,
		byID:       byID,
	}
	return rows, ids
}

func (a *app) homeCardGeometry(c *ui.Context, id string) (store.Script, store.CardBox, int, float32, bool) {
	_, _ = a.homeLayoutItems(c)
	if g, ok := a.homeLayout.byID[id]; ok {
		return g.sc, g.box, g.span, g.w, true
	}
	return store.Script{}, store.CardBox{}, 0, 0, false
}

// Rebuild retained native cards on their own snapshot or presentation
// changes. A global UI tick still updates layout and legacy script controls,
// but does not remount every independent SBA tree.
type homeCardPaint struct {
	geom                                         homeCardGeom
	item, global                                 uint64
	skin, mode, accent, lang                     string
	scale                                        float32
	editing, resizing, offline, dark, more, menu bool
	placement                                    store.BarPlacement
	refresh                                      refreshState
}

func (a *app) homeCardPaint(c *ui.Context, id string) homeCardPaint {
	a.trackUI()
	sc, b, span, w, ok := a.homeCardGeometry(c, id)
	if !ok {
		return homeCardPaint{}
	}
	k := homeCardPaint{geom: homeCardGeom{sc, b, span, w}}
	if !sc.IsBar() {
		return k
	}
	k.item, k.global = a.ensureBarItemRev(id).Get(), a.ensureBarRev().Get()
	k.skin, k.mode, k.accent, k.lang = skinSig.Get(), themeModeSig.Get(), accentSig.Get(), langSig.Get()
	k.scale, k.editing, k.resizing = a.scale(), a.editing, a.rz != nil && a.rz.id == id
	k.offline, k.dark = a.set.Offline, a.effectiveDark()
	k.placement, k.refresh = a.barPlacement(id), a.refreshStateOf(id)
	k.more, k.menu = *a.cardMenuOpen("more:" + id), *a.cardMenuOpen(id)
	return k
}

func (a *app) homeCardSlot(c *ui.Context, id string) {
	slot := ui.Box().Style(
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			a.trackUI()
			_, _, _, w, ok := a.homeCardGeometry(c, id)
			if !ok {
				return s.Width(0)
			}
			return s.Width(w)
		}),
		s.Dynamic(func() s.Attr {
			a.trackUI()
			_, b, _, _, ok := a.homeCardGeometry(c, id)
			if !ok {
				return s.MinHeight(0)
			}
			return s.MinHeight(b.Height * a.scale())
		}),
	)
	slot.Children(func() {
		ui.DynamicOn(func() homeCardPaint { return a.homeCardPaint(c, id) }, func(k homeCardPaint) {
			g := k.geom
			if g.sc.ID == "" {
				return
			}
			if g.sc.IsBar() {
				a.card(g.sc, g.box, g.span, g.w)
				return
			}
			ui.Dynamic(func() { a.trackUI(); a.card(g.sc, g.box, g.span, g.w) })
		})
		ui.DynamicOn(func() bool {
			a.trackUI()
			_, _, _, _, ok := a.homeCardGeometry(c, id)
			return ok && a.editing && !a.compact
		}, func(show bool) {
			if !show {
				return
			}
			a.resizeHandle(c, id)
		})
	})
	a.homeCardContextMenu(id, slot)
}

// cardRef is what a card carries while it is dragged to a new place.
type cardRef struct{ id string }

// resize is a card being resized by its corner: where it was when the drag
// began, and how far the corner has moved since.
type resize struct {
	id             string
	span           int
	height         float32
	startX, startY float32
	dx, dy         float32
}

func (a *app) recordCardRenderedH(id string, h float32) {
	if id == "" || h <= 0 {
		return
	}
	if a.cardRenderedH == nil {
		a.cardRenderedH = map[string]float32{}
	}
	a.cardRenderedH[id] = h
}

// resizeGripSVG is a minimal open-source dashboard corner grip (L-arc, no arrow box).
var resizeGripSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M13 7.5V11a2 2 0 0 1-2 2H7.5"/><path d="M13 4.5L4.5 13" stroke-opacity="0.45" stroke-width="1.4"/></svg>`))

func applyEditCardBorder(el ui.Element, p palette, resizing bool) {
	if resizing {
		el.Style(s.BorderWidth(2), s.BorderColor(p.accent), s.BorderStyle(s.Dashed))
		return
	}
	el.Style(
		s.BorderWidth(1), s.BorderColor(p.muted.Alpha(0.6)), s.BorderStyle(s.Dashed),
		s.Hover(s.BorderColor(p.accent.Alpha(0.85))),
	)
}

// resizeHandle is the corner a card is resized by in edit mode.
func (a *app) resizeHandle(c *ui.Context, id string) {
	p := pal()
	h := ui.Row().Key("resize:"+id).
		Style(
			s.Position(s.Absolute), s.Right(3), s.Bottom(3),
			s.Width(18), s.Height(18),
			s.Align(s.End), s.Justify(s.End), s.Padding(0, 2, 2, 0),
			s.Cursor(s.CursorResizeNWSE),
		).
		Label("resize:" + id).Group()
	h.Children(func() {
		ui.Icon(resizeGripSVG).Style(
			s.FontSize(12),
			s.Dynamic(func() s.Attr {
				a.trackUI()
				if a.rz != nil && a.rz.id == id {
					return s.TextColor(p.accent)
				}
				return s.TextColor(p.muted.Alpha(0.75))
			}),
			s.GroupHover(s.TextColor(p.accent)),
		).PassThrough(true)
	})
	h.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			_, b, span, _, ok := a.homeCardGeometry(c, id)
			if !ok {
				return
			}
			startH := a.cardRenderedH[id]
			if startH <= 0 {
				startH = b.Height
			}
			a.rz = &resize{
				id:     id,
				span:   span,
				height: startH,
				startX: ev.Window.X,
				startY: ev.Window.Y,
			}
			a.bump()
		case ui.PointerMove:
			if a.rz == nil || a.rz.id != id {
				return
			}
			a.rz.dx = ev.Window.X - a.rz.startX
			a.rz.dy = ev.Window.Y - a.rz.startY
			a.applyResize()
			a.bump()
		case ui.PointerRelease, ui.PointerCancel:
			if a.rz != nil && a.rz.id == id {
				a.rz = nil
				a.persistSettings()
				a.bump()
			}
		}
	})
}

func snapCardHeight(rawH float32, selfID string, rendered map[string]float32) float32 {
	bestDist := float32(heightSnapThreshold) + 0.01
	var bestSibling float32
	for id, sh := range rendered {
		if id == selfID || sh < minCardHeight {
			continue
		}
		d := float32(math.Abs(float64(rawH - sh)))
		if d <= heightSnapThreshold && d < bestDist {
			bestDist = d
			bestSibling = sh
		}
	}
	if bestSibling > 0 {
		return max(minCardHeight, float32(math.Round(float64(bestSibling))))
	}
	return max(minCardHeight, float32(math.Round(float64(rawH)/heightStep))*heightStep)
}

// applyResize puts the card at the width and height its corner has been
// dragged to. The width snaps to the nearest span of columns, the height snaps
// to nearby sibling card heights or heightStep. The change is kept when the drag ends.
func (a *app) applyResize() {
	r := a.rz
	gap := a.gridGap()
	startPx := a.unit*float32(r.span) + gap*float32(r.span-1)
	target := startPx + r.dx
	span := int(math.Round(float64((target + gap) / (a.unit + gap))))
	span = min(max(span, 1), a.cols)
	h := a.boxOf(r.id).Height
	if math.Abs(float64(r.dy)) >= 1 || h <= 0 {
		rawH := max(minCardHeight, r.height+r.dy/a.scale())
		h = snapCardHeight(rawH, r.id, a.cardRenderedH)
	}
	a.setCardBoxForActivePreset(r.id, store.CardBox{Span: fromCols(span, a.cols), Height: h})
}

// moveCard puts the card from where the home page shows it before the card to.
func (a *app) moveCard(from, to string) {
	order := make([]string, 0, len(a.homeIDs))
	for _, id := range a.homeIDs {
		if id != from {
			order = append(order, id)
		}
	}
	at := slices.Index(order, to)
	if at < 0 {
		return
	}
	reordered := slices.Insert(order, at, from)
	for _, id := range reordered {
		if _, ok := a.set.Components[id]; !ok {
			a.prepareHomeConfig(&a.set, a.configScript(id))
		}
	}
	if v := a.activeHomeView(); v != nil && !v.All {
		layout := a.set.ViewLayout(*v)
		layout.Scripts = mergeVisibleHomeOrder(layout.Scripts, reordered)
		a.set.SetViewLayout(layout)
	} else {
		previous := a.set.HomeOrder()
		if len(previous) == 0 && v != nil {
			previous = a.set.ViewLayout(*v).Order
		}
		a.set.SetHomeOrder(mergeVisibleHomeOrder(previous, reordered))
	}
	a.persistSettings()
}

// Reorder only visible cards. Leave unavailable or paused members in their
// existing slots so moving a neighbor does not erase their saved layout.
func mergeVisibleHomeOrder(previous, visible []string) []string {
	shown := make(map[string]bool, len(visible))
	for _, id := range visible {
		shown[id] = true
	}
	result := make([]string, 0, len(previous)+len(visible))
	i := 0
	for _, id := range previous {
		if shown[id] {
			result = append(result, visible[i])
			i++
		} else {
			result = append(result, id)
		}
	}
	return append(result, visible[i:]...)
}
