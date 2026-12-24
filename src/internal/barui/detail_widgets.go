package barui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/egoist/mygo/ui/video"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

const (
	barVideoMaxBytes   = 128 << 20 // 128 MiB max cached authenticated video
	barVideoFetchLimit = 60 * time.Second
)

func safeExternalURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "mailto":
		return u.Host != "" || strings.ToLower(u.Scheme) == "mailto"
	default:
		return false
	}
}

func safeMediaURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	s := strings.ToLower(u.Scheme)
	return (s == "http" || s == "https") && u.Host != ""
}

func renderSplit(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	var sidebarNode, detailNode *bar.Node
	if len(n.Children) > 0 {
		sidebarNode = n.Children[0]
	}
	if len(n.Children) > 1 {
		detailNode = n.Children[1]
	}
	sidebarW := float32(300)
	if w, ok := PropFloat(props, "sidebarWidth"); ok && w > 0 {
		sidebarW = clampF(w, 180, 520)
	}
	collapseW := float32(680)
	if cw, ok := PropFloat(props, "collapseWidth"); ok && cw > 0 {
		collapseW = clampF(cw, 360, 1200)
	}
	activeDetail := propBool(props, "activeDetail", false)
	backLabel, _ := PropString(props, "backLabel")
	if strings.TrimSpace(backLabel) == "" {
		if strings.HasPrefix(strings.ToLower(opts.Lang), "en") {
			backLabel = "Back"
		} else {
			backLabel = "返回"
		}
	}

	c := ui.Current()
	availW := opts.Width
	if availW <= 0 && c != nil {
		availW = c.Size().Get().Width
	}
	if availW <= 0 {
		availW = 860
	}

	key := "split"
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		key = strings.TrimSpace(k)
	}
	var splitSig *ui.Signal[float32]
	if opts.SplitState != nil {
		splitSig = opts.SplitState(key)
	}
	if splitSig == nil {
		splitSig = ui.NewSignal(sidebarW)
	}
	if splitSig.Peek() <= 0 {
		splitSig.Set(sidebarW)
	}

	childOpts := opts
	if childOpts.DefaultImageMaxSide < DefaultDetailImageSide {
		childOpts.DefaultImageMaxSide = DefaultDetailImageSide
	}

	renderBackBar := func() {
		if n.OnBackID == "" {
			return
		}
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(36),
			mygostyle.Padding(0, 12),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Gap(6),
			mygostyle.BorderWidth(0, 0, 1, 0),
			mygostyle.BorderColor(th.Border),
		).Children(func() {
			backBtn := ui.ButtonBase().Style(
				mygostyle.Padding(4, 8),
				mygostyle.Radius(7),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(4),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(th.SurfaceHover)),
			).Children(func() {
				if ic := opts.lookupIcon("chevron-left"); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(th.TextMuted))
				}
				ui.Text(backLabel).Style(mygostyle.FontSize(12.5), mygostyle.FontWeight(500), mygostyle.TextColor(th.Text))
			})
			backBtn.OnClick(func() { opts.fireAction(n.OnBackID) })
		})
	}

	if availW < collapseW {
		col := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0))
		applySizeProps(col, props)
		col.Children(func() {
			if activeDetail && detailNode != nil {
				renderBackBar()
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(0)).Children(func() {
					renderNodeWith(detailNode, th, childOpts, st)
				})
				return
			}
			if sidebarNode != nil {
				renderNodeWith(sidebarNode, th, childOpts, st)
			} else if detailNode != nil {
				renderNodeWith(detailNode, th, childOpts, st)
			}
		})
		return
	}

	wrap := ui.Box().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.MinHeight(0),
		mygostyle.MinWidth(0),
	)
	if h, ok := PropFloat(props, "height"); ok && h > 0 {
		wrap = wrap.Style(mygostyle.Height(h))
	} else if h, ok := PropFloat(props, "preferredHeight"); ok && h > 0 {
		wrap = wrap.Style(mygostyle.Height(h))
	}
	wrap.Children(func() {
		sideOpts := childOpts
		sideOpts.Width = splitSig.Peek()
		detOpts := childOpts
		detOpts.Width = max(260, availW-splitSig.Peek())
		ui.Split(splitSig, func() {
			ui.Column().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
				mygostyle.BorderWidth(0, 1, 0, 0),
				mygostyle.BorderColor(th.Border),
			).Children(func() {
				if sidebarNode != nil {
					renderNodeWith(sidebarNode, th, sideOpts, st)
				}
			})
		}, func() {
			ui.Column().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
			).Children(func() {
				if detailNode != nil {
					renderNodeWith(detailNode, th, detOpts, st)
				}
			})
		}).Reset(sidebarW).Limits(ui.SplitLimits{
			FirstMin:  180,
			FirstMax:  520,
			SecondMin: 260,
		}).Gap(1).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
	})
}

