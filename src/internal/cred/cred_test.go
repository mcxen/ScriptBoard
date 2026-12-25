package cred

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func TestVaultAESRoundTripLargeCookiePayload(t *testing.T) {
	dir := t.TempDir()
	mem := NewMemoryBackend()
	v, err := NewVault(dir, mem)
	if err != nil {
		t.Fatal(err)
	}

	// Build a >4KB cookie payload (larger than mygo.MaxSecretSize = 2560 bytes).
	bigVal := strings.Repeat("sso_secret_chunk_", 300) // ~5.1KB
	spec := Spec{
		ID:       "token-hub",
		Name:     "Token Hub",
		Type:     TypeCookie,
		Origin:   "https://token-hub.alibaba-inc.com",
		Provider: ProviderWebView,
		LoginURL: "https://token-hub.alibaba-inc.com/bridge/usage/credits",
		Ready: &ReadyCondition{
			URLIncludes: "/bridge/",
			HasCookies:  []string{"token-portal-bridge_SSO_TOKEN_V3"},
		},
		RefreshOn: []int{401, 403},
	}.Normalized()

	mgr, err := NewManager(dir, mem, LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SaveSpec(spec); err != nil {
		t.Fatal(err)
	}
	rec, err := mgr.SaveSecret("token-hub", SecretPayload{
		Type: TypeCookie,
		Cookies: []StoredCookie{
			{
				Name:     "token-portal-bridge_SSO_TOKEN_V3",
				Value:    bigVal,
				Domain:   "token-hub.alibaba-inc.com",
				Path:     "/",
				Secure:   true,
				HTTPOnly: true,
			},
		},
		Provider: ProviderWebView,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Status != StatusReady || !rec.HasSecret || rec.CookieCount != 1 {
		t.Fatalf("unexpected record summary: %+v", rec)
	}

	// Ensure plaintext metadata JSON contains zero secret values.
	metaBytes, err := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(metaBytes), "sso_secret_chunk") {
		t.Fatalf("credentials.json leaked secret payload")
	}
	vaultBytes, err := os.ReadFile(filepath.Join(dir, "credentials.vault"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(vaultBytes), vaultMagic) || strings.Contains(string(vaultBytes), "sso_secret_chunk") {
		t.Fatalf("credentials.vault must be encrypted ciphertext with magic header")
	}

	// Re-open with same Keychain/Memory backend and verify decrypted secret.
	mgr2, err := NewManager(dir, mem, LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := mgr2.GetSecret("token-hub")
	if !ok || len(got.Cookies) != 1 || got.Cookies[0].Value != bigVal {
		t.Fatalf("reopened manager failed to decrypt secret: ok=%v", ok)
	}
	_ = v
}

func TestVaultUnsupportedBackendFallback(t *testing.T) {
	dir := t.TempDir()
	v, err := NewVault(dir, unsupportedBackend{})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.SetSecret("demo", SecretPayload{Type: TypeBearer, Token: "tok-123456"}); err != nil {
		t.Fatal(err)
	}
	if v.BackendName() != "file-encrypted" {
		t.Fatalf("expected file-encrypted fallback, got %q", v.BackendName())
	}
}

type unsupportedBackend struct{}

func (unsupportedBackend) Name() string               { return "keychain" }
func (unsupportedBackend) Get(string) ([]byte, error) { return nil, errors.ErrUnsupported }
func (unsupportedBackend) Set(string, []byte) error   { return errors.ErrUnsupported }
func (unsupportedBackend) Delete(string) error        { return errors.ErrUnsupported }

func TestFilterAuthorizedCookiesAndReady(t *testing.T) {
	sp := Spec{
		ID:     "hub",
		Type:   TypeCookie,
		Origin: "https://token-hub.alibaba-inc.com",
		Ready: &ReadyCondition{
			URLIncludes: "/bridge/",
			HasCookies:  []string{"token-portal-bridge_SSO_TOKEN_V3"},
		},
	}.Normalized()

	filtered := sp.FilterAuthorizedCookies([]StoredCookie{
		{Name: "token-portal-bridge_SSO_TOKEN_V3", Value: "sso-ok", Domain: ".alibaba-inc.com"},
		{Name: "CSRF", Value: "csrf-1", Domain: "token-hub.alibaba-inc.com"},
		{Name: "STEAL", Value: "bad", Domain: "evil-alibaba-inc.com"},
		{Name: "OTHER", Value: "bad2", Domain: "google.com"},
	})
	if len(filtered) != 2 {
		t.Fatalf("expected 2 authorized cookies, got %d (%+v)", len(filtered), filtered)
	}
	if sp.Ready.Satisfied("https://login.alibaba-inc.com/", "Login", filtered) {
		t.Fatalf("expected urlIncludes guard to stay false on IdP page")
	}
	if !sp.Ready.Satisfied("https://token-hub.alibaba-inc.com/bridge/usage/credits", "Credits", filtered) {
		t.Fatalf("expected ReadyCondition to be satisfied on bridge URL with required cookie")
	}
}

func TestParseManualImports(t *testing.T) {
	sp := Spec{
		ID:     "demo",
		Type:   TypeCookie,
		Origin: "https://api.example.com",
	}.Normalized()

	// 1. Raw Cookie header
	p, err := ParseManualImport(sp, ImportAuto, "Cookie: sid=abc123; theme=dark", "", "", "", "")
	if err != nil || len(p.Cookies) != 2 {
		t.Fatalf("cookie header parse failed: %v %+v", err, p)
	}

	// 2. Netscape cookies.txt (filters unrelated domains + handles #HttpOnly_)
	netscape := strings.Join([]string{
		"# Netscape HTTP Cookie File",
		"#HttpOnly_.example.com\tTRUE\t/\tTRUE\t1999999999\tsso_token\tnetscape_val",
		"unrelated.org\tFALSE\t/\tFALSE\t1999999999\tevil\tnope",
	}, "\n")
	p2, err := ParseManualImport(sp, ImportAuto, netscape, "", "", "", "")
	if err != nil || len(p2.Cookies) != 1 || !p2.Cookies[0].HTTPOnly || p2.Cookies[0].Value != "netscape_val" {
		t.Fatalf("netscape parse failed: %v %+v", err, p2)
	}

	// 3. Multiline curl with Cookie header
	curlCmd := "curl 'https://api.example.com/me' \\\n  -H 'Cookie: session=curl_cookie_val; a=1' \\\n  -H 'Accept: application/json'"
	p3, err := ParseManualImport(sp, ImportAuto, curlCmd, "", "", "", "")
	if err != nil || len(p3.Cookies) != 2 || p3.Cookies[0].Value != "curl_cookie_val" {
		t.Fatalf("curl cookie parse failed: %v %+v", err, p3)
	}

	// 4. Bearer curl + direct Bearer + Basic Auth
	bearerSpec := Spec{ID: "ai", Type: TypeBearer, Origin: "https://api.example.com"}.Normalized()
	p4, err := ParseManualImport(bearerSpec, ImportAuto, "curl https://api.example.com -H 'Authorization: Bearer sk-xyz999'", "", "", "", "")
	if err != nil || p4.Token != "sk-xyz999" || p4.Type != TypeBearer {
		t.Fatalf("curl bearer failed: %v %+v", err, p4)
	}
	p5, err := ParseManualImport(bearerSpec, ImportBearer, "Bearer sk-raw777", "", "", "", "")
	if err != nil || p5.Token != "sk-raw777" {
		t.Fatalf("bearer import failed: %v %+v", err, p5)
	}
	basicSpec := Spec{ID: "ba", Type: TypeBasic, Origin: "https://api.example.com"}.Normalized()
	p6, err := ParseManualImport(basicSpec, ImportBasic, "", "alice", "s3cr3t", "", "")
	if err != nil || p6.Username != "alice" || p6.Password != "s3cr3t" {
		t.Fatalf("basic import failed: %v %+v", err, p6)
	}
}

func TestAuthTransportRefreshSingleFlightAndRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(r.Header.Get("Cookie"), "SSO=valid") {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"expired"}`))
			return
		}
		if r.Method == http.MethodPost && string(body) != `{"q":1}` {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"credits":420}`))
	}))
	defer srv.Close()

	var loginCalls atomic.Int32
	dir := t.TempDir()
	mgr, err := NewManager(dir, NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			loginCalls.Add(1)
			time.Sleep(40 * time.Millisecond)
			u, _ := url.Parse(sp.Origin)
			return SecretPayload{
				Type: TypeCookie,
				Cookies: []StoredCookie{
					{Name: "SSO", Value: "valid", Domain: u.Hostname(), Path: "/"},
				},
				Provider: ProviderWebView,
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:        "hub",
		Type:      TypeCookie,
		Origin:    srv.URL,
		Provider:  ProviderWebView,
		RefreshOn: []int{401, 403},
	}.Normalized()
	mgr.RegisterSpecs("test-plugin", []Spec{sp})

	client := mgr.WrapClient(&http.Client{Timeout: 5 * time.Second}, []Spec{sp}, nil)

	// Fire 5 concurrent requests hitting 401 simultaneously -> WebView invoked ONCE.
	const workers = 5
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req, err := http.NewRequest(http.MethodPost, srv.URL+"/bridge/credits", strings.NewReader(`{"q":1}`))
			if err != nil {
				errs[idx] = err
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				errs[idx] = err
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs[idx] = errors.New("expected 200 after retry, got " + resp.Status)
			}
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d failed: %v", i, err)
		}
	}
	if got := loginCalls.Load(); got != 1 {
		t.Fatalf("expected single-flight 1 login call, got %d", got)
	}
	rec, ok := mgr.Get("hub")
	if !ok || rec.Status != StatusReady || !rec.HasSecret {
		t.Fatalf("expected ready record after login: %+v", rec)
	}
}

func TestAuthTransportCooldownAfterCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	var loginCalls atomic.Int32
	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			loginCalls.Add(1)
			return SecretPayload{}, errors.New("user cancelled login")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mgr.Cooldown = 2 * time.Second
	sp := Spec{ID: "hub", Type: TypeCookie, Origin: srv.URL, Provider: ProviderWebView}.Normalized()
	mgr.RegisterSpecs("p", []Spec{sp})
	client := mgr.WrapClient(&http.Client{Timeout: 5 * time.Second}, []Spec{sp}, nil)

	for i := 0; i < 3; i++ {
		resp, err := client.Get(srv.URL + "/api")
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 on cancelled login, got %d", resp.StatusCode)
		}
	}
	if got := loginCalls.Load(); got != 1 {
		t.Fatalf("expected cooldown to limit login attempts to 1, got %d", got)
	}
}

func TestBrowserCallbackSession(t *testing.T) {
	sp := Spec{
		ID:       "oauth-demo",
		Type:     TypeBearer,
		Origin:   "https://api.example.com",
		Provider: ProviderBrowser,
		LoginURL: "https://auth.example.com/authorize?redirect={callbackUrl}&state={state}",
	}.Normalized()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cb, err := StartCallbackServer(ctx, sp)
	if err != nil {
		t.Fatal(err)
	}
	defer cb.Close()

	if !strings.Contains(cb.LaunchURL, url.QueryEscape(cb.State)) {
		t.Fatalf("expected state in expanded launch URL: %s", cb.LaunchURL)
	}

	// Wrong state must be rejected.
	badResp, err := http.Get(strings.Replace(cb.CallbackURL, cb.State, "wrongstate", 1) + "&token=bad")
	if err != nil {
		t.Fatal(err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for invalid state, got %d", badResp.StatusCode)
	}

	// Valid callback completes wait cleanly.
	goodResp, err := http.Get(cb.CallbackURL + "&token=tok_callback_999")
	if err != nil {
		t.Fatal(err)
	}
	_ = goodResp.Body.Close()
	if goodResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on callback, got %d", goodResp.StatusCode)
	}

	payload, err := cb.Wait(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if payload.Token != "tok_callback_999" || payload.Provider != ProviderBrowser {
		t.Fatalf("unexpected callback payload: %+v", payload)
	}
}

func TestFetchCDPCookiesOriginFiltered(t *testing.T) {
	mux := http.NewServeMux()
	var srvURL string
	mux.Handle("/ws", websocket.Handler(func(ws *websocket.Conn) {
		var req map[string]any
		if err := websocket.JSON.Receive(ws, &req); err != nil {
			return
		}
		_ = websocket.JSON.Send(ws, map[string]any{
			"id": req["id"],
			"result": map[string]any{
				"cookies": []map[string]any{
					{"name": "SSO", "value": "cdp_ok", "domain": ".alibaba-inc.com", "path": "/", "httpOnly": true, "secure": true},
					{"name": "OTHER", "value": "leak", "domain": "unrelated.com", "path": "/"},
				},
			},
		})
	}))
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvURL, "http") + "/ws"
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"type": "page", "url": "https://token-hub.alibaba-inc.com/bridge", "webSocketDebuggerUrl": wsURL},
		})
	})

	srv := httptest.NewServer(mux)
	srvURL = srv.URL
	defer srv.Close()

	sp := Spec{
		ID:     "hub",
		Type:   TypeCookie,
		Origin: "https://token-hub.alibaba-inc.com",
		CDPURL: srv.URL,
	}.Normalized()

	p, err := FetchCDPCookies(context.Background(), "", sp)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Cookies) != 1 || p.Cookies[0].Name != "SSO" || p.Cookies[0].Value != "cdp_ok" {
		t.Fatalf("expected only authorized origin cookie, got %+v", p.Cookies)
	}
}

