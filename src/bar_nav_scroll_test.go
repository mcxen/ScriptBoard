package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/barui"
)

// Menubar panels that navigate with $ui.navStack must keep one scroll position
// per page: a sub page opens at its own offset instead of inheriting the list's,
// and going back restores where the list was left.

const navScrollOuterBarXML = `<bar id="nav-scroll-outer" title="Nav Scroll" icon="gauge" refresh="60s" material="popover">
  <script><![CDATA[
    const nav = $ui.createNav("list");
    export default {
      render() {
        const rows = [];
        for (let i = 1; i <= 30; i++) {
          rows.push($ui.navRow({
            key: "row-" + i,
            title: "Row #" + i,
            subtitle: "subtitle " + i,
            value: i + "%",
            onClick: () => nav.push("detail", { id: i })
          }));
        }
        const detailRows = [];
        for (let i = 1; i <= 30; i++) {
          detailRows.push(h("Text", { fontSize: 12 }, "detail line " + i));
        }
        return {
          tray: { title: "N", icon: "lucide:gauge" },
          panel: $ui.navStack(nav, {
            list: () => h("Column", { fillWidth: true, gap: 2 },
              h("Text", { fontSize: 13, fontWeight: 600 }, "Home list"),
              ...rows
            ),
            detail: (params) => ({
              title: "Detail " + (params.id || ""),
              backLabel: "Back",
              body: h("Column", { fillWidth: true, gap: 6 }, ...detailRows)
            })
          })
        };
      }
    };
  ]]></script>
</bar>`

const navScrollInnerBarXML = `<bar id="nav-scroll-inner" title="Nav Scroll Inner" icon="gauge" refresh="60s" material="popover">
  <script><![CDATA[
    const nav = $ui.createNav("list");
    export default {
      render() {
        const rows = [];
        for (let i = 1; i <= 24; i++) {
          rows.push($ui.navRow({
            key: "row-" + i,
            title: "Inner #" + i,
            value: i + "%",
            onClick: () => nav.push("detail", { id: i })
          }));
        }
        const detailRows = [];
        for (let i = 1; i <= 24; i++) {
          detailRows.push(h("Text", { fontSize: 12 }, "inner detail " + i));
        }
        return {
          tray: { title: "I", icon: "lucide:gauge" },
          panel: $ui.navStack(nav, {
            list: () => h("Column", { fillWidth: true, gap: 2 },
              h("Text", { fontSize: 13, fontWeight: 600 }, "Inner home"),
              h("Scroll", { fillWidth: true, maxHeight: 220 },
                h("Column", { fillWidth: true, gap: 2 }, ...rows)
              )
            ),
            detail: () => ({
              title: "Inner detail",
              backLabel: "Back",
              body: h("Scroll", { fillWidth: true, maxHeight: 220 },
                h("Column", { fillWidth: true, gap: 2 }, ...detailRows)
              )
            })
          }, { preferredWidth: 320, preferredHeight: 340, stableSize: true })
        };
      }
    };
  ]]></script>
</bar>`

// navStep settles until the component's re-render after an interaction has
// reached the surface: the JS runtime renders off the main goroutine, so its
// snapshot can land a frame or two later than the click.
func navStep(a *app, tt *ui.Tester) {
	for i := 0; i < 6; i++ {
		time.Sleep(30 * time.Millisecond)
		a.drainHeadlessPosts()
		settle(tt)
	}
}

func TestMenubarDynamicPageHeight(t *testing.T) {
	const source = `<bar id="nav-height" title="Height" icon="gauge" material="popover">
  <script><![CDATA[
    const nav = $ui.createNav("list");
    export default {
      render() {
        return {
          tray: { title: "Height" },
          panel: $ui.navStack(nav, {
            list: () => ({ minHeight: 100, body: h("Button", { onClick: () => nav.push("detail") }, "Expand") }),
            detail: () => ({ maxHeight: 240, body: h("Box", { height: 650 }) })
          }, { dynamicHeight: true, preferredWidth: 320 })
        };
      }
    };
  ]]></script>
</bar>`
	for _, vibrant := range []bool{false, true} {
		host := newTestApp(t)
		host.ensureRev()
		if _, err := host.importBarSource(source); err != nil {
			t.Fatal(err)
		}
		script, _ := host.store.Script("nav-height")
		inst, _, err := host.ensureBarInstance(script)
		if err != nil {
			t.Fatal(err)
		}
		inst.WaitIdle(3 * time.Second)
		view := newBarViewport(inst, 512)
		height := view.height
		view.resize = panelHeightUpdater(height, func(next int) { height = next })
		tt := ui.NewTester(func() {
			host.barFlyoutView(script.ID, view, ui.NewSignal(vibrant))
		}, float32(view.width), float32(height))
		check := func(want int) {
			t.Helper()
			settle(tt)
			tt.Resize(float32(view.width), float32(height))
			settle(tt)
			if height != want {
				t.Fatalf("vibrant=%v, page=%s, height=%d, want %d", vibrant, barui.PanelPageKey(inst.Snapshot()), height, want)
			}
		}
		check(100)
		click(t, tt, "Expand")
		navStep(host, tt)
		check(240)
		scroll := host.scrollState(barFlyoutScrollKey(script.ID, "page:detail"))
		tt.Scroll(ui.Point{X: 160, Y: 140}, 0, 140)
		settle(tt)
		offset := scroll.Y()
		host.bumpBarFor(script.ID)
		check(240)
		if offset <= 0 || scroll.Y() != offset {
			t.Fatalf("scroll offset on refresh: %v -> %v", offset, scroll.Y())
		}
		tt.Key(0, ui.KeyEscape)
		navStep(host, tt)
		check(100)
	}
}

