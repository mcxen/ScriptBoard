package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

func TestGenericPagerActionsAndCtxPage(t *testing.T) {
	a := newTestApp(t)
	var copied string
	oldCopy := copyText
	copyText = func(s string) { copied = s }
	defer func() { copyText = oldCopy }()

	sc := store.Script{
		ID: "multi-page-demo", Name: "多页演示", Home: true, Origin: store.OriginUser,
		Source: `export function meta() { return { name: "多页演示", sources: {} }; }
export function render(ctx) {
  const items = ["第一页", "第二页", "第三页"];
  const idx = ((ctx.page || 0) % items.length + items.length) % items.length;
  return {
    title: "多页演示",
    big: items[idx],
    sub: "第 " + (idx + 1) + " 页",
    lines: [],
    chart: null,
    pager: { total: items.length, index: idx, label: items[idx], showProgress: true, drag: true, wrap: true },
    actions: [
      { id: "copy", label: "复制当前", action: "copy:" + items[idx] },
      { id: "jump", label: "跳到末页", style: "primary", action: "page:set:2" }
    ]
  };
}`,
	}
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	// Keep only our demo card on Home so it is cleanly visible and clickable.
	for _, s := range a.store.Scripts() {
		s.Home = s.ID == sc.ID
		_ = a.store.SaveScript(s)
	}

	tt := ui.NewTester(a.view, 1200, 820)
	settle(tt)
	requireText(t, tt, "第一页")
	requireText(t, tt, "1 / 3")
	requireText(t, tt, "复制当前")
	requireText(t, tt, "跳到末页")

	// Click › to step to page 2.
	click(t, tt, "›")
	settle(tt)
	requireText(t, tt, "第二页")
	requireText(t, tt, "2 / 3")

	// Click declarative action "跳到末页" (page:set:2).
	click(t, tt, "跳到末页")
	settle(tt)
	requireText(t, tt, "第三页")
	requireText(t, tt, "3 / 3")

	// Click declarative action "复制当前" (copy:第三页).
	click(t, tt, "复制当前")
	if copied != "第三页" {
		t.Fatalf("copied = %q, want 第三页", copied)
	}
}

func TestBingDeclarativePagerAndActions(t *testing.T) {
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "bing")
	sc, ok := a.store.Script("bing")
	if !ok {
		t.Fatal("missing bing builtin")
	}
	s, err := engine.Compile("bing.js", sc.Source)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal([]any{
		map[string]any{"urlbase": "/th?id=OHR.PicOne", "startdate": "20261201", "copyright": "Alps (© Author)", "copyrightlink": "/search?q=alps"},
		map[string]any{"urlbase": "/th?id=OHR.PicTwo", "startdate": "20261202", "copyright": "Fuji (© Author)", "copyrightlink": "/search?q=fuji"},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := map[string]json.RawMessage{"bing": raw}
	res0, err := s.Run(t.Context(), engine.Input{Lang: "zh", Page: 0, Sources: src})
	if err != nil {
		t.Fatal(err)
	}
	if res0.Pager == nil || res0.Pager.Key != "images" || res0.Pager.Total != 2 || !res0.Pager.ShowProgress || !res0.Pager.Drag || !res0.Pager.Wrap {
		t.Fatalf("bing pager = %+v", res0.Pager)
	}
	if len(res0.Actions) < 3 {
		t.Fatalf("bing actions = %+v, want >=3 declarative actions", res0.Actions)
	}
	res1, err := s.Run(t.Context(), engine.Input{Lang: "zh", Page: 1, Sources: src})
	if err != nil {
		t.Fatal(err)
	}
	if res1.Pager.Index != 1 || res1.Pager.Label == res0.Pager.Label {
		t.Fatalf("bing page 1 = %+v, want distinct label from page 0 (%q)", res1.Pager, res0.Pager.Label)
	}
}
