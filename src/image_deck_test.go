package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func samplePhotos(host *app) engine.Result {
	photos := []engine.Image{
		{Local: "red", Caption: "2026-12-23 · 雪花球", URL: "https://example.org/red", Source: "https://example.org/red-info"},
		{Local: "blue", Caption: "2026-12-22 · 穹顶餐厅", URL: "https://example.org/blue", Source: "https://example.org/blue-info"},
		{Local: "green", Caption: "2026-12-21 · 湖泊", URL: "https://example.org/green"},
	}
	for index, paint := range []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}, {G: 255, A: 255}} {
		pixels := image.NewRGBA(image.Rect(0, 0, 20, 20))
		draw.Draw(pixels, pixels.Bounds(), image.NewUniform(paint), image.Point{}, draw.Src)
		host.storeBitmap(photos[index].Local, ui.NewBitmap(pixels))
	}
	pager, actions := defaultImageInteractions(photos[:2], 0)
	pager.Key = "images"
	return engine.Result{Title: "必应壁纸", Sub: "每日一图", Images: photos, Pager: &pager, Actions: actions}
}

func TestImageStageWaitsForDecodeAndRejectsStaleFrames(t *testing.T) {
	host := newTestApp(t)
	result := samplePhotos(host)
	deck := host.imageDeck(store.Script{ID: "sample"}, result)
	blue := host.bitmaps["blue"]
	delete(host.bitmaps, "blue")
	waiting := ui.NewSignal(false)
	host.bitmapLoading = map[string]*ui.Signal[bool]{"blue": waiting}
	var stage imageStage
	tester := ui.NewTester(func() {
		stage = host.bindImageStage(deck, imageMaxSide)
		stage.render(ui.Cover, 0)
	}, 160, 90)
	settle(tester)
	deck.turn(1)
	tester.Frame()
	if red, _, _ := rgbAt(tester, 80, 45); red < 250 || stage.frame.Peek().index != 0 {
		t.Fatal("old picture or metadata disappeared before decoding completed")
	}
	deck.turn(1)
	tester.Frame()
	tester.Advance(90 * time.Millisecond)
	red, green, blueValue := rgbAt(tester, 80, 45)
	if red < 20 || green < 20 || blueValue > 5 || red+green < 245 {
		t.Fatalf("expected blended red and green without a blank frame, got %d %d %d", red, green, blueValue)
	}
	host.storeBitmap("blue", blue)
	delete(host.bitmapLoading, "blue")
	waiting.Set(true)
	tester.Advance(350 * time.Millisecond)
	if _, green, _ := rgbAt(tester, 80, 45); green < 250 || stage.frame.Peek().index != 2 || stage.previous.Peek() != nil {
		t.Fatal("stale result replaced current picture or the transition retained the old bitmap")
	}
	tester.SetReduceMotion(true)
	deck.turn(1)
	tester.Frame()
	if red, _, _ := rgbAt(tester, 80, 45); red < 250 || stage.previous.Peek() != nil {
		t.Fatal("reduced motion did not immediately show the first picture after wrapping")
	}
}

func TestImageCoverDensityAndActions(t *testing.T) {
	for _, size := range []struct {
		width, height float32
		density       coverDensity
	}{
		{170, 128, coverCompact}, {620, 132, coverCompact},
		{326, 176, coverCaption}, {204, 400, coverCompact},
		{620, 400, coverExpanded},
	} {
		t.Run(fmt.Sprintf("%.0fx%.0f", size.width, size.height), func(t *testing.T) {
			host := newTestApp(t)
			script := store.Script{ID: "demo", Name: "壁纸", Source: `export function meta(){return {name:"壁纸",sources:{}}}`}
			result := samplePhotos(host)
			host.runs[script.ID] = &runState{res: result}
			tester := ui.NewTester(func() {
				ui.Dynamic(func() {
					host.trackUI()
					host.card(script, store.CardBox{Height: size.height, Span: 4}, 4, size.width)
				})
			}, 720, 740)
			tester.MoveTo(ui.Point{X: size.width / 2, Y: size.height / 2})
			settle(tester)
			if coverDensityFor(size.width, size.height) != size.density ||
				tester.HasText("雪花球") != (size.density >= coverCaption) ||
				tester.HasText("每日一图") != (size.density == coverExpanded) ||
				tester.HasText("保存") != (size.density == coverExpanded) {
				t.Fatal(tester.Texts())
			}
			requireText(t, tester, "1 / 3")
			click(t, tester, "›")
			requireText(t, tester, "2 / 3")
			if host.runs[script.ID] == nil {
				t.Fatal("picture navigation invalidated the script")
			}
			if size.density != coverExpanded {
				click(t, tester, "更多操作")
			}
			requireText(t, tester, "复制链接")
			original := copyText
			t.Cleanup(func() { copyText = original })
			copied := ""
			copyText = func(text string) { copied = text }
			click(t, tester, "复制链接")
			if copied != result.Images[1].URL {
				t.Fatalf("copied %q, want current picture", copied)
			}
		})
	}
}

