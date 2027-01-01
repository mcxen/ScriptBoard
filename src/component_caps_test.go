package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestCookieManagerVisibility(t *testing.T) {
	setLang(langZH)
	for _, test := range []struct {
		name, source string
		visible      bool
	}{
		{"public-bar", `<bar id="public-bar"><permissions><network origin="https://example.com"/></permissions><script><![CDATA[export default {render(){return h("Text",{}, "Public")}}]]></script></bar>`, false},
		{"declared-bar", `<bar id="declared-bar"><permissions><network origin="https://example.com"/><cookies/></permissions><script><![CDATA[export default {render(){return h("Text",{}, "Private")}}]]></script></bar>`, true},
		{"public-script", `export function meta(){return {name:"Public",menubar:true,sources:{api:"https://example.com"}}} export function render(){return {big:"42"}}`, false},
		{"key-script", `export function meta(){return {name:"Key",menubar:true,sources:{api:{url:"https://example.com",headers:{Authorization:"Bearer {key}"}}}}} export function render(){return {big:"42"}}`, false},
		{"declared-script", `export function meta(){return {name:"Private",menubar:true,cookieSession:true,sources:{api:"https://example.com"}}} export function render(){return {big:"42"}}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := newTestApp(t)
			sc := store.Script{ID: test.name, Name: test.name, Source: test.source, Origin: store.OriginUser}
			if bar.IsBarSource(test.source) {
				sc.Kind = store.KindBar
			}
			if err := app.store.SaveScript(sc); err != nil {
				t.Fatal(err)
			}
			tester := ui.NewTester(app.view, 1360, 1400)
			app.router.Push(componentEditorURL(sc.ID, "home"))
			settle(tester)
			if !tester.HasText(sc.Name) && !tester.HasText("数据源与权限") {
				t.Fatalf("missing component in workbench: %v", tester.Texts())
			}
			// Session records and cookie controls are behind an explicit action.
			if tester.HasText("管理 Cookie") || tester.HasText("Cookie 会话") {
				t.Fatalf("cookie controls appeared before opening session management: %v", tester.Texts())
			}
			click(t, tester, "管理会话")
			settle(tester)
			if tester.HasText("管理 Cookie") != test.visible || tester.HasText("Cookie 会话") != test.visible {
				t.Fatalf("unexpected cookie controls after opening session management: %v", tester.Texts())
			}
		})
	}
}

func TestCookieTargetUsesDeclaredSource(t *testing.T) {
	meta := engine.Meta{Sources: map[string]engine.Source{
		"first":  {URL: "https://public.example"},
		"second": {URL: "https://private.example", Headers: map[string]string{"cookie": "{session}"}},
	}}
	if target, needed := scriptCookieTarget(meta); !needed || target != "https://private.example" {
		t.Fatalf("target=%s, needed=%v", target, needed)
	}
	sp := bar.Spec{Credentials: []cred.Spec{{Type: cred.TypeBearer, Origin: "https://token.example"}}}
	if _, needed := barCookieTarget(sp); needed {
		t.Fatal("bearer-only credentials enabled cookies")
	}
	sp.Credentials = append(sp.Credentials, cred.Spec{Type: cred.TypeCookie, Origin: "https://session.example"})
	if target, needed := barCookieTarget(sp); !needed || target != "https://session.example" {
		t.Fatalf("target=%s, needed=%v", target, needed)
	}
}

func TestComponentCapabilitiesAndMenuBarFallback(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "gold-kv")

	// gold-kv supports both Home card and Menu bar surfaces.
	gold, ok := a.store.Script("gold-kv")
	if !ok {
		t.Fatal("missing gold-kv builtin")
	}
	goldMeta, err := a.metaOf(gold)
	if err != nil {
		t.Fatalf("gold-kv meta: %v", err)
	}
	gcaps := a.capabilitiesOf(gold, goldMeta)
	if !gcaps.HasCard || !gcaps.HasMenuBar || !gcaps.HasInputs {
		t.Fatalf("gold-kv caps = %+v, want HasCard+HasMenuBar+HasInputs", gcaps)
	}

	// Degraded error state still yields a safe tray title and refresh fallback menu.
	errSum := a.resolveScriptMenuBar(gold, goldMeta, &runState{err: errors.New("network timeout")})
	if !errSum.Degraded || errSum.Title != "--" || len(errSum.Entries) == 0 {
		t.Fatalf("degraded summary = %+v", errSum)
	}

	// Minimal script without menubar/menu fields gets auto-filled title & copy/refresh entries.
	minimal := store.Script{ID: "min", Name: "Minimal"}
	minSum := a.resolveScriptMenuBar(minimal, engine.Meta{Menubar: true}, &runState{
		res: engine.Result{Title: "Minimal", Big: "42.5", Sub: "healthy"},
	})
	if minSum.Degraded || minSum.Title != "42.5" || len(minSum.Entries) < 2 {
		t.Fatalf("minimal summary = %+v", minSum)
	}
}

func TestBarDetailModeUsesExplicitSurfacesAndFallbacks(t *testing.T) {
	a := newTestApp(t)
	tpl, ok := bar.TemplateByID("sb-rhythm")
	if !ok {
		t.Fatal("missing sb-rhythm template")
	}
	for _, test := range []struct {
		name       string
		source     string
		hasDetail  bool
		mode, want string
	}{
		{"rhythm-detail", tpl.Source, true, "custom", "split"},
		{"panel-fallback", `<bar id="panel-fallback" surfaces="panel"><script><![CDATA[export default {render(){return {panel:h("Text",{},"Panel")}}]]></script></bar>`, false, "panel-fallback", ""},
		{"card-only", `<bar id="card-only" surfaces="card"><script><![CDATA[export default {render(){return {card:h("Text",{},"Card")}}]]></script></bar>`, false, "card-only", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			sc := store.Script{ID: test.name, Name: test.name, Kind: store.KindBar, Source: test.source, Origin: store.OriginUser}
			hasDetail, mode, layout := a.barDetailInfo(sc)
			if hasDetail != test.hasDetail || mode != test.mode || layout != test.want {
				t.Fatalf("barDetailInfo = (%v, %q, %q), want (%v, %q, %q)", hasDetail, mode, layout, test.hasDetail, test.mode, test.want)
			}
		})
	}
}

func TestEditorDualPreviewForGoldAndEnglish(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "gold-kv")
	tt := ui.NewTester(a.view, 1360, 900)
	a.router.Push("/edit/gold-kv")
	settle(tt)

	// The existing card and menu capabilities now have independent live
	// viewports rather than a two-up rendering in a second editor.
	stageClick(t, tt, "home")
	requireStageSelection(t, tt, "home")
	absent(t, tt, tr("菜单栏预览"))
	stageClick(t, tt, "menubar")
	requireText(t, tt, tr("菜单栏预览"))
	requireText(t, tt, tr("下拉菜单项"))
	stageClick(t, tt, "panel")
	requireStageSelection(t, tt, "panel")
	absent(t, tt, tr("菜单栏预览"))
	setLang(langEN)
	settle(tt)
	for _, key := range []string{"home", "menubar", "panel"} {
		stageClick(t, tt, key)
		requireStageSelection(t, tt, key)
	}
	stageClick(t, tt, "menubar")
	requireText(t, tt, tr("菜单栏预览"))
	requireText(t, tt, tr("下拉菜单项"))
}

func TestScriptCookieJarRuntimeInjectionAndEditorUI(t *testing.T) {
	var gotCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCookie = r.Header.Get("Cookie")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"cookie":%q}`, gotCookie)
	}))
	defer srv.Close()

	a := newTestApp(t)
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)

	sc := store.Script{
		ID: "cookie-script-test", Name: "Cookie 脚本", Home: true, Origin: store.OriginUser,
		Source: fmt.Sprintf(`export function meta() {
  return { name: "Cookie 脚本", sources: { api: { url: %q } } };
}
export function render(ctx) {
  return { title: "Cookie 脚本", big: (ctx.sources.api && ctx.sources.api.cookie) || "--", sub: "", lines: [], chart: null };
}`, srv.URL+"/data"),
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if n, err := a.importBarCookies(sc.ID, srv.URL, "session=abc123; theme=paper"); err != nil || n != 2 {
		t.Fatalf("importBarCookies = %d, %v", n, err)
	}
	res, err := a.execute(sc, nil)
	if err != nil {
		t.Fatalf("execute with cookies: %v", err)
	}
	if !strings.Contains(gotCookie, "session=abc123") || !strings.Contains(res.Big, "session=abc123") {
		t.Fatalf("expected Cookie header injected into script fetch, got header=%q big=%q", gotCookie, res.Big)
	}

	// Verify Cookie session UI shows in regular script editor too.
	tt := ui.NewTester(a.view, 1360, 900)
	a.router.Push("/edit/" + sc.ID)
	settle(tt)
	click(t, tt, "数据源与权限")
	settle(tt)
	click(t, tt, "管理会话")
	settle(tt)
	requireText(t, tt, "Cookie 会话")
	requireText(t, tt, "已保存 2 条 Cookie")
}

