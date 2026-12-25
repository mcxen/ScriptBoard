package bar

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/netprobe"
)

// SourceError is visible to scripts. Never include request URLs, response text,
// transport errors or provider diagnostics in Message.
type SourceError struct {
	Kind    string `json:"kind"`
	Status  int    `json:"status,omitempty"`
	Message string `json:"message"`
}

func (e *SourceError) Error() string { return e.Message }

const sourceHTTPBodyLimit = 1 << 20

type sourceRequestKey struct{}

// SourceRequestName lets host transports record a safe label instead of a
// resolved URL, which can contain private input values in any component.
func SourceRequestName(req *http.Request) string {
	name, _ := req.Context().Value(sourceRequestKey{}).(string)
	return name
}

var sourceSystemTransport = netprobe.NewClient(0).Transport

func fetchSource(ctx context.Context, client *http.Client, mgr *cred.Manager, spec Spec, source SourceSpec, rawURL string, manual bool, onRecovered func()) (json.RawMessage, *SourceError) {
	trigger := cred.TriggerAuto
	if manual {
		trigger = cred.TriggerManualRefresh
	}
	ctx = context.WithValue(ctx, sourceRequestKey{}, source.Name)
	ctx = cred.WithSourcePlugin(cred.WithTrigger(ctx, trigger), spec.ID)
	if source.Method != "" && source.Method != http.MethodGet || strings.Contains(rawURL, "#") {
		return nil, &SourceError{Kind: "permission", Message: "Request not permitted"}
	}
	var c http.Client
	if client != nil {
		c = *client
	}
	// Per-attempt HTTP timeout is enforced inside sourceHTTPTransport so
	// interactive WebView/SSO logins are not aborted by http.Client.Timeout.
	c.Timeout = 0
	// Only explicitly selected credentials may supply cookies or headers.
	c.Jar = nil
	timeout := source.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	tr := &sourceHTTPTransport{
		base:           c.Transport,
		permissions:    spec.Permissions,
		mgr:            mgr,
		onRecovered:    onRecovered,
		attemptTimeout: timeout,
		parentCtx:      ctx,
	}
	if tr.base == nil {
		tr.base = sourceSystemTransport
	}
	if source.Credential != "" {
		for _, cs := range spec.Credentials {
			if cs.ID == source.Credential {
				tr.credential = cs.Normalized()
				break
			}
		}
		if tr.credential.ID == "" || !tr.credential.MatchesURL(rawURL) {
			return nil, &SourceError{Kind: "permission", Message: "Credential not permitted"}
		}
		if mgr == nil {
			return nil, &SourceError{Kind: "auth", Message: "Authentication required"}
		}
	}
	c.Transport = tr
	// Auto spends the next retry on a direct connection only after a transport
	// failure. Never replace an opaque transport (e.g. a preview or mock client).
	direct := source.Network == "direct"
	auto := source.Network == "auto" || source.Network == ""
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, sourceRequestError(err)
		}
		if direct {
			if base, ok := tr.base.(*http.Transport); ok && base.Proxy != nil {
				clone := base.Clone()
				clone.Proxy = nil
				defer clone.CloseIdleConnections()
				tr.base = clone
			}
		}
		data, failure := sourceHTTPAttempt(ctx, &c, rawURL)
		if err := ctx.Err(); err != nil {
			data, failure = nil, sourceRequestError(err)
		}
		if failure == nil || attempt >= min(source.Retries, 2) {
			return data, failure
		}
		if failure.Kind == "network" || failure.Kind == "timeout" {
			direct = direct || auto
		} else if failure.Kind != "http" || failure.Status < 500 || failure.Status >= 600 {
			return nil, failure
		}
	}
}

func sourceHTTPAttempt(ctx context.Context, c *http.Client, rawURL string) (json.RawMessage, *SourceError) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, &SourceError{Kind: "permission", Message: "Request not permitted"}
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return nil, sourceRequestError(err)
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return nil, &SourceError{Kind: "auth", Status: status, Message: "Authentication required"}
	}
	if status < 200 || status >= 300 {
		return nil, &SourceError{Kind: "http", Status: status, Message: "HTTP request failed"}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, sourceHTTPBodyLimit+1))
	if err != nil {
		return nil, sourceRequestError(err)
	}
	if len(body) > sourceHTTPBodyLimit {
		return nil, &SourceError{Kind: "size", Status: status, Message: "Response exceeds 1 MiB"}
	}
	if !utf8.Valid(body) || !json.Valid(body) {
		return nil, &SourceError{Kind: "json", Status: status, Message: "Invalid JSON response"}
	}
	return body, nil
}

func sourceRequestError(err error) *SourceError {
	var failure *SourceError
	var ne net.Error
	switch {
	case errors.As(err, &failure):
		return failure
	case errors.Is(err, context.Canceled):
		return &SourceError{Kind: "canceled", Message: "Request canceled"}
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return &SourceError{Kind: "timeout", Message: "Request timed out"}
	default:
		return &SourceError{Kind: "network", Message: "Network request failed"}
	}
}