func TestImageCoverSwipesUseLocalHistory(t *testing.T) {
	host := newTestApp(t)
	script := store.Script{ID: "swipe", Name: "壁纸", Source: `export function meta(){return {name:"壁纸",sources:{}}}`}
	host.runs[script.ID] = &runState{res: samplePhotos(host)}
	tester := ui.NewTester(func() {
		host.card(script, store.CardBox{Height: 176, Span: 4}, 4, 326)
	}, 326, 176)
	settle(tester)
	left := ui.Point{X: 50, Y: 70}
	right := ui.Point{X: 240, Y: 70}
	tester.Drag(right, left)
	tester.Drag(right, left)
	requireText(t, tester, "3 / 3")
	tester.Drag(left, right)
	settle(tester)
	requireText(t, tester, "2 / 3")
	tester.Drag(left, ui.Point{X: 98, Y: 150})
	settle(tester)
	if host.pageIndexOf(script.ID) != 1 || host.router.Path() != "/" {
		t.Fatalf("unexpected page or route after gesture: %d %s", host.pageIndexOf(script.ID), host.router.Path())
	}
	tester.ClickAt(left)
	if host.router.Path() != "/full/swipe" {
		t.Fatal("swipe suppressed the next click")
	}
}

func TestBingImagePagerUpgrade(t *testing.T) {
	host := newTestApp(t)
	seedOptionalBuiltin(t, host, "bing")
	script, _ := host.store.Script("bing")
	previous := strings.Replace(script.Source, `version: "1.2.1"`, `version: "1.2.0"`, 1)
	previous = strings.Replace(previous, "      key: \"images\",\n", "", 1)
	if !refreshBuiltin("bing", previous) || refreshBuiltin("bing", previous+"\n") {
		t.Fatal("expected only the unmodified previous Bing script to upgrade")
	}
}

func TestImageHistoryRetargetsOnlyBoundActions(t *testing.T) {
	host := newTestApp(t)
	result := samplePhotos(host)
	result.Actions = append(result.Actions, engine.CardAction{Action: "copy:custom"})
	deck := host.imageDeck(store.Script{ID: "demo"}, result)
	pager, actions := deck.interactions(result, 1)
	if pager.Total != 3 || pager.Index != 1 || pager.Label != result.Images[1].Caption {
		t.Fatalf("incorrect pager %+v", pager)
	}
	if actions[1].Action != "open_url:"+result.Images[1].Source || actions[2].Action != "copy:"+result.Images[1].URL || actions[3].Action != "copy:custom" {
		t.Fatal(actions)
	}
	_, actions = deck.interactions(result, 2)
	for _, action := range actions {
		if strings.HasPrefix(action.Action, "open_url:") || strings.Contains(action.Action, "red") {
			t.Fatal(actions)
		}
	}
	if result.Actions[2].Action != "copy:"+result.Images[0].URL {
		t.Fatal("cached script actions mutated")
	}
}

func TestImageGalleryLimitsThumbnailDecodes(t *testing.T) {
	host := newTestApp(t)
	script := store.Script{ID: "long-gallery"}
	result := engine.Result{}
	for index := range 100 {
		name := fmt.Sprintf("photo-%03d", index)
		result.Images = append(result.Images, engine.Image{Local: name, Caption: name})
	}
	tester := ui.NewTester(func() {
		host.imageGalleryFullIn(script, result, 640, 860, false)
	}, 640, 860)
	settle(tester)
	if len(host.bitmaps) > 12 {
		t.Fatalf("decoded %d pictures for a narrow strip", len(host.bitmaps))
	}
	click(t, tester, "‹")
	requireText(t, tester, "100 / 100")
	if _, ok := host.bitmaps["192:photo-099"]; !ok {
		t.Fatal("thumbnail strip did not follow the selected image")
	}
}
