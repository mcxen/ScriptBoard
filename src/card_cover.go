package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// A card with pictures is the picture, edge to edge, when its layout says so
// (layout image: "cover", the default). Its text and buttons are over the
// picture, in panels that show while the pointer is on the card. A script that
// wants the picture among its other contents says layout image: "inline".

// cover is the picture a card is filled with: the one it is at, and the others.
type cover struct {
	bm    *ui.Bitmap
	shown []engine.Image
	idx   int
}

// coverOf is the picture to fill a card with, or nil: not allowed, no picture,
// or one that cannot be decoded (the card then shows it inline, with its note).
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

// coverCard fills the card with its picture, and puts its text and buttons over
// it in two panels, the buttons at the top and the title, summary and the
// picture's controls at the bottom. Hidden, the panels stay built, transparent
// and out of the pointer's way, so a click is the card's own.
func (a *app) coverCard(c *ui.Context, sc store.Script, cv *cover, res engine.Result, lay engine.Layout, title string, show bool, menuItems func(closeMenu func())) {
	p := pal(c)
	imgRad := float32(radCard)
	ctrlRad := float32(radControl + 1)
	panelRad := float32(radControl + 2)
	if isMac() {
		imgRad, ctrlRad, panelRad = 0, 0, 0
	}
	ui.Image(c, cv.bm).Fit(ui.Cover).Absolute().Fill().Radius(imgRad)
	over := ui.Column(c).Absolute().Fill().Padding(10).Gap(6).PassThrough()
	if !show {
		over = over.Opacity(0).IgnoreInput(true)
	}
	over.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			topBar := ui.Row(c).AlignItems(ui.Center).Gap(2).Padding(3, 4).Radius(ctrlRad).Background(elevatedBG(p).Alpha(0.92)).BorderWidth(1).BorderColor(p.border)
			if isMac() {
				topBar = macBevel(topBar.Background(macPanel), false)
			}
			topBar.Children(func() {
				a.refreshButton(c, sc, true)
				a.previewButton(c, sc, true)
				a.cardMoreButton(c, sc, true, menuItems)
			})
		})
		ui.Spacer(c)
		botBar := ui.Column(c).Gap(4).Padding(10).Radius(panelRad).Background(elevatedBG(p).Alpha(0.92)).BorderWidth(1).BorderColor(p.border)
		if isMac() {
			botBar = macBevel(botBar.Background(macPanel), false)
		}
		botBar.Children(func() {
			ui.Text(c, title).FontSize(fsCaption).FontWeight(600).NoWrap()
			if lay.Summary != "hide" && res.Sub != "" {
				ui.Text(c, res.Sub).FontSize(fsSmall).TextColor(p.muted).NoWrap()
			}
			a.carouselRowsForResult(c, sc, cv.shown, cv.idx, res)
		})
	})
}

func (a *app) openHomePreview(id string) {
	a.homeAddMenuOpen = false
	a.homeAddCtxOpen = false
	a.homePreviewID = id
}

// previewButton opens the centered floating large preview modal for the card.
func (a *app) previewButton(c *ui.Context, sc store.Script, show bool) {
	el := cardMiniIconBtn(c, "card-prev:"+sc.ID, icon("maximize-2"), tr("悬浮大图预览"), false)
	if !show {
		el = el.Opacity(0).IgnoreInput(true)
	}
	if el.Clicked() {
		a.openHomePreview(sc.ID)
	}
}

// cardMoreButton opens a floating action menu for card sizes, layout options, and navigation.
func (a *app) cardMoreButton(c *ui.Context, sc store.Script, show bool, menuItems func(closeMenu func())) {
	p := pal(c)
	open := a.cardMenuOpen("more:" + sc.ID)
	el := cardMiniIconBtn(c, "card-more:"+sc.ID, lucide.MoreHorizontal(), tr("更多操作"), *open)
	if !show {
		el = el.Opacity(0).IgnoreInput(true)
	}
	if el.Clicked() {
		*open = !*open
	}
	ui.PopoverBase(c, el, open, func(panel ui.Element) {
		paperPopoverPanel(p, panel, 184).Children(func() {
			menuItems(func() { *open = false })
		})
	})
}

// hoverBar is a card's name and buttons when it has no title row: a small panel
// at the top right, over the content, while the pointer is on the card. Hidden,
// it stays built, transparent and out of the pointer's way, so the name is still
// there for assistive technology.
func (a *app) hoverBar(c *ui.Context, sc store.Script, title string, show bool, w float32, menuItems func(closeMenu func())) {
	p := pal(c)
	var bar ui.Element
	if isMac() {
		bar = macBevel(ui.Row(c).Absolute().Top(6).Right(6).AlignItems(ui.Center).Gap(3).Padding(2, 6).Radius(0).Background(macPanel), false)
	} else {
		sh := ui.RGBA(28, 25, 23, 0.08)
		if p.dark {
			sh = ui.RGBA(0, 0, 0, 0.32)
		}
		bar = ui.Row(c).Absolute().Top(8).Right(8).AlignItems(ui.Center).Gap(3).Padding(3, 6).
			Radius(radControl + 2).Background(elevatedBG(p).Alpha(0.95)).
			BorderWidth(1).BorderColor(p.border).Shadow(0, 4, 12, 0, sh)
	}
	if !show {
		bar = bar.Opacity(0).IgnoreInput(true)
	}
	bar.Children(func() {
		ui.Text(c, fitText(title, clampF(w*0.38, 48, 160), fsTiny)).FontSize(fsTiny).FontWeight(500).TextColor(p.muted).NoWrap()
		if sc.IsBar() {
			a.refreshIconButton(c, "card-ref:"+sc.ID, sc.ID, tr("刷新数据"), 24, 13, true, p.hover, p.muted, p.accent, p.down, p.up, func() {
				a.refreshBar(sc.ID)
			})
		} else {
			a.refreshButton(c, sc, true)
		}
		a.previewButton(c, sc, true)
		a.cardMoreButton(c, sc, true, menuItems)
	})
}
