package store

import (
	"maps"
	"scriptboard/src/internal/engine"
)

// Placement is a value projection for existing host integrations, not another
// persisted model. Its Enabled switch is meaningful for every source format.
func (s Settings) Placement(id string, isBar bool) BarPlacement {
	sc := Script{ID: id}
	if isBar {
		sc.Kind = KindBar
	}
	c := s.Config(sc)
	return BarPlacement{Enabled: c.Enabled, MenuBar: c.MenuBar.Visible, MenuBarMode: c.MenuBar.Mode, DesktopControl: c.MenuBar.DesktopControl, Display: c.MenuBar.Display, LeftSidebar: c.Dock.hasSlot("left"), RightSidebar: c.Dock.hasSlot("right"), BottomBar: c.Dock.hasSlot("bottom"), Shortcut: c.Dock.Shortcut, ShortcutKey: c.Dock.ShortcutKey}
}
func (placement BarPlacement) ClickMode(menu *engine.MenuBar) string {
	switch placement.MenuBarMode {
	case "menu", "panel", "open":
		return placement.MenuBarMode
	}
	if menu != nil {
		switch menu.Click {
		case "panel", "open":
			return menu.Click
		}
	}
	return "menu"
}
func (s *Settings) SetPlacement(id string, isBar bool, p BarPlacement) {
	sc := Script{ID: id}
	if isBar {
		sc.Kind = KindBar
	}
	rank := 0
	for _, x := range s.Components {
		rank = max(rank, x.MenuBar.Order)
	}
	s.UpdateComponent(sc, func(c *ComponentConfig) {
		c.Enabled = p.Enabled
		c.MenuBar.Visible, c.MenuBar.Mode, c.MenuBar.Display = p.MenuBar, p.MenuBarMode, p.Display
		c.MenuBar.DesktopControl = p.DesktopControl
		if p.MenuBar && c.MenuBar.Order == 0 {
			c.MenuBar.Order = rank + 1
		}
		c.Dock.setSlots(p)
		c.Dock.Shortcut, c.Dock.ShortcutKey = p.Shortcut, p.ShortcutKey
	})
}
func (s *Settings) RemoveComponent(id string) {
	s.Components = maps.Clone(s.Components)
	delete(s.Components, id)
	s.componentChanges = maps.Clone(s.componentChanges)
	if s.componentChanges == nil {
		s.componentChanges = map[string]bool{}
	}
	s.componentChanges[id] = true
	s.Grants = withoutComponent(s.Grants, id)
}
func withoutComponent[Value any](entries map[string]Value, id string) map[string]Value {
	if _, ok := entries[id]; !ok {
		return entries
	}
	out := maps.Clone(entries)
	delete(out, id)
	return out
}
