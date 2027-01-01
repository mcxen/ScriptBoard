<div align="center">

# ScriptBoard

**JavaScript と `.bar` スクリプトで動く Go 製ネイティブデスクトップ・メニューバー・フローティングウィジェットボード。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![Market](https://img.shields.io/badge/Community%20Market-Browse%20Widgets-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · **日本語** · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

為替レートやサーバー遅延、API 利用枠、タスクの進捗を確認するために、ブラウザのタブ・メニューバーツール・自作スクリプトを行き来しているなら、**ScriptBoard** で 1 つのネイティブアプリにまとめられます。短い JavaScript モジュールまたは宣言的な `.bar` ファイルを書くだけで、**ホームカード・メニューバーパネル・デスクトップのフローティングウィンドウ**に表示できます。

Go、MyGo ネイティブ UI、組み込み `moejs` ランタイムで動作し、Chromium や Node.js は同梱しません。MCP サーバーも内蔵しており、Claude Code や Cursor、Codex からウィジェットの作成・検証・ライト／ダーク両テーマのスクリーンショット確認まで完結できます。

[ダウンロード](#ダウンロードとインストール) · [クイック例](#クイック例) · [比較と実測値](#比較と実測値) · [ドキュメント一覧](docs/README.md) · [更新履歴](CHANGELOG.md)

> インタラクティブ紹介ページ：[scriptboard.pages.dev](https://scriptboard.pages.dev) · コミュニティ市場：[ScriptBoard Market](https://b.xpai.uk/ScriptBoard-Market/)

![ホーム ライト](docs/images/readme-home-light.png)
![ホーム ダーク](docs/images/readme-home-dark.png)

<sub>注：初回インストール時に含まれるのはカレンダー・天気・リズム・ScriptBoard ステータスの 4 種のみです。「コンポーネント → その他の操作 → 削除」からいつでも削除でき、再起動や更新で再インストールされません。上の画面はウィジェットを追加したカスタム構成例です。</sub>

<details>
<summary>その他のスクリーンショット（ネットワーク Bento · メニューバー `.bar` 管理 · ビジュアル／コードエディタ · コミュニティ市場 · Mac OS 9 スキン）</summary>

![ネットワークビュー](docs/images/readme-home-network.png)
![メニューバー管理](docs/images/readme-bar-studio.png)
![コンポーネント詳細とプレビュー](docs/images/readme-component-detail.png)
![コミュニティマーケット](docs/images/readme-community-market.png)
![Mac OS 9 スキン](docs/images/readme-mac9-home.png)

</details>

## 比較と実測値

用途の近いツールとの構造・運用面の比較です。

| 比較項目 | ScriptBoard | Electron 製ダッシュボード | メニューバーツール（xbar / SwiftBar） | 自作 Python + cron |
| --- | --- | --- | --- | --- |
| **UI とランタイム** | Go + MyGo ネイティブ UI + 内蔵 `moejs` | Chromium + Node.js 同梱 | ネイティブメニュー項目のみ | UI なし（端末出力または別途 Web 構築） |
| **デスクトップ配布サイズ** | 単一アーキテクチャ **16–23 MB**／macOS Universal **36.7 MB** | 通常 80–150+ MB | 通常 10 MB 未満 | Python 環境と依存管理が必要 |
| **差分アップデート** | **1.6–4.3 MB**（`.delta`・Ed25519 署名検証） | フルまたは大きめの差分 | フル更新 | 手動更新 |
| **表示形態** | 1 つのウィジェットでホーム・メニューバー・フローティング・詳細に対応 | デスクトップウィンドウ中心 | メニューバーのドロップダウンのみ | 端末または別フロントエンド |
| **対応 OS** | macOS / Windows / Linux / Android | 主にデスクトップ | macOS のみ | クロスプラットフォーム（統一 UI なし） |
| **データ取得と認証** | `http/tcp/file/exec` 定期取得、ローカル SQLite、キーチェーン／WebView Cookie 更新、ローカル Data Fabric | アプリごとに異なる | スクリプト側で個別実装 | 常駐管理・リトライ・Cookie 管理を自作 |
| **AI 連携** | MCP 内蔵（HTTP / `sbmcp`）、サンドボックス検証・明暗プレビュー出力 | 別途構築が必要 | プレビュー機能なし | 環境差異の影響を受けやすい |

### 実測データ

- **リリース配布サイズ（`v0.3.16`）**：Windows インストーラー `18.4 MB`（amd64）/ `16.3 MB`（arm64）、Linux `.deb` / `.rpm` / `.tar.gz` `21.4–23.0 MB`、macOS Universal `.dmg` `36.7 MB`、`v0.3.15 → v0.3.16` の `.delta` 差分パッチ `1.6–4.3 MB`。
- **`.sba` オフライン読み込みベンチマーク**（Linux amd64 / Go 1.27.3 / `GOMAXPROCS=2` / `CGO_ENABLED=0`、パッケージ読み込みから初回 VM スナップショット生成までを計測。アプリ全体のコールドスタートや GPU フレームレートではありません）：
  - 最小 `.sba` コールド読み込み中央値 **1.15–2.12 ms**、ホット再描画 **0.04–0.09 ms**（[詳細・再現手順](docs/sba-bench.md)）。
  - フル構成ウィジェット（内蔵 `Rhythm`、31 日分の SQLite 履歴・トレイ／パネル／分割詳細）コールド読み込み中央値 **14.41 ms**、既存 SQLite 読み込み **0.45 ms**（[Rhythm 実測](docs/sba-rhythm-bench.md)）。
  - メタデータのみのカタログ一覧取得（ソース・画像を展開しない経路）は中央値 **0.08–0.32 ms**、従来の全量 ZIP 読み込み比で約 **5–9 倍**高速。

## 主な機能

- **1 つのウィジェットを複数画面で表示**：[コンポーネントワークスペース](docs/component-surfaces.md)からホーム・メニューバー・デスクトップ浮動ウィンドウ・詳細画面を個別に有効化し、1 つの `.sba` パッケージにまとめて共有できます。
- **内蔵チャート・テンプレート・データテーブル**：折れ線・エリア・ローソク足（OHLC 自動集計）・ゲージ・ヒートマップ・LED／ネオン進捗バー・チェックリスト・カウントダウン・世界／アナログ時計・インタラクティブテーブル・ネットワーク Bento・カレンダーなど 18 種類以上を搭載。10 種のビジュアルテンプレート（互換コンポーネントの非破壊切替）とノーコード Excel / CSV テーブルも備えています。
- **スケジュール取得・ローカルゲートウェイ・リモート看板**：リトライ・フォールバック・サーキットブレーカー付き `http/curl`・`tcp`・`file`・`exec` ポーリング、ローカル SQLite、ローカル Claude Code 利用統計、LAN / HTTPS [リモートデバイス看板](docs/monitor.md)、および抽出データをローカル HTTP / SSE として公開する [Data Fabric](docs/data-fabric.md) に対応します。
- **AI エディタ向け MCP ワークフロー**：設定から HTTP MCP を有効化するか独立 stdio 版 `sbmcp` を起動し、Claude Code / Cursor / Codex から作成・検証・明暗プレビュー（`bar_preview`）を実行できます。
- **ローカルファーストと細部機能**：データと認証情報は端末内に保存され、ログイン不要の GitHub ベース市場（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)）を利用可能。ローカルファイル・コマンド権限はスクリプト単位で承認し、Paper & Ink / クラシック Mac OS 9 の 2 スキン、Ed25519 署名付き自動更新、macOS 向けローカル限定メニューバーミラー（1–4 倍ズーム・パン対応、閉じると即カメラ停止・録音や保存なし）を搭載しています。

## ダウンロードとインストール

[GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) から各プラットフォーム向けパッケージを取得できます：

| プラットフォーム | パッケージ | 目安サイズ（`v0.3.16`） |
| --- | --- | --- |
| **macOS**（Apple Silicon & Intel） | `scriptboard-<version>.dmg` | 36.7 MB |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<version>-amd64.exe`、`…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux**（amd64 / arm64） | `.deb`、`.rpm`、または `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<version>.apk` | マルチ ABI APK |

- **macOS 初回起動**：ad-hoc 署名（未公証）のため、Applications へコピー後は右クリック → **開く**、または以下を実行してください：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：*詳細情報 → 実行* を選択してください。
- **ミラー配布**：各リリースの末尾に `tvv.tw` ミラーを記載しています。アプリ内更新でも Ed25519 署名を自動検証します。

## クイック例

新規スクリプトを作成して以下を貼り付けて保存します。オフラインで動作し、**22 ms** と 6 点の折れ線グラフが表示されます。

```js
export function meta() {
  return { name: "エッジ遅延", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "エッジ遅延",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "遅延", points }] },
  };
}
```

## MCP による AI アシスト開発

**設定 → MCP サーバー** から Claude Code・Cursor・Claude Desktop 用の設定をコピーできます。独立 stdio サーバーをビルドする場合：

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

## ソースからビルド

**Go 1.27.3** 以降が必要です。

```bash
go run ./src                 # デスクトップアプリを起動
go test ./...                # テスト実行と UI スクリーンショット生成
go tool mygo build           # 現在のプラットフォーム向けパッケージをビルド
```

## ドキュメント

- [ドキュメント一覧（中文）](docs/README.md) · [リモート看板](docs/monitor.md) · [Data Fabric](docs/data-fabric.md)
- [開発・アーキテクチャリファレンス（中文）](docs/development.md)
- [SBA パッケージ仕様](docs/sba.md) · [ベンチマーク](docs/sba-bench.md) · [Rhythm 実測](docs/sba-rhythm-bench.md)
- [`.bar` メニューバーウィジェット設計ガイド](docs/bar-design-guide.md)
- [デザインシステム (`DESIGN.md`)](DESIGN.md)
- [コミュニティマーケット](https://github.com/mcxen/ScriptBoard-Market)

## ライセンス

[MIT](LICENSE) © 2026 mcxen
