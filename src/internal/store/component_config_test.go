package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLegacySurfacesMigrateOnceWithoutLosingChoices(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	const fixture = `{"scripts":[{"id":"a","source":"source bytes","home":true},{"id":"b","kind":"bar"},{"id":"table","kind":"table","table":{"columns":["n"],"rows":[["0"]]}}],"settings":{"lang":"ja","menuBar":["a"],"barPlacements":{"a":{"enabled":false,"menuBar":false,"leftSidebar":true,"bottomBar":true,"shortcut":true,"shortcutKey":"F3"},"b":{"enabled":false,"menuBar":false,"display":"external","menuBarMode":"open"}},"desktopWidgets":{"a":{"enabled":true,"width":390,"x":12,"hasXY":true,"locked":true}},"scriptVars":{"a":{"n":"0"},"b":{"units":"kg"}},"cardSizes":{"a":0},"cardBoxes":{"a":{"span":3,"height":140}},"cardOrder":["table","a"],"cardStyles":{"a":"line"},"legendHidden":{"a":true},"homeViews":[{"id":"custom","name":"Keep","scripts":["b","a"],"order":["a","b"],"sizeBoxes":{"small":{"a":{"span":2,"height":90}}}}]}}`
	if err := os.WriteFile(path, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := st.Settings()
	c := s.Config(Script{ID: "a"})
	if s.Lang != "ja" || s.WeightUnit != "kg" || !c.Enabled || !c.Home.Visible || !c.MenuBar.Visible || c.Params["n"] != "0" || c.Dock.Slot != "left" || !c.Dock.hasSlot("bottom") || !c.Dock.Shortcut || c.Dock.ShortcutKey != "F3" || c.Desktop == nil || !c.Desktop.Visible || !c.Desktop.Locked || c.Desktop.X != 12 || c.Home.Size == nil || *c.Home.Size != 0 || c.Home.Box.Span != 3 || !c.Home.LegendHidden || c.Home.Style != "line" {
		t.Fatalf("migration a: %+v", c)
	}
	b := s.Components["b"]
	if b.Enabled || b.MenuBar.Visible || b.MenuBar.Mode != "open" || b.MenuBar.Display != "external" {
		t.Fatal(b)
	}
	v := s.ViewLayout(s.HomeViews[0])
	if !reflect.DeepEqual(v.Scripts, []string{"b", "a"}) || !reflect.DeepEqual(v.Order, []string{"a", "b"}) || v.SizeBoxes["small"]["a"].Span != 2 || !reflect.DeepEqual(s.HomeOrder(), []string{"table", "a"}) {
		t.Fatal(v)
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Scripts  []map[string]json.RawMessage
		Settings map[string]json.RawMessage
	}
	if err := json.Unmarshal(buf, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw.Scripts[0]["home"]; ok {
		t.Fatal("legacy home serialized")
	}
	for _, k := range []string{"menuBar", "barPlacements", "scriptVars", "desktopWidgets", "cardSizes", "cardBoxes", "cardOrder", "cardStyles", "legendHidden"} {
		if _, ok := raw.Settings[k]; ok {
			t.Fatal("legacy field serialized", k)
		}
	}
	if err = st.Reload(); err != nil {
		t.Fatal(err)
	}
	now, _ := os.ReadFile(path)
	if string(buf) != string(now) {
		t.Fatal("migration is not idempotent")
	}
	sc, _ := st.Script("a")
	if sc.Source != "source bytes" || !sc.Home {
		t.Fatal(sc)
	}
	sc.Home = false
	sc.Name = "new"
	if err := st.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if !st.Settings().Components["a"].Home.Visible {
		t.Fatal("stale source saved over live config")
	}
	if err := st.DeleteScript("a"); err != nil {
		t.Fatal(err)
	}
	s = st.Settings()
	if _, ok := s.Components["a"]; ok || len(s.ViewLayout(s.HomeViews[0]).Scripts) != 1 {
		t.Fatal("residual per-view placement")
	}
}
func TestCanonicalConfigWinsMixedJSONAndSnapshotIsolation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(`{"scripts":[{"id":"a","home":true}],"settings":{"menuBar":["a"],"scriptVars":{"a":{"n":"stale"}},"components":{"a":{"enabled":false,"home":{"visible":false},"menuBar":{"visible":false}}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	st, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	sc, _ := st.Script("a")
	s := st.Settings()
	if c := s.Config(sc); sc.Home || c.Enabled || c.MenuBar.Visible || len(c.Params) != 0 {
		t.Fatal("stale legacy override", c)
	}
	prev := s
	s.SetParam(sc, "x", "1")
	if prev.ParamsFor("a") != nil {
		t.Fatal("snapshot mutated before commit")
	}
	if e = st.SetSettings(s); e != nil {
		t.Fatal(e)
	}
	stale := st.Settings()
	if e = st.SaveScript(Script{ID: "new", Home: true}); e != nil {
		t.Fatal(e)
	}
	stale.UpdateComponent(sc, func(c *ComponentConfig) { c.Enabled = true })
	if e = st.SetSettings(stale); e != nil {
		t.Fatal(e)
	}
	if !st.Settings().Components["new"].Home.Visible {
		t.Fatal("unrelated concurrent install lost")
	}
}
