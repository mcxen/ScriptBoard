package mcpsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

func fabricTools() []Tool {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	boolProp := func(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
	intProp := func(desc string) map[string]any { return map[string]any{"type": "integer", "description": desc} }
	obj := func(props map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required}
	}
	return []Tool{
		{
			Name:        "fabric_catalog",
			Description: "List all registered SB Data Fabric components, their data() operations (source/transform/router/sink/adapter), schemas, and available pipelines.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_invoke",
			Description: "Invoke a SB Data Fabric component operation by stable component ID and operation name (e.g. token-hub-usage + normalize). Returns the unified {data, meta, error} envelope.",
			InputSchema: obj(map[string]any{
				"component":   str("stable component ID, e.g. token-hub-usage, privacy, model-router"),
				"operation":   str("operation name (optionally with version suffix, e.g. quota or quota.v1)"),
				"input":       map[string]any{"description": "optional JSON input payload passed to the operation"},
				"params":      map[string]any{"type": "object", "description": "optional extra parameters"},
				"bypassCache": boolProp("if true, bypass TTL cache and fetch fresh data"),
			}, "component", "operation"),
		},
		{
			Name:        "pipeline_list",
			Description: "List all SB Data Fabric pipelines (built-in ai-model-gateway plus user YAML/JSON pipelines in <dataDir>/pipelines/).",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "pipeline_get",
			Description: "Read one pipeline's raw YAML/JSON definition and resolved input/output/step schema.",
			InputSchema: obj(map[string]any{
				"id": str("pipeline ID, e.g. ai-model-gateway"),
			}, "id"),
		},
		{
			Name:        "pipeline_save",
			Description: "Validate and save a SB Data Fabric pipeline YAML or JSON document under <dataDir>/pipelines/.",
			InputSchema: obj(map[string]any{
				"content": str("full pipeline YAML or JSON definition containing id, version, steps, output"),
			}, "content"),
		},
		{
			Name:        "pipeline_delete",
			Description: "Delete a user-defined pipeline file from <dataDir>/pipelines/.",
			InputSchema: obj(map[string]any{
				"id": str("pipeline ID to delete"),
			}, "id"),
		},
		{
			Name:        "pipeline_run",
			Description: "Execute a SB Data Fabric pipeline synchronously and return its unified {data, meta, error} result including step traces.",
			InputSchema: obj(map[string]any{
				"id":    str("pipeline ID, e.g. ai-model-gateway"),
				"input": map[string]any{"description": "optional JSON input object for the pipeline"},
			}, "id"),
		},
		{
			Name:        "fabric_traces",
			Description: "Inspect recent sanitized SB Data Fabric trace records (traceId, latencyMs, cache hit, step errors; never stores request bodies or auth secrets).",
			InputSchema: obj(map[string]any{
				"limit": intProp("maximum number of recent traces to return (default 20, max 200)"),
			}),
		},
		{
			Name:        "fabric_adapter_list",
			Description: "List registered SB Data Fabric protocol adapters (e.g. http-json, openai) and their configured route mounts.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_adapter_save",
			Description: "Mount or update a pluggable protocol adapter / bridge (e.g. protocol='http-json', 'stream-proxy', or 'openai', prefix, pipeline, network='loopback'|'lan', auth='key'|'none', config).",
			InputSchema: obj(map[string]any{
				"id":       str("unique mount ID, e.g. mijia-devices, mijia-camera-stream, or openai-default"),
				"protocol": str("adapter protocol key: http-json (REST JSON / polled SSE device stream), stream-proxy (authenticated video/MJPEG/HLS/binary stream bridge), or openai"),
				"enabled":  boolProp("whether this protocol mount is active (default true)"),
				"prefix":   str("HTTP route prefix under /v1, e.g. /v1/endpoints/mijia-devices or /v1/streams/mijia-cam"),
				"pipeline": str("target pipeline ID executed by this adapter (optional for stream-proxy with static upstreamURL or http-json with component+operation)"),
				"network":  str("network scope: 'loopback' (default, 127.0.0.1 only) or 'lan' (private RFC1918 LAN clients)"),
				"auth":     str("auth mode: 'key' (default, Bearer API key required) or 'none' (explicit opt-in unauthenticated read-only bridge for trusted local/LAN devices)"),
				"config":   map[string]any{"type": "object", "description": "adapter-specific JSON config (e.g. {component, operation, rawData, mode:'poll-sse', pollIntervalMs} or {upstreamURL, credentialId})"},
			}, "id", "protocol"),
		},
		{
			Name:        "fabric_adapter_delete",
			Description: "Unmount and remove a protocol adapter mount by ID.",
			InputSchema: obj(map[string]any{
				"id": str("adapter mount ID to remove"),
			}, "id"),
		},
	}
}

func (s Server) fabricSvc() *fabric.Service {
	if s.FabricService != nil {
		if svc := s.FabricService(); svc != nil {
			return svc
		}
	}
	return fabric.NewService(fabric.Options{
		DataDir: s.DataDir,
		CredMgr: s.CredManager,
	})
}

