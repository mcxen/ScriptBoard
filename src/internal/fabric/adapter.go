package fabric

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/store"
)

// ComponentRegistration allows a host module or ProtocolAdapter to register a
// native Go component with a standard DataDecl and operation handlers.
type ComponentRegistration struct {
	Decl     DataDecl
	HasUI    bool
	Source   string // e.g. "builtin" or "adapter:openai"
	Handlers map[string]NativeOpFunc
}

// ProtocolAdapter is the generic extension interface for exposing SB Data
// Fabric capabilities over external protocols and local/LAN bridges
// (REST/JSON endpoints, live device SSE streams, authenticated media/video
// stream proxies, OpenAI, Webhook receivers, Prometheus exporters, etc.).
type ProtocolAdapter interface {
	// Protocol is the unique adapter type key, e.g. "http-json", "stream-proxy", "openai".
	Protocol() string
	// Description explains what external protocol or bridge this adapter exposes.
	Description() string
	// DefaultPrefix is the default HTTP route prefix when mounted without one.
	DefaultPrefix() string
	// RegisterComponents returns any protocol-specific data() components
	// contributed when this adapter is registered.
	RegisterComponents() []ComponentRegistration
	// RegisterPipelines returns optional default pipeline YAML/JSON templates
	// contributed by this adapter.
	RegisterPipelines() []string
	// MatchPath reports whether r.URL.Path belongs to this mount (used for
	// per-mount network/auth resolution before serving).
	MatchPath(mount store.FabricAdapterMount, path string) bool
	// MatchAndServe handles an authorized HTTP request under an enabled mount.
	// It returns true if the route belonged to this adapter and was handled.
	MatchAndServe(svc *Service, mount store.FabricAdapterMount, p Principal, w http.ResponseWriter, r *http.Request) bool
}

// AdapterSummary describes one registered protocol adapter and its active mounts.
type AdapterSummary struct {
	Protocol      string                     `json:"protocol"`
	Description   string                     `json:"description,omitempty"`
	DefaultPrefix string                     `json:"defaultPrefix,omitempty"`
	Mounts        []store.FabricAdapterMount `json:"mounts,omitempty"`
}

// HTTPJSONAdapter ("http-json") exposes any normalized component operation or
// pipeline as a clean local/LAN HTTP JSON endpoint or live SSE device/event
// stream (including periodic polling SSE for pull-based web APIs such as smart
// home / dashboard portals with host-managed auto-refreshing cookies).
type HTTPJSONAdapter struct{}

func (HTTPJSONAdapter) Protocol() string { return "http-json" }
func (HTTPJSONAdapter) Description() string {
	return "将任意组件或 Pipeline 暴露为标准 HTTP JSON / 实时 SSE 设备事件流（支持定时拉取推流与可选内网免鉴权）"
}
func (HTTPJSONAdapter) DefaultPrefix() string { return "/v1/endpoints" }

func (HTTPJSONAdapter) RegisterComponents() []ComponentRegistration { return nil }
func (HTTPJSONAdapter) RegisterPipelines() []string                 { return nil }

func httpJSONPrefix(mount store.FabricAdapterMount) string {
	prefix := strings.TrimRight(strings.TrimSpace(mount.Prefix), "/")
	if prefix == "" {
		prefix = "/v1/endpoints/" + strings.TrimSpace(mount.ID)
	}
	return prefix
}

func (HTTPJSONAdapter) MatchPath(mount store.FabricAdapterMount, path string) bool {
	return strings.TrimRight(path, "/") == httpJSONPrefix(mount)
}

