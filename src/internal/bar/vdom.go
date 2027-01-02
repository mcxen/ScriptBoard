package bar

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"scriptboard/src/internal/boardhealth"
	"scriptboard/src/internal/controlmodel"
	"scriptboard/src/internal/sba"
)

// Snapshot is the immutable UI + tray tree produced by a render(env) call.
type Snapshot struct {
	windows      sba.WindowSet
	Health       *boardhealth.Report `json:"health,omitempty"`
	RenderStats  boardhealth.Render  `json:"-"`
	done         <-chan struct{}
	Tray         *TraySpec         `json:"tray,omitempty"`
	Panel        *Node             `json:"panel,omitempty"`
	Card         *Node             `json:"card,omitempty"`
	Desktop      *Node             `json:"desktop,omitempty"`
	Dock         *Node             `json:"dock,omitempty"`
	Detail       *Node             `json:"detail,omitempty"`
	DetailChrome *DetailChromeSpec `json:"detailChrome,omitempty"`
	Refreshing   bool              `json:"refreshing,omitempty"`
	RefreshSeq   uint64            `json:"refreshSeq,omitempty"`
	DetailSeq    uint64            `json:"-"`
	UpdatedAt    time.Time         `json:"updatedAt,omitempty"`
	Error        string            `json:"error,omitempty"`
	Logs         []string          `json:"logs,omitempty"`

	DesktopPinned bool `json:"desktopPinned,omitempty"`
}

func (snap Snapshot) CardNode() *Node {
	if snap.Card != nil || snap.windows != "" {
		return snap.Card
	}
	return snap.Panel
}

// WindowNode selects a window's presentation from the shared render snapshot.
// Dedicated desktop and dock trees take precedence; older .bar sources keep
// the existing panel/card fallbacks without acquiring data or rendering again.
// The shortcut overlay and ordinary panel keep the panel projection.
func (snap Snapshot) WindowNode(window string) *Node {
	if snap.windows != "" {
		// Projection already resolved all allowed fallbacks at render time.
		switch window {
		case "card":
			window = "home"
		case "overlay":
			window = "panel"
		}
		if !snap.windows.Allows(window) {
			return nil
		}
	}
	switch window {
	case "home", "card":
		return snap.CardNode()
	case "desktop":
		if snap.Desktop != nil {
			return snap.Desktop
		}
		if snap.Panel == nil {
			return snap.Card
		}
	case "dock":
		if snap.Dock != nil {
			return snap.Dock
		}
	case "detail":
		if snap.Detail != nil {
			return snap.Detail
		}
		if snap.Panel == nil {
			return snap.Card
		}
	}
	return snap.Panel
}

// HasCustomDetail reports whether the snapshot returned a dedicated detail tree.
func (snap Snapshot) HasCustomDetail() bool {
	return snap.Detail != nil
}

// SurfaceStatus summarizes whether a surface is declared, rendered, or falls
// back to another surface.
type SurfaceStatus struct {
	Declared bool    `json:"declared"`
	Present  bool    `json:"present"`
	Fallback string  `json:"fallback,omitempty"`
	Layout   string  `json:"layout,omitempty"`
	Width    float32 `json:"width,omitempty"`
	Height   float32 `json:"height,omitempty"`
}

// SurfacesSummary describes all rendered window projections for tooling and UI navigation.
type SurfacesSummary struct {
	Card    SurfaceStatus `json:"card"`
	Panel   SurfaceStatus `json:"panel"`
	Desktop SurfaceStatus `json:"desktop"`
	Dock    SurfaceStatus `json:"dock"`
	Detail  SurfaceStatus `json:"detail"`
}

// SurfacesSummary summarizes the declared and rendered surfaces of snap for sp.
func (snap Snapshot) SurfacesSummary(sp Spec) SurfacesSummary {
	nodeDims := func(n *Node) (float32, float32) {
		if n == nil || n.Props == nil {
			return 0, 0
		}
		w, _ := toFloat64(n.Props["preferredWidth"])
		if w <= 0 {
			w, _ = toFloat64(n.Props["maxWidth"])
		}
		h, _ := toFloat64(n.Props["preferredHeight"])
		return float32(max(0, w)), float32(max(0, h))
	}

	pw, ph := nodeDims(snap.Panel)
	cw, ch := nodeDims(snap.Card)
	dw, dh := nodeDims(snap.Detail)

	card := SurfaceStatus{
		Declared: sp.DeclaresSurface("card"),
		Present:  snap.Card != nil,
		Width:    cw,
		Height:   ch,
	}
	if !card.Present && snap.Panel != nil && snap.windows == "" {
		card.Fallback = "panel"
	}

	panel := SurfaceStatus{
		Declared: sp.DeclaresSurface("panel"),
		Present:  snap.Panel != nil,
		Width:    pw,
		Height:   ph,
	}

	detailLayout := strings.ToLower(strings.TrimSpace(sp.DetailLayout))
	if snap.Detail != nil && snap.Detail.Props != nil {
		if l := strings.ToLower(strings.TrimSpace(asString(snap.Detail.Props["layout"]))); l == "split" || l == "full" || l == "centered" {
			detailLayout = l
		}
	}
	if detailLayout == "" && snap.Detail != nil {
		switch snap.Detail.Type {
		case "Split":
			detailLayout = "split"
		case "CategoryRail":
			detailLayout = "full"
		default:
			detailLayout = "centered"
		}
	}
	detail := SurfaceStatus{
		Declared: sp.HasDeclaredDetail(),
		Present:  snap.Detail != nil,
		Layout:   detailLayout,
		Width:    dw,
		Height:   dh,
	}
	if !detail.Present && snap.windows == "" {
		switch {
		case snap.Panel != nil:
			detail.Fallback = "panel"
		case snap.Card != nil:
			detail.Fallback = "card"
		}
	}
	dw, dh = nodeDims(snap.Desktop)
	desktop := SurfaceStatus{
		Declared: sp.DeclaresSurface("desktop"),
		Present:  snap.Desktop != nil,
		Width:    dw,
		Height:   dh,
	}
	if !desktop.Present && snap.windows == "" {
		switch {
		case snap.Panel != nil:
			desktop.Fallback = "panel"
		case snap.Card != nil:
			desktop.Fallback = "card"
		}
	}
	dw, dh = nodeDims(snap.Dock)
	dock := SurfaceStatus{
		Declared: sp.DeclaresSurface("dock"),
		Present:  snap.Dock != nil,
		Width:    dw,
		Height:   dh,
	}
	if !dock.Present && snap.Panel != nil && snap.windows == "" {
		dock.Fallback = "panel"
	}
	return SurfacesSummary{
		Card:    card,
		Panel:   panel,
		Desktop: desktop,
		Dock:    dock,
		Detail:  detail,
	}
}

