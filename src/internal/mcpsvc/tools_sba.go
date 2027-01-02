package mcpsvc

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
)

// Stay below the existing 8 MiB JSON message limit after base64 encoding.
const maxSBAAttachment = 5 << 20

// SBAInstalled describes authored artifact history, without component runtime state.
type SBAInstalled struct {
	ID          string `json:"id"`
	ComponentID string `json:"componentId"`
	Version     string `json:"version"`
	HasPrevious bool   `json:"hasPrevious"`
}

// SBAHost is optional. Its implementation must use the app's normal import
// lifecycle and return only installed authored archives, not live state.
type SBAHost interface {
	InstallSBA(context.Context, []byte, string) (SBAInstalled, error)
	ListSBA(context.Context) ([]SBAInstalled, error)
	ExportSBA(context.Context, string, bool) ([]byte, error)
}

func sbaTools() []Tool {
	attachment := func() map[string]any {
		return obj(map[string]any{"packageBase64": str("Base64-encoded SBA v1 archive, at most 5 MiB before encoding")}, "packageBase64")
	}
	return []Tool{
		sbaCreateTool(),
		sbaPreviewTool(),
		{Name: "sba_inspect", Description: "Validate and inspect an attached SBA v1 archive offline without executing its provider. Returns publication metadata, window names, adapter, archive size and digest.", InputSchema: attachment()},
		{Name: "sba_install", Description: "Install or update an attached SBA v1 archive through the running app's normal import lifecycle. Requires a writable app host; preserves compatible local data and placement.", InputSchema: attachment()},
		{Name: "sba_list", Description: "List installed SBA packages and whether a previous authored archive exists. Requires the running app host.", InputSchema: obj(map[string]any{})},
		{Name: "sba_export", Description: "Return an installed original SBA archive (current or previous) as base64, not component runtime data. Requires the running app host.", InputSchema: obj(map[string]any{"id": str("Stable package ID from sba_list"), "previous": boolProp("Export previous authored version instead of current (default false)")}, "id")},
	}
}

func sbaPreviewTool() Tool {
	return Tool{
		Name: "sba_preview",
		Description: "Render an SBA v1 component (from inline unified source, attached packageBase64, or installed id) in an isolated headless sandbox " +
			"to Light and/or Dark PNG screenshots with visual audit and optional MCP image content blocks (includeImage=true). " +
			"Supports card, panel, and detail surfaces plus mock.json seeding, interactive steps, and offline verification before calling sba_create.",
		InputSchema: obj(map[string]any{
			"source":            str("Inline unified SBA module source (or model-js / bar source with manifest.kind)."),
			"manifest":          map[string]any{"type": "object", "description": "Optional SBA manifest metadata (id, name, version, kind, presentation) when previewing inline source."},
			"definition":        map[string]any{"type": "object", "description": "Optional component.ir.json object (required when kind=model-js)."},
			"packageBase64":     str("Base64-encoded SBA v1 archive to preview offline without installing."),
			"id":                str("Installed SBA package ID to preview via the running app host."),
			"previous":          boolProp("When used with id, preview the previous authored archive instead of current."),
			"surface":           map[string]any{"type": "string", "enum": []string{"card", "panel", "detail"}, "description": "Surface to render. Defaults to the first declared window (panel, card, or detail)."},
			"lang":              map[string]any{"type": "string", "enum": []string{"zh", "en", "ja", "ru"}, "description": "Render language (default zh)."},
			"theme":             map[string]any{"type": "string", "enum": []string{"both", "light", "dark"}, "description": "Color theme(s) to render (default both)."},
			"viewport":          map[string]any{"type": "string", "enum": []string{"desktop", "narrow", "custom"}, "description": "Detail viewport preset (desktop, narrow 390x844, or custom)."},
			"width":             intProp("Optional width override in DIP."),
			"height":            intProp("Optional height override in DIP."),
			"scale":             intProp("Render scale factor 1..3 (default 2)."),
			"outputDir":         str("Optional directory where PNG files are written (defaults to temp dir)."),
			"mock":              map[string]any{"type": "object", "description": "Optional mock.json object ({storage, http[], mockFetch}) used for offline previews."},
			"inputs":            map[string]any{"type": "object", "description": "Optional input values map."},
			"storage":           map[string]any{"type": "object", "description": "Optional initial KV storage values (overrides mock.storage)."},
			"mockFetch":         map[string]any{"type": "object", "description": "Optional mockFetch map (overrides mock.http)."},
			"mockCommands":      map[string]any{"type": "object", "description": "Optional mockCommands map."},
			"mockCommandStyles": map[string]any{"type": "object", "description": "Optional command display styles map."},
			"allowNetwork":      boolProp("Allow real network calls (default false)."),
			"allowCommands":     boolProp("Allow executing saved desktop commands (default false)."),
			"waitScheduled":     boolProp("Wait for async scheduled(env) (default true)."),
			"timeoutMs":         intProp("Execution timeout in ms (500..15000, default 5000)."),
			"useSavedState":     boolProp("Clone saved cookies and storage into sandbox memory without mutating disk."),
			"actionID":          str("Optional action ID to invoke before taking preview screenshot."),
			"actionArg":         map[string]any{"description": "Optional argument for actionID."},
			"steps":             map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "Sequential actions in one sandbox before capturing preview."},
			"offline":           boolProp("Skip remote image downloads during preview (default false)."),
			"renderTrayIcon":    boolProp("Also render the menubar tray icon PNG on panel/card previews (default true)."),
			"includeImage":      boolProp("Also return rendered PNG(s) as standard MCP image content blocks (default false)."),
		}),
	}
}

