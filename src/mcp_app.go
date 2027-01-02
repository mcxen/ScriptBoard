package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/store"
)

// The MCP server runs inside the app, so that an assistant's changes reach the
// plugin folder the app is watching. It follows the settings: off, or
// listening on the port, on this computer or on the network, behind a key.

type mcpRunner struct {
	mu   sync.Mutex
	srv  *http.Server
	port string
	err  string
}

// copyText puts text on the clipboard. UI handlers use the window context's
// clipboard so headless testers write to their own clipboard instead of
// blocking on the native main loop. Tests replace it.
var copyText = func(text string) {
	if setClipboardViaContext(text) {
		return
	}
	mygo.Clipboard.WriteText(text)
}

func setClipboardViaContext(text string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	c := ui.Current()
	c.Clipboard().SetText(text)
	return true
}

// status is what the settings page says about the server.
func (r *mcpRunner) status(m store.MCPSettings) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.srv != nil:
		return tr("正在监听端口 ") + r.port
	case r.err != "":
		return tr("没有启动：") + r.err
	case !m.Enabled:
		return tr("已关闭")
	}
	return tr("正在启动…")
}

// apply makes the server match the settings: stopped when off, else
// listening (sharing the unified gateway with SB Data Fabric when on the same port).
func (a *app) applyMCP() {
	a.applyGateway()
}

func (r *mcpRunner) stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.srv != nil {
		_ = r.srv.Close()
		r.srv = nil
	}
}

// saveMCP stores the MCP settings and makes the server match them.
func (a *app) saveMCP(m store.MCPSettings) {
	st := a.store.Settings()
	st.MCP = m
	if err := a.store.SetSettings(st); err != nil {
		a.mcpNote = err.Error()
		a.bump()
		return
	}
	a.set.MCP = m
	a.applyMCP()
	a.bump()
}

// connectURL is the address a client should use: the public address when one
// is set, else this computer's address on the network when the server listens
// there, else this computer.
func connectURL(m store.MCPSettings) string {
	if u := strings.TrimSpace(m.PublicURL); u != "" {
		if !strings.HasSuffix(u, "/mcp") {
			u = strings.TrimRight(u, "/") + "/mcp"
		}
		return u
	}
	host := "127.0.0.1"
	if m.LAN {
		if ip := lanAddress(); ip != "" {
			host = ip
		}
	}
	return fmt.Sprintf("http://%s:%d/mcp", host, m.PortOrDefault())
}

func lanAddress() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil && !ipnet.IP.IsLoopback() && !ipnet.IP.IsLinkLocalUnicast() {
			return ipnet.IP.String()
		}
	}
	return ""
}

// mcpPrompt is the whole prompt for an assistant: where the server is, the
// key and the tools. It is copied from the settings page.
func mcpPrompt(m store.MCPSettings) string {
	var b strings.Builder
	b.WriteString(tr("帮我创建一个符合我个人工作流的 ScriptBoard 新组件。") + "\n\n")
	fmt.Fprintf(&b, tr("服务器地址：%s\n"), connectURL(m))
	b.WriteString(tr("传输方式：HTTP，每次请求 POST 一条 JSON-RPC 消息\n"))
	fmt.Fprintf(&b, tr("认证：每次请求都带上这个请求头：\n  Authorization: Bearer %s\n\n"), m.Key)
	b.WriteString(tr("工具：\n"))
	for _, t := range mcpsvc.AllTools() {
		fmt.Fprintf(&b, "- %s：%s\n", t.Name, t.Description)
	}
	b.WriteString(tr("\n先用 bar_design_brief 确认用途、数据源和展示位置。JS 组件请参考 plugin_guide，用 script_check 和 script_run 验证。BAR 组件请参考 bar_guide 和 bar_templates，用 bar_check、bar_run 和 bar_preview 检查明暗主题。\n"))
	b.WriteString(sbaAuthoringHint() + "\n")
	if m.ReadOnly {
		b.WriteString(tr("\n这个服务器是只读的：只有读取类的工具可用。\n"))
	}
	return b.String()
}

// claudeCodeCommand adds the server to Claude Code.
func claudeCodeCommand(m store.MCPSettings) string {
	return fmt.Sprintf("claude mcp add --transport http scriptboard %s --header \"Authorization: Bearer %s\"", connectURL(m), m.Key)
}

// httpConfig is the entry a client that connects to an address takes.
func httpConfig(m store.MCPSettings) string {
	return fmt.Sprintf("{\n  \"mcpServers\": {\n    \"scriptboard\": {\n      \"type\": \"http\",\n      \"url\": %q,\n      \"headers\": { \"Authorization\": %q }\n    }\n  }\n}", connectURL(m), "Bearer "+m.Key)
}

