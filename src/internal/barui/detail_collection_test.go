package barui

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func testDetailSpec(layout string) bar.Spec {
	return bar.Spec{
		ID:           "detail-collection-test",
		Title:        "Detail Collection Test",
		Surfaces:     []string{"detail"},
		DetailLayout: layout,
	}
}

func assertDetailValidAndPreview(t *testing.T, name string, sp bar.Spec, detail *bar.Node) {
	t.Helper()
	snap := bar.Snapshot{Detail: detail}
	if val := bar.ValidateDetailTree(sp, snap); !val.OK {
		t.Fatalf("[%s] ValidateDetailTree errors: %+v", name, val.Errors)
	}
	if audit := AuditDetailSnapshot(snap, sp); !audit.OK {
		t.Fatalf("[%s] AuditDetailSnapshot warnings: %v", name, audit.Warnings)
	}
	for _, dark := range []bool{false, true} {
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:    dark,
			Surface: "detail",
			Spec:    sp,
			Scale:   1,
		})
		if err != nil {
			t.Fatalf("[%s] RenderPreview(dark=%v) error: %v", name, dark, err)
		}
		if len(res.PNG) == 0 {
			t.Fatalf("[%s] RenderPreview(dark=%v) produced empty PNG", name, dark)
		}
	}
}

