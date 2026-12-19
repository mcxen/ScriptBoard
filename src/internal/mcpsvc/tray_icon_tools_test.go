package mcpsvc

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const demoTrayIconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 5H19.5"/><rect x="6.5" y="8.8" width="11" height="5.4" rx="1.1"/><path d="M9.2 14.4L10.4 18.8"/><path d="M14.8 14.4L13.6 18.8"/><path d="M3.5 19H20.5"/></svg>`

const demoTrayIconBarXML = `<bar id="tray-icon-demo" title="Tray Icon Demo" version="1.0.0" category="developer" icon="film" refresh="5m">
  <script><![CDATA[
    const TRAY_SVG = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 5H19.5"/><rect x="6.5" y="8.8" width="11" height="5.4" rx="1.1"/><path d="M9.2 14.4L10.4 18.8"/><path d="M14.8 14.4L13.6 18.8"/><path d="M3.5 19H20.5"/></svg>';
    export default {
      render() {
        return {
          tray: { title: "12", icon: TRAY_SVG, iconTemplate: true, tooltip: "Tray icon demo" },
          panel: { type: "Column", props: { preferredWidth: 300, padding: 12, gap: 8 }, children: [
            { type: "Text", props: {}, children: ["Tray icon demo"] }
          ] }
        };
      }
    };
  ]]></script>
</bar>`

func TestBarCheckReportsTrayIconValidity(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, isErr := callMCPTool(t, srv, "bar_check", map[string]any{"source": demoTrayIconBarXML, "lang": "en"})
	if isErr {
		t.Fatalf("bar_check failed: %s", out)
	}
	var res struct {
		OK       bool `json:"ok"`
		TrayIcon struct {
			Kind     string `json:"kind"`
			Template bool   `json:"template"`
			Valid    bool   `json:"valid"`
			Error    string `json:"error"`
		} `json:"trayIcon"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_check: %v\n%s", err, out)
	}
	if !res.OK || !res.TrayIcon.Valid || res.TrayIcon.Kind != "svg" || !res.TrayIcon.Template {
		t.Fatalf("unexpected trayIcon report: %+v (err=%q)", res.TrayIcon, res.TrayIcon.Error)
	}
}

func TestBarToolsReportDynamicPanelSize(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	const source = `<bar id="dynamic-demo" title="Dynamic Demo" icon="panel-top">
  <script><![CDATA[
    const nav = $ui.createNav("list");
    export default {
      render() {
        return {
          tray: { title: "D" },
          panel: $ui.navStack(nav, {
            list: () => ({ minHeight: 96, maxHeight: 280, body: h("Box", { height: 500 }) })
          }, { dynamicHeight: true, preferredHeight: 180, maxHeight: 220 })
        };
      }
    };
  ]]></script>
</bar>`
	for _, tool := range []string{"bar_check", "bar_run", "bar_preview"} {
		out, isErr := callMCPTool(t, srv, tool, map[string]any{
			"source": source, "offline": true, "outputDir": t.TempDir(), "theme": "light",
		})
		if isErr {
			t.Fatalf("%s failed: %s", tool, out)
		}
		var result struct {
			PanelSize struct {
				MinHeight, MaxHeight int
				DynamicHeight        bool
			}
			MeasuredHeight int
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		size := result.PanelSize
		if size.MinHeight != 96 || size.MaxHeight != 220 || !size.DynamicHeight {
			t.Errorf("%s panelSize: %+v", tool, size)
		}
		if tool == "bar_preview" && result.MeasuredHeight != 220 {
			t.Errorf("measured height %d, want 220", result.MeasuredHeight)
		}
	}
}

func TestBarToolsInferPanelHeight(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	for _, tool := range []string{"bar_check", "bar_run", "bar_preview"} {
		out, failed := callMCPTool(t, srv, tool, map[string]any{
			"source": demoTrayIconBarXML, "offline": true, "outputDir": t.TempDir(), "theme": "light",
		})
		if failed {
			t.Fatalf("%s failed: %s", tool, out)
		}
		var result struct {
			PanelSize struct {
				DynamicHeight bool
				MaxHeight     int
			}
			MeasuredHeight int
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		if !result.PanelSize.DynamicHeight || result.PanelSize.MaxHeight != 512 {
			t.Errorf("%s panelSize: %+v", tool, result.PanelSize)
		}
		if tool == "bar_preview" && (result.MeasuredHeight <= 0 || result.MeasuredHeight >= result.PanelSize.MaxHeight) {
			t.Errorf("unexpected preview height %d", result.MeasuredHeight)
		}
	}
}

func TestBarCheckReportsStablePanelSize(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	const source = `<bar id="stable-demo" title="Stable Demo" version="1.0.0" category="developer" icon="panel-top">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "S" },
          panel: { type: "Column", props: { preferredWidth: 300, preferredHeight: 464, stableSize: true, padding: 12 }, children: [
            { type: "Text", props: {}, children: ["Stable"] }
          ] }
        };
      }
    };
  ]]></script>
