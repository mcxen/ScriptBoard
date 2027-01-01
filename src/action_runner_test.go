package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		drainActiveHeadless()
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	drainActiveHeadless()
	if !cond() {
		t.Fatal("condition was not met before timeout")
	}
}

func TestCardTriggerFabricActionPassesVarsAndInput(t *testing.T) {
	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)
	// Simulate a community install where store ID differs from data().id.
	sc := store.Script{
		ID: "comm-mijia-home-12345", CommunityID: "mijia-home", Name: "米家智控", Home: true, Origin: store.OriginCommunity,
		Source: `
export function meta() {
  return { name: "米家智控", platforms: ["desktop", "mobile"], needs: ["network"],
    vars: [{ key: "apiSecret", label: "密钥", type: "password", default: "default-key" }],
    sources: {} };
}
export function data() {
  return { id: "mijia-home", version: "1.0.0", operations: {
    setProperty: { kind: "sink", sideEffect: "write", readOnly: false, outputSchema: "mijia.res.v1" }
  } };
}
export async function setProperty(input, ctx) {
  return { message: "ok", input, vars: ctx.vars };
}
export function render() {
  return { title: "米家智控", big: "1", sub: "在线", layout: { actions: "always", title: "show" }, actions: [
    { id: "on", label: "开灯", action: "fabric:self/setProperty", params: { targetDid: "1001", value: true } }
  ] };
}
`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	for _, s := range a.store.Scripts() {
		a.setComponentHome(s, s.ID == sc.ID)
	}
	if !a.setParamForTest(sc.ID, "apiSecret", "user-secret") {
		t.Fatal("failed to set apiSecret param")
	}

	var mu sync.Mutex
	var gotComp, gotOp string
	var gotInput any
	var gotVars map[string]string
	a.actionRunner = ActionRunner{
		RunFabric: func(ctx context.Context, compID, opName string, input any, opts fabric.InvokeOptions) (fabric.Envelope, error) {
			mu.Lock()
			gotComp, gotOp, gotInput, gotVars = compID, opName, input, opts.Vars
			mu.Unlock()
			return fabric.Envelope{Data: map[string]any{"message": "灯已打开"}, Meta: fabric.EnvelopeMeta{LatencyMs: 12}}, nil
		},
	}

	tt := ui.NewTester(a.view, 1200, 860)
	settle(tt)
	requireText(t, tt, "开灯")
	click(t, tt, "开灯")
	waitUntil(t, 3*time.Second, func() bool {
		settle(tt)
		mu.Lock()
		defer mu.Unlock()
		return gotOp != "" && tt.HasText("灯已打开")
	})
	settle(tt)
	mu.Lock()
	gotCompCopy, gotOpCopy, gotInputCopy := gotComp, gotOp, gotInput
	mu.Unlock()
	if gotCompCopy != "mijia-home" || gotOpCopy != "setProperty" {
		t.Fatalf("called wrong fabric target: %s/%s", gotComp, gotOp)
	}
	mu.Lock()
	defer mu.Unlock()
	if gotVars["apiSecret"] != "user-secret" {
		t.Fatalf("expected user apiSecret in vars, got %v", gotVars)
	}
	im, ok := gotInputCopy.(map[string]any)
	if !ok || im["targetDid"] != "1001" || im["value"] != true {
		t.Fatalf("unexpected input passed to operation: %#v", gotInput)
	}

}

func (a *app) setParamForTest(id, k, v string) bool {
	sc, ok := a.store.Script(id)
	if !ok {
		return false
	}
	return a.writeComponentParam(sc, k, v, false)
}

