package barui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func makeTestDataURL(w, h int, c1, c2 color.RGBA) string {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / float64(max(1, h-1))
		r := uint8(float64(c1.R)*(1-t) + float64(c2.R)*t)
		g := uint8(float64(c1.G)*(1-t) + float64(c2.G)*t)
		b := uint8(float64(c1.B)*(1-t) + float64(c2.B)*t)
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestComputeResponsiveColumnsBreakpoints(t *testing.T) {
	cases := []struct {
		name     string
		availW   float32
		explicit int
		minColW  float32
		maxCols  int
		gap      float32
		want     int
	}{
		{"wide desktop auto gallery", 960, 0, 160, 6, 12, 5},
		{"medium desktop auto gallery", 640, 0, 160, 6, 12, 3},
		{"narrow phone auto gallery", 350, 0, 160, 6, 8, 2},
		{"narrow phone auto cardgrid", 350, 0, 200, 6, 12, 1},
		{"explicit 4 cols clamped on phone", 350, 4, 112, 6, 8, 2},
		{"explicit 4 cols fits on desktop", 820, 4, 112, 6, 8, 4},
		{"explicit 2 cols respected on wide", 1000, 2, 160, 6, 12, 2},
		{"very narrow never drops below 1", 100, 3, 160, 6, 12, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeResponsiveColumns(tc.availW, tc.explicit, tc.minColW, tc.maxCols, tc.gap)
			if got != tc.want {
				t.Fatalf("ComputeResponsiveColumns(%v, %d, %v, %d, %v) = %d, want %d",
					tc.availW, tc.explicit, tc.minColW, tc.maxCols, tc.gap, got, tc.want)
			}
		})
	}
}

func TestDetailLayoutNodesRenderAndBreakpoints(t *testing.T) {
	img1 := makeTestDataURL(160, 120, color.RGBA{35, 83, 122, 255}, color.RGBA{94, 163, 170, 255})
	img2 := makeTestDataURL(160, 120, color.RGBA{74, 168, 132, 255}, color.RGBA{35, 83, 122, 255})

	var selectedListID string
	var emptyActionClicks int
	root := &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"fillWidth": true,
			"gap":       float64(16),
		},
		Children: []*bar.Node{
			{
				Type: "Gallery",
				Props: map[string]any{
					"layout":         "grid",
					"minColumnWidth": float64(150),
					"aspectRatio":    "4:3",
					"gap":            "md",
					"items": []any{
						map[string]any{"url": img1, "title": "Coastline", "caption": "Morning light"},
						map[string]any{"url": img2, "title": "Forest", "caption": "Pine ridge"},
						map[string]any{"url": "invalid://broken", "title": "Broken", "alt": "Fallback photo"},
					},
				},
			},
			{
				Type: "List",
				Props: map[string]any{
					"key":      "demo-list",
					"density":  "standard",
					"bordered": true,
					"selected": "l2",
					"chevron":  true,
					"items": []any{
						map[string]any{"id": "l1", "title": "First Row", "subtitle": "Sub 1", "thumb": img1, "badge": "Live", "badgeTone": "success", "trailing": "98%"},
						map[string]any{"id": "l2", "title": "Second Row", "subtitle": "Sub 2", "icon": "layers", "trailing": "42 ms"},
					},
				},
				OnChangeID: "list-select",
			},
			{
				Type: "CardGrid",
				Props: map[string]any{
					"columns":        float64(3),
					"minColumnWidth": float64(180),
					"gap":            "sm",
					"items": []any{
						map[string]any{"id": "k1", "title": "Requests", "value": "1,284", "unit": "/min", "delta": "+12%", "deltaTone": "success"},
						map[string]any{"id": "k2", "title": "Latency", "value": "38", "unit": "ms", "badge": "OK", "badgeTone": "accent"},
					},
				},
			},
			{
				Type: "KeyValue",
				Props: map[string]any{
					"layout":   "grid",
					"columns":  float64(2),
					"bordered": true,
					"items": []any{
						map[string]any{"label": "Region", "value": "ap-east-1", "mono": true},
						map[string]any{"label": "Status", "value": "Healthy", "badge": "200", "badgeTone": "success"},
					},
				},
			},
			{
				Type: "EmptyState",
				Props: map[string]any{
					"icon":        "inbox",
					"title":       "No archived items",
					"description": "Archived records will show up here.",
					"actionLabel": "Sync now",
					"compact":     true,
					"bordered":    true,
				},
				OnClickID: "empty-sync",
			},
			{
				Type: "Skeleton",
				Props: map[string]any{
					"variant": "grid",
					"count":   float64(3),
					"columns": float64(3),
				},
			},
		},
	}

	for _, vp := range []struct {
		name string
		w, h float32
		dark bool
	}{
		{"desktop-dark", 900, 960, true},
		{"desktop-light", 900, 960, false},
		{"phone-narrow-dark", 390, 960, true},
	} {
		t.Run(vp.name, func(t *testing.T) {
			th := ThemeFor(vp.dark, false)
			tt := ui.NewTester(func() {
				ui.Current().DisableAnimations()
				ui.Themed(barUITheme(th)).Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Background(DetailCanvasBG(vp.dark)),
					style.Padding(16),
				).Children(func() {
					RenderNode(root, th, RenderOptions{
						Width:   vp.w - 32,
						Lang:    "en",
						Offline: true,
						OnActionArg: func(id string, arg any) {
							switch id {
							case "list-select":
								selectedListID = fmt.Sprint(arg)
							case "empty-sync":
								emptyActionClicks++
							}
						},
					})
				})
			}, vp.w, vp.h)
			tt.SetDark(vp.dark)
			tt.Frame()
			tt.Frame()

			joined := strings.Join(tt.Texts(), "|")
			for _, want := range []string{"Coastline", "Fallback photo", "First Row", "Second Row", "Requests", "ap-east-1", "No archived items", "Sync now"} {
				if !strings.Contains(joined, want) {
					t.Fatalf("[%s] rendered texts missing %q: %s", vp.name, want, joined)
				}
			}
			if vp.name == "desktop-dark" {
				if err := tt.Click("First Row"); err != nil {
					t.Fatalf("failed to click List row 'First Row': %v", err)
				}
				tt.Frame()
				if selectedListID != "l1" {
					t.Fatalf("selectedListID = %q, want l1", selectedListID)
				}
				if err := tt.Click("Sync now"); err != nil {
					t.Fatalf("failed to click EmptyState CTA 'Sync now': %v", err)
				}
				tt.Frame()
				if emptyActionClicks != 1 {
					t.Fatalf("emptyActionClicks = %d, want 1", emptyActionClicks)
				}
			}
		})
	}
}

