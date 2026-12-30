package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/monitor"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/spec"
	"scriptboard/src/internal/store"
)

func (a *app) builtinBarSBA(src string, home bool, windows []string, primary string) (store.Script, error) {
	sp, err := bar.Parse(src)
	if err != nil {
		return store.Script{}, fmt.Errorf("builtin bar: %w", err)
	}
	w := community.Widget{
		ID:          sp.ID,
		Name:        sp.Title,
		Author:      "ScriptBoard",
		Version:     firstNonEmpty(sp.Version, "1.0.0"),
		Kind:        store.KindBar,
		File:        "widget.bar",
		Category:    firstNonEmpty(sp.Category, "system"),
		Icon:        sp.Icon,
		Description: sp.Description,
	}
	content, err := community.AdaptSource(w, src)
	if err != nil {
		return store.Script{}, fmt.Errorf("builtin sba %s: %w", sp.ID, err)
	}
	if len(windows) > 0 || primary != "" {
		content.Manifest.Presentation = &community.SBAPresentation{
			Windows:       slices.Clone(windows),
			PrimaryWindow: primary,
		}
	}
	detail := community.WidgetDetail{Manifest: w, Source: src, SBA: content}
	raw, err := community.PackSBA(community.WidgetBundle{Detail: detail})
	if err != nil {
		return store.Script{}, fmt.Errorf("pack builtin sba %s: %w", sp.ID, err)
	}
	ref, err := a.stageSBA(raw)
	if err != nil {
		return store.Script{}, fmt.Errorf("stage builtin sba %s: %w", sp.ID, err)
	}
	sc := store.Script{
		ID:               sp.ID,
		Name:             sp.Title,
		Source:           src,
		Home:             home,
		Origin:           store.OriginBuiltin,
		Kind:             store.KindBar,
		SBAPackage:       ref,
		CommunityVersion: w.Version,
	}
	applySBAViews(&sc, detail)
	return sc, nil
}

