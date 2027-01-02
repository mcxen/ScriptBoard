package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"scriptboard/src/internal/bar"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

type commCategory struct {
	key   string
	label string
}

var communityCategories = []commCategory{
	{key: "", label: "全部分类"},
	{key: "finance", label: "金融"},
	{key: "system", label: "系统"},
	{key: "network", label: "网络"},
	{key: "life", label: "生活"},
	{key: "dev", label: "开发"},
	{key: "other", label: "其他"},
}

var publishCategories = []commCategory{
	{key: "finance", label: "金融"},
	{key: "system", label: "系统"},
	{key: "network", label: "网络"},
	{key: "life", label: "生活"},
	{key: "dev", label: "开发"},
	{key: "other", label: "其他"},
}

// commState holds the open GitHub-backed marketplace state, local disk cache
// handles, and detail/publish sandbox runtime.
type commState struct {
	loaded        bool
	loading       bool
	lastFetchedAt time.Time
	lastAttemptAt time.Time
	repo          string
	items         []community.Widget
	err           string
	pubBusy       bool
	busyIDs       map[string]bool
	itemFeedback  map[string]commItemFeedback
	batchUpdating bool
	batchDone     int
	batchTotal    int
	batchFailed   int
	permConfirm   commPermConfirm

	// Client-side filters.
	search       string
	kindIdx      int // 0=all, 1=home, 2=panel
	statusFilter int // 0=all, 1=installed, 2=updatable
	category     string

	// Local cache + autonomously rendered previews keyed by "id@sha12".
	cacheDirReady   bool
	cacheDirPath    string
	previews        map[string]*commPreviewEntry
	previewLoading  map[string]*commPreviewEntry
	previewQueue    commPreviewQueue
	previewExecutor commPreviewExecutor
	previewOrder    []string
	previewBytes    int64

	// Dedicated detail page (/community/{id}).
	shareOpen         bool
	sharedWidget      community.Widget
	detailRequest     uint64
	detailID          string
	detailLoading     bool
	detail            *community.WidgetDetail
	detailErr         string
	detailUnavailable string
	detailTab         int // 0=实时效果预览, 1=本地缓存截图, 2=源码
	detailTheme       int
	detailSurface     string
	sandboxUI         *app
	sandboxDataOnly   bool
	detailPreviewSize int // 0=中卡, 1=大卡, 2=菜单面板 (for .js)
	detailScreenshot  *communityScreenshot
	detailImgTheme    int  // 0=跟随当前明暗, 1=浅色, 2=深色
	detailLiveNet     bool // user opt-in for live network during detail preview
	detailPkgOpen     bool // collapsible package metadata (SHA-256) on detail sidebar

	// Isolated interactive sandbox on /community/{id}.
	sandboxKey       string
	sandboxTmpDir    string
	sandboxBarInst   *bar.Instance
	sandboxBarSpec   bar.Spec
	sandboxJSScript  *engine.Script
	sandboxJSRes     engine.Result
	sandboxJSErr     string
	sandboxJSLoading bool

	// Dedicated zero-login publish page (/community/publish).
	pubSourceID        string
	pubID              string
	pubKindIdx         int // 0=js, 1=bar
	pubCatIdx          int // index into publishCategories
	pubName            string
	pubVersion         string
	pubAuthor          string
	pubIcon            string
	pubDesc            string
	pubChangelog       string
	pubMock            string
	pubSource          string
	pubSourceExpand    bool
	pubAttachPreview   bool
	pubCapBusy         bool
	pubPreviewTheme    int // 0=浅色, 1=深色
	pubPreviewLightPNG []byte
	pubPreviewDarkPNG  []byte
	pubPreviewLightImg ui.ImageSource
	pubPreviewDarkImg  ui.ImageSource
}

func (a *app) pushToast(title, desc, kind, actionLabel string, onAction func()) {
	a.pendingToasts = append(a.pendingToasts, ui.Toast{
		Title:       title,
		Description: desc,
		Type:        kind,
		Action:      actionLabel,
		OnAction:    onAction,
	})
}

func (a *app) flushToasts() {
	c := ui.Current()
	if len(a.pendingToasts) == 0 {
		return
	}
	for _, t := range a.pendingToasts {
		c.AddToast(t)
	}
	a.pendingToasts = nil
}

func (a *app) effectiveCommunityURL() string {
	if u := strings.TrimSpace(a.set.CommunityURL); u != "" {
		return u
	}
	return community.DefaultBaseURL
}

func (a *app) communityClient() *community.Client {
	return community.New(a.effectiveCommunityURL())
}

func isLoopbackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func (a *app) communityOfflineBlocked() bool {
	return a.set.Offline && !isLoopbackURL(a.effectiveCommunityURL())
}