func renderMarkdown(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	text, _ := PropString(props, "text")
	if text == "" {
		text = n.Text
	}
	fontSize := float32(14)
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		fontSize = clampF(fs, 11, 24)
	}
	mdTheme := &markdown.Theme{
		FontSize:            fontSize,
		LineHeight:          1.6,
		Text:                st.pal.Text,
		Muted:               st.pal.TextMuted,
		Link:                th.Accent,
		Strong:              st.pal.Text,
		Code:                st.pal.Text,
		CodeBackground:      th.SurfaceSubtle,
		QuoteBar:            th.BorderStrong,
		QuoteText:           st.pal.TextMuted,
		Rule:                th.Border,
		CodeBlockBackground: th.SurfaceSubtle,
		CodeBlockBorder:     th.Border,
		TableBorder:         th.Border,
		TableHeader:         th.SurfaceSubtle,
		Checkbox:            th.Accent,
	}
	mdOpts := &markdown.Options{
		Theme:    mdTheme,
		WrapCode: propBool(props, "wrapCode", false),
		OnLink: func(dest string) {
			if safeExternalURL(dest) && opts.OnOpenURL != nil {
				opts.OnOpenURL(dest)
			}
		},
		LoadImage: func(imgURL string) (ui.ImageSource, error) {
			ctx, cancel := context.WithTimeout(context.Background(), barImageTimeout)
			defer cancel()
			return LoadBarImageSource(ctx, imgURL, props, opts)
		},
	}
	el := markdown.View(text, mdOpts)
	el.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	applySizeProps(el.Element, props)
}

func renderRichText(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	fontSize := float32(14)
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		fontSize = clampF(fs, 10, 48)
	}
	lineHeight := float32(1.55)
	if lh, ok := PropFloat(props, "lineHeight"); ok && lh > 0 {
		lineHeight = lh
	}
	baseColor := st.pal.Text
	if tc, ok := PropString(props, "textColor"); ok {
		baseColor = th.Resolve(tc, colortheme.RoleText, st.pal, st.rawColor, baseColor)
	}
	rt := ui.RichText(func() {
		spans, hasSpans := props["spans"].([]any)
		if !hasSpans {
			txt, _ := PropString(props, "text")
			if txt == "" {
				txt = n.Text
			}
			ui.Text(txt)
			return
		}
		for _, raw := range spans {
			switch s := raw.(type) {
			case string:
				ui.Text(s)
			case map[string]any:
				txt := asPropStr(s["text"])
				if txt == "" {
					continue
				}
				var attrs []mygostyle.Attr
				if propBool(s, "bold", false) {
					attrs = append(attrs, mygostyle.FontWeight(mygostyle.Semibold))
				}
				if fw, ok := PropFloat(s, "fontWeight"); ok && fw > 0 {
					attrs = append(attrs, mygostyle.FontWeight(mygostyle.Weight(int(fw))))
				}
				if propBool(s, "italic", false) {
					attrs = append(attrs, mygostyle.Italic(true))
				}
				if propBool(s, "code", false) {
					attrs = append(attrs,
						mygostyle.Font("monospace"),
						mygostyle.Background(th.SurfaceSubtle),
						mygostyle.Padding(1, 4),
						mygostyle.Radius(4),
					)
				}
				if propBool(s, "strike", false) {
					attrs = append(attrs, mygostyle.Strikethrough(true))
				}
				if propBool(s, "underline", false) {
					attrs = append(attrs, mygostyle.Underline(true))
				}
				if fs, ok := PropFloat(s, "fontSize"); ok && fs > 0 {
					attrs = append(attrs, mygostyle.FontSize(fs))
				}
				if colStr, ok := PropString(s, "color"); ok {
					col := th.Resolve(colStr, colortheme.RoleText, st.pal, st.rawColor, baseColor)
					attrs = append(attrs, mygostyle.TextColor(col))
				}
				if u, ok := PropString(s, "url"); ok && safeExternalURL(u) {
					target := u
					lnk := ui.Link(txt, target).Style(append([]mygostyle.Attr{mygostyle.TextColor(th.Accent)}, attrs...)...)
					if opts.OnOpenURL != nil {
						lnk.OnClick(func() { opts.OnOpenURL(target) })
					}
					continue
				}
				ui.Text(txt).Style(attrs...)
			}
		}
	}).Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.FontSize(fontSize),
		mygostyle.LineHeight(lineHeight),
		mygostyle.TextColor(baseColor),
	)
	applySizeProps(rt, props)
}

type galleryItem struct {
	Src     string
	Thumb   string
	Title   string
	Caption string
	Alt     string
}