func TestCollectionViewSwitchPreservesScrollAndSelection(t *testing.T) {
	img1 := makeTestDataURL(160, 120, color.RGBA{45, 95, 145, 255}, color.RGBA{120, 175, 210, 255})
	items := make([]any, 0, 16)
	for i := 1; i <= 16; i++ {
		items = append(items, map[string]any{
			"id":       fmt.Sprintf("item-%d", i),
			"title":    fmt.Sprintf("Photo Item %d", i),
			"subtitle": fmt.Sprintf("Subtitle %d", i),
			"src":      img1,
			"thumb":    img1,
			"badge":    fmt.Sprintf("#%d", i),
			"trailing": fmt.Sprintf("%d pts", i*10),
		})
	}

	node := &bar.Node{
		Type: "CollectionView",
		Props: map[string]any{
			"key":         "gallery-switch",
			"title":       "Media Library",
			"defaultView": "grid",
			"items":       items,
			"height":      float64(360),
			"grid": map[string]any{
				"columns":     float64(3),
				"aspectRatio": "4:3",
				"gap":         "md",
				"lightbox":    false,
			},
			"list": map[string]any{
				"density":  "standard",
				"bordered": true,
				"chevron":  true,
			},
		},
		OnChangeID: "on-select",
	}

	viewSig := ui.NewSignal("")
	selSig := ui.NewSignal("")
	scrollStates := map[string]*ui.ScrollState{}
	var callbackSelections []string

	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(DetailCanvasBG(true)),
			style.Padding(16),
		).Children(func() {
			RenderNode(node, th, RenderOptions{
				Width:   820,
				Lang:    "en",
				Offline: true,
				ViewState: func(key string) *ui.Signal[string] {
					return viewSig
				},
				SelectionState: func(key string) *ui.Signal[string] {
					return selSig
				},
				ScrollState: func(key string) *ui.ScrollState {
					if scrollStates[key] == nil {
						scrollStates[key] = ui.NewScrollState()
					}
					return scrollStates[key]
				},
				OnActionArg: func(id string, arg any) {
					if id == "on-select" {
						callbackSelections = append(callbackSelections, fmt.Sprint(arg))
					}
				},
			})
		})
	}, 860, 480)
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()

	if viewSig.Peek() != "grid" {
		t.Fatalf("initial platform-managed view = %q, want grid", viewSig.Peek())
	}

	// 1. Select an item in Grid view.
	if err := tt.Click("Photo Item 2"); err != nil {
		t.Fatalf("failed to click Photo Item 2 in grid view: %v", err)
	}
	tt.Frame()
	if selSig.Peek() != "item-2" {
		t.Fatalf("selection after grid click = %q, want item-2", selSig.Peek())
	}
	if len(callbackSelections) != 1 || callbackSelections[0] != "item-2" {
		t.Fatalf("onSelect callbacks = %v, want [item-2]", callbackSelections)
	}

	// 2. Scroll the CollectionView container.
	ss := scrollStates["collection:gallery-switch"]
	if ss == nil {
		t.Fatalf("expected ScrollState for collection:gallery-switch, got keys %v", scrollStates)
	}
	ss.ScrollTo(0, 120)
	tt.Frame()
	if ss.Y() < 80 {
		t.Fatalf("expected scroll Y >= 80 after ScrollTo(0, 120), got %.1f", ss.Y())
	}
	offsetBeforeSwitch := ss.Y()

	// 3. Switch to List view via built-in segmented switcher.
	if err := tt.Click("List"); err != nil {
		t.Fatalf("failed to click List toggle: %v", err)
	}
	tt.Frame()
	tt.Frame()

	if viewSig.Peek() != "list" {
		t.Fatalf("view after clicking List = %q, want list", viewSig.Peek())
	}
	if selSig.Peek() != "item-2" {
		t.Fatalf("selection lost across view switch: got %q, want item-2", selSig.Peek())
	}
	if ss.Y() == 0 {
		t.Fatalf("scroll position reset to 0 after switching grid -> list (was %.1f)", offsetBeforeSwitch)
	}

	// 4. Switch back to Grid view and verify selection + scroll still intact.
	if err := tt.Click("Grid"); err != nil {
		t.Fatalf("failed to click Grid toggle: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if viewSig.Peek() != "grid" {
		t.Fatalf("view after clicking Grid = %q, want grid", viewSig.Peek())
	}
	if selSig.Peek() != "item-2" {
		t.Fatalf("selection lost switching list -> grid: got %q, want item-2", selSig.Peek())
	}
	if ss.Y() == 0 {
		t.Fatalf("scroll position reset to 0 after switching list -> grid")
	}
}

