package bar

import "github.com/MoeForge/moejs"

const DesktopAction = "toggle_desktop"

type desktopBinding struct {
	pinned   bool
	disabled bool
	change   func(bool)
}

func (ac *actionCollector) registerDesktop(isSwitch bool) string {
	binding := ac.desktop
	fn := ac.rt.Function(DesktopAction, 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		next := !binding.pinned
		if isSwitch {
			if len(args) != 1 || !args[0].IsBool() {
				return moejs.Bool(false), nil
			}
			next = args[0].AsBool()
		}
		if binding.change == nil {
			return moejs.Bool(false), nil
		}
		binding.change(next)
		return moejs.Bool(true), nil
	})
	id, _ := ac.register(fn.AsObject())
	return id
}

func (inst *Instance) SetDesktopState(pinned, supported bool) {
	inst.mu.Lock()
	if inst.closed || inst.desktop.pinned == pinned && inst.desktop.disabled == !supported {
		inst.mu.Unlock()
		return
	}
	inst.desktop.pinned = pinned
	inst.desktop.disabled = !supported
	inst.mu.Unlock()
	inst.requestRender()
}

func (inst *Instance) DesktopPinned() bool {
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return inst.desktop.pinned
}