// loadCommunity hydrates cached catalog entries immediately (falling back to
// the embedded offline snapshot when uncached), then syncs the latest open
// marketplace index when uncached or older than commAutoCheckTTL.
func (a *app) loadCommunity() {
	if len(a.comm.items) == 0 {
		if idx, fetchedAt, ok := a.readCommCacheIndex(); ok {
			a.comm.repo = idx.Repo
			a.comm.items = communityCatalog(idx.Widgets)
			if a.comm.lastFetchedAt.IsZero() {
				a.comm.lastFetchedAt = fetchedAt
			}
		}
	}
	if len(a.comm.items) == 0 && !a.communityOfflineBlocked() {
		a.hydrateCommunitySnapshot(false)
	}
	cl := a.communityClient()
	if !cl.Configured() || a.comm.loading {
		return
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	fresh := a.comm.loaded && !a.comm.lastFetchedAt.IsZero() && now.Sub(a.comm.lastFetchedAt) < commAutoCheckTTL
	recentAttempt := a.comm.loaded && !a.comm.lastAttemptAt.IsZero() && now.Sub(a.comm.lastAttemptAt) < commAutoCheckTTL
	if fresh || recentAttempt {
		return
	}
	if a.communityOfflineBlocked() {
		a.comm.loaded = true
		a.comm.loading = false
		return
	}
	a.comm.loading = true
	a.comm.loaded = true
	a.comm.lastAttemptAt = now
	a.comm.err = ""
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		idx, err := cl.List(ctx)
		fetchedAt := time.Now()
		if a.now != nil {
			fetchedAt = a.now()
		}
		if err == nil {
			idx.FetchedAt = fetchedAt.Unix()
			a.writeCommCacheIndex(idx)
		}
		a.post(func() {
			a.comm.loading = false
			if err != nil {
				if len(a.comm.items) == 0 {
					a.hydrateCommunitySnapshot(false)
				}
				if len(a.comm.items) == 0 {
					a.comm.err = err.Error()
				}
				return
			}
			a.comm.err = ""
			a.comm.lastFetchedAt = fetchedAt
			a.comm.repo = idx.Repo
			a.comm.items = communityCatalog(idx.Widgets)
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) refreshCommunity() {
	a.comm.loaded = false
	a.comm.lastFetchedAt = time.Time{}
	a.comm.lastAttemptAt = time.Time{}
	a.comm.err = ""
	a.loadCommunity()
}

// background runs fn off the main thread when there is a window, and inline
// in tests, then posts its result to the main thread with done.
func (a *app) background(fn func() (string, error), done func(string, error)) {
	run := func() {
		msg, err := fn()
		a.post(func() { done(msg, err) })
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) installedCommunityScript(communityID string) (store.Script, bool) {
	if communityID == "" {
		return store.Script{}, false
	}
	for _, sc := range a.store.Scripts() {
		if sc.CommunityID == communityID {
			return sc, true
		}
	}
	return store.Script{}, false
}

func (a *app) findCommunityWidget(id string) (community.Widget, bool) {
	for _, w := range a.comm.items {
		if w.ID == id {
			return w, true
		}
	}
	return community.Widget{}, false
}

func (a *app) openCommunityDetailPage(id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	a.loadCommunityDetail(id)
	a.router.Push("/community/" + url.PathEscape(id))
}

// loadCommunityDetail fetches (or reads from local disk cache) manifest+source
// for the dedicated detail page /community/{id} and prepares the sandbox.
func (a *app) loadCommunityDetail(id string) {
	if id == "" || (a.comm.detailID == id && (a.comm.detail != nil || a.comm.detailLoading || a.comm.detailErr != "")) {
		return
	}
	a.fetchCommunityDetail(id, false)
}

func (a *app) fetchCommunityDetail(id string, fromLink bool) {
	a.comm.detailRequest++
	request := a.comm.detailRequest
	if a.comm.detailID != id || fromLink {
		a.closeCommunitySandbox()
	}
	a.comm.detailID = id
	a.comm.detail = nil
	a.comm.detailErr = ""
	a.comm.detailUnavailable = ""
	a.comm.detailLiveNet = false
	a.comm.detailTab = 0
	a.comm.detailScreenshot = nil
	a.comm.detailSurface = ""
	a.comm.detailPreviewSize = 0
	a.comm.detailImgTheme = 0
	a.comm.detailTheme = barThemeAuto

	applyDetail := func(detail community.WidgetDetail) {
		a.comm.detailLoading = false
		resolved := communityIndexSpec(detail.Manifest)
		var err error
		if detail.SBA != nil {
			listing := detail.SBA.Listing()
			detail.Manifest.SBAListing = &listing
		} else {
			resolved, err = communitySourceSpec(detail)
		}
		if err != nil {
			a.comm.detailUnavailable = err.Error()
		} else {
			detail.Manifest.Platforms = resolved.Platforms
			detail.Manifest.MenuOnly = resolved.MenuOnly
			if !resolved.SupportsOS(caps.OS()) {
				a.comm.detailUnavailable = errUnsupported(resolved).Error()
			} else if !community.AppVersionCompatible(versionString(), detail.Manifest.MinAppVersion) {
				a.comm.detailUnavailable = errMinAppVersion(detail.Manifest.MinAppVersion).Error()
			}
		}
		a.comm.detail = &detail
		if a.comm.detailUnavailable != "" {
			a.closeCommunitySandbox()
		}
		if fromLink || a.comm.detailUnavailable != "" {
			a.comm.detailTab = 3
		} else if detail.SBA != nil && detail.Manifest.Kind != "table" {
			// Opening an SBA listing never starts an unrequested provider.
			a.comm.detailTab = 3
			if detail.Manifest.Preview != "" || detail.Manifest.PreviewDark != "" {
				a.comm.detailTab = 1
				a.restoreSBAPreviews(detail)
			}
		} else if len(detail.Mock) == 0 && widgetNeedsExternalAccess(detail.Manifest, detail.Source) && detail.Manifest.PreviewURL != "" && !a.comm.detailLiveNet {
			a.comm.detailTab = 1
		}
		if a.comm.detailTab == 0 && detail.Manifest.Kind != "table" {
			a.ensureDetailSandbox(detail)
		}
	}

	// Check local disk cache (and embedded offline snapshot) first for instant load & preview.
	if w, ok := a.findCommunityWidget(id); ok && (!fromLink || a.communityOfflineBlocked()) {
		digest := commSourceDigest(w)
		if cached, ok := a.readCommCacheDetail(id, digest); ok {
			applyDetail(cached)
			return
		}
		if _, _, ok := a.hydrateWidgetFromSnapshot(id, digest); ok {
			if cached, ok := a.readCommCacheDetail(id, digest); ok {
				applyDetail(cached)
				return
			}
		}
	}

	// Local packages have no remote listing after a restart. Restore the
	// installed release on demand, never substitute it for a newer catalog item.
	if sc, ok := a.installedCommunityScript(id); ok && sc.SBAPackage != "" {
		w, listed := a.findCommunityWidget(id)
		if !listed || w.SBAListing != nil && w.Version == sc.CommunityVersion {
			raw, e := a.sbaArchive(sc.SBAPackage)
			if e == nil {
				if b, e := community.OpenComponentPackage(raw); e == nil && b.Detail.Manifest.ID == id {
					a.cacheComponentBundle(b)
					applyDetail(b.Detail)
					return
				}
			}
		}
	}
	if a.communityOfflineBlocked() {
		a.comm.detailLoading = false
		a.comm.detailErr = tr("离线模式下无法首次拉取该组件，请连接网络后重试")
		return
	}

	a.comm.detailLoading = true
	cl := a.communityClient()
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		detail, err := cl.Get(ctx, id)
		if err == nil && detail.Manifest.ID != id {
			err = fmt.Errorf("%s", tr("组件标识不匹配"))
		}
		if err == nil {
			digest := commSourceDigest(detail.Manifest)
			a.writeCommCacheDetail(detail, digest)
		}
		a.post(func() {
			if a.comm.detailRequest != request {
				return
			}
			a.comm.detailLoading = false
			if err != nil {
				a.comm.detailErr = err.Error()
				return
			}
			applyDetail(detail)
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) communityInstallReady(w community.Widget, d community.WidgetDetail) bool {
	m := d.Manifest
	if m.ID != w.ID || strings.TrimSpace(d.Source) == "" || commSourceDigest(m) != commSourceDigest(w) {
		return false
	}
	if d.SBA == nil {
		return w.SBAListing == nil
	}
	if w.Version != "" && m.Version != w.Version {
		return false
	}
	digest := commSourceDigest(m)
	return (m.Preview == "" || len(a.readCommPreviewMode(m.ID, digest, false)) > 0) &&
		(m.PreviewDark == "" || len(a.readCommPreviewMode(m.ID, digest, true)) > 0)
}

// Direct and batch installs can run before the catalog has loaded either
// preview. Fetch declared package resources on the install worker.
func (a *app) fetchInstallDetail(ctx context.Context, cl *community.Client, w community.Widget) (community.WidgetDetail, error) {
	d, err := cl.GetForInstall(ctx, w.ID)
	if err != nil {
		return d, err
	}
	if d.SBA == nil {
		if w.SBAListing != nil {
			return d, fmt.Errorf("expected SBA release for %q", w.ID)
		}
		return d, nil
	}
	m := d.Manifest
	if m.ID != w.ID {
		return d, fmt.Errorf("unexpected SBA component %q", m.ID)
	}
	digest := commSourceDigest(m)
	var light, dark []byte
	if m.Preview != "" {
		if light, err = cl.FetchBytes(ctx, m.PreviewURL); err != nil {
			return d, fmt.Errorf("%s: %w", m.Preview, err)
		}
	}
	if m.PreviewDark != "" {
		if dark, err = cl.FetchBytes(ctx, m.PreviewDarkURL); err != nil {
			return d, fmt.Errorf("%s: %w", m.PreviewDark, err)
		}
	}
	if len(light)+len(dark) > 0 {
		a.writeCommCachePreviewPNGs(m.ID, digest, light, dark)
	}
	return d, nil
}

func errMinAppVersion(minVer string) error {
	return fmt.Errorf(tr("需要 ScriptBoard %s 或更高版本"), strings.TrimPrefix(strings.TrimSpace(minVer), "v"))
}

// installCommunityWidget installs or updates a widget with per-item busy state
// and feedback so concurrent clicks on different widgets never silently drop.
func (a *app) installCommunityWidget(w community.Widget) {
	if w.ID == "" || a.isCommWidgetBusy(w.ID) {
		return
	}
	if resolved := communityIndexSpec(w); !resolved.SupportsOS(caps.OS()) {
		msg := errUnsupported(resolved).Error()
		a.setCommItemFeedback(w.ID, "error", msg)
		a.pushToast(msg, "", "error", "", nil)
		return
	}
	if !community.AppVersionCompatible(versionString(), w.MinAppVersion) {
		msg := errMinAppVersion(w.MinAppVersion).Error()
		a.setCommItemFeedback(w.ID, "error", msg)
		a.pushToast(msg, "", "error", "", nil)
		return
	}
	cl := a.communityClient()
	a.setCommWidgetBusy(w.ID, true)
	a.setCommItemFeedback(w.ID, "", "")
	a.bump()

	// A cached provider alone is insufficient for an SBA installation.
	if d := a.comm.detail; d != nil && a.communityInstallReady(w, *d) {
		a.finishCommunityInstall(w, *d, false)
		return
	}
	if cached, ok := a.readCommCacheDetail(w.ID, commSourceDigest(w)); ok && a.communityInstallReady(w, cached) {
		a.finishCommunityInstall(w, cached, false)
		return
	}

	if a.communityOfflineBlocked() {
		a.setCommWidgetBusy(w.ID, false)
		msg := tr("离线模式下无法下载该组件")
		a.setCommItemFeedback(w.ID, "error", msg)
		a.pushToast(msg, "", "error", "", nil)
		a.bump()
		return
	}

	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		detail, err := a.fetchInstallDetail(ctx, cl, w)
		a.post(func() {
			if err != nil {
				a.setCommWidgetBusy(w.ID, false)
				a.setCommItemFeedback(w.ID, "error", err.Error())
				a.pushToast(tr("安装失败：")+err.Error(), "", "error", "", nil)
				a.bump()
				return
			}
			a.finishCommunityInstall(w, detail, false)
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) finishCommunityInstall(w community.Widget, detail community.WidgetDetail, skipPermConfirm bool) {
	a.setCommWidgetBusy(w.ID, false)
	if detail.Manifest.ID != w.ID {
		msg := tr("组件标识不匹配")
		a.setCommItemFeedback(w.ID, "error", msg)
		a.pushToast(msg, "", "error", "", nil)
		a.bump()
		return
	}
	// If index manifest carried version/SHA256 that detail omitted, merge them.
	if detail.Manifest.Version == "" && w.Version != "" {
		detail.Manifest.Version = w.Version
	}
	if detail.Manifest.SHA256 == "" && w.SHA256 != "" {
		detail.Manifest.SHA256 = w.SHA256
	}
	// Ask for confirmation if updating an installed widget introduces new dangerous permissions.
	if !skipPermConfirm {
		if existing, ok := a.installedCommunityScript(w.ID); ok {
			if added := a.addedDangerousPermissions(existing, detail); len(added) > 0 {
				a.comm.permConfirm = commPermConfirm{
					open:       true,
					widget:     w,
					detail:     detail,
					addedPerms: added,
				}
				a.bump()
				return
			}
		}
	}
	sc, updated, err := a.saveCommunityWidget(detail)
	if err != nil {
		a.setCommItemFeedback(w.ID, "error", err.Error())
		a.pushToast(tr("安装失败：")+err.Error(), "", "error", "", nil)
		a.bump()
		return
	}
	a.writeCommCacheDetail(detail, commSourceDigest(detail.Manifest))
	if a.comm.detail != nil && a.comm.detail.Manifest.ID == w.ID {
		d := detail
		a.comm.detail = &d
	}
	a.syncMenuBar()
	a.syncDesktopWidgets()
	title := fmt.Sprintf(tr("已安装「%s」"), detail.Manifest.Name)
	fbMsg := tr("已安装")
	if updated {
		title = fmt.Sprintf(tr("已更新「%s」"), detail.Manifest.Name)
		fbMsg = tr("已更新")
		if detail.Manifest.Version != "" {
			title = fmt.Sprintf(tr("已更新「%s」到 v%s"), detail.Manifest.Name, detail.Manifest.Version)
		}
	}
	a.setCommItemFeedback(w.ID, "ok", fbMsg)
	targetRoute := componentEditorURL(sc.ID, "")
	toastDesc := ""
	if !updated {
		if detail.SBA != nil {
			toastDesc = communityPlacementLabel(detail)
		} else if sc.IsBar() || !sc.Home {
			toastDesc = tr("已加入菜单栏，点「查看」配置面板与授权")
		} else {
			toastDesc = tr("已加入首页看板，点「查看」调整展示或配置")
		}
	}
	a.pushToast(title, toastDesc, "success", tr("查看"), func() {
		a.router.Push(targetRoute)
	})
	a.bump()
}

func (a *app) saveCommunityWidget(detail community.WidgetDetail) (saved store.Script, updated bool, err error) {
	if detail.SBA == nil {
		return a.saveCommunityWidgetArchive(detail, "")
	}
	m := detail.Manifest
	old, updated := a.installedCommunityScript(m.ID)
	b := a.communityExportBundle(detail)
	raw, err := community.PackSBA(b)
	if err != nil {
		return store.Script{}, false, err
	}
	// Only the package parser defines the installable JS/BAR source.
	parsed, err := community.OpenComponentPackage(raw)
	if err != nil {
		return store.Script{}, false, err
	}
	actual := parsed.Detail
	if actual.Manifest.ID != m.ID || actual.Manifest.Version != m.Version || actual.Source != detail.Source {
		return store.Script{}, false, fmt.Errorf("SBA release does not match the previewed component")
	}
	if updated && old.SBAPackage != "" {
		if previous, e := a.sbaArchive(old.SBAPackage); e == nil {
			if original, e := community.OpenComponentPackage(previous); e == nil {
				if packed, e := community.PackSBA(original); e == nil && bytes.Equal(packed, raw) {
					raw = previous
				}
			}
		}
	}
	if err = a.installComponentBundle(parsed, raw); err != nil {
		return store.Script{}, false, err
	}
	saved, _ = a.installedCommunityScript(m.ID)
	return saved, updated, nil
}

func (a *app) saveCommunityWidgetArchive(detail community.WidgetDetail, archiveRef string) (saved store.Script, updated bool, err error) {
	resolved, err := communitySourceSpec(detail)
	if err != nil {
		return store.Script{}, false, err
	}
	if !resolved.SupportsOS(caps.OS()) {
		return store.Script{}, false, errUnsupported(resolved)
	}
	if !community.AppVersionCompatible(versionString(), detail.Manifest.MinAppVersion) {
		return store.Script{}, false, errMinAppVersion(detail.Manifest.MinAppVersion)
	}
	sqlite, err := wantsSBASQLite(detail)
	if err != nil {
		return store.Script{}, false, err
	}
	id := detail.Manifest.ID
	src := detail.Source
	existing, hasExisting := a.installedCommunityScript(id)
	// Only packaged upgrades have an immutable source to compare against
	// and a previous release to restore. Never convert an unrelated loose
	// script or reinterpret a data table as executable code.
	upgradeModule, restoreJS := false, false
	if hasExisting && detail.SBA != nil {
		interactive := detail.Manifest.Kind == "bar"
		upgradeModule = existing.SBAPackage != "" && !existing.IsBar() && detail.SBA.Definition.Unified()
		restoreJS = archiveRef != "" && archiveRef == existing.SBAPrevious && sba.IsModule(existing.Source) && detail.SBA.Definition.Provider.Adapter == "js"
		if existing.IsTable() || existing.IsBar() != interactive && !upgradeModule && !restoreJS {
			return store.Script{}, false, fmt.Errorf("SBA update changes the installed provider type; original component kept")
		}
	}
	if hasExisting {
		if existing.SBASQLite && !sqlite {
			return store.Script{}, false, fmt.Errorf("this release omits the installed SQLite data capability; the current version and data were kept")
		}
		if err := a.checkInstalledSBASource(existing); err != nil {
			return store.Script{}, false, err
		}
		defer a.dropUnreferencedSBA(existing.SBAPrevious)
		advanceSBAArchive(&existing, archiveRef)
		applyCommunityLimits(&existing, resolved)
	}
	ver := strings.TrimSpace(detail.Manifest.Version)
	sha := strings.ToLower(strings.TrimSpace(detail.Manifest.SHA256))
	if sha == "" {
		sha = sourceSHA256(src)
	}
	nowUnix := time.Now().Unix()
	if a.now != nil {
		nowUnix = a.now().Unix()
	}

	if detail.Manifest.Kind == "bar" || bar.IsBarSource(src) {
		sp, _, err := bar.CompileCheck(src)
		if err != nil {
			return store.Script{}, false, err
		}
		if ver == "" {
			ver = strings.TrimSpace(sp.Version)
		}
		if sqlite {
			legacyPath := ""
			if hasExisting && existing.IsBar() {
				legacyPath = filepath.Join(bar.ComponentDataDir(a.dataDir, existing.ID), "storage.json")
			}
			if _, e := bar.NewSQLiteKVStore(a.componentSQLitePath(id), legacyPath); e != nil {
				return store.Script{}, false, e
			}
		}
		if hasExisting && (existing.IsBar() || upgradeModule) {
			existing.Kind = store.KindBar
			if old, err := bar.Parse(existing.Source); existing.Name == "" || err == nil && existing.Name == old.Title {
				existing.Name = sp.Title
			}
			if archiveRef != "" && existing.ID != sp.ID && existing.Name == sp.Title {
				if original, ok := a.store.Script(sp.ID); ok && original.Origin == store.OriginBuiltin {
					existing.Name = sp.Title + " (SBA)"
				}
			}
			modeChanged := existing.SBASQLite != sqlite
			existing.SBASQLite = sqlite
			applySBAViews(&existing, detail)
			existing.Source = src
			existing.CommunityVersion = ver
			existing.CommunitySHA256 = sha
			existing.CommunityUpdatedAt = nowUnix
			if err := a.persistInteractiveComponent(existing, sp); err != nil {
				return store.Script{}, false, err
			}
			if upgradeModule {
				a.invalidate(existing.ID)
			}
			if modeChanged {
				a.retireBar(existing.ID)
			}
			return existing, true, nil
		}
		component := store.Script{
			SBASQLite:          sqlite,
			Source:             src,
			Origin:             store.OriginCommunity,
			CommunityID:        id,
			CommunityVersion:   ver,
			CommunitySHA256:    sha,
			CommunityUpdatedAt: nowUnix,
		}
		applySBAViews(&component, detail)
		advanceSBAArchive(&component, archiveRef)
		applyCommunityLimits(&component, resolved)
		sc, err := a.importBarScript(component, isMobile() || !component.SBAWindows.Allows("menuBar"))
		return sc, false, err
	}

	pureMeta, dataOnly := sbaDataOnlyMeta(detail)
	parsed, err := parseScript(src)
	if err != nil {
		if !dataOnly {
			return store.Script{}, false, err
		}
		parsed = store.Script{Name: pureMeta.Name, Source: src}
	}
	if detail.Manifest.Name != "" {
		parsed.Name = detail.Manifest.Name
	}
	if ver == "" {
		if m, err := a.metaOf(parsed); err == nil {
			ver = strings.TrimSpace(m.Version)
		}
	}
	if hasExisting && (!existing.IsBar() || restoreJS) && !existing.IsTable() {
		if restoreJS {
			existing.Kind = parsed.Kind
			existing.SBAWindows, existing.SBAPrimary = "", ""
		}
		existing.Name = parsed.Name
		existing.Source = parsed.Source
		existing.CommunityVersion = ver
		existing.CommunitySHA256 = sha
		existing.CommunityUpdatedAt = nowUnix
		if err := a.store.SaveScript(existing); err != nil {
			return store.Script{}, false, err
		}
		if restoreJS {
			a.retireBar(existing.ID)
		}
		a.invalidate(existing.ID)
		if !dataOnly {
			a.refreshScript(existing)
		}
		return existing, true, nil
	}
	parsed.ID = fmt.Sprintf("comm-%s-%d", id, a.now().UnixNano()%100000)
	parsed.Origin = store.OriginCommunity
	parsed.CommunityID = id
	parsed.CommunityVersion = ver
	parsed.CommunitySHA256 = sha
	parsed.CommunityUpdatedAt = nowUnix
	advanceSBAArchive(&parsed, archiveRef)
	applyCommunityLimits(&parsed, resolved)
	if meta, err := a.metaOf(parsed); err == nil && meta.DefaultSize != "" {
		parsed.Size = meta.DefaultSize
	}
	parsed.Home = !resolved.MenuOnly && !dataOnly
	if resolved.MenuOnly && !dataOnly {
		settings := a.set
		settings.SetPlacement(parsed.ID, false, store.BarPlacement{Enabled: true, MenuBar: true})
		if err := a.store.SaveComponent(parsed, &settings); err != nil {
			return store.Script{}, false, err
		}
		a.set = settings
		return parsed, false, nil
	}
	if err := a.store.SaveScript(parsed); err != nil {
		return store.Script{}, false, err
	}
	return parsed, false, nil
}

// openPublishPage navigates cleanly to /community/publish with pre-filled defaults.
func (a *app) openPublishPage() {
	if a.comm.pubAuthor == "" && a.set.Username != "" {
		a.comm.pubAuthor = a.set.Username
	}
	if a.comm.pubVersion == "" {
		a.comm.pubVersion = "1.0.0"
	}
	if a.comm.pubSource == "" {
		if a.draft.ID != "" && !a.draft.IsTable() && strings.TrimSpace(a.draft.Source) != "" {
			a.fillPublishFromScript(a.draft)
		} else {
			for _, sc := range a.store.Scripts() {
				if !sc.IsTable() && strings.TrimSpace(sc.Source) != "" {
					a.fillPublishFromScript(sc)
					break
				}
			}
		}
	}
	a.router.Push("/community/publish")
}

func (a *app) fillPublishFromScript(sc store.Script) {
	a.comm.pubSourceID = sc.ID
	a.comm.pubName = sc.Name
	a.comm.pubSource = sc.Source
	a.comm.pubID = ""
	a.comm.pubPreviewLightPNG = nil
	a.comm.pubPreviewDarkPNG = nil
	a.comm.pubPreviewLightImg = nil
	a.comm.pubPreviewDarkImg = nil
	if a.comm.pubVersion == "" {
		a.comm.pubVersion = "1.0.0"
	}
	if sc.IsBar() {
		a.comm.pubKindIdx = 1
		if sp, err := bar.Parse(sc.Source); err == nil {
			if sp.Title != "" {
				a.comm.pubName = sp.Title
			}
			a.comm.pubIcon = sp.Icon
			a.comm.pubDesc = sp.Description
			a.comm.pubCatIdx = publishCategoryIndex(sp.Category)
		}
	} else {
		a.comm.pubKindIdx = 0
		meta, _ := a.metaOf(sc)
		a.comm.pubIcon = meta.Icon
		a.comm.pubDesc = ""
		a.comm.pubCatIdx = inferCategoryIndex(sc.ID, sc.Name)
	}
}

func (a *app) pickPublishPreviewFile() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: tr("选择 PNG 预览图"),
			Filters: []mygo.FileFilter{
				{Name: "PNG Image", Extensions: []string{"png"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		raw, err := os.ReadFile(paths[0])
		if err != nil {
			a.post(func() { a.pushToast(tr("读取图片失败：")+err.Error(), "", "error", "", nil) })
			return
		}
		if len(raw) > 512*1024 {
			a.post(func() { a.pushToast(tr("图片不能超过 512 KB"), "", "error", "", nil) })
			return
		}
		img := decodePNGImage(raw)
		if img == nil || detectPreviewImageExt(raw) != ".png" {
			a.post(func() { a.pushToast(tr("仅支持标准 PNG 图片"), "", "error", "", nil) })
			return
		}
		a.post(func() {
			a.comm.pubPreviewLightPNG = raw
			a.comm.pubPreviewLightImg = img
			a.comm.pubAttachPreview = true
			a.pushToast(tr("已载入自定义预览图"), "", "success", "", nil)
		})
	}()
}

func publishCategoryIndex(cat string) int {
	cat = strings.ToLower(strings.TrimSpace(cat))
	for i, c := range publishCategories {
		if c.key == cat {
			return i
		}
	}
	return len(publishCategories) - 1
}

func inferCategoryIndex(id, name string) int {
	s := strings.ToLower(id + " " + name)
	switch {
	case strings.Contains(s, "gold") || strings.Contains(s, "fx") || strings.Contains(s, "btc") || strings.Contains(s, "hs300") || strings.Contains(s, "金") || strings.Contains(s, "汇率") || strings.Contains(s, "股"):
		return publishCategoryIndex("finance")
	case strings.Contains(s, "ip") || strings.Contains(s, "ping") || strings.Contains(s, "net") || strings.Contains(s, "网络"):
		return publishCategoryIndex("network")
	case strings.Contains(s, "weather") || strings.Contains(s, "clock") || strings.Contains(s, "cal") || strings.Contains(s, "weight") || strings.Contains(s, "year") || strings.Contains(s, "bing") || strings.Contains(s, "天气") || strings.Contains(s, "体重") || strings.Contains(s, "倒数"):
		return publishCategoryIndex("life")
	case strings.Contains(s, "cpu") || strings.Contains(s, "mem") || strings.Contains(s, "sys") || strings.Contains(s, "glass") || strings.Contains(s, "aqi"):
		return publishCategoryIndex("system")
	default:
		return publishCategoryIndex("other")
	}
}

func (a *app) submitPublish() {
	if a.comm.pubBusy {
		return
	}
	if a.communityOfflineBlocked() {
		a.pushToast(tr("离线模式"), "", "error", "", nil)
		return
	}
	cl := a.communityClient()
	if !cl.CanPublish() {
		a.pushToast(tr("当前社区源为只读 GitHub 仓库，请使用开放市场网关地址发布"), "", "error", "", nil)
		return
	}
	name := strings.TrimSpace(a.comm.pubName)
	src := a.comm.pubSource
	if name == "" {
		a.pushToast(tr("请先填写组件名称"), "", "error", "", nil)
		return
	}
	if strings.TrimSpace(src) == "" {
		a.pushToast(tr("组件源码不能为空"), "", "error", "", nil)
		return
	}
	kind := "js"
	if a.comm.pubKindIdx == 1 {
		kind = "bar"
	}
	cat := "other"
	if a.comm.pubCatIdx >= 0 && a.comm.pubCatIdx < len(publishCategories) {
		cat = publishCategories[a.comm.pubCatIdx].key
	}
	author := strings.TrimSpace(a.comm.pubAuthor)
	if author != "" && author != a.set.Username {
		a.set.Username = author
		_ = a.store.SetSettings(a.set)
	}
	req := community.PublishRequest{
		ID:          strings.TrimSpace(a.comm.pubID),
		Kind:        kind,
		Name:        name,
		Version:     strings.TrimSpace(a.comm.pubVersion),
		Author:      author,
		Category:    cat,
		Icon:        strings.TrimSpace(a.comm.pubIcon),
		Description: strings.TrimSpace(a.comm.pubDesc),
		Source:      src,
		Changelog:   strings.TrimSpace(a.comm.pubChangelog),
	}
	if rawMock := strings.TrimSpace(a.comm.pubMock); rawMock != "" {
		if !json.Valid([]byte(rawMock)) {
			a.pushToast(tr("演示 mock 数据必须是合法 JSON"), "", "error", "", nil)
			return
		}
		req.Mock = json.RawMessage(rawMock)
	}
	if a.comm.pubAttachPreview {
		if len(a.comm.pubPreviewLightPNG) > 0 {
			req.PreviewPNG = base64.StdEncoding.EncodeToString(a.comm.pubPreviewLightPNG)
		}
		if len(a.comm.pubPreviewDarkPNG) > 0 {
			req.PreviewDarkPNG = base64.StdEncoding.EncodeToString(a.comm.pubPreviewDarkPNG)
		}
	}

	a.comm.pubBusy = true
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		res, err := cl.Publish(ctx, req)
		a.post(func() {
			a.comm.pubBusy = false
			if err != nil {
				a.pushToast(err.Error(), "", "error", "", nil)
				return
			}
			msg := res.Message
			if msg == "" {
				msg = tr("已直接发布到开放社区仓库")
			}
			a.comm.pubID = ""
			a.comm.loaded = false
			a.loadCommunity()
			if a.router.Path() == "/community/publish" {
				a.router.Back()
			}
			if res.Mode == "direct" && a.canShareWidget(res.ID) {
				a.pushToast(msg+" · "+res.ID, "", "success", tr("立即分享"), func() {
					a.showWidgetShare(res.Widget)
				})
				return
			}
			a.pushToast(msg+" · "+res.ID, "", "success", tr("查看"), func() {
				a.openCommunityDetailPage(res.ID)
			})
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) filteredCommunityItems() []community.Widget {
	return a.filteredCommunityItemsWith(a.installedCommunityMap())
}

// Use the static catalog without executing components while browsing.
// Older listings without window metadata retain their historical categories.
func communityHasWindow(w community.Widget, surface string) bool {
	if w.SBAListing != nil && len(w.SBAListing.Windows) > 0 {
		return slices.Contains(w.SBAListing.Windows, surface)
	}
	if surface == "panel" {
		return w.Kind == "bar" || w.MenuOnly
	}
	return !w.MenuOnly && w.Kind != "bar"
}

func (a *app) filteredCommunityItemsWith(installed map[string]store.Script) []community.Widget {
	q := strings.ToLower(strings.TrimSpace(a.comm.search))
	surface := ""
	switch a.comm.kindIdx {
	case 1:
		surface = "home"
	case 2:
		surface = "panel"
	}
	wantCat := a.comm.category

	out := make([]community.Widget, 0, len(a.comm.items))
	var unavailable []community.Widget
	for _, w := range a.comm.items {
		if surface != "" && !communityHasWindow(w, surface) {
			continue
		}
		if wantCat != "" && w.Category != wantCat {
			continue
		}
		if a.comm.statusFilter > 0 {
			st, _, _ := a.communityWidgetState(w, installed)
			if a.comm.statusFilter == 1 && st == commStatusNotInstalled {
				continue
			}
			if a.comm.statusFilter == 2 && st != commStatusUpdateAvailable {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(w.ID + " " + w.Name + " " + w.Description + " " + w.Author + " " + w.Category)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		if communityIndexSpec(w).SupportsOS(caps.OS()) && community.AppVersionCompatible(versionString(), w.MinAppVersion) {
			out = append(out, w)
		} else {
			unavailable = append(unavailable, w)
		}
	}
	return append(out, unavailable...)
}

func categoryLabel(key string) string {
	for _, c := range communityCategories {
		if c.key == key && c.key != "" {
			return tr(c.label)
		}
	}
	return tr("其他")
}

func communityPlatformLabel(platforms []string) string {
	return platformLabel(communityIndexSpec(community.Widget{Platforms: platforms}))
}

func permissionLabel(perm string) (label string, danger bool) {
	switch strings.ToLower(perm) {
	case "network":
		return tr("联网"), false
	case "notifications":
		return tr("系统通知"), false
	case "camera-preview", "camera":
		return tr("本机摄像头预览"), true
	case "shell", "exec":
		return tr("本地命令"), true
	case "files":
		return tr("文件"), true
	case "cookies":
		return "Cookie", false
	default:
		return perm, false
	}
}

func safeCommunityIcon(name, kind string) string {
	if name != "" && icon(name) != nil {
		return name
	}
	if kind == "bar" {
		return "panel-left"
	}
	return "layout-grid"
}

// community renders the open GitHub-backed widget marketplace catalog.
func (a *app) community(compact bool) {
	p := pal()
	cl := a.communityClient()
	a.loadCommunity()
	installed := a.installedCommunityMap()
	installedCount, updatableCount := 0, 0
	for _, w := range a.comm.items {
		st, _, _ := a.communityWidgetState(w, installed)
		switch st {
		case commStatusUpToDate, commStatusUpdating:
			installedCount++
		case commStatusUpdateAvailable:
			installedCount++
			if communityIndexSpec(w).SupportsOS(caps.OS()) && community.AppVersionCompatible(versionString(), w.MinAppVersion) {
				updatableCount++
			}
		}
	}

	scrollEl := a.pageTracked("community:list", compact, func() {
		if compact {
			header(tr("社区市场"), "", func() {
				if a.comm.batchUpdating {
					btn(fmt.Sprintf(tr("更新中 %d/%d"), a.comm.batchDone, a.comm.batchTotal))
					btn(tr("发布组件")).OnClick(func() {
						a.openPublishPage()
					})
				} else if updatableCount > 0 {
					btn(fmt.Sprintf(tr("全部更新 (%d)"), updatableCount)).OnClick(func() {
						a.updateAllCommunityWidgets()
					})
					primaryBtn(tr("发布组件")).OnClick(func() {
						a.openPublishPage()
					})
				} else {
					primaryBtn(tr("发布组件")).OnClick(func() {
						a.openPublishPage()
					})
				}
				btn(tr("刷新")).OnClick(func() {
					a.refreshCommunity()
				})
				toolbarIconBtn("comm-mobile-agent-guide", "help-circle", tr("想要更多组件？查看 AI Agent 生成指南"), false, a.agentGuideOpen).OnClick(func() {
					a.openAgentGuideModal()
				})
			})
		}

		// Search & filter bar (no banner above it, so installing never shifts top layout).
		a.communityFilterBar(compact, installedCount, updatableCount)

		if a.comm.err != "" {
			ui.Text(a.comm.err).Style(style.FontSize(fsSmall), style.TextColor(p.up))
		}
		filtered := a.filteredCommunityItemsWith(installed)
		switch {
		case a.communityOfflineBlocked() && len(a.comm.items) == 0:
			card().Children(func() {
				empty("globe", tr("离线模式"), tr("离线模式下不连接社区市场"))
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Wrap(true), style.Gap(8), style.Padding(0, 0, 14, 0)).Children(func() {
					primaryBtn(tr("关闭离线模式")).OnClick(func() {
						a.set.Offline = false
						a.saveSettings()
						a.invalidateAll()
						a.pushToast(tr("离线模式已关闭，正在连接市场。"), "", "info", "", nil)
						a.loadCommunity()
					})
					btn(tr("浏览离线快照")).OnClick(func() {
						if !a.hydrateCommunitySnapshot(true) {
							a.pushToast(tr("当前没有可用的离线快照"), "", "error", "", nil)
						}
						a.bump()
					})
				})
			})
		case !cl.Configured():
			card().Children(func() {
				empty("globe", tr("还没有连接社区"), tr("到「设置」里填写开放社区地址或 GitHub 仓库地址。"))
			})
		case a.comm.loading && len(a.comm.items) == 0:
			card().Children(func() {
				loadingBlock(tr("正在加载社区市场…"), tr("正在从开放 GitHub 仓库同步组件目录。"))
			})
		case len(a.comm.items) == 0 && a.comm.err == "":
			card().Children(func() {
				empty("users", tr("社区里还没有组件"), tr("点击右上角「发布组件」，无需登录即可直接上传第一个组件。"))
			})
		case len(filtered) == 0:
			card().Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(0, 0, 14, 0)).Children(func() {
					empty("globe", tr("没有匹配的组件"), tr("换个关键词或切换分类与类型筛选试试。"))
					btn(tr("重置筛选")).OnClick(func() {
						a.comm.search = ""
						a.comm.kindIdx = 0
						a.comm.category = ""
						a.comm.statusFilter = 0
						a.bump()
					})
				})
			})
		default:
			cols := 2
			if compact {
				cols = 1
			} else if a.contentW() > 960 {
				cols = 3
			}
			w := (a.contentW() - cardGap*float32(cols-1)) / float32(cols)
			ui.Row().Style(style.Wrap(true), style.Gap(cardGap)).Children(func() {
				for _, item := range filtered {
					a.communityCard(item, w, installed)
				}
			})
		}
	})

	refSig := ensureBoolSig(&a.commRefresh)
	ui.Watch(func() bool {
		return refSig.Get() && !a.comm.loading
	}, func(stale, _ bool) {
		if stale {
			refSig.Set(false)
		}
	})
	scrollEl.PullToRefresh(refSig, func() {
		a.refreshCommunity()
		if !a.comm.loading {
			refSig.Set(false)
		}
		a.bump()
	})
}

func (a *app) communityFilterBar(compact bool, installedCount, updatableCount int) {
	p := pal()
	showStatus := installedCount > 0 || updatableCount > 0 || a.comm.statusFilter != 0
	renderStatusBtns := func() {
		if !showStatus {
			return
		}
		type statusOpt struct {
			idx   int
			label string
			warn  bool
		}
		statusOpts := []statusOpt{{0, tr("所有状态"), false}}
		if installedCount > 0 || a.comm.statusFilter == 1 {
			statusOpts = append(statusOpts, statusOpt{1, fmt.Sprintf(tr("已安装 (%d)"), installedCount), false})
		}
		if updatableCount > 0 || a.comm.statusFilter == 2 {
			statusOpts = append(statusOpts, statusOpt{2, fmt.Sprintf(tr("可更新 (%d)"), updatableCount), updatableCount > 0})
		}
		for _, opt := range statusOpts {
			opt := opt
			active := a.comm.statusFilter == opt.idx
			fg, bg := p.muted, p.chip
			if opt.warn && !active {
				fg, bg = p.warn, p.warn.Alpha(0.14)
			}
			if active {
				fg, bg = p.accent, p.accentSoft
				if opt.warn {
					fg, bg = p.warn, p.warn.Alpha(0.22)
				}
			}
			r := float32(radControl)
			if isMac() {
				r = 0
				if active {
					fg, bg = macWhite, macAccent
				} else {
					fg, bg = macBlack, macFace
				}
			}
			bAttrs := []style.Attr{
				style.NoShrink(true), style.Padding(4, 10), style.Radius(r),
				style.Background(bg), style.Cursor(style.CursorPointer),
			}
			if isMac() {
				bAttrs = append(bAttrs, style.BorderWidth(1), style.BorderColor(macBlack))
			}
			ui.ButtonBase().Key(fmt.Sprintf("comm-status-%d", opt.idx)).
				Style(bAttrs...).
				Label(opt.label).
				Children(func() {
					ui.Text(opt.label).Style(style.FontSize(fsSmall), style.TextColor(fg), style.NoWrap(true))
				}).OnClick(func() {
				a.comm.statusFilter = opt.idx
				a.bump()
			})
		}
	}
	renderCats := func() {
		for _, cat := range communityCategories {
			cat := cat
			active := a.comm.category == cat.key
			fg, bg := p.muted, p.chip
			if active {
				fg, bg = p.accent, p.accentSoft
			}
			r := float32(radControl)
			if isMac() {
				r = 0
				if active {
					fg, bg = macWhite, macAccent
				} else {
					fg, bg = macBlack, macFace
				}
			}
			bAttrs := []style.Attr{
				style.NoShrink(true), style.Padding(4, 10), style.Radius(r),
				style.Background(bg), style.Cursor(style.CursorPointer),
			}
			if isMac() {
				bAttrs = append(bAttrs, style.BorderWidth(1), style.BorderColor(macBlack))
			}
			ui.ButtonBase().Key("comm-cat-" + cat.key).
				Style(bAttrs...).
				Label(tr(cat.label)).
				Children(func() {
					ui.Text(tr(cat.label)).Style(style.FontSize(fsSmall), style.TextColor(fg), style.NoWrap(true))
				}).OnClick(func() {
				if a.comm.category != cat.key {
					a.hapticSelection()
				}
				a.comm.category = cat.key
				a.bump()
			})
		}
	}

	ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
		if compact {
			textInput(&a.comm.search, tr("搜索组件名称、简介或作者…"), a.bump).Style(style.Width(style.Fill))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
				segmented(&a.comm.kindIdx, a.bump, tr("全部"), tr("卡片"), tr("面板"))
				if !isMobile() {
					btn(tr("导入组件包")).OnClick(func() {
						a.pickImportWidgetZip()
					})
				}
			})
			ui.ScrollView().Scrollbars(false).Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(renderCats)
			})
			if showStatus {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(renderStatusBtns)
			}
		} else {
			// Desktop: 2 compact rows so catalog cards sit cleanly above the fold.
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
				textInput(&a.comm.search, tr("搜索组件名称、简介或作者…"), a.bump).Style(style.Width(250))
				segmented(&a.comm.kindIdx, a.bump, tr("全部"), tr("卡片"), tr("面板"))
				ui.Spacer()
				if a.comm.loading {
					ui.Row().Style(style.Align(style.Center), style.Gap(5), style.NoShrink(true)).Children(func() {
						brandLoader(12, p.muted)
						ui.Text(tr("同步中…")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
					})
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				renderCats()
				if showStatus {
					ui.Spacer()
					renderStatusBtns()
				}
			})
		}
	})
}

func (a *app) communityCard(w community.Widget, width float32, installedMap map[string]store.Script) {
	p := pal()
	resolved := communityIndexSpec(w)
	osOK := resolved.SupportsOS(caps.OS())
	verOK := community.AppVersionCompatible(versionString(), w.MinAppVersion)
	available := osOK && verOK
	status, localSc, localVer := a.communityWidgetState(w, installedMap)
	installed := status != commStatusNotInstalled
	fb, hasFB := a.commItemFeedbackOf(w.ID)
	kindTag := communityKindLabel(w)

	card().Key("comm-card-"+w.ID).Style(style.Width(width), style.Padding(14), style.Gap(10)).Children(func() {
		// Clickable preview stage + header + description navigates straight to /community/{id}.
		stageBG := p.sidebar
		if isMac() {
			stageBG = macFace
		}
		stageRad := float32(radControl + 2)
		if isMac() {
			stageRad = 0
		}

		bodyBtn := ui.ButtonBase().Key("comm-open-"+w.ID).
			Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(10), style.Cursor(style.CursorPointer)).
			Label(w.Name)

		bodyBtn.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
				// Autonomous locally-rendered & disk-cached thumbnail stage (borderless on default skin).
				stageAttrs := []style.Attr{
					style.Width(style.Fill), style.Height(148), style.Radius(stageRad),
					style.Background(stageBG), style.Align(style.Center), style.Justify(style.Center),
					style.Overflow(style.Clip),
				}
				if isMac() {
					stageAttrs = append(stageAttrs, style.BorderWidth(1), style.BorderColor(macBlack))
				}
				stage := ui.Box().Style(stageAttrs...)
				near := stage.InView(ui.InViewOptions{Margin: style.Edges{Top: 96, Bottom: 96}})
				stage.Children(func() {
					ui.Show(near.Get, func() {
						a.communityPreviewView(w, p.dark, func(prev *commPreviewEntry) {
							imgSrc := prev.image(p.dark)
							if imgSrc != nil {
								src := imgSrc
								ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill))
							} else {
								ui.Column().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
									communityIconBadge(w.ID, w.Icon, w.Kind, w.Category, 44)
									lbl := tr("本地渲染预览中…")
									if !available {
										lbl = tr("说明文档")
									} else if prev != nil && !prev.loading {
										lbl = tr("点击进入详情实时预览")
									}
									ui.Text(lbl).Style(style.FontSize(fsTiny), style.TextColor(p.faint))
								})
							}
						})
					})
				})

				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
					if isMac() {
						communityIconBadge(w.ID, w.Icon, w.Kind, w.Category, 28)
					} else {
						communityIconBadge(w.ID, w.Icon, w.Kind, w.Category, 32)
					}
					ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
						ui.Text(w.Name).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Ellipsis("…"))
						author := w.Author
						if author == "" {
							author = tr("匿名开发者")
						}
						verLabel := ""
						if status == commStatusUpdateAvailable && localVer != "" && w.Version != "" && localVer != w.Version {
							verLabel = "v" + localVer + " → v" + w.Version
						} else if w.Version != "" {
							verLabel = "v" + w.Version
						}
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
							ui.Text(author).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.SingleLine(true), style.Ellipsis("…"))
							if verLabel != "" {
								ui.Text(verLabel).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.FontFeatures("tnum"), style.NoWrap(true))
							}
						})
					})
					ui.Text(kindTag).Style(style.FontSize(fsTiny), style.FontWeight(500), style.TextColor(p.faint), style.NoWrap(true))
				})

				if w.Description != "" {
					ui.Text(w.Description).Style(style.FontSize(fsCaption), style.TextColor(p.muted))
				}
			})
		}).OnClick(func() {
			a.openCommunityDetailPage(w.ID)
		})

		// Category (quiet) + exceptions-only alerts & actionable status.
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
			chip(categoryLabel(w.Category), p.muted, p.chip)
			if label := platformLabel(resolved); label != "" && !(resolved.MenuOnly && resolved.Supports(caps.Desktop)) {
				chip(label, p.warn, p.warn.Alpha(0.14))
			}
			if resolved.MenuOnly {
				chip(tr("仅菜单栏"), p.muted, p.chip)
			}
			for _, perm := range w.Permissions {
				if lbl, danger := permissionLabel(perm); danger {
					chip(lbl, p.warn, p.warn.Alpha(0.16))
				}
			}
			switch status {
			case commStatusUpdating:
				chip(tr("更新中…"), p.accent, p.accentSoft)
			case commStatusUpdateAvailable:
				lbl := tr("可更新")
				if localVer != "" && w.Version != "" && localVer != w.Version {
					lbl = fmt.Sprintf(tr("可更新 v%s → v%s"), localVer, w.Version)
				}
				chip(lbl, p.warn, p.warn.Alpha(0.18))
			case commStatusUpToDate:
				if !a.isCommunityComponentEnabled(localSc) {
					chip(tr("已停用"), p.muted, p.chip)
				}
			}
			if hasFB && fb.status == "error" {
				chip(tr("更新失败"), p.up, p.up.Alpha(0.15))
			}
		})

		if hasFB && fb.status == "error" && fb.msg != "" {
			ui.Text(fb.msg).Style(style.FontSize(fsTiny), style.TextColor(p.up), style.SingleLine(true), style.Ellipsis("…"))
		}

		// Action footer (entire card above already opens detail; no redundant Details button).
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6)).Children(func() {
			if !available {
				reason := tr("此设备不支持")
				if osOK && !verOK {
					reason = errMinAppVersion(w.MinAppVersion).Error()
				}
				ui.Text(reason).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
			} else {
				switch status {
				case commStatusUpdating:
					btn(tr("更新中…")).Key("comm-busy-" + w.ID)
				case commStatusUpdateAvailable:
					btn(tr("更新")).Key("comm-upd-" + w.ID).OnClick(func() {
						a.installCommunityWidget(w)
					})
				case commStatusUpToDate:
					btn(tr("打开")).Key("comm-openlocal-" + w.ID).OnClick(func() {
						a.router.Push(componentEditorURL(localSc.ID, ""))
					})
				default:
					btn(tr("安装")).Key("comm-inst-" + w.ID).OnClick(func() {
						a.installCommunityWidget(w)
					})
				}
			}
			ui.Spacer()
			if installed && status != commStatusUpdating {
				toggleLbl := tr("停用")
				if !a.isCommunityComponentEnabled(localSc) {
					toggleLbl = tr("启用")
				}
				btn(toggleLbl).Key("comm-toggle-" + w.ID).OnClick(func() {
					a.toggleCommunityComponentEnabled(localSc)
				})
				if a.canDelete(localSc) {
					toolbarIconBtn("comm-del-"+w.ID, "trash-2", tr("卸载"), false, true).OnClick(func() {
						a.askDelete(localSc)
					})
				}
			}
		})
	})
}