func parseGalleryItems(props map[string]any) []galleryItem {
	rawItems, ok := props["items"].([]any)
	if !ok || len(rawItems) == 0 {
		return nil
	}
	out := make([]galleryItem, 0, len(rawItems))
	for _, raw := range rawItems {
		switch v := raw.(type) {
		case string:
			if src := strings.TrimSpace(v); src != "" {
				out = append(out, galleryItem{Src: src, Thumb: src})
			}
		case map[string]any:
			src := strings.TrimSpace(asPropStr(v["src"]))
			thumb := strings.TrimSpace(asPropStr(v["thumb"]))
			if src == "" {
				src = thumb
			}
			if thumb == "" {
				thumb = src
			}
			if src == "" {
				continue
			}
			out = append(out, galleryItem{
				Src:     src,
				Thumb:   thumb,
				Title:   strings.TrimSpace(asPropStr(v["title"])),
				Caption: strings.TrimSpace(asPropStr(v["caption"])),
				Alt:     strings.TrimSpace(asPropStr(v["alt"])),
			})
		}
	}
	return out
}

func renderGallery(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	items := parseGalleryItems(props)
	if len(items) == 0 {
		return
	}
	layout := "grid"
	if l, ok := PropString(props, "layout"); ok {
		switch strings.ToLower(strings.TrimSpace(l)) {
		case "grid", "carousel", "strip":
			layout = strings.ToLower(strings.TrimSpace(l))
		}
	}
	gap := float32(8)
	if g, ok := PropFloat(props, "gap"); ok && g >= 0 {
		gap = g
	}
	radius := float32(10)
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	initIdx := 0
	if sel, ok := PropFloat(props, "selected"); ok {
		initIdx = max(0, min(len(items)-1, int(sel)))
	}
	idxSig := ui.NewSignal(initIdx)
	lightboxOpen := ui.NewSignal(false)

	imgBaseProps := make(map[string]any, len(props))
	for _, k := range []string{"auth", "credentials", "referer", "headers", "resolution", "maxSide"} {
		if v, ok := props[k]; ok {
			imgBaseProps[k] = v
		}
	}

	makeTileImgProps := func(src string, w, h float32, fit string, r float32) map[string]any {
		p := make(map[string]any, len(imgBaseProps)+5)
		for k, v := range imgBaseProps {
			p[k] = v
		}
		p["src"] = src
		p["fit"] = fit
		p["radius"] = r
		if w > 0 {
			p["width"] = w
		} else {
			p["fillWidth"] = true
		}
		if h > 0 {
			p["height"] = h
		} else {
			p["fillHeight"] = true
		}
		return p
	}

	selectAt := func(idx int) {
		if idx < 0 {
			idx = len(items) - 1
		} else if idx >= len(items) {
			idx = 0
		}
		idxSig.Set(idx)
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, idx)
		}
	}

	if layout == "carousel" {
		stageH := float32(300)
		if h, ok := PropFloat(props, "height"); ok && h > 0 {
			stageH = clampF(h, 160, 720)
		}
		col := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(gap))
		applySizeProps(col, props)
		col.Children(func() {
			ui.Dynamic(func() {
				idx := max(0, min(len(items)-1, idxSig.Get()))
				cur := items[idx]
				stage := ui.Box().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Height(stageH),
					mygostyle.Radius(radius),
					mygostyle.Overflow(mygostyle.Clip),
					mygostyle.Background(th.SurfaceSubtle),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(th.Border),
				)
				stage.Children(func() {
					imgNode := &bar.Node{Type: "Image", Props: makeTileImgProps(cur.Src, 0, stageH, "contain", 0)}
					renderImage(imgNode, th, opts, st)

					clickLayer := ui.ButtonBase().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Left(0), mygostyle.Top(0),
						mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						mygostyle.Cursor(mygostyle.CursorPointer),
					)
					clickLayer.OnClick(func() { lightboxOpen.Set(true) })

					if len(items) > 1 {
						navY := max(8, (stageH-32)/2)
						navBtn := func(symbol string, delta int, right bool) {
							attrs := []mygostyle.Attr{
								mygostyle.Position(mygostyle.Absolute),
								mygostyle.Top(navY),
								mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16),
								mygostyle.Background(mygostyle.RGBA(15, 23, 42, 0.58)),
								mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.2)),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Cursor(mygostyle.CursorPointer),
							}
							if right {
								attrs = append(attrs, mygostyle.Right(10))
							} else {
								attrs = append(attrs, mygostyle.Left(10))
							}
							ui.ButtonBase().Style(attrs...).OnClick(func() {
								selectAt(idx + delta)
							}).Children(func() {
								ui.Text(symbol).Style(mygostyle.FontSize(17), mygostyle.FontWeight(mygostyle.Semibold), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")), mygostyle.NoWrap(true))
							})
						}
						navBtn("‹", -1, false)
						navBtn("›", 1, true)
					}

					ui.Row().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Right(10), mygostyle.Bottom(10),
						mygostyle.Padding(3, 8), mygostyle.Radius(99),
						mygostyle.Background(mygostyle.RGBA(15, 23, 42, 0.64)),
						mygostyle.Align(mygostyle.Center),
					).Children(func() {
						ui.Textf("%d / %d", idx+1, len(items)).Style(
							mygostyle.FontSize(11), mygostyle.FontWeight(500),
							mygostyle.FontFeatures("tnum"),
							mygostyle.TextColor(mygostyle.Hex("#FFFFFF")),
							mygostyle.NoWrap(true),
						)
					})
				})
				if cur.Title != "" || cur.Caption != "" {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(2)).Children(func() {
						if cur.Title != "" {
							ui.Text(cur.Title).Style(mygostyle.FontSize(12.5), mygostyle.FontWeight(600), mygostyle.TextColor(st.pal.Text))
						}
						if cur.Caption != "" {
							ui.Text(cur.Caption).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(st.pal.TextMuted))
						}
					})
				}
			})
			if len(items) > 1 {
				ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(62)).Children(func() {
					ui.Row().Style(mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
						for i, it := range items {
							i, it := i, it
							ui.Dynamic(func() {
								active := idxSig.Get() == i
								borderCol := th.Border
								borderW := float32(1)
								if active {
									borderCol = th.Accent
									borderW = 2
								}
								tb := ui.ButtonBase().Style(
									mygostyle.Width(76), mygostyle.Height(52),
									mygostyle.Radius(7), mygostyle.Overflow(mygostyle.Clip),
									mygostyle.BorderWidth(borderW), mygostyle.BorderColor(borderCol),
									mygostyle.Cursor(mygostyle.CursorPointer),
									mygostyle.NoShrink(true),
								).OnClick(func() { selectAt(i) })
								tb.Children(func() {
									renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, 76, 52, "cover", 0)}, th, opts, st)
								})
							})
						}
					})
				})
			}
		})
		renderGalleryLightbox(lightboxOpen, items, idxSig, th, opts, st, imgBaseProps)
		return
	}

	if layout == "strip" {
		itemH := float32(128)
		if h, ok := PropFloat(props, "height"); ok && h > 0 {
			itemH = clampF(h, 64, 360)
		}
		itemW := itemH * 4 / 3
		ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(itemH+4)).Children(func() {
			ui.Row().Style(mygostyle.Gap(gap), mygostyle.Align(mygostyle.Center)).Children(func() {
				for i, it := range items {
					i, it := i, it
					tb := ui.ButtonBase().Style(
						mygostyle.Width(itemW), mygostyle.Height(itemH),
						mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
						mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.NoShrink(true),
					).OnClick(func() {
						selectAt(i)
						lightboxOpen.Set(true)
					})
					tb.Children(func() {
						renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, itemW, itemH, "cover", 0)}, th, opts, st)
					})
				}
			})
		})
		renderGalleryLightbox(lightboxOpen, items, idxSig, th, opts, st, imgBaseProps)
		return
	}

	// Default: responsive wrapped thumbnail grid.
	tileW := float32(172)
	tileH := float32(122)
	if h, ok := PropFloat(props, "itemHeight"); ok && h > 0 {
		tileH = clampF(h, 64, 360)
	}
	if w, ok := PropFloat(props, "itemWidth"); ok && w > 0 {
		tileW = clampF(w, 64, 480)
	} else if cols, ok := PropFloat(props, "columns"); ok && cols >= 1 {
		avail := opts.Width
		if avail <= 0 {
			avail = 640
		}
		cCount := clampF(cols, 1, 6)
		tileW = max(84, (avail-gap*(cCount-1))/cCount-2)
	}
	grid := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(gap))
	applySizeProps(grid, props)
	grid.Children(func() {
		for i, it := range items {
			i, it := i, it
			tb := ui.ButtonBase().Style(
				mygostyle.Width(tileW), mygostyle.Height(tileH),
				mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
				mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
				mygostyle.Background(th.SurfaceSubtle),
				mygostyle.Cursor(mygostyle.CursorPointer),
			).OnClick(func() {
				selectAt(i)
				lightboxOpen.Set(true)
			})
			tb.Children(func() {
				renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, tileW, tileH, "cover", 0)}, th, opts, st)
				if it.Title != "" {
					ui.Box().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(0),
						mygostyle.Padding(4, 8),
						mygostyle.Background(mygostyle.RGBA(12, 14, 18, 0.56)),
					).Children(func() {
						ui.Text(it.Title).Style(
							mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")),
							mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
						)
					})
				}
			})
		}
	})
	renderGalleryLightbox(lightboxOpen, items, idxSig, th, opts, st, imgBaseProps)
}

