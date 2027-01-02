package bar

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// ChoiceOption represents one normalized option in Select, RadioGroup, or
// Segmented interactive controls.
type ChoiceOption struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
}

// ParseChoiceOptions parses an options prop array into normalized ChoiceOption
// items, returning any structural validation issues (missing/duplicate values
// or invalid item types).
func ParseChoiceOptions(raw any) ([]ChoiceOption, []string) {
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, []string{"options must be an array"}
	}
	out := make([]ChoiceOption, 0, len(list))
	seen := make(map[string]bool, len(list))
	var issues []string
	for idx, item := range list {
		var opt ChoiceOption
		switch v := item.(type) {
		case string:
			s := strings.TrimSpace(v)
			opt.Value = s
			opt.Label = s
		case map[string]any:
			opt.Value = strings.TrimSpace(asString(v["value"]))
			opt.Label = strings.TrimSpace(asString(v["label"]))
			if opt.Label == "" {
				opt.Label = opt.Value
			}
			opt.Description = strings.TrimSpace(asString(v["description"]))
			opt.Icon = strings.TrimSpace(asString(v["icon"]))
			opt.Disabled = asBool(v["disabled"], false)
		default:
			issues = append(issues, fmt.Sprintf("options[%d] must be a string or {value, label} object", idx))
			continue
		}
		if opt.Value == "" {
			issues = append(issues, fmt.Sprintf("options[%d] has empty value", idx))
			continue
		}
		if seen[opt.Value] {
			issues = append(issues, fmt.Sprintf("duplicate option value %q", opt.Value))
			continue
		}
		seen[opt.Value] = true
		out = append(out, opt)
	}
	return out, issues
}

// DetailValidationIssue describes one error or warning found while validating
// a .bar component's detail tree.
type DetailValidationIssue struct {
	Severity string `json:"severity"` // "error" | "warning"
	Code     string `json:"code"`
	Path     string `json:"path"`
	NodeType string `json:"nodeType,omitempty"`
	Message  string `json:"message"`
}

// DetailValidationResult summarizes schema and enum validation of a detail
// snapshot.
type DetailValidationResult struct {
	OK       bool                    `json:"ok"`
	Errors   []DetailValidationIssue `json:"errors,omitempty"`
	Warnings []DetailValidationIssue `json:"warnings,omitempty"`
}

var knownNodeTypes = map[string]bool{
	// Layout
	"Adaptive": true, "Summary": true, "Column": true, "Row": true, "Box": true, "Scroll": true,
	"Spacer": true, "Divider": true, "Split": true,
	"List": true, "CollectionView": true, "CardGrid": true,
	"CategoryRail": true, "CardRail": true,
	// Content
	"Text": true, "Icon": true, "Badge": true, "StatusDot": true,
	"ListRow": true, "Markdown": true, "RichText": true,
	"KeyValue": true, "EmptyState": true, "Skeleton": true, "Avatar": true,
	// Media
	"Image": true, "Gallery": true, "Video": true, "QRCode": true,
	// Interactive
	"Button": true, "Select": true, "RadioGroup": true, "Segmented": true,
	"Switch": true, "Checkbox": true, "Stepper": true, "NumberInput": true,
	"Slider": true, "Input": true, "TextArea": true,
	"Popover": true, "Menu": true, "Pagination": true,
	// Visualization
	"Progress": true, "Ring": true, "Chart": true, "Table": true,
	"WorldMap": true, "StampCard": true, "PixelGrid": true,
}

// CollectionStat represents one compact icon+value metric badge on a feed/card item.
type CollectionStat struct {
	Icon  string `json:"icon,omitempty"`
	Label string `json:"label,omitempty"`
	Value string `json:"value"`
	Tone  string `json:"tone,omitempty"`
}

// CollectionItem is the normalized item representation shared by List,
// CardGrid, and CollectionView (grid + list + cards + icons + table + feed) layout nodes.
type CollectionItem struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	Subtitle         string            `json:"subtitle,omitempty"`
	Description      string            `json:"description,omitempty"`
	Caption          string            `json:"caption,omitempty"`
	Src              string            `json:"src,omitempty"`
	Thumb            string            `json:"thumb,omitempty"`
	Alt              string            `json:"alt,omitempty"`
	Width            float64           `json:"width,omitempty"`
	Height           float64           `json:"height,omitempty"`
	AspectRatio      string            `json:"aspectRatio,omitempty"`
	Icon             string            `json:"icon,omitempty"`
	IconColor        string            `json:"iconColor,omitempty"`
	IconBg           string            `json:"iconBg,omitempty"`
	IconPlain        bool              `json:"iconPlain,omitempty"`
	Dot              string            `json:"dot,omitempty"`
	DotAnim          string            `json:"dotAnimation,omitempty"`
	Pulse            bool              `json:"pulse,omitempty"`
	Value            string            `json:"value,omitempty"`
	Unit             string            `json:"unit,omitempty"`
	Delta            string            `json:"delta,omitempty"`
	DeltaTone        string            `json:"deltaTone,omitempty"`
	Trailing         string            `json:"trailing,omitempty"`
	TrailingCol      string            `json:"trailingColor,omitempty"`
	Meta             string            `json:"meta,omitempty"`
	Badge            string            `json:"badge,omitempty"`
	BadgeTone        string            `json:"badgeTone,omitempty"`
	Footer           string            `json:"footer,omitempty"`
	Tone             string            `json:"tone,omitempty"`
	Mono             bool              `json:"mono,omitempty"`
	Chevron          *bool             `json:"chevron,omitempty"`
	Active           bool              `json:"active,omitempty"`
	Disabled         bool              `json:"disabled,omitempty"`
	Rank             string            `json:"rank,omitempty"`
	OverlayTitle     string            `json:"overlayTitle,omitempty"`
	OverlaySubtitle  string            `json:"overlaySubtitle,omitempty"`
	Tags             []string          `json:"tags,omitempty"`
	Preset           string            `json:"preset,omitempty"`
	Background       string            `json:"background,omitempty"`
	BorderColor      string            `json:"borderColor,omitempty"`
	WatermarkIcon    string            `json:"watermarkIcon,omitempty"`
	WatermarkSvg     string            `json:"watermarkSvg,omitempty"`
	WatermarkColor   string            `json:"watermarkColor,omitempty"`
	WatermarkRotate  float64           `json:"watermarkRotate,omitempty"`
	WatermarkOpacity float64           `json:"watermarkOpacity,omitempty"`
	Author           string            `json:"author,omitempty"`
	Avatar           string            `json:"avatar,omitempty"`
	Timestamp        string            `json:"timestamp,omitempty"`
	Pinned           bool              `json:"pinned,omitempty"`
	Unread           bool              `json:"unread,omitempty"`
	Stats            []CollectionStat  `json:"stats,omitempty"`
	Cells            map[string]string `json:"cells,omitempty"`
}

// RailCategory describes one left-rail navigation entry in CategoryRail.
type RailCategory struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Badge     string `json:"badge,omitempty"`
	BadgeTone string `json:"badgeTone,omitempty"`
	Subtitle  string `json:"subtitle,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Group     string `json:"group,omitempty"`
	Disabled  bool   `json:"disabled,omitempty"`
}

// RailSection describes one content section paired with a RailCategory by ID.
type RailSection struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle,omitempty"`
	Badge     string `json:"badge,omitempty"`
	BadgeTone string `json:"badgeTone,omitempty"`
}

// ParseRailCategories parses a CategoryRail categories prop into normalized
// RailCategory items and validation issues.
func ParseRailCategories(raw any) ([]RailCategory, []string) {
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, []string{"categories must be an array"}
	}
	out := make([]RailCategory, 0, len(list))
	seen := make(map[string]bool, len(list))
	var issues []string
	for idx, entry := range list {
		var cat RailCategory
		switch v := entry.(type) {
		case string:
			s := strings.TrimSpace(v)
			cat.ID = s
			cat.Label = s
		case map[string]any:
			cat.ID = strings.TrimSpace(asString(v["id"]))
			if cat.ID == "" {
				cat.ID = strings.TrimSpace(asString(v["key"]))
			}
			cat.Label = strings.TrimSpace(asString(v["label"]))
			if cat.Label == "" {
				cat.Label = strings.TrimSpace(asString(v["title"]))
			}
			if cat.Label == "" {
				cat.Label = cat.ID
			}
			cat.Badge = strings.TrimSpace(asString(v["badge"]))
			cat.BadgeTone = strings.TrimSpace(asString(v["badgeTone"]))
			cat.Subtitle = strings.TrimSpace(asString(v["subtitle"]))
			cat.Icon = strings.TrimSpace(asString(v["icon"]))
			cat.Group = strings.TrimSpace(asString(v["group"]))
			cat.Disabled = asBool(v["disabled"], false)
		default:
			issues = append(issues, fmt.Sprintf("categories[%d] must be a string or {id, label} object", idx))
			continue
		}
		if cat.ID == "" {
			issues = append(issues, fmt.Sprintf("categories[%d] has empty id", idx))
			continue
		}
		if seen[cat.ID] {
			issues = append(issues, fmt.Sprintf("duplicate category id %q", cat.ID))
			continue
		}
		seen[cat.ID] = true
		out = append(out, cat)
	}
	return out, issues
}

// ParseRailSections parses a CategoryRail sections prop into normalized
// RailSection descriptors and validation issues.
func ParseRailSections(raw any) ([]RailSection, []string) {
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, []string{"sections must be an array"}
	}
	out := make([]RailSection, 0, len(list))
	seen := make(map[string]bool, len(list))
	var issues []string
	for idx, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			issues = append(issues, fmt.Sprintf("sections[%d] must be an object with {id, title}", idx))
			continue
		}
		sec := RailSection{
			ID:        strings.TrimSpace(asString(m["id"])),
			Title:     strings.TrimSpace(asString(m["title"])),
			Subtitle:  strings.TrimSpace(asString(m["subtitle"])),
			Badge:     strings.TrimSpace(asString(m["badge"])),
			BadgeTone: strings.TrimSpace(asString(m["badgeTone"])),
		}
		if sec.ID == "" {
			sec.ID = strings.TrimSpace(asString(m["category"]))
		}
		if sec.ID == "" {
			sec.ID = strings.TrimSpace(asString(m["key"]))
		}
		if sec.ID == "" {
			issues = append(issues, fmt.Sprintf("sections[%d] has empty id", idx))
			continue
		}
		if seen[sec.ID] {
			issues = append(issues, fmt.Sprintf("duplicate section id %q", sec.ID))
			continue
		}
		seen[sec.ID] = true
		out = append(out, sec)
	}
	return out, issues
}

// ParseCollectionItems parses an items array for List, CardGrid, or
// CollectionView into normalized CollectionItem entries.
func ParseCollectionItems(raw any) ([]CollectionItem, []string) {
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, []string{"items must be an array"}
	}
	out := make([]CollectionItem, 0, len(list))
	seen := make(map[string]bool, len(list))
	var issues []string
	for idx, entry := range list {
		var it CollectionItem
		switch v := entry.(type) {
		case string:
			s := strings.TrimSpace(v)
			it.ID = strconv.Itoa(idx)
			it.Title = s
		case map[string]any:
			it.ID = strings.TrimSpace(asString(v["id"]))
			if it.ID == "" {
				it.ID = strings.TrimSpace(asString(v["key"]))
			}
			if it.ID == "" {
				it.ID = strconv.Itoa(idx)
			}
			it.Title = strings.TrimSpace(asString(v["title"]))
			if it.Title == "" {
				it.Title = strings.TrimSpace(asString(v["label"]))
			}
			it.Subtitle = strings.TrimSpace(asString(v["subtitle"]))
			it.Description = strings.TrimSpace(asString(v["description"]))
			it.Caption = strings.TrimSpace(asString(v["caption"]))
			src := strings.TrimSpace(asString(v["src"]))
			if src == "" {
				src = strings.TrimSpace(asString(v["url"]))
			}
			if src == "" {
				src = strings.TrimSpace(asString(v["image"]))
			}
			thumb := strings.TrimSpace(asString(v["thumb"]))
			if thumb == "" {
				thumb = strings.TrimSpace(asString(v["thumbnail"]))
			}
			if src == "" {
				src = thumb
			}
			if thumb == "" {
				thumb = src
			}
			it.Src = src
			it.Thumb = thumb
			it.Alt = strings.TrimSpace(asString(v["alt"]))
			if w, ok := toFloat64(v["width"]); ok && w > 0 {
				it.Width = w
			}
			if h, ok := toFloat64(v["height"]); ok && h > 0 {
				it.Height = h
			}
			if ar, exists := v["aspectRatio"]; exists && ar != nil {
				it.AspectRatio = strings.TrimSpace(asString(ar))
			}
			it.Icon = strings.TrimSpace(asString(v["icon"]))
			it.IconColor = strings.TrimSpace(asString(v["iconColor"]))
			it.IconBg = strings.TrimSpace(asString(v["iconBg"]))
			it.IconPlain = asBool(v["iconPlain"], false)
			it.Dot = strings.TrimSpace(asString(v["dot"]))
			it.DotAnim = strings.TrimSpace(asString(v["dotAnimation"]))
			it.Pulse = asBool(v["pulse"], false)
			it.Value = strings.TrimSpace(asString(v["value"]))
			it.Unit = strings.TrimSpace(asString(v["unit"]))
			it.Delta = strings.TrimSpace(asString(v["delta"]))
			it.DeltaTone = strings.TrimSpace(asString(v["deltaTone"]))
			it.Trailing = strings.TrimSpace(asString(v["trailing"]))
			it.TrailingCol = strings.TrimSpace(asString(v["trailingColor"]))
			if it.TrailingCol == "" {
				it.TrailingCol = strings.TrimSpace(asString(v["valueColor"]))
			}
			it.Meta = strings.TrimSpace(asString(v["meta"]))
			it.Badge = strings.TrimSpace(asString(v["badge"]))
			it.BadgeTone = strings.TrimSpace(asString(v["badgeTone"]))
			it.Footer = strings.TrimSpace(asString(v["footer"]))
			it.Tone = strings.TrimSpace(asString(v["tone"]))
			it.Mono = asBool(v["mono"], false)
			if ch, ok := v["chevron"].(bool); ok {
				it.Chevron = &ch
			}
			it.Active = asBool(v["active"], false) || asBool(v["selected"], false)
			it.Disabled = asBool(v["disabled"], false)
			it.Rank = strings.TrimSpace(asString(v["rank"]))
			it.OverlayTitle = strings.TrimSpace(asString(v["overlayTitle"]))
			if it.OverlayTitle == "" {
				it.OverlayTitle = strings.TrimSpace(asString(v["percent"]))
			}
			if it.OverlayTitle == "" {
				it.OverlayTitle = strings.TrimSpace(asString(v["stat"]))
			}
			it.OverlaySubtitle = strings.TrimSpace(asString(v["overlaySubtitle"]))
			if it.OverlaySubtitle == "" {
				it.OverlaySubtitle = strings.TrimSpace(asString(v["overlayCaption"]))
			}
			if it.OverlaySubtitle == "" {
				it.OverlaySubtitle = strings.TrimSpace(asString(v["statLabel"]))
			}
			if rawTags, ok := v["tags"].([]any); ok && len(rawTags) > 0 {
				tags := make([]string, 0, len(rawTags))
				for _, t := range rawTags {
					if ts := strings.TrimSpace(asString(t)); ts != "" {
						tags = append(tags, ts)
					}
				}
				it.Tags = tags
			}
			it.Preset = strings.TrimSpace(asString(v["preset"]))
			it.Background = strings.TrimSpace(asString(v["background"]))
			it.BorderColor = strings.TrimSpace(asString(v["borderColor"]))
			it.WatermarkIcon = strings.TrimSpace(asString(v["watermarkIcon"]))
			it.WatermarkSvg = strings.TrimSpace(asString(v["watermarkSvg"]))
			it.WatermarkColor = strings.TrimSpace(asString(v["watermarkColor"]))
			if wr, ok := toFloat64(v["watermarkRotate"]); ok {
				it.WatermarkRotate = wr
			}
			if wo, ok := toFloat64(v["watermarkOpacity"]); ok && wo > 0 {
				it.WatermarkOpacity = wo
			}
			it.Author = strings.TrimSpace(asString(v["author"]))
			it.Avatar = strings.TrimSpace(asString(v["avatar"]))
			it.Timestamp = strings.TrimSpace(asString(v["timestamp"]))
			if it.Timestamp == "" {
				it.Timestamp = strings.TrimSpace(asString(v["time"]))
			}
			it.Pinned = asBool(v["pinned"], false)
			it.Unread = asBool(v["unread"], false)
			if rawStats, ok := v["stats"].([]any); ok && len(rawStats) > 0 {
				stats := make([]CollectionStat, 0, len(rawStats))
				for _, rs := range rawStats {
					if sm, ok := rs.(map[string]any); ok {
						val := strings.TrimSpace(asString(sm["value"]))
						lbl := strings.TrimSpace(asString(sm["label"]))
						if val != "" || lbl != "" {
							stats = append(stats, CollectionStat{
								Icon:  strings.TrimSpace(asString(sm["icon"])),
								Label: lbl,
								Value: val,
								Tone:  strings.TrimSpace(asString(sm["tone"])),
							})
						}
					}
				}
				it.Stats = stats
			}
			if rawCells, ok := v["cells"].(map[string]any); ok && len(rawCells) > 0 {
				cells := make(map[string]string, len(rawCells))
				for ck, cv := range rawCells {
					cells[strings.TrimSpace(ck)] = strings.TrimSpace(asString(cv))
				}
				it.Cells = cells
			}
		default:
			issues = append(issues, fmt.Sprintf("items[%d] must be a string or object", idx))
			continue
		}
		if seen[it.ID] {
			issues = append(issues, fmt.Sprintf("duplicate item id %q", it.ID))
			continue
		}
		seen[it.ID] = true
		out = append(out, it)
	}
	return out, issues
}