func TestEditorCardContextMenuEditSource(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "gold-kv")
	tt := ui.NewTester(a.view, 1280, 860)
	a.router.Push("/edit")
	settle(tt)

	// Open the right-click context menu on the gold-kv card in Component Manager.
	cardTitle, ok := tt.Find(tr("门市金价"))
	if !ok {
		t.Fatal("card title not found")
	}
	tt.RightClickAt(ui.Point{X: cardTitle.X + 30, Y: cardTitle.Y + 10})
	settle(tt)
	requireText(t, tt, "编辑源码")
	requireText(t, tt, "菜单栏显示")
	click(t, tt, "编辑源码")
	settle(tt)
	if a.router.Path() != "/edit/gold-kv" || a.editMode != 1 {
		t.Fatalf("after clicking 编辑源码: path=%q editMode=%d, want /edit/gold-kv and 1", a.router.Path(), a.editMode)
	}
}

func TestEditorCardContextMenuOpensAtPointer(t *testing.T) {
	setLang(langZH)
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "gold-kv")
	tt := ui.NewTester(a.view, 1280, 860)
	a.router.Push("/edit")
	settle(tt)

	cardRect, ok := tt.Find(tr("门市金价"))
	if !ok {
		t.Fatal("card title not found")
	}
	at := ui.Point{X: cardRect.X + 30, Y: cardRect.Y + 10}
	tt.RightClickAt(at)
	settle(tt)

	itemRect, ok := tt.Find(tr("编辑源码"))
	if !ok {
		t.Fatal("context menu item not found after right-click")
	}
	if itemRect.X < at.X || itemRect.Y < at.Y {
		t.Fatalf("context menu item at (%v, %v) is not near right-click point (%v, %v)", itemRect.X, itemRect.Y, at.X, at.Y)
	}
	menuSig := a.contextMenuSignal("edit:gold-kv", a.cardMenuOpen("edit:gold-kv"))
	if !menuSig.Peek() {
		t.Fatal("context menu open flag was reset")
	}
	click(t, tt, tr("编辑源码"))
	if menuSig.Peek() {
		t.Fatal("context menu stayed open after choosing an item")
	}
}

