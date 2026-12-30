package main

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// TestMain fixes the language to Chinese, which the page tests read; the
// English tests switch it themselves.
func TestMain(m *testing.M) {
	os.Setenv("SCRIPTBOARD_LANG", "zh")
	// The pixel font of the Mac OS 9 skin, as the app registers it on demand;
	// tests load it up front so headless CI runners without system CJK fonts
	// still render Chinese text.
	_ = registerSkinFonts()
	_ = ensurePlatinumFont()
	os.Exit(m.Run())
}

// shotDir is where the page screenshots are written: $SCRIPTBOARD_SHOTS, or
// ./screenshots.
func shotDir() string {
	if d := os.Getenv("SCRIPTBOARD_SHOTS"); d != "" {
		return d
	}
	return "../screenshots"
}

var (
	activeHeadlessMu sync.Mutex
	activeHeadless   []*app
	activeHeadlessG  = map[*app]string{}
)

func currentGID() string {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := strings.TrimPrefix(string(buf[:n]), "goroutine ")
	if i := strings.IndexByte(s, ' '); i > 0 {
		return s[:i]
	}
	return ""
}

func init() {
	onHeadlessMount = registerHeadlessApp
	onHeadlessUnregister = unregisterHeadlessApp
	isHeadlessMainGoroutine = func(a *app) bool {
		activeHeadlessMu.Lock()
		gid := activeHeadlessG[a]
		activeHeadlessMu.Unlock()
		return gid != "" && gid == currentGID()
	}
}

func registerHeadlessApp(a *app) {
	gid := currentGID()
	activeHeadlessMu.Lock()
	activeHeadlessG[a] = gid
	for _, cur := range activeHeadless {
		if cur == a {
			activeHeadlessMu.Unlock()
			return
		}
	}
	activeHeadless = append(activeHeadless, a)
	activeHeadlessMu.Unlock()
}

func unregisterHeadlessApp(a *app) {
	activeHeadlessMu.Lock()
	delete(activeHeadlessG, a)
	for i := len(activeHeadless) - 1; i >= 0; i-- {
		if activeHeadless[i] == a {
			activeHeadless = append(activeHeadless[:i], activeHeadless[i+1:]...)
		}
	}
	activeHeadlessMu.Unlock()
}

func drainActiveHeadless() {
	activeHeadlessMu.Lock()
	apps := append([]*app(nil), activeHeadless...)
	activeHeadlessMu.Unlock()
	for _, a := range apps {
		a.drainHeadlessPosts()
	}
}

// newTestApp opens a fresh store in a temporary folder, offline, so the pages
// show their sample data without any network request.
func newTestApp(t *testing.T, optional ...string) *app {
	t.Helper()
	a, err := newApp(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	registerHeadlessApp(a)
	t.Cleanup(func() {
		unregisterHeadlessApp(a)
		a.closeHeadless()
		a.closeBarInstances()
	})
	for _, id := range optional {
		seedOptionalBuiltin(t, a, id)
	}
	return a
}

// seedOptionalBuiltin installs an optional bundled script into a test store
// for widget/surface tests that specifically exercise that component.
func seedOptionalBuiltin(t *testing.T, a *app, id string) {
	t.Helper()
	if id == homeViewNetworkID {
		seedOptionalBuiltin(t, a, "ip-dashboard")
		seedOptionalBuiltin(t, a, "sb-ping")
		a.set.SetViewLayout(defaultNetworkView())
		if !a.commitSurfaceSettings(a.set) {
			t.Fatal("save network layout")
		}
		return
	}
	for _, d := range builtinBars {
		if d.id != id {
			continue
		}
		sc, err := a.newBuiltinBar(d)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.store.SaveScript(sc); err != nil {
			t.Fatal(err)
		}
		a.prepareHomeConfig(&a.set, sc)
		return
	}
	for _, b := range engine.Builtins() {
		if b.ID != id {
			continue
		}
		s, err := engine.Compile(b.ID+".js", b.Source)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.store.SaveScript(store.Script{
			ID: b.ID, Name: s.Meta.Name, Source: b.Source, Home: true,
			Origin: store.OriginBuiltin, Size: s.Meta.DefaultSize,
		}); err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		if b.ID == "weight" {
			if len(a.store.Series("weight")) == 0 {
				var weight []engine.Point
				for i := 0; i < 21; i++ {
					ts := now.AddDate(0, 0, -2*(20-i)).UnixMilli()
					weight = append(weight, engine.Point{T: ts, V: 66.4 - 0.07*float64(i) + 0.3*math.Sin(float64(i))})
				}
				if err := a.store.SetSeries("weight", weight); err != nil {
					t.Fatal(err)
				}
			}
			if err := a.store.SaveScript(weightDataTable()); err != nil {
				t.Fatal(err)
			}
		}
		if b.ID == "goldk" && len(a.store.Series("gold")) == 0 {
			var gold []engine.Point
			base := 628.0
			for d := 0; d < 30; d++ {
				day := now.AddDate(0, 0, -(29 - d))
				closeOff := 3 * math.Cos(float64(d)*1.7)
				offs := []float64{-2, 4, -3.5, 1.5, closeOff}
				for k, hour := range []int{9, 11, 13, 16, 20} {
					ts := time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, day.Location())
					v := base + 5*math.Sin(float64(d)/3) + offs[k] + 0.3*float64(d)
					gold = append(gold, engine.Point{T: ts.UnixMilli(), V: v})
				}
				base += 0.2
			}
			if err := a.store.SetSeries("gold", gold); err != nil {
				t.Fatal(err)
			}
		}
		// Keep the working layout aware of this just-installed component before
		// other fixture operations (e.g. SetHomeOrder) assign its placement.
		a.prepareHomeConfig(&a.set, a.configScript(b.ID))
		return
	}
	t.Fatalf("unknown optional builtin %q", id)
}

