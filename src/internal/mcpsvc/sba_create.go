package mcpsvc

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/sba"
)

func sbaCreateTool() Tool {
	manifest := obj(map[string]any{
		"id":   str("Stable package ID. For bar use the provider's XML id."),
		"name": str("Component name"), "version": str("Release version"),
		"kind":   map[string]any{"type": "string", "enum": []string{"sba", "js", "bar", "table", "model-js"}},
		"author": str("Author"), "icon": str("Icon name"), "description": str("Short description"),
		"category":    str("Market category"),
		"permissions": map[string]any{"type": "array", "items": str("Declared permission")},
		"platforms":   map[string]any{"type": "array", "items": str("Target platform")},
		"presentation": obj(map[string]any{
			"windows":       map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": sba.WindowOrder}},
			"primaryWindow": str("One declared window"),
			"detailLayout":  str("centered, split or full, requires detail"),
		}),
	}, "id", "name", "version")
	manifest["description"] = "SBA v1 manifest. Omit kind for a unified module. Format, host API and entry default to v1. Use definition.windows to limit surfaces."
	return Tool{
		Name:        "sba_create",
		Description: "Default authoring tool. Build a single .sba from export default {render(env){return {title,big,sub,lines}}}. Optionally override card, panel or detail with h() trees. Legacy providers require an explicit kind. Returns filename and packageBase64 offline. With install=true, install/update through the writable running app and return the installed IDs instead. Never creates loose scripts or plugins.",
		InputSchema: obj(map[string]any{
			"manifest":   manifest,
			"source":     str("Exact module source or legacy provider source."),
			"definition": map[string]any{"type": "object", "description": "component.ir.json. Optional for unified modules (provider.entry defaults to component.js when definition omitted), required for model-js."},
			"readme":     str("Optional README.md"), "changelog": str("Optional CHANGELOG.md"),
			"mock":              map[string]any{"type": "object", "description": "Optional mock.json for offline previews"},
			"previewBase64":     str("Light preview bytes as padded base64"),
			"previewDarkBase64": str("Dark preview bytes as padded base64"),
			"install":           boolProp("Default false. True uses the running app's SBA installer and requires write access."),
		}, "manifest", "source"),
	}
}

type sbaCreateArgs struct {
	Manifest                         community.SBAManifest
	Definition                       *sba.Definition
	Source, Readme, Changelog        string
	Mock                             json.RawMessage
	PreviewBase64, PreviewDarkBase64 string
	Install                          bool
}

// Build with the same format, validation and archive writer as the CLI.
// Only authored bytes enter the package. In particular, there are no paths
// to resolve on the host and no user settings or runtime data to import.
func (args sbaCreateArgs) pack() ([]byte, error) {
	m := args.Manifest
	if args.Definition == nil {
		if m.Kind == "" {
			m.Kind = "sba"
		}
		if m.Kind == "model-js" {
			return nil, fmt.Errorf("provide a full definition for model-js")
		}
		if m.Kind == "sba" {
			d := sba.Native("sba", cmp.Or(m.File, "component.js"))
			args.Definition = &d
		} else {
			native, err := community.AdaptSource(m.Widget, args.Source)
			if err != nil {
				return nil, err
			}
			args.Definition = &native.Definition
		}
	}
	if p := m.Presentation; p != nil && args.Definition.Unified() && len(p.Windows) > 0 {
		if len(args.Definition.Windows) > 0 {
			return nil, fmt.Errorf("declare windows only once")
		}
		args.Definition.Windows = make(map[string]sba.WindowBinding)
		for _, key := range p.Windows {
			if _, exists := args.Definition.Windows[key]; exists {
				return nil, fmt.Errorf("duplicate window %q", key)
			}
			args.Definition.Windows[key] = sba.WindowBinding{}
		}
		p.Windows = nil
	}
	m.Kind = cmp.Or(m.Kind, args.Definition.Provider.Adapter)
	m.File = cmp.Or(m.File, args.Definition.Provider.Entry)
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(args.Source)))
	if m.SHA256 != "" && m.SHA256 != sum {
		return nil, fmt.Errorf("manifest.sha256 does not match provider source")
	}
	m.SHA256 = sum
	content := &community.SBAContent{Manifest: m, Definition: *args.Definition, ProviderSource: args.Source}
	bundle := community.WidgetBundle{Detail: community.WidgetDetail{
		SBA: content, Readme: args.Readme, Changelog: args.Changelog, Mock: args.Mock,
	}}
	var err error
	bundle.PreviewLight, err = base64.StdEncoding.DecodeString(args.PreviewBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid previewBase64: %w", err)
	}
	bundle.PreviewDark, err = base64.StdEncoding.DecodeString(args.PreviewDarkBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid previewDarkBase64: %w", err)
	}
	raw, err := community.PackSBA(bundle)
	if err != nil {
		return nil, err
	}
	if len(raw) > maxSBAAttachment {
		return nil, fmt.Errorf("SBA archive exceeds 5 MiB")
	}
	// PackSBA validates structure. Check the executable provider as well.
	switch m.Kind {
	case "", "sba":
		src, err := (sba.Module{ID: m.ID, Name: m.Name, Version: m.Version, Definition: *args.Definition}).Source(args.Source)
		if err != nil {
			return nil, err
		}
		if _, _, err := bar.CompileCheck(src); err != nil {
			return nil, err
		}
	case "bar":
		spec, _, err := bar.CompileCheck(args.Source)
		if err != nil {
			return nil, err
		}
		if spec.ID != m.ID {
			return nil, fmt.Errorf("bar id %q must match manifest.id %q", spec.ID, m.ID)
		}
	case "js":
		if _, err := plugins.CheckSource(m.File, args.Source); err != nil {
			return nil, err
		}
	case "model-js":
		src, err := args.Definition.BarSource(m.ID, m.Name, m.Version, args.Source)
		if err != nil {
			return nil, err
		}
		if _, _, err = bar.CompileCheck(src); err != nil {
			return nil, err
		}
	}
	return raw, nil
}

func (s Server) createSBA(ctx context.Context, raw json.RawMessage) (string, error) {
	args := sbaCreateArgs{Manifest: community.SBAManifest{
		Format: sba.Format, FormatVersion: sba.Version, HostAPI: community.RuntimeAPI{Min: 1}, Entry: sba.ModelFile,
	}}
	if !json.Valid(raw) {
		return "", fmt.Errorf("invalid sba_create arguments")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&args); err != nil {
		return "", fmt.Errorf("sba_create: %w", err)
	}
	if args.Install {
		if s.readOnly() {
			return "", fmt.Errorf("MCP server is read-only")
		}
		if s.SBAHost == nil {
			return "", fmt.Errorf("install requires the running app; omit install to build an offline .sba")
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	archive, err := args.pack()
	if err != nil {
		return "", err
	}
	info, err := inspectSBA(archive)
	if err != nil {
		return "", err
	}
	reply := struct {
		sbaInspection
		Filename      string        `json:"filename"`
		PackageBase64 string        `json:"packageBase64,omitempty"`
		Installed     *SBAInstalled `json:"installed,omitempty"`
	}{sbaInspection: info, Filename: info.ID + ".sba"}
	if args.Install {
		installed, err := s.SBAHost.InstallSBA(ctx, archive, info.ID)
		if err != nil {
			return "", err
		}
		reply.Installed = &installed
	} else {
		reply.PackageBase64 = base64.StdEncoding.EncodeToString(archive)
	}
	data, err := json.Marshal(reply)
	return string(data), err
}