// communityDetailPage renders the dedicated /community/{id} detail page with:
//   - Live interactive sandbox preview (before installing!)
//   - Local disk-cached Light/Dark screenshots
//   - Inspectable source & permission audit
func (a *app) communityDetailPage(id string, compact bool) {
	c := ui.Current()
	p := pal()
	a.loadCommunityDetail(id)

	a.pageTracked("community:detail:"+id, compact, func() {
		if compact {
			title := id
			if a.comm.detail != nil && a.comm.detail.Manifest.Name != "" {
				title = a.comm.detail.Manifest.Name
			}
			subheader(a, title, "", nil)
		}

		if a.comm.detailLoading {
			card().Style(style.Width(style.Fill)).Children(func() {
				loadingBlock(tr("正在加载组件详情…"), tr("正在拉取并缓存源码，准备本地沙箱渲染效果。"))
			})
			return
		}
		if a.comm.detailErr != "" {
			card().Style(style.Width(style.Fill)).Children(func() {
				empty("info", tr("无法加载组件详情"), a.comm.detailErr)
				btn(tr("重试")).OnClick(func() {
					a.fetchCommunityDetail(id, true)
					a.bump()
				})
			})
			return
		}
		if a.comm.detail == nil {
			return
		}

		detail := *a.comm.detail
		m := detail.Manifest
		if a.comm.detailTab == 0 && a.comm.detailUnavailable == "" && m.Kind != "table" {
			a.ensureDetailSandbox(detail)
		}

		detailCardPad := float32(18)
		if compact {
			detailCardPad = 14
		}
		screenshotTab := tr("本地渲染截图")
		if detail.SBA != nil {
			screenshotTab = tr("效果截图")
		}
		showcase := func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
					if compact {
						ui.ScrollView().Scrollbars(false).Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill)).Children(func() {
							segmented(&a.comm.detailTab, a.bump, tr("实时预览"), screenshotTab, tr("源码"), tr("说明文档"))
						})
					} else {
						segmented(&a.comm.detailTab, a.bump, tr("实时预览"), screenshotTab, tr("源码"), tr("说明文档"))
						ui.Spacer()
					}
					if a.comm.detailTab == 0 {
						if m.Kind == "bar" || bar.IsBarSource(detail.Source) {
							a.previewThemeSwitcher(p, &a.comm.detailTheme, "community-theme-")
						} else if m.Kind != "table" && a.comm.sandboxJSScript != nil {
							if a.comm.sandboxJSScript != nil && a.comm.sandboxJSScript.Meta.Menubar {
								choose(&a.comm.detailPreviewSize, a.bump, tr("中卡"), tr("大卡"), tr("菜单面板"))
							} else {
								choose(&a.comm.detailPreviewSize, a.bump, tr("中卡"), tr("大卡"))
							}
						}
					} else if a.comm.detailTab == 1 {
						choose(&a.comm.detailImgTheme, a.bump, tr("跟随明暗"), tr("浅色"), tr("深色"))
					}
				})

				switch a.comm.detailTab {
				case 0:
					a.communityLiveSandboxView(detail, compact)
				case 1:
					a.communityCachedScreenshotView(detail)
				case 3:
					card().Style(style.Width(style.Fill), style.Padding(detailCardPad)).Children(func() {
						a.communityMarkdownDocView(detail)
					})
				default:
					card().Style(style.Width(style.Fill), style.Padding(detailCardPad), style.Gap(10)).Children(func() {
						source := detail.Source
						if detail.SBA != nil {
							hint(detail.SBA.Definition.Provider.Entry)
							source = detail.SBA.ProviderSource
						}
						srcCopy := source
						textArea(&srcCopy, "", 16).
							Capitalize(ui.CapitalizeNone).
							Autocorrect(false).
							Style(style.Font("monospace"), style.FontSize(fsTiny))
						ui.Row().Style(style.Gap(8)).Children(func() {
							btn(tr("复制源码")).OnClick(func() {
								copyText(source)
								c.Toast(tr("已复制源码"))
							})
						})
					})
				}
			})
		}

		infoSidebar := func() {
			card().Style(style.Width(style.Fill), style.Padding(detailCardPad), style.Gap(12)).Children(func() {
				author := m.Author
				if author == "" {
					author = tr("匿名开发者")
				}
				if compact {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
						if isMac() {
							communityIconBadge(m.ID, m.Icon, m.Kind, m.Category, 34)
						} else {
							communityIconBadge(m.ID, m.Icon, m.Kind, m.Category, 38)
						}
						ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
							ui.Text(m.Name).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold), style.SingleLine(true), style.Ellipsis("…"))
							ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
								ui.Text(author).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
								if m.Version != "" {
									ui.Text("v"+m.Version).Style(style.FontSize(fsTiny), style.FontFeatures("tnum"), style.TextColor(p.faint))
								}
							})
						})
					})
				} else {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
						communityIconBadge(m.ID, m.Icon, m.Kind, m.Category, 30)
						ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
							ui.Text(author).Style(style.FontSize(fsSmall), style.FontWeight(550), style.TextColor(p.text), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
							if m.Version != "" {
								ui.Text("v"+m.Version).Style(style.FontSize(fsTiny), style.FontFeatures("tnum"), style.TextColor(p.faint), style.NoWrap(true))
							}
						})
					})
				}

				if m.Description != "" {
					ui.Text(m.Description).Style(style.FontSize(fsCaption), style.TextColor(p.muted))
				}
				if a.comm.detailUnavailable != "" {
					hint(a.comm.detailUnavailable)
				}

				ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
					if compact {
						ui.Text(communityKindLabel(m)).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.NoWrap(true))
					}
					chip(categoryLabel(m.Category), p.muted, p.chip)
					if label := communityPlatformLabel(m.Platforms); label != "" {
						chip(label, p.warn, p.warn.Alpha(0.14))
					}
					if m.MenuOnly {
						chip(tr("仅菜单栏"), p.muted, p.chip)
					}
				})

				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.hairline))

				// Security & Permission review.
				ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					ui.Text(tr("权限与安全审查")).Style(style.FontSize(fsSmall), style.FontWeight(600))
					if len(m.Permissions) == 0 {
						ui.Text(tr("无特殊权限")).Style(style.FontSize(fsTiny), style.TextColor(p.faint))
					} else {
						hasDanger := false
						ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
							for _, perm := range m.Permissions {
								lbl, danger := permissionLabel(perm)
								if danger {
									hasDanger = true
									chip(lbl, p.warn, p.warn.Alpha(0.16))
								} else {
									chip(lbl, p.muted, p.chip)
								}
							}
						})
						if hasDanger {
							ui.Row().Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(radControl), style.Background(p.warn.Alpha(0.12))).Children(func() {
								ui.Text(tr("提示：该组件声明了本地命令或文件权限，建议先在左侧审阅源码再安装。")).
									Style(style.FontSize(fsTiny), style.TextColor(p.warn))
							})
						}
					}
				})

				placementText := communityPlacementLabel(detail)
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
					ui.Text(tr("安装后位置")).Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.Grow(1))
					ui.Text(placementText).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
				})

				if m.SHA256 != "" && len(m.SHA256) >= 12 {
					openSig := bindBoolSig(&a.comm.detailPkgOpen, nil)
					disc := ui.CollapsibleBase(openSig)
					disc.Trigger.Key("comm-pkg-info:"+m.ID).Label(tr("包信息")).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6), style.Padding(2, 0), style.Cursor(style.CursorPointer), style.Hover(style.Background(p.hover)), style.Radius(radControl)).Children(func() {
						ui.Dynamic(func() {
							ui.Icon(icon("chevron-right")).Style(style.FontSize(11), style.TextColor(p.muted), style.Rotate(degForOpen(openSig.Get())))
							ui.Text(tr("包信息")).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
						})
						ui.Spacer()
					})
					disc.Panel(func(panel ui.Element) {
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(4, 0, 0, 14)).Children(func() {
							ui.Text("SHA-256").Style(style.FontSize(fsTiny), style.TextColor(p.faint), style.Grow(1))
							ui.Text(m.SHA256[:12]).Style(style.Font("monospace"), style.FontSize(fsTiny), style.TextColor(p.muted))
						})
					})
				}

				// Version status & primary actions (single source on desktop sidebar and mobile).
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.hairline))
				installedMap := a.installedCommunityMap()
				wForStatus := m
				if idxW, ok := a.findCommunityWidget(m.ID); ok {
					wForStatus = idxW
				}
				status, localSc, localVer := a.communityWidgetState(wForStatus, installedMap)
				installed := status != commStatusNotInstalled
				fb, hasFB := a.commItemFeedbackOf(m.ID)

				ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
					if status == commStatusUpdateAvailable || status == commStatusUpToDate {
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6), style.Wrap(true)).Children(func() {
							switch status {
							case commStatusUpdateAvailable:
								verText := tr("可更新")
								if localVer != "" && wForStatus.Version != "" && localVer != wForStatus.Version {
									verText = fmt.Sprintf(tr("本地 v%s → 市场 v%s"), localVer, wForStatus.Version)
								}
								chip(verText, p.warn, p.warn.Alpha(0.18))
								if strings.TrimSpace(detail.Changelog) != "" {
									ui.Spacer()
									btn(tr("查看更新日志")).OnClick(func() {
										a.comm.detailTab = 3
										a.bump()
									})
								}
							case commStatusUpToDate:
								verText := tr("已最新")
								if localVer != "" {
									verText = fmt.Sprintf(tr("已最新 v%s"), localVer)
								}
								ui.Text(verText).Style(style.FontSize(fsTiny), style.FontFeatures("tnum"), style.TextColor(p.muted))
								if !a.isCommunityComponentEnabled(localSc) {
									chip(tr("已停用"), p.muted, p.chip)
								}
							}
						})
					}

					if hasFB && fb.status == "error" && fb.msg != "" {
						ui.Row().Style(style.Width(style.Fill), style.Padding(6, 10), style.Radius(radControl), style.Background(p.up.Alpha(0.12))).Children(func() {
							ui.Text(tr("上次操作失败：")+fb.msg).Style(style.FontSize(fsTiny), style.TextColor(p.up), style.Wrap(true))
						})
					}

					if status == commStatusUpToDate {
						primaryBtn(tr("打开组件")).Style(style.Width(style.Fill)).OnClick(func() {
							a.router.Push(componentEditorURL(localSc.ID, ""))
						})
					} else if a.comm.detailUnavailable == "" {
						switch status {
						case commStatusUpdating:
							btn(tr("更新中…")).Style(style.Width(style.Fill))
						case commStatusUpdateAvailable:
							primaryBtn(tr("更新到最新")).Style(style.Width(style.Fill)).OnClick(func() {
								a.installCommunityWidget(wForStatus)
							})
						default:
							primaryBtn(tr("安装到本地")).Style(style.Width(style.Fill)).OnClick(func() {
								a.installCommunityWidget(wForStatus)
							})
						}
					}
					if installed && status != commStatusUpdating {
						ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Wrap(true)).Children(func() {
							if status == commStatusUpToDate {
								if a.comm.detailUnavailable == "" {
									btn(tr("重新安装")).Style(style.Grow(1)).OnClick(func() {
										a.installCommunityWidget(wForStatus)
									})
								}
							} else {
								btn(tr("打开组件")).Style(style.Grow(1)).OnClick(func() {
									a.router.Push(componentEditorURL(localSc.ID, ""))
								})
							}
							toggleLbl := tr("停用")
							if !a.isCommunityComponentEnabled(localSc) {
								toggleLbl = tr("启用")
							}
							btn(toggleLbl).OnClick(func() {
								a.toggleCommunityComponentEnabled(localSc)
							})
							if a.canDelete(localSc) {
								btn(tr("卸载")).OnClick(func() {
									a.askDelete(localSc)
								})
							}
						})
					}
					if installed && !isMobile() {
						a.installedSBAExportButtons(localSc)
					}
					if compact && a.canShareWidget(m.ID) {
						btn(tr("分享组件")).Style(style.Width(style.Fill)).OnClick(func() { a.showWidgetShare(m) })
					}
					if detail.GitHubURL != "" {
						btn(tr("复制 GitHub 地址")).Style(style.Width(style.Fill)).OnClick(func() {
							copyText(detail.GitHubURL)
							c.Toast(tr("已复制 GitHub 源码地址"))
						})
					}
					if compact && !isMobile() {
						btn(tr("导出组件包 (.sba / .zip)")).Style(style.Width(style.Fill)).OnClick(func() {
							a.exportCommunityWidgetZip(detail)
						})
					}
				})
			})
		}

		if compact || a.contentW() < 860 {
			showcase()
			infoSidebar()
			return
		}
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(cardGap)).Children(func() {
			ui.Column().Style(style.Grow(2), style.MinWidth(0)).Children(showcase)
			ui.Column().Style(style.Width(310), style.NoShrink(true)).Children(infoSidebar)
		})
	})
}

