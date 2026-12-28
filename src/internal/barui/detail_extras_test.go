package barui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestRenderAvatarPopoverMenuPaginationAndSkeletons(t *testing.T) {
	popSig := ui.NewSignal(true)
	var selectedMenu string
	var pageChanged any
	var loadMoreFired bool
	var modeChanged any

	root := &bar.Node{
		Type: "Column",
		Props: map[string]any{
			"fillWidth": true,
			"padding":   float64(12),
			"gap":       float64(10),
		},
		Children: []*bar.Node{
			{
				Type: "Row",
				Props: map[string]any{
					"fillWidth":  true,
					"justify":    "spaceBetween",
					"alignItems": "center",
				},
				Children: []*bar.Node{
					{Type: "Text", Text: "酷安测试"},
					{
						Type: "Popover",
						Props: map[string]any{
							"key":       "acct",
							"placement": "bottom-end",
						},
						Children: []*bar.Node{
							{Type: "Avatar", Props: map[string]any{"name": "酷友", "size": float64(28), "status": "online"}},
							{
								Type:       "Menu",
								OnChangeID: "menu-select",
								Props: map[string]any{
									"items": []any{
										map[string]any{"type": "header", "title": "酷友", "subtitle": "UID 1001 · WebView 登录"},
										map[string]any{"id": "login", "icon": "log-in", "label": "重新登录酷安"},
										map[string]any{"type": "separator"},
										map[string]any{"id": "logout", "icon": "log-out", "label": "退出登录", "tone": "danger"},
									},
								},
							},
						},
					},
				},
			},
			{Type: "Skeleton", Props: map[string]any{"variant": "feedRow", "count": float64(2)}},
			{Type: "Skeleton", Props: map[string]any{"variant": "article"}},
			{Type: "Skeleton", Props: map[string]any{"variant": "reply", "count": float64(2)}},
			{
				Type:           "Pagination",
				OnChangeID:     "page-change",
				OnLoadMoreID:   "load-more",
				OnViewChangeID: "mode-change",
				Props: map[string]any{
					"mode":        "pagination",
					"page":        float64(2),
					"totalPages":  float64(5),
					"hasMore":     true,
					"loadedCount": float64(40),
				},
			},
			{
				Type:         "Pagination",
				OnLoadMoreID: "load-more",
				Props: map[string]any{
					"mode":        "loadMore",
					"page":        float64(1),
					"hasMore":     true,
					"loadedCount": float64(20),
				},
			},
			{
				Type:         "Pagination",
				OnLoadMoreID: "load-more",
				Props: map[string]any{
					"mode":        "infinite",
					"page":        float64(1),
					"hasMore":     true,
					"loadedCount": float64(20),
				},
			},
		},
	}

	opts := RenderOptions{
		Width: 720,
		Lang:  "zh",
		PopoverState: func(string) *ui.Signal[bool] {
			return popSig
		},
		OnActionArg: func(id string, arg any) {
			switch id {
			case "menu-select":
				selectedMenu, _ = arg.(string)
			case "page-change":
				pageChanged = arg
			case "load-more":
				loadMoreFired = true
			case "mode-change":
				modeChanged = arg
			}
		},
	}

	tt := ui.NewTester(func() {
		RenderNode(root, ThemeFor(false, false), opts)
	}, 720, 760)
	tt.Frame()
	tt.Frame()

	// Click a menu item inside the open Popover and verify onSelect + auto-close.
	if err := tt.Click("重新登录酷安"); err != nil {
		t.Fatalf("Click menu item: %v (texts=%v)", err, tt.Texts())
	}
	tt.Frame()
	if selectedMenu != "login" {
		t.Fatalf("selectedMenu = %q, want login", selectedMenu)
	}
	if popSig.Peek() {
		t.Fatalf("expected popover to auto-close after menu selection")
	}

	// Click pagination Next and Load More.
	if err := tt.Click("下一页 ›"); err != nil {
		t.Fatalf("Click Next: %v", err)
	}
	tt.Frame()
	if pageChanged != 3 {
		t.Fatalf("pageChanged = %#v, want 3", pageChanged)
	}
	if err := tt.Click("加载更多（已载 20 条）"); err != nil {
		t.Fatalf("Click LoadMore: %v", err)
	}
	tt.Frame()
	if !loadMoreFired {
		t.Fatalf("expected loadMoreFired = true")
	}

	// Audit snapshot should have zero warnings.
	audit := AuditDetailSnapshot(bar.Snapshot{Detail: root}, bar.Spec{ID: "test"})
	if !audit.OK {
		t.Fatalf("AuditDetailSnapshot warnings: %v", audit.Warnings)
	}
	if !audit.HasInteractive || !audit.HasVisualization {
		t.Fatalf("expected HasInteractive & HasVisualization true, got %+v", audit)
	}

	// Render again under ReduceMotion to ensure Skeleton respects it without panic.
	tt.SetReduceMotion(true)
	tt.Frame()

	_ = modeChanged
}

