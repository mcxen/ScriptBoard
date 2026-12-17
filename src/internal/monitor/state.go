package monitor

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	DefaultPort = 9889
	maxState    = 1 << 20
	maxCommand  = 32 << 10
	maxShares   = 64
)

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
var writes sync.Mutex

type Progress struct {
	Value float64 `json:"value"`
	Max   float64 `json:"max"`
}

type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Action struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type Parameter struct {
	Key   string   `json:"key"`
	Label string   `json:"label,omitempty"`
	Value any      `json:"value"`
	Min   *float64 `json:"min,omitempty"`
	Max   *float64 `json:"max,omitempty"`
}

type State struct {
	ID        string      `json:"id"`
	Type      string      `json:"type,omitempty"`
	Title     string      `json:"title"`
	Status    string      `json:"status"`
	Message   string      `json:"message,omitempty"`
	Progress  *Progress   `json:"progress,omitempty"`
	Metrics   []Metric    `json:"metrics,omitempty"`
	Image     string      `json:"image,omitempty"`
	Logs      []string    `json:"logs,omitempty"`
	Actions   []Action    `json:"actions,omitempty"`
	Params    []Parameter `json:"params,omitempty"`
	RequestID string      `json:"requestId,omitempty"`
	UpdatedAt string      `json:"updatedAt,omitempty"`
	Revision  string      `json:"revision,omitempty"`
	Pending   bool        `json:"pending,omitempty"`
	Writable  bool        `json:"writable,omitempty"`
}

func (state State) summary() State {
	return State{ID: state.ID, Type: state.Type, Title: state.Title, Status: state.Status, Progress: state.Progress, UpdatedAt: state.UpdatedAt}
}

type Catalog struct {
	Version  int     `json:"version"`
	Device   string  `json:"device"`
	Monitors []State `json:"monitors"`
}

type Command struct {
	Revision string         `json:"revision"`
	Action   string         `json:"action,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
}

type Reply struct {
	Command
	RequestID string `json:"requestId,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type Folder string

func Root(dataDir string) Folder { return Folder(filepath.Join(dataDir, "monitor")) }

func (folder Folder) Paths(id string) (string, string, error) {
	if !validID.MatchString(id) || !filepath.IsLocal(id) || liveID(id) {
		return "", "", errors.New("invalid monitor ID")
	}
	base := filepath.Join(string(folder), "shares", id)
	for _, directory := range []string{filepath.Dir(base), base} {
		info, err := os.Lstat(directory)
		if err == nil && !info.IsDir() {
			return "", "", errors.New("invalid share directory")
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", "", err
		}
	}
	return filepath.Join(base, "state.json"), filepath.Join(base, "reply.json"), nil
}

func Key() string {
	var key [32]byte
	rand.Read(key[:])
	return hex.EncodeToString(key[:])
}

func writeJSON(path string, value any, limit int) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(raw) > limit {
		return errors.New("monitor data too large")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".monitor-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(raw)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(file.Name(), path)
}

func readJSON(path string, target any, limit int) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return errors.New("invalid monitor file")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return decode(file, target, limit)
}

func decode(reader io.Reader, target any, limit int) error {
	raw, err := io.ReadAll(io.LimitReader(reader, int64(limit)+1))
	if err != nil {
		return err
	}
	if len(raw) > limit || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || json.Unmarshal(raw, target) != nil {
		return errors.New("invalid or oversized monitor JSON")
	}
	return nil
}

