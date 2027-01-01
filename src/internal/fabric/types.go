// Package fabric implements ScriptBoard's Local Data Fabric & Routing Gateway
// (SB Data Fabric). Components declare structured data capabilities via data()
// decoupled from UI meta(), are indexed by stable component ID + operation +
// version, composed via YAML/JSON pipelines, and exposed over /v1/data,
// /v1/pipelines, and OpenAI-compatible /v1/models & /v1/chat/completions.
package fabric

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"scriptboard/src/internal/cred"
)

const (
	KindSource    = "source"
	KindTransform = "transform"
	KindRouter    = "router"
	KindSink      = "sink"
	KindAdapter   = "adapter"

	ModeDataOnly = "data-only"
	ModeHybrid   = "hybrid"

	SideEffectRead  = "read"
	SideEffectWrite = "write"

	StreamEventDelta = "delta"
	StreamEventDone  = "done"
	StreamEventError = "error"
)

// ValidKind reports whether kind is one of the five SB Data Fabric operation kinds.
func ValidKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case KindSource, KindTransform, KindRouter, KindSink, KindAdapter:
		return true
	default:
		return false
	}
}

// CachePolicy configures TTL caching for an operation.
type CachePolicy struct {
	TTLSeconds int `json:"ttlSeconds,omitempty"`
}

// TTL returns the cache duration, or 0 when caching is disabled.
func (c *CachePolicy) TTL() time.Duration {
	if c == nil || c.TTLSeconds <= 0 {
		return 0
	}
	return time.Duration(c.TTLSeconds) * time.Second
}

// InspectMetric projects one scalar metric from an operation's output payload
// into the host's Data Fabric middle-stage KPI bar.
type InspectMetric struct {
	Label  string `json:"label"`
	Path   string `json:"path"`
	Format string `json:"format,omitempty"` // number | percent | relative | bytes | text
	Unit   string `json:"unit,omitempty"`
	Tone   string `json:"tone,omitempty"` // default | success | warning | danger | accent
}

// InspectColumn defines one column in the Data Fabric table view.
type InspectColumn struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

// InspectItems projects an array field inside an operation's output payload
// into filterable list rows and table rows without requiring component UI code.
type InspectItems struct {
	Path     string            `json:"path"`
	Title    string            `json:"title,omitempty"`
	Subtitle string            `json:"subtitle,omitempty"`
	Badge    string            `json:"badge,omitempty"`
	Value    string            `json:"value,omitempty"`
	Meta     string            `json:"meta,omitempty"`
	ToneMap  map[string]string `json:"toneMap,omitempty"`
	Columns  []InspectColumn   `json:"columns,omitempty"`
}

// InspectSpec lets any data-capable component declaratively customize how its
// cached/live output is summarized and filtered in ScriptBoard's Data Fabric
// stage, without writing any UI rendering code.
type InspectSpec struct {
	DefaultView  string          `json:"defaultView,omitempty"` // items | table | json
	Metrics      []InspectMetric `json:"metrics,omitempty"`
	Items        *InspectItems   `json:"items,omitempty"`
	FilterFields []string        `json:"filterFields,omitempty"`
}

// OperationSpec describes one data operation exported by a component.
type OperationSpec struct {
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
	InputSchema string `json:"inputSchema,omitempty"`
	// InputFields optionally describes named input fields rendered as a form in
	// the host's Data Detail page so users can pass per-run values explicitly.
	InputFields    []InputFieldSpec `json:"inputFields,omitempty"`
	OutputSchema   string           `json:"outputSchema,omitempty"`
	Cache          *CachePolicy     `json:"cache,omitempty"`
	TimeoutSeconds int              `json:"timeoutSeconds,omitempty"`
	Streaming      bool             `json:"streaming,omitempty"`
	ReadOnly       *bool            `json:"readOnly,omitempty"`
	SideEffect     string           `json:"sideEffect,omitempty"`
	Credentials    []string         `json:"credentials,omitempty"`
	Permissions    []string         `json:"permissions,omitempty"`
	Inspect        *InspectSpec     `json:"inspect,omitempty"`
}

