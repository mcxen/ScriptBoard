// Package openai implements an optional, pluggable SB Data Fabric
// ProtocolAdapter exposing OpenAI-compatible /v1/models and
// /v1/chat/completions endpoints backed by a declarative SB Data Fabric
// pipeline (default: ai-model-gateway).
//
// Core fabric remains completely domain-agnostic: all OpenAI-specific routing
// rules, upstream URLs, and model catalogs live inside the adapter mount's
// Config or pipeline step params.
package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

const ProtocolName = "openai"

// DefaultPipelineYAML is the default pipeline template contributed when the
// OpenAI protocol adapter is registered. Users can override it by saving a
// custom ai-model-gateway.yaml in <dataDir>/pipelines/.
const DefaultPipelineYAML = `id: ai-model-gateway
version: 1
description: OpenAI 协议适配器默认 Pipeline：请求标准化 -> 额度查询 -> 智能模型路由 -> 隐私脱敏 -> 上游调用
inputSchema: openai.chat.raw.v1
outputSchema: openai.chat.response.v1

steps:
  - id: request
    use: input.openai-chat

  - id: quota
    use: token-hub-usage.quota
    cache: 30s
    optional: true

  - id: choose
    use: model-router.choose
    input:
      request: ${request}
      quota: ${quota}

  - id: redact
    use: privacy.filter
    input: ${request}
    fields: [cookie, authorization]

  - id: upstream
    use: openai-adapter.invoke
    input: ${redact}
    model: ${choose.model}
    baseURL: ${choose.baseURL}
    credentialId: ${choose.credentialId}
    fallbackModels: ${choose.fallbackModels}

output: ${upstream}
`

// ModelRoute describes one upstream model backend configured inside an OpenAI
// adapter mount's Config["models"] or model-router step params.
type ModelRoute struct {
	ID             string  `json:"id"`
	UpstreamModel  string  `json:"upstreamModel,omitempty"`
	Provider       string  `json:"provider,omitempty"`
	BaseURL        string  `json:"baseURL,omitempty"`
	APIKey         string  `json:"apiKey,omitempty"`
	CredentialID   string  `json:"credentialId,omitempty"`
	SupportsVision bool    `json:"supportsVision,omitempty"`
	Priority       int     `json:"priority,omitempty"`
	Economy        bool    `json:"economy,omitempty"`
	Fallback       bool    `json:"fallback,omitempty"`
	MinRemaining   float64 `json:"minRemaining,omitempty"`
}

// Config is decoded from FabricAdapterMount.Config for protocol="openai".
type Config struct {
	UpstreamBaseURL      string       `json:"upstreamBaseURL,omitempty"`
	UpstreamAPIKey       string       `json:"upstreamAPIKey,omitempty"`
	UpstreamCredentialID string       `json:"upstreamCredentialId,omitempty"`
	DefaultModel         string       `json:"defaultModel,omitempty"`
	VisionModel          string       `json:"visionModel,omitempty"`
	EconomyModel         string       `json:"economyModel,omitempty"`
	FallbackModel        string       `json:"fallbackModel,omitempty"`
	LowQuotaThreshold    float64      `json:"lowQuotaThreshold,omitempty"`
	Models               []ModelRoute `json:"models,omitempty"`
}

// Adapter implements fabric.ProtocolAdapter for OpenAI-compatible clients.
type Adapter struct{}

// New returns a new pluggable OpenAI protocol adapter.
func New() Adapter { return Adapter{} }

func (Adapter) Protocol() string      { return ProtocolName }
func (Adapter) Description() string   { return "可选协议适配器：将 Pipeline 暴露为 OpenAI 兼容 /v1/models 与 /v1/chat/completions" }
func (Adapter) DefaultPrefix() string { return "/v1" }

func (Adapter) RegisterPipelines() []string {
	return []string{DefaultPipelineYAML}
}

