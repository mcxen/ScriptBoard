package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/feed"
)

func TestAndroidAuditShellPermissionDesktopOnly(t *testing.T) {
	wPing := community.Widget{
		ID:          "sb-ping-bar",
		Kind:        "bar",
		Name:        "Ping 网络延迟监控",
		Permissions: []string{"shell"},
	}
	wWifi := community.Widget{
		ID:          "wifi-permit",
		Kind:        "bar",
		Name:        "Wi-Fi 通行证",
		Permissions: []string{"shell", "storage"},
	}
	for _, w := range []community.Widget{wPing, wWifi} {
		resolved := communityIndexSpec(w)
		if resolved.SupportsOS(caps.Android) || resolved.SupportsOS(caps.IOS) {
			t.Fatalf("%s with shell permission should not support mobile, got platforms=%v", w.ID, resolved.Platforms)
		}
		if !resolved.SupportsOS(caps.MacOS) || !resolved.SupportsOS(caps.Linux) || !resolved.SupportsOS(caps.Windows) {
			t.Fatalf("%s should remain supported on desktop, got platforms=%v", w.ID, resolved.Platforms)
		}
	}
}

func TestAndroidAuditSaveDialogBytesUsesSAFOnMobile(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })

	orig := saveCopyFn
	t.Cleanup(func() { saveCopyFn = orig })

	var gotName string
	var gotData string
	var gotTmpPath string
	saveCopyFn = func(path, name string) (string, error) {
		gotTmpPath = path
		gotName = name
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		gotData = string(raw)
		return "content://documents/primary/export/" + name, nil
	}

	out, err := saveDialogBytes(mygo.SaveDialogOptions{
		Title:       "导出 CSV",
		DefaultPath: "/ignored/dir/demo.csv",
	}, []byte("\xef\xbb\xbfa,b\n1,2\n"))
	if err != nil {
		t.Fatalf("saveDialogBytes mobile failed: %v", err)
	}
	if gotName != "demo.csv" {
		t.Fatalf("SaveCopy name = %q, want demo.csv", gotName)
	}
	if !strings.Contains(gotData, "a,b\n1,2\n") {
		t.Fatalf("SaveCopy file content mismatch: %q", gotData)
	}
	if !strings.HasPrefix(out, "content://") {
		t.Fatalf("returned path = %q, want content:// URI", out)
	}
	if _, statErr := os.Stat(gotTmpPath); !os.IsNotExist(statErr) {
		t.Fatalf("expected temp export file %q to be cleaned up", gotTmpPath)
	}
}

func TestAndroidAuditTabletHidesDesktopWindowControlsAndSettings(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })

	if hasWindowControls() {
		t.Fatal("hasWindowControls() must be false on mobile")
	}
	if hasTrafficInset() {
		t.Fatal("hasTrafficInset() must be false on mobile")
	}
	if !isValidRestorableRoute("/credentials") {
		t.Fatal("expected /credentials to be restorable on mobile")
	}

	a := newTestApp(t)
	a.now = func() time.Time { return time.Date(2026, 12, 28, 10, 0, 0, 0, time.Local) }
	// Tablet / landscape width >= compactWidth (640) must NOT render desktop window close buttons.
	tt := ui.NewTester(a.view, 900, 700)
	settle(tt)
	for _, label := range []string{"最小化", "最大化", "关闭"} {
		if _, found := tt.AccessNamed(label); found {
			t.Fatalf("unexpected desktop window button %q on mobile tablet viewport", label)
		}
	}

	// Settings on mobile must hide desktop-only floating bar and desktop quit rows.
	a.router.Replace("/settings")
	settle(tt)
	for _, txt := range tt.Texts() {
		if txt == "桌面悬浮条" {
			t.Fatal("unexpected 桌面悬浮条 setting on mobile")
		}
	}
	a.settingsTab = "about"
	a.bump()
	settle(tt)
	for _, txt := range tt.Texts() {
		if txt == "退出应用" {
			t.Fatal("unexpected desktop 退出应用 row on mobile")
		}
	}
}

func TestAndroidAuditExecFeedBlockedOnMobile(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })

	req := feed.Request{URL: "exec:echo hello"}
	if err := req.Validate(); err == nil {
		t.Fatal("expected exec Request.Validate to reject on mobile")
	}
	mux := feed.Mux{AllowExec: func() bool { return true }}
	if _, err := mux.Fetch(context.Background(), req); err == nil {
		t.Fatal("expected exec Mux.Fetch to reject on mobile")
	}
}

func TestAndroidAuditPreviewCapAndHomeLayoutCache(t *testing.T) {
	caps.SetPlatform(caps.Mobile)
	t.Cleanup(func() { caps.SetPlatform("") })

	if got := commPreviewLimit(); got != commPreviewCacheLimitMobile {
		t.Fatalf("commPreviewLimit() on mobile = %d, want %d", got, commPreviewCacheLimitMobile)
	}

	a := newTestApp(t)
	a.width, a.height, a.compact = 390, 844, true
	rows1, ids1 := a.homeLayoutItems(nil)
	if !a.homeLayout.valid || len(ids1) == 0 || len(rows1) == 0 {
		t.Fatalf("expected valid populated homeLayout cache, valid=%v ids=%d", a.homeLayout.valid, len(ids1))
	}
	_, _, _, w1, ok := a.homeCardGeometry(nil, ids1[0])
	if !ok || w1 <= 0 {
		t.Fatalf("homeCardGeometry(%q) failed: ok=%v w=%.1f", ids1[0], ok, w1)
	}
	a.bump()
	if a.homeLayout.valid {
		t.Fatal("expected a.bump() to invalidate homeLayout cache")
	}
}
