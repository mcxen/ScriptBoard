package main

import "github.com/egoist/mygo/ui"

// contextMenuSignal returns a persistent MyGo signal for a right-click menu
// keyed by id. The signal lives on app (not inside a ui.Dynamic that rebuilds
// on a.bump()), so pairing it with a ContextMenuBase mounted in a stable owner
// keeps the menu open at its pointer position across background refreshes.
func (a *app) contextMenuSignal(id string) *ui.Signal[bool] {
	sig, ok := a.ctxMenuSigs[id]
	if !ok {
		sig = ui.NewSignal(false)
		a.ctxMenuSigs[id] = sig
	}
	return sig
}
