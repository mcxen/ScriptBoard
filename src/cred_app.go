package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/store"
)

type credForm struct {
	open         bool
	advancedOpen bool
	editing      string
	confirm      string
	note         string

	id            string
	name          string
	account       string
	typeIdx       int
	origin        string
	domains       string
	pickCookies   string
	providerIdx   int
	loginURL      string
	readyURL      string
	readyCookies  string
	refreshOn     string
	headerName    string
	headerPrefix  string
	cdpURL        string
	recoverSilent bool

	importID     string
	importFmtIdx int
	importText   string
	importUser   string
	importPass   string
	importHName  string
	importHPref  string

	historyOpen      map[string]bool
	lastAccounts     map[string]string
	clearSessionHook func(sessionKey string)
}

var (
	credTypeKeys    = []string{cred.TypeCookie, cred.TypeBearer, cred.TypeToken, cred.TypeBasic, cred.TypeHeader}
	credTypeLabels  = []string{"Cookie", "Bearer", "Token", "Basic Auth", "Header"}
	credProvKeys    = []string{cred.ProviderWebView, cred.ProviderBrowser, cred.ProviderManual, cred.ProviderEgo, cred.ProviderCDP}
	credProvLabels  = []string{"内置登录窗", "系统浏览器", "手动导入", "Ego 会话", "浏览器调试"}
	credImportKeys  = []string{cred.ImportAuto, cred.ImportCookie, cred.ImportNetscape, cred.ImportCurl, cred.ImportBearer, cred.ImportToken, cred.ImportBasic}
	credImportNames = []string{"自动识别", "Cookie 字符串", "Netscape cookies.txt", "curl 命令", "Bearer Token", "Token / Header", "Basic Auth"}
)

type mygoKeychainBackend struct {
	mod mygo.SecretsModule
}

func (b mygoKeychainBackend) Name() string { return "keychain" }

func (b mygoKeychainBackend) Get(key string) ([]byte, error) {
	v, err := b.mod.Get("scriptboard.cred." + key)
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, cred.ErrSecretNotFound
	}
	return v, err
}

func (b mygoKeychainBackend) Set(key string, val []byte) error {
	return b.mod.Set("scriptboard.cred."+key, val)
}

func (b mygoKeychainBackend) Delete(key string) error {
	return b.mod.Delete("scriptboard.cred." + key)
}

var credSecretBackendForApp = func() cred.SecretBackend {
	if testing.Testing() {
		return cred.NewMemoryBackend()
	}
	return mygoKeychainBackend{mod: mygo.Secrets}
}

func (a *app) initCredentials() {
	if a.credBrowserURL == nil {
		a.credBrowserURL = map[string]string{}
	}
	handlers := a.credLoginHandlers()
	mgr, err := cred.NewManager(a.dataDir, credSecretBackendForApp(), handlers)
	if err != nil {
		// Fall back cleanly to encrypted local file vault if backend failed.
		mgr, _ = cred.NewManager(a.dataDir, cred.NewFileKeyBackend(a.dataDir), handlers)
	}
	a.credMgr = mgr
}

func (a *app) credLoginHandlers() cred.LoginHandlers {
	return cred.LoginHandlers{
		WebView: a.openWebViewLogin,
		Browser: a.openBrowserLogin,
		OnChange: func(id string) {
			a.onCredentialChanged(cred.ChangeEvent{CredID: id, Source: "ui_login", Ready: true})
		},
		OnChangeDetail: func(ev cred.ChangeEvent) {
			a.onCredentialChanged(ev)
		},
	}
}

func (a *app) syncDeclaredCredentials() {
	if a.credMgr == nil {
		return
	}
	for _, sc := range a.store.Scripts() {
		if sc.IsTable() {
			continue
		}
		if sc.IsBar() {
			if sp, err := bar.Parse(sc.Source); err == nil && len(sp.Credentials) > 0 {
				a.credMgr.RegisterSpecs(sc.ID, sp.Credentials)
			}
			continue
		}
		if meta, err := a.metaOf(sc); err == nil && len(meta.Credentials) > 0 {
			a.credMgr.RegisterSpecs(sc.ID, meta.Credentials)
		}
	}
	if a.credForm.lastAccounts == nil {
		a.credForm.lastAccounts = map[string]string{}
	}
	for _, rec := range a.credMgr.List() {
		a.credForm.lastAccounts[rec.Spec.ID] = rec.Spec.Account
	}
}

func (a *app) clearCredWebViewSession(sp cred.Spec) {
	if a == nil {
		return
	}
	key := sp.SessionKey()
	if key == "" {
		return
	}
	if a.credForm.clearSessionHook != nil {
		a.credForm.clearSessionHook(key)
	}
	if a.win != nil {
		_ = mygo.NewSession(key).ClearData(mygo.SiteDataAll)
	}
}

func (a *app) credSpecForID(credID string) (cred.Spec, bool) {
	if a == nil || strings.TrimSpace(credID) == "" {
		return cred.Spec{}, false
	}
	if a.credMgr != nil {
		if rec, ok := a.credMgr.Get(credID); ok {
			return rec.Spec, true
		}
	}
	for _, inst := range a.barInsts {
		if inst == nil {
			continue
		}
		for _, cs := range inst.Spec().Credentials {
			if cs.ID == credID {
				return cs, true
			}
		}
	}
	for _, sc := range a.store.Scripts() {
		if sc.IsTable() {
			continue
		}
		if sc.IsBar() {
			if sp, err := a.barSpecOf(sc); err == nil {
				for _, cs := range sp.Credentials {
					if cs.ID == credID {
						return cs, true
					}
				}
			}
			continue
		}
		if meta, err := a.metaOf(sc); err == nil {
			for _, cs := range meta.Credentials {
				if cs.ID == credID {
					return cs, true
				}
			}
		}
	}
	return cred.Spec{ID: credID}, false
}

