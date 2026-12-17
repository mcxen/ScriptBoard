package mcpsvc

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"scriptboard/src/internal/monitor"
	"scriptboard/src/internal/store"
)

func TestMonitorMCPPairReadPinAndReply(t *testing.T) {
	producer := Server{DataDir: t.TempDir()}
	viewer := Server{DataDir: t.TempDir()}
	root := monitor.Root(producer.DataDir)
	config := monitor.Config{Name: "Studio", Port: 9889, ReadKey: monitor.Key(), WriteKey: monitor.Key()}
	if err := root.SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(root.Handler(config))
	defer server.Close()
	invoke := func(server Server, tool string, arguments map[string]any) string {
		t.Helper()
		out, failed := callMCPTool(t, server, "monitor_"+tool, arguments)
		if failed || strings.Contains(out, config.ReadKey) || strings.Contains(out, config.WriteKey) {
			t.Fatalf("failed or exposed credentials in %s: %s", tool, out)
		}
		return out
	}
	invoke(producer, "publish", map[string]any{"id": "build", "state": map[string]any{"title": "Build 3", "status": "waiting", "requestId": "request-1", "params": []map[string]any{{"key": "rate", "value": 4, "max": 6}}}})
	invoke(producer, "status", nil)
	out := invoke(viewer, "connect", map[string]any{"address": server.URL, "key": config.WriteKey})
	var pair struct{ Device monitor.Device }
	if json.Unmarshal([]byte(out), &pair) != nil || pair.Device.ID == "" {
		t.Fatal(out)
	}
	args := map[string]any{"device": pair.Device.ID, "id": "build"}
	invoke(viewer, "status", nil)
	if !strings.Contains(invoke(viewer, "list", args), "Build 3") {
		t.Fatal("share missing")
	}
	out = invoke(viewer, "read", args)
	var state monitor.State
	if json.Unmarshal([]byte(out), &state) != nil || !state.Writable {
		t.Fatal(out)
	}
	args["menu"] = true
	invoke(viewer, "pin", args)
	storage, err := store.Open(viewer.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	script, ok := storage.Script(monitor.WidgetID(pair.Device.ID, "build"))
	if !ok || !script.Home || !storage.Settings().Placement(script.ID, true).MenuBar || strings.Contains(script.Source, config.WriteKey) {
		t.Fatal("invalid monitor placement")
	}
	args["revision"] = state.Revision
	args["params"] = map[string]any{"rate": 6}
	viewer.ReadOnly = func() bool { return true }
	for _, tool := range []string{"publish", "remove", "pin", "forget", "connect", "control"} {
		if out, failed := callMCPTool(t, viewer, "monitor_"+tool, args); !failed || !strings.Contains(out, "只读") {
			t.Fatal(tool, out)
		}
	}
	invoke(viewer, "read", args)
	viewer.ReadOnly = nil
	invoke(viewer, "control", args)
	if out := invoke(producer, "reply", map[string]any{"id": "build"}); !strings.Contains(out, `"rate":6`) {
		t.Fatal(out)
	}
	invoke(viewer, "forget", args)
	invoke(producer, "remove", map[string]any{"id": "build"})
	if out, failed := callMCPTool(t, viewer, "monitor_read", args); !failed {
		t.Fatal(out)
	}
}
