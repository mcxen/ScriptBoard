package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"

	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/store"
)

const (
	homeViewOverviewID = "overview"
	homeViewNetworkID  = "network"
)

var viewIconNames = []string{
	"layout-grid",
	"activity",
	"globe",
	"chart-line",
	"gauge",
	"wallet",
	"calendar-days",
	"bot",
	"zap",
}

type homeViewEditor struct {
	open       bool
	creating   bool
	viewID     string
	name       string
	iconIdx    int
	search     string
	selected   map[string]bool
	note       string
	confirmDel string
}

func clampSizePreset(mode int) int {
	if mode < 0 || mode > 2 {
		return 1
	}
	return mode
}

func sizePresetKey(mode int) string {
	switch clampSizePreset(mode) {
	case 0:
		return "small"
	case 2:
		return "large"
	default:
		return "medium"
	}
}

func sizePresetLabel(mode int) string {
	switch clampSizePreset(mode) {
	case 0:
		return tr("小")
	case 2:
		return tr("大")
	default:
		return tr("中")
	}
}

func cloneCardBoxes(src map[string]store.CardBox) map[string]store.CardBox {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]store.CardBox, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func homeViewTitle(v store.HomeView) string {
	switch v.ID {
	case homeViewOverviewID:
		if v.Name == "" || v.Name == "总览" {
			return tr("总览")
		}
	case homeViewNetworkID:
		if v.Name == "" || v.Name == "网络排查" {
			return tr("网络排查")
		}
	}
	return tr(v.Name)
}

func homeViewIcon(v store.HomeView) string {
	if v.Icon != "" {
		return v.Icon
	}
	if v.All {
		return "layout-grid"
	}
	if v.ID == homeViewNetworkID {
		return "activity"
	}
	return "layout-grid"
}

func defaultNetworkView() store.HomeView {
	return store.HomeView{
		ID:       homeViewNetworkID,
		Name:     "网络排查",
		Icon:     "activity",
		Builtin:  true,
		Scripts:  []string{"sb-ping", "ip-dashboard"},
		SizeMode: 1,
		SizeBoxes: map[string]map[string]store.CardBox{
			"small": {
				"sb-ping":      {Span: 4, Height: 224},
				"ip-dashboard": {Span: 8, Height: 224},
			},
			"medium": {
				"sb-ping":      {Span: 4, Height: 432},
				"ip-dashboard": {Span: 8, Height: 432},
			},
			"large": {
				"sb-ping":      {Span: 12, Height: 400},
				"ip-dashboard": {Span: 12, Height: 320},
			},
		},
	}
}

func (a *app) ensureHomeViews() {
	changed := false
	if len(a.set.HomeViews) == 0 {
		ov := store.HomeView{
			ID:       homeViewOverviewID,
			Name:     "总览",
			Icon:     "layout-grid",
			All:      true,
			Builtin:  true,
			SizeMode: 1,
			Order:    append([]string(nil), a.set.CardOrder...),
		}
		if len(a.set.CardBoxes) > 0 {
			ov.SizeBoxes = map[string]map[string]store.CardBox{
				"medium": cloneCardBoxes(a.set.CardBoxes),
			}
		}
		a.set.HomeViews = append(a.set.HomeViews, ov)
		changed = true
	}
	if !a.set.NetworkViewSeeded {
		hasNet := false
		for _, v := range a.set.HomeViews {
			if v.ID == homeViewNetworkID {
				hasNet = true
				break
			}
		}
		if !hasNet {
			a.set.HomeViews = append(a.set.HomeViews, defaultNetworkView())
		}
		a.set.NetworkViewSeeded = true
		changed = true
	}
	idx := a.homeViewIndexByID(a.set.ActiveHomeView)
	if idx < 0 {
		idx = 0
		a.set.ActiveHomeView = a.set.HomeViews[0].ID
		changed = true
	}
	a.cardSize = clampSizePreset(a.set.HomeViews[idx].SizeMode)
	if changed && a.store != nil {
		if err := a.store.SetSettings(a.set); err != nil {
			a.set = a.store.Settings()
		}
	}
}

