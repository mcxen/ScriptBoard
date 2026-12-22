package cred

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Failure categories distinguish transient network errors from explicit auth
// rejections and enterprise SSO redirects.
const (
	FailureNone        = ""
	FailureNetwork     = "network"
	FailureHTTPStatus  = "http_status"
	FailureSSORedirect = "sso_redirect"
	FailureHTMLLogin   = "html_login"
	FailureJSONError   = "json_error"
)

// Trigger kinds identify what initiated a credential request or refresh so
// background timers never hijack focus with surprise popups.
const (
	TriggerAuto          = "auto"
	TriggerManualRefresh = "manual_refresh"
	TriggerUserLogin     = "user_login"
	TriggerMCP           = "mcp"
)

// Sentinel errors for distinguishing user cancellation and silent-refresh fallback.
var (
	ErrUserCancelled       = errors.New("cred: user cancelled login")
	ErrSilentRefreshFailed = errors.New("cred: silent refresh did not complete")
	ErrRateLimited         = errors.New("cred: refresh rate limited")
)

// InvalidateRule declares one condition that marks an HTTP response as an
// authentication failure requiring recovery. Multiple rules on a Spec are
// evaluated with OR semantics; fields inside a single rule are AND-matched.
type InvalidateRule struct {
	Status              []int    `json:"status,omitempty"`
	RedirectHosts       []string `json:"redirectHosts,omitempty"`
	RedirectURLIncludes string   `json:"redirectUrlIncludes,omitempty"`
	ContentTypes        []string `json:"contentTypes,omitempty"`
	BodyContains        string   `json:"bodyContains,omitempty"`
	JSONPath            string   `json:"jsonPath,omitempty"`
	JSONCodes           []string `json:"jsonCodes,omitempty"`
	JSONFieldMissing    string   `json:"jsonFieldMissing,omitempty"`
}

// RecoverPolicy configures automatic recovery, silent refresh fallback, replay
// limits, and exponential backoff after cancellation or failure.
type RecoverPolicy struct {
	Replay            string `json:"replay,omitempty"`            // "once" (default) | "none"
	MaxReplays        int    `json:"maxReplays,omitempty"`        // 0 => default (1 for once), max 2
	Silent            *bool  `json:"silent,omitempty"`            // attempt hidden silent WebView refresh first
	SilentTimeoutMs   int    `json:"silentTimeoutMs,omitempty"`   // default 4500ms (1000..15000)
	PromptOnAuto      *bool  `json:"promptOnAuto,omitempty"`      // allow popup on background auto-refresh after silent fail
	BackoffInitialSec int    `json:"backoffInitialSec,omitempty"` // base failure backoff (default 60s; cancel starts at 300s)
	BackoffMaxSec     int    `json:"backoffMaxSec,omitempty"`     // max backoff cap (default 3600s)
}

// EffectiveMaxReplays returns the bounded replay count (0..2).
func (p *RecoverPolicy) EffectiveMaxReplays() int {
	if p == nil {
		return 1
	}
	switch strings.ToLower(strings.TrimSpace(p.Replay)) {
	case "none", "false", "0":
		return 0
	}
	if p.MaxReplays > 0 {
		return min(p.MaxReplays, 2)
	}
	return 1
}

// ShouldTrySilent reports whether silent hidden-WebView refresh should be
// attempted before prompting the user.
func (p *RecoverPolicy) ShouldTrySilent() bool {
	return p != nil && p.Silent != nil && *p.Silent
}

// EffectiveSilentTimeout returns the bounded silent-refresh timeout.
func (p *RecoverPolicy) EffectiveSilentTimeout() time.Duration {
	if p == nil || p.SilentTimeoutMs <= 0 {
		return 4500 * time.Millisecond
	}
	ms := max(500, min(p.SilentTimeoutMs, 15000))
	return time.Duration(ms) * time.Millisecond
}

// AllowsPromptOnAuto reports whether background auto-refresh may show an
// interactive login popup. When silent refresh is configured and PromptOnAuto
// is unset, background auto-refresh degrades quietly to StatusPendingLogin.
func (p *RecoverPolicy) AllowsPromptOnAuto() bool {
	if p == nil {
		return true
	}
	if p.PromptOnAuto != nil {
		return *p.PromptOnAuto
	}
	if p.Silent != nil && *p.Silent {
		return false
	}
	return true
}

