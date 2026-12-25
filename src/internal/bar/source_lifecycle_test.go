package bar

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/cred"
)

const sourceLifecycleXML = `<bar id="test-lifecycle">
  <permissions><network origin="https://example.test"/></permissions>
  <inputs><input name="account" default="alice"/></inputs>
  <sources><source name="main" url="https://example.test/{{inputs.account}}" cache="1m" refresh="1h"/></sources>
  <script><![CDATA[
    const s = $metrix.sources.main;
    export default {
      transformSource(name, json) {
        if (name !== 'main' || json.code !== 0) throw Error('private: ' + json.value);
        return json.value;
      },
      render(){return {panel:h('Text', {}, [s.data, s.error && s.error.kind, s.stale, s.cached].join('|'))}}
    }
  ]]></script>
</bar>`

func TestSourceManifestValidation(t *testing.T) {
	valid, err := Parse(sourceLifecycleXML)
	if err != nil {
		t.Fatal(err)
	}
	s := valid.Sources[0]
	if s.Method != "GET" || s.Network != "auto" || s.Timeout != 15*time.Second || !s.StaleIfError || s.Retries != 1 || s.resolve(MergeInputs(valid, nil)) != "https://example.test/alice" {
		t.Fatal(s)
	}
	for _, tc := range [][2]string{
		{`name="main"`, `name="__proto__"`}, {`name="main"`, `name=""`},
		{`</sources>`, `<source name="main" url="https://example.test"/></sources>`},
		{`</sources>`, `</sources><sources/>`}, {`inputs.account`, `inputs.missing`},
		{`{{inputs.account}}`, `{{env.account}}`}, {`url="https`, `url="file`},
		{`origin="https://example.test"`, `origin="https://wrong.test"`},
		{`cache="1m"`, `cache="-1h"`}, {`cache="1m"`, `method="POST"`},
		{`cache="1m"`, `credential="undeclared"`}, {`cache="1m"`, `header="oops"`},
		{`cache="1m"`, `retries="3"`}, {`cache="1m"`, `timeout="0"`},
		{`cache="1m"`, `stale-if-error="maybe"`}, {`refresh="1h"`, `refresh="1ms"`},
	} {
		if _, err := Parse(strings.Replace(sourceLifecycleXML, tc[0], tc[1], 1)); err == nil {
			t.Errorf("accepted %s", tc[1])
		}
	}
}

func sourceInstance(t *testing.T, xml string, opts Options) *Instance {
	t.Helper()
	sp, err := Parse(xml)
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewInstance(sp, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.Close)
	return i
}

func expectSourcePanel(t *testing.T, i *Instance, text string) {
	t.Helper()
	if !i.WaitIdle(2 * time.Second) {
		t.Fatal("source did not settle")
	}
	s := i.Snapshot()
	if s.Panel == nil || s.Panel.Text != text || s.Error != "" {
		t.Fatalf("want %s, got panel=%+v logs=%v error=%s", text, s.Panel, s.Logs, s.Error)
	}
}

func TestSourceBusinessErrorAndCacheValidation(t *testing.T) {
	var calls atomic.Int32
	opts := Options{DataDir: t.TempDir(), Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			return jsonResponse(200, `{"code":0,"value":"ok"}`), nil
		}
		return jsonResponse(200, `{"code":42,"value":"secret"}`), nil
	})}}
	i := sourceInstance(t, sourceLifecycleXML, opts)
	expectSourcePanel(t, i, "ok||false|false")
	i.RefreshManual()
	expectSourcePanel(t, i, "ok|business|true|false")
	if strings.Contains(strings.Join(i.Snapshot().Logs, " "), "secret") {
		t.Fatal("business error leaked")
	}
	i.Close()
	i = sourceInstance(t, sourceLifecycleXML, opts)
	expectSourcePanel(t, i, "ok||false|true")
	i.Close()
	// A component update can invalidate an otherwise fresh cached response.
	i = sourceInstance(t, strings.Replace(sourceLifecycleXML, "json.code !== 0", "json.code !== 42", 1), opts)
	expectSourcePanel(t, i, "secret||false|false")
	if calls.Load() != 3 {
		t.Fatal(calls.Load())
	}
}

func TestSourceCancelOnInputChangeAndOffline(t *testing.T) {
	started, canceled := make(chan string, 2), make(chan string, 2)
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/bob" {
			started <- r.URL.Path
			<-r.Context().Done()
			canceled <- r.URL.Path
			return nil, r.Context().Err()
		}
		return jsonResponse(200, `{"code":0,"value":"bob"}`), nil
	})}
	i := sourceInstance(t, sourceLifecycleXML, Options{Client: client})
	waitPath := func(ch chan string, path string) {
		t.Helper()
		select {
		case got := <-ch:
			if got != path {
				t.Fatalf("wanted %s got %s", path, got)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout: %s", path)
		}
	}
	waitPath(started, "/alice")
	i.UpdateInputs(map[string]string{"account": "bob"}, "en")
	waitPath(canceled, "/alice")
	expectSourcePanel(t, i, "bob||false|false")
	i.UpdateInputs(map[string]string{"account": "other"}, "en")
	waitPath(started, "/other")
	i.SetOffline(true)
	waitPath(canceled, "/other")
	expectSourcePanel(t, i, "|offline|false|false")
	i.UpdateInputs(map[string]string{"account": "bob"}, "en")
	i.SetOffline(false)
	expectSourcePanel(t, i, "bob||false|false")
}

