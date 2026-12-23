package fabric

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ParsePipelineDoc parses either JSON or YAML into a PipelineSpec without
// requiring external YAML libraries.
func ParsePipelineDoc(raw []byte) (PipelineSpec, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return PipelineSpec{}, errors.New("empty pipeline definition")
	}
	var root map[string]any
	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal([]byte(trimmed), &root); err != nil {
			return PipelineSpec{}, fmt.Errorf("parse pipeline JSON: %w", err)
		}
	} else {
		val, err := parseYAML(trimmed)
		if err != nil {
			return PipelineSpec{}, fmt.Errorf("parse pipeline YAML: %w", err)
		}
		m, ok := val.(map[string]any)
		if !ok {
			return PipelineSpec{}, errors.New("pipeline YAML root must be a mapping")
		}
		root = m
	}
	return decodePipelineSpec(root)
}

func decodePipelineSpec(root map[string]any) (PipelineSpec, error) {
	var spec PipelineSpec
	spec.ID = strings.TrimSpace(asString(root["id"]))
	if spec.ID == "" {
		return spec, errors.New("pipeline missing required field: id")
	}
	spec.Version = asInt(root["version"], 1)
	spec.Description = strings.TrimSpace(asString(root["description"]))
	spec.Timeout = strings.TrimSpace(asString(root["timeout"]))
	spec.InputSchema = strings.TrimSpace(asString(root["inputSchema"]))
	spec.OutputSchema = strings.TrimSpace(asString(root["outputSchema"]))
	spec.Output = root["output"]

	rawSteps, ok := root["steps"].([]any)
	if !ok || len(rawSteps) == 0 {
		return spec, errors.New("pipeline must declare at least one step")
	}
	spec.Steps = make([]PipelineStep, 0, len(rawSteps))
	seen := map[string]bool{}
	for i, item := range rawSteps {
		m, ok := item.(map[string]any)
		if !ok {
			return spec, fmt.Errorf("step %d must be an object", i)
		}
		step := PipelineStep{
			ID:       strings.TrimSpace(asString(m["id"])),
			Use:      strings.TrimSpace(asString(m["use"])),
			When:     strings.TrimSpace(asString(m["when"])),
			Cache:    strings.TrimSpace(asString(m["cache"])),
			Timeout:  strings.TrimSpace(asString(m["timeout"])),
			Fallback: strings.TrimSpace(asString(m["fallback"])),
			Parallel: asBool(m["parallel"]),
			Input:    m["input"],
		}
		if step.ID == "" {
			return spec, fmt.Errorf("step %d missing id", i)
		}
		if seen[step.ID] {
			return spec, fmt.Errorf("duplicate step id %q", step.ID)
		}
		seen[step.ID] = true
		if step.Use == "" {
			return spec, fmt.Errorf("step %q missing use", step.ID)
		}
		// Collect additional step-level fields (e.g. fields, model, rules, headers)
		// into step.Params so pipeline definitions stay concise and expressive.
		for k, v := range m {
			switch k {
			case "id", "use", "when", "cache", "timeout", "fallback", "parallel", "input":
				continue
			case "params":
				if pm, ok := v.(map[string]any); ok {
					if step.Params == nil {
						step.Params = map[string]any{}
					}
					for pk, pv := range pm {
						step.Params[pk] = pv
					}
				}
			default:
				if step.Params == nil {
					step.Params = map[string]any{}
				}
				step.Params[k] = v
			}
		}
		spec.Steps = append(spec.Steps, step)
	}
	if spec.Output == nil && len(spec.Steps) > 0 {
		spec.Output = "${" + spec.Steps[len(spec.Steps)-1].ID + "}"
	}
	return spec, nil
}

type yamlLine struct {
	indent int
	text   string
	lineNo int
}

