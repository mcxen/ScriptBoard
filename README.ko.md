<div align="center">

# ScriptBoard

**JavaScript와 `.bar` 스크립트로 동작하는 Go 네이티브 데스크톱·메뉴바·플로팅 위젯 보드.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![Market](https://img.shields.io/badge/Community%20Market-Browse%20Widgets-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · **한국어** · [فارسی](README.fa.md) · [Русский](README.ru.md)

</div>

---

환율, 서버 지연 시간, API 할당량, 로컬 작업 진행률을 확인하려고 브라우저 탭과 메뉴바 도구, 개별 스크립트를 오가고 있다면 **ScriptBoard**에서 하나의 네이티브 앱으로 묶을 수 있습니다. 짧은 JavaScript 모듈이나 선언형 `.bar` 파일 하나를 작성해 **홈 카드, 메뉴바 패널, 데스크톱 플로팅 창**에 원하는 대로 띄울 수 있습니다.

Go, MyGo 네이티브 UI, 내장 `moejs` 런타임으로 구성되어 Chromium이나 Node.js를 번들하지 않습니다. MCP 서버도 내장되어 있어 Claude Code, Cursor, Codex 같은 AI 도구가 위젯을 작성·검증하고 라이트/다크 테마 스크린샷까지 직접 확인할 수 있습니다.

[다운로드](#다운로드-및-설치) · [빠른 예제](#빠른-예제) · [비교 및 실측 수치](#비교-및-실측-수치) · [문서 목록](docs/README.md) · [변경 이력](CHANGELOG.md)

> 인터랙티브 소개 페이지: [scriptboard.pages.dev](https://scriptboard.pages.dev) · 커뮤니티 마켓: [ScriptBoard Market](https://b.xpai.uk/ScriptBoard-Market/)

![홈 라이트](docs/images/readme-home-light.png)
![홈 다크](docs/images/readme-home-dark.png)

<sub>참고: 최초 설치 시에는 캘린더, 날씨, 리듬, ScriptBoard 상태 4개만 기본 포함됩니다. 각 항목은 **컴포넌트 → 추가 작업 → 위젯 삭제**에서 제거할 수 있으며 재시작이나 업데이트 후에도 다시 설치되지 않습니다. 위 스크린샷은 위젯을 추가한 사용자 구성 예시입니다.</sub>

<details>
<summary>더 많은 스크린샷 (네트워크 Bento · 메뉴바 `.bar` 스튜디오 · 비주얼/코드 에디터 · 커뮤니티 마켓 · Mac OS 9 스킨)</summary>

![네트워크 뷰](docs/images/readme-home-network.png)
![메뉴바 스튜디오](docs/images/readme-bar-studio.png)
![컴포넌트 에디터](docs/images/readme-component-detail.png)
![커뮤니티 마켓](docs/images/readme-community-market.png)
![Mac OS 9 스킨](docs/images/readme-mac9-home.png)

</details>

## 비교 및 실측 수치

자주 쓰이는 대안과 구조 및 운영 측면을 객관적으로 비교했습니다.

| 항목 | ScriptBoard | Electron 기반 대시보드 | 메뉴바 스크립트 도구 (xbar / SwiftBar) | 직접 작성한 Python + cron |
| --- | --- | --- | --- | --- |
| **UI 및 런타임** | Go + MyGo 네이티브 UI + 내장 `moejs` | Chromium + Node.js 번들 | 네이티브 메뉴 항목 전용 | 기본 UI 없음 (터미널 또는 별도 웹 구축) |
| **데스크톱 설치 파일 크기** | 단일 아키텍처 **16–23 MB** / macOS Universal **36.7 MB** | 보통 80–150+ MB | 보통 10 MB 미만 | Python 런타임 및 의존성 별도 관리 |
| **증분 업데이트 크기** | **1.6–4.3 MB** (`.delta`, Ed25519 서명 검증) | 전체 또는 대용량 델타 | 전체 다운로드 | 수동 업데이트 |
| **지원 표시 위치** | 위젯 하나로 홈·메뉴바·플로팅 창·상세 화면 지원 | 데스크톱 창 중심 | 메뉴바 드롭다운 전용 | 터미널 또는 별도 프런트엔드 |
| **지원 OS** | macOS, Windows, Linux, Android | 주로 데스크톱 | macOS 전용 | 크로스 플랫폼 (통합 UI 없음) |
| **데이터 수집 및 인증** | `http/tcp/file/exec` 폴링, 로컬 SQLite, 키체인/WebView 쿠키 갱신, 로컬 Data Fabric 게이트웨이 | 앱마다 다름 | 스크립트에서 직접 구현 | 데몬·재시도·쿠키 갱신 직접 관리 |
| **AI 개발 연동** | 내장 MCP (HTTP / `sbmcp`), 샌드박스 검증 및 라이트/다크 미리보기 | 별도 연동 필요 | 내장 미리보기 없음 | 로컬 환경 차이에 민감 |

### 검증된 실측 데이터

- **릴리스 패키지 및 증분 패치 크기 (`v0.3.16`)**: Windows 설치 파일 `18.4 MB` (amd64) / `16.3 MB` (arm64), Linux `.deb` / `.rpm` / `.tar.gz` `21.4–23.0 MB`, macOS Universal `.dmg` `36.7 MB`, `v0.3.15 → v0.3.16` `.delta` 패치 `1.6–4.3 MB`.
- **`.sba` 오프라인 로딩 벤치마크** (Linux amd64, Go 1.27.3, `GOMAXPROCS=2`, `CGO_ENABLED=0`; 패키지 읽기부터 첫 VM 스냅샷 생성까지 측정하며 앱 전체 콜드 스타트나 GPU 프레임 속도는 아님):
  - 경량 `.sba` 콜드 로딩 중앙값 **1.15–2.12 ms**, 핫 재렌더링 **0.04–0.09 ms** ([상세 보고서 및 재현 명령](docs/sba-bench.md)).
  - 실사용 위젯(`Rhythm`, 31일 SQLite 기록, 트레이·패널·분할 상세 포함) 콜드 로딩 중앙값 **14.41 ms**, 기존 SQLite 읽기 **0.45 ms** ([Rhythm 실측](docs/sba-rhythm-bench.md)).
  - 메타데이터 전용 카탈로그 스캔(소스·이미지 압축 해제 생략) 중앙값 **0.08–0.32 ms**로 기존 전체 ZIP 읽기 대비 약 **5–9배** 빠름.

## 주요 기능

- **하나의 위젯, 여러 화면**: [컴포넌트 워크스페이스](docs/component-surfaces.md)에서 홈 카드, 메뉴바 패널, 데스크톱 플로팅 창, 상세 화면을 각각 켜고 하나의 `.sba` 파일로 패키징합니다.
- **내장 차트, 템플릿, 데이터 테이블**: 라인·영역·캔들스틱(OHLC 자동 집계)·게이지·히트맵·네온/LED 매트릭스 진행률 바·체크리스트·카운트다운·세계/아날로그 시계·인터랙티브 테이블·네트워크 Bento·달력 등 18종 이상을 제공하며, 10가지 비주얼 템플릿(호환 컴포넌트 무손실 교체)과 코드 없이 쓰는 Excel/CSV 테이블을 지원합니다.
- **스케줄 수집, 로컬 게이트웨이, 원격 보드**: 재시도·대체 URL·서킷 브레이커를 갖춘 `http/curl`, `tcp`, `file`, `exec` 폴링, 로컬 SQLite, 로컬 Claude Code 사용량 집계, LAN/HTTPS [원격 디바이스 보드](docs/monitor.md), 파싱 데이터를 로컬 HTTP/SSE로 노출하는 [Data Fabric](docs/data-fabric.md)을 내장했습니다.
- **AI 에디터용 MCP 워크플로우**: 설정에서 HTTP MCP를 켜거나 독립 stdio 바이너리 `sbmcp`를 연결해 Claude Code, Cursor, Codex가 위젯을 생성·검증·실행하고 라이트/다크 스크린샷(`bar_preview`)을 확인할 수 있습니다.
- **로컬 우선 설계 및 부가 기능**: 데이터와 자격 증명은 기기에 보관되며, 로그인 없이 쓰는 GitHub 기반 [커뮤니티 마켓](https://github.com/mcxen/ScriptBoard-Market), 스크립트별 파일/명령 권한 승인, Paper & Ink 및 클래식 Mac OS 9 스킨, Ed25519 서명 자동 업데이트, macOS 전용 로컬 메뉴바 거울(1–4배 줌·패닝, 닫으면 즉시 카메라 종료, 녹음·저장 없음)을 제공합니다.

## 다운로드 및 설치

[GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest)에서 최신 패키지를 받으세요:

| 플랫폼 | 패키지 | 참고 크기 (`v0.3.16`) |
| --- | --- | --- |
| **macOS** (Apple Silicon & Intel) | `scriptboard-<version>.dmg` | 36.7 MB |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`, `…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux** (amd64 / arm64) | `.deb`, `.rpm`, 또는 `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<version>.apk` | 멀티 ABI APK |

- **macOS 첫 실행**: ad-hoc 서명(공증 없음)으로 배포됩니다. 응용 프로그램 폴더로 옮긴 뒤 우클릭 → **열기**하거나 아래 명령을 한 번 실행하세요:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: *추가 정보 → 실행*을 클릭하세요.
- **미러 다운로드**: 각 릴리스 하단에 `tvv.tw` 미러 링크가 있으며 앱 내 업데이트는 Ed25519 서명을 자동 검증합니다.

## 빠른 예제

새 스크립트를 만들고 아래 코드를 붙여 넣어 저장하세요. 오프라인으로 동작하며 **22 ms**와 6개 포인트의 라인 차트가 표시됩니다.

```js
export function meta() {
  return { name: "노드 지연", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "노드 지연",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "지연", points }] },
  };
}
```

## MCP를 통한 AI 보조 개발

**설정 → MCP 서버**를 켜면 Claude Code, Cursor, Claude Desktop용 설정을 복사할 수 있습니다. 독립 stdio 서버를 빌드하려면:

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

- [문서 목록 (中文)](docs/README.md) · [원격 보드](docs/monitor.md) · [Data Fabric](docs/data-fabric.md)
- [개발 및 아키텍처 문서 (中文)](docs/development.md)
- [SBA 패키지](docs/sba.md) · [벤치마크](docs/sba-bench.md) · [Rhythm 실측](docs/sba-rhythm-bench.md)
- [`.bar` 메뉴바 위젯 디자인 가이드](docs/bar-design-guide.md)
- [디자인 시스템 (`DESIGN.md`)](DESIGN.md)
- [커뮤니티 마켓](https://github.com/mcxen/ScriptBoard-Market)

## 라이선스

[MIT](LICENSE) © 2026 mcxen
