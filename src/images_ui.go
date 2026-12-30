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
	imageMaxSide               = 960
	imageFullMaxSide           = 1920
	mobileImageMaxSide         = 640
	mobileImageFullMaxSide     = 1440
	desktopBitmapCacheLimit    = 32
	mobileBitmapCacheLimit     = 16
	desktopBitmapCacheMaxBytes = 20 << 20 // 20 MiB decoded bitmap RAM budget on desktop
	mobileBitmapCacheMaxBytes  = 8 << 20  // 8 MiB decoded bitmap RAM budget on mobile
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

func bitmapCacheMaxBytes() int64 {
	if isMobile() {
		return mobileBitmapCacheMaxBytes
	}
	return desktopBitmapCacheMaxBytes
}

func estimateBitmapBytes(bm *ui.Bitmap) int64 {
	if bm == nil {
		return 0
	}
	w, h := bm.Size()
	if w <= 0 || h <= 0 {
		return 0
	}
	return int64(w) * int64(h) * 4
}

func (a *app) clearBitmapCache() {
	if a.bitmaps != nil {
		clear(a.bitmaps)
	}
	a.bitmapOrder = a.bitmapOrder[:0]
	a.bitmapBytes = 0
	if a.bitmapLoading != nil {
		clear(a.bitmapLoading)
	}
}

// forgetBitmapsForOwner drops decoded bitmaps whose path lives inside the
// deleted component's image blob directory.
func (a *app) forgetBitmapsForOwner(owner string) {
	if a.cache == nil || owner == "" {
		return
	}
	dir := a.cache.OwnerImgDir(owner)
	if dir == "" {
		return
	}
	prefix := dir + string(filepath.Separator)
	for key := range a.bitmapLoading {
		if strings.Contains(key, prefix) {
			delete(a.bitmapLoading, key)
		}
	}
	var kept []string
	for _, key := range a.bitmapOrder {
		if strings.Contains(key, prefix) {
			if bm := a.bitmaps[key]; bm != nil {
				a.bitmapBytes -= estimateBitmapBytes(bm)
			}
			delete(a.bitmaps, key)
		} else {
			kept = append(kept, key)
		}
	}
	a.bitmapOrder = kept
	for key, bm := range a.bitmaps {
		if strings.Contains(key, prefix) {
			a.bitmapBytes -= estimateBitmapBytes(bm)
			delete(a.bitmaps, key)
		}
	}
	if a.bitmapBytes < 0 {
		a.bitmapBytes = 0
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
	if old := a.bitmaps[key]; old != nil {
		a.bitmapBytes -= estimateBitmapBytes(old)
	}
	a.bitmaps[key] = bm
	a.bitmapBytes += estimateBitmapBytes(bm)
	if a.bitmapBytes < 0 {
		a.bitmapBytes = 0
	}
	a.touchBitmapKey(key)
	limit := bitmapCacheLimit()
	maxBytes := bitmapCacheMaxBytes()
	for len(a.bitmapOrder) > 1 && (len(a.bitmapOrder) > limit || a.bitmapBytes > maxBytes) {
		evict := a.bitmapOrder[0]
		copy(a.bitmapOrder, a.bitmapOrder[1:])
		a.bitmapOrder = a.bitmapOrder[:len(a.bitmapOrder)-1]
		if old := a.bitmaps[evict]; old != nil {
			a.bitmapBytes -= estimateBitmapBytes(old)
		}
		delete(a.bitmaps, evict)
	}
	if a.bitmapBytes < 0 {
		a.bitmapBytes = 0
	}
}

var bitmapDecodeSlots = make(chan struct{}, 4)

func decodeImageFile(path string, maxSide int) *ui.Bitmap {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	bitmap, _ := ui.DecodeBitmapScaled(data, maxSide)
	return bitmap
}

func (a *app) loadBitmap(path string, maxSide int) (*ui.Bitmap, *ui.Signal[bool]) {
	if path == "" {
		return nil, nil
	}
	key := path
	if maxSide != imageMaxSide {
		key = fmt.Sprintf("%d:%s", maxSide, path)
	}
	if bm, ok := a.bitmaps[key]; ok {
		a.touchBitmapKey(key)
		return bm, nil
	}
	if request := a.bitmapLoading[key]; request != nil {
		return nil, request
	}
	if a.win == nil {
		bitmap := decodeImageFile(path, maxSide)
		a.storeBitmap(key, bitmap)
		return bitmap, nil
	}
	if a.bitmapLoading == nil {
		a.bitmapLoading = map[string]*ui.Signal[bool]{}
	}
	request := ui.NewSignal(false)
	a.bitmapLoading[key] = request
	go func() {
		bitmapDecodeSlots <- struct{}{}
		bitmap := decodeImageFile(path, maxSide)
		<-bitmapDecodeSlots
		a.postQuiet(func() {
			if a.bitmapLoading[key] != request {
				return
			}
			delete(a.bitmapLoading, key)
			a.storeBitmap(key, bitmap)
			request.Set(true)
		})
	}()
	return nil, request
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
func (a *app) imageCarousel(sc store.Script, res engine.Result, deck *imageDeck, w, h float32) {
	if deck == nil {
		return
	}
	stage := a.bindImageStage(deck, cardImageMaxSide())
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Box().Style(s.Width(w), s.Height(h), s.Radius(radControl), s.Overflow(s.Clip), s.Background(pal().chip)).Children(func() {
			stage.render(ui.Cover, radControl)
		})
		ui.Dynamic(func() {
			index := stage.frame.Get().index
			pager, actions := deck.interactions(res, index)
			renderPager(pal(), sc.ID, pager, deck.selectAt)
			a.renderCardActions(pal(), sc, actions, &deck.shown[index], &pager)
		})
	})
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
	deck := a.imageDeck(sc, res)
	if deck == nil {
		return
	}
	shown := deck.shown
	photo := a.bindImageStage(deck, fullImageMaxSide())
	p := pal()
	if a.galleryZoom == nil {
		a.galleryZoom = ui.NewSignal(mobile.Zoom{Scale: 1})
	}
	ui.Watch(func() string {
		return sc.ID + ":" + shown[photo.frame.Get().index].Local
	}, func(zoomKey, _ string) {
		if a.galleryZoomKey != zoomKey && a.galleryZoom.Peek() != (mobile.Zoom{Scale: 1}) {
			a.galleryZoom.Set(mobile.Zoom{Scale: 1})
		}
		a.galleryZoomKey = zoomKey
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

	wallpaper := layoutOf(res).Image == "wallpaper"
	if wallpaper {
		stageH = min(contentW*9/16, max(300, hostH-260))
		if compact || contentW < 540 {
			stageH = contentW * 9 / 16
		}
	}
	container := card().Style(s.Padding(0), s.Gap(0))
	if wallpaper && contentW > stageH*16/9+1 {
		contentW = stageH * 16 / 9
		container.Style(s.Width(contentW), s.AlignSelf(s.Center))
	}
	container.Children(func() {
		// 1. Hero image stage (dark cinema backdrop, Contain fit so 16:9 or
		// portrait wallpapers are never cropped).
		stage := ui.Box().Style(s.Height(stageH), s.Background(s.Hex("#0B0F19")), s.Overflow(s.Clip), s.Radius(radCard, radCard, 0, 0))
		stage.Children(func() {
			mobile.Zoomable(a.galleryZoom, mobile.ZoomOptions{Min: 1, Max: 4, DoubleTap: 2}, func() {
				photo.render(ui.Contain, 0)
			}).Key("gallery-zoom:"+sc.ID).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))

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
					label, arrow := photoDirection(delta)
					ui.ButtonBase().Style(attrs...).Label(label).Tooltip(label).Disabled(func() bool {
						index := photo.frame.Get().index
						return !deck.wrap && (index+delta < 0 || index+delta >= len(shown))
					}).OnClick(func() {
						deck.turn(delta)
					}).Children(func() {
						if wallpaper {
							ui.Icon(icon(arrow)).Style(s.FontSize(18), s.TextColor(s.Hex("#FFFFFF")))
						} else {
							ui.Text(symbol).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
						}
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
				ui.Text(func() string {
					return fmt.Sprintf("%d / %d", photo.frame.Get().index+1, len(shown))
				}).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.FontWeight(600), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
			})
		})

		// 2. Quiet secondary caption + primary Save action bar below the photo.
		barPadY, barPadX := float32(14), float32(18)
		if compact {
			barPadY, barPadX = 12, 14
		}
		ui.Dynamic(func() {
			index := photo.frame.Get().index
			if wallpaper {
				a.wallpaperInfo(sc, shown[index], compact || contentW < 680, barPadX)
				return
			}
			a.galleryInfo(sc, res, shown[index], barPadX, barPadY)
		})
		if len(shown) > 1 {
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
			a.galleryStrip(sc.ID, deck, photo, contentW, barPadX)
		}
	})
}

