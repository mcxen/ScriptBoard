package mcpsvc

import (
	"bytes"
	"os"
	"testing"

	"scriptboard/src/internal/store"
)

const lifecycleBar = `<bar id="test-board" title="Board">
<inputs><input name="count" type="number" default="2"/></inputs>
<script><![CDATA[export default {render(){return {tray:{title:"Ready"}}}}]]></script></bar>`

func TestComponentSaveIsAtomic(t *testing.T) {
	server := Server{DataDir: t.TempDir()}
	st, err := store.Open(server.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, script := range []store.Script{
		{ID: "existing", Name: "JS", Home: true, Source: barScript},
		{ID: "protected", Kind: store.KindBar, Origin: store.OriginBuiltin, Source: lifecycleBar},
		{ID: "test-board", Name: "Personal", Home: true, Kind: store.KindBar, Origin: store.OriginUser, Source: lifecycleBar},
	} {
		if err := st.SaveScript(script); err != nil {
			t.Fatal(err)
		}
	}
	before, err := os.ReadFile(st.Path())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []map[string]any{
		{"id": "existing"}, {"id": "protected"}, {"id": "existing", "mode": "bad"},
		{"home": false, "mode": "bad"}, {"id": "new", "display": "bad"},
		{"id": "new", "desktopWidget": map[string]any{"material": "bad"}},
		{"id": "new", "desktopWidget": map[string]any{"enabled": "true"}},
		{"id": "new", "inputs": map[string]any{"undeclared": 1}},
		{"home": false, "inputs": map[string]any{"count": "bad"}},
		{"id": "new", "enabled": "false"},
	} {
		args["source"] = lifecycleBar
		if out, failed := callMCPTool(t, server, "bar_save", args); !failed {
			t.Fatalf("accepted %v: %s", args, out)
		}
		after, err := os.ReadFile(st.Path())
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("invalid save changed data for %v: %v", args, err)
		}
	}
	for _, id := range []string{"absent", "plugin:missing"} {
		if _, failed := callMCPTool(t, server, "tray_set", map[string]any{"id": id, "enabled": true}); !failed {
			t.Fatalf("pinned missing %s", id)
		}
	}
	if _, failed := callMCPTool(t, server, "table_save", map[string]any{"id": "existing", "name": "Table", "columns": []string{"X"}}); !failed {
		t.Fatal("table overwrote script")
	}
}

func TestComponentUpdatePlacementAndDelete(t *testing.T) {
	dir := t.TempDir()
	server := Server{DataDir: dir}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	const id = "test-board"
	call := func(tool string, args map[string]any) {
		t.Helper()
		args["id"] = id
		if out, failed := callMCPTool(t, server, tool, args); failed {
			t.Fatalf("%s: %s", tool, out)
		}
		if err := st.Reload(); err != nil {
			t.Fatal(err)
		}
	}
	call("bar_save", map[string]any{"source": lifecycleBar, "home": true, "leftSidebar": true, "desktopWidget": true, "inputs": map[string]any{"count": 8}})
	sc, _ := st.Script(id)
	sc.Name = "Personal"
	settings := st.Settings()
	settings.SetViewLayout(store.HomeView{ID: "custom", Scripts: []string{id, "keep"}, Order: []string{id},
		SizeBoxes: map[string]map[string]store.CardBox{"small": {id: {Span: 6}}}})
	settings.Grants = map[string][]string{id: {"notifications"}}
	settings.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Style = "table" })
	if err := st.SaveComponent(sc, &settings); err != nil {
		t.Fatal(err)
	}
	call("bar_save", map[string]any{"source": lifecycleBar, "enabled": false})
	sc, _ = st.Script(id)
	if !sc.Home || sc.Name != "Personal" || st.Settings().ParamsFor(id)["count"] != "8" {
		t.Fatalf("lost user settings: %+v", sc)
	}
	before := st.Settings().Placement(id, true)
	call("tray_set", map[string]any{"enabled": false})
	if after := st.Settings().Placement(id, true); after != before || after.MenuBar || !after.LeftSidebar || !after.Enabled {
		t.Fatalf("different meanings for enabled=false: %+v %+v", before, after)
	}
	call("tray_set", map[string]any{"paused": true})
	if st.Settings().Placement(id, true).Enabled {
		t.Fatal("pause ignored")
	}
	call("bar_delete", map[string]any{})
	settings = st.Settings()
	view := settings.ViewLayout(settings.HomeViews[0])
	if len(view.Scripts) != 1 || view.Scripts[0] != "keep" || len(view.Order)+len(view.SizeBoxes["small"])+
		len(settings.Grants) != 0 || settings.Components[id].Desktop != nil || settings.ParamsFor(id) != nil || settings.Components[id].Home.Style != "" {
		t.Fatal("component references survived deletion")
	}
}
