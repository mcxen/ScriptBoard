package bar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTaskClockAndCheckpoint(t *testing.T) {
	dir := t.TempDir()
	now := time.UnixMilli(10500)
	task := taskBridge{dir: dir}
	write := func(raw string) {
		t.Helper()
		if err := writeFileAtomic(filepath.Join(dir, "task.json"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"runId":"demo","status":"running","completed":2,"total":5,"stepStartedAt":10000,"stepDurationMs":1000}`)
	if !task.refresh(now) || task.state.Progress != 50 || !task.state.Estimated || task.refresh(now) {
		t.Fatalf("unexpected estimated progress: %+v", task.state)
	}
	if !task.refresh(now.Add(time.Minute)) || task.state.Progress != 59 || task.refresh(now.Add(time.Hour)) {
		t.Fatalf("elapsed time advanced past the current step: %+v", task.state)
	}
	write(`{"runId":"demo","status":"waiting","completed":2,"total":5,"requestId":"one","params":{"limit":3}}`)
	if !task.refresh(now) || task.state.Progress != 40 || task.state.Estimated {
		t.Fatalf("unexpected checkpoint: %+v", task.state)
	}
	reply := taskReply{RunID: "demo", RequestID: "one", Params: map[string]any{"limit": float64(2)}}
	if task.respond(reply) == nil {
		t.Fatal("accepted response outside action")
	}
	task.inAction = true
	for _, invalid := range []taskReply{
		{RunID: "old", RequestID: "one", Params: reply.Params},
		{RunID: "demo", RequestID: "two", Params: reply.Params},
		{RunID: "demo", RequestID: "one", Params: map[string]any{"limit": "two"}},
	} {
		if task.respond(invalid) == nil {
			t.Fatalf("accepted invalid reply %+v", invalid)
		}
	}
	if err := task.respond(reply); err != nil {
		t.Fatal(err)
	}
	if task.respond(reply) == nil {
		t.Fatal("duplicate reply accepted")
	}
	reopened := taskBridge{dir: dir, inAction: true}
	if !reopened.refresh(now) || !reopened.state.Submitted || reopened.respond(reply) == nil {
		t.Fatal("a restart lost the submitted state")
	}
	write(`{"runId":"demo","status":"waiting","completed":3,"total":5,"requestId":"two"}`)
	if reopened.respond(reply) == nil || reopened.state.Submitted {
		t.Fatal("stale click submitted a new checkpoint")
	}
	write(`{`)
	if !task.refresh(now) || task.state.Status != "invalid" || task.refresh(now) {
		t.Fatal("malformed state must report one error")
	}
	write(`{"runId":"demo","status":"completed","total":5}`)
	if !task.refresh(now) || task.state.Progress != 100 || task.state.Completed != 5 {
		t.Fatal("valid file did not recover after bad JSON")
	}
	if err := os.Remove(filepath.Join(dir, "task.json")); err != nil {
		t.Fatal(err)
	}
	if !task.refresh(now) || task.state.Status != "" || task.refresh(now) {
		t.Fatal("deleted task did not return to idle")
	}
}

func TestTaskAccessAndLifecycle(t *testing.T) {
	plain := Spec{ID: "plain", Script: `export default {render(){return {tray:{title:typeof $metrix.task}}}}`}
	dir := t.TempDir()
	inst, err := NewInstance(plain, Options{TaskDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().Tray.Title != "undefined" || inst.task != nil {
		t.Fatal("task access without permission")
	}
	inst.Close()
	spec, err := Parse(taskBoardSource)
	if err != nil {
		t.Fatal(err)
	}
	for range 12 {
		inst, err = NewInstance(spec, Options{TaskDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		inst.Close()
	}
	for _, invalid := range []string{
		`{"runId":"demo","status":"waiting","total":1}`,
		`{"runId":"demo","status":"running","completed":6,"total":5}`,
		`{"runId":"demo","status":"running","total":1,"params":{"value":[]}}`,
	} {
		if instance, err := NewInstance(spec, Options{MockTask: json.RawMessage(invalid)}); err == nil {
			instance.Close()
			t.Fatalf("accepted %s", invalid)
		}
	}
}