type sourceHTTPTransport struct {
	base           http.RoundTripper
	permissions    []string
	mgr            *cred.Manager
	credential     cred.Spec
	onRecovered    func()
	attemptTimeout time.Duration
	parentCtx      context.Context
}

type sourceCancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *sourceCancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	if c.cancel != nil {
		c.cancel()
	}
	return err
}

// RoundTrip runs for every hop. Inject on a private clone so net/http cannot
// copy even non-standard credential headers into a subsequent redirect.
func (t *sourceHTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if u.User != nil || u.Fragment != "" || OriginAllowed(u.String(), t.permissions) != nil {
		return nil, &SourceError{Kind: "permission", Message: "Request not permitted"}
	}
	reqCtx := req.Context()
	attemptTimeout := t.attemptTimeout
	if attemptTimeout <= 0 {
		attemptTimeout = 15 * time.Second
	}
	for replay := 0; ; replay++ {
		if err := reqCtx.Err(); err != nil {
			return nil, err
		}
		if t.parentCtx != nil {
			if err := t.parentCtx.Err(); err != nil {
				return nil, err
			}
		}
		attemptCtx, attemptCancel := context.WithTimeout(reqCtx, attemptTimeout)
		r := req.Clone(attemptCtx)
		r.Header.Del("Referer") // The previous URL can contain private input values.
		var matched *cred.Spec
		if t.credential.ID != "" && t.credential.MatchesURL(u.String()) {
			matched, _ = t.mgr.ApplyRequest(r, []cred.Spec{t.credential})
		}
		resp, err := t.base.RoundTrip(r)
		if err != nil {
			attemptCancel()
			return nil, err
		}
		if matched == nil {
			if resp != nil && resp.Body != nil {
				resp.Body = &sourceCancelOnClose{ReadCloser: resp.Body, cancel: attemptCancel}
			} else {
				attemptCancel()
			}
			return resp, nil
		}
		inv := matched.MatchInvalidation(u, resp)
		if !inv.Matched {
			if resp != nil && resp.Body != nil {
				resp.Body = &sourceCancelOnClose{ReadCloser: resp.Body, cancel: attemptCancel}
			} else {
				attemptCancel()
			}
			return resp, nil
		}
		if resp.Body != nil {
			resp.Body.Close()
		}
		attemptCancel()
		auth := &SourceError{Kind: "auth", Status: resp.StatusCode, Message: "Authentication required"}
		if replay >= matched.Recover.EffectiveMaxReplays() {
			return nil, auth
		}
		if replay > 0 {
			continue // MaxReplays permits another HTTP attempt, not another login.
		}
		interTimeout := t.mgr.InteractiveTimeout
		if interTimeout <= 0 {
			interTimeout = 5 * time.Minute
		}
		// Separate interactive credential acquisition timeout from the per-attempt
		// HTTP timeout: use parentCtx (or WithoutCancel(reqCtx)) bounded by
		// InteractiveTimeout so interactive WebView/SSO logins are not aborted
		// after 15s, while still canceling promptly if the source itself is canceled.
		var acqCtx context.Context
		var acqCancel context.CancelFunc
		if t.parentCtx != nil {
			acqCtx, acqCancel = context.WithTimeout(t.parentCtx, interTimeout)
		} else {
			acqCtx, acqCancel = context.WithTimeout(context.WithoutCancel(reqCtx), interTimeout)
		}
		if trig := cred.TriggerFromContext(reqCtx); trig != "" && cred.TriggerFromContext(acqCtx) != trig {
			acqCtx = cred.WithTrigger(acqCtx, trig)
		}
		if spID := cred.SourcePluginFromContext(reqCtx); spID != "" && cred.SourcePluginFromContext(acqCtx) != spID {
			acqCtx = cred.WithSourcePlugin(acqCtx, spID)
		}
		originURL := t.credential.Origin
		if originURL == "" && u != nil && u.Scheme != "" && u.Host != "" {
			originURL = u.Scheme + "://" + u.Host
		}
		_, err = t.mgr.AcquireWithOptions(acqCtx, *matched, cred.AcquireOptions{
			Source:        "roundtrip_recover",
			SourcePlugin:  cred.SourcePluginFromContext(reqCtx),
			Trigger:       cred.TriggerFromContext(reqCtx),
			TriggerStatus: inv.StatusCode,
			OriginURL:     originURL,
			FailureKind:   inv.Kind,
			FailureDetail: inv.Detail,
			RedirectHost:  inv.RedirectHost,
		})
		acqCancel()
		if err != nil {
			if t.parentCtx != nil && t.parentCtx.Err() != nil {
				return nil, t.parentCtx.Err()
			}
			if reqCtx.Err() != nil {
				return nil, reqCtx.Err()
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			return nil, auth
		}
		if t.onRecovered != nil {
			t.onRecovered()
		}
	}
}
