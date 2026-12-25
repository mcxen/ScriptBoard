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
	"sort"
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
	barVideoMaxBytes      = 128 << 20 // 128 MiB max cached authenticated video
	barVideoMaxTotalBytes = 256 << 20 // 256 MiB max total cached videos per dir
	barVideoMaxFiles      = 5         // max cached video files per dir
	barVideoTTL           = 24 * time.Hour
	barVideoFetchLimit    = 60 * time.Second
)

// PruneAuthVideoCache deletes expired (> 24h) videos and trims oldest files so
// the directory stays within barVideoMaxFiles and barVideoMaxTotalBytes.
func PruneAuthVideoCache(cacheDir string) {
	pruneAuthVideoCache(cacheDir, "", barVideoMaxTotalBytes, barVideoMaxFiles, barVideoTTL)
}

func pruneAuthVideoCache(cacheDir, keepPath string, maxBytes int64, maxFiles int, ttl time.Duration) {
	if strings.TrimSpace(cacheDir) == "" {
		return
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	type item struct {
		path string
		size int64
		mod  time.Time
		keep bool
	}
	now := time.Now()
	var items []item
	var total int64
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(cacheDir, e.Name())
		fi, err := e.Info()
		if err != nil {
			continue
		}
		if p != keepPath && ttl > 0 && now.Sub(fi.ModTime()) > ttl {
			_ = os.Remove(p)
			continue
		}
		items = append(items, item{path: p, size: fi.Size(), mod: fi.ModTime(), keep: p == keepPath})
		total += fi.Size()
	}
	if (maxFiles <= 0 || len(items) <= maxFiles) && (maxBytes <= 0 || total <= maxBytes) {
		return
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].keep != items[j].keep {
			return !items[i].keep
		}
		return items[i].mod.Before(items[j].mod)
	})
	remaining := len(items)
	for _, it := range items {
		overFiles := maxFiles > 0 && remaining > maxFiles
		overBytes := maxBytes > 0 && total > maxBytes
		if !overFiles && !overBytes {
			break
		}
		if os.Remove(it.path) == nil {
			total -= it.size
			remaining--
		}
	}
}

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
	baseTh := st.themeFor(th)
	isEn := isEnglishLang(opts.Lang)
	var sidebarNode, detailNode *bar.Node
	if len(n.Children) > 0 {
		sidebarNode = n.Children[0]
	}
	if len(n.Children) > 1 {
		detailNode = n.Children[1]
	}
	sidebarW := DetailSplitSidebarWidth
	if w, ok := PropFloat(props, "sidebarWidth"); ok && w > 0 {
		sidebarW = clampF(w, DetailSplitFirstMin, DetailSplitFirstMax)
	}
	collapseW := DetailSplitCollapseWidth
	if cw, ok := PropFloat(props, "collapseWidth"); ok && cw > 0 {
		collapseW = clampF(cw, 360, 1200)
	}
	activeDetail := propBool(props, "activeDetail", false)
	detailTitle, _ := PropString(props, "detailTitle")
	collapsible := propBool(props, "collapsible", false)
	sidebarCollapsed := propBool(props, "sidebarCollapsed", false)
	backLabel, _ := PropString(props, "backLabel")
	if strings.TrimSpace(backLabel) == "" {
		if isEn {
			backLabel = "Back"
		} else {
			backLabel = "返回"
		}
	}

	// Right-pane async & UX state props.
	detailLoading := propBool(props, "detailLoading", false)
	detailRefreshing := propBool(props, "detailRefreshing", false)
	detailSkeleton, _ := PropString(props, "detailSkeleton")
	if strings.TrimSpace(detailSkeleton) == "" {
		detailSkeleton = "article"
	}
	detailError, _ := PropString(props, "detailError")
	detailError = strings.TrimSpace(detailError)
	detailErrorAction, _ := PropString(props, "detailErrorAction")
	detailErrorAction = strings.TrimSpace(detailErrorAction)
	if detailErrorAction == "" {
		if isEn {
			detailErrorAction = "Retry"
		} else {
			detailErrorAction = "重试"
		}
	}
	detailEmpty := propBool(props, "detailEmpty", false) || detailNode == nil
	detailEmptyTitle, _ := PropString(props, "detailEmptyTitle")
	if strings.TrimSpace(detailEmptyTitle) == "" {
		if isEn {
			detailEmptyTitle = "Select an item"
		} else {
			detailEmptyTitle = "选择一项查看详情"
		}
	}
	detailEmptyDesc, _ := PropString(props, "detailEmptyDescription")
	detailEmptyIcon, _ := PropString(props, "detailEmptyIcon")
	if strings.TrimSpace(detailEmptyIcon) == "" {
		detailEmptyIcon = "panel-right"
	}
	detailKey, _ := PropString(props, "detailKey")
	if strings.TrimSpace(detailKey) == "" {
		detailKey, _ = PropString(props, "selectedKey")
	}
	detailKey = strings.TrimSpace(detailKey)

	retryActionID := n.OnRetryID
	if retryActionID == "" {
		retryActionID = n.OnClickID
	}

	c := ui.Current()
	fallbackW := opts.Width
	if fallbackW <= 0 && c != nil {
		fallbackW = c.Size().Get().Width
	}
	if fallbackW <= 0 {
		fallbackW = 860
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

	renderDetailContent := func(detOpts RenderOptions) {
		if detailKey != "" {
			if detOpts.PageKey != "" {
				detOpts.PageKey = detOpts.PageKey + ":split:" + detailKey
			} else {
				detOpts.PageKey = "split:" + key + ":" + detailKey
			}
		}

		paneKey := "split-detail:" + key
		if detailKey != "" {
			paneKey = paneKey + ":" + detailKey
		}

		if detailLoading {
			ui.Column().Key(paneKey + ":loading").Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
				mygostyle.Padding(DetailCanvasPadding),
			).Children(func() {
				renderSkeleton(&bar.Node{
					Type: "Skeleton",
					Props: map[string]any{
						"variant": detailSkeleton,
					},
				}, th, detOpts, st)
			})
			return
		}

		if detailError != "" {
			ui.Column().Key(paneKey + ":error").Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Padding(DetailCanvasPadding),
			).Children(func() {
				errTitle := "加载失败"
				if isEn {
					errTitle = "Failed to load"
				}
				errNode := &bar.Node{
					Type: "EmptyState",
					Props: map[string]any{
						"icon":          "alert-circle",
						"title":         errTitle,
						"description":   detailError,
						"actionLabel":   detailErrorAction,
						"actionVariant": "soft",
					},
					OnClickID: retryActionID,
				}
				renderEmptyState(errNode, th, detOpts, st)
			})
			return
		}

		if detailEmpty {
			ui.Column().Key(paneKey + ":empty").Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.Padding(DetailCanvasPadding),
			).Children(func() {
				emptyNode := &bar.Node{
					Type: "EmptyState",
					Props: map[string]any{
						"icon":        detailEmptyIcon,
						"title":       detailEmptyTitle,
						"description": detailEmptyDesc,
					},
				}
				renderEmptyState(emptyNode, th, detOpts, st)
			})
			return
		}

		ui.Column().Key(paneKey).Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.MinHeight(0),
		).Children(func() {
			if detailRefreshing {
				ui.Row().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Padding(6, 12),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.NoShrink(true),
				).Children(func() {
					ui.Row().Style(
						mygostyle.Padding(3, 10),
						mygostyle.Radius(DetailRadiusPill),
						mygostyle.Background(baseTh.SurfaceSubtle),
						mygostyle.BorderWidth(1),
						mygostyle.BorderColor(st.pal.Border),
						mygostyle.Align(mygostyle.Center),
						mygostyle.Gap(6),
					).Children(func() {
						if ic := detOpts.lookupIcon("refresh-cw"); ic != nil {
							ui.Icon(ic).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(baseTh.Accent), mygostyle.NoShrink(true))
						}
						lbl := "刷新中…"
						if isEn {
							lbl = "Refreshing…"
						}
						ui.Text(lbl).Style(
							mygostyle.FontSize(DetailFontLabel),
							mygostyle.FontWeight(550),
							mygostyle.TextColor(st.pal.TextMuted),
							mygostyle.NoWrap(true),
						)
					})
				})
			}
			ui.Column().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.Grow(1),
				mygostyle.Shrink(1),
				mygostyle.MinWidth(0),
				mygostyle.MinHeight(0),
			).Children(func() {
				renderNodeWith(detailNode, th, detOpts, st)
			})
		})
	}

	renderBackBar := func() {
		if n.OnBackID == "" {
			return
		}
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(DetailBackBarHeight),
			mygostyle.Padding(0, DetailBackBarPadX),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Gap(DetailControlGap),
			mygostyle.BorderWidth(0, 0, 1, 0),
			mygostyle.BorderColor(th.Border),
		).Children(func() {
			backBtn := ui.ButtonBase().Style(
				mygostyle.Padding(4, 8),
				mygostyle.Radius(DetailRadiusItem),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(DetailFieldLabelGap),
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(th.SurfaceHover)),
			).Children(func() {
				if ic := opts.lookupIcon("chevron-left"); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(DetailFontBody), mygostyle.TextColor(th.TextMuted))
				}
				ui.Text(backLabel).Style(mygostyle.FontSize(DetailFontControl), mygostyle.FontWeight(500), mygostyle.TextColor(th.Text))
			})
			backBtn.OnClick(func() { opts.fireAction(n.OnBackID) })
			if strings.TrimSpace(detailTitle) != "" {
				ui.Text(strings.TrimSpace(detailTitle)).Style(
					mygostyle.FontSize(DetailFontControl),
					mygostyle.FontWeight(600),
					mygostyle.TextColor(th.Text),
					mygostyle.SingleLine(true),
					mygostyle.Ellipsis("…"),
					mygostyle.Grow(1),
					mygostyle.MinWidth(0),
				)
			}
		})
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
	applySizeProps(wrap, props)
	measuredOuter := wrap.Size()

	wrap.Children(func() {
		ui.DynamicOn(func() bool {
			availW := measuredOuter.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			return availW < collapseW
		}, func(collapsed bool) {
			availW := measuredOuter.Peek().Width
			if availW <= 0 {
				availW = fallbackW
			}
			if collapsed {
				col := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(0))
				col.Children(func() {
					narrowOpts := childOpts
					narrowOpts.Width = availW
					if activeDetail && (detailNode != nil || detailLoading || detailError != "" || detailEmpty) {
						renderBackBar()
						ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0)).Children(func() {
							renderDetailContent(narrowOpts)
						})
						return
					}
					if sidebarNode != nil {
						renderNodeWith(sidebarNode, th, narrowOpts, st)
					} else {
						renderDetailContent(narrowOpts)
					}
				})
				return
			}

			renderWideDetail := func(width float32) {
				detOpts := childOpts
				detOpts.Width = width
				ui.Column().Style(
					mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
					mygostyle.MinWidth(0), mygostyle.MinHeight(0),
				).Children(func() {
					if !collapsible || n.OnViewChangeID == "" {
						renderDetailContent(detOpts)
						return
					}
					label, iconName := "收起侧栏", "panel-left-close"
					if sidebarCollapsed {
						label, iconName = "展开侧栏", "panel-left-open"
					}
					if isEn {
						label = "Hide sidebar"
						if sidebarCollapsed {
							label = "Show sidebar"
						}
					}
					ui.ButtonBase().Style(
						mygostyle.Padding(5, 8), mygostyle.Gap(DetailFieldLabelGap),
						mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true),
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.Hover(mygostyle.Background(th.SurfaceHover)),
					).Children(func() {
						if ic := opts.lookupIcon(iconName); ic != nil {
							ui.Icon(ic).Style(mygostyle.FontSize(DetailFontBody), mygostyle.TextColor(th.TextMuted))
						}
						ui.Text(label).Style(mygostyle.FontSize(DetailFontControl), mygostyle.TextColor(th.Text))
					}).OnClick(func() { opts.fireActionArg(n.OnViewChangeID, !sidebarCollapsed) })
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0)).Children(func() {
						renderDetailContent(detOpts)
					})
				})
			}
			if collapsible && sidebarCollapsed {
				renderWideDetail(availW)
				return
			}

			maxFirst := min(DetailSplitFirstMax, max(DetailSplitFirstMin, availW-DetailSplitSecondMin))
			if cur := splitSig.Peek(); cur > maxFirst {
				splitSig.Set(maxFirst)
			} else if cur < DetailSplitFirstMin {
				splitSig.Set(DetailSplitFirstMin)
			}
			sideW := clampF(splitSig.Peek(), DetailSplitFirstMin, maxFirst)
			sideOpts := childOpts
			sideOpts.Width = sideW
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
				renderWideDetail(max(DetailSplitSecondMin, availW-sideW-1))
			}).Reset(min(sidebarW, maxFirst)).Limits(ui.SplitLimits{
				FirstMin:  DetailSplitFirstMin,
				FirstMax:  maxFirst,
				SecondMin: DetailSplitSecondMin,
			}).Gap(1).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
		})
	})
}

