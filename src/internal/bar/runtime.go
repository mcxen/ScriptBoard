package bar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
	"github.com/MoeForge/moejs/eventloop"
	"github.com/MoeForge/moejs/webapi"

	"scriptboard/src/internal/boardhealth"
	"scriptboard/src/internal/cache"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/notify"
)

// barFetchTimeout bounds one network read a component's script awaits. Long
// enough for live multi-provider aggregators (such as Magpie /v1/magpie/quotas)
// while still bounding hung sockets.
const barFetchTimeout = 25 * time.Second

type barModKey struct {
	id  string
	h1  uint64
	h2  uint64
	len int
}

const (
	barModCacheCap         = 8
	barModMaxCacheableSize = 256 << 10
)

var (
	barModSeed1 = maphash.MakeSeed()
	barModSeed2 = maphash.MakeSeed()

	barModMu    sync.RWMutex
	barModCache = map[barModKey]*moejs.Module{}
	barModOrder []barModKey
)

// ClearModuleCache drops cached compiled .bar ES modules under memory pressure.
func ClearModuleCache() {
	barModMu.Lock()
	clear(barModCache)
	barModOrder = barModOrder[:0]
	barModMu.Unlock()
}

func compileBarModule(id, script string) (*moejs.Module, error) {
	if len(script) > barModMaxCacheableSize {
		return moejs.Compile(id+".js", script)
	}
	key := barModKey{
		id:  id,
		h1:  maphash.String(barModSeed1, script),
		h2:  maphash.String(barModSeed2, script),
		len: len(script),
	}
	barModMu.RLock()
	if mod, ok := barModCache[key]; ok {
		barModMu.RUnlock()
		return mod, nil
	}
	barModMu.RUnlock()

	mod, err := moejs.Compile(id+".js", script)
	if err != nil {
		return nil, err
	}
	barModMu.Lock()
	barModCache[key] = mod
	found := false
	for i, k := range barModOrder {
		if k == key {
			copy(barModOrder[i:], barModOrder[i+1:])
			barModOrder[len(barModOrder)-1] = key
			found = true
			break
		}
	}
	if !found {
		barModOrder = append(barModOrder, key)
	}
	for len(barModOrder) > barModCacheCap {
		ev := barModOrder[0]
		copy(barModOrder, barModOrder[1:])
		barModOrder = barModOrder[:len(barModOrder)-1]
		delete(barModCache, ev)
	}
	barModMu.Unlock()
	return mod, nil
}

// CommandBridge connects .bar components to host-managed CLI/shell commands and history.
type CommandBridge interface {
	Run(ctx context.Context, id string, params map[string]string) (cmdrun.Record, error)
	Latest(id string) (cmdrun.Record, bool, error)
	History(id string, limit int) ([]cmdrun.Record, error)
	Style(id string) (*cmdrun.DisplayStyle, bool)
}

// Options configures a running .bar Instance.
type Options struct {
	DesktopPinned         bool
	DisableDesktopControl bool
	OnDesktopChange       func(bool)

	BoardStatus    *boardhealth.Snapshot
	Client         *http.Client
	Inputs         map[string]string
	Lang           string
	Theme          string
	Vibrancy       bool
	Offline        bool
	DataDir        string
	SourceCache    *cache.Store
	TaskDir        string
	MockTask       json.RawMessage
	Cookies        *CookieJar
	Storage        *KVStore
	Commands       CommandBridge
	Credentials    *cred.Manager
	OnUpdate       func(Snapshot)
	OnOpenURL      func(string)
	OnCopyText     func(string)
	OnDetail       func()
	OnDetailParams func(params any) bool
	OnOpenSettings func(section string)
	OnNotify       func(context.Context, notify.Message) <-chan error
}

// Instance runs a single parsed .bar component in its own moejs runtime and
// event loop. Its public methods are safe to call from any goroutine.
type Instance struct {
	spec           Spec
	rt             *moejs.Runtime
	loop           *eventloop.Loop
	web            *webapi.API
	cookies        *CookieJar
	storage        *KVStore
	task           *taskBridge
	commands       CommandBridge
	creds          *cred.Manager
	mediaClient    *http.Client
	ctx            context.Context
	cancel         context.CancelFunc
	remove         func()
	onUpdate       func(Snapshot)
	onOpenURL      func(string)
	onCopyText     func(string)
	onDetail       func()
	onDetailParams func(params any) bool
	onOpenSettings func(section string)
	onNotify       func(context.Context, notify.Message) <-chan error

	mu             sync.RWMutex
	desktop        desktopBinding
	boardStatus    *boardhealth.Snapshot
	inputs         map[string]string
	lang           string
	theme          string
	vibrancy       bool
	offline        bool
	snap           Snapshot
	asyncErr       string
	logs           []string
	closed         bool
	rendering      bool
	notifying      bool
	schedIdle      chan struct{}
	schedSeq       uint64
	doneSchedSeq   uint64
	detailSeq      uint64
	schedManual    bool
	pendingManual  bool
	runHadFetchErr bool
	// asyncMu/asyncN/asyncIdle track detached host async work (e.g.
	// $metrix.resource / $metrix.fetchJSON started by an action whose Promise
	// is not returned). WaitIdle drains these so MCP step loops do not return
	// while a detail skeleton is still loading. asyncMu is independent of mu
	// to avoid re-entrant locking from JS native callbacks.
	asyncMu   sync.Mutex
	asyncN    int
	asyncIdle chan struct{}
	// renderQueued is set while a coalesced re-render waits for the loop:
	// script code invalidates several times per update (a fetch settling, a
	// nav push, a detail merge), and each render costs the host a panel
	// rebuild.
	renderQueued       atomic.Bool
	sourceTimersPaused atomic.Bool
	// langValue is the lock-free live language read by the $metrix.lang getter
	// from the JS event-loop goroutine. It mirrors mu-protected lang so a JS
	// native callback never re-enters inst.mu while the loop goroutine may
	// already hold it.
	langValue atomic.Value

	// Loop-goroutine-only references kept rooted via AddLiveRoots.
	sourceRun moejs.Value
	defObj    moejs.Value
	actions   map[string]*moejs.Object
}

func normalizeBarTheme(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		return "dark"
	}
}

// normalizeBarLang keeps the live $metrix.lang getter non-empty. The render
// env independently defaults an empty lang to "en"; the $metrix helper layer
// has always fallen back to Chinese, so it keeps "zh" here.
func normalizeBarLang(lang string) string {
	lang = strings.TrimSpace(lang)
	if lang == "" {
		return "zh"
	}
	return lang
}

// langSnapshot is safe to call from JS native callbacks on the event-loop
// goroutine without taking inst.mu (which render paths may already hold).
func (inst *Instance) langSnapshot() string {
	if inst == nil {
		return "zh"
	}
	if v, ok := inst.langValue.Load().(string); ok && v != "" {
		return v
	}
	inst.mu.RLock()
	lang := inst.lang
	inst.mu.RUnlock()
	return normalizeBarLang(lang)
}

// NewInstance compiles spec.Script, boots its event loop + webapi + persistent
// CookieJar/KVStore, performs an initial render, and kicks off scheduled(env).
func NewInstance(spec Spec, opts Options) (*Instance, error) {
	if strings.TrimSpace(spec.Script) == "" {
		return nil, errors.New("bar: empty script")
	}
	mod, err := compileBarModule(spec.ID, spec.Script)
	if err != nil {
		return nil, fmt.Errorf("bar compile %s: %w", spec.ID, err)
	}
	storedSpec := spec
	storedSpec.Script = ""
	cookies := opts.Cookies
	if cookies == nil {
		var cookiePath string
		if opts.DataDir != "" {
			cookiePath = filepath.Join(opts.DataDir, "cookies.json")
		}
		if cookies, err = NewCookieJar(cookiePath); err != nil {
			return nil, fmt.Errorf("bar cookies %s: %w", spec.ID, err)
		}
	}
	storage := opts.Storage
	if storage == nil {
		var storagePath string
		if opts.DataDir != "" {
			storagePath = filepath.Join(opts.DataDir, "storage.json")
		}
		if storage, err = NewKVStore(storagePath); err != nil {
			return nil, fmt.Errorf("bar storage %s: %w", spec.ID, err)
		}
	}

	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: 32 << 20})

	baseClient := opts.Client
	if baseClient == nil {
		baseClient = &http.Client{Timeout: barFetchTimeout}
	}
	clientCopy := *baseClient
	// A component's fetches are background reads drawn in a popover: on a bad
	// network they must give up early and let the script show its cached state
	// instead of holding the "refreshing" spinner for the host's full timeout.
	if clientCopy.Timeout <= 0 || clientCopy.Timeout > barFetchTimeout {
		clientCopy.Timeout = barFetchTimeout
	}
	clientCopy.Jar = cookies

	instCtx, cancel := context.WithCancel(context.Background())
	inst := &Instance{
		desktop:        desktopBinding{pinned: opts.DesktopPinned, disabled: opts.DisableDesktopControl, change: opts.OnDesktopChange},
		boardStatus:    opts.BoardStatus,
		spec:           storedSpec,
		rt:             rt,
		cookies:        cookies,
		storage:        storage,
		commands:       opts.Commands,
		creds:          opts.Credentials,
		ctx:            instCtx,
		cancel:         cancel,
		onUpdate:       opts.OnUpdate,
		onOpenURL:      opts.OnOpenURL,
		onCopyText:     opts.OnCopyText,
		onDetail:       opts.OnDetail,
		onDetailParams: opts.OnDetailParams,
		onOpenSettings: opts.OnOpenSettings,
		onNotify:       opts.OnNotify,
		inputs:         MergeInputs(spec, opts.Inputs),
		lang:           opts.Lang,
		theme:          normalizeBarTheme(opts.Theme),
		vibrancy:       opts.Vibrancy,
		offline:        opts.Offline,
		actions:        map[string]*moejs.Object{},
	}
	inst.langValue.Store(normalizeBarLang(opts.Lang))

	if spec.TaskPerm {
		inst.task = &taskBridge{dir: opts.TaskDir, copyText: opts.OnCopyText}
		if len(opts.MockTask) > 0 {
			inst.task.dir = ""
			if err := inst.task.decode(opts.MockTask); err != nil {
				cancel()
				return nil, fmt.Errorf("mockTask: %w", err)
			}
		}
	}
	httpClient := &clientCopy
	if opts.Credentials != nil && len(spec.Credentials) > 0 {
		opts.Credentials.RegisterSpecs(spec.ID, spec.Credentials)
		seedCredsToCookieJar(opts.Credentials, spec.Credentials, cookies)
		httpClient = opts.Credentials.WrapClient(&clientCopy, spec.Credentials, func(_ cred.Spec, p cred.SecretPayload) {
			syncCredCookiesToJar(cookies, p.Cookies)
		})
	}

	loop, err := eventloop.New(rt, eventloop.Options{
		OnError: func(err error) {
			if err == nil {
				return
			}
			inst.recordError(err.Error())
		},
	})
	if err != nil {
		return nil, fmt.Errorf("bar eventloop %s: %w", spec.ID, err)
	}
	inst.loop = loop

	// Keep the default export object and active UI callback functions rooted.
	inst.remove = rt.AddLiveRoots(func(add func(moejs.Value)) {
		inst.mu.RLock()
		defer inst.mu.RUnlock()
		if !inst.defObj.IsUndefined() && !inst.defObj.IsNull() {
			add(inst.defObj)
		}
		if inst.sourceRun.IsObject() {
			add(inst.sourceRun)
		}
		for _, fn := range inst.actions {
			if fn != nil {
				add(engine.ObjectValue(fn))
			}
		}
	})

	loggedClient := *httpClient
	loggedClient.Transport = &barLoggingTransport{base: httpClient.Transport, inst: inst}
	inst.mediaClient = httpClient

	api, err := webapi.Install(loop, webapi.Options{
		Client: &loggedClient,
		Allow: func(req *http.Request) error {
			if inst.isOffline() {
				err := errors.New("offline mode is enabled")
				inst.markFetchErr()
				inst.appendLogAndNotify(fmt.Sprintf("[%s] [error] blocked %s %s -> %v", time.Now().Format("15:04:05"), req.Method, sanitizeLogURL(req.URL), err))
				return err
			}
			if err := OriginAllowed(req.URL.String(), spec.Permissions); err != nil {
				inst.markFetchErr()
				inst.appendLogAndNotify(fmt.Sprintf("[%s] [error] blocked %s %s -> %v", time.Now().Format("15:04:05"), req.Method, sanitizeLogURL(req.URL), err))
				return err
			}
			return nil
		},
	})
	if err != nil {
		if inst.remove != nil {
			inst.remove()
		}
		return nil, fmt.Errorf("bar webapi %s: %w", spec.ID, err)
	}
	inst.web = api

	if err := inst.installGlobals(); err != nil {
		inst.Close()
		return nil, err
	}

	inst.sourceRun, err = installSources(rt, spec, inst, opts)
	if err != nil {
		inst.Close()
		return nil, err
	}

	if err := loop.Start(); err != nil {
		inst.Close()
		return nil, fmt.Errorf("bar start %s: %w", spec.ID, err)
	}

	ready := make(chan error, 1)
	ok := loop.RunOnLoop(func(r *moejs.Runtime) {
		if err := r.Load(mod); err != nil {
			ready <- fmt.Errorf("bar load %s: %w", spec.ID, err)
			return
		}
		defVal, hasDef := r.Export("default")
		if !hasDef || defVal.IsUndefined() || defVal.IsNull() {
			ready <- fmt.Errorf("bar %s: default export missing", spec.ID)
			return
		}
		inst.mu.Lock()
		inst.defObj = defVal
		inst.mu.Unlock()

		if inst.task != nil {
			inst.task.refresh(time.Now())
		}
		inst.renderNow(r)
		inst.Refresh()
		ready <- nil
	})
	if !ok {
		inst.Close()
		return nil, errors.New("bar loop terminated before startup")
	}
	if err := <-ready; err != nil {
		inst.Close()
		return nil, err
	}
	if inst.task != nil && inst.task.dir != "" {
		go inst.watchTask()
	}
	return inst, nil
}

