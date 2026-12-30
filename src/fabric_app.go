package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/cred"
	"scriptboard/src/internal/fabric"
	openaiadapter "scriptboard/src/internal/fabric/adapters/openai"
	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/store"
)

type fabricRunner struct {
	mu     sync.Mutex
	srv    *http.Server
	port   string
	shared bool
	err    string
}

func (r *fabricRunner) status(f store.FabricSettings) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.srv != nil || r.shared:
		if r.shared {
			return tr("正在监听端口 ") + r.port + tr("（与 MCP 共用网关）")
		}
		return tr("正在监听端口 ") + r.port
	case r.err != "":
		return tr("没有启动：") + r.err
	case !f.Enabled:
		return tr("已关闭")
	}
	return tr("正在启动…")
}

func (r *fabricRunner) stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.srv != nil {
		_ = r.srv.Close()
		r.srv = nil
	}
	r.shared = false
	r.port = ""
}

func (a *app) ensureFabricService() *fabric.Service {
	if a.fabricSvc == nil {
		a.fabricSvc = fabric.NewService(fabric.Options{
			OnJSRun: a.recordDataRun,
			DataDir: a.dataDir,
			Store:   a.store,
			Cache:   a.cache,
			CredMgr: func() *cred.Manager { return a.credMgr },
			Client:  a.client,
			Now:     a.now,
			// Pluggable external protocol adapters (inactive until mounted in FabricSettings.Adapters).
			Adapters: []fabric.ProtocolAdapter{openaiadapter.New()},
		})
	}
	return a.fabricSvc
}

func (a *app) newMCPHTTPHandler(key string) http.Handler {
	return mcpsvc.Server{
		DataDir:             a.dataDir,
		SBAHost:             appSBAHost{a},
		RequireSBA:          true,
		ReadOnly:            func() bool { return a.store.Settings().MCP.ReadOnly },
		Displays:            a.mcpDisplays,
		MenuBarSnapshot:     a.mcpMenuBarSnapshot,
		LiveBar:             a.mcpLiveBar,
		NotifyComponent:     a.mcpNotifyComponent,
		DesktopWidgetStatus: a.desktopWidgetStatusMap,
		CredManager:         func() *cred.Manager { return a.credMgr },
		FabricService:       func() *fabric.Service { return a.ensureFabricService() },
		OnChange:            func() { a.post(a.reloadFromMCP) },
	}.HTTPHandler(key)
}

func fabricNeedsLANBind(f store.FabricSettings) bool {
	if f.LAN {
		return true
	}
	for _, m := range f.Adapters {
		if m.Enabled && strings.EqualFold(strings.TrimSpace(m.Network), "lan") {
			return true
		}
	}
	return false
}

