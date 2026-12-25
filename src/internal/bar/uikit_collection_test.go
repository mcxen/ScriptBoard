package bar

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/cred"
)

func findNodesByType(root *Node, nodeType string) []*Node {
	var out []*Node
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		if n.Type == nodeType {
			out = append(out, n)
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(root)
	return out
}

func assertValidTree(t *testing.T, n *Node, surface string) {
	t.Helper()
	res := ValidateNodeTree(n, surface)
	if !res.OK {
		t.Fatalf("ValidateNodeTree(%s) failed: %+v", surface, res.Errors)
	}
}

func TestUIKitCollectionSkeletonVariants(t *testing.T) {
	script := `export default {
  render() {
    const variants = [
      "lines", "card", "list", "grid", "hero", "weather",
      "article", "reply", "comment", "feedRow", "post", "feedCard",
      "thread", "detail", "split", "table", "colorCard", "cardRail", "gallery"
    ];
    const nodes = variants.map(v => $ui.skeleton(v));
    nodes.push($ui.skeleton("feedRow", 4));
    nodes.push($ui.skeleton("comment", { count: 3, gap: "md" }));
    nodes.push($ui.skeleton("thread", 2));
    return { panel: h("Column", { fillWidth: true, gap: 6 }, nodes) };
  }
}`
	_, snap, _, err := CheckRender(fmt.Sprintf(`<bar id="sk-test"><script><![CDATA[%s]]></script></bar>`, script), "zh")
	if err != nil {
		t.Fatalf("CheckRender failed: %v", err)
	}
	assertValidTree(t, snap.Panel, "detail")

	skels := findNodesByType(snap.Panel, "Skeleton")
	wantVariants := []string{
		"lines", "card", "list", "grid", "hero", "hero",
		"article", "reply", "comment", "feedRow", "post", "feedCard",
		"thread", "detail", "split", "table", "colorCard", "cardRail", "gallery",
		"feedRow", "comment", "thread",
	}
	if len(skels) != len(wantVariants) {
		t.Fatalf("expected %d Skeleton nodes, got %d", len(wantVariants), len(skels))
	}
	for i, want := range wantVariants {
		got := asString(skels[i].Props["variant"])
		if got != want {
			t.Fatalf("skeleton[%d]: variant = %q, want %q", i, got, want)
		}
	}
	if cnt, ok := toFloat64(skels[19].Props["count"]); !ok || cnt != 4 {
		t.Fatalf("expected feedRow count=4, got %+v", skels[19].Props)
	}
	if cnt, ok := toFloat64(skels[20].Props["count"]); !ok || cnt != 3 || asString(skels[20].Props["gap"]) != "md" {
		t.Fatalf("expected comment count=3 gap=md, got %+v", skels[20].Props)
	}
	if cnt, ok := toFloat64(skels[21].Props["count"]); !ok || cnt != 2 {
		t.Fatalf("expected thread count=2, got %+v", skels[21].Props)
	}
}

func TestUIKitCollectionAsyncView(t *testing.T) {
	src := `<bar protocol-version="0" version="1.0.0" id="async-view-test" title="AsyncView">
  <script><![CDATA[
    let mode = "loading";
    let lazyCalls = 0;
    let retries = 0;
    let logins = 0;
    const mockSource = {
      loading: false,
      refreshing: false,
      stale: false,
      data: null,
      error: { kind: "auth", message: "Session expired", status: 401 },
      refresh: (o) => { retries += (o && o.force) ? 10 : 1; $metrix.invalidate(); },
      login: () => { logins++; $metrix.invalidate(); }
    };
    export default {
      render() {
        let view = null;
        if (mode === "loading") {
          view = $ui.asyncView({ loading: true, skeleton: "post", skeletonCount: 2 }, () => {
            lazyCalls++;
            return h("Text", {}, "should-not-eval");
          });
        } else if (mode === "refreshing") {
          view = $ui.asyncView({ refreshing: true, refreshingText: "同步中…" }, () => {
            lazyCalls++;
            return h("Text", {}, "live-content");
          });
        } else if (mode === "error") {
          view = $ui.asyncView({
            error: "Network down",
            onRetry: () => { retries++; $metrix.invalidate(); }
          }, () => {
            lazyCalls++;
            return h("Text", {}, "never");
          });
        } else if (mode === "stale") {
          view = $ui.asyncView({
            stale: true,
            error: "Upstream 502",
            onRetry: () => { retries++; $metrix.invalidate(); }
          }, () => h("Text", {}, "cached-items"));
        } else if (mode === "empty") {
          view = $ui.asyncView({
            empty: true,
            emptyState: { icon: "inbox", title: "空空如也", description: "稍后再来" }
          }, () => {
            lazyCalls++;
            return h("Text", {}, "never");
          });
        } else if (mode === "source-auth") {
          view = $ui.asyncView({ source: mockSource }, () => h("Text", {}, "secret"));
        } else if (mode === "ready") {
          view = $ui.asyncView({}, () => h("Text", {}, "ready-body"));
        }
        return {
          panel: h("Column", { fillWidth: true, gap: 8 },
            h("Row", { gap: 4 },
              h("Button", { key: "m-loading", onClick: () => { mode = "loading"; $metrix.invalidate(); } }, "loading"),
              h("Button", { key: "m-refreshing", onClick: () => { mode = "refreshing"; $metrix.invalidate(); } }, "refreshing"),
              h("Button", { key: "m-error", onClick: () => { mode = "error"; $metrix.invalidate(); } }, "error"),
              h("Button", { key: "m-stale", onClick: () => { mode = "stale"; $metrix.invalidate(); } }, "stale"),
              h("Button", { key: "m-empty", onClick: () => { mode = "empty"; $metrix.invalidate(); } }, "empty"),
              h("Button", { key: "m-source-auth", onClick: () => { mode = "source-auth"; $metrix.invalidate(); } }, "source-auth"),
              h("Button", { key: "m-ready", onClick: () => { mode = "ready"; $metrix.invalidate(); } }, "ready")
            ),
            h("Text", {}, "counters=" + lazyCalls + ":" + retries + ":" + logins),
            view
          )
        };
      }
    };
  ]]></script>
</bar>`

	sp, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	clickKey := func(key string) Snapshot {
		t.Helper()
		for _, a := range CollectActions(inst.Snapshot()) {
			if a.Key == key {
				snap, ok := inst.InvokeActionSync(a.ID, 2*time.Second)
				if !ok {
					t.Fatalf("InvokeActionSync(%s) failed", key)
				}
				return snap
			}
		}
		t.Fatalf("action key %q not found", key)
		return Snapshot{}
	}

	clickText := func(text string) Snapshot {
		t.Helper()
		for _, a := range CollectActions(inst.Snapshot()) {
			if a.Text == text {
				snap, ok := inst.InvokeActionSync(a.ID, 2*time.Second)
				if !ok {
					t.Fatalf("InvokeActionSync(%s) failed", text)
				}
				return snap
			}
		}
		t.Fatalf("action text %q not found in %+v", text, CollectActions(inst.Snapshot()))
		return Snapshot{}
	}

	// 1. Initial loading state: Skeleton variant="post" count=2, lazyCalls == 0.
	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")
	skels := findNodesByType(snap.Panel, "Skeleton")
	if len(skels) != 1 || asString(skels[0].Props["variant"]) != "post" {
		t.Fatalf("expected Skeleton variant=post in loading state, got %+v", skels)
	}
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counters=0:0:0") {
		t.Fatalf("lazy content should not be evaluated while loading: %v", CollectTexts(snap.Panel))
	}

	// 2. Refreshing state: top pill + evaluated content.
	snap = clickKey("m-refreshing")
	assertValidTree(t, snap.Panel, "detail")
	joined := strings.Join(CollectTexts(snap.Panel), "|")
	if !strings.Contains(joined, "同步中…") || !strings.Contains(joined, "live-content") {
		t.Fatalf("expected refreshing pill and content, got: %s", joined)
	}

	// 3. Full error state: EmptyState with Retry CTA that triggers onRetry.
	snap = clickKey("m-error")
	assertValidTree(t, snap.Panel, "detail")
	empties := findNodesByType(snap.Panel, "EmptyState")
	if len(empties) != 1 || asString(empties[0].Props["description"]) != "Network down" {
		t.Fatalf("expected error EmptyState, got %+v", empties)
	}
	if empties[0].OnClickID == "" {
		t.Fatal("expected error EmptyState to have retry onAction")
	}
	snap, ok := inst.InvokeActionSync(empties[0].OnClickID, 2*time.Second)
	if !ok || !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counters=1:1:0") {
		t.Fatalf("expected retry callback to increment retries, got: %v", CollectTexts(snap.Panel))
	}

	// 4. Stale data + error: inline banner + cached content + Retry button.
	snap = clickKey("m-stale")
	assertValidTree(t, snap.Panel, "detail")
	joined = strings.Join(CollectTexts(snap.Panel), "|")
	if !strings.Contains(joined, "Upstream 502") || !strings.Contains(joined, "cached-items") {
		t.Fatalf("expected stale error banner + cached-items, got: %s", joined)
	}
	snap = clickText("重试")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counters=1:2:0") {
		t.Fatalf("expected stale Retry button to increment retries, got: %v", CollectTexts(snap.Panel))
	}

	// 5. Empty state: custom EmptyState, lazy content not called again.
	snap = clickKey("m-empty")
	assertValidTree(t, snap.Panel, "detail")
	empties = findNodesByType(snap.Panel, "EmptyState")
	if len(empties) != 1 || asString(empties[0].Props["title"]) != "空空如也" {
		t.Fatalf("expected custom EmptyState, got %+v", empties)
	}
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counters=1:2:0") {
		t.Fatalf("lazy content should not run in empty state: %v", CollectTexts(snap.Panel))
	}

	// 6. Source auto-derivation (auth error -> lock EmptyState + Sign-in CTA).
	snap = clickKey("m-source-auth")
	assertValidTree(t, snap.Panel, "detail")
	empties = findNodesByType(snap.Panel, "EmptyState")
	if len(empties) != 1 || asString(empties[0].Props["icon"]) != "lock" || asString(empties[0].Props["actionLabel"]) != "立即登录" {
		t.Fatalf("expected auth EmptyState from source, got %+v", empties)
	}
	snap, ok = inst.InvokeActionSync(empties[0].OnClickID, 2*time.Second)
	if !ok || !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counters=1:2:1") {
		t.Fatalf("expected source.login to fire, got: %v", CollectTexts(snap.Panel))
	}

	// 7. Ready state.
	snap = clickKey("m-ready")
	assertValidTree(t, snap.Panel, "detail")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "ready-body") {
		t.Fatalf("expected ready-body, got: %v", CollectTexts(snap.Panel))
	}
}

