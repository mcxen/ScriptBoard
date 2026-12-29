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
func matrixFixtures(t *testing.T, a *app) (store.Script, store.Script) {
	t.Helper()
	b, err := a.importBarSource(`<bar id="matrix-a" title="Matrix A" surfaces="card,panel,detail"><script><![CDATA[
		export default {render(){return {card:h("Text",{},"Local card"),panel:h("Text",{},"Local panel"),detail:h("Text",{},"Local detail")};}};
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	j := store.Script{ID: "matrix-b", Name: "Matrix B", Kind: "script", Origin: store.OriginUser, Source: `export function meta(){return {name:"Matrix B",menubar:true}}; export function render(){return {title:"Local",big:"7"}}`}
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
	a.editorSearch = "Matrix"
	return b, j
}

func TestDirectoryMatrixActionsAndMixedMenuOrder(t *testing.T) {
	for _, skin := range []string{skinDefault, skinMac9} {
		t.Run(map[string]string{skinDefault: "paper", skinMac9: "mac9"}[skin], func(t *testing.T) {
			a := newTestApp(t)
			setSkin(skin)
			t.Cleanup(func() { setSkin(skinDefault) })
			b, j := matrixFixtures(t, a)
			a.router.Push("/edit")
			tt := ui.NewTester(a.view, 1240, 840)
			settle(tt)
			click(t, tt, tr("投放矩阵"))
			if a.router.Location() != componentMatrixURL {
				t.Fatalf("matrix tab: %s", a.router.Location())
			}
			for _, col := range placementColumns {
				requireText(t, tt, tr(col.label))
			}
			label := func(sc store.Script, key string) string {
				for _, col := range placementColumns {
					if col.surface == key {
						return sc.Name + " · " + tr(col.label)
					}
				}
				t.Fatalf("bad column %q", key)
				return ""
			}
			click(t, tt, label(j, "master"))
			for _, x := range []struct {
				key  string
				want bool
			}{{"home", true}, {"menubar", false}, {"desktop", true}, {"dock", true}, {"menubar", true}} {
				click(t, tt, label(j, x.key))
				if got := a.componentSurfaceOn(j, x.key); got != x.want {
					t.Fatalf("%s saved %v, want %v", x.key, got, x.want)
				}
				if a.componentSurfaceOn(j, "master") {
					t.Fatal("changing an outlet re-enabled the component")
				}
				if a.router.Location() != componentMatrixURL {
					t.Fatal("toggling a cell unexpectedly navigated")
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
			click(t, tt, label(j, "dock"))
			pl = a.set.Placement(j.ID, false)
			if pl.LeftSidebar || pl.RightSidebar || pl.BottomBar || !pl.Shortcut || pl.Enabled {
				t.Fatalf("Dock off damaged another choice: %+v", pl)
			}
			click(t, tt, label(j, "dock"))
			for _, key := range []string{"master", "menubar", "menubar"} {
				click(t, tt, label(b, key))
			}
			if a.componentSurfaceOn(b, "master") || !a.componentSurfaceOn(b, "menubar") {
				t.Fatal("paused .bar placement implicitly re-enabled master")
			}
			ordered := a.orderedMenuComponents()
			if len(ordered) != 2 {
				t.Fatalf("menu = %v", ordered)
			}
			second := ordered[1]
			click(t, tt, fmt.Sprintf(tr("上移菜单项：%s"), second.Name))
			now := a.orderedMenuComponents()
			if ids := a.store.Settings().MenuIDs(); !slices.Equal(ids, []string{now[0].ID, now[1].ID}) {
				t.Fatalf("persisted menu order %v does not match matrix", ids)
			}
			if now[0].ID != second.ID || now[1].ID == second.ID || a.store.Settings().Config(second).MenuBar.Order != 1 {
				t.Fatalf("reordered = %s, %s", now[0].ID, now[1].ID)
			}
			// Saved order is used to lay out the matrix, not just a local label.
			firstNode, _ := tt.AccessNamed(now[0].Name)
			secondNode, _ := tt.AccessNamed(now[1].Name)
			if firstNode.Bounds.Y >= secondNode.Bounds.Y {
				t.Fatalf("row positions: %v >= %v", firstNode.Bounds, secondNode.Bounds)
			}
			click(t, tt, fmt.Sprintf(tr("配置%s：%s"), tr("首页"), b.Name))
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
			if a.router.Location() != componentMatrixURL || a.editorSearch != "Matrix" {
				t.Fatalf("Back lost matrix/filter: %s %q", a.router.Location(), a.editorSearch)
			}
			click(t, tt, j.Name)
			if a.router.Path() != componentEditorURL(j.ID, "") || a.draft.ID != j.ID {
				t.Fatalf("row nav %s, draft %q", a.router.Path(), a.draft.ID)
			}
		})
	}
}

func TestDirectoryMatrixLegacyLinksAndMobileRestoration(t *testing.T) {
	caps.SetOS(caps.Android)
	t.Cleanup(func() { caps.SetOS("") })
	a := newTestApp(t)
	b, _ := matrixFixtures(t, a)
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
	if a.router.Location() != componentMatrixURL {
		t.Fatalf("alias %q", a.router.Location())
	}
	requireText(t, tt, tr("手机上可设置总开关和首页；菜单栏、桌面悬浮窗和停靠区仅限电脑。"))
	requireText(t, tt, b.Name+" · "+tr("总开关"))
	absent(t, tt, b.Name+" · "+tr("菜单栏"), b.Name+" · "+tr("桌面"), b.Name+" · "+tr("停靠区"), tr("菜单管理"))
	// Restore preserves the full location, including matrix mode and viewport.
	restored := newTestApp(t)
	restored.restoreAppState(a.encodeAppState())
	if restored.router.Location() != componentMatrixURL {
		t.Fatalf("restored matrix %q", restored.router.Location())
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
	if a.router.Location() != componentMatrixURL {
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

func TestDirectoryMatrixSearchAndLocales(t *testing.T) {
	a := newTestApp(t)
	matrixFixtures(t, a)
	a.editorSearch = ""
	a.router.Push(componentMatrixURL)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	if err := tt.Focus(tr("搜索组件…")); err != nil {
		t.Fatal(err)
	}
	focus := tt.Access().Focus
	tt.Type("Matrix")
	settle(tt)
	a.bump()
	settle(tt)
	if tt.Access().Focus == 0 || focus != tt.Access().Focus || a.editorSearch != "Matrix" {
		t.Fatal("typing or redraw lost search focus/text")
	}
	a.router.Push("/edit")
	settle(tt)
	for _, l := range []string{langZH, langEN, langJA, langRU} {
		t.Run(l, func(t *testing.T) {
			setLang(l)
			a.bump()
			settle(tt)
			click(t, tt, tr("投放矩阵"))
			requireText(t, tt, tr("总开关"))
			for _, orig := range []string{"卡片", "投放矩阵", "总开关", "无停靠面板", "上移菜单项：%s"} {
				if l != langZH && tr(orig) == orig {
					t.Fatalf("missing %s: %s", l, orig)
				}
			}
			if l == langEN {
				onlyEnglish(t, tt, "Placement matrix")
			}
			click(t, tt, tr("卡片"))
			requireText(t, tt, tr("组件"))
		})
	}
	setLang(langZH)
	t.Cleanup(func() { setLang(langZH) })
}

func TestDirectoryMatrixAllKindsAndCapabilityReasons(t *testing.T) {
	a := newTestApp(t)
	b, j := matrixFixtures(t, a)
	table := saveTable(t, a, "matrix-table", []string{"Local"}, [][]string{{"1"}})
	card := store.Script{ID: "matrix-js-card", Name: "Local card", Source: `export function meta(){return {name:"Local card"}}; export function render(){return {title:"Local",big:"7"}}`}
	if err := a.store.SaveScript(card); err != nil {
		t.Fatal(err)
	}
	pure := store.Script{ID: "matrix-pure", Name: "Pure", Source: `export function data(){ return {id:"matrix-pure",mode:"data-only",operations:{read:{kind:"source",returns:"any"}}} }`}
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
		if n.active("/edit/matrix-a") || n.active("/bar/matrix-a") {
			nav = append(nav, n.path)
		}
	}
	if !slices.Equal(nav, []string{"/edit"}) {
		t.Fatalf("duplicate component nav: %v", nav)
	}
}

// A real native headless render at three form factors; bounds assertions
// make clipped overlapping controls fail instead of relying on image names.
func TestDirectoryMatrixNativeLayouts(t *testing.T) {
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
			b, _ := matrixFixtures(t, a)
			a.editorSearch = ""
			setSkin(c.skin)
			setThemeMode(c.theme)
			setLang(c.lang)
			a.router.Push(componentMatrixURL)
			tt := ui.NewTester(a.view, float32(c.width), float32(c.height))
			settle(tt)
			if c.phone {
				b = a.filteredComponents()[0]
			} // mobile rows are not sorted by desktop-only menu rank
			if c.width == 700 {
				click(t, tt, tr("新建或导入组件"))
				for _, item := range directoryActions {
					requireText(t, tt, tr(item.label))
				}
				tt.Key(0, ui.KeyEscape)
				settle(tt)
			}
			for _, col := range placementColumns {
				if c.phone && col.surface != "master" && col.surface != "home" {
					continue
				}
				n, ok := tt.AccessNamed(a.scriptDisplayName(b) + " · " + tr(col.label))
				if !ok || n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > float32(c.width)+1 || n.Bounds.W < 10 || n.Bounds.H < 10 {
					t.Fatalf("%s bounds=%v found=%v", col.surface, n.Bounds, ok)
				}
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
				savePNG(t, tt, "component-matrix-"+c.name)
			}
		})
	}
}
