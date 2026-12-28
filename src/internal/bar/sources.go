package bar

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/jshost"
)

//go:embed source_helpers.js
var sourceHelpers string

//go:embed sources.js
var sourceController string

var sourceScript = sync.OnceValues(func() (*moejs.Script, error) {
	// jshost.CoreSource defines globalThis.__SB (formatting/i18n core) shared
	// with the engine sandbox; source_helpers.js builds $metrix.format on it.
	return moejs.CompileScript("bar-sources.js",
		jshost.CoreSource+"\n;\n"+sourceHelpers+"\n;\n"+sourceController)
})

// SetSourceTimersPaused follows the same placement policy as host refreshes.
// User actions and explicit RefreshManual calls remain available while paused.
func (inst *Instance) SetSourceTimersPaused(paused bool) {
	inst.sourceTimersPaused.Store(paused)
}

// installSources runs before the user module, including in offline CheckRender.
// Only the live instance receives native callbacks. They close over the parsed
// source; component code never supplies an arbitrary URL or credential ID.
func installSources(rt *moejs.Runtime, sp Spec, inst *Instance, opts Options) (moejs.Value, error) {
	if err := jshost.InstallTZ(rt); err != nil {
		return moejs.Undefined(), err
	}
	script, err := sourceScript()
	if err != nil {
		return moejs.Undefined(), err
	}
	init, err := rt.RunScript(script)
	if err != nil || len(sp.Sources) == 0 {
		return moejs.Undefined(), err
	}
	store := opts.SourceCache
	if store == nil && opts.DataDir != "" {
		store = cache.Open(filepath.Join(opts.DataDir, "source-cache"))
	}
	var bindings []any
	for _, s := range sp.Sources {
		cfg := map[string]any{"name": s.Name, "credential": s.Credential, "ttl": s.Cache.Milliseconds(), "period": s.Refresh.Milliseconds(), "keep": s.StaleIfError}
		if inst != nil {
			h := &sourceHost{inst: inst, source: s, client: opts.Client, store: store}
			cfg["sync"] = rt.Function("sync", 0, h.sync)
			cfg["request"] = rt.Function("request", 1, h.request)
			cfg["active"] = rt.Function("active", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
				return moejs.Bool(!inst.sourceTimersPaused.Load()), nil
			})
		}
		bindings = append(bindings, cfg)
	}
	args, err := rt.FromGo(bindings)
	if err != nil {
		return moejs.Undefined(), err
	}
	return rt.CallFunction(init, moejs.Undefined(), args)
}

// Each host belongs to one event loop. The worker goroutine only uses a
// snapshot of request parameters and returns via loop.NewPromise.
type sourceHost struct {
	inst     *Instance
	source   SourceSpec
	client   *http.Client
	store    *cache.Store
	inputs   map[string]string
	revision uint64
	offline  bool
	key      string
	cancel   context.CancelFunc
}

