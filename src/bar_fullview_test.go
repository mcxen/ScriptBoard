package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

func TestRhythmFlyoutHeight(t *testing.T) {
	board := newTestApp(t)
	t.Cleanup(board.closeBarInstances)
	script, _ := board.store.Script("sb-rhythm")
	inst, spec, err := board.ensureBarInstance(script)
	if err != nil {
		t.Fatal(err)
	}
	if !inst.WaitIdle(3 * time.Second) {
		t.Fatal("Rhythm did not settle")
	}
	view := newBarViewport(inst, 512)
	for _, vibrant := range []bool{true, false} {
		measured := 0
		view.resize = func(height int) { measured = height }
		tester := ui.NewTester(func() {
			board.barRenderFlyout(inst.Snapshot(), barui.ThemeFor(true, vibrant), view, spec.Material, "barui:sb-rhythm:flyout", inst)
		}, float32(view.width), 512)
		settle(tester)
		if measured <= 0 || measured >= 512 {
			t.Fatalf("vibrancy=%v: expected content height below 512, got %d", vibrant, measured)
		}
		height := measured
		tester.Resize(float32(view.width), float32(height))
		settle(tester)
		scroll := board.scrollState("barui:sb-rhythm:flyout:panel")
		if measured != height || scroll.MaxY() > 0 {
			t.Fatalf("vibrancy=%v: panel did not fit after resizing to %d", vibrant, height)
		}
		tester.Resize(float32(view.width), float32(height-2))
		settle(tester)
		if scroll.MaxY() == 0 {
			t.Fatalf("vibrancy=%v: panel had at least 2 points of unused height", vibrant)
		}
	}
}

func TestRhythmBuiltinUpgrade(t *testing.T) {
	board := newTestApp(t)
	script, _ := board.store.Script("sb-rhythm")
	previous := strings.Replace(bar.BuiltinRhythmBar, `version="1.1.2"`, `version="1.1.0"`, 1)
	previous = strings.Replace(previous, "        preferredHeight: 387,\n        dynamicHeight: true,\n", "", 1)
	previous = strings.Replace(previous, `lang = !env || !env.lang || env.lang === "zh" ? "zh" : "en";`, `lang = env && env.lang === "en" ? "en" : "zh";`, 1)
	for _, source := range []string{previous, strings.Replace(previous, "Daily rhythm", "My rhythm", 1)} {
		script.Source = source
		script.Name = "My Rhythm"
		if err := board.store.SaveScript(script); err != nil {
			t.Fatal(err)
		}
		if err := board.ensureBuiltinBars(); err != nil {
			t.Fatal(err)
		}
		got, _ := board.store.Script(script.ID)
		want := source
		if source == previous {
			want = bar.BuiltinRhythmBar
		}
		if got.Source != want || got.Name != script.Name {
			t.Fatalf("unexpected Rhythm upgrade result for customized=%v", source != previous)
		}
	}
}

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
