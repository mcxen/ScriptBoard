package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/sba"
)

func TestSBADataCenterInstalledAdapters(t *testing.T) {
	a := newTestApp(t)
	svc := fabric.NewService(fabric.Options{DataDir: a.dataDir, Store: a.store, Cache: a.cache, Now: a.now})
	catalog := func() map[string]fabric.ComponentSummary {
		comps := map[string]fabric.ComponentSummary{}
		for _, c := range svc.Catalog(nil).Components {
			comps[c.ID] = c
		}
		return comps
	}
	install := func(b community.WidgetBundle) {
		t.Helper()
		raw, e := community.PackSBA(b)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.importWidgetZipBytes(raw); e != nil {
			t.Fatalf("install %s: %v", b.Detail.Manifest.ID, e)
		}
	}
	declare := func(id string) string {
		return fmt.Sprintf(`
export function data() {
  return {id:%q,version:"1.0.0",operations:{total:{kind:"transform",outputSchema:"test.total.v1"}}};
}
function totalValue(items){ return items.reduce((n,x)=>n+x,0); }
export function total(input){return {amount:totalValue(input.items)};}
`, id)
	}
	bundle := func(id, kind, src string) community.WidgetBundle {
		return community.WidgetBundle{Detail: community.WidgetDetail{
			Manifest: community.Widget{ID: id, Name: id, Kind: kind, Version: "1.0.0"}, Source: src}}
	}
	ids := []string{"sba-fabric-js", "sba-fabric-data-only", "sba-fabric-bar", "sba-fabric-model", "sba-fabric-data-only-default"}
	install(bundle(ids[0], "js", declare(ids[0])+`
export function meta(){return {name:"Fabric JS"};}
export function render(){return {big:String(totalValue([10,20]))};}
`))
	install(bundle(ids[1], "js", declare(ids[1])))
	install(bundle(ids[2], "bar", `<bar id="sba-fabric-bar" title="Fabric BAR" version="1.0.0"><script><![CDATA[`+
		declare(ids[2])+`
export default {render(){return {tray:{title:String(totalValue([10,20]))}};}};
]]></script></bar>`))
	mc := &community.SBAContent{
		Manifest: community.SBAManifest{Widget: community.Widget{ID: ids[3], Name: "Fabric Model", Version: "1.0.0"}, Format: sba.Format, FormatVersion: sba.Version, Entry: sba.ModelFile, HostAPI: community.RuntimeAPI{Min: 1}},
		Definition: sba.Definition{
			IRVersion: 1, Provider: sba.Provider{Adapter: "model-js", Entry: "model.js"},
			Windows: map[string]sba.WindowBinding{"menuBar": {View: "metric"}},
			Views:   map[string]sba.View{"metric": {Type: "text", Fields: []sba.Field{{Key: "amount"}}}},
		},
		ProviderSource: declare(ids[3]) + `function model(){return {amount:totalValue([10,20])};}`,
	}
	install(community.WidgetBundle{Detail: community.WidgetDetail{Manifest: mc.Manifest.Widget, SBA: mc}})
	install(bundle(ids[4], "js", `export default {
 data(){return {id:"sba-fabric-data-only-default",version:"1.0.0",operations:{total:{kind:"transform",outputSchema:"test.total.v1"}}};},
 total(input){return {amount:input.items.reduce((n,x)=>n+x,0)};}
};`))
	const tableID = "sba-fabric-personal-table"
	install(bundle(tableID, "table", `{"columns":["Name"]}`))
	tbl, _ := a.installedCommunityScript(tableID)
	tbl.Table = tbl.Table.Clone()
	tbl.Table.Rows = [][]string{{"private-personal-row"}}
	if e := a.store.SaveScript(tbl); e != nil {
		t.Fatal(e)
	}
	const visualOnly = "sba-fabric-visual-only"
	install(bundle(visualOnly, "bar", `<bar id="sba-fabric-visual-only" title="Only"><script><![CDATA[export default {render(){return {tray:{title:"Visual Only"}};}};]]></script></bar>`))
	comps := catalog()
	for i, id := range ids {
		c, ok := comps[id]
		if !ok || len(c.Operations) != 1 || c.Operations[0].Name != "total" || c.HasUI != (i != 1 && i != 4) {
			t.Fatalf("unexpected catalog entry for %s: %+v", id, c)
		}
		sc, ok := a.installedCommunityScript(id)
		if !ok {
			t.Fatal(id)
		}
		decl, hasUI, dataOnly := a.scriptDataCap(sc)
		if dataOnly && sc.Home {
			t.Fatalf("pure-data component unnecessarily enabled Home: %s", id)
		}
		if decl == nil || hasUI != (i != 1 && i != 4) || dataOnly != (i == 1 || i == 4) {
			t.Fatalf("wrong host capability %s", id)
		}
		env, e := svc.Invoke(context.Background(), id, "total.v1", map[string]any{"items": []int{10, 20}}, fabric.InvokeOptions{SkipTrace: true})
		if e != nil || env.Error != nil {
			t.Fatalf("invoke %s: %v %+v", id, e, env.Error)
		}
		raw, e := json.Marshal(env.Data)
		if e != nil || string(raw) != `{"amount":30}` {
			t.Fatalf("wrong invocation %s: %s %v", id, raw, e)
		}
		if env.Meta.Schema != "test.total.v1" {
			t.Fatalf("schema missing %s", id)
		}
		if i == 2 || i == 3 {
			_, snap, _, e := bar.CheckRender(sc.Source, "en")
			if e != nil || snap.Tray == nil || snap.Tray.Title != "30" {
				t.Fatalf("UI and data calculation differ %s: %+v %v", id, snap.Tray, e)
			}
		}
	}
	// Updating the source of a data-only package preserves component identity
	// and makes the new operation immediately visible in the same Service.
	old, _ := a.installedCommunityScript(ids[4])
	updated := bundle(ids[4], "js", `export default {
 data(){return {id:"sba-fabric-data-only-default",version:"1.1.0",operations:{total:{kind:"transform",outputSchema:"test.total.v1"}}};},
 total(input){return {amount:input.items.reduce((n,x)=>n+x,0)+1};}
};`)
	updated.Detail.Manifest.Version = "1.1.0"
	install(updated)
	now, _ := a.installedCommunityScript(ids[4])
	if now.ID != old.ID || now.Home || now.CommunityVersion != "1.1.0" {
		t.Fatalf("data-only update changed placement or identity: %+v", now)
	}
	env, err := svc.Invoke(context.Background(), ids[4], "total.v1", map[string]any{"items": []int{10, 20}}, fabric.InvokeOptions{SkipTrace: true})
	got, _ := json.Marshal(env.Data)
	if err != nil || env.Meta.Version != "1.1.0" || string(got) != `{"amount":31}` {
		t.Fatalf("updated Data Center result: %s %+v %v", got, env.Meta, err)
	}

	// The narrow SBA fallback does not silently change legacy ZIP import.
	legacy := bundle("legacy-data-only", "js", `export default {
 data(){return {id:"legacy-data-only",operations:{total:{kind:"transform"}}};},
 total(){return 1;}
};`)
	legacyRaw, err := community.PackWidgetZip(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.importWidgetZipBytes(legacyRaw); err == nil {
		t.Fatal("legacy ZIP importer unexpectedly changed")
	}

	for _, id := range []string{tableID, visualOnly} {
		if _, ok := comps[id]; ok {
			t.Fatalf("undeclared data appeared in catalog: %s", id)
		}
		if _, e := svc.Invoke(context.Background(), id, "total", nil, fabric.InvokeOptions{SkipTrace: true}); e == nil {
			t.Fatalf("undeclared operation executed: %s", id)
		}
	}
}
