# ScriptBoard Design System — Paper & Ink

ScriptBoard is a quiet, high-craft personal dashboard, menu bar workspace, and widget runtime. Data is the hero; interface chrome steps back.

This document is the single source of truth for visual tokens, page archetypes, interaction contracts, and quality gates across `ScriptBoard` (desktop + mobile) and `ScriptBoard-Market`.

---

## 1. Visual Philosophy & Dual Skins

1. **Paper & Ink Surfaces (Default Skin)**
   - Daylight uses warm archival paper (`#F5F4F0`) paired with crisp white cards (`#FFFFFF`) and stone-warm hairlines — never cold slate blues or loud gradients.
   - Dark mode uses neutral charcoal obsidian (`#131314` / `#1C1C1F`) rather than blue-tinted slate blacks.
2. **Ink First, Single Quiet Accent**
   - Structural hierarchy comes from ink contrast, weight, spacing, and `1px` hairlines.
   - Primary UI ink (`#181715` light / `#F0EFEA` dark) carries navigation selection and primary figures.
   - The active accent (default **Prussian Blue** `#23537A` light / `#3F76AD` dark; user-selectable from curated Paper & Ink presets in Settings) is reserved for focus states, active toggles, selected markers, and intentional highlights.
   - Pick **one** primary-button treatment per view: do not mix a solid ink primary button in the top bar with a solid accent primary button in the body/sidebar on the same screen.
3. **Operate-Mode Restraint**
   - Avoid wrapping content inside nested bordered boxes ("cards within cards"). Use spacing, `1px` hairline dividers, and baseline alignment inside each surface.
   - Neon glows, LED dot matrices, and decorative gradients are strictly opt-in widget styles (`style: "neon"` / `"matrix"`), never application chrome.
4. **Mac OS 9 Compatibility Skin**
   - Classic Platinum light-only aesthetic (`macFace`, `macBlack`, bevel borders, `0px` radii, Fusion Pixel 12px).
   - Every shared control must degrade gracefully under `isMac()`. Hide controls that have no effect in Mac OS 9 (such as default-skin accent swatches).

---

## 2. Canonical Tokens & Layout Constants

### Light Theme — Warm Paper

| Token | Value | Role |
| --- | --- | --- |
| `canvas` | `#F5F4F0` | Main workspace paper background |
| `sidebar` | `#ECEAE4` | Left navigation rail & recessed preview stage |
| `card` | `#FFFFFF` | Primary card & group surface |
| `elevated` | `#FFFFFF` | Popovers, menus, modal sheets |
| `chip` | `rgba(28, 25, 23, 0.055)` | Segmented tracks, subtle neutral pills, tracks |
| `hover` | `rgba(28, 25, 23, 0.042)` | Interactive row/button hover tint |
| `hairline` | `rgba(28, 25, 23, 0.085)` | Card edges, dividers, column rules |
| `border` | `rgba(28, 25, 23, 0.14)` | Interactive outlines & focused hairlines |
| `text` | `#181715` | Headings, hero numerals, active nav |
| `muted` | `#625F59` | Labels, units, subtitles, secondary actions |
| `faint` | `#8F8B82` | Empty `--` readouts, chevrons, quiet metadata |
| `accent` | `#23537A` | Default Prussian ink accent |
| `down` (success) | `#1F7A5A` | Online status, positive completion |
| `warn` | `#B46914` | Offline/stale notices, updates, elevated permissions |
| `up` (error/danger) | `#C53D3D` | Errors, critical thresholds, destructive actions |

### Dark Theme — Neutral Charcoal Ink