func TestUIKitCollectionPostCard(t *testing.T) {
	script := `let clicked = 0;
export default {
  render() {
    const post = {
      id: "p1",
      author: "Alice",
      avatar: "https://example.com/a.png",
      role: "版主",
      timestamp: "10m",
      title: "Weekend Build Log",
      excerpt: "Shipped a new layout engine with pastel cards.",
      tags: ["design", "go", "ui", "vdom", "overflow-tag"],
      media: [
        "https://example.com/1.jpg",
        { src: "https://example.com/2.jpg", thumb: "https://example.com/2t.jpg" },
        "https://example.com/3.jpg",
        "https://example.com/4.jpg"
      ],
      stats: [
        { icon: "message-square", value: 42 },
        { icon: "heart", value: 128, tone: "danger" }
      ],
      badge: "精华",
      badgeTone: "success",
      pinned: true,
      unread: true,
      preset: "pink",
      onClick: () => { clicked++; $metrix.invalidate(); }
    };
    return {
      panel: h("Column", { fillWidth: true, gap: 8 },
        h("Text", {}, "clicked=" + clicked),
        $ui.postCard(post, { key: "card-std" }),
        $ui.postCard(post, { key: "card-compact", compact: true, selected: true })
      )
    };
  }
}`
	sp, err := Parse(fmt.Sprintf(`<bar id="post-card-test"><script><![CDATA[%s]]></script></bar>`, script))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")

	texts := strings.Join(CollectTexts(snap.Panel), "|")
	for _, want := range []string{"Alice", "版主", "置顶", "精华", "Weekend Build Log", "Shipped a new layout engine", "design", "vdom", "42", "128"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("expected %q in postCard output, got: %s", want, texts)
		}
	}
	if strings.Contains(texts, "overflow-tag") {
		t.Fatalf("expected tags capped at 4, but found overflow-tag in: %s", texts)
	}

	// Verify pastel preset on standard card and accentSurface on selected compact card.
	var stdCard, compactCard *Node
	for _, ch := range snap.Panel.Children {
		if asString(ch.Props["key"]) == "card-std" {
			stdCard = ch
		} else if asString(ch.Props["key"]) == "card-compact" {
			compactCard = ch
		}
	}
	if stdCard == nil || asString(stdCard.Props["background"]) != "pastelPink" {
		t.Fatalf("expected standard card background=pastelPink, got %+v", stdCard)
	}
	if compactCard == nil || asString(compactCard.Props["background"]) != "accentSurface" {
		t.Fatalf("expected selected compact card background=accentSurface, got %+v", compactCard)
	}

	gals := findNodesByType(snap.Panel, "Gallery")
	if len(gals) != 2 {
		t.Fatalf("expected 2 Gallery nodes, got %d", len(gals))
	}
	if maxStd, _ := toFloat64(gals[0].Props["maxItems"]); maxStd != 6 || asString(gals[0].Props["layout"]) != "grid" {
		t.Fatalf("expected standard gallery layout=grid maxItems=6, got %+v", gals[0].Props)
	}
	if maxCmp, _ := toFloat64(gals[1].Props["maxItems"]); maxCmp != 3 || asString(gals[1].Props["layout"]) != "strip" {
		t.Fatalf("expected compact gallery layout=strip maxItems=3, got %+v", gals[1].Props)
	}

	// Verify onClick works on postCard.
	snap, ok := inst.InvokeActionSync(stdCard.OnClickID, 2*time.Second)
	if !ok || !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "clicked=1") {
		t.Fatalf("expected postCard onClick to increment clicked, got: %v", CollectTexts(snap.Panel))
	}
}