func (a HTTPJSONAdapter) MatchAndServe(svc *Service, mount store.FabricAdapterMount, p Principal, w http.ResponseWriter, r *http.Request) bool {
	if !a.MatchPath(mount, r.URL.Path) {
		return false
	}

	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if !p.AllowsAdapter("http-json") {
		WriteEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{
			Code:    "FORBIDDEN",
			Message: "adapter:http-json or pipeline:run scope required",
		})
		return true
	}

	pipeID := strings.TrimSpace(mount.Pipeline)
	compID := strings.TrimSpace(asString(mount.Config["component"]))
	opName := strings.TrimSpace(asString(mount.Config["operation"]))
	if pipeID == "" && (compID == "" || opName == "") {
		WriteEnvelopeError(w, http.StatusServiceUnavailable, traceID, &FabricError{
			Code:    "ADAPTER_MISCONFIGURED",
			Message: fmt.Sprintf("adapter mount %q requires pipeline or config.{component,operation}", mount.ID),
		})
		return true
	}

	var input any
	if r.Method == http.MethodPost {
		var err error
		input, err = DecodeOptionalJSONBody(r)
		if err != nil {
			WriteEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{Code: "INVALID_JSON", Message: err.Error()})
			return true
		}
	} else if r.Method == http.MethodGet {
		if len(r.URL.Query()) > 0 {
			qmap := map[string]any{}
			for k, vals := range r.URL.Query() {
				if k == "stream" {
					continue
				}
				if len(vals) == 1 {
					qmap[k] = vals[0]
				} else if len(vals) > 1 {
					qmap[k] = vals
				}
			}
			if len(qmap) > 0 {
				input = qmap
			}
		}
	} else {
		w.Header().Set("Allow", "GET, POST")
		WriteEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET or POST"})
		return true
	}

	wantSSE := strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/event-stream") ||
		r.URL.Query().Get("stream") == "1" ||
		strings.EqualFold(asString(mount.Config["mode"]), "poll-sse")

	pollMs := asInt(mount.Config["pollIntervalMs"], 0)
	if wantSSE && pollMs > 0 {
		servePolledSSE(svc, mount, pipeID, compID, opName, input, traceID, p, time.Duration(pollMs)*time.Millisecond, w, r)
		return true
	}
	if wantSSE && pipeID != "" {
		svc.servePipelineSSE(w, r, pipeID, input, traceID, p)
		return true
	}

	var (
		env Envelope
		err error
	)
	if pipeID != "" {
		env, err = svc.RunPipeline(r.Context(), pipeID, input, PipelineRunOptions{
			TraceID:   traceID,
			Principal: &p,
			TraceKind: "adapter:http-json",
		})
	} else {
		env, err = svc.Invoke(r.Context(), compID, opName, input, InvokeOptions{
			TraceID:   traceID,
			Principal: &p,
		})
	}
	if err != nil {
		WriteJSON(w, HTTPStatusForError(err), env)
		return true
	}
	if asBool(mount.Config["rawData"]) {
		WriteJSON(w, http.StatusOK, env.Data)
		return true
	}
	WriteJSON(w, http.StatusOK, env)
	return true
}

func servePolledSSE(
	svc *Service,
	mount store.FabricAdapterMount,
	pipeID, compID, opName string,
	input any,
	traceID string,
	p Principal,
	interval time.Duration,
	w http.ResponseWriter,
	r *http.Request,
) {
	if interval < 100*time.Millisecond {
		interval = 100 * time.Millisecond
	}
	dedupe := asBool(mount.Config["dedupe"])
	maxEvents := asInt(mount.Config["maxEvents"], 0)

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-SB-Trace-Id", traceID)
	w.WriteHeader(http.StatusOK)
	_ = rc.Flush()

	var lastBytes []byte
	emitted := 0
	sendTick := func() bool {
		var (
			env Envelope
			err error
		)
		if pipeID != "" {
			env, err = svc.RunPipeline(r.Context(), pipeID, input, PipelineRunOptions{
				TraceID:   traceID,
				Principal: &p,
				TraceKind: "adapter:http-json",
			})
		} else {
			env, err = svc.Invoke(r.Context(), compID, opName, input, InvokeOptions{
				TraceID:   traceID,
				Principal: &p,
			})
		}
		if err != nil {
			ev := StreamEvent{Event: StreamEventError, TraceID: traceID, Error: toFabricError(err, compID, opName, "")}
			b, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "event: error\ndata: %s\n\n", b)
			_ = rc.Flush()
			return true
		}
		dataBytes, _ := json.Marshal(env.Data)
		if dedupe && bytes.Equal(lastBytes, dataBytes) {
			return true
		}
		lastBytes = dataBytes
		ev := StreamEvent{Event: StreamEventDelta, TraceID: traceID, Data: env.Data}
		b, _ := json.Marshal(ev)
		if _, werr := fmt.Fprintf(w, "event: delta\ndata: %s\n\n", b); werr != nil {
			return false
		}
		_ = rc.Flush()
		emitted++
		if maxEvents > 0 && emitted >= maxEvents {
			doneEv := StreamEvent{Event: StreamEventDone, TraceID: traceID, Data: map[string]any{"events": emitted}}
			db, _ := json.Marshal(doneEv)
			_, _ = fmt.Fprintf(w, "event: done\ndata: %s\n\n", db)
			_ = rc.Flush()
			return false
		}
		return true
	}

	if !sendTick() {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !sendTick() {
				return
			}
		}
	}
}

// StreamProxyAdapter ("stream-proxy") bridges an authenticated upstream binary,
// media, MJPEG, HLS, or SSE stream (injecting host-managed auto-refreshing
// cookies/tokens via cred.Manager.WrapClient) into a clean local or private LAN
// stream endpoint, stripping upstream credential headers from the response.
type StreamProxyAdapter struct{}