func (Adapter) RegisterComponents() []fabric.ComponentRegistration {
	return []fabric.ComponentRegistration{
		{
			Source: "adapter:openai",
			Decl: fabric.DataDecl{
				ID:          "input",
				Version:     "1.0.0",
				Description: "OpenAI Chat 请求规范化输入组件",
				Operations: map[string]fabric.OperationSpec{
					"openai-chat": {
						Kind:         fabric.KindAdapter,
						Description:  "标准化 OpenAI Chat Completions 请求并提取视觉/流式特征",
						InputSchema:  "openai.chat.raw.v1",
						OutputSchema: "openai.chat.request.v1",
						ReadOnly:     fabric.BoolPtr(true),
					},
				},
			},
			Handlers: map[string]fabric.NativeOpFunc{
				"openai-chat": opInputOpenAIChat,
			},
		},
		{
			Source: "adapter:openai",
			Decl: fabric.DataDecl{
				ID:          "model-router",
				Version:     "1.0.0",
				Description: "基于额度、能力、延迟与错误率的智能模型路由组件",
				Operations: map[string]fabric.OperationSpec{
					"choose": {
						Kind:         fabric.KindRouter,
						Description:  "根据剩余额度、图片能力、延迟和错误率选择目标模型及备用链",
						InputSchema:  "model.route.input.v1",
						OutputSchema: "model.route.decision.v1",
					},
				},
			},
			Handlers: map[string]fabric.NativeOpFunc{
				"choose": opModelRouterChoose,
			},
		},
		{
			Source: "adapter:openai",
			Decl: fabric.DataDecl{
				ID:          "openai-adapter",
				Version:     "1.0.0",
				Description: "OpenAI 兼容上游推理调用适配器（支持 JSON / SSE 流式与故障降级）",
				Operations: map[string]fabric.OperationSpec{
					"invoke": {
						Kind:           fabric.KindAdapter,
						Description:    "调用上游 OpenAI 兼容接口并输出统一 JSON 或 delta/done/error 流",
						InputSchema:    "openai.chat.request.v1",
						OutputSchema:   "openai.chat.response.v1",
						Streaming:      true,
						TimeoutSeconds: 300,
						ReadOnly:       fabric.BoolPtr(true),
					},
				},
			},
			Handlers: map[string]fabric.NativeOpFunc{
				"invoke": opOpenAIAdapterInvoke,
			},
		},
	}
}

func (Adapter) MatchPath(mount store.FabricAdapterMount, path string) bool {
	prefix := strings.TrimRight(strings.TrimSpace(mount.Prefix), "/")
	if prefix == "" {
		prefix = "/v1"
	}
	reqPath := strings.TrimRight(path, "/")
	return reqPath == prefix+"/models" || reqPath == prefix+"/chat/completions"
}

func (a Adapter) MatchAndServe(svc *fabric.Service, mount store.FabricAdapterMount, p fabric.Principal, w http.ResponseWriter, r *http.Request) bool {
	if !a.MatchPath(mount, r.URL.Path) {
		return false
	}
	prefix := strings.TrimRight(strings.TrimSpace(mount.Prefix), "/")
	if prefix == "" {
		prefix = "/v1"
	}
	reqPath := strings.TrimRight(r.URL.Path, "/")
	switch reqPath {
	case prefix + "/models":
		handleModels(svc, mount, p, w, r)
		return true
	case prefix + "/chat/completions":
		handleChatCompletions(svc, mount, p, w, r)
		return true
	default:
		return false
	}
}

func decodeConfig(raw map[string]any) Config {
	if len(raw) == 0 {
		return Config{}
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return Config{}
	}
	var cfg Config
	_ = json.Unmarshal(b, &cfg)
	return cfg
}