func parseYAML(src string) (any, error) {
	rawLines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	lines := make([]yamlLine, 0, len(rawLines))
	for i, raw := range rawLines {
		cleaned := stripYAMLComment(raw)
		if strings.TrimSpace(cleaned) == "" {
			continue
		}
		if strings.TrimSpace(cleaned) == "---" || strings.TrimSpace(cleaned) == "..." {
			continue
		}
		indent := 0
		for indent < len(cleaned) && cleaned[indent] == ' ' {
			indent++
		}
		if indent < len(cleaned) && cleaned[indent] == '\t' {
			return nil, fmt.Errorf("line %d: tabs are not supported for YAML indentation", i+1)
		}
		lines = append(lines, yamlLine{
			indent: indent,
			text:   strings.TrimSpace(cleaned[indent:]),
			lineNo: i + 1,
		})
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	val, _, err := parseYAMLBlock(lines, 0, lines[0].indent)
	return val, err
}

func stripYAMLComment(line string) string {
	var inSingle, inDouble bool
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble && ch == '\\' {
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if ch == '#' && !inSingle && !inDouble {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return strings.TrimRight(line[:i], " \t")
			}
		}
	}
	return strings.TrimRight(line, " \t")
}

func parseYAMLBlock(lines []yamlLine, pos, indent int) (any, int, error) {
	if pos >= len(lines) {
		return nil, pos, nil
	}
	if isYAMLSeqItem(lines[pos].text) {
		return parseYAMLSeq(lines, pos, indent)
	}
	return parseYAMLMap(lines, pos, indent)
}

func isYAMLSeqItem(text string) bool {
	return text == "-" || strings.HasPrefix(text, "- ")
}

func parseYAMLSeq(lines []yamlLine, pos, indent int) ([]any, int, error) {
	var out []any
	for pos < len(lines) {
		ln := lines[pos]
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			return nil, pos, fmt.Errorf("line %d: unexpected indentation in sequence", ln.lineNo)
		}
		if !isYAMLSeqItem(ln.text) {
			break
		}
		rest := strings.TrimSpace(strings.TrimPrefix(ln.text, "-"))
		itemIndent := ln.indent + 2
		pos++
		if rest == "" {
			if pos < len(lines) && lines[pos].indent > indent {
				val, next, err := parseYAMLBlock(lines, pos, lines[pos].indent)
				if err != nil {
					return nil, pos, err
				}
				out = append(out, val)
				pos = next
			} else {
				out = append(out, nil)
			}
			continue
		}
		// Inline mapping item starting on the same line as "- key: val"
		if k, v, ok := splitYAMLKeyVal(rest); ok {
			itemMap := map[string]any{}
			if v == "" {
				if pos < len(lines) && lines[pos].indent > itemIndent {
					nested, next, err := parseYAMLBlock(lines, pos, lines[pos].indent)
					if err != nil {
						return nil, pos, err
					}
					itemMap[k] = nested
					pos = next
				} else {
					itemMap[k] = nil
				}
			} else {
				parsed, err := parseYAMLScalarOrFlow(v)
				if err != nil {
					return nil, ln.lineNo, fmt.Errorf("line %d: %w", ln.lineNo, err)
				}
				itemMap[k] = parsed
			}
			if pos < len(lines) && lines[pos].indent >= itemIndent {
				more, next, err := parseYAMLMap(lines, pos, lines[pos].indent)
				if err != nil {
					return nil, pos, err
				}
				for mk, mv := range more {
					itemMap[mk] = mv
				}
				pos = next
			}
			out = append(out, itemMap)
			continue
		}
		parsed, err := parseYAMLScalarOrFlow(rest)
		if err != nil {
			return nil, ln.lineNo, fmt.Errorf("line %d: %w", ln.lineNo, err)
		}
		out = append(out, parsed)
	}
	return out, pos, nil
}