func renderGalleryLightbox(open *ui.Signal[bool], items []galleryItem, idxSig *ui.Signal[int], th Theme, opts RenderOptions, st renderState, baseProps map[string]any) {
	if open == nil || len(items) == 0 {
		return
	}
	zoomSig := ui.NewSignal(mobile.Zoom{Scale: 1})
	fullProps := make(map[string]any, len(baseProps)+2)
	for k, v := range baseProps {
		fullProps[k] = v
	}
	fullProps["resolution"] = "full"

	step := func(delta int) {
		next := idxSig.Peek() + delta
		if next < 0 {
			next = len(items) - 1
		} else if next >= len(items) {
			next = 0
		}
		zoomSig.Set(mobile.Zoom{Scale: 1})
		idxSig.Set(next)
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			mygostyle.Padding(24),
			mygostyle.Background(mygostyle.RGBA(8, 10, 14, 0.84)),
		)
		panel.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
		if len(items) > 1 {
			panel.OverlayShortcut(0, ui.KeyLeft, func() { step(-1) })
			panel.OverlayShortcut(0, ui.KeyRight, func() { step(1) })
		}
		panel.Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MaxWidth(1040),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.MaxHeight(720),
			mygostyle.Radius(14),
			mygostyle.Background(mygostyle.Hex("#0E1015")),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.14)),
			mygostyle.Overflow(mygostyle.Clip),
		).Children(func() {
			ui.Dynamic(func() {
				idx := max(0, min(len(items)-1, idxSig.Get()))
				cur := items[idx]
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(0)).Children(func() {
					mobile.Zoomable(zoomSig, mobile.ZoomOptions{Min: 1, Max: 4, DoubleTap: 2}, func() {
						imgProps := make(map[string]any, len(fullProps)+4)
						for k, v := range fullProps {
							imgProps[k] = v
						}
						imgProps["src"] = cur.Src
						imgProps["fit"] = "contain"
						imgProps["fillWidth"] = true
						imgProps["fillHeight"] = true
						renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
					}).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))

					ui.ButtonBase().Style(
						mygostyle.Position(mygostyle.Absolute), mygostyle.Right(14), mygostyle.Top(14),
						mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16),
						mygostyle.Background(mygostyle.RGBA(15, 23, 42, 0.7)),
						mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.2)),
						mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
						mygostyle.Cursor(mygostyle.CursorPointer),
					).OnClick(func() { open.Set(false) }).Children(func() {
						if ic := opts.lookupIcon("x"); ic != nil {
							ui.Icon(ic).Style(mygostyle.FontSize(15), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
						} else {
							ui.Text("×").Style(mygostyle.FontSize(16), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
						}
					})

					if len(items) > 1 {
						navBtn := func(symbol string, delta int, right bool) {
							attrs := []mygostyle.Attr{
								mygostyle.Position(mygostyle.Absolute), mygostyle.Top(mygostyle.Percent(46)),
								mygostyle.Width(36), mygostyle.Height(36), mygostyle.Radius(18),
								mygostyle.Background(mygostyle.RGBA(15, 23, 42, 0.68)),
								mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.2)),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Cursor(mygostyle.CursorPointer),
							}
							if right {
								attrs = append(attrs, mygostyle.Right(14))
							} else {
								attrs = append(attrs, mygostyle.Left(14))
							}
							ui.ButtonBase().Style(attrs...).OnClick(func() { step(delta) }).Children(func() {
								ui.Text(symbol).Style(mygostyle.FontSize(19), mygostyle.FontWeight(mygostyle.Semibold), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
							})
						}
						navBtn("‹", -1, false)
						navBtn("›", 1, true)
					}

					ui.Dynamic(func() {
						z := zoomSig.Get()
						if z.Scale <= 1.05 {
							return
						}
						ui.ButtonBase().Style(
							mygostyle.Position(mygostyle.Absolute), mygostyle.Left(14), mygostyle.Bottom(12),
							mygostyle.Padding(4, 10), mygostyle.Radius(99),
							mygostyle.Background(mygostyle.RGBA(15, 23, 42, 0.7)),
							mygostyle.Cursor(mygostyle.CursorPointer),
						).OnClick(func() { zoomSig.Set(mobile.Zoom{Scale: 1}) }).Children(func() {
							ui.Textf("%.1f×", z.Scale).Style(mygostyle.FontSize(11), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
						})
					})
				})

				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Padding(12, 16),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Gap(12),
					mygostyle.BorderWidth(1, 0, 0, 0),
					mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.1)),
				).Children(func() {
					ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
						if cur.Title != "" {
							ui.Text(cur.Title).Style(mygostyle.FontSize(13), mygostyle.FontWeight(600), mygostyle.TextColor(mygostyle.Hex("#F0EFEA")), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
						}
						if cur.Caption != "" {
							ui.Text(cur.Caption).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Hex("#9D9A93")), mygostyle.Wrap(true))
						}
					})
					ui.Textf("%d / %d", idx+1, len(items)).Style(mygostyle.FontSize(12), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(mygostyle.Hex("#9D9A93")), mygostyle.NoWrap(true))
				})
			})
		})
	})
}