func TestCollectionViewCustomDualChildrenMode(t *testing.T) {
	node := &bar.Node{
		Type: "CollectionView",
		Props: map[string]any{
			"key":         "custom-dual",
			"title":       "Custom Switch",
			"defaultView": "grid",
		},
		Children: []*bar.Node{
			{Type: "Text", Text: "CUSTOM_GRID_PANE"},
			{Type: "Text", Text: "CUSTOM_LIST_PANE"},
		},
	}
	viewSig := ui.NewSignal("")
	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderNode(node, th, RenderOptions{
			Width: 640,
			Lang:  "en",
			ViewState: func(string) *ui.Signal[string] {
				return viewSig
			},
		})
	}, 640, 320)
	tt.Frame()
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "CUSTOM_GRID_PANE") {
		t.Fatalf("expected CUSTOM_GRID_PANE initially, got %v", tt.Texts())
	}
	if err := tt.Click("List"); err != nil {
		t.Fatalf("failed to click List button: %v", err)
	}
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "CUSTOM_LIST_PANE") {
		t.Fatalf("expected CUSTOM_LIST_PANE after switching, got %v", tt.Texts())
	}
}

func TestCaptureDetailLayoutScreenshots(t *testing.T) {
	outDir := os.Getenv("SCRIPTBOARD_LAYOUT_SHOT_DIR")
	if outDir == "" {
		return
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	colors := [][2]color.RGBA{
		{{35, 83, 122, 255}, {94, 163, 170, 255}},
		{{74, 168, 132, 255}, {31, 95, 88, 255}},
		{{139, 142, 196, 255}, {63, 118, 173, 255}},
		{{217, 155, 67, 255}, {180, 105, 20, 255}},
		{{220, 107, 107, 255}, {139, 70, 96, 255}},
		{{94, 163, 170, 255}, {44, 96, 130, 255}},
	}
	titles := []string{
		"Kyoto Autumn Ridge", "Pacific Fog Pier", "Alpine Glass Studio",
		"Nordic Paper Archive", "Desert Dusk Horizon", "Harbor Morning Mist",
	}
	subs := []string{
		"3840 × 2160 · RAW · 14.2 MB", "4032 × 3024 · HEIC · 6.8 MB", "2560 × 1440 · PNG · 4.1 MB",
		"3200 × 2400 · JPEG · 5.4 MB", "4096 × 2304 · RAW · 16.0 MB", "3000 × 2000 · WebP · 2.3 MB",
	}
	badges := []string{"Featured", "RAW", "Edited", "Archive", "HDR", "New"}
	tones := []string{"accent", "success", "purple", "neutral", "warning", "cyan"}
	trails := []string{"★ 9.6", "★ 9.3", "★ 9.1", "★ 8.9", "★ 9.4", "★ 8.8"}

	items := make([]any, 0, len(titles))
	for i := range titles {
		imgURL := makeTestDataURL(320, 240, colors[i][0], colors[i][1])
		items = append(items, map[string]any{
			"id":        fmt.Sprintf("photo-%d", i+1),
			"title":     titles[i],
			"subtitle":  subs[i],
			"src":       imgURL,
			"thumb":     imgURL,
			"badge":     badges[i],
			"badgeTone": tones[i],
			"trailing":  trails[i],
		})
	}

	writeShot := func(name string, img *image.RGBA) {
		if img == nil {
			t.Fatalf("nil image for %s", name)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(outDir, name)
		if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s (%dx%d)", p, img.Bounds().Dx(), img.Bounds().Dy())
	}

	// 1. Standalone Gallery + CardGrid + KeyValue (Grid showcase)
	gridRoot := &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"fillWidth": true,
			"gap":       float64(16),
		},
		Children: []*bar.Node{
			{
				Type: "CardGrid",
				Props: map[string]any{
					"columns": float64(3),
					"gap":     "md",
					"items": []any{
						map[string]any{"id": "s1", "icon": "image", "title": "Assets", "value": "6", "unit": "photos", "badge": "Synced", "badgeTone": "success"},
						map[string]any{"id": "s2", "icon": "hard-drive", "title": "Storage", "value": "48.8", "unit": "MB", "delta": "+4.1 MB", "deltaTone": "accent"},
						map[string]any{"id": "s3", "icon": "sparkles", "title": "Avg Rating", "value": "9.2", "unit": "/ 10", "tone": "warning"},
					},
				},
			},
			{
				Type: "Gallery",
				Props: map[string]any{
					"layout":         "grid",
					"minColumnWidth": float64(220),
					"aspectRatio":    "4:3",
					"gap":            "md",
					"items":          items,
				},
			},
		},
	}
	resGrid, err := RenderPreview(bar.Snapshot{Detail: gridRoot}, PreviewOptions{
		Dark: true, Surface: "detail", Width: 920, Height: 680, Scale: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "scriptboard-detail-layout-grid.png"), resGrid.PNG, 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Standalone List + KeyValue (List showcase)
	listRoot := &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"fillWidth": true,
			"gap":       float64(16),
		},
		Children: []*bar.Node{
			{
				Type: "KeyValue",
				Props: map[string]any{
					"layout":   "grid",
					"columns":  float64(3),
					"bordered": true,
					"items": []any{
						map[string]any{"icon": "folder", "label": "Collection", "value": "Field Photography"},
						map[string]any{"icon": "list", "label": "Density", "value": "Standard", "badge": "6 items", "badgeTone": "accent"},
						map[string]any{"icon": "clock", "label": "Updated", "value": "Just now", "mono": true},
					},
				},
			},
			{
				Type: "List",
				Props: map[string]any{
					"key":         "shot-list",
					"density":     "standard",
					"bordered":    true,
					"dividers":    true,
					"selected":    "photo-2",
					"chevron":     true,
					"thumbAspect": "4:3",
					"items":       items,
				},
				OnChangeID: "pick",
			},
		},
	}
	resList, err := RenderPreview(bar.Snapshot{Detail: listRoot}, PreviewOptions{
		Dark: true, Surface: "detail", Width: 920, Height: 680, Scale: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "scriptboard-detail-layout-list.png"), resList.PNG, 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. CollectionView switchable layout (toggled live from Grid -> List with selection preserved)
	colNode := &bar.Node{
		Type: "CollectionView",
		Props: map[string]any{
			"key":             "shot-switch",
			"title":           "Field Photography",
			"subtitle":        "Switch Grid / List with preserved selection",
			"defaultView":     "grid",
			"defaultSelected": "photo-2",
			"items":           items,
			"height":          float64(540),
			"grid":            map[string]any{"minColumnWidth": float64(220), "aspectRatio": "4:3", "gap": "md", "lightbox": false},
			"list":            map[string]any{"density": "comfortable", "bordered": true, "thumbAspect": "4:3", "chevron": true},
		},
		OnChangeID: "pick",
	}
	viewSig := ui.NewSignal("")
	selSig := ui.NewSignal("")
	ss := ui.NewScrollState()
	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(DetailCanvasBG(true)),
			style.Padding(20),
		).Children(func() {
			RenderNode(colNode, th, RenderOptions{
				Width:          880,
				Lang:           "en",
				Offline:        true,
				ViewState:      func(string) *ui.Signal[string] { return viewSig },
				SelectionState: func(string) *ui.Signal[string] { return selSig },
				ScrollState:    func(string) *ui.ScrollState { return ss },
			})
		})
	}, 920, 680)
	tt.SetDark(true)
	tt.SetScale(2)
	tt.Frame()
	tt.Frame()
	// Capture the interactive CollectionView in Grid mode with active switcher & selection
	writeShot("scriptboard-detail-layout-switch.png", tt.Image())
	// Also toggle to List to verify live switching works smoothly during screenshot test
	if err := tt.Click("List"); err != nil {
		t.Fatalf("failed to click List during screenshot test: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if viewSig.Peek() != "list" || selSig.Peek() != "photo-2" {
		t.Fatalf("unexpected state after toggle: view=%q sel=%q", viewSig.Peek(), selSig.Peek())
	}
	_ = time.Second
}

