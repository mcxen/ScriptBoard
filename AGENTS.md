# AGENTS.md — ScriptBoard Engineering Guide

This file defines the repository architecture, invariants, verification gates, and release workflow for AI coding agents working in `ScriptBoard`. For all UI/UX rules, visual tokens, page archetypes, and menu contracts, read [DESIGN.md](DESIGN.md) first.

---

## 1. Repository Map

- **`src/`** — Application layer (MyGo 1.0 retained UI, routing, top bar, Home canvas, component directory/editor, Community UI, Settings, desktop/menu bar/floating capsule hosts, and `*_test.go` UI/integration tests).
- **`src/internal/`** — Domain packages (keep pure, composable, and `CGO_ENABLED=0` testable):
  - Runtime & widgets: `bar`, `barui`, `engine`, `jshost`, `sba`, `sbadb`, `sbapreview`, `table`, `calendar`, `kubai`, `iconcat`
  - Data & networking: `feed`, `cmdrun`, `cred`, `fabric`, `cache`, `netprobe`, `monitor`, `mirrorcam`, `usage`, `boardhealth`
  - Platform & packaging: `caps`, `colortheme`, `community`, `controlmodel`, `mcpsvc`, `notify`, `plugins`, `spec`, `store`
- **`src/cmd/`** — CLI tools: `sba`, `sbabench`, `sbmcp`.
- **`src/community/`** — Cloudflare Worker backend (`src/index.js`).
- **`examples/sba/`** — Canonical SBA v1 package examples (`focus`, `rhythm`, `sqlite-counter`, `waterlog`, `data-center-readout`).
- **`website/`** — Static marketing & community preview site.
- **`ScriptBoard-Market`** (sibling repo when mounted) — Community widget catalog, icons, and packages; do not modify unless explicitly requested.

Stack baseline (see `go.mod`): Go `1.27+`, `github.com/egoist/mygo` (retained UI & native hosts), `github.com/MoeForge/moejs` (JS sandbox). Avoid introducing new pre-1.0 third-party UI dependencies.

---

## 2. Core Architectural Invariants

Respect these invariants whenever modifying existing code or adding features:

1. **Pure `CGO_ENABLED=0` Testability**
   - All Go tests and `ui.Tester` headless checks must build and pass with `CGO_ENABLED=0`.
2. **Single Source of Truth for Surface Capabilities**
   - Gate Home, menu bar, desktop widget, panel, and detail actions exclusively through `componentSurfaceReason` / `componentSurfaceOn` / `setComponentSurface`. Never re-derive availability ad hoc with scattered `IsBar()`, `supported()`, or `SBAWindows` checks.
3. **Memoized Capability Inspection (`src/fabric_stage.go`)**
   - Query Data Fabric capabilities via `scriptDataCap(sc)` (keyed by ID, kind, and source string) so UI frames never re-parse XML or recompile JS.
4. **Single Runtime Instance & Isolated Draft Preview**
   - Saved components own one live runtime instance. Editor previews of unsaved edits or disabled components run in isolation via draft keys (`isDraftRunKey` in `src/app.go`), never mutating saved runtime state.
5. **Stable Popup & Context Menu Ownership (`src/context_menus.go`)**
   - Mount `ui.ContextMenuBase` inside stable keyed owners (e.g., `ui.For` rows) backed by persistent `a.contextMenuSignal(id)` signals so background `a.bump()` rebuilds never close or displace open menus to `(0,0)`.
6. **Clipboard Safety (`src/mcp_app.go`)**
   - Always call `copyText(text)` from UI handlers; it writes through the active `ui.Context` clipboard in headless tests instead of deadlocking on the native main loop.
7. **Unified Home Card Menu**
   - JS, Table, and `.bar` cards on Home share `renderHomeCardMenuItems` (`src/home.go`) across right-click, hover `…`, and cover cards. Do not fork per-kind menu builders.
8. **SBA & Data Center Boundary (`docs/sba-data-center.md`)**
   - SBA v1 packages reuse the existing SB Data Fabric service (no parallel server). Declared `data()` operations execute in the isolated Fabric environment — never promise shared JS heap, live UI snapshots, or implicit exposure of local SQLite/KV/table data.
9. **Skin & Viewport Isolation**
   - Never leak global width caps across windows (`settingsView` vs main Home `contentW()`). Keep Mac OS 9 (`isMac()`) functional without Paper & Ink–only controls.
10. **Settings & Top Bar Restraint**
    - Do not duplicate controls between the fused top bar and page body/inspector sidebar. In `mygo` UI chains, attach widget-specific handlers (e.g., `.OnSubmit(...)`) before `.Key(...)`.

