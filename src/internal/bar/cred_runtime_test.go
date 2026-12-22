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