func credPurgeDomains(specs ...cred.Spec) []string {
	var out []string
	add := func(raw string) {
		v := strings.TrimSpace(raw)
		if v == "" {
			return
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	for _, sp := range specs {
		add(sp.Origin)
		add(sp.LoginURL)
		for _, d := range sp.Domains {
			add(d)
		}
		for _, d := range sp.AllowedDomains {
			add(d)
		}
	}
	return out
}

func (a *app) onCredentialUpdated(credID string) {
	a.onCredentialChanged(cred.ChangeEvent{CredID: credID, Source: "ui_login", Ready: true})
}

func (a *app) onCredentialChanged(ev cred.ChangeEvent) {
	credID := ev.CredID
	if credID == "" {
		return
	}
	a.post(func() {
		// Always clear browser handoff banner once auth settles or cancels.
		ready := false
		accountChanged := false
		var prevAccount string
		storedSpec, hasStored := a.credSpecForID(credID)
		if a.credMgr != nil {
			if rec, ok := a.credMgr.Get(credID); ok {
				storedSpec = rec.Spec
				hasStored = true
				if rec.Status == cred.StatusReady && rec.HasSecret && !rec.Expired {
					ready = true
				}
				if a.credForm.lastAccounts == nil {
					a.credForm.lastAccounts = map[string]string{}
				}
				if prev, exists := a.credForm.lastAccounts[credID]; exists && prev != rec.Spec.Account {
					accountChanged = true
					prevAccount = prev
				}
				a.credForm.lastAccounts[credID] = rec.Spec.Account
			} else if ev.Source == "clear" {
				if prev, exists := a.credForm.lastAccounts[credID]; exists {
					if storedSpec.Account == "" {
						storedSpec.Account = prev
					}
					delete(a.credForm.lastAccounts, credID)
				}
			}
			if !a.credMgr.IsAuthenticating(credID) && a.credBrowserURL != nil {
				delete(a.credBrowserURL, credID)
			}
		}
		if ev.Source == "clear" {
			clearSpec := storedSpec
			if !hasStored && clearSpec.ID == "" {
				clearSpec = cred.Spec{ID: credID}
			}
			a.clearCredWebViewSession(clearSpec)
		} else if accountChanged {
			prevSpec := storedSpec
			prevSpec.Account = prevAccount
			a.clearCredWebViewSession(prevSpec)
		}

		purgeNeeded := ev.Source == "clear" || accountChanged

		if !ready {
			for _, inst := range a.barInsts {
				if inst == nil {
					continue
				}
				var matched []cred.Spec
				for _, cs := range inst.Spec().Credentials {
					if cs.ID == credID {
						matched = append(matched, cs)
					}
				}
				if len(matched) == 0 {
					continue
				}
				if purgeNeeded {
					specs := append([]cred.Spec{storedSpec}, matched...)
					inst.PurgeCredentialCookies(credPurgeDomains(specs...))
				}
				inst.RefreshRender()
			}
			if a.settingsWin != nil {
				a.settingsWin.Update(func() {})
			}
			a.redrawDetailWindows()
			a.redrawFlyouts()
			return
		}
		// When recovery happened inside a component's own active RoundTrip replay
		// or JS await login(), sync its cookies without re-triggering Refresh()
		// on that same component (avoiding double fetch / reload loops).
		skipSelfRefresh := (ev.Source == "roundtrip_recover" || ev.Source == "js_login") && ev.SourcePlugin != ""
		for _, sc := range a.store.Scripts() {
			if sc.IsTable() {
				continue
			}
			if sc.IsBar() {
				sp, err := a.barSpecOf(sc)
				if err != nil {
					continue
				}
				var matched []cred.Spec
				for _, cs := range sp.Credentials {
					if cs.ID == credID {
						matched = append(matched, cs)
					}
				}
				if len(matched) > 0 {
					if inst, ok := a.barInsts[sc.ID]; ok && inst != nil {
						if purgeNeeded {
							specs := append([]cred.Spec{storedSpec}, matched...)
							inst.PurgeCredentialCookies(credPurgeDomains(specs...))
						}
						inst.SyncCredentials()
						if !skipSelfRefresh || sc.ID != ev.SourcePlugin {
							inst.Refresh()
						} else {
							inst.RefreshRender()
						}
					}
				}
				continue
			}
			meta, err := a.metaOf(sc)
			if err != nil {
				continue
			}
			for _, cs := range meta.Credentials {
				if cs.ID == credID {
					if !skipSelfRefresh || sc.ID != ev.SourcePlugin {
						a.forced[sc.ID] = true
						a.invalidate(sc.ID)
					}
					break
				}
			}
		}
		if a.settingsWin != nil {
			a.settingsWin.Update(func() {})
		}
		a.redrawDetailWindows()
		a.redrawFlyouts()
		a.syncMenuBar()
		a.syncBarMenuBar()
	})
}

func credDisplayName(sp cred.Spec) string {
	if strings.TrimSpace(sp.Name) != "" {
		return sp.Name
	}
	return sp.ID
}

// openWebViewLogin opens a restricted ephemeral WebView window so the user can
// complete SSO/site authentication. It strictly observes ONLY URL, title, and
// load state, extracts only cookies matching sp.Origin/AllowedDomains, and never
// logs or injects input listeners into page forms.
func (a *app) openWebViewLogin(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
	if a.credLoginHook != nil {
		return a.credLoginHook(ctx, sp)
	}
	if a.win == nil {
		return cred.SecretPayload{}, errors.New(tr("内置 WebView 登录窗口仅在桌面交互界面可用，请改用手动导入或 CDP 同步"))
	}
	sp = sp.Normalized()
	loginURL := sp.EffectiveLoginURL()
	lu, err := url.Parse(loginURL)
	if err != nil || (strings.ToLower(lu.Scheme) != "http" && strings.ToLower(lu.Scheme) != "https") {
		return cred.SecretPayload{}, errors.New(tr("无效的登录地址（仅支持 http/https）"))
	}

	sess := mygo.NewSession(sp.SessionKey())
	trySilent, allowInteractive, silentTimeout := cred.SilentModeFromContext(ctx)

	type outcome struct {
		payload cred.SecretPayload
		err     error
	}
	resCh := make(chan outcome, 1)
	var once sync.Once
	finish := func(p cred.SecretPayload, err error) {
		once.Do(func() {
			resCh <- outcome{payload: p, err: err}
		})
	}

	var mu sync.Mutex
	curURL := loginURL
	curTitle := ""
	var w *mygo.Window
	shown := false

	collectOriginCookies := func() []cred.StoredCookie {
		list, err := sess.Cookies.List(mygo.CookieFilter{})
		if err != nil {
			return nil
		}
		seen := map[string]bool{}
		var all []cred.StoredCookie
		for _, c := range list {
			var exp int64
			if !c.Expires.IsZero() {
				exp = c.Expires.Unix()
			}
			sc := cred.StoredCookie{
				Name:     c.Name,
				Value:    c.Value,
				Domain:   c.Domain,
				Path:     c.Path,
				Expires:  exp,
				Secure:   c.Secure,
				HTTPOnly: c.HTTPOnly,
				SameSite: fmt.Sprint(c.SameSite),
			}
			key := sc.Domain + "\x00" + sc.Path + "\x00" + sc.Name
			if !seen[key] {
				seen[key] = true
				all = append(all, sc)
			}
		}
		filterDomain := sp.Origin != "" || len(sp.Domains) > 0 || len(sp.AllowedDomains) > 0
		return sp.SelectCookies(all, filterDomain)
	}

	checkReady := func() {
		mu.Lock()
		u, ttl := curURL, curTitle
		win := w
		wasShown := shown
		mu.Unlock()

		cookies := collectOriginCookies()
		ready := false
		if sp.Ready != nil {
			ready = sp.Ready.Satisfied(u, ttl, cookies)
		} else {
			ready = len(cookies) > 0 && (sp.Origin == "" || sp.MatchesURL(u))
		}
		if !ready {
			return
		}
		prov := cred.ProviderWebView
		if trySilent && !wasShown {
			prov = "silent_webview"
		}
		finish(cred.SecretPayload{
			Type:      cred.TypeCookie,
			Cookies:   cookies,
			Provider:  prov,
			UpdatedAt: time.Now().UnixMilli(),
		}, nil)
		if win != nil {
			a.post(func() { win.Close() })
		}
	}

	created := make(chan struct{})
	a.post(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:  tr("登录凭据 · ") + credDisplayName(sp),
			URL:    loginURL,
			Width:  980,
			Height: 720,
			Hidden: true,
			Page: mygo.PageOptions{
				Session:         sess,
				UserAgentSuffix: "Version/17.0 Safari/605.1.15",
			},
		})
		mu.Lock()
		w = win
		mu.Unlock()

		if pg := win.Page(); pg != nil {
			pg.OnWillNavigate(func(e *mygo.NavigateEvent) {
				nu, nerr := url.Parse(strings.TrimSpace(e.URL))
				if nerr != nil || (strings.ToLower(nu.Scheme) != "http" && strings.ToLower(nu.Scheme) != "https") {
					e.PreventDefault()
					return
				}
				mu.Lock()
				curURL = e.URL
				mu.Unlock()
			})
			pg.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
				ru, rerr := url.Parse(strings.TrimSpace(req.URL))
				if rerr == nil && (strings.ToLower(ru.Scheme) == "http" || strings.ToLower(ru.Scheme) == "https") {
					return &mygo.WindowOptions{
						Title:  tr("登录凭据 · ") + credDisplayName(sp),
						Width:  920,
						Height: 680,
						Page: mygo.PageOptions{
							Session:         sess,
							UserAgentSuffix: "Version/17.0 Safari/605.1.15",
						},
					}
				}
				return nil
			})
			pg.OnDidNavigate(func(u string) {
				mu.Lock()
				curURL = u
				mu.Unlock()
				checkReady()
			})
			pg.OnPageTitleUpdated(func(e *mygo.TitleEvent) {
				mu.Lock()
				curTitle = e.Title
				mu.Unlock()
				checkReady()
			})
			pg.OnDidFinishLoad(func() {
				checkReady()
			})
		}
		win.OnClose(func(_ *mygo.CloseEvent) {
			finish(cred.SecretPayload{}, fmt.Errorf("%w: %s", cred.ErrUserCancelled, tr("用户取消了登录窗口")))
		})
		if !trySilent {
			mu.Lock()
			shown = true
			mu.Unlock()
			win.Show()
			win.Focus()
		}
		close(created)
	})
	<-created

	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()

	var silentTimer *time.Timer
	var silentC <-chan time.Time
	if trySilent {
		silentTimer = time.NewTimer(silentTimeout)
		defer silentTimer.Stop()
		silentC = silentTimer.C
	}

	for {
		select {
		case out := <-resCh:
			return out.payload, out.err
		case <-silentC:
			silentC = nil
			checkReady()
			select {
			case out := <-resCh:
				return out.payload, out.err
			default:
			}
			mu.Lock()
			win := w
			mu.Unlock()
			if !allowInteractive {
				if win != nil {
					a.post(func() { win.Close() })
				}
				return cred.SecretPayload{}, cred.ErrSilentRefreshFailed
			}
			if win != nil {
				mu.Lock()
				shown = true
				mu.Unlock()
				a.post(func() {
					win.Show()
					win.Focus()
				})
			}
		case <-ticker.C:
			checkReady()
		case <-ctx.Done():
			mu.Lock()
			win := w
			mu.Unlock()
			if win != nil {
				a.post(func() { win.Close() })
			}
			return cred.SecretPayload{}, ctx.Err()
		}
	}
}

