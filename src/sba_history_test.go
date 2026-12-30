package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"scriptboard/src/internal/community"
)

// Preserve the exact archives a fresh install already ships, then check the
// full directory for missing or orphaned files after each package change.
func trackSBAArchives(t *testing.T, a *app) func(...string) {
	t.Helper()
	dir := filepath.Join(filepath.Dir(a.store.Path()), "sba-packages")
	names := func() []string {
		t.Helper()
		files, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var out []string
		for _, f := range files {
			out = append(out, f.Name())
		}
		return out
	}
	initial := names()
	return func(refs ...string) {
		t.Helper()
		want := slices.Clone(initial)
		for _, ref := range refs {
			if ref != "" {
				want = append(want, ref+".sba")
			}
		}
		slices.Sort(want)
		if got := names(); !slices.Equal(got, want) {
			t.Fatalf("SBA archives: got %v, want %v", got, want)
		}
	}
}

func TestSBALocalHistoryAndEditedSource(t *testing.T) {
	a := newTestApp(t)
	checkArchives := trackSBAArchives(t, a)
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if e != nil {
		t.Fatal(e)
	}
	id := b.Detail.Manifest.ID
	pack := func(version, code string) []byte {
		t.Helper()
		b.Detail.SBA.Manifest.Version = version
		b.Detail.SBA.ProviderSource = code
		raw, e := encodeComponentFile("example.sba", b)
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	source := b.Detail.SBA.ProviderSource
	v1 := pack("1.0.0", source)
	v2 := pack("1.1.0", strings.ReplaceAll(source, "const cups = 3", "const cups = 4"))
	v3 := pack("1.2.0", strings.ReplaceAll(source, "const cups = 3", "const cups = 5"))
	bad := pack("2.0.0", "function model(){throw Error('bad');}")
	importOK := func(raw []byte) {
		t.Helper()
		if e := a.importWidgetZipBytes(raw); e != nil {
			t.Fatal(e)
		}
	}
	check := func(active, prior []byte) {
		t.Helper()
		sc, ok := a.installedCommunityScript(id)
		if !ok {
			t.Fatal("missing install")
		}
		for _, pair := range []struct {
			ref  string
			want []byte
		}{{sc.SBAPackage, active}, {sc.SBAPrevious, prior}} {
			if pair.want == nil {
				if pair.ref != "" {
					t.Fatal("unexpected history")
				}
				continue
			}
			raw, e := a.sbaArchive(pair.ref)
			if e != nil || !bytes.Equal(raw, pair.want) {
				t.Fatalf("installed source bytes changed: %v", e)
			}
		}
		checkArchives(sc.SBAPackage, sc.SBAPrevious)
	}
	importOK(v1)
	check(v1, nil)
	importOK(v2)
	check(v2, v1)
	importOK(v2)
	check(v2, v1)
	if e := a.importWidgetZipBytes(bad); e == nil {
		t.Fatal("unrenderable upgrade accepted")
	}
	check(v2, v1)
	sc, _ := a.installedCommunityScript(id)
	sc.Source += "\n<!-- local edit -->"
	if e := a.store.SaveScript(sc); e != nil {
		t.Fatal(e)
	}
	if e := a.importWidgetZipBytes(v3); e == nil {
		t.Fatal("local source edit overwritten")
	}
	retained, _ := a.installedCommunityScript(id)
	if retained.Source != sc.Source {
		t.Fatal("edit lost")
	}
	check(v2, v1)
	sc.Source = strings.TrimSuffix(sc.Source, "\n<!-- local edit -->")
	if e := a.store.SaveScript(sc); e != nil {
		t.Fatal(e)
	}
	// Original/provider, previews and mock remain byte-for-byte available
	// outside the evictable catalog cache, independent of both draft and source.
	one, e := a.sbaArchive(sc.SBAPrevious)
	if e != nil {
		t.Fatal(e)
	}
	importOK(one)
	check(v1, v2)
	importOK(v3)
	check(v3, v1)
	if e := a.deleteComponent(sc.ID); e != nil {
		t.Fatal(e)
	}
	checkArchives()
}