func (inst *Instance) installGlobals() error {
	return installBarGlobals(
		inst.rt,
		inst.spec,
		inst.cookies,
		inst.storage,
		inst.task,
		inst.loop,
		inst.ctx,
		inst.commands,
		inst.creds,
		inst.sendNotification,
		func(raw string) {
			if inst.onCopyText != nil {
				inst.onCopyText(raw)
			}
		},
		func(raw string) {
			if inst.onOpenURL != nil {
				inst.onOpenURL(raw)
			}
		},
		func(params any) bool {
			return inst.handleOpenDetail(params)
		},
		func(section string) {
			if inst.onOpenSettings != nil {
				inst.onOpenSettings(section)
			}
		},
		func() {
			if !inst.rendering {
				inst.requestRender()
			}
		},
		inst.appendLog,
		inst.langSnapshot,
		inst.trackAsync,
	)
}

// handleOpenDetail notifies the component's onDetail hook and the host bridge.
// It reports whether the host considers a detail surface already active (e.g. a
// standalone detail window is open), so scripts can decide between a quiet
// master-detail link and their own lightweight preview.
func (inst *Instance) handleOpenDetail(params any) bool {
	if inst == nil {
		return false
	}
	inst.detailSeq++
	inst.mu.RLock()
	defVal := inst.defObj
	inst.mu.RUnlock()
	if !defVal.IsUndefined() && !defVal.IsNull() {
		if fn, err := inst.rt.Get(defVal, "onDetail"); err == nil && engine.IsCallable(fn) {
			argVal, err := inst.rt.FromGo(params)
			if err != nil {
				argVal = moejs.Undefined()
			}
			envVal, envErr := inst.envValue(inst.rt)
			if envErr != nil {
				envVal = moejs.Undefined()
			}
			if _, callErr := inst.rt.CallFunction(fn, defVal, argVal, envVal); callErr != nil {
				inst.recordError(callErr.Error())
			}
			inst.renderNow(inst.rt)
		}
	}
	if inst.onDetailParams != nil {
		return inst.onDetailParams(params)
	}
	if inst.onDetail != nil {
		inst.onDetail()
	}
	return false
}

func (inst *Instance) inputsSnapshot() map[string]string {
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return maps.Clone(inst.inputs)
}

// AuthMediaClient returns an HTTP client bound to the component's CookieJar
// (and credentials when configured) after enforcing OriginAllowed against
// sp.Permissions. When credID is non-empty, requests targeting a matching
// credential also carry its credential header/cookies.
func AuthMediaClient(sp Spec, cookies *CookieJar, creds *cred.Manager, base *http.Client, rawURL, credID string) (*http.Client, error) {
	if err := OriginAllowed(rawURL, sp.Permissions); err != nil {
		return nil, err
	}
	var c http.Client
	if base != nil {
		c = *base
	} else {
		c = http.Client{Timeout: barFetchTimeout}
	}
	if c.Timeout <= 0 || c.Timeout > barFetchTimeout {
		c.Timeout = barFetchTimeout
	}
	if cookies != nil {
		c.Jar = cookies
	}
	selectedCreds := sp.Credentials
	if id := strings.TrimSpace(credID); id != "" && creds != nil {
		var matched []cred.Spec
		for _, cs := range sp.Credentials {
			if cs.ID == id {
				matched = append(matched, cs)
			}
		}
		if len(matched) > 0 {
			selectedCreds = matched
		}
	}
	if creds != nil && len(selectedCreds) > 0 {
		return creds.WrapClient(&c, selectedCreds, func(_ cred.Spec, p cred.SecretPayload) {
			if cookies != nil {
				syncCredCookiesToJar(cookies, p.Cookies)
			}
		}), nil
	}
	return &c, nil
}

// AuthMediaClient returns the component-scoped authenticated HTTP client for
// rawURL after verifying rawURL matches spec.Permissions.
func (inst *Instance) AuthMediaClient(rawURL, credID string) (*http.Client, error) {
	if inst == nil {
		return nil, errors.New("bar instance unavailable")
	}
	return AuthMediaClient(inst.spec, inst.cookies, inst.creds, inst.mediaClient, rawURL, credID)
}

func (inst *Instance) markFetchErr() {
	if inst == nil {
		return
	}
	inst.mu.Lock()
	inst.runHadFetchErr = true
	inst.mu.Unlock()
}

func (inst *Instance) appendLog(line string) {
	if inst == nil {
		return
	}
	inst.mu.Lock()
	inst.logs = append(inst.logs, line)
	if len(inst.logs) > 64 {
		inst.logs = append([]string(nil), inst.logs[len(inst.logs)-64:]...)
	}
	inst.snap.Logs = append([]string(nil), inst.logs...)
	inst.mu.Unlock()
}

func (inst *Instance) appendLogAndNotify(line string) {
	if inst == nil {
		return
	}
	inst.appendLog(line)
	inst.notifyUpdate()
}

type barLoggingTransport struct {
	base http.RoundTripper
	inst *Instance
}

func (inst *Instance) isManualRun() bool {
	if inst == nil {
		return false
	}
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return inst.schedManual
}

func (t *barLoggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	if t.inst != nil && req != nil {
		trigger := cred.TriggerAuto
		if t.inst.isManualRun() {
			trigger = cred.TriggerManualRefresh
		}
		ctx := cred.WithTrigger(req.Context(), trigger)
		ctx = cred.WithSourcePlugin(ctx, t.inst.spec.ID)
		req = req.Clone(ctx)
	}
	start := time.Now()
	resp, err := base.RoundTrip(req)
	durMs := time.Since(start).Milliseconds()
	urlStr := sanitizeLogURL(req.URL)
	if err != nil {
		t.inst.markFetchErr()
		t.inst.appendLogAndNotify(fmt.Sprintf("[%s] [error] %s %s -> %v (%dms)", time.Now().Format("15:04:05"), req.Method, urlStr, cred.RedactText(err.Error()), durMs))
		return nil, err
	}
	if resp != nil && resp.StatusCode >= 400 {
		t.inst.markFetchErr()
		t.inst.appendLogAndNotify(fmt.Sprintf("[%s] [error] %s %s -> HTTP %s (%dms)", time.Now().Format("15:04:05"), req.Method, urlStr, resp.Status, durMs))
	} else if resp != nil {
		t.inst.appendLog(fmt.Sprintf("[%s] %s %s -> %d (%dms)", time.Now().Format("15:04:05"), req.Method, urlStr, resp.StatusCode, durMs))
	}
	return resp, nil
}

func sanitizeLogURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	cp := *u
	cp.User = nil
	if cp.RawQuery != "" {
		q := cp.Query()
		changed := false
		for k := range q {
			lk := strings.ToLower(k)
			if strings.Contains(lk, "key") || strings.Contains(lk, "token") || strings.Contains(lk, "secret") ||
				strings.Contains(lk, "pass") || strings.Contains(lk, "auth") || strings.Contains(lk, "ticket") ||
				strings.Contains(lk, "code") || strings.Contains(lk, "cookie") || strings.Contains(lk, "session") ||
				strings.Contains(lk, "sig") || strings.Contains(lk, "saml") || strings.Contains(lk, "jwt") {
				q.Set(k, "***")
				changed = true
			}
		}
		if changed {
			cp.RawQuery = q.Encode()
		}
	}
	return cp.String()
}

// ClearLogs empties captured debug logs on the running instance and updates its snapshot.
func (inst *Instance) ClearLogs() {
	if inst == nil {
		return
	}
	inst.mu.Lock()
	inst.logs = nil
	inst.snap.Logs = nil
	inst.mu.Unlock()
	inst.notifyUpdate()
}

