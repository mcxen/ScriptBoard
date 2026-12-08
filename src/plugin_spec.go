package main

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

// What the app says about a script's origin, platforms and needs: one place, so
// the editor, the home page and the full view agree.

// specOf is what a script's meta() and its uses add up to. A script that does
// not compile has no meta: it counts as runnable, so that its error is shown
// rather than hidden.
func (a *app) specOf(sc store.Script) spec.Resolved {
	m, err := a.metaOf(sc)
	if err != nil {
		return spec.Resolved{Platforms: caps.Platforms}
	}
	return spec.Resolve(m)
}

// supported reports whether the script can run on this system.
func (a *app) supported(sc store.Script) bool {
	return a.specOf(sc).SupportsOS(caps.OS())
}

// osName is how a system is written for the user.
func osName(system string) string {
	switch system {
	case caps.MacOS:
		return "macOS"
	case caps.Windows:
		return "Windows"
	case caps.Linux:
		return "Linux"
	case caps.Android:
		return "Android"
	case caps.IOS:
		return "iOS"
	}
	return system
}

// errUnsupported is why a script does not run on this system.
func errUnsupported(r spec.Resolved) error {
	if len(r.OSes) == 0 {
		return errors.New(tr("这个组件不能在任何设备上使用，它的 meta() 有矛盾。"))
	}
	if r.DesktopOnly() && r.PlatformDependent() && caps.Platform() == caps.Mobile {
		return errors.New(tr("这个组件只能在电脑上使用：它要读电脑上的文件。"))
	}
	names := make([]string, len(r.OSes))
	for i, s := range r.OSes {
		names[i] = osName(s)
	}
	return errors.New(tr("这个组件只能在这些系统上使用：") + strings.Join(names, "、"))
}

// originLabel names where a script came from.
func originLabel(origin string) string {
	switch origin {
	case store.OriginBuiltin:
		return tr("内置")
	case store.OriginCommunity:
		return tr("社区")
	case store.OriginPlugin:
		return tr("本地插件")
	}
	return tr("自建")
}

// platformLabel names where a script runs, or "" when it runs everywhere.
func platformLabel(r spec.Resolved) string {
	switch {
	case len(r.OSes) == len(caps.Systems):
		return ""
	case r.DesktopOnly() && len(r.OSes) == len(caps.Expand(caps.Desktop)):
		return tr("仅电脑")
	case r.MobileOnly() && len(r.OSes) == len(caps.Expand(caps.Mobile)):
		return tr("仅手机")
	}
	names := make([]string, len(r.OSes))
	for i, s := range r.OSes {
		names[i] = osName(s)
	}
	return tr("仅 ") + strings.Join(names, "、")
}

// needLabel names a platform feature a script depends on.
func needLabel(need string) string {
	switch need {
	case caps.Network:
		return tr("联网")
	case caps.Files:
		return tr("读本机文件")
	case caps.Exec:
		return tr("运行本机程序")
	case caps.Key:
		return tr("需要密钥")
	}
	return need
}

// scriptNote is the line under a script's name in a list: its origin, the
// platform if it is limited to one, and what it reads from this machine.
func (a *app) scriptNote(sc store.Script) string {
	r := a.specOf(sc)
	parts := []string{originLabel(a.originOf(sc))}
	if sc.IsTable() {
		return tr("数据表") + " · " + parts[0]
	}
	if sc.IsBar() {
		return tr("组件") + " · " + parts[0]
	}
	if p := platformLabel(r); p != "" {
		parts = append(parts, p)
	}
	if r.PlatformDependent() {
		for _, n := range r.Needs {
			if caps.DesktopOnly[n] {
				parts = append(parts, needLabel(n))
			}
		}
	}
	return strings.Join(parts, " · ")
}

// specInfoChips renders the origin, version, platform, and capability chips of sc.
func (a *app) specInfoChips(sc store.Script) {
	p := pal()
	m, err := a.metaOf(sc)
	if err != nil {
		return
	}
	r := spec.Resolve(m)
	ui.Row().Style(style.Align(style.Center), style.Gap(6), style.Wrap(true)).Children(func() {
		chip(originLabel(a.originOf(sc)), p.accent, p.accentSoft)
		if m.Version != "" {
			chip("v"+m.Version, p.muted, p.chip)
		}
		if pl := platformLabel(r); pl != "" {
			chip(pl, p.warn, p.warn.Alpha(0.14))
		} else {
			chip(tr("电脑与手机"), p.muted, p.chip)
		}
		for _, n := range r.Needs {
			if caps.DesktopOnly[n] {
				chip(needLabel(n), p.warn, p.warn.Alpha(0.14))
			} else {
				chip(needLabel(n), p.muted, p.chip)
			}
		}
	})
}