// settle draws frames until page transitions and animations are done, as a
// user would see the page once it is still.
func settle(tt *ui.Tester) {
	drainActiveHeadless()
	tt.Frame()
	for i := 0; i < 60 && tt.FrameRequested(); i++ {
		tt.Advance(50 * time.Millisecond)
		drainActiveHeadless()
		tt.Frame()
	}
}

// click settles the page, clicks label, and settles again.
func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	settle(tt)
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v", label, err)
	}
	settle(tt)
}

// savePNG writes the tester's last frame to the screenshot folder.
func savePNG(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	settle(tt)
	dir := shotDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func requireText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if !tt.HasText(want) {
		t.Errorf("no %q on the page; texts: %s", want, strings.Join(tt.Texts(), " | "))
	}
}

// requireTextStart is requireText for a title that may be cut short with an
// ellipsis on a narrow card.
func requireTextStart(t *testing.T, tt *ui.Tester, prefix string) {
	t.Helper()
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, prefix) {
			return
		}
	}
	t.Errorf("no text starting %q on the page; texts: %s", prefix, strings.Join(tt.Texts(), " | "))
}

func TestHomePage(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 960, 640)
	settle(tt)
	requireText(t, tt, "首页")
	absent(t, tt, "实时汇率", "网络排查")
	requireText(t, tt, "日历")
	savePNG(t, tt, "1-home-medium")

	click(t, tt, "大")
	savePNG(t, tt, "1-home-large")

	click(t, tt, "小")
	savePNG(t, tt, "1-home-small")
}

func TestEditorPage(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 960, 900)
	click(t, tt, "组件")
	absent(t, tt, "金融行情")
	requireText(t, tt, "生活与天气")
	requireText(t, tt, "日历")
	absent(t, tt, "保存")
	savePNG(t, tt, "2-editor-list")

	click(t, tt, "日历")
	if a.router.Path() != "/edit/cal" {
		t.Fatalf("path = %q, want /edit/cal", a.router.Path())
	}
	requireText(t, tt, "日历") // clicking the component opens its detail settings
	savePNG(t, tt, "2-editor")

	// Placement applies immediately: Save belongs to the source draft.
	absent(t, tt, "保存")
	click(t, tt, "源码")
	// A script is edited as a script: no table of values beside its source.
	if _, ok := tt.AccessNamed("录入数据"); ok {
		t.Error("the script editor still has the data-entry panel")
	}

	click(t, tt, "保存")
	requireText(t, tt, "已保存")
	savePNG(t, tt, "2-editor-saved")
}

func TestSettingsPage(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 960, 640)
	click(t, tt, "设置")
	click(t, tt, "数据")
	requireText(t, tt, "不请求网络，用缓存的数据，没有缓存就显示示例")
	absent(t, tt, "体重单位", "AI 用量")
	savePNG(t, tt, "3-settings")
}

func TestRefreshBuiltin(t *testing.T) {
	if !refreshBuiltin("gold", "export function meta(){return {name:'x',sources:{}}}") {
		t.Error("old gold should refresh")
	}
	if refreshBuiltin("gold", `https://tmini.net/api/gold-price?type=json`) {
		t.Error("live gold should stay")
	}
	if !refreshBuiltin("goldk", "示例数据：还没有金价录入") {
		t.Error("old goldk should refresh")
	}
	if refreshBuiltin("goldk", "没有录入时不造数") {
		t.Error("new goldk should stay")
	}
	if refreshBuiltin("fx", "anything") {
		t.Error("other builtins stay")
	}
}