func (a *app) openBrowserLogin(ctx context.Context, sp cred.Spec) (cred.SecretPayload, error) {
	if a.credLoginHook != nil {
		return a.credLoginHook(ctx, sp)
	}
	cb, err := cred.StartCallbackServer(ctx, sp)
	if err != nil {
		return cred.SecretPayload{}, err
	}
	defer func() {
		a.post(func() {
			delete(a.credBrowserURL, sp.ID)
		})
		_ = cb.Close()
	}()

	a.post(func() {
		if a.credBrowserURL == nil {
			a.credBrowserURL = map[string]string{}
		}
		a.credBrowserURL[sp.ID] = cb.HandoffURL
	})

	if a.win != nil {
		_ = mygo.Shell.OpenExternal(cb.LaunchURL)
	}
	return cb.Wait(ctx)
}

func (a *app) cancelCredential(sp cred.Spec) {
	refKey := "cred:" + sp.ID
	cancelled := false
	if a.credMgr != nil {
		cancelled = a.credMgr.Cancel(sp.ID)
	}
	if a.credBrowserURL != nil {
		delete(a.credBrowserURL, sp.ID)
	}
	wasRefreshing := a.isRefreshing(refKey)
	if wasRefreshing {
		a.finishRefresh(refKey, false, tr("已取消"))
	}
	if cancelled || wasRefreshing {
		a.credForm.note = tr("已终止获取凭据 ") + credDisplayName(sp)
	}
}

func (a *app) acquireCredentialAsync(sp cred.Spec, providerOverride string) {
	if a.credMgr == nil {
		return
	}
	refKey := "cred:" + sp.ID
	// Only guard against duplicate interactive UI clicks; do NOT block when a
	// background silent refresh is in flight so AcquireWithOptions can upgrade
	// it to interactive login cleanly.
	if a.isRefreshing(refKey) {
		return
	}
	if providerOverride != "" {
		sp.Provider = providerOverride
	}
	a.beginRefresh(refKey, 1)
	a.bump()
	run := func() {
		_, err := a.credMgr.AcquireWithOptions(context.Background(), sp, cred.AcquireOptions{
			Trigger:          cred.TriggerUserLogin,
			ForceInteractive: true,
			Source:           "ui_login",
		})
		a.post(func() {
			if a.credBrowserURL != nil {
				delete(a.credBrowserURL, sp.ID)
			}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					a.credForm.note = tr("已终止获取凭据 ") + credDisplayName(sp)
					a.finishRefresh(refKey, false, tr("已取消"))
					return
				}
				a.credForm.note = credDisplayName(sp) + "：" + err.Error()
				a.finishRefresh(refKey, false, err.Error())
				return
			}
			a.credForm.note = fmt.Sprintf(tr("凭据 %s 已更新并加密保存"), credDisplayName(sp))
			a.finishRefresh(refKey, true, "")
		})
	}
	if a.win == nil {
		run()
		return
	}
	go run()
}

func (a *app) clearBackoffAndRetry(sp cred.Spec) {
	if a.credMgr == nil {
		return
	}
	a.credMgr.ClearBackoff(sp.ID)
	a.acquireCredentialAsync(sp, "")
}

func (a *app) resetNewCredForm() {
	f := &a.credForm
	f.open = true
	f.advancedOpen = false
	f.editing = ""
	f.confirm = ""
	f.id = ""
	f.name = ""
	f.account = ""
	f.origin = ""
	f.domains = ""
	f.pickCookies = ""
	f.loginURL = ""
	f.readyURL = ""
	f.readyCookies = ""
	f.refreshOn = "401,403"
	f.typeIdx = 0
	f.providerIdx = 0
	f.headerName = ""
	f.headerPrefix = ""
	f.cdpURL = ""
	f.recoverSilent = false
}

func (a *app) saveCredForm() {
	if a.credMgr == nil {
		return
	}
	f := &a.credForm
	name := strings.TrimSpace(f.name)
	id := strings.TrimSpace(f.id)
	if f.editing != "" {
		id = f.editing
	} else if id == "" {
		id = slugOf(name)
	}
	sp := cred.Spec{
		ID:           id,
		Name:         name,
		Account:      strings.TrimSpace(f.account),
		Type:         credTypeKeys[clampIndex(f.typeIdx, len(credTypeKeys))],
		Origin:       strings.TrimSpace(f.origin),
		Provider:     credProvKeys[clampIndex(f.providerIdx, len(credProvKeys))],
		LoginURL:     strings.TrimSpace(f.loginURL),
		HeaderName:   strings.TrimSpace(f.headerName),
		HeaderPrefix: f.headerPrefix,
		CDPURL:       strings.TrimSpace(f.cdpURL),
	}
	// Preserve existing recovery / invalidation / plugin metadata when editing.
	var prevSpec cred.Spec
	hasPrev := false
	if existing, ok := a.credMgr.Get(id); ok {
		prevSpec = existing.Spec
		hasPrev = true
		sp.SourcePlugin = existing.Spec.SourcePlugin
		sp.CookieKey = existing.Spec.CookieKey
		if len(existing.Spec.Invalidate) > 0 {
			sp.Invalidate = append([]cred.InvalidateRule(nil), existing.Spec.Invalidate...)
		}
		if existing.Spec.Recover != nil {
			rc := *existing.Spec.Recover
			sp.Recover = &rc
		}
	}
	silent := f.recoverSilent
	if sp.Recover == nil {
		if silent {
			sp.Recover = &cred.RecoverPolicy{Silent: &silent}
		}
	} else {
		sp.Recover.Silent = &silent
	}
	for _, dom := range strings.Split(f.domains, ",") {
		if dom = strings.TrimSpace(dom); dom != "" {
			sp.Domains = append(sp.Domains, dom)
		}
	}
	for _, ck := range strings.Split(f.pickCookies, ",") {
		if ck = strings.TrimSpace(ck); ck != "" {
			sp.Cookies = append(sp.Cookies, ck)
		}
	}
	if strings.TrimSpace(f.readyURL) != "" || strings.TrimSpace(f.readyCookies) != "" {
		rc := &cred.ReadyCondition{URLIncludes: strings.TrimSpace(f.readyURL)}
		for _, ck := range strings.Split(f.readyCookies, ",") {
			if ck = strings.TrimSpace(ck); ck != "" {
				rc.HasCookies = append(rc.HasCookies, ck)
			}
		}
		sp.Ready = rc
	}
	if strings.TrimSpace(f.refreshOn) != "" {
		for _, part := range strings.Split(f.refreshOn, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 100 && n <= 599 {
				sp.RefreshOn = append(sp.RefreshOn, n)
			}
		}
	}
	if hasPrev {
		if f.lastAccounts == nil {
			f.lastAccounts = map[string]string{}
		}
		f.lastAccounts[id] = prevSpec.Account
	}
	rec, err := a.credMgr.SaveSpec(sp)
	if err != nil {
		f.note = err.Error()
		return
	}
	f.open = false
	f.editing = ""
	f.note = tr("已保存凭据 ") + rec.Spec.ID
}

func (a *app) editCredRecord(rec cred.Record) {
	f := &a.credForm
	f.open = true
	f.editing = rec.Spec.ID
	f.confirm = ""
	f.id = rec.Spec.ID
	f.name = rec.Spec.Name
	f.account = rec.Spec.Account
	f.origin = rec.Spec.Origin
	doms := append([]string(nil), rec.Spec.Domains...)
	if len(doms) == 0 {
		doms = rec.Spec.AllowedDomains
	}
	f.domains = strings.Join(doms, ", ")
	f.pickCookies = strings.Join(rec.Spec.Cookies, ", ")
	f.loginURL = rec.Spec.LoginURL
	f.headerName = rec.Spec.HeaderName
	f.headerPrefix = rec.Spec.HeaderPrefix
	f.cdpURL = rec.Spec.CDPURL
	f.recoverSilent = rec.Spec.Recover.ShouldTrySilent()
	f.typeIdx = slices.Index(credTypeKeys, rec.Spec.Type)
	if f.typeIdx < 0 {
		f.typeIdx = 0
	}
	f.providerIdx = slices.Index(credProvKeys, rec.Spec.Provider)
	if f.providerIdx < 0 {
		f.providerIdx = 0
	}
	if rec.Spec.Ready != nil {
		f.readyURL = rec.Spec.Ready.URLIncludes
		f.readyCookies = strings.Join(rec.Spec.Ready.HasCookies, ", ")
	} else {
		f.readyURL = ""
		f.readyCookies = ""
	}
	var ro []string
	for _, code := range rec.Spec.RefreshOn {
		ro = append(ro, strconv.Itoa(code))
	}
	f.refreshOn = strings.Join(ro, ",")
}

