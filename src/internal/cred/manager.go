package cred

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultAttemptTimeout     = 15 * time.Second
	defaultInteractiveTimeout = 5 * time.Minute
	defaultFailCooldown       = 3 * time.Second
	maxReplayRequestBody      = 2 << 20
	maxBufferedErrorBody      = 64 << 10
	maxAutoAttemptsPerMinute  = 4
)

// LoginHandlers provides host-implemented interactive credential providers.
type LoginHandlers struct {
	WebView        func(ctx context.Context, spec Spec) (SecretPayload, error)
	Browser        func(ctx context.Context, spec Spec) (SecretPayload, error)
	Ego            func(ctx context.Context, spec Spec) (SecretPayload, error)
	CDP            func(ctx context.Context, spec Spec) (SecretPayload, error)
	OnChange       func(id string)
	OnChangeDetail func(ev ChangeEvent)
}

// AcquireOptions configures one single-flight credential acquisition or refresh.
type AcquireOptions struct {
	Trigger          string // TriggerAuto | TriggerManualRefresh | TriggerUserLogin | TriggerMCP
	ForceInteractive bool
	SilentOverride   *bool
	AllowInteractive *bool
	Source           string // roundtrip_recover | js_login | ui_login | mcp
	SourcePlugin     string
	OriginURL        string
	TriggerStatus    int
	FailureKind      string
	FailureDetail    string
	RedirectHost     string
}

type inflightAuth struct {
	done                chan struct{}
	cancel              context.CancelFunc
	provider            string
	method              string
	startedAt           time.Time
	silent              bool
	forcedInteractive   bool
	cancelledByUser     bool
	supersededByUpgrade bool
	payload             SecretPayload
	err                 error
}

// Manager coordinates declared credentials, Keychain vault persistence,
// single-flight interactive login, cooldown tracking, and HTTP auto-refresh.
type Manager struct {
	mu                 sync.RWMutex
	vault              *Vault
	records            map[string]Record
	secrets            map[string]SecretPayload
	handlers           LoginHandlers
	inFlight           map[string]*inflightAuth
	cooldownUntil      map[string]time.Time
	cancelCount        map[string]int
	recentAttempts     map[string][]time.Time
	history            []AuthEvent
	revision           uint64
	InteractiveTimeout time.Duration
	Cooldown           time.Duration
}

// NewManager opens the credential Manager backed by Vault in dataDir.
func NewManager(dataDir string, backend SecretBackend, handlers LoginHandlers) (*Manager, error) {
	v, err := NewVault(dataDir, backend)
	if err != nil {
		return nil, err
	}
	m := &Manager{
		vault:              v,
		records:            map[string]Record{},
		secrets:            map[string]SecretPayload{},
		handlers:           handlers,
		inFlight:           map[string]*inflightAuth{},
		cooldownUntil:      map[string]time.Time{},
		cancelCount:        map[string]int{},
		recentAttempts:     map[string][]time.Time{},
		InteractiveTimeout: defaultInteractiveTimeout,
		Cooldown:           defaultFailCooldown,
	}
	if err := m.Reload(); err != nil {
		return nil, err
	}
	return m, nil
}

// Reload reads metadata records, encrypted secrets, and redacted auth history from disk.
func (m *Manager) Reload() error {
	if m == nil {
		return nil
	}
	recs, err := m.vault.LoadRecords()
	if err != nil {
		return err
	}
	secs, err := m.vault.LoadAllSecrets()
	if err != nil {
		return err
	}
	hist, _ := m.vault.LoadHistory()
	backendName := m.vault.BackendName()

	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = make(map[string]Record, len(recs))
	m.secrets = make(map[string]SecretPayload, len(secs))
	m.history = hist
	for k, p := range secs {
		m.secrets[k] = p
	}
	for _, r := range recs {
		r.Spec = r.Spec.Normalized()
		r.StorageBackend = backendName
		p, ok := m.secrets[r.Spec.ID]
		r.HasSecret = ok
		syncRecordSummary(&r, p, ok)
		if r.Status == StatusAuthenticating && m.inFlight[r.Spec.ID] == nil {
			if ok {
				r.Status = StatusReady
			} else {
				r.Status = StatusMissing
			}
		}
		m.records[r.Spec.ID] = r
	}
	m.revision++
	return nil
}

// SetHandlers replaces the interactive login callbacks and notifies listeners cleanly.
func (m *Manager) SetHandlers(h LoginHandlers) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.handlers = h
	m.mu.Unlock()
}

// BackendName reports the active master-key backend ("keychain", "file-encrypted", or "memory").
func (m *Manager) BackendName() string {
	if m == nil || m.vault == nil {
		return ""
	}
	return m.vault.BackendName()
}

