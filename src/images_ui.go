package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// imageMaxSide is the longest side a picture is decoded at for cards and
// thumbnails; full-screen gallery views decode up to imageFullMaxSide. Mobile
// uses tighter decode targets and a bounded LRU cache to keep RAM low and scroll
// frames smooth.
const (
	imageMaxSide            = 960
	imageFullMaxSide        = 1920
	mobileImageMaxSide      = 640
	mobileImageFullMaxSide  = 1440
	desktopBitmapCacheLimit = 64
	mobileBitmapCacheLimit  = 24
)

func cardImageMaxSide() int {
	if isMobile() {
		return mobileImageMaxSide
	}
	return imageMaxSide
}

func fullImageMaxSide() int {
	if isMobile() {
		return mobileImageFullMaxSide
	}
	return imageFullMaxSide
}

func bitmapCacheLimit() int {
	if isMobile() {
		return mobileBitmapCacheLimit
	}
	return desktopBitmapCacheLimit
}

func (a *app) clearBitmapCache() {
	if a.bitmaps != nil {
		clear(a.bitmaps)
	}
	a.bitmapOrder = a.bitmapOrder[:0]
	if a.bitmapLoading != nil {
		clear(a.bitmapLoading)
	}
}

// forgetBitmapsForOwner drops decoded bitmaps whose path lives inside the
// deleted component's image blob directory.
func (a *app) forgetBitmapsForOwner(owner string) {
	if a.cache == nil || owner == "" || len(a.bitmaps) == 0 {
		return
	}
	dir := a.cache.OwnerImgDir(owner)
	if dir == "" {
		return
	}
	prefix := dir + string(filepath.Separator)
	var kept []string
	for _, key := range a.bitmapOrder {
		if strings.Contains(key, prefix) {
			delete(a.bitmaps, key)
			delete(a.bitmapLoading, key)
		} else {
			kept = append(kept, key)
		}
	}
	a.bitmapOrder = kept
	for key := range a.bitmaps {
		if strings.Contains(key, prefix) {
			delete(a.bitmaps, key)
		}
	}
}

func (a *app) touchBitmapKey(key string) {
	n := len(a.bitmapOrder)
	if n > 0 && a.bitmapOrder[n-1] == key {
		return
	}
	for i := n - 2; i >= 0; i-- {
		if a.bitmapOrder[i] == key {
			copy(a.bitmapOrder[i:], a.bitmapOrder[i+1:])
			a.bitmapOrder[n-1] = key
			return
		}
	}
	a.bitmapOrder = append(a.bitmapOrder, key)
}

func (a *app) storeBitmap(key string, bm *ui.Bitmap) {
	if a.bitmaps == nil {
		a.bitmaps = map[string]*ui.Bitmap{}
	}
	a.bitmaps[key] = bm
	a.touchBitmapKey(key)
	limit := bitmapCacheLimit()
	for len(a.bitmapOrder) > limit {
		evict := a.bitmapOrder[0]
		copy(a.bitmapOrder, a.bitmapOrder[1:])
		a.bitmapOrder = a.bitmapOrder[:len(a.bitmapOrder)-1]
		delete(a.bitmaps, evict)
	}
}

// bitmapOf is the decoded picture at path for cards, decoded once.
func (a *app) bitmapOf(path string) *ui.Bitmap {
	return a.bitmapOfMax(path, cardImageMaxSide())
}

// bitmapOfMax decodes path at up to maxSide pixels on its longest edge,
// caching the result in a bounded LRU map per (maxSide, path). In live app
// windows (a.win != nil), decoding runs off the UI thread so mobile scrolling
// never stalls on disk I/O or JPEG/PNG decompression.
func (a *app) bitmapOfMax(path string, maxSide int) *ui.Bitmap {
	if path == "" {
		return nil
	}
	if a.bitmaps == nil {
		a.bitmaps = map[string]*ui.Bitmap{}
	}
	key := path
	if maxSide != imageMaxSide {
		key = fmt.Sprintf("%d:%s", maxSide, path)
	}
	if bm, ok := a.bitmaps[key]; ok {
		a.touchBitmapKey(key)
		return bm
	}
	if a.win != nil {
		if a.bitmapLoading == nil {
			a.bitmapLoading = map[string]bool{}
		}
		if a.bitmapLoading[key] {
			return nil
		}
		a.bitmapLoading[key] = true
		go func() {
			var bm *ui.Bitmap
			if data, err := os.ReadFile(path); err == nil {
				if decoded, err := ui.DecodeBitmapScaled(data, maxSide); err == nil {
					bm = decoded
				}
			}
			a.post(func() {
				delete(a.bitmapLoading, key)
				a.storeBitmap(key, bm)
			})
		}()
		return nil
	}
	var bm *ui.Bitmap
	if data, err := os.ReadFile(path); err == nil {
		if decoded, err := ui.DecodeBitmapScaled(data, maxSide); err == nil {
			bm = decoded
		}
	}
	a.storeBitmap(key, bm)
	return bm
}

