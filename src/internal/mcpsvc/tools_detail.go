package mcpsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
)

func barDetailTools() []Tool {
	strEnum := func(desc string, values ...string) map[string]any {
		prop := str(desc)
		prop["enum"] = values
		return prop
	}
	intRange := func(desc string, minVal, maxVal int) map[string]any {
		prop := intProp(desc)
		prop["minimum"], prop["maximum"] = minVal, maxVal
		return prop
	}
	action := map[string]any{
		"key":       str("unique VDOM key in the current snapshot"),
		"event":     str("click, change, submit, sort, viewChange, back, or shortcut:<name>; required when key has multiple events"),
		"actionID":  str("action id instead of key"),
		"actionArg": map[string]any{"description": "control value (enum value string, view mode 'grid'|'list', boolean, number, row/item id, or column key)"},
	}
	steps := map[string]any{
		"type":        "array",
		"items":       obj(action),
		"minItems":    1,
		"maxItems":    32,
		"description": "Sequential actions in one sandbox before capturing detail preview. Each resolves against the preceding render.",
	}
	return []Tool{
		{
			Name: "bar_detail_schema",
			Description: "List all supported .bar Detail VDOM node types, their props (types, defaults, enums), events, $ui helpers, " +
				"detail-layout modes (centered|split|full), and shared design tokens (spacing, gap tiers, density tiers, breakpoints, typography, radii, semantic colors). " +
				"Call this before authoring or modifying a component's detail view, including declarative layouts (CategoryRail, CardRail, Gallery, List, CollectionView, CardGrid, KeyValue, EmptyState, Skeleton) and interactive controls (Select, RadioGroup, Segmented, Switch, Stepper, Slider, NumberInput).",
			InputSchema: obj(map[string]any{
				"category":      strEnum("filter nodes by category (default all)", "all", "layout", "content", "media", "interactive", "visualization"),
				"nodeType":      str("optional exact node type filter, e.g. CategoryRail, CardRail, Gallery, List, CollectionView, CardGrid, KeyValue, EmptyState, Skeleton, Select, RadioGroup, Stepper, Split"),
				"includeTokens": boolProp("include layout mode specs and shared style tokens (default true)"),
			}),
		},
		{
			Name: "bar_detail_validate",
			Description: "Validate a .bar component's Detail definition (by XML source or saved id) without saving or mutating disk. " +
				"Checks manifest surfaces/detail-layout, compiles and executes initial render(env), validates every Detail node against the schema " +
				"(including CategoryRail/CardRail/Gallery/List/CollectionView/CardGrid/KeyValue/EmptyState/Skeleton props & presets, strict enum value validation for Select/RadioGroup/Segmented, numeric bounds for Stepper/NumberInput/Slider, and Split/Video structure), " +
				"and runs the Detail visual/contrast/accessibility audit. Returns structured errors, warnings, surfaces, detailSize, and actions.",
			InputSchema: obj(map[string]any{
				"source":  str(".bar XML source (optional if id is provided)"),
				"id":      str("saved .bar component id (optional if source is provided)"),
				"lang":    strEnum("render language (default zh)", "zh", "en"),
				"theme":   strEnum("render theme (default dark)", "dark", "light"),
				"inputs":  map[string]any{"type": "object", "description": "optional input values map"},
				"storage": map[string]any{"type": "object", "description": "optional initial KV storage values"},
				"strict":  boolProp("when true, warnings also cause ok=false (default false)"),
			}),
		},
		{
			Name: "bar_detail_preview",
			Description: "Render a .bar component's Detail view (by XML source or saved id) in an isolated headless sandbox to Light and/or Dark PNG screenshots " +
				"using MyGo's offscreen tester. Supports desktop or narrow (390x844 mobile) viewports to verify Split collapse and responsive wrapping, " +
				"plus optional steps or actionID+actionArg to verify interactive Detail controls before taking screenshots. " +
				"Returns screenshot paths, detailSize, surfaces, detailTexts, actions, schema/enum validation, and visual audit.",
			InputSchema: obj(map[string]any{
				"source":            str(".bar XML source (optional if id is provided)"),
				"id":                str("saved .bar component id (optional if source is provided)"),
				"lang":              strEnum("render language (default zh)", "zh", "en", "ja", "ru"),
				"theme":             strEnum("color theme(s) to render (default both)", "both", "light", "dark"),
				"viewport":          strEnum("preset viewport size: desktop (uses detailSize), narrow (390x844 phone for Split collapse check), or custom (uses width/height)", "desktop", "narrow", "custom"),
				"width":             intRange("optional width override in DIP (320..1440)", 320, 1440),
				"height":            intRange("optional height override in DIP (240..1080)", 240, 1080),
				"scale":             intRange("render scale factor 1..3 (default 2)", 1, 3),
				"outputDir":         str("optional directory where PNG files are written (defaults to temp dir)"),
				"inputs":            map[string]any{"type": "object", "description": "optional input values map"},
				"cookies":           map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "optional seed cookies"},
				"cookieHeader":      str("optional Cookie header string (requires cookieURL)"),
				"cookieURL":         str("target URL for cookieHeader"),
				"curl":              str("optional curl command to extract seed cookies from"),
				"useSavedState":     boolProp("clone saved cookies and storage of id into sandbox memory without mutating disk"),
				"storage":           map[string]any{"type": "object", "description": "optional initial KV storage values"},
				"mockTask":          map[string]any{"type": "object", "description": "optional task.json snapshot for <task/> components"},
				"mockFetch":         map[string]any{"type": "object", "description": "optional mockFetch map"},
				"allowNetwork":      boolProp("allow real network calls (default false)"),
				"mockCommands":      map[string]any{"type": "object", "description": "optional mockCommands map"},
				"mockCommandStyles": map[string]any{"type": "object", "description": "optional map of command id/'*' -> DisplayStyle"},
				"allowCommands":     boolProp("allow executing saved desktop commands (default false)"),
				"waitScheduled":     boolProp("wait for async scheduled(env) (default true)"),
				"timeoutMs":         intRange("execution timeout in ms (500..15000, default 5000)", 500, 15000),
				"actionID":          str("optional action ID to invoke before taking preview screenshot"),
				"steps":             steps,
				"actionArg":         map[string]any{"description": "optional argument for actionID"},
				"offline":           boolProp("skip remote image downloads during preview (default false)"),
				"includeImage":      boolProp("also return rendered PNG(s) as standard MCP image content blocks (default false)"),
			}),
		},
		{
			Name: "bar_detail_snapshot",
			Description: "Read a saved (or live running) .bar component's current Detail snapshot: surfaces summary, detailSize, " +
				"Detail VDOM tree, visible detailTexts, interactive actions, schema/enum validation, visual audit, and updatedAt. " +
				"Prefers the live desktop instance when available; otherwise evaluates offline with saved inputs, cookies, and storage without mutating disk.",
			InputSchema: obj(map[string]any{
				"id":          str("saved .bar component id"),
				"lang":        strEnum("render language when evaluated offline (default zh)", "zh", "en", "ja", "ru"),
				"theme":       strEnum("render theme when evaluated offline (default dark)", "dark", "light"),
				"includeTree": boolProp("include full detail VDOM JSON tree (default true)"),
			}, "id"),
		},
	}
}

