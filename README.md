<div align="center">

# ScriptBoard

**Native desktop, menu bar & floating dashboard powered by lightweight scripts — zero Electron.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

**English** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

ScriptBoard (**盯盯板**) is a cross-platform native app built with **Go**, **MyGo**, and the embedded **moejs** JavaScript runtime. Write a small ES module or a declarative `.bar` XML widget once, and render it simultaneously as a **Home dashboard card**, a **Menu Bar panel / dropdown**, or an **always-on-top Floating Status Bar** — with a built-in **MCP server** so AI coding agents can create, test, and visually inspect widgets for you.

New installations include **Calendar, Weather, Rhythm, and ScriptBoard Status**. To remove one, open its **More actions** menu in **Components**, select **Delete widget**, and confirm. Restarting or updating the app won’t reinstall it. The screenshots show a customized dashboard with additional widgets.

> Interactive showcase: [scriptboard.pages.dev](https://scriptboard.pages.dev)

![Home Light](docs/images/readme-home-light.png)
![Home Dark](docs/images/readme-home-dark.png)

<details>
<summary>More screenshots (Network Bento · Menu Bar Studio · Visual/Code Editor · Community Market · Mac OS 9 Skin)</summary>

![Network View](docs/images/readme-home-network.png)
![Menu Bar Studio](docs/images/readme-bar-studio.png)
![Component Editor](docs/images/readme-component-detail.png)
![Community Market](docs/images/readme-community-market.png)
![Mac OS 9 Skin](docs/images/readme-mac9-home.png)

</details>

## Highlights

- **Zero-Electron Native Core**: Powered by Go + MyGo v1.0 retained UI and `moejs` — low memory, fast cold start, and smooth background polling.
- **18+ Built-in Charts & Widgets**: Line, Area, Candlestick (auto-aggregated OHLC), Gauge, Heatmap, Multi-Panel, Progress Bar (including neon & LED matrix), Progress Ring, Donut, Checklist, KV Panel, Countdown, World/Analog Clock, Contribution Grid, Interactive Table, Network Bento, and Lunar/Solar Calendar.
- **Unified Menu Bar, `.bar` XML & Floating Bar**: Combine standard JS scripts and declarative `.bar` widgets with multi-display anchoring, Cookie sessions, sidebar docks, and a cross-platform desktop Floating Status Bar.
- **Makeup Mirror on macOS** opens the local camera when you click the mirror in the menu bar. Choose a mirror size in the widget’s settings. Drag the image or tap the inner ring to pan, press the center to recenter, and turn the outer ring, scroll or pinch to zoom continuously from 1× to 4×. Closing the panel stops the camera. The mirror never captures audio, saves frames or shares video.
- **Visual + Code Editor & Native Data Tables**: 10 ready-to-use visual templates with lossless in-place component swapping, side-by-side live preview, and no-code Excel/CSV data tables.
- **Built-in MCP Server for AI Agents**: Enable HTTP MCP in *Settings → MCP Server* or run `sbmcp` over stdio so Claude Code, Cursor, or Codex can author, check, execute, and visually preview widgets (`bar_preview` light/dark screenshots).
- **Resilient Feeds & Local AI Usage**: Multi-protocol polling (`http/curl`, `tcp`, `file`, `exec`) with retries, fallback URLs, and circuit breakers, plus local Claude Code log analytics.
- **Open Community Market & Local-First Privacy**: Zero-login GitHub-backed market ([`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)), per-script sensitive permission grants, Paper & Ink + classic Mac OS 9 skins, and Ed25519-signed auto-updates.

## Download & Install

Grab the latest build from [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest):

| Platform | Package |
| --- | --- |
| **macOS** (Apple Silicon & Intel) | `scriptboard-<version>.dmg` |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`, `…-arm64.exe` |
| **Linux** (amd64 / arm64) | `scriptboard_<version>_amd64.deb`, `…_arm64.deb`, or `.tar.gz` |
| **Android** | `scriptboard-<version>.apk` |

- **macOS first launch**: Releases are ad-hoc signed without notarization. Right-click → **Open**, or run:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: Click *More info → Run anyway*.
- **Mirror downloads**: Every release includes `tvv.tw` mirror links at the bottom of the release notes, and in-app updates verify Ed25519 signatures automatically.

## Quick Example

A widget is just two exported ES module functions — the native host handles fetching, caching, layout, charts, and theming:

```js
export function meta() {
  return {
    name: "Gold Price",
    icon: "candlestick-chart",
    sources: { spot: "https://example.com/api/gold" },
  };
}

export function render(ctx) {
  const data = ctx.sources.spot ?? {};
  return {
    title: "Gold Spot (CNY/g)",
    big: Number(data.price || 0).toFixed(2),
    sub: data.change || "",
    chart: { type: "line", series: [{ name: "Price", points: data.points || [] }], labels: data.labels || [] },
  };
}
```

## AI-Assisted Development via MCP

**Devices** lets you discover ScriptBoard servers on the LAN or pair a specific HTTPS endpoint. Pin remote progress, metrics, logs and selected window images to Home or the menu bar. Use `monitor_guide` in MCP or see the [Monitor protocol and examples](docs/monitor.md).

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

- [Core Capabilities and Code Map (中文)](docs/capabilities.md) — component lifecycle, data sources, MCP extensions, and regression tests
- [Full Developer & Architecture Reference (中文)](docs/development.md) — chart schemas, plugin spec, feeds & high availability, MCP tool list, and release workflow
- [SBA component packages, shared window model and CLI (中文)](docs/sba.md)
- [`.bar` Menu Bar Widget Design Guide](docs/bar-design-guide.md) — declarative XML layout, `$ui.navStack`, and `$ui.worldMap`
- [Design System](DESIGN.md) — Paper & Ink visual tokens and typography rules
- [Community Market](https://github.com/mcxen/ScriptBoard-Market) — open widget repository

## License

[MIT](LICENSE) © 2026 mcxen
