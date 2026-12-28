package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRound2BarLangPassthrough(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	src := `<bar id="lang-probe" title="Lang"><script><![CDATA[
export default { render(env) { return { tray: { title: env.lang, icon: "activity" }, panel: "panel-lang=" + env.lang }; } }
]]></script></bar>`
	for _, lang := range []string{"zh", "en", "ja", "ru"} {
		out, isErr := callMCPTool(t, srv, "bar_run", map[string]any{"source": src, "lang": lang})
		if isErr {
			t.Fatalf("bar_run failed: %s", out)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(out), &payload); err != nil {
			t.Fatal(err)
		}
		tray := payload["tray"].(map[string]any)
		if tray["title"] != lang {
			t.Errorf("lang=%s got tray.title=%v (gate still rewriting lang)", lang, tray["title"])
		}
	}
}

func TestRound2TrayMenuActionAndIconValidation(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	src := `<bar id="tray-probe" title="Tray" icon="lucide:tv"><script><![CDATA[
export default { render() { return {
  tray: { title: "T", icon: "lucide:tv", menu: [{ label: "Refresh", action: () => $metrix.invalidate() }] },
  panel: "hello",
}; } }
]]></script></bar>`
	out, isErr := callMCPTool(t, srv, "bar_run", map[string]any{"source": src, "lang": "zh"})
	if isErr {
		t.Fatalf("bar_run failed: %s", out)
	}
	var runRes map[string]any
	_ = json.Unmarshal([]byte(out), &runRes)
	acts, _ := runRes["actions"].([]any)
	foundMenu := false
	for _, a := range acts {
		m := a.(map[string]any)
		if m["type"] == "MenuItem" {
			foundMenu = true
		}
	}
	if !foundMenu {
		t.Fatalf("tray menu item with action callback not registered in actions: %s", out[:600])
	}

	// bar_check: lucide:tv resolves via previewIconLookup, unknown lucide icon fails validation.
	chkOut, _ := callMCPTool(t, srv, "bar_check", map[string]any{"source": src, "lang": "zh"})
	var chk map[string]any
	_ = json.Unmarshal([]byte(chkOut), &chk)
	ti := chk["trayIcon"].(map[string]any)
	if ti["valid"] != true {
		t.Fatalf("lucide:tv should validate as valid: %+v (warnings=%v)", ti, chk["warnings"])
	}
	badSrc := strings.Replace(src, "lucide:tv", "lucide:nonexistent-icon-zzz-123", -1)
	badOut, _ := callMCPTool(t, srv, "bar_check", map[string]any{"source": badSrc, "lang": "zh"})
	_ = json.Unmarshal([]byte(badOut), &chk)
	if chk["trayIcon"].(map[string]any)["valid"] != false {
		t.Fatalf("unknown lucide icon must report valid=false: %s", badOut[:500])
	}
}

func TestRound2ScriptRunMetricsNowAndLang(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	src := `export function meta(){return {name:"Probe",sources:{}}} export function render(ctx){return {title:"P", big: String(ctx.metrics.weight[0].v) + "/" + String(ctx.now) + "/" + ctx.lang, lines: []};}`
	out, isErr := callMCPTool(t, srv, "script_run", map[string]any{
		"source": src, "lang": "ru", "now": 1700000000000,
		"metrics": map[string]any{"weight": []any{map[string]any{"t": 1699999999000, "v": 66.6}}},
	})
	if isErr {
		t.Fatalf("script_run failed: %s", out)
	}
	if !strings.Contains(out, `"big": "66.6/1700000000000/ru"`) {
		t.Fatalf("metrics/now/lang passthrough failed: %s", out[:600])
	}
}

func TestRound2DetailValidateNavStackStrictIgnoresFallback(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	// A panel-only bar without a detail surface yields detail_fallback warning only
	// when visual audit has no independent warnings; verify fallback code never blocks ok.
	src := `<bar id="panel-only" title="P"><script><![CDATA[
export default { render() { return { tray: { title: "P" }, panel: { type: "Text", props: { text: "Hello" } } }; } }
]]></script></bar>`
	out, isErr := callMCPTool(t, srv, "bar_detail_validate", map[string]any{"source": src, "lang": "zh", "strict": true})
	if isErr {
		t.Fatalf("bar_detail_validate failed: %s", out)
	}
	var res map[string]any
	_ = json.Unmarshal([]byte(out), &res)
	for _, w := range res["warnings"].([]any) {
		m := w.(map[string]any)
		if m["code"] == "detail_fallback" && res["ok"] != true {
			// ok may only be false if non-fallback warnings exist; verify by computing non-fallback count.
			nonFallback := 0
			for _, w2 := range res["warnings"].([]any) {
				if w2.(map[string]any)["code"] != "detail_fallback" {
					nonFallback++
				}
			}
			if nonFallback == 0 {
				t.Fatalf("detail_fallback alone blocked strict validation: %s", out)
			}
		}
	}
}