func (s Server) callBarDetail(name string, a map[string]any) (string, bool, error) {
	return s.callBarDetailCtx(context.Background(), name, a)
}

func (s Server) callBarDetailCtx(ctx context.Context, name string, a map[string]any) (string, bool, error) {
	switch name {
	case "bar_detail_schema":
		return s.callBarDetailSchema(a)
	case "bar_detail_validate":
		return s.callBarDetailValidate(a)
	case "bar_detail_preview":
		return s.callBarPreviewCtx(ctx, a, "detail")
	case "bar_detail_snapshot":
		return s.callBarDetailSnapshot(a)
	default:
		return "", false, nil
	}
}

func (s Server) callBarDetailSchema(a map[string]any) (string, bool, error) {
	category := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["category"], "all"))))
	if category == "" {
		category = "all"
	}
	switch category {
	case "all", "layout", "content", "media", "interactive", "visualization":
	default:
		return "", true, fmt.Errorf("unknown category %q (allowed: all, layout, content, media, interactive, visualization)", category)
	}
	nodeType := strings.TrimSpace(fmt.Sprint(orVal(a["nodeType"], "")))
	includeTokens := true
	if v, ok := a["includeTokens"].(bool); ok {
		includeTokens = v
	}

	catalog := bar.DetailSchemaCatalog()
	allNodes := bar.DetailNodeSchemas()
	var filtered []bar.NodeSchema
	for _, n := range allNodes {
		if category != "all" && n.Category != category {
			continue
		}
		if nodeType != "" && !strings.EqualFold(n.Type, nodeType) {
			continue
		}
		filtered = append(filtered, n)
	}
	if nodeType != "" && len(filtered) == 0 {
		return "", true, fmt.Errorf("unknown detail nodeType %q", nodeType)
	}
	payload := map[string]any{
		"schemaVersion": catalog["schemaVersion"],
		"category":      category,
		"nodeCount":     len(filtered),
		"nodes":         filtered,
	}
	if includeTokens {
		payload["manifest"] = catalog["manifest"]
		payload["layouts"] = catalog["layouts"]
		payload["tokens"] = catalog["tokens"]
		payload["categories"] = catalog["categories"]
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}

