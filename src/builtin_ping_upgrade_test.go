package main

import (
	"os"
	"strings"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

func TestBuiltinPingV120AutoUpgrade(t *testing.T) {
	v120Bytes, err := os.ReadFile("testdata/legacy/sb-ping-1.2.0.bar")
	if err != nil {
		t.Fatal(err)
	}
	v120 := string(v120Bytes)
	a := newTestApp(t, "sb-ping")
	sc, ok := a.store.Script("sb-ping")
	if !ok {
		t.Fatal("missing sb-ping")
	}
	sc.Origin = store.OriginBuiltin
	sc.Source = v120
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinBars(); err != nil {
		t.Fatal(err)
	}
	got, _ := a.store.Script("sb-ping")
	if got.Source != bar.BuiltinPingBar || !strings.Contains(got.Source, `version="1.3.0"`) || got.SBAPackage == "" {
		t.Fatal("shipped sb-ping v1.2.0 was not auto-upgraded to v1.3.0 SBA")
	}

	// User-edited v1.2.0 copy stays untouched.
	edited := strings.Replace(v120, `title="Ping Monitor"`, `title="Custom Ping"`, 1)
	sc.Source = edited
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinBars(); err != nil {
		t.Fatal(err)
	}
	got, _ = a.store.Script("sb-ping")
	if got.Source != edited {
		t.Fatal("user-edited sb-ping was overwritten")
	}
}
