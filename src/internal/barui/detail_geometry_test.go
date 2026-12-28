package barui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
)

// Near-exact-color connected components isolate the actual painted loading media
// rectangles from the rest of the UI, independent of text/font rasterization.
// A small tolerance accommodates image resampling on the populated side.
func paintedGeometry(img *image.RGBA, ink color.RGBA) []image.Rectangle {
	same := func(c color.RGBA) bool {
		near := func(a, b uint8) bool { return int(a)-int(b) >= -3 && int(a)-int(b) <= 3 }
		return near(c.R, ink.R) && near(c.G, ink.G) && near(c.B, ink.B) && near(c.A, ink.A)
	}
	seen := make([]bool, img.Bounds().Dx()*img.Bounds().Dy())
	var out []image.Rectangle
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if seen[idx] || !same(img.RGBAAt(x, y)) {
				continue
			}
			seen[idx] = true
			stack := []image.Point{{X: x, Y: y}}
			bounds := image.Rect(x, y, x+1, y+1)
			for len(stack) > 0 {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, q := range []image.Point{{X: n.X + 1, Y: n.Y}, {X: n.X - 1, Y: n.Y}, {X: n.X, Y: n.Y + 1}, {X: n.X, Y: n.Y - 1}} {
					if q.X < 0 || q.X >= w || q.Y < 0 || q.Y >= h {
						continue
					}
					i := q.Y*w + q.X
					if seen[i] || !same(img.RGBAAt(q.X, q.Y)) {
						continue
					}
					seen[i] = true
					bounds = bounds.Union(image.Rect(q.X, q.Y, q.X+1, q.Y+1))
					stack = append(stack, q)
				}
			}
			out = append(out, bounds)
		}
	}
	return out
}

func geometryFrame(t *testing.T, node *bar.Node, width int, dark bool) *ui.Tester {
	t.Helper()
	th := ThemeFor(dark, false)
	th.SurfaceHover = mygostyle.RGBA(251, 17, 167, 1)
	th.PastelSky, th.PastelMint, th.PastelCream = th.SurfaceHover, th.SurfaceHover, th.SurfaceHover
	th.PastelLavender, th.PastelPink, th.PastelSand = th.SurfaceHover, th.SurfaceHover, th.SurfaceHover
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		RenderNode(node, th, RenderOptions{Width: float32(width), Lang: "en", Offline: true})
	}, float32(width), 900)
	tt.SetDark(dark)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	return tt
}
func geometryShot(t *testing.T, name string, tt *ui.Tester) {
	t.Helper()
	if dir := os.Getenv("SB_GEOMETRY_SHOTS"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}
func TestSkeletonSplitMatchesConfiguredGeometry(t *testing.T) {
	ink := color.RGBA{251, 17, 167, 255}
	for _, bp := range []int{680, 700} {
		for _, width := range []int{679, 680, 699, 700, 980} {
			t.Run(fmt.Sprintf("%d/%d", bp, width), func(t *testing.T) {
				props := map[string]any{"variant": "split", "animate": false, "collapseWidth": float64(bp), "sidebarWidth": float64(376)}
				sk := geometryFrame(t, &bar.Node{Type: "Skeleton", Props: props}, width, false)
				geometryShot(t, fmt.Sprintf("split-%d-%d-loading", bp, width), sk)
				live := geometryFrame(t, &bar.Node{Type: "Split", Props: props, Children: []*bar.Node{
					{Type: "Text", Text: "Master panel"}, {Type: "Text", Text: "Detail content"},
				}}, width, false)
				geometryShot(t, fmt.Sprintf("split-%d-%d-live", bp, width), live)
				detail, found := live.Find("Detail content")
				shouldWide := width >= bp
				if found != shouldWide {
					t.Fatalf("real Split visibility=%v, want %v", found, shouldWide)
				}
				boxes := paintedGeometry(sk.Image(), ink)
				var media image.Rectangle
				for _, b := range boxes {
					if b.Dy() >= 120 && b.Dx() > 100 {
						media = b
						break
					}
				}
				if (!media.Empty()) != shouldWide {
					t.Fatalf("loading split visibility does not match live, media=%v boxes=%v", media, boxes)
				}
				if shouldWide {
					// Right pane skeleton media uses its own 18 DIP padding;
					// compare the pane start, not the differently styled Text.
					want := int(detail.X) + 18
					if delta := media.Min.X - want; delta < -4 || delta > 4 {
						t.Fatalf("loading right pane starts at %d, live+18 at %d", media.Min.X, want)
					}
				}
			})
		}
	}
}
func TestCollectionLoadingGridMatchesMediaGeometry(t *testing.T) {
	ink := color.RGBA{251, 17, 167, 255}
	data := makeTestDataURL(80, 80, ink, ink)
	cases := []struct {
		name    string
		width   int
		columns int
		aspect  string
		gap     int
		minW    int
	}{
		{"narrow", 320, 3, "16:9", 12, 120},
		{"two-cols", 510, 2, "16:9", 16, 120},
		{"wide", 900, 4, "2:3", 6, 180},
		{"auto", 840, 0, "1:1", 20, 160},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			grid := map[string]any{"aspectRatio": tc.aspect, "gap": float64(tc.gap), "minColumnWidth": float64(tc.minW), "showCaption": false}
			if tc.columns > 0 {
				grid["columns"] = float64(tc.columns)
			}
			props := map[string]any{"key": "geometry", "views": []any{"grid"}, "view": "grid", "grid": grid, "loading": true, "skeletonCount": float64(4), "items": []any{}}
			node := &bar.Node{Type: "CollectionView", Props: props}
			sk := geometryFrame(t, node, tc.width, true)
			geometryShot(t, tc.name+"-loading", sk)
			props["loading"] = false
			var items []any
			for i := 0; i < 4; i++ {
				items = append(items, map[string]any{"id": fmt.Sprint(i), "title": fmt.Sprint(i), "src": data})
			}
			props["items"] = items
			live := geometryFrame(t, node, tc.width, true)
			geometryShot(t, tc.name+"-live", live)
			media := func(tt *ui.Tester) []image.Rectangle {
				var out []image.Rectangle
				for _, r := range paintedGeometry(tt.Image(), ink) {
					if r.Dx() >= 50 && r.Dy() >= 60 {
						out = append(out, r)
					}
				}
				return out
			}
			a, b := media(sk), media(live)
			if len(a) != len(b) || len(a) < 2 {
				t.Fatalf("loading/live media=%v / %v", a, b)
			}
			// List of visible media row/column rectangles; no text-dependent measurements.
			close := func(a, b int) bool { return a-b >= -3 && a-b <= 3 }
			for i := range a {
				if !close(a[i].Min.X, b[i].Min.X) || !close(a[i].Dx(), b[i].Dx()) || !close(a[i].Dy(), b[i].Dy()) || !close(a[i].Min.Y-a[0].Min.Y, b[i].Min.Y-b[0].Min.Y) {
					t.Fatalf("loading/live tiles mismatch: %v / %v", a, b)
				}
			}
		})
	}
}