// stdioConfig is the entry a client that starts a program takes: this app,
// run with --mcp-stdio.
func stdioConfig() string {
	exe, err := os.Executable()
	if err != nil {
		exe = "scriptboard"
	}
	return fmt.Sprintf("{\n  \"mcpServers\": {\n    \"scriptboard\": {\n      \"command\": %q,\n      \"args\": [\"--mcp-stdio\"]\n    }\n  }\n}", exe)
}

// maskedKey shows the start and the end of a key, so it can be told apart.
func maskedKey(key string) string {
	if key == "" {
		return tr("还没有密钥")
	}
	if len(key) <= 10 {
		return key
	}
	return key[:4] + "…" + key[len(key)-6:]
}

// mcpGroups are the settings groups of the MCP server.
func (a *app) mcpGroups(compact, titled bool) {
	m := a.store.Settings().MCP
	on := m.Enabled
	lan, ro := m.LAN, m.ReadOnly
	if a.mcpPort == "" {
		a.mcpPort = strconv.Itoa(m.PortOrDefault())
		a.mcpPublic = m.PublicURL
	}
	w := float32(240)
	if compact {
		w = 170
	}

	mcpNote := tr("允许 AI 助手读写本地插件，需携带密钥")
	if m.Enabled || a.mcp.err != "" {
		mcpNote = a.mcp.status(m)
	}
	rows := []row{
		{title: tr("开启 MCP 服务器"), note: mcpNote, swOn: &on, swChange: func() {
			m.Enabled = on
			if on && m.Key == "" {
				m.Key = mcpsvc.NewKey()
			}
			a.saveMCP(m)
		}},
	}
	// The rest matters once the server is on.
	if m.Enabled {
		rows = append(rows,
			row{title: tr("端口"), note: tr("修改后按回车保存"), control: func() {
				textInput(&a.mcpPort, "").
					Keyboard(ui.KeyboardNumber).
					ReturnKey(ui.ReturnDone).
					OnSubmit(func() {
						port, err := strconv.Atoi(strings.TrimSpace(a.mcpPort))
						if err != nil || port < 1024 || port > 65535 {
							a.mcpNote = tr("端口要在 1024 到 65535 之间")
							a.bump()
							return
						}
						m.Port = port
						if port == store.DefaultMCPPort {
							m.Port = 0
						}
						a.mcpNote = ""
						a.saveMCP(m)
					}).
					Style(style.Width(96))
			}},
			row{title: tr("允许局域网访问"), note: tr("允许局域网设备携带密钥连接"), swOn: &lan, swChange: func() {
				m.LAN = lan
				a.saveMCP(m)
			}},
			row{title: tr("只读"), note: tr("仅允许读取，禁止修改或删除"), swOn: &ro, swChange: func() {
				m.ReadOnly = ro
				a.saveMCP(m)
			}},
			row{title: tr("公开地址"), note: tr("经代理访问时填写，按回车保存"), control: func() {
				textInput(&a.mcpPublic, "https://…").
					Keyboard(ui.KeyboardURL).
					Capitalize(ui.CapitalizeNone).
					Autocorrect(false).
					ReturnKey(ui.ReturnDone).
					OnSubmit(func() {
						m.PublicURL = strings.TrimSpace(a.mcpPublic)
						a.saveMCP(m)
					}).
					Style(style.Width(w))
			}},
			row{title: tr("密钥"), note: maskedKey(m.Key), control: func() {
				btn(tr("复制密钥")).OnClick(func() {
					if m.Key != "" {
						copyText(m.Key)
						a.mcpNote = tr("密钥已复制")
						a.bump()
					}
				})
				btn(tr("重新生成")).OnClick(func() {
					m.Key = mcpsvc.NewKey()
					a.mcpNote = tr("已生成新密钥，旧密钥不能再用")
					a.saveMCP(m)
				})
			}},
		)
	}
	title := ""
	if titled {
		title = tr("MCP 服务器")
	}
	group(title, compact, rows...)
	if m.Enabled {
		group(tr("连接助手"), compact,
			row{
				stack:   true,
				title:   tr("连接配置"),
				tooltip: tr("复制后粘贴给助手。stdio 配置由本应用以 --mcp-stdio 运行，不需要密钥，直接读写数据目录。"),
				control: func() {
					copyBtn := func(label string, text func() string) {
						btn(label).OnClick(func() {
							if m.Key == "" && label != tr("复制 stdio 配置") {
								a.mcpNote = tr("先开启 MCP 服务器，生成密钥")
								a.bump()
								return
							}
							copyText(text())
							a.mcpNote = tr("已复制：") + label
							a.bump()
						})
					}
					copyBtn(tr("复制提示词"), func() string { return mcpPrompt(m) })
					copyBtn(tr("复制 Claude Code 命令"), func() string { return claudeCodeCommand(m) })
					copyBtn(tr("复制 JSON 配置"), func() string { return httpConfig(m) })
					copyBtn(tr("复制 stdio 配置"), stdioConfig)
				},
			},
		)
	}
	if a.mcpNote != "" {
		notice(a.mcpNote, alertInfo)
	}
}

