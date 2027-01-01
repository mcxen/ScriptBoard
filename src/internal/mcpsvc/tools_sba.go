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
		{Name: "sba_inspect", Description: "Validate and inspect an attached SBA v1 archive offline without executing its provider. Returns publication metadata, window names, adapter, archive size and digest.", InputSchema: attachment()},
		{Name: "sba_install", Description: "Install or update an attached SBA v1 archive through the running app's normal import lifecycle. Requires a writable app host; preserves compatible local data and placement.", InputSchema: attachment()},
		{Name: "sba_list", Description: "List installed SBA packages and whether a previous authored archive exists. Requires the running app host.", InputSchema: obj(map[string]any{})},
		{Name: "sba_export", Description: "Return an installed original SBA archive (current or previous) as base64, not component runtime data. Requires the running app host.", InputSchema: obj(map[string]any{"id": str("Stable package ID from sba_list"), "previous": boolProp("Export previous authored version instead of current (default false)")}, "id")},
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
