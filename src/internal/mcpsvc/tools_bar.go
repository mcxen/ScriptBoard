package mcpsvc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/kubai"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

func barTools() []Tool {
	action := map[string]any{
		"key":       str("unique VDOM key in the current snapshot"),
		"event":     str("click, change, submit, sort, viewChange, back or shortcut:<name>; required when key has multiple events"),
		"actionID":  str("action id instead of key"),
		"actionArg": map[string]any{"description": "control value, view mode, row/item id or column key"},
	}
	steps := map[string]any{"type": "array", "items": obj(action), "minItems": 1, "maxItems": 32, "description": "Sequential actions in one sandbox. Each resolves against the preceding render. Use instead of actionID."}
	live := maps.Clone(action)
	live["id"] = str("running .bar component id")
	live["updatedAt"] = str("exact menubar_show timestamp, required with actionID")
	return append([]Tool{
		{
			Name:        "menubar_action",
			Description: "Invoke a live .bar action in the desktop app. Use menubar_show first. For toggle_desktop use event click for a keyed menu/button or change with a boolean actionArg for Switch. Verify with desktop_widget_list.",
			InputSchema: obj(live, "id"),
		},
		{
			Name:        "bar_inputs_set",
			Description: "Update declared .bar configuration fields without rewriting the source. Omitted fields are unchanged. Passwords are masked in the result.",
			InputSchema: obj(map[string]any{"id": str("saved .bar id"), "inputs": map[string]any{"type": "object"}}, "id", "inputs"),
		},
		{
			Name:        "component_notify",
			Description: "Send a real system notification for a saved, authorized desktop component. Requires <notifications/> or needs:[\"notifications\"]. For simulation use bar_run or script_run.",
			InputSchema: obj(map[string]any{"id": str("saved component id"), "title": str("required title"), "subtitle": str("optional subtitle"), "body": str("notification text"), "notificationID": str("optional replacement id within this component"), "silent": boolProp("suppress notification sound")}, "id", "title"),
		},
		{
			Name: "bar_guide",
			Description: "Read this before developing a .bar menubar component. Documents the XML schema, " +
				"permissions (including wildcard domains), inputs, ES module lifecycle, persistent CookieJar, " +
				"$metrix.storage / $metrix.cookies / localStorage APIs, VDOM components, and MCP test workflow.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "bar_list",
			Description: "List all .bar menubar components with metadata, permissions, input schemas, placements, cookie counts, and storage key counts.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "bar_get",
			Description: "Read one .bar component's XML source, parsed spec, placement, input values, cookie count, and storage keys.",
			InputSchema: obj(map[string]any{
				"id":             str(".bar component id"),
				"includeSecrets": boolProp("include password input values unmasked (default false)"),
			}, "id"),
		},
		{
			Name:        "bar_delete",
			Description: "Delete a user-created .bar component along with its persisted cookies, storage, and placement.",
			InputSchema: obj(map[string]any{
				"id": str(".bar component id"),
			}, "id"),
		},
		{
			Name:        "bar_check",
			Description: "Validate .bar XML, permissions, inputs, compile its ES module, and verify initial render(env) without saving. Reports trayIcon and panelSize including minHeight, maxHeight and dynamicHeight.",
			InputSchema: obj(map[string]any{
				"source": str("the .bar XML document"),
				"lang":   str("zh or en (default zh)"),
			}, "source"),
		},
		{
			Name: "bar_run",
			Description: "Execute a .bar component (by source or saved id) in an isolated sandbox with optional " +
				"mockFetch (supporting Set-Cookie), seed cookies/curl, storage, inputs, allowNetwork, theme, actionID and actionArg testing. " +
				"Never mutates on-disk cookies or storage.",
			InputSchema: obj(map[string]any{
				"source":            str(".bar XML source (optional if id is provided)"),
				"id":                str("saved .bar component id (optional if source is provided)"),
				"lang":              str("zh or en (default zh)"),
				"theme":             str("dark (default) or light"),
				"inputs":            map[string]any{"type": "object", "description": "optional input values map"},
				"cookies":           map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "optional seed cookies [{name, value, domain, path, secure, httpOnly, expires}]"},
				"cookieHeader":      str("optional Cookie header string (requires cookieURL)"),
				"cookieURL":         str("target URL for cookieHeader"),
				"curl":              str("optional curl command to extract seed cookies from"),
				"useSavedState":     boolProp("clone saved cookies and storage of id into sandbox memory without mutating disk"),
				"storage":           map[string]any{"type": "object", "description": "optional initial KV storage values"},
				"mockTask":          map[string]any{"type": "object", "description": "optional task.json snapshot for <task/> components. Replies stay in memory."},
				"mockFetch":         map[string]any{"type": "object", "description": "optional map of URL/prefix/'*' -> {status, headers, body, setCookie}"},
				"allowNetwork":      boolProp("allow real network calls for unmocked URLs (default false)"),
				"mockCommands":      map[string]any{"type": "object", "description": "optional map of command id/'*' -> mock cmdrun.Record for $metrix.command"},
				"mockCommandStyles": map[string]any{"type": "object", "description": "optional map of command id/'*' -> DisplayStyle for $metrix.command.style"},
				"allowCommands":     boolProp("allow executing saved desktop commands when unmocked (default false)"),
				"waitScheduled":     boolProp("wait for async scheduled(env) to settle (default true)"),
				"timeoutMs":         intProp("execution timeout in ms (500..15000, default 5000)"),
				"actionID":          str("optional panel/menu action ID (onClick/onChange/onSubmit) to invoke after initial render"),
				"steps":             steps,
				"actionArg":         map[string]any{"description": "optional JSON value passed as argument to onChange/onSubmit actionID (string, boolean, or number)"},
			}),
		},
		{
			Name:        "bar_templates",
			Description: "List .bar templates with design notes, including focus-plan for interactive forms, sortable tables and system notifications.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "bar_template_get",
			Description: "Read full XML source and design notes for one reference .bar style template by id.",
			InputSchema: obj(map[string]any{
				"id": str("template id from bar_templates"),
			}, "id"),
		},
		{
			Name: "bar_preview",
			Description: "Render a .bar component (by source or saved id) in an isolated headless sandbox to Light and/or Dark PNG screenshots " +
				"plus an automatic visual/contrast/layout audit report; stableSize panels render at their declared fixed height.",
			InputSchema: obj(map[string]any{
				"source":            str(".bar XML source (optional if id is provided)"),
				"id":                str("saved .bar component id (optional if source is provided)"),
				"lang":              str("zh, en, ja, or ru (default zh)"),
				"theme":             str("both (default), light, or dark"),
				"surface":           map[string]any{"type": "string", "enum": []string{"panel", "card", "detail"}, "description": "panel (default), card (Home, falls back to panel), or detail (full-window detail view)"},
				"scale":             intProp("render scale factor 1..3 (default 2)"),
				"width":             intProp("optional width override in DIP (220..640)"),
				"height":            intProp("optional height override in DIP (120..960)"),
				"outputDir":         str("optional directory where PNG files are written (defaults to temp dir)"),
				"inputs":            map[string]any{"type": "object", "description": "optional input values map"},
				"cookies":           map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "optional seed cookies"},
				"cookieHeader":      str("optional Cookie header string (requires cookieURL)"),
				"cookieURL":         str("target URL for cookieHeader"),
				"curl":              str("optional curl command to extract seed cookies from"),
				"useSavedState":     boolProp("clone saved cookies and storage of id into sandbox memory"),
				"storage":           map[string]any{"type": "object", "description": "optional initial KV storage values"},
				"mockTask":          map[string]any{"type": "object", "description": "optional task.json snapshot for <task/> components. Replies stay in memory."},
				"mockFetch":         map[string]any{"type": "object", "description": "optional mockFetch map"},
				"allowNetwork":      boolProp("allow real network calls (default false)"),
				"mockCommands":      map[string]any{"type": "object", "description": "optional mockCommands map"},
				"mockCommandStyles": map[string]any{"type": "object", "description": "optional map of command id/'*' -> DisplayStyle for $metrix.command.style"},
				"allowCommands":     boolProp("allow executing saved desktop commands (default false)"),
				"waitScheduled":     boolProp("wait for async scheduled(env) (default true)"),
				"timeoutMs":         intProp("execution timeout in ms (500..15000, default 5000)"),
				"actionID":          str("optional action ID to invoke before taking preview screenshot"),
				"steps":             steps,
				"actionArg":         map[string]any{"description": "optional argument for actionID (e.g. tab value or switch boolean)"},
				"offline":           boolProp("skip remote image/icon downloads during preview (default false)"),
				"renderTrayIcon":    boolProp("also render the menubar tray icon PNG to trayIconPath and validate it (default true)"),
				"includeImage":      boolProp("also return rendered PNG(s) as standard MCP image content blocks (default false)"),
			}),
		},
		{
			Name: "bar_icon_prepare",
			Description: "Convert and validate a menubar tray icon from a Lucide or Kubai name, inline SVG, local PNG/JPEG/WebP/SVG file, " +
				"remote image URL, or data URL into a Retina menubar-ready PNG data URL (with optional macOS monochrome template conversion) " +
				"and write a PNG preview file for visual inspection.",
			InputSchema: obj(map[string]any{
				"svg":          str("raw inline <svg>...</svg> or data:image/svg+xml string"),
				"filePath":     str("absolute path to a local PNG/JPEG/WebP/GIF/SVG icon file"),
				"url":          str("remote http(s):// icon URL to download and convert"),
				"dataUrl":      str("existing data:image/... base64 URL to resize/normalize"),
				"icon":         str("Lucide or Kubai icon name such as film, lucide:film or kubai:camera to rasterize at rest"),
				"referer":      str("optional Referer header when fetching url"),
				"template":     boolProp("convert to monochrome alpha mask for macOS menubar auto dark/light tinting (default true)"),
				"size":         intProp("target square pixel size 16..128 (default 36 = 2x Retina 18pt menubar)"),
				"outputPath":   str("optional PNG file path to write the visual preview (defaults to temp dir)"),
				"includeImage": boolProp("also return the rendered PNG as a standard MCP image content block (default false)"),
			}),
		},
		{
			Name:        "bar_cookies_get",
			Description: "Inspect persisted cookies for a .bar component (values masked by default).",
			InputSchema: obj(map[string]any{
				"id":            str(".bar component id"),
				"domain":        str("optional domain filter"),
				"includeValues": boolProp("return raw cookie values instead of masked values (default false)"),
			}, "id"),
		},
		{
			Name:        "bar_cookies_set",
			Description: "Import or set persisted cookies for a .bar component from a curl command, a Cookie header + url, or structured cookie objects.",
			InputSchema: obj(map[string]any{
				"id":           str(".bar component id"),
				"curl":         str("curl command containing -b or -H 'Cookie: ...'"),
				"cookieHeader": str("Cookie header string (e.g. 'a=1; b=2')"),
				"url":          str("target http/https URL when using cookieHeader"),
				"cookies":      map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "structured cookies [{name, value, domain, path, secure, httpOnly, expires}]"},
			}, "id"),
		},
		{
			Name:        "bar_cookies_clear",
			Description: "Clear persisted cookies for a .bar component (all cookies, or only those matching domain).",
			InputSchema: obj(map[string]any{
				"id":     str(".bar component id"),
				"domain": str("optional domain filter; omit to clear all"),
			}, "id"),
		},
		{
			Name:        "bar_storage_get",
			Description: "Read persisted KV storage for a .bar component (one key or all keys).",
			InputSchema: obj(map[string]any{
				"id":  str(".bar component id"),
				"key": str("optional key; omit to return all entries"),
			}, "id"),
		},
		{
			Name:        "bar_storage_set",
			Description: "Write one key or a map of values into a .bar component's persisted KV storage.",
			InputSchema: obj(map[string]any{
				"id":     str(".bar component id"),
				"key":    str("key name (with value)"),
				"value":  str("string value (with key)"),
				"values": map[string]any{"type": "object", "description": "map of key -> value pairs"},
			}, "id"),
		},
		{
			Name:        "bar_storage_clear",
			Description: "Delete one key or clear all persisted KV storage for a .bar component.",
			InputSchema: obj(map[string]any{
				"id":  str(".bar component id"),
				"key": str("optional key to delete; omit to clear all"),
			}, "id"),
		},
	}, barDetailTools()...)
}

