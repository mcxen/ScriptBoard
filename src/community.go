package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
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
	loaded  bool
	loading bool
	repo    string
	items   []community.Widget
	err     string
	busy    bool

	// Client-side filters.
	search   string
	kindIdx  int // 0=all, 1=js, 2=bar
	category string

	// Local cache + autonomously rendered PNG previews keyed by "id@sha12".
	previews map[string]*commPreviewEntry

	// Dedicated detail page (/community/{id}).
	detailRouteID     string
	detailID          string
	detailLoading     bool
	detail            *community.WidgetDetail
	detailErr         string
	detailTab         int  // 0=实时效果预览, 1=本地缓存截图, 2=源码
	detailPreviewSize int  // 0=中卡, 1=大卡, 2=菜单面板 (for .js)
	detailImgTheme    int  // 0=跟随当前明暗, 1=浅色, 2=深色
	detailLiveNet     bool // user opt-in for live network during detail preview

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
	pubSourceID         string
	pubID               string
	pubKindIdx          int // 0=js, 1=bar
	pubCatIdx           int // index into publishCategories
	pubName             string
	pubVersion          string
	pubAuthor           string
	pubIcon             string
	pubDesc             string
	pubChangelog        string
	pubMock             string
	pubSource           string
	pubSourceExpand     bool
	pubAttachPreview    bool
	pubCapBusy          bool
	pubPreviewTheme     int // 0=浅色, 1=深色
	pubPreviewLightPNG  []byte
	pubPreviewDarkPNG   []byte
	pubPreviewLightImg  ui.ImageSource
	pubPreviewDarkImg   ui.ImageSource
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

