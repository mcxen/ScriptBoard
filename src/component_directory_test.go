package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

// Local, deterministic fixtures: no sources, timers, credentials or network.
func directoryFixtures(t *testing.T, a *app) (store.Script, store.Script) {
	t.Helper()
	b, err := a.importBarSource(`<bar id="directory-a" title="Fixture A" surfaces="card,panel,detail"><script><![CDATA[
		export default {render(){return {card:h("Text",{},"Local card"),panel:h("Text",{},"Local panel"),detail:h("Text",{},"Local detail")};}};
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	j := store.Script{ID: "directory-b", Name: "Fixture B", Kind: "script", Origin: store.OriginUser, Source: `export function meta(){return {name:"Fixture B",menubar:true}}; export function render(){return {title:"Local",big:"7"}}`}
	if err := a.store.SaveScript(j); err != nil {
		t.Fatal(err)
	}
	next := a.store.Settings()
	for _, sc := range a.store.Scripts() {
		next.UpdateComponent(sc, func(c *store.ComponentConfig) {
			c.MenuBar.Visible = sc.ID == b.ID || sc.ID == j.ID
			if sc.ID == b.ID {
				c.MenuBar.Order = 1
				c.Home.Visible = false
			}
			if sc.ID == j.ID {
				c.MenuBar.Order = 2
				c.Home.Visible = false
			}
		})
	}
	if !a.commitSurfaceSettings(next) {
		t.Fatal("fixture settings")
	}
	a.editorSearch = "Fixture"
	return b, j
}

func TestComponentDirectoryActionsAndMixedMenuOrder(t *testing.T) {
	for _, skin := range []string{skinDefault, skinMac9} {
		t.Run(map[string]string{skinDefault: "paper", skinMac9: "mac9"}[skin], func(t *testing.T) {
			a := newTestApp(t)
			setSkin(skin)
			t.Cleanup(func() { setSkin(skinDefault) })
			b, j := directoryFixtures(t, a)
			a.router.Push("/edit")
			tt := ui.NewTester(a.view, 1240, 840)
			settle(tt)
			absent(t, tt, "投放矩阵")
			click(t, tt, j.Name)
			label := func(key string) string {
				if key == "master" {
					return tr("切换组件启用状态")
				}
				out, _ := stageOutletFor(key)
				return fmt.Sprintf(tr("显示位置：%s"), tr(out.label))
			}
			click(t, tt, label("master"))
			for _, x := range []struct {
				key  string
				want bool
			}{{"home", true}, {"menubar", false}, {"desktop", true}, {"dock", true}, {"menubar", true}} {
				click(t, tt, label(x.key))
				if got := a.componentSurfaceOn(j, x.key); got != x.want {
					t.Fatalf("%s saved %v, want %v", x.key, got, x.want)
				}
				if a.componentSurfaceOn(j, "master") {
					t.Fatal("changing an outlet re-enabled the component")
				}
				if a.router.Path() != componentEditorURL(j.ID, "") {
					t.Fatal("toggling an outlet unexpectedly navigated")
				}
			}
			cfg := a.store.Settings().Config(j)
			if cfg.Enabled || !cfg.Home.Visible || !cfg.MenuBar.Visible || cfg.Desktop == nil || !cfg.Desktop.Visible || cfg.Dock.Slot != "left" {
				t.Fatalf("independently saved %#v", cfg)
			}
			// Migrated installations may use several edges and a shortcut.
			// Dock Off clears just those edges; Dock On picks the documented left edge.
			pl := a.set.Placement(j.ID, false)
			pl.RightSidebar, pl.BottomBar, pl.Shortcut = true, true, true
			a.setBarPlacement(j.ID, pl)
			a.bump()
			settle(tt)
			click(t, tt, label("dock"))
			pl = a.set.Placement(j.ID, false)
			if pl.LeftSidebar || pl.RightSidebar || pl.BottomBar || !pl.Shortcut || pl.Enabled {
				t.Fatalf("Dock off damaged another choice: %+v", pl)
			}
			click(t, tt, label("dock"))
			a.router.Back()
			settle(tt)
			click(t, tt, b.Name)
			for _, key := range []string{"master", "menubar", "menubar"} {
				click(t, tt, label(key))
			}
			if a.componentSurfaceOn(b, "master") || !a.componentSurfaceOn(b, "menubar") {
				t.Fatal("paused .bar placement implicitly re-enabled master")
			}
			ordered := a.orderedMenuComponents()
			if len(ordered) != 2 {
				t.Fatalf("menu = %v", ordered)
			}
			a.router.Back()
			settle(tt)
			second := ordered[1]
			click(t, tt, second.Name)
			stageClick(t, tt, "menubar")
			click(t, tt, fmt.Sprintf(tr("上移菜单项：%s"), second.Name))
			now := a.orderedMenuComponents()
			if ids := a.store.Settings().MenuIDs(); !slices.Equal(ids, []string{now[0].ID, now[1].ID}) {
				t.Fatalf("persisted menu order %v does not match the inspector", ids)
			}
			if now[0].ID != second.ID || now[1].ID == second.ID || a.store.Settings().Config(second).MenuBar.Order != 1 {
				t.Fatalf("reordered = %s, %s", now[0].ID, now[1].ID)
			}
			a.router.Back()
			settle(tt)
			click(t, tt, b.Name)
			stageClick(t, tt, "home")
			if a.router.Location() != componentEditorURL(b.ID, "home") || a.draft.ID != b.ID {
				t.Fatalf("stage location=%q draft=%q", a.router.Location(), a.draft.ID)
			}
			tt.Key(ui.Cmd, ui.Key2)
			settle(tt)
			if a.router.Query("surface") != "source" {
				t.Fatalf("source shortcut: %s", a.router.Location())
			}
			tt.Key(ui.Cmd, ui.Key1)
			settle(tt)
			if a.router.Query("surface") != "home" {
				t.Fatalf("configuration shortcut lost viewport: %s", a.router.Location())
			}
			a.router.Back()
			settle(tt)
			if a.router.Location() != "/edit" || a.editorSearch != "Fixture" {
				t.Fatalf("Back lost directory/filter: %s %q", a.router.Location(), a.editorSearch)
			}
			click(t, tt, j.Name)
			if a.router.Path() != componentEditorURL(j.ID, "") || a.draft.ID != j.ID {
				t.Fatalf("row nav %s, draft %q", a.router.Path(), a.draft.ID)
			}
		})
	}
}

func TestComponentDirectoryLegacyLinksAndMobileRestoration(t *testing.T) {
	caps.SetOS(caps.Android)
	t.Cleanup(func() { caps.SetOS("") })
	a := newTestApp(t)
	b, _ := directoryFixtures(t, a)
	restricted := store.Script{ID: "quick-tool", Kind: store.KindBar, Source: menuOnlySource}
	if a.supported(restricted) || a.componentSurfaceReason(restricted, "panel") != tr("此设备不支持") {
		t.Fatal("advertised a mobile preview the runtime cannot start")
	}
	if why := a.componentSurfaceReason(b, "panel"); why != "" {
		t.Fatalf("supported app-side panel blocked on Android: %s", why)
	}

	a.router.Push("/edit")
	a.router.Push("/bar")
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if a.router.Location() != "/edit" {
		t.Fatalf("alias %q", a.router.Location())
	}
	requireText(t, tt, b.Name)
	absent(t, tt, "投放矩阵", tr("菜单管理"))
	a.router.Push("/edit?view=matrix")
	settle(tt)
	if a.router.Location() != "/edit" {
		t.Fatalf("legacy bookmark %s", a.router.Location())
	}
	// Restore preserves the directory and selected component viewport.
	restored := newTestApp(t)
	restored.restoreAppState(a.encodeAppState())
	if restored.router.Location() != "/edit" {
		t.Fatalf("restored directory %q", restored.router.Location())
	}
	a.router.Push("/bar/" + b.ID)
	settle(tt)
	if a.router.Location() != componentEditorURL(b.ID, "panel") || a.draft.ID != b.ID {
		t.Fatalf("detail alias %s draft=%s", a.router.Location(), a.draft.ID)
	}
	restored.restoreAppState(a.encodeAppState())
	if restored.router.Location() != componentEditorURL(b.ID, "panel") {
		t.Fatalf("restored deep link %s", restored.router.Location())
	}
	a.router.Back()
	settle(tt)
	if a.router.Location() != "/edit" {
		t.Fatalf("alias added ghost history: %s", a.router.Location())
	}
	a.router.Push("/bar/" + b.ID + "?surface=detail")
	settle(tt)
	if a.router.Query("surface") != "detail" {
		t.Fatalf("alias dropped explicit viewport: %s", a.router.Location())
	}
	a.router.Push("/edit/does-not-exist?surface=home")
	settle(tt)
	requireText(t, tt, tr("找不到组件"))
	if isValidRestorableRoute("/unrelated?view=matrix") {
		t.Fatal("accepted unknown restoration route")
	}
}

func TestComponentDirectorySearchAndLocales(t *testing.T) {
	a := newTestApp(t)
	directoryFixtures(t, a)
	a.editorSearch = ""
	a.router.Push("/edit")
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if err := tt.Focus(tr("搜索组件…")); err != nil {
		t.Fatal(err)
	}
	focus := tt.Access().Focus
	tt.Type("Fixture")
	settle(tt)
	a.bump()
	settle(tt)
	if tt.Access().Focus == 0 || focus != tt.Access().Focus || a.editorSearch != "Fixture" {
		t.Fatal("typing or redraw lost search focus/text")
	}
	a.router.Push("/edit")
	settle(tt)
	for _, l := range []string{langZH, langEN, langJA, langRU} {
		t.Run(l, func(t *testing.T) {
			setLang(l)
			a.bump()
			settle(tt)
			if _, ok := tt.AccessNamed(tr("搜索组件…")); !ok {
				t.Fatal("missing search field")
			}
			absent(t, tt, "投放矩阵", "Placement matrix")
			for _, orig := range []string{"菜单栏顺序", "无停靠面板", "上移菜单项：%s"} {
				if l != langZH && tr(orig) == orig {
					t.Fatalf("missing %s: %s", l, orig)
				}
			}
			if l == langEN {
				onlyEnglish(t, tt, "Component directory")
			}
			requireText(t, tt, tr("组件"))
		})
	}
	setLang(langZH)
	t.Cleanup(func() { setLang(langZH) })
}

func TestComponentDirectoryAllKindsAndCapabilityReasons(t *testing.T) {
	a := newTestApp(t)
	b, j := directoryFixtures(t, a)
	a.editorSearch = ""
	table := saveTable(t, a, "directory-table", []string{"Local"}, [][]string{{"1"}})
	card := store.Script{ID: "directory-js-card", Name: "Local card", Source: `export function meta(){return {name:"Local card"}}; export function render(){return {title:"Local",big:"7"}}`}
	if err := a.store.SaveScript(card); err != nil {
		t.Fatal(err)
	}
	pure := store.Script{ID: "directory-pure", Name: "Pure", Source: `export function data(){ return {id:"directory-pure",mode:"data-only",operations:{read:{kind:"source",returns:"any"}}} }`}
	if err := a.store.SaveScript(pure); err != nil {
		t.Fatal(err)
	}
	if decl, _, pureOnly := a.scriptDataCap(pure); decl == nil || !pureOnly {
		t.Fatal("invalid local data-only fixture")
	}
	for _, surface := range []string{"home", "menubar", "desktop", "dock", "panel", "detail"} {
		if reason := a.componentSurfaceReason(pure, surface); reason != tr("纯数据，无视图") {
			t.Fatalf("pure data %s: %q", surface, reason)
		}
	}
	titles := map[string]bool{}
	for _, sc := range a.filteredComponents() {
		titles[sc.ID] = true
	}
	for _, id := range []string{b.ID, j.ID, table.ID, card.ID, pure.ID} {
		if !titles[id] {
			t.Fatalf("missing row %s", id)
		}
	}
	for _, sc := range []store.Script{table, card, pure} {
		for _, col := range []string{"menubar", "dock"} {
			if reason := a.componentSurfaceReason(sc, col); strings.TrimSpace(reason) == "" {
				t.Fatalf("missing %s reason for %s", col, sc.ID)
			}
		}
	}
	for _, sc := range []store.Script{b, j} {
		for _, col := range []string{"master", "home", "menubar", "desktop", "dock", "panel", "detail"} {
			if reason := a.componentSurfaceReason(sc, col); reason != "" {
				t.Fatalf("%s unavailable for %s: %s", col, sc.ID, reason)
			}
		}
	}
	var nav []string
	for _, n := range navItems {
		if n.active("/edit/directory-a") || n.active("/bar/directory-a") {
			nav = append(nav, n.path)
		}
	}
	if !slices.Equal(nav, []string{"/edit"}) {
		t.Fatalf("duplicate component nav: %v", nav)
	}
}

// A real native headless render at three form factors; bounds assertions
// make clipped overlapping controls fail instead of relying on image names.
func TestComponentDirectoryNativeLayouts(t *testing.T) {
	for _, c := range []struct {
		name, skin, theme, lang string
		phone                   bool
		width, height           int
	}{
		{"paper-desktop", skinDefault, themeLight, langZH, false, 1200, 780},
		{"mac9-desktop", skinMac9, themeLight, langEN, false, 1120, 760},
		{"paper-narrow", skinDefault, themeDark, langRU, false, 700, 720},
		{"paper-phone", skinDefault, themeDark, langJA, true, 320, 700},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.phone {
				caps.SetOS(caps.Android)
			} else {
				caps.SetOS(caps.Linux)
			}
			t.Cleanup(func() { caps.SetOS(""); setLang(langZH); setSkin(skinDefault); setThemeMode(themeSystem) })
			a := newTestApp(t)
			b, _ := directoryFixtures(t, a)
			setSkin(c.skin)
			setThemeMode(c.theme)
			setLang(c.lang)
			a.router.Push("/edit")
			tt := ui.NewTester(a.view, float32(c.width), float32(c.height))
			settle(tt)

			if c.width == 700 {
				click(t, tt, tr("新建或导入组件"))
				for _, item := range directoryActions {
					requireText(t, tt, tr(item.label))
				}
				tt.Key(0, ui.KeyEscape)
				settle(tt)
			}
			n, ok := tt.AccessNamed(a.scriptDisplayName(b))
			if !ok || n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > float32(c.width)+1 || n.Bounds.W < 10 || n.Bounds.H < 10 {
				t.Fatalf("card bounds=%v found=%v", n.Bounds, ok)
			}
			if c.phone {
				var baseline float64
				for i, item := range navItems {
					found := false
					for _, n := range tt.Access().Nodes {
						if n.Label != tr(item.label) || n.Role != ui.RoleTab {
							continue
						}
						if n.Bounds.H < 30 {
							t.Fatalf("tab too short: %s %+v", item.path, n.Bounds)
						}
						if i == 0 {
							baseline = n.Bounds.Y
						} else if n.Bounds.Y != baseline {
							t.Fatalf("tab row misaligned: %s %+v", item.path, n.Bounds)
						}
						found = true
						break
					}
					if !found {
						t.Fatalf("missing accessible tab: %s", item.path)
					}
				}
			}
			if os.Getenv("SCRIPTBOARD_SHOTS") != "" {
				savePNG(t, tt, "component-directory-"+c.name)
			}
		})
	}
}
