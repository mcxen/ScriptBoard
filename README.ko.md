<div align="center">

# ScriptBoard

**가벼운 스크립트로 구동되는 네이티브 데스크톱 · 메뉴바 · 플로팅 대시보드 — Electron 없음.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · **한국어** · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

**ScriptBoard**는 **Go**, **MyGo** 네이티브 UI 및 내장 **moejs** JavaScript 런타임으로 만든 크로스 플랫폼 대시보드 앱입니다. 짧은 ES 모듈 스크립트나 선언형 `.bar` XML 위젯 하나만 작성하면 **홈 대시보드 카드**, **메뉴바 패널 / 드롭다운**, **항상 위 플로팅 상태바**로 동시에 렌더링되며, 내장 **MCP 서버**를 통해 AI 코딩 에이전트가 위젯을 직접 작성·검증·시각적으로 미리 볼 수 있습니다.

> 인터랙티브 소개 페이지: [scriptboard.pages.dev](https://scriptboard.pages.dev)

![홈 라이트](docs/images/readme-home-light.png)
![홈 다크](docs/images/readme-home-dark.png)

<details>
<summary>더 많은 스크린샷 (네트워크 Bento · 메뉴바 `.bar` 스튜디오 · 비주얼/코드 에디터 · 커뮤니티 마켓 · Mac OS 9 스킨)</summary>

![네트워크 뷰](docs/images/readme-home-network.png)
![메뉴바 스튜디오](docs/images/readme-bar-studio.png)
![컴포넌트 에디터](docs/images/readme-component-detail.png)
![커뮤니티 마켓](docs/images/readme-community-market.png)
![Mac OS 9 스킨](docs/images/readme-mac9-home.png)

</details>

## 주요 기능

- **Zero-Electron 네이티브 코어**: Go + MyGo v1.0 및 `moejs` 기반으로 메모리 사용량이 적고 빠르게 실행됩니다.
- **18+ 내장 차트 및 위젯**: 라인, 영역, 캔들스틱(자동 주기 집계), 게이지, 히트맵, 멀티 패널, 진행률 바(네온 / LED 매트릭스 포함), 진행률 링, 도넛, 체크리스트, KV 패널, 카운트다운, 세계/아날로그 시계, 잔디 히트맵, 인터랙티브 테이블, Bento 네트워크 보드, 달력.
- **메뉴바 · `.bar` XML · 플로팅 바 통합**: 일반 JS 스크립트와 `.bar` 위젯을 한곳에서 관리하며 멀티 모니터 위치 지정, Cookie 세션, 사이드바 도킹, 크로스 플랫폼 플로팅 상태바를 지원합니다.
- **비주얼 + 코드 에디터 및 데이터 테이블**: 10가지 비주얼 템플릿(호환 컴포넌트 무손실 즉시 전환), 실시간 미리보기, 코드 없이 쓰는 Excel / CSV 데이터 테이블을 제공합니다.
- **AI 에이전트용 내장 MCP 서버**: *설정 → MCP 서버*에서 HTTP MCP를 켜거나 stdio 전용 `sbmcp`를 연결해 Claude Code, Cursor, Codex가 위젯을 생성·검증·실행·미리보기(`bar_preview`)할 수 있습니다.
- **고가용성 데이터 피드 및 로컬 AI 사용량**: `http/curl`, `tcp`, `file`, `exec` 다중 프로토콜 폴링(재시도·대체 URL·서킷 브레이커)과 로컬 Claude Code 사용량 분석을 지원합니다.
- **무로그인 오픈 마켓 및 로컬 우선 프라이버시**: GitHub 기반 커뮤니티 마켓([`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)), 스크립트별 민감 권한 승인, Paper & Ink + 클래식 Mac OS 9 스킨, Ed25519 서명 자동 업데이트.

## 다운로드 및 설치

[GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest)에서 최신 패키지를 받으세요:

| 플랫폼 | 패키지 |
| --- | --- |
| **macOS** (Apple Silicon & Intel) | `scriptboard-<version>.dmg` |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`, `…-arm64.exe` |
| **Linux** (amd64 / arm64) | `scriptboard_<version>_amd64.deb`, `…_arm64.deb` 또는 `.tar.gz` |
| **Android** | `scriptboard-<version>.apk` |

- **macOS 최초 실행**: 임시 서명(ad-hoc) 빌드이므로 Applications 폴더로 옮긴 뒤 우클릭 → **열기** 또는 아래 명령을 실행하세요:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: *추가 정보 → 실행*을 클릭하세요.
- **미러 다운로드**: 각 릴리스 하단에 `tvv.tw` 미러 링크가 제공되며, 앱 내 자동 업데이트는 Ed25519 서명을 자동 검증합니다.

## 빠른 예제

두 개의 함수만 내보내면 데이터 수집, 로컬 캐시, 차트 렌더링, 테마 적용을 네이티브 호스트가 처리합니다:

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

## MCP로 AI와 함께 개발하기

**설정 → MCP 서버**를 켜면 Claude Code, Cursor, Claude Desktop용 설정을 바로 복사할 수 있습니다. 단독 stdio 서버로도 빌드할 수 있습니다:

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

## 소스에서 빌드

**Go 1.27.3** 이상이 필요합니다.

```bash
go run ./src                 # 데스크톱 앱 실행
go test ./...                # 테스트 실행 및 UI 스크린샷 생성
go tool mygo build           # 현재 플랫폼용 패키지 빌드
```

## 문서

- [전체 개발 및 아키텍처 문서 (중국어)](docs/development.md) — 차트 스키마, 플러그인 규격, 데이터 피드, MCP 도구 목록, 릴리스 절차
- [`.bar` 메뉴바 위젯 디자인 가이드](docs/bar-design-guide.md) — 선언형 XML 레이아웃, `$ui.navStack`, `$ui.worldMap`
- [디자인 시스템 (`DESIGN.md`)](DESIGN.md) — Paper & Ink 디자인 토큰 및 타이포그래피 규칙
- [커뮤니티 마켓](https://github.com/mcxen/ScriptBoard-Market) — 오픈 위젯 저장소

## 라이선스

[MIT](LICENSE) © 2026 mcxen