func (StreamProxyAdapter) Protocol() string { return "stream-proxy" }
func (StreamProxyAdapter) Description() string {
	return "将需要登录态/Cookie 自动刷新的上游视频流、MJPEG/HLS 媒体流或设备流桥接为干净的本机/内网直连流"
}
func (StreamProxyAdapter) DefaultPrefix() string { return "/v1/streams" }

func (StreamProxyAdapter) RegisterComponents() []ComponentRegistration { return nil }
func (StreamProxyAdapter) RegisterPipelines() []string                 { return nil }

func streamProxyPrefix(mount store.FabricAdapterMount) string {
	prefix := strings.TrimRight(strings.TrimSpace(mount.Prefix), "/")
	if prefix == "" {
		prefix = "/v1/streams/" + strings.TrimSpace(mount.ID)
	}
	return prefix
}

func (StreamProxyAdapter) MatchPath(mount store.FabricAdapterMount, path string) bool {
	return strings.TrimRight(path, "/") == streamProxyPrefix(mount)
}

func (a StreamProxyAdapter) MatchAndServe(svc *Service, mount store.FabricAdapterMount, p Principal, w http.ResponseWriter, r *http.Request) bool {
	if !a.MatchPath(mount, r.URL.Path) {
		return false
	}

	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		WriteEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET or HEAD"})
		return true
	}
	if !p.AllowsAdapter("stream-proxy") {
		WriteEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{
			Code:    "FORBIDDEN",
			Message: "adapter:stream-proxy scope required",
		})
		return true
	}
	if svc.isOffline() {
		WriteEnvelopeError(w, http.StatusServiceUnavailable, traceID, &FabricError{
			Code:    "OFFLINE",
			Message: "offline mode is enabled",
		})
		return true
	}

	upstreamURL := strings.TrimSpace(asString(mount.Config["upstreamURL"]))
	// Optional dynamic stream URL resolution via a Pipeline or component.operation
	// (for example: fetching a signed short-lived camera stream URL using cookies).
	if upstreamURL == "" && strings.TrimSpace(mount.Pipeline) != "" {
		env, err := svc.RunPipeline(r.Context(), mount.Pipeline, nil, PipelineRunOptions{
			TraceID:   traceID,
			Principal: &p,
			TraceKind: "adapter:stream-proxy",
		})
		if err != nil {
			WriteEnvelopeError(w, HTTPStatusForError(err), traceID, toFabricError(err, "", "", ""))
			return true
		}
		urlField := firstNonEmpty(asString(mount.Config["urlField"]), "url")
		if m, ok := env.Data.(map[string]any); ok {
			upstreamURL = strings.TrimSpace(asString(m[urlField]))
		} else if s, ok := env.Data.(string); ok {
			upstreamURL = strings.TrimSpace(s)
		}
	}
	if upstreamURL == "" || (!strings.HasPrefix(upstreamURL, "http://") && !strings.HasPrefix(upstreamURL, "https://")) {
		WriteEnvelopeError(w, http.StatusServiceUnavailable, traceID, &FabricError{
			Code:    "ADAPTER_MISCONFIGURED",
			Message: fmt.Sprintf("stream-proxy mount %q has no valid http(s) upstreamURL", mount.ID),
		})
		return true
	}

	credID := strings.TrimSpace(asString(mount.Config["credentialId"]))
	var client *http.Client
	if credID != "" {
		var spec cred.Spec
		if mgr := svc.activeCredManager(); mgr != nil {
			if rec, ok := mgr.Get(credID); ok {
				spec = rec.Spec.Normalized()
			}
		}
		if spec.ID == "" {
			spec = cred.Spec{
				ID:     credID,
				Type:   cred.TypeCookie,
				Origin: originOfURL(upstreamURL),
			}.Normalized()
		}
		client = svc.clientForCreds("stream-proxy:"+mount.ID, []cred.Spec{spec}, 0)
	} else {
		client = svc.httpClient(0)
	}
	// Never impose a fixed client timeout on long-lived video/event streams;
	// client disconnect cancels r.Context().
	streamClient := *client
	streamClient.Timeout = 0

	upReq, err := http.NewRequestWithContext(cred.WithSourcePlugin(r.Context(), "stream-proxy:"+mount.ID), r.Method, upstreamURL, nil)
	if err != nil {
		WriteEnvelopeError(w, http.StatusBadRequest, traceID, toFabricError(err, "", "", ""))
		return true
	}
	if rng := r.Header.Get("Range"); rng != "" {
		upReq.Header.Set("Range", rng)
	}
	if acc := r.Header.Get("Accept"); acc != "" {
		upReq.Header.Set("Accept", acc)
	}
	if extraHdrs, ok := mount.Config["headers"].(map[string]any); ok {
		for k, v := range extraHdrs {
			if ks := strings.TrimSpace(k); ks != "" {
				upReq.Header.Set(ks, asString(v))
			}
		}
	}

	start := svc.now()
	resp, err := streamClient.Do(upReq)
	if err != nil {
		fe := &FabricError{
			Code:      "UPSTREAM_STREAM_ERROR",
			Message:   cred.RedactText(err.Error()),
			Retryable: true,
		}
		svc.traces.Record(TraceRecord{
			TraceID:   traceID,
			Kind:      "adapter:stream-proxy",
			Target:    mount.ID,
			Caller:    p.ID,
			StartedAt: start.Format(time.RFC3339),
			LatencyMs: time.Since(start).Milliseconds(),
			Status:    "error",
			ErrorCode: fe.Code,
			Error:     fe.Message,
		})
		WriteEnvelopeError(w, http.StatusBadGateway, traceID, fe)
		return true
	}
	defer resp.Body.Close()

	// Forward safe media/stream headers while strictly stripping Set-Cookie and auth headers.
	for _, hName := range []string{"Content-Type", "Content-Length", "Accept-Ranges", "Content-Range", "Cache-Control"} {
		if v := resp.Header.Get(hName); v != "" {
			w.Header().Set(hName, v)
		}
	}
	w.Header().Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	w.WriteHeader(resp.StatusCode)
	_ = rc.Flush()

	if r.Method != http.MethodHead {
		buf := make([]byte, 32*1024)
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil {
					break
				}
				_ = rc.Flush()
			}
			if rerr != nil {
				break
			}
		}
	}

	svc.traces.Record(TraceRecord{
		TraceID:   traceID,
		Kind:      "adapter:stream-proxy",
		Target:    mount.ID,
		Caller:    p.ID,
		StartedAt: start.Format(time.RFC3339),
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    "ok",
	})
	return true
}

