package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/monitor"
)

func TestMonitorDeviceThroughBar(t *testing.T) {
	host := monitor.Root(t.TempDir())
	state := monitor.State{ID: "job", Title: "Example build", Status: "waiting", Message: "Review output", RequestID: "r1", Progress: &monitor.Progress{Value: 2, Max: 5},
		Actions: []monitor.Action{{ID: "continue", Label: "Resume"}}, Params: []monitor.Parameter{{Key: "limit", Value: float64(3)}}}
	if err := host.Publish(state); err != nil {
		t.Fatal(err)
	}
	config := monitor.Config{Name: "Workstation", ReadKey: monitor.Key(), WriteKey: monitor.Key()}
	server := httptest.NewServer(host.Handler(config))
	defer server.Close()
	hostApp := newTestApp(t)
	hostApp.set.Offline = false
	hostApp.persistSettings()
	tester := ui.NewTester(hostApp.view, 1160, 820)
	settle(tester)
	click(t, tester, "设备")
	requireText(t, tester, "搜索局域网")
	hostApp.monitor.address = server.URL
	hostApp.monitor.key = config.WriteKey
	click(t, tester, "连接")
	requireText(t, tester, state.Title)
	savePNG(t, tester, "monitor-devices")
	click(t, tester, "添加到总览")
	id := monitor.WidgetID(hostApp.monitor.selected, state.ID)
	script, ok := hostApp.store.Script(id)
	if !ok || !script.Home || strings.Contains(script.Source, config.WriteKey) {
		t.Fatalf("bad pin %s", id)
	}
	instance, _, err := hostApp.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	if !instance.WaitIdle(5 * time.Second) {
		t.Fatal("monitor never settled")
	}
	snapshot := instance.Snapshot()
	if snapshot.Tray == nil || snapshot.Tray.Title != "40%" || snapshot.Card == nil || !strings.Contains(strings.Join(bar.CollectTexts(snapshot.Panel), " "), "Review output") {
		t.Fatalf("state: %+v tray=%+v logs=%v", snapshot, snapshot.Tray, snapshot.Logs)
	}
	hostApp.router.Push("/bar/" + id)
	settle(tester)
	requireText(t, tester, "40%")
	requireText(t, tester, "Resume")
	savePNG(t, tester, "monitor-panel")
	act := func(key string, arg any) {
		t.Helper()
		for _, action := range bar.CollectActions(instance.Snapshot()) {
			if action.Key == key {
				if next, ok := instance.InvokeActionSyncWithArg(action.ID, arg, 5*time.Second); !ok || next.Error != "" {
					t.Fatalf("action %s: %+v", key, next)
				}
				return
			}
		}
		t.Fatalf("missing %s in %+v", key, bar.CollectActions(instance.Snapshot()))
	}
	act("field-limit", "6")
	act("action-continue", nil)
	reply, err := host.LastReply("job")
	if err != nil || reply.Action != "continue" || reply.Params["limit"] != float64(6) {
		t.Fatalf("reply=%+v err=%v logs=%v", reply, err, instance.Snapshot().Logs)
	}
	state.Progress.Value = 5
	state.Status = "completed"
	if err := host.Publish(state); err != nil {
		t.Fatal(err)
	}
	instance.Refresh()
	if !instance.WaitIdle(5*time.Second) || instance.Snapshot().Tray.Title != "100%" {
		t.Fatal(instance.Snapshot())
	}
	sensor := monitor.State{ID: "studio", Type: "air-quality", Title: "Studio", Metrics: []monitor.Metric{{Label: "CO2", Value: "610 ppm"}}}
	if err := host.Publish(sensor); err != nil {
		t.Fatal(err)
	}
	sensorScript, err := monitor.Pin(hostApp.store, hostApp.monitor.selected, sensor, false)
	if err != nil {
		t.Fatal(err)
	}
	hostApp.set = hostApp.store.Settings()
	sensorInstance, _, err := hostApp.ensureBarInstance(sensorScript)
	if err != nil || !sensorInstance.WaitIdle(5*time.Second) {
		t.Fatal("sensor unavailable", err)
	}
	reading := sensorInstance.Snapshot()
	if reading.Tray == nil || reading.Tray.Title != "610 ppm" || reading.Tray.Progress != nil || !strings.Contains(strings.Join(bar.CollectTexts(reading.Card), " "), "610 ppm") {
		t.Fatalf("missing sensor reading: %+v", reading.Tray)
	}
	server.Close()
	instance.Refresh()
	if !instance.WaitIdle(5*time.Second) || instance.Snapshot().Tray.Title != "离线" || !strings.Contains(strings.Join(bar.CollectTexts(instance.Snapshot().Card), " "), "100%") {
		t.Fatal(instance.Snapshot())
	}
}

func TestMonitorPageSettings(t *testing.T) {
	host := newTestApp(t)
	tester := ui.NewTester(host.view, 1120, 840)
	settle(tester)
	click(t, tester, "设备")
	click(t, tester, "本机共享")
	requireText(t, tester, "局域网发现")
	host.monitor.shareID = "test"
	click(t, tester, "新建共享")
	requireText(t, tester, "复制路径")
	savePNG(t, tester, "monitor-sharing")
	defer setLang(langZH)
	setLang(langEN)
	settle(tester)
	onlyEnglish(t, tester, "devices")
	tester.Resize(390, 844)
	settle(tester)
	savePNG(t, tester, "monitor-phone")
}