func formatMediaDuration(d time.Duration) string {
	if d <= 0 {
		return "0:00"
	}
	secs := int(d.Round(time.Second) / time.Second)
	m := secs / 60
	s := secs % 60
	if m >= 60 {
		return fmt.Sprintf("%d:%02d:%02d", m/60, m%60, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func downloadAuthVideo(ctx context.Context, client *http.Client, cacheDir, rawURL string) (string, error) {
	if client == nil {
		return "", errors.New("authenticated video client unavailable")
	}
	if strings.TrimSpace(cacheDir) == "" {
		cacheDir = filepath.Join(os.TempDir(), "scriptboard-bar-videos")
	} else {
		cacheDir = filepath.Join(cacheDir, "videos")
	}
	sum := sha256.Sum256([]byte(rawURL))
	ext := ".mp4"
	if u, err := url.Parse(rawURL); err == nil {
		switch strings.ToLower(path.Ext(u.Path)) {
		case ".mp4", ".mov", ".m4v", ".webm", ".mkv":
			ext = strings.ToLower(path.Ext(u.Path))
		}
	}
	dst := filepath.Join(cacheDir, hex.EncodeToString(sum[:16])+ext)
	if fi, err := os.Stat(dst); err == nil && fi.Size() > 0 && time.Since(fi.ModTime()) < 24*time.Hour {
		return dst, nil
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return "", err
	}
	dlClient := *client
	dlClient.Timeout = barVideoFetchLimit
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &httpError{status: resp.StatusCode}
	}
	tmp, err := os.CreateTemp(cacheDir, ".video-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, barVideoMaxBytes+1))
	closeErr := tmp.Close()
	if err != nil || closeErr != nil || n == 0 || n > barVideoMaxBytes {
		_ = os.Remove(tmpName)
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
		return "", errors.New("video file empty or exceeds 128 MiB limit")
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	return dst, nil
}

type videoOpenState struct {
	player  *ui.VideoPlayer
	loading bool
	errText string
}

func renderVideo(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	src, _ := PropString(props, "src")
	src = strings.TrimSpace(src)
	poster, _ := PropString(props, "poster")
	poster = strings.TrimSpace(poster)
	title, _ := PropString(props, "title")
	caption, _ := PropString(props, "caption")
	controls := propBool(props, "controls", true)
	autoplay := propBool(props, "autoplay", false)
	muted := propBool(props, "muted", false)
	loop := propBool(props, "loop", false)
	height := float32(280)
	if h, ok := PropFloat(props, "height"); ok && h > 0 {
		height = clampF(h, 140, 720)
	}
	radius := float32(12)
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}

	wantsPlay := ui.NewSignal(autoplay && !opts.DisableLiveMedia && safeMediaURL(src))
	stateSig := ui.NewSignal(videoOpenState{})
	var lastOpened string

	wrap := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6))
	applySizeProps(wrap, props)
	wrap.Children(func() {
		stage := ui.Box().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(height),
			mygostyle.Radius(radius),
			mygostyle.Overflow(mygostyle.Clip),
			mygostyle.Background(mygostyle.Hex("#111216")),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(th.Border),
		)
		stage.Children(func() {
			if opts.DisableLiveMedia || !safeMediaURL(src) {
				if poster != "" {
					pProps := map[string]any{"src": poster, "fit": "cover", "fillWidth": true, "fillHeight": true, "radius": float64(0)}
					for _, k := range []string{"auth", "credentials", "referer", "headers", "resolution"} {
						if v, ok := props[k]; ok {
							pProps[k] = v
						}
					}
					renderImage(&bar.Node{Type: "Image", Props: pProps}, th, opts, st)
				}
				renderVideoPosterChrome(opts, src, title, height, nil)
				return
			}

			alive := &atomic.Bool{}
			alive.Store(true)
			var cancelFetch context.CancelFunc
			ui.OnCleanup(func() {
				alive.Store(false)
				if cancelFetch != nil {
					cancelFetch()
				}
				if p := stateSig.Peek().player; p != nil {
					p.Close()
				}
			})

			openVideo := func() {
				if lastOpened == src {
					return
				}
				lastOpened = src
				if old := stateSig.Peek().player; old != nil {
					old.Close()
				}
				stateSig.Set(videoOpenState{loading: true})

				var client *http.Client
				var cacheDir string
				if nodeUsesAuth(props) {
					var authErr error
					client, cacheDir, _, authErr = resolveImageAccess(src, props, opts)
					if authErr != nil {
						stateSig.Set(videoOpenState{errText: authErr.Error()})
						return
					}
				}

				ctx, cancel := context.WithTimeout(context.Background(), barVideoFetchLimit)
				cancelFetch = cancel
				c := ui.Current()
				var post func(func())
				if c != nil {
					post = c.Post
				}
				go func() {
					var player *ui.VideoPlayer
					var openErr error
					if client != nil {
						var localPath string
						localPath, openErr = downloadAuthVideo(ctx, client, cacheDir, src)
						if openErr == nil {
							player, openErr = video.Open(localPath)
						}
					} else {
						player, openErr = video.OpenURL(src)
					}
					if !alive.Load() {
						if player != nil {
							player.Close()
						}
						return
					}
					if openErr == nil && player != nil {
						player.SetLoop(loop).SetMuted(muted)
						player.Play()
					}
					if post == nil {
						if player != nil {
							player.Close()
						}
						return
					}
					post(func() {
						if !alive.Load() {
							if player != nil {
								player.Close()
							}
							return
						}
						if openErr != nil {
							stateSig.Set(videoOpenState{errText: openErr.Error()})
							return
						}
						stateSig.Set(videoOpenState{player: player})
					})
				}()
			}

			ui.Watch(wantsPlay.Get, func(play bool, was bool) {
				if play && !was {
					openVideo()
				}
			})

			ui.Dynamic(func() {
				if !wantsPlay.Get() {
					if poster != "" {
						pProps := map[string]any{"src": poster, "fit": "cover", "fillWidth": true, "fillHeight": true, "radius": float64(0)}
						for _, k := range []string{"auth", "credentials", "referer", "headers", "resolution"} {
							if v, ok := props[k]; ok {
								pProps[k] = v
							}
						}
						renderImage(&bar.Node{Type: "Image", Props: pProps}, th, opts, st)
					}
					renderVideoPosterChrome(opts, src, title, height, func() {
						wantsPlay.Set(true)
					})
					return
				}

				vst := stateSig.Get()
				if vst.loading {
					if poster != "" {
						pProps := map[string]any{"src": poster, "fit": "cover", "fillWidth": true, "fillHeight": true, "radius": float64(0)}
						renderImage(&bar.Node{Type: "Image", Props: pProps}, th, opts, st)
					}
					ui.Column().Style(
						mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0),
						mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						mygostyle.Background(mygostyle.RGBA(10, 12, 16, 0.55)),
						mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(6),
					).Children(func() {
						msg := "正在缓冲视频…"
						if strings.HasPrefix(strings.ToLower(opts.Lang), "en") {
							msg = "Loading video…"
						}
						ui.Text(msg).Style(mygostyle.FontSize(12.5), mygostyle.TextColor(mygostyle.Hex("#F0EFEA")))
					})
					return
				}
				if vst.errText != "" || vst.player == nil {
					ui.Column().Style(
						mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						mygostyle.Padding(16), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(8),
					).Children(func() {
						errMsg := vst.errText
						if errMsg == "" {
							errMsg = video.ErrUnsupported.Error()
						}
						ui.Text(errMsg).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Hex("#F0EFEA")), mygostyle.TextAlign(mygostyle.Center), mygostyle.Wrap(true))
						if safeExternalURL(src) && opts.OnOpenURL != nil {
							label := "在外部打开"
							if strings.HasPrefix(strings.ToLower(opts.Lang), "en") {
								label = "Open Externally"
							}
							ui.ButtonBase().Style(
								mygostyle.Padding(6, 12), mygostyle.Radius(7),
								mygostyle.Background(mygostyle.RGBA(255, 255, 255, 0.14)),
								mygostyle.Cursor(mygostyle.CursorPointer),
							).OnClick(func() { opts.OnOpenURL(src) }).Children(func() {
								ui.Text(label).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
							})
						}
					})
					return
				}

				p := vst.player
				ui.Video(p).Fit(ui.Contain).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))

				if controls {
					renderVideoControls(p, src, opts)
				}
			})
		})

		if title != "" || caption != "" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(2)).Children(func() {
				if title != "" {
					ui.Text(title).Style(mygostyle.FontSize(12.5), mygostyle.FontWeight(600), mygostyle.TextColor(st.pal.Text))
				}
				if caption != "" {
					ui.Text(caption).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(st.pal.TextMuted), mygostyle.Wrap(true))
				}
			})
		}
	})
}

