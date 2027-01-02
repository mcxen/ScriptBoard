package store

import (
	"cmp"
	"maps"
	"slices"

	"scriptboard/src/internal/sba"
)

// ComponentConfig is the single persisted model for an installed component.
// Turning the component off pauses its surfaces without destroying their choices.
type ComponentConfig struct {
	Enabled bool              `json:"enabled"`
	Params  map[string]string `json:"params,omitempty"`
	Home    HomeSurface       `json:"home"`
	MenuBar MenuSurface       `json:"menuBar"`
	Desktop *DesktopSurface   `json:"desktop,omitempty"`
	Dock    DockSurface       `json:"dock"`
}
type HomeSurface struct {
	Visible      bool                         `json:"visible"` // overview; a custom view can contain an overview-hidden component
	Views        map[string]HomeViewPlacement `json:"views,omitempty"`
	Size         *int                         `json:"size,omitempty"` // zero is a valid explicit legacy preset
	Box          *CardBox                     `json:"box,omitempty"`
	Order        int                          `json:"order,omitempty"` // 1-based, zero = automatic
	Style        string                       `json:"style,omitempty"`
	LegendHidden bool                         `json:"legendHidden,omitempty"`
}
type HomeViewPlacement struct {
	Position int                `json:"position,omitempty"` // 1-based membership + position in a custom view
	Order    int                `json:"order,omitempty"`
	Boxes    map[string]CardBox `json:"boxes,omitempty"`
}
type MenuSurface struct {
	DesktopControl string `json:"desktopControl,omitempty"`

	Visible bool   `json:"visible"`
	Mode    string `json:"mode,omitempty"`
	Display string `json:"display,omitempty"`
	Order   int    `json:"order,omitempty"`
}
type DockSurface struct {
	Slot string `json:"slot,omitempty"`
	// Earlier releases allowed multiple dock edges. Keep all visible until the
	// user explicitly chooses a single edge in the new inspector.
	AdditionalSlots []string `json:"additionalSlots,omitempty"`
	Shortcut        bool     `json:"shortcut,omitempty"`
	ShortcutKey     string   `json:"shortcutKey,omitempty"`
}

func (d DockSurface) hasSlot(s string) bool {
	return d.Slot == s || slices.Contains(d.AdditionalSlots, s)
}
func (d *DockSurface) setSlots(pl BarPlacement) {
	var slots []string
	for _, slot := range []struct {
		s  string
		on bool
	}{{"left", pl.LeftSidebar}, {"right", pl.RightSidebar}, {"bottom", pl.BottomBar}} {
		if slot.on {
			slots = append(slots, slot.s)
		}
	}
	d.Slot, d.AdditionalSlots = "", nil
	if len(slots) > 0 {
		d.Slot = slots[0]
		d.AdditionalSlots = slots[1:]
	}
}

type DesktopSurface struct {
	Visible       bool    `json:"visible"`
	Width         int     `json:"width,omitempty"`         // DIPs (200..960); 0 uses component default
	Height        int     `json:"height,omitempty"`        // DIPs (110..840); 0 uses component default
	X             int     `json:"x,omitempty"`             // screen X in DIPs
	Y             int     `json:"y,omitempty"`             // screen Y in DIPs
	HasXY         bool    `json:"hasXY,omitempty"`         // true once positioned explicitly
	AlwaysOnTop   bool    `json:"alwaysOnTop"`             // float above regular app windows
	Panel         bool    `json:"panel,omitempty"`         // non-activating floating panel across Spaces/fullscreen
	AllWorkspaces bool    `json:"allWorkspaces,omitempty"` // follow across macOS Spaces / Linux workspaces
	ClickThrough  bool    `json:"clickThrough,omitempty"`  // IgnoreMouseEvents pass-through mode
	Material      string  `json:"material,omitempty"`      // "paper" (default), "vibrancy", or "glass"
	Opacity       float64 `json:"opacity,omitempty"`       // 0.35..1.0 (0 means 1.0)
	Locked        bool    `json:"locked,omitempty"`        // disable window dragging when true
	Display       string  `json:"display,omitempty"`       // ""/"primary", "internal", or "external"
}

