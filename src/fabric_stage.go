package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

type fabricCapEntry struct {
	source     string
	decl       *fabric.DataDecl
	hasUI      bool
	isDataOnly bool
}

// scriptDataCap reports a component's SB Data Fabric capability, memoized per
// (script ID, source string) on app so UI build frames do a zero-allocation
// O(1) map lookup with no XML parsing or JS compilation.
func (a *app) scriptDataCap(sc store.Script) (decl *fabric.DataDecl, hasUI bool, isDataOnly bool) {
	if sc.IsTable() || strings.TrimSpace(sc.Source) == "" {
		return nil, true, false
	}
	if a.fabricCapCache != nil {
		if e, ok := a.fabricCapCache[sc.ID]; ok && e.source == sc.Source {
			return e.decl, e.hasUI, e.isDataOnly
		}
	}
	var entry fabricCapEntry
	entry.source = sc.Source
	if sc.IsBar() {
		d, _, err := fabric.InspectBar(sc.Source)
		if err != nil || d == nil {
			entry.hasUI = true
		} else {
			entry.decl = d
			entry.isDataOnly = d.IsDataOnly(true)
			entry.hasUI = !entry.isDataOnly
		}
	} else {
		d, uiFlag, err := fabric.InspectJS(sc.ID, sc.Source)
		if err != nil || d == nil {
			entry.hasUI = true
		} else {
			entry.decl = d
			entry.isDataOnly = d.IsDataOnly(uiFlag)
			entry.hasUI = !entry.isDataOnly
		}
	}
	if a.fabricCapCache == nil {
		a.fabricCapCache = map[string]fabricCapEntry{}
	}
	a.fabricCapCache[sc.ID] = entry
	return entry.decl, entry.hasUI, entry.isDataOnly
}

// effectiveBarStageMode returns 0 for Visual Preview or 1 for Data Fabric.
// Pure-data components always use 1; pure-UI components always use 0;
// dual-capability components honor the user's per-component toggle.
func (a *app) effectiveBarStageMode(sc store.Script) int {
	decl, _, isDataOnly := a.scriptDataCap(sc)
	if isDataOnly {
		return 1
	}
	if decl == nil {
		return 0
	}
	if a.barStageMode == nil {
		return 0
	}
	if a.barStageMode[sc.ID] == 1 {
		return 1
	}
	return 0
}

func (a *app) setBarStageMode(id string, mode int) {
	if id == "" {
		return
	}
	if a.barStageMode == nil {
		a.barStageMode = map[string]int{}
	}
	if mode != 0 {
		mode = 1
	}
	a.barStageMode[id] = mode
	a.bump()
}

// dataOnlyScripts returns all supported pure-data components (scripts that
// export data() without visual UI or with mode: "data-only").
func (a *app) dataOnlyScripts() []store.Script {
	var out []store.Script
	for _, sc := range a.store.Scripts() {
		if sc.IsTable() || sc.IsBar() || !a.supported(sc) {
			continue
		}
		if _, _, dataOnly := a.scriptDataCap(sc); dataOnly {
			out = append(out, sc)
		}
	}
	return out
}

// workbenchScripts returns every component managed in the /bar 3-column
// studio workbench: .bar components, menubar scripts, and pure-data components.
func (a *app) workbenchScripts() []store.Script {
	base := a.menuManageScripts()
	seen := make(map[string]bool, len(base))
	for _, sc := range base {
		seen[sc.ID] = true
	}
	for _, sc := range a.dataOnlyScripts() {
		if !seen[sc.ID] {
			base = append(base, sc)
		}
	}
	return base
}

func orderedDataOps(decl *fabric.DataDecl) []string {
	if decl == nil || len(decl.Operations) == 0 {
		return nil
	}
	rank := func(kind string) int {
		switch strings.ToLower(strings.TrimSpace(kind)) {
		case fabric.KindSource:
			return 0
		case fabric.KindTransform:
			return 1
		case fabric.KindRouter:
			return 2
		case fabric.KindAdapter:
			return 3
		case fabric.KindSink:
			return 4
		default:
			return 5
		}
	}
	names := make([]string, 0, len(decl.Operations))
	for k := range decl.Operations {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		ri, rj := rank(decl.Operations[names[i]].Kind), rank(decl.Operations[names[j]].Kind)
		if ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
	return names
}

func (a *app) activeFabricOp(sc store.Script, decl *fabric.DataDecl) string {
	ops := orderedDataOps(decl)
	if len(ops) == 0 {
		return ""
	}
	if a.fabricStageOp != nil {
		if chosen := a.fabricStageOp[sc.ID]; chosen != "" {
			if _, ok := decl.Operations[chosen]; ok {
				return chosen
			}
		}
	}
	return ops[0]
}

func (a *app) setActiveFabricOp(id, op string) {
	if a.fabricStageOp == nil {
		a.fabricStageOp = map[string]string{}
	}
	a.fabricStageOp[id] = op
	a.bump()
}

type fabricBrowseKey struct {
	script, component, operation string
}

type fabricBrowseState struct {
	filter, trace        string
	fetchedAt            time.Time
	mode, expanded, page int
	inspectCache         fabric.InspectCache
}

func (a *app) browseOperation(key fabricBrowseKey, snap fabric.OperationSnapshot) *fabricBrowseState {
	if a.fabricBrowse == nil {
		a.fabricBrowse = make(map[fabricBrowseKey]*fabricBrowseState)
	}
	state := a.fabricBrowse[key]
	if state == nil {
		state = &fabricBrowseState{mode: -1, expanded: -1}
		a.fabricBrowse[key] = state
	}
	if state.trace != snap.TraceID || !state.fetchedAt.Equal(snap.FetchedAt) {
		state.trace, state.fetchedAt = snap.TraceID, snap.FetchedAt
		state.expanded, state.page = -1, 0
		state.inspectCache.Invalidate()
	}
	return state
}

func (state *fabricBrowseState) viewMode(view *fabric.InspectView) int {
	mode := state.mode
	if mode < 0 {
		mode = 0
		switch view.DefaultView {
		case "table":
			mode = 1
		case "json":
			mode = 2
		}
	}
	if view.TotalItems == 0 && len(view.Columns) == 0 {
		return 2
	}
	if mode == 1 && len(view.Columns) == 0 {
		return 0
	}
	return mode
}

func (a *app) changeFabricPage(state *fabricBrowseState, page int) {
	state.page, state.expanded = page, -1
	a.bump()
}

func (a *app) fabricPageRange(state *fabricBrowseState, total int) (int, int) {
	const pageSize = 60
	if total <= pageSize {
		return 0, total
	}
	start := min(state.page, (total-1)/pageSize) * pageSize
	end := min(start+pageSize, total)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(6, 12)).Children(func() {
		if start > 0 {
			btn(tr("上一页")).OnClick(func() { a.changeFabricPage(state, start/pageSize-1) })
		}
		ui.Textf("%d–%d / %d", start+1, end, total).Style(s.FontSize(fsSmall), s.FontFeatures("tnum"), s.TextColor(pal().muted))
		if end < total {
			btn(tr("下一页")).OnClick(func() { a.changeFabricPage(state, start/pageSize+1) })
		}
	})
	return start, end
}

