# ScriptBoard 文档

[安装与快速入门](../README.zh-CN.md#下载与安装) · [English quick start](../README.md#quick-example) · [更新日志](../CHANGELOG.md)

## 第一次使用

1. 打开「组件 → 新建组件」。想看现成效果，可以直接选卡片模板或面板模板。想写脚本，可以选择「新建脚本」，粘贴[离线示例](../README.zh-CN.md#最小脚本示例)并保存。
2. 打开组件工作台，在「配置 → 显示位置」选择首页、菜单栏或桌面悬浮窗。切换预览只改变工作台里的画面。可用位置取决于组件声明和当前平台，参见[显示位置与开关](component-surfaces.md)。
3. 需要查看完整记录时，打开[组件详情或数据详情](component-details.md)。要从另一台电脑查看任务进度，先按[远程看板指南](monitor.md)配置两端设备。

## 编写组件

| 目标 | 先读 | 可打开的示例 |
| --- | --- | --- |
| 用 JavaScript 绘制图表 | [图表类型与字段](development.md#全屏查看与-18-图表组件) | [多面板行情](examples/price-panels.js) · [留存热力表](examples/retention-heat.js) |
| 做一个菜单栏面板 | [`.bar` 设计指南](bar-design-guide.md) | [Pulse 模拟流量](examples/pulse.bar) · [天气卡片](examples/weather-pastel-cards.bar) |
| 让面板和详情页共享选择 | [面板与详情联动](component-details.md#panel-与-detail-联动) · [节点与控件](detail-style.md) | [交互控件](examples/detail-controls-demo.bar) · [地图](examples/field-atlas.bar) · [分类导航](examples/rail-demo.bar) |
| 在列表、网格和海报之间切换 | [详情布局](detail-style.md) | [社区列表](examples/forum-hub.bar) · [热度榜](examples/anime-trending.bar) · [放送日历](examples/anime-airing.bar) · [每日海报](examples/douban-daily-poster.bar) |
| 让 AI 帮你写组件 | [MCP 连接与工具](development.md#mcp-服务器与完整工具列表) · [SBA MCP API](sba-mcp.md) | [打包请求示例](sba-mcp.md#create-a-package) |

## 接入数据

先按[数据入口对照表](capabilities.md#选择数据入口)选择取数方式。以下示例中，远程接口需要网络，Magpie 示例需要本地网关。

| 需求 | 指南与示例 |
| --- | --- |
| 为面板读取 JSON，处理加载、缓存和重试 | [远程数据源](remote-sources.md) · [远程待办](examples/remote-source.bar) |
| 比较同一数据在 JS 和 `.bar` 中的写法 | 配额重置 [JS](examples/agy-resets.js) / [BAR](examples/agy-resets.bar) · Magpie [JS](examples/magpie-quotas.js) / [BAR](examples/magpie-quotas.bar) |
| 让多个组件共用定时采样结果 | [多协议数据源](development.md#数据源多协议取数与高可用) |
| 将组件数据提供给流水线或其他客户端 | [Data Fabric](data-fabric.md) · [SBA 与数据中心](sba-data-center.md) · [Open SLUM](examples/open-slum.bar) |
| 跟踪本机任务或远程任务 | [本机任务与回执](bar-design-guide.md#51-跟踪本地脚本并在中途确认) · [task_board.py](examples/task_board.py) · [设备配对](monitor.md) · [monitor.py](examples/monitor.py) |
| 通过宿主命令读取本机信息 | [权限与平台](development.md#插件规范meta--权限--平台) · [Wi-Fi 信息卡](examples/wifi-permit.bar) |

## 打包与维护

- [SBA 包结构、安装与 CLI](sba.md)覆盖从源码到 `.sba` 的流程。对照示例可查看[多窗口](../examples/sba/waterlog)、[SQLite 计数器](../examples/sba/sqlite-counter)、[数据操作](../examples/sba/data-center-readout)和[节律](../examples/sba/rhythm)。
- [开发与架构](development.md)介绍应用构建、插件、自动更新和发布。[基础能力与代码入口](capabilities.md)按改动目标列出源码和回归命令。
- [设计系统](../DESIGN.md)说明界面用色与排版。[社区组件选片与分镜](community-film.md)列出 Card、Panel、Detail 的操作示例。[英文宣传片工程](../tools/promo/README.md)说明如何用 MyGo 导出两支视频和单帧。

## 实测与历史资料

[SBA 离线基准](sba-bench.md)和[节律专项实测](sba-rhythm-bench.md)列出了测试条件与复现命令。[社区组件审计](community-component-audit.md)和[桌面数据中间层文章](blog-desktop-data-middleware.md)记录了当时的版本和设计背景。