func (a *app) homeViewIndexByID(id string) int {
	for i := range a.set.HomeViews {
		if a.set.HomeViews[i].ID == id {
			return i
		}
	}
	return -1
}

func (a *app) activeHomeViewIndex() int {
	if len(a.set.HomeViews) == 0 {
		a.ensureHomeViews()
	}
	if idx := a.homeViewIndexByID(a.set.ActiveHomeView); idx >= 0 {
		return idx
	}
	if len(a.set.HomeViews) > 0 {
		return 0
	}
	return -1
}

func (a *app) activeHomeView() *store.HomeView {
	idx := a.activeHomeViewIndex()
	if idx < 0 {
		return nil
	}
	return &a.set.HomeViews[idx]
}

// selectHomeView switches the active Home view tab and restores its remembered
// S/M/L size mode.
func (a *app) selectHomeView(id string) {
	idx := a.homeViewIndexByID(id)
	if idx < 0 {
		return
	}
	a.set.ActiveHomeView = id
	v := a.set.HomeViews[idx]
	a.cardSize = clampSizePreset(v.SizeMode)
	a.rz = nil
	a.viewEdit.open = false
	a.persistSettings()
}

// switchSizePreset switches the active view between S/M/L sub-views while
// preserving independent per-component CardBox sizes for each preset.
func (a *app) switchSizePreset(mode int) {
	mode = clampSizePreset(mode)
	a.cardSize = mode
	if idx := a.activeHomeViewIndex(); idx >= 0 {
		a.set.HomeViews[idx].SizeMode = mode
	}
	a.rz = nil
	a.persistSettings()
}

// resetActivePresetSizes clears custom per-card sizes in the current S/M/L preset only.
func (a *app) resetActivePresetSizes() {
	a.rz = nil
	a.setAllSizes(a.cardSize)
}

func (a *app) activeHomeScripts() []store.Script {
	v := a.activeHomeView()
	if v == nil || v.All {
		return a.orderedHome(a.homeScripts())
	}
	seen := make(map[string]bool, len(v.Scripts))
	out := make([]store.Script, 0, len(v.Scripts))
	for _, id := range v.Scripts {
		if seen[id] {
			continue
		}
		sc, ok := a.store.Script(id)
		if !ok || !a.supported(sc) {
			continue
		}
		seen[id] = true
		out = append(out, sc)
	}
	return out
}

func (a *app) viewTabMenuOpen(id string) *bool {
	if a.viewTabMenus == nil {
		a.viewTabMenus = map[string]*bool{}
	}
	b, ok := a.viewTabMenus[id]
	if !ok {
		b = new(bool)
		a.viewTabMenus[id] = b
	}
	return b
}

func (a *app) openNewHomeViewEditor() {
	a.rz = nil
	a.homeAddMenuOpen = false
	a.homeAddCtxOpen = false
	a.homePreviewID = ""
	a.homeImportOpen = false
	a.viewEdit = homeViewEditor{
		open:     true,
		creating: true,
		selected: map[string]bool{},
	}
}

func (a *app) openEditHomeViewEditor(id string) {
	if id == "" {
		if v := a.activeHomeView(); v != nil {
			id = v.ID
		}
	}
	idx := a.homeViewIndexByID(id)
	if idx < 0 {
		return
	}
	v := a.set.HomeViews[idx]
	sel := map[string]bool{}
	if v.All {
		for _, sc := range a.store.Scripts() {
			if sc.Home && a.supported(sc) {
				sel[sc.ID] = true
			}
		}
	} else {
		for _, sid := range v.Scripts {
			sel[sid] = true
		}
	}
	icIdx := slices.Index(viewIconNames, homeViewIcon(v))
	if icIdx < 0 {
		icIdx = 0
	}
	a.rz = nil
	a.homeAddMenuOpen = false
	a.homeAddCtxOpen = false
	a.homePreviewID = ""
	a.homeImportOpen = false
	a.viewEdit = homeViewEditor{
		open:     true,
		creating: false,
		viewID:   v.ID,
		name:     v.Name,
		iconIdx:  icIdx,
		selected: sel,
	}
}

