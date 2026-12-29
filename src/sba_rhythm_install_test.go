package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sbadb"
	"scriptboard/src/internal/store"
	"testing"
	"time"
)

func TestSBARhythmLegacyCopyUpgradeAndBuiltinIsolation(t *testing.T) {
	if e := sbadb.Available(); e != nil {
		t.Skipf("optional desktop SQLite missing: %v", e)
	}
	a := newTestApp(t)
	id := "sb-rhythm"
	builtin, ok := a.store.Script(id)
	if !ok || builtin.Source != bar.BuiltinRhythmBar || builtin.Origin != store.OriginBuiltin {
		t.Fatal("missing real built-in Rhythm")
	}
	a.setBarInput(id, "cup", "150")
	builtinFile := filepath.Join(bar.ComponentDataDir(a.dataDir, id), "storage.json")
	own, e := bar.NewKVStore(builtinFile)
	if e != nil {
		t.Fatal(e)
	}
	if e = own.Set("rhythm_v1", `{"v":1,"days":{}}`); e != nil {
		t.Fatal(e)
	}
	backup, e := os.ReadFile(builtinFile)
	if e != nil {
		t.Fatal(e)
	}
	b, e := community.ReadSBADir(os.DirFS("../examples/sba/rhythm"))
	if e != nil {
		t.Fatal(e)
	}
	if b.Detail.SBA.ProviderSource != bar.BuiltinRhythmBar {
		t.Fatal("authored source not identical to actually shipped component")
	}
	oldBundle := community.WidgetBundle{Detail: community.WidgetDetail{Manifest: b.Detail.Manifest, Source: bar.BuiltinRhythmBar}}
	oldBundle.Detail.Manifest.Preview = ""
	oldBundle.Detail.Manifest.PreviewDark = ""
	oldBundle.Detail.Manifest.Version = "1.1.2"
	prev, e := community.PackWidgetZip(oldBundle)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(prev); e != nil {
		t.Fatal(e)
	}
	sc, ok := a.installedCommunityScript(id)
	if !ok || sc.ID == id {
		t.Fatal("legacy package overwrote built-in")
	}
	desktopID := sc.ID
	a.setBarInput(sc.ID, "waterGoal", "2400")
	a.setBarInput(sc.ID, "standGoal", "8")
	a.setBarInput(sc.ID, "cup", "300")
	values := map[string]string{"rhythm_v1": `{"v":1,"days":{"2026-01-04":{"w":900,"s":2,"ev":[{"k":"w","a":300,"t":1767499200000},{"k":"s","a":1,"t":1767499260000}]}}}`, "rhythm_range_v1": "30", "rhythm_view_v1": "log", "rhythm_guide_v1": "movement"}
	old, e := bar.NewKVStore(filepath.Join(bar.ComponentDataDir(a.dataDir, sc.ID), "storage.json"))
	if e != nil {
		t.Fatal(e)
	}
	for k, v := range values {
		if e = old.Set(k, v); e != nil {
			t.Fatal(e)
		}
	}
	original, e := community.PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(original); e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(original); e != nil {
		t.Fatal(e)
	}
	sc, ok = a.installedCommunityScript(id)
	if !ok || sc.ID != desktopID || sc.Name != "节律 (SBA)" || !sc.SBASQLite || sc.SBAPrevious != "" {
		t.Fatalf("bad identity/history/title after repeated import: %s / %s / %s", sc.ID, sc.Name, sc.SBAPrevious)
	}
	seed, _ := json.Marshal(values)
	if bytes.Contains(original, seed) {
		t.Fatal("package contained test data")
	}
	originalRef := sc.SBAPackage
	b.Detail.SBA.Manifest.Version = "1.2.1"
	b.Detail.SBA.ProviderSource = "<bar><script>invalid"
	bad, e := community.PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.importWidgetZipBytes(bad); e == nil {
		t.Fatal("bad update replaced working version")
	}
	sc, _ = a.installedCommunityScript(id)
	if sc.SBAPackage != originalRef || sc.CommunityVersion != "1.2.0" {
		t.Fatal("failed update changed active copy")
	}
	fresh, e := newApp(a.dataDir, true)
	if e != nil {
		t.Fatal(e)
	}
	registerHeadlessApp(fresh)
	defer unregisterHeadlessApp(fresh)
	defer fresh.closeHeadless()
	defer fresh.closeBarInstances()
	sc, ok = fresh.installedCommunityScript(id)
	if !ok || sc.ID != desktopID {
		t.Fatal("revision did not survive fresh app")
	}
	inst, spec, e := fresh.ensureBarInstance(sc)
	if e != nil || !inst.WaitIdle(3*time.Second) {
		t.Fatal(e)
	}
	for k, v := range values {
		if got, yes := inst.Storage().Get(k); !yes || got != v {
			t.Fatalf("legacy state %s not kept", k)
		}
	}
	params := fresh.barInputs(sc.ID, spec)
	if params["waterGoal"] != "2400" || params["standGoal"] != "8" || params["cup"] != "300" {
		t.Fatal("package upgrade overwrote per-install params", params)
	}
	builtin, ok = fresh.store.Script(id)
	if !ok || builtin.Origin != store.OriginBuiltin || builtin.SBAPackage != "" || builtin.SBASQLite || fresh.barInputs(id, spec)["cup"] != "150" {
		t.Fatal("built-in record/settings changed")
	}
	after, e := os.ReadFile(builtinFile)
	if e != nil || !bytes.Equal(after, backup) {
		t.Fatal("built-in private state was copied over or mutated", e)
	}
}