func desktopSurface(w DesktopWidget) *DesktopSurface {
	return &DesktopSurface{Visible: w.Enabled, Width: w.Width, Height: w.Height, X: w.X, Y: w.Y, HasXY: w.HasXY, AlwaysOnTop: w.AlwaysOnTop, Panel: w.Panel, AllWorkspaces: w.AllWorkspaces, ClickThrough: w.ClickThrough, Material: w.Material, Opacity: w.Opacity, Locked: w.Locked, Display: w.Display}
}
func (d DesktopSurface) Widget() DesktopWidget {
	return DesktopWidget{Enabled: d.Visible, Width: d.Width, Height: d.Height, X: d.X, Y: d.Y, HasXY: d.HasXY, AlwaysOnTop: d.AlwaysOnTop, Panel: d.Panel, AllWorkspaces: d.AllWorkspaces, ClickThrough: d.ClickThrough, Material: d.Material, Opacity: d.Opacity, Locked: d.Locked, Display: d.Display}
}
func defaultConfig(sc Script) ComponentConfig {
	c := ComponentConfig{Enabled: true, Home: HomeSurface{Visible: sc.Home}, Dock: DockSurface{ShortcutKey: "Alt+W"}}
	if sc.IsBar() {
		c.MenuBar.Visible = sc.SBAWindows.Allows("menuBar") && (!sba.IsModule(sc.Source) || !sc.SBAWindows.Allows("home"))
		c.MenuBar.Mode = "panel"
		if !sc.SBAWindows.Allows("panel") {
			c.MenuBar.Mode = "menu"
		}
	}
	return c
}
func (s Settings) Config(sc Script) ComponentConfig {
	if c, ok := s.Components[sc.ID]; ok {
		return c
	}
	return defaultConfig(sc)
}
func (c ComponentConfig) clone() ComponentConfig {
	c.Params = maps.Clone(c.Params)
	c.Home.Views = maps.Clone(c.Home.Views)
	for id, v := range c.Home.Views {
		v.Boxes = maps.Clone(v.Boxes)
		c.Home.Views[id] = v
	}
	if c.Home.Size != nil {
		v := *c.Home.Size
		c.Home.Size = &v
	}
	if c.Home.Box != nil {
		v := *c.Home.Box
		c.Home.Box = &v
	}
	if c.Desktop != nil {
		v := *c.Desktop
		c.Desktop = &v
	}
	c.Dock.AdditionalSlots = slices.Clone(c.Dock.AdditionalSlots)
	return c
}
func (s *Settings) put(id string, c ComponentConfig) {
	s.Components = maps.Clone(s.Components)
	if s.Components == nil {
		s.Components = map[string]ComponentConfig{}
	}
	s.Components[id] = c
	s.componentChanges = maps.Clone(s.componentChanges)
	if s.componentChanges == nil {
		s.componentChanges = map[string]bool{}
	}
	s.componentChanges[id] = true
}
func (s *Settings) ensureConfig(sc Script) {
	if _, ok := s.Components[sc.ID]; !ok {
		s.put(sc.ID, defaultConfig(sc))
	}
}

// UpdateComponent is copy-on-write down to every child map; a failed commit
// or an unrelated settings snapshot cannot mutate an existing reader.
func (s *Settings) UpdateComponent(sc Script, edit func(*ComponentConfig)) {
	if sc.ID == "" {
		return
	}
	c := s.Config(sc).clone()
	edit(&c)
	s.put(sc.ID, c)
}
func (s Settings) mergeComponents(current Settings) Settings {
	all := current.Components
	if len(s.componentChanges) > 0 {
		all = maps.Clone(all)
		if all == nil {
			all = map[string]ComponentConfig{}
		}
		for id := range s.componentChanges {
			if c, ok := s.Components[id]; ok {
				all[id] = c
			} else {
				delete(all, id)
			}
		}
	}
	s.Components = all
	s.componentChanges = nil
	return s
}
func (s *Store) projectScript(sc Script) Script {
	sc = sc.own()
	sc.Home = s.f.Settings.Config(sc).Home.Visible
	return sc
}
func (s Settings) ParamsFor(id string) map[string]string { return s.Components[id].Params }
func (s *Settings) SetParam(sc Script, key, val string) {
	s.UpdateComponent(sc, func(c *ComponentConfig) {
		if c.Params == nil {
			c.Params = map[string]string{}
		}
		c.Params[key] = val
	})
}
func (s Settings) DesktopFor(id string) (DesktopWidget, bool) {
	d := s.Components[id].Desktop
	if d == nil {
		return DesktopWidget{}, false
	}
	return d.Widget(), true
}
func (s *Settings) SetDesktop(sc Script, w DesktopWidget) {
	s.UpdateComponent(sc, func(c *ComponentConfig) { c.Desktop = desktopSurface(w) })
}

