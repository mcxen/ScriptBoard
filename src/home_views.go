package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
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
		}
		a.set.SetViewLayout(ov)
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
		a.commitSurfaceSettings(a.set)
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
	a.bump()
}

// switchSizePreset switches the active view between S/M/L sub-views while
// preserving independent per-component CardBox sizes for each preset.
func (a *app) switchSizePreset(mode int) {
	mode = clampSizePreset(mode)
	a.cardSize = mode
	if idx := a.activeHomeViewIndex(); idx >= 0 {
		a.set.HomeViews = slices.Clone(a.set.HomeViews)
		a.set.HomeViews[idx].SizeMode = mode
	}
	a.rz = nil
	a.persistSettings()
	a.bump()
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
	layout := a.set.ViewLayout(*v)
	seen := make(map[string]bool, len(layout.Scripts))
	out := make([]store.Script, 0, len(layout.Scripts))
	for _, id := range layout.Scripts {
		if seen[id] {
			continue
		}
		sc, ok := a.store.Script(id)
		if !ok || !a.componentConfig(sc).Enabled || !a.supportsCard(sc) {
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
	a.bump()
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
	v := a.set.ViewLayout(a.set.HomeViews[idx])
	sel := map[string]bool{}
	if v.All {
		for _, sc := range a.store.Scripts() {
			if a.componentConfig(sc).Home.Visible && a.supportsCard(sc) {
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
	a.bump()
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
			if a.supportsCard(sc) && e.selected[sc.ID] {
				a.prepareHomeConfig(&a.set, sc)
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
		a.set.SetViewLayout(v)
		a.set.ActiveHomeView = id
		a.cardSize = 1
		a.rz = nil
		a.persistSettings()
		e.open = false
		a.bump()
		return
	}

	idx := a.homeViewIndexByID(e.viewID)
	if idx < 0 {
		e.open = false
		a.bump()
		return
	}
	v := a.set.ViewLayout(a.set.HomeViews[idx])
	v.Name = name
	v.Icon = icName
	if v.All {
		for _, sc := range all {
			if !a.supportsCard(sc) {
				continue
			}
			want := e.selected[sc.ID]
			if a.componentConfig(sc).Home.Visible != want {
				a.prepareHomeConfig(&a.set, sc)
				a.set.UpdateComponent(sc, func(c *store.ComponentConfig) { c.Home.Visible = want })
			}
		}
		a.set.SetViewLayout(v)
		a.persistSettings()
		e.open = false
		a.bump()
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
		if a.supportsCard(sc) && e.selected[sc.ID] && !added[sc.ID] {
			a.prepareHomeConfig(&a.set, sc)
			added[sc.ID] = true
			next = append(next, sc.ID)
		}
	}
	v.Scripts = next
	a.set.SetViewLayout(v)
	a.persistSettings()
	e.open = false
	a.bump()
}

func (a *app) deleteHomeView(id string) {
	idx := a.homeViewIndexByID(id)
	if idx < 0 || a.set.HomeViews[idx].All {
		return
	}
	a.set.RemoveViewLayout(id)
	a.set.HomeViews = slices.Delete(slices.Clone(a.set.HomeViews), idx, idx+1)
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
func (a *app) homeViewTabs(p palette, inTitleBar bool) {
	tabH := float32(28)
	if !inTitleBar {
		tabH = 30
	}
	iconBtnSize := tabH

	ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Shrink(1)).Children(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.MinWidth(0), s.Shrink(1)).Scrollbars(false).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.For(func() []string {
					ids := make([]string, 0, len(a.set.HomeViews))
					for _, v := range a.set.HomeViews {
						ids = append(ids, v.ID)
					}
					return ids
				}, func(id string) string { return id }, func(id string) {
					a.homeViewTab(id, tabH)
				})
			})
		})

		a.homeAddMenuButton(iconBtnSize, tabH)
		ui.Dynamic(func() {
			a.trackUI()
			a.homeCustomizeButton(iconBtnSize, tabH)
		})
	})
}

