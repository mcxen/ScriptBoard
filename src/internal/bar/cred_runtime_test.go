package bar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/cred"
)

func TestParseDeclarativeCredentialRulesAndRecoverPolicy(t *testing.T) {
	src := `<bar protocol-version="0" version="1.0.0" id="token-hub-demo" title="TokenHub">
  <credentials>
    <credential
      id="token-hub"
      account="work"
      type="cookie"
      origin="https://token-hub.alibaba-inc.com"
      domains=".alibaba-inc.com"
      provider="webview"
      login-url="https://token-hub.alibaba-inc.com/bridge/usage/credits">
      <invalidate status="401,403" />
      <invalidate redirect-host="login.alibaba-inc.com" />
      <invalidate content-type="text/html" body-contains="login" />
      <invalidate json-path="code" json-codes="401,UNAUTHENTICATED" />
      <recover replay="once" silent="true" silent-timeout="3s" backoff-initial="2m" backoff-max="30m" />
    </credential>
  </credentials>
  <script><![CDATA[
    export default { render() { return { tray: { title: "ok" }, panel: h("Text", {}, "ok") }; } };
  ]]></script>
</bar>`

	sp, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(sp.Credentials) != 1 {
		t.Fatalf("expected 1 credential, got %d", len(sp.Credentials))
	}
	cs := sp.Credentials[0]
	if cs.ID != "token-hub" || cs.Account != "work" || cs.SessionKey() != "cred-token-hub-work" {
		t.Fatalf("unexpected credential identity: %+v", cs)
	}
	if len(cs.Invalidate) != 4 {
		t.Fatalf("expected 4 invalidate rules, got %+v", cs.Invalidate)
	}
	if cs.Invalidate[1].RedirectHosts[0] != "login.alibaba-inc.com" {
		t.Fatalf("unexpected redirect rule: %+v", cs.Invalidate[1])
	}
	if cs.Recover == nil || !cs.Recover.ShouldTrySilent() || cs.Recover.EffectiveSilentTimeout() != 3*time.Second || cs.Recover.BackoffInitialSec != 120 || cs.Recover.BackoffMaxSec != 1800 {
		t.Fatalf("unexpected recover policy: %+v", cs.Recover)
	}
}

