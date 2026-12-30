package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

func installPreviewExample(t *testing.T, a *app, b community.WidgetBundle) store.Script {
	t.Helper()
	blob, err := community.PackSBA(b)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.importWidgetZipBytes(blob); err != nil {
		t.Fatal(err)
	}
	sc, ok := a.installedCommunityScript(b.Detail.SBA.Manifest.ID)
	if !ok {
		t.Fatal("missing installed SBA")
	}
	return sc
}

func TestSBAExplicitSurfacesPlacementAndPreview(t *testing.T) {
	for _, key := range sba.WindowOrder {
		t.Run(key, func(t *testing.T) {
			a := newTestApp(t)
			b, err := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
			if err != nil {
				t.Fatal(err)
			}
			c := b.Detail.SBA
			c.Manifest.Presentation = nil
			c.Definition.Windows = map[string]sba.WindowBinding{key: c.Definition.Windows[key]}
			sc := installPreviewExample(t, a, b)
			if sc.Home != (key == "home") || a.placementFor(sc).MenuBar != (key == "menuBar") {
				t.Fatalf("wrong defaults: %+v", a.componentConfig(sc))
			}
			for _, out := range stageOutlets[:6] {
				matched := sc.SBAWindows.Allows(out.key)
				if (a.componentSurfaceReason(sc, out.key) == "") != matched {
					t.Fatalf("%s allowed=%v, reason %q", out.key, matched, a.componentSurfaceReason(sc, out.key))
				}
			}
			a.router.Push(componentEditorURL(sc.ID, ""))
			if got, _ := a.stageLocation(sc); !sc.SBAWindows.Allows(got) {
				t.Fatalf("wrong initial preview %s", got)
			}
			if key == "dock" {
				a.setComponentSurface(sc, "dock", true)
				if !a.placementFor(sc).LeftSidebar || a.supportsDesktopWidget(sc) {
					t.Fatal("dock-only placement was coupled to desktop")
				}
			}
		})
	}
}

func TestSBACommunitySurfaceSwitching(t *testing.T) {
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := newTestApp(t)
			t.Cleanup(a.closeCommunitySandbox)
			b, err := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
			if err != nil {
				t.Fatal(err)
			}
			b.Detail.SBA.Manifest.Presentation.PrimaryWindow = "desktop"
			sc := installPreviewExample(t, a, b)
			before := a.componentConfig(sc)
			tt := ui.NewTester(a.view, float32(width), 920)
			a.router.Push(componentEditorURL(sc.ID, ""))
			settle(tt)
			requireText(t, tt, "Desktop")
			savePNG(t, tt, fmt.Sprintf("sba-workspace-%d", width))
			a.openCommunityDetailPage(sc.CommunityID)
			settle(tt)
			if a.comm.sandboxBarInst != nil || a.comm.detailTab != 1 {
				t.Fatal("opening screenshots ran the provider")
			}
			savePNG(t, tt, fmt.Sprintf("sba-static-%d", width))
			click(t, tt, tr("实时预览"))
			inst := a.comm.sandboxBarInst
			if inst == nil || inst == a.barInsts[sc.ID] || !inst.WaitIdle(time.Second) {
				t.Fatal("sandbox was not isolated")
			}
			settle(tt)
			requireText(t, tt, "Desktop")
			for _, v := range []struct{ key, text string }{{"home", "Waterlog · Home"}, {"menubar", "750 mL"}, {"panel", "Panel"}, {"desktop", "Desktop"}, {"dock", "Dock: 750 mL"}, {"detail", "Detail"}} {
				stageClick(t, tt, v.key)
				requireText(t, tt, v.text)
				if a.comm.sandboxBarInst != inst || a.comm.detailSurface != v.key {
					t.Fatal("preview lost its sandbox or selection")
				}
				if frame, ok := tt.AccessNamed(tr("组件预览窗口")); !ok || frame.Bounds.W > float32(width) || frame.Bounds.W < 200 {
					t.Fatalf("invalid viewport %v", frame)
				}
			}
			click(t, tt, tr("深色"))
			if a.barPreviewTheme != barThemeAuto || a.comm.detailTheme != barThemeDark {
				t.Fatal("community appearance leaked into workspace")
			}
			savePNG(t, tt, fmt.Sprintf("sba-community-%d", width))
			if !reflect.DeepEqual(before, a.componentConfig(sc)) {
				t.Fatal("community preview changed placements")
			}
		})
	}
}

func TestSBARhythmCommunityPreview(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeCommunitySandbox)
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/rhythm"))
	if err != nil {
		t.Fatal(err)
	}
	sc := installPreviewExample(t, a, b)
	tt := ui.NewTester(a.view, 1440, 945)
	a.router.Push(componentEditorURL(sc.ID, ""))
	settle(tt)
	requireStageSelection(t, tt, "panel")
	savePNG(t, tt, "rhythm-workspace")
	a.openCommunityDetailPage(sc.CommunityID)
	settle(tt)
	savePNG(t, tt, "rhythm-catalog")
	click(t, tt, tr("实时预览"))
	click(t, tt, "+250")
	waitForText(t, tt, "13%")
	savePNG(t, tt, "rhythm-community")
	click(t, tt, "统计详情")
	waitForText(t, tt, "节律统计")
	if a.comm.detailSurface != "detail" || a.comm.sandboxBarInst.Snapshot().Tray.Title != "1/8 · 0/6" || a.barInsts[sc.ID].Snapshot().Tray.Title != "0/8 · 0/6" {
		t.Fatal("community navigation lost the preview or changed installed state")
	}
	if a.comm.sandboxBarInst.Snapshot().Detail == nil {
		t.Fatal("missing native split detail")
	}
	savePNG(t, tt, "rhythm-community-detail")
}

func TestSBADarkOnlyOfflineReopenAndReinstall(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(a.closeCommunitySandbox)
	b, err := community.ReadSBADir(os.DirFS("../examples/sba/waterlog"))
	if err != nil {
		t.Fatal(err)
	}
	b.Detail.SBA.Manifest.Preview = ""
	b.PreviewLight = nil
	sc := installPreviewExample(t, a, b)
	m := b.Detail.Manifest
	digest := commSourceDigest(m)
	a.clearCommCachePreviewImages(m.ID, digest)
	a.fetchCommunityDetail(m.ID, false)
	if a.comm.detailTab != 1 || a.comm.sandboxBarInst != nil || a.comm.detail == nil {
		t.Fatal("screenshot-only visit executed the model or lost local detail")
	}
	got := a.communityExportBundle(*a.comm.detail)
	if len(got.PreviewLight) > 0 || !bytes.Equal(got.PreviewDark, b.PreviewDark) {
		t.Fatal("dark-only preview not restored")
	}
	a.comm.items = nil
	a.clearCommCachePreviewImages(m.ID, digest)
	a.fetchCommunityDetail(m.ID, false)
	if a.comm.detail == nil || a.comm.detail.SBA == nil || a.comm.sandboxBarInst != nil {
		t.Fatal("cold listing did not recover from the installed package")
	}
	saved, updated, err := a.saveCommunityWidget(*a.comm.detail)
	if err != nil || !updated || saved.SBAPackage != sc.SBAPackage || saved.SBAPrevious != "" {
		t.Fatalf("reinstall changed release history: %v", err)
	}
}