// homeViewTab mounts each view tab in a keyed ui.For row so its ContextMenuBase
// popup owner survives a.bump() refreshes; the tab look stays reactive inside.
func (a *app) homeViewTab(id string, tabH float32) {
	p := pal()
	slot := ui.Row().Style(s.Align(s.Center), s.Shrink(0))
	slot.Children(func() {
		ui.Dynamic(func() {
			a.trackUI()
			vIdx := -1
			for i, v := range a.set.HomeViews {
				if v.ID == id {
					vIdx = i
					break
				}
			}
			if vIdx < 0 {
				return
			}
			v := a.set.HomeViews[vIdx]
			active := false
			if cur := a.activeHomeView(); cur != nil {
				active = v.ID == cur.ID
			}
			title := homeViewTitle(v)
			fg, weight := p.muted, s.Weight(500)
			var tab ui.Element
			if isMac() {
				bg, txtFg := macFace, macBlack
				if active {
					bg, txtFg = macAccent, macWhite
					weight = s.Weight(650)
				}
				fg = txtFg
				tab = ui.ButtonBase().Key("hview:"+v.ID).
					Style(
						s.Height(26), s.NoShrink(true), s.Padding(0, 10), s.Gap(6),
						s.Radius(0), s.Background(bg), s.BorderWidth(1), s.BorderColor(macBlack),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					).Label(title)
				if !active {
					tab = macBevel(tab, false)
				}
			} else {
				attrs := []s.Attr{
					s.Height(tabH), s.NoShrink(true), s.Padding(0, 10), s.Gap(6),
					s.Radius(radControl), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				}
				if active {
					activeBG := p.card
					if p.dark {
						activeBG = s.Hex("#26262A")
					}
					attrs = append(attrs, s.Background(activeBG), s.BorderWidth(1), s.BorderColor(p.border))
					if !p.dark {
						attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(28, 25, 23, 0.05)}))
					}
					fg, weight = p.text, s.Weight(600)
				} else {
					attrs = append(attrs, s.Hover(s.Background(p.hover)))
				}
				tab = ui.ButtonBase().Key("hview:" + v.ID).Style(attrs...).Label(title)
			}
			tab.Children(func() {
				ui.Icon(icon(homeViewIcon(v))).Style(s.FontSize(13), s.TextColor(fg))
				ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(weight), s.TextColor(fg), s.NoWrap(true))
			})
			if !active {
				tab.OnClick(func() {
					a.selectHomeView(v.ID)
				})
			}
		})
	})
	open := a.viewTabMenuOpen(id)
	openSig := a.contextMenuSignal("home-view-tab:"+id, open)
	ui.ContextMenuBase(slot, openSig).Popup(func(panel ui.Element) {
		paperPopoverPanel(p, panel, 168).Children(func() {
			ui.Dynamic(func() {
				a.trackUI()
				var v *store.HomeView
				for i := range a.set.HomeViews {
					if a.set.HomeViews[i].ID == id {
						v = &a.set.HomeViews[i]
						break
					}
				}
				if v == nil {
					return
				}
				paperMenuRow("pencil-line", nil, tr("编辑视图"), false, false).OnClick(func() {
					openSig.Set(false)
					a.openEditHomeViewEditor(id)
				})
				paperMenuRow("plus", nil, tr("新建视图"), false, false).OnClick(func() {
					openSig.Set(false)
					a.openNewHomeViewEditor()
				})
				if !v.All {
					paperMenuDivider(p)
					paperMenuRow("trash-2", nil, tr("删除视图"), false, true).OnClick(func() {
						openSig.Set(false)
						a.deleteHomeView(id)
					})
				}
			})
		})
	})
}

