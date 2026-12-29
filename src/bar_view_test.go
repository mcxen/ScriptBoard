package main

import (
	"image"
	"image/color"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/store"
)

type testRoundTrip func(*http.Request) (*http.Response, error)

func (f testRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testWeatherClient() *http.Client {
	return &http.Client{
		Transport: testRoundTrip(func(req *http.Request) (*http.Response, error) {
			u := req.URL.String()
			body := `{}`
			switch {
			case strings.Contains(u, "geocoding-api.open-meteo.com"):
				body = `{"results":[{"name":"Hangzhou","admin1":"Zhejiang","country_code":"CN","latitude":30.29,"longitude":120.16}]}`
			case strings.Contains(u, "api.open-meteo.com"):
				body = `{
					"current":{"temperature_2m":11.0,"apparent_temperature":8.0,"relative_humidity_2m":65,"weather_code":2,"is_day":0,"wind_speed_10m":9.0},
					"hourly":{
						"time":["2026-11-22T20:00","2026-11-22T21:00","2026-11-22T22:00","2026-11-22T23:00","2026-11-23T00:00","2026-11-23T01:00","2026-11-23T02:00","2026-11-23T03:00","2026-11-23T04:00","2026-11-23T05:00","2026-11-23T06:00","2026-11-23T07:00","2026-11-23T08:00"],
						"temperature_2m":[11,11,11,11,11,11,11,10,10,10,10,11,12],
						"weather_code":[2,2,3,3,3,3,3,3,2,2,3,3,3],
						"is_day":[0,0,0,0,0,0,0,0,0,0,0,1,1],
						"precipitation_probability":[0,0,10,10,10,10,10,10,10,10,10,10,10]
					},
					"daily":{
						"time":["2026-11-22","2026-11-23","2026-11-24","2026-11-25","2026-11-26","2026-11-27"],
						"weather_code":[3,61,61,3,61,0],
						"temperature_2m_max":[18,16,13,12,19,21],
						"temperature_2m_min":[3,10,5,2,8,7],
						"precipitation_probability_max":[0,42,39,10,20,0]
					}
				}`
			}
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
}

func TestBarStudioViewAndEnglish(t *testing.T) {
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.client = testWeatherClient()
	a.set.Offline = false
	a.persistSettings() // only the synthetic HTTP transport above is used
	if _, err := a.importBarSource(bar.BuiltinWeatherBar); err != nil {
		t.Fatalf("import weather bar: %v", err)
	}
	a.selectBarComponent("sb-weather")

	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)

	// Open the saved component directly in the unified panel preview.
	a.router.Push(componentEditorURL("sb-weather", "panel"))
	settle(tt)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if inst, ok := a.barInsts["sb-weather"]; ok && inst.Snapshot().Tray != nil && inst.Snapshot().Tray.Title == "11°" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	settle(tt)

	requireText(t, tt, "Weather")
	requireText(t, tt, "实时预览：应用内面板")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "输入参数")
	requireText(t, tt, "数据源与权限")
	requireText(t, tt, "菜单栏")
	requireText(t, tt, "组件参数")
	requireText(t, tt, "11°")
	requireText(t, tt, "多云")
	savePNG(t, tt, "32-bar-studio-light")

	// Dark mode visual check
	setThemeMode(themeDark)
	settle(tt)
	savePNG(t, tt, "32-bar-studio-dark")

	// English check with zero leaked Chinese text
	setThemeMode(themeLight)
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Partly cloudy")
	requireText(t, tt, "Display locations")
	requireText(t, tt, "Component parameters")
	onlyEnglish(t, tt, "bar:studio")
}

func TestBarDockPlacementsAndShortcutOverlay(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.client = testWeatherClient()
	a.set.Offline = false
	a.persistSettings() // only the synthetic HTTP transport above is used
	if _, err := a.importBarSource(bar.BuiltinWeatherBar); err != nil {
		t.Fatalf("import weather bar: %v", err)
	}
	a.selectBarComponent("sb-weather")

	pl := a.barPlacement("sb-weather")
	pl.LeftSidebar = true
	pl.RightSidebar = true
	pl.BottomBar = true
	pl.Shortcut = true
	a.setBarPlacement("sb-weather", pl)
	a.barOverlayID = "sb-weather"

	tt := ui.NewTester(a.view, 1400, 900)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if inst, ok := a.barInsts["sb-weather"]; ok && inst.Snapshot().Tray != nil && inst.Snapshot().Tray.Title == "11°" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	settle(tt)
	requireText(t, tt, "11°")
	requireText(t, tt, "打开组件详情")
}

func TestBarImportAndInputsAndHomeCard(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	customBar := `<bar id="custom-ping" title="Custom Ping" version="0.2.0" category="system" icon="activity">
  <inputs>
    <input name="host" type="string" label="Host" default="localhost" />
  </inputs>
  <script><![CDATA[
    export default {
      render(env) {
        const host = (env && env.inputs && env.inputs.host) || "none";
        return {
          tray: { title: host },
          panel: { type: "Column", props: { padding: 12 }, children: [
            { type: "Text", props: { fontSize: 14 }, children: ["Host: ", host] }
          ]}
        };
      }
    };
  ]]></script>
</bar>`

	if err := a.importText(customBar); err != nil {
		t.Fatalf("importText .bar failed: %v", err)
	}
	sc, ok := a.store.Script("custom-ping")
	if !ok || !sc.IsBar() || sc.Kind != store.KindBar {
		t.Fatalf("expected stored KindBar script, got %+v ok=%v", sc, ok)
	}
	if sc.Home != isMobile() {
		t.Fatalf("imported .bar from Home: sc.Home = %v, want %v", sc.Home, isMobile())
	}
	a.setBarInput("custom-ping", "host", "127.0.0.1")

	// Enable on Home to verify home card rendering
	a.setComponentHome(sc, true)
	if got := a.componentConfig(sc).Home.Visible; !got {
		t.Fatalf("overview visibility for %s = %v", sc.ID, got)
	}

	tt := ui.NewTester(a.view, 1200, 800)
	a.router.Push(componentEditorURL("custom-ping", "panel"))
	settle(tt)
	requireText(t, tt, "Custom Ping")
	requireText(t, tt, "Host: 127.0.0.1")

	a.router.Push("/")
	settle(tt)
	requireText(t, tt, "Host: 127.0.0.1")
}

func TestMenuAndComponentManagementSplitAuthoringFromRuntime(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	src := `<bar id="split-manage" title="Split Manage" version="1.0.0">
  <inputs><input name="host" type="string" label="Host" default="localhost" /></inputs>
  <script><![CDATA[
    export default { render(env) { return {
      tray: { title: env.inputs.host },
      panel: { type: "Text", children: ["Runtime output"] }
    }; } };
  ]]></script>
</bar>`
	sc, err := a.importBarSource(src)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1280, 1000)
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	settle(tt)
	requireText(t, tt, "显示位置")
	requireText(t, tt, "组件参数")
	requireText(t, tt, "数据源与权限")
	requireText(t, tt, "Runtime output")
	absent(t, tt, "组件源码")
	click(t, tt, "源码")
	settle(tt)
	if a.router.Query("surface") != "source" {
		t.Fatal("source tab did not open")
	}
	if a.draft.ID != sc.ID || a.draft.Source != src {
		t.Fatal("authoring is not bound to the current component")
	}
	absent(t, tt, "显示位置", "Runtime output")
	click(t, tt, "配置")
	requireText(t, tt, "Runtime output")
	requireText(t, tt, "实时预览：应用内面板")
}

func TestMenuManageRegularScripts(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	tt := ui.NewTester(a.view, 1280, 820)
	a.router.Push(componentEditorURL("fx", "menubar"))
	settle(tt)
	requireText(t, tt, "实时汇率")
	requireText(t, tt, "显示位置")
	requireText(t, tt, "实时预览：菜单栏")
	requireText(t, tt, "数据源与权限")
	click(t, tt, "源码")
	if a.router.Query("surface") != "source" {
		t.Fatal("source tab did not open")
	}
	click(t, tt, "配置")
	if a.router.Query("surface") != "menubar" {
		t.Fatal("configuration forgot menu preview")
	}
	setLang(langEN)
	a.invalidateAll()
	settle(tt)
	requireText(t, tt, "Display locations")
	onlyEnglish(t, tt, "bar:regular-script")
}

func TestComponentManagerFiltering(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	tt := ui.NewTester(a.view, 1300, 860)
	click(t, tt, "组件")
	requireText(t, tt, "全部")
	requireText(t, tt, "+ .bar")

	click(t, tt, ".bar")
	requireText(t, tt, trMeta("Ping Monitor"))

	click(t, tt, "数据表")
	requireText(t, tt, "体重数据")

	click(t, tt, "全部")
}

func TestComponentManagerCategoriesAndCollapse(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	tt := ui.NewTester(a.view, 1360, 860)
	click(t, tt, "组件")
	for _, cat := range []string{"金融行情", "生活与天气", "网络与监控", "数据表"} {
		requireText(t, tt, cat)
	}
	requireText(t, tt, "实时汇率")

	// Collapse 金融行情 category and verify its items hide.
	click(t, tt, "金融行情")
	absent(t, tt, "实时汇率")

	// Expand again.
	click(t, tt, "金融行情")
	requireText(t, tt, "实时汇率")

	// English translations for category headers.
	setLang(langEN)
	settle(tt)
	for _, cat := range []string{"Finance & markets", "Life & weather", "Network & monitor", "Data table"} {
		requireText(t, tt, cat)
	}
}

func blendOverColor(bg, fg s.Color) s.Color {
	a := float64(fg.A) / 255.0
	return s.RGB(
		uint8(float64(bg.R)*(1-a)+float64(fg.R)*a+0.5),
		uint8(float64(bg.G)*(1-a)+float64(fg.G)*a+0.5),
		uint8(float64(bg.B)*(1-a)+float64(fg.B)*a+0.5),
	)
}

func colorNear(c color.NRGBA, want s.Color, tol int) bool {
	dr := int(c.R) - int(want.R)
	dg := int(c.G) - int(want.G)
	db := int(c.B) - int(want.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr <= tol && dg <= tol && db <= tol
}

func countRGBNearInBounds(img image.Image, box image.Rectangle, want s.Color, tol int) int {
	n := 0
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if colorNear(c, want, tol) {
				n++
			}
		}
	}
	return n
}