func TestSplitAsyncStatesAndSelectionSwitch(t *testing.T) {
	sp := testDetailSpec("split")
	sidebar := &bar.Node{
		Type: "List",
		Props: map[string]any{
			"key":      "split-nav",
			"selected": "a",
			"items": []any{
				map[string]any{"id": "a", "title": "Alpha Thread", "subtitle": "First item"},
				map[string]any{"id": "b", "title": "Beta Thread", "subtitle": "Second item"},
			},
		},
		OnChangeID: "pick-item",
	}
	content := &bar.Node{
		Type: "Scroll",
		Props: map[string]any{
			"key":        "detail-body",
			"fillWidth":  true,
			"fillHeight": true,
		},
		Children: []*bar.Node{
			{Type: "Text", Text: "Loaded detail body"},
		},
	}

	// 1. Validate & preview detailLoading (thread skeleton), detailRefreshing, detailError, detailEmpty.
	cases := []struct {
		name  string
		props map[string]any
		retry string
	}{
		{
			name: "detailLoading-thread",
			props: map[string]any{
				"key":            "sp-load",
				"detailLoading":  true,
				"detailSkeleton": "thread",
				"detailKey":      "a",
			},
		},
		{
			name: "detailRefreshing",
			props: map[string]any{
				"key":              "sp-refresh",
				"detailRefreshing": true,
				"detailKey":        "a",
			},
		},
		{
			name: "detailError",
			props: map[string]any{
				"key":               "sp-err",
				"detailError":       "Upstream API timed out",
				"detailErrorAction": "Retry now",
				"detailKey":         "a",
			},
			retry: "retry-detail",
		},
		{
			name: "detailEmpty",
			props: map[string]any{
				"key":                    "sp-empty",
				"detailEmpty":            true,
				"detailEmptyTitle":       "No thread selected",
				"detailEmptyDescription": "Choose a conversation from the left list.",
				"detailEmptyIcon":        "inbox",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &bar.Node{
				Type:      "Split",
				Props:     tc.props,
				Children:  []*bar.Node{sidebar, content},
				OnRetryID: tc.retry,
			}
			assertDetailValidAndPreview(t, tc.name, sp, node)
		})
	}

	// 2. Interactive test: error retry fires OnRetryID, fallback fires OnClickID,
	//    and switching detailKey scopes right-pane scroll state cleanly.
	t.Run("interactive-retry-and-detailKey-scoping", func(t *testing.T) {
		var retryClicks, fallbackClicks int
		errSplit := &bar.Node{
			Type: "Split",
			Props: map[string]any{
				"key":               "sp-retry-test",
				"detailError":       "Connection reset",
				"detailErrorAction": "Try Again",
			},
			Children:  []*bar.Node{sidebar, content},
			OnRetryID: "split-retry",
		}
		th := ThemeFor(true, false)
		tt := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			RenderNode(errSplit, th, RenderOptions{
				Width: 960,
				Lang:  "en",
				OnAction: func(id string) {
					if id == "split-retry" {
						retryClicks++
					}
					if id == "split-click-fallback" {
						fallbackClicks++
					}
				},
			})
		}, 960, 600)
		tt.Frame()
		tt.Frame()
		joined := strings.Join(tt.Texts(), "|")
		if !strings.Contains(joined, "Connection reset") || !strings.Contains(joined, "Try Again") {
			t.Fatalf("expected error text & action button, got: %s", joined)
		}
		if err := tt.Click("Try Again"); err != nil {
			t.Fatalf("failed to click Try Again: %v", err)
		}
		tt.Frame()
		if retryClicks != 1 {
			t.Fatalf("retryClicks = %d, want 1", retryClicks)
		}

		// Verify OnClickID fallback when OnRetryID is omitted.
		errSplitFallback := &bar.Node{
			Type: "Split",
			Props: map[string]any{
				"key":               "sp-retry-fb",
				"detailError":       "Offline",
				"detailErrorAction": "Reload",
			},
			Children:  []*bar.Node{sidebar, content},
			OnClickID: "split-click-fallback",
		}
		tt2 := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			RenderNode(errSplitFallback, th, RenderOptions{
				Width: 960,
				Lang:  "en",
				OnAction: func(id string) {
					if id == "split-click-fallback" {
						fallbackClicks++
					}
				},
			})
		}, 960, 600)
		tt2.Frame()
		tt2.Frame()
		if err := tt2.Click("Reload"); err != nil {
			t.Fatalf("failed to click Reload: %v", err)
		}
		tt2.Frame()
		if fallbackClicks != 1 {
			t.Fatalf("fallbackClicks = %d, want 1", fallbackClicks)
		}

		// Verify switching detailKey scopes right pane ScrollState keys.
		seenScrollKeys := map[string]bool{}
		selectedSig := ui.NewSignal("a")
		tt3 := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			ui.Dynamic(func() {
				cur := selectedSig.Get()
				splitNode := &bar.Node{
					Type: "Split",
					Props: map[string]any{
						"key":       "sp-switch",
						"detailKey": cur,
					},
					Children: []*bar.Node{
						{
							Type: "List",
							Props: map[string]any{
								"selected": cur,
								"items": []any{
									map[string]any{"id": "a", "title": "Alpha Thread"},
									map[string]any{"id": "b", "title": "Beta Thread"},
								},
							},
							OnChangeID: "pick-thread",
						},
						{
							Type: "Scroll",
							Props: map[string]any{
								"key":        "pane-scroll",
								"fillWidth":  true,
								"fillHeight": true,
							},
							Children: []*bar.Node{
								{Type: "Text", Text: "Detail for " + cur},
							},
						},
					},
				}
				RenderNode(splitNode, th, RenderOptions{
					Width: 960,
					Lang:  "en",
					ScrollState: func(k string) *ui.ScrollState {
						seenScrollKeys[k] = true
						return ui.NewScrollState()
					},
					OnActionArg: func(id string, arg any) {
						if id == "pick-thread" {
							selectedSig.Set(fmt.Sprint(arg))
						}
					},
				})
			})
		}, 960, 600)
		tt3.Frame()
		tt3.Frame()
		if !strings.Contains(strings.Join(tt3.Texts(), "|"), "Detail for a") {
			t.Fatalf("expected Detail for a, got %v", tt3.Texts())
		}
		if err := tt3.Click("Beta Thread"); err != nil {
			t.Fatalf("failed to click Beta Thread: %v", err)
		}
		tt3.Frame()
		tt3.Frame()
		if !strings.Contains(strings.Join(tt3.Texts(), "|"), "Detail for b") {
			t.Fatalf("expected Detail for b after switch, got %v", tt3.Texts())
		}
		if !seenScrollKeys["split:sp-switch:a:pane-scroll"] || !seenScrollKeys["split:sp-switch:b:pane-scroll"] {
			t.Fatalf("expected scoped scroll keys for a and b, got %v", seenScrollKeys)
		}
	})

	// 3. Single-child Split renders calm EmptyState without panicking.
	t.Run("single-child-empty-fallback", func(t *testing.T) {
		singleSplit := &bar.Node{
			Type: "Split",
			Props: map[string]any{
				"key":              "sp-single",
				"detailEmptyTitle": "Pick something",
			},
			Children: []*bar.Node{sidebar},
		}
		th := ThemeFor(false, false)
		tt := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			RenderNode(singleSplit, th, RenderOptions{Width: 920, Lang: "en"})
		}, 920, 540)
		tt.Frame()
		tt.Frame()
		if !strings.Contains(strings.Join(tt.Texts(), "|"), "Pick something") {
			t.Fatalf("expected fallback EmptyState 'Pick something', got %v", tt.Texts())
		}
	})
}