// shownImages are the pictures that have a copy on this computer, in order.
func shownImages(imgs []engine.Image) []engine.Image {
	var out []engine.Image
	for _, img := range imgs {
		if img.Local != "" {
			out = append(out, img)
		}
	}
	return out
}

// imageCarousel shows one of a script's pictures, at width w and height h, with
// the arrows that step along them, the caption under it, and its place in the
// list. The position is kept per script.
func (a *app) imageCarousel(sc store.Script, imgs []engine.Image, w, h float32) {
	shown, idx, ok := a.carouselPos(sc, imgs)
	if !ok {
		return
	}
	cur := shown[idx]
	p := pal()
	ui.Column().Style(s.Gap(6)).Children(func() {
		if bm := a.bitmapOf(cur.Local); bm != nil {
			ui.Image(bm).Fit(ui.Cover).Style(s.Width(w), s.Height(h), s.Radius(radControl))
		} else {
			ui.Column().Style(s.Width(w), s.Height(h), s.Radius(radControl), s.Background(p.chip), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("图片不能显示")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			})
		}
		a.carouselRows(sc, shown, idx)
	})
}

// carouselPos is the pictures a card can show, in order, and the one it is at
// (kept per script, and wrapped round). ok is false when there is none.
func (a *app) carouselPos(sc store.Script, imgs []engine.Image) (shown []engine.Image, idx int, ok bool) {
	shown = shownImages(imgs)
	if len(shown) == 0 {
		return nil, 0, false
	}
	if a.carouselIdx == nil {
		a.carouselIdx = map[string]int{}
	}
	idx = ((a.carouselIdx[sc.ID] % len(shown)) + len(shown)) % len(shown)
	a.carouselIdx[sc.ID] = idx
	return shown, idx, true
}

// carouselRows delegates to the generalized pager + declarative actions layer,
// falling back to defaultImageInteractions for legacy image-only scripts.
func (a *app) carouselRows(sc store.Script, shown []engine.Image, idx int) {
	a.carouselRowsForResult(sc, shown, idx, engine.Result{})
}

func (a *app) carouselRowsForResult(sc store.Script, shown []engine.Image, idx int, res engine.Result) {
	if len(shown) == 0 {
		return
	}
	p := pal()
	pg, actions := defaultImageInteractions(shown, idx)
	if res.Pager != nil {
		pg = *res.Pager
		pg.Total = len(shown)
		if pg.Label == "" {
			pg.Label = shown[idx].Caption
		}
	}
	if len(res.Actions) > 0 {
		actions = res.Actions
	}
	a.renderCardPager(p, sc, pg)
	a.renderCardActions(p, sc, actions, &shown[idx], &pg)
}

func (a *app) shareImage(img engine.Image) {
	var files []string
	if img.Local != "" {
		files = []string{img.Local}
	}
	a.shareContent(mygo.ShareOptions{Text: img.Caption, URL: img.URL, Files: files}, "")
}

// imageGalleryFull draws a photo-first gallery layout for image-centric
// scripts (such as Bing wallpapers) in fullView: a large full-bleed hero image
// as the centerpiece, subtle floating navigation arrows and counter, quiet
// secondary caption + Save/Copy/Source actions below, and a horizontal
// thumbnail filmstrip when multiple pictures are cached.
func (a *app) imageGalleryFull(sc store.Script, res engine.Result, compact bool) {
	a.imageGalleryFullIn(sc, res, a.contentW(), a.height, compact)
}

