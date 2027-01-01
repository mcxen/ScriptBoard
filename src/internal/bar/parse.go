// Package bar parses and runs Metrix.Bar-compatible .bar component bundles
// on moejs + eventloop + webapi.
package bar

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/sba"
)

// Spec is the parsed manifest and script of a .bar component.
type Spec struct {
	SBAWindows        sba.WindowSet `json:"sbaWindows,omitempty"`
	sourceHash        [32]byte
	sourceLen         int
	ProtocolVersion   string       `json:"protocolVersion,omitempty"`
	Version           string       `json:"version,omitempty"`
	ID                string       `json:"id"`
	Title             string       `json:"title"`
	Category          string       `json:"category,omitempty"`
	Icon              string       `json:"icon,omitempty"`
	Description       string       `json:"description,omitempty"`
	License           string       `json:"license,omitempty"`
	Homepage          string       `json:"homepage,omitempty"`
	Refresh           string       `json:"refresh,omitempty"`
	Material          string       `json:"material,omitempty"`
	Opacity           *float64     `json:"opacity,omitempty"`
	BackgroundTint    string       `json:"backgroundTint,omitempty"`
	BlurRadius        *float64     `json:"blurRadius,omitempty"`
	Platforms         []string     `json:"platforms,omitempty"`
	MenuOnly          bool         `json:"menuOnly,omitempty"`
	Surfaces          []string     `json:"surfaces,omitempty"`
	DetailLayout      string       `json:"detailLayout,omitempty"`
	Permissions       []string     `json:"permissions,omitempty"`
	CommandPerms      []string     `json:"commandPerms,omitempty"`
	CookieDomains     []string     `json:"cookieDomains,omitempty"`
	CookiePerm        bool         `json:"cookies,omitempty"`
	StoragePerm       bool         `json:"storage,omitempty"`
	TaskPerm          bool         `json:"task,omitempty"`
	ClipboardPerm     bool         `json:"clipboard,omitempty"`
	NotificationPerm  bool         `json:"notifications,omitempty"`
	CameraPreviewPerm bool         `json:"cameraPreview,omitempty"`
	Credentials       []cred.Spec  `json:"credentials,omitempty"`
	Inputs            []InputSpec  `json:"inputs,omitempty"`
	Sources           []SourceSpec `json:"sources,omitempty"`
	Script            string       `json:"-"`
	ScriptAPIs        []string     `json:"scriptAPIs,omitempty"`
}

func (sp Spec) MatchesSource(source string) bool {
	if sp.sourceLen <= 0 || len(source) != sp.sourceLen {
		return false
	}
	return sha256.Sum256([]byte(source)) == sp.sourceHash
}

// InputSpec describes one configurable input parameter declared in <inputs>.
type InputSpec struct {
	Name     string        `json:"name"`
	Type     string        `json:"type"` // string, select, number, boolean, password
	Label    string        `json:"label"`
	Default  string        `json:"default,omitempty"`
	Help     string        `json:"help,omitempty"`
	Required bool          `json:"required,omitempty"`
	Options  []InputOption `json:"options,omitempty"`
}

// InputOption is one option inside a select <input>.
type InputOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type xmlBar struct {
	XMLName           xml.Name        `xml:"bar"`
	ProtocolVersion   string          `xml:"protocol-version,attr"`
	Version           string          `xml:"version,attr"`
	ID                string          `xml:"id,attr"`
	Title             string          `xml:"title,attr"`
	Category          string          `xml:"category,attr"`
	Icon              string          `json:"icon,attr" xml:"icon,attr"`
	Description       string          `xml:"description,attr"`
	License           string          `xml:"license,attr"`
	Homepage          string          `xml:"homepage,attr"`
	Refresh           string          `xml:"refresh,attr"`
	Material          string          `xml:"material,attr"`
	Opacity           string          `xml:"opacity,attr"`
	BackgroundTint    string          `xml:"background-tint,attr"`
	BackgroundTintAlt string          `xml:"backgroundTint,attr"`
	BlurRadius        string          `xml:"blur-radius,attr"`
	BlurRadiusAlt     string          `xml:"blurRadius,attr"`
	Platforms         string          `xml:"platforms,attr"`
	MenuOnly          bool            `xml:"menu-only,attr"`
	Surfaces          string          `xml:"surfaces,attr"`
	DetailLayout      string          `xml:"detail-layout,attr"`
	DetailLayoutAlt   string          `xml:"detailLayout,attr"`
	Permissions       *xmlPermissions `xml:"permissions"`
	Credentials       *xmlCredentials `xml:"credentials"`
	Inputs            *xmlInputs      `xml:"inputs"`
	Sources           []xmlSources    `xml:"sources"`
	Script            xmlScript       `xml:"script"`
}