func (a *app) communityLiveSandboxView(detail community.WidgetDetail, compact bool) {
	if a.comm.detailUnavailable != "" {
		hint(a.comm.detailUnavailable)
		return
	}
	p := pal()
	m := detail.Manifest

	// Optional live-network test toggle if the widget accesses network APIs.
	hasNet := false
	for _, perm := range m.Permissions {
		if strings.EqualFold(perm, "network") {
			hasNet = true
			break
		}
	}
	if hasNet && !a.set.Offline {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(tr("联网试跑（实时数据）")).Style(style.FontSize(fsSmall), style.TextColor(p.muted), style.Grow(1))
			if !a.comm.detailLiveNet && len(detail.Mock) > 0 {
				chip(tr("离线演示数据"), p.accent, p.accentSoft)
			}
			live := a.comm.detailLiveNet
			sw(&live, func() {
				a.comm.detailLiveNet = live
				a.ensureDetailSandbox(detail)
				a.bump()
			})
		})
	} else if len(detail.Mock) > 0 {
		ui.Text(tr("离线演示数据")).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
	}

	if a.comm.sandboxJSErr != "" {
		ui.Text(a.comm.sandboxJSErr).Style(style.FontSize(fsSmall), style.TextColor(p.up))
		return
	}

	stageBG := p.sidebar
	if m.Kind == "bar" || bar.IsBarSource(detail.Source) {
		a.communityBarStage(detail, compact)
		return
	}
	if m.Kind == "table" {
		communityTablePreview(detail)
		return
	}
	if a.comm.sandboxDataOnly {
		hint(tr("纯数据，无视图"))
		return
	}
	if a.comm.sandboxJSLoading {
		ui.Column().Style(style.Width(style.Fill), style.Height(220), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Text(tr("正在沙箱运行脚本…")).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
		})
		return
	}
	s := a.comm.sandboxJSScript
	if s == nil {
		return
	}
	meta := s.Meta
	res := a.comm.sandboxJSRes
	sc := store.Script{ID: "comm-sandbox-" + m.ID, Name: m.Name, Source: detail.Source, Home: true}
	if a.comm.detailPreviewSize >= 2 && !meta.Menubar {
		a.comm.detailPreviewSize = 0
	}

	if a.comm.detailPreviewSize == 2 && meta.Menubar {
		sum := a.resolveScriptMenuBar(sc, meta, &runState{res: res})
		iconName := safeCommunityIcon(res.Icon, "js")
		ui.Column().Style(style.Width(style.Fill), style.Background(stageBG), style.Radius(14), style.BorderWidth(1), style.BorderColor(p.hairline), style.Padding(20), style.Align(style.Center), style.Justify(style.Center), style.Gap(10)).Children(func() {
			renderTrayPreviewBar(p, iconName, sum.Title, sum.Tooltip, sum.Degraded, sum.RefreshSec)
			a.renderScriptMenuCard(sc, &runState{res: res}, meta, barThemeFor(a.comm.detailTheme), false)
		})
		return
	}

	cardW, cardH := float32(320), float32(216)
	span := 4
	if a.comm.detailPreviewSize == 1 || isBento(res.Chart) || strings.EqualFold(meta.DefaultSize, "wide") || strings.EqualFold(meta.DefaultSize, "large") {
		cardW, cardH = 480, 260
		span = 6

	}
	sandboxApp := newSandboxApp(a.now, !a.comm.detailLiveNet)
	metaKey := curLang() + "\x00" + sc.ID + "\x00" + sc.Source
	sandboxApp.metas[metaKey] = metaEntry{meta: meta}
	runKey := sandboxApp.runKeyOf(sc.ID, sc, meta, nil)
	sandboxApp.runs[runKey] = &runState{res: res}

	stage := ui.Column().Style(style.Width(style.Fill), style.Background(stageBG), style.Radius(14), style.BorderWidth(1), style.BorderColor(p.hairline), style.Padding(12), style.Align(style.Center), style.Justify(style.Center))
	size := stage.Size()
	stage.Children(func() {
		ui.DynamicOn(func() float32 { return size.Get().Width }, func(width float32) {
			if width > 26 {
				sandboxApp.card(sc, store.CardBox{Span: span, Height: cardH}, span, min(cardW, width-26))
			}
		})
	})
}

