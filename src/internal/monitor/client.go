package monitor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Device struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type connection struct {
	Device
	Key string `json:"key"`
}

func Address(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	endpoint, err := url.Parse(raw)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.ForceQuery ||
		endpoint.Scheme != "https" && endpoint.Scheme != "http" || endpoint.RawPath != "" || strings.Contains(endpoint.Path, "..") {
		return "", errors.New("expected host:port or HTTPS URL without credentials, query or fragment")
	}
	host := strings.ToLower(endpoint.Hostname())
	if endpoint.Scheme == "http" {
		ip := net.ParseIP(host)
		if !ip.IsPrivate() && !ip.IsLoopback() && host != "localhost" {
			return "", errors.New("external addresses require HTTPS")
		}
		if endpoint.Port() == "" {
			endpoint.Host = net.JoinHostPort(host, strconv.Itoa(DefaultPort))
		}
	}
	if port := endpoint.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", errors.New("invalid monitor port")
		}
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/")
	if !strings.HasSuffix(endpoint.Path, "/monitor") {
		endpoint.Path += "/monitor"
	}
	return endpoint.String(), nil
}

func deviceID(address string) string {
	hash := sha256.Sum256([]byte(address))
	return fmt.Sprintf("%x", hash[:10])
}

var client = &http.Client{
	Timeout:       6 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	Transport:     &http.Transport{IdleConnTimeout: 30 * time.Second, MaxConnsPerHost: 8, MaxResponseHeaderBytes: 32 << 10},
}

func (peer connection) request(ctx context.Context, method, suffix string, body []byte, result any) error {
	request, err := http.NewRequestWithContext(ctx, method, peer.Address+suffix, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+peer.Key)
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return fmt.Errorf("monitor HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode))
	}
	return decode(response.Body, result, maxState)
}

func (peer connection) catalog(ctx context.Context) (Catalog, error) {
	var catalog Catalog
	if err := peer.request(ctx, "GET", "", nil, &catalog); err != nil {
		return Catalog{}, err
	}
	if catalog.Version != 1 || catalog.Device == "" || len(catalog.Device) > 128 || len(catalog.Monitors) > maxShares {
		return Catalog{}, errors.New("invalid Monitor v1 catalog")
	}
	seen := map[string]bool{}
	for index, state := range catalog.Monitors {
		if seen[state.ID] || state.validate() != nil {
			return Catalog{}, errors.New("invalid monitor listing")
		}
		seen[state.ID] = true
		catalog.Monitors[index] = state.summary()
	}
	return catalog, nil
}

func (folder Folder) devicePath(id string) string {
	return filepath.Join(string(folder), "devices", id+".json")
}

func (folder Folder) Connect(ctx context.Context, raw, key string) (Device, Catalog, error) {
	address, err := Address(raw)
	if err != nil {
		return Device{}, Catalog{}, err
	}
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 512 || strings.ContainsAny(key, "\r\n") {
		return Device{}, Catalog{}, errors.New("invalid monitor key")
	}
	peer := connection{Device: Device{ID: deviceID(address), Address: address}, Key: key}
	catalog, err := peer.catalog(ctx)
	if err != nil {
		return Device{}, Catalog{}, err
	}
	peer.Name = catalog.Device
	err = writeJSON(folder.devicePath(peer.ID), peer, maxCommand)
	return peer.Device, catalog, err
}

func (folder Folder) peer(id string) (connection, error) {
	var peer connection
	if len(id) != 20 || !validID.MatchString(id) || readJSON(folder.devicePath(id), &peer, maxCommand) != nil {
		return connection{}, errors.New("monitor device not paired")
	}
	address, err := Address(peer.Address)
	if err != nil || address != peer.Address || deviceID(address) != id || peer.ID != id || peer.Key == "" {
		return connection{}, errors.New("invalid saved monitor device")
	}
	return peer, nil
}

func (folder Folder) Devices() ([]Device, error) {
	entries, err := os.ReadDir(filepath.Join(string(folder), "devices"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	devices := []Device{}
	for _, entry := range entries {
		if id, ok := strings.CutSuffix(entry.Name(), ".json"); ok {
			if peer, err := folder.peer(id); err == nil {
				devices = append(devices, peer.Device)
			}
		}
	}
	return devices, nil
}

func (folder Folder) Forget(id string) error {
	if len(id) != 20 || !validID.MatchString(id) {
		return errors.New("invalid device ID")
	}
	return os.Remove(folder.devicePath(id))
}

func (folder Folder) RemoteList(ctx context.Context, device string) (Catalog, error) {
	peer, err := folder.peer(device)
	if err != nil {
		return Catalog{}, err
	}
	return peer.catalog(ctx)
}

func (folder Folder) RemoteRead(ctx context.Context, device, id string) (State, error) {
	if !validID.MatchString(id) {
		return State{}, errors.New("invalid monitor ID")
	}
	peer, err := folder.peer(device)
	if err != nil {
		return State{}, err
	}
	var state State
	if err := peer.request(ctx, "GET", "/"+id, nil, &state); err != nil {
		return State{}, err
	}
	if state.ID != id || state.Revision == "" || len(state.Revision) > 128 {
		return State{}, errors.New("invalid monitor response")
	}
	return state, state.validate()
}

func (folder Folder) RemoteSubmit(ctx context.Context, device, id string, command Command) (Reply, error) {
	if !validID.MatchString(id) {
		return Reply{}, errors.New("invalid monitor ID")
	}
	peer, err := folder.peer(device)
	if err != nil {
		return Reply{}, err
	}
	method, suffix := "POST", "/action"
	if command.Action == "" {
		method, suffix = "PATCH", "/params"
	}
	raw, err := json.Marshal(command)
	if err != nil || len(raw) > maxCommand {
		return Reply{}, errors.New("invalid monitor command")
	}
	var reply Reply
	err = peer.request(ctx, method, "/"+id+suffix, raw, &reply)
	return reply, err
}
