package bar

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SourceSpec describes a read-only JSON resource. Durations in the MCP
// manifest are explicitly labelled in nanoseconds (Go time.Duration).
type SourceSpec struct {
	Name         string        `json:"name"`
	URL          string        `json:"url"`
	Method       string        `json:"method"`
	Credential   string        `json:"credential,omitempty"`
	Timeout      time.Duration `json:"timeoutNs"`
	Cache        time.Duration `json:"cacheNs"`
	Refresh      time.Duration `json:"refreshNs"`
	Network      string        `json:"network"`
	Retries      int           `json:"retries"`
	StaleIfError bool          `json:"staleIfError"`
}

type xmlSources struct {
	Items []xmlSource `xml:"source"`
	Other []struct{}  `xml:",any"`
}

type xmlSource struct {
	Name         string     `xml:"name,attr"`
	URL          string     `xml:"url,attr"`
	Method       string     `xml:"method,attr"`
	Credential   string     `xml:"credential,attr"`
	Timeout      string     `xml:"timeout,attr"`
	Cache        string     `xml:"cache,attr"`
	Refresh      string     `xml:"refresh,attr"`
	Network      string     `xml:"network,attr"`
	Retries      string     `xml:"retries,attr"`
	StaleIfError string     `xml:"stale-if-error,attr"`
	Unknown      []xml.Attr `xml:",any,attr"`
	Body         string     `xml:",innerxml"`
}

var sourceName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]{0,63}$`)
var sourceInput = regexp.MustCompile(`\{\{inputs\.([a-zA-Z_][a-zA-Z0-9_-]*)\}\}`)

func (s SourceSpec) resolve(inputs map[string]string) string {
	return sourceInput.ReplaceAllStringFunc(s.URL, func(token string) string {
		return inputs[token[len("{{inputs."):len(token)-2]]
	})
}

func parseSources(groups []xmlSources, spec Spec) ([]SourceSpec, error) {
	if len(groups) == 0 {
		return nil, nil
	}
	if len(groups) != 1 || len(groups[0].Other) != 0 || len(groups[0].Items) < 1 || len(groups[0].Items) > 16 {
		return nil, fmt.Errorf("expected one <sources> with 1–16 <source> children")
	}
	inputs := MergeInputs(spec, nil)
	seen := map[string]bool{}
	var sources []SourceSpec
	for i, x := range groups[0].Items {
		s := SourceSpec{Name: strings.TrimSpace(x.Name), URL: strings.TrimSpace(x.URL), Method: strings.ToUpper(strings.TrimSpace(x.Method)),
			Credential: strings.TrimSpace(x.Credential), Network: strings.ToLower(strings.TrimSpace(x.Network)),
			Timeout: 15 * time.Second, Retries: 1, StaleIfError: true}
		if !sourceName.MatchString(s.Name) || seen[s.Name] || s.Name == "__proto__" || len(x.Unknown) > 0 || strings.TrimSpace(x.Body) != "" {
			return nil, fmt.Errorf("invalid <source> #%d: expected unique name, supported attributes and no children", i+1)
		}
		seen[s.Name] = true
		if s.Method == "" {
			s.Method = "GET"
		}
		if s.Network == "" {
			s.Network = "auto"
		}
		if s.Method != "GET" || (s.Network != "auto" && s.Network != "system" && s.Network != "direct") {
			return nil, fmt.Errorf("source %s: expected GET and network auto/system/direct", s.Name)
		}
		for _, field := range []struct {
			name, raw string
			dst       *time.Duration
			min, max  time.Duration
		}{
			{"timeout", x.Timeout, &s.Timeout, time.Millisecond, 2 * time.Minute},
			{"cache", x.Cache, &s.Cache, 0, 365 * 24 * time.Hour},
			{"refresh", x.Refresh, &s.Refresh, time.Second, 24 * time.Hour * 7},
		} {
			if field.raw == "" {
				continue
			}
			d, err := time.ParseDuration(strings.TrimSpace(field.raw))
			if err != nil || d < field.min || d > field.max || d%time.Millisecond != 0 {
				return nil, fmt.Errorf("source %s: invalid %s (expected %s..%s, millisecond precision)", s.Name, field.name, field.min, field.max)
			}
			*field.dst = d
		}
		if x.Retries != "" {
			n, err := strconv.Atoi(x.Retries)
			if err != nil || n < 0 || n > 2 {
				return nil, fmt.Errorf("source %s: retries must be 0..2", s.Name)
			}
			s.Retries = n
		}
		if x.StaleIfError != "" {
			b, ok := parseOptionalBool(x.StaleIfError)
			if !ok {
				return nil, fmt.Errorf("source %s: invalid stale-if-error", s.Name)
			}
			s.StaleIfError = b
		}
		if s.URL == "" || strings.ContainsAny(sourceInput.ReplaceAllString(s.URL, ""), "{}") || len(spec.Permissions) == 0 {
			return nil, fmt.Errorf("source %s: expected URL with declared inputs and network permission", s.Name)
		}
		complete := true
		for _, m := range sourceInput.FindAllStringSubmatch(s.URL, -1) {
			v, ok := inputs[m[1]]
			if !ok {
				return nil, fmt.Errorf("source %s: input %s not declared", s.Name, m[1])
			}
			if v == "" {
				complete = false
			}
		}
		raw := s.resolve(inputs)
		// Defer the origin check only if the authority itself needs input.
		// Empty path/query defaults cannot hide a forbidden literal host.
		_, authority, absolute := strings.Cut(s.URL, "://")
		if end := strings.IndexAny(authority, "/?#"); end >= 0 {
			authority = authority[:end]
		}
		checkOrigin := complete || !(strings.HasPrefix(s.URL, "{{") || absolute && strings.Contains(authority, "{{"))
		if checkOrigin {
			u, err := url.Parse(raw)
			if err != nil || u.User != nil || u.Fragment != "" || OriginAllowed(raw, spec.Permissions) != nil {
				return nil, fmt.Errorf("source %s: invalid URL or origin not permitted", s.Name)
			}
		}
		if s.Credential != "" {
			matches := 0
			for _, cs := range spec.Credentials {
				if cs.ID != s.Credential {
					continue
				}
				if cs.Validate() != nil || checkOrigin && !cs.MatchesURL(raw) {
					return nil, fmt.Errorf("source %s: invalid or mismatched credential", s.Name)
				}
				matches++
			}
			if matches != 1 {
				return nil, fmt.Errorf("source %s: expected one declared credential", s.Name)
			}
		}
		sources = append(sources, s)
	}
	return sources, nil
}

// SourceSchema is shared by MCP schema discovery and the .bar authoring guide.
func SourceSchema() map[string]any {
	return map[string]any{
		"element": "<sources><source ... /></sources>", "maxItems": 16,
		"required": []string{"name", "url"}, "namePattern": sourceName.String(),
		"url":    "HTTP(S) URL with {{inputs.name}}; network permission required",
		"method": []string{"GET"}, "credential": "declared credential ID",
		"network": []string{"auto", "system", "direct"}, "timeout": "1ms..2m (default 15s)",
		"cache": "0..8760h (default 0)", "refresh": "1s..168h (default bar cadence)",
		"retries": "0..2 (default 1)", "stale-if-error": "boolean (default true)",
		"api": "$metrix.sources[name]", "properties": []string{"data", "loading", "refreshing", "error", "fetchedAt", "stale", "cached", "refresh", "login"},
	}
}
