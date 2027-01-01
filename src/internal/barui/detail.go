package barui

import (
	"fmt"
	"math"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

const (
	DefaultDetailWidth       = 860
	DefaultDetailHeight      = 640
	DefaultSplitDetailWidth  = 980
	DefaultSplitDetailHeight = 680
	DefaultDetailMaxWidth    = 1120
	DefaultDetailImageSide   = 1280
	FullDetailImageSide      = 1600
)

// DetailSize describes the preferred layout mode and dimensions of a .bar
// component's full-window detail surface.
type DetailSize struct {
	Layout   string  `json:"layout"`             // "centered" | "split" | "full"
	Width    float32 `json:"width"`              // preferred window width
	Height   float32 `json:"height"`             // preferred window height
	MaxWidth float32 `json:"maxWidth,omitempty"` // content max width for "centered"
	Custom   bool    `json:"custom"`             // true for an author-supplied detail tree
	Fallback string  `json:"fallback,omitempty"` // inherited presentation, empty when not available
}

// DetailSizing resolves the layout mode and dimensions for snap's detail page.
func DetailSizing(snap bar.Snapshot, sp bar.Spec) DetailSize {
	ds := DetailSize{
		Layout:   "centered",
		Width:    DefaultDetailWidth,
		Height:   DefaultDetailHeight,
		MaxWidth: DefaultDetailMaxWidth,
		Custom:   snap.HasCustomDetail(),
	}
	// A preferred width/height on the inherited card or popover must not
	// shrink the new detail window back down to the compact surface size.
	if source := snap.SBADetailFallback(); source != "" {
		ds.Fallback = source
	} else if !ds.Custom {
		switch {
		case snap.Panel != nil:
			ds.Fallback = "panel"
		case snap.Card != nil:
			ds.Fallback = "card"
		}
	}

	layout := strings.ToLower(strings.TrimSpace(sp.DetailLayout))
	if snap.Detail != nil && snap.Detail.Props != nil {
		if l, ok := PropString(snap.Detail.Props, "layout"); ok {
			switch strings.ToLower(strings.TrimSpace(l)) {
			case "split", "full", "centered":
				layout = strings.ToLower(strings.TrimSpace(l))
			}
		}
	}
	if layout == "" && snap.Detail != nil {
		switch snap.Detail.Type {
		case "Split":
			layout = "split"
		case "CategoryRail":
			layout = "full"
		default:
			layout = "centered"
		}
	}
	if layout != "" {
		ds.Layout = layout
	}
	switch ds.Layout {
	case "split":
		ds.Width = DefaultSplitDetailWidth
		ds.Height = DefaultSplitDetailHeight
		ds.MaxWidth = 0
	case "full":
		if snap.Detail != nil && snap.Detail.Type == "CategoryRail" {
			ds.Width = DefaultSplitDetailWidth
			ds.Height = DefaultSplitDetailHeight
		}
		ds.MaxWidth = 0
	}

	if snap.SBADetailFallback() == "" && snap.Detail != nil && snap.Detail.Props != nil {
		if w, ok := PropFloat(snap.Detail.Props, "preferredWidth"); ok && w > 0 && !math.IsInf(float64(w), 0) {
			ds.Width = clampF(w, 320, 1440)
		}
		if h, ok := PropFloat(snap.Detail.Props, "preferredHeight"); ok && h > 0 && !math.IsInf(float64(h), 0) {
			ds.Height = clampF(h, 240, 1080)
		}
		if mw, ok := PropFloat(snap.Detail.Props, "maxWidth"); ok && mw > 0 && !math.IsInf(float64(mw), 0) {
			ds.MaxWidth = clampF(mw, 320, 1600)
		}
	}
	return ds
}

// AuditDetailSnapshot inspects snap.Detail (or the fallback node) with rules
// tailored for wide detail mini-apps rather than narrow glass menubar popovers.
func AuditDetailSnapshot(snap bar.Snapshot, sp bar.Spec) VisualAudit {
	var a VisualAudit
	if snap.Error != "" {
		a.Warnings = append(a.Warnings, fmt.Sprintf("runtime error present: %s", snap.Error))
	}
	target := snap.Detail
	if target == nil {
		a.Warnings = append(a.Warnings, "detail is empty; preview is showing fallback surface")
		if snap.Panel != nil {
			target = snap.Panel
		} else {
			target = snap.Card
		}
	}
	if target == nil {
		a.OK = len(a.Warnings) == 0
		return a
	}

	hardcodedWarned := false
	tinyFontWarned := false
	authMissingWarned := false
	actionsSeen := map[string]bool{}
	var walk func(n *bar.Node, depth int, inheritedRaw bool)
	walk = func(n *bar.Node, depth int, inheritedRaw bool) {
		if n == nil {
			return
		}
		a.NodeCount++
		if depth > a.MaxDepth {
			a.MaxDepth = depth
		}
		for _, id := range []string{n.OnClickID, n.OnChangeID, n.OnSubmitID, n.OnSortID, n.OnSeriesChangeID, n.OnViewChangeID, n.OnBackID, n.OnReachEndID, n.OnStickyChangeID, n.OnLoadMoreID} {
			if id != "" && !actionsSeen[id] {
				actionsSeen[id] = true
				a.ActionCount++
			}
		}
		switch n.Type {
		case "Text":
			a.TextCount++
			if fs, ok := PropFloat(n.Props, "fontSize"); ok && fs > 0 && fs < 10 && !tinyFontWarned {
				tinyFontWarned = true
				a.Warnings = append(a.Warnings, fmt.Sprintf("fontSize %.1f on Text %q is below 10px readability floor", fs, n.Text))
			}
		case "Markdown", "RichText", "KeyValue", "EmptyState":
			a.TextCount++
		case "Ring", "Progress", "PixelGrid", "Gallery", "Video", "Image":
			a.HasVisualization = true
			if (n.Type == "Image" || n.Type == "Video" || n.Type == "Gallery") && nodeUsesAuth(n.Props) && len(sp.Permissions) == 0 && !authMissingWarned {
				authMissingWarned = true
				a.Warnings = append(a.Warnings, fmt.Sprintf("%s requests auth=\"component\" without declaring <permissions><network origin=\"...\"/></permissions>", n.Type))
			}
		case "List", "CollectionView", "CardGrid", "CardRail":
			a.TextCount++
			if n.Type == "CollectionView" || n.OnChangeID != "" || n.OnViewChangeID != "" {
				a.HasInteractive = true
			}
			if n.Type == "CardRail" {
				a.HasVisualization = true
			}
			if nodeUsesAuth(n.Props) && len(sp.Permissions) == 0 && !authMissingWarned {
				authMissingWarned = true
				a.Warnings = append(a.Warnings, fmt.Sprintf("%s requests auth=\"component\" without declaring <permissions><network origin=\"...\"/></permissions>", n.Type))
			}
		case "CategoryRail":
			a.TextCount++
			a.HasInteractive = true
		case "Chart":
			a.HasVisualization = true
			if n.OnChangeID != "" || n.OnSeriesChangeID != "" || propBool(n.Props, "interactive", false) {
				a.HasInteractive = true
			}
		case "Table":
			a.HasVisualization = true
			a.HasInteractive = a.HasInteractive || n.OnSortID != "" || n.OnChangeID != ""
		case "Split":
			if len(n.Children) < 2 {
				a.Warnings = append(a.Warnings, "Split node expects two children (sidebar and detail pane)")
			}
			a.HasInteractive = true
		case "Button", "Segmented", "Switch", "ListRow", "Input", "TextArea", "NumberInput", "Select", "Checkbox", "Slider", "RadioGroup", "Stepper", "Popover", "Menu", "Pagination":
			a.HasInteractive = true
		case "Avatar":
			a.HasVisualization = true
			if n.OnClickID != "" {
				a.HasInteractive = true
			}
		}

		isRaw := inheritedRaw || propBool(n.Props, "rawColor", false)
		if v, ok := n.Props["adaptColors"].(bool); ok && !v {
			isRaw = true
		}
		if !isRaw {
			for _, key := range []string{"background", "textColor", "color", "borderColor", "valueColor", "iconBg"} {
				if raw, ok := PropString(n.Props, key); ok {
					if colortheme.IsHardcodedAdaptiveHazard(raw) && !hardcodedWarned {
						hardcodedWarned = true
						a.Warnings = append(a.Warnings, fmt.Sprintf("hardcoded %q color %q breaks Light/Dark adaptation; prefer semantic tokens (surfaceCard, text, textMuted, accent)", key, raw))
					}
				}
			}
		}
		for _, ch := range n.Children {
			walk(ch, depth+1, isRaw)
		}
	}
	walk(target, 1, false)

	if a.MaxDepth > 16 {
		a.Warnings = append(a.Warnings, fmt.Sprintf("deep detail VDOM nesting (depth %d); consider flattening sections", a.MaxDepth))
	}
	a.OK = len(a.Warnings) == 0
	return a
}
