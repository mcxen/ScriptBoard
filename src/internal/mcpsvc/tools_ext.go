package mcpsvc

import (
	"context"
	"encoding/json"
	"fmt"

	"slices"
	"strings"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/iconcat"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
	"scriptboard/src/internal/table"
)

func extraTools() []Tool {
	base := []Tool{
		{
			Name: "widget_catalog",
			Description: "List all built-in ScriptBoard widget/component types with capabilities, " +
				"swappable view targets, icons, and schema hints, generated from the host registry.",
			InputSchema: obj(map[string]any{
				"category": str("optional category filter: plot, progress, data, time, layout"),
				"type":     str("optional single widget type key, e.g. progressBar or table"),
			}),
		},
		{
			Name: "script_run",
			Description: "Compile and execute a script in a sandbox with optional mockSources, vars, dims and lang, " +
				"returning its rendered Result, extracted tabular view, swappable component types, and validation warnings.",
			InputSchema: obj(map[string]any{
				"source":       str("the ES module script source"),
				"lang":         str("zh, en, ja, or ru (default zh)"),
				"vars":         map[string]any{"type": "object", "description": "optional map of variable key -> string value"},
				"dims":         map[string]any{"type": "object", "description": "optional map of dim key -> number value"},
				"mockSources":  map[string]any{"type": "object", "description": "optional map of source name -> JSON value for ctx.sources"},
				"mockCommands": map[string]any{"type": "object", "description": "optional map of command id -> CommandData object for ctx.commands"},
				"metrics":      map[string]any{"type": "object", "description": "optional map of metric name -> array of {t,v} points for ctx.metrics"},
				"settings":     map[string]any{"type": "object", "description": "optional map for ctx.settings (e.g. weightUnit)"},
				"now":          map[string]any{"type": "number", "description": "optional epoch milliseconds for ctx.now (default: current time)"},
				"netprobe":     map[string]any{"type": "object", "description": "optional structured network probe snapshot for ctx.netprobe"},
			}, "source"),
		},
		{
			Name:        "table_list",
			Description: "List all data-table plugins stored in ScriptBoard, with column counts, row counts, and home visibility.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "table_get",
			Description: "Read one data-table plugin's columns, rows, and numeric column summaries (in JSON or CSV).",
			InputSchema: obj(map[string]any{
				"id":     str("table plugin id"),
				"format": str("json (default) or csv"),
				"limit":  intProp("optional maximum rows to return"),
			}, "id"),
		},
		{
			Name:        "table_save",
			Description: "Create or replace a data-table plugin (columns + rows) in ScriptBoard's data store.",
			InputSchema: obj(map[string]any{
				"id":      str("table id (lowercase letters, digits, hyphens)"),
				"name":    str("display name"),
				"home":    boolProp("show as a card on the home page"),
				"columns": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "column titles"},
				"rows":    map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "description": "table rows"},
			}, "id", "name", "columns", "rows"),
		},
		{
			Name:        "table_append",
			Description: "Append one or more rows to an existing data-table plugin.",
			InputSchema: obj(map[string]any{
				"id":   str("existing table plugin id"),
				"rows": map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "description": "rows to append"},
			}, "id", "rows"),
		},
		{
			Name: "tray_list",
			Description: "List all menubar-capable widgets (.bar components, scripts, and local plugins) with their " +
				"menu bar pinned state, click mode (panel/menu/open), target display (cursor/internal/external), " +
				"docked placements, inputs, and connected displays.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name: "tray_set",
			Description: "Configure a widget's Menu Bar / Tray and display placement: pin or unpin, " +
				"set click mode (panel/menu/open), optional desktopControl (off by default, button or switch), target display (cursor/internal/external), dock locations " +
				"(leftSidebar/rightSidebar/bottomBar/shortcut), and .bar inputs.",
			InputSchema: obj(map[string]any{
				"id":             str("widget, script, or plugin id (use plugin-<id> for local plugins)"),
				"enabled":        boolProp("true to show in menu bar, false to remove"),
				"paused":         boolProp("pause or resume a .bar component across all positions, keeping its configuration"),
				"mode":           str("menu bar click mode: panel (floating popover), menu (dropdown menu), or open (open detail)"),
				"desktopControl": desktopControlSchema(),

				"display":      str("target monitor for dropdown panel: cursor (follow click), internal (built-in), or external (external monitor)"),
				"leftSidebar":  boolProp("dock in window left sidebar"),
				"rightSidebar": boolProp("dock in window right sidebar"),
				"bottomBar":    boolProp("dock in window bottom bar"),
				"shortcut":     boolProp("enable Alt+W quick overlay shortcut"),
				"inputs":       map[string]any{"type": "object", "description": "optional .bar input values map"},
			}, "id"),
		},
		{
			Name: "menubar_show",
			Description: "Render and return the current Menu Bar display payload (title, tooltip, icon, " +
				"mode, desktopControl, desktopPinned, menu entries, panel VDOM/texts, logs, cookieCount, storageKeys) for one widget or all active menubar items.",
			InputSchema: obj(map[string]any{
				"id":   str("optional widget/script/plugin id; omit to inspect all active menubar items"),
				"lang": str("zh, en, ja, or ru (default zh)"),
			}),
		},
		{
			Name:        "bar_save",
			Description: "Legacy loose .bar maintenance. Use sba_create for new components and SBA updates. Use tray_set for placement.",
			InputSchema: obj(map[string]any{
				"id":             str("optional widget id (defaults to <bar id=\"...\">)"),
				"source":         str("the .bar XML document"),
				"home":           boolProp("show as a card on the home page (default false)"),
				"enabled":        boolProp("pin in menu bar (default true)"),
				"paused":         boolProp("pause or resume the component without losing saved positions"),
				"mode":           str("panel (default), menu or open"),
				"display":        str("cursor (default), internal, or external"),
				"leftSidebar":    boolProp("dock in window left sidebar"),
				"rightSidebar":   boolProp("dock in window right sidebar"),
				"bottomBar":      boolProp("dock in window bottom bar"),
				"shortcut":       boolProp("enable Alt+W quick overlay shortcut"),
				"inputs":         map[string]any{"type": "object", "description": "optional input values map"},
				"desktopWidget":  map[string]any{"description": "optional boolean (true to pin as floating desktop widget) or config object {enabled, width, height, x, y, alwaysOnTop, panel, allWorkspaces, clickThrough, material, opacity, locked, display, resetPosition}"},
				"desktopControl": desktopControlSchema(),
			}, "source"),
		},
		{
			Name:        "app_info",
			Description: "Return a machine-readable summary of ScriptBoard host capabilities, supported widgets, .bar runtime APIs, desktop floating widgets, cookie/storage support, tray actions, displays, icons, and store counts.",
			InputSchema: obj(map[string]any{}),
		},
	}
	base = append(base, designBriefTool())
	base = append(base, barTools()...)
	base = append(base, monitorTools()...)
	base = append(base, desktopTools()...)
	base = append(base, feedTools()...)
	base = append(base, commandTools()...)
	base = append(base, credTools()...)
	base = append(base, fabricTools()...)
	return base
}

