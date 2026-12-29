package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

func TestDesktopWidgetRejectsIncompatiblePlacements(t *testing.T) {
	caps.SetOS(caps.Linux)
	t.Cleanup(func() { caps.SetOS("") })
	server := Server{DataDir: t.TempDir()}
	const source = `<bar id="menu-tool" title="Tool" menu-only="true"><script><![CDATA[
	export default { render() { return {tray:{title:"Tool"}} } };
	]]></script></bar>`
	if out, failed := callMCPTool(t, server, "bar_save", map[string]any{"source": source}); failed {
		t.Fatal(out)
	}
	for _, tool := range []string{"bar_check", "bar_get", "bar_list"} {
		out, failed := callMCPTool(t, server, tool, map[string]any{"id": "menu-tool", "source": source})
		if failed || !strings.Contains(out, `"menuOnly": true`) || !strings.Contains(out, `"desktopWidget": false`) {
			t.Fatalf("%s missing menu-only capabilities: %s", tool, out)
		}
	}
	for _, args := range []map[string]any{{"desktopWidget": true}, {"home": true}, {"leftSidebar": true}} {
		args["source"] = source
		if _, failed := callMCPTool(t, server, "bar_save", args); !failed {
			t.Fatalf("invalid placement accepted: %v", args)
		}
	}
	if out, failed := callMCPTool(t, server, "desktop_widget_list", nil); failed || strings.Contains(out, "menu-tool") {
		t.Fatalf("desktop candidates: %s", out)
	}
	if out, failed := callMCPTool(t, server, "tray_list", nil); failed || !strings.Contains(out, "menu-tool") {
		t.Fatalf("tray candidates: %s", out)
	}
	for _, enabled := range []bool{true, false} {
		_, failed := callMCPTool(t, server, "desktop_widget_set", map[string]any{"id": "menu-tool", "enabled": enabled})
		if failed != enabled {
			t.Fatalf("desktop_widget_set enabled=%v, failed=%v", enabled, failed)
		}
	}
	caps.SetOS(caps.Android)
	if out, failed := callMCPTool(t, server, "tray_list", nil); failed || strings.Contains(out, "menu-tool") {
		t.Fatalf("mobile tray candidates: %s", out)
	}
}