func (a *app) galleryInfo(sc store.Script, res engine.Result, cur engine.Image, barPadX, barPadY float32) {
	p := pal()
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
}

func (a *app) galleryStrip(id string, deck *imageDeck, stage imageStage, width, padding float32) {
	p := pal()
	const stride = 96
	scroll := ui.NewScrollState()
	strip := ui.ScrollView().TrackScroll(scroll).Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(70), s.Padding(10, padding))
	size := strip.Size()
	visibleWidth := func() float32 {
		measured := size.Get().Width
		if measured <= 0 {
			measured = width
		}
		return max(88, measured-2*padding)
	}
	ui.Watch(func() int { return stage.frame.Get().index }, func(index, _ int) {
		left := float32(index * stride)
		offset := scroll.X()
		target := max(left+88-visibleWidth(), min(offset, left))
		if target != offset {
			scroll.ScrollTo(target, 0)
		}
	})
	strip.Children(func() {
		ui.Box().Style(s.Width(float32(len(deck.shown)*stride-8)), s.Height(50), s.NoShrink(true)).Children(func() {
			ui.DynamicOn(func() [2]int {
				left := scroll.X()
				return [2]int{max(0, int(left/stride)-1), min(len(deck.shown), int((left+visibleWidth())/stride)+2)}
			}, func(bounds [2]int) {
				for pos := bounds[0]; pos < bounds[1]; pos++ {
					img := deck.shown[pos]
					thumb := ui.ButtonBase().Key(fmt.Sprintf("thumb:%s:%d", id, pos)).Label(img.Caption).
						Style(s.Position(s.Absolute), s.Left(float32(pos*stride)), s.Width(88), s.Height(50), s.Radius(6), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Background(p.chip),
							s.Dynamic(func() s.Attr {
								if pos == stage.frame.Get().index {
									return s.Of(s.BorderWidth(2), s.BorderColor(p.accent))
								}
								return s.Of(s.Opacity(0.68), s.BorderWidth(1), s.BorderColor(p.hairline))
							}))
					thumb.OnClick(func() { deck.selectAt(pos) }).Children(func() {
						ui.Image(func() ui.ImageSource {
							bitmap, request := a.loadBitmap(img.Local, 192)
							if request != nil {
								_ = request.Get()
							}
							if bitmap == nil {
								return nil
							}
							return bitmap
						}).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
					})
				}
			})
		})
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
