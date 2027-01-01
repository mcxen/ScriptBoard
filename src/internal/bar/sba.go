package bar

import "fmt"

// projectSBA runs once per snapshot. A summary is a single immutable node,
// not three native trees or three calls into the VM. Hosts choose density
// when they know the actual available space.
func (snap *Snapshot) projectSBA(sp Spec, data map[string]any) error {
	windows := sp.SBAWindows
	snap.windows = windows
	title, big, sub := asString(data["title"]), asString(data["big"]), asString(data["sub"])
	if big == "" {
		big = asString(data["value"])
	}
	lines, _ := data["lines"].([]any)
	var summary *Node
	if title != "" || big != "" || sub != "" || len(lines) > 0 {
		if title == "" {
			title = sp.Title
		}
		summary = &Node{Type: "Summary", Props: map[string]any{"title": title, "big": big, "sub": sub}}
		for _, raw := range lines {
			if line := asString(raw); line != "" {
				summary.Children = append(summary.Children, &Node{Type: "Text", Text: line})
			}
		}
	}
	if windows.Allows("menuBar") {
		if snap.Tray == nil {
			label := big
			if label == "" {
				label = title
			}
			if label == "" {
				label = sp.Title
			}
			snap.Tray = &TraySpec{Title: label, Tooltip: sp.Title}
		}
	} else {
		snap.Tray = nil
	}
	snap.Dock = nil
	if !windows.Allows("home") {
		snap.Card = nil
	}
	if !windows.Allows("panel") {
		snap.Panel = nil
	}
	if !windows.Allows("desktop") {
		snap.Desktop = nil
	}
	if !windows.Allows("detail") {
		snap.Detail = nil
		snap.DetailChrome = nil
	}
	// An omitted surface is the same content in a different viewport. Pick
	// once from the *declared*, original outputs, before filling any slots.
	// This both preserves callback IDs and keeps a custom panel from replacing
	// the authored card in Detail. Explicit overrides remain independent.
	base, source := snap.Card, "card"
	if base == nil {
		base, source = summary, "summary"
	}
	if base == nil {
		base, source = snap.Panel, "panel"
	}
	if base == nil {
		base, source = snap.Detail, "detail"
	}
	if base == nil {
		base, source = snap.Desktop, "desktop"
	}

	if windows.Allows("home") && snap.Card == nil {
		snap.Card = base
	}
	if windows.Allows("panel") && snap.Panel == nil {
		snap.panelInherited = true
		snap.Panel = base
	}
	if windows.Allows("desktop") && snap.Desktop == nil {
		snap.Desktop = base
	}
	if windows.Allows("detail") && snap.Detail == nil && base != nil {
		snap.Detail = base
		snap.detailFallback = source
	}
	if snap.Card == nil && snap.Panel == nil && snap.Detail == nil && snap.Desktop == nil && (len(sp.Surfaces) > 0 || data["tray"] == nil && summary == nil) {
		return fmt.Errorf("SBA render(env) needs summary fields or a view for a declared window")
	}
	return nil
}
