package bar

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDetailLayoutSchemaCatalogIncludesNewNodes(t *testing.T) {
	cat := DetailSchemaCatalog()
	tokens, ok := cat["tokens"].(map[string]any)
	if !ok {
		t.Fatal("missing tokens in DetailSchemaCatalog")
	}
	for _, k := range []string{"spacing", "gapTiers", "densityTiers", "breakpoints", "typography", "radii", "colors"} {
		if _, exists := tokens[k]; !exists {
			t.Fatalf("tokens missing %q", k)
		}
	}

	schemas := DetailNodeSchemas()
	byType := map[string]NodeSchema{}
	for _, s := range schemas {
		byType[s.Type] = s
	}
	for _, typ := range []string{"Gallery", "List", "CollectionView", "CardGrid", "KeyValue", "EmptyState", "Skeleton"} {
		if _, exists := byType[typ]; !exists {
			t.Fatalf("DetailNodeSchemas missing node %q", typ)
		}
		if !IsKnownNodeType(typ) {
			t.Fatalf("IsKnownNodeType(%q) = false", typ)
		}
	}

	// Verify enhanced Gallery props are documented in schema.
	var galProps []string
	for _, p := range byType["Gallery"].Props {
		galProps = append(galProps, p.Name)
	}
	for _, want := range []string{"minColumnWidth", "aspectRatio", "fit", "gap", "lightbox"} {
		if !slices.Contains(galProps, want) {
			t.Fatalf("Gallery schema missing prop %q: %v", want, galProps)
		}
	}
}

func TestDetailLayoutValidationRejectsInvalidParams(t *testing.T) {
	hasErrCode := func(res DetailValidationResult, code string) bool {
		for _, e := range res.Errors {
			if e.Code == code {
				return true
			}
		}
		return false
	}

	t.Run("Gallery invalid params", func(t *testing.T) {
		node := &Node{
			Type: "Gallery",
			Props: map[string]any{
				"items":          []any{"https://example.com/a.jpg"},
				"layout":         "masonry",
				"fit":            "stretch",
				"columns":        int64(9),
				"minColumnWidth": int64(20),
				"aspectRatio":    "bad-ratio",
				"gap":            "huge",
			},
		}
		res := ValidateNodeTree(node, "detail")
		if res.OK {
			t.Fatal("expected Gallery validation errors")
		}
		if !hasErrCode(res, "invalid_prop_enum") || !hasErrCode(res, "invalid_prop_range") {
			t.Fatalf("unexpected errors: %+v", res.Errors)
		}
	})

	t.Run("List invalid density, items, thumbSize", func(t *testing.T) {
		node := &Node{
			Type: "List",
			Props: map[string]any{
				"items": []any{
					map[string]any{"id": "dup", "title": "A"},
					map[string]any{"id": "dup", "title": "B"},
				},
				"density":     "giant",
				"thumbSize":   int64(8),
				"thumbAspect": "0:1",
				"selected":    "missing-id",
			},
		}
		res := ValidateNodeTree(node, "detail")
		if res.OK {
			t.Fatal("expected List validation errors")
		}
		for _, want := range []string{"invalid_list_item", "invalid_prop_enum", "invalid_prop_range"} {
			if !hasErrCode(res, want) {
				t.Fatalf("expected error code %q, got %+v", want, res.Errors)
			}
		}
		if len(res.Warnings) == 0 {
			t.Fatal("expected unknown_selected_id warning")
		}
	})

	t.Run("CollectionView invalid view, source and nested grid/list", func(t *testing.T) {
		node := &Node{
			Type: "CollectionView",
			Props: map[string]any{
				"views":       []any{"grid", "kanban"},
				"view":        "table",
				"defaultView": "masonry",
				"grid": map[string]any{
					"columns":     int64(10),
					"aspectRatio": "zero:one",
					"gap":         "xl",
				},
				"list": map[string]any{
					"density": "ultra",
				},
			},
		}
		res := ValidateNodeTree(node, "detail")
		if res.OK {
			t.Fatal("expected CollectionView validation errors")
		}
		for _, want := range []string{"invalid_prop_enum", "invalid_enum_value", "missing_collection_source", "invalid_prop_range"} {
			if !hasErrCode(res, want) {
				t.Fatalf("expected error code %q, got %+v", want, res.Errors)
			}
		}
	})

	t.Run("CardGrid, KeyValue, EmptyState, Skeleton invalid params", func(t *testing.T) {
		root := &Node{
			Type: "Column",
			Children: []*Node{
				{
					Type: "CardGrid",
					Props: map[string]any{
						"items":          []any{map[string]any{"id": "c1", "title": "Card"}},
						"columns":        int64(8),
						"minColumnWidth": int64(40),
						"gap":            "xl",
						"variant":        "glass",
					},
				},
				{
					Type: "KeyValue",
					Props: map[string]any{
						"layout":  "horizontal",
						"density": "tiny",
						"columns": int64(9),
					},
				},
				{
					Type: "EmptyState",
					Props: map[string]any{
						"actionVariant": "neon",
					},
				},
				{
					Type: "Skeleton",
					Props: map[string]any{
						"variant":     "table",
						"count":       int64(25),
						"columns":     int64(9),
						"aspectRatio": "invalid",
						"gap":         "massive",
					},
				},
			},
		}
		res := ValidateNodeTree(root, "detail")
		if res.OK {
			t.Fatal("expected validation errors across layout nodes")
		}
		if len(res.Errors) < 10 {
			t.Fatalf("expected >= 10 errors, got %d: %+v", len(res.Errors), res.Errors)
		}
	})
}