func renderMarkdown(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	text, _ := PropString(props, "text")
	if text == "" {
		text = n.Text
	}
	fontSize := DetailFontBody
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		fontSize = clampF(fs, 11, 24)
	}
	mdTheme := &markdown.Theme{
		FontSize:            fontSize,
		LineHeight:          DetailMarkdownLineHeight,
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
	fontSize := DetailFontBody
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		fontSize = clampF(fs, 10, 48)
	}
	lineHeight := DetailRichTextLineHeight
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
	Src         string
	Thumb       string
	Title       string
	Caption     string
	Alt         string
	Width       float32
	Height      float32
	AspectRatio float32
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
			if src == "" {
				src = strings.TrimSpace(asPropStr(v["url"]))
			}
			if src == "" {
				src = strings.TrimSpace(asPropStr(v["image"]))
			}
			thumb := strings.TrimSpace(asPropStr(v["thumb"]))
			if thumb == "" {
				thumb = strings.TrimSpace(asPropStr(v["thumbnail"]))
			}
			if src == "" {
				src = thumb
			}
			if thumb == "" {
				thumb = src
			}
			if src == "" {
				continue
			}
			var w, h, ar float32
			if wf, ok := PropFloat(v, "width"); ok && wf > 0 {
				w = wf
			}
			if hf, ok := PropFloat(v, "height"); ok && hf > 0 {
				h = hf
			}
			if r, _, ok := bar.ParseAspectRatio(v["aspectRatio"]); ok && r > 0 {
				ar = float32(r)
			} else if w > 0 && h > 0 {
				ar = clampF(w/h, 0.25, 4.0)
			}
			out = append(out, galleryItem{
				Src:         src,
				Thumb:       thumb,
				Title:       strings.TrimSpace(asPropStr(v["title"])),
				Caption:     strings.TrimSpace(asPropStr(v["caption"])),
				Alt:         strings.TrimSpace(asPropStr(v["alt"])),
				Width:       w,
				Height:      h,
				AspectRatio: ar,
			})
		}
	}
	return out
}