type xmlPermissions struct {
	Networks      []xmlNetwork     `xml:"network"`
	Commands      []xmlCommandPerm `xml:"command"`
	Cookies       []xmlCookiePerm  `xml:"cookies"`
	Storage       *struct{}        `xml:"storage"`
	Task          *struct{}        `xml:"task"`
	Clipboard     *struct{}        `xml:"clipboard"`
	Notifications *struct{}        `xml:"notifications"`
	CameraPreview *struct{}        `xml:"camera-preview"`
}

type xmlNetwork struct {
	Origin string `xml:"origin,attr"`
}

type xmlCommandPerm struct {
	ID string `xml:"id,attr"`
}

type xmlCookiePerm struct {
	Domain string `xml:"domain,attr"`
}

type xmlCredentials struct {
	Items []xmlCredential `xml:"credential"`
}

type xmlCredential struct {
	ID                string          `xml:"id,attr"`
	Name              string          `xml:"name,attr"`
	Account           string          `xml:"account,attr"`
	Type              string          `xml:"type,attr"`
	Origin            string          `xml:"origin,attr"`
	Provider          string          `xml:"provider,attr"`
	LoginURL          string          `xml:"login-url,attr"`
	ReadyURLIncludes  string          `xml:"ready-url-includes,attr"`
	ReadyCookies      string          `xml:"ready-cookies,attr"`
	ReadyTitleInclude string          `xml:"ready-title-includes,attr"`
	RefreshOn         string          `xml:"refresh-on,attr"`
	Cookies           string          `xml:"cookies,attr"`
	CookieKey         string          `xml:"cookie-key,attr"`
	HeaderName        string          `xml:"header-name,attr"`
	HeaderPrefix      string          `xml:"header-prefix,attr"`
	CDPURL            string          `xml:"cdp-url,attr"`
	Domains           string          `xml:"domains,attr"`
	AllowedDomains    string          `xml:"allowed-domains,attr"`
	Invalidates       []xmlInvalidate `xml:"invalidate"`
	Recover           *xmlRecover     `xml:"recover"`
}

type xmlInvalidate struct {
	Status              string `xml:"status,attr"`
	RedirectHost        string `xml:"redirect-host,attr"`
	RedirectHosts       string `xml:"redirect-hosts,attr"`
	RedirectURLIncludes string `xml:"redirect-url-includes,attr"`
	ContentType         string `xml:"content-type,attr"`
	BodyContains        string `xml:"body-contains,attr"`
	JSONPath            string `xml:"json-path,attr"`
	JSONCodes           string `xml:"json-codes,attr"`
	JSONCode            string `xml:"json-code,attr"`
	JSONFieldMissing    string `xml:"json-field-missing,attr"`
}

type xmlRecover struct {
	Replay         string `xml:"replay,attr"`
	MaxReplays     string `xml:"max-replays,attr"`
	Silent         string `xml:"silent,attr"`
	SilentTimeout  string `xml:"silent-timeout,attr"`
	PromptOnAuto   string `xml:"prompt-on-auto,attr"`
	BackoffInitial string `xml:"backoff-initial,attr"`
	BackoffMax     string `xml:"backoff-max,attr"`
}

type xmlInputs struct {
	Inputs []xmlInput `xml:"input"`
}

type xmlInput struct {
	Name     string      `xml:"name,attr"`
	Type     string      `xml:"type,attr"`
	Label    string      `xml:"label,attr"`
	Default  string      `xml:"default,attr"`
	Help     string      `xml:"help,attr"`
	Required string      `xml:"required,attr"`
	Options  []xmlOption `xml:"option"`
}

type xmlOption struct {
	Value string `xml:"value,attr"`
	Label string `xml:"label,attr"`
}

type xmlScript struct {
	APIs string `xml:"apis,attr"`
	Body string `xml:",chardata"`
}

// IsBarSource reports whether source looks like a .bar XML component document.
func IsBarSource(source string) bool {
	s := strings.TrimSpace(source)
	return sba.IsModule(s) || strings.HasPrefix(s, "<bar") && strings.Contains(s, "</bar>")
}