func (snap Snapshot) Retired() bool {
	select {
	case <-snap.done:
		return true
	default:
		return false
	}
}

// ForHibernation returns a lightweight copy of snap retaining only the tray,
// card, panel, desktop and dock trees needed to render an idle or hibernated component while
// dropping large detail trees and debug logs.
func (snap Snapshot) ForHibernation() Snapshot {
	snap.Detail = nil
	snap.DetailChrome = nil
	snap.Logs = nil
	snap.Refreshing = false
	snap.done = nil
	return snap
}

// RemapAction maps an action ID captured from snap onto the corresponding
// action ID in current so clicks on a hibernated snapshot replay cleanly after
// the component runtime wakes.
func (snap Snapshot) RemapAction(current Snapshot, actionID string) string {
	return snap.currentAction(current, actionID)
}

// TraySpec describes the menu bar / tray icon, title, tooltip and menu.
type TraySpec struct {
	Title        string         `json:"title,omitempty"`
	Icon         string         `json:"icon,omitempty"`
	IconTemplate bool           `json:"iconTemplate,omitempty"`
	Progress     *int           `json:"progress,omitempty"`
	Tooltip      string         `json:"tooltip,omitempty"`
	Error        string         `json:"error,omitempty"`
	Menu         []MenuItemSpec `json:"menu,omitempty"`
}

// MenuItemSpec describes one tray menu item or separator.
type MenuItemSpec struct {
	Key       string `json:"key,omitempty"`
	Action    string `json:"action,omitempty"`
	Checked   bool   `json:"checked,omitempty"`
	Label     string `json:"label,omitempty"`
	ActionID  string `json:"actionID,omitempty"`
	Separator bool   `json:"separator,omitempty"`
	Disabled  bool   `json:"disabled,omitempty"`
}

// Node is one virtual DOM node produced by h(type, props, ...children).
type Node struct {
	Type             string            `json:"type"`
	Props            map[string]any    `json:"props,omitempty"`
	Text             string            `json:"text,omitempty"`
	Children         []*Node           `json:"children,omitempty"`
	ChartTooltips    map[string]*Node  `json:"chartTooltips,omitempty"`
	OnClickID        string            `json:"onClickID,omitempty"`
	OnChangeID       string            `json:"onChangeID,omitempty"`
	OnSubmitID       string            `json:"onSubmitID,omitempty"`
	OnSortID         string            `json:"onSortID,omitempty"`
	OnSeriesChangeID string            `json:"onSeriesChangeID,omitempty"`
	OnViewChangeID   string            `json:"onViewChangeID,omitempty"`
	OnBackID         string            `json:"onBackID,omitempty"`
	OnReachEndID     string            `json:"onReachEndID,omitempty"`
	OnStickyChangeID string            `json:"onStickyChangeID,omitempty"`
	OnLoadMoreID     string            `json:"onLoadMoreID,omitempty"`
	OnRetryID        string            `json:"onRetryID,omitempty"`
	Shortcuts        map[string]string `json:"shortcuts,omitempty"`
	passwordValue    string
}

func (node *Node) InputValue() string {
	if node.passwordValue != "" {
		return node.passwordValue
	}
	return asString(node.Props["value"])
}

type actionCollector struct {
	desktop desktopBinding
	rt      *moejs.Runtime
	seq     int
	actions map[string]*moejs.Object
}

func (ac *actionCollector) register(v any) (string, bool) {
	obj, ok := v.(*moejs.Object)
	if !ok || obj == nil {
		return "", false
	}
	if !engine.IsCallable(engine.ObjectValue(obj)) {
		return "", false
	}
	ac.seq++
	id := fmt.Sprintf("act-%d", ac.seq)
	ac.actions[id] = obj
	return id, true
}

// FloatingDetailSpec is a viewport slot, separate from top title-bar actions.
type FloatingDetailSpec struct {
	Width     float32 `json:"width,omitempty"`
	Title     string  `json:"title"`
	Key       string  `json:"key,omitempty"`
	Tone      string  `json:"tone,omitempty"`
	Menu      *Node   `json:"menu"`
	Actions   *Node   `json:"actions,omitempty"`
	Inspector *Node   `json:"inspector,omitempty"`
}

// DetailChromeSpec describes slots in the Detail top bar, viewport and bottom dock.
type DetailChromeSpec struct {
	Floating      *FloatingDetailSpec `json:"floating,omitempty"`
	TopCapsule    *ChromeCapsuleSpec  `json:"topCapsule,omitempty"`
	TopActions    []ChromeActionSpec  `json:"topActions,omitempty"`
	BottomCapsule *ChromeCapsuleSpec  `json:"bottomCapsule,omitempty"`
	BottomActions []ChromeActionSpec  `json:"bottomActions,omitempty"`
	BottomStatus  string              `json:"bottomStatus,omitempty"`
}

// HasTop reports whether any top shell capsule or action is declared.
func (c *DetailChromeSpec) HasTop() bool {
	if c == nil {
		return false
	}
	return (c.TopCapsule != nil && (len(c.TopCapsule.Items) > 0 || c.TopCapsule.Label != "")) || len(c.TopActions) > 0
}

// HasBottom reports whether any bottom floating capsule, action, or status is declared.
func (c *DetailChromeSpec) HasBottom() bool {
	if c == nil {
		return false
	}
	return (c.BottomCapsule != nil && (len(c.BottomCapsule.Items) > 0 || c.BottomCapsule.Label != "")) || len(c.BottomActions) > 0 || c.BottomStatus != ""
}

// ChromeCapsuleSpec describes a segmented/multi-item pill capsule in the shell.
type ChromeCapsuleSpec struct {
	Items    []ChromeCapsuleItem `json:"items,omitempty"`
	Label    string              `json:"label,omitempty"`
	Value    string              `json:"value,omitempty"`
	ActionID string              `json:"actionID,omitempty"`
}

// ChromeCapsuleItem is one clickable pill segment inside a ChromeCapsuleSpec.
type ChromeCapsuleItem struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	Icon     string `json:"icon,omitempty"`
	Badge    string `json:"badge,omitempty"`
	Active   bool   `json:"active,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
	Tone     string `json:"tone,omitempty"`
	ActionID string `json:"actionID,omitempty"`
}

// ChromeActionSpec describes one shell button mounted in the Detail top or bottom bar.
type ChromeActionSpec struct {
	ID       string `json:"id,omitempty"`
	Label    string `json:"label,omitempty"`
	Icon     string `json:"icon,omitempty"`
	Tooltip  string `json:"tooltip,omitempty"`
	Tone     string `json:"tone,omitempty"`
	Active   bool   `json:"active,omitempty"`
	Badge    string `json:"badge,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
	Loading  bool   `json:"loading,omitempty"`
	ActionID string `json:"actionID,omitempty"`
}

