package barui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestDetailCapsuleMovesOnlySelection(t *testing.T) {
	selected := ui.NewSignal("posts")
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			RenderDetailCapsule(&bar.ChromeCapsuleSpec{
				Items: []bar.ChromeCapsuleItem{{ID: "posts", Label: "Posts"}, {ID: "saved", Label: "Bookmarks"}},
				Value: selected.Get(), ActionID: "choose",
			}, ThemeFor(false, false), RenderOptions{
				OnActionArg: func(_ string, value any) { selected.Set(value.(string)) },
			}, "tabs")
		})
	}, 320, 60)
	original, ok := tester.Find("Bookmarks")
	if !ok {
		t.Fatal("missing tab")
	}
	if err := tester.Click("Bookmarks"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(34 * time.Millisecond)
	during := tester.Image()
	if rect, ok := tester.Find("Bookmarks"); !ok || rect != original {
		t.Fatalf("label shifted from %v to %v", original, rect)
	}
	tester.Advance(250 * time.Millisecond)
	if selected.Peek() != "saved" || bytes.Equal(during.Pix, tester.Image().Pix) {
		t.Fatal("expected the selection indicator to move")
	}
	tester.SetReduceMotion(true)
	selected.Set("posts")
	tester.Frame()
	reduced := tester.Image()
	tester.Advance(250 * time.Millisecond)
	if !bytes.Equal(reduced.Pix, tester.Image().Pix) {
		t.Fatal("reduced motion replayed the indicator transition")
	}
}

func forumPreviewIconLookup(name string) *ui.SVG {
	if s := DefaultIcon(name); s != nil {
		return s
	}
	key := strings.TrimSpace(strings.TrimPrefix(name, "lucide:"))
	var inner string
	switch key {
	case "plus-circle":
		inner = `<circle cx="12" cy="12" r="10"/><path d="M8 12h8"/><path d="M12 8v8"/>`
	case "thumbs-up":
		inner = `<path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z"/>`
	case "panel-right":
		inner = `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/>`
	case "inbox":
		inner = `<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`
	default:
		return nil
	}
	return ParseSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + inner + `</svg>`)
}

func findChromeAction(actions []bar.ChromeActionSpec, id string) (bar.ChromeActionSpec, bool) {
	for _, a := range actions {
		if a.ID == id {
			return a, true
		}
	}
	return bar.ChromeActionSpec{}, false
}

func findNodeByKey(n *bar.Node, wantKey string) *bar.Node {
	if n == nil {
		return nil
	}
	if k, ok := PropString(n.Props, "key"); ok && k == wantKey {
		return n
	}
	for _, ch := range n.Children {
		if found := findNodeByKey(ch, wantKey); found != nil {
			return found
		}
	}
	return nil
}