func (a *app) ensureBuiltinBars() error {
	var upserts []store.Script
	for _, script := range a.store.Scripts() {
		if monitor.UpgradeWidget(&script) {
			upserts = append(upserts, script)
		}
	}
	type builtinDef struct {
		src     string
		home    bool
		packSBA bool
		windows []string
		primary string
	}
	defs := []builtinDef{
		{
			src:     bar.BuiltinWeatherBar,
			home:    true,
			packSBA: true,
			windows: []string{"menuBar", "panel", "home", "desktop", "detail"},
			primary: "panel",
		},
		{
			src:     bar.BuiltinPingBar,
			home:    !isMobile(),
			packSBA: true,
			windows: []string{"menuBar", "panel", "home", "desktop", "detail"},
			primary: "panel",
		},
		{
			src:     bar.BuiltinRhythmBar,
			home:    false,
			windows: []string{"menuBar", "panel", "detail"},
			primary: "panel",
		},
	}
	if runtime.GOOS == "darwin" {
		defs = append(defs, builtinDef{
			src:     bar.BuiltinMirrorBar,
			home:    false,
			windows: []string{"menuBar", "panel"},
			primary: "panel",
		})
	}
	for _, d := range defs {
		spec, err := bar.Parse(d.src)
		if err != nil {
			return fmt.Errorf("builtin bar: %w", err)
		}
		sc, ok := a.store.Script(spec.ID)
		if ok {
			changed := false
			if !sc.IsBar() {
				continue
			}
			if sc.Origin == "" {
				sc.Origin = store.OriginBuiltin
				changed = true
			}
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(sc.Source)))
			if sc.ID == "sb-weather" && sc.Origin == store.OriginBuiltin {
				const weatherV100Digest = "2f761d14f9d162b2ea11daa5d2e971c06e2aab1ec5fe3dfd6fdab0ea48f7773c"
				if digest == weatherV100Digest {
					sc.Source = d.src
					sc.Name = spec.Title
					changed = true
				}
			}
			// Auto-upgrade unmodified shipped sb-ping to the bundled version; keep user-edited copies.
			const (
				pingPreI18nDigest = "ad463fd37209d3368ffe61a3a9ac98bf9d9579fb7f3bf489566e0f5bb0c8cd5c"
				pingV120Digest    = "ca74b1f4d5e2caf9c51778cacb2e3c944b130747e379b9ade096e5e490f149a7"
				pingV121Digest    = "0f78f2421d5202af339ded3d2254ad1deafa6d6950a335c6e43d6ad0999244f2"
			)
			if sc.ID == "sb-ping" && sc.Origin == store.OriginBuiltin &&
				((!strings.Contains(sc.Source, "$metrix.command.resolve") && strings.Contains(sc.Source, `const CMD_ID = "net-ping";`)) || digest == pingPreI18nDigest || digest == pingV120Digest || digest == pingV121Digest) {
				sc.Source = d.src
				sc.Name = spec.Title
				changed = true
			}
			if sc.ID == "sb-rhythm" && sc.Origin == store.OriginBuiltin {
				const (
					rhythm110Digest = "b247bf259029cd0d3d1e0adc21b1345bcec0a91ca115ab1bcec617683ac3c448"
					rhythm111Digest = "6e091f957338b1e0d4518644a25ff4775010b4134242a3ee7fddb22bd0a2c415"
					rhythm112Digest = "24008d1558c1eca68c2872abff2d56116b495caa26e05a5c19b7f4bf8987b123"
					rhythm113Digest = "60e6c569a2973d6244092e283ff427fa8b45cba5b3a84b8a9e3d8eb98208d16d"
				)
				switch {
				case strings.Contains(sc.Source, `version="1.0.0"`) && strings.Contains(sc.Source, `function protocolSummary(`) && !strings.Contains(sc.Source, `hudBackdropGradient`):
					sc.Source = d.src
					sc.Name = spec.Title
					changed = true
				case digest == rhythm110Digest || digest == rhythm111Digest || digest == rhythm112Digest || digest == rhythm113Digest:
					sc.Source = d.src
					changed = true
				case strings.Contains(sc.Source, `version="1.1.0"`) &&
					strings.Contains(sc.Source, `tl("今日节律", "Daily rhythm")`) &&
					!strings.Contains(sc.Source, `preferredHeight: 387`) &&
					!strings.Contains(sc.Source, `My rhythm`):
					sc.Source = d.src
					changed = true
				}
			}
			if sc.Origin == store.OriginBuiltin && sc.Source == d.src {
				if d.packSBA && (sc.SBAPackage == "" || sc.CommunityVersion != firstNonEmpty(spec.Version, "1.0.0")) {
					if packed, err := a.builtinBarSBA(d.src, sc.Home, d.windows, d.primary); err == nil {
						sc.SBAPackage = packed.SBAPackage
						sc.SBAWindows = packed.SBAWindows
						sc.SBAPrimary = packed.SBAPrimary
						sc.CommunityVersion = packed.CommunityVersion
						changed = true
					}
				} else if len(d.windows) > 0 && sc.SBAWindows == "" {
					sc.SBAWindows = sba.WindowSet(strings.Join(d.windows, " "))
					if sc.SBAPrimary == "" {
						sc.SBAPrimary = d.primary
					}
					changed = true
				}
			}
			if changed {
				upserts = append(upserts, sc)
			}
			continue
		}
		if d.packSBA {
			packed, err := a.builtinBarSBA(d.src, d.home, d.windows, d.primary)
			if err != nil {
				return err
			}
			upserts = append(upserts, packed)
			continue
		}
		sc = store.Script{
			ID:         spec.ID,
			Name:       spec.Title,
			Source:     d.src,
			Home:       d.home,
			Origin:     store.OriginBuiltin,
			Kind:       store.KindBar,
			SBAWindows: sba.WindowSet(strings.Join(d.windows, " ")),
			SBAPrimary: d.primary,
		}
		upserts = append(upserts, sc)
	}
	if existing, ok := a.store.Script(boardStatusID); !ok {
		status, err := a.builtinBoardStatus()
		if err != nil {
			return err
		}
		upserts = append(upserts, status)
	} else {
		const statusV100Digest = "192046e0bec98c6645b80bc22132c9d00bbb0c1e75ecda03ce06566a934eaccc"
		const statusV110Digest = "c5982f0aaa00cad82b9b79dcaa539af7692c4f2cc1bdd833c9e663b92eb73f51"
		statusDigest := fmt.Sprintf("%x", sha256.Sum256([]byte(existing.Source)))
		if existing.Origin == store.OriginBuiltin && (statusDigest == statusV100Digest || statusDigest == statusV110Digest) {
			if status, err := a.builtinBoardStatus(); err == nil {
				status.Home = existing.Home
				upserts = append(upserts, status)
			}
		} else if existing.SBAPackage != "" && existing.SBAWindows == "" {
			if status, err := a.builtinBoardStatus(); err == nil && (status.SBAWindows != "" || status.SBAPrimary != "") {
				existing.SBAWindows = status.SBAWindows
				existing.SBAPrimary = status.SBAPrimary
				upserts = append(upserts, existing)
			}
		}
	}
	// Backfill declared presentation.windows for existing native SBA packages installed before v0.3.14.
	for _, sc := range a.store.Scripts() {
		if sc.SBAPackage == "" || sc.SBAWindows != "" || sc.ID == boardStatusID {
			continue
		}
		if content, ok := a.installedSBAMetadata(sc.SBAPackage); ok {
			listing := content.Listing()
			if len(listing.Windows) > 0 {
				sc.SBAWindows = sba.WindowSet(strings.Join(listing.Windows, " "))
				if sc.SBAPrimary == "" {
					sc.SBAPrimary = listing.PrimaryWindow
				}
				upserts = append(upserts, sc)
			}
		}
	}
	if len(upserts) > 0 {
		if err := a.store.ApplyScriptChanges(nil, upserts); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) barScripts() []store.Script {
	var out []store.Script
	for _, sc := range a.store.Scripts() {
		if sc.IsBar() && a.supported(sc) {
			out = append(out, sc)
		}
	}
	return out
}

