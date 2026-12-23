package store

import (
	"maps"
	"slices"

	"scriptboard/src/internal/engine"
)

func (settings Settings) Placement(id string, isBar bool) BarPlacement {
	placement, exists := settings.BarPlacements[id]
	if !exists {
		placement = BarPlacement{Enabled: true, MenuBar: isBar, ShortcutKey: "Alt+W"}
	}
	if !isBar {
		placement.MenuBar = slices.Contains(settings.MenuBar, id)
		placement.Enabled = true
	} else if placement.MenuBarMode == "" {
		placement.MenuBarMode = "panel"
	}
	return placement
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

func (settings *Settings) SetPlacement(id string, isBar bool, placement BarPlacement) {
	if !isBar {
		pinned := slices.Contains(settings.MenuBar, id)
		if placement.MenuBar && !pinned {
			settings.MenuBar = append(slices.Clone(settings.MenuBar), id)
		} else if !placement.MenuBar && pinned {
			settings.MenuBar = slices.DeleteFunc(slices.Clone(settings.MenuBar), func(entry string) bool { return entry == id })
		}
		placement.Enabled = true
		placement.MenuBar = false
	}
	settings.BarPlacements = maps.Clone(settings.BarPlacements)
	if settings.BarPlacements == nil {
		settings.BarPlacements = make(map[string]BarPlacement)
	}
	if !isBar && !placement.LeftSidebar && !placement.RightSidebar && !placement.BottomBar &&
		!placement.Shortcut && placement.Display == "" && placement.MenuBarMode == "" &&
		(placement.ShortcutKey == "" || placement.ShortcutKey == "Alt+W") {
		delete(settings.BarPlacements, id)
	} else {
		settings.BarPlacements[id] = placement
	}
}

func (settings *Settings) RemoveComponent(id string) {
	remove := func(ids []string) []string {
		return slices.DeleteFunc(slices.Clone(ids), func(entry string) bool { return entry == id })
	}
	settings.HomeViews = slices.Clone(settings.HomeViews)
	for index := range settings.HomeViews {
		view := &settings.HomeViews[index]
		view.Scripts = remove(view.Scripts)
		view.Order = remove(view.Order)
		view.SizeBoxes = maps.Clone(view.SizeBoxes)
		for preset, boxes := range view.SizeBoxes {
			view.SizeBoxes[preset] = withoutComponent(boxes, id)
		}
	}
	settings.MenuBar = remove(settings.MenuBar)
	settings.CardOrder = remove(settings.CardOrder)
	settings.CardBoxes = withoutComponent(settings.CardBoxes, id)
	settings.CardSizes = withoutComponent(settings.CardSizes, id)
	settings.CardStyles = withoutComponent(settings.CardStyles, id)
	settings.LegendHidden = withoutComponent(settings.LegendHidden, id)
	settings.DesktopWidgets = withoutComponent(settings.DesktopWidgets, id)
	settings.BarPlacements = withoutComponent(settings.BarPlacements, id)
	settings.ScriptVars = withoutComponent(settings.ScriptVars, id)
	settings.Grants = withoutComponent(settings.Grants, id)
}

func withoutComponent[Value any](entries map[string]Value, id string) map[string]Value {
	if _, exists := entries[id]; !exists {
		return entries
	}
	result := maps.Clone(entries)
	delete(result, id)
	return result
}
