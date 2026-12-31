package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/store"
)

func TestAppScriptCredential401AutoRefreshAndRecovery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "token-portal-bridge_SSO_TOKEN_V3=sso-app-ok") {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"expired"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"credits": 420}`))
	}))
	defer srv.Close()

	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)
	var hookCalls atomic.Int32
	a.credLoginHook = func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
		hookCalls.Add(1)
		u, _ := url.Parse(sp.Origin)
		return cred.SecretPayload{
			Type: cred.TypeCookie,
			Cookies: []cred.StoredCookie{
				{Name: "token-portal-bridge_SSO_TOKEN_V3", Value: "sso-app-ok", Domain: u.Hostname(), Path: "/"},
			},
			Provider: cred.ProviderWebView,
		}, nil
	}

	scriptSrc := `
export function meta() {
  return {
    name: "Token Hub",
    icon: "log-in",
    credentials: [{
      id: "token-hub",
      type: "cookie",
      origin: ` + `"` + srv.URL + `"` + `,
      provider: "webview",
      loginUrl: ` + `"` + srv.URL + `/bridge/usage/credits"` + `,
      ready: {
        urlIncludes: "/bridge/",
        hasCookies: ["token-portal-bridge_SSO_TOKEN_V3"]
      },
      refreshOn: [401, 403]
    }],
    sources: {
      credits: ` + `"` + srv.URL + `/bridge/usage/credits"` + `
    }
  };
}
export function render(ctx) {
  const d = ctx.sources.credits || {};
  const st = ctx.credentials["token-hub"] || {};
  return {
    title: "Token Hub",
    big: d.credits ? String(d.credits) : "--",
    sub: st.status || ""
  };
}
`
	sc := store.Script{
		ID:     "token-hub-card",
		Name:   "Token Hub",
		Source: scriptSrc,
		Home:   true,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}

	res, err := a.executeOpt(sc, nil, true)
	if err != nil {
		t.Fatalf("executeOpt failed: %v", err)
	}
	if res.Big != "420" {
		t.Fatalf("expected credits=420 after single-flight refresh & retry, got Big=%q Sub=%q", res.Big, res.Sub)
	}
	if hookCalls.Load() != 1 {
		t.Fatalf("expected 1 login hook call, got %d", hookCalls.Load())
	}

	// Second run uses cached Keychain vault secret without opening login window again.
	res2, err := a.executeOpt(sc, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Big != "420" || res2.Sub != "ready" {
		t.Fatalf("expected cached ready credential on rerun, got Big=%q Sub=%q", res2.Big, res2.Sub)
	}
	if hookCalls.Load() != 1 {
		t.Fatalf("expected login hook still at 1 call, got %d", hookCalls.Load())
	}
}

func TestAppBarCredentialIntegrationAndRecovery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "SSO=bar-ok") {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"expired"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance": 88}`))
	}))
	defer srv.Close()

	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)
	a.credLoginHook = func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
		u, _ := url.Parse(sp.Origin)
		return cred.SecretPayload{
			Type: cred.TypeCookie,
			Cookies: []cred.StoredCookie{
				{Name: "SSO", Value: "bar-ok", Domain: u.Hostname(), Path: "/"},
			},
			Provider: cred.ProviderWebView,
		}, nil
	}

	barSrc := `<bar id="auth-bar" title="Auth Bar" version="1.0.0">
  <credentials>
    <credential id="bar-hub" type="cookie" origin="` + srv.URL + `" provider="webview" refresh-on="401,403" />
  </credentials>
  <script><![CDATA[
    let bal = "--";
    export default {
      async scheduled() {
        const res = await fetch("` + srv.URL + `/api/balance");
        if (res.ok) {
          const data = await res.json();
          bal = String(data.balance);
        }
      },
      render() {
        return { tray: { title: bal }, panel: h("Text", {}, "Balance:" + bal) };
      }
    };
  ]]></script>
</bar>`

	sc, err := a.importBarSource(barSrc)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("bar instance WaitIdle timed out")
	}
	snap := inst.Snapshot()
	if snap.Tray == nil || snap.Tray.Title != "88" {
		t.Fatalf("expected bar tray title 88 after auth recovery, got %+v (err=%q)", snap.Tray, snap.Error)
	}
}