func (a *app) mcpDisplays() []mcpsvc.DisplayInfo {
	if a.win == nil {
		return nil
	}
	ds := connectedDisplays()
	out := make([]mcpsvc.DisplayInfo, 0, len(ds))
	for _, d := range ds {
		kind := "external"
		if d.Internal {
			kind = "internal"
		}
		out = append(out, mcpsvc.DisplayInfo{
			ID:       d.ID,
			Label:    d.Label,
			Kind:     kind,
			Internal: d.Internal,
			Primary:  d.Primary,
			Width:    d.Bounds.Width,
			Height:   d.Bounds.Height,
		})
	}
	return out
}

func (a *app) mcpLiveBar(id string) (*bar.Instance, error) {
	result := make(chan *bar.Instance, 1)
	a.postQuiet(func() {
		sc, ok := a.store.Script(id)
		inst := a.barInsts[id]
		if !ok || !sc.IsBar() || !a.barPlacement(id).Enabled || inst == nil || !inst.Spec().MatchesSource(sc.Source) {
			result <- nil
			return
		}
		result <- inst
	})
	select {
	case inst := <-result:
		if inst == nil {
			return nil, errors.New("no active component; check menubar_show and placement")
		}
		return inst, nil
	case <-time.After(3 * time.Second):
		return nil, errors.New("desktop app did not respond")
	}
}