func (s Server) callBarDetailValidate(a map[string]any) (string, bool, error) {
	lang := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["lang"], "zh"))))
	switch lang {
	case "zh", "en", "ja", "ru":
	default:
		lang = "zh"
	}
	themeArg := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["theme"], "dark"))))
	if themeArg != "light" {
		themeArg = "dark"
	}
	strict, _ := a["strict"].(bool)

	runArgs := map[string]any{
		"lang":          lang,
		"waitScheduled": false,
		"allowNetwork":  false,
		"allowCommands": false,
	}
	if src, ok := a["source"].(string); ok && strings.TrimSpace(src) != "" {
		runArgs["source"] = src
	}
	if id, ok := a["id"].(string); ok && strings.TrimSpace(id) != "" {
		runArgs["id"] = id
		runArgs["useSavedState"] = true
	}
	if in, ok := a["inputs"].(map[string]any); ok {
		runArgs["inputs"] = in
	}
	if st, ok := a["storage"].(map[string]any); ok {
		runArgs["storage"] = st
	}

	sb, err := s.startBarSandbox(runArgs, themeArg)
	if err != nil {
		return "", true, err
	}
	defer sb.Instance.Close()

	snap := sb.Instance.Snapshot()
	payload := map[string]any{"id": sb.Spec.ID, "sources": sb.Spec.Sources}
	validation, audit := addDetailFields(payload, sb.Spec, snap)

	allWarnings := append([]bar.DetailValidationIssue(nil), validation.Warnings...)
	for _, w := range sb.Warnings {
		allWarnings = append(allWarnings, bar.DetailValidationIssue{
			Severity: "warning",
			Code:     "compile_warning",
			Path:     "manifest",
			Message:  w,
		})
	}
	for _, w := range audit.Warnings {
		allWarnings = append(allWarnings, bar.DetailValidationIssue{
			Severity: "warning",
			Code:     "visual_audit",
			Path:     "detail",
			Message:  w,
		})
	}

	// detail_fallback only reports surface fallback for navStack panel-drill bars,
	// which intentionally declare no standalone detail surface; do not block strict.
	blockingWarnings := 0
	for _, w := range allWarnings {
		if w.Code != "detail_fallback" {
			blockingWarnings++
		}
	}
	payload["ok"] = len(validation.Errors) == 0 && (!strict || blockingWarnings == 0)
	payload["errors"] = validation.Errors
	payload["warnings"] = allWarnings
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}

func addDetailFields(payload map[string]any, spec bar.Spec, snap bar.Snapshot) (bar.DetailValidationResult, barui.VisualAudit) {
	allActions := bar.CollectActions(snap)
	var detailActions []bar.ActionInfo
	for _, act := range allActions {
		if act.Surface == "detail" {
			detailActions = append(detailActions, act)
		}
	}

	audit := barui.AuditDetailSnapshot(snap, spec)
	payload["actions"] = allActions
	payload["surfaces"] = snap.SurfacesSummary(spec)
	payload["detailSize"] = barui.DetailSizing(snap, spec)
	payload["audit"] = audit
	payload["detailTexts"] = extractBarTexts(snap.Detail)
	payload["detailActions"] = detailActions
	return bar.ValidateDetailTree(spec, snap), audit
}

func (s Server) callBarDetailSnapshot(a map[string]any) (string, bool, error) {
	id := strings.TrimSpace(fmt.Sprint(orVal(a["id"], "")))
	if id == "" {
		return "", true, fmt.Errorf("id 不能为空")
	}
	if err := validateBarID(id); err != nil {
		return "", true, err
	}
	lang := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["lang"], "zh"))))
	switch lang {
	case "zh", "en", "ja", "ru":
	default:
		lang = "zh"
	}
	themeArg := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["theme"], "dark"))))
	if themeArg != "light" {
		themeArg = "dark"
	}
	includeTree := true
	if v, ok := a["includeTree"].(bool); ok {
		includeTree = v
	}

	var sp bar.Spec
	var snap bar.Snapshot
	var title string
	live := false

	if s.LiveBar != nil {
		if inst, err := s.LiveBar(id); err == nil && inst != nil {
			live = true
			sp = inst.Spec()
			snap = inst.Snapshot()
			title = sp.Title
		}
	}

	if !live {
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		sc, ok := st.Script(id)
		if !ok || !sc.IsBar() {
			return "", true, fmt.Errorf("没有 .bar 组件 %q", id)
		}
		parsed, err := bar.Parse(sc.Source)
		if err != nil {
			return "", true, err
		}
		sp = parsed
		title = orStr(sp.Title, sc.Name)
		set := st.Settings()
		var saved map[string]string
		saved = set.ParamsFor(id)
		inputs := bar.MergeInputs(sp, saved)
		var jar *bar.CookieJar
		if diskJar, err := bar.NewCookieJar(bar.CookiesPath(s.DataDir, id)); err == nil {
			jar = diskJar.CloneInMemory()
		}
		var kv *bar.KVStore
		if diskKV, err := bar.NewKVStore(bar.StoragePath(s.DataDir, id)); err == nil {
			kv = diskKV.CloneInMemory()
		}
		inst, err := bar.NewInstance(sp, bar.Options{
			Inputs:  inputs,
			Lang:    lang,
			Theme:   themeArg,
			Offline: true,
			Cookies: jar,
			Storage: kv,
		})
		if err != nil {
			return "", true, err
		}
		snap = inst.Snapshot()
		inst.Close()
	}

	payload := map[string]any{
		"id":        id,
		"title":     title,
		"live":      live,
		"updatedAt": snap.UpdatedAt,
		"error":     snap.Error,
	}
	payload["validation"], _ = addDetailFields(payload, sp, snap)
	if includeTree {
		payload["detail"] = snap.Detail
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}