func (inst *Instance) sendNotification(msg notify.Message) (moejs.Value, error) {
	if inst.rendering {
		return moejs.Undefined(), errors.New("send notifications from scheduled or actions, not render")
	}
	if inst.onNotify == nil {
		return moejs.Undefined(), errors.New("notifications unavailable in this host")
	}
	if inst.notifying {
		return moejs.Undefined(), errors.New("notification delivery already pending")
	}
	done := inst.onNotify(inst.ctx, msg)
	inst.notifying = done != nil
	promise, settle := inst.loop.NewPromise()
	complete := func(err error) {
		settle(func(rt *moejs.Runtime) (moejs.Value, error) {
			inst.notifying = false
			if err != nil {
				return moejs.Undefined(), err
			}
			return rt.FromGo(true)
		})
	}
	if done == nil {
		complete(nil)
	} else {
		go func() {
			select {
			case err := <-done:
				complete(err)
			case <-inst.ctx.Done():
			}
		}()
	}
	return promise, nil
}

func installBarGlobals(
	rt *moejs.Runtime,
	spec Spec,
	cookies *CookieJar,
	storage *KVStore,
	task *taskBridge,
	loop *eventloop.Loop,
	ctx context.Context,
	commands CommandBridge,
	creds *cred.Manager,
	onNotify func(notify.Message) (moejs.Value, error),
	onCopy func(string),
	onOpen func(string),
	onDetail func(params any) bool,
	onOpenSettings func(section string),
	onInvalidate func(),
	onLog func(string),
	getLang func() string,
	trackAsync func(int),
) error {
	if getLang == nil {
		getLang = func() string { return "zh" }
	}
	if trackAsync == nil {
		trackAsync = func(int) {}
	}
	logFn := func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		parts := make([]string, 0, len(args))
		for i := range args {
			s, err := r.ToString(moejs.Arg(args, i))
			if err != nil {
				return moejs.Undefined(), err
			}
			parts = append(parts, s.GoString())
		}
		if onLog != nil {
			onLog(strings.Join(parts, " "))
		}
		return moejs.Undefined(), nil
	}

	storageAPI := map[string]any{
		"get": rt.Function("get", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return moejs.Null(), nil
			}
			k, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			v, ok := storage.Get(k.GoString())
			if !ok {
				return moejs.Null(), nil
			}
			return moejs.String(v), nil
		}),
		"set": rt.Function("set", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return moejs.Undefined(), nil
			}
			k, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			v, err := r.ToString(moejs.Arg(args, 1))
			if err != nil {
				return moejs.Undefined(), err
			}
			if err := storage.Set(k.GoString(), v.GoString()); err != nil {
				return moejs.Undefined(), err
			}
			return moejs.Undefined(), nil
		}),
		"delete": rt.Function("delete", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return moejs.Undefined(), nil
			}
			k, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			return moejs.Undefined(), storage.Delete(k.GoString())
		}),
		"clear": rt.Function("clear", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return moejs.Undefined(), nil
			}
			return moejs.Undefined(), storage.Clear()
		}),
		"keys": rt.Function("keys", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return rt.FromGo([]string{})
			}
			return rt.FromGo(storage.Keys())
		}),
		// getJSON parses a stored JSON string; missing/corrupt values return
		// the caller-supplied fallback (second arg, default null).
		"getJSON": rt.Function("getJSON", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			fallback := moejs.Arg(args, 1)
			if storage == nil {
				return fallback, nil
			}
			k, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			raw, ok := storage.Get(k.GoString())
			if !ok || strings.TrimSpace(raw) == "" {
				return fallback, nil
			}
			v, err := rt.ParseJSONString(raw)
			if err != nil {
				return fallback, nil
			}
			return v, nil
		}),
		// setJSON serializes value with JSON.stringify and stores it. An
		// explicit undefined cannot be serialized to a JSON string and removes
		// the key; null is stored as the literal "null".
		"setJSON": rt.Function("setJSON", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if storage == nil {
				return moejs.Undefined(), nil
			}
			k, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			key := k.GoString()
			val := moejs.Arg(args, 1)
			if val.IsUndefined() {
				return moejs.Undefined(), storage.Delete(key)
			}
			b, err := rt.AppendJSON(nil, val)
			if err != nil {
				return moejs.Undefined(), err
			}
			if len(b) == 0 || string(b) == "undefined" {
				return moejs.Undefined(), storage.Delete(key)
			}
			return moejs.Undefined(), storage.Set(key, string(b))
		}),
	}

	cookiesAPI := map[string]any{
		"get": rt.Function("get", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			rawURL := strings.TrimSpace(s.GoString())
			if err := OriginAllowed(rawURL, spec.Permissions); err != nil {
				return moejs.Undefined(), err
			}
			out := map[string]string{}
			if cookies != nil {
				if u, err := url.Parse(rawURL); err == nil {
					for _, c := range cookies.Cookies(u) {
						out[c.Name] = c.Value
					}
				}
			}
			return rt.FromGo(out)
		}),
		"header": rt.Function("header", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			rawURL := strings.TrimSpace(s.GoString())
			if err := OriginAllowed(rawURL, spec.Permissions); err != nil {
				return moejs.Undefined(), err
			}
			if cookies == nil {
				return moejs.String(""), nil
			}
			return moejs.String(cookies.HeaderFor(rawURL)), nil
		}),
		"set": rt.Function("set", 3, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if cookies == nil {
				return moejs.Undefined(), nil
			}
			us, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			rawURL := strings.TrimSpace(us.GoString())
			if err := OriginAllowed(rawURL, spec.Permissions); err != nil {
				return moejs.Undefined(), err
			}
			u, err := url.Parse(rawURL)
			if err != nil || u.Hostname() == "" {
				return moejs.Undefined(), errors.New("invalid url")
			}
			ns, err := r.ToString(moejs.Arg(args, 1))
			if err != nil {
				return moejs.Undefined(), err
			}
			vs, err := r.ToString(moejs.Arg(args, 2))
			if err != nil {
				return moejs.Undefined(), err
			}
			host := strings.ToLower(u.Hostname())
			sc := StoredCookie{
				Name:   strings.TrimSpace(ns.GoString()),
				Value:  vs.GoString(),
				Domain: host,
				Path:   "/",
				Secure: strings.EqualFold(u.Scheme, "https"),
			}
			if len(args) >= 4 && !moejs.Arg(args, 3).IsUndefined() && !moejs.Arg(args, 3).IsNull() {
				rawOpts, err := rt.ToGo(moejs.Arg(args, 3))
				if err != nil {
					return moejs.Undefined(), err
				}
				if om, ok := rawOpts.(map[string]any); ok {
					if p, ok := om["path"].(string); ok && strings.HasPrefix(p, "/") {
						sc.Path = p
					}
					if d, ok := om["domain"].(string); ok && strings.TrimSpace(d) != "" {
						dom := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(d), "."))
						if host != dom && (!strings.Contains(dom, ".") || !strings.HasSuffix(host, "."+dom)) {
							return moejs.Undefined(), fmt.Errorf("cookie domain %q does not match %q", d, host)
						}
						sc.Domain = "." + dom
					}
					if b, ok := om["secure"].(bool); ok {
						sc.Secure = b
					}
					if b, ok := om["httpOnly"].(bool); ok {
						sc.HttpOnly = b
					}
					if ma, ok := toFloat64(om["maxAge"]); ok {
						if ma <= 0 {
							_, err := cookies.Delete(sc.Domain, sc.Name, sc.Path)
							return moejs.Undefined(), err
						}
						sc.Expires = time.Now().Add(time.Duration(ma) * time.Second)
					}
				}
			}
			return moejs.Undefined(), cookies.Set(sc)
		}),
		"delete": rt.Function("delete", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if cookies == nil {
				return moejs.Undefined(), nil
			}
			us, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			rawURL := strings.TrimSpace(us.GoString())
			if err := OriginAllowed(rawURL, spec.Permissions); err != nil {
				return moejs.Undefined(), err
			}
			u, err := url.Parse(rawURL)
			if err != nil || u.Hostname() == "" {
				return moejs.Undefined(), errors.New("invalid url")
			}
			ns, err := r.ToString(moejs.Arg(args, 1))
			if err != nil {
				return moejs.Undefined(), err
			}
			_, err = cookies.DeleteForHost(u.Hostname(), ns.GoString())
			return moejs.Undefined(), err
		}),
		"clear": rt.Function("clear", 0, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if cookies == nil {
				return moejs.Undefined(), nil
			}
			arg := moejs.Arg(args, 0)
			if arg.IsUndefined() || arg.IsNull() {
				return moejs.Undefined(), cookies.Clear("")
			}
			us, err := r.ToString(arg)
			if err != nil {
				return moejs.Undefined(), err
			}
			rawURL := strings.TrimSpace(us.GoString())
			if rawURL == "" {
				return moejs.Undefined(), cookies.Clear("")
			}
			if err := OriginAllowed(rawURL, spec.Permissions); err != nil {
				return moejs.Undefined(), err
			}
			u, err := url.Parse(rawURL)
			if err != nil || u.Hostname() == "" {
				return moejs.Undefined(), errors.New("invalid url")
			}
			_, err = cookies.DeleteForHost(u.Hostname(), "")
			return moejs.Undefined(), err
		}),
	}

	commandAPI := map[string]any{
		"run": rt.Function("run", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			cmdID := strings.TrimSpace(s.GoString())
			if err := CommandAllowed(cmdID, spec.CommandPerms); err != nil {
				return moejs.Undefined(), err
			}
			if commands == nil || loop == nil {
				return moejs.Undefined(), errors.New("command bridge unavailable")
			}
			var params map[string]string
			if len(args) >= 2 && !moejs.Arg(args, 1).IsUndefined() && !moejs.Arg(args, 1).IsNull() {
				rawParams, err := rt.ToGo(moejs.Arg(args, 1))
				if err != nil {
					return moejs.Undefined(), err
				}
				if pm, ok := rawParams.(map[string]any); ok {
					params = make(map[string]string, len(pm))
					for k, v := range pm {
						if v != nil {
							params[k] = fmt.Sprint(v)
						}
					}
				}
			}
			runCtx := ctx
			if runCtx == nil {
				runCtx = context.Background()
			}
			p, settle := loop.NewPromise()
			go func() {
				rec, runErr := commands.Run(runCtx, cmdID, params)
				settle(func(rt2 *moejs.Runtime) (moejs.Value, error) {
					if runErr != nil {
						return moejs.Undefined(), runErr
					}
					return rt2.FromGo(rec)
				})
			}()
			return p, nil
		}),
		"latest": rt.Function("latest", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			cmdID := strings.TrimSpace(s.GoString())
			if err := CommandAllowed(cmdID, spec.CommandPerms); err != nil {
				return moejs.Undefined(), err
			}
			if commands == nil {
				return moejs.Null(), nil
			}
			rec, ok, err := commands.Latest(cmdID)
			if err != nil {
				return moejs.Undefined(), err
			}
			if !ok {
				return moejs.Null(), nil
			}
			return rt.FromGo(rec)
		}),
		"history": rt.Function("history", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			cmdID := strings.TrimSpace(s.GoString())
			if err := CommandAllowed(cmdID, spec.CommandPerms); err != nil {
				return moejs.Undefined(), err
			}
			if commands == nil {
				return rt.FromGo([]cmdrun.Record{})
			}
			limit := 30
			if len(args) >= 2 && !moejs.Arg(args, 1).IsUndefined() && !moejs.Arg(args, 1).IsNull() {
				if n, nerr := r.ToNumber(moejs.Arg(args, 1)); nerr == nil && n > 0 {
					limit = int(n)
				}
			}
			if limit > 200 {
				limit = 200
			}
			recs, err := commands.History(cmdID, limit)
			if err != nil {
				return moejs.Undefined(), err
			}
			if recs == nil {
				recs = []cmdrun.Record{}
			}
			return rt.FromGo(recs)
		}),
		"style": rt.Function("style", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			cmdID := strings.TrimSpace(s.GoString())
			if err := CommandAllowed(cmdID, spec.CommandPerms); err != nil {
				return moejs.Undefined(), err
			}
			if commands == nil {
				return moejs.Null(), nil
			}
			st, ok := commands.Style(cmdID)
			if !ok || st == nil {
				return moejs.Null(), nil
			}
			return rt.FromGo(st)
		}),
		"resolve": rt.Function("resolve", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			cmdID := strings.TrimSpace(s.GoString())
			if err := CommandAllowed(cmdID, spec.CommandPerms); err != nil {
				return moejs.Undefined(), err
			}
			var style *cmdrun.DisplayStyle
			if commands != nil {
				style, _ = commands.Style(cmdID)
			}
			rec := cmdrun.Record{CommandID: cmdID, OK: true}
			if len(args) >= 2 && !moejs.Arg(args, 1).IsUndefined() && !moejs.Arg(args, 1).IsNull() {
				rawRec, err := rt.ToGo(moejs.Arg(args, 1))
				if err != nil {
					return moejs.Undefined(), err
				}
				b, err := json.Marshal(rawRec)
				if err != nil {
					return moejs.Undefined(), err
				}
				if err := json.Unmarshal(b, &rec); err != nil {
					return moejs.Undefined(), err
				}
				if rec.CommandID == "" {
					rec.CommandID = cmdID
				}
			} else if commands != nil {
				if latest, ok, err := commands.Latest(cmdID); err == nil && ok {
					rec = latest
				}
			}
			return rt.FromGo(style.ResolveRecord(rec))
		}),
	}

	findCredTarget := func(r *moejs.Realm, arg moejs.Value) (cred.Spec, error) {
		credID := ""
		if !arg.IsUndefined() && !arg.IsNull() {
			s, err := r.ToString(arg)
			if err != nil {
				return cred.Spec{}, err
			}
			credID = strings.TrimSpace(s.GoString())
			if credID == "undefined" || credID == "null" {
				credID = ""
			}
		}
		if credID == "" {
			if len(spec.Credentials) == 1 {
				return spec.Credentials[0], nil
			}
			if len(spec.Credentials) == 0 {
				return cred.Spec{}, errors.New("no credentials declared in <credentials>")
			}
			ids := make([]string, 0, len(spec.Credentials))
			for _, cs := range spec.Credentials {
				ids = append(ids, cs.ID)
			}
			return cred.Spec{}, fmt.Errorf("credential id is required when multiple credentials are declared (available: %s)", strings.Join(ids, ", "))
		}
		for _, cs := range spec.Credentials {
			if cs.ID == credID {
				return cs, nil
			}
		}
		return cred.Spec{}, fmt.Errorf("credential %q is not declared in <credentials>", credID)
	}

	runtimeDataFor := func(target cred.Spec) cred.RuntimeData {
		if creds != nil {
			if data, ok := creds.RuntimeDataOf(target.ID); ok {
				return data
			}
		}
		return cred.BuildRuntimeData(cred.Record{Spec: target, Status: cred.StatusMissing}, cred.SecretPayload{}, false)
	}

	// Single-flight JS Promise cache per credential ID (event-loop goroutine only):
	// concurrent login()/ensureReady()/refresh() calls reuse the exact same Promise.
	inflightPromises := map[string]moejs.Value{}

	runCredPromise := func(r *moejs.Realm, args []moejs.Value, mode string) (moejs.Value, error) {
		if creds == nil || loop == nil {
			return moejs.Undefined(), errors.New("credential provider unavailable")
		}
		var idArg moejs.Value = moejs.Undefined()
		var optsMap map[string]any
		if len(args) >= 1 && !args[0].IsUndefined() && !args[0].IsNull() {
			if raw0, err := rt.ToGo(args[0]); err == nil {
				if m, ok := raw0.(map[string]any); ok {
					optsMap = m
				} else {
					idArg = args[0]
				}
			} else {
				idArg = args[0]
			}
		}
		if len(args) >= 2 && !args[1].IsUndefined() && !args[1].IsNull() {
			if raw1, err := rt.ToGo(args[1]); err == nil {
				if m, ok := raw1.(map[string]any); ok {
					optsMap = m
				}
			}
		}
		if idArg.IsUndefined() && optsMap != nil {
			if rawID, ok := optsMap["id"].(string); ok && strings.TrimSpace(rawID) != "" {
				idArg = moejs.String(strings.TrimSpace(rawID))
			}
		}
		target, err := findCredTarget(r, idArg)
		if err != nil {
			return moejs.Undefined(), err
		}
		if mode == "ensureReady" {
			if rec, ok := creds.Get(target.ID); ok && rec.Status == cred.StatusReady && rec.HasSecret && !rec.Expired {
				p, settle := loop.NewPromise()
				settle(func(rt2 *moejs.Runtime) (moejs.Value, error) {
					return rt2.FromGo(runtimeDataFor(target))
				})
				return p, nil
			}
		}
		if existing, ok := inflightPromises[target.ID]; ok {
			return existing, nil
		}

		acqOpts := cred.AcquireOptions{
			Source:       "js_login",
			SourcePlugin: spec.ID,
		}
		switch mode {
		case "login":
			acqOpts.Trigger = cred.TriggerUserLogin
			acqOpts.ForceInteractive = true
		case "ensureReady":
			acqOpts.Trigger = cred.TriggerManualRefresh
			acqOpts.ForceInteractive = false
			if target.Recover.ShouldTrySilent() {
				t := true
				acqOpts.SilentOverride = &t
			}
		case "refresh":
			acqOpts.Trigger = cred.TriggerManualRefresh
			acqOpts.ForceInteractive = true
			if target.Recover.ShouldTrySilent() {
				t := true
				acqOpts.SilentOverride = &t
			}
		}
		if optsMap != nil {
			if b, ok := optsMap["silent"].(bool); ok {
				acqOpts.SilentOverride = &b
			}
			if b, ok := optsMap["interactive"].(bool); ok {
				acqOpts.AllowInteractive = &b
				if b {
					acqOpts.ForceInteractive = true
				}
			}
			if b, ok := optsMap["force"].(bool); ok {
				acqOpts.ForceInteractive = b
			}
			if prov, ok := optsMap["provider"].(string); ok && strings.TrimSpace(prov) != "" {
				target.Provider = strings.ToLower(strings.TrimSpace(prov))
			}
		}

		runCtx := ctx
		if runCtx == nil {
			runCtx = context.Background()
		}
		p, settle := loop.NewPromise()
		inflightPromises[target.ID] = p
		go func() {
			var payload cred.SecretPayload
			var acqErr error
			switch mode {
			case "ensureReady":
				payload, acqErr = creds.EnsureReady(runCtx, target, acqOpts)
			case "refresh":
				payload, acqErr = creds.Refresh(runCtx, target, acqOpts)
			default:
				payload, acqErr = creds.AcquireWithOptions(runCtx, target, acqOpts)
			}
			if acqErr == nil {
				syncCredCookiesToJar(cookies, payload.Cookies)
			}
			settle(func(rt2 *moejs.Runtime) (moejs.Value, error) {
				delete(inflightPromises, target.ID)
				if acqErr != nil {
					return moejs.Undefined(), acqErr
				}
				if onInvalidate != nil {
					onInvalidate()
				}
				return rt2.FromGo(runtimeDataFor(target))
			})
		}()
		return p, nil
	}

	credentialsAPI := map[string]any{
		"status": rt.Function("status", 0, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return rt.FromGo(map[string]any{})
			}
			statuses := creds.StatusMap(spec.Credentials)
			if len(args) >= 1 && !moejs.Arg(args, 0).IsUndefined() && !moejs.Arg(args, 0).IsNull() {
				s, err := r.ToString(moejs.Arg(args, 0))
				if err != nil {
					return moejs.Undefined(), err
				}
				id := strings.TrimSpace(s.GoString())
				if id == "" || id == "undefined" || id == "null" {
					return rt.FromGo(statuses)
				}
				if st, ok := statuses[id]; ok {
					return rt.FromGo(st)
				}
				return moejs.Null(), nil
			}
			return rt.FromGo(statuses)
		}),
		"get": rt.Function("get", 0, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if len(args) == 0 || moejs.Arg(args, 0).IsUndefined() || moejs.Arg(args, 0).IsNull() {
				if creds == nil {
					return rt.FromGo(map[string]cred.RuntimeData{})
				}
				return rt.FromGo(creds.RuntimeDataMap(spec.Credentials))
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			return rt.FromGo(runtimeDataFor(target))
		}),
		"cookies": rt.Function("cookies", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			data := runtimeDataFor(target)
			if data.Cookies == nil {
				return rt.FromGo(map[string]string{})
			}
			return rt.FromGo(data.Cookies)
		}),
		"cookie": rt.Function("cookie", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			ns, err := r.ToString(moejs.Arg(args, 1))
			if err != nil {
				return moejs.Undefined(), err
			}
			name := strings.TrimSpace(ns.GoString())
			if name == "" {
				return moejs.Null(), nil
			}
			data := runtimeDataFor(target)
			if v, ok := data.Cookies[name]; ok {
				return moejs.String(v), nil
			}
			return moejs.Null(), nil
		}),
		"header": rt.Function("header", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			hdrs := map[string]string{}
			data := runtimeDataFor(target)
			if data.HeaderName != "" && data.HeaderValue != "" {
				hdrs[data.HeaderName] = data.HeaderValue
			} else if data.CookieHeader != "" {
				hdrs["Cookie"] = data.CookieHeader
			}
			return rt.FromGo(hdrs)
		}),
		"set": rt.Function("set", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return moejs.Undefined(), errors.New("credential provider unavailable")
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			rawVal, err := rt.ToGo(moejs.Arg(args, 1))
			if err != nil {
				return moejs.Undefined(), err
			}
			p := cred.SecretPayload{
				Type:     target.Type,
				Provider: cred.ProviderManual,
			}
			if p.Type == "" {
				p.Type = cred.TypeCookie
			}
			defaultDomain := ""
			if u, perr := url.Parse(target.Origin); perr == nil {
				defaultDomain = strings.ToLower(u.Hostname())
			}
			appendCookiePair := func(k, v, dom, path string, sec, httpOnly bool) {
				k = strings.TrimSpace(k)
				if k == "" {
					return
				}
				if dom == "" {
					dom = defaultDomain
				}
				if path == "" {
					path = "/"
				}
				p.Cookies = append(p.Cookies, cred.StoredCookie{
					Name:     k,
					Value:    v,
					Domain:   dom,
					Path:     path,
					Secure:   sec,
					HTTPOnly: httpOnly,
				})
			}
			switch v := rawVal.(type) {
			case string:
				parsed, perr := cred.ParseManualImport(target, cred.ImportAuto, v, "", "", "", "")
				if perr != nil {
					return moejs.Undefined(), perr
				}
				p = parsed
			case map[string]any:
				if t, ok := v["type"].(string); ok && strings.TrimSpace(t) != "" {
					p.Type = strings.ToLower(strings.TrimSpace(t))
				}
				if tok, ok := v["token"].(string); ok {
					p.Token = tok
				}
				if hv, ok := v["headerValue"].(string); ok && hv != "" && p.Token == "" {
					p.Token = hv
				}
				if hp, ok := v["headerPrefix"].(string); ok {
					p.HeaderPrefix = hp
				}
				if hn, ok := v["headerName"].(string); ok {
					p.HeaderName = hn
				}
				if u, ok := v["username"].(string); ok {
					p.Username = u
				}
				if pw, ok := v["password"].(string); ok {
					p.Password = pw
				}
				for _, key := range []string{"cookieHeader", "cookie"} {
					if cs, ok := v[key].(string); ok && strings.TrimSpace(cs) != "" {
						for _, part := range strings.Split(cs, ";") {
							kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
							if len(kv) == 2 {
								appendCookiePair(kv[0], strings.TrimSpace(kv[1]), "", "/", true, false)
							}
						}
					}
				}
				switch cm := v["cookies"].(type) {
				case map[string]any:
					for name, val := range cm {
						if val != nil {
							appendCookiePair(name, fmt.Sprint(val), "", "/", true, false)
						}
					}
				case []any:
					for _, item := range cm {
						if row, ok := item.(map[string]any); ok {
							name, _ := row["name"].(string)
							val := ""
							if row["value"] != nil {
								val = fmt.Sprint(row["value"])
							}
							dom, _ := row["domain"].(string)
							path, _ := row["path"].(string)
							sec, _ := row["secure"].(bool)
							ho, _ := row["httpOnly"].(bool)
							appendCookiePair(name, val, dom, path, sec, ho)
						}
					}
				}
			default:
				return moejs.Undefined(), errors.New("payload must be a string or object")
			}
			if _, err := creds.SaveSecret(target.ID, p); err != nil {
				return moejs.Undefined(), err
			}
			syncCredCookiesToJar(cookies, p.Cookies)
			if onInvalidate != nil {
				onInvalidate()
			}
			return rt.FromGo(runtimeDataFor(target))
		}),
		"login": rt.Function("login", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return runCredPromise(r, args, "login")
		}),
		"ensureReady": rt.Function("ensureReady", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return runCredPromise(r, args, "ensureReady")
		}),
		"refresh": rt.Function("refresh", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			return runCredPromise(r, args, "refresh")
		}),
		"cancel": rt.Function("cancel", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return moejs.Bool(false), nil
			}
			if len(args) == 0 || args[0].IsUndefined() || args[0].IsNull() {
				any := false
				for _, sp := range spec.Credentials {
					if creds.Cancel(sp.ID) {
						any = true
					}
				}
				return moejs.Bool(any), nil
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Bool(false), err
			}
			return moejs.Bool(creds.Cancel(target.ID)), nil
		}),
		"clear": rt.Function("clear", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return moejs.Bool(false), nil
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			if err := creds.ClearSecret(target.ID); err != nil {
				return moejs.Undefined(), err
			}
			var clearErr error
			if cookies != nil {
				var domains []string
				if target.Origin != "" {
					domains = append(domains, target.Origin)
				}
				domains = append(domains, target.Domains...)
				domains = append(domains, target.AllowedDomains...)
				clearErr = clearCookiesForDomains(cookies, domains)
			}
			if onInvalidate != nil {
				onInvalidate()
			}
			if clearErr != nil {
				return moejs.Undefined(), clearErr
			}
			return moejs.Bool(true), nil
		}),
		"history": rt.Function("history", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return rt.FromGo([]cred.AuthEvent{})
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			limit := 20
			if len(args) > 1 && !args[1].IsUndefined() && !args[1].IsNull() {
				if n, nerr := r.ToNumber(args[1]); nerr == nil && int(n) > 0 {
					limit = int(n)
				}
			}
			return rt.FromGo(creds.History(target.ID, limit))
		}),
		"explain": rt.Function("explain", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if creds == nil {
				return moejs.Null(), nil
			}
			target, err := findCredTarget(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			exp, ok := creds.Explain(target.ID)
			if !ok {
				return moejs.Null(), nil
			}
			return rt.FromGo(exp)
		}),
	}

	metrix := map[string]any{
		"notify": rt.Function("notify", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			if !spec.NotificationPerm {
				return moejs.Undefined(), errors.New("missing <notifications/> permission")
			}
			if onNotify == nil {
				return moejs.Undefined(), errors.New("notifications unavailable during initial render")
			}
			var msg notify.Message
			if err := rt.Unmarshal(moejs.Arg(args, 0), &msg); err != nil {
				return moejs.Undefined(), err
			}
			if err := msg.Validate(); err != nil {
				return moejs.Undefined(), err
			}
			return onNotify(msg)
		}),
		"invalidate": rt.Function("invalidate", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			if onInvalidate != nil {
				onInvalidate()
			}
			return moejs.Undefined(), nil
		}),
		"openURL": rt.Function("openURL", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			raw := strings.TrimSpace(s.GoString())
			if u, err := url.Parse(raw); err == nil {
				scheme := strings.ToLower(u.Scheme)
				if (scheme == "http" || scheme == "https") && onOpen != nil {
					onOpen(raw)
				}
			}
			return moejs.Undefined(), nil
		}),
		"openDetail": rt.Function("openDetail", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			var params any
			if len(args) > 0 && !args[0].IsUndefined() && !args[0].IsNull() {
				if raw, err := rt.ToGo(args[0]); err == nil {
					params = sanitizeProp(raw)
				}
			}
			if onDetail != nil {
				return moejs.Bool(onDetail(params)), nil
			}
			return moejs.Bool(false), nil
		}),
		"openSettings": rt.Function("openSettings", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			section := ""
			if len(args) > 0 && !args[0].IsUndefined() && !args[0].IsNull() {
				if s, err := r.ToString(args[0]); err == nil {
					section = strings.TrimSpace(s.GoString())
				}
			}
			if onOpenSettings != nil {
				onOpenSettings(section)
			}
			return moejs.Undefined(), nil
		}),
		"copy": rt.Function("copy", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			s, err := r.ToString(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			if onCopy != nil {
				onCopy(s.GoString())
			}
			return moejs.Undefined(), nil
		}),
		"log": rt.Function("log", 0, logFn),
		// getLang is the lock-free live language source behind the
		// Object.defineProperty getter installed by source_helpers.js. It is
		// a native function (not a static map value) so SetLang is observed.
		"getLang": rt.Function("getLang", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			return moejs.String(getLang()), nil
		}),
		// Internal hooks used by source_helpers.js to keep WaitIdle aware of
		// detached resource/fetchJSON promises.
		"__asyncBegin": rt.Function("__asyncBegin", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			trackAsync(1)
			return moejs.Undefined(), nil
		}),
		"__asyncEnd": rt.Function("__asyncEnd", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			trackAsync(-1)
			return moejs.Undefined(), nil
		}),
		// tzOffset is the host timezone in SECONDS east of UTC (time.Zone
		// convention, UTC+8 = 28800); format helpers also accept minutes.
		"tzOffset": rt.Function("tzOffset", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			_, off := time.Now().Zone()
			return moejs.Int(int64(off)), nil
		}),
		"storage":     storageAPI,
		"cookies":     cookiesAPI,
		"command":     commandAPI,
		"credentials": credentialsAPI,
	}
	if spec.TaskPerm {
		if task == nil {
			task = &taskBridge{}
		}
		metrix["task"] = task.api(rt)
	}
	if err := rt.SetGlobal("$metrix", metrix); err != nil {
		return err
	}

	realm := rt.Realm()
	lsObj := realm.NewObjectWithProto(realm.ObjectPrototype)
	const attrMethod = 1<<0 | 1<<1 | 1<<2
	const attrAccessor = 1<<1 | 1<<2
	defMethod := func(name string, length int, fn moejs.NativeFunc) {
		lsObj.DefineOwnDataFast(realm, engine.StringKey(realm.InternGoString(name)), rt.Function(name, length, fn), attrMethod)
	}
	defMethod("getItem", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Null(), nil
		}
		k, err := r.ToString(moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		v, ok := storage.Get(k.GoString())
		if !ok {
			return moejs.Null(), nil
		}
		return moejs.String(v), nil
	})
	defMethod("setItem", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Undefined(), nil
		}
		k, err := r.ToString(moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		v, err := r.ToString(moejs.Arg(args, 1))
		if err != nil {
			return moejs.Undefined(), err
		}
		return moejs.Undefined(), storage.Set(k.GoString(), v.GoString())
	})
	defMethod("removeItem", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Undefined(), nil
		}
		k, err := r.ToString(moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		return moejs.Undefined(), storage.Delete(k.GoString())
	})
	defMethod("clear", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Undefined(), nil
		}
		return moejs.Undefined(), storage.Clear()
	})
	defMethod("key", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Null(), nil
		}
		n, err := r.ToNumber(moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		keys := storage.Keys()
		idx := int(n)
		if idx < 0 || idx >= len(keys) {
			return moejs.Null(), nil
		}
		return moejs.String(keys[idx]), nil
	})
	getLen := realm.NewNativeFunction(realm.InternGoString("get length"), 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
		if storage == nil {
			return moejs.Int(0), nil
		}
		return moejs.Int(int64(storage.Count())), nil
	})
	lsObj.DefineOwnAccessorFast(realm, engine.StringKey(realm.InternGoString("length")), getLen, nil, attrAccessor)
	if err := rt.SetGlobal("localStorage", engine.ObjectValue(lsObj)); err != nil {
		return err
	}

	console := map[string]any{
		"log":   rt.Function("log", 0, logFn),
		"info":  rt.Function("info", 0, logFn),
		"warn":  rt.Function("warn", 0, logFn),
		"error": rt.Function("error", 0, logFn),
	}
	if err := rt.SetGlobal("console", console); err != nil {
		return err
	}
	if err := rt.SetGlobal("log", rt.Function("log", 0, logFn)); err != nil {
		return err
	}
	return installBarUIKit(rt)
}

