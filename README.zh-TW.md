<div align="center">

# 盯盯板 · ScriptBoard

**基於 Go + MyGo 原生打造的跨平台桌面與選單列腳本儀表板 — 零 Electron 負擔。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

**盯盯板（ScriptBoard）** 是一款以 **Go**、**MyGo** 原生介面與輕量 **moejs** 腳本執行環境打造的跨平台桌面與選單列儀表板。只要寫一小段 ES 模組腳本或宣告式 `.bar` XML 元件，就能同時渲染為 **首頁資料卡片**、**選單列浮動面板 / 下拉選單** 與 **桌面置頂懸浮條**，並內建 **MCP 伺服器**，讓 AI 助手直接協助撰寫、驗證與預覽元件。

> 線上互動展示頁：[scriptboard.pages.dev](https://scriptboard.pages.dev)

![首頁淺色](docs/images/readme-home-light.png)
![首頁深色](docs/images/readme-home-dark.png)

<details>
<summary>更多截圖（網路檢測 Bento · 選單列 `.bar` 管理 · 視覺化與原始碼編輯 · 社群市集 · Mac OS 9 佈景）</summary>

![網路檢測視圖](docs/images/readme-home-network.png)
![選單列管理與 .bar 元件](docs/images/readme-bar-studio.png)
![元件詳情與雙重預覽](docs/images/readme-component-detail.png)
![開放社群市集](docs/images/readme-community-market.png)
![Mac OS 9 首頁](docs/images/readme-mac9-home.png)

</details>

## 核心特色

- **零 Electron 原生核心**：採用 Go + MyGo v1.0 原生繪製與 `moejs` 沙盒，記憶體佔用低、啟動迅速且背景輪詢流暢。
- **18+ 內建圖表與互動元件**：折線、面積、K 線（自動週期彙總）、剩餘量圓環、熱力表、多面板疊加、獨立進度條（含霓虹 / LED 點陣）、完成度環、環形佔比、待辦清單、狀態面板、倒數計時、世界 / 指針時鐘、打卡熱力格、互動表格、Bento 網路看板與農曆月曆。
- **選單列、`.bar` 元件與桌面懸浮條**：整合一般 JS 腳本與宣告式 `.bar` XML 元件，支援多螢幕錨點、Cookie 工作階段、側邊停靠與跨平台桌面置頂懸浮條。
- **視覺化 + 原始碼編輯器與原生資料表**：內建 10 套視覺化範本（支援相容元件無損原地切換）、即時雙重預覽，以及免寫程式的 Excel / CSV 資料表。
- **內建 AI MCP 伺服器**：在「設定 → MCP 伺服器」啟用 HTTP MCP，或執行獨立 stdio 服務 `sbmcp`，讓 Claude Code、Cursor 或 Codex 直接建立、檢查、執行與視覺預覽元件。
- **高可用資料來源與本機 AI 用量**：支援 `http/curl`、`tcp`、`file`、`exec` 多協定輪詢，具備重試退避、備援來源與熔斷保護，並可統計本機 Claude Code 用量。
- **免登入開放市集與本機優先隱私**：基於公開 GitHub 倉庫（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)），敏感權限逐一授權，內建 Paper & Ink 與經典 Mac OS 9 雙佈景，自動更新全程以 Ed25519 簽章驗證。

## 下載與安裝

請從 [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) 下載最新版本：

| 平台 | 安裝檔 |
| --- | --- |
| **macOS**（Apple Silicon & Intel） | `scriptboard-<版本>.dmg` |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<版本>-amd64.exe`、`…-arm64.exe` |
| **Linux**（amd64 / arm64） | `scriptboard_<版本>_amd64.deb`、`…_arm64.deb` 或 `.tar.gz` |
| **Android** | `scriptboard-<版本>.apk` |

- **macOS 首次開啟**：應用程式使用臨時簽章（ad hoc）且未經公證。拖進「應用程式」後首次請按右鍵 › **打開**，或在終端機執行：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：點選「詳細資訊 › 仍要執行」。
- **鏡像下載**：每個 Release 說明頁尾皆附有 `tvv.tw` 鏡像連結，應用程式內更新亦會自動驗證 Ed25519 簽章。

## 快速範例

一個元件只需匯出兩個函式，網路擷取、本機快取、圖表渲染與主題樣式全由原生宿主處理：

```js
export function meta() {
  return {
    name: "即時金價",
    icon: "candlestick-chart",
    sources: { spot: "https://example.com/api/gold" },
  };
}

export function render(ctx) {
  const data = ctx.sources.spot ?? {};
  return {
    title: "即時金價（元/克）",
    big: Number(data.price || 0).toFixed(2),
    sub: data.change || "",
    chart: { type: "line", series: [{ name: "金價", points: data.points || [] }], labels: data.labels || [] },
  };
}
```

## 透過 MCP 與 AI 協作

於 **設定 → MCP 伺服器** 啟用後，可一鍵複製 Claude Code、Cursor 或 Claude Desktop 設定；或自行建置獨立 stdio 伺服器：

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

## 從原始碼建置

需要 **Go 1.27.3** 以上版本。

```bash
go run ./src                 # 啟動桌面應用程式
go test ./...                # 執行測試並產生介面截圖
go tool mygo build           # 建置目前平台安裝套件
```

## 進階文件

- [完整開發與架構文件](docs/development.md) — 圖表格式、外掛規範、高可用資料源、MCP 工具列表與發佈流程
- [`.bar` 選單列元件設計指南](docs/bar-design-guide.md) — 宣告式 XML 排版、`$ui.navStack` 與 `$ui.worldMap`
- [設計系統 (`DESIGN.md`)](DESIGN.md) — Paper & Ink 視覺語彙與排版規範
- [開放社群市集](https://github.com/mcxen/ScriptBoard-Market) — 公開元件倉庫

## 授權條款

[MIT](LICENSE) © 2026 mcxen
