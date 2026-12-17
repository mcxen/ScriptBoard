package bar

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/MoeForge/moejs"
)

const taskFileLimit = 64 << 10

type taskState struct {
	RunID          string            `json:"runId"`
	Status         string            `json:"status"`
	Title          string            `json:"title,omitempty"`
	Message        string            `json:"message,omitempty"`
	Completed      int               `json:"completed"`
	Total          int               `json:"total"`
	Steps          []string          `json:"steps,omitempty"`
	StepStartedAt  int64             `json:"stepStartedAt,omitempty"`
	StepDurationMS int64             `json:"stepDurationMs,omitempty"`
	RequestID      string            `json:"requestId,omitempty"`
	Params         map[string]any    `json:"params,omitempty"`
	ParamLabels    map[string]string `json:"paramLabels,omitempty"`
	Data           map[string]any    `json:"data,omitempty"`
	Progress       int               `json:"progress"`
	Estimated      bool              `json:"estimated"`
	Submitted      bool              `json:"submitted"`
}

type taskReply struct {
	RunID     string         `json:"runId"`
	RequestID string         `json:"requestId"`
	Params    map[string]any `json:"params"`
}

type taskBridge struct {
	dir      string
	copyText func(string)
	inAction bool
	info     os.FileInfo
	state    taskState
}

func (task *taskBridge) decode(raw []byte) error {
	var state taskState
	if len(raw) > taskFileLimit || json.Unmarshal(raw, &state) != nil {
		return errors.New("expected a task JSON object up to 64 KiB")
	}
	if state.Total == 0 {
		state.Total = len(state.Steps)
	}
	if strings.TrimSpace(state.RunID) == "" || state.Total <= 0 || state.Completed < 0 || state.Completed > state.Total {
		return errors.New("expected runId and 0 <= completed <= total with total > 0")
	}
	if len(state.Steps) > 0 && len(state.Steps) != state.Total {
		return errors.New("steps must match total")
	}
	switch state.Status {
	case "running", "failed", "cancelled":
	case "waiting":
		if strings.TrimSpace(state.RequestID) == "" {
			return errors.New("waiting requires a requestId")
		}
	case "completed":
		state.Completed = state.Total
	default:
		return errors.New("unknown task status")
	}
	if len(state.Params) > 32 {
		return errors.New("at most 32 editable parameters")
	}
	for key, value := range state.Params {
		if strings.TrimSpace(key) == "" || key == "__proto__" {
			return errors.New("invalid task parameter name")
		}
		switch value.(type) {
		case string, float64, bool:
		default:
			return errors.New("parameters must be strings, numbers or booleans")
		}
	}
	state.Submitted = false
	if task.dir != "" && state.Status == "waiting" {
		path := filepath.Join(task.dir, "reply.json")
		if info, err := os.Lstat(path); err == nil {
			var reply taskReply
			data, err := readTaskFile(path, info)
			state.Submitted = err == nil && json.Unmarshal(data, &reply) == nil && reply.RunID == state.RunID && reply.RequestID == state.RequestID
		}
	}
	task.state = state
	return nil
}

func readTaskFile(path string, info os.FileInfo) ([]byte, error) {
	if !info.Mode().IsRegular() || info.Size() > taskFileLimit {
		return nil, errors.New("expected a regular file up to 64 KiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, taskFileLimit+1))
}

func (state *taskState) advance(now time.Time) {
	state.Estimated = false
	state.Progress = 0
	if state.Total <= 0 {
		return
	}
	if state.Status == "completed" {
		state.Progress = 100
		return
	}
	done := float64(state.Completed)
	if state.Status == "running" && state.Completed < state.Total && state.StepStartedAt > 0 && state.StepDurationMS > 0 {
		fraction := float64(now.UnixMilli()-state.StepStartedAt) / float64(state.StepDurationMS)
		done += max(0, min(0.95, fraction))
		state.Estimated = true
	}
	state.Progress = min(99, int(done*100/float64(state.Total)))
}

func (task *taskBridge) refresh(now time.Time) bool {
	previous := task.state.Progress
	changed := false
	if task.dir != "" {
		path := filepath.Join(task.dir, "task.json")
		info, err := os.Lstat(path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			changed = task.state.Status != ""
			task.info, task.state = nil, taskState{}
		case err != nil:
			changed = task.state.Status != "invalid" || task.info != nil
			task.info, task.state = nil, taskState{Status: "invalid", Message: "Cannot read task.json"}
		case task.info == nil || !os.SameFile(task.info, info) || task.info.ModTime() != info.ModTime() || task.info.Size() != info.Size():
			data, err := readTaskFile(path, info)
			if err == nil {
				err = task.decode(data)
			}
			if err != nil {
				task.state = taskState{Status: "invalid", Message: err.Error()}
			}
			task.info, changed = info, true
		}
	}
	task.state.advance(now)
	return changed || previous != task.state.Progress
}

func (inst *Instance) watchTask() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	done := make(chan struct{}, 1)
	for {
		select {
		case <-inst.ctx.Done():
			return
		case <-ticker.C:
		}
		if !inst.loop.RunOnLoop(func(rt *moejs.Runtime) {
			if inst.ctx.Err() == nil && inst.task.refresh(time.Now()) {
				inst.renderNow(rt)
				inst.notifyUpdate()
			}
			done <- struct{}{}
		}) {
			return
		}
		select {
		case <-inst.ctx.Done():
			return
		case <-done:
		}
	}
}

func (task *taskBridge) respond(reply taskReply) error {
	if !task.inAction {
		return errors.New("task responses require a user action")
	}
	task.refresh(time.Now())
	state := task.state
	if state.Status != "waiting" || state.Submitted || reply.RunID != state.RunID || reply.RequestID != state.RequestID {
		return errors.New("this request is no longer waiting")
	}
	if len(reply.Params) != len(state.Params) {
		return errors.New("expected all task parameters")
	}
	for key, value := range state.Params {
		if reflect.TypeOf(reply.Params[key]) != reflect.TypeOf(value) {
			return fmt.Errorf("invalid value for %s", key)
		}
	}
	data, err := json.Marshal(reply)
	if err != nil || len(data) > taskFileLimit {
		return errors.New("invalid or oversized task response")
	}
	if task.dir != "" {
		if err := writeFileAtomic(filepath.Join(task.dir, "reply.json"), data, 0o600); err != nil {
			return errors.New("cannot save reply.json")
		}
	}
	task.state.Submitted = true
	return nil
}

func (task *taskBridge) api(rt *moejs.Runtime) map[string]any {
	return map[string]any{
		"read": rt.Function("read", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			if task.state.Status == "" {
				return moejs.Null(), nil
			}
			raw, err := json.Marshal(task.state)
			if err != nil {
				return moejs.Undefined(), err
			}
			return rt.ParseJSON(raw)
		}),
		"respond": rt.Function("respond", 1, func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			data, err := rt.AppendJSON(nil, moejs.Arg(args, 0))
			var reply taskReply
			if err != nil || len(data) > taskFileLimit || json.Unmarshal(data, &reply) != nil {
				return moejs.Undefined(), errors.New("expected {runId, requestId, params}")
			}
			return moejs.Undefined(), task.respond(reply)
		}),
		"copyPath": rt.Function("copyPath", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			if !task.inAction || task.dir == "" || task.copyText == nil {
				return rt.FromGo(false)
			}
			task.copyText(filepath.Join(task.dir, "task.json"))
			return rt.FromGo(true)
		}),
	}
}