| Token | Value | Role |
| --- | --- | --- |
| `canvas` | `#131314` | Main workspace charcoal background |
| `sidebar` | `#18181A` | Left navigation rail & recessed preview stage |
| `card` | `#1C1C1F` | Elevated charcoal card surface |
| `elevated` | `#242428` | Popovers, menus, modal sheets |
| `chip` | `rgba(255, 255, 255, 0.075)` | Segmented tracks, subtle neutral pills, tracks |
| `hover` | `rgba(255, 255, 255, 0.048)` | Interactive row/button hover tint |
| `hairline` | `rgba(255, 255, 255, 0.075)` | Card edges, dividers, column rules |
| `border` | `rgba(255, 255, 255, 0.13)` | Interactive outlines & focused hairlines |
| `text` | `#F0EFEA` | Warm bone ink for headings, hero figures, active nav |
| `muted` | `#9D9A93` | Labels, units, subtitles, secondary actions |
| `faint` | `#6E6B65` | Empty `--` readouts, chevrons, quiet metadata |
| `accent` | `#3F76AD` | Default muted Prussian blue accent |
| `down` (success) | `#4AA884` | Online status, positive completion |
| `warn` | `#D99B43` | Offline/stale notices, updates, elevated permissions |
| `up` (error/danger) | `#DC6B6B` | Errors, critical thresholds, destructive actions |

### Archival Data Palette

For multi-series charts, rings, tags, and visual templates (instead of saturated neons):
1. Prussian Blue `#23537A`
2. Pine Sage `#2A7B62`
3. Burnt Ochre `#C26D2D`
4. Terracotta `#B84A4A`
5. Muted Indigo `#5B5F97`
6. Mineral Teal `#3D7A80`
7. Warm Taupe `#8C6A5D`

### Spacing, Radii & Shell Constants (`src/kit.go`, `src/nav.go`, `src/settings.go`)

- **Radii**: `radCard = 14`, `radControl = 7` (segmented tracks `radControl + 1`, inner pill `radControl - 1`, popover menus `10–12`).
- **Padding & Gaps**: `padPage = 24` desktop, `padPhone = 16` compact, `cardGap = 16` grid gap, standard control height `28px` (`26px` Mac OS 9), input height `32px`.
- **Navigation Widths**: `settingsNavWidth = 184`; compact phone layout uses bottom tab bar + horizontal scrollable strips.
- **Elevation**: `1px` `hairline`/`border` boundaries + subtle paper shadow (`0 1px 2px rgba(28,25,23,0.035)` light; `0 1px 2px rgba(0,0,0,0.18)` dark). Stronger shadows are reserved exclusively for floating popovers, context menus, floating pills, and modals.
- **Typography**:
  - Use `FontFeatures("tnum")` on every changing figure, size readout, timestamp, percentage, countdown, and numeric table column.
  - Hero metric pairing: light-weight numeral (`350`, tight tracking `-1.3`) + baseline unit (`0.44×` scale, `450` weight, `muted`).
  - Monospace is strictly for literal machine text (source code, commands, IDs, SHA-256 hashes, hex values). Menus, dropdowns, and prose use body font.
  - Give data cards clear context via a quiet `12px` `muted` title row rather than bare ambiguous numbers.

---

## 3. Page Archetypes (Structural Framework)

Every screen maps to exactly one archetype. Reuse the shared containers and primitives (`pageTracked`, `pageFullTracked`, `group`, `card`, `paperModal`, `paperPopoverPanel`) instead of inventing one-off layouts.