func TestComputeGalleryColumnsBalancing(t *testing.T) {
	cases := []struct {
		name     string
		availW   float32
		count    int
		explicit int
		minColW  float32
		gap      float32
		want     int
	}{
		{"split pane 1 photo fills single col", 620, 1, 0, 160, 8, 1},
		{"split pane 2 photos use 2 cols not 3", 620, 2, 0, 160, 8, 2},
		{"split pane 3 photos use 3 cols", 620, 3, 0, 160, 8, 3},
		{"split pane 4 photos balance 2x2 instead of 3+1", 620, 4, 0, 160, 8, 2},
		{"wide desktop 4 photos use 4 cols", 960, 4, 0, 160, 8, 4},
		{"wide desktop 6 photos balance 3x2 instead of 5+1", 960, 6, 0, 160, 12, 3},
		{"wide desktop 9 photos balance 3x3 instead of 5+4", 960, 9, 0, 160, 12, 3},
		{"narrow phone 9 photos collapse to 2 cols", 350, 9, 0, 160, 8, 2},
		{"very narrow panel collapses to 1 col", 260, 4, 0, 160, 8, 1},
		{"explicit 3 cols respected when wide", 900, 2, 3, 112, 8, 3},
		{"explicit 4 cols clamped on phone", 350, 4, 4, 112, 8, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeGalleryColumns(tc.availW, tc.count, tc.explicit, tc.minColW, 6, tc.gap)
			if got != tc.want {
				t.Fatalf("ComputeGalleryColumns(%v, %d, %d, %v, 6, %v) = %d, want %d",
					tc.availW, tc.count, tc.explicit, tc.minColW, tc.gap, got, tc.want)
			}
		})
	}
}