func countRGBInBounds(img image.Image, box image.Rectangle, want s.Color) int {
	return countRGBNearInBounds(img, box, want, 0)
}

func boundingBoxOfRGB(img image.Image, search image.Rectangle, want s.Color) (image.Rectangle, bool) {
	var minX, minY, maxX, maxY int
	found := false
	for y := search.Min.Y; y < search.Max.Y; y++ {
		for x := search.Min.X; x < search.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.R == want.R && c.G == want.G && c.B == want.B {
				if !found {
					minX, maxX = x, x+1
					minY, maxY = y, y+1
					found = true
				} else {
					if x < minX {
						minX = x
					}
					if x+1 > maxX {
						maxX = x + 1
					}
					if y < minY {
						minY = y
					}
					if y+1 > maxY {
						maxY = y + 1
					}
				}
			}
		}
	}
	if !found {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX, maxY), true
}

func TestScriptMenuCardPreviewFollowsThemeOverride(t *testing.T) {
	t.Cleanup(func() {
		setThemeMode(themeSystem)
		setSkin(skinDefault)
		setLang(langZH)
	})
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)

	fxTableSrc := `export function meta() {
  return { name: "外汇牌价数据表", icon: "file-spreadsheet", menubar: true, sources: {} };
}
export function render() {
  return {
    title: "外汇牌价数据表",
    icon: "file-spreadsheet",
    big: "¥6.6778",
    sub: "美元兑人民币 · 2026-11-20",
    lines: [],
    menubar: { title: "¥6.6778" },
    menu: [
      { label: "复制美元汇率", action: "copy_headline" },
      { label: "打开设置", action: "settings" }
    ],
    chart: {
      type: "table",
      table: {
        striped: true,
        compact: 5,
        columns: [
          { title: "币种", width: 2 },
          { title: "代码", format: "badge", align: "center" },
          { title: "折合人民币", align: "right", format: "number" },
          { title: "100 CNY 换", align: "right", format: "number" },
          { title: "状态", format: "status" }
        ],
        rows: [
          ["美元", "USD", "6.6778", "14.97", "ok"],
          ["欧元", "EUR", "7.3380", "13.63", "ok"],
          ["英镑", "GBP", "8.7640", "11.41", "ok"],
          ["港币", "HKD", "0.8518", "117.39", "ok"],
          ["日元 (100)", "JPY", "4.2095", "2375.58", "ok"]
        ]
      }
    }
  };
}`
	if err := a.store.SaveScript(store.Script{
		ID:     "test-fx-table",
		Name:   "外汇牌价数据表",
		Origin: store.OriginUser,
		Source: fxTableSrc,
	}); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(a.view, 1280, 860)

	// Case A: Dark app window + Light menu card preview override.
	setThemeMode(themeDark)
	a.barPreviewTheme = barThemeLight
	a.router.Push(componentEditorURL("test-fx-table", "panel"))
	settle(tt)
	settle(tt)
	savePNG(t, tt, "34-script-menu-card-light-in-dark")

	requireText(t, tt, "外汇牌价数据表")
	requireText(t, tt, "复制美元汇率")
	requireText(t, tt, "打开设置")

	lightTk := brandDefault.tokens(false)
	darkTk := brandDefault.tokens(true)
	lightCard := lightTk.BgContainer
	darkCard := darkTk.BgContainer
	lightHdr := blendOverColor(lightCard, lightTk.FillTertiary)
	darkHdr := blendOverColor(darkCard, darkTk.FillTertiary)

	imgLight := tt.Image()
	b := imgLight.Bounds()
	sy := float32(b.Dy()) / 860
	tableHdrBand := func(box image.Rectangle) image.Rectangle {
		info, ok := tt.AccessNamed("币种")
		if !ok {
			t.Fatalf("missing table header text 币种")
		}
		band := image.Rect(
			box.Min.X+12,
			int(info.Bounds.Y*sy)-4,
			box.Max.X-12,
			int((info.Bounds.Y+info.Bounds.H)*sy)+4,
		).Intersect(box)
		if band.Empty() {
			t.Fatalf("empty table header band inside cardBox=%v (info=%v)", box, info.Bounds)
		}
		return band
	}
	// Search inside the central preview stage.
	stageArea := image.Rect(b.Min.X+b.Dx()/5, b.Min.Y+b.Dy()/7, b.Min.X+b.Dx()*3/4, b.Min.Y+b.Dy()*3/4)
	cardBox, ok := boundingBoxOfRGB(imgLight, stageArea, lightCard)
	if !ok {
		t.Fatalf("could not locate white preview card (%v) in dark window", lightCard)
	}
	lightHdrBand := tableHdrBand(cardBox)
	lightHdrN := countRGBNearInBounds(imgLight, lightHdrBand, lightHdr, 4)
	darkHdrN := countRGBNearInBounds(imgLight, lightHdrBand, darkHdr, 4)
	if lightHdrN < 100 || darkHdrN != 0 {
		t.Fatalf("light preview inside dark window used wrong table header theme: lightHdrPixels=%d darkHdrPixels=%d (band=%v)", lightHdrN, darkHdrN, lightHdrBand)
	}

	// Case B: Light app window + Dark menu card preview override.
	setThemeMode(themeLight)
	a.barPreviewTheme = barThemeDark
	a.bump()
	settle(tt)
	settle(tt)

	imgDark := tt.Image()
	darkCardBox, ok := boundingBoxOfRGB(imgDark, stageArea, darkCard)
	if !ok {
		t.Fatalf("could not locate dark preview card (%v) in light window", darkCard)
	}
	darkHdrBand := tableHdrBand(darkCardBox)
	darkCardDarkHdrN := countRGBNearInBounds(imgDark, darkHdrBand, darkHdr, 4)
	darkCardLightHdrN := countRGBNearInBounds(imgDark, darkHdrBand, lightHdr, 4)
	if darkCardDarkHdrN < 100 || darkCardLightHdrN != 0 {
		t.Fatalf("dark preview inside light window used wrong table header theme: darkHdrPixels=%d lightHdrPixels=%d (band=%v)", darkCardDarkHdrN, darkCardLightHdrN, darkHdrBand)
	}
}

