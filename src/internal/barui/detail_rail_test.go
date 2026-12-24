package barui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestComputeRailScrollSpy(t *testing.T) {
	anchors := []RailSectionAnchor{
		{ID: "city", Top: 0, Height: 300},
		{ID: "square", Top: 320, Height: 300},
		{ID: "champion", Top: 640, Height: 300},
		{ID: "coffee", Top: 960, Height: 140},
	}
	const (
		vpH  float32 = 500
		cntH float32 = 1140
		thr  float32 = 36
	)

	cases := []struct {
		name    string
		scrollY float32
		want    string
	}{
		{"at top", 0, "city"},
		{"within first section", 220, "city"},
		{"crosses into second section with threshold", 290, "square"},
		{"middle of second section", 450, "square"},
		{"crosses into third section", 610, "champion"},
		{"near bottom activates trailing short section", 636, "coffee"},
		{"at exact bottom", 640, "coffee"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeRailScrollSpy(tc.scrollY, vpH, cntH, anchors, thr)
			if got != tc.want {
				t.Fatalf("ComputeRailScrollSpy(y=%v) = %q, want %q", tc.scrollY, got, tc.want)
			}
		})
	}

	if got := ComputeRailScrollSpy(100, vpH, cntH, nil, thr); got != "" {
		t.Fatalf("empty anchors should return empty string, got %q", got)
	}
	single := []RailSectionAnchor{{ID: "only", Top: 0, Height: 200}}
	if got := ComputeRailScrollSpy(50, vpH, 200, single, thr); got != "only" {
		t.Fatalf("single anchor should return 'only', got %q", got)
	}
}

func TestComputeRailScrollTarget(t *testing.T) {
	anchors := []RailSectionAnchor{
		{ID: "a", Top: 0, Height: 280},
		{ID: "b", Top: 300, Height: 280},
		{ID: "c", Top: 600, Height: 140},
	}

	if y, ok := ComputeRailScrollTarget("a", anchors, 450); !ok || y != 0 {
		t.Fatalf("target a = (%v, %v), want (0, true)", y, ok)
	}
	if y, ok := ComputeRailScrollTarget("b", anchors, 450); !ok || y != 300 {
		t.Fatalf("target b = (%v, %v), want (300, true)", y, ok)
	}
	if y, ok := ComputeRailScrollTarget("c", anchors, 450); !ok || y != 450 {
		t.Fatalf("target c should clamp to maxScrollY=450, got (%v, %v)", y, ok)
	}
	if _, ok := ComputeRailScrollTarget("missing", anchors, 450); ok {
		t.Fatal("missing section should return found=false")
	}
}

func TestBuildRailGroupsAndCollapse(t *testing.T) {
	cats := []bar.RailCategory{
		{ID: "all", Label: "All"},
		{ID: "hot", Label: "Hot"},
		{ID: "g1a", Label: "Top Food", Group: "Curated"},
		{ID: "g2a", Label: "Night", Group: "Now"},
		{ID: "g1b", Label: "Must Eat", Group: "Curated"},
		{ID: "plain", Label: "Plain"},
	}
	groups := BuildRailGroups(cats)
	if len(groups) != 4 {
		t.Fatalf("expected 4 groups, got %d: %+v", len(groups), groups)
	}
	if groups[0].Name != "" || len(groups[0].Categories) != 2 {
		t.Fatalf("unexpected group[0]: %+v", groups[0])
	}
	if groups[1].Name != "Curated" || len(groups[1].Categories) != 2 {
		t.Fatalf("expected 'Curated' to collect both entries, got %+v", groups[1])
	}
	if groups[2].Name != "Now" || len(groups[2].Categories) != 1 {
		t.Fatalf("unexpected group[2]: %+v", groups[2])
	}
	if groups[3].Name != "" || len(groups[3].Categories) != 1 {
		t.Fatalf("unexpected group[3]: %+v", groups[3])
	}

	if !ShouldCollapseRail(390, 640) {
		t.Fatal("expected 390 DIP to collapse below 640")
	}
	if !ShouldCollapseRail(639, 640) {
		t.Fatal("expected 639 DIP to collapse below 640")
	}
	if ShouldCollapseRail(640, 640) {
		t.Fatal("expected 640 DIP not to collapse at 640")
	}
	if ShouldCollapseRail(980, 0) {
		t.Fatal("expected 980 DIP not to collapse with default collapseWidth")
	}
}