func handleModels(svc *fabric.Service, mount store.FabricAdapterMount, p fabric.Principal, w http.ResponseWriter, r *http.Request) {
	traceID := fabric.NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeOpenAIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET /models")
		return
	}
	if !p.AllowsAdapter(ProtocolName) && !p.AllowsScope(fabric.ScopeDataRead) {
		writeOpenAIError(w, http.StatusForbidden, "insufficient_scope", "adapter:openai or data:read scope required")
		return
	}

	cfg := decodeConfig(mount.Config)
	routes := buildModelRoutes(cfg, nil)
	health := svc.Health().Snapshot()
	created := svc.Now().Unix()

	items := make([]map[string]any, 0, len(routes)+1)
	items = append(items, map[string]any{
		"id":       "auto",
		"object":   "model",
		"created":  created,
		"owned_by": "scriptboard-data-fabric",
		"metadata": map[string]any{
			"pipeline": fabric.FirstNonEmpty(mount.Pipeline, "ai-model-gateway"),
		},
	})
	seen := map[string]bool{"auto": true}
	for _, rt := range routes {
		id := fabric.FirstNonEmpty(rt.ID, rt.UpstreamModel)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		entry := map[string]any{
			"id":       id,
			"object":   "model",
			"created":  created,
			"owned_by": fabric.FirstNonEmpty(rt.Provider, "scriptboard"),
			"metadata": map[string]any{
				"supportsVision": rt.SupportsVision,
				"economy":        rt.Economy,
				"fallback":       rt.Fallback,
			},
		}
		if h, ok := health[routeModelName(rt)]; ok {
			entry["health"] = h
		}
		items = append(items, entry)
	}
	fabric.WriteJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   items,
	})
}

func handleChatCompletions(svc *fabric.Service, mount store.FabricAdapterMount, p fabric.Principal, w http.ResponseWriter, r *http.Request) {
	traceID := fabric.NewTraceID()
	w.Header().Set("X-SB-Trace-Id", traceID)
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeOpenAIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST /chat/completions")
		return
	}
	if !p.AllowsAdapter(ProtocolName) {
		writeOpenAIError(w, http.StatusForbidden, "insufficient_scope", "adapter:openai scope required")
		return
	}

	rawInput, err := fabric.DecodeOptionalJSONBody(r)
	if err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	reqMap, ok := rawInput.(map[string]any)
	if !ok {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", "request body must be a JSON object")
		return
	}
	if ck := r.Header.Get("Cookie"); ck != "" {
		reqMap["cookie"] = ck
	}
	if auth := r.Header.Get("Authorization"); auth != "" {
		reqMap["authorization"] = auth
	}

	pipelineName := fabric.FirstNonEmpty(mount.Pipeline, "ai-model-gateway")
	wantStream := fabric.AsBool(reqMap["stream"])

	if !wantStream {
		env, runErr := svc.RunPipeline(r.Context(), pipelineName, reqMap, fabric.PipelineRunOptions{
			TraceID:   traceID,
			Principal: &p,
			TraceKind: "adapter:openai",
		})
		if runErr != nil {
			fe := fabric.ToFabricError(runErr, "", "", "")
			writeOpenAIError(w, fabric.HTTPStatusForError(runErr), fe.Code, fe.Message)
			return
		}
		if outMap, ok := env.Data.(map[string]any); ok {
			if rm := fabric.AsString(outMap["_sbRoutedModel"]); rm != "" {
				w.Header().Set("X-SB-Routed-Model", rm)
			}
			if rr := fabric.AsString(outMap["_sbRouteReason"]); rr != "" {
				w.Header().Set("X-SB-Route-Reason", rr)
			}
			cleaned := map[string]any{}
			for k, v := range outMap {
				if strings.HasPrefix(k, "_sb") {
					continue
				}
				cleaned[k] = v
			}
			fabric.WriteJSON(w, http.StatusOK, cleaned)
			return
		}
		fabric.WriteJSON(w, http.StatusOK, env.Data)
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_ = rc.Flush()

	ch := svc.RunPipelineStream(r.Context(), pipelineName, reqMap, fabric.PipelineRunOptions{
		TraceID:   traceID,
		Principal: &p,
		TraceKind: "adapter:openai",
	})
	for ev := range ch {
		switch ev.Event {
		case fabric.StreamEventDelta:
			var chunkPayload any
			if dm, ok := ev.Data.(map[string]any); ok {
				if rawChunk, has := dm["chunk"]; has && rawChunk != nil {
					chunkPayload = rawChunk
				} else {
					chunkPayload = map[string]any{
						"id":      "chatcmpl-" + traceID,
						"object":  "chat.completion.chunk",
						"created": svc.Now().Unix(),
						"model":   fabric.AsString(dm["model"]),
						"choices": []map[string]any{{
							"index": 0,
							"delta": map[string]any{"content": fabric.AsString(dm["content"])},
						}},
					}
				}
			} else {
				chunkPayload = ev.Data
			}
			b, err := json.Marshal(chunkPayload)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			_ = rc.Flush()

		case fabric.StreamEventError:
			errObj := map[string]any{
				"error": map[string]any{
					"message": cred.RedactText(ev.Error.Message),
					"type":    ev.Error.Code,
					"code":    ev.Error.Code,
				},
			}
			b, _ := json.Marshal(errObj)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			_ = rc.Flush()

		case fabric.StreamEventDone:
			_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
			_ = rc.Flush()
		}
	}
}