func TestUIKitCollectionCommentList(t *testing.T) {
	script := `let state = "loading";
let expanded = 0;
let loadedMore = 0;
let lastReply = "";
const sampleComments = [
  {
    id: "c1",
    floor: 1,
    author: "Bob",
    avatar: "https://example.com/b.png",
    isOP: true,
    role: "作者",
    timestamp: "5m",
    quote: { author: "Alice", text: "Original quoted point" },
    body: "Great write-up! Thanks for sharing.",
    media: ["https://example.com/pic.png"],
    likes: 19,
    replies: [
      { id: "r1", author: "Carol", text: "Totally agree!", timestamp: "3m" },
      { id: "r2", author: "Bob", text: "Appreciate it!", timestamp: "1m", isOP: true }
    ],
    moreRepliesCount: 4,
    onExpandReplies: () => { expanded++; $metrix.invalidate(); }
  }
];
export default {
  render() {
    let listNode = null;
    if (state === "loading") {
      listNode = $ui.commentList([], { title: "全部回复", loading: true, skeletonCount: 3 });
    } else if (state === "empty") {
      listNode = $ui.commentList([], { title: "全部回复", emptyTitle: "暂无讨论", emptyDescription: "抢个沙发吧" });
    } else if (state === "loaded") {
      listNode = $ui.commentList(sampleComments, {
        title: "全部回复",
        totalCount: 12,
        hasMore: true,
        onLoadMore: () => { loadedMore++; $metrix.invalidate(); },
        onReplyClick: (c) => { lastReply = c.id; $metrix.invalidate(); }
      });
    } else if (state === "loadingMore") {
      listNode = $ui.commentList(sampleComments, {
        title: "全部回复",
        totalCount: 12,
        loadingMore: true
      });
    }
    return {
      panel: h("Column", { fillWidth: true, gap: 8 },
        h("Row", { gap: 4 },
          h("Button", { key: "s-empty", onClick: () => { state = "empty"; $metrix.invalidate(); } }, "empty"),
          h("Button", { key: "s-loaded", onClick: () => { state = "loaded"; $metrix.invalidate(); } }, "loaded"),
          h("Button", { key: "s-more", onClick: () => { state = "loadingMore"; $metrix.invalidate(); } }, "loadingMore")
        ),
        h("Text", {}, "events=" + expanded + ":" + loadedMore + ":" + lastReply),
        listNode
      )
    };
  }
}`
	sp, err := Parse(fmt.Sprintf(`<bar id="comment-list-test"><script><![CDATA[%s]]></script></bar>`, script))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	clickAction := func(match func(ActionInfo) bool) Snapshot {
		t.Helper()
		for _, a := range CollectActions(inst.Snapshot()) {
			if match(a) {
				snap, ok := inst.InvokeActionSync(a.ID, 2*time.Second)
				if !ok {
					t.Fatalf("InvokeActionSync failed for %+v", a)
				}
				return snap
			}
		}
		t.Fatalf("matching action not found in %+v", CollectActions(inst.Snapshot()))
		return Snapshot{}
	}

	// 1. Loading state: Skeleton variant="comment" count=3.
	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")
	skels := findNodesByType(snap.Panel, "Skeleton")
	if len(skels) != 1 || asString(skels[0].Props["variant"]) != "comment" {
		t.Fatalf("expected comment skeleton while loading, got %+v", skels)
	}

	// 2. Empty state.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "s-empty" })
	assertValidTree(t, snap.Panel, "detail")
	empties := findNodesByType(snap.Panel, "EmptyState")
	if len(empties) != 1 || asString(empties[0].Props["title"]) != "暂无讨论" {
		t.Fatalf("expected custom empty comment state, got %+v", empties)
	}

	// 3. Populated comments with quote, media, nested replies, expand button, reply button, and load more.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "s-loaded" })
	assertValidTree(t, snap.Panel, "detail")
	joined := strings.Join(CollectTexts(snap.Panel), "|")
	for _, want := range []string{"全部回复", "12", "Bob", "OP", "作者", "#1", "Original quoted point", "Great write-up!", "19", "Carol", "Totally agree!", "查看其余 4 条回复", "加载更多评论"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in commentList, got: %s", want, joined)
		}
	}
	if len(findNodesByType(snap.Panel, "Gallery")) != 1 {
		t.Fatal("expected inline Gallery inside comment")
	}

	snap = clickAction(func(a ActionInfo) bool { return a.Text == "查看其余 4 条回复" })
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "加载更多评论" })
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "回复" })
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "events=1:1:c1") {
		t.Fatalf("expected expand/loadMore/reply callbacks to fire, got: %v", CollectTexts(snap.Panel))
	}

	// 4. LoadingMore footer skeleton.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "s-more" })
	assertValidTree(t, snap.Panel, "detail")
	skels = findNodesByType(snap.Panel, "Skeleton")
	if len(skels) != 1 || asString(skels[0].Props["variant"]) != "comment" {
		t.Fatalf("expected loadingMore comment skeleton, got %+v", skels)
	}
	if cnt, _ := toFloat64(skels[0].Props["count"]); cnt != 2 {
		t.Fatalf("expected loadingMore skeleton count=2, got %+v", skels[0].Props)
	}
}

