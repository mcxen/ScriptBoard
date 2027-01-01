package sba

import (
	"slices"
	"testing"
)

func TestModuleRoundTrip(t *testing.T) {
	d := Native("", "component.js")
	d.Params = []Param{{ID: "goal", Type: "number", Default: "8"}}
	if !slices.Equal(d.WindowNames(), []string{"home", "menuBar", "panel", "desktop", "detail"}) {
		t.Fatalf("default windows %v", d.WindowNames())
	}
	m := Module{ID: "test", Name: "组件", Version: "1", Definition: d}
	const body = "\nexport default {render(){return {value:0}}}\r\n"
	src, err := m.Source(body)
	if err != nil {
		t.Fatal(err)
	}
	decoded, raw, err := ParseModule(src)
	if err != nil || raw != body || decoded.Name != m.Name || !slices.Equal(decoded.Definition.Params, d.Params) {
		t.Fatalf("module round trip: %+v, %q, %v", decoded, raw, err)
	}
	for _, src := range []string{body, modulePrefix + "{}", modulePrefix + "{}\n" + body} {
		if _, _, err := ParseModule(src); err == nil {
			t.Error("accepted malformed header")
		}
	}
}

func TestModuleRejectsInvalidBindings(t *testing.T) {
	for _, d := range []Definition{
		Native("sba", "../component.js"),
		{IRVersion: 1, Provider: Provider{Entry: "x.js"}, Windows: map[string]WindowBinding{"card": {}}},
		{IRVersion: 1, Provider: Provider{Entry: "x.js"}, Windows: map[string]WindowBinding{"panel": {View: "missing"}}},
		{IRVersion: 1, Provider: Provider{Entry: "x.js"}, Windows: map[string]WindowBinding{"dock": {}}},
		{IRVersion: 1, Provider: Provider{Entry: "x.js"}, Params: []Param{{ID: "goal", Type: "number", Default: "NaN"}}},
		{IRVersion: 1, Provider: Provider{Entry: "x.js"}, Views: map[string]View{"card": {Type: "metric"}}},
	} {
		if d.Validate() == nil {
			t.Errorf("invalid definition accepted: %+v", d)
		}
	}
}