func TestDesktopWidgetMCPToolsAndAgyResetsShowcase(t *testing.T) {
	dir := t.TempDir()
	readOnly := false
	changes := 0
	live := map[string]map[string]any{}

	srv := Server{
		DataDir:  dir,
		ReadOnly: func() bool { return readOnly },
		OnChange: func() { changes++ },
		DesktopWidgetStatus: func() map[string]map[string]any {
			return live
		},
	}

	// 1. Flagship agy-resets-desktop template is discoverable via bar_templates and bar_template_get.
	tplOut, tplErr := callMCPTool(t, srv, "bar_template_get", map[string]any{"id": "agy-resets-desktop"})
	if tplErr || !strings.Contains(tplOut, `"agy-resets-desktop"`) || !strings.Contains(tplOut, `agyresets.com`) {
		t.Fatalf("bar_template_get(agy-resets-desktop) failed (err=%v): %s", tplErr, tplOut)
	}

	tpl, ok := bar.TemplateByID("agy-resets-desktop")
	if !ok {
		t.Fatal("bar.TemplateByID(agy-resets-desktop) missing")
	}

	// 2. Save & pin in one call via bar_save(desktopWidget: {...}).
	saveOut, saveErr := callMCPTool(t, srv, "bar_save", map[string]any{
		"source":  tpl.Source,
		"enabled": false,
		"desktopWidget": map[string]any{
			"enabled":       true,
			"width":         344,
			"height":        396,
			"material":      "glass",
			"alwaysOnTop":   true,
			"allWorkspaces": true,
		},
	})
	if saveErr || !strings.Contains(saveOut, "agy-resets-desktop") {
		t.Fatalf("bar_save with desktopWidget failed (err=%v): %s", saveErr, saveOut)
	}
	if changes != 1 {
		t.Fatalf("OnChange count = %d, want 1", changes)
	}

	// 3. desktop_widget_list reports pinned config and live window bounds.
	live["agy-resets-desktop"] = map[string]any{
		"open": true, "x": 960, "y": 48, "width": 344, "height": 396,
	}
	listOut, listErr := callMCPTool(t, srv, "desktop_widget_list", map[string]any{"onlyPinned": true})
	if listErr {
		t.Fatalf("desktop_widget_list failed: %s", listOut)
	}
	var listRes struct {
		Supported   bool     `json:"supported"`
		Materials   []string `json:"materials"`
		PinnedCount int      `json:"pinnedCount"`
		Items       []struct {
			ID     string              `json:"id"`
			Kind   string              `json:"kind"`
			Pinned bool                `json:"pinned"`
			Config store.DesktopWidget `json:"config"`
			Live   map[string]any      `json:"live"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(listOut), &listRes); err != nil {
		t.Fatalf("unmarshal desktop_widget_list: %v\n%s", err, listOut)
	}
	if !listRes.Supported || listRes.PinnedCount != 1 || len(listRes.Items) != 1 {
		t.Fatalf("unexpected desktop_widget_list: %+v", listRes)
	}
	it := listRes.Items[0]
	if it.ID != "agy-resets-desktop" || it.Kind != "bar" || !it.Pinned || it.Config.Material != "glass" || it.Config.Width != 344 || it.Config.Height != 396 {
		t.Fatalf("unexpected pinned item: %+v", it)
	}
	if open, _ := it.Live["open"].(bool); !open {
		t.Fatalf("expected live open=true, got %+v", it.Live)
	}

	// 4. desktop_widget_set updates geometry, coordinates, material, panel, clickThrough, opacity, lock, and display.
	setOut, setErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{
		"id":           "agy-resets-desktop",
		"width":        420,
		"height":       440,
		"x":            120,
		"y":            80,
		"material":     "vibrancy",
		"opacity":      0.9,
		"panel":        true,
		"clickThrough": true,
		"locked":       true,
		"display":      "external",
	})
	if setErr {
		t.Fatalf("desktop_widget_set failed: %s", setOut)
	}
	if changes != 2 {
		t.Fatalf("OnChange count = %d, want 2", changes)
	}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	got := st.Settings().Config(store.Script{ID: "agy-resets-desktop"}).Desktop.Widget()
	if !got.Enabled || got.Width != 420 || got.Height != 440 || !got.HasXY || got.X != 120 || got.Y != 80 ||
		got.Material != "vibrancy" || got.Opacity != 0.9 || !got.Panel || !got.ClickThrough || !got.Locked || got.Display != "external" {
		t.Fatalf("persisted DesktopWidget mismatch: %+v", got)
	}

	// 5. resetPosition clears HasXY/X/Y cleanly while keeping other settings.
	if out, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{
		"id":            "agy-resets-desktop",
		"resetPosition": true,
		"display":       "primary",
	}); isErr {
		t.Fatalf("resetPosition failed: %s", out)
	}
	st, _ = store.Open(dir)
	got = st.Settings().Config(store.Script{ID: "agy-resets-desktop"}).Desktop.Widget()
	if got.HasXY || got.X != 0 || got.Y != 0 || got.Display != "" {
		t.Fatalf("resetPosition did not clear coords/display: %+v", got)
	}

	// 6. app_info reports desktopWidgetSupport & counts.desktopPinned.
	infoOut, infoErr := callMCPTool(t, srv, "app_info", nil)
	if infoErr || !strings.Contains(infoOut, `"desktopWidgetSupport": true`) || !strings.Contains(infoOut, `"desktopPinned": 1`) {
		t.Fatalf("unexpected app_info (err=%v): %s", infoErr, infoOut)
	}

	// 7. Validation errors for bad material, display, or unknown ID.
	if _, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{"id": "agy-resets-desktop", "material": "neon"}); !isErr {
		t.Fatal("expected error for invalid material")
	}
	if _, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{"id": "agy-resets-desktop", "display": "moon"}); !isErr {
		t.Fatal("expected error for invalid display")
	}
	if _, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{"id": "does-not-exist", "enabled": true}); !isErr {
		t.Fatal("expected error for unknown widget id")
	}

	// 8. ReadOnly mode blocks desktop_widget_set while keeping desktop_widget_list working.
	readOnly = true
	if out, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{"id": "agy-resets-desktop", "enabled": false}); !isErr || !strings.Contains(out, "只读") {
		t.Fatalf("expected read-only rejection, got err=%v out=%s", isErr, out)
	}
	if out, isErr := callMCPTool(t, srv, "desktop_widget_list", nil); isErr || !strings.Contains(out, "agy-resets-desktop") {
		t.Fatalf("desktop_widget_list should work in read-only mode: err=%v out=%s", isErr, out)
	}

	// 9. Unpinning sets enabled=false and drops desktopPinned to 0.
	readOnly = false
	if out, isErr := callMCPTool(t, srv, "desktop_widget_set", map[string]any{"id": "agy-resets-desktop", "enabled": false}); isErr {
		t.Fatalf("unpin failed: %s", out)
	}
	infoOut, _ = callMCPTool(t, srv, "app_info", nil)
	if !strings.Contains(infoOut, `"desktopPinned": 0`) {
		t.Fatalf("expected desktopPinned: 0 after unpin, got: %s", infoOut)
	}

	// 10. Guides document desktop widget tools and showcase template.
	if g, isErr := callMCPTool(t, srv, "bar_guide", nil); isErr || !strings.Contains(g, "desktop_widget_set") || !strings.Contains(g, "agy-resets-desktop") {
		t.Fatalf("bar_guide missing desktop widget docs: err=%v", isErr)
	}
	if g, isErr := callMCPTool(t, srv, "plugin_guide", nil); isErr || !strings.Contains(g, "desktop_widget_set") {
		t.Fatalf("plugin_guide missing desktop widget docs: err=%v", isErr)
	}
}