// menuManageScripts returns all .bar components followed by regular scripts
// that declare menubar: true in meta().
func (a *app) menuManageScripts() []store.Script {
	var bars, scripts []store.Script
	for _, sc := range a.store.Scripts() {
		if !a.supported(sc) {
			continue
		}
		if sc.IsBar() {
			bars = append(bars, sc)
			continue
		}
		if sc.IsTable() {
			continue
		}
		if meta, err := a.metaOf(sc); err == nil && meta.Menubar {
			scripts = append(scripts, sc)
		}
	}
	return append(bars, scripts...)
}

func (a *app) scriptDockPlacement(id string) store.BarPlacement {
	return a.set.Placement(id, false)
}

func barIconName(raw string) string {
	s := strings.TrimSpace(raw)
	ls := strings.ToLower(s)
	if strings.HasPrefix(ls, "<svg") || strings.HasPrefix(ls, "svg:") || strings.HasPrefix(ls, "data:image/") || strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "https://") {
		return "layout-grid"
	}
	s = strings.TrimPrefix(s, "lucide:")
	s = strings.ReplaceAll(s, ".", "-")
	switch s {
	case "", "cloud-sun":
		return "cloud-sun"
	case "cloud-moon", "moon":
		return "cloud-sun"
	case "cloud", "cloud-fog":
		return "cloud-sun"
	case "cloud-rain", "cloud-drizzle", "cloud-snow":
		return "cloud-rain"
	case "cloud-lightning":
		return "zap"
	default:
		if hasIcon(s) {
			return s
		}
		return "layout-grid"
	}
}

func (a *app) barSpecOf(sc store.Script) (bar.Spec, error) {
	if sp := a.barSpecs[sc.ID]; sp.MatchesSource(sc.Source) {
		return sp, nil
	}
	sp, err := bar.Parse(sc.Source)
	if err == nil {
		if a.barSpecs == nil {
			a.barSpecs = map[string]bar.Spec{}
		}
		a.barSpecs[sc.ID] = sp
	}
	return sp, err
}

func (a *app) barMeta(sc store.Script) engine.Meta {
	sp, err := a.barSpecOf(sc)
	if err != nil {
		name := sc.Name
		if name == "" {
			name = sc.ID
		}
		return engine.Meta{Name: name, Icon: "layout-grid"}
	}
	name := sp.Title
	if name == "" {
		name = sc.Name
	}
	meta := spec.BarMeta(sp)
	meta.Name = trMeta(name)
	meta.Icon = barIconName(sp.Icon)
	return meta
}

func (a *app) barPlacement(id string) store.BarPlacement {
	return a.set.Placement(id, true)
}

func (a *app) setBarPlacement(id string, pl store.BarPlacement) {
	sc, exists := a.store.Script(id)
	isBar := sc.IsBar() || !exists && a.draft.ID == id && a.draft.IsBar()
	if isBar && pl.MenuBarMode == "" {
		pl.MenuBarMode = "panel"
	}
	next := a.set
	// Seed from the installed config when this ID was imported after a.set was read;
	// the compatibility placement DTO has no Home/Params/Desktop fields.
	if _, ok := next.Components[id]; !ok {
		base := a.componentConfig(sc)
		next.UpdateComponent(sc, func(c *store.ComponentConfig) { *c = base })
	}
	next.SetPlacement(id, isBar, pl)
	if !a.commitSurfaceSettings(next) {
		return
	}
	if isBar {
		if !pl.Enabled {
			a.pauseBar(id)
		} else {
			delete(a.pausedBarTitles, id)
		}
		a.syncBarMenuBarFor(id)
		a.syncDesktopWidgets()
		a.bumpBarFor(id)
	} else {
		if !pl.Enabled {
			a.invalidate(id)
			a.closeDetailWindow(id)
		}
		a.syncMenuBar()
		a.syncDesktopWidgets()
		a.bump()
	}
}

func (a *app) barInputs(id string, spec bar.Spec) map[string]string {
	return bar.MergeInputs(spec, a.runtimeParams(id))
}

func (a *app) setBarInput(id, key, val string) {
	a.writeComponentParam(a.configScript(id), key, val, false)
}