| Archetype | Screens | Structure & Rules |
| --- | --- | --- |
| **1. Canvas Dashboard** | Home (`/`), custom views | Fused top bar: view tabs + dedicated `+` (`New view`) on left; view preset controls (`S/M/L`, optional scale/refresh) + visibly labeled **`Add widget`** + `Edit layout` on right. Keep `Add widget` visible inside edit mode. Zero vertical shift when entering edit mode. |
| **2. Catalog / Directory Grid** | Components (`/edit`), Community (`/community`) | Compact search + filter bar (`≤ 2` rows on desktop; scrollable chip row on phone, never >1 solid primary button across top bar + filters). Uniform card anatomy: borderless preview stage (or icon header) + title + 1-line summary + exception-only status + single action row. Entire card opens detail; never add a redundant `Details` button beside a clickable card. |
| **3. Split Workbench / Stage** | Component Editor (`/edit/{id}`) | Left pane: live preview stage + preview toolbar. Right pane: contextual inspector with aligned toolbar height, jump anchors (`Parameters`, `Sources & access`), and flat key-value rows. Wide `Source` mode supports collapsible live split preview. Narrow widths stack vertically cleanly. |
| **4. Detail + Inspector** | Community Detail (`/community/{id}`) | Dominant showcase stage left (`Live preview` / `Screenshots` / `Source` / `Docs`) + quiet metadata/action rail right (`~310px` desktop). **One canonical primary CTA location** (sidebar on desktop, header/bottom on compact — never duplicated in both top bar and sidebar). Collapse secondary technical metadata (e.g., SHA-256) and avoid echoing tabs as static lists. |
| **5. Settings & Forms** | Settings (`/settings` & standalone window) | Left tab rail on desktop (`184px`); horizontal tab strip on phone with **no duplicate heading** directly beneath the active pill. Group related rows under short titles with hairline dividers. Align sibling right-side readouts/buttons (`tnum` fixed min-width). Use full-row clickable chevron rows for sub-page navigation (`feeds`, `commands`, `credentials`) and ghost copy icon buttons for file paths. Keep Settings top bar bare (title + window controls only). |
| **6. Overlays & Menus** | Modals, popovers, context menus | Never nest modals. Modals have fixed header/footer and scrolling body (`Escape` always closes). Context menus (`ContextMenuBase`) mount inside stable keyed owners backed by persistent `contextMenuSignal`s so background updates never close or displace them. |

---

## 4. Cross-Surface Interaction & Action Hierarchy

### Action Hierarchy & One Primary Button
- Every view has **at most one solid primary button** (`paperToolbarBtn(..., true)` or `primaryBtn`).
- Inside data cards, secondary forms/inputs always use outline or ghost controls (`btn`), never solid primary buttons.
- Do not repeat the same action in two places on the same view (e.g., top bar `Open` + sidebar `Open in Components`, or top bar `Install` + sidebar `Install`).

### Canonical Menu Order & Severity Separation
For all context menus and overflow menus (`208–228px` wide to accommodate EN/JA/RU):
1. **Context-primary actions** (Canvas: `Refresh view`, `Edit layout`; Card: `Open details`, `Floating preview`, `Data details`, `Refresh data`, `Edit widget`).
2. **Inline quick control** (Home card: compact single-row 5-size selector `S / M / L / W / Mini` instead of 5 vertical rows).
3. **Placement / runtime toggles** (divider separated): fixed labels with `✓` checkmarks (`Enable widget`, `Show in Overview`, `Show in menu bar`, `Pin to desktop`).
4. **Community / maintenance** (optional, divider separated): `Share`, `Update`, `Export` (never show two `.sba` export items simultaneously), `Clear cache`, `Duplicate`, `Restore built-in`.
5. **Reversible removal** (neutral ink, divider separated): `Remove from Overview` / `Remove from current view`.
6. **Destructive deletion** (red `up` tint, own final divider + confirmation dialog): `Delete widget`.

### Single Source of Truth Rules
- **Surface gating**: Always gate Home, Menu bar, Desktop, Panel, and Detail toggles through `componentSurfaceReason` — never combine `isBar()` / `supported()` / `SBAWindows` ad hoc per screen.
- **Home card menu**: JS, Table, and `.bar` cards share one builder (`renderHomeCardMenuItems`) for right-click, hover `…`, and cover cards.
- **Fixed-label toggles**: Never flip a menu item's verb (`Remove from menu bar` with a checkmark is ambiguous); always keep a positive fixed label and toggle its checkmark.
- **Consistent vocabulary**: One term per concept across the entire app:
  - `Overview` (`总览`) for the default Home view — do not mix `Home` and `Overview` in placement labels.
  - `Add widget` (`添加组件`) vs `New view` (`新建视图`).
  - `Edit widget` (`编辑组件`), `Refresh data` (`刷新数据`), `Duplicate` (`创建副本`), `Restore built-in` (`还原内置版本`).