func TestGallerySingleMixedAspectTruncationAndLightboxControls(t *testing.T) {
	ClearImageCache()
	tinyImg := makeTestDataURL(120, 120, color.RGBA{40, 110, 170, 255}, color.RGBA{90, 160, 210, 255})
	longImg := makeTestDataURL(120, 360, color.RGBA{180, 90, 60, 255}, color.RGBA{220, 160, 80, 255})
	wideImg := makeTestDataURL(360, 120, color.RGBA{50, 150, 110, 255}, color.RGBA{90, 200, 160, 255})

	// 1. Single small image should not stretch to full 800px width.
	tileW, tileH, fillW := gallerySingleTileSize(800, 120, 120, 0, false, 0)
	if fillW || tileW > 200 || tileH > 200 {
		t.Fatalf("small single image over-stretched: tileW=%.1f tileH=%.1f fillW=%v", tileW, tileH, fillW)
	}
	// Single portrait image should size proportionally instead of full 800px width.
	pW, pH, pFill := gallerySingleTileSize(800, 400, 700, 0, false, 0)
	if pFill || pW >= 400 || pH < 300 || pH > DetailGalleryMaxSingleHeight {
		t.Fatalf("portrait single image unexpected framing: w=%.1f h=%.1f fill=%v", pW, pH, pFill)
	}

	// 2. Render 12-item gallery truncated via maxItems=9 with long/wide badges,
	// captionMode=below, persistent GalleryState, and lightbox keyboard/zoom controls.
	items := make([]any, 0, 12)
	for i := 0; i < 12; i++ {
		src := tinyImg
		if i == 0 {
			src = longImg
		} else if i == 1 {
			src = wideImg
		}
		items = append(items, map[string]any{
			"src":     src,
			"title":   fmt.Sprintf("Shot %d", i+1),
			"caption": fmt.Sprintf("Caption detail %d", i+1),
		})
	}
	node := &bar.Node{
		Type: "Gallery",
		Props: map[string]any{
			"key":         "album-12",
			"layout":      "grid",
			"maxItems":    float64(9),
			"captionMode": "below",
			"aspectRatio": "1:1",
			"gap":         "sm",
			"items":       items,
		},
		OnChangeID: "gal-select",
	}

	gst := NewGalleryState()
	var selectedIndices []int
	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(DetailCanvasBG(true)),
			style.Padding(16),
		).Children(func() {
			RenderNode(node, th, RenderOptions{
				Width:        720,
				Lang:         "zh",
				Offline:      true,
				GalleryState: func(string) *GalleryState { return gst },
				OnActionArg: func(id string, arg any) {
					if id == "gal-select" {
						if idx, ok := arg.(int); ok {
							selectedIndices = append(selectedIndices, idx)
						}
					}
				},
			})
		})
	}, 760, 760)
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()

	joined := strings.Join(tt.Texts(), "|")
	for _, want := range []string{"Shot 1", "Shot 9", "+3", "长图", "全景"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected gallery texts to contain %q, got: %s", want, joined)
		}
	}
	if strings.Contains(joined, "Shot 10") {
		t.Fatalf("Shot 10 should be hidden behind +3 truncation: %s", joined)
	}

	// Clicking "+3" opens lightbox at index 8 (9 / 12) with all 12 items browsable.
	if err := tt.Click("+3"); err != nil {
		t.Fatalf("click +3 failed: %v", err)
	}
	tt.Frame()
	if !gst.LightboxOpen.Peek() || gst.Index.Peek() != 8 {
		t.Fatalf("expected lightbox open at index 8, got open=%v idx=%d", gst.LightboxOpen.Peek(), gst.Index.Peek())
	}
	joined = strings.Join(tt.Texts(), "|")
	if !strings.Contains(joined, "9 / 12") || !strings.Contains(joined, "100%") {
		t.Fatalf("expected lightbox counter 9 / 12 and 100%% zoom pill, got: %s", joined)
	}

	// Arrow right navigates to hidden 10th image (10 / 12); End jumps to 12 / 12; Home to 1 / 12.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if gst.Index.Peek() != 9 || !strings.Contains(strings.Join(tt.Texts(), "|"), "10 / 12") {
		t.Fatalf("KeyRight did not advance to 10 / 12: idx=%d texts=%v", gst.Index.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if gst.Index.Peek() != 11 || !strings.Contains(strings.Join(tt.Texts(), "|"), "12 / 12") {
		t.Fatalf("KeyEnd did not jump to 12 / 12: idx=%d", gst.Index.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if gst.Index.Peek() != 0 || !strings.Contains(strings.Join(tt.Texts(), "|"), "1 / 12") {
		t.Fatalf("KeyHome did not jump to 1 / 12: idx=%d", gst.Index.Peek())
	}

	// Keyboard zoom in (=), zoom out (-), reset (0).
	tt.Key(0, ui.KeyEqual)
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "150%") {
		t.Fatalf("KeyEqual did not zoom to 150%%: %v", tt.Texts())
	}
	tt.Key(0, ui.Key0)
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "100%") {
		t.Fatalf("Key0 did not reset zoom to 100%%: %v", tt.Texts())
	}

	// Escape closes lightbox.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if gst.LightboxOpen.Peek() {
		t.Fatal("expected Escape to close lightbox")
	}
	if len(selectedIndices) == 0 || selectedIndices[0] != 8 {
		t.Fatalf("expected onChange callback starting with 8, got %v", selectedIndices)
	}
}