func (a *app) uniqueHomeViewID(name string) string {
	base := slugOf(name)
	if base == "" || base == homeViewOverviewID {
		base = "view"
	}
	if a.homeViewIndexByID(base) < 0 {
		return base
	}
	for n := 2; ; n++ {
		cand := base + "-" + strconv.Itoa(n)
		if a.homeViewIndexByID(cand) < 0 {
			return cand
		}
	}
}

func (a *app) saveHomeViewEditor() {
	e := &a.viewEdit
	name := strings.TrimSpace(e.name)
	if name == "" {
		e.note = tr("请填写视图名称")
		return
	}
	all := a.store.Scripts()
	icName := viewIconNames[clampIndex(e.iconIdx, len(viewIconNames))]

	if e.creating {
		id := a.uniqueHomeViewID(name)
		var picked []string
		for _, sc := range all {
			if a.supported(sc) && e.selected[sc.ID] {
				picked = append(picked, sc.ID)
			}
		}
		v := store.HomeView{
			ID:       id,
			Name:     name,
			Icon:     icName,
			Scripts:  picked,
			SizeMode: 1,
		}
		a.set.HomeViews = append(a.set.HomeViews, v)
		a.set.ActiveHomeView = id
		a.cardSize = 1
		a.rz = nil
		a.persistSettings()
		e.open = false
		return
	}

	idx := a.homeViewIndexByID(e.viewID)
	if idx < 0 {
		e.open = false
		return
	}
	v := &a.set.HomeViews[idx]
	v.Name = name
	v.Icon = icName
	if v.All {
		for _, sc := range all {
			if !a.supported(sc) {
				continue
			}
			want := e.selected[sc.ID]
			if sc.Home != want {
				sc.Home = want
				_ = a.store.SaveScript(sc)
			}
		}
		a.persistSettings()
		e.open = false
		return
	}

	// Preserve existing card ordering for items that stay selected, then append new picks.
	var next []string
	added := map[string]bool{}
	for _, sid := range v.Scripts {
		if e.selected[sid] && !added[sid] {
			added[sid] = true
			next = append(next, sid)
		}
	}
	for _, sc := range all {
		if a.supported(sc) && e.selected[sc.ID] && !added[sc.ID] {
			added[sc.ID] = true
			next = append(next, sc.ID)
		}
	}
	v.Scripts = next
	a.persistSettings()
	e.open = false
}

func (a *app) deleteHomeView(id string) {
	idx := a.homeViewIndexByID(id)
	if idx < 0 || a.set.HomeViews[idx].All {
		return
	}
	a.set.HomeViews = append(a.set.HomeViews[:idx], a.set.HomeViews[idx+1:]...)
	delete(a.viewTabMenus, id)
	if a.set.ActiveHomeView == id {
		if len(a.set.HomeViews) > 0 {
			a.set.ActiveHomeView = a.set.HomeViews[0].ID
			a.cardSize = clampSizePreset(a.set.HomeViews[0].SizeMode)
		} else {
			a.set.ActiveHomeView = ""
		}
	}
	a.rz = nil
	a.viewEdit.open = false
	a.viewEdit.confirmDel = ""
	a.persistSettings()
}