---

## 5. State Matrix & Accessibility

Every data-driven surface defines clean, calm handling for:
- **Loading**: One layout-matching skeleton or inline loader — never chain skeletons or flash empty states during load.
- **Empty**: Show a call to action only when the user can actually create or pick the missing content; open pickers in place instead of redirecting away unexpectedly.
- **Offline**: Calm `--` readout or cached snapshot notice with an explicit toggle/retry path where applicable. Never disguise offline state as a crash.
- **Error**: Specific message inline next to the affected control/card with an actionable `Retry`.
- **Disabled**: Dim live previews subtly (`Opacity(0.55)`) with a quiet `Enable now` action; suppress runtime error/debug noise while paused, while still allowing isolated draft preview runs.
- **Dirty / Unsaved**: Place `Unsaved` and `Discard` immediately beside `Save`; guard component switching, navigation, and destructive template replacement with confirmation (`Escape` closes popovers/dialogs first).
- **Accessibility**: Give every icon-only button `Label(...)` + `Tooltip(...)`. Every settings switch row labels its `ui.Switch` with the row title and makes clicking the row text toggle the switch.

---

## 6. Restraint & Anti-Slop Checklist (Pre-Merge Gate)

### Copy & Typography
- [ ] Delete all unneeded copy and self-explanatory sublabels; move secondary help to tooltips.
- [ ] Use plain, literal, user-facing terms — no slogans, cute titles, "X, not Y" copy, or internal jargon (tool names, storage internals like `Cached locally` badges).
- [ ] Show each fact once per view (no duplicate version strings, counts, or redundant tab lists).
- [ ] One label per input; no sublabels except error codes.
- [ ] Specific action verbs on buttons (`Create widget`, `Discard changes`, `Duplicate` — never vague `Submit` or ambiguous `Copy`).
- [ ] No eyebrow labels, zero-padded numbering (`01`, `02`), ALL CAPS, or inline separators (`·`, `|`) joining words.

### Visual UI & Layout
- [ ] No `IconSparkles` (`sparkles`), no `iconBadge` colored-square header clichés, no decorative icons/glows/gradients/pulsing dots.
- [ ] Minimal borders — never nest borders or use colored left-border accents.
- [ ] Badges are **exceptions-only** (`Disabled`, `Update available`, `Failed`, elevated permissions) — never routine defaults (`Up to date`, `Local`, `Desktop & mobile`, `.js`/`.bar` rainbow pills).
- [ ] Color conveys meaning only; hide inapplicable sections completely (e.g., accent swatches under Mac OS 9).
- [ ] Fill the shared page container cleanly before wrapping; group related controls tightly with breathing room between groups; place controls directly next to their target; keep primary content above the fold on a 14" laptop; preserve zero layout shift on hover/loading/selection (never bold text on selection).
- [ ] Full-row clickable affordances visible before hover; summarize first and collapse long metadata/lists; keep charts straight-lined with square markers and visible isolated points.
- [ ] Use brand logos rather than plain text where representing integrations/brands.

### Verification Gate
- [ ] Remove dead code, unused helpers, and obsolete signals whenever UI is pruned.
- [ ] Visually inspect rendered PNG screenshots across:
  - Light desktop (`1280×860` / `960×640`)
  - Dark desktop
  - Mac OS 9 skin
  - Narrow / split workbench (`~720px`)
  - Compact phone (`390×844`)
- [ ] Check English (`en`), Japanese (`ja`), and Russian (`ru`) layouts for clipping, wrapping, and zero leaked Chinese strings.
