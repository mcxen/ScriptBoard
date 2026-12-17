package mcpsvc

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/notify"
)

func TestBarCardPreviewAndAction(t *testing.T) {
	server := Server{DataDir: t.TempDir(), ReadOnly: func() bool { return true }}
	args := map[string]any{
		"source": `<bar id="card-test"><script><![CDATA[
			let count = 0;
			export default { render() { return {
				panel: h("Text", {preferredWidth: 330}, "Panel"),
				card: h("Column", {preferredWidth: 256}, h("Text", {}, "Card " + count),
					h("Button", {key:"increment", onClick:()=>{count++}}, "Add"))
			} } }
		]]></script></bar>`,
		"outputDir": t.TempDir(), "offline": true, "surface": "card",
		"steps": []map[string]any{{"key": "increment"}},
	}
	for _, tool := range []string{"bar_check", "bar_run", "bar_preview"} {
		out, failed := callMCPTool(t, server, tool, args)
		var result struct {
			Width                 int
			PanelTexts, CardTexts []string
			Preview               struct{ CardTexts []string }
		}
		if failed || json.Unmarshal([]byte(out), &result) != nil {
			t.Fatalf("%s: %s", tool, out)
		}
		switch tool {
		case "bar_check":
			if !strings.Contains(strings.Join(result.Preview.CardTexts, " "), "Card 0") {
				t.Fatal(out)
			}
		case "bar_run":
			if !strings.Contains(strings.Join(result.CardTexts, " "), "Card 1") {
				t.Fatal(out)
			}
		case "bar_preview":
			if result.Width != 256 || !strings.Contains(strings.Join(result.PanelTexts, " "), "Card 1") {
				t.Fatal(out)
			}
		}
	}
}

func TestTaskBoardSandbox(t *testing.T) {
	tpl, _ := bar.TemplateByID("task-board")
	srv := Server{DataDir: t.TempDir(), ReadOnly: func() bool { return true }}
	args := map[string]any{
		"source": tpl.Source, "lang": "en", "outputDir": t.TempDir(),
		"mockTask": map[string]any{
			"runId": "demo", "status": "waiting", "requestId": "review", "completed": 2, "total": 5,
			"params": map[string]any{"name": "Draft", "limit": 3, "verbose": false},
		},
		"steps": []map[string]any{
			{"key": "param:name", "actionArg": "Final"}, {"key": "param:limit", "actionArg": "2"},
			{"key": "param:verbose", "actionArg": true}, {"key": "continue"},
		},
	}
	for _, tool := range []string{"bar_run", "bar_preview"} {
		out, failed := callMCPTool(t, srv, tool, args)
		var result struct {
			Tray  bar.TraySpec
			Audit struct{ OK bool }
		}
		if failed || json.Unmarshal([]byte(out), &result) != nil || result.Tray.Title != "Sent" ||
			result.Tray.Progress == nil || *result.Tray.Progress != 40 || tool == "bar_preview" && !result.Audit.OK {
			t.Fatalf("%s: %s", tool, out)
		}
	}
	if _, err := os.Stat(filepath.Join(bar.ComponentDataDir(srv.DataDir, tpl.ID), "reply.json")); !os.IsNotExist(err) {
		t.Fatal("sandbox wrote a real response")
	}
}

