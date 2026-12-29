package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

func TestOpenSlumSharedDashboard(t *testing.T) {
	if os.Getenv("SB_LIVE_SLUM") != "1" {
		t.Skip("set SB_LIVE_SLUM=1 to render the published widget")
	}
	app := newTestApp(t)
	detail, err := app.communityClient().Get(context.Background(), "open-slum")
	if err != nil {
		t.Fatal(err)
	}
	widget, _, err := app.saveCommunityWidget(detail)
	if err != nil {
		t.Fatal(err)
	}
	app.set.Offline = false
	instance, _, err := app.ensureBarInstance(widget)
	if err != nil || !instance.WaitIdle(20*time.Second) {
		t.Fatalf("load Open SLUM: %v", err)
	}
	seedOptionalBuiltin(t, app, "world-clock")
	for _, item := range app.store.Scripts() {
		app.setComponentHome(item, item.ID == widget.ID || item.ID == "cal" || item.ID == "world-clock")
		if got := app.componentConfig(item).Home.Visible; got != (item.ID == widget.ID || item.ID == "cal" || item.ID == "world-clock") {
			t.Fatalf("overview visibility for %s = %v", item.ID, got)
		}
	}
	app.set.SetHomeOrder([]string{widget.ID, "cal", "world-clock"})
	app.setCardBoxForActivePreset(widget.ID, store.CardBox{Span: 6, Height: 448})
	app.setCardBoxForActivePreset("cal", store.CardBox{Span: 6, Height: 220})
	app.setCardBoxForActivePreset("world-clock", store.CardBox{Span: 6, Height: 212})
	tester := ui.NewTester(app.view, 1100, 630)
	savePNG(t, tester, "open-slum-home")
	requireText(t, tester, "可达域名")
	app.router.Push("/bar/" + widget.ID)
	savePNG(t, tester, "open-slum-manager")
}

func TestCommunityShareLinks(t *testing.T) {
	for _, raw := range []string{
		"https://widget/ok", "scriptboard://widget/publish", "scriptboard://widget/../edit",
		"scriptboard://widget/ABC", "scriptboard://widget/open-slum?source=foo", "scriptboard://widget/%2f",
		"scriptboard://widget/ok#hash", "scriptboard://widget/" + strings.Repeat("a", 49),
	} {
		if sharedWidgetID(raw) != "" {
			t.Errorf("unexpectedly accepted %s", raw)
		}
	}
	app := newTestApp(t)
	const link = "scriptboard://widget/open-slum"
	app.set.CommunityURL = "https://private.example"
	app.openWidgetLink(link)
	if app.router.Path() != "/" || app.canShareWidget("open-slum") {
		t.Fatal("cross-market link allowed")
	}
	app.set.CommunityURL = community.DefaultBaseURL
	app.pendingToasts = nil
	app.set.Offline = true
	widget := community.Widget{ID: "open-slum", Name: "Open SLUM 监控", Kind: "bar", Version: "1.0.0"}
	app.comm.items = []community.Widget{widget}
	app.writeCommCacheDetail(community.WidgetDetail{
		Manifest: widget,
		Source:   `<bar id="open-slum" title="Open SLUM"><script><![CDATA[export default {render(){throw Error("no auto preview")}}]]></script></bar>`,
	}, commSourceDigest(widget))
	app.openWidgetLink(link)
	tester := ui.NewTester(app.view, 1180, 780)
	settle(tester)
	if app.router.Path() != "/community/open-slum" || app.comm.detail == nil || app.comm.sandboxKey != "" {
		t.Fatalf("unexpected detail %s %v %s", app.router.Path(), app.comm.detailErr, app.comm.sandboxKey)
	}
	if _, ok := app.installedCommunityScript("open-slum"); ok {
		t.Fatal("link installed the component without confirmation")
	}
	requireText(t, tester, "安装到本地")
	app.showWidgetShare(widget)
	savePNG(t, tester, "community-share")
	requireText(t, tester, "保存海报")
	oldCopy := copyText
	var copied string
	copyText = func(value string) { copied = value }
	t.Cleanup(func() { copyText = oldCopy })
	click(t, tester, "复制链接")
	settle(tester)
	if copied != "https://github.com/mcxen/ScriptBoard-Market/blob/main/share/open-slum.md" || app.comm.shareOpen {
		t.Fatalf("link not copied: %q", copied)
	}
}