func (a *app) ensureBarInstance(sc store.Script) (*bar.Instance, bar.Spec, error) {
	if !a.barPlacement(sc.ID).Enabled {
		sp, _ := a.barSpecOf(sc)
		return nil, sp, fmt.Errorf("%s", tr("已停用"))
	}
	if resolved := a.specOf(sc); !resolved.SupportsOS(caps.OS()) {
		if a.barInsts[sc.ID] != nil {
			a.retireBar(sc.ID)
		}
		return nil, bar.Spec{}, errUnsupported(resolved)
	}
	delete(a.barInactiveSince, sc.ID)
	a.touchBarActive(sc.ID)
	a.ensureRev()
	if inst, ok := a.barInsts[sc.ID]; ok {
		if sp := inst.Spec(); sp.MatchesSource(sc.Source) {
			inst.SetLang(curLang())
			return inst, sp, nil
		}
		a.retireBar(sc.ID)
	}
	sp, err := a.barSpecOf(sc)
	if err != nil {
		return nil, bar.Spec{}, err
	}
	id := sc.ID
	themeName := a.effectiveThemeName()
	componentDir := bar.ComponentDataDir(a.dataDir, id)
	sqliteStore, err := a.componentSBAStorage(sc, componentDir)
	if err != nil {
		return nil, sp, err
	}
	client := a.client
	remote := monitor.Root(a.dataDir).WidgetClient(sc)
	if remote != nil {
		client = remote
	}
	var inst *bar.Instance
	inst, err = bar.NewInstance(sp, bar.Options{
		BoardStatus: a.boardSnapshot(sc),
		Storage:     sqliteStore,
		Client:      client,
		Inputs:      a.barInputs(id, sp),
		Lang:        curLang(),
		Theme:       themeName,
		Offline:     a.set.Offline,
		DataDir:     componentDir,
		SourceCache: a.cache,
		TaskDir:     componentDir,
		Commands:    appCommandBridge{a},
		Credentials: a.credMgr,
		OnCopyText:  func(s string) { a.post(func() { copyText(s) }) },
		OnNotify: func(ctx context.Context, msg notify.Message) <-chan error {
			return a.sendNotification(ctx, sc, msg)
		},
		OnUpdate: func(snap bar.Snapshot) {
			a.postBarFor(id, func() {
				if a.barInsts[id] != inst || snap.Retired() {
					return
				}
				a.onBarUpdate(id, snap)
				a.syncBarMenuBarFor(id)
			})
		},
		OnOpenURL: func(rawURL string) {
			if safeURL(rawURL) {
				go func(u string) { _ = mygo.Shell.OpenExternal(u) }(rawURL)
			}
		},
		OnOpenSettings: func(section string) {
			a.post(func() {
				switch strings.ToLower(strings.TrimSpace(section)) {
				case "credentials", "credential", "auth":
					a.openCredentials()
				default:
					a.goTo("/settings")
				}
			})
		},
		OnDetailParams: func(params any) bool {
			linked := a.isDetailWinOpen(id)
			if pm, ok := params.(map[string]any); ok && pm["keepPanel"] == true {
				if linked {
					a.postQuiet(func() {
						if win := a.detailWins[id]; win != nil && a.barInsts[id] == inst {
							win.ShowInactive()
						}
					})
				}
				return linked
			}
			a.post(func() {
				cur, ok := a.store.Script(id)
				if !ok || !a.detailAvailable(cur) {
					return
				}
				if a.mainHidden || a.barFlyouts[id] != nil {
					a.openTrayDetail(id)
					return
				}
				if path := "/full/" + id; a.router.Path() != path {
					a.router.Push(path)
				}
			})
			return linked
		},
	})
	if err != nil {
		return nil, sp, err
	}
	a.barInsts[id] = inst
	a.cacheBarSnapshot(sc, inst.Snapshot(), themeName, curLang())
	if remote != nil && a.win != nil {
		a.scheduleMonitor(id, inst)
	}
	return inst, sp, nil
}

func (a *app) onBarUpdate(id string, snap bar.Snapshot) {
	if seq := a.barRefreshWaitSeq[id]; seq != 0 && !snap.Refreshing && snap.RefreshSeq >= seq {
		delete(a.barRefreshWaitSeq, id)
		errMsg := strings.TrimSpace(snap.Error)
		if errMsg == "" {
			errMsg = latestLogError(snap.Logs)
		}
		a.finishRefresh(id, errMsg == "", errMsg)
	}
	if !snap.Refreshing {
		if sc, ok := a.store.Script(id); ok && sc.IsBar() {
			a.cacheBarSnapshot(sc, snap, a.effectiveThemeName(), curLang())
		}
		a.enforceBarWarmPool(a.now())
	}
	if w := a.desktopWins[id]; w != nil {
		w.Update(func() {})
	}
	if w := a.detailWins[id]; w != nil {
		w.Update(func() {})
	}
}

func (a *app) refreshBar(id string) {
	if !a.barPlacement(id).Enabled || a.isRefreshing(id) {
		return
	}
	a.beginRefresh(id, 1)
	sc, ok := a.store.Script(id)
	if !ok || !sc.IsBar() {
		a.finishRefresh(id, false, tr("找不到组件"))
		return
	}
	inst, _, err := a.ensureBarInstance(sc)
	if err != nil {
		a.finishRefresh(id, false, err.Error())
		return
	}
	inst.SetOffline(a.set.Offline)
	a.updateBoardSnapshot(sc, inst)
	seq := inst.RefreshManual()
	if seq == 0 {
		a.finishRefresh(id, false, tr("组件实例未就绪"))
		return
	}
	if a.barRefreshWaitSeq == nil {
		a.barRefreshWaitSeq = map[string]uint64{}
	}
	a.barRefreshWaitSeq[id] = seq
	if a.win == nil && a.set.Offline {
		inst.WaitIdle(5 * time.Second)
		a.onBarUpdate(id, inst.Snapshot())
	}
}