func TestListMultiStyleVariantsAndAsyncStates(t *testing.T) {
	sp := testDetailSpec("centered")
	thumb := makeTestDataURL(120, 90, color.RGBA{52, 118, 174, 255}, color.RGBA{104, 182, 168, 255})
	sampleSVG := `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`

	richItems := []any{
		map[string]any{
			"id":               "r1",
			"title":            "Release v2.4 Rollout Notes & Migration Guide",
			"subtitle":         "Zero-downtime rolling update across all edge nodes",
			"description":      "Includes updated cache invalidation, pastel card tokens, and async list states for detail surfaces.",
			"icon":             "sparkles",
			"iconColor":        "accent",
			"thumb":            thumb,
			"badge":            "Live",
			"badgeTone":        "success",
			"value":            "99.8%",
			"unit":             "SLA",
			"meta":             "2m ago",
			"footer":           "Cluster us-west-2",
			"preset":           "mint",
			"watermarkIcon":    "sparkles",
			"watermarkRotate":  float64(-10),
			"watermarkOpacity": float64(0.22),
			"author":           "Alice",
			"timestamp":        "2m ago",
			"pinned":           true,
			"unread":           true,
			"tags":             []any{"release", "infra", "edge", "perf", "ignored-fifth"},
			"stats": []any{
				map[string]any{"icon": "message-circle", "value": "42", "label": "replies"},
				map[string]any{"icon": "heart", "value": "128", "tone": "danger"},
			},
			"cells": map[string]any{
				"region": "us-west-2",
				"status": "Live",
				"metric": "99.8%",
			},
		},
		map[string]any{
			"id":              "r2",
			"title":           "Design Tokens Refresh",
			"subtitle":        "Pastel and vivid gradients adapted for dark mode",
			"icon":            "sun",
			"iconPlain":       true,
			"badge":           "Draft",
			"badgeTone":       "warning",
			"value":           "14",
			"meta":            "1h ago",
			"preset":          "blue-vivid",
			"watermarkSvg":    sampleSVG,
			"watermarkRotate": float64(12),
			"author":          "Bob",
			"timestamp":       "1h ago",
			"tags":            []any{"ui", "theme"},
			"stats": []any{
				map[string]any{"icon": "eye", "value": "512"},
			},
			"cells": map[string]any{
				"region": "ap-east-1",
				"status": "Draft",
				"metric": "14 ms",
			},
		},
	}

	variants := []struct {
		name  string
		props map[string]any
	}{
		{
			name: "default",
			props: map[string]any{
				"variant":  "default",
				"bordered": true,
				"selected": "r1",
				"chevron":  true,
				"items":    richItems,
			},
		},
		{
			name: "icon",
			props: map[string]any{
				"variant":  "icon",
				"bordered": true,
				"selected": "r2",
				"items":    richItems,
			},
		},
		{
			name: "colorCard",
			props: map[string]any{
				"variant":  "colorCard",
				"selected": "r1",
				"items":    richItems,
			},
		},
		{
			name: "feed",
			props: map[string]any{
				"variant":  "feed",
				"bordered": true,
				"selected": "r1",
				"items":    richItems,
			},
		},
		{
			name: "table-explicit-columns",
			props: map[string]any{
				"variant":  "table",
				"selected": "r1",
				"columns": []any{
					map[string]any{"key": "title", "label": "Service"},
					map[string]any{"key": "region", "label": "Region", "width": float64(100)},
					map[string]any{"key": "status", "label": "Status", "width": float64(84), "align": "center"},
					map[string]any{"key": "metric", "label": "Metric", "width": float64(84), "align": "right"},
				},
				"items": richItems,
			},
		},
		{
			name: "table-auto-columns",
			props: map[string]any{
				"variant": "table",
				"items":   richItems,
			},
		},
	}

	for _, tc := range variants {
		t.Run("variant-"+tc.name, func(t *testing.T) {
			node := &bar.Node{
				Type:       "List",
				Props:      tc.props,
				OnChangeID: "select-row",
			}
			assertDetailValidAndPreview(t, "list-"+tc.name, sp, node)

			// Verify row click fires OnChangeID with item ID.
			var picked string
			th := ThemeFor(false, false)
			tt := ui.NewTester(func() {
				ui.Current().DisableAnimations()
				RenderNode(node, th, RenderOptions{
					Width:   820,
					Lang:    "en",
					Offline: true,
					OnActionArg: func(id string, arg any) {
						if id == "select-row" {
							picked = fmt.Sprint(arg)
						}
					},
				})
			}, 840, 620)
			tt.Frame()
			tt.Frame()
			if err := tt.Click("Design Tokens Refresh"); err != nil {
				t.Fatalf("[%s] failed to click row: %v (texts=%v)", tc.name, err, tt.Texts())
			}
			tt.Frame()
			if picked != "r2" {
				t.Fatalf("[%s] picked = %q, want r2", tc.name, picked)
			}
		})
	}

	// Test unified async states on List.
	asyncCases := []struct {
		name  string
		props map[string]any
		want  []string
		click string
	}{
		{
			name: "empty-loading-feed-skeleton",
			props: map[string]any{
				"variant":       "feed",
				"loading":       true,
				"skeletonCount": float64(4),
				"items":         []any{},
			},
		},
		{
			name: "empty-loading-colorCard-skeleton",
			props: map[string]any{
				"variant": "colorCard",
				"loading": true,
				"items":   []any{},
			},
		},
		{
			name: "empty-loading-table-skeleton",
			props: map[string]any{
				"variant": "table",
				"loading": true,
				"items":   []any{},
			},
		},
		{
			name: "refreshing-with-items",
			props: map[string]any{
				"variant":    "default",
				"refreshing": true,
				"items":      richItems,
			},
			want: []string{"Refreshing…", "Design Tokens Refresh"},
		},
		{
			name: "stale-error-with-items",
			props: map[string]any{
				"variant": "default",
				"error":   "Rate limit exceeded",
				"items":   richItems,
			},
			want:  []string{"Rate limit exceeded", "Retry", "Design Tokens Refresh"},
			click: "Retry",
		},
		{
			name: "empty-error-state",
			props: map[string]any{
				"variant": "default",
				"error":   "Backend unavailable",
				"items":   []any{},
			},
			want:  []string{"Failed to load", "Backend unavailable", "Retry"},
			click: "Retry",
		},
		{
			name: "hasMore-loadMore-button",
			props: map[string]any{
				"variant":       "feed",
				"hasMore":       true,
				"loadMoreLabel": "Load more posts",
				"items":         richItems,
			},
			want:  []string{"Load more posts"},
			click: "Load more posts",
		},
		{
			name: "loadingMore-footer",
			props: map[string]any{
				"variant":     "default",
				"loadingMore": true,
				"hasMore":     true,
				"items":       richItems,
			},
			want: []string{"Design Tokens Refresh"},
		},
		{
			name: "endText-caption",
			props: map[string]any{
				"variant": "default",
				"hasMore": false,
				"endText": "You reached the end",
				"items":   richItems,
			},
			want: []string{"You reached the end"},
		},
	}

	for _, tc := range asyncCases {
		t.Run("async-"+tc.name, func(t *testing.T) {
			node := &bar.Node{
				Type:         "List",
				Props:        tc.props,
				OnRetryID:    "list-retry",
				OnLoadMoreID: "list-load-more",
			}
			assertDetailValidAndPreview(t, "list-async-"+tc.name, sp, node)

			var retryCount, loadMoreCount int
			th := ThemeFor(true, false)
			tt := ui.NewTester(func() {
				ui.Current().DisableAnimations()
				RenderNode(node, th, RenderOptions{
					Width:   820,
					Lang:    "en",
					Offline: true,
					OnAction: func(id string) {
						switch id {
						case "list-retry":
							retryCount++
						case "list-load-more":
							loadMoreCount++
						}
					},
				})
			}, 840, 720)
			tt.Frame()
			tt.Frame()
			joined := strings.Join(tt.Texts(), "|")
			for _, w := range tc.want {
				if !strings.Contains(joined, w) {
					t.Fatalf("[%s] missing %q in %s", tc.name, w, joined)
				}
			}
			if tc.click != "" {
				if err := tt.Click(tc.click); err != nil {
					t.Fatalf("[%s] failed to click %q: %v", tc.name, tc.click, err)
				}
				tt.Frame()
				if tc.click == "Retry" && retryCount != 1 {
					t.Fatalf("[%s] retryCount = %d, want 1", tc.name, retryCount)
				}
				if tc.click == "Load more posts" && loadMoreCount != 1 {
					t.Fatalf("[%s] loadMoreCount = %d, want 1", tc.name, loadMoreCount)
				}
			}
		})
	}
}

