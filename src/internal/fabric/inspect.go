package fabric

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// EvaluatedMetric is one rendered KPI slot for the Data Fabric middle stage.
type EvaluatedMetric struct {
	Label string
	Value string
	Tone  string // default | success | warning | danger | accent
}

// EvaluatedItem is one filterable cached entry row for the Data Fabric middle stage.
type EvaluatedItem struct {
	Title    string
	Subtitle string
	Badge    string
	Tone     string
	Value    string
	Meta     string
	RawJSON  string

	raw               any
	rawJSONReady      bool
	detailFields      []InspectField
	detailFieldsReady bool
}

// HasRaw reports whether the item carries underlying data that can be expanded.
func (item EvaluatedItem) HasRaw() bool {
	return item.raw != nil || item.RawJSON != ""
}

// PrettyJSON lazily formats and memoizes the truncated pretty JSON preview for
// this item, avoiding upfront serialization for items that are never expanded.
func (item *EvaluatedItem) PrettyJSON() string {
	if item == nil {
		return ""
	}
	if !item.rawJSONReady {
		if item.RawJSON == "" && item.raw != nil {
			item.RawJSON = formatCompactPrettyJSON(item.raw, 2000)
		}
		item.rawJSONReady = true
	}
	return item.RawJSON
}

// CachedDetailFields lazily computes and memoizes DetailFields on the item.
func (item *EvaluatedItem) CachedDetailFields() []InspectField {
	if item == nil {
		return nil
	}
	if !item.detailFieldsReady {
		item.detailFields = item.DetailFields()
		item.detailFieldsReady = true
	}
	return item.detailFields
}

type InspectField struct {
	Name, Value string
}

func (item EvaluatedItem) DetailFields() []InspectField {
	object, ok := item.raw.(map[string]any)
	if !ok || len(object) == 0 {
		return nil
	}
	fields := make([]InspectField, 0, len(object))
	for name, value := range object {
		text, plain := value.(string)
		if !plain {
			text = formatCompactPrettyJSON(value, 4000)
		}
		if text == "" {
			text = "—"
		}
		fields = append(fields, InspectField{Name: name, Value: text})
	}
	sort.Slice(fields, func(first, second int) bool {
		return fields[first].Name < fields[second].Name
	})
	return fields
}

// InspectView is the host-rendered projection of any operation payload, built
// either from a declarative OperationSpec.Inspect or zero-config auto-inference.
type InspectView struct {
	DefaultView string // items | table | json
	Metrics     []EvaluatedMetric
	Items       []EvaluatedItem
	TotalItems  int
	Columns     []string
	Rows        [][]string
	RawJSON     string

	payload          any
	rawJSONReady     bool
	usesRelativeTime bool
}

// PrettyJSON lazily formats and memoizes the truncated pretty JSON preview of
// the full payload, avoiding upfront MarshalIndent when JSON view is not shown.
func (v *InspectView) PrettyJSON() string {
	if v == nil {
		return ""
	}
	if !v.rawJSONReady {
		if v.RawJSON == "" && v.payload != nil {
			v.RawJSON = formatCompactPrettyJSON(v.payload, 16000)
		}
		v.rawJSONReady = true
	}
	return v.RawJSON
}

// InspectCache memoizes a projected InspectView across UI frames while the
// data version (trace/fetchedAt/spec/payload presence) and filter query remain
// unchanged. Lazily computed PrettyJSON previews on the view and its expanded
// items are also retained across frames.
type InspectCache struct {
	valid       bool
	spec        *InspectSpec
	version     string
	fetchedAt   time.Time
	hasPayload  bool
	filterQuery string
	nowSec      int64
	view        InspectView
}

// Get returns a pointer to the memoized InspectView, rebuilding it only when
// the data version, spec, filter query, or (when relative-time metrics are
// present) the current second changes.
func (c *InspectCache) Get(spec *InspectSpec, payload any, version string, fetchedAt time.Time, filterQuery string, now time.Time) *InspectView {
	if now.IsZero() {
		now = time.Now()
	}
	hasPayload := payload != nil
	nowSec := now.Unix()
	if c.valid &&
		c.spec == spec &&
		c.version == version &&
		c.fetchedAt.Equal(fetchedAt) &&
		c.hasPayload == hasPayload &&
		c.filterQuery == filterQuery &&
		(!c.view.usesRelativeTime || c.nowSec == nowSec) {
		return &c.view
	}
	c.view = BuildInspectView(spec, payload, filterQuery, now)
	c.valid = true
	c.spec = spec
	c.version = version
	c.fetchedAt = fetchedAt
	c.hasPayload = hasPayload
	c.filterQuery = filterQuery
	c.nowSec = nowSec
	return &c.view
}