type rankedID struct {
	id   string
	rank int
}

func byRank(rs []rankedID) []string {
	slices.SortFunc(rs, func(a, b rankedID) int {
		if n := cmp.Compare(a.rank, b.rank); n != 0 {
			return n
		}
		return cmp.Compare(a.id, b.id)
	})
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.id)
	}
	return out
}
func (s Settings) HomeOrder() []string {
	var ranks []rankedID
	for id, c := range s.Components {
		if c.Home.Order > 0 {
			ranks = append(ranks, rankedID{id, c.Home.Order})
		}
	}
	return byRank(ranks)
}
func (s *Settings) SetHomeOrder(ids []string) {
	ranks := map[string]int{}
	for i, id := range ids {
		ranks[id] = i + 1
	}
	for id, c := range s.Components {
		if c.Home.Order != ranks[id] {
			c.Home.Order = ranks[id]
			s.put(id, c)
		}
		delete(ranks, id)
	}
	for id, r := range ranks {
		c := defaultConfig(Script{ID: id})
		c.Home.Order = r
		s.put(id, c)
	}
}

// MenuIDs returns all selected menu components, across source formats. The
// master switch is intentionally not a filter; temporarily paused items keep
// their place. The caller applies effective platform/capability checks.
func (s Settings) MenuIDs() []string {
	var ranks []rankedID
	for id, c := range s.Components {
		if c.MenuBar.Visible {
			n := c.MenuBar.Order
			if n == 0 {
				n = int(^uint(0) >> 1)
			}
			ranks = append(ranks, rankedID{id, n})
		}
	}
	return byRank(ranks)
}
func (s *Settings) SetMenuOrder(ids []string) {
	for i, id := range ids {
		if c, ok := s.Components[id]; ok && c.MenuBar.Order != i+1 {
			c.MenuBar.Order = i + 1
			s.put(id, c)
		}
	}
}

