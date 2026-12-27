package main

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

type imageDeck struct {
	shown    []engine.Image
	position *ui.Signal[int]
	wrap     bool
	drag     bool
	local    bool
	selectAt func(int)
}

func (a *app) imageDeck(sc store.Script, res engine.Result) *imageDeck {
	shown := shownImages(res.Images)
	if len(shown) == 0 {
		return nil
	}
	deck := &imageDeck{shown: shown, position: a.pagePosition(sc.ID), wrap: true, drag: true, local: usesImagePager(res)}
	if pager := res.Pager; pager != nil {
		deck.wrap, deck.drag = pager.Wrap, pager.Drag
	}
	if deck.local {
		deck.selectAt = func(index int) { deck.position.Set(pageIndex(index, len(shown), deck.wrap)) }
	} else {
		deck.selectAt = func(index int) { a.setPageIndex(sc.ID, index, len(shown), deck.wrap) }
	}
	return deck
}

func usesImagePager(res engine.Result) bool {
	if res.Pager == nil || res.Pager.Key == "images" {
		return true
	}
	index := res.Pager.Index
	return res.Pager.Key == "" && res.Pager.Label != "" && index >= 0 && index < len(res.Images) && res.Pager.Label == res.Images[index].Caption
}

func (deck *imageDeck) index() int {
	return pageIndex(deck.position.Peek(), len(deck.shown), deck.wrap)
}

func (deck *imageDeck) turn(delta int) {
	deck.selectAt(deck.index() + delta)
}

func (deck *imageDeck) interactions(res engine.Result, index int) (engine.Pager, []engine.CardAction) {
	pager, actions := defaultImageInteractions(deck.shown, index)
	sourceIndex := 0
	if res.Pager != nil {
		sourceIndex = pageIndex(res.Pager.Index, len(res.Images), true)
		pager.Wrap, pager.Drag, pager.ShowProgress = deck.wrap, deck.drag, res.Pager.ShowProgress
		if res.Pager.Label != "" && !deck.local {
			pager.Label = res.Pager.Label
		}
	}
	if len(res.Actions) == 0 {
		return pager, actions
	}
	if !deck.local {
		return pager, res.Actions
	}
	current := deck.shown[index]
	original := res.Images[sourceIndex]
	actions = make([]engine.CardAction, 0, len(res.Actions))
	for _, action := range res.Actions {
		verb, target, _ := strings.Cut(action.Action, ":")
		if target != "" && (verb == "copy" || verb == "open_url") {
			switch target {
			case original.URL:
				target = current.URL
			case original.Source:
				target = current.Source
			}
			if target == "" {
				continue
			}
			action.Action = verb + ":" + target
		}
		actions = append(actions, action)
	}
	return pager, actions
}

type imageFrame struct {
	index   int
	bitmap  *ui.Bitmap
	loading bool
}

type imageStage struct {
	frame    *ui.Signal[imageFrame]
	previous *ui.Signal[*ui.Bitmap]
	opacity  *ui.Animated
}

func (a *app) bindImageStage(deck *imageDeck, side int) imageStage {
	stage := imageStage{
		frame:    ui.NewSignal(imageFrame{index: deck.index(), loading: true}),
		previous: ui.NewSignal[*ui.Bitmap](nil),
		opacity:  ui.NewAnimated(1, ui.Animation{Duration: 235 * time.Millisecond, Ease: ui.EaseInOut}),
	}
	ui.Watch(func() imageFrame {
		index := pageIndex(deck.position.Get(), len(deck.shown), deck.wrap)
		bitmap, request := a.loadBitmap(deck.shown[index].Local, side)
		if request != nil {
			_ = request.Get()
		}
		return imageFrame{index: index, bitmap: bitmap, loading: request != nil}
	}, func(next, _ imageFrame) {
		current := stage.frame.Peek()
		if next.loading && current.bitmap != nil {
			return
		}
		if next.bitmap != current.bitmap && current.bitmap != nil && next.bitmap != nil {
			base, opacity := current.bitmap, float32(0)
			if old := stage.previous.Peek(); old != nil {
				if old == next.bitmap {
					opacity = 1 - stage.opacity.Peek()
				} else if stage.opacity.Peek() < 0.5 {
					base = old
				}
			}
			stage.previous.Set(base)
			stage.opacity.Jump(opacity)
			stage.opacity.Set(1)
			if stage.opacity.Settled() {
				stage.previous.Set(nil)
			}
		}
		stage.frame.Set(next)
		if next.bitmap != nil && a.win != nil && len(deck.shown) > 1 {
			for _, delta := range []int{-1, 1} {
				neighbor := pageIndex(next.index+delta, len(deck.shown), deck.wrap)
				a.loadBitmap(deck.shown[neighbor].Local, side)
			}
		}
	})
	ui.Watch(stage.opacity.Settled, func(settled, _ bool) {
		if settled {
			stage.previous.Set(nil)
		}
	})
	return stage
}

func (stage imageStage) render(fit ui.Fit, radius float32) {
	fill := s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Radius(radius))
	ui.Dynamic(func() {
		if old := stage.previous.Get(); old != nil {
			ui.Image(old).Fit(fit).Style(fill).PassThrough(true)
		}
	})
	ui.Dynamic(func() {
		frame := stage.frame.Get()
		if frame.bitmap == nil {
			message := tr("图片不能显示")
			if frame.loading {
				message = tr("加载中…")
			}
			ui.Column().Style(fill, s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
				ui.Text(message).Style(s.FontSize(fsSmall), s.TextColor(s.Hex("#94A3B8")))
			})
			return
		}
		photo := ui.Image(frame.bitmap).Fit(fit).Style(fill, ui.LiveOpacity(stage.opacity)).PassThrough(true)
		if fit == ui.Contain {
			photo.Style(s.Background(s.Hex("#0B0F19")))
		}
	})
}
