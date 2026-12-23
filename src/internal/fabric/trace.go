package fabric

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/cred"
)

const (
	maxTraceMemory = 200
	maxTraceBytes  = 512 << 10
)

// TraceRecord captures sanitized end-to-end observability for one Data Fabric
// call. Request bodies, cookies, and authentication headers are never stored.
type TraceRecord struct {
	TraceID    string      `json:"traceId"`
	Kind       string      `json:"kind"` // data | pipeline | openai
	Target     string      `json:"target"`
	Caller     string      `json:"caller,omitempty"`
	StartedAt  string      `json:"startedAt"`
	LatencyMs  int64       `json:"latencyMs"`
	Cached     bool        `json:"cached,omitempty"`
	Status     string      `json:"status"` // ok | error
	ErrorCode  string      `json:"errorCode,omitempty"`
	Error      string      `json:"error,omitempty"`
	RouteModel string      `json:"routeModel,omitempty"`
	Steps      []StepTrace `json:"steps,omitempty"`
}

// TraceStore keeps a bounded in-memory ring and optional sanitized JSONL file.
type TraceStore struct {
	mu      sync.RWMutex
	path    string
	records []TraceRecord
}

// NewTraceStore creates a TraceStore optionally persisted in dir/fabric-traces.jsonl.
func NewTraceStore(dir string) *TraceStore {
	var p string
	if strings.TrimSpace(dir) != "" {
		p = filepath.Join(dir, "fabric-traces.jsonl")
	}
	return &TraceStore{path: p}
}

// Record sanitizes and appends a TraceRecord.
func (t *TraceStore) Record(rec TraceRecord) {
	if t == nil {
		return
	}
	rec.Error = sanitizeTraceMessage(rec.Error)
	if len(rec.Steps) > 0 {
		steps := make([]StepTrace, len(rec.Steps))
		for i, st := range rec.Steps {
			st.Error = sanitizeTraceMessage(st.Error)
			steps[i] = st
		}
		rec.Steps = steps
	}

	t.mu.Lock()
	t.records = append(t.records, rec)
	if len(t.records) > maxTraceMemory {
		t.records = append([]TraceRecord(nil), t.records[len(t.records)-maxTraceMemory:]...)
	}
	path := t.path
	t.mu.Unlock()

	if path == "" {
		return
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return
	}
	line = append(line, '\n')
	t.appendJSONL(path, line)
}

func (t *TraceStore) appendJSONL(path string, line []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() > maxTraceBytes {
		_ = os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_, _ = f.Write(line)
	_ = f.Close()
}

// List returns the most recent traces (newest first), up to limit.
func (t *TraceStore) List(limit int) []TraceRecord {
	if t == nil {
		return nil
	}
	if limit <= 0 || limit > maxTraceMemory {
		limit = 50
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	n := len(t.records)
	if n == 0 {
		return nil
	}
	if limit > n {
		limit = n
	}
	out := make([]TraceRecord, 0, limit)
	for i := n - 1; i >= n-limit; i-- {
		out = append(out, t.records[i])
	}
	return out
}

func sanitizeTraceMessage(msg string) string {
	if msg == "" {
		return ""
	}
	msg = cred.RedactText(msg)
	if len(msg) > 400 {
		msg = msg[:400] + "…"
	}
	return msg
}

// ModelHealth summarizes rolling latency and error rate for one model/provider.
type ModelHealth struct {
	Model         string  `json:"model"`
	Requests      int64   `json:"requests"`
	Errors        int64   `json:"errors"`
	ErrorRate     float64 `json:"errorRate"`
	AvgLatencyMs  float64 `json:"avgLatencyMs"`
	ConsecutiveEr int     `json:"consecutiveErrors"`
	LastErrorAt   int64   `json:"lastErrorAt,omitempty"`
}

// HealthTracker records rolling latency and error rates per model so
// model-router.choose can avoid degraded or failing models.
type HealthTracker struct {
	mu    sync.RWMutex
	stats map[string]*ModelHealth
}

// NewHealthTracker creates an empty HealthTracker.
func NewHealthTracker() *HealthTracker {
	return &HealthTracker{stats: map[string]*ModelHealth{}}
}

// Observe records the outcome of one model invocation.
func (h *HealthTracker) Observe(model string, latency time.Duration, failed bool) {
	if h == nil || strings.TrimSpace(model) == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	st := h.stats[model]
	if st == nil {
		st = &ModelHealth{Model: model}
		h.stats[model] = st
	}
	st.Requests++
	ms := float64(latency.Milliseconds())
	if st.Requests == 1 {
		st.AvgLatencyMs = ms
	} else {
		st.AvgLatencyMs = st.AvgLatencyMs*0.7 + ms*0.3
	}
	if failed {
		st.Errors++
		st.ConsecutiveEr++
		st.LastErrorAt = time.Now().UnixMilli()
	} else {
		st.ConsecutiveEr = 0
	}
	if st.Requests > 0 {
		st.ErrorRate = float64(st.Errors) / float64(st.Requests)
	}
}

// Snapshot returns a copy of all tracked model health records.
func (h *HealthTracker) Snapshot() map[string]ModelHealth {
	if h == nil {
		return map[string]ModelHealth{}
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]ModelHealth, len(h.stats))
	for k, v := range h.stats {
		out[k] = *v
	}
	return out
}