func TestCredentialsPageZHAndEnglishParity(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)

	_, err := a.credMgr.SaveSpec(cred.Spec{
		ID:       "token-hub",
		Name:     "Token Hub",
		Type:     cred.TypeCookie,
		Origin:   "https://token-hub.alibaba-inc.com",
		Provider: cred.ProviderWebView,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Render Chinese /credentials page.
	tt := ui.NewTester(a.view, 1100, 760)
	a.openCredentials()
	settle(tt)
	requireText(t, tt, "凭据管理")
	requireText(t, tt, "Token Hub")

	// Switch to English and verify zero leaked CJK text on /credentials.
	a.set.Lang = langEN
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Credentials")
	onlyEnglish(t, tt, "credentials")
}

func TestAppScriptCredentialTemplateAndRuntimeCookies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-SSO-Token") != "sso-tmpl-9" || r.Header.Get("X-CSRF") != "csrf-tmpl-2" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"missing interpolated credential headers"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":"alice","quota":95}`))
	}))
	defer srv.Close()

	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)

	_, err = a.credMgr.SaveSpec(cred.Spec{
		ID:       "my-auth",
		Name:     "My Auth",
		Type:     cred.TypeCookie,
		Provider: cred.ProviderManual,
		Cookies:  []string{"SSO", "csrf"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.credMgr.SaveSecret("my-auth", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderManual,
		Cookies: []cred.StoredCookie{
			{Name: "SSO", Value: "sso-tmpl-9", Path: "/"},
			{Name: "csrf", Value: "csrf-tmpl-2", Path: "/"},
			{Name: "noise", Value: "drop", Path: "/"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	scriptSrc := `
