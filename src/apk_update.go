package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/mod/semver"
)

// On Android mygo's updater does nothing: a phone installs an update only when
// the user installs the APK by hand. So the app looks for the newest release
// itself, when it starts and when the user asks, and offers its APK; the user
// taps it, and installs.

// androidLatestURL is GitHub's address of the newest release. It redirects to
// the release's tag, which names the version.
const androidLatestURL = "https://github.com/" + updateRepo + "/releases/latest"

// apkRelease is the newest release: its version and the address of its APK.
type apkRelease struct {
	Version string
	URL     string
}

func isAndroid() bool { return runtime.GOOS == "android" }

func newerVersion(a, b string) bool {
	return semver.Compare(versionTag(a), versionTag(b)) > 0
}

func apkName(tag string) string {
	return "scriptboard-" + strings.TrimPrefix(tag, "v") + ".apk"
}

func apkForTag(tag string) apkRelease {
	return apkRelease{
		Version: strings.TrimPrefix(tag, "v"),
		URL:     updateDownload + tag + "/" + apkName(tag),
	}
}

// latestAPK reads the newest release from the address base (GitHub's, or a
// test's): the redirect's Location names the tag, and the APK is named after
// the version, as the release workflow names it.
func latestAPK(ctx context.Context, client *http.Client, base string) (apkRelease, error) {
	if client == nil {
		client = http.DefaultClient
	}
	noFollow := *client
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base, nil)
	if err != nil {
		return apkRelease{}, err
	}
	resp, err := noFollow.Do(req)
	if err != nil {
		return apkRelease{}, err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	i := strings.LastIndex(loc, "/tag/")
	if i < 0 {
		return apkRelease{}, fmt.Errorf("no release found (HTTP %d)", resp.StatusCode)
	}
	tag := loc[i+len("/tag/"):]
	if !semver.IsValid(tag) || semver.Prerelease(tag) != "" {
		return apkRelease{}, errors.New("update: invalid stable release")
	}
	return apkForTag(tag), nil
}

// checkAPK asks for the newest release on a background goroutine: through the
// mirror for a Chinese user, GitHub otherwise, and GitHub when the mirror is
// down. The result is kept until the next check.
func (a *app) checkAPK() {
	if a.apkBusy {
		return
	}
	a.apkBusy = true
	beta := a.betaUpdates()
	useMirror := curLang() == langZH
	var rel apkRelease
	a.background(func() (string, error) {
		if beta {
			source := newMirrorSource()
			source.githubOnly = !useMirror
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			tag, err := source.betaTag(ctx, true)
			if err != nil {
				return "", err
			}
			rel = apkForTag(tag)
			return rel.Version, nil
		}
		bases := []string{androidLatestURL}
		if useMirror {
			bases = []string{updateMirror + androidLatestURL, androidLatestURL}
		}
		var err error
		for _, base := range bases {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			rel, err = latestAPK(ctx, a.client, base)
			cancel()
			if err == nil {
				return rel.Version, nil
			}
		}
		return "", err
	}, func(v string, err error) {
		a.apkBusy = false
		if beta != a.betaUpdates() {
			a.checkAPK()
			return
		}
		a.apkChecked = true
		a.apkErr = ""
		if err != nil {
			a.apkErr = err.Error()
			a.apkRel = nil
			return
		}
		a.apkRel = &rel
	})
}

// apkNewer is the newest release, when it is later than the running version.
func (a *app) apkNewer() *apkRelease {
	if a.apkRel == nil || !newerVersion(a.apkRel.Version, versionString()) {
		return nil
	}
	return a.apkRel
}

// androidUpdateLine says what the last check found.
func (a *app) androidUpdateLine() string {
	switch {
	case a.apkBusy:
		return tr("正在检查…")
	case a.apkErr != "":
		return tr("检查失败：") + a.apkErr
	case a.apkNewer() != nil:
		return tr("有新版本 ") + a.apkNewer().Version + tr("：下载 APK 后安装，安装会覆盖旧版本，数据保留。")
	case a.apkChecked:
		return tr("已是最新版本。")
	}
	return tr("还没有检查过。")
}

// androidRelease opens the APK of the newer release for the user to install.
func (a *app) androidRelease() {
	if r := a.apkNewer(); r != nil {
		if err := mygo.Shell.OpenExternal(r.URL); err != nil {
			a.apkErr = err.Error()
		}
	}
}
