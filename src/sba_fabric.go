package main

import (
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
)

// The package path may import the same pure-data JS declarations already
// supported by the app's Fabric editor, including default-object exports that
// do not provide an engine meta() hook. Never apply this fallback to legacy
// packages or to visual adapters whose render/metadata should still validate.
func sbaDataOnlyMeta(detail community.WidgetDetail) (engine.Meta, bool) {
	if detail.SBA == nil || detail.SBA.Definition.Provider.Adapter != "js" {
		return engine.Meta{}, false
	}
	decl, hasUI, err := fabric.InspectJS(detail.Manifest.ID, detail.Source)
	if err != nil || decl == nil || !decl.IsDataOnly(hasUI) {
		return engine.Meta{}, false
	}
	return engine.Meta{
		Name:        firstNonEmpty(detail.Manifest.Name, decl.ID),
		Description: decl.Description,
		Version:     decl.Version,
		Icon:        "server",
		Category:    "network",
		Platforms:   []string{caps.Desktop, caps.Mobile},
		Credentials: decl.Credentials,
	}, true
}
