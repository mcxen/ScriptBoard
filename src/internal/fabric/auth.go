package fabric

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	"scriptboard/src/internal/store"
)

const (
	ScopeAll           = "*"
	ScopeDataRead      = "data:read"
	ScopeDataWrite     = "data:write"
	ScopePipelineRun   = "pipeline:run"
	ScopeAdapterAll    = "adapter:*"
	ScopeAdapterPrefix = "adapter:"
)

// Principal represents an authenticated Data Fabric caller with its granted
// scopes and component+operation allowlist.
type Principal struct {
	ID         string
	Name       string
	Scopes     []string
	AllowOps   []string
	AllowWrite bool
	IsPrimary  bool
}

// AllowsScope reports whether the caller holds the requested scope.
func (p Principal) AllowsScope(scope string) bool {
	if len(p.Scopes) == 0 {
		return p.IsPrimary
	}
	for _, s := range p.Scopes {
		s = strings.TrimSpace(s)
		if s == ScopeAll || strings.EqualFold(s, scope) {
			return true
		}
		// data:write implies data:read
		if scope == ScopeDataRead && strings.EqualFold(s, ScopeDataWrite) {
			return true
		}
	}
	return false
}

// AllowsOperation reports whether the caller is authorized to invoke the given
// component + operation (and write flag).
func (p Principal) AllowsOperation(component, operation, version string, isWrite bool) bool {
	if isWrite && !p.AllowWrite && !p.AllowsScope(ScopeDataWrite) {
		return false
	}
	if len(p.AllowOps) == 0 {
		return p.IsPrimary
	}
	targets := []string{
		component + "." + operation,
		CanonicalRef(component, operation, version),
		component + "/" + operation,
	}
	for _, pat := range p.AllowOps {
		for _, target := range targets {
			if matchPattern(pat, target) {
				return true
			}
		}
	}
	return false
}

// AllowsPipeline reports whether the caller is authorized to run pipelineID.
func (p Principal) AllowsPipeline(pipelineID string) bool {
	if !p.AllowsScope(ScopePipelineRun) && !p.AllowsScope(ScopeAdapterAll) {
		return false
	}
	if len(p.AllowOps) == 0 {
		return p.IsPrimary
	}
	for _, pat := range p.AllowOps {
		if matchPattern(pat, pipelineID) || matchPattern(pat, "pipeline:"+pipelineID) {
			return true
		}
	}
	return false
}

// AllowsAdapter reports whether the caller is authorized to call a mounted
// protocol adapter (e.g. protocol="http-json" or "openai").
func (p Principal) AllowsAdapter(protocol string) bool {
	proto := strings.ToLower(strings.TrimSpace(protocol))
	if p.AllowsScope(ScopeAdapterAll) || p.AllowsScope(ScopePipelineRun) {
		return true
	}
	if proto != "" && p.AllowsScope(ScopeAdapterPrefix+proto) {
		return true
	}
	return false
}

func matchPattern(pattern, target string) bool {
	pattern = strings.TrimSpace(pattern)
	target = strings.TrimSpace(target)
	if pattern == "" {
		return false
	}
	if pattern == "*" || strings.EqualFold(pattern, target) {
		return true
	}
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(strings.ToLower(target), strings.ToLower(prefix))
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(strings.ToLower(target), strings.ToLower(prefix))
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(strings.ToLower(target), strings.ToLower(prefix))
	}
	return false
}

// CheckClientIP enforces 127.0.0.1 loopback by default and private LAN networks
// when lan is explicitly enabled.
func CheckClientIP(r *http.Request, lan bool) bool {
	if r == nil || strings.TrimSpace(r.RemoteAddr) == "" {
		return true
	}
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	return lan && ip.IsPrivate()
}

// ExtractAPIKey reads the Data Fabric key from Authorization: Bearer or X-API-Key.
func ExtractAPIKey(r *http.Request) string {
	if r == nil {
		return ""
	}
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			return strings.TrimSpace(auth[7:])
		}
	}
	if k := strings.TrimSpace(r.Header.Get("X-API-Key")); k != "" {
		return k
	}
	return ""
}

// Authenticate validates the caller's independent Data Fabric key against
// settings and returns its Principal.
func Authenticate(r *http.Request, cfg store.FabricSettings) (Principal, bool) {
	token := ExtractAPIKey(r)
	if token == "" {
		return Principal{}, false
	}
	if cfg.Key != "" && constantTimeEqual(token, cfg.Key) {
		scopes := []string{ScopeDataRead, ScopePipelineRun, ScopeAdapterAll}
		if cfg.AllowWrite {
			scopes = append(scopes, ScopeDataWrite)
		}
		return Principal{
			ID:         "primary",
			Name:       "Primary Data Fabric Key",
			Scopes:     scopes,
			AllowOps:   []string{"*"},
			AllowWrite: cfg.AllowWrite,
			IsPrimary:  true,
		}, true
	}
	for _, k := range cfg.Keys {
		if k.Key == "" {
			continue
		}
		if constantTimeEqual(token, k.Key) {
			scopes := append([]string(nil), k.Scopes...)
			if len(scopes) == 0 {
				scopes = []string{ScopeDataRead}
			}
			allowOps := append([]string(nil), k.AllowOps...)
			return Principal{
				ID:         k.ID,
				Name:       k.Name,
				Scopes:     scopes,
				AllowOps:   allowOps,
				AllowWrite: k.AllowWrite,
			}, true
		}
	}
	return Principal{}, false
}

func constantTimeEqual(a, b string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
