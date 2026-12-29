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
			header(tr("设备"), "", func() {
				if !isMobile() {
					choose(&view.tab, func() { view.note = ""; a.bump() }, tr("连接设备"), tr("本机共享"))
				}
			})
			if view.busy {
				hint(tr("加载中…"))
			}
			if view.note != "" {
				hint(view.note)
			}
			if view.tab == 1 && !isMobile() {
				a.monitorSharing()
			} else {
				a.monitorDevices()
			}
		})
	})
}

func monitorPanel(title string, actions, body func()) {
	card().Style(s.Padding(16), s.Gap(gapItem)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			sectionTitle(title).Style(s.Grow(1))
			if actions != nil {
				actions()
			}
		})
		body()
	})
}

func monitorRule() {
	ui.Box().Style(s.Height(1), s.Background(pal().hairline))
}

func monitorField(title string, basis, grow float32, input func() ui.Element) {
	ui.Column().Style(s.Basis(basis), s.Grow(grow), s.MinWidth(0), s.Gap(6)).Children(func() {
		label(title)
		input().Style(s.Width(s.Fill), s.FontFeatures("tnum")).Label(title)
	})
}

func monitorItem(info, actions func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Basis(220), s.Grow(1), s.MinWidth(0)).Children(info)
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(actions)
	})
}

func monitorPeer(peer monitor.Device, actions func()) {
	monitorItem(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(peer.Name).Style(s.FontSize(fsBody), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…")).Tooltip(peer.Name)
			hint(peer.Address).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…")).Tooltip(peer.Address)
		})
	}, actions)
}

func (a *app) monitorDevices() {
	view := &a.monitor
	disabled := view.busy || a.set.Offline
	monitorPanel(tr("添加设备"), func() {
		btn(tr("搜索局域网")).Disabled(disabled).OnClick(func() { a.monitorLoad("search", "") })
	}, func() {
		for _, peer := range view.found {
			monitorPeer(peer, func() {
				btn(tr("填入地址")).Disabled(disabled).OnClick(func() {
					view.address, view.key = peer.Address, ""
					a.bump()
				})
			})
			monitorRule()
		}
		ui.Row().Style(s.Gap(gapItem), s.Wrap(true), s.Align(s.End)).Children(func() {
			monitorField(tr("服务地址"), 240, 1, func() ui.Element {
				return textInput(&view.address, "192.168.1.20:9889").Key("monitor-address")
			})
			monitorField(tr("访问密钥"), 240, 1, func() ui.Element {
				return passwordInput(&view.key, "").Key("monitor-token")
			})
		})
		monitorItem(func() {
			hint(tr("仅连接可信设备。局域网 HTTP 未加密，外部地址请使用 HTTPS。")).Style(s.Grow(1), s.MinWidth(0), s.LineHeight(1.4))
		}, func() {
			if a.set.Offline {
				hint(tr("离线模式"))
			}
			btn(tr("连接")).Disabled(disabled).OnClick(func() { a.monitorLoad("connect", "") })
		})
	})
	if len(view.devices) == 0 {
		return
	}
	monitorPanel(tr("已配对设备"), func() {
		btn(tr("刷新")).Disabled(view.busy).OnClick(func() { a.monitorLoad("reload", "") })
	}, func() {
		for index, peer := range view.devices {
			if index > 0 {
				monitorRule()
			}
			monitorPeer(peer, func() {
				btn(tr("共享内容")).Disabled(disabled).OnClick(func() { a.monitorLoad("list", peer.ID) })
				btn(tr("忘记设备")).Disabled(view.busy).OnClick(func() { a.monitorLoad("forget", peer.ID) })
			})
			if view.selected != peer.ID {
				continue
			}
			if len(view.catalog.Monitors) == 0 {
				hint(tr("暂无共享"))
			}
			for _, state := range view.catalog.Monitors {
				monitorItem(func() { monitorTitle(state) }, func() {
					id := monitor.WidgetID(peer.ID, state.ID)
					if script, exists := a.store.Script(id); exists && script.Home {
						btn(tr("打开详情")).OnClick(func() { a.router.Push("/full/" + id) })
						btn(tr("组件设置")).OnClick(func() { a.router.Push(componentEditorURL(id, "")) })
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
		}
	})
}

func monitorTitle(state monitor.State) {
	iconName := map[string]string{"camera": "camera", "window": "screen-share", "download": "download", "service": "server", "task": "loader-circle", "sensor": "activity"}[state.Type]
	if iconName == "" {
		iconName = "activity"
	}
	widgetIcon("kubai:"+iconName, 18, pal().muted)
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
		ui.Text(state.Title).Style(s.FontSize(fsBody), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…")).Tooltip(state.Title)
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

func (a *app) monitorSwitch(title, note string, value *bool, disabled bool) {
	monitorRule()
	ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(s.FontSize(fsBody), s.FontWeight(500))
			hint(note).Style(s.LineHeight(1.4))
		})
		sw(value, a.bump).Label(title).Disabled(disabled).Style(s.NoShrink(true))
	})
}

func (a *app) monitorSharing() {
	view := &a.monitor
	config := view.config
	if view.service != nil {
		host := "127.0.0.1"
		if config.LAN {
			if local := lanAddress(); local != "" {
				host = local
			}
		}
		address := "http://" + net.JoinHostPort(host, strconv.Itoa(config.Port)) + "/monitor"
		if config.PublicURL != "" {
			address, _ = monitor.Address(config.PublicURL)
		}
		monitorPanel(tr("正在共享"), func() {
			btn(tr("停止共享")).OnClick(func() { a.saveMonitor(false, false) })
		}, func() {
			ui.Text(address).Style(s.FontFeatures("tnum"), s.FontWeight(550), s.SingleLine(true), s.Ellipsis("…")).Tooltip(address)
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				copyMonitor(tr("复制地址"), address)
				copyMonitor(tr("复制只读密钥"), config.ReadKey)
				if config.WriteKey != "" {
					copyMonitor(tr("复制操作密钥"), config.WriteKey)
				}
			})
			monitorRule()
			monitorItem(func() { label(tr("画面共享")) }, func() {
				a.monitorCapture(monitor.Window, tr("窗口画面"), tr("共享窗口或选区"), tr("停止窗口共享"))
				a.monitorCapture(monitor.Camera, tr("摄像头画面"), tr("共享摄像头"), tr("停止摄像头共享"))
			})
		})
	}
	monitorPanel(tr("共享设置"), func() {
		if a.set.Offline {
			hint(tr("离线模式"))
		}
		if config.Enabled && view.service == nil {
			btn(tr("停止共享")).OnClick(func() { a.saveMonitor(false, false) })
		}
	}, func() {
		ui.Row().Style(s.Gap(gapItem), s.Wrap(true), s.Align(s.End)).Children(func() {
			monitorField(tr("设备名称"), 156, 1, func() ui.Element {
				return textInput(&view.name, "ScriptBoard").Key("monitor-name")
			})
			monitorField(tr("服务端口"), 120, 0, func() ui.Element {
				return textInput(&view.port, "9889").Key("monitor-port")
			})
			monitorField(tr("公开地址（可选）"), 268, 2, func() ui.Element {
				return textInput(&view.public, "https://example.org/monitor").Key("monitor-public")
			})
		})
		a.monitorSwitch(tr("局域网访问"), tr("关闭时只接受本机连接，可配合 HTTPS 反向代理。"), &view.lan, false)
		a.monitorSwitch(tr("局域网发现"), tr("只广播设备名称和端口，不发送密钥和共享内容。"), &view.advertise, !view.lan)
		a.monitorSwitch(tr("允许远程操作"), tr("仅操作密钥可提交已声明的动作和参数。"), &view.write, false)
		monitorRule()
		if view.serviceError != "" {
			hint(view.serviceError).Style(s.TextColor(pal().up))
		}
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.End)).Children(func() {
			if config.Enabled {
				btn(tr("重置密钥")).OnClick(func() { a.saveMonitor(true, true) })
			}
			save := tr("保存并启用")
			if view.service != nil {
				save = tr("保存")
			}
			btn(save).Disabled(a.set.Offline).OnClick(func() { a.saveMonitor(true, false) })
		})
	})
	a.monitorLocalItems()
}

