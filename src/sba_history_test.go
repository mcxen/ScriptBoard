package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scriptboard/src/internal/community"
)

func TestSBALocalHistoryAndEditedSource(t *testing.T) {
	a := newTestApp(t)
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
	}
	diskCount := func(n int) {
		t.Helper()
		ls, e := os.ReadDir(filepath.Join(filepath.Dir(a.store.Path()), "sba-packages"))
		if e != nil || len(ls) != n {
			t.Fatalf("wanted %d archives, found %d (%v)", n, len(ls), e)
		}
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
	diskCount(2)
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
	diskCount(2)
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
	diskCount(2)
	if e := a.deleteComponent(sc.ID); e != nil {
		t.Fatal(e)
	}
	diskCount(0)
}