// KeyValueItem represents one normalized label-value row in KeyValue.
type KeyValueItem struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Secondary   string `json:"secondary,omitempty"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	IconColor   string `json:"iconColor,omitempty"`
	Badge       string `json:"badge,omitempty"`
	BadgeTone   string `json:"badgeTone,omitempty"`
	ValueColor  string `json:"valueColor,omitempty"`
	Mono        bool   `json:"mono,omitempty"`
}

// ParseKeyValueItems parses either multi-row KeyValue items or a single-row
// shorthand { label, value, ... }.
func ParseKeyValueItems(props map[string]any) ([]KeyValueItem, []string) {
	if props == nil {
		return nil, nil
	}
	parseOne := func(m map[string]any) KeyValueItem {
		return KeyValueItem{
			Label:       strings.TrimSpace(asString(m["label"])),
			Value:       strings.TrimSpace(asString(m["value"])),
			Secondary:   strings.TrimSpace(asString(m["secondary"])),
			Description: strings.TrimSpace(asString(m["description"])),
			Icon:        strings.TrimSpace(asString(m["icon"])),
			IconColor:   strings.TrimSpace(asString(m["iconColor"])),
			Badge:       strings.TrimSpace(asString(m["badge"])),
			BadgeTone:   strings.TrimSpace(asString(m["badgeTone"])),
			ValueColor:  strings.TrimSpace(asString(m["valueColor"])),
			Mono:        asBool(m["mono"], false),
		}
	}
	if raw, exists := props["items"]; exists && raw != nil {
		list, ok := raw.([]any)
		if !ok {
			return nil, []string{"KeyValue items must be an array"}
		}
		out := make([]KeyValueItem, 0, len(list))
		var issues []string
		for idx, entry := range list {
			m, ok := entry.(map[string]any)
			if !ok {
				issues = append(issues, fmt.Sprintf("items[%d] must be an object with {label, value}", idx))
				continue
			}
			item := parseOne(m)
			if item.Label == "" && item.Value == "" {
				issues = append(issues, fmt.Sprintf("items[%d] has empty label and value", idx))
				continue
			}
			out = append(out, item)
		}
		return out, issues
	}
	if lbl := strings.TrimSpace(asString(props["label"])); lbl != "" {
		return []KeyValueItem{parseOne(props)}, nil
	}
	return nil, nil
}

// NormalizeCollectionView maps view aliases onto canonical CollectionView view names.
func NormalizeCollectionView(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "grid":
		return "grid", true
	case "list":
		return "list", true
	case "cards", "colorcard", "colorcards", "tiles", "pastel":
		return "cards", true
	case "icons", "icon", "iconlist":
		return "icons", true
	case "table":
		return "table", true
	case "feed", "posts":
		return "feed", true
	default:
		return strings.ToLower(strings.TrimSpace(raw)), false
	}
}

// ParseCollectionViews normalizes CollectionView's views prop into ChoiceOptions.
// When omitted, defaults to ["grid", "list"].
func ParseCollectionViews(raw any) ([]ChoiceOption, []string) {
	if raw == nil {
		return []ChoiceOption{
			{Value: "grid", Label: "Grid", Icon: "layout-grid"},
			{Value: "list", Label: "List", Icon: "list"},
		}, nil
	}
	opts, issues := ParseChoiceOptions(raw)
	for i := range opts {
		v, ok := NormalizeCollectionView(opts[i].Value)
		opts[i].Value = v
		if !ok {
			issues = append(issues, fmt.Sprintf("unsupported CollectionView view %q (allowed: grid, list, cards, icons, table, feed)", opts[i].Value))
		}
		if opts[i].Icon == "" {
			switch v {
			case "grid":
				opts[i].Icon = "layout-grid"
			case "list":
				opts[i].Icon = "list"
			case "cards":
				opts[i].Icon = "layers"
			case "icons":
				opts[i].Icon = "sparkles"
			case "table":
				opts[i].Icon = "table"
			case "feed":
				opts[i].Icon = "newspaper"
			}
		}
	}
	return opts, issues
}

// ParseAspectRatio parses an aspect ratio preset ("16:9", "4:3", "3:2", "1:1",
// "3:4", "2:3", "auto") or positive numeric ratio (W/H).
func ParseAspectRatio(raw any) (ratio float64, isAuto bool, ok bool) {
	if raw == nil {
		return 0, false, true
	}
	if num, isNum := toFloat64(raw); isNum {
		if math.IsNaN(num) || math.IsInf(num, 0) || num < 0.2 || num > 5.0 {
			return 0, false, false
		}
		return num, false, true
	}
	s := strings.ToLower(strings.TrimSpace(asString(raw)))
	if s == "" {
		return 0, false, true
	}
	if s == "auto" {
		return 0, true, true
	}
	if s == "square" {
		return 1.0, false, true
	}
	if s == "portrait" {
		return 3.0 / 4.0, false, true
	}
	if s == "poster" {
		return 2.0 / 3.0, false, true
	}
	if s == "landscape" {
		return 4.0 / 3.0, false, true
	}
	if s == "wide" {
		return 16.0 / 9.0, false, true
	}
	if a, b, hasColon := strings.Cut(s, ":"); hasColon {
		w, errW := strconv.ParseFloat(strings.TrimSpace(a), 64)
		h, errH := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if errW != nil || errH != nil || w <= 0 || h <= 0 {
			return 0, false, false
		}
		r := w / h
		if r < 0.2 || r > 5.0 {
			return 0, false, false
		}
		return r, false, true
	}
	if a, b, hasSlash := strings.Cut(s, "/"); hasSlash {
		w, errW := strconv.ParseFloat(strings.TrimSpace(a), 64)
		h, errH := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if errW != nil || errH != nil || w <= 0 || h <= 0 {
			return 0, false, false
		}
		r := w / h
		if r < 0.2 || r > 5.0 {
			return 0, false, false
		}
		return r, false, true
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil && v >= 0.2 && v <= 5.0 {
		return v, false, true
	}
	return 0, false, false
}

// ParseGapToken resolves a numeric DIP gap or semantic gap tier ("none", "xs",
// "sm", "md", "lg").
func ParseGapToken(raw any) (val float32, set bool, ok bool) {
	if raw == nil {
		return 0, false, true
	}
	if num, isNum := toFloat64(raw); isNum {
		if math.IsNaN(num) || math.IsInf(num, 0) || num < 0 || num > 64 {
			return 0, true, false
		}
		return float32(num), true, true
	}
	switch strings.ToLower(strings.TrimSpace(asString(raw))) {
	case "":
		return 0, false, true
	case "none":
		return 0, true, true
	case "xs":
		return 4, true, true
	case "sm":
		return 8, true, true
	case "md":
		return 12, true, true
	case "lg":
		return 16, true, true
	default:
		return 0, true, false
	}
}

// NormalizeDensity resolves density presets for List and KeyValue.
func NormalizeDensity(raw any) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(asString(raw)))
	switch s {
	case "", "standard", "normal", "default":
		return "standard", true
	case "compact":
		return "compact", true
	case "comfortable", "relaxed", "spacious":
		return "comfortable", true
	default:
		return "", false
	}
}

// IsKnownNodeType reports whether typ is a supported .bar VDOM node type.
func IsKnownNodeType(typ string) bool {
	return knownNodeTypes[typ]
}

// ValidateDetailTree validates snap.Detail (and manifest declarations in sp)
// for structural correctness, prop types, and enum/range constraints.
func ValidateDetailTree(sp Spec, snap Snapshot) DetailValidationResult {
	var res DetailValidationResult
	addErr := func(code, path, nodeType, msg string) {
		res.Errors = append(res.Errors, DetailValidationIssue{
			Severity: "error", Code: code, Path: path, NodeType: nodeType, Message: msg,
		})
	}
	addWarn := func(code, path, nodeType, msg string) {
		res.Warnings = append(res.Warnings, DetailValidationIssue{
			Severity: "warning", Code: code, Path: path, NodeType: nodeType, Message: msg,
		})
	}

	if snap.Error != "" {
		addErr("runtime_error", "detail", "", fmt.Sprintf("render runtime error: %s", snap.Error))
	}
	if snap.Detail == nil {
		if sp.HasDeclaredDetail() {
			addErr("missing_detail_tree", "detail", "", "component declares detail surface or detail-layout, but render(env) returned no detail node")
		} else {
			addWarn("detail_fallback", "detail", "", "component returned no custom detail tree; host falls back to panel/card")
		}
		res.OK = len(res.Errors) == 0
		return res
	}

	treeRes := ValidateNodeTree(snap.Detail, "detail")
	res.Errors = append(res.Errors, treeRes.Errors...)
	res.Warnings = append(res.Warnings, treeRes.Warnings...)
	res.OK = len(res.Errors) == 0
	return res
}

// ValidateNodeTree validates a VDOM subtree rooted at rootPath.
func ValidateNodeTree(root *Node, rootPath string) DetailValidationResult {
	var res DetailValidationResult
	if root == nil {
		res.OK = true
		return res
	}
	if rootPath == "" {
		rootPath = "root"
	}
	addErr := func(code, path, nodeType, msg string) {
		res.Errors = append(res.Errors, DetailValidationIssue{
			Severity: "error", Code: code, Path: path, NodeType: nodeType, Message: msg,
		})
	}
	addWarn := func(code, path, nodeType, msg string) {
		res.Warnings = append(res.Warnings, DetailValidationIssue{
			Severity: "warning", Code: code, Path: path, NodeType: nodeType, Message: msg,
		})
	}

	seenKeys := map[string]string{}
	var walk func(n *Node, path string)
	walk = func(n *Node, path string) {
		if n == nil {
			return
		}
		if !knownNodeTypes[n.Type] {
			addErr("unknown_node_type", path, n.Type, fmt.Sprintf("unsupported node type %q", n.Type))
		}
		props := n.Props
		if key := strings.TrimSpace(asString(props["key"])); key != "" {
			if prev, exists := seenKeys[key]; exists {
				addWarn("duplicate_key", path, n.Type, fmt.Sprintf("duplicate key %q (already used at %s)", key, prev))
			} else {
				seenKeys[key] = path
			}
		}

		switch n.Type {
		case "Adaptive":
			if len(n.Children) == 0 {
				addErr("adaptive_empty", path, n.Type, "Adaptive requires a default child")
			}
			for i, child := range n.Children {
				if child == nil {
					continue
				}
				for _, key := range []string{"atWidth", "atHeight"} {
					if raw, ok := child.Props[key]; ok {
						if v, valid := toFloat64(raw); !valid || v < 0 {
							addErr("adaptive_minimum", path, n.Type, fmt.Sprintf("child %d needs non-negative %s", i, key))
						}
					}
				}
			}
		case "Split":
			if len(n.Children) < 2 {
				addErr("split_children_count", path, n.Type, fmt.Sprintf("Split requires 2 children (sidebar and detail pane), got %d", len(n.Children)))
			}
			if raw, exists := props["layout"]; exists {
				if l := strings.ToLower(strings.TrimSpace(asString(raw))); l != "" && l != "split" && l != "centered" && l != "full" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Split layout %q (allowed: split, centered, full)", l))
				}
			}
			if sw, ok := toFloat64(props["sidebarWidth"]); ok && (sw < 140 || sw > 600) {
				addWarn("split_sidebar_width", path, n.Type, fmt.Sprintf("sidebarWidth %.0f is outside recommended range 180..520", sw))
			}
			if asBool(props["activeDetail"], false) && n.OnBackID == "" {
				addWarn("split_missing_onback", path, n.Type, "Split sets activeDetail=true without onBack handler for narrow-screen back navigation")
			}

		case "Select", "RadioGroup", "Segmented":
			opts, optIssues := ParseChoiceOptions(props["options"])
			for _, iss := range optIssues {
				addErr("invalid_option", path, n.Type, iss)
			}
			if len(opts) == 0 {
				addErr("missing_options", path, n.Type, fmt.Sprintf("%s requires a non-empty options array", n.Type))
			} else {
				allowed := make([]string, len(opts))
				optMap := make(map[string]ChoiceOption, len(opts))
				for i, o := range opts {
					allowed[i] = o.Value
					optMap[o.Value] = o
				}
				rawVal, hasVal := props["value"]
				val := strings.TrimSpace(asString(rawVal))
				if hasVal && rawVal != nil && val != "" {
					if matched, ok := optMap[val]; !ok {
						addErr("invalid_enum_value", path, n.Type,
							fmt.Sprintf("%s value %q is not in declared options [%s]", n.Type, val, strings.Join(allowed, ", ")))
					} else if matched.Disabled {
						addWarn("disabled_enum_value", path, n.Type,
							fmt.Sprintf("%s current value %q refers to a disabled option", n.Type, val))
					}
				} else if n.Type == "RadioGroup" || n.Type == "Segmented" {
					addWarn("missing_enum_value", path, n.Type,
						fmt.Sprintf("%s omits current value (options: [%s])", n.Type, strings.Join(allowed, ", ")))
				}
			}
			if n.Type == "RadioGroup" {
				if dir := strings.ToLower(strings.TrimSpace(asString(props["direction"]))); dir != "" && dir != "vertical" && dir != "horizontal" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid RadioGroup direction %q (allowed: vertical, horizontal)", dir))
				}
				if ori := strings.ToLower(strings.TrimSpace(asString(props["orientation"]))); ori != "" && ori != "vertical" && ori != "horizontal" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid RadioGroup orientation %q (allowed: vertical, horizontal)", ori))
				}
				if v := strings.ToLower(strings.TrimSpace(asString(props["variant"]))); v != "" && v != "list" && v != "card" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid RadioGroup variant %q (allowed: list, card)", v))
				}
			}
			if n.Type == "Segmented" {
				vRaw := asString(props["variant"])
				if vRaw == "" {
					vRaw = asString(props["style"])
				}
				v := strings.ToLower(strings.TrimSpace(vRaw))
				if v != "" && !slices.Contains([]string{"filled", "text", "plain", "minimal", "ghost", "inline", "underline"}, v) {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Segmented variant %q (allowed: filled, text, underline)", v))
				}
			}

		case "Stepper", "NumberInput", "Slider":
			lo, hasMin := toFloat64(props["min"])
			hi, hasMax := toFloat64(props["max"])
			if hasMin && hasMax && hi <= lo {
				addErr("invalid_numeric_range", path, n.Type, fmt.Sprintf("%s max (%.4g) must be greater than min (%.4g)", n.Type, hi, lo))
			}
			if rawStep, exists := props["step"]; exists && rawStep != nil {
				st, ok := toFloat64(rawStep)
				if !ok || st <= 0 || math.IsNaN(st) || math.IsInf(st, 0) {
					addErr("invalid_step", path, n.Type, fmt.Sprintf("%s step must be a positive number", n.Type))
				}
			}
			if rawVal, exists := props["value"]; exists && rawVal != nil {
				val, ok := toFloat64(rawVal)
				if !ok || math.IsNaN(val) || math.IsInf(val, 0) {
					addErr("invalid_prop_type", path, n.Type, fmt.Sprintf("%s value must be numeric", n.Type))
				} else {
					effLo := lo
					effHi := hi
					if !hasMax {
						effHi = effLo + 100
					}
					if (hasMin && val < effLo) || (hasMax && val > effHi) {
						addErr("value_out_of_range", path, n.Type, fmt.Sprintf("%s value %.4g is outside [%.4g, %.4g]", n.Type, val, effLo, effHi))
					}
				}
			}

		case "Switch", "Checkbox":
			if raw, exists := props["checked"]; exists && raw != nil {
				if _, ok := raw.(bool); !ok {
					addErr("invalid_prop_type", path, n.Type, fmt.Sprintf("%s checked must be a boolean", n.Type))
				}
			}

		case "Gallery":
			items, ok := props["items"].([]any)
			if !ok || len(items) == 0 {
				addErr("missing_gallery_items", path, n.Type, "Gallery requires a non-empty items array")
			}
			if l := strings.ToLower(strings.TrimSpace(asString(props["layout"]))); l != "" && l != "grid" && l != "carousel" && l != "strip" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Gallery layout %q (allowed: grid, carousel, strip)", l))
			}
			if fit := strings.ToLower(strings.TrimSpace(asString(props["fit"]))); fit != "" && fit != "contain" && fit != "cover" && fit != "fill" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Gallery fit %q (allowed: cover, contain, fill)", fit))
			}
			if rawCols, exists := props["columns"]; exists && rawCols != nil {
				if cols, ok := toFloat64(rawCols); !ok || cols < 1 || cols > 6 {
					addErr("invalid_prop_range", path, n.Type, "Gallery columns must be between 1 and 6")
				}
			}
			if rawMinW, exists := props["minColumnWidth"]; exists && rawMinW != nil {
				if mw, ok := toFloat64(rawMinW); !ok || mw < 60 || mw > 600 {
					addErr("invalid_prop_range", path, n.Type, "Gallery minColumnWidth must be between 60 and 600 DIP")
				}
			}
			if rawAR, exists := props["aspectRatio"]; exists && rawAR != nil {
				if _, _, ok := ParseAspectRatio(rawAR); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Gallery aspectRatio %q (use '1:1', '4:3', '16:9', '2:3', 'auto', or a number in 0.2..5)", asString(rawAR)))
				}
			}
			if rawGap, exists := props["gap"]; exists && rawGap != nil {
				if _, _, ok := ParseGapToken(rawGap); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Gallery gap %q (use number 0..64 or none|xs|sm|md|lg)", asString(rawGap)))
				}
			}
			if rawMax, exists := props["maxItems"]; exists && rawMax != nil {
				if mi, ok := toFloat64(rawMax); !ok || mi < 0 || mi > 100 {
					addErr("invalid_prop_range", path, n.Type, "Gallery maxItems must be between 0 and 100")
				}
			}
			if cm := strings.ToLower(strings.TrimSpace(asString(props["captionMode"]))); cm != "" && cm != "overlay" && cm != "below" && cm != "none" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Gallery captionMode %q (allowed: overlay, below, none)", cm))
			}

		case "List":
			if _, exists := props["items"]; !exists {
				addErr("missing_list_items", path, n.Type, "List requires an items array")
			} else {
				items, itemIssues := ParseCollectionItems(props["items"])
				for _, iss := range itemIssues {
					addErr("invalid_list_item", path, n.Type, iss)
				}
				if sel := strings.TrimSpace(asString(props["selected"])); sel != "" && len(items) > 0 {
					if !slices.ContainsFunc(items, func(it CollectionItem) bool { return it.ID == sel }) {
						addWarn("unknown_selected_id", path, n.Type, fmt.Sprintf("List selected id %q does not match any item id", sel))
					}
				}
			}
			if rawVar, exists := props["variant"]; exists && rawVar != nil {
				lv := strings.ToLower(strings.TrimSpace(asString(rawVar)))
				if lv != "" && lv != "default" && lv != "list" && lv != "icon" && lv != "icons" && lv != "colorcard" && lv != "cards" && lv != "pastel" && lv != "feed" && lv != "table" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid List variant %q (allowed: default, icon, colorCard, feed, table)", asString(rawVar)))
				}
			}
			if rawDen, exists := props["density"]; exists && rawDen != nil {
				if _, ok := NormalizeDensity(rawDen); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid List density %q (allowed: compact, standard, comfortable)", asString(rawDen)))
				}
			}
			if rawTS, exists := props["thumbSize"]; exists && rawTS != nil {
				if ts, ok := toFloat64(rawTS); !ok || ts < 20 || ts > 120 {
					addErr("invalid_prop_range", path, n.Type, "List thumbSize must be between 20 and 120 DIP")
				}
			}
			if rawTA, exists := props["thumbAspect"]; exists && rawTA != nil {
				if _, _, ok := ParseAspectRatio(rawTA); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid List thumbAspect %q", asString(rawTA)))
				}
			}

		case "CollectionView":
			views, viewIssues := ParseCollectionViews(props["views"])
			for _, iss := range viewIssues {
				addErr("invalid_prop_enum", path, n.Type, iss)
			}
			if len(views) == 0 {
				addErr("missing_views", path, n.Type, "CollectionView requires at least one view (grid, list, cards, icons, table, feed)")
			}
			allowedViews := make([]string, len(views))
			for i, v := range views {
				allowedViews[i] = v.Value
			}
			if rawView, exists := props["view"]; exists && rawView != nil {
				v, _ := NormalizeCollectionView(asString(rawView))
				if v != "" && !slices.Contains(allowedViews, v) {
					addErr("invalid_enum_value", path, n.Type, fmt.Sprintf("CollectionView view %q is not in declared views [%s]", v, strings.Join(allowedViews, ", ")))
				}
			}
			if rawDef, exists := props["defaultView"]; exists && rawDef != nil {
				v, _ := NormalizeCollectionView(asString(rawDef))
				if v != "" && !slices.Contains(allowedViews, v) {
					addErr("invalid_enum_value", path, n.Type, fmt.Sprintf("CollectionView defaultView %q is not in declared views [%s]", v, strings.Join(allowedViews, ", ")))
				}
			}
			hasItems := props["items"] != nil
			if !hasItems && len(n.Children) < 2 {
				addErr("missing_collection_source", path, n.Type, "CollectionView requires either an items array or 2 child views ([gridNode, listNode])")
			}
			if hasItems {
				items, itemIssues := ParseCollectionItems(props["items"])
				for _, iss := range itemIssues {
					addErr("invalid_collection_item", path, n.Type, iss)
				}
				if sel := strings.TrimSpace(asString(props["selected"])); sel != "" && len(items) > 0 {
					if !slices.ContainsFunc(items, func(it CollectionItem) bool { return it.ID == sel }) {
						addWarn("unknown_selected_id", path, n.Type, fmt.Sprintf("CollectionView selected id %q does not match any item id", sel))
					}
				}
			}
			if gm, ok := props["grid"].(map[string]any); ok {
				if rawCols, exists := gm["columns"]; exists && rawCols != nil {
					if cols, ok := toFloat64(rawCols); !ok || cols < 1 || cols > 6 {
						addErr("invalid_prop_range", path, n.Type, "CollectionView grid.columns must be between 1 and 6")
					}
				}
				if rawMinW, exists := gm["minColumnWidth"]; exists && rawMinW != nil {
					if mw, ok := toFloat64(rawMinW); !ok || mw < 60 || mw > 600 {
						addErr("invalid_prop_range", path, n.Type, "CollectionView grid.minColumnWidth must be between 60 and 600 DIP")
					}
				}
				if rawAR, exists := gm["aspectRatio"]; exists && rawAR != nil {
					if _, _, ok := ParseAspectRatio(rawAR); !ok {
						addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CollectionView grid.aspectRatio %q", asString(rawAR)))
					}
				}
				if rawGap, exists := gm["gap"]; exists && rawGap != nil {
					if _, _, ok := ParseGapToken(rawGap); !ok {
						addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CollectionView grid.gap %q", asString(rawGap)))
					}
				}
			}
			if lm, ok := props["list"].(map[string]any); ok {
				if rawDen, exists := lm["density"]; exists && rawDen != nil {
					if _, ok := NormalizeDensity(rawDen); !ok {
						addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CollectionView list.density %q (allowed: compact, standard, comfortable)", asString(rawDen)))
					}
				}
			}

		case "CardGrid":
			hasItems := props["items"] != nil
			if !hasItems && len(n.Children) == 0 {
				addWarn("empty_card_grid", path, n.Type, "CardGrid has neither items nor children")
			}
			if hasItems {
				_, itemIssues := ParseCollectionItems(props["items"])
				for _, iss := range itemIssues {
					addErr("invalid_card_item", path, n.Type, iss)
				}
			}
			if rawCols, exists := props["columns"]; exists && rawCols != nil {
				if cols, ok := toFloat64(rawCols); !ok || cols < 1 || cols > 6 {
					addErr("invalid_prop_range", path, n.Type, "CardGrid columns must be between 1 and 6")
				}
			}
			if rawMinW, exists := props["minColumnWidth"]; exists && rawMinW != nil {
				if mw, ok := toFloat64(rawMinW); !ok || mw < 100 || mw > 600 {
					addErr("invalid_prop_range", path, n.Type, "CardGrid minColumnWidth must be between 100 and 600 DIP")
				}
			}
			if rawGap, exists := props["gap"]; exists && rawGap != nil {
				if _, _, ok := ParseGapToken(rawGap); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CardGrid gap %q (use number 0..64 or none|xs|sm|md|lg)", asString(rawGap)))
				}
			}
			if v := strings.ToLower(strings.TrimSpace(asString(props["variant"]))); v != "" && v != "card" && v != "subtle" && v != "outlined" && v != "colorcard" && v != "pastel" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CardGrid variant %q (allowed: card, subtle, outlined, colorCard)", v))
			}

		case "CategoryRail":
			cats, catIssues := ParseRailCategories(props["categories"])
			for _, iss := range catIssues {
				addErr("invalid_rail_category", path, n.Type, iss)
			}
			if len(cats) == 0 {
				addErr("missing_rail_categories", path, n.Type, "CategoryRail requires a non-empty categories array")
			}
			secs, secIssues := ParseRailSections(props["sections"])
			for _, iss := range secIssues {
				addErr("invalid_rail_section", path, n.Type, iss)
			}
			if len(secs) == 0 {
				addErr("missing_rail_sections", path, n.Type, "CategoryRail requires a non-empty sections array")
			}
			if len(cats) > 0 {
				catMap := make(map[string]RailCategory, len(cats))
				catIDs := make([]string, len(cats))
				for i, c := range cats {
					catMap[c.ID] = c
					catIDs[i] = c.ID
				}
				for _, propKey := range []string{"activeCategory", "selected", "value", "defaultCategory", "defaultSelected"} {
					if raw, exists := props[propKey]; exists && raw != nil {
						val := strings.TrimSpace(asString(raw))
						if val != "" {
							if matched, ok := catMap[val]; !ok {
								addErr("invalid_enum_value", path, n.Type, fmt.Sprintf("CategoryRail %s %q is not in declared categories [%s]", propKey, val, strings.Join(catIDs, ", ")))
							} else if matched.Disabled {
								addWarn("disabled_enum_value", path, n.Type, fmt.Sprintf("CategoryRail %s %q refers to a disabled category", propKey, val))
							}
						}
					}
				}
				secSet := make(map[string]bool, len(secs))
				for _, s := range secs {
					secSet[s.ID] = true
					if _, ok := catMap[s.ID]; !ok {
						addWarn("unmatched_rail_section", path, n.Type, fmt.Sprintf("CategoryRail section %q has no matching category id", s.ID))
					}
				}
				for _, c := range cats {
					if !c.Disabled && len(secs) > 0 && !secSet[c.ID] {
						addWarn("unmatched_rail_category", path, n.Type, fmt.Sprintf("CategoryRail category %q has no matching section", c.ID))
					}
				}
			}
			if rawL, exists := props["layout"]; exists && rawL != nil {
				if l := strings.ToLower(strings.TrimSpace(asString(rawL))); l != "" && l != "full" && l != "split" && l != "centered" {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CategoryRail layout %q (allowed: full, split, centered)", l))
				}
			}
			if rawRW, exists := props["railWidth"]; exists && rawRW != nil {
				if rw, ok := toFloat64(rawRW); !ok || rw < 88 || rw > 280 {
					addErr("invalid_prop_range", path, n.Type, "CategoryRail railWidth must be between 88 and 280 DIP")
				}
			}
			if rawCW, exists := props["collapseWidth"]; exists && rawCW != nil {
				if cw, ok := toFloat64(rawCW); !ok || cw < 360 || cw > 1200 {
					addErr("invalid_prop_range", path, n.Type, "CategoryRail collapseWidth must be between 360 and 1200 DIP")
				}
			}
			if rawSG, exists := props["sectionGap"]; exists && rawSG != nil {
				if _, _, ok := ParseGapToken(rawSG); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CategoryRail sectionGap %q (use number 0..64 or none|xs|sm|md|lg)", asString(rawSG)))
				}
			}
			if rawSpy, exists := props["scrollSpy"]; exists && rawSpy != nil {
				if _, ok := rawSpy.(bool); !ok {
					addErr("invalid_prop_type", path, n.Type, "CategoryRail scrollSpy must be a boolean")
				}
			}
			if rawCG, exists := props["defaultCollapsedGroups"]; exists && rawCG != nil {
				if _, ok := rawCG.([]any); !ok {
					addErr("invalid_prop_type", path, n.Type, "CategoryRail defaultCollapsedGroups must be an array of group names")
				}
			}

		case "CardRail":
			hasItems := props["items"] != nil
			if !hasItems && len(n.Children) == 0 {
				addWarn("empty_card_rail", path, n.Type, "CardRail has neither items nor children")
			}
			if hasItems {
				items, itemIssues := ParseCollectionItems(props["items"])
				for _, iss := range itemIssues {
					addErr("invalid_card_item", path, n.Type, iss)
				}
				if sel := strings.TrimSpace(asString(props["selected"])); sel != "" && len(items) > 0 {
					if !slices.ContainsFunc(items, func(it CollectionItem) bool { return it.ID == sel }) {
						addWarn("unknown_selected_id", path, n.Type, fmt.Sprintf("CardRail selected id %q does not match any item id", sel))
					}
				}
			}
			if v := strings.ToLower(strings.TrimSpace(asString(props["variant"]))); v != "" && v != "image" && v != "rank" && v != "overlay" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CardRail variant %q (allowed: image, rank, overlay)", v))
			}
			if rawCW, exists := props["cardWidth"]; exists && rawCW != nil {
				if cw, ok := toFloat64(rawCW); !ok || cw < 100 || cw > 520 {
					addErr("invalid_prop_range", path, n.Type, "CardRail cardWidth must be between 100 and 520 DIP")
				}
			}
			if rawPeek, exists := props["peek"]; exists && rawPeek != nil {
				if pk, ok := toFloat64(rawPeek); !ok || pk < 0 || pk > 120 {
					addErr("invalid_prop_range", path, n.Type, "CardRail peek must be between 0 and 120 DIP")
				}
			}
			if rawGap, exists := props["gap"]; exists && rawGap != nil {
				if _, _, ok := ParseGapToken(rawGap); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CardRail gap %q (use number 0..64 or none|xs|sm|md|lg)", asString(rawGap)))
				}
			}
			if rawAR, exists := props["aspectRatio"]; exists && rawAR != nil {
				if _, _, ok := ParseAspectRatio(rawAR); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid CardRail aspectRatio %q", asString(rawAR)))
				}
			}
			if rawRows, exists := props["rows"]; exists && rawRows != nil {
				if rows, ok := toFloat64(rawRows); !ok || rows < 1 || rows > 5 {
					addErr("invalid_prop_range", path, n.Type, "CardRail rows must be between 1 and 5")
				}
			}
			if rawRad, exists := props["radius"]; exists && rawRad != nil {
				if rad, ok := toFloat64(rawRad); !ok || rad < 0 || rad > 32 {
					addErr("invalid_prop_range", path, n.Type, "CardRail radius must be between 0 and 32 DIP")
				}
			}

		case "KeyValue":
			rows, kvIssues := ParseKeyValueItems(props)
			for _, iss := range kvIssues {
				addErr("invalid_kv_item", path, n.Type, iss)
			}
			if len(rows) == 0 {
				addErr("missing_kv_items", path, n.Type, "KeyValue requires either an items array or a non-empty label prop")
			}
			if l := strings.ToLower(strings.TrimSpace(asString(props["layout"]))); l != "" && l != "row" && l != "stacked" && l != "grid" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid KeyValue layout %q (allowed: row, stacked, grid)", l))
			}
			if rawDen, exists := props["density"]; exists && rawDen != nil {
				if _, ok := NormalizeDensity(rawDen); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid KeyValue density %q (allowed: compact, standard, comfortable)", asString(rawDen)))
				}
			}
			if rawCols, exists := props["columns"]; exists && rawCols != nil {
				if cols, ok := toFloat64(rawCols); !ok || cols < 1 || cols > 4 {
					addErr("invalid_prop_range", path, n.Type, "KeyValue columns must be between 1 and 4")
				}
			}

		case "EmptyState":
			if strings.TrimSpace(asString(props["title"])) == "" {
				addWarn("missing_empty_title", path, n.Type, "EmptyState should specify a title")
			}
			if av := strings.ToLower(strings.TrimSpace(asString(props["actionVariant"]))); av != "" && av != "default" && av != "primary" && av != "soft" && av != "ghost" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid EmptyState actionVariant %q (allowed: default, primary, soft, ghost)", av))
			}

		case "Skeleton":
			if v := strings.ToLower(strings.TrimSpace(asString(props["variant"]))); v != "" &&
				v != "lines" && v != "card" && v != "list" && v != "grid" && v != "hero" &&
				v != "article" && v != "reply" && v != "comment" && v != "feedrow" &&
				v != "post" && v != "feedcard" && v != "thread" && v != "detail" &&
				v != "split" && v != "table" && v != "colorcard" && v != "cardrail" && v != "gallery" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Skeleton variant %q (allowed: lines, card, list, grid, hero, article, reply, comment, feedRow, post, feedCard, thread, detail, split, table, colorCard, cardRail, gallery)", v))
			}
			if rawCnt, exists := props["count"]; exists && rawCnt != nil {
				if cnt, ok := toFloat64(rawCnt); !ok || cnt < 1 || cnt > 12 {
					addErr("invalid_prop_range", path, n.Type, "Skeleton count must be between 1 and 12")
				}
			}
			if rawRows, exists := props["rows"]; exists && rawRows != nil {
				if cnt, ok := toFloat64(rawRows); !ok || cnt < 1 || cnt > 12 {
					addErr("invalid_prop_range", path, n.Type, "Skeleton rows must be between 1 and 12")
				}
			}
			if rawCols, exists := props["columns"]; exists && rawCols != nil {
				if cols, ok := toFloat64(rawCols); !ok || cols < 1 || cols > 6 {
					addErr("invalid_prop_range", path, n.Type, "Skeleton columns must be between 1 and 6")
				}
			}
			if rawAR, exists := props["aspectRatio"]; exists && rawAR != nil {
				if _, _, ok := ParseAspectRatio(rawAR); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Skeleton aspectRatio %q", asString(rawAR)))
				}
			}
			if rawGap, exists := props["gap"]; exists && rawGap != nil {
				if _, _, ok := ParseGapToken(rawGap); !ok {
					addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Skeleton gap %q", asString(rawGap)))
				}
			}

			for _, limit := range []struct {
				name   string
				lo, hi float64
			}{
				{"sidebarWidth", 180, 520}, {"collapseWidth", 360, 1200},
			} {
				if raw, exists := props[limit.name]; exists && raw != nil {
					if v, ok := toFloat64(raw); !ok || v < limit.lo || v > limit.hi {
						addErr("invalid_prop_range", path, n.Type, fmt.Sprintf("Skeleton %s must be between %.0f and %.0f DIP", limit.name, limit.lo, limit.hi))
					}
				}
			}

		case "Video":
			if strings.TrimSpace(asString(props["src"])) == "" {
				addErr("missing_video_src", path, n.Type, "Video requires a non-empty src URL")
			}

		case "Image":
			if strings.TrimSpace(asString(props["src"])) == "" {
				addWarn("missing_image_src", path, n.Type, "Image has empty src")
			}
			if fit := strings.ToLower(strings.TrimSpace(asString(props["fit"]))); fit != "" && fit != "contain" && fit != "cover" && fit != "fill" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Image fit %q (allowed: contain, cover, fill)", fit))
			}

		case "Avatar":
			if shape := strings.ToLower(strings.TrimSpace(asString(props["shape"]))); shape != "" && shape != "circle" && shape != "rounded" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Avatar shape %q (allowed: circle, rounded)", shape))
			}
			if st := strings.ToLower(strings.TrimSpace(asString(props["status"]))); st != "" && st != "online" && st != "offline" && st != "warning" && st != "danger" && st != "none" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Avatar status %q (allowed: online, offline, warning, danger, none)", st))
			}

		case "Popover":
			if len(n.Children) != 2 {
				addErr("popover_children_count", path, n.Type, fmt.Sprintf("Popover requires 2 children (trigger and content), got %d", len(n.Children)))
			}

		case "Pagination":
			if m := strings.ToLower(strings.TrimSpace(asString(props["mode"]))); m != "" && m != "pagination" && m != "pages" && m != "loadmore" && m != "infinite" {
				addErr("invalid_prop_enum", path, n.Type, fmt.Sprintf("invalid Pagination mode %q (allowed: pagination, pages, loadMore, infinite)", m))
			}

		case "Markdown":
			if strings.TrimSpace(asString(props["text"])) == "" && strings.TrimSpace(n.Text) == "" {
				addWarn("empty_markdown", path, n.Type, "Markdown has empty text")
			}

		case "Table":
			table := ParseTable(props)
			if len(table.Columns) == 0 {
				addErr("missing_table_columns", path, n.Type, "Table requires a non-empty columns array")
			}
		}

		for idx, ch := range n.Children {
			if ch == nil {
				continue
			}
			walk(ch, fmt.Sprintf("%s.children[%d](%s)", path, idx, ch.Type))
		}
	}

	walk(root, rootPath)
	res.OK = len(res.Errors) == 0
	return res
}

// PropSchema documents one property of a Detail VDOM node for MCP schema
// discovery.
type PropSchema struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Default     any      `json:"default,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Description string   `json:"description"`
}

