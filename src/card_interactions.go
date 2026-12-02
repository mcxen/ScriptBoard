package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// pageIndexOf returns the current 0-based page index stored for script id.
func (a *app) pageIndexOf(id string) int {
	if a.carouselIdx == nil {
		return 0
	}
	return a.carouselIdx[id]
}

// normPageIndex wraps or clamps the current page index for id within [0, total-1].
func (a *app) normPageIndex(id string, total int, wrap bool) int {
	if total <= 0 {
		return 0
	}
	if a.carouselIdx == nil {
		a.carouselIdx = map[string]int{}
	}
	idx := a.carouselIdx[id]
	if wrap {
		idx = ((idx % total) + total) % total
	} else {
		if idx < 0 {
			idx = 0
		}
		if idx >= total {
			idx = total - 1
		}
	}
	a.carouselIdx[id] = idx
	return idx
}

// setPageIndex updates the active page for id and invalidates cached renders so
// scripts reading ctx.page update immediately.
func (a *app) setPageIndex(id string, idx, total int, wrap bool) {
	if total <= 0 {
		return
	}
	if a.carouselIdx == nil {
		a.carouselIdx = map[string]int{}
	}
	if wrap {
		idx = ((idx % total) + total) % total
	} else {
		if idx < 0 {
			idx = 0
		}
		if idx >= total {
			idx = total - 1
		}
	}
	if a.carouselIdx[id] == idx {
		return
	}
	a.carouselIdx[id] = idx
	a.invalidate(id)
	if a.editorID == id {
		a.invalidate(draftKey)
	}
}

func (a *app) stepPageIndex(id string, delta, total int, wrap bool) {
	if total <= 1 {
		return
	}
	cur := a.normPageIndex(id, total, wrap)
	a.setPageIndex(id, cur+delta, total, wrap)
}

// defaultImageInteractions builds generic Pager and CardAction definitions for
// legacy image-only scripts that do not declare their own actions/pager.
func defaultImageInteractions(shown []engine.Image, idx int) (engine.Pager, []engine.CardAction) {
	cur := shown[idx]
	pg := engine.Pager{
		Total:        len(shown),
		Index:        idx,
		Label:        cur.Caption,
		ShowProgress: len(shown) > 1,
		Drag:         len(shown) > 1,
		Wrap:         true,
	}
	var actions []engine.CardAction
	if cur.Local != "" {
		actions = append(actions, engine.CardAction{ID: "save", Label: tr("保存"), Icon: "download", Action: "save_image"})
	}
	if isMobile() {
		actions = append(actions, engine.CardAction{ID: "share", Label: tr("分享"), Action: "share_image"})
	}
	if cur.Source != "" {
		actions = append(actions, engine.CardAction{ID: "source", Label: tr("打开来源"), Icon: "globe", Action: "open_url:" + cur.Source})
	}
	if cur.URL != "" {
		actions = append(actions, engine.CardAction{ID: "copy", Label: tr("复制链接"), Icon: "copy", Action: "copy:" + cur.URL})
	}
	return pg, actions
}

// dispatchCardAction executes a generic declarative CardAction verb.
func (a *app) dispatchCardAction(c *ui.Context, sc store.Script, act engine.CardAction, curImg *engine.Image, pager *engine.Pager) {
	raw := strings.TrimSpace(act.Action)
	if raw == "" || act.Disabled {
		return
	}
	total, wrap := 0, true
	if pager != nil {
		total = pager.Total
		wrap = pager.Wrap
	}
	switch {
	case raw == "page:prev":
		a.stepPageIndex(sc.ID, -1, total, wrap)
	case raw == "page:next":
		a.stepPageIndex(sc.ID, 1, total, wrap)
	case strings.HasPrefix(raw, "page:set:"):
		if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(raw, "page:set:"))); err == nil {
			a.setPageIndex(sc.ID, n, total, wrap)
		}
	case strings.HasPrefix(raw, "copy:"):
		txt := strings.TrimPrefix(raw, "copy:")
		copyText(txt)
		a.status = tr("已复制")
		if c != nil {
			c.Toast(tr("已复制"))
		}
	case strings.HasPrefix(raw, "open_url:"):
		u := strings.TrimSpace(strings.TrimPrefix(raw, "open_url:"))
		if safeURL(u) {
			if err := mygo.Shell.OpenExternal(u); err != nil {
				a.status = err.Error()
			}
		}
	case raw == "save_image":
		if curImg != nil && curImg.Local != "" {
			a.saveImageFile(*curImg)
		}
	case raw == "share_image":
		if curImg != nil {
			a.shareImage(*curImg)
		}
	case raw == "refresh":
		a.refreshScript(sc)
	case strings.HasPrefix(raw, "set_var:"):
		kv := strings.TrimPrefix(raw, "set_var:")
		if k, v, ok := strings.Cut(kv, "="); ok {
			a.setVar(sc, strings.TrimSpace(k), strings.TrimSpace(v))
		}
	case strings.HasPrefix(raw, "set_view:"):
		kv := strings.TrimPrefix(raw, "set_view:")
		if k, v, ok := strings.Cut(kv, "="); ok {
			k = strings.TrimSpace(k)
			if meta, err := a.metaOf(sc); err == nil {
				for di, dim := range meta.Dims {
					if dim.Key != k {
						continue
					}
					for oi, opt := range dim.Options {
						if fmt.Sprintf("%g", opt.Value) == strings.TrimSpace(v) || opt.Label == strings.TrimSpace(v) {
							idx, _ := a.viewOf(sc.ID, meta.Dims)
							idx[di] = oi
							a.dims[sc.ID] = idx
							a.invalidate(sc.ID)
							break
						}
					}
				}
			}
		}
	}
}