func (a *app) flushToasts(c *ui.Context) {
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
// marketplace index once per refresh cycle.
func (a *app) loadCommunity() {
	if len(a.comm.items) == 0 {
		if idx, ok := a.readCommCacheIndex(); ok {
			a.comm.repo = idx.Repo
			a.comm.items = idx.Widgets
		}
	}
	if len(a.comm.items) == 0 && !a.communityOfflineBlocked() {
		a.hydrateCommunitySnapshot(false)
	}
	cl := a.communityClient()
	if !cl.Configured() || a.comm.loading || a.comm.loaded {
		return
	}
	if a.communityOfflineBlocked() {
		a.comm.loaded = true
		a.comm.loading = false
		return
	}
	a.comm.loading = true
	a.comm.loaded = true
	a.comm.err = ""
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		idx, err := cl.List(ctx)
		if err == nil {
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
			a.comm.repo = idx.Repo
			a.comm.items = idx.Widgets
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
	if id == "" || (a.comm.detailID == id && a.comm.detail != nil && !a.comm.detailLoading) {
		return
	}
	if a.comm.detailID != id {
		a.closeCommunitySandbox()
	}
	a.comm.detailID = id
	a.comm.detail = nil
	a.comm.detailErr = ""
	a.comm.detailLiveNet = false
	a.comm.detailTab = 0

	applyDetail := func(detail community.WidgetDetail) {
		a.comm.detailLoading = false
		a.comm.detail = &detail
		if len(detail.Mock) == 0 && widgetNeedsExternalAccess(detail.Manifest, detail.Source) && detail.Manifest.PreviewURL != "" && !a.comm.detailLiveNet {
			a.comm.detailTab = 1
		}
		a.ensureDetailSandbox(detail)
	}

	// Check local disk cache (and embedded offline snapshot) first for instant load & preview.
	if w, ok := a.findCommunityWidget(id); ok {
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
		if err == nil {
			digest := commSourceDigest(detail.Manifest)
			a.writeCommCacheDetail(detail, digest)
		}
		a.post(func() {
			if a.comm.detailID != id {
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

// installCommunityWidget installs or updates a widget quietly without squeezing
// top layout or hijacking the current page; emits a unified bottom Toast.
func (a *app) installCommunityWidget(w community.Widget) {
	if a.comm.busy {
		return
	}
	cl := a.communityClient()
	a.comm.busy = true

	finishInstall := func(detail community.WidgetDetail) {
		a.comm.busy = false
		sc, updated, err := a.saveCommunityWidget(detail)
		if err != nil {
			a.pushToast(tr("安装失败：")+err.Error(), "", "error", "", nil)
			return
		}
		a.writeCommCacheDetail(detail, commSourceDigest(detail.Manifest))
		title := fmt.Sprintf(tr("已安装「%s」"), detail.Manifest.Name)
		if updated {
			title = fmt.Sprintf(tr("已更新「%s」"), detail.Manifest.Name)
		}
		targetRoute := "/edit/" + sc.ID
		if sc.IsBar() {
			targetRoute = "/bar/" + sc.ID
		}
		a.pushToast(title, "", "success", tr("查看"), func() {
			a.router.Push(targetRoute)
		})
	}

	// If detail source is already cached/loaded, install instantaneously!
	if a.comm.detail != nil && a.comm.detail.Manifest.ID == w.ID && strings.TrimSpace(a.comm.detail.Source) != "" {
		finishInstall(*a.comm.detail)
		return
	}
	if cached, ok := a.readCommCacheDetail(w.ID, commSourceDigest(w)); ok {
		finishInstall(cached)
		return
	}

	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		detail, err := cl.Get(ctx, w.ID)
		a.post(func() {
			if err != nil {
				a.comm.busy = false
				a.pushToast(tr("安装失败：")+err.Error(), "", "error", "", nil)
				return
			}
			finishInstall(detail)
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) saveCommunityWidget(detail community.WidgetDetail) (saved store.Script, updated bool, err error) {
	id := detail.Manifest.ID
	src := detail.Source
	existing, hasExisting := a.installedCommunityScript(id)

	if detail.Manifest.Kind == "bar" || bar.IsBarSource(src) {
		sp, err := bar.Parse(src)
		if err != nil {
			return store.Script{}, false, err
		}
		if hasExisting && existing.IsBar() {
			existing.Name = sp.Title
			if existing.Name == "" {
				existing.Name = detail.Manifest.Name
			}
			existing.Source = src
			if err := a.store.SaveScript(existing); err != nil {
				return store.Script{}, false, err
			}
			if old, ok := a.barInsts[existing.ID]; ok {
				old.Close()
				delete(a.barInsts, existing.ID)
			}
			if a.barSpecs == nil {
				a.barSpecs = map[string]bar.Spec{}
			}
			if a.barSourceSig == nil {
				a.barSourceSig = map[string]string{}
			}
			a.barSpecs[existing.ID] = sp
			a.barSourceSig[existing.ID] = src
			return existing, true, nil
		}
		sc, err := a.importBarSource(src)
		if err != nil {
			return store.Script{}, false, err
		}
		sc.Origin = store.OriginCommunity
		sc.CommunityID = id
		if detail.Manifest.Name != "" && sc.Name == "" {
			sc.Name = detail.Manifest.Name
		}
		if err := a.store.SaveScript(sc); err != nil {
			return store.Script{}, false, err
		}
		return sc, false, nil
	}

	parsed, err := parseScript(src)
	if err != nil {
		return store.Script{}, false, err
	}
	if detail.Manifest.Name != "" {
		parsed.Name = detail.Manifest.Name
	}
	if hasExisting && !existing.IsBar() && !existing.IsTable() {
		existing.Name = parsed.Name
		existing.Source = parsed.Source
		if err := a.store.SaveScript(existing); err != nil {
			return store.Script{}, false, err
		}
		a.invalidate(existing.ID)
		a.refreshScript(existing)
		return existing, true, nil
	}
	parsed.ID = fmt.Sprintf("comm-%s-%d", id, a.now().UnixNano()%100000)
	parsed.Origin = store.OriginCommunity
	parsed.CommunityID = id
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
		if img == nil {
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
	if a.comm.busy {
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

	a.comm.busy = true
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		res, err := cl.Publish(ctx, req)
		a.post(func() {
			a.comm.busy = false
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
	q := strings.ToLower(strings.TrimSpace(a.comm.search))
	wantKind := ""
	if a.comm.kindIdx == 1 {
		wantKind = "js"
	} else if a.comm.kindIdx == 2 {
		wantKind = "bar"
	}
	wantCat := a.comm.category

	out := make([]community.Widget, 0, len(a.comm.items))
	for _, w := range a.comm.items {
		if wantKind != "" && w.Kind != wantKind {
			continue
		}
		if wantCat != "" && w.Category != wantCat {
			continue
		}
		if q != "" {
			hay := strings.ToLower(w.ID + " " + w.Name + " " + w.Description + " " + w.Author + " " + w.Category)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, w)
	}
	return out
}

func categoryLabel(key string) string {
	for _, c := range communityCategories {
		if c.key == key && c.key != "" {
			return tr(c.label)
		}
	}
	return tr("其他")
}

func permissionLabel(perm string) (label string, danger bool) {
	switch strings.ToLower(perm) {
	case "network":
		return tr("联网"), false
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
func (a *app) community(c *ui.Context, compact bool) {
	p := pal(c)
	cl := a.communityClient()
	a.loadCommunity()

	scrollEl := page(c, compact, func() {
		if compact {
			header(c, tr("社区市场"), tr("开放 GitHub 仓库托管，免登录浏览、安装与发布"), func() {
				if primaryBtn(c, tr("发布组件")).Clicked() {
					a.openPublishPage()
				}
				if btn(c, tr("刷新")).Clicked() {
					a.refreshCommunity()
				}
			})
		}

		// Search & filter bar (no banner above it, so installing never shifts top layout).
		a.communityFilterBar(c, compact)

		if a.comm.err != "" {
			ui.Text(c, a.comm.err).FontSize(fsSmall).TextColor(p.up)
		}
		filtered := a.filteredCommunityItems()
		switch {
		case a.communityOfflineBlocked() && len(a.comm.items) == 0:
			card(c).Children(func() {
				empty(c, "globe", tr("离线模式"), tr("离线模式下不连接社区市场；关闭离线模式后即可免登录浏览、安装和发布组件。"))
				ui.Row(c).FillWidth().Center().Padding(0, 0, 14, 0).Children(func() {
					if btn(c.Key("comm-offline-snap"), tr("浏览离线快照")).Clicked() {
						if !a.hydrateCommunitySnapshot(true) {
							a.pushToast(tr("当前没有可用的离线快照"), "", "error", "", nil)
						}
					}
				})
			})
		case !cl.Configured():
			card(c).Children(func() {
				empty(c, "globe", tr("还没有连接社区"), tr("到「设置」里填写开放社区地址或 GitHub 仓库地址。"))
			})
		case a.comm.loading && len(a.comm.items) == 0:
			card(c).Children(func() {
				empty(c, "refresh-cw", tr("正在加载社区市场…"), tr("正在从开放 GitHub 仓库同步组件目录。"))
			})
		case len(a.comm.items) == 0 && a.comm.err == "":
			card(c).Children(func() {
				empty(c, "users", tr("社区里还没有组件"), tr("点击右上角「发布组件」，无需登录即可直接上传第一个组件。"))
			})
		case len(filtered) == 0:
			card(c).Children(func() {
				empty(c, "globe", tr("没有匹配的组件"), tr("换个关键词或切换分类与类型筛选试试。"))
			})
		default:
			cols := 2
			if compact {
				cols = 1
			} else if a.contentW() > 960 {
				cols = 3
			}
			w := (a.contentW() - cardGap*float32(cols-1)) / float32(cols)
			ui.Row(c).Wrap().Gap(cardGap).Children(func() {
				for _, item := range filtered {
					a.communityCard(c, item, w)
				}
			})
		}
	})

	if a.commRefresh.Refreshing && !a.comm.loading {
		a.commRefresh.Refreshing = false
	}
	if scrollEl.PullToRefresh(&a.commRefresh) {
		a.refreshCommunity()
		if !a.comm.loading {
			a.commRefresh.Refreshing = false
		}
	}
}

func (a *app) communityFilterBar(c *ui.Context, compact bool) {
	p := pal(c)
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		if compact {
			textInput(c, &a.comm.search, tr("搜索组件名称、简介或作者…")).FillWidth()
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				segmented(c, &a.comm.kindIdx, tr("全部"), tr("卡片 .js"), tr("状态栏 .bar"))
				if !isMobile() && btn(c.Key("comm-import-zip"), tr("导入组件包")).Clicked() {
					a.pickImportWidgetZip()
				}
			})
		} else {
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
				textInput(c, &a.comm.search, tr("搜索组件名称、简介或作者…")).Width(260)
				segmented(c, &a.comm.kindIdx, tr("全部"), tr("卡片 .js"), tr("状态栏 .bar"))
				ui.Spacer(c)
				repoLabel := a.comm.repo
				if repoLabel == "" {
					repoLabel = community.DefaultRepo
				}
				if a.comm.loading {
					ui.Text(c, tr("同步中…")).FontSize(fsSmall).TextColor(p.muted)
				} else {
					ui.Text(c, repoLabel).FontSize(fsTiny).TextColor(p.muted)
				}
			})
		}
		renderCats := func() {
			for _, cat := range communityCategories {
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
				b := ui.ButtonBase(c.Key("comm-cat-"+cat.key)).
					Shrink(0).
					Padding(4, 10).
					Radius(r).
					Background(bg).
					Cursor(ui.CursorPointer).
					Label(tr(cat.label))
				if isMac() {
					b = b.BorderWidth(1).BorderColor(macBlack)
				}
				if b.Children(func() {
					ui.Text(c, tr(cat.label)).FontSize(fsSmall).TextColor(fg).NoWrap()
				}).Clicked() {
					if a.comm.category != cat.key {
						a.hapticSelection()
					}
					a.comm.category = cat.key
				}
			}
		}
		if compact {
			ui.ScrollHorizontal(c).Scrollbars(false).FillWidth().Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(renderCats)
			})
		} else {
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(6).Children(renderCats)
		}
	})
}

func (a *app) communityCard(c *ui.Context, w community.Widget, width float32) {
	p := pal(c)
	_, installed := a.installedCommunityScript(w.ID)
	kindTag := ".js"
	if w.Kind == "bar" {
		kindTag = ".bar"
	}
	prev := a.ensureCommunityPreview(w)

	card(c.Key("comm-card-"+w.ID)).Width(width).Padding(14).Gap(10).Children(func() {
		// Clickable preview stage + header + description navigates straight to /community/{id}.
		stageBG := ui.Hex("#EAEFF6")
		if p.dark {
			stageBG = ui.Hex("#0B0E14")
		}
		if isMac() {
			stageBG = macFace
		}
		stageRad := float32(radControl + 2)
		if isMac() {
			stageRad = 0
		}

		bodyBtn := ui.ButtonBase(c.Key("comm-open-"+w.ID)).
			FillWidth().
			AlignItems(ui.Start).
			Gap(10).
			Cursor(ui.CursorPointer).
			Label(w.Name)

		if bodyBtn.Children(func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				// Autonomous locally-rendered & disk-cached thumbnail stage.
				stage := ui.Box(c).FillWidth().Height(148).Radius(stageRad).Background(stageBG).Center().Clip()
				if isMac() {
					stage = stage.BorderWidth(1).BorderColor(macBlack)
				} else {
					stage = stage.BorderWidth(1).BorderColor(p.hairline)
				}
				stage.Children(func() {
					var imgSrc ui.ImageSource
					if prev != nil {
						if p.dark && prev.dark != nil {
							imgSrc = prev.dark
						} else if prev.light != nil {
							imgSrc = prev.light
						}
					}
					if imgSrc != nil {
						ui.Image(c, imgSrc).Fit(ui.Contain).Absolute().Fill()
					} else {
						ui.Column(c).Center().Gap(6).Children(func() {
							ui.Icon(c, icon(safeCommunityIcon(w.Icon, w.Kind))).FontSize(22).TextColor(p.muted)
							lbl := tr("本地渲染预览中…")
							if prev != nil && !prev.loading {
								lbl = tr("点击进入详情实时预览")
							}
							ui.Text(c, lbl).FontSize(fsTiny).TextColor(p.faint)
						})
					}
				})

				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					iconName := safeCommunityIcon(w.Icon, w.Kind)
					if isMac() {
						ui.Box(c).Size(28, 28).Background(macFace).BorderWidth(1).BorderColor(macBlack).Center().Children(func() {
							ui.Icon(c, icon(iconName)).FontSize(14).TextColor(macBlack)
						})
					} else {
						ui.Box(c).Size(30, 30).Radius(8).Background(p.chip).Center().Children(func() {
							ui.Icon(c, icon(iconName)).FontSize(15).TextColor(p.accent)
						})
					}
					ui.Column(c).Gap(1).Grow(1).Children(func() {
						ui.Text(c, w.Name).Bold().SingleLine().Ellipsis("…")
						sub := w.Author
						if sub == "" {
							sub = tr("匿名开发者")
						}
						if w.Version != "" {
							sub = "v" + w.Version + " · " + sub
						}
						ui.Text(c, sub).FontSize(fsTiny).TextColor(p.muted).SingleLine().Ellipsis("…")
					})
					chip(c, kindTag, p.accent, p.accentSoft)
				})

				if w.Description != "" {
					ui.Text(c, w.Description).FontSize(fsCaption).TextColor(p.muted)
				}
			})
		}).Clicked() {
			a.openCommunityDetailPage(w.ID)
		}

		// Category + permissions + action footer (separate from body click target).
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Row(c).Grow(1).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				chip(c, categoryLabel(w.Category), p.muted, p.chip)
				for _, perm := range w.Permissions {
					lbl, danger := permissionLabel(perm)
					if danger {
						chip(c, lbl, p.warn, p.warn.Alpha(0.16))
					} else {
						chip(c, lbl, p.muted, p.chip)
					}
				}
				if installed {
					chip(c, tr("已安装"), p.down, p.down.Alpha(0.14))
				}
			})
			if installed {
				if btn(c.Key("comm-upd-"+w.ID), tr("更新")).Clicked() && !a.comm.busy {
					a.installCommunityWidget(w)
				}
			} else {
				if primaryBtn(c.Key("comm-ins-"+w.ID), tr("安装")).Clicked() && !a.comm.busy {
					a.installCommunityWidget(w)
				}
			}
			if btn(c.Key("comm-det-"+w.ID), tr("详情")).Clicked() {
				a.openCommunityDetailPage(w.ID)
			}
		})
	})
}