func (a *app) toggleFabricRow(state *fabricBrowseState, index int) {
	if state.expanded == index {
		state.expanded = -1
	} else {
		state.expanded = index
	}
	a.bump()
}

func fabricRowDetail(item *fabric.EvaluatedItem) {
	p := pal()
	fields := item.CachedDetailFields()
	ui.Column().Style(s.Width(s.Fill), s.Padding(6, 10, 10, 10), s.Gap(6)).Children(func() {
		if len(fields) == 0 {
			ui.Text(item.PrettyJSON()).Style(s.Font("monospace"), s.FontFeatures("tnum"), s.FontSize(fsSmall), s.TextColor(p.muted), s.Wrap(true))
			return
		}
		for _, field := range fields {
			recordDetailField(p, field.Name, field.Value)
		}
	})
}

func (a *app) isFabricOpBusy(compID, opName string) bool {
	if a.fabricStageBusy == nil {
		return false
	}
	return a.fabricStageBusy[compID+"."+opName]
}

// invokeFabricOpAsync runs a Data Fabric operation off the UI thread (or inline
// in headless tests when a.win == nil) and updates the cached stage state.
func (a *app) invokeFabricOpAsync(sc store.Script, compID, opName string, bypassCache bool) {
	if compID == "" || opName == "" {
		return
	}
	key := compID + "." + opName
	if a.fabricStageBusy == nil {
		a.fabricStageBusy = map[string]bool{}
	}
	if a.fabricStageBusy[key] {
		return
	}
	a.fabricStageBusy[key] = true
	a.bump()

	svc := a.ensureFabricService()
	var input any
	// If running a transform operation and a source operation on the same
	// component already has cached data, feed it automatically as input so the
	// user can test transform filters with one click!
	if decl, _, _ := a.scriptDataCap(sc); decl != nil {
		if opSpec, ok := decl.Operations[opName]; ok && opSpec.Kind == fabric.KindTransform {
			for _, candidate := range orderedDataOps(decl) {
				if decl.Operations[candidate].Kind == fabric.KindSource {
					if snap, hit := svc.PeekOperation(compID, candidate); hit && snap.Data != nil {
						input = snap.Data
						break
					}
				}
			}
		}
	}

	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = svc.Invoke(ctx, compID, opName, input, fabric.InvokeOptions{
			BypassCache: bypassCache,
		})
		a.post(func() {
			delete(a.fabricStageBusy, key)
			a.bump()
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) openFabricSettings() {
	a.settingsTab = "fabric"
	a.goTo(settingsNavItem.path)
}

func mountMatchesOp(m store.FabricAdapterMount, compID, opName string) bool {
	if m.Config != nil {
		c, _ := m.Config["component"].(string)
		o, _ := m.Config["operation"].(string)
		if strings.EqualFold(strings.TrimSpace(c), compID) && strings.EqualFold(strings.TrimSpace(o), opName) {
			return true
		}
	}
	return strings.EqualFold(strings.TrimSpace(m.ID), compID+"-"+opName)
}

func (a *app) findAdapterMount(compID, opName string) (int, store.FabricAdapterMount, bool) {
	f := a.store.Settings().Fabric
	for i, m := range f.Adapters {
		if mountMatchesOp(m, compID, opName) {
			return i, m, true
		}
	}
	return -1, store.FabricAdapterMount{}, false
}

func (a *app) upsertAdapterMount(compID, opName, protocol, network, auth string, enabled bool) {
	f := a.store.Settings().Fabric
	if strings.TrimSpace(protocol) == "" {
		protocol = "http-json"
	}
	if strings.TrimSpace(network) == "" {
		network = "loopback"
	}
	if strings.TrimSpace(auth) == "" {
		auth = "key"
	}
	mountID := compID + "-" + opName
	prefix := "/v1/endpoints/" + mountID
	idx := -1
	for i, m := range f.Adapters {
		if mountMatchesOp(m, compID, opName) {
			idx = i
			break
		}
	}
	if idx >= 0 {
		m := f.Adapters[idx]
		m.Enabled = enabled
		m.Protocol = protocol
		m.Network = network
		m.Auth = auth
		if m.Prefix == "" {
			m.Prefix = prefix
		}
		if m.Config == nil {
			m.Config = map[string]any{}
		}
		m.Config["component"] = compID
		m.Config["operation"] = opName
		f.Adapters[idx] = m
	} else if enabled {
		f.Adapters = append(f.Adapters, store.FabricAdapterMount{
			ID:       mountID,
			Protocol: protocol,
			Enabled:  true,
			Prefix:   prefix,
			Network:  network,
			Auth:     auth,
			Config: map[string]any{
				"component": compID,
				"operation": opName,
			},
		})
	}
	if enabled {
		if !f.Enabled {
			f.Enabled = true
		}
		if f.Key == "" && auth != "none" {
			f.Key = fabric.NewKey()
		}
	}
	a.saveFabric(f)
}

func (a *app) fabricOpEndpointInfo(compID, opName string) (fullURL, shortPath, scopeBadge string, isLAN, noAuth, mounted bool) {
	f := a.store.Settings().Fabric
	port := f.PortOrDefault()
	if _, m, ok := a.findAdapterMount(compID, opName); ok && m.Enabled {
		mounted = true
		isLAN = strings.EqualFold(strings.TrimSpace(m.Network), "lan")
		noAuth = strings.EqualFold(strings.TrimSpace(m.Auth), "none")
		host := "127.0.0.1"
		if isLAN {
			if ip := lanAddress(); ip != "" {
				host = ip
			}
		}
		p := strings.TrimSpace(m.Prefix)
		if p == "" {
			p = "/v1/bridge/" + compID + "/" + opName
		}
		shortPath = p
		fullURL = fmt.Sprintf("http://%s:%d%s", host, port, p)
		switch {
		case isLAN && noAuth:
			scopeBadge = tr("LAN · 免鉴权")
		case isLAN:
			scopeBadge = "LAN"
		case noAuth:
			scopeBadge = tr("本机 · 免鉴权")
		default:
			scopeBadge = tr("桥接")
		}
		return
	}
	shortPath = "/v1/data/" + compID + "/" + opName
	fullURL = fabricBaseURL(f) + shortPath
	if f.LAN {
		isLAN = true
		scopeBadge = "LAN"
	} else {
		scopeBadge = "127.0.0.1"
	}
	return
}

func (a *app) fabricOpCurl(compID, opName string) string {
	fullURL, _, _, _, noAuth, _ := a.fabricOpEndpointInfo(compID, opName)
	f := a.store.Settings().Fabric
	if noAuth {
		return fmt.Sprintf(`curl %s`, fullURL)
	}
	key := f.Key
	if key == "" {
		key = "<API_KEY>"
	}
	return fmt.Sprintf(`curl -H "Authorization: Bearer %s" %s`, key, fullURL)
}

func stageToneColor(p palette, tone string) s.Color {
	switch strings.ToLower(strings.TrimSpace(tone)) {
	case "success":
		return p.down
	case "danger":
		return p.up
	case "warning":
		return p.warn
	case "accent":
		return p.accent
	default:
		return p.text
	}
}

func stageIconBtn(key string, svg *ui.SVG, iconName, tip string, active bool) ui.Element {
	p := pal()
	fg := p.muted
	attrs := []s.Attr{
		s.Width(26), s.Height(26), s.Radius(radControl),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true),
	}
	if active {
		fg = p.accent
		attrs = append(attrs, s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accent.Alpha(0.35)))
	} else {
		attrs = append(attrs, s.Hover(s.Background(p.hover)))
	}
	b := ui.ButtonBase().Key(key).Style(attrs...).Tooltip(tip).Label(tip)
	return b.Children(func() {
		if svg != nil {
			ui.Icon(svg).Style(s.FontSize(13.5), s.TextColor(fg))
		} else {
			ui.Icon(icon(iconName)).Style(s.FontSize(13.5), s.TextColor(fg))
		}
	})
}