func TestUIKitCollectionFilterBar(t *testing.T) {
	script := `let q = "";
let tab = "all";
let view = "list";
let sort = "hot";
let refreshed = 0;
export default {
  render() {
    return {
      panel: h("Column", { fillWidth: true, gap: 8 },
        h("Text", {}, "state=" + [q, tab, view, sort, refreshed].join("|")),
        $ui.filterBar({
          search: q,
          searchPlaceholder: "搜索帖子…",
          searchKey: "fb-search",
          onSearch: (v) => { q = v; $metrix.invalidate(); },
          tabs: [{ value: "all", label: "全部" }, { value: "tech", label: "技术" }],
          activeTab: tab,
          tabKey: "fb-tabs",
          onTabChange: (v) => { tab = v; $metrix.invalidate(); },
          views: ["list", "cards", "icons", "table", "feed", "grid"],
          activeView: view,
          viewKey: "fb-views",
          onViewChange: (v) => { view = v; $metrix.invalidate(); },
          sortOptions: [{ value: "hot", label: "最热" }, { value: "new", label: "最新" }],
          sort: sort,
          sortKey: "fb-sort",
          onSortChange: (v) => { sort = v; $metrix.invalidate(); },
          actions: [h("Button", { key: "fb-refresh", variant: "ghost", onClick: () => { refreshed++; $metrix.invalidate(); } }, "刷新")]
        })
      )
    };
  }
}`
	sp, err := Parse(fmt.Sprintf(`<bar id="filter-bar-test"><script><![CDATA[%s]]></script></bar>`, script))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")

	if len(findNodesByType(snap.Panel, "Input")) != 1 {
		t.Fatal("expected search Input in filterBar")
	}
	if len(findNodesByType(snap.Panel, "Segmented")) != 2 {
		t.Fatalf("expected 2 Segmented controls (tabs + views), got %d", len(findNodesByType(snap.Panel, "Segmented")))
	}
	if len(findNodesByType(snap.Panel, "Select")) != 1 {
		t.Fatal("expected sort Select in filterBar")
	}

	invokeByKey := func(key string, arg any) Snapshot {
		t.Helper()
		for _, a := range CollectActions(inst.Snapshot()) {
			if a.Key == key {
				if arg == nil {
					s, ok := inst.InvokeActionSync(a.ID, 2*time.Second)
					if !ok {
						t.Fatalf("InvokeActionSync(%s) failed", key)
					}
					return s
				}
				if err := a.ValidateArg(arg); err != nil {
					t.Fatalf("ValidateArg(%s, %v) failed: %v", key, arg, err)
				}
				s, ok := inst.InvokeActionSyncWithArg(a.ID, arg, 2*time.Second)
				if !ok {
					t.Fatalf("InvokeActionSyncWithArg(%s) failed", key)
				}
				return s
			}
		}
		t.Fatalf("action key %q not found", key)
		return Snapshot{}
	}

	invokeByKey("fb-search", "golang")
	invokeByKey("fb-tabs", "tech")
	invokeByKey("fb-views", "feed")
	invokeByKey("fb-sort", "new")
	snap = invokeByKey("fb-refresh", nil)

	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "state=golang|tech|feed|new|1") {
		t.Fatalf("unexpected filterBar state: %v", CollectTexts(snap.Panel))
	}
}