func (a *app) imageGalleryFullIn(sc store.Script, res engine.Result, availW, availH float32, compact bool) {
	shown, idx, ok := a.carouselPos(sc, res.Images)
	if !ok {
		return
	}
	cur := shown[idx]
	p := pal()
	if a.galleryZoom == nil {
		a.galleryZoom = ui.NewSignal(mobile.Zoom{Scale: 1})
	}
	zoomKey := fmt.Sprintf("%s:%d", sc.ID, idx)
	changed := a.galleryZoomKey != zoomKey
	a.galleryZoomKey = zoomKey
	ui.Watch(func() bool { return changed }, func(reset, _ bool) {
		if reset && a.galleryZoom.Peek() != (mobile.Zoom{Scale: 1}) {
			a.galleryZoom.Set(mobile.Zoom{Scale: 1})
		}
	})

	// Size the cinema stage to its own container so standalone detail windows
	// and preview overlays do not follow the main window's dimensions.
	contentW := availW
	if contentW <= 0 {
		contentW = a.contentW()
	}
	hostH := availH
	if hostH <= 0 {
		if c := ui.Current(); c != nil {
			hostH = c.Size().Peek().Height
		}
	}
	if hostH <= 0 {
		hostH = a.height
	}
	stageH := clampF(contentW*9/16, 360, max(420, hostH-240))
	if compact {
		stageH = clampF(contentW*9/16, 220, 320)
	}

	card().Style(s.Padding(0), s.Gap(0)).Children(func() {
		// 1. Hero image stage (dark cinema backdrop, Contain fit so 16:9 or
		// portrait wallpapers are never cropped).
		stage := ui.Box().Style(s.Height(stageH), s.Background(s.Hex("#0B0F19")), s.Overflow(s.Clip), s.Radius(radCard, radCard, 0, 0))
		stage.Children(func() {
			if bm := a.bitmapOfMax(cur.Local, fullImageMaxSide()); bm != nil {
				mobile.Zoomable(a.galleryZoom, mobile.ZoomOptions{Min: 1, Max: 4, DoubleTap: 2}, func() {
					ui.Image(bm).Fit(ui.Contain).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
				}).Key("gallery-zoom:"+sc.ID).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
			} else {
				ui.Column().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("图片不能显示")).Style(s.FontSize(fsSmall), s.TextColor(s.Hex("#94A3B8")))
				})
			}

			// Floating prev/next navigation pills over the left/right edges.
			if len(shown) > 1 {
				navY := max(8, (stageH-36)/2)
				navBtn := func(symbol string, delta int, right bool) {
					attrs := []s.Attr{
						s.Position(s.Absolute), s.Top(navY), s.Width(36), s.Height(36), s.Radius(18),
						s.Background(s.Hex("#0F172A").Alpha(0.62)), s.BorderWidth(1), s.BorderColor(s.Hex("#FFFFFF").Alpha(0.18)),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					}
					if right {
						attrs = append(attrs, s.Right(14))
					} else {
						attrs = append(attrs, s.Left(14))
					}
					ui.ButtonBase().Style(attrs...).OnClick(func() {
						a.carouselIdx[sc.ID] = idx + delta
						a.bump()
					}).Children(func() {
						ui.Text(symbol).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
					})
				}
				navBtn("‹", -1, false)
				navBtn("›", 1, true)
			}

			ui.Dynamic(func() {
				z := a.galleryZoom.Get()
				if z.Scale <= 1.05 {
					return
				}
				resetPill := ui.ButtonBase().Style(s.Position(s.Absolute), s.Left(14), s.Bottom(12), s.Padding(4, 10), s.Radius(99), s.Background(s.Hex("#0F172A").Alpha(0.68)), s.BorderWidth(1), s.BorderColor(s.Hex("#FFFFFF").Alpha(0.18)), s.Align(s.Center), s.Cursor(s.CursorPointer))
				resetPill.Children(func() {
					ui.Textf("%.1f×", z.Scale).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
				})
				resetPill.OnClick(func() {
					a.galleryZoom.Set(mobile.Zoom{Scale: 1})
				})
			})

			// Quiet counter badge at the bottom-right corner of the photo.
			ui.Row().Style(s.Position(s.Absolute), s.Right(14), s.Bottom(12), s.Padding(4, 10), s.Radius(99), s.Background(s.Hex("#0F172A").Alpha(0.68)), s.Align(s.Center)).Children(func() {
				ui.Textf("%d / %d", idx+1, len(shown)).Style(s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
			})
		})

		// 2. Quiet secondary caption + primary Save action bar below the photo.
		barPadY, barPadX := float32(14), float32(18)
		if compact {
			barPadY, barPadX = 12, 14
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(14), s.Padding(barPadY, barPadX), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(200)).Children(func() {
				capText := cur.Caption
				if capText == "" {
					capText = res.Title
				}
				ui.Text(capText).Style(s.FontSize(fsBody), s.FontWeight(550), s.LineHeight(1.35))
				note := res.Sub
				noteColor := p.muted
				if a.status != "" {
					note = a.status
					noteColor = p.accent
				}
				if note != "" {
					ui.Text(note).Style(s.FontSize(fsTiny), s.TextColor(noteColor))
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true), s.NoShrink(true)).Children(func() {
				if cur.Local != "" {
					primaryBtn(tr("保存图片")).OnClick(func() {
						a.saveImageFile(cur)
					})
				}
				if isMobile() {
					btn(tr("分享")).OnClick(func() {
						a.shareImage(cur)
					})
				}
				btn(tr("复制链接")).OnClick(func() {
					copyText(cur.URL)
					a.status = tr("已复制")
					a.bump()
				})
				if cur.Source != "" {
					btn(tr("打开来源")).OnClick(func() {
						if err := mygo.Shell.OpenExternal(cur.Source); err != nil {
							a.status = err.Error()
							a.bump()
						}
					})
				}
				btn(tr("清空图片历史")).OnClick(func() {
					a.clearImages(sc)
				})
			})
		})

		// 3. Horizontal thumbnail filmstrip for quick browsing.
		if len(shown) > 1 {
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Padding(10, barPadX)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					for i, img := range shown {
						i, img := i, img
						sel := i == idx
						thumbAttrs := []s.Attr{s.Width(88), s.Height(50), s.Radius(6), s.Overflow(s.Clip), s.NoShrink(true), s.Cursor(s.CursorPointer)}
						if sel {
							thumbAttrs = append(thumbAttrs, s.BorderWidth(2), s.BorderColor(p.accent))
						} else {
							thumbAttrs = append(thumbAttrs, s.Opacity(0.68), s.BorderWidth(1), s.BorderColor(p.hairline))
						}
						thumb := ui.ButtonBase().Key(fmt.Sprintf("thumb:%s:%d", sc.ID, i)).Style(thumbAttrs...)
						thumb.OnClick(func() {
							a.carouselIdx[sc.ID] = i
							a.bump()
						})
						thumb.Children(func() {
							if bm := a.bitmapOf(img.Local); bm != nil {
								ui.Image(bm).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
							} else {
								ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(p.chip)).PassThrough(true)
							}
						})
					}
				})
			})
		}
	})
}

