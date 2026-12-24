package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// A card with pictures is the picture, edge to edge, when its layout says so
// (layout image: "cover", the default). Its text and buttons are over the
// picture, in panels that show while the pointer is on the card.

// cover is the picture a card is filled with: the one it is at, and the others.
type cover struct {
	bm    *ui.Bitmap
	shown []engine.Image
	idx   int
}

// coverOf is the picture to fill a card with, or nil.
func (a *app) coverOf(sc store.Script, res engine.Result, allowed bool) *cover {
	if !allowed {
		return nil
	}
	shown, idx, ok := a.carouselPos(sc, res.Images)
	if !ok {
		return nil
	}
	bm := a.bitmapOf(shown[idx].Local)
	if bm == nil {
		return nil
	}
	return &cover{bm: bm, shown: shown, idx: idx}
}

// touchUI says whether the screen has no pointer to hover with: a phone.
func (a *app) touchUI() bool { return isMobile() }

// revealOnHover keeps el mounted (for accessibility) but hidden and transparent
// to pointer input until hovered is true, unless alwaysShow is set.
func revealOnHover(el ui.Element, alwaysShow bool, hovered *ui.Signal[bool]) ui.Element {
	if alwaysShow || hovered == nil {
		return el
	}
	return el.Style(s.Dynamic(func() s.Attr {
		if hovered.Get() {
			return s.Opacity(1)
		}
		return s.Opacity(0)
	})).IgnoreInput(func() bool {
		return !hovered.Get()
	})
}

// coverCard fills the card with its picture, and puts its text and buttons over
// it in two panels.
func (a *app) coverCard(sc store.Script, cv *cover, res engine.Result, lay engine.Layout, title string, alwaysShow bool, hovered *ui.Signal[bool], menuItems func(closeMenu func())) {
	p := pal()
	imgRad := float32(radCard)
	ctrlRad := float32(radControl + 1)
	panelRad := float32(radControl + 2)
	if isMac() {
		imgRad, ctrlRad, panelRad = 0, 0, 0
	}
	ui.Image(cv.bm).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Radius(imgRad))
	over := revealOnHover(
		ui.Column().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Gap(6)).PassThrough(true),
		alwaysShow, hovered,
	)
	over.Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Spacer()
			topBar := ui.Row().Style(s.Align(s.Center), s.Gap(2), s.Padding(3, 4), s.Radius(ctrlRad), s.Background(elevatedBG(p).Alpha(0.92)), s.BorderWidth(1), s.BorderColor(p.border))
			if isMac() {
				topBar = macBevel(topBar.Style(s.Background(macPanel)), false)
			}
			topBar.Children(func() {
				a.refreshButton(sc, true)
				a.previewButton(sc, true)
				a.cardDetailButton(sc, false)
				a.cardMoreButton(sc, true, menuItems)
			})
		})
		ui.Spacer()
		botBar := ui.Column().Style(s.Gap(4), s.Padding(10), s.Radius(panelRad), s.Background(elevatedBG(p).Alpha(0.92)), s.BorderWidth(1), s.BorderColor(p.border))
		if isMac() {
			botBar = macBevel(botBar.Style(s.Background(macPanel)), false)
		}
		botBar.Children(func() {
			ui.Text(title).Style(s.FontSize(fsCaption), s.FontWeight(600), s.NoWrap(true))
			if lay.Summary != "hide" && res.Sub != "" {
				ui.Text(res.Sub).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.NoWrap(true))
			}
			a.carouselRowsForResult(sc, cv.shown, cv.idx, res)
		})
	})
}

func (a *app) openHomePreview(id string) {
	a.homeAddMenuOpen = false
	a.homeAddCtxOpen = false
	a.homePreviewID = id
	a.bump()
}

// previewButton opens the centered floating large preview modal for the card.
func (a *app) previewButton(sc store.Script, show bool) {
	el := cardMiniIconBtn("card-prev:"+sc.ID, icon("maximize-2"), tr("悬浮大图预览"), false)
	if !show {
		el = el.Style(s.Opacity(0)).IgnoreInput(true)
	}
	el.OnClick(func() {
		a.openHomePreview(sc.ID)
	})
}

// cardMoreButton opens a floating action menu for card sizes, layout options, and navigation.
func (a *app) cardMoreButton(sc store.Script, show bool, menuItems func(closeMenu func())) {
	p := pal()
	open := a.cardMenuOpen("more:" + sc.ID)
	el := cardMiniIconBtn("card-more:"+sc.ID, lucideMoreHorizontal(), tr("更多操作"), *open)
	if !show {
		el = el.Style(s.Opacity(0)).IgnoreInput(true)
	}
	el.OnClick(func() {
		*open = !*open
		a.bump()
	})
	openSig := bindOpenSig(open, a.bump)
	ui.PopoverBase(el, openSig, func(panel ui.Element) {
		paperPopoverPanel(p, panel, 184).Children(func() {
			menuItems(func() {
				*open = false
				a.bump()
			})
		})
	})
}

// hoverBar is a card's name and buttons when it has no title row. When
// includeDetail is true, the quiet detail entry button stays visible at rest
// beside the hover-revealed controls.
func (a *app) hoverBar(sc store.Script, title string, alwaysShow bool, hovered *ui.Signal[bool], w float32, includeDetail bool, menuItems func(closeMenu func())) {
	p := pal()
	topOff, rightOff := float32(8), float32(8)
	if isMac() {
		topOff, rightOff = 6, 6
	}
	ui.Row().Style(
		s.Position(s.Absolute), s.Top(topOff), s.Right(rightOff),
		s.Align(s.Center), s.Gap(4),
	).PassThrough(true).Children(func() {
		var bar ui.Element
		if isMac() {
			bar = macBevel(ui.Row().Style(s.Align(s.Center), s.Gap(3), s.Padding(2, 6), s.Radius(0), s.Background(macPanel)), false)
		} else {
			sh := s.RGBA(28, 25, 23, 0.08)
			if p.dark {
				sh = s.RGBA(0, 0, 0, 0.32)
			}
			bar = ui.Row().Style(
				s.Align(s.Center), s.Gap(3), s.Padding(3, 6), s.Radius(radControl+2),
				s.Background(elevatedBG(p).Alpha(0.95)), s.BorderWidth(1), s.BorderColor(p.border),
				s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Color: sh}),
			)
		}
		bar = revealOnHover(bar, alwaysShow, hovered)
		bar.Children(func() {
			ui.Text(fitText(title, clampF(w*0.38, 48, 160), fsTiny)).Style(s.FontSize(fsTiny), s.FontWeight(500), s.TextColor(p.muted), s.NoWrap(true))
			if sc.IsBar() {
				a.refreshIconButton("card-ref:"+sc.ID, sc.ID, tr("刷新数据"), 24, 13, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
					a.refreshBar(sc.ID)
				})
			} else {
				a.refreshButton(sc, true)
			}
			a.previewButton(sc, true)
			a.cardMoreButton(sc, true, menuItems)
		})
		if includeDetail {
			a.cardDetailButton(sc, true)
		}
	})
}
