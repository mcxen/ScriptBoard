package mcpsvc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
)

func barDetailTools() []Tool {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	strEnum := func(desc string, values ...string) map[string]any {
		return map[string]any{"type": "string", "enum": values, "description": desc}
	}
	boolProp := func(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
	intProp := func(desc string, minVal, maxVal int) map[string]any {
		return map[string]any{"type": "integer", "minimum": minVal, "maximum": maxVal, "description": desc}
	}
	obj := func(props map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required}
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
				"Call this before authoring or modifying a component's detail view, including declarative layouts (CategoryRail, CardRail, Gallery, List, CollectionView, CardGrid, KeyValue, EmptyState, Skeleton, FloatingBar, Collapsible, Popover) and interactive controls (Select, RadioGroup, Segmented, Switch, Stepper, Slider, Scrubber, Transport, NumberInput).",
			InputSchema: obj(map[string]any{
				"category":      strEnum("filter nodes by category (default all)", "all", "layout", "content", "media", "interactive", "visualization"),
				"nodeType":      str("optional exact node type filter, e.g. CategoryRail, CardRail, Gallery, List, CollectionView, CardGrid, KeyValue, EmptyState, Skeleton, FloatingBar, Collapsible, Popover, Select, RadioGroup, Stepper, Scrubber, Transport, Split"),
				"includeTokens": boolProp("include layout mode specs and shared style tokens (default true)"),
			}),
		},
		{
			Name: "bar_detail_validate",
			Description: "Validate a .bar component's Detail definition (by XML source or saved id) without saving or mutating disk. " +
				"Checks manifest surfaces/detail-layout, compiles and executes initial render(env), validates every Detail node against the schema " +
				"(including CategoryRail/CardRail/Gallery/List/CollectionView/CardGrid/KeyValue/EmptyState/Skeleton/FloatingBar/Collapsible/Popover props & presets, Scroll scrollEdge/material, strict enum value validation for Select/RadioGroup/Segmented, numeric bounds for Stepper/NumberInput/Slider/Scrubber, Transport role/repeat validation, and Split/Video structure), " +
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
				"lang":              strEnum("render language (default zh)", "zh", "en"),
				"theme":             strEnum("color theme(s) to render (default both)", "both", "light", "dark"),
				"viewport":          strEnum("preset viewport size: desktop (uses detailSize), narrow (390x844 phone for Split collapse check), or custom (uses width/height)", "desktop", "narrow", "custom"),
				"width":             intProp("optional width override in DIP (320..1440)", 320, 1440),
				"height":            intProp("optional height override in DIP (240..1080)", 240, 1080),
				"scale":             intProp("render scale factor 1..3 (default 2)", 1, 3),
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
				"timeoutMs":         intProp("execution timeout in ms (500..15000, default 5000)", 500, 15000),
				"actionID":          str("optional action ID to invoke before taking preview screenshot"),
				"steps":             steps,
				"actionArg":         map[string]any{"description": "optional argument for actionID"},
				"offline":           boolProp("skip remote image downloads during preview (default false)"),
			}),
		},
		{
			Name: "bar_detail_snapshot",
			Description: "Read a saved (or live running) .bar component's current Detail snapshot: surfaces summary, detailSize, " +
				"Detail VDOM tree, visible detailTexts, interactive actions, schema/enum validation, visual audit, and updatedAt. " +
				"Prefers the live desktop instance when available; otherwise evaluates offline with saved inputs, cookies, and storage without mutating disk.",
			InputSchema: obj(map[string]any{
				"id":          str("saved .bar component id"),
				"lang":        strEnum("render language when evaluated offline (default zh)", "zh", "en"),
				"theme":       strEnum("render theme when evaluated offline (default dark)", "dark", "light"),
				"includeTree": boolProp("include full detail VDOM JSON tree (default true)"),
			}, "id"),
		},
	}
}

