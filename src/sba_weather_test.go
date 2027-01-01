package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
)

// Card dimensions are not a request for a tiny detail window. A custom
// detail, on the other hand, may explicitly constrain its own window.
func TestSBAInheritedDetailViewport(t *testing.T) {
	def := sba.Native("sba", "component.js")
	for _, tt := range []struct {
		body   string
		wantW  float32
		custom bool
	}{
		{`{card:h("Adaptive",{preferredWidth:320,maxWidth:320},h("Text",{},"Small"),h("Text",{atWidth:580},"Wide"))}`, barui.DefaultDetailWidth, false},
		{`{panel:h("Column",{preferredWidth:376,preferredHeight:180},h("Text",{},"Panel"))}`, barui.DefaultDetailWidth, false},
		{`{panel:h("Split",{preferredWidth:320},h("Text",{},"A"),h("Text",{},"B"))}`, barui.DefaultSplitDetailWidth, false},
		{`{card:h("Text",{},"Small"), detail:h("Column",{preferredWidth:720},h("Text",{},"Wide"))}`, 720, true},
	} {
		source, err := (sba.Module{ID: "test-viewport", Name: "Viewport", Version: "1", Definition: def}).Source("export default {render(){return " + tt.body + "}}")
		if err != nil {
			t.Fatal(err)
		}
		sp, snap, _, err := bar.CheckRender(source, "en")
		if err != nil {
			t.Fatal(err)
		}
		ds := barui.DetailSizing(snap, sp)
		if ds.Width != tt.wantW || ds.Custom != tt.custom {
			t.Fatalf("wrong detail sizing: %+v", ds)
		}
		if found := snap.SurfacesSummary(sp).Detail.Layout; found != ds.Layout {
			t.Fatalf("inconsistent exported layout: inspector=%q window=%q", found, ds.Layout)
		}
		if snap.Card.Type == "Adaptive" {
			a := newTestApp(t)
			paint := func(width float32, want, absent string) {
				t.Helper()
				v := ui.NewTester(func() {
					a.barRenderDetailNode(snap.Detail, barui.ThemeFor(false, false), "sba:card", width, 640, nil, s.Attr{})
				}, width, 640)
				settle(v)
				requireText(t, v, want)
				if v.HasText(absent) {
					t.Fatalf("unexpected branch %s", absent)
				}
			}
			paint(320, "Small", "Wide")
			paint(580, "Wide", "Small")
		}
	}
}

func TestSBAWeatherDropPanelDetail(t *testing.T) {
	a := newTestApp(t)
	langBefore, themeBefore := curLang(), curThemeMode()
	t.Cleanup(func() { setLang(langBefore); setThemeMode(themeBefore) })
	setLang(langZH)
	setThemeMode(themeLight)
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/weather-glance"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "weather-glance.sba")
	if err := os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	appView := ui.NewTester(a.view, 1100, 820)
	settle(appView)
	if !appView.DropFiles(ui.Point{X: 100, Y: 100}, p) {
		t.Fatal("app did not accept a .sba drop")
	}
	settle(appView)
	sc, ok := a.installedCommunityScript("weather-glance-example")
	if !ok {
		t.Fatal("missing installed weather package")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatalf("provider failed: %v", err)
	}
	snap := inst.Snapshot()
	if !snap.HasCustomDetail() || snap.Card == snap.Detail {
		t.Fatal("explicit weather detail override lost")
	}
	checkCard := func(w, h float32, wide bool) {
		t.Helper()
		view := ui.NewTester(func() { a.embeddedBarContent(sc.ID, snap, barui.ThemeFor(false, false), "home", w, h) }, w, h)
		settle(view)
		requireText(t, view, "18°C")
		if view.HasText("72%") != wide {
			t.Fatalf("wrong card density: %v", view.Texts())
		}
	}
	checkCard(180, 110, false)
	checkCard(330, 178, true)
	panelSize := newBarViewport(inst, 480)
	if panelSize.width != 376 {
		t.Fatalf("lost preferred panel width: %+v", panelSize)
	}
	panel := ui.NewTester(func() { a.barFlyoutView(sc.ID, panelSize, nil) }, 376, 300)
	settle(panel)
	if panel.HasText(tr("打开详情页")) {
		t.Fatal("author-supplied panel got a duplicate detail entry")
	}
	click(t, panel, "°F")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("unit change timed out")
	}
	waitForText(t, panel, "64°F")
	click(t, panel, "查看完整预报")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("open timed out")
	}
	waitForText(t, appView, "未来三天")
	if a.router.Path() != "/full/"+sc.ID || a.barInsts[sc.ID] != inst {
		t.Fatal("panel did not open the installed component")
	}
	requireText(t, appView, "64°F")
	for _, theme := range []string{themeLight, themeDark} {
		setThemeMode(theme)
		win := ui.NewTester(func() { a.detailWindowView(sc.ID) }, 392, 652)
		settle(win)
		if !inst.WaitIdle(3 * time.Second) {
			t.Fatal("theme change timed out")
		}
		settle(win)
		seq := inst.Snapshot().UpdatedAt
		for _, w := range []float32{392, 908, 392} {
			win.Resize(w, 652)
			settle(win)
			requireText(t, win, "64°F")
			hour, hOK := win.Find("逐时预报")
			days, dOK := win.Find("未来三天")
			if !hOK || !dOK {
				t.Fatalf("unmounted forecast: %v", win.Texts())
			}
			if w < 620 && !(days.Y > hour.Y+hour.H && days.X == hour.X) || w >= 620 && !(days.X > hour.X+hour.W && days.Y == hour.Y) {
				t.Fatalf("layout %s %.0f hours=%+v days=%+v", theme, w, hour, days)
			}
			if w == 908 {
				savePNG(t, win, "sba-weather-"+theme+"-wide")
			} else {
				savePNG(t, win, "sba-weather-"+theme+"-narrow")
			}
		}
		if inst.Snapshot().UpdatedAt != seq || a.barInsts[sc.ID] != inst {
			t.Fatal("resize reran the provider")
		}
	}
}

