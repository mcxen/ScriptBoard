package engine

import (
	"testing"
)

func TestParseAndExpandTriggerActions(t *testing.T) {
	ta, ok := ParseTriggerAction("fabric:mijia-home/setProperty", map[string]any{
		"targetDid": "{targetDid}",
		"value":     "{{propValue}}",
		"label":     "灯 {targetDid}",
	}, map[string]any{"mode": "{propName}"})
	if !ok || ta.Kind != "fabric" || ta.Target != "mijia-home" || ta.Operation != "setProperty" || ta.Input == nil {
		t.Fatalf("bad fabric action: %+v ok=%v", ta, ok)
	}
	exp := ta.Expand(map[string]string{"targetDid": "1001", "propValue": "60", "propName": "brightness"})
	if exp.Params["targetDid"] != "1001" || exp.Params["value"] != float64(60) || exp.Params["label"] != "灯 1001" {
		t.Fatalf("unexpected expanded params: %#v", exp.Params)
	}
	if exp.Input["mode"] != "brightness" {
		t.Fatalf("unexpected input: %+v", exp.Input)
	}

	cmd, ok := ParseTriggerAction("command:mijia-toggle#"+`{"on":"true","n":2}`, nil, nil)
	if !ok || cmd.Kind != "command" || cmd.Target != "mijia-toggle" || cmd.Params["n"] != float64(2) {
		t.Fatalf("bad command action: %+v ok=%v", cmd, ok)
	}
	for _, bad := range []string{
		"fabric:onlyone", "fabric:/missing", "fabric:comp/", "fabric:self/op@other", "command:", "command:bad/id", "command:x#notjson", "https://x",
	} {
		if IsTriggerAction(bad) {
			t.Errorf("expected invalid trigger action %q", bad)
		}
	}
}