func (s Settings) ViewLayout(v HomeView) HomeView {
	v.Scripts, v.Order, v.SizeBoxes = nil, nil, nil
	var members, order []rankedID
	for id, c := range s.Components {
		x, ok := c.Home.Views[v.ID]
		if !ok {
			continue
		}
		if x.Position > 0 {
			members = append(members, rankedID{id, x.Position})
		}
		if x.Order > 0 {
			order = append(order, rankedID{id, x.Order})
		}
		for p, b := range x.Boxes {
			if v.SizeBoxes == nil {
				v.SizeBoxes = map[string]map[string]CardBox{}
			}
			if v.SizeBoxes[p] == nil {
				v.SizeBoxes[p] = map[string]CardBox{}
			}
			v.SizeBoxes[p][id] = b
		}
	}
	v.Scripts, v.Order = byRank(members), byRank(order)
	return v
}
func (s *Settings) SetViewLayout(v HomeView) {
	entries := map[string]HomeViewPlacement{}
	for i, id := range v.Scripts {
		x := entries[id]
		if x.Position == 0 {
			x.Position = i + 1
		}
		entries[id] = x
	}
	for i, id := range v.Order {
		x := entries[id]
		if x.Order == 0 {
			x.Order = i + 1
		}
		entries[id] = x
	}
	for p, boxes := range v.SizeBoxes {
		for id, b := range boxes {
			x := entries[id]
			if x.Boxes == nil {
				x.Boxes = map[string]CardBox{}
			}
			x.Boxes[p] = b
			entries[id] = x
		}
	}
	for id, c := range s.Components {
		old, has := c.Home.Views[v.ID]
		x, keep := entries[id]
		if !has && !keep {
			continue
		}
		delete(entries, id)
		if has && keep && old.Position == x.Position && old.Order == x.Order && maps.Equal(old.Boxes, x.Boxes) {
			continue
		}
		c.Home.Views = maps.Clone(c.Home.Views)
		if keep {
			if c.Home.Views == nil {
				c.Home.Views = map[string]HomeViewPlacement{}
			}
			c.Home.Views[v.ID] = x
		} else {
			delete(c.Home.Views, v.ID)
		}
		s.put(id, c)
	}
	for id, x := range entries {
		c := defaultConfig(Script{ID: id})
		c.Home.Views = map[string]HomeViewPlacement{v.ID: x}
		s.put(id, c)
	}
	v.Scripts, v.Order, v.SizeBoxes = nil, nil, nil
	s.HomeViews = slices.Clone(s.HomeViews)
	if i := slices.IndexFunc(s.HomeViews, func(x HomeView) bool { return x.ID == v.ID }); i >= 0 {
		s.HomeViews[i] = v
	} else {
		s.HomeViews = append(s.HomeViews, v)
	}
}
func (s *Settings) RemoveViewLayout(id string) {
	for cid, c := range s.Components {
		if _, ok := c.Home.Views[id]; ok {
			c.Home.Views = maps.Clone(c.Home.Views)
			delete(c.Home.Views, id)
			s.put(cid, c)
		}
	}
}

// migrateComponents reads legacy JSON once. Canonical entries take precedence
// over all stale mirrors (including explicit false, zero size, and empty params).
type legacyComponentSettings struct {
	// CardSizes is the size of each home card that is not the default: 0
	// small, 1 medium, 2 large, by script ID.
	CardSizes map[string]int `json:"cardSizes,omitempty"`
	// CardBoxes is where each home card sits and how big it is, by script ID:
	// set by dragging in edit mode or by the size menu. A card without one
	// takes the size of CardSizes.
	CardBoxes map[string]CardBox `json:"cardBoxes,omitempty"`
	// CardOrder is the order the home cards were arranged in; cards not in it
	// follow in the order of the scripts.
	CardOrder []string `json:"cardOrder,omitempty"`
	// LegendHidden are the home cards whose legend the user hid, by script ID.
	LegendHidden map[string]bool `json:"legendHidden,omitempty"`
	// CardStyles keeps the user-chosen chart style or swapped component view
	// (such as "grid", "neon", or "view:progressRing"), by script ID.
	CardStyles map[string]string `json:"cardStyles,omitempty"`
	// MenuBar are the cards the user put in the menu bar, by script ID, in the
	// order they were added. Only a script that asks for the menu bar can be
	// here.
	MenuBar []string `json:"menuBar,omitempty"`
	// ScriptVars are the values the user chose for a script's variables, by
	// script ID and then variable key.
	ScriptVars map[string]map[string]string `json:"scriptVars,omitempty"`
	// BarPlacements holds per-.bar-component enablement and display placements.
	BarPlacements map[string]BarPlacement `json:"barPlacements,omitempty"`
	// DesktopWidgets holds per-component floating desktop widget window configs,
	// keyed by script, data table, .bar, or plugin ID.
	DesktopWidgets map[string]DesktopWidget `json:"desktopWidgets,omitempty"`
}