func barAvailability(resolved spec.Resolved) map[string]any {
	system := caps.OS()
	return map[string]any{
		"platforms":      resolved.Platforms,
		"menuOnly":       resolved.MenuOnly,
		"supported":      resolved.SupportsOS(system),
		"home":           resolved.SupportsCard(system),
		"tray":           resolved.SupportsTray(system),
		"desktopWidget":  resolved.SupportsDesktopWidget(system),
		"desktopControl": resolved.SupportsDesktopControl(system),
	}
}

func savedBarAvailability(script store.Script, component bar.Spec) map[string]any {
	if component.ID == "" {
		return barAvailability(spec.Resolved{})
	}
	return barAvailability(spec.Resolve(spec.BarMeta(component)).ForScript(script))
}

func (s Server) callBar(name string, a map[string]any) (string, bool, error) {
	return s.callBarCtx(context.Background(), name, a)
}

func (s Server) callBarCtx(ctx context.Context, name string, a map[string]any) (string, bool, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return v
	}
	switch name {
	case "bar_guide":
		return BarGuide(), true, nil

	case "bar_list":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		set := st.Settings()
		type item struct {
			ID              string             `json:"id"`
			Title           string             `json:"title"`
			Version         string             `json:"version,omitempty"`
			Category        string             `json:"category,omitempty"`
			Icon            string             `json:"icon,omitempty"`
			Description     string             `json:"description,omitempty"`
			Platforms       []string           `json:"platforms,omitempty"`
			Availability    map[string]any     `json:"availability"`
			Origin          string             `json:"origin,omitempty"`
			Home            bool               `json:"home"`
			Refresh         string             `json:"refresh,omitempty"`
			Permissions     []string           `json:"permissions,omitempty"`
			CommandPerms    []string           `json:"commandPerms,omitempty"`
			Notifications   bool               `json:"notifications,omitempty"`
			CameraPreview   bool               `json:"cameraPreview,omitempty"`
			Inputs          []bar.InputSpec    `json:"inputs,omitempty"`
			Placement       store.BarPlacement `json:"placement"`
			CookieCount     int                `json:"cookieCount"`
			StorageKeyCount int                `json:"storageKeyCount"`
		}
		var out []item
		for _, sc := range st.Scripts() {
			if !sc.IsBar() {
				continue
			}
			sp, _ := bar.Parse(sc.Source)
			pl := mcpPlacementFor(sc.ID, true, set)
			jar, _ := bar.NewCookieJar(bar.CookiesPath(s.DataDir, sc.ID))
			kv, _ := bar.NewKVStore(bar.StoragePath(s.DataDir, sc.ID))
			cc, sk := 0, 0
			if jar != nil {
				cc = jar.Count()
			}
			if kv != nil {
				sk = kv.Count()
			}
			out = append(out, item{
				ID:              sc.ID,
				Title:           orStr(sp.Title, sc.Name),
				Version:         sp.Version,
				Category:        sp.Category,
				Icon:            sp.Icon,
				Description:     sp.Description,
				Platforms:       sp.Platforms,
				Availability:    savedBarAvailability(sc, sp),
				Origin:          sc.Origin,
				Home:            sc.Home,
				Refresh:         sp.Refresh,
				Permissions:     sp.Permissions,
				CommandPerms:    sp.CommandPerms,
				Notifications:   sp.NotificationPerm,
				CameraPreview:   sp.CameraPreviewPerm,
				Inputs:          sp.Inputs,
				Placement:       pl,
				CookieCount:     cc,
				StorageKeyCount: sk,
			})
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		return string(b), true, nil

	case "bar_get":
		id := strings.TrimSpace(str("id"))
		if id == "" {
			return "", true, fmt.Errorf("id 不能为空")
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, ok := st.Script(id)
		if !ok || !sc.IsBar() {
			return "", true, fmt.Errorf("没有 .bar 组件 %q", id)
		}
		sp, _ := bar.Parse(sc.Source)
		set := st.Settings()
		pl := mcpPlacementFor(id, true, set)
		var saved map[string]string
		saved = set.ParamsFor(id)
		inputs := bar.MergeInputs(sp, saved)
		if inc, _ := a["includeSecrets"].(bool); !inc {
			inputs = bar.MaskInputs(sp, inputs)
		}
		jar, _ := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id))
		kv, _ := bar.NewKVStore(bar.StoragePath(s.DataDir, id))
		cc := 0
		if jar != nil {
			cc = jar.Count()
		}
		var keys []string
		if kv != nil {
			keys = kv.Keys()
		}
		payload := map[string]any{
			"availability": savedBarAvailability(sc, sp),
			"id":           sc.ID,
			"name":         sc.Name,
			"origin":       sc.Origin,
			"home":         sc.Home,
			"spec":         sp,
			"source":       sc.Source,
			"placement":    pl,
			"inputs":       inputs,
			"cookieCount":  cc,
			"storageKeys":  keys,
		}
		if sp.TaskPerm && s.DataDir != "" {
			dir := bar.ComponentDataDir(s.DataDir, sc.ID)
			payload["taskPath"] = filepath.Join(dir, "task.json")
			payload["replyPath"] = filepath.Join(dir, "reply.json")
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "bar_delete":
		id := strings.TrimSpace(str("id"))
		if id == "" {
			return "", true, fmt.Errorf("id 不能为空")
		}
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, ok := st.Script(id)
		if !ok || !sc.IsBar() {
			return "", true, fmt.Errorf("没有 .bar 组件 %q", id)
		}
		if sc.Origin == store.OriginBuiltin || sc.Origin == store.OriginPlugin {
			return "", true, fmt.Errorf("内置 .bar 组件 %q 不能删除", id)
		}
		if err := st.DeleteScript(id); err != nil {
			return "", true, err
		}
		if dir := bar.ComponentDataDir(s.DataDir, id); dir != "" {
			_ = os.RemoveAll(dir)
		}
		s.notifyChange()
		return "已删除 .bar 组件 " + id, true, nil

	case "bar_check":
		source := str("source")
		lang := str("lang")
		switch lang {
		case "zh", "en", "ja", "ru":
		default:
			lang = "zh"
		}
		sp, snap, warnings, err := bar.CheckRender(source, lang)
		if err != nil {
			return "", true, err
		}
		trayIconInfo, trayIconWarnings := barTrayIconValidation(sp, snap)
		warnings = append(warnings, trayIconWarnings...)
		panelSize := barui.PanelSizing(snap)
		if panelSize.Stable && panelSize.Height <= 0 {
			warnings = append(warnings, "stableSize is set without preferredHeight. The menu bar defaults to 512 DIP within the height bounds.")
		}
		var dataFabricInfo map[string]any
		if rep, ferr := fabric.CheckSource(sp.ID, source, true); ferr == nil && rep.HasData {
			dataFabricInfo = map[string]any{
				"enabled":         true,
				"id":              rep.ID,
				"version":         rep.Version,
				"refs":            rep.Refs,
				"missingHandlers": rep.MissingHandlers,
				"warnings":        rep.Warnings,
				"decl":            rep.Decl,
			}
			warnings = append(warnings, rep.Warnings...)
		} else if ferr != nil {
			dataFabricInfo = map[string]any{"enabled": false, "error": ferr.Error()}
			warnings = append(warnings, "SB Data Fabric data() error: "+ferr.Error())
		} else {
			dataFabricInfo = map[string]any{"enabled": false}
		}
		detailValidation := bar.ValidateDetailTree(sp, snap)
		for _, issue := range detailValidation.Errors {
			warnings = append(warnings, fmt.Sprintf("detail %s (%s): %s", issue.Path, issue.Code, issue.Message))
		}
		payload := map[string]any{
			"availability":     savedBarAvailability(store.Script{SBAWindows: sp.SBAWindows}, sp),
			"ok":               true,
			"spec":             sp,
			"surfaces":         snap.SurfacesSummary(sp),
			"detailSize":       barui.DetailSizing(snap, sp),
			"detailValidation": detailValidation,
			"dataFabric":       dataFabricInfo,
			"warnings":         warnings,
			"trayIcon":         trayIconInfo,
			"panelSize":        panelSize,
			"preview": map[string]any{
				"actions":     bar.CollectActions(snap),
				"detail":      snap.Detail,
				"detailTexts": extractBarTexts(snap.Detail),
				"tray":        snap.Tray,
				"panel":       snap.Panel,
				"card":        snap.Card,
				"cardTexts":   extractBarTexts(snap.Card),
				"panelTexts":  extractBarTexts(snap.Panel),
				"logs":        snap.Logs,
			},
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "bar_run":
		return s.callBarRun(a)

	case "bar_templates":
		tpls := bar.Templates()
		type tplSummary struct {
			ID               string   `json:"id"`
			Name             string   `json:"name"`
			Style            string   `json:"style"`
			Category         string   `json:"category"`
			Icon             string   `json:"icon"`
			Description      string   `json:"description"`
			RecommendedWidth int      `json:"recommendedWidth"`
			Tags             []string `json:"tags"`
			Features         []string `json:"features"`
			DesignNotes      string   `json:"designNotes"`
		}
		out := make([]tplSummary, 0, len(tpls))
		for _, t := range tpls {
			out = append(out, tplSummary{
				ID:               t.ID,
				Name:             t.Name,
				Style:            t.Style,
				Category:         t.Category,
				Icon:             t.Icon,
				Description:      t.Description,
				RecommendedWidth: t.RecommendedWidth,
				Tags:             t.Tags,
				Features:         t.Features,
				DesignNotes:      t.DesignNotes,
			})
		}
		b, _ := json.MarshalIndent(map[string]any{
			"count":     len(out),
			"templates": out,
		}, "", "  ")
		return string(b), true, nil

	case "bar_template_get":
		id := strings.TrimSpace(str("id"))
		if id == "" {
			return "", true, fmt.Errorf("id 不能为空")
		}
		tpl, ok := bar.TemplateByID(id)
		if !ok {
			return "", true, fmt.Errorf("没有模板 %q（可用：%s）", id, strings.Join(bar.TemplateIDs(), ", "))
		}
		var sb strings.Builder
		enc := json.NewEncoder(&sb)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(tpl)
		return strings.TrimSpace(sb.String()), true, nil

	case "bar_preview":
		surface, _ := a["surface"].(string)
		return s.callBarPreviewCtx(ctx, a, surface)

	case "bar_icon_prepare":
		return s.callBarIconPrepareCtx(ctx, a)

	case "bar_cookies_get":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		jar, err := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		domFilter := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(str("domain")), "."))
		incVal, _ := a["includeValues"].(bool)
		type cookieItem struct {
			Name     string `json:"name"`
			Value    string `json:"value"`
			Domain   string `json:"domain"`
			Path     string `json:"path,omitempty"`
			Expires  string `json:"expires,omitempty"`
			Secure   bool   `json:"secure,omitempty"`
			HttpOnly bool   `json:"httpOnly,omitempty"`
		}
		var out []cookieItem
		for _, c := range jar.List() {
			if domFilter != "" {
				cd := strings.ToLower(strings.TrimPrefix(c.Domain, "."))
				if cd != domFilter && !strings.HasSuffix(cd, "."+domFilter) {
					continue
				}
			}
			val := bar.MaskValue(c.Value)
			if incVal {
				val = c.Value
			}
			exp := ""
			if !c.Expires.IsZero() {
				exp = c.Expires.UTC().Format(time.RFC3339)
			}
			out = append(out, cookieItem{
				Name: c.Name, Value: val, Domain: c.Domain, Path: c.Path,
				Expires: exp, Secure: c.Secure, HttpOnly: c.HttpOnly,
			})
		}
		payload := map[string]any{
			"id":      id,
			"count":   len(out),
			"cookies": out,
		}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "bar_cookies_set":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		jar, err := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		added := 0
		if curlCmd := strings.TrimSpace(str("curl")); curlCmd != "" {
			_, n, err := jar.ImportCurl(curlCmd)
			if err != nil {
				return "", true, err
			}
			added += n
		}
		if hdr := strings.TrimSpace(str("cookieHeader")); hdr != "" {
			u := strings.TrimSpace(str("url"))
			n, err := jar.SetHeader(u, hdr)
			if err != nil {
				return "", true, err
			}
			added += n
		}
		if rawList, ok := a["cookies"].([]any); ok && len(rawList) > 0 {
			n, err := applyCookieObjects(jar, rawList)
			if err != nil {
				return "", true, err
			}
			added += n
		}
		if added == 0 {
			return "", true, fmt.Errorf("请提供 curl、cookieHeader(+url) 或 cookies 数组")
		}
		s.notifyChange()
		return fmt.Sprintf("已为 %s 写入 %d 条 Cookie（当前共 %d 条）", id, added, jar.Count()), true, nil

	case "bar_cookies_clear":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		jar, err := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		dom := strings.TrimSpace(str("domain"))
		if err := jar.Clear(dom); err != nil {
			return "", true, err
		}
		s.notifyChange()
		if dom != "" {
			return fmt.Sprintf("已清空 %s 在域名 %s 下的 Cookie（剩余 %d 条）", id, dom, jar.Count()), true, nil
		}
		return fmt.Sprintf("已清空 %s 的全部 Cookie", id), true, nil

	case "bar_storage_get":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		kv, err := bar.NewKVStore(bar.StoragePath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		key := str("key")
		if key != "" {
			val, ok := kv.Get(key)
			payload := map[string]any{"id": id, "key": key, "found": ok, "value": val}
			b, _ := json.MarshalIndent(payload, "", "  ")
			return string(b), true, nil
		}
		payload := map[string]any{"id": id, "count": kv.Count(), "keys": kv.Keys(), "items": kv.All()}
		b, _ := json.MarshalIndent(payload, "", "  ")
		return string(b), true, nil

	case "bar_storage_set":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		kv, err := bar.NewKVStore(bar.StoragePath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		wrote := 0
		if k := str("key"); k != "" {
			v := fmt.Sprint(a["value"])
			if err := kv.Set(k, v); err != nil {
				return "", true, err
			}
			wrote++
		}
		if vals, ok := a["values"].(map[string]any); ok {
			for k, v := range vals {
				if err := kv.Set(k, fmt.Sprint(v)); err != nil {
					return "", true, err
				}
				wrote++
			}
		}
		if wrote == 0 {
			return "", true, fmt.Errorf("请提供 key+value 或 values 映射")
		}
		s.notifyChange()
		return fmt.Sprintf("已为 %s 写入 %d 条存储记录（共 %d 条）", id, wrote, kv.Count()), true, nil

	case "bar_storage_clear":
		id := strings.TrimSpace(str("id"))
		if err := validateBarID(id); err != nil {
			return "", true, err
		}
		kv, err := bar.NewKVStore(bar.StoragePath(s.DataDir, id))
		if err != nil {
			return "", true, err
		}
		key := str("key")
		if key != "" {
			if err := kv.Delete(key); err != nil {
				return "", true, err
			}
			s.notifyChange()
			return fmt.Sprintf("已从 %s 删除存储键 %s", id, key), true, nil
		}
		if err := kv.Clear(); err != nil {
			return "", true, err
		}
		s.notifyChange()
		return fmt.Sprintf("已清空 %s 的全部存储", id), true, nil
	}
	if out, handled, err := s.callBarDetailCtx(ctx, name, a); handled {
		return out, true, err
	}
	return "", false, nil
}

func validateBarID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return fmt.Errorf("非法的 .bar id %q", id)
	}
	return nil
}

