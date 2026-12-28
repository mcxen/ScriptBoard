package fabric

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/store"
)

func newTestFabricService(t *testing.T, configure func(*store.Settings)) (*Service, *store.Store, *cred.Manager) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	settings := st.Settings()
	settings.Fabric.Enabled = true
	settings.Fabric.Key = "sbfk-test-primary-key-0123456789abcdef"
	if configure != nil {
		configure(&settings)
	}
	if err := st.SetSettings(settings); err != nil {
		t.Fatal(err)
	}
	mgr, err := cred.NewManager(dir, cred.NewMemoryBackend(), cred.LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(Options{
		DataDir: dir,
		Store:   st,
		Cache:   cache.Open(filepath.Join(dir, "cache")),
		CredMgr: func() *cred.Manager { return mgr },
	})
	return svc, st, mgr
}

func doFabricReq(t *testing.T, handler http.Handler, method, path, apiKey string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rdr = strings.NewReader(b)
		default:
			raw, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			rdr = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, rdr)
	req.RemoteAddr = "127.0.0.1:54321"
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestCatalogPluginFallbackAndStorePrecedence(t *testing.T) {
	service, storage, _ := newTestFabricService(t, nil)
	const source = `export function meta() { return {name: "Sensor"} }
	export function data() {
		return {operations: {read: {kind: "source"}}}
	}`
	manifest := plugins.Manifest{ID: "sensor", Name: "Sensor"}
	if err := plugins.Save(service.dataDir, manifest, source); err != nil {
		t.Fatal(err)
	}
	plugin := service.discoverComponents()[manifest.ID]
	if plugin.source != "plugin" || plugin.scriptID != plugins.ScriptPrefix+manifest.ID {
		t.Fatalf("unexpected plugin mapping: %q %q", plugin.source, plugin.scriptID)
	}
	const stored = `export function data() {
		return {id: "sensor", mode: "data-only", operations: {read: {kind: "source"}}}
	}
	export function render() { return {} }
	export function read() { return 1 }`
	if err := storage.SaveScript(store.Script{ID: "stored", Name: "Stored", Source: stored}); err != nil {
		t.Fatal(err)
	}
	report, err := CheckSource("stored", stored, false)
	if err != nil || !report.HasUI || !report.HasData {
		t.Fatalf("source inspection: %+v, %v", report, err)
	}
	for _, component := range service.Catalog(nil).Components {
		if component.ID == manifest.ID {
			if component.Source != "script" || component.HasUI {
				t.Fatalf("expected data-only store entry: %+v", component)
			}
			return
		}
	}
	t.Fatal("stored component missing from catalog")
}

