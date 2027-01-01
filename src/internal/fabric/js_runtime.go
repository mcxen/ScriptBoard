package fabric

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/jshost"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moejs"
	jsengine "github.com/MoeForge/moejs/engine"
	"github.com/MoeForge/moejs/eventloop"
	"github.com/MoeForge/moejs/webapi"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/cred"
)

const (
	jsInspectTimeout = 2 * time.Second
	jsPureMemLimit   = 16 << 20
	jsIOMemLimit     = 32 << 20
)

type inspectedEntry struct {
	decl  *DataDecl
	hasUI bool
	spec  bar.Spec
	err   error
}

var (
	inspectCacheMu sync.RWMutex
	inspectCache   = map[string]inspectedEntry{}
)

// ClearInspectCache drops cached Data Fabric inspection results under memory pressure.
func ClearInspectCache() {
	inspectCacheMu.Lock()
	clear(inspectCache)
	inspectCacheMu.Unlock()
}

func sourceDigest(kind, id, src string) string {
	h := sha256.New()
	h.Write([]byte(kind))
	h.Write([]byte{0})
	h.Write([]byte(id))
	h.Write([]byte{0})
	h.Write([]byte(src))
	return hex.EncodeToString(h.Sum(nil))
}

// hasBarDataCandidate performs a cheap lexical pre-check before compiling a
// .bar component's script solely to check for a SB Data Fabric data() export.
// Returns true for named exports (`export function data`, `export const data`,
// `export { ... data ... }`) or default-object `data(...)` / `data:` members.
func hasBarDataCandidate(src string) bool {
	if !strings.Contains(src, "data") {
		return false
	}
	for i := 0; i < len(src); {
		idx := strings.Index(src[i:], "data")
		if idx < 0 {
			return false
		}
		pos := i + idx
		i = pos + 4
		if pos > 0 && isJSIdentChar(src[pos-1]) {
			continue
		}
		if pos+4 < len(src) && isJSIdentChar(src[pos+4]) {
			continue
		}
		// Skip member access such as `obj.data(`.
		k := pos - 1
		for k >= 0 && (src[k] == ' ' || src[k] == '\t') {
			k--
		}
		if k >= 0 && src[k] == '.' {
			continue
		}
		// Look ahead past whitespace.
		j := pos + 4
		for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\r' || src[j] == '\n') {
			j++
		}
		if j >= len(src) {
			continue
		}
		switch src[j] {
		case '(':
			// `export function data(` or object method `data(...) {`
			if rest := src[j+1:]; strings.Contains(rest, "{") {
				return true
			}
		case ':':
			// Property `data: function`, `data: (`, `data: {`, or `data: async ...`
			v := j + 1
			for v < len(src) && (src[v] == ' ' || src[v] == '\t' || src[v] == '\r' || src[v] == '\n') {
				v++
			}
			if v < len(src) && (src[v] == '{' || src[v] == '(' ||
				strings.HasPrefix(src[v:], "function") || strings.HasPrefix(src[v:], "async")) {
				return true
			}
		case '=':
			// Only match named `export const/let/var data = ...`, not local `const data = ...`.
			lineStart := strings.LastIndexByte(src[:pos], '\n') + 1
			prefix := strings.TrimSpace(src[lineStart:pos])
			if strings.HasPrefix(prefix, "export ") || strings.HasPrefix(prefix, "export\t") {
				return true
			}
		case '}', ',':
			// `export { ..., data }` or shorthand `{ data }`
			lineStart := strings.LastIndexByte(src[:pos], '\n') + 1
			prefix := strings.TrimSpace(src[lineStart:pos])
			if strings.Contains(prefix, "export") {
				return true
			}
		}
	}
	return false
}

// hasJSDataCandidate checks whether a .js module could export a data() function
// (either `export ... data` or `export default`).
func hasJSDataCandidate(src string) bool {
	if !strings.Contains(src, "data") || !strings.Contains(src, "export") {
		return false
	}
	if strings.Contains(src, "export default") {
		return true
	}
	return hasBarDataCandidate(src)
}

func isJSIdentChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '$'
}

// InspectJS checks whether a JS module exports a data() function and decodes
// its DataDecl. Returns (nil, hasUI, nil) when the module does not export data().
func InspectJS(fallbackID, source string) (*DataDecl, bool, error) {
	if strings.TrimSpace(source) == "" {
		return nil, false, nil
	}
	key := sourceDigest("js", fallbackID, source)
	inspectCacheMu.RLock()
	if cached, ok := inspectCache[key]; ok {
		inspectCacheMu.RUnlock()
		return cloneDataDecl(cached.decl), cached.hasUI, cached.err
	}
	inspectCacheMu.RUnlock()

	if !hasJSDataCandidate(source) {
		hasUI := strings.Contains(source, "render")
		storeInspectCache(key, inspectedEntry{hasUI: hasUI})
		return nil, hasUI, nil
	}

	mod, err := moejs.Compile(fallbackID+".js", source)
	if err != nil {
		return nil, false, err
	}
	_, renderErr := mod.Hook("render")
	hasUI := renderErr == nil

	decl, err := readDataDeclFromModule(mod, fallbackID, nil, nil)
	storeInspectCache(key, inspectedEntry{decl: cloneDataDecl(decl), hasUI: hasUI, err: err})
	return decl, hasUI, err
}

// InspectBar checks whether a .bar XML component's <script> exports a data()
// function (either named `export function data()` or `export default { data() {} }`).
func InspectBar(source string) (*DataDecl, bar.Spec, error) {
	if strings.TrimSpace(source) == "" {
		return nil, bar.Spec{}, nil
	}
	rawKey := sourceDigest("bar-raw", "", source)
	inspectCacheMu.RLock()
	if cached, ok := inspectCache[rawKey]; ok {
		inspectCacheMu.RUnlock()
		return cloneDataDecl(cached.decl), cached.spec, cached.err
	}
	inspectCacheMu.RUnlock()

	sp, err := bar.Parse(source)
	if err != nil {
		storeInspectCache(rawKey, inspectedEntry{err: err})
		return nil, bar.Spec{}, err
	}
	if strings.TrimSpace(sp.Script) == "" || !hasBarDataCandidate(sp.Script) {
		slim := sp
		slim.Script = ""
		storeInspectCache(rawKey, inspectedEntry{hasUI: true, spec: slim})
		return nil, sp, nil
	}

	mod, err := moejs.Compile(sp.ID+".bar.js", sp.Script)
	if err != nil {
		slim := sp
		slim.Script = ""
		storeInspectCache(rawKey, inspectedEntry{hasUI: true, spec: slim, err: err})
		return nil, sp, err
	}
	decl, err := readDataDeclFromModule(mod, sp.ID, sp.Credentials, sp.Permissions)
	cachedSpec := sp
	if decl == nil {
		cachedSpec.Script = ""
	}
	storeInspectCache(rawKey, inspectedEntry{decl: cloneDataDecl(decl), hasUI: true, spec: cachedSpec, err: err})
	return decl, sp, err
}

func storeInspectCache(key string, entry inspectedEntry) {
	inspectCacheMu.Lock()
	defer inspectCacheMu.Unlock()
	if len(inspectCache) >= 64 {
		clear(inspectCache)
	}
	inspectCache[key] = entry
}

