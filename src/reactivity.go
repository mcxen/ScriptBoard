package main

import (
	"github.com/egoist/mygo/ui"
)

// Global reactive signals mirrored from the atomic globals in skin.go and
// i18n.go so appearance, skin, and language changes propagate cleanly to all
// retained MyGo 1.0 views and tests.
var (
	skinSig      = ui.NewSignal(skinDefault)
	themeModeSig = ui.NewSignal(themeSystem)
	langSig      = ui.NewSignal(langZH)
)

// ensureRev returns the app's main reactive revision signal, initializing it
// lazily for zero-value test structs that did not go through newApp.
func (a *app) ensureRev() *ui.Signal[uint64] {
	if a.rev == nil {
		sig := ui.NewSignal(uint64(0))
		a.headlessMu.Lock()
		a.rev = sig
		a.headlessMu.Unlock()
	}
	if !a.revMounted.Swap(true) && a.win == nil && onHeadlessMount != nil {
		onHeadlessMount(a)
	}
	return a.rev
}

// bump notifies reactive views that app state changed. Call from event
// handlers, c.Post / win.Update callbacks, and tests—never from a view body.
func (a *app) bump() {
	if a == nil || a.rev == nil {
		return
	}
	a.rev.Set(a.rev.Peek() + 1)
}

// ensureBarRev returns the revision signal of the .bar surfaces, kept apart
// from the app's so a component's own refresh wakes its panel and nothing
// else.
func (a *app) ensureBarRev() *ui.Signal[uint64] {
	if a.barRev == nil {
		a.headlessMu.Lock()
		if a.barRev == nil {
			a.barRev = ui.NewSignal(uint64(0))
		}
		a.headlessMu.Unlock()
	}
	return a.barRev
}

// bumpBar notifies the .bar surfaces that a component's snapshot changed.
func (a *app) bumpBar() {
	if a == nil {
		return
	}
	sig := a.ensureBarRev()
	sig.Set(sig.Peek() + 1)
}

// trackUI subscribes the current reactive binding (such as ui.Dynamic) to app
// state revisions as well as global skin, appearance, and language changes.
func (a *app) trackUI() {
	_ = a.ensureRev().Get()
	_ = skinSig.Get()
	_ = themeModeSig.Get()
	_ = langSig.Get()
}

// trackBarUI subscribes a .bar surface to its component's revisions as well as
// the app's: bar updates wake it without waking the main window.
func (a *app) trackBarUI() {
	_ = a.ensureBarRev().Get()
	a.trackUI()
}

// bindOpenSig binds a legacy *bool open flag to a *ui.Signal[bool] for MyGo 1.0
// overlays (DialogBase, Popover, PopoverBase, mobile.Sheet, mobile.Drawer).
// When the overlay dismisses itself via Escape or an outside press, *open is
// cleared and onClose runs inside ui.Watch's untracked apply phase.
func bindOpenSig(open *bool, onClose func()) *ui.Signal[bool] {
	initVal := false
	if open != nil {
		initVal = *open
	}
	sig := ui.NewSignal(initVal)
	first := true
	ui.Watch(sig.Get, func(v, prev bool) {
		if first {
			first = false
			return
		}
		if prev && !v && open != nil && *open {
			*open = false
			if onClose != nil {
				onClose()
			}
		}
	})
	ui.OnCleanup(func() {
		if open != nil && *open && !sig.Peek() {
			*open = false
		}
	})
	return sig
}

// bindBoolSig binds a legacy *bool state flag bidirectionally to a *ui.Signal[bool]
// (for CollapsibleBase, ContextMenuBase, etc. where the widget opens and closes itself).
func bindBoolSig(v *bool, onChange func()) *ui.Signal[bool] {
	initVal := false
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	first := true
	ui.Watch(sig.Get, func(cur, prev bool) {
		if first {
			first = false
			return
		}
		if cur != prev {
			if v != nil {
				*v = cur
			}
			if onChange != nil {
				onChange()
			}
		}
	})
	return sig
}

// bindFloat32Sig binds a legacy *float32 value to a *ui.Signal[float32] (for Split / SplitPercent).
func bindFloat32Sig(v *float32, onChange func()) *ui.Signal[float32] {
	var initVal float32
	if v != nil {
		initVal = *v
	}
	sig := ui.NewSignal(initVal)
	first := true
	ui.Watch(sig.Get, func(cur, prev float32) {
		if first {
			first = false
			return
		}
		if cur != prev {
			if v != nil {
				*v = cur
			}
			if onChange != nil {
				onChange()
			}
		}
	})
	return sig
}

// ensureBoolSig lazily allocates a *ui.Signal[bool] for zero-value test structs.
func ensureBoolSig(slot **ui.Signal[bool]) *ui.Signal[bool] {
	if *slot == nil {
		*slot = ui.NewSignal(false)
	}
	return *slot
}

// callAll invokes every non-nil callback in fns.
func callAll(fns []func()) {
	for _, fn := range fns {
		if fn != nil {
			fn()
		}
	}
}