</bar>`
	out, isErr := callMCPTool(t, srv, "bar_check", map[string]any{"source": source, "lang": "en"})
	if isErr {
		t.Fatalf("bar_check failed: %s", out)
	}
	var res struct {
		PanelSize struct {
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
			Stable bool    `json:"stable"`
		} `json:"panelSize"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_check: %v\n%s", err, out)
	}
	if res.PanelSize.Width != 300 || res.PanelSize.Height != 464 || !res.PanelSize.Stable {
		t.Fatalf("unexpected panelSize: %+v", res.PanelSize)
	}
}

func TestBarCheckRejectsBrokenTrayIconSVG(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	broken := strings.Replace(demoTrayIconBarXML, "TRAY_SVG = '<svg", "TRAY_SVG = '<svg><broken", 1)
	out, isErr := callMCPTool(t, srv, "bar_check", map[string]any{"source": broken, "lang": "en"})
	if isErr {
		t.Fatalf("bar_check should report warnings, not fail: %s", out)
	}
	var res struct {
		Warnings []string `json:"warnings"`
		TrayIcon struct {
			Valid bool   `json:"valid"`
			Error string `json:"error"`
		} `json:"trayIcon"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_check: %v\n%s", err, out)
	}
	if res.TrayIcon.Valid {
		t.Fatal("broken tray SVG should not be reported as valid")
	}
	if len(res.Warnings) == 0 {
		t.Fatal("broken tray icon should add a warning")
	}
}

func TestBarPreviewRendersTrayIcon(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, isErr := callMCPTool(t, srv, "bar_preview", map[string]any{
		"source":  demoTrayIconBarXML,
		"offline": true,
		"width":   float64(300),
	})
	if isErr {
		t.Fatalf("bar_preview failed: %s", out)
	}
	var res struct {
		LightPath    string `json:"lightPath"`
		DarkPath     string `json:"darkPath"`
		TrayIconPath string `json:"trayIconPath"`
		TrayIcon     struct {
			Kind     string `json:"kind"`
			Template bool   `json:"template"`
			Width    int    `json:"width"`
			Height   int    `json:"height"`
			OK       bool   `json:"ok"`
		} `json:"trayIcon"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_preview: %v\n%s", err, out)
	}
	for _, p := range []string{res.LightPath, res.DarkPath} {
		if p == "" {
			t.Fatalf("missing panel preview path in %s", out)
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("preview file %s: %v", p, err)
		}
	}
	if !res.TrayIcon.OK || res.TrayIcon.Kind != "svg" || !res.TrayIcon.Template {
		t.Fatalf("unexpected tray icon report: %+v", res.TrayIcon)
	}
	if res.TrayIconPath == "" {
		t.Fatal("expected trayIconPath in bar_preview payload")
	}
	img := readPNGFile(t, res.TrayIconPath)
	if b := img.Bounds(); b.Dx() != 36 || b.Dy() != 36 {
		t.Fatalf("tray icon should be 36x36 Retina PNG, got %v", b)
	}
}

