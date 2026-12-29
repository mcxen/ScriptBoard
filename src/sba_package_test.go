package main

import (
	"encoding/json"
	"fmt"
	"os"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"slices"
	"strings"
	"testing"
)

// No network, native desktop, clock dependency or community server; a real
// provider invocation returns a monotonically increasing number. Independent
// per-window calls would produce inconsistent values in the same snapshot.
func TestSBASharedModelNativeSnapshots(t *testing.T) {
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if e != nil {
		t.Fatal(e)
	}
	b.Detail.SBA.ProviderSource = `let n = 0; function model(){n+=1;return {amount:n,cups:n,goal:n,cupMl:n}}`
	raw, e := encodeComponentFile("example.sba", b)
	if e != nil {
		t.Fatal(e)
	}
	r, e := community.OpenComponentPackage(raw)
	if e != nil {
		t.Fatal(e)
	}
	_, snap, w, e := bar.CheckRender(r.Detail.Source, "en")
	if e != nil || len(w) > 0 {
		t.Fatalf("render: %v %v", e, w)
	}
	if snap.Tray == nil || snap.Tray.Title != "1 mL" {
		t.Fatalf("provider was not read exactly once: %+v", snap.Tray)
	}
	for _, s := range []struct {
		name, marker string
		node         *bar.Node
	}{{"home", "Waterlog · Home", snap.Card}, {"panel", "Panel", snap.Panel}, {"detail", "Detail", snap.Detail}, {"desktop", "Desktop", snap.Desktop}, {"dock", "Dock: 1 mL", snap.Dock}} {
		if s.node == nil {
			t.Fatalf("missing %s", s.name)
		}
		txt := bar.CollectTexts(s.node)
		if !slices.Contains(txt, s.marker) || !strings.Contains(strings.Join(txt, " "), "1 mL") {
			t.Fatalf("%s: %v", s.name, txt)
		}
	}
}
func TestSBAFileImportInstallAndUpdate(t *testing.T) {
	a := newTestApp(t)
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if e != nil {
		t.Fatal(e)
	}
	raw, e := encodeComponentFile("example.sba", b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(raw); e != nil {
		t.Fatal(e)
	}
	prev, ok := a.installedCommunityScript("waterlog-example")
	if !ok || !prev.IsBar() || prev.CommunityVersion != "1.1.0" {
		t.Fatalf("not installed: %+v", prev)
	}
	b.Detail.SBA.Manifest.Version = "1.2.0"
	b.Detail.SBA.ProviderSource = strings.ReplaceAll(b.Detail.SBA.ProviderSource, "const cups = 3", "const cups = 5")
	raw, e = encodeComponentFile("example.sba", b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(raw); e != nil {
		t.Fatal(e)
	}
	sc, ok := a.installedCommunityScript("waterlog-example")
	if !ok || sc.ID != prev.ID || sc.Home != prev.Home || sc.CommunityVersion != "1.2.0" {
		t.Fatal("wrong upgrade identity or placement")
	}
	_, snap, _, e := bar.CheckRender(sc.Source, "en")
	if e != nil || snap.Tray == nil || snap.Tray.Title != "1250 mL" {
		t.Fatalf("new code not active: %v %+v", e, snap.Tray)
	}
	b.Detail.SBA.Manifest.Version = "1.3.0"
	b.Detail.SBA.ProviderSource = "function model(){ throw Error('invalid model'); }"
	raw, e = encodeComponentFile("example.sba", b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(raw); e == nil {
		t.Fatal("bad update unexpectedly installed")
	}
	again, _ := a.installedCommunityScript("waterlog-example")
	if again.Source != sc.Source || again.CommunityVersion != sc.CommunityVersion {
		t.Fatal("failed update changed active version")
	}
}
func TestSBATableTemplateUpdatesKeepPersonalRows(t *testing.T) {
	a := newTestApp(t)
	makeBlob := func(ver string, cols []string) []byte {
		t.Helper()
		v, _ := json.Marshal(community.TableTemplate{Columns: cols})
		b, e := community.PackSBA(community.WidgetBundle{Detail: community.WidgetDetail{Manifest: community.Widget{ID: "notes-table", Kind: "table", Name: "Notes", Version: ver}, Source: string(v)}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	if e := a.importWidgetZipBytes(makeBlob("1.0.0", []string{"Day", "Note"})); e != nil {
		t.Fatal(e)
	}
	sc, _ := a.installedCommunityScript("notes-table")
	if sc.Table == nil {
		t.Fatal("missing table")
	}
	sc.Table = sc.Table.Clone()
	sc.Table.Rows = [][]string{{"Tue", "user row"}}
	if e := a.store.SaveScript(sc); e != nil {
		t.Fatal(e)
	}
	if e := a.importWidgetZipBytes(makeBlob("1.1.0", []string{"Day", "Note"})); e != nil {
		t.Fatal(e)
	}
	if e := a.importWidgetZipBytes(makeBlob("2.0.0", []string{"Amount"})); e == nil {
		t.Fatal("incompatible update lost table")
	}
	got, _ := a.installedCommunityScript("notes-table")
	if got.CommunityVersion != "1.1.0" || fmt.Sprint(got.Table.Rows) != "[[Tue user row]]" {
		t.Fatalf("user table changed: %+v", got)
	}
}
