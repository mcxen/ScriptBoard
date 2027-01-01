package engine

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"strings"
)

// TriggerAction describes one explicit, user-initiated side effect declared by a
// card button or menu entry. It never runs from render() or a timer.
type TriggerAction struct {
	Kind      string         // "fabric" or "command"
	Target    string         // component ID (may be resolved to declaring script) or command ID
	ScriptID  string         // optional store script ID hint for resolving params
	Operation string         // Fabric operation name
	Params    map[string]any // command param overrides or template params
	Input     map[string]any // Fabric operation input
}

var (
	actionParamPlaceholder       = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}|\{([a-zA-Z0-9_.-]+)\}`)
	actionParamDoublePlaceholder = regexp.MustCompile(`^\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}$`)
)

// HostFeatures advertises host capabilities to render(ctx) so packaged scripts
// can progressively enhance on newer clients and fall back on older releases.
func HostFeatures() map[string]bool {
	return map[string]bool{
		"triggerActions": true,
		"tileBoard":      true,
		"crypto":         true,
		"secureStorage":  true,
		"customSources":  true,
		"nativeQR":       true,
	}
}

// ParseTriggerAction parses "fabric:<component>/<operation>" and
// "command:<commandId>". Optional arguments for MenuEntry action strings can be
// appended after a '#' separator as JSON, e.g.:
//
//	fabric:mijia-home/setProperty#{"propName":"on","propValue":true}
func ParseTriggerAction(raw string, params, input map[string]any) (TriggerAction, bool) {
	raw, extra, _ := strings.Cut(raw, "#")
	raw = strings.TrimSpace(raw)
	ta := TriggerAction{Params: params, Input: input}
	switch {
	case strings.HasPrefix(raw, "fabric:"):
		target := strings.TrimSpace(strings.TrimPrefix(raw, "fabric:"))
		comp, op, ok := strings.Cut(target, "/")
		comp = strings.TrimSpace(comp)
		op = strings.TrimSpace(op)
		if !ok || !validActionToken(comp) || !validActionToken(op) {
			return TriggerAction{}, false
		}
		ta.Kind = "fabric"
		ta.Target = comp
		ta.Operation = op
	case strings.HasPrefix(raw, "command:"):
		id := strings.TrimSpace(strings.TrimPrefix(raw, "command:"))
		if !validActionToken(id) {
			return TriggerAction{}, false
		}
		ta.Kind = "command"
		ta.Target = id
	default:
		return TriggerAction{}, false
	}
	if strings.TrimSpace(extra) != "" {
		ta.Params = maps.Clone(params)
		if err := json.Unmarshal([]byte(extra), &ta.Params); err != nil || ta.Params == nil {
			return TriggerAction{}, false
		}
	}
	return ta, true
}

func validActionToken(s string) bool {
	if s == "" || strings.ContainsAny(s, "/\\@#") {
		return false
	}
	for _, r := range s {
		if r <= ' ' || r == ':' {
			return false
		}
	}
	return true
}

// ExpandActionParams substitutes {key} or {{key}} with values from vars and
// resolves param mappings like "targetDid" -> value stored in vars[targetDid].
// {key} is always substituted as a string; a whole-value {{key}} placeholder also
// parses bool/number values (e.g. "{{count}}" -> 5 or "{{enabled}}" -> true).
func (ta TriggerAction) Expand(vars map[string]string) TriggerAction {
	out := ta
	out.Params = expandMap(ta.Params, vars)
	if ta.Input != nil {
		out.Input = expandMap(ta.Input, vars)
	}
	return out
}

func expandMap(in map[string]any, vars map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = expandValue(v, vars)
	}
	return out
}

func expandValue(v any, vars map[string]string) any {
	switch val := v.(type) {
	case string:
		trimmed := strings.TrimSpace(val)
		if m := actionParamDoublePlaceholder.FindStringSubmatch(trimmed); m != nil {
			name := m[1]
			sv := lookupVar(vars, name)
			if parsed, ok := parseScalarJSON(sv); ok {
				return parsed
			}
			return sv
		}
		return actionParamPlaceholder.ReplaceAllStringFunc(val, func(token string) string {
			sub := actionParamPlaceholder.FindStringSubmatch(token)
			name := sub[1]
			if name == "" {
				name = sub[2]
			}
			return lookupVar(vars, name)
		})
	case map[string]any:
		return expandMap(val, vars)
	case []any:
		arr := make([]any, len(val))
		for i, item := range val {
			arr[i] = expandValue(item, vars)
		}
		return arr
	default:
		return v
	}
}

func lookupVar(vars map[string]string, name string) string {
	return vars[strings.TrimPrefix(name, "vars.")]
}

func parseScalarJSON(s string) (any, bool) {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil, false
	}
	var v any
	if err := json.Unmarshal([]byte(t), &v); err != nil {
		return nil, false
	}
	switch v.(type) {
	case bool, float64:
		return v, true
	default:
		return nil, false
	}
}

// IsTriggerAction reports whether an action string is a fabric or command action.
func IsTriggerAction(raw string) bool {
	_, ok := ParseTriggerAction(raw, nil, nil)
	return ok
}

// LockKey returns the fine-grained mutual-exclusion key for this trigger run.
func (ta TriggerAction) LockKey() string {
	if s, ok := ta.Params["lockKey"].(string); ok && strings.TrimSpace(s) != "" {
		return ta.Target + "." + ta.Operation + ":" + s
	}
	suffix := ""
	if did, ok := ta.Params["targetDid"]; ok && did != nil {
		suffix += fmt.Sprint(did)
	}
	if pn, ok := ta.Params["propName"]; ok && pn != nil {
		suffix += ":" + fmt.Sprint(pn)
	}
	if sid, ok := ta.Params["sceneId"]; ok && sid != nil && suffix == "" {
		suffix = fmt.Sprint(sid)
	}
	key := ta.Target + "." + ta.Operation
	if suffix == "" {
		return key
	}
	return key + ":" + suffix
}