// Invalidate clears any cached projection.
func (c *InspectCache) Invalidate() {
	*c = InspectCache{}
}

// BuildInspectView projects payload using spec (or zero-config inference when
// spec is nil), applying local case-insensitive filterQuery across items/rows.
// Payload and per-item pretty JSON strings are serialized lazily via PrettyJSON.
func BuildInspectView(spec *InspectSpec, payload any, filterQuery string, now time.Time) InspectView {
	if now.IsZero() {
		now = time.Now()
	}
	out := InspectView{
		DefaultView: "items",
		payload:     payload,
	}
	if payload == nil {
		return out
	}

	if spec != nil {
		if v := strings.ToLower(strings.TrimSpace(spec.DefaultView)); v == "items" || v == "table" || v == "json" {
			out.DefaultView = v
		}
		for _, m := range spec.Metrics {
			if len(out.Metrics) >= 4 {
				break
			}
			if strings.EqualFold(strings.TrimSpace(m.Format), "relative") {
				out.usesRelativeTime = true
			}
			rawVal, ok := resolvePath(payload, m.Path)
			valStr := "--"
			if ok {
				valStr = formatInspectValue(rawVal, m.Format, m.Unit, now)
			}
			tone := strings.ToLower(strings.TrimSpace(m.Tone))
			if tone == "" {
				tone = "default"
			}
			out.Metrics = append(out.Metrics, EvaluatedMetric{
				Label: m.Label,
				Value: valStr,
				Tone:  tone,
			})
		}
		if spec.Items != nil {
			arr := extractSlice(payload, spec.Items.Path)
			out.TotalItems = len(arr)
			items, cols, rows := projectDeclaredItems(spec.Items, spec.FilterFields, arr, filterQuery, now)
			out.Items = items
			out.Columns = cols
			out.Rows = rows
		}
	}

	// Zero-config fallback when no explicit inspect metrics/items were declared.
	if len(out.Metrics) == 0 && (spec == nil || len(spec.Metrics) == 0) {
		out.Metrics = inferMetrics(payload, now)
	}
	if out.TotalItems == 0 && (spec == nil || spec.Items == nil) {
		arr := inferPrimarySlice(payload)
		if len(arr) > 0 {
			out.TotalItems = len(arr)
			items, cols, rows := projectInferredItems(arr, filterQuery, now)
			out.Items = items
			out.Columns = cols
			out.Rows = rows
		}
	}
	if out.TotalItems == 0 && spec == nil {
		out.DefaultView = "json"
	}
	return out
}

func projectDeclaredItems(cfg *InspectItems, filterFields []string, arr []any, query string, now time.Time) ([]EvaluatedItem, []string, [][]string) {
	q := strings.ToLower(strings.TrimSpace(query))
	var cols []string
	if len(cfg.Columns) > 0 {
		for _, c := range cfg.Columns {
			cols = append(cols, c.Label)
		}
	} else {
		if cfg.Title != "" {
			cols = append(cols, humanizeFieldName(cfg.Title))
		}
		if cfg.Subtitle != "" {
			cols = append(cols, humanizeFieldName(cfg.Subtitle))
		}
		if cfg.Badge != "" {
			cols = append(cols, humanizeFieldName(cfg.Badge))
		}
		if cfg.Value != "" {
			cols = append(cols, humanizeFieldName(cfg.Value))
		}
		if cfg.Meta != "" {
			cols = append(cols, humanizeFieldName(cfg.Meta))
		}
	}

	items := make([]EvaluatedItem, 0, len(arr))
	rows := make([][]string, 0, len(arr))
	for idx, elem := range arr {
		title := pathString(elem, cfg.Title, now)
		if title == "" {
			title = fmt.Sprintf("#%d", idx+1)
		}
		sub := pathString(elem, cfg.Subtitle, now)
		badge := pathString(elem, cfg.Badge, now)
		val := pathString(elem, cfg.Value, now)
		meta := pathString(elem, cfg.Meta, now)
		if q != "" && !matchesFilter(elem, filterFields, q, title, sub, badge, val, meta) {
			continue
		}
		tone := lookupTone(cfg.ToneMap, badge)
		items = append(items, EvaluatedItem{
			Title:    title,
			Subtitle: sub,
			Badge:    badge,
			Tone:     tone,
			Value:    val,
			Meta:     meta,
			raw:      elem,
		})
		if len(cfg.Columns) > 0 {
			row := make([]string, len(cfg.Columns))
			for i, c := range cfg.Columns {
				row[i] = pathString(elem, c.Path, now)
			}
			rows = append(rows, row)
		} else {
			var row []string
			if cfg.Title != "" {
				row = append(row, title)
			}
			if cfg.Subtitle != "" {
				row = append(row, sub)
			}
			if cfg.Badge != "" {
				row = append(row, badge)
			}
			if cfg.Value != "" {
				row = append(row, val)
			}
			if cfg.Meta != "" {
				row = append(row, meta)
			}
			if len(row) > 0 {
				rows = append(rows, row)
			}
		}
	}
	return items, cols, rows
}

