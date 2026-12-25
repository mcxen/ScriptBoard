package mcpsvc

import (
	"os"
	"strings"
	"testing"
)

func TestMCPBarRemoteSources(t *testing.T) {
	s := Server{DataDir: t.TempDir()}
	b, err := os.ReadFile("../../../docs/examples/remote-source.bar")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"bar_detail_schema", "bar_detail_validate", "bar_check", "bar_run"} {
		t.Run(tool, func(t *testing.T) {
			args := map[string]any{"source": string(b)}
			want := `"sources"`
			if tool == "bar_detail_schema" {
				args = nil
				want = `"stale-if-error"`
			}
			if tool == "bar_run" {
				args["mockFetch"] = map[string]any{"https://jsonplaceholder.typicode.com/todos/1": map[string]any{"body": `{"title":"MCP demo","completed":true}`}}
				want = "已完成 · MCP demo"
			}
			got, failed := callMCPTool(t, s, tool, args)
			if failed || !strings.Contains(got, want) {
				t.Fatalf("missing %s: %s", want, got)
			}
			if tool == "bar_run" && (!strings.Contains(got, "source:main") || strings.Contains(got, "https://jsonplaceholder.typicode.com/todos/1")) {
				t.Fatalf("source request trace must not expose the resolved URL: %s", got)
			}
			if tool == "bar_check" || tool == "bar_detail_validate" {
				args["source"] = strings.Replace(string(b), `network="auto"`, `network="unknown"`, 1)
				if out, failed := callMCPTool(t, s, tool, args); !failed || !strings.Contains(out, "network") {
					t.Fatalf("invalid source accepted: %s", out)
				}
			}
		})
	}
}
