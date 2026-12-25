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
)

type credForm struct {
	open    bool
	editing string
	confirm string
	note    string

	id           string
	name         string
	typeIdx      int
	origin       string
	domains      string
	pickCookies  string
	providerIdx  int
	loginURL     string
	readyURL     string
	readyCookies string
	refreshOn    string
	headerName   string
	headerPrefix string
	cdpURL       string

	importID     string
	importFmtIdx int
	importText   string
	importUser   string
	importPass   string
	importHName  string
	importHPref  string
}

var (
	credTypeKeys    = []string{cred.TypeCookie, cred.TypeBearer, cred.TypeToken, cred.TypeBasic, cred.TypeHeader}
	credTypeLabels  = []string{"Cookie", "Bearer", "Token", "Basic Auth", "Header"}
	credProvKeys    = []string{cred.ProviderWebView, cred.ProviderBrowser, cred.ProviderManual, cred.ProviderEgo, cred.ProviderCDP}
	credProvLabels  = []string{"内置登录窗", "系统浏览器", "手动导入", "Ego 会话", "CDP 调试口"}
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
		if a.credMgr != nil {
			if rec, ok := a.credMgr.Get(credID); ok && rec.Status == cred.StatusReady && rec.HasSecret {
				ready = true
			}
			if !a.credMgr.IsAuthenticating(credID) && a.credBrowserURL != nil {
				delete(a.credBrowserURL, credID)
			}
		}
		if !ready {
			// Clear the previous account's displayed data without initiating a
			// new login when the user explicitly signs out.
			if ev.Source == "clear" {
				for _, inst := range a.barInsts {
					if inst != nil && len(inst.Spec().Sources) != 0 {
						inst.RefreshRender()
					}
				}
			}
			if a.settingsWin != nil {
				a.settingsWin.Update(func() {})
			}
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
				matched := false
				for _, cs := range sp.Credentials {
					if cs.ID == credID {
						matched = true
						break
					}
				}
				if matched {
					if inst, ok := a.barInsts[sc.ID]; ok && inst != nil {
						inst.SyncCredentials()
						if !skipSelfRefresh || sc.ID != ev.SourcePlugin {
							inst.Refresh()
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
	if a.isRefreshing(refKey) || a.credMgr.IsAuthenticating(sp.ID) {
		return
	}
	if providerOverride != "" {
		sp.Provider = providerOverride
	}
	a.beginRefresh(refKey, 1)
	run := func() {
		_, err := a.credMgr.Acquire(context.Background(), sp, 0, true)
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
		Type:         credTypeKeys[clampIndex(f.typeIdx, len(credTypeKeys))],
		Origin:       strings.TrimSpace(f.origin),
		Provider:     credProvKeys[clampIndex(f.providerIdx, len(credProvKeys))],
		LoginURL:     strings.TrimSpace(f.loginURL),
		HeaderName:   strings.TrimSpace(f.headerName),
		HeaderPrefix: f.headerPrefix,
		CDPURL:       strings.TrimSpace(f.cdpURL),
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
			subheader(a, tr("凭据管理"), tr("统一管理插件与菜单栏组件的登录态、Token 与 Cookie；敏感凭据使用 AES-256-GCM 加密并通过系统钥匙串保存"), func() {
				if !a.credForm.open {
					primaryBtn(tr("+ 新建凭据")).OnClick(func() {
						a.credForm.open = true
						a.credForm.editing = ""
						a.credForm.id = ""
						a.credForm.name = ""
						a.credForm.origin = ""
						a.credForm.domains = ""
						a.credForm.pickCookies = ""
						a.credForm.loginURL = ""
						a.credForm.readyURL = ""
						a.credForm.readyCookies = ""
						a.credForm.refreshOn = "401,403"
						a.credForm.typeIdx = 0
						a.credForm.providerIdx = 0
						a.credForm.headerName = ""
						a.credForm.headerPrefix = ""
						a.credForm.cdpURL = ""
						a.bump()
					})
				}
			})
		}

		hint(tr("内置登录窗为每个凭据提供独立隔离会话，支持多步骤单点登录与弹窗跳转；保存后凭据通过系统钥匙串 AES-256-GCM 加密持久化。"))

		var recs []cred.Record
		backendName := "keychain"
		if a.credMgr != nil {
			recs = a.credMgr.List()
			backendName = a.credMgr.BackendName()
		}
		backendLabel := tr("系统钥匙串（Keychain + AES-256-GCM）")
		if backendName == "file-encrypted" {
			backendLabel = tr("本机加密库（AES-256-GCM）")
		} else if backendName == "memory" {
			backendLabel = tr("内存加密会话")
		}

		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			chip(backendLabel, p.accent, p.accentSoft)
			if compact && len(recs) > 0 {
				ready := 0
				for _, r := range recs {
					if r.Status == cred.StatusReady && r.HasSecret {
						ready++
					}
				}
				chip(fmt.Sprintf(tr("已就绪 %d / 共 %d"), ready, len(recs)), p.down, p.down.Alpha(0.12))
			}
		})

		if a.credForm.note != "" {
			chip(a.credForm.note, p.accent, p.accentSoft)
		}

		if len(recs) == 0 && !a.credForm.open {
			card().Children(func() {
				empty("log-in", tr("还没有凭据"), tr("脚本在 meta().credentials 或 .bar 在 <credentials> 中声明后会自动出现在这里，也可点击右上角手动新建。"))
			})
		}

		for _, rec := range recs {
			a.credCard(p, rec, compact)
		}

		if a.credForm.open {
			a.credEditFormCard(compact)
		}
	})
}

