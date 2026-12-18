package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/monitor"
)

type monitorUI struct {
	folder                               monitor.Folder
	service                              *monitor.Service
	config                               monitor.Config
	name, port, address, key, shareID    string
	lan, advertise, write, busy, offline bool
	tab                                  int
	note, serviceError, selected         string
	public, removing                     string
	devices, found                       []monitor.Device
	catalog, local                       monitor.Catalog
}

func (a *app) initMonitor() {
	view := &a.monitor
	view.folder = monitor.Root(a.dataDir)
	config, err := view.folder.Config()
	if err != nil {
		view.serviceError = err.Error()
		config = monitor.Config{Name: "ScriptBoard", Port: monitor.DefaultPort}
	}
	view.config = config
	view.public = config.PublicURL
	view.name, view.port = config.Name, strconv.Itoa(config.Port)
	view.lan, view.advertise, view.write = config.LAN, config.Advertise, config.WriteKey != ""
}

func (a *app) startMonitor() {
	view := &a.monitor
	view.offline = a.set.Offline
	if view.offline || !view.config.Enabled || isMobile() {
		return
	}
	service, err := view.folder.Start(view.config)
	if err != nil {
		view.serviceError = err.Error()
		return
	}
	view.serviceError = ""
	view.service = service
}

func (a *app) syncMonitorOffline() {
	view := &a.monitor
	if view.offline == a.set.Offline {
		return
	}
	view.service.Close()
	view.service = nil
	a.startMonitor()
	for id, inst := range a.barInsts {
		if strings.HasPrefix(id, "monitor-") {
			inst.SetOffline(a.set.Offline)
			inst.Refresh()
		}
	}
}

func (a *app) saveMonitor(enabled, rotate bool) {
	view := &a.monitor
	config := view.config
	config.Enabled = enabled
	if enabled {
		config.Name = strings.TrimSpace(view.name)
		config.PublicURL = strings.TrimSpace(view.public)
		config.Port, _ = strconv.Atoi(strings.TrimSpace(view.port))
		config.LAN, config.Advertise = view.lan, view.lan && view.advertise
		if config.ReadKey == "" || rotate {
			config.ReadKey = monitor.Key()
		}
		if !view.write {
			config.WriteKey = ""
		} else if config.WriteKey == "" || rotate {
			config.WriteKey = monitor.Key()
		}
	}
	if err := view.folder.SaveConfig(config); err != nil {
		view.serviceError = err.Error()
		a.bump()
		return
	}
	view.service.Close()
	view.service = nil
	view.serviceError = ""
	view.config = config
	a.startMonitor()
	a.bump()
}

func (a *app) scheduleMonitor(id string, instance *bar.Instance) {
	time.AfterFunc(2*time.Second, func() {
		if instance.Snapshot().Retired() {
			return
		}
		a.postQuiet(func() {
			if a.quitting || a.barInsts[id] != instance {
				return
			}
			if !a.set.Offline && !instance.Refreshing() {
				if script, ok := a.store.Script(id); ok && a.componentActive(script) {
					instance.Refresh()
				}
			}
			a.scheduleMonitor(id, instance)
		})
	})
}

func (a *app) monitorLoad(operation, id string) {
	view := &a.monitor
	if view.busy {
		return
	}
	view.busy, view.note = true, ""
	folder, address, key := view.folder, view.address, view.key
	name := view.config.Name
	var found, devices []monitor.Device
	var local, catalog monitor.Catalog
	var peer monitor.Device
	a.background(func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		var err error
		switch operation {
		case "search":
			found, err = monitor.Discover(ctx)
		case "connect":
			peer, catalog, err = folder.Connect(ctx, address, key)
		case "list":
			catalog, err = folder.RemoteList(ctx, id)
		case "forget":
			err = folder.Forget(id)
		case "create":
			path, _, pathErr := folder.Paths(id)
			if pathErr != nil {
				return "", pathErr
			}
			if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
				return "", fmt.Errorf("%s", tr("共享 ID 已存在"))
			}
			err = folder.Publish(monitor.State{ID: id, Title: id, Status: "idle", Progress: &monitor.Progress{Max: 100}})
		case "remove":
			err = folder.Remove(id)
		}
		if err == nil {
			devices, err = folder.Devices()
		}
		if err == nil {
			local, err = folder.List(name)
		}
		return "", err
	}, func(_ string, err error) {
		view.busy = false
		if err != nil {
			view.note = err.Error()
			if operation == "list" {
				view.selected = ""
			}
			return
		}
		view.devices, view.local = devices, local
		switch operation {
		case "search":
			view.found = found
			if len(found) == 0 {
				view.note = tr("未发现设备，可手动填写地址")
			}
		case "connect":
			view.key, view.address = "", ""
			view.selected, view.catalog = peer.ID, catalog
			view.found = nil
		case "list":
			view.selected, view.catalog = id, catalog
		case "forget":
			if view.selected == id {
				view.selected, view.catalog = "", monitor.Catalog{}
			}
			for widget, instance := range a.barInsts {
				if strings.HasPrefix(widget, "monitor-"+id+"-") {
					instance.Refresh()
				}
			}
		case "create":
			view.shareID = ""
		}
	})
	a.bump()
}