func (f *file) migrateComponents(old legacyComponentSettings) bool {
	st := &f.Settings
	seeds := map[string]Script{}
	changed := old.MenuBar != nil || old.BarPlacements != nil || old.DesktopWidgets != nil || old.ScriptVars != nil || old.CardSizes != nil || old.CardBoxes != nil || old.CardOrder != nil || old.CardStyles != nil || old.LegendHidden != nil
	for i, sc := range f.Scripts {
		seeds[sc.ID] = sc
		if _, ok := st.Components[sc.ID]; !ok || sc.Home {
			changed = true
		}
		f.Scripts[i].Home = false
	}
	for _, v := range st.HomeViews {
		if len(v.Scripts)+len(v.Order)+len(v.SizeBoxes) > 0 {
			changed = true
		}
	}
	if !changed {
		return false
	}
	// Build once in private memory; migration stays linear in installed widgets
	// and memberships, including large libraries with many dashboard views.
	configs := map[string]ComponentConfig{}
	config := func(id string) ComponentConfig {
		if c, ok := configs[id]; ok {
			return c
		}
		sc := seeds[id]
		sc.ID = id
		return defaultConfig(sc)
	}
	for id, sc := range seeds {
		configs[id] = defaultConfig(sc)
	}
	for id, p := range old.BarPlacements {
		c := config(id)
		c.MenuBar.Mode, c.MenuBar.Display = p.MenuBarMode, p.Display
		if seeds[id].IsBar() {
			c.Enabled, c.MenuBar.Visible = p.Enabled, p.MenuBar
			if c.MenuBar.Mode == "" {
				c.MenuBar.Mode = "panel"
			}
		}
		c.Dock.setSlots(p)
		c.Dock.Shortcut, c.Dock.ShortcutKey = p.Shortcut, p.ShortcutKey
		configs[id] = c
	}
	for i, id := range old.MenuBar {
		c := config(id)
		if !seeds[id].IsBar() {
			c.MenuBar.Visible = true
		}
		if c.MenuBar.Order == 0 {
			c.MenuBar.Order = i + 1
		}
		configs[id] = c
	}
	rank := len(old.MenuBar) + 1
	for _, sc := range f.Scripts {
		c := configs[sc.ID]
		if c.MenuBar.Visible && c.MenuBar.Order == 0 {
			c.MenuBar.Order = rank
			rank++
			configs[sc.ID] = c
		}
	}
	for id, m := range old.ScriptVars {
		c := config(id)
		c.Params = m
		configs[id] = c
	}
	for id, w := range old.DesktopWidgets {
		c := config(id)
		c.Desktop = desktopSurface(w)
		configs[id] = c
	}
	for id, n := range old.CardSizes {
		c := config(id)
		c.Home.Size = &n
		configs[id] = c
	}
	for id, b := range old.CardBoxes {
		c := config(id)
		c.Home.Box = &b
		configs[id] = c
	}
	for i, id := range old.CardOrder {
		c := config(id)
		if c.Home.Order == 0 {
			c.Home.Order = i + 1
		}
		configs[id] = c
	}
	for id, style := range old.CardStyles {
		c := config(id)
		c.Home.Style = style
		configs[id] = c
	}
	for id, h := range old.LegendHidden {
		c := config(id)
		c.Home.LegendHidden = h
		configs[id] = c
	}
	for i, v := range st.HomeViews {
		fold := func(id string, fn func(*HomeViewPlacement)) {
			c := config(id)
			if c.Home.Views == nil {
				c.Home.Views = map[string]HomeViewPlacement{}
			}
			x := c.Home.Views[v.ID]
			fn(&x)
			c.Home.Views[v.ID] = x
			configs[id] = c
		}
		for i, id := range v.Scripts {
			fold(id, func(x *HomeViewPlacement) {
				if x.Position == 0 {
					x.Position = i + 1
				}
			})
		}
		for i, id := range v.Order {
			fold(id, func(x *HomeViewPlacement) {
				if x.Order == 0 {
					x.Order = i + 1
				}
			})
		}
		for preset, boxes := range v.SizeBoxes {
			for id, b := range boxes {
				fold(id, func(x *HomeViewPlacement) {
					if x.Boxes == nil {
						x.Boxes = map[string]CardBox{}
					}
					x.Boxes[preset] = b
				})
			}
		}
		st.HomeViews[i].Scripts, st.HomeViews[i].Order, st.HomeViews[i].SizeBoxes = nil, nil, nil
	}
	for id, c := range st.Components {
		configs[id] = c
	} // Explicit canonical false or zero wins.
	st.Components = configs
	return true
}
