package main

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// pageIndexOf returns the current 0-based page index stored for script id.
func (a *app) pageIndexOf(id string) int {
	if position := a.carouselIdx[id]; position != nil {
		return position.Peek()
	}
	return 0
}

func (a *app) pagePosition(id string) *ui.Signal[int] {
	if a.carouselIdx == nil {
		a.carouselIdx = map[string]*ui.Signal[int]{}
	}
	if a.carouselIdx[id] == nil {
		a.carouselIdx[id] = ui.NewSignal(0)
	}
	return a.carouselIdx[id]
}

func pageIndex(idx, total int, wrap bool) int {
	if total <= 0 {
		return 0
	}
	if wrap {
		return ((idx % total) + total) % total
	}
	return min(max(0, idx), total-1)
}

func (a *app) normPageIndex(id string, total int, wrap bool) int {
	return pageIndex(a.pageIndexOf(id), total, wrap)
}

// setPageIndex updates the active page for id and invalidates cached renders so
// scripts reading ctx.page update immediately.
func (a *app) setPageIndex(id string, idx, total int, wrap bool) {
	if total <= 0 {
		return
	}
	idx = pageIndex(idx, total, wrap)
	if a.pageIndexOf(id) == idx {
		return
	}
	a.pagePosition(id).Set(idx)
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
func (a *app) dispatchCardAction(sc store.Script, act engine.CardAction, curImg *engine.Image, pager *engine.Pager) {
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
	case raw == "toggle_desktop":
		a.setDesktopFromMenu(sc, !a.isDesktopWidgetEnabled(sc.ID))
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
		if c := ui.Current(); c != nil {
			c.Toast(tr("已复制"))
		}
		a.bump()
	case strings.HasPrefix(raw, "open_url:"):
		u := strings.TrimSpace(strings.TrimPrefix(raw, "open_url:"))
		if safeURL(u) {
			if err := mygo.Shell.OpenExternal(u); err != nil {
				a.status = err.Error()
				a.bump()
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
	case raw == "detail":
		a.openTrayDetail(sc.ID)
	case strings.HasPrefix(raw, "detail:"):
		target := strings.TrimSpace(strings.TrimPrefix(raw, "detail:"))
		if _, exists := a.store.Script(target); exists {
			a.openTrayDetail(target)
		}
	case raw == "set_vars" || strings.HasPrefix(raw, "set_vars:"):
		updates := map[string]string{}
		if raw == "set_vars" {
			for key, value := range act.Params {
				key = strings.TrimSpace(key)
				if key == "" {
					continue
				}
				updates[key] = ""
				if value != nil {
					updates[key] = fmt.Sprint(value)
				}
			}
		} else {
			query, err := url.ParseQuery(strings.TrimPrefix(raw, "set_vars:"))
			if err != nil {
				return
			}
			for key := range query {
				if strings.TrimSpace(key) != "" {
					updates[strings.TrimSpace(key)] = query.Get(key)
				}
			}
		}
		if a.writeComponentParams(sc, updates, false) {
			a.syncMenuBar()
		}
	case strings.HasPrefix(raw, "set_var:"):
		kv := strings.TrimPrefix(raw, "set_var:")
		if k, v, ok := strings.Cut(kv, "="); ok {
			a.setVar(sc, strings.TrimSpace(k), strings.TrimSpace(v))
		}
	case strings.HasPrefix(raw, "fabric:") || strings.HasPrefix(raw, "command:"):
		a.dispatchTriggerAction(sc, raw, act.Params, act.Input)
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

// renderCardPager renders generic page navigation controls.
func (a *app) renderCardPager(p palette, sc store.Script, pg engine.Pager) {
	pg.Index = a.normPageIndex(sc.ID, pg.Total, pg.Wrap)
	renderPager(p, sc.ID, pg, func(index int) { a.setPageIndex(sc.ID, index, pg.Total, pg.Wrap) })
}

func renderPager(p palette, id string, pg engine.Pager, selectPage func(int)) {
	if pg.Total <= 1 {
		if pg.Label != "" {
			ui.Text(pg.Label).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
		}
		return
	}
	idx := pg.Index
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			btn("‹").Key("pg-prev:" + id).OnClick(func() {
				selectPage(idx - 1)
			})
			ui.Text(pg.Label).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			ui.Text(fmt.Sprintf("%d / %d", idx+1, pg.Total)).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.faint))
			btn("›").Key("pg-next:" + id).OnClick(func() {
				selectPage(idx + 1)
			})
		})
		if pg.ShowProgress {
			renderPagerProgress(p, id, idx, pg.Total, selectPage)
		}
	})
}