// EffectiveBackoffBounds returns initial and max exponential backoff durations.
func (p *RecoverPolicy) EffectiveBackoffBounds(userCancelled bool, fallbackCooldown time.Duration) (time.Duration, time.Duration) {
	initial := fallbackCooldown
	if initial <= 0 {
		initial = defaultFailCooldown
	}
	maxDur := time.Hour
	if p != nil {
		if p.BackoffInitialSec > 0 {
			initial = time.Duration(p.BackoffInitialSec) * time.Second
		}
		if p.BackoffMaxSec > 0 {
			maxDur = time.Duration(p.BackoffMaxSec) * time.Second
		}
	}
	if userCancelled {
		// User explicitly dismissed the login window: back off significantly
		// unless a test explicitly set a tiny Manager.Cooldown (< 10s).
		if fallbackCooldown >= 10*time.Second || (p != nil && p.BackoffInitialSec > 0) {
			if initial < 5*time.Minute {
				initial = 5 * time.Minute
			}
		} else if initial < fallbackCooldown {
			initial = fallbackCooldown
		}
	}
	if maxDur < initial {
		maxDur = initial
	}
	return initial, maxDur
}

func normalizeInvalidateRule(r InvalidateRule) (InvalidateRule, bool) {
	var out InvalidateRule
	for _, code := range r.Status {
		if code >= 100 && code <= 599 && !slices.Contains(out.Status, code) {
			out.Status = append(out.Status, code)
		}
	}
	for _, h := range r.RedirectHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" && !slices.Contains(out.RedirectHosts, h) {
			out.RedirectHosts = append(out.RedirectHosts, h)
		}
	}
	out.RedirectURLIncludes = strings.TrimSpace(r.RedirectURLIncludes)
	for _, ct := range r.ContentTypes {
		ct = strings.ToLower(strings.TrimSpace(ct))
		if ct != "" && !slices.Contains(out.ContentTypes, ct) {
			out.ContentTypes = append(out.ContentTypes, ct)
		}
	}
	out.BodyContains = strings.TrimSpace(r.BodyContains)
	out.JSONPath = strings.TrimSpace(r.JSONPath)
	for _, jc := range r.JSONCodes {
		jc = strings.TrimSpace(jc)
		if jc != "" && !slices.Contains(out.JSONCodes, jc) {
			out.JSONCodes = append(out.JSONCodes, jc)
		}
	}
	out.JSONFieldMissing = strings.TrimSpace(r.JSONFieldMissing)

	empty := len(out.Status) == 0 && len(out.RedirectHosts) == 0 &&
		out.RedirectURLIncludes == "" && len(out.ContentTypes) == 0 &&
		out.BodyContains == "" && out.JSONPath == "" && out.JSONFieldMissing == ""
	return out, !empty
}

func normalizeRecoverPolicy(p *RecoverPolicy) *RecoverPolicy {
	if p == nil {
		return nil
	}
	cp := *p
	cp.Replay = strings.ToLower(strings.TrimSpace(cp.Replay))
	if cp.Replay != "" && cp.Replay != "once" && cp.Replay != "none" {
		cp.Replay = "once"
	}
	if cp.MaxReplays < 0 {
		cp.MaxReplays = 0
	} else if cp.MaxReplays > 2 {
		cp.MaxReplays = 2
	}
	if cp.SilentTimeoutMs < 0 {
		cp.SilentTimeoutMs = 0
	} else if cp.SilentTimeoutMs > 15000 {
		cp.SilentTimeoutMs = 15000
	}
	if cp.BackoffInitialSec < 0 {
		cp.BackoffInitialSec = 0
	}
	if cp.BackoffMaxSec < 0 {
		cp.BackoffMaxSec = 0
	}
	return &cp
}

// InvalidationMatch reports why an HTTP response was classified as an auth failure.
type InvalidationMatch struct {
	Matched      bool
	Kind         string // FailureHTTPStatus | FailureSSORedirect | FailureHTMLLogin | FailureJSONError
	StatusCode   int
	RedirectHost string // redacted host only
	Detail       string // redacted human-readable reason
}

const maxInspectResponseBody = 64 << 10

