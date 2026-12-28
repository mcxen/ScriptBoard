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
	for _, typ := range []string{"Gallery", "List", "CollectionView", "CardGrid", "CategoryRail", "CardRail", "KeyValue", "EmptyState", "Skeleton"} {
		if _, exists := byType[typ]; !exists {
			t.Fatalf("DetailNodeSchemas missing node %q", typ)
		}
		if !IsKnownNodeType(typ) {
			t.Fatalf("IsKnownNodeType(%q) = false", typ)
		}
	}
	bp, _ := tokens["breakpoints"].(map[string]float32)
	for _, wantBP := range []string{"railWidth", "railCollapse", "cardRailPeek"} {
		if _, ok := bp[wantBP]; !ok {
			t.Fatalf("breakpoints token missing %q: %+v", wantBP, bp)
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

	t.Run("CategoryRail and CardRail invalid params", func(t *testing.T) {
		root := &Node{
			Type: "CategoryRail",
			Props: map[string]any{
				"categories": []any{
					map[string]any{"id": "a", "label": "A"},
					map[string]any{"id": "a", "label": "Dup"},
					map[string]any{"id": "off", "label": "Off", "disabled": true},
				},
				"sections": []any{
					map[string]any{"id": "a", "title": "Sec A"},
					map[string]any{"id": "ghost", "title": "Ghost"},
				},
				"activeCategory":         "nonexistent",
				"defaultCategory":        "off",
				"layout":                 "masonry",
				"railWidth":              int64(40),
				"collapseWidth":          int64(200),
				"sectionGap":             "giant",
				"scrollSpy":              "yes",
				"defaultCollapsedGroups": "not-an-array",
			},
			Children: []*Node{
				{
					Type: "CardRail",
					Props: map[string]any{
						"variant":     "carousel",
						"cardWidth":   int64(40),
						"peek":        int64(200),
						"gap":         "xl",
						"aspectRatio": "bad",
						"rows":        int64(9),
						"radius":      int64(80),
						"selected":    "missing-card",
						"items": []any{
							map[string]any{"id": "x", "title": "X"},
							map[string]any{"id": "x", "title": "Dup X"},
						},
					},
				},
			},
		}
		res := ValidateNodeTree(root, "detail")
		if res.OK {
			t.Fatal("expected CategoryRail + CardRail validation errors")
		}
		for _, want := range []string{"invalid_rail_category", "invalid_enum_value", "invalid_prop_enum", "invalid_prop_range", "invalid_prop_type", "invalid_card_item"} {
			if !hasErrCode(res, want) {
				t.Fatalf("expected error code %q, got %+v", want, res.Errors)
			}
		}
		if len(res.Warnings) < 3 {
			t.Fatalf("expected warnings for disabled defaultCategory, unmatched section, and unknown CardRail selected id, got %+v", res.Warnings)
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

func TestCategoryRailAndCardRailRuntimeAndRailDemoExample(t *testing.T) {
	src := `<bar id="rail-rt" title="Rail RT" surfaces="panel,detail" detail-layout="full">
  <script><![CDATA[
    let active = "food";
    let picked = "";
    export default {
      render() {
        return {
          panel: h("Text", {}, active + ":" + picked),
          detail: $ui.categoryRail({
            key: "main-rail",
            activeCategory: active,
            onSelect: id => { active = id; $metrix.invalidate(); },
            categories: [
              { id: "food", label: "Food" },
              { id: "drink", label: "Drink" },
              { id: "locked", label: "Locked", disabled: true }
            ],
            sections: [
              {
                id: "food",
                title: "Food",
                content: $ui.cardRail([
                  { id: "f1", rank: "01", title: "Noodles" },
                  { id: "f2", rank: "02", title: "Disabled Dish", disabled: true }
                ], { key: "food-cards", variant: "rank", onSelect: id => { picked = id; $metrix.invalidate(); } })
              },
              {
                id: "drink",
                title: "Drink",
                content: $ui.cardRail([{ id: "d1", title: "Tea", overlayTitle: "95%", overlaySubtitle: "Repeat", tags: ["Hot"] }], { key: "drink-cards", variant: "overlay" })
              }
            ]
          })
        };
      }
    };
  ]]></script>
</bar>`

	sp, _, err := CompileCheck(src)
	if err != nil {
		t.Fatalf("CompileCheck: %v", err)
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
	if val := ValidateDetailTree(sp, snap); !val.OK {
		t.Fatalf("ValidateDetailTree errors: %+v", val.Errors)
	}

	var railAct, cardAct ActionInfo
	for _, a := range CollectActions(snap) {
		if a.Key == "main-rail" && a.Event == "change" {
			railAct = a
		}
		if a.Key == "food-cards" && a.Event == "change" {
			cardAct = a
		}
	}
	if railAct.ID == "" || cardAct.ID == "" {
		t.Fatalf("expected CategoryRail and CardRail actions, got %+v", CollectActions(snap))
	}
	if err := railAct.ValidateArg("drink"); err != nil {
		t.Fatalf("valid category rejected: %v", err)
	}
	if err := railAct.ValidateArg("locked"); err == nil {
		t.Fatal("expected disabled category to be rejected")
	}
	if err := railAct.ValidateArg("unknown"); err == nil {
		t.Fatal("expected unknown category to be rejected")
	}
	if err := cardAct.ValidateArg("f1"); err != nil {
		t.Fatalf("valid card rejected: %v", err)
	}
	if err := cardAct.ValidateArg("f2"); err == nil {
		t.Fatal("expected disabled card to be rejected")
	}

	snap, ok := inst.InvokeActionSyncWithArg(railAct.ID, "drink", 3*time.Second)
	if !ok || strings.Join(CollectTexts(snap.Panel), "") != "drink:" {
		t.Fatalf("after rail select: ok=%v panel=%q", ok, strings.Join(CollectTexts(snap.Panel), ""))
	}

	// Verify docs/examples/rail-demo.bar compiles and validates cleanly.
	demoRaw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "rail-demo.bar"))
	if err != nil {
		t.Fatalf("read rail-demo.bar: %v", err)
	}
	demoSp, _, err := CompileCheck(string(demoRaw))
	if err != nil {
		t.Fatalf("CompileCheck rail-demo.bar: %v", err)
	}
	demoInst, err := NewInstance(demoSp, Options{Offline: true, Theme: "dark", Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	defer demoInst.Close()
	if !demoInst.WaitIdle(3 * time.Second) {
		t.Fatal("rail-demo WaitIdle timed out")
	}
	demoSnap := demoInst.Snapshot()
	if demoSnap.Error != "" {
		t.Fatalf("rail-demo runtime error: %s", demoSnap.Error)
	}
	if val := ValidateDetailTree(demoSp, demoSnap); !val.OK {
		t.Fatalf("rail-demo ValidateDetailTree failed: %+v", val.Errors)
	}
}

func TestSplitSkeletonGeometrySchema(t *testing.T) {
	for _, tc := range []struct {
		side, collapse float64
		valid          bool
	}{
		{180, 360, true}, {376, 700, true}, {520, 1200, true}, {179, 700, false}, {521, 700, false}, {376, 359, false}, {376, 1201, false},
	} {
		node := &Node{Type: "Skeleton", Props: map[string]any{"variant": "split", "sidebarWidth": tc.side, "collapseWidth": tc.collapse}}
		if result := ValidateNodeTree(node, "detail"); result.OK != tc.valid {
			t.Errorf("sidebar=%v, collapse=%v: got %+v, valid=%v", tc.side, tc.collapse, result, tc.valid)
		}
	}
}
