package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

func TestKubaiVisualPicker(t *testing.T) {
	host := newTestApp(t)
	seedOptionalBuiltin(t, host, "weight")
	tester := ui.NewTester(host.view, 1280, 920)
	host.router.Push("/edit/weight")
	settle(tester)
	click(t, tester, "源码")
	click(t, tester, "可视化")
	click(t, tester, "更换图标")
	click(t, tester, "线性")
	savePNG(t, tester, "kubai-picker")
	if err := tester.Focus("搜索 Kubai 图标"); err != nil {
		t.Fatal(err)
	}
	for _, letter := range "camera" {
		tester.Type(string(letter))
		tester.Frame()
	}
	if host.visual.iconQuery != "camera" {
		t.Fatalf("query %q", host.visual.iconQuery)
	}
	click(t, tester, "双色")
	click(t, tester, "kubai:duotone:camera")
	if !strings.Contains(host.draft.Source, `"kubai:duotone:camera"`) {
		t.Fatal("missing selected icon")
	}
	host.saveDraft()
	script, ok := host.store.Script("weight")
	meta, err := host.metaOf(script)
	if !ok || err != nil || meta.Icon != "kubai:duotone:camera" {
		t.Fatalf("%q %v", meta.Icon, err)
	}
}

func TestKubaiBarHoverAndTray(t *testing.T) {
	host := newTestApp(t)
	script, err := host.importBarSource(`<bar id="kubai-test" title="Kubai" icon="kubai:camera"><script><![CDATA[
	export default {render(){return {
	  tray:{icon:"kubai:camera",title:"Live"},
	  panel:h("Column",{padding:16,gap:12},
	    h("Icon",{name:"kubai:camera",size:36,label:"Camera"}),
	    h("Button",{icon:"kubai:duotone:folder",onClick:()=>{}},"Open"),
	    h("ListRow",{icon:"kubai:color:download",title:"Download",onClick:()=>{}}))
	}}}
	]]></script></bar>`)
	if err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(host.view, 1160, 800)
	host.router.Push("/bar/" + script.ID)
	settle(tester)
	info, ok := tester.AccessNamed("Camera")
	if !ok || info.Bounds.W != 36 || info.Bounds.H != 36 {
		t.Fatal(info)
	}
	if err := tester.Hover("Camera"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Advance(160 * time.Millisecond)
	savePNG(t, tester, "kubai-bar")
	if err := tester.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("Download"); err != nil {
		t.Fatal(err)
	}
	data, template := menuBarIconFor(&engine.MenuBar{Icon: "kubai:camera"})
	if !template || len(data) == 0 || bytes.Equal(data, menuBarIcon()) {
		t.Fatal("missing Kubai tray PNG")
	}
}
