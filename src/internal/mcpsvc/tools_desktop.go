package mcpsvc

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

func desktopTools() []Tool {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	boolProp := func(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
	intProp := func(desc string) map[string]any { return map[string]any{"type": "integer", "description": desc} }
	numProp := func(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }
	obj := func(props map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required}
	}
	return []Tool{
		{
			Name: "desktop_widget_list",
			Description: "List compatible scripts, tables, plugins, and .bar components with their desktop floating widget pin state, " +
				"window geometry, material (paper / vibrancy / glass), and live window bounds when running inside ScriptBoard.",
			InputSchema: obj(map[string]any{
				"id":         str("optional widget/script/plugin id to inspect a single item"),
				"onlyPinned": boolProp("when true, return only widgets currently pinned to the desktop"),
			}),
		},
		{
			Name: "desktop_widget_set",
			Description: "Pin, unpin, resize, move, or restyle a frameless MyGo 1.0 desktop floating widget window for a compatible " +
				"script, table, plugin, or .bar component. Changes apply immediately in the running desktop app.",
			InputSchema: obj(map[string]any{
				"id":            str("widget id (script id, .bar id, or plugin:<id>)"),
				"enabled":       boolProp("true to pin/show as a floating desktop widget, false to close/unpin"),
				"width":         intProp("window width in logical pixels (200..1200)"),
				"height":        intProp("window height in logical pixels (110..960)"),
				"x":             intProp("window screen X coordinate (sets fixed position)"),
				"y":             intProp("window screen Y coordinate (sets fixed position)"),
				"resetPosition": boolProp("clear saved X/Y coordinates so the app auto-places the widget"),
				"alwaysOnTop":   boolProp("keep floating above normal windows (default true)"),
				"panel":         boolProp("non-activating floating panel mode that never steals keyboard focus"),
				"allWorkspaces": boolProp("show across all virtual desktops / macOS Spaces (default true)"),
				"clickThrough":  boolProp("ignore mouse events so the widget acts as a click-through HUD overlay"),
				"material":      str("surface material: paper (default), vibrancy (frosted), or glass (Liquid Glass)"),
				"opacity":       numProp("window opacity from 0.25 to 1.0 (default 1.0)"),
				"locked":        boolProp("lock window drag so it cannot be moved accidentally"),
				"display":       str("preferred auto-placement display: primary (default/empty), internal, or external"),
			}, "id"),
		},
	}
}

func applyDesktopWidgetMap(cfg *store.DesktopWidget, m map[string]any) error {
	for key, raw := range m {
		switch key {
		case "width", "height", "x", "y", "opacity":
			if _, ok := raw.(float64); !ok {
				return fmt.Errorf("%s 必须是数值", key)
			}
		case "enabled", "alwaysOnTop", "panel", "allWorkspaces", "clickThrough", "locked", "resetPosition":
			if _, ok := raw.(bool); !ok {
				return fmt.Errorf("%s 必须是布尔值", key)
			}
		case "display", "material":
			if _, ok := raw.(string); !ok {
				return fmt.Errorf("%s 必须是字符串", key)
			}
		}
	}
	if v, ok := m["enabled"].(bool); ok {
		cfg.Enabled = v
	}
	if v, ok := m["width"].(float64); ok {
		cfg.Width = int(v)
	}
	if v, ok := m["height"].(float64); ok {
		cfg.Height = int(v)
	}
	_, hasX := m["x"].(float64)
	_, hasY := m["y"].(float64)
	if v, ok := m["x"].(float64); ok {
		cfg.X = int(v)
		cfg.HasXY = true
	}
	if v, ok := m["y"].(float64); ok {
		cfg.Y = int(v)
		cfg.HasXY = true
	}
	if hasX || hasY {
		cfg.HasXY = true
	}
	if reset, ok := m["resetPosition"].(bool); ok && reset {
		cfg.HasXY = false
		cfg.X = 0
		cfg.Y = 0
	}
	if v, ok := m["alwaysOnTop"].(bool); ok {
		cfg.AlwaysOnTop = v
	}
	if v, ok := m["panel"].(bool); ok {
		cfg.Panel = v
	}
	if v, ok := m["allWorkspaces"].(bool); ok {
		cfg.AllWorkspaces = v
	}
	if v, ok := m["clickThrough"].(bool); ok {
		cfg.ClickThrough = v
	}
	if mat, ok := m["material"].(string); ok && strings.TrimSpace(mat) != "" {
		norm := strings.ToLower(strings.TrimSpace(mat))
		switch norm {
		case "paper", "vibrancy", "glass":
			cfg.Material = norm
		default:
			return fmt.Errorf("无效的 material %q，可选值：paper / vibrancy / glass", mat)
		}
	}
	if v, ok := m["opacity"].(float64); ok {
		cfg.Opacity = v
	}
	if v, ok := m["locked"].(bool); ok {
		cfg.Locked = v
	}
	if disp, ok := m["display"].(string); ok {
		norm := strings.ToLower(strings.TrimSpace(disp))
		switch norm {
		case "", "primary", "default":
			cfg.Display = ""
		case "internal", "external":
			cfg.Display = norm
		default:
			return fmt.Errorf("无效的 display %q，可选值：primary / internal / external", disp)
		}
	}
	*cfg = store.NormalizeDesktopWidget(*cfg)
	return nil
}