// MatchInvalidation inspects an HTTP response against sp's declarative
// invalidation rules (plus legacy RefreshOn and implicit login-host 3xx SSO
// redirects). When inspecting HTML or JSON bodies, it peeks at most 64 KiB and
// restores resp.Body if no rule matches.
func (s Spec) MatchInvalidation(reqURL *url.URL, resp *http.Response) InvalidationMatch {
	if resp == nil {
		return InvalidationMatch{}
	}
	rules := s.effectiveInvalidateRules()

	// Helper to inspect 3xx Location cleanly.
	isRedirect := resp.StatusCode == http.StatusMovedPermanently ||
		resp.StatusCode == http.StatusFound ||
		resp.StatusCode == http.StatusSeeOther ||
		resp.StatusCode == http.StatusTemporaryRedirect ||
		resp.StatusCode == http.StatusPermanentRedirect

	var locURL *url.URL
	var locHost string
	if isRedirect {
		if rawLoc := strings.TrimSpace(resp.Header.Get("Location")); rawLoc != "" {
			if parsed, err := url.Parse(rawLoc); err == nil {
				if reqURL != nil {
					parsed = reqURL.ResolveReference(parsed)
				}
				locURL = parsed
				locHost = strings.ToLower(parsed.Hostname())
			}
		}
	}

	var peekedBody []byte
	bodyPeeked := false
	peekBody := func() []byte {
		if bodyPeeked {
			return peekedBody
		}
		bodyPeeked = true
		if resp.Body == nil {
			return nil
		}
		buf, _ := io.ReadAll(io.LimitReader(resp.Body, maxInspectResponseBody))
		peekedBody = buf
		resp.Body = &restoredReadCloser{
			Reader: io.MultiReader(bytes.NewReader(buf), resp.Body),
			Closer: resp.Body,
		}
		return peekedBody
	}

	contentType := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))

	for _, rule := range rules {
		if m := evalInvalidateRule(rule, resp.StatusCode, isRedirect, locURL, locHost, contentType, peekBody); m.Matched {
			return m
		}
	}

	// Automatic SSO 3xx detection: if LoginURL points to a distinct SSO host and
	// the response redirects there, treat it as an SSO redirect even when the
	// author did not repeat redirect-host in <invalidate>.
	if isRedirect && locHost != "" && s.LoginURL != "" {
		if lu, err := url.Parse(s.LoginURL); err == nil {
			loginHost := strings.ToLower(lu.Hostname())
			reqHost := ""
			if reqURL != nil {
				reqHost = strings.ToLower(reqURL.Hostname())
			}
			if loginHost != "" && loginHost != reqHost && hostMatchesPattern(locHost, loginHost) {
				return InvalidationMatch{
					Matched:      true,
					Kind:         FailureSSORedirect,
					StatusCode:   resp.StatusCode,
					RedirectHost: locHost,
					Detail:       fmt.Sprintf("HTTP %d redirected to login host %s", resp.StatusCode, locHost),
				}
			}
		}
	}

	return InvalidationMatch{}
}

func (s Spec) effectiveInvalidateRules() []InvalidateRule {
	if len(s.Invalidate) > 0 {
		out := make([]InvalidateRule, 0, len(s.Invalidate)+1)
		hasStatusRule := false
		for _, r := range s.Invalidate {
			if nr, ok := normalizeInvalidateRule(r); ok {
				if len(nr.Status) > 0 && len(nr.RedirectHosts) == 0 && nr.RedirectURLIncludes == "" && len(nr.ContentTypes) == 0 && nr.JSONPath == "" && nr.JSONFieldMissing == "" {
					hasStatusRule = true
				}
				out = append(out, nr)
			}
		}
		if !hasStatusRule && len(s.RefreshOn) > 0 {
			out = append(out, InvalidateRule{Status: append([]int(nil), s.RefreshOn...)})
		}
		if len(out) > 0 {
			return out
		}
	}
	codes := s.RefreshOn
	if len(codes) == 0 {
		codes = []int{401, 403}
	}
	return []InvalidateRule{{Status: append([]int(nil), codes...)}}
}