func TestSelectCookiesAndDeveloperEmpowerment(t *testing.T) {
	// Origin is optional; safe IDs and explicit cookie allowlists pass validation.
	sp := Spec{
		ID:      "dev-flexible_1",
		Type:    TypeCookie,
		Cookies: []string{"SSO", "csrf"},
	}.Normalized()
	if err := sp.Validate(); err != nil {
		t.Fatalf("expected optional-origin spec to validate cleanly, got %v", err)
	}

	raw := []StoredCookie{
		{Name: "SSO", Value: "tok_sso", Domain: ".sso.other.com", Path: "/"},
		{Name: "csrf", Value: "tok_csrf", Domain: ".app.example.com", Path: "/"},
		{Name: "noise", Value: "drop_me", Domain: ".sso.other.com", Path: "/"},
	}

	// filterDomain=false keeps developer-requested cookie names across SSO/redirect domains.
	picked := sp.SelectCookies(raw, false)
	if len(picked) != 2 || picked[0].Name != "SSO" || picked[1].Name != "csrf" {
		t.Fatalf("expected SSO & csrf without domain rejection, got %+v", picked)
	}

	// Empty Cookies keeps all cookies.
	allSpec := Spec{ID: "keep-all", Type: TypeCookie}.Normalized()
	allPicked := allSpec.SelectCookies(raw, false)
	if len(allPicked) != 3 {
		t.Fatalf("expected empty Cookies allowlist to keep all 3 cookies, got %d", len(allPicked))
	}

	// filterDomain=true applies Origin / Domains matching on top of Cookies.
	domSpec := Spec{
		ID:      "dom-scoped",
		Type:    TypeCookie,
		Origin:  "https://app.example.com",
		Domains: []string{".example.com"},
		Cookies: []string{"SSO", "csrf"},
	}.Normalized()
	domPicked := domSpec.SelectCookies(raw, true)
	if len(domPicked) != 1 || domPicked[0].Name != "csrf" {
		t.Fatalf("expected domain-filtered SelectCookies to keep csrf only, got %+v", domPicked)
	}
}

func TestManualImportAllowsMultiDomainWithoutOverDefense(t *testing.T) {
	sp := Spec{
		ID:      "multi-domain",
		Type:    TypeCookie,
		Origin:  "https://app.example.com",
		Cookies: []string{"SSO_LOGIN", "session"},
	}.Normalized()

	netscape := strings.Join([]string{
		"# Netscape HTTP Cookie File",
		"#HttpOnly_.login.vendor-sso.com\tTRUE\t/\tTRUE\t0\tSSO_LOGIN\tsso_val_1",
		".app.example.com\tFALSE\t/\tTRUE\t0\tsession\tsess_val_2",
		".tracking.example.com\tFALSE\t/\tFALSE\t0\tutm\tad_noise",
	}, "\n")

	p, err := ParseManualImport(sp, ImportNetscape, netscape, "", "", "", "")
	if err != nil {
		t.Fatalf("expected multi-domain Netscape import without domain error, got %v", err)
	}
	if len(p.Cookies) != 2 {
		t.Fatalf("expected 2 developer-selected cookies (SSO_LOGIN & session), got %+v", p.Cookies)
	}
}

