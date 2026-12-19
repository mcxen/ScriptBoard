package main

import (
	"net"
	"net/http/httptest"
	"strconv"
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
	hostApp.monitor.found = []monitor.Device{{Name: config.Name, Address: server.URL}}
	hostApp.monitor.key = "previous-key"
	hostApp.bump()
	click(t, tester, "填入地址")
	if hostApp.monitor.address != server.URL || hostApp.monitor.key != "" {
		t.Fatal("selecting a discovered device must fill the address and clear the previous key")
	}
	token, ok := tester.AccessByRole(ui.RoleTextField, "访问密钥")
	if !ok || !token.Password {
		t.Fatal("missing masked access key")
	}
	tester.ClickAt(token.Bounds.Center())
	tester.Type(config.WriteKey)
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
	click(t, tester, "删除")
	click(t, tester, "取消")
	requireText(t, tester, "复制路径")
	defer setLang(langZH)
	setLang(langEN)
	settle(tester)
	onlyEnglish(t, tester, "devices")
	tester.Resize(390, 844)
	settle(tester)
	savePNG(t, tester, "monitor-phone")
}

func TestMonitorFormLayout(t *testing.T) {
	host := newTestApp(t)
	tester := ui.NewTester(host.view, 1120, 840)
	click(t, tester, "设备")
	bounds := func(name string) ui.Rect {
		t.Helper()
		field, ok := tester.AccessByRole(ui.RoleTextField, tr(name))
		if !ok || field.Offscreen {
			t.Fatalf("missing field %q", name)
		}
		return field.Bounds
	}
	address, token := bounds("服务地址"), bounds("访问密钥")
	if address.Y != token.Y || address.X+address.W >= token.X {
		t.Fatalf("desktop connection fields overlap or wrap: %v %v", address, token)
	}
	tester.Resize(390, 844)
	settle(tester)
	address, token = bounds("服务地址"), bounds("访问密钥")
	if address.Y+address.H >= token.Y || address.W != token.W || address.W < 300 {
		t.Fatalf("compact connection fields should stack: %v %v", address, token)
	}
	savePNG(t, tester, "monitor-connect-phone")
	click(t, tester, "本机共享")
	defer setLang(langZH)
	for _, language := range []string{langZH, langEN, langJA, langRU} {
		setLang(language)
		for _, width := range []int{1120, 760, 390, 320} {
			tester.Resize(float32(width), 844)
			settle(tester)
			name, port, public := bounds("设备名称"), bounds("服务端口"), bounds("公开地址（可选）")
			if public.W < 240 || public.X+public.W > float32(width)-16 {
				t.Errorf("%s %d: public address clipped: %v", language, width, public)
			}
			if width == 1120 && (name.Y != port.Y || port.Y != public.Y || port.X+port.W >= public.X) {
				t.Errorf("%s: desktop fields should align: %v %v %v", language, name, port, public)
			}
			if width <= 760 && (public.Y < port.Y+port.H || public.X != name.X) {
				t.Errorf("%s %d: public address should have its own row: %v %v %v", language, width, name, port, public)
			}
		}
	}
}

func TestMonitorActiveSharing(t *testing.T) {
	host := newTestApp(t)
	host.set.Offline = false
	host.persistSettings()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host.monitor.port = strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	listener.Close()
	defer func() { host.monitor.service.Close() }()
	tester := ui.NewTester(host.view, 1120, 900)
	tester.SetDark(true)
	click(t, tester, "设备")
	click(t, tester, "本机共享")
	public, ok := tester.AccessByRole(ui.RoleTextField, "公开地址（可选）")
	if !ok {
		t.Fatal("missing public address")
	}
	tester.ClickAt(public.Bounds.Center())
	tester.Type("https://example.org/monitor")
	remote, ok := tester.AccessByRole(ui.RoleSwitch, "允许远程操作")
	if !ok {
		t.Fatal("missing remote control switch")
	}
	tester.ClickAt(remote.Bounds.Center())
	settle(tester)
	if !host.monitor.write {
		t.Fatal("remote control switch did not enable writes")
	}
	click(t, tester, "保存并启用")
	requireText(t, tester, "正在共享")
	requireText(t, tester, "复制操作密钥")
	requireText(t, tester, "共享摄像头")
	if host.monitor.config.PublicURL != "https://example.org/monitor" {
		t.Fatal("lost public address after changing remote permissions")
	}
	savePNG(t, tester, "monitor-active-dark")
	click(t, tester, "停止共享")
	absent(t, tester, "复制操作密钥", "共享摄像头")
	requireText(t, tester, "保存并启用")
}