// homeViewTabs draws the switchable view pills plus quick "+" action menu and
// "customize" modal trigger, reused seamlessly in the fused desktop top bar and compact header.
func (a *app) homeViewTabs(c *ui.Context, p palette, inTitleBar bool) {
	activeID := ""
	if v := a.activeHomeView(); v != nil {
		activeID = v.ID
	}
	tabH := float32(28)
	if !inTitleBar {
		tabH = 30
	}
	iconBtnSize := tabH

	renderTabsRow := func() {
		for _, v := range a.set.HomeViews {
			v := v
			active := v.ID == activeID
			title := homeViewTitle(v)
			tab := ui.ButtonBase(c.Key("hview:"+v.ID)).
				Height(tabH).
				Shrink(0).
				Padding(0, 10).
				Gap(6).
				Radius(radControl).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Cursor(ui.CursorPointer).
				Label(title)
			fg, weight := p.muted, 500
			if isMac() {
				bg, txtFg, bdr := macFace, macBlack, macBlack
				if active {
					bg, txtFg = macAccent, macWhite
				}
				tab = tab.Height(26).Background(bg).BorderWidth(1).BorderColor(bdr).Radius(0)
				if !active {
					tab = macBevel(tab, false)
				}
				fg = txtFg
				if active {
					weight = 650
				}
			} else if active {
				activeBG := p.card
				if p.dark {
					activeBG = ui.Hex("#26262A")
				}
				tab = tab.Background(activeBG).BorderWidth(1).BorderColor(p.border)
				if !p.dark {
					tab = tab.Shadow(0, 1, 2, 0, ui.RGBA(28, 25, 23, 0.05))
				}
				fg, weight = p.text, 600
			} else if tab.Hovered() {
				tab = tab.Background(p.hover)
				fg = p.text
			}
			tab.Children(func() {
				ui.Icon(c, icon(homeViewIcon(v))).FontSize(13).TextColor(fg)
				ui.Text(c, title).FontSize(12.5).FontWeight(weight).TextColor(fg).NoWrap()
			})
			if tab.Clicked() && !active {
				a.selectHomeView(v.ID)
			}
			open := a.viewTabMenuOpen(v.ID)
			ui.ContextMenuBase(c, tab, open).Popup(func(panel ui.Element) {
				paperPopoverPanel(p, panel, 168).Children(func() {
					if paperMenuRow(c, "pencil-line", nil, tr("编辑视图"), false, false).Clicked() {
						*open = false
						a.openEditHomeViewEditor(v.ID)
					}
					if paperMenuRow(c, "plus", nil, tr("新建视图"), false, false).Clicked() {
						*open = false
						a.openNewHomeViewEditor()
					}
					if !v.All {
						paperMenuDivider(c, p)
						if paperMenuRow(c, "trash-2", nil, tr("删除视图"), false, true).Clicked() {
							*open = false
							a.deleteHomeView(v.ID)
						}
					}
				})
			})
		}
	}

	ui.Row(c).AlignItems(ui.Center).Gap(6).MinWidth(0).Shrink(1).Children(func() {
		ui.ScrollHorizontal(c).Scrollbars(false).MinWidth(0).Shrink(1).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(renderTabsRow)
		})

		addOpen := a.homeAddMenuOpen || a.homeAddCtxOpen
		addBtn := ui.ButtonBase(c.Key("hview-add")).
			Size(iconBtnSize, iconBtnSize).
			Shrink(0).
			Radius(radControl).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Cursor(ui.CursorPointer).
			Label(tr("添加")).
			Tooltip(tr("新建视图或添加组件"))
		if isMac() {
			addBtn = macBevel(addBtn.Size(26, 26).Background(macFace), addOpen).Radius(0)
		} else if addOpen {
			addBtn = addBtn.Background(p.card).BorderWidth(1).BorderColor(p.accent)
		} else if addBtn.Hovered() {
			addBtn = addBtn.Background(p.hover).BorderWidth(1).BorderColor(p.hairline)
		}
		addBtn.Children(func() {
			fg := p.muted
			if addOpen {
				fg = p.accent
			} else if addBtn.Hovered() {
				fg = p.text
			}
			ui.Icon(c, icon("plus")).FontSize(14).TextColor(fg)
		})
		if addBtn.Clicked() {
			a.homeAddMenuOpen = !a.homeAddMenuOpen
		}
		ui.PopoverBase(c, addBtn, &a.homeAddMenuOpen, func(panel ui.Element) {
			paperPopoverPanel(p, panel, 208).Children(func() {
				a.renderHomeAddMenuRows(c, p, activeID, func() { a.homeAddMenuOpen = false })
			})
		})
		ui.ContextMenuBase(c, addBtn, &a.homeAddCtxOpen).Popup(func(panel ui.Element) {
			paperPopoverPanel(p, panel, 208).Children(func() {
				a.renderHomeAddMenuRows(c, p, activeID, func() { a.homeAddCtxOpen = false })
			})
		})

		editActive := a.viewEdit.open && !a.viewEdit.creating
		cfgBtn := ui.ButtonBase(c.Key("hview-edit")).
			Size(iconBtnSize, iconBtnSize).
			Shrink(0).
			Radius(radControl).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Cursor(ui.CursorPointer).
			Label(tr("管理组件")).
			Tooltip(tr("自定义当前视图组件"))
		if isMac() {
			cfgBtn = macBevel(cfgBtn.Size(26, 26).Background(macFace), editActive).Radius(0)
		} else if editActive {
			cfgBtn = cfgBtn.Background(p.card).BorderWidth(1).BorderColor(p.accent)
		} else if cfgBtn.Hovered() {
			cfgBtn = cfgBtn.Background(p.hover).BorderWidth(1).BorderColor(p.hairline)
		}
		if cfgBtn.Children(func() {
			fg := p.muted
			if editActive {
				fg = p.accent
			} else if cfgBtn.Hovered() {
				fg = p.text
			}
			ui.Icon(c, icon("pencil-line")).FontSize(13.5).TextColor(fg)
		}).Clicked() {
			if editActive {
				a.viewEdit.open = false
			} else {
				a.openEditHomeViewEditor(activeID)
			}
		}
	})
}