func evalInvalidateRule(
	rule InvalidateRule,
	statusCode int,
	isRedirect bool,
	locURL *url.URL,
	locHost string,
	contentType string,
	peekBody func() []byte,
) InvalidationMatch {
	// 1. Status code filter (when specified alongside other checks or standalone).
	if len(rule.Status) > 0 && !slices.Contains(rule.Status, statusCode) {
		return InvalidationMatch{}
	}

	// 2. SSO 3xx redirect matching.
	if len(rule.RedirectHosts) > 0 || rule.RedirectURLIncludes != "" {
		if !isRedirect || locURL == nil {
			return InvalidationMatch{}
		}
		if len(rule.RedirectHosts) > 0 {
			hostOK := false
			for _, pat := range rule.RedirectHosts {
				if hostMatchesPattern(locHost, pat) {
					hostOK = true
					break
				}
			}
			if !hostOK {
				return InvalidationMatch{}
			}
		}
		if rule.RedirectURLIncludes != "" {
			// Match against sanitized path + host (and raw path) without leaking secrets.
			if !strings.Contains(strings.ToLower(locURL.Host+locURL.Path), strings.ToLower(rule.RedirectURLIncludes)) &&
				!strings.Contains(strings.ToLower(locURL.String()), strings.ToLower(rule.RedirectURLIncludes)) {
				return InvalidationMatch{}
			}
		}
		return InvalidationMatch{
			Matched:      true,
			Kind:         FailureSSORedirect,
			StatusCode:   statusCode,
			RedirectHost: locHost,
			Detail:       fmt.Sprintf("HTTP %d redirected to SSO host %s", statusCode, locHost),
		}
	}

	// 3. Content-Type / HTML login page detection.
	if len(rule.ContentTypes) > 0 {
		ctOK := false
		for _, want := range rule.ContentTypes {
			if strings.Contains(contentType, want) {
				ctOK = true
				break
			}
		}
		if !ctOK {
			return InvalidationMatch{}
		}
		if rule.BodyContains != "" {
			body := peekBody()
			if !strings.Contains(strings.ToLower(string(body)), strings.ToLower(rule.BodyContains)) {
				return InvalidationMatch{}
			}
		}
		return InvalidationMatch{
			Matched:    true,
			Kind:       FailureHTMLLogin,
			StatusCode: statusCode,
			Detail:     fmt.Sprintf("HTTP %d returned login page (%s)", statusCode, shortContentType(contentType)),
		}
	}

	// 4. JSON error code or missing field detection.
	if rule.JSONPath != "" || rule.JSONFieldMissing != "" {
		body := bytes.TrimSpace(peekBody())
		if len(body) == 0 || (body[0] != '{' && body[0] != '[') {
			return InvalidationMatch{}
		}
		var doc any
		if err := json.Unmarshal(body, &doc); err != nil {
			return InvalidationMatch{}
		}
		if rule.JSONFieldMissing != "" {
			val, exists := lookupJSONPath(doc, rule.JSONFieldMissing)
			if !exists || isEmptyJSONValue(val) {
				return InvalidationMatch{
					Matched:    true,
					Kind:       FailureJSONError,
					StatusCode: statusCode,
					Detail:     fmt.Sprintf("JSON field %q missing or empty", rule.JSONFieldMissing),
				}
			}
			if rule.JSONPath == "" {
				return InvalidationMatch{}
			}
		}
		if rule.JSONPath != "" {
			val, exists := lookupJSONPath(doc, rule.JSONPath)
			if !exists {
				return InvalidationMatch{}
			}
			gotStr := jsonScalarString(val)
			if len(rule.JSONCodes) == 0 {
				// Truthy match when no explicit codes listed (e.g. needLogin: true).
				if gotStr == "true" {
					return InvalidationMatch{
						Matched:    true,
						Kind:       FailureJSONError,
						StatusCode: statusCode,
						Detail:     fmt.Sprintf("JSON %s=%s", rule.JSONPath, gotStr),
					}
				}
				return InvalidationMatch{}
			}
			for _, want := range rule.JSONCodes {
				if strings.EqualFold(gotStr, want) {
					return InvalidationMatch{
						Matched:    true,
						Kind:       FailureJSONError,
						StatusCode: statusCode,
						Detail:     fmt.Sprintf("JSON %s=%s", rule.JSONPath, gotStr),
					}
				}
			}
		}
		return InvalidationMatch{}
	}

	// 5. Plain body substring rule (without content-type).
	if rule.BodyContains != "" {
		body := peekBody()
		if !strings.Contains(strings.ToLower(string(body)), strings.ToLower(rule.BodyContains)) {
			return InvalidationMatch{}
		}
		return InvalidationMatch{
			Matched:    true,
			Kind:       FailureHTMLLogin,
			StatusCode: statusCode,
			Detail:     fmt.Sprintf("HTTP %d body matched login marker", statusCode),
		}
	}

	// 6. Pure HTTP status rule.
	if len(rule.Status) > 0 {
		return InvalidationMatch{
			Matched:    true,
			Kind:       FailureHTTPStatus,
			StatusCode: statusCode,
			Detail:     fmt.Sprintf("HTTP %d", statusCode),
		}
	}
	return InvalidationMatch{}
}

func hostMatchesPattern(host, pattern string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	pat := strings.ToLower(strings.TrimSpace(pattern))
	if host == "" || pat == "" {
		return false
	}
	if strings.HasPrefix(pat, "*.") {
		base := pat[2:]
		return strings.HasSuffix(host, "."+base)
	}
	if strings.HasPrefix(pat, ".") {
		base := pat[1:]
		return host == base || strings.HasSuffix(host, "."+base)
	}
	return host == pat
}