func (h *sourceHost) cacheKey(inputs map[string]string) string {
	s := h.source
	parts := []any{"bar-source-v1", h.inst.spec.ID, s.Name, s.Method, s.URL, inputs, s.Credential, h.inst.spec.Permissions}
	if s.Credential != "" {
		// Partition even two logins that happened in the same second. Neither
		// the resolved URL, inputs nor credential material go into cache keys.
		secret, _ := h.inst.creds.GetSecret(s.Credential)
		parts = append(parts, h.inst.spec.Credentials, secret)
	}
	b, _ := json.Marshal(parts)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func (h *sourceHost) sync(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
	i := h.inst
	i.mu.RLock()
	// UpdateInputs replaces rather than mutates the map.
	inputs, offline := i.inputs, i.offline
	i.mu.RUnlock()
	rev := i.creds.Revision(i.spec.Credentials)
	if h.key != "" && maps.Equal(inputs, h.inputs) && rev == h.revision && offline == h.offline {
		return moejs.Null(), nil
	}
	key := h.cacheKey(inputs)
	changed := key != h.key
	accountChanged := changed && h.key != "" && h.source.Credential != "" && maps.Equal(inputs, h.inputs)
	h.inputs, h.revision = inputs, rev
	if !changed && h.offline == offline {
		return moejs.Null(), nil
	}
	if h.cancel != nil {
		h.cancel()
		h.cancel = nil
	}
	h.key, h.offline = key, offline
	state := map[string]any{"offline": offline, "changed": changed}
	if accountChanged {
		_, ready := i.creds.GetSecret(h.source.Credential)
		state["accountChanged"], state["signedOut"] = true, !ready
		if !ready {
			return i.rt.FromGo(state)
		}
	}
	if changed && h.source.Cache > 0 && h.store != nil {
		data, at, ok := h.store.GetResultOf(i.spec.ID, key)
		if ok && len(data) <= sourceHTTPBodyLimit && at.UnixMilli() > 0 && !at.After(time.Now()) {
			if value, err := h.decode(data); err == nil {
				state["data"], state["at"] = value, at.UnixMilli()
			}
		}
	}
	return i.rt.FromGo(state)
}

// Run the same synchronous business validation on restored and fresh JSON.
// A failed transform must never replace the last known good cache entry.
func (h *sourceHost) decode(data []byte) (moejs.Value, error) {
	i := h.inst
	v, err := i.rt.ParseJSON(data)
	if err != nil || !i.defObj.IsObject() {
		return v, err
	}
	fn, err := i.rt.Get(i.defObj, "transformSource")
	if err != nil || !engine.IsCallable(fn) {
		return v, err
	}
	name, err := i.rt.FromGo(h.source.Name)
	if err != nil {
		return moejs.Undefined(), err
	}
	v, err = i.rt.CallFunction(fn, i.defObj, name, v)
	if err != nil || v.IsUndefined() {
		return moejs.Undefined(), fmt.Errorf("invalid source data")
	}
	if v.IsObject() {
		if then, err := i.rt.Get(v, "then"); err != nil || engine.IsCallable(then) {
			return moejs.Undefined(), fmt.Errorf("transformSource must be synchronous")
		}
	}
	return v, nil
}

func (h *sourceHost) request(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
	i, s, key := h.inst, h.source, h.key
	manual := moejs.Arg(args, 0) == moejs.Bool(true)
	ctx, cancel := context.WithCancel(i.ctx)
	h.cancel = cancel
	inputs := h.inputs
	raw := s.resolve(inputs)
	p, settle := i.loop.NewPromise()
	go func() {
		var body json.RawMessage
		var failure *SourceError
		if i.isOffline() {
			failure = &SourceError{Kind: "offline", Message: "Offline"}
		} else {
			body, failure = fetchSource(ctx, h.client, i.creds, i.spec, s, raw, manual, func() {
				// Only an authenticated replay may move the request to a new
				// account partition. Independent account changes cancel it.
				key = h.cacheKey(inputs)
			})
		}
		settle(func(rt *moejs.Runtime) (moejs.Value, error) {
			defer cancel()
			if ctx.Err() != nil || i.isOffline() || h.cacheKey(i.inputsSnapshot()) != key {
				return rt.FromGo(map[string]any{"canceled": true})
			}
			rebound := key != h.key
			h.cancel, h.key = nil, key
			if failure == nil {
				value, err := h.decode(body)
				if err == nil {
					at := time.Now()
					if s.Cache > 0 && h.store != nil {
						if err := h.store.PutResultOf(i.spec.ID, key, body, at); err != nil {
							i.appendLog("[warn] source " + s.Name + ": cache write failed")
						}
					}
					return rt.FromGo(map[string]any{"data": value, "at": at.UnixMilli()})
				}
				failure = &SourceError{Kind: "business", Message: "Invalid source data"}
			}
			i.markFetchErr()
			i.appendLog(fmt.Sprintf("[error] source %s: %s (%d)", s.Name, failure.Kind, failure.Status))
			return rt.FromGo(map[string]any{"rebound": rebound, "error": map[string]any{"kind": failure.Kind, "message": failure.Message, "status": failure.Status}})
		})
	}()
	return p, nil
}