// EventSchema documents one callback prop on a Detail VDOM node.
type EventSchema struct {
	Name        string `json:"name"`
	ArgType     string `json:"argType"`
	Description string `json:"description"`
}

// NodeSchema documents one Detail VDOM node type, its $ui helper, props, and
// events.
type NodeSchema struct {
	Type     string        `json:"type"`
	Category string        `json:"category"` // layout | content | media | interactive | visualization
	Helper   string        `json:"helper,omitempty"`
	Summary  string        `json:"summary"`
	Props    []PropSchema  `json:"props,omitempty"`
	Events   []EventSchema `json:"events,omitempty"`
	Notes    string        `json:"notes,omitempty"`
}

// LayoutModeSchema documents one detail-layout mode.
type LayoutModeSchema struct {
	Mode          string  `json:"mode"`
	DefaultWidth  float32 `json:"defaultWidth"`
	DefaultHeight float32 `json:"defaultHeight"`
	MaxWidth      float32 `json:"maxWidth,omitempty"`
	Description   string  `json:"description"`
}

// DetailSchemaCatalog returns the complete machine-readable catalog of Detail
// node schemas, layout modes, and style tokens.
func DetailSchemaCatalog() map[string]any {
	return map[string]any{
		"schemaVersion": "1.0",
		"manifest": map[string]any{
			"sources":      SourceSchema(),
			"surfaces":     []string{"card", "panel", "detail"},
			"detailLayout": []string{"centered", "split", "full"},
			"example":      `<bar id="my-widget" surfaces="panel,detail" detail-layout="split">`,
		},
		"layouts": []LayoutModeSchema{
			{
				Mode:          "centered",
				DefaultWidth:  860,
				DefaultHeight: 640,
				MaxWidth:      1120,
				Description:   "Centered scrollable reading/dashboard column with default maxWidth=1120 DIP and 20 DIP canvas padding. Best for articles, settings forms, and single-column overviews.",
			},
			{
				Mode:          "split",
				DefaultWidth:  980,
				DefaultHeight: 680,
				Description:   "Full-viewport two-pane master-detail layout. Pair with root Split ($ui.masterDetail). Automatically collapses to list -> content + back bar below collapseWidth (default 680 DIP).",
			},
			{
				Mode:          "full",
				DefaultWidth:  860,
				DefaultHeight: 640,
				Description:   "Full-viewport edge-to-edge canvas with no maxWidth constraint. Best for large tables, maps, or custom multi-column workspaces.",
			},
		},
		"tokens": map[string]any{
			"spacing": map[string]float32{
				"canvasPadding": 20,
				"sectionGap":    16,
				"groupGap":      12,
				"itemGap":       8,
				"controlGap":    6,
				"fieldLabelGap": 4,
			},
			"gapTiers": map[string]float32{
				"none": 0,
				"xs":   4,
				"sm":   8,
				"md":   12,
				"lg":   16,
			},
			"densityTiers": map[string]any{
				"compact":     map[string]float32{"padY": 6, "padX": 10, "gap": 8, "thumbSize": 32, "minHeight": 36},
				"standard":    map[string]float32{"padY": 10, "padX": 12, "gap": 10, "thumbSize": 40, "minHeight": 48},
				"comfortable": map[string]float32{"padY": 14, "padX": 14, "gap": 12, "thumbSize": 48, "minHeight": 60},
			},
			"breakpoints": map[string]float32{
				"splitCollapse":         680,
				"railWidth":             136,
				"railCollapse":          640,
				"cardRailPeek":          28,
				"galleryMinColumnWidth": 160,
				"cardMinColumnWidth":    200,
				"narrowPhone":           390,
			},
			"typography": map[string]float32{
				"pageTitle":    22,
				"sectionTitle": 15,
				"body":         14,
				"control":      12.5,
				"caption":      11.5,
				"label":        11,
			},
			"radii": map[string]float32{
				"lightbox": 14,
				"card":     12,
				"media":    10,
				"control":  8,
				"item":     7,
				"pill":     999,
			},
			"colors": map[string][]string{
				"surfaces": {"surface", "surfaceCard", "surfaceElevated", "surfaceSubtle", "surfaceHover", "surfacePressed"},
				"text":     {"text", "textMuted", "textFaint"},
				"accents":  {"accent", "accentSurface", "success", "successSurface", "warning", "warningSurface", "danger", "dangerSurface", "purple", "purpleSurface", "cyan", "cyanSurface", "neutral", "neutralSurface"},
				"pastels":  {"pastelPink", "pastelPinkBorder", "pastelPinkInk", "pastelCream", "pastelCreamBorder", "pastelCreamInk", "pastelMint", "pastelMintBorder", "pastelMintInk", "pastelLavender", "pastelLavenderBorder", "pastelLavenderInk", "pastelSky", "pastelSkyBorder", "pastelSkyInk", "pastelSand", "pastelSandBorder", "pastelSandInk"},
				"vivids":   {"vividBlueFrom", "vividBlueTo", "vividBlueBorder", "vividGreenFrom", "vividGreenTo", "vividGreenBorder", "vividAmberFrom", "vividAmberTo", "vividAmberBorder", "vividRoseFrom", "vividRoseTo", "vividRoseBorder", "vividPurpleFrom", "vividPurpleTo", "vividPurpleBorder"},
				"borders":  {"border", "borderStrong", "transparent"},
			},
		},
		"categories": []string{"layout", "content", "media", "interactive", "visualization"},
		"nodes":      DetailNodeSchemas(),
	}
}