// InputFieldSpec describes one editable form field for a Data Fabric operation.
type InputFieldSpec struct {
	Key         string   `json:"key"`
	Label       string   `json:"label,omitempty"`
	Type        string   `json:"type,omitempty"` // string | number | boolean | password
	Default     string   `json:"default,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Options     []string `json:"options,omitempty"`
}

// IsWrite reports whether the operation performs external side effects / writes
// and therefore requires explicit write authorization.
// source, transform, and router default to read-only unless they explicitly
// declare sideEffect="write" or readOnly=false. sink defaults to write.
func (o OperationSpec) IsWrite() bool {
	if strings.EqualFold(strings.TrimSpace(o.SideEffect), SideEffectWrite) {
		return true
	}
	if o.ReadOnly != nil {
		return !*o.ReadOnly
	}
	return strings.EqualFold(strings.TrimSpace(o.Kind), KindSink)
}

// Timeout returns the operation's configured timeout or a safe kind-based default.
func (o OperationSpec) Timeout() time.Duration {
	if o.TimeoutSeconds > 0 {
		return time.Duration(o.TimeoutSeconds) * time.Second
	}
	switch strings.ToLower(strings.TrimSpace(o.Kind)) {
	case KindTransform, KindRouter:
		return 3 * time.Second
	case KindAdapter:
		if o.Streaming {
			return 5 * time.Minute
		}
		return 2 * time.Minute
	case KindSink:
		return 30 * time.Second
	default:
		return 15 * time.Second
	}
}

// DataDecl is the structured capability declaration returned by a component's
// exported data() function (decoupled from UI meta()).
type DataDecl struct {
	ID          string                   `json:"id"`
	Version     string                   `json:"version,omitempty"`
	Mode        string                   `json:"mode,omitempty"` // "" | "data-only" | "hybrid"
	Description string                   `json:"description,omitempty"`
	Credentials []cred.Spec              `json:"credentials,omitempty"`
	Permissions []string                 `json:"permissions,omitempty"`
	Operations  map[string]OperationSpec `json:"operations"`
}

// IsDataOnly reports whether a component operates purely as a Data Fabric
// component with no visual card/menubar surface.
func (d *DataDecl) IsDataOnly(hasUI bool) bool {
	if d == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(d.Mode), ModeDataOnly) {
		return true
	}
	return !hasUI
}

// MajorVersion returns the canonical major version tag (e.g. "v1" for "1.0.0").
func MajorVersion(version string) string {
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if v == "" {
		return "v1"
	}
	if dot := strings.IndexByte(v, '.'); dot > 0 {
		v = v[:dot]
	}
	if v == "" {
		return "v1"
	}
	return "v" + v
}

// CanonicalRef builds the stable identifier "<component>.<operation>.<vMajor>".
func CanonicalRef(component, operation, version string) string {
	return component + "." + operation + "." + MajorVersion(version)
}

// SplitOperationVersion splits an operation name that may include a major
// version suffix (e.g. "quota.v1" -> "quota", "v1").
func SplitOperationVersion(op string) (name, version string) {
	op = strings.TrimSpace(op)
	idx := strings.LastIndexByte(op, '.')
	if idx > 0 && idx+2 <= len(op) && (op[idx+1] == 'v' || op[idx+1] == 'V') {
		allDigits := true
		for i := idx + 2; i < len(op); i++ {
			if op[i] < '0' || op[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return op[:idx], "v" + op[idx+2:]
		}
	}
	return op, ""
}

// Envelope is the unified response format for /v1/data and /v1/pipelines.
type Envelope struct {
	Data  any          `json:"data"`
	Meta  EnvelopeMeta `json:"meta"`
	Error *FabricError `json:"error"`
}

// EnvelopeMeta describes provenance, schema, caching, latency, and tracing.
type EnvelopeMeta struct {
	Component string      `json:"component,omitempty"`
	Operation string      `json:"operation,omitempty"`
	Pipeline  string      `json:"pipeline,omitempty"`
	Ref       string      `json:"ref,omitempty"`
	Version   string      `json:"version,omitempty"`
	Schema    string      `json:"schema,omitempty"`
	Cached    bool        `json:"cached"`
	Stale     bool        `json:"stale,omitempty"`
	FetchedAt string      `json:"fetchedAt,omitempty"`
	LatencyMs int64       `json:"latencyMs,omitempty"`
	TraceID   string      `json:"traceId"`
	Steps     []StepTrace `json:"steps,omitempty"`
}

// FabricError is the structured error returned inside Envelope.Error or StreamEvent.Error.
type FabricError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Component string `json:"component,omitempty"`
	Operation string `json:"operation,omitempty"`
	Step      string `json:"step,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
}