func clampIndex(idx, n int) int {
	if idx < 0 || idx >= n {
		return 0
	}
	return idx
}

type credExpiryKind int

const (
	credExpiryNone credExpiryKind = iota
	credExpiryValid
	credExpirySoon
	credExpiryExpired
)

func credExpirySummary(expired, expiringSoon bool, earliestExpiresAt int64, now time.Time) (string, credExpiryKind) {
	if now.IsZero() {
		now = time.Now()
	}
	if expired {
		return tr("已过期"), credExpiryExpired
	}
	if expiringSoon && earliestExpiresAt > 0 {
		rem := time.Unix(earliestExpiresAt, 0).Sub(now)
		if rem <= 0 {
			return tr("已过期"), credExpiryExpired
		}
		if rem < time.Hour {
			mins := max(1, int(rem.Minutes()))
			return fmt.Sprintf(tr("%d 分钟后过期"), mins), credExpirySoon
		}
		hrs := max(1, int(rem.Hours()))
		return fmt.Sprintf(tr("%d 小时后过期"), hrs), credExpirySoon
	}
	if expiringSoon {
		return tr("即将过期"), credExpirySoon
	}
	if earliestExpiresAt > 0 {
		expAt := time.Unix(earliestExpiresAt, 0)
		if !expAt.After(now) {
			return tr("已过期"), credExpiryExpired
		}
		return fmt.Sprintf(tr("有效至 %s"), expAt.Format("01-02")), credExpiryValid
	}
	return "", credExpiryNone
}

func credExpiryColor(p palette, kind credExpiryKind) s.Color {
	switch kind {
	case credExpiryExpired:
		return p.up
	case credExpirySoon:
		return p.warn
	case credExpiryValid:
		return p.muted
	default:
		return p.muted
	}
}

func credExplainText(rec cred.Record, exp cred.Explanation) (why, recommend string) {
	st := exp.Status
	if st == "" {
		st = rec.Status
	}
	switch st {
	case cred.StatusReady:
		if exp.LastEvent != nil && exp.LastEvent.Outcome == "network_error" {
			return tr("最近一次请求网络异常，原有登录态已保留。"), tr("检查网络后重试。")
		}
		if exp.ExpiringSoon {
			return tr("Cookie 将在 24 小时内过期。"), tr("建议提前刷新凭据。")
		}
		if exp.LastEvent != nil && exp.LastEvent.Outcome == "recovered" && exp.LastEvent.Method != "" {
			return fmt.Sprintf(tr("已通过 %s 自动恢复。"), exp.LastEvent.Method), ""
		}
		return "", ""
	case cred.StatusAuthenticating:
		return tr("正在登录或刷新凭据"), ""
	case cred.StatusPendingLogin:
		var reason string
		switch rec.LastFailureKind {
		case cred.FailureSSORedirect:
			reason = fmt.Sprintf(tr("请求被跳转至登录页 %s"), rec.LastRedirectHost)
		case cred.FailureHTMLLogin:
			reason = tr("需要重新登录")
		case cred.FailureJSONError:
			reason = tr("凭据已失效")
		case cred.FailureHTTPStatus:
			reason = fmt.Sprintf(tr("接口返回 HTTP %d"), rec.LastStatusCode)
		default:
			if rec.LastError != "" {
				reason = rec.LastError
			} else {
				reason = tr("需要重新登录")
			}
		}
		if exp.BackoffRemainingSec > 0 {
			why = fmt.Sprintf(tr("%s，%d 秒后可自动重试"), reason, exp.BackoffRemainingSec)
		} else if exp.SilentRefresh && !exp.PromptOnAuto {
			why = fmt.Sprintf(tr("%s，自动刷新未通过"), reason)
		} else {
			why = reason
		}
		return why, tr("点击登录完成验证")
	case cred.StatusExpired:
		if rec.LastFailureKind == cred.FailureSSORedirect && rec.LastRedirectHost != "" {
			return fmt.Sprintf(tr("登录态已失效，跳转至 %s"), rec.LastRedirectHost), tr("请重新登录或同步浏览器 Cookie。")
		}
		if rec.LastError != "" {
			return rec.LastError, tr("请重新登录或重新导入凭据。")
		}
		if exp.Expired && len(exp.ExpiredCookieNames) > 0 {
			return fmt.Sprintf(tr("Cookie 已过期（%s）"), strings.Join(exp.ExpiredCookieNames, ", ")), tr("请重新登录或同步浏览器 Cookie。")
		}
		return tr("登录态已失效"), tr("请重新登录。")
	case cred.StatusError:
		if rec.LastError != "" {
			return fmt.Sprintf(tr("凭据获取异常：%s"), rec.LastError), tr("检查登录地址、网络权限或改用手动导入/CDP 同步。")
		}
		return tr("凭据获取发生错误。"), tr("检查配置后重试登录。")
	default:
		return tr("尚未配置或登录此凭据。"), tr("点击登录或导入凭据。")
	}
}

func credOutcomeLabel(outcome string) string {
	switch outcome {
	case "recovered":
		return tr("已恢复")
	case "imported":
		return tr("已导入")
	case "cleared":
		return tr("已清空")
	case "backoff_cleared":
		return tr("已清除退避")
	case "pending_login":
		return tr("待用户登录")
	case "cancelled":
		return tr("已取消")
	case "backoff":
		return tr("退避中")
	case "rate_limited":
		return tr("频率受限")
	case "network_error":
		return tr("网络异常")
	case "failed":
		return tr("失败")
	default:
		return outcome
	}
}

func credOutcomeColor(p palette, outcome string) s.Color {
	switch outcome {
	case "recovered", "imported":
		return p.down
	case "pending_login", "backoff", "rate_limited", "cancelled", "backoff_cleared":
		return p.warn
	case "failed", "network_error":
		return p.up
	default:
		return p.muted
	}
}

func summarizeBarCredHealth(statuses map[string]cred.Status, specs []cred.Spec, isAuth func(string) bool) (label, severity string) {
	if len(specs) == 0 {
		return "", ""
	}
	var hasError, hasExpired, hasPending, hasMissing, hasAuth, hasExpiringSoon bool
	for _, sp := range specs {
		st, ok := statuses[sp.ID]
		if !ok {
			hasMissing = true
			continue
		}
		if isAuth != nil && isAuth(sp.ID) || st.Status == cred.StatusAuthenticating {
			hasAuth = true
		}
		switch st.Status {
		case cred.StatusError:
			hasError = true
		case cred.StatusExpired:
			hasExpired = true
		case cred.StatusPendingLogin:
			hasPending = true
		case cred.StatusMissing:
			hasMissing = true
		case cred.StatusReady:
			if st.Expired {
				hasExpired = true
			} else if st.ExpiringSoon {
				hasExpiringSoon = true
			}
		}
	}
	switch {
	case hasError:
		return tr("凭据异常"), "danger"
	case hasExpired:
		return tr("凭据已过期"), "danger"
	case hasPending:
		return tr("需登录"), "danger"
	case hasAuth:
		return tr("刷新中"), "warn"
	case hasMissing:
		return tr("需登录"), "danger"
	case hasExpiringSoon:
		return tr("即将过期"), "warn"
	default:
		return tr("凭据正常"), "ok"
	}
}

func (a *app) ensureBarCredsRegistered(scID string, specs []cred.Spec) {
	if a.credMgr == nil || len(specs) == 0 {
		return
	}
	missing := false
	for _, cs := range specs {
		if _, ok := a.credMgr.Get(cs.ID); !ok {
			missing = true
			break
		}
	}
	if missing {
		a.credMgr.RegisterSpecs(scID, specs)
	}
}

