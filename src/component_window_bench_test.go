package main

import (
	"testing"
	"time"

	"scriptboard/src/internal/store"
)

// One offline component, no bundled widgets or external providers. Cold
// includes metadata/VM evaluation; warm binds six different viewports to
// the existing result. This is not first paint, app startup, or device FPS.
func BenchmarkComponentSixWindowBindings(b *testing.B) {
	for _, cold := range []bool{true, false} {
		name := "warm"
		if cold {
			name = "cold"
		}
		b.Run(name, func(b *testing.B) {
			st, e := store.Open(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			sc := store.Script{ID: "benchmark-only", Name: "Benchmark", Source: `export function meta(){return {name:"Offline",menubar:true,sources:{}}} export function render(){return {big:"42",title:"One local result"}}`}
			if e = st.SaveScript(sc); e != nil {
				b.Fatal(e)
			}
			settings := st.Settings()
			settings.Offline = true
			if e = st.SetSettings(settings); e != nil {
				b.Fatal(e)
			}
			a := &app{store: st, set: st.Settings(), now: time.Now, metas: map[string]metaEntry{}, runs: map[string]*runState{}}
			views := [...]string{"home", "panel", "detail", "desktop", "dock", "menubar"}
			bind := func() {
				var first *runState
				for _, v := range views {
					m := a.presentComponent(sc, componentWindowRequest{Surface: v})
					if m.Err != nil || m.Run == nil || m.Run.err != nil || m.Run.res.Big != "42" {
						b.Fatalf("incomplete local result: %s %+v", v, m.Err)
					}
					if first == nil {
						first = m.Run
					} else if first != m.Run {
						b.Fatal("a new surface started a second execution")
					}
				}
			}
			if !cold {
				bind()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if cold {
					delete(a.metas, sc.ID)
					delete(a.runs, sc.ID)
				}
				bind()
			}
		})
	}
}