func TestBarBadgeProgressPresentationEnglish(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	src := `<bar id="badge-progress" title="Status preview" version="1.0.0">
  <inputs><input name="status" type="string" label="Status" default="Ready" /></inputs>
  <script><![CDATA[
    const h = (type, props, ...children) => ({ type, props, children });
    export default { render(env) {
      return {
        tray: { title: env.inputs.status },
        panel: h("Column", { preferredWidth: 290, padding: 12, gap: 8 },
          h("Text", {}, "Status Panel"),
          h("Badge", { background: "accent" }, env.inputs.status),
          h("Progress", { value: 60, max: 100, height: 8 }))
      };
    } };
  ]]></script>
</bar>`
	sc, err := a.importBarSource(src)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1280, 1000)
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	settle(tt)
	requireText(t, tt, "Status Panel")
	requireText(t, tt, "Ready")
	requireText(t, tt, "组件参数")
	a.setBarInput(sc.ID, "status", "Working")
	if inst, ok := a.barInsts[sc.ID]; ok {
		inst.WaitIdle(time.Second)
	}
	settle(tt)
	requireText(t, tt, "Working")
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Component parameters")
	requireText(t, tt, "Working")
	onlyEnglish(t, tt, "bar-status-presentation")
}

func TestBarTemplatesGalleryAndInteractivePreview(t *testing.T) {
	a := newTestApp(t)
	if _, err := a.importBarSource(bar.BuiltinWeatherBar); err != nil {
		t.Fatalf("import weather bar: %v", err)
	}
	a.selectBarComponent("sb-weather")
	tt := ui.NewTester(a.view, 1280, 1400)
	a.router.Push("/edit")
	settle(tt)
	click(t, tt, "+ .bar")
	settle(tt)

	requireText(t, tt, "参考样式模板")
	requireText(t, tt, "Apple Native Glass")
	requireText(t, tt, "Bento Glass Dashboard")
	requireText(t, tt, "Matrix LED Minimal")

	setLang("en")
	settle(tt)
	requireText(t, tt, "Reference templates")
	requireText(t, tt, "Use template")
	onlyEnglish(t, tt, "bar template gallery")
	setLang("zh")
	settle(tt)

	// Clicking first "使用模板" creates Apple Native Glass (id: native-glass) and opens its studio view.
	click(t, tt, "使用模板")
	if inst, ok := a.barInsts["native-glass"]; ok {
		inst.WaitIdle(0)
	}
	settle(tt)
	requireText(t, tt, "Tokyo-01")
	requireText(t, tt, "Global Edge")
	requireText(t, tt, "24")

	// Also open Bento Glass Dashboard and verify clicking "24H" updates P95 metric live.
	bentoTpl, ok := bar.TemplateByID("bento-glass")
	if !ok {
		t.Fatal("missing bento-glass template")
	}
	sc, err := a.importBarSource(bentoTpl.Source)
	if err != nil {
		t.Fatalf("import bento-glass: %v", err)
	}
	a.router.Push(componentEditorURL(sc.ID, "panel"))
	settle(tt)
	if inst, ok := a.barInsts["bento-glass"]; ok {
		inst.WaitIdle(0)
	}
	settle(tt)
	requireText(t, tt, "Tokyo-Edge")
	requireText(t, tt, "24")

	// Clicking "24H" on the Segmented control updates P95 metric live inside the preview!
	click(t, tt, "24H")
	if inst, ok := a.barInsts["bento-glass"]; ok {
		inst.WaitIdle(0)
	}
	settle(tt)
	requireText(t, tt, "31")
}

