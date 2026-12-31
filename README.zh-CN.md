<div align="center">

# 盯盯板 · ScriptBoard

**基于 Go + MyGo 原生构建的桌面与菜单栏脚本仪表盘 — 零 Electron 负担。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![社区市场](https://img.shields.io/badge/社区市场-浏览所有组件-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

**盯盯板（ScriptBoard）** 可以把 JavaScript 脚本和声明式 `.bar` 组件放到**首页、菜单栏和桌面悬浮窗**。在组件工作台选择显示位置，同一份数据就能在多个窗口查看。应用使用 Go、MyGo 原生界面和 moejs 脚本运行时，内置 MCP 服务器，方便 AI 助手编写、校验和预览组件。

[下载安装](#下载与安装) · [第一个组件](#最小脚本示例) · [文档目录](docs/README.md) · [更新日志](CHANGELOG.md)

首次安装只预装**日历、天气、节律和 ScriptBoard 运行状态**。在「组件」中打开任意内置组件的「更多操作」，选择「删除组件」并确认即可移除。重启或升级后不会自动装回。下图展示了添加其他组件后的自定义首页。

> 在线互动介绍页：[scriptboard.pages.dev](https://scriptboard.pages.dev)
> 浏览全部社区组件：[ScriptBoard 社区市场](https://b.xpai.uk/ScriptBoard-Market/)

![首页浅色](docs/images/readme-home-light.png)
![首页深色](docs/images/readme-home-dark.png)

<details>
<summary>更多截图（网络排查 Bento · 菜单栏 `.bar` 管理 · 可视化与源码编辑 · 社区市场 · Mac OS 9 皮肤）</summary>

![网络排查视图](docs/images/readme-home-network.png)
![菜单管理与 .bar 组件](docs/images/readme-bar-studio.png)
![组件详情与双览预览](docs/images/readme-component-detail.png)
![开放社区市场](docs/images/readme-community-market.png)
![Mac OS 9 首页](docs/images/readme-mac9-home.png)

</details>

## 核心特性

- **零 Electron 原生架构**：Go + MyGo v1.0 原生渲染与 `moejs` 沙箱，低内存占用、秒级启动、后台稳定轮询。
- **18+ 专业图表与交互组件**：折线、面积、K 线（自动周期聚合）、剩余量圆环、热力表、多面板叠放、独立进度条（含霓虹 / LED 点阵）、完成度环、环形占比、待办清单、状态面板、倒计时、世界 / 指针时钟、打卡热力格、交互表格、Bento 网络看板与农历日历。
- **一个组件，多个窗口**　在[组件工作台](docs/component-surfaces.md)分别配置首页、菜单栏和桌面悬浮窗。发布时可以将支持的窗口打进同一个 `.sba` 包。
- **macOS 化妆镜** 在化妆镜组件的参数中选择镜面尺寸。点击菜单栏的镜子图标开启本机相机，拖动画面或按内环调整位置，点中心回中。旋转外环、滚动或捏合可在 1–4 倍间连续缩放。画面只在本机预览，关闭面板即停止，不录音、不保存、不共享。
- **可视化 + 源码双模式与数据表**：内置 10 套可视化模板（支持兼容组件无损原地互换）、双览实时预览，以及无需写代码的 Excel / CSV 数据表。
- **内置 MCP 服务器**：在「设置 → MCP 服务器」一键开启 HTTP MCP，或运行独立 stdio 程序 `sbmcp`，让 Claude Code / Cursor / Codex 直接开发、测试并输出浅色 / 深色截图预览（`bar_preview`）。
- **高可用数据源与本地 AI 用量**：支持 `http/curl`、`tcp`、`file`、`exec` 多协议定时采集，内置重试退避、备用源与熔断机制，并开箱统计本机 Claude Code 用量。
- **免登录社区市场与本地隐私优先**：基于开放 GitHub 仓库（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)），敏感能力按脚本单独授权，内置 Paper & Ink 与经典 Mac OS 9 双皮肤，更新包全程 Ed25519 签名校验。

## 下载与安装

前往 [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) 下载对应安装包：

| 平台 | 安装包 |
| --- | --- |
| **macOS**（Apple 芯片 & Intel） | `scriptboard-<版本>.dmg` |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<版本>-amd64.exe`、`…-arm64.exe` |
| **Linux**（amd64 / arm64） | `scriptboard_<版本>_amd64.deb`、`…_arm64.deb` 或 `.tar.gz` |
| **Android** | `scriptboard-<版本>.apk` |

- **macOS 首次启动**：安装包采用临时签名（ad hoc），拖入「应用程序」后首次请右键 › **打开**，或在终端执行：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：点击「更多信息 › 仍要运行」。
- **国内镜像加速**：每个 Release 说明末尾均附带 `tvv.tw` 镜像链接；应用内自动更新也支持自动切换镜像并全程校验 Ed25519 签名。

## 最小脚本示例

打开「组件 → 新建组件 → 新建脚本」，用下面的代码替换草稿并保存。这个例子可以离线运行，预览中应显示 **22 ms** 和一条包含六个采样点的折线。在「配置 → 显示位置」打开首页开关，即可把卡片放到首页。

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

在「组件」或「社区」页点右上角的 `?`，选择适合的提示词。让助手先用 `bar_design_brief` 确认需求，再用 `bar_preview` 检查明暗主题，最后用 [`sba_create`](docs/sba-mcp.md) 打包。直接安装需要连接可写的客户端。

在 **设置 → MCP 服务器** 开启后，可一键复制 Claude Code、Cursor 或 Claude Desktop 配置；也可直接构建独立 stdio 服务：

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

- [文档目录](docs/README.md) · [远程看板接入](docs/monitor.md) · [数据服务](docs/data-fabric.md)
- [基础能力与代码入口](docs/capabilities.md) — 平台判断、组件生命周期、取数方式、MCP 扩展与回归测试
- [完整开发与架构文档](docs/development.md) — 18+ 图表数据结构、插件规范、高可用数据源、MCP 工具全表与发布流程
- [SBA 组件发行包：一份数据、多窗口、版本历史与 CLI](docs/sba.md)
- [`.bar` 菜单栏组件设计指南](docs/bar-design-guide.md) — 声明式 XML 布局、`$ui.navStack` 与 `$ui.worldMap`
- [设计系统规范 (`DESIGN.md`)](DESIGN.md) — Paper & Ink 视觉令牌与排版规则
- [开放社区市场](https://github.com/mcxen/ScriptBoard-Market) — 公开组件仓库

## 开源协议

[MIT](LICENSE) © 2026 mcxen