// Parse decodes a .bar XML document into a Spec.
func Parse(source string) (Spec, error) {
	trimmed := strings.TrimSpace(source)
	if trimmed == "" {
		return Spec{}, errors.New("empty .bar source")
	}
	if sba.IsModule(source) {
		m, body, err := sba.ParseModule(source)
		if err != nil {
			return Spec{}, err
		}
		if strings.TrimSpace(body) == "" {
			return Spec{}, errors.New("empty SBA module")
		}
		spec := Spec{ID: m.ID, Title: m.Name, Version: m.Version, Script: body, sourceHash: sha256.Sum256([]byte(source)), sourceLen: len(source), SBAWindows: m.Definition.WindowSet()}
		for _, window := range m.Definition.WindowNames() {
			switch window {
			case "home":
				window = "card"
			case "menuBar":
				continue
			}
			spec.Surfaces = append(spec.Surfaces, window)
		}
		for _, p := range m.Definition.Params {
			kind := p.Type
			if kind == "text" {
				kind = "string"
			}
			spec.Inputs = append(spec.Inputs, InputSpec{Name: p.ID, Label: p.Label, Type: kind, Default: p.Default})
		}
		return spec, nil
	}
	var doc xmlBar
	if err := xml.Unmarshal([]byte(trimmed), &doc); err != nil {
		return Spec{}, fmt.Errorf("invalid .bar xml: %w", err)
	}
	if strings.TrimSpace(doc.ID) == "" {
		return Spec{}, errors.New(".bar missing id attribute")
	}
	script := strings.TrimSpace(doc.Script.Body)
	if script == "" {
		return Spec{}, errors.New(".bar missing <script> body")
	}
	title := strings.TrimSpace(doc.Title)
	if title == "" {
		title = doc.ID
	}
	platforms, err := parsePlatforms(doc.Platforms)
	if err != nil {
		return Spec{}, err
	}
	surfaces, err := parseSurfaces(doc.Surfaces)
	if err != nil {
		return Spec{}, err
	}
	detailLayoutRaw := strings.TrimSpace(doc.DetailLayout)
	if detailLayoutRaw == "" {
		detailLayoutRaw = strings.TrimSpace(doc.DetailLayoutAlt)
	}
	detailLayout, err := parseDetailLayout(detailLayoutRaw)
	if err != nil {
		return Spec{}, err
	}
	opacity, err := parseOptionalBoundedFloat(doc.Opacity, "opacity", 0, 1)
	if err != nil {
		return Spec{}, err
	}
	blurRaw := strings.TrimSpace(doc.BlurRadius)
	if blurRaw == "" {
		blurRaw = strings.TrimSpace(doc.BlurRadiusAlt)
	}
	blurRadius, err := parseOptionalBoundedFloat(blurRaw, "blur-radius", 0, 80)
	if err != nil {
		return Spec{}, err
	}
	bgTint := strings.TrimSpace(doc.BackgroundTint)
	if bgTint == "" {
		bgTint = strings.TrimSpace(doc.BackgroundTintAlt)
	}
	spec := Spec{
		sourceHash:      sha256.Sum256([]byte(source)),
		sourceLen:       len(source),
		ProtocolVersion: doc.ProtocolVersion,
		Version:         doc.Version,
		ID:              strings.TrimSpace(doc.ID),
		Title:           title,
		Category:        strings.TrimSpace(doc.Category),
		Icon:            strings.TrimSpace(doc.Icon),
		Description:     strings.TrimSpace(doc.Description),
		License:         strings.TrimSpace(doc.License),
		Homepage:        strings.TrimSpace(doc.Homepage),
		Refresh:         strings.TrimSpace(doc.Refresh),
		Material:        strings.TrimSpace(doc.Material),
		Opacity:         opacity,
		BackgroundTint:  bgTint,
		BlurRadius:      blurRadius,
		Platforms:       platforms,
		MenuOnly:        doc.MenuOnly,
		Surfaces:        surfaces,
		DetailLayout:    detailLayout,
		Script:          script,
	}
	if doc.Script.APIs != "" {
		for _, api := range strings.Split(doc.Script.APIs, ",") {
			if a := strings.TrimSpace(api); a != "" {
				spec.ScriptAPIs = append(spec.ScriptAPIs, a)
			}
		}
	}
	if doc.Permissions != nil {
		for _, n := range doc.Permissions.Networks {
			if orig := strings.TrimSpace(n.Origin); orig != "" {
				spec.Permissions = append(spec.Permissions, orig)
			}
		}
		for _, cm := range doc.Permissions.Commands {
			if cid := strings.TrimSpace(cm.ID); cid != "" {
				spec.CommandPerms = append(spec.CommandPerms, cid)
			}
		}
		spec.CookiePerm = len(doc.Permissions.Cookies) > 0
		for _, ck := range doc.Permissions.Cookies {
			if dom := strings.TrimSpace(ck.Domain); dom != "" {
				spec.CookieDomains = append(spec.CookieDomains, dom)
			}
		}
		spec.StoragePerm = doc.Permissions.Storage != nil
		spec.TaskPerm = doc.Permissions.Task != nil
		spec.ClipboardPerm = doc.Permissions.Clipboard != nil
		spec.NotificationPerm = doc.Permissions.Notifications != nil
		spec.CameraPreviewPerm = doc.Permissions.CameraPreview != nil
	}
	if doc.Credentials != nil {
		for _, xc := range doc.Credentials.Items {
			cs := cred.Spec{
				ID:           strings.TrimSpace(xc.ID),
				Name:         strings.TrimSpace(xc.Name),
				Account:      strings.TrimSpace(xc.Account),
				Type:         strings.TrimSpace(xc.Type),
				Origin:       strings.TrimSpace(xc.Origin),
				Provider:     strings.TrimSpace(xc.Provider),
				LoginURL:     strings.TrimSpace(xc.LoginURL),
				CookieKey:    strings.TrimSpace(xc.CookieKey),
				HeaderName:   strings.TrimSpace(xc.HeaderName),
				HeaderPrefix: xc.HeaderPrefix,
				CDPURL:       strings.TrimSpace(xc.CDPURL),
				SourcePlugin: spec.ID,
			}
			for _, xi := range xc.Invalidates {
				var rule cred.InvalidateRule
				for _, part := range strings.Split(xi.Status, ",") {
					if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 100 && n <= 599 {
						rule.Status = append(rule.Status, n)
					}
				}
				for _, raw := range []string{xi.RedirectHost, xi.RedirectHosts} {
					for _, h := range strings.Split(raw, ",") {
						if h = strings.TrimSpace(h); h != "" {
							rule.RedirectHosts = append(rule.RedirectHosts, h)
						}
					}
				}
				rule.RedirectURLIncludes = strings.TrimSpace(xi.RedirectURLIncludes)
				for _, ct := range strings.Split(xi.ContentType, ",") {
					if ct = strings.TrimSpace(ct); ct != "" {
						rule.ContentTypes = append(rule.ContentTypes, ct)
					}
				}
				rule.BodyContains = strings.TrimSpace(xi.BodyContains)
				rule.JSONPath = strings.TrimSpace(xi.JSONPath)
				for _, raw := range []string{xi.JSONCodes, xi.JSONCode} {
					for _, jc := range strings.Split(raw, ",") {
						if jc = strings.TrimSpace(jc); jc != "" {
							rule.JSONCodes = append(rule.JSONCodes, jc)
						}
					}
				}
				rule.JSONFieldMissing = strings.TrimSpace(xi.JSONFieldMissing)
				cs.Invalidate = append(cs.Invalidate, rule)
			}
			if xc.Recover != nil {
				rec := &cred.RecoverPolicy{
					Replay: strings.TrimSpace(xc.Recover.Replay),
				}
				if n, err := strconv.Atoi(strings.TrimSpace(xc.Recover.MaxReplays)); err == nil && n > 0 {
					rec.MaxReplays = n
				}
				if b, ok := parseOptionalBool(xc.Recover.Silent); ok {
					rec.Silent = &b
				}
				if b, ok := parseOptionalBool(xc.Recover.PromptOnAuto); ok {
					rec.PromptOnAuto = &b
				}
				if d, ok := parseOptionalDuration(xc.Recover.SilentTimeout); ok {
					rec.SilentTimeoutMs = int(d.Milliseconds())
				}
				if d, ok := parseOptionalDuration(xc.Recover.BackoffInitial); ok {
					rec.BackoffInitialSec = int(d.Seconds())
				}
				if d, ok := parseOptionalDuration(xc.Recover.BackoffMax); ok {
					rec.BackoffMaxSec = int(d.Seconds())
				}
				cs.Recover = rec
			}
			if xc.ReadyURLIncludes != "" || xc.ReadyCookies != "" || xc.ReadyTitleInclude != "" {
				rc := &cred.ReadyCondition{
					URLIncludes:   strings.TrimSpace(xc.ReadyURLIncludes),
					TitleIncludes: strings.TrimSpace(xc.ReadyTitleInclude),
				}
				for _, ck := range strings.Split(xc.ReadyCookies, ",") {
					if ck = strings.TrimSpace(ck); ck != "" {
						rc.HasCookies = append(rc.HasCookies, ck)
					}
				}
				cs.Ready = rc
			}
			if xc.RefreshOn != "" {
				for _, part := range strings.Split(xc.RefreshOn, ",") {
					if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 100 && n <= 599 {
						cs.RefreshOn = append(cs.RefreshOn, n)
					}
				}
			}
			for _, ck := range strings.Split(xc.Cookies, ",") {
				if ck = strings.TrimSpace(ck); ck != "" {
					cs.Cookies = append(cs.Cookies, ck)
				}
			}
			for _, rawList := range []string{xc.Domains, xc.AllowedDomains} {
				for _, d := range strings.Split(rawList, ",") {
					if d = strings.TrimSpace(d); d != "" {
						cs.Domains = append(cs.Domains, d)
					}
				}
			}
			cs = cs.Normalized()
			spec.Credentials = append(spec.Credentials, cs)
			if cs.Origin != "" && OriginAllowed(cs.Origin, spec.Permissions) != nil {
				spec.Permissions = append(spec.Permissions, cs.Origin)
			}
			for _, dom := range cs.Domains {
				cleanDom := strings.TrimPrefix(strings.TrimSpace(dom), ".")
				if cleanDom != "" {
					cand := "https://" + cleanDom
					if OriginAllowed(cand, spec.Permissions) != nil {
						spec.Permissions = append(spec.Permissions, cand)
					}
				}
			}
		}
	}
	if doc.Inputs != nil {
		for _, in := range doc.Inputs.Inputs {
			name := strings.TrimSpace(in.Name)
			if name == "" {
				continue
			}
			typ := strings.ToLower(strings.TrimSpace(in.Type))
			if typ == "" {
				typ = "string"
			}
			lbl := strings.TrimSpace(in.Label)
			if lbl == "" {
				lbl = name
			}
			req := strings.EqualFold(strings.TrimSpace(in.Required), "true") || strings.TrimSpace(in.Required) == "1"
			item := InputSpec{
				Name:     name,
				Type:     typ,
				Label:    lbl,
				Default:  in.Default,
				Help:     strings.TrimSpace(in.Help),
				Required: req,
			}
			for _, opt := range in.Options {
				optLbl := opt.Label
				if optLbl == "" {
					optLbl = opt.Value
				}
				item.Options = append(item.Options, InputOption{
					Value: opt.Value,
					Label: optLbl,
				})
			}
			spec.Inputs = append(spec.Inputs, item)
		}
	}
	spec.Sources, err = parseSources(doc.Sources, spec)
	if err != nil {
		return Spec{}, err
	}
	return spec, nil
}

