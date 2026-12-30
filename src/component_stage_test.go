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
	view, ok := tt.AccessNamed(tr("组件预览窗口"))
	ins, ok2 := tt.AccessNamed(tr("显示位置设置"))
	if !ok || !ok2 || view.Bounds.W < 400 || ins.Bounds.W < 300 || ins.Bounds.X < view.Bounds.X+view.Bounds.W || ins.Bounds.Y > view.Bounds.Y {
		t.Fatalf("wide inspector must sit to the right of the live preview: preview=%v inspector=%v", view.Bounds, ins.Bounds)
	}
	target := fmt.Sprintf(tr("预览：%s"), tr("详情"))
	if err := tt.Focus(target); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if a.router.Query("surface") != "detail" || !tt.Focused(target) {
		t.Fatal("keyboard activation lost the selected surface/focus")
	}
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

func TestUnifiedStageHomeCardFollowsHostGrid(t *testing.T) {
	t.Cleanup(func() { setLang(langZH); setSkin(skinDefault); setThemeMode(themeSystem) })
	for _, width := range []int{390, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := newTestApp(t)
			setLang(langEN)
			setSkin(skinMac9) // Native segments expose both sizes for real pointer clicks.
			sc := stageFixture(t, a)
			tt := ui.NewTester(a.view, float32(width), 1040)
			a.router.Push(componentEditorURL(sc.ID, "home"))
			settle(tt)
			box := func() float32 {
				t.Helper()
				card, ok := tt.AccessNamed(tr("首页卡片预览"))
				frame, ok2 := tt.AccessNamed(tr("组件预览窗口"))
				if !ok || !ok2 || card.Bounds.W < 10 || card.Bounds.W > frame.Bounds.W {
					t.Fatalf("outside Home viewport: card=%v, viewport=%v", card.Bounds, frame.Bounds)
				}
				return card.Bounds.W
			}
			click(t, tt, tr("小"))
			small := box()
			if width == 1280 {
				want := stageHomeCardWidth(a.contentWidthFor("/"), a.boxOf(sc.ID).Span, false, a.gridGap())
				if small < want-1 || small > want+1 {
					t.Fatalf("split preview changed the Home column width: got %.1f, want %.1f", small, want)
				}
			}
			click(t, tt, tr("宽"))
			wide := box()
			if wide <= small*1.8 || a.boxOf(sc.ID).Span != gridCols {
				t.Fatalf("choosing Wide did not resize the real preview (Small %.1f, Wide %.1f, box %+v)", small, wide, a.boxOf(sc.ID))
			}
			requireText(t, tt, "Home sample 0")
		})
	}
}

func TestSBAWorkspaceResponsivePreviewAndSettings(t *testing.T) {
	a := newTestApp(t)
	sc, ok := a.store.Script(boardStatusID)
	if !ok || sc.SBAPackage == "" {
		t.Fatal("missing bundled SBA")
	}
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)
	if inst := a.barInsts[sc.ID]; inst == nil || !inst.WaitIdle(2*time.Second) {
		t.Fatal("status panel did not start")
	}
	settle(tt)
	bounds := func(name string) ui.Rect {
		t.Helper()
		node, ok := tt.AccessNamed(tr(name))
		if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
			t.Fatalf("missing or clipped %s: %+v", name, node.Bounds)
		}
		return node.Bounds
	}
	checkSplit := func() {
		t.Helper()
		preview, settings := bounds("组件预览窗口"), bounds("显示位置设置")
		if preview.W < 350 || preview.H < 300 || settings.X < preview.X+preview.W || settings.Y > preview.Y || settings.X+settings.W > 1280 {
			t.Fatalf("split preview %v settings %v", preview, settings)
		}
	}
	checkSplit()
	savePNG(t, tt, "sba-workspace")
	// Ensure a scrollable form even with a short list of declared permissions.
	tt.Resize(1280, 620)
	settle(tt)
	checkSplit()
	first := a.barInsts[sc.ID]
	frame := bounds("组件预览窗口")
	click(t, tt, tr("数据源与权限"))
	if got := bounds("组件预览窗口"); got != frame || a.scrollState("stage:"+sc.ID+":false").Y() <= 0 {
		t.Fatalf("expected only the settings to scroll: %v -> %v, offset=%v", frame, got, a.scrollState("stage:"+sc.ID+":false").Y())
	}
	requireText(t, tt, tr("导出安装时的原包 (.sba)"))
	tt.Resize(960, 720)
	settle(tt)
	medium, form := bounds("组件预览窗口"), bounds("显示位置设置")
	if medium.W < 300 || form.X < medium.X+medium.W || form.X+form.W > 960 {
		t.Fatalf("medium preview %v settings %v", medium, form)
	}
	tt.Resize(700, 800)
	settle(tt)
	a.scrollState("stage:"+sc.ID+":false").ScrollTo(0, 0)
	settle(tt)
	preview, settings := bounds("组件预览窗口"), bounds("显示位置设置")
	if settings.Y < preview.Y+preview.H-1 || preview.X+preview.W > 700 {
		t.Fatalf("narrow preview %v settings %v", preview, settings)
	}
	tt.Resize(1280, 800)
	settle(tt)
	checkSplit()
	if a.barInsts[sc.ID] != first || a.barDraftInst != nil {
		t.Fatal("resizing forked the active preview")
	}
}