// renderCardPager renders generic page navigation controls (prev/next arrows,
// label, counter, and interactive progress bar / dots).
func (a *app) renderCardPager(c *ui.Context, p palette, sc store.Script, pg engine.Pager) {
	if pg.Total <= 1 {
		if pg.Label != "" {
			ui.Text(c, pg.Label).FontSize(fsSmall).TextColor(p.muted).SingleLine().Ellipsis("…")
		}
		return
	}
	idx := a.normPageIndex(sc.ID, pg.Total, pg.Wrap)
	ui.Column(c).FillWidth().Gap(5).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			if btn(c.Key("pg-prev:"+sc.ID), "‹").Clicked() {
				a.stepPageIndex(sc.ID, -1, pg.Total, pg.Wrap)
			}
			ui.Text(c, pg.Label).FontSize(fsSmall).TextColor(p.muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			ui.Text(c, fmt.Sprintf("%d / %d", idx+1, pg.Total)).FontSize(fsTiny).FontFeatures("tnum").TextColor(p.faint)
			if btn(c.Key("pg-next:"+sc.ID), "›").Clicked() {
				a.stepPageIndex(sc.ID, 1, pg.Total, pg.Wrap)
			}
		})
		if pg.ShowProgress {
			a.renderPagerProgress(c, p, sc.ID, idx, pg.Total, pg.Wrap)
		}
	})
}

func (a *app) renderPagerProgress(c *ui.Context, p palette, id string, idx, total int, wrap bool) {
	if total <= 1 {
		return
	}
	if total <= 10 {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(5).Children(func() {
			for i := 0; i < total; i++ {
				i := i
				active := i == idx
				w := float32(6)
				col := p.faint.Alpha(0.45)
				if active {
					w = 18
					col = p.accent
				}
				dot := ui.Box(c.Key(fmt.Sprintf("pg-dot:%s:%d", id, i))).
					Size(w, 5).
					Radius(2.5).
					Background(col).
					Cursor(ui.CursorPointer)
				if dot.Clicked() {
					a.setPageIndex(id, i, total, wrap)
				}
			}
		})
		return
	}
	// Compact progress bar for >10 pages.
	frac := float32(idx+1) / float32(total)
	ui.Row(c).FillWidth().Height(4).Radius(2).Background(p.hairline).Clip().Children(func() {
		ui.Box(c).FillHeight().Grow(frac).Radius(2).Background(p.accent)
		if rem := 1 - frac; rem > 0 {
			ui.Box(c).FillHeight().Grow(rem)
		}
	})
}

// renderCardActions renders a wrapped row of declarative interactive buttons.
func (a *app) renderCardActions(c *ui.Context, p palette, sc store.Script, actions []engine.CardAction, curImg *engine.Image, pager *engine.Pager) {
	if len(actions) == 0 {
		return
	}
	ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
		for i, act := range actions {
			act := act
			if strings.TrimSpace(act.Label) == "" {
				continue
			}
			key := fmt.Sprintf("cact:%s:%d:%s", sc.ID, i, act.ID)
			var clicked bool
			if act.Style == "primary" {
				clicked = primaryBtn(c.Key(key), act.Label).Clicked()
			} else {
				clicked = btn(c.Key(key), act.Label).Clicked()
			}
			if clicked && !act.Disabled {
				a.dispatchCardAction(c, sc, act, curImg, pager)
			}
		}
	})
}

// handleCardPagerDrag enables horizontal swipe/drag page turning on any card
// whose Pager has Drag enabled.
func (a *app) handleCardPagerDrag(el ui.Element, sc store.Script, total int, wrap bool) {
	if total <= 1 {
		return
	}
	if a.pagerDragX == nil {
		a.pagerDragX = map[string]float32{}
	}
	if a.pagerDragSwiped == nil {
		a.pagerDragSwiped = map[string]bool{}
	}
	if dx, _, ok := el.Dragged(); ok {
		a.pagerDragX[sc.ID] += dx
	}
	if !el.Pressed() && a.pagerDragX[sc.ID] != 0 {
		accum := a.pagerDragX[sc.ID]
		a.pagerDragX[sc.ID] = 0
		if math.Abs(float64(accum)) >= 32 {
			if accum < 0 {
				a.stepPageIndex(sc.ID, 1, total, wrap)
			} else {
				a.stepPageIndex(sc.ID, -1, total, wrap)
			}
			a.pagerDragSwiped[sc.ID] = true
		}
	}
}

func (a *app) consumePagerSwipe(id string) bool {
	if a.pagerDragSwiped == nil || !a.pagerDragSwiped[id] {
		return false
	}
	delete(a.pagerDragSwiped, id)
	return true
}