func TestSourceCredentialReplayAndAccountIsolation(t *testing.T) {
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{WebView: func(context.Context, cred.Spec) (cred.SecretPayload, error) {
		return cred.SecretPayload{Type: cred.TypeBearer, Token: "renewed"}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	xml := strings.Replace(sourceLifecycleXML, `<sources>`, `<credentials><credential id="demo" type="bearer" origin="https://example.test" provider="webview" login-url="https://example.test/login"/></credentials><sources>`, 1)
	xml = strings.Replace(xml, `name="main"`, `name="main" credential="demo"`, 1)
	var calls atomic.Int32
	opts := Options{Credentials: mgr, DataDir: t.TempDir(), Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		switch r.Header.Get("Authorization") {
		case "Bearer renewed":
			return jsonResponse(200, `{"code":0,"value":"first"}`), nil
		case "Bearer another":
			return jsonResponse(200, `{"code":0,"value":"second"}`), nil
		default:
			return jsonResponse(401, `{}`), nil
		}
	})}}
	i := sourceInstance(t, xml, opts)
	expectSourcePanel(t, i, "first||false|false")
	i.Close()
	if _, err = mgr.SaveSecret("demo", cred.SecretPayload{Type: cred.TypeBearer, Token: "another"}); err != nil {
		t.Fatal(err)
	}
	i = sourceInstance(t, xml, opts)
	expectSourcePanel(t, i, "second||false|false")
	if calls.Load() != 3 {
		t.Fatalf("unexpected request count: %d", calls.Load())
	}
}

func TestSourceStatusLoginAndLogout(t *testing.T) {
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
		WebView: func(context.Context, cred.Spec) (cred.SecretPayload, error) {
			return cred.SecretPayload{Type: cred.TypeBearer, Token: "logged-in"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	xml := `<bar id="source-login">
	<credentials><credential id="demo" type="bearer" origin="https://example.test" provider="webview" login-url="https://example.test/login"><recover replay="none"/></credential></credentials>
	<sources><source name="main" url="https://example.test/data" credential="demo"/></sources>
	<script><![CDATA[export default { render() {
		const s = $metrix.sources.main;
		return {panel:h('Column',{},$metrix.sourceStatus(s,{lang:'en',title:'Inbox'}),h('Text',{},s.data || '-'))};
	}}]]></script></bar>`
	var hits atomic.Int32
	i := sourceInstance(t, xml, Options{Credentials: mgr, Client: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits.Add(1)
		if req.Header.Get("Authorization") == "Bearer logged-in" {
			return jsonResponse(200, `"private-data"`), nil
		}
		return jsonResponse(403, `{}`), nil
	})}})
	if !i.WaitIdle(2 * time.Second) {
		t.Fatal("startup")
	}
	var action string
	for _, a := range CollectActions(i.Snapshot()) {
		if a.Text == "Sign in" {
			action = a.ID
		}
	}
	if action == "" {
		t.Fatalf("missing login: %v", CollectTexts(i.Snapshot().Panel))
	}
	got, ok := i.InvokeActionSync(action, 2*time.Second)
	if !ok || !strings.Contains(strings.Join(CollectTexts(got.Panel), " "), "private-data") {
		t.Fatalf("login: %v, %v", CollectTexts(got.Panel), got.Logs)
	}
	if err := mgr.ClearSecret("demo"); err != nil {
		t.Fatal(err)
	}
	i.RefreshRender()
	if !i.WaitIdle(2 * time.Second) {
		t.Fatal("logout")
	}
	texts := strings.Join(CollectTexts(i.Snapshot().Panel), " ")
	if strings.Contains(texts, "private-data") || !strings.Contains(texts, "Sign in") || hits.Load() != 2 {
		t.Fatalf("logout: texts=%s hits=%d", texts, hits.Load())
	}
}

func TestSourceFormatHelpers(t *testing.T) {
	script := `export default { render(){ const f=$metrix.format; return {panel:h('Text',{},[f.percent(0.125,1),f.quota(3,10,'GB'),f.money(12.5,'CNY'),f.resetTime(5400000,0),f.updatedAt(null)].join('|'))} } }`
	_, snap, _, err := CheckRender(fmt.Sprintf(`<bar id="helpers"><script><![CDATA[%s]]></script></bar>`, script), "en")
	if err != nil || snap.Panel == nil || snap.Panel.Text != "12.5%|3 / 10 GB|¥12.50|1h 30m|—" {
		t.Fatalf("helpers: %v %+v", err, snap.Panel)
	}
}
