package main

import (
	"slices"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

func applyCommunityLimits(script *store.Script, resolved spec.Resolved) {
	script.CommunityMenuOnly = resolved.MenuOnly
	script.CommunityPlatforms = ""
	if len(resolved.OSes) != len(caps.Systems) {
		script.CommunityPlatforms = strings.Join(resolved.Platforms, " ")
	}
}

func communityIndexSpec(widget community.Widget) spec.Resolved {
	meta := engine.Meta{Platforms: widget.Platforms, Menubar: true, MenuOnly: widget.MenuOnly}
	for _, permission := range widget.Permissions {
		switch strings.ToLower(strings.TrimSpace(permission)) {
		case caps.CameraPreview, "camera":
			meta.MenuOnly = true
			meta.Needs = append(meta.Needs, caps.CameraPreview)
		case caps.Exec, "shell":
			meta.Needs = append(meta.Needs, caps.Exec)
		case caps.Files:
			meta.Needs = append(meta.Needs, caps.Files)
		case caps.Notifications:
			meta.Needs = append(meta.Needs, caps.Notifications)
		}
	}
	return spec.Resolve(meta)
}

func communitySourceSpec(detail community.WidgetDetail) (spec.Resolved, error) {
	manifest := communityIndexSpec(detail.Manifest)
	if !manifest.SupportsOS(caps.OS()) {
		return manifest, nil
	}
	var meta engine.Meta
	if detail.Manifest.Kind == "bar" || bar.IsBarSource(detail.Source) {
		component, err := bar.Parse(detail.Source)
		if err != nil {
			return spec.Resolved{}, err
		}
		meta = spec.BarMeta(component)
	} else {
		script, err := engine.CompileLang(detail.Manifest.Name, detail.Source, curLang())
		if err != nil {
			fallback, pure := sbaDataOnlyMeta(detail)
			if !pure {
				return spec.Resolved{}, err
			}
			meta = fallback
		} else {
			meta = script.Meta
		}
	}
	return spec.Resolve(meta).Intersect(manifest), nil
}

func stripLegacyShellPermission(perms []string) []string {
	var out []string
	for _, p := range perms {
		if strings.EqualFold(strings.TrimSpace(p), "shell") {
			continue
		}
		out = append(out, p)
	}
	return out
}

func communityCatalog(widgets []community.Widget) []community.Widget {
	catalog := slices.Clone(widgets)
	for index, widget := range catalog {
		if widget.Kind != "bar" || widget.SHA256 == "" {
			continue
		}
		bundle, ok := community.EmbeddedWidget(widget.ID)
		if !ok || bundle.Detail.Manifest.SHA256 != widget.SHA256 {
			continue
		}
		component, err := bar.Parse(bundle.Detail.Source)
		if err != nil {
			continue
		}
		if len(component.CommandPerms) == 0 {
			widget.Permissions = stripLegacyShellPermission(widget.Permissions)
			catalog[index].Permissions = widget.Permissions
		}
		resolved := spec.Resolve(spec.BarMeta(component)).Intersect(communityIndexSpec(widget))
		if len(resolved.OSes) > 0 {
			catalog[index].Platforms = resolved.Platforms
			catalog[index].MenuOnly = resolved.MenuOnly
		}
	}
	return catalog
}