func writeOpenAIError(w http.ResponseWriter, status int, code, msg string) {
	fabric.WriteJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": cred.RedactText(msg),
			"type":    code,
			"code":    code,
		},
	})
}

// --- Adapter-contributed operations ---

func opInputOpenAIChat(_ context.Context, call *fabric.OpCall) (any, error) {
	m, ok := call.Input.(map[string]any)
	if !ok {
		return nil, &fabric.FabricError{Code: "INVALID_INPUT", Message: "OpenAI chat input must be a JSON object", Component: "input", Operation: "openai-chat"}
	}
	cloned, _ := fabric.DeepCloneJSON(m).(map[string]any)
	if cloned == nil {
		cloned = map[string]any{}
	}
	msgs, _ := cloned["messages"].([]any)
	cloned["stream"] = fabric.AsBool(cloned["stream"])
	cloned["model"] = strings.TrimSpace(fabric.AsString(cloned["model"]))
	cloned["hasImages"] = detectVisionMessages(msgs)
	cloned["messageCount"] = len(msgs)
	return cloned, nil
}

func detectVisionMessages(msgs []any) bool {
	for _, msg := range msgs {
		mm, ok := msg.(map[string]any)
		if !ok {
			continue
		}
		parts, ok := mm["content"].([]any)
		if !ok {
			continue
		}
		for _, part := range parts {
			pm, ok := part.(map[string]any)
			if !ok {
				continue
			}
			t := strings.ToLower(strings.TrimSpace(fabric.AsString(pm["type"])))
			if t == "image_url" || t == "image" || t == "input_image" {
				return true
			}
			if _, hasURL := pm["image_url"]; hasURL {
				return true
			}
		}
	}
	return false
}

