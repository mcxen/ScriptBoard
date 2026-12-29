package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/sbadb"
)

type rhythmFixtureEvent struct {
	K string `json:"k"`
	A int    `json:"a"`
	T int64  `json:"t"`
}
type rhythmFixtureDay struct {
	W  int                  `json:"w"`
	S  int                  `json:"s"`
	Ev []rhythmFixtureEvent `json:"ev"`
}
type rhythmFixtureState struct {
	V    int                         `json:"v"`
	Days map[string]rhythmFixtureDay `json:"days"`
}

func rhythmContents(t *testing.T) community.WidgetBundle {
	t.Helper()
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/rhythm"))
	if err != nil {
		t.Fatal(err)
	}
	if b.Detail.SBA == nil || b.Detail.SBA.Manifest.ID != "sb-rhythm" || b.Detail.SBA.Manifest.Version != "1.2.0" || b.Detail.SBA.Definition.Storage != sba.SQLiteKV {
		t.Fatal("rhythm package lost ID, version, or SQLite contract")
	}
	if b.Detail.Source != bar.BuiltinRhythmBar || b.Detail.SBA.ProviderSource != bar.BuiltinRhythmBar {
		t.Fatal("Rhythm SBA did not preserve the exact shipped BAR source")
	}
	return b
}