func TestPhase1CatalogAndDataOnlyAndBarComponents(t *testing.T) {
	svc, st, _ := newTestFabricService(t, nil)

	// 1. Add a data-only JS component (no UI meta()/render()).
	dataOnlyJS := `
export function data() {
  return {
    id: "dws-cleaner",
    version: "1.2.0",
    description: "DWS 指标清洗组件",
    operations: {
      aggregate: {
        kind: "transform",
        description: "汇总指标值",
        inputSchema: "dws.raw.v1",
        outputSchema: "dws.agg.v1",
      },
    },
  };
}

export function aggregate(input, ctx) {
  const items = Array.isArray(input.items) ? input.items : [];
  const total = items.reduce((sum, x) => sum + Number(x.val || 0), 0);
  return { count: items.length, total, traceId: ctx.traceId };
}
`
	if err := st.SaveScript(store.Script{ID: "dws-cleaner", Name: "DWS", Source: dataOnlyJS}); err != nil {
		t.Fatal(err)
	}

	// 2. Add a .bar component exporting data().
	barWithData := `<bar protocol-version="0" version="2.0.0" id="colab-feed" title="AI CoLab">
<script><![CDATA[
export function data() {
  return {
    id: "colab-feed",
    version: "2.0.0",
    operations: {
      summarize: {
        kind: "transform",
        outputSchema: "colab.summary.v1"
      }
    }
  };
}
export function summarize(input) {
  return { ok: true, topic: input.topic || "default" };
}
export default {
  render() { return { tray: { text: "CoLab" } }; }
};
]]></script>
</bar>`
	if err := st.SaveScript(store.Script{ID: "colab-feed", Name: "AI CoLab", Kind: store.KindBar, Source: barWithData}); err != nil {
		t.Fatal(err)
	}

	h := svc.HTTPHandler()
	key := st.Settings().Fabric.Key

	// GET /v1/data returns catalog including generic built-ins + bundled token-hub-usage.js + data-only JS + .bar.
	rec := doFabricReq(t, h, http.MethodGet, "/v1/data", key, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/data status=%d body=%s", rec.Code, rec.Body.String())
	}
	var catEnv struct {
		Data  CatalogData  `json:"data"`
		Meta  EnvelopeMeta `json:"meta"`
		Error *FabricError `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &catEnv); err != nil {
		t.Fatal(err)
	}
	if catEnv.Error != nil || !strings.HasPrefix(catEnv.Meta.TraceID, "sbf-") {
		t.Fatalf("unexpected catalog envelope: %+v", catEnv)
	}
	found := map[string]ComponentSummary{}
	for _, c := range catEnv.Data.Components {
		found[c.ID] = c
	}
	for _, want := range []string{"token-hub-usage", "privacy", "sink", "usage-providers", "dws-cleaner", "colab-feed"} {
		if _, ok := found[want]; !ok {
			t.Fatalf("catalog missing component %q; got %v", want, found)
		}
	}
	// Core fabric must NOT register domain-specific OpenAI components unless the openai adapter is plugged in.
	if _, hasOpenAI := found["openai-adapter"]; hasOpenAI {
		t.Errorf("core fabric catalog should not hardcode openai-adapter without mounting the adapter")
	}
	if found["token-hub-usage"].Source != "builtin-script" {
		t.Errorf("expected token-hub-usage to be discovered dynamically from builtin JS script, got source=%q", found["token-hub-usage"].Source)
	}
	if found["dws-cleaner"].HasUI {
		t.Errorf("dws-cleaner should be data-only (hasUI=false)")
	}
	if !found["colab-feed"].HasUI {
		t.Errorf("colab-feed .bar component should report hasUI=true")
	}

	// POST /v1/data/dws-cleaner/aggregate.v1 (version-qualified ref)
	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/dws-cleaner/aggregate.v1", key, map[string]any{
		"items": []map[string]any{{"val": 10}, {"val": 25.5}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("invoke dws-cleaner.aggregate.v1 failed: %d %s", rec.Code, rec.Body.String())
	}
	var aggEnv Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &aggEnv); err != nil {
		t.Fatal(err)
	}
	if aggEnv.Meta.Component != "dws-cleaner" || aggEnv.Meta.Operation != "aggregate" || aggEnv.Meta.Schema != "dws.agg.v1" || aggEnv.Meta.Ref != "dws-cleaner.aggregate.v1" {
		t.Fatalf("unexpected meta: %+v", aggEnv.Meta)
	}
	dm := aggEnv.Data.(map[string]any)
	if asFloat(dm["total"]) != 35.5 || asFloat(dm["count"]) != 2 {
		t.Fatalf("unexpected aggregate data: %+v", dm)
	}

	// POST /v1/data/colab-feed/summarize.v2 + version mismatch check.
	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/colab-feed/summarize.v2", key, map[string]any{"topic": "agents"})
	if rec.Code != http.StatusOK {
		t.Fatalf("invoke colab-feed.summarize.v2 failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/colab-feed/summarize.v1", key, map[string]any{"topic": "agents"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on version mismatch, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestPhase1TokenHubJSComponentCacheSingleFlightAndCreds(t *testing.T) {
	var hits atomic.Int32
	var gotCookie atomic.Value
	thSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		gotCookie.Store(r.Header.Get("Cookie"))
		time.Sleep(40 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"total": 1000,
			"used": 250,
			"models": [
				{"name": "gpt-4o", "used": 200},
				{"name": "gpt-4o-mini", "used": 50}
			]
		}`))
	}))
	defer thSrv.Close()

	svc, st, mgr := newTestFabricService(t, func(s *store.Settings) {
		s.ScriptVars = map[string]map[string]string{
			"token-hub-usage": {"endpoint": thSrv.URL + "/bridge/usage/credits"},
		}
	})

	// Seed scoped TokenHub cookie credential in vault; JS component fetches via webapi + AuthTransport.
	if _, err := mgr.SaveSpec(cred.Spec{
		ID:       "token-hub",
		Type:     cred.TypeCookie,
		Origin:   thSrv.URL,
		Provider: cred.ProviderManual,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SaveSecret("token-hub", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderManual,
		Cookies: []cred.StoredCookie{{
			Name:   "sb_session",
			Value:  "secret_th_cookie_xyz",
			Domain: "127.0.0.1",
			Path:   "/",
		}},
	}); err != nil {
		t.Fatal(err)
	}

	h := svc.HTTPHandler()
	key := st.Settings().Fabric.Key

	// 5 concurrent callers -> single-flight deduplicates to 1 upstream fetch!
	const workers = 5
	var wg sync.WaitGroup
	codes := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rec := doFabricReq(t, h, http.MethodGet, "/v1/data/token-hub-usage/quota", key, nil)
			codes[idx] = rec.Code
		}(i)
	}
	wg.Wait()
	for i, c := range codes {
		if c != http.StatusOK {
			t.Fatalf("worker %d status=%d", i, c)
		}
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected single-flight 1 upstream hit across %d callers, got %d", workers, got)
	}
	if ck, _ := gotCookie.Load().(string); !strings.Contains(ck, "sb_session=secret_th_cookie_xyz") {
		t.Fatalf("expected AuthTransport to inject scoped cookie, got %q", ck)
	}

	// Next call hits 30s TTL cache.
	rec := doFabricReq(t, h, http.MethodGet, "/v1/data/token-hub-usage/quota", key, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cached quota call failed: %d", rec.Code)
	}
	var env Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.Meta.Cached || env.Meta.Schema != "tokenhub.quota.v1" {
		t.Fatalf("expected cached=true schema=tokenhub.quota.v1, got %+v", env.Meta)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected cache hit without upstream call, got %d hits", hits.Load())
	}

	// POST /v1/data/token-hub-usage/normalize runs the JS pure transform.
	normRec := doFabricReq(t, h, http.MethodPost, "/v1/data/token-hub-usage/normalize", key, env.Data)
	if normRec.Code != http.StatusOK {
		t.Fatalf("normalize failed: %d %s", normRec.Code, normRec.Body.String())
	}
	var normEnv Envelope
	if err := json.Unmarshal(normRec.Body.Bytes(), &normEnv); err != nil {
		t.Fatal(err)
	}
	if normEnv.Meta.Schema != "ai.quota.v1" {
		t.Fatalf("expected ai.quota.v1 schema, got %+v", normEnv.Meta)
	}
	nm := normEnv.Data.(map[string]any)
	if asString(nm["provider"]) != "token-hub" || asFloat(nm["remaining"]) != 750 {
		t.Fatalf("unexpected normalized quota: %+v", nm)
	}
}

