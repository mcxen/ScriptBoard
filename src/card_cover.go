package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// A card with pictures is the picture, edge to edge, when its layout says so
// (layout image: "cover", the default). Its text and buttons are over the
// picture, in panels that show while the pointer is on the card.

// coverOf is the picture to fill a card with, or nil.
func (a *app) coverOf(sc store.Script, res engine.Result, allowed bool) *imageDeck {
	if !allowed {
		return nil
	}
	deck := a.imageDeck(sc, res)
	if deck == nil {
		return nil
	}
	bitmap, request := a.loadBitmap(deck.shown[deck.index()].Local, cardImageMaxSide())
	if bitmap == nil && request == nil && len(deck.shown) == 1 {
		return nil
	}
	return deck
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

type coverDensity int

type coverLayout struct {
	width, height float32
	desktop       bool
}

const (
	coverCompact coverDensity = iota
	coverCaption
	coverExpanded
)

func coverDensityFor(width, height float32) coverDensity {
	switch {
	case width >= 440 && height >= 270:
		return coverExpanded
	case width >= 252 && height >= 156:
		return coverCaption
	default:
		return coverCompact
	}
}

func (a *app) coverCard(sc store.Script, deck *imageDeck, res engine.Result, layout coverLayout, alwaysShow bool, hovered *ui.Signal[bool], menuItems func(closeMenu func())) {
	p := pal()
	width := layout.width
	density := coverDensityFor(width, layout.height)
	inset := float32(8)
	if density == coverCompact {
		inset = 5
	}
	imgRad := float32(radCard)
	ctrlRad := float32(radControl + 1)
	panelRad := float32(radControl + 2)
	if isMac() {
		imgRad, ctrlRad, panelRad = 0, 0, 0
	}
	stage := a.bindImageStage(deck, cardImageMaxSide())
	stage.render(ui.Cover, imgRad)
	over := revealOnHover(
		ui.Column().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Padding(inset)).PassThrough(true),
		alwaysShow, hovered,
	)
	if !alwaysShow && !ui.Current().Preferences().ReduceMotion {
		over.Style(ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut}}))
	}
	more := func(closeMenu func()) {
		index := stage.frame.Peek().index
		pager, actions := deck.interactions(res, index)
		for _, action := range actions {
			if action.Label == "" {
				continue
			}
			paperMenuRow(action.Icon, nil, action.Label, false, action.Style == "danger").Disabled(action.Disabled).OnClick(func() {
				closeMenu()
				a.dispatchCardAction(sc, action, &deck.shown[index], &pager)
			})
		}
		if len(actions) > 0 {
			paperMenuDivider(p)
		}
		menuItems(closeMenu)
	}
	toolbar := func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			if !layout.desktop {
				ui.Spacer()
			}
			topBar := ui.Row().Style(s.Align(s.Center), s.Gap(2), s.Padding(3, 4), s.Radius(ctrlRad), s.Background(elevatedBG(p).Alpha(0.92)), s.BorderWidth(1), s.BorderColor(p.border))
			if isMac() {
				topBar = macBevel(topBar.Style(s.Background(macPanel)), false)
			}
			topBar.Children(func() {
				if !layout.desktop && (density == coverExpanded || a.refreshActive(sc.ID)) {
					a.refreshButton(sc, true)
				}
				if density >= coverCaption {
					a.previewButton(sc, true)
				}
				a.cardMoreButton(sc, true, more)
			})
		})
	}
	if layoutOf(res).Image == "wallpaper" {
		if density != coverCompact || len(deck.shown) == 1 {
			over.Children(toolbar)
		}
		a.wallpaperCaption(sc, deck, stage, layout, density, func() { a.cardMoreButton(sc, true, more) })
		return
	}
	over.Children(func() {
		if density != coverCompact || len(deck.shown) == 1 {
			toolbar()
		}
		ui.Spacer()
		ui.Dynamic(func() {
			index := stage.frame.Get().index
			pager, actions := deck.interactions(res, index)
			if pager.Label == "" {
				pager.Label = firstNonEmpty(res.Title, tr(sc.Name))
			}
			attrs := []s.Attr{s.Gap(6), s.Padding(4, 7), s.Radius(panelRad), s.Background(elevatedBG(p).Alpha(0.9)), s.BorderWidth(1), s.BorderColor(p.border)}
			if density == coverCompact && pager.Total > 1 {
				attrs = append(attrs, s.AlignSelf(s.Center), s.Padding(2, 4), s.Radius(ctrlRad))
			} else {
				attrs = append(attrs, s.Width(s.Fill))
			}
			if density == coverExpanded {
				attrs = append(attrs, s.Padding(10, 12))
			}
			bottom := ui.Column().Style(attrs...)
			if isMac() {
				bottom = macBevel(bottom.Style(s.Background(macPanel), s.Radius(0)), false)
			}
			bottom.Children(func() {
				if density == coverExpanded {
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
						ui.Text(firstNonEmpty(res.Title, tr(sc.Name))).Style(s.FontSize(fsCaption), s.FontWeight(600), s.MaxWidth(s.Percent(55)), s.SingleLine(true), s.Ellipsis("…"))
						if layoutOf(res).Summary != "hide" && res.Sub != "" {
							ui.Text(res.Sub).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
						}
					})
				}
				renderCoverPager(sc.ID, deck, pager, density, width, func() { a.cardMoreButton(sc, true, more) })
				if density == coverExpanded && coverActionsFit(actions, width-44) {
					a.renderCardActions(p, sc, actions, &deck.shown[index], &pager)
				}
			})
		})
	})
}