func opModelRouterChoose(_ context.Context, call *fabric.OpCall) (any, error) {
	inMap, _ := call.Input.(map[string]any)
	reqMap, _ := inMap["request"].(map[string]any)
	quotaMap, _ := inMap["quota"].(map[string]any)
	if reqMap == nil && inMap != nil {
		reqMap = inMap
	}

	cfg := decodeConfig(call.Service.AdapterConfig(ProtocolName))
	routes := buildModelRoutes(cfg, call.Params)
	health := call.Service.Health().Snapshot()

	requestedModel := strings.TrimSpace(fabric.AsString(reqMap["model"]))
	hasImages := fabric.AsBool(reqMap["hasImages"])
	if !hasImages {
		if msgs, ok := reqMap["messages"].([]any); ok {
			hasImages = detectVisionMessages(msgs)
		}
	}

	remaining, remainingRatio, hasQuota := extractQuotaMetrics(quotaMap)
	lowThreshold := cfg.LowQuotaThreshold
	if lowThreshold <= 0 {
		lowThreshold = 100
	}
	if v := fabric.AsFloat(call.Params["lowQuotaThreshold"]); v > 0 {
		lowThreshold = v
	}
	quotaSufficient := true
	if hasQuota {
		if remaining <= lowThreshold || (remainingRatio > 0 && remainingRatio < 0.15) {
			quotaSufficient = false
		}
	}

	var chosen ModelRoute
	var reason string
	found := false

	if requestedModel != "" && requestedModel != "auto" && requestedModel != "default" {
		for _, r := range routes {
			if strings.EqualFold(r.ID, requestedModel) || strings.EqualFold(r.UpstreamModel, requestedModel) {
				if isRouteHealthy(health[routeModelName(r)]) && (!hasImages || r.SupportsVision || len(routes) == 1) {
					if !hasQuota || r.MinRemaining <= 0 || remaining >= r.MinRemaining {
						chosen = r
						reason = "requested_model"
						found = true
						break
					}
				}
			}
		}
	}

	if !found {
		candidates := make([]ModelRoute, len(routes))
		copy(candidates, routes)
		sort.SliceStable(candidates, func(i, j int) bool {
			return scoreRoute(candidates[i], hasImages, quotaSufficient, health) <
				scoreRoute(candidates[j], hasImages, quotaSufficient, health)
		})
		if len(candidates) > 0 {
			chosen = candidates[0]
			switch {
			case !quotaSufficient && chosen.Economy:
				reason = "low_quota_economy"
			case !quotaSufficient:
				reason = "low_quota_fallback"
			case hasImages && chosen.SupportsVision:
				reason = "quota_sufficient_vision"
			default:
				reason = "quota_sufficient_primary"
			}
			found = true
		}
	}

	if !found {
		fallbackName := requestedModel
		if fallbackName == "" || fallbackName == "auto" {
			fallbackName = "gpt-4o-mini"
		}
		chosen = ModelRoute{
			ID:             fallbackName,
			UpstreamModel:  fallbackName,
			Provider:       "openai",
			BaseURL:        cfg.UpstreamBaseURL,
			APIKey:         cfg.UpstreamAPIKey,
			CredentialID:   cfg.UpstreamCredentialID,
			SupportsVision: hasImages,
		}
		reason = "default_passthrough"
	}

	fallbacks := make([]map[string]any, 0, len(routes))
	chosenName := routeModelName(chosen)
	appendFallback := func(r ModelRoute) {
		name := routeModelName(r)
		if name == "" || strings.EqualFold(name, chosenName) {
			return
		}
		for _, existing := range fallbacks {
			if strings.EqualFold(fabric.AsString(existing["model"]), name) {
				return
			}
		}
		fallbacks = append(fallbacks, map[string]any{
			"id":           r.ID,
			"model":        name,
			"provider":     r.Provider,
			"baseURL":      fabric.FirstNonEmpty(r.BaseURL, cfg.UpstreamBaseURL),
			"credentialId": fabric.FirstNonEmpty(r.CredentialID, cfg.UpstreamCredentialID),
		})
	}
	for _, r := range routes {
		if r.Fallback {
			appendFallback(r)
		}
	}
	for _, r := range routes {
		if !r.Fallback {
			appendFallback(r)
		}
	}

	return map[string]any{
		"model":          chosenName,
		"routeId":        chosen.ID,
		"provider":       fabric.FirstNonEmpty(chosen.Provider, "openai"),
		"baseURL":        fabric.FirstNonEmpty(chosen.BaseURL, cfg.UpstreamBaseURL),
		"credentialId":   fabric.FirstNonEmpty(chosen.CredentialID, cfg.UpstreamCredentialID),
		"supportsVision": chosen.SupportsVision,
		"fallbackModels": fallbacks,
		"reason":         reason,
		"quota": map[string]any{
			"sufficient":     quotaSufficient,
			"remaining":      remaining,
			"remainingRatio": remainingRatio,
		},
	}, nil
}

