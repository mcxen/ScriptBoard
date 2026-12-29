package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sbadb"
	"testing"
	"time"
)

func TestSBASQLiteHostLegacyUpgradeAndRealButton(t *testing.T) {
	if e := sbadb.Available(); e != nil {
		t.Skipf("system SQLite missing: %v", e)
	}
	a := newTestApp(t)
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/sqlite-counter"))
	if e != nil {
		t.Fatal(e)
	}
	id := b.Detail.Manifest.ID
	legacy := community.WidgetBundle{Detail: community.WidgetDetail{Manifest: b.Detail.Manifest, Source: b.Detail.Source}}
	legacy.Detail.Manifest.Version = "0.9.0"
	legacy.Detail.Manifest.File = "widget.bar"
	old, e := community.PackWidgetZip(legacy)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(old); e != nil {
		t.Fatal(e)
	}
	sc, _ := a.installedCommunityScript(id)
	inst, _, e := a.ensureBarInstance(sc)
	if e != nil {
		t.Fatal(e)
	}
	if e = inst.Storage().Set("count", "8"); e != nil {
		t.Fatal(e)
	}
	if e = inst.Storage().Set("private-note", "only-in-test-db"); e != nil {
		t.Fatal(e)
	}
	oldPath := filepath.Join(bar.ComponentDataDir(a.dataDir, sc.ID), "storage.json")
	jsonBefore, e := os.ReadFile(oldPath)
	if e != nil {
		t.Fatal(e)
	}
	install := func(ver string) {
		t.Helper()
		b.Detail.SBA.Manifest.Version = ver
		raw, e := encodeComponentFile("example.sba", b)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.importWidgetZipBytes(raw); e != nil {
			t.Fatal(e)
		}
	}
	install("1.0.0")
	sc, _ = a.installedCommunityScript(id)
	if !sc.SBASQLite {
		t.Fatal("storage mode not persisted")
	}
	inst, _, e = a.ensureBarInstance(sc)
	if e != nil || !inst.WaitIdle(time.Second) {
		t.Fatal(e)
	}
	snap := inst.Snapshot()
	if snap.Tray == nil || snap.Tray.Title != "8" || snap.Panel == nil {
		t.Fatalf("failed actual migration: %#v", snap.Tray)
	}
	inst.ActionsFor(snap)(snap.Panel.OnClickID, nil)
	if !inst.WaitIdle(time.Second) || inst.Snapshot().Tray.Title != "9" {
		t.Fatal("button did not update shared runtime")
	}
	storePath := a.componentSQLitePath(id)
	if raw, e := os.ReadFile(storePath); e != nil || !bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
		t.Fatal("runtime not writing actual SQLite", e)
	}
	a.retireBar(sc.ID)
	install("1.1.0")
	sc, _ = a.installedCommunityScript(id)
	inst, _, e = a.ensureBarInstance(sc)
	if e != nil || !inst.WaitIdle(time.Second) || inst.Snapshot().Tray.Title != "9" {
		t.Fatal("upgrade did not retain local state", e)
	}
	if v, ok := inst.Storage().Get("private-note"); !ok || v != "only-in-test-db" {
		t.Fatal("existing KV lost")
	}
	out, e := a.sbaArchive(sc.SBAPackage)
	if e != nil {
		t.Fatal(e)
	}
	r, e := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range r.File {
		reader, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		entry, e := io.ReadAll(reader)
		_ = reader.Close()
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Contains(entry, []byte("only-in-test-db")) {
			t.Fatal("local value leaked into archive")
		}
		if filepath.Ext(f.Name) == ".sqlite3" || f.Name == "storage.json" {
			t.Fatal("export contained live state")
		}
	}
	if sourceAgain, e := os.ReadFile(oldPath); e != nil || !bytes.Equal(jsonBefore, sourceAgain) {
		t.Fatal("legacy backup changed")
	}
	// Cold host construction reloads persisted package refs and opens the
	// original component's own SQLite, no cached VM or catalog data is required.
	a.retireBar(sc.ID)
	fresh, e := newApp(a.dataDir, true)
	if e != nil {
		t.Fatal(e)
	}
	registerHeadlessApp(fresh)
	func() {
		defer unregisterHeadlessApp(fresh)
		defer fresh.closeHeadless()
		defer fresh.closeBarInstances()
		fs, ok := fresh.installedCommunityScript(id)
		if !ok || !fs.SBASQLite || fs.SBAPackage != sc.SBAPackage {
			t.Fatal("install metadata not restored")
		}
		fi, _, e := fresh.ensureBarInstance(fs)
		if e != nil || !fi.WaitIdle(time.Second) || fi.Snapshot().Tray == nil || fi.Snapshot().Tray.Title != "9" {
			t.Fatal("cold host failed to restore SQLite counter", e)
		}
	}()
	if e = a.importWidgetZipBytes(old); e == nil {
		t.Fatal("unsupported downgrade silently abandoned stored data")
	}
	if e = a.deleteComponent(sc.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(storePath); e != nil {
		t.Fatal("uninstall destroyed local DB")
	}
	install("1.2.0")
	sc, _ = a.installedCommunityScript(id)
	inst, _, e = a.ensureBarInstance(sc)
	if e != nil || !inst.WaitIdle(time.Second) || inst.Snapshot().Tray.Title != "9" {
		t.Fatal("same-id reinstall lost data", e)
	}
}