func (a *app) renderHomeAddMenuRows(c *ui.Context, p palette, activeID string, closeMenu func()) {
	if paperMenuRow(c, "", lucide.FolderPlus(), tr("新建视图"), false, false).Clicked() {
		closeMenu()
		a.openNewHomeViewEditor()
	}
	if paperMenuRow(c, "pencil-line", nil, tr("管理当前视图组件"), false, false).Clicked() {
		closeMenu()
		a.openEditHomeViewEditor(activeID)
	}
	paperMenuDivider(c, p)
	if paperMenuRow(c, "", lucide.FilePlus2(), tr("新建脚本组件"), false, false).Clicked() {
		closeMenu()
		a.newScript()
		a.router.Push("/edit/" + a.editorID)
	}
	if paperMenuRow(c, "file-spreadsheet", nil, tr("新建数据表"), false, false).Clicked() {
		closeMenu()
		a.newTable()
		a.router.Push("/edit/" + a.editorID)
	}
	if paperMenuRow(c, "upload", nil, tr("导入脚本 / .bar"), false, false).Clicked() {
		closeMenu()
		a.homeImportErr = ""
		a.homeImportOpen = true
	}
	paperMenuDivider(c, p)
	if paperMenuRow(c, "users", nil, tr("去社区市场"), false, false).Clicked() {
		closeMenu()
		a.router.Push("/community")
	}
}

