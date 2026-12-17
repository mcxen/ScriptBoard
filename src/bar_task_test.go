package main

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestTaskBoardPythonCheckpoint(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 unavailable")
	}
	host := newTestApp(t)
	host.ensureRev()
	tpl, _ := bar.TemplateByID("task-board")
	script, err := host.importBarSource(tpl.Source)
	if err != nil {
		t.Fatal(err)
	}
	inst, _, err := host.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	view := newBarViewport(inst, 512)
	height := view.height
	view.resize = panelHeightUpdater(height, func(next int) { height = next })
	tt := ui.NewTester(func() {
		host.barFlyoutView(script.ID, view, ui.NewSignal(false))
	}, float32(view.width), float32(height))
	wait := func(label string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			settle(tt)
			tt.Resize(float32(view.width), float32(height))
			settle(tt)
			if _, found := tt.Find(label); found {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("missing %q, got %v, error %q", label, tt.Texts(), inst.Snapshot().Error)
	}
	wait("等待任务")
	taskPath := filepath.Join(bar.ComponentDataDir(host.dataDir, script.ID), "task.json")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "../docs/examples/task_board.py", "--task-file", taskPath, "--seconds", "0.6", "--timeout", "8")
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
		t.Log(output.String())
	}()
	wait("执行中")
	wait("继续执行")
	if tray := inst.Snapshot().Tray; tray.Progress == nil || *tray.Progress != 40 {
		t.Fatalf("unexpected checkpoint tray: %+v", tray)
	}
	savePNG(t, tt, "task-board-waiting")
	label, ok := tt.Find("结果数量")
	if !ok {
		t.Fatal("missing limit input")
	}
	tt.ClickAt(ui.Point{X: label.X + 15, Y: label.Y + label.H + 16})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2")
	navStep(host, tt)
	click(t, tt, "从大到小排序")
	navStep(host, tt)
	click(t, tt, "继续执行")
	if err := cmd.Wait(); err != nil {
		t.Fatalf("python: %v", err)
	}
	wait("已完成")
	requireText(t, tt, "结果为 [2, 3]")
	if tray := inst.Snapshot().Tray; tray.Progress == nil || *tray.Progress != 100 || tray.Title != "100%" {
		t.Fatalf("unexpected completed tray: %+v", tray)
	}
	savePNG(t, tt, "task-board-done")
}