func renderPagerProgress(p palette, id string, idx, total int, selectPage func(int)) {
	if total <= 1 {
		return
	}
	if total <= 10 {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(5)).Children(func() {
			for i := 0; i < total; i++ {
				i := i
				active := i == idx
				w := float32(6)
				col := p.faint.Alpha(0.45)
				if active {
					w = 18
					col = p.accent
				}
				ui.Box().Key(fmt.Sprintf("pg-dot:%s:%d", id, i)).
					Style(s.Width(w), s.Height(5), s.Radius(2.5), s.Background(col), s.Cursor(s.CursorPointer)).
					OnClick(func() {
						selectPage(i)
					})
			}
		})
		return
	}
	// Compact progress bar for >10 pages.
	frac := float32(idx+1) / float32(total)
	ui.Row().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(p.hairline), s.Overflow(s.Clip)).Children(func() {
		ui.Box().Style(s.Height(s.Fill), s.Grow(frac), s.Radius(2), s.Background(p.accent))
		if rem := 1 - frac; rem > 0 {
			ui.Box().Style(s.Height(s.Fill), s.Grow(rem))
		}
	})
}

// renderCardActions renders a wrapped row of declarative interactive buttons.
func (a *app) renderCardActions(p palette, sc store.Script, actions []engine.CardAction, curImg *engine.Image, pager *engine.Pager) {
	if len(actions) == 0 {
		return
	}
	ui.Row().Style(s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Gap(5)).Children(func() {
		for i, act := range actions {
			act := act
			if strings.TrimSpace(act.Label) == "" {
				continue
			}
			key := fmt.Sprintf("cact:%s:%d:%s", sc.ID, i, act.ID)
			var b ui.Element
			if act.Style == "primary" {
				b = primaryBtn(act.Label).Key(key).Style(s.Height(26), s.Padding(0, 8), s.NoShrink(true))
			} else {
				b = btn(act.Label).Key(key).Style(s.Height(26), s.Padding(0, 8), s.NoShrink(true))
			}
			if !act.Disabled {
				b.OnClick(func() {
					a.dispatchCardAction(sc, act, curImg, pager)
				})
			}
		}
	})
}

// handleCardPagerDrag enables horizontal swipe/drag page turning on any card
// whose Pager has Drag enabled.
func handleCardPagerDrag(el ui.Element, turn func(int)) func() bool {
	var startX, startY float32
	var dragging, swiped bool
	el.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			startX, startY = ev.X, ev.Y
			dragging, swiped = true, false
		case ui.PointerMove:
			if dragging && (math.Abs(float64(ev.X-startX)) > 8 || math.Abs(float64(ev.Y-startY)) > 8) {
				swiped = true
			}
		case ui.PointerCancel:
			dragging, swiped = false, false
		case ui.PointerRelease:
			if !dragging {
				return
			}
			dragging = false
			dx, dy := float64(ev.X-startX), float64(ev.Y-startY)
			swiped = swiped || math.Abs(dx) > 8 || math.Abs(dy) > 8
			if math.Abs(dx) < 32 || math.Abs(dx) <= math.Abs(dy) {
				return
			}
			if dx < 0 {
				turn(1)
			} else {
				turn(-1)
			}
		}
	})
	return func() bool {
		consumed := swiped
		swiped = false
		return consumed
	}
}
