package fabric

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/boardhealth"
	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/plugins"
	"scriptboard/src/internal/store"
)

// Options configures a SB Data Fabric Service instance.
type Options struct {
	OnJSRun      func(scriptID, operation string, stats boardhealth.Render, failed bool)
	DataDir      string
	Store        *store.Store
	Cache        *cache.Store
	CredMgr      func() *cred.Manager
	Client       *http.Client
	Now          func() time.Time
	SettingsFunc func() store.Settings
	Adapters     []ProtocolAdapter
}

type resolvedComponent struct {
	decl     DataDecl
	source   string // builtin | builtin-script | script | bar | plugin | adapter:<proto>
	hasUI    bool
	script   string
	isBar    bool
	scriptID string
	native   map[string]NativeOpFunc
}

// Service is the domain-agnostic runtime coordinator for SB Data Fabric:
// component data() catalog, operation execution, caching, declarative pipelines,
// pluggable protocol adapters, scoped auth, and sanitized traces.
type Service struct {
	onJSRun      func(string, string, boardhealth.Render, bool)
	dataDir      string
	store        *store.Store
	dataCache    *DataCache
	credMgr      func() *cred.Manager
	client       *http.Client
	now          func() time.Time
	settingsFunc func() store.Settings
	traces       *TraceStore
	health       *HealthTracker

	mu          sync.RWMutex
	builtins    map[string]nativeComponent
	adapters    map[string]ProtocolAdapter
	lastResults map[string]OperationSnapshot
	slots       chan struct{}
	slotCap     int
}

// OperationSnapshot holds the latest cached or executed payload for one
// component.operation so host UI views can inspect cached data without making
// unsolicited upstream requests.
type OperationSnapshot struct {
	Component string        `json:"component"`
	Operation string        `json:"operation"`
	Version   string        `json:"version,omitempty"`
	Ref       string        `json:"ref,omitempty"`
	Schema    string        `json:"schema,omitempty"`
	Data      any           `json:"data,omitempty"`
	FetchedAt time.Time     `json:"fetchedAt,omitempty"`
	TTL       time.Duration `json:"ttl,omitempty"`
	Cached    bool          `json:"cached"`
	Stale     bool          `json:"stale"`
	LatencyMs int64         `json:"latencyMs,omitempty"`
	TraceID   string        `json:"traceId,omitempty"`
	Error     *FabricError  `json:"error,omitempty"`
}

// NewService constructs a ready-to-use SB Data Fabric service.
func NewService(opts Options) *Service {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	cStore := opts.Cache
	if cStore == nil && opts.DataDir != "" {
		cStore = cache.Open(opts.DataDir + "/cache")
	}
	svc := &Service{
		onJSRun:      opts.OnJSRun,
		dataDir:      opts.DataDir,
		store:        opts.Store,
		dataCache:    NewDataCache(cStore, nowFn),
		credMgr:      opts.CredMgr,
		client:       opts.Client,
		now:          nowFn,
		settingsFunc: opts.SettingsFunc,
		traces:       NewTraceStore(opts.DataDir),
		health:       NewHealthTracker(),
		adapters:     map[string]ProtocolAdapter{},
		lastResults:  map[string]OperationSnapshot{},
		slotCap:      16,
		slots:        make(chan struct{}, 16),
	}
	svc.builtins = svc.builtinComponents()
	// Always register the core domain-agnostic bridge adapters:
	// - http-json: expose any normalized component or pipeline as REST JSON / live SSE device stream
	// - stream-proxy: bridge authenticated upstream video/MJPEG/HLS/SSE streams to clean local/LAN streams
	svc.RegisterAdapter(HTTPJSONAdapter{})
	svc.RegisterAdapter(StreamProxyAdapter{})
	for _, a := range opts.Adapters {
		svc.RegisterAdapter(a)
	}
	return svc
}

// RegisterAdapter plugs a ProtocolAdapter into the Data Fabric service and
// registers any protocol-specific data() components it contributes.
func (s *Service) RegisterAdapter(a ProtocolAdapter) {
	if s == nil || a == nil {
		return
	}
	proto := strings.ToLower(strings.TrimSpace(a.Protocol()))
	if proto == "" {
		return
	}
	s.mu.Lock()
	s.adapters[proto] = a
	for _, comp := range a.RegisterComponents() {
		id := strings.TrimSpace(comp.Decl.ID)
		if id == "" {
			continue
		}
		src := comp.Source
		if src == "" {
			src = "adapter:" + proto
		}
		s.builtins[id] = nativeComponent{
			decl:     *cloneDataDecl(&comp.Decl),
			hasUI:    comp.HasUI,
			source:   src,
			handlers: comp.Handlers,
		}
	}
	s.mu.Unlock()
}