func (a *app) communityCachedScreenshotView(detail community.WidgetDetail) {
	p := pal()
	m := detail.Manifest

	wantDark := p.dark
	if a.comm.detailImgTheme == 1 {
		wantDark = false
	} else if a.comm.detailImgTheme == 2 {
		wantDark = true
	}

	stageBG := style.Hex("#ECEAE4")
	if wantDark {
		stageBG = style.Hex("#131314")
	}
	shotHeight := max(float32(280), min(float32(560), a.height-332))
	if a.width < 760 {
		shotHeight = 280
	}
	ui.Column().Style(style.Width(style.Fill), style.Background(stageBG), style.Radius(14), style.BorderWidth(1), style.BorderColor(p.hairline), style.Padding(16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		a.communityPreviewView(m, wantDark, func(e *commPreviewEntry) {
			imgSrc := e.image(wantDark)
			if imgSrc != nil && !e.loading {
				imgSrc = a.detailScreenshot(m, wantDark, imgSrc)
			}
			if imgSrc != nil {
				src := imgSrc
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(shotHeight))
			} else {
				ui.Column().Style(style.Height(220), style.Align(style.Center), style.Justify(style.Center), style.Gap(10)).Children(func() {
					communityIconBadge(m.ID, m.Icon, m.Kind, m.Category, 48)
					lbl := tr("正在本机生成高清预览图…")
					if e != nil && !e.loading {
						lbl = firstNonEmpty(e.err, tr("暂无截图，可切换到实时预览。"))
					}
					ui.Text(lbl).Style(style.FontSize(fsSmall), style.TextColor(p.muted))
				})
			}
		})
	})

	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
		if detail.SBA != nil {
			if m.Preview != "" || m.PreviewDark != "" {
				hint(tr("作者提供的预览图"))
			}
			return
		}
		ui.Text(tr("由本机缓存或市场预渲染提供（离线也可查看）")).Style(style.FontSize(fsTiny), style.TextColor(p.muted), style.Grow(1))
		btn(tr("重新自主渲染")).OnClick(func() {
			a.comm.detailScreenshot = nil
			digest := commSourceDigest(m)
			a.forgetCommPreview(m.ID + "@" + digest)
			a.clearCommCachePreviewImages(m.ID, digest)
			a.bump()
		})
	})
}