func defaultDesktopWidgetConfig(sc *store.Script, sp *bar.Spec) store.DesktopWidget {
	cfg := store.DesktopWidget{
		Enabled:       true,
		AlwaysOnTop:   true,
		AllWorkspaces: true,
		Material:      "paper",
		Opacity:       1,
		Width:         340,
		Height:        296,
	}
	if (sc != nil && sc.IsBar()) || sp != nil {
		cfg.Width = 344
		cfg.Height = 436
		if sp != nil && sp.Material == "glass" {
			cfg.Material = "glass"
		}
	}
	return store.NormalizeDesktopWidget(cfg)
}

func canPinDesktop(sc store.Script) bool {
	if sc.IsTable() {
		return caps.Platform() == caps.Desktop
	}
	if sc.IsBar() {
		component, err := bar.Parse(sc.Source)
		return err == nil && spec.Resolve(spec.BarMeta(component)).ForScript(sc).SupportsDesktopWidget(caps.OS())
	}
	meta, err := plugins.CheckSource(sc.ID+".js", sc.Source)
	return err == nil && spec.Resolve(meta).ForScript(sc).SupportsDesktopWidget(caps.OS())
}

func (s Server) callDesktop(name string, a map[string]any) (string, bool, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return v
	}
	switch name {
	case "desktop_widget_list":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		set := st.Settings()
		idFilter := normalizePluginID(strings.TrimSpace(str("id")))
		onlyPinned, _ := a["onlyPinned"].(bool)

		var liveStatus map[string]map[string]any
		if s.DesktopWidgetStatus != nil {
			liveStatus = s.DesktopWidgetStatus()
		}

		type entry struct {
			id   string
			name string
			kind string
		}
		seen := map[string]bool{}
		var all []entry
		for _, sc := range st.Scripts() {
			seen[sc.ID] = true
			if !canPinDesktop(sc) {
				continue
			}
			kind := "script"
			switch {
			case sc.IsBar():
				kind = "bar"
			case sc.IsTable():
				kind = "table"
			}
			all = append(all, entry{id: sc.ID, name: sc.Name, kind: kind})
		}
		if plist, err := plugins.List(s.DataDir); err == nil {
			for _, p := range plist {
				pid := plugins.ScriptPrefix + p.Manifest.ID
				if seen[pid] || !canPinDesktop(store.Script{ID: pid, Source: p.Source}) {
					continue
				}
				all = append(all, entry{id: pid, name: p.Manifest.Name, kind: "plugin"})
				seen[pid] = true
			}
		}
		sort.Slice(all, func(i, j int) bool { return all[i].id < all[j].id })

		items := make([]map[string]any, 0, len(all))
		pinnedCount := 0
		for _, e := range all {
			raw, exists := set.DesktopWidgets[e.id]
			cfg := store.NormalizeDesktopWidget(raw)
			if !exists {
				cfg = store.NormalizeDesktopWidget(store.DesktopWidget{AlwaysOnTop: true, AllWorkspaces: true})
			}
			if cfg.Enabled {
				pinnedCount++
			}
			if idFilter != "" && e.id != idFilter {
				continue
			}
			if onlyPinned && !cfg.Enabled {
				continue
			}
			row := map[string]any{
				"id":     e.id,
				"name":   e.name,
				"kind":   e.kind,
				"pinned": cfg.Enabled,
				"config": cfg,
			}
			if e.kind == "bar" {
				row["paused"] = !set.Placement(e.id, true).Enabled
			}
			if liveStatus != nil {
				if stMap, ok := liveStatus[e.id]; ok {
					row["live"] = stMap
				} else {
					row["live"] = map[string]any{"open": false}
				}
			}
			items = append(items, row)
		}

		var displays []DisplayInfo
		if s.Displays != nil {
			displays = s.Displays()
		}
		payload := map[string]any{
			"supported":   caps.Platform() == caps.Desktop,
			"materials":   []string{"paper", "vibrancy", "glass"},
			"pinnedCount": pinnedCount,
			"count":       len(items),
			"displays":    displays,
			"items":       items,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "desktop_widget_set":
		rawID := strings.TrimSpace(str("id"))
		if rawID == "" {
			return "", true, fmt.Errorf("id 不能为空")
		}
		id := normalizePluginID(rawID)
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		var targetScript *store.Script
		var targetSpec *bar.Spec
		found := false
		if sc, ok := st.Script(id); ok {
			found = true
			scCopy := sc
			targetScript = &scCopy
			if sc.IsBar() {
				if sp, err := bar.Parse(sc.Source); err == nil {
					targetSpec = &sp
				}
			}
		} else if plist, err := plugins.List(s.DataDir); err == nil {
			for _, p := range plist {
				if plugins.ScriptPrefix+p.Manifest.ID == id || p.Manifest.ID == rawID {
					id = plugins.ScriptPrefix + p.Manifest.ID
					targetScript = &store.Script{ID: id, Source: p.Source}
					found = true
					break
				}
			}
		}
		if !found {
			return "", true, fmt.Errorf("未找到组件 %q", rawID)
		}

		set := st.Settings()
		if set.DesktopWidgets == nil {
			set.DesktopWidgets = map[string]store.DesktopWidget{}
		}
		cfg, exists := set.DesktopWidgets[id]
		if !exists {
			cfg = defaultDesktopWidgetConfig(targetScript, targetSpec)
			if _, hasEnabled := a["enabled"]; !hasEnabled {
				cfg.Enabled = true
			}
		} else {
			cfg = store.NormalizeDesktopWidget(cfg)
		}
		if err := applyDesktopWidgetMap(&cfg, a); err != nil {
			return "", true, err
		}
		if cfg.Enabled && !canPinDesktop(*targetScript) {
			return "", true, fmt.Errorf("组件 %q 不支持在此设备上固定到桌面", id)
		}
		set.DesktopWidgets[id] = cfg
		if err := st.SetSettings(set); err != nil {
			return "", true, err
		}
		s.notifyChange()

		resp := map[string]any{
			"id":      id,
			"pinned":  cfg.Enabled,
			"config":  cfg,
			"message": fmt.Sprintf("桌面悬浮组件 %s 已更新（enabled=%v, %dx%d, material=%s）", id, cfg.Enabled, cfg.Width, cfg.Height, cfg.Material),
		}
		if s.DesktopWidgetStatus != nil {
			if live := s.DesktopWidgetStatus()[id]; live != nil {
				resp["live"] = live
			}
		}
		b, _ := json.MarshalIndent(resp, "", "  ")
		return string(b), true, nil
	}
	return "", false, nil
}