func galleryOrientationBadge(natRatio float32, lang string) string {
	if natRatio <= 0 {
		return ""
	}
	en := strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "en")
	if natRatio <= 0.45 {
		if en {
			return "Long"
		}
		return "长图"
	}
	if natRatio >= 2.6 {
		if en {
			return "Wide"
		}
		return "全景"
	}
	return ""
}

func computeGalleryRowRatio(items []galleryItem, natRatios []float32, start, end int, aspectVal float32, aspectAuto bool, cols int) float32 {
	if !aspectAuto {
		return aspectVal
	}
	var ratios []float32
	for i := start; i < end; i++ {
		r := items[i].AspectRatio
		if r <= 0 && i < len(natRatios) && natRatios[i] > 0 {
			r = natRatios[i]
		}
		if r > 0 {
			ratios = append(ratios, r)
		}
	}
	if len(ratios) == 0 {
		if cols >= 3 {
			return 1.0
		}
		return aspectVal
	}
	// Single-item row keeps closer to natural proportions (clamped against extremes).
	if end-start == 1 {
		return clampF(ratios[0], 0.55, 2.4)
	}
	// Multi-item row averages/medians known ratios into a clean band so mixed
	// portrait + landscape photos never collapse into extreme slivers.
	var sum float32
	for _, r := range ratios {
		sum += clampF(r, 0.75, 1.85)
	}
	return clampF(sum/float32(len(ratios)), 0.75, 1.85)
}