type sbaInspection struct {
	community.SBAListing
	FormatVersion int    `json:"formatVersion"`
	HostAPIMin    int    `json:"hostApiMin"`
	Adapter       string `json:"adapter"`
	ArchiveBytes  int    `json:"archiveBytes"`
	ArchiveSHA256 string `json:"archiveSha256"`
}

func inspectSBA(raw []byte) (sbaInspection, error) {
	if len(raw) == 0 || len(raw) > maxSBAAttachment {
		return sbaInspection{}, fmt.Errorf("SBA archive must be between 1 byte and 5 MiB")
	}
	b, err := community.OpenComponentPackage(raw)
	if err != nil {
		return sbaInspection{}, err
	}
	c := b.Detail.SBA
	if c == nil {
		return sbaInspection{}, fmt.Errorf("expected SBA v1, not a legacy component ZIP")
	}
	return sbaInspection{SBAListing: c.Listing(), FormatVersion: c.Manifest.FormatVersion, HostAPIMin: c.Manifest.HostAPI.Min, Adapter: cmp.Or(c.Definition.Provider.Adapter, "sba"), ArchiveBytes: len(raw), ArchiveSHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}, nil
}

func sbaAttachment(a map[string]any) ([]byte, error) {
	v, ok := a["packageBase64"].(string)
	if !ok || v == "" {
		return nil, fmt.Errorf("packageBase64 is required")
	}
	if len(v) > base64.StdEncoding.EncodedLen(maxSBAAttachment) {
		return nil, fmt.Errorf("SBA archive exceeds 5 MiB")
	}
	raw, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return nil, fmt.Errorf("invalid packageBase64: %w", err)
	}
	return raw, nil
}

