<div align="center">

# 盯盯板 · ScriptBoard

**用 Go 原生构建的桌面、菜单栏与悬浮窗脚本看板。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![社区市场](https://img.shields.io/badge/社区市场-浏览所有组件-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

平时如果想同时关注汇率、服务器延迟、接口状态、待办进度或者 AI 额度，往往要在浏览器标签页、菜单栏小工具和本地脚本之间来回切换。**盯盯板（ScriptBoard）** 把这些日常信息收进同一个原生客户端里：写一小段 JavaScript 或声明式 `.bar` 文件，就能按需显示在**首页看板、系统菜单栏面板和桌面悬浮窗**。

整个客户端基于 Go、MyGo 原生界面和嵌入式 `moejs` 运行时开发，不捆绑 Chromium 或 Node.js；同时也内置了 MCP 服务器，方便直接让 Claude Code、Cursor 等 AI 工具帮你写组件、跑校验、看明暗主题截图。

[下载安装](#下载与安装) · [30 秒写第一个组件](#最小脚本示例) · [方案对比与实测参数](#方案对比与实测参数) · [文档目录](docs/README.md) · [更新日志](CHANGELOG.md)

> 在线互动介绍页：[scriptboard.pages.dev](https://scriptboard.pages.dev) · 社区组件列表：[ScriptBoard 社区市场](https://b.xpai.uk/ScriptBoard-Market/)

![首页浅色](docs/images/readme-home-light.png)
![首页深色](docs/images/readme-home-dark.png)

<sub>注：首次安装仅预装「日历、天气、节律、ScriptBoard 运行状态」四个基础组件，均可在「组件 → 更多操作 → 删除组件」中移除，重启或升级不会自动装回。上方截图为添加其他组件后的自定义布局。</sub>

<details>
<summary>查看更多界面截图（网络排查 Bento · 菜单栏 `.bar` 管理 · 可视化与源码编辑 · 社区市场 · Mac OS 9 皮肤）</summary>

![网络排查视图](docs/images/readme-home-network.png)
![菜单管理与 .bar 组件](docs/images/readme-bar-studio.png)
![组件详情与双览预览](docs/images/readme-component-detail.png)
![开放社区市场](docs/images/readme-community-market.png)
![Mac OS 9 首页](docs/images/readme-mac9-home.png)

</details>

## 方案对比与实测参数

选择桌面看板或小组件工具时，常见的几种方案各有侧重，下面按架构和实际使用场景做一个客观对照：

| 对比项 | ScriptBoard | Electron 类桌面看板 | 菜单栏脚本工具（xbar / SwiftBar） | 自写 Python + cron 脚本 |
| --- | --- | --- | --- | --- |
| **渲染与运行时** | Go + MyGo 原生渲染 + 嵌入式 `moejs` | 捆绑 Chromium + Node.js | 原生系统菜单项 | 无自带界面，需另写前端或终端查看 |
| **桌面安装包体积** | 单架构 **16–23 MB**；macOS 通用包 **36.7 MB** | 通常 80–150+ MB | 通常 10 MB 以内 | 需自行维护 Python 运行时与依赖 |
| **增量更新体积** | **1.6–4.3 MB**（`.delta`，Ed25519 验签） | 全量或较大差量包 | 全量替换 | 手动更新脚本 |
| **支持窗口形态** | 同一组件可同时用于首页、菜单栏、桌面悬浮窗与详情页 | 桌面窗口为主 | 仅菜单栏下拉 | 终端输出或自建 Web 服务 |
| **支持平台** | macOS、Windows、Linux、Android | 桌面端为主 | 仅 macOS | 跨平台（无统一客户端界面） |
| **取数与登录态** | 内置 `http/tcp/file/exec` 轮询、本地 SQLite、钥匙串与 WebView Cookie 续期、本地 Data Fabric 网关 | 视具体软件而定 | 由脚本自行处理 | 需自行维护守护进程、重试与 Cookie |
| **AI 辅助开发** | 内置 MCP（HTTP / `sbmcp`），支持校验、试跑与明暗截图预览 | 需自行接入 | 无内置预览闭环 | 易受本机环境与依赖差异影响 |

### 可复现的实测数据

- **安装包与增量更新实测（以 `v0.3.16` 正式发布包为准）**：Windows 安装包 `18.4 MB`（amd64）/ `16.3 MB`（arm64），Linux `.deb` / `.rpm` / `.tar.gz` 约 `21.4–23.0 MB`，macOS Apple Silicon + Intel 通用 `.dmg` 为 `36.7 MB`；从 `v0.3.15` 升级至 `v0.3.16` 的 `.delta` 差量补丁为 `1.6–4.3 MB`。
- **`.sba` 组件离线加载实测**：在 Linux amd64、Go 1.27.3、`GOMAXPROCS=2`、`CGO_ENABLED=0` 环境下（测量从读取组件包到生成首个 VM 快照，不代表完整操作系统进程启动或 GPU 帧率）：
  - 轻量 `.sba` 组件冷加载中位数 **1.15–2.12 ms**，热复用刷新 **0.04–0.09 ms**（[详细报告与复现命令](docs/sba-bench.md)）。
  - 完整业务组件（内置「节律」，含 31 天 SQLite 历史数据及托盘/面板/分栏详情三视图）冷加载中位数 **14.41 ms**，已有 SQLite 打开与读取 **0.45 ms**（[节律专项实测](docs/sba-rhythm-bench.md)）。
  - 组件市场仅读取元数据时跳过源码与预览图解压，中位数 **0.08–0.32 ms**，比读取完整旧 ZIP 包快约 **5–9 倍**。

## 主要功能

- **一个组件，多处展示**：在[组件工作台](docs/component-surfaces.md)里按需勾选首页卡片、菜单栏面板、桌面悬浮窗与详情页，共享同一份逻辑与数据，分享时打包为单个 `.sba` 文件。
- **内置图表、模板与数据表**：提供 18+ 图表与信息卡片类型（折线、面积、自动周期聚合 K 线、剩余量圆环、热力表、多面板、霓虹/LED 点阵进度条、待办清单、倒计时、世界/指针时钟、打卡热力格、交互表格、网络 Bento 与农历日历等）；附带 10 套可视化模板（兼容组件支持原地无损切换）以及免写代码的 Excel / CSV 数据表。
- **多协议取数与本地数据网关**：支持 `http/curl`、`tcp`、`file`、`exec` 定时轮询，内置重试退避、备用源和熔断保护；提供本地 SQLite 存储、本机 Claude Code 用量统计、局域网/HTTPS [远程设备看板](docs/monitor.md)，以及可将解析结果复用到内网 HTTP/SSE 接口的 [Data Fabric](docs/data-fabric.md)。
- **内置 MCP 开发闭环**：开启 HTTP MCP 或运行独立 stdio 服务 `sbmcp`，让 Claude Code、Cursor、Codex 直接读写组件、跑沙箱校验并生成明暗双主题预览图。
- **本地优先与实用细节**：数据与凭据留在本地，无需账号登录即可浏览和发布到 GitHub 开放社区市场（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)）；非内置脚本访问本地文件或执行命令需按脚本单独授权；内置 Paper & Ink 浅/深色与经典 Mac OS 9 皮肤，自动更新全程校验 Ed25519 签名；macOS 端还附带一个纯本地的菜单栏化妆镜（支持 1–4 倍缩放与画面拖拽，关闭即停用相机，不录音也不保存画面）。

## 下载与安装

前往 [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) 下载对应平台安装包：

| 平台 | 安装包 | 参考体积（v0.3.16） |
| --- | --- | --- |
| **macOS**（Apple Silicon & Intel） | `scriptboard-<版本>.dmg` | 36.7 MB |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<版本>-amd64.exe`、`…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux**（amd64 / arm64） | `.deb`、`.rpm` 或 `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<版本>.apk` | 多架构完整包 |

- **macOS 首次打开**：安装包采用临时签名（ad-hoc），拖入「应用程序」后首次请右键选择 **打开**，或在终端执行一次：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：点击「更多信息 › 仍要运行」。
- **国内下载与更新**：每个 Release 页面末尾均附带 `tvv.tw` 镜像链接；应用内自动更新支持切换镜像，并强制校验 Ed25519 签名。

## 最小脚本示例

打开「组件 → 新建组件 → 新建脚本」，用下面的代码替换草稿并保存。这个示例完全离线运行，保存后预览区会显示 **22 ms** 和一条 6 点折线；在「配置 → 显示位置」打开首页开关，卡片就会出现在首页。

```js
export function meta() {
  return { name: "节点延迟", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "节点延迟",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "延迟", points }] },
  };
}
```

## 通过 MCP 让 AI 帮你写组件

在「组件」或「社区」页点右上角 `?` 可以直接复制现成提示词。常见工作流是让 AI 先调用 `bar_design_brief` 对齐字段与交互，再用 `bar_preview` 检查浅色和深色界面，最后通过 [`sba_create`](docs/sba-mcp.md) 打包；连接可写客户端时也能直接安装到当前应用。

在 **设置 → MCP 服务器** 开启后，可以直接复制 Claude Code、Cursor 或 Claude Desktop 的配置；如果要以独立 stdio 方式运行，按下面编译即可：

```bash
go build -o bin/sbmcp ./src/cmd/sbmcp
```

```json
{
  "mcpServers": {
    "scriptboard": { "command": "/绝对路径/ScriptBoard/bin/sbmcp" }
  }
}
```

## 从源码构建

需要 **Go 1.27.3** 或更高版本。

```bash
go run ./src                 # 运行桌面应用
go test ./...                # 运行测试并生成界面截图
go tool mygo build           # 构建当前平台安装包
```

## 进阶文档

- [文档目录](docs/README.md) · [远程看板接入](docs/monitor.md) · [数据服务（Data Fabric）](docs/data-fabric.md)
- [基础能力与代码入口](docs/capabilities.md) — 平台判断、组件生命周期、取数方式、MCP 扩展与回归测试
- [完整开发与架构文档](docs/development.md) — 图表数据结构、插件规范、高可用数据源、MCP 工具全表与发布流程
- [SBA 组件发行包](docs/sba.md) — 一份数据、多窗口、版本历史与 CLI
- [`.bar` 菜单栏组件设计指南](docs/bar-design-guide.md) — 声明式 XML 布局、`$ui.navStack` 与 `$ui.worldMap`
- [基准测试报告](docs/sba-bench.md) · [节律专项实测](docs/sba-rhythm-bench.md)
- [设计系统规范 (`DESIGN.md`)](DESIGN.md) — Paper & Ink 视觉令牌与排版规则
- [开放社区市场](https://github.com/mcxen/ScriptBoard-Market) — 公开组件仓库

## 开源协议

[MIT](LICENSE) © 2026 mcxen