func (e *FabricError) Error() string {
	if e == nil {
		return ""
	}
	if e.Step != "" {
		return fmt.Sprintf("%s (step %s): %s", e.Code, e.Step, e.Message)
	}
	if e.Component != "" && e.Operation != "" {
		return fmt.Sprintf("%s (%s.%s): %s", e.Code, e.Component, e.Operation, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// StepTrace records sanitized timing and status for one pipeline step.
type StepTrace struct {
	Step      string `json:"step"`
	Use       string `json:"use"`
	Status    string `json:"status"` // ok | skipped | cached | fallback | error
	Cached    bool   `json:"cached,omitempty"`
	LatencyMs int64  `json:"latencyMs"`
	ErrorCode string `json:"errorCode,omitempty"`
	Error     string `json:"error,omitempty"`
}

// StreamEvent is the unified streaming frame emitted by pipeline and adapter streams.
type StreamEvent struct {
	Event   string       `json:"event"` // delta | done | error
	TraceID string       `json:"traceId,omitempty"`
	Data    any          `json:"data,omitempty"`
	Error   *FabricError `json:"error,omitempty"`
}

// OperationSummary describes one discoverable operation in GET /v1/data.
type OperationSummary struct {
	Name           string           `json:"name"`
	Ref            string           `json:"ref"`
	Kind           string           `json:"kind"`
	Description    string           `json:"description,omitempty"`
	InputSchema    string           `json:"inputSchema,omitempty"`
	InputFields    []InputFieldSpec `json:"inputFields,omitempty"`
	OutputSchema   string           `json:"outputSchema,omitempty"`
	Cache          *CachePolicy     `json:"cache,omitempty"`
	Streaming      bool             `json:"streaming,omitempty"`
	Write          bool             `json:"write,omitempty"`
	TimeoutSeconds int              `json:"timeoutSeconds,omitempty"`
	Inspect        *InspectSpec     `json:"inspect,omitempty"`
}

// ComponentSummary describes one discoverable component in GET /v1/data.
type ComponentSummary struct {
	ID          string             `json:"id"`
	Version     string             `json:"version"`
	Mode        string             `json:"mode,omitempty"`
	Source      string             `json:"source"` // builtin | script | bar | plugin
	HasUI       bool               `json:"hasUI"`
	Description string             `json:"description,omitempty"`
	Operations  []OperationSummary `json:"operations"`
}

// CatalogData is the payload returned by GET /v1/data.
type CatalogData struct {
	Components []ComponentSummary `json:"components"`
	Pipelines  []string           `json:"pipelines"`
	Adapters   []AdapterSummary   `json:"adapters,omitempty"`
}

type credSpecAlias = cred.Spec

// NewKey generates a Data Fabric API key ("sbfk-" + 40 hex chars).
func NewKey() string {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("sbfk-%040x", time.Now().UnixNano())
	}
	return "sbfk-" + hex.EncodeToString(raw)
}

// NewTraceID generates a unique trace identifier ("sbf-" + 16 hex chars).
func NewTraceID() string {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("sbf-%016x", time.Now().UnixNano())
	}
	return "sbf-" + hex.EncodeToString(raw)
}