func renderVideoPosterChrome(opts RenderOptions, src, title string, height float32, onPlay func()) {
	ui.Column().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Top(0),
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.Background(mygostyle.RGBA(8, 10, 14, 0.34)),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Gap(8),
	).Children(func() {
		playBtn := ui.ButtonBase().Style(
			mygostyle.Width(48), mygostyle.Height(48), mygostyle.Radius(24),
			mygostyle.Background(mygostyle.RGBA(18, 20, 26, 0.72)),
			mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.28)),
			mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
			mygostyle.Cursor(mygostyle.CursorPointer),
		)
		if onPlay != nil {
			playBtn.OnClick(onPlay)
		} else if safeExternalURL(src) && opts.OnOpenURL != nil {
			playBtn.OnClick(func() { opts.OnOpenURL(src) })
		}
		playBtn.Children(func() {
			if ic := opts.lookupIcon("play"); ic != nil {
				ui.Icon(ic).Style(mygostyle.FontSize(20), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
			} else {
				ui.Text("▶").Style(mygostyle.FontSize(18), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
			}
		})
		if title != "" && height >= 180 {
			ui.Text(title).Style(
				mygostyle.FontSize(12), mygostyle.FontWeight(500),
				mygostyle.TextColor(mygostyle.Hex("#F0EFEA")),
				mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
				mygostyle.Padding(0, 16),
			)
		}
	})
}