func TestDetailLayoutRuntimeActionsAndArgValidation(t *testing.T) {
	src := `<bar id="layout-test" title="Layout Test" surfaces="panel,detail" detail-layout="centered">
  <script><![CDATA[
    let view = "grid";
    let selected = "a";
    let refreshed = 0;
    const items = [
      { id: "a", title: "Alpha", subtitle: "First item", src: "data:image/png;base64,iVBORw0KGgo=", badge: "New", trailing: "98" },
      { id: "b", title: "Beta", subtitle: "Second item", src: "data:image/png;base64,iVBORw0KGgo=", trailing: "85" },
      { id: "c", title: "Gamma", subtitle: "Disabled item", disabled: true }
    ];
    export default {
      render() {
        return {
          panel: h("Text", {}, view + ":" + selected),
          detail: h("Column", { fillWidth: true, gap: 16 },
            $ui.collectionView({
              key: "main-col",
              title: "Assets",
              view: view,
              selected: selected,
              items: items,
              grid: { minColumnWidth: 160, aspectRatio: "16:9", gap: "md" },
              list: { density: "comfortable", dividers: true },
              onViewChange: v => { view = v; $metrix.invalidate(); },
              onSelect: id => { selected = id; $metrix.invalidate(); }
            }),
            $ui.cardGrid(items, { key: "cards", columns: 3, gap: "sm", variant: "card" }),
            $ui.keyValue([{ label: "View", value: view }, { label: "Selected", value: selected }], { layout: "grid", columns: 2, bordered: true }),
            $ui.emptyState({ key: "empty-cta", icon: "inbox", title: "No more", actionLabel: "Reload", onAction: () => { refreshed++; $metrix.invalidate(); } }),
            $ui.skeleton({ variant: "grid", count: 3, columns: 3 })
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, warnings, err := CompileCheck(src)
	if err != nil {
		t.Fatalf("CompileCheck failed: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	inst, err := NewInstance(sp, Options{Offline: true, Theme: "dark", Lang: "zh"})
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
	val := ValidateDetailTree(sp, snap)
	if !val.OK {
		t.Fatalf("ValidateDetailTree failed: %+v", val.Errors)
	}

	// Verify CollectTexts captures texts from new layout nodes.
	texts := strings.Join(CollectTexts(snap.Detail), "|")
	for _, want := range []string{"Assets", "Alpha", "Beta", "View", "No more", "Reload"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("CollectTexts missing %q: %s", want, texts)
		}
	}

	// Verify ValidateArg for CollectionView viewChange and item selection.
	actions := CollectActions(snap)
	var viewAct, selAct ActionInfo
	for _, a := range actions {
		if a.Key == "main-col" && a.Event == "viewChange" {
			viewAct = a
		}
		if a.Key == "main-col" && a.Event == "change" {
			selAct = a
		}
	}
	if viewAct.ID == "" || selAct.ID == "" {
		t.Fatalf("expected CollectionView viewChange and change actions, got %+v", actions)
	}
	if err := viewAct.ValidateArg("list"); err != nil {
		t.Fatalf("valid viewChange rejected: %v", err)
	}
	if err := viewAct.ValidateArg("kanban"); err == nil {
		t.Fatal("expected invalid viewChange arg 'kanban' to fail")
	}
	if err := selAct.ValidateArg("b"); err != nil {
		t.Fatalf("valid item selection rejected: %v", err)
	}
	if err := selAct.ValidateArg("c"); err == nil {
		t.Fatal("expected disabled item 'c' selection to fail")
	}

	// Invoke viewChange -> "list" and item select -> "b".
	snap, ok := inst.InvokeActionSyncWithArg(viewAct.ID, "list", 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("viewChange failed: ok=%v err=%s", ok, snap.Error)
	}
	if got := strings.Join(CollectTexts(snap.Panel), ""); got != "list:a" {
		t.Fatalf("panel after viewChange = %q, want list:a", got)
	}
	snap, ok = inst.InvokeActionSyncWithArg(selAct.ID, "b", 3*time.Second)
	if !ok || snap.Error != "" {
		t.Fatalf("select failed: ok=%v err=%s", ok, snap.Error)
	}
	if got := strings.Join(CollectTexts(snap.Panel), ""); got != "list:b" {
		t.Fatalf("panel after select = %q, want list:b", got)
	}
}

func TestAnimeTrendingExampleValidatesCleanly(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "examples", "anime-trending.bar")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read anime-trending.bar: %v", err)
	}
	sp, _, err := CompileCheck(string(raw))
	if err != nil {
		t.Fatalf("CompileCheck anime-trending.bar: %v", err)
	}
	if !sp.DeclaresSurface("detail") {
		t.Fatal("anime-trending.bar should declare detail surface")
	}
	inst, err := NewInstance(sp, Options{Offline: true, Theme: "dark", Lang: "zh"})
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
	val := ValidateDetailTree(sp, snap)
	if !val.OK {
		t.Fatalf("anime-trending.bar detail validation failed: %+v", val.Errors)
	}
}