// barCredentialHealthPill renders a compact host-level credential health pill
// in the Detail top bar or standalone Detail window title bar when a .bar
// component declares credentials. Clicking toggles a popover with per-cred
// status, expiry, Explain diagnostics, and one-click recovery actions.
func (a *app) barCredentialHealthPill(sc store.Script, keyPrefix string) {
	if a.credMgr == nil || !sc.IsBar() {
		return
	}
	sp, err := a.barSpecOf(sc)
	if err != nil || len(sp.Credentials) == 0 {
		return
	}
	a.ensureBarCredsRegistered(sc.ID, sp.Credentials)
	statuses := a.credMgr.StatusMap(sp.Credentials)
	lbl, sev := summarizeBarCredHealth(statuses, sp.Credentials, func(id string) bool {
		return a.isRefreshing("cred:"+id) || a.credMgr.IsAuthenticating(id)
	})
	if lbl == "" {
		return
	}
	p := pal()
	dotCol := p.down
	switch sev {
	case "warn":
		dotCol = p.warn
	case "danger":
		dotCol = p.up
	}

	popKey := "cred-pill:" + keyPrefix
	if a.barPopoverStates == nil {
		a.barPopoverStates = map[string]*ui.Signal[bool]{}
	}
	openSig := a.barPopoverStates[popKey]
	if openSig == nil {
		openSig = ui.NewSignal(false)
		a.barPopoverStates[popKey] = openSig
	}

	pillH := float32(28)
	pillRad := float32(999)
	if isMac() {
		pillH = 26
		pillRad = 0
	}
	pill := ui.ButtonBase().
		Key("cred-pill-btn:"+keyPrefix).
		Label(lbl).
		Tooltip(lbl).
		Style(
			s.Height(pillH),
			s.Padding(0, 10),
			s.Radius(pillRad),
			s.Gap(6),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(dotCol.Alpha(0.11)),
			s.BorderWidth(1),
			s.BorderColor(dotCol.Alpha(0.32)),
			s.NoShrink(true),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(dotCol.Alpha(0.18))),
		).
		Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(dotCol), s.NoShrink(true))
			ui.Text(lbl).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(dotCol), s.NoWrap(true))
		})
	pill.OnClick(func() {
		openSig.Set(!openSig.Peek())
		a.bump()
	})

	ui.PopoverBase(pill, openSig, func(panel ui.Element) {
		paperPopoverPanel(p, panel, 320).Style(s.Padding(12), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(tr("组件凭据")).Style(s.FontSize(fsSmall), s.FontWeight(650), s.TextColor(p.text), s.Grow(1), s.MinWidth(0))
				btn(tr("去凭据管理")).OnClick(func() {
					openSig.Set(false)
					a.openCredentials()
				})
			})
			for _, cs := range sp.Credentials {
				cs := cs
				st := statuses[cs.ID]
				rec, _ := a.credMgr.Get(cs.ID)
				if rec.Spec.ID == "" {
					rec.Spec = cs
					rec.Status = st.Status
				}
				exp, _ := a.credMgr.Explain(cs.ID)
				stText, stColor := a.credStatusBadge(p, st.Status)
				expLbl, expKind := credExpirySummary(st.Expired, st.ExpiringSoon, st.EarliestExpiresAt, time.Now())
				uiBusy := a.isRefreshing("cred:" + cs.ID)
				authBusy := a.credMgr.IsAuthenticating(cs.ID)
				busy := uiBusy || authBusy
				why, _ := credExplainText(rec, exp)

				ui.Column().Key("cred-pill-item:"+cs.ID).Style(
					s.Width(s.Fill), s.Padding(10), s.Radius(10),
					s.Background(p.chip), s.Gap(6),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
						ui.Text(credDisplayName(rec.Spec)).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text), s.Grow(1), s.MinWidth(0))
						chip(stText, stColor, stColor.Alpha(0.14))
						if expLbl != "" {
							ec := credExpiryColor(p, expKind)
							chipEl := chip(expLbl, ec, ec.Alpha(0.13))
							if len(st.ExpiredCookieNames) > 0 {
								chipEl.Tooltip(fmt.Sprintf(tr("过期 Cookie：%s"), strings.Join(st.ExpiredCookieNames, ", ")))
							}
						}
					})
					if why != "" {
						ui.Text(why).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
						if exp.BackoffRemainingSec > 0 {
							primaryBtn(tr("清除退避重试")).OnClick(func() {
								openSig.Set(false)
								a.clearBackoffAndRetry(rec.Spec)
							})
						}
						if !isMobile() {
							loginLbl := tr("内置登录")
							if uiBusy {
								loginLbl = tr("登录中…")
							}
							loginProv := cred.ProviderWebView
							if rec.Spec.Provider == cred.ProviderEgo || rec.Spec.Provider == cred.ProviderCDP {
								loginLbl = tr("Ego/CDP 同步")
								loginProv = rec.Spec.Provider
							} else if rec.Spec.Provider == cred.ProviderBrowser {
								loginLbl = tr("浏览器授权")
								loginProv = cred.ProviderBrowser
							}
							if exp.BackoffRemainingSec == 0 {
								primaryBtn(loginLbl).OnClick(func() {
									if !uiBusy {
										openSig.Set(false)
										a.acquireCredentialAsync(rec.Spec, loginProv)
									}
								})
							} else {
								btn(loginLbl).OnClick(func() {
									if !uiBusy {
										openSig.Set(false)
										a.acquireCredentialAsync(rec.Spec, loginProv)
									}
								})
							}
							if loginProv != cred.ProviderEgo && loginProv != cred.ProviderCDP {
								btn(tr("Ego/CDP 同步")).OnClick(func() {
									if !uiBusy {
										openSig.Set(false)
										a.acquireCredentialAsync(rec.Spec, cred.ProviderEgo)
									}
								})
							}
						}
						if busy {
							btn(tr("终止")).OnClick(func() {
								a.cancelCredential(rec.Spec)
								a.bump()
							})
						}
					})
				})
			}
		})
	})
}

// barCredentialRecoveryStrip renders a compact, non-intrusive inline recovery
// strip inside a .bar Detail page when any declared credential is in
// pending_login, expired, or error state.
func (a *app) barCredentialRecoveryStrip(sc store.Script, sp bar.Spec, scope string, compact bool) {
	if a.credMgr == nil || len(sp.Credentials) == 0 {
		return
	}
	ui.Dynamic(func() {
		a.trackUI()
		a.ensureBarCredsRegistered(sc.ID, sp.Credentials)
		statuses := a.credMgr.StatusMap(sp.Credentials)
		type attentionItem struct {
			spec   cred.Spec
			rec    cred.Record
			status cred.Status
			exp    cred.Explanation
		}
		var items []attentionItem
		for _, cs := range sp.Credentials {
			st := statuses[cs.ID]
			needsAttention := st.Status == cred.StatusPendingLogin || st.Status == cred.StatusExpired || st.Status == cred.StatusError || st.Expired
			if !needsAttention {
				continue
			}
			rec, _ := a.credMgr.Get(cs.ID)
			if rec.Spec.ID == "" {
				rec.Spec = cs
				rec.Status = st.Status
			}
			exp, _ := a.credMgr.Explain(cs.ID)
			items = append(items, attentionItem{spec: rec.Spec, rec: rec, status: st, exp: exp})
		}
		if len(items) == 0 {
			return
		}
		p := pal()
		tone := p.warn
		for _, it := range items {
			if it.status.Status == cred.StatusError || it.status.Status == cred.StatusExpired || it.status.Expired {
				tone = p.up
				break
			}
		}
		outerAttrs := []s.Attr{
			s.Width(s.Fill),
			s.Gap(6),
			s.NoShrink(true),
		}
		if scope == "win" {
			outerAttrs = append(outerAttrs, s.Padding(10, 14, 0, 14))
		} else {
			outerAttrs = append(outerAttrs, s.Padding(0, 0, 8, 0))
		}
		ui.Column().Key("cred-strip:" + sc.ID + ":" + scope).Style(outerAttrs...).Children(func() {
			for _, it := range items {
				it := it
				stText, stCol := a.credStatusBadge(p, it.status.Status)
				why, _ := credExplainText(it.rec, it.exp)
				uiBusy := a.isRefreshing("cred:" + it.spec.ID)
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(9, 12),
					s.Radius(10),
					s.Background(tone.Alpha(0.09)),
					s.BorderWidth(1),
					s.BorderColor(tone.Alpha(0.28)),
					s.Align(s.Center),
					s.Gap(10),
					s.Wrap(compact),
				).Children(func() {
					ui.Icon(icon("shield-alert")).Style(s.FontSize(14), s.TextColor(stCol), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
							ui.Text(credDisplayName(it.spec)).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.text))
							chip(stText, stCol, stCol.Alpha(0.14))
							if it.exp.BackoffRemainingSec > 0 {
								chip(fmt.Sprintf(tr("%d 秒后可重试"), it.exp.BackoffRemainingSec), p.warn, p.warn.Alpha(0.14))
							}
						})
						if why != "" {
							ui.Text(why).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
						}
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true), s.NoShrink(true)).Children(func() {
						if it.exp.BackoffRemainingSec > 0 {
							primaryBtn(tr("立即重试")).Key("strip-backoff:" + it.spec.ID).OnClick(func() {
								a.clearBackoffAndRetry(it.spec)
							})
						}
						if !isMobile() {
							loginLbl := tr("内置登录")
							loginProv := cred.ProviderWebView
							if it.spec.Provider == cred.ProviderEgo || it.spec.Provider == cred.ProviderCDP {
								loginLbl = tr("Ego/CDP 同步")
								loginProv = it.spec.Provider
							} else if it.spec.Provider == cred.ProviderBrowser {
								loginLbl = tr("浏览器授权")
								loginProv = cred.ProviderBrowser
							}
							if uiBusy {
								loginLbl = tr("登录中…")
							}
							if it.exp.BackoffRemainingSec == 0 {
								primaryBtn(loginLbl).Key("strip-login:" + it.spec.ID).OnClick(func() {
									if !uiBusy {
										a.acquireCredentialAsync(it.spec, loginProv)
									}
								})
							} else {
								btn(loginLbl).Key("strip-login:" + it.spec.ID).OnClick(func() {
									if !uiBusy {
										a.acquireCredentialAsync(it.spec, loginProv)
									}
								})
							}
							if loginProv != cred.ProviderEgo && loginProv != cred.ProviderCDP {
								btn(tr("Ego/CDP 同步")).Key("strip-ego:" + it.spec.ID).OnClick(func() {
									if !uiBusy {
										a.acquireCredentialAsync(it.spec, cred.ProviderEgo)
									}
								})
							}
						}
						btn(tr("去凭据管理")).Key("strip-manage:" + it.spec.ID).OnClick(func() {
							a.openCredentials()
						})
					})
				})
			}
		})
	})
}