func TestUIKitCapsuleAndDetailChromeHelpers(t *testing.T) {
	const src = `<bar protocol-version="0" version="1.0.0" id="chrome-helper-test" title="Chrome Helper" surfaces="panel,detail" detail-layout="centered">
  <script><![CDATA[
    let tab = "all";
    let mode = "cards";
    let likes = 10;
    export default {
      render() {
        return {
          tray: { title: "10", icon: "lucide:layers" },
          panel: h("Column", { preferredWidth: 300, padding: 12 }, h("Text", {}, tab + ":" + mode)),
          detailChrome: $ui.detailChrome({
            topCapsule: $ui.capsule(["all", { id: "dev", label: "开发", icon: "code", badge: "3" }], {
              value: tab,
              onChange: v => { tab = v; $metrix.invalidate(); }
            }),
            topActions: [
              { id: "refresh", label: "刷新", icon: "refresh-cw", onClick: () => { likes += 1; $metrix.invalidate(); } }
            ],
            bottomStatus: "第 1/3 项",
            bottomCapsule: $ui.capsule([
              { id: "cards", label: "色卡", icon: "layers" },
              { id: "table", label: "表格", icon: "sliders" }
            ], { value: mode, onChange: v => { mode = v; $metrix.invalidate(); } }),
            bottomActions: [
              { id: "like", label: "点赞", icon: "heart", badge: String(likes), active: likes > 10, tone: "danger", onClick: () => { likes++; $metrix.invalidate(); } }
            ]
          }),
          detail: h("Column", { fillWidth: true, gap: 8 }, h("Text", {}, "body:" + tab + ":" + mode + ":" + likes))
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := bar.Parse(src)
	if err != nil {
		t.Fatalf("bar.Parse: %v", err)
	}
	inst, err := bar.NewInstance(sp, bar.Options{DataDir: t.TempDir(), Lang: "zh", Theme: "light"})
	if err != nil {
		t.Fatalf("bar.NewInstance: %v", err)
	}
	defer inst.Close()

	snap := inst.Snapshot()
	if snap.DetailChrome == nil || !snap.DetailChrome.HasTop() || !snap.DetailChrome.HasBottom() {
		t.Fatalf("expected populated DetailChrome, got %+v", snap.DetailChrome)
	}
	if len(snap.DetailChrome.TopCapsule.Items) != 2 || snap.DetailChrome.TopCapsule.Items[1].Badge != "3" {
		t.Fatalf("unexpected TopCapsule: %+v", snap.DetailChrome.TopCapsule)
	}
	if snap.DetailChrome.BottomStatus != "第 1/3 项" {
		t.Fatalf("unexpected BottomStatus: %q", snap.DetailChrome.BottomStatus)
	}

	// Switch topCapsule via ActionID + arg
	snap, ok := inst.InvokeActionSyncWithArg(snap.DetailChrome.TopCapsule.ActionID, "dev", 3*time.Second)
	if !ok {
		t.Fatal("topCapsule onChange timed out")
	}
	if snap.DetailChrome.TopCapsule.Value != "dev" {
		t.Fatalf("expected topCapsule value=dev, got %q", snap.DetailChrome.TopCapsule.Value)
	}

	// Switch bottomCapsule via ActionID + arg
	snap, ok = inst.InvokeActionSyncWithArg(snap.DetailChrome.BottomCapsule.ActionID, "table", 3*time.Second)
	if !ok {
		t.Fatal("bottomCapsule onChange timed out")
	}
	if snap.DetailChrome.BottomCapsule.Value != "table" {
		t.Fatalf("expected bottomCapsule value=table, got %q", snap.DetailChrome.BottomCapsule.Value)
	}

	// Click bottom like action
	likeAct, found := findChromeAction(snap.DetailChrome.BottomActions, "like")
	if !found || likeAct.ActionID == "" {
		t.Fatalf("missing like bottomAction: %+v", snap.DetailChrome.BottomActions)
	}
	snap, ok = inst.InvokeActionSync(likeAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("like action timed out")
	}
	likeAct, _ = findChromeAction(snap.DetailChrome.BottomActions, "like")
	if likeAct.Badge != "11" || !likeAct.Active {
		t.Fatalf("expected updated like badge=11 active=true, got %+v", likeAct)
	}
}

func TestForumHubExampleAuditInteractionsAndPreviews(t *testing.T) {
	srcBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "examples", "forum-hub.bar"))
	if err != nil {
		t.Fatalf("read forum-hub.bar: %v", err)
	}
	src := string(srcBytes)

	sp, err := bar.Parse(src)
	if err != nil {
		t.Fatalf("bar.Parse forum-hub.bar: %v", err)
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Lang:    "zh",
		Theme:   "light",
	})
	if err != nil {
		t.Fatalf("bar.NewInstance(light): %v", err)
	}
	defer inst.Close()
	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle(light) timed out")
	}

	darkInst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Lang:    "zh",
		Theme:   "dark",
	})
	if err != nil {
		t.Fatalf("bar.NewInstance(dark): %v", err)
	}
	defer darkInst.Close()
	if !darkInst.WaitIdle(5 * time.Second) {
		t.Fatal("WaitIdle(dark) timed out")
	}

	assertValidAndAudited := func(label string, snap bar.Snapshot, checkPanel bool) {
		t.Helper()
		if val := bar.ValidateDetailTree(sp, snap); !val.OK {
			t.Fatalf("[%s] ValidateDetailTree errors: %+v", label, val.Errors)
		}
		if checkPanel {
			if audit := AuditSnapshot(snap, sp); !audit.OK {
				t.Fatalf("[%s] AuditSnapshot warnings: %v", label, audit.Warnings)
			}
		}
		if audit := AuditDetailSnapshot(snap, sp); !audit.OK {
			t.Fatalf("[%s] AuditDetailSnapshot warnings: %v", label, audit.Warnings)
		}
	}

	renderPanel := func(snap bar.Snapshot, dark bool, scale float32) PreviewResult {
		t.Helper()
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:       dark,
			Vibrancy:   true,
			Material:   sp.Material,
			Scale:      scale,
			IconLookup: forumPreviewIconLookup,
		})
		if err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview panel (dark=%v): err=%v len=%d", dark, err, len(res.PNG))
		}
		return res
	}

	renderDetail := func(snap bar.Snapshot, dark bool, scale float32) PreviewResult {
		t.Helper()
		res, err := RenderPreview(snap, PreviewOptions{
			Dark:       dark,
			Surface:    "detail",
			Spec:       sp,
			Scale:      scale,
			IconLookup: forumPreviewIconLookup,
		})
		if err != nil || len(res.PNG) == 0 {
			t.Fatalf("RenderPreview detail (dark=%v): err=%v len=%d", dark, err, len(res.PNG))
		}
		return res
	}

	previewDir := os.Getenv("FORUM_PREVIEW_DIR")
	dpr := float32(1)
	if previewDir != "" {
		dpr = 2
		if err := os.MkdirAll(previewDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", previewDir, err)
		}
	}
	savePNG := func(name string, pngBytes []byte) {
		t.Helper()
		if previewDir == "" {
			return
		}
		if err := os.WriteFile(filepath.Join(previewDir, name), pngBytes, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	// 1. Initial Light & Dark Panel + Detail (cards mode) verification
	lightSnap := inst.Snapshot()
	darkSnap := darkInst.Snapshot()

	assertValidAndAudited("initial-light", lightSnap, true)
	assertValidAndAudited("initial-dark", darkSnap, true)

	// Verify DetailChrome contract
	chrome := lightSnap.DetailChrome
	if chrome == nil {
		t.Fatal("expected non-nil snap.DetailChrome")
	}
	if !chrome.HasTop() || !chrome.HasBottom() {
		t.Fatalf("expected HasTop() && HasBottom(), got top=%v bottom=%v", chrome.HasTop(), chrome.HasBottom())
	}
	if chrome.TopCapsule == nil || len(chrome.TopCapsule.Items) != 5 {
		t.Fatalf("expected TopCapsule with 5 channels, got %+v", chrome.TopCapsule)
	}
	if chrome.BottomCapsule == nil || len(chrome.BottomCapsule.Items) != 4 {
		t.Fatalf("expected BottomCapsule with 4 view modes, got %+v", chrome.BottomCapsule)
	}
	if chrome.BottomCapsule.Value != "cards" {
		t.Fatalf("expected default view mode 'cards', got %q", chrome.BottomCapsule.Value)
	}
	if !strings.Contains(chrome.BottomStatus, "1 / 6") {
		t.Fatalf("expected initial BottomStatus to contain '1 / 6', got %q", chrome.BottomStatus)
	}

	panelLightRes := renderPanel(lightSnap, false, dpr)
	panelDarkRes := renderPanel(darkSnap, true, dpr)
	detailCardsLightRes := renderDetail(lightSnap, false, dpr)
	detailCardsDarkRes := renderDetail(darkSnap, true, dpr)

	savePNG("forum_hub_panel_light.png", panelLightRes.PNG)
	savePNG("forum_hub_panel_dark.png", panelDarkRes.PNG)
	savePNG("forum_hub_detail_cards_light.png", detailCardsLightRes.PNG)
	savePNG("forum_hub_detail_cards_dark.png", detailCardsDarkRes.PNG)

	if !strings.Contains(strings.Join(detailCardsLightRes.Texts, " "), "社区广场") {
		t.Fatalf("expected detail preview texts to contain '社区广场', got %v", detailCardsLightRes.Texts)
	}

	// 2. Switch bottomCapsule through cards -> icons -> feed -> table and render + audit each in Light & Dark
	modeCases := []struct {
		mode        string
		wantVariant string
		pngName     string
	}{
		{mode: "icons", wantVariant: "icon", pngName: "forum_hub_detail_icons_light.png"},
		{mode: "feed", wantVariant: "feed", pngName: "forum_hub_detail_feed_light.png"},
		{mode: "table", wantVariant: "table", pngName: "forum_hub_detail_table_light.png"},
	}
	cur := lightSnap
	for _, mc := range modeCases {
		next, ok := inst.InvokeActionSyncWithArg(cur.DetailChrome.BottomCapsule.ActionID, mc.mode, 3*time.Second)
		if !ok {
			t.Fatalf("switch viewMode to %q timed out", mc.mode)
		}
		cur = next
		if cur.DetailChrome.BottomCapsule.Value != mc.mode {
			t.Fatalf("BottomCapsule.Value = %q, want %q", cur.DetailChrome.BottomCapsule.Value, mc.mode)
		}
		listNode := findNodeByKey(cur.Detail, "detail:thread-list")
		if listNode == nil {
			t.Fatalf("missing detail:thread-list node in mode %q", mc.mode)
		}
		if gotVar, _ := PropString(listNode.Props, "variant"); gotVar != mc.wantVariant {
			t.Fatalf("mode %q: List variant = %q, want %q", mc.mode, gotVar, mc.wantVariant)
		}
		assertValidAndAudited("detail-"+mc.mode, cur, false)
		lightModeRes := renderDetail(cur, false, dpr)
		_ = renderDetail(cur, true, 1)
		savePNG(mc.pngName, lightModeRes.PNG)
	}

	// Switch back to cards for subsequent tests
	cur, ok := inst.InvokeActionSyncWithArg(cur.DetailChrome.BottomCapsule.ActionID, "cards", 3*time.Second)
	if !ok || cur.DetailChrome.BottomCapsule.Value != "cards" {
		t.Fatalf("failed to return to cards mode: ok=%v val=%q", ok, cur.DetailChrome.BottomCapsule.Value)
	}

	// 3. Test 下一帖 / 上一帖 navigation
	nextAct, found := findChromeAction(cur.DetailChrome.BottomActions, "next")
	if !found || nextAct.ActionID == "" {
		t.Fatal("missing 'next' bottom action")
	}
	cur, ok = inst.InvokeActionSync(nextAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("next action timed out")
	}
	if !strings.Contains(cur.DetailChrome.BottomStatus, "2 / 6") {
		t.Fatalf("after 下一帖 expected '2 / 6', got %q", cur.DetailChrome.BottomStatus)
	}
	if dk, _ := PropString(cur.Detail.Props, "detailKey"); dk != "t-go-runtime" {
		t.Fatalf("after 下一帖 expected detailKey='t-go-runtime', got %q", dk)
	}

	prevAct, found := findChromeAction(cur.DetailChrome.BottomActions, "prev")
	if !found || prevAct.ActionID == "" {
		t.Fatal("missing 'prev' bottom action")
	}
	cur, ok = inst.InvokeActionSync(prevAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("prev action timed out")
	}
	if !strings.Contains(cur.DetailChrome.BottomStatus, "1 / 6") {
		t.Fatalf("after 上一帖 expected '1 / 6', got %q", cur.DetailChrome.BottomStatus)
	}

	// 4. Test 点赞 live counter + active state toggle
	likeBefore, found := findChromeAction(cur.DetailChrome.BottomActions, "like")
	if !found || likeBefore.ActionID == "" {
		t.Fatal("missing 'like' bottom action")
	}
	if likeBefore.Badge != "186" || likeBefore.Active {
		t.Fatalf("unexpected initial like state: %+v", likeBefore)
	}
	cur, ok = inst.InvokeActionSync(likeBefore.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("like action timed out")
	}
	likeAfter, _ := findChromeAction(cur.DetailChrome.BottomActions, "like")
	if likeAfter.Badge != "187" || !likeAfter.Active || likeAfter.Tone != "danger" {
		t.Fatalf("after 点赞 expected badge=187 active=true tone=danger, got %+v", likeAfter)
	}

	// 5. Test 加载更多 (async pagination appends threads and updates hasMore)
	loadMoreAct, found := findChromeAction(cur.DetailChrome.BottomActions, "load-more")
	if !found || loadMoreAct.ActionID == "" {
		t.Fatal("missing 'load-more' bottom action")
	}
	cur, ok = inst.InvokeActionSync(loadMoreAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("load-more action timed out")
	}
	if !strings.Contains(cur.DetailChrome.BottomStatus, "1 / 8") {
		t.Fatalf("after 加载更多 expected '1 / 8', got %q", cur.DetailChrome.BottomStatus)
	}
	loadMoreDone, _ := findChromeAction(cur.DetailChrome.BottomActions, "load-more")
	if !loadMoreDone.Disabled {
		t.Fatalf("expected load-more button to become disabled once all items loaded, got %+v", loadMoreDone)
	}

	// 6. Test 骨架演示 toggle (both left List loading + right Split detailLoading)
	skelAct, found := findChromeAction(cur.DetailChrome.TopActions, "skeleton")
	if !found || skelAct.ActionID == "" {
		t.Fatal("missing 'skeleton' top action")
	}
	cur, ok = inst.InvokeActionSync(skelAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("skeleton toggle timed out")
	}
	if !propBool(cur.Detail.Props, "detailLoading", false) {
		t.Fatal("expected Split detailLoading=true after clicking 骨架演示")
	}
	assertValidAndAudited("detail-skeleton", cur, true)
	detailSkelLightRes := renderDetail(cur, false, dpr)
	_ = renderDetail(cur, true, 1)
	savePNG("forum_hub_detail_skeleton_light.png", detailSkelLightRes.PNG)

	// Toggle skeleton back off
	skelActOff, _ := findChromeAction(cur.DetailChrome.TopActions, "skeleton")
	cur, ok = inst.InvokeActionSync(skelActOff.ActionID, 3*time.Second)
	if !ok || propBool(cur.Detail.Props, "detailLoading", false) {
		t.Fatalf("failed to exit skeleton demo: ok=%v", ok)
	}

	// 7. Test 切换登录态 (authBanner) + 刷新 + channel switch + panel navStack drill-down
	authAct, found := findChromeAction(cur.DetailChrome.TopActions, "auth")
	if !found || authAct.ActionID == "" {
		t.Fatal("missing 'auth' top action")
	}
	cur, ok = inst.InvokeActionSync(authAct.ActionID, 3*time.Second)
	if !ok {
		t.Fatal("auth toggle timed out")
	}
	if !strings.Contains(strings.Join(bar.CollectTexts(cur.Panel), " "), "访客浏览模式") {
		t.Fatal("expected guest authBanner in Panel after toggling 登录态")
	}
	assertValidAndAudited("guest-banner", cur, true)

	// Panel drill-down into thread quick-view subpage
	firstRowAct := findActionByKey(cur.Panel, "panel:post:t-split-arch")
	if firstRowAct == "" {
		t.Fatal("missing panel:post:t-split-arch navRow action")
	}
	cur, ok = inst.InvokeActionSync(firstRowAct, 3*time.Second)
	if !ok {
		t.Fatal("panel post click timed out")
	}
	if !strings.Contains(strings.Join(bar.CollectTexts(cur.Panel), " "), "在宽屏详情中阅读全文") {
		t.Fatalf("expected panel subpage CTA, got %v", bar.CollectTexts(cur.Panel))
	}
	assertValidAndAudited("panel-subpage", cur, true)

	// Top capsule channel filter ("dev")
	cur, ok = inst.InvokeActionSyncWithArg(cur.DetailChrome.TopCapsule.ActionID, "dev", 3*time.Second)
	if !ok {
		t.Fatal("topCapsule channel switch to dev timed out")
	}
	if cur.DetailChrome.TopCapsule.Value != "dev" {
		t.Fatalf("expected channel='dev', got %q", cur.DetailChrome.TopCapsule.Value)
	}
	assertValidAndAudited("channel-dev", cur, false)

	t.Logf("forum-hub verified: panel=%dx%d(measured=%d) detail=%dx%d",
		panelLightRes.Width, panelLightRes.Height, panelLightRes.MeasuredHeight,
		detailCardsLightRes.Width, detailCardsLightRes.Height)
}
