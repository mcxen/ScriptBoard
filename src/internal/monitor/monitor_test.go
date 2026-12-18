package monitor

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/store"
)

func TestUpgradeMonitorWidgetKeepsTrustBoundary(t *testing.T) {
	id := WidgetID("01234567890123456789", "test")
	current := strings.Replace(widgetSource, "MONITOR_ID", id, 1)
	legacy := strings.Replace(current, widgetIcon, "", 1)
	script := store.Script{ID: id, Kind: store.KindBar, Source: legacy}
	if !UpgradeWidget(&script) || script.Source != current || UpgradeWidget(&script) {
		t.Fatal("expected one upgrade")
	}
	script.Source = legacy + " "
	if UpgradeWidget(&script) || Root(t.TempDir()).WidgetClient(script) != nil {
		t.Fatal("modified script was granted device access")
	}
}

func TestWindowFrameRequiresLocalSession(t *testing.T) {
	folder := Root(t.TempDir())
	service := &Service{}
	address, err := service.StartCapture(Window, "Window", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer service.StopCapture(Window)
	config := Config{Name: "Desktop", ReadKey: Key(), WriteKey: Key()}
	server := httptest.NewServer(folder.handler(config, service))
	defer server.Close()
	receiver := Root(t.TempDir())
	device, catalog, err := receiver.Connect(t.Context(), server.URL, config.WriteKey)
	if err != nil || len(catalog.Monitors) != 0 {
		t.Fatal("shared before consent", err)
	}
	var frame bytes.Buffer
	if err := jpeg.Encode(&frame, image.NewRGBA(image.Rect(0, 0, 32, 32)), nil); err != nil {
		t.Fatal(err)
	}
	endpoint, _ := url.Parse(address)
	for _, origin := range []string{"https://other.example", "http://" + endpoint.Host} {
		request, _ := http.NewRequest("POST", address, bytes.NewReader(frame.Bytes()))
		request.Header.Set("Origin", origin)
		request.Header.Set("Content-Type", "image/jpeg")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if (response.StatusCode == 204) != (origin == "http://"+endpoint.Host) {
			t.Fatal(origin, response.Status)
		}
	}
	catalog, err = receiver.RemoteList(t.Context(), device.ID)
	if err != nil || len(catalog.Monitors) != 1 || catalog.Monitors[0].ID != "window-live" || catalog.Monitors[0].Type != Window {
		t.Fatal(catalog, err)
	}
	snapshot, err := receiver.RemoteRead(t.Context(), device.ID, "window-live")
	if err != nil || snapshot.Image == "" || snapshot.Writable {
		t.Fatal("frame unavailable", err)
	}
	cameraURL, err := service.StartCapture(Camera, "Camera", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer service.StopCapture(Camera)
	if _, err := receiver.RemoteRead(t.Context(), device.ID, "camera-live"); err == nil {
		t.Fatal("camera visible before first confirmed frame")
	}
	page, err := client.Get(cameraURL)
	if err != nil {
		t.Fatal(err)
	}
	html, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil || !bytes.Contains(html, []byte(`const camera = "camera"`)) || !strings.Contains(page.Header.Get("Permissions-Policy"), "microphone=()") {
		t.Fatal("camera permission policy")
	}
	cameraEndpoint, _ := url.Parse(cameraURL)
	request, _ := http.NewRequest("POST", cameraURL, bytes.NewReader(frame.Bytes()))
	request.Header.Set("Origin", "http://"+cameraEndpoint.Host)
	request.Header.Set("Content-Type", "image/jpeg")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	catalog, err = receiver.RemoteList(t.Context(), device.ID)
	if response.StatusCode != 204 || err != nil || len(catalog.Monitors) != 2 || catalog.Monitors[0].Type != Camera || catalog.Monitors[0].Image != "" {
		t.Fatal(catalog, err)
	}
	if err := folder.Publish(State{ID: "camera-live"}); err == nil {
		t.Fatal("reserved ID allowed")
	}
	service.StopCapture(Window)
	if _, err := receiver.RemoteRead(t.Context(), device.ID, "window-live"); err == nil {
		t.Fatal("frame still available")
	}
	camera, err := receiver.RemoteRead(t.Context(), device.ID, "camera-live")
	if err != nil || camera.Type != Camera || camera.Writable || camera.Image == "" {
		t.Fatal("camera not isolated", err)
	}
	if _, err := receiver.RemoteSubmit(t.Context(), device.ID, camera.ID, Command{Revision: camera.Revision, Action: "start"}); err == nil {
		t.Fatal("remote camera control accepted")
	}
	service.StopCapture(Camera)
	if _, err := receiver.RemoteRead(t.Context(), device.ID, "camera-live"); err == nil {
		t.Fatal("stale camera frame")
	}
}

func TestSharingLifecycleAndPublicAddress(t *testing.T) {
	root := Root(t.TempDir())
	config, err := root.Config()
	if err != nil || config.Enabled || config.Port != 9889 {
		t.Fatal(config, err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	config.Port = listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	config.Enabled = true
	config.ReadKey = Key()
	config.PublicURL = "https://example.org/prefix/monitor"
	if err := root.SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	saved, err := root.Config()
	if err != nil || saved != config {
		t.Fatal(err)
	}
	service, err := root.Start(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	address := "127.0.0.1:" + strconv.Itoa(saved.Port)
	if _, _, err := root.Connect(t.Context(), address, saved.ReadKey); err != nil {
		t.Fatal(err)
	}
	service.Close()
	if _, _, err := root.Connect(t.Context(), address, saved.ReadKey); err == nil {
		t.Fatal("listener still running")
	}
}

func TestAuthenticatedShares(t *testing.T) {
	host, viewer := Root(t.TempDir()), Root(t.TempDir())
	config := Config{Name: "Studio", ReadKey: Key(), WriteKey: Key()}
	server := httptest.NewServer(host.Handler(config))
	defer server.Close()
	var frame bytes.Buffer
	if err := png.Encode(&frame, image.NewRGBA(image.Rect(0, 0, 6, 8))); err != nil {
		t.Fatal(err)
	}
	maximum := 8.0
	state := State{ID: "build", Status: "waiting", RequestID: "review", Progress: &Progress{Value: 2, Max: 5},
		Image:   "data:image/png;base64," + base64.StdEncoding.EncodeToString(frame.Bytes()),
		Actions: []Action{{ID: "continue"}}, Params: []Parameter{{Key: "threads", Value: float64(2), Max: &maximum}}}
	if err := host.Publish(state); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if _, _, err := viewer.Connect(ctx, server.URL, "wrong"); err == nil {
		t.Fatal("unauthorized catalog")
	}
	peer, catalog, err := viewer.Connect(ctx, server.URL, config.ReadKey)
	if err != nil || len(catalog.Monitors) != 1 || catalog.Monitors[0].Image != "" {
		t.Fatalf("%+v %v", catalog, err)
	}
	snapshot, err := viewer.RemoteRead(ctx, peer.ID, "build")
	if err != nil || snapshot.Writable || snapshot.Image != state.Image {
		t.Fatalf("%+v %v", snapshot, err)
	}
	request, _ := http.NewRequest("GET", peer.Address+"/build/image", nil)
	request.Header.Set("Authorization", "Bearer "+config.ReadKey)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if !bytes.Equal(data, frame.Bytes()) {
		t.Fatal("image mismatch")
	}
	command := Command{Revision: snapshot.Revision, Action: "continue", Params: map[string]any{"threads": 4}}
	if _, err := viewer.RemoteSubmit(ctx, peer.ID, "build", command); err == nil {
		t.Fatal("read key could write")
	}
	if _, _, err := viewer.Connect(ctx, peer.Address, config.WriteKey); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []Command{{Revision: "old", Action: "continue"}, {Revision: snapshot.Revision, Action: "other"}, {Revision: snapshot.Revision, Params: map[string]any{"threads": 9}}, {Revision: snapshot.Revision, Params: map[string]any{"x": false}}} {
		if _, err := viewer.RemoteSubmit(ctx, peer.ID, "build", invalid); err == nil {
			t.Fatal(invalid)
		}
	}
	var successes atomic.Int32
	var group sync.WaitGroup
	for range 12 {
		group.Go(func() {
			if _, err := viewer.RemoteSubmit(ctx, peer.ID, "build", command); err == nil {
				successes.Add(1)
			}
		})
	}
	group.Wait()
	reply, err := host.LastReply("build")
	if err != nil || successes.Load() != 1 || reply.RequestID != "review" || reply.Params["threads"] != float64(4) {
		t.Fatalf("%+v %d %v", reply, successes.Load(), err)
	}
	state.Status = "completed"
	if err := host.Publish(state); err != nil {
		t.Fatal(err)
	}
	next, err := viewer.RemoteRead(ctx, peer.ID, "build")
	if err != nil || next.Pending || next.Revision == snapshot.Revision {
		t.Fatal(next, err)
	}
	if err := viewer.Forget(peer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := viewer.RemoteRead(ctx, peer.ID, "build"); err == nil {
		t.Fatal("forgotten peer still available")
	}
}

func TestAddressAndRedirect(t *testing.T) {
	for raw, want := range map[string]string{"192.168.0.4": "http://192.168.0.4:9889/monitor", "https://example.org/gateway/": "https://example.org/gateway/monitor", "https://example.org/monitor/": "https://example.org/monitor", "[::1]:9889": "http://[::1]:9889/monitor"} {
		if got, err := Address(raw); err != nil || got != want {
			t.Error(raw, got, err)
		}
	}
	for _, raw := range []string{"http://example.org", "https://user:key@host", "https://host/path?token=123", "file:///tmp/x", "http://8.8.8.8:9889", "https://host/../admin"} {
		if _, err := Address(raw); err == nil {
			t.Fatal(raw)
		}
	}
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed redirect") }))
	defer target.Close()
	server := httptest.NewServer(http.RedirectHandler(target.URL, 302))
	defer server.Close()
	folder := Root(t.TempDir())
	if _, _, err := folder.Connect(t.Context(), server.URL, Key()); err == nil {
		t.Fatal("redirect accepted")
	}
	for _, id := range []string{"../other", "a/b", "a\\b", ".", ""} {
		if err := folder.Publish(State{ID: id}); err == nil {
			t.Fatal(id)
		}
	}
	if err := folder.Publish(State{ID: "test", Image: "https://example.com/track.png"}); err == nil {
		t.Fatal("accepted remote image URL")
	}
	if err := folder.Publish(State{ID: "test", Logs: []string{strings.Repeat("a", maxState)}}); err == nil {
		t.Fatal("oversize state accepted")
	}
}

func TestDiscoveryOnLoopback(t *testing.T) {
	config := Config{Port: 14443, Name: "Test", ReadKey: Key()}
	socket, err := advertiseOn(config, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	found, err := discover(t.Context(), []net.IP{net.IPv4(127, 0, 0, 1)}, socket.LocalAddr().(*net.UDPAddr).Port)
	if err != nil || len(found) != 1 || found[0].Name != "Test" || found[0].Address != "http://127.0.0.1:14443/monitor" {
		t.Fatal(found, err)
	}
	raw, _ := json.Marshal(found)
	if bytes.Contains(raw, []byte(config.ReadKey)) {
		t.Fatal("discovery leaked key")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if _, err := discover(ctx, []net.IP{net.IPv4(127, 0, 0, 1)}, socket.LocalAddr().(*net.UDPAddr).Port); err == nil {
		t.Fatal("missing cancellation")
	}
}

func TestHTTPSMonitorBehindProxy(t *testing.T) {
	root := Root(t.TempDir())
	if err := root.Publish(State{ID: "report", Title: "Report"}); err != nil {
		t.Fatal(err)
	}
	config := Config{Name: "Proxy test", ReadKey: Key()}
	server := httptest.NewTLSServer(http.StripPrefix("/studio", root.Handler(config)))
	defer server.Close()
	original := client
	client = server.Client()
	defer func() { client = original }()
	peer, catalog, err := root.Connect(t.Context(), server.URL+"/studio/", config.ReadKey)
	if err != nil || len(catalog.Monitors) != 1 || peer.Address != server.URL+"/studio/monitor" {
		t.Fatal(catalog, err)
	}
	if state, err := root.RemoteRead(t.Context(), peer.ID, "report"); err != nil || state.Title != "Report" {
		t.Fatal(state, err)
	}
}

func TestUDPAndHTTPDiscovery(t *testing.T) {
	folder := Root(t.TempDir())
	if err := folder.Publish(State{ID: "shared", Status: "running"}); err != nil {
		t.Fatal(err)
	}
	config := Config{Name: "Office", ReadKey: Key()}
	server := httptest.NewServer(folder.Handler(config))
	defer server.Close()
	config.Port = server.Listener.Addr().(*net.TCPAddr).Port
	socket, err := advertiseOn(config, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	peers, err := discover(t.Context(), []net.IP{net.IPv4(127, 0, 0, 1)}, socket.LocalAddr().(*net.UDPAddr).Port)
	if err != nil || len(peers) != 1 {
		t.Fatal(peers, err)
	}
	viewer := Root(t.TempDir())
	_, catalog, err := viewer.Connect(t.Context(), peers[0].Address, config.ReadKey)
	if err != nil || len(catalog.Monitors) != 1 || catalog.Monitors[0].ID != "shared" {
		t.Fatal(catalog, err)
	}
}

func TestLiveFile(t *testing.T) {
	folder := Root(t.TempDir())
	if err := folder.Publish(State{ID: "job"}); err != nil {
		t.Fatal(err)
	}
	path, _, _ := folder.Paths("job")
	if err := os.WriteFile(path, []byte(`{"status":"running","progress":{"value":3,"max":5}}`), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := folder.Read("job")
	if err != nil || got.Progress.Value != 3 || got.ID != "job" {
		t.Fatal(got, err)
	}
}
