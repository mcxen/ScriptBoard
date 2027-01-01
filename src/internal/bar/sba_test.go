package bar

import (
	"testing"

	"scriptboard/src/internal/sba"
)

func checkModule(t *testing.T, def sba.Definition, body string) (Spec, Snapshot) {
	t.Helper()
	src, err := (sba.Module{ID: "metrics", Name: "Metrics", Version: "1", Definition: def}).Source(body)
	if err != nil {
		t.Fatal(err)
	}
	sp, snap, _, err := CheckRender(src, "en")
	if err != nil {
		t.Fatal(err)
	}
	return sp, snap
}

func TestSBASharedSummary(t *testing.T) {
	_, s := checkModule(t, sba.Native("", "component.js"), `let calls=0; export default {render(){return {value:calls++,sub:"steps",lines:["first","second"]}}}`)
	n := s.Card
	if n == nil || n.Type != "Summary" || n.Props["title"] != "Metrics" || n.Props["big"] != "0" || n.Props["sub"] != "steps" || len(n.Children) != 2 || n.Children[1].Text != "second" {
		t.Fatalf("summary %+v", n)
	}
	if n != s.Panel || n != s.Detail || n != s.Desktop || s.Tray == nil || s.Tray.Title != "0" || s.WindowNode("dock") != nil {
		t.Fatal("expected a shared projection, without dock fallback")
	}
}

func TestSBAExplicitWindows(t *testing.T) {
	d := sba.Native("sba", "component.js")
	d.Windows = map[string]sba.WindowBinding{"panel": {}, "detail": {}}
	sp, s := checkModule(t, d, `export default {render(){return {card:h("Text",{},"hidden"),panel:h("Button",{onClick:()=>{}},"Press")}}}`)
	if s.Panel == nil || s.Detail != s.Panel || s.WindowNode("overlay") != s.Panel || s.Tray != nil {
		t.Fatal("expected same panel and actions in detail")
	}
	if s.CardNode() != nil || s.WindowNode("desktop") != nil || s.WindowNode("home") != nil || s.SurfacesSummary(sp).Card.Fallback != "" {
		t.Fatal("undeclared surfaces must stay off")
	}
	d.Windows = map[string]sba.WindowBinding{"menuBar": {}}
	_, s = checkModule(t, d, `export default {render(){return {big:42}}}`)
	if s.Tray == nil || s.Tray.Title != "42" || s.Panel != nil {
		t.Fatal("menu only")
	}
}

func TestSBAUnifiedViewPrecedence(t *testing.T) {
	def := sba.Native("sba", "component.js")
	t.Run("authored card beats text summary", func(t *testing.T) {
		sp, s := checkModule(t, def, `let calls=0; export default {render(){return {value: ++calls, card:h("Button",{onClick:()=>{}},"Card "+calls)}}}`)
		for _, w := range []string{"panel", "detail", "desktop"} {
			if got := s.WindowNode(w); got == nil || got != s.Card || got.Text != "Card 1" || got.OnClickID == "" {
				t.Fatalf("%s: %+v", w, got)
			}
		}
		if !s.WantsPanelDetailLink() || s.Tray.Title != "1" || s.HasCustomDetail() || s.SurfacesSummary(sp).Detail.Fallback != "card" {
			t.Fatal("wrong projection metadata")
		}
	})
	t.Run("panel adaptation does not replace the wide card", func(t *testing.T) {
		_, s := checkModule(t, def, `export default {render(){return {card:h("Text",{},"Card"), panel:h("Text",{},"Panel")}}}`)
		if s.WantsPanelDetailLink() || s.Detail != s.Card || s.Detail == s.Panel || s.SBADetailFallback() != "card" {
			t.Fatal("detail should widen the card, not the panel")
		}
	})
	t.Run("explicit detail wins", func(t *testing.T) {
		_, s := checkModule(t, def, `export default {render(){return {big:1,card:h("Text",{},"Card"),detail:h("Text",{},"Forecast")}}}`)
		if s.Detail.Text != "Forecast" || !s.HasCustomDetail() || s.SBADetailFallback() != "" || s.Panel != s.Card {
			t.Fatal("lost explicit detail or inherited panel")
		}
	})
	t.Run("no entry to a missing detail window", func(t *testing.T) {
		limited := def
		limited.Windows = map[string]sba.WindowBinding{"home": {}, "panel": {}}
		_, s := checkModule(t, limited, `export default {render(){return {big:0}}}`)
		if s.WantsPanelDetailLink() || s.Detail != nil {
			t.Fatal("hidden detail offered through panel")
		}
	})
	t.Run("declared surfaces only", func(t *testing.T) {
		limited := def
		limited.Windows = map[string]sba.WindowBinding{"panel": {}, "detail": {}}
		_, s := checkModule(t, limited, `export default {render(){return {card:h("Text",{},"Omitted"),panel:h("Text",{},"Panel")}}}`)
		if s.CardNode() != nil || s.WindowNode("desktop") != nil || s.Detail != s.Panel || s.SBADetailFallback() != "panel" {
			t.Fatal("excluded card leaked into output")
		}
	})
}