func TestMCPBarInteractions(t *testing.T) {
	tpl, _ := bar.TemplateByID("focus-plan")
	srv := Server{DataDir: t.TempDir(), ReadOnly: func() bool { return true }}
	steps := []map[string]any{
		{"key": "task", "event": "change", "actionArg": "Write"},
		{"key": "presets", "event": "sort", "actionArg": "minutes"},
		{"key": "presets", "event": "change", "actionArg": "deep"},
		{"key": "mode", "actionArg": "study"},
		{"key": "rest", "actionArg": 7},
		{"key": "minutes", "actionArg": 45},
		{"key": "notify", "actionArg": true},
		{"key": "save"},
	}
	for _, tool := range []string{"bar_run", "bar_preview"} {
		out, failed := callMCPTool(t, srv, tool, map[string]any{"source": tpl.Source, "steps": steps, "lang": "en", "outputDir": t.TempDir(), "offline": true})
		var result struct {
			Steps         []bar.ActionInfo
			Notifications []notify.Message
			Tray          bar.TraySpec
			Audit         struct{ OK bool }
		}
		if failed || json.Unmarshal([]byte(out), &result) != nil || len(result.Steps) != len(steps) || len(result.Notifications) != 1 ||
			result.Notifications[0].Body != "Write · 45 + 7 min" || result.Tray.Title != "45m" || (tool == "bar_preview" && !result.Audit.OK) {
			t.Fatalf("%s: %s", tool, out)
		}
	}
	for _, bad := range []map[string]any{
		{"key": "task"}, {"key": "missing"}, {"key": "minutes", "actionArg": 121}, {"key": "notify", "actionArg": "false"},
		{"key": "mode", "actionArg": "other"}, {"key": "presets", "event": "change", "actionArg": "missing"},
	} {
		if out, failed := callMCPTool(t, srv, "bar_run", map[string]any{"source": tpl.Source, "steps": []any{bad}}); !failed || !strings.Contains(out, "step 1") {
			t.Errorf("accepted invalid action %v: %s", bad, out)
		}
	}
	for _, tool := range []string{"bar_inputs_set", "component_notify", "menubar_action"} {
		if out, failed := callMCPTool(t, srv, tool, nil); !failed || !strings.Contains(out, "只读") {
			t.Errorf("read-only %s: %s", tool, out)
		}
	}
}

func TestMCPLiveBarActions(t *testing.T) {
	tpl, _ := bar.TemplateByID("focus-plan")
	sp, _ := bar.Parse(tpl.Source)
	inst, err := bar.NewInstance(sp, bar.Options{Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(time.Second) {
		t.Fatal("not ready")
	}
	srv := Server{LiveBar: func(string) (*bar.Instance, error) { return inst, nil }}
	args := map[string]any{"id": sp.ID, "actionID": inst.Snapshot().Panel.Children[1].OnChangeID, "actionArg": "New"}
	if _, failed := callMCPTool(t, srv, "menubar_action", args); !failed {
		t.Fatal("accepted bare action id")
	}
	args["updatedAt"] = inst.Snapshot().UpdatedAt.Format(time.RFC3339Nano)
	if out, failed := callMCPTool(t, srv, "menubar_action", args); failed || inst.Snapshot().Tray.Tooltip != "New" {
		t.Fatal(out)
	}
	if _, failed := callMCPTool(t, srv, "menubar_action", args); !failed {
		t.Fatal("accepted stale action id")
	}
	if out, failed := callMCPTool(t, srv, "menubar_action", map[string]any{"id": sp.ID, "key": "minutes", "actionArg": 32}); failed || inst.Snapshot().Tray.Title != "32m" {
		t.Fatal(out)
	}
}

func TestMCPBarConfigurationAndNotifications(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	source := `<bar id="test-fields"><inputs><input name="count" type="number"/><input name="secret" type="password"/></inputs>
	<script><![CDATA[export default {render(env){return {tray:{title:String(env.inputs.count)},panel:$ui.input({type:"password",value:env.inputs.secret,disabled:true,onChange:()=>{}})}}}]]></script></bar>`
	if out, failed := callMCPTool(t, srv, "bar_save", map[string]any{"source": source}); failed {
		t.Fatal(out)
	}
	args := map[string]any{"id": "test-fields", "inputs": map[string]any{"count": 6, "secret": "secret-value"}}
	if out, failed := callMCPTool(t, srv, "bar_inputs_set", args); failed || strings.Contains(out, "secret-value") || !strings.Contains(out, "REDACTED") {
		t.Fatal(out)
	}
	args["inputs"] = map[string]any{"count": "bad"}
	if _, failed := callMCPTool(t, srv, "bar_inputs_set", args); !failed {
		t.Fatal("accepted non-number")
	}
	if out, failed := callMCPTool(t, srv, "bar_run", map[string]any{"id": "test-fields"}); failed || strings.Contains(out, "secret-value") || !strings.Contains(out, `"title": "6"`) || strings.Contains(out, `"onChangeID"`) {
		t.Fatal(out)
	}
	if _, failed := callMCPTool(t, srv, "component_notify", args); !failed {
		t.Fatal("sent without desktop")
	}
	var sent notify.Message
	srv.NotifyComponent = func(_ context.Context, id string, msg notify.Message) error { sent = msg; return nil }
	if out, failed := callMCPTool(t, srv, "component_notify", map[string]any{"id": "test-fields", "title": "hello", "notificationID": "replace"}); failed || sent.ID != "replace" || sent.Title != "hello" {
		t.Fatal(out)
	}
}