func (a *app) componentCookieJar(id string) (*bar.CookieJar, error) {
	if inst := a.barInsts[id]; inst != nil {
		return inst.Cookies(), nil
	}
	return bar.NewCookieJar(bar.CookiesPath(a.dataDir, id))
}

func (a *app) barCookieCount(id string) int {
	jar, _ := a.componentCookieJar(id)
	return jar.Count()
}

func (a *app) importBarCookies(id, rawURL, rawInput string) (int, error) {
	text := strings.TrimSpace(rawInput)
	if text == "" {
		return 0, fmt.Errorf("%s", tr("请输入 curl 命令或 Cookie 字符串"))
	}
	jar, err := a.componentCookieJar(id)
	if err != nil {
		return 0, err
	}
	var count int
	if len(text) >= 5 && strings.EqualFold(text[:5], "curl ") {
		_, count, err = jar.ImportCurl(text)
	} else {
		count, err = jar.SetHeader(rawURL, text)
	}
	if err != nil {
		return 0, err
	}
	a.refreshAfterCookieChange(id)
	return count, nil
}

func (a *app) clearBarCookies(id string) error {
	jar, err := a.componentCookieJar(id)
	if err != nil {
		return err
	}
	if err := jar.Clear(""); err != nil {
		return err
	}
	a.refreshAfterCookieChange(id)
	return nil
}

func (a *app) refreshAfterCookieChange(id string) {
	if inst := a.barInsts[id]; inst != nil {
		inst.SetOffline(a.set.Offline)
		inst.RefreshManual()
	} else if sc, ok := a.store.Script(id); ok && !sc.IsBar() {
		a.invalidate(id)
		if a.editorID == id {
			a.invalidate(draftKey)
		}
		a.refreshScript(sc)
	}
}

func (a *app) importBarSource(raw string) (store.Script, error) {
	return a.importBarComponent(raw, store.OriginUser, "", isMobile())
}

func (a *app) importBarComponent(raw, origin, communityID string, home bool) (store.Script, error) {
	return a.importBarScript(store.Script{Source: raw, Origin: origin, CommunityID: communityID}, home)
}

func (a *app) importBarScript(sc store.Script, home bool) (store.Script, error) {
	raw := sc.Source
	sp, _, err := bar.CompileCheck(raw)
	if err != nil {
		return store.Script{}, err
	}
	if sp.ID == "." || isPluginScript(sp.ID) {
		return store.Script{}, fmt.Errorf("invalid .bar id %q", sp.ID)
	}
	sc.ID, sc.Name, sc.Kind = sp.ID, sp.Title, store.KindBar
	matched := false
	if existing, exists := a.store.Script(sp.ID); exists {
		if existing.IsBar() && a.canDelete(existing) && existing.CommunityID == sc.CommunityID {
			sc = existing
			matched = true
			if old, err := bar.Parse(existing.Source); sc.Name == "" || err == nil && sc.Name == old.Title {
				sc.Name = sp.Title
			}
		} else {
			if sc.SBAPackage != "" && existing.Origin == store.OriginBuiltin {
				sc.Name = sp.Title + " (SBA)"
			}
			for suffix := a.now().UnixNano(); ; suffix++ {
				sc.ID = fmt.Sprintf("%s-%d", sp.ID, suffix)
				if _, taken := a.store.Script(sc.ID); !taken {
					break
				}
			}
		}
	}
	sc.Source = raw
	if !matched {
		sc.Home = home && a.supportsCard(sc)
	}
	if err := a.saveBarScript(sc, sp); err != nil {
		return store.Script{}, err
	}
	a.selectBarComponent(sc.ID)
	return sc, nil
}

func (a *app) saveBarScript(sc store.Script, sp bar.Spec) error {
	if current, exists := a.store.Script(sc.ID); exists && !current.IsBar() {
		return fmt.Errorf("component %q is not a .bar", sc.ID)
	}
	if err := a.store.SaveScript(sc); err != nil {
		return err
	}
	// Import only changes component records. Keep current, possibly unsaved app preferences.
	a.set.Components = a.store.Settings().Components
	delete(a.barCachedSnaps, sc.ID)
	if inst := a.barInsts[sc.ID]; inst != nil && !inst.Spec().MatchesSource(sc.Source) {
		a.retireBar(sc.ID)
	}
	if a.barSpecs == nil {
		a.barSpecs = map[string]bar.Spec{}
	}
	a.barSpecs[sc.ID] = sp
	a.bumpBarFor(sc.ID)
	// Saving/importing is a structural change, unlike a runtime snapshot.
	// The compact rail follows app state without rebuilding on every frame.
	a.bump()
	if a.sched != nil {
		a.sched.Wake()
	}
	return nil
}