func applyCookieObjects(jar *bar.CookieJar, rawList []any) (int, error) {
	added := 0
	for _, item := range rawList {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		c := bar.StoredCookie{
			Name:   fmt.Sprint(orVal(m["name"], "")),
			Value:  fmt.Sprint(orVal(m["value"], "")),
			Domain: fmt.Sprint(orVal(m["domain"], "")),
			Path:   fmt.Sprint(orVal(m["path"], "/")),
		}
		if b, ok := m["secure"].(bool); ok {
			c.Secure = b
		}
		if b, ok := m["httpOnly"].(bool); ok {
			c.HttpOnly = b
		}
		switch exp := m["expires"].(type) {
		case string:
			if exp != "" {
				if t, err := time.Parse(time.RFC3339, exp); err == nil {
					c.Expires = t
				}
			}
		case float64:
			if exp > 1e11 {
				c.Expires = time.UnixMilli(int64(exp))
			} else if exp > 0 {
				c.Expires = time.Unix(int64(exp), 0)
			}
		}
		if err := jar.Set(c); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}

func orVal(v, fallback any) any {
	if v == nil {
		return fallback
	}
	return v
}

type mockFetchSpec struct {
	Status    int
	Headers   map[string]string
	SetCookie []string
	Body      string
}

type recordedFetch struct {
	Method      string   `json:"method"`
	URL         string   `json:"url"`
	HasCookie   bool     `json:"hasCookie"`
	CookieNames []string `json:"cookieNames,omitempty"`
	Status      int      `json:"status,omitempty"`
	Mocked      bool     `json:"mocked"`
	Error       string   `json:"error,omitempty"`
}

type barSandboxTransport struct {
	mocks        map[string]mockFetchSpec
	allowNetwork bool
	base         http.RoundTripper

	mu       sync.Mutex
	requests []recordedFetch
}

func (t *barSandboxTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	var cookieNames []string
	for _, c := range req.Cookies() {
		cookieNames = append(cookieNames, c.Name)
	}
	rec := recordedFetch{
		Method:      req.Method,
		URL:         u,
		HasCookie:   req.Header.Get("Cookie") != "",
		CookieNames: cookieNames,
	}

	sourceName := bar.SourceRequestName(req)
	if sourceName != "" {
		rec.URL = "source:" + sourceName
	}
	if spec, ok := t.matchMock(u); ok {
		rec.Mocked = true
		rec.Status = spec.Status
		if rec.Status == 0 {
			rec.Status = http.StatusOK
		}
		hdr := http.Header{}
		for k, v := range spec.Headers {
			if strings.EqualFold(k, "Set-Cookie") {
				hdr.Add("Set-Cookie", v)
			} else {
				hdr.Set(k, v)
			}
		}
		for _, sc := range spec.SetCookie {
			hdr.Add("Set-Cookie", sc)
		}
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", "application/json")
		}
		t.appendRec(rec)
		return &http.Response{
			StatusCode: rec.Status,
			Status:     fmt.Sprintf("%d %s", rec.Status, http.StatusText(rec.Status)),
			Header:     hdr,
			Body:       io.NopCloser(strings.NewReader(spec.Body)),
			Request:    req,
		}, nil
	}

	if !t.allowNetwork {
		err := errors.New("network disabled in bar_run sandbox (provide mockFetch or set allowNetwork: true)")
		rec.Error = err.Error()
		t.appendRec(rec)
		return nil, err
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err != nil {
		rec.Error = err.Error()
		if sourceName != "" {
			rec.Error = "source request failed"
		}
	} else {
		rec.Status = resp.StatusCode
	}
	t.appendRec(rec)
	return resp, err
}

func (t *barSandboxTransport) matchMock(u string) (mockFetchSpec, bool) {
	if len(t.mocks) == 0 {
		return mockFetchSpec{}, false
	}
	if spec, ok := t.mocks[u]; ok {
		return spec, true
	}
	bestKey := ""
	for k := range t.mocks {
		if k == "*" {
			continue
		}
		if strings.HasPrefix(u, k) && len(k) > len(bestKey) {
			bestKey = k
		}
	}
	if bestKey != "" {
		return t.mocks[bestKey], true
	}
	if spec, ok := t.mocks["*"]; ok {
		return spec, true
	}
	return mockFetchSpec{}, false
}

func (t *barSandboxTransport) appendRec(r recordedFetch) {
	t.mu.Lock()
	t.requests = append(t.requests, r)
	t.mu.Unlock()
}

func (t *barSandboxTransport) snapshot() []recordedFetch {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]recordedFetch(nil), t.requests...)
}