func TestSplitDynamicCollapseAndAuditMarkdownOnce(t *testing.T) {
	splitNode := &bar.Node{
		Type: "Split",
		Props: map[string]any{
			"key":           "dyn-split",
			"sidebarWidth":  float64(280),
			"collapseWidth": float64(680),
			"activeDetail":  true,
			"backLabel":     "BackToList",
		},
		OnBackID: "go-back",
		Children: []*bar.Node{
			{Type: "Text", Text: "SIDEBAR_PANE"},
			{Type: "Text", Text: "DETAIL_PANE"},
		},
	}

	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderNode(splitNode, th, RenderOptions{Lang: "en"})
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	wideTexts := strings.Join(tt.Texts(), "|")
	if !strings.Contains(wideTexts, "SIDEBAR_PANE") || !strings.Contains(wideTexts, "DETAIL_PANE") {
		t.Fatalf("wide Split should show both panes, got: %s", wideTexts)
	}
	if strings.Contains(wideTexts, "BackToList") {
		t.Fatalf("wide Split should not show collapsed back bar, got: %s", wideTexts)
	}

	// Resizing container below collapseWidth collapses Split dynamically.
	tt.Resize(520, 600)
	tt.Frame()
	tt.Frame()
	narrowTexts := strings.Join(tt.Texts(), "|")
	if !strings.Contains(narrowTexts, "BackToList") || !strings.Contains(narrowTexts, "DETAIL_PANE") {
		t.Fatalf("narrow Split should collapse to detail + back bar, got: %s", narrowTexts)
	}
	if strings.Contains(narrowTexts, "SIDEBAR_PANE") {
		t.Fatalf("narrow Split with activeDetail=true should hide sidebar, got: %s", narrowTexts)
	}

	// Verify AuditDetailSnapshot counts Markdown exactly once (no double increment).
	audit := AuditDetailSnapshot(bar.Snapshot{
		Detail: &bar.Node{
			Type:  "Markdown",
			Props: map[string]any{"text": "# Heading\n\nBody paragraph."},
		},
	}, bar.Spec{})
	if audit.TextCount != 1 {
		t.Fatalf("AuditDetailSnapshot TextCount for single Markdown = %d, want 1", audit.TextCount)
	}
}