func (a *app) pauseBar(id string) {
	if inst := a.barInsts[id]; inst != nil {
		if tray := inst.Snapshot().Tray; tray != nil {
			if a.pausedBarTitles == nil {
				a.pausedBarTitles = map[string]string{}
			}
			a.pausedBarTitles[id] = tray.Title
		}
	}
	a.retireBar(id)
	if a.draft.ID == id {
		a.closeBarDraftInst()
	}
}

func (a *app) retireBar(id string) {
	delete(a.barInactiveSince, id)
	delete(a.barCachedSnaps, id)
	delete(a.barLastTouched, id)
	if inst, ok := a.barInsts[id]; ok {
		inst.Close()
		delete(a.barInsts, id)
	}
	a.removeBarTray(id)
	delete(a.barSpecs, id)
	if _, waiting := a.barRefreshWaitSeq[id]; waiting {
		delete(a.barRefreshWaitSeq, id)
		delete(a.refreshing, id)
		delete(a.refreshStates, id)
	}
	for key := range a.barFieldFocus {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barFieldFocus, key)
		}
	}
	for key := range a.barChartStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barChartStates, key)
		}
	}
	for key := range a.barGalleryStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barGalleryStates, key)
		}
	}
	for key := range a.barSplitStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barSplitStates, key)
		}
	}
	for key := range a.barViewStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barViewStates, key)
		}
	}
	for key := range a.barSelectionStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barSelectionStates, key)
		}
	}
	for key := range a.barPopoverStates {
		if strings.HasPrefix(key, "barui:"+id+":") {
			delete(a.barPopoverStates, key)
		}
	}
	for key := range a.scrolls {
		if strings.HasPrefix(key, "barui:"+id+":") ||
			key == "full:bar:"+id ||
			key == "detwin:bar:"+id ||
			key == "modal:bar:"+id {
			delete(a.scrolls, key)
		}
	}
}

// cachedBarSnap stores the lightweight pure-Go VDOM snapshot of a hibernated
// .bar component so Home cards and Menu Bar titles keep rendering with zero
// flicker while its JS runtime and event loop are shut down.
type cachedBarSnap struct {
	snap       bar.Snapshot
	sourceHash [32]byte
	sourceLen  int
	theme      string
	lang       string
}

const (
	barWarmPoolDesktop = 4
	barWarmPoolMobile  = 2
	barMaxWakesPerTick = 2
)

func barWarmPoolLimit() int {
	if isMobile() {
		return barWarmPoolMobile
	}
	return barWarmPoolDesktop
}

func barIdleHibernateAfter() time.Duration {
	if isMobile() {
		return 20 * time.Second
	}
	return 45 * time.Second
}

func (a *app) touchBarActive(id string) {
	if id == "" {
		return
	}
	if a.barLastTouched == nil {
		a.barLastTouched = map[string]time.Time{}
	}
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	a.barLastTouched[id] = now
}

func (a *app) cacheBarSnapshot(sc store.Script, snap bar.Snapshot, theme, lang string) {
	if sc.ID == "" || !sc.IsBar() {
		return
	}
	if snap.Tray == nil && snap.Panel == nil && snap.Card == nil {
		return
	}
	if a.barCachedSnaps == nil {
		a.barCachedSnaps = map[string]cachedBarSnap{}
	}
	a.barCachedSnaps[sc.ID] = cachedBarSnap{
		snap:       snap.ForHibernation(),
		sourceHash: sha256.Sum256([]byte(sc.Source)),
		sourceLen:  len(sc.Source),
		theme:      theme,
		lang:       lang,
	}
}

func (a *app) cachedBarSnapshot(sc store.Script, theme, lang string) (bar.Snapshot, bool) {
	if a.barCachedSnaps == nil {
		return bar.Snapshot{}, false
	}
	entry, ok := a.barCachedSnaps[sc.ID]
	if !ok || entry.sourceLen != len(sc.Source) || entry.theme != theme || entry.lang != lang {
		return bar.Snapshot{}, false
	}
	if sha256.Sum256([]byte(sc.Source)) != entry.sourceHash {
		return bar.Snapshot{}, false
	}
	return entry.snap, true
}

// barPinnedInWarmPool reports whether component id is currently bound to an
// interactive surface or in-flight refresh that requires its JS VM to stay warm.
func (a *app) barPinnedInWarmPool(id string) bool {
	if id == "" {
		return false
	}
	if a.barFlyouts[id] != nil || a.detailWins[id] != nil || a.homePreviewID == id {
		return true
	}
	if a.router != nil {
		path := a.router.Path()
		if path == "/full/"+id || path == "/bar/"+id || path == "/edit/"+id {
			return true
		}
	}
	if inst := a.barInsts[id]; inst != nil && inst.Refreshing() {
		return true
	}
	return false
}

