package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

// commAutoCheckTTL bounds how often the marketplace index is automatically
// re-fetched when opening the community page or checking updates in background.
const commAutoCheckTTL = 30 * time.Minute

type commWidgetStatus int

const (
	commStatusNotInstalled commWidgetStatus = iota
	commStatusUpToDate
	commStatusUpdateAvailable
	commStatusUpdating
)

type commItemFeedback struct {
	status string // "ok" or "error"
	msg    string
	at     time.Time
}

type commPermConfirm struct {
	open       bool
	widget     community.Widget
	detail     community.WidgetDetail
	addedPerms []string
}

func sourceSHA256(src string) string {
	sum := sha256.Sum256([]byte(src))
	return hex.EncodeToString(sum[:])
}

func sourceSHA256LF(src string) string {
	norm := strings.ReplaceAll(src, "\r\n", "\n")
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

// compareSemver compares two version strings (e.g. "v1.2.0" vs "1.10.0").
// Returns -1 if a < b, 0 if equal, +1 if a > b.
func compareSemver(a, b string) int {
	pa, preA, okA := parseSemver(a)
	pb, preB, okB := parseSemver(b)
	if !okA && !okB {
		return strings.Compare(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	if !okA {
		return -1
	}
	if !okB {
		return 1
	}
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	if preA == "" && preB == "" {
		return 0
	}
	if preA == "" {
		return 1 // release > prerelease
	}
	if preB == "" {
		return -1
	}
	return strings.Compare(preA, preB)
}

func parseSemver(raw string) ([3]int, string, bool) {
	v := strings.TrimSpace(raw)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if v == "" {
		return [3]int{}, "", false
	}
	if plus := strings.IndexByte(v, '+'); plus >= 0 {
		v = v[:plus]
	}
	var pre string
	if dash := strings.IndexByte(v, '-'); dash >= 0 {
		pre = v[dash+1:]
		v = v[:dash]
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 4 {
		return [3]int{}, "", false
	}
	var nums [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return [3]int{}, "", false
		}
		nums[i] = n
	}
	return nums, pre, true
}

func (a *app) installedCommunityMap() map[string]store.Script {
	if a.store == nil {
		return nil
	}
	return a.store.CommunityScripts()
}

func (a *app) communityWidgetMap() map[string]community.Widget {
	if len(a.comm.items) == 0 {
		if idx, fetchedAt, ok := a.readCommCacheIndex(); ok {
			a.comm.repo = idx.Repo
			a.comm.items = communityCatalog(idx.Widgets)
			if a.comm.lastFetchedAt.IsZero() {
				a.comm.lastFetchedAt = fetchedAt
			}
		}
	}
	out := make(map[string]community.Widget, len(a.comm.items))
	for _, w := range a.comm.items {
		out[w.ID] = w
	}
	return out
}

func (a *app) localCommunityVersion(sc store.Script) string {
	if v := strings.TrimSpace(sc.CommunityVersion); v != "" {
		return v
	}
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil && strings.TrimSpace(sp.Version) != "" {
			return strings.TrimSpace(sp.Version)
		}
		return ""
	}
	if !sc.IsTable() {
		if meta, err := a.metaOf(sc); err == nil && strings.TrimSpace(meta.Version) != "" {
			return strings.TrimSpace(meta.Version)
		}
	}
	return ""
}

func (a *app) isCommWidgetBusy(id string) bool {
	if id == "" || a.comm.busyIDs == nil {
		return false
	}
	return a.comm.busyIDs[id]
}

func (a *app) setCommWidgetBusy(id string, busy bool) {
	if id == "" {
		return
	}
	if a.comm.busyIDs == nil {
		a.comm.busyIDs = map[string]bool{}
	}
	if busy {
		a.comm.busyIDs[id] = true
	} else {
		delete(a.comm.busyIDs, id)
	}
}

func (a *app) setCommItemFeedback(id, status, msg string) {
	if id == "" {
		return
	}
	if a.comm.itemFeedback == nil {
		a.comm.itemFeedback = map[string]commItemFeedback{}
	}
	if status == "" {
		delete(a.comm.itemFeedback, id)
		return
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	a.comm.itemFeedback[id] = commItemFeedback{status: status, msg: msg, at: now}
}

func (a *app) commItemFeedbackOf(id string) (commItemFeedback, bool) {
	if id == "" || a.comm.itemFeedback == nil {
		return commItemFeedback{}, false
	}
	fb, ok := a.comm.itemFeedback[id]
	if !ok {
		return commItemFeedback{}, false
	}
	return fb, true
}

// communityWidgetState classifies a marketplace widget against local installed
// state using recorded CommunitySHA256 / CommunityVersion, with a legacy
// fallback that hashes the local source so pre-existing installs do not show
// false-positive updates.
func (a *app) communityWidgetState(w community.Widget, installed map[string]store.Script) (commWidgetStatus, store.Script, string) {
	sc, hasLocal := installed[w.ID]
	localVer := ""
	if hasLocal {
		localVer = a.localCommunityVersion(sc)
	}
	if a.isCommWidgetBusy(w.ID) {
		return commStatusUpdating, sc, localVer
	}
	if !hasLocal {
		return commStatusNotInstalled, store.Script{}, ""
	}
	remoteSHA := strings.ToLower(strings.TrimSpace(w.SHA256))
	remoteVer := strings.TrimSpace(w.Version)
	localSHA := strings.ToLower(strings.TrimSpace(sc.CommunitySHA256))

	if remoteSHA != "" {
		if localSHA != "" {
			if localSHA == remoteSHA {
				return commStatusUpToDate, sc, localVer
			}
			// Different SHA: if local version is strictly newer, treat as up-to-date.
			if localVer != "" && remoteVer != "" && compareSemver(localVer, remoteVer) > 0 {
				return commStatusUpToDate, sc, localVer
			}
			return commStatusUpdateAvailable, sc, localVer
		}
		// Legacy installed script without CommunitySHA256: compare actual source hash first.
		actualRaw := sourceSHA256(sc.Source)
		actualLF := sourceSHA256LF(sc.Source)
		if actualRaw == remoteSHA || actualLF == remoteSHA {
			return commStatusUpToDate, sc, localVer
		}
		if localVer != "" && remoteVer != "" {
			if compareSemver(localVer, remoteVer) < 0 {
				return commStatusUpdateAvailable, sc, localVer
			}
			if compareSemver(localVer, remoteVer) > 0 {
				return commStatusUpToDate, sc, localVer
			}
		}
		// Same or unknown version but source hash differs from market index.
		return commStatusUpdateAvailable, sc, localVer
	}

	if remoteVer != "" {
		if localVer == "" || compareSemver(localVer, remoteVer) < 0 {
			return commStatusUpdateAvailable, sc, localVer
		}
	}
	return commStatusUpToDate, sc, localVer
}

func (a *app) communityCounts() (installedCount, updatableCount int) {
	installed := a.installedCommunityMap()
	if len(installed) == 0 {
		return 0, 0
	}
	if len(a.comm.items) == 0 {
		if idx, fetchedAt, ok := a.readCommCacheIndex(); ok {
			a.comm.repo = idx.Repo
			a.comm.items = communityCatalog(idx.Widgets)
			if a.comm.lastFetchedAt.IsZero() {
				a.comm.lastFetchedAt = fetchedAt
			}
		}
	}
	for _, w := range a.comm.items {
		st, _, _ := a.communityWidgetState(w, installed)
		switch st {
		case commStatusUpToDate, commStatusUpdating:
			installedCount++
		case commStatusUpdateAvailable:
			installedCount++
			if communityIndexSpec(w).SupportsOS(caps.OS()) {
				updatableCount++
			}
		}
	}
	return installedCount, updatableCount
}

func (a *app) updatableCommunityWidgets() []community.Widget {
	installed := a.installedCommunityMap()
	if len(installed) == 0 {
		return nil
	}
	var out []community.Widget
	for _, w := range a.comm.items {
		if !communityIndexSpec(w).SupportsOS(caps.OS()) {
			continue
		}
		if st, _, _ := a.communityWidgetState(w, installed); st == commStatusUpdateAvailable {
			out = append(out, w)
		}
	}
	return out
}

func (a *app) isCommunityComponentEnabled(sc store.Script) bool {
	if sc.IsBar() {
		return a.barPlacement(sc.ID).Enabled
	}
	if sc.Home {
		return true
	}
	if a.componentInMenuBar(sc) {
		return true
	}
	return a.isDesktopWidgetEnabled(sc.ID)
}

func (a *app) toggleCommunityComponentEnabled(sc store.Script) {
	if sc.IsBar() {
		pl := a.barPlacement(sc.ID)
		pl.Enabled = !pl.Enabled
		a.setBarPlacement(sc.ID, pl)
		if pl.Enabled {
			a.pushToast(fmt.Sprintf(tr("已启用「%s」"), a.scriptDisplayName(sc)), "", "success", "", nil)
		} else {
			a.pushToast(fmt.Sprintf(tr("已停用「%s」"), a.scriptDisplayName(sc)), "", "info", "", nil)
		}
		a.bump()
		return
	}
	if a.isCommunityComponentEnabled(sc) {
		sc.Home = false
		_ = a.store.SaveScript(sc)
		if a.componentInMenuBar(sc) {
			a.setComponentInMenuBar(sc, false)
		}
		if a.isDesktopWidgetEnabled(sc.ID) {
			a.toggleDesktopWidget(sc.ID)
		}
		a.pushToast(fmt.Sprintf(tr("已停用「%s」"), a.scriptDisplayName(sc)), "", "info", "", nil)
	} else {
		if a.supportsCard(sc) {
			sc.Home = true
			_ = a.store.SaveScript(sc)
		} else if !isMobile() && a.supported(sc) {
			a.setComponentInMenuBar(sc, true)
		}
		a.pushToast(fmt.Sprintf(tr("已启用「%s」"), a.scriptDisplayName(sc)), "", "success", "", nil)
	}
	a.bump()
}

func isDangerousPerm(perm string) bool {
	switch strings.ToLower(strings.TrimSpace(perm)) {
	case "exec", "shell", "files", "camera-preview", "camera":
		return true
	}
	return false
}

func extractLocalPermissions(a *app, sc store.Script) map[string]bool {
	out := map[string]bool{}
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil {
			for _, p := range sp.Permissions {
				out[strings.ToLower(strings.TrimSpace(p))] = true
			}
		}
		return out
	}
	if meta, err := a.metaOf(sc); err == nil {
		for _, p := range meta.Needs {
			out[strings.ToLower(strings.TrimSpace(p))] = true
		}
	}
	return out
}

func (a *app) addedDangerousPermissions(localSc store.Script, detail community.WidgetDetail) []string {
	existing := extractLocalPermissions(a, localSc)
	var added []string
	seen := map[string]bool{}
	for _, perm := range detail.Manifest.Permissions {
		low := strings.ToLower(strings.TrimSpace(perm))
		if low == "shell" {
			low = "exec"
		}
		if !isDangerousPerm(low) || seen[low] {
			continue
		}
		if !existing[low] && !(low == "exec" && existing["shell"]) {
			seen[low] = true
			added = append(added, perm)
		}
	}
	return added
}

// updateAllCommunityWidgets updates every installed widget with an available
// newer version using bounded concurrency (2 workers) and per-item status.
func (a *app) updateAllCommunityWidgets() {
	if a.comm.batchUpdating {
		return
	}
	targets := a.updatableCommunityWidgets()
	if len(targets) == 0 {
		a.pushToast(tr("所有社区组件均为最新版本"), "", "info", "", nil)
		a.bump()
		return
	}
	if a.communityOfflineBlocked() {
		a.pushToast(tr("离线模式下无法更新组件"), "", "error", "", nil)
		a.bump()
		return
	}
	a.comm.batchUpdating = true
	a.comm.batchTotal = len(targets)
	a.comm.batchDone = 0
	a.comm.batchFailed = 0
	for _, w := range targets {
		a.setCommWidgetBusy(w.ID, true)
		a.setCommItemFeedback(w.ID, "", "")
	}
	a.bump()

	cl := a.communityClient()
	run := func() {
		sem := make(chan struct{}, 2)
		var wg sync.WaitGroup
		var applyMu sync.Mutex
		for _, w := range targets {
			w := w
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				var detail community.WidgetDetail
				var fetchErr error
				digest := commSourceDigest(w)
				if cached, ok := a.readCommCacheDetail(w.ID, digest); ok && commSourceDigest(cached.Manifest) == digest {
					detail = cached
				} else {
					ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
					defer cancel()
					detail, fetchErr = cl.GetForInstall(ctx, w.ID)
				}
				apply := func() {
					a.setCommWidgetBusy(w.ID, false)
					a.comm.batchDone++
					if fetchErr != nil {
						a.comm.batchFailed++
						a.setCommItemFeedback(w.ID, "error", fetchErr.Error())
						return
					}
					if detail.Manifest.ID != w.ID {
						a.comm.batchFailed++
						a.setCommItemFeedback(w.ID, "error", tr("组件标识不匹配"))
						return
					}
					if _, _, err := a.saveCommunityWidget(detail); err != nil {
						a.comm.batchFailed++
						a.setCommItemFeedback(w.ID, "error", err.Error())
						return
					}
					a.writeCommCacheDetail(detail, commSourceDigest(detail.Manifest))
					if a.comm.detail != nil && a.comm.detail.Manifest.ID == w.ID {
						d := detail
						a.comm.detail = &d
					}
					a.setCommItemFeedback(w.ID, "ok", tr("已更新"))
				}
				if a.win == nil {
					applyMu.Lock()
					a.post(apply)
					applyMu.Unlock()
				} else {
					a.post(apply)
				}
			}()
		}
		wg.Wait()
		a.post(func() {
			a.comm.batchUpdating = false
			a.syncMenuBar()
			a.syncDesktopWidgets()
			okCount := a.comm.batchTotal - a.comm.batchFailed
			if a.comm.batchFailed == 0 {
				a.pushToast(fmt.Sprintf(tr("已更新 %d 个社区组件"), okCount), "", "success", "", nil)
			} else {
				a.pushToast(fmt.Sprintf(tr("更新完成：成功 %d，失败 %d"), okCount, a.comm.batchFailed), "", "warning", "", nil)
			}
			a.bump()
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

// checkCommunityUpdatesBackground performs a silent index refresh after launch
// when the user has community widgets installed and the cached index is older
// than commAutoCheckTTL.
func (a *app) checkCommunityUpdatesBackground() {
	time.Sleep(8 * time.Second)
	if a.isPaused() || a.communityOfflineBlocked() {
		return
	}
	if len(a.installedCommunityMap()) == 0 {
		return
	}
	a.post(func() {
		a.loadCommunity()
	})
}

func (a *app) communityPermConfirmDialog(compact bool) {
	if !a.comm.permConfirm.open {
		return
	}
	p := pal()
	cfg := a.comm.permConfirm
	closeDlg := func() {
		a.comm.permConfirm = commPermConfirm{}
		a.bump()
	}
	open := a.comm.permConfirm.open
	paperModal(&open, closeDlg, 430, 0, tr("确认新增权限"), compact, func(panel ui.Element) {
		panel.Style(s.Gap(14), s.Padding(20, 22)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Icon(icon("info")).Style(s.FontSize(18), s.TextColor(p.warn), s.NoShrink(true))
				ui.Text(fmt.Sprintf(tr("更新「%s」将新增敏感权限"), cfg.detail.Manifest.Name)).
					Style(s.FontSize(fsBody), s.FontWeight(600), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			})
			ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
				for _, perm := range cfg.addedPerms {
					lbl, _ := permissionLabel(perm)
					chip(lbl, p.warn, p.warn.Alpha(0.16))
				}
			})
			ui.Text(tr("新版本声明了之前版本未请求的本地命令、文件或摄像头权限，确认继续更新吗？")).
				Style(s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				btn(tr("取消")).OnClick(closeDlg)
				primaryBtn(tr("确认更新")).OnClick(func() {
					detail := cfg.detail
					w := cfg.widget
					a.comm.permConfirm = commPermConfirm{}
					a.finishCommunityInstall(w, detail, true)
					a.bump()
				})
			})
		})
	})
}
