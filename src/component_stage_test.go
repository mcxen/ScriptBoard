package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

const stageFixtureXML = `<bar id="stage-sample" title="Stage sample" surfaces="card,panel,detail"><inputs><input name="label" type="string" label="Office label" default="North"/></inputs><script><![CDATA[
let count=0;
export default {render(){return {
	tray:{title:"Tray sample",menu:[{label:"Tray action"}]},
	card:h("Text",{},"Home sample "+count),
	panel:h("Column",{},h("Text",{},"Panel sample "+count),h("Button",{onClick:()=>{count++;$metrix.invalidate()}},"Add sample")),
	detail:h("Column",{},h("Text",{},"Detail sample "+count))
}}}
]]></script></bar>`

func stageClick(t *testing.T, tt *ui.Tester, key string) {
	t.Helper()
	o, _ := stageOutletFor(key)
	click(t, tt, fmt.Sprintf(tr("预览：%s"), tr(o.label)))
}
func stageFixture(t *testing.T, a *app) store.Script {
	t.Helper()
	sc, err := a.importBarSource(stageFixtureXML)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func TestUnifiedStageLiveOutputsAndVisibility(t *testing.T) {
	a := newTestApp(t)
	sc := stageFixture(t, a)
	tt := ui.NewTester(a.view, 1280, 930)
	a.router.Push("/edit")
	a.router.Push(componentEditorURL(sc.ID, "home"))
	settle(tt)
	requireText(t, tt, "Home sample 0")
	first := a.barInsts[sc.ID]
	if first == nil {
		t.Fatal("live instance missing")
	}
	first.WaitIdle(time.Second)
	before := a.componentConfig(sc)
	for _, route := range []struct{ surface, want string }{
		{"panel", "Panel sample 0"}, {"menubar", "Tray sample"}, {"desktop", "Panel sample 0"}, {"dock", "Panel sample 0"}, {"detail", "Detail sample 0"}, {"home", "Home sample 0"},
	} {
		stageClick(t, tt, route.surface)
		requireText(t, tt, route.want)
		if got := a.router.Query("surface"); got != route.surface {
			t.Fatalf("selected %s, routed to %q", route.surface, got)
		}
		if a.barInsts[sc.ID] != first || a.barDraftInst != nil {
			t.Fatalf("%s started another runtime", route.surface)
		}
	}
	if !reflect.DeepEqual(a.componentConfig(sc), before) {
		t.Fatal("preview selector changed a stored placement")
	}
	// Toggle choices through the stage itself, with the master paused. Each
	// remains a saved independent preference; selecting none of these
	// switches requires a source save.
	click(t, tt, tr("切换组件启用状态"))
	if a.componentConfig(sc).Enabled {
		t.Fatal("master was not switched off")
	}
	for _, key := range []string{"home", "menubar", "desktop", "dock"} {
		o, _ := stageOutletFor(key)
		prev := a.componentSurfaceOn(sc, key)
		click(t, tt, fmt.Sprintf(tr("显示位置：%s"), tr(o.label)))
		if a.componentSurfaceOn(sc, key) == prev {
			t.Fatalf("%s switch had no effect", key)
		}
		if a.componentConfig(sc).Enabled {
			t.Fatalf("%s re-enabled master", key)
		}
	}
	if a.draftDirty() {
		t.Fatal("immediate properties made the source dirty")
	}
	saved, _ := a.store.Script(sc.ID)
	if saved.Source != stageFixtureXML {
		t.Fatal("a switch rewrote the file")
	}
	click(t, tt, tr("切换组件启用状态"))
	stageClick(t, tt, "desktop")
	savePNG(t, tt, "stage-desktop-paper")
	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("switching tabs polluted Back history: %s", a.router.Location())
	}
}