// imageFilename turns an image's caption and raw bytes into a safe default
// file name with the matching image extension.
func imageFilename(img engine.Image, data []byte) string {
	ext := ".jpg"
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	case "image/gif":
		ext = ".gif"
	case "image/jpeg":
		ext = ".jpg"
	default:
		if uExt := strings.ToLower(filepath.Ext(strings.SplitN(img.URL, "?", 2)[0])); uExt == ".png" || uExt == ".jpg" || uExt == ".jpeg" || uExt == ".webp" {
			ext = uExt
		}
	}
	base := strings.TrimSpace(img.Caption)
	if base == "" {
		base = "wallpaper"
	}
	repl := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "", " · ", "-")
	base = strings.TrimSpace(repl.Replace(base))
	if r := []rune(base); len(r) > 64 {
		base = string(r[:64])
	}
	if base == "" {
		base = "wallpaper"
	}
	return base + ext
}

// writeImageCopy copies the cached full-resolution image file at srcPath to
// dstPath, preserving the original downloaded bytes.
func writeImageCopy(srcPath, dstPath string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	return os.WriteFile(dstPath, data, 0o644)
}

// saveImageFile opens a native save dialog and writes the original cached
// wallpaper bytes to the chosen destination.
func (a *app) saveImageFile(img engine.Image) {
	if img.Local == "" {
		a.status = tr("图片不能显示")
		return
	}
	data, err := os.ReadFile(img.Local)
	if err != nil {
		a.status = tr("保存失败：") + err.Error()
		return
	}
	defName := imageFilename(img, data)
	srcPath := img.Local
	mobileSave := isMobile()
	a.background(func() (string, error) {
		if mobileSave {
			return mygo.Dialog.SaveCopy(srcPath, defName)
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("保存图片"),
			DefaultPath: defName,
			Filters:     []mygo.FileFilter{{Name: tr("图片文件"), Extensions: []string{"jpg", "jpeg", "png", "webp"}}},
		})
		if err != nil || path == "" {
			return "", err
		}
		return path, writeImageCopy(srcPath, path)
	}, func(path string, err error) {
		switch {
		case err != nil:
			a.status = tr("保存失败：") + err.Error()
			a.hapticError()
		case path != "":
			a.status = tr("已保存到 ") + path
			a.hapticSuccess()
		}
	})
}
