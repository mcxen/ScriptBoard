package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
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

// commState holds the open GitHub-backed marketplace state.
// Network calls run off the main thread and post results back via a.post.
type commState struct {
	loaded  bool
	loading bool
	repo    string
	items   []community.Widget
	err     string
	busy    bool
	note    string
	noteErr bool
	noteURL string

	// Client-side filters.
	search   string
	kindIdx  int // 0=all, 1=js, 2=bar
	category string

	// Inline detail + source preview panel.
	detailID      string
	detailLoading bool
	detail        *community.WidgetDetail
	detailErr     string

	// Zero-login direct publish panel.
	publishOpen     bool
	pubSourceID     string
	pubID           string
	pubKindIdx      int // 0=js, 1=bar
	pubCatIdx       int // index into publishCategories
	pubName         string
	pubVersion      string
	pubAuthor       string
	pubIcon         string
	pubDesc         string
	pubSource       string
	pubSourceExpand bool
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

// loadCommunity fetches the open marketplace catalog once per reload.
func (a *app) loadCommunity() {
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
		a.post(func() {
			a.comm.loading = false
			if err != nil {
				a.comm.err = err.Error()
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

func (a *app) setCommNote(msg string, isErr bool, link string) {
	a.comm.note = msg
	a.comm.noteErr = isErr
	a.comm.noteURL = link
}

// installedCommunityScript returns the local script installed from communityID, if any.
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

// openCommunityDetail loads full manifest + source for preview and security review.
func (a *app) openCommunityDetail(id string) {
	if a.comm.detailID == id && a.comm.detail != nil && !a.comm.detailLoading {
		return
	}
	a.comm.detailID = id
	a.comm.detail = nil
	a.comm.detailErr = ""
	a.comm.detailLoading = true
	cl := a.communityClient()
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		detail, err := cl.Get(ctx, id)
		a.post(func() {
			if a.comm.detailID != id {
				return
			}
			a.comm.detailLoading = false
			if err != nil {
				a.comm.detailErr = err.Error()
				return
			}
			a.comm.detail = &detail
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

// installCommunityWidget downloads a .js or .bar widget and installs or updates
// it locally without leaving the marketplace page.
func (a *app) installCommunityWidget(w community.Widget) {
	if a.comm.busy {
		return
	}
	cl := a.communityClient()
	a.comm.busy = true
	a.setCommNote("", false, "")
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		detail, err := cl.Get(ctx, w.ID)
		a.post(func() {
			a.comm.busy = false
			if err != nil {
				a.setCommNote(err.Error(), true, "")
				return
			}
			updated, err := a.saveCommunityWidget(detail)
			if err != nil {
				a.setCommNote(tr("安装失败：")+err.Error(), true, "")
				return
			}
			if updated {
				a.setCommNote(fmt.Sprintf(tr("已更新「%s」"), detail.Manifest.Name), false, detail.GitHubURL)
			} else {
				a.setCommNote(fmt.Sprintf(tr("已安装「%s」，可在组件管理中查看"), detail.Manifest.Name), false, detail.GitHubURL)
			}
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) saveCommunityWidget(detail community.WidgetDetail) (updated bool, err error) {
	id := detail.Manifest.ID
	src := detail.Source
	existing, hasExisting := a.installedCommunityScript(id)

	if detail.Manifest.Kind == "bar" || bar.IsBarSource(src) {
		sp, err := bar.Parse(src)
		if err != nil {
			return false, err
		}
		if hasExisting && existing.IsBar() {
			existing.Name = sp.Title
			if existing.Name == "" {
				existing.Name = detail.Manifest.Name
			}
			existing.Source = src
			if err := a.store.SaveScript(existing); err != nil {
				return false, err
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
			return true, nil
		}
		sc, err := a.importBarSource(src)
		if err != nil {
			return false, err
		}
		sc.Origin = store.OriginCommunity
		sc.CommunityID = id
		if detail.Manifest.Name != "" && sc.Name == "" {
			sc.Name = detail.Manifest.Name
		}
		if err := a.store.SaveScript(sc); err != nil {
			return false, err
		}
		return false, nil
	}

	parsed, err := parseScript(src)
	if err != nil {
		return false, err
	}
	if detail.Manifest.Name != "" {
		parsed.Name = detail.Manifest.Name
	}
	if hasExisting && !existing.IsBar() && !existing.IsTable() {
		existing.Name = parsed.Name
		existing.Source = parsed.Source
		if err := a.store.SaveScript(existing); err != nil {
			return false, err
		}
		a.invalidate(existing.ID)
		a.refreshScript(existing)
		return true, nil
	}
	parsed.ID = fmt.Sprintf("comm-%s-%d", id, a.now().UnixNano()%100000)
	parsed.Origin = store.OriginCommunity
	parsed.CommunityID = id
	if err := a.store.SaveScript(parsed); err != nil {
		return false, err
	}
	return false, nil
}

// openPublishPanel opens the zero-login publish form and pre-fills defaults.
func (a *app) openPublishPanel() {
	a.comm.publishOpen = true
	if a.comm.pubAuthor == "" && a.set.Username != "" {
		a.comm.pubAuthor = a.set.Username
	}
	if a.comm.pubVersion == "" {
		a.comm.pubVersion = "1.0.0"
	}
	if a.comm.pubSource == "" {
		// Pre-fill from current draft if it's a publishable script/.bar, else first local script.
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
}

func (a *app) fillPublishFromScript(sc store.Script) {
	a.comm.pubSourceID = sc.ID
	a.comm.pubName = sc.Name
	a.comm.pubSource = sc.Source
	a.comm.pubID = ""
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
		a.setCommNote(tr("当前社区源为只读 GitHub 仓库，请使用开放市场网关地址发布"), true, "")
		return
	}
	name := strings.TrimSpace(a.comm.pubName)
	src := a.comm.pubSource
	if name == "" {
		a.setCommNote(tr("请先填写组件名称"), true, "")
		return
	}
	if strings.TrimSpace(src) == "" {
		a.setCommNote(tr("组件源码不能为空"), true, "")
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
	}

	a.comm.busy = true
	a.setCommNote("", false, "")
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		res, err := cl.Publish(ctx, req)
		a.post(func() {
			a.comm.busy = false
			if err != nil {
				a.setCommNote(err.Error(), true, "")
				return
			}
			msg := res.Message
			if msg == "" {
				msg = tr("已直接发布到开放社区仓库")
			}
			a.setCommNote(msg+" · "+res.ID, false, res.GitHubURL)
			a.comm.publishOpen = false
			a.comm.pubID = ""
			a.refreshCommunity()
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

// community renders the open GitHub-backed widget marketplace.
func (a *app) community(c *ui.Context, compact bool) {
	p := pal(c)
	cl := a.communityClient()
	a.loadCommunity()

	scrollEl := page(c, compact, func() {
		if compact {
			header(c, tr("社区市场"), tr("开放 GitHub 仓库托管，免登录浏览、安装与发布"), func() {
				if primaryBtn(c, tr("发布组件")).Clicked() {
					if a.comm.publishOpen {
						a.comm.publishOpen = false
					} else {
						a.openPublishPanel()
					}
				}
				if btn(c, tr("刷新")).Clicked() {
					a.refreshCommunity()
				}
			})
		}

		// Feedback banner (install / publish success or error).
		if a.comm.note != "" {
			fg, bg := p.down, p.down.Alpha(0.12)
			if a.comm.noteErr {
				fg, bg = p.up, p.up.Alpha(0.12)
			}
			ui.Row(c).FillWidth().Padding(10, 14).Radius(radControl).Background(bg).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, a.comm.note).FontSize(fsCaption).TextColor(fg).Grow(1)
				if a.comm.noteURL != "" {
					if btn(c, tr("复制链接")).Clicked() {
						copyText(a.comm.noteURL)
						a.comm.note = tr("已复制 GitHub 链接")
						a.comm.noteErr = false
					}
				}
				if toolbarIconBtn(c, "comm-note-close", "x", tr("关闭提示"), false, false).Clicked() {
					a.setCommNote("", false, "")
				}
			})
		}

		// Zero-login publish panel.
		if a.comm.publishOpen {
			a.communityPublishPanel(c, compact)
		}

		// Inline detail & source preview panel.
		if a.comm.detailID != "" {
			a.communityDetailPanel(c, compact)
		}

		// Search & filter bar.
		a.communityFilterBar(c, compact)

		// Status & grid.
		if a.comm.err != "" {
			ui.Text(c, a.comm.err).FontSize(fsSmall).TextColor(p.up)
		}
		filtered := a.filteredCommunityItems()
		switch {
		case a.communityOfflineBlocked():
			card(c).Children(func() {
				empty(c, "globe", tr("离线模式"), tr("离线模式下不连接社区市场；关闭离线模式后即可免登录浏览、安装和发布组件。"))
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
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
			searchBox := textInput(c, &a.comm.search, tr("搜索组件名称、简介或作者…"))
			if compact {
				searchBox.FillWidth()
			} else {
				searchBox.Width(260)
			}
			segmented(c, &a.comm.kindIdx, tr("全部"), tr("卡片 .js"), tr("状态栏 .bar"))
			if !compact {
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
			}
		})
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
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
					a.comm.category = cat.key
				}
			}
		})
	})
}

func (a *app) communityPublishPanel(c *ui.Context, compact bool) {
	p := pal(c)
	card(c).FillWidth().Padding(18).Gap(12).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Column(c).Gap(2).Grow(1).Children(func() {
				ui.Text(c, tr("直接发布组件到开放社区")).FontSize(fsHeading).Bold()
				hint(c, tr("免登录、无需提 PR，点击发布后直接写入公开 GitHub 仓库并立即上架"))
			})
			if toolbarIconBtn(c, "comm-pub-close", "x", tr("关闭"), false, false).Clicked() {
				a.comm.publishOpen = false
			}
		})
		ui.Box(c).FillWidth().Height(1).Background(p.hairline)

		// Quick-pick from local .js / .bar components.
		var locals []store.Script
		for _, sc := range a.store.Scripts() {
			if !sc.IsTable() && strings.TrimSpace(sc.Source) != "" {
				locals = append(locals, sc)
			}
		}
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

		// Metadata form fields.
		fieldRow := func(left, right func()) {
			if compact {
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					left()
					right()
				})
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

		// Source code summary + expandable editor.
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
			textArea(c, &a.comm.pubSource, tr("粘贴 .js 模块代码或 .bar XML 源码"), 8).
				Font("monospace").
				FontSize(fsSmall).
				Capitalize(ui.CapitalizeNone).
				Autocorrect(false)
		}

		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			pubLabel := tr("直接发布")
			if a.comm.busy {
				pubLabel = tr("发布中…")
			}
			if primaryBtn(c, pubLabel).Clicked() && !a.comm.busy {
				a.submitPublish()
			}
			if btn(c, tr("取消")).Clicked() {
				a.comm.publishOpen = false
			}
		})
	})
}

func (a *app) communityDetailPanel(c *ui.Context, compact bool) {
	p := pal(c)
	card(c).FillWidth().Padding(18).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			title := a.comm.detailID
			if a.comm.detail != nil && a.comm.detail.Manifest.Name != "" {
				title = a.comm.detail.Manifest.Name
			}
			ui.Text(c, title).FontSize(fsHeading).Bold().Grow(1)
			if toolbarIconBtn(c, "comm-detail-close", "x", tr("关闭详情"), false, false).Clicked() {
				a.comm.detailID = ""
				a.comm.detail = nil
				a.comm.detailErr = ""
			}
		})
		if a.comm.detailLoading {
			ui.Text(c, tr("正在加载源码与权限信息…")).FontSize(fsSmall).TextColor(p.muted)
			return
		}
		if a.comm.detailErr != "" {
			ui.Text(c, a.comm.detailErr).FontSize(fsSmall).TextColor(p.up)
			return
		}
		if a.comm.detail == nil {
			return
		}
		m := a.comm.detail.Manifest
		ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
			kindTag := ".js"
			if m.Kind == "bar" {
				kindTag = ".bar"
			}
			chip(c, kindTag, p.accent, p.accentSoft)
			chip(c, categoryLabel(m.Category), p.muted, p.chip)
			if m.Version != "" {
				chip(c, "v"+m.Version, p.muted, p.chip)
			}
			if m.Author != "" {
				ui.Text(c, tr("作者：")+m.Author).FontSize(fsSmall).TextColor(p.muted)
			}
		})
		if m.Description != "" {
			ui.Text(c, m.Description).FontSize(fsCaption).TextColor(p.muted)
		}
		hasDanger := false
		if len(m.Permissions) > 0 {
			ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, tr("所需权限：")).FontSize(fsSmall).TextColor(p.muted)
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
		}
		if hasDanger {
			ui.Row(c).FillWidth().Padding(8, 12).Radius(radControl).Background(p.warn.Alpha(0.12)).Children(func() {
				ui.Text(c, tr("提示：该组件声明了本地命令或文件权限，建议先审阅下方源码再安装。")).
					FontSize(fsSmall).TextColor(p.warn)
			})
		}
		srcCopy := a.comm.detail.Source
		textArea(c, &srcCopy, "", 10).
			Font("monospace").
			FontSize(fsTiny).
			Capitalize(ui.CapitalizeNone).
			Autocorrect(false)
		ui.Row(c).Wrap().Gap(8).Children(func() {
			_, installed := a.installedCommunityScript(m.ID)
			actionLabel := tr("安装到本地")
			if installed {
				actionLabel = tr("更新到最新")
			}
			if primaryBtn(c, actionLabel).Clicked() && !a.comm.busy {
				a.installCommunityWidget(m)
			}
			if a.comm.detail.GitHubURL != "" {
				if btn(c, tr("复制 GitHub 地址")).Clicked() {
					copyText(a.comm.detail.GitHubURL)
					a.setCommNote(tr("已复制 GitHub 源码地址"), false, "")
				}
			}
			if btn(c, tr("关闭")).Clicked() {
				a.comm.detailID = ""
				a.comm.detail = nil
			}
		})
	})
}

func (a *app) communityCard(c *ui.Context, w community.Widget, width float32) {
	p := pal(c)
	_, installed := a.installedCommunityScript(w.ID)
	kindTag := ".js"
	if w.Kind == "bar" {
		kindTag = ".bar"
	}
	card(c.Key("comm-card-"+w.ID)).Width(width).Padding(16).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			iconName := safeCommunityIcon(w.Icon, w.Kind)
			if isMac() {
				ui.Box(c).Size(30, 30).Background(macFace).BorderWidth(1).BorderColor(macBlack).Center().Children(func() {
					ui.Icon(c, icon(iconName)).FontSize(16).TextColor(macBlack)
				})
			} else {
				ui.Box(c).Size(32, 32).Radius(8).Background(p.chip).Center().Children(func() {
					ui.Icon(c, icon(iconName)).FontSize(16).TextColor(p.accent)
				})
			}
			ui.Column(c).Gap(2).Grow(1).Children(func() {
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

		// Category + permissions row.
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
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

		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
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
				a.openCommunityDetail(w.ID)
			}
		})
	})
}