func (a *app) credStatusBadge(p palette, st string) (string, s.Color) {
	switch st {
	case cred.StatusReady:
		return tr("已就绪"), p.down
	case cred.StatusAuthenticating:
		return tr("登录中…"), p.accent
	case cred.StatusPendingLogin:
		return tr("待用户登录"), p.warn
	case cred.StatusExpired:
		return tr("已过期"), p.warn
	case cred.StatusError:
		return tr("需重新登录"), p.up
	default:
		return tr("未配置"), p.muted
	}
}

func (a *app) credProvLabel(prov string) string {
	if i := slices.Index(credProvKeys, prov); i >= 0 {
		return tr(credProvLabels[i])
	}
	return prov
}

func (a *app) credentialsPage(compact bool) {
	p := pal()
	a.pageTracked("credentials", compact, func() {
		if compact {
			subheader(a, tr("凭据管理"), "", func() {
				if !a.credForm.open {
					primaryBtn(tr("+ 新建凭据")).OnClick(func() {
						a.resetNewCredForm()
						a.bump()
					})
				}
			})
		}

		var recs []cred.Record
		if a.credMgr != nil {
			recs = a.credMgr.List()
		}

		if a.credForm.note != "" && !a.credForm.open {
			chip(a.credForm.note, p.accent, p.accentSoft)
		}

		if len(recs) == 0 && !a.credForm.open {
			card().Children(func() {
				empty("log-in", tr("还没有凭据"), tr("在组件中声明凭据后会自动出现在这里，也可新建凭据。"))
			})
		}

		for _, rec := range recs {
			a.credCard(p, rec, compact)
		}
	})
}

