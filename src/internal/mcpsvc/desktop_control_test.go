package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

const desktopControlSource = `<bar id="desk-choice" title="Tasks"><script><![CDATA[
export default { render() { return {
  tray:{title:"12",menu:[{key:"tray-desk",label:"Float",action:"toggle_desktop"}]},
  panel:h("Column",{padding:12},
    h("Switch",{key:"desk-switch",label:"On desktop",action:"toggle_desktop"}),
    h("Button",{key:"desk-button",variant:"ghost",action:"toggle_desktop"},"Toggle desktop")),
  desktop:h("Text",{},"12 tasks")
} } }
]]></script></bar>`

func TestMCPOptionalDesktopControls(t *testing.T) {
	caps.SetOS(caps.Linux)
	t.Cleanup(func() { caps.SetOS("") })
	server := Server{DataDir: t.TempDir()}
	call := func(tool string, args map[string]any) string {
		t.Helper()
		out, failed := callMCPTool(t, server, tool, args)
		if failed {
			t.Fatalf("%s: %s", tool, out)
		}
		return out
	}
	call("bar_save", map[string]any{"source": desktopControlSource, "enabled": true})
	checkState := func(control string, pinned bool) {
		t.Helper()
		for _, tool := range []string{"tray_list", "menubar_show"} {
			out := call(tool, map[string]any{"id": "desk-choice"})
			type state struct {
				DesktopControl                  string
				DesktopPinned, DesktopSupported bool
			}
			var result struct{ Items, Eligible []state }
			if err := json.Unmarshal([]byte(out), &result); err != nil {
				t.Fatal(err)
			}
			rows := append(result.Items, result.Eligible...)
			if len(rows) != 1 || rows[0].DesktopControl != control || rows[0].DesktopPinned != pinned || !rows[0].DesktopSupported {
				t.Fatalf("%s: %+v", tool, rows)
			}
		}
	}
	checkState("off", false)
	for _, mode := range []string{"button", "switch"} {
		call("tray_set", map[string]any{"id": "desk-choice", "desktopControl": mode})
		checkState(mode, false)
	}
	for _, invalid := range []any{true, "pin", 4} {
		if _, failed := callMCPTool(t, server, "tray_set", map[string]any{"id": "desk-choice", "desktopControl": invalid}); !failed {
			t.Fatal("invalid desktopControl accepted")
		}
	}
	checkState("switch", false)
	steps := []map[string]any{{"key": "desk-switch", "event": "change", "actionArg": true}}
	for _, tool := range []string{"bar_run", "bar_preview"} {
		out := call(tool, map[string]any{"id": "desk-choice", "steps": steps, "outputDir": t.TempDir()})
		var result struct {
			DesktopPinned bool
			Actions       []bar.ActionInfo
			Tray          bar.TraySpec
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		if !result.DesktopPinned || len(result.Actions) != 3 || len(result.Tray.Menu) != 1 || !result.Tray.Menu[0].Checked {
			t.Fatalf("sandbox toggle: %s", out)
		}
		for _, action := range result.Actions {
			if action.HostAction != bar.DesktopAction || action.Key == "" {
				t.Fatalf("action missing key or host type: %+v", action)
			}
		}
	}
	checkState("switch", false)
	call("desktop_widget_set", map[string]any{"id": "desk-choice", "enabled": true})
	call("tray_set", map[string]any{"id": "desk-choice", "desktopControl": "off"})
	checkState("off", true)
	if out := call("app_info", nil); !strings.Contains(out, "toggle_desktop") || !strings.Contains(out, "desktopControl") {
		t.Fatal(out)
	}
	if out := call("bar_guide", nil); !strings.Contains(out, "toggle_desktop") {
		t.Fatal("missing developer instructions")
	}
	server.ReadOnly = func() bool { return true }
	if _, failed := callMCPTool(t, server, "tray_set", map[string]any{"id": "desk-choice", "desktopControl": "button"}); !failed {
		t.Fatal("read-only MCP accepted a change")
	}
	server.ReadOnly = nil
	storeFile, err := store.Open(server.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	component, _ := storeFile.Script("desk-choice")
	component.SBAWindows = "menuBar panel"
	if err := storeFile.SaveScript(component); err != nil {
		t.Fatal(err)
	}
	if _, failed := callMCPTool(t, server, "tray_set", map[string]any{"id": "desk-choice", "desktopControl": "switch"}); !failed {
		t.Fatal("missing SBA desktop window was ignored")
	}
}

func TestMCPLiveDesktopControlActions(t *testing.T) {
	sp, err := bar.Parse(desktopControlSource)
	if err != nil {
		t.Fatal(err)
	}
	changes := make(chan bool, 3)
	instance, err := bar.NewInstance(sp, bar.Options{Offline: true, OnDesktopChange: func(on bool) { changes <- on }})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	if !instance.WaitIdle(0) {
		t.Fatal("startup render did not settle")
	}
	server := Server{LiveBar: func(id string) (*bar.Instance, error) { return instance, nil }}
	args := map[string]any{"id": sp.ID, "key": "tray-desk", "event": "click"}
	if out, failed := callMCPTool(t, server, "menubar_action", args); failed || len(changes) != 1 || !<-changes {
		t.Fatalf("menu action: %s", out)
	}
	instance.SetDesktopState(true, true)
	if !instance.WaitIdle(0) {
		t.Fatal("state update timed out")
	}
	args["key"], args["event"], args["actionArg"] = "desk-switch", "change", false
	if out, failed := callMCPTool(t, server, "menubar_action", args); failed || len(changes) != 1 || <-changes {
		t.Fatalf("switch action: %s", out)
	}
	args["actionArg"] = "true"
	if _, failed := callMCPTool(t, server, "menubar_action", args); !failed || len(changes) != 0 {
		t.Fatal("invalid switch argument accepted")
	}
	instance.SetDesktopState(false, false)
	if !instance.WaitIdle(0) || len(bar.CollectActions(instance.Snapshot())) != 0 {
		t.Fatal("unsupported controls advertised as executable")
	}
}

func TestMCPDesktopControlRespectsSBAWindows(t *testing.T) {
	definition := sba.Native("sba", "component.js")
	definition.Windows = map[string]sba.WindowBinding{"menuBar": {}, "panel": {}}
	server := Server{DataDir: t.TempDir()}
	for _, supported := range []bool{false, true} {
		if supported {
			definition.Windows["desktop"] = sba.WindowBinding{}
		}
		source, err := (sba.Module{ID: "pin-sba", Name: "Pin", Version: "1", Definition: definition}).Source(
			`export default {render(){return {panel:h("Switch",{key:"pin",label:"Desktop",action:"toggle_desktop"})}}}`)
		if err != nil {
			t.Fatal(err)
		}
		out, failed := callMCPTool(t, server, "bar_check", map[string]any{"source": source})
		var result struct {
			Availability struct{ DesktopControl bool }
			Preview      struct{ Actions []bar.ActionInfo }
		}
		if failed || json.Unmarshal([]byte(out), &result) != nil || result.Availability.DesktopControl != supported || (len(result.Preview.Actions) > 0) != supported {
			t.Fatalf("expected SBA desktop eligibility %t: %s", supported, out)
		}
		_, failed = callMCPTool(t, server, "bar_run", map[string]any{"source": source, "steps": []map[string]any{{"key": "pin", "event": "change", "actionArg": true}}})
		if failed == supported {
			t.Fatalf("expected SBA switch availability %t", supported)
		}
	}
}

func TestMCPDesktopActionReturnsUpdatedPanel(t *testing.T) {
	sp, err := bar.Parse(desktopControlSource)
	if err != nil {
		t.Fatal(err)
	}
	pending := make(chan bool, 1)
	instance, err := bar.NewInstance(sp, bar.Options{Offline: true, OnDesktopChange: func(on bool) { pending <- on }})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	if !instance.WaitIdle(0) {
		t.Fatal("startup render did not settle")
	}
	server := Server{
		LiveBar: func(string) (*bar.Instance, error) { return instance, nil },
		MenuBarSnapshot: func(string) (map[string]any, bool) {
			if len(pending) == 0 {
				t.Fatal("missing desktop change")
			}
			on := <-pending
			instance.SetDesktopState(on, true)
			return map[string]any{"desktopPinned": on}, true
		},
	}
	for _, on := range []bool{true, false} {
		out, failed := callMCPTool(t, server, "menubar_action", map[string]any{"id": sp.ID, "key": "desk-switch", "event": "change", "actionArg": on})
		var result struct {
			DesktopPinned bool
			Panel         bar.Node
			Tray          bar.TraySpec
		}
		if failed || json.Unmarshal([]byte(out), &result) != nil || result.DesktopPinned != on || result.Panel.Children[0].Props["checked"] != on || result.Tray.Menu[0].Checked != on {
			t.Fatalf("inconsistent live response: %s", out)
		}
	}
}