func opOpenAIAdapterInvoke(ctx context.Context, call *fabric.OpCall) (any, error) {
	if call.Service.IsOffline() {
		return nil, &fabric.FabricError{Code: "OFFLINE", Message: "offline mode is enabled", Component: "openai-adapter", Operation: "invoke"}
	}
	reqMap, ok := call.Input.(map[string]any)
	if !ok {
		return nil, &fabric.FabricError{Code: "INVALID_INPUT", Message: "openai-adapter input must be a JSON object", Component: "openai-adapter", Operation: "invoke"}
	}
	cfg := decodeConfig(call.Service.AdapterConfig(ProtocolName))

	type targetBackend struct {
		Model        string
		BaseURL      string
		APIKey       string
		CredentialID string
	}

	primaryModel := fabric.FirstNonEmpty(fabric.AsString(call.Params["model"]), fabric.AsString(reqMap["model"]), cfg.DefaultModel)
	primaryBase := fabric.FirstNonEmpty(fabric.AsString(call.Params["baseURL"]), cfg.UpstreamBaseURL)
	primaryCred := fabric.FirstNonEmpty(fabric.AsString(call.Params["credentialId"]), cfg.UpstreamCredentialID)
	primaryKey := fabric.FirstNonEmpty(fabric.AsString(call.Params["apiKey"]), cfg.UpstreamAPIKey)

	lookupRoute := func(model string) (ModelRoute, bool) {
		for _, r := range cfg.Models {
			if strings.EqualFold(r.ID, model) || strings.EqualFold(r.UpstreamModel, model) {
				return r, true
			}
		}
		return ModelRoute{}, false
	}
	if r, ok := lookupRoute(primaryModel); ok {
		primaryModel = routeModelName(r)
		primaryBase = fabric.FirstNonEmpty(primaryBase, r.BaseURL)
		primaryCred = fabric.FirstNonEmpty(primaryCred, r.CredentialID)
		primaryKey = fabric.FirstNonEmpty(primaryKey, r.APIKey)
	}

	targets := []targetBackend{{
		Model:        primaryModel,
		BaseURL:      primaryBase,
		APIKey:       primaryKey,
		CredentialID: primaryCred,
	}}
	if fbs, ok := call.Params["fallbackModels"].([]any); ok {
		for _, item := range fbs {
			fm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			mName := fabric.AsString(fm["model"])
			if mName == "" || strings.EqualFold(mName, primaryModel) {
				continue
			}
			tb := targetBackend{
				Model:        mName,
				BaseURL:      fabric.FirstNonEmpty(fabric.AsString(fm["baseURL"]), cfg.UpstreamBaseURL),
				CredentialID: fabric.FirstNonEmpty(fabric.AsString(fm["credentialId"]), cfg.UpstreamCredentialID),
				APIKey:       cfg.UpstreamAPIKey,
			}
			if r, ok := lookupRoute(mName); ok {
				tb.BaseURL = fabric.FirstNonEmpty(r.BaseURL, tb.BaseURL)
				tb.CredentialID = fabric.FirstNonEmpty(r.CredentialID, tb.CredentialID)
				tb.APIKey = fabric.FirstNonEmpty(r.APIKey, tb.APIKey)
			}
			targets = append(targets, tb)
		}
	} else {
		for _, r := range cfg.Models {
			if r.Fallback && !strings.EqualFold(routeModelName(r), primaryModel) {
				targets = append(targets, targetBackend{
					Model:        routeModelName(r),
					BaseURL:      fabric.FirstNonEmpty(r.BaseURL, cfg.UpstreamBaseURL),
					APIKey:       fabric.FirstNonEmpty(r.APIKey, cfg.UpstreamAPIKey),
					CredentialID: fabric.FirstNonEmpty(r.CredentialID, cfg.UpstreamCredentialID),
				})
			}
		}
	}

	wantStream := call.Stream || fabric.AsBool(reqMap["stream"])
	var lastErr error
	for i, target := range targets {
		if strings.TrimSpace(target.BaseURL) == "" {
			lastErr = &fabric.FabricError{
				Code:      "UPSTREAM_UNCONFIGURED",
				Message:   "no upstream OpenAI baseURL configured in adapter mount config",
				Component: "openai-adapter",
				Operation: "invoke",
			}
			continue
		}
		start := time.Now()
		res, err := invokeSingleBackend(ctx, call, reqMap, target.Model, target.BaseURL, target.APIKey, target.CredentialID, wantStream)
		call.Service.Health().Observe(target.Model, time.Since(start), err != nil)
		if err == nil {
			if rm, ok := res.(map[string]any); ok {
				rm["_sbRoutedModel"] = target.Model
				if i > 0 {
					rm["_sbFallbackUsed"] = true
				}
			}
			return res, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if lastErr == nil {
		lastErr = &fabric.FabricError{Code: "UPSTREAM_FAILED", Message: "no upstream targets available", Component: "openai-adapter", Operation: "invoke"}
	}
	return nil, lastErr
}

func invokeSingleBackend(
	ctx context.Context,
	call *fabric.OpCall,
	reqMap map[string]any,
	model, baseURL, apiKey, credID string,
	stream bool,
) (any, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		if strings.HasSuffix(endpoint, "/v1") {
			endpoint += "/chat/completions"
		} else {
			endpoint += "/v1/chat/completions"
		}
	}

	bodyMap := map[string]any{}
	for k, v := range reqMap {
		switch k {
		case "hasImages", "messageCount", "headers", "cookie", "authorization":
			continue
		default:
			bodyMap[k] = v
		}
	}
	if model != "" {
		bodyMap["model"] = model
	}
	bodyMap["stream"] = stream

	payload, err := json.Marshal(bodyMap)
	if err != nil {
		return nil, err
	}

	var client *http.Client
	if credID != "" {
		client = call.Service.ClientForCreds("openai-adapter", []cred.Spec{{
			ID:     credID,
			Type:   cred.TypeBearer,
			Origin: fabric.OriginOfURL(endpoint),
		}}, 5*time.Minute)
	} else {
		client = call.Service.HTTPClient(5 * time.Minute)
	}
	streamClient := *client
	if stream {
		streamClient.Timeout = 0
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if stream {
		httpReq.Header.Set("Accept", "text/event-stream")
	} else {
		httpReq.Header.Set("Accept", "application/json")
	}
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := streamClient.Do(httpReq)
	if err != nil {
		return nil, &fabric.FabricError{
			Code:      "UPSTREAM_UNREACHABLE",
			Message:   cred.RedactText(err.Error()),
			Component: "openai-adapter",
			Operation: "invoke",
			Retryable: true,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, &fabric.FabricError{
			Code:      fmt.Sprintf("UPSTREAM_HTTP_%d", resp.StatusCode),
			Message:   cred.RedactText(fmt.Sprintf("upstream %s returned HTTP %d: %s", model, resp.StatusCode, strings.TrimSpace(string(errBody)))),
			Component: "openai-adapter",
			Operation: "invoke",
			Retryable: resp.StatusCode >= 500 || resp.StatusCode == 429,
		}
	}

	if !stream {
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			return nil, err
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, &fabric.FabricError{
				Code:      "INVALID_UPSTREAM_JSON",
				Message:   "upstream OpenAI response is not valid JSON",
				Component: "openai-adapter",
				Operation: "invoke",
			}
		}
		return out, nil
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var chunks int
	var fullText strings.Builder
	lastModel := model
	finishReason := ""

	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || !strings.HasPrefix(line, "data:") {
			continue
		}
		dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if dataStr == "" {
			continue
		}
		if dataStr == "[DONE]" {
			break
		}
		var chunk map[string]any
		if err := json.Unmarshal([]byte(dataStr), &chunk); err != nil {
			continue
		}
		if m := fabric.AsString(chunk["model"]); m != "" {
			lastModel = m
		}
		deltaText := ""
		if choices, ok := chunk["choices"].([]any); ok && len(choices) > 0 {
			if c0, ok := choices[0].(map[string]any); ok {
				if d, ok := c0["delta"].(map[string]any); ok {
					deltaText = fabric.AsString(d["content"])
					fullText.WriteString(deltaText)
				}
				if fr := fabric.AsString(c0["finish_reason"]); fr != "" {
					finishReason = fr
				}
			}
		}
		chunks++
		if call.Emit != nil {
			if err := call.Emit(fabric.StreamEvent{
				Event:   fabric.StreamEventDelta,
				TraceID: call.TraceID,
				Data: map[string]any{
					"model":   lastModel,
					"content": deltaText,
					"chunk":   chunk,
				},
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, &fabric.FabricError{
			Code:      "STREAM_INTERRUPTED",
			Message:   cred.RedactText(err.Error()),
			Component: "openai-adapter",
			Operation: "invoke",
			Retryable: chunks == 0,
		}
	}
	return map[string]any{
		"object":       "chat.completion",
		"model":        lastModel,
		"chunks":       chunks,
		"content":      fullText.String(),
		"finishReason": fabric.FirstNonEmpty(finishReason, "stop"),
		"streamed":     true,
	}, nil
}

func routeModelName(r ModelRoute) string {
	if strings.TrimSpace(r.UpstreamModel) != "" {
		return strings.TrimSpace(r.UpstreamModel)
	}
	return strings.TrimSpace(r.ID)
}

func isRouteHealthy(h fabric.ModelHealth) bool {
	if h.Requests == 0 {
		return true
	}
	if h.ConsecutiveEr >= 3 {
		return false
	}
	return h.ErrorRate < 0.5
}

func scoreRoute(r ModelRoute, needVision, quotaSufficient bool, health map[string]fabric.ModelHealth) float64 {
	score := float64(r.Priority)
	if needVision && !r.SupportsVision {
		score += 1000
	}
	if quotaSufficient {
		if r.Economy {
			score += 50
		}
		if r.Fallback {
			score += 200
		}
		if needVision && r.SupportsVision {
			score -= 20
		}
	} else {
		if r.Economy {
			score -= 100
		} else if r.Fallback {
			score -= 20
		} else {
			score += 100
		}
	}
	if h, ok := health[routeModelName(r)]; ok && h.Requests > 0 {
		if !isRouteHealthy(h) {
			score += 500
		}
		score += h.ErrorRate * 100
		score += h.AvgLatencyMs / 200.0
	}
	return score
}

func buildModelRoutes(cfg Config, params map[string]any) []ModelRoute {
	var routes []ModelRoute
	if rawModels, ok := params["models"].([]any); ok && len(rawModels) > 0 {
		b, _ := json.Marshal(rawModels)
		_ = json.Unmarshal(b, &routes)
	}
	if len(routes) == 0 && len(cfg.Models) > 0 {
		routes = append(routes, cfg.Models...)
	}
	if len(routes) == 0 {
		if v := strings.TrimSpace(cfg.VisionModel); v != "" {
			routes = append(routes, ModelRoute{
				ID: v, UpstreamModel: v, Provider: "token-hub",
				BaseURL: cfg.UpstreamBaseURL, APIKey: cfg.UpstreamAPIKey, CredentialID: cfg.UpstreamCredentialID,
				SupportsVision: true, Priority: 1,
			})
		}
		if d := strings.TrimSpace(cfg.DefaultModel); d != "" && !strings.EqualFold(d, cfg.VisionModel) {
			routes = append(routes, ModelRoute{
				ID: d, UpstreamModel: d, Provider: "token-hub",
				BaseURL: cfg.UpstreamBaseURL, APIKey: cfg.UpstreamAPIKey, CredentialID: cfg.UpstreamCredentialID,
				SupportsVision: strings.TrimSpace(cfg.VisionModel) == "", Priority: 2,
			})
		}
		if e := strings.TrimSpace(cfg.EconomyModel); e != "" {
			routes = append(routes, ModelRoute{
				ID: e, UpstreamModel: e, Provider: "token-hub",
				BaseURL: cfg.UpstreamBaseURL, APIKey: cfg.UpstreamAPIKey, CredentialID: cfg.UpstreamCredentialID,
				Economy: true, Priority: 10,
			})
		}
		if fb := strings.TrimSpace(cfg.FallbackModel); fb != "" {
			routes = append(routes, ModelRoute{
				ID: fb, UpstreamModel: fb, Provider: "backup",
				BaseURL: cfg.UpstreamBaseURL, APIKey: cfg.UpstreamAPIKey, CredentialID: cfg.UpstreamCredentialID,
				SupportsVision: true, Fallback: true, Priority: 20,
			})
		}
	}
	return routes
}

func extractQuotaMetrics(q map[string]any) (remaining, ratio float64, ok bool) {
	if len(q) == 0 {
		return 0, 0, false
	}
	rem, hasRem := fabric.FirstFloatOK(q, "remaining", "credits", "balance")
	total := fabric.FirstFloat(q, "total", "limit", "quota")
	used := fabric.FirstFloat(q, "used", "consumed")
	if !hasRem && total > 0 {
		rem = fabric.MaxFloat(0, total-used)
		hasRem = true
	}
	if !hasRem {
		return 0, 0, false
	}
	if r, hasRatio := fabric.FirstFloatOK(q, "remainingRatio"); hasRatio {
		ratio = r
	} else if total > 0 {
		ratio = rem / total
	}
	return rem, ratio, true
}
