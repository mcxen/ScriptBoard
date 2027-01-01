package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

// updateChoices are the update sources, in the order of the settings row:
// the key kept in Settings.UpdateSource and the label.
var updateChoices = []string{updateSourceAuto, updateSourceGitHub, updateSourceMirror}

// versionString is the version of the running build: what `mygo build` put
// in, or the source's own for a development build.
func versionString() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return appVersion
}

func (a *app) betaUpdates() bool {
	if a.set.BetaUpdates != nil {
		return *a.set.BetaUpdates
	}
	return isBetaVersion(versionString())
}

func (a *app) applyUpdateSettings() {
	mygo.Updater.SetPrereleases(a.betaUpdates())
	applyUpdateSource(a.set.UpdateSource)
}

func (a *app) setBetaUpdates(on bool) {
	a.set.BetaUpdates = &on
	a.persistSettings()
	if isAndroid() {
		a.apkRel, a.apkChecked, a.apkErr = nil, false, ""
		a.checkAPK()
		return
	}
	a.applyUpdateSettings()
}

// updateLine says whether this build can update itself, and what the last
// check found.
func updateLine() string {
	if !mygo.Updater.Enabled() {
		return tr("这个版本不能自己更新：它是开发版，或由包管理器安装。")
	}
	if v := updater.AvailableVersion(); v != "" && (mygo.Updater.Prereleases() || !isBetaVersion(v)) {
		return tr("有新版本 ") + v
	}
	if t := updater.LastCheck(); !t.IsZero() {
		return tr("上次检查：") + t.Local().Format("01-02 15:04")
	}
	return tr("还没有检查过。")
}

// updateGroup is the settings group for updates: the version, a check now,
// where updates come from, and the daily check.
func (a *app) updateGroup(compact bool) {
	betaRow := row{title: tr("接收 Beta 版更新"), note: tr("提前体验新功能，可能不稳定。关闭后只检查正式版，不会降级。"), control: func() {
		on := a.betaUpdates()
		toggle(&on, func() { a.setBetaUpdates(on) })
	}}
	if isAndroid() {
		// A phone has no updater of its own: it finds the newest APK, and the
		// user installs it.
		group(tr("更新"), compact, row{title: tr("检查更新"),
			note: a.androidUpdateLine() + " · " + tr("当前版本 ") + versionString(),
			control: func() {
				btn(tr("立即检查")).OnClick(func() {
					a.checkAPK()
				})
				if a.apkNewer() != nil {
					primaryBtn(tr("下载 APK")).OnClick(func() {
						a.androidRelease()
					})
				}
			}}, betaRow)
		return
	}
	rows := []row{
		{title: tr("检查更新"), note: updateLine() + " · " + tr("当前版本 ") + versionString(), control: func() {
			btn(tr("立即检查")).OnClick(func() {
				updater.CheckForUpdates()
			})
		}},
	}
	if mygo.Updater.Enabled() {
		rows = append(rows,
			row{title: tr("更新来源"),
				note: tr("自动：系统语言是中文时走 tvv.tw 镜像，否则走 GitHub。镜像下载失败或被改动时自动改用 GitHub；更新都用内置的公钥验证签名。"),
				control: func() {
					names := make([]string, len(updateChoices))
					cur := 0
					for i, k := range updateChoices {
						names[i] = updateSourceName(k)
						if k == a.set.UpdateSource {
							cur = i
						}
					}
					choose(&cur, func() {
						a.set.UpdateSource = updateChoices[cur]
						a.persistSettings()
						applyUpdateSource(a.set.UpdateSource)
					}, names...)
				}},
			betaRow,
			row{title: tr("自动检查更新"), note: tr("每天看一次，装之前会先问你。"), control: func() {
				on := updater.AutomaticChecks()
				toggle(&on, func() {
					updater.SetAutomaticChecks(on)
					a.bump()
				})
			}},
		)
	}
	group(tr("更新"), compact, rows...)
}