func (a *app) homeViewEditorModal(c *ui.Context, compact bool) {
	if !a.viewEdit.open {
		return
	}
	p := pal(c)
	e := &a.viewEdit
	if e.selected == nil {
		e.selected = map[string]bool{}
	}
	isAll := false
	title := tr("新建视图")
	headIcon := viewIconNames[clampIndex(e.iconIdx, len(viewIconNames))]
	if !e.creating {
		if idx := a.homeViewIndexByID(e.viewID); idx >= 0 {
			v := a.set.HomeViews[idx]
			isAll = v.All
			title = tr("编辑视图") + " · " + homeViewTitle(v)
		}
	}

	modalPadX := float32(20)
	modalPadY := float32(16)
	if compact {
		modalPadX = 14
		modalPadY = 12
	}
	paperModal(c, &e.open, 680, 720, title, compact, func(_ ui.Element) {
		ui.Column(c).FillWidth().Shrink(1).MinHeight(0).Children(func() {
			// Fixed modal header
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Padding(modalPadY, modalPadX).Children(func() {
				ui.Icon(c, icon(headIcon)).FontSize(16).TextColor(p.accent).Shrink(0)
				ui.Text(c, title).FontSize(fsHeading).FontWeight(650).TextColor(p.text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				if toolbarIconBtn(c, "hv-modal-close", "x", tr("取消"), false, false).Clicked() {
					e.open = false
					e.confirmDel = ""
				}
			})
			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)

			// Scrollable body
			scroll := ui.Scroll(c.Key("hv-modal-scroll")).Grow(1).Shrink(1).MinHeight(0).FillWidth()
			if isMobile() {
				scroll = scroll.Scrollbars(false)
			}
			scroll.Children(func() {
				ui.Column(c).FillWidth().Padding(modalPadY, modalPadX).Gap(12).Children(func() {
					if isAll {
						hint(c, tr("内置默认视图「总览」显示所有开启「显示在首页」的组件，可直接勾选调整。"))
					}

					ui.Row(c).AlignItems(ui.End).Gap(16).Wrap().Children(func() {
						ui.Column(c).Gap(6).Grow(1).MinWidth(200).Children(func() {
							label(c, tr("视图名称"))
							textInput(c.Key("hv-name-in"), &e.name, tr("例如：网络排查、工作台")).FillWidth()
						})
						ui.Column(c).Gap(6).Children(func() {
							label(c, tr("视图图标"))
							ui.Row(c).AlignItems(ui.Center).Gap(4).Wrap().Children(func() {
								for i, icName := range viewIconNames {
									i, icName := i, icName
									active := e.iconIdx == i
									b := ui.ButtonBase(c.Key("hv-ic:"+icName)).
										Size(30, 30).
										Radius(radControl).
										AlignItems(ui.Center).
										Justify(ui.Center).
										Cursor(ui.CursorPointer).
										Label(icName)
									fg := p.muted
									if active {
										b = b.Background(p.card).BorderWidth(1).BorderColor(p.accent)
										fg = p.accent
									} else if b.Hovered() {
										b = b.Background(p.hover)
										fg = p.text
									} else {
										b = b.Background(p.chip)
									}
									if b.Children(func() {
										ui.Icon(c, icon(icName)).FontSize(14).TextColor(fg)
									}).Clicked() {
										e.iconIdx = i
									}
								}
							})
						})
					})

					ui.Box(c).Height(1).FillWidth().Background(p.hairline)

					allScripts := a.store.Scripts()
					var supported []store.Script
					selectedCount := 0
					for _, sc := range allScripts {
						if a.supported(sc) {
							supported = append(supported, sc)
							if e.selected[sc.ID] {
								selectedCount++
							}
						}
					}

					if compact {
						ui.Column(c).FillWidth().Gap(8).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
								ui.Text(c, fmt.Sprintf(tr("包含组件（已选 %d 个）"), selectedCount)).
									FontSize(fsSmall).FontWeight(600).FontFeatures("tnum").TextColor(p.muted)
								ui.Spacer(c)
								if btn(c, tr("全选")).Clicked() {
									for _, sc := range supported {
										e.selected[sc.ID] = true
									}
								}
								if btn(c, tr("清空")).Clicked() {
									e.selected = map[string]bool{}
								}
							})
							textInput(c.Key("hv-search-in"), &e.search, tr("筛选组件名称或 ID")).FillWidth()
						})
					} else {
						ui.Row(c).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
							ui.Text(c, fmt.Sprintf(tr("包含组件（已选 %d 个）"), selectedCount)).
								FontSize(fsSmall).FontWeight(600).FontFeatures("tnum").TextColor(p.muted)
							ui.Spacer(c)
							textInput(c.Key("hv-search-in"), &e.search, tr("筛选组件名称或 ID")).Width(190)
							if btn(c, tr("全选")).Clicked() {
								for _, sc := range supported {
									e.selected[sc.ID] = true
								}
							}
							if btn(c, tr("清空")).Clicked() {
								e.selected = map[string]bool{}
							}
						})
					}

					q := strings.ToLower(strings.TrimSpace(e.search))
					var filtered []store.Script
					for _, sc := range supported {
						disp := a.scriptDisplayName(sc)
						if q != "" {
							hay := strings.ToLower(sc.ID + " " + sc.Name + " " + disp)
							if !strings.Contains(hay, q) {
								continue
							}
						}
						filtered = append(filtered, sc)
					}

					cols := 2
					if compact {
						cols = 1
					}
					checkSVG := barui.DefaultIcon("check")
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						for i := 0; i < len(filtered); i += cols {
							i := i
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Stretch).Children(func() {
								for j := 0; j < cols; j++ {
									if i+j >= len(filtered) {
										ui.Box(c).Grow(1).MinWidth(0)
										continue
									}
									sc := filtered[i+j]
									disp := a.scriptDisplayName(sc)
									checked := e.selected[sc.ID]
									icName := "chart-line"
									if sc.IsBar() {
										if sp, err := a.barSpecOf(sc); err == nil {
											icName = barIconName(sp.Icon)
										}
									} else if sc.IsTable() {
										icName = "file-spreadsheet"
									} else if meta, err := a.metaOf(sc); err == nil && meta.Icon != "" {
										icName = meta.Icon
									}
									item := ui.ButtonBase(c.Key("hv-pick:"+sc.ID)).
										Grow(1).
										MinWidth(0).
										Height(38).
										Padding(0, 10).
										Gap(8).
										Radius(radControl + 1).
										AlignItems(ui.Center).
										Cursor(ui.CursorPointer).
										Label(disp)
									fg, icCol := p.text, p.muted
									if checked {
										item = item.Background(p.accentSoft).BorderWidth(1).BorderColor(p.accent)
										icCol = p.accent
									} else if item.Hovered() {
										item = item.Background(p.hover).BorderWidth(1).BorderColor(p.border)
									} else {
										item = item.Background(p.card).BorderWidth(1).BorderColor(p.hairline)
										fg = p.muted
									}
									if item.Children(func() {
										ui.Icon(c, icon(icName)).FontSize(14).TextColor(icCol).Shrink(0)
										ui.Text(c, disp).FontSize(12.5).FontWeight(550).TextColor(fg).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
										if sc.IsBar() {
											ui.Text(c, "BAR").FontSize(10).FontWeight(600).TextColor(p.faint).NoWrap()
										} else if sc.IsTable() {
											ui.Text(c, tr("数据表")).FontSize(10).FontWeight(600).TextColor(p.faint).NoWrap()
										}
										if checked {
											ui.Box(c).Size(16, 16).Radius(8).Background(p.accent).Center().Shrink(0).Children(func() {
												if checkSVG != nil {
													ui.Icon(c, checkSVG).FontSize(10.5).TextColor(ui.Hex("#FFFFFF"))
												}
											})
										} else {
											ui.Box(c).Size(16, 16).Radius(8).BorderWidth(1).BorderColor(p.border).Shrink(0)
										}
									}).Clicked() {
										e.selected[sc.ID] = !checked
									}
								}
							})
						}
					})

					if e.note != "" {
						ui.Text(c, e.note).FontSize(fsSmall).TextColor(p.up)
					}
				})
			})

			// Fixed modal footer
			ui.Box(c).Height(1).FillWidth().Shrink(0).Background(p.hairline)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(12, modalPadX).Children(func() {
				if !e.creating && !isAll {
					delLbl := tr("删除视图")
					if e.confirmDel == e.viewID {
						delLbl = tr("确认删除")
					}
					if btn(c, delLbl).Clicked() {
						if e.confirmDel == e.viewID {
							a.deleteHomeView(e.viewID)
							return
						}
						e.confirmDel = e.viewID
					}
				}
				ui.Spacer(c)
				if paperOutlineBtn(c, tr("取消"), false).Clicked() {
					e.open = false
					e.confirmDel = ""
				}
				if paperOutlineBtn(c, tr("保存视图"), true).Clicked() {
					a.saveHomeViewEditor()
				}
			})
		})
	})
}