func TestBarCredentialsRuntimePromiseReuseAndSSO302Replay(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("SSO")
		if err != nil || c.Value != "ok_token" {
			w.Header().Set("Location", "https://sso.internal.test/login?ticket=SECRET_123")
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance":88.5}`))
	}))
	defer srv.Close()

	var loginCalls atomic.Int32
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
		WebView: func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
			loginCalls.Add(1)
			time.Sleep(40 * time.Millisecond)
			u, _ := url.Parse(sp.Origin)
			return cred.SecretPayload{
				Type: cred.TypeCookie,
				Cookies: []cred.StoredCookie{
					{Name: "SSO", Value: "ok_token", Domain: u.Hostname(), Path: "/"},
				},
				Provider: cred.ProviderWebView,
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	src := `<bar protocol-version="0" version="1.0.0" id="sso-runtime-test" title="SSO Test">
  <credentials>
    <credential id="hub" type="cookie" origin="` + srv.URL + `" provider="webview" login-url="` + srv.URL + `/login">
      <invalidate redirect-host="sso.internal.test" />
      <recover replay="once" silent="true" prompt-on-auto="true" />
    </credential>
  </credentials>
  <script><![CDATA[
    let balance = "pending";
    let samePromise = false;
    let histCount = 0;
    let explainStatus = "";
    export default {
      async scheduled() {
        // Trigger SSO 302 auto-recovery + replay transparently via plain fetch().
        const res = await fetch("` + srv.URL + `/api/balance");
        const data = await res.json();
        balance = String(data.balance);
        histCount = $metrix.credentials.history("hub", 5).length;
        const exp = $metrix.credentials.explain("hub");
        explainStatus = exp ? exp.status : "";

        // Concurrent refresh() calls must reuse the exact same Promise.
        const p1 = $metrix.credentials.refresh("hub");
        const p2 = $metrix.credentials.refresh("hub");
        samePromise = (p1 === p2);
        await p1;
        await $metrix.credentials.ensureReady("hub");
        $metrix.invalidate();
      },
      render() {
        return {
          tray: { title: balance },
          panel: h("Column", { preferredWidth: 280 },
            h("Text", {}, "balance=" + balance),
            h("Text", {}, "samePromise=" + String(samePromise)),
            h("Text", {}, "hist=" + String(histCount)),
            h("Text", {}, "explain=" + explainStatus)
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{
		DataDir:     t.TempDir(),
		Credentials: mgr,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("runtime error: %s", snap.Error)
	}
	joined := strings.Join(CollectTexts(snap.Panel), " | ")
	for _, want := range []string{"balance=88.5", "samePromise=true", "hist=1", "explain=ready"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in panel texts, got: %s", want, joined)
		}
	}
	// 1 call for 302 auto-recovery + 1 single-flight call for the 2 concurrent refresh() calls = 2 total!
	if got := loginCalls.Load(); got != 2 {
		t.Fatalf("expected 2 total login calls (1 for 302 replay + 1 shared by concurrent refresh), got %d", got)
	}
}

func TestBarCredentialsOmittedIDAndExpiryMetadata(t *testing.T) {
	soonExp := time.Now().Add(4 * time.Hour).Unix()
	pastExp := time.Now().Add(-1 * time.Hour).Unix()

	var loginCalls atomic.Int32
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
		WebView: func(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
			loginCalls.Add(1)
			return cred.SecretPayload{
				Type: cred.TypeCookie,
				Cookies: []cred.StoredCookie{
					{Name: "SSO", Value: "fresh_sso", Domain: "app.example.test", Path: "/", Expires: soonExp},
				},
				Provider: cred.ProviderWebView,
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Register a second consumer so usedBy has multiple entries.
	mgr.RegisterSpecs("other-consumer", []cred.Spec{{
		ID:       "solo",
		Type:     cred.TypeCookie,
		Origin:   "https://app.example.test",
		Provider: cred.ProviderWebView,
		Ready:    &cred.ReadyCondition{HasCookies: []string{"SSO"}},
	}})
	if _, err := mgr.SaveSecret("solo", cred.SecretPayload{
		Type: cred.TypeCookie,
		Cookies: []cred.StoredCookie{
			{Name: "SSO", Value: "expired_sso", Domain: "app.example.test", Path: "/", Expires: pastExp},
		},
		Provider: cred.ProviderManual,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Single-credential .bar: status(), explain(), and login({ interactive: true }) work with omitted id
	// and expose earliestExpiresAt, expired, expiringSoon, expiredCookieNames, usedBy.
	singleSrc := `<bar protocol-version="0" version="1.0.0" id="single-cred-bar" title="Single Cred">
  <credentials>
    <credential id="solo" type="cookie" origin="https://app.example.test" provider="webview" ready-cookies="SSO" />
  </credentials>
  <script><![CDATA[
    let summary = "";
    export default {
      async scheduled() {
        const mapSt = $metrix.credentials.status();
        const stBefore = mapSt && mapSt.solo;
        const expBefore = $metrix.credentials.explain();
        const loginRes = await $metrix.credentials.login({ interactive: true });
        const stAfter = $metrix.credentials.status("solo");
        const expAfter = $metrix.credentials.explain();
        summary = [
          "beforeStatus=" + (stBefore ? stBefore.status : ""),
          "beforeExpired=" + String(stBefore && stBefore.expired),
          "beforeNames=" + (stBefore && stBefore.expiredCookieNames ? stBefore.expiredCookieNames.join(",") : ""),
          "expBeforeExpired=" + String(expBefore && expBefore.expired),
          "usedBy=" + (stBefore && stBefore.usedBy ? stBefore.usedBy.join(",") : ""),
          "expUsedBy=" + (expBefore && expBefore.usedBy ? expBefore.usedBy.join(",") : ""),
          "loginStatus=" + (loginRes ? loginRes.status : ""),
          "afterSoon=" + String(stAfter && stAfter.expiringSoon),
          "afterExpAt=" + String(stAfter && stAfter.earliestExpiresAt > 0),
          "expAfterSoon=" + String(expAfter && expAfter.expiringSoon),
          "expAfterAt=" + String(expAfter && expAfter.earliestExpiresAt > 0)
        ].join("|");
        $metrix.invalidate();
      },
      render() {
        return { tray: { title: "ok" }, panel: h("Text", {}, summary) };
      }
    };
  ]]></script>
</bar>`

	spSingle, err := Parse(singleSrc)
	if err != nil {
		t.Fatal(err)
	}
	instSingle, err := NewInstance(spSingle, Options{
		DataDir:     t.TempDir(),
		Credentials: mgr,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer instSingle.Close()
	if !instSingle.WaitIdle(5 * time.Second) {
		t.Fatal("single-cred WaitIdle timed out")
	}
	snapSingle := instSingle.Snapshot()
	if snapSingle.Error != "" {
		t.Fatalf("single-cred runtime error: %s", snapSingle.Error)
	}
	txt := strings.Join(CollectTexts(snapSingle.Panel), " ")
	for _, want := range []string{
		"beforeStatus=expired",
		"beforeExpired=true",
		"beforeNames=SSO",
		"expBeforeExpired=true",
		"usedBy=other-consumer,single-cred-bar",
		"expUsedBy=other-consumer,single-cred-bar",
		"loginStatus=ready",
		"afterSoon=true",
		"afterExpAt=true",
		"expAfterSoon=true",
		"expAfterAt=true",
	} {
		if !strings.Contains(txt, want) {
			t.Fatalf("expected %q in single-cred summary, got: %s", want, txt)
		}
	}
	if loginCalls.Load() != 1 {
		t.Fatalf("expected 1 login call from login({ interactive: true }), got %d", loginCalls.Load())
	}

	// 2. Multi-credential .bar: omitted id on explain() and login({ ... }) returns a clear error listing IDs.
	multiSrc := `<bar protocol-version="0" version="1.0.0" id="multi-cred-bar" title="Multi Cred">
  <credentials>
    <credential id="alpha" type="cookie" origin="https://alpha.example.test" provider="webview" />
    <credential id="beta" type="cookie" origin="https://beta.example.test" provider="webview" />
  </credentials>
  <script><![CDATA[
    let explainErr = "";
    let loginErr = "";
    export default {
      async scheduled() {
        try {
          $metrix.credentials.explain();
        } catch (e) {
          explainErr = String(e && e.message ? e.message : e);
        }
        try {
          await $metrix.credentials.login({ interactive: true });
        } catch (e) {
          loginErr = String(e && e.message ? e.message : e);
        }
        $metrix.invalidate();
      },
      render() {
        return {
          tray: { title: "ok" },
          panel: h("Column", {},
            h("Text", {}, "explainErr=" + explainErr),
            h("Text", {}, "loginErr=" + loginErr)
          )
        };
      }
    };
  ]]></script>
</bar>`

	spMulti, err := Parse(multiSrc)
	if err != nil {
		t.Fatal(err)
	}
	instMulti, err := NewInstance(spMulti, Options{
		DataDir:     t.TempDir(),
		Credentials: mgr,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer instMulti.Close()
	if !instMulti.WaitIdle(5 * time.Second) {
		t.Fatal("multi-cred WaitIdle timed out")
	}
	snapMulti := instMulti.Snapshot()
	if snapMulti.Error != "" {
		t.Fatalf("multi-cred runtime error: %s", snapMulti.Error)
	}
	multiTxt := strings.Join(CollectTexts(snapMulti.Panel), " | ")
	if !strings.Contains(multiTxt, "alpha") || !strings.Contains(multiTxt, "beta") {
		t.Fatalf("expected multi-cred error to list available credential IDs, got: %s", multiTxt)
	}
	if strings.Contains(multiTxt, "explainErr=|") || strings.HasSuffix(multiTxt, "loginErr=") {
		t.Fatalf("expected both explain() and login({}) to error on multi-cred bar, got: %s", multiTxt)
	}
}

func TestBarInstancePurgeCredentialCookies(t *testing.T) {
	src := `<bar protocol-version="0" version="1.0.0" id="purge-cookie-bar" title="Purge">
  <permissions>
    <network origin="https://app.example.test" />
    <network origin="https://keep.other.test" />
  </permissions>
  <script><![CDATA[
    export default {
      render() { return { tray: { title: "ok" }, panel: h("Text", {}, "ok") }; }
    };
  ]]></script>
</bar>`
	sp, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := NewCookieJar("")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []StoredCookie{
		{Name: "host_c", Value: "1", Domain: "app.example.test", Path: "/"},
		{Name: "wild_c", Value: "2", Domain: ".example.test", Path: "/"},
		{Name: "sub_c", Value: "3", Domain: "sso.example.test", Path: "/"},
		{Name: "keep_c", Value: "4", Domain: "keep.other.test", Path: "/"},
	} {
		if err := jar.Set(c); err != nil {
			t.Fatal(err)
		}
	}

	inst, err := NewInstance(sp, Options{Cookies: jar})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	inst.PurgeCredentialCookies([]string{"https://app.example.test", ".example.test"})

	remaining := jar.List()
	if len(remaining) != 1 || remaining[0].Name != "keep_c" || remaining[0].Domain != "keep.other.test" {
		t.Fatalf("expected only keep.other.test cookie to remain after purge, got %+v", remaining)
	}
}