func TestIconAcceptsColorAndSizeAliases(t *testing.T) {
	th := ThemeFor(false, false)
	node := &bar.Node{
		Type: "Box",
		Props: map[string]any{
			"width": float64(48), "height": float64(48),
			"alignItems": "center", "justifyContent": "center",
			"background": "#FFFFFF",
		},
		Children: []*bar.Node{
			{
				Type: "Icon",
				Props: map[string]any{
					"name":  "alert-triangle",
					"size":  float64(24),
					"color": "warning",
				},
			},
		},
	}
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderNode(node, th, RenderOptions{Lang: "zh"})
	}, 48, 48)
	tt.Frame()
	tt.Frame()

	img := tt.Image()
	warmPixels := 0
	for y := 0; y < 48; y++ {
		for x := 0; x < 48; x++ {
			c := img.RGBAAt(x, y)
			// Warning amber pixels have noticeably higher R than B (unlike black/grey).
			if c.R > 160 && int(c.R)-int(c.B) > 60 {
				warmPixels++
			}
		}
	}
	if warmPixels < 15 {
		t.Fatalf("expected warning-colored pixels for Icon with color=warning & size=24, got only %d", warmPixels)
	}
}

func TestCollectionViewMixedGridAlignsTextAndMediaCards(t *testing.T) {
	img1 := makeTestDataURL(160, 120, color.RGBA{45, 95, 145, 255}, color.RGBA{120, 175, 210, 255})
	node := &bar.Node{
		Type: "CollectionView",
		Props: map[string]any{
			"key":         "mixed-grid",
			"title":       "Mixed",
			"defaultView": "grid",
			"grid": map[string]any{
				"columns":     float64(2),
				"aspectRatio": "4:3",
				"gap":         "sm",
				"lightbox":    false,
			},
			"items": []any{
				map[string]any{"id": "a", "title": "Text Only Article", "subtitle": "Author A", "badge": "长文", "badgeTone": "accent", "trailing": "♥ 100"},
				map[string]any{"id": "b", "title": "Photo Post", "subtitle": "Author B", "src": img1, "thumb": img1, "badge": "4图", "trailing": "♥ 200"},
			},
		},
	}
	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderNode(node, th, RenderOptions{Width: 340, Lang: "zh", Offline: true})
	}, 340, 360)
	tt.Frame()
	tt.Frame()

	joined := strings.Join(tt.Texts(), "|")
	for _, want := range []string{"Text Only Article", "Photo Post", "长文", "4图"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("mixed CollectionView grid missing %q in %s", want, joined)
		}
	}
}

