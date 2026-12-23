package mcpsvc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/plugins"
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
			Name:        "fabric_guide",
			Description: "Read this first when turning a .js or .bar component into an SB Data Fabric data provider, building Pipelines, or mounting local/LAN JSON, SSE device-stream, or authenticated media-stream bridges.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_check",
			Description: "Validate a .js or .bar component's data() declaration and exported operation handlers without saving. Optionally dry-run one operation with mockFetch and input before saving.",
			InputSchema: obj(map[string]any{
				"id":            str("optional saved component ID to inspect (when source is omitted)"),
				"source":        str("optional .js or .bar source text to validate"),
				"isBar":         boolProp("optional override; auto-detected when source starts with '<bar'"),
				"testOperation": str("optional operation name declared in data() to dry-run in sandbox"),
				"input":         map[string]any{"description": "optional JSON input for testOperation"},
				"vars":          map[string]any{"type": "object", "description": "optional component vars/inputs map for testOperation"},
				"mockFetch":     map[string]any{"type": "object", "description": "optional URL -> {status, body, contentType, headers} map for offline sandbox testing"},
			}),
		},
		{
			Name:        "fabric_config_get",
			Description: "Read sanitized SB Data Fabric gateway configuration (enabled, port, lan, allowWrite, maxConcurrency, masked keys, scoped key ACLs, and mounted protocol adapters).",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_config_set",
			Description: "Configure SB Data Fabric gateway settings (enable/disable, port, lan, allowWrite, maxConcurrency, publicURL, key generation, and scoped API key ACLs) and reload live.",
			InputSchema: obj(map[string]any{
				"enabled":        boolProp("enable or disable the Data Fabric HTTP data plane (/v1/*)"),
				"port":           intProp("TCP port (1024-65535; 0 or 47831 shares the local gateway with /mcp)"),
				"lan":            boolProp("allow private LAN access on core /v1/* routes (default false = 127.0.0.1 only)"),
				"allowWrite":     boolProp("allow external write/sink operations on the primary key (default false)"),
				"maxConcurrency": intProp("maximum concurrent requests (default 16)"),
				"publicURL":      str("optional external base URL"),
				"generateKey":    boolProp("if true, generate a new primary Data Fabric key (sbfk-...) and return it"),
				"upsertKey":      map[string]any{"type": "object", "description": "add or update a scoped API key: {id, name?, key?, scopes?:['data:read','pipeline:run','adapter:*'], allowOps?:['open-slum.*'], allowWrite?:bool}"},
				"deleteKeyId":    str("remove a scoped API key by ID"),
			}),
		},
		{
			Name:        "fabric_component_expose",
			Description: "One-step Data-Fabric-ification for any saved .js or .bar component: verifies its data() operations, optionally generates a normalized/filtered Pipeline, mounts a local or private-LAN bridge adapter (http-json REST / polled SSE device stream, or stream-proxy), and returns ready-to-use URLs.",
			InputSchema: obj(map[string]any{
				"component":      str("stable component ID (e.g. open-slum, token-hub-usage)"),
				"operation":      str("primary source/data operation declared in data() (e.g. snapshot)"),
				"transform":      str("optional second operation to chain into a pipeline (same component op like 'issues', or 'component.operation')"),
				"privacyFields":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "optional sensitive fields to strip via privacy.filter (e.g. ['cookie','authorization'])"},
				"cache":          str("optional step cache override duration (e.g. '60s', '10m')"),
				"pipelineId":     str("optional pipeline ID to create/update when chaining transform/privacy or explicit pipeline"),
				"mountId":        str("optional protocol adapter mount ID (defaults to component + '-' + operation)"),
				"protocol":       str("optional bridge protocol to mount: 'http-json' (default) or 'stream-proxy'"),
				"prefix":         str("optional HTTP route path under /v1 (e.g. /v1/endpoints/open-slum or /v1/streams/cam)"),
				"network":        str("network boundary: 'loopback' (default, 127.0.0.1 only) or 'lan' (private LAN clients)"),
				"auth":           str("auth mode: 'key' (default) or 'none' (explicit read-only unauthenticated local/LAN bridge)"),
				"mode":           str("optional http-json mode: '' (JSON/SSE on Accept) or 'poll-sse' (periodic polled SSE push stream)"),
				"pollIntervalMs": intProp("polling interval in milliseconds when mode='poll-sse' (e.g. 5000)"),
				"dedupe":         boolProp("for poll-sse, only push delta events when normalized payload changes"),
				"rawData":        boolProp("for http-json, unwrap {data, meta, error} and return raw normalized JSON"),
				"upstreamURL":    str("for stream-proxy, optional static upstream media/stream URL"),
				"credentialId":   str("for stream-proxy, cred.Manager credential ID for automatic cookie/token injection & refresh"),
				"enableGateway":  boolProp("if true, also ensure the Data Fabric gateway is enabled (auto-generating primary key if needed)"),
			}, "component", "operation"),
		},
		{
			Name:        "fabric_catalog",
			Description: "List all registered SB Data Fabric components, their data() operations (source/transform/router/sink/adapter), schemas, pipelines, and protocol adapters.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_invoke",
			Description: "Invoke a SB Data Fabric component operation by stable component ID and operation name (e.g. open-slum + issues). Returns the unified {data, meta, error} envelope.",
			InputSchema: obj(map[string]any{
				"component":   str("stable component ID, e.g. open-slum, token-hub-usage, privacy"),
				"operation":   str("operation name (optionally with version suffix, e.g. snapshot or snapshot.v1)"),
				"input":       map[string]any{"description": "optional JSON input payload passed to the operation"},
				"params":      map[string]any{"type": "object", "description": "optional extra parameters"},
				"bypassCache": boolProp("if true, bypass TTL cache and fetch fresh data"),
			}, "component", "operation"),
		},
		{
			Name:        "pipeline_list",
			Description: "List all SB Data Fabric pipelines (user YAML/JSON pipelines in <dataDir>/pipelines/ plus adapter defaults).",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "pipeline_get",
			Description: "Read one pipeline's raw YAML/JSON definition and resolved input/output/step schema.",
			InputSchema: obj(map[string]any{
				"id": str("pipeline ID"),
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
				"id":    str("pipeline ID"),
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
			Description: "List registered SB Data Fabric protocol adapters (e.g. http-json, stream-proxy, openai) and their configured route mounts.",
			InputSchema: obj(map[string]any{}),
		},
		{
			Name:        "fabric_adapter_save",
			Description: "Mount or update a pluggable protocol adapter / bridge (e.g. protocol='http-json', 'stream-proxy', or 'openai', prefix, pipeline, network='loopback'|'lan', auth='key'|'none', config).",
			InputSchema: obj(map[string]any{
				"id":       str("unique mount ID, e.g. open-slum-stream, mijia-camera-stream, or openai-default"),
				"protocol": str("adapter protocol key: http-json (REST JSON / polled SSE device stream), stream-proxy (authenticated video/MJPEG/HLS/binary stream bridge), or openai"),
				"enabled":  boolProp("whether this protocol mount is active (default true)"),
				"prefix":   str("HTTP route prefix under /v1, e.g. /v1/endpoints/open-slum or /v1/streams/mijia-cam"),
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

func fabricGuideText() string {
	return strings.ReplaceAll(`# ScriptBoard SB Data Fabric Component & Bridge Guide

SB Data Fabric turns ScriptBoard into a **universal local middleware bridge**: any §.js§ card or §.bar§ menubar component can normalize complex HTML webpages, SSO-protected portals, smart-home APIs, or media streams once (with host-managed auto-refreshing cookies via §cred.Manager§), while simultaneously serving:
1. Native ScriptBoard UI (Home cards, Menu bar popovers, Floating widgets), AND
2. Clean local/LAN APIs, live SSE device/status streams, and authenticated video/media stream bridges.

## 1. Make Any §.bar§ or §.js§ Component Data-Fabric-Ready

Export §data()§ decoupled from UI §meta()§ / §render()§, plus one callable function per declared operation (see §docs/examples/open-slum.bar§ for a live HTML-to-API reference):

§§§js
export function data() {
  return {
    id: "open-slum",
    version: "1.1.0",
    description: "Normalize open-slum.org HTML status page into JSON & incident stream",
    operations: {
      snapshot: {
        kind: "source",                 // source | transform | router | sink | adapter
        outputSchema: "slum.status.v1",
        cache: { ttlSeconds: 600 },     // host TTL cache + single-flight deduplication
      },
      issues: {
        kind: "transform",              // pure function: zero network, zero secrets
        inputSchema: "slum.status.v1",
        outputSchema: "slum.issues.v1",
      },
    },
  };
}

export async function snapshot(input, ctx) {
  const resp = await fetch("https://open-slum.org/");
  return parsePage(await resp.text());
}

export function issues(input) {
  return { issues: (input.groups || []).filter(/* ... */) };
}
§§§

Rules & Best Practices:
- Guard UI-only top-level calls in §.bar§ scripts (e.g. §typeof $ui !== "undefined"§); the headless Data Fabric runtime also injects safe §h§/§$ui§/§$metrix§ stubs.
- §source§ / §transform§ / §router§ are read-only by default; external writes (§sink§ or §sideEffect:"write"§) require explicit write authorization.
- Declare credentials via §<credentials>§ (in §.bar§) or §data().credentials§ (in §.js§); ScriptBoard injects scoped cookies/tokens automatically via §AuthTransport§ and handles 401/403/302 auto-refresh.

## 2. MCP Workflow to Data-Fabric-ify a Component

1. **Validate & dry-run**: call §fabric_check({ source, testOperation, input, mockFetch })§ (or §bar_check§ / §script_check§, which automatically include §dataFabric§ checks).
2. **Save component**: call §bar_save§ or §plugin_save§.
3. **One-step expose & bridge**: call §fabric_component_expose({ component, operation, transform?, privacyFields?, protocol: "http-json", prefix: "/v1/endpoints/...", network: "lan"|"loopback", auth: "none"|"key", mode: "poll-sse", pollIntervalMs: 5000, enableGateway: true })§.
4. **Fine-tune gateway & scoped keys**: use §fabric_config_get§ / §fabric_config_set§ (for port, LAN, scoped keys with §allowOps§) and §fabric_adapter_save§ (e.g. §stream-proxy§ for authenticated MJPEG/HLS video streams).
5. **Inspect & verify**: call §fabric_catalog§, §fabric_invoke§, §pipeline_run§, and §fabric_traces§.
`, "§", "`")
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

func maskFabricSecret(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 10 {
		return "****"
	}
	return key[:5] + "…" + key[len(key)-6:]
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
	case "fabric_guide":
		return fabricGuideText(), true, nil

	case "fabric_check":
		return s.callFabricCheck(ctx, a, marshal)

	case "fabric_config_get":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		f := st.Settings().Fabric
		scoped := make([]map[string]any, 0, len(f.Keys))
		for _, k := range f.Keys {
			scoped = append(scoped, map[string]any{
				"id":         k.ID,
				"name":       k.Name,
				"keyPreview": maskFabricSecret(k.Key),
				"scopes":     k.Scopes,
				"allowOps":   k.AllowOps,
				"allowWrite": k.AllowWrite,
			})
		}
		out, err := marshal(map[string]any{
			"enabled":        f.Enabled,
			"port":           f.PortOrDefault(),
			"lan":            f.LAN,
			"allowWrite":     f.AllowWrite,
			"maxConcurrency": f.MaxConcurrency,
			"publicURL":      f.PublicURL,
			"hasPrimaryKey":  f.Key != "",
			"keyPreview":     maskFabricSecret(f.Key),
			"keys":           scoped,
			"adapters":       f.Adapters,
		})
		return out, true, err

	case "fabric_config_set":
		st, err := store.Open(s.DataDir)
		if err != nil {
			return "", true, err
		}
		settings := st.Settings()
		f := settings.Fabric
		if v, ok := a["enabled"].(bool); ok {
			f.Enabled = v
			if v && f.Key == "" {
				f.Key = fabric.NewKey()
			}
		}
		if v, ok := a["port"].(float64); ok {
			p := int(v)
			if p != 0 && (p < 1024 || p > 65535) {
				return "", true, fmt.Errorf("port must be 0 or between 1024 and 65535")
			}
			if p == store.DefaultFabricPort {
				p = 0
			}
			f.Port = p
		}
		if v, ok := a["lan"].(bool); ok {
			f.LAN = v
		}
		if v, ok := a["allowWrite"].(bool); ok {
			f.AllowWrite = v
		}
		if v, ok := a["maxConcurrency"].(float64); ok && v >= 0 {
			f.MaxConcurrency = int(v)
		}
		if _, has := a["publicURL"]; has {
			f.PublicURL = str("publicURL")
		}
		generatedPrimary := ""
		if v, ok := a["generateKey"].(bool); ok && v {
			f.Key = fabric.NewKey()
			generatedPrimary = f.Key
		}
		generatedScoped := ""
		if uk, ok := a["upsertKey"].(map[string]any); ok {
			kid, _ := uk["id"].(string)
			kid = strings.TrimSpace(kid)
			if kid == "" {
				return "", true, fmt.Errorf("upsertKey requires id")
			}
			kname, _ := uk["name"].(string)
			kval, _ := uk["key"].(string)
			kval = strings.TrimSpace(kval)
			if kval == "" {
				kval = fabric.NewKey()
				generatedScoped = kval
			}
			scopes := toStringSlice(uk["scopes"])
			if len(scopes) == 0 {
				scopes = []string{fabric.ScopeDataRead}
			}
			allowOps := toStringSlice(uk["allowOps"])
			allowWrite, _ := uk["allowWrite"].(bool)
			entry := store.FabricAPIKey{
				ID:         kid,
				Name:       strings.TrimSpace(kname),
				Key:        kval,
				Scopes:     scopes,
				AllowOps:   allowOps,
				AllowWrite: allowWrite,
			}
			replaced := false
			for i, existing := range f.Keys {
				if existing.ID == kid {
					f.Keys[i] = entry
					replaced = true
					break
				}
			}
			if !replaced {
				f.Keys = append(f.Keys, entry)
			}
		}
		if delID := str("deleteKeyId"); delID != "" {
			kept := make([]store.FabricAPIKey, 0, len(f.Keys))
			for _, existing := range f.Keys {
				if existing.ID != delID {
					kept = append(kept, existing)
				}
			}
			f.Keys = kept
		}
		settings.Fabric = f
		if err := st.SetSettings(settings); err != nil {
			return "", true, err
		}
		s.notifyChange()
		res := map[string]any{
			"saved":      true,
			"enabled":    f.Enabled,
			"port":       f.PortOrDefault(),
			"lan":        f.LAN,
			"allowWrite": f.AllowWrite,
			"keyPreview": maskFabricSecret(f.Key),
			"scopedKeys": len(f.Keys),
		}
		if generatedPrimary != "" {
			res["generatedKey"] = generatedPrimary
		}
		if generatedScoped != "" {
			res["generatedScopedKey"] = generatedScoped
		}
		out, merr := marshal(res)
		return out, true, merr

	case "fabric_component_expose":
		return s.callFabricComponentExpose(a, marshal)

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

func (s Server) callFabricCheck(ctx context.Context, a map[string]any, marshal func(any) (string, error)) (string, bool, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return strings.TrimSpace(v)
	}
	id := str("id")
	src := str("source")
	isBar, hasIsBar := a["isBar"].(bool)

	if src == "" {
		if id == "" {
			return "", true, fmt.Errorf("fabric_check requires source or id")
		}
		foundSrc, foundBar, err := s.loadComponentSource(id)
		if err != nil {
			return "", true, err
		}
		src = foundSrc
		if !hasIsBar {
			isBar = foundBar
		}
	} else if !hasIsBar {
		isBar = strings.HasPrefix(strings.TrimSpace(src), "<bar")
	}

	fallbackID := id
	if fallbackID == "" {
		fallbackID = "check"
	}
	rep, err := fabric.CheckSource(fallbackID, src, isBar)
	if err != nil {
		return "", true, err
	}
	sort.Strings(rep.Refs)
	sort.Strings(rep.MissingHandlers)

	resp := map[string]any{
		"ok":              rep.HasData && len(rep.MissingHandlers) == 0,
		"hasData":         rep.HasData,
		"hasUI":           rep.HasUI,
		"id":              rep.ID,
		"version":         rep.Version,
		"refs":            rep.Refs,
		"missingHandlers": rep.MissingHandlers,
		"warnings":        rep.Warnings,
		"decl":            rep.Decl,
	}

	if testOp := str("testOperation"); testOp != "" {
		if !rep.HasData || rep.Decl == nil {
			return "", true, fmt.Errorf("component does not export data(), cannot run testOperation %q", testOp)
		}
		opSpec, ok := rep.Decl.Operations[testOp]
		if !ok {
			return "", true, fmt.Errorf("operation %q is not declared in data()", testOp)
		}
		vars := map[string]string{}
		if vm, ok := a["vars"].(map[string]any); ok {
			for k, v := range vm {
				vars[k] = fmt.Sprintf("%v", v)
			}
		}
		var client *http.Client
		if mf, ok := a["mockFetch"].(map[string]any); ok && len(mf) > 0 {
			client = &http.Client{Transport: mockFabricRoundTripper{entries: mf}}
		}
		val, runErr := fabric.InvokeJS(ctx, fabric.JSInvokeRequest{
			ComponentID: rep.ID,
			Operation:   testOp,
			Spec:        opSpec,
			Decl:        *rep.Decl,
			Source:      src,
			IsBar:       isBar,
			Input:       a["input"],
			Vars:        vars,
			TraceID:     fabric.NewTraceID(),
			Client:      client,
		})
		if runErr != nil {
			resp["testResult"] = map[string]any{"ok": false, "operation": testOp, "error": runErr.Error()}
			resp["ok"] = false
		} else {
			resp["testResult"] = map[string]any{"ok": true, "operation": testOp, "data": val}
		}
	}

	out, merr := marshal(resp)
	return out, true, merr
}

func (s Server) callFabricComponentExpose(a map[string]any, marshal func(any) (string, error)) (string, bool, error) {
	str := func(key string) string {
		v, _ := a[key].(string)
		return strings.TrimSpace(v)
	}
	comp := str("component")
	op := str("operation")
	if comp == "" || op == "" {
		return "", true, fmt.Errorf("fabric_component_expose requires component and operation")
	}

	svc := s.fabricSvc()
	cat := svc.Catalog(nil)
	var matchedComp *fabric.ComponentSummary
	var matchedOp *fabric.OperationSummary
	for i := range cat.Components {
		if cat.Components[i].ID == comp {
			matchedComp = &cat.Components[i]
			for j := range cat.Components[i].Operations {
				if cat.Components[i].Operations[j].Name == op {
					matchedOp = &cat.Components[i].Operations[j]
					break
				}
			}
			break
		}
	}
	if matchedComp == nil {
		return "", true, fmt.Errorf("component %q is not registered in SB Data Fabric; add export function data() to the component first (see fabric_guide)", comp)
	}
	if matchedOp == nil {
		return "", true, fmt.Errorf("component %q does not declare operation %q in data()", comp, op)
	}

	transformRef := str("transform")
	privacyFields := toStringSlice(a["privacyFields"])
	cacheDur := str("cache")
	pipeID := str("pipelineId")

	// Generate a declarative pipeline when chaining transform / privacy.filter or
	// when pipelineId is explicitly specified.
	createdPipeline := ""
	if transformRef != "" || len(privacyFields) > 0 || pipeID != "" {
		if pipeID == "" {
			pipeID = sanitizeFabricID(comp + "-" + op)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "id: %s\nversion: 1\ndescription: Auto-exposed SB Data Fabric pipeline for %s.%s\n\nsteps:\n", pipeID, comp, op)
		fmt.Fprintf(&b, "  - id: source\n    use: %s.%s\n    input: ${input}\n", comp, op)
		if cacheDur != "" {
			fmt.Fprintf(&b, "    cache: %s\n", cacheDur)
		}
		lastStep := "source"
		if transformRef != "" {
			if !strings.Contains(transformRef, ".") {
				transformRef = comp + "." + transformRef
			}
			fmt.Fprintf(&b, "\n  - id: transform\n    use: %s\n    input: ${%s}\n", transformRef, lastStep)
			lastStep = "transform"
		}
		if len(privacyFields) > 0 {
			fmt.Fprintf(&b, "\n  - id: redact\n    use: privacy.filter\n    input: ${%s}\n    fields: [%s]\n", lastStep, strings.Join(privacyFields, ", "))
			lastStep = "redact"
		}
		fmt.Fprintf(&b, "\noutput: ${%s}\n", lastStep)

		if _, err := svc.SavePipeline([]byte(b.String())); err != nil {
			return "", true, fmt.Errorf("save generated pipeline: %w", err)
		}
		createdPipeline = pipeID
	}

	proto := str("protocol")
	if proto == "" {
		proto = "http-json"
	}
	mountID := str("mountId")
	if mountID == "" {
		mountID = sanitizeFabricID(comp + "-" + op)
	}
	prefix := str("prefix")
	if prefix == "" {
		if proto == "stream-proxy" {
			prefix = "/v1/streams/" + mountID
		} else {
			prefix = "/v1/endpoints/" + mountID
		}
	}
	network := str("network")
	if network == "" {
		network = "loopback"
	}
	authMode := str("auth")
	if authMode == "" {
		authMode = "key"
	}

	cfg := map[string]any{}
	if createdPipeline == "" {
		cfg["component"] = comp
		cfg["operation"] = op
	}
	if mode := str("mode"); mode != "" {
		cfg["mode"] = mode
	}
	if f, ok := a["pollIntervalMs"].(float64); ok && f > 0 {
		cfg["pollIntervalMs"] = int(f)
	}
	if b, ok := a["dedupe"].(bool); ok && b {
		cfg["dedupe"] = true
	}
	if b, ok := a["rawData"].(bool); ok && b {
		cfg["rawData"] = true
	}
	if u := str("upstreamURL"); u != "" {
		cfg["upstreamURL"] = u
	}
	if cid := str("credentialId"); cid != "" {
		cfg["credentialId"] = cid
	}

	st, err := store.Open(s.DataDir)
	if err != nil {
		return "", true, err
	}
	settings := st.Settings()
	mount := store.FabricAdapterMount{
		ID:       mountID,
		Protocol: proto,
		Enabled:  true,
		Prefix:   prefix,
		Pipeline: createdPipeline,
		Network:  network,
		Auth:     authMode,
		Config:   cfg,
	}
	replaced := false
	for i, existing := range settings.Fabric.Adapters {
		if existing.ID == mountID {
			settings.Fabric.Adapters[i] = mount
			replaced = true
			break
		}
	}
	if !replaced {
		settings.Fabric.Adapters = append(settings.Fabric.Adapters, mount)
	}
	if en, ok := a["enableGateway"].(bool); ok && en {
		settings.Fabric.Enabled = true
		if settings.Fabric.Key == "" {
			settings.Fabric.Key = fabric.NewKey()
		}
	}
	if err := st.SetSettings(settings); err != nil {
		return "", true, err
	}
	s.notifyChange()

	base := fmt.Sprintf("http://127.0.0.1:%d", settings.Fabric.PortOrDefault())
	urls := map[string]any{
		"data":   base + "/v1/data/" + comp + "/" + op,
		"bridge": base + prefix,
	}
	if createdPipeline != "" {
		urls["pipelineRun"] = base + "/v1/pipelines/" + createdPipeline + ":run"
		urls["pipelineStream"] = base + "/v1/pipelines/" + createdPipeline + ":stream"
		urls["pipelineSchema"] = base + "/v1/pipelines/" + createdPipeline + "/schema"
	}

	out, merr := marshal(map[string]any{
		"exposed":        true,
		"component":      comp,
		"operation":      op,
		"ref":            matchedOp.Ref,
		"pipeline":       createdPipeline,
		"mount":          mount,
		"gatewayEnabled": settings.Fabric.Enabled,
		"urls":           urls,
	})
	return out, true, merr
}

func (s Server) loadComponentSource(id string) (source string, isBar bool, err error) {
	if st, serr := store.Open(s.DataDir); serr == nil {
		if sc, ok := st.Script(id); ok {
			return sc.Source, sc.IsBar(), nil
		}
		if sc, ok := st.Script(plugins.ScriptPrefix + id); ok {
			return sc.Source, sc.IsBar(), nil
		}
	}
	if list, perr := plugins.List(s.DataDir); perr == nil {
		for _, p := range list {
			if p.Manifest.ID == id {
				return p.Source, false, nil
			}
		}
	}
	return "", false, fmt.Errorf("component %q not found in store or plugins", id)
}

func sanitizeFabricID(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	res := strings.Trim(b.String(), "-_")
	if res == "" {
		return "bridge"
	}
	if len(res) > 64 {
		res = res[:64]
	}
	return res
}

type mockFabricRoundTripper struct {
	entries map[string]any
}

func (m mockFabricRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	raw, ok := m.entries[req.URL.String()]
	if !ok {
		// Try matching by prefix/origin if exact URL not present.
		for k, v := range m.entries {
			if strings.HasPrefix(req.URL.String(), k) {
				raw, ok = v, true
				break
			}
		}
	}
	if !ok {
		return nil, fmt.Errorf("mockFetch has no entry for %s", req.URL.String())
	}
	status := http.StatusOK
	body := ""
	ct := "application/json"
	hdrs := http.Header{}
	switch entry := raw.(type) {
	case string:
		body = entry
	case map[string]any:
		if s, ok := entry["status"].(float64); ok && s > 0 {
			status = int(s)
		}
		if b, ok := entry["body"].(string); ok {
			body = b
		}
		if c, ok := entry["contentType"].(string); ok && c != "" {
			ct = c
		}
		if hm, ok := entry["headers"].(map[string]any); ok {
			for k, v := range hm {
				hdrs.Set(k, fmt.Sprintf("%v", v))
			}
		}
	}
	if hdrs.Get("Content-Type") == "" {
		hdrs.Set("Content-Type", ct)
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     hdrs,
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Request:    req,
	}, nil
}