func parseMockFetch(raw map[string]any) map[string]mockFetchSpec {
	if len(raw) == 0 {
		return nil
	}
	out := make(map[string]mockFetchSpec, len(raw))
	for pattern, v := range raw {
		var sp mockFetchSpec
		switch x := v.(type) {
		case string:
			sp.Status = http.StatusOK
			sp.Body = x
		case map[string]any:
			if st, ok := x["status"].(float64); ok {
				sp.Status = int(st)
			}
			if sp.Status == 0 {
				sp.Status = http.StatusOK
			}
			if hm, ok := x["headers"].(map[string]any); ok {
				sp.Headers = map[string]string{}
				for hk, hv := range hm {
					sp.Headers[hk] = fmt.Sprint(hv)
				}
			}
			switch sc := x["setCookie"].(type) {
			case string:
				if sc != "" {
					sp.SetCookie = append(sp.SetCookie, sc)
				}
			case []any:
				for _, item := range sc {
					if s := fmt.Sprint(item); s != "" {
						sp.SetCookie = append(sp.SetCookie, s)
					}
				}
			}
			if b, has := x["body"]; has && b != nil {
				switch bv := b.(type) {
				case string:
					sp.Body = bv
				default:
					mb, _ := json.Marshal(bv)
					sp.Body = string(mb)
				}
			}
		}
		out[pattern] = sp
	}
	return out
}