func TestGalleryLightboxSeedsFromCachedLowerResAndPreloadsAdjacent(t *testing.T) {
	ClearImageCache()
	t.Cleanup(ClearImageCache)

	// Build two PNG data URLs larger than barImageSyncDataMaxLen (24 KiB) so full-res decode is async.
	makeLargeDataURL := func(seedR, seedG, seedB uint8) string {
		const w, h = 240, 240
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				// High-entropy pattern prevents tiny PNG compression so len > 24 KiB.
				n := uint8((x*37 ^ y*73 + x*y) & 0x3f)
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(min(255, int(seedR)+int(n))),
					G: uint8(min(255, int(seedG)+(int(n)>>1))),
					B: uint8(min(255, int(seedB)+(int(n)>>2))),
					A: 255,
				})
			}
		}
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	}
	slide0 := makeLargeDataURL(20, 120, 200)
	slide1 := makeLargeDataURL(200, 40, 40)
	if len(slide0) <= barImageSyncDataMaxLen || len(slide1) <= barImageSyncDataMaxLen {
		t.Fatalf("expected async-sized data URLs (>%d), got %d and %d", barImageSyncDataMaxLen, len(slide0), len(slide1))
	}

	// Simulate grid/thumb already having decoded both at lower resolution (e.g. maxSide=160).
	if decodeDataURLImageSync(slide0, 160) == nil || decodeDataURLImageSync(slide1, 160) == nil {
		t.Fatalf("failed to seed lower-res image cache")
	}

	openSig := ui.NewSignal(true)
	idxSig := ui.NewSignal(0)
	items := []galleryItem{
		{Src: slide0, Thumb: slide0, Title: "Slide 0"},
		{Src: slide1, Thumb: slide1, Title: "Slide 1"},
	}

	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		renderGalleryLightbox(openSig, items, idxSig, nil, th, RenderOptions{Lang: "zh", Offline: true}, renderState{pal: th.Palette(), imgSeq: new(int)}, map[string]any{})
	}, 720, 520)
	tt.Frame()

	// Switch to slide 1 (reddish) and immediately inspect first frame without sleeping for async full-res decode.
	idxSig.Set(1)
	tt.Frame()
	center := tt.Image().RGBAAt(360, 220)
	if center.R < 150 || center.R <= center.B+60 {
		t.Fatalf("expected slide 1 to render immediately from lower-res cache seed without placeholder flash, got center pixel %+v", center)
	}

	// Wait briefly for adjacent full-res preload to complete and verify cache contains full-res entry for slide 0 & 1.
	fullKey0 := imageCacheKey(slide0, "", barImageFullMaxSide)
	fullKey1 := imageCacheKey(slide1, "", barImageFullMaxSide)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, ok0 := lookupImageCache(fullKey0)
		_, ok1 := lookupImageCache(fullKey1)
		if ok0 && ok1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if _, ok := lookupImageCache(fullKey0); !ok {
		t.Fatalf("expected adjacent slide 0 to be preloaded at full resolution")
	}
	if _, ok := lookupImageCache(fullKey1); !ok {
		t.Fatalf("expected active slide 1 to finish full-resolution decode")
	}
}