func normalizePluginID(id string) string {
	if strings.HasPrefix(id, "plugin:") {
		return plugins.ScriptPrefix + strings.TrimPrefix(id, "plugin:")
	}
	return id
}

func (s Server) callExtra(name string, a map[string]any) (string, bool, error) {
	return s.callExtraCtx(context.Background(), name, a)
}

func (s Server) callExtraCtx(ctx context.Context, name string, a map[string]any) (string, bool, error) {
	if name == "bar_design_brief" {
		out, err := s.designBrief(a)
		return out, true, err
	}
	if out, handled, err := s.callSBA(ctx, name, a); handled {
		return out, true, err
	}
	if strings.HasPrefix(name, "monitor_") {
		out, err := s.callMonitor(ctx, name, a)
		return out, true, err
	}
	str := func(key string) string {
		v, _ := a[key].(string)
		return v
	}
	switch name {
	case "component_notify":
		return s.notifyComponent(ctx, a)
	case "menubar_action":
		return s.menubarAction(a)
	case "bar_inputs_set":
		return s.setBarInputs(a)
	case "widget_catalog":
		cat := strings.TrimSpace(str("category"))
		typ := strings.TrimSpace(str("type"))
		var out []engine.WidgetSpec
		for _, sp := range engine.WidgetSpecs {
			if typ != "" && sp.Type != typ {
				continue
			}
			if cat != "" && string(sp.Category) != cat {
				continue
			}
			out = append(out, sp)
		}
		if len(out) == 0 {
			return "", true, fmt.Errorf("未找到匹配的组件类型（type=%q category=%q）", typ, cat)
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		return string(b), true, nil

	case "script_run":
		source := str("source")
		if strings.TrimSpace(source) == "" {
			return "", true, fmt.Errorf("source 不能为空")
		}
		lang := strings.TrimSpace(str("lang"))
		switch lang {
		case "zh", "en", "ja", "ru":
		default:
			lang = "zh"
		}
		sc, err := engine.CompileLang("run.js", source, lang)
		if err != nil {
			return "", true, err
		}
		vars := map[string]string{}
		if rawVars, ok := a["vars"].(map[string]any); ok {
			for k, v := range rawVars {
				vars[k] = fmt.Sprint(v)
			}
		}
		dims := map[string]float64{}
		if rawDims, ok := a["dims"].(map[string]any); ok {
			for k, v := range rawDims {
				if f, ok := v.(float64); ok {
					dims[k] = f
				}
			}
		}
		mockSrc := map[string]json.RawMessage{}
		if rawMock, ok := a["mockSources"].(map[string]any); ok {
			for k, v := range rawMock {
				mb, err := json.Marshal(v)
				if err == nil {
					mockSrc[k] = mb
				}
			}
		}
		mockCmds := map[string]engine.CommandData{}
		if rawCmdMock, ok := a["mockCommands"].(map[string]any); ok {
			b, err := json.Marshal(rawCmdMock)
			if err == nil {
				_ = json.Unmarshal(b, &mockCmds)
			}
		}
		nowMs := float64(time.Now().UnixMilli())
		if f, ok := a["now"].(float64); ok && f > 0 {
			nowMs = f
		}
		mockMetrics := map[string][]engine.Point{}
		if rawMetrics, ok := a["metrics"].(map[string]any); ok {
			if b, mErr := json.Marshal(rawMetrics); mErr == nil {
				_ = json.Unmarshal(b, &mockMetrics)
			}
		}
		mockSettings := map[string]any{}
		if rawSettings, ok := a["settings"].(map[string]any); ok {
			mockSettings = rawSettings
		}
		var mockNetProbe any
		if np, ok := a["netprobe"]; ok && np != nil {
			mockNetProbe = np
		}
		res, err := sc.Run(context.Background(), engine.Input{
			Now:      time.UnixMilli(int64(nowMs)),
			Lang:     lang,
			OS:       caps.OS(),
			Kind:     caps.Platform(),
			Vars:     engine.ResolveVars(sc.Meta.Vars, vars),
			View:     dims,
			Sources:  mockSrc,
			Commands: mockCmds,
			Metrics:  mockMetrics,
			Settings: mockSettings,
			NetProbe: mockNetProbe,
		})
		if err != nil {
			return "", true, err
		}
		var warnings []string
		if res.Chart != nil && engine.UnknownChartType(res.Chart.Type) {
			warnings = append(warnings, "未知组件类型: "+res.Chart.Type)
		}
		warnings = append(warnings, engine.MenuBarProblems(sc.Meta, res)...)
		warnings = append(warnings, engine.CardActionProblems(res.Actions)...)
		warnings = append(warnings, notificationProblems(sc.Meta, res)...)
		payload := map[string]any{
			"meta":       sc.Meta,
			"widgetType": engine.ResultWidgetType(res),
			"swappable":  engine.SwappableTypes(res),
			"result":     res,
			"table":      engine.ExtractTable(res, lang),
			"warnings":   warnings,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "table_list":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		type item struct {
			ID      string   `json:"id"`
			Name    string   `json:"name"`
			Home    bool     `json:"home"`
			Origin  string   `json:"origin"`
			Metric  string   `json:"metric,omitempty"`
			Columns []string `json:"columns"`
			Rows    int      `json:"rows"`
		}
		var out []item
		for _, sc := range st.Scripts() {
			if !sc.IsTable() || sc.Table == nil {
				continue
			}
			rowCount := len(sc.Table.Rows)
			if sc.Table.Metric != "" {
				rowCount = len(st.Series(sc.Table.Metric))
			}
			out = append(out, item{
				ID: sc.ID, Name: sc.Name, Home: sc.Home, Origin: sc.Origin,
				Metric: sc.Table.Metric, Columns: sc.Table.Columns, Rows: rowCount,
			})
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		return string(b), true, nil

	case "table_get":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, ok := st.Script(str("id"))
		if !ok || !sc.IsTable() || sc.Table == nil {
			return "", true, fmt.Errorf("没有数据表 %q", str("id"))
		}
		cols := sc.Table.Columns
		rows := sc.Table.Rows
		if sc.Table.Metric != "" {
			pts := st.Series(sc.Table.Metric)
			if len(cols) == 0 {
				cols = []string{"时间", sc.Table.Metric}
			}
			rows = make([][]string, len(pts))
			for i, pt := range pts {
				rows[i] = []string{time.UnixMilli(pt.T).Format("2006-01-02 15:04"), table.FormatNumber(pt.V)}
			}
		}
		if lim, ok := a["limit"].(float64); ok && int(lim) > 0 && int(lim) < len(rows) {
			rows = rows[:int(lim)]
		}
		if strings.EqualFold(str("format"), "csv") {
			return table.WriteCSV(cols, rows), true, nil
		}
		summaries := make(map[string]table.ColumnStats, len(cols))
		for j, col := range cols {
			summaries[col] = table.SummarizeColumn(rows, j)
		}
		payload := map[string]any{
			"id":        sc.ID,
			"name":      sc.Name,
			"home":      sc.Home,
			"metric":    sc.Table.Metric,
			"columns":   cols,
			"rows":      rows,
			"rowCount":  len(rows),
			"summaries": summaries,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "table_save":
		id := strings.TrimSpace(str("id"))
		title := strings.TrimSpace(str("name"))
		if id == "" || title == "" {
			return "", true, fmt.Errorf("id 和 name 不能为空")
		}
		cols := toStringSlice(a["columns"])
		rows := toStringMatrix(a["rows"])
		if len(cols) == 0 {
			return "", true, fmt.Errorf("columns 不能为空")
		}
		if len(cols) > table.MaxCols {
			return "", true, fmt.Errorf("列数超过上限 %d", table.MaxCols)
		}
		if len(rows) > table.MaxRows {
			rows = rows[:table.MaxRows]
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		if err := validateBarID(id); err != nil || strings.HasPrefix(id, plugins.ScriptPrefix) {
			return "", true, fmt.Errorf("非法的数据表 id %q", id)
		}
		sc, exists := st.Script(id)
		if exists && (!sc.IsTable() || sc.Origin == store.OriginBuiltin || sc.Origin == store.OriginPlugin || sc.Table != nil && sc.Table.Metric != "") {
			return "", true, fmt.Errorf("不能覆盖已有组件 %q", id)
		}
		if !exists {
			sc = store.Script{ID: id, Kind: store.KindTable, Origin: store.OriginUser}
		}
		sc.Name, sc.Table = title, &store.Table{Columns: cols, Rows: rows}
		set := st.Settings()
		if home, ok := a["home"].(bool); ok {
			set.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Visible = home })
		}
		if err := st.SaveComponent(sc, &set); err != nil {
			return "", true, err
		}
		s.notifyChange()
		return fmt.Sprintf("已保存数据表 %s（%d 列，%d 行）", id, len(cols), len(rows)), true, nil

	case "table_append":
		id := strings.TrimSpace(str("id"))
		addRows := toStringMatrix(a["rows"])
		if id == "" || len(addRows) == 0 {
			return "", true, fmt.Errorf("id 和 rows 不能为空")
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, ok := st.Script(id)
		if !ok || !sc.IsTable() || sc.Table == nil {
			return "", true, fmt.Errorf("没有数据表 %q", id)
		}
		if sc.Table.Metric != "" {
			return "", true, fmt.Errorf("绑定指标表 %q 请通过记录接口写入", id)
		}
		colCount := len(sc.Table.Columns)
		for _, r := range addRows {
			row := make([]string, colCount)
			copy(row, r)
			sc.Table.Rows = append(sc.Table.Rows, row)
		}
		if len(sc.Table.Rows) > table.MaxRows {
			sc.Table.Rows = sc.Table.Rows[len(sc.Table.Rows)-table.MaxRows:]
		}
		if err := st.SaveScript(sc); err != nil {
			return "", true, err
		}
		s.notifyChange()
		return fmt.Sprintf("已向数据表 %s 追加 %d 行（共 %d 行）", id, len(addRows), len(sc.Table.Rows)), true, nil

	case "tray_list":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		set := st.Settings()
		type candidate struct {
			DesktopControl   string `json:"desktopControl"`
			DesktopSupported bool   `json:"desktopSupported"`
			DesktopPinned    bool   `json:"desktopPinned"`

			ID      string            `json:"id"`
			Name    string            `json:"name"`
			Kind    string            `json:"kind"`
			Enabled bool              `json:"enabled"`
			Pinned  bool              `json:"pinned"`
			Mode    string            `json:"mode"`
			Display string            `json:"display"`
			Docks   map[string]bool   `json:"docks"`
			Inputs  map[string]string `json:"inputs,omitempty"`
		}
		var eligible []candidate
		var allPinned []string
		pinnedScripts := map[string]bool{}
		seen := map[string]bool{}
		for _, sc := range st.Scripts() {
			if sc.IsTable() {
				continue
			}
			seen[sc.ID] = true
			if sc.IsBar() {
				pl := mcpPlacementFor(sc.ID, true, set)
				sp, parseErr := bar.Parse(sc.Source)
				resolved := spec.Resolve(spec.BarMeta(sp)).ForScript(sc)
				if parseErr != nil || !supportsTray(resolved) {
					continue
				}
				pl = resolved.Placement(caps.OS(), pl)
				name := sp.Title
				if name == "" {
					name = sc.Name
				}
				disp := pl.Display
				if disp == "" {
					disp = "cursor"
				}
				pinBar := pl.Enabled && pl.MenuBar
				if pinBar && !slices.Contains(allPinned, sc.ID) {
					allPinned = append(allPinned, sc.ID)
				}
				var inputs map[string]string
				if len(sp.Inputs) > 0 {
					var saved map[string]string
					saved = set.ParamsFor(sc.ID)
					inputs = bar.MaskInputs(sp, bar.MergeInputs(sp, saved))
				}
				eligible = append(eligible, candidate{
					DesktopControl:   orStr(pl.DesktopControl, "off"),
					DesktopSupported: resolved.SupportsDesktopControl(caps.OS()),
					DesktopPinned:    desktopPinned(set, sc.ID),

					ID:      sc.ID,
					Name:    name,
					Kind:    "bar",
					Enabled: pl.Enabled,
					Pinned:  pinBar,
					Mode:    orStr(pl.MenuBarMode, "auto"),
					Display: disp,
					Docks: map[string]bool{
						"leftSidebar":  pl.LeftSidebar,
						"rightSidebar": pl.RightSidebar,
						"bottomBar":    pl.BottomBar,
						"shortcut":     pl.Shortcut,
					},
					Inputs: inputs,
				})
				continue
			}
			if meta, err := plugins.CheckSource(sc.ID+".js", sc.Source); err == nil && meta.Menubar {
				resolved := spec.Resolve(meta).ForScript(sc)
				if !supportsTray(resolved) {
					continue
				}
				pl := resolved.Placement(caps.OS(), mcpPlacementFor(sc.ID, false, set))
				pinnedScripts[sc.ID] = pl.MenuBar
				disp := pl.Display
				if disp == "" {
					disp = "cursor"
				}
				kind := "script"
				if strings.HasPrefix(sc.ID, plugins.ScriptPrefix) {
					kind = "plugin"
				}
				eligible = append(eligible, candidate{
					DesktopControl:   orStr(pl.DesktopControl, "off"),
					DesktopSupported: resolved.SupportsDesktopControl(caps.OS()),
					DesktopPinned:    desktopPinned(set, sc.ID),

					ID:      sc.ID,
					Name:    sc.Name,
					Kind:    kind,
					Enabled: pl.Enabled,
					Pinned:  pl.MenuBar,
					Mode:    orStr(pl.MenuBarMode, "auto"),
					Display: disp,
					Docks: map[string]bool{
						"leftSidebar":  pl.LeftSidebar,
						"rightSidebar": pl.RightSidebar,
						"bottomBar":    pl.BottomBar,
						"shortcut":     pl.Shortcut,
					},
				})
			}
		}
		if plist, err := plugins.List(s.DataDir); err == nil {
			for _, p := range plist {
				pid := plugins.ScriptPrefix + p.Manifest.ID
				if seen[pid] {
					continue
				}
				if meta, err := plugins.CheckSource(p.Manifest.ID+".js", p.Source); err == nil && meta.Menubar {
					resolved := spec.Resolve(meta)
					if !supportsTray(resolved) {
						continue
					}
					pl := resolved.Placement(caps.OS(), mcpPlacementFor(pid, false, set))
					pinnedScripts[pid] = pl.MenuBar
					disp := pl.Display
					if disp == "" {
						disp = "cursor"
					}
					eligible = append(eligible, candidate{
						DesktopControl:   orStr(pl.DesktopControl, "off"),
						DesktopSupported: resolved.SupportsDesktopControl(caps.OS()),
						DesktopPinned:    desktopPinned(set, pid),

						ID:      pid,
						Name:    p.Manifest.Name,
						Kind:    "plugin",
						Enabled: pl.Enabled,
						Pinned:  pl.MenuBar,
						Mode:    orStr(pl.MenuBarMode, "auto"),
						Display: disp,
						Docks: map[string]bool{
							"leftSidebar":  pl.LeftSidebar,
							"rightSidebar": pl.RightSidebar,
							"bottomBar":    pl.BottomBar,
							"shortcut":     pl.Shortcut,
						},
					})
				}
			}
		}
		var ordered []string
		for _, id := range set.MenuIDs() {
			if pinnedScripts[id] {
				ordered = append(ordered, id)
				delete(pinnedScripts, id)
			}
		}
		allPinned = append(ordered, allPinned...)
		var displays []DisplayInfo
		if s.Displays != nil {
			displays = s.Displays()
		}
		payload := map[string]any{
			"pinned":          allPinned,
			"eligible":        eligible,
			"displays":        displays,
			"displayModes":    []string{"cursor", "internal", "external"},
			"menuBarModes":    []string{"panel", "menu", "open"},
			"desktopControls": []string{"off", "button", "switch"},
			"actions":         engine.MenuActions,
			"paramPrefix":     []string{"set_var:<key>=<value>", "set_dim:<key>=<value>"},
			"icons":           engine.MenuBarIcons,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "tray_set":
		id := normalizePluginID(strings.TrimSpace(str("id")))
		if id == "" {
			return "", true, fmt.Errorf("id 为必填项")
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, found := st.Script(id)
		if !found && strings.HasPrefix(id, plugins.ScriptPrefix) {
			list, _ := plugins.List(s.DataDir)
			for _, plugin := range list {
				if plugins.ScriptPrefix+plugin.Manifest.ID == id {
					sc = store.Script{ID: id, Source: plugin.Source, Origin: store.OriginPlugin}
					found = true
					break
				}
			}
		}
		if !found || sc.IsTable() {
			return "", true, fmt.Errorf("未找到可设置菜单栏的组件 %q", id)
		}
		var resolved spec.Resolved
		if sc.IsBar() {
			component, err := bar.Parse(sc.Source)
			if err != nil {
				return "", true, err
			}
			resolved = spec.Resolve(spec.BarMeta(component))
		} else {
			meta, err := plugins.CheckSource(id+".js", sc.Source)
			if err != nil || !meta.Menubar {
				return "", true, fmt.Errorf("组件 %q 未声明 menubar: true", id)
			}
			if _, ok := a["paused"]; ok {
				return "", true, fmt.Errorf("paused 仅适用于 .bar 组件")
			}
			resolved = spec.Resolve(meta)
		}
		if err := validatePlacement(resolved.ForScript(sc), a); err != nil {
			return "", true, err
		}
		set := st.Settings()
		pl := set.Placement(id, sc.IsBar())
		enabled, hasEnabled := a["enabled"].(bool)
		if err := applyPlacementArgs(&pl, a); err != nil {
			return "", true, err
		}
		set.SetPlacement(id, sc.IsBar(), pl)
		if fields, ok := a["inputs"].(map[string]any); ok && len(fields) > 0 {
			if !sc.IsBar() {
				return "", true, fmt.Errorf("inputs 仅适用于 .bar 组件")
			}
			sp, err := bar.Parse(sc.Source)
			if err != nil {
				return "", true, err
			}
			if err := applyBarInputs(&set, id, sp, fields); err != nil {
				return "", true, err
			}
		}
		if err := st.SetSettings(set); err != nil {
			return "", true, err
		}
		s.notifyChange()
		disp := pl.Display
		if disp == "" {
			disp = "cursor"
		}
		if hasEnabled && pl.Enabled {
			if enabled {
				return fmt.Sprintf("已将 %s 加入菜单栏（mode=%s, display=%s）", id, orStr(pl.MenuBarMode, "auto"), disp), true, nil
			}
			return fmt.Sprintf("已将 %s 移出菜单栏", id), true, nil
		}
		return fmt.Sprintf("已更新 %s 的菜单栏配置（pinned=%v, paused=%v, mode=%s, display=%s）", id, pl.MenuBar && pl.Enabled, !pl.Enabled, orStr(pl.MenuBarMode, "auto"), disp), true, nil

	case "menubar_show":
		idFilter := normalizePluginID(strings.TrimSpace(str("id")))
		lang := strings.TrimSpace(str("lang"))
		if lang == "" {
			lang = "zh"
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		set := st.Settings()
		var items []map[string]any
		seen := map[string]bool{}
		for _, sc := range st.Scripts() {
			if sc.IsTable() {
				continue
			}
			seen[sc.ID] = true
			if idFilter != "" && sc.ID != idFilter {
				continue
			}
			if sc.IsBar() {
				pl := mcpPlacementFor(sc.ID, true, set)
				component, parseErr := bar.Parse(sc.Source)
				resolved := spec.Resolve(spec.BarMeta(component)).ForScript(sc)
				if parseErr == nil && !supportsTray(resolved) {
					continue
				}
				if idFilter == "" && (!pl.Enabled || !pl.MenuBar) {
					continue
				}
				item := s.renderBarMCPShow(sc, pl, set, lang)
				addDesktopControlInfo(item, set, sc.ID, resolved)
				items = append(items, item)
				continue
			}
			pinned := set.Placement(sc.ID, false).MenuBar
			if idFilter == "" && !pinned {
				continue
			}
			if meta, err := plugins.CheckSource(sc.ID+".js", sc.Source); err == nil && supportsTray(spec.Resolve(meta).ForScript(sc)) && (meta.Menubar || idFilter != "") {
				item := s.renderScriptMCPShow(sc.ID, sc.Name, sc.Source, set, lang)
				addDesktopControlInfo(item, set, sc.ID, spec.Resolve(meta).ForScript(sc))
				items = append(items, item)
			}
		}
		if plist, err := plugins.List(s.DataDir); err == nil {
			for _, p := range plist {
				pid := plugins.ScriptPrefix + p.Manifest.ID
				if seen[pid] {
					continue
				}
				if idFilter != "" && pid != idFilter && p.Manifest.ID != idFilter {
					continue
				}
				pinned := set.Placement(pid, false).MenuBar
				if idFilter == "" && !pinned {
					continue
				}
				if meta, err := plugins.CheckSource(p.Manifest.ID+".js", p.Source); err == nil && supportsTray(spec.Resolve(meta)) && (meta.Menubar || idFilter != "") {
					item := s.renderScriptMCPShow(pid, p.Manifest.Name, p.Source, set, lang)
					addDesktopControlInfo(item, set, pid, spec.Resolve(meta))
					items = append(items, item)
				}
			}
		}
		var displays []DisplayInfo
		if s.Displays != nil {
			displays = s.Displays()
		}
		payload := map[string]any{
			"count":    len(items),
			"items":    items,
			"displays": displays,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "bar_save":
		source := str("source")
		sp, warnings, err := bar.CompileCheck(source)
		if err != nil {
			return "", true, err
		}
		id := strings.TrimSpace(str("id"))
		if id == "" {
			id = sp.ID
		}
		if err := validateBarID(id); err != nil || strings.HasPrefix(id, plugins.ScriptPrefix) {
			return "", true, fmt.Errorf("非法的 .bar id %q", id)
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, exists := st.Script(id)
		if !exists && s.RequireSBA {
			return "", true, fmt.Errorf("bar_save only edits existing loose components. Use sba_create with manifest.kind=bar, id=%q and source. Set install=true only on a writable app host", sp.ID)
		}
		if exists && sc.SBAPackage != "" {
			return "", true, fmt.Errorf("use sba_create to update packaged component %q", id)
		}
		if exists && (!sc.IsBar() || sc.Origin == store.OriginBuiltin || sc.Origin == store.OriginPlugin) {
			return "", true, fmt.Errorf("不能覆盖已有组件 %q，请指定其他 id", id)
		}
		if !exists {
			sc = store.Script{ID: id, Name: sp.Title, Origin: store.OriginUser, Kind: store.KindBar}
		} else if previous, err := bar.Parse(sc.Source); sc.Name == "" || err == nil && sc.Name == previous.Title {
			sc.Name = sp.Title
		}
		sc.Source = source
		resolved := spec.Resolve(spec.BarMeta(sp)).ForScript(sc)
		if err := validatePlacement(resolved, a); err != nil {
			return "", true, err
		}
		set := st.Settings()
		if home, ok := a["home"].(bool); ok {
			set.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Visible = home })
		}
		pl := set.Placement(id, true)
		if err := applyPlacementArgs(&pl, a); err != nil {
			return "", true, err
		}
		set.SetPlacement(id, true, pl)
		if rawIn, ok := a["inputs"].(map[string]any); ok && len(rawIn) > 0 {
			if err := applyBarInputs(&set, id, sp, rawIn); err != nil {
				return "", true, err
			}
		}
		if rawDW, ok := a["desktopWidget"]; ok {
			dwCfg, exists := set.DesktopFor(id)
			if !exists {
				dwCfg = defaultDesktopWidgetConfig(&sc, &sp)
			} else {
				dwCfg = store.NormalizeDesktopWidget(dwCfg)
			}
			switch v := rawDW.(type) {
			case bool:
				dwCfg.Enabled = v
				dwCfg = store.NormalizeDesktopWidget(dwCfg)
			case map[string]any:
				if _, hasEn := v["enabled"]; !hasEn {
					dwCfg.Enabled = true
				}
				if err := applyDesktopWidgetMap(&dwCfg, v); err != nil {
					return "", true, err
				}
			default:
				return "", true, fmt.Errorf("desktopWidget 必须是布尔值或配置对象")
			}
			if dwCfg.Enabled && !resolved.SupportsDesktopWidget(caps.OS()) {
				return "", true, fmt.Errorf("组件 %q 不支持在此设备上固定到桌面", id)
			}
			set.SetDesktop(sc, dwCfg)
		}
		if err := st.SaveComponent(sc, &set); err != nil {
			return "", true, err
		}
		s.notifyChange()
		out := fmt.Sprintf("已保存 .bar 组件 %s（%s，mode=%s, display=%s）", id, sp.Title, pl.MenuBarMode, orStr(pl.Display, "cursor"))
		for _, w := range warnings {
			out += "\n警告：" + w
		}
		return out, true, nil

	case "app_info":
		st, _ := store.Open(s.DataDir)
		plist, _ := plugins.List(s.DataDir)
		tables, scripts, bars, feeds, commands, pinned, desktopPinned := 0, 0, 0, 0, 0, 0, 0
		allowExec := false
		if st != nil {
			set := st.Settings()
			allowExec = set.AllowExec
			for _, sc := range st.Scripts() {
				switch {
				case sc.IsTable():
					tables++
				case sc.IsBar():
					bars++
					if pl := mcpPlacementFor(sc.ID, true, set); pl.Enabled && pl.MenuBar {
						pinned++
					}
				default:
					scripts++
				}
			}
			feeds = len(st.Feeds())
			commands = len(st.Commands())
			for _, sc := range st.Scripts() {
				cfg := set.Config(sc)
				if !sc.IsBar() && cfg.Enabled && cfg.MenuBar.Visible {
					pinned++
				}
			}
			for _, c := range set.Components {
				if c.Enabled && c.Desktop != nil && c.Desktop.Visible {
					desktopPinned++
				}
			}
		}
		var displays []DisplayInfo
		if s.Displays != nil {
			displays = s.Displays()
		}
		payload := map[string]any{
			"name":                   "ScriptBoard",
			"protocolVersion":        protocolVersion,
			"componentPackage":       map[string]any{"format": "scriptboard.package", "formatVersion": 1, "create": "sba_create", "adapters": []string{"sba", "js", "bar", "table", "model-js"}, "canInstall": s.SBAHost != nil && !s.readOnly()},
			"readOnly":               s.readOnly(),
			"allowExec":              allowExec,
			"platform":               map[string]string{"os": caps.OS(), "kind": caps.Platform()},
			"widgetTypes":            engine.ChartTypes,
			"barVDOMNodes":           []string{"Column", "Row", "Box", "Scroll", "Text", "Icon", "Button", "Badge", "Progress", "Ring", "Chart", "WorldMap", "QRCode", "StampCard", "StatusDot", "Segmented", "Switch", "ListRow", "Image", "Input", "TextArea", "NumberInput", "Checkbox", "Select", "Slider", "Table", "Spacer", "Divider"},
			"barRuntimeAPIs":         []string{"fetch", "Headers", "Request", "Response", "URL", "URLSearchParams", "ReadableStream", "AbortController", "setTimeout", "setInterval", "console", "localStorage", "h", "$ui", "$ui.createNav", "$ui.navStack", "$ui.navBar", "$ui.navRow", "$ui.worldMap", "$ui.input", "$ui.textArea", "$ui.numberInput", "$ui.select", "$ui.checkbox", "$ui.slider", "$ui.table", "$metrix.notify", "$metrix.invalidate", "$metrix.openURL", "$metrix.copy", "$metrix.log", "$metrix.storage", "$metrix.cookies", "$metrix.command"},
			"liveBarActions":         s.LiveBar != nil && !s.readOnly(),
			"monitorProtocol":        1,
			"monitorGuide":           "monitor_guide",
			"componentNotifications": s.NotifyComponent != nil && !s.readOnly(),
			"cookieSupport":          true,
			"storageSupport":         true,
			"commandSupport":         true,
			"desktopWidgetSupport":   caps.Platform() == caps.Desktop,
			"desktopControl": map[string]any{
				"tool": "tray_set", "values": []string{"off", "button", "switch"}, "default": "off",
				"action": bar.DesktopAction, "targets": []string{"tray.menu", "Button", "Switch", "menu", "actions"},
				"state": "menubar_show", "set": "desktop_widget_set",
			},

			"desktopWidgetMaterials":   []string{"paper", "vibrancy", "glass"},
			"commandDisplayVariants":   cmdrun.ValidDisplayVariants(),
			"commandDisplayAnimations": cmdrun.ValidDisplayAnimations(),
			"toolsCount":               len(AllTools()),
			"trayActions":              append(append([]string(nil), engine.MenuActions...), "set_var:<k>=<v>", "set_dim:<k>=<v>"),
			"trayIcons":                engine.MenuBarIcons,
			"displayModes":             []string{"cursor", "internal", "external"},
			"menuBarModes":             []string{"panel", "menu", "open"},
			"displays":                 displays,
			"shippedIcons":             len(iconcat.Names()),
			"counts": map[string]int{
				"scripts":       scripts,
				"tables":        tables,
				"bars":          bars,
				"barTemplates":  len(bar.Templates()),
				"plugins":       len(plist),
				"feeds":         feeds,
				"commands":      commands,
				"trayPinned":    pinned,
				"desktopPinned": desktopPinned,
				"widgetTypes":   len(engine.WidgetSpecs),
			},
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil
	}
	if out, handled, err := s.callBarCtx(ctx, name, a); handled {
		return out, true, err
	}
	if out, handled, err := s.callDesktop(name, a); handled {
		return out, true, err
	}
	if out, handled, err := s.callFeed(name, a); handled {
		return out, true, err
	}
	if out, handled, err := s.callCommand(name, a); handled {
		return out, true, err
	}
	if out, handled, err := s.callCredCtx(ctx, name, a); handled {
		return out, true, err
	}
	if out, handled, err := s.callFabricCtx(ctx, name, a); handled {
		return out, true, err
	}
	return "", false, nil
}

func mcpPlacementFor(id string, isBar bool, set store.Settings) store.BarPlacement {
	return set.Placement(id, isBar)
}

func supportsTray(resolved spec.Resolved) bool {
	return resolved.SupportsTray(caps.OS())
}

func desktopControlSchema() map[string]any {
	return map[string]any{"type": "string", "enum": []string{"off", "button", "switch"},
		"description": "Optional per-component desktop pin control in the tray menu and panel. Off by default. Adding it does not pin the widget. Use desktop_widget_set for explicit placement."}
}

func desktopPinned(set store.Settings, id string) bool {
	cfg, ok := set.DesktopFor(id)
	return ok && cfg.Enabled
}

func addDesktopControlInfo(item map[string]any, set store.Settings, id string, resolved spec.Resolved) {
	if _, live := item["desktopSupported"]; live {
		return
	}
	supported := resolved.SupportsDesktopControl(caps.OS())
	item["desktopSupported"] = supported
	item["desktopPinned"] = desktopPinned(set, id)
	item["desktopControl"] = "off"
	if supported {
		item["desktopControl"] = orStr(set.Components[id].MenuBar.DesktopControl, "off")
	}
}

func validatePlacement(resolved spec.Resolved, args map[string]any) error {
	if raw, exists := args["desktopControl"]; exists {
		mode, ok := raw.(string)
		if !ok || (mode != "off" && mode != "switch" && mode != "button") {
			return fmt.Errorf("desktopControl 必须是 off、button 或 switch")
		}
		if mode != "off" && !resolved.SupportsDesktopControl(caps.OS()) {
			return fmt.Errorf("此组件需要同时支持菜单栏和桌面悬浮窗")
		}
	}
	if args["enabled"] == true && !supportsTray(resolved) {
		return fmt.Errorf("此设备不支持该组件的系统菜单栏")
	}
	if args["home"] == true && !resolved.SupportsCard(caps.OS()) {
		return fmt.Errorf("此设备不支持该组件的首页卡片")
	}
	for _, key := range []string{"leftSidebar", "rightSidebar", "bottomBar", "shortcut"} {
		available := resolved.SupportsDock(caps.OS())
		if key == "shortcut" {
			available = resolved.SupportsShortcut(caps.OS())
		}
		if args[key] == true && !available {
			return fmt.Errorf("此设备不支持该组件的位置 %s", key)
		}
	}
	return nil
}

func applyPlacementArgs(pl *store.BarPlacement, a map[string]any) error {
	for _, key := range []string{"home", "enabled", "paused", "leftSidebar", "rightSidebar", "bottomBar", "shortcut"} {
		if raw, exists := a[key]; exists {
			if _, ok := raw.(bool); !ok {
				return fmt.Errorf("%s 必须是布尔值", key)
			}
		}
	}
	for _, key := range []string{"id", "mode", "display"} {
		if raw, exists := a[key]; exists {
			if _, ok := raw.(string); !ok {
				return fmt.Errorf("%s 必须是字符串", key)
			}
		}
	}
	if raw, exists := a["inputs"]; exists {
		if _, ok := raw.(map[string]any); !ok {
			return fmt.Errorf("inputs 必须是对象")
		}
	}
	if enabled, ok := a["enabled"].(bool); ok {
		pl.MenuBar = enabled
	}
	if mode, ok := a["desktopControl"].(string); ok {
		pl.DesktopControl = mode
		if mode == "off" {
			pl.DesktopControl = ""
		}
	}
	if a["enabled"] == true || a["leftSidebar"] == true || a["rightSidebar"] == true || a["bottomBar"] == true || a["shortcut"] == true {
		pl.Enabled = true
	}
	if paused, ok := a["paused"].(bool); ok {
		pl.Enabled = !paused
	}
	if mode, ok := a["mode"].(string); ok && strings.TrimSpace(mode) != "" {
		m := strings.ToLower(strings.TrimSpace(mode))
		if m != "panel" && m != "menu" && m != "open" {
			return fmt.Errorf("无效的 mode %q，可选值：panel / menu / open", mode)
		}
		pl.MenuBarMode = m
	}
	if disp, ok := a["display"].(string); ok {
		d := strings.ToLower(strings.TrimSpace(disp))
		switch d {
		case "", "cursor":
			pl.Display = ""
		case "internal", "external":
			pl.Display = d
		default:
			return fmt.Errorf("无效的 display %q，可选值：cursor / internal / external", disp)
		}
	}
	if v, ok := a["leftSidebar"].(bool); ok {
		pl.LeftSidebar = v
	}
	if v, ok := a["rightSidebar"].(bool); ok {
		pl.RightSidebar = v
	}
	if v, ok := a["bottomBar"].(bool); ok {
		pl.BottomBar = v
	}
	if v, ok := a["shortcut"].(bool); ok {
		pl.Shortcut = v
	}
	return nil
}

func (s Server) renderBarMCPShow(sc store.Script, pl store.BarPlacement, set store.Settings, lang string) map[string]any {
	if !pl.Enabled {
		return map[string]any{"id": sc.ID, "name": sc.Name, "kind": "bar", "live": false, "enabled": false, "pinned": false, "mode": pl.MenuBarMode, "display": orStr(pl.Display, "cursor")}
	}
	if s.MenuBarSnapshot != nil {
		if live, ok := s.MenuBarSnapshot(sc.ID); ok {
			return live
		}
	}
	sp, err := bar.Parse(sc.Source)
	if err != nil {
		return map[string]any{"id": sc.ID, "name": sc.Name, "kind": "bar", "error": err.Error()}
	}
	var saved map[string]string
	saved = set.ParamsFor(sc.ID)
	inputs := bar.MergeInputs(sp, saved)
	var snap bar.Snapshot
	jar, _ := bar.NewCookieJar(bar.CookiesPath(s.DataDir, sc.ID))
	kv, _ := bar.NewKVStore(bar.StoragePath(s.DataDir, sc.ID))
	inst, err := bar.NewInstance(sp, bar.Options{
		DesktopPinned:         desktopPinned(set, sc.ID),
		DisableDesktopControl: !spec.Resolve(spec.BarMeta(sp)).ForScript(sc).SupportsDesktopControl(caps.OS()),

		Inputs:  inputs,
		Lang:    lang,
		Offline: true,
		Cookies: jar,
		Storage: kv,
	})
	if err == nil {
		snap = inst.Snapshot()
		inst.Close()
	} else {
		snap.Error = err.Error()
	}
	cookieCount := 0
	if jar != nil {
		cookieCount = jar.Count()
	}
	var storageKeys []string
	if kv != nil {
		storageKeys = kv.Keys()
	}
	return map[string]any{
		"id":            sc.ID,
		"name":          orStr(sp.Title, sc.Name),
		"kind":          "bar",
		"enabled":       pl.Enabled,
		"pinned":        pl.Enabled && pl.MenuBar,
		"mode":          pl.MenuBarMode,
		"display":       orStr(pl.Display, "cursor"),
		"inputs":        bar.MaskInputs(sp, inputs),
		"permissions":   sp.Permissions,
		"notifications": sp.NotificationPerm,
		"actions":       bar.CollectActions(snap),
		"detail":        snap.Detail,
		"live":          false,
		"tray":          snap.Tray,
		"panel":         snap.Panel,
		"panelTexts":    extractBarTexts(snap.Panel),
		"logs":          snap.Logs,
		"cookieCount":   cookieCount,
		"storageKeys":   storageKeys,
		"error":         snap.Error,
	}
}

func (s Server) renderScriptMCPShow(id, name, source string, set store.Settings, lang string) map[string]any {
	if s.MenuBarSnapshot != nil {
		if live, ok := s.MenuBarSnapshot(id); ok {
			return live
		}
	}
	pl := mcpPlacementFor(id, false, set)
	out := map[string]any{
		"id":      id,
		"name":    name,
		"kind":    "script",
		"enabled": pl.Enabled,
		"pinned":  pl.MenuBar,
		"mode":    pl.MenuBarMode,
		"display": orStr(pl.Display, "cursor"),
	}
	compiled, err := engine.CompileLang(name, source, lang)
	if err != nil {
		out["error"] = err.Error()
		return out
	}
	res, err := compiled.Run(context.Background(), engine.Input{
		Now:  time.Now(),
		Lang: lang,
		OS:   caps.OS(),
		Kind: caps.Platform(),
		Vars: engine.ResolveVars(compiled.Meta.Vars, set.ParamsFor(id)),
	})
	if err != nil {
		out["error"] = err.Error()
		return out
	}
	out["title"] = res.Title
	out["big"] = res.Big
	out["sub"] = res.Sub
	out["icon"] = res.Icon
	out["tray"] = res.MenuBar
	out["mode"] = pl.ClickMode(res.MenuBar)
	out["menu"] = res.Menu
	out["lines"] = res.Lines
	return out
}

func extractBarTexts(n *bar.Node) []string {
	return bar.CollectTexts(n)
}

func orStr(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		out = append(out, fmt.Sprint(x))
	}
	return out
}

func toStringMatrix(v any) [][]string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([][]string, 0, len(arr))
	for _, row := range arr {
		out = append(out, toStringSlice(row))
	}
	return out
}
