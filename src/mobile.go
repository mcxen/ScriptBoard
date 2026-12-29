package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/store"
)

// isMobile reports whether the app is running on a phone or tablet (iOS or Android).
// Keep isAndroid() solely for Android-specific APK self-updates.
func isMobile() bool { return caps.Platform() == caps.Mobile }

// saveCopyFn allows tests to stub mygo.Dialog.SaveCopy without a mobile runtime.
var saveCopyFn = mygo.Dialog.SaveCopy

// saveDialogBytes writes data to a user-selected file on desktop, or writes to
// a temporary file and exports it via mygo.Dialog.SaveCopy (Android SAF / iOS Files) on mobile.
func saveDialogBytes(opts mygo.SaveDialogOptions, data []byte) (string, error) {
	if isMobile() {
		name := filepath.Base(strings.TrimSpace(opts.DefaultPath))
		if name == "" || name == "." || name == string(filepath.Separator) {
			name = "export"
		}
		tmpDir, err := os.MkdirTemp("", "sb-export-*")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmpDir)
		tmpPath := filepath.Join(tmpDir, name)
		if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
			return "", err
		}
		return saveCopyFn(tmpPath, name)
	}
	path, err := mygo.Dialog.Save(opts)
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

func (a *app) setPaused(paused bool) {
	a.paused.Store(paused)
}

func (a *app) isPaused() bool {
	return a.paused.Load()
}

// onMemoryWarning releases non-essential decoded image and preview caches when
// iOS or Android signals memory pressure. Cached artifacts remain on disk or in
// the embedded snapshot and reload lazily on demand.
func (a *app) onMemoryWarning() {
	a.clearBitmapCache()
	barui.ClearImageCache()
	if len(a.comm.previews) > 0 {
		clear(a.comm.previews)
	}
	a.comm.previewOrder = a.comm.previewOrder[:0]
	if a.router == nil || !strings.HasPrefix(a.router.Path(), "/community/") {
		a.closeCommunitySandbox()
	}
	if len(a.shown) > 16 {
		clear(a.shown)
	}
}

func (a *app) hapticSelection() {
	if a.win != nil && isMobile() {
		mygo.Haptics.Selection()
	}
}

func (a *app) hapticLight() {
	if a.win != nil && isMobile() {
		mygo.Haptics.Light()
	}
}

func (a *app) hapticMedium() {
	if a.win != nil && isMobile() {
		mygo.Haptics.Medium()
	}
}

func (a *app) hapticSuccess() {
	if a.win != nil && isMobile() {
		mygo.Haptics.Success()
	}
}

func (a *app) hapticError() {
	if a.win != nil && isMobile() {
		mygo.Haptics.Error()
	}
}

// systemBarStyle picks the status/navigation bar icon brightness for the active
// theme mode and skin so mobile system icons remain readable over the page.
func systemBarStyle(themeMode string, macSkin, dark bool) mygo.BarStyle {
	if themeMode == themeSystem && !macSkin {
		return mygo.BarStyleAuto
	}
	if dark {
		return mygo.BarStyleLight
	}
	return mygo.BarStyleDark
}

func (a *app) syncSystemBars(dark bool) {
	if a.win == nil || !isMobile() {
		return
	}
	want := systemBarStyle(curThemeMode(), isMac(), dark)
	if want != a.lastBarStyle {
		mygo.SystemBars.SetStyle(want)
		a.lastBarStyle = want
	}
}

// shareContent opens the OS native share sheet on mobile (or calls a.shareFn in tests).
func (a *app) shareContent(opts mygo.ShareOptions, statusOK string) {
	fn := a.shareFn
	if fn == nil {
		if a.win == nil {
			a.status = tr("分享失败：") + errors.ErrUnsupported.Error()
			return
		}
		fn = mygo.Share
	}
	a.background(func() (string, error) {
		return "", fn(opts)
	}, func(_ string, err error) {
		if err != nil {
			a.status = tr("分享失败：") + err.Error()
			a.hapticError()
			return
		}
		if statusOK != "" {
			a.status = statusOK
		}
		a.hapticSuccess()
	})
}

func (a *app) shareScript(sc store.Script) {
	if a.canShareWidget(sc.CommunityID) {
		a.shareInstalledWidget(sc.CommunityID)
		return
	}
	a.shareContent(mygo.ShareOptions{Text: exportScript(sc)}, "")
}

type savedMobileState struct {
	Path        string `json:"path,omitempty"`
	SettingsTab string `json:"settingsTab,omitempty"`
	EditTab     int    `json:"editTab,omitempty"`
}

func (a *app) encodeAppState() []byte {
	a.flushSettings()
	data, err := json.Marshal(savedMobileState{
		Path:        a.router.Path(),
		SettingsTab: a.settingsTab,
		EditTab:     a.editTab,
	})
	if err != nil {
		return nil
	}
	return data
}

func isValidRestorableRoute(path string) bool {
	if path == "" || path == "/" {
		return false
	}
	switch {
	case path == "/edit",
		strings.HasPrefix(path, "/edit/"),
		path == "/bar",
		path == "/devices",
		strings.HasPrefix(path, "/bar/"),
		strings.HasPrefix(path, "/full/"),
		path == "/feeds",
		path == "/commands",
		path == "/credentials",
		path == "/community",
		strings.HasPrefix(path, "/community/"),
		path == "/settings":
		return true
	default:
		return false
	}
}

func (a *app) restoreAppState(data []byte) {
	var s savedMobileState
	if err := json.Unmarshal(data, &s); err != nil {
		return
	}
	if s.SettingsTab != "" {
		a.settingsTab = settingsTabByKey(s.SettingsTab).key
	}
	if s.EditTab >= 0 && s.EditTab <= 2 {
		a.editTab = s.EditTab
	}
	if isValidRestorableRoute(s.Path) {
		a.router.Replace(s.Path)
	}
}
