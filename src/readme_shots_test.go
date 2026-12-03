package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestGenerateLiveReadmeScreenshots renders fresh online screenshots of the
// latest ScriptBoard UI (with real live network data) into docs/images/ when
// SB_LIVE_SHOTS=1 is set.
func TestGenerateLiveReadmeScreenshots(t *testing.T) {
	if os.Getenv("SB_LIVE_SHOTS") != "1" {
		t.Skip("set SB_LIVE_SHOTS=1 to capture live online README screenshots")
	}
	t.Cleanup(func() {
		setLang(langZH)
		setThemeMode(themeSystem)
		setSkin(skinDefault)
	})

	a, err := newApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeBarInstances)
	// Ensure online mode so all built-in widgets fetch real live data.
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)

	saveDocPNG := func(tt *ui.Tester, name string) {
		t.Helper()
		settle(tt)
		dir := filepath.Join("..", "docs", "images")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	// Wait briefly for any async image downloads (e.g. Bing wallpaper) or bar probes.
	waitLive := func(tt *ui.Tester, d time.Duration) {
		deadline := time.Now().Add(d)
		for time.Now().Before(deadline) {
			tt.Frame()
			time.Sleep(150 * time.Millisecond)
		}
		settle(tt)
	}

	tt := ui.NewTester(a.view, 1340, 880)
	setThemeMode(themeLight)
	settle(tt)
	waitLive(tt, 2*time.Second)

	// 1. Live Home (Light Paper & Ink)
	saveDocPNG(tt, "readme-home-light")

	// 2. Live Home (Dark Charcoal Ink)
	setThemeMode(themeDark)
	settle(tt)
	saveDocPNG(tt, "readme-home-dark")
	setThemeMode(themeLight)
	settle(tt)

	// 3. Live Network Diagnostics Home View ("网络排查" — IP Bento + Ping Monitor .bar)
	click(t, tt, "网络排查")
	if inst, ok := a.barInsts["sb-ping"]; ok && inst != nil {
		inst.WaitIdle(6 * time.Second)
	}
	waitLive(tt, 2*time.Second)
	for _, bst := range a.bentoViews {
		bst.masked = true
	}
	settle(tt)
	saveDocPNG(tt, "readme-home-network")

	// Back to Overview view
	click(t, tt, "总览")
	settle(tt)

	// 4. Full-screen live chart view (Live FX · 30 days)
	a.router.Push("/full/fx")
	waitLive(tt, 1*time.Second)
	click(t, tt, "30 天")
	waitLive(tt, 1*time.Second)
	saveDocPNG(tt, "readme-full-fx")

	// 5. Component Manager multi-row categorized directory (/edit)
	a.router.Replace("/edit")
	settle(tt)
	saveDocPNG(tt, "readme-component-list")

	// 6. Component Detail with new top-right Lucide icon toolbar + Dual preview (Gold KV)
	a.openEditor("gold-kv")
	a.editorRouteID = "gold-kv"
	a.router.Push("/edit/gold-kv")
	waitLive(tt, 1500*time.Millisecond)
	a.visual.previewSize = 3 // 双览 (Home card + Menu bar panel)
	settle(tt)
	saveDocPNG(tt, "readme-component-detail")

	// 7. Component Detail Source mode
	click(t, tt, "源码")
	settle(tt)
	saveDocPNG(tt, "readme-component-source")
	a.editMode = 0

	// 8. Menu Bar Manager Studio (/bar/sb-ping)
	a.router.Replace("/bar/sb-ping")
	if inst, ok := a.barInsts["sb-ping"]; ok && inst != nil {
		inst.WaitIdle(6 * time.Second)
	}
	waitLive(tt, 1500*time.Millisecond)
	saveDocPNG(tt, "readme-bar-studio")

	// 9. Classic Mac OS 9 skin with live data
	a.router.Replace("/")
	setSkin(skinMac9)
	settle(tt)
	saveDocPNG(tt, "readme-mac9-home")
}

// TestGenerateLiveCommunityScreenshot connects to the live open GitHub-backed
// marketplace (https://scriptboard.pages.dev) and captures docs/images/readme-community-market.png.
func TestGenerateLiveCommunityScreenshot(t *testing.T) {
	if os.Getenv("SB_LIVE_SHOTS") == "" {
		t.Skip("set SB_LIVE_SHOTS=1 to capture live community screenshot")
	}
	dir := t.TempDir()
	a, err := newApp(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a.closeBarInstances()
		setSkin(skinDefault)
		setLang(langZH)
	})
	a.set.Offline = false
	_ = a.store.SetSettings(a.set)
	a.router.Replace("/community")
	tt := ui.NewTester(a.view, 1280, 820)
	settle(tt)
	settle(tt)
	if a.comm.err != "" {
		t.Fatalf("live community error: %s", a.comm.err)
	}
	if len(a.comm.items) == 0 {
		t.Fatalf("expected live community items > 0")
	}
	t.Logf("loaded %d live widgets from %s", len(a.comm.items), a.comm.repo)
	f, err := os.Create(filepath.Join("..", "docs", "images", "readme-community-market.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
