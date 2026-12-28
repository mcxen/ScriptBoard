package bar

import (
	"testing"
	"time"

	"github.com/MoeForge/moejs"
)

const hostHelpersStub = `export default { render() { return { tray: { title: "ok" } }; } };`

func newHostHelpersInstance(t *testing.T, lang string) *Instance {
	t.Helper()
	inst, err := NewInstance(Spec{ID: "host-helpers", Script: hostHelpersStub}, Options{Lang: lang, Offline: true})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	t.Cleanup(inst.Close)
	if !inst.WaitIdle(2 * time.Second) {
		t.Fatal("initial idle timeout")
	}
	return inst
}

func jsNum(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	}
	return -1
}

// evalJS runs a synchronous classic script on the event loop and converts its
// completion value to Go.
func evalJS(t *testing.T, inst *Instance, src string) any {
	t.Helper()
	prog, err := moejs.CompileScript("test-eval.js", src)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	ch := make(chan any, 1)
	ok := inst.loop.RunOnLoop(func(r *moejs.Runtime) {
		v, err := r.RunScript(prog)
		if err != nil {
			ch <- err
			return
		}
		out, err := r.ToGo(v)
		if err != nil {
			ch <- err
			return
		}
		ch <- out
	})
	if !ok {
		t.Fatal("loop rejected eval")
	}
	select {
	case out := <-ch:
		if e, ok := out.(error); ok {
			t.Fatalf("eval: %v", e)
		}
		return out
	case <-time.After(3 * time.Second):
		t.Fatal("eval timeout")
		return nil
	}
}

// evalAsyncJS runs an async IIFE body (the body may `return` a value) and
// awaits its Promise on the event loop.
func evalAsyncJS(t *testing.T, inst *Instance, body string) any {
	t.Helper()
	prog, err := moejs.CompileScript("test-async.js", "(async function () {\n"+body+"\n})();")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	ch := make(chan any, 1)
	ok := inst.loop.RunOnLoop(func(r *moejs.Runtime) {
		p, err := r.RunScript(prog)
		if err != nil {
			ch <- err
			return
		}
		settle := func(args []moejs.Value) {
			out, err := r.ToGo(moejs.Arg(args, 0))
			if err != nil {
				ch <- err
				return
			}
			ch <- out
		}
		onResolve := r.Function("onResolve", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			settle(args)
			return moejs.Undefined(), nil
		})
		onReject := r.Function("onReject", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			settle(args)
			return moejs.Undefined(), nil
		})
		thenFn, err := r.Get(p, "then")
		if err != nil {
			ch <- err
			return
		}
		if _, err := r.CallFunction(thenFn, p, onResolve, onReject); err != nil {
			ch <- err
		}
	})
	if !ok {
		t.Fatal("loop rejected async eval")
	}
	select {
	case out := <-ch:
		if e, ok := out.(error); ok {
			t.Fatalf("async eval: %v", e)
		}
		return out
	case <-time.After(5 * time.Second):
		t.Fatal("async eval timeout")
		return nil
	}
}