func installHeadlessBarShims(rt *moejs.Runtime) {
	noop := rt.Function("noop", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
		return moejs.Undefined(), nil
	})
	nullFn := rt.Function("nullFn", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
		return moejs.Null(), nil
	})
	navStub := map[string]any{
		"current": rt.Function("current", 0, func(r *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			return rt.FromGo(map[string]any{"route": "overview", "params": map[string]any{}})
		}),
		"push":  noop,
		"pop":   noop,
		"reset": noop,
	}
	_ = rt.SetGlobal("h", rt.Function("h", 2, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
		return moejs.Null(), nil
	}))
	_ = rt.SetGlobal("$ui", map[string]any{
		"createNav": rt.Function("createNav", 1, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
			return rt.FromGo(navStub)
		}),
		"topBar":     nullFn,
		"divider":    nullFn,
		"empty":      nullFn,
		"skeleton":   nullFn,
		"staleError": nullFn,
		"iconButton": nullFn,
		"navStack":   nullFn,
		"hero":       nullFn,
		"card":       nullFn,
		"statGrid":   nullFn,
		"rangeRow":   nullFn,
	})
	_ = rt.SetGlobal("$metrix", map[string]any{
		"storage": map[string]any{
			"get":    nullFn,
			"set":    noop,
			"remove": noop,
			"clear":  noop,
			"keys": rt.Function("keys", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
				return rt.FromGo([]any{})
			}),
		},
		"cookies": map[string]any{
			"get":   nullFn,
			"set":   noop,
			"clear": noop,
			"list": rt.Function("list", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
				return rt.FromGo([]any{})
			}),
		},
		"invalidate": noop,
		"openURL":    noop,
		"openDetail": noop,
		"copy":       noop,
		"log":        noop,
		"notify":     noop,
	})
}

// CheckReport summarizes SB Data Fabric validation of a .js or .bar source.
type CheckReport struct {
	HasData         bool      `json:"hasData"`
	HasUI           bool      `json:"hasUI"`
	ID              string    `json:"id,omitempty"`
	Version         string    `json:"version,omitempty"`
	Decl            *DataDecl `json:"decl,omitempty"`
	Refs            []string  `json:"refs,omitempty"`
	MissingHandlers []string  `json:"missingHandlers,omitempty"`
	Warnings        []string  `json:"warnings,omitempty"`
}

type SourceInfo struct {
	Decl   *DataDecl
	HasUI  bool
	Script string
}

func InspectSource(fallbackID, source string, isBar bool) (SourceInfo, error) {
	if isBar {
		decl, spec, err := InspectBar(source)
		return SourceInfo{Decl: decl, HasUI: true, Script: spec.Script}, err
	}
	decl, hasUI, err := InspectJS(fallbackID, source)
	return SourceInfo{Decl: decl, HasUI: hasUI, Script: source}, err
}

// CheckSource validates a .js or .bar component's data() declaration and
// verifies that every declared operation has an exported callable handler.
func CheckSource(fallbackID, source string, isBar bool) (CheckReport, error) {
	info, err := InspectSource(fallbackID, source, isBar)
	if err != nil {
		return CheckReport{}, err
	}
	decl := info.Decl
	if decl == nil {
		return CheckReport{HasUI: info.HasUI}, nil
	}

	mod, err := moejs.Compile(decl.ID+".check.js", info.Script)
	if err != nil {
		return CheckReport{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), jsInspectTimeout)
	defer cancel()
	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: jsPureMemLimit})
	if isBar {
		installHeadlessBarShims(rt)
	}
	_ = rt.SetGlobal("log", rt.Function("log", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
		return moejs.Undefined(), nil
	}))
	stop := context.AfterFunc(ctx, func() { rt.Interrupt(context.Cause(ctx)) })
	defer stop()
	if err := rt.Load(mod); err != nil {
		return CheckReport{}, err
	}

	rep := CheckReport{
		HasData: true,
		HasUI:   info.HasUI,
		ID:      decl.ID,
		Version: decl.Version,
		Decl:    decl,
	}
	for opName, opSpec := range decl.Operations {
		rep.Refs = append(rep.Refs, CanonicalRef(decl.ID, opName, decl.Version))
		if _, _, fnErr := resolveOperationFunc(rt, mod, opName); fnErr != nil {
			rep.MissingHandlers = append(rep.MissingHandlers, opName)
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("operation %q is declared in data() but no callable function %q is exported", opName, opName))
		}
		if opSpec.OutputSchema == "" {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("operation %q should declare outputSchema (e.g. %s.%s.v1)", opName, decl.ID, opName))
		}
		if opSpec.Kind == KindSource && (opSpec.Cache == nil || opSpec.Cache.TTLSeconds <= 0) {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("source operation %q has no cache.ttlSeconds; consider setting a TTL cache to smooth upstream load", opName))
		}
	}
	return rep, nil
}