// A module that authors no Panel at all still has a host link. It opens the
// correct destination for the presentation and doesn't swallow a card action.
func TestSBAInheritedPanelNavigation(t *testing.T) {
	a := newTestApp(t)
	a.newSBADraft()
	module, _, err := sba.ParseModule(a.draft.Source)
	if err != nil {
		t.Fatal(err)
	}
	a.draft.Source, err = module.Source(`export default {render(){const n=Number(localStorage.getItem("n")||0);return {card:h("Button",{onClick:()=>localStorage.setItem("n",String(n+1))},"Value "+n)}}}`)
	if err != nil {
		t.Fatal(err)
	}
	a.saveDraft()
	sc, ok := a.store.Script(module.ID)
	if !ok {
		t.Fatal("module not saved")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil || inst == nil || !inst.WaitIdle(3*time.Second) {
		t.Fatal("module did not start")
	}
	link := tr("打开详情页")
	panel := ui.NewTester(func() { a.barFlyoutView(sc.ID, newBarViewport(inst, 320), nil) }, 300, 320)
	settle(panel)
	requireText(t, panel, link)
	before := a.router.Path()
	click(t, panel, "Value 0")
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("action timed out")
	}
	waitForText(t, panel, "Value 1")
	if a.router.Path() != before {
		t.Fatal("clicking a shared control also opened detail")
	}
	click(t, panel, link)
	if a.router.Path() != "/full/"+sc.ID {
		t.Fatalf("wrong host destination: %s", a.router.Path())
	}

	a.router.Push(componentEditorURL(sc.ID, "panel"))
	stage := ui.NewTester(a.view, 1200, 900)
	settle(stage)
	click(t, stage, link)
	if got, _ := a.stageLocation(sc); got != "detail" {
		t.Fatalf("editor preview navigated to %s", got)
	}
	if a.router.Path() == "/full/"+sc.ID {
		t.Fatal("editor preview escaped its own stage")
	}
	requireText(t, stage, "Value 1")
	if a.barInsts[sc.ID] != inst {
		t.Fatal("opening detail forked the provider")
	}

	// The same installed ID also appears in the community sandbox. Its
	// navigation and data must stay in that preview, not the live app.
	d := community.WidgetDetail{Manifest: community.Widget{ID: module.ID, Name: module.Name, Kind: "bar"}, Source: sc.Source}
	a.ensureDetailSandbox(d)
	defer a.closeCommunitySandbox()
	sandbox := a.comm.sandboxBarInst
	if sandbox == nil || sandbox == inst || !sandbox.WaitIdle(3*time.Second) {
		t.Fatal("isolated preview did not start")
	}
	path := a.router.Path()
	a.comm.detailSurface = "panel"
	preview := ui.NewTester(func() {
		ui.Dynamic(func() {
			a.trackUI()
			a.communityBarStage(d, false)
		})
	}, 900, 720)
	settle(preview)
	requireText(t, preview, "Value 0")
	click(t, preview, link)
	if a.comm.detailSurface != "detail" || a.router.Path() != path {
		t.Fatal("community preview escaped its own stage")
	}
	requireText(t, preview, "Value 0")
	requireText(t, stage, "Value 1")
}
