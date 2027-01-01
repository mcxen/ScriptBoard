package engine

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/MoeForge/moejs"
	moejsengine "github.com/MoeForge/moejs/engine"
	"github.com/MoeForge/moejs/eventloop"
	"github.com/MoeForge/moejs/webapi"

	"scriptboard/src/internal/jshost"
)

// CustomSource describes a script-defined source function in meta().sources:
//
//	sources: { status: { fetch: "fetchStatus", args: { key: "v1" }, ttl: 20 } }
type CustomSource struct {
	Fetch string         `json:"fetch"`
	Args  map[string]any `json:"args,omitempty"`
	vars  map[string]string
}

type customFetchResult struct {
	raw []byte
	err error
}

// InvokeCustomSource runs an exported script function asynchronously with
// fetch(), crypto and kv globals. File/exec access is never granted.
func (s *Script) InvokeCustomSource(ctx context.Context, fnName string, args map[string]any, vars map[string]string, now time.Time, lang string, client *http.Client) ([]byte, error) {
	if s.scriptID == "" {
		return nil, errors.New("script id is required for custom sources")
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: MemoryLimit})
	stop := context.AfterFunc(ctx, func() { rt.Interrupt(context.Cause(ctx)) })
	defer stop()
	if err := jshost.InstallCrypto(rt); err != nil {
		return nil, err
	}
	if err := InstallScriptKV(rt, s.scriptID, false); err != nil {
		return nil, err
	}
	loop, err := eventloop.New(rt, eventloop.Options{})
	if err != nil {
		return nil, err
	}
	api, err := webapi.Install(loop, webapi.Options{Client: clientCopyFor(client)})
	if err != nil {
		_ = loop.Stop()
		return nil, err
	}
	api.SetContext(ctx)
	if err := loop.Start(); err != nil {
		api.Close()
		return nil, err
	}
	defer func() {
		api.Close()
		_ = loop.Stop()
	}()

	doneCh := make(chan customFetchResult, 1)
	var once sync.Once
	finish := func(raw []byte, err error) {
		once.Do(func() { doneCh <- customFetchResult{raw: raw, err: err} })
	}
	posted := loop.RunOnLoop(func(r *moejs.Runtime) {
		if err := r.Load(s.mod); err != nil {
			finish(nil, err)
			return
		}
		fnVal, ok := r.Export(fnName)
		if !ok || !moejsengine.IsCallable(fnVal) {
			finish(nil, errors.New("source function not exported: "+fnName))
			return
		}
		inVal, err := r.FromGo(args)
		if err != nil {
			finish(nil, err)
			return
		}
		ctxVal, err := r.FromGo(map[string]any{"vars": nonNilVars(vars), "now": now.UnixMilli(), "lang": lang, "script": s.scriptID})
		if err != nil {
			finish(nil, err)
			return
		}
		ret, callErr := r.CallFunction(fnVal, moejs.Undefined(), inVal, ctxVal)
		if callErr != nil {
			finish(nil, callErr)
			return
		}
		if ret.IsObject() {
			thenFn, err := r.Get(ret, "then")
			if err != nil {
				finish(nil, err)
				return
			}
			if moejsengine.IsCallable(thenFn) {
				resolve := r.Function("onResolve", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					finish(r.AppendJSON(nil, moejs.Arg(args, 0)))
					return moejs.Undefined(), nil
				})
				reject := r.Function("onReject", 1, func(realm *moejs.Realm, _ moejs.Value, a []moejs.Value) (moejs.Value, error) {
					msg, err := realm.ToString(moejs.Arg(a, 0))
					if err == nil {
						err = errors.New(msg.GoString())
					}
					finish(nil, err)
					return moejs.Undefined(), nil
				})
				if _, err := r.CallFunction(thenFn, ret, resolve, reject); err != nil {
					finish(nil, err)
				}
				return
			}
		}
		finish(r.AppendJSON(nil, ret))
	})
	if !posted {
		return nil, errors.New("source fetcher loop closed")
	}
	select {
	case out := <-doneCh:
		return out.raw, out.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func clientCopyFor(client *http.Client) *http.Client {
	if client == nil {
		return &http.Client{Timeout: 20 * time.Second}
	}
	c := *client
	if c.Timeout <= 0 || c.Timeout > 20*time.Second {
		c.Timeout = 20 * time.Second
	}
	return &c
}

// InstallScriptKV exposes a script-scoped kv object (readOnly=false for action sandboxes).
func InstallScriptKV(rt *moejs.Runtime, scriptID string, readOnly bool) error {
	b := getStorageBackend()
	hasStore := b != nil && scriptID != ""
	kv := map[string]any{}

	for _, name := range []string{"get", "getJSON"} {
		kv[name] = rt.Function(name, 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			fallback := moejs.Null()
			if name == "getJSON" {
				fallback = moejs.Arg(args, 1)
			}
			if !hasStore {
				return fallback, nil
			}
			key, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			value, found := b.Get(scriptID, key.GoString())
			if !found {
				return fallback, nil
			}
			if name == "get" {
				return moejs.String(value), nil
			}
			decoded, err := r.JSONParseGoString(value)
			if err != nil {
				return fallback, nil
			}
			return decoded, nil
		})
	}
	if !readOnly {
		for _, name := range []string{"set", "setJSON"} {
			kv[name] = rt.Function(name, 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				if !hasStore {
					return moejs.Undefined(), errors.New("script storage unavailable")
				}
				key, err := r.ToString(moejs.Arg(args, 0))
				if err != nil {
					return moejs.Undefined(), err
				}
				value := moejs.Arg(args, 1)
				if name == "set" && value.IsString() {
					text, err := r.ToString(value)
					if err != nil {
						return moejs.Undefined(), err
					}
					return moejs.Undefined(), b.Set(scriptID, key.GoString(), text.GoString())
				}
				raw, err := rt.AppendJSON(nil, value)
				if err != nil {
					return moejs.Undefined(), err
				}
				return moejs.Undefined(), b.Set(scriptID, key.GoString(), string(raw))
			})
		}
		kv["delete"] = rt.Function("delete", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if !hasStore {
				return moejs.Undefined(), errors.New("script storage unavailable")
			}
			key, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			return moejs.Undefined(), b.Delete(scriptID, key.GoString())
		})
	}
	val, err := rt.FromGo(kv)
	if err != nil {
		return err
	}
	return rt.SetGlobal("kv", val)
}