---

## 3. Localization Contract

- Source UI copy is written in Simplified Chinese and wrapped in `tr("...")`.
- Every new or changed user-facing string must ship with `en`, `ja`, and `ru` translations in `src/i18n_en.go`, `src/i18n_ja.go`, `src/i18n_ru.go` — or as a cohesive 4-language `[3]string{en, ja, ru}` entry in `src/i18n_component_stage.go`.
- Internal error strings use `trMsg` (`src/i18n_msg.go`).
- Preserve existing `%s`/`%d` format placeholders across all four languages.
- Verify with `TestTranslationParityAndPlaceholders`, `TestEnglishAcrossAllNewSurfaces`, and `TestRussianAndJapaneseSurfaces`.

---

## 4. Verification & Visual QA Workflow

### Targeted Iteration
```bash
SCRIPTBOARD_SHOTS=/home/antigravity/mcxen/ScriptBoard/screenshots \
  CGO_ENABLED=0 go test -vet=all -v ./src -run 'TestNamePattern'
```
- `SCRIPTBOARD_SHOTS` controls PNG output (default `screenshots/`, gitignored).
- After any visible UI edit, open and visually inspect the regenerated PNGs across light, dark, Mac OS 9, narrow/split, and phone (`390×844`) views before finalizing.

### Full CI Parity (Mandatory Before Tagging Releases)
```bash
node --check src/community/src/index.js
CGO_ENABLED=0 go test -vet=all -count=1 ./...
```
*(Expect ~160s for `scriptboard/src`.)*

### Honesty Rule
- Only report checks that were actually executed against the current code state. If a targeted subset ran instead of the full suite, state that explicitly.

---

## 5. Release & Git Workflow

Release automation in `.github/workflows/release.yml` enforces strict invariants:
1. **Sync first**: Always `git fetch origin` and check `git log HEAD..origin/main` before committing, pushing, or tagging a release. Never push a tag built on a stale base commit.
2. **Version match**: `mygo.json` `"version"` must exactly match the annotated tag `v<version>` (e.g., `0.3.17-beta.4` ↔ `v0.3.17-beta.4`).
3. **Changelog contract**: `CHANGELOG.md` must contain an exact `## <version>` heading with all four language subsections:
   - `### 简体中文`
   - `### English`
   - `### 日本語`
   - `### Русский`
4. **Pre-release semantics**: Any version containing `-` (e.g., `-beta.N`) publishes atomically as a GitHub Pre-release (`--prerelease=true`) so stable clients never auto-update to betas.
5. **Commit hygiene**: Keep feature/UI commits separate from `release: prepare ScriptBoard <version>` commits. Create annotated tags (`git tag -a v<version> -m "ScriptBoard v<version>"`).
6. **GitHub CLI**: Use `gh` directly via the environment's configured credentials (`gh auth status`, `gh run list`, `gh run watch`, `gh release list`). Never print tokens or run interactive `auth login`.

---

## 6. Agent Editing Guidelines

- **Read before renaming**: Grep `src/*_test.go` before changing visible button, menu, or row labels — headless UI tests query accessible names directly.
- **Review vs implement**: When asked to critique/inspect, deliver code-grounded findings without modifying source files. When asked to implement, ship UI + 4-language i18n + updated tests + visual QA together.
- **Prune dead code**: When removing UI elements, remove obsolete helpers, unused imports, and dead signals (`contextMenuSignal` resets, unused variables) in the same pass.
- **Preserve unrelated docs**: Keep unrelated comments and docstrings intact.
- **Major redesigns**: Present structurally distinct options and align before broad rewrites; keep incremental polish surgical.

---

## 7. Further Documentation

- [DESIGN.md](DESIGN.md) — Visual tokens, page archetypes, interaction contracts, anti-slop gates
- [docs/development.md](docs/development.md) — Full architecture, widgets, sources, MCP, updates
- [docs/capabilities.md](docs/capabilities.md) — Core capability entry points
- [docs/component-surfaces.md](docs/component-surfaces.md) — Workbench & surface placement model
- [docs/component-details.md](docs/component-details.md) — Full view & data detail contract
- [docs/sba.md](docs/sba.md) & [docs/sba-data-center.md](docs/sba-data-center.md) — SBA v1 packages & Data Center integration
- [docs/bar-design-guide.md](docs/bar-design-guide.md) — Authoring `.bar` components
- [.github/workflows/ci.yml](.github/workflows/ci.yml) & [.github/workflows/release.yml](.github/workflows/release.yml) — CI and release pipelines