func TestCollectionViewSixViewsAsyncAndInfiniteScroll(t *testing.T) {
	sp := testDetailSpec("full")
	thumb := makeTestDataURL(140, 100, color.RGBA{40, 96, 148, 255}, color.RGBA{92, 168, 152, 255})

	items := make([]any, 0, 12)
	presets := []string{"sky", "mint", "cream", "lavender", "pink", "blue-vivid"}
	for i := 1; i <= 12; i++ {
		items = append(items, map[string]any{
			"id":              fmt.Sprintf("c-%d", i),
			"title":           fmt.Sprintf("Entry %d", i),
			"subtitle":        fmt.Sprintf("Summary for entry %d", i),
			"description":     fmt.Sprintf("Detailed excerpt text for entry %d across multi-view modes.", i),
			"src":             thumb,
			"thumb":           thumb,
			"icon":            "layers",
			"badge":           fmt.Sprintf("V%d", i),
			"value":           fmt.Sprintf("%d", i*100),
			"meta":            fmt.Sprintf("%dm ago", i),
			"preset":          presets[(i-1)%len(presets)],
			"watermarkIcon":   "sparkles",
			"watermarkRotate": float64(-8),
			"author":          fmt.Sprintf("User%d", i),
			"timestamp":       fmt.Sprintf("%dh ago", i),
			"tags":            []any{"go", "ui"},
			"stats": []any{
				map[string]any{"icon": "heart", "value": fmt.Sprintf("%d", i*5)},
			},
			"cells": map[string]any{
				"owner": fmt.Sprintf("Team %d", i),
				"score": fmt.Sprintf("%d", i*10),
			},
		})
	}

	allViews := []any{"list", "cards", "icons", "table", "feed", "grid"}
	columns := []any{
		map[string]any{"key": "title", "label": "Entry"},
		map[string]any{"key": "owner", "label": "Owner", "width": float64(110)},
		map[string]any{"key": "score", "label": "Score", "width": float64(80), "align": "right"},
	}

	// 1. Validate & render preview in Light + Dark for every view mode.
	for _, viewMode := range []string{"list", "cards", "icons", "table", "feed", "grid"} {
		t.Run("preview-"+viewMode, func(t *testing.T) {
			node := &bar.Node{
				Type: "CollectionView",
				Props: map[string]any{
					"key":        "cv-preview-" + viewMode,
					"title":      "Workspace Items",
					"views":      allViews,
					"view":       viewMode,
					"items":      items[:4],
					"columns":    columns,
					"selected":   "c-2",
					"refreshing": viewMode == "feed",
					"hasMore":    true,
				},
				OnChangeID:   "cv-select",
				OnLoadMoreID: "cv-more",
			}
			assertDetailValidAndPreview(t, "collection-"+viewMode, sp, node)
		})
	}

	// 2. Interactive switching across all 6 views preserving selection.
	t.Run("interactive-6-view-switcher", func(t *testing.T) {
		viewSig := ui.NewSignal("")
		selSig := ui.NewSignal("")
		node := &bar.Node{
			Type: "CollectionView",
			Props: map[string]any{
				"key":         "cv-six",
				"title":       "All Six Views",
				"views":       allViews,
				"defaultView": "list",
				"items":       items[:4],
				"columns":     columns,
				"height":      float64(420),
			},
			OnChangeID: "cv-select",
		}
		th := ThemeFor(true, false)
		tt := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			ui.Themed(barUITheme(th)).Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(DetailCanvasBG(true)),
				style.Padding(12),
			).Children(func() {
				RenderNode(node, th, RenderOptions{
					Width:          880,
					Lang:           "en",
					Offline:        true,
					ViewState:      func(string) *ui.Signal[string] { return viewSig },
					SelectionState: func(string) *ui.Signal[string] { return selSig },
				})
			})
		}, 920, 560)
		tt.SetDark(true)
		tt.Frame()
		tt.Frame()

		if viewSig.Peek() != "list" {
			t.Fatalf("initial view = %q, want list", viewSig.Peek())
		}
		if err := tt.Click("Entry 2"); err != nil {
			t.Fatalf("failed to click Entry 2 in list view: %v", err)
		}
		tt.Frame()
		if selSig.Peek() != "c-2" {
			t.Fatalf("selection = %q, want c-2", selSig.Peek())
		}

		steps := []struct {
			label string
			want  string
		}{
			{"Cards", "cards"},
			{"Icons", "icons"},
			{"Table", "table"},
			{"Feed", "feed"},
			{"Grid", "grid"},
			{"List", "list"},
		}
		for _, stp := range steps {
			if err := tt.Click(stp.label); err != nil {
				t.Fatalf("failed to switch to %s: %v (texts=%v)", stp.label, err, tt.Texts())
			}
			tt.Frame()
			tt.Frame()
			if viewSig.Peek() != stp.want {
				t.Fatalf("after clicking %s: view = %q, want %q", stp.label, viewSig.Peek(), stp.want)
			}
			if selSig.Peek() != "c-2" {
				t.Fatalf("selection lost on view %s: got %q, want c-2", stp.want, selSig.Peek())
			}
		}
	})

	// 3. Async states (loading skeleton, error+retry, loadMore) + infinite scroll reachEnd.
	t.Run("async-and-infinite-scroll", func(t *testing.T) {
		var retryClicks, loadMoreClicks int
		errNode := &bar.Node{
			Type: "CollectionView",
			Props: map[string]any{
				"key":       "cv-err",
				"title":     "Broken Feed",
				"views":     []any{"feed", "cards"},
				"items":     []any{},
				"error":     "Failed to fetch feed",
				"hasMore":   false,
				"showCount": true,
			},
			OnRetryID: "cv-retry",
		}
		assertDetailValidAndPreview(t, "collection-error-empty", sp, errNode)

		th := ThemeFor(false, false)
		ttErr := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			RenderNode(errNode, th, RenderOptions{
				Width: 820,
				Lang:  "en",
				OnAction: func(id string) {
					if id == "cv-retry" {
						retryClicks++
					}
				},
			})
		}, 840, 480)
		ttErr.Frame()
		ttErr.Frame()
		if err := ttErr.Click("Retry"); err != nil {
			t.Fatalf("failed to click Retry in CollectionView: %v", err)
		}
		ttErr.Frame()
		if retryClicks != 1 {
			t.Fatalf("retryClicks = %d, want 1", retryClicks)
		}

		// Loading empty state for cards/table/feed skeletons.
		loadNode := &bar.Node{
			Type: "CollectionView",
			Props: map[string]any{
				"key":         "cv-loading",
				"views":       []any{"cards", "table", "feed"},
				"defaultView": "cards",
				"items":       []any{},
				"loading":     true,
			},
		}
		assertDetailValidAndPreview(t, "collection-loading-cards", sp, loadNode)

		// Infinite scroll triggers OnLoadMoreID when scrolled to bottom.
		scrollStates := map[string]*ui.ScrollState{}
		infNode := &bar.Node{
			Type: "CollectionView",
			Props: map[string]any{
				"key":               "cv-inf",
				"title":             "Infinite List",
				"views":             []any{"list", "grid"},
				"defaultView":       "list",
				"items":             items,
				"height":            float64(240),
				"infinite":          true,
				"hasMore":           true,
				"loadingMore":       false,
				"reachEndThreshold": float64(120),
			},
			OnLoadMoreID: "cv-inf-more",
		}
		ttInf := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			RenderNode(infNode, th, RenderOptions{
				Width:   800,
				Lang:    "en",
				Offline: true,
				ScrollState: func(k string) *ui.ScrollState {
					if scrollStates[k] == nil {
						scrollStates[k] = ui.NewScrollState()
					}
					return scrollStates[k]
				},
				OnAction: func(id string) {
					if id == "cv-inf-more" {
						loadMoreClicks++
					}
				},
			})
		}, 820, 360)
		ttInf.Frame()
		ttInf.Frame()
		ss := scrollStates["collection:cv-inf"]
		if ss == nil {
			t.Fatalf("expected ScrollState for collection:cv-inf, got %v", scrollStates)
		}
		if ss.MaxY() <= 0 {
			t.Fatalf("expected scrollable content (MaxY > 0), got %.1f", ss.MaxY())
		}
		ss.ScrollTo(0, ss.MaxY())
		ttInf.Frame()
		ttInf.Frame()
		if loadMoreClicks < 1 {
			t.Fatalf("expected infinite scroll to fire OnLoadMoreID, got %d", loadMoreClicks)
		}
	})
}