func (a *app) homeAddMenuButton(iconBtnSize, tabH float32) {
	p := pal()
	menuOpenSig := ui.NewSignal(a.homeAddMenuOpen)
	ctxOpenSig := a.contextMenuSignal("home-add-ctx", &a.homeAddCtxOpen)
	ui.Watch(menuOpenSig.Get, func(cur, prev bool) {
		if cur != prev {
			a.homeAddMenuOpen = cur
			if cur && ctxOpenSig.Peek() {
				ctxOpenSig.Set(false)
			}
		}
	})
	ui.Watch(ctxOpenSig.Get, func(cur, prev bool) {
		if cur && menuOpenSig.Peek() {
			menuOpenSig.Set(false)
		}
	})
	ui.Watch(a.ensureRev().Get, func(_, _ uint64) {
		if a.homeAddMenuOpen != menuOpenSig.Peek() {
			menuOpenSig.Set(a.homeAddMenuOpen)
		}
	})

	// Mount the button inside a keyed ui.For row so its popover/context-menu
	// popup owners are not rebuilt when a.bump() refreshes the surrounding bar.
	ui.For(func() []string { return []string{"hview-add"} }, func(k string) string { return k }, func(_ string) {
		addBtn := ui.ButtonBase().Key("hview-add").Label(tr("添加")).Tooltip(tr("新建视图或添加组件"))
		addBtn.Style(s.Dynamic(func() s.Attr {
			active := menuOpenSig.Get() || ctxOpenSig.Get()
			if isMac() {
				bg := macFace
				if active {
					bg = macWhite
				}
				shadowCol1, shadowCol2 := macWhite, macShade
				if active {
					shadowCol1, shadowCol2 = macShade, macWhite
				}
				return s.Of(
					s.Width(26), s.Height(26), s.NoShrink(true), s.Radius(0),
					s.Background(bg), s.BorderWidth(1), s.BorderColor(macBlack),
					s.Shadow(
						s.BoxShadow{X: 1, Y: 1, Inset: true, Color: shadowCol1},
						s.BoxShadow{X: -1, Y: -1, Inset: true, Color: shadowCol2},
					),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				)
			}
			if active {
				return s.Of(
					s.Width(iconBtnSize), s.Height(iconBtnSize), s.NoShrink(true),
					s.Radius(radControl), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.accent),
				)
			}
			return s.Of(
				s.Width(iconBtnSize), s.Height(iconBtnSize), s.NoShrink(true),
				s.Radius(radControl), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Of(s.Background(p.hover), s.BorderWidth(1), s.BorderColor(p.hairline))),
			)
		}))
		addBtn.Children(func() {
			ui.Dynamic(func() {
				col := p.muted
				if menuOpenSig.Get() || ctxOpenSig.Get() {
					col = p.accent
				}
				ui.Icon(icon("plus")).Style(s.FontSize(14), s.TextColor(col))
			})
		})
		addBtn.OnClick(func() {
			next := !menuOpenSig.Peek()
			menuOpenSig.Set(next)
			a.homeAddMenuOpen = next
			if next {
				ctxOpenSig.Set(false)
			}
			a.bump()
		})
		ui.PopoverBase(addBtn, menuOpenSig, func(panel ui.Element) {
			paperPopoverPanel(pal(), panel, 208).Children(func() {
				ui.Dynamic(func() {
					a.trackUI()
					activeID := ""
					if v := a.activeHomeView(); v != nil {
						activeID = v.ID
					}
					a.renderHomeAddMenuRows(pal(), activeID, func() {
						menuOpenSig.Set(false)
						a.bump()
					})
				})
			})
		})
		ui.ContextMenuBase(addBtn, ctxOpenSig).Popup(func(panel ui.Element) {
			paperPopoverPanel(pal(), panel, 208).Children(func() {
				ui.Dynamic(func() {
					a.trackUI()
					activeID := ""
					if v := a.activeHomeView(); v != nil {
						activeID = v.ID
					}
					a.renderHomeAddMenuRows(pal(), activeID, func() {
						ctxOpenSig.Set(false)
						a.bump()
					})
				})
			})
		})
	})
}

