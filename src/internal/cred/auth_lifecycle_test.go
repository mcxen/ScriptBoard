package cred

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func boolPtr(v bool) *bool { return &v }

func TestSSO302RedirectSingleFlightAndReplay(t *testing.T) {
	var apiHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiHits.Add(1)
		c, err := r.Cookie("SSO_SESSION")
		if err != nil || c.Value != "fresh_cookie_val" {
			// Enterprise SSO redirect with sensitive ticket query parameter.
			w.Header().Set("Location", "https://login.alibaba-inc.com/sso/login?ticket=SUPER_SECRET_TICKET_999&next=/bridge/usage")
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"credits":42}`))
	}))
	defer srv.Close()

	var loginCalls atomic.Int32
	var sawChangeSource atomic.Value
	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			loginCalls.Add(1)
			time.Sleep(30 * time.Millisecond)
			u, _ := url.Parse(sp.Origin)
			return SecretPayload{
				Type: TypeCookie,
				Cookies: []StoredCookie{
					{Name: "SSO_SESSION", Value: "fresh_cookie_val", Domain: u.Hostname(), Path: "/"},
				},
				Provider: ProviderWebView,
			}, nil
		},
		OnChangeDetail: func(ev ChangeEvent) {
			if ev.Ready {
				sawChangeSource.Store(ev.Source)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:       "token-hub",
		Type:     TypeCookie,
		Origin:   srv.URL,
		Provider: ProviderWebView,
		LoginURL: srv.URL + "/bridge/usage",
		Invalidate: []InvalidateRule{
			{Status: []int{401, 403}},
			{RedirectHosts: []string{"login.alibaba-inc.com"}},
		},
		Recover: &RecoverPolicy{
			Replay:       "once",
			Silent:       boolPtr(true),
			PromptOnAuto: boolPtr(true),
		},
	}.Normalized()
	mgr.RegisterSpecs("token-hub-bar", []Spec{sp})

	client := mgr.WrapClient(&http.Client{Timeout: 5 * time.Second}, []Spec{sp}, nil)

	const workers = 5
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req, _ := http.NewRequestWithContext(WithSourcePlugin(context.Background(), "token-hub-bar"), http.MethodGet, srv.URL+"/bridge/usage?token=LEAK_ME_NOT", nil)
			resp, err := client.Do(req)
			if err != nil {
				errs[idx] = err
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"credits":42`) {
				errs[idx] = errors.New("unexpected response: " + resp.Status + " " + string(body))
			}
		}(i)
	}
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Fatalf("worker %d failed: %v", i, e)
		}
	}
	if got := loginCalls.Load(); got != 1 {
		t.Fatalf("expected 1 single-flight login call across %d concurrent 302s, got %d", workers, got)
	}
	if src, _ := sawChangeSource.Load().(string); src != "roundtrip_recover" {
		t.Fatalf("expected ChangeEvent.Source=roundtrip_recover, got %q", src)
	}

	hist := mgr.History("token-hub", 10)
	if len(hist) == 0 {
		t.Fatal("expected auth history event after 302 recovery")
	}
	ev := hist[0]
	if ev.FailureKind != FailureSSORedirect || ev.RedirectHost != "login.alibaba-inc.com" || ev.Outcome != "recovered" {
		t.Fatalf("unexpected history event: %+v", ev)
	}
	if ev.ReplayOK == nil || !*ev.ReplayOK || ev.ReplayStatus != http.StatusOK {
		t.Fatalf("expected ReplayOK=true ReplayStatus=200, got %+v", ev)
	}
	histJSON, _ := json.Marshal(hist)
	for _, secret := range []string{"SUPER_SECRET_TICKET_999", "LEAK_ME_NOT", "fresh_cookie_val"} {
		if strings.Contains(string(histJSON), secret) {
			t.Fatalf("redaction breach: secret %q found in auth history: %s", secret, string(histJSON))
		}
	}

	exp, ok := mgr.Explain("token-hub")
	if !ok || exp.Status != StatusReady || exp.LastSuccessAt == 0 {
		t.Fatalf("unexpected Explain output: ok=%v exp=%+v", ok, exp)
	}
}

