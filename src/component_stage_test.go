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

func requireStageSelection(t *testing.T, tt *ui.Tester, key string) {
	t.Helper()
	o, _ := stageOutletFor(key)
	name := fmt.Sprintf(tr("预览：%s"), tr(o.label))
	if key == "menubar" || key == "desktop" {
		name = fmt.Sprintf(tr("位置设置：%s"), tr(o.label))
	}
	if tab, ok := tt.AccessNamed(name); !ok || !tab.Checked || tab.Offscreen {
		t.Fatalf("expected selected preview %q, got %+v", name, tab)
	}
}

func stageClick(t *testing.T, tt *ui.Tester, key string) {
	t.Helper()
	o, _ := stageOutletFor(key)
	if key == "menubar" || key == "desktop" {
		if _, ok := tt.AccessNamed(fmt.Sprintf(tr("位置设置：%s"), tr(o.label))); ok {
			click(t, tt, fmt.Sprintf(tr("位置设置：%s"), tr(o.label)))
			return
		}
	}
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
		{"panel", "Panel sample 0"}, {"menubar", "Tray sample"}, {"desktop", "Panel sample 0"}, {"detail", "Detail sample 0"}, {"home", "Home sample 0"},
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
	for _, key := range []string{"home", "menubar", "desktop"} {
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
	for _, key := range []string{"menubar", "desktop", "detail", "panel", "home"} {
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
			requireStageSelection(t, tt, "home")
			absent(t, tt, tr("组件参数"))
			requireText(t, tt, tr("数据源与权限"))
			absent(t, tt, tr("窗口材质"))
			if scn.lang == langEN {
				onlyEnglish(t, tt, "stage table")
			}
			absent(t, tt, fmt.Sprintf(tr("预览：%s"), tr("菜单栏")), tr("应用内面板"))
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
	a.scrollState("stage:"+sc.ID+":false").ScrollTo(0, 0)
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

func TestSBADetailFitZoomAndResize(t *testing.T) {
	absf := func(v float32) float32 { return max(v, -v) }
	a := newTestApp(t)
	sc := installPreviewExample(t, a, rhythmContents(t))
	before := a.componentConfig(sc)
	tt := ui.NewTester(a.view, 1280, 900)
	a.router.Push(componentEditorURL(sc.ID, "detail"))
	settle(tt)
	inst := a.barInsts[sc.ID]
	if inst == nil || !inst.WaitIdle(2*time.Second) {
		t.Fatal("missing rhythm instance")
	}
	settle(tt)
	bounds := func(label string) ui.Rect {
		t.Helper()
		n, ok := tt.AccessNamed(tr(label))
		if !ok || n.Bounds.W <= 0 || n.Bounds.H <= 0 {
			t.Fatalf("missing %q", label)
		}
		return n.Bounds
	}
	checkFit := func() ui.Rect {
		t.Helper()
		frame, page := bounds("组件预览窗口"), bounds("详情预览")
		if page.W > frame.W || page.H > frame.H || absf(page.W/page.H-1120.0/760) > .01 ||
			absf(page.Center().X-frame.Center().X) > 1 || absf(page.Center().Y-(frame.Center().Y-18)) > 1 {
			t.Fatalf("expected centered, proportional detail: frame %v page %v", frame, page)
		}
		if a.stage.detailPan.MaxX() > 1 || a.stage.detailPan.MaxY() > 1 {
			t.Fatal("fitted detail overflows its preview")
		}
		requireText(t, tt, "数据概览")
		requireText(t, tt, "节律统计")
		return page
	}
	first := checkFit()
	absent(t, tt, "组件工作台", "实时预览：详情", "详情布局", "没有声明额外的数据源或权限。")
	requireStageSelection(t, tt, "detail")
	// Hit test an actual tab inside the scaled, interactive component.
	click(t, tt, "月历")
	waitForText(t, tt, "本月节律")
	frame := bounds("组件预览窗口")
	grip := ui.Point{X: frame.X + frame.W + 9, Y: frame.Center().Y}
	to := ui.Point{X: grip.X + 66, Y: grip.Y}
	tt.Press(grip, 0)
	tt.MoveTo(to)
	tt.Release(to)
	settle(tt)
	if page := checkFit(); page.W < first.W+60 {
		t.Fatalf("divider didn't widen the preview: %v -> %v", first, page)
	}
	click(t, tt, tr("缩小预览"))
	if bounds("详情预览").W >= first.W {
		t.Fatal("zoom out didn't reduce the page")
	}
	click(t, tt, tr("放大预览"))
	click(t, tt, tr("实际大小"))
	requireText(t, tt, "100%")
	tt.Scroll(frame.Center(), 120, 0)
	settle(tt)
	if a.stage.detailPan.X() <= 0 || a.stage.detailPan.MaxY() <= 0 {
		t.Fatalf("native detail cannot pan inside the frame: x=%.1f, range=(%.1f, %.1f)", a.stage.detailPan.X(), a.stage.detailPan.MaxX(), a.stage.detailPan.MaxY())
	}
	click(t, tt, tr("按预览框宽度重新布局"))
	requireText(t, tt, "目录")
	if stretched := bounds("详情预览"); stretched.H < frame.H-65 || a.stage.detailPan.X() > 1 {
		t.Fatalf("detail did not reflow to fit the frame: %v", stretched)
	}
	click(t, tt, tr("完整显示详情页"))
	tt.ClickAt(to)
	tt.ClickCount(to, 2)
	settle(tt)
	if page := checkFit(); absf(page.W-first.W) > 1 {
		t.Fatalf("double click didn't restore original fit: %v -> %v", first, page)
	}
	tt.Resize(1440, 620)
	settle(tt)
	checkFit()
	tt.Resize(390, 844)
	settle(tt)
	checkFit()
	requireText(t, tt, "本月节律")
	if a.barInsts[sc.ID] != inst || a.barDraftInst != nil || !reflect.DeepEqual(a.componentConfig(sc), before) {
		t.Fatal("preview resized the host or replaced the live instance")
	}
}

func TestStageShowsDistinctFormatsAndSeparatePlacementControls(t *testing.T) {
	a := newTestApp(t)
	sc := stageFixture(t, a)
	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push(componentEditorURL(sc.ID, "home"))
	settle(tt)
	for _, title := range []string{tr("首页卡片"), tr("应用内面板"), tr("详情")} {
		requireText(t, tt, title)
	}
	absent(t, tt, "预览：菜单栏", "预览：桌面悬浮窗")
	before := a.componentConfig(sc)
	click(t, tt, "位置设置：桌面悬浮窗")
	requireText(t, tt, "窗口材质")
	click(t, tt, "位置设置：菜单栏")
	requireText(t, tt, "点击菜单栏图标")
	if !reflect.DeepEqual(before, a.componentConfig(sc)) {
		t.Fatal("opening placement settings changed visibility")
	}

	panelOnly, err := a.importBarSource(`<bar id="only-panel" title="Single" surfaces="panel"><script><![CDATA[export default {render(){return {panel:h("Text",{},"Single view")}}}]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	a.router.Push(componentEditorURL(panelOnly.ID, ""))
	settle(tt)
	requireStageSelection(t, tt, "panel")
	requireText(t, tt, "Single view")
	absent(t, tt, tr("首页卡片"), tr("详情"), "预览：首页卡片", "预览：详情")
}

func TestCreatorVisualDraftRunsInPlace(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1280, 840)
	a.router.Push("/edit")
	settle(tt)
	count := a.store.ScriptCount()
	click(t, tt, "新建组件")
	click(t, tt, "霓虹进度条")
	id := a.draft.ID
	requireText(t, tt, "进度条目")
	requireStageSelection(t, tt, "home")
	if _, ok := tt.AccessNamed("组件预览窗口"); !ok {
		t.Fatal("visual editor has no live preview")
	}
	if err := tt.Focus("主数值"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	for _, char := range "83%" {
		tt.Type(string(char))
		settle(tt)
		if !tt.Focused("主数值") {
			t.Fatal("editing the draft lost focus")
		}
	}
	if a.visual.cfg.Big != "83%" || !strings.Contains(a.draft.Source, "83%") {
		t.Fatalf("value not written to draft: %q", a.visual.cfg.Big)
	}
	requireText(t, tt, "83%")
	savePNG(t, tt, "visual-live")
	stageClick(t, tt, "detail")
	requireStageSelection(t, tt, "detail")
	requireText(t, tt, "进度条目")
	click(t, tt, "原地转换")
	click(t, tt, tr("转为 ")+templateLabel("progressRing"))
	requireText(t, tt, "圆环条目")
	if a.visual.cfg.Big != "83%" || a.store.ScriptCount() != count || a.draft.ID != id {
		t.Fatal("switching effects or type persisted or replaced the draft")
	}
	click(t, tt, "源码")
	requireText(t, tt, "组件源码")
	click(t, tt, "运行")
	requireStageSelection(t, tt, "detail")
	if a.store.ScriptCount() != count {
		t.Fatal("Run saved the draft")
	}
	click(t, tt, "保存")
	if sc, ok := a.store.Script(id); !ok || sc.Source != a.draft.Source {
		t.Fatal("edited template was not saved")
	}
}

func TestEditorToolbarAtNarrowWidths(t *testing.T) {
	a := newTestApp(t, "fx")
	t.Cleanup(func() { setLang(langZH) })
	setLang(langRU)
	a.router.Push(componentEditorURL("fx", "source"))
	tt := ui.NewTester(a.view, 720, 720)
	for _, width := range []float32{720, 960, 390, 320} {
		tt.Resize(width, 720)
		settle(tt)
		for _, name := range []string{"配置", "可视化", "源码", "保存"} {
			node, ok := tt.AccessNamed(tr(name))
			if !ok || node.Offscreen || node.Bounds.X < 0 || node.Bounds.X+node.Bounds.W > width+1 || node.Bounds.W < 16 {
				t.Errorf("clipped %s at %v: %v", name, width, node.Bounds)
			}
		}
		if width >= compactWidth {
			back, ok := tt.AccessNamed("Back")
			mode, _ := tt.AccessNamed(tr("配置"))
			if ok && back.Bounds.Y+back.Bounds.H > mode.Bounds.Y && back.Bounds.X+back.Bounds.W > mode.Bounds.X {
				t.Errorf("mode overlaps Back at %v: %v %v", width, back.Bounds, mode.Bounds)
			}
		}
		savePNG(t, tt, fmt.Sprintf("editor-narrow-%.0f", width))
	}
}

func TestEditorEnhancementsSourceSplitRevertSwitcherAndDisabledPreview(t *testing.T) {
	a := newTestApp(t, "fx")
	other := store.Script{
		ID:     "other-js",
		Name:   "Other JS",
		Origin: store.OriginUser,
		Source: `export function meta(){return {name:"Other JS",icon:"activity"}};export function render(){return {title:"Other Title",big:"42",sub:"ok"}}`,
	}
	if err := a.store.SaveScript(other); err != nil {
		t.Fatal(err)
	}
	savedFX, _ := a.store.Script("fx")
	tt := ui.NewTester(a.view, 1280, 900)
	a.router.Push(componentEditorURL("other-js", "source"))
	settle(tt)

	// 1. Source mode on wide desktop shows live split preview alongside code editor.
	requireText(t, tt, "组件源码")
	requireText(t, tt, "Other Title")
	click(t, tt, "收起预览")
	absent(t, tt, "组件预览窗口")
	click(t, tt, "分栏预览")
	requireText(t, tt, "组件预览窗口")

	// 2. Edit source, run in place with Cmd+Enter (stays on source), then verify dirty badge + revert button.
	if err := tt.Focus(tr("组件源码")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	edited := strings.Replace(other.Source, "Other Title", "Live Split Title", 1)
	tt.Type(edited)
	tt.Key(ui.Cmd, ui.KeyEnter)
	settle(tt)
	requireText(t, tt, "组件源码")
	requireText(t, tt, "Live Split Title")
	requireText(t, tt, "未保存")

	// 3. Component switcher guards unsaved edits; cancel keeps edits, confirm switches.
	click(t, tt, "Other JS")
	click(t, tt, a.scriptDisplayName(savedFX))
	requireText(t, tt, "切换前未保存")
	click(t, tt, "取消")
	if a.draft.ID != "other-js" || a.draft.Source != edited {
		t.Fatal("canceling switch lost unsaved edits")
	}

	// 4. Revert restores saved source and clears dirty state.
	click(t, tt, "放弃修改")
	requireText(t, tt, "放弃未保存修改")
	click(t, tt, "放弃修改")
	if a.draft.Source != other.Source || a.draftDirty() {
		t.Fatal("revert did not restore saved source")
	}

	// 5. Cmd+S persists edits while remaining in source mode.
	if err := tt.Focus(tr("组件源码")); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	tt.Type(edited)
	tt.Key(ui.Cmd, ui.KeyS)
	settle(tt)
	if got, _ := a.store.Script("other-js"); got.Source != edited {
		t.Fatal("Cmd+S did not save draft")
	}

	// 6. Disabled component keeps preview visible with quick-enable button.
	click(t, tt, "配置")
	click(t, tt, "切换组件启用状态")
	requireText(t, tt, "组件已停用，启用后才会出现在设定的位置。")
	requireText(t, tt, "Live Split Title")
	click(t, tt, "立即启用")
	if !a.componentConfig(other).Enabled {
		t.Fatal("quick enable button did not re-enable component")
	}

	// 7. Lucide icon search inside popover.
	click(t, tt, "可视化")
	click(t, tt, "更换图标")
	if err := tt.Focus(tr("搜索 Lucide 图标")); err != nil {
		t.Fatal(err)
	}
	tt.Type("coins")
	settle(tt)
	click(t, tt, "金币")
	if !strings.Contains(a.draft.Source, `"coins"`) && !strings.Contains(a.draft.Source, `'coins'`) {
		t.Fatalf("expected Lucide icon search to apply coins, got %s", a.draft.Source)
	}
}
