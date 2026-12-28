package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRound3ScriptRunNetProbePassthrough(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	src := `export function meta() { return { name: "NP", version: "1.0.0", netprobe: true }; }
export function render(ctx) {
  const hero = ctx.netprobe && ctx.netprobe.hero ? ctx.netprobe.hero.ip : "none";
  return { title: "np", big: String(hero) };
}`
	out, isErr := callMCPTool(t, srv, "script_run", map[string]any{
		"source":   src,
		"netprobe": map[string]any{"hero": map[string]any{"ip": "203.0.113.9"}},
	})
	if isErr {
		t.Fatalf("script_run with netprobe failed: %s", out)
	}
	if !strings.Contains(out, "203.0.113.9") {
		t.Fatalf("ctx.netprobe did not reach script: %s", out)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatal(err)
	}
	res := payload["result"].(map[string]any)
	if res["big"] != "203.0.113.9" {
		t.Fatalf("unexpected big: %v", res["big"])
	}
}