func TestComputeCardRailWidthPeekAndNarrow(t *testing.T) {
	// Desktop right pane (800 DIP), 5 image cards -> next card must peek.
	w := ComputeCardRailWidth(800, 0, 28, 12, 5, "image")
	if w < DetailCardRailMinWidth || w > DetailCardRailMaxWidth {
		t.Fatalf("desktop image cardW %v out of bounds", w)
	}
	// Check that visible complete cards + gaps leave ~28 DIP for next card peek.
	visible := int((800 - 28 + 12) / (w + 12))
	if visible < 2 {
		t.Fatalf("expected >= 2 visible cards on 800px desktop, got %d (w=%v)", visible, w)
	}
	occupied := float32(visible)*w + float32(visible)*12
	if peekLeft := 800 - occupied; peekLeft < 20 || peekLeft > 40 {
		t.Fatalf("expected ~28 DIP peek on 800px desktop, got %.1f (w=%.1f, visible=%d)", peekLeft, w, visible)
	}

	// Narrow phone (366 DIP), explicit overly-wide cardWidth=440 should clamp safely.
	narrowW := ComputeCardRailWidth(366, 440, 28, 12, 4, "rank")
	if narrowW > 366-28 {
		t.Fatalf("narrow explicit cardW %v exceeds availW-peek (%v)", narrowW, 366-28)
	}

	// Single item should not over-expand past availW.
	singleW := ComputeCardRailWidth(320, 0, 28, 12, 1, "image")
	if singleW > 320 || singleW < DetailCardRailMinWidth {
		t.Fatalf("single cardW %v unexpected on 320px", singleW)
	}
}

func makeCategoryRailTestNode(img1, img2 string) *bar.Node {
	makeRankItems := func(prefix string) []any {
		out := make([]any, 0, 6)
		for i := 1; i <= 6; i++ {
			out = append(out, map[string]any{
				"id":       fmt.Sprintf("%s-%d", prefix, i),
				"rank":     fmt.Sprintf("%02d", i),
				"title":    fmt.Sprintf("%s Shop %d", prefix, i),
				"subtitle": "Signature · 4.9",
				"meta":     "3.2k saved",
				"thumb":    img1,
			})
		}
		return out
	}
	makeImageItems := func(prefix string) []any {
		out := make([]any, 0, 4)
		for i := 1; i <= 4; i++ {
			out = append(out, map[string]any{
				"id":       fmt.Sprintf("%s-%d", prefix, i),
				"title":    fmt.Sprintf("%s District %d", prefix, i),
				"subtitle": "Popular evening street",
				"footer":   "64 spots listed",
				"src":      img2,
			})
		}
		return out
	}
	makeOverlayItems := func(prefix string) []any {
		out := make([]any, 0, 4)
		for i := 1; i <= 4; i++ {
			out = append(out, map[string]any{
				"id":              fmt.Sprintf("%s-%d", prefix, i),
				"title":           fmt.Sprintf("%s Pick %d", prefix, i),
				"overlayTitle":    fmt.Sprintf("%d%%", 96-i),
				"overlaySubtitle": "Local repeat rate",
				"tags":            []any{"Classic", "Must Try"},
				"src":             img1,
			})
		}
		return out
	}

	return &bar.Node{
		Type: "CategoryRail",
		Props: map[string]any{
			"key":           "test-rail",
			"accentColor":   "warning",
			"railWidth":     float64(140),
			"collapseWidth": float64(640),
			"categories": []any{
				map[string]any{"id": "city", "label": "All City", "subtitle": "2026"},
				map[string]any{"id": "square", "label": "Street Plaza", "badge": "Hot", "badgeTone": "warning"},
				map[string]any{"id": "champion", "label": "Champion", "subtitle": "Picked", "group": "Curated"},
				map[string]any{"id": "must-eat", "label": "Must Eat", "badge": "New", "group": "Curated"},
			},
			"sections": []any{
				map[string]any{"id": "city", "title": "Local Specialties", "subtitle": "Top voted dishes", "badge": "2026"},
				map[string]any{"id": "square", "title": "Hot Districts", "subtitle": "Walkable food streets"},
				map[string]any{"id": "champion", "title": "Right Now", "subtitle": "High repeat favorites"},
				map[string]any{"id": "must-eat", "title": "Must Eat Classics", "subtitle": "Neighborhood legends"},
			},
		},
		OnChangeID: "rail-select",
		Children: []*bar.Node{
			{
				Type: "CardRail",
				Props: map[string]any{
					"key":     "rail-city",
					"variant": "rank",
					"rows":    float64(3),
					"items":   makeRankItems("City"),
				},
				OnChangeID: "card-select",
			},
			{
				Type: "CardRail",
				Props: map[string]any{
					"key":         "rail-square",
					"variant":     "image",
					"aspectRatio": "16:10",
					"items":       makeImageItems("Plaza"),
				},
				OnChangeID: "card-select",
			},
			{
				Type: "CardRail",
				Props: map[string]any{
					"key":         "rail-champion",
					"variant":     "overlay",
					"aspectRatio": "4:3",
					"items":       makeOverlayItems("Champ"),
				},
				OnChangeID: "card-select",
			},
			{
				Type: "CardRail",
				Props: map[string]any{
					"key":     "rail-must",
					"variant": "rank",
					"rows":    float64(3),
					"items":   makeRankItems("Must"),
				},
				OnChangeID: "card-select",
			},
		},
	}
}