func parseDetailChrome(raw any, ac *actionCollector) *DetailChromeSpec {
	m, ok := raw.(map[string]any)
	if !ok || len(m) == 0 {
		return nil
	}
	spec := &DetailChromeSpec{
		TopCapsule:    parseChromeCapsule(m["topCapsule"], ac),
		TopActions:    parseChromeActions(m["topActions"], ac),
		BottomCapsule: parseChromeCapsule(m["bottomCapsule"], ac),
		BottomActions: parseChromeActions(m["bottomActions"], ac),
		BottomStatus:  strings.TrimSpace(asString(m["bottomStatus"])),
	}
	if spec.TopCapsule == nil && m["top"] != nil {
		if tm, ok := m["top"].(map[string]any); ok {
			spec.TopCapsule = parseChromeCapsule(tm["capsule"], ac)
			if len(spec.TopActions) == 0 {
				spec.TopActions = parseChromeActions(tm["actions"], ac)
			}
		}
	}
	if spec.BottomCapsule == nil && m["bottom"] != nil {
		if bm, ok := m["bottom"].(map[string]any); ok {
			spec.BottomCapsule = parseChromeCapsule(bm["capsule"], ac)
			if len(spec.BottomActions) == 0 {
				spec.BottomActions = parseChromeActions(bm["actions"], ac)
			}
			if spec.BottomStatus == "" {
				spec.BottomStatus = strings.TrimSpace(asString(bm["status"]))
			}
		}
	}
	if floating, ok := m["floating"].(map[string]any); ok {
		if menu := parseNode(floating["menu"], ac); menu != nil && menu.Type == "Menu" {
			width, _ := toFloat64(floating["width"])
			spec.Floating = &FloatingDetailSpec{Title: asString(floating["title"]), Key: asString(floating["key"]), Tone: asString(floating["tone"]), Menu: menu, Actions: parseNode(floating["actions"], ac), Inspector: parseNode(floating["inspector"], ac), Width: float32(width)}
		}
	}
	if !spec.HasTop() && !spec.HasBottom() && spec.Floating == nil {
		return nil
	}
	return spec
}