// communityDetailPage renders the dedicated /community/{id} detail page with:
//   - Live interactive sandbox preview (before installing!)
//   - Local disk-cached Light/Dark screenshots
//   - Inspectable source & permission audit
func (a *app) communityDetailPage(c *ui.Context, id string, compact bool) {
	p := pal(c)
	a.loadCommunityDetail(id)

	page(c, compact, func() {
		if compact {
			title := id
			if a.comm.detail != nil && a.comm.detail.Manifest.Name != "" {
				title = a.comm.detail.Manifest.Name
			}
			subheader(c, a, title, tr("社区组件详情与本地预览"), nil)
		}

		if a.comm.detailLoading {
			card(c).FillWidth().Children(func() {
				empty(c, "refresh-cw", tr("正在加载组件详情…"), tr("正在拉取并缓存源码，准备本地沙箱渲染效果。"))
			})
			return
		}
		if a.comm.detailErr != "" {
			card(c).FillWidth().Children(func() {
				empty(c, "info", tr("无法加载组件详情"), a.comm.detailErr)
			})
			return
		}
		if a.comm.detail == nil {
			return
		}

		detail := *a.comm.detail
		m := detail.Manifest
		a.ensureDetailSandbox(detail)

		detailCardPad := float32(18)
		if compact {
			detailCardPad = 14
		}
		showcase := func() {
			card(c).FillWidth().Padding(detailCardPad).Gap(12).Children(func() {
				ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					if compact {
						ui.ScrollHorizontal(c).Scrollbars(false).FillWidth().Children(func() {
							segmented(c, &a.comm.detailTab, tr("实时预览"), tr("本地渲染截图"), tr("源码"), tr("说明文档"))
						})
					} else {
						segmented(c, &a.comm.detailTab, tr("实时预览"), tr("本地渲染截图"), tr("源码"), tr("说明文档"))
						ui.Spacer(c)
					}
					if a.comm.detailTab == 0 {
						if m.Kind == "bar" || bar.IsBarSource(detail.Source) {
							a.barThemeSwitcher(c, p)
						} else {
							if a.comm.sandboxJSScript != nil && a.comm.sandboxJSScript.Meta.Menubar {
								choose(c, &a.comm.detailPreviewSize, tr("中卡"), tr("大卡"), tr("菜单面板"))
							} else {
								choose(c, &a.comm.detailPreviewSize, tr("中卡"), tr("大卡"))
							}
						}
					} else if a.comm.detailTab == 1 {
						choose(c, &a.comm.detailImgTheme, tr("跟随明暗"), tr("浅色"), tr("深色"))
					}
				})

				switch a.comm.detailTab {
				case 0:
					a.communityLiveSandboxView(c, detail, compact)
				case 1:
					a.communityCachedScreenshotView(c, detail)
				case 3:
					a.communityMarkdownDocView(c, detail)
				default:
					srcCopy := detail.Source
					textArea(c, &srcCopy, "", 16).
						Font("monospace").
						FontSize(fsTiny).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false)
					ui.Row(c).Gap(8).Children(func() {
						if btn(c, tr("复制源码")).Clicked() {
							copyText(detail.Source)
							c.Toast(tr("已复制源码"))
						}
						if detail.GitHubURL != "" && btn(c, tr("复制 GitHub 地址")).Clicked() {
							copyText(detail.GitHubURL)
							c.Toast(tr("已复制 GitHub 源码地址"))
						}
					})
				}
			})
		}

		infoSidebar := func() {
			card(c).FillWidth().Padding(detailCardPad).Gap(12).Children(func() {
				sub := m.Author
				if sub == "" {
					sub = tr("匿名开发者")
				}
				if m.Version != "" {
					sub = "v" + m.Version + " · " + sub
				}
				if compact {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
						iconName := safeCommunityIcon(m.Icon, m.Kind)
						if isMac() {
							ui.Box(c).Size(34, 34).Background(macFace).BorderWidth(1).BorderColor(macBlack).Center().Children(func() {
								ui.Icon(c, icon(iconName)).FontSize(17).TextColor(macBlack)
							})
						} else {
							ui.Box(c).Size(36, 36).Radius(9).Background(p.chip).Center().Children(func() {
								ui.Icon(c, icon(iconName)).FontSize(18).TextColor(p.accent)
							})
						}
						ui.Column(c).Gap(2).Grow(1).Children(func() {
							ui.Text(c, m.Name).FontSize(fsHeading).Bold()
							ui.Text(c, sub).FontSize(fsSmall).TextColor(p.muted)
						})
					})
				} else {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Icon(c, icon(safeCommunityIcon(m.Icon, m.Kind))).FontSize(15).TextColor(p.accent).Shrink(0)
						ui.Text(c, sub).FontSize(fsSmall).FontWeight(550).TextColor(p.text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					})
				}

				if m.Description != "" {
					ui.Text(c, m.Description).FontSize(fsCaption).TextColor(p.muted)
				}

				ui.Row(c).Wrap().Gap(6).Children(func() {
					if compact {
						kindTag := ".js"
						if m.Kind == "bar" {
							kindTag = ".bar"
						}
						chip(c, kindTag, p.accent, p.accentSoft)
					}
					chip(c, categoryLabel(m.Category), p.muted, p.chip)
					chip(c, tr("本机已缓存"), p.down, p.down.Alpha(0.14))
				})

				ui.Box(c).FillWidth().Height(1).Background(p.hairline)

				// Security & Permission review.
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, tr("权限与安全审查")).FontSize(fsSmall).FontWeight(600)
					if len(m.Permissions) == 0 {
						hint(c, tr("无特殊权限：仅本地纯前端计算展示"))
					} else {
						hasDanger := false
						ui.Row(c).Wrap().Gap(6).Children(func() {
							for _, perm := range m.Permissions {
								lbl, danger := permissionLabel(perm)
								if danger {
									hasDanger = true
									chip(c, lbl, p.warn, p.warn.Alpha(0.16))
								} else {
									chip(c, lbl, p.muted, p.chip)
								}
							}
						})
						if hasDanger {
							ui.Row(c).FillWidth().Padding(8, 10).Radius(radControl).Background(p.warn.Alpha(0.12)).Children(func() {
								ui.Text(c, tr("提示：该组件声明了本地命令或文件权限，建议先在左侧审阅源码再安装。")).
									FontSize(fsTiny).TextColor(p.warn)
							})
						}
					}
				})

				if m.SHA256 != "" && len(m.SHA256) >= 12 {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, "SHA-256").FontSize(fsTiny).TextColor(p.faint).Grow(1)
						ui.Text(c, m.SHA256[:12]).Font("monospace").FontSize(fsTiny).TextColor(p.muted)
					})
				}

				// On desktop, the traffic-light top bar already holds Install/Update,
				// Open, and Export .zip; keep secondary link here and full stack on mobile.
				if compact {
					ui.Box(c).FillWidth().Height(1).Background(p.hairline)
					localSc, installed := a.installedCommunityScript(m.ID)
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						btnLabel := tr("安装到本地")
						if installed {
							btnLabel = tr("更新到最新")
						}
						if primaryBtn(c.Key("comm-det-ins"), btnLabel).FillWidth().Clicked() && !a.comm.busy {
							a.installCommunityWidget(m)
						}
						if installed {
							if btn(c.Key("comm-det-open"), tr("在组件中打开")).FillWidth().Clicked() {
								if localSc.IsBar() {
									a.router.Push("/bar/" + localSc.ID)
								} else {
									a.router.Push("/edit/" + localSc.ID)
								}
							}
						}
						if detail.GitHubURL != "" {
							if btn(c.Key("comm-det-gh"), tr("复制 GitHub 地址")).FillWidth().Clicked() {
								copyText(detail.GitHubURL)
								c.Toast(tr("已复制 GitHub 源码地址"))
							}
						}
						if !isMobile() && btn(c.Key("comm-det-zip"), tr("导出组件包 (.zip)")).FillWidth().Clicked() {
							a.exportCommunityWidgetZip(detail)
						}
					})
				} else if detail.GitHubURL != "" {
					ui.Box(c).FillWidth().Height(1).Background(p.hairline)
					if btn(c.Key("comm-det-gh"), tr("复制 GitHub 地址")).FillWidth().Clicked() {
						copyText(detail.GitHubURL)
						c.Toast(tr("已复制 GitHub 源码地址"))
					}
				}
			})
		}

		if compact || a.contentW() < 860 {
			showcase()
			infoSidebar()
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(cardGap).Children(func() {
			ui.Column(c).Grow(2).MinWidth(0).Children(showcase)
			ui.Column(c).Width(310).Shrink(0).Children(infoSidebar)
		})
	})
}

