<div align="center">

# ScriptBoard

**A Go-native desktop, menu bar, and floating widget board for JavaScript and `.bar` scripts.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![Market](https://img.shields.io/badge/Community%20Market-Browse%20Widgets-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

**English** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

If you keep checking exchange rates, server latency, API quotas, or local task progress across browser tabs, menu bar tools, and ad-hoc scripts, **ScriptBoard** (**盯盯板**) puts them into one native app. Write a short JavaScript module or declarative `.bar` file and display it as a **Home card**, a **menu bar panel**, or a **floating desktop widget**.

The client is built with Go, MyGo native UI, and the embedded `moejs` JavaScript runtime, without bundling Chromium or Node.js. It also ships with a built-in MCP server so coding agents like Claude Code, Cursor, or Codex can write, check, run, and visually preview widgets in both light and dark themes.

[Download](#download--install) · [First widget](#quick-example) · [Comparison & numbers](#comparison--measured-specs) · [Documentation index](docs/README.md) · [Changelog](CHANGELOG.md)

> Interactive showcase: [scriptboard.pages.dev](https://scriptboard.pages.dev) · Community catalog: [ScriptBoard Market](https://b.xpai.uk/ScriptBoard-Market/)

![Home Light](docs/images/readme-home-light.png)
![Home Dark](docs/images/readme-home-dark.png)

<sub>Note: Fresh installations only include four starter widgets (Calendar, Weather, Rhythm, and ScriptBoard Status). You can remove any of them via <b>Components → More actions → Delete widget</b>, and restarts or updates will not bring them back. The screenshots above show a customized board with additional widgets.</sub>

<details>
<summary>More screenshots (Network Bento · Menu Bar Studio · Visual/Code Editor · Community Market · Mac OS 9 Skin)</summary>

![Network View](docs/images/readme-home-network.png)
![Menu Bar Studio](docs/images/readme-bar-studio.png)
![Component Editor](docs/images/readme-component-detail.png)
![Community Market](docs/images/readme-community-market.png)
![Mac OS 9 Skin](docs/images/readme-mac9-home.png)

</details>

## Comparison & Measured Specs

Different tools solve different parts of personal monitoring. Here is how ScriptBoard compares objectively against common setups:

| Aspect | ScriptBoard | Electron-based dashboards | Menu-bar script runners (xbar / SwiftBar) | DIY Python + cron scripts |
| --- | --- | --- | --- | --- |
| **UI & Runtime** | Go + MyGo native UI + embedded `moejs` | Bundled Chromium + Node.js | Native menu bar items | No built-in UI (terminal or custom web app) |
| **Desktop installer size** | **16–23 MB** single-arch; **36.7 MB** macOS Universal | Typically 80–150+ MB | Typically < 10 MB | Separate Python runtime & dependencies |
| **Incremental update size** | **1.6–4.3 MB** (`.delta`, Ed25519-signed) | Full or large delta bundles | Full download | Manual updates |
| **Display surfaces** | One widget covers Home, menu bar, desktop floating window & detail view | Desktop window | Menu bar dropdown only | Terminal or separate web frontend |
| **Platforms** | macOS, Windows, Linux, Android | Desktop platforms | macOS only | Cross-platform (no unified UI) |
| **Data & auth** | Built-in `http/tcp/file/exec` polling, local SQLite, OS keychain & WebView cookie refresh, local Data Fabric gateway | Varies by app | Handled per script | Manual daemon, retry & cookie upkeep |
| **AI authoring loop** | Built-in MCP (HTTP / `sbmcp`) with sandbox checks & light/dark screenshot previews | External setup required | No built-in preview loop | Prone to local environment drift |

### Verified Measurements

- **Release package & delta sizes (`v0.3.16`)**: Windows installer is `18.4 MB` (amd64) / `16.3 MB` (arm64); Linux `.deb` / `.rpm` / `.tar.gz` packages are `21.4–23.0 MB`; macOS Universal `.dmg` (Apple Silicon + Intel) is `36.7 MB`; incremental `.delta` updates from `v0.3.15` to `v0.3.16` are `1.6–4.3 MB`.
- **Offline `.sba` component load benchmarks** (Linux amd64, Go 1.27.3, `GOMAXPROCS=2`, `CGO_ENABLED=0`; measures reading a package through first VM snapshot, not full OS app cold start or GPU frame rate):
  - Minimal `.sba` widget cold load to first snapshot: **1.15–2.12 ms** median; hot re-render: **0.04–0.09 ms** median ([benchmark report & reproduction](docs/sba-bench.md)).
  - Full production widget (`Rhythm`, 31 days of SQLite history across tray, panel, and split detail views): **14.41 ms** median cold load to first snapshot, including **0.45 ms** to open and read existing SQLite state ([Rhythm benchmark](docs/sba-rhythm-bench.md)).
  - Metadata-only `.sba` catalog scan (skipping provider source and preview images): **0.08–0.32 ms** median — **5×–9× faster** than reading a full legacy ZIP archive.

## What It Includes

- **One widget, multiple surfaces**: Enable Home cards, menu bar panels, floating desktop windows, and detail views from the same [component workspace](docs/component-surfaces.md), and package everything into a single `.sba` file.
- **Built-in visualizations, templates & tables**: Over 18 chart and widget primitives (line, area, OHLC candlestick, gauge, heatmap, multi-panel, neon/LED matrix progress bars, progress rings, checklists, countdowns, world/analog clocks, contribution grids, interactive tables, network Bento, and lunar/solar calendar), 10 visual templates with lossless in-place swapping, and no-code Excel/CSV tables.
- **Scheduled feeds, local gateway & remote boards**: Multi-protocol polling (`http/curl`, `tcp`, `file`, `exec`) with retries, fallbacks, and circuit breakers; local SQLite storage; local Claude Code usage analytics; LAN/HTTPS [remote device dashboards](docs/monitor.md); and [Data Fabric](docs/data-fabric.md) for exposing parsed widget data over local HTTP/SSE endpoints.
- **Built-in MCP workflow for AI editors**: Enable HTTP MCP in Settings or run the standalone stdio binary `sbmcp` so Claude Code, Cursor, or Codex can write, check, run, and visually inspect dark/light previews (`bar_preview`).
- **Local-first privacy & extras**: Data and credentials stay on your machine, with a zero-login GitHub-backed [Community Market](https://github.com/mcxen/ScriptBoard-Market), explicit per-script permission grants for local files and shell commands, Ed25519-signed auto-updates, Paper & Ink + classic Mac OS 9 skins, and a local-only **macOS Makeup Mirror** in the menu bar (1×–4× zoom, pan/recenter, stops the camera on close, no audio or recording).

## Download & Install

Grab the latest build from [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest):

| Platform | Package | Size (`v0.3.16`) |
| --- | --- | --- |
| **macOS** (Apple Silicon & Intel) | `scriptboard-<version>.dmg` | 36.7 MB |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`, `…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux** (amd64 / arm64) | `.deb`, `.rpm`, or `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<version>.apk` | Multi-ABI APK |

- **macOS first launch**: Releases are ad-hoc signed without notarization. Drag to Applications, right-click → **Open**, or run once:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: Click *More info → Run anyway*.
- **Mirror downloads**: Each release includes `tvv.tw` mirror links at the bottom of the release notes, and in-app updates verify Ed25519 signatures automatically.

## Quick Example

Open **Components → New component → New script**, replace the draft with the code below, and save. It runs completely offline and displays **22 ms** with a six-point line chart. Turn on Home under **Configuration → Display locations** to pin the card.

```js
export function meta() {
  return { name: "Edge latency", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "Edge latency",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "Latency", points }] },
  };
}
```

## AI-Assisted Development via MCP

Use `bar_design_brief` to scope a widget, `bar_preview` to inspect it in light and dark themes, and [`sba_create`](docs/sba-mcp.md) to package it. Direct installation requires a writable connection to the running app.

Turn on **Settings → MCP Server** to copy ready-made configs for Claude Code, Cursor, or Claude Desktop — or build the standalone stdio server:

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

## Build from Source

Requires **Go 1.27.3+**.

```bash
go run ./src                 # Launch desktop app
go test ./...                # Run tests & generate UI screenshots
go tool mygo build           # Build package for current platform
```

## Documentation

- [Documentation index (中文)](docs/README.md) · [Device pairing and remote dashboards](docs/monitor.md) · [Data Fabric](docs/data-fabric.md)
- [Core Capabilities and Code Map (中文)](docs/capabilities.md) — component lifecycle, data sources, MCP extensions, and regression tests
- [Full Developer & Architecture Reference (中文)](docs/development.md) — chart schemas, plugin spec, feeds & high availability, MCP tool list, and release workflow
- [SBA component packages, shared window model and CLI (中文)](docs/sba.md)
- [`.bar` Menu Bar Widget Design Guide](docs/bar-design-guide.md) — declarative XML layout, `$ui.navStack`, and `$ui.worldMap`
- [Benchmarks (中文)](docs/sba-bench.md) · [Rhythm Component Benchmark (中文)](docs/sba-rhythm-bench.md)
- [Design System](DESIGN.md) — Paper & Ink visual tokens and typography rules
- [Community Market](https://github.com/mcxen/ScriptBoard-Market) — open widget repository

## License

[MIT](LICENSE) © 2026 mcxen
