package bar

import (
	"slices"
	"testing"
	"time"
)

func TestCardActionCannotMoveToAnotherSurface(t *testing.T) {
	button := func(id string) *Node {
		return &Node{Type: "Button", Props: map[string]any{"key": "run"}, OnClickID: id}
	}
	first := Snapshot{Card: button("act-1")}
	next := Snapshot{Panel: button("act-1"), Card: button("act-2"), UpdatedAt: time.Now()}
	if got := first.currentAction(next, "act-1"); got != "act-2" {
		t.Fatalf("remapped to %q", got)
	}
	next.Card = nil
	if got := first.currentAction(next, "act-1"); got != "" {
		t.Fatalf("retired card action switched to panel: %q", got)
	}
}

func TestSnapshotSeparatesCardPanelAndDetailOutputs(t *testing.T) {
	source := `<bar id="surface-split" title="Surface Split"><script><![CDATA[
const h = (type, props, ...children) => ({ type, props: props || {}, children: children.flat() });
export default {
  render() {
    return {
      tray: { title: "Split" },
      panel: h("Text", { pageKey: "panel-page", onClick: () => {} }, "Panel Output"),
      card: h("Text", { pageKey: "card-page", onClick: () => {} }, "Card Output"),
      detail: h("Text", { pageKey: "detail-page", onClick: () => {} }, "Detail Output")
    };
  }
};
]]></script></bar>`

	_, snap, _, err := CheckRender(source, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Panel == nil || snap.Card == nil || snap.Detail == nil {
		t.Fatalf("missing surface output: %+v", snap)
	}
	if got := CollectTexts(snap.CardNode()); !slices.Contains(got, "Card Output") {
		t.Fatalf("CardNode texts = %v", got)
	}
	if got := CollectTexts(snap.Panel); !slices.Contains(got, "Panel Output") {
		t.Fatalf("PanelNode texts = %v", got)
	}
	if got := CollectTexts(snap.Detail); !slices.Contains(got, "Detail Output") {
		t.Fatalf("DetailNode texts = %v", got)
	}

	scopes := map[string]bool{}
	for _, action := range CollectActions(snap) {
		scopes[action.scope] = true
	}
	for _, want := range []string{"panel:panel-page", "card:card-page", "detail:detail-page"} {
		if !scopes[want] {
			t.Fatalf("action scopes = %v, want %q", scopes, want)
		}
	}
}

func TestSnapshotSurfaceFallbacksUsePanel(t *testing.T) {
	source := `<bar id="surface-fallback"><script><![CDATA[
export default {
  render() {
    return {
      tray: { title: "One" },
      panel: { type: "Text", children: ["Shared Output"] }
    };
  }
};
]]></script></bar>`

	_, snap, _, err := CheckRender(source, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if snap.CardNode() != snap.Panel || snap.Detail != nil {
		t.Fatal("legacy panel should remain the only output")
	}
}