func parseOptionalBool(raw string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return true, true
	case "false", "0", "no":
		return false, true
	default:
		return false, false
	}
}

func parseOptionalDuration(raw string) (time.Duration, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return d, true
	}
	if secs, err := strconv.Atoi(s); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second, true
	}
	return 0, false
}

func parsePlatforms(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var out []string
	for _, value := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	}) {
		value = strings.ToLower(strings.TrimSpace(value))
		switch value {
		case "desktop", "mobile", "macos", "windows", "linux", "android", "ios":
			out = append(out, value)
		default:
			return nil, fmt.Errorf("invalid .bar platforms %q", raw)
		}
	}
	return out, nil
}

func parseSurfaces(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, value := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	}) {
		value = strings.ToLower(strings.TrimSpace(value))
		switch value {
		case "card", "panel", "desktop", "dock", "detail":
			if !seen[value] {
				seen[value] = true
				out = append(out, value)
			}
		default:
			return nil, fmt.Errorf("invalid .bar surfaces %q (supported: card, panel, desktop, dock, detail)", raw)
		}
	}
	return out, nil
}

func parseDetailLayout(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "":
		return "", nil
	case "split", "full", "centered":
		return v, nil
	default:
		return "", fmt.Errorf("invalid .bar detail-layout %q (supported: split, full, centered)", raw)
	}
}