func renderVideoControls(p *ui.VideoPlayer, src string, opts RenderOptions) {
	ui.Row().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(10), mygostyle.Right(10), mygostyle.Bottom(10),
		mygostyle.Padding(6, 10),
		mygostyle.Radius(10),
		mygostyle.Background(mygostyle.RGBA(14, 16, 20, 0.72)),
		mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.14)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(8),
	).Children(func() {
		ui.Dynamic(func() {
			playing := p.IsPlaying()
			iconName := "play"
			if playing {
				iconName = "pause"
			}
			ui.ButtonBase().Style(
				mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(6),
				mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(mygostyle.RGBA(255, 255, 255, 0.14))),
			).OnClick(func() {
				if p.IsPlaying() {
					p.Pause()
				} else {
					p.Play()
				}
			}).Children(func() {
				if ic := opts.lookupIcon(iconName); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
				} else if playing {
					ui.Text("❚❚").Style(mygostyle.FontSize(10), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
				} else {
					ui.Text("▶").Style(mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
				}
			})

			pos := p.Position()
			dur := p.Duration()
			ratio := float32(0)
			if dur > 0 {
				ratio = clampF(float32(pos)/float32(dur), 0, 1)
			}
			bar := ui.Box().Style(
				mygostyle.Grow(1), mygostyle.Height(16),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Cursor(mygostyle.CursorPointer),
			)
			barSize := bar.Size()
			bar.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && dur > 0 {
					w := barSize.Peek().Width
					if w > 0 {
						frac := float64(clampF(ev.X/w, 0, 1))
						p.Seek(time.Duration(float64(dur) * frac))
					}
				}
			}).Children(func() {
				ui.Box().Style(
					mygostyle.Width(mygostyle.Fill), mygostyle.Height(4), mygostyle.Radius(2),
					mygostyle.Background(mygostyle.RGBA(255, 255, 255, 0.22)),
					mygostyle.Overflow(mygostyle.Clip),
				).Children(func() {
					ui.Box().Style(
						mygostyle.Width(mygostyle.Percent(ratio*100)),
						mygostyle.Height(mygostyle.Fill),
						mygostyle.Background(mygostyle.Hex("#F0EFEA")),
					)
				})
			})

			ui.Text(formatMediaDuration(pos)+" / "+formatMediaDuration(dur)).Style(
				mygostyle.FontSize(11), mygostyle.FontFeatures("tnum"),
				mygostyle.TextColor(mygostyle.Hex("#D4D4D8")),
				mygostyle.NoWrap(true),
			)

			muted := p.Muted()
			volIcon := "volume-2"
			if muted {
				volIcon = "volume-x"
			}
			ui.ButtonBase().Style(
				mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(6),
				mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(mygostyle.RGBA(255, 255, 255, 0.14))),
			).OnClick(func() { p.SetMuted(!muted) }).Children(func() {
				if ic := opts.lookupIcon(volIcon); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
				}
			})

			if safeExternalURL(src) && opts.OnOpenURL != nil {
				ui.ButtonBase().Style(
					mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(6),
					mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
					mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.Hover(mygostyle.Background(mygostyle.RGBA(255, 255, 255, 0.14))),
				).OnClick(func() { opts.OnOpenURL(src) }).Children(func() {
					if ic := opts.lookupIcon("external-link"); ic != nil {
						ui.Icon(ic).Style(mygostyle.FontSize(13), mygostyle.TextColor(mygostyle.Hex("#FFFFFF")))
					}
				})
			}

			if p.Err() != nil {
				ui.Text(strconv.Itoa(1)+" err").Style(mygostyle.FontSize(10), mygostyle.TextColor(mygostyle.Hex("#DC6B6B")))
			}
		})
	})
}