func (a *app) monitorLocalItems() {
	view := &a.monitor
	monitorPanel(tr("共享内容"), func() {
		btn(tr("刷新")).Disabled(view.busy).OnClick(func() { a.monitorLoad("reload", "") })
	}, func() {
		hint(tr("将本地脚本的状态写入 state.json，操作请求会写入同目录的 reply.json。")).Style(s.LineHeight(1.4))
		ui.Row().Style(s.Align(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
			monitorField(tr("共享 ID"), 140, 1, func() ui.Element {
				return textInput(&view.shareID, "build-01").Key("monitor-share-id")
			})
			btn(tr("新建共享")).Disabled(view.busy).OnClick(func() { a.monitorLoad("create", strings.TrimSpace(view.shareID)) })
		})
		for _, state := range view.local.Monitors {
			monitorRule()
			path, _, _ := view.folder.Paths(state.ID)
			monitorItem(func() { monitorTitle(state) }, func() {
				copyMonitor(tr("复制路径"), path)
				if view.removing == state.ID {
					btn(tr("取消")).OnClick(func() { view.removing = ""; a.bump() })
					btn(tr("确认删除")).Disabled(view.busy).OnClick(func() { view.removing = ""; a.monitorLoad("remove", state.ID) })
				} else {
					btn(tr("删除")).Disabled(view.busy).OnClick(func() { view.removing = state.ID; a.bump() })
				}
			})
		}
	})
}

func copyMonitor(title, value string) {
	btn(title).OnClick(func() {
		copyText(value)
		ui.Current().Toast(tr("已复制"))
	})
}