func TestCategoryRailClickScrollSpyGroupCollapseAndCardClick(t *testing.T) {
	img1 := makeTestDataURL(160, 120, color.RGBA{180, 90, 45, 255}, color.RGBA{225, 165, 90, 255})
	img2 := makeTestDataURL(160, 120, color.RGBA{35, 83, 122, 255}, color.RGBA{94, 163, 170, 255})
	node := makeCategoryRailTestNode(img1, img2)

	selStates := map[string]*ui.Signal[string]{}
	viewStates := map[string]*ui.Signal[string]{}
	scrollStates := map[string]*ui.ScrollState{}
	var catEvents []string
	var cardEvents []string

	th := ThemeFor(true, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(DetailCanvasBG(true)),
		).Children(func() {
			RenderNode(node, th, RenderOptions{
				Width:   920,
				Lang:    "en",
				Offline: true,
				SelectionState: func(k string) *ui.Signal[string] {
					if selStates[k] == nil {
						selStates[k] = ui.NewSignal("")
					}
					return selStates[k]
				},
				ViewState: func(k string) *ui.Signal[string] {
					if viewStates[k] == nil {
						viewStates[k] = ui.NewSignal("")
					}
					return viewStates[k]
				},
				ScrollState: func(k string) *ui.ScrollState {
					if scrollStates[k] == nil {
						scrollStates[k] = ui.NewScrollState()
					}
					return scrollStates[k]
				},
				OnActionArg: func(id string, arg any) {
					switch id {
					case "rail-select":
						catEvents = append(catEvents, fmt.Sprint(arg))
					case "card-select":
						cardEvents = append(cardEvents, fmt.Sprint(arg))
					}
				},
			})
		})
	}, 920, 460)
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()

	activeSig := selStates["rail:test-rail"]
	contentSS := scrollStates["rail-content:test-rail"]
	if activeSig == nil || contentSS == nil {
		t.Fatalf("expected activeSig and contentSS to be initialized; selStates=%v scrollStates=%v", selStates, scrollStates)
	}
	if activeSig.Peek() != "city" {
		t.Fatalf("initial active category = %q, want 'city'", activeSig.Peek())
	}

	// 1. Click a card inside CardRail -> verify click callback.
	if err := tt.Click("City Shop 1"); err != nil {
		t.Fatalf("click CardRail rank item: %v", err)
	}
	tt.Frame()
	if len(cardEvents) != 1 || cardEvents[0] != "City-1" {
		t.Fatalf("cardEvents = %v, want [City-1]", cardEvents)
	}

	// 2. Click left-rail category "Champion" -> scrolls right pane down & highlights "champion".
	if err := tt.Click("Champion"); err != nil {
		t.Fatalf("click left rail 'Champion': %v", err)
	}
	tt.Frame()
	tt.Frame()
	if activeSig.Peek() != "champion" {
		t.Fatalf("active category after clicking Champion = %q, want 'champion'", activeSig.Peek())
	}
	if contentSS.Y() <= 100 {
		t.Fatalf("expected content scroll Y > 100 after clicking Champion, got %v", contentSS.Y())
	}
	if len(catEvents) == 0 || catEvents[len(catEvents)-1] != "champion" {
		t.Fatalf("expected rail-select 'champion', got %v", catEvents)
	}

	// 3. Scroll right content back to top -> scroll-spy automatically updates active back to "city".
	contentSS.ScrollTo(0, 0)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if activeSig.Peek() != "city" {
		t.Fatalf("scroll-spy at Y=0 active category = %q, want 'city'", activeSig.Peek())
	}

	// 4. Scroll right content to middle (~360 DIP) -> scroll-spy activates "square".
	contentSS.ScrollTo(0, 360)
	tt.Frame()
	tt.Frame()
	if activeSig.Peek() != "square" {
		t.Fatalf("scroll-spy at Y=360 active category = %q, want 'square'", activeSig.Peek())
	}

	// 5. Collapse and expand category group "Curated".
	if err := tt.Click("Curated"); err != nil {
		t.Fatalf("click group header 'Curated': %v", err)
	}
	tt.Frame()
	// HasExactText: HasText is a substring match and would also hit the
	// right-pane section title "Must Eat Classics", which stays visible.
	if tt.HasExactText("Must Eat") {
		t.Fatal("expected 'Must Eat' to hide when 'Curated' group is collapsed")
	}
	if err := tt.Click("Curated"); err != nil {
		t.Fatalf("re-expand group header 'Curated': %v", err)
	}
	tt.Frame()
	if !tt.HasExactText("Must Eat") {
		t.Fatal("expected 'Must Eat' to reappear when 'Curated' group is expanded")
	}
}