func (a *app) mcpNotifyComponent(ctx context.Context, id string, msg notify.Message) error {
	sc, ok := a.store.Script(id)
	if !ok || sc.IsTable() {
		return fmt.Errorf("unknown component %q", id)
	}
	select {
	case err := <-a.sendNotification(ctx, sc, msg):
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *app) mcpMenuBarSnapshot(id string) (map[string]any, bool) {
	type res struct {
		data map[string]any
		ok   bool
	}
	ch := make(chan res, 1)
	a.postQuiet(func() {
		sc, ok := a.store.Script(id)
		if !ok || sc.IsTable() {
			ch <- res{}
			return
		}
		if sc.IsBar() {
			pl := a.barPlacement(id)
			_, existed := a.barInsts[id]
			inst, sp, err := a.ensureBarInstance(sc)
			if !existed && inst != nil {
				a.bumpBarFor(id)
			}
			var snap bar.Snapshot
			cookieCount := 0
			var storageKeys []string
			if err == nil && inst != nil {
				snap = inst.Snapshot()
				if inst.Cookies() != nil {
					cookieCount = inst.Cookies().Count()
				}
				if inst.Storage() != nil {
					storageKeys = inst.Storage().Keys()
				}
			} else if err != nil {
				snap.Error = err.Error()
			}
			disp := pl.Display
			if disp == "" {
				disp = "cursor"
			}
			title := sp.Title
			if title == "" {
				title = sc.Name
			}
			ch <- res{
				ok: true,
				data: map[string]any{
					"id":                   sc.ID,
					"name":                 title,
					"kind":                 "bar",
					"enabled":              pl.Enabled,
					"pinned":               pl.Enabled && pl.MenuBar,
					"desktopPinned":        a.isDesktopWidgetEnabled(sc.ID),
					"desktopSupported":     a.supportsDesktopControl(sc),
					"desktopControl":       firstNonEmpty(a.placementFor(sc).DesktopControl, "off"),
					"mode":                 pl.MenuBarMode,
					"display":              disp,
					"inputs":               bar.MaskInputs(sp, a.barInputs(sc.ID, sp)),
					"permissions":          sp.Permissions,
					"platforms":            sp.Platforms,
					"notifications":        sp.NotificationPerm,
					"notificationsGranted": sp.NotificationPerm && a.granted(sc, caps.Notifications),
					"cameraPreview":        sp.CameraPreviewPerm,
					"cameraPreviewGranted": sp.CameraPreviewPerm && a.granted(sc, caps.CameraPreview),
					"live":                 inst != nil && pl.Enabled,
					"actions":              bar.CollectActions(snap),
					"detail":               snap.Detail,
					"tray":                 snap.Tray,
					"panel":                snap.Panel,
					"card":                 snap.Card,
					"panelTexts":           collectBarNodeTexts(snap.Panel),
					"cardTexts":            collectBarNodeTexts(snap.Card),
					"logs":                 snap.Logs,
					"cookieCount":          cookieCount,
					"storageKeys":          storageKeys,
					"updatedAt":            snap.UpdatedAt,
					"error":                snap.Error,
				},
			}
			return
		}
		meta, err := a.metaOf(sc)
		if err != nil {
			ch <- res{}
			return
		}
		_, vals := a.viewOf(sc.ID, meta.Dims)
		st := a.ensure(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals)
		pl := a.scriptDockPlacement(sc.ID)
		mode, _ := a.scriptMenuBarKind(sc, st.res)
		disp := pl.Display
		if disp == "" {
			disp = "cursor"
		}
		ch <- res{
			ok: true,
			data: map[string]any{
				"id":      sc.ID,
				"name":    sc.Name,
				"kind":    "script",
				"enabled": pl.Enabled,
				"pinned":  a.menuBarOn(sc.ID),

				"desktopPinned":    a.isDesktopWidgetEnabled(sc.ID),
				"desktopSupported": a.supportsDesktopControl(sc),
				"desktopControl":   firstNonEmpty(a.placementFor(sc).DesktopControl, "off"),

				"mode":    mode,
				"display": disp,
				"title":   st.res.Title,
				"big":     st.res.Big,
				"sub":     st.res.Sub,
				"icon":    st.res.Icon,
				"tray":    st.res.MenuBar,
				"menu":    st.res.Menu,
				"lines":   st.res.Lines,
			},
		}
	})
	r := <-ch
	return r.data, r.ok
}

func (a *app) reloadFromMCP() {
	before := a.store.Scripts()
	previousSettings := a.set
	if err := a.store.Reload(); err != nil {
		return
	}
	a.set = a.store.Settings()
	a.syncPlugins()
	for id := range a.barFlyouts {
		if previousSettings.Components[id].MenuBar.DesktopControl != a.set.Components[id].MenuBar.DesktopControl {
			a.closeComponentFlyout(id)
		}
	}

	for _, previous := range before {
		if _, exists := a.store.Script(previous.ID); !exists {
			a.cleanupDeletedScript(previous.ID)
			a.afterComponentDeleted(previous)
		}
	}
	for id, inst := range a.barInsts {
		sc, exists := a.store.Script(id)
		if !exists || !sc.IsBar() {
			a.retireBar(id)
			continue
		}
		if !a.barPlacement(id).Enabled {
			a.pauseBar(id)
			continue
		}
		if !inst.Spec().MatchesSource(sc.Source) {
			a.retireBar(id)
			continue
		}
		if sp, err := a.barSpecOf(sc); err == nil {
			inst.SetDesktopState(a.isDesktopWidgetEnabled(id), a.supportsDesktopControl(sc))
			cookies, storage := inst.Cookies().List(), inst.Storage().All()
			inst.SetOffline(a.set.Offline)
			_ = inst.ReloadState()
			if previousSettings.Offline != a.set.Offline || !maps.Equal(previousSettings.ParamsFor(id), a.set.ParamsFor(id)) ||
				!slices.Equal(cookies, inst.Cookies().List()) || !maps.Equal(storage, inst.Storage().All()) {
				inst.UpdateInputs(a.barInputs(id, sp), curLang())
			}
		}
	}
	if a.credMgr != nil {
		_ = a.credMgr.Reload()
		a.syncDeclaredCredentials()
	}
	if previousSettings.Fabric.Enabled != a.set.Fabric.Enabled ||
		previousSettings.Fabric.Port != a.set.Fabric.Port ||
		previousSettings.Fabric.LAN != a.set.Fabric.LAN ||
		previousSettings.Fabric.Key != a.set.Fabric.Key ||
		len(previousSettings.Fabric.Adapters) != len(a.set.Fabric.Adapters) {
		a.applyGateway()
	}
	if a.editorID != "" && !a.draftHasLocalEdits() {
		if sc, ok := a.store.Script(a.editorID); ok {
			a.resetEditorBaseline(sc)
			a.closeBarDraftInst()
		}
	}
	a.invalidateAll()
	a.syncMenuBar()
	a.syncDesktopWidgets()
	a.bumpBar()
	a.redrawFlyouts()
}

func collectBarNodeTexts(n *bar.Node) []string {
	return bar.CollectTexts(n)
}
