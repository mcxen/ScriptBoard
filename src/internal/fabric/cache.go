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

const fabricMemCacheLimit = 512

// DataCache wraps ScriptBoard's cache.Store with TTL validation, secret-safe
// cache keys, and single-flight deduplication across concurrent callers.
type DataCache struct {
	store *cache.Store
	now   func() time.Time

	mu            sync.Mutex
	mem           map[string]cachedValue
	memOrder      []string
	clearedPrefix map[string]time.Time
	inflight      map[string]*inflightCall
}

type cachedValue struct {
	Data      any             `json:"data"`
	Raw       json.RawMessage `json:"-"`
	FetchedAt time.Time       `json:"fetchedAt"`
}

func (c *DataCache) putMemLocked(key string, val cachedValue) {
	if c.mem == nil {
		c.mem = map[string]cachedValue{}
	}
	if _, exists := c.mem[key]; exists {
		for i, k := range c.memOrder {
			if k == key {
				copy(c.memOrder[i:], c.memOrder[i+1:])
				c.memOrder[len(c.memOrder)-1] = key
				break
			}
		}
	} else {
		if len(c.memOrder) >= fabricMemCacheLimit {
			ev := c.memOrder[0]
			copy(c.memOrder, c.memOrder[1:])
			c.memOrder = c.memOrder[:len(c.memOrder)-1]
			delete(c.mem, ev)
		}
		c.memOrder = append(c.memOrder, key)
	}
	c.mem[key] = val
}

func (c *DataCache) deleteMemLocked(key string) {
	if _, exists := c.mem[key]; !exists {
		return
	}
	delete(c.mem, key)
	for i, k := range c.memOrder {
		if k == key {
			copy(c.memOrder[i:], c.memOrder[i+1:])
			c.memOrder = c.memOrder[:len(c.memOrder)-1]
			break
		}
	}
}

func decodeRawOrClone(e cachedValue) any {
	if len(e.Raw) > 0 {
		var out any
		if json.Unmarshal(e.Raw, &out) == nil {
			return out
		}
	}
	return deepCloneJSON(e.Data)
}

// NewDataCache creates a DataCache backed by an optional persistent cache.Store.
func NewDataCache(st *cache.Store, now func() time.Time) *DataCache {
	if now == nil {
		now = time.Now
	}
	return &DataCache{
		store:         st,
		now:           now,
		mem:           map[string]cachedValue{},
		clearedPrefix: map[string]time.Time{},
		inflight:      map[string]*inflightCall{},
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
			return decodeRawOrClone(e), e.FetchedAt, true
		}
		return nil, e.FetchedAt, false
	}
	c.mu.Unlock()

	if c.store == nil {
		return nil, time.Time{}, false
	}
	entry, ok := c.store.Get(key)
	if !ok || c.isCleared(key, entry.At) || now.Sub(entry.At) >= ttl {
		return nil, entry.At, false
	}
	var decoded any
	if err := json.Unmarshal(entry.Body, &decoded); err != nil {
		return nil, time.Time{}, false
	}
	rawCopy := append(json.RawMessage(nil), entry.Body...)
	c.mu.Lock()
	c.putMemLocked(key, cachedValue{Data: decoded, Raw: rawCopy, FetchedAt: entry.At})
	c.mu.Unlock()
	return decodeRawOrClone(cachedValue{Data: decoded, Raw: rawCopy}), entry.At, true
}

// Put stores data in memory and persists it into cache.Store (with history).
func (c *DataCache) Put(key string, data any, at time.Time) {
	if c == nil {
		return
	}
	if at.IsZero() {
		at = c.now()
	}
	raw, marshalErr := json.Marshal(data)
	var cloned any
	if marshalErr == nil {
		_ = json.Unmarshal(raw, &cloned)
	} else {
		cloned = deepCloneJSON(data)
	}
	c.mu.Lock()
	c.putMemLocked(key, cachedValue{Data: cloned, Raw: raw, FetchedAt: at})
	c.mu.Unlock()

	if c.store != nil && marshalErr == nil && len(raw) <= cache.MaxBodyBytes {
		_ = c.store.Put(key, raw, at)
	}
}

// Peek returns a cached value even when stale (TTL expired), without invoking
// any upstream handler. Returns ok=false when no entry exists.
func (c *DataCache) Peek(key string, ttl time.Duration) (data any, fetchedAt time.Time, stale bool, ok bool) {
	return c.peek(key, ttl, true)
}