func TestUIKitCollectionAuthBanner(t *testing.T) {
	mgr, err := cred.NewManager(t.TempDir(), cred.NewMemoryBackend(), cred.LoginHandlers{
		WebView: func(context.Context, cred.Spec) (cred.SecretPayload, error) {
			return cred.SecretPayload{Type: cred.TypeBearer, Token: "fresh-token"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	script := `let state = "ready";
let counts = { login: 0, refresh: 0, cancel: 0, manage: 0 };
export default {
  render() {
    let banner = null;
    if (state === "ready") {
      banner = $ui.authBanner({ status: "ready", title: "Demo" });
    } else if (state === "ready-visible") {
      banner = $ui.authBanner({ status: "ready", title: "Demo" }, { showWhenReady: true });
    } else if (state === "expiring") {
      banner = $ui.authBanner({
        status: "ready",
        title: "Demo",
        expiringSoon: true,
        onRefresh: () => { counts.refresh++; $metrix.invalidate(); }
      });
    } else if (state === "authenticating") {
      banner = $ui.authBanner({
        status: "authenticating",
        title: "Demo",
        onCancel: () => { counts.cancel++; $metrix.invalidate(); }
      });
    } else if (state === "expired") {
      banner = $ui.authBanner({
        status: "expired",
        title: "GitHub",
        why: "Token revoked on server",
        recommendation: "Click Sign in to re-authorize",
        onLogin: () => { counts.login++; $metrix.invalidate(); },
        onRefresh: () => { counts.refresh++; $metrix.invalidate(); },
        onManage: () => { counts.manage++; $metrix.invalidate(); }
      });
    } else if (state === "missing") {
      banner = $ui.authBanner("demo-cred");
    }
    return {
      panel: h("Column", { fillWidth: true, gap: 8 },
        h("Row", { gap: 4 },
          h("Button", { key: "a-ready-vis", onClick: () => { state = "ready-visible"; $metrix.invalidate(); } }, "rv"),
          h("Button", { key: "a-expiring", onClick: () => { state = "expiring"; $metrix.invalidate(); } }, "expiring"),
          h("Button", { key: "a-auth", onClick: () => { state = "authenticating"; $metrix.invalidate(); } }, "auth"),
          h("Button", { key: "a-expired", onClick: () => { state = "expired"; $metrix.invalidate(); } }, "expired"),
          h("Button", { key: "a-missing", onClick: () => { state = "missing"; $metrix.invalidate(); } }, "missing")
        ),
        h("Text", {}, "hasBanner=" + String(banner !== null) + " counts=" + [counts.login, counts.refresh, counts.cancel, counts.manage].join(",")),
        banner
      )
    };
  }
}`
	xml := fmt.Sprintf(`<bar id="auth-banner-test">
  <credentials>
    <credential id="demo-cred" name="Demo Account" type="bearer" origin="https://example.test" provider="webview" login-url="https://example.test/login"/>
  </credentials>
  <script><![CDATA[%s]]></script>
</bar>`, script)
	sp, err := Parse(xml)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir(), Credentials: mgr})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	clickAction := func(match func(ActionInfo) bool) Snapshot {
		t.Helper()
		for _, a := range CollectActions(inst.Snapshot()) {
			if match(a) {
				s, ok := inst.InvokeActionSync(a.ID, 2*time.Second)
				if !ok {
					t.Fatalf("InvokeActionSync failed for %+v", a)
				}
				return s
			}
		}
		t.Fatalf("action not found in %+v", CollectActions(inst.Snapshot()))
		return Snapshot{}
	}

	// 1. Ready without expiringSoon -> returns null (zero clutter).
	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "hasBanner=false") {
		t.Fatalf("expected null banner when ready, got: %v", CollectTexts(snap.Panel))
	}

	// 2. Ready with showWhenReady: true.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "a-ready-vis" })
	assertValidTree(t, snap.Panel, "detail")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "凭证有效") {
		t.Fatalf("expected ready banner when showWhenReady=true, got: %v", CollectTexts(snap.Panel))
	}

	// 3. expiringSoon -> soft warning amber banner + Refresh button.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "a-expiring" })
	assertValidTree(t, snap.Panel, "detail")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "凭证即将过期") {
		t.Fatalf("expected expiringSoon banner, got: %v", CollectTexts(snap.Panel))
	}
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "刷新" })
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counts=0,1,0,0") {
		t.Fatalf("expected Refresh button to fire, got: %v", CollectTexts(snap.Panel))
	}

	// 4. authenticating -> accent banner + Cancel button.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "a-auth" })
	assertValidTree(t, snap.Panel, "detail")
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "正在登录验证…") {
		t.Fatalf("expected authenticating banner, got: %v", CollectTexts(snap.Panel))
	}
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "取消" })
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counts=0,1,1,0") {
		t.Fatalf("expected Cancel button to fire, got: %v", CollectTexts(snap.Panel))
	}

	// 5. expired -> recovery card with status badge, why, recommendation, and Login/Refresh/Manage buttons.
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "a-expired" })
	assertValidTree(t, snap.Panel, "detail")
	joined := strings.Join(CollectTexts(snap.Panel), "|")
	for _, want := range []string{"GitHub", "已过期", "Token revoked on server", "Click Sign in to re-authorize", "立即登录", "刷新", "凭证管理"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in expired authBanner, got: %s", want, joined)
		}
	}
	clickAction(func(a ActionInfo) bool { return a.Text == "立即登录" })
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "凭证管理" })
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counts=1,1,1,1") {
		t.Fatalf("expected Login and Manage buttons to fire, got: %v", CollectTexts(snap.Panel))
	}

	// 6. String credential ID lookup via $metrix.credentials.status & explain -> missing state, then login transitions to ready (null)!
	snap = clickAction(func(a ActionInfo) bool { return a.Key == "a-missing" })
	assertValidTree(t, snap.Panel, "detail")
	joined = strings.Join(CollectTexts(snap.Panel), "|")
	if !strings.Contains(joined, "Demo Account") || !strings.Contains(joined, "未登录") || !strings.Contains(joined, "立即登录") {
		t.Fatalf("expected credential ID lookup banner, got: %s", joined)
	}
	snap = clickAction(func(a ActionInfo) bool { return a.Text == "立即登录" })
	if !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "hasBanner=false") {
		t.Fatalf("expected banner to disappear once credential becomes ready, got: %v", CollectTexts(snap.Panel))
	}
}

