package fabric

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/usage"
)

// NativeOpFunc executes a built-in or adapter-registered Go operation.
type NativeOpFunc func(ctx context.Context, call *OpCall) (any, error)

// OpCall carries invocation inputs, pipeline params, credentials, and streaming hooks.
type OpCall struct {
	Service   *Service
	TraceID   string
	Component string
	Operation string
	Input     any
	Params    map[string]any
	Stream    bool
	Emit      func(StreamEvent) error
}

type nativeComponent struct {
	decl     DataDecl
	hasUI    bool
	source   string
	handlers map[string]NativeOpFunc
}

func boolPtr(b bool) *bool { return &b }

// builtinComponents returns only domain-agnostic Data Fabric primitives plus
// ScriptBoard's built-in usage collector bridge. Domain-specific components
// (such as token-hub-usage.js) are discovered dynamically via their own data()
// exports, and protocol-specific components (such as OpenAI) are registered by
// their own pluggable ProtocolAdapter.
func (s *Service) builtinComponents() map[string]nativeComponent {
	return map[string]nativeComponent{
		"usage-providers": {
			hasUI:  false,
			source: "builtin",
			decl: DataDecl{
				ID:          "usage-providers",
				Version:     "1.0.0",
				Description: "ScriptBoard 内置 AI 用量与余额数据源（Claude Code / DeepSeek / OpenRouter / Moonshot / SiliconFlow）",
				Operations: map[string]OperationSpec{
					"summary": {
						Kind:         KindSource,
						Description:  "查询所有已配置 AI 供应商余额与用量",
						OutputSchema: "ai.quota.summary.v1",
						Cache:        &CachePolicy{TTLSeconds: 60},
					},
					"provider": {
						Kind:         KindSource,
						Description:  "按供应商 ID 查询单个 AI 供应商用量（如 claude-code, deepseek-balance）",
						OutputSchema: "ai.quota.v1",
						Cache:        &CachePolicy{TTLSeconds: 60},
					},
				},
			},
			handlers: map[string]NativeOpFunc{
				"summary":  opUsageSummary,
				"provider": opUsageProvider,
			},
		},
		"privacy": {
			hasUI:  false,
			source: "builtin",
			decl: DataDecl{
				ID:          "privacy",
				Version:     "1.0.0",
				Description: "通用数据脱敏与敏感字段过滤（纯函数）",
				Operations: map[string]OperationSpec{
					"filter": {
						Kind:         KindTransform,
						Description:  "按声明字段过滤并脱敏 Cookie/Authorization/Token 等敏感信息",
						InputSchema:  "any",
						OutputSchema: "any",
					},
				},
			},
			handlers: map[string]NativeOpFunc{
				"filter": opPrivacyFilter,
			},
		},
		"sink": {
			hasUI:  false,
			source: "builtin",
			decl: DataDecl{
				ID:          "sink",
				Version:     "1.0.0",
				Description: "外部输出适配器（Webhook / 本地文件），需显式写权限",
				Operations: map[string]OperationSpec{
					"webhook": {
						Kind:         KindSink,
						Description:  "将处理结果以 JSON POST 发送至目标 Webhook URL",
						SideEffect:   SideEffectWrite,
						ReadOnly:     boolPtr(false),
						OutputSchema: "sink.webhook.v1",
					},
					"file": {
						Kind:         KindSink,
						Description:  "将处理结果写入数据目录 fabric-out/ 下的本地 JSON 文件",
						SideEffect:   SideEffectWrite,
						ReadOnly:     boolPtr(false),
						OutputSchema: "sink.file.v1",
					},
				},
			},
			handlers: map[string]NativeOpFunc{
				"webhook": opSinkWebhook,
				"file":    opSinkFile,
			},
		},
	}
}

// --- Built-in generic operation implementations ---

