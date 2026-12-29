package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

const menuOnlySource = `<bar id="quick-tool" title="Quick tool" menu-only="true">
<script><![CDATA[export default { render() { return { tray: {title:"Quick"}, panel:h("Text", {}, "Quick action") }; } };]]></script></bar>`

func TestMenuOnlySurfaces(t *testing.T) {
	caps.SetOS(caps.MacOS)
	t.Cleanup(func() { caps.SetOS("") })
	host := newTestApp(t)
	t.Cleanup(host.closeBarInstances)
	script, err := host.importBarComponent(menuOnlySource, store.OriginUser, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if script.Home || !host.componentInMenuBar(script) {
		t.Fatal("menu-only import has incorrect defaults")
	}
	host.set.UpdateComponent(script, func(c *store.ComponentConfig) { c.Home.Visible = true })
	if err := host.store.SetSettings(host.set); err != nil {
		t.Fatal(err)
	}
	host.set.SetDesktop(script, store.DesktopWidget{Enabled: true, Width: 390})
	host.set.SetPlacement(script.ID, true, store.BarPlacement{Enabled: true, MenuBar: true, LeftSidebar: true, Shortcut: true})
	if onHome(host, script.ID) || host.isDesktopWidgetEnabled(script.ID) || host.placementFor(script).Shortcut || host.placementFor(script).LeftSidebar {
		t.Fatal("an old placement bypassed menu-only restrictions")
	}
	if !host.set.Config(script).Desktop.Visible || !host.barPlacement(script.ID).LeftSidebar {
		t.Fatal("stored placements should survive a change in compatibility")
	}
	tester := ui.NewTester(host.view, 1200, 850)
	host.router.Push("/bar/" + script.ID)
	settle(tester)
	requireText(t, tester, "Quick action")
	absent(t, tester, tr("桌面悬浮窗"), tr("更多位置"))
	host.router.Push("/edit/" + script.ID)
	settle(tester)
	absent(t, tester, tr("显示在总览"), tr("首页卡片样式"))
	caps.SetOS(caps.IOS)
	if host.componentActive(script) || host.componentInMenuBar(script) {
		t.Fatal("menu-only component active on iOS")
	}
	if inst, _, err := host.ensureBarInstance(script); inst != nil || err == nil || host.barInsts[script.ID] != nil {
		t.Fatal("unsupported component retained a running instance")
	}
}

func TestCommunityDeviceCompatibility(t *testing.T) {
	t.Cleanup(func() { caps.SetOS("") })
	caps.SetOS(caps.Android)
	host := newTestApp(t)
	desktop := community.Widget{ID: "tool", Kind: "bar", Platforms: []string{"desktop"}}
	portable := community.Widget{ID: "portable", Kind: "bar"}
	host.comm.items = []community.Widget{desktop, portable}
	if items := host.filteredCommunityItems(); len(items) != 2 || items[0].ID != portable.ID {
		t.Fatal("compatible entries should come first without hiding other platforms")
	}
	portableSource := strings.Replace(menuOnlySource, `menu-only="true"`, "", 1)
	saved, _, err := host.saveCommunityWidget(community.WidgetDetail{Manifest: portable, Source: portableSource})
	if err != nil || !saved.Home || !onHome(host, saved.ID) || host.componentInMenuBar(saved) {
		t.Fatalf("mobile install: home=%v, error=%v", saved.Home, err)
	}
	for _, detail := range []community.WidgetDetail{
		{Manifest: desktop, Source: portableSource},
		{Manifest: portable, Source: menuOnlySource},
		{Manifest: portable, Source: bar.BuiltinPingBar},
		{Manifest: portable, Source: bar.BuiltinMirrorBar},
		{Manifest: community.Widget{ID: "win", Kind: "js"}, Source: `export function meta(){return {name:"Windows", platforms:["windows"]}}` + simpleRender},
	} {
		if _, _, err := host.saveCommunityWidget(detail); err == nil {
			t.Fatalf("accepted incompatible %s", detail.Manifest.ID)
		}
		host.ensureDetailSandbox(detail)
		if host.comm.sandboxBarInst != nil || host.comm.sandboxJSScript != nil {
			t.Fatal("incompatible detail started live preview")
		}
	}
	if current, _ := host.store.Script(saved.ID); current.Source != portableSource {
		t.Fatal("an incompatible update replaced the installed source")
	}
	if slices.ContainsFunc(host.menuManageScripts(), func(script store.Script) bool { return script.ID == "sb-ping" }) {
		t.Fatal("desktop command component offered on Android")
	}
}

func TestEmbeddedMarketPlatformHints(t *testing.T) {
	index, _, _, ok := community.EmbeddedSnapshot()
	if !ok {
		t.Fatal("missing embedded market")
	}
	for _, widget := range communityCatalog(index.Widgets) {
		resolved := communityIndexSpec(widget)
		switch widget.ID {
		case "sb-ping-bar", "wifi-permit":
			if !resolved.DesktopOnly() {
				t.Fatalf("%s should require a local command", widget.ID)
			}
		case "sb-weather-bar":
			if !resolved.Supports(caps.Mobile) {
				t.Fatal("a legacy shell label blocked a network-only widget")
			}
		}
	}
}

func TestCommunityRestrictionsSurviveReload(t *testing.T) {
	t.Cleanup(func() { caps.SetOS("") })
	caps.SetOS(caps.MacOS)
	host := newTestApp(t)
	detail := community.WidgetDetail{
		Manifest: community.Widget{ID: "restricted", Kind: "bar", Platforms: []string{caps.MacOS}, MenuOnly: true},
		Source:   strings.Replace(menuOnlySource, `menu-only="true"`, "", 1),
	}
	saved, _, err := host.saveCommunityWidget(detail)
	if err != nil {
		t.Fatal(err)
	}
	if err := host.store.Reload(); err != nil {
		t.Fatal(err)
	}
	current, ok := host.store.Script(saved.ID)
	if !ok || !host.supported(current) || host.supportsCard(current) || host.supportsDesktopWidget(current) {
		t.Fatal("manifest-only restrictions lost on reload")
	}
	caps.SetOS(caps.Windows)
	if host.supported(current) || host.componentActive(current) {
		t.Fatal("macOS-only widget active after moving to Windows")
	}
	caps.SetOS(caps.MacOS)
	detail.Manifest.Platforms = nil
	detail.Manifest.MenuOnly = false
	updated, existing, err := host.saveCommunityWidget(detail)
	if err != nil || !existing || !host.supportsCard(updated) {
		t.Fatal("manifest-only update failed to restore compatible placements", err)
	}
}

func TestCommunityUnsupportedDetailIsReadOnly(t *testing.T) {
	t.Cleanup(func() { caps.SetOS("") })
	caps.SetOS(caps.Android)
	host := newTestApp(t)
	host.set.Offline = true
	widget := community.Widget{ID: "quick-tool", Name: "Quick tool", Kind: "bar", MenuOnly: true}
	detail := community.WidgetDetail{Manifest: widget, Source: menuOnlySource}
	host.comm.items = []community.Widget{widget}
	host.writeCommCacheDetail(detail, commSourceDigest(widget))
	tester := ui.NewTester(host.view, 390, 844)
	host.router.Push("/community")
	settle(tester)
	requireText(t, tester, tr("此设备不支持"))
	absent(t, tester, tr("安装"), tr("点击进入详情实时预览"))
	savePNG(t, tester, "community-menu-only-phone")
	host.openCommunityDetailPage(widget.ID)
	settle(tester)
	if host.comm.detailUnavailable == "" || host.comm.sandboxBarInst != nil {
		t.Fatal("unsupported detail opened a live preview")
	}
	absent(t, tester, tr("安装到本地"), tr("更新到最新"))
	bundle, err := community.PackWidgetZip(community.WidgetBundle{Detail: detail})
	if err != nil {
		t.Fatal(err)
	}
	if err := host.importWidgetZipBytes(bundle); err == nil {
		t.Fatal("incompatible ZIP import succeeded")
	}
}

func TestMenubarImportAndDuplicateDoNotForceHomeOnDesktop(t *testing.T) {
	t.Cleanup(func() { caps.SetOS("") })
	caps.SetOS(caps.MacOS)
	host := newTestApp(t)
	t.Cleanup(host.closeBarInstances)

	host.set.SetViewLayout(store.HomeView{
		ID:      "custom-focus",
		Name:    "Focus",
		Scripts: []string{"weather"},
	})
	host.set.ActiveHomeView = "custom-focus"
	host.persistSettings()

	barSrc := strings.Replace(menuOnlySource, `menu-only="true"`, "", 1)
	if err := host.importText(barSrc); err != nil {
		t.Fatalf("importText .bar from Home: %v", err)
	}
	sc, ok := host.store.Script("quick-tool")
	if !ok {
		t.Fatal("expected imported .bar in store")
	}
	if sc.Home || onHome(host, sc.ID) || !host.componentInMenuBar(sc) {
		t.Fatalf("desktop .bar import from Home: home=%v onHome=%v inMenuBar=%v", sc.Home, onHome(host, sc.ID), host.componentInMenuBar(sc))
	}
	if v := host.activeHomeView(); v != nil && slices.Contains(host.set.ViewLayout(*v).Scripts, sc.ID) {
		t.Fatalf("desktop .bar import polluted active custom view: %v", host.set.ViewLayout(*v).Scripts)
	}

	// Re-importing an existing .bar preserves its Home=false choice even if home=true is passed.
	reimported, err := host.importBarComponent(barSrc, store.OriginUser, "", true)
	if err != nil || reimported.Home {
		t.Fatalf("reimport flipped Home: home=%v err=%v", reimported.Home, err)
	}

	// Duplicating a menubar-only .bar preserves Home=false instead of forcing it onto Home.
	host.openEditor(sc.ID)
	host.duplicateDraft()
	if host.draft.ID == sc.ID || host.draft.Home || onHome(host, host.draft.ID) {
		t.Fatalf("duplicate of non-Home .bar appeared on Home: %+v", host.draft)
	}

	// Importing a menuOnly JS script keeps it off Home and pins it in the menu bar.
	host.router.Replace("/")
	menuOnlyJS := `export function meta(){return {name:"Tray Only", menubar:true, menuOnly:true}}` + simpleRender
	if err := host.importText(menuOnlyJS); err != nil {
		t.Fatalf("importText menuOnly JS: %v", err)
	}
	jsSc, ok := host.store.Script(host.editorID)
	if !ok {
		t.Fatal("expected imported menuOnly JS in store")
	}
	if jsSc.Home || onHome(host, jsSc.ID) || !host.componentInMenuBar(jsSc) {
		t.Fatalf("menuOnly JS import: home=%v onHome=%v inMenuBar=%v", jsSc.Home, onHome(host, jsSc.ID), host.componentInMenuBar(jsSc))
	}
	if host.router.Location() != componentEditorURL(jsSc.ID, "panel") {
		t.Fatalf("menuOnly JS did not open its panel in Components: %q", host.router.Location())
	}

	// On mobile (no system menu bar), importing a card-capable .bar still lands on Home.
	caps.SetOS(caps.IOS)
	mobileHost := newTestApp(t)
	t.Cleanup(mobileHost.closeBarInstances)
	mobileBar, err := mobileHost.importBarSource(barSrc)
	if err != nil {
		t.Fatalf("mobile importBarSource: %v", err)
	}
	if !mobileBar.Home || !onHome(mobileHost, mobileBar.ID) || mobileHost.componentInMenuBar(mobileBar) {
		t.Fatalf("mobile .bar import: home=%v onHome=%v inMenuBar=%v", mobileBar.Home, onHome(mobileHost, mobileBar.ID), mobileHost.componentInMenuBar(mobileBar))
	}
}
