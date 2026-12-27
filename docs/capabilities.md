# ScriptBoard 基础能力与代码入口

[开发文档](development.md) · [组件详情](component-details.md) · [远程数据源](remote-sources.md) · [数据服务](data-fabric.md) · [设备看板](monitor.md)

维护组件时，先区分三个问题。`spec` 判断组件能在哪些平台运行，`fabric` 判断组件提供哪些数据操作，宿主再根据组件声明、运行快照和用户设置决定显示入口。一个组件可以同时提供界面和数据操作。

## 从需求定位实现

| 要改的行为 | 首先查看 | 需要一起验证的入口 |
| --- | --- | --- |
| 新增平台、能力或限制 | [caps](../src/internal/caps/caps.go) 定义词表，[spec](../src/internal/spec/spec.go) 的 `Resolve` 合并声明和推断，`ForScript` 叠加社区约束 | [宿主判断](../src/plugin_spec.go)、[权限](../src/permissions.go)、MCP `script_check` |
| 普通 JS 卡片、图表、全屏视图 | [engine](../src/internal/engine/engine.go) 编译和调用脚本，[WidgetSpec](../src/internal/engine/widget_spec.go) 描述组件，[注册表](../src/widget_registry.go) 选择 `ComponentView` | `RenderCard`、`RenderFull`、MCP `widget_catalog` |
| `.bar` 生命周期和交互 | [解析](../src/internal/bar/parse.go) → [实例](../src/internal/bar/runtime.go) → [快照与动作](../src/internal/bar/vdom.go) → [原生渲染](../src/internal/barui/render.go) | [宿主管理](../src/bar_manager.go) 的 `ensureBarInstance`、`onBarUpdate` 和关闭路径，MCP `bar_run` |
| 表格、进度条、图表数据归一化 | [controlmodel](../src/internal/controlmodel/model.go) 的 `ParseTable`、`ParseProgress`、`ParseChart` | 普通脚本和 `.bar` 两条渲染路径。CSV、JSON、XLSX 导入由 [table](../src/internal/table) 负责 |
| 组件详情与展示位置 | [能力判断](../src/component_caps.go)、[详情声明](../src/internal/bar/detail_schema.go)、[详情尺寸](../src/internal/barui/detail.go) | [菜单栏](../src/bar_menubar.go)、[桌面挂件](../src/desktop_widget.go)、[详情窗口](../src/detail_window.go) |
| 读写模型、导入和升级 | [store](../src/internal/store/store.go) 的 `Open`、`SaveComponent`、`ApplyScriptChanges` | [本地插件](../src/internal/plugins/plugins.go)、[社区包](../src/internal/community)、[导入导出](../src/transfer.go) |
| 凭据和主机命令 | [cred.Manager](../src/internal/cred/manager.go) 管理凭据及请求匹配，[cmdrun.Runner](../src/internal/cmdrun/runner.go) 校验命令、检查执行权限、记录结果 | `cmd_test` 也会执行命令，区别在于不写历史。预览测试使用 `mockCommands` |
| 设备读数、通知和摄像头 | [monitor](../src/internal/monitor) 处理设备发现与状态交换，[notify](../src/internal/notify) 定义消息，[mirrorcam](../src/internal/mirrorcam) 接入原生摄像头 | [设备页](../src/monitor.go)、[通知投递](../src/notifications.go)、[镜子](../src/mirror.go) |
| 领域数据和显示资源 | [calendar](../src/internal/calendar)、[usage](../src/internal/usage)、[netprobe](../src/internal/netprobe) 分别负责历法、用量和网络探测 | [colortheme](../src/internal/colortheme)、[iconcat](../src/internal/iconcat)、[kubai](../src/internal/kubai)、[多语言](../src/i18n.go) |

## 选择数据入口

| 目标 | 入口 | 生命周期和数据归属 |
| --- | --- | --- |
| 在一次脚本渲染中读取请求结果 | `meta().sources` → [engine.FetchRequests](../src/internal/engine/fetch.go) | 按请求处理缓存、备用请求和历史，供普通 JS 使用 |
| 多个组件共用定时采样的数值与聚合 | [feed.Runner](../src/internal/feed/runner.go) → `ctx.feeds` | 宿主用 `Due` 选出到期项，`Poll` 写样本。失败退避和忙碌状态属于该 Runner |
| 在 `.bar` 中显示可刷新的 JSON | `<sources>` → [sourceHost](../src/internal/bar/sources.go) → [sources.js](../src/internal/bar/sources.js) → `$metrix.sources` | 每个实例管理加载、取消与过期状态。持久化原始响应需显式配置 `cache`，请求经过 [source_http.go](../src/internal/bar/source_http.go) |
| 将操作暴露给其他组件、流水线或 HTTP 客户端 | `data().operations` → [Service.Catalog / Invoke](../src/internal/fabric/catalog.go) → [RunPipeline](../src/internal/fabric/pipeline.go) | [DataCache](../src/internal/fabric/cache.go) 管理操作结果和并发复用，[HTTPHandler](../src/internal/fabric/http.go) 提供网关入口 |

例如，只给一个菜单面板添加天气接口时，可从 [remote-source.bar](examples/remote-source.bar) 开始。需要按小时聚合一段历史时，走 `feed`。还需要让其他调用方按参数查询时，再确定 `data()` 的操作名、输入输出和版本。修改重试、离线或缓存规则前，先确认这些规则属于哪一条路径。

## 组件为什么出现在这里