func TestCardGridColorCardsAndAsyncStates(t *testing.T) {
	sp := testDetailSpec("centered")
	cardsNode := &bar.Node{
		Type: "CardGrid",
		Props: map[string]any{
			"variant":    "colorCard",
			"columns":    float64(3),
			"selected":   "m2",
			"refreshing": true,
			"hasMore":    true,
			"items": []any{
				map[string]any{
					"id":               "m1",
					"title":            "Feels Like",
					"value":            "23°",
					"subtitle":         "Warm breeze",
					"preset":           "pink",
					"watermarkIcon":    "thermometer",
					"watermarkRotate":  float64(8),
					"watermarkOpacity": float64(0.22),
					"tags":             []any{"comfort"},
				},
				map[string]any{
					"id":            "m2",
					"title":         "Humidity",
					"value":         "56%",
					"badge":         "Ideal",
					"badgeTone":     "success",
					"preset":        "mint",
					"watermarkIcon": "droplets",
				},
				map[string]any{
					"id":            "m3",
					"title":         "Precipitation",
					"value":         "15%",
					"subtitle":      "Clear skies",
					"preset":        "blue-vivid",
					"watermarkIcon": "umbrella",
				},
			},
		},
		OnChangeID:   "card-pick",
		OnLoadMoreID: "card-more",
	}
	assertDetailValidAndPreview(t, "cardgrid-colorCard", sp, cardsNode)

	// Loading & error states on CardGrid.
	assertDetailValidAndPreview(t, "cardgrid-loading", sp, &bar.Node{
		Type: "CardGrid",
		Props: map[string]any{
			"variant": "colorCard",
			"loading": true,
			"columns": float64(2),
			"items":   []any{},
		},
	})
	assertDetailValidAndPreview(t, "cardgrid-error", sp, &bar.Node{
		Type: "CardGrid",
		Props: map[string]any{
			"variant": "colorCard",
			"error":   "Metrics sync failed",
			"items":   []any{},
		},
		OnRetryID: "card-retry",
	})
}