func TestCardCommandTriggerPermissionsAndParams(t *testing.T) {
	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)
	if err := a.store.SaveCommand(cmdrun.Spec{
		ID: "mijia-set", Name: "米家设置", Shell: "sh", Command: `echo "got:$1"`, Params: []cmdrun.Param{{Key: "value", Label: "值", Required: true}}, Timeout: 5,
	}); err != nil {
		t.Fatal(err)
	}
	mkScript := func(id string, meta string) store.Script {
		// inline variable in params via render
		src := "export function meta() { return { name: '命令卡片', platforms: ['desktop'], needs: " + meta + ", vars: [{ key: 'val', label: 'v', default: 'v-default' }] }; }\nexport function render() { return { title: '命令卡片', big: '1', actions: [ { id: 'run', label: '执行测试', action: 'command:mijia-set', params: { value: '{val}' } } ] }; }"
		sc := store.Script{ID: id, Name: id, Source: src, Home: true, Origin: store.OriginUser}
		if err := a.store.SaveScript(sc); err != nil {
			t.Fatal(err)
		}
		return sc
	}

	scDenied := mkScript("cmd-denied", `["exec"]`)
	var calls atomic.Int32
	var lastParams map[string]string
	a.actionRunner = ActionRunner{
		RunCommand: func(ctx context.Context, sp cmdrun.Spec, params map[string]string) (cmdrun.Record, error) {
			lastParams = params
			calls.Add(1)
			return cmdrun.Record{OK: true, Stdout: "value=" + params["value"], DurationMs: 5}, nil
		},
	}
	// No exec grant -> rejected, zero calls.
	a.dispatchTriggerAction(scDenied, "command:mijia-set", map[string]any{"value": "{val}"}, nil)
	if calls.Load() != 0 {
		t.Fatal("ungranted command action must not run")
	}
	if len(a.pendingToasts) == 0 || a.pendingToasts[len(a.pendingToasts)-1].Type != "error" {
		t.Fatalf("expected permission error toast, got %+v", a.pendingToasts)
	}
	a.pendingToasts = nil

	// Grant exec + AllowExec -> runs once with expanded param.
	a.setGrant(scDenied.ID, caps.Exec, true)
	a.set.AllowExec = true
	_ = a.store.SetSettings(a.set)
	a.writeComponentParam(scDenied, "val", "hello-米家", false)
	a.dispatchTriggerAction(scDenied, "command:mijia-set", map[string]any{"value": "{val}"}, nil)
	waitUntil(t, 3*time.Second, func() bool { return calls.Load() == 1 })
	drainActiveHeadless()
	if lastParams["value"] != "hello-米家" {
		t.Fatalf("command param was not expanded: %+v", lastParams)
	}

	// Missing meta().needs declaration must also refuse even if AllowExec is globally on.
	scUndeclared := mkScript("cmd-undeclared", `[]`)
	a.dispatchTriggerAction(scUndeclared, "command:mijia-set", map[string]any{"value": "x"}, nil)
	if calls.Load() != 1 {
		t.Fatal("undeclared exec in meta().needs must not run command")
	}

	// Offline mode blocks everything.
	a.set.Offline = true
	a.dispatchTriggerAction(scDenied, "command:mijia-set", map[string]any{"value": "y"}, nil)
	if calls.Load() != 1 {
		t.Fatal("offline mode must block command execution")
	}
	a.set.Offline = false
}

func TestTriggerActionSecurityBoundaries(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{
		ID: "self-only", Name: "self-only", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "s" }; }
export function data() { return { id: "own-data", operations: { ping: { kind: "transform" } } }; }
export function ping() { return 1; }
export function render() { return { big: "1" }; }`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	// Cross-component target is rejected at resolve time.
	_, err := a.resolveTriggerForScript(sc, "fabric:other-component/danger", nil, nil)
	if err == nil {
		t.Fatal("cross-component fabric action must be rejected")
	}
	// self alias resolves to own data ID.
	ta, err := a.resolveTriggerForScript(sc, "fabric:self/ping", nil, nil)
	if err != nil || ta.Target != "own-data" || ta.ScriptID != sc.ID {
		t.Fatalf("self alias failed: %+v err=%v", ta, err)
	}
}

func TestMenuEntryFabricTriggerAction(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{ID: "menu-act", Name: "menu-act", Origin: store.OriginUser, Home: true,
		Source: `export function meta() { return { name: "m", menubar: true }; }