// DetailNodeSchemas returns schema entries for all supported Detail VDOM node
// types.
func DetailNodeSchemas() []NodeSchema {
	optionDesc := `Array of strings or { value: string, label?: string, description?: string, disabled?: boolean }. Current value is validated against declared option values.`
	return []NodeSchema{
		// --- Layout ---
		{
			Type: "Split", Category: "layout", Helper: "$ui.masterDetail",
			Summary: "Two-pane master-detail container with draggable divider on wide screens, right-pane async loading/refreshing/error/empty states, per-item detailKey scroll scoping, and automatic list -> detail + back-bar collapse on narrow screens.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique key to persist user-dragged split width."},
				{Name: "layout", Type: "string", Default: "split", Enum: []string{"split", "centered", "full"}, Description: "Optional layout override when Split is the detail root."},
				{Name: "sidebarWidth", Type: "number", Default: 300, Description: "Initial sidebar width in DIP (clamped to 180..520)."},
				{Name: "collapseWidth", Type: "number", Default: 680, Description: "Viewport width threshold below which Split collapses to single-pane navigation (360..1200)."},
				{Name: "activeDetail", Type: "boolean", Default: false, Description: "When collapsed on narrow viewports, true shows the second child (detail pane) with a back bar; false shows the sidebar."},
				{Name: "backLabel", Type: "string", Default: "返回 / Back", Description: "Back button label shown in collapsed narrow-screen detail pane."},
				{Name: "detailTitle", Type: "string", Description: "Optional single-line truncated title rendered next to the back button on narrow screens."},
				{Name: "collapsible", Type: "boolean", Default: false, Description: "Allow collapsing the sidebar on wide viewports."},
				{Name: "sidebarCollapsed", Type: "boolean", Default: false, Description: "Controlled collapsed state for the wide-screen sidebar."},
				{Name: "detailKey", Type: "string", Description: "Active item key for the right pane (alias: selectedKey); scopes right-pane scroll position and state per item."},
				{Name: "detailLoading", Type: "boolean", Default: false, Description: "Show a loading Skeleton in the right detail pane while fetching item details."},
				{Name: "detailSkeleton", Type: "string", Default: "article", Description: "Skeleton preset rendered in the right pane when detailLoading is true (e.g. 'article', 'thread', 'detail', 'post', 'lines')."},
				{Name: "detailRefreshing", Type: "boolean", Default: false, Description: "Show a non-destructive top refreshing pill above existing right-pane content."},
				{Name: "detailError", Type: "string", Description: "Error message rendered in the right pane with a retry CTA button."},
				{Name: "detailErrorAction", Type: "string", Default: "重试 / Retry", Description: "Retry button label shown when detailError is set."},
				{Name: "detailEmpty", Type: "boolean", Default: false, Description: "Show an EmptyState in the right pane (also shown automatically when no second child is supplied)."},
				{Name: "detailEmptyTitle", Type: "string", Default: "选择一项查看详情 / Select an item", Description: "Heading displayed in the right-pane EmptyState."},
				{Name: "detailEmptyDescription", Type: "string", Description: "Muted description displayed in the right-pane EmptyState."},
				{Name: "detailEmptyIcon", Type: "string", Default: "panel-right", Description: "Lucide icon displayed in the right-pane EmptyState."},
				{Name: "preferredWidth", Type: "number", Description: "Preferred detail window width (320..1440)."},
				{Name: "preferredHeight", Type: "number", Description: "Preferred detail window height (240..1080)."},
			},
			Events: []EventSchema{
				{Name: "onBack", ArgType: "none", Description: "Invoked when user clicks the narrow-screen back button."},
				{Name: "onToggleSidebar", ArgType: "boolean", Description: "Invoked when wide-screen sidebar collapse state toggles."},
				{Name: "onRetry", ArgType: "none", Description: "Invoked when user clicks the retry button in detailError state (alias: onRefresh; falls back to onClick)."},
			},
			Notes: "Requires 2 children: [sidebarNode, detailPaneNode]. Pair with top-level detailChrome: $ui.detailChrome({ topCapsule, topActions, bottomCapsule, bottomActions, bottomStatus }) (built with $ui.capsule) to mount top shell tabs/actions and a bottom floating capsule dock.",
		},
		{
			Type: "Column", Category: "layout", Helper: "h('Column', ...)",
			Summary: "Vertical flex container.",
			Props: []PropSchema{
				{Name: "gap", Type: "number", Description: "Spacing between children in DIP."},
				{Name: "padding", Type: "number | number[]", Description: "Scalar, [v, h], or [t, r, b, l] padding in DIP."},
				{Name: "fillWidth", Type: "boolean", Description: "Fill available horizontal width."},
				{Name: "fillHeight", Type: "boolean", Description: "Fill available vertical height."},
				{Name: "maxWidth", Type: "number", Description: "Maximum width in DIP (used on detail root in centered layout)."},
				{Name: "background", Type: "string", Description: "Semantic color token (e.g. surfaceCard, pastelPink, pastelCream) or CSS color."},
				{Name: "radius", Type: "number | number[]", Description: "Corner radius in DIP (scalar or 4-corner array)."},
				{Name: "borderWidth", Type: "number | number[]", Description: "Border thickness in DIP."},
				{Name: "borderColor", Type: "string", Description: "Border semantic color token (e.g. border, pastelPinkBorder)."},
			},
		},
		{
			Type: "Adaptive", Category: "layout", Helper: "h('Adaptive', {}, small, large)",
			Summary: "Shows the last child fitting the surface's atWidth and atHeight minima in DIP. First child is the fallback.",
		},
		{
			Type: "Summary", Category: "content", Helper: "h('Summary', {title, big, sub})",
			Summary: "Responsive text summary with a bounded number of lines on cards.",
		},
		{
			Type: "Row", Category: "layout", Helper: "h('Row', ...)",
			Summary: "Horizontal flex container with optional wrapping for responsive narrow layouts.",
			Props: []PropSchema{
				{Name: "gap", Type: "number", Description: "Spacing between children in DIP."},
				{Name: "padding", Type: "number | number[]", Description: "Padding in DIP."},
				{Name: "alignItems", Type: "string", Enum: []string{"start", "center", "end", "stretch"}, Description: "Cross-axis alignment."},
				{Name: "justify", Type: "string", Enum: []string{"start", "center", "end", "spaceBetween"}, Description: "Main-axis alignment."},
				{Name: "wrap", Type: "boolean", Default: false, Description: "Allow children to wrap to new lines on narrow viewports."},
				{Name: "fillWidth", Type: "boolean", Description: "Fill available width."},
			},
		},
		{
			Type: "Box", Category: "layout", Helper: "h('Box', ...) / $ui.colorTile",
			Summary: "Generic positioned/styled container box supporting clipped rounded corners, absolute overlays, and static rotation.",
			Props: []PropSchema{
				{Name: "width", Type: "number", Description: "Fixed width in DIP."},
				{Name: "height", Type: "number", Description: "Fixed height in DIP."},
				{Name: "background", Type: "string", Description: "Semantic color token (surfaceCard, pastelPink, pastelMint, etc.) or CSS color."},
				{Name: "gradient", Type: "object", Description: "Linear gradient fill { from, to, angle?, stops?, oklab? }."},
				{Name: "radius", Type: "number | number[]", Description: "Corner radius in DIP (scalar or 4-corner array)."},
				{Name: "clip", Type: "boolean", Description: "Clip overflowing children (e.g. bottom-right watermark icons) to the rounded rect."},
				{Name: "absolute", Type: "boolean", Description: "Position relative to nearest parent box using top/right/bottom/left."},
				{Name: "opacity", Type: "number", Description: "Element opacity (0..1)."},
				{Name: "rotate", Type: "number", Description: "Static clockwise rotation in degrees."},
				{Name: "scale", Type: "number", Description: "Static uniform scale multiplier."},
			},
		},
		{
			Type: "Scroll", Category: "layout", Helper: "h('Scroll', ...)",
			Summary: "Scrollable container that preserves scroll offset by key and supports edge bounce, end-reached detection, and sticky header thresholds.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Stable scroll state key."},
				{Name: "fillWidth", Type: "boolean", Description: "Fill available width."},
				{Name: "fillHeight", Type: "boolean", Description: "Fill available height."},
				{Name: "bounce", Type: "boolean", Default: false, Description: "Enable restrained rubber-band overscroll feedback (respects ReduceMotion)."},
				{Name: "reachEndThreshold", Type: "number", Default: 120, Description: "Distance in DIP from bottom at which onReachEnd fires."},
				{Name: "stickyThreshold", Type: "number", Default: 0, Description: "Scroll Y threshold in DIP for onStickyChange boolean flip notifications."},
			},
			Events: []EventSchema{
				{Name: "onReachEnd", ArgType: "none", Description: "Invoked once when scrolling within reachEndThreshold of the bottom (alias: onEndReached)."},
				{Name: "onStickyChange", ArgType: "boolean", Description: "Invoked when scroll Y crosses stickyThreshold."},
			},
		},
		{
			Type: "Divider", Category: "layout", Helper: "$ui.divider",
			Summary: "1px horizontal hairline divider using semantic border token.",
			Props: []PropSchema{
				{Name: "color", Type: "string", Default: "border", Description: "Optional border color token."},
			},
		},
		{
			Type: "Spacer", Category: "layout", Helper: "$ui.spacer",
			Summary: "Flexible empty spacer pushing sibling items apart.",
		},
		{
			Type: "List", Category: "layout", Helper: "$ui.list",
			Summary: "Structured declarative item list supporting standard rows, bordered icon rows, pastel/vivid color cards with clipped watermarks, forum feed rows, tabular rows, and built-in async loading/refreshing/error/load-more states.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "items", Type: "array", Required: true, Description: "Array of { id?, title, subtitle?, description?, icon?, iconColor?, iconBg?, iconPlain?, thumb?/thumbnail?/image?/src?, dot?, trailing?/value?, unit?, trailingColor?/valueColor?, meta?, badge?, badgeTone?, footer?, tags?, preset?, background?, borderColor?, watermarkIcon?, watermarkSvg?, watermarkRotate?, watermarkOpacity?, author?, avatar?, timestamp?, pinned?, unread?, stats?, cells?, chevron?, active?, disabled? }."},
				{Name: "variant", Type: "string", Default: "default", Enum: []string{"default", "icon", "colorCard", "feed", "table"}, Description: "List presentation style: standard rows ('default'), bordered icon rows ('icon'), pastel/vivid rounded color cards ('colorCard'), forum post feed rows ('feed'), or structured table rows ('table')."},
				{Name: "columns", Type: "array", Description: "Column definitions for variant='table': strings or { key, label?, width?, align?: 'start'|'center'|'end' }. Auto-derived from item fields when omitted."},
				{Name: "gap", Type: "number | string", Default: "sm", Enum: []string{"none", "xs", "sm", "md", "lg"}, Description: "Card spacing in DIP or semantic tier for variant='colorCard'."},
				{Name: "density", Type: "string", Default: "standard", Enum: []string{"compact", "standard", "comfortable"}, Description: "Row height, padding, and thumbnail scale preset."},
				{Name: "dividers", Type: "boolean", Default: true, Description: "Render 1px hairline dividers between rows."},
				{Name: "bordered", Type: "boolean", Default: false, Description: "Wrap the list inside a surfaceCard rounded container with 1px border."},
				{Name: "selected", Type: "string", Description: "Selected item id highlighted with accentSurface or accent border."},
				{Name: "chevron", Type: "boolean", Default: false, Description: "Show trailing disclosure chevron on interactive rows (defaults to true for interactive variant='icon')."},
				{Name: "thumbSize", Type: "number", Description: "Optional thumbnail edge size in DIP (20..120; defaults to 32/40/48 by density)."},
				{Name: "thumbAspect", Type: "string | number", Default: "1:1", Description: "Thumbnail aspect ratio (e.g. '1:1', '2:3', '4:3', or numeric ratio)."},
				{Name: "loading", Type: "boolean", Default: false, Description: "When true and items is empty, renders a variant-matched Skeleton; when items exist, shows a top refreshing strip."},
				{Name: "refreshing", Type: "boolean", Default: false, Description: "Show a subtle top refreshing strip while preserving existing items."},
				{Name: "error", Type: "string", Description: "Error message; renders full error state when empty or a stale-while-error retry banner above items."},
				{Name: "retryLabel", Type: "string", Default: "重试 / Retry", Description: "Retry CTA button label when error is set."},
				{Name: "skeletonVariant", Type: "string", Description: "Override Skeleton variant during initial loading (defaults to variant-matched preset)."},
				{Name: "skeletonCount", Type: "number", Default: 5, Description: "Number of placeholder skeleton items during initial loading (1..12)."},
				{Name: "hasMore", Type: "boolean", Default: false, Description: "Show a load-more footer button when onLoadMore is provided."},
				{Name: "loadingMore", Type: "boolean", Default: false, Description: "Show incremental skeleton rows in the footer while fetching the next page."},
				{Name: "loadMoreLabel", Type: "string", Default: "加载更多 / Load more", Description: "Footer load-more button label."},
				{Name: "endText", Type: "string", Description: "Subtle centered footer text shown when hasMore is false."},
				{Name: "emptyTitle", Type: "string", Description: "Title shown in built-in EmptyState when items is empty."},
				{Name: "emptyDescription", Type: "string", Description: "Muted description shown when items is empty."},
				{Name: "emptyIcon", Type: "string", Description: "Optional Lucide icon shown when items is empty."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies when loading item thumbnails."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with the clicked item's id string (alias: onChange)."},
				{Name: "onLoadMore", ArgType: "none", Description: "Invoked when user clicks the load-more footer button."},
				{Name: "onRetry", ArgType: "none", Description: "Invoked when user clicks the retry CTA in error state (alias: onRefresh)."},
			},
			Notes: "Automatically prevents horizontal overflow on narrow screens by truncating title/subtitle with ellipsis and preserving trailing values.",
		},
		{
			Type: "CollectionView", Category: "layout", Helper: "$ui.collectionView",
			Summary: "Multi-mode collection layout supporting grid, list, pastel color cards, icon rows, table, and forum feed views with built-in segmented view switcher, async loading/error/pagination states, infinite scroll, and scroll/selection preservation.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Stable key used to persist platform-managed view mode, selection, and scroll position."},
				{Name: "title", Type: "string", Description: "Optional toolbar heading on the left of the view switcher."},
				{Name: "subtitle", Type: "string", Description: "Optional muted subtitle next to or below title."},
				{Name: "showCount", Type: "boolean", Default: true, Description: "Show item count pill when items is provided."},
				{Name: "view", Type: "string", Enum: []string{"grid", "list", "cards", "icons", "table", "feed"}, Description: "Controlled active view mode (alias: mode). Omit to let the platform manage view state automatically."},
				{Name: "defaultView", Type: "string", Default: "grid", Enum: []string{"grid", "list", "cards", "icons", "table", "feed"}, Description: "Initial view mode when platform-managed (view omitted)."},
				{Name: "views", Type: "array", Default: []string{"grid", "list"}, Description: "Allowed views as strings ('grid', 'list', 'cards', 'icons', 'table', 'feed') or { value, label?, icon?, disabled? }."},
				{Name: "items", Type: "array", Description: "Shared dataset rendered across active view modes (optional if 2 custom child views [gridNode, listNode] are passed)."},
				{Name: "selected", Type: "string", Description: "Controlled selected item id preserved across view switches."},
				{Name: "defaultSelected", Type: "string", Description: "Initial selected item id for platform-managed selection."},
				{Name: "grid", Type: "object", Description: "Grid view config: { columns?, minColumnWidth?, aspectRatio?, gap?, radius?, fit?, lightbox?, showCaption?, card? }."},
				{Name: "list", Type: "object", Description: "List view config: { density?, dividers?, bordered?, thumbSize?, thumbAspect?, chevron? }."},
				{Name: "cards", Type: "object", Description: "Color-cards view config: { columns?, minColumnWidth?, gap?, radius?, density? } (set columns=1 for single-column sidebar cards)."},
				{Name: "icons", Type: "object", Description: "Icon-list view config: { density?, dividers?, bordered?, chevron? }."},
				{Name: "table", Type: "object", Description: "Table view config: { columns?, density?, dividers? }."},
				{Name: "feed", Type: "object", Description: "Forum-feed view config: { density?, dividers?, bordered?, thumbSize? }."},
				{Name: "columns", Type: "array", Description: "Top-level table column definitions shared when view='table'."},
				{Name: "height", Type: "number", Description: "Optional fixed height enabling an internal persistent scroll container."},
				{Name: "maxHeight", Type: "number", Description: "Optional max height enabling an internal persistent scroll container."},
				{Name: "fillHeight", Type: "boolean", Description: "Fill available vertical space with an internal persistent scroll container."},
				{Name: "scrollable", Type: "boolean", Description: "Explicitly wrap view content in a persistent ScrollView that preserves offset across view toggles."},
				{Name: "loading", Type: "boolean", Default: false, Description: "When true and items is empty, renders a view-matched Skeleton; when items exist, shows a top refreshing strip."},
				{Name: "refreshing", Type: "boolean", Default: false, Description: "Show a subtle top refreshing strip while preserving existing items."},
				{Name: "error", Type: "string", Description: "Error message; renders full error state when empty or a stale-while-error retry banner above items."},
				{Name: "retryLabel", Type: "string", Default: "重试 / Retry", Description: "Retry button label when error is set."},
				{Name: "skeletonVariant", Type: "string", Description: "Override Skeleton preset during initial loading."},
				{Name: "skeletonCount", Type: "number", Default: 6, Description: "Number of skeleton items during initial loading (1..12)."},
				{Name: "hasMore", Type: "boolean", Default: false, Description: "Show a load-more footer button (or trigger infinite scroll) when onLoadMore is provided."},
				{Name: "loadingMore", Type: "boolean", Default: false, Description: "Show incremental skeleton rows in the footer while fetching the next page."},
				{Name: "loadMoreLabel", Type: "string", Default: "加载更多 / Load more", Description: "Footer load-more button label."},
				{Name: "endText", Type: "string", Description: "Subtle centered footer text shown when hasMore is false."},
				{Name: "infinite", Type: "boolean", Default: false, Description: "Automatically invoke onLoadMore when scrolling within reachEndThreshold of the bottom (requires scrollable/height/fillHeight and hasMore)."},
				{Name: "reachEndThreshold", Type: "number", Default: 120, Description: "Distance in DIP from bottom at which onReachEnd / infinite loading fires (0..600; alias: endReachedThreshold)."},
				{Name: "emptyTitle", Type: "string", Description: "Empty state title when items is empty."},
				{Name: "emptyDescription", Type: "string", Description: "Empty state description when items is empty."},
				{Name: "emptyIcon", Type: "string", Description: "Empty state icon when items is empty."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies when loading item images."},
			},
			Events: []EventSchema{
				{Name: "onViewChange", ArgType: "string", Description: "Invoked with 'grid', 'list', 'cards', 'icons', 'table', or 'feed' when user switches view mode (alias: onModeChange)."},
				{Name: "onSelect", ArgType: "string", Description: "Invoked with clicked item id in any view (alias: onChange)."},
				{Name: "onLoadMore", ArgType: "none", Description: "Invoked when user clicks Load More or reaches the bottom in infinite mode."},
				{Name: "onReachEnd", ArgType: "none", Description: "Invoked when internal scroll viewport reaches within reachEndThreshold of the bottom (alias: onEndReached)."},
				{Name: "onRetry", ArgType: "none", Description: "Invoked when user clicks the retry CTA in error state (alias: onRefresh)."},
			},
			Notes: "Two usage modes: (1) Data-driven via items + views ('grid'|'list'|'cards'|'icons'|'table'|'feed') and per-mode config objects; (2) Custom dual-layout via 2 children [gridNode, listNode] (or $ui.collectionView({ gridView, listView })). Omit view for zero-boilerplate platform-managed switching, or pass view + onViewChange for controlled persistence.",
		},
		{
			Type: "CardGrid", Category: "layout", Helper: "$ui.cardGrid",
			Summary: "Responsive multi-column card grid supporting standard, subtle, outlined, and pastel/vivid watermarked colorCard presets with built-in async loading/refreshing/error/load-more states.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "items", Type: "array", Description: "Array of { id?, title, subtitle?, value?, unit?, delta?, deltaTone?, badge?, badgeTone?, icon?, iconColor?, image?/thumb?, aspectRatio?, description?, footer?, tags?, preset?, background?, borderColor?, watermarkIcon?, watermarkSvg?, watermarkRotate?, watermarkOpacity?, tone?, disabled? }. Omit to lay out custom child nodes in responsive columns."},
				{Name: "columns", Type: "number", Description: "Target column count (1..6); automatically clamped down on narrow viewports to prevent overflow."},
				{Name: "minColumnWidth", Type: "number", Default: 200, Description: "Minimum card width in DIP (100..600) used for responsive breakpoint calculation."},
				{Name: "gap", Type: "number | string", Default: "md", Enum: []string{"none", "xs", "sm", "md", "lg"}, Description: "Spacing between cards in DIP or semantic tier."},
				{Name: "variant", Type: "string", Default: "card", Enum: []string{"card", "subtle", "outlined", "colorCard", "pastel"}, Description: "Card surface treatment; 'colorCard'/'pastel' renders Light/Dark adaptive pastel or vivid-gradient tiles with clipped watermark icons."},
				{Name: "radius", Type: "number", Default: 12, Description: "Card corner radius in DIP."},
				{Name: "selected", Type: "string", Description: "Selected card id highlighted with accent border/surface."},
				{Name: "loading", Type: "boolean", Default: false, Description: "When true and items is empty, renders a card/colorCard Skeleton; when items exist, shows a top refreshing strip."},
				{Name: "refreshing", Type: "boolean", Default: false, Description: "Show a subtle top refreshing strip while preserving existing cards."},
				{Name: "error", Type: "string", Description: "Error message; renders full error state when empty or a stale-while-error retry banner above cards."},
				{Name: "retryLabel", Type: "string", Default: "重试 / Retry", Description: "Retry button label when error is set."},
				{Name: "skeletonVariant", Type: "string", Description: "Override Skeleton preset during initial loading."},
				{Name: "skeletonCount", Type: "number", Default: 6, Description: "Number of skeleton cards during initial loading (1..12)."},
				{Name: "hasMore", Type: "boolean", Default: false, Description: "Show a load-more footer button when onLoadMore is provided."},
				{Name: "loadingMore", Type: "boolean", Default: false, Description: "Show incremental skeleton rows in the footer while fetching the next page."},
				{Name: "loadMoreLabel", Type: "string", Default: "加载更多 / Load more", Description: "Footer load-more button label."},
				{Name: "endText", Type: "string", Description: "Subtle centered footer text shown when hasMore is false."},
				{Name: "emptyTitle", Type: "string", Description: "Empty state title when items is empty and no children exist."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies for card cover images."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with clicked card item id (alias: onChange)."},
				{Name: "onLoadMore", ArgType: "none", Description: "Invoked when user clicks the load-more footer button."},
				{Name: "onRetry", ArgType: "none", Description: "Invoked when user clicks the retry CTA in error state (alias: onRefresh)."},
			},
		},
		{
			Type: "CategoryRail", Category: "layout", Helper: "$ui.categoryRail",
			Summary: "Two-way linked left category navigation rail + right sectioned content canvas with click-to-scroll positioning, right-scroll scroll-spy active highlighting, collapsible category groups, and narrow-screen collapse to a top horizontal strip.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Stable key used to persist platform-managed active category, collapsed groups, and rail/content scroll positions."},
				{Name: "categories", Type: "array", Required: true, Description: "Array of strings or { id, label, badge?, badgeTone?, subtitle?, icon?, group?, disabled? }. Consecutive/shared group names render under collapsible group headers."},
				{Name: "sections", Type: "array", Required: true, Description: "Array of { id, title, subtitle?, badge?, badgeTone?, content? } paired with categories by id. Section content can be passed inline via content (VDOM node or node array) or as ordered children."},
				{Name: "activeCategory", Type: "string", Description: "Controlled active category id (aliases: selected, value). Omit to let the platform manage active category and scroll-spy automatically."},
				{Name: "defaultCategory", Type: "string", Description: "Initial active category id when platform-managed (alias: defaultSelected)."},
				{Name: "layout", Type: "string", Default: "full", Enum: []string{"full", "split", "centered"}, Description: "Detail layout mode when CategoryRail is the detail root (defaults to full-viewport height)."},
				{Name: "railWidth", Type: "number", Default: 136, Description: "Left category rail width in DIP (88..280)."},
				{Name: "collapseWidth", Type: "number", Default: 640, Description: "Viewport width threshold below which the left rail collapses to a top horizontal scrollable strip (360..1200)."},
				{Name: "accentColor", Type: "string", Default: "accent", Description: "Semantic color token for active category indicator and label highlight (e.g. 'accent', 'warning')."},
				{Name: "scrollSpy", Type: "boolean", Default: true, Description: "Automatically update active category highlight as the user scrolls the right content area."},
				{Name: "defaultCollapsedGroups", Type: "array", Description: "Optional list of group names initially collapsed in the left rail."},
				{Name: "sectionGap", Type: "number | string", Default: 20, Description: "Vertical spacing between sections in DIP or semantic tier (none|xs|sm|md|lg)."},
				{Name: "preferredWidth", Type: "number", Description: "Preferred detail window width (320..1440)."},
				{Name: "preferredHeight", Type: "number", Description: "Preferred detail window height (240..1080)."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with the active category id when clicked or updated via controlled scroll-spy (alias: onChange)."},
			},
			Notes: "Supports both platform-managed state (omit activeCategory for zero-boilerplate click-to-scroll + scroll-spy) and component-controlled state (pass activeCategory + onSelect). Narrow viewports (< collapseWidth) automatically switch the vertical rail into a top horizontal pill bar.",
		},
		{
			Type: "CardRail", Category: "layout", Helper: "$ui.cardRail / $ui.hScroll",
			Summary: "Horizontal scrollable card rail that automatically sizes cards to peek the next card at the right edge, supporting leaderboard rank cards, photo cards, overlay-metric photo cards, or custom child nodes.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action & horizontal scroll-state key."},
				{Name: "variant", Type: "string", Default: "image", Enum: []string{"image", "rank", "overlay"}, Description: "Card presentation style: 'image' (cover + title + subtitle + footer), 'rank' (rank badge 01/02/03 + thumbnail + title + subtitle + meta), or 'overlay' (big metric/percent + small label overlaid on image + title + tags)."},
				{Name: "items", Type: "array", Description: "Array of { id?, title, subtitle?, footer?, meta?, src?/thumb?/image?, rank?, badge?, badgeTone?, trailing?/value?, overlayTitle?/percent?, overlaySubtitle?, tags?: string[], aspectRatio?, tone?, active?, disabled? }. Omit to scroll custom child nodes horizontally."},
				{Name: "cardWidth", Type: "number", Description: "Optional explicit card width in DIP (100..520). Omit for responsive auto-width that keeps the next card peeking."},
				{Name: "peek", Type: "number", Default: 28, Description: "Visible peek width of the next offscreen card in DIP (0..120) hinting horizontal scrollability."},
				{Name: "gap", Type: "number | string", Default: "md", Enum: []string{"none", "xs", "sm", "md", "lg"}, Description: "Horizontal spacing between cards in DIP or semantic tier."},
				{Name: "aspectRatio", Type: "string | number", Default: "4:3", Description: "Cover image aspect ratio for image/overlay cards (e.g. '4:3', '16:10', '1:1', '3:4')."},
				{Name: "rows", Type: "number", Default: 1, Description: "For variant='rank', number of ranked rows stacked inside each horizontal column card (1..5; e.g. rows=3 for compact leaderboard cards)."},
				{Name: "radius", Type: "number", Default: 12, Description: "Card corner radius in DIP (0..32)."},
				{Name: "selected", Type: "string", Description: "Selected card id highlighted with accent border/surface."},
				{Name: "emptyTitle", Type: "string", Description: "Empty state title when items is empty and no children exist."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies when loading card images."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with clicked card item id (alias: onChange)."},
			},
		},

		// --- Content ---
		{
			Type: "Markdown", Category: "content", Helper: "$ui.markdown",
			Summary: "Native Markdown renderer supporting headings, lists, blockquotes, tables, code blocks, links, and authenticated inline images.",
			Props: []PropSchema{
				{Name: "text", Type: "string", Required: true, Description: "Markdown source string."},
				{Name: "fontSize", Type: "number", Default: 14, Description: "Base body font size (11..24 DIP)."},
				{Name: "wrapCode", Type: "boolean", Default: false, Description: "Soft-wrap long lines inside code blocks."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies when loading inline images."},
			},
		},
		{
			Type: "RichText", Category: "content", Helper: "$ui.richText",
			Summary: "Inline styled text paragraph with mixed bold, italic, code, color, and clickable link spans.",
			Props: []PropSchema{
				{Name: "text", Type: "string", Description: "Plain text fallback when spans are omitted."},
				{Name: "spans", Type: "array", Description: "Array of strings or { text, bold?, italic?, code?, strike?, underline?, color?, fontSize?, fontWeight?, url? }."},
				{Name: "fontSize", Type: "number", Default: 14, Description: "Base font size (10..48 DIP)."},
				{Name: "lineHeight", Type: "number", Default: 1.55, Description: "Line height multiplier."},
				{Name: "textColor", Type: "string", Default: "text", Description: "Base text color token."},
			},
		},
		{
			Type: "Text", Category: "content", Helper: "h('Text', ...)",
			Summary: "Single or multi-line text node with semantic typography tokens.",
			Props: []PropSchema{
				{Name: "fontSize", Type: "number", Default: 13, Description: "Font size in DIP (keep >= 10 for readability)."},
				{Name: "fontWeight", Type: "number", Description: "Numeric weight (300..700)."},
				{Name: "textColor", Type: "string", Default: "text", Description: "Semantic color token (text, textMuted, textFaint, accent, ...)."},
				{Name: "fontFeatures", Type: "string", Description: "OpenType feature tag such as 'tnum' for tabular numerals."},
				{Name: "singleLine", Type: "boolean", Default: false, Description: "Truncate with ellipsis on one line."},
				{Name: "wrap", Type: "boolean", Default: true, Description: "Allow line wrapping."},
			},
		},
		{
			Type: "Icon", Category: "content", Helper: "h('Icon', ...)",
			Summary: "Lucide, Kubai animated, or inline SVG icon.",
			Props: []PropSchema{
				{Name: "name", Type: "string", Description: "Lucide icon name or kubai:<name>."},
				{Name: "svg", Type: "string", Description: "Inline SVG markup."},
				{Name: "fontSize", Type: "number", Default: 16, Description: "Icon size in DIP."},
				{Name: "textColor", Type: "string", Default: "text", Description: "Semantic tint color."},
			},
		},
		{
			Type: "Badge", Category: "content", Helper: "$ui.badge",
			Summary: "Semantic pill status badge with optional animated dot.",
			Props: []PropSchema{
				{Name: "tone", Type: "string", Default: "accent", Enum: []string{"accent", "success", "warning", "danger", "purple", "cyan", "neutral"}, Description: "Semantic tone selecting matched foreground + soft background."},
				{Name: "dot", Type: "boolean", Default: false, Description: "Show leading status dot."},
				{Name: "fontSize", Type: "number", Default: 11, Description: "Text size in DIP."},
			},
		},
		{
			Type: "StatusDot", Category: "content", Helper: "$ui.dot / $ui.dotAnim",
			Summary: "Static or animated status indicator dot.",
			Props: []PropSchema{
				{Name: "color", Type: "string", Default: "success", Description: "Semantic color token."},
				{Name: "size", Type: "number", Default: 7, Description: "Dot diameter in DIP (4..16)."},
				{Name: "animation", Type: "string", Enum: []string{"none", "pulse", "ripple", "dots", "wave", "orbit", "blink", "matrix", "scanner", "twinkle", "bars"}, Description: "Dot animation style."},
			},
		},
		{
			Type: "ListRow", Category: "content", Helper: "$ui.navRow",
			Summary: "Standard clickable row with icon, title, subtitle, value, badge, shortcut, and optional chevron.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "title", Type: "string", Required: true, Description: "Primary label."},
				{Name: "subtitle", Type: "string", Description: "Secondary muted line."},
				{Name: "icon", Type: "string", Description: "Leading Lucide or Kubai icon."},
				{Name: "iconPlain", Type: "boolean", Default: false, Description: "Render icon without tinted pill background."},
				{Name: "value", Type: "string", Description: "Trailing tabular value text."},
				{Name: "badge", Type: "string", Description: "Trailing badge label."},
				{Name: "active", Type: "boolean", Default: false, Description: "Highlight row with accentSurface."},
				{Name: "chevron", Type: "boolean", Default: false, Description: "Show trailing disclosure chevron."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable clicks and dim row."},
			},
			Events: []EventSchema{
				{Name: "onClick", ArgType: "none", Description: "Invoked when row is clicked."},
			},
		},
		{
			Type: "KeyValue", Category: "content", Helper: "$ui.keyValue / $ui.infoRow",
			Summary: "Structured key-value information rows or responsive key-value grid with tabular numerals, dividers, and narrow-screen wrapping.",
			Props: []PropSchema{
				{Name: "items", Type: "array", Description: "Array of { label, value, secondary?, description?, icon?, iconColor?, badge?, badgeTone?, valueColor?, mono? }. Omit to render a single row via top-level label/value."},
				{Name: "label", Type: "string", Description: "Single-row shorthand label."},
				{Name: "value", Type: "string", Description: "Single-row shorthand value."},
				{Name: "secondary", Type: "string", Description: "Single-row muted secondary text beside value."},
				{Name: "description", Type: "string", Description: "Single-row muted helper line under label."},
				{Name: "icon", Type: "string", Description: "Single-row leading icon."},
				{Name: "badge", Type: "string", Description: "Single-row trailing badge."},
				{Name: "badgeTone", Type: "string", Enum: []string{"accent", "success", "warning", "danger", "purple", "cyan", "neutral"}, Description: "Badge tone."},
				{Name: "valueColor", Type: "string", Description: "Semantic color token for value text."},
				{Name: "mono", Type: "boolean", Default: false, Description: "Render value in monospace font."},
				{Name: "layout", Type: "string", Default: "row", Enum: []string{"row", "stacked", "grid"}, Description: "Presentation mode: aligned rows, stacked label-over-value, or responsive grid."},
				{Name: "density", Type: "string", Default: "standard", Enum: []string{"compact", "standard", "comfortable"}, Description: "Vertical padding tier."},
				{Name: "dividers", Type: "boolean", Default: true, Description: "Show 1px hairline dividers between rows."},
				{Name: "bordered", Type: "boolean", Default: false, Description: "Wrap group in surfaceCard container with 1px border."},
				{Name: "columns", Type: "number", Description: "Column count (1..4) when layout='grid'."},
				{Name: "minColumnWidth", Type: "number", Default: 180, Description: "Minimum column width in DIP when layout='grid'."},
				{Name: "labelWidth", Type: "number", Description: "Optional fixed label width in DIP for aligned columns."},
			},
		},
		{
			Type: "EmptyState", Category: "content", Helper: "$ui.emptyState",
			Summary: "Unified empty state container with icon badge, title, muted description, and optional primary/soft CTA button.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for the CTA button."},
				{Name: "icon", Type: "string", Description: "Lucide icon name shown in subtle rounded badge."},
				{Name: "title", Type: "string", Required: true, Description: "Primary empty-state heading."},
				{Name: "description", Type: "string", Description: "Secondary muted explanation (alias: subtitle)."},
				{Name: "actionLabel", Type: "string", Description: "Optional CTA button text."},
				{Name: "actionVariant", Type: "string", Default: "primary", Enum: []string{"default", "primary", "soft", "ghost"}, Description: "CTA button style variant."},
				{Name: "compact", Type: "boolean", Default: false, Description: "Use tighter vertical padding for inline sections."},
				{Name: "bordered", Type: "boolean", Default: false, Description: "Render inside a bordered surfaceSubtle card."},
			},
			Events: []EventSchema{
				{Name: "onAction", ArgType: "none", Description: "Invoked when the CTA button is clicked (alias: onClick)."},
			},
		},
		{
			Type: "Skeleton", Category: "content", Helper: "$ui.skeleton",
			Summary: "Declarative loading skeleton placeholder supporting 18 layout-matched presets across text lines, lists, cards, pastel colorCards, feeds, posts, threads, articles, comments/replies, split panes, tables, card rails, heroes, and galleries.",
			Props: []PropSchema{
				{Name: "variant", Type: "string", Default: "lines", Enum: []string{"lines", "card", "list", "grid", "hero", "article", "reply", "comment", "feedRow", "post", "feedCard", "thread", "detail", "split", "table", "colorCard", "cardRail", "gallery"}, Description: "Skeleton silhouette matching target layout."},
				{Name: "count", Type: "number", Default: 3, Description: "Number of placeholder items/rows (1..12; alias: rows)."},
				{Name: "columns", Type: "number", Default: 3, Description: "Grid/card column count (1..6), responsive on narrow viewports."},
				{Name: "aspectRatio", Type: "string | number", Default: "4:3", Description: "Tile aspect ratio for variant='grid' or 'gallery'."},
				{Name: "gap", Type: "number | string", Default: "sm", Enum: []string{"none", "xs", "sm", "md", "lg"}, Description: "Spacing between skeleton items."},
				{Name: "radius", Type: "number", Default: 10, Description: "Corner radius in DIP."},
				{Name: "sidebarWidth", Type: "number", Default: 300, Description: "Split skeleton initial sidebar width, matching Split (180..520 DIP)."},
				{Name: "collapseWidth", Type: "number", Default: 680, Description: "Split skeleton single-pane breakpoint, matching Split (360..1200 DIP)."},
				{Name: "animate", Type: "boolean", Default: true, Description: "Subtle pulse animation (respects OS Reduce Motion)."},
			},
		},
		{
			Type: "Avatar", Category: "content", Helper: "$ui.avatar",
			Summary: "Circular or rounded user avatar with native cached image loading, initials fallback, and optional status indicator dot.",
			Props: []PropSchema{
				{Name: "src", Type: "string", Description: "Avatar image URL or data URL."},
				{Name: "name", Type: "string", Description: "Display name used for initials fallback and accessibility."},
				{Name: "size", Type: "number", Default: 28, Description: "Avatar width and height in DIP (18..72)."},
				{Name: "shape", Type: "string", Default: "circle", Enum: []string{"circle", "rounded"}, Description: "Corner geometry."},
				{Name: "status", Type: "string", Enum: []string{"online", "offline", "warning", "danger", "none"}, Description: "Optional bottom-right status dot."},
				{Name: "icon", Type: "string", Description: "Fallback icon name when both src and name are empty."},
				{Name: "tooltip", Type: "string", Description: "Hover tooltip."},
			},
			Events: []EventSchema{
				{Name: "onClick", ArgType: "none", Description: "Optional click handler."},
			},
		},
		{
			Type: "Popover", Category: "interactive", Helper: "$ui.popover",
			Summary: "Anchored floating overlay panel backed by native PopoverBase with click-outside and Escape dismissal.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Stable key to persist open state across re-renders."},
				{Name: "placement", Type: "string", Default: "bottom-end", Enum: []string{"bottom-start", "bottom-end", "bottom", "top-start", "top-end", "top", "left", "right"}, Description: "Preferred overlay placement relative to trigger."},
				{Name: "open", Type: "boolean", Description: "Optional controlled open state."},
				{Name: "width", Type: "number", Description: "Preferred popover width in DIP."},
				{Name: "maxWidth", Type: "number", Default: 320, Description: "Maximum popover width in DIP."},
			},
			Events: []EventSchema{
				{Name: "onOpenChange", ArgType: "boolean", Description: "Invoked when popover opens or closes."},
			},
		},
		{
			Type: "Menu", Category: "interactive", Helper: "$ui.menu",
			Summary: "Structured action menu with optional headers, icons, badges, separators, and destructive tones.",
			Props: []PropSchema{
				{Name: "items", Type: "array", Required: true, Description: "Array of { id?, type?: 'item'|'header'|'separator', label?, title?, subtitle?, icon?, badge?, badgeTone?, tone?, disabled? }."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with selected item id."},
			},
		},
		{
			Type: "Pagination", Category: "interactive", Helper: "$ui.pagination / $ui.paginator",
			Summary: "Unified pagination control supporting classic page numbers, load-more button, and infinite-scroll status footer with optional mode switching.",
			Props: []PropSchema{
				{Name: "mode", Type: "string", Default: "pagination", Enum: []string{"pagination", "pages", "loadMore", "infinite"}, Description: "Pagination interaction mode."},
				{Name: "page", Type: "number", Default: 1, Description: "Current 1-indexed page number."},
				{Name: "totalPages", Type: "number", Description: "Known total pages (optional when streaming)."},
				{Name: "hasMore", Type: "boolean", Default: false, Description: "Whether additional pages are available."},
				{Name: "loadedCount", Type: "number", Description: "Total items loaded so far (shown in loadMore/infinite modes)."},
				{Name: "loading", Type: "boolean", Default: false, Description: "Show loading indicator."},
				{Name: "error", Type: "string", Description: "Optional error message with retry trigger."},
				{Name: "compact", Type: "boolean", Default: false, Description: "Compact padding for narrow sidebars."},
			},
			Events: []EventSchema{
				{Name: "onPageChange", ArgType: "number", Description: "Invoked with target page number."},
				{Name: "onLoadMore", ArgType: "none", Description: "Invoked when user requests the next batch."},
				{Name: "onModeChange", ArgType: "string", Description: "Invoked when user switches pagination mode inline."},
			},
		},

		// --- Media ---
		{
			Type: "Image", Category: "media", Helper: "h('Image', ...)",
			Summary: "Async cached image supporting data URLs, remote URLs, and component-authenticated media.",
			Props: []PropSchema{
				{Name: "src", Type: "string", Required: true, Description: "http(s) URL or data:image/... URL."},
				{Name: "fit", Type: "string", Default: "contain", Enum: []string{"contain", "cover", "fill"}, Description: "Aspect scaling mode."},
				{Name: "width", Type: "number", Description: "Width in DIP."},
				{Name: "height", Type: "number", Description: "Height in DIP."},
				{Name: "radius", Type: "number", Description: "Corner radius in DIP."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies."},
			},
		},
		{
			Type: "Gallery", Category: "media", Helper: "$ui.gallery",
			Summary: "Responsive multi-image grid, carousel, or horizontal strip with item-count-balanced breakpoints (1/2/3/4/9-photo grids), natural aspect-ratio preservation, +N overflow truncation, long/wide badges, loading/error placeholders, and keyboard/mouse zoomable fullscreen lightbox with thumbnail strip.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Optional stable key to persist active index and lightbox open state across component re-renders."},
				{Name: "items", Type: "array", Required: true, Description: "Array of image URLs or { src?/url?, thumb?, title?, caption?, alt?, width?, height?, aspectRatio? }."},
				{Name: "layout", Type: "string", Default: "grid", Enum: []string{"grid", "carousel", "strip"}, Description: "Presentation mode."},
				{Name: "selected", Type: "number", Default: 0, Description: "Initial or controlled active index."},
				{Name: "height", Type: "number", Default: 300, Description: "Stage height (carousel) or item height (strip)."},
				{Name: "columns", Type: "number", Description: "Target grid column count (1..6); automatically clamped down on narrow screens. Omit for automatic breakpoint columns with balanced 1/2/3/4/9-photo layouts."},
				{Name: "minColumnWidth", Type: "number", Default: 160, Description: "Minimum column width in DIP (60..600) driving responsive breakpoint columns in grid layout."},
				{Name: "maxItems", Type: "number", Default: 0, Description: "Optional max visible tiles in grid layout (1..100, 0 = unlimited). Excess photos show a +N overlay on the last visible tile while remaining browsable in the lightbox."},
				{Name: "aspectRatio", Type: "string | number", Default: "4:3", Description: "Tile aspect ratio ('1:1', '4:3', '3:2', '16:9', '3:4', '2:3', 'auto', or numeric ratio 0.2..5). Single-image grids automatically preserve natural aspect ratios when omitted or 'auto'."},
				{Name: "fit", Type: "string", Default: "cover", Enum: []string{"cover", "contain", "fill"}, Description: "Image crop/scaling mode (defaults to 'cover' for grid/strip, 'contain' for carousel)."},
				{Name: "gap", Type: "number | string", Default: "sm", Enum: []string{"none", "xs", "sm", "md", "lg"}, Description: "Spacing between items in DIP or semantic tier (none=0, xs=4, sm=8, md=12, lg=16)."},
				{Name: "radius", Type: "number", Default: 10, Description: "Tile/stage corner radius in DIP."},
				{Name: "lightbox", Type: "boolean", Default: true, Description: "Open zoomable fullscreen lightbox (Esc / ← / → / Home / End / + / - / 0 + zoom bar + thumbnail strip) when an item is clicked."},
				{Name: "showCaptions", Type: "boolean", Default: true, Description: "Render title/caption overlays or footers when present on items."},
				{Name: "captionMode", Type: "string", Default: "overlay", Enum: []string{"overlay", "below", "none"}, Description: "Caption placement in grid layout: high-contrast bottom gradient overlay, cleanly below each tile, or hidden."},
				{Name: "itemWidth", Type: "number", Description: "Legacy fixed tile width override in DIP (backward compatible)."},
				{Name: "itemHeight", Type: "number", Description: "Legacy fixed tile height override in DIP (backward compatible)."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Use component credentials/cookies."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "number", Description: "Invoked with selected item index (alias: onSelect)."},
			},
		},
		{
			Type: "Video", Category: "media", Helper: "$ui.video",
			Summary: "Native video player with poster preview, transport controls, and authenticated cache download.",
			Props: []PropSchema{
				{Name: "src", Type: "string", Required: true, Description: "http(s) video URL."},
				{Name: "poster", Type: "string", Description: "Optional poster image URL."},
				{Name: "title", Type: "string", Description: "Optional title below player."},
				{Name: "caption", Type: "string", Description: "Optional muted caption below title."},
				{Name: "height", Type: "number", Default: 280, Description: "Player height in DIP (140..720)."},
				{Name: "radius", Type: "number", Default: 10, Description: "Player corner radius in DIP."},
				{Name: "controls", Type: "boolean", Default: true, Description: "Show playback transport overlay."},
				{Name: "autoplay", Type: "boolean", Default: false, Description: "Start playback automatically."},
				{Name: "muted", Type: "boolean", Default: false, Description: "Start muted."},
				{Name: "loop", Type: "boolean", Default: false, Description: "Loop playback."},
				{Name: "auth", Type: "string", Enum: []string{"none", "component"}, Description: "Download via component credentials/cookies before playback."},
			},
		},
		{
			Type: "QRCode", Category: "media", Helper: "$ui.qrCode",
			Summary: "Offline crisp vector QR code generator.",
			Props: []PropSchema{
				{Name: "value", Type: "string", Required: true, Description: "Text payload to encode."},
				{Name: "size", Type: "number", Default: 104, Description: "Square size in DIP."},
				{Name: "ec", Type: "string", Default: "L", Enum: []string{"L", "M", "Q", "H"}, Description: "Error correction level."},
			},
		},

		// --- Interactive ---
		{
			Type: "Select", Category: "interactive", Helper: "$ui.select / $ui.dropdown",
			Summary: "Keyboard-accessible dropdown selector supporting {value, label, description, disabled} options, placeholder, and strict enum validation.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "label", Type: "string", Description: "Field label displayed above the dropdown."},
				{Name: "description", Type: "string", Description: "Muted helper text below the label."},
				{Name: "placeholder", Type: "string", Description: "Muted placeholder shown when value is empty."},
				{Name: "value", Type: "string", Description: "Current selected option value (must match one of options[].value when non-empty)."},
				{Name: "options", Type: "array", Required: true, Description: optionDesc},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable the entire dropdown."},
				{Name: "fillWidth", Type: "boolean", Default: true, Description: "Expand trigger to fill parent width."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "string", Description: "Invoked with the newly chosen option's value string."},
			},
			Notes: "Supports Enter/Space/Up/Down to open, Arrow/Home/End/type-ahead to navigate, Escape to close. Disabled options cannot be selected.",
		},
		{
			Type: "RadioGroup", Category: "interactive", Helper: "$ui.radioGroup / $ui.radio",
			Summary: "Single-choice enum radio group with list or card presentation, per-option disabled state, descriptions, and Tab+Arrow keyboard navigation.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "label", Type: "string", Description: "Group label displayed above options and announced to assistive tech."},
				{Name: "description", Type: "string", Description: "Muted helper text below the label."},
				{Name: "value", Type: "string", Required: true, Description: "Current selected option value (must exist in options)."},
				{Name: "options", Type: "array", Required: true, Description: optionDesc},
				{Name: "direction", Type: "string", Default: "vertical", Enum: []string{"vertical", "horizontal"}, Description: "Layout direction; horizontal automatically wraps on narrow viewports."},
				{Name: "variant", Type: "string", Default: "list", Enum: []string{"list", "card"}, Description: "Visual style: clean radio rows ('list') or bordered selectable option cards ('card')."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable all options in the group."},
				{Name: "fillWidth", Type: "boolean", Default: true, Description: "Fill available horizontal width."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "string", Description: "Invoked with the newly chosen option's value string."},
			},
			Notes: "Single Tab stop for the group; Arrow keys, Home, and End cycle enabled choices.",
		},
		{
			Type: "Segmented", Category: "interactive", Helper: "$ui.segmented / $ui.textSegmented",
			Summary: "Compact enum switcher for 2-5 mutually exclusive choices (filled pill tray, fine-text tabs, or underlined tabs).",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "label", Type: "string", Description: "Optional field label above the segmented control."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "value", Type: "string", Required: true, Description: "Current active option value (must exist in options)."},
				{Name: "options", Type: "array", Required: true, Description: optionDesc},
				{Name: "variant", Type: "string", Default: "filled", Enum: []string{"filled", "text", "underline"}, Description: "Visual variant."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable the control."},
				{Name: "fillWidth", Type: "boolean", Default: true, Description: "Fill parent width (default false for text variant)."},
				{Name: "wrap", Type: "boolean", Default: false, Description: "Wrap segments onto multiple lines on narrow screens."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "string", Description: "Invoked with the newly chosen option's value string."},
			},
		},
		{
			Type: "Switch", Category: "interactive", Helper: "$ui.switch / $ui.toggle",
			Summary: "Keyboard-accessible boolean toggle switch; renders inline pill or full labeled settings row when label/description is set.",
			Props: []PropSchema{
				{Name: "action", Type: "string", Enum: []string{"toggle_desktop"}, Description: "Optional host control. Uses the current component's desktop pin state and accepts a boolean change."},
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "checked", Type: "boolean", Default: false, Description: "Current on/off state."},
				{Name: "label", Type: "string", Description: "Optional row label (renders a full-width setting row when provided)."},
				{Name: "description", Type: "string", Description: "Optional secondary muted description beneath label."},
				{Name: "color", Type: "string", Default: "accent", Description: "Active track semantic color token."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable toggling."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "boolean", Description: "Invoked with the next boolean state."},
			},
		},
		{
			Type: "Stepper", Category: "interactive", Helper: "$ui.stepper",
			Summary: "Compact numeric stepper with - / value+unit / + buttons, keyboard arrow support, and range clamping.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key for MCP/test targeting."},
				{Name: "label", Type: "string", Description: "Optional label (renders a clean row with stepper on the right when provided)."},
				{Name: "description", Type: "string", Description: "Optional muted helper text below label."},
				{Name: "value", Type: "number", Default: 0, Description: "Current numeric value within [min, max]."},
				{Name: "min", Type: "number", Default: 0, Description: "Lower bound."},
				{Name: "max", Type: "number", Default: 100, Description: "Upper bound."},
				{Name: "step", Type: "number", Default: 1, Description: "Increment/decrement step size (> 0)."},
				{Name: "unit", Type: "string", Description: "Optional unit suffix shown beside value (e.g. 'ml', 'min', '%')."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable both buttons and keyboard stepping."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "number", Description: "Invoked with the next clamped numeric value."},
			},
		},
		{
			Type: "Slider", Category: "interactive", Helper: "$ui.slider",
			Summary: "Continuous or stepped range slider with keyboard arrow/Home/End support and optional live value readout.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "label", Type: "string", Description: "Field label."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "value", Type: "number", Default: 0, Description: "Current numeric value."},
				{Name: "min", Type: "number", Default: 0, Description: "Minimum value."},
				{Name: "max", Type: "number", Default: 100, Description: "Maximum value."},
				{Name: "step", Type: "number", Description: "Optional snap step (> 0 enables stepped slider ticks)."},
				{Name: "unit", Type: "string", Description: "Optional unit suffix shown beside value readout."},
				{Name: "showValue", Type: "boolean", Default: false, Description: "Display formatted value badge in the label row."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable dragging and keyboard input."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "number", Description: "Invoked with the committed numeric value."},
			},
		},
		{
			Type: "NumberInput", Category: "interactive", Helper: "$ui.numberInput",
			Summary: "Direct numeric text field with built-in increment/decrement buttons and range clamping.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "label", Type: "string", Description: "Field label."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "value", Type: "number", Default: 0, Description: "Current numeric value."},
				{Name: "min", Type: "number", Default: 0, Description: "Minimum value."},
				{Name: "max", Type: "number", Default: 100, Description: "Maximum value."},
				{Name: "step", Type: "number", Default: 1, Description: "Step increment."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable editing."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "number", Description: "Invoked with committed numeric value."},
			},
		},
		{
			Type: "Checkbox", Category: "interactive", Helper: "$ui.checkbox",
			Summary: "Native checkbox control for opt-in flags.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "label", Type: "string", Description: "Checkbox label."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "checked", Type: "boolean", Default: false, Description: "Checked state."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable checkbox."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "boolean", Description: "Invoked with next boolean state."},
			},
		},
		{
			Type: "Input", Category: "interactive", Helper: "$ui.input",
			Summary: "Single-line text or password input preserving cursor/focus across re-renders.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "label", Type: "string", Description: "Field label."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "value", Type: "string", Description: "Current text value."},
				{Name: "placeholder", Type: "string", Description: "Placeholder text."},
				{Name: "type", Type: "string", Enum: []string{"text", "password"}, Description: "Set 'password' to mask text and hide from MCP snapshots."},
				{Name: "maxLength", Type: "number", Description: "Maximum UTF-16 code unit length."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable input."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "string", Description: "Invoked on text edit."},
				{Name: "onSubmit", ArgType: "string", Description: "Invoked on Enter."},
			},
		},
		{
			Type: "TextArea", Category: "interactive", Helper: "$ui.textArea",
			Summary: "Multi-line text editor with Cmd+Enter submission.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "label", Type: "string", Description: "Field label."},
				{Name: "description", Type: "string", Description: "Optional muted helper text."},
				{Name: "value", Type: "string", Description: "Current text value."},
				{Name: "placeholder", Type: "string", Description: "Placeholder text."},
				{Name: "rows", Type: "number", Default: 3, Description: "Visible lines (1..12)."},
				{Name: "maxLength", Type: "number", Description: "Maximum UTF-16 code unit length."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable editor."},
			},
			Events: []EventSchema{
				{Name: "onChange", ArgType: "string", Description: "Invoked on text edit."},
				{Name: "onSubmit", ArgType: "string", Description: "Invoked on Cmd+Enter."},
			},
		},
		{
			Type: "Button", Category: "interactive", Helper: "h('Button', ...)",
			Summary: "Tactile action button with semantic variants and optional icon.",
			Props: []PropSchema{
				{Name: "action", Type: "string", Enum: []string{"toggle_desktop"}, Description: "Optional host action to pin or unpin this component on click."},
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "variant", Type: "string", Default: "default", Enum: []string{"default", "primary", "soft", "ghost", "danger"}, Description: "Visual variant."},
				{Name: "icon", Type: "string", Description: "Optional leading Lucide or Kubai icon."},
				{Name: "disabled", Type: "boolean", Default: false, Description: "Disable clicking and dim button."},
			},
			Events: []EventSchema{
				{Name: "onClick", ArgType: "none", Description: "Invoked when clicked."},
			},
		},

		// --- Visualization ---
		{
			Type: "Table", Category: "visualization", Helper: "$ui.table",
			Summary: "Sortable, selectable data table with sticky header when bounded by height/maxHeight.",
			Props: []PropSchema{
				{Name: "key", Type: "string", Description: "Unique action key."},
				{Name: "columns", Type: "array", Required: true, Description: "Column names or { key, label, weight?, align?, sortable? } (max 12)."},
				{Name: "rows", Type: "array", Description: "Row objects or cell arrays (max 200)."},
				{Name: "selected", Type: "string", Description: "Selected row id."},
				{Name: "sortKey", Type: "string", Description: "Active sort column key."},
				{Name: "sortDesc", Type: "boolean", Default: false, Description: "Descending sort indicator."},
				{Name: "height", Type: "number", Description: "Fixed table height enabling inner scrolling."},
				{Name: "emptyText", Type: "string", Description: "Empty state text."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with clicked row id."},
				{Name: "onSort", ArgType: "string", Description: "Invoked with clicked sortable column key."},
			},
		},
		{
			Type: "Chart", Category: "visualization", Helper: "$ui.chart / $ui.trendChart",
			Summary: "Native interactive line, area, bar, sparkline, and trend charts with hover crosshair, legend switching, and click popover.",
			Props: []PropSchema{
				{Name: "type", Type: "string", Default: "line", Enum: []string{"line", "area", "bar", "sparkline", "trend"}, Description: "Chart type."},
				{Name: "series", Type: "array", Required: true, Description: "Array of { id?, name, color?, points }."},
				{Name: "height", Type: "number", Default: 120, Description: "Chart height in DIP."},
				{Name: "interactive", Type: "boolean", Default: false, Description: "Enable hover crosshair and click popover."},
				{Name: "legend", Type: "string | boolean", Default: "auto", Description: "Legend visibility."},
				{Name: "summary", Type: "boolean", Description: "Show automatic trend summary header."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "number | object", Description: "Invoked when a data point is clicked."},
				{Name: "onSeriesChange", ArgType: "string", Description: "Invoked when active series changes."},
			},
		},
		{
			Type: "Progress", Category: "visualization", Helper: "h('Progress', ...)",
			Summary: "Solid, gradient, segmented, matrix, or indeterminate progress bar.",
			Props: []PropSchema{
				{Name: "value", Type: "number", Description: "Current progress value."},
				{Name: "max", Type: "number", Default: 100, Description: "Maximum value."},
				{Name: "style", Type: "string", Default: "solid", Enum: []string{"solid", "gradient", "segmented", "matrix"}, Description: "Bar style."},
				{Name: "indeterminate", Type: "boolean", Default: false, Description: "Show indeterminate animation."},
			},
		},
		{
			Type: "Ring", Category: "visualization", Helper: "h('Ring', ...)",
			Summary: "Circular progress ring with centered label and sublabel.",
			Props: []PropSchema{
				{Name: "value", Type: "number", Description: "Current value."},
				{Name: "max", Type: "number", Default: 100, Description: "Maximum value."},
				{Name: "size", Type: "number", Default: 74, Description: "Diameter in DIP."},
				{Name: "label", Type: "string", Description: "Center label."},
				{Name: "sublabel", Type: "string", Description: "Center secondary label."},
			},
		},
		{
			Type: "WorldMap", Category: "visualization", Helper: "$ui.worldMap",
			Summary: "Offline Natural Earth 1:110m dot-matrix or vector world map with real-time day/night terminator and interactive markers.",
			Props: []PropSchema{
				{Name: "style", Type: "string", Default: "dots", Enum: []string{"dots", "vector"}, Description: "Rendering style."},
				{Name: "height", Type: "number", Default: 150, Description: "Map height in DIP."},
				{Name: "markers", Type: "array", Description: "Array of { id, lat, lon, label?, active?, pulse?, color? }."},
			},
			Events: []EventSchema{
				{Name: "onSelect", ArgType: "string", Description: "Invoked with clicked marker id."},
			},
		},
		{
			Type: "StampCard", Category: "visualization", Helper: "$ui.stampCard",
			Summary: "Perforated stamp-style decorative container.",
		},
		{
			Type: "PixelGrid", Category: "visualization", Helper: "$ui.pixelGrid",
			Summary: "Geometric animated micro-square grid.",
		},
	}
}