func TestBarRunReportsTrayIcon(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, isErr := callMCPTool(t, srv, "bar_run", map[string]any{"source": demoTrayIconBarXML})
	if isErr {
		t.Fatalf("bar_run failed: %s", out)
	}
	var res struct {
		TrayIcon struct {
			Kind     string `json:"kind"`
			Template bool   `json:"template"`
			Valid    bool   `json:"valid"`
			Source   string `json:"source"`
		} `json:"trayIcon"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_run: %v\n%s", err, out)
	}
	if !res.TrayIcon.Valid || res.TrayIcon.Kind != "svg" || !res.TrayIcon.Template || res.TrayIcon.Source != "tray" {
		t.Fatalf("unexpected bar_run trayIcon: %+v", res.TrayIcon)
	}
}

func TestBarIconPrepareSVG(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, isErr := callMCPTool(t, srv, "bar_icon_prepare", map[string]any{
		"svg":      demoTrayIconSVG,
		"template": true,
		"size":     float64(48),
	})
	if isErr {
		t.Fatalf("bar_icon_prepare failed: %s", out)
	}
	var res struct {
		OK          bool   `json:"ok"`
		Kind        string `json:"kind"`
		Template    bool   `json:"template"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		DataURL     string `json:"dataUrl"`
		PreviewPath string `json:"previewPath"`
		SVG         string `json:"svg"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_icon_prepare: %v\n%s", err, out)
	}
	if !res.OK || res.Kind != "svg" || !res.Template || res.Width != 48 {
		t.Fatalf("unexpected prepare result: %+v", res)
	}
	if !strings.Contains(res.SVG, "<svg") {
		t.Fatalf("expected normalized svg echo, got %q", res.SVG)
	}
	data := decodePNGDataURL(t, res.DataURL)
	if b := data.Bounds(); b.Dx() != 48 || b.Dy() != 48 {
		t.Fatalf("data URL PNG should be 48x48, got %v", b)
	}
	img := readPNGFile(t, res.PreviewPath)
	if b := img.Bounds(); b.Dx() != 48 || b.Dy() != 48 {
		t.Fatalf("preview PNG should be 48x48, got %v", b)
	}
}

func TestBarIconPrepareLocalFile(t *testing.T) {
	dir := t.TempDir()
	src := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	for y := 10; y < 30; y++ {
		for x := 10; x < 30; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	iconPath := filepath.Join(dir, "icon.png")
	if err := os.WriteFile(iconPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	previewPath := filepath.Join(dir, "out", "prepared.png")
	srv := Server{DataDir: dir}
	out, isErr := callMCPTool(t, srv, "bar_icon_prepare", map[string]any{
		"filePath":   iconPath,
		"template":   true,
		"size":       float64(32),
		"outputPath": previewPath,
	})
	if isErr {
		t.Fatalf("bar_icon_prepare(file) failed: %s", out)
	}
	var res struct {
		Kind        string `json:"kind"`
		Width       int    `json:"width"`
		PreviewPath string `json:"previewPath"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_icon_prepare: %v\n%s", err, out)
	}
	if res.Kind != "file" || res.Width != 32 {
		t.Fatalf("unexpected prepare result: %+v", res)
	}
	if res.PreviewPath != previewPath {
		t.Fatalf("outputPath not honored: %q != %q", res.PreviewPath, previewPath)
	}
	img := readPNGFile(t, previewPath)
	center := color.NRGBAModel.Convert(img.At(16, 16)).(color.NRGBA)
	corner := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if center.A < 200 {
		t.Fatalf("black glyph should be opaque after template keying, got %+v", center)
	}
	if corner.A > 40 {
		t.Fatalf("white background should be transparent after template keying, got %+v", corner)
	}
}

func TestBarIconPrepareLucideName(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, isErr := callMCPTool(t, srv, "bar_icon_prepare", map[string]any{
		"icon":     "lucide:film",
		"template": true,
		"size":     float64(36),
	})
	if isErr {
		t.Fatalf("bar_icon_prepare(icon) failed: %s", out)
	}
	var res struct {
		Kind        string `json:"kind"`
		Width       int    `json:"width"`
		DataURL     string `json:"dataUrl"`
		PreviewPath string `json:"previewPath"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("decode bar_icon_prepare: %v\n%s", err, out)
	}
	if res.Kind != "lucide" || res.Width != 36 {
		t.Fatalf("unexpected prepare result: %+v", res)
	}
	if b := decodePNGDataURL(t, res.DataURL).Bounds(); b.Dx() != 36 || b.Dy() != 36 {
		t.Fatalf("unexpected raster size: %v", b)
	}
	if _, err := os.Stat(res.PreviewPath); err != nil {
		t.Fatalf("preview file: %v", err)
	}

	if _, isErr := callMCPTool(t, srv, "bar_icon_prepare", map[string]any{"icon": "definitely-not-an-icon"}); !isErr {
		t.Fatal("unknown Lucide icon should return an error")
	}
}

func TestBarIconPrepareRequiresInput(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	if _, isErr := callMCPTool(t, srv, "bar_icon_prepare", map[string]any{}); !isErr {
		t.Fatal("bar_icon_prepare without input should return an error")
	}
}

func decodePNGDataURL(t *testing.T, dataURL string) image.Image {
	t.Helper()
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		t.Fatalf("unexpected data URL prefix: %q", dataURL)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
	if err != nil {
		t.Fatalf("decode data URL: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	return img
}

func readPNGFile(t *testing.T, path string) image.Image {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read PNG %s: %v", path, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode PNG %s: %v", path, err)
	}
	return img
}