func (a *app) devicesPage(compact bool) {
	view := &a.monitor
	ui.Effect(func() { a.postQuiet(func() { a.monitorLoad("reload", "") }) })
	a.pageTracked("devices", compact, func() {
		ui.Dynamic(func() {
			a.trackUI()
			header(tr("远程看板"), "", func() {
				if !isMobile() {
					choose(&view.tab, func() { view.note = ""; a.bump() }, tr("连接设备"), tr("本机共享"))
				}
			})
			if a.set.Offline {
				hint(tr("离线模式"))
			}
			if view.busy {
				hint(tr("加载中…"))
			}
			if view.note != "" {
				hint(view.note)
			}
			if view.tab == 1 && !isMobile() {
				a.monitorSharing(compact)
			} else {
				a.monitorDevices()
			}
		})
	})
}

func (a *app) monitorDevices() {
	view := &a.monitor
	disabled := view.busy || a.set.Offline
	card().Style(s.Padding(16), s.Gap(10)).Children(func() {
		field(tr("服务地址"), "", func() {
			textInput(&view.address, "192.168.1.20:9889").Key("monitor-address").Style(s.Width(s.Fill))
		})
		field(tr("访问密钥"), "", func() {
			passwordInput(&view.key, "").Key("monitor-token").Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			btn(tr("连接")).Disabled(disabled).OnClick(func() { a.monitorLoad("connect", "") })
			btn(tr("搜索局域网")).Disabled(disabled).OnClick(func() { a.monitorLoad("search", "") })
		})
		hint(tr("仅连接可信设备。局域网 HTTP 未加密，外部地址请使用 HTTPS。"))
		for _, peer := range view.found {
			btn(peer.Name + " · " + peer.Address).OnClick(func() {
				view.address, view.key = peer.Address, ""
				a.bump()
			})
		}
	})
	if len(view.devices) == 0 {
		return
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
		sectionTitle(tr("已配对设备"))
		btn(tr("刷新")).Disabled(view.busy).OnClick(func() { a.monitorLoad("reload", "") })
	})
	for _, peer := range view.devices {
		card().Style(s.Padding(16), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Text(peer.Name).Style(s.FontWeight(600), s.Grow(1), s.MinWidth(80), s.SingleLine(true), s.Ellipsis("…"))
				btn(tr("共享内容")).Disabled(disabled).OnClick(func() { a.monitorLoad("list", peer.ID) })
				btn(tr("忘记设备")).Disabled(view.busy).OnClick(func() { a.monitorLoad("forget", peer.ID) })
			})
			hint(peer.Address)
			if view.selected != peer.ID {
				return
			}
			if len(view.catalog.Monitors) == 0 {
				hint(tr("暂无共享"))
			}
			for _, state := range view.catalog.Monitors {
				ui.Box().Style(s.Height(1), s.Background(pal().hairline))
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
					monitorTitle(state)
					id := monitor.WidgetID(peer.ID, state.ID)
					if script, exists := a.store.Script(id); exists && script.Home {
						btn(tr("打开详情")).OnClick(func() { a.router.Push("/full/" + id) })
						btn(tr("菜单管理")).OnClick(func() { a.router.Push("/bar/" + id) })
					} else {
						btn(tr("添加到总览")).Disabled(disabled).OnClick(func() {
							if _, err := monitor.Pin(a.store, peer.ID, state, false); err != nil {
								view.note = err.Error()
							} else {
								a.set = a.store.Settings()
								a.syncMenuBar()
								a.pushToast(tr("已添加到总览"), "", "success", "", nil)
							}
							a.bump()
						})
					}
				})
			}
		})
	}
}