// communityPublishPage renders the dedicated /community/publish zero-login
// publish page with autonomous local screenshot capture & preview.
func (a *app) communityPublishPage(compact bool) {
	p := pal()

	a.pageTracked("community:publish", compact, func() {
		if compact {
			subheader(a, tr("直接发布组件"), tr("免登录、无需提 PR，直发开放 GitHub 仓库"), nil)
		}

		// Quick-pick from local .js / .bar components.
		var locals []store.Script
		for _, sc := range a.store.Scripts() {
			if !sc.IsTable() && strings.TrimSpace(sc.Source) != "" {
				locals = append(locals, sc)
			}
		}

		formCard := func() {
			card().Style(style.Width(style.Fill), style.Padding(18), style.Gap(12)).Children(func() {
				ui.Column().Style(style.Gap(2)).Children(func() {
					ui.Text(tr("组件信息与源码")).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold))
					hint(tr("无需登录即可直接发布；默认由客户端在用户本机自主渲染效果图，无需必须上传截图"))
				})

				if len(locals) > 0 {
					ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
						ui.Text(tr("从本地组件快速填充")).Style(style.FontSize(fsSmall), style.FontWeight(500), style.TextColor(p.muted))
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
							for _, sc := range locals {
								sc := sc
								selected := a.comm.pubSourceID == sc.ID
								fg, bg := p.text, p.chip
								if selected {
									fg, bg = p.accent, p.accentSoft
								}
								r := float32(radControl)
								if isMac() {
									r = 0
									if selected {
										fg, bg = macWhite, macAccent
									} else {
										fg, bg = macBlack, macFace
									}
								}
								lbl := a.scriptDisplayName(sc)
								if sc.IsBar() {
									lbl += " (.bar)"
								}
								bAttrs := []style.Attr{
									style.Padding(4, 9), style.Radius(r), style.Background(bg), style.Cursor(style.CursorPointer),
								}
								if isMac() {
									bAttrs = append(bAttrs, style.BorderWidth(1), style.BorderColor(macBlack))
								}
								ui.ButtonBase().Key("comm-pick-" + sc.ID).
									Style(bAttrs...).
									Label(lbl).
									Children(func() {
										ui.Text(lbl).Style(style.FontSize(fsTiny), style.TextColor(fg), style.NoWrap(true))
									}).OnClick(func() {
									a.fillPublishFromScript(sc)
									a.bump()
								})
							}
						})
					})
				}

				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.hairline))

				fieldRow := func(left, right func()) {
					if compact {
						left()
						right()
						return
					}
					ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
						ui.Column().Style(style.Grow(1)).Children(left)
						ui.Column().Style(style.Grow(1)).Children(right)
					})
				}

				fieldRow(
					func() {
						field(tr("组件名称"), "", func() {
							textInput(&a.comm.pubName, tr("例如：实时金价看板"), a.bump)
						})
					},
					func() {
						field(tr("署名（可选）"), "", func() {
							textInput(&a.comm.pubAuthor, tr("留空显示为「匿名开发者」"), a.bump)
						})
					},
				)

				fieldRow(
					func() {
						field(tr("组件类型"), "", func() {
							segmented(&a.comm.pubKindIdx, a.bump, tr("卡片 .js"), tr("状态栏 .bar"))
						})
					},
					func() {
						field(tr("分类"), "", func() {
							labels := make([]string, len(publishCategories))
							for i, cat := range publishCategories {
								labels[i] = tr(cat.label)
							}
							dropdown(&a.comm.pubCatIdx, a.bump, labels...)
						})
					},
				)

				fieldRow(
					func() {
						field(tr("一句话简介"), "", func() {
							textInput(&a.comm.pubDesc, tr("说明组件用途与数据来源"), a.bump)
						})
					},
					func() {
						field(tr("自定义 ID（可选）"), "", func() {
							textInput(&a.comm.pubID, tr("留空自动生成，如 gold-monitor"), a.bump).
								Capitalize(ui.CapitalizeNone).
								Autocorrect(false)
						})
					},
				)

				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					lines := 0
					if a.comm.pubSource != "" {
						lines = strings.Count(a.comm.pubSource, "\n") + 1
					}
					ui.Textf(tr("组件源码 · %d 行 · %.1f KB"), lines, float64(len(a.comm.pubSource))/1024).
						Style(style.FontSize(fsSmall), style.TextColor(p.muted))
					ui.Spacer()
					toggleLabel := tr("展开编辑源码")
					if a.comm.pubSourceExpand {
						toggleLabel = tr("收起源码")
					}
					btn(toggleLabel).OnClick(func() {
						a.comm.pubSourceExpand = !a.comm.pubSourceExpand
						a.bump()
					})
				})
				if a.comm.pubSourceExpand || strings.TrimSpace(a.comm.pubSource) == "" {
					textArea(&a.comm.pubSource, tr("粘贴 .js 模块代码或 .bar XML 源码"), 10, a.bump).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false).
						Style(style.Font("monospace"), style.FontSize(fsSmall))
				}

				field(tr("更新日志（可选，Markdown）"), "", func() {
					textArea(&a.comm.pubChangelog, tr("例如：## v1.0.0\n- 首次发布"), 3, a.bump).
						Style(style.FontSize(fsSmall))
				})
				field(tr("演示 mock 数据（可选，JSON）"), "", func() {
					textArea(&a.comm.pubMock, tr("供无网环境预览联网/命令组件"), 3, a.bump).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false).
						Style(style.Font("monospace"), style.FontSize(fsTiny))
				})

				if compact {
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						pubLabel := tr("直接发布")
						if a.comm.pubBusy {
							pubLabel = tr("发布中…")
						}
						primaryBtn(pubLabel).OnClick(func() {
							if !a.comm.pubBusy {
								a.submitPublish()
								a.bump()
							}
						})
						btn(tr("返回")).OnClick(func() {
							a.router.Back()
						})
					})
				}
			})
		}

		previewCard := func() {
			card().Style(style.Width(style.Fill), style.Padding(18), style.Gap(12)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Text(tr("效果截图（可选）")).Style(style.FontSize(fsHeading), style.FontWeight(style.Bold), style.Grow(1))
					choose(&a.comm.pubPreviewTheme, a.bump, tr("浅色"), tr("深色"))
				})
				hint(tr("即使不上传图片，其他用户的客户端也会本机缓存并自主渲染出完整预览；你也可以点下方按钮自主截取高清对比图随源码一并上传。"))

				wantDark := a.comm.pubPreviewTheme == 1
				var imgSrc ui.ImageSource
				if wantDark && a.comm.pubPreviewDarkImg != nil {
					imgSrc = a.comm.pubPreviewDarkImg
				} else if a.comm.pubPreviewLightImg != nil {
					imgSrc = a.comm.pubPreviewLightImg
				}

				stageBG := style.Hex("#EAEFF6")
				if wantDark {
					stageBG = style.Hex("#0B0E14")
				}
				ui.Box().Style(style.Width(style.Fill), style.Height(220), style.Radius(radControl+2), style.Background(stageBG), style.BorderWidth(1), style.BorderColor(p.hairline), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip)).Children(func() {
					if imgSrc != nil {
						src := imgSrc
						ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill))
					} else {
						ui.Column().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(6)).Children(func() {
							ui.Icon(icon("maximize-2")).Style(style.FontSize(22), style.TextColor(p.muted))
							ui.Text(tr("点击「自主截取预览图」生成明暗双主题效果图")).Style(style.FontSize(fsTiny), style.TextColor(p.muted))
						})
					}
				})

				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
					if compact {
						capLabel := tr("自主截取预览图")
						if a.comm.pubCapBusy {
							capLabel = tr("正在截图…")
						}
						btn(capLabel).OnClick(func() {
							if !a.comm.pubCapBusy {
								a.capturePublishPreviews()
								a.bump()
							}
						})
					}
					if !isMobile() {
						btn(tr("选择本地 PNG")).OnClick(func() {
							a.pickPublishPreviewFile()
						})
					}
					if a.comm.pubPreviewLightImg != nil {
						btn(tr("清除截图")).OnClick(func() {
							a.comm.pubPreviewLightPNG = nil
							a.comm.pubPreviewDarkPNG = nil
							a.comm.pubPreviewLightImg = nil
							a.comm.pubPreviewDarkImg = nil
							a.comm.pubAttachPreview = false
							a.bump()
						})
					}
				})

				if a.comm.pubPreviewLightImg != nil || a.comm.pubPreviewDarkImg != nil {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(tr("发布时附带上传预览图")).Style(style.FontSize(fsSmall), style.Grow(1))
						sw(&a.comm.pubAttachPreview, a.bump)
					})
				}
			})
		}

		if compact || a.contentW() < 860 {
			formCard()
			previewCard()
			return
		}
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(cardGap)).Children(func() {
			ui.Column().Style(style.Grow(3), style.MinWidth(0)).Children(formCard)
			ui.Column().Style(style.Width(330), style.NoShrink(true)).Children(previewCard)
		})
	})
}