func TestDeclarativeHTMLAndJSONInvalidationRules(t *testing.T) {
	var stage atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/html-endpoint":
			if stage.Load() == 0 {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte("<html><title>SSO Login</title><body>Please sign in</body></html>"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"user":"alice"}}`))
		case "/json-code":
			if stage.Load() < 2 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":"UNAUTHENTICATED","msg":"expired"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"OK","data":{"user":"alice"}}`))
		case "/json-missing":
			if stage.Load() < 3 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":"OK","data":{}}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"OK","data":{"user":"alice"}}`))
		case "/passthrough":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"OK","data":{"user":"alice"},"payload":"intact"}`))
		}
	}))
	defer srv.Close()

	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			stage.Add(1)
			u, _ := url.Parse(sp.Origin)
			return SecretPayload{
				Type:    TypeCookie,
				Cookies: []StoredCookie{{Name: "SID", Value: "v", Domain: u.Hostname(), Path: "/"}},
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:       "decl-rules",
		Type:     TypeCookie,
		Origin:   srv.URL,
		Provider: ProviderWebView,
		Invalidate: []InvalidateRule{
			{ContentTypes: []string{"text/html"}, BodyContains: "sign in"},
			{JSONPath: "code", JSONCodes: []string{"401", "UNAUTHENTICATED"}},
			{JSONFieldMissing: "data.user"},
		},
	}.Normalized()
	mgr.RegisterSpecs("test", []Spec{sp})
	client := mgr.WrapClient(&http.Client{Timeout: 5 * time.Second}, []Spec{sp}, nil)

	// 1. HTML login page triggers recovery and replay.
	resp, err := client.Get(srv.URL + "/html-endpoint")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(b), `"alice"`) {
		t.Fatalf("expected HTML invalidation to recover & replay, got: %s", string(b))
	}

	// 2. JSON error code triggers recovery and replay.
	resp, err = client.Get(srv.URL + "/json-code")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(b), `"alice"`) {
		t.Fatalf("expected JSON error code invalidation to recover & replay, got: %s", string(b))
	}

	// 3. JSON missing field triggers recovery and replay.
	resp, err = client.Get(srv.URL + "/json-missing")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(b), `"alice"`) {
		t.Fatalf("expected JSON missing field invalidation to recover & replay, got: %s", string(b))
	}

	// 4. Valid response passes through with full untouched body.
	resp, err = client.Get(srv.URL + "/passthrough")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(b), `"payload":"intact"`) {
		t.Fatalf("expected passthrough body intact after peek, got: %s", string(b))
	}
}

func TestCookieDomainIsolationPreventsCrossDomainOverwrite(t *testing.T) {
	cookies := []StoredCookie{
		{Name: "JSESSIONID", Value: "sso_login_val", Domain: "login.alibaba-inc.com", Path: "/", Secure: true},
		{Name: "JSESSIONID", Value: "parent_dom_val", Domain: ".alibaba-inc.com", Path: "/", Secure: true},
		{Name: "JSESSIONID", Value: "app_host_val", Domain: "token-hub.alibaba-inc.com", Path: "/", Secure: true},
		{Name: "OTHER_SITE", Value: "leak_forbidden", Domain: "other.example.org", Path: "/", Secure: true},
		{Name: "HTTP_BLOCKED", Value: "https_only", Domain: "token-hub.alibaba-inc.com", Path: "/", Secure: true},
		{Name: "PATH_SCOPED", Value: "bridge_only", Domain: "token-hub.alibaba-inc.com", Path: "/bridge", Secure: true},
	}

	// 1. Target host gets host-only JSESSIONID (NOT overwritten by login or parent domain) and NEVER OTHER_SITE.
	req, _ := http.NewRequest(http.MethodGet, "https://token-hub.alibaba-inc.com/bridge/credits", nil)
	applySecretToRequest(req, Spec{ID: "th", Type: TypeCookie, Origin: "https://token-hub.alibaba-inc.com"}, SecretPayload{Type: TypeCookie, Cookies: cookies})
	hdr := req.Header.Get("Cookie")
	if !strings.Contains(hdr, "JSESSIONID=app_host_val") {
		t.Fatalf("expected host-only JSESSIONID=app_host_val, got Cookie=%q", hdr)
	}
	if !strings.Contains(hdr, "PATH_SCOPED=bridge_only") {
		t.Fatalf("expected PATH_SCOPED on /bridge/credits, got Cookie=%q", hdr)
	}
	if strings.Contains(hdr, "sso_login_val") || strings.Contains(hdr, "leak_forbidden") {
		t.Fatalf("cross-domain cookie leaked into request: %q", hdr)
	}

	// 2. Sibling path /bridge-other must NOT receive /bridge path-scoped cookie.
	reqPath, _ := http.NewRequest(http.MethodGet, "https://token-hub.alibaba-inc.com/bridge-other", nil)
	applySecretToRequest(reqPath, Spec{ID: "th", Type: TypeCookie, Origin: "https://token-hub.alibaba-inc.com"}, SecretPayload{Type: TypeCookie, Cookies: cookies})
	if strings.Contains(reqPath.Header.Get("Cookie"), "PATH_SCOPED") {
		t.Fatalf("path-scoped cookie /bridge leaked to /bridge-other: %q", reqPath.Header.Get("Cookie"))
	}

	// 3. Unrelated host must receive ZERO cookies (no unexpired fallback leak!).
	reqUnrelated, _ := http.NewRequest(http.MethodGet, "https://completely-different.net/api", nil)
	applySecretToRequest(reqUnrelated, Spec{ID: "th", Type: TypeCookie, Origin: "https://token-hub.alibaba-inc.com"}, SecretPayload{Type: TypeCookie, Cookies: cookies})
	if got := reqUnrelated.Header.Get("Cookie"); got != "" {
		t.Fatalf("expected empty Cookie header for unrelated domain, got %q", got)
	}

	// 4. Plain HTTP must NOT receive Secure cookies.
	reqHTTP, _ := http.NewRequest(http.MethodGet, "http://token-hub.alibaba-inc.com/bridge/credits", nil)
	applySecretToRequest(reqHTTP, Spec{ID: "th", Type: TypeCookie, Origin: "https://token-hub.alibaba-inc.com"}, SecretPayload{Type: TypeCookie, Cookies: cookies})
	if got := reqHTTP.Header.Get("Cookie"); got != "" {
		t.Fatalf("expected Secure cookies withheld on http://, got %q", got)
	}
}

func TestSilentRefreshDegradesToPendingLoginAndExponentialBackoffOnCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://login.example.com/auth")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	var sawSilent, sawAllowInteractive atomic.Bool
	var mode atomic.Int32 // 0 = silent fail, 1 = user cancel, 2 = succeed
	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			sil, allow, _ := SilentModeFromContext(ctx)
			sawSilent.Store(sil)
			sawAllowInteractive.Store(allow)
			switch mode.Load() {
			case 0:
				return SecretPayload{}, ErrSilentRefreshFailed
			case 1:
				return SecretPayload{}, ErrUserCancelled
			default:
				u, _ := url.Parse(sp.Origin)
				return SecretPayload{
					Type:    TypeCookie,
					Cookies: []StoredCookie{{Name: "S", Value: "ok", Domain: u.Hostname(), Path: "/"}},
				}, nil
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:       "sso-app",
		Type:     TypeCookie,
		Origin:   srv.URL,
		Provider: ProviderWebView,
		Invalidate: []InvalidateRule{
			{RedirectHosts: []string{"login.example.com"}},
		},
		Recover: &RecoverPolicy{
			Replay:            "once",
			Silent:            boolPtr(true),
			BackoffInitialSec: 60,
			BackoffMaxSec:     3600,
		},
	}.Normalized()
	mgr.RegisterSpecs("sso-bar", []Spec{sp})
	client := mgr.WrapClient(&http.Client{Timeout: 5 * time.Second}, []Spec{sp}, nil)

	// 1. Background auto-refresh: tries silent first, does NOT allow popup, degrades to StatusPendingLogin.
	reqAuto, _ := http.NewRequestWithContext(WithTrigger(context.Background(), TriggerAuto), http.MethodGet, srv.URL+"/data", nil)
	resp, err := client.Do(reqAuto)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !sawSilent.Load() || sawAllowInteractive.Load() {
		t.Fatalf("expected silent=true allowInteractive=false on TriggerAuto, got silent=%v allow=%v", sawSilent.Load(), sawAllowInteractive.Load())
	}
	rec, _ := mgr.Get("sso-app")
	if rec.Status != StatusPendingLogin {
		t.Fatalf("expected StatusPendingLogin after auto silent fail, got %q", rec.Status)
	}
	exp, _ := mgr.Explain("sso-app")
	if exp.Status != StatusPendingLogin || !strings.Contains(exp.Why, "login.example.com") {
		t.Fatalf("unexpected pending_login explain: %+v", exp)
	}

	// 2. Manual user cancellation triggers exponential backoff (cancel 1 -> 5m, cancel 2 -> 10m).
	mode.Store(1)
	_, err = mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{Trigger: TriggerUserLogin, ForceInteractive: true})
	if !errors.Is(err, ErrUserCancelled) {
		t.Fatalf("expected ErrUserCancelled, got %v", err)
	}
	rec1, _ := mgr.Get("sso-app")
	b1 := rec1.BackoffUntil - time.Now().UnixMilli()

	_, err = mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{Trigger: TriggerUserLogin, ForceInteractive: true})
	if !errors.Is(err, ErrUserCancelled) {
		t.Fatalf("expected ErrUserCancelled #2, got %v", err)
	}
	rec2, _ := mgr.Get("sso-app")
	b2 := rec2.BackoffUntil - time.Now().UnixMilli()
	if rec2.CancelCount != 2 || b2 <= b1 {
		t.Fatalf("expected exponential backoff growth on repeated cancel (c1=%d b1=%dms c2=%d b2=%dms)", rec1.CancelCount, b1, rec2.CancelCount, b2)
	}

	// 3. Explicit manual login succeeds, clears backoff & resets CancelCount.
	mode.Store(2)
	if _, err := mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{Trigger: TriggerUserLogin, ForceInteractive: true}); err != nil {
		t.Fatalf("expected manual login to bypass backoff and succeed, got %v", err)
	}
	rec3, _ := mgr.Get("sso-app")
	if rec3.Status != StatusReady || rec3.CancelCount != 0 || rec3.BackoffUntil != 0 {
		t.Fatalf("expected clean StatusReady after manual login, got %+v", rec3)
	}
}

func TestNetworkErrorPreservesReadyCredentialStatus(t *testing.T) {
	// Create and immediately close a server to produce a deterministic network error.
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(deadURL)
	sp := Spec{ID: "net-test", Type: TypeCookie, Origin: deadURL, Provider: ProviderWebView}.Normalized()
	if _, err := mgr.SaveSpec(sp); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SaveSecret("net-test", SecretPayload{
		Type:    TypeCookie,
		Cookies: []StoredCookie{{Name: "SID", Value: "valid", Domain: u.Hostname(), Path: "/"}},
	}); err != nil {
		t.Fatal(err)
	}

	client := mgr.WrapClient(&http.Client{Timeout: 2 * time.Second}, []Spec{sp}, nil)
	if _, err := client.Get(deadURL + "/api"); err == nil {
		t.Fatal("expected network error from closed server")
	}

	rec, _ := mgr.Get("net-test")
	if rec.Status != StatusReady {
		t.Fatalf("network error must NOT expire a ready credential; got status=%q", rec.Status)
	}
	hist := mgr.History("net-test", 5)
	if len(hist) == 0 || hist[0].Outcome != "network_error" || hist[0].FailureKind != FailureNetwork {
		t.Fatalf("expected network_error history event, got %+v", hist)
	}
	exp, _ := mgr.Explain("net-test")
	if !strings.Contains(exp.Why, "网络异常") {
		t.Fatalf("expected Explain to clarify network failure vs auth failure, got: %+v", exp)
	}
}
