package main

import (
	"math"
	"slices"
	"sort"

	"github.com/egoist/mygo/ui"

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

// boxOf is the box of a home card: its remembered box in the active S/M/L
// preset, else legacy CardBoxes/CardSizes on Overview, else plugin/default size.
func (a *app) boxOf(id string) store.CardBox {
	preset := sizePresetKey(a.cardSize)
	v := a.activeHomeView()
	if v != nil && v.SizeBoxes != nil {
		if b, ok := v.SizeBoxes[preset][id]; ok && b.Span >= 1 && b.Height > 0 {
			return b
		}
	}
	if (v == nil || v.All) && a.cardSize == 1 {
		if b, ok := a.set.CardBoxes[id]; ok && b.Span >= 1 && b.Height > 0 {
			return b
		}
		if n, ok := a.set.CardSizes[id]; ok && n >= 0 && n <= sizeMini {
			return store.CardBox{Span: gridSpans[n], Height: cardSizes[n][1]}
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
	idx := a.activeHomeViewIndex()
	isAll := idx < 0 || a.set.HomeViews[idx].All
	if idx >= 0 {
		v := &a.set.HomeViews[idx]
		if v.SizeBoxes == nil {
			v.SizeBoxes = map[string]map[string]store.CardBox{}
		}
		if v.SizeBoxes[preset] == nil {
			v.SizeBoxes[preset] = map[string]store.CardBox{}
		}
		v.SizeBoxes[preset][id] = box
	}
	if isAll && a.cardSize == 1 {
		if a.set.CardBoxes == nil {
			a.set.CardBoxes = map[string]store.CardBox{}
		}
		a.set.CardBoxes[id] = box
	}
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
	idx := a.activeHomeViewIndex()
	isAll := idx < 0 || a.set.HomeViews[idx].All
	if idx >= 0 {
		v := &a.set.HomeViews[idx]
		v.SizeMode = size
		if v.SizeBoxes != nil {
			delete(v.SizeBoxes, sizePresetKey(size))
		}
	}
	if isAll {
		a.set.CardSizes = nil
		a.set.CardBoxes = nil
	}
	a.persistSettings()
}

// orderedHome is the scripts in the order the user arranged the home cards;
// cards not arranged yet follow, in the order of the scripts.
func (a *app) orderedHome(scripts []store.Script) []store.Script {
	order := a.set.CardOrder
	if v := a.activeHomeView(); v != nil && v.All && len(order) == 0 && len(v.Order) > 0 {
		order = v.Order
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

// homeGrid draws the cards in a single wrapping row whose widths are computed
// by packRows so each row fills the full content width. Keeping every card as a
// keyed direct child of one row preserves element identity (and active corner
// resize drags) even when a card wraps onto another line while being resized.
func (a *app) homeGrid(c *ui.Context, items []placed) {
	gap := a.gridGap()
	rawUnit := (a.contentW() - gap*float32(a.cols-1)) / float32(a.cols)
	a.unit = float32(math.Floor(float64(rawUnit)*100)) / 100
	ui.Row(c).Wrap().Gap(gap).AlignItems(ui.Start).Children(func() {
		for _, row := range packRows(items, a.cols) {
			for _, it := range row {
				w := a.unit*float32(it.span) + gap*float32(it.span-1)
				a.card(c.Key("card:"+it.sc.ID), it.sc, it.box, it.span, w)
			}
		}
	})
}

// cardRef is what a card carries while it is dragged to a new place.
type cardRef struct{ id string }

// resize is a card being resized by its corner: where it was when the drag
// began, and how far the corner has moved since.
type resize struct {
	id     string
	span   int
	height float32
	dx, dy float32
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
		el.Border(2, p.accent).BorderStyle(ui.BorderDashed)
		return
	}
	if el.Hovered() {
		el.Border(1, p.accent.Alpha(0.85)).BorderStyle(ui.BorderDashed)
		return
	}
	el.Border(1, p.muted.Alpha(0.6)).BorderStyle(ui.BorderDashed)
}

// resizeHandle is the corner a card is resized by in edit mode. It renders as
// a subtle corner grip tucked inside the bottom-right corner without an ugly
// boxed arrow button, while keeping a stable key across size classes.
func (a *app) resizeHandle(c *ui.Context, id string, span int, b store.CardBox, actualH float32) {
	p := pal(c)
	active := a.rz != nil && a.rz.id == id
	h := ui.Row(c.Key("resize:"+id)).
		Absolute().Right(3).Bottom(3).
		Size(18, 18).
		AlignItems(ui.End).Justify(ui.End).
		Padding(0, 2, 2, 0).
		Cursor(ui.CursorResizeNWSE).
		Label("resize:" + id)
	fg := p.muted.Alpha(0.75)
	if active || h.Hovered() {
		fg = p.accent
	}
	h.Children(func() {
		ui.Icon(c, resizeGripSVG).FontSize(12).TextColor(fg).PassThrough()
	})
	dx, dy, ok := h.Dragged()
	switch {
	case ok:
		if a.rz == nil || a.rz.id != id {
			startH := actualH
			if startH <= 0 {
				startH = b.Height
			}
			a.rz = &resize{id: id, span: span, height: startH}
		}
		a.rz.dx += dx
		a.rz.dy += dy
		a.applyResize()
	case a.rz != nil && a.rz.id == id:
		a.rz = nil
		a.persistSettings()
	}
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
	if idx := a.activeHomeViewIndex(); idx >= 0 {
		v := &a.set.HomeViews[idx]
		if v.All {
			a.set.CardOrder = reordered
			v.Order = append([]string(nil), reordered...)
		} else {
			seen := make(map[string]bool, len(reordered))
			next := make([]string, 0, len(v.Scripts))
			for _, id := range reordered {
				seen[id] = true
				next = append(next, id)
			}
			for _, id := range v.Scripts {
				if !seen[id] {
					next = append(next, id)
				}
			}
			v.Scripts = next
		}
	} else {
		a.set.CardOrder = reordered
	}
	a.persistSettings()
}