func TestMetrixLangTAndSourceStatus(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	if got := evalJS(t, inst, `$metrix.t("中文", "English")`); got != "中文" {
		t.Fatalf("zh t = %v", got)
	}
	inst.SetLang("en")
	if got := evalJS(t, inst, `$metrix.t("中文", "English")`); got != "English" {
		t.Fatalf("en t = %v", got)
	}
	if got := evalJS(t, inst, `$metrix.lang`); got != "en" {
		t.Fatalf("lang getter = %v", got)
	}

	// sourceStatus follows the live lang and renders the localized empty label.
	spec := Spec{ID: "status-lang", Script: `
export default {
  render() {
    return { panel: $metrix.sourceStatus({data: []}, {
      showUpdatedAt:false, showLogin:false, showRetry:false, showRefresh:false
    }) };
  }
}`}
	inst2, err := NewInstance(spec, Options{Lang: "en", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	defer inst2.Close()
	if !inst2.WaitIdle(2 * time.Second) {
		t.Fatal("status instance idle timeout")
	}
	if texts := CollectTexts(inst2.Snapshot().Panel); !containsText(texts, "No data") {
		t.Fatalf("en status texts = %v", texts)
	}
	inst2.SetLang("zh")
	if !inst2.WaitIdle(2 * time.Second) {
		t.Fatal("after SetLang idle timeout")
	}
	if texts := CollectTexts(inst2.Snapshot().Panel); !containsText(texts, "暂无数据") {
		t.Fatalf("zh status texts = %v", texts)
	}
}

func TestMetrixFormatExtensionsAndCompat(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	cases := []struct {
		src  string
		want string
	}{
		{`$metrix.format.number(1234567.5, 1)`, "1,234,567.5"},
		{`$metrix.format.compact(12345)`, "1.2万"},
		{`$metrix.format.compact(12345, {lang:"en"})`, "12.3K"},
		{`$metrix.format.pad2(7)`, "07"},
		{`$metrix.format.bytes(2048)`, "2 KiB"},
		{`$metrix.format.time(1700000000000, {offset:480})`, "06:13:20"},
		{`$metrix.format.dateTime(1700000000000, {offset:480})`, "2023-11-15 06:13:20"},
		{`$metrix.format.duration(3725000, {lang:"en"})`, "1h 2m 5s"},
		{`$metrix.format.relative(1700000000000-60000, {now:1700000000000, lang:"en"})`, "1 min ago"},
		// Legacy functions remain compatible.
		{`$metrix.format.percent(0.5, 1)`, "50.0%"},
		{`$metrix.format.money(12.5, "CNY", 1)`, "¥12.5"},
		{`$metrix.format.quota(3, 10, "GB")`, "3 / 10 GB"},
	}
	for _, c := range cases {
		if got := evalJS(t, inst, c.src); got != c.want {
			t.Errorf("%s = %v, want %q", c.src, got, c.want)
		}
	}
}

func TestMetrixStorageJSON(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	evalJS(t, inst, `$metrix.storage.setJSON("obj", {a:1, b:[2,3]})`)
	if got := evalJS(t, inst, `JSON.stringify($metrix.storage.getJSON("obj", null))`); got != `{"a":1,"b":[2,3]}` {
		t.Fatalf("getJSON = %v", got)
	}
	if got := evalJS(t, inst, `$metrix.storage.getJSON("missing", "fb")`); got != "fb" {
		t.Fatalf("missing fallback = %v", got)
	}
	evalJS(t, inst, `$metrix.storage.set("bad", "{not json")`)
	if got := evalJS(t, inst, `$metrix.storage.getJSON("bad", "fb")`); got != "fb" {
		t.Fatalf("corrupt fallback = %v", got)
	}
	evalJS(t, inst, `$metrix.storage.setJSON("u", undefined)`)
	if got := evalJS(t, inst, `$metrix.storage.get("u")`); got != nil {
		t.Fatalf("undefined key = %v, want null", got)
	}
	evalJS(t, inst, `$metrix.storage.setJSON("n", null)`)
	if got := evalJS(t, inst, `$metrix.storage.getJSON("n", "fb")`); got != nil {
		t.Fatalf("null json = %v, want nil", got)
	}
}

func TestMetrixResourceDedupSWRThrottleIsolation(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")

	// Same key returns the same controller; concurrent refresh de-duplicates.
	res := evalAsyncJS(t, inst, `
		var calls = 0;
		var r = $metrix.resource("dedup", {
			storageKey: "test_res",
			fetch: function () { calls++; return Promise.resolve("d1"); }
		});
		var p1 = r.refresh();
		var p2 = r.refresh();
		await Promise.all([p1, p2]);
		return { same: $metrix.resource("dedup", {fetch:function(){}}) === r, calls: calls, data: r.data, loading: r.loading };
	`).(map[string]any)
	if res["same"] != true || jsNum(res["calls"]) != 1 || res["data"] != "d1" || res["loading"] != false {
		t.Fatalf("dedup result = %#v", res)
	}

	// load() serves fresh ttl cache without a request; force refresh refetches.
	res = evalAsyncJS(t, inst, `
		var calls = 0;
		var r = $metrix.resource("swr", {
			storageKey: "test_res", ttl: 60000,
			fetch: function () { calls++; return Promise.resolve("v" + calls); }
		});
		await r.load();
		await r.load();
		var cached = calls;
		await r.refresh(true);
		return { cached: cached, afterForce: calls, data: r.data };
	`).(map[string]any)
	if jsNum(res["cached"]) != 1 || jsNum(res["afterForce"]) != 2 || res["data"] != "v2" {
		t.Fatalf("SWR result = %#v", res)
	}

	// minInterval throttles non-forced refresh but force bypasses.
	res = evalAsyncJS(t, inst, `
		var calls = 0;
		var r = $metrix.resource("throttle", {
			storageKey: "test_res", minInterval: 60000,
			fetch: function () { calls++; return Promise.resolve("x"); }
		});
		await r.refresh(true);
		await r.refresh(false);
		var throttled = calls;
		await r.refresh(true);
		return { throttled: throttled, forced: calls };
	`).(map[string]any)
	if jsNum(res["throttled"]) != 1 || jsNum(res["forced"]) != 2 {
		t.Fatalf("minInterval result = %#v", res)
	}

	// Different keys keep isolated state and controller identity.
	res = evalAsyncJS(t, inst, `
		var a = $metrix.resource("iso-a", {storageKey:"test_res", fetch:function(){return Promise.resolve("A");}});
		var b = $metrix.resource("iso-b", {storageKey:"test_res", fetch:function(){return Promise.resolve("B");}});
		await Promise.all([a.refresh(), b.refresh()]);
		return { same: a === b, a: a.data, b: b.data, ka: a.key, kb: b.key };
	`).(map[string]any)
	if res["same"] != false || res["a"] != "A" || res["b"] != "B" || res["ka"] != "iso-a" || res["kb"] != "iso-b" {
		t.Fatalf("isolation result = %#v", res)
	}
}

func TestMetrixResourceErrorKeepsData(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	evalJS(t, inst, `$metrix.storage.setJSON("sb_resource_v1:errkeep", {data:"cached", updatedAt: Date.now()})`)
	res := evalAsyncJS(t, inst, `
		var r = $metrix.resource("errkeep", {
			storageKey: "sb_resource_v1",
			fetch: function () { return Promise.reject(new Error("network down")); }
		});
		var before = r.data;
		var returned = await r.refresh(true);
		return {
			before: before,
			returnedSame: returned === r,
			data: r.data,
			error: r.error && r.error.message,
			loading: r.loading
		};
	`).(map[string]any)
	if res["before"] != "cached" || res["returnedSame"] != true || res["data"] != "cached" ||
		res["error"] != "network down" || res["loading"] != false {
		t.Fatalf("error/stale result = %#v", res)
	}
}

func TestMetrixResourcePersistenceRestore(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	evalAsyncJS(t, inst, `
		var r = $metrix.resource("persist", {
			storageKey: "sb_resource_v1",
			fetch: function () { return Promise.resolve({hello:"world"}); }
		});
		await r.refresh(true);
	`)
	raw := evalJS(t, inst, `$metrix.storage.get("sb_resource_v1:persist")`)
	if raw == nil {
		t.Fatal("resource did not persist")
	}
	got := evalJS(t, inst, `
		var r2 = $metrix.resource("persist", {storageKey:"sb_resource_v1", fetch:function(){return Promise.resolve(null);}});
		JSON.stringify(r2.data);
	`)
	if got != `{"hello":"world"}` {
		t.Fatalf("restored data = %v", got)
	}
}

func TestMetrixFetchJSONStatus(t *testing.T) {
	inst := newHostHelpersInstance(t, "zh")
	// fetchJSON is defined; without a global fetch in offline test it should
	// reject with a readable error rather than throw synchronously.
	res := evalAsyncJS(t, inst, `
		try {
			await $metrix.fetchJSON("https://example.invalid/x");
			return { ok: true };
		} catch (e) {
			return { ok: false, message: String(e && e.message || e), status: e && e.status };
		}
	`)
	m, _ := res.(map[string]any)
	if m == nil || m["ok"] != false || m["message"] == "" {
		t.Fatalf("fetchJSON failure result = %#v", res)
	}
}

func TestMetrixZonedTimeIANA(t *testing.T) {
	inst := newHostHelpersInstance(t, "en")
	res := evalJS(t, inst, `({
		s: $metrix.format.inZone(Date.UTC(2026, 6, 15, 17, 30), "America/New_York", { seconds: false }),
		w: $metrix.zonedTime(Date.UTC(2026, 0, 15, 17, 30), "America/New_York"),
		bad: $metrix.zonedTime(1700000000000, "No/Such_Zone")
	})`)
	m, _ := res.(map[string]any)
	if m == nil || m["s"] != "2026-07-15 13:30" || m["bad"] != nil {
		t.Fatalf("bar zonedTime = %#v", res)
	}
	wm, _ := m["w"].(map[string]any)
	if wm == nil || jsNum(wm["hour"]) != 12 || jsNum(wm["offsetMinutes"]) != -300 {
		t.Fatalf("bar winter parts = %#v", m["w"])
	}

	// Static CheckRender also runs installSources, so helpers must be present.
	_, snap, _, err := CheckRender(`<bar id="tzcheck"><script>
export default { render(env) {
  return { tray: { title: $metrix.format.inZone(Date.UTC(2026, 0, 15, 17, 30), "Asia/Shanghai", { seconds: false }) } };
} };
</script></bar>`, "zh")
	if err != nil {
		t.Fatalf("CheckRender: %v", err)
	}
	if snap.Tray == nil || snap.Tray.Title != "2026-01-16 01:30" {
		t.Fatalf("CheckRender tray = %+v", snap.Tray)
	}
}
