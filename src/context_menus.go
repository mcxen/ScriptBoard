package main

import "github.com/egoist/mygo/ui"

// contextMenuSignal returns a persistent MyGo signal for a right-click menu
// keyed by id. The signal lives on app (not inside a ui.Dynamic that rebuilds
// on a.bump()), so pairing it with a ContextMenuBase mounted in a stable owner
// keeps the menu open at its pointer position across background refreshes.
// Opening one context menu closes any other open one, matching MyGo's own
// menuTrigger exclusivity. The signal also mirrors its value to legacy so
// non-reactive UI checks stay in sync.
func (a *app) contextMenuSignal(id string, legacy *bool) *ui.Signal[bool] {
	if a.ctxMenuSigs == nil {
		a.ctxMenuSigs = map[string]*ui.Signal[bool]{}
	}
	sig, ok := a.ctxMenuSigs[id]
	if !ok {
		initVal := legacy != nil && *legacy
		sig = ui.NewSignal(initVal)
		a.ctxMenuSigs[id] = sig
	}
	if legacy != nil {
		*legacy = sig.Peek()
	}
	ui.Watch(sig.Get, func(cur, prev bool) {
		if cur == prev {
			return
		}
		if cur {
			for otherID, otherSig := range a.ctxMenuSigs {
				if otherID != id && otherSig.Peek() {
					otherSig.Set(false)
				}
			}
			if legacy != nil {
				*legacy = true
			}
		} else {
			if legacy != nil {
				*legacy = false
			}
			a.bump()
		}
	})
	return sig
}
