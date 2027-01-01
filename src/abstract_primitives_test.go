package main

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

type memKVBackend struct{ m map[string]string }

func (m *memKVBackend) Get(id, k string) (string, bool) {
	v, ok := m.m[id+"|"+k]
	return v, ok
}
func (m *memKVBackend) Set(id, k, v string) error {
	if m.m == nil {
		m.m = map[string]string{}
	}
	m.m[id+"|"+k] = v
	return nil
}
func (m *memKVBackend) Delete(id, k string) error { delete(m.m, id+"|"+k); return nil }

func TestAbstractionCustomSourceAndSecureKV(t *testing.T) {
	mem := &memKVBackend{}
	engine.SetDefaultStorageBackend(mem)
	defer engine.SetDefaultStorageBackend(nil)

	// 1. Vault storage encrypts and namespaces keys
	vs, err := engine.NewVaultStorage(t.TempDir(), cred.NewMemoryBackend())
	if err != nil {
		t.Fatal(err)
	}
	_ = vs.Set("scriptA", "token", "super-secret-value-123")
	if got, ok := vs.Get("scriptA", "token"); !ok || got != "super-secret-value-123" {
		t.Fatalf("vault readback failed: %q %v", got, ok)
	}
	if _, ok := vs.Get("scriptB", "token"); ok {
		t.Fatal("vault leaked key across scripts")
	}

	// 2. Custom source fetcher with cache key isolation
	src := `export function meta() {
		return { name: "Signed API", sources: { signed: { fetch: "loadSigned", args: { topic: "{topic}" }, ttl: 60 } } };
	}
	export async function loadSigned(args, ctx) {
		const prev = kv.get("counter");
		const n = prev ? Number(prev) + 1 : 1;
		kv.set("counter", String(n));
		const digest = crypto.sha256(args.topic + ":" + n);
		return { topic: args.topic, count: n, digest };
	}
	export function render(ctx) {
		return { big: ctx.sources.signed ? String(ctx.sources.signed.count) : "--" };
	}`
	s, err := engine.CompileLang("signed.js", src, "zh")
	if err != nil {
		t.Fatal(err)
	}
	s = s.BindScriptID("script-custom")
	meta := s.Meta
	vars := map[string]string{"topic": "light"}
	reqs := map[string]engine.Request{}
	for k, srcDef := range meta.Sources {
		r := srcDef.Request(time.Now(), vars)
		r.ScriptID = "script-custom"
		reqs[k] = r
	}
	cache := map[string]engine.CachedBody{}
	memCache := &testCacheAdapter{m: cache}
	fetch := func(force bool) engine.Result {
		opt := engine.FetchOptions{
			Force: force, Cache: memCache,
			CustomFetcher: func(ctx context.Context, fn string, args map[string]any) ([]byte, error) {
				return s.InvokeCustomSource(ctx, fn, args, vars, time.Now(), "zh", nil)
			},
		}
		bodies, info := engine.FetchRequests(context.Background(), nil, reqs, time.Now(), opt)
		for k, i := range info {
			if i.Error != "" {
				t.Fatalf("fetch error %s: %s (body %s)", k, i.Error, bodies[k])
			}
		}
		res, err := s.Run(context.Background(), engine.Input{Now: time.Now(), Lang: "zh", Vars: vars, Sources: bodies})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	first := fetch(false)
	if first.Big != "1" {
		t.Fatalf("first run big=%s, want 1", first.Big)
	}
	// Non-forced second run within TTL returns cached without incrementing
	second := fetch(false)
	if second.Big != "1" {
		t.Fatalf("TTL cache ignored: big=%s, want 1", second.Big)
	}
	// Force refresh runs fetcher again
	third := fetch(true)
	if third.Big != "2" || mem.m["script-custom|counter"] != "2" {
		t.Fatalf("force refresh did not invoke fetcher: big=%s kv=%s", third.Big, mem.m["script-custom|counter"])
	}
}

func TestNativeQRCodeAndQRResult(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{ID: "qr-demo", Name: "扫码登录", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "扫码登录" }; }
export function render() { return { title: "米家登录", qr: { value: "https://account.xiaomi.com/qr?abc=123", label: "用米家 App 扫码" } }; }`}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	for _, item := range a.store.Scripts() {
		a.setComponentHome(item, item.ID == sc.ID)
	}
	tt := ui.NewTester(a.view, 1100, 800)
	settle(tt)
	requireText(t, tt, "用米家 App 扫码")
}

type testCacheAdapter struct{ m map[string]engine.CachedBody }

func (t *testCacheAdapter) Get(k string) (engine.CachedBody, bool) { v, ok := t.m[k]; return v, ok }
func (t *testCacheAdapter) Put(k string, b []byte, at time.Time) {
	t.m[k] = engine.CachedBody{At: at, Body: b}
}
func (t *testCacheAdapter) History(k string, n int) []engine.CachedBody { return nil }