func gallerySingleTileSize(availW float32, natW, natH int, itemRatio float32, hasExplicitAR bool, explicitAR float32) (tileW, tileH float32, fillWidth bool) {
	if availW <= 0 {
		availW = 640
	}
	ratio := explicitAR
	if !hasExplicitAR {
		if itemRatio > 0 {
			ratio = clampF(itemRatio, 0.55, 2.4)
		} else if natW > 0 && natH > 0 {
			ratio = clampF(float32(natW)/float32(natH), 0.55, 2.4)
		} else {
			ratio = 4.0 / 3.0
		}
	}
	if ratio <= 0 {
		ratio = 4.0 / 3.0
	}

	// Avoid stretching small stickers/icons into blurry full-width banners.
	maxW := availW
	if !hasExplicitAR && natW > 0 && natH > 0 && natW <= 320 && natH <= 320 {
		capW := max(float32(natW), 160)
		if capW < maxW {
			maxW = capW
		}
	}

	// Portrait single photo: frame cleanly by clamping height first and deriving
	// proportional width so there is no dead pillarbox or harsh cropping.
	if !hasExplicitAR && ratio < 0.95 {
		tileH = clampF(maxW/ratio, 180, DetailGalleryMaxSingleHeight)
		tileW = clampF(tileH*ratio, min(maxW, 180), maxW)
		return tileW, tileH, tileW >= availW-2
	}

	tileW = maxW
	tileH = clampF(tileW/ratio, 120, DetailGalleryMaxSingleHeight)
	if !hasExplicitAR && tileH >= DetailGalleryMaxSingleHeight && ratio > 0 {
		// If height clamped at max, keep width proportional when natural ratio is
		// near-square on very wide viewports instead of over-stretching horizontally.
		naturalW := tileH * ratio
		if naturalW < tileW && naturalW >= min(availW, 240) {
			tileW = naturalW
		}
	}
	return tileW, tileH, tileW >= availW-2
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
	gap := resolveDetailGap(props, "gap", DetailItemGap)
	radius := DetailRadiusMedia
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	fitDefault := "cover"
	if layout == "carousel" {
		fitDefault = "contain"
	}
	fitMode := fitDefault
	if f, ok := PropString(props, "fit"); ok {
		switch strings.ToLower(strings.TrimSpace(f)) {
		case "cover", "contain", "fill":
			fitMode = strings.ToLower(strings.TrimSpace(f))
		}
	}
	enableLightbox := propBool(props, "lightbox", true)
	showCaptions := propBool(props, "showCaptions", true)
	captionMode := "overlay"
	if cm, ok := PropString(props, "captionMode"); ok {
		switch strings.ToLower(strings.TrimSpace(cm)) {
		case "overlay", "below", "none":
			captionMode = strings.ToLower(strings.TrimSpace(cm))
		}
	}
	if !showCaptions {
		captionMode = "none"
	}
	maxItems := 0
	if mi, ok := PropFloat(props, "maxItems"); ok && mi >= 1 {
		maxItems = int(clampF(mi, 1, 100))
	}

	chrome := detailChrome()
	initIdx := 0
	hasPropSel := false
	if sel, ok := PropFloat(props, "selected"); ok {
		initIdx = max(0, min(len(items)-1, int(sel)))
		hasPropSel = true
	}

	// Persist gallery index and lightbox open state across component re-renders
	// (e.g. background image loading calling $metrix.invalidate()).
	gKey := ""
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		gKey = "key:" + strings.TrimSpace(k)
	} else {
		seq := 0
		if st.gallerySeq != nil {
			*st.gallerySeq++
			seq = *st.gallerySeq
		}
		gKey = "seq:" + strconv.Itoa(seq)
	}
	var gst *GalleryState
	if opts.GalleryState != nil {
		gst = opts.GalleryState(opts.pageScrollKey("gallery:" + gKey))
	}
	if gst == nil {
		gst = NewGalleryState()
	}
	firstSrc := items[0].Src
	if gst.LastFirstSrc != "" && gst.LastFirstSrc != firstSrc {
		gst.Index.Set(initIdx)
		gst.LightboxOpen.Set(false)
		gst.HasPropSel = hasPropSel
		gst.LastPropSel = initIdx
	} else if hasPropSel && (!gst.HasPropSel || gst.LastPropSel != initIdx) {
		gst.Index.Set(initIdx)
		gst.HasPropSel = true
		gst.LastPropSel = initIdx
	} else if gst.Index.Peek() >= len(items) || gst.Index.Peek() < 0 {
		gst.Index.Set(max(0, min(len(items)-1, initIdx)))
	}
	gst.LastFirstSrc = firstSrc
	idxSig := gst.Index
	lightboxOpen := gst.LightboxOpen

	imgBaseProps := make(map[string]any, len(props))
	for _, k := range []string{"auth", "credentials", "referer", "headers", "resolution", "maxSide"} {
		if v, ok := props[k]; ok {
			imgBaseProps[k] = v
		}
	}

	makeTileImgProps := func(src, alt string, w, h float32, fit string, r float32) map[string]any {
		p := make(map[string]any, len(imgBaseProps)+7)
		for k, v := range imgBaseProps {
			p[k] = v
		}
		p["src"] = src
		p["fit"] = fit
		p["radius"] = r
		p["placeholderStatus"] = true
		if alt != "" {
			p["alt"] = alt
		}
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
		col := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap))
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
					imgNode := &bar.Node{Type: "Image", Props: makeTileImgProps(cur.Src, cur.Alt, 0, stageH, fitMode, 0)}
					renderImage(imgNode, th, opts, st)

					if enableLightbox {
						clickLayer := ui.ButtonBase().Style(
							mygostyle.Position(mygostyle.Absolute),
							mygostyle.Left(0), mygostyle.Top(0),
							mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
							mygostyle.Cursor(mygostyle.CursorPointer),
						)
						clickLayer.OnClick(func() { lightboxOpen.Set(true) })
					}

					if len(items) > 1 {
						navY := max(8, (stageH-32)/2)
						navBtn := func(symbol string, delta int, right bool) {
							attrs := []mygostyle.Attr{
								mygostyle.Position(mygostyle.Absolute),
								mygostyle.Top(navY),
								mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16),
								mygostyle.Background(chrome.OverlayBG),
								mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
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
								ui.Text(symbol).Style(mygostyle.FontSize(17), mygostyle.FontWeight(mygostyle.Semibold), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
							})
						}
						navBtn("‹", -1, false)
						navBtn("›", 1, true)
					}

					ui.Row().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Right(10), mygostyle.Bottom(10),
						mygostyle.Padding(3, 8), mygostyle.Radius(DetailRadiusPill),
						mygostyle.Background(chrome.OverlayBG),
						mygostyle.Align(mygostyle.Center),
					).Children(func() {
						ui.Textf("%d / %d", idx+1, len(items)).Style(
							mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(500),
							mygostyle.FontFeatures("tnum"),
							mygostyle.TextColor(chrome.Text),
							mygostyle.NoWrap(true),
						)
					})
				})
				if captionMode != "none" {
					renderDetailCaption(cur.Title, cur.Caption, st)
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
									mygostyle.Radius(DetailRadiusItem), mygostyle.Overflow(mygostyle.Clip),
									mygostyle.BorderWidth(borderW), mygostyle.BorderColor(borderCol),
									mygostyle.Cursor(mygostyle.CursorPointer),
									mygostyle.NoShrink(true),
								).OnClick(func() { selectAt(i) })
								tb.Children(func() {
									renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, 76, 52, "cover", 0)}, th, opts, st)
								})
							})
						}
					})
				})
			}
		})
		if enableLightbox {
			renderGalleryLightbox(lightboxOpen, items, idxSig, selectAt, th, opts, st, imgBaseProps)
		}
		return
	}

	// Resolve aspect ratio (default 4:3 for multi-image grids; auto for single
	// image when aspectRatio is omitted or explicitly set to "auto").
	aspectVal := float32(4.0 / 3.0)
	aspectAuto := false
	hasExplicitAR := false
	if r, isAuto, ok := bar.ParseAspectRatio(props["aspectRatio"]); ok {
		if isAuto {
			aspectAuto = true
		} else if r > 0 {
			aspectVal = float32(r)
			hasExplicitAR = true
		}
	}

	if layout == "strip" {
		itemH := float32(128)
		if h, ok := PropFloat(props, "height"); ok && h > 0 {
			itemH = clampF(h, 64, 360)
		}
		ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(itemH+4)).Children(func() {
			ui.Row().Style(mygostyle.Gap(gap), mygostyle.Align(mygostyle.Center)).Children(func() {
				for i, it := range items {
					i, it := i, it
					ratio := aspectVal
					if aspectAuto {
						if it.AspectRatio > 0 {
							ratio = it.AspectRatio
						} else if nw, nh, ok := lookupImageDimensions(it.Thumb, imgBaseProps, opts); ok && nh > 0 {
							ratio = clampF(float32(nw)/float32(nh), 0.5, 2.5)
						}
					}
					itemW := clampF(itemH*ratio, 64, 420)
					tb := ui.ButtonBase().Style(
						mygostyle.Width(itemW), mygostyle.Height(itemH),
						mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
						mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
						mygostyle.Background(th.SurfaceSubtle),
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.Hover(mygostyle.BorderColor(th.Accent)),
						mygostyle.NoShrink(true),
					).OnClick(func() {
						selectAt(i)
						if enableLightbox {
							lightboxOpen.Set(true)
						}
					})
					tb.Children(func() {
						renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, itemW, itemH, fitMode, 0)}, th, opts, st)
					})
				}
			})
		})
		if enableLightbox {
			renderGalleryLightbox(lightboxOpen, items, idxSig, selectAt, th, opts, st, imgBaseProps)
		}
		return
	}

	// Legacy fixed-tile mode when explicit itemWidth is supplied.
	fixedW, hasFixedW := PropFloat(props, "itemWidth")
	fixedH, hasFixedH := PropFloat(props, "itemHeight")
	if hasFixedW && fixedW > 0 {
		tileW := clampF(fixedW, 64, 480)
		tileH := float32(122)
		if hasFixedH && fixedH > 0 {
			tileH = clampF(fixedH, 64, 360)
		} else {
			tileH = clampF(tileW/aspectVal, 64, 360)
		}
		visCount := len(items)
		if maxItems > 0 && visCount > maxItems {
			visCount = maxItems
		}
		overflow := len(items) - visCount
		grid := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(gap))
		applySizeProps(grid, props)
		grid.Children(func() {
			for i := 0; i < visCount; i++ {
				i, it := i, items[i]
				tb := ui.ButtonBase().Style(
					mygostyle.Width(tileW), mygostyle.Height(tileH),
					mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
					mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
					mygostyle.Background(th.SurfaceSubtle),
					mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.Hover(mygostyle.BorderColor(th.Accent)),
				).OnClick(func() {
					selectAt(i)
					if enableLightbox {
						lightboxOpen.Set(true)
					}
				})
				tb.Children(func() {
					renderImage(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, tileW, tileH, fitMode, 0)}, th, opts, st)
					if overflow > 0 && i == visCount-1 {
						renderGalleryOverflowScrim(overflow, chrome)
					} else if captionMode == "overlay" && (it.Title != "" || it.Caption != "") {
						renderGalleryOverlayCaption(it.Title, it.Caption, tileH, chrome)
					}
				})
			}
		})
		if enableLightbox {
			renderGalleryLightbox(lightboxOpen, items, idxSig, selectAt, th, opts, st, imgBaseProps)
		}
		return
	}

	// Responsive container-width breakpoint grid with item-count balancing,
	// aspect-ratio preservation, orientation badges, and +N truncation.
	explicitCols := 0
	if cols, ok := PropFloat(props, "columns"); ok && cols >= 1 {
		explicitCols = int(clampF(cols, 1, 6))
	}
	minColW := DetailGalleryMinColWidth
	if explicitCols > 0 {
		minColW = 112
	}
	if mw, ok := PropFloat(props, "minColumnWidth"); ok && mw >= 60 {
		minColW = clampF(mw, 60, 600)
	}
	visCount := len(items)
	if maxItems > 0 && visCount > maxItems {
		visCount = maxItems
	}
	overflow := len(items) - visCount
	fallbackW := resolveContainerWidth(opts)

	// Pre-populate known natural dimensions (declared props or cached/sync images)
	// and bump dimRev once if an async remote image reports dimensions later.
	natDims := make([][2]int, visCount)
	natRatios := make([]float32, visCount)
	for i := 0; i < visCount; i++ {
		if items[i].Width > 0 && items[i].Height > 0 {
			natDims[i] = [2]int{int(items[i].Width), int(items[i].Height)}
			natRatios[i] = items[i].Width / items[i].Height
		} else if nw, nh, ok := lookupImageDimensions(items[i].Thumb, imgBaseProps, opts); ok && nw > 0 && nh > 0 {
			natDims[i] = [2]int{nw, nh}
			natRatios[i] = float32(nw) / float32(nh)
		}
	}
	dimRev := ui.NewSignal(0)
	onItemDims := func(idx int) func(w, h int) {
		return func(w, h int) {
			if idx < 0 || idx >= len(natDims) || w <= 0 || h <= 0 {
				return
			}
			if natDims[idx][0] == w && natDims[idx][1] == h {
				return
			}
			natDims[idx] = [2]int{w, h}
			natRatios[idx] = float32(w) / float32(h)
			dimRev.Set(dimRev.Peek() + 1)
		}
	}

	outer := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	applySizeProps(outer, props)
	measured := outer.Size()
	outer.Children(func() {
		ui.Dynamic(func() {
			_ = dimRev.Get()
			availW := measured.Get().Width
			if availW <= 0 {
				availW = fallbackW
			}
			cols := ComputeGalleryColumns(availW, visCount, explicitCols, minColW, 6, gap)

			// Single-image dedicated framing: preserve natural aspect ratio, avoid
			// giant pillarboxes or blurry upscaling of small images.
			if visCount == 1 && explicitCols <= 1 {
				it := items[0]
				tileW, tileH, fillW := gallerySingleTileSize(availW, natDims[0][0], natDims[0][1], it.AspectRatio, hasExplicitAR, aspectVal)
				if hasFixedH && fixedH > 0 {
					tileH = clampF(fixedH, 64, DetailGalleryMaxSingleHeight)
				}
				singleFit := fitMode
				if _, explicitFit := PropString(props, "fit"); !explicitFit {
					singleFit = "cover"
				}
				wrapAttrs := []mygostyle.Attr{mygostyle.MinWidth(0), mygostyle.Gap(6)}
				if fillW {
					wrapAttrs = append(wrapAttrs, mygostyle.Width(mygostyle.Fill))
				} else {
					wrapAttrs = append(wrapAttrs, mygostyle.Width(tileW))
				}
				ui.Column().Style(wrapAttrs...).Children(func() {
					tbAttrs := []mygostyle.Attr{
						mygostyle.Height(tileH),
						mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
						mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
						mygostyle.Background(th.SurfaceSubtle),
						mygostyle.Cursor(mygostyle.CursorPointer),
						mygostyle.Hover(mygostyle.BorderColor(th.Accent)),
					}
					if fillW {
						tbAttrs = append(tbAttrs, mygostyle.Width(mygostyle.Fill))
					} else {
						tbAttrs = append(tbAttrs, mygostyle.Width(tileW))
					}
					tb := ui.ButtonBase().Style(tbAttrs...).OnClick(func() {
						selectAt(0)
						if enableLightbox {
							lightboxOpen.Set(true)
						}
					})
					tb.Children(func() {
						renderImageWithDims(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, 0, tileH, singleFit, 0)}, th, opts, st, onItemDims(0))
						if badge := galleryOrientationBadge(natRatios[0], opts.Lang); badge != "" {
							renderGalleryCornerBadge(badge, chrome)
						}
						if overflow > 0 {
							renderGalleryOverflowScrim(overflow, chrome)
						} else if captionMode == "overlay" && (it.Title != "" || it.Caption != "") {
							renderGalleryOverlayCaption(it.Title, it.Caption, tileH, chrome)
						}
					})
					if captionMode == "below" && (it.Title != "" || it.Caption != "") {
						renderDetailCaption(it.Title, it.Caption, st)
					}
				})
				return
			}

			tileW := max(float32(64), (availW-gap*float32(cols-1))/float32(cols))
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
				for start := 0; start < visCount; start += cols {
					end := min(visCount, start+cols)
					rowRatio := computeGalleryRowRatio(items, natRatios, start, end, aspectVal, aspectAuto, cols)
					rowH := clampF(tileW/rowRatio, DetailGalleryMinTileHeight, DetailGalleryMaxTileHeight)
					if hasFixedH && fixedH > 0 {
						rowH = clampF(fixedH, 64, DetailGalleryMaxSingleHeight)
					}

					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Stretch)).Children(func() {
						for i := start; i < end; i++ {
							i, it := i, items[i]
							isLastOverflow := overflow > 0 && i == visCount-1
							if captionMode == "below" {
								ui.Column().Style(
									mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
									mygostyle.Gap(5),
								).Children(func() {
									tb := ui.ButtonBase().Style(
										mygostyle.Width(mygostyle.Fill),
										mygostyle.Height(rowH),
										mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
										mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
										mygostyle.Background(th.SurfaceSubtle),
										mygostyle.Cursor(mygostyle.CursorPointer),
										mygostyle.Hover(mygostyle.BorderColor(th.Accent)),
									).OnClick(func() {
										selectAt(i)
										if enableLightbox {
											lightboxOpen.Set(true)
										}
									})
									tb.Children(func() {
										renderImageWithDims(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, 0, rowH, fitMode, 0)}, th, opts, st, onItemDims(i))
										if !isLastOverflow && rowH >= 96 {
											if badge := galleryOrientationBadge(natRatios[i], opts.Lang); badge != "" {
												renderGalleryCornerBadge(badge, chrome)
											}
										}
										if isLastOverflow {
											renderGalleryOverflowScrim(overflow, chrome)
										}
									})
									if it.Title != "" || it.Caption != "" {
										ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
											if it.Title != "" {
												ui.Text(it.Title).Style(
													mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(600),
													mygostyle.TextColor(st.pal.Text),
													mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
												)
											}
											if it.Caption != "" {
												ui.Text(it.Caption).Style(
													mygostyle.FontSize(DetailFontLabel),
													mygostyle.TextColor(st.pal.TextMuted),
													mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
												)
											}
										})
									}
								})
								continue
							}

							tb := ui.ButtonBase().Style(
								mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
								mygostyle.Height(rowH),
								mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip),
								mygostyle.BorderWidth(1), mygostyle.BorderColor(th.Border),
								mygostyle.Background(th.SurfaceSubtle),
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.BorderColor(th.Accent)),
							).OnClick(func() {
								selectAt(i)
								if enableLightbox {
									lightboxOpen.Set(true)
								}
							})
							tb.Children(func() {
								renderImageWithDims(&bar.Node{Type: "Image", Props: makeTileImgProps(it.Thumb, it.Alt, 0, rowH, fitMode, 0)}, th, opts, st, onItemDims(i))
								if !isLastOverflow && rowH >= 96 {
									if badge := galleryOrientationBadge(natRatios[i], opts.Lang); badge != "" {
										renderGalleryCornerBadge(badge, chrome)
									}
								}
								if isLastOverflow {
									renderGalleryOverflowScrim(overflow, chrome)
								} else if captionMode == "overlay" && (it.Title != "" || it.Caption != "") {
									renderGalleryOverlayCaption(it.Title, it.Caption, rowH, chrome)
								}
							})
						}
						for pad := end - start; pad < cols; pad++ {
							ui.Box().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
						}
					})
				}
			})
		})
	})
	if enableLightbox {
		renderGalleryLightbox(lightboxOpen, items, idxSig, selectAt, th, opts, st, imgBaseProps)
	}
}