func TestCookieKeyTemplateExpansionAnd302Refresh(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-SSO") != "Bearer sso_302_ok" {
			// Return 302 without Location so Go http.Client surfaces 302 directly to AuthTransport.
			w.WriteHeader(http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			return SecretPayload{
				Type: TypeCookie,
				Cookies: []StoredCookie{
					{Name: "SSO", Value: "sso_302_ok", Path: "/"},
					{Name: "csrf", Value: "csrf_99", Path: "/"},
				},
				Provider: ProviderWebView,
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:           "sso-302",
		Type:         TypeCookie,
		Origin:       srv.URL,
		Provider:     ProviderWebView,
		Cookies:      []string{"SSO", "csrf"},
		CookieKey:    "SSO",
		HeaderName:   "X-SSO",
		HeaderPrefix: "Bearer ",
		RefreshOn:    []int{http.StatusFound, http.StatusUnauthorized},
	}.Normalized()
	if err := sp.Validate(); err != nil {
		t.Fatal(err)
	}

	client := mgr.WrapClient(&http.Client{}, []Spec{sp}, nil)
	resp, err := client.Get(srv.URL + "/api/me")
	if err != nil {
		t.Fatalf("client.Get failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after 302 refresh + CookieKey header injection, got %d", resp.StatusCode)
	}

	expanded := mgr.ExpandTemplate("token={cred.sso-302.cookie.SSO};csrf={cred.sso-302.cookie.csrf};hdr={cred.sso-302.header}", []Spec{sp})
	want := "token=sso_302_ok;csrf=csrf_99;hdr=Bearer sso_302_ok"
	if expanded != want {
		t.Fatalf("ExpandTemplate mismatch:\n got: %q\nwant: %q", expanded, want)
	}
}

func TestBuildEgoCookieScriptAndParseOutput(t *testing.T) {
	sp := Spec{
		ID:       "ali-sso",
		Type:     TypeCookie,
		Origin:   "https://token-hub.alibaba-inc.com",
		LoginURL: "https://token-hub.alibaba-inc.com/bridge/usage",
		Domains:  []string{".alibaba-inc.com"},
		Cookies:  []string{"SSO_TOKEN", "csrf"},
	}.Normalized()

	script, err := buildEgoCookieScript(sp)
	if err != nil {
		t.Fatalf("buildEgoCookieScript failed: %v", err)
	}
	for _, want := range []string{
		"await taskSpace(",
		`task.page("p1")`,
		`page.cdp("Network.getCookies"`,
		`page.cdp("Network.getAllCookies"`,
		"await task.finish({ keep: [] })",
		egoCookieOutputMarker,
		`"https://token-hub.alibaba-inc.com"`,
		`"https://alibaba-inc.com"`,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("expected script to contain %q, got:\n%s", want, script)
		}
	}
	if strings.Contains(script, "process.env") {
		t.Fatalf("script must not rely on process.env (not inherited by ego-browser nodejs):\n%s", script)
	}

	rawOut := strings.Join([]string{
		"[ego-browser:notice] attached background tab",
		`__SB_EGO_COOKIES__:[{"name":"SSO_TOKEN","value":"val[with]brackets","domain":".login.alibaba-inc.com","path":"/","httpOnly":true,"secure":true}]`,
		"[ego-browser:notice] done",
	}, "\n")
	cookies, err := parseCDPCookiesJSON([]byte(rawOut))
	if err != nil {
		t.Fatalf("parseCDPCookiesJSON failed: %v", err)
	}
	if len(cookies) != 1 || cookies[0].Name != "SSO_TOKEN" || cookies[0].Value != "val[with]brackets" {
		t.Fatalf("unexpected parsed cookies: %+v", cookies)
	}
}

func TestFetchEgoCookiesSurfacesRealErrorAndHonorsCancel(t *testing.T) {
	origFind := findEgoCLI
	origRun := runEgoCLICmd
	t.Cleanup(func() {
		findEgoCLI = origFind
		runEgoCLICmd = origRun
	})

	sp := Spec{
		ID:      "ego-test",
		Type:    TypeCookie,
		Origin:  "https://token-hub.alibaba-inc.com",
		Cookies: []string{"SSO_TOKEN"},
	}.Normalized()

	// 1. Success path, including SSO cookie on a sibling auth domain.
	findEgoCLI = func() string { return "/mock/ego-browser" }
	runEgoCLICmd = func(ctx context.Context, bin, script string) ([]byte, []byte, error) {
		line := egoCookieOutputMarker + `[{"name":"SSO_TOKEN","value":"ego_secret_1","domain":".sso.vendor-idp.com","path":"/","httpOnly":true,"secure":true}]`
		return []byte(line + "\n"), nil, nil
	}
	payload, err := FetchEgoCookies(context.Background(), sp)
	if err != nil {
		t.Fatalf("expected FetchEgoCookies success, got: %v", err)
	}
	if payload.Provider != ProviderEgo || len(payload.Cookies) != 1 || payload.Cookies[0].Value != "ego_secret_1" {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	// 2. CLI failure with empty CDPURL must surface the real Ego error (not 127.0.0.1:9222).
	runEgoCLICmd = func(ctx context.Context, bin, script string) ([]byte, []byte, error) {
		return nil, []byte("ego-browser desktop app is not running"), errors.New("exit status 1")
	}
	_, err = FetchEgoCookies(context.Background(), sp)
	if err == nil || !strings.Contains(err.Error(), "ego-browser desktop app is not running") || strings.Contains(err.Error(), "9222") {
		t.Fatalf("expected real Ego error without 9222 masking, got: %v", err)
	}

	// 3. Context cancellation mid-flight stops immediately with context.Canceled.
	ctx, cancel := context.WithCancel(context.Background())
	runEgoCLICmd = func(ctx context.Context, bin, script string) ([]byte, []byte, error) {
		cancel()
		<-ctx.Done()
		return nil, nil, ctx.Err()
	}
	_, err = FetchEgoCookies(ctx, sp)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

func TestFetchCDPCookiesCancelsImmediatelyOnContextCancel(t *testing.T) {
	mux := http.NewServeMux()
	var srvURL string
	mux.Handle("/ws", websocket.Handler(func(ws *websocket.Conn) {
		var req map[string]any
		_ = websocket.JSON.Receive(ws, &req)
		// Hold socket open without replying until client closes on cancel.
		var sink map[string]any
		_ = websocket.JSON.Receive(ws, &sink)
	}))
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvURL, "http") + "/ws"
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"type": "page", "url": "https://example.com/", "webSocketDebuggerUrl": wsURL},
		})
	})

	srv := httptest.NewServer(mux)
	srvURL = srv.URL
	defer srv.Close()

	sp := Spec{ID: "cdp-cancel", Type: TypeCookie, Origin: "https://example.com", CDPURL: srv.URL}.Normalized()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(40*time.Millisecond, cancel)

	start := time.Now()
	_, err := FetchCDPCookies(ctx, "", sp)
	elapsed := time.Since(start)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("expected immediate cancellation well under 1s, took %s", elapsed)
	}
}

