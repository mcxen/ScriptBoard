package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBarCardPanelAndDetailUseIndependentOutputs(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	source := `<bar id="surface-ui" title="Surface UI"><script><![CDATA[
const h = (type, props, ...children) => ({ type, props: props || {}, children: children.flat() });
export default {
  render() {
    return {
      tray: { title: "Surfaces" },
      panel: h("Text", {}, "Surface Panel Output"),
      card: h("Text", {}, "Surface Card Output"),
      detail: h("Text", {}, "Surface Detail Output")
    };
  }
};
]]></script></bar>`
	sc, err := a.importBarSource(source)
	if err != nil {
		t.Fatal(err)
	}
	a.setComponentHome(sc, true)
	if got := a.componentConfig(sc).Home.Visible; !got {
		t.Fatalf("overview visibility for %s = %v", sc.ID, got)
	}

	tt := ui.NewTester(a.view, 1200, 820)
	a.router.Push("/bar/" + sc.ID)
	settle(tt)
	requireText(t, tt, "Surface Panel Output")
	absent(t, tt, "Surface Card Output", "Surface Detail Output")

	a.router.Push("/")
	settle(tt)
	requireText(t, tt, "Surface Card Output")
	absent(t, tt, "Surface Panel Output", "Surface Detail Output")

	a.router.Push("/full/" + sc.ID)
	settle(tt)
	requireText(t, tt, "Surface Detail Output")
	absent(t, tt, "Surface Panel Output", "Surface Card Output")

	a.router.Push("/edit/" + sc.ID)
	settle(tt)
	requireText(t, tt, "Surface Card Output")
	absent(t, tt, "Surface Panel Output", "Surface Detail Output", "更多位置")
	if strings.Count(strings.Join(tt.Texts(), "\n"), tr("在菜单管理中配置")) != 1 {
		t.Fatalf("expected one placement link, got %v", tt.Texts())
	}
	click(t, tt, tr("在菜单管理中配置"))
	requireText(t, tt, "Surface Panel Output")
}