func renderGalleryCornerBadge(label string, chrome detailChromePalette) {
	ui.Row().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Top(7), mygostyle.Right(7),
		mygostyle.Padding(2, 6),
		mygostyle.Radius(DetailRadiusPill),
		mygostyle.Background(chrome.OverlayStrong),
		mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
	).Children(func() {
		ui.Text(label).Style(
			mygostyle.FontSize(10), mygostyle.FontWeight(600),
			mygostyle.TextColor(chrome.Text),
			mygostyle.NoWrap(true),
		)
	})
}

func renderGalleryOverflowScrim(extra int, chrome detailChromePalette) {
	ui.Column().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0),
		mygostyle.Background(mygostyle.RGBA(10, 12, 16, 0.58)),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
	).Children(func() {
		ui.Textf("+%d", extra).Style(
			mygostyle.FontSize(22), mygostyle.FontWeight(700),
			mygostyle.FontFeatures("tnum"),
			mygostyle.TextColor(chrome.Text),
			mygostyle.NoWrap(true),
		)
	})
}

func renderGalleryOverlayCaption(title, caption string, rowH float32, chrome detailChromePalette) {
	ui.Column().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(0),
		mygostyle.Padding(16, 9, 6, 9),
		mygostyle.Gap(1),
		ui.GradientFill(ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: mygostyle.RGBA(10, 12, 16, 0.0), At: 0},
				{Color: mygostyle.RGBA(10, 12, 16, 0.58), At: 0.45},
				{Color: mygostyle.RGBA(10, 12, 16, 0.84), At: 1},
			},
		}),
	).Children(func() {
		if title != "" {
			ui.Text(title).Style(
				mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(600),
				mygostyle.TextColor(chrome.Text),
				mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
			)
		}
		if caption != "" && (title == "" || rowH >= 120) {
			capCol := chrome.TextPrimary
			capSize := float32(DetailFontLabel)
			if title != "" {
				capCol = chrome.TextMuted
				capSize = 10.5
			}
			ui.Text(caption).Style(
				mygostyle.FontSize(capSize),
				mygostyle.TextColor(capCol),
				mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
			)
		}
	})
}