func TestSBARhythmOriginalSourceAndNoStoredState(t *testing.T) {
	b := rhythmContents(t)
	raw, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := community.OpenComponentPackage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Detail.Source != bar.BuiltinRhythmBar || parsed.Detail.SBA.ProviderSource != bar.BuiltinRhythmBar {
		t.Fatal("archive changed builtin source")
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range z.File {
		switch f.Name {
		case "manifest.json", "component.ir.json", "widget.bar", "README.md", "CHANGELOG.md", "preview.png", "preview-dark.png":
			seen[f.Name] = true
		default:
			t.Fatalf("unexpected resource %s; local data is not part of the Rhythm package", f.Name)
		}
	}
	if !seen["widget.bar"] || !seen["component.ir.json"] {
		t.Fatal("missing component resources")
	}
	if !seen["preview.png"] || !seen["preview-dark.png"] {
		t.Fatal("missing rendered catalog previews")
	}
	for _, raw := range [][]byte{parsed.PreviewLight, parsed.PreviewDark} {
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width < 100 || cfg.Height < 100 {
			t.Fatalf("invalid preview: %+v %v", cfg, err)
		}
	}
}

func TestSBARhythmSQLiteSyntheticHistoryAndNativePreviews(t *testing.T) {
	if err := sbadb.Available(); err != nil {
		t.Skipf("system SQLite unavailable: %v", err)
	}
	b := rhythmContents(t)
	sp, err := bar.Parse(b.Detail.Source)
	if err != nil {
		t.Fatal(err)
	}
	if sp.DetailLayout != "split" || !sp.DeclaresSurface("panel") || !sp.DeclaresSurface("detail") {
		t.Fatal("native Panel/Split not preserved")
	}

	// Only an isolated fixture directory. Copy four real state/preference keys
	// from a synthetic legacy JSON file to the SQLite backend.
	dir := t.TempDir()
	legacyPath, dbPath := filepath.Join(dir, "storage.json"), filepath.Join(dir, "rhythm.sqlite3")
	legacy, err := bar.NewKVStore(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	today := now.Format("2006-01-02")
	state := rhythmFixtureState{V: 1, Days: map[string]rhythmFixtureDay{}}
	for i := 1; i <= 30; i++ {
		day := now.AddDate(0, 0, -i).Format("2006-01-02")
		state.Days[day] = rhythmFixtureDay{W: 300 * (5 + (i*i+3*i+i/4)%6), S: 4 + (i*3+i/3)%7, Ev: []rhythmFixtureEvent{}}
	}
	initialEvents := []rhythmFixtureEvent{{"w", 300, now.Add(-2 * time.Minute).UnixMilli()}, {"s", 1, now.Add(-3 * time.Minute).UnixMilli()}}
	state.Days[today] = rhythmFixtureDay{1200, 3, initialEvents}
	originalState, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	prefs := map[string]string{"rhythm_range_v1": "30", "rhythm_view_v1": "log", "rhythm_guide_v1": "movement"}
	if err = legacy.Set("rhythm_v1", string(originalState)); err != nil {
		t.Fatal(err)
	}
	for k, v := range prefs {
		if err = legacy.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	legacyBefore, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}

	openStore := func() *bar.KVStore {
		t.Helper()
		st, err := bar.NewSQLiteKVStore(dbPath, legacyPath)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range prefs {
			if got, _ := st.Get(k); got != v {
				t.Fatalf("%s lost: %s != %s", k, got, v)
			}
		}
		return st
	}
	inputs := map[string]string{"waterGoal": "2400", "standGoal": "8", "cup": "300"}
	openInstance := func(st *bar.KVStore) *bar.Instance {
		t.Helper()
		inst, e := bar.NewInstance(sp, bar.Options{Storage: st, DataDir: dir, Offline: true, Lang: "zh", Theme: "light", Inputs: inputs})
		if e != nil {
			t.Fatal(e)
		}
		if !inst.WaitIdle(3 * time.Second) {
			inst.Close()
			t.Fatal("Rhythm startup timed out")
		}
		return inst
	}
	check := func(snap bar.Snapshot, st *bar.KVStore, w, stands, events int) {
		t.Helper()
		if snap.Error != "" || snap.Tray == nil || snap.Panel == nil || snap.Detail == nil || snap.Detail.Type != "Split" {
			t.Fatalf("invalid shared snapshot: %s", snap.Error)
		}
		if got := snap.Tray.Title; got != fmt.Sprintf("%d/8 · %d/8", w/300, stands) {
			t.Fatalf("tray = %s", got)
		}
		want := fmt.Sprintf("%d / 2400 ml · %d / 8 次", w, stands)
		if !strings.Contains(strings.Join(bar.CollectTexts(snap.Detail), "\n"), want) {
			t.Fatalf("detail not synchronized, missing %q: %v", want, bar.CollectTexts(snap.Detail))
		}
		raw, ok := st.Get("rhythm_v1")
		if !ok {
			t.Fatal("missing rhythm data")
		}
		var data rhythmFixtureState
		if e := json.Unmarshal([]byte(raw), &data); e != nil {
			t.Fatal(e)
		}
		d := data.Days[today]
		if d.W != w || d.S != stands || len(d.Ev) != events || len(data.Days) != 31 {
			t.Fatalf("stored history differs: %+v", d)
		}
		if d.Ev[len(d.Ev)-1] != initialEvents[1] {
			t.Fatal("existing undo history lost")
		}
	}
	act := func(inst *bar.Instance, surface, text, key string, arg any) bar.Snapshot {
		t.Helper()
		for _, a := range bar.CollectActions(inst.Snapshot()) {
			if a.Surface == surface && (text == "" || a.Text == text) && (key == "" || a.Key == key) {
				s, ok := inst.InvokeActionSyncWithArg(a.ID, arg, 3*time.Second)
				if !ok || s.Error != "" {
					t.Fatalf("action %s/%s: %v %s", surface, text, ok, s.Error)
				}
				return s
			}
		}
		t.Fatalf("missing %s action %q/%q", surface, text, key)
		return bar.Snapshot{}
	}

	st := openStore()
	if got, _ := st.Get("rhythm_v1"); got != string(originalState) {
		t.Fatal("initial migration modified day/undo log")
	}
	inst := openInstance(st)
	check(inst.Snapshot(), st, 1200, 3, 2)
	if inst.Snapshot().Detail.Props["detailKey"] != "movement" {
		t.Fatal("persisted guide not restored")
	}
	check(act(inst, "panel", "+300", "", nil), st, 1500, 3, 3)
	check(act(inst, "panel", "+1", "", nil), st, 1500, 4, 4)
	check(act(inst, "tray", "撤销上一次", "", nil), st, 1500, 3, 3)
	check(act(inst, "panel", "+1", "", nil), st, 1500, 4, 4)
	inst.Close()

	// No cached runtime or map: reopen the SQLite database and recover both
	// the exact previous event history and all three non-default display keys.
	st = openStore()
	inst = openInstance(st)
	defer inst.Close()
	check(inst.Snapshot(), st, 1500, 4, 4)
	if inst.Snapshot().Detail.Props["detailKey"] != "movement" {
		t.Fatal("guide was not persisted across runtime restart")
	}
	check(act(inst, "tray", "撤销上一次", "", nil), st, 1500, 3, 3)
	check(act(inst, "panel", "+1", "", nil), st, 1500, 4, 4)
	raw, err := os.ReadFile(dbPath)
	if err != nil || !bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
		t.Fatal("not actual SQLite", err)
	}
	legacyAfter, err := os.ReadFile(legacyPath)
	if err != nil || !bytes.Equal(legacyBefore, legacyAfter) {
		t.Fatal("legacy data modified", err)
	}

	// Show the native overview instead of the restored guide for the catalog
	// screenshot; render with the real host UI and synthetic state only.
	snap := act(inst, "detail", "", "rhythm-guide-overview", nil)
	if !strings.Contains(strings.Join(bar.CollectTexts(snap.Detail), "\n"), "最近 30 天记录") {
		t.Fatal("persisted view/range were not used")
	}
	snap = act(inst, "detail", "", "rhythm-view", "curves")
	if !strings.Contains(strings.Join(bar.CollectTexts(snap.Detail), "\n"), "喝水曲线") {
		t.Fatal("overview curves missing")
	}
	check(snap, st, 1500, 4, 4)
	if output := os.Getenv("SB_RHYTHM_PREVIEW_DIR"); output != "" {
		if e := os.MkdirAll(output, 0755); e != nil {
			t.Fatal(e)
		}
		for _, theme := range []string{"light", "dark"} {
			dark := theme == "dark"
			inst.SetAppearance(theme, false)
			if !inst.WaitIdle(3 * time.Second) {
				t.Fatal("preview render did not settle")
			}
			for _, surface := range []string{"panel", "detail"} {
				opts := barui.PreviewOptions{Dark: dark, Spec: sp, Surface: surface, Width: 332, Scale: 1, Material: sp.Material, IconLookup: icon}
				if surface == "detail" {
					opts.Width, opts.Height = 1120, 760
				}
				got, e := barui.RenderPreview(inst.Snapshot(), opts)
				if e != nil || len(got.PNG) == 0 || got.PixelWidth < 300 || got.PixelHeight < 120 {
					t.Fatalf("render %s %s: %+v %v", surface, theme, got, e)
				}
				if e = os.WriteFile(filepath.Join(output, "rhythm-"+surface+"-"+theme+".png"), got.PNG, 0644); e != nil {
					t.Fatal(e)
				}
				t.Logf("native %s %s %dx%d (%d bytes)", surface, theme, got.PixelWidth, got.PixelHeight, len(got.PNG))
			}
		}
	}
}
