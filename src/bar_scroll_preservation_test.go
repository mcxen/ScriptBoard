package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const testStableScrollBarXML = `<bar id="test-stable-scroll" title="Stable Scroll" icon="gauge" refresh="60s" material="popover">
  <script><![CDATA[
    let rev = 0;
    export default {
      render() {
        const rows = [];
        for (let i = 1; i <= 30; i++) {
          rows.push(h("ListRow", {
            key: "row-" + i,
            title: "Account #" + i,
            subtitle: "rev=" + rev,
            value: (100 - i) + "%"
          }));
        }
        return {
          tray: { title: "R" + rev, icon: "lucide:gauge" },
          panel: h("Column", {
            preferredWidth: 344,
            preferredHeight: 420,
            stableSize: true,
            padding: [10, 14, 14, 14],
            gap: 8
          },
            h("Row", { fillWidth: true, alignItems: "center" },
              h("Text", { fontSize: 13, fontWeight: 600 }, "Quotas · rev " + rev),
              h("Spacer"),
              h("Button", {
                variant: "ghost",
                onClick: () => { rev++; $metrix.invalidate(); }
              }, "Tick")
            ),
            h("Scroll", { fillWidth: true, grow: 1, minHeight: 0 },
              h("Column", { fillWidth: true, gap: 4 }, rows)
            )
          )
        };
      }
    };
  ]]></script>
</bar>`

const testInnerScrollBarXML = `<bar id="test-inner-scroll" title="Inner Scroll" icon="gauge" refresh="60s" material="popover">
  <script><![CDATA[
    let rev = 0;
    export default {
      render() {
        const rows = [];
        for (let i = 1; i <= 30; i++) {
          rows.push(h("ListRow", {
            key: "inner-" + i,
            title: "Service #" + i,
            subtitle: "rev=" + rev,
            value: i + "ms"
          }));
        }
        return {
          tray: { title: "I" + rev, icon: "lucide:gauge" },
          panel: h("Column", {
            preferredWidth: 320,
            preferredHeight: 400,
            fill: true,
            minHeight: 0,
            padding: [10, 14, 14, 14],
            gap: 8
          },
            h("Text", { fontSize: 13, fontWeight: 600 }, "Sticky Header · rev " + rev),
            h("Scroll", { fillWidth: true, grow: 1, minHeight: 0 },
              h("Column", { fillWidth: true, gap: 4 }, rows)
            ),
            h("Text", { fontSize: 11, textColor: "textMuted" }, "Sticky Footer")
          )
        };
      }
    };
  ]]></script>
</bar>`

const testPlainTallBarXML = `<bar id="test-plain-tall" title="Plain Tall" icon="gauge" refresh="60s" material="popover">
  <script><![CDATA[
    let rev = 0;
    export default {
      render() {
        const rows = [];
        for (let i = 1; i <= 30; i++) {
          rows.push(h("ListRow", {
            key: "plain-" + i,
            title: "Episode #" + i,
            subtitle: "rev=" + rev,
            value: "EP" + i
          }));
        }
        return {
          tray: { title: "P" + rev, icon: "lucide:gauge" },
          panel: h("Column", {
            preferredWidth: 320,
            padding: [10, 14, 14, 14],
            gap: 6
          },
            h("Text", { fontSize: 13, fontWeight: 600 }, "Schedule · rev " + rev),
            ...rows
          )
        };
      }
    };
  ]]></script>
</bar>`