type recordedCommandCall struct {
	CommandID string            `json:"commandId"`
	Params    map[string]string `json:"params,omitempty"`
	Mocked    bool              `json:"mocked"`
	OK        bool              `json:"ok"`
	Error     string            `json:"error,omitempty"`
}

type barSandboxCommandBridge struct {
	dataDir    string
	mocks      map[string]cmdrun.Record
	mockStyles map[string]*cmdrun.DisplayStyle
	allowLive  bool

	mu      sync.Mutex
	history map[string][]cmdrun.Record
	calls   []recordedCommandCall
}

func (b *barSandboxCommandBridge) seedFromDisk(perms []string) {
	if b.dataDir == "" || len(perms) == 0 {
		return
	}
	hs := cmdrun.NewHistoryStore(filepath.Join(b.dataDir, "commands"))
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.history == nil {
		b.history = map[string][]cmdrun.Record{}
	}
	for _, id := range perms {
		id = strings.TrimSpace(id)
		if id == "" || id == "*" {
			continue
		}
		if recs, err := hs.Recent(id, 50); err == nil && len(recs) > 0 {
			b.history[id] = recs
		}
	}
}

func (b *barSandboxCommandBridge) Run(ctx context.Context, id string, params map[string]string) (cmdrun.Record, error) {
	call := recordedCommandCall{CommandID: id, Params: params}
	if rec, ok := b.matchMock(id); ok {
		call.Mocked = true
		rec.CommandID = id
		if rec.ID == "" {
			rec.ID = fmt.Sprintf("mock-%d", time.Now().UnixMilli())
		}
		if rec.T == 0 {
			rec.T = time.Now().UnixMilli()
		}
		if rec.Trigger == "" {
			rec.Trigger = "bar"
		}
		if len(params) > 0 {
			cp := make(map[string]string, len(params))
			for k, v := range params {
				cp[k] = v
			}
			rec.Params = cp
		}
		call.OK = rec.OK
		call.Error = rec.Error
		b.mu.Lock()
		if b.history == nil {
			b.history = map[string][]cmdrun.Record{}
		}
		b.history[id] = append([]cmdrun.Record{rec}, b.history[id]...)
		b.calls = append(b.calls, call)
		b.mu.Unlock()
		return rec, nil
	}
	if !b.allowLive {
		err := errors.New("commands disabled in bar_run sandbox (provide mockCommands or set allowCommands: true)")
		call.Error = err.Error()
		b.mu.Lock()
		b.calls = append(b.calls, call)
		b.mu.Unlock()
		return cmdrun.Record{}, err
	}
	st, err := store.Open(b.dataDir)
	if err != nil {
		call.Error = err.Error()
		b.mu.Lock()
		b.calls = append(b.calls, call)
		b.mu.Unlock()
		return cmdrun.Record{}, err
	}
	sp, ok := st.Command(id)
	if !ok {
		err := fmt.Errorf("command %q not found", id)
		call.Error = err.Error()
		b.mu.Lock()
		b.calls = append(b.calls, call)
		b.mu.Unlock()
		return cmdrun.Record{}, err
	}
	runner := cmdrun.NewRunner(nil, func(x cmdrun.Spec) bool {
		return cmdrun.IsTrustedBuiltin(x) || st.Settings().AllowExec
	})
	rec, err := runner.Run(ctx, sp, params, "bar")
	if err != nil {
		call.Error = err.Error()
		b.mu.Lock()
		b.calls = append(b.calls, call)
		b.mu.Unlock()
		return cmdrun.Record{}, err
	}
	call.OK = rec.OK
	call.Error = rec.Error
	b.mu.Lock()
	if b.history == nil {
		b.history = map[string][]cmdrun.Record{}
	}
	b.history[id] = append([]cmdrun.Record{rec}, b.history[id]...)
	b.calls = append(b.calls, call)
	b.mu.Unlock()
	return rec, nil
}

func (b *barSandboxCommandBridge) Latest(id string) (cmdrun.Record, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	recs := b.history[id]
	if len(recs) == 0 {
		return cmdrun.Record{}, false, nil
	}
	return recs[0], true, nil
}

func (b *barSandboxCommandBridge) History(id string, limit int) ([]cmdrun.Record, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	recs := b.history[id]
	if len(recs) == 0 {
		return nil, nil
	}
	if limit <= 0 || limit >= len(recs) {
		return append([]cmdrun.Record(nil), recs...), nil
	}
	return append([]cmdrun.Record(nil), recs[:limit]...), nil
}

func (b *barSandboxCommandBridge) matchMock(id string) (cmdrun.Record, bool) {
	if r, ok := b.mocks[id]; ok {
		return r, true
	}
	if r, ok := b.mocks["*"]; ok {
		return r, true
	}
	return cmdrun.Record{}, false
}

func (b *barSandboxCommandBridge) callsSnapshot() []recordedCommandCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]recordedCommandCall(nil), b.calls...)
}

func (b *barSandboxCommandBridge) Style(id string) (*cmdrun.DisplayStyle, bool) {
	b.mu.Lock()
	if b.mockStyles != nil {
		if ds, ok := b.mockStyles[id]; ok && ds != nil {
			cp := ds.Clone()
			b.mu.Unlock()
			return cp, true
		}
		if ds, ok := b.mockStyles["*"]; ok && ds != nil {
			cp := ds.Clone()
			b.mu.Unlock()
			return cp, true
		}
	}
	b.mu.Unlock()
	if b.dataDir == "" {
		return nil, false
	}
	st, err := store.Open(b.dataDir)
	if err != nil {
		return nil, false
	}
	sp, ok := st.Command(id)
	if !ok || sp.Display == nil {
		return nil, false
	}
	return sp.Display.Clone(), true
}

func parseMockCommands(v any) map[string]cmdrun.Record {
	rawMap, ok := v.(map[string]any)
	if !ok || len(rawMap) == 0 {
		return nil
	}
	out := make(map[string]cmdrun.Record, len(rawMap))
	for k, item := range rawMap {
		b, err := json.Marshal(item)
		if err != nil {
			continue
		}
		var rec cmdrun.Record
		if err := json.Unmarshal(b, &rec); err == nil {
			out[k] = rec
		}
	}
	return out
}

func parseMockCommandStyles(v any) map[string]*cmdrun.DisplayStyle {
	rawMap, ok := v.(map[string]any)
	if !ok || len(rawMap) == 0 {
		return nil
	}
	out := make(map[string]*cmdrun.DisplayStyle, len(rawMap))
	for k, item := range rawMap {
		ds, err := parseDisplayStyleMap(item)
		if err == nil && ds != nil {
			_ = ds.NormalizeAndValidate()
			out[k] = ds
		}
	}
	return out
}