// RegisterComponent registers a native Go component directly into the catalog.
func (s *Service) RegisterComponent(comp ComponentRegistration) {
	if s == nil || strings.TrimSpace(comp.Decl.ID) == "" {
		return
	}
	src := comp.Source
	if src == "" {
		src = "host"
	}
	s.mu.Lock()
	s.builtins[strings.TrimSpace(comp.Decl.ID)] = nativeComponent{
		decl:     *cloneDataDecl(&comp.Decl),
		hasUI:    comp.HasUI,
		source:   src,
		handlers: comp.Handlers,
	}
	s.mu.Unlock()
}

// Adapters returns summaries of all registered protocol adapters and their
// configured mounts.
func (s *Service) Adapters() []AdapterSummary {
	s.mu.RLock()
	protos := make([]string, 0, len(s.adapters))
	for p := range s.adapters {
		protos = append(protos, p)
	}
	sort.Strings(protos)
	byProto := make(map[string]ProtocolAdapter, len(s.adapters))
	for k, v := range s.adapters {
		byProto[k] = v
	}
	s.mu.RUnlock()

	mounts := s.Settings().Adapters
	out := make([]AdapterSummary, 0, len(protos))
	for _, p := range protos {
		a := byProto[p]
		var matched []store.FabricAdapterMount
		for _, m := range mounts {
			if strings.EqualFold(strings.TrimSpace(m.Protocol), p) {
				matched = append(matched, m)
			}
		}
		out = append(out, AdapterSummary{
			Protocol:      a.Protocol(),
			Description:   a.Description(),
			DefaultPrefix: a.DefaultPrefix(),
			Mounts:        matched,
		})
	}
	return out
}

// Traces returns the sanitized trace store.
func (s *Service) Traces() *TraceStore { return s.traces }

// Health returns the rolling target health tracker.
func (s *Service) Health() *HealthTracker { return s.health }

// Settings returns the current FabricSettings.
func (s *Service) Settings() store.FabricSettings {
	return s.storeSettings().Fabric
}

func (s *Service) storeSettings() store.Settings {
	if s.settingsFunc != nil {
		return s.settingsFunc()
	}
	if s.store != nil {
		return s.store.Settings()
	}
	if s.dataDir != "" {
		if st, err := store.Open(s.dataDir); err == nil {
			return st.Settings()
		}
	}
	return store.Settings{}
}

func (s *Service) isOffline() bool {
	return s.storeSettings().Offline
}

func (s *Service) scriptVars(id string) map[string]string {
	st := s.storeSettings()
	return st.ParamsFor(id)
}

func (s *Service) httpClient(timeout time.Duration) *http.Client {
	if s.client != nil {
		cp := *s.client
		if timeout > 0 && cp.Timeout <= 0 {
			cp.Timeout = timeout
		}
		return &cp
	}
	return &http.Client{Timeout: timeout}
}

func (s *Service) clientForCreds(pluginID string, specs []cred.Spec, timeout time.Duration) *http.Client {
	base := s.httpClient(timeout)
	mgr := s.activeCredManager()
	if mgr == nil || len(specs) == 0 {
		return base
	}
	mgr.RegisterSpecs(pluginID, specs)
	return mgr.WrapClient(base, specs, nil)
}

func (s *Service) activeCredManager() *cred.Manager {
	if s.credMgr != nil {
		return s.credMgr()
	}
	return nil
}

func (s *Service) acquireSlot(ctx context.Context) (func(), error) {
	maxConc := s.Settings().MaxConcurrency
	if maxConc <= 0 {
		maxConc = 16
	}
	s.mu.Lock()
	if s.slots == nil || s.slotCap != maxConc {
		s.slotCap = maxConc
		s.slots = make(chan struct{}, maxConc)
	}
	ch := s.slots
	s.mu.Unlock()

	select {
	case ch <- struct{}{}:
		return func() { <-ch }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, &FabricError{
			Code:      "TOO_MANY_REQUESTS",
			Message:   "gateway concurrency limit reached",
			Retryable: true,
		}
	}
}

