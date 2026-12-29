package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"scriptboard/src/internal/community"
	"strings"
	"testing"
)

func TestSBACLIFileEntryPoints(t *testing.T) {
	dir := t.TempDir()
	outpath := filepath.Join(dir, "out.sba")
	var stdout bytes.Buffer
	if e := run([]string{"pack", "-in", "../../../examples/sba/waterlog", "-out", outpath}, &stdout); e != nil {
		t.Fatal(e)
	}
	stdout.Reset()
	if e := run([]string{"inspect", "-in", outpath}, &stdout); e != nil {
		t.Fatal(e)
	}
	var ls community.SBAListing
	if e := json.Unmarshal(stdout.Bytes(), &ls); e != nil || ls.ID != "waterlog-example" || len(ls.Windows) != 6 || ls.PreviewDark == "" {
		t.Fatalf("%s %v", stdout.String(), e)
	}
	p := filepath.Join(dir, "sample.js")
	src := []byte("/* do not execute while wrapping */ throw Error('offline');")
	if e := os.WriteFile(p, src, 0600); e != nil {
		t.Fatal(e)
	}
	if e := run([]string{"wrap", "-in", p, "-id", "raw-example", "-version", "1.0.0", "-out", outpath}, &stdout); e != nil {
		t.Fatal(e)
	}
	raw, _ := os.ReadFile(outpath)
	b, e := community.OpenComponentPackage(raw)
	if e != nil || b.Detail.Source != string(src) {
		t.Fatal(e)
	}
}

func TestSBACLICatalogAndPublicationRevision(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "release.sba")
	commit := strings.Repeat("a", 40)
	tag := "waterlog-example/v1.1.0"
	var stdout bytes.Buffer
	if err := run([]string{"pack", "-in", "../../../examples/sba/waterlog", "-out", pkg, "-tag", tag, "-revision", commit}, &stdout); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := community.OpenComponentPackage(raw)
	if err != nil || b.Detail.SBA == nil {
		t.Fatalf("packed release: %v", err)
	}
	source := b.Detail.SBA.Manifest.Source
	if source == nil || source.Tag != tag || source.Revision != commit {
		t.Fatalf("revision was not saved: %+v", source)
	}
	catalog := filepath.Join(dir, "catalog")
	if err := run([]string{"catalog", "-in", pkg, "-out", catalog}, &stdout); err != nil {
		t.Fatal(err)
	}
	lsRaw, err := os.ReadFile(filepath.Join(catalog, "listing.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ls community.SBAListing
	if err := json.Unmarshal(lsRaw, &ls); err != nil {
		t.Fatal(err)
	}
	if ls.ID != "waterlog-example" || len(ls.Windows) != 6 || ls.Preview != "preview.png" || ls.PreviewDark != "preview-dark.png" ||
		ls.Revision == nil || ls.Revision.Tag != tag || ls.Revision.Revision != commit {
		t.Fatalf("unexpected listing: %+v", ls)
	}
	for _, p := range []struct {
		name string
		want []byte
	}{
		{ls.Preview, b.PreviewLight}, {ls.PreviewDark, b.PreviewDark},
	} {
		got, err := os.ReadFile(filepath.Join(catalog, p.name))
		if err != nil || !bytes.Equal(got, p.want) {
			t.Fatalf("asset %s differs: %v", p.name, err)
		}
	}
	entries, err := os.ReadDir(catalog)
	if err != nil || len(entries) != 3 {
		t.Fatalf("listing must have only metadata and two previews: %+v %v", entries, err)
	}
	if err := run([]string{"catalog", "-in", pkg, "-out", catalog}, &stdout); err == nil {
		t.Fatal("catalog overwrote an occupied directory")
	}
}

func TestSBACLIInvalidPublicationRevision(t *testing.T) {
	for _, flags := range [][]string{
		{"-tag", "waterlog-example/v1.1.0"},
		{"-revision", strings.Repeat("a", 40)},
		{"-tag", "waterlog-example/v1.2.0", "-revision", strings.Repeat("a", 40)},
		{"-tag", "other/v1.1.0", "-revision", strings.Repeat("a", 40)},
		{"-tag", "v1.1.0", "-revision", "abc"},
		{"-tag", "v1.1.0", "-revision", strings.Repeat("z", 40)},
	} {
		args := append([]string{"pack", "-in", "../../../examples/sba/waterlog", "-out", filepath.Join(t.TempDir(), "release.sba")}, flags...)
		if err := run(args, new(bytes.Buffer)); err == nil {
			t.Fatalf("invalid metadata accepted: %v", flags)
		}
	}
}

func TestSBACLICatalogDoesNotRequireProviderExecutionOrPreviews(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.js")
	if err := os.WriteFile(input, []byte("throw Error('catalog must not execute source');"), 0600); err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(dir, "loose.sba")
	if err := run([]string{"wrap", "-in", input, "-id", "no-preview", "-version", "1.0.0", "-out", pkg}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(dir, "catalog")
	if err := run([]string{"catalog", "-in", pkg, "-out", catalog}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(catalog, "listing.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ls community.SBAListing
	if err := json.Unmarshal(raw, &ls); err != nil || ls.ID != "no-preview" || ls.Preview != "" || ls.PreviewDark != "" {
		t.Fatalf("unexpected no-preview listing: %s %v", raw, err)
	}
	entries, err := os.ReadDir(catalog)
	if err != nil || len(entries) != 1 || entries[0].Name() != "listing.json" {
		t.Fatalf("catalog contains source or phantom previews: %+v %v", entries, err)
	}
}

func TestSBACLIOptimizePreviewsIsOptInAndNeverLarger(t *testing.T) {
	dir := t.TempDir()
	ordinary := filepath.Join(dir, "original.sba")
	optimized := filepath.Join(dir, "compact.sba")
	var output bytes.Buffer
	if err := run([]string{"pack", "-in", "../../../examples/sba/waterlog", "-out", ordinary}, &output); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := run([]string{"pack", "-in", "../../../examples/sba/waterlog", "-optimize-previews", "-out", optimized}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "package bytes:") {
		t.Fatalf("missing size outcome: %s", output.String())
	}
	before, err := os.ReadFile(ordinary)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(optimized)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) > len(before) {
		t.Fatalf("package grew: %d -> %d", len(before), len(after))
	}
	a, err := community.OpenComponentPackage(before)
	if err != nil {
		t.Fatal(err)
	}
	b, err := community.OpenComponentPackage(after)
	if err != nil {
		t.Fatal(err)
	}
	if a.Detail.Source != b.Detail.Source || a.Detail.SBA.Manifest.Version != b.Detail.SBA.Manifest.Version {
		t.Fatal("component changed")
	}
	if err := run([]string{"inspect", "-in", optimized, "-optimize-previews"}, &output); err == nil {
		t.Fatal("incorrect flag accepted")
	}
}