func (a *app) communityLiveSandboxView(c *ui.Context, detail community.WidgetDetail, compact bool) {
	p := pal(c)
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
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, tr("联网试跑（实时数据）")).FontSize(fsSmall).TextColor(p.muted).Grow(1)
			if !a.comm.detailLiveNet && len(detail.Mock) > 0 {
				chip(c, tr("离线演示数据"), p.accent, p.accentSoft)
			}
			live := a.comm.detailLiveNet
			if sw(c, &live).Changed() {
				a.comm.detailLiveNet = live
				a.ensureDetailSandbox(detail)
			}
		})
	} else if len(detail.Mock) > 0 {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, tr("离线演示数据")).FontSize(fsTiny).TextColor(p.muted).Grow(1)
			chip(c, tr("可离线交互"), p.down, p.down.Alpha(0.14))
		})
	}

	if a.comm.sandboxJSErr != "" {
		ui.Text(c, a.comm.sandboxJSErr).FontSize(fsSmall).TextColor(p.up)
		return
	}

	stageBG := ui.Hex("#ECEFF5")
	if p.dark {
		stageBG = ui.Hex("#0E1117")
	}
	if m.Kind == "bar" || bar.IsBarSource(detail.Source) {
		th := barThemeFor(c, a.barPreviewTheme)
		if (a.barPreviewTheme == barThemeDark) || (a.barPreviewTheme == barThemeAuto && p.dark) {
			stageBG = ui.Hex("#0E1117")
		} else {
			stageBG = ui.Hex("#ECEFF5")
		}
		inst := a.comm.sandboxBarInst
		if inst == nil {
			ui.Text(c, tr("正在启动沙箱预览…")).FontSize(fsSmall).TextColor(p.muted)
			return
		}
		themeStr := "dark"
		if !th.dark {
			themeStr = "light"
		}
		inst.SetAppearance(themeStr, false)
		snap := inst.Snapshot()
		trayTitle := a.comm.sandboxBarSpec.Title
		if snap.Tray != nil && strings.TrimSpace(snap.Tray.Title) != "" {
			trayTitle = snap.Tray.Title
		}

		ui.Column(c).FillWidth().Background(stageBG).Radius(14).BorderWidth(1).BorderColor(p.hairline).Padding(20).Center().Gap(10).Children(func() {
			renderTrayPreviewBar(c, p, barIconName(a.comm.sandboxBarSpec.Icon), trayTitle, m.Name, snap.Error != "", 0)
			renderBarPanelInteractive(c, snap, th, 300, a.comm.sandboxBarSpec.Material, func(aid string) {
				inst.InvokeAction(aid)
			}, func(aid string, arg any) {
				inst.InvokeActionWithArg(aid, arg)
			})
		})
		return
	}

	if a.comm.sandboxJSLoading {
		ui.Column(c).FillWidth().Height(220).Center().Children(func() {
			ui.Text(c, tr("正在沙箱运行脚本…")).FontSize(fsSmall).TextColor(p.muted)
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
		ui.Column(c).FillWidth().Background(stageBG).Radius(14).BorderWidth(1).BorderColor(p.hairline).Padding(20).Center().Gap(10).Children(func() {
			renderTrayPreviewBar(c, p, iconName, sum.Title, sum.Tooltip, sum.Degraded, sum.RefreshSec)
			a.renderScriptMenuCard(c, sc, &runState{res: res}, meta, barThemeFor(c, a.barPreviewTheme), false)
		})
		return
	}

	cardW, cardH := float32(320), float32(216)
	span := 4
	if a.comm.detailPreviewSize == 1 || isBento(res.Chart) || strings.EqualFold(meta.DefaultSize, "wide") || strings.EqualFold(meta.DefaultSize, "large") {
		cardW, cardH = 480, 260
		span = 6
		if compact {
			cardW = max(a.contentW()-64, 240)
		}
	}
	sandboxApp := newSandboxApp(a.now, !a.comm.detailLiveNet)
	metaKey := curLang() + "\x00" + sc.ID + "\x00" + sc.Source
	sandboxApp.metas[metaKey] = metaEntry{meta: meta}
	runKey := sandboxApp.runKeyOf(sc.ID, sc, meta, nil)
	sandboxApp.runs[runKey] = &runState{res: res}

	ui.Column(c).FillWidth().Background(stageBG).Radius(14).BorderWidth(1).BorderColor(p.hairline).Padding(20).Center().Children(func() {
		sandboxApp.card(c, sc, store.CardBox{Span: span, Height: cardH}, span, cardW)
	})
}

func (a *app) communityCachedScreenshotView(c *ui.Context, detail community.WidgetDetail) {
	p := pal(c)
	m := detail.Manifest
	e := a.ensureCommunityPreview(m)

	wantDark := p.dark
	if a.comm.detailImgTheme == 1 {
		wantDark = false
	} else if a.comm.detailImgTheme == 2 {
		wantDark = true
	}

	var imgSrc ui.ImageSource
	if e != nil {
		if wantDark && e.dark != nil {
			imgSrc = e.dark
		} else if e.light != nil {
			imgSrc = e.light
		}
	}

	stageBG := ui.Hex("#EAEFF6")
	if wantDark {
		stageBG = ui.Hex("#0B0E14")
	}
	ui.Column(c).FillWidth().Background(stageBG).Radius(14).BorderWidth(1).BorderColor(p.hairline).Padding(16).Center().Children(func() {
		if imgSrc != nil {
			ui.Image(c, imgSrc).Fit(ui.Contain).FillWidth().Height(300)
		} else {
			ui.Column(c).Height(220).Center().Gap(8).Children(func() {
				ui.Icon(c, icon(safeCommunityIcon(m.Icon, m.Kind))).FontSize(24).TextColor(p.muted)
				lbl := tr("正在本机生成高清预览图…")
				if e != nil && e.err != "" {
					lbl = e.err
				}
				ui.Text(c, lbl).FontSize(fsSmall).TextColor(p.muted)
			})
		}
	})

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, tr("由本机缓存或市场预渲染提供（离线也可查看）")).FontSize(fsTiny).TextColor(p.muted).Grow(1)
		if btn(c.Key("comm-re-render"), tr("重新自主渲染")).Clicked() {
			digest := commSourceDigest(m)
			if a.comm.previews != nil {
				delete(a.comm.previews, m.ID+"@"+digest)
			}
			a.clearCommCachePreviewImages(m.ID, digest)
			a.ensureCommunityPreview(m)
		}
	})
}

