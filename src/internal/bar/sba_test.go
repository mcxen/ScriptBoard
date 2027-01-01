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
