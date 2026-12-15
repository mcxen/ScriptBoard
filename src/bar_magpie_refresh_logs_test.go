package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func TestMagpieBarManualRefreshSendsLiveRequestAndLogsErrors(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	var mu sync.Mutex
	var reqURLs []string
	var reqCacheControls []string
	var remaining atomic.Int32
	var statusCode atomic.Int32
	remaining.Store(40)
	statusCode.Store(200)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/magpie/quotas") {
			mu.Lock()
			reqURLs = append(reqURLs, r.URL.RequestURI())
			reqCacheControls = append(reqCacheControls, r.Header.Get("Cache-Control"))
			mu.Unlock()
		}
		code := int(statusCode.Load())
		if code != 200 {
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"error":{"message":"upstream gateway timeout"}}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/hello":
			_, _ = w.Write([]byte(`{"name":"magpie","version":"0.2.0"}`))
		case "/v1/magpie/concurrency":
			_, _ = w.Write([]byte(`{"active":[],"requests":0,"tools":0,"waiting":0}`))
		case "/v1/magpie/usage":
			_, _ = w.Write([]byte(`{"period":"30d","calls":100,"errors":0,"input":1000,"output":500,"cost":1.2}`))
		case "/v1/magpie/quotas":
			rem := remaining.Load()
			_, _ = fmt.Fprintf(w, `{"object":"list","data":[{"provider":"codex","name":"ChatGPT","kind":"subscription","plan":"pro","user":"u@example.com","last":true,"windows":[{"name":"5 hours","used":%d,"remaining":%d}]}]}`, 100-rem, rem)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = false
	a.client = srv.Client()

	raw, err := os.ReadFile(filepath.Join("..", "docs", "examples", "magpie-quotas.bar"))
	if err != nil {
		t.Fatalf("read magpie-quotas.bar: %v", err)
	}
	if _, err := a.importBarSource(string(raw)); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	a.setBarInput("magpie-quotas", "baseUrl", srv.URL)
	a.setBarInput("magpie-quotas", "queryMode", "kept")
	a.selectBarComponent("magpie-quotas")
	a.router.Push("/bar/magpie-quotas")

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)

	inst := a.barInsts["magpie-quotas"]
	if inst == nil {
		t.Fatal("expected magpie-quotas instance to be created")
	}
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("initial WaitIdle timed out")
	}
	a.drainHeadlessPosts()
	settle(tt)

	// Initial scheduled fetch under queryMode="kept" should use ?kept=1 and render 40.
	mu.Lock()
	if len(reqURLs) == 0 || reqURLs[0] != "/v1/magpie/quotas?kept=1" {
		t.Fatalf("initial quotas requests = %v, want /v1/magpie/quotas?kept=1", reqURLs)
	}
	mu.Unlock()
	requireText(t, tt, "40")

	// Update server value to 88 and trigger manual host Refresh (top bar / tray / debug retry).
	remaining.Store(88)
	a.refreshBar("magpie-quotas")
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("manual refresh WaitIdle timed out")
	}
	a.drainHeadlessPosts()
	settle(tt)

	mu.Lock()
	lastURI := reqURLs[len(reqURLs)-1]
	lastCC := reqCacheControls[len(reqCacheControls)-1]
	mu.Unlock()
	if lastURI != "/v1/magpie/quotas" {
		t.Fatalf("manual refresh requested %q, want live /v1/magpie/quotas (without ?kept=1)", lastURI)
	}
	if !strings.Contains(strings.ToLower(lastCC), "no-cache") {
		t.Fatalf("manual refresh Cache-Control = %q, want no-cache", lastCC)
	}
	requireText(t, tt, "88")
	if st := a.refreshStateOf("magpie-quotas"); st.phase != refreshOK {
		t.Fatalf("after successful manual refresh phase = %v (err=%q), want refreshOK", st.phase, st.errMsg)
	}

	// Now simulate HTTP 500 error and trigger manual Refresh: must record error logs
	// and mark refresh state as refreshError (not false-green refreshOK).
	statusCode.Store(500)
	a.refreshBar("magpie-quotas")
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("error refresh WaitIdle timed out")
	}
	a.drainHeadlessPosts()
	settle(tt)

	if st := a.refreshStateOf("magpie-quotas"); st.phase != refreshError {
		t.Fatalf("after HTTP 500 refresh phase = %v, want refreshError", st.phase)
	}
	snap := inst.Snapshot()
	if len(snap.Logs) == 0 {
		t.Fatal("expected HTTP 500 error logs to be recorded, got none")
	}
	if gotErr := latestLogError(snap.Logs); !strings.Contains(gotErr, "500") && !strings.Contains(gotErr, "upstream gateway timeout") {
		t.Fatalf("latestLogError = %q, want 500/upstream error (logs=%v)", gotErr, snap.Logs)
	}
	requireText(t, tt, "报错")
}

