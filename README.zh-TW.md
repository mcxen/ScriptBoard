<div align="center">

# 盯盯板 · ScriptBoard

**以 Go 原生打造的桌面、選單列與浮動視窗腳本看板。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![社群市集](https://img.shields.io/badge/社群市集-瀏覽所有元件-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

日常如果想同時留意匯率、伺服器延遲、API 額度或本機任務進度，常常得在瀏覽器分頁、選單列小工具與自寫腳本之間來回切換。**盯盯板（ScriptBoard）** 把這些資訊收進同一個原生用戶端：寫一小段 JavaScript 或宣告式 `.bar` 檔案，就能依需求顯示在**首頁看板、系統選單列面板與桌面浮動視窗**。

用戶端使用 Go、MyGo 原生介面與內嵌的 `moejs` 執行環境，不捆綁 Chromium 或 Node.js；同時內建 MCP 伺服器，讓 Claude Code、Cursor 等 AI 工具可以直接撰寫元件、執行驗證並檢視淺色／深色主題截圖。

[下載與安裝](#下載與安裝) · [快速範例](#快速範例) · [方案對照與實測參數](#方案對照與實測參數) · [文件目錄](docs/README.md) · [更新日誌](CHANGELOG.md)

> 線上互動展示頁：[scriptboard.pages.dev](https://scriptboard.pages.dev) · 社群元件列表：[ScriptBoard 社群市集](https://b.xpai.uk/ScriptBoard-Market/)

![首頁淺色](docs/images/readme-home-light.png)
![首頁深色](docs/images/readme-home-dark.png)

<sub>註：首次安裝僅預裝「日曆、天氣、節律、ScriptBoard 運行狀態」四個基礎元件，皆可在「元件 → 更多操作 → 刪除元件」移除，重啟或升級不會自動裝回。上圖為加入其他元件後的自訂版面。</sub>

<details>
<summary>查看更多介面截圖（網路檢測 Bento · 選單列 `.bar` 管理 · 視覺化與原始碼編輯 · 社群市集 · Mac OS 9 佈景）</summary>

![網路檢測視圖](docs/images/readme-home-network.png)
![選單列管理與 .bar 元件](docs/images/readme-bar-studio.png)
![元件詳情與雙重預覽](docs/images/readme-component-detail.png)
![開放社群市集](docs/images/readme-community-market.png)
![Mac OS 9 首頁](docs/images/readme-mac9-home.png)

</details>

## 方案對照與實測參數

常見的桌面看板或腳本監控方案各有取捨，以下依架構與日常使用情境列出客觀對照：

| 比較項目 | ScriptBoard | Electron 類桌面看板 | 選單列腳本工具（xbar / SwiftBar） | 自寫 Python + cron 腳本 |
| --- | --- | --- | --- | --- |
| **介面與執行環境** | Go + MyGo 原生繪製 + 內嵌 `moejs` | 捆綁 Chromium + Node.js | 原生系統選單項目 | 無內建介面，需另寫前端或用終端查看 |
| **桌面安裝檔大小** | 單架構 **16–23 MB**；macOS 通用檔 **36.7 MB** | 通常 80–150+ MB | 通常 10 MB 以內 | 需自行維護 Python 環境與相依套件 |
| **增量更新大小** | **1.6–4.3 MB**（`.delta`，Ed25519 驗章） | 完整包或較大差量包 | 完整替換 | 手動同步腳本 |
| **支援視窗形態** | 同一個元件支援首頁、選單列、桌面浮動視窗與詳情頁 | 桌面視窗為主 | 僅選單列下拉 | 終端輸出或自架 Web 服務 |
| **支援平台** | macOS、Windows、Linux、Android | 桌面端為主 | 僅 macOS | 跨平台（無統一用戶端介面） |
| **取數與登入態** | 內建 `http/tcp/file/exec` 輪詢、本機 SQLite、鑰匙圈與 WebView Cookie 續期、本機 Data Fabric 閘道 | 視個別軟體而定 | 由腳本自行處理 | 需自行維護常駐程序、重試與 Cookie |
| **AI 輔助開發** | 內建 MCP（HTTP / `sbmcp`），支援沙盒檢查與明暗截圖預覽 | 需自行串接 | 無內建預覽流程 | 易受本機環境與相依差異影響 |

### 可重現的實測數據

- **安裝檔與增量更新實測（以 `v0.3.16` 正式發佈為準）**：Windows 安裝檔 `18.4 MB`（amd64）/ `16.3 MB`（arm64），Linux `.deb` / `.rpm` / `.tar.gz` 約 `21.4–23.0 MB`，macOS Apple Silicon + Intel 通用 `.dmg` 為 `36.7 MB`；由 `v0.3.15` 升級至 `v0.3.16` 的 `.delta` 差量更新包為 `1.6–4.3 MB`。
- **`.sba` 元件離線載入實測**：於 Linux amd64、Go 1.27.3、`GOMAXPROCS=2`、`CGO_ENABLED=0` 測量從讀取套件到產生首個 VM 快照（不代表整個應用程式冷啟動或 GPU 幀率）：
  - 輕量 `.sba` 元件冷載入中位數 **1.15–2.12 ms**，熱重繪 **0.04–0.09 ms**（[詳細報告與重現指令](docs/sba-bench.md)）。
  - 完整業務元件（內建「節律」，含 31 天 SQLite 歷史資料與托盤／面板／分欄詳情）冷載入中位數 **14.41 ms**，既有 SQLite 開啟與讀取 **0.45 ms**（[節律專項實測](docs/sba-rhythm-bench.md)）。
  - 僅掃描元件市場中繼資料時略過原始碼與預覽圖解壓，中位數 **0.08–0.32 ms**，比讀取完整舊 ZIP 快約 **5–9 倍**。

## 主要功能

- **一個元件，多處顯示**：在[元件工作台](docs/component-surfaces.md)分別設定首頁卡片、選單列面板、桌面浮動視窗與詳情頁，共用同一份邏輯與資料，分享時打包為單一 `.sba` 檔案。
- **內建圖表、範本與資料表**：提供 18+ 圖表與資訊元件（折線、面積、自動週期彙總 K 線、剩餘量圓環、熱力表、多面板、霓虹／LED 點陣進度條、待辦清單、倒數計時、世界／指針時鐘、打卡熱力格、互動表格、網路 Bento 與農曆月曆等）；內建 10 套視覺化範本（相容元件可原地無損切換）與免寫程式的 Excel / CSV 資料表。
- **多協定取數與本機資料閘道**：支援 `http/curl`、`tcp`、`file`、`exec` 定時輪詢，具備重試退避、備援來源與熔斷保護；內建本機 SQLite、本機 Claude Code 用量統計、區網／HTTPS [遠端設備看板](docs/monitor.md)，以及可將解析結果提供給內網 HTTP/SSE 介面的 [Data Fabric](docs/data-fabric.md)。
- **內建 MCP 開發流程**：開啟 HTTP MCP 或執行獨立 stdio 服務 `sbmcp`，讓 Claude Code、Cursor、Codex 直接讀寫元件、執行沙盒驗證並產出明暗雙主題預覽圖。
- **本機優先與實用細節**：資料與憑證保存在本機，免登入即可瀏覽並發佈至 GitHub 開放社群市集（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)）；非內建腳本存取本機檔案或執行指令須逐一授權；內建 Paper & Ink 與經典 Mac OS 9 佈景，自動更新全程以 Ed25519 驗證簽章；macOS 另提供純本機選單列化妝鏡（1–4 倍縮放與平移，關閉即停止相機，不錄音也不儲存影像）。

## 下載與安裝

請從 [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) 下載對應平台安裝檔：

| 平台 | 安裝檔 | 參考大小（v0.3.16） |
| --- | --- | --- |
| **macOS**（Apple Silicon & Intel） | `scriptboard-<版本>.dmg` | 36.7 MB |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<版本>-amd64.exe`、`…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux**（amd64 / arm64） | `.deb`、`.rpm` 或 `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<版本>.apk` | 多架構完整包 |

- **macOS 首次開啟**：安裝檔使用臨時簽章（ad-hoc），拖進「應用程式」後首次請按右鍵選擇 **打開**，或在終端機執行一次：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：點選「詳細資訊 › 仍要執行」。
- **鏡像下載**：每個 Release 說明頁尾均附有 `tvv.tw` 鏡像連結，應用程式內自動更新亦會強制驗證 Ed25519 簽章。

## 快速範例

開啟「元件 → 新增元件 → 新增腳本」，貼上下列程式碼並儲存。此範例可離線執行，預覽會顯示 **22 ms** 與六點折線圖；於「設定 → 顯示位置」開啟首頁即可固定到首頁。

```js
export function meta() {
  return { name: "節點延遲", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "節點延遲",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "延遲", points }] },
  };
}
```

## 透過 MCP 與 AI 協作

於 **設定 → MCP 伺服器** 啟用後，可直接複製 Claude Code、Cursor 或 Claude Desktop 設定；或自行建置獨立 stdio 伺服器：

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

- [文件目錄與範例](docs/README.md) · [遠端看板接入](docs/monitor.md) · [Data Fabric](docs/data-fabric.md)
- [基礎能力與程式碼入口](docs/capabilities.md)
- [完整開發與架構文件](docs/development.md) — 圖表格式、外掛規範、高可用資料源、MCP 工具列表與發佈流程
- [SBA 元件套件](docs/sba.md) · [基準測試報告](docs/sba-bench.md) · [節律實測](docs/sba-rhythm-bench.md)
- [`.bar` 選單列元件設計指南](docs/bar-design-guide.md) — 宣告式 XML 排版、`$ui.navStack` 與 `$ui.worldMap`
- [設計系統 (`DESIGN.md`)](DESIGN.md) — Paper & Ink 視覺語彙與排版規範
- [開放社群市集](https://github.com/mcxen/ScriptBoard-Market) — 公開元件倉庫

## 授權條款

[MIT](LICENSE) © 2026 mcxen