func TestPhase1ScopedAuthWriteGuardAndLoopback(t *testing.T) {
	svc, st, _ := newTestFabricService(t, func(s *store.Settings) {
		s.Fabric.LAN = false
		s.Fabric.AllowWrite = false
		s.Fabric.Keys = []store.FabricAPIKey{
			{
				ID:         "readonly-tokenhub",
				Key:        "sbfk-scoped-readonly-key-111111111111",
				Scopes:     []string{ScopeDataRead},
				AllowOps:   []string{"token-hub-usage.normalize"},
				AllowWrite: false,
			},
			{
				ID:         "writer-sink",
				Key:        "sbfk-scoped-writer-key-22222222222222",
				Scopes:     []string{ScopeDataRead, ScopeDataWrite},
				AllowOps:   []string{"sink.file"},
				AllowWrite: true,
			},
		}
	})
	h := svc.HTTPHandler()

	if rec := doFabricReq(t, h, http.MethodGet, "/v1/data", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without key, got %d", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/data", nil)
	req.RemoteAddr = "192.168.1.50:9999"
	req.Header.Set("Authorization", "Bearer "+st.Settings().Fabric.Key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from LAN IP when LAN=false, got %d", rec.Code)
	}

	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/token-hub-usage/normalize", "sbfk-scoped-readonly-key-111111111111", map[string]any{"total": 100, "used": 20})
	if rec.Code != http.StatusOK {
		t.Fatalf("scoped key should allow token-hub-usage.normalize: %d %s", rec.Code, rec.Body.String())
	}
	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/privacy/filter", "sbfk-scoped-readonly-key-111111111111", map[string]any{"a": 1})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("scoped key must reject privacy.filter: got %d", rec.Code)
	}

	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/sink/file", st.Settings().Fabric.Key, map[string]any{"filename": "test.json", "ok": true})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on sink.file without write permission, got %d %s", rec.Code, rec.Body.String())
	}

	rec = doFabricReq(t, h, http.MethodPost, "/v1/data/sink/file", "sbfk-scoped-writer-key-22222222222222", map[string]any{"filename": "out.json", "hello": "fabric"})
	if rec.Code != http.StatusOK {
		t.Fatalf("writer key should succeed on sink.file: %d %s", rec.Code, rec.Body.String())
	}
	written, err := os.ReadFile(filepath.Join(svc.dataDir, "fabric-out", "out.json"))
	if err != nil || !strings.Contains(string(written), "fabric") {
		t.Fatalf("expected fabric-out/out.json to be written, err=%v content=%s", err, string(written))
	}
}

