package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMCPFabricControlPlaneTools(t *testing.T) {
	dir := t.TempDir()
	ro := false
	changed := 0
	srv := Server{
		DataDir:  dir,
		ReadOnly: func() bool { return ro },
		OnChange: func() { changed++ },
	}

	// 1. fabric_catalog lists generic core primitives + bundled data() JS components + http-json adapter.
	out, err := srv.call("fabric_catalog", nil)
	if err != nil {
		t.Fatalf("fabric_catalog: %v", err)
	}
	if !strings.Contains(out, `"token-hub-usage"`) || !strings.Contains(out, `"privacy"`) || !strings.Contains(out, `"http-json"`) {
		t.Fatalf("unexpected catalog: %s", out)
	}

	// 2. fabric_invoke runs pure transform operation token-hub-usage.normalize via JS runtime.
	out, err = srv.call("fabric_invoke", json.RawMessage(`{
		"component": "token-hub-usage",
		"operation": "normalize",
		"input": {"total": 200, "used": 50, "models": [{"name": "gpt-4o", "used": 50}]}
	}`))
	if err != nil {
		t.Fatalf("fabric_invoke: %v", err)
	}
	if !strings.Contains(out, `"remaining": 150`) || !strings.Contains(out, `"ai.quota.v1"`) {
		t.Fatalf("unexpected invoke output: %s", out)
	}

	// 3. pipeline_save -> pipeline_get -> pipeline_run -> pipeline_delete.
	pipeYAML := "id: test-filter\nversion: 1\nsteps:\n  - id: f\n    use: privacy.filter\n    input: ${input}\n    fields: [cookie]\noutput: ${f}\n"
	args, _ := json.Marshal(map[string]any{"content": pipeYAML})
	if _, err := srv.call("pipeline_save", args); err != nil {
		t.Fatalf("pipeline_save: %v", err)
	}
	if changed != 1 {
		t.Fatalf("expected OnChange=1 after pipeline_save, got %d", changed)
	}

	runOut, err := srv.call("pipeline_run", json.RawMessage(`{"id":"test-filter","input":{"cookie":"secret","ok":true}}`))
	if err != nil {
		t.Fatalf("pipeline_run: %v", err)
	}
	if strings.Contains(runOut, "secret") || !strings.Contains(runOut, `"ok": true`) {
		t.Fatalf("unexpected pipeline_run output: %s", runOut)
	}

	getOut, err := srv.call("pipeline_get", json.RawMessage(`{"id":"test-filter"}`))
	if err != nil || !strings.Contains(getOut, `"test-filter"`) {
		t.Fatalf("pipeline_get failed: err=%v out=%s", err, getOut)
	}

	// 4. fabric_adapter_save -> fabric_adapter_list -> fabric_adapter_delete.
	if _, err := srv.call("fabric_adapter_save", json.RawMessage(`{
		"id": "filter-endpoint",
		"protocol": "http-json",
		"enabled": true,
		"prefix": "/v1/endpoints/filter",
		"pipeline": "test-filter"
	}`)); err != nil {
		t.Fatalf("fabric_adapter_save: %v", err)
	}
	adList, err := srv.call("fabric_adapter_list", nil)
	if err != nil || !strings.Contains(adList, `"filter-endpoint"`) {
		t.Fatalf("fabric_adapter_list: err=%v out=%s", err, adList)
	}

	// ReadOnly blocks pipeline_delete and fabric_adapter_delete.
	ro = true
	if _, err := srv.call("pipeline_delete", json.RawMessage(`{"id":"test-filter"}`)); err == nil {
		t.Fatalf("expected ReadOnly to block pipeline_delete")
	}
	if _, err := srv.call("fabric_adapter_delete", json.RawMessage(`{"id":"filter-endpoint"}`)); err == nil {
		t.Fatalf("expected ReadOnly to block fabric_adapter_delete")
	}
	ro = false
	if _, err := srv.call("fabric_adapter_delete", json.RawMessage(`{"id":"filter-endpoint"}`)); err != nil {
		t.Fatalf("fabric_adapter_delete: %v", err)
	}
	if _, err := srv.call("pipeline_delete", json.RawMessage(`{"id":"test-filter"}`)); err != nil {
		t.Fatalf("pipeline_delete: %v", err)
	}
}