// fabricViewSwitcher renders the quiet 3-icon view selector (Items | Table | JSON).
func (a *app) fabricViewSwitcher(p palette, scID string, state *fabricBrowseState, curView int, hasTable bool) {
	items := []struct {
		idx int
		svg *ui.SVG
		tip string
	}{
		{0, lucideList(), tr("条目视图")},
		{1, lucideTable2(), tr("表格视图")},
		{2, lucideBraces(), tr("原始 JSON")},
	}
	ui.Row().
		Style(s.Padding(2), s.Radius(10), s.Background(p.chip), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(2), s.NoShrink(true)).
		Children(func() {
			for _, it := range items {
				it := it
				if it.idx == 1 && !hasTable {
					continue
				}
				sel := curView == it.idx
				attrs := []s.Attr{
					s.Width(24), s.Height(22), s.Radius(8),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				}
				fg := p.muted
				if sel {
					attrs = append(attrs, s.Background(p.card))
					fg = p.text
				} else {
					attrs = append(attrs, s.Hover(s.Background(p.hover)))
				}
				ui.ButtonBase().Key(fmt.Sprintf("fab-view:%s:%d", scID, it.idx)).
					Style(attrs...).Tooltip(it.tip).Label(it.tip).
					Children(func() {
						ui.Icon(it.svg).Style(s.FontSize(12.5), s.TextColor(fg))
					}).OnClick(func() {
					state.mode = it.idx
					a.bump()
				})
			}
		})
}

// fabricDataStage renders the reusable Paper & Ink Data Fabric middle stage for
// pure-data components and dual-capability components switched to Data mode.
// It prioritizes low visual burden: flat hairline bands, tnum metrics, instant
// local cache filtering, and a compact bottom icon action bar.
func (a *app) fabricDataStage(p palette, sc store.Script, decl *fabric.DataDecl, compact bool) {
	a.fabricStage(p, sc, decl, compact, false)
}

