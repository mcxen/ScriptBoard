package fabric

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/cache"
)

type inflightCall struct {
	done chan struct{}
	val  any
	at   time.Time
	err  error
}

// DataCache wraps ScriptBoard's cache.Store with TTL validation, secret-safe
// cache keys, and single-flight deduplication across concurrent callers.
type DataCache struct {
	store *cache.Store
	now   func() time.Time

	mu       sync.Mutex
	mem      map[string]cachedValue
	inflight map[string]*inflightCall
}

type cachedValue struct {
	Data      any       `json:"data"`
	FetchedAt time.Time `json:"fetchedAt"`
}

// NewDataCache creates a DataCache backed by an optional persistent cache.Store.
func NewDataCache(st *cache.Store, now func() time.Time) *DataCache {
	if now == nil {
		now = time.Now
	}
	return &DataCache{
		store:    st,
		now:      now,
		mem:      map[string]cachedValue{},
		inflight: map[string]*inflightCall{},
	}
}

// BuildKey produces a deterministic, secret-safe cache key for an operation call.
func BuildKey(component, operation, version string, input any) string {
	sanitized := stripSensitiveKeys(input)
	raw, _ := json.Marshal(sanitized)
	sum := sha256.Sum256(raw)
	return "fabric:" + component + ":" + operation + ":" + MajorVersion(version) + ":" + hex.EncodeToString(sum[:12])
}

// Get returns a fresh cached value when within ttl.
func (c *DataCache) Get(key string, ttl time.Duration) (any, time.Time, bool) {
	if c == nil || ttl <= 0 {
		return nil, time.Time{}, false
	}
	now := c.now()
	c.mu.Lock()
	if e, ok := c.mem[key]; ok {
		c.mu.Unlock()
		if now.Sub(e.FetchedAt) < ttl {
			return deepCloneJSON(e.Data), e.FetchedAt, true
		}
		return nil, e.FetchedAt, false
	}
	c.mu.Unlock()

	if c.store == nil {
		return nil, time.Time{}, false
	}
	entry, ok := c.store.Get(key)
	if !ok || now.Sub(entry.At) >= ttl {
		return nil, entry.At, false
	}
	var decoded any
	if err := json.Unmarshal(entry.Body, &decoded); err != nil {
		return nil, time.Time{}, false
	}
	c.mu.Lock()
	c.mem[key] = cachedValue{Data: decoded, FetchedAt: entry.At}
	c.mu.Unlock()
	return deepCloneJSON(decoded), entry.At, true
}

// Put stores data in memory and persists it into cache.Store (with history).
func (c *DataCache) Put(key string, data any, at time.Time) {
	if c == nil {
		return
	}
	if at.IsZero() {
		at = c.now()
	}
	cloned := deepCloneJSON(data)
	c.mu.Lock()
	if len(c.mem) >= 512 {
		c.mem = map[string]cachedValue{}
	}
	c.mem[key] = cachedValue{Data: cloned, FetchedAt: at}
	c.mu.Unlock()

	if c.store != nil {
		if raw, err := json.Marshal(cloned); err == nil && len(raw) <= cache.MaxBodyBytes {
			_ = c.store.Put(key, raw, at)
		}
	}
}

// Do executes fn with TTL caching and single-flight deduplication.
func (c *DataCache) Do(key string, ttl time.Duration, bypass bool, fn func() (any, error)) (val any, fetchedAt time.Time, cached bool, err error) {
	if !bypass && ttl > 0 {
		if v, at, ok := c.Get(key, ttl); ok {
			return v, at, true, nil
		}
	}
	if c == nil {
		v, err := fn()
		return v, time.Now(), false, err
	}

	c.mu.Lock()
	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-call.done
		return deepCloneJSON(call.val), call.at, call.err == nil, call.err
	}
	call := &inflightCall{done: make(chan struct{})}
	c.inflight[key] = call
	c.mu.Unlock()

	v, runErr := fn()
	at := c.now()
	if runErr == nil && ttl > 0 {
		c.Put(key, v, at)
	}
	call.val = v
	call.at = at
	call.err = runErr
	close(call.done)

	c.mu.Lock()
	delete(c.inflight, key)
	c.mu.Unlock()
	return v, at, false, runErr
}

func stripSensitiveKeys(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				continue
			}
			out[k] = stripSensitiveKeys(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = stripSensitiveKeys(item)
		}
		return out
	default:
		return v
	}
}

func isSensitiveKey(k string) bool {
	low := strings.ToLower(strings.TrimSpace(k))
	for _, sub := range []string{"cookie", "authorization", "apikey", "api_key", "token", "secret", "password", "passwd", "bearer"} {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

func deepCloneJSON(v any) any {
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return v
	}
	return out
}