func TestCategoryRailNarrowCollapseAndOverflowSafety(t *testing.T) {
	img1 := makeTestDataURL(160, 120, color.RGBA{180, 90, 45, 255}, color.RGBA{225, 165, 90, 255})
	img2 := makeTestDataURL(160, 120, color.RGBA{35, 83, 122, 255}, color.RGBA{94, 163, 170, 255})
	node := makeCategoryRailTestNode(img1, img2)

	selSig := ui.NewSignal("")
	scrollStates := map[string]*ui.ScrollState{}

	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(DetailCanvasBG(false)),
		).Children(func() {
			RenderNode(node, th, RenderOptions{
				Width:          390,
				Lang:           "en",
				Offline:        true,
				SelectionState: func(string) *ui.Signal[string] { return selSig },
				ScrollState: func(k string) *ui.ScrollState {
					if scrollStates[k] == nil {
						scrollStates[k] = ui.NewScrollState()
					}
					return scrollStates[k]
				},
			})
		})
	}, 390, 720)
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()

	// In narrow mode, "All City" and "Street Plaza" should be laid out side-by-side
	// in the top horizontal strip (same Y band, different X).
	r1, ok1 := tt.Find("All City")
	r2, ok2 := tt.Find("Street Plaza")
	if !ok1 || !ok2 {
		t.Fatalf("expected narrow pills 'All City' and 'Street Plaza', found=%v/%v texts=%v", ok1, ok2, tt.Texts())
	}
	if absF32(r1.Y-r2.Y) > 6 || r2.X <= r1.X {
		t.Fatalf("expected horizontal top strip in narrow mode, got All City=%+v Street Plaza=%+v", r1, r2)
	}

	// Clicking a top pill on narrow screen still scrolls content down.
	if err := tt.Click("Street Plaza"); err != nil {
		t.Fatalf("click narrow pill 'Street Plaza': %v", err)
	}
	tt.Frame()
	tt.Frame()
	if selSig.Peek() != "square" {
		t.Fatalf("narrow active category = %q, want 'square'", selSig.Peek())
	}
	contentSS := scrollStates["rail-content:test-rail"]
	if contentSS == nil || contentSS.Y() <= 0 {
		t.Fatalf("expected narrow content scroll Y > 0 after clicking pill, got %+v", contentSS)
	}
}

func TestRailDemoExampleRendersCleanly(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "examples", "rail-demo.bar")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read rail-demo.bar: %v", err)
	}
	sp, warnings, err := bar.CompileCheck(string(raw))
	if err != nil {
		t.Fatalf("CompileCheck rail-demo.bar: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected compile warnings: %v", warnings)
	}
	inst, err := bar.NewInstance(sp, bar.Options{Offline: true, Theme: "dark", Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("runtime error: %s", snap.Error)
	}
	val := bar.ValidateDetailTree(sp, snap)
	if !val.OK {
		t.Fatalf("ValidateDetailTree errors: %+v", val.Errors)
	}
	audit := AuditDetailSnapshot(snap, sp)
	if !audit.OK {
		t.Fatalf("AuditDetailSnapshot warnings: %v", audit.Warnings)
	}

	for _, tc := range []struct {
		name string
		dark bool
		w, h int
	}{
		{"desktop-light", false, 980, 680},
		{"desktop-dark", true, 980, 680},
		{"narrow-dark", true, 390, 844},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := RenderPreview(snap, PreviewOptions{
				Surface: "detail",
				Spec:    sp,
				Dark:    tc.dark,
				Width:   tc.w,
				Height:  tc.h,
				Scale:   2,
			})
			if err != nil {
				t.Fatalf("RenderPreview(%s): %v", tc.name, err)
			}
			if len(res.PNG) == 0 {
				t.Fatalf("empty PNG for %s", tc.name)
			}
			joined := strings.Join(res.Texts, "|")
			for _, want := range []string{"全城", "当地特色菜", "阿婆砂锅煲仔饭", "热门聚集地"} {
				if !strings.Contains(joined, want) {
					t.Fatalf("[%s] preview texts missing %q: %s", tc.name, want, joined)
				}
			}
		})
	}
}