func renderGalleryLightbox(open *ui.Signal[bool], items []galleryItem, idxSig *ui.Signal[int], onStep func(int), th Theme, opts RenderOptions, st renderState, baseProps map[string]any) {
	if open == nil || len(items) == 0 {
		return
	}
	chrome := detailChrome()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// Allocate zoom signal & full-resolution image props lazily only when open.
		zoomSig := ui.NewSignal(mobile.Zoom{Scale: 1})
		fullProps := make(map[string]any, len(baseProps)+2)
		for k, v := range baseProps {
			fullProps[k] = v
		}
		fullProps["resolution"] = "full"

		jumpTo := func(next int) {
			if next < 0 {
				next = len(items) - 1
			} else if next >= len(items) {
				next = 0
			}
			zoomSig.Set(mobile.Zoom{Scale: 1})
			if onStep != nil {
				onStep(next)
			} else {
				idxSig.Set(next)
			}
		}
		step := func(delta int) {
			jumpTo(idxSig.Peek() + delta)
		}
		adjustZoom := func(delta float32) {
			cur := zoomSig.Peek()
			nextScale := clampF(cur.Scale+delta, 1, 4)
			if nextScale <= 1.02 {
				zoomSig.Set(mobile.Zoom{Scale: 1})
				return
			}
			cur.Scale = nextScale
			zoomSig.Set(cur)
		}
		resetZoom := func() {
			zoomSig.Set(mobile.Zoom{Scale: 1})
		}

		pad := float32(24)
		if c := ui.Current(); c != nil {
			if w := c.Size().Peek().Width; w > 0 && w < 520 {
				pad = 12
			}
		}
		backdrop.Style(
			mygostyle.Padding(pad),
			mygostyle.Background(chrome.BackdropBG),
		)
		panel.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
		panel.OverlayShortcut(0, ui.KeyEqual, func() { adjustZoom(0.5) })
		panel.OverlayShortcut(ui.Shift, ui.KeyEqual, func() { adjustZoom(0.5) })
		panel.OverlayShortcut(0, ui.KeyMinus, func() { adjustZoom(-0.5) })
		panel.OverlayShortcut(0, ui.Key0, resetZoom)
		if len(items) > 1 {
			panel.OverlayShortcut(0, ui.KeyLeft, func() { step(-1) })
			panel.OverlayShortcut(0, ui.KeyRight, func() { step(1) })
			panel.OverlayShortcut(0, ui.KeyHome, func() { jumpTo(0) })
			panel.OverlayShortcut(0, ui.KeyEnd, func() { jumpTo(len(items) - 1) })
		}
		panel.Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MaxWidth(1040),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.MaxHeight(740),
			mygostyle.Radius(DetailRadiusLightbox),
			mygostyle.Background(chrome.LightboxBG),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(chrome.OverlaySubtle),
			mygostyle.Overflow(mygostyle.Clip),
		).Children(func() {
			ui.Dynamic(func() {
				idx := max(0, min(len(items)-1, idxSig.Get()))
				cur := items[idx]
				// Warm adjacent slides at full resolution so next/prev switches avoid placeholder flash.
				if len(items) > 1 {
					prevIdx := (idx - 1 + len(items)) % len(items)
					nextIdx := (idx + 1) % len(items)
					preloadBarImageAsync(items[nextIdx].Src, fullProps, opts)
					if prevIdx != nextIdx {
						preloadBarImageAsync(items[prevIdx].Src, fullProps, opts)
					}
				}
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(0)).Children(func() {
					mobile.Zoomable(zoomSig, mobile.ZoomOptions{Min: 1, Max: 4, DoubleTap: 2}, func() {
						imgProps := make(map[string]any, len(fullProps)+7)
						for k, v := range fullProps {
							imgProps[k] = v
						}
						imgProps["src"] = cur.Src
						if cur.Thumb != "" {
							imgProps["thumbSrc"] = cur.Thumb
						}
						imgProps["fit"] = "contain"
						imgProps["fillWidth"] = true
						imgProps["fillHeight"] = true
						imgProps["placeholderStatus"] = true
						imgProps["noTransition"] = true
						if cur.Alt != "" {
							imgProps["alt"] = cur.Alt
						}
						renderImage(&bar.Node{Type: "Image", Props: imgProps}, th, opts, st)
					}).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))

					// Top-right toolbar: zoom controls (- / scale / +) + close button.
					ui.Row().Style(
						mygostyle.Position(mygostyle.Absolute), mygostyle.Right(14), mygostyle.Top(14),
						mygostyle.Align(mygostyle.Center), mygostyle.Gap(6),
					).Children(func() {
						ui.Row().Style(
							mygostyle.Padding(2, 4),
							mygostyle.Radius(DetailRadiusPill),
							mygostyle.Background(chrome.OverlayStrong),
							mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
							mygostyle.Align(mygostyle.Center), mygostyle.Gap(2),
						).Children(func() {
							ui.ButtonBase().Style(
								mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(13),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
							).OnClick(func() { adjustZoom(-0.5) }).Children(func() {
								ui.Text("−").Style(mygostyle.FontSize(14), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
							})
							ui.Dynamic(func() {
								z := zoomSig.Get()
								ui.ButtonBase().Style(
									mygostyle.Padding(3, 6), mygostyle.Radius(DetailRadiusPill),
									mygostyle.Cursor(mygostyle.CursorPointer),
									mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
								).OnClick(resetZoom).Children(func() {
									ui.Textf("%d%%", int(z.Scale*100+0.5)).Style(
										mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(500),
										mygostyle.FontFeatures("tnum"),
										mygostyle.TextColor(chrome.TextPrimary),
										mygostyle.NoWrap(true),
									)
								})
							})
							ui.ButtonBase().Style(
								mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(13),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
							).OnClick(func() { adjustZoom(0.5) }).Children(func() {
								ui.Text("+").Style(mygostyle.FontSize(14), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.Text), mygostyle.NoWrap(true))
							})
						})

						ui.ButtonBase().Style(
							mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16),
							mygostyle.Background(chrome.OverlayStrong),
							mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
							mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
							mygostyle.Cursor(mygostyle.CursorPointer),
							mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
						).OnClick(func() { open.Set(false) }).Children(func() {
							if ic := opts.lookupIcon("x"); ic != nil {
								ui.Icon(ic).Style(mygostyle.FontSize(15), mygostyle.TextColor(chrome.Text))
							} else {
								ui.Text("×").Style(mygostyle.FontSize(16), mygostyle.TextColor(chrome.Text))
							}
						})
					})

					if len(items) > 1 {
						navBtn := func(symbol string, delta int, right bool) {
							attrs := []mygostyle.Attr{
								mygostyle.Position(mygostyle.Absolute), mygostyle.Top(mygostyle.Percent(46)),
								mygostyle.Width(36), mygostyle.Height(36), mygostyle.Radius(18),
								mygostyle.Background(chrome.OverlayStrong),
								mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Cursor(mygostyle.CursorPointer),
								mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
							}
							if right {
								attrs = append(attrs, mygostyle.Right(14))
							} else {
								attrs = append(attrs, mygostyle.Left(14))
							}
							ui.ButtonBase().Style(attrs...).OnClick(func() { step(delta) }).Children(func() {
								ui.Text(symbol).Style(mygostyle.FontSize(19), mygostyle.FontWeight(mygostyle.Semibold), mygostyle.TextColor(chrome.Text))
							})
						}
						navBtn("‹", -1, false)
						navBtn("›", 1, true)
					}
				})

				ui.Column().Style(
					mygostyle.Width(mygostyle.Fill),
					mygostyle.Padding(10, 16),
					mygostyle.Gap(8),
					mygostyle.BorderWidth(1, 0, 0, 0),
					mygostyle.BorderColor(chrome.OverlaySubtle),
				).Children(func() {
					ui.Row().Style(
						mygostyle.Width(mygostyle.Fill),
						mygostyle.Align(mygostyle.Center),
						mygostyle.Gap(DetailGroupGap),
					).Children(func() {
						ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
							if cur.Title != "" {
								ui.Text(cur.Title).Style(mygostyle.FontSize(13), mygostyle.FontWeight(600), mygostyle.TextColor(chrome.TextPrimary), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
							}
							if cur.Caption != "" {
								ui.Text(cur.Caption).Style(mygostyle.FontSize(12), mygostyle.TextColor(chrome.TextMuted), mygostyle.Wrap(true))
							}
						})
						ui.Textf("%d / %d", idx+1, len(items)).Style(mygostyle.FontSize(12), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(chrome.TextPrimary), mygostyle.NoWrap(true))
					})

					if len(items) > 1 {
						ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(46)).Children(func() {
							ui.Row().Style(mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
								for i, it := range items {
									i, it := i, it
									active := i == idx
									borderCol := chrome.OverlaySubtle
									borderW := float32(1)
									op := float32(0.68)
									if active {
										borderCol = th.Accent
										borderW = 2
										op = 1
									}
									tb := ui.ButtonBase().Style(
										mygostyle.Width(56), mygostyle.Height(40),
										mygostyle.Radius(6), mygostyle.Overflow(mygostyle.Clip),
										mygostyle.BorderWidth(borderW), mygostyle.BorderColor(borderCol),
										mygostyle.Opacity(op),
										mygostyle.Cursor(mygostyle.CursorPointer),
										mygostyle.NoShrink(true),
									).OnClick(func() { jumpTo(i) })
									tb.Children(func() {
										tp := make(map[string]any, len(baseProps)+5)
										for k, v := range baseProps {
											tp[k] = v
										}
										tp["src"] = it.Thumb
										tp["fit"] = "cover"
										tp["width"] = float32(56)
										tp["height"] = float32(40)
										tp["radius"] = float32(0)
										renderImage(&bar.Node{Type: "Image", Props: tp}, th, opts, st)
									})
								}
							})
						})
					}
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
	if fi, err := os.Stat(dst); err == nil && fi.Size() > 0 && time.Since(fi.ModTime()) < barVideoTTL {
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
	pruneAuthVideoCache(cacheDir, dst, barVideoMaxTotalBytes, barVideoMaxFiles, barVideoTTL)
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
	radius := DetailRadiusMedia
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	chrome := detailChrome()

	wantsPlay := ui.NewSignal(autoplay && !opts.DisableLiveMedia && safeMediaURL(src))
	stateSig := ui.NewSignal(videoOpenState{})
	var lastOpened string

	wrap := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(DetailControlGap))
	applySizeProps(wrap, props)
	wrap.Children(func() {
		stage := ui.Box().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(height),
			mygostyle.Radius(radius),
			mygostyle.Overflow(mygostyle.Clip),
			mygostyle.Background(chrome.StageBG),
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

		renderDetailCaption(title, caption, st)
	})
}