func markdownDocView(src string) ui.Element {
	c := ui.Current()
	opts := markdown.Options{}
	opts.EnableFrontmatter()
	opts.OnLink = func(dest string) {
		if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") {
			c.OpenURL(dest)
		}
	}
	return markdown.View(src, &opts).Key("md-doc")
}

func escapeMDCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", "\\|")
}

func buildCommunityDetailMarkdown(detail community.WidgetDetail) string {
	m := detail.Manifest
	kind := ".js"
	if m.Kind == "bar" {
		kind = ".bar"
	} else if m.Kind == "table" {
		kind = "table"
	}
	author := m.Author
	if author == "" {
		author = tr("匿名开发者")
	}
	ver := m.Version
	if ver == "" {
		ver = "1.0.0"
	}

	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", m.ID)
	fmt.Fprintf(&b, "name: %q\n", m.Name)
	fmt.Fprintf(&b, "kind: %s\n", kind)
	fmt.Fprintf(&b, "version: %q\n", ver)
	fmt.Fprintf(&b, "author: %q\n", author)
	fmt.Fprintf(&b, "category: %s\n", m.Category)
	if m.SHA256 != "" {
		fmt.Fprintf(&b, "sha256: %s\n", m.SHA256)
	}
	b.WriteString("---\n\n")

	if desc := strings.TrimSpace(m.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n\n")
	}

	fmt.Fprintf(&b, "### %s\n\n", tr("组件规格与权限"))
	fmt.Fprintf(&b, "| %s | %s |\n", tr("项目"), tr("详情"))
	b.WriteString("| --- | --- |\n")
	fmt.Fprintf(&b, "| %s | `%s` |\n", tr("类型"), escapeMDCell(kind))
	fmt.Fprintf(&b, "| %s | %s |\n", tr("分类"), escapeMDCell(categoryLabel(m.Category)))
	if label := communityPlatformLabel(m.Platforms); label != "" {
		fmt.Fprintf(&b, "| %s | %s |\n", tr("适用平台"), escapeMDCell(label))
	}
	fmt.Fprintf(&b, "| %s | `v%s` |\n", tr("版本"), escapeMDCell(ver))
	fmt.Fprintf(&b, "| %s | %s |\n", tr("作者"), escapeMDCell(author))

	if len(m.Permissions) == 0 {
		fmt.Fprintf(&b, "| %s | %s |\n", tr("权限"), tr("无特殊权限：仅本地纯前端计算展示"))
	} else {
		var labels []string
		for _, perm := range m.Permissions {
			lbl, _ := permissionLabel(perm)
			labels = append(labels, "`"+escapeMDCell(lbl)+"`")
		}
		fmt.Fprintf(&b, "| %s | %s |\n", tr("权限"), strings.Join(labels, " · "))
	}

	if detail.SBA != nil {
		d := detail.SBA
		fmt.Fprintf(&b, "| SBA | v%d · %s |\n", d.Manifest.FormatVersion, escapeMDCell(d.Definition.Provider.Adapter))
		if w := d.Listing().Windows; len(w) > 0 {
			fmt.Fprintf(&b, "| %s | %s |\n", tr("展示窗口"), escapeMDCell(strings.Join(w, ", ")))
		}
		if s := d.Manifest.Source; s != nil {
			fmt.Fprintf(&b, "| Git | %s · %s |\n", escapeMDCell(s.Tag), escapeMDCell(s.Revision))
		}
	}
	if detail.GitHubURL != "" {
		fmt.Fprintf(&b, "| GitHub | [%s](%s) |\n", escapeMDCell(detail.GitHubURL), detail.GitHubURL)
	}
	if cl := strings.TrimSpace(detail.Changelog); cl != "" {
		fmt.Fprintf(&b, "\n### %s\n\n%s\n", tr("更新日志"), cl)
	}
	return b.String()
}

