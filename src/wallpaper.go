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

func photoDirection(delta int) (string, string) {
	if delta < 0 {
		return tr("上一页"), "chevron-left"
	}
	return tr("下一页"), "chevron-right"
}

// Older cached photos only have a caption beginning with a date.
func photoLabels(img engine.Image) (date, title string) {
	date, title = img.Date, img.Title
	if title == "" {
		title = img.Caption
		if len(title) > 10 {
			if _, err := time.Parse("2006-01-02", title[:10]); err == nil {
				date, title = title[:10], strings.TrimLeft(title[10:], " ·")
			}
		}
	}
	return date, title
}

func (a *app) wallpaperCaption(sc store.Script, deck *imageDeck, stage imageStage, layout coverLayout, density coverDensity, more func()) {
	white := s.Hex("#FFFFFF")
	ink := s.Hex("#08101A")
	pad, heading, height := float32(14), float32(17), float32(106)
	if density == coverExpanded {
		pad, heading, height = 20, 23, 138
	} else if density == coverCompact {
		pad, heading, height = 7, 12, 62
	}
	multiple := len(deck.shown) > 1
	// Reserve contrast for the caption without dimming the full photograph.
	ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Width(s.Fill), s.Height(min(height, layout.height)), ui.GradientFill(ui.LinearGradient{
		Angle: 180, Stops: []ui.GradientStop{
			{At: 0, Color: ink.Alpha(0)}, {At: 0.60, Color: ink.Alpha(0.58)}, {At: 1, Color: ink.Alpha(0.86)},
		},
	})).PassThrough(true)
	ui.Dynamic(func() {
		idx := stage.frame.Get().index
		img := deck.shown[idx]
		date, title := photoLabels(img)
		row := ui.Row().Style(s.Position(s.Absolute), s.Bottom(pad), s.Left(pad), s.Right(pad),
			s.Gap(8), s.Align(s.Center)).PassThrough(true)
		row.Children(func() {
			if density != coverCompact || layout.width >= 184 || !multiple {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).PassThrough(true).Children(func() {
					if density != coverCompact && date != "" {
						ui.Text(strings.ReplaceAll(date, "-", " / ")).Style(s.FontSize(10.5), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(white.Alpha(0.9)))
					}
					ui.Text(firstNonEmpty(title, sc.Name)).Style(s.FontSize(heading), s.FontWeight(650), s.TextColor(white), s.SingleLine(true), s.Ellipsis("…")).Tooltip(img.Caption)
					if density == coverExpanded && img.Location != "" {
						ui.Text(img.Location).Style(s.FontSize(fsSmall), s.TextColor(white.Alpha(0.9)), s.SingleLine(true), s.Ellipsis("…"))
					}
				})
			} else {
				ui.Spacer()
			}
			if !multiple {
				return
			}
			arrow := func(delta int) {
				label, name := photoDirection(delta)
				size := float32(28)
				if density == coverExpanded || a.touchUI() {
					size = 34
				}
				if layout.width < 158 {
					size = 23
				}
				ui.ButtonBase().Key(fmt.Sprintf("cover:%s:%d", sc.ID, delta)).Label(label).Tooltip(label).
					Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(size/2), s.BorderWidth(1),
						s.BorderColor(white.Alpha(0.35)), s.Background(ink.Alpha(0.32)), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(white.Alpha(0.23))), s.Align(s.Center), s.Justify(s.Center)).
					Disabled(!deck.wrap && (idx+delta < 0 || idx+delta >= len(deck.shown))).
					OnClick(func() { deck.turn(delta) }).Children(func() {
					ui.Icon(icon(name)).Style(s.FontSize(15), s.TextColor(white))
				})
			}
			arrow(-1)
			if layout.width >= 252 {
				ui.Textf("%d / %d", idx+1, len(deck.shown)).Style(s.NoShrink(true), s.FontFeatures("tnum"), s.TextColor(white), s.FontSize(fsTiny), s.FontWeight(600))
			}
			arrow(1)
			if density == coverCompact {
				ui.Box().Style(s.Radius(radControl), s.Background(elevatedBG(pal()).Alpha(0.92))).Children(more)
			}
		})
	})
}

// Bind text and every action to the displayed frame, not the script's initial
// page. A cached picture may no longer exist in the live archive.
func (a *app) wallpaperInfo(sc store.Script, img engine.Image, stacked bool, pad float32) {
	p := pal()
	accent := p.accent
	if p.dark {
		accent = p.text.Alpha(0.8)
	}
	date, title := photoLabels(img)
	info := func() {
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(5)).Children(func() {
			if date != "" {
				ui.Text(strings.ReplaceAll(date, "-", " / ")).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(accent), s.FontWeight(600))
			}
			ui.Text(firstNonEmpty(title, sc.Name)).Style(s.FontSize(fsTitle), s.FontWeight(650), s.TextColor(p.text), s.Wrap(true))
			if img.Location != "" || img.Credit != "" {
				ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
					for _, item := range []struct{ symbol, label string }{{"map-pin", img.Location}, {"camera", img.Credit}} {
						if item.label == "" {
							continue
						}
						ui.Row().Style(s.Gap(4), s.MinWidth(0), s.Align(s.Center)).Children(func() {
							ui.Icon(icon(item.symbol)).Style(s.FontSize(12), s.NoShrink(true), s.TextColor(p.muted))
							ui.Text(item.label).Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true), s.MinWidth(0))
						})
					}
				})
			}
			if a.status != "" {
				ui.Text(a.status).Style(s.FontSize(fsTiny), s.TextColor(accent), s.SingleLine(true), s.Ellipsis("…")).Tooltip(a.status)
			}
		})
	}
	actions := func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			primaryBtn(tr("保存图片")).Key("wallpaper-save:" + sc.ID).Style(s.Height(34)).OnClick(func() { a.saveImageFile(img) })
			if isMobile() {
				actionIcon(lucideShare2(), tr("分享"), false).OnClick(func() { a.shareImage(img) })
			}
			if img.URL != "" {
				actionIcon(icon("link"), tr("复制链接"), false).OnClick(func() {
					a.dispatchCardAction(sc, engine.CardAction{Action: "copy:" + img.URL}, &img, nil)
				})
			}
			if img.Source != "" {
				actionIcon(icon("external-link"), tr("打开来源"), false).OnClick(func() {
					a.dispatchCardAction(sc, engine.CardAction{Action: "open_url:" + img.Source}, &img, nil)
				})
			}
			open := ui.NewSignal(false)
			menu := actionIcon(lucideMoreHorizontal(), tr("更多操作"), false).OnClick(func() { open.Set(!open.Peek()) })
			ui.PopoverBase(menu, open, func(panel ui.Element) {
				paperPopoverPanel(p, panel, 190).Children(func() {
					paperMenuRow("trash-2", nil, tr("清空图片历史"), false, true).OnClick(func() {
						open.Set(false)
						a.clearImages(sc)
						a.bump()
					})
				})
			})
		})
	}
	if stacked {
		ui.Column().Style(s.Padding(14, pad), s.Gap(12), s.Width(s.Fill)).Children(func() { info(); actions() })
	} else {
		ui.Row().Style(s.Padding(16, pad), s.Gap(16), s.Width(s.Fill), s.Align(s.Center)).Children(func() { info(); actions() })
	}
}
