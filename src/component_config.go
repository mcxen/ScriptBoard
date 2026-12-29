package main

import (
	"cmp"
	"scriptboard/src/internal/store"
	"slices"
)

func (a *app) componentConfig(sc store.Script) store.ComponentConfig {
	if c, ok := a.set.Components[sc.ID]; ok {
		return c
	}
	// An import/seed can add a component to the store before the UI next
	// commits a preference. Its installed defaults are already authoritative.
	if a.store != nil {
		if c, ok := a.store.Settings().Components[sc.ID]; ok {
			return c
		}
	}
	return a.set.Config(sc)
}
func (a *app) configScript(id string) store.Script {
	if a.store != nil {
		if sc, ok := a.store.Script(id); ok {
			return sc
		}
	}
	if a.draft.ID == id {
		return a.draft
	}
	return store.Script{ID: id}
}

// commitSurfaceSettings synchronizes the working snapshot on both success
// and failure; retries never reuse previously dirtied entries.
func (a *app) commitSurfaceSettings(next store.Settings) bool {
	if a.store == nil {
		return false
	}
	err := a.store.SetSettings(next)
	a.set = a.store.Settings()
	if err != nil {
		a.pushToast(tr("保存失败：")+err.Error(), "", "error", "", nil)
		return false
	}
	return true
}
func (a *app) setComponentHome(sc store.Script, on bool) {
	if sc.ID == "" || a.componentConfig(sc).Home.Visible == on || on && !a.supportsCard(sc) {
		return
	}
	next := a.set
	if _, ok := next.Components[sc.ID]; !ok {
		base := a.componentConfig(sc)
		next.UpdateComponent(sc, func(c *store.ComponentConfig) { *c = base })
	}
	next.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Visible = on })
	if a.commitSurfaceSettings(next) {
		a.bump()
	}
}
func (a *app) setComponentEnabled(sc store.Script, on bool) {
	p := a.set.Placement(sc.ID, sc.IsBar())
	if p.Enabled == on {
		return
	}
	p.Enabled = on
	a.setBarPlacement(sc.ID, p)
	a.bump()
}
func (a *app) orderedMenuComponents() []store.Script {
	all := a.store.Scripts()
	out := make([]store.Script, 0, len(all))
	for _, sc := range all {
		if a.componentConfig(sc).MenuBar.Visible {
			out = append(out, sc)
		}
	}
	rank := func(sc store.Script) int {
		r := a.componentConfig(sc).MenuBar.Order
		if r == 0 {
			return int(^uint(0) >> 1)
		}
		return r
	}
	slices.SortStableFunc(out, func(a, b store.Script) int { return cmp.Compare(rank(a), rank(b)) })
	return out
}
func (a *app) moveMenuComponent(id string, delta int) {
	list := a.orderedMenuComponents()
	i := slices.IndexFunc(list, func(sc store.Script) bool { return sc.ID == id })
	if i < 0 || i+delta < 0 || i+delta >= len(list) || delta == 0 {
		return
	}
	entry := list[i]
	list = slices.Delete(list, i, i+1)
	list = slices.Insert(list, i+delta, entry)
	next := a.set
	for i, sc := range list {
		next.UpdateComponent(sc, func(c *store.ComponentConfig) { c.MenuBar.Order = i + 1 })
	}
	if !a.commitSurfaceSettings(next) {
		return
	}
	// Native trays have no reorder operation. Reinstall existing tray handles in
	// the chosen order only on an explicit reorder (never on normal refresh).
	if a.win != nil && !isMobile() {
		for id, tray := range a.bars {
			tray.Destroy()
			delete(a.bars, id)
			delete(a.barSig, id)
		}
		for id := range a.barTrays {
			a.removeBarTray(id)
		}
		a.syncMenuBar()
	}
	a.bump()
}