func (s Server) callSBA(ctx context.Context, name string, a map[string]any) (string, bool, error) {
	if name == "sba_preview" {
		return s.callSBAPreviewCtx(ctx, a)
	}
	var allowed []string
	switch name {
	case "sba_inspect", "sba_install":
		allowed = []string{"packageBase64"}
	case "sba_list":
	case "sba_export":
		allowed = []string{"id", "previous"}
	default:
		return "", false, nil
	}
	for k := range a {
		valid := false
		for _, key := range allowed {
			if k == key {
				valid = true
				break
			}
		}
		if !valid {
			return "", true, fmt.Errorf("unknown argument %q", k)
		}
	}
	if name == "sba_install" && s.readOnly() {
		return "", true, fmt.Errorf("MCP server is read-only")
	}
	if name != "sba_inspect" && s.SBAHost == nil {
		return "", true, fmt.Errorf("SBA app host unavailable; use the running app for this tool")
	}
	if err := ctx.Err(); err != nil {
		return "", true, err
	}
	marshal := func(v any) (string, bool, error) {
		b, err := json.MarshalIndent(v, "", "  ")
		return string(b), true, err
	}
	switch name {
	case "sba_inspect", "sba_install":
		raw, err := sbaAttachment(a)
		if err != nil {
			return "", true, err
		}
		info, err := inspectSBA(raw)
		if err != nil {
			return "", true, err
		}
		if name == "sba_inspect" {
			return marshal(info)
		}
		installed, err := s.SBAHost.InstallSBA(ctx, raw, info.ID)
		if err != nil {
			return "", true, err
		}
		return marshal(installed)
	case "sba_list":
		list, err := s.SBAHost.ListSBA(ctx)
		if err != nil {
			return "", true, err
		}
		if list == nil {
			list = []SBAInstalled{}
		}
		return marshal(list)
	case "sba_export":
		id, _ := a["id"].(string)
		if strings.TrimSpace(id) == "" {
			return "", true, fmt.Errorf("id is required")
		}
		previous := false
		if p, exists := a["previous"]; exists {
			var ok bool
			previous, ok = p.(bool)
			if !ok {
				return "", true, fmt.Errorf("previous must be boolean")
			}
		}
		raw, err := s.SBAHost.ExportSBA(ctx, id, previous)
		if err != nil {
			return "", true, err
		}
		info, err := inspectSBA(raw)
		if err != nil {
			return "", true, err
		}
		return marshal(struct {
			sbaInspection
			PackageBase64 string `json:"packageBase64"`
		}{info, base64.StdEncoding.EncodeToString(raw)})
	}
	panic("unreachable SBA tool")
}

