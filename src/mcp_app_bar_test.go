package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

func TestReloadFromMCPRestartsModifiedAndCleansDeletedBars(t *testing.T) {
	a := newTestApp(t)
	barXML := func(title string) string {
		return `<bar id="hot-bar" title="HotBar" refresh="5m">
  <permissions><network origin="https://api.example.com" /></permissions>
  <script><![CDATA[
    export default {
      render() {
        return { tray: { title: "` + title + `" } };
      }
    };
  ]]></script>
</bar>`
	}

	sc := store.Script{
		ID:     "hot-bar",
		Name:   "HotBar",
		Source: barXML("V1"),
		Origin: store.OriginUser,
		Kind:   store.KindBar,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	inst1, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	if !inst1.WaitIdle(0) {
		t.Fatal("inst1 WaitIdle timed out")
	}
	if snap := inst1.Snapshot(); snap.Tray == nil || snap.Tray.Title != "V1" {
		t.Fatalf("inst1 tray = %+v, want V1", snap.Tray)
	}

	// Simulate an external MCP process modifying source and saving a cookie on disk.
	extStore, err := store.Open(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	sc.Source = barXML("V2")
	if err := extStore.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	jar, err := bar.NewCookieJar(bar.CookiesPath(a.dataDir, "hot-bar"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jar.SetHeader("https://api.example.com", "sid=from-mcp"); err != nil {
		t.Fatal(err)
	}

	a.reloadFromMCP()
	if _, stillOld := a.barInsts["hot-bar"]; stillOld {
		t.Fatal("expected reloadFromMCP to close and clear modified bar instance")
	}

	updatedSC, ok := a.store.Script("hot-bar")
	if !ok {
		t.Fatal("hot-bar missing after reloadFromMCP")
	}
	inst2, _, err := a.ensureBarInstance(updatedSC)
	if err != nil {
		t.Fatal(err)
	}
	if !inst2.WaitIdle(0) {
		t.Fatal("inst2 WaitIdle timed out")
	}
	if snap := inst2.Snapshot(); snap.Tray == nil || snap.Tray.Title != "V2" {
		t.Fatalf("inst2 tray = %+v, want V2", snap.Tray)
	}
	if cnt := a.barCookieCount("hot-bar"); cnt != 1 {
		t.Fatalf("barCookieCount = %d, want 1", cnt)
	}

	// Verify deleting via MCP cleans up running bar instance on reloadFromMCP.
	extStore, err = store.Open(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := extStore.DeleteScript("hot-bar"); err != nil {
		t.Fatal(err)
	}
	a.reloadFromMCP()
	if _, exists := a.barInsts["hot-bar"]; exists {
		t.Fatal("expected deleted bar instance to be removed by reloadFromMCP")
	}
}

func TestMCPPromptIncludesAllRegisteredTools(t *testing.T) {
	m := store.MCPSettings{Enabled: true, Port: 7878, Key: "sb_test"}
	p := mcpPrompt(m)
	for _, want := range []string{
		"bar_guide", "bar_check", "bar_run", "bar_save", "bar_delete",
		"bar_cookies_get", "bar_cookies_set", "bar_cookies_clear",
		"bar_storage_get", "bar_storage_set", "bar_storage_clear",
		"feed_list", "feed_save", "feed_test", "feed_delete",
		"plugin_save",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("mcpPrompt missing tool %q", want)
		}
	}
}

func TestBarSourceInspectionDoesNotReuseOldRuntime(t *testing.T) {
	app := newTestApp(t)
	sc, err := app.importBarSource(`<bar id="changed"><script><![CDATA[export default {render(){return {tray:{title:"old"}}}}]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	old, _, err := app.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	sc.Source = strings.Replace(sc.Source, `"old"`, `"new"`, 1)
	if _, err := app.barSpecOf(sc); err != nil {
		t.Fatal(err)
	}
	next, _, err := app.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	if next == old || next.Snapshot().Tray.Title != "new" {
		t.Fatal("reading new metadata made an obsolete instance look current")
	}
}

func TestBarHotReloadWithOpenOrStaleEditorDoesNotSpin(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true

	makeXML := func(version string) string {
		return fmt.Sprintf(`<bar id="hot-async" title="HotAsync" refresh="1m" material="hud">
  <script><![CDATA[
    let status = "%s";
    const h = (type, props, ...children) => ({ type, props: props || {}, children });
    export default {
      async scheduled(env) {
        await Promise.resolve();
        status = "%s:ready";
        $metrix.invalidate();
      },
      render(env) {
        return {
          tray: { title: status },
          panel: h("Column", {}, h("Text", {}, status + " (" + env.theme + ")"))
        };
      }
    };
  ]]></script>
</bar>`, version, version)
	}

	sc := store.Script{
		ID:     "hot-async",
		Name:   "HotAsync",
		Source: makeXML("v1"),
		Origin: store.OriginUser,
		Kind:   store.KindBar,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.ensureBarInstance(sc); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push("/edit/hot-async")
	settle(tt)

	// Repeated external bar_save hot reloads while /edit/<id> is open.
	for i := 2; i <= 5; i++ {
		ver := fmt.Sprintf("v%d", i)
		ext, err := store.Open(a.dataDir)
		if err != nil {
			t.Fatal(err)
		}
		sc.Source = makeXML(ver)
		if err := ext.SaveScript(sc); err != nil {
			t.Fatal(err)
		}
		a.reloadFromMCP()
		curSC, _ := a.store.Script("hot-async")
		inst, _, err := a.ensureBarInstance(curSC)
		if err != nil {
			t.Fatal(err)
		}
		if !inst.WaitIdle(2 * time.Second) {
			t.Fatalf("round %d WaitIdle timed out", i)
		}
		settle(tt)
		a.drainHeadlessPosts()
	}

	before := a.ensureBarAnyRev().Peek()
	for range 5 {
		tt.Frame()
		a.drainHeadlessPosts()
	}
	after := a.ensureBarAnyRev().Peek()
	if after-before > 2 {
		t.Fatalf("barAnyRev spun after hot reloads with editor open: %d -> %d", before, after)
	}
	if got := a.draft.Source; got != sc.Source {
		t.Fatal("expected unedited editor draft to sync to latest saved source after reloadFromMCP")
	}

	// Simulate dirty local draft in editor: live a.barInsts must not be replaced by a.draft.
	a.draft.Source = makeXML("local-dirty")
	a.bump()
	settle(tt)
	a.drainHeadlessPosts()
	live := a.barInsts["hot-async"]
	if live == nil || !live.Spec().MatchesSource(sc.Source) {
		t.Fatalf("live barInsts[hot-async] was clobbered by unsaved editor draft")
	}
	before = a.ensureBarAnyRev().Peek()
	for range 5 {
		tt.Frame()
		a.drainHeadlessPosts()
	}
	after = a.ensureBarAnyRev().Peek()
	if after-before > 2 {
		t.Fatalf("barAnyRev spun with dirty editor draft: %d -> %d", before, after)
	}

	// Navigating away, updating via MCP again, and returning to /edit/<id> must refresh stale draft.
	a.draft = sc
	a.editorBase = sc
	a.router.Push("/bar/hot-async")
	settle(tt)
	ext, err := store.Open(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	sc.Source = makeXML("v6")
	if err := ext.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	a.reloadFromMCP()
	a.router.Push("/edit/hot-async")
	settle(tt)
	a.drainHeadlessPosts()
	if a.draft.Source != sc.Source {
		t.Fatal("returning to /edit/hot-async kept stale draft source after MCP save")
	}

	snapMap, ok := a.mcpMenuBarSnapshot("hot-async")
	if !ok || snapMap["id"] != "hot-async" {
		t.Fatalf("mcpMenuBarSnapshot = (%v, %v), want ok", snapMap, ok)
	}
}

func TestBarHUDAndPreviewThemeLockDoNotPingPong(t *testing.T) {
	t.Cleanup(func() {
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	setThemeMode(themeLight)

	src := `<bar id="hud-pingpong" title="HUD" refresh="1m" material="hud">
  <script><![CDATA[
    const h = (type, props, ...children) => ({ type, props: props || {}, children });
    export default {
      render(env) {
        return { tray: { title: env.theme }, panel: h("Text", {}, env.theme) };
      }
    };
  ]]></script>
</bar>`
	sc, err := a.importBarSource(src)
	if err != nil {
		t.Fatal(err)
	}
	inst, sp, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate an active HUD flyout forcing dark appearance in a light app window.
	a.barFlyoutActive[sc.ID] = true
	inst.SetAppearance("dark", true)
	if !inst.WaitIdle(time.Second) {
		t.Fatal("WaitIdle timed out")
	}
	if !a.barThemeLockedByLiveSurface(sc.ID, sp, barThemeAuto) {
		t.Fatal("expected active HUD flyout to lock live surface theme against light override")
	}

	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push("/bar/" + sc.ID)
	settle(tt)
	a.drainHeadlessPosts()

	before := a.ensureBarItemRev(sc.ID).Peek()
	for range 5 {
		tt.Frame()
		a.drainHeadlessPosts()
	}
	after := a.ensureBarItemRev(sc.ID).Peek()
	if after-before > 2 {
		t.Fatalf("HUD theme ping-pong spun barItemRev: %d -> %d", before, after)
	}
	if got := inst.Snapshot().Tray.Title; got != "dark" {
		t.Fatalf("HUD tray theme flipped to %q, want dark", got)
	}
}