func parseChromeCapsule(raw any, ac *actionCollector) *ChromeCapsuleSpec {
	if raw == nil {
		return nil
	}
	if s, ok := raw.(string); ok {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		return &ChromeCapsuleSpec{Label: s}
	}
	if arr, ok := raw.([]any); ok {
		items := parseChromeCapsuleItems(arr, "", ac)
		if len(items) == 0 {
			return nil
		}
		return &ChromeCapsuleSpec{Items: items}
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	val := strings.TrimSpace(asString(m["value"]))
	if val == "" {
		val = strings.TrimSpace(asString(m["active"]))
	}
	capSpec := &ChromeCapsuleSpec{
		Label: strings.TrimSpace(asString(m["label"])),
		Value: val,
	}
	if id, ok := ac.register(m["onChange"]); ok {
		capSpec.ActionID = id
	} else if id, ok := ac.register(m["onSelect"]); ok {
		capSpec.ActionID = id
	}
	rawItems := m["items"]
	if rawItems == nil {
		rawItems = m["options"]
	}
	if arr, ok := rawItems.([]any); ok {
		capSpec.Items = parseChromeCapsuleItems(arr, val, ac)
	}
	if len(capSpec.Items) == 0 && capSpec.Label == "" {
		return nil
	}
	return capSpec
}

func parseChromeCapsuleItems(arr []any, activeVal string, ac *actionCollector) []ChromeCapsuleItem {
	out := make([]ChromeCapsuleItem, 0, len(arr))
	for idx, entry := range arr {
		switch v := entry.(type) {
		case string:
			s := strings.TrimSpace(v)
			if s == "" {
				continue
			}
			out = append(out, ChromeCapsuleItem{
				ID:     s,
				Label:  s,
				Active: activeVal != "" && s == activeVal,
			})
		case map[string]any:
			id := strings.TrimSpace(asString(v["id"]))
			if id == "" {
				id = strings.TrimSpace(asString(v["value"]))
			}
			lbl := strings.TrimSpace(asString(v["label"]))
			if id == "" {
				id = lbl
			}
			if id == "" {
				id = fmt.Sprintf("item-%d", idx)
			}
			it := ChromeCapsuleItem{
				ID:       id,
				Label:    lbl,
				Icon:     strings.TrimSpace(asString(v["icon"])),
				Badge:    strings.TrimSpace(asString(v["badge"])),
				Active:   asBool(v["active"], false) || (activeVal != "" && id == activeVal),
				Disabled: asBool(v["disabled"], false),
				Tone:     strings.TrimSpace(asString(v["tone"])),
			}
			if !it.Disabled {
				if aid, ok := ac.register(v["onClick"]); ok {
					it.ActionID = aid
				} else if aid, ok := ac.register(v["onAction"]); ok {
					it.ActionID = aid
				}
			}
			if it.Label != "" || it.Icon != "" {
				out = append(out, it)
			}
		}
	}
	return out
}

func parseChromeActions(raw any, ac *actionCollector) []ChromeActionSpec {
	arr, ok := raw.([]any)
	if !ok || len(arr) == 0 {
		return nil
	}
	out := make([]ChromeActionSpec, 0, len(arr))
	for _, entry := range arr {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		act := ChromeActionSpec{
			ID:       strings.TrimSpace(asString(m["id"])),
			Label:    strings.TrimSpace(asString(m["label"])),
			Icon:     strings.TrimSpace(asString(m["icon"])),
			Tooltip:  strings.TrimSpace(asString(m["tooltip"])),
			Tone:     strings.TrimSpace(asString(m["tone"])),
			Active:   asBool(m["active"], false),
			Badge:    strings.TrimSpace(asString(m["badge"])),
			Disabled: asBool(m["disabled"], false),
			Loading:  asBool(m["loading"], false),
		}
		if act.ID == "" {
			act.ID = strings.TrimSpace(asString(m["key"]))
		}
		if !act.Disabled {
			if aid, ok := ac.register(m["onClick"]); ok {
				act.ActionID = aid
			} else if aid, ok := ac.register(m["onAction"]); ok {
				act.ActionID = aid
			}
		}
		if act.Label != "" || act.Icon != "" {
			out = append(out, act)
		}
	}
	return out
}

func extractSnapshot(rt *moejs.Runtime, val moejs.Value, spec Spec, desktop desktopBinding) (Snapshot, map[string]*moejs.Object, error) {
	if val.IsUndefined() || val.IsNull() {
		if spec.SBAWindows != "" {
			return Snapshot{}, nil, fmt.Errorf("SBA render(env) must return a record")
		}
		return Snapshot{}, map[string]*moejs.Object{}, nil
	}
	raw, err := rt.ToGo(val)
	if err != nil {
		return Snapshot{}, nil, err
	}
	rootMap, ok := raw.(map[string]any)
	if !ok {
		if spec.SBAWindows != "" {
			return Snapshot{}, nil, fmt.Errorf("SBA render(env) must return a record")
		}
		return Snapshot{}, map[string]*moejs.Object{}, nil
	}

	desktop.disabled = desktop.disabled || spec.MenuOnly || spec.CameraPreviewPerm || !spec.SBAWindows.Allows("desktop") || !spec.SBAWindows.Allows("menuBar")
	ac := &actionCollector{actions: map[string]*moejs.Object{}, rt: rt, desktop: desktop}
	snap := Snapshot{DesktopPinned: desktop.pinned}

	if h, ok := rootMap["health"].(map[string]any); ok {
		snap.Health = boardhealth.NewReport(asString(h["status"]), asString(h["message"]))
	}
	if trayRaw, ok := rootMap["tray"]; ok && trayRaw != nil {
		if tm, ok := trayRaw.(map[string]any); ok {
			snap.Tray = parseTray(tm, ac)
		}
	}
	if panelRaw, ok := rootMap["panel"]; ok && panelRaw != nil {
		snap.Panel = parseNode(panelRaw, ac)
	} else if _, hasType := rootMap["type"]; hasType {
		// Allow components that directly return a root Node without {tray, panel}.
		snap.Panel = parseNode(rootMap, ac)
	}
	if chromeRaw, ok := rootMap["detailChrome"]; ok && chromeRaw != nil {
		snap.DetailChrome = parseDetailChrome(chromeRaw, ac)
	}
	if detailRaw, ok := rootMap["detail"]; ok && detailRaw != nil {
		if snap.DetailChrome == nil {
			if dm, ok := detailRaw.(map[string]any); ok {
				if pm, ok := dm["props"].(map[string]any); ok {
					if pm["chrome"] != nil {
						snap.DetailChrome = parseDetailChrome(pm["chrome"], ac)
					} else if pm["topCapsule"] != nil || pm["bottomCapsule"] != nil || pm["topActions"] != nil || pm["bottomActions"] != nil || pm["bottomStatus"] != nil {
						snap.DetailChrome = parseDetailChrome(pm, ac)
					}
				}
			}
		}
		snap.Detail = parseNode(detailRaw, ac)
	}
	snap.Card = parseNode(rootMap["card"], ac)
	snap.Desktop = parseNode(rootMap["desktop"], ac)
	snap.Dock = parseNode(rootMap["dock"], ac)
	if spec.SBAWindows != "" {
		if err := snap.projectSBA(spec, rootMap); err != nil {
			return Snapshot{}, nil, err
		}
	}
	return snap, ac.actions, nil
}

func parseTray(m map[string]any, ac *actionCollector) *TraySpec {
	t := &TraySpec{
		Title:        asString(m["title"]),
		Icon:         asString(m["icon"]),
		IconTemplate: asBool(m["iconTemplate"], true),
		Tooltip:      asString(m["tooltip"]),
		Error:        asString(m["error"]),
	}
	if value, ok := toFloat64(m["progress"]); ok && value >= 0 && value <= 100 {
		percent := int(value)
		t.Progress = &percent
		if t.Title == "" {
			t.Title = strconv.Itoa(percent) + "%"
		}
		if t.Icon == "" {
			fill := ""
			if percent > 0 {
				fill = fmt.Sprintf(`<rect x="4" y="9" width="%d" height="6" rx="1"/>`, max(1, percent*16/100))
			}
			t.Icon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="1" y="6" width="22" height="12" rx="3" fill="none" stroke="currentColor" stroke-width="2"/>` + fill + `</svg>`
		}
	}
	if menuRaw, ok := m["menu"].([]any); ok {
		for _, item := range menuRaw {
			switch v := item.(type) {
			case string:
				if strings.TrimSpace(v) == "-" || strings.EqualFold(v, "separator") {
					t.Menu = append(t.Menu, MenuItemSpec{Separator: true})
				} else if v != "" {
					t.Menu = append(t.Menu, MenuItemSpec{Label: v})
				}
			case map[string]any:
				if asBool(v["separator"], false) || strings.EqualFold(asString(v["type"]), "separator") {
					t.Menu = append(t.Menu, MenuItemSpec{Separator: true})
					continue
				}
				mi := MenuItemSpec{
					Key:      asString(v["key"]),
					Label:    asString(v["label"]),
					Disabled: asBool(v["disabled"], false),
				}
				if asString(v["action"]) == DesktopAction {
					mi.Action = DesktopAction
					mi.Checked = ac.desktop.pinned
					mi.Disabled = mi.Disabled || ac.desktop.disabled
					if !mi.Disabled {
						mi.ActionID = ac.registerDesktop(false)
					}
				} else if !mi.Disabled {
					if aid, ok := ac.register(v["onClick"]); ok {
						mi.ActionID = aid
					} else if aid, ok := ac.register(v["action"]); ok {
						// bar_guide and older wrappers use action: () => ... in tray menus.
						mi.ActionID = aid
					}
				}
				if mi.Label != "" || mi.ActionID != "" {
					t.Menu = append(t.Menu, mi)
				}
			}
		}
	}
	return t
}

func parseNode(raw any, ac *actionCollector) *Node {
	switch v := raw.(type) {
	case nil, bool:
		return nil
	case string:
		return &Node{Type: "Text", Text: v}
	case int64:
		return &Node{Type: "Text", Text: strconv.FormatInt(v, 10)}
	case float64:
		return &Node{Type: "Text", Text: formatNum(v)}
	case map[string]any:
		typ := asString(v["type"])
		if typ == "" {
			return nil
		}
		n := &Node{Type: typ}
		if pm, ok := v["props"].(map[string]any); ok && len(pm) > 0 {
			props := make(map[string]any, len(pm))
			for k, pv := range pm {
				switch k {
				case "onClick", "onAction", "onChange", "onSelect", "onPointClick", "onRowClick", "onSubmit", "onSort", "onSeriesChange", "onViewChange", "onModeChange", "onBack", "onReachEnd", "onEndReached", "onStickyChange", "onLoadMore", "onRetry", "onRefresh", "onPageChange", "onOpenChange", "onToggleSidebar", "shortcuts", "renderTooltip", "tooltipContent", "tooltipNodes":
					continue
				}
				if clean := sanitizeProp(pv); clean != nil {
					props[k] = clean
				}
			}
			if (typ == "Button" || typ == "Switch") && asString(pm["action"]) == DesktopAction {
				if typ == "Switch" {
					props["checked"] = ac.desktop.pinned
				}
				if ac.desktop.disabled || asBool(pm["disabled"], false) {
					props["disabled"] = true
				} else if typ == "Switch" {
					n.OnChangeID = ac.registerDesktop(true)
				} else {
					n.OnClickID = ac.registerDesktop(false)
				}
			} else if !asBool(pm["disabled"], false) {
				if id, ok := ac.register(pm["onClick"]); ok {
					n.OnClickID = id
				} else if id, ok := ac.register(pm["onAction"]); ok {
					n.OnClickID = id
				}
				for _, event := range []string{"onChange", "onSelect", "onPointClick", "onRowClick", "onPageChange", "onOpenChange"} {
					if id, ok := ac.register(pm[event]); ok {
						n.OnChangeID = id
						break
					}
				}
				n.OnSubmitID, _ = ac.register(pm["onSubmit"])
				n.OnSortID, _ = ac.register(pm["onSort"])
				n.OnSeriesChangeID, _ = ac.register(pm["onSeriesChange"])
				if id, ok := ac.register(pm["onViewChange"]); ok {
					n.OnViewChangeID = id
				} else if id, ok := ac.register(pm["onModeChange"]); ok {
					n.OnViewChangeID = id
				} else if id, ok := ac.register(pm["onToggleSidebar"]); ok {
					n.OnViewChangeID = id
				}
				n.OnBackID, _ = ac.register(pm["onBack"])
				if id, ok := ac.register(pm["onReachEnd"]); ok {
					n.OnReachEndID = id
				} else if id, ok := ac.register(pm["onEndReached"]); ok {
					n.OnReachEndID = id
				}
				n.OnStickyChangeID, _ = ac.register(pm["onStickyChange"])
				n.OnLoadMoreID, _ = ac.register(pm["onLoadMore"])
				if id, ok := ac.register(pm["onRetry"]); ok {
					n.OnRetryID = id
				} else if id, ok := ac.register(pm["onRefresh"]); ok {
					n.OnRetryID = id
				}
				if shortcuts, ok := pm["shortcuts"].(map[string]any); ok {
					n.Shortcuts = make(map[string]string)
					for _, key := range slices.Sorted(maps.Keys(shortcuts)) {
						if id, ok := ac.register(shortcuts[key]); ok {
							n.Shortcuts[key] = id
						}
					}
				}
			}
			if typ == "Chart" {
				extractChartTooltipNodes(pm, ac, n)
			}
			if typ == "CategoryRail" {
				extractCategoryRailSections(pm, props, ac, n)
			}
			if typ == "Input" && (props["type"] == "password" || props["password"] == true) {
				n.passwordValue = asString(props["value"])
				delete(props, "value")
			}
			if len(props) > 0 {
				n.Props = props
			}
		}
		var textParts []string
		collectChildren(v["children"], ac, n, &textParts)
		if len(textParts) > 0 && (n.Type == "Text" || n.Type == "Button" || n.Type == "Badge") {
			n.Text = strings.Join(textParts, "")
		} else if len(textParts) > 0 {
			for _, tp := range textParts {
				n.Children = append(n.Children, &Node{Type: "Text", Text: tp})
			}
		}
		return n
	default:
		return nil
	}
}

func isVDOMNodeMap(raw any) (map[string]any, bool) {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, false
	}
	t, okT := m["type"].(string)
	if !okT || strings.TrimSpace(t) == "" {
		return nil, false
	}
	if _, hasProps := m["props"]; hasProps {
		return m, true
	}
	if _, hasChildren := m["children"]; hasChildren {
		return m, true
	}
	return nil, false
}

func extractCategoryRailSections(pm map[string]any, props map[string]any, ac *actionCollector, n *Node) {
	rawSections, ok := pm["sections"].([]any)
	if !ok || len(rawSections) == 0 {
		return
	}
	hasInline := false
	for _, entry := range rawSections {
		if m, ok := entry.(map[string]any); ok {
			if _, hasC := m["content"]; hasC {
				hasInline = true
				break
			}
			if _, hasB := m["body"]; hasB {
				hasInline = true
				break
			}
		}
	}
	if !hasInline {
		return
	}
	cleanSections := make([]any, 0, len(rawSections))
	for _, entry := range rawSections {
		m, ok := entry.(map[string]any)
		if !ok {
			cleanSections = append(cleanSections, sanitizeProp(entry))
			n.Children = append(n.Children, &Node{Type: "Box"})
			continue
		}
		clean := make(map[string]any, len(m))
		for k, v := range m {
			if k == "content" || k == "body" {
				continue
			}
			if sv := sanitizeProp(v); sv != nil {
				clean[k] = sv
			}
		}
		cleanSections = append(cleanSections, clean)

		rawContent, exists := m["content"]
		if !exists {
			rawContent = m["body"]
		}
		switch c := rawContent.(type) {
		case []any:
			wrapper := &Node{
				Type:  "Column",
				Props: map[string]any{"fillWidth": true, "gap": int64(12)},
			}
			var texts []string
			collectChildren(c, ac, wrapper, &texts)
			for _, tp := range texts {
				wrapper.Children = append(wrapper.Children, &Node{Type: "Text", Text: tp})
			}
			n.Children = append(n.Children, wrapper)
		default:
			if parsed := parseNode(rawContent, ac); parsed != nil {
				n.Children = append(n.Children, parsed)
			} else {
				n.Children = append(n.Children, &Node{Type: "Box"})
			}
		}
	}
	props["sections"] = cleanSections
}

func extractChartTooltipNodes(pm map[string]any, ac *actionCollector, n *Node) {
	put := func(key string, raw any) {
		m, ok := isVDOMNodeMap(raw)
		if !ok {
			return
		}
		if parsed := parseNode(m, ac); parsed != nil {
			if n.ChartTooltips == nil {
				n.ChartTooltips = make(map[string]*Node)
			}
			n.ChartTooltips[key] = parsed
		}
	}
	switch tn := pm["tooltipNodes"].(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(tn)) {
			put(k, tn[k])
		}
	case []any:
		for i, item := range tn {
			put(strconv.Itoa(i), item)
		}
	}
	if tips, ok := pm["tooltips"].([]any); ok {
		for i, item := range tips {
			put(strconv.Itoa(i), item)
		}
	}
	if rawSeries, ok := pm["series"].([]any); ok {
		for sIdx, raw := range rawSeries {
			sm, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			pts, _ := sm["points"].([]any)
			if len(pts) == 0 {
				pts, _ = sm["values"].([]any)
			}
			for pIdx, rawPt := range pts {
				ptm, ok := rawPt.(map[string]any)
				if !ok {
					continue
				}
				if tip, exists := ptm["tooltip"]; exists {
					put(fmt.Sprintf("%d:%d", sIdx, pIdx), tip)
				} else if detail, exists := ptm["detail"]; exists {
					put(fmt.Sprintf("%d:%d", sIdx, pIdx), detail)
				}
			}
			switch stn := sm["tooltipNodes"].(type) {
			case []any:
				for pIdx, item := range stn {
					put(fmt.Sprintf("%d:%d", sIdx, pIdx), item)
				}
			case map[string]any:
				for _, k := range slices.Sorted(maps.Keys(stn)) {
					put(fmt.Sprintf("%d:%s", sIdx, k), stn[k])
				}
			}
		}
	}
}

func collectChildren(raw any, ac *actionCollector, parent *Node, textParts *[]string) {
	switch c := raw.(type) {
	case nil, bool:
		return
	case []any:
		for _, item := range c {
			collectChildren(item, ac, parent, textParts)
		}
	case string:
		if parent.Type == "Text" || parent.Type == "Button" || parent.Type == "Badge" {
			*textParts = append(*textParts, c)
		} else {
			parent.Children = append(parent.Children, &Node{Type: "Text", Text: c})
		}
	case int64:
		s := strconv.FormatInt(c, 10)
		if parent.Type == "Text" || parent.Type == "Button" || parent.Type == "Badge" {
			*textParts = append(*textParts, s)
		} else {
			parent.Children = append(parent.Children, &Node{Type: "Text", Text: s})
		}
	case float64:
		s := formatNum(c)
		if parent.Type == "Text" || parent.Type == "Button" || parent.Type == "Badge" {
			*textParts = append(*textParts, s)
		} else {
			parent.Children = append(parent.Children, &Node{Type: "Text", Text: s})
		}
	case map[string]any:
		if child := parseNode(c, ac); child != nil {
			parent.Children = append(parent.Children, child)
		}
	}
}

func sanitizeProp(v any) any {
	switch x := v.(type) {
	case nil, bool, string, int64, float64:
		return x
	case int:
		return int64(x)
	case *moejs.Object:
		return nil
	case []any:
		out := make([]any, 0, len(x))
		for _, item := range x {
			if c := sanitizeProp(item); c != nil || item == nil {
				out = append(out, c)
			}
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, mv := range x {
			if c := sanitizeProp(mv); c != nil {
				out[k] = c
			}
		}
		return out
	default:
		return nil
	}
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case float64:
		return formatNum(x)
	default:
		return ""
	}
}

func asBool(v any, fallback bool) bool {
	b, ok := v.(bool)
	if !ok {
		return fallback
	}
	return b
}

func formatNum(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// ActionInfo describes a clickable panel node or tray menu item collected from
// a rendered Snapshot.
type ActionInfo struct {
	HostAction string `json:"hostAction,omitempty"`

	ID      string `json:"id"`
	Type    string `json:"type"`
	Text    string `json:"text,omitempty"`
	Tooltip string `json:"tooltip,omitempty"`
	Key     string `json:"key,omitempty"`
	Event   string `json:"event"`
	Surface string `json:"surface,omitempty"`
	node    *Node
	capsule *ChromeCapsuleSpec
	scope   string
}

func (snap Snapshot) currentAction(current Snapshot, id string) string {
	if snap.UpdatedAt.Equal(current.UpdatedAt) {
		return id
	}
	var previous ActionInfo
	for _, action := range CollectActions(snap) {
		if action.ID == id {
			previous = action
			break
		}
	}
	if previous.ID == "" {
		return ""
	}
	var match string
	for _, action := range CollectActions(current) {
		if action.scope != previous.scope || action.Type != previous.Type || action.Key != previous.Key || action.HostAction != previous.HostAction {
			continue
		}
		if action.Key == "" && (action.ID != id || action.Text != previous.Text || action.Tooltip != previous.Tooltip) {
			continue
		}
		if match != "" {
			return ""
		}
		match = action.ID
	}
	return match
}

func (action ActionInfo) ValidateArg(arg any) error {
	if action.capsule != nil && action.Event == "change" {
		text, isText := arg.(string)
		if !isText || !slices.ContainsFunc(action.capsule.Items, func(it ChromeCapsuleItem) bool {
			return it.ID == text && !it.Disabled
		}) {
			return fmt.Errorf("invalid actionArg for %s", action.Type)
		}
		return nil
	}
	node := action.node
	if node == nil || action.Event == "click" || action.Event == "reachEnd" || action.Event == "loadMore" || action.Event == "retry" || strings.HasPrefix(action.Event, "shortcut:") {
		if arg != nil {
			return fmt.Errorf("%s takes no argument", action.Type)
		}
		return nil
	}
	text, isText := arg.(string)
	valid := true
	switch node.Type {
	case "Scroll":
		if action.Event == "stickyChange" {
			_, valid = arg.(bool)
		}
	case "Switch", "Checkbox":
		_, valid = arg.(bool)
	case "NumberInput", "Slider", "Stepper":
		number, ok := toFloat64(arg)
		lo, _ := toFloat64(node.Props["min"])
		hi, hasMax := toFloat64(node.Props["max"])
		if !hasMax || hi <= lo {
			hi = lo + 100
		}
		valid = ok && number >= lo && number <= hi
	case "Input", "TextArea":
		limit, _ := toFloat64(node.Props["maxLength"])
		valid = isText && (limit <= 0 || len(utf16.Encode([]rune(text))) <= int(limit))
	case "Select", "Segmented", "RadioGroup":
		options, _ := ParseChoiceOptions(node.Props["options"])
		valid = isText && slices.ContainsFunc(options, func(opt ChoiceOption) bool {
			return opt.Value == text && !opt.Disabled
		})
	case "List", "CardGrid", "CardRail":
		items, _ := ParseCollectionItems(node.Props["items"])
		valid = isText && slices.ContainsFunc(items, func(it CollectionItem) bool {
			return it.ID == text && !it.Disabled
		})
	case "CategoryRail":
		cats, _ := ParseRailCategories(node.Props["categories"])
		valid = isText && slices.ContainsFunc(cats, func(c RailCategory) bool {
			return c.ID == text && !c.Disabled
		})
	case "CollectionView":
		if action.Event == "viewChange" {
			views, _ := ParseCollectionViews(node.Props["views"])
			valid = isText && slices.ContainsFunc(views, func(opt ChoiceOption) bool {
				return opt.Value == text && !opt.Disabled
			})
		} else {
			items, _ := ParseCollectionItems(node.Props["items"])
			valid = isText && slices.ContainsFunc(items, func(it CollectionItem) bool {
				return it.ID == text && !it.Disabled
			})
		}
	case "Gallery":
		if num, ok := toFloat64(arg); ok {
			items, _ := node.Props["items"].([]any)
			idx := int(num)
			valid = idx >= 0 && idx < len(items)
		} else {
			valid = false
		}
	case "Table":
		table := ParseTable(node.Props)
		if action.Event == "sort" {
			valid = isText && slices.ContainsFunc(table.Columns, func(column TableColumn) bool {
				return column.Key == text && column.Sortable
			})
		} else {
			valid = isText && slices.ContainsFunc(table.Rows, func(row TableRow) bool { return row.ID == text })
		}
	case "Chart":
		ch := controlmodel.ParseChart(node.Props)
		if action.Event == "series" {
			if isText {
				valid = slices.ContainsFunc(ch.Series, func(sr controlmodel.ChartSeries) bool {
					return sr.ID == text || sr.Name == text
				})
				if !valid {
					if idx, err := strconv.Atoi(text); err == nil && idx >= 0 && idx < len(ch.Series) {
						valid = true
					}
				}
			} else if num, ok := toFloat64(arg); ok {
				idx := int(num)
				valid = idx >= 0 && idx < len(ch.Series)
			} else {
				valid = false
			}
		} else {
			if num, ok := toFloat64(arg); ok {
				valid = num >= 0
			} else if _, isObj := arg.(map[string]any); isObj {
				valid = true
			} else {
				valid = isText
			}
		}
	}
	if !valid {
		return fmt.Errorf("invalid actionArg for %s", action.Type)
	}
	return nil
}

// CollectActions returns all clickable actions present in snap's tray menu and
// independently rendered surface trees.
func CollectActions(snap Snapshot) []ActionInfo {
	var out []ActionInfo
	if snap.Tray != nil {
		for _, m := range snap.Tray.Menu {
			if m.ActionID != "" {
				out = append(out, ActionInfo{
					ID:         m.ActionID,
					Key:        m.Key,
					HostAction: m.Action,
					Type:       "MenuItem",
					Event:      "click",
					Surface:    "tray",
					Text:       m.Label,
				})
			}
		}
	}
	var scope, surface string
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		tip, _ := n.Props["tooltip"].(string)
		label := n.Text
		if label == "" {
			for _, k := range []string{"title", "label", "placeholder"} {
				if s, ok := n.Props[k].(string); ok && s != "" {
					label = s
					break
				}
			}
		}
		add := func(id, event, suffix string) {
			if id != "" {
				info := ActionInfo{ID: id, Type: n.Type + suffix, Text: label, Tooltip: tip, Key: asString(n.Props["key"]), Event: event, Surface: surface, node: n, scope: scope}
				if (n.Type == "Button" || n.Type == "Switch") && n.Props["action"] == DesktopAction {
					info.HostAction = DesktopAction
				}
				out = append(out, info)
			}
		}
		add(n.OnClickID, "click", "")
		add(n.OnChangeID, "change", ".onChange")
		add(n.OnSubmitID, "submit", ".onSubmit")
		add(n.OnSortID, "sort", ".onSort")
		add(n.OnSeriesChangeID, "series", ".onSeriesChange")
		add(n.OnViewChangeID, "viewChange", ".onViewChange")
		add(n.OnBackID, "back", ".onBack")
		add(n.OnReachEndID, "reachEnd", ".onReachEnd")
		add(n.OnStickyChangeID, "stickyChange", ".onStickyChange")
		add(n.OnLoadMoreID, "loadMore", ".onLoadMore")
		add(n.OnRetryID, "retry", ".onRetry")
		for _, shortcut := range slices.Sorted(maps.Keys(n.Shortcuts)) {
			add(n.Shortcuts[shortcut], "shortcut:"+shortcut, ".shortcuts."+shortcut)
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	if snap.Panel != nil {
		surface = "panel"
		scope = "panel:" + asString(snap.Panel.Props["pageKey"])
		walk(snap.Panel)
	}
	if snap.Card != nil {
		surface = "card"
		scope = "card:" + asString(snap.Card.Props["pageKey"])
		walk(snap.Card)
	}
	if snap.Detail != nil {
		surface = "detail"
		scope = "detail:" + asString(snap.Detail.Props["pageKey"])
		walk(snap.Detail)
	}
	if snap.Desktop != nil {
		surface = "desktop"
		scope = "desktop:" + asString(snap.Desktop.Props["pageKey"])
		walk(snap.Desktop)
	}
	if snap.Dock != nil {
		surface = "dock"
		scope = "dock:" + asString(snap.Dock.Props["pageKey"])
		walk(snap.Dock)
	}
	if snap.DetailChrome != nil {
		const chromeScope = "detailChrome"
		if fl := snap.DetailChrome.Floating; fl != nil {
			surface, scope = "detail", "detailChrome:floating:toolbar"
			walk(fl.Menu)
			walk(fl.Actions)
			scope = "detailChrome:floating:inspector"
			walk(fl.Inspector)
		}
		collectCapsule := func(capSpec *ChromeCapsuleSpec, slot string) {
			if capSpec == nil {
				return
			}
			if capSpec.ActionID != "" {
				out = append(out, ActionInfo{
					ID:      capSpec.ActionID,
					Type:    "DetailChrome." + slot + ".onChange",
					Text:    capSpec.Label,
					Key:     slot,
					Event:   "change",
					Surface: "detail",
					capsule: capSpec,
					scope:   chromeScope,
				})
			}
			for _, it := range capSpec.Items {
				if it.ActionID != "" {
					key := ""
					if it.ID != "" {
						key = slot + ":" + it.ID
					}
					out = append(out, ActionInfo{
						ID:      it.ActionID,
						Type:    "DetailChrome." + slot + ".item",
						Text:    it.Label,
						Key:     key,
						Event:   "click",
						Surface: "detail",
						scope:   chromeScope,
					})
				}
			}
		}
		collectActions := func(actions []ChromeActionSpec, slot string) {
			for _, act := range actions {
				if act.ActionID != "" {
					key := ""
					if act.ID != "" {
						key = slot + ":" + act.ID
					}
					out = append(out, ActionInfo{
						ID:      act.ActionID,
						Type:    "DetailChrome." + slot,
						Text:    act.Label,
						Tooltip: act.Tooltip,
						Key:     key,
						Event:   "click",
						Surface: "detail",
						scope:   chromeScope,
					})
				}
			}
		}
		collectCapsule(snap.DetailChrome.TopCapsule, "topCapsule")
		collectActions(snap.DetailChrome.TopActions, "topActions")
		collectCapsule(snap.DetailChrome.BottomCapsule, "bottomCapsule")
		collectActions(snap.DetailChrome.BottomActions, "bottomActions")
	}
	return out
}

// CollectTexts walks a VDOM subtree and returns visible text strings from text
// nodes and interactive widgets (ListRow, Ring, Segmented) for diagnostics and
// MCP summaries.
func CollectTexts(n *Node) []string {
	if n == nil {
		return nil
	}
	var out []string
	if t := strings.TrimSpace(n.Text); t != "" {
		out = append(out, t)
	}
	switch n.Type {
	case "Summary":
		for _, k := range []string{"title", "big", "sub"} {
			if s := asString(n.Props[k]); s != "" {
				out = append(out, s)
			}
		}
	case "ListRow":
		for _, k := range []string{"title", "subtitle", "badge", "value"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
	case "Ring":
		for _, k := range []string{"label", "sublabel"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
	case "Table":
		table := ParseTable(n.Props)
		for _, column := range table.Columns {
			out = append(out, column.Label)
		}
		for _, row := range table.Rows {
			out = append(out, row.Cells...)
		}
		if len(table.Rows) == 0 && table.Empty != "" {
			out = append(out, table.Empty)
		}
	case "Input", "TextArea", "NumberInput", "Checkbox", "Slider", "Switch", "Stepper":
		for _, k := range []string{"label", "description"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
		if n.Type == "Stepper" {
			if rawVal, exists := n.Props["value"]; exists && rawVal != nil {
				valStr := strings.TrimSpace(asString(rawVal))
				if unit := strings.TrimSpace(asString(n.Props["unit"])); unit != "" && valStr != "" {
					valStr += " " + unit
				}
				if valStr != "" {
					out = append(out, valStr)
				}
			}
		}
	case "Chart":
		ch := controlmodel.ParseChart(n.Props)
		for _, sr := range ch.Series {
			if s := strings.TrimSpace(sr.Name); s != "" {
				out = append(out, s)
			}
		}
		if start, end := ch.AxisStartEnd(ch.ResolveActiveSeries(ch.ActiveSeries)); start != "" || end != "" {
			if start != "" {
				out = append(out, start)
			}
			if end != "" && end != start {
				out = append(out, end)
			}
		}
	case "Markdown":
		if s := strings.TrimSpace(asString(n.Props["text"])); s != "" {
			out = append(out, s)
		}
	case "RichText":
		if s := strings.TrimSpace(asString(n.Props["text"])); s != "" {
			out = append(out, s)
		}
		if spans, ok := n.Props["spans"].([]any); ok {
			var b strings.Builder
			for _, raw := range spans {
				switch sp := raw.(type) {
				case string:
					b.WriteString(sp)
				case map[string]any:
					b.WriteString(asString(sp["text"]))
				}
			}
			if s := strings.TrimSpace(b.String()); s != "" {
				out = append(out, s)
			}
		}
	case "Gallery":
		if items, ok := n.Props["items"].([]any); ok {
			for _, raw := range items {
				if m, ok := raw.(map[string]any); ok {
					for _, k := range []string{"title", "caption"} {
						if s := strings.TrimSpace(asString(m[k])); s != "" {
							out = append(out, s)
						}
					}
				}
			}
		}
	case "List", "CollectionView", "CardGrid", "CardRail":
		if n.Type == "CollectionView" {
			for _, k := range []string{"title", "subtitle"} {
				if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
					out = append(out, s)
				}
			}
		}
		items, _ := ParseCollectionItems(n.Props["items"])
		for _, it := range items {
			for _, s := range []string{it.Rank, it.Title, it.Subtitle, it.Description, it.Caption, it.Value, it.Unit, it.Delta, it.Trailing, it.Meta, it.Badge, it.Footer, it.OverlayTitle, it.OverlaySubtitle} {
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			}
			for _, tag := range it.Tags {
				if tag = strings.TrimSpace(tag); tag != "" {
					out = append(out, tag)
				}
			}
		}
		if len(items) == 0 {
			for _, k := range []string{"emptyTitle", "emptyText", "emptyDescription"} {
				if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
					out = append(out, s)
				}
			}
		}
	case "CategoryRail":
		cats, _ := ParseRailCategories(n.Props["categories"])
		seenGroups := map[string]bool{}
		for _, c := range cats {
			if c.Group != "" && !seenGroups[c.Group] {
				seenGroups[c.Group] = true
				out = append(out, c.Group)
			}
			for _, s := range []string{c.Label, c.Badge, c.Subtitle} {
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			}
		}
		secs, _ := ParseRailSections(n.Props["sections"])
		for _, sec := range secs {
			for _, s := range []string{sec.Title, sec.Subtitle, sec.Badge} {
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			}
		}
	case "KeyValue":
		rows, _ := ParseKeyValueItems(n.Props)
		for _, r := range rows {
			for _, s := range []string{r.Label, r.Value, r.Secondary, r.Description, r.Badge} {
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			}
		}
	case "EmptyState":
		for _, k := range []string{"title", "description", "subtitle", "actionLabel"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
	case "Video":
		for _, k := range []string{"title", "caption"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
	case "Segmented", "Select", "RadioGroup":
		for _, k := range []string{"label", "description", "placeholder"} {
			if s := strings.TrimSpace(asString(n.Props[k])); s != "" {
				out = append(out, s)
			}
		}
		options, _ := ParseChoiceOptions(n.Props["options"])
		for _, opt := range options {
			if opt.Label != "" {
				out = append(out, opt.Label)
			}
			if opt.Description != "" {
				out = append(out, opt.Description)
			}
		}
	}
	for _, ch := range n.Children {
		out = append(out, CollectTexts(ch)...)
	}
	return out
}