func (a *app) credCard(p palette, rec cred.Record, compact bool) {
	sp := rec.Spec
	refKey := "cred:" + sp.ID
	uiBusy := a.isRefreshing(refKey)
	authBusy := a.credMgr != nil && a.credMgr.IsAuthenticating(sp.ID)
	busy := uiBusy || authBusy
	stText, stColor := a.credStatusBadge(p, rec.Status)
	expLabel, expKind := credExpirySummary(rec.Expired, rec.ExpiringSoon, rec.EarliestExpiresAt, time.Now())
	var exp cred.Explanation
	hasExp := false
	if a.credMgr != nil {
		exp, hasExp = a.credMgr.Explain(sp.ID)
	}

	card().Key("cred-card:"+sp.ID).Style(s.Padding(16), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
			iconBadge("log-in", stColor, 34)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text(credDisplayName(sp)).Style(s.FontWeight(s.Bold))
					chip(strings.ToUpper(sp.Type), p.muted, p.chip)
					chip(a.credProvLabel(sp.Provider), p.accent, p.accentSoft)
					chip(stText, stColor, stColor.Alpha(0.13))
					if expLabel != "" && (expKind == credExpiryExpired || expKind == credExpirySoon) {
						ec := credExpiryColor(p, expKind)
						c := chip(expLabel, ec, ec.Alpha(0.13))
						if len(rec.ExpiredCookieNames) > 0 {
							c.Tooltip(fmt.Sprintf(tr("过期 Cookie：%s"), strings.Join(rec.ExpiredCookieNames, ", ")))
						}
					} else if expLabel != "" {
						ui.Text(expLabel).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					}
					if sp.Account != "" {
						ui.Text("@"+sp.Account).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					}
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
					ui.Text(sp.ID).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(p.muted))
					if sp.Origin != "" {
						ui.Text(sp.Origin).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(p.muted))
					}
					if sp.SourcePlugin != "" && len(rec.UsedBy) == 0 {
						ui.Text(sp.SourcePlugin).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					}
				})
			})
			a.refreshIconButton("cred-spin:"+sp.ID, refKey, tr("登录状态"), 26, 14, true, p.hover, p.muted, p.accent, p.down, p.up, nil)
		})

		usedBy := rec.UsedBy
		if len(usedBy) == 0 && sp.SourcePlugin != "" {
			usedBy = []string{sp.SourcePlugin}
		}
		if len(usedBy) > 0 {
			names := make([]string, 0, len(usedBy))
			for _, cid := range usedBy {
				if sc, ok := a.store.Script(cid); ok {
					names = append(names, a.scriptDisplayName(sc))
				} else {
					names = append(names, cid)
				}
			}
			ui.Text(fmt.Sprintf(tr("用于 %s"), strings.Join(names, "、"))).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
		}

		if rec.HasSecret {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
				summary := ""
				if rec.CookieCount > 0 {
					summary = fmt.Sprintf(tr("已保存 %d 条授权 Cookie（%s）"), rec.CookieCount, strings.Join(rec.CookieNames, ", "))
				} else if rec.TokenPreview != "" {
					summary = tr("已保存凭据摘要：") + rec.TokenPreview
				}
				if summary != "" {
					ui.Text(summary).Style(s.FontSize(fsSmall), s.TextColor(p.text))
				}
				if rec.UpdatedAt > 0 {
					ui.Text(fmtTime(rec.UpdatedAt)).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
				}
			})
			if len(rec.ExpiredCookieNames) > 0 {
				ui.Text(fmt.Sprintf(tr("过期 Cookie：%s"), strings.Join(rec.ExpiredCookieNames, ", "))).
					Style(s.FontSize(fsTiny), s.TextColor(p.up))
			}
		} else {
			ui.Text(tr("尚未登录或导入凭据")).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
		}

		// Explain diagnostics block for non-missing, error, backoff, expiring, or network-error states.
		showExplain := hasExp && (rec.Status != cred.StatusMissing || exp.BackoffRemainingSec > 0 || rec.LastError != "" || (exp.LastEvent != nil && exp.LastEvent.Outcome == "network_error"))
		if showExplain {
			why, recommend := credExplainText(rec, exp)
			if why != "" || recommend != "" || exp.BackoffRemainingSec > 0 {
				diagCol := p.muted
				if rec.Status == cred.StatusError || rec.Status == cred.StatusExpired || rec.Expired {
					diagCol = p.up
				} else if rec.Status == cred.StatusPendingLogin || rec.ExpiringSoon || exp.BackoffRemainingSec > 0 {
					diagCol = p.warn
				}
				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Background(p.chip), s.Gap(4)).Children(func() {
					if why != "" {
						ui.Text(why).Style(s.FontSize(fsTiny), s.TextColor(diagCol))
					}
					if recommend != "" {
						ui.Text(recommend).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					}
					if exp.BackoffRemainingSec > 0 {
						ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							chip(fmt.Sprintf(tr("%d 秒后可重试"), exp.BackoffRemainingSec), p.warn, p.warn.Alpha(0.14))
							primaryBtn(tr("立即重试")).Key("cred-clear-backoff:" + sp.ID).OnClick(func() {
								a.clearBackoffAndRetry(sp)
							})
						})
					}
				})
			}
		} else if rec.LastError != "" {
			ui.Text(rec.LastError).Style(s.FontSize(fsTiny), s.TextColor(p.up))
		}

		if handoffURL := a.credBrowserURL[sp.ID]; handoffURL != "" {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				chip(tr("等待系统浏览器完成授权或粘贴凭据回传"), p.accent, p.accentSoft)
				btn(tr("打开本地回传页")).OnClick(func() {
					if a.win != nil {
						_ = mygo.Shell.OpenExternal(handoffURL)
					}
				})
				if busy {
					btn(tr("终止")).Key("cred-cancel-banner:" + sp.ID).OnClick(func() {
						a.cancelCredential(sp)
						a.bump()
					})
				}
			})
		}

		// Provider-aware action button order.
		renderWebViewBtn := func(primary bool) {
			if isMobile() {
				return
			}
			lbl := tr("内置登录")
			if uiBusy {
				lbl = tr("登录中…")
			}
			// btn/primaryBtn mount immediately into the parent; choose one branch
			// instead of creating a plain button and then replacing the variable.
			onLogin := func() {
				if !uiBusy {
					a.acquireCredentialAsync(sp, cred.ProviderWebView)
				}
			}
			if primary {
				primaryBtn(lbl).OnClick(onLogin)
			} else {
				btn(lbl).OnClick(onLogin)
			}
		}
		renderBrowserBtn := func(primary bool) {
			if isMobile() {
				return
			}
			lbl := tr("浏览器授权")
			if primary && uiBusy {
				lbl = tr("登录中…")
			}
			onBrowser := func() {
				if !uiBusy {
					a.acquireCredentialAsync(sp, cred.ProviderBrowser)
				}
			}
			if primary {
				primaryBtn(lbl).OnClick(onBrowser)
			} else {
				btn(lbl).OnClick(onBrowser)
			}
		}
		renderEgoBtn := func(primary bool) {
			if isMobile() {
				return
			}
			lbl := tr("Ego/CDP 同步")
			if primary && uiBusy {
				lbl = tr("登录中…")
			}
			prov := cred.ProviderEgo
			if sp.Provider == cred.ProviderCDP {
				prov = cred.ProviderCDP
			}
			onEgo := func() {
				if !uiBusy {
					a.acquireCredentialAsync(sp, prov)
				}
			}
			if primary {
				primaryBtn(lbl).OnClick(onEgo)
			} else {
				btn(lbl).OnClick(onEgo)
			}
		}
		renderImportBtn := func(primary bool) {
			impLbl := tr("手动导入")
			if a.credForm.importID == sp.ID {
				impLbl = tr("收起导入")
			}
			onImport := func() {
				if a.credForm.importID == sp.ID {
					a.credForm.importID = ""
				} else {
					a.credForm.importID = sp.ID
					a.credForm.importFmtIdx = 0
					a.credForm.importText = ""
					a.credForm.importUser = ""
					a.credForm.importPass = ""
					a.credForm.importHName = sp.HeaderName
					a.credForm.importHPref = sp.HeaderPrefix
				}
				a.bump()
			}
			if primary {
				primaryBtn(impLbl).OnClick(onImport)
			} else {
				btn(impLbl).OnClick(onImport)
			}
		}
		renderEditBtn := func() {
			btn(tr("编辑")).OnClick(func() {
				a.editCredRecord(rec)
				a.bump()
			})
		}

		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			switch {
			case sp.Provider == cred.ProviderEgo || sp.Provider == cred.ProviderCDP:
				renderEgoBtn(true)
				if busy {
					btn(tr("终止")).Key("cred-cancel:" + sp.ID).OnClick(func() {
						a.cancelCredential(sp)
						a.bump()
					})
				}
				renderWebViewBtn(false)
				renderBrowserBtn(false)
				renderImportBtn(false)
				renderEditBtn()
			case sp.Provider == cred.ProviderManual || sp.Type == cred.TypeHeader:
				renderImportBtn(true)
				renderEditBtn()
				if busy {
					btn(tr("终止")).Key("cred-cancel:" + sp.ID).OnClick(func() {
						a.cancelCredential(sp)
						a.bump()
					})
				}
				renderWebViewBtn(false)
				renderBrowserBtn(false)
				renderEgoBtn(false)
			case sp.Provider == cred.ProviderBrowser:
				renderBrowserBtn(true)
				if busy {
					btn(tr("终止")).Key("cred-cancel:" + sp.ID).OnClick(func() {
						a.cancelCredential(sp)
						a.bump()
					})
				}
				renderWebViewBtn(false)
				renderEgoBtn(false)
				renderImportBtn(false)
				renderEditBtn()
			default:
				renderWebViewBtn(true)
				if busy {
					btn(tr("终止")).Key("cred-cancel:" + sp.ID).OnClick(func() {
						a.cancelCredential(sp)
						a.bump()
					})
				}
				renderBrowserBtn(false)
				renderEgoBtn(false)
				renderImportBtn(false)
				renderEditBtn()
			}

			if rec.HasSecret {
				btn(tr("清空")).OnClick(func() {
					if a.credMgr == nil {
						return
					}
					if err := a.credMgr.ClearSecret(sp.ID); err != nil {
						a.credForm.note = err.Error()
					} else {
						a.clearCredWebViewSession(sp)
						a.credForm.note = tr("已清空凭据 ") + sp.ID
					}
					a.bump()
				})
			}
			delLbl := tr("删除")
			if a.credForm.confirm == sp.ID {
				delLbl = tr("确认删除")
			}
			btn(delLbl).OnClick(func() {
				if a.credMgr == nil {
					return
				}
				if a.credForm.confirm == sp.ID {
					_ = a.credMgr.Delete(sp.ID)
					a.clearCredWebViewSession(sp)
					a.credForm.confirm = ""
					a.credForm.note = tr("已删除凭据 ") + sp.ID
				} else {
					a.credForm.confirm = sp.ID
				}
				a.bump()
			})
		})

		if a.credForm.importID == sp.ID {
			a.credImportPanel(p, sp, compact)
		}

		// Collapsible recent redacted diagnostic history.
		if a.credMgr != nil {
			if hist := a.credMgr.History(sp.ID, 8); len(hist) > 0 {
				isOpen := a.credForm.historyOpen != nil && a.credForm.historyOpen[sp.ID]
				hLbl := fmt.Sprintf(tr("最近记录 (%d)"), len(hist))
				if isOpen {
					hLbl = tr("收起记录")
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					btn(hLbl).Key("cred-hist-toggle:" + sp.ID).OnClick(func() {
						if a.credForm.historyOpen == nil {
							a.credForm.historyOpen = map[string]bool{}
						}
						a.credForm.historyOpen[sp.ID] = !isOpen
						a.bump()
					})
				})
				if isOpen {
					ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(p.chip), s.Gap(6)).Children(func() {
						for idx, ev := range hist {
							ocCol := credOutcomeColor(p, ev.Outcome)
							ts := ""
							if ev.Timestamp > 0 {
								ts = time.UnixMilli(ev.Timestamp).Format("01-02 15:04:05")
							}
							metaParts := []string{}
							if ev.Trigger != "" {
								metaParts = append(metaParts, ev.Trigger)
							}
							if ev.Method != "" {
								metaParts = append(metaParts, ev.Method)
							}
							if ev.HTTPStatus > 0 {
								metaParts = append(metaParts, fmt.Sprintf("HTTP %d", ev.HTTPStatus))
							}
							detail := firstNonEmpty(ev.Error, firstNonEmpty(ev.FailureDetail, ev.RedirectHost))
							ui.Row().Key(fmt.Sprintf("cred-hist:%s:%d", sp.ID, idx)).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
								if ts != "" {
									ui.Text(ts).Style(s.FontSize(fsTiny), s.FontFeatures("tnum"), s.TextColor(p.muted), s.NoShrink(true))
								}
								chip(credOutcomeLabel(ev.Outcome), ocCol, ocCol.Alpha(0.13))
								for _, mp := range metaParts {
									ui.Text(mp).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
								}
								if detail != "" {
									ui.Text(detail).Style(s.FontSize(fsTiny), s.TextColor(p.text), s.Grow(1), s.MinWidth(0))
								}
							})
						}
					})
				}
			}
		}
	})
}