func (a *app) scriptDisplayName(sc store.Script) string {
	if sc.Name != "" {
		return trMeta(sc.Name)
	}
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil && sp.Title != "" {
			return trMeta(sp.Title)
		}
	} else if meta, err := a.metaOf(sc); err == nil && meta.Name != "" {
		return trMeta(meta.Name)
	}
	return sc.ID
}

// engineMetaCountString formats a quiet tabular-numeral widget count summary.
func formatWidgetCount(n int) string {
	return fmt.Sprintf(tr("%d 个组件"), n)
}

// syncScriptToActiveCustomView adds id to the currently selected custom view
// when a newly created or imported component is marked to show on Home.
func (a *app) syncScriptToActiveCustomView(id string) {
	if id == "" {
		return
	}
	idx := a.activeHomeViewIndex()
	if idx < 0 || a.set.HomeViews[idx].All {
		return
	}
	v := &a.set.HomeViews[idx]
	if slices.Contains(v.Scripts, id) {
		return
	}
	v.Scripts = append(v.Scripts, id)
	a.persistSettings()
}

// toggleScriptHome toggles Overview home visibility from component workspaces and
// keeps custom active views consistent when turning visibility on.
func (a *app) toggleScriptHome(sc store.Script) {
	sc.Home = !sc.Home
	if err := a.store.SaveScript(sc); err != nil {
		a.pushToast(tr("保存失败：")+err.Error(), "", "error", "", nil)
		return
	}
	if sc.Home {
		a.syncScriptToActiveCustomView(sc.ID)
		a.pushToast(tr("已添加到首页"), "", "success", "", nil)
		return
	}
	a.pushToast(tr("已从首页移除"), "", "success", "", nil)
}