func projectInferredItems(arr []any, query string, now time.Time) ([]EvaluatedItem, []string, [][]string) {
	q := strings.ToLower(strings.TrimSpace(query))
	colKeys := inferColumnKeys(arr)
	cols := make([]string, len(colKeys))
	for i, k := range colKeys {
		cols[i] = humanizeFieldName(k)
	}
	items := make([]EvaluatedItem, 0, len(arr))
	rows := make([][]string, 0, len(arr))
	for idx, elem := range arr {
		title, sub, badge, val := inferItemFields(elem, idx)
		if q != "" && !matchesFilter(elem, nil, q, title, sub, badge, val, "") {
			continue
		}
		tone := inferBadgeTone(badge)
		items = append(items, EvaluatedItem{
			Title:    title,
			Subtitle: sub,
			Badge:    badge,
			Tone:     tone,
			Value:    val,
			raw:      elem,
		})
		if len(colKeys) > 0 {
			row := make([]string, len(colKeys))
			for i, k := range colKeys {
				row[i] = pathString(elem, k, now)
			}
			rows = append(rows, row)
		}
	}
	return items, cols, rows
}

func inferMetrics(payload any, now time.Time) []EvaluatedMetric {
	m, ok := payload.(map[string]any)
	if !ok {
		if arr, isArr := payload.([]any); isArr {
			return []EvaluatedMetric{{Label: "Items", Value: strconv.Itoa(len(arr)), Tone: "default"}}
		}
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []EvaluatedMetric
	// Prefer numeric scalars first for cleaner KPI bands.
	for _, k := range keys {
		if len(out) >= 4 {
			break
		}
		v := m[k]
		if _, ok := inspectFloat(v); ok && !strings.EqualFold(k, "time") && !strings.EqualFold(k, "timestamp") {
			out = append(out, EvaluatedMetric{
				Label: humanizeFieldName(k),
				Value: formatInspectValue(v, "number", "", now),
				Tone:  "default",
			})
		}
	}
	if len(out) < 4 {
		for _, k := range keys {
			if len(out) >= 4 {
				break
			}
			v := m[k]
			switch t := v.(type) {
			case string:
				if t != "" && len(t) <= 32 && !strings.HasPrefix(t, "http://") && !strings.HasPrefix(t, "https://") {
					out = append(out, EvaluatedMetric{Label: humanizeFieldName(k), Value: t, Tone: "default"})
				}
			case bool:
				out = append(out, EvaluatedMetric{Label: humanizeFieldName(k), Value: strconv.FormatBool(t), Tone: "default"})
			}
		}
	}
	return out
}

func inferPrimarySlice(payload any) []any {
	if arr, ok := payload.([]any); ok {
		return arr
	}
	m, ok := payload.(map[string]any)
	if !ok {
		return nil
	}
	preferred := []string{"items", "issues", "records", "entries", "models", "groups", "devices", "rows", "list", "results", "data"}
	for _, k := range preferred {
		if arr, ok := m[k].([]any); ok && len(arr) > 0 {
			return arr
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if arr, ok := m[k].([]any); ok && len(arr) > 0 {
			return arr
		}
	}
	return nil
}

func inferColumnKeys(arr []any) []string {
	for _, elem := range arr {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		var keys []string
		for k, v := range m {
			switch v.(type) {
			case string, float64, int, int64, bool, json.Number:
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		if len(keys) > 5 {
			keys = keys[:5]
		}
		return keys
	}
	return nil
}

func inferItemFields(elem any, idx int) (title, sub, badge, val string) {
	m, ok := elem.(map[string]any)
	if !ok {
		return scalarToString(elem), "", "", ""
	}
	titleKey := firstPresentKey(m, "name", "title", "domain", "id", "key", "label", "host")
	subKey := firstPresentKey(m, "subtitle", "groupName", "description", "summary", "provider", "url", "endpoint", "groupId")
	badgeKey := firstPresentKey(m, "status", "state", "level", "kind", "type", "severity")
	valKey := firstPresentKey(m, "value", "used", "count", "remaining", "latencyMs", "price", "score", "total")
	if titleKey != "" {
		title = scalarToString(m[titleKey])
	}
	if title == "" {
		title = fmt.Sprintf("#%d", idx+1)
	}
	if subKey != "" && subKey != titleKey {
		sub = scalarToString(m[subKey])
	}
	if badgeKey != "" && badgeKey != titleKey {
		badge = scalarToString(m[badgeKey])
	}
	if valKey != "" && valKey != titleKey {
		val = scalarToString(m[valKey])
	}
	return title, sub, badge, val
}

func firstPresentKey(m map[string]any, candidates ...string) string {
	for _, c := range candidates {
		if v, ok := m[c]; ok && v != nil {
			if s := scalarToString(v); s != "" {
				return c
			}
		}
	}
	return ""
}

func extractSlice(root any, path string) []any {
	p := strings.TrimSpace(path)
	if p == "" || p == "." || p == "$" {
		if arr, ok := root.([]any); ok {
			return arr
		}
		return nil
	}
	val, ok := resolvePath(root, p)
	if !ok {
		return nil
	}
	if arr, ok := val.([]any); ok {
		return arr
	}
	return nil
}

func resolvePath(root any, path string) (any, bool) {
	p := strings.TrimSpace(path)
	if p == "" {
		return nil, false
	}
	if p == "." || p == "$" {
		return root, true
	}
	cur := root
	for {
		part, rest, hasDot := strings.Cut(p, ".")
		if cur == nil {
			return nil, false
		}
		switch t := cur.(type) {
		case map[string]any:
			next, ok := t[part]
			if !ok {
				return nil, false
			}
			cur = next
		case []any:
			if part == "length" || part == "len" || part == "count" {
				return len(t), true
			}
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(t) {
				return nil, false
			}
			cur = t[idx]
		default:
			return nil, false
		}
		if !hasDot {
			break
		}
		p = rest
	}
	return cur, true
}

func pathString(root any, path string, now time.Time) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	v, ok := resolvePath(root, path)
	if !ok || v == nil {
		return ""
	}
	if arr, isArr := v.([]any); isArr {
		return strconv.Itoa(len(arr))
	}
	return formatInspectValue(v, "", "", now)
}

func matchesFilter(elem any, fields []string, q string, extras ...string) bool {
	if q == "" {
		return true
	}
	if len(fields) > 0 {
		for _, f := range fields {
			if v, ok := resolvePath(elem, f); ok {
				if strings.Contains(strings.ToLower(scalarToString(v)), q) {
					return true
				}
			}
		}
	}
	for _, s := range extras {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	if len(fields) == 0 {
		if m, ok := elem.(map[string]any); ok {
			for _, v := range m {
				if strings.Contains(strings.ToLower(scalarToString(v)), q) {
					return true
				}
			}
		}
	}
	return false
}

func lookupTone(toneMap map[string]string, badge string) string {
	b := strings.TrimSpace(badge)
	if b == "" {
		return "default"
	}
	if len(toneMap) > 0 {
		if t, ok := toneMap[b]; ok {
			return strings.ToLower(strings.TrimSpace(t))
		}
		for k, v := range toneMap {
			if strings.EqualFold(k, b) {
				return strings.ToLower(strings.TrimSpace(v))
			}
		}
	}
	return inferBadgeTone(b)
}

func inferBadgeTone(badge string) string {
	switch strings.ToUpper(strings.TrimSpace(badge)) {
	case "UP", "OK", "READY", "HEALTHY", "ACTIVE", "ONLINE", "SUCCESS", "TRUE":
		return "success"
	case "DEGRADED", "WARN", "WARNING", "STALE", "PENDING":
		return "warning"
	case "DOWN", "TIMEOUT", "ERROR", "FAILED", "OFFLINE", "EXPIRED", "DANGER", "CRITICAL":
		return "danger"
	case "PROTECTED", "CACHED", "INFO":
		return "accent"
	default:
		return "muted"
	}
}

func formatInspectValue(v any, format, unit string, now time.Time) string {
	if v == nil {
		return "--"
	}
	fmtMode := strings.ToLower(strings.TrimSpace(format))
	switch fmtMode {
	case "percent":
		if f, ok := inspectFloat(v); ok {
			if f >= 0 && f <= 1 {
				f *= 100
			}
			return fmt.Sprintf("%.0f%%", math.Round(f))
		}
	case "bytes":
		if f, ok := inspectFloat(v); ok {
			return formatBytes(f)
		}
	case "relative":
		if ts, ok := asTime(v); ok {
			return formatRelativeShort(ts, now)
		}
	case "number":
		if f, ok := inspectFloat(v); ok {
			s := formatCompactNumber(f)
			if unit != "" {
				return s + " " + unit
			}
			return s
		}
	}
	if f, ok := inspectFloat(v); ok {
		s := formatCompactNumber(f)
		if unit != "" {
			return s + " " + unit
		}
		return s
	}
	s := scalarToString(v)
	if unit != "" && s != "" {
		return s + " " + unit
	}
	return s
}

func inspectFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, !math.IsNaN(t) && !math.IsInf(t, 0)
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func asTime(v any) (time.Time, bool) {
	switch t := v.(type) {
	case string:
		if ts, err := time.Parse(time.RFC3339, t); err == nil {
			return ts, true
		}
	case float64:
		if t > 1e12 {
			return time.UnixMilli(int64(t)), true
		}
		if t > 1e9 {
			return time.Unix(int64(t), 0), true
		}
	case int64:
		if t > 1e12 {
			return time.UnixMilli(t), true
		}
		if t > 1e9 {
			return time.Unix(t, 0), true
		}
	}
	return time.Time{}, false
}

func formatCompactNumber(f float64) string {
	abs := math.Abs(f)
	if abs >= 1_000_000 {
		return fmt.Sprintf("%.2fM", f/1_000_000)
	}
	if abs >= 10_000 {
		return fmt.Sprintf("%.1fK", f/1_000)
	}
	if math.Abs(f-math.Round(f)) < 1e-6 {
		return strconv.FormatInt(int64(math.Round(f)), 10)
	}
	return fmt.Sprintf("%.2f", f)
}

func formatBytes(f float64) string {
	switch {
	case f >= 1<<30:
		return fmt.Sprintf("%.1f GB", f/(1<<30))
	case f >= 1<<20:
		return fmt.Sprintf("%.1f MB", f/(1<<20))
	case f >= 1<<10:
		return fmt.Sprintf("%.1f KB", f/(1<<10))
	default:
		return fmt.Sprintf("%.0f B", f)
	}
}

func formatRelativeShort(ts, now time.Time) string {
	d := now.Sub(ts)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func scalarToString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64, float32, int, int64, json.Number:
		if f, ok := inspectFloat(t); ok {
			return formatCompactNumber(f)
		}
		return fmt.Sprint(t)
	case []any:
		return fmt.Sprintf("[%d]", len(t))
	case map[string]any:
		return fmt.Sprintf("{%d}", len(t))
	default:
		return fmt.Sprint(t)
	}
}

func humanizeFieldName(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.LastIndexByte(s, '.'); idx >= 0 && idx+1 < len(s) {
		s = s[idx+1:]
	}
	return s
}

func formatCompactPrettyJSON(v any, maxBytes int) string {
	if v == nil {
		return ""
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprint(v)
	}
	if maxBytes > 0 && len(b) > maxBytes {
		for maxBytes > 0 && !utf8.RuneStart(b[maxBytes]) {
			maxBytes--
		}
		return string(b[:maxBytes]) + "\n… (truncated)"
	}
	return string(b)
}