func (a *app) fabricStage(p palette, sc store.Script, decl *fabric.DataDecl, compact, detail bool) {
	if decl == nil || len(decl.Operations) == 0 {
		return
	}
	c := ui.Current()
	compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
	ops := orderedDataOps(decl)
	opName := a.activeFabricOp(sc, decl)
	opSpec := decl.Operations[opName]
	busy := a.isFabricOpBusy(compID, opName)

	svc := a.ensureFabricService()
	snap, hasSnap := svc.PeekOperationReadOnly(compID, opName)
	state := a.browseOperation(fabricBrowseKey{sc.ID, compID, opName}, snap)
	filterQ := state.filter
	var payload any
	if hasSnap && snap.Error == nil {
		payload = snap.Data
	}
	view := state.inspectCache.Get(opSpec.Inspect, payload, snap.TraceID, snap.FetchedAt, filterQ, a.now())
	viewMode := state.viewMode(view)

	stageAttrs := []s.Attr{
		s.Width(s.Fill), s.Background(p.card), s.Radius(14),
		s.BorderWidth(1), s.BorderColor(p.hairline),
	}
	if !compact && !detail {
		stageAttrs = append(stageAttrs, s.Grow(1), s.MinHeight(460))
	}

	ui.Column().Key("fab-stage:" + sc.ID).Style(stageAttrs...).Children(func() {
		// Compose compact freshness status & full hover tooltip so status lives
		// cleanly inside the header without a heavy grey sub-banner.
		dotCol := p.faint.Alpha(0.5)
		shortStatus := ""
		var tipParts []string
		if opSpec.Kind != "" {
			if opSpec.OutputSchema != "" {
				tipParts = append(tipParts, opSpec.Kind+" · "+opSpec.OutputSchema)
			} else {
				tipParts = append(tipParts, opSpec.Kind)
			}
		}
		switch {
		case busy:
			dotCol = p.accent
			shortStatus = tr("正在执行…")
		case hasSnap && snap.Error != nil:
			dotCol = p.up
			shortStatus = tr("执行失败")
			if snap.Error.Code != "" {
				tipParts = append(tipParts, snap.Error.Code)
			}
		case hasSnap:
			switch {
			case snap.Stale:
				dotCol = p.warn
				shortStatus = tr("缓存已过期")
			case snap.Cached:
				dotCol = p.down
				shortStatus = tr("缓存命中")
			default:
				dotCol = p.down
				shortStatus = tr("最新结果")
			}
			if !snap.FetchedAt.IsZero() {
				rel := barRelativeTime(snap.FetchedAt, a.now())
				shortStatus += " · " + rel
			}
			if snap.LatencyMs > 0 {
				shortStatus += fmt.Sprintf(" · %dms", snap.LatencyMs)
			}
			if snap.TTL > 0 {
				tipParts = append(tipParts, fmt.Sprintf("TTL %ds", int(snap.TTL.Seconds())))
			}
			if snap.TraceID != "" {
				tipParts = append(tipParts, snap.TraceID)
			}
		default:
			shortStatus = tr("暂无缓存")
			if opSpec.Cache != nil && opSpec.Cache.TTLSeconds > 0 {
				tipParts = append(tipParts, fmt.Sprintf("TTL %ds", opSpec.Cache.TTLSeconds))
			}
		}
		statusTip := strings.Join(tipParts, " · ")

		// Band 1: Unified Editorial Header — operation pills, quiet freshness dot, view icons.
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(11, 18),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline), s.Wrap(compact),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true), s.Grow(1), s.MinWidth(0)).Children(func() {
				for _, name := range ops {
					name := name
					sel := name == opName
					attrs := []s.Attr{
						s.Height(26), s.Padding(0, 10), s.Radius(8),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					}
					fg := p.muted
					weight := s.Weight(500)
					if sel {
						attrs = append(attrs, s.Background(p.chip))
						fg = p.text
						weight = s.Weight(600)
					} else {
						attrs = append(attrs, s.Hover(s.Background(p.hover)))
					}
					ui.ButtonBase().Key("fab-op:" + sc.ID + ":" + name).Style(attrs...).Label(name).Children(func() {
						ui.Text(name).Style(s.FontSize(12.5), s.FontWeight(weight), s.TextColor(fg), s.NoWrap(true))
					}).OnClick(func() {
						a.setActiveFabricOp(sc.ID, name)
					})
				}
				// Inline quiet freshness indicator (full schema/TTL/traceId on hover).
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(0, 0, 0, 8), s.Shrink(1), s.MinWidth(0)).Tooltip(statusTip).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dotCol), s.NoShrink(true))
					ui.Text(shortStatus).Style(
						s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(p.faint),
						s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0),
					)
				})
			})
			if view.TotalItems > 0 || len(view.Columns) > 0 {
				a.fabricViewSwitcher(p, sc.ID, state, viewMode, len(view.Columns) > 0)
			}
		})

		// Band 2: Scrollable Editorial Canvas (KPI band + borderless filter header + aligned rows).
		if detail {
			a.operationDetailHeader(sc, compID, opName, opSpec, snap, busy)
		}
		renderBody := func() {
			if hasSnap && snap.Error != nil {
				ui.Column().Style(s.Width(s.Fill), s.Padding(20, 22), s.Gap(6)).Children(func() {
					ui.Text(snap.Error.Code).Style(s.Font("monospace"), s.FontSize(fsTiny), s.FontWeight(600), s.TextColor(p.up))
					ui.Text(snap.Error.Message).Style(s.FontSize(fsSmall), s.TextColor(p.text), s.Wrap(true))
				})
				return
			}
			if hasSnap && snap.Data == nil {
				ui.Text(tr("暂无数据")).Style(s.Padding(16), s.TextColor(p.muted))
				return
			}
			if !hasSnap {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(44, 24), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
					ui.Icon(lucideDatabase()).Style(s.FontSize(22), s.TextColor(p.faint))
					ui.Text(tr("尚无缓存数据")).Style(s.FontSize(fsBody), s.FontWeight(550), s.TextColor(p.text))
					if detail {
						if !opSpec.IsWrite() && !busy {
							hint(tr("点击「运行并缓存」获取当前操作的数据。"))
						}
						return
					}
					ui.Text(tr("运行当前操作后，数据将缓存在本地，可直接在此筛选条目或通过网关输出。")).
						Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Align(s.Center), s.MaxWidth(340), s.Wrap(true), s.LineHeight(1.45))
					btn(tr("运行并缓存")).Key("fab-empty-run:" + sc.ID).OnClick(func() {
						a.invokeFabricOpAsync(sc, compID, opName, true)
					})
				})
				return
			}

			// 2a. Airy Swiss Editorial KPI Band (open rhythm, no boxy vertical gridlines).
			if len(view.Metrics) > 0 {
				kpiPadH := float32(22)
				kpiGap := float32(24)
				if compact {
					kpiPadH, kpiGap = 16, 14
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Align(s.Start), s.Gap(kpiGap), s.Padding(18, kpiPadH, 16, kpiPadH), s.Wrap(compact),
				).Children(func() {
					for _, m := range view.Metrics {
						colAttrs := []s.Attr{s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(68), s.Gap(4)}
						ui.Column().Style(colAttrs...).Children(func() {
							ui.Text(tr(m.Label)).Style(s.FontSize(11), s.FontWeight(500), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
							ui.Text(m.Value).Style(
								s.FontSize(26), s.FontWeight(350), s.LetterSpacing(-0.8), s.FontFeatures("tnum"),
								s.TextColor(stageToneColor(p, m.Tone)), s.SingleLine(true), s.Ellipsis("…"),
							)
						})
					}
				})
				// Inset hairline separating KPIs from entries.
				ui.Box().Style(s.Width(s.Fill), s.Padding(0, kpiPadH)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline))
				})
			}

			// 2b. Clean Section Header + Compact Right-Aligned Filter (no full-bleed bordered strip).
			if viewMode != 2 && view.TotalItems > 0 {
				padH := float32(20)
				if compact {
					padH = 16
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(12, padH, 6, padH), s.Wrap(compact),
				).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
						ui.Text(tr("缓存条目")).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(p.muted))
						ui.Textf("%d / %d", len(view.Items), view.TotalItems).Style(
							s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(p.faint),
						)
					})
					if !compact {
						ui.Spacer()
					}
					wrapStyle := []s.Attr{s.Align(s.Center), s.Gap(4)}
					inStyle := []s.Attr{s.Width(210), s.MinWidth(130)}
					if compact {
						wrapStyle = append(wrapStyle, s.Grow(1), s.MinWidth(140))
						inStyle = []s.Attr{s.Grow(1), s.MinWidth(0)}
					}
					ui.Row().Style(wrapStyle...).Children(func() {
						textInput(&state.filter, tr("筛选缓存条目…"), func() {
							a.changeFabricPage(state, 0)
						}).Key("fab-filter:" + sc.ID + ":" + opName).Style(inStyle...)
						if filterQ != "" {
							stageIconBtn("fab-filter-clr:"+sc.ID, nil, "x", tr("清空筛选"), false).OnClick(func() {
								state.filter = ""
								a.changeFabricPage(state, 0)
							})
						}
					})
				})
			}

			// 2c. Sub-view body.
			switch viewMode {
			case 2: // Raw JSON
				ui.Column().Style(s.Width(s.Fill), s.Padding(14, 20)).Children(func() {
					ui.Text(view.PrettyJSON()).Style(s.Font("monospace"), s.FontFeatures("tnum"), s.FontSize(11.5), s.TextColor(p.text), s.Wrap(true), s.LineHeight(1.45))
				})

			case 1: // Table
				if len(view.Columns) == 0 || len(view.Rows) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(28, 20), s.Align(s.Center)).Children(func() {
						message := tr("暂无数据")
						if view.TotalItems > 0 {
							message = tr("没有匹配的表格记录")
						}
						ui.Text(message).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
					})
					return
				}
				start, limit := a.fabricPageRange(state, len(view.Rows))
				ui.Column().Style(s.Width(s.Fill), s.Padding(4, 12, 12, 12)).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill), s.Padding(7, 10), s.Gap(10),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline),
					).Children(func() {
						for _, col := range view.Columns {
							ui.Text(col).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.muted), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
						}
						ui.Box().Style(s.Width(11.5), s.NoShrink(true))
					})
					for idx := start; idx < limit; idx++ {
						row := view.Rows[idx]
						ui.ButtonBase().Key(fmt.Sprintf("fab-tr:%s:%d", sc.ID, idx)).Label(view.Items[idx].Title).Style(
							s.Width(s.Fill), s.Padding(8, 10), s.Gap(10), s.Radius(8),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
						).Children(func() {
							for _, cell := range row {
								ui.Text(cell).Style(s.FontSize(fsSmall), s.FontFeatures("tnum"), s.TextColor(p.text), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
							}
							deg := float32(0)
							if state.expanded == idx {
								deg = 90
							}
							ui.Icon(icon("chevron-right")).Style(s.FontSize(11.5), s.TextColor(p.faint), s.Rotate(deg), s.NoShrink(true))
						}).OnClick(func() {
							a.toggleFabricRow(state, idx)
						})
						if state.expanded == idx {
							fabricRowDetail(&view.Items[idx])
						}
					}
				})

			default: // Items list — inset rounded rows with aligned value & badge columns
				if len(view.Items) == 0 {
					msg := tr("当前返回为对象结构，可切换至 JSON 视图查看完整内容")
					if opSpec.Inspect != nil && opSpec.Inspect.Items != nil {
						msg = tr("暂无数据")
					}
					if view.TotalItems > 0 && filterQ != "" {
						msg = tr("没有匹配的缓存条目")
					}
					ui.Column().Style(s.Width(s.Fill), s.Padding(28, 20), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(msg).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
					})
					return
				}
				hasAnyBadge := false
				for _, it := range view.Items {
					if it.Badge != "" {
						hasAnyBadge = true
						break
					}
				}
				start, limit := a.fabricPageRange(state, len(view.Items))
				ui.Column().Style(s.Width(s.Fill), s.Padding(4, 10, 12, 10), s.Gap(2)).Children(func() {
					for idx := start; idx < limit; idx++ {
						it := view.Items[idx]
						expanded := state.expanded == idx
						ui.Column().Key(fmt.Sprintf("fab-row:%s:%d", sc.ID, idx)).Style(s.Width(s.Fill)).Children(func() {
							if idx > start {
								ui.Box().Style(s.Width(s.Fill), s.Padding(0, 10)).Children(func() {
									ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.hairline.Alpha(0.65)))
								})
							}
							ui.ButtonBase().Style(
								s.Width(s.Fill), s.Padding(9, 10), s.Radius(9), s.Align(s.Center), s.Gap(10),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
							).Label(it.Title).Children(func() {
								if it.Badge != "" {
									ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(stageToneColor(p, it.Tone)), s.NoShrink(true))
								}
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(it.Title).Style(s.FontSize(13.5), s.FontWeight(550), s.TextColor(p.text), s.SingleLine(true), s.Ellipsis("…"))
									if it.Subtitle != "" {
										ui.Text(it.Subtitle).Style(s.FontSize(11.5), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
									}
								})
								if it.Value != "" {
									ui.Text(it.Value).Style(s.FontSize(13), s.FontFeatures("tnum"), s.TextColor(p.muted), s.NoShrink(true))
								}
								if it.Meta != "" {
									ui.Text(it.Meta).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(p.faint), s.NoShrink(true))
								}
								if hasAnyBadge {
									badgeSlot := []s.Attr{s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)}
									if !compact {
										badgeSlot = append(badgeSlot, s.MinWidth(84))
									}
									ui.Row().Style(badgeSlot...).Children(func() {
										if it.Badge != "" {
											bc := stageToneColor(p, it.Tone)
											bg := p.chip
											if it.Tone != "" && it.Tone != "default" && it.Tone != "muted" {
												bg = bc.Alpha(0.11)
											}
											chip(it.Badge, bc, bg)
										}
									})
								}
								deg := float32(0)
								if expanded {
									deg = 90
								}
								ui.Icon(icon("chevron-right")).Style(s.FontSize(11.5), s.TextColor(p.faint), s.Rotate(deg), s.NoShrink(true))
							}).OnClick(func() {
								a.toggleFabricRow(state, idx)
							})
							if expanded && view.Items[idx].HasRaw() {
								fabricRowDetail(&view.Items[idx])
							}
						})
					}
				})
			}
		}

		if compact || detail {
			ui.Column().Style(s.Width(s.Fill), s.MinHeight(180)).Children(renderBody)
		} else {
			ui.ScrollView().TrackScroll(a.scrollState("fab:stage:"+sc.ID+":"+opName)).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(renderBody)
				})
		}

		if detail {
			return
		}

		// Band 3: Quiet Pinned Bottom Action Bar — endpoint summary + crisp icon buttons.
		fullURL, shortPath, scopeBadge, isLAN, _, mounted := a.fabricOpEndpointInfo(compID, opName)
		gwLive := a.store.Settings().Fabric.Enabled
		epDot := p.faint.Alpha(0.5)
		if gwLive {
			epDot = p.down
			if isLAN {
				epDot = p.accent
			}
		}
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(9, 16),
			s.Background(p.card), s.Radius(0, 0, 14, 14), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline),
		).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(epDot), s.NoShrink(true))
			ui.Text(shortPath).Tooltip(fullURL).Style(
				s.Font("monospace"), s.FontSize(11), s.TextColor(p.muted),
				s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0),
			)
			if scopeBadge != "" {
				col := p.muted
				bg := p.chip
				if mounted || isLAN {
					col = p.accent
					bg = p.accentSoft
				}
				chip(scopeBadge, col, bg)
			}
			stageIconBtn("fab-bot-run:"+sc.ID, nil, "play", tr("立即运行（绕过缓存）"), busy).OnClick(func() {
				a.invokeFabricOpAsync(sc, compID, opName, true)
			})
			stageIconBtn("fab-bot-copy:"+sc.ID, nil, "copy", tr("复制接口地址"), false).OnClick(func() {
				copyText(fullURL)
				if c != nil {
					c.Toast(tr("已复制接口地址"))
				}
			})
			stageIconBtn("fab-bot-curl:"+sc.ID, lucideTerminal(), "", tr("复制 curl 命令"), false).OnClick(func() {
				copyText(a.fabricOpCurl(compID, opName))
				if c != nil {
					c.Toast(tr("已复制 curl 命令"))
				}
			})
			stageIconBtn("fab-bot-clear:"+sc.ID, nil, "eraser", tr("清空当前操作缓存"), false).OnClick(func() {
				svc.ClearOperationCache(compID, opName)
				if c != nil {
					c.Toast(tr("已清空缓存"))
				}
				a.bump()
			})
			stageIconBtn("fab-bot-gw:"+sc.ID, nil, "server", tr("数据网关设置"), gwLive).OnClick(func() {
				a.openFabricSettings()
			})
		})
	})
}