func (s Server) callFabricCtx(ctx context.Context, name string, a map[string]any) (string, bool, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return strings.TrimSpace(v)
	}
	marshal := func(v any) (string, error) {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return "", err
		}
		return string(b), nil
	}

	switch name {
	case "fabric_catalog":
		svc := s.fabricSvc()
		out, err := marshal(svc.Catalog(nil))
		return out, true, err

	case "fabric_invoke":
		comp := str("component")
		op := str("operation")
		if comp == "" || op == "" {
			return "", true, fmt.Errorf("fabric_invoke requires component and operation")
		}
		var params map[string]any
		if pm, ok := a["params"].(map[string]any); ok {
			params = pm
		}
		bypass, _ := a["bypassCache"].(bool)
		svc := s.fabricSvc()
		env, _ := svc.Invoke(ctx, comp, op, a["input"], fabric.InvokeOptions{
			Params:      params,
			BypassCache: bypass,
		})
		out, err := marshal(env)
		return out, true, err

	case "pipeline_list":
		svc := s.fabricSvc()
		out, err := marshal(svc.ListPipelines())
		return out, true, err

	case "pipeline_get":
		id := str("id")
		if id == "" {
			return "", true, fmt.Errorf("pipeline_get requires id")
		}
		svc := s.fabricSvc()
		raw, ok := svc.GetPipelineRaw(id)
		if !ok {
			return "", true, fmt.Errorf("pipeline %q not found", id)
		}
		schema, _ := svc.PipelineSchemaInfo(id)
		out, err := marshal(map[string]any{
			"id":      id,
			"content": raw,
			"schema":  schema,
		})
		return out, true, err

	case "pipeline_save":
		content := str("content")
		if content == "" {
			return "", true, fmt.Errorf("pipeline_save requires content")
		}
		svc := s.fabricSvc()
		spec, err := svc.SavePipeline([]byte(content))
		if err != nil {
			return "", true, err
		}
		s.notifyChange()
		out, merr := marshal(map[string]any{
			"saved":   true,
			"id":      spec.ID,
			"version": spec.Version,
			"steps":   len(spec.Steps),
		})
		return out, true, merr

	case "pipeline_delete":
		id := str("id")
		if id == "" {
			return "", true, fmt.Errorf("pipeline_delete requires id")
		}
		svc := s.fabricSvc()
		if err := svc.DeletePipeline(id); err != nil {
			return "", true, err
		}
		s.notifyChange()
		return fmt.Sprintf("已删除 Pipeline %s", id), true, nil

	case "pipeline_run":
		id := str("id")
		if id == "" {
			return "", true, fmt.Errorf("pipeline_run requires id")
		}
		svc := s.fabricSvc()
		env, _ := svc.RunPipeline(ctx, id, a["input"], fabric.PipelineRunOptions{})
		out, err := marshal(env)
		return out, true, err

	case "fabric_traces":
		limit := 20
		if f, ok := a["limit"].(float64); ok && f > 0 {
			limit = int(f)
		}
		svc := s.fabricSvc()
		out, err := marshal(svc.Traces().List(limit))
		return out, true, err

	case "fabric_adapter_list":
		svc := s.fabricSvc()
		out, err := marshal(svc.Adapters())
		return out, true, err

	case "fabric_adapter_save":
		id := str("id")
		proto := str("protocol")
		if id == "" || proto == "" {
			return "", true, fmt.Errorf("fabric_adapter_save requires id and protocol")
		}
		enabled := true
		if b, ok := a["enabled"].(bool); ok {
			enabled = b
		}
		var cfg map[string]any
		if m, ok := a["config"].(map[string]any); ok {
			cfg = m
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		settings := st.Settings()
		mount := store.FabricAdapterMount{
			ID:       id,
			Protocol: proto,
			Enabled:  enabled,
			Prefix:   str("prefix"),
			Pipeline: str("pipeline"),
			Network:  str("network"),
			Auth:     str("auth"),
			Config:   cfg,
		}
		replaced := false
		for i, existing := range settings.Fabric.Adapters {
			if existing.ID == id {
				settings.Fabric.Adapters[i] = mount
				replaced = true
				break
			}
		}
		if !replaced {
			settings.Fabric.Adapters = append(settings.Fabric.Adapters, mount)
		}
		if err := st.SetSettings(settings); err != nil {
			return "", true, err
		}
		s.notifyChange()
		out, merr := marshal(mount)
		return out, true, merr

	case "fabric_adapter_delete":
		id := str("id")
		if id == "" {
			return "", true, fmt.Errorf("fabric_adapter_delete requires id")
		}
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		settings := st.Settings()
		kept := make([]store.FabricAdapterMount, 0, len(settings.Fabric.Adapters))
		removed := false
		for _, existing := range settings.Fabric.Adapters {
			if existing.ID == id {
				removed = true
				continue
			}
			kept = append(kept, existing)
		}
		if !removed {
			return "", true, fmt.Errorf("adapter mount %q not found", id)
		}
		settings.Fabric.Adapters = kept
		if err := st.SetSettings(settings); err != nil {
			return "", true, err
		}
		s.notifyChange()
		return fmt.Sprintf("已卸载协议适配器 %s", id), true, nil

	default:
		return "", false, nil
	}
}