func TestBarSilentCatchStillCapturesNetworkLogs(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	var fail atomic.Bool
	fail.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"bad key"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	// A .bar component that catches fetch errors silently without calling $metrix.log().
	silentXML := fmt.Sprintf(`<bar protocol-version="0" version="1.0.0" id="silent-bar" title="Silent Bar" icon="gauge" refresh="60s">
  <permissions><network origin="http://*" /></permissions>
  <script><![CDATA[
    let status = "init";
    export default {
      async scheduled() {
        try {
          const r = await fetch(%q + "/v1/data?api_key=secret123");
          if (!r.ok) { status = "err-" + r.status; return; }
          status = "ok";
        } catch (e) {
          status = "caught";
        }
      },
      render() {
        return { tray: { title: status }, panel: h("Text", {}, status) };
      }
    };
  ]]></script>
</bar>`, srv.URL)

	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = false
	a.client = srv.Client()
	if _, err := a.importBarSource(silentXML); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	sc, _ := a.store.Script("silent-bar")
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatalf("ensureBarInstance: %v", err)
	}
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	snap := inst.Snapshot()
	if len(snap.Logs) == 0 {
		t.Fatal("expected automatic runtime HTTP error log even without $metrix.log")
	}
	joined := strings.Join(snap.Logs, "\n")
	if !strings.Contains(joined, "401") {
		t.Fatalf("expected 401 in automatic logs, got: %s", joined)
	}
	if strings.Contains(joined, "secret123") {
		t.Fatalf("expected api_key query param to be redacted in logs, got: %s", joined)
	}
	if got := latestLogError(snap.Logs); !strings.Contains(got, "401") {
		t.Fatalf("latestLogError = %q, want 401", got)
	}

	// Recover server and refresh: automatic OK marker clears the error badge.
	fail.Store(false)
	a.refreshBar("silent-bar")
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("recovery WaitIdle timed out")
	}
	a.drainHeadlessPosts()
	snap = inst.Snapshot()
	if got := latestLogError(snap.Logs); got != "" {
		t.Fatalf("expected error to clear after clean refresh, got %q (logs=%v)", got, snap.Logs)
	}
}

func TestMagpieScriptPreservesErrorLogsOnCachedFallback(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	var fail atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"gateway down"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/hello":
			_, _ = w.Write([]byte(`{"name":"magpie","version":"0.2.0"}`))
		case "/v1/magpie/concurrency":
			_, _ = w.Write([]byte(`{"active":[],"requests":0,"tools":0,"waiting":0}`))
		case "/v1/magpie/usage":
			_, _ = w.Write([]byte(`{"period":"30d","calls":10,"errors":0,"input":100,"output":50,"cost":0.1}`))
		case "/v1/magpie/quotas":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"provider":"codex","name":"ChatGPT","kind":"subscription","user":"u@example.com","last":true,"windows":[{"name":"5 hours","used":45,"remaining":55}]}]}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	rawJS, err := os.ReadFile(filepath.Join("..", "docs", "examples", "magpie-quotas.js"))
	if err != nil {
		t.Fatalf("read magpie-quotas.js: %v", err)
	}

	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = false
	a.client = srv.Client()
	sc := store.Script{
		ID:     "magpie-js-test",
		Name:   "Magpie JS",
		Source: string(rawJS),
		Origin: store.OriginUser,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatalf("SaveScript: %v", err)
	}
	a.setVar(sc, "gateway", srv.URL)
	a.toggleMenuBar(sc.ID)

	meta, err := a.metaOf(sc)
	if err != nil {
		t.Fatalf("metaOf: %v", err)
	}
	_, vals := a.viewOf(sc.ID, meta.Dims)
	key := a.runKeyOf(sc.ID, sc, meta, vals)
	st := a.ensure(key, sc, vals)
	if st.res.Big != "55%" {
		t.Fatalf("initial Big = %q, want 55%%", st.res.Big)
	}

	// Fail on refresh: cached result is kept on screen, AND error logs are preserved.
	fail.Store(true)
	a.refreshScript(sc)
	st = a.runs[key]
	if st == nil {
		t.Fatal("expected runState after refreshScript")
	}
	if got := latestLogError(st.res.Logs); !strings.Contains(got, "500") {
		t.Fatalf("expected HTTP 500 in preserved script logs, got latestLogError=%q logs=%v", got, st.res.Logs)
	}
	if rf := a.refreshStateOf(sc.ID); rf.phase != refreshError {
		t.Fatalf("expected script refreshState=refreshError on HTTP 500, got %v (err=%q)", rf.phase, rf.errMsg)
	}
}