func TestSourceStatusRetryAndAuthButtons(t *testing.T) {
	script := `let retried = 0;
let loggedIn = 0;
const httpErrSrc = {
  loading: false,
  refreshing: false,
  data: null,
  error: { kind: "http", status: 503, message: "Service unavailable" },
  refresh: (o) => { if (o && o.force) retried++; $metrix.invalidate(); }
};
const authErrSrc = {
  credential: "demo",
  loading: false,
  refreshing: false,
  data: null,
  error: { kind: "auth", status: 401, message: "Token expired" },
  refresh: (o) => { if (o && o.force) retried++; $metrix.invalidate(); },
  login: () => { loggedIn++; $metrix.invalidate(); }
};
export default {
  render() {
    return {
      panel: h("Column", { fillWidth: true, gap: 8 },
        h("Text", {}, "counts=" + retried + ":" + loggedIn),
        $metrix.sourceStatus(httpErrSrc, { lang: "zh", title: "Feed" }),
        $metrix.sourceStatus(httpErrSrc, { lang: "en", title: "FeedEN" }),
        $metrix.sourceStatus(authErrSrc, { lang: "zh" }),
        $metrix.sourceStatus(authErrSrc, { lang: "en" })
      )
    };
  }
}`
	sp, err := Parse(fmt.Sprintf(`<bar id="source-status-ui"><script><![CDATA[%s]]></script></bar>`, script))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	snap := inst.Snapshot()
	assertValidTree(t, snap.Panel, "detail")
	joined := strings.Join(CollectTexts(snap.Panel), "|")
	for _, want := range []string{"请求失败 (503)", "重试", "Request failed (503)", "Retry", "需要登录 (401)", "登录", "Sign-in required (401)", "Sign in"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in sourceStatus output, got: %s", want, joined)
		}
	}

	var zhRetryID, enSignInID string
	for _, a := range CollectActions(snap) {
		if a.Text == "重试" && zhRetryID == "" {
			zhRetryID = a.ID
		}
		if a.Text == "Sign in" && enSignInID == "" {
			enSignInID = a.ID
		}
	}
	if zhRetryID == "" || enSignInID == "" {
		t.Fatalf("expected Retry and Sign in actions, got: %+v", CollectActions(snap))
	}
	if _, ok := inst.InvokeActionSync(zhRetryID, 2*time.Second); !ok {
		t.Fatal("failed clicking zh Retry")
	}
	snap, ok := inst.InvokeActionSync(enSignInID, 2*time.Second)
	if !ok || !strings.Contains(strings.Join(CollectTexts(snap.Panel), "|"), "counts=1:1") {
		t.Fatalf("expected Retry and Sign in callbacks to fire, got: %v", CollectTexts(snap.Panel))
	}
}