// communityPublishPage renders the dedicated /community/publish zero-login
// publish page with autonomous local screenshot capture & preview.
func (a *app) communityPublishPage(c *ui.Context, compact bool) {
	p := pal(c)

	page(c, compact, func() {
		if compact {
			subheader(c, a, tr("直接发布组件"), tr("免登录、无需提 PR，直发开放 GitHub 仓库"), nil)
		}

		// Quick-pick from local .js / .bar components.
		var locals []store.Script
		for _, sc := range a.store.Scripts() {
			if !sc.IsTable() && strings.TrimSpace(sc.Source) != "" {
				locals = append(locals, sc)
			}
		}

		formCard := func() {
			card(c).FillWidth().Padding(18).Gap(12).Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, tr("组件信息与源码")).FontSize(fsHeading).Bold()
					hint(c, tr("无需登录即可直接发布；默认由客户端在用户本机自主渲染效果图，无需必须上传截图"))
				})

				if len(locals) > 0 {
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, tr("从本地组件快速填充")).FontSize(fsSmall).FontWeight(500).TextColor(p.muted)
						ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
							for _, sc := range locals {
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
								b := ui.ButtonBase(c.Key("comm-pick-"+sc.ID)).
									Padding(4, 9).
									Radius(r).
									Background(bg).
									Cursor(ui.CursorPointer).
									Label(lbl)
								if isMac() {
									b = b.BorderWidth(1).BorderColor(macBlack)
								}
								if b.Children(func() {
									ui.Text(c, lbl).FontSize(fsTiny).TextColor(fg).NoWrap()
								}).Clicked() {
									a.fillPublishFromScript(sc)
								}
							}
						})
					})
				}

				ui.Box(c).FillWidth().Height(1).Background(p.hairline)

				fieldRow := func(left, right func()) {
					if compact {
						left()
						right()
						return
					}
					ui.Row(c).FillWidth().Gap(12).Children(func() {
						ui.Column(c).Grow(1).Children(left)
						ui.Column(c).Grow(1).Children(right)
					})
				}

				fieldRow(
					func() {
						field(c, tr("组件名称"), "", func() {
							textInput(c, &a.comm.pubName, tr("例如：实时金价看板"))
						})
					},
					func() {
						field(c, tr("署名（可选）"), "", func() {
							textInput(c, &a.comm.pubAuthor, tr("留空显示为「匿名开发者」"))
						})
					},
				)

				fieldRow(
					func() {
						field(c, tr("组件类型"), "", func() {
							segmented(c, &a.comm.pubKindIdx, tr("卡片 .js"), tr("状态栏 .bar"))
						})
					},
					func() {
						field(c, tr("分类"), "", func() {
							labels := make([]string, len(publishCategories))
							for i, cat := range publishCategories {
								labels[i] = tr(cat.label)
							}
							dropdown(c, &a.comm.pubCatIdx, labels...)
						})
					},
				)

				fieldRow(
					func() {
						field(c, tr("一句话简介"), "", func() {
							textInput(c, &a.comm.pubDesc, tr("说明组件用途与数据来源"))
						})
					},
					func() {
						field(c, tr("自定义 ID（可选）"), "", func() {
							textInput(c, &a.comm.pubID, tr("留空自动生成，如 gold-monitor")).
								Capitalize(ui.CapitalizeNone).
								Autocorrect(false)
						})
					},
				)

				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					lines := 0
					if a.comm.pubSource != "" {
						lines = strings.Count(a.comm.pubSource, "\n") + 1
					}
					ui.Text(c, fmt.Sprintf(tr("组件源码 · %d 行 · %.1f KB"), lines, float64(len(a.comm.pubSource))/1024)).
						FontSize(fsSmall).TextColor(p.muted)
					ui.Spacer(c)
					toggleLabel := tr("展开编辑源码")
					if a.comm.pubSourceExpand {
						toggleLabel = tr("收起源码")
					}
					if btn(c, toggleLabel).Clicked() {
						a.comm.pubSourceExpand = !a.comm.pubSourceExpand
					}
				})
				if a.comm.pubSourceExpand || strings.TrimSpace(a.comm.pubSource) == "" {
					textArea(c, &a.comm.pubSource, tr("粘贴 .js 模块代码或 .bar XML 源码"), 10).
						Font("monospace").
						FontSize(fsSmall).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false)
				}

				field(c, tr("更新日志（可选，Markdown）"), "", func() {
					textArea(c, &a.comm.pubChangelog, tr("例如：## v1.0.0\n- 首次发布"), 3).
						FontSize(fsSmall)
				})
				field(c, tr("演示 mock 数据（可选，JSON）"), "", func() {
					textArea(c, &a.comm.pubMock, tr("供无网环境预览联网/命令组件"), 3).
						Font("monospace").
						FontSize(fsTiny).
						Capitalize(ui.CapitalizeNone).
						Autocorrect(false)
				})

				if compact {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						pubLabel := tr("直接发布")
						if a.comm.busy {
							pubLabel = tr("发布中…")
						}
						if primaryBtn(c, pubLabel).Clicked() && !a.comm.busy {
							a.submitPublish()
						}
						if btn(c, tr("返回")).Clicked() {
							a.router.Back()
						}
					})
				}
			})
		}

		previewCard := func() {
			card(c).FillWidth().Padding(18).Gap(12).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, tr("效果截图（可选）")).FontSize(fsHeading).Bold().Grow(1)
					choose(c, &a.comm.pubPreviewTheme, tr("浅色"), tr("深色"))
				})
				hint(c, tr("即使不上传图片，其他用户的客户端也会本机缓存并自主渲染出完整预览；你也可以点下方按钮自主截取高清对比图随源码一并上传。"))

				wantDark := a.comm.pubPreviewTheme == 1
				var imgSrc ui.ImageSource
				if wantDark && a.comm.pubPreviewDarkImg != nil {
					imgSrc = a.comm.pubPreviewDarkImg
				} else if a.comm.pubPreviewLightImg != nil {
					imgSrc = a.comm.pubPreviewLightImg
				}

				stageBG := ui.Hex("#EAEFF6")
				if wantDark {
					stageBG = ui.Hex("#0B0E14")
				}
				ui.Box(c).FillWidth().Height(220).Radius(radControl + 2).Background(stageBG).BorderWidth(1).BorderColor(p.hairline).Center().Clip().Children(func() {
					if imgSrc != nil {
						ui.Image(c, imgSrc).Fit(ui.Contain).Absolute().Fill()
					} else {
						ui.Column(c).Center().Gap(6).Children(func() {
							ui.Icon(c, icon("maximize-2")).FontSize(22).TextColor(p.muted)
							ui.Text(c, tr("点击「自主截取预览图」生成明暗双主题效果图")).FontSize(fsTiny).TextColor(p.muted)
						})
					}
				})

				ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
					if compact {
						capLabel := tr("自主截取预览图")
						if a.comm.pubCapBusy {
							capLabel = tr("正在截图…")
						}
						if btn(c.Key("comm-pub-cap"), capLabel).Clicked() && !a.comm.pubCapBusy {
							a.capturePublishPreviews()
						}
					}
					if !isMobile() && btn(c.Key("comm-pub-pick"), tr("选择本地 PNG")).Clicked() {
						a.pickPublishPreviewFile()
					}
					if a.comm.pubPreviewLightImg != nil && btn(c.Key("comm-pub-clr"), tr("清除截图")).Clicked() {
						a.comm.pubPreviewLightPNG = nil
						a.comm.pubPreviewDarkPNG = nil
						a.comm.pubPreviewLightImg = nil
						a.comm.pubPreviewDarkImg = nil
						a.comm.pubAttachPreview = false
					}
				})

				if a.comm.pubPreviewLightImg != nil || a.comm.pubPreviewDarkImg != nil {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, tr("发布时附带上传预览图")).FontSize(fsSmall).Grow(1)
						sw(c, &a.comm.pubAttachPreview)
					})
				}
			})
		}

		if compact || a.contentW() < 860 {
			formCard()
			previewCard()
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(cardGap).Children(func() {
			ui.Column(c).Grow(3).MinWidth(0).Children(formCard)
			ui.Column(c).Width(330).Shrink(0).Children(previewCard)
		})
	})
}