type barSandboxResult struct {
	Spec          bar.Spec
	Warnings      []string
	Instance      *bar.Instance
	Jar           *bar.CookieJar
	KV            *bar.KVStore
	Transport     *barSandboxTransport
	Commands      *barSandboxCommandBridge
	Timeout       time.Duration
	Settled       bool
	ActionInvoked bool
	OpenedURLs    func() []string
	CopiedTexts   func() []string
	Notifications func() []notify.Message
	Steps         []bar.ActionInfo
}

func (s Server) startBarSandbox(a map[string]any, initialTheme string) (*barSandboxResult, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return v
	}
	source := str("source")
	id := strings.TrimSpace(str("id"))
	var savedInputs map[string]string
	var savedScript store.Script
	var pinned bool
	if source == "" && id != "" {
		st, err := store.Open(s.DataDir)
		if err != nil {
			return nil, err
		}
		sc, ok := st.Script(id)
		if !ok || !sc.IsBar() {
			return nil, fmt.Errorf("没有 .bar 组件 %q", id)
		}
		source = sc.Source
		set := st.Settings()
		savedScript, pinned = sc, desktopPinned(set, id)
		savedInputs = set.ParamsFor(id)
	}
	if strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("请提供 source 或 id")
	}

	lang := str("lang")
	switch lang {
	case "zh", "en", "ja", "ru":
	default:
		lang = "zh"
	}
	sp, _, warnings, err := bar.CheckRender(source, lang)
	if err != nil {
		return nil, err
	}
	if id == "" {
		id = sp.ID
	}

	inputs := map[string]string{}
	for k, v := range savedInputs {
		inputs[k] = v
	}
	if rawIn, ok := a["inputs"].(map[string]any); ok {
		for k, v := range rawIn {
			inputs[k] = fmt.Sprint(v)
		}
	}

	useSaved, _ := a["useSavedState"].(bool)
	var jar *bar.CookieJar
	var kv *bar.KVStore
	if useSaved && id != "" {
		if diskJar, err := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id)); err == nil {
			jar = diskJar.CloneInMemory()
		}
		if diskKV, err := bar.NewKVStore(bar.StoragePath(s.DataDir, id)); err == nil {
			kv = diskKV.CloneInMemory()
		}
	}
	if jar == nil {
		jar, _ = bar.NewCookieJar("")
	}
	if kv == nil {
		kv, _ = bar.NewKVStore("")
	}

	if rawList, ok := a["cookies"].([]any); ok && len(rawList) > 0 {
		if _, err := applyCookieObjects(jar, rawList); err != nil {
			return nil, err
		}
	}
	if hdr := strings.TrimSpace(str("cookieHeader")); hdr != "" {
		if _, err := jar.SetHeader(str("cookieURL"), hdr); err != nil {
			return nil, err
		}
	}
	if curlCmd := strings.TrimSpace(str("curl")); curlCmd != "" {
		if _, _, err := jar.ImportCurl(curlCmd); err != nil {
			return nil, err
		}
	}
	if rawStorage, ok := a["storage"].(map[string]any); ok {
		for k, v := range rawStorage {
			if err := kv.Set(k, fmt.Sprint(v)); err != nil {
				return nil, err
			}
		}
	}

	var mocks map[string]mockFetchSpec
	if rawMock, ok := a["mockFetch"].(map[string]any); ok {
		mocks = parseMockFetch(rawMock)
	}
	allowNetwork, _ := a["allowNetwork"].(bool)
	mockCmds := parseMockCommands(a["mockCommands"])
	mockStyles := parseMockCommandStyles(a["mockCommandStyles"])
	allowCommands, _ := a["allowCommands"].(bool)
	if allowCommands && s.readOnly() {
		return nil, errors.New("allowCommands requires a writable MCP server")
	}
	offline := !allowNetwork && len(mocks) == 0 && !allowCommands && len(mockCmds) == 0

	waitScheduled := true
	if ws, ok := a["waitScheduled"].(bool); ok {
		waitScheduled = ws
	}
	timeout := 5 * time.Second
	if tm, ok := a["timeoutMs"].(float64); ok && tm > 0 {
		ms := int(tm)
		if ms < 500 {
			ms = 500
		} else if ms > 15000 {
			ms = 15000
		}
		timeout = time.Duration(ms) * time.Millisecond
	}

	themeName := strings.ToLower(strings.TrimSpace(initialTheme))
	if themeName != "light" {
		themeName = "dark"
	}

	tr := &barSandboxTransport{mocks: mocks, allowNetwork: allowNetwork}
	cmdBridge := &barSandboxCommandBridge{
		dataDir:    s.DataDir,
		mocks:      mockCmds,
		mockStyles: mockStyles,
		allowLive:  allowCommands,
	}
	if useSaved {
		cmdBridge.seedFromDisk(sp.CommandPerms)
	}
	var mu sync.Mutex
	var openedURLs []string
	var copiedTexts []string
	var notifications []notify.Message
	var mockTask json.RawMessage
	if task := a["mockTask"]; task != nil {
		if !sp.TaskPerm {
			return nil, errors.New("mockTask requires <permissions><task/></permissions>")
		}
		mockTask, err = json.Marshal(task)
		if err != nil {
			return nil, err
		}
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		DesktopPinned:         pinned,
		DisableDesktopControl: !spec.Resolve(spec.BarMeta(sp)).ForScript(savedScript).SupportsDesktopControl(caps.OS()),

		MockTask: mockTask,
		Client:   &http.Client{Timeout: timeout, Transport: tr},
		Inputs:   inputs,
		Lang:     lang,
		Theme:    themeName,
		Offline:  offline,
		Cookies:  jar,
		Storage:  kv,
		Commands: cmdBridge,
		OnNotify: func(_ context.Context, msg notify.Message) <-chan error {
			mu.Lock()
			notifications = append(notifications, msg)
			mu.Unlock()
			return nil
		},
		OnOpenURL: func(u string) {
			mu.Lock()
			openedURLs = append(openedURLs, u)
			mu.Unlock()
		},
		OnCopyText: func(txt string) {
			mu.Lock()
			copiedTexts = append(copiedTexts, txt)
			mu.Unlock()
		},
	})
	if err != nil {
		return nil, err
	}

	settled := true
	if waitScheduled {
		settled = inst.WaitIdle(timeout)
	}

	actionID := strings.TrimSpace(str("actionID"))
	actionInvoked := false
	var invoked []bar.ActionInfo
	if raw, exists := a["steps"]; exists {
		steps, ok := raw.([]any)
		if !ok || len(steps) < 1 || len(steps) > 32 || actionID != "" || !settled {
			inst.Close()
			return nil, errors.New("steps requires 1..32 actions, no actionID and a settled initial render")
		}
		deadline := time.Now().Add(timeout)
		for index, item := range steps {
			step, _ := item.(map[string]any)
			act, snap, err := runBarAction(inst, step, false, deadline)
			if err == nil && waitScheduled {
				remaining := time.Until(deadline)
				if remaining <= 0 || !inst.WaitIdle(remaining) {
					err = context.DeadlineExceeded
				}
			}
			if err == nil && snap.Error != "" {
				err = errors.New(snap.Error)
			}
			if err != nil {
				inst.Close()
				return nil, fmt.Errorf("step %d: %w", index+1, err)
			}
			invoked = append(invoked, act)
		}
		actionInvoked = true
	} else if actionID != "" {
		actionArg := a["actionArg"]
		if _, ok := inst.InvokeActionSyncWithArg(actionID, actionArg, timeout); ok {
			actionInvoked = true
			if waitScheduled {
				settled = inst.WaitIdle(timeout)
			}
		}
	}

	return &barSandboxResult{
		Spec:          sp,
		Warnings:      warnings,
		Instance:      inst,
		Jar:           jar,
		KV:            kv,
		Transport:     tr,
		Commands:      cmdBridge,
		Timeout:       timeout,
		Settled:       settled,
		ActionInvoked: actionInvoked,
		Steps:         invoked,
		Notifications: func() []notify.Message {
			mu.Lock()
			defer mu.Unlock()
			return append([]notify.Message{}, notifications...)
		},
		OpenedURLs: func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), openedURLs...)
		},
		CopiedTexts: func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), copiedTexts...)
		},
	}, nil
}