func (a *app) homeCustomizeButton(iconBtnSize, tabH float32) {
	p := pal()
	editActive := a.viewEdit.open && !a.viewEdit.creating
	iconBtnSize = max(iconBtnSize, 26)
	if tabH > iconBtnSize {
		iconBtnSize = tabH
	}
	var cfgBtn ui.Element
	if isMac() {
		cfgBtn = macBevel(ui.ButtonBase().Key("hview-edit").
			Style(
				s.Width(26), s.Height(26), s.NoShrink(true), s.Radius(0),
				s.Background(macFace), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			).Label(tr("管理组件")).Tooltip(tr("自定义当前视图组件")), editActive)
	} else {
		cfgAttrs := []s.Attr{
			s.Width(iconBtnSize), s.Height(iconBtnSize), s.NoShrink(true),
			s.Radius(radControl), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		}
		if editActive {
			cfgAttrs = append(cfgAttrs, s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.accent))
		} else {
			cfgAttrs = append(cfgAttrs, s.Hover(s.Of(s.Background(p.hover), s.BorderWidth(1), s.BorderColor(p.hairline))))
		}
		cfgBtn = ui.ButtonBase().Key("hview-edit").Style(cfgAttrs...).Label(tr("管理组件")).Tooltip(tr("自定义当前视图组件"))
	}
	cfgBtn.Children(func() {
		fg := p.muted
		if editActive {
			fg = p.accent
		}
		ui.Icon(icon("pencil-line")).Style(s.FontSize(13.5), s.TextColor(fg))
	}).OnClick(func() {
		if editActive {
			a.viewEdit.open = false
			a.bump()
		} else {
			activeID := ""
			if v := a.activeHomeView(); v != nil {
				activeID = v.ID
			}
			a.openEditHomeViewEditor(activeID)
		}
	})
}

func (a *app) renderHomeAddMenuRows(p palette, activeID string, closeMenu func()) {
	paperMenuRow("", lucideFolderPlus(), tr("新建视图"), false, false).OnClick(func() {
		closeMenu()
		a.openNewHomeViewEditor()
	})
	paperMenuRow("pencil-line", nil, tr("管理当前视图组件"), false, false).OnClick(func() {
		closeMenu()
		a.openEditHomeViewEditor(activeID)
	})
	paperMenuDivider(p)
	paperMenuRow("", lucideFilePlus2(), tr("新建 SBA 组件"), false, false).OnClick(func() {
		closeMenu()
		a.newSBADraft()
		a.bump()
		a.router.Push("/edit/" + a.editorID)
	})
	paperMenuRow("file-spreadsheet", nil, tr("新建数据表"), false, false).OnClick(func() {
		closeMenu()
		a.newTable()
		a.bump()
		a.router.Push("/edit/" + a.editorID)
	})
	paperMenuRow("upload", nil, tr("导入脚本 / .bar"), false, false).OnClick(func() {
		closeMenu()
		a.homeImportErr = ""
		a.homeImportOpen = true
		a.bump()
	})
	paperMenuDivider(p)
	paperMenuRow("users", nil, tr("去社区市场"), false, false).OnClick(func() {
		closeMenu()
		a.router.Push("/community")
	})
}