export function meta() {
  return {
    name: "Template Cred",
    icon: "key-round",
    credentials: [{
      id: "my-auth",
      type: "cookie",
      cookies: ["SSO", "csrf"],
      provider: "manual"
    }],
    sources: {
      profile: "` + srv.URL + `/me"
    },
    sourceHeaders: {
      profile: {
        "X-SSO-Token": "{cred.my-auth.cookie.SSO}",
        "X-CSRF": "{cred.my-auth.cookie.csrf}"
      }
    }
  };
}
export function render(ctx) {
  const c = ctx.credentials["my-auth"] || {};
  const p = ctx.sources.profile || {};
  return {
    title: "Template Cred",
    big: p.quota ? String(p.quota) : "--",
    sub: (c.cookies && c.cookies.SSO ? c.cookies.SSO : "") + "|" + (c.status || "")
  };
}
`
	sc := store.Script{
		ID:     "tmpl-cred-card",
		Name:   "Template Cred",
		Source: scriptSrc,
		Home:   true,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}

	res, err := a.executeOpt(sc, nil, true)
	if err != nil {
		t.Fatalf("executeOpt failed: %v", err)
	}
	if res.Big != "95" || res.Sub != "sso-tmpl-9|ready" {
		t.Fatalf("expected interpolated cred headers & runtime cookies, got Big=%q Sub=%q", res.Big, res.Sub)
	}

	// Verify UI form save/edit with domains, pickCookies, and 302 refreshOn.
	a.credForm.open = true
	a.credForm.id = "ui-flex"
	a.credForm.name = "UI Flex"
	a.credForm.domains = ".example.com, .auth.example.com"
	a.credForm.pickCookies = "SSO, csrf"
	a.credForm.refreshOn = "302, 401"
	a.saveCredForm()
	rec, ok := a.credMgr.Get("ui-flex")
	if !ok {
		t.Fatalf("expected ui-flex spec saved via form, note=%q", a.credForm.note)
	}
	a.editCredRecord(rec)
	if a.credForm.pickCookies != "SSO, csrf" || !strings.Contains(a.credForm.domains, ".example.com") {
		t.Fatalf("expected editCredRecord to restore domains & pickCookies, got domains=%q pickCookies=%q", a.credForm.domains, a.credForm.pickCookies)
	}
}

func TestCredentialsPageCancelButtonAndEnglishParity(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)

	started := make(chan struct{}, 1)
	released := make(chan struct{}, 1)
	a.credMgr.SetHandlers(cred.LoginHandlers{
		Ego: func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-ctx.Done()
			select {
			case released <- struct{}{}:
			default:
			}
			return cred.SecretPayload{}, ctx.Err()
		},
	})

	_, err := a.credMgr.SaveSpec(cred.Spec{
		ID:       "ego-ui-cred",
		Name:     "Ego UI Cred",
		Type:     cred.TypeCookie,
		Origin:   "https://example.com",
		Provider: cred.ProviderEgo,
	})
	if err != nil {
		t.Fatal(err)
	}

	syncDone := make(chan error, 1)
	go func() {
		_, err := a.credMgr.SyncCookies(context.Background(), "ego-ui-cred", cred.ProviderEgo, "")
		syncDone <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Ego sync to start")
	}

	tt := ui.NewTester(a.view, 1100, 760)
	a.openCredentials()
	settle(tt)
	requireText(t, tt, "登录中…")
	requireText(t, tt, "终止")

	// Verify English parity shows "Stop" with zero CJK text while authenticating.
	a.set.Lang = langEN
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Stop")
	onlyEnglish(t, tt, "credentials-authenticating")

	// Click Stop button in English mode -> must cancel in-flight sync and hide Stop button.
	if err := tt.Click("Stop"); err != nil {
		t.Fatalf("click Stop failed: %v", err)
	}
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Ego sync cancellation after clicking Stop")
	}
	<-syncDone
	settle(tt)
	requireText(t, tt, "Stopped credential sync Ego UI Cred")
}

func TestCredExpiryAndHealthSummaryHelpers(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	setLang(langZH)
	if lbl, kind := credExpirySummary(true, false, now.Add(-time.Hour).Unix(), now); lbl != "已过期" || kind != credExpiryExpired {
		t.Fatalf("expired = (%q, %v), want (已过期, expired)", lbl, kind)
	}
	if lbl, kind := credExpirySummary(false, true, now.Add(5*time.Hour).Unix(), now); lbl != "5 小时后过期" || kind != credExpirySoon {
		t.Fatalf("expiringSoon hours = (%q, %v), want (5 小时后过期, soon)", lbl, kind)
	}
	if lbl, kind := credExpirySummary(false, true, now.Add(25*time.Minute).Unix(), now); lbl != "25 分钟后过期" || kind != credExpirySoon {
		t.Fatalf("expiringSoon mins = (%q, %v), want (25 分钟后过期, soon)", lbl, kind)
	}
	if lbl, kind := credExpirySummary(false, false, now.Add(72*time.Hour).Unix(), now); lbl != "有效至 06-18" || kind != credExpiryValid {
		t.Fatalf("valid until = (%q, %v), want (有效至 06-18, valid)", lbl, kind)
	}
	if lbl, kind := credExpirySummary(false, false, 0, now); lbl != "" || kind != credExpiryNone {
		t.Fatalf("no expiry = (%q, %v), want (\"\", none)", lbl, kind)
	}

	// English parity for expiry helper
	setLang(langEN)
	if lbl, _ := credExpirySummary(false, true, now.Add(3*time.Hour).Unix(), now); lbl != "Expires in 3h" {
		t.Fatalf("EN expiringSoon = %q, want Expires in 3h", lbl)
	}
	if lbl, _ := credExpirySummary(false, false, now.Add(72*time.Hour).Unix(), now); lbl != "Valid until 06-18" {
		t.Fatalf("EN valid until = %q, want Valid until 06-18", lbl)
	}

	// summarizeBarCredHealth priority checks
	setLang(langZH)
	specs := []cred.Spec{{ID: "a"}, {ID: "b"}}
	if lbl, sev := summarizeBarCredHealth(map[string]cred.Status{
		"a": {ID: "a", Status: cred.StatusReady},
		"b": {ID: "b", Status: cred.StatusReady},
	}, specs, nil); lbl != "凭据正常" || sev != "ok" {
		t.Fatalf("all ready = (%q, %q)", lbl, sev)
	}
	if lbl, sev := summarizeBarCredHealth(map[string]cred.Status{
		"a": {ID: "a", Status: cred.StatusReady, ExpiringSoon: true},
		"b": {ID: "b", Status: cred.StatusReady},
	}, specs, nil); lbl != "即将过期" || sev != "warn" {
		t.Fatalf("expiringSoon = (%q, %q)", lbl, sev)
	}
	if lbl, sev := summarizeBarCredHealth(map[string]cred.Status{
		"a": {ID: "a", Status: cred.StatusPendingLogin},
		"b": {ID: "b", Status: cred.StatusReady},
	}, specs, nil); lbl != "需登录" || sev != "danger" {
		t.Fatalf("pending = (%q, %q)", lbl, sev)
	}
	if lbl, sev := summarizeBarCredHealth(map[string]cred.Status{
		"a": {ID: "a", Status: cred.StatusExpired},
		"b": {ID: "b", Status: cred.StatusPendingLogin},
	}, specs, nil); lbl != "凭据已过期" || sev != "danger" {
		t.Fatalf("expired > pending = (%q, %q)", lbl, sev)
	}
	if lbl, sev := summarizeBarCredHealth(map[string]cred.Status{
		"a": {ID: "a", Status: cred.StatusError},
		"b": {ID: "b", Status: cred.StatusExpired},
	}, specs, nil); lbl != "凭据异常" || sev != "danger" {
		t.Fatalf("error > expired = (%q, %q)", lbl, sev)
	}
}

func TestOnCredentialChangedPurgesCookiesUsesSessionKeyAndRefreshesCustomJSBar(t *testing.T) {
	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)

	var clearedMu sync.Mutex
	var clearedKeys []string
	a.credForm.clearSessionHook = func(key string) {
		clearedMu.Lock()
		clearedKeys = append(clearedKeys, key)
		clearedMu.Unlock()
	}

	// Custom JS .bar component WITHOUT <sources> — verifies onCredentialChanged
	// calls PurgeCredentialCookies AND RefreshRender on non-source components.
	barSrc := `<bar id="custom-js-auth" title="Custom JS Auth" version="1.0.0">
  <credentials>
    <credential id="work-site" account="work" type="cookie" origin="https://app.example.test" provider="webview" />
  </credentials>
  <script><![CDATA[
    export default {
      render() {
        const c = ($metrix.credentials && $metrix.credentials.get("work-site")) || {};
        return {
          tray: { title: c.status || "none" },
          panel: h("Text", {}, "status:" + (c.status || "none"))
        };
      }
    };
  ]]></script>