func TestMenubarNavPagesKeepTheirOwnScroll(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	if _, err := a.importBarSource(navScrollOuterBarXML); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	sc, _ := a.store.Script("nav-scroll-outer")
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatalf("ensureBarInstance: %v", err)
	}
	inst.WaitIdle(3 * time.Second)

	tt := ui.NewTester(func() {
		a.barFlyoutView("nav-scroll-outer", barViewport{width: 320, height: 400}, nil)
	}, 320, 400)
	settle(tt)

	listKey := barFlyoutScrollKey("nav-scroll-outer", barui.PanelPageKey(inst.Snapshot()))
	list := a.scrollState(listKey)
	if listKey != "barui:nav-scroll-outer:flyout:page:list:panel" {
		t.Fatalf("root page key: got %q", listKey)
	}
	if list.MaxY() <= 0 {
		t.Fatalf("expected the list page to overflow the flyout, maxY=%v", list.MaxY())
	}

	// Put Row #15 well inside the viewport before trying to open it. The old
	// offset left its hit target at the very bottom edge on some render sizes.
	tt.Scroll(ui.Point{X: 160, Y: 200}, 0, 500)
	settle(tt)
	listY := list.Y()
	if listY <= 0 {
		t.Fatalf("expected the list page to scroll down, got Y=%v", listY)
	}

	navStep(a, tt)
	a.bumpBarFor("nav-scroll-outer")
	settle(tt)
	if list.Y() != listY {
		t.Fatalf("list scroll moved on a background refresh: got %v, want %v", list.Y(), listY)
	}

	if err := tt.Click("Row #15"); err != nil {
		t.Fatalf("open sub page: %v", err)
	}
	navStep(a, tt)
	a.bumpBarFor("nav-scroll-outer")
	settle(tt)

	subKey := barFlyoutScrollKey("nav-scroll-outer", barui.PanelPageKey(inst.Snapshot()))
	if subKey == listKey {
		t.Fatalf("sub page shares the list page's scroll key %q", subKey)
	}
	sub := a.scrollState(subKey)
	if got := sub.Y(); got != 0 {
		t.Fatalf("sub page should open at its top, got Y=%v (list at %v)", got, list.Y())
	}
	if got := list.Y(); got != listY {
		t.Fatalf("opening a sub page moved the list page: got %v, want %v", got, listY)
	}

	tt.Scroll(ui.Point{X: 160, Y: 200}, 0, 120)
	settle(tt)
	subY := sub.Y()
	if subY <= 0 {
		t.Fatalf("expected the sub page to scroll down, got Y=%v", subY)
	}
	if list.Y() != listY {
		t.Fatalf("scrolling the sub page moved the list page: got %v, want %v", list.Y(), listY)
	}

	// Scroll the sub page back to the top so the back button is reachable.
	tt.Scroll(ui.Point{X: 160, Y: 200}, 0, -300)
	settle(tt)
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("go back: %v", err)
	}
	navStep(a, tt)
	a.bumpBarFor("nav-scroll-outer")
	settle(tt)

	if got := list.Y(); got != listY {
		t.Fatalf("going back did not restore the list page: got %v, want %v", got, listY)
	}
	if got := sub.Y(); got != 0 {
		t.Fatalf("the sub page kept its own offset instead of following the scroll back: got %v", got)
	}
}

func TestMenubarStablePanelScopesInnerScrollPerPage(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	if _, err := a.importBarSource(navScrollInnerBarXML); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	sc, _ := a.store.Script("nav-scroll-inner")
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatalf("ensureBarInstance: %v", err)
	}
	inst.WaitIdle(3 * time.Second)

	tt := ui.NewTester(func() {
		a.barFlyoutView("nav-scroll-inner", barViewport{width: 320, height: 340, stable: true}, nil)
	}, 320, 340)
	settle(tt)

	listPage := barui.PanelPageKey(inst.Snapshot())
	list := a.scrollState("barui:nav-scroll-inner:flyout:" + listPage + ":scroll:1")
	if list.MaxY() <= 0 {
		t.Fatalf("expected the inner list to overflow, maxY=%v", list.MaxY())
	}
	tt.Scroll(ui.Point{X: 160, Y: 220}, 0, 160)
	settle(tt)
	listY := list.Y()
	if listY <= 0 {
		t.Fatalf("expected the inner list to scroll, got Y=%v", listY)
	}

	if err := tt.Click("Inner #10"); err != nil {
		t.Fatalf("open sub page: %v", err)
	}
	navStep(a, tt)
	a.bumpBarFor("nav-scroll-inner")
	settle(tt)

	subPage := barui.PanelPageKey(inst.Snapshot())
	if subPage == listPage {
		t.Fatalf("sub page kept the list page key %q", subPage)
	}
	sub := a.scrollState("barui:nav-scroll-inner:flyout:" + subPage + ":scroll:1")
	if sub == list {
		t.Fatalf("sub page reuses the list page's inner scroll state")
	}
	if got := sub.Y(); got != 0 {
		t.Fatalf("sub page inner scroll should start at the top, got %v", got)
	}
	if got := list.Y(); got != listY {
		t.Fatalf("sub page open moved the inner list: got %v, want %v", got, listY)
	}
}