export function data() { return { id: "menu-act", operations: { doIt: { kind: "sink" } } }; }
export function doIt() { return { message: "done" }; }
export function render() { return { big: "1", menu: [{ label: "执行场景", action: "fabric:menu-act/doIt", params: { sceneId: "9001" } }] }; }`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	meta, err := a.metaOf(sc)
	if err != nil || !meta.Menubar {
		t.Fatalf("meta: %+v %v", meta, err)
	}
	s := engineScriptForTest(t, sc.Source)
	// Run menu rendering directly.
	res2, err := s.Run(t.Context(), engine.Input{Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if probs := engine.MenuBarProblems(meta, res2); len(probs) != 0 {
		t.Fatalf("menu bar problems: %v", probs)
	}
	items := a.menuEntryItems(sc, res2.Menu, 0)
	if len(items) != 1 || items[0].Click == nil || items[0].Label != "执行场景" {
		t.Fatalf("menu items not wired: %+v", items)
	}
}

func engineScriptForTest(t *testing.T, src string) *engine.Script {
	t.Helper()
	s, err := engine.Compile("test.js", src)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCardFabricActionShowsToastInUI(t *testing.T) {
	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)
	sc := store.Script{ID: "toast-card", Name: "toast-card", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "T", layout: { actions: "always" } }; }
export function data() { return { id: "toast-card", operations: { run: { kind: "sink" } } }; }
export function run() { return { message: "灯已点亮回执" }; }
export function render() { return { big: "1", actions: [{ id: "b", label: "点亮", action: "fabric:self/run" }] }; }`}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	for _, s := range a.store.Scripts() {
		a.setComponentHome(s, s.ID == sc.ID)
	}
	a.actionRunner = ActionRunner{
		RunFabric: func(ctx context.Context, compID, opName string, input any, opts fabric.InvokeOptions) (fabric.Envelope, error) {
			return fabric.Envelope{Data: map[string]any{"message": "灯已点亮回执"}}, nil
		},
	}
	tt := ui.NewTester(a.view, 1200, 860)
	settle(tt)
	requireText(t, tt, "点亮")
	click(t, tt, "点亮")
	waitUntil(t, 3*time.Second, func() bool {
		settle(tt)
		return tt.HasText("灯已点亮回执")
	})
}

func TestDataDetailWriteOperationFormAndRun(t *testing.T) {
	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)
	sc := store.Script{
		ID: "detail-writer", Name: "detail-writer", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "控制面板", platforms: ["desktop"], needs: ["network"], sources: {} }; }
export function data() {
  return { id: "detail-writer", version: "1.0.0", operations: {
    setLevel: {
      kind: "sink", sideEffect: "write", readOnly: false, outputSchema: "demo.res.v1",
      inputFields: [
        { key: "level", label: "亮度级别", type: "number", required: true, default: "30" },
        { key: "enabled", label: "开关状态", type: "boolean", default: "true" }
      ]
    }
  } };
}
export async function setLevel(input, ctx) { return { message: "level=" + input.level }; }
export function render() { return { title: "控制面板", big: "30" }; }`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var gotInput any
	a.actionRunner = ActionRunner{
		RunFabric: func(ctx context.Context, compID, opName string, input any, opts fabric.InvokeOptions) (fabric.Envelope, error) {
			mu.Lock()
			gotInput = input
			mu.Unlock()
			m, _ := input.(map[string]any)
			return fabric.Envelope{Data: map[string]any{"message": "level=" + fmt.Sprint(m["level"])}}, nil
		},
	}
	a.setActiveFabricOp(sc.ID, "setLevel")
	a.router.Push("/full/" + sc.ID + "/data")
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	requireText(t, tt, "执行操作")
	click(t, tt, "执行操作")
	waitUntil(t, 3*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gotInput != nil
	})
	settle(tt)
	mu.Lock()
	im, ok := gotInput.(map[string]any)
	mu.Unlock()
	if !ok || im["level"] != float64(30) || im["enabled"] != true {
		t.Fatalf("form values not passed correctly: %#v", gotInput)
	}
}

func TestCardActionFooterNeverClippedOnFixedHeightCards(t *testing.T) {
	a := newTestApp(t)
	sc := store.Script{
		ID: "fixed-card-actions", Name: "fixed-card-actions", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "固定卡片" }; }
export function render() {
  return { title: "固定卡片", big: "12", sub: "测试副标题", layout: { title: "show" },
    chart: { type: "kv", kv: [
      { label: "设备一", value: "在线", sub: "客厅" },
      { label: "设备二", value: "在线", sub: "书房" },
      { label: "设备三", value: "离线", sub: "卧室" },
      { label: "设备四", value: "在线", sub: "厨房" },
      { label: "设备五", value: "在线", sub: "阳台" }
    ] },
    actions: [
      { id: "a", label: "主开关", action: "set_var:mode=1" },
      { id: "b", label: "次开关", action: "refresh" }
    ] };
}`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	for _, s := range a.store.Scripts() {
		a.setComponentHome(s, s.ID == sc.ID)
	}
	tt := ui.NewTester(a.view, 1200, 860)
	settle(tt)
	ref, ok := tt.AccessNamed("主开关")
	if !ok {
		t.Fatal("primary footer button not rendered on fixed-height card")
	}
	if ref.Bounds.W <= 0 || ref.Bounds.H <= 0 || ref.Offscreen {
		t.Fatalf("footer button was clipped/offscreen: %+v", ref.Bounds)
	}
}
