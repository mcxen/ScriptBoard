package main

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

type barPage struct {
	ready         bool
	key, selected string
	depth         int
	top, bottom   int
	link          uint64
}

func capsulePosition(capsule *bar.ChromeCapsuleSpec) int {
	if capsule != nil {
		for index, item := range capsule.Items {
			if item.Active || (capsule.Value != "" && capsule.Value == item.ID) {
				return index + 1
			}
		}
	}
	return 0
}

func barPageOf(snap bar.Snapshot, detail bool) barPage {
	node := snap.Panel
	var page barPage
	if detail {
		node = snap.Detail
		if node == nil {
			node = snap.Panel
		}
		page.link = snap.DetailSeq
		if chrome := snap.DetailChrome; chrome != nil {
			page.top = capsulePosition(chrome.TopCapsule)
			page.bottom = capsulePosition(chrome.BottomCapsule)
		}
	}
	if node == nil {
		return page
	}
	page.ready = true
	page.key = barui.NodePageKey(node)
	depth, _ := barui.PropFloat(node.Props, "pageDepth")
	page.depth = int(depth)
	if node.Type == "Split" {
		page.selected = barui.SplitDetailKey(node.Props)
		if barui.PropBool(node.Props, "activeDetail", false) {
			page.depth++
		}
	}
	return page
}

type barMotion struct {
	x, y, opacity *ui.Animated
}

func newBarMotion() barMotion {
	curve := ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.EaseOut}
	return barMotion{
		x:       ui.NewAnimated(0, curve),
		y:       ui.NewAnimated(0, curve),
		opacity: ui.NewAnimated(1, ui.Animation{Duration: 135 * time.Millisecond, Ease: ui.EaseOut}),
	}
}

func (motion barMotion) style() style.Attr {
	return style.Of(ui.LivePose(ui.AnimatedPose{X: motion.x, Y: motion.y}), ui.LiveOpacity(motion.opacity))
}

func (motion barMotion) reveal(offsetX, offsetY, opacity float32) {
	if !motion.opacity.Settled() {
		offsetX *= 0.6
		offsetY *= 0.6
		opacity = max(opacity, 0.78)
	}
	motion.x.Jump(offsetX)
	motion.y.Jump(offsetY)
	motion.opacity.Jump(opacity)
	motion.x.Set(0)
	motion.y.Set(0)
	motion.opacity.Set(1)
}

func (motion barMotion) change(next, prev barPage) {
	switch {
	case !next.ready || !prev.ready || next == prev:
		return
	case next.depth > prev.depth:
		motion.reveal(22, 0, 0.46)
	case next.depth < prev.depth:
		motion.reveal(-16, 0, 0.58)
	case next.top != prev.top || next.bottom != prev.bottom:
		offset := float32(12)
		if next.top < prev.top || (next.top == prev.top && next.bottom < prev.bottom) {
			offset = -offset
		}
		motion.reveal(offset, 0, 0.6)
	default:
		motion.reveal(0, 7, 0.54)
	}
}

func (a *app) barPageMotion(id string, detail bool, initialY float32) style.Attr {
	motion := newBarMotion()
	ui.Watch(func() barPage {
		a.trackBarComponentUI(id)
		if inst := a.barInsts[id]; inst != nil {
			return barPageOf(inst.Snapshot(), detail)
		}
		return barPage{}
	}, func(next, prev barPage) {
		if !prev.ready && next.ready && initialY != 0 {
			motion.reveal(0, initialY, 0.65)
			return
		}
		motion.change(next, prev)
	})
	return motion.style()
}