func (s Server) callBarDetail(name string, a map[string]any) (string, bool, error) {
	switch name {
	case "bar_detail_schema":
		return s.callBarDetailSchema(a)
	case "bar_detail_validate":
		return s.callBarDetailValidate(a)
	case "bar_detail_preview":
		return s.callBarDetailPreview(a)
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
	if lang != "en" {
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
	validation := bar.ValidateDetailTree(sb.Spec, snap)
	audit := barui.AuditDetailSnapshot(snap, sb.Spec)
	detailSize := barui.DetailSizing(snap, sb.Spec)
	surfaces := snap.SurfacesSummary(sb.Spec)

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

	ok := len(validation.Errors) == 0 && (!strict || len(allWarnings) == 0)
	allActions := bar.CollectActions(snap)
	var detailActions []bar.ActionInfo
	for _, act := range allActions {
		if act.Surface == "detail" {
			detailActions = append(detailActions, act)
		}
	}

	payload := map[string]any{
		"ok":            ok,
		"id":            sb.Spec.ID,
		"surfaces":      surfaces,
		"detailSize":    detailSize,
		"errors":        validation.Errors,
		"warnings":      allWarnings,
		"audit":         audit,
		"detailTexts":   extractBarTexts(snap.Detail),
		"detailActions": detailActions,
		"actions":       allActions,
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}

func (s Server) callBarDetailPreview(a map[string]any) (string, bool, error) {
	themeMode := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["theme"], "both"))))
	wantLight := themeMode == "both" || themeMode == "light" || themeMode == ""
	wantDark := themeMode == "both" || themeMode == "dark" || themeMode == ""
	if !wantLight && !wantDark {
		return "", true, fmt.Errorf("未知 theme %q（可选 both / light / dark）", themeMode)
	}
	viewport := strings.ToLower(strings.TrimSpace(fmt.Sprint(orVal(a["viewport"], "desktop"))))
	if viewport == "" {
		viewport = "desktop"
	}
	switch viewport {
	case "desktop", "narrow", "custom":
	default:
		return "", true, fmt.Errorf("unknown viewport %q (allowed: desktop, narrow, custom)", viewport)
	}

	initTheme := "dark"
	if !wantDark && wantLight {
		initTheme = "light"
	}
	sb, err := s.startBarSandbox(a, initTheme)
	if err != nil {
		return "", true, err
	}
	defer sb.Instance.Close()

	scale := float32(2)
	if sc, ok := a["scale"].(float64); ok && sc >= 1 && sc <= 3 {
		scale = float32(sc)
	}
	width := 0
	height := 0
	if viewport == "narrow" {
		width = 390
		height = 844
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
		safeID = "bar-detail"
	}
	filePrefix := safeID + "-detail"
	if viewport == "narrow" {
		filePrefix += "-narrow"
	}

	offline, _ := a["offline"].(bool)
	cacheDir := ""
	if s.DataDir != "" {
		cacheDir = filepath.Join(s.DataDir, "cache", "bar-images")
	}

	var darkPath, lightPath string
	var primaryRes barui.PreviewResult
	var primarySnap bar.Snapshot
	havePrimary := false

	renderOne := func(dark bool, suffix string) (string, barui.PreviewResult, bar.Snapshot, error) {
		mode := "light"
		if dark {
			mode = "dark"
		}
		sb.Instance.SetAppearance(mode, false)
		sb.Instance.WaitIdle(sb.Timeout)
		snap := sb.Instance.Snapshot()
		res, err := barui.RenderPreview(snap, barui.PreviewOptions{
			Dark:             dark,
			Surface:          "detail",
			Spec:             sb.Spec,
			Width:            width,
			Height:           height,
			Scale:            scale,
			ImageCacheDir:    cacheDir,
			LoadRemoteImages: !offline,
		})
		if err != nil {
			return "", barui.PreviewResult{}, snap, err
		}
		p := filepath.Join(outDir, filePrefix+"-"+suffix+".png")
		if err := os.WriteFile(p, res.PNG, 0o644); err != nil {
			return "", barui.PreviewResult{}, snap, err
		}
		return p, res, snap, nil
	}

	if wantDark {
		p, res, snap, err := renderOne(true, "dark")
		if err != nil {
			return "", true, err
		}
		darkPath = p
		primaryRes = res
		primarySnap = snap
		havePrimary = true
	}
	if wantLight {
		p, res, snap, err := renderOne(false, "light")
		if err != nil {
			return "", true, err
		}
		lightPath = p
		if !havePrimary {
			primaryRes = res
			primarySnap = snap
		}
	}

	validation := bar.ValidateDetailTree(sb.Spec, primarySnap)
	audit := barui.AuditDetailSnapshot(primarySnap, sb.Spec)
	detailSize := barui.DetailSizing(primarySnap, sb.Spec)
	surfaces := primarySnap.SurfacesSummary(sb.Spec)

	allActions := bar.CollectActions(primarySnap)
	var detailActions []bar.ActionInfo
	for _, act := range allActions {
		if act.Surface == "detail" {
			detailActions = append(detailActions, act)
		}
	}

	payload := map[string]any{
		"id":             sb.Spec.ID,
		"settled":        sb.Settled,
		"actionInvoked":  sb.ActionInvoked,
		"surface":        "detail",
		"viewport":       viewport,
		"darkPath":       darkPath,
		"lightPath":      lightPath,
		"width":          primaryRes.Width,
		"height":         primaryRes.Height,
		"measuredHeight": primaryRes.MeasuredHeight,
		"pixelWidth":     primaryRes.PixelWidth,
		"pixelHeight":    primaryRes.PixelHeight,
		"scale":          primaryRes.Scale,
		"surfaces":       surfaces,
		"detailSize":     detailSize,
		"validation":     validation,
		"audit":          audit,
		"renderedTexts":  primaryRes.Texts,
		"detailTexts":    extractBarTexts(primarySnap.Detail),
		"detailActions":  detailActions,
		"actions":        allActions,
		"notifications":  sb.Notifications(),
		"steps":          sb.Steps,
		"logs":           primarySnap.Logs,
		"error":          primarySnap.Error,
		"warnings":       sb.Warnings,
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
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
	if lang != "en" {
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
		if set.ScriptVars != nil {
			saved = set.ScriptVars[id]
		}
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

	surfaces := snap.SurfacesSummary(sp)
	detailSize := barui.DetailSizing(snap, sp)
	validation := bar.ValidateDetailTree(sp, snap)
	audit := barui.AuditDetailSnapshot(snap, sp)
	allActions := bar.CollectActions(snap)
	var detailActions []bar.ActionInfo
	for _, act := range allActions {
		if act.Surface == "detail" {
			detailActions = append(detailActions, act)
		}
	}

	payload := map[string]any{
		"id":            id,
		"title":         title,
		"live":          live,
		"surfaces":      surfaces,
		"detailSize":    detailSize,
		"detailTexts":   extractBarTexts(snap.Detail),
		"detailActions": detailActions,
		"actions":       allActions,
		"validation":    validation,
		"audit":         audit,
		"updatedAt":     snap.UpdatedAt,
		"error":         snap.Error,
	}
	if includeTree {
		payload["detail"] = snap.Detail
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), true, nil
}