</bar>`

	sc, err := a.importBarSource(barSrc)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.credMgr.SaveSpec(cred.Spec{
		ID:       "work-site",
		Name:     "Work Site",
		Account:  "work",
		Type:     cred.TypeCookie,
		Origin:   "https://app.example.test",
		Provider: cred.ProviderWebView,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.credMgr.SaveSecret("work-site", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderWebView,
		Cookies: []cred.StoredCookie{
			{Name: "SESSION", Value: "secret-1", Domain: "app.example.test", Path: "/"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("bar instance WaitIdle timed out")
	}
	if got := inst.Snapshot().Tray.Title; got != "ready" {
		t.Fatalf("initial tray title = %q, want ready", got)
	}

	jar, err := a.componentCookieJar(sc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(jar.List()) == 0 {
		t.Fatal("expected credential cookies seeded into bar cookie jar")
	}

	// Clearing the secret must:
	// 1. Clear WebView session using SessionKey() ("cred-work-site-work"),
	// 2. Purge matching cookies from the live .bar cookie jar,
	// 3. Re-render the custom JS .bar instance so tray title transitions to "missing".
	if err := a.credMgr.ClearSecret("work-site"); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if inst.Snapshot().Tray != nil && inst.Snapshot().Tray.Title == "missing" && len(jar.List()) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if got := inst.Snapshot().Tray.Title; got != "missing" {
		t.Fatalf("custom JS bar tray title after ClearSecret = %q, want missing", got)
	}
	if rem := jar.List(); len(rem) != 0 {
		t.Fatalf("expected bar cookie jar purged after ClearSecret, got %+v", rem)
	}
	clearedMu.Lock()
	keysCopy := append([]string(nil), clearedKeys...)
	clearedMu.Unlock()
	foundSessionKey := false
	for _, k := range keysCopy {
		if k == "cred-work-site-work" {
			foundSessionKey = true
			break
		}
	}
	if !foundSessionKey {
		t.Fatalf("expected clearSessionHook called with SessionKey cred-work-site-work, got %v", keysCopy)
	}
}

func TestClearBackoffAndInteractiveUpgradeOverSilentInApp(t *testing.T) {
	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)

	silentBool := true
	promptAuto := false
	sp := cred.Spec{
		ID:       "upgrade-app-cred",
		Name:     "Upgrade App Cred",
		Type:     cred.TypeCookie,
		Origin:   "https://sso.example.test",
		Provider: cred.ProviderWebView,
		Recover: &cred.RecoverPolicy{
			Silent:       &silentBool,
			PromptOnAuto: &promptAuto,
		},
	}
	if _, err := a.credMgr.SaveSpec(sp); err != nil {
		t.Fatal(err)
	}

	// Step 1: Enter cancel backoff, then verify clearBackoffAndRetry clears backoff and succeeds.
	a.credLoginHook = func(ctx context.Context, s cred.Spec) (cred.SecretPayload, error) {
		return cred.SecretPayload{}, cred.ErrUserCancelled
	}
	_, _ = a.credMgr.AcquireWithOptions(context.Background(), sp, cred.AcquireOptions{
		Trigger:          cred.TriggerUserLogin,
		ForceInteractive: true,
	})
	expBefore, ok := a.credMgr.Explain(sp.ID)
	if !ok || expBefore.BackoffRemainingSec <= 0 {
		t.Fatalf("expected active cancel backoff, got %+v", expBefore)
	}

	var interactiveDone atomic.Bool
	a.credLoginHook = func(ctx context.Context, s cred.Spec) (cred.SecretPayload, error) {
		interactiveDone.Store(true)
		return cred.SecretPayload{
			Type:     cred.TypeCookie,
			Provider: cred.ProviderWebView,
			Cookies:  []cred.StoredCookie{{Name: "SSO", Value: "fresh-1", Domain: "sso.example.test", Path: "/"}},
		}, nil
	}
	a.clearBackoffAndRetry(sp)
	if !interactiveDone.Load() {
		t.Fatal("expected clearBackoffAndRetry to invoke interactive login")
	}
	expAfter, _ := a.credMgr.Explain(sp.ID)
	if expAfter.BackoffRemainingSec != 0 || expAfter.Status != cred.StatusReady {
		t.Fatalf("expected cleared backoff & ready status, got %+v", expAfter)
	}

	// Step 2: Start a silent background refresh, then invoke acquireCredentialAsync
	// while IsAuthenticating is true -> must upgrade instead of silently no-oping!
	silentStarted := make(chan struct{}, 1)
	var sawInteractiveUpgrade atomic.Bool
	a.credLoginHook = func(ctx context.Context, s cred.Spec) (cred.SecretPayload, error) {
		trySilent, allowInteractive, _ := cred.SilentModeFromContext(ctx)
		if trySilent && !allowInteractive {
			select {
			case silentStarted <- struct{}{}:
			default:
			}
			<-ctx.Done()
			return cred.SecretPayload{}, ctx.Err()
		}
		sawInteractiveUpgrade.Store(true)
		return cred.SecretPayload{
			Type:     cred.TypeCookie,
			Provider: cred.ProviderWebView,
			Cookies:  []cred.StoredCookie{{Name: "SSO", Value: "upgraded-2", Domain: "sso.example.test", Path: "/"}},
		}, nil
	}

	autoDone := make(chan error, 1)
	go func() {
		_, err := a.credMgr.AcquireWithOptions(context.Background(), sp, cred.AcquireOptions{
			Trigger: cred.TriggerAuto,
		})
		autoDone <- err
	}()

	select {
	case <-silentStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for silent refresh to start")
	}
	if !a.credMgr.IsAuthenticating(sp.ID) {
		t.Fatal("expected IsAuthenticating == true during silent refresh")
	}

	a.acquireCredentialAsync(sp, cred.ProviderWebView)
	<-autoDone

	if !sawInteractiveUpgrade.Load() {
		t.Fatal("expected acquireCredentialAsync to upgrade in-flight silent refresh to interactive login")
	}
	if sec, ok := a.credMgr.GetSecret(sp.ID); !ok || len(sec.Cookies) == 0 || sec.Cookies[0].Value != "upgraded-2" {
		t.Fatalf("expected upgraded secret cookie, got %+v (ok=%v)", sec, ok)
	}
}

func TestCredEditFormExtendedFieldsAndDetailChromeUI(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	// 1. Extended edit form fields (Account, HeaderName, HeaderPrefix, Recover.Silent).
	a.resetNewCredForm()
	a.credForm.id = "ext-form-cred"
	a.credForm.name = "Ext Form Cred"
	a.credForm.account = "corp"
	a.credForm.headerName = "X-Auth-Token"
	a.credForm.headerPrefix = "Token "
	a.credForm.recoverSilent = true
	a.saveCredForm()

	rec, ok := a.credMgr.Get("ext-form-cred")
	if !ok {
		t.Fatalf("expected ext-form-cred saved, note=%q", a.credForm.note)
	}
	if !rec.UserModified || rec.Spec.Account != "corp" || rec.Spec.HeaderName != "X-Auth-Token" || rec.Spec.HeaderPrefix != "Token " || !rec.Spec.Recover.ShouldTrySilent() {
		t.Fatalf("unexpected saved record: %+v", rec)
	}
	a.editCredRecord(rec)
	if a.credForm.account != "corp" || a.credForm.headerName != "X-Auth-Token" || a.credForm.headerPrefix != "Token " || !a.credForm.recoverSilent {
		t.Fatalf("editCredRecord did not restore extended fields: %+v", a.credForm)
	}

	// 2. Detail Shell Chrome (TopCapsule, TopActions, BottomDock) + Credential Health Pill
	//    + Credential Recovery Strip + barCredentialsSection in /bar/{id} view mode.
	barSrc := `<bar id="chrome-cred-bar" title="Chrome Cred Bar" version="1.0.0">
  <credentials>
    <credential id="chrome-cred" name="Chrome Auth" type="cookie" origin="https://chrome.example.test" provider="ego" />
  </credentials>
  <script><![CDATA[
    let tab = "feed";
    let likes = 0;
    export default {
      render() {
        return {
          tray: { title: tab },
          panel: h("Text", {}, "Panel " + tab),
          detailChrome: {
            topCapsule: {
              value: tab,
              onChange: (v) => { tab = v; },
              items: [
                { id: "feed", label: "Feed" },
                { id: "saved", label: "Saved" }
              ]
            },
            topActions: [
              { id: "compose", label: "Compose", onClick: () => { likes += 10; } }
            ],
            bottomStatus: "Likes: " + likes,
            bottomActions: [
              { id: "like", label: "Like +1", onClick: () => { likes += 1; } }
            ]
          },
          detail: h("VStack", {},
            h("Text", {}, "ActiveTab:" + tab),
            h("Text", {}, "LikeCount:" + likes)
          )
        };
      }
    };
  ]]></script>