// applyGateway reconciles both the MCP control plane (/mcp) and the SB Data
// Fabric data plane (/v1/*). When both are enabled on the same TCP port they
// share a single unified http.Server; otherwise each runs on its own listener.
func (a *app) applyGateway() {
	a.mcp.stop()
	a.fabricSrv.stop()

	st := a.store.Settings()
	m := st.MCP
	f := st.Fabric

	mcpReady := false
	a.mcp.mu.Lock()
	a.mcp.err = ""
	if m.Enabled {
		if m.Key == "" {
			a.mcp.err = tr("还没有密钥")
		} else {
			mcpReady = true
		}
	}
	a.mcp.mu.Unlock()

	fabricReady := false
	a.fabricSrv.mu.Lock()
	a.fabricSrv.err = ""
	if f.Enabled {
		hasAnonMount := false
		for _, ad := range f.Adapters {
			if ad.Enabled && strings.EqualFold(strings.TrimSpace(ad.Auth), "none") {
				hasAnonMount = true
				break
			}
		}
		if f.Key == "" && len(f.Keys) == 0 && !hasAnonMount {
			a.fabricSrv.err = tr("还没有密钥")
		} else {
			fabricReady = true
		}
	}
	a.fabricSrv.mu.Unlock()

	if !mcpReady && !fabricReady {
		return
	}

	if mcpReady && fabricReady && m.PortOrDefault() == f.PortOrDefault() {
		port := strconv.Itoa(m.PortOrDefault())
		host := "127.0.0.1"
		if m.LAN || fabricNeedsLANBind(f) {
			host = ""
		}
		ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			a.mcp.mu.Lock()
			a.mcp.err = err.Error()
			a.mcp.mu.Unlock()
			a.fabricSrv.mu.Lock()
			a.fabricSrv.err = err.Error()
			a.fabricSrv.mu.Unlock()
			return
		}
		mux := http.NewServeMux()
		mux.Handle("/mcp", a.newMCPHTTPHandler(m.Key))
		mux.Handle("/v1/", a.ensureFabricService().HTTPHandler())
		srv := &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("scriptboard: gateway: %v", err)
			}
		}()
		a.mcp.mu.Lock()
		a.mcp.srv, a.mcp.port = srv, port
		a.mcp.mu.Unlock()
		a.fabricSrv.mu.Lock()
		a.fabricSrv.shared, a.fabricSrv.port = true, port
		a.fabricSrv.mu.Unlock()
		return
	}

	if mcpReady {
		port := strconv.Itoa(m.PortOrDefault())
		host := "127.0.0.1"
		if m.LAN {
			host = ""
		}
		ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			a.mcp.mu.Lock()
			a.mcp.err = err.Error()
			a.mcp.mu.Unlock()
		} else {
			mux := http.NewServeMux()
			mux.Handle("/mcp", a.newMCPHTTPHandler(m.Key))
			srv := &http.Server{
				Handler:           mux,
				ReadHeaderTimeout: 10 * time.Second,
				IdleTimeout:       60 * time.Second,
			}
			go func() {
				if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("scriptboard: mcp: %v", err)
				}
			}()
			a.mcp.mu.Lock()
			a.mcp.srv, a.mcp.port = srv, port
			a.mcp.mu.Unlock()
		}
	}

	if fabricReady {
		port := strconv.Itoa(f.PortOrDefault())
		host := "127.0.0.1"
		if fabricNeedsLANBind(f) {
			host = ""
		}
		ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			a.fabricSrv.mu.Lock()
			a.fabricSrv.err = err.Error()
			a.fabricSrv.mu.Unlock()
		} else {
			mux := http.NewServeMux()
			mux.Handle("/v1/", a.ensureFabricService().HTTPHandler())
			srv := &http.Server{
				Handler:           mux,
				ReadHeaderTimeout: 10 * time.Second,
				IdleTimeout:       60 * time.Second,
			}
			go func() {
				if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("scriptboard: fabric: %v", err)
				}
			}()
			a.fabricSrv.mu.Lock()
			a.fabricSrv.srv, a.fabricSrv.port = srv, port
			a.fabricSrv.mu.Unlock()
		}
	}
}

func (a *app) saveFabric(f store.FabricSettings) {
	st := a.store.Settings()
	st.Fabric = f
	if err := a.store.SetSettings(st); err != nil {
		a.fabricNote = err.Error()
		a.bump()
		return
	}
	a.set.Fabric = f
	a.applyGateway()
	a.bump()
}

func fabricBaseURL(f store.FabricSettings) string {
	if u := strings.TrimSpace(f.PublicURL); u != "" {
		return strings.TrimRight(u, "/")
	}
	host := "127.0.0.1"
	if f.LAN {
		if ip := lanAddress(); ip != "" {
			host = ip
		}
	}
	return fmt.Sprintf("http://%s:%d", host, f.PortOrDefault())
}

func fabricCatalogCurl(f store.FabricSettings) string {
	return fmt.Sprintf(`curl -H "Authorization: Bearer %s" %s/v1/data`, f.Key, fabricBaseURL(f))
}

func fabricPipelineCurl(f store.FabricSettings, pipelineID string) string {
	if strings.TrimSpace(pipelineID) == "" {
		pipelineID = "my-pipeline"
	}
	return fmt.Sprintf(`curl -X POST -H "Authorization: Bearer %s" -H "Content-Type: application/json" -d '{}' %s/v1/pipelines/%s:run`, f.Key, fabricBaseURL(f), pipelineID)
}

func fabricStreamCurl(f store.FabricSettings, pipelineID string) string {
	if strings.TrimSpace(pipelineID) == "" {
		pipelineID = "my-pipeline"
	}
	return fmt.Sprintf(`curl -N -H "Authorization: Bearer %s" %s/v1/pipelines/%s:stream`, f.Key, fabricBaseURL(f), pipelineID)
}

