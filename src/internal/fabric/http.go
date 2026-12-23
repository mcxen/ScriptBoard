package fabric

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"scriptboard/src/internal/store"
)

const maxFabricRequestBody = 8 << 20

// HTTPHandler serves SB Data Fabric's domain-agnostic data plane routes and
// dispatches additional routes to enabled pluggable ProtocolAdapter mounts:
//
//	GET  /v1/data
//	GET  /v1/data/{component}/{operation}
//	POST /v1/data/{component}/{operation}
//	GET  /v1/pipelines
//	POST /v1/pipelines/{name}:run
//	GET  /v1/pipelines/{name}:stream
//	POST /v1/pipelines/{name}:stream
//	GET  /v1/pipelines/{name}/schema
//	GET  /v1/traces
//	*    <adapter mount prefix>/*   (dispatched to registered ProtocolAdapter)
func (s *Service) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		cfg := s.Settings()

		// Check whether this path matches an explicitly configured protocol
		// bridge/adapter mount (which may specify its own private-LAN network
		// scope and optional auth="none" for trusted local/LAN devices).
		matchedMount, matchedAdapter, isAdapterRoute := s.matchAdapterMount(cfg, r.URL.Path)

		allowLAN := cfg.LAN
		if isAdapterRoute && strings.EqualFold(strings.TrimSpace(matchedMount.Network), "lan") {
			allowLAN = true
		}
		if !CheckClientIP(r, allowLAN) {
			writeEnvelopeError(w, http.StatusForbidden, NewTraceID(), &FabricError{
				Code:    "NETWORK_FORBIDDEN",
				Message: "local loopback required (enable LAN sharing explicitly in settings or mount config)",
			})
			return
		}

		principal, ok := Authenticate(r, cfg)
		if !ok {
			if isAdapterRoute && strings.EqualFold(strings.TrimSpace(matchedMount.Auth), "none") {
				principal = anonymousMountPrincipal(matchedMount)
				ok = true
			}
		}
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="scriptboard-fabric"`)
			writeEnvelopeError(w, http.StatusUnauthorized, NewTraceID(), &FabricError{
				Code:    "UNAUTHORIZED",
				Message: "invalid or missing Data Fabric API key",
			})
			return
		}

		release, slotErr := s.acquireSlot(r.Context())
		if slotErr != nil {
			writeEnvelopeError(w, http.StatusTooManyRequests, NewTraceID(), toFabricError(slotErr, "", "", ""))
			return
		}
		defer release()

		path := r.URL.Path
		switch {
		case path == "/v1/data" || path == "/v1/data/":
			s.handleCatalog(w, r, principal)
		case strings.HasPrefix(path, "/v1/data/"):
			s.handleDataOperation(w, r, principal)
		case path == "/v1/pipelines" || path == "/v1/pipelines/":
			s.handlePipelineList(w, r, principal)
		case strings.HasPrefix(path, "/v1/pipelines/"):
			s.handlePipelineRoute(w, r, principal)
		case path == "/v1/traces":
			s.handleTraces(w, r, principal)
		default:
			if isAdapterRoute && matchedAdapter != nil && matchedAdapter.MatchAndServe(s, matchedMount, principal, w, r) {
				return
			}
			writeEnvelopeError(w, http.StatusNotFound, NewTraceID(), &FabricError{
				Code:    "NOT_FOUND",
				Message: "unknown SB Data Fabric route",
			})
		}
	})
}

func (s *Service) matchAdapterMount(cfg store.FabricSettings, path string) (store.FabricAdapterMount, ProtocolAdapter, bool) {
	if len(cfg.Adapters) == 0 {
		return store.FabricAdapterMount{}, nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range cfg.Adapters {
		if !m.Enabled {
			continue
		}
		proto := strings.ToLower(strings.TrimSpace(m.Protocol))
		ad := s.adapters[proto]
		if ad != nil && ad.MatchPath(m, path) {
			return m, ad, true
		}
	}
	return store.FabricAdapterMount{}, nil, false
}

// anonymousMountPrincipal constructs a strictly read-only, single-mount
// principal for trusted local/LAN bridge mounts configured with auth="none".
// It can only invoke the specific adapter/pipeline/component bound to that mount
// and can never perform writes or access unrelated components.
func anonymousMountPrincipal(m store.FabricAdapterMount) Principal {
	proto := strings.ToLower(strings.TrimSpace(m.Protocol))
	scopes := []string{ScopeAdapterPrefix + proto, ScopeDataRead}
	var allowOps []string
	if pipe := strings.TrimSpace(m.Pipeline); pipe != "" {
		scopes = append(scopes, ScopePipelineRun)
		allowOps = append(allowOps, pipe, "pipeline:"+pipe, "*")
	}
	if comp := strings.TrimSpace(asString(m.Config["component"])); comp != "" {
		if op := strings.TrimSpace(asString(m.Config["operation"])); op != "" {
			allowOps = append(allowOps, comp+"."+op)
		}
	}
	if len(allowOps) == 0 {
		allowOps = []string{"*"}
	}
	return Principal{
		ID:         "bridge:" + m.ID,
		Name:       "Unauthenticated Bridge (" + m.ID + ")",
		Scopes:     scopes,
		AllowOps:   allowOps,
		AllowWrite: false,
	}
}

func (s *Service) handleCatalog(w http.ResponseWriter, r *http.Request, p Principal) {
	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET /v1/data"})
		return
	}
	if !p.AllowsScope(ScopeDataRead) {
		writeEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{Code: "FORBIDDEN", Message: "data:read scope required"})
		return
	}
	cat := s.Catalog(&p)
	writeJSON(w, http.StatusOK, Envelope{
		Data: cat,
		Meta: EnvelopeMeta{
			Schema:    "sb.fabric.catalog.v1",
			FetchedAt: s.now().Format(time.RFC3339),
			TraceID:   traceID,
		},
		Error: nil,
	})
}

func (s *Service) handleDataOperation(w http.ResponseWriter, r *http.Request, p Principal) {
	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET or POST"})
		return
	}
	if !p.AllowsScope(ScopeDataRead) {
		writeEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{Code: "FORBIDDEN", Message: "data:read scope required"})
		return
	}

	tail := strings.TrimPrefix(r.URL.Path, "/v1/data/")
	tail = strings.Trim(tail, "/")
	parts := strings.Split(tail, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		writeEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{
			Code:    "INVALID_PATH",
			Message: "expected /v1/data/{component}/{operation}",
		})
		return
	}
	compID, opName := parts[0], parts[1]

	var input any
	if r.Method == http.MethodPost {
		var err error
		input, err = decodeOptionalJSONBody(r)
		if err != nil {
			writeEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{Code: "INVALID_JSON", Message: err.Error()})
			return
		}
	} else if len(r.URL.Query()) > 0 {
		qmap := map[string]any{}
		for k, vals := range r.URL.Query() {
			if k == "refresh" || k == "bypassCache" {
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

	bypass := r.URL.Query().Get("refresh") == "1" || strings.EqualFold(r.URL.Query().Get("refresh"), "true") ||
		r.URL.Query().Get("bypassCache") == "1"

	env, err := s.Invoke(r.Context(), compID, opName, input, InvokeOptions{
		TraceID:     traceID,
		Principal:   &p,
		BypassCache: bypass,
	})
	status := httpStatusForFabricError(err)
	writeJSON(w, status, env)
}

func (s *Service) handlePipelineList(w http.ResponseWriter, r *http.Request, p Principal) {
	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET /v1/pipelines"})
		return
	}
	if !p.AllowsScope(ScopeDataRead) && !p.AllowsScope(ScopePipelineRun) {
		writeEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{Code: "FORBIDDEN", Message: "data:read or pipeline:run scope required"})
		return
	}
	all := s.ListPipelines()
	visible := make([]PipelineSpec, 0, len(all))
	for _, pipe := range all {
		if p.AllowsPipeline(pipe.ID) {
			visible = append(visible, pipe)
		}
	}
	writeJSON(w, http.StatusOK, Envelope{
		Data: visible,
		Meta: EnvelopeMeta{
			Schema:    "sb.fabric.pipelines.v1",
			FetchedAt: s.now().Format(time.RFC3339),
			TraceID:   traceID,
		},
	})
}

func (s *Service) handlePipelineRoute(w http.ResponseWriter, r *http.Request, p Principal) {
	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	tail := strings.TrimPrefix(r.URL.Path, "/v1/pipelines/")
	tail = strings.Trim(tail, "/")

	switch {
	case strings.HasSuffix(tail, ":run"):
		name := strings.TrimSuffix(tail, ":run")
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use POST /v1/pipelines/{name}:run"})
			return
		}
		input, err := decodeOptionalJSONBody(r)
		if err != nil {
			writeEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{Code: "INVALID_JSON", Message: err.Error()})
			return
		}
		env, runErr := s.RunPipeline(r.Context(), name, input, PipelineRunOptions{
			TraceID:   traceID,
			Principal: &p,
		})
		writeJSON(w, httpStatusForFabricError(runErr), env)

	case strings.HasSuffix(tail, ":stream"):
		name := strings.TrimSuffix(tail, ":stream")
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET or POST /v1/pipelines/{name}:stream"})
			return
		}
		var input any
		if r.Method == http.MethodPost {
			var err error
			input, err = decodeOptionalJSONBody(r)
			if err != nil {
				writeEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{Code: "INVALID_JSON", Message: err.Error()})
				return
			}
		} else if raw := strings.TrimSpace(r.URL.Query().Get("input")); raw != "" {
			if err := json.Unmarshal([]byte(raw), &input); err != nil {
				writeEnvelopeError(w, http.StatusBadRequest, traceID, &FabricError{Code: "INVALID_JSON", Message: "query param input must be valid JSON"})
				return
			}
		} else if len(r.URL.Query()) > 0 {
			qmap := map[string]any{}
			for k, vals := range r.URL.Query() {
				if len(vals) > 0 {
					qmap[k] = vals[0]
				}
			}
			input = qmap
		}
		s.servePipelineSSE(w, r, name, input, traceID, p)

	case strings.HasSuffix(tail, "/schema"):
		name := strings.TrimSuffix(tail, "/schema")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET /v1/pipelines/{name}/schema"})
			return
		}
		if !p.AllowsScope(ScopeDataRead) && !p.AllowsScope(ScopePipelineRun) {
			writeEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{Code: "FORBIDDEN", Message: "data:read scope required"})
			return
		}
		schema, err := s.PipelineSchemaInfo(name)
		if err != nil {
			writeEnvelopeError(w, httpStatusForFabricError(err), traceID, toFabricError(err, "", "", ""))
			return
		}
		writeJSON(w, http.StatusOK, Envelope{
			Data: schema,
			Meta: EnvelopeMeta{
				Pipeline:  name,
				Schema:    "sb.fabric.pipeline.schema.v1",
				FetchedAt: s.now().Format(time.RFC3339),
				TraceID:   traceID,
			},
		})

	default:
		writeEnvelopeError(w, http.StatusNotFound, traceID, &FabricError{
			Code:    "INVALID_PIPELINE_ROUTE",
			Message: "expected :run, :stream, or /schema",
		})
	}
}

func (s *Service) servePipelineSSE(w http.ResponseWriter, r *http.Request, name string, input any, traceID string, p Principal) {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-SB-Trace-Id", traceID)
	w.WriteHeader(http.StatusOK)
	_ = rc.Flush()

	ch := s.RunPipelineStream(r.Context(), name, input, PipelineRunOptions{
		TraceID:   traceID,
		Principal: &p,
	})
	for ev := range ch {
		payload, err := json.Marshal(ev)
		if err != nil {
			continue
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Event, payload)
		_ = rc.Flush()
	}
}

func (s *Service) handleTraces(w http.ResponseWriter, r *http.Request, p Principal) {
	traceID := NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeEnvelopeError(w, http.StatusMethodNotAllowed, traceID, &FabricError{Code: "METHOD_NOT_ALLOWED", Message: "use GET /v1/traces"})
		return
	}
	if !p.AllowsScope(ScopeDataRead) {
		writeEnvelopeError(w, http.StatusForbidden, traceID, &FabricError{Code: "FORBIDDEN", Message: "data:read scope required"})
		return
	}
	writeJSON(w, http.StatusOK, Envelope{
		Data: s.traces.List(50),
		Meta: EnvelopeMeta{
			Schema:    "sb.fabric.traces.v1",
			FetchedAt: s.now().Format(time.RFC3339),
			TraceID:   traceID,
		},
	})
}

func decodeOptionalJSONBody(r *http.Request) (any, error) {
	if r.Body == nil {
		return nil, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxFabricRequestBody))
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, nil
	}
	var out any
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return nil, fmt.Errorf("invalid JSON body: %w", err)
	}
	return out, nil
}

func httpStatusForFabricError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	fe := toFabricError(err, "", "", "")
	switch fe.Code {
	case "UNAUTHORIZED":
		return http.StatusUnauthorized
	case "FORBIDDEN", "WRITE_NOT_ALLOWED", "NETWORK_FORBIDDEN":
		return http.StatusForbidden
	case "COMPONENT_NOT_FOUND", "OPERATION_NOT_FOUND", "PIPELINE_NOT_FOUND", "NOT_FOUND":
		return http.StatusNotFound
	case "INVALID_INPUT", "INVALID_JSON", "INVALID_PATH", "VERSION_MISMATCH", "INVALID_STEP_REF", "INVALID_URL", "INVALID_FILENAME":
		return http.StatusBadRequest
	case "TOO_MANY_REQUESTS":
		return http.StatusTooManyRequests
	case "TIMEOUT":
		return http.StatusGatewayTimeout
	case "CANCELED":
		return 499
	case "OFFLINE", "UPSTREAM_UNCONFIGURED", "ADAPTER_MISCONFIGURED":
		return http.StatusServiceUnavailable
	default:
		return http.StatusBadGateway
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeEnvelopeError(w http.ResponseWriter, status int, traceID string, fe *FabricError) {
	w.Header().Set("X-SB-Trace-Id", traceID)
	writeJSON(w, status, Envelope{
		Data:  nil,
		Meta:  EnvelopeMeta{TraceID: traceID},
		Error: fe,
	})
}