</bar>`

	sc, err := a.importBarSource(barSrc)
	if err != nil {
		t.Fatal(err)
	}
	a.syncDeclaredCredentials()
	// Put credential in expired state so both Health Pill and Recovery Strip appear.
	_, err = a.credMgr.SaveSecret("chrome-cred", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderEgo,
		Cookies: []cred.StoredCookie{
			{Name: "SID", Value: "old", Domain: "chrome.example.test", Path: "/", Expires: time.Now().Add(-time.Hour).Unix()},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Main window /full/{id}: TopCapsule, TopActions, BottomDock, Health Pill, Recovery Strip.
	tt := ui.NewTester(a.view, 1280, 860)
	a.router.Push("/full/" + sc.ID)
	settle(tt)
	settle(tt)
	requireText(t, tt, "Feed")
	requireText(t, tt, "Saved")
	requireText(t, tt, "Compose")
	requireText(t, tt, "Like +1")
	requireText(t, tt, "Likes: 0")
	requireText(t, tt, "凭据已过期")

	// Dispatch TopCapsule click and BottomDock action click.
	click(t, tt, "Saved")
	waitForText(t, tt, "ActiveTab:saved")
	click(t, tt, "Like +1")
	waitForText(t, tt, "Likes: 1")

	// Standalone detail window renders TopCapsule, TopActions, BottomDock, Health Pill too.
	detWin := ui.NewTester(func() { a.detailWindowView(sc.ID) }, 980, 680)
	settle(detWin)
	requireText(t, detWin, "Saved")
	requireText(t, detWin, "Compose")
	requireText(t, detWin, "Like +1")
	requireText(t, detWin, "凭据已过期")

	// The component workbench keeps session controls in an explicit section.
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	settle(tt)
	requireText(t, tt, "凭据提供器")
	requireText(t, tt, "Chrome Auth")
	click(t, tt, "数据源与权限")
	settle(tt)
	click(t, tt, "管理会话")
	settle(tt)
	requireText(t, tt, "Ego/CDP 同步")

	// Verify English mode has zero leaked CJK on /full/{id} and /bar/{id}.
	a.set.Lang = langEN
	setLang(langEN)
	settle(tt)
	onlyEnglish(t, tt, "bar-view-with-creds")
	a.router.Push("/full/" + sc.ID)
	settle(tt)
	requireText(t, tt, "Auth expired")
	onlyEnglish(t, tt, "full-bar-chrome-creds")
}

func TestCredentialActionButtonsAreNotDuplicated(t *testing.T) {
	a := newTestApp(t)
	barSrc := `<bar id="dup-cred-bar" title="Dup Cred Bar" version="1.0.0">
  <credentials>
    <credential id="dup-cred-wv" name="WV Auth" type="cookie" origin="https://wv.example.test" provider="webview" ready-cookies="uid,token" />
    <credential id="dup-cred-man" name="Manual Auth" type="cookie" origin="https://man.example.test" provider="manual" ready-cookies="sid" />
  </credentials>
  <script><![CDATA[
    export default { render() { return { tray: { title: "dup" }, panel: h("Text", {}, "ok") }; } };
  ]]></script>