func TestCollectActionsDetailChromeAndOnRetryAfterRefresh(t *testing.T) {
	script := `
let tab = "all";
let retries = 0;
let likes = 0;
export default {
  render() {
    return {
      panel: h("Column", {}, h("Text", {}, "state=" + tab + ":" + retries + ":" + likes)),
      detailChrome: $ui.detailChrome({
        topCapsule: $ui.capsule([
          { id: "all", label: "All" },
          { id: "dev", label: "Dev" },
          { id: "locked", label: "Locked", disabled: true }
        ], { value: tab, onChange: (v) => { tab = v; $metrix.invalidate(); } }),
        bottomActions: [
          { id: "like", label: "Like", onClick: () => { likes++; $metrix.invalidate(); } }
        ]
      }),
      detail: h("Split", {
        key: "main-split",
        detailError: "Network timeout",
        onRetry: () => { retries++; $metrix.invalidate(); }
      }, h("Text", {}, "left"), h("Text", {}, "right"))
    };
  }
};
`
	sp, err := Parse(fmt.Sprintf(`<bar id="chrome-collect-test"><script><![CDATA[%s]]></script></bar>`, script))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := NewInstance(sp, Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()

	staleSnap := inst.Snapshot()
	acts := CollectActions(staleSnap)
	var capAct, likeAct, retryAct ActionInfo
	for _, a := range acts {
		switch {
		case a.Type == "DetailChrome.topCapsule.onChange":
			capAct = a
		case a.Type == "DetailChrome.bottomActions" && a.Key == "bottomActions:like":
			likeAct = a
		case a.Event == "retry":
			retryAct = a
		}
	}
	if capAct.ID == "" || likeAct.ID == "" || retryAct.ID == "" {
		t.Fatalf("expected DetailChrome & retry actions in CollectActions, got %+v", acts)
	}
	if err := capAct.ValidateArg("dev"); err != nil {
		t.Fatalf("ValidateArg(dev) failed: %v", err)
	}
	if err := capAct.ValidateArg("locked"); err == nil {
		t.Fatal("ValidateArg(locked) should reject disabled capsule item")
	}
	if err := retryAct.ValidateArg(nil); err != nil {
		t.Fatalf("ValidateArg(nil) for retry failed: %v", err)
	}
	if err := retryAct.ValidateArg("unexpected"); err == nil {
		t.Fatal("ValidateArg(non-nil) for retry should error")
	}

	// Trigger a refresh so current.UpdatedAt != staleSnap.UpdatedAt, then dispatch via ActionsFor(staleSnap).
	inst.RefreshRender()
	inst.WaitIdle(2 * time.Second)
	if staleSnap.UpdatedAt.Equal(inst.Snapshot().UpdatedAt) {
		t.Fatal("expected RefreshRender to advance UpdatedAt")
	}

	staleDispatch := inst.ActionsFor(staleSnap)
	staleDispatch(capAct.ID, "dev")
	staleDispatch(likeAct.ID, nil)
	staleDispatch(retryAct.ID, nil)
	inst.WaitIdle(2 * time.Second)

	got := strings.Join(CollectTexts(inst.Snapshot().Panel), "|")
	if !strings.Contains(got, "state=dev:1:1") {
		t.Fatalf("expected stale-snapshot DetailChrome + onRetry dispatch to succeed, got %q", got)
	}
}