func (a *app) credImportPanel(p palette, sp cred.Spec, compact bool) {
	f := &a.credForm
	w := float32(420)
	if compact {
		w = 290
	}
	fmtLabels := make([]string, len(credImportNames))
	for i, lbl := range credImportNames {
		fmtLabels[i] = tr(lbl)
	}
	formatKey := credImportKeys[clampIndex(f.importFmtIdx, len(credImportKeys))]

	ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Radius(10), s.Background(p.chip), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(tr("导入格式")).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			dropdown(&f.importFmtIdx, a.bump, fmtLabels...)
		})

		if formatKey == cred.ImportBasic {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				textInput(&f.importUser, tr("用户名")).Style(s.Width(180))
				passwordInput(&f.importPass, tr("密码")).Style(s.Width(180))
			})
		} else {
			if formatKey == cred.ImportToken {
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					textInput(&f.importHName, tr("请求头名（默认 Authorization）")).Style(s.Width(200))
					textInput(&f.importHPref, tr("前缀（如 Bearer ）")).Style(s.Width(160))
				})
			}
			ph := tr("粘贴 Cookie 字符串、curl 命令、Netscape cookies.txt 或 Token 值")
			textArea(&f.importText, ph, 4).Key("cred-imp-ta:"+sp.ID).Style(s.Font("monospace"), s.FontSize(fsSmall), s.Width(w))
		}

		ui.Row().Style(s.Gap(8)).Children(func() {
			primaryBtn(tr("保存并加密")).OnClick(func() {
				if a.credMgr == nil {
					return
				}
				_, err := a.credMgr.ImportManual(sp.ID, formatKey, f.importText, f.importUser, f.importPass, f.importHName, f.importHPref)
				if err != nil {
					f.note = err.Error()
				} else {
					f.importID = ""
					f.importText = ""
					f.importUser = ""
					f.importPass = ""
					f.note = fmt.Sprintf(tr("凭据 %s 已导入并加密保存"), credDisplayName(sp))
				}
				a.bump()
			})
			btn(tr("取消")).OnClick(func() {
				f.importID = ""
				a.bump()
			})
		})
	})
}

func (a *app) credEditFormCard(compact bool) {
	f := &a.credForm
	if !f.open {
		return
	}
	p := pal()
	title := tr("新建凭据")
	submitLabel := tr("创建凭据")
	if f.editing != "" {
		title = tr("编辑凭据")
		submitLabel = tr("保存修改")
	}
	provLabels := make([]string, len(credProvLabels))
	for i, lbl := range credProvLabels {
		provLabels[i] = tr(lbl)
	}

	credType := credTypeKeys[clampIndex(f.typeIdx, len(credTypeKeys))]
	provKey := credProvKeys[clampIndex(f.providerIdx, len(credProvKeys))]
	isCookie := credType == cred.TypeCookie
	isHeader := credType == cred.TypeHeader
	isManual := provKey == cred.ProviderManual
	isCDP := provKey == cred.ProviderCDP

	tipField := func(name, tip string, control func()) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				lbl := label(name)
				if tip != "" {
					lbl.Tooltip(tip)
					if ic := icon("info"); ic != nil {
						ui.Icon(ic).Style(s.FontSize(12), s.TextColor(p.faint)).Tooltip(tip)
					}
				}
			})
			control()
		})
	}

	winW, winH := a.width, a.height
	if winW <= 0 {
		winW = 960
	}
	if winH <= 0 {
		winH = 760
	}
	modalW := clampF(winW-64, 340, 500)
	maxH := clampF(winH-64, 360, 720)
	padSide := float32(22)
	if compact {
		modalW = max(winW-24, 280)
		maxH = max(winH-32, 320)
		padSide = 16
	}

	closeForm := func() {
		f.open = false
		f.editing = ""
		a.bump()
	}

	paperModal(&f.open, closeForm, modalW, maxH, title, compact, func(_ ui.Element) {
		ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Padding(18, padSide), s.Gap(14)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(title).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text), s.Grow(1))
				ghostIconBtn(icon("x"), tr("关闭"), false).OnClick(closeForm)
			})
			ui.ScrollView().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					tipField(tr("名称"), "", func() {
						textInput(&f.name, tr("例如 GitHub")).Style(s.Width(s.Fill))
					})
					tipField(tr("凭据类型"), "", func() {
						segmented(&f.typeIdx, a.bump, credTypeLabels...)
					})
					if isHeader {
						ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								tipField(tr("请求头名称"), "", func() {
									textInput(&f.headerName, "X-API-Key").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
							})
							ui.Column().Style(s.Width(130), s.NoShrink(true)).Children(func() {
								tipField(tr("前缀"), tr("可选，如 Bearer "), func() {
									textInput(&f.headerPrefix, "").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
							})
						})
					}
					tipField(tr("网站地址"), tr("用于自动匹配请求并作为默认登录页"), func() {
						textInput(&f.origin, "https://example.com").
							Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
							Style(s.Width(s.Fill))
					})
					tipField(tr("登录方式"), "", func() {
						dropdown(&f.providerIdx, a.bump, provLabels...).Style(s.Width(s.Fill))
					})
					if isCDP {
						tipField(tr("调试地址"), tr("留空默认 http://127.0.0.1:9222"), func() {
							textInput(&f.cdpURL, "http://127.0.0.1:9222").
								Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
								Style(s.Width(s.Fill))
						})
					}

					advLabel := tr("高级选项")
					advIcon := icon("chevron-right")
					if f.advancedOpen {
						advIcon = lucideChevronDown()
					}
					ui.ButtonBase().Style(
						s.Height(28), s.Padding(0, 6), s.Radius(radControl), s.Gap(6),
						s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)),
					).OnClick(func() {
						f.advancedOpen = !f.advancedOpen
						a.bump()
					}).Children(func() {
						if advIcon != nil {
							ui.Icon(advIcon).Style(s.FontSize(13), s.TextColor(p.muted))
						}
						ui.Text(advLabel).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.muted))
					})

					if f.advancedOpen {
						ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(4, 0, 0, 0)).Children(func() {
							if f.editing == "" {
								tipField(tr("标识"), tr("留空自动生成；仅支持小写字母、数字和连字符"), func() {
									textInput(&f.id, "github").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
							} else {
								tipField(tr("标识"), "", func() {
									ui.Text(f.id).Style(s.Font("monospace"), s.FontSize(fsSmall), s.TextColor(p.muted))
								})
							}
							tipField(tr("账号"), tr("用于隔离同一站点的多账号登录会话"), func() {
								textInput(&f.account, tr("例如 work / personal")).
									Capitalize(ui.CapitalizeNone).Autocorrect(false).
									Style(s.Width(s.Fill))
							})
							tipField(tr("匹配域名"), tr("除网站地址外额外匹配的域名，多个用逗号分隔"), func() {
								textInput(&f.domains, ".example.com").
									Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
									Style(s.Width(s.Fill))
							})
							if isCookie {
								tipField(tr("提取 Cookie"), tr("留空保留全部 Cookie；多个用逗号分隔"), func() {
									textInput(&f.pickCookies, "session, csrf_token").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
							}
							if !isManual {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
									lbl := ui.Text(tr("后台静默刷新")).Style(s.FontSize(fsSmall), s.FontWeight(600), s.TextColor(p.muted)).Tooltip(tr("凭据失效时先尝试后台自动续期，失败后再提示登录"))
									_ = lbl
									ui.Spacer()
									toggle(&f.recoverSilent, a.bump)
								})
								tipField(tr("登录页面"), tr("留空时使用网站地址；支持 {callbackUrl} 与 {state}"), func() {
									textInput(&f.loginURL, "https://example.com/login").
										Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
								tipField(tr("登录完成地址包含"), tr("跳转 URL 包含该片段时判定为登录完成"), func() {
									textInput(&f.readyURL, "/dashboard").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(s.Fill))
								})
								if isCookie {
									tipField(tr("登录完成必需 Cookie"), tr("出现指定 Cookie 时判定为登录完成，多个用逗号分隔"), func() {
										textInput(&f.readyCookies, "session_id").
											Capitalize(ui.CapitalizeNone).Autocorrect(false).
											Style(s.Width(s.Fill))
									})
								}
								tipField(tr("自动刷新状态码"), tr("请求返回这些状态码时自动重新登录，多个用逗号分隔"), func() {
									textInput(&f.refreshOn, "401,403").
										Capitalize(ui.CapitalizeNone).Autocorrect(false).
										Style(s.Width(160))
								})
							}
						})
					}
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Justify(s.End), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
				btn(tr("取消")).OnClick(closeForm)
				primaryBtn(submitLabel).OnClick(func() {
					a.saveCredForm()
					a.bump()
				})
			})
		})
	})
}
