package engine

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCustomSourceCacheIdentity(t *testing.T) {
	source := Source{Fetch: "load", Args: map[string]any{"token": "{token}"}}
	request := source.Request(time.Now(), map[string]string{"token": "private", "city": "Paris"})
	request.ScriptID = "first"
	key := request.CacheKey()
	if strings.Contains(key, "private") {
		t.Fatal("cache key exposes a source argument")
	}
	request.ScriptID = "second"
	if request.CacheKey() == key {
		t.Fatal("scripts share a cache key")
	}
	other := source.Request(time.Now(), map[string]string{"token": "private", "city": "London"})
	other.ScriptID = "first"
	if other.CacheKey() == key {
		t.Fatal("source context variables were ignored")
	}
}

func TestTriggerLockKeyIsolation(t *testing.T) {
	a1, _ := ParseTriggerAction("fabric:self/setProperty", map[string]any{"targetDid": "L1", "propName": "on", "propValue": "false"}, nil)
	a2, _ := ParseTriggerAction("fabric:self/setProperty", map[string]any{"targetDid": "L2", "propName": "on", "propValue": "false"}, nil)
	if a1.LockKey() == a2.LockKey() {
		t.Fatalf("different devices share lock key: %s", a1.LockKey())
	}
	s1, _ := ParseTriggerAction("fabric:self/runScene", map[string]any{"sceneId": "S1"}, nil)
	s2, _ := ParseTriggerAction("fabric:self/runScene", map[string]any{"sceneId": "S2"}, nil)
	if s1.LockKey() == s2.LockKey() {
		t.Fatal("different scenes share lock key")
	}
}

type memTestCache struct {
	mu sync.Mutex
	m  map[string]CachedBody
}

func (c *memTestCache) Get(k string) (CachedBody, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[k]
	return v, ok
}
func (c *memTestCache) Put(k string, b []byte, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]CachedBody{}
	}
	c.m[k] = CachedBody{Body: b, At: at}
}
func (c *memTestCache) History(k string, n int) []CachedBody { return nil }

func TestForceOnlyRefreshesOnlyNamedSource(t *testing.T) {
	var hitsA, hitsB atomic.Int32
	now := time.Now()
	reqs := map[string]Request{
		"auth":  {CustomFetch: &CustomSource{Fetch: "fa", Args: map[string]any{}}, ScriptID: "s"},
		"props": {CustomFetch: &CustomSource{Fetch: "fb", Args: map[string]any{"did": "1"}}, ScriptID: "s"},
	}
	cache := &memTestCache{}
	opt := FetchOptions{
		TTL: 60 * time.Second, Cache: cache,
		CustomFetcher: func(ctx context.Context, fn string, args map[string]any) ([]byte, error) {
			if fn == "fa" {
				hitsA.Add(1)
			} else {
				hitsB.Add(1)
			}
			return json.Marshal(map[string]any{"n": 1})
		},
	}
	FetchRequests(context.Background(), nil, reqs, now, opt)
	if hitsA.Load() != 1 || hitsB.Load() != 1 {
		t.Fatalf("initial fetch counts: a=%d b=%d", hitsA.Load(), hitsB.Load())
	}
	opt.ForceOnly = map[string]bool{"props": true}
	FetchRequests(context.Background(), nil, reqs, now, opt)
	if hitsA.Load() != 1 {
		t.Fatalf("auth was re-fetched despite ForceOnly: hits=%d", hitsA.Load())
	}
	if hitsB.Load() != 2 {
		t.Fatalf("props was not refreshed: hits=%d", hitsB.Load())
	}
}