func (a *app) communityMarkdownDocView(detail community.WidgetDetail) {
	ui.Column().Style(style.Width(style.Fill), style.Padding(4, 2)).Children(func() {
		markdownDocView(buildCommunityDetailMarkdown(detail)).Style(style.Width(style.Fill))
	})
}

func (a *app) importWidgetZipBytes(raw []byte) error {
	bundle, err := community.OpenComponentPackage(raw)
	if err != nil {
		return err
	}
	if strings.TrimSpace(bundle.Detail.Source) == "" {
		return fmt.Errorf("%s", tr("组件包内缺少源码文件"))
	}
	m := bundle.Detail.Manifest
	if m.ID == "" {
		m.ID = "local-pkg-" + fmt.Sprintf("%d", a.now().Unix()%100000)
		bundle.Detail.Manifest.ID = m.ID
	}
	if err := a.installComponentBundle(bundle, raw); err != nil {
		return err
	}
	a.syncMenuBar()
	a.syncDesktopWidgets()
	a.cacheComponentBundle(bundle)
	if a.comm.detailID == m.ID {
		a.closeCommunitySandbox()
		a.comm.detailRequest++
		a.comm.detailID = ""
		a.comm.detail = nil
		a.comm.detailLoading = false
	}
	return nil
}

func (a *app) installComponentBundle(bundle community.WidgetBundle, raw []byte) error {
	m := bundle.Detail.Manifest
	var err error
	archiveRef := ""
	if bundle.Detail.SBA != nil {
		archiveRef, err = a.stageSBA(raw)
		if err != nil {
			return err
		}
		defer a.dropUnreferencedSBA(archiveRef)
	}
	if m.Kind == "table" {
		if err := a.installSBATable(bundle.Detail, archiveRef); err != nil {
			return err
		}
	} else {
		if _, _, err := a.saveCommunityWidgetArchive(bundle.Detail, archiveRef); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) cacheComponentBundle(bundle community.WidgetBundle) {
	m := bundle.Detail.Manifest
	digest := commSourceDigest(m)
	a.writeCommCacheDetail(bundle.Detail, digest)
	a.forgetCommPreview(m.ID + "@" + digest)
	a.clearCommCachePreviewImages(m.ID, digest)
	a.writeCommCachePreviewPNGs(m.ID, digest, bundle.PreviewLight, bundle.PreviewDark)
	found := false
	for i := range a.comm.items {
		if a.comm.items[i].ID == m.ID {
			a.comm.items[i] = m
			found = true
			break
		}
	}
	if !found {
		a.comm.items = append([]community.Widget{m}, a.comm.items...)
	}
}

func (a *app) pickImportWidgetZip() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: tr("导入组件包 (.sba / .zip)"),
			Filters: []mygo.FileFilter{
				{Name: "Widget Bundle", Extensions: []string{"sba", "zip", "sbwidget"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		raw, err := os.ReadFile(paths[0])
		if err != nil {
			a.post(func() { a.pushToast(tr("读取组件包失败：")+err.Error(), "", "error", "", nil) })
			return
		}
		a.post(func() {
			if err := a.importWidgetZipBytes(raw); err != nil {
				a.pushToast(tr("导入组件包失败：")+err.Error(), "", "error", "", nil)
				return
			}
			a.pushToast(tr("已从组件包导入并安装"), "", "success", "", nil)
		})
	}()
}

// The market cache may evict a single image independently of the manifest.
// Restore authored bytes only for the installed release, without running it.
func (a *app) restoreSBAPreviews(detail community.WidgetDetail) {
	if detail.SBA == nil {
		return
	}
	m := detail.Manifest
	digest := commSourceDigest(m)
	missing := func(name string, dark bool) bool {
		if name == "" {
			return false
		}
		for _, ext := range []string{".jpg", ".webp", ".png"} {
			if st, err := os.Stat(a.commPreviewPath(m.ID, digest, dark, ext)); err == nil && st.Size() >= 32 {
				return false
			}
		}
		return true
	}
	if !missing(m.Preview, false) && !missing(m.PreviewDark, true) {
		return
	}
	sc, ok := a.installedCommunityScript(m.ID)
	if !ok || sc.SBAPackage == "" || sc.CommunityVersion != m.Version {
		return
	}
	raw, err := a.sbaArchive(sc.SBAPackage)
	if err != nil {
		return
	}
	b, err := community.ReadPackagePresentation(raw, true)
	if err != nil || b.Detail.SBA == nil || b.Detail.Manifest.ID != m.ID || commSourceDigest(b.Detail.Manifest) != digest {
		return
	}
	a.forgetCommPreview(m.ID + "@" + digest)
	a.writeCommCachePreviewPNGs(m.ID, digest, b.PreviewLight, b.PreviewDark)
}

func (a *app) communityExportBundle(detail community.WidgetDetail) community.WidgetBundle {
	a.restoreSBAPreviews(detail)
	m := detail.Manifest
	digest := commSourceDigest(m)
	lb, db := a.readCommPreviewMode(m.ID, digest, false), a.readCommPreviewMode(m.ID, digest, true)
	if detail.SBA != nil {
		if detail.SBA.Manifest.Preview == "" {
			lb = nil
		}
		if detail.SBA.Manifest.PreviewDark == "" {
			db = nil
		}
	} else if len(lb)+len(db) == 0 {
		lb, db, _ = a.hydrateWidgetFromSnapshot(m.ID, digest)
	}
	return community.WidgetBundle{Detail: detail, PreviewLight: lb, PreviewDark: db}
}

func (a *app) exportCommunityWidgetZip(detail community.WidgetDetail) {
	m := detail.Manifest
	bundle := a.communityExportBundle(detail)
	go func() {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出组件包 (.sba / .zip)"),
			DefaultPath: m.ID + ".sba",
			Filters:     []mygo.FileFilter{{Name: "ScriptBoard (.sba)", Extensions: []string{"sba"}}, {Name: "Legacy ZIP (.zip)", Extensions: []string{"zip"}}},
		})
		if err != nil || strings.TrimSpace(outPath) == "" {
			return
		}
		if filepath.Ext(outPath) == "" {
			outPath += ".sba"
		}
		zipBytes, err := encodeComponentFile(outPath, bundle)
		if err != nil {
			a.post(func() { a.pushToast(tr("打包失败：")+err.Error(), "", "error", "", nil) })
			return
		}
		if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
			a.post(func() { a.pushToast(tr("保存组件包失败：")+err.Error(), "", "error", "", nil) })
			return
		}
		a.post(func() { a.pushToast(tr("已导出组件包"), filepath.Base(outPath), "success", "", nil) })
	}()
}