func readDataDeclFromModule(mod *moejs.Module, fallbackID string, extraCreds []cred.Spec, extraPerms []string) (*DataDecl, error) {
	ctx, cancel := context.WithTimeout(context.Background(), jsInspectTimeout)
	defer cancel()

	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: jsPureMemLimit})
	installHeadlessBarShims(rt)
	_ = rt.SetGlobal("log", rt.Function("log", 0, func(*moejs.Realm, moejs.Value, []moejs.Value) (moejs.Value, error) {
		return moejs.Undefined(), nil
	}))
	stop := context.AfterFunc(ctx, func() {
		rt.Interrupt(context.Cause(ctx))
	})
	defer stop()

	if err := rt.Load(mod); err != nil {
		return nil, err
	}

	var rawVal moejs.Value
	if hook, err := mod.Hook("data"); err == nil {
		v, callErr := rt.Call(hook)
		if callErr != nil {
			return nil, fmt.Errorf("data(): %w", callErr)
		}
		rawVal = v
	} else if defVal, ok := rt.Export("default"); ok && defVal.IsObject() {
		dataProp, getErr := rt.Get(defVal, "data")
		if getErr != nil || dataProp.IsUndefined() || dataProp.IsNull() {
			return nil, nil
		}
		if jsengine.IsCallable(dataProp) {
			v, callErr := rt.CallFunction(dataProp, defVal)
			if callErr != nil {
				return nil, fmt.Errorf("default.data(): %w", callErr)
			}
			rawVal = v
		} else {
			rawVal = dataProp
		}
	} else {
		return nil, nil
	}

	if rawVal.IsUndefined() || rawVal.IsNull() {
		return nil, nil
	}
	var decl DataDecl
	if err := rt.Unmarshal(rawVal, &decl); err != nil {
		return nil, fmt.Errorf("decode data(): %w", err)
	}
	if strings.TrimSpace(decl.ID) == "" {
		decl.ID = strings.TrimSpace(fallbackID)
	}
	if strings.TrimSpace(decl.Version) == "" {
		decl.Version = "1.0.0"
	}
	if len(decl.Operations) == 0 {
		return nil, nil
	}
	if len(extraCreds) > 0 {
		seen := map[string]bool{}
		for _, c := range decl.Credentials {
			seen[c.ID] = true
		}
		for _, c := range extraCreds {
			if !seen[c.ID] {
				decl.Credentials = append(decl.Credentials, c)
			}
		}
	}
	if len(extraPerms) > 0 {
		decl.Permissions = mergeStrings(decl.Permissions, extraPerms)
	}
	for opName, op := range decl.Operations {
		op.Kind = strings.ToLower(strings.TrimSpace(op.Kind))
		if !ValidKind(op.Kind) {
			return nil, fmt.Errorf("operation %q has invalid kind %q", opName, op.Kind)
		}
		decl.Operations[opName] = op
	}
	return &decl, nil
}

// JSInvokeRequest configures a sandboxed JS operation execution.
type JSInvokeRequest struct {
	ComponentID string
	StorageID   string
	Operation   string
	Spec        OperationSpec
	Decl        DataDecl
	Source      string
	IsBar       bool
	Input       any
	Vars        map[string]string
	Params      map[string]any
	TraceID     string
	Offline     bool
	Client      *http.Client
	CredMgr     *cred.Manager
	Emit        func(StreamEvent) error
}