func parseYAMLMap(lines []yamlLine, pos, indent int) (map[string]any, int, error) {
	out := map[string]any{}
	for pos < len(lines) {
		ln := lines[pos]
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			return nil, pos, fmt.Errorf("line %d: unexpected indentation in mapping", ln.lineNo)
		}
		if isYAMLSeqItem(ln.text) {
			break
		}
		k, v, ok := splitYAMLKeyVal(ln.text)
		if !ok {
			return nil, pos, fmt.Errorf("line %d: expected key: value, got %q", ln.lineNo, ln.text)
		}
		pos++
		if v == "" {
			if pos < len(lines) && lines[pos].indent > indent {
				val, next, err := parseYAMLBlock(lines, pos, lines[pos].indent)
				if err != nil {
					return nil, pos, err
				}
				out[k] = val
				pos = next
			} else {
				out[k] = nil
			}
			continue
		}
		if v == "|" || v == ">" {
			var block []string
			blockIndent := -1
			for pos < len(lines) && lines[pos].indent > indent {
				if blockIndent < 0 {
					blockIndent = lines[pos].indent
				}
				prefix := ""
				if lines[pos].indent > blockIndent {
					prefix = strings.Repeat(" ", lines[pos].indent-blockIndent)
				}
				block = append(block, prefix+lines[pos].text)
				pos++
			}
			sep := "\n"
			if v == ">" {
				sep = " "
			}
			out[k] = strings.Join(block, sep)
			continue
		}
		val, err := parseYAMLScalarOrFlow(v)
		if err != nil {
			return nil, pos, fmt.Errorf("line %d: %w", ln.lineNo, err)
		}
		out[k] = val
	}
	return out, pos, nil
}

func splitYAMLKeyVal(text string) (key, val string, ok bool) {
	var inSingle, inDouble bool
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if ch == ':' && !inSingle && !inDouble {
			if i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t' {
				k := strings.TrimSpace(text[:i])
				k = unquoteYAML(k)
				v := strings.TrimSpace(text[i+1:])
				return k, v, k != ""
			}
		}
	}
	return "", "", false
}

func parseYAMLScalarOrFlow(text string) (any, error) {
	text = strings.TrimSpace(text)
	if text == "" || text == "null" || text == "~" {
		return nil, nil
	}
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		inner := strings.TrimSpace(text[1 : len(text)-1])
		if inner == "" {
			return []any{}, nil
		}
		parts := splitFlowCSV(inner)
		out := make([]any, 0, len(parts))
		for _, p := range parts {
			v, err := parseYAMLScalarOrFlow(p)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	if strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") {
		var m map[string]any
		if err := json.Unmarshal([]byte(text), &m); err == nil {
			return m, nil
		}
		inner := strings.TrimSpace(text[1 : len(text)-1])
		if inner == "" {
			return map[string]any{}, nil
		}
		parts := splitFlowCSV(inner)
		out := map[string]any{}
		for _, p := range parts {
			k, v, ok := splitYAMLKeyVal(strings.TrimSpace(p))
			if !ok {
				return nil, fmt.Errorf("invalid flow mapping entry %q", p)
			}
			pv, err := parseYAMLScalarOrFlow(v)
			if err != nil {
				return nil, err
			}
			out[k] = pv
		}
		return out, nil
	}
	if (strings.HasPrefix(text, `"`) && strings.HasSuffix(text, `"`)) ||
		(strings.HasPrefix(text, `'`) && strings.HasSuffix(text, `'`)) {
		return unquoteYAML(text), nil
	}
	switch text {
	case "true", "True", "TRUE":
		return true, nil
	case "false", "False", "FALSE":
		return false, nil
	}
	if iv, err := strconv.ParseInt(text, 10, 64); err == nil {
		return iv, nil
	}
	if fv, err := strconv.ParseFloat(text, 64); err == nil {
		return fv, nil
	}
	return text, nil
}

func splitFlowCSV(s string) []string {
	var parts []string
	var cur strings.Builder
	var inSingle, inDouble bool
	depth := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble {
			switch ch {
			case '[', '{':
				depth++
			case ']', '}':
				if depth > 0 {
					depth--
				}
			case ',':
				if depth == 0 {
					parts = append(parts, strings.TrimSpace(cur.String()))
					cur.Reset()
					continue
				}
			}
		}
		cur.WriteByte(ch)
	}
	if rem := strings.TrimSpace(cur.String()); rem != "" {
		parts = append(parts, rem)
	}
	return parts
}

func unquoteYAML(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}

func asInt(v any, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return n
		}
	}
	return def
}

func asBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		b, _ := strconv.ParseBool(strings.TrimSpace(t))
		return b
	}
	return false
}