func (inst *Instance) isOffline() bool {
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return inst.offline
}

// Spec returns the parsed .bar component specification.
func (inst *Instance) Spec() Spec { return inst.spec }

// Cookies returns the component's CookieJar.
func (inst *Instance) Cookies() *CookieJar { return inst.cookies }

// Storage returns the component's KVStore.
func (inst *Instance) Storage() *KVStore { return inst.storage }

// SyncCredentials seeds any updated vault cookies for this component's declared
// credentials into its runtime CookieJar.
func (inst *Instance) SyncCredentials() {
	if inst == nil || inst.creds == nil || len(inst.spec.Credentials) == 0 {
		return
	}
	seedCredsToCookieJar(inst.creds, inst.spec.Credentials, inst.cookies)
}

// PurgeCredentialCookies removes stale cookies matching any of the given
// domains or origin URLs from the component's runtime CookieJar.
func (inst *Instance) PurgeCredentialCookies(domains []string) {
	if inst == nil || inst.cookies == nil || len(domains) == 0 {
		return
	}
	_ = clearCookiesForDomains(inst.cookies, domains)
}

func clearCookiesForDomains(jar *CookieJar, domains []string) error {
	if jar == nil || len(domains) == 0 {
		return nil
	}
	var targets []string
	for _, raw := range domains {
		d := strings.TrimSpace(raw)
		if d == "" {
			continue
		}
		if strings.Contains(d, "://") {
			if u, err := url.Parse(d); err == nil && u.Hostname() != "" {
				d = u.Hostname()
			}
		}
		d = strings.ToLower(strings.TrimPrefix(d, "."))
		if d != "" {
			targets = append(targets, d)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	var firstErr error
	for _, c := range jar.List() {
		cDom := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(c.Domain), "."))
		if cDom == "" {
			continue
		}
		matched := false
		for _, t := range targets {
			if cDom == t ||
				(strings.Contains(t, ".") && strings.HasSuffix(cDom, "."+t)) ||
				cookieMatchesHost(c.Domain, t) {
				matched = true
				break
			}
		}
		if matched {
			if _, err := jar.Delete(c.Domain, c.Name, c.Path); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func seedCredsToCookieJar(mgr *cred.Manager, specs []cred.Spec, jar *CookieJar) {
	if mgr == nil || jar == nil {
		return
	}
	for _, cs := range specs {
		if p, ok := mgr.GetSecret(cs.ID); ok && len(p.Cookies) > 0 {
			syncCredCookiesToJar(jar, p.Cookies)
		}
	}
}

func syncCredCookiesToJar(jar *CookieJar, list []cred.StoredCookie) {
	if jar == nil || len(list) == 0 {
		return
	}
	nowSec := time.Now().Unix()
	for _, c := range list {
		if c.Expires > 0 && c.Expires <= nowSec {
			_, _ = jar.Delete(c.Domain, c.Name, c.Path)
			continue
		}
		var exp time.Time
		if c.Expires > 0 {
			exp = time.Unix(c.Expires, 0)
		}
		_ = jar.Set(StoredCookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  exp,
			Secure:   c.Secure,
			HttpOnly: c.HTTPOnly,
			SameSite: c.SameSite,
		})
	}
}

// ReloadState reloads persisted cookies and storage from disk.
func (inst *Instance) ReloadState() error {
	if inst == nil {
		return nil
	}
	var err1, err2 error
	if inst.cookies != nil {
		err1 = inst.cookies.Reload()
	}
	if inst.storage != nil {
		err2 = inst.storage.Reload()
	}
	return errors.Join(err1, err2)
}

// Refreshing reports whether scheduled(env) is currently in flight.
func (inst *Instance) Refreshing() bool {
	if inst == nil {
		return false
	}
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return inst.schedIdle != nil
}

// Snapshot returns the latest UI + tray snapshot.
func (inst *Instance) Snapshot() Snapshot {
	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return inst.snap
}

// requestRender asks for one re-render of the component, coalescing the
// invalidate calls of a burst into the next loop turn. A script invalidates
// several times per update (one $metrix.invalidate() per fetch settling, per
// nav push, per detail merge); rendering each of them synchronously is what
// made a slow network stall the menu bar, as every render costs the host a
// full panel rebuild.
func (inst *Instance) requestRender() {
	if inst == nil || inst.loop == nil {
		return
	}
	if !inst.renderQueued.CompareAndSwap(false, true) {
		return
	}
	inst.mu.RLock()
	closed := inst.closed
	inst.mu.RUnlock()
	if closed {
		inst.renderQueued.Store(false)
		return
	}
	if !inst.loop.RunOnLoop(func(r *moejs.Runtime) {
		if !inst.renderQueued.CompareAndSwap(true, false) {
			return
		}
		inst.renderNow(r)
		inst.notifyUpdate()
	}) {
		inst.renderQueued.Store(false)
	}
}

// RefreshRender re-renders the current snapshot on the event loop without invoking scheduled(env).
func (inst *Instance) RefreshRender() {
	inst.requestRender()
}

// Refresh asks scheduled(env) to fetch fresh data on the event loop for a
// background timer tick (env.manual == false). A run already in flight wins.
func (inst *Instance) Refresh() {
	if inst == nil || inst.loop == nil {
		return
	}
	inst.mu.Lock()
	if inst.schedIdle == nil {
		inst.queueRefreshLocked(false)
	}
	inst.mu.Unlock()
}

// RefreshManual triggers a user-initiated refresh (env.manual == true) and
// returns the RefreshSeq that will be reported on Snapshot when this run
// finishes. If an earlier scheduled run is already in flight, a manual run is
// queued immediately behind it so a user's Refresh click is never silently
// dropped.
func (inst *Instance) RefreshManual() uint64 {
	if inst == nil || inst.loop == nil {
		return 0
	}
	inst.mu.Lock()
	defer inst.mu.Unlock()
	return inst.queueRefreshLocked(true)
}

func (inst *Instance) queueRefreshLocked(manual bool) uint64 {
	if inst.closed {
		return 0
	}
	inst.schedSeq++
	inst.pendingManual = inst.pendingManual || manual
	if inst.schedIdle == nil {
		inst.schedIdle = make(chan struct{})
		if !inst.loop.RunOnLoop(inst.runScheduled) {
			inst.schedIdle = nil
			return 0
		}
	}
	return inst.schedSeq
}

// UpdateInputs updates input values and language, re-renders immediately, and
// triggers scheduled(env).
func (inst *Instance) UpdateInputs(inputs map[string]string, lang string) {
	inst.mu.Lock()
	if inst.closed {
		inst.mu.Unlock()
		return
	}
	inst.inputs = MergeInputs(inst.spec, inputs)
	if lang != "" {
		inst.lang = lang
		inst.langValue.Store(normalizeBarLang(lang))
	}
	inst.asyncErr = ""
	pending := inst.schedIdle != nil
	inst.queueRefreshLocked(false)
	inst.mu.Unlock()
	if pending {
		inst.requestRender()
	}
}

// SetOffline updates whether network requests are blocked.
func (inst *Instance) SetOffline(offline bool) {
	inst.mu.Lock()
	changed := inst.offline != offline && len(inst.spec.Sources) != 0
	inst.offline = offline
	inst.mu.Unlock()
	if changed {
		inst.requestRender()
		if !offline {
			inst.Refresh()
		}
	}
}

// SetTheme updates only the effective host theme ("dark"|"light") while
// preserving the component's current vibrancy state, re-rendering only if the
// theme actually changed.
func (inst *Instance) SetTheme(theme string) {
	if inst == nil || inst.loop == nil {
		return
	}
	theme = normalizeBarTheme(theme)
	inst.mu.Lock()
	if inst.closed || inst.theme == theme {
		inst.mu.Unlock()
		return
	}
	inst.theme = theme
	inst.mu.Unlock()
	inst.requestRender()
}

// SetAppearance updates the effective host theme ("dark"|"light") and vibrancy
// flag and re-renders the component if either changed.
func (inst *Instance) SetAppearance(theme string, vibrancy bool) {
	if inst == nil || inst.loop == nil {
		return
	}
	theme = normalizeBarTheme(theme)
	inst.mu.Lock()
	if inst.closed || (inst.theme == theme && inst.vibrancy == vibrancy) {
		inst.mu.Unlock()
		return
	}
	inst.theme = theme
	inst.vibrancy = vibrancy
	inst.mu.Unlock()
	inst.requestRender()
}

// SetLang updates the component's host language ("zh"|"en"|"ja"|"ru") and synchronously
// re-renders the current snapshot when the language changed.
func (inst *Instance) SetLang(lang string) {
	if inst == nil || inst.loop == nil {
		return
	}
	lang = strings.TrimSpace(lang)
	inst.mu.Lock()
	if inst.closed || lang == "" || inst.lang == lang {
		inst.mu.Unlock()
		return
	}
	inst.lang = lang
	inst.langValue.Store(normalizeBarLang(lang))
	inst.mu.Unlock()

	done := make(chan struct{})
	if inst.loop.RunOnLoop(func(r *moejs.Runtime) {
		defer close(done)
		inst.renderNow(r)
		inst.notifyUpdate()
	}) {
		select {
		case <-done:
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// InvokeAction executes a callback captured from the latest render(env)
// (such as button onClick, shortcut, or tray menu item).
func (inst *Instance) InvokeAction(actionID string) {
	inst.InvokeActionWithArg(actionID, nil)
}

// InvokeActionWithArg executes an action callback (onClick, onChange, onSubmit)
// passing arg when non-nil.
func (inst *Instance) InvokeActionWithArg(actionID string, arg any) {
	inst.postAction(actionID, arg, time.Time{}, nil, nil)
}

func (inst *Instance) ActionsFor(snap Snapshot) func(string, any) {
	if inst == nil || snap.done != inst.ctx.Done() {
		return nil
	}
	return func(actionID string, arg any) {
		inst.postAction(actionID, arg, time.Time{}, &snap, nil)
	}
}

// InvokeActionSync runs actionID on the loop, waits for a returned Promise (if
// any) up to timeout, re-renders, and returns the updated Snapshot.
func (inst *Instance) InvokeActionSync(actionID string, timeout time.Duration) (Snapshot, bool) {
	return inst.InvokeActionSyncWithArg(actionID, nil, timeout)
}

// InvokeActionSyncWithArg runs actionID with an optional argument on the loop,
// waits for any returned Promise up to timeout, re-renders, and returns Snapshot.
func (inst *Instance) InvokeActionSyncWithArg(actionID string, arg any, timeout time.Duration) (Snapshot, bool) {
	return inst.InvokeActionAt(actionID, arg, time.Time{}, timeout)
}

func (inst *Instance) InvokeActionAt(actionID string, arg any, updatedAt time.Time, timeout time.Duration) (Snapshot, bool) {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	type res struct {
		snap Snapshot
		ok   bool
	}
	ch := make(chan res, 1)
	var once sync.Once
	finish := func(s Snapshot, ok bool) {
		once.Do(func() { ch <- res{snap: s, ok: ok} })
	}

	if !inst.postAction(actionID, arg, updatedAt, nil, finish) {
		return Snapshot{}, false
	}
	select {
	case out := <-ch:
		return out.snap, out.ok
	case <-inst.ctx.Done():
		return Snapshot{}, false
	case <-time.After(timeout):
		return inst.Snapshot(), false
	}
}

func (inst *Instance) postAction(actionID string, arg any, updatedAt time.Time, origin *Snapshot, finish func(Snapshot, bool)) bool {
	if actionID == "" || inst.loop == nil || inst.ctx.Err() != nil {
		return false
	}
	async := finish == nil
	if async {
		finish = func(Snapshot, bool) {}
	}
	return inst.loop.RunOnLoop(func(r *moejs.Runtime) {
		if origin != nil {
			actionID = origin.currentAction(inst.Snapshot(), actionID)
		}
		inst.mu.RLock()
		fn := inst.actions[actionID]
		stale := !updatedAt.IsZero() && !updatedAt.Equal(inst.snap.UpdatedAt)
		inst.mu.RUnlock()
		if fn == nil || stale {
			finish(Snapshot{}, false)
			return
		}
		var callArgs []moejs.Value
		if arg != nil {
			jsArg, err := r.FromGo(arg)
			if err != nil {
				finish(inst.Snapshot(), false)
				return
			}
			callArgs = []moejs.Value{jsArg}
		}
		if inst.task != nil {
			inst.task.inAction = true
		}
		ret, err := r.CallFunction(engine.ObjectValue(fn), moejs.Undefined(), callArgs...)
		if inst.task != nil {
			inst.task.inAction = false
		}
		if err != nil {
			inst.recordError(err.Error())
			finish(inst.Snapshot(), true)
			return
		}
		if ret.IsObject() {
			if thenFn, err := r.Get(ret, "then"); err == nil && engine.IsCallable(thenFn) {
				onResolve := r.Function("onResolve", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					inst.renderNow(r)
					inst.notifyUpdate()
					finish(inst.Snapshot(), true)
					return moejs.Undefined(), nil
				})
				onReject := r.Function("onReject", 1, func(realm *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					msg := extractJSError(r, realm, args)
					inst.recordError(msg)
					finish(inst.Snapshot(), true)
					return moejs.Undefined(), nil
				})
				if _, callErr := r.CallFunction(thenFn, ret, onResolve, onReject); callErr != nil {
					inst.recordError(callErr.Error())
					finish(inst.Snapshot(), true)
				} else if async {
					inst.renderNow(r)
					inst.notifyUpdate()
				}
				return
			}
		}
		inst.renderNow(r)
		inst.notifyUpdate()
		finish(inst.Snapshot(), true)
	})
}

// WaitIdle waits until any pending scheduled(env) run completes and the latest
// snapshot is committed, up to timeout.
func (inst *Instance) WaitIdle(timeout time.Duration) bool {
	if inst == nil || inst.loop == nil {
		return false
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	deadline := time.Now().Add(timeout)
	for {
		done := make(chan struct{})
		if !inst.loop.RunOnLoop(func(_ *moejs.Runtime) { close(done) }) {
			return false
		}
		select {
		case <-done:
		case <-inst.ctx.Done():
			return false
		case <-timer.C:
			return false
		}
		inst.mu.RLock()
		idle, closed := inst.schedIdle, inst.closed
		inst.mu.RUnlock()
		if closed {
			return false
		}
		if idle == nil {
			// No scheduled run is active; still drain detached host async work
			// (resource/fetchJSON) before reporting idle.
			return inst.waitAsyncUntil(deadline)
		}
		select {
		case <-idle:
		case <-inst.ctx.Done():
			return false
		case <-timer.C:
			return false
		}
	}
}

// trackAsync increments (delta>0) or decrements (delta<0) the count of
// in-flight detached host async operations. It is safe to call from JS native
// callbacks on the event-loop goroutine.
func (inst *Instance) trackAsync(delta int) {
	if inst == nil {
		return
	}
	inst.asyncMu.Lock()
	defer inst.asyncMu.Unlock()
	if delta > 0 {
		if inst.asyncN == 0 {
			inst.asyncIdle = make(chan struct{})
		}
		inst.asyncN += delta
		return
	}
	if inst.asyncN > 0 {
		inst.asyncN--
	}
	if inst.asyncN == 0 && inst.asyncIdle != nil {
		close(inst.asyncIdle)
		inst.asyncIdle = nil
	}
}

// waitAsyncUntil blocks until all tracked async work settles or deadline passes.
func (inst *Instance) waitAsyncUntil(deadline time.Time) bool {
	for {
		inst.asyncMu.Lock()
		if inst.asyncN == 0 {
			inst.asyncMu.Unlock()
			return true
		}
		idle := inst.asyncIdle
		inst.asyncMu.Unlock()
		if idle == nil {
			// Counter hit zero between the check and channel read; recheck.
			continue
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		select {
		case <-idle:
		case <-inst.ctx.Done():
			return false
		case <-time.After(remaining):
			return false
		}
	}
}

// Close cancels in-flight fetches, terminates the event loop, and frees roots.
func (inst *Instance) Close() {
	inst.mu.Lock()
	if inst.closed {
		inst.mu.Unlock()
		return
	}
	inst.closed = true
	inst.schedIdle = nil
	inst.mu.Unlock()
	if inst.cancel != nil {
		inst.cancel()
	}

	if inst.web != nil {
		inst.web.Close()
	}
	if inst.loop != nil {
		inst.loop.Terminate()
	}
	if inst.remove != nil {
		inst.remove()
	}
}

func (inst *Instance) finishScheduled(r *moejs.Runtime, seq uint64, asyncErr string) {
	inst.mu.Lock()
	if inst.closed || seq <= inst.doneSchedSeq {
		inst.mu.Unlock()
		return
	}
	inst.doneSchedSeq = seq
	inst.schedManual = false
	if inst.schedSeq > seq {
		inst.mu.Unlock()
		inst.loop.RunOnLoop(inst.runScheduled)
		return
	}
	if asyncErr != "" {
		inst.asyncErr = asyncErr
		inst.logs = append(inst.logs, fmt.Sprintf("[%s] [error] %s", time.Now().Format("15:04:05"), asyncErr))
		if len(inst.logs) > 64 {
			inst.logs = append([]string(nil), inst.logs[len(inst.logs)-64:]...)
		}
	} else if !inst.runHadFetchErr && hasTrailingErrorLog(inst.logs) {
		// Previous attempt logged an error and this run completed with zero
		// fetch or script errors: record an explicit OK marker so the debug
		// panel clears the stale error badge even for components without
		// manual $metrix.log calls.
		inst.logs = append(inst.logs, fmt.Sprintf("[%s] OK refresh completed", time.Now().Format("15:04:05")))
		if len(inst.logs) > 64 {
			inst.logs = append([]string(nil), inst.logs[len(inst.logs)-64:]...)
		}
	}
	inst.mu.Unlock()
	inst.renderNow(r)
	inst.notifyUpdate()
	inst.mu.Lock()
	if !inst.closed {
		if inst.schedSeq > seq {
			inst.loop.RunOnLoop(inst.runScheduled)
		} else {
			close(inst.schedIdle)
			inst.schedIdle = nil
		}
	}
	inst.mu.Unlock()
}

func hasTrailingErrorLog(logs []string) bool {
	for i := len(logs) - 1; i >= 0; i-- {
		line := strings.TrimSpace(logs[i])
		if len(line) >= 11 && line[0] == '[' && line[3] == ':' && line[6] == ':' && line[9] == ']' {
			line = strings.TrimSpace(line[10:])
		}
		if strings.HasPrefix(line, "OK ") {
			return false
		}
		if strings.HasPrefix(line, "[error]") {
			return true
		}
	}
	return false
}

func envJSONValue(r *moejs.Runtime, spec Spec, inputs map[string]string, lang string) (moejs.Value, error) {
	return envJSONValueWithAppearance(r, spec, inputs, lang, "dark", false, false, false, false, nil)
}

func envJSONValueWithAppearance(r *moejs.Runtime, spec Spec, inputs map[string]string, lang, theme string, vibrancy, refreshing, offline, manual bool, status *boardhealth.Snapshot) (moejs.Value, error) {
	if lang == "" {
		lang = "en"
	}
	rawInputs := MergeInputs(spec, inputs)
	typedInputs := make(map[string]any, len(rawInputs))
	inputTypes := make(map[string]string, len(spec.Inputs))
	for _, in := range spec.Inputs {
		inputTypes[in.Name] = in.Type
	}
	for k, v := range rawInputs {
		switch inputTypes[k] {
		case "number":
			if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
				typedInputs[k] = f
			} else {
				typedInputs[k] = v
			}
		case "boolean":
			typedInputs[k] = strings.EqualFold(strings.TrimSpace(v), "true") || strings.TrimSpace(v) == "1"
		default:
			typedInputs[k] = v
		}
	}
	env := map[string]any{
		"inputs":     typedInputs,
		"lang":       lang,
		"theme":      normalizeBarTheme(theme),
		"vibrancy":   vibrancy,
		"refreshing": refreshing,
		"offline":    offline,
		"manual":     manual,
		"platform":   runtime.GOOS,
	}
	if status != nil {
		env["boardStatus"] = status
	}
	b, err := json.Marshal(env)
	if err != nil {
		return moejs.Undefined(), err
	}
	return r.ParseJSONString(string(b))
}

// SetBoardStatus replaces the immutable snapshot for the next render. The JS
// event loop never reads the host's mutable app state.
func (inst *Instance) SetBoardStatus(status *boardhealth.Snapshot) {
	inst.mu.Lock()
	inst.boardStatus = status
	inst.mu.Unlock()
}

func (inst *Instance) envValue(r *moejs.Runtime) (moejs.Value, error) {
	inst.mu.RLock()
	rawInputs := make(map[string]string, len(inst.inputs))
	for k, v := range inst.inputs {
		rawInputs[k] = v
	}
	lang := inst.lang
	theme := inst.theme
	vibrancy := inst.vibrancy
	refreshing := inst.schedSeq > inst.doneSchedSeq
	offline := inst.offline
	manual := inst.schedManual
	status := inst.boardStatus
	inst.mu.RUnlock()
	return envJSONValueWithAppearance(r, inst.spec, rawInputs, lang, theme, vibrancy, refreshing, offline, manual, status)
}

func (inst *Instance) renderNow(r *moejs.Runtime) {
	if inst.rendering {
		return
	}
	inst.rendering = true
	inst.renderQueued.Store(false)
	defer func() {
		inst.rendering = false
		r.ReleaseCallData()
	}()

	inst.mu.RLock()
	defVal := inst.defObj
	inst.mu.RUnlock()
	if defVal.IsUndefined() || defVal.IsNull() {
		return
	}

	if inst.sourceRun.IsObject() {
		if _, err := r.CallFunction(inst.sourceRun, defVal); err != nil {
			inst.setErrorSnapshot(err.Error())
			return
		}
	}
	renderFn, err := r.Get(defVal, "render")
	if err != nil || !engine.IsCallable(renderFn) {
		inst.setErrorSnapshot("render() function not exported")
		return
	}
	envVal, err := inst.envValue(r)
	if err != nil {
		inst.setErrorSnapshot(err.Error())
		return
	}
	start, before := time.Now(), r.Stats().AllocatedBytes
	res, err := r.CallFunction(renderFn, defVal, envVal)
	if err != nil {
		inst.setErrorSnapshot(err.Error())
		return
	}
	inst.mu.RLock()
	desktop := inst.desktop
	inst.mu.RUnlock()
	if desktop.change == nil {
		desktop.change = func(pinned bool) {
			inst.mu.Lock()
			inst.desktop.pinned = pinned
			inst.mu.Unlock()
		}
	}
	snap, actions, err := extractSnapshot(r, res, inst.spec, desktop)
	stats := r.Stats()
	snap.RenderStats = boardhealth.Measure(start, stats.AllocatedBytes-before)
	snap.RenderStats.Retained = stats.LiveBytes
	if err != nil {
		inst.setErrorSnapshot(err.Error())
		return
	}
	inst.mu.Lock()
	snap.done = inst.ctx.Done()
	snap.UpdatedAt = time.Now()
	snap.Refreshing = inst.schedSeq > inst.doneSchedSeq
	snap.RefreshSeq = inst.doneSchedSeq
	snap.DetailSeq = inst.detailSeq
	if snap.Error == "" && snap.Tray != nil && snap.Tray.Error != "" {
		snap.Error = snap.Tray.Error
	}
	if snap.Error == "" && inst.asyncErr != "" {
		snap.Error = inst.asyncErr
	}
	if len(inst.logs) > 0 {
		snap.Logs = append([]string(nil), inst.logs...)
	}
	inst.snap = snap
	inst.actions = actions
	inst.mu.Unlock()
}

func (inst *Instance) runScheduled(r *moejs.Runtime) {
	inst.mu.Lock()
	if inst.closed {
		inst.mu.Unlock()
		return
	}
	seq := inst.schedSeq
	inst.schedManual = inst.pendingManual
	inst.pendingManual = false
	inst.runHadFetchErr = false
	inst.asyncErr = ""
	defVal := inst.defObj
	inst.mu.Unlock()
	schedFn := inst.sourceRun
	if !schedFn.IsObject() {
		schedFn, _ = r.Get(defVal, "scheduled")
	}
	if !engine.IsCallable(schedFn) {
		inst.finishScheduled(r, seq, "")
		return
	}
	inst.renderNow(r)
	inst.notifyUpdate()
	envVal, err := inst.envValue(r)
	if err != nil {
		inst.finishScheduled(r, seq, err.Error())
		return
	}
	ret, err := r.CallFunction(schedFn, defVal, envVal)
	if err != nil {
		inst.finishScheduled(r, seq, err.Error())
		return
	}
	if ret.IsObject() {
		thenFn, err := r.Get(ret, "then")
		if err == nil && engine.IsCallable(thenFn) {
			onResolve := r.Function("onResolve", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				inst.finishScheduled(r, seq, "")
				return moejs.Undefined(), nil
			})
			onReject := r.Function("onReject", 1, func(realm *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				inst.finishScheduled(r, seq, extractJSError(r, realm, args))
				return moejs.Undefined(), nil
			})
			if _, callErr := r.CallFunction(thenFn, ret, onResolve, onReject); callErr != nil {
				inst.finishScheduled(r, seq, callErr.Error())
			}
			return
		}
	}
	inst.finishScheduled(r, seq, "")
}

func extractJSError(r *moejs.Runtime, realm *moejs.Realm, args []moejs.Value) string {
	msg := "scheduled() failed"
	if len(args) > 0 {
		if mVal, err := r.Get(args[0], "message"); err == nil && !mVal.IsUndefined() {
			if s, err := realm.ToString(mVal); err == nil {
				msg = s.GoString()
			}
		} else if s, err := realm.ToString(args[0]); err == nil {
			msg = s.GoString()
		}
		if cVal, err := r.Get(args[0], "cause"); err == nil && !cVal.IsUndefined() && !cVal.IsNull() {
			causeStr := ""
			if cm, err := r.Get(cVal, "message"); err == nil && !cm.IsUndefined() {
				if s, err := realm.ToString(cm); err == nil {
					causeStr = s.GoString()
				}
			} else if s, err := realm.ToString(cVal); err == nil {
				causeStr = s.GoString()
			}
			if causeStr != "" && !strings.Contains(msg, causeStr) {
				msg += ": " + causeStr
			}
		}
	}
	return msg
}

func (inst *Instance) setErrorSnapshot(msg string) {
	inst.mu.Lock()
	inst.snap.Health = nil
	inst.snap.RenderStats = boardhealth.Render{}
	inst.snap.done = inst.ctx.Done()
	inst.snap.Refreshing = inst.schedSeq > inst.doneSchedSeq
	inst.snap.RefreshSeq = inst.doneSchedSeq
	inst.snap.Error = msg
	inst.snap.UpdatedAt = time.Now()
	if msg != "" {
		inst.logs = append(inst.logs, "[error] "+msg)
		if len(inst.logs) > 64 {
			inst.logs = append([]string(nil), inst.logs[len(inst.logs)-64:]...)
		}
		inst.snap.Logs = append([]string(nil), inst.logs...)
	}
	inst.mu.Unlock()
}

func (inst *Instance) recordError(msg string) {
	inst.mu.Lock()
	inst.asyncErr = msg
	if msg != "" {
		inst.logs = append(inst.logs, "[error] "+msg)
		if len(inst.logs) > 64 {
			inst.logs = append([]string(nil), inst.logs[len(inst.logs)-64:]...)
		}
	}
	inst.mu.Unlock()
	inst.renderNow(inst.rt)
	inst.notifyUpdate()
}

func (inst *Instance) notifyUpdate() {
	if inst.onUpdate == nil {
		return
	}
	snap := inst.Snapshot()
	if !snap.Retired() {
		inst.onUpdate(snap)
	}
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	default:
		return 0, false
	}
}

// CompileCheck parses a .bar XML document, validates permissions/inputs,
// compiles its ES module, and verifies that export default.render(env) runs.
func CompileCheck(source string) (Spec, []string, error) {
	spec, _, warnings, err := CheckRender(source, "zh")
	return spec, warnings, err
}

// CheckRender runs CompileCheck and also returns the initial offline Snapshot
// produced by default.render(env).
func CheckRender(source, lang string) (Spec, Snapshot, []string, error) {
	sp, err := Parse(source)
	if err != nil {
		return Spec{}, Snapshot{}, nil, err
	}
	var warnings []string

	if strings.ContainsAny(sp.ID, `/\`) || strings.Contains(sp.ID, "..") {
		return sp, Snapshot{}, nil, fmt.Errorf(".bar id %q contains illegal path characters", sp.ID)
	}
	for _, orig := range sp.Permissions {
		u, err := url.Parse(orig)
		if err != nil || (strings.ToLower(u.Scheme) != "http" && strings.ToLower(u.Scheme) != "https") || strings.TrimSpace(u.Hostname()) == "" {
			warnings = append(warnings, fmt.Sprintf("invalid network permission origin %q: must be http:// or https:// with host", orig))
		}
	}
	for _, cid := range sp.CommandPerms {
		cid = strings.TrimSpace(cid)
		if cid == "" || (cid != "*" && !cmdrun.ValidID(cid)) {
			warnings = append(warnings, fmt.Sprintf("invalid command permission id %q", cid))
		}
	}
	for _, cs := range sp.Credentials {
		if err := cs.Validate(); err != nil {
			warnings = append(warnings, fmt.Sprintf("invalid credential %q: %v", cs.ID, err))
		}
	}
	seenInputs := map[string]bool{}
	for _, in := range sp.Inputs {
		if seenInputs[in.Name] {
			warnings = append(warnings, fmt.Sprintf("duplicate <input name=%q>", in.Name))
		}
		seenInputs[in.Name] = true
		switch in.Type {
		case "string", "select", "number", "boolean", "password":
		default:
			warnings = append(warnings, fmt.Sprintf("unknown input type %q on %q (supported: string, select, number, boolean, password)", in.Type, in.Name))
		}
		if in.Type == "select" && len(in.Options) == 0 {
			warnings = append(warnings, fmt.Sprintf("select input %q has no <option> entries", in.Name))
		}
	}

	mod, err := compileBarModule(sp.ID, sp.Script)
	if err != nil {
		return sp, Snapshot{}, warnings, fmt.Errorf("bar script compile error: %w", err)
	}

	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: 32 << 20})
	cookies, _ := NewCookieJar("")
	storage, _ := NewKVStore("")
	var logs []string
	if !sp.NotificationPerm && strings.Contains(sp.Script, "$metrix.notify") {
		warnings = append(warnings, "$metrix.notify requires <permissions><notifications/></permissions>")
	}
	if err := installBarGlobals(rt, sp, cookies, storage, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, func(line string) {
		logs = append(logs, line)
	}, func() string {
		return normalizeBarLang(lang)
	}, nil); err != nil {
		return sp, Snapshot{}, warnings, err
	}
	if _, err := installSources(rt, sp, nil, Options{}); err != nil {
		return sp, Snapshot{}, warnings, err
	}
	if err := rt.Load(mod); err != nil {
		return sp, Snapshot{}, warnings, fmt.Errorf("bar script load error: %w", err)
	}
	defVal, hasDef := rt.Export("default")
	if !hasDef || defVal.IsUndefined() || defVal.IsNull() {
		return sp, Snapshot{}, warnings, errors.New("bar script must export default { render(env) { ... } }")
	}
	renderFn, err := rt.Get(defVal, "render")
	if err != nil || !engine.IsCallable(renderFn) {
		return sp, Snapshot{}, warnings, errors.New("bar default export must provide a callable render(env) method")
	}
	envVal, err := envJSONValue(rt, sp, nil, lang)
	if err != nil {
		return sp, Snapshot{}, warnings, err
	}
	resVal, err := rt.CallFunction(renderFn, defVal, envVal)
	if err != nil {
		return sp, Snapshot{}, warnings, fmt.Errorf("initial render(env) failed: %w", err)
	}
	snap, _, err := extractSnapshot(rt, resVal, sp, desktopBinding{})
	if err != nil {
		return sp, Snapshot{}, warnings, fmt.Errorf("invalid render(env) return value: %w", err)
	}
	snap.Logs = logs
	if snap.Tray != nil && utf8.RuneCountInString(snap.Tray.Title) > 12 {
		warnings = append(warnings, fmt.Sprintf("tray.title %q exceeds 12 characters and will be truncated in the menu bar", snap.Tray.Title))
	}
	if snap.Tray == nil && snap.Panel == nil && snap.Card == nil && snap.Desktop == nil && snap.Dock == nil && snap.Detail == nil {
		warnings = append(warnings, "render(env) returned no tray, panel, card, desktop, dock, or detail output")
	}
	if sp.HasDeclaredDetail() && snap.Detail == nil {
		warnings = append(warnings, "component declares detail surface or detail-layout, but render(env) returned no detail output")
	}
	if strings.Contains(sp.Script, "$metrix.openDetail") && snap.Detail == nil && !sp.HasDeclaredDetail() {
		warnings = append(warnings, "$metrix.openDetail() is called, but no detail surface is declared or returned (will fall back to panel)")
	}
	if sp.DeclaresSurface("card") && snap.Card == nil {
		warnings = append(warnings, "component declares card surface, but render(env) returned no card output (will fall back to panel)")
	}
	if sp.DeclaresSurface("desktop") && snap.Desktop == nil {
		warnings = append(warnings, "component declares desktop surface, but render(env) returned no desktop output (will fall back to panel or card)")
	}
	if sp.DeclaresSurface("dock") && snap.Dock == nil {
		warnings = append(warnings, "component declares dock surface, but render(env) returned no dock output (will fall back to panel)")
	}
	return sp, snap, warnings, nil
}