func TestPhase2PipelineYAMLStreamingAndGenericHTTPJSONAdapter(t *testing.T) {
	svc, st, _ := newTestFabricService(t, func(s *store.Settings) {
		s.Fabric.Adapters = []store.FabricAdapterMount{{
			ID:       "clean-quota-api",
			Protocol: "http-json",
			Enabled:  true,
			Prefix:   "/v1/endpoints/clean-quota",
			Pipeline: "quota-sanitize-pipe",
			Config:   map[string]any{"rawData": true},
		}}
	})

	// Add a streaming JS component emitting delta events via context.emit().
	streamJS := `
export function data() {
  return {
    id: "event-emitter",
    version: "1.0.0",
    operations: {
      emitTicks: {
        kind: "adapter",
        streaming: true,
        outputSchema: "ticks.v1"
      }
    }
  };
}
export function emitTicks(input, ctx) {
  if (typeof ctx.emit === "function") {
    ctx.emit({ seq: 1, label: input.label || "ok" });
    ctx.emit({ seq: 2, label: input.label || "ok" });
  }
  return { count: 2, done: true };
}
`
	if err := st.SaveScript(store.Script{ID: "event-emitter", Name: "Emitter", Source: streamJS}); err != nil {
		t.Fatal(err)
	}

	// Custom conditional pipeline with privacy filtering + quota normalization.
	customYAML := `
id: quota-sanitize-pipe
version: 1
description: 过滤敏感头并按条件标准化额度

steps:
  - id: clean
    use: privacy.filter
    input: ${input}
    fields: [cookie, authorization]

  - id: norm
    use: token-hub-usage.normalize
    when: "${clean.total} > 0"
    input: ${clean}

output:
  cleaned: ${clean}
  normalized: ${norm}
`
	if _, err := svc.SavePipeline([]byte(customYAML)); err != nil {
		t.Fatal(err)
	}

	streamPipeYAML := `
id: tick-stream-pipe
version: 1
steps:
  - id: emit
    use: event-emitter.emitTicks
    input: ${input}
output: ${emit}
`
	if _, err := svc.SavePipeline([]byte(streamPipeYAML)); err != nil {
		t.Fatal(err)
	}

	h := svc.HTTPHandler()
	key := st.Settings().Fabric.Key

	// 1. GET /v1/pipelines/quota-sanitize-pipe/schema
	schemaRec := doFabricReq(t, h, http.MethodGet, "/v1/pipelines/quota-sanitize-pipe/schema", key, nil)
	if schemaRec.Code != http.StatusOK || !strings.Contains(schemaRec.Body.String(), `"ai.quota.v1"`) {
		t.Fatalf("schema failed: %d %s", schemaRec.Code, schemaRec.Body.String())
	}

	// 2. POST /v1/pipelines/quota-sanitize-pipe:run
	runRec := doFabricReq(t, h, http.MethodPost, "/v1/pipelines/quota-sanitize-pipe:run", key, map[string]any{
		"total":         500,
		"used":          120,
		"cookie":        "TOP_SECRET_COOKIE=abc",
		"authorization": "Bearer SUPER_SECRET_TOKEN",
		"models":        []map[string]any{{"name": "qwen-max", "used": 120}},
	})
	if runRec.Code != http.StatusOK {
		t.Fatalf("pipeline run failed: %d %s", runRec.Code, runRec.Body.String())
	}
	var env Envelope
	if err := json.Unmarshal(runRec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	outMap := env.Data.(map[string]any)
	cleaned := outMap["cleaned"].(map[string]any)
	if _, leaked := cleaned["cookie"]; leaked {
		t.Fatalf("privacy.filter leaked cookie")
	}
	norm := outMap["normalized"].(map[string]any)
	if asFloat(norm["remaining"]) != 380 {
		t.Fatalf("expected remaining=380, got %+v", norm)
	}

	// 3. Generic http-json protocol adapter exposes the exact same pipeline at /v1/endpoints/clean-quota.
	epRec := doFabricReq(t, h, http.MethodPost, "/v1/endpoints/clean-quota", key, map[string]any{
		"total":  400,
		"used":   100,
		"cookie": "STRIP_ME",
	})
	if epRec.Code != http.StatusOK {
		t.Fatalf("http-json adapter failed: %d %s", epRec.Code, epRec.Body.String())
	}
	if strings.Contains(epRec.Body.String(), "STRIP_ME") || !strings.Contains(epRec.Body.String(), `"remaining":300`) {
		t.Fatalf("unexpected http-json adapter output: %s", epRec.Body.String())
	}

	// 4. Unified SSE pipeline streaming emits event: delta and event: done.
	gwSrv := httptest.NewServer(h)
	defer gwSrv.Close()
	sReq, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, gwSrv.URL+"/v1/pipelines/tick-stream-pipe:stream", strings.NewReader(`{"label":"fabric"}`))
	sReq.Header.Set("Authorization", "Bearer "+key)
	sReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(sReq)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "event: delta") || !strings.Contains(string(body), "event: done") {
		t.Fatalf("expected delta + done SSE events, got:\n%s", string(body))
	}

	// 5. Traces never leak secrets.
	traceJSON, _ := json.Marshal(svc.Traces().List(10))
	for _, secret := range []string{"TOP_SECRET_COOKIE", "SUPER_SECRET_TOKEN", "STRIP_ME"} {
		if strings.Contains(string(traceJSON), secret) {
			t.Fatalf("trace log leaked secret %q: %s", secret, string(traceJSON))
		}
	}
}

