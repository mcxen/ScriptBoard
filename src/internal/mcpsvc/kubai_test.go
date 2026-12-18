package mcpsvc

import (
	"bytes"
	"encoding/json"
	"image/gif"
	"os"
	"strings"
	"testing"

	"scriptboard/src/internal/kubai"
)

func TestKubaiCatalogAndPreview(t *testing.T) {
	server := Server{DataDir: t.TempDir(), ReadOnly: func() bool { return true }}
	out, failed := callMCPTool(t, server, "icon_catalog", map[string]any{"library": "kubai", "query": "camera", "limit": 1})
	var result struct {
		Icons []kubai.Entry
		Total int
	}
	if failed || json.Unmarshal([]byte(out), &result) != nil || result.Total < 3 || len(result.Icons) != 1 || result.Icons[0].Name != "kubai:line:camera" {
		t.Fatal(out)
	}
	for _, name := range []string{"kubai:camera", "kubai:duotone:folder", "kubai:color:download"} {
		out, failed = callMCPTool(t, server, "kubai_preview", map[string]any{"icon": name, "size": 40})
		var preview struct{ PreviewPath string }
		if failed || json.Unmarshal([]byte(out), &preview) != nil {
			t.Fatal(out)
		}
		raw, err := os.ReadFile(preview.PreviewPath)
		os.Remove(preview.PreviewPath)
		if err != nil {
			t.Fatal(err)
		}
		animation, err := gif.DecodeAll(bytes.NewReader(raw))
		if err != nil || len(animation.Image) < 8 || bytes.Equal(animation.Image[0].Pix, animation.Image[4].Pix) {
			t.Fatalf("%s GIF: %v", name, err)
		}
		out, failed = callMCPTool(t, server, "bar_icon_prepare", map[string]any{"icon": name, "outputPath": t.TempDir() + "/icon.png"})
		if failed || !strings.Contains(out, `"kind": "kubai"`) || !strings.Contains(out, "data:image/png;base64,") {
			t.Fatal(out)
		}
	}
	for _, tool := range []string{"bar_icon_prepare", "kubai_preview"} {
		if _, failed := callMCPTool(t, server, tool, map[string]any{"icon": "kubai:nonexistent-xx"}); !failed {
			t.Fatalf("%s accepted nonexistent icon", tool)
		}
	}
}