func TestSplitCollapsibleAndDetailTitle(t *testing.T) {
	splitNode := &bar.Node{
		Type:     "Split",
		OnBackID: "back",
		Props: map[string]any{
			"key":              "cool-split",
			"sidebarWidth":     float64(320),
			"collapseWidth":    float64(680),
			"collapsible":      true,
			"sidebarCollapsed": true,
			"activeDetail":     true,
			"detailTitle":      "小米 15 Ultra 深度体验",
			"backLabel":        "列表",
		},
		Children: []*bar.Node{
			{Type: "Text", Text: "SIDEBAR_MARKER"},
			{Type: "Text", Text: "DETAIL_MARKER"},
		},
	}

	// Wide with sidebarCollapsed=true renders detail pane cleanly without sidebar.
	ttWide := ui.NewTester(func() {
		RenderNode(splitNode, ThemeFor(true, false), RenderOptions{Width: 1000, Lang: "zh"})
	}, 1000, 640)
	ttWide.Frame()
	ttWide.Frame()
	wideTexts := ttWide.Texts()
	foundDetail, foundSide := false, false
	for _, s := range wideTexts {
		if s == "DETAIL_MARKER" {
			foundDetail = true
		}
		if s == "SIDEBAR_MARKER" {
			foundSide = true
		}
	}
	if !foundDetail || foundSide {
		t.Fatalf("wide collapsed texts = %v, want DETAIL_MARKER only", wideTexts)
	}

	// Narrow (<680) renders back bar with detailTitle.
	ttNarrow := ui.NewTester(func() {
		RenderNode(splitNode, ThemeFor(false, false), RenderOptions{Width: 390, Lang: "zh"})
	}, 390, 700)
	ttNarrow.Frame()
	ttNarrow.Frame()
	foundTitle := false
	for _, s := range ttNarrow.Texts() {
		if s == "小米 15 Ultra 深度体验" {
			foundTitle = true
		}
	}
	if !foundTitle {
		t.Fatalf("narrow texts = %v, expected detailTitle", ttNarrow.Texts())
	}
}

func TestScrollBounceAndStickyThreshold(t *testing.T) {
	ss := ui.NewScrollState()
	var stickyEvents []bool
	var reachEndCount int

	scrollNode := &bar.Node{
		Type:             "Scroll",
		OnReachEndID:     "reach-end",
		OnStickyChangeID: "sticky",
		Props: map[string]any{
			"key":               "art-scroll",
			"fillWidth":         true,
			"fillHeight":        true,
			"bounce":            true,
			"reachEndThreshold": float64(100),
			"stickyThreshold":   float64(80),
		},
		Children: []*bar.Node{
			{
				Type:  "Box",
				Props: map[string]any{"fillWidth": true, "height": float64(1600)},
			},
		},
	}

	opts := RenderOptions{
		Width: 600,
		ScrollState: func(string) *ui.ScrollState {
			return ss
		},
		OnActionArg: func(id string, arg any) {
			if id == "sticky" {
				if b, ok := arg.(bool); ok {
					stickyEvents = append(stickyEvents, b)
				}
			} else if id == "reach-end" {
				reachEndCount++
			}
		},
	}

	tt := ui.NewTester(func() {
		RenderNode(scrollNode, ThemeFor(false, false), opts)
	}, 600, 400)
	tt.Frame()
	tt.Frame()

	// Scroll past stickyThreshold and near bottom.
	ss.ScrollTo(0, 1180)
	tt.Frame()
	tt.Frame()
	if len(stickyEvents) == 0 || !stickyEvents[len(stickyEvents)-1] {
		t.Fatalf("expected sticky event true after scrolling past 80, got %v", stickyEvents)
	}
	if reachEndCount == 0 {
		t.Fatalf("expected onReachEnd to fire near bottom (y=%.1f maxY=%.1f)", ss.Y(), ss.MaxY())
	}

	// Scroll back to top -> sticky flips back to false.
	ss.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if stickyEvents[len(stickyEvents)-1] {
		t.Fatalf("expected sticky event false after scrolling back to top, got %v", stickyEvents)
	}
}