func removeIDFromSlice(list []string, id string) ([]string, bool) {
	if len(list) == 0 {
		return list, false
	}
	out := list[:0:0]
	changed := false
	for _, x := range list {
		if x == id {
			changed = true
			continue
		}
		out = append(out, x)
	}
	if !changed {
		return list, false
	}
	return out, true
}

// cleanupDeletedScript purges all Home view references, layout overrides, and
// transient UI caches belonging to a deleted script or .bar component.
func (a *app) cleanupDeletedScript(id string) {
	if id == "" {
		return
	}
	settingsChanged := false
	for i := range a.set.HomeViews {
		v := &a.set.HomeViews[i]
		if next, ok := removeIDFromSlice(v.Scripts, id); ok {
			v.Scripts = next
			settingsChanged = true
		}
		if next, ok := removeIDFromSlice(v.Order, id); ok {
			v.Order = next
			settingsChanged = true
		}
		for _, boxes := range v.SizeBoxes {
			if _, ok := boxes[id]; ok {
				delete(boxes, id)
				settingsChanged = true
			}
		}
	}
	if next, ok := removeIDFromSlice(a.set.CardOrder, id); ok {
		a.set.CardOrder = next
		settingsChanged = true
	}
	if _, ok := a.set.CardBoxes[id]; ok {
		delete(a.set.CardBoxes, id)
		settingsChanged = true
	}
	if _, ok := a.set.CardSizes[id]; ok {
		delete(a.set.CardSizes, id)
		settingsChanged = true
	}
	if _, ok := a.set.LegendHidden[id]; ok {
		delete(a.set.LegendHidden, id)
		settingsChanged = true
	}
	if next, ok := removeIDFromSlice(a.set.MenuBar, id); ok {
		a.set.MenuBar = next
		settingsChanged = true
	}
	if _, ok := a.set.BarPlacements[id]; ok {
		delete(a.set.BarPlacements, id)
		settingsChanged = true
	}
	if settingsChanged && a.store != nil {
		a.persistSettings()
	}

	if a.homePreviewID == id {
		a.homePreviewID = ""
	}
	if a.sheetScriptID == id {
		a.sheetScriptID = ""
		a.sheetOpen = false
	}
	if a.barOverlayID == id {
		a.barOverlayID = ""
	}
	if a.confirmDelete == id {
		a.confirmDelete = ""
	}
	if a.confirmReset == id {
		a.confirmReset = ""
	}
	delete(a.cardMenus, id)
	delete(a.cardMenus, "more:"+id)
	delete(a.styles, id)
	delete(a.fullModes, id)
	delete(a.dims, id)
	delete(a.sels, id)
	delete(a.sels, "full:"+id)
	delete(a.pinnedSels, id)
	delete(a.hiddenSeries, id)
	delete(a.checkOverrides, id)
	delete(a.carouselIdx, id)
	delete(a.pagerDragX, id)
	delete(a.pagerDragSwiped, id)
	for k := range a.shown {
		if k == id || strings.HasPrefix(k, id+"|") {
			delete(a.shown, k)
		}
	}
	clearScriptTicks(id)
}
