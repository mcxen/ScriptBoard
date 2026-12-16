package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/store"
)

func (a *app) ensureBuiltinBars() error {
	type builtinDef struct {
		src  string
		home bool
	}
	defs := []builtinDef{
		{src: bar.BuiltinPingBar, home: !isMobile()},
		{src: bar.BuiltinRhythmBar, home: false},
	}
	for _, d := range defs {
		spec, err := bar.Parse(d.src)
		if err != nil {
			return fmt.Errorf("builtin bar: %w", err)
		}
		sc, ok := a.store.Script(spec.ID)
		if ok {
			changed := false
			if sc.Kind != store.KindBar || sc.Origin == "" {
				sc.Kind = store.KindBar
				if sc.Origin == "" {
					sc.Origin = store.OriginBuiltin
				}
				changed = true
			}
			// Auto-upgrade unmodified shipped sb-ping to latest v1.2.0 ($metrix.command.resolve support).
			if sc.ID == "sb-ping" && sc.Origin == store.OriginBuiltin && !strings.Contains(sc.Source, "$metrix.command.resolve") && strings.Contains(sc.Source, `const CMD_ID = "net-ping";`) {
				sc.Source = d.src
				sc.Name = spec.Title
				changed = true
			}
			// Auto-upgrade unmodified shipped sb-rhythm v1.0.0 to v1.1.0 (obsidian translucent HUD redesign).
			if sc.ID == "sb-rhythm" && sc.Origin == store.OriginBuiltin && strings.Contains(sc.Source, `version="1.0.0"`) && strings.Contains(sc.Source, `function protocolSummary(`) && !strings.Contains(sc.Source, `hudBackdropGradient`) {
				sc.Source = d.src
				sc.Name = spec.Title
				changed = true
			}
			if changed {
				if err := a.store.SaveScript(sc); err != nil {
					return err
				}
			}
			continue
		}
		if err := a.store.SaveScript(store.Script{
			ID:     spec.ID,
			Name:   spec.Title,
			Source: d.src,
			Home:   d.home,
			Origin: store.OriginBuiltin,
			Kind:   store.KindBar,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) barScripts() []store.Script {
	var out []store.Script
	for _, sc := range a.store.Scripts() {
		if sc.IsBar() {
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
	if a.set.BarPlacements != nil {
		if pl, ok := a.set.BarPlacements[id]; ok {
			return pl
		}
	}
	return store.BarPlacement{
		Enabled:     true,
		MenuBar:     a.menuBarOn(id),
		MenuBarMode: "menu",
		ShortcutKey: "Alt+W",
	}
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
	meta := engine.Meta{
		Name:        trMeta(name),
		Icon:        barIconName(sp.Icon),
		Version:     sp.Version,
		Description: sp.Description,
	}
	if sp.NotificationPerm {
		meta.Needs = []string{caps.Notifications}
	}
	return meta
}

func (a *app) barPlacement(id string) store.BarPlacement {
	if a.set.BarPlacements != nil {
		if pl, ok := a.set.BarPlacements[id]; ok {
			if pl.MenuBarMode == "" {
				pl.MenuBarMode = "panel"
			}
			return pl
		}
	}
	// Default: enabled and shown in Menu Bar as a floating panel.
	return store.BarPlacement{
		Enabled:     true,
		MenuBar:     true,
		MenuBarMode: "panel",
		ShortcutKey: "Alt+W",
	}
}

func (a *app) setBarPlacement(id string, pl store.BarPlacement) {
	if pl.MenuBarMode == "" {
		pl.MenuBarMode = "panel"
	}
	if a.set.BarPlacements == nil {
		a.set.BarPlacements = map[string]store.BarPlacement{}
	}
	a.set.BarPlacements[id] = pl
	if err := a.store.SetSettings(a.set); err != nil {
		a.set = a.store.Settings()
	}
	if !pl.Enabled && a.barOverlayID == id {
		a.barOverlayID = ""
	}
	a.syncBarMenuBar()
}

func (a *app) barInputs(id string, spec bar.Spec) map[string]string {
	var saved map[string]string
	if a.set.ScriptVars != nil {
		saved = a.set.ScriptVars[id]
	}
	return bar.MergeInputs(spec, saved)
}

func (a *app) setBarInput(id, key, val string) {
	if a.set.ScriptVars == nil {
		a.set.ScriptVars = map[string]map[string]string{}
	}
	if a.set.ScriptVars[id] == nil {
		a.set.ScriptVars[id] = map[string]string{}
	}
	a.set.ScriptVars[id][key] = val
	if err := a.store.SetSettings(a.set); err != nil {
		a.set = a.store.Settings()
	}
	if a.barInputDrafts != nil && a.barInputDrafts[id] != nil {
		a.barInputDrafts[id][key] = val
	}
	a.syncInputDraft("bar:"+id+":"+key, val)
	if sc, ok := a.store.Script(id); ok {
		if sp, err := a.barSpecOf(sc); err == nil {
			if inst, ok := a.barInsts[id]; ok {
				inst.UpdateInputs(a.barInputs(id, sp), curLang())
			}
		}
	}
	a.bumpBarFor(id)
}

func (a *app) ensureBarInstance(sc store.Script) (*bar.Instance, bar.Spec, error) {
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
	var inst *bar.Instance
	inst, err = bar.NewInstance(sp, bar.Options{
		Client:      a.client,
		Inputs:      a.barInputs(id, sp),
		Lang:        curLang(),
		Theme:       themeName,
		Offline:     a.set.Offline,
		DataDir:     bar.ComponentDataDir(a.dataDir, id),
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
		OnDetail: func() {
			a.post(func() {
				if _, ok := a.store.Script(id); ok {
					a.router.Push("/full/" + id)
				}
			})
		},
	})
	if err != nil {
		return nil, sp, err
	}
	a.barInsts[id] = inst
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
	if w := a.desktopWins[id]; w != nil {
		w.Update(func() {})
	}
}

func (a *app) refreshBar(id string) {
	if a.isRefreshing(id) {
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
	sp, err := bar.Parse(raw)
	if err != nil {
		return store.Script{}, err
	}
	id := sp.ID
	// Avoid clobbering a non-.bar script or an existing .bar with the same ID.
	if existing, exists := a.store.Script(id); exists {
		if existing.Kind == store.KindBar && existing.Origin != store.OriginBuiltin {
			// Replace user-imported .bar with same ID or suffix if builtin.
		} else {
			id = fmt.Sprintf("%s-%d", sp.ID, a.now().UnixNano())
		}
	}
	sc := store.Script{
		ID:     id,
		Name:   sp.Title,
		Source: raw,
		Home:   false,
		Origin: store.OriginUser,
		Kind:   store.KindBar,
	}
	if err := a.saveBarScript(sc, sp); err != nil {
		return store.Script{}, err
	}
	a.selectBarComponent(sc.ID)
	a.bumpBarFor(sc.ID)
	return sc, nil
}

func (a *app) saveBarScript(sc store.Script, sp bar.Spec) error {
	if err := a.store.SaveScript(sc); err != nil {
		return err
	}
	if inst := a.barInsts[sc.ID]; inst != nil && !inst.Spec().MatchesSource(sc.Source) {
		a.retireBar(sc.ID)
	}
	if a.barSpecs == nil {
		a.barSpecs = map[string]bar.Spec{}
	}
	a.barSpecs[sc.ID] = sp
	return nil
}

func (a *app) retireBar(id string) {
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
}

func (a *app) deleteBarComponent(id string) error {
	if err := a.store.DeleteScript(id); err != nil {
		return err
	}
	a.retireBar(id)
	a.removeBarTray(id)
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
	a.syncBarMenuBar()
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
			sc, impErr := a.importBarSource(string(data))
			if impErr != nil {
				msg := fmt.Sprintf("%s (%s): %v", tr("导入失败"), filepath.Base(paths[0]), impErr)
				a.barImportErr = msg
				if fromHome {
					a.pushToast(msg, "", "error", "", nil)
				}
				return
			}
			if fromHome {
				if !sc.Home {
					sc.Home = true
					_ = a.store.SaveScript(sc)
				}
				a.syncScriptToActiveCustomView(sc.ID)
				a.pushToast(tr("已导入 .bar 组件"), "", "success", "", nil)
			}
			a.barImportErr = ""
			a.barImportOpen = false
			a.barImportText = ""
			if strings.HasPrefix(a.router.Path(), "/edit") {
				a.openEditor(sc.ID)
				a.editorRouteID = sc.ID
				a.router.Push("/edit/" + sc.ID)
			} else {
				a.router.Push("/bar/" + sc.ID)
			}
			a.syncBarMenuBar()
		})
	}()
}

func (a *app) barLoop() {
	last := map[string]time.Time{}
	for now := range time.Tick(15 * time.Second) {
		if a.isPaused() {
			continue
		}
		now := now
		a.postQuiet(func() { a.refreshBarsDue(now, last) })
	}
}

func (a *app) refreshBarsDue(now time.Time, last map[string]time.Time) {
	if a.set.Offline || a.isPaused() {
		return
	}
	mobilePlatform := isMobile()
	var mobileSelected string
	if mobilePlatform {
		// Selection persists when the user leaves Menu Management. Do not
		// keep refreshing a non-Home component merely because it was last open.
		if path := a.router.Path(); path == "/bar" || strings.HasPrefix(path, "/bar/") {
			mobileSelected = a.barSelectedID
		}
	}
	for _, sc := range a.barScripts() {
		pl := a.barPlacement(sc.ID)
		if !pl.Enabled {
			continue
		}
		var active bool
		if mobilePlatform {
			active = sc.Home || sc.ID == mobileSelected
		} else {
			active = pl.MenuBar || pl.LeftSidebar || pl.RightSidebar || pl.BottomBar || pl.Shortcut || sc.Home
		}
		if !active {
			continue
		}
		inst, sp, err := a.ensureBarInstance(sc)
		if err != nil {
			continue
		}
		every := bar.RefreshDuration(sp)
		if prev, ok := last[sc.ID]; !ok || now.Sub(prev) >= every {
			last[sc.ID] = now
			inst.Refresh()
		}
	}
}

func (a *app) closeBarInstances() {
	a.closeBarDraftInst()
	a.closeHeadless()
	a.closeCommunitySandbox()
	a.closeFloatingBar()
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