func markdownDocView(c *ui.Context, src string) ui.Element {
	opts := markdown.Options{}
	opts.EnableFrontmatter()
	opts.OnLink = func(dest string) {
		if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") {
			c.OpenURL(dest)
		}
	}
	return markdown.View(c.Key("md-doc"), src, &opts)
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

	if detail.GitHubURL != "" {
		fmt.Fprintf(&b, "| GitHub | [%s](%s) |\n", escapeMDCell(detail.GitHubURL), detail.GitHubURL)
	}
	if cl := strings.TrimSpace(detail.Changelog); cl != "" {
		fmt.Fprintf(&b, "\n### %s\n\n%s\n", tr("更新日志"), cl)
	}
	return b.String()
}

func (a *app) communityMarkdownDocView(c *ui.Context, detail community.WidgetDetail) {
	ui.Column(c).FillWidth().Padding(4, 2).Children(func() {
		markdownDocView(c, buildCommunityDetailMarkdown(detail)).FillWidth()
	})
}

func (a *app) importWidgetZipBytes(raw []byte) error {
	bundle, err := community.UnpackWidgetZip(raw)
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
	digest := commSourceDigest(m)
	a.writeCommCacheDetail(bundle.Detail, digest)
	if len(bundle.PreviewLight) > 0 {
		dark := bundle.PreviewDark
		if len(dark) == 0 {
			dark = bundle.PreviewLight
		}
		a.writeCommCachePreviewPNGs(m.ID, digest, bundle.PreviewLight, dark)
	}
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
	if _, _, err := a.saveCommunityWidget(bundle.Detail); err != nil {
		return err
	}
	return nil
}