// discoverComponents merges generic native primitives, adapter-contributed
// components, bundled built-in JS scripts exporting data(), user store .js/.bar
// components, and local plugins.
func (s *Service) discoverComponents() map[string]resolvedComponent {
	s.mu.RLock()
	out := make(map[string]resolvedComponent, len(s.builtins)+16)
	for id, b := range s.builtins {
		src := b.source
		if src == "" {
			src = "builtin"
		}
		out[id] = resolvedComponent{
			decl:   *cloneDataDecl(&b.decl),
			source: src,
			hasUI:  b.hasUI,
			native: b.handlers,
		}
	}
	s.mu.RUnlock()

	addScript := func(scriptID, source, origin string, isBar bool) {
		info, err := InspectSource(scriptID, source, isBar)
		if err != nil || info.Decl == nil {
			return
		}
		id := strings.TrimSpace(info.Decl.ID)
		if id == "" {
			id = scriptID
		}
		if origin == "plugin" {
			if _, exists := out[id]; exists {
				return
			}
			scriptID = plugins.ScriptPrefix + scriptID
		}
		out[id] = resolvedComponent{
			decl:     *info.Decl,
			source:   origin,
			hasUI:    info.HasUI,
			script:   source,
			isBar:    isBar,
			scriptID: scriptID,
		}
	}

	for _, builtin := range engine.Builtins() {
		addScript(builtin.ID, builtin.Source, "builtin-script", false)
	}

	var scripts []store.Script
	if s.store != nil {
		scripts = s.store.Scripts()
	} else if s.dataDir != "" {
		if st, err := store.Open(s.dataDir); err == nil {
			scripts = st.Scripts()
		}
	}

	for _, sc := range scripts {
		if sc.IsTable() || strings.TrimSpace(sc.Source) == "" {
			continue
		}
		if sc.IsBar() {
			addScript(sc.ID, sc.Source, "bar", true)
		} else {
			addScript(sc.ID, sc.Source, "script", false)
		}
	}

	// Scan <dataDir>/plugins/<id>/script.js directly so newly saved local
	// plugins are immediately discoverable even before a store sync tick.
	if s.dataDir != "" {
		if list, err := plugins.List(s.dataDir); err == nil {
			for _, p := range list {
				addScript(p.Manifest.ID, p.Source, "plugin", false)
			}
		}
	}
	return out
}

