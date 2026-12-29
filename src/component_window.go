package main

import (
	"fmt"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// componentWindowRequest describes a host presentation, not a data provider.
// Width/appearance/surface belong to a window; none is a data cache key.
// Native windows, embedded previews, and headless tests use this same contract.
type componentWindowRequest struct {
	Interactive bool   // native window requires a mounted action target, not a hibernated snapshot
	Surface     string // home, menubar, panel, desktop, dock, detail
	Theme       int    // .bar presentation, default barThemeAuto
}
type componentWindowModel struct {
	ComponentID, Surface, DataKey string
	Meta                          engine.Meta
	Dimensions                    []int
	Values                        map[string]float64
	Run                           *runState
	BarSpec                       bar.Spec
	BarTheme                      barui.Theme
	BarSnapshot                   bar.Snapshot
	BarInstance                   *bar.Instance
	Err                           error
}

// presentComponent binds a window to the saved component's existing shared
// data. Source-edit previews, unlike a saved component's presentation, may be
// deliberately isolated. Never derive a runtime ID from a window or surface.
func (a *app) presentComponent(sc store.Script, window componentWindowRequest) componentWindowModel {
	m := componentWindowModel{ComponentID: sc.ID, Surface: window.Surface, DataKey: sc.ID}
	if sc.IsBar() {
		if window.Interactive {
			_, _, e := a.ensureBarInstance(sc)
			if e != nil {
				m.Err = e
				return m
			}
		}
		m.BarSpec, m.BarTheme, m.BarSnapshot, m.Err = a.barSnapshotForTheme(sc, window.Theme)
		m.BarInstance = a.barInsts[sc.ID]
		return m
	}
	m.Meta, m.Err = a.metaOf(sc)
	m.Dimensions, m.Values = a.viewOf(sc.ID, m.Meta.Dims)
	if !a.componentConfig(sc).Enabled {
		m.Err = fmt.Errorf("%s", tr("已停用"))
	}
	if m.Err != nil {
		m.Run = &runState{err: m.Err}
		return m
	}
	m.DataKey = a.runKeyOf(sc.ID, sc, m.Meta, m.Values)
	m.Run = a.ensure(m.DataKey, sc, m.Values)
	a.watchLive(sc.ID, m.Meta)
	return m
}
