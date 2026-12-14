<div align="center">

# ScriptBoard

**軽量スクリプトで動くネイティブなデスクトップ・メニューバー・フローティングダッシュボード — Electron 不要。**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · **日本語** · [한국어](README.ko.md) · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

**ScriptBoard** は、**Go**・**MyGo** ネイティブ UI と組み込み JavaScript ランタイム **moejs** で構築されたクロスプラットフォーム対応ダッシュボードアプリです。小さな ES モジュールまたは宣言的な `.bar` XML ウィジェットを書くだけで、**ホームカード**・**メニューバーのパネル／ドロップダウン**・**常に最前面のフローティングバー**として同時に表示できます。内蔵 **MCP サーバー**により、AI エージェントがウィジェットの作成・検証・スクリーンショット確認まで自律的に行えます。

> インタラクティブ紹介ページ：[scriptboard.pages.dev](https://scriptboard.pages.dev)

![ホーム ライト](docs/images/readme-home-light.png)
![ホーム ダーク](docs/images/readme-home-dark.png)

<details>
<summary>その他のスクリーンショット（ネットワーク Bento · メニューバー `.bar` 管理 · ビジュアル／コードエディタ · コミュニティ市場 · Mac OS 9 スキン）</summary>

![ネットワークビュー](docs/images/readme-home-network.png)
![メニューバー管理](docs/images/readme-bar-studio.png)
![コンポーネント詳細とプレビュー](docs/images/readme-component-detail.png)
![コミュニティマーケット](docs/images/readme-community-market.png)
![Mac OS 9 スキン](docs/images/readme-mac9-home.png)

</details>

## 主な特徴

- **Electron 不使用のネイティブ設計**：Go + MyGo v1.0 と `moejs` により省メモリ・高速起動・軽快なバックグラウンド更新を実現。
- **18 種類以上のチャート＆ウィジェット**：折れ線、エリア、ローソク足（自動足種集計）、ゲージ、ヒートマップ、マルチパネル、プログレスバー（ネオン・LED マトリクス対応）、リング、ドーナツ、チェックリスト、KV パネル、カウントダウン、世界／アナログ時計、コントリビューショングリッド、インタラクティブテーブル、Bento ネットワークボード、カレンダー。
- **メニューバー・`.bar` XML・フローティングバー統合**：通常の JS スクリプトと宣言的 `.bar` ウィジェットを一元管理。マルチディスプレイ対応、Cookie セッション管理、サイドドック、デスクトップ最前面フローティングバーに対応。
- **ビジュアル＋コードエディタ＆データテーブル**：10 種のテンプレート（互換コンポーネント間の非破壊スワップ対応）、リアルタイムプレビュー、ノーコードの Excel / CSV データテーブルを搭載。
- **AI 向け MCP サーバー内蔵**：*設定 → MCP サーバー* から HTTP MCP を有効化、または stdio 版 `sbmcp` を使って Claude Code / Cursor / Codex からウィジェット作成・テスト・ライト／ダーク画像プレビュー（`bar_preview`）が可能。
- **高可用データフィード＆ローカル AI 使用量**：`http/curl`・`tcp`・`file`・`exec` の定期取得（リトライ・フォールバック・サーキットブレーカー内蔵）とローカル Claude Code ログ集計に対応。
- **ログイン不要マーケット＆ローカルファースト**：GitHub ベースのオープン市場（[`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)）、スクリプト単位の権限承認、Paper & Ink / クラシック Mac OS 9 の 2 スキン、Ed25519 署名付き自動アップデート。

## ダウンロードとインストール

[GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) から各プラットフォーム向けパッケージを取得できます：

| プラットフォーム | パッケージ |
| --- | --- |
| **macOS**（Apple Silicon & Intel） | `scriptboard-<version>.dmg` |
| **Windows**（amd64 / arm64） | `scriptboard-setup-<version>-amd64.exe`、`…-arm64.exe` |
| **Linux**（amd64 / arm64） | `scriptboard_<version>_amd64.deb`、`…_arm64.deb`、または `.tar.gz` |
| **Android** | `scriptboard-<version>.apk` |

- **macOS 初回起動**：ad-hoc 署名（未公証）のため、Applications フォルダへ移動後は右クリック → **開く**、または以下を実行してください：
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**：「詳細情報 → 実行」を選択してください。
- **ミラー配布**：各リリースの末尾に `tvv.tw` ミラーリンクを併記しています。アプリ内更新は Ed25519 署名を自動検証します。

## クイックサンプル

2 つの関数をエクスポートするだけで、取得・キャッシュ・チャート描画・テーマ適用はネイティブホストが自動処理します：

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

## MCP で AI エージェントと連携

**設定 → MCP サーバー** をオンにすると、Claude Code・Cursor・Claude Desktop 向けの設定をワンクリックでコピーできます。単体の stdio サーバーをビルドすることも可能です：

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

**Go 1.27.3** 以上が必要です。

```bash
go run ./src                 # デスクトップアプリを起動
go test ./...                # テスト実行・UI スクリーンショット生成
go tool mygo build           # 現在のプラットフォーム向けにビルド
```

## ドキュメント

- [詳細開発・アーキテクチャガイド（中国語）](docs/development.md) — チャート仕様、プラグイン規約、データフィード、MCP ツール一覧、リリース手順
- [`.bar` メニューバーウィジェット設計ガイド](docs/bar-design-guide.md) — 宣言的 XML レイアウト、`$ui.navStack`、`$ui.worldMap`
- [デザインシステム (`DESIGN.md`)](DESIGN.md) — Paper & Ink の視覚トークンとタイポグラフィ規約
- [コミュニティマーケット](https://github.com/mcxen/ScriptBoard-Market) — オープンウィジェットリポジトリ

## ライセンス

[MIT](LICENSE) © 2026 mcxen