func opUsageSummary(ctx context.Context, call *OpCall) (any, error) {
	st := call.Service.storeSettings()
	client := call.Service.httpClient(15 * time.Second)
	var keys map[string]string
	if len(st.Usage) > 0 {
		keys = make(map[string]string, len(st.Usage))
		for id, cfg := range st.Usage {
			if strings.TrimSpace(cfg.Key) != "" {
				keys[id] = cfg.Key
			}
		}
	}
	all := usage.List()
	items := make([]map[string]any, 0, len(all))
	for _, p := range all {
		if p.NeedsKey() && keys[p.ID()] == "" {
			continue
		}
		data, err := usage.Fetch(ctx, p.ID(), usage.Options{
			HTTP: client,
			Key:  keys[p.ID()],
			Now:  call.Service.now(),
		})
		entry := map[string]any{
			"id":       p.ID(),
			"name":     p.Name(),
			"needsKey": p.NeedsKey(),
		}
		if err != nil {
			entry["error"] = cred.RedactText(err.Error())
		} else {
			entry["usage"] = data
		}
		items = append(items, entry)
	}
	return map[string]any{
		"providers": items,
		"count":     len(items),
	}, nil
}

func opUsageProvider(ctx context.Context, call *OpCall) (any, error) {
	id := ""
	if m, ok := call.Input.(map[string]any); ok {
		id = strings.TrimSpace(asString(m["id"]))
		if id == "" {
			id = strings.TrimSpace(asString(m["provider"]))
		}
	}
	if id == "" {
		id = strings.TrimSpace(asString(call.Params["id"]))
	}
	if id == "" {
		return nil, &FabricError{Code: "INVALID_INPUT", Message: "missing provider id", Component: "usage-providers", Operation: "provider"}
	}
	st := call.Service.storeSettings()
	key := ""
	if cfg, ok := st.Usage[id]; ok {
		key = cfg.Key
	}
	data, err := usage.Fetch(ctx, id, usage.Options{
		HTTP: call.Service.httpClient(15 * time.Second),
		Key:  key,
		Now:  call.Service.now(),
	})
	if err != nil {
		return nil, &FabricError{Code: "UPSTREAM_ERROR", Message: cred.RedactText(err.Error()), Component: "usage-providers", Operation: "provider", Retryable: true}
	}
	return map[string]any{
		"provider": id,
		"usage":    data,
	}, nil
}

func opPrivacyFilter(_ context.Context, call *OpCall) (any, error) {
	fields := map[string]bool{
		"cookie":        true,
		"set-cookie":    true,
		"authorization": true,
		"x-api-key":     true,
	}
	if rawFields, ok := call.Params["fields"]; ok {
		if arr, ok := rawFields.([]any); ok && len(arr) > 0 {
			fields = map[string]bool{}
			for _, f := range arr {
				k := strings.ToLower(strings.TrimSpace(asString(f)))
				if k != "" {
					fields[k] = true
				}
			}
		}
	}
	if m, ok := call.Input.(map[string]any); ok {
		if arr, ok := m["fields"].([]any); ok && len(arr) > 0 {
			for _, f := range arr {
				k := strings.ToLower(strings.TrimSpace(asString(f)))
				if k != "" {
					fields[k] = true
				}
			}
		}
	}
	return redactValue(call.Input, fields), nil
}

func redactValue(v any, blocked map[string]bool) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if blocked[strings.ToLower(strings.TrimSpace(k))] {
				continue
			}
			out[k] = redactValue(val, blocked)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = redactValue(item, blocked)
		}
		return out
	case string:
		return cred.RedactText(t)
	default:
		return v
	}
}