// fabricDataInspector renders the contextual right inspector for pure-data
// components and dual-capability components in Data Fabric mode.
func (a *app) fabricDataInspector(p palette, sc store.Script, decl *fabric.DataDecl) {
	if decl == nil {
		return
	}
	compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
	opName := a.activeFabricOp(sc, decl)
	f := a.store.Settings().Fabric
	_, mount, hasMount := a.findAdapterMount(compID, opName)
	mounted := hasMount && mount.Enabled
	curNet := mount.Network
	if curNet == "" {
		curNet = "loopback"
	}
	curAuth := mount.Auth
	if curAuth == "" {
		curAuth = "key"
	}
	curProto := mount.Protocol
	if curProto == "" {
		curProto = "http-json"
	}

	// 1. Data Exposure & Bridge card.
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("数据暴露")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(lucideRadio()).Style(s.FontSize(14), s.TextColor(p.muted), s.NoShrink(true))
				ui.Text(tr("快捷桥接暴露")).Style(s.FontSize(fsSmall), s.FontWeight(500), s.Grow(1), s.MinWidth(0))
				on := mounted
				sw(&on, func() {
					a.upsertAdapterMount(compID, opName, curProto, curNet, curAuth, on)
				})
			})
			if mounted {
				netIdx := 0
				if strings.EqualFold(curNet, "lan") {
					netIdx = 1
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(tr("访问范围")).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Grow(1))
					paperSegmented(&netIdx, func() {
						next := "loopback"
						if netIdx == 1 {
							next = "lan"
						}
						a.upsertAdapterMount(compID, opName, curProto, next, curAuth, true)
					}, tr("仅本机"), tr("局域网"))
				})

				authIdx := 0
				if strings.EqualFold(curAuth, "none") {
					authIdx = 1
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(tr("鉴权")).Style(s.FontSize(fsTiny), s.TextColor(p.muted), s.Grow(1))
					paperSegmented(&authIdx, func() {
						next := "key"
						if authIdx == 1 {
							next = "none"
						}
						a.upsertAdapterMount(compID, opName, curProto, curNet, next, true)
					}, tr("密钥"), tr("免鉴权"))
				})
			}
			if !f.Enabled {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline)).Children(func() {
					ui.Text(tr("数据网关未开启")).Style(s.FontSize(fsTiny), s.TextColor(p.warn), s.Grow(1))
					btn(tr("开启")).OnClick(func() {
						nf := a.store.Settings().Fabric
						nf.Enabled = true
						if nf.Key == "" {
							nf.Key = fabric.NewKey()
						}
						a.saveFabric(nf)
					})
				})
			}
		})
	})

	// 2. Credentials (only when declared).
	if len(decl.Credentials) > 0 && a.credMgr != nil {
		a.credMgr.RegisterSpecs(compID, decl.Credentials)
		statuses := a.credMgr.StatusMap(decl.Credentials)
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(tr("凭据提供器")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
			ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(8)).Children(func() {
				for _, cs := range decl.Credentials {
					cs := cs
					st := statuses[cs.ID]
					stLbl, stCol := a.credStatusBadge(p, st.Status)
					ui.Row().Key("fab-cred:"+cs.ID).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(credDisplayName(cs)).Style(s.FontSize(fsSmall), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
						chip(stLbl, stCol, stCol.Alpha(0.13))
					})
				}
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					btn(tr("去凭据管理")).OnClick(func() { a.openCredentials() })
				})
			})
		})
	}

	// 3. Inputs (if .bar inputs or JS vars exist).
	if sc.IsBar() {
		if sp, err := a.barSpecOf(sc); err == nil && len(sp.Inputs) > 0 {
			a.barInputsSection(p, sc.ID, sp)
		}
	} else if meta, err := a.metaOf(sc); err == nil && len(meta.Vars) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(tr("输入参数")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
			ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(12), s.Gap(8)).Children(func() {
				a.varRow(sc, meta)
			})
		})
	}

	// 4. Recent Traces (last 5 for this component).
	svc := a.ensureFabricService()
	var matched []fabric.TraceRecord
	if svc != nil && svc.Traces() != nil {
		for _, rec := range svc.Traces().List(30) {
			if strings.HasPrefix(rec.Target, compID+".") || rec.Target == compID {
				matched = append(matched, rec)
				if len(matched) >= 5 {
					break
				}
			}
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("近期追踪")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(p.card), s.BorderWidth(1), s.BorderColor(p.border), s.Padding(10, 12), s.Gap(6)).Children(func() {
			if len(matched) == 0 {
				ui.Text(tr("暂无调用记录")).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
				return
			}
			for i, rec := range matched {
				dot := p.down
				if rec.Status != "ok" {
					dot = p.up
				}
				rowAttrs := []s.Attr{s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(3, 0)}
				if i > 0 {
					rowAttrs = append(rowAttrs, s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.hairline))
				}
				ui.Row().Style(rowAttrs...).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot), s.NoShrink(true))
					shortTarget := strings.TrimPrefix(rec.Target, compID+".")
					ui.Text(shortTarget).Style(s.FontSize(fsTiny), s.FontWeight(500), s.TextColor(p.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
					if rec.Cached {
						chip(tr("缓存"), p.accent, p.accentSoft)
					}
					ui.Textf("%dms", rec.LatencyMs).Style(s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.NoShrink(true))
				})
			}
		})
	})

	// 5. Source summary.
	ver := firstNonEmpty(decl.Version, "1.0.0")
	kindTag := tr("纯数据")
	if sc.IsBar() {
		kindTag = ".bar"
	} else if _, hasUI, _ := a.scriptDataCap(sc); hasUI {
		kindTag = tr("双能力")
	}
	a.componentSourceSummary(p, sc, ver, kindTag, decl.Description, func() {
		a.invokeFabricOpAsync(sc, compID, opName, true)
	})
}