func monitorTitle(state monitor.State) {
	iconName := map[string]string{"camera": "camera", "window": "screen-share", "download": "download", "service": "server", "task": "loader-circle", "sensor": "activity"}[state.Type]
	if iconName == "" {
		iconName = "activity"
	}
	widgetIcon("kubai:"+iconName, 18, pal().muted)
	ui.Column().Style(s.Grow(1), s.MinWidth(96), s.Gap(4)).Children(func() {
		ui.Text(state.Title).Style(s.FontSize(fsBody), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"))
		status := state.Status
		if state.Type != "" {
			status = strings.TrimSuffix(state.Type+" · "+status, " · ")
		}
		if state.Progress != nil {
			fraction := state.Progress.Value / state.Progress.Max
			status += fmt.Sprintf(" · %.0f%%", fraction*100)
			ui.ProgressBar(fraction).Style(s.Height(4), s.Width(s.Fill), s.TextColor(pal().accent))
		}
		hint(status).Style(s.FontFeatures("tnum"))
	})
}

func (a *app) monitorCapture(kind, title, startLabel, stopLabel string) {
	view := &a.monitor
	service := view.service
	if service.Capturing(kind) {
		btn(stopLabel).OnClick(func() {
			service.StopCapture(kind)
		})
		return
	}
	btn(startLabel).OnClick(func() {
		if view.service != service {
			return
		}
		link, err := service.StartCapture(kind, title, func() { a.postQuiet(a.bump) })
		if err == nil {
			err = mygo.Shell.OpenExternal(link)
		}
		if err != nil {
			service.StopCapture(kind)
			view.note = err.Error()
		}
		a.bump()
	})
}

func (a *app) monitorSharing(compact bool) {
	view := &a.monitor
	config := view.config
	if view.serviceError != "" {
		hint(view.serviceError).Style(s.TextColor(pal().up))
	}
	if view.service != nil {
		host := "127.0.0.1"
		if config.LAN && lanAddress() != "" {
			host = lanAddress()
		}
		address := "http://" + net.JoinHostPort(host, strconv.Itoa(config.Port)) + "/monitor"
		if config.PublicURL != "" {
			address, _ = monitor.Address(config.PublicURL)
		}
		card().Style(s.Padding(16), s.Gap(10)).Children(func() {
			ui.Text(address).Style(s.FontFeatures("tnum"), s.FontWeight(550))
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				copyMonitor(tr("复制地址"), address)
				copyMonitor(tr("复制只读密钥"), config.ReadKey)
				if config.WriteKey != "" {
					copyMonitor(tr("复制操作密钥"), config.WriteKey)
				}
			})
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				a.monitorCapture(monitor.Window, tr("窗口画面"), tr("共享窗口或选区"), tr("停止窗口共享"))
				a.monitorCapture(monitor.Camera, tr("摄像头画面"), tr("共享摄像头"), tr("停止摄像头共享"))
			})
		})
	}
	group(tr("共享设置"), compact,
		row{title: tr("设备名称"), control: func() { textInput(&view.name, "ScriptBoard").Style(s.Width(170)) }},
		row{title: tr("服务端口"), control: func() { textInput(&view.port, "9889").Style(s.Width(90)) }},
		row{title: tr("公开地址"), stack: true, control: func() { textInput(&view.public, "https://example.org/monitor").Style(s.Width(s.Fill)) }},
		row{title: tr("局域网访问"), note: tr("关闭时只接受本机连接，可配合 HTTPS 反向代理。"), control: func() { sw(&view.lan, a.bump) }},
		row{title: tr("局域网发现"), note: tr("只广播设备名称和端口，不发送密钥和共享内容。"), control: func() { sw(&view.advertise, a.bump).Disabled(!view.lan) }},
		row{title: tr("允许远程操作"), note: tr("仅操作密钥可提交已声明的动作和参数。"), control: func() { sw(&view.write, a.bump) }},
	)
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		btn(tr("保存并启用")).Disabled(a.set.Offline).OnClick(func() { a.saveMonitor(true, false) })
		if config.Enabled {
			btn(tr("停止共享")).OnClick(func() { a.saveMonitor(false, false) })
			btn(tr("重置密钥")).OnClick(func() { a.saveMonitor(true, true) })
		}
	})
	sectionTitle(tr("共享内容"))
	hint(tr("将本地脚本的状态写入 state.json，操作请求会写入同目录的 reply.json。"))
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		textInput(&view.shareID, "build-01").Style(s.Grow(1), s.MinWidth(100))
		btn(tr("新建共享")).Disabled(view.busy).OnClick(func() { a.monitorLoad("create", strings.TrimSpace(view.shareID)) })
		btn(tr("刷新")).Disabled(view.busy).OnClick(func() { a.monitorLoad("reload", "") })
	})
	for _, state := range view.local.Monitors {
		path, _, _ := view.folder.Paths(state.ID)
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			monitorTitle(state)
			copyMonitor(tr("复制路径"), path)
			if view.removing == state.ID {
				btn(tr("取消")).OnClick(func() { view.removing = ""; a.bump() })
				btn(tr("确认删除")).Disabled(view.busy).OnClick(func() { view.removing = ""; a.monitorLoad("remove", state.ID) })
			} else {
				btn(tr("删除")).Disabled(view.busy).OnClick(func() { view.removing = state.ID; a.bump() })
			}
		})
	}
}

func copyMonitor(title, value string) {
	btn(title).OnClick(func() {
		copyText(value)
		ui.Current().Toast(tr("已复制"))
	})
}
