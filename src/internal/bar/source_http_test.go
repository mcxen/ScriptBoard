package bar

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/cred"
)

const sourceTestOrigin = "https://api.example.test"

type sourceTestTransport func(*http.Request) (*http.Response, error)

func (f sourceTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func sourceTestResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), ContentLength: -1}
}

func TestFetchSourcePermissionsEveryHop(t *testing.T) {
	spec := Spec{Permissions: []string{sourceTestOrigin}}
	for _, target := range []string{"https://other.test", sourceTestOrigin + ":8443", "http://api.example.test", "https://user:secret@api.example.test", sourceTestOrigin + "#secret", "file:///secret"} {
		for _, redirect := range []bool{false, true} {
			calls := 0
			client := &http.Client{Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				resp := sourceTestResponse(302, "")
				location := target
				if calls == 1 {
					location = "/second"
				}
				resp.Header.Set("Location", location)
				return resp, nil
			})}
			raw, want := target, 0
			if redirect {
				raw, want = sourceTestOrigin, 2
			}
			data, failure := fetchSource(t.Context(), client, nil, spec, SourceSpec{Retries: 2}, raw, false, nil)
			if data != nil || failure == nil || failure.Kind != "permission" || strings.Contains(failure.Message, "secret") || calls != want {
				t.Fatalf("target %q redirect=%v: data=%s failure=%+v calls=%d", target, redirect, data, failure, calls)
			}
		}
	}
}

func TestFetchSourceCredentialScope(t *testing.T) {
	const next = "https://cdn.example.test"
	spec := Spec{ID: "widget", Permissions: []string{sourceTestOrigin, next}, Credentials: []cred.Spec{
		{ID: "other", Type: cred.TypeBearer, Origin: sourceTestOrigin},
		{ID: "selected", Type: cred.TypeHeader, HeaderName: "X-Private", Origin: sourceTestOrigin},
	}}
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}
	mgr.RegisterSpecs(spec.ID, spec.Credentials)
	for _, cs := range spec.Credentials {
		if _, err := mgr.SaveSecret(cs.ID, cred.SecretPayload{Type: cs.Type, Token: cs.ID}); err != nil {
			t.Fatal(err)
		}
	}
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(sourceTestOrigin)
	jar.SetCookies(u, []*http.Cookie{{Name: "unrelated", Value: "private"}})
	for _, id := range []string{"", "selected", "undeclared"} {
		calls := 0
		client := &http.Client{Jar: jar, Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			want := id
			if r.URL.Host != u.Host {
				want = ""
			}
			if r.Header.Get("X-Private") != want || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Referer() != "" {
				t.Fatalf("incorrect headers for %q on hop %d: %v", id, calls, r.Header)
			}
			if calls == 1 {
				resp := sourceTestResponse(307, "")
				resp.Header.Set("Location", next)
				return resp, nil
			}
			return sourceTestResponse(200, `{"ok":true}`), nil
		})}
		source := SourceSpec{Credential: id, Network: "direct"}
		data, failure := fetchSource(t.Context(), client, mgr, spec, source, sourceTestOrigin+"?private=value", false, nil)
		if id == "undeclared" {
			if failure == nil || failure.Kind != "permission" || calls != 0 {
				t.Fatalf("undeclared credential: failure=%+v calls=%d", failure, calls)
			}
		} else if failure != nil || string(data) != `{"ok":true}` || calls != 2 || client.Jar != jar {
			t.Fatalf("source %q: data=%s failure=%+v calls=%d", id, data, failure, calls)
		}
		if id == "selected" {
			_, failure = fetchSource(t.Context(), client, mgr, spec, source, next, false, nil)
			if failure == nil || failure.Kind != "permission" || calls != 2 {
				t.Fatalf("mismatched credential: failure=%+v calls=%d", failure, calls)
			}
		}
	}
}

func TestFetchSourceCredentialRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, trigger string
		status        int
		wantErr       string
	}{
		{"unauthorized", cred.TriggerManualRefresh, 401, ""},
		{"sso", cred.TriggerAuto, 302, ""},
		{"json", cred.TriggerAuto, 200, ""},
		{"cancel", cred.TriggerManualRefresh, 403, "canceled"},
		{"rejected replay", cred.TriggerAuto, 200, "auth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			cs := cred.Spec{ID: "login", Type: cred.TypeBearer, Origin: sourceTestOrigin, Provider: cred.ProviderWebView,
				LoginURL: "https://login.example.test", Invalidate: []cred.InvalidateRule{{JSONPath: "expired"}},
				Recover: &cred.RecoverPolicy{MaxReplays: 2}}
			spec := Spec{ID: "widget", Permissions: []string{sourceTestOrigin}, Credentials: []cred.Spec{cs}}
			logins, calls := 0, 0
			mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
				WebView: func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
					logins++
					if sp.ID != cs.ID || cred.TriggerFromContext(ctx) != tc.trigger || cred.SourcePluginFromContext(ctx) != spec.ID {
						t.Fatal("incorrect recovery identity or trigger")
					}
					if tc.wantErr == "canceled" {
						cancel()
						return cred.SecretPayload{}, ctx.Err()
					}
					return cred.SecretPayload{Type: cred.TypeBearer, Token: "updated"}, nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			mgr.RegisterSpecs(spec.ID, spec.Credentials)
			client := &http.Client{Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					resp := sourceTestResponse(tc.status, `{"expired":true}`)
					resp.Header.Set("Location", cs.LoginURL)
					return resp, nil
				}
				if r.Header.Get("Authorization") != "Bearer updated" || r.URL.String() != sourceTestOrigin {
					t.Fatalf("unexpected replay: %v", r)
				}
				if tc.wantErr == "auth" {
					return sourceTestResponse(200, `{"expired":true}`), nil
				}
				return sourceTestResponse(200, "false"), nil
			})}
			data, failure := fetchSource(ctx, client, mgr, spec, SourceSpec{Credential: cs.ID, Retries: 2}, sourceTestOrigin, tc.trigger == cred.TriggerManualRefresh, nil)
			if tc.wantErr == "auth" {
				if failure == nil || failure.Kind != "auth" || data != nil || calls != 3 || logins != 1 {
					t.Fatalf("rejected replay: failure=%+v calls=%d logins=%d", failure, calls, logins)
				}
			} else if tc.wantErr == "canceled" {
				if failure == nil || failure.Kind != "canceled" || calls != 1 || logins != 1 {
					t.Fatalf("canceled recovery: failure=%+v calls=%d logins=%d", failure, calls, logins)
				}
			} else if failure != nil || string(data) != "false" || calls != 2 || logins != 1 {
				t.Fatalf("data=%s failure=%+v calls=%d logins=%d", data, failure, calls, logins)
			}
		})
	}
}

func TestFetchSourceResponseAndRetries(t *testing.T) {
	limit := `"` + strings.Repeat("a", (1<<20)-2) + `"`
	for _, tc := range []struct {
		name       string
		status     int
		body, kind string
		calls      int
	}{
		{"limit", 200, limit, "", 1},
		{"large", 200, limit + " ", "size", 1},
		{"json", 200, `{} "secret"`, "json", 1},
		{"unauthorized", 401, "secret", "auth", 1},
		{"forbidden", 403, "secret", "auth", 1},
		{"not found", 404, "secret", "http", 1},
		{"unavailable", 503, "secret", "http", 3},
		{"network", 0, "secret", "network", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodGet || r.Header.Get("Accept") != "application/json" {
					t.Fatalf("unexpected request: %v", r)
				}
				if tc.status == 0 {
					return nil, errors.New("secret")
				}
				return sourceTestResponse(tc.status, tc.body), nil
			})}
			data, failure := fetchSource(t.Context(), client, nil, Spec{Permissions: []string{sourceTestOrigin}}, SourceSpec{Retries: 99}, sourceTestOrigin+"?token=secret", false, nil)
			if calls != tc.calls {
				t.Fatalf("calls=%d, want %d", calls, tc.calls)
			}
			if tc.kind == "" {
				if failure != nil || string(data) != tc.body {
					t.Fatalf("response length=%d failure=%+v", len(data), failure)
				}
				return
			}
			b, _ := json.Marshal(failure)
			if data != nil || failure == nil || failure.Kind != tc.kind || failure.Status != tc.status || failure.Message == "" || strings.Contains(string(b), "secret") {
				t.Fatalf("unexpected failure: %s", b)
			}
		})
	}
}

func TestFetchSourceNetworkModes(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "null") }))
	defer srv.Close()
	client := srv.Client()
	transport := client.Transport.(*http.Transport)
	proxyCalls := 0
	transport.Proxy = func(*http.Request) (*url.URL, error) {
		proxyCalls++
		return nil, errors.New("proxy unavailable")
	}
	for _, mode := range []string{"direct", "auto", "system"} {
		proxyCalls = 0
		data, failure := fetchSource(t.Context(), client, nil, Spec{Permissions: []string{srv.URL}}, SourceSpec{Network: mode, Retries: 1}, srv.URL, false, nil)
		if mode == "system" {
			if failure == nil || failure.Kind != "network" || proxyCalls != 2 {
				t.Fatalf("system: failure=%+v proxy calls=%d", failure, proxyCalls)
			}
		} else if failure != nil || string(data) != "null" || (mode == "auto" && proxyCalls != 1) || (mode == "direct" && proxyCalls != 0) {
			t.Fatalf("%s: data=%s failure=%+v proxy calls=%d", mode, data, failure, proxyCalls)
		}
	}
}