func lookupJSONPath(doc any, path string) (any, bool) {
	cur := doc
	for _, seg := range strings.Split(path, ".") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := m[seg]
		if !exists {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

func isEmptyJSONValue(v any) bool {
	if v == nil {
		return true
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}

func jsonScalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return strings.TrimSpace(x)
	case bool:
		return strconv.FormatBool(x)
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func shortContentType(ct string) string {
	if base, _, ok := strings.Cut(ct, ";"); ok {
		return strings.TrimSpace(base)
	}
	return ct
}

type restoredReadCloser struct {
	io.Reader
	io.Closer
}

// --- Context helpers for request trigger, silent mode, and loop prevention ---

type ctxKey int

const (
	ctxKeyTrigger ctxKey = iota + 1
	ctxKeySilent
	ctxKeyAllowInteractive
	ctxKeySilentTimeout
	ctxKeySourcePlugin
)

// WithTrigger tags an HTTP request context with TriggerAuto, TriggerManualRefresh,
// TriggerUserLogin, or TriggerMCP so AuthTransport can choose silent vs interactive recovery.
func WithTrigger(ctx context.Context, trigger string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxKeyTrigger, trigger)
}

// TriggerFromContext returns the trigger kind attached to ctx (defaults to TriggerAuto).
func TriggerFromContext(ctx context.Context) string {
	if ctx != nil {
		if v, ok := ctx.Value(ctxKeyTrigger).(string); ok && v != "" {
			return v
		}
	}
	return TriggerAuto
}

// WithSilentMode configures whether a WebView login handler should first attempt
// hidden silent SSO renewal, whether it may show the window on fallback, and its silent timeout.
func WithSilentMode(ctx context.Context, silent, allowInteractive bool, silentTimeout time.Duration) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = context.WithValue(ctx, ctxKeySilent, silent)
	ctx = context.WithValue(ctx, ctxKeyAllowInteractive, allowInteractive)
	if silentTimeout > 0 {
		ctx = context.WithValue(ctx, ctxKeySilentTimeout, silentTimeout)
	}
	return ctx
}

// SilentModeFromContext reads silent WebView parameters from ctx.
func SilentModeFromContext(ctx context.Context) (silent bool, allowInteractive bool, silentTimeout time.Duration) {
	allowInteractive = true
	silentTimeout = 4500 * time.Millisecond
	if ctx == nil {
		return false, true, silentTimeout
	}
	if v, ok := ctx.Value(ctxKeySilent).(bool); ok {
		silent = v
	}
	if v, ok := ctx.Value(ctxKeyAllowInteractive).(bool); ok {
		allowInteractive = v
	}
	if v, ok := ctx.Value(ctxKeySilentTimeout).(time.Duration); ok && v > 0 {
		silentTimeout = v
	}
	return silent, allowInteractive, silentTimeout
}

// WithSourcePlugin tags a request context with the calling component ID so
// credential update notifications avoid re-triggering the active replaying component.
func WithSourcePlugin(ctx context.Context, pluginID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxKeySourcePlugin, strings.TrimSpace(pluginID))
}

// SourcePluginFromContext reads the calling component ID attached to ctx.
func SourcePluginFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(ctxKeySourcePlugin).(string)
	return v
}

// --- Redaction helpers (zero secret leakage in logs, history, and MCP output) ---

var (
	reBearerToken    = regexp.MustCompile(`(?i)\b(Bearer|Token|Basic)\s+[A-Za-z0-9._~+/=-]{6,}`)
	reCookieKV       = regexp.MustCompile(`(?i)\b(cookie|set-cookie|authorization)\s*[:=]\s*[^\r\n;]{4,}`)
	reSensitiveQuery = regexp.MustCompile(`(?i)([?&](?:token|ticket|code|auth|secret|key|session|sid|cookie|jwt|saml|sig|state|access_token|id_token|refresh_token|password|pwd)=)[^&\s#]+`)
)

// RedactURL strips all query parameters and fragments from rawURL so SSO tickets,
// OAuth codes, and session tokens never appear in logs or history.
func RedactURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return reSensitiveQuery.ReplaceAllString(rawURL, "${1}[REDACTED]")
	}
	clean := u.Scheme + "://" + u.Host + u.Path
	if u.RawQuery != "" {
		clean += "?[redacted]"
	}
	return clean
}

// RedactText removes bearer tokens, cookie/authorization headers, and sensitive
// query parameters from error messages and diagnostic strings.
func RedactText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = reBearerToken.ReplaceAllString(s, "$1 [REDACTED]")
	s = reCookieKV.ReplaceAllString(s, "$1: [REDACTED]")
	s = reSensitiveQuery.ReplaceAllString(s, "${1}[REDACTED]")
	return s
}