// Revision returns a monotonically increasing counter bumped on any credential mutation.
func (m *Manager) Revision(_ []Spec) uint64 {
	if m == nil {
		return 0
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.revision
}

func appendUsedBy(list []string, consumer string) ([]string, bool) {
	consumer = strings.TrimSpace(consumer)
	if consumer == "" {
		return list, false
	}
	if slices.Contains(list, consumer) {
		return list, false
	}
	out := make([]string, len(list)+1)
	copy(out, list)
	out[len(list)] = consumer
	sort.Strings(out)
	return out, true
}

func cloneRecordSlices(r Record) Record {
	if len(r.CookieNames) > 0 {
		r.CookieNames = append([]string(nil), r.CookieNames...)
	}
	if len(r.ExpiredCookieNames) > 0 {
		r.ExpiredCookieNames = append([]string(nil), r.ExpiredCookieNames...)
	}
	if len(r.UsedBy) > 0 {
		r.UsedBy = append([]string(nil), r.UsedBy...)
	}
	return r
}

func (m *Manager) effectiveRecordLocked(r Record, now time.Time) Record {
	r = cloneRecordSlices(r)
	p, hasSec := m.secrets[r.Spec.ID]
	applyCookieExpiry(&r, p, hasSec, now)
	return r
}

// RegisterSpecs registers plugin- or component-declared credential specs into
// the metadata index without overwriting existing user secrets or overrides.
func (m *Manager) RegisterSpecs(pluginID string, specs []Spec) {
	if m == nil || len(specs) == 0 {
		return
	}
	pluginID = strings.TrimSpace(pluginID)
	m.mu.Lock()
	changed := false
	backend := m.vault.BackendName()
	for _, raw := range specs {
		sp := raw.Normalized()
		if sp.Validate() != nil {
			continue
		}
		if pluginID != "" && sp.SourcePlugin == "" {
			sp.SourcePlugin = pluginID
		}
		consumer := firstNonEmpty(pluginID, sp.SourcePlugin)
		existing, ok := m.records[sp.ID]
		if !ok {
			p, hasSec := m.secrets[sp.ID]
			rec := Record{
				Spec:           sp,
				Status:         StatusMissing,
				StorageBackend: backend,
			}
			if consumer != "" {
				rec.UsedBy = []string{consumer}
			}
			if hasSec {
				rec.Status = StatusReady
			}
			syncRecordSummary(&rec, p, hasSec)
			m.records[sp.ID] = rec
			changed = true
			continue
		}

		// Always track multi-consumer UsedBy (deduplicated, sorted).
		usedBy := append([]string(nil), existing.UsedBy...)
		usedByChanged := false
		if len(usedBy) == 0 && existing.Spec.SourcePlugin != "" {
			if next, added := appendUsedBy(usedBy, existing.Spec.SourcePlugin); added {
				usedBy = next
				usedByChanged = true
			}
		}
		if consumer != "" {
			if next, added := appendUsedBy(usedBy, consumer); added {
				usedBy = next
				usedByChanged = true
			}
		}

		// Refresh plugin metadata fields while preserving user-modified overrides.
		merged := sp
		if existing.Spec.Name != "" && (merged.Name == "" || existing.UserModified) {
			merged.Name = existing.Spec.Name
		}
		if existing.UserModified {
			if existing.Spec.Provider != "" {
				merged.Provider = existing.Spec.Provider
			}
			if existing.Spec.LoginURL != "" {
				merged.LoginURL = existing.Spec.LoginURL
			}
			if existing.Spec.CDPURL != "" {
				merged.CDPURL = existing.Spec.CDPURL
			}
			if len(existing.Spec.RefreshOn) > 0 {
				merged.RefreshOn = append([]int(nil), existing.Spec.RefreshOn...)
			}
			if existing.Spec.HeaderName != "" {
				merged.HeaderName = existing.Spec.HeaderName
			}
			if existing.Spec.HeaderPrefix != "" {
				merged.HeaderPrefix = existing.Spec.HeaderPrefix
			}
			if existing.Spec.Account != "" {
				merged.Account = existing.Spec.Account
			}
			if existing.Spec.Recover != nil {
				rc := *existing.Spec.Recover
				merged.Recover = &rc
			}
			if existing.Spec.Origin != "" {
				merged.Origin = existing.Spec.Origin
			}
			if existingDoms := existing.Spec.effectiveDomains(); len(existingDoms) > 0 {
				merged.Domains = existingDoms
				if len(existing.Spec.AllowedDomains) > 0 {
					merged.AllowedDomains = append([]string(nil), existingDoms...)
				} else {
					merged.AllowedDomains = nil
				}
			}
		}
		if pluginID != "" && !existing.UserModified {
			merged.SourcePlugin = pluginID
		} else if existing.Spec.SourcePlugin != "" {
			merged.SourcePlugin = existing.Spec.SourcePlugin
		} else if pluginID != "" {
			merged.SourcePlugin = pluginID
		}
		if !specsEqual(existing.Spec, merged) || usedByChanged {
			existing.Spec = merged
			existing.UsedBy = usedBy
			existing.StorageBackend = backend
			m.records[sp.ID] = existing
			changed = true
		}
	}
	var snapshot []Record
	if changed {
		snapshot = m.sortedRecordsLocked()
	}
	m.mu.Unlock()

	if changed {
		_ = m.vault.SaveRecords(snapshot)
	}
}

// List returns non-secret metadata for all known credentials, sorted by ID.
func (m *Manager) List() []Record {
	if m == nil {
		return nil
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Record, 0, len(m.records))
	for _, r := range m.records {
		out = append(out, m.effectiveRecordLocked(r, now))
	}
	sort.Slice(out, func(i, k int) bool {
		return out[i].Spec.ID < out[k].Spec.ID
	})
	return out
}

// Get returns non-secret metadata for one credential ID.
func (m *Manager) Get(id string) (Record, bool) {
	if m == nil {
		return Record{}, false
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.records[strings.TrimSpace(id)]
	if !ok {
		return Record{}, false
	}
	return m.effectiveRecordLocked(r, now), true
}

// GetSecret returns a copy of the stored secret payload for internal runtime use.
func (m *Manager) GetSecret(id string) (SecretPayload, bool) {
	if m == nil {
		return SecretPayload{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.secrets[strings.TrimSpace(id)]
	if ok && len(p.Cookies) > 0 {
		cp := make([]StoredCookie, len(p.Cookies))
		copy(cp, p.Cookies)
		p.Cookies = cp
	}
	return p, ok
}

// StatusMap builds a redacted status map keyed by credential ID for scripts/.bar.
func (m *Manager) StatusMap(specs []Spec) map[string]Status {
	out := make(map[string]Status, len(specs))
	if m == nil {
		return out
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, raw := range specs {
		sp := raw.Normalized()
		if sp.ID == "" {
			continue
		}
		if rec, ok := m.records[sp.ID]; ok {
			out[sp.ID] = m.effectiveRecordLocked(rec, now).ToStatus()
		} else {
			out[sp.ID] = Status{
				ID:       sp.ID,
				Name:     sp.Name,
				Type:     sp.Type,
				Origin:   sp.Origin,
				Provider: sp.Provider,
				Status:   StatusMissing,
			}
		}
	}
	return out
}

// RuntimeDataOf returns the developer-facing runtime object (status + cookies/token)
// for a single stored credential ID.
func (m *Manager) RuntimeDataOf(id string) (RuntimeData, bool) {
	if m == nil {
		return RuntimeData{}, false
	}
	id = strings.TrimSpace(id)
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.records[id]
	if !ok {
		return RuntimeData{}, false
	}
	p, hasSec := m.secrets[id]
	return BuildRuntimeData(m.effectiveRecordLocked(rec, now), p, hasSec), true
}

// RuntimeDataMap returns a map of id -> RuntimeData for all declared specs so
// JS scripts (ctx.credentials) and .bar components ($metrix.credentials) can
// freely inspect status and pick any extracted cookie or token value.
func (m *Manager) RuntimeDataMap(specs []Spec) map[string]RuntimeData {
	out := make(map[string]RuntimeData, len(specs))
	if m == nil {
		return out
	}
	now := time.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, raw := range specs {
		sp := raw.Normalized()
		if sp.ID == "" {
			continue
		}
		if rec, ok := m.records[sp.ID]; ok {
			p, hasSec := m.secrets[sp.ID]
			out[sp.ID] = BuildRuntimeData(m.effectiveRecordLocked(rec, now), p, hasSec)
		} else {
			out[sp.ID] = RuntimeData{
				ID:       sp.ID,
				Name:     sp.Name,
				Type:     sp.Type,
				Origin:   sp.Origin,
				Provider: sp.Provider,
				Status:   StatusMissing,
			}
		}
	}
	return out
}

// BuildRuntimeData constructs a RuntimeData view combining non-secret metadata
// with live decrypted credential values for plugin runtime execution.
func BuildRuntimeData(rec Record, p SecretPayload, hasSec bool) RuntimeData {
	now := time.Now()
	applyCookieExpiry(&rec, p, hasSec, now)
	st := rec.Status
	if st == StatusReady && rec.Expired {
		st = StatusExpired
	}
	rd := RuntimeData{
		ID:                 rec.Spec.ID,
		Name:               rec.Spec.Name,
		Account:            rec.Spec.Account,
		Type:               rec.Spec.Type,
		Origin:             rec.Spec.Origin,
		Provider:           rec.Spec.Provider,
		Status:             st,
		HasSecret:          hasSec,
		CookieCount:        rec.CookieCount,
		CookieNames:        append([]string(nil), rec.CookieNames...),
		EarliestExpiresAt:  rec.EarliestExpiresAt,
		Expired:            rec.Expired,
		ExpiringSoon:       rec.ExpiringSoon,
		ExpiredCookieNames: append([]string(nil), rec.ExpiredCookieNames...),
		UsedBy:             append([]string(nil), rec.UsedBy...),
		UpdatedAt:          rec.UpdatedAt,
		LastSuccessAt:      rec.LastSuccessAt,
		LastError:          rec.LastError,
		LastFailureKind:    rec.LastFailureKind,
		LastRedirectHost:   rec.LastRedirectHost,
		BackoffUntil:       rec.BackoffUntil,
	}
	if !hasSec {
		return rd
	}
	livePayload := p
	if len(p.Cookies) > 0 {
		nowSec := now.Unix()
		active := make([]StoredCookie, 0, len(p.Cookies))
		for _, c := range p.Cookies {
			if c.Expires > 0 && c.Expires <= nowSec {
				continue
			}
			active = append(active, c)
		}
		livePayload.Cookies = active
		if len(active) > 0 {
			// Sort so origin-matching and more specific domain/path cookies win on
			// name collisions while keeping all live cookie names accessible.
			ordered := orderCookiesForOrigin(active, rec.Spec.Origin)
			rd.Cookies, rd.CookieHeader = CookieMap(ordered)
			if rec.Spec.Origin != "" {
				if scoped := CookiesForURL(active, rec.Spec.Origin); len(scoped) > 0 {
					_, rd.CookieHeader = CookieMap(scoped)
				}
			}
		}
	}
	rd.Token = livePayload.Token
	rd.Username = livePayload.Username
	hName, hVal := resolvedHeaderPair(rec.Spec, livePayload)
	rd.HeaderName = hName
	rd.HeaderValue = hVal
	return rd
}

func orderCookiesForOrigin(cookies []StoredCookie, rawOrigin string) []StoredCookie {
	var origHost string
	if u, err := url.Parse(strings.TrimSpace(rawOrigin)); err == nil {
		origHost = strings.ToLower(u.Hostname())
	}
	out := make([]StoredCookie, len(cookies))
	copy(out, cookies)
	sort.SliceStable(out, func(i, j int) bool {
		// Lower priority first so CookieMap's last-write-wins lets the most
		// specific origin cookie win.
		a, b := out[i], out[j]
		aMatch := origHost != "" && cookieDomainMatchesHost(a.Domain, origHost)
		bMatch := origHost != "" && cookieDomainMatchesHost(b.Domain, origHost)
		if aMatch != bMatch {
			return !aMatch
		}
		if len(a.Domain) != len(b.Domain) {
			return len(a.Domain) < len(b.Domain)
		}
		return len(a.Path) < len(b.Path)
	})
	return out
}

// ExpandTemplate replaces {cred.<id>.cookie.<name>}, {cred.<id>.cookieHeader},
// {cred.<id>.token}, and {cred.<id>.header} placeholders inside URLs, headers,
// and request bodies for specs and known stored credentials.
func (m *Manager) ExpandTemplate(s string, specs []Spec) string {
	if m == nil || !strings.Contains(s, "{cred.") {
		return s
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	seen := map[string]bool{}
	var ids []string
	for _, sp := range specs {
		if sp.ID != "" && !seen[sp.ID] {
			seen[sp.ID] = true
			ids = append(ids, sp.ID)
		}
	}
	for id := range m.secrets {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	out := s
	for _, id := range ids {
		p, hasSec := m.secrets[id]
		if !hasSec {
			continue
		}
		rec := m.records[id]
		if rec.Spec.ID == "" {
			rec.Spec.ID = id
		}
		rd := BuildRuntimeData(rec, p, true)
		prefix := "{cred." + id + "."
		if !strings.Contains(out, prefix) {
			continue
		}
		out = strings.ReplaceAll(out, prefix+"cookieHeader}", rd.CookieHeader)
		out = strings.ReplaceAll(out, prefix+"token}", rd.Token)
		if rd.HeaderValue != "" {
			out = strings.ReplaceAll(out, prefix+"header}", rd.HeaderValue)
		} else {
			out = strings.ReplaceAll(out, prefix+"header}", rd.CookieHeader)
		}
		for k, v := range rd.Cookies {
			out = strings.ReplaceAll(out, prefix+"cookie."+k+"}", v)
		}
	}
	return out
}

func resolvedHeaderPair(sp Spec, p SecretPayload) (string, string) {
	typ := p.Type
	if typ == "" {
		typ = sp.Type
	}
	switch typ {
	case TypeCookie:
		if sp.CookieKey != "" {
			for _, c := range p.Cookies {
				if c.Name == sp.CookieKey && c.Value != "" {
					hName := firstNonEmpty(p.HeaderName, sp.HeaderName, "Authorization")
					pref := p.HeaderPrefix
					if pref == "" {
						pref = sp.HeaderPrefix
					}
					return hName, pref + c.Value
				}
			}
		}
		_, hdr := CookieMap(p.Cookies)
		if hdr != "" {
			return "Cookie", hdr
		}
	case TypeBearer:
		if strings.TrimSpace(p.Token) != "" {
			pref := p.HeaderPrefix
			if pref == "" {
				pref = "Bearer "
			}
			return firstNonEmpty(p.HeaderName, "Authorization"), pref + strings.TrimSpace(p.Token)
		}
	case TypeToken, TypeHeader:
		if strings.TrimSpace(p.Token) != "" {
			hName := firstNonEmpty(p.HeaderName, sp.HeaderName, "Authorization")
			pref := p.HeaderPrefix
			if pref == "" {
				pref = sp.HeaderPrefix
			}
			return hName, pref + p.Token
		}
	case TypeBasic:
		if p.Username != "" {
			return "Authorization", "Basic " + base64.StdEncoding.EncodeToString([]byte(p.Username+":"+p.Password))
		}
	}
	return "", ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// SaveSpec creates or updates a credential specification cleanly.
func (m *Manager) SaveSpec(spec Spec) (Record, error) {
	if m == nil {
		return Record{}, errors.New("cred: manager is nil")
	}
	sp := spec.Normalized()
	if err := sp.Validate(); err != nil {
		return Record{}, err
	}

	m.mu.Lock()
	rec, ok := m.records[sp.ID]
	if !ok {
		rec = Record{Status: StatusMissing}
	}
	rec.Spec = sp
	rec.UserModified = true
	if sp.SourcePlugin != "" {
		rec.UsedBy, _ = appendUsedBy(rec.UsedBy, sp.SourcePlugin)
	}
	rec.StorageBackend = m.vault.BackendName()
	p, hasSec := m.secrets[sp.ID]
	if hasSec && rec.Status == StatusMissing {
		rec.Status = StatusReady
	}
	syncRecordSummary(&rec, p, hasSec)
	m.records[sp.ID] = rec
	m.revision++
	recs := m.sortedRecordsLocked()
	onChange := m.handlers.OnChange
	onDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	if err := m.vault.SaveRecords(recs); err != nil {
		return Record{}, err
	}
	m.emitChange(onChange, onDetail, ChangeEvent{
		CredID: sp.ID,
		Source: "spec_save",
		Ready:  rec.Status == StatusReady,
	})
	return rec, nil
}

// SaveSecret validates origin scoping and stores a secret payload in the encrypted vault.
func (m *Manager) emitChange(onChange func(string), onDetail func(ChangeEvent), ev ChangeEvent) {
	if onDetail != nil {
		onDetail(ev)
		return
	}
	if onChange != nil {
		onChange(ev.CredID)
	}
}

func (m *Manager) recordEvent(ev AuthEvent) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.history = appendHistoryLocked(m.history, ev)
	histCopy := make([]AuthEvent, len(m.history))
	copy(histCopy, m.history)
	m.mu.Unlock()
	_ = m.vault.SaveHistory(histCopy)
}

func (m *Manager) SaveSecret(id string, p SecretPayload) (Record, error) {
	return m.saveSecretWithSource(id, p, "manual_import", TriggerUserLogin, "")
}

func (m *Manager) saveSecretWithSource(id string, p SecretPayload, source, trigger, sourcePlugin string) (Record, error) {
	if m == nil {
		return Record{}, errors.New("cred: manager is nil")
	}
	id = strings.TrimSpace(id)

	m.mu.RLock()
	rec, ok := m.records[id]
	m.mu.RUnlock()
	if !ok {
		return Record{}, fmt.Errorf("cred: unknown credential %q", id)
	}

	if p.Type == "" {
		p.Type = rec.Spec.Type
	}
	if p.UpdatedAt == 0 {
		p.UpdatedAt = time.Now().UnixMilli()
	}
	if p.Type == TypeCookie || len(p.Cookies) > 0 {
		selected := rec.Spec.SelectCookies(p.Cookies, false)
		if len(selected) == 0 {
			return Record{}, errors.New("cred: no matching cookies to save")
		}
		p.Cookies = selected
	}
	if err := m.vault.SetSecret(id, p); err != nil {
		return Record{}, err
	}

	nowMs := p.UpdatedAt
	m.mu.Lock()
	rec = m.records[id]
	m.secrets[id] = p
	delete(m.cooldownUntil, id)
	delete(m.cancelCount, id)
	rec.Status = StatusReady
	rec.LastError = ""
	rec.LastStatusCode = 0
	rec.LastFailureKind = ""
	rec.LastRedirectHost = ""
	rec.BackoffUntil = 0
	rec.CancelCount = 0
	rec.LastSuccessAt = nowMs
	if p.Provider != "" {
		rec.LastProvider = p.Provider
	}
	rec.StorageBackend = m.vault.BackendName()
	syncRecordSummary(&rec, p, true)
	m.records[id] = rec
	m.revision++
	recs := m.sortedRecordsLocked()
	onChange := m.handlers.OnChange
	onDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	if err := m.vault.SaveRecords(recs); err != nil {
		return Record{}, err
	}
	if source == "manual_import" {
		m.recordEvent(AuthEvent{
			Timestamp: nowMs,
			CredID:    id,
			Trigger:   trigger,
			Method:    firstNonEmpty(p.Provider, ProviderManual),
			Outcome:   "imported",
		})
	}
	m.emitChange(onChange, onDetail, ChangeEvent{
		CredID:       id,
		Source:       source,
		Trigger:      trigger,
		SourcePlugin: sourcePlugin,
		Ready:        true,
	})
	return rec, nil
}

// ImportManual parses manual input (Cookie, Netscape, curl, Bearer, Token, Basic)
// scoped to the declared credential and stores it in the encrypted vault.
func (m *Manager) ImportManual(id, format, input, username, password, headerName, headerPrefix string) (Record, error) {
	rec, ok := m.Get(id)
	if !ok {
		return Record{}, fmt.Errorf("cred: unknown credential %q", id)
	}
	payload, err := ParseManualImport(rec.Spec, format, input, username, password, headerName, headerPrefix)
	if err != nil {
		return Record{}, err
	}
	return m.SaveSecret(id, payload)
}

// ClearSecret wipes only the stored secret payload while preserving the credential spec.
func (m *Manager) ClearSecret(id string) error {
	if m == nil {
		return nil
	}
	id = strings.TrimSpace(id)
	m.Cancel(id)
	if err := m.vault.DeleteSecret(id); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.secrets, id)
	delete(m.cooldownUntil, id)
	delete(m.cancelCount, id)
	delete(m.recentAttempts, id)
	if rec, ok := m.records[id]; ok {
		rec.Status = StatusMissing
		rec.LastError = ""
		rec.LastStatusCode = 0
		rec.LastFailureKind = ""
		rec.LastRedirectHost = ""
		rec.BackoffUntil = 0
		rec.CancelCount = 0
		syncRecordSummary(&rec, SecretPayload{}, false)
		m.records[id] = rec
	}
	m.revision++
	recs := m.sortedRecordsLocked()
	onChange := m.handlers.OnChange
	onDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	if err := m.vault.SaveRecords(recs); err != nil {
		return err
	}
	m.recordEvent(AuthEvent{CredID: id, Trigger: TriggerUserLogin, Outcome: "cleared"})
	m.emitChange(onChange, onDetail, ChangeEvent{CredID: id, Source: "clear", Trigger: TriggerUserLogin, Ready: false})
	return nil
}

// Delete removes both secret payload and metadata record for id.
func (m *Manager) Delete(id string) error {
	if m == nil {
		return nil
	}
	id = strings.TrimSpace(id)
	m.Cancel(id)
	if err := m.vault.DeleteSecret(id); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.secrets, id)
	delete(m.records, id)
	delete(m.cooldownUntil, id)
	delete(m.cancelCount, id)
	delete(m.recentAttempts, id)
	m.revision++
	recs := m.sortedRecordsLocked()
	onChange := m.handlers.OnChange
	onDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	if err := m.vault.SaveRecords(recs); err != nil {
		return err
	}
	m.emitChange(onChange, onDetail, ChangeEvent{CredID: id, Source: "clear", Trigger: TriggerUserLogin, Ready: false})
	return nil
}

// ApplyRequest injects stored credentials for the matching spec in specs into req.
func (m *Manager) ApplyRequest(req *http.Request, specs []Spec) (*Spec, bool) {
	if m == nil || req == nil || req.URL == nil || len(specs) == 0 {
		return nil, false
	}
	reqURL := req.URL.String()

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, raw := range specs {
		sp := raw.Normalized()
		if rec, ok := m.records[sp.ID]; ok {
			sp = rec.Spec
		}
		if !sp.MatchesURL(reqURL) {
			continue
		}
		p, ok := m.secrets[sp.ID]
		if !ok {
			spCopy := sp
			return &spCopy, false
		}
		applySecretToRequest(req, sp, p)
		spCopy := sp
		return &spCopy, true
	}
	return nil, false
}

func applySecretToRequest(req *http.Request, sp Spec, p SecretPayload) {
	typ := p.Type
	if typ == "" {
		typ = sp.Type
	}
	switch typ {
	case TypeCookie:
		var specOriginHost string
		if u, err := url.Parse(sp.Origin); err == nil {
			specOriginHost = strings.ToLower(u.Hostname())
		}
		matching := matchingCookiesForURL(p.Cookies, req.URL.Hostname(), req.URL.Path, strings.EqualFold(req.URL.Scheme, "https"), specOriginHost)
		if len(matching) > 0 {
			if merged := mergeCookieHeader(req.Header.Get("Cookie"), matching); merged != "" {
				req.Header.Set("Cookie", merged)
			}
		}
		if sp.CookieKey != "" && sp.HeaderName != "" {
			for _, c := range matching {
				if c.Name == sp.CookieKey && c.Value != "" {
					req.Header.Set(sp.HeaderName, sp.HeaderPrefix+c.Value)
					return
				}
			}
			// Fallback to full payload only if CookieKey explicitly targets an SSO cookie.
			for _, c := range p.Cookies {
				if c.Name == sp.CookieKey && c.Value != "" {
					req.Header.Set(sp.HeaderName, sp.HeaderPrefix+c.Value)
					break
				}
			}
		}
	case TypeBearer:
		if strings.TrimSpace(p.Token) == "" {
			return
		}
		pref := p.HeaderPrefix
		if pref == "" {
			pref = "Bearer "
		}
		hName := p.HeaderName
		if hName == "" {
			hName = "Authorization"
		}
		req.Header.Set(hName, pref+strings.TrimSpace(p.Token))
	case TypeToken, TypeHeader:
		if strings.TrimSpace(p.Token) == "" {
			return
		}
		hName := p.HeaderName
		if hName == "" {
			hName = sp.HeaderName
		}
		if hName == "" {
			hName = "Authorization"
		}
		pref := p.HeaderPrefix
		if pref == "" {
			pref = sp.HeaderPrefix
		}
		req.Header.Set(hName, pref+p.Token)
	case TypeBasic:
		if p.Username != "" {
			req.SetBasicAuth(p.Username, p.Password)
		}
	}
}

func matchingCookiesForURL(cookies []StoredCookie, host, path string, isHTTPS bool, specOriginHost string) []StoredCookie {
	host = strings.ToLower(strings.TrimSpace(host))
	if path == "" {
		path = "/"
	}
	nowSec := time.Now().Unix()
	var strict []StoredCookie
	for _, c := range cookies {
		if c.Name == "" {
			continue
		}
		if c.Expires > 0 && c.Expires <= nowSec {
			continue
		}
		if c.Secure && !isHTTPS {
			continue
		}
		dom := strings.ToLower(strings.TrimSpace(c.Domain))
		if dom == "" {
			// Legacy cookie stored without domain: scope only to spec's own origin.
			if specOriginHost != "" && !domainAppliesToHost(host, specOriginHost) {
				continue
			}
		} else if dom != "*" && !cookieDomainMatchesHost(dom, host) {
			continue
		}
		cp := c.Path
		if cp == "" {
			cp = "/"
		}
		if !cookiePathMatches(cp, path) {
			continue
		}
		strict = append(strict, c)
	}
	// RFC 6265 specificity ordering: longest path first, then most specific domain
	// (host-only before parent wildcard), then name.
	sort.SliceStable(strict, func(i, j int) bool {
		a, b := strict[i], strict[j]
		ap, bp := a.Path, b.Path
		if ap == "" {
			ap = "/"
		}
		if bp == "" {
			bp = "/"
		}
		if len(ap) != len(bp) {
			return len(ap) > len(bp)
		}
		aHostOnly := !strings.HasPrefix(a.Domain, ".")
		bHostOnly := !strings.HasPrefix(b.Domain, ".")
		if aHostOnly != bHostOnly {
			return aHostOnly
		}
		if len(a.Domain) != len(b.Domain) {
			return len(a.Domain) > len(b.Domain)
		}
		return a.Name < b.Name
	})
	return strict
}

func cookieDomainMatchesHost(cookieDomain, host string) bool {
	cd := strings.ToLower(strings.TrimSpace(cookieDomain))
	host = strings.ToLower(strings.TrimSpace(host))
	if cd == "" || host == "" {
		return false
	}
	if strings.HasPrefix(cd, ".") {
		base := cd[1:]
		return base != "" && (host == base || strings.HasSuffix(host, cd))
	}
	// Host-only cookie matches exact host strictly (prevents sibling/child overwrite).
	return host == cd
}

func cookiePathMatches(cookiePath, reqPath string) bool {
	if cookiePath == "" || cookiePath == "/" || reqPath == cookiePath {
		return true
	}
	if strings.HasPrefix(reqPath, cookiePath) {
		if strings.HasSuffix(cookiePath, "/") || (len(reqPath) > len(cookiePath) && reqPath[len(cookiePath)] == '/') {
			return true
		}
	}
	return false
}

func mergeCookieHeader(existing string, fresh []StoredCookie) string {
	type pair struct {
		name string
		val  string
	}
	var order []pair
	index := map[string]int{}
	add := func(name, val string, override bool) {
		if name == "" {
			return
		}
		if idx, exists := index[name]; exists {
			if override {
				order[idx].val = val
			}
			return
		}
		index[name] = len(order)
		order = append(order, pair{name: name, val: val})
	}
	// Add existing jar cookies first, then override with domain-matched vault cookies
	// while preserving RFC 6265 specificity order within fresh (first match wins per name).
	for _, part := range strings.Split(existing, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok {
			add(strings.TrimSpace(k), strings.TrimSpace(v), false)
		}
	}
	seenFresh := map[string]bool{}
	for _, c := range fresh {
		if seenFresh[c.Name] {
			continue
		}
		seenFresh[c.Name] = true
		add(c.Name, c.Value, true)
	}
	if len(order) == 0 {
		return ""
	}
	parts := make([]string, 0, len(order))
	for _, kv := range order {
		parts = append(parts, kv.name+"="+kv.val)
	}
	return strings.Join(parts, "; ")
}

// IsAuthenticating reports whether a credential currently has an active
// in-flight login or Ego/CDP cookie sync.
func (m *Manager) IsAuthenticating(id string) bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.inFlight[strings.TrimSpace(id)] != nil
}

// Cancel terminates an active in-flight login or cookie sync for id.
func (m *Manager) Cancel(id string) bool {
	if m == nil {
		return false
	}
	id = strings.TrimSpace(id)
	m.mu.Lock()
	infl := m.inFlight[id]
	var cancel context.CancelFunc
	if infl != nil {
		infl.cancelledByUser = true
		cancel = infl.cancel
	}
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return infl != nil
}

// CancelAll terminates every active in-flight credential login or cookie sync.
func (m *Manager) CancelAll() int {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(m.inFlight))
	count := len(m.inFlight)
	for _, infl := range m.inFlight {
		infl.cancelledByUser = true
		if infl.cancel != nil {
			cancels = append(cancels, infl.cancel)
		}
	}
	m.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	return count
}

// ClearBackoff resets any active failure/cancel cooldown and cancel counter
// for id, persists the updated metadata, and emits a status/history update.
func (m *Manager) ClearBackoff(id string) {
	if m == nil {
		return
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	m.mu.Lock()
	_, hadCooldown := m.cooldownUntil[id]
	_, hadCancel := m.cancelCount[id]
	delete(m.cooldownUntil, id)
	delete(m.cancelCount, id)
	delete(m.recentAttempts, id)
	rec, ok := m.records[id]
	recChanged := false
	if ok {
		if rec.BackoffUntil != 0 || rec.CancelCount != 0 {
			rec.BackoffUntil = 0
			rec.CancelCount = 0
			recChanged = true
		}
		if recChanged || hadCooldown || hadCancel {
			m.records[id] = rec
		}
	}
	changed := hadCooldown || hadCancel || recChanged
	var recs []Record
	var onChange func(string)
	var onDetail func(ChangeEvent)
	ready := false
	if ok || changed {
		if ok {
			eff := m.effectiveRecordLocked(rec, time.Now())
			ready = eff.Status == StatusReady && eff.HasSecret && !eff.Expired
		}
		m.revision++
		recs = m.sortedRecordsLocked()
		onChange = m.handlers.OnChange
		onDetail = m.handlers.OnChangeDetail
	}
	m.mu.Unlock()

	if !ok && !changed {
		return
	}
	_ = m.vault.SaveRecords(recs)
	m.recordEvent(AuthEvent{
		CredID:  id,
		Trigger: TriggerUserLogin,
		Outcome: "backoff_cleared",
	})
	m.emitChange(onChange, onDetail, ChangeEvent{
		CredID:  id,
		Source:  "status",
		Trigger: TriggerUserLogin,
		Ready:   ready,
	})
}

// SyncCookies executes a tracked, cancellable Ego/CDP cookie sync for an
// existing credential without overwriting its saved provider or CDPURL.
func (m *Manager) SyncCookies(ctx context.Context, id, provider, cdpURL string) (Record, error) {
	if m == nil {
		return Record{}, errors.New("cred: manager is nil")
	}
	id = strings.TrimSpace(id)
	rec, ok := m.Get(id)
	if !ok {
		return Record{}, fmt.Errorf("cred: unknown credential %q", id)
	}
	prov := strings.ToLower(strings.TrimSpace(provider))
	if prov == "" {
		prov = ProviderEgo
	}
	if prov != ProviderEgo && prov != ProviderCDP {
		return Record{}, fmt.Errorf("cred: SyncCookies supports only ego or cdp, got %q", prov)
	}
	sp := rec.Spec
	sp.Provider = prov
	if cu := strings.TrimSpace(cdpURL); cu != "" {
		sp.CDPURL = cu
	}
	if _, err := m.Acquire(ctx, sp, 0, true); err != nil {
		return Record{}, err
	}
	updated, _ := m.Get(id)
	return updated, nil
}

// EnsureReady returns the stored secret immediately when the credential is
// already ready and not expired; otherwise it runs single-flight acquisition/recovery.
func (m *Manager) EnsureReady(ctx context.Context, rawSpec Spec, opts AcquireOptions) (SecretPayload, error) {
	if m == nil {
		return SecretPayload{}, errors.New("cred: manager is nil")
	}
	sp := rawSpec.Normalized()
	if rec, ok := m.Get(sp.ID); ok && rec.Status == StatusReady && rec.HasSecret && !rec.Expired {
		if sec, has := m.GetSecret(sp.ID); has {
			if !isCookieSecretPayload(rec.Spec, sec) || !evaluateCookieExpiry(sec.Cookies, requiredCookiesForSpec(rec.Spec), time.Now()).Expired {
				return sec, nil
			}
		}
	}
	if opts.Trigger == "" {
		opts.Trigger = TriggerUserLogin
	}
	return m.AcquireWithOptions(ctx, sp, opts)
}

// Refresh proactively refreshes a credential via single-flight acquisition,
// preferring silent refresh when configured on the spec (unless overridden).
func (m *Manager) Refresh(ctx context.Context, rawSpec Spec, opts AcquireOptions) (SecretPayload, error) {
	if opts.Trigger == "" {
		opts.Trigger = TriggerManualRefresh
	}
	return m.AcquireWithOptions(ctx, rawSpec, opts)
}

// Acquire executes the configured credential provider with single-flight
// deduplication and failure/cancel cooldown protection.
func (m *Manager) Acquire(ctx context.Context, rawSpec Spec, triggerStatus int, forceInteractive bool) (SecretPayload, error) {
	trigger := TriggerFromContext(ctx)
	if forceInteractive {
		trigger = TriggerUserLogin
	}
	return m.AcquireWithOptions(ctx, rawSpec, AcquireOptions{
		Trigger:          trigger,
		ForceInteractive: forceInteractive,
		Source:           "ui_login",
		SourcePlugin:     SourcePluginFromContext(ctx),
		TriggerStatus:    triggerStatus,
	})
}

// AcquireWithOptions executes single-flight credential acquisition with full
// trigger, silent-refresh fallback, rate limiting, exponential backoff, and
// redacted observability history.
func (m *Manager) AcquireWithOptions(ctx context.Context, rawSpec Spec, opts AcquireOptions) (SecretPayload, error) {
	payload, ev, record, err := m.acquireInternal(ctx, rawSpec, opts)
	if record {
		m.recordEvent(ev)
	}
	return payload, err
}

func (m *Manager) acquireInternal(ctx context.Context, rawSpec Spec, opts AcquireOptions) (SecretPayload, AuthEvent, bool, error) {
	started := time.Now()
	ev := AuthEvent{
		Timestamp:     started.UnixMilli(),
		CredID:        strings.TrimSpace(rawSpec.ID),
		Trigger:       firstNonEmpty(opts.Trigger, TriggerFromContext(ctx), TriggerAuto),
		OriginURL:     opts.OriginURL,
		HTTPStatus:    opts.TriggerStatus,
		FailureKind:   opts.FailureKind,
		FailureDetail: opts.FailureDetail,
		RedirectHost:  opts.RedirectHost,
	}
	if m == nil {
		return SecretPayload{}, ev, false, errors.New("cred: manager is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sp := rawSpec.Normalized()
	ev.CredID = sp.ID
	if err := sp.Validate(); err != nil {
		ev.Outcome = "failed"
		ev.Error = err.Error()
		return SecretPayload{}, ev, true, err
	}
	if _, exists := m.Get(sp.ID); !exists {
		m.RegisterSpecs(sp.SourcePlugin, []Spec{sp})
	}

	wantsInteractive := opts.ForceInteractive || ev.Trigger == TriggerUserLogin

	m.mu.Lock()
	for {
		if rec, ok := m.records[sp.ID]; ok {
			runSpec := rec.Spec
			if strings.TrimSpace(rawSpec.Provider) != "" {
				runSpec.Provider = strings.ToLower(strings.TrimSpace(rawSpec.Provider))
			}
			if strings.TrimSpace(rawSpec.CDPURL) != "" {
				runSpec.CDPURL = strings.TrimRight(strings.TrimSpace(rawSpec.CDPURL), "/")
			}
			if len(rawSpec.Invalidate) > 0 {
				runSpec.Invalidate = rawSpec.Invalidate
			}
			if rawSpec.Recover != nil {
				runSpec.Recover = rawSpec.Recover
			}
			sp = runSpec
		}

		// Single-flight deduplication: concurrent callers share the exact same
		// in-flight login, except when an interactive user login upgrades an
		// in-flight silent background refresh.
		infl, busy := m.inFlight[sp.ID]
		if !busy {
			break
		}
		if wantsInteractive && infl.silent && !infl.forcedInteractive {
			infl.supersededByUpgrade = true
			cancelSilent := infl.cancel
			doneSilent := infl.done
			m.mu.Unlock()
			if cancelSilent != nil {
				cancelSilent()
			}
			select {
			case <-doneSilent:
				if infl.err == nil {
					ev.DurationMs = time.Since(started).Milliseconds()
					ev.Method = infl.method
					ev.Outcome = "recovered"
					return infl.payload, ev, false, nil
				}
			case <-ctx.Done():
				return SecretPayload{}, ev, false, ctx.Err()
			}
			m.mu.Lock()
			continue
		}
		m.mu.Unlock()
		select {
		case <-infl.done:
			ev.DurationMs = time.Since(started).Milliseconds()
			ev.Method = infl.method
			if infl.err == nil {
				ev.Outcome = "recovered"
			} else {
				ev.Outcome = "failed"
				ev.Error = infl.err.Error()
			}
			// Leader already recorded the event; follower does not duplicate history.
			return infl.payload, ev, false, infl.err
		case <-ctx.Done():
			return SecretPayload{}, ev, false, ctx.Err()
		}
	}

	now := time.Now()
	if !wantsInteractive {
		if until, cooling := m.cooldownUntil[sp.ID]; cooling && now.Before(until) {
			lastErr := ""
			if rec, ok := m.records[sp.ID]; ok {
				lastErr = rec.LastError
			}
			m.mu.Unlock()
			if lastErr == "" {
				lastErr = "credential refresh cooling down"
			}
			ev.Outcome = "backoff"
			ev.Error = lastErr
			return SecretPayload{}, ev, false, errors.New(lastErr)
		}
		// Sliding-window rate limit for automatic recoveries (max 4/min).
		cutoff := now.Add(-time.Minute)
		var kept []time.Time
		for _, ts := range m.recentAttempts[sp.ID] {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		if len(kept) >= maxAutoAttemptsPerMinute {
			m.recentAttempts[sp.ID] = kept
			m.mu.Unlock()
			ev.Outcome = "rate_limited"
			ev.Error = ErrRateLimited.Error()
			return SecretPayload{}, ev, true, ErrRateLimited
		}
		m.recentAttempts[sp.ID] = append(kept, now)
	}

	if sp.Provider == ProviderManual {
		if rec, ok := m.records[sp.ID]; ok {
			rec.Status = StatusPendingLogin
			rec.LastStatusCode = opts.TriggerStatus
			rec.LastFailureKind = opts.FailureKind
			rec.LastRedirectHost = opts.RedirectHost
			rec.LastError = "credential requires manual import in Credentials settings"
			m.records[sp.ID] = rec
		}
		recs := m.sortedRecordsLocked()
		m.mu.Unlock()
		_ = m.vault.SaveRecords(recs)
		ev.Method = ProviderManual
		ev.Outcome = "pending_login"
		ev.Error = "credential requires manual import"
		return SecretPayload{}, ev, true, errors.New("credential requires manual import")
	}

	// Determine silent vs interactive strategy.
	trySilent := sp.Recover.ShouldTrySilent()
	if opts.SilentOverride != nil {
		trySilent = *opts.SilentOverride
	} else if wantsInteractive {
		// Explicit manual login opens the window directly unless silent was requested.
		trySilent = false
	}
	allowInteractive := wantsInteractive ||
		ev.Trigger == TriggerManualRefresh ||
		ev.Trigger == TriggerMCP ||
		sp.Recover.AllowsPromptOnAuto()
	if opts.AllowInteractive != nil {
		allowInteractive = *opts.AllowInteractive
	}

	methodName := sp.Provider
	if sp.Provider == ProviderWebView && trySilent {
		methodName = "silent_webview"
	}
	ev.Method = methodName

	handlers := m.handlers
	timeout := m.InteractiveTimeout
	if timeout <= 0 {
		timeout = defaultInteractiveTimeout
	}
	cooldown := m.Cooldown
	acquireCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	acquireCtx = WithSilentMode(acquireCtx, trySilent, allowInteractive, sp.Recover.EffectiveSilentTimeout())

	infl := &inflightAuth{
		done:              make(chan struct{}),
		cancel:            cancel,
		provider:          sp.Provider,
		method:            methodName,
		startedAt:         started,
		silent:            trySilent,
		forcedInteractive: wantsInteractive,
	}
	m.inFlight[sp.ID] = infl
	if rec, ok := m.records[sp.ID]; ok {
		rec.Status = StatusAuthenticating
		rec.LastStatusCode = opts.TriggerStatus
		if opts.FailureKind != "" {
			rec.LastFailureKind = opts.FailureKind
		}
		if opts.RedirectHost != "" {
			rec.LastRedirectHost = opts.RedirectHost
		}
		rec.LastError = ""
		m.records[sp.ID] = rec
	}
	m.revision++
	onStartChange := m.handlers.OnChange
	onStartDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	m.emitChange(onStartChange, onStartDetail, ChangeEvent{
		CredID:       sp.ID,
		Source:       "status",
		Trigger:      ev.Trigger,
		SourcePlugin: opts.SourcePlugin,
		Ready:        false,
	})

	payload, err := dispatchProvider(acquireCtx, sp, handlers)
	ev.DurationMs = time.Since(started).Milliseconds()
	if payload.Provider != "" {
		ev.Method = payload.Provider
		if trySilent && payload.Provider == ProviderWebView {
			ev.Method = "silent_webview"
		}
	}

	if err == nil {
		src := opts.Source
		if src == "" {
			src = "ui_login"
		}
		_, saveErr := m.saveSecretWithSource(sp.ID, payload, src, ev.Trigger, opts.SourcePlugin)
		if saveErr != nil {
			err = saveErr
		} else {
			m.mu.Lock()
			if m.inFlight[sp.ID] == infl {
				delete(m.inFlight, sp.ID)
			}
			infl.payload = payload
			infl.method = ev.Method
			infl.err = nil
			close(infl.done)
			m.mu.Unlock()
			ev.Outcome = "recovered"
			return payload, ev, true, nil
		}
	}

	m.mu.Lock()
	if infl.supersededByUpgrade {
		if !errors.Is(err, context.Canceled) {
			err = fmt.Errorf("cred: upgraded to interactive login: %w", context.Canceled)
		}
		if m.inFlight[sp.ID] == infl {
			delete(m.inFlight, sp.ID)
		}
		infl.payload = SecretPayload{}
		infl.method = ev.Method
		infl.err = err
		close(infl.done)
		m.mu.Unlock()
		ev.Outcome = "cancelled"
		ev.Error = RedactText(err.Error())
		return SecretPayload{}, ev, false, err
	}
	cancelledByAPI := infl.cancelledByUser || (errors.Is(err, context.Canceled) && !errors.Is(err, ErrUserCancelled)) || errors.Is(acquireCtx.Err(), context.Canceled)
	cancelledByUser := errors.Is(err, ErrUserCancelled) || isLegacyUserCancelErr(err)
	silentFailed := errors.Is(err, ErrSilentRefreshFailed)

	switch {
	case cancelledByAPI:
		if !errors.Is(err, context.Canceled) {
			err = fmt.Errorf("cred: cancelled: %w", context.Canceled)
		}
		if rec, ok := m.records[sp.ID]; ok {
			if rec.HasSecret {
				rec.Status = StatusReady
			} else {
				rec.Status = StatusMissing
			}
			rec.LastError = ""
			m.records[sp.ID] = rec
		}
		ev.Outcome = "cancelled"
		ev.Error = RedactText(err.Error())

	case cancelledByUser:
		n := m.cancelCount[sp.ID] + 1
		m.cancelCount[sp.ID] = n
		baseDur, maxDur := sp.Recover.EffectiveBackoffBounds(true, cooldown)
		backoff := expBackoff(baseDur, maxDur, n)
		until := time.Now().Add(backoff)
		m.cooldownUntil[sp.ID] = until
		if rec, ok := m.records[sp.ID]; ok {
			rec.Status = StatusPendingLogin
			rec.LastStatusCode = opts.TriggerStatus
			if opts.FailureKind != "" {
				rec.LastFailureKind = opts.FailureKind
			}
			if opts.RedirectHost != "" {
				rec.LastRedirectHost = opts.RedirectHost
			}
			rec.CancelCount = n
			rec.BackoffUntil = until.UnixMilli()
			rec.LastError = RedactText(err.Error())
			m.records[sp.ID] = rec
		}
		ev.Outcome = "cancelled"
		ev.Error = RedactText(err.Error())

	case silentFailed:
		baseDur, maxDur := sp.Recover.EffectiveBackoffBounds(false, max(cooldown, 60*time.Second))
		until := time.Now().Add(min(baseDur, maxDur))
		m.cooldownUntil[sp.ID] = until
		if rec, ok := m.records[sp.ID]; ok {
			rec.Status = StatusPendingLogin
			rec.LastStatusCode = opts.TriggerStatus
			if opts.FailureKind != "" {
				rec.LastFailureKind = opts.FailureKind
			}
			if opts.RedirectHost != "" {
				rec.LastRedirectHost = opts.RedirectHost
			}
			rec.BackoffUntil = until.UnixMilli()
			rec.LastError = RedactText(err.Error())
			m.records[sp.ID] = rec
		}
		ev.Outcome = "pending_login"
		ev.Error = RedactText(err.Error())

	default:
		baseDur, maxDur := sp.Recover.EffectiveBackoffBounds(false, cooldown)
		if baseDur > 0 {
			until := time.Now().Add(min(baseDur, maxDur))
			m.cooldownUntil[sp.ID] = until
			if rec, ok := m.records[sp.ID]; ok {
				rec.BackoffUntil = until.UnixMilli()
				m.records[sp.ID] = rec
			}
		}
		if rec, ok := m.records[sp.ID]; ok {
			if rec.HasSecret {
				rec.Status = StatusExpired
			} else {
				rec.Status = StatusError
			}
			rec.LastStatusCode = opts.TriggerStatus
			if opts.FailureKind != "" {
				rec.LastFailureKind = opts.FailureKind
			}
			if opts.RedirectHost != "" {
				rec.LastRedirectHost = opts.RedirectHost
			}
			rec.LastError = RedactText(err.Error())
			m.records[sp.ID] = rec
		}
		ev.Outcome = "failed"
		ev.Error = RedactText(err.Error())
	}

	recs := m.sortedRecordsLocked()
	m.revision++
	if m.inFlight[sp.ID] == infl {
		delete(m.inFlight, sp.ID)
	}
	infl.payload = payload
	infl.method = ev.Method
	infl.err = err
	close(infl.done)
	onChange := m.handlers.OnChange
	onDetail := m.handlers.OnChangeDetail
	m.mu.Unlock()

	_ = m.vault.SaveRecords(recs)
	m.emitChange(onChange, onDetail, ChangeEvent{
		CredID:       sp.ID,
		Source:       "status",
		Trigger:      ev.Trigger,
		SourcePlugin: opts.SourcePlugin,
		Ready:        false,
	})
	return payload, ev, true, err
}

func isLegacyUserCancelErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "user cancelled") || strings.Contains(msg, "用户取消")
}

func expBackoff(base, maxDur time.Duration, attempt int) time.Duration {
	if base <= 0 {
		return 0
	}
	if attempt < 1 {
		attempt = 1
	}
	d := base
	for i := 1; i < attempt && d < maxDur; i++ {
		if d > maxDur/2 {
			return maxDur
		}
		d *= 2
	}
	if maxDur > 0 && d > maxDur {
		return maxDur
	}
	return d
}

func dispatchProvider(ctx context.Context, sp Spec, h LoginHandlers) (SecretPayload, error) {
	if ctx != nil && ctx.Err() != nil {
		return SecretPayload{}, ctx.Err()
	}
	switch sp.Provider {
	case ProviderWebView:
		if h.WebView != nil {
			return h.WebView(ctx, sp)
		}
		if h.Browser != nil {
			return h.Browser(ctx, sp)
		}
		return SecretPayload{}, errors.New("webview login is only available in desktop UI mode")
	case ProviderBrowser:
		if h.Browser != nil {
			return h.Browser(ctx, sp)
		}
		return SecretPayload{}, errors.New("system browser login handler is unavailable")
	case ProviderEgo:
		if h.Ego != nil {
			return h.Ego(ctx, sp)
		}
		return FetchEgoCookies(ctx, sp)
	case ProviderCDP:
		if h.CDP != nil {
			return h.CDP(ctx, sp)
		}
		return FetchCDPCookies(ctx, sp.CDPURL, sp)
	default:
		return SecretPayload{}, fmt.Errorf("unsupported provider %q", sp.Provider)
	}
}

// AuthTransport wraps an http.RoundTripper to inject stored credentials, intercept
// configured auth failures (401/403), run single-flight host authentication, and
// retry the original HTTP request once.
type AuthTransport struct {
	Base               http.RoundTripper
	Manager            *Manager
	Specs              []Spec
	AttemptTimeout     time.Duration
	InteractiveTimeout time.Duration
	OnAcquired         func(Spec, SecretPayload)
}

// HandlesPerAttemptTimeout signals callers (such as engine.FetchRequests) that
// AuthTransport manages per-HTTP-attempt deadlines itself so interactive
// logins can run past short single-request timeouts.
func (t *AuthTransport) HandlesPerAttemptTimeout() bool { return true }

// WrapClient clones base with AuthTransport scoped to specs. It moves base.Timeout
// into per-attempt timeouts so interactive WebView/Browser logins are not
// prematurely cancelled by http.Client.Timeout.
func (m *Manager) WrapClient(base *http.Client, specs []Spec, onAcquired func(Spec, SecretPayload)) *http.Client {
	if base == nil {
		base = &http.Client{Timeout: defaultAttemptTimeout}
	}
	clone := *base
	attemptTimeout := clone.Timeout
	if attemptTimeout <= 0 {
		attemptTimeout = defaultAttemptTimeout
	}
	clone.Timeout = 0
	baseRT := clone.Transport
	if baseRT == nil {
		baseRT = http.DefaultTransport
	}
	interTimeout := defaultInteractiveTimeout
	if m != nil && m.InteractiveTimeout > 0 {
		interTimeout = m.InteractiveTimeout
	}
	specsCopy := make([]Spec, len(specs))
	for i, s := range specs {
		specsCopy[i] = s.Normalized()
	}
	transport := &AuthTransport{
		Base:               baseRT,
		Manager:            m,
		Specs:              specsCopy,
		AttemptTimeout:     attemptTimeout,
		InteractiveTimeout: interTimeout,
		OnAcquired:         onAcquired,
	}
	clone.Transport = transport
	prevCheckRedirect := clone.CheckRedirect
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		// When an SSO 3xx redirect was already intercepted by AuthTransport and
		// recovery was deferred/failed (e.g. pending_login or backoff), stop
		// http.Client from following Location onto the external SSO login page.
		if req != nil && req.Response != nil && len(via) > 0 {
			if _, match := transport.matchAuthFailure(via[len(via)-1].URL, req.Response); match.Matched && match.Kind == FailureSSORedirect {
				return http.ErrUseLastResponse
			}
		}
		if prevCheckRedirect != nil {
			return prevCheckRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &clone
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	baseRT := t.Base
	if baseRT == nil {
		baseRT = http.DefaultTransport
	}
	if req == nil || t.Manager == nil || len(t.Specs) == 0 {
		return baseRT.RoundTrip(req)
	}

	var bodyBuf []byte
	var canReplayBody bool
	if req.Body != nil && req.GetBody == nil {
		limited := io.LimitReader(req.Body, maxReplayRequestBody+1)
		b, err := io.ReadAll(limited)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(b) <= maxReplayRequestBody {
			bodyBuf = b
			canReplayBody = true
			req.Body = io.NopCloser(bytes.NewReader(bodyBuf))
		} else {
			req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(b), req.Body))
		}
	} else {
		canReplayBody = true
	}

	req1, cancel1 := t.prepareAttempt(req, req.Context(), bodyBuf, canReplayBody)
	attemptStart := time.Now()
	resp, err := baseRT.RoundTrip(req1)
	if err != nil {
		cancel1()
		// Network failures (timeout, DNS, TLS, reset) MUST NOT mark a valid
		// credential as expired; record a redacted network event and return.
		if sp, ok := t.matchingSpec(req.URL.String()); ok {
			t.Manager.recordEvent(AuthEvent{
				Timestamp:   attemptStart.UnixMilli(),
				CredID:      sp.ID,
				Trigger:     TriggerFromContext(req.Context()),
				OriginURL:   req.URL.String(),
				FailureKind: FailureNetwork,
				DurationMs:  time.Since(attemptStart).Milliseconds(),
				Outcome:     "network_error",
				Error:       err.Error(),
			})
		}
		return nil, err
	}

	matchedSpec, invMatch := t.matchAuthFailure(req.URL, resp)
	if !invMatch.Matched || !canReplayBody {
		resp.Body = &cancelOnCloseReadCloser{ReadCloser: resp.Body, cancel: cancel1}
		return resp, nil
	}

	maxReplays := matchedSpec.Recover.EffectiveMaxReplays()
	if maxReplays <= 0 {
		t.Manager.recordEvent(AuthEvent{
			Timestamp:     attemptStart.UnixMilli(),
			CredID:        matchedSpec.ID,
			Trigger:       TriggerFromContext(req.Context()),
			OriginURL:     req.URL.String(),
			HTTPStatus:    invMatch.StatusCode,
			FailureKind:   invMatch.Kind,
			FailureDetail: invMatch.Detail,
			RedirectHost:  invMatch.RedirectHost,
			DurationMs:    time.Since(attemptStart).Milliseconds(),
			Outcome:       "failed",
			Error:         "replay disabled by recover policy",
		})
		resp.Body = &cancelOnCloseReadCloser{ReadCloser: resp.Body, cancel: cancel1}
		return resp, nil
	}

	// Buffer a small portion of the auth-failure body so if interactive auth is
	// cancelled/unavailable/manual we still return the original HTTP response cleanly.
	errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxBufferedErrorBody))
	_ = resp.Body.Close()
	cancel1()

	interTimeout := t.InteractiveTimeout
	if interTimeout <= 0 {
		interTimeout = defaultInteractiveTimeout
	}
	acquireCtx, acquireCancel := context.WithTimeout(context.WithoutCancel(req.Context()), interTimeout)
	acqOpts := AcquireOptions{
		Trigger:       TriggerFromContext(req.Context()),
		Source:        "roundtrip_recover",
		SourcePlugin:  firstNonEmpty(SourcePluginFromContext(req.Context()), matchedSpec.SourcePlugin),
		OriginURL:     req.URL.String(),
		TriggerStatus: invMatch.StatusCode,
		FailureKind:   invMatch.Kind,
		FailureDetail: invMatch.Detail,
		RedirectHost:  invMatch.RedirectHost,
	}
	payload, ev, shouldRecord, acqErr := t.Manager.acquireInternal(acquireCtx, matchedSpec, acqOpts)
	acquireCancel()
	if acqErr != nil {
		if shouldRecord {
			t.Manager.recordEvent(ev)
		}
		resp.Body = io.NopCloser(bytes.NewReader(errBody))
		return resp, nil
	}

	if t.OnAcquired != nil {
		t.OnAcquired(matchedSpec, payload)
	}

	// Replay original request with newly acquired credentials (bounded by maxReplays).
	var resp2 *http.Response
	var err2 error
	for attempt := 0; attempt < maxReplays; attempt++ {
		req2, cancel2 := t.prepareAttempt(req, context.WithoutCancel(req.Context()), bodyBuf, canReplayBody)
		resp2, err2 = baseRT.RoundTrip(req2)
		if err2 != nil {
			cancel2()
			okFlag := false
			ev.ReplayOK = &okFlag
			ev.Error = err2.Error()
			if shouldRecord {
				t.Manager.recordEvent(ev)
			}
			return nil, err2
		}
		replayCheck := matchedSpec.MatchInvalidation(req.URL, resp2)
		ev.ReplayStatus = resp2.StatusCode
		if !replayCheck.Matched {
			okFlag := true
			ev.ReplayOK = &okFlag
			if shouldRecord {
				t.Manager.recordEvent(ev)
			}
			resp2.Body = &cancelOnCloseReadCloser{ReadCloser: resp2.Body, cancel: cancel2}
			return resp2, nil
		}
		if attempt+1 < maxReplays {
			_ = resp2.Body.Close()
			cancel2()
			continue
		}
		okFlag := false
		ev.ReplayOK = &okFlag
		ev.Outcome = "failed"
		ev.Error = "replayed request still failed auth: " + replayCheck.Detail
		if shouldRecord {
			t.Manager.recordEvent(ev)
		}
		resp2.Body = &cancelOnCloseReadCloser{ReadCloser: resp2.Body, cancel: cancel2}
		return resp2, nil
	}
	return resp2, err2
}

func (t *AuthTransport) prepareAttempt(orig *http.Request, parentCtx context.Context, bodyBuf []byte, canReplay bool) (*http.Request, context.CancelFunc) {
	timeout := t.AttemptTimeout
	if timeout <= 0 {
		timeout = defaultAttemptTimeout
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	r := orig.Clone(ctx)
	if orig.Body != nil {
		if orig.GetBody != nil {
			if nb, err := orig.GetBody(); err == nil {
				r.Body = nb
			}
		} else if canReplay && bodyBuf != nil {
			r.Body = io.NopCloser(bytes.NewReader(bodyBuf))
		}
	}
	t.Manager.ApplyRequest(r, t.Specs)
	return r, cancel
}

func (t *AuthTransport) matchingSpec(rawURL string) (Spec, bool) {
	t.Manager.mu.RLock()
	defer t.Manager.mu.RUnlock()
	for _, raw := range t.Specs {
		sp := raw.Normalized()
		if rec, ok := t.Manager.records[sp.ID]; ok {
			sp = rec.Spec
		}
		if sp.MatchesURL(rawURL) {
			return sp, true
		}
	}
	return Spec{}, false
}

func (t *AuthTransport) matchAuthFailure(reqURL *url.URL, resp *http.Response) (Spec, InvalidationMatch) {
	if reqURL == nil || resp == nil {
		return Spec{}, InvalidationMatch{}
	}
	rawURL := reqURL.String()
	t.Manager.mu.RLock()
	defer t.Manager.mu.RUnlock()
	for _, raw := range t.Specs {
		sp := raw.Normalized()
		if rec, ok := t.Manager.records[sp.ID]; ok {
			sp = rec.Spec
		}
		if !sp.MatchesURL(rawURL) {
			continue
		}
		if m := sp.MatchInvalidation(reqURL, resp); m.Matched {
			return sp, m
		}
	}
	return Spec{}, InvalidationMatch{}
}

type cancelOnCloseReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnCloseReadCloser) Close() error {
	err := c.ReadCloser.Close()
	if c.cancel != nil {
		c.cancel()
	}
	return err
}

func (m *Manager) sortedRecordsLocked() []Record {
	out := make([]Record, 0, len(m.records))
	for _, r := range m.records {
		out = append(out, r)
	}
	sort.Slice(out, func(i, k int) bool {
		return out[i].Spec.ID < out[k].Spec.ID
	})
	return out
}

func syncRecordSummary(r *Record, p SecretPayload, hasSec bool) {
	r.HasSecret = hasSec
	if !hasSec {
		r.CookieCount = 0
		r.CookieNames = nil
		r.EarliestExpiresAt = 0
		r.Expired = false
		r.ExpiringSoon = false
		r.ExpiredCookieNames = nil
		r.TokenPreview = ""
		return
	}
	r.UpdatedAt = p.UpdatedAt
	r.CookieCount = len(p.Cookies)
	if len(p.Cookies) > 0 {
		names := make([]string, 0, len(p.Cookies))
		for _, c := range p.Cookies {
			if c.Name != "" && !slices.Contains(names, c.Name) {
				names = append(names, c.Name)
			}
		}
		sort.Strings(names)
		r.CookieNames = names
	} else {
		r.CookieNames = nil
	}
	applyCookieExpiry(r, p, true, time.Now())
	switch {
	case p.Token != "":
		r.TokenPreview = RedactToken(p.Token)
	case p.Username != "":
		r.TokenPreview = p.Username + ":•••"
	default:
		r.TokenPreview = ""
	}
}

func specsEqual(a, b Spec) bool {
	if a.ID != b.ID || a.Name != b.Name || a.Account != b.Account || a.Type != b.Type || a.Origin != b.Origin ||
		a.Provider != b.Provider || a.LoginURL != b.LoginURL || a.CookieKey != b.CookieKey ||
		a.HeaderName != b.HeaderName || a.HeaderPrefix != b.HeaderPrefix || a.CDPURL != b.CDPURL ||
		a.SourcePlugin != b.SourcePlugin {
		return false
	}
	if !slices.Equal(a.RefreshOn, b.RefreshOn) || !slices.Equal(a.Cookies, b.Cookies) ||
		!slices.Equal(a.effectiveDomains(), b.effectiveDomains()) {
		return false
	}
	if len(a.Invalidate) != len(b.Invalidate) {
		return false
	}
	for i := range a.Invalidate {
		ra, rb := a.Invalidate[i], b.Invalidate[i]
		if !slices.Equal(ra.Status, rb.Status) || !slices.Equal(ra.RedirectHosts, rb.RedirectHosts) ||
			ra.RedirectURLIncludes != rb.RedirectURLIncludes || !slices.Equal(ra.ContentTypes, rb.ContentTypes) ||
			ra.BodyContains != rb.BodyContains || ra.JSONPath != rb.JSONPath ||
			!slices.Equal(ra.JSONCodes, rb.JSONCodes) || ra.JSONFieldMissing != rb.JSONFieldMissing {
			return false
		}
	}
	if (a.Recover == nil) != (b.Recover == nil) {
		return false
	}
	if a.Recover != nil && b.Recover != nil {
		if a.Recover.Replay != b.Recover.Replay || a.Recover.MaxReplays != b.Recover.MaxReplays ||
			a.Recover.SilentTimeoutMs != b.Recover.SilentTimeoutMs ||
			a.Recover.BackoffInitialSec != b.Recover.BackoffInitialSec ||
			a.Recover.BackoffMaxSec != b.Recover.BackoffMaxSec ||
			!boolPtrEqual(a.Recover.Silent, b.Recover.Silent) ||
			!boolPtrEqual(a.Recover.PromptOnAuto, b.Recover.PromptOnAuto) {
			return false
		}
	}
	if (a.Ready == nil) != (b.Ready == nil) {
		return false
	}
	if a.Ready != nil && b.Ready != nil {
		if a.Ready.URLIncludes != b.Ready.URLIncludes ||
			a.Ready.TitleIncludes != b.Ready.TitleIncludes ||
			!slices.Equal(a.Ready.HasCookies, b.Ready.HasCookies) {
			return false
		}
	}
	return true
}

func boolPtrEqual(a, b *bool) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