func (s Server) callSBAPreviewCtx(ctx context.Context, a map[string]any) (string, bool, error) {
	allowed := map[string]bool{
		"source": true, "manifest": true, "definition": true,
		"packageBase64": true, "id": true, "previous": true,
		"surface": true, "lang": true, "theme": true, "viewport": true,
		"width": true, "height": true, "scale": true, "outputDir": true,
		"mock": true, "inputs": true, "storage": true, "mockFetch": true,
		"mockCommands": true, "mockCommandStyles": true,
		"allowNetwork": true, "allowCommands": true, "waitScheduled": true,
		"timeoutMs": true, "useSavedState": true,
		"actionID": true, "actionArg": true, "steps": true,
		"offline": true, "renderTrayIcon": true, "includeImage": true,
	}
	for k := range a {
		if !allowed[k] {
			return "", true, fmt.Errorf("unknown argument %q", k)
		}
	}
	if err := ctx.Err(); err != nil {
		return "", true, err
	}

	sourceIn, _ := a["source"].(string)
	pkgIn, _ := a["packageBase64"].(string)
	idIn, _ := a["id"].(string)
	idIn = strings.TrimSpace(idIn)

	inputsCount := 0
	if strings.TrimSpace(sourceIn) != "" {
		inputsCount++
	}
	if pkgIn != "" {
		inputsCount++
	}
	if idIn != "" {
		inputsCount++
	}
	if inputsCount != 1 {
		return "", true, fmt.Errorf("provide exactly one of source, packageBase64, or id")
	}

	var content *community.SBAContent
	var mockRaw json.RawMessage
	switch {
	case pkgIn != "", idIn != "":
		var raw []byte
		var err error
		if pkgIn != "" {
			raw, err = sbaAttachment(a)
			if err != nil {
				return "", true, err
			}
		} else {
			if s.SBAHost == nil {
				return "", true, fmt.Errorf("SBA app host unavailable; provide source or packageBase64 instead")
			}
			prev := false
			if p, exists := a["previous"]; exists {
				var ok bool
				prev, ok = p.(bool)
				if !ok {
					return "", true, fmt.Errorf("previous must be boolean")
				}
			}
			raw, err = s.SBAHost.ExportSBA(ctx, idIn, prev)
			if err != nil {
				return "", true, err
			}
		}
		if len(raw) == 0 || len(raw) > maxSBAAttachment {
			return "", true, fmt.Errorf("SBA archive must be between 1 byte and 5 MiB")
		}
		b, err := community.OpenComponentPackage(raw)
		if err != nil {
			return "", true, err
		}
		if b.Detail.SBA == nil {
			return "", true, fmt.Errorf("expected SBA v1, not a legacy component ZIP")
		}
		content = b.Detail.SBA
		mockRaw = b.Detail.Mock
	default:
		m := community.SBAManifest{
			Format:        sba.Format,
			FormatVersion: sba.Version,
			HostAPI:       community.RuntimeAPI{Min: 1},
			Entry:         sba.ModelFile,
		}
		if rawM, exists := a["manifest"]; exists && rawM != nil {
			mb, err := json.Marshal(rawM)
			if err != nil {
				return "", true, fmt.Errorf("invalid manifest: %w", err)
			}
			if err := json.Unmarshal(mb, &m); err != nil {
				return "", true, fmt.Errorf("invalid manifest: %w", err)
			}
		}
		m.ID = cmp.Or(strings.TrimSpace(m.ID), "sba-preview")
		m.Name = cmp.Or(strings.TrimSpace(m.Name), "Preview")
		m.Version = cmp.Or(strings.TrimSpace(m.Version), "1.0.0")
		var def *sba.Definition
		if rawD, exists := a["definition"]; exists && rawD != nil {
			db, err := json.Marshal(rawD)
			if err != nil {
				return "", true, fmt.Errorf("invalid definition: %w", err)
			}
			var parsed sba.Definition
			if err := json.Unmarshal(db, &parsed); err != nil {
				return "", true, fmt.Errorf("invalid definition: %w", err)
			}
			def = &parsed
		}
		if def == nil {
			kind := cmp.Or(strings.TrimSpace(m.Kind), "sba")
			if kind == "model-js" {
				return "", true, fmt.Errorf("provide definition for model-js preview")
			}
			if kind == "sba" {
				d := sba.Native("sba", cmp.Or(m.File, "component.js"))
				def = &d
			} else {
				native, err := community.AdaptSource(m.Widget, sourceIn)
				if err != nil {
					return "", true, err
				}
				def = &native.Definition
			}
		}
		if p := m.Presentation; p != nil && def.Unified() && len(p.Windows) > 0 && len(def.Windows) == 0 {
			def.Windows = make(map[string]sba.WindowBinding, len(p.Windows))
			for _, key := range p.Windows {
				def.Windows[key] = sba.WindowBinding{}
			}
		}
		m.Kind = cmp.Or(m.Kind, def.Provider.Adapter)
		content = &community.SBAContent{Manifest: m, Definition: *def, ProviderSource: sourceIn}
	}

	if rawMock, exists := a["mock"]; exists && rawMock != nil {
		b, err := json.Marshal(rawMock)
		if err != nil {
			return "", true, fmt.Errorf("invalid mock: %w", err)
		}
		mockRaw = b
	}

	barSrc, err := compileSBAContentToBar(content)
	if err != nil {
		return "", true, err
	}

	surface, _ := a["surface"].(string)
	surface = strings.TrimSpace(surface)
	if surface == "" {
		ws := content.Definition.WindowSet()
		switch {
		case ws.Allows("panel"):
			surface = "panel"
		case ws.Allows("home"):
			surface = "card"
		case ws.Allows("detail"):
			surface = "detail"
		default:
			surface = "panel"
		}
	}

	barArgs := make(map[string]any, len(a)+2)
	for _, key := range []string{
		"lang", "theme", "viewport", "width", "height", "scale", "outputDir",
		"inputs", "storage", "mockFetch", "mockCommands", "mockCommandStyles",
		"allowNetwork", "allowCommands", "waitScheduled", "timeoutMs",
		"useSavedState", "actionID", "actionArg", "steps",
		"offline", "renderTrayIcon", "includeImage",
	} {
		if v, exists := a[key]; exists {
			barArgs[key] = v
		}
	}
	barArgs["source"] = barSrc
	if idIn != "" {
		barArgs["id"] = idIn
	}
	applySBAMockArgs(barArgs, mockRaw)

	out, handled, err := s.callBarPreviewCtx(ctx, barArgs, surface)
	if err != nil || !handled {
		return out, handled, err
	}
	var payload map[string]any
	if uErr := json.Unmarshal([]byte(out), &payload); uErr != nil {
		return out, true, nil
	}
	payload["sba"] = map[string]any{
		"id":      content.Manifest.ID,
		"name":    content.Manifest.Name,
		"version": content.Manifest.Version,
		"adapter": cmp.Or(content.Definition.Provider.Adapter, "sba"),
		"windows": content.Definition.WindowNames(),
		"surface": surface,
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	return string(encoded), true, err
}

func compileSBAContentToBar(c *community.SBAContent) (string, error) {
	if c == nil {
		return "", fmt.Errorf("missing SBA content")
	}
	m := c.Manifest
	kind := cmp.Or(m.Kind, c.Definition.Provider.Adapter, "sba")
	switch kind {
	case "sba":
		return (sba.Module{ID: m.ID, Name: m.Name, Version: m.Version, Definition: c.Definition}).Source(c.ProviderSource)
	case "model-js":
		return c.Definition.BarSource(m.ID, m.Name, m.Version, c.ProviderSource)
	case "bar":
		return c.ProviderSource, nil
	case "table":
		return "", fmt.Errorf("table SBA packages are schema-only and have no executable preview view")
	case "js":
		return "", fmt.Errorf("legacy js SBA packages cannot be rendered by sba_preview; use script_check/script_run or author a unified sba module")
	default:
		return "", fmt.Errorf("unsupported SBA adapter %q for preview", kind)
	}
}

// applySBAMockArgs seeds barArgs storage and mockFetch from mock.json without
// overriding keys explicitly supplied by the caller.
func applySBAMockArgs(barArgs map[string]any, mockRaw json.RawMessage) {
	if len(mockRaw) == 0 {
		return
	}
	var mockDoc map[string]any
	if err := json.Unmarshal(mockRaw, &mockDoc); err != nil {
		return
	}
	if rawStorage, ok := mockDoc["storage"].(map[string]any); ok && len(rawStorage) > 0 {
		merged := map[string]any{}
		for k, v := range rawStorage {
			merged[k] = v
		}
		if existing, ok := barArgs["storage"].(map[string]any); ok {
			for k, v := range existing {
				merged[k] = v
			}
		}
		barArgs["storage"] = merged
	}
	if _, hasExplicit := barArgs["mockFetch"]; hasExplicit {
		return
	}
	if mf, ok := mockDoc["mockFetch"].(map[string]any); ok && len(mf) > 0 {
		barArgs["mockFetch"] = mf
		return
	}
	if rules, ok := mockDoc["http"].([]any); ok && len(rules) > 0 {
		mf := map[string]any{}
		for _, item := range rules {
			rule, ok := item.(map[string]any)
			if !ok {
				continue
			}
			match, _ := rule["match"].(string)
			match = strings.TrimSpace(match)
			if match == "" {
				continue
			}
			entry := map[string]any{}
			if status, ok := rule["status"]; ok {
				entry["status"] = status
			}
			if body, ok := rule["body"]; ok {
				entry["body"] = body
			}
			mf[match] = entry
		}
		if len(mf) > 0 {
			barArgs["mockFetch"] = mf
		}
	}
}
