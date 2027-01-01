package main

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

type mirrorTestCamera struct {
	position       mirrorPosition
	starts, closes int
	report         func(string)
	gesture        func(float64, float64, float64)
}

func (camera *mirrorTestCamera) NativeView() uintptr { return 0 }

func (camera *mirrorTestCamera) Start(report func(string), gesture func(float64, float64, float64)) {
	camera.starts++
	camera.report, camera.gesture = report, gesture
}

func (camera *mirrorTestCamera) Adjust(zoom, offsetX, offsetY float64, mirrored bool) {
	camera.position = mirrorPosition{zoom, offsetX, offsetY, mirrored}
}

func (camera *mirrorTestCamera) Close() error {
	camera.closes++
	return nil
}

func TestMirrorControlsAndLifetime(t *testing.T) {
	camera := &mirrorTestCamera{}
	visible := ui.NewSignal(true)
	tester := ui.NewTester(func() {
		applySkin()
		ui.Show(visible, func() { mirrorPanel(camera, func() { visible.Set(false) }, nil) })
	}, 372, 488)
	settle(tester)
	requireText(t, tester, "正在打开相机…")
	camera.report("live")
	settle(tester)
	click(t, tester, "放大")
	click(t, tester, "右移画面")
	click(t, tester, "上移画面")
	if camera.position != (mirrorPosition{1.5, 0.1, -0.1, true}) {
		t.Fatal(camera.position)
	}
	click(t, tester, "水平镜像")
	if camera.position.mirrored || camera.position.offsetX != -0.1 {
		t.Fatal(camera.position)
	}
	camera.gesture(3, -2, 0)
	settle(tester)
	if camera.position != (mirrorPosition{1.5, 0.25, -0.25, false}) {
		t.Fatal(camera.position)
	}
	savePNG(t, tester, "mirror-controls")
	click(t, tester, "画面居中")
	if camera.position != (mirrorPosition{zoom: 1.5}) {
		t.Fatal(camera.position)
	}
	click(t, tester, "缩小")
	camera.gesture(-0.1, 0.1, 0)
	settle(tester)
	if camera.position != (mirrorPosition{1.5, -0.1, 0.1, false}) {
		t.Fatal(camera.position)
	}
	for range 6 {
		click(t, tester, "放大")
	}
	if camera.position.zoom != 4 {
		t.Fatal(camera.position)
	}
	click(t, tester, "恢复原始画面")
	if camera.position != (mirrorPosition{zoom: 1, mirrored: true}) {
		t.Fatal(camera.position)
	}
	center, ok := tester.Find("画面居中")
	if !ok {
		t.Fatal("missing dial")
	}
	origin := center.Center()
	top := ui.Point{X: origin.X, Y: origin.Y - 67}
	right := ui.Point{X: origin.X + 67, Y: origin.Y}
	tester.Drag(top, right)
	settle(tester)
	if camera.position.zoom != 2 {
		t.Fatalf("quarter turn should add 1x: %v", camera.position)
	}
	tester.Scroll(origin, 0, -3)
	settle(tester)
	if camera.position.zoom <= 2 || camera.position.zoom >= 2.02 {
		t.Fatalf("scroll should preserve fractional zoom: %v", camera.position)
	}
	leftBottom := ui.Point{X: origin.X - 68, Y: origin.Y + 2}
	leftTop := ui.Point{X: origin.X - 68, Y: origin.Y - 2}
	tester.Drag(leftBottom, leftTop)
	settle(tester)
	if camera.position.zoom <= 2.04 || camera.position.zoom >= 2.06 {
		t.Fatalf("crossing the angle boundary should not jump: %v", camera.position)
	}
	tester.Drag(leftTop, leftBottom)
	tester.Drag(right, top)
	settle(tester)
	if camera.position.zoom <= 1 || camera.position.zoom >= 1.02 {
		t.Fatal(camera.position)
	}
	camera.gesture(0, 0, -0.2)
	settle(tester)
	camera.report("denied")
	settle(tester)
	requireText(t, tester, "相机权限")
	savePNG(t, tester, "mirror-permission")
	click(t, tester, "关闭")
	for range 10 {
		visible.Set(true)
		settle(tester)
		visible.Set(false)
		settle(tester)
	}
	camera.report("live")
	camera.gesture(1, 1, 0)
	settle(tester)
	if camera.starts != 11 || camera.closes != camera.starts || camera.position.zoom != 1 {
		t.Fatalf("camera lifetime: %+v", camera)
	}
}

