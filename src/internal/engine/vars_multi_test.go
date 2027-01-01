package engine

import "testing"

func TestResolveVarsMultiAndBoolean(t *testing.T) {
	vars := []Var{
		{Key: "showOffline", Type: "boolean", Default: "false"},
		{Key: "visibleDids", Type: "multi", Default: "", Options: []VarOption{{Value: "1", Label: "A"}, {Value: "2", Label: "B"}, {Value: "3", Label: "C"}}},
	}
	r := ResolveVars(vars, nil)
	if r["showOffline"] != "false" || r["visibleDids"] != "" {
		t.Fatalf("defaults unexpected: %#v", r)
	}
	r = ResolveVars(vars, map[string]string{"showOffline": "True", "visibleDids": "3,1,3,  ,unknown,2"})
	// Preserve option order or input order without duplicates; unknown tokens without spaces allowed for free-form multi
	if r["showOffline"] != "true" || r["visibleDids"] != "3,1,unknown,2" {
		t.Fatalf("multi result unexpected: %#v", r)
	}
	// Combinations() must not explode on multi vars
	combos := Combinations(vars)
	if len(combos) != 1 {
		t.Fatalf("multi var should not expand Combinations, got %d", len(combos))
	}
}

func TestDynamicSelectionBeforeOptionsLoad(t *testing.T) {
	fields := []Var{{
		Key: "device", Default: "auto", Options: []VarOption{{Value: "auto"}},
		OptionsFrom: &OptionsFromSpec{Source: "devices"},
	}}
	if value := ResolveVars(fields, map[string]string{"device": "42"})["device"]; value != "42" {
		t.Fatalf("lost saved choice before the first fetch: %q", value)
	}
}