func coverActionsFit(actions []engine.CardAction, width float32) bool {
	for _, action := range actions {
		if action.Label != "" {
			width -= approxTextWidth(action.Label, fsCaption) + 36
		}
	}
	return width >= 0
}

func renderCoverPager(id string, deck *imageDeck, pager engine.Pager, density coverDensity, width float32, more func()) {
	p := pal()
	multiple := pager.Total > 1
	compact := density == coverCompact && multiple
	ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
		arrow := func(symbol string, delta int) {
			ui.ButtonBase().Key(fmt.Sprintf("cover:%s:%d", id, delta)).Label(symbol).
				Disabled(!pager.Wrap && (pager.Index+delta < 0 || pager.Index+delta >= pager.Total)).
				Style(s.Width(24), s.Height(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)), s.Pressed(s.Background(p.chip))).
				Children(func() { ui.Text(symbol).Style(s.FontSize(17), s.FontWeight(600), s.TextColor(p.text)) }).
				OnClick(func() { deck.turn(delta) })
		}
		if multiple {
			arrow("‹", -1)
		}
		if !compact {
			caption := pager.Label
			font := float32(fsSmall)
			if density == coverCaption {
				font = fsTiny
				if stamp, title, ok := strings.Cut(caption, " · "); ok && title != "" {
					if _, err := time.Parse("2006-01-02", stamp); err == nil {
						caption = title
					}
				}
			}
			ui.Text(caption).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(font), s.TextColor(p.text)).Tooltip(pager.Label)
		}
		if multiple {
			if !compact || width >= 160 {
				ui.Textf("%d / %d", pager.Index+1, pager.Total).Style(s.NoShrink(true), s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.muted))
			}
			arrow("›", 1)
			if compact {
				more()
			}
		}
	})
	if density == coverExpanded && pager.ShowProgress {
		renderPagerProgress(p, id, pager.Index, pager.Total, deck.selectAt)
	}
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
	openSig := bindOpenSig(open, a.bump)
	el.OnClick(func() {
		*open = !*open
		openSig.Set(*open)
		a.bump()
	})
	ui.PopoverBase(el, openSig, func(panel ui.Element) {
		paperPopoverPanel(p, panel, 184).Children(func() {
			menuItems(func() {
				*open = false
				openSig.Set(false)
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