func (a *app) credCard(p palette, rec cred.Record, compact bool) {
	sp := rec.Spec
	refKey := "cred:" + sp.ID
	busy := a.isRefreshing(refKey) || (a.credMgr != nil && a.credMgr.IsAuthenticating(sp.ID))
	stText, stColor := a.credStatusBadge(p, rec.Status)

	card().Key("cred-card:"+sp.ID).Style(s.Padding(16), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
			iconBadge("log-in", stColor, 34)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text(credDisplayName(sp)).Style(s.FontWeight(s.Bold))
					chip(strings.ToUpper(sp.Type), p.muted, p.chip)
					chip(a.credProvLabel(sp.Provider), p.accent, p.accentSoft)
					chip(stText, stColor, stColor.Alpha(0.13))
				})
				metaLine := "id " + sp.ID + " · " + sp.Origin
				if sp.SourcePlugin != "" {
					metaLine += " · " + sp.SourcePlugin
				}
				ui.Text(metaLine).Style(s.Font("monospace"), s.FontSize(fsTiny), s.TextColor(p.muted))
			})
			a.refreshIconButton("cred-spin:"+sp.ID, refKey, tr("登录状态"), 26, 14, true, p.hover, p.muted, p.accent, p.down, p.up, nil)
		})

		if rec.HasSecret {
			summary := ""
			if rec.CookieCount > 0 {
				summary = fmt.Sprintf(tr("已保存 %d 条授权 Cookie（%s）"), rec.CookieCount, strings.Join(rec.CookieNames, ", "))
			} else if rec.TokenPreview != "" {
				summary = tr("已保存凭据摘要：") + rec.TokenPreview
			}
			if rec.UpdatedAt > 0 {
				summary += " · " + fmtTime(rec.UpdatedAt)
			}
			ui.Text(summary).Style(s.FontSize(fsSmall), s.TextColor(p.text))
		} else {
			ui.Text(tr("尚未导入或登录获取凭据；遇到 401/403 时将自动拉起预设认证方式。")).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
		}

		if rec.LastError != "" {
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

		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			if !isMobile() {
				wvLbl := tr("内置登录")
				if busy {
					wvLbl = tr("登录中…")
				}
				primaryBtn(wvLbl).OnClick(func() {
					if !busy {
						a.acquireCredentialAsync(sp, cred.ProviderWebView)
						a.bump()
					}
				})
				btn(tr("浏览器授权")).OnClick(func() {
					if !busy {
						a.acquireCredentialAsync(sp, cred.ProviderBrowser)
						a.bump()
					}
				})
				btn(tr("Ego/CDP 同步")).OnClick(func() {
					if !busy {
						a.acquireCredentialAsync(sp, cred.ProviderEgo)
						a.bump()
					}
				})
			}
			if busy {
				btn(tr("终止")).Key("cred-cancel:" + sp.ID).OnClick(func() {
					a.cancelCredential(sp)
					a.bump()
				})
			}

			impLbl := tr("手动导入")
			if a.credForm.importID == sp.ID {
				impLbl = tr("收起导入")
			}
			btn(impLbl).OnClick(func() {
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
			})
			btn(tr("编辑")).OnClick(func() {
				a.editCredRecord(rec)
				a.bump()
			})
			if rec.HasSecret {
				btn(tr("清空")).OnClick(func() {
					if a.credMgr == nil {
						return
					}
					if err := a.credMgr.ClearSecret(sp.ID); err != nil {
						a.credForm.note = err.Error()
					} else {
						if a.win != nil {
							_ = mygo.NewSession("cred-" + sp.ID).ClearData(mygo.SiteDataAll)
						}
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
					if a.win != nil {
						_ = mygo.NewSession("cred-" + sp.ID).ClearData(mygo.SiteDataAll)
					}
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
	w := float32(400)
	if compact {
		w = 290
	}
	title := tr("新建凭据")
	if f.editing != "" {
		title = tr("编辑凭据")
	}
	provLabels := make([]string, len(credProvLabels))
	for i, lbl := range credProvLabels {
		provLabels[i] = tr(lbl)
	}

	sectionTitle(title)
	card().Style(s.Padding(18), s.Gap(12)).Children(func() {
		field(tr("名称"), "", func() {
			textInput(&f.name, tr("例如 Token Hub")).Style(s.Width(w))
		})
		if f.editing == "" {
			field("id", tr("留空则自动生成；小写字母、数字和连字符"), func() {
				textInput(&f.id, "token-hub").Style(s.Width(w))
			})
		} else {
			field("id", "", func() {
				ui.Text(f.id).Style(s.Font("monospace"), s.TextColor(pal().muted))
			})
		}
		field(tr("凭据类型"), "", func() {
			segmented(&f.typeIdx, a.bump, credTypeLabels...)
		})
		field(tr("目标源站 Origin（可选）"), tr("用于自动附加请求凭据、默认登录页及模板插值；支持留空并配合下方域名匹配"), func() {
			textInput(&f.origin, "https://token-hub.alibaba-inc.com").
				Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
				Style(s.Width(w))
		})
		field(tr("匹配域名（可选，逗号分隔）"), tr("除 Origin 外允许匹配附加凭据的域名或子域，如 .alibaba-inc.com"), func() {
			textInput(&f.domains, ".example.com").
				Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
				Style(s.Width(w))
		})
		field(tr("提取 Cookie 名（可选，逗号分隔）"), tr("留空保留登录会话中的全部 Cookie，也可指定需要的 Cookie 名"), func() {
			textInput(&f.pickCookies, "SSO_TOKEN, csrf_token").
				Capitalize(ui.CapitalizeNone).Autocorrect(false).
				Style(s.Width(w))
		})
		field(tr("认证提供器"), "", func() {
			dropdown(&f.providerIdx, a.bump, provLabels...)
		})
		field(tr("登录地址 Login URL（可选）"), tr("留空时使用 Origin；支持 {callbackUrl} 与 {state}"), func() {
			textInput(&f.loginURL, "https://token-hub.alibaba-inc.com/bridge/usage/credits").
				Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).
				Style(s.Width(w))
		})
		field(tr("完成判定 URL 包含（可选）"), "", func() {
			textInput(&f.readyURL, "/bridge/").Style(s.Width(w))
		})
		field(tr("完成判定必需 Cookie 名（可选，逗号分隔）"), "", func() {
			textInput(&f.readyCookies, "token-portal-bridge_SSO_TOKEN_V3").Style(s.Width(w))
		})
		field(tr("触发自动刷新的 HTTP 状态码"), "", func() {
			textInput(&f.refreshOn, "401,403").Style(s.Width(160))
		})
		field(tr("CDP 调试地址（可选）"), tr("默认 http://127.0.0.1:9222"), func() {
			textInput(&f.cdpURL, "http://127.0.0.1:9222").Style(s.Width(w))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			primaryBtn(tr("保存")).OnClick(func() {
				a.saveCredForm()
				a.bump()
			})
			btn(tr("取消")).OnClick(func() {
				f.open = false
				f.editing = ""
				a.bump()
			})
		})
	})
}