// fabricGroups renders the domain-agnostic SB Data Fabric settings rows in
// Paper & Ink style. Protocol-specific adapters (http-json, openai, etc.) are
// mounted cleanly via Adapters / MCP rather than hardcoding business fields here.
func (a *app) fabricGroups(compact, titled bool) {
	f := a.store.Settings().Fabric
	on := f.Enabled
	lan := f.LAN
	allowWrite := f.AllowWrite
	if a.fabricPort == "" {
		a.fabricPort = strconv.Itoa(f.PortOrDefault())
	}

	cat := a.ensureFabricService().Catalog(nil)
	activeMounts := 0
	for _, m := range f.Adapters {
		if m.Enabled {
			activeMounts++
		}
	}
	summary := fmt.Sprintf(tr("已注册 %d 个数据组件、%d 条 Pipeline、%d 个已挂载适配器；"), len(cat.Components), len(cat.Pipelines), activeMounts)

	firstPipe := ""
	if len(cat.Pipelines) > 0 {
		firstPipe = cat.Pipelines[0]
	}

	rows := []row{
		{
			title: tr("开启数据网关"),
			note:  tr("统一对外暴露 /v1/data、/v1/pipelines 与可插拔协议适配器；默认仅监听 127.0.0.1。") + summary + a.fabricSrv.status(f),
			control: func() {
				toggle(&on, func() {
					f.Enabled = on
					if on && f.Key == "" {
						f.Key = fabric.NewKey()
					}
					a.saveFabric(f)
				})
			},
		},
	}

	if f.Enabled {
		protoNames := make([]string, 0, len(cat.Adapters))
		for _, ad := range cat.Adapters {
			protoNames = append(protoNames, ad.Protocol)
		}
		adapterNote := tr("可通过 MCP 工具 fabric_adapter_save 按需挂载；当前可用协议：") + strings.Join(protoNames, ", ")
		if activeMounts > 0 {
			var mounted []string
			for _, m := range f.Adapters {
				if m.Enabled {
					mounted = append(mounted, fmt.Sprintf("%s(%s→%s)", m.ID, m.Protocol, m.Pipeline))
				}
			}
			adapterNote = tr("已挂载：") + strings.Join(mounted, " · ") + " · " + adapterNote
		}

		rows = append(rows,
			row{title: tr("端口"), note: tr("默认 47831（与 MCP 复用同一本地网关），改完按回车保存"), control: func() {
				textInput(&a.fabricPort, "").
					Keyboard(ui.KeyboardNumber).
					ReturnKey(ui.ReturnDone).
					OnSubmit(func() {
						port, err := strconv.Atoi(strings.TrimSpace(a.fabricPort))
						if err != nil || port < 1024 || port > 65535 {
							a.fabricNote = tr("端口要在 1024 到 65535 之间")
							a.bump()
							return
						}
						f.Port = port
						if port == store.DefaultFabricPort {
							f.Port = 0
						}
						a.fabricNote = ""
						a.saveFabric(f)
					}).
					Style(style.Width(96))
			}},
			row{title: tr("允许局域网访问"), note: tr("关闭时仅 127.0.0.1 可达；打开后允许局域网内其他应用访问，仍须携带独立密钥"), control: func() {
				toggle(&lan, func() {
					f.LAN = lan
					a.saveFabric(f)
				})
			}},
			row{title: tr("允许写操作 (Sink)"), note: tr("source/transform/router 默认只读；仅在需要 Webhook 或本地文件输出时开启"), control: func() {
				toggle(&allowWrite, func() {
					f.AllowWrite = allowWrite
					a.saveFabric(f)
				})
			}},
			row{title: tr("数据接口密钥"), note: maskedKey(f.Key), control: func() {
				btn(tr("复制密钥")).OnClick(func() {
					if f.Key != "" {
						copyText(f.Key)
						a.fabricNote = tr("数据接口密钥已复制")
						a.bump()
					}
				})
				btn(tr("重新生成")).OnClick(func() {
					f.Key = fabric.NewKey()
					a.fabricNote = tr("已生成新数据接口密钥，旧密钥立即失效")
					a.saveFabric(f)
				})
			}},
			row{title: tr("协议适配器"), note: adapterNote, control: func() {
				ui.Text(fmt.Sprintf("%d", activeMounts)).Style(style.FontSize(fsCaption), style.FontFeatures("tnum"), style.TextColor(pal().muted))
			}},
			row{stack: true, title: tr("接入示例"), note: tr("数据面根地址：") + fabricBaseURL(f) + "/v1", control: func() {
				copyBtn := func(label string, fn func() string) {
					btn(label).OnClick(func() {
						if f.Key == "" {
							a.fabricNote = tr("请先开启数据网关以生成密钥")
							a.bump()
							return
						}
						copyText(fn())
						a.fabricNote = tr("已复制：") + label
						a.bump()
					})
				}
				copyBtn(tr("复制数据目录 curl"), func() string { return fabricCatalogCurl(f) })
				copyBtn(tr("复制 Pipeline curl"), func() string { return fabricPipelineCurl(f, firstPipe) })
				copyBtn(tr("复制流式 SSE curl"), func() string { return fabricStreamCurl(f, firstPipe) })
			}},
		)
	}

	title := ""
	if titled {
		title = tr("数据网关")
	}
	group(title, compact, rows...)
	if a.fabricNote != "" {
		notice(a.fabricNote, alertInfo)
	}
}
