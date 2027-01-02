# ScriptBoard 完整开发与架构文档

[文档目录](README.md) · [简体中文 README](../README.zh-CN.md) · [English README](../README.md) · [`.bar` 设计指南](bar-design-guide.md) · [设计规范](../DESIGN.md)

本文档收录 ScriptBoard 的详细架构、图表与组件规范、数据源协议、AI 用量、MCP 工具、本地插件、自动更新与发布流程。

维护已有功能时，可先查[基础能力与代码入口](capabilities.md)。组件作者可直接查阅[远程 JSON 数据源](remote-sources.md)、[组件详情与数据详情](component-details.md)、[Data Fabric](data-fabric.md) 和[设备看板](monitor.md)。

---

## 目录

- [外观与复古图表](#外观与复古图表)
- [多语言机制](#多语言机制)
- [原生界面与渲染（MyGo 1.0）](#原生界面与渲染mygo-10)
- [页面与数据表](#页面与数据表)
- [全屏查看与 18+ 图表组件](#全屏查看与-18-图表组件)
- [本地插件开发](#本地插件开发)
- [数据源（多协议取数与高可用）](#数据源多协议取数与高可用)
- [AI 用量](#ai-用量)
- [首页快速录入与实时线](#首页快速录入与实时线)
- [菜单栏、`.bar` 组件与桌面悬浮窗](#菜单栏bar-组件与桌面悬浮窗)
- [MCP 服务器与完整工具列表](#mcp-服务器与完整工具列表)
- [社区市场（开放 GitHub 仓库）](#社区市场开放-github-仓库)
- [插件规范（`meta()` / 权限 / 平台）](#插件规范meta--权限--平台)
- [Kubai 图标数据](#kubai-图标数据)
- [自动更新与镜像](#自动更新与镜像)
- [发布流程（给维护者）](#发布流程给维护者)
- [项目目录结构](#项目目录结构)
- [已知限制](#已知限制)

---

## 外观与复古图表

「设置 → 外观」支持在 **默认（Paper & Ink）** 与 **Mac OS 9** 之间即时切换：

- **默认（Paper & Ink）**：克制的纸墨现代设计体系（浅色暖纸 `#F5F4F0` / 深色炭黑 `#131314`），普鲁士蓝克制点缀，等宽表格数字（`tnum`）。
- **Mac OS 9**：经典 Platinum 风格，含顶部经典菜单栏、横纹标题栏、扁平直角面板、方形复选框、点阵桌面与 12px 像素字体（Fusion Pixel 12px，OFL），深色系统下也保持经典浅色外观。
- **内容宽度**（设置 → 外观 → 内容宽度）：`自动`（默认，数据页铺满、文字页约 1120px）、`舒适`、`宽`（约 1600px）、`铺满`。

图表内置三种复古样式（**任意皮肤下均可使用**，在全屏查看的「样式」中选择）：
- **条纹柱**：柱体带有浅色横纹。
- **像素点**：数据点以方块像素呈现。
- **网格折线**：折线背后叠加竖向网格线。

---

## 多语言机制

「设置 → 语言」可选 **自动 / 中文 / English / 日本語 / Русский**。自动模式依次检查 `SCRIPTBOARD_LANG`、`LC_ALL`、`LC_MESSAGES`、`LANG` 和 macOS 的 `AppleLocale`，均未匹配时使用英文。

- 界面文本默认在源码中写中文，`tr("…")` 按语言查找 `src/i18n_en.go`、`src/i18n_ja.go` 或 `src/i18n_ru.go`。内部错误消息由 `src/i18n_msg.go` 的 `trMsg` 翻译。
- 普通脚本通过 `meta({ lang })` 的 `lang` 和 `render(ctx)` 的 `ctx.lang` 读取语言代码。语言代码包括 `zh`、`en`、`ja` 和 `ru`。
- 宿主会给 `meta(a)` 与 `render(ctx)` 的对象参数注入 `ctx.t(zh, en)`（`lang` 以 `zh` 开头返回中文，否则返回英文，`en` 为空回退中文）和 `ctx.format`（`number`/`compact`/`percent`/`money`/`bytes`/`time`/`dateTime`/`inZone`/`relative`/`duration`/`pad2`）。`ctx.tzOffset` 沿用宿主约定，单位为**秒**（UTC+8 = 28800）；格式化函数的 `opts.offset` 也接受分钟（UTC+8 = 480），缺省取运行时本地偏移并回退 480。固定偏移格式化走纯数学计算；涉及时区/夏令时用 `ctx.format.inZone(ts, "America/New_York", opts?)`（支持 `{seconds:false, timeOnly:true, dateOnly:true}`）和 `ctx.zonedTime(ts, ianaZone)`（返回 `{year, month, day, hour, minute, second, weekday, offsetSeconds, offsetMinutes, zone, abbreviation}`，`weekday` 0 为周日，未知时区返回 `null`），由宿主 Go `time.LoadLocation` + 内嵌 `time/tzdata` 提供精确夏令时，不依赖沙箱 `Intl` 时区库。组件自带的 `ctx.t` 函数或 `ctx.format` 键会被保留。字符串/null 参数不会被装饰。

---

## 原生界面与渲染（MyGo 1.0）

ScriptBoard 使用 MyGo 的 retained UI 与响应式信号体系原生渲染，依赖版本以 [go.mod](../go.mod) 为准。`src/kit.go` 封装按钮、分段选择器、开关、输入框、数字框、面板、菜单和表格等控件。图表与 Lucide 图标直接绘制在原生画布上。

```go
Chart(c, ChartProps{
    Data:     res.Chart, // 脚本返回数据（line / dot / candle 等）
    Style:    "area",    // 样式，留空则沿用数据声明
    Height:   320,
    Selected: sel,       // 悬浮选中点
    Full:     true,      // 全屏：多横轴标签 + 十字线坐标
})
```

---

## 页面与数据表

- **首页与多视图**：支持自定义多视图（如「总览」「网络排查」），卡片支持迷你 / 小 / 中 / 大 / 宽 5 档尺寸与 70%–160% 全局缩放，12 列响应式网格（窄屏 6 列，手机 <640px 自动切换为底部标签栏 + 2 列）。支持拖拽排序与右下角缩放。
- **组件列表与工作台**　在 `/edit` 搜索组件，点开后进入 `/edit/{id}`。宽窗口左侧预览，右侧配置或编辑，窄窗口上下排列。详见[工作台与显示位置](component-surfaces.md)。
- **数据表**　在「组件 → 新建组件 → 新建数据表」编辑单元格、增删行列、排序，或导入 Excel（`.xlsx`）、CSV（含 GBK）、TSV 和剪贴板内容。可导出带 BOM 的 CSV，也可将图表放到首页。

---

## 全屏查看与 18+ 图表组件

支持详情的图表卡片可从「详情」进入全屏查看。`.bar` 的入口和回退规则见[组件详情](component-details.md)。

- **三视图切换**：可视化 / 数据表（可排序筛选导出 CSV）/ 原始数据（含主备源诊断）。
- **实时交互**：数字缓动动画（0.35s）、悬浮十字线与坐标读数、键盘 `←/→/Home/End` 逐点巡检、点击固定锚点看涨跌幅、点击图例开关序列。
- **示例脚本**：见 `docs/examples/`（如 `retention-heat.js`、`price-panels.js`、`agy-resets.js`、`agy-resets.bar`）。

| `type` | 组件 | 数据结构 |
| --- | --- | --- |
| `line`（默认） | 折线 / 面积 / 点状 / 柱状 / 阶梯 | `series: [{name, color, points}]`, `labels` |
| `dot` | 点状图 | 同上 |
| `candle` | K 线 / 空心 K 线 / 美国线 / 收盘线 / 收盘柱 | `candles: [{o,h,l,c}]` + `labels`，或 `ticks: [{t,v}]` + `period`（宿主按秒/分/时/日/周/月聚合） |
| `gauge` | 剩余量圆环（≤30% 琥珀色，≤10% 红色） | `gauge: {used, limit, unit, label, reset}` |
| `barh` | 横置条形图 | `series[0].points`, `labels` |
| `heat` | 热力表（0–100，空格 `-1`） | `grid: {columns, rows: [{label, note, cells}], average, footer}` |
| `panels` | 多面板叠放（共享时间轴与十字线） | `panels: [{title, style, weight, series}]` |
| `combo` | 曲线加圆环 | `series`（支持 `offset`、`dashed`）, `rings: [{label, percent, text?, color?}]` |
| `progressRing` | 完成度环（`row` / `concentric` 同心环） | `progress: [{name, value, max, unit, color, to}]`, `ring: {...}` |
| `progressBar` | 独立进度条（`solid` / `gradient` / `neon` / `matrix` / `segmented`） | 顶层 `progressBar: {style, height, track, glow, segments, rows, cols, items: [...]}` |
| `donut` | 环形占比图 | `slices: [{name, value, color, unit}]`, `donut: {center, sub, thickness, neon}` |
| `checklist` | 待办 / 打卡清单 | `checklist: [{label, done, note, badge, color}]` |
| `kv` | 状态键值面板（单击复制） | `kv: [{label, value, sub, badge, status, color}]` |
| `countdown` | 倒计时 / 纪念日 | `countdown: [{label, target, start, note, color, to, style}]` |
| `clock` | 模拟指针 / 数字 / 多时区世界时钟 | `clock: {style: "analog"\|"digital"\|"world", seconds, color, neon, zones: [...]}` |
| `contrib` | 7 行打卡热力格 | `contrib: {cells: [{date, value, label}], color, max, weeks, unit, neon}` |
| `table` | 交互数据表格（排序 / 搜索 / CSV 导出） | `table: {columns: [...], rows: [[...]], searchable, striped, compact}` |
| `bento` | Bento 嵌套看板（网络连通性与分流出口） | `bento: {maskable, hero, probes, pills, cells, detailTitle, detailTable}` |
| `calendar` | 月视图日历（农历 / 干支 / 节气 / 节日） | `{type: "calendar"}` |

附加能力：
- **图片与轮播（`images`）**：`images: [{url, caption, source}]`，本地缓存并保留历史，支持 `layout: {image: "cover"|"inline"}`。
- **实况统计块（`stats`）**：`stats: [{label, value, sub}]`。
- **版面控制（`layout`）**：控制 `legend`、`summary`、`stats`、`actions`、`title`、`image`。

---

## 本地插件开发

本地插件无需登录或审核，应用启动时加载并每秒检测变动自动热更新：

```text
<数据目录>/plugins/<插件 id>/plugin.json
<数据目录>/plugins/<插件 id>/script.js
<数据目录>/plugins/<插件 id>/icons/<图标名>.svg   # 可选
<数据目录>/icons/<图标名>.svg                     # 可选，共用图标
```

`plugin.json` 示例：

```json
{ "id": "local-weather", "name": "本地天气", "icon": "cloud-sun", "description": "演示插件", "home": true }
```

数据目录：macOS 默认 `~/Library/Application Support/ScriptBoard/`，可通过 `SCRIPTBOARD_DATA` 环境变量覆写。

---

## 数据源（多协议取数与高可用）

在「设置 → 数据源」添加定时轮询数据源（1 分钟 / 5 分钟 / 1 小时），响应提取出的数值按小时和按天自动聚合：

- **协议**：`https://` / `http://`（支持直接粘贴 `curl`）、`tcp://host:port`、`file:///abs/path`、`exec:cmd args...`（不经 shell，默认关闭，需在设置中显式开启）。通过 `feed.Register(Protocol)` 可扩展自定义协议。
- **取数**：JSON 路径（如 `data.price`、`data.items.#.v`）或正则首捕获组。
- **高可用机制**：
  - **重试与退避**：超时 / 5xx / 429 / 408 自动指数退避重试（默认 2 次，上限 8s + 随机抖动），4xx 不重试。
  - **备用请求（Fallbacks）**：主请求失败或提取失败时依次回退，并在卡片标注实际生效的备选源。
  - **熔断器**：连续失败 3 次后进入指数退避（最长 1 小时），任意一次成功或手动点击刷新立即恢复。
  - **保底缓存与并发限制**：保留最后一次成功样本（`stale: true`），同源防重入，到期源最多 4 路并发。

脚本在 `meta()` 声明 `feeds: ["id"]`，在 `render(ctx)` 读取 `ctx.feeds.id`（含 `hour`、`day`、`latest`、`latestAt`、`stale`、`error`、`fails`）。

普通脚本的 `meta().sources`、`.bar` 的 `<sources>` 和数据服务的 `data()` 各有独立的调度与缓存规则，见[数据入口选择](capabilities.md#选择数据入口)。

---

## AI 用量

「设置 → AI 用量」内置各家 AI 额度统计（对应内置 `ai-*` 脚本）：

| 提供方 | 数据来源 | 配置项 |
| --- | --- | --- |
| `claude-code` | 本机 `~/.claude/projects/**/*.jsonl`（按 `message.id + requestId` 去重，统计今日 / 本周 / 本月 / 5 小时窗口） | 免密钥；可填月额度 / 5 小时额度显示剩余量圆环 |
| `deepseek-balance`、`moonshot-balance`、`siliconflow-balance`、`openrouter-credits` | 各提供方公开余额 API | API 密钥（仅本地保存）与充值总额 |

注：余额接口按公开文档实现并用本地 Mock 服务测试，如需调整请查看 `src/internal/usage/balance.go`；通过 `usage.Register(Provider)` 可注册新提供方。

---

## 首页快速录入与实时线

- **快速录入**：在 `meta()` 声明 `inputs: [{ metric: "weight", label: "体重", unit: "kg", step: 0.1 }]`，卡片内直接呈现「数字框 + 记录」，录入值通过 `ctx.metrics.weight` 读取。
- **实时线**：在 `meta()` 声明 `live: { sources: ["ticker"], every: 5 }`（最短 5 秒），卡片可见时高频轮询并写入 `ctx.history.ticker`（默认保留 120–180 个点）。卡片不可见或离线时自动暂停。

---

## 菜单栏、`.bar` 组件与桌面悬浮窗

- **远程 JSON 接口**：用 `<sources>` 声明地址、凭据、超时、刷新和缓存策略，再从 `$metrix.sources` 读取数据。参见[远程数据源](remote-sources.md)和[远程待办示例](examples/remote-source.bar)。

- **普通 JS 脚本**：在 `meta()` 中声明 `menubar: true`，返回 `menubar: { title, tooltip, mono, click }` 与 `menu: [...]`，支持浮动面板（`panel`）、原生下拉菜单（`menu`）和打开详情（`open`）。
- **声明式 `.bar` XML 组件**：支持权限声明、输入参数（`select` / `boolean` / `text` / `password`）、凭据提供器、持久化存储、Cookie 会话、`$ui.navStack` 多级导航栈与 `$ui.worldMap` 离线矢量地图，详见 [`.bar` 菜单栏组件设计指南](bar-design-guide.md)。
- **桌面悬浮窗**　在组件的「配置 → 显示位置」中单独开启，可调整穿透、浮动面板和窗口位置。`.bar` 优先显示 `desktop`，缺省时依次尝试 `panel`、`card`。

### 展示位置与启停

- 总览通过 `home` 选择卡片。自定义视图各自保存成员和布局。从当前视图移除卡片不会删除组件。首页和桌面悬浮窗支持打开组件详情。安装 [SBA](sba.md) 时若指定了窗口集合，宿主只提供集合中允许且当前平台支持的入口。
- `bar_save` 和 `tray_set` 的 `enabled` 仅控制菜单栏固定状态。移除图标保留其他位置和点击模式。新建 `.bar` 默认固定，更新时省略的位置、总览状态和用户自定义名称都会保留。普通 JS 没有手动指定点击方式时沿用脚本声明。`tray_list` 用 `auto` 表示跟随脚本。
- `.bar` 的 `paused: true` 对应「已停用」。停用会结束实例和任务文件监听，关闭弹窗、托盘及桌面窗，保留各位置配置。首页保留可重新启用的占位卡。恢复使用 `paused: false`，或在工作台重新启用组件。两者同时指定时 `paused` 优先。外部 Python 进程独立运行，恢复后从文件读取当前状态。
- 首页和菜单共享组件实例，滚动、输入焦点按位置保存。定时刷新考虑当前视图、详情、菜单栏和桌面窗。主窗口隐藏时保留菜单栏和桌面窗口的刷新。离线时本地任务监听仍可使用。
- `bar_save` 在校验源码、组件类型、输入和位置配置后一次写入。删除组件会同步清理总览、自定义视图、桌面窗、菜单栏、输入、授权和样式。删除 `.bar` 还会移除该组件的数据目录，包括任务文件和回执。

---

## MCP 服务器与完整工具列表

应用内提供 HTTP MCP 服务器（设置 → MCP 服务器，默认关闭，开启后使用 `Authorization: Bearer <密钥>`，支持局域网、只读模式与一键复制客户端配置），同时支持 `--mcp-stdio` 或独立二进制 `src/cmd/sbmcp`。

新建组件优先分发为 `.sba`。JS、BAR、表格和 model-js 都是包内的数据提供者。若连接的 MCP 在 `tools/list` 中提供 `sba_create`，可直接打包；v0.3.15 先使用本地 SBA CLI，再导入或调用 `sba_install`。详见 [SBA MCP 接口与版本说明](sba-mcp.md#version-compatibility)。

下表按功能归类。当前构建的完整输入结构可通过 [`tools/list`](capabilities.md#扩展-mcp) 获取。工具出现在清单中时，调用仍受只读设置、权限和宿主能力限制。

| 工具 | 作用 |
| --- | --- |
| `sba_create`（v0.3.15 之后的主分支） | 从清单、源码和可选的组件定义生成一个 `.sba`。连接可写客户端时可传 `install: true` 直接安装或更新 |
| `sba_inspect` / `sba_install` | 检查或安装已有组件包 |
| `sba_list` / `sba_export` | 列出已安装的包，导出当前版或上一版 |
| `plugin_list` / `plugin_get` | 列出或读取本地插件清单与源码 |
| `plugin_save` / `plugin_delete` | 编译校验后保存插件（支持 `menubar`、`position`、`size`）或删除插件 |
| `plugin_guide` / `script_check` | 输出最新插件开发规范，或静态校验脚本元信息、图标与菜单栏配置 |
| `icon_add` / `icon_list` / `icon_catalog` | 保存安全 SVG 图标、列出可用图标或按分类浏览内置 Lucide 图标。传入 `library: "kubai"` 可搜索动态图标 |
| `kubai_preview` | 通过图标名称生成悬停动画 GIF，支持 `size` 和 `dark` |
| `bar_design_brief` | 根据需求查找匹配模板、已有 ID 和需要向用户确认的问题 |
| `bar_guide` / `bar_templates` | 获取 `.bar` XML 开发规范与内置模板 |
| `bar_check` / `bar_run` / `bar_preview` | 校验并预览组件。后两者支持 `steps` 连续操作和 `notifications` 模拟通知记录 |
| `bar_save` / `tray_set` / `bar_cookies_set` | 保存 `.bar` 组件、配置菜单栏与桌面显示位置或导入 Cookie 会话 |
| `bar_inputs_set` | 按清单更新指定配置字段，保留其他值并隐藏返回结果中的密码 |
| `menubar_show` / `menubar_action` | 获取可用事件，再按 `key` 与 `event` 操作运行中的 `.bar` 面板 |
| `component_notify` | 通过桌面应用为已授权的组件发送系统通知 |
| `app_info` / `widget_catalog` / `script_run` | 查看宿主能力和组件类型，试运行普通脚本 |
| `table_list` / `table_get` / `table_save` / `table_append` | 查看、保存数据表或追加行 |
| `tray_list` / `desktop_widget_list` / `desktop_widget_set` | 检查菜单栏和桌面挂件，调整挂件设置 |
| `tray_set` 的 `desktopControl` | 为单个组件选择悬浮入口，默认 `off`，可选 `button`、`switch`。自定义菜单项和开关见[开发示例](bar-design-guide.md#可选的单组件桌面悬浮入口) |
| `bar_list` / `bar_get` / `bar_delete` / `bar_template_get` / `bar_icon_prepare` | 管理 `.bar` 组件、读取模板和准备托盘图标 |
| `bar_cookies_get` / `bar_cookies_clear` / `bar_storage_get` / `bar_storage_set` / `bar_storage_clear` | 管理组件会话与本地存储 |
| `bar_detail_schema` / `bar_detail_validate` / `bar_detail_preview` / `bar_detail_snapshot` | 查询节点约束，校验、渲染并检查详情快照 |
| `monitor_guide` / `monitor_status` / `monitor_discover` / `monitor_connect` / `monitor_forget` | 查看设备接入指南、发现设备与管理配对 |
| `monitor_list` / `monitor_read` / `monitor_publish` / `monitor_reply` / `monitor_remove` / `monitor_pin` / `monitor_control` | 读写共享状态、固定看板和操作远程控件 |
| `feed_list` / `feed_get` / `feed_save` / `feed_delete` / `feed_test` | 管理和测试定时采样数据源 |
| `cmd_list` / `cmd_get` / `cmd_save` / `cmd_style_set` / `cmd_delete` | 管理主机命令与结果显示样式 |
| `cmd_test` / `cmd_run` / `cmd_history` / `cmd_history_clear` | 执行命令和管理历史，`cmd_test` 运行后不写入历史 |
| `cred_list` / `cred_get` / `cred_save` / `cred_import` / `cred_delete` | 管理凭据配置与导入 |
| `cred_sync_cdp` / `cred_login` / `cred_cancel` / `cred_history` / `cred_explain` | 同步登录状态、管理登录流程和查看诊断 |
| `fabric_guide` / `fabric_check` / `fabric_catalog` / `fabric_invoke` / `fabric_traces` | 检查数据声明、浏览操作、调用和查看追踪 |
| `fabric_config_get` / `fabric_config_set` / `fabric_component_expose` | 管理数据服务配置及组件暴露范围 |
| `pipeline_list` / `pipeline_get` / `pipeline_save` / `pipeline_delete` / `pipeline_run` | 管理和执行数据流水线 |
| `fabric_adapter_list` / `fabric_adapter_save` / `fabric_adapter_delete` | 管理协议适配器挂载 |

实时操作和真实通知需要桌面应用的可写 HTTP MCP 服务。`.bar` 使用 `<permissions><notifications/></permissions>` 和 `$metrix.notify`，详见[表单、表格与系统通知](bar-design-guide.md#5-表单表格与系统通知)。普通桌面脚本在 `meta()` 声明 `needs: ["notifications"]`，在触发条件成立时返回 `notification: {title, body, id, subtitle, silent}`，其中 `title` 必填。连续相同的通知会去重，条件解除时省略该字段。编辑器预览和 `script_run` 不实际投递。

独立 stdio 二进制构建与配置：

```bash
go build -o bin/sbmcp ./src/cmd/sbmcp
```

```json
{
  "mcpServers": {
    "scriptboard": { "command": "/abs/path/to/ScriptBoard/bin/sbmcp" }
  }
}
```

---

## 社区市场（开放 GitHub 仓库）

采用 **开放 GitHub 仓库（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)）+ Cloudflare Pages Functions 无状态网关** 架构，免注册登录即可浏览、安装和发布 `.js` / `.bar` 组件：

- 默认从 GitHub 公开仓库读取目录、组件和预览。免登录发布仍使用 `https://scriptboard.pages.dev/api/market/publish`。旧版客户端可将社区地址切换成 `https://github.com/mcxen/ScriptBoard-Market` 以只读方式安装。
- 网页市场目录：[b.xpai.uk/ScriptBoard-Market](https://b.xpai.uk/ScriptBoard-Market/)，支持搜索全部社区组件并按类型、分类筛选；目录、海报和图片由 GitHub Pages 静态发布。
- 官方社区组件的分享链接指向 `https://github.com/mcxen/ScriptBoard-Market/blob/main/share/<id>.md`。仓库中的 `scripts/share` 生成安装说明、二维码海报和封面，`share.yml` 将图片和可选的唤起页面发布到 GitHub Pages。分享内容取自社区公开元数据。
- `scriptboard://widget/<id>` 只打开官方组件的说明和权限页，需要用户点击安装或更新。离线时可查看已缓存的组件。使用自建源时不自动切换社区。
- 支持 `PUBLISH_MODE=direct|pr` 开关，应用内可在「设置 → 社区」切换自建网关或任意公开 GitHub 仓库。

```bash
SB_COMMUNITY_URL=https://github.com/mcxen/ScriptBoard-Market go test -v ./src/internal/community/ -run TestLiveMarket
SB_LIVE_SLUM=1 CGO_ENABLED=0 go test -count=1 ./src -run TestOpenSlumSharedDashboard
```

---

## 插件规范（`meta()` / 权限 / 平台）

所有脚本（内置、社区、本地插件、自建）均由 `src/internal/spec` 统一校验：

```js
export function meta() {
  return {
    name: "Claude Code 用量",
    description: "读取本机 Claude Code 日志，统计用量和剩余",
    version: "1.0.0",
    platforms: ["desktop"], // desktop / mobile / macos / windows / linux / android / ios
    needs: ["files"],       // network / files / exec / key
    usage: ["claude-code"],
    sources: {},            // 支持 URL 字符串、请求对象 {url, method, headers, query, body, paging, fallbacks} 或候选数组
    vars: [],               // 可切换变量，URL 中用 {key} 占位
    dims: [],               // 视图维度切换
  };
}
```

- **权限隔离**：`files`、`exec`、`key` 属于敏感能力，非内置脚本须经用户在编辑页逐项授权后方可运行，且可随时撤销。
- **沙箱约束**：脚本不直接访问网络或文件系统，取数由宿主完成并自动缓存；单次执行超过 3 秒或内存超过 16 MB 会被强制中断。
- **平台模拟**：开发时可通过 `SCRIPTBOARD_OS=windows` 或 `SCRIPTBOARD_PLATFORM=mobile` 模拟目标平台规则。
- **`.bar` 平台与本机能力**：`.bar` 根节点使用 `platforms="macos"` 等属性声明平台；需要相机时声明 `<permissions><camera-preview /></permissions>`。它与 JS `meta().platforms` / `needs` 走统一能力契约，社区组件的本机摄像头预览必须由用户单独授权。


---

## 卡片与菜单的一次性触发动作（`fabric:` / `command:`）

普通 JS 卡片的 `render()` 与 `sources` 适合展示数据，不适合执行开关机等副作用：把写 URL 放进 `sources` 会在定时刷新或重启恢复时重复执行。为此，宿主支持由用户点击显式触发的声明式动作，仅执行一次，不持久化参数：

- **卡片按钮**（`render()` 返回的 `actions`）与**菜单项**（`menu` 项）支持：
  - `action: "fabric:self/<operation>"`：调用本组件 `data()` 中声明的操作。推荐写 `self` 或 `data().id`，不能跨组件调用其他组件的操作。通过 `params` 传参数对象，可通过 `input` 传完整 input 对象。
  - `action: "command:<cmdId>"`：执行一个已在「命令任务」中保存的本机命令。参数可通过 `params` 覆盖。
  - 参数模板：字符串里的 `{key}` 替换为当前 `ctx.vars[key]` 的文本，`{{key}}`（整值）解析为布尔或数字（如 `"value": "{{count}}"`）。
- **权限与执行语义**：
  - 仅在用户点击按钮或选择菜单项时执行，绝不由 `render()`、定时器或自动刷新触发。
  - `fabric:` 仅允许执行本组件自己的 `data()` 操作；参数通过 `InvokeOptions.Vars` 传入当前组件 `vars`，不会覆盖其他组件或全局持久化变量。
  - `command:` 需要满足：脚本 `meta().needs` 声明 `"exec"`、用户在编辑页为该脚本授权 `exec`（内置可信命令如 `net-ping` 除外）、设置里开启「允许 exec」且平台为桌面端。离线模式下直接拒绝。
  - 执行在后台 goroutine 异步运行（超时最长 30 秒或命令超时 + 5 秒），完成后弹出 Toast 回执，并强制刷新卡片只读数据源以反映最新状态（不重放 `meta.commands`）。
- **向后兼容**：`render(ctx)` 的 `ctx.features.triggerActions === true` 表示宿主支持该机制。社区包可通过此字段在新版客户端输出控制按钮、在旧版客户端回退为纯只读展示。
- **数据详情参数表单**：在 `data().operations` 的操作声明中配置 `inputFields`（数组项含 `key`、`label`、`type: "string"|"number"|"boolean"|"password"`、`default`、`required`、`placeholder`），数据详情页会自动渲染表单与「执行操作」按钮，将一次性参数传入 `Invoke`；未声明 `inputFields` 的写操作则显示 JSON 参数输入框。写操作不再只是「仅展示已有结果」。

---

## Kubai 图标数据

`src/internal/kubai` 使用 Kubai Icons for MyGo v0.28.1 的图标和动效数据，由 ScriptBoard 的 MyGo 1.0 绘制层播放。无需下载运行时资源。`python3 tools/sync_kubai.py` 按 Go 模块校验和重新生成图标索引、动效算法和 `resources/Kubai-Notices.txt`。升级时一并核对版本、校验和、许可和图标数量，运行 `go test ./src/internal/kubai ./src/internal/mcpsvc ./src`。用法见[动态图标与 MCP 预览](bar-design-guide.md#kubai-动态图标)。

## 自动更新与镜像

应用启动约 10 秒后检查一次更新，此后每天检查一次（设置 → 关于 → 更新）：
- **接收 Beta 版更新**：正式版默认关闭，手动安装的 Beta 版默认开启。手动选择会保留。开启后同时检查正式版和 Beta 版，按版本号选择更新，例如 `0.4.0-beta.2` → `0.4.0-beta.10` → `0.4.0`。关闭后只检查正式版，不会降级。Android 仍需手动下载安装 APK。
- **Ed25519 签名校验**：所有更新包均使用发布者私钥签名，应用内置公钥（`mygo.json` 与 `src/update.go` 一致性由单测保证），签名不匹配拒绝安装。
- **镜像回退**：支持「自动（中文环境优先 `tvv.tw` 镜像，否则 GitHub）/ GitHub / tvv.tw 镜像」；镜像超时或校验失败时自动回退至 GitHub。
- **非自动更新场景**：开发构建或包管理器安装（如 `/opt` 下的 `.deb`），直接覆盖安装新包即可。

---

## 发布流程（给维护者）

1. 更新 `mygo.json` 的 `version`、`CHANGELOG.md` 的 `## <版本>` 章节及官网版本号。更新说明使用 Markdown 语言段落：`### 简体中文`、`### English`、`### 日本語`、`### Русский`。`mygo build` 会把整段写入更新清单，应用启动器按当前界面语言截取对应段落，找不到时回退 English。
2. 首次初始化密钥对：`go tool mygo keygen -o <dir>`，将公钥写入 `mygo.json`，私钥存入 GitHub Secrets（`MYGO_UPDATER_PRIVATE_KEY`）。
3. 打标签并推送：`git tag v0.x.y && git push origin v0.x.y`。发布 Beta 时，使用形如 `0.4.0-beta.1` 的版本号和对应的 `v0.4.0-beta.1` 标签。工作流会标记为 GitHub Pre-release，正式版用户的 Latest 不受影响。
4. `.github/workflows/release.yml` 自动执行：单测 → 创建草稿 Release → 构建并签名上传 macOS（universal）、Windows（amd64/arm64）、Linux（amd64/arm64）与 `update-*.json` → 校验资产完整性 → 公开发布并追加 `tvv.tw` 镜像链接（Android APK 为独立作业）。
5. 本地构建：`go tool mygo build`（桌面）或 `go tool mygo build -platform android`（需 Android SDK/NDK + JDK 17）。

---

## 项目目录结构

| 路径 | 说明 |
| --- | --- |
| `src/main.go`, `src/app.go`, `src/kit.go` | 应用入口、主状态、MyGo 1.0 控件封装与响应式布局 |
| `src/home.go`, `src/layout.go`, `src/fullview.go`, `src/stats.go` | 多视图首页、12 列卡片网格、全屏视图与统计 |
| `src/chartview.go`, `src/charts2.go`, `src/progress_view.go`, `src/widgets_view.go`, `src/bento_widget.go`, `src/calendar_view.go` | 18+ 图表与交互组件渲染 |
| `src/bar_*.go`, `src/menubar.go`, `src/desktop_widget.go` | `.bar` 运行时、菜单栏与桌面悬浮窗 |
| `src/component_*.go`, `src/detail_window.go` | 组件工作台、窗口能力判断与独立详情窗 |
| `src/internal/sba`, `src/cmd/sba`, `src/cmd/sbabench` | 组件包定义、打包命令与基准测试 |
| `src/editor*.go`, `src/table_app.go`, `src/transfer.go` | 可视化 / 源码编辑器、数据表与导入导出 |
| `src/community.go`, `src/plugins_app.go`, `src/permissions.go` | 社区市场、本地插件热加载与权限授权 |
| `src/settings*.go`, `src/skin*.go`, `src/i18n*.go` | 独立设置窗口、Paper & Ink / Mac OS 9 主题与多语言 |
| `src/internal/engine`, `src/internal/bar`, `src/internal/barui` | `moejs` 脚本引擎、内置脚本、`.bar` XML 解析、实例和原生渲染 |
| `src/internal/fabric`, `src/fabric_stage.go` | 数据能力发现、操作调用、流水线、协议适配和工作台 |
| `src/internal/cred`, `src/internal/cmdrun`, `src/internal/monitor` | 凭据管理、主机命令与设备看板 |
| `src/internal/feed`, `src/internal/netprobe`, `src/internal/usage` | 多协议高可用数据源、网络探测与 AI 用量 |
| `src/internal/store`, `src/internal/cache`, `src/internal/table` | 本地数据存储、响应历史缓存与表格解析 |
| `src/internal/spec`, `src/internal/caps`, `src/internal/mcpsvc` | 插件规范校验、平台能力与 MCP 服务 |
| `src/cmd/sbmcp` | 独立 stdio MCP 服务器 |
| `website/`, `src/community/` | 双语官网与 Cloudflare Pages / Worker 社区网关 |

---

## 已知限制

- AI 余额提供方按公开文档与 Mock 测试编写，首次填入真实 API 密钥时请留意接口变动。
- 数据源健康状态仅存内存；`file://` 与 `tcp://` 可访问本机与内网，请仅用于本人配置的数据源。
- 界面内置中文、英语、日语和俄语。社区脚本的语言由其作者自行决定。
- 本地插件目录采用每秒轮询而非操作系统原生文件监听；Android 后台周期轮询（WorkManager）尚未接入。


### 彩色磁贴卡片布局（`tiles`）

参考「晴彩天气」的分层布局，普通 JS 脚本可在 `render(ctx)` 返回 `tiles` 对象（需 `ctx.features.tileBoard === true`）：
- `hero: {title, value, note, icon, tone, progress, action}`：顶部大读数卡（色调支持 `amber` / `mint` / `rose` / `sky` / `lilac` / `blue` / `green` / `neutral`；`progress` 为 0–100 进度条，`action` 为右上角快捷按钮）。
- `items: [...]`：两列彩色磁贴网格（宽屏 4 列），磁贴结构同 `hero`，点击整个磁贴触发其 `action`。
- `shortcuts: [...]`：底部实心色快捷操作条。
- `ranges: [{label, unit, min, max, step, value, param, action}]`：滑块调节区。拖动只更新本地预览读数，点击「应用」才把当前滑块值写入 `action.params[param]` 后单次触发 `action`。
- 小尺寸卡片自动折叠为只显示 `hero`；首页、桌面浮窗、详情页共用同一渲染器。未提供 `tiles` 或不支持该特性的宿主继续使用普通图表/KV 渲染。

### 通用加密原语（`crypto`）、加密存储（`kv`）、函数数据源与原生二维码

这四项都是面向所有脚本的通用基础能力，不含任何特定厂商协议。脚本侧特征检测：`ctx.features.crypto`、`ctx.features.secureStorage`、`ctx.features.customSources`、`ctx.features.nativeQR` 均为 `true`。

- **`crypto`（沙箱内置，同步 API，`meta()` / `render()` / 数据源 / 写操作均可用）**：
  - `crypto.sha1 / sha256 / sha512(msg, inputEnc?, outFmt?)`：`inputEnc` 支持 `"utf8"`（默认）、`"base64"`、`"hex"`；`outFmt` 默认 hex，传 `"base64"` 输出标准 base64。
  - `crypto.hmac(alg, key, msg, keyEnc?, msgEnc?, outFmt?)`：HMAC-SHA1/256/512。
  - `crypto.rc4(key, payload, keyEnc="base64", inEnc="utf8", outEnc="base64")`：内置跳过前 1024 字节密钥流（兼容 MIoT 等协议的 RC4-drop1024）。
  - `crypto.randomBytes(n)`（返回 base64）、`crypto.gunzip(base64)`（gzip 解压为 UTF-8 文本）、`crypto.base64Encode(str)` / `crypto.base64Decode(b64)`。
- **`kv`（加密键值存储，AES-256-GCM 加密落盘，主密钥以 0600 权限存于本机数据目录，零系统钥匙串弹窗阻塞）**：
  - API：`kv.get(key)`、`kv.getJSON(key, fallback)`、`kv.set(key, value)` / `kv.setJSON`、`kv.delete(key)`。
  - 命名空间按宿主脚本的 store ID 自动隔离，不同组件即使传相同 `data().id` 也不会互相覆盖或读取凭据。
  - `render()` 与 `meta()` 沙箱为只读（防止绘制循环写盘）；自定义函数数据源与 `data()` 写操作沙箱可写。单次值上限 512KB，键长 ≤128 字符。
- **自定义函数数据源 `sources: { name: { fetch: "fnName", args: {...}, ttl: 秒 } }`**：
  - 用于标准 HTTP URL 表达不了的数据读取（如先加密签名再 POST、protobuf、多步取 token 等）。
  - 脚本导出 `export async function fnName(args, ctx)`，沙箱内提供 `fetch`（单请求超时 20 秒）、`crypto`、可写 `kv`，无文件/命令执行能力。返回任意可 JSON 序列化值，作为 `ctx.sources.name` 交给 `render()`。
  - 宿主统一负责缓存、`ttl` 过期、离线模式回退、`sourceInfo` 标记和按 `scriptID + fn + args` 隔离缓存键；`args` 字符串里的 `{varKey}` 会自动用当前变量展开。
- **原生二维码 `result.qr`**：返回 `qr: { value: "https://…", label: "扫码说明", sub: "副标题", expires: 毫秒时间戳 }`，宿主直接用原生矢量矩阵绘制二维码（无需图片服务、无需 `network` 拉取二维码图片）。当 `qr.value` 非空时优先于普通图表/`tiles` 展示。

- **`tiles` 配件面板扩展（HomeKit 风格通用控件）**：
  - `Tile` 新增 `state`（`on` / `off` / `offline`，驱动状态圆点与明暗底色）、`detail`（磁贴右上角独立按钮动作，如切换调节目标而不触发主开关）、`options`（`[{label, checked, action}]` 模式/档位胶囊按钮组，点击立即触发 `action`）。
  - `TileBoard.groups`：`[{title, items}]` 分组磁贴（如按房间分组），固定高度首页卡片自动按剩余空间显示完整行不裁切，详情视图/浮动面板完整滚动展开。
  - 新增通用 `CardAction.Action`：`"detail"`（打开当前组件独立详情窗口）或 `"detail:<脚本ID>"`（打开指定组件独立详情窗口）；`set_var:` 点击后立即重绘并同步菜单栏。
  - 菜单栏多级下拉：`MenuEntry.items` 支持最多 4 层嵌套子菜单（原生 NSMenu），`fabric:` 菜单项支持 `params` 参数下发；新增菜单动作 `"panel"`（弹出该组件的菜单栏浮动配件面板），`menubar.click: "panel"` 时左键弹面板、右键打开完整多级菜单。

- **参数变量增强（`boolean` 与 `multi`）**：`meta().vars` 的 `type: "boolean"` 渲染为开关，在菜单栏变量子菜单中提供「开启/关闭」勾选；`type: "multi"` 以逗号分隔值保存多项，在组件参数表单渲染为可多选的胶囊按钮，在菜单栏变量子菜单中显示原生复选框列表（含「清空选择」项）。`Combinations` 不会展开这两类参数。通用动作新增 `action: "set_vars"`（一次批量更新 `params` 里的多个变量并立即持久化刷新）。

- **细粒度写操作锁与定向回读（防全卡连带刷新）**：单次触发动作（`fabric:`）互斥锁粒度默认精确到 `targetDid + propName`（或 `sceneId`，也可在 `params.lockKey` 自定义），点击一个设备的开关只锁该设备该属性，其他按钮在后台刷新期间依然可点击（不再因 `state.updating` 全卡变灰）。写完成后回读只刷新 `meta().refreshSources` 指定的数据源（通过 `FetchOptions.ForceOnly` 定向强制拉取，其他源走正常 TTL 缓存；未声明时只刷新短 TTL 或 live 的非 auth 源），绝不再重拉扫码长轮询等无关源。脚本可将写后最新值做短暂乐观缓存（如存入 `kv`），实现点击即时变色。
