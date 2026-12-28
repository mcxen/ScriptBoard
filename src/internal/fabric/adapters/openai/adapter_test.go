package openai_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/fabric"
	openaiadapter "scriptboard/src/internal/fabric/adapters/openai"
	"scriptboard/src/internal/store"
)

// TestOpenAIAdapterAsPluggableMount verifies that:
//  1. Without an enabled "openai" mount in FabricSettings.Adapters, /v1/models and /v1/chat/completions return 404.
//  2. Once mounted as one pluggable ProtocolAdapter, it routes via ai-model-gateway
//     (token-hub-usage.js -> model-router.choose -> privacy.filter -> openai-adapter.invoke)
//     with vision routing, low-quota economy fallback, and streaming backup failover.
func TestOpenAIAdapterAsPluggableMount(t *testing.T) {
	var quotaRemaining atomic.Int64
	quotaRemaining.Store(800)
	thSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rem := quotaRemaining.Load()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"total":1000,"used":%d,"remaining":%d,"models":[{"name":"model-a-vision","used":200}]}`, 1000-rem, rem)
	}))
	defer thSrv.Close()

	var failModelA atomic.Bool
	var sawLeakedBody atomic.Bool
	openAISrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		if strings.Contains(string(bodyBytes), "SECRET_CLIENT_COOKIE") {
			sawLeakedBody.Store(true)
		}
		var req map[string]any
		_ = json.Unmarshal(bodyBytes, &req)
		model := fabric.AsString(req["model"])
		stream := fabric.AsBool(req["stream"])

		if model == "model-a-vision" && failModelA.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"message":"model-a overloaded"}}`))
			return
		}
		if !stream {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "chatcmpl-1",
				"object":  "chat.completion",
				"created": 1700000000,
				"model":   model,
				"choices": []map[string]any{{
					"index":         0,
					"message":       map[string]any{"role": "assistant", "content": "ok " + model},
					"finish_reason": "stop",
				}},
			})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, tok := range []string{"hello ", "from ", model} {
			b, _ := json.Marshal(map[string]any{
				"id":      "chatcmpl-s1",
				"object":  "chat.completion.chunk",
				"created": 1700000000,
				"model":   model,
				"choices": []map[string]any{{"index": 0, "delta": map[string]any{"content": tok}}},
			})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			if flusher != nil {
				flusher.Flush()
			}
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer openAISrv.Close()

	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := "sbfk-adapter-test-key-0123456789abcdef"
	settings := st.Settings()
	settings.Fabric.Enabled = true
	settings.Fabric.Key = key
	// Configure token-hub-usage.js endpoint via standard scriptVars (no TokenHub field in FabricSettings!).
	settings.ScriptVars = map[string]map[string]string{
		"token-hub-usage": {"endpoint": thSrv.URL + "/credits"},
	}
	if err := st.SetSettings(settings); err != nil {
		t.Fatal(err)
	}
	mgr, err := cred.NewManager(dir, cred.NewMemoryBackend(), cred.LoginHandlers{})
	if err != nil {
		t.Fatal(err)
	}

	svc := fabric.NewService(fabric.Options{
		DataDir:  dir,
		Store:    st,
		Cache:    cache.Open(filepath.Join(dir, "cache")),
		CredMgr:  func() *cred.Manager { return mgr },
		Adapters: []fabric.ProtocolAdapter{openaiadapter.New()},
	})
	h := svc.HTTPHandler()

	// 1. Before enabling the openai mount, /v1/models is 404 (core gateway does NOT hardcode OpenAI!).
	unmountedReq := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	unmountedReq.RemoteAddr = "127.0.0.1:12345"
	unmountedReq.Header.Set("Authorization", "Bearer "+key)
	unmountedRec := httptest.NewRecorder()
	h.ServeHTTP(unmountedRec, unmountedReq)
	if unmountedRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when openai adapter mount is disabled, got %d", unmountedRec.Code)
	}

	// 2. Mount the OpenAI adapter cleanly in FabricSettings.Adapters.
	settings.Fabric.Adapters = []store.FabricAdapterMount{{
		ID:       "openai-default",
		Protocol: openaiadapter.ProtocolName,
		Enabled:  true,
		Prefix:   "/v1",
		Pipeline: "ai-model-gateway",
		Config: map[string]any{
			"upstreamBaseURL":   openAISrv.URL + "/v1",
			"lowQuotaThreshold": 100,
			"models": []map[string]any{
				{"id": "model-a-vision", "provider": "token-hub", "supportsVision": true, "priority": 1},
				{"id": "model-b-economy", "provider": "token-hub", "economy": true, "priority": 10},
				{"id": "model-c-backup", "provider": "backup", "supportsVision": true, "fallback": true, "priority": 20},
			},
		},
	}}
	if err := st.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	// 3. GET /v1/models now responds via the mounted adapter.
	mReq := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	mReq.RemoteAddr = "127.0.0.1:12345"
	mReq.Header.Set("Authorization", "Bearer "+key)
	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, mReq)
	if mRec.Code != http.StatusOK || !strings.Contains(mRec.Body.String(), "model-a-vision") {
		t.Fatalf("GET /v1/models failed: %d %s", mRec.Code, mRec.Body.String())
	}

	// 4. Sufficient quota (800) + image message -> routes to model-a-vision, cookie stripped.
	imgReq := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{
		"model": "auto",
		"messages": [{"role": "user", "content": [{"type": "image_url", "image_url": {"url": "https://example.com/a.png"}}]}]
	}`))
	imgReq.RemoteAddr = "127.0.0.1:12345"
	imgReq.Header.Set("Authorization", "Bearer "+key)
	imgReq.Header.Set("Cookie", "sid=SECRET_CLIENT_COOKIE")
	imgReq.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, imgReq)
	if rec1.Code != http.StatusOK || rec1.Header().Get("X-SB-Routed-Model") != "model-a-vision" {
		t.Fatalf("vision route failed: code=%d model=%q body=%s", rec1.Code, rec1.Header().Get("X-SB-Routed-Model"), rec1.Body.String())
	}
	if sawLeakedBody.Load() {
		t.Fatalf("privacy.filter leaked cookie to upstream")
	}

	// 5. Low quota (20 <= 100) -> routes to model-b-economy (with fresh service cache).
	quotaRemaining.Store(20)
	svc2 := fabric.NewService(fabric.Options{
		DataDir:  dir,
		Store:    st,
		Cache:    cache.Open(t.TempDir()),
		CredMgr:  func() *cred.Manager { return mgr },
		Adapters: []fabric.ProtocolAdapter{openaiadapter.New()},
	})
	lowReq := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{
		"model": "auto",
		"messages": [{"role": "user", "content": "hi"}]
	}`))
	lowReq.RemoteAddr = "127.0.0.1:12345"
	lowReq.Header.Set("Authorization", "Bearer "+key)
	lowReq.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	svc2.HTTPHandler().ServeHTTP(rec2, lowReq)
	if rec2.Code != http.StatusOK || rec2.Header().Get("X-SB-Routed-Model") != "model-b-economy" {
		t.Fatalf("low quota route failed: code=%d model=%q body=%s", rec2.Code, rec2.Header().Get("X-SB-Routed-Model"), rec2.Body.String())
	}

	// 6. Streaming failover: Model A returns 503 -> falls back to Model C over SSE.
	quotaRemaining.Store(900)
	failModelA.Store(true)
	svc3 := fabric.NewService(fabric.Options{
		DataDir:  dir,
		Store:    st,
		Cache:    cache.Open(t.TempDir()),
		CredMgr:  func() *cred.Manager { return mgr },
		Adapters: []fabric.ProtocolAdapter{openaiadapter.New()},
	})
	gwSrv := httptest.NewServer(svc3.HTTPHandler())
	defer gwSrv.Close()

	streamReq, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, gwSrv.URL+"/v1/chat/completions", strings.NewReader(`{
		"model": "auto",
		"stream": true,
		"messages": [{"role": "user", "content": [{"type":"image_url","image_url":{"url":"https://example.com/a.png"}}]}]
	}`))
	streamReq.Header.Set("Authorization", "Bearer "+key)
	streamReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var text strings.Builder
	sawDone := false
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			sawDone = true
			break
		}
		var chunk map[string]any
		if json.Unmarshal([]byte(data), &chunk) == nil {
			if choices, ok := chunk["choices"].([]any); ok && len(choices) > 0 {
				if c0, ok := choices[0].(map[string]any); ok {
					if d, ok := c0["delta"].(map[string]any); ok {
						text.WriteString(fabric.AsString(d["content"]))
					}
				}
			}
		}
	}
	if !sawDone || text.String() != "hello from model-c-backup" {
		t.Fatalf("expected fallback SSE from model-c-backup, sawDone=%v text=%q", sawDone, text.String())
	}
}