[InspectSource](../src/internal/fabric/js_runtime.go) 为工作台、服务目录和 `CheckSource` 选择同一套解析逻辑。JS 通过 `render` 导出判断界面能力，`.bar` 从 XML 提取脚本并保留清单中的凭据和权限。校验执行提取出的脚本，目录保留完整 XML 供运行时使用。

| 源码情况 | 检查结果 `HasUI` | 工作台与目录 |
| --- | --- | --- |
| JS 只提供有效的 `data()` | `false` | 纯数据，工作台直接打开数据视图 |
| JS 同时导出 `render()` 和 `data()`，或 `.bar` 声明数据操作 | `true` | 默认可切换预览与数据视图 |
| 上一行的组件显式指定 `mode: "data-only"` | `true` | [IsDataOnly](../src/internal/fabric/types.go) 优先采用显式模式，目录的 `HasUI` 为 `false` |
| 没有数据声明、声明无法解析、空源码或原生表格 | 取决于源类型，解析失败时返回错误 | 不注册数据操作。宿主保留界面入口，便于继续编辑 |

- [scriptDataCap](../src/fabric_stage.go) 按本机脚本 ID 缓存一份结果，源码或 JS / `.bar` 类型变化时重新检查。表格和空源码直接跳过。此缓存只保存能力判断。
- `discoverComponents` 先收集原生和适配器组件，再加入内置 JS、已保存的 JS / `.bar`。后加入的同 ID 项覆盖前一项。最后扫描磁盘插件，只补缺失项。
- 操作按 `data().id` 查找。本机变量按保存的脚本 ID 查找。未同步的磁盘插件以清单 ID 作为声明的后备 ID，读取变量时加 `plugin-` 前缀。
- 是否显示卡片还受设备、`menuOnly` 等条件限制。详情入口由 `barDetailInfo` 决定，`custom` 打开自定义详情，`panel-fallback` 放大面板，`card-only` 和 `data-only` 隐藏通用详情按钮。

## 图片看板与翻页

普通 JS 脚本通过 `images` 返回图片列表。每张图片可提供 `url`、`caption` 和来源页 `source`。宿主下载后记录本地副本，并将仍有本地文件的历史图片纳入轮播。示例见 [必应壁纸](../src/internal/engine/scripts/bing.js)。

- 只需浏览本地图片时，可以省略 `pager`，或指定 `pager.key = "images"` 并配置 `wrap`、`drag` 和 `showProgress`。图片数量、说明和导航边界以本地可浏览列表为准。旧脚本的无键分页器在 `label` 与当前图片说明一致时也会使用图片分页。
- 如果翻页要重新执行 `render(ctx)` 生成其他内容，请给 `pager.key` 使用其他名称。普通脚本分页继续读取 `ctx.page`。
- [imageDeck](../src/image_deck.go) 共享组件选中位置，各展示区域独立等待解码、切换画面。翻页时，指向原图地址和来源页的复制及打开操作跟随当前图片，固定的自定义链接保持原值。
- [封面](../src/card_cover.go) 按实际宽高选择悬浮信息。空间有限时优先保留翻页和更多菜单，宽高达到 252 × 156 DIP 后显示简短说明，达到 440 × 270 DIP 后增加标题、完整日期和能放下的操作。单张图片省略翻页。`layout.image = "inline"` 可把图片放到正文中。
- [详情图库](../src/images_ui.go) 保留缩放与横向滚动，缩略图只解码可视区域及其相邻项。清理缓存时废弃对应的待处理解码请求，防止旧结果重新写入缓存。

## 扩展 MCP

[AllTools](../src/internal/mcpsvc/mcpsvc.go) 合并核心工具与 [extraTools](../src/internal/mcpsvc/tools_ext.go)。添加工具时同步注册输入结构和调用分发。`str`、`boolProp`、`intProp`、`numProp`、`obj` 每次创建独立的结构，工具可在局部追加枚举和范围。Monitor 沿用自己的可选 `required` 字段规则。

`bar_preview` 和 `bar_detail_preview` 共用 [callBarPreview](../src/internal/mcpsvc/tools_bar.go)。一次调用只创建一个沙箱，双主题按深色、浅色顺序渲染。卡片使用 `CardNode()`，详情使用独立布局，`narrow` 默认 390 × 844 DIP，显式宽高可以逐项覆盖。详情校验、预览和快照通过 [addDetailFields](../src/internal/mcpsvc/tools_detail.go) 共用尺寸、动作筛选和视觉审计。

从仓库根目录读取当前工具清单，无需启动桌面程序或监听 HTTP 端口。

```sh
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | CGO_ENABLED=0 go run ./src/cmd/sbmcp
```

## 回归验证

```sh
CGO_ENABLED=0 go test ./src ./src/internal/fabric -run 'Test(ScriptDataCapCacheTracksKindAndSource|DataFabricStagePureDataAndDualMode|CatalogPluginFallbackAndStorePrecedence|Phase1CatalogAndDataOnlyAndBarComponents)$'
CGO_ENABLED=0 go test ./src/internal/mcpsvc -run 'Test(DetailPreviewEntrypoints|BarCardPreviewAndAction|MCPBarDetailSchemaAndValidateLayouts|BarPreviewRendersTrayIcon)$'
CGO_ENABLED=0 go test ./src/internal/bar -run 'Test(Source|FetchSource)'
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go build ./...
go tool mygo vet .
```

离屏 PNG 能验证尺寸、布局和主题分支。涉及系统托盘、实际窗口焦点、摄像头、推送通知或原生视频时，还需在目标系统运行桌面应用验证。