// specInfoAlerts renders only actionable permission grants, unsupported-OS
// notices, and metadata validation warnings.
func (a *app) specInfoAlerts(sc store.Script) {
	p := pal()
	m, err := a.metaOf(sc)
	if err != nil {
		return
	}
	r := spec.Resolve(m)
	a.grantRows(sc)
	if !r.SupportsOS(caps.OS()) {
		notice(errUnsupported(r).Error(), alertWarning)
	}
	for _, problem := range r.Problems {
		ui.Text("⚠ "+problem).Style(style.FontSize(fsSmall), style.TextColor(p.warn))
	}
}

// specSummaryCaption renders a single quiet metadata line (origin, version, and
// description) without a noisy row of pills.
func (a *app) specSummaryCaption(sc store.Script) {
	m, err := a.metaOf(sc)
	if err != nil {
		return
	}
	var parts []string
	parts = append(parts, originLabel(a.originOf(sc)))
	if m.Version != "" {
		parts = append(parts, "v"+m.Version)
	}
	if desc := strings.TrimSpace(m.Description); desc != "" {
		parts = append(parts, desc)
	}
	if len(parts) > 0 {
		hint(strings.Join(parts, " · "))
	}
}

// specInfo is the block under the draft's name: its origin, version, platforms
// and needs as chips, its description, and what is wrong with its meta().
func (a *app) specInfo(sc store.Script) {
	m, err := a.metaOf(sc)
	if err != nil {
		return
	}
	a.specInfoChips(sc)
	if m.Description != "" {
		hint(m.Description)
	}
	a.specInfoAlerts(sc)
}

// canDelete reports whether a script can be removed from the editor: the
// user's own and the community's. A built-in script is restored instead, and a
// plugin lives in its folder.
func (a *app) canDelete(sc store.Script) bool {
	o := a.originOf(sc)
	return o == store.OriginUser || o == store.OriginCommunity
}

// deleteDraft removes the draft's script, after a second click to confirm.
func (a *app) deleteDraft() {
	if !a.canDelete(a.draft) {
		return
	}
	if a.confirmDelete != a.draft.ID {
		a.confirmDelete = a.draft.ID
		a.status = tr("再点一次「确认删除」才会删除")
		a.bump()
		return
	}
	id := a.draft.ID
	isBar := a.draft.IsBar()
	a.confirmDelete = ""
	var err error
	if isBar {
		err = a.deleteBarComponent(id)
	} else {
		err = a.store.DeleteScript(id)
	}
	if err != nil {
		a.status = tr("删除失败：") + err.Error()
		return
	}
	if !isBar {
		a.cleanupDeletedScript(id)
	}
	a.invalidate(id)
	a.editorID = ""
	a.editorRouteID = ""
	if a.compact || strings.HasPrefix(a.router.Path(), "/edit/") {
		// Back to the component list: nothing is open.
		a.draft = store.Script{}
		a.router.Replace("/edit")
		a.status = ""
		return
	}
	if list := a.store.Scripts(); len(list) > 0 {
		a.openEditor(list[0].ID)
	} else {
		a.newScript()
	}
	a.status = tr("已删除")
}

// restoreDraft puts a built-in script back to the source that shipped with the
// app, after the user changed it.
func (a *app) restoreDraft() {
	for _, b := range engine.Builtins() {
		if b.ID != a.draft.ID {
			continue
		}
		a.draft.Source = b.Source
		a.saveDraft()
		a.status = tr("已还原为内置版本")
		return
	}
}

// grantRows lists the sensitive features a script that is not built in uses
// (the computer's files, programs, a service key), whether the user allowed
// each, and the button that allows or takes it back. The script does not run
// without them.
func (a *app) grantRows(sc store.Script) {
	if a.trusted(sc) {
		return
	}
	p := pal()
	for _, n := range a.needsOf(sc) {
		if !caps.Sensitive[n] {
			continue
		}
		n := n
		on := a.granted(sc, n)
		ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
			state, color := tr("未授权"), p.warn
			if on {
				state, color = tr("已授权"), p.down
			}
			ui.Text(needLabel(n)).Style(style.FontSize(fsSmall))
			chip(state, color, color.Alpha(0.14))
			label := tr("授权")
			if on {
				label = tr("撤销")
			}
			btn(label).OnClick(func() {
				a.setGrant(sc.ID, n, !on)
			})
		})
	}
}