// TestBridgeUnauthenticatedLANDeviceAndVideoStreams verifies ScriptBoard's
// middleware bridge capability (e.g. Mi Home / smart-home portals):
//   - Complex cookie-protected upstream APIs and media streams have their
//     cookies injected and refreshed by ScriptBoard's cred.Manager.
//   - Explicitly configured mounts with network="lan", auth="none" expose
//     clean unauthenticated device SSE streams and MJPEG video streams to
//     private LAN clients (e.g. 192.168.x.x), while keeping /v1/data locked
//     down and rejecting public IPs + stripping upstream Set-Cookie headers.
func TestBridgeUnauthenticatedLANDeviceAndVideoStreams(t *testing.T) {
	// 1. Mock upstream Mi Home device API requiring cookie auth.
	var deviceTicks atomic.Int32
	deviceUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "mijia_sid=MIJIA_SECRET_COOKIE") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		n := deviceTicks.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"room": "living-room",
			"temp": 24 + n,
			"lamp": "on",
		})
	}))
	defer deviceUpstream.Close()

	// 2. Mock upstream camera MJPEG video stream requiring cookie auth.
	camUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "mijia_sid=MIJIA_SECRET_COOKIE") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
		w.Header().Set("Set-Cookie", "upstream_secret=MUST_NOT_LEAK_TO_LAN")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("--frame\r\nContent-Type: image/jpeg\r\n\r\nJPEG_BYTES_1\r\n--frame\r\nContent-Type: image/jpeg\r\n\r\nJPEG_BYTES_2\r\n"))
	}))
	defer camUpstream.Close()

	svc, st, mgr := newTestFabricService(t, func(s *store.Settings) {
		// Global LAN is OFF; only the explicitly mounted bridges allow private LAN!
		s.Fabric.LAN = false
		s.ScriptVars = map[string]map[string]string{
			"mijia-home": {"api": deviceUpstream.URL + "/devices"},
		}
		s.Fabric.Adapters = []store.FabricAdapterMount{
			{
				ID:       "mijia-device-stream",
				Protocol: "http-json",
				Enabled:  true,
				Prefix:   "/v1/endpoints/mijia-devices",
				Network:  "lan",
				Auth:     "none",
				Config: map[string]any{
					"component":      "mijia-home",
					"operation":      "devices",
					"mode":           "poll-sse",
					"pollIntervalMs": 100,
					"maxEvents":      2,
				},
			},
			{
				ID:       "mijia-cam-video",
				Protocol: "stream-proxy",
				Enabled:  true,
				Prefix:   "/v1/streams/mijia-cam",
				Network:  "lan",
				Auth:     "none",
				Config: map[string]any{
					"upstreamURL":  camUpstream.URL + "/live.mjpeg",
					"credentialId": "mijia",
				},
			},
		}
	})

	// Register JS component that normalizes the Mi Home device API.
	mijiaJS := `
export function data() {
  return {
    id: "mijia-home",
    version: "1.0.0",
    credentials: [{ id: "mijia", type: "cookie", origin: "` + deviceUpstream.URL + `" }],
    operations: {
      devices: {
        kind: "source",
        outputSchema: "mijia.devices.v1",
        credentials: ["mijia"],
      },
    },
  };
}
export async function devices(input, ctx) {
  const resp = await fetch(ctx.vars.api);
  if (!resp.ok) throw new Error("mijia HTTP " + resp.status);
  const raw = await resp.json();
  return { device: raw.room, temperatureC: raw.temp, lightOn: raw.lamp === "on" };
}
`
	if err := st.SaveScript(store.Script{ID: "mijia-home", Name: "米家设备", Source: mijiaJS}); err != nil {
		t.Fatal(err)
	}

	// Seed Mi Home cookie in encrypted vault (covering both device & camera hosts).
	if _, err := mgr.SaveSpec(cred.Spec{
		ID:       "mijia",
		Type:     cred.TypeCookie,
		Origin:   deviceUpstream.URL,
		Domains:  []string{"127.0.0.1"},
		Provider: cred.ProviderManual,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SaveSecret("mijia", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderManual,
		Cookies: []cred.StoredCookie{{
			Name:   "mijia_sid",
			Value:  "MIJIA_SECRET_COOKIE",
			Domain: "127.0.0.1",
			Path:   "/",
		}},
	}); err != nil {
		t.Fatal(err)
	}

	h := svc.HTTPHandler()

	// A. Private LAN client (192.168.1.88) receives unauthenticated normalized SSE device stream!
	devReq := httptest.NewRequest(http.MethodGet, "/v1/endpoints/mijia-devices", nil)
	devReq.RemoteAddr = "192.168.1.88:44444"
	devRec := httptest.NewRecorder()
	h.ServeHTTP(devRec, devReq)
	if devRec.Code != http.StatusOK || !strings.Contains(devRec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("LAN device SSE bridge failed: code=%d ct=%q body=%s", devRec.Code, devRec.Header().Get("Content-Type"), devRec.Body.String())
	}
	if !strings.Contains(devRec.Body.String(), `"temperatureC":25`) || !strings.Contains(devRec.Body.String(), `"temperatureC":26`) || !strings.Contains(devRec.Body.String(), "event: done") {
		t.Fatalf("unexpected polled device SSE stream:\n%s", devRec.Body.String())
	}

	// B. Private LAN client receives unauthenticated MJPEG video stream with cookie injected upstream and Set-Cookie stripped downstream!
	camReq := httptest.NewRequest(http.MethodGet, "/v1/streams/mijia-cam", nil)
	camReq.RemoteAddr = "192.168.1.88:44445"
	camRec := httptest.NewRecorder()
	h.ServeHTTP(camRec, camReq)
	if camRec.Code != http.StatusOK {
		t.Fatalf("LAN video stream bridge failed: code=%d body=%s", camRec.Code, camRec.Body.String())
	}
	if ct := camRec.Header().Get("Content-Type"); !strings.Contains(ct, "multipart/x-mixed-replace") {
		t.Fatalf("expected MJPEG Content-Type preserved, got %q", ct)
	}
	if sc := camRec.Header().Get("Set-Cookie"); sc != "" {
		t.Fatalf("upstream Set-Cookie leaked to LAN client: %q", sc)
	}
	if !strings.Contains(camRec.Body.String(), "JPEG_BYTES_1") || !strings.Contains(camRec.Body.String(), "JPEG_BYTES_2") {
		t.Fatalf("expected streamed JPEG frames, got %q", camRec.Body.String())
	}

	// C. Security boundaries:
	//    1) Public internet IP (8.8.8.8) is ALWAYS blocked with 403 even on auth="none" LAN mounts.
	pubReq := httptest.NewRequest(http.MethodGet, "/v1/streams/mijia-cam", nil)
	pubReq.RemoteAddr = "8.8.8.8:12345"
	pubRec := httptest.NewRecorder()
	h.ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for public IP on LAN mount, got %d", pubRec.Code)
	}
	//    2) Same private LAN client (192.168.1.88) still CANNOT access core /v1/data (403 because global LAN=false).
	coreReq := httptest.NewRequest(http.MethodGet, "/v1/data", nil)
	coreReq.RemoteAddr = "192.168.1.88:44446"
	coreRec := httptest.NewRecorder()
	h.ServeHTTP(coreRec, coreReq)
	if coreRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for LAN client on core /v1/data when global LAN=false, got %d", coreRec.Code)
	}
}