// DeclaresSurface reports whether sp explicitly lists name ("card", "panel",
// "desktop", "dock", or "detail") in its surfaces attribute.
func (sp Spec) DeclaresSurface(name string) bool {
	target := strings.ToLower(strings.TrimSpace(name))
	for _, s := range sp.Surfaces {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}

// HasDeclaredDetail reports whether sp statically advertises a custom detail
// view via surfaces="...,detail" or detail-layout.
func (sp Spec) HasDeclaredDetail() bool {
	return sp.DeclaresSurface("detail") || strings.TrimSpace(sp.DetailLayout) != ""
}

// RefreshDuration parses spec.Refresh (e.g. "15m", "30s", "1h"), defaulting to 15m
// and clamping to at least 10s.
func RefreshDuration(spec Spec) time.Duration {
	const fallback = 15 * time.Minute
	const minRefresh = 10 * time.Second
	raw := strings.TrimSpace(spec.Refresh)
	if raw == "" {
		return fallback
	}
	if d, err := time.ParseDuration(raw); err == nil {
		if d < minRefresh {
			return minRefresh
		}
		return d
	}
	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		d := time.Duration(secs) * time.Second
		if d < minRefresh {
			return minRefresh
		}
		return d
	}
	return fallback
}

// MergeInputs returns a fresh input map populated with spec defaults for any
// missing keys.
func MergeInputs(spec Spec, values map[string]string) map[string]string {
	out := make(map[string]string, len(spec.Inputs)+len(values))
	for _, in := range spec.Inputs {
		out[in.Name] = in.Default
	}
	for k, v := range values {
		out[k] = v
	}
	return out
}