func renderVideoPosterChrome(opts RenderOptions, src, title string, height float32, onPlay func()) {
	chrome := detailChrome()
	ui.Column().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Top(0),
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.Background(chrome.ScrimBG),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Gap(DetailItemGap),
	).Children(func() {
		playBtn := ui.ButtonBase().Style(
			mygostyle.Width(48), mygostyle.Height(48), mygostyle.Radius(24),
			mygostyle.Background(chrome.OverlayStrong),
			mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlayBorder),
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
				ui.Icon(ic).Style(mygostyle.FontSize(20), mygostyle.TextColor(chrome.Text))
			} else {
				ui.Text("▶").Style(mygostyle.FontSize(18), mygostyle.TextColor(chrome.Text))
			}
		})
		if title != "" && height >= 180 {
			ui.Text(title).Style(
				mygostyle.FontSize(12), mygostyle.FontWeight(500),
				mygostyle.TextColor(chrome.TextPrimary),
				mygostyle.SingleLine(true), mygostyle.Ellipsis("…"),
				mygostyle.Padding(0, 16),
			)
		}
	})
}

func renderVideoControls(p *ui.VideoPlayer, src string, opts RenderOptions) {
	chrome := detailChrome()
	ui.Row().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(10), mygostyle.Right(10), mygostyle.Bottom(10),
		mygostyle.Padding(6, 10),
		mygostyle.Radius(DetailRadiusMedia),
		mygostyle.Background(chrome.OverlayStrong),
		mygostyle.BorderWidth(1), mygostyle.BorderColor(chrome.OverlaySubtle),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(DetailItemGap),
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
				mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
			).OnClick(func() {
				if p.IsPlaying() {
					p.Pause()
				} else {
					p.Play()
				}
			}).Children(func() {
				if ic := opts.lookupIcon(iconName); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(chrome.Text))
				} else if playing {
					ui.Text("❚❚").Style(mygostyle.FontSize(10), mygostyle.TextColor(chrome.Text))
				} else {
					ui.Text("▶").Style(mygostyle.FontSize(11), mygostyle.TextColor(chrome.Text))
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
					mygostyle.Background(chrome.TrackBG),
					mygostyle.Overflow(mygostyle.Clip),
				).Children(func() {
					ui.Box().Style(
						mygostyle.Width(mygostyle.Percent(ratio*100)),
						mygostyle.Height(mygostyle.Fill),
						mygostyle.Background(chrome.TextPrimary),
					)
				})
			})

			ui.Text(formatMediaDuration(pos)+" / "+formatMediaDuration(dur)).Style(
				mygostyle.FontSize(DetailFontLabel), mygostyle.FontFeatures("tnum"),
				mygostyle.TextColor(chrome.TextPrimary),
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
				mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
			).OnClick(func() { p.SetMuted(!muted) }).Children(func() {
				if ic := opts.lookupIcon(volIcon); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(14), mygostyle.TextColor(chrome.Text))
				}
			})

			if safeExternalURL(src) && opts.OnOpenURL != nil {
				ui.ButtonBase().Style(
					mygostyle.Width(26), mygostyle.Height(26), mygostyle.Radius(6),
					mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
					mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.Hover(mygostyle.Background(chrome.OverlayHover)),
				).OnClick(func() { opts.OnOpenURL(src) }).Children(func() {
					if ic := opts.lookupIcon("external-link"); ic != nil {
						ui.Icon(ic).Style(mygostyle.FontSize(13), mygostyle.TextColor(chrome.Text))
					}
				})
			}

			if vErr := p.Err(); vErr != nil {
				msg := strings.TrimSpace(vErr.Error())
				if msg == "" {
					if isEnglishLang(opts.Lang) {
						msg = "Playback error"
					} else {
						msg = "播放错误"
					}
				}
				ui.Text(msg).Style(
					mygostyle.FontSize(10.5),
					mygostyle.TextColor(chrome.Danger),
					mygostyle.SingleLine(true),
					mygostyle.Ellipsis("…"),
					mygostyle.MaxWidth(140),
				)
			}
		})
	})
}