// --- Exported helpers for external ProtocolAdapter packages ---

// WriteJSON encodes v as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, v any) { writeJSON(w, status, v) }

// WriteEnvelopeError writes a standard Fabric error envelope response.
func WriteEnvelopeError(w http.ResponseWriter, status int, traceID string, fe *FabricError) {
	writeEnvelopeError(w, status, traceID, fe)
}

// DecodeOptionalJSONBody reads and decodes an optional JSON request body.
func DecodeOptionalJSONBody(r *http.Request) (any, error) { return decodeOptionalJSONBody(r) }

// HTTPStatusForError maps a FabricError (or Go error) to an HTTP status code.
func HTTPStatusForError(err error) int { return httpStatusForFabricError(err) }

// ToFabricError wraps err into a sanitized FabricError.
func ToFabricError(err error, component, operation, step string) *FabricError {
	return toFabricError(err, component, operation, step)
}

// OriginOfURL extracts scheme://host[:port] from a URL string.
func OriginOfURL(raw string) string { return originOfURL(raw) }

// Now returns the service's current time (test-injectable).
func (s *Service) Now() time.Time { return s.now() }

// IsOffline reports whether offline mode is active.
func (s *Service) IsOffline() bool { return s.isOffline() }

// HTTPClient returns an HTTP client configured with timeout.
func (s *Service) HTTPClient(timeout time.Duration) *http.Client { return s.httpClient(timeout) }

// ClientForCreds returns an HTTP client wrapped with scoped cred.Manager auth.
func (s *Service) ClientForCreds(pluginID string, specs []credSpecAlias, timeout time.Duration) *http.Client {
	return s.clientForCreds(pluginID, specs, timeout)
}

// AdapterMount returns the first enabled mount matching protocol (if any).
func (s *Service) AdapterMount(protocol string) (store.FabricAdapterMount, bool) {
	for _, m := range s.Settings().Adapters {
		if m.Enabled && strings.EqualFold(strings.TrimSpace(m.Protocol), strings.TrimSpace(protocol)) {
			return m, true
		}
	}
	return store.FabricAdapterMount{}, false
}

// AdapterConfig returns the merged config map for the first enabled mount of protocol.
func (s *Service) AdapterConfig(protocol string) map[string]any {
	if m, ok := s.AdapterMount(protocol); ok && m.Config != nil {
		return m.Config
	}
	return map[string]any{}
}

// Helper conversions exported for adapter packages.
func AsString(v any) string                               { return asString(v) }
func AsBool(v any) bool                                   { return asBool(v) }
func AsFloat(v any) float64                               { return asFloat(v) }
func FirstNonEmpty(vals ...string) string                 { return firstNonEmpty(vals...) }
func DeepCloneJSON(v any) any                             { return deepCloneJSON(v) }
func BoolPtr(b bool) *bool                                { return boolPtr(b) }
func FirstFloat(m map[string]any, keys ...string) float64 { return firstFloat(m, keys...) }
func FirstFloatOK(m map[string]any, keys ...string) (float64, bool) {
	return firstFloatOK(m, keys...)
}
func MaxFloat(a, b float64) float64 { return maxFloat(a, b) }