// InvokeJS executes one exported operation function on a JS or .bar component.
// Pure transform/router ops run without network/secrets; source/sink/adapter ops
// run on moejs + eventloop + webapi with scoped credentials and origin checks.
func InvokeJS(ctx context.Context, req JSInvokeRequest) (any, error) {
	return invokeJS(ctx, req, nil)
}

func invokeJS(ctx context.Context, req JSInvokeRequest, allocated *int64) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := req.Spec.Timeout()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	scriptSrc := req.Source
	if req.IsBar {
		sp, err := bar.Parse(req.Source)
		if err != nil {
			return nil, err
		}
		scriptSrc = sp.Script
	}
	mod, err := moejs.Compile(req.ComponentID+".js", scriptSrc)
	if err != nil {
		return nil, fmt.Errorf("compile %s: %w", req.ComponentID, err)
	}

	pure := req.Spec.Kind == KindTransform || req.Spec.Kind == KindRouter
	memLimit := int64(jsIOMemLimit)
	if pure {
		memLimit = jsPureMemLimit
	}
	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: memLimit})
	if req.IsBar {
		installHeadlessBarShims(rt)
	}

	var logs []string
	var logMu sync.Mutex
	_ = rt.SetGlobal("log", rt.Function("log", 0, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		parts := make([]string, 0, len(args))
		for i := range args {
			s, err := r.ToString(moejs.Arg(args, i))
			if err != nil {
				return moejs.Undefined(), err
			}
			parts = append(parts, cred.RedactText(s.GoString()))
		}
		logMu.Lock()
		if len(logs) < 32 {
			logs = append(logs, strings.Join(parts, " "))
		}
		logMu.Unlock()
		return moejs.Undefined(), nil
	}))

	stopInterrupt := context.AfterFunc(ctx, func() {
		rt.Interrupt(context.Cause(ctx))
	})
	defer stopInterrupt()

	// Scoped credentials: only credentials explicitly declared by this component
	// (and narrowed to req.Spec.Credentials when specified). When the user has
	// already configured a credential spec with the same ID in cred.Manager
	// (e.g. an overridden enterprise/local Origin), use that live spec so
	// AuthTransport injects credentials strictly for the user's configured origin.
	scopedCreds := resolveScopedCreds(req.CredMgr, req.Decl.Credentials, req.Spec.Credentials)

	// Build operation context passed as the 2nd argument: fn(input, context).
	jsCtxObj := map[string]any{
		"traceId":   req.TraceID,
		"component": req.ComponentID,
		"operation": req.Operation,
		"schema":    req.Spec.OutputSchema,
		"now":       time.Now().UnixMilli(),
		"vars":      nonNilStringMap(req.Vars),
		"params":    nonNilAnyMap(req.Params),
	}

	loop, err := eventloop.New(rt, eventloop.Options{})
	if err != nil {
		return nil, fmt.Errorf("eventloop: %w", err)
	}

	var api *webapi.API
	if err := jshost.InstallCrypto(rt); err != nil {
		return nil, fmt.Errorf("crypto: %w", err)
	}
	storageID := req.StorageID
	if storageID == "" {
		storageID = req.ComponentID
	}
	if err := engine.InstallScriptKV(rt, storageID, pure); err != nil {
		return nil, fmt.Errorf("kv: %w", err)
	}
	if !pure {
		baseClient := req.Client
		if baseClient == nil {
			baseClient = &http.Client{Timeout: timeout}
		}
		clientCopy := *baseClient
		if clientCopy.Timeout <= 0 {
			clientCopy.Timeout = timeout
		}
		httpClient := &clientCopy
		if req.CredMgr != nil && len(scopedCreds) > 0 {
			req.CredMgr.RegisterSpecs(req.ComponentID, scopedCreds)
			httpClient = req.CredMgr.WrapClient(&clientCopy, scopedCreds, nil)
		}
		allowedOrigins := mergeStrings(req.Decl.Permissions, req.Spec.Permissions)
		api, err = webapi.Install(loop, webapi.Options{
			Client: httpClient,
			Allow: func(httpReq *http.Request) error {
				if req.Offline {
					return errors.New("offline mode is enabled")
				}
				if len(allowedOrigins) > 0 {
					if err := bar.OriginAllowed(httpReq.URL.String(), allowedOrigins); err != nil {
						return err
					}
				}
				return nil
			},
		})
		if err != nil {
			return nil, fmt.Errorf("webapi install: %w", err)
		}
		// Expose minimal credential status metadata (not raw secrets unless
		// needed; AuthTransport injects cookies/tokens transparently on fetch).
		if req.CredMgr != nil && len(scopedCreds) > 0 {
			credMeta := map[string]any{}
			for _, sp := range scopedCreds {
				if rd, ok := req.CredMgr.RuntimeDataOf(sp.ID); ok {
					credMeta[sp.ID] = map[string]any{
						"id":        sp.ID,
						"status":    rd.Status,
						"ready":     rd.Status == cred.StatusReady,
						"hasSecret": rd.HasSecret,
						"origin":    sp.Origin,
					}
				} else {
					credMeta[sp.ID] = map[string]any{
						"id":        sp.ID,
						"status":    cred.StatusMissing,
						"ready":     false,
						"hasSecret": false,
						"origin":    sp.Origin,
					}
				}
			}
			jsCtxObj["credentials"] = credMeta
		}
	}

	if err := loop.Start(); err != nil {
		if api != nil {
			api.Close()
		}
		return nil, fmt.Errorf("start eventloop: %w", err)
	}
	defer func() {
		if api != nil {
			api.Close()
		}
		_ = loop.Stop()
	}()

	type outcome struct {
		val       any
		err       error
		allocated int64
	}
	doneCh := make(chan outcome, 1)
	var once sync.Once
	finish := func(val any, callErr error) {
		once.Do(func() {
			doneCh <- outcome{val: val, err: callErr, allocated: rt.Stats().AllocatedBytes}
		})
	}

	posted := loop.RunOnLoop(func(r *moejs.Runtime) {
		if err := r.Load(mod); err != nil {
			finish(nil, err)
			return
		}
		fnVal, receiver, err := resolveOperationFunc(r, mod, req.Operation)
		if err != nil {
			finish(nil, err)
			return
		}
		inVal, err := toJSValue(r, req.Input)
		if err != nil {
			finish(nil, fmt.Errorf("encode input: %w", err))
			return
		}
		if req.Emit != nil {
			jsCtxObj["emit"] = r.Function("emit", 1, func(realm *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				var payload any
				if len(args) > 0 && !args[0].IsUndefined() {
					if err := r.Unmarshal(args[0], &payload); err != nil {
						return moejs.Undefined(), err
					}
				}
				if err := req.Emit(StreamEvent{
					Event:   StreamEventDelta,
					TraceID: req.TraceID,
					Data:    payload,
				}); err != nil {
					return moejs.Undefined(), err
				}
				return moejs.Undefined(), nil
			})
		}
		ctxVal, err := r.FromGo(jsCtxObj)
		if err != nil {
			finish(nil, fmt.Errorf("encode context: %w", err))
			return
		}

		ret, callErr := r.CallFunction(fnVal, receiver, inVal, ctxVal)
		if callErr != nil {
			finish(nil, callErr)
			return
		}
		if ret.IsObject() {
			if thenFn, err := r.Get(ret, "then"); err == nil && jsengine.IsCallable(thenFn) {
				onResolve := r.Function("onResolve", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					var goVal any
					if len(args) > 0 && !args[0].IsUndefined() {
						if err := r.Unmarshal(args[0], &goVal); err != nil {
							finish(nil, err)
							return moejs.Undefined(), nil
						}
					}
					finish(goVal, nil)
					return moejs.Undefined(), nil
				})
				onReject := r.Function("onReject", 1, func(realm *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					msg := "promise rejected"
					if len(args) > 0 && !args[0].IsUndefined() {
						if s, err := realm.ToString(args[0]); err == nil && s.GoString() != "" {
							msg = s.GoString()
						}
					}
					finish(nil, errors.New(cred.RedactText(msg)))
					return moejs.Undefined(), nil
				})
				if _, err := r.CallFunction(thenFn, ret, onResolve, onReject); err != nil {
					finish(nil, err)
				}
				return
			}
		}
		var goVal any
		if !ret.IsUndefined() {
			if err := r.Unmarshal(ret, &goVal); err != nil {
				finish(nil, fmt.Errorf("decode output: %w", err))
				return
			}
		}
		finish(goVal, nil)
	})
	if !posted {
		return nil, errors.New("js runtime loop closed before invocation")
	}

	select {
	case out := <-doneCh:
		if allocated != nil {
			*allocated = out.allocated
		}
		return out.val, out.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func resolveOperationFunc(r *moejs.Runtime, mod *moejs.Module, opName string) (moejs.Value, moejs.Value, error) {
	if val, ok := r.Export(opName); ok && jsengine.IsCallable(val) {
		return val, moejs.Undefined(), nil
	}
	if defVal, ok := r.Export("default"); ok && defVal.IsObject() {
		if prop, err := r.Get(defVal, opName); err == nil && jsengine.IsCallable(prop) {
			return prop, defVal, nil
		}
		if opsObj, err := r.Get(defVal, "operations"); err == nil && opsObj.IsObject() {
			if prop, err := r.Get(opsObj, opName); err == nil && jsengine.IsCallable(prop) {
				return prop, opsObj, nil
			}
		}
	}
	return moejs.Undefined(), moejs.Undefined(), fmt.Errorf("operation function %q is not exported", opName)
}

func toJSValue(r *moejs.Runtime, v any) (moejs.Value, error) {
	if v == nil {
		return r.ParseJSONString("{}")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return moejs.Undefined(), err
	}
	return r.ParseJSONString(string(b))
}

func resolveScopedCreds(mgr *cred.Manager, all []cred.Spec, names []string) []cred.Spec {
	selected := selectScopedCreds(all, names)
	if mgr == nil || len(selected) == 0 {
		return selected
	}
	out := make([]cred.Spec, 0, len(selected))
	for _, sp := range selected {
		if rec, ok := mgr.Get(sp.ID); ok && rec.Spec.Origin != "" {
			out = append(out, rec.Spec.Normalized())
		} else {
			out = append(out, sp)
		}
	}
	return out
}

func selectScopedCreds(all []cred.Spec, names []string) []cred.Spec {
	if len(all) == 0 {
		return nil
	}
	if len(names) == 0 {
		out := make([]cred.Spec, len(all))
		for i, c := range all {
			out[i] = c.Normalized()
		}
		return out
	}
	want := map[string]bool{}
	for _, n := range names {
		want[strings.TrimSpace(n)] = true
	}
	var out []cred.Spec
	for _, c := range all {
		if want[c.ID] {
			out = append(out, c.Normalized())
		}
	}
	return out
}

func collectAllowedOrigins(declPerms, opPerms []string, creds []cred.Spec) []string {
	out := mergeStrings(declPerms, opPerms)
	for _, c := range creds {
		if strings.TrimSpace(c.Origin) != "" {
			out = mergeStrings(out, []string{c.Origin})
		}
	}
	return out
}

func mergeStrings(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, s := range list {
			s = strings.TrimSpace(s)
			if s == "" || seen[s] {
				continue
			}
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func cloneDataDecl(d *DataDecl) *DataDecl {
	if d == nil {
		return nil
	}
	b, err := json.Marshal(d)
	if err != nil {
		cp := *d
		return &cp
	}
	var cp DataDecl
	if err := json.Unmarshal(b, &cp); err != nil {
		cp2 := *d
		return &cp2
	}
	return &cp
}

func nonNilStringMap(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

func nonNilAnyMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
