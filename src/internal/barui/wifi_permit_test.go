package barui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestQRCodeEncodingVersionsAndFinder(t *testing.T) {
	shortMat, ok := encodeQR("Hello", qrECL)
	if !ok || shortMat.size != 21 {
		t.Fatalf("expected Version 1 (21x21) for short string, got ok=%v size=%d", ok, shortMat.size)
	}
	// Verify top-left 7x7 finder outer border is dark and center 3x3 is dark.
	if !shortMat.at(0, 0) || !shortMat.at(6, 0) || !shortMat.at(3, 3) || shortMat.at(1, 1) {
		t.Fatalf("invalid top-left finder pattern in QR matrix")
	}

	// Verify typical plain-text Wi-Fi permit payload (~190 bytes) encodes cleanly into a valid higher version.
	payload := strings.Join([]string{
		"[WLAN ENTRY PERMIT]",
		"SSID: Office-5G-Pro",
		"IP: 10.0.0.127",
		"GW: 10.0.0.1 (en0)",
		"CH: 161 (5GHz, 80MHz)",
		"SIG: -44 dBm / 1200 Mbps",
		"SEC: WPA2 / 802.11ax",
		"MAC: C6:C9:C6:41:78:9B",
		"AT: 2026-12-03 23:18",
	}, "\n")
	longMat, ok := encodeQR(payload, qrECL)
	if !ok || longMat.size < 45 {
		t.Fatalf("expected valid higher-version QR for Wi-Fi payload, got ok=%v size=%d", ok, longMat.size)
	}
}

func TestWiFiPermitTemplateRenderAndScreenshots(t *testing.T) {
	tpl, ok := bar.TemplateByID("wifi-permit")
	if !ok {
		t.Fatal("missing wifi-permit bar template")
	}
	sp, snap0, warnings, err := bar.CheckRender(tpl.Source, "zh")
	if err != nil {
		t.Fatalf("CheckRender wifi-permit: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("unexpected warnings on wifi-permit: %v", warnings)
	}
	if snap0.Panel == nil {
		t.Fatal("expected non-nil panel for wifi-permit")
	}

	inst, err := bar.NewInstance(sp, bar.Options{
		DataDir: t.TempDir(),
		Offline: true,
		Lang:    "zh",
	})
	if err != nil {
		t.Fatalf("NewInstance wifi-permit: %v", err)
	}
	defer inst.Close()

	if !inst.WaitIdle(5 * time.Second) {
		t.Fatal("wifi-permit WaitIdle timed out")
	}

	renderWithTheme := func(dark bool) *ui.Tester {
		th := ThemeFor(dark, false)
		return ui.NewTester(func(c *ui.Context) {
			RenderPanel(c, inst.Snapshot(), th, RenderOptions{
				Width:    316,
				Material: "glass",
				OnAction: func(aid string) {
					_, _ = inst.InvokeActionSync(aid, 3*time.Second)
				},
				OnActionArg: func(aid string, arg any) {
					_, _ = inst.InvokeActionSyncWithArg(aid, arg, 3*time.Second)
				},
			})
		}, 340, 500)
	}

	ttLight := renderWithTheme(false)
	ttLight.Frame()
	ttLight.Frame()
	saveBarTestPNG(t, ttLight, "28-bar-wifi-permit-light")

	ttDark := renderWithTheme(true)
	ttDark.Frame()
	ttDark.Frame()
	saveBarTestPNG(t, ttDark, "28-bar-wifi-permit-dark")

	// Verify key permit copy is rendered.
	joined := strings.Join(ttLight.Texts(), " ")
	for _, want := range []string{"ENTRY PERMISSION", "LOCAL AREA NETWORK AUTHORITY", "DEVICE-MAC", "TEXT QR"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in rendered wifi-permit texts, got: %s", want, joined)
		}
	}
}