// hibernateBar saves the component's latest lightweight snapshot and shuts down
// its JS runtime and event loop to reclaim ~1-2 MB of VM memory while preserving
// its rendered card/tray snapshot, parsed spec, and UI/scroll state.
func (a *app) hibernateBar(id string) bool {
	inst, ok := a.barInsts[id]
	if !ok || inst == nil {
		delete(a.barInactiveSince, id)
		return false
	}
	if sc, exists := a.store.Script(id); exists && sc.IsBar() {
		a.cacheBarSnapshot(sc, inst.Snapshot(), a.effectiveThemeName(), curLang())
	}
	inst.Close()
	delete(a.barInsts, id)
	delete(a.barInactiveSince, id)
	return true
}

// enforceBarWarmPool caps the number of simultaneously resident .bar JS VMs by
// hibernating the least-recently-used unpinned idle instances into lightweight
// cached snapshots so RAM stays O(1) even with dozens of installed widgets.
func (a *app) enforceBarWarmPool(now time.Time) int {
	limit := barWarmPoolLimit()
	if len(a.barInsts) <= limit {
		return 0
	}
	type candidate struct {
		id      string
		touched time.Time
	}
	candidates := make([]candidate, 0, len(a.barInsts))
	for id, inst := range a.barInsts {
		if inst == nil || a.barPinnedInWarmPool(id) {
			continue
		}
		candidates = append(candidates, candidate{id: id, touched: a.barLastTouched[id]})
	}
	if len(candidates) == 0 {
		return 0
	}
	slices.SortFunc(candidates, func(x, y candidate) int {
		if x.touched.Before(y.touched) {
			return -1
		}
		if x.touched.After(y.touched) {
			return 1
		}
		return strings.Compare(x.id, y.id)
	})
	hibernated := 0
	for _, c := range candidates {
		if len(a.barInsts) <= limit {
			break
		}
		if a.hibernateBar(c.id) {
			hibernated++
		}
	}
	return hibernated
}

// hibernateInactiveBars closes running .bar VMs that have no active UI or
// background surface. When immediate is false, only instances idle longer than
// barIdleHibernateAfter are hibernated.
func (a *app) hibernateInactiveBars(now time.Time, immediate bool) int {
	if len(a.barInsts) == 0 {
		return 0
	}
	idleLimit := barIdleHibernateAfter()
	hibernated := 0
	for id := range a.barInsts {
		sc, ok := a.store.Script(id)
		if !ok || !sc.IsBar() {
			if a.hibernateBar(id) {
				hibernated++
			}
			continue
		}
		if a.componentActive(sc) {
			delete(a.barInactiveSince, id)
			continue
		}
		if immediate {
			if a.hibernateBar(id) {
				hibernated++
			}
			continue
		}
		if a.barInactiveSince == nil {
			a.barInactiveSince = map[string]time.Time{}
		}
		since, tracked := a.barInactiveSince[id]
		if !tracked {
			a.barInactiveSince[id] = now
			continue
		}
		if now.Sub(since) >= idleLimit {
			if a.hibernateBar(id) {
				hibernated++
			}
		}
	}
	return hibernated
}

// hibernateIdleBackgroundBars hibernates idle .bar VMs that have no open
// flyout, detail window, desktop widget, or in-flight refresh when the main
// window is hidden in the tray (or under memory pressure). Their menu bar
// titles/icons remain served from barCachedSnaps and wake automatically on
// click or scheduled refresh.
func (a *app) hibernateIdleBackgroundBars() int {
	if len(a.barInsts) == 0 {
		return 0
	}
	hibernated := 0
	for id, inst := range a.barInsts {
		if inst == nil || inst.Refreshing() {
			continue
		}
		if a.barFlyouts[id] != nil || a.detailWins[id] != nil || a.isDesktopWidgetEnabled(id) {
			continue
		}
		if a.hibernateBar(id) {
			hibernated++
		}
	}
	return hibernated
}

func (a *app) deleteBarComponent(id string) error {
	if err := a.store.DeleteScript(id); err != nil {
		return err
	}
	a.retireBar(id)
	if dir := bar.ComponentDataDir(a.dataDir, id); dir != "" {
		_ = os.RemoveAll(dir)
	}
	a.cleanupDeletedScript(id)
	if a.barSelectedID == id {
		a.barSelectedID = ""
		if list := a.barScripts(); len(list) > 0 {
			a.barSelectedID = list[0].ID
		}
	}
	a.bumpBarFor(id)
	return nil
}

