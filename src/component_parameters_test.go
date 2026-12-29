package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// This fixture creates an empty store and mounts only the two parameter
// adapters: no seeded marketplace components, scheduler, native tray or I/O providers.
func TestComponentParameterFormsPersistEachEditAndCoalesceData(t *testing.T) {
	for _, kind := range []string{"js", "bar"} {
		t.Run(kind, func(t *testing.T) {
			st, err := store.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			sc := store.Script{ID: "local-form", Name: "Local form", Source: "local definition"}
			if kind == "bar" {
				sc.Kind = store.KindBar
			}
			if err = st.SaveScript(sc); err != nil {
				t.Fatal(err)
			}
			a := &app{store: st, set: st.Settings(), draft: sc, editorBase: sc}
			var callbacks []func()
			var cancels int
			a.scheduleParamIdle = func(done func()) func() { callbacks = append(callbacks, done); return func() { cancels++ } }
			m := engine.Meta{Vars: []engine.Var{{Key: "office", Label: "Office", Placeholder: "Local input"}}}
			sp := bar.Spec{Inputs: []bar.InputSpec{{Name: "office", Type: "string", Label: "Office"}}}
			tt := ui.NewTester(func() {
				if kind == "js" {
					a.varRow(sc, m)
				} else {
					a.barInputsSection(pal(), sc.ID, sp)
				}
			}, 440, 260)
			settle(tt)
			if err := tt.Focus(parameterControlLabel("Office")); err != nil {
				t.Fatal(err)
			}
			sig := a.ensureRev()
			if kind == "bar" {
				sig = a.ensureBarItemRev(sc.ID)
			}
			start := sig.Peek()
			for i, r := range "west" {
				tt.Type(string(r))
				tt.Frame()
				fresh, e := store.Open(filepath.Dir(st.Path()))
				if e != nil {
					t.Fatal(e)
				}
				if got := fresh.Settings().Config(sc).Params["office"]; got != "west"[:i+1] {
					t.Fatalf("disk after key %d = %q", i, got)
				}
				if got := a.runtimeParams(sc.ID)["office"]; got != "" {
					t.Fatalf("partial data %q escaped while typing", got)
				}
				if a.draftDirty() {
					t.Fatal("typing parameters dirtied source")
				}
			}
			if len(callbacks) != 4 || sig.Peek() != start {
				t.Fatalf("scheduled=%d premature revisions=%d", len(callbacks), sig.Peek()-start)
			}
			// A previously posted timer can still be delivered after cancellation.
			for _, f := range callbacks {
				f()
			}
			if cancels < 3 || sig.Peek() != start+1 || a.runtimeParams(sc.ID)["office"] != "west" {
				t.Fatalf("cancels=%d dataUpdates=%d runtime=%q", cancels, sig.Peek()-start, a.runtimeParams(sc.ID)["office"])
			}
			// No further focus acquisition. A background redraw and another edit
			// must reach the same field, and Return only flushes, never saves source.
			a.bump()
			tt.Frame()
			tt.Type("!")
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			settle(tt)
			if got := a.runtimeParams(sc.ID)["office"]; got != "west!" {
				t.Fatalf("lost focused edit, got %q", got)
			}
			got, _ := st.Script(sc.ID)
			if got.Source != sc.Source {
				t.Fatal("parameter form rewrote the source")
			}
		})
	}
}
