package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

func TestResultDetailModeFallback(t *testing.T) {
	board := newTestApp(t)
	board.setFullMode("example", 1)
	board.setFullMode("other", 2)
	if mode, table := board.resultDetailMode("example", &runState{loading: true}); mode != 0 || table != nil || board.fullModeOf("example") != 1 {
		t.Fatal("intermediate loading state changed the selected view")
	}
	gallery := engine.Result{Images: []engine.Image{{Caption: "Photo 1"}}}
	if mode, table := board.resultDetailMode("example", &runState{res: gallery}); mode != 1 || table == nil {
		t.Fatal("gallery metadata is missing from the table view")
	}
	native := engine.Result{Chart: &engine.Chart{Type: "table", Table: &engine.TableSpec{Columns: []engine.TableColumn{{Title: "Name"}}}}}
	if mode, table := board.resultDetailMode("example", &runState{res: native}); mode != 0 || table != nil || board.fullModeOf("example") != 0 {
		t.Fatal("native table should fall back to its own visual view")
	}
	if board.fullModeOf("other") != 2 {
		t.Fatal("fallback changed another component's detail mode")
	}
}

func TestDataDetailRoundTrip(t *testing.T) {
	board := newTestApp(t)
	t.Cleanup(board.closeBarInstances)
	t.Cleanup(func() { setThemeMode(themeSystem) })
	script := store.Script{ID: "inventory-card", Name: "设备库存", Origin: store.OriginUser, Source: `
export function meta() { return { name: "设备库存", sources: {} }; }
export function render() { return { title: "设备库存", big: "61", stats: [{label:"设备", value:"61"}] }; }
export function data() {
  return { id:"device-list", operations:{
    inventory:{kind:"source", description:"已登记设备", inspect:{items:{path:"items", title:"name", subtitle:"room"}}},
    summary:{kind:"source"},
    publish:{kind:"sink"}
  }};
}
export function inventory() {
  const items = [];
  for (let index=1; index<=61; index++) {
    items.push({name:"Device "+index, room:"Room "+index, serial:"SN-"+index, notes:"x".repeat(250)});
  }
  return {items};
}
export function summary() { return {online:58, offline:3}; }
export function publish() { throw new Error("unexpected write"); }
`}
	if err := board.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(board.view, 1220, 860)
	board.router.Push("/full/" + script.ID)
	settle(tester)
	click(t, tester, "数据表")
	requireText(t, tester, "复制 CSV")
	click(t, tester, "数据详情")
	if path := board.router.Path(); path != "/full/inventory-card/data" {
		t.Fatalf("unexpected data detail path %q", path)
	}
	requireText(t, tester, "device-list.inventory")
	requireText(t, tester, "尚无缓存数据")
	absent(t, tester, "清空当前操作缓存", "复制 curl 命令", "数据暴露", "复制 CSV")
	if _, ok := board.ensureFabricService().PeekOperation("device-list", "inventory"); ok {
		t.Fatal("opening data details ran the operation")
	}
	click(t, tester, "运行并缓存")
	requireText(t, tester, "1–60 / 61")
	click(t, tester, "下一页")
	requireText(t, tester, "Device 61")
	click(t, tester, "表格视图")
	click(t, tester, "Device 61")
	requireText(t, tester, "SN-61")
	click(t, tester, "筛选缓存条目…")
	tester.Type("Device 20")
	settle(tester)
	requireText(t, tester, "1 / 61")
	absent(t, tester, "SN-61", "SN-20")
	click(t, tester, "Device 20")
	requireText(t, tester, "SN-20")
	savePNG(t, tester, "41-data-detail-table")

	click(t, tester, "summary")
	requireText(t, tester, "尚无缓存数据")
	click(t, tester, "运行并缓存")
	requireText(t, tester, `"online": 58`)
	absent(t, tester, "Device 20", "没有匹配的缓存条目", "表格视图", "条目视图")
	click(t, tester, "publish")
	requireText(t, tester, "写入操作仅展示已有结果")
	absent(t, tester, "运行并缓存")
	click(t, tester, "inventory")
	requireText(t, tester, "SN-20")
	var copied string
	previous := copyText
	copyText = func(text string) { copied = text }
	t.Cleanup(func() { copyText = previous })
	click(t, tester, "复制 JSON")
	if !json.Valid([]byte(copied)) || !strings.Contains(copied, "SN-61") || len(copied) < 16000 {
		t.Fatal("copied JSON is filtered, truncated, or invalid")
	}
	click(t, tester, "运行并缓存")
	requireText(t, tester, "Device 20")
	absent(t, tester, "SN-20")
	tester.Key(0, ui.KeyEscape)
	settle(tester)
	if path := board.router.Path(); path != "/full/inventory-card" {
		t.Fatalf("unexpected return path %q", path)
	}
	requireText(t, tester, "复制 CSV")
	window := ui.NewTester(func() { board.detailWindowView(script.ID) }, 860, 640)
	settle(window)
	click(t, window, "数据详情")
	requireText(t, window, "Device 20")
	window.Key(0, ui.KeyEscape)
	settle(window)
	requireText(t, window, "复制 CSV")
	if board.router.Path() != "/full/"+script.ID {
		t.Fatal("standalone detail changed main navigation")
	}
}