func TestFetchSourceTimeoutAndCancellation(t *testing.T) {
	for _, kind := range []string{"timeout", "canceled"} {
		ctx, cancel := context.WithCancel(t.Context())
		client := &http.Client{Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
			if kind == "canceled" {
				cancel()
			}
			<-r.Context().Done()
			return nil, r.Context().Err()
		})}
		_, failure := fetchSource(ctx, client, nil, Spec{Permissions: []string{sourceTestOrigin}}, SourceSpec{Timeout: 25 * time.Millisecond}, sourceTestOrigin, false, nil)
		cancel()
		if failure == nil || failure.Kind != kind {
			t.Fatalf("expected %s, got %+v", kind, failure)
		}
	}
}

func TestFetchSourceInteractiveLoginSurvivesAttemptTimeoutAndRecordsDiagnostics(t *testing.T) {
	cs := cred.Spec{
		ID:       "sso-long",
		Type:     cred.TypeBearer,
		Origin:   sourceTestOrigin,
		Provider: cred.ProviderWebView,
		LoginURL: "https://sso.corp.test/login",
		Invalidate: []cred.InvalidateRule{
			{RedirectHosts: []string{"sso.corp.test"}},
		},
		Recover: &cred.RecoverPolicy{MaxReplays: 1},
	}
	spec := Spec{
		ID:          "widget",
		Permissions: []string{sourceTestOrigin},
		Credentials: []cred.Spec{cs},
	}

	var logins int
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
		WebView: func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
			logins++
			// Sleep significantly longer than source.Timeout (40ms) to verify
			// interactive acquisition is NOT aborted by the per-attempt HTTP timeout.
			select {
			case <-time.After(120 * time.Millisecond):
				return cred.SecretPayload{Type: cred.TypeBearer, Token: "fresh_interactive_tok"}, nil
			case <-ctx.Done():
				return cred.SecretPayload{}, ctx.Err()
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mgr.InteractiveTimeout = 5 * time.Second
	mgr.RegisterSpecs(spec.ID, spec.Credentials)

	calls := 0
	client := &http.Client{
		Timeout: 40 * time.Millisecond,
		Transport: sourceTestTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				resp := sourceTestResponse(http.StatusFound, "")
				resp.Header.Set("Location", "https://sso.corp.test/login?ticket=SUPER_SECRET_999")
				return resp, nil
			}
			if r.Header.Get("Authorization") != "Bearer fresh_interactive_tok" {
				t.Fatalf("expected refreshed bearer token on replay, got %q", r.Header.Get("Authorization"))
			}
			return sourceTestResponse(http.StatusOK, `{"ok":true}`), nil
		}),
	}

	source := SourceSpec{
		Name:       "credits",
		Credential: cs.ID,
		Timeout:    40 * time.Millisecond,
	}
	data, failure := fetchSource(t.Context(), client, mgr, spec, source, sourceTestOrigin, true, nil)
	if failure != nil || string(data) != `{"ok":true}` || logins != 1 || calls != 2 {
		t.Fatalf("expected interactive login to survive past source.Timeout: data=%s failure=%+v logins=%d calls=%d", data, failure, logins, calls)
	}

	hist := mgr.History(cs.ID, 5)
	if len(hist) == 0 {
		t.Fatal("expected auth history event recorded for source recovery")
	}
	ev := hist[0]
	if ev.FailureKind != cred.FailureSSORedirect || ev.RedirectHost != "sso.corp.test" || ev.FailureDetail == "" {
		t.Fatalf("expected FailureKind/RedirectHost/FailureDetail diagnostics in History, got %+v", ev)
	}
	if strings.Contains(ev.FailureDetail, "SUPER_SECRET_999") {
		t.Fatalf("FailureDetail leaked secret query param: %q", ev.FailureDetail)
	}
	exp, ok := mgr.Explain(cs.ID)
	if !ok || exp.Status != cred.StatusReady || exp.LastEvent == nil || exp.LastEvent.RedirectHost != "sso.corp.test" || exp.LastEvent.FailureDetail == "" {
		t.Fatalf("expected full diagnostics on Explain(), got ok=%v exp=%+v", ok, exp)
	}
}