func TestMirrorBuiltin(t *testing.T) {
	host := newTestApp(t)
	if _, ok := host.store.Script("sb-mirror"); ok {
		t.Fatal("native mirror should be optional")
	}
	if runtime.GOOS != "darwin" {
		return
	}
	seedOptionalBuiltin(t, host, "sb-mirror")
	script, ok := host.store.Script("sb-mirror")
	if !ok || !isBuiltinMirror(script) || script.Home || !host.barPlacement(script.ID).MenuBar {
		t.Fatal("mirror should be available from the menu bar only by default")
	}
	foreign := script
	foreign.Origin = store.OriginUser
	if runtime.GOOS == "darwin" && !isBuiltinMirror(foreign) {
		t.Fatal("exact local mirror wrapper should use the native preview")
	}
	foreign = script
	foreign.Source = bar.BuiltinMirrorBar + " "
	if isBuiltinMirror(foreign) {
		t.Fatal("edited component can activate the native camera")
	}
	foreign = script
	foreign.Origin = store.OriginCommunity
	if runtime.GOOS == "darwin" && !isBuiltinMirror(foreign) {
		t.Fatal("exact community mirror wrapper should use the native preview")
	}
	if platforms := host.barMeta(foreign).Platforms; len(platforms) != 1 || platforms[0] != "macos" {
		t.Fatalf("mirror is not marked macOS: %v", platforms)
	}
	if needs := host.barMeta(foreign).Needs; len(needs) != 1 || needs[0] != caps.CameraPreview {
		t.Fatalf("mirror camera capability is not declared: %v", needs)
	}
	instance, _, err := host.ensureBarInstance(script)
	if err != nil || !instance.WaitIdle(3*time.Second) {
		t.Fatal("mirror unavailable", err)
	}
	snapshot := instance.Snapshot()
	if snapshot.Error != "" || snapshot.Tray == nil || snapshot.Tray.Icon != "kubai:mirror" {
		t.Fatalf("tray: %+v error: %s", snapshot.Tray, snapshot.Error)
	}
	tester := ui.NewTester(host.view, 1180, 780)
	settle(tester)
	host.router.Push("/bar/sb-mirror")
	settle(tester)
	requireText(t, tester, "点击菜单栏的镜子图标开启本机相机。关闭面板即停止预览。")
	requireText(t, tester, "镜面尺寸")
	savePNG(t, tester, "mirror-manager")
	if view := host.mirrorViewport(); view.width != 432 || view.height != 552 {
		t.Fatalf("unexpected default viewport: %+v", view)
	}
	click(t, tester, "400 × 320")
	click(t, tester, "480 × 384")
	if got := host.store.Settings().ParamsFor(script.ID)["mirrorSize"]; got != "480x384" {
		t.Fatalf("size not saved: %q", got)
	}
	tester.SetDark(true)
	settle(tester)
	savePNG(t, tester, "mirror-manager-dark")
	click(t, tester, "480 × 384")
	click(t, tester, "340 × 256")
	if view := host.mirrorViewport(); view.width != 372 || view.height != 488 {
		t.Fatalf("unexpected compact viewport: %+v", view)
	}
}

func TestMirrorCommunityCameraGrant(t *testing.T) {
	host := newTestApp(t)
	script := store.Script{
		ID: "sb-mirror", Name: "化妆镜", Kind: store.KindBar,
		Origin: store.OriginCommunity, Source: bar.BuiltinMirrorBar,
	}
	if host.granted(script, caps.CameraPreview) {
		t.Fatal("community mirror got camera access before approval")
	}
	granted := false
	tester := ui.NewTester(func() {
		applySkin()
		mirrorPanel(nil, nil, func() { granted = true })
	}, 372, 488)
	settle(tester)
	requireText(t, tester, "本机摄像头预览授权")
	click(t, tester, "授权摄像头预览")
	if !granted {
		t.Fatal("camera approval button did nothing")
	}
}

func TestMirrorPreviewDimensions(t *testing.T) {
	host := newTestApp(t)
	for _, size := range []struct {
		value         string
		width, height float32
	}{
		{"340x256", 340, 256},
		{"400x320", 400, 320},
		{"480x384", 480, 384},
		{"unknown", 400, 320},
	} {
		host.set.SetParam(host.configScript("sb-mirror"), "mirrorSize", size.value)
		view := host.mirrorViewport()
		tester := ui.NewTester(func() {
			applySkin()
			mirrorPanel(nil, nil, nil)
		}, float32(view.width), float32(view.height))
		settle(tester)
		area, ok := tester.Find("镜面")
		if !ok || area.W != size.width || area.H != size.height {
			t.Errorf("%s: unexpected preview bounds %v", size.value, area)
		}
		if size.value == "400x320" {
			savePNG(t, tester, "mirror-default")
		}
	}
}

func TestMirrorCommunityVersionedWrapper(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return
	}
	community := store.Script{
		ID: "sb-mirror", Kind: store.KindBar, Origin: store.OriginCommunity,
		Source: `<bar id="sb-mirror" version="1.0.2"><permissions><camera-preview /></permissions><script>export default {render(){return {}}}</script></bar>`,
	}
	if !isBuiltinMirror(community) {
		t.Fatal("versioned community mirror wrapper with camera-preview permission should use native mirror flyout")
	}
	noPerm := community
	noPerm.Source = `<bar id="sb-mirror" version="1.0.2"><script>export default {render(){return {}}}</script></bar>`
	if isBuiltinMirror(noPerm) {
		t.Fatal("community mirror without camera-preview permission declaration must not get native camera")
	}
	community.Origin = store.OriginUser
	if isBuiltinMirror(community) {
		t.Fatal("arbitrary user-edited wrapper must not claim native camera via permission tag alone")
	}
}
