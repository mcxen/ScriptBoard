package main

import (
	"bytes"
	"context"
	"testing"

	"scriptboard/src/internal/community"
)

func TestSBAAppHostImportExport(t *testing.T) {
	a := newTestApp(t)
	h := appSBAHost{a}
	ctx := context.Background()
	makeBundle := func(ver string, src string) []byte {
		b, err := community.PackSBA(community.WidgetBundle{Detail: community.WidgetDetail{
			Manifest: community.Widget{ID: "mcp-table", Name: "Test Table", Kind: "table", Version: ver}, Source: src}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	first := makeBundle("1.0.0", `{"columns":["Item"]}`)
	second := makeBundle("2.0.0", `{"columns":["Item"]}`)
	v1, err := h.InstallSBA(ctx, first, "mcp-table")
	if err != nil {
		t.Fatal(err)
	}
	sc, _ := a.store.Script(v1.ComponentID)
	sc.Table = sc.Table.Clone()
	sc.Table.Rows = [][]string{{"private row"}}
	if err = a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	v2, err := h.InstallSBA(ctx, second, "mcp-table")
	if err != nil {
		t.Fatal(err)
	}
	if v1.ComponentID != v2.ComponentID || !v2.HasPrevious || v2.Version != "2.0.0" {
		t.Fatal(v2)
	}
	sc, _ = a.store.Script(v2.ComponentID)
	if len(sc.Table.Rows) != 1 || sc.Table.Rows[0][0] != "private row" {
		t.Fatal("lost local data")
	}
	ls, err := h.ListSBA(ctx)
	if err != nil || len(ls) != 1 || ls[0] != v2 {
		t.Fatalf("list: %+v %v", ls, err)
	}
	for _, prev := range []bool{false, true} {
		raw, err := h.ExportSBA(ctx, "mcp-table", prev)
		want := second
		if prev {
			want = first
		}
		if err != nil || !bytes.Equal(raw, want) {
			t.Fatalf("changed export: %v", err)
		}
	}
	bad := makeBundle("3.0.0", `{"columns":["Different"]}`)
	if _, err = h.InstallSBA(ctx, bad, "mcp-table"); err == nil {
		t.Fatal("accepted incompatible update")
	}
	raw, err := h.ExportSBA(ctx, "mcp-table", false)
	if err != nil || !bytes.Equal(raw, second) {
		t.Fatal("failed update changed archive")
	}
	settings := a.store.Settings()
	settings.MCP.ReadOnly = true
	if err = a.store.SetSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err = h.InstallSBA(ctx, first, "mcp-table"); err == nil {
		t.Fatal("read-only host accepted mutation")
	}
}