// fabricQuickBridgeSummary renders a quiet 1-card Data Fabric entry in the
// visual inspector of dual-capability components so users know data endpoints
// exist without adding visual noise.
func (a *app) fabricQuickBridgeSummary(p palette, sc store.Script, decl *fabric.DataDecl) {
	if decl == nil || len(decl.Operations) == 0 {
		return
	}
	compID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
	opName := a.activeFabricOp(sc, decl)
	_, shortPath, _, _, _, _ := a.fabricOpEndpointInfo(compID, opName)
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(tr("数据能力")).Style(s.FontSize(fsTiny), s.FontWeight(600), s.LetterSpacing(0.3), s.TextColor(p.muted))
		ui.Row().Style(
			s.Width(s.Fill), s.Radius(12), s.Background(p.card),
			s.BorderWidth(1), s.BorderColor(p.border), s.Padding(10, 12),
			s.Align(s.Center), s.Gap(8),
		).Children(func() {
			ui.Icon(lucideDatabase()).Style(s.FontSize(14), s.TextColor(p.accent), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(fmt.Sprintf(tr("%d 个数据操作"), len(decl.Operations))).Style(s.FontSize(fsSmall), s.FontWeight(500), s.FontFeatures("tnum"))
				ui.Text(shortPath).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(p.muted), s.SingleLine(true), s.Ellipsis("…"))
			})
			stageIconBtn("fab-jump:"+sc.ID, lucideDatabase(), "", tr("切换到数据工厂"), false).OnClick(func() {
				a.setBarStageMode(sc.ID, 1)
			})
		})
	})
}