func (s Server) callBarRun(a map[string]any) (string, bool, error) {
	themeArg, _ := a["theme"].(string)
	sb, err := s.startBarSandbox(a, themeArg)
	if err != nil {
		return "", true, err
	}
	defer sb.Instance.Close()

	snap := sb.Instance.Snapshot()
	actions := bar.CollectActions(snap)
	runTrayIcon, _ := barTrayIconValidation(sb.Spec, snap)

	cookieSummary := make([]map[string]any, 0)
	for _, c := range sb.Jar.List() {
		cookieSummary = append(cookieSummary, map[string]any{
			"name":        c.Name,
			"domain":      c.Domain,
			"path":        c.Path,
			"secure":      c.Secure,
			"httpOnly":    c.HttpOnly,
			"maskedValue": bar.MaskValue(c.Value),
		})
	}
	sort.Slice(cookieSummary, func(i, j int) bool {
		return fmt.Sprint(cookieSummary[i]["name"]) < fmt.Sprint(cookieSummary[j]["name"])
	})

	payload := map[string]any{
		"id":            sb.Spec.ID,
		"settled":       sb.Settled,
		"actionInvoked": sb.ActionInvoked,
		"desktopPinned": sb.Instance.DesktopPinned(),
		"tray":          snap.Tray,
		"trayIcon":      runTrayIcon,
		"panelSize":     barui.PanelSizing(snap),
		"panel":         snap.Panel,
		"card":          snap.Card,
		"cardTexts":     extractBarTexts(snap.Card),
		"detail":        snap.Detail,
		"notifications": sb.Notifications(),
		"steps":         sb.Steps,
		"panelTexts":    extractBarTexts(snap.Panel),
		"actions":       actions,
		"logs":          snap.Logs,
		"error":         snap.Error,
		"cookies":       cookieSummary,
		"storage":       sb.KV.All(),
		"requests":      sb.Transport.snapshot(),
		"commandCalls":  sb.Commands.callsSnapshot(),
		"openedURLs":    sb.OpenedURLs(),
		"copiedTexts":   sb.CopiedTexts(),
		"warnings":      sb.Warnings,
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}

func (s Server) callBarPreview(a map[string]any, surface string) (string, bool, error) {
	return s.callBarPreviewCtx(context.Background(), a, surface)
}

func (s Server) callBarPreviewCtx(ctx context.Context, a map[string]any, surface string) (string, bool, error) {
	if surface == "" {
		surface = "panel"
	}
	if surface != "panel" && surface != "card" && surface != "detail" {
		return "", true, fmt.Errorf("unknown preview surface %q (panel, card, or detail)", surface)
	}
	includeImage, _ := a["includeImage"].(bool)
	themeMode := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["theme"], "both"))))
	var themes []string
	switch themeMode {
	case "both", "":
		themes = []string{"dark", "light"}
	case "dark", "light":
		themes = []string{themeMode}
	default:
		return "", true, fmt.Errorf("未知 theme %q（可选 both / light / dark）", themeMode)
	}
	viewport := "desktop"
	if surface == "detail" {
		viewport = strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["viewport"], "desktop"))))
		switch viewport {
		case "":
			viewport = "desktop"
		case "desktop", "narrow", "custom":
		default:
			return "", true, fmt.Errorf("unknown viewport %q (allowed: desktop, narrow, custom)", viewport)
		}
	}

	sb, err := s.startBarSandbox(a, themes[0])
	if err != nil {
		return "", true, err
	}
	defer sb.Instance.Close()

	scale := float32(2)
	if sc, ok := a["scale"].(float64); ok && sc >= 1 && sc <= 3 {
		scale = float32(sc)
	}
	width, height := 0, 0
	if viewport == "narrow" {
		width, height = 390, 844
	}
	if w, ok := a["width"].(float64); ok && w > 0 {
		width = int(w)
	}
	if h, ok := a["height"].(float64); ok && h > 0 {
		height = int(h)
	}

	outDir, _ := a["outputDir"].(string)
	outDir = strings.TrimSpace(outDir)
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "scriptboard-bar-preview")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", true, err
	}

	safeID := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, sb.Spec.ID)
	if safeID == "" {
		safeID = "bar-preview"
		if surface == "detail" {
			safeID = "bar-detail"
		}
	}
	if surface != "panel" {
		safeID += "-" + surface
	}
	if viewport == "narrow" {
		safeID += "-narrow"
	}

	offline, _ := a["offline"].(bool)
	opts := barui.PreviewOptions{Width: width, Height: height, Scale: scale, LoadRemoteImages: !offline, IconLookup: previewIconLookup}
	if s.DataDir != "" {
		opts.ImageCacheDir = filepath.Join(s.DataDir, "cache", "bar-images")
	}
	if surface == "detail" {
		opts.Surface, opts.Spec = surface, sb.Spec
	} else {
		if surface == "panel" {
			opts.Material = sb.Spec.Material
		}
		opts.PanelOpacity = sb.Spec.Opacity
		opts.BackgroundTint = sb.Spec.BackgroundTint
		opts.BlurRadius = sb.Spec.BlurRadius
	}

	var primaryRes barui.PreviewResult
	var primarySnap bar.Snapshot
	var imageOrder []string
	var imageWarnings []string
	payload := map[string]any{"darkPath": "", "lightPath": ""}
	for index, theme := range themes {
		sb.Instance.SetAppearance(theme, false)
		sb.Instance.WaitIdle(sb.Timeout)
		snap := sb.Instance.Snapshot()
		if surface == "card" {
			snap.Panel = snap.CardNode()
			snap.Card = nil
		}
		opts.Dark = theme == "dark"
		res, err := barui.RenderPreview(snap, opts)
		if err != nil {
			return "", true, err
		}
		path := filepath.Join(outDir, safeID+"-"+theme+".png")
		if err := os.WriteFile(path, res.PNG, 0o644); err != nil {
			return "", true, err
		}
		payload[theme+"Path"] = path
		if includeImage {
			if ok, warn := emitMCPImage(ctx, "image/png", res.PNG); ok {
				imageOrder = append(imageOrder, theme)
			} else if warn != "" {
				imageWarnings = append(imageWarnings, theme+": "+warn)
			}
		}
		if index == 0 || (surface != "detail" && primarySnap.Panel == nil) {
			primaryRes = res
			primarySnap = snap
		}
	}

	payload["id"] = sb.Spec.ID
	payload["surface"] = surface
	payload["settled"] = sb.Settled
	payload["actionInvoked"] = sb.ActionInvoked
	payload["desktopPinned"] = sb.Instance.DesktopPinned()
	payload["width"] = primaryRes.Width
	payload["height"] = primaryRes.Height
	payload["measuredHeight"] = primaryRes.MeasuredHeight
	payload["pixelWidth"] = primaryRes.PixelWidth
	payload["pixelHeight"] = primaryRes.PixelHeight
	payload["scale"] = primaryRes.Scale
	payload["notifications"] = sb.Notifications()
	payload["steps"] = sb.Steps
	payload["logs"] = primarySnap.Logs
	payload["error"] = primarySnap.Error
	payload["warnings"] = sb.Warnings
	if surface == "detail" {
		payload["viewport"] = viewport
		payload["renderedTexts"] = primaryRes.Texts
		payload["validation"], _ = addDetailFields(payload, sb.Spec, primarySnap)
	} else {
		payload["actions"] = bar.CollectActions(primarySnap)
		payload["panelSize"] = barui.PanelSizing(primarySnap)
		payload["tray"] = primarySnap.Tray
		payload["panelTexts"] = extractBarTexts(primarySnap.Panel)
		audit := barui.AuditSnapshot(primarySnap, sb.Spec)
		if height > 0 && primaryRes.MeasuredHeight > height {
			audit.Warnings = append(audit.Warnings, fmt.Sprintf("panel content height %dpx exceeds fixed height %dpx", primaryRes.MeasuredHeight, height))
			audit.OK = false
		}
		renderIcon, specified := a["renderTrayIcon"].(bool)
		if !specified || renderIcon {
			iconPath, trayPNG, iconInfo := previewTrayIcon(sb.Spec.Icon, primarySnap, opts, filepath.Join(outDir, safeID+"-tray.png"), &audit)
			payload["trayIconPath"], payload["trayIcon"] = iconPath, iconInfo
			if includeImage && len(trayPNG) > 0 {
				if ok, warn := emitMCPImage(ctx, "image/png", trayPNG); ok {
					imageOrder = append(imageOrder, "trayIcon")
				} else if warn != "" {
					imageWarnings = append(imageWarnings, "trayIcon: "+warn)
				}
			}
		} else {
			payload["trayIconPath"], payload["trayIcon"] = "", nil
		}
		payload["audit"] = audit
	}
	if includeImage {
		payload["imagesIncluded"] = len(imageOrder)
		payload["imageOrder"] = imageOrder
		if len(imageWarnings) > 0 {
			payload["imageWarnings"] = imageWarnings
		}
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	return string(encoded), true, err
}

