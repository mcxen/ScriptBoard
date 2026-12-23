package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/mcpsvc"
)

// TestUnifiedGatewayMCPAndFabricSharedPort verifies that MCP (/mcp) and SB Data
// Fabric (/v1/*) can share the same local port while enforcing independent API
// keys for control plane vs data plane, and shut down cleanly.
func TestUnifiedGatewayMCPAndFabricSharedPort(t *testing.T) {
	a := newTestApp(t)
	oldCopy := copyText
	copyText = func(string) {}
	defer func() { copyText = oldCopy }()
	defer func() {
		a.mcp.stop()
		a.fabricSrv.stop()
	}()

	port := freePort(t)
	mcpKey := mcpsvc.NewKey()
	fabKey := fabric.NewKey()

	st := a.store.Settings()
	st.MCP.Enabled = true
	st.MCP.Port = port
	st.MCP.Key = mcpKey
	st.Fabric.Enabled = true
	st.Fabric.Port = port
	st.Fabric.Key = fabKey
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	a.applyGateway()

	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	base := fabricBaseURL(st.Fabric)

	// 1. /mcp accepts MCP key, rejects Fabric key.
	callMCP := func(key string) int {
		req, _ := http.NewRequest(http.MethodPost, base+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if code := callMCP(mcpKey); code != http.StatusOK {
		t.Fatalf("/mcp with MCP key: got %d, want 200", code)
	}
	if code := callMCP(fabKey); code != http.StatusUnauthorized {
		t.Fatalf("/mcp with Fabric key must fail: got %d, want 401", code)
	}

	// 2. /v1/data accepts Fabric key, rejects MCP key.
	callData := func(key string) int {
		req, _ := http.NewRequest(http.MethodGet, base+"/v1/data", nil)
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if code := callData(fabKey); code != http.StatusOK {
		t.Fatalf("/v1/data with Fabric key: got %d, want 200", code)
	}
	if code := callData(mcpKey); code != http.StatusUnauthorized {
		t.Fatalf("/v1/data with MCP key must fail: got %d, want 401", code)
	}

	// 3. Turning off MCP keeps Data Fabric alive on the same port.
	st.MCP.Enabled = false
	a.saveMCP(st.MCP)
	if code := callData(fabKey); code != http.StatusOK {
		t.Fatalf("/v1/data after MCP turned off: got %d, want 200", code)
	}

	// 4. Turning off Fabric closes the listener.
	st.Fabric.Enabled = false
	a.saveFabric(st.Fabric)
	if _, err := client.Get(base + "/v1/data"); err == nil {
		t.Fatal("gateway still listening after both MCP and Fabric were disabled")
	}
}

func TestFabricSettingsShowOnlyWhenOn(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.settingsView, 780, 900)
	settle(tt)
	click(t, tt, "数据网关")
	requireText(t, tt, "开启数据网关")
	absent(t, tt, "数据接口密钥", "接入示例", "协议适配器")

	st := a.store.Settings()
	st.Fabric.Enabled = true
	st.Fabric.Key = fabric.NewKey()
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	tt = ui.NewTester(a.settingsView, 780, 900)
	settle(tt)
	settle(tt)
	for _, want := range []string{"开启数据网关", "数据接口密钥", "协议适配器", "接入示例", "复制数据目录 curl", "复制 Pipeline curl", "复制流式 SSE curl"} {
		requireText(t, tt, want)
	}
	// Core gateway settings must remain domain-agnostic (no hardcoded OpenAI/model inputs).
	absent(t, tt, "上游 OpenAI 地址", "主模型 / 视觉模型", "低额度模型", "故障备用模型")
}