// dataOnlyWorkspace renders the dedicated workbench for pure-data components
// inside /bar (middle Data Fabric stage + contextual data right inspector, zero
// visual card or placement chrome).
func (a *app) dataOnlyWorkspace(p palette, sc store.Script, decl *fabric.DataDecl, compact bool) {
	if compact {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(14)).Children(func() {
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricDataStage(pal(), sc, decl, true)
			})
			ui.Dynamic(func() {
				a.trackUI()
				a.fabricDataInspector(pal(), sc, decl)
			})
		})
		return
	}
	if a.barStagePercent <= 0 {
		a.barStagePercent = 68
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16, 20)).Children(func() {
		ui.SplitPercent(bindFloat32Sig(&a.barStagePercent, nil), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Padding(0, 14, 0, 0)).Children(func() {
				ui.Dynamic(func() {
					a.trackUI()
					a.fabricDataStage(pal(), sc, decl, false)
				})
			})
		}, func() {
			ui.ScrollView().TrackScroll(a.scrollState("bar:inspector:"+sc.ID)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(0, 0, 16, 14)).Children(func() {
					ui.Dynamic(func() {
						a.trackUI()
						a.fabricDataInspector(pal(), sc, decl)
					})
				})
			})
		}).Reset(68).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// newDataComponent starts a new pure-data SB Data Fabric component in the editor.