// MaskInputs returns a copy of vals with non-empty password input values
// replaced by "[REDACTED]".
func MaskInputs(spec Spec, vals map[string]string) map[string]string {
	if len(vals) == 0 {
		return nil
	}
	isSecret := make(map[string]bool, len(spec.Inputs))
	for _, in := range spec.Inputs {
		if in.Type == "password" {
			isSecret[in.Name] = true
		}
	}
	out := make(map[string]string, len(vals))
	for k, v := range vals {
		if isSecret[k] && v != "" {
			out[k] = "[REDACTED]"
		} else {
			out[k] = v
		}
	}
	return out
}

// OriginAllowed enforces that rawURL matches one of the allowed network
// origins by normalized scheme, lowercase hostname (or *.subdomain wildcard),
// and effective port.
func OriginAllowed(rawURL string, allowed []string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("scheme not allowed: %s", u.Scheme)
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return errors.New("missing host")
	}
	port := effectivePort(scheme, u.Port())

	for _, orig := range allowed {
		au, err := url.Parse(orig)
		if err != nil {
			continue
		}
		aScheme := strings.ToLower(au.Scheme)
		if aScheme != scheme {
			continue
		}
		aHost := strings.ToLower(au.Hostname())
		if aHost == "*" {
			if p := au.Port(); p != "" && p != port {
				continue
			}
			return nil
		}
		if effectivePort(aScheme, au.Port()) != port {
			continue
		}
		if strings.HasPrefix(aHost, "*.") {
			suffix := aHost[1:]
			if len(suffix) > 1 && strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
				return nil
			}
			continue
		}
		if aHost == host {
			return nil
		}
	}
	return fmt.Errorf("network origin %s://%s not permitted", scheme, u.Host)
}

// CommandAllowed enforces that id is declared in <permissions><command id="..." /></permissions>.
func CommandAllowed(id string, perms []string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("command id is required")
	}
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if p == "*" || p == id {
			return nil
		}
	}
	return fmt.Errorf("command %q is not permitted in <permissions>", id)
}

func effectivePort(scheme, port string) string {
	if port != "" {
		return port
	}
	switch scheme {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}

func safeComponentID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		sum := sha256.Sum256([]byte(id))
		return "bad-" + hex.EncodeToString(sum[:8])
	}
	return id
}

// ComponentDataDir returns the per-.bar persistent data folder under rootDataDir.
func ComponentDataDir(rootDataDir, id string) string {
	if rootDataDir == "" {
		return ""
	}
	return filepath.Join(rootDataDir, "bars", safeComponentID(id))
}

// CookiesPath returns the persisted CookieJar JSON file path for component id.
func CookiesPath(rootDataDir, id string) string {
	dir := ComponentDataDir(rootDataDir, id)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "cookies.json")
}

func parseOptionalBoundedFloat(raw, name string, minV, maxV float64) (*float64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, fmt.Errorf("invalid %s %q", name, raw)
	}
	if v < minV {
		v = minV
	}
	if maxV > minV && v > maxV {
		v = maxV
	}
	return &v, nil
}

// StoragePath returns the persisted KVStore JSON file path for component id.
func StoragePath(rootDataDir, id string) string {
	dir := ComponentDataDir(rootDataDir, id)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "storage.json")
}
