package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sbadb"
	"scriptboard/src/internal/sbapreview"
)

type RhythmBenchResult struct {
	Name    string           `json:"name"`
	Bytes   int              `json:"bytes"`
	Backend string           `json:"backend"`
	Stages  map[string]Stats `json:"stages"`
}

type RhythmBenchReport struct {
	GOOS        string              `json:"goos"`
	GOARCH      string              `json:"goarch"`
	GoVersion   string              `json:"goVersion"`
	NumCPU      int                 `json:"numCPU"`
	GOMAXPROCS  int                 `json:"gomaxprocs"`
	Samples     int                 `json:"samples"`
	ThisPackage bool                `json:"exactDistributableInput"`
	Cases       []RhythmBenchResult `json:"cases"`
}

// Opt-in benchmark for the full actual, unmodified built-in Rhythm BAR. Its
// synthetic 31-day state never leaves t.TempDir. No app or OS window is started.
func TestRhythmPackageStartupBenchmark(t *testing.T) {
	if os.Getenv("SB_RHYTHM_BENCH") != "1" {
		t.Skip("set SB_RHYTHM_BENCH=1 to measure offline startup")
	}
	if err := sbadb.Available(); err != nil {
		t.Skipf("SQLite unavailable: %v", err)
	}
	const n = 40
	author, err := community.ReadSBADir(os.DirFS("../../../examples/sba/rhythm"))
	if err != nil {
		t.Fatal(err)
	}
	var raw []byte
	exact := os.Getenv("SB_RHYTHM_BENCH_PACKAGE") != ""
	if exact {
		raw, err = os.ReadFile(os.Getenv("SB_RHYTHM_BENCH_PACKAGE"))
	} else {
		raw, _, err = sbapreview.PackCompact(author)
	}
	if err != nil {
		t.Fatal(err)
	}
	b, err := community.OpenComponentPackage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if b.Detail.Source != bar.BuiltinRhythmBar || author.Detail.Source != bar.BuiltinRhythmBar || len(b.PreviewLight) == 0 || len(b.PreviewDark) == 0 || b.Detail.SBA == nil || b.Detail.SBA.Definition.Storage != "sqlite-kv.v1" {
		t.Fatal("not exact native Rhythm SQLite edition")
	}
	legacy := b
	legacy.Detail.SBA = nil
	legacy.Detail.Manifest.Kind = "bar"
	legacy.Detail.Manifest.File = "widget.bar"
	zipped, err := community.PackWidgetZip(legacy)
	if err != nil {
		t.Fatal(err)
	}
	old, err := community.OpenComponentPackage(zipped)
	if err != nil || old.Detail.Source != bar.BuiltinRhythmBar || !bytes.Equal(old.PreviewLight, b.PreviewLight) || !bytes.Equal(old.PreviewDark, b.PreviewDark) {
		t.Fatal("benchmark source or previews not equivalent", err)
	}

	now := time.Now()
	days := map[string]any{}
	for i := 0; i <= 30; i++ {
		w, stands := 1200+(i*300)%1500, 2+i%8
		ev := []any{}
		if i == 0 {
			w, stands = 1500, 4
			ev = []any{map[string]any{"k": "w", "a": 300, "t": now.Add(-2 * time.Minute).UnixMilli()}, map[string]any{"k": "s", "a": 1, "t": now.Add(-3 * time.Minute).UnixMilli()}}
		}
		days[now.AddDate(0, 0, -i).Format("2006-01-02")] = map[string]any{"w": w, "s": stands, "ev": ev}
	}
	record, err := json.Marshal(map[string]any{"v": 1, "days": days})
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{"rhythm_v1": string(record), "rhythm_range_v1": "30", "rhythm_view_v1": "curves", "rhythm_guide_v1": "overview"}
	seed := func(st *bar.KVStore) {
		t.Helper()
		for k, v := range values {
			if err := st.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir := t.TempDir()
	jsonPath, dbPath := filepath.Join(dir, "storage.json"), filepath.Join(dir, "data.sqlite3")
	jsonStore, err := bar.NewKVStore(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	seed(jsonStore)
	sqliteStore, err := bar.NewSQLiteKVStore(dbPath, jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range values {
		if got, _ := sqliteStore.Get(k); got != v {
			t.Fatal("migration changed synthetic input")
		}
	}

	cases := []struct {
		name             string
		data             []byte
		packaged, sqlite bool
	}{
		{"rhythm-bare-bar", []byte(bar.BuiltinRhythmBar), false, false},
		{"rhythm-legacy-zip", zipped, true, false},
		{"rhythm-sba-sqlite", raw, true, true},
	}
	for _, c := range cases {
		if err = os.WriteFile(filepath.Join(dir, c.name), c.data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	report := RhythmBenchReport{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, GoVersion: runtime.Version(), NumCPU: runtime.NumCPU(), GOMAXPROCS: runtime.GOMAXPROCS(0), Samples: n, ThisPackage: exact}

	inputs := map[string]string{"waterGoal": "2400", "standGoal": "8", "cup": "300"}
	measure := func(j int, persisted bool, s samples) {
		t.Helper()
		c := cases[j]
		var st *bar.KVStore
		if !persisted {
			st, err = bar.NewKVStore("")
			if err != nil {
				t.Fatal(err)
			}
			seed(st)
		}
		bar.ClearModuleCache()
		begin := time.Now()
		raw, err := os.ReadFile(filepath.Join(dir, c.name))
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		if c.packaged {
			r, e := community.OpenComponentPackage(raw)
			if e != nil {
				t.Fatal(e)
			}
			src = r.Detail.Source
		}
		readDone := time.Now()
		if src != bar.BuiltinRhythmBar {
			t.Fatal("source drift")
		}
		sp, err := bar.Parse(src)
		parseDone := time.Now()
		if err != nil {
			t.Fatal(err)
		}
		if persisted {
			if c.sqlite {
				st, err = bar.NewSQLiteKVStore(dbPath, jsonPath)
			} else {
				st, err = bar.NewKVStore(jsonPath)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		storageDone := time.Now()
		inst, err := bar.NewInstance(sp, bar.Options{Storage: st, Offline: true, Lang: "zh", Theme: "light", Inputs: inputs})
		end := time.Now()
		if err != nil {
			t.Fatal(err)
		}
		snap := inst.Snapshot()
		ok := snap.Tray != nil && snap.Tray.Title == "5/8 · 4/8" && snap.Panel != nil && snap.Detail != nil && snap.Detail.Type == "Split" &&
			strings.Contains(strings.Join(bar.CollectTexts(snap.Detail), "\n"), "1500 / 2400 ml · 4 / 8 次") && snap.Error == ""
		idle := inst.WaitIdle(3 * time.Second)
		inst.Close()
		if !ok || !idle {
			t.Fatalf("%s invalid first snapshot: %+v idle=%v", c.name, snap.Tray, idle)
		}
		s.add("read+decode", readDone.Sub(begin))
		s.add("bar-parse", parseDone.Sub(readDone))
		if persisted {
			s.add("existing-storage-open+read", storageDone.Sub(parseDone))
		}
		s.add("compile+VM+first-snapshot", end.Sub(storageDone))
		s.add("component-load-total", end.Sub(begin))
		if c.packaged {
			start := time.Now()
			data, e := os.ReadFile(filepath.Join(dir, c.name))
			if e != nil {
				t.Fatal(e)
			}
			listing, e := community.ReadPackagePresentation(data, false)
			elapsed := time.Since(start)
			if e != nil || listing.Detail.Manifest.ID != "sb-rhythm" {
				t.Fatalf("listing error: %v", e)
			}
			s.add("read+listing:no-images", elapsed)
		}
	}
	for _, persisted := range []bool{false, true} {
		times := make([]samples, len(cases))
		for j := range cases {
			measure(j, persisted, samples{})
			times[j] = samples{}
		}
		for i := 0; i < n; i++ {
			for offset := range cases {
				j := (i + offset) % len(cases)
				measure(j, persisted, times[j])
			}
		}
		for j, c := range cases {
			backend := "memory-seeded"
			if persisted {
				backend = "json-existing"
				if c.sqlite {
					backend = "sqlite-existing"
				}
			}
			st := map[string]Stats{}
			for k, v := range times[j] {
				st[k] = summary(v)
			}
			report.Cases = append(report.Cases, RhythmBenchResult{Name: c.name, Bytes: len(c.data), Backend: backend, Stages: st})
		}
	}
	out, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if path := os.Getenv("SB_RHYTHM_BENCH_OUT"); path != "" {
		if err = os.WriteFile(path, append(out, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("Rhythm startup result:\n%s", out)
}