func TestDetailEntryButtonsVisibleAcrossTopBarsAndHomeCards(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t, "fx")
	t.Cleanup(a.closeBarInstances)

	// Add a card-only .bar component to verify it gets no detail entry anywhere.
	cardOnlySrc := `<bar id="card-only-bar" title="Card Only" surfaces="card"><script><![CDATA[
const h = (type, props, ...children) => ({ type, props: props || {}, children: children.flat() });
export default { render() { return { card: h("Text", {}, "Only Card Surface") }; } };
]]></script></bar>`
	cardOnly, err := a.importBarSource(cardOnlySrc)
	if err != nil {
		t.Fatalf("importBarSource card-only: %v", err)
	}
	a.setComponentHome(cardOnly, true)
	if got := a.componentConfig(cardOnly).Home.Visible; !got {
		t.Fatalf("overview visibility for %s = %v", cardOnly.ID, got)
	}

	panelOnlySrc := `<bar id="panel-fallback-bar" title="Panel Fallback Bar" version="1.0.0" category="system" icon="activity" surfaces="panel">
  <script><![CDATA[
    export default {
      render() {
        return {
          tray: { title: "PF" },
          panel: h("Column", { padding: [12, 14] }, h("Text", { fontSize: 14 }, "Panel Fallback"))
        };
      }
    };
  ]]></script>
</bar>`
	panelOnly, err := a.importBarSource(panelOnlySrc)
	if err != nil {
		t.Fatalf("importBarSource panel-only: %v", err)
	}

	tt := ui.NewTester(a.view, 1280, 860)

	// 1. Menu bar manager top bar: custom detail (.bar) offers an open-detail action.
	a.selectBarComponent("sb-rhythm")
	a.router.Push("/bar/sb-rhythm")
	settle(tt)
	requireText(t, tt, "详情")
	click(t, tt, "详情")
	settle(tt)
	if a.router.Path() != "/full/sb-rhythm" {
		t.Fatalf("bar topbar detail click -> %q, want /full/sb-rhythm", a.router.Path())
	}

	// 2. Menu bar manager top bar: panel-fallback .bar shows "放大面板".
	a.selectBarComponent(panelOnly.ID)
	a.router.Push("/bar/" + panelOnly.ID)
	settle(tt)
	requireText(t, tt, "放大面板")

	// 3. Menu bar manager top bar: card-only .bar shows neither "详情" nor "放大面板".
	a.selectBarComponent(cardOnly.ID)
	a.router.Push("/bar/" + cardOnly.ID)
	settle(tt)
	for _, node := range tt.Access().Nodes {
		if node.Role == ui.RoleButton && (node.Label == tr("详情") || node.Label == tr("放大面板")) {
			t.Fatalf("unsupported card-only component has an active open-detail button: %s", node.Label)
		}
	}
	absent(t, tt, "Detail", "预览：详情")
	stageClick(t, tt, "home")
	requireStageSelection(t, tt, "home")

	// 4. Menu bar manager top bar: regular JS menubar script (fx) shows "详情".
	a.selectBarComponent("fx")
	a.router.Push("/bar/fx")
	settle(tt)
	requireText(t, tt, "详情")

	// 5. Editor top bar: dirty .bar draft STILL shows detail entry, opens saved version,
	// and preserves local unsaved edits when returning.
	a.router.Push("/edit/sb-rhythm")
	settle(tt)
	requireText(t, tt, "详情")
	a.draft.Name = "节律（未保存草稿）"
	a.bump()
	settle(tt)
	if !a.draftDirty() {
		t.Fatal("expected draft to be dirty")
	}
	requireText(t, tt, "未保存")
	requireText(t, tt, "详情")
	click(t, tt, "详情")
	settle(tt)
	if a.router.Path() != "/full/sb-rhythm" {
		t.Fatalf("dirty editor detail click -> %q, want /full/sb-rhythm", a.router.Path())
	}
	a.router.Back()
	settle(tt)
	if a.draft.Name != "节律（未保存草稿）" {
		t.Fatalf("unsaved draft lost after detail roundtrip: got %q", a.draft.Name)
	}

	// 6. Home cards: show only cal (JS), panel-fallback-bar (panel-fallback), and card-only-bar.
	for _, sc := range a.store.Scripts() {
		a.setComponentHome(sc, sc.ID == "cal" || sc.ID == panelOnly.ID || sc.ID == cardOnly.ID)
	}
	a.router.Push("/")
	settle(tt)
	settle(tt)
	requireText(t, tt, "详情")
	requireText(t, tt, "放大面板")
	// Verify card-only gets no detail button: only 1 "详情" (cal) and 1 "放大面板" (panelOnly).
	detailsCount, enlargeCount := 0, 0
	for _, txt := range tt.Texts() {
		if txt == "详情" {
			detailsCount++
		}
		if txt == "放大面板" {
			enlargeCount++
		}
	}
	if detailsCount != 1 {
		t.Fatalf("expected exactly 1 home card 详情 button, got %d", detailsCount)
	}
	if enlargeCount != 1 {
		t.Fatalf("expected exactly 1 home card 放大面板 button, got %d", enlargeCount)
	}

	// Clicking home card's "详情" navigates to /full/cal.
	click(t, tt, "详情")
	settle(tt)
	if a.router.Path() != "/full/cal" {
		t.Fatalf("home card 详情 click -> %q, want /full/cal", a.router.Path())
	}

	// 7. English localization parity across Home and /bar/panel-fallback-bar.
	setLang(langEN)
	a.set.Lang = langEN
	a.router.Push("/")
	settle(tt)
	requireText(t, tt, "Details")
	requireText(t, tt, "Enlarge panel")

	a.selectBarComponent(panelOnly.ID)
	a.router.Push("/bar/" + panelOnly.ID)
	settle(tt)
	requireText(t, tt, "Enlarge panel")
	onlyEnglish(t, tt, "bar-detail-en")
}