func TestManagerCancelSyncCookiesAndNoWebViewFallbackOnEgo(t *testing.T) {
	var webViewCalled atomic.Bool
	egoStarted := make(chan struct{}, 1)
	egoReleased := make(chan struct{}, 1)

	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			webViewCalled.Store(true)
			return SecretPayload{}, errors.New("unexpected webview fallback")
		},
		Ego: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			select {
			case egoStarted <- struct{}{}:
			default:
			}
			<-ctx.Done()
			select {
			case egoReleased <- struct{}{}:
			default:
			}
			return SecretPayload{}, ctx.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mgr.Cooldown = 10 * time.Second

	_, err = mgr.SaveSpec(Spec{
		ID:       "ego-sync",
		Name:     "Ego Sync",
		Type:     TypeCookie,
		Origin:   "https://example.com",
		Provider: ProviderWebView,
	})
	if err != nil {
		t.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() {
		_, err := mgr.SyncCookies(context.Background(), "ego-sync", ProviderEgo, "")
		errCh <- err
	}()

	select {
	case <-egoStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Ego handler to start")
	}
	if !mgr.IsAuthenticating("ego-sync") {
		t.Fatal("expected IsAuthenticating(ego-sync) == true during SyncCookies")
	}
	if !mgr.Cancel("ego-sync") {
		t.Fatal("expected Manager.Cancel(ego-sync) to return true")
	}
	select {
	case <-egoReleased:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancelled Ego handler to exit")
	}
	syncErr := <-errCh
	if !errors.Is(syncErr, context.Canceled) {
		t.Fatalf("expected SyncCookies to return context.Canceled, got: %v", syncErr)
	}
	if webViewCalled.Load() {
		t.Fatal("ProviderEgo failure/cancellation must not fall back to WebView")
	}
	if mgr.IsAuthenticating("ego-sync") {
		t.Fatal("expected IsAuthenticating(ego-sync) == false after cancel")
	}
	rec, ok := mgr.Get("ego-sync")
	if !ok || rec.Status != StatusMissing || rec.LastError != "" || rec.Spec.Provider != ProviderWebView {
		t.Fatalf("expected clean StatusMissing & preserved WebView provider after cancel, got: %+v", rec)
	}
}