func TestUnifiedStageSharedJSModelAndIsolatedDraft(t *testing.T) {
	a := newTestApp(t)
	source := `export function meta(){return {name:"Stage JS",icon:"gauge",menubar:true,vars:[{key:"site",type:"text",label:"Site",default:"East"}]}};export function render(ctx){return {title:"Production",big:ctx.vars.site||"East",sub:"One sample",menubar:{title:"Tray JS"}}}`
	sc := store.Script{ID: "stage-js", Name: "Stage JS", Source: source, Origin: store.OriginUser}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1280, 900)
	a.router.Push(componentEditorURL(sc.ID, "home"))
	settle(tt)
	requireText(t, tt, "Production")
	first := a.stageModel(sc, "home", false)
	for _, key := range []string{"menubar", "desktop", "dock", "detail", "panel", "home"} {
		stageClick(t, tt, key)
		live := a.stageModel(sc, key, false)
		if live.Run != first.Run || live.DataKey != first.DataKey {
			t.Fatalf("%s forked source %q -> %q", key, first.DataKey, live.DataKey)
		}
	}
	click(t, tt, tr("源码"))
	if err := tt.Focus(tr("组件源码")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	changed := strings.Replace(source, "Production", "Private draft", 1)
	tt.Type(changed)
	settle(tt)
	if a.draft.Source != changed {
		t.Fatalf("raw source edit lost: %d vs %d", len(a.draft.Source), len(changed))
	}
	click(t, tt, tr("配置"))
	requireText(t, tt, "Private draft")
	place := a.componentSurfaceOn(sc, "home")
	click(t, tt, fmt.Sprintf(tr("显示位置：%s"), tr("首页卡片")))
	if saved, _ := a.store.Script(sc.ID); saved.Source != source || a.componentSurfaceOn(sc, "home") == place || !a.draftDirty() {
		t.Fatal("placement persisted the draft or lost the config")
	}
	if live := a.stageModel(sc, "home", false); live.Run != first.Run || live.Run.res.Title != "Production" {
		t.Fatal("draft replaced live run")
	}
	click(t, tt, tr("源码"))
	click(t, tt, tr("保存"))
	if saved, _ := a.store.Script(sc.ID); saved.Source != changed || a.componentSurfaceOn(sc, "home") == place || a.draftDirty() {
		t.Fatal("save did not keep independent configuration")
	}
}

func TestUnifiedStageCompactTableAndSkinLanguageParity(t *testing.T) {
	t.Cleanup(func() { setLang(langZH); setSkin(skinDefault); setThemeMode(themeSystem); caps.SetPlatform("") })
	for _, scn := range []struct {
		skin, lang string
		width      int
	}{{skinDefault, langEN, 390}, {skinMac9, langJA, 1080}, {skinDefault, langRU, 1280}} {
		t.Run(scn.lang, func(t *testing.T) {
			a := newTestApp(t)
			setSkin(scn.skin)
			setLang(scn.lang)
			local := saveTable(t, a, "stage-table", []string{"Month", "Amount"}, [][]string{{"May", "12"}, {"June", "14"}})
			local.Name = "Monthly"
			if err := a.store.SaveScript(local); err != nil {
				t.Fatal(err)
			}
			tt := ui.NewTester(a.view, float32(scn.width), 820)
			a.router.Push(componentEditorURL("stage-table", "home"))
			settle(tt)
			requireText(t, tt, tr("组件工作台"))
			requireText(t, tt, tr("组件参数"))
			requireText(t, tt, tr("数据源与权限"))
			absent(t, tt, tr("窗口材质"))
			if scn.lang == langEN {
				onlyEnglish(t, tt, "stage table")
			}
			stageClick(t, tt, "menubar")
			requireText(t, tt, tr("此位置不可用"))
			stageClick(t, tt, "detail")
			stageClick(t, tt, "home")
			click(t, tt, tr("表格"))
			requireText(t, tt, tr("名称"))
			if scn.width == 390 {
				requireText(t, tt, fmt.Sprintf(tr("第 %d 行"), 1))
			}
			click(t, tt, tr("配置"))
			savePNG(t, tt, "stage-table-"+scn.lang)
		})
	}
}
