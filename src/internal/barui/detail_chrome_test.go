package barui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestChromeNodesValidationAndActionArgs(t *testing.T) {
	t.Run("valid chrome and scroll edge props pass validation", func(t *testing.T) {
		root := &bar.Node{
			Type:  "FloatingBar",
			Props: map[string]any{"key": "fb", "position": "bottom", "height": 72.0, "edge": "hard", "scrollContent": true},
			Children: []*bar.Node{
				{
					Type:  "Scroll",
					Props: map[string]any{"key": "sc", "scrollEdge": "soft", "edgeHeight": 32.0},
					Children: []*bar.Node{
						{
							Type:  "Collapsible",
							Props: map[string]any{"key": "col", "title": "Group", "variant": "sidebar", "defaultOpen": true},
							Children: []*bar.Node{
								{
									Type:  "List",
									Props: map[string]any{"items": []any{map[string]any{"id": "a", "title": "Item A"}}, "selected": "a", "autoScroll": "center"},
								},
							},
						},
						{
							Type:  "Box",
							Props: map[string]any{"material": "glass"},
							Children: []*bar.Node{
								{Type: "Text", Text: "Glass content"},
							},
						},
					},
				},
				{
					Type:  "Row",
					Props: map[string]any{"fillWidth": true, "justify": "spaceBetween"},
					Children: []*bar.Node{
						{Type: "Text", Text: "Bar"},
						{
							Type:  "Popover",
							Props: map[string]any{"key": "pop", "side": "top", "align": "end", "offset": 8.0, "width": 200.0, "maxHeight": 240.0},
							Children: []*bar.Node{
								{Type: "Button", Text: "Open Pop"},
								{Type: "Text", Text: "Pop Body"},
							},
						},
					},
				},
			},
		}
		res := bar.ValidateNodeTree(root, "detail")
		if !res.OK {
			t.Fatalf("expected valid tree, got errors: %+v", res.Errors)
		}
		if res := AuditDetailSnapshot(bar.Snapshot{Detail: root}, bar.Spec{}); !res.HasInteractive {
			t.Fatalf("expected AuditDetailSnapshot HasInteractive=true")
		}
		if res := AuditSnapshot(bar.Snapshot{Panel: root}, bar.Spec{}); !res.HasInteractive {
			t.Fatalf("expected AuditSnapshot HasInteractive=true")
		}
	})

	t.Run("invalid chrome props are rejected", func(t *testing.T) {
		bad := &bar.Node{
			Type: "Column",
			Children: []*bar.Node{
				{Type: "Scroll", Props: map[string]any{"scrollEdge": "fuzzy", "edgeHeight": 200.0}},
				{Type: "Box", Props: map[string]any{"material": "chrome"}},
				{Type: "Collapsible", Props: map[string]any{"title": "X", "variant": "drawer", "open": "yes"}},
				{Type: "Popover", Props: map[string]any{"side": "diag", "align": "middle", "offset": 99.0, "width": 10.0, "maxHeight": 999.0}},
				{Type: "FloatingBar", Props: map[string]any{"position": "left", "edge": "neon", "height": 10.0, "scrollContent": "nope"}},
				{Type: "List", Props: map[string]any{"items": []any{map[string]any{"id": "1", "title": "One"}}, "autoScroll": "bounce"}},
			},
		}
		res := bar.ValidateNodeTree(bad, "detail")
		if res.OK || len(res.Errors) < 12 {
			t.Fatalf("expected >= 12 validation errors, got ok=%v len=%d errs=%+v", res.OK, len(res.Errors), res.Errors)
		}
	})

	t.Run("ValidateArg checks boolean args for Collapsible and Popover", func(t *testing.T) {
		snap := bar.Snapshot{
			Detail: &bar.Node{
				Type: "Column",
				Children: []*bar.Node{
					{Type: "Collapsible", Props: map[string]any{"key": "c1", "title": "Sec"}, OnChangeID: "act-col"},
					{
						Type:       "Popover",
						Props:      map[string]any{"key": "p1"},
						OnChangeID: "act-pop",
						Children: []*bar.Node{
							{Type: "Text", Text: "Trigger"},
							{Type: "Text", Text: "Body"},
						},
					},
				},
			},
		}
		actions := bar.CollectActions(snap)
		if len(actions) != 2 {
			t.Fatalf("expected 2 actions, got %d", len(actions))
		}
		for _, act := range actions {
			if err := act.ValidateArg(true); err != nil {
				t.Fatalf("%s expected bool true valid: %v", act.Type, err)
			}
			if err := act.ValidateArg("open"); err == nil {
				t.Fatalf("%s expected string arg rejected", act.Type)
			}
		}
	})
}

func TestCollapsibleAndPopoverInteractions(t *testing.T) {
	var colEvents []any
	var popEvents []any

	root := &bar.Node{
		Type:  "FloatingBar",
		Props: map[string]any{"key": "fb", "position": "bottom", "height": 56.0, "edge": "hard"},
		Children: []*bar.Node{
			{
				Type:  "Column",
				Props: map[string]any{"padding": 12, "gap": 8, "fillWidth": true},
				Children: []*bar.Node{
					{
						Type:       "Collapsible",
						Props:      map[string]any{"key": "sec", "title": "Saved Lists", "defaultOpen": true, "variant": "sidebar"},
						OnChangeID: "col",
						Children: []*bar.Node{
							{Type: "Text", Text: "Inside Collapsible"},
						},
					},
				},
			},
			{
				Type:  "Row",
				Props: map[string]any{"padding": 8, "fillWidth": true, "justify": "spaceBetween", "alignItems": "center"},
				Children: []*bar.Node{
					{Type: "Text", Text: "Floating Footer"},
					{
						Type:       "Popover",
						Props:      map[string]any{"key": "queue-pop", "side": "top", "width": 180.0},
						OnChangeID: "pop",
						Children: []*bar.Node{
							{Type: "Text", Text: "Open Queue"},
							{Type: "Text", Text: "Queue Content"},
						},
					},
				},
			},
		},
	}

	opts := RenderOptions{
		OnActionArg: func(id string, arg any) {
			switch id {
			case "col":
				colEvents = append(colEvents, arg)
			case "pop":
				popEvents = append(popEvents, arg)
			}
		},
	}
	th := ThemeFor(false, false)
	tt := ui.NewTester(func() {
		RenderNode(root, th, opts)
	}, 480, 320)
	tt.Frame()

	// Collapsible starts open.
	if _, ok := tt.Find("Inside Collapsible"); !ok {
		t.Fatal("expected collapsible body visible when defaultOpen=true")
	}
	if err := tt.Click("Saved Lists"); err != nil {
		t.Fatalf("click collapsible header: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("Inside Collapsible"); ok {
		t.Fatal("expected collapsible body hidden after toggle")
	}
	if len(colEvents) != 1 || colEvents[0] != false {
		t.Fatalf("expected colEvents=[false], got %v", colEvents)
	}

	// Popover starts closed, opens on trigger click, closes on Escape.
	if _, ok := tt.Find("Queue Content"); ok {
		t.Fatal("expected popover content hidden initially")
	}
	if err := tt.Click("Open Queue"); err != nil {
		t.Fatalf("click popover trigger: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("Queue Content"); !ok {
		t.Fatal("expected popover content visible after click")
	}
	if len(popEvents) != 1 || popEvents[0] != true {
		t.Fatalf("expected popEvents=[true], got %v", popEvents)
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.Find("Queue Content"); ok {
		t.Fatal("expected popover content hidden after Escape")
	}
}