func imageData(value string) ([]byte, string, error) {
	header, encoded, ok := strings.Cut(value, ",")
	if !ok || header != "data:image/jpeg;base64" && header != "data:image/png;base64" {
		return nil, "", errors.New("image must be a JPEG or PNG data URI")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > 512<<10 {
		return nil, "", errors.New("invalid image or image exceeds 512 KiB")
	}
	size, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || header != "data:image/"+format+";base64" || size.Width > 4096 || size.Height > 4096 || size.Width*size.Height > 4096*2160 {
		return nil, "", errors.New("unsupported image dimensions or format")
	}
	return data, "image/" + format, nil
}

func (param Parameter) accepts(value any) bool {
	switch typed := value.(type) {
	case float64:
		_, ok := param.Value.(float64)
		return ok && (param.Min == nil || typed >= *param.Min) && (param.Max == nil || typed <= *param.Max)
	case string:
		_, ok := param.Value.(string)
		return ok && len(typed) <= 1024
	case bool:
		_, ok := param.Value.(bool)
		return ok
	}
	return false
}

func (state State) validate() error {
	if state.Type != "" && !validID.MatchString(state.Type) {
		return errors.New("invalid monitor type")
	}
	if !validID.MatchString(state.ID) || len(state.Title) > 160 || len(state.Status) > 80 || len(state.Message) > 4096 ||
		len(state.RequestID) > 128 || len(state.UpdatedAt) > 64 || len(state.Metrics) > 32 || len(state.Params) > 24 || len(state.Actions) > 12 || len(state.Logs) > 100 {
		return errors.New("invalid monitor ID or field limits exceeded")
	}
	for _, metric := range state.Metrics {
		if len(metric.Label) > 128 || len(metric.Value) > 1024 {
			return errors.New("oversized monitor metric")
		}
	}
	for _, line := range state.Logs {
		if len(line) > 4096 {
			return errors.New("oversized log line")
		}
	}
	if progress := state.Progress; progress != nil && (progress.Max <= 0 || progress.Value < 0 || progress.Value > progress.Max) {
		return errors.New("expected 0 <= progress.value <= progress.max and max > 0")
	}
	seen := make(map[string]bool)
	for _, param := range state.Params {
		if !validID.MatchString(param.Key) || param.Key == "constructor" || param.Key == "prototype" || seen[param.Key] || !param.accepts(param.Value) || len(param.Label) > 128 {
			return errors.New("invalid parameter key, value or bounds")
		}
		seen[param.Key] = true
	}
	clear(seen)
	for _, action := range state.Actions {
		if !validID.MatchString(action.ID) || seen[action.ID] || len(action.Label) > 128 {
			return errors.New("invalid or duplicate action")
		}
		seen[action.ID] = true
	}
	if state.Image != "" {
		_, _, err := imageData(state.Image)
		return err
	}
	return nil
}

func (folder Folder) Publish(state State) error {
	path, _, err := folder.Paths(state.ID)
	if err != nil {
		return err
	}
	if err := state.validate(); err != nil {
		return err
	}
	state.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	state.Revision, state.Pending, state.Writable = "", false, false
	writes.Lock()
	defer writes.Unlock()
	return writeJSON(path, state, maxState-512)
}

func (folder Folder) Read(id string) (State, error) {
	path, replyPath, err := folder.Paths(id)
	if err != nil {
		return State{}, err
	}
	var state State
	if err := readJSON(path, &state, maxState-512); err != nil {
		return State{}, err
	}
	state.ID = id
	if state.Title == "" {
		state.Title = id
	}
	if err := state.validate(); err != nil {
		return State{}, err
	}
	state.Revision, state.Pending, state.Writable = "", false, false
	raw, err := json.Marshal(state)
	if err != nil || len(raw) > maxState-128 {
		return State{}, errors.New("oversized monitor state")
	}
	sum := sha256.Sum256(raw)
	state.Revision = hex.EncodeToString(sum[:16])
	var reply Reply
	state.Pending = readJSON(replyPath, &reply, maxCommand+512) == nil && reply.Revision == state.Revision
	return state, nil
}

func (folder Folder) List(name string) (Catalog, error) {
	result := Catalog{Version: 1, Device: name, Monitors: []State{}}
	entries, err := os.ReadDir(filepath.Join(string(folder), "shares"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return result, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !validID.MatchString(entry.Name()) || liveID(entry.Name()) {
			continue
		}
		state, err := folder.Read(entry.Name())
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			state = State{ID: entry.Name(), Title: entry.Name(), Status: "invalid"}
		}
		result.Monitors = append(result.Monitors, state.summary())
		if len(result.Monitors) >= maxShares {
			break
		}
	}
	return result, nil
}

func (folder Folder) Remove(id string) error {
	path, _, err := folder.Paths(id)
	if err != nil {
		return err
	}
	writes.Lock()
	defer writes.Unlock()
	return os.Remove(path)
}

func (folder Folder) LastReply(id string) (Reply, error) {
	_, path, err := folder.Paths(id)
	var reply Reply
	if err == nil {
		err = readJSON(path, &reply, maxCommand+512)
	}
	return reply, err
}

func (folder Folder) Submit(id string, command Command) (Reply, error) {
	writes.Lock()
	defer writes.Unlock()
	state, err := folder.Read(id)
	if err != nil {
		return Reply{}, err
	}
	if command.Revision != state.Revision || state.Pending {
		return Reply{}, errors.New("state changed or request already submitted")
	}
	if command.Action == "" && len(command.Params) == 0 {
		return Reply{}, errors.New("empty request")
	}
	if command.Action != "" && !slices.ContainsFunc(state.Actions, func(action Action) bool { return action.ID == command.Action }) {
		return Reply{}, errors.New("action not declared")
	}
	for key, value := range command.Params {
		if !slices.ContainsFunc(state.Params, func(param Parameter) bool { return param.Key == key && param.accepts(value) }) {
			return Reply{}, fmt.Errorf("invalid parameter %q", key)
		}
	}
	reply := Reply{Command: command, RequestID: state.RequestID, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	_, path, _ := folder.Paths(id)
	return reply, writeJSON(path, reply, maxCommand+512)
}