func TestComponentDirectoryNavigationAndStableStageTabs(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	tt := ui.NewTester(a.view, 1280, 820)
	click(t, tt, "组件")
	if a.router.Path() != "/edit" {
		t.Fatalf("path = %q, want /edit", a.router.Path())
	}
	click(t, tt, "实时汇率")
	if a.router.Path() != "/edit/fx" || a.draft.ID != "fx" {
		t.Fatalf("component selection = %q, %q", a.router.Path(), a.draft.ID)
	}
	click(t, tt, "预览：菜单栏")
	if a.router.Path() != "/edit/fx" || a.router.Query("surface") != "menubar" {
		t.Fatal("surface switch changed component identity")
	}
	a.router.Back()
	settle(tt)
	if a.router.Path() != "/edit" {
		t.Fatalf("surface tabs added history: %q", a.router.Path())
	}
	click(t, tt, trMeta("Ping Monitor"))
	if a.router.Path() != "/edit/sb-ping" || a.draft.ID != "sb-ping" {
		t.Fatalf("component selection = %q, %q", a.router.Path(), a.draft.ID)
	}
	a.router.Push("/bar/fx")
	settle(tt)
	if a.router.Path() != "/edit/fx" || a.draft.ID != "fx" {
		t.Fatalf("legacy link = %q, %q", a.router.Path(), a.draft.ID)
	}
}