func (a *app) openBarFileDialog() {
	if a.win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.win,
			Title:  tr("导入 .bar 组件"),
			Filters: []mygo.FileFilter{
				{Name: "Bar Component", Extensions: []string{"bar", "xml"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		data, readErr := os.ReadFile(paths[0])
		a.post(func() {
			fromHome := a.router.Path() == "/"
			if readErr != nil {
				msg := readErr.Error()
				a.barImportErr = msg
				if fromHome {
					a.pushToast(msg, "", "error", "", nil)
				}
				return
			}
			sc, impErr := a.importBarComponent(string(data), store.OriginUser, "", isMobile())
			if impErr != nil {
				msg := fmt.Sprintf("%s (%s): %v", tr("导入失败"), filepath.Base(paths[0]), impErr)
				a.barImportErr = msg
				if fromHome {
					a.pushToast(msg, "", "error", "", nil)
				}
				return
			}
			if sc.Home && a.supportsCard(sc) {
				a.syncScriptToActiveCustomView(sc.ID)
			}
			if fromHome {
				a.pushToast(tr("已导入 .bar 组件"), "", "success", "", nil)
			}
			a.barImportErr = ""
			a.barImportOpen = false
			a.barImportText = ""
			a.router.Push(componentEditorURL(sc.ID, ""))
			a.syncBarMenuBar()
		})
	}()
}

func (a *app) barLoop() {
	last := map[string]time.Time{}
	for now := range time.Tick(15 * time.Second) {
		a.postQuiet(func() {
			for id := range last {
				if _, exists := a.store.Script(id); !exists {
					delete(last, id)
				}
			}
			a.refreshBarsDue(now, last)
			if !isMobile() {
				a.refreshMenuBarDue(now, last)
			}
		})
	}
}

func (a *app) hasBackgroundSurface(sc store.Script) bool {
	if isMobile() {
		return false
	}
	pl := a.placementFor(sc)
	return pl.Enabled && (pl.MenuBar || a.isDesktopWidgetEnabled(sc.ID) || a.barFlyouts[sc.ID] != nil ||
		a.detailWins[sc.ID] != nil)
}

func (a *app) componentActive(sc store.Script) bool {
	if !a.supported(sc) {
		return false
	}
	pl := a.placementFor(sc)
	if !pl.Enabled {
		return false
	}
	if a.hasBackgroundSurface(sc) {
		return true
	}
	if a.isPaused() {
		return false
	}
	path := a.router.Path()
	if path == "/full/"+sc.ID || path == "/bar/"+sc.ID || path == "/edit/"+sc.ID ||
		a.homePreviewID == sc.ID {
		return true
	}
	if path != "/" || !a.supportsCard(sc) {
		return false
	}
	if view := a.activeHomeView(); view != nil && !view.All {
		return a.componentConfig(sc).Home.Views[view.ID].Position > 0
	}
	return a.componentConfig(sc).Home.Visible
}

func (a *app) refreshBarsDue(now time.Time, last map[string]time.Time) {
	idleLimit := barIdleHibernateAfter()
	themeName := a.effectiveThemeName()
	lang := curLang()
	wakes := 0
	for _, sc := range a.barScripts() {
		active := a.componentActive(sc)
		if inst := a.barInsts[sc.ID]; inst != nil {
			inst.SetSourceTimersPaused(!active)
		}
		if !active {
			delete(last, sc.ID)
			if a.barInsts[sc.ID] != nil {
				if a.barInactiveSince == nil {
					a.barInactiveSince = map[string]time.Time{}
				}
				if since, tracked := a.barInactiveSince[sc.ID]; !tracked {
					a.barInactiveSince[sc.ID] = now
				} else if now.Sub(since) >= idleLimit {
					a.hibernateBar(sc.ID)
				}
			}
			continue
		}
		delete(a.barInactiveSince, sc.ID)
		sp, err := a.barSpecOf(sc)
		if err != nil || a.set.Offline && (len(sp.Permissions) > 0 || len(sp.CommandPerms) > 0) {
			continue
		}
		existing := a.barInsts[sc.ID]
		if existing == nil {
			// Hibernated active component with a valid cached snapshot stays asleep
			// until its scheduled refresh interval is actually due, staggering wakes
			// so many installed components never spike memory together.
			if cached, ok := a.cachedBarSnapshot(sc, themeName, lang); ok {
				if last[sc.ID].IsZero() {
					if !cached.UpdatedAt.IsZero() {
						last[sc.ID] = cached.UpdatedAt
					} else {
						last[sc.ID] = now
					}
				}
				if now.Sub(last[sc.ID]) < bar.RefreshDuration(sp) {
					continue
				}
			}
			if wakes >= barMaxWakesPerTick {
				continue
			}
			wakes++
		}
		inst, _, err := a.ensureBarInstance(sc)
		if err != nil {
			continue
		}
		if existing != inst {
			last[sc.ID] = now
		} else if now.Sub(last[sc.ID]) >= bar.RefreshDuration(sp) && !inst.Refreshing() {
			last[sc.ID] = now
			a.updateBoardSnapshot(sc, inst)
			inst.Refresh()
		}
	}
	a.enforceBarWarmPool(now)
}

func (a *app) closeBarInstances() {
	if a.sched != nil {
		a.sched.Stop()
	}
	a.cancelHideMemoryTrim()
	a.monitor.service.Close()
	a.monitor.service = nil
	a.closeBarDraftInst()
	a.closeHeadless()
	a.closeCommunitySandbox()
	a.closeDetailWindows()
	a.closeDesktopWidgets()
	for id, f := range a.barFlyouts {
		f.Close()
		delete(a.barFlyouts, id)
	}
	for id := range a.barTrays {
		a.removeBarTray(id)
	}
	for id := range a.barInsts {
		a.retireBar(id)
	}
}