</bar>`
	sc, err := a.importBarSource(barSrc)
	if err != nil {
		t.Fatal(err)
	}
	a.syncDeclaredCredentials()
	if _, err := a.credMgr.SaveSecret("dup-cred-wv", cred.SecretPayload{
		Type: cred.TypeCookie, Provider: cred.ProviderWebView,
		Cookies: []cred.StoredCookie{
			{Name: "uid", Value: "1", Domain: "wv.example.test", Path: "/"},
			{Name: "token", Value: "tok", Domain: "wv.example.test", Path: "/"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.credMgr.SaveSecret("dup-cred-man", cred.SecretPayload{
		Type: cred.TypeCookie, Provider: cred.ProviderManual,
		Cookies: []cred.StoredCookie{
			{Name: "sid", Value: "s", Domain: "man.example.test", Path: "/"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	sp, err := a.barSpecOf(sc)
	if err != nil {
		t.Fatal(err)
	}
	countText := func(tt *ui.Tester, want string) int {
		n := 0
		for _, s := range tt.Texts() {
			if s == want {
				n++
			}
		}
		return n
	}

	// Inspector credentials card: 2 credentials -> exactly 2 内置登录 and 2 手动导入 (not 4 and 3).
	tt := ui.NewTester(func() { a.barCredentialsSection(pal(), sc.ID, sp) }, 680, 860)
	settle(tt)
	if got := countText(tt, "内置登录"); got != 2 {
		t.Errorf("barCredentialsSection rendered %d 内置登录 buttons, want 2; texts: %v", got, tt.Texts())
	}
	if got := countText(tt, "手动导入"); got != 2 {
		t.Errorf("barCredentialsSection rendered %d 手动导入 buttons, want 2; texts: %v", got, tt.Texts())
	}

	// Credential management page (/credentials): webview primary button and manual primary import button also duplicated.
	mgmt := ui.NewTester(func() { a.credentialsPage(false) }, 1200, 1000)
	settle(mgmt)
	if got := countText(mgmt, "内置登录"); got != 2 {
		t.Errorf("credentialsPage rendered %d 内置登录 buttons, want 2; texts: %v", got, mgmt.Texts())
	}
	// One "手动导入" text on this page is also the manual provider badge label.
	if got := countText(mgmt, "手动导入"); got != 3 {
		t.Errorf("credentialsPage rendered %d 手动导入 buttons, want 2; texts: %v", got, mgmt.Texts())
	}
}
