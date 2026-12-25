package bar

import (
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/cred"
)

func TestCredentialsClearAndOpenSettingsAndOpenDetailParams(t *testing.T) {
	dir := t.TempDir()
	mgr, err := cred.NewManager(dir, cred.NewMemoryBackend(), cred.LoginHandlers{})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	src := `<bar protocol-version="0" version="1.0.0" id="test-extras" title="Test" surfaces="panel,detail" detail-layout="split">
  <permissions>
    <network origin="https://example.com" />
  </permissions>
  <credentials>
    <credential id="acct" name="Account" type="cookie" origin="https://example.com" domains=".example.com" provider="webview" login-url="https://example.com/login" />
  </credentials>
  <script><![CDATA[
    let receivedDetail = "";
    let cleared = false;
    let detailLinked = "no";
    export default {
      onDetail(params) {
        if (params && params.postId) receivedDetail = String(params.postId);
      },
      render() {
        const st = $metrix.credentials.status("acct");
        return {
          panel: h("Column", {},
            h("Button", { key: "btn-clear", onClick: () => { cleared = !!$metrix.credentials.clear("acct"); $metrix.invalidate(); } }, "Clear"),
            h("Button", { key: "btn-settings", onClick: () => $metrix.openSettings("credentials") }, "Settings"),
            h("Button", { key: "btn-detail", onClick: () => { detailLinked = $metrix.openDetail({ postId: "99", keepPanel: true }) ? "yes" : "no"; $metrix.invalidate(); } }, "Detail"),
            h("Text", { key: "status" }, (st && st.status ? st.status : "none") + "|" + cleared + "|" + receivedDetail + "|" + detailLinked)
          ),
          detail: $ui.masterDetail({
            key: "sp",
            collapsible: true,
            detailTitle: "Detail " + receivedDetail,
            activeDetail: true,
            onBack: () => {},
            sidebar: h("Text", {}, "Side"),
            detail: h("Text", {}, "Post " + receivedDetail)
          })
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	mgr.RegisterSpecs(sp.ID, sp.Credentials)
	if _, err := mgr.SaveSecret("acct", cred.SecretPayload{
		Type:     cred.TypeCookie,
		Provider: cred.ProviderManual,
		Cookies: []cred.StoredCookie{
			{Name: "uid", Value: "123", Domain: ".example.com", Path: "/"},
		},
	}); err != nil {
		t.Fatalf("SaveSecret: %v", err)
	}

	var openedSection string
	var gotDetailParams any
	inst, err := NewInstance(sp, Options{
		DataDir:     dir,
		Credentials: mgr,
		OnOpenSettings: func(section string) {
			openedSection = section
		},
		OnDetailParams: func(params any) bool {
			gotDetailParams = params
			return true
		},
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	defer inst.Close()

	findAction := func(root *Node, key string) string {
		var out string
		var walk func(*Node)
		walk = func(n *Node) {
			if n == nil || out != "" {
				return
			}
			if n.Props != nil && asString(n.Props["key"]) == key && n.OnClickID != "" {
				out = n.OnClickID
				return
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(root)
		return out
	}

	snap := inst.Snapshot()
	if snap.Error != "" {
		t.Fatalf("initial snap error: %s", snap.Error)
	}

	findNodeText := func(root *Node, key string) string {
		var out string
		var walk func(*Node)
		walk = func(n *Node) {
			if n == nil || out != "" {
				return
			}
			if n.Props != nil && asString(n.Props["key"]) == key {
				out = n.Text
				return
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(root)
		return out
	}

	// 1. Trigger openSettings("credentials")
	settingsID := findAction(snap.Panel, "btn-settings")
	if settingsID == "" {
		t.Fatalf("missing btn-settings action")
	}
	snap, ok := inst.InvokeActionSync(settingsID, 2*time.Second)
	if !ok {
		t.Fatalf("InvokeActionSync(btn-settings) timed out")
	}
	if openedSection != "credentials" {
		t.Fatalf("openedSection = %q, want credentials", openedSection)
	}

	// 2. Trigger openDetail({ postId: "99", keepPanel: true })
	detailID := findAction(snap.Panel, "btn-detail")
	snap, ok = inst.InvokeActionSync(detailID, 2*time.Second)
	if !ok {
		t.Fatalf("InvokeActionSync(btn-detail) timed out")
	}
	pm, _ := gotDetailParams.(map[string]any)
	if asString(pm["postId"]) != "99" || pm["keepPanel"] != true {
		t.Fatalf("gotDetailParams = %#v, want postId=99 keepPanel=true", gotDetailParams)
	}
	statusText := findNodeText(snap.Panel, "status")
	if !strings.Contains(statusText, "|yes") {
		t.Fatalf("expected $metrix.openDetail to return host link state true, status = %q", statusText)
	}

	// 3. Trigger credentials.clear("acct")
	clearID := findAction(snap.Panel, "btn-clear")
	snap, ok = inst.InvokeActionSync(clearID, 2*time.Second)
	if !ok || snap.Error != "" || !strings.Contains(findNodeText(snap.Panel, "status"), "|true|") {
		t.Fatalf("clear failed: ok=%v error=%q status=%q", ok, snap.Error, findNodeText(snap.Panel, "status"))
	}
	if inst.cookies.Count() != 0 {
		t.Fatal("expected credential cookies to be cleared")
	}
	if _, hasSec := mgr.GetSecret("acct"); hasSec {
		t.Fatalf("expected secret for acct to be cleared")
	}
	if rec, exists := mgr.Get("acct"); exists && rec.HasSecret {
		t.Fatalf("expected HasSecret=false after ClearSecret, got %+v", rec)
	}

	// A directory in place of the cookie file forces the atomic rename to fail.
	if _, err := inst.cookies.SetHeader("https://example.com", "uid=123"); err != nil {
		t.Fatal(err)
	}
	inst.cookies.path = t.TempDir()
	snap, ok = inst.InvokeActionSync(findAction(snap.Panel, "btn-clear"), 2*time.Second)
	if !ok || snap.Error == "" {
		t.Fatalf("expected cookie persistence error, got ok=%v error=%q", ok, snap.Error)
	}
}

func TestValidateDetailTreeNewNodes(t *testing.T) {
	src := `<bar protocol-version="0" version="1.0.0" id="test-new-nodes" title="Nodes" surfaces="panel,detail" detail-layout="split">
  <script><![CDATA[
    export default {
      render() {
        const av = $ui.avatar({ name: "酷友", size: 28, status: "online" });
        const menu = $ui.menu([
          { id: "hdr", type: "header", title: "酷友", subtitle: "WebView 登录" },
          { id: "login", icon: "log-in", label: "重新登录" },
          { type: "separator" },
          { id: "logout", icon: "log-out", label: "退出登录", tone: "danger" }
        ], { onSelect: () => {} });
        const pop = $ui.popover({ key: "acct-pop", placement: "bottom-end", trigger: av, content: menu });
        const pager = $ui.pagination({ mode: "loadMore", page: 1, hasMore: true, loadedCount: 20, onLoadMore: () => {}, onModeChange: () => {} });
        const side = h("Column", { fillWidth: true, fillHeight: true, gap: 8 },
          pop,
          h("Scroll", { key: "s1", fillWidth: true, fillHeight: true, bounce: true, reachEndThreshold: 120, onReachEnd: () => {} },
            $ui.skeleton({ variant: "feedRow", count: 4 })
          ),
          pager
        );
        const det = h("Scroll", { key: "s2", fillWidth: true, fillHeight: true, bounce: true, stickyThreshold: 88, onStickyChange: () => {} },
          h("Column", { fillWidth: true, gap: 10 },
            $ui.skeleton({ variant: "article" }),
            $ui.skeleton({ variant: "reply", count: 3 })
          )
        );
        return {
          panel: side,
          detail: $ui.masterDetail({
            key: "sp",
            collapsible: true,
            sidebarCollapsed: false,
            detailTitle: "测试帖子标题",
            activeDetail: true,
            onBack: () => {},
            sidebar: side,
            detail: det
          })
        };
      }
    };
  ]]></script>
</bar>`

	sp, snap, warns, err := CheckRender(src, "zh")
	if err != nil {
		t.Fatalf("CheckRender: %v", err)
	}
	if len(warns) > 0 {
		t.Fatalf("unexpected CheckRender warnings: %v", warns)
	}
	res := ValidateDetailTree(sp, snap)
	if !res.OK || len(res.Errors) > 0 || len(res.Warnings) > 0 {
		t.Fatalf("ValidateDetailTree failed: errors=%+v warnings=%+v", res.Errors, res.Warnings)
	}

	// Verify invalid variants/modes are rejected.
	bad := &Node{
		Type: "Column",
		Children: []*Node{
			{Type: "Skeleton", Props: map[string]any{"variant": "bogus"}},
			{Type: "Pagination", Props: map[string]any{"mode": "bogus"}},
			{Type: "Avatar", Props: map[string]any{"shape": "triangle", "status": "purple"}},
			{Type: "Popover", Children: []*Node{{Type: "Text", Text: "only one"}}},
			{Type: "Popover", Children: []*Node{{Type: "Avatar"}, {Type: "Menu"}, {Type: "Menu"}}},
		},
	}
	badRes := ValidateNodeTree(bad, "detail")
	if badRes.OK || len(badRes.Errors) < 6 {
		t.Fatalf("expected >=6 validation errors for invalid nodes, got %+v", badRes.Errors)
	}
}