func previewTrayIcon(icon string, snap bar.Snapshot, opts barui.PreviewOptions, path string, audit *barui.VisualAudit) (string, []byte, map[string]any) {
	template := true
	if snap.Tray != nil {
		if strings.TrimSpace(snap.Tray.Icon) != "" {
			icon = snap.Tray.Icon
		}
		template = snap.Tray.IconTemplate
	}
	if strings.TrimSpace(icon) == "" {
		return "", nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result := barui.RenderTrayIcon(ctx, icon, barui.TrayIconOptions{
		Size:         36,
		Template:     template,
		Ink:          color.NRGBA{A: 255},
		IconLookup:   previewIconLookup,
		CacheDir:     opts.ImageCacheDir,
		Offline:      !opts.LoadRemoteImages,
		AllowNetwork: opts.LoadRemoteImages,
	})
	info := map[string]any{
		"kind":     string(result.Kind),
		"template": result.Template,
		"width":    result.Width,
		"height":   result.Height,
		"ok":       result.Err == nil && len(result.PNG) > 0,
	}
	if result.Err != nil {
		info["error"] = result.Err.Error()
		audit.Warnings = append(audit.Warnings, fmt.Sprintf("tray.icon (%s) failed to render: %v", result.Kind, result.Err))
		audit.OK = false
	} else if len(result.PNG) > 0 && os.WriteFile(path, result.PNG, 0o644) == nil {
		return path, result.PNG, info
	}
	return "", nil, info
}

func (s Server) callBarIconPrepare(a map[string]any) (string, bool, error) {
	return s.callBarIconPrepareCtx(context.Background(), a)
}

func (s Server) callBarIconPrepareCtx(ctx context.Context, a map[string]any) (string, bool, error) {
	strArg := func(k string) string {
		if v, ok := a[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	svgIn := strArg("svg")
	filePath := strArg("filePath")
	remoteURL := strArg("url")
	dataURL := strArg("dataUrl")
	iconName := strArg("icon")
	referer := strArg("referer")
	outputPath := strArg("outputPath")

	template := true
	if v, ok := a["template"].(bool); ok {
		template = v
	}
	size := 36
	if v, ok := a["size"].(float64); ok && v > 0 {
		size = int(v)
	}
	if size < 16 {
		size = 16
	}
	if size > 128 {
		size = 128
	}

	cacheDir := ""
	if s.DataDir != "" {
		cacheDir = filepath.Join(s.DataDir, "cache", "bar-images")
	}
	ink := color.NRGBA{A: 255}

	var pngBytes []byte
	var cleanSVG string
	var kind string

	switch {
	case svgIn != "":
		kind = "svg"
		if extracted, ok := barui.ExtractTraySVG(svgIn); ok {
			cleanSVG = extracted
		}
		res := barui.RenderTrayIcon(context.Background(), svgIn, barui.TrayIconOptions{
			Size:     size,
			Template: template,
			Ink:      ink,
		})
		if res.Err != nil {
			return "", true, res.Err
		}
		pngBytes = res.PNG

	case filePath != "":
		kind = "file"
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return "", true, fmt.Errorf("read filePath: %w", err)
		}
		if len(raw) > 6<<20 {
			return "", true, errors.New("icon file exceeds 6 MiB limit")
		}
		if extracted, ok := barui.ExtractTraySVG(string(raw)); ok {
			cleanSVG = extracted
		}
		b, err := barui.RenderRawBytesToTrayPNG(raw, size, template, ink)
		if err != nil {
			return "", true, err
		}
		pngBytes = b

	case dataURL != "":
		kind = "data-url"
		if extracted, ok := barui.ExtractTraySVG(dataURL); ok {
			cleanSVG = extracted
		}
		res := barui.RenderTrayIcon(context.Background(), dataURL, barui.TrayIconOptions{
			Size:     size,
			Template: template,
			Ink:      ink,
		})
		if res.Err != nil {
			return "", true, res.Err
		}
		pngBytes = res.PNG

	case remoteURL != "":
		kind = "remote"
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		res := barui.RenderTrayIcon(ctx, remoteURL, barui.TrayIconOptions{
			Size:         size,
			Template:     template,
			Ink:          ink,
			CacheDir:     cacheDir,
			Referer:      referer,
			AllowNetwork: true,
		})
		if res.Err != nil {
			return "", true, res.Err
		}
		pngBytes = res.PNG

	case iconName != "":
		kind = "lucide"
		if strings.HasPrefix(iconName, "kubai:") {
			if !kubai.Has(iconName) {
				return "", true, fmt.Errorf("unknown Kubai icon %q", iconName)
			}
			kind = "kubai"
		} else if previewIconLookup(iconName) == nil {
			return "", true, fmt.Errorf("未知 Lucide 图标 %q（用 icon_catalog 查看可用图标）", iconName)
		}
		res := barui.RenderTrayIcon(context.Background(), iconName, barui.TrayIconOptions{
			Size:       size,
			Template:   template,
			Ink:        ink,
			IconLookup: previewIconLookup,
		})
		if res.Err != nil {
			return "", true, res.Err
		}
		pngBytes = res.PNG

	default:
		return "", true, errors.New("请提供 svg、filePath、url、dataUrl 或 icon 之一")
	}

	if outputPath == "" {
		dir := filepath.Join(os.TempDir(), "scriptboard-bar-preview")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", true, err
		}
		outputPath = filepath.Join(dir, fmt.Sprintf("tray-icon-%d.png", time.Now().UnixNano()))
	} else {
		if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
			return "", true, err
		}
	}
	if err := os.WriteFile(outputPath, pngBytes, 0o644); err != nil {
		return "", true, err
	}

	payload := map[string]any{
		"ok":          true,
		"kind":        kind,
		"template":    template,
		"width":       size,
		"height":      size,
		"byteLength":  len(pngBytes),
		"dataUrl":     "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes),
		"previewPath": outputPath,
	}
	if includeImage, _ := a["includeImage"].(bool); includeImage {
		ok, warn := emitMCPImage(ctx, "image/png", pngBytes)
		payload["imageIncluded"] = ok
		if warn != "" {
			payload["imageWarning"] = warn
		}
	}
	if cleanSVG != "" {
		payload["svg"] = cleanSVG
	}
	var sb strings.Builder
	enc := json.NewEncoder(&sb)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
	return strings.TrimSpace(sb.String()), true, nil
}

// barTrayIconValidation reports the effective menubar icon spec (tray override
// or manifest icon) and validates it without network access.
func barTrayIconValidation(sp bar.Spec, snap bar.Snapshot) (map[string]any, []string) {
	spec := sp.Icon
	template := true
	source := "manifest"
	if snap.Tray != nil {
		if strings.TrimSpace(snap.Tray.Icon) != "" {
			spec = snap.Tray.Icon
			source = "tray"
		}
		template = snap.Tray.IconTemplate
	}
	kind, err := barui.ValidateTrayIcon(spec, previewIconLookup)
	info := map[string]any{
		"kind":     string(kind),
		"template": template,
		"valid":    err == nil,
		"source":   source,
	}
	var warnings []string
	if err != nil {
		info["error"] = err.Error()
		warnings = append(warnings, fmt.Sprintf("tray.icon (%s): %v", kind, err))
	}
	return info, warnings
}
