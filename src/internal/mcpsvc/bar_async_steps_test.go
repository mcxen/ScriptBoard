package mcpsvc

import (
	"strings"
	"testing"
)

const asyncStepBarXML = `<bar id="async-step" title="Async Step" version="1.0.0" category="developer">
<script><![CDATA[
const h = (type, props, ...children) => ({ type, props: props || {}, children: children.flat().filter(c => c !== null && c !== undefined && c !== false) });
let detail = "loading";
function delay(ms) { return new Promise(resolve => setTimeout(resolve, ms)); }
export default {
  render() {
    return {
      tray: { title: detail },
      panel: h("Column", { preferredWidth: 280, padding: 12, gap: 8 },
        h("Button", { key: "open", onClick: async () => {
          await delay(120);
          detail = "loaded-detail";
          $metrix.invalidate();
        } }, "Open"),
        h("Text", { key: "detail" }, detail)
      )
    };
  }
};
]]></script>
</bar>`

func TestBarRunStepsAwaitAsyncAction(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, failed := callMCPTool(t, srv, "bar_run", map[string]any{
		"source":    asyncStepBarXML,
		"steps":     []any{map[string]any{"key": "open"}},
		"offline":   true,
		"timeoutMs": 5000,
	})
	if failed {
		t.Fatalf("bar_run steps failed: %s", out)
	}
	if !strings.Contains(out, "loaded-detail") {
		t.Fatalf("async action detail not settled before result:\n%s", out)
	}
	if !strings.Contains(out, `"actionInvoked": true`) {
		t.Fatalf("expected actionInvoked true:\n%s", out)
	}
}

const detachedResourceBarXML = `<bar id="async-resource-step" title="Async Resource Step" version="1.0.0" category="developer">
<script><![CDATA[
const h = (type, props, ...children) => ({ type, props: props || {}, children: children.flat().filter(c => c !== null && c !== undefined && c !== false) });
const detail = $metrix.resource("detail", {
  storageKey: "sb_test",
  fetch: () => new Promise(resolve => setTimeout(() => resolve("loaded-detail"), 150))
});
export default {
  render() {
    return {
      tray: { title: detail.data || "loading" },
      panel: h("Column", { preferredWidth: 280 },
        h("Button", { key: "load", onClick: () => { detail.refresh(true); } }, "Load"),
        h("Text", { key: "detail" }, detail.data || "skeleton")
      )
    };
  }
};
]]></script>
</bar>`

// The action returns undefined (detached resource promise); the step loop +
// WaitIdle must still drain the tracked resource load so the result is not a
// frozen skeleton.
func TestBarRunStepsWaitForDetachedResource(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, failed := callMCPTool(t, srv, "bar_run", map[string]any{
		"source":    detachedResourceBarXML,
		"steps":     []any{map[string]any{"key": "load"}},
		"offline":   true,
		"timeoutMs": 5000,
	})
	if failed {
		t.Fatalf("bar_run detached resource failed: %s", out)
	}
	if !strings.Contains(out, "loaded-detail") {
		t.Fatalf("detached resource not settled before result:\n%s", out)
	}
}

func TestBarPreviewStepsAwaitAsyncAction(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}
	out, failed := callMCPTool(t, srv, "bar_preview", map[string]any{
		"source":    asyncStepBarXML,
		"steps":     []any{map[string]any{"key": "open"}},
		"offline":   true,
		"timeoutMs": 5000,
		"outputDir": t.TempDir(),
	})
	if failed {
		t.Fatalf("bar_preview steps failed: %s", out)
	}
	if !strings.Contains(out, "loaded-detail") {
		t.Fatalf("preview async detail not settled:\n%s", out)
	}
}