func (a *app) homeViewEditorModal(compact bool) {
	if !a.viewEdit.open {
		return
	}
	p := pal()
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
	paperModal(&e.open, func() {
		e.confirmDel = ""
		a.bump()
	}, 680, 720, title, compact, func(_ ui.Element) {
		searchSig := ui.NewSignal(e.search)
		ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
			// Fixed modal header
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(modalPadY, modalPadX)).Children(func() {
				ui.Icon(icon(headIcon)).Style(s.FontSize(16), s.TextColor(p.accent), s.NoShrink(true))
				ui.Text(title).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				toolbarIconBtn("hv-modal-close", "x", tr("取消"), false, false).OnClick(func() {
					e.open = false
					e.confirmDel = ""
					a.bump()
				})
			})
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))

			// Scrollable body
			scroll := ui.ScrollView().Key("hv-modal-scroll").TrackScroll(a.scrollState("modal:homeview:"+e.viewID)).Style(s.Grow(1), s.Shrink(1), s.MinHeight(0), s.Width(s.Fill))
			if isMobile() {
				scroll = scroll.Scrollbars(false)
			}
			scroll.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(modalPadY, modalPadX), s.Gap(12)).Children(func() {
					if isAll {
						hint(tr("内置默认视图「总览」显示所有开启「显示在首页」的组件，可直接勾选调整。"))
					}

					ui.Row().Style(s.Align(s.End), s.Gap(16), s.Wrap(true)).Children(func() {
						ui.Column().Style(s.Gap(6), s.Grow(1), s.MinWidth(200)).Children(func() {
							label(tr("视图名称"))
							textInput(&e.name, tr("例如：网络排查、工作台")).Key("hv-name").Style(s.Width(s.Fill))
						})
						ui.Column().Style(s.Gap(6)).Children(func() {
							label(tr("视图图标"))
							ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
								for i, icName := range viewIconNames {
									i, icName := i, icName
									active := e.iconIdx == i
									fg := p.muted
									bAttrs := []s.Attr{
										s.Width(30), s.Height(30), s.Radius(radControl),
										s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
									}
									if active {
										bAttrs = append(bAttrs, s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.accent))
										fg = p.accent
									} else {
										bAttrs = append(bAttrs, s.Background(p.chip), s.Hover(s.Background(p.hover)))
									}
									ui.ButtonBase().Key("hv-ic:" + icName).Style(bAttrs...).Label(icName).Children(func() {
										ui.Icon(icon(icName)).Style(s.FontSize(14), s.TextColor(fg))
									}).OnClick(func() {
										e.iconIdx = i
										a.bump()
									})
								}
							})
						})
					})

					ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.hairline))

					allScripts := a.store.Scripts()
					var supported []store.Script
					selectedCount := 0
					for _, sc := range allScripts {
						if a.supportsCard(sc) {
							supported = append(supported, sc)
							if e.selected[sc.ID] {
								selectedCount++
							}
						}
					}

					searchInput := func(w s.Length) {
						ui.TextInput(searchSig).Placeholder(tr("筛选组件名称或 ID")).OnChange(func() {
							e.search = searchSig.Peek()
						}).Key("hv-search").Style(s.Width(w))
					}

					if compact {
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text(fmt.Sprintf(tr("包含组件（已选 %d 个）"), selectedCount)).
									Style(s.FontSize(fsSmall), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(p.muted))
								ui.Spacer()
								btn(tr("全选")).OnClick(func() {
									for _, sc := range supported {
										e.selected[sc.ID] = true
									}
									a.bump()
								})
								btn(tr("清空")).OnClick(func() {
									e.selected = map[string]bool{}
									a.bump()
								})
							})
							searchInput(s.Fill)
						})
					} else {
						ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							ui.Text(fmt.Sprintf(tr("包含组件（已选 %d 个）"), selectedCount)).
								Style(s.FontSize(fsSmall), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(p.muted))
							ui.Spacer()
							searchInput(s.Px(190))
							btn(tr("全选")).OnClick(func() {
								for _, sc := range supported {
									e.selected[sc.ID] = true
								}
								a.bump()
							})
							btn(tr("清空")).OnClick(func() {
								e.selected = map[string]bool{}
								a.bump()
							})
						})
					}

					cols := 2
					if compact {
						cols = 1
					}
					checkSVG := barui.DefaultIcon("check")
					ui.Dynamic(func() {
						q := strings.ToLower(strings.TrimSpace(searchSig.Get()))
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
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							for i := 0; i < len(filtered); i += cols {
								i := i
								ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Stretch)).Children(func() {
									for j := 0; j < cols; j++ {
										if i+j >= len(filtered) {
											ui.Box().Style(s.Grow(1), s.MinWidth(0))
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
										fg, icCol := p.muted, p.muted
										itemAttrs := []s.Attr{
											s.Grow(1), s.MinWidth(0), s.Height(38), s.Padding(0, 10), s.Gap(8),
											s.Radius(radControl + 1), s.Align(s.Center), s.Cursor(s.CursorPointer),
										}
										if checked {
											itemAttrs = append(itemAttrs, s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accent))
											fg, icCol = p.text, p.accent
										} else {
											itemAttrs = append(itemAttrs,
												s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.hairline),
												s.Hover(s.Of(s.Background(p.hover), s.BorderColor(p.border))),
											)
										}
										ui.ButtonBase().Key("hv-pick:" + sc.ID).Style(itemAttrs...).Label(disp).Children(func() {
											ui.Icon(icon(icName)).Style(s.FontSize(14), s.TextColor(icCol), s.NoShrink(true))
											ui.Text(disp).Style(s.FontSize(12.5), s.FontWeight(550), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
											if sc.IsBar() {
												ui.Text("BAR").Style(s.FontSize(10), s.FontWeight(600), s.TextColor(p.faint), s.NoWrap(true))
											} else if sc.IsTable() {
												ui.Text(tr("数据表")).Style(s.FontSize(10), s.FontWeight(600), s.TextColor(p.faint), s.NoWrap(true))
											}
											if checked {
												ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.Background(p.accent), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
													if checkSVG != nil {
														ui.Icon(checkSVG).Style(s.FontSize(10.5), s.TextColor(s.Hex("#FFFFFF")))
													}
												})
											} else {
												ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.BorderWidth(1), s.BorderColor(p.border), s.NoShrink(true))
											}
										}).OnClick(func() {
											e.selected[sc.ID] = !checked
											a.bump()
										})
									}
								})
							}
						})
					})

					if e.note != "" {
						ui.Text(e.note).Style(s.FontSize(fsSmall), s.TextColor(p.up))
					}
				})
			})

			// Fixed modal footer
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(p.hairline))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(12, modalPadX)).Children(func() {
				if !e.creating && !isAll {
					delLbl := tr("删除视图")
					if e.confirmDel == e.viewID {
						delLbl = tr("确认删除")
					}
					btn(delLbl).OnClick(func() {
						if e.confirmDel == e.viewID {
							a.deleteHomeView(e.viewID)
							return
						}
						e.confirmDel = e.viewID
						a.bump()
					})
				}
				ui.Spacer()
				paperOutlineBtn(tr("取消"), false).OnClick(func() {
					e.open = false
					e.confirmDel = ""
					a.bump()
				})
				paperOutlineBtn(tr("保存视图"), true).OnClick(func() {
					a.saveHomeViewEditor()
					a.bump()
				})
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
	a.setComponentHomeView(a.configScript(id), a.set.HomeViews[idx].ID, true)
}

// A component can be installed after the current layout was loaded. Preserve
// its stored settings when first editing it instead of creating an unknown-ID
// placeholder, which would lose source-specific choices such as a .bar tray.
func (a *app) prepareHomeConfig(next *store.Settings, sc store.Script) {
	if _, ok := next.Components[sc.ID]; !ok {
		base := a.componentConfig(sc)
		next.UpdateComponent(sc, func(c *store.ComponentConfig) { *c = base })
	}
}

// setComponentHomeView changes one membership without overwriting other
// views, saved preset sizes, or a disabled component's surface preferences.
func (a *app) setComponentHomeView(sc store.Script, viewID string, on bool) {
	idx := a.homeViewIndexByID(viewID)
	if sc.ID == "" || idx < 0 || a.set.HomeViews[idx].All || (on && !a.supportsCard(sc)) {
		return
	}
	current := a.componentConfig(sc)
	if (current.Home.Views[viewID].Position > 0) == on {
		return
	}
	position := 0
	if on {
		for _, c := range a.set.Components {
			position = max(position, c.Home.Views[viewID].Position)
		}
		position++
	}
	next := a.set
	a.prepareHomeConfig(&next, sc)
	next.UpdateComponent(sc, func(c *store.ComponentConfig) {
		if c.Home.Views == nil {
			c.Home.Views = map[string]store.HomeViewPlacement{}
		}
		entry := c.Home.Views[viewID]
		entry.Position = position
		if entry.Position == 0 && entry.Order == 0 && len(entry.Boxes) == 0 {
			delete(c.Home.Views, viewID)
		} else {
			c.Home.Views[viewID] = entry
		}
	})
	if a.commitSurfaceSettings(next) {
		a.bump()
	}
}

func (a *app) toggleScriptHome(sc store.Script) {
	if current, exists := a.store.Script(sc.ID); exists {
		sc = current
	} else {
		return
	}
	on := !a.componentConfig(sc).Home.Visible
	if on && !a.supportsCard(sc) {
		return
	}
	a.setComponentHome(sc, on)
	if a.componentConfig(sc).Home.Visible != on {
		return
	}
	if on {
		a.pushToast(tr("已添加到总览"), "", "success", "", nil)
		return
	}
	a.pushToast(tr("已从总览移除"), "", "success", "", nil)
}

// cleanupDeletedScript purges all Home view references, layout overrides, and
// transient UI caches belonging to a deleted script or .bar component.
func (a *app) cleanupDeletedScript(id string) {
	if id == "" {
		return
	}
	a.set.RemoveComponent(id)
	a.boardStatus.dataMu.Lock()
	delete(a.boardStatus.data, id)
	a.boardStatus.dataMu.Unlock()
	a.closeDetailWindow(id)
	a.closeDesktopWidget(id)
	a.cancelComponentParam(id)
	delete(a.barInputDrafts, id)
	delete(a.pausedBarTitles, id)
	for key := range a.inputDrafts {
		if strings.HasPrefix(key, "bar:"+id+":") || strings.HasPrefix(key, "var:"+id+":") {
			delete(a.inputDrafts, key)
		}
	}
	delete(a.metas, id)
	delete(a.live.seen, id)
	delete(a.live.at, id)
	delete(a.refreshing, id)
	delete(a.refreshStates, id)
	for key := range a.runs {
		if key == id || strings.HasPrefix(key, id+"|") {
			delete(a.runs, key)
		}
	}
	if a.homePreviewID == id {
		a.homePreviewID = ""
	}
	if a.sheetScriptID == id {
		a.sheetScriptID = ""
		a.sheetOpen = false
	}
	if a.confirmReset == id {
		a.confirmReset = ""
	}
	delete(a.cardMenus, id)
	delete(a.cardMenus, "more:"+id)
	delete(a.styles, id)
	delete(a.fullModes, id)
	delete(a.barStageMode, id)
	delete(a.fabricCapCache, id)
	delete(a.fabricStageOp, id)
	for key := range a.fabricBrowse {
		if key.script == id {
			delete(a.fabricBrowse, key)
		}
	}
	for _, prefix := range []string{"card:", "full:", "fullmode:", "bento-detail:"} {
		delete(a.tableViews, prefix+id)
	}
	delete(a.dims, id)
	delete(a.sels, id)
	delete(a.sels, "full:"+id)
	delete(a.pinnedSels, id)
	delete(a.hiddenSeries, id)
	delete(a.checkOverrides, id)
	delete(a.carouselIdx, id)
	for k := range a.shown {
		if k == id || strings.HasPrefix(k, id+"|") {
			delete(a.shown, k)
		}
	}
	a.forgetBitmapsForOwner(id)
	if a.cache != nil {
		_ = a.cache.ForgetOwner(id)
	}
	if a.dataDir != "" {
		if cookiesPath := bar.CookiesPath(a.dataDir, id); cookiesPath != "" {
			_ = os.Remove(cookiesPath)
			_ = os.Remove(filepath.Dir(cookiesPath))
		}
	}
	clearScriptTicks(id)
}