func opSinkWebhook(ctx context.Context, call *OpCall) (any, error) {
	if call.Service.isOffline() {
		return nil, &FabricError{Code: "OFFLINE", Message: "offline mode is enabled", Component: "sink", Operation: "webhook"}
	}
	targetURL := firstNonEmpty(asString(call.Params["url"]), extractStringField(call.Input, "url"))
	if targetURL == "" {
		return nil, &FabricError{Code: "INVALID_INPUT", Message: "sink.webhook requires url", Component: "sink", Operation: "webhook"}
	}
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		return nil, &FabricError{Code: "INVALID_URL", Message: "sink.webhook only allows http/https URLs", Component: "sink", Operation: "webhook"}
	}
	body, err := json.Marshal(call.Input)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SB-Trace-Id", call.TraceID)
	resp, err := call.Service.httpClient(15 * time.Second).Do(req)
	if err != nil {
		return nil, &FabricError{Code: "WEBHOOK_ERROR", Message: cred.RedactText(err.Error()), Component: "sink", Operation: "webhook", Retryable: true}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return map[string]any{
		"delivered": resp.StatusCode >= 200 && resp.StatusCode < 300,
		"status":    resp.StatusCode,
	}, nil
}

func opSinkFile(_ context.Context, call *OpCall) (any, error) {
	if strings.TrimSpace(call.Service.dataDir) == "" {
		return nil, &FabricError{Code: "NO_DATADIR", Message: "dataDir is not configured", Component: "sink", Operation: "file"}
	}
	filename := firstNonEmpty(asString(call.Params["filename"]), extractStringField(call.Input, "filename"), call.TraceID+".json")
	filename = filepath.Base(strings.TrimSpace(filename))
	if filename == "" || filename == "." || filename == ".." {
		return nil, &FabricError{Code: "INVALID_FILENAME", Message: "invalid filename", Component: "sink", Operation: "file"}
	}
	outDir := filepath.Join(call.Service.dataDir, "fabric-out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(call.Input, "", "  ")
	if err != nil {
		return nil, err
	}
	fullPath := filepath.Join(outDir, filename)
	if err := os.WriteFile(fullPath, raw, 0o600); err != nil {
		return nil, err
	}
	PruneOutputDir(call.Service.dataDir)
	return map[string]any{
		"written": true,
		"file":    filename,
		"bytes":   len(raw),
	}, nil
}

const (
	fabricOutMaxBytes = 64 << 20
	fabricOutMaxAge   = 14 * 24 * time.Hour
)

// PruneOutputDir removes expired (>14d) files and trims oldest files in
// <dataDir>/fabric-out/ so total size stays within 64 MiB.
func PruneOutputDir(dataDir string) {
	if strings.TrimSpace(dataDir) == "" {
		return
	}
	outDir := filepath.Join(dataDir, "fabric-out")
	entries, err := os.ReadDir(outDir)
	if err != nil {
		return
	}
	type item struct {
		path string
		size int64
		mod  time.Time
	}
	now := time.Now()
	var items []item
	var total int64
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(outDir, e.Name())
		if now.Sub(fi.ModTime()) > fabricOutMaxAge {
			_ = os.Remove(p)
			continue
		}
		items = append(items, item{path: p, size: fi.Size(), mod: fi.ModTime()})
		total += fi.Size()
	}
	if total <= fabricOutMaxBytes {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.Before(items[j].mod) })
	for _, it := range items {
		if total <= fabricOutMaxBytes {
			break
		}
		if os.Remove(it.path) == nil {
			total -= it.size
		}
	}
}

// --- shared conversion helpers ---

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func extractStringField(v any, key string) string {
	if m, ok := v.(map[string]any); ok {
		return strings.TrimSpace(asString(m[key]))
	}
	return ""
}

func asFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case json.Number:
		f, _ := t.Float64()
		return f
	}
	return 0
}

func firstFloat(m map[string]any, keys ...string) float64 {
	v, _ := firstFloatOK(m, keys...)
	return v
}

func firstFloatOK(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if raw, exists := m[k]; exists && raw != nil {
			switch raw.(type) {
			case float64, float32, int, int64, json.Number:
				return asFloat(raw), true
			}
		}
	}
	return 0, false
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func originOfURL(raw string) string {
	raw = strings.TrimSpace(raw)
	idx := strings.Index(raw, "://")
	if idx < 0 {
		return raw
	}
	rest := raw[idx+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		return raw[:idx+3+slash]
	}
	return raw
}