func (a *app) pickImportWidgetZip() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: tr("导入社区组件包 (.zip)"),
			Filters: []mygo.FileFilter{
				{Name: "Widget Bundle", Extensions: []string{"zip", "sbwidget"}},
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

func (a *app) exportCommunityWidgetZip(detail community.WidgetDetail) {
	m := detail.Manifest
	digest := commSourceDigest(m)
	lb, db, _ := a.readCommCachePreviewPNGs(m.ID, digest)
	if len(lb) == 0 && (a.comm.previews != nil) {
		if e := a.comm.previews[m.ID+"@"+digest]; e != nil {
			lb, db = e.lightPNG, e.darkPNG
		}
	}
	zipBytes, err := community.PackWidgetZip(community.WidgetBundle{
		Detail:       detail,
		PreviewLight: lb,
		PreviewDark:  db,
	})
	if err != nil {
		a.pushToast(tr("打包失败：")+err.Error(), "", "error", "", nil)
		return
	}
	go func() {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出组件包 (.zip)"),
			DefaultPath: m.ID + ".zip",
		})
		if err != nil || strings.TrimSpace(outPath) == "" {
			return
		}
		if filepath.Ext(outPath) == "" {
			outPath += ".zip"
		}
		if err := os.WriteFile(outPath, zipBytes, 0o644); err != nil {
			a.post(func() { a.pushToast(tr("保存组件包失败：")+err.Error(), "", "error", "", nil) })
			return
		}
		a.post(func() { a.pushToast(tr("已导出组件包"), filepath.Base(outPath), "success", "", nil) })
	}()
}
