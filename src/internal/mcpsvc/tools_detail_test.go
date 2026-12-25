package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMCPBarDetailSchemaAndValidateLayouts(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}

	// 1. bar_detail_schema exposes all new layout nodes and layout tokens.
	raw, handled, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"category":      "all",
		"includeTokens": true,
	})
	if err != nil || !handled {
		t.Fatalf("bar_detail_schema failed: handled=%v err=%v", handled, err)
	}
	var schemaResp struct {
		Nodes []struct {
			Type string `json:"type"`
		} `json:"nodes"`
		Tokens map[string]any `json:"tokens"`
	}
	if err := json.Unmarshal([]byte(raw), &schemaResp); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	seen := map[string]bool{}
	for _, n := range schemaResp.Nodes {
		seen[n.Type] = true
	}
	for _, want := range []string{"Gallery", "List", "CollectionView", "CardGrid", "CategoryRail", "CardRail", "KeyValue", "EmptyState", "Skeleton"} {
		if !seen[want] {
			t.Fatalf("bar_detail_schema missing %q", want)
		}
	}
	for _, tok := range []string{"gapTiers", "densityTiers", "breakpoints"} {
		if _, ok := schemaResp.Tokens[tok]; !ok {
			t.Fatalf("bar_detail_schema tokens missing %q", tok)
		}
	}

	// Single nodeType query for CollectionView.
	cvRaw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"nodeType":      "CollectionView",
		"includeTokens": false,
	})
	if err != nil || !strings.Contains(cvRaw, `"onViewChange"`) {
		t.Fatalf("CollectionView schema query unexpected: err=%v raw=%s", err, cvRaw)
	}

	// 2. bar_detail_validate passes valid component using new layout nodes.
	validSrc := `<bar id="mcp-layout-ok" title="MCP Layout OK" surfaces="panel,detail" detail-layout="centered">
  <script><![CDATA[
    let view = "grid";
    let sel = "a";
    const items = [
      { id: "a", title: "Item A", subtitle: "Sub A", src: "data:image/png;base64,iVBORw0KGgo=", badge: "New", trailing: "10" },
      { id: "b", title: "Item B", subtitle: "Sub B", src: "data:image/png;base64,iVBORw0KGgo=", trailing: "20" }
    ];
    export default {
      render() {
        return {
          panel: h("Text", {}, view + ":" + sel),
          detail: h("Column", { fillWidth: true, gap: 16 },
            $ui.collectionView({
              key: "col",
              title: "Gallery & List",
              view: view,
              selected: sel,
              items: items,
              grid: { minColumnWidth: 160, aspectRatio: "4:3", gap: "md" },
              list: { density: "standard", bordered: true },
              onViewChange: v => { view = v; $metrix.invalidate(); },
              onSelect: id => { sel = id; $metrix.invalidate(); }
            }),
            $ui.keyValue([{ label: "Mode", value: view }], { bordered: true })
          )
        };
      }
    };
  ]]></script>
</bar>`

	valRaw, _, err := srv.callBarDetail("bar_detail_validate", map[string]any{
		"source": validSrc,
		"strict": true,
	})
	if err != nil {
		t.Fatalf("bar_detail_validate valid failed: %v", err)
	}
	var valResp struct {
		OK     bool  `json:"ok"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal([]byte(valRaw), &valResp); err != nil {
		t.Fatalf("decode validate response: %v", err)
	}
	if !valResp.OK || len(valResp.Errors) != 0 {
		t.Fatalf("expected valid layout component to pass strict validation, got: %s", valRaw)
	}

	// 3. bar_detail_validate catches invalid props on new layout nodes.
	invalidSrc := `<bar id="mcp-layout-bad" title="MCP Layout Bad" surfaces="panel,detail">
  <script><![CDATA[
    export default {
      render() {
        return {
          panel: h("Text", {}, "bad"),
          detail: h("Column", {},
            h("List", { items: [{ id: "1", title: "A" }], density: "huge" }),
            h("Gallery", { items: ["https://example.com/a.jpg"], aspectRatio: "bogus" }),
            h("CollectionView", { view: "kanban", items: [{ id: "1", title: "A" }] })
          )
        };
      }
    };
  ]]></script>
</bar>`
	badRaw, _, err := srv.callBarDetail("bar_detail_validate", map[string]any{
		"source": invalidSrc,
	})
	if err != nil {
		t.Fatalf("bar_detail_validate invalid call errored: %v", err)
	}
	var badResp struct {
		OK     bool `json:"ok"`
		Errors []struct {
			NodeType string `json:"nodeType"`
			Code     string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(badRaw), &badResp); err != nil {
		t.Fatalf("decode bad validate: %v", err)
	}
	if badResp.OK || len(badResp.Errors) < 3 {
		t.Fatalf("expected >= 3 validation errors, got: %s", badRaw)
	}

	// 4. bar_detail_preview executes viewChange step and renders narrow viewport.
	prevRaw, _, err := srv.callBarDetail("bar_detail_preview", map[string]any{
		"source":    validSrc,
		"theme":     "dark",
		"viewport":  "narrow",
		"offline":   true,
		"outputDir": t.TempDir(),
		"steps": []any{
			map[string]any{"key": "col", "event": "viewChange", "actionArg": "list"},
			map[string]any{"key": "col", "event": "change", "actionArg": "b"},
		},
	})
	if err != nil {
		t.Fatalf("bar_detail_preview with viewChange step failed: %v", err)
	}
	if !strings.Contains(prevRaw, `"darkPath"`) {
		t.Fatalf("expected darkPath in preview output: %s", prevRaw)
	}

	// 5. CategoryRail + CardRail schema query, validation & narrow preview.
	crRaw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"nodeType":      "CategoryRail",
		"includeTokens": false,
	})
	if err != nil || !strings.Contains(crRaw, `"scrollSpy"`) {
		t.Fatalf("CategoryRail schema query unexpected: err=%v raw=%s", err, crRaw)
	}
	railSrc := `<bar id="mcp-rail-ok" title="MCP Rail" surfaces="panel,detail" detail-layout="full">
  <script><![CDATA[
    let active = "a";
    export default {
      render() {
        return {
          panel: h("Text", {}, active),
          detail: $ui.categoryRail({
            key: "mcp-rail",
            activeCategory: active,
            onSelect: id => { active = id; $metrix.invalidate(); },
            categories: [
              { id: "a", label: "Cat A", subtitle: "2026" },
              { id: "b", label: "Cat B", badge: "Hot", group: "More" }
            ],
            sections: [
              { id: "a", title: "Section A", content: $ui.cardRail([{ id: "1", rank: "01", title: "Rank 1" }], { variant: "rank", rows: 1 }) },
              { id: "b", title: "Section B", content: $ui.cardRail([{ id: "2", title: "Overlay 1", overlayTitle: "95%", overlaySubtitle: "Score", tags: ["Top"] }], { variant: "overlay" }) }
            ]
          })
        };
      }
    };
  ]]></script>
</bar>`
	railValRaw, _, err := srv.callBarDetail("bar_detail_validate", map[string]any{
		"source": railSrc,
		"strict": true,
	})
	if err != nil || !strings.Contains(railValRaw, `"ok": true`) {
		t.Fatalf("expected valid CategoryRail to pass strict validation, err=%v raw=%s", err, railValRaw)
	}
	railPrevRaw, _, err := srv.callBarDetail("bar_detail_preview", map[string]any{
		"source":    railSrc,
		"theme":     "light",
		"viewport":  "narrow",
		"offline":   true,
		"outputDir": t.TempDir(),
		"steps": []any{
			map[string]any{"key": "mcp-rail", "event": "change", "actionArg": "b"},
		},
	})
	if err != nil || !strings.Contains(railPrevRaw, `"lightPath"`) {
		t.Fatalf("expected narrow CategoryRail preview to succeed, err=%v raw=%s", err, railPrevRaw)
	}

	// 6. Gallery schema exposes maxItems and captionMode, and validator enforces bounds/enums.
	galRaw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"nodeType":      "Gallery",
		"includeTokens": false,
	})
	if err != nil || !strings.Contains(galRaw, `"maxItems"`) || !strings.Contains(galRaw, `"captionMode"`) {
		t.Fatalf("Gallery schema missing maxItems/captionMode: err=%v raw=%s", err, galRaw)
	}
	galBadSrc := `<bar id="mcp-gal-bad" title="Bad Gallery" surfaces="panel,detail">
  <script><![CDATA[
    export default {
      render() {
        return {
          panel: h("Text", {}, "ok"),
          detail: h("Gallery", { items: ["https://example.com/1.jpg"], maxItems: 200, captionMode: "floating" })
        };
      }
    };
  ]]></script>
</bar>`
	galBadRaw, _, err := srv.callBarDetail("bar_detail_validate", map[string]any{"source": galBadSrc})
	if err != nil || !strings.Contains(galBadRaw, "maxItems") || !strings.Contains(galBadRaw, "captionMode") {
		t.Fatalf("expected Gallery validator to reject bad maxItems/captionMode, err=%v raw=%s", err, galBadRaw)
	}
}

func TestBarDetailMCPMyGoCapabilitiesSync(t *testing.T) {
	srv := Server{}

	// 1. bar_detail_schema exposes all new platform nodes and updated props.
	for _, nt := range []string{"Scrubber", "Transport", "FloatingBar", "Collapsible", "Popover"} {
		raw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
			"nodeType":      nt,
			"includeTokens": false,
		})
		if err != nil || !strings.Contains(raw, `"type": "`+nt+`"`) {
			t.Fatalf("bar_detail_schema missing %s: err=%v raw=%s", nt, err, raw)
		}
	}
	scrollRaw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"nodeType":      "Scroll",
		"includeTokens": false,
	})
	if err != nil || !strings.Contains(scrollRaw, `"scrollEdge"`) {
		t.Fatalf("Scroll schema missing scrollEdge: err=%v raw=%s", err, scrollRaw)
	}
	listRaw, _, err := srv.callBarDetail("bar_detail_schema", map[string]any{
		"nodeType":      "List",
		"includeTokens": false,
	})
	if err != nil || !strings.Contains(listRaw, `"autoScroll"`) {
		t.Fatalf("List schema missing autoScroll: err=%v raw=%s", err, listRaw)
	}

	// 2. app_info tool lists new nodes and helpers.
	capsRaw, err := srv.call("app_info", json.RawMessage("{}"))
	if err != nil {
		t.Fatalf("app_info error: %v", err)
	}
	for _, want := range []string{`"Scrubber"`, `"Transport"`, `"FloatingBar"`, `"Collapsible"`, `"Popover"`, `"$ui.scrubber"`, `"$ui.transport"`, `"$ui.floatingBar"`, `"$ui.collapsible"`, `"$ui.popover"`} {
		if !strings.Contains(capsRaw, want) {
			t.Fatalf("app_info missing %s", want)
		}
	}

	// 3. bar_detail_validate accepts valid composition using all new platform nodes.
	validSrc := `<bar id="mcp-mygo-caps" title="MyGo Caps" surfaces="panel,detail" detail-layout="full">
  <script><![CDATA[
    export default {
      render() {
        return {
          panel: $ui.scrubber({ key: "ps", value: 12, duration: 60 }),
          detail: $ui.floatingBar({ key: "fb", position: "bottom", height: 72, edge: "hard" },
            $ui.collapsible({ key: "sec", title: "Queue", variant: "sidebar" },
              $ui.list({ items: [{ id: "1", title: "Track 1" }], selected: "1", autoScroll: "center" })
            ),
            h("Row", { fillWidth: true, padding: 12, alignItems: "center", justify: "spaceBetween" },
              $ui.transport({ key: "tr", playing: true, repeat: "one" }),
              $ui.popover({ key: "pp", side: "top" },
                h("Button", { key: "btn" }, "More"),
                h("Text", {}, "Details")
              )
            )
          )
        };
      }
    };
  ]]></script>
</bar>`
	valRaw, _, err := srv.callBarDetail("bar_detail_validate", map[string]any{
		"source": validSrc,
		"strict": true,
	})
	if err != nil || !strings.Contains(valRaw, `"ok": true`) {
		t.Fatalf("expected valid MyGo capabilities tree to pass strict validation, err=%v raw=%s", err, valRaw)
	}
}