// PeekReadOnly behaves like Peek without deep-cloning the stored value.
// Callers must treat the returned data as immutable.
func (c *DataCache) PeekReadOnly(key string, ttl time.Duration) (data any, fetchedAt time.Time, stale bool, ok bool) {
	return c.peek(key, ttl, false)
}

func (c *DataCache) peek(key string, ttl time.Duration, clone bool) (data any, fetchedAt time.Time, stale bool, ok bool) {
	if c == nil {
		return nil, time.Time{}, false, false
	}
	now := c.now()
	c.mu.Lock()
	if e, hit := c.mem[key]; hit {
		c.mu.Unlock()
		isStale := ttl > 0 && now.Sub(e.FetchedAt) >= ttl
		if clone {
			return decodeRawOrClone(e), e.FetchedAt, isStale, true
		}
		return e.Data, e.FetchedAt, isStale, true
	}
	c.mu.Unlock()

	if c.store == nil {
		return nil, time.Time{}, false, false
	}
	entry, hit := c.store.Get(key)
	if !hit || c.isCleared(key, entry.At) {
		return nil, time.Time{}, false, false
	}
	var decoded any
	if err := json.Unmarshal(entry.Body, &decoded); err != nil {
		return nil, time.Time{}, false, false
	}
	rawCopy := append(json.RawMessage(nil), entry.Body...)
	c.mu.Lock()
	c.putMemLocked(key, cachedValue{Data: decoded, Raw: rawCopy, FetchedAt: entry.At})
	c.mu.Unlock()
	isStale := ttl > 0 && now.Sub(entry.At) >= ttl
	if clone {
		return decodeRawOrClone(cachedValue{Data: decoded, Raw: rawCopy}), entry.At, isStale, true
	}
	return decoded, entry.At, isStale, true
}

// LatestByPrefix returns the most recently stored in-memory cached entry whose
// key begins with prefix (e.g. "fabric:open-slum:snapshot:").
func (c *DataCache) LatestByPrefix(prefix string, ttl time.Duration) (data any, fetchedAt time.Time, stale bool, ok bool) {
	return c.latestByPrefix(prefix, ttl, true)
}

// LatestByPrefixReadOnly behaves like LatestByPrefix without deep-cloning the
// stored value. Callers must treat the returned data as immutable.
func (c *DataCache) LatestByPrefixReadOnly(prefix string, ttl time.Duration) (data any, fetchedAt time.Time, stale bool, ok bool) {
	return c.latestByPrefix(prefix, ttl, false)
}

func (c *DataCache) latestByPrefix(prefix string, ttl time.Duration, clone bool) (data any, fetchedAt time.Time, stale bool, ok bool) {
	if c == nil || prefix == "" {
		return nil, time.Time{}, false, false
	}
	now := c.now()
	c.mu.Lock()
	var best cachedValue
	var found bool
	for k, e := range c.mem {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		if !found || e.FetchedAt.After(best.FetchedAt) {
			best = e
			found = true
		}
	}
	c.mu.Unlock()
	if !found {
		return nil, time.Time{}, false, false
	}
	isStale := ttl > 0 && now.Sub(best.FetchedAt) >= ttl
	if clone {
		return decodeRawOrClone(best), best.FetchedAt, isStale, true
	}
	return best.Data, best.FetchedAt, isStale, true
}

// DeletePrefix removes all in-memory and on-disk cache entries matching prefix,
// marks the prefix as cleared so any older entries are ignored, and returns
// how many entries were cleared.
func (c *DataCache) DeletePrefix(prefix string) int {
	if c == nil || prefix == "" {
		return 0
	}
	c.mu.Lock()
	if c.clearedPrefix == nil {
		c.clearedPrefix = map[string]time.Time{}
	}
	c.clearedPrefix[prefix] = c.now()
	var drop []string
	for k := range c.mem {
		if strings.HasPrefix(k, prefix) {
			drop = append(drop, k)
		}
	}
	for _, k := range drop {
		c.deleteMemLocked(k)
	}
	removed := len(drop)
	st := c.store
	c.mu.Unlock()
	if st != nil {
		diskRemoved := st.ForgetPrefix(prefix)
		if diskRemoved > removed {
			removed = diskRemoved
		}
	}
	return removed
}

func (c *DataCache) isCleared(key string, at time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for prefix, clearedAt := range c.clearedPrefix {
		if strings.HasPrefix(key, prefix) && !at.After(clearedAt) {
			return true
		}
	}
	return false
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
