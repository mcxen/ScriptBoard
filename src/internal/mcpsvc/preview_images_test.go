package mcpsvc

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/gif"
	"image/png"
	"os"
	"strings"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
)

type mcpContentItem struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

func callMCPContent(t *testing.T, srv Server, name string, args map[string]any) ([]mcpContentItem, bool) {
	t.Helper()
	raw := srv.Handle([]byte(reqCall(1, name, args)))
	var resp struct {
		Result struct {
			Content []mcpContentItem `json:"content"`
			IsError bool             `json:"isError"`
		} `json:"result"`
		Error *rpcError `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad JSON reply %s: %v", string(raw), err)
	}
	if resp.Error != nil {
		t.Fatalf("rpc error: %+v", resp.Error)
	}
	return resp.Result.Content, resp.Result.IsError
}

func TestMCPPreviewIncludeImageContentBlocks(t *testing.T) {
	dir := t.TempDir()
	srv := Server{DataDir: dir}
	tpl, ok := bar.TemplateByID("native-glass")
	if !ok {
		t.Fatal("missing native-glass template")
	}

	// Default behavior omits image blocks to stay compact for text-only clients.
	items, isErr := callMCPContent(t, srv, "bar_preview", map[string]any{
		"source":         tpl.Source,
		"theme":          "light",
		"scale":          1,
		"renderTrayIcon": false,
		"outputDir":      t.TempDir(),
	})
	if isErr || len(items) != 1 || items[0].Type != "text" {
		t.Fatalf("expected single text block by default, got err=%v len=%d", isErr, len(items))
	}

	// bar_preview with includeImage=true returns dark + light + trayIcon PNG blocks matching disk files.
	outDir := t.TempDir()
	items, isErr = callMCPContent(t, srv, "bar_preview", map[string]any{
		"source":       tpl.Source,
		"theme":        "both",
		"scale":        1,
		"offline":      true,
		"includeImage": true,
		"outputDir":    outDir,
	})
	if isErr {
		t.Fatalf("bar_preview includeImage failed: %+v", items)
	}
	var payload struct {
		DarkPath       string   `json:"darkPath"`
		LightPath      string   `json:"lightPath"`
		TrayIconPath   string   `json:"trayIconPath"`
		ImagesIncluded int      `json:"imagesIncluded"`
		ImageOrder     []string `json:"imageOrder"`
	}
	if err := json.Unmarshal([]byte(items[0].Text), &payload); err != nil {
		t.Fatalf("decode bar_preview payload: %v", err)
	}
	if payload.ImagesIncluded != len(items)-1 || payload.ImagesIncluded < 2 {
		t.Fatalf("unexpected image count: payload=%d blocks=%d order=%v", payload.ImagesIncluded, len(items)-1, payload.ImageOrder)
	}
	for i, kind := range payload.ImageOrder {
		blk := items[i+1]
		if blk.Type != "image" || blk.MimeType != "image/png" {
			t.Fatalf("block %d (%s) wrong type/mime: %q / %q", i+1, kind, blk.Type, blk.MimeType)
		}
		got, err := base64.StdEncoding.DecodeString(blk.Data)
		if err != nil {
			t.Fatalf("decode image block %d: %v", i+1, err)
		}
		if _, err := png.DecodeConfig(bytes.NewReader(got)); err != nil {
			t.Fatalf("invalid PNG in block %d (%s): %v", i+1, kind, err)
		}
		var diskPath string
		switch kind {
		case "dark":
			diskPath = payload.DarkPath
		case "light":
			diskPath = payload.LightPath
		case "trayIcon":
			diskPath = payload.TrayIconPath
		}
		want, err := os.ReadFile(diskPath)
		if err != nil || !bytes.Equal(want, got) {
			t.Fatalf("block %d (%s) bytes mismatch disk %q (err=%v)", i+1, kind, diskPath, err)
		}
	}

	// bar_detail_preview supports includeImage=true and lang=ja.
	items, isErr = callMCPContent(t, srv, "bar_detail_preview", map[string]any{
		"source":       tpl.Source,
		"theme":        "light",
		"viewport":     "narrow",
		"lang":         "ja",
		"scale":        1,
		"offline":      true,
		"includeImage": true,
		"outputDir":    t.TempDir(),
	})
	if isErr || len(items) != 2 || items[1].Type != "image" || items[1].MimeType != "image/png" {
		t.Fatalf("bar_detail_preview includeImage unexpected: err=%v len=%d", isErr, len(items))
	}

	// bar_icon_prepare supports includeImage=true.
	items, isErr = callMCPContent(t, srv, "bar_icon_prepare", map[string]any{
		"icon":         "gauge",
		"size":         32,
		"includeImage": true,
		"outputPath":   t.TempDir() + "/icon.png",
	})
	if isErr || len(items) != 2 || items[1].Type != "image" || items[1].MimeType != "image/png" {
		t.Fatalf("bar_icon_prepare includeImage unexpected: err=%v len=%d", isErr, len(items))
	}

	// kubai_preview supports includeImage=true returning image/gif.
	items, isErr = callMCPContent(t, srv, "kubai_preview", map[string]any{
		"icon":         "kubai:camera",
		"size":         32,
		"includeImage": true,
	})
	if isErr || len(items) != 2 || items[1].Type != "image" || items[1].MimeType != "image/gif" {
		t.Fatalf("kubai_preview includeImage unexpected: err=%v len=%d", isErr, len(items))
	}
	gifBytes, err := base64.StdEncoding.DecodeString(items[1].Data)
	if err != nil {
		t.Fatalf("decode kubai gif: %v", err)
	}
	if _, err := gif.DecodeAll(bytes.NewReader(gifBytes)); err != nil {
		t.Fatalf("invalid GIF in kubai_preview image block: %v", err)
	}
}

func TestSBAPreviewAllInputModesAndValidation(t *testing.T) {
	unifiedSrc := `export default {
  render(env) {
    const label = (env.storage && env.storage.get && env.storage.get("label")) || "Demo";
    return {
      title: "SBA Status",
      big: "42",
      sub: label,
      lines: [{ label: "Theme", value: env.theme || "dark" }],
    };
  },
};`
	h := &sbaTestHost{}
	ro := true
	srv := Server{DataDir: t.TempDir(), SBAHost: h, ReadOnly: func() bool { return ro }}

	// Tool is registered.
	found := false
	for _, tool := range AllTools() {
		if tool.Name == "sba_preview" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("sba_preview not registered in AllTools")
	}

	// 1. Inline unified source preview works read-only and returns image block.
	items, isErr := callMCPContent(t, srv, "sba_preview", map[string]any{
		"source": unifiedSrc,
		"manifest": map[string]any{
			"id":      "demo-sba",
			"name":    "Demo SBA",
			"version": "1.0.0",
		},
		"mock": map[string]any{
			"storage": map[string]any{"label": "SeededMock"},
		},
		"theme":          "light",
		"scale":          1,
		"renderTrayIcon": false,
		"includeImage":   true,
		"outputDir":      t.TempDir(),
	})
	if isErr {
		t.Fatalf("sba_preview inline failed: %+v", items)
	}
	if len(items) != 2 || items[1].Type != "image" || items[1].MimeType != "image/png" {
		t.Fatalf("expected text + 1 PNG image block, got %d items", len(items))
	}
	if !strings.Contains(items[0].Text, `"adapter": "sba"`) || !strings.Contains(items[0].Text, `"surface": "panel"`) {
		t.Fatalf("unexpected sba metadata in preview JSON:\n%s", items[0].Text)
	}

	// 2. Pack with sba_create, then preview packageBase64 offline across card surface.
	ro = false
	createdOut, isErr := callMCPTool(t, srv, "sba_create", map[string]any{
		"manifest": map[string]any{
			"id":      "demo-sba",
			"name":    "Demo SBA",
			"version": "1.1.0",
		},
		"source": unifiedSrc,
		"mock": map[string]any{
			"storage": map[string]any{"label": "PackedMock"},
		},
	})
	if isErr {
		t.Fatalf("sba_create failed: %s", createdOut)
	}
	var created struct {
		PackageBase64 string `json:"packageBase64"`
	}
	if err := json.Unmarshal([]byte(createdOut), &created); err != nil || created.PackageBase64 == "" {
		t.Fatalf("decode sba_create: err=%v out=%s", err, createdOut)
	}
	ro = true
	items, isErr = callMCPContent(t, srv, "sba_preview", map[string]any{
		"packageBase64":  created.PackageBase64,
		"surface":        "card",
		"theme":          "dark",
		"scale":          1,
		"renderTrayIcon": false,
		"includeImage":   true,
		"outputDir":      t.TempDir(),
	})
	if isErr || len(items) != 2 || !strings.Contains(items[0].Text, `"version": "1.1.0"`) {
		t.Fatalf("sba_preview packageBase64 failed: err=%v items=%+v", isErr, items[0].Text)
	}

	// 3. Installed package preview by id (including previous=true) works when read-only.
	ro = false
	rawV1, _ := base64.StdEncoding.DecodeString(created.PackageBase64)
	if _, err := h.InstallSBA(t.Context(), rawV1, "demo-sba"); err != nil {
		t.Fatal(err)
	}
	v2Out, isErr := callMCPTool(t, srv, "sba_create", map[string]any{
		"manifest": map[string]any{"id": "demo-sba", "name": "Demo SBA", "version": "2.0.0"},
		"source":   unifiedSrc,
	})
	if isErr {
		t.Fatalf("sba_create v2 failed: %s", v2Out)
	}
	var v2 struct {
		PackageBase64 string `json:"packageBase64"`
	}
	_ = json.Unmarshal([]byte(v2Out), &v2)
	rawV2, _ := base64.StdEncoding.DecodeString(v2.PackageBase64)
	if _, err := h.InstallSBA(t.Context(), rawV2, "demo-sba"); err != nil {
		t.Fatal(err)
	}
	ro = true
	items, isErr = callMCPContent(t, srv, "sba_preview", map[string]any{
		"id":             "demo-sba",
		"previous":       true,
		"surface":        "detail",
		"theme":          "light",
		"viewport":       "narrow",
		"scale":          1,
		"includeImage":   true,
		"outputDir":      t.TempDir(),
	})
	if isErr || len(items) != 2 || !strings.Contains(items[0].Text, `"version": "1.1.0"`) {
		t.Fatalf("sba_preview installed previous failed: err=%v out=%s", isErr, items[0].Text)
	}

	// 4. Rejects table package, invalid arg counts, and unknown keys cleanly.
	tableBlob, err := community.PackSBA(community.WidgetBundle{
		Detail: community.WidgetDetail{
			Manifest: community.Widget{ID: "tbl", Name: "Table", Version: "1.0.0", Kind: "table"},
			Source:   `{"columns":["Day"]}`,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, isErr := callMCPContent(t, srv, "sba_preview", map[string]any{"packageBase64": base64.StdEncoding.EncodeToString(tableBlob)}); !isErr {
		t.Fatal("expected table SBA preview to fail cleanly")
	}
	if _, isErr := callMCPContent(t, srv, "sba_preview", map[string]any{"source": unifiedSrc, "id": "demo-sba"}); !isErr {
		t.Fatal("expected multiple input selectors to fail")
	}
	if _, isErr := callMCPContent(t, srv, "sba_preview", map[string]any{"source": unifiedSrc, "bogusKey": true}); !isErr {
		t.Fatal("expected unknown argument to fail")
	}
}