func TestPreviewDataDetailErrorAndRetry(t *testing.T) {
	board := newTestApp(t)
	script := store.Script{ID: "retry-card", Name: "网络检查", Origin: store.OriginUser, Source: `
export function meta() { return {name:"网络检查", sources:{}}; }
export function render() { return {big:"6"}; }
export function data() { return {operations:{probe:{kind:"source"}}}; }
export function probe() { throw new Error("Probe unavailable"); }
`}
	if err := board.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(board.view, 1150, 850)
	settle(tester)
	board.openHomePreview(script.ID)
	settle(tester)
	click(t, tester, "数据详情")
	if board.homePreviewID != "" || board.router.Path() != "/full/retry-card/data" {
		t.Fatalf("preview=%q path=%q", board.homePreviewID, board.router.Path())
	}
	click(t, tester, "运行并缓存")
	requireText(t, tester, "执行失败")
	requireText(t, tester, "Probe unavailable")
	absent(t, tester, "复制 JSON")
	script.Source = strings.Replace(script.Source, `throw new Error("Probe unavailable")`, `return {count:6}`, 1)
	if err := board.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	board.bump()
	click(t, tester, "运行并缓存")
	requireText(t, tester, `"count": 6`)
	absent(t, tester, "执行失败")
	tester.Key(0, ui.KeyEscape)
	settle(tester)
	if board.homePreviewID != "" || board.router.Path() != "/" {
		t.Fatal("expected to return home with preview closed")
	}
}

func TestPureDataDetailAndCompact(t *testing.T) {
	board := newTestApp(t)
	t.Cleanup(board.closeBarInstances)
	t.Cleanup(func() { setThemeMode(themeSystem) })
	seedOptionalBuiltin(t, board, "weight")
	board.newDataComponent()
	board.draft.Name = "内网设备"
	board.saveDraft()
	id := board.draft.ID
	tester := ui.NewTester(board.view, 390, 844)
	board.router.Push("/full/" + id)
	settle(tester)
	requireText(t, tester, "数据详情")
	absent(t, tester, "可视化", "大图", "数据暴露", "原始数据")
	click(t, tester, "运行并缓存")
	requireText(t, tester, "Edge Gateway")
	savePNG(t, tester, "41-data-detail-phone")
	setThemeMode(themeDark)
	tester.Resize(1120, 780)
	settle(tester)
	click(t, tester, "Media Bridge")
	requireText(t, tester, "node-2")
	savePNG(t, tester, "41-data-detail-dark")
	board.router.Push("/full/weight")
	settle(tester)
	absent(t, tester, "数据详情")
	board.router.Push("/full/weight/data")
	settle(tester)
	requireText(t, tester, "暂无数据操作")
}

func BenchmarkDataDetailStageFrame(b *testing.B) {
	for _, count := range []int{500, 2000} {
		b.Run(fmt.Sprintf("items=%d", count), func(b *testing.B) {
			a, err := newApp(b.TempDir(), true)
			if err != nil {
				b.Fatal(err)
			}
			registerHeadlessApp(a)
			b.Cleanup(func() {
				unregisterHeadlessApp(a)
				a.closeHeadless()
				a.closeBarInstances()
			})
			compID := fmt.Sprintf("bench-items-%d", count)
			sc := store.Script{
				ID:     compID,
				Name:   "Bench Data",
				Origin: store.OriginUser,
				Source: fmt.Sprintf(`
export function data() {
  return {
    id: %q,
    mode: "data-only",
    operations: {
      inventory: {
        kind: "source",
        cache: { ttlSeconds: 300 },
        inspect: {
          items: { path: "items", title: "name", subtitle: "room", badge: "status", value: "latency" },
          filterFields: ["name", "room", "serial"]
        }
      }
    }
  };
}
export function inventory() {
  const items = [];
  const notes = "x".repeat(250);
  for (let i = 1; i <= %d; i++) {
    items.push({ name: "Device " + i, room: "Room " + i, serial: "SN-" + i, status: "ONLINE", latency: "14 ms", notes });
  }
  return { total: %d, items };
}
`, compID, count, count),
			}
			if err := a.store.SaveScript(sc); err != nil {
				b.Fatal(err)
			}
			svc := a.ensureFabricService()
			if _, err := svc.Invoke(context.Background(), compID, "inventory", nil, fabric.InvokeOptions{}); err != nil {
				b.Fatal(err)
			}
			tester := ui.NewTester(func() {
				a.dataDetailPage(compID, false)
			}, 1220, 860)
			settle(tester)
			settle(tester)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				a.bump()
				tester.Frame()
			}
		})
	}
}
