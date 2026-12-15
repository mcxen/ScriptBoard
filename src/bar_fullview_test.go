package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func waitForText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !tt.HasText(want) {
		time.Sleep(10 * time.Millisecond)
		settle(tt)
	}
	requireText(t, tt, want)
}

func TestRhythmBarFullDetailView(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1280, 900)
	settle(tt)

	sc, ok := a.store.Script("sb-rhythm")
	if !ok {
		t.Fatal("missing seeded sb-rhythm bar")
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		t.Fatal(err)
	}
	openID := ""
	for _, action := range bar.CollectActions(inst.Snapshot()) {
		if action.Type == "Button" && action.Text == "统计详情" {
			openID = action.ID
			break
		}
	}
	if openID == "" {
		t.Fatalf("missing custom detail action: %+v", bar.CollectActions(inst.Snapshot()))
	}
	inst.ActionsFor(inst.Snapshot())(openID, nil)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.router.Path() != "/full/sb-rhythm" {
		time.Sleep(10 * time.Millisecond)
		settle(tt)
	}
	if a.router.Path() != "/full/sb-rhythm" {
		t.Fatalf("openDetail path = %q, want /full/sb-rhythm", a.router.Path())
	}
	settle(tt)
	settle(tt)

	requireText(t, tt, "节律统计")
	requireText(t, tt, "喝水曲线")
	requireText(t, tt, "站立节律")
	requireText(t, tt, "连续达标")
	requireText(t, tt, "近 7 天节奏")

	click(t, tt, "+250 ml")
	if inst, ok := a.barInsts["sb-rhythm"]; !ok || inst == nil {
		t.Fatal("missing rhythm bar instance")
	} else {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && inst.Snapshot().Tray.Title != "1/8 · 0/6" {
			time.Sleep(10 * time.Millisecond)
			settle(tt)
		}
		if got := inst.Snapshot().Tray.Title; got != "1/8 · 0/6" {
			t.Fatalf("tray title after logging from full detail = %q, want 1/8 · 0/6", got)
		}
	}

	click(t, tt, "月历")
	waitForText(t, tt, "本月节律")
	savePNG(t, tt, "37-rhythm-calendar")
	click(t, tt, "明细")
	waitForText(t, tt, "最近 14 天记录")
	savePNG(t, tt, "37-rhythm-detail")

	click(t, tt, "曲线")
	setLang(langEN)
	settle(tt)
	requireText(t, tt, "Rhythm insights")
	requireText(t, tt, "Water curve")
	savePNG(t, tt, "37-rhythm-detail-en")
}

func TestRhythmBarFullDetailPhone(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 390, 844)
	settle(tt)
	a.router.Push("/full/sb-rhythm")
	settle(tt)
	settle(tt)
	requireText(t, tt, "节律统计")
	requireText(t, tt, "喝水曲线")
	requireText(t, tt, "站立节律")
	savePNG(t, tt, "37-rhythm-detail-phone")
}