func TestExpandedSkeletonPresetsLightAndDark(t *testing.T) {
	sp := testDetailSpec("centered")
	presets := []string{
		// New presets
		"post",
		"feedCard",
		"thread",
		"detail",
		"split",
		"table",
		"colorCard",
		"cardRail",
		"gallery",
		// Existing presets (regression check)
		"lines",
		"hero",
		"feedRow",
		"article",
		"reply",
		"comment",
		"list",
		"grid",
		"card",
	}

	for _, preset := range presets {
		t.Run(preset, func(t *testing.T) {
			node := &bar.Node{
				Type: "Skeleton",
				Props: map[string]any{
					"variant": preset,
					"animate": false,
				},
			}
			assertDetailValidAndPreview(t, "skeleton-"+preset, sp, node)

			// Also verify narrow phone viewport renders cleanly without overflow or panic.
			th := ThemeFor(true, false)
			tt := ui.NewTester(func() {
				ui.Current().DisableAnimations()
				RenderNode(node, th, RenderOptions{Width: 360, Lang: "en"})
			}, 390, 640)
			tt.SetDark(true)
			tt.Frame()
			tt.Frame()
			if tt.Image() == nil {
				t.Fatalf("skeleton %q failed narrow viewport render", preset)
			}
		})
	}
}