func TestCollectionLoadingListMatchesThumbnailAndDensity(t *testing.T) {
	ink := color.RGBA{251, 17, 167, 255}
	data := makeTestDataURL(80, 80, ink, ink)
	for _, density := range []string{"compact", "standard", "comfortable"} {
		t.Run(density, func(t *testing.T) {
			cfg := map[string]any{"density": density, "thumbAspect": "3:2"}
			props := map[string]any{"key": "list-geometry", "views": []any{"list"}, "view": "list", "list": cfg, "loading": true, "skeletonCount": float64(3), "items": []any{}}
			node := &bar.Node{Type: "CollectionView", Props: props}
			sk := geometryFrame(t, node, 390, false)
			geometryShot(t, "list-"+density+"-loading", sk)
			props["loading"] = false
			var items []any
			for i := 0; i < 3; i++ {
				items = append(items, map[string]any{"id": fmt.Sprint(i), "title": "Item", "subtitle": "Description", "src": data, "thumb": data})
			}
			props["items"] = items
			live := geometryFrame(t, node, 390, false)
			geometryShot(t, "list-"+density+"-live", live)
			media := func(tt *ui.Tester) []image.Rectangle {
				var out []image.Rectangle
				for _, r := range paintedGeometry(tt.Image(), ink) {
					if r.Dx() >= 25 && r.Dy() >= 25 {
						out = append(out, r)
					}
				}
				return out
			}
			a, b := media(sk), media(live)
			if len(a) != 3 || len(b) != 3 {
				t.Fatalf("loading/live thumbnails=%v / %v", a, b)
			}
			close := func(a, b int) bool { return a-b >= -3 && a-b <= 3 }
			for i := range a {
				if !close(a[i].Min.X, b[i].Min.X) || !close(a[i].Dx(), b[i].Dx()) || !close(a[i].Dy(), b[i].Dy()) {
					t.Fatalf("loading/live thumbnail mismatch: %v / %v", a, b)
				}
			}
		})
	}
}

func TestCollectionLoadingColorCardsMatchColumns(t *testing.T) {
	ink := color.RGBA{251, 17, 167, 255}
	for _, tc := range []struct{ width, columns int }{{390, 1}, {510, 2}, {900, 4}, {900, 0}} {
		t.Run(fmt.Sprintf("%d-%d", tc.width, tc.columns), func(t *testing.T) {
			cfg := map[string]any{"minColumnWidth": float64(120), "gap": float64(14)}
			if tc.columns > 0 {
				cfg["columns"] = float64(tc.columns)
			}
			props := map[string]any{"key": "cards-geometry", "views": []any{"cards"}, "view": "cards", "cards": cfg, "loading": true, "skeletonCount": float64(4), "items": []any{}}
			node := &bar.Node{Type: "CollectionView", Props: props}
			sk := geometryFrame(t, node, tc.width, true)
			geometryShot(t, fmt.Sprintf("cards-%d-%d-loading", tc.width, tc.columns), sk)
			props["loading"] = false
			var items []any
			for i := 0; i < 4; i++ {
				items = append(items, map[string]any{"id": fmt.Sprint(i), "title": "Item", "subtitle": "Description", "value": "100"})
			}
			props["items"] = items
			live := geometryFrame(t, node, tc.width, true)
			geometryShot(t, fmt.Sprintf("cards-%d-%d-live", tc.width, tc.columns), live)
			cards := func(tt *ui.Tester) []image.Rectangle {
				var out []image.Rectangle
				for _, r := range paintedGeometry(tt.Image(), ink) {
					if r.Dx() > 70 && r.Dy() > 30 {
						out = append(out, r)
					}
				}
				return out
			}
			a, b := cards(sk), cards(live)
			if len(a) != 4 || len(b) != 4 {
				t.Fatalf("loading/live color cards=%v / %v", a, b)
			}
			for i := range a {
				if d := a[i].Min.X - b[i].Min.X; d < -3 || d > 3 {
					t.Fatalf("color-card x = %v vs %v", a, b)
				}
				if d := a[i].Dx() - b[i].Dx(); d < -3 || d > 3 {
					t.Fatalf("color-card width = %v vs %v", a, b)
				}
			}
		})
	}
}