func TestCookieExpiryEvaluationStatusBuildRuntimeDataAndEnsureReady(t *testing.T) {
	now := time.Now()
	past := now.Add(-1 * time.Hour).Unix()
	soon := now.Add(6 * time.Hour).Unix()
	far := now.Add(72 * time.Hour).Unix()

	// 1. Direct evaluateCookieExpiry checks.
	infoSoon := evaluateCookieExpiry([]StoredCookie{
		{Name: "sid", Value: "v1", Domain: "app.example.com", Expires: soon},
		{Name: "pref", Value: "v2", Domain: "app.example.com", Expires: far},
	}, []string{"sid"}, now)
	if infoSoon.Expired || !infoSoon.ExpiringSoon || infoSoon.EarliestExpiresAt != soon || len(infoSoon.ExpiredCookieNames) != 0 {
		t.Fatalf("unexpected soon expiry info: %+v", infoSoon)
	}

	infoFar := evaluateCookieExpiry([]StoredCookie{
		{Name: "sid", Value: "v1", Domain: "app.example.com", Expires: far},
	}, []string{"sid"}, now)
	if infoFar.Expired || infoFar.ExpiringSoon || infoFar.EarliestExpiresAt != far {
		t.Fatalf("unexpected far expiry info: %+v", infoFar)
	}

	// Required cookie expired even though a session cookie remains -> Expired = true.
	infoReqExpired := evaluateCookieExpiry([]StoredCookie{
		{Name: "sid", Value: "dead", Domain: "app.example.com", Expires: past},
		{Name: "theme", Value: "dark", Domain: "app.example.com", Expires: 0},
	}, []string{"sid"}, now)
	if !infoReqExpired.Expired || infoReqExpired.ExpiringSoon || infoReqExpired.EarliestExpiresAt != past || len(infoReqExpired.ExpiredCookieNames) != 1 || infoReqExpired.ExpiredCookieNames[0] != "sid" {
		t.Fatalf("unexpected required-cookie expired info: %+v", infoReqExpired)
	}

	// Non-required timed cookie expired while a session cookie remains -> not expired.
	infoSessionRemains := evaluateCookieExpiry([]StoredCookie{
		{Name: "old_hint", Value: "dead", Domain: "app.example.com", Expires: past},
		{Name: "session", Value: "live", Domain: "app.example.com", Expires: 0},
	}, nil, now)
	if infoSessionRemains.Expired || len(infoSessionRemains.ExpiredCookieNames) != 1 || infoSessionRemains.ExpiredCookieNames[0] != "old_hint" {
		t.Fatalf("expected session cookie to keep payload unexpired, got %+v", infoSessionRemains)
	}

	// 2. End-to-end Manager status flip, BuildRuntimeData filtering, and EnsureReady refresh.
	var refreshCalls atomic.Int32
	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			refreshCalls.Add(1)
			return SecretPayload{
				Type: TypeCookie,
				Cookies: []StoredCookie{
					{Name: "SSO", Value: "fresh_val", Domain: "app.example.com", Path: "/", Expires: far},
				},
				Provider: ProviderWebView,
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sp := Spec{
		ID:       "exp-cred",
		Type:     TypeCookie,
		Origin:   "https://app.example.com",
		Provider: ProviderWebView,
		Ready:    &ReadyCondition{HasCookies: []string{"SSO"}},
	}.Normalized()
	mgr.RegisterSpecs("plugin-a", []Spec{sp})

	// Save a secret with one expired required cookie and one live unexpired cookie.
	_, err = mgr.SaveSecret("exp-cred", SecretPayload{
		Type: TypeCookie,
		Cookies: []StoredCookie{
			{Name: "SSO", Value: "dead_sso", Domain: "app.example.com", Path: "/", Expires: past},
			{Name: "LIVE", Value: "still_ok", Domain: "app.example.com", Path: "/", Expires: soon},
		},
		Provider: ProviderManual,
	})
	if err != nil {
		t.Fatal(err)
	}

	rec, ok := mgr.Get("exp-cred")
	if !ok || rec.Status != StatusExpired || !rec.Expired || rec.ExpiringSoon || len(rec.ExpiredCookieNames) != 1 || rec.ExpiredCookieNames[0] != "SSO" {
		t.Fatalf("expected Get() to report StatusExpired with SSO expired, got %+v", rec)
	}
	if list := mgr.List(); len(list) != 1 || list[0].Status != StatusExpired || !list[0].Expired {
		t.Fatalf("expected List() to report StatusExpired, got %+v", list)
	}
	stMap := mgr.StatusMap([]Spec{sp})
	if st := stMap["exp-cred"]; st.Status != StatusExpired || !st.Expired || st.EarliestExpiresAt != soon {
		t.Fatalf("expected StatusMap() to report StatusExpired, got %+v", st)
	}
	exp, ok := mgr.Explain("exp-cred")
	if !ok || exp.Status != StatusExpired || !exp.Expired || len(exp.ExpiredCookieNames) != 1 || exp.ExpiredCookieNames[0] != "SSO" {
		t.Fatalf("expected Explain() to report StatusExpired, got %+v", exp)
	}

	// BuildRuntimeData must filter out dead cookie "SSO" while keeping live cookie "LIVE".
	rd, ok := mgr.RuntimeDataOf("exp-cred")
	if !ok || rd.Status != StatusExpired || !rd.Expired {
		t.Fatalf("expected RuntimeDataOf to report StatusExpired, got %+v", rd)
	}
	if _, leaked := rd.Cookies["SSO"]; leaked || strings.Contains(rd.CookieHeader, "dead_sso") {
		t.Fatalf("BuildRuntimeData leaked expired cookie: cookies=%v header=%q", rd.Cookies, rd.CookieHeader)
	}
	if rd.Cookies["LIVE"] != "still_ok" || !strings.Contains(rd.CookieHeader, "LIVE=still_ok") {
		t.Fatalf("expected live cookie to remain in RuntimeData: cookies=%v header=%q", rd.Cookies, rd.CookieHeader)
	}

	// EnsureReady must NOT return expired cookies — it must trigger acquisition!
	gotSec, err := mgr.EnsureReady(context.Background(), sp, AcquireOptions{Trigger: TriggerUserLogin, ForceInteractive: true})
	if err != nil {
		t.Fatalf("EnsureReady failed: %v", err)
	}
	if refreshCalls.Load() != 1 || len(gotSec.Cookies) != 1 || gotSec.Cookies[0].Value != "fresh_val" {
		t.Fatalf("expected EnsureReady to refresh expired credential, calls=%d sec=%+v", refreshCalls.Load(), gotSec)
	}

	// Now credential is fresh and far from expiring -> EnsureReady returns cached secret without calling provider.
	recAfter, _ := mgr.Get("exp-cred")
	if recAfter.Status != StatusReady || recAfter.Expired || recAfter.ExpiringSoon || recAfter.EarliestExpiresAt != far {
		t.Fatalf("expected StatusReady after refresh, got %+v", recAfter)
	}
	if _, err := mgr.EnsureReady(context.Background(), sp, AcquireOptions{}); err != nil {
		t.Fatalf("second EnsureReady failed: %v", err)
	}
	if refreshCalls.Load() != 1 {
		t.Fatalf("expected cached valid secret on second EnsureReady, got calls=%d", refreshCalls.Load())
	}
}

func TestEmptyOriginWithDomainsMatching(t *testing.T) {
	sp := Spec{
		ID:      "domains-only",
		Type:    TypeCookie,
		Domains: []string{".corp.example.com", "auth.partner.test"},
	}.Normalized()

	if !sp.MatchesURL("https://api.corp.example.com/v1/data") {
		t.Fatal("expected MatchesURL to match subdomain when Origin is empty and Domains is set")
	}
	if !sp.MatchesURL("https://corp.example.com/") {
		t.Fatal("expected MatchesURL to match apex domain in Domains")
	}
	if !sp.MatchesURL("http://auth.partner.test/check") {
		t.Fatal("expected MatchesURL to match second domain in Domains")
	}
	if sp.MatchesURL("https://evil-corp.example.com/") || sp.MatchesURL("https://unrelated.org/") {
		t.Fatal("expected MatchesURL to reject unrelated domains")
	}
	if sp.MatchesURL("ftp://api.corp.example.com/") {
		t.Fatal("expected MatchesURL to reject non-http(s) schemes")
	}

	if !isCookieDomainAuthorized(".corp.example.com", "", sp.effectiveDomains()) {
		t.Fatal("expected isCookieDomainAuthorized to allow matching domain when originHost is empty")
	}
	if !isCookieDomainAuthorized("api.corp.example.com", "", sp.effectiveDomains()) {
		t.Fatal("expected isCookieDomainAuthorized to allow matching subdomain when originHost is empty")
	}
	if isCookieDomainAuthorized("unrelated.org", "", sp.effectiveDomains()) {
		t.Fatal("expected isCookieDomainAuthorized to reject unrelated domain")
	}

	filtered := sp.FilterAuthorizedCookies([]StoredCookie{
		{Name: "SSO", Value: "ok", Domain: ".corp.example.com"},
		{Name: "SUB", Value: "ok2", Domain: "api.corp.example.com"},
		{Name: "BAD", Value: "no", Domain: "other.net"},
	})
	if len(filtered) != 2 {
		t.Fatalf("expected 2 authorized cookies with empty Origin + Domains, got %+v", filtered)
	}
}

func TestRegisterSpecsPreservesUserModifiedAndTracksUsedBy(t *testing.T) {
	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}

	baseSpec := Spec{
		ID:       "shared-sso",
		Name:     "Corp SSO",
		Type:     TypeCookie,
		Origin:   "https://app.corp.test",
		Provider: ProviderWebView,
		LoginURL: "https://app.corp.test/login",
	}
	mgr.RegisterSpecs("bar-b", []Spec{baseSpec})
	mgr.RegisterSpecs("bar-a", []Spec{baseSpec})

	rec, ok := mgr.Get("shared-sso")
	if !ok {
		t.Fatal("expected shared-sso to exist")
	}
	if len(rec.UsedBy) != 2 || rec.UsedBy[0] != "bar-a" || rec.UsedBy[1] != "bar-b" {
		t.Fatalf("expected deduplicated sorted UsedBy [bar-a bar-b], got %+v", rec.UsedBy)
	}
	if rec.UserModified {
		t.Fatal("expected UserModified=false before SaveSpec")
	}

	// User customizes provider, account, origin, domains, refreshOn, headers, and recover via SaveSpec,
	// leaving CDPURL empty so a later plugin default can still populate it.
	silentFalse := false
	saved, err := mgr.SaveSpec(Spec{
		ID:           "shared-sso",
		Name:         "My Custom SSO",
		Account:      "work-profile",
		Type:         TypeCookie,
		Origin:       "https://custom.corp.test",
		Domains:      []string{".custom.corp.test"},
		Provider:     ProviderCDP,
		LoginURL:     "", // intentionally empty so plugin default fills it
		RefreshOn:    []int{401},
		HeaderName:   "X-Custom-Auth",
		HeaderPrefix: "Token ",
		Recover:      &RecoverPolicy{Replay: "none", Silent: &silentFalse},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !saved.UserModified {
		t.Fatal("expected SaveSpec to set UserModified=true")
	}

	// Another plugin registers overlapping spec with different defaults.
	silentTrue := true
	mgr.RegisterSpecs("bar-c", []Spec{{
		ID:           "shared-sso",
		Name:         "Plugin Default Name",
		Account:      "default-acct",
		Type:         TypeCookie,
		Origin:       "https://plugin.corp.test",
		Domains:      []string{".plugin.corp.test"},
		Provider:     ProviderWebView,
		LoginURL:     "https://plugin.corp.test/signin",
		CDPURL:       "http://127.0.0.1:9333",
		RefreshOn:    []int{401, 403},
		HeaderName:   "X-Plugin",
		HeaderPrefix: "Bearer ",
		Recover:      &RecoverPolicy{Replay: "once", Silent: &silentTrue},
	}})

	after, ok := mgr.Get("shared-sso")
	if !ok {
		t.Fatal("expected shared-sso after RegisterSpecs")
	}
	if !after.UserModified {
		t.Fatal("expected UserModified to stay true")
	}
	if len(after.UsedBy) != 3 || after.UsedBy[0] != "bar-a" || after.UsedBy[1] != "bar-b" || after.UsedBy[2] != "bar-c" {
		t.Fatalf("expected UsedBy [bar-a bar-b bar-c], got %+v", after.UsedBy)
	}
	// User-customized fields must be preserved.
	if after.Spec.Name != "My Custom SSO" || after.Spec.Provider != ProviderCDP ||
		after.Spec.Account != "work-profile" || after.Spec.Origin != "https://custom.corp.test" ||
		len(after.Spec.Domains) != 1 || after.Spec.Domains[0] != ".custom.corp.test" ||
		len(after.Spec.RefreshOn) != 1 || after.Spec.RefreshOn[0] != 401 ||
		after.Spec.HeaderName != "X-Custom-Auth" || after.Spec.HeaderPrefix != "Token " ||
		after.Spec.Recover == nil || after.Spec.Recover.Replay != "none" {
		t.Fatalf("expected user-modified fields preserved, got %+v", after.Spec)
	}
	// Previously empty fields should receive newly declared plugin defaults.
	if after.Spec.LoginURL != "https://plugin.corp.test/signin" || after.Spec.CDPURL != "http://127.0.0.1:9333" {
		t.Fatalf("expected empty fields to be filled from plugin defaults, got LoginURL=%q CDPURL=%q", after.Spec.LoginURL, after.Spec.CDPURL)
	}
	// UsedBy is exposed on Status and Explain too.
	st := after.ToStatus()
	if len(st.UsedBy) != 3 {
		t.Fatalf("expected UsedBy on Status, got %+v", st.UsedBy)
	}
	exp, _ := mgr.Explain("shared-sso")
	if len(exp.UsedBy) != 3 {
		t.Fatalf("expected UsedBy on Explain, got %+v", exp.UsedBy)
	}
}

func TestClearBackoffAndInteractiveUpgradeOverSilent(t *testing.T) {
	silentStarted := make(chan struct{}, 1)
	silentCancelled := make(chan struct{}, 1)
	var interactiveCalls atomic.Int32
	var changeEvents atomic.Int32

	mgr, err := NewManager(t.TempDir(), NewMemoryBackend(), LoginHandlers{
		WebView: func(ctx context.Context, sp Spec) (SecretPayload, error) {
			silent, allowInter, _ := SilentModeFromContext(ctx)
			if silent && !allowInter {
				select {
				case silentStarted <- struct{}{}:
				default:
				}
				<-ctx.Done()
				select {
				case silentCancelled <- struct{}{}:
				default:
				}
				return SecretPayload{}, ctx.Err()
			}
			interactiveCalls.Add(1)
			if interactiveCalls.Load() == 1 {
				return SecretPayload{}, ErrUserCancelled
			}
			return SecretPayload{
				Type:     TypeBearer,
				Token:    "interactive_ok_token",
				Provider: ProviderWebView,
			}, nil
		},
		OnChangeDetail: func(ev ChangeEvent) {
			changeEvents.Add(1)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mgr.Cooldown = 10 * time.Minute

	silentTrue := true
	promptFalse := false
	sp := Spec{
		ID:       "upgrade-cred",
		Type:     TypeBearer,
		Origin:   "https://api.example.test",
		Provider: ProviderWebView,
		Recover: &RecoverPolicy{
			Silent:            &silentTrue,
			PromptOnAuto:      &promptFalse,
			BackoffInitialSec: 300,
			BackoffMaxSec:     3600,
		},
	}.Normalized()
	mgr.RegisterSpecs("test-bar", []Spec{sp})

	// 1. Trigger a user cancel to enter backoff, then verify ClearBackoff resets it.
	if _, err := mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{Trigger: TriggerUserLogin, ForceInteractive: true}); !errors.Is(err, ErrUserCancelled) {
		t.Fatalf("expected ErrUserCancelled, got %v", err)
	}
	expBefore, _ := mgr.Explain("upgrade-cred")
	if expBefore.BackoffUntil == 0 || expBefore.CancelCount != 1 {
		t.Fatalf("expected active backoff & cancelCount=1, got %+v", expBefore)
	}

	prevChanges := changeEvents.Load()
	mgr.ClearBackoff("upgrade-cred")
	if changeEvents.Load() <= prevChanges {
		t.Fatal("expected ClearBackoff to emit status change event")
	}
	expAfter, _ := mgr.Explain("upgrade-cred")
	if expAfter.BackoffUntil != 0 || expAfter.BackoffRemainingSec != 0 || expAfter.CancelCount != 0 {
		t.Fatalf("expected ClearBackoff to reset backoff and cancelCount, got %+v", expAfter)
	}
	hist := mgr.History("upgrade-cred", 5)
	if len(hist) == 0 || hist[0].Outcome != "backoff_cleared" {
		t.Fatalf("expected backoff_cleared history event, got %+v", hist)
	}

	// 2. Start a silent background refresh in flight; upgrade it with ForceInteractive.
	silentErrCh := make(chan error, 1)
	go func() {
		_, err := mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{Trigger: TriggerAuto})
		silentErrCh <- err
	}()

	select {
	case <-silentStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for silent refresh to start")
	}

	// Interactive login arrives while silent refresh is in flight -> cancels silent cleanly and succeeds!
	payload, err := mgr.AcquireWithOptions(context.Background(), sp, AcquireOptions{
		Trigger:          TriggerUserLogin,
		ForceInteractive: true,
	})
	if err != nil {
		t.Fatalf("expected interactive upgrade to succeed, got %v", err)
	}
	if payload.Token != "interactive_ok_token" {
		t.Fatalf("unexpected upgraded payload: %+v", payload)
	}

	select {
	case <-silentCancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("expected silent refresh context to be cancelled on interactive upgrade")
	}
	if err := <-silentErrCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected superseded silent refresh to return context.Canceled, got %v", err)
	}
	rec, _ := mgr.Get("upgrade-cred")
	if rec.Status != StatusReady || rec.BackoffUntil != 0 || rec.CancelCount != 0 {
		t.Fatalf("expected clean StatusReady with zero backoff after upgrade, got %+v", rec)
	}
}

