package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
)

func TestFirstRunWelcomeAndUpgradeBehavior(t *testing.T) {
	resetSkin(t)
	setAccentColor(accentPrussian)
	t.Cleanup(func() { setAccentColor(accentPrussian) })

	// 1. Brand-new non-offline app starts at /welcome.
	dir := t.TempDir()
	a, err := newApp(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate network failure / offline after construction so no background fetch lingers.
	a.set.Offline = true
	if got := a.router.Path(); got != "/welcome" {
		t.Fatalf("fresh launch route = %q, want /welcome", got)
	}
	if a.store.Settings().Onboarded {
		t.Fatal("fresh store should not be marked onboarded before completing guide")
	}

	// Complete onboarding and re-open: should start at /.
	a.completeOnboarding(false)
	a.closeHeadless()
	a2, err := newApp(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer a2.closeHeadless()
	if got := a2.router.Path(); got != "/" {
		t.Fatalf("onboarded launch route = %q, want /", got)
	}

	// 2. Upgraded pre-existing store (Seeded=true, Onboarded=false in JSON) skips /welcome.
	legacyDir := t.TempDir()
	legacyApp, err := newApp(legacyDir, true) // headless test offline=true seeds store without Onboarded
	if err != nil {
		t.Fatal(err)
	}
	st := legacyApp.store.Settings()
	st.Onboarded = false
	st.Offline = false
	if err := legacyApp.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	legacyApp.closeHeadless()

	upgraded, err := newApp(legacyDir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.closeHeadless()
	if !upgraded.store.Settings().Onboarded {
		t.Fatal("pre-existing seeded store should auto-mark Onboarded on upgrade")
	}
	if got := upgraded.router.Path(); got != "/" {
		t.Fatalf("upgraded store launch route = %q, want /", got)
	}
}

func TestWelcomeWizardFlowAndAccentColors(t *testing.T) {
	resetSkin(t)
	setAccentColor(accentPrussian)
	t.Cleanup(func() { setAccentColor(accentPrussian) })

	a := newTestApp(t)
	a.comm.loaded = true
	a.comm.items = []community.Widget{
		{ID: "demo-weather", Name: "Demo Weather", Icon: "cloud-sun", Description: "Weather card", File: "widgets/demo-weather.sba"},
		{ID: "demo-clock", Name: "World Clock", Icon: "clock", Description: "Multi-timezone bar", File: "widgets/demo-clock.sba"},
	}

	tt := ui.NewTester(a.view, 1100, 760)
	a.openWelcomeGuide()
	settle(tt)

	requireText(t, tt, "欢迎使用 ScriptBoard")
	requireText(t, tt, "选择你喜欢的主题强调色")
	click(t, tt, "松石绿")
	settle(tt)
	if got := a.store.Settings().AccentColor; got != accentEmerald {
		t.Fatalf("stored AccentColor = %q, want %q", got, accentEmerald)
	}
	if curAccentColor() != accentEmerald {
		t.Fatalf("curAccentColor() = %q, want %q", curAccentColor(), accentEmerald)
	}

	// Render Step 1 QA screenshot if dir exists.
	writeQAShot(t, tt, "onboarding_step1_light.png")

	// Move to Step 2 (Community Widgets)
	click(t, tt, "下一步：精选组件")
	settle(tt)
	requireText(t, tt, "挑选精选社区组件")
	requireText(t, tt, "跳过此步")

	// Simulate network failure state & confirm skip button always works cleanly.
	a.set.Offline = false
	a.comm.items = nil
	a.comm.err = "network timeout"
	a.bump()
	settle(tt)
	requireText(t, tt, "重试加载")
	click(t, tt, "跳过此步")
	settle(tt)

	// Step 3 (Appearance & Skin)
	requireText(t, tt, "配置界面外观与风格")
	click(t, tt, "深色")
	settle(tt)
	if a.store.Settings().ThemeMode != themeDark {
		t.Fatalf("stored ThemeMode = %q, want dark", a.store.Settings().ThemeMode)
	}
	writeQAShot(t, tt, "onboarding_step3_dark.png")

	click(t, tt, "Mac OS 9")
	settle(tt)
	if curSkin() != skinMac9 {
		t.Fatalf("curSkin() = %q, want mac9", curSkin())
	}

	click(t, tt, "完成并进入首页")
	settle(tt)
	if !a.store.Settings().Onboarded {
		t.Fatal("Onboarded should be persisted after clicking finish")
	}
	if got := a.router.Path(); got != "/" {
		t.Fatalf("after finish route = %q, want /", got)
	}
}

func TestCommunityAndEditAgentGuideModal(t *testing.T) {
	resetSkin(t)
	a := newTestApp(t)
	var copied string
	origCopy := copyText
	copyText = func(s string) { copied = s }
	t.Cleanup(func() { copyText = origCopy })

	tt := ui.NewTester(a.view, 1180, 780)
	settle(tt)

	// Test ? help button on Community page.
	click(t, tt, "社区")
	click(t, tt, "想要更多组件？查看 AI Agent 生成指南")

	requireText(t, tt, "想要更多组件吗？")
	for _, brand := range []string{"Claude Code", "Cursor", "Codex", "Gemini", "Antigravity", "Windsurf", "Copilot", "WorkBuddy", "千问办公", "豆包工作"} {
		requireText(t, tt, brand)
	}
	writeQAShot(t, tt, "agent_guide_modal_light.png")

	click(t, tt, "开启 MCP 并复制提示词")
	if !a.store.Settings().MCP.Enabled {
		t.Fatal("expected MCP server to be enabled after clicking 开启 MCP 并复制提示词")
	}
	if !strings.Contains(copied, "bar_design_brief") || !strings.Contains(copied, "Authorization: Bearer ") {
		t.Fatalf("copied prompt missing MCP guide details: %q", copied)
	}

	// Close modal, go to /edit, and verify ? help button there too.
	click(t, tt, "关闭")
	absent(t, tt, "想要更多组件吗？")

	click(t, tt, "组件")
	click(t, tt, "想要更多组件？查看 AI Agent 生成指南")
	requireText(t, tt, "想要更多组件吗？")
}

func writeQAShot(t *testing.T, tt *ui.Tester, filename string) {
	t.Helper()
	settle(tt)
	dir := os.Getenv("SB_QA_SHOT_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, filename))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatalf("encode %s: %v", filename, err)
	}
}