func TestMenubarFlyoutScrollPreservedAcrossRefreshes(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	cases := []struct {
		name      string
		xml       string
		id        string
		width     int
		height    int
		stable    bool
		vibrant   bool
		scrollKey string
	}{
		{
			name:      "vibrant_stableSize_with_inner_scroll",
			xml:       testStableScrollBarXML,
			id:        "test-stable-scroll",
			width:     344,
			height:    420,
			stable:    true,
			vibrant:   true,
			scrollKey: "barui:test-stable-scroll:flyout:panel",
		},
		{
			name:      "solid_stableSize_via_RenderPanel",
			xml:       testStableScrollBarXML,
			id:        "test-stable-scroll",
			width:     344,
			height:    420,
			stable:    true,
			vibrant:   false,
			scrollKey: "barui:test-stable-scroll:flyout:panel",
		},
		{
			name:      "vibrant_fill_with_inner_Scroll",
			xml:       testInnerScrollBarXML,
			id:        "test-inner-scroll",
			width:     320,
			height:    400,
			stable:    false,
			vibrant:   true,
			scrollKey: "barui:test-inner-scroll:flyout:scroll:1",
		},
		{
			name:      "vibrant_plain_tall_list_without_Scroll",
			xml:       testPlainTallBarXML,
			id:        "test-plain-tall",
			width:     320,
			height:    400,
			stable:    false,
			vibrant:   true,
			scrollKey: "barui:test-plain-tall:flyout:panel",
		},
		{
			name:      "solid_plain_tall_list_without_Scroll",
			xml:       testPlainTallBarXML,
			id:        "test-plain-tall",
			width:     320,
			height:    400,
			stable:    false,
			vibrant:   false,
			scrollKey: "barui:test-plain-tall:flyout:panel",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t)
			t.Cleanup(a.closeBarInstances)
			a.set.Offline = true
			if _, err := a.importBarSource(tc.xml); err != nil {
				t.Fatalf("importBarSource: %v", err)
			}
			sc, ok := a.store.Script(tc.id)
			if !ok {
				t.Fatalf("script %s missing", tc.id)
			}
			inst, _, err := a.ensureBarInstance(sc)
			if err != nil {
				t.Fatalf("ensureBarInstance: %v", err)
			}
			inst.WaitIdle(3 * time.Second)

			vibSig := ui.NewSignal(tc.vibrant)
			tt := ui.NewTester(func() {
				a.barFlyoutView(tc.id, barViewport{width: tc.width, height: tc.height, stable: tc.stable}, vibSig)
			}, float32(tc.width), float32(tc.height))
			settle(tt)

			// Scroll down in the middle of the panel.
			tt.Scroll(ui.Point{X: float32(tc.width) / 2, Y: float32(tc.height) / 2}, 0, 240)
			settle(tt)

			ss := a.scrollState(tc.scrollKey)
			wantY := ss.Y()
			if wantY <= 0 {
				t.Fatalf("expected flyout to scroll down (key=%s), got Y=%v maxY=%v", tc.scrollKey, wantY, ss.MaxY())
			}

			// 1. Unrelated global app bump (e.g. liveLoop / background script).
			a.bump()
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after app bump: got %v, want %v", got, wantY)
			}

			// 2. Another .bar component updating.
			a.bumpBarFor("some-other-bar")
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after other component bumpBarFor: got %v, want %v", got, wantY)
			}

			// 3. This component's own background update.
			a.bumpBarFor(tc.id)
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after own bumpBarFor: got %v, want %v", got, wantY)
			}

			// 4. Global bar revision bump.
			a.bumpBar()
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after bumpBar: got %v, want %v", got, wantY)
			}

			// 5. Real JS re-render of the component (simulating scheduled data update).
			inst.RefreshRender()
			time.Sleep(30 * time.Millisecond)
			a.drainHeadlessPosts()
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after inst.RefreshRender: got %v, want %v", got, wantY)
			}

			// 6. Theme change (rebuilds even the outer ui.DynamicOn shell).
			setThemeMode(themeDark)
			settle(tt)
			setThemeMode(themeLight)
			settle(tt)
			if got := ss.Y(); got != wantY {
				t.Fatalf("scroll jumped after theme switch: got %v, want %v", got, wantY)
			}
		})
	}
}

func TestBarStageAndDesktopWidgetPreserveScrollAcrossRefreshes(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})

	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Offline = true
	if _, err := a.importBarSource(testStableScrollBarXML); err != nil {
		t.Fatalf("importBarSource: %v", err)
	}
	sc, _ := a.store.Script("test-stable-scroll")
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatalf("ensureBarInstance: %v", err)
	}
	inst.WaitIdle(3 * time.Second)

	// 1. Desktop widget preserves scroll position across bar refreshes.
	ttDesk := ui.NewTester(func() {
		a.desktopWidgetView("test-stable-scroll")
	}, 344, 360)
	settle(ttDesk)

	ttDesk.Scroll(ui.Point{X: 172, Y: 180}, 0, 220)
	settle(ttDesk)

	deskOuter := a.scrollState("desktop:bar:test-stable-scroll")
	deskPanel := a.scrollState("barui:test-stable-scroll:desktop:panel")
	tracked := deskPanel
	if deskOuter.Y() > tracked.Y() {
		tracked = deskOuter
	}
	wantDeskY := tracked.Y()
	if wantDeskY <= 0 {
		t.Fatalf("expected desktop widget to scroll down, got outer=%v panel=%v", deskOuter.Y(), deskPanel.Y())
	}
	a.bump()
	a.bumpBarFor("test-stable-scroll")
	a.bumpBar()
	settle(ttDesk)
	if got := tracked.Y(); got != wantDeskY {
		t.Fatalf("desktop widget scroll jumped after refresh: got %v, want %v", got, wantDeskY)
	}

	// 2. Preview stage (RenderPanel with stableSize) preserves scroll across refreshes.
	ttStage := ui.NewTester(func() {
		ui.Dynamic(func() {
			a.trackBarComponentUI("test-stable-scroll")
			_, th, snap, _ := a.barSnapshotForTheme(sc, barThemeAuto)
			a.barRenderPanel(snap, th, 344, "", "barui:test-stable-scroll:stage", nil)
		})
	}, 344, 420)
	settle(ttStage)

	ttStage.Scroll(ui.Point{X: 172, Y: 210}, 0, 200)
	settle(ttStage)

	stageScroll := a.scrollState("barui:test-stable-scroll:stage:panel")
	wantStageY := stageScroll.Y()
	if wantStageY <= 0 {
		t.Fatalf("expected preview stage to scroll down, got Y=%v maxY=%v", wantStageY, stageScroll.MaxY())
	}
	a.bumpBarFor("test-stable-scroll")
	a.bumpBar()
	settle(ttStage)
	if got := stageScroll.Y(); got != wantStageY {
		t.Fatalf("preview stage scroll jumped after refresh: got %v, want %v", got, wantStageY)
	}
}

func TestRefreshMenuBarDueDoesNotWakeWhenIdle(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	last := map[string]time.Time{}
	now := time.Now()
	if changed := a.refreshMenuBarDue(now, last); changed {
		t.Fatalf("expected refreshMenuBarDue=false with no menu bar scripts, got true (%s)", fmt.Sprint(a.set.MenuIDs()))
	}
}