func (a *app) newDataComponent() {
	id := fmt.Sprintf("data-%d", a.now().UnixNano())
	src := fmt.Sprintf(`// 纯数据工厂组件（无视觉卡片，专注拉取、规范化、缓存与接口暴露）
export function data() {
  return {
    id: %q,
    version: "1.0.0",
    mode: "data-only",
    description: "纯数据工厂示例：缓存结构化条目并提供 /v1/data 与局域网桥接接口",
    operations: {
      items: {
        kind: "source",
        description: "获取并规范化条目列表",
        outputSchema: "custom.items.v1",
        cache: { ttlSeconds: 60 },
        inspect: {
          defaultView: "items",
          metrics: [
            { label: "总条目", path: "total", format: "number" },
            { label: "在线", path: "online", format: "number", tone: "success" },
            { label: "异常", path: "offline", format: "number", tone: "danger" }
          ],
          items: {
            path: "items",
            title: "name",
            subtitle: "group",
            badge: "status",
            value: "latency",
            toneMap: { ONLINE: "success", DEGRADED: "warning", OFFLINE: "danger" }
          },
          filterFields: ["name", "group", "status"]
        }
      }
    }
  };
}

export async function items(input, context) {
  const list = [
    { id: "node-1", name: "Edge Gateway", group: "LAN", status: "ONLINE", latency: "12 ms" },
    { id: "node-2", name: "Media Bridge", group: "LAN", status: "ONLINE", latency: "19 ms" },
    { id: "node-3", name: "Backup Relay", group: "WAN", status: "DEGRADED", latency: "148 ms" }
  ];
  const online = list.filter((x) => x.status === "ONLINE").length;
  return {
    updatedAt: new Date().toISOString(),
    total: list.length,
    online,
    offline: list.length - online,
    items: list
  };
}
`, id)
	a.editorID = id
	a.editorRouteID = id
	a.draft = store.Script{
		ID:     id,
		Name:   tr("新数据组件"),
		Home:   false,
		Source: src,
		Origin: store.OriginUser,
	}
	a.editorBase = store.Script{}
	a.closeBarDraftInst()
	a.status = tr("未保存")
	a.editMode = 1
	a.editorPreviewData = true
	a.afterOpenTable()
}