// Catalog returns all discoverable components, pipelines, and protocol adapters
// (filtered by principal when principal is non-nil).
func (s *Service) Catalog(principal *Principal) CatalogData {
	comps := s.discoverComponents()
	ids := make([]string, 0, len(comps))
	for id := range comps {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	summaries := make([]ComponentSummary, 0, len(ids))
	for _, id := range ids {
		c := comps[id]
		opNames := make([]string, 0, len(c.decl.Operations))
		for name := range c.decl.Operations {
			opNames = append(opNames, name)
		}
		sort.Strings(opNames)

		ops := make([]OperationSummary, 0, len(opNames))
		for _, name := range opNames {
			spec := c.decl.Operations[name]
			if principal != nil && !principal.AllowsOperation(id, name, c.decl.Version, false) {
				continue
			}
			ops = append(ops, OperationSummary{
				Name:           name,
				Ref:            CanonicalRef(id, name, c.decl.Version),
				Kind:           spec.Kind,
				Description:    spec.Description,
				InputSchema:    spec.InputSchema,
				InputFields:    spec.InputFields,
				OutputSchema:   spec.OutputSchema,
				Cache:          spec.Cache,
				Streaming:      spec.Streaming,
				Write:          spec.IsWrite(),
				TimeoutSeconds: int(spec.Timeout().Seconds()),
				Inspect:        spec.Inspect,
			})
		}
		if len(ops) == 0 {
			continue
		}
		summaries = append(summaries, ComponentSummary{
			ID:          id,
			Version:     c.decl.Version,
			Mode:        c.decl.Mode,
			Source:      c.source,
			HasUI:       !c.decl.IsDataOnly(c.hasUI),
			Description: c.decl.Description,
			Operations:  ops,
		})
	}

	pipes := s.ListPipelines()
	pipeNames := make([]string, 0, len(pipes))
	for _, p := range pipes {
		if principal != nil && !principal.AllowsPipeline(p.ID) {
			continue
		}
		pipeNames = append(pipeNames, p.ID)
	}
	return CatalogData{
		Components: summaries,
		Pipelines:  pipeNames,
		Adapters:   s.Adapters(),
	}
}

// InvokeOptions configures a single component.operation invocation.
type InvokeOptions struct {
	ScriptID  string
	TraceID   string
	Principal *Principal
	Params    map[string]any
	// Vars overrides the component's persisted script variables for this single
	// invocation (e.g. from a card button's current form values). Does not persist.
	Vars          map[string]string
	CacheOverride time.Duration
	BypassCache   bool
	Stream        bool
	Emit          func(StreamEvent) error
	SkipTrace     bool
}

// Invoke resolves and executes <component>.<operation> (with optional version
// tag such as "quota.v1") and returns the unified Envelope.
func (s *Service) Invoke(ctx context.Context, component, operation string, input any, opts InvokeOptions) (Envelope, error) {
	start := s.now()
	traceID := opts.TraceID
	if traceID == "" {
		traceID = NewTraceID()
	}

	opName, reqVer := SplitOperationVersion(operation)
	env := Envelope{
		Meta: EnvelopeMeta{
			Component: component,
			Operation: opName,
			TraceID:   traceID,
		},
	}

	comps := s.discoverComponents()
	comp, ok := comps[component]
	if !ok || opts.ScriptID != "" && comp.scriptID != opts.ScriptID {
		fe := &FabricError{
			Code:      "COMPONENT_NOT_FOUND",
			Message:   fmt.Sprintf("component %q is not registered", component),
			Component: component,
			Operation: opName,
		}
		env.Error = fe
		s.recordDataTrace(opts, traceID, component+"."+opName, start, false, fe)
		return env, fe
	}
	opSpec, ok := comp.decl.Operations[opName]
	if !ok {
		fe := &FabricError{
			Code:      "OPERATION_NOT_FOUND",
			Message:   fmt.Sprintf("operation %q not declared on component %q", opName, component),
			Component: component,
			Operation: opName,
		}
		env.Error = fe
		s.recordDataTrace(opts, traceID, component+"."+opName, start, false, fe)
		return env, fe
	}
	if reqVer != "" && !strings.EqualFold(reqVer, MajorVersion(comp.decl.Version)) {
		fe := &FabricError{
			Code:      "VERSION_MISMATCH",
			Message:   fmt.Sprintf("component %q is %s, requested %s", component, MajorVersion(comp.decl.Version), reqVer),
			Component: component,
			Operation: opName,
		}
		env.Error = fe
		s.recordDataTrace(opts, traceID, component+"."+opName, start, false, fe)
		return env, fe
	}

	env.Meta.Version = comp.decl.Version
	env.Meta.Ref = CanonicalRef(component, opName, comp.decl.Version)
	env.Meta.Schema = opSpec.OutputSchema

	if opts.Principal != nil {
		if !opts.Principal.AllowsOperation(component, opName, comp.decl.Version, opSpec.IsWrite()) {
			code := "FORBIDDEN"
			msg := fmt.Sprintf("caller is not authorized for %s.%s", component, opName)
			if opSpec.IsWrite() {
				code = "WRITE_NOT_ALLOWED"
				msg = fmt.Sprintf("operation %s.%s performs external writes and requires explicit write authorization", component, opName)
			}
			fe := &FabricError{
				Code:      code,
				Message:   msg,
				Component: component,
				Operation: opName,
			}
			env.Error = fe
			s.recordDataTrace(opts, traceID, env.Meta.Ref, start, false, fe)
			return env, fe
		}
	}

	ttl := opSpec.Cache.TTL()
	if opts.CacheOverride > 0 {
		ttl = opts.CacheOverride
	}
	if opSpec.IsWrite() || opts.Stream {
		ttl = 0
	}

	run := func() (any, error) {
		if comp.script != "" {
			started := time.Now()
			var allocated int64
			vars := s.scriptVars(comp.scriptID)
			if len(opts.Vars) > 0 {
				merged := make(map[string]string, len(vars)+len(opts.Vars))
				maps.Copy(merged, vars)
				maps.Copy(merged, opts.Vars)
				vars = merged
			}
			result, err := invokeJS(ctx, JSInvokeRequest{
				ComponentID: component,
				StorageID:   comp.scriptID,
				Operation:   opName,
				Spec:        opSpec,
				Decl:        comp.decl,
				Source:      comp.script,
				IsBar:       comp.isBar,
				Input:       input,
				Vars:        vars,
				Params:      opts.Params,
				TraceID:     traceID,
				Offline:     s.isOffline(),
				Client:      s.client,
				CredMgr:     s.activeCredManager(),
				Emit:        opts.Emit,
			}, &allocated)
			if s.onJSRun != nil && comp.scriptID != "" {
				s.onJSRun(comp.scriptID, opName, boardhealth.Measure(started, allocated), err != nil)
			}
			return result, err
		}
		if handler := comp.native[opName]; handler != nil {
			return handler(ctx, &OpCall{
				Service:   s,
				TraceID:   traceID,
				Component: component,
				Operation: opName,
				Input:     input,
				Params:    opts.Params,
				Stream:    opts.Stream,
				Emit:      opts.Emit,
			})
		}
		return nil, &FabricError{
			Code:      "NO_HANDLER",
			Message:   fmt.Sprintf("no executable handler for %s.%s", component, opName),
			Component: component,
			Operation: opName,
		}
	}

	var (
		data      any
		fetchedAt time.Time
		cached    bool
		runErr    error
	)
	if ttl > 0 {
		cacheKey := BuildKey(component, opName, comp.decl.Version, map[string]any{"input": input, "params": opts.Params})
		data, fetchedAt, cached, runErr = s.dataCache.Do(cacheKey, ttl, opts.BypassCache, run)
	} else {
		data, runErr = run()
		fetchedAt = s.now()
	}

	env.Meta.Cached = cached
	env.Meta.FetchedAt = fetchedAt.Format(time.RFC3339)
	env.Meta.LatencyMs = time.Since(start).Milliseconds()
	if runErr != nil {
		fe := toFabricError(runErr, component, opName, "")
		env.Error = fe
		s.rememberOperationResult(OperationSnapshot{
			Component: component,
			Operation: opName,
			Version:   comp.decl.Version,
			Ref:       env.Meta.Ref,
			Schema:    opSpec.OutputSchema,
			FetchedAt: fetchedAt,
			TTL:       ttl,
			Cached:    cached,
			LatencyMs: env.Meta.LatencyMs,
			TraceID:   traceID,
			Error:     fe,
		})
		s.recordDataTrace(opts, traceID, env.Meta.Ref, start, cached, fe)
		return env, fe
	}
	env.Data = data
	s.rememberOperationResult(OperationSnapshot{
		Component: component,
		Operation: opName,
		Version:   comp.decl.Version,
		Ref:       env.Meta.Ref,
		Schema:    opSpec.OutputSchema,
		Data:      deepCloneJSON(data),
		FetchedAt: fetchedAt,
		TTL:       ttl,
		Cached:    cached,
		LatencyMs: env.Meta.LatencyMs,
		TraceID:   traceID,
	})
	s.recordDataTrace(opts, traceID, env.Meta.Ref, start, cached, nil)
	return env, nil
}

func (s *Service) rememberOperationResult(snap OperationSnapshot) {
	if s == nil {
		return
	}
	key := snap.Component + "." + snap.Operation
	s.mu.Lock()
	if s.lastResults == nil {
		s.lastResults = map[string]OperationSnapshot{}
	}
	if len(s.lastResults) >= 256 {
		s.lastResults = map[string]OperationSnapshot{}
	}
	s.lastResults[key] = snap
	s.mu.Unlock()
}

// PeekOperation returns the latest cached or recently executed snapshot for
// component.operation without making any upstream network call.
func (s *Service) PeekOperation(component, operation string) (OperationSnapshot, bool) {
	return s.peekOperation(component, operation, true)
}

// PeekOperationReadOnly behaves like PeekOperation without deep-cloning the
// cached payload or re-discovering components when lastResults already has the
// snapshot. Callers must treat snap.Data as read-only.
func (s *Service) PeekOperationReadOnly(component, operation string) (OperationSnapshot, bool) {
	return s.peekOperation(component, operation, false)
}

func (s *Service) peekOperation(component, operation string, clone bool) (OperationSnapshot, bool) {
	if s == nil || component == "" || operation == "" {
		return OperationSnapshot{}, false
	}
	opName, _ := SplitOperationVersion(operation)

	s.mu.RLock()
	last, hasLast := s.lastResults[component+"."+opName]
	s.mu.RUnlock()
	if hasLast && !clone {
		cp := last
		if cp.TTL > 0 && !cp.FetchedAt.IsZero() {
			cp.Stale = s.now().Sub(cp.FetchedAt) >= cp.TTL
		}
		return cp, true
	}

	comps := s.discoverComponents()
	comp, ok := comps[component]
	var (
		version string
		ttl     time.Duration
		schema  string
		ref     string
	)
	if ok {
		version = comp.decl.Version
		ref = CanonicalRef(component, opName, version)
		if opSpec, hasOp := comp.decl.Operations[opName]; hasOp {
			ttl = opSpec.Cache.TTL()
			schema = opSpec.OutputSchema
		}
	}

	if hasLast {
		cp := last
		cp.Data = deepCloneJSON(last.Data)
		if cp.TTL == 0 && ttl > 0 {
			cp.TTL = ttl
		}
		if cp.TTL > 0 && !cp.FetchedAt.IsZero() {
			cp.Stale = s.now().Sub(cp.FetchedAt) >= cp.TTL
		}
		return cp, true
	}

	if s.dataCache != nil {
		prefix := "fabric:" + component + ":" + opName + ":"
		var (
			data  any
			at    time.Time
			stale bool
			hit   bool
		)
		if clone {
			data, at, stale, hit = s.dataCache.LatestByPrefix(prefix, ttl)
		} else {
			data, at, stale, hit = s.dataCache.LatestByPrefixReadOnly(prefix, ttl)
		}
		if hit {
			return OperationSnapshot{
				Component: component,
				Operation: opName,
				Version:   version,
				Ref:       ref,
				Schema:    schema,
				Data:      data,
				FetchedAt: at,
				TTL:       ttl,
				Cached:    true,
				Stale:     stale,
			}, true
		}
		if version != "" {
			defaultKey := BuildKey(component, opName, version, map[string]any{"input": nil, "params": map[string]any(nil)})
			if clone {
				data, at, stale, hit = s.dataCache.Peek(defaultKey, ttl)
			} else {
				data, at, stale, hit = s.dataCache.PeekReadOnly(defaultKey, ttl)
			}
			if hit {
				return OperationSnapshot{
					Component: component,
					Operation: opName,
					Version:   version,
					Ref:       ref,
					Schema:    schema,
					Data:      data,
					FetchedAt: at,
					TTL:       ttl,
					Cached:    true,
					Stale:     stale,
				}, true
			}
		}
	}
	return OperationSnapshot{}, false
}

// ClearOperationCache removes cached results and in-memory last results for
// component.operation (or all operations of component when operation is empty).
func (s *Service) ClearOperationCache(component, operation string) int {
	if s == nil || component == "" {
		return 0
	}
	removed := 0
	prefix := "fabric:" + component + ":"
	if operation != "" {
		opName, _ := SplitOperationVersion(operation)
		prefix += opName + ":"
	}
	if s.dataCache != nil {
		removed += s.dataCache.DeletePrefix(prefix)
	}
	s.mu.Lock()
	for k := range s.lastResults {
		if operation == "" {
			if strings.HasPrefix(k, component+".") {
				delete(s.lastResults, k)
				removed++
			}
		} else {
			opName, _ := SplitOperationVersion(operation)
			if k == component+"."+opName {
				delete(s.lastResults, k)
				removed++
			}
		}
	}
	s.mu.Unlock()
	return removed
}

func (s *Service) recordDataTrace(opts InvokeOptions, traceID, target string, start time.Time, cached bool, fe *FabricError) {
	if opts.SkipTrace {
		return
	}
	caller := ""
	if opts.Principal != nil {
		caller = opts.Principal.ID
	}
	rec := TraceRecord{
		TraceID:   traceID,
		Kind:      "data",
		Target:    target,
		Caller:    caller,
		StartedAt: start.Format(time.RFC3339),
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    cached,
		Status:    "ok",
	}
	if fe != nil {
		rec.Status = "error"
		rec.ErrorCode = fe.Code
		rec.Error = fe.Message
	}
	s.traces.Record(rec)
}

func toFabricError(err error, component, operation, step string) *FabricError {
	if err == nil {
		return nil
	}
	var fe *FabricError
	if errors.As(err, &fe) {
		cp := *fe
		if cp.Component == "" {
			cp.Component = component
		}
		if cp.Operation == "" {
			cp.Operation = operation
		}
		if cp.Step == "" {
			cp.Step = step
		}
		cp.Message = cred.RedactText(cp.Message)
		return &cp
	}
	code := "EXECUTION_ERROR"
	retryable := false
	if errors.Is(err, context.DeadlineExceeded) {
		code = "TIMEOUT"
		retryable = true
	} else if errors.Is(err, context.Canceled) {
		code = "CANCELED"
	}
	return &FabricError{
		Code:      code,
		Message:   cred.RedactText(err.Error()),
		Component: component,
		Operation: operation,
		Step:      step,
		Retryable: retryable,
	}
}
