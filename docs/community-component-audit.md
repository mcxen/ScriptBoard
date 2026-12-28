# Community Component Audit and Host Abstractions

Audit date: 2026-12-27. Scope: all 24 widgets in `ScriptBoard-Market` at baseline commit `61ca886` (10 `widget.js`, 14 `widget.bar`) audited against ScriptBoard baseline `d5f523a` plus the host abstractions introduced in this change.

## What was added to the host

### Dashboard `.js` scripts (`src/internal/jshost`)

`meta(ctx)` and `render(ctx)` both receive a decorated context object (`engine.invoke` decorates object arguments before calling the module):

| API | Behavior |
| --- | --- |
| `ctx.lang` | Requested language tag (for example `zh`, `en`); `ctx.t` uses Chinese when it starts with `zh`. |
| `ctx.t(zh, en)` | Returns `zh` when `ctx.lang` starts with `zh` (otherwise `en`, falling back to `zh` when `en` is empty). Does not overwrite an existing function-valued `ctx.t`. |
| `ctx.format` | Lazily merged formatter table; keys assigned by the component on `ctx.format` win. |
| `ctx.zonedTime(value, timeZone)` | Resolves an IANA time zone via the host Go bridge and returns `{year, month, day, hour, minute, second, weekday, offsetSeconds, offsetMinutes, zone, abbreviation}` (`weekday` 0=Sunday), or `null` for an invalid zone. |

`ctx.format` helpers: `number(value, opts?)`, `compact`, `percent`, `money(value, currency, decimals)`, `bytes`, `time`, `dateTime`, `inZone(value, timeZone, opts?)`, `relative`, `duration`, `pad2`. Timestamps below `1e12` are treated as seconds, larger values as milliseconds. Fixed-offset date/time math uses a pure UTC offset and does not rely on sandbox `Intl` time zones; `ctx.zonedTime(value, ianaZone)` and `ctx.format.inZone` use the host's Go `time.LoadLocation` with embedded `time/tzdata` (`src/internal/jshost/tz.go`) for DST-correct IANA lookups. `inZone` accepts `{seconds:false, timeOnly:true, dateOnly:true}` and falls back to fixed-offset formatting when the bridge is unavailable or the zone invalid.

**Offset units:** host `ctx.tzOffset` and `$metrix.tzOffset()` are in **seconds** (`UTC+8` = `28800`), matching the existing `Input.TZOffset` convention. Formatter `opts.offset` (and `normalizeOffset` inputs with magnitude `<= 1000`) are in **minutes**; magnitudes above `1000` are auto-treated as seconds.

Avoid module-level mutable `let EN` state. Although `engine.invoke` currently creates a fresh JS runtime per call (so module state does not leak across invocations today), deriving text from `ctx.t` / `ctx.lang` inside each function removes that hidden dependency and works with realm reuse.

### `.bar` components (`src/internal/bar/source_helpers.js`, `runtime.go`)

| API | Behavior |
| --- | --- |
| `$metrix.lang` / `$metrix.t(zh, en)` | Live getter backed by atomic language state; follows `SetLang` without deadlocking the instance mutex. `$metrix.t` and `sourceStatus` update immediately. |
| `$metrix.format` | Existing `percent`, `quota`, `money`, `resetTime`, `updatedAt` are unchanged. Added `number`, `compact`, `bytes`, `time`, `dateTime`, `inZone`, `relative`, `duration`, `pad2`. |
| `$metrix.zonedTime(value, timeZone)` | Same IANA parts object as `ctx.zonedTime` (Go `time.LoadLocation` + embedded tzdata); available in live instances and `CheckRender`. |
| `$metrix.storage.getJSON(key, fallback)` / `setJSON(key, val)` | Synchronous JSON persistence; missing or invalid JSON returns `fallback`; `undefined` deletes the key. |
| `$metrix.fetchJSON(url, init)` | Calls `fetch`; non-2xx rejects with an `Error` carrying `.status`; invalid JSON rejects with a readable error. Tracked by `WaitIdle`. |
| `$metrix.resource(key, {fetch, ttl, storageKey, minInterval})` | SWR controller registry. Same key returns the same controller; different keys keep separate state. |

`$metrix.resource` semantics:
- State (also exposed via getters on the controller): `{ key, data, error, loading, updatedAt }`. `error` is `{ message, status } | null`.
- Persistence key is `<storageKey || "sb_resource_v1">:<key>`; restored on first creation.
- `load()` resolves from cache while data is fresh within `ttl`; otherwise calls `refresh(false)`.
- `refresh(force?)` deduplicates concurrent in-flight calls and throttles non-forced calls within `minInterval`. Success updates `data`/`updatedAt`, persists, and invalidates. Failure keeps old `data`, sets `error`, and invalidates. Both resolve to the controller (they do **not** reject, avoiding unhandled rejections).
- `clear()` resets state and stored cache without removing the controller registry entry.
- `fetch` may return data directly, a `Promise<data>`, or a `Response` (parsed with `.json()`). To cache non-JSON payloads such as HTML, return the parsed structured value from `fetch`.

**Practical caveats verified during migration:**
- The static `bar_check` data-fabric check sandbox does not provide `$metrix.resource`. Instantiate `$metrix.resource(...)` lazily (for example on first use inside a helper) rather than at module evaluation time so static checks stay warning-free.
- If a component uses `storage`, declare `<storage/>` inside `<permissions>` (storage access itself is not blocked when omitted, but declarations keep the permission panel accurate).

### Layout and async interaction compatibility

- `Column`/`Row`/`Box`/`Card`/scroll inner columns accept `justify` (preferred) or `justifyContent` (fallback), including `space-between`/`spaceBetween`, `space-around`/`spaceAround`, `space-evenly`/`spaceEvenly`, `flex-start`/`start`, `flex-end`/`end`, `center`.
- MCP `steps` in `bar_run` / `bar_preview` already awaited action-returned Promises. Two gaps are fixed:
  1. Non-live MCP steps no longer pass an optimistic-lock `UpdatedAt` that background scheduled renders could invalidate mid-sequence (live menubar actions keep the check).
  2. Detached async work started by `$metrix.fetchJSON` / `$metrix.resource` (where an `onClick` returns `undefined` and launches a Promise) is tracked through instance async counters and drained by `WaitIdle`.

### Minimal usage examples

```js
// .js card
export function meta(ctx) {
  return { name: ctx.t("汇率", "FX rates") };
}
export function render(ctx) {
  return h("Text", {}, `${ctx.t("更新", "Updated")} ${ctx.format.relative(ctx.data.ts)}`);
}
```

```js
// .bar component — lazy resource creation keeps static bar_check sandbox happy
let feedRes = null;
function feedResource() {
  if (!feedRes) {
    feedRes = $metrix.resource("feed", {
      ttl: 60_000, minInterval: 5_000,
      fetch: () => $metrix.fetchJSON("https://example.com/api.json"),
    });
  }
  return feedRes;
}
export default {
  async scheduled() { await feedResource().load(); },
  render() {
    const r = feedResource();
    return { tray: { title: r.data ? String(r.data.length) : "--" },
      panel: { type: "Text", props: {}, children: [r.error ? $metrix.t("加载失败", "Load failed") : $metrix.t("加载中", "Loading")] } };
  }
};
```

## Community audit summary (24 widgets)

Counts below are measured over all 24 source files. Long minified third-party bundles (such as bcrypt inside `coolapk-reader`) were excluded from style counts.

### Baseline consistency and hygiene findings

- **Catalog integrity was clean:** 24 directories = 10 JS + 14 bar, all matching `index.json` and `manifest.json` (all 24 `sha256` values matched source). `scripts/build-index.mjs` validates directory/manifest id, kind, category, and `manifest.sha256` when present — it does **not** check `meta().version` or XML `version`/`id` against `manifest.json`.
- **Five version drifts found:**
  - `fx-rates` meta `2.0.0` vs manifest `1.2.0` — **fixed (`2.0.1`)**.
  - `aqi-neon` meta `1.1.0` vs manifest `1.0.0` — **fixed (`1.1.1`)**.
  - `gold-kv` meta `2.1.0` vs manifest `1.2.0` — **fixed (`2.1.1`)**.
  - `ip-dashboard` meta `1.0.0` vs manifest `1.1.0` — **fixed (`1.1.1` in both)** in Market `04caf4b`.
  - `douban-daily-poster` XML `version="1.0.0"` vs manifest `1.0.1` — **fixed (`1.0.2` in both)** in Market `04caf4b`.
- **Four XML root `id` mismatches (deliberately left unchanged):** `makeup-mirror` (`sb-mirror`), `edge-health-glass` (`native-glass`), `sb-ping-bar` (`sb-ping`), `sb-weather-bar` (`sb-weather`). Renaming root ids changes bar identity/KV isolation and can orphan installed instances' data, so a safe migration needs host-side identity mapping first.

### Duplication patterns measured

- 10/10 JS widgets used module-level `let EN` + local `t()`.
- 0/14 `.bar` widgets used declarative `<sources>`; all hand-wrote `fetch` + loading/error/lastFetchAt SWR boilerplate (11 files with repeated SWR flags, 104 matching occurrences).
- 13 files defined their own `pad2`; 7 implemented relative-time formatting; 8 files used `$metrix.storage` (8 bar widgets use storage without `<storage/>`).
- 2 `.bar` widgets (`anime-airing`, `anime-trending`) implemented custom base64 image download/queueing even though host `Image` supports remote URLs with memory/disk caching.

### Other confirmed bugs or sharp edges (beyond `coolapk-reader`)

- `coolapk-reader` also called `$metrix.openUrl` instead of `$metrix.openURL` (fixed separately in its 1.1.3 overhaul).
- `aqi-neon` read `ctx.view.style` without declaring a `style` dim — **fixed with numeric `dims.style` (0 neon, 1 segmented)** because `ctx.view` is `map[string]float64` (numeric dims only; string options must map numbers or use `vars`).
- `world-clock` (`widget.js`) had the same dead `ctx.view.style` read without a `dims` declaration — **fixed with declared numeric `dims` + numeric `ctx.view.style` coercion** (1.2.0, Market `04caf4b`).
- `world-clock-map` defined `async init()` which bar runtime never invokes — **fixed by synchronous top-level storage restore** (1.2.1).
- `anime-airing` declared a `sort` input that was never passed to its hardcoded GraphQL query — **fixed via `$sort:MediaSort` variable and whitelist**.
- `magpie-quotas` called `$metrix.openDetail()` without declaring a `detail` surface (host returns `false`), and sent `Authorization: Bearer` under wildcard `http://*`/`https://*` (plaintext HTTP credential risk) — **fixed in 1.1.0 (Market `04caf4b`)**: removed ineffective `openDetail` action, and added a code-level guard rejecting Bearer over plain `http:` to non-loopback hosts (`localhost`/`127.0.0.1`/`[::1]` allowed) with bilingual explanation (wildcard `http://*` retained in `<network>` so self-hosted remote gateways still pass origin policy once HTTPS is used or loopback is targeted; declarative `<sources>` still cannot express custom bearer headers/body).
- `magpie-quotas-card` normalized trailing `/` or `/v1` only at render time, while source URLs interpolated raw `{gateway}` — **fixed in 1.0.2 (Market `04caf4b`)** with shared gateway normalization for `meta().sources` and candidate fallback URLs.
- `wifi-permit` stored WiFi passwords in plaintext KV (`guestPass`) and fell back to hardcoded fake IP `10.0.0.127` when the command bridge was unavailable — **fixed in 1.0.1 (Market `04caf4b`)**: password kept in session memory only (never written to storage/logs, legacy `guestPass` key deleted on load), and unavailable bridge surfaces an explicit unavailable state instead of fake IP. Keychain-backed secret storage remains a future host direction below.
- `makeup-mirror` was a 28-line static placeholder and `edge-health-glass` static mock data with an `example.com` link — **cleaned in 1.0.1 each (Market `04caf4b`)**: descriptions/labels explicitly mark built-in sample/template data, misleading external links/unnecessary network claims removed, legacy XML root ids (`sb-mirror`, `native-glass`) preserved.
- `world-clock` and `world-clock-map` used fixed UTC offsets without DST rules — **fixed with `ctx.zonedTime` / `$metrix.zonedTime` IANA lookup plus fixed-offset fallback when run on pre-0.3.9 hosts** (1.2.0 / 1.3.0, verified on both pre-IANA and IANA host `sbmcp` binaries for winter/summer DST).

## Components migrated in this change

| Widget | Version | Host features adopted | Verified |
| --- | --- | --- | --- |
| `fx-rates` (JS) | `2.0.1` (was manifest `1.2.0` / meta `2.0.0`) | `ctx.t`, `ctx.format.number/time`, removed module `EN`, removed dead `ctx.sources.fx` branch | `script_run` zh/en, offline sample labeling, basket fallback (22 assertions) |
| `aqi-neon` (JS) | `1.1.1` | `ctx.t`, `ctx.format`, numeric `dims.style` fix | `script_run` zh/en, style 0/1 switch, error/empty cards (18 assertions) |
| `gold-kv` (JS) | `2.1.1` | `ctx.t`, `ctx.format.number/time`, explicit `t` param in parsers, removed dead `ctx.sources.gold` branch | `script_run` zh/en, fallback sources, partial/all failure (23 assertions) |
| `anime-airing` (bar) | `1.1.1` | `$metrix.t` (zh/en), `$metrix.format.pad2`, `$metrix.fetchJSON`, `$metrix.storage.getJSON/setJSON`, `<storage/>`, GraphQL `$sort` variable + whitelist | `bar_run` mockFetch zh/en, sort validation, cache + HTTP 500 stale fallback, new light/dark previews (21 assertions) |
| `open-slum` (bar) | `1.1.0` | Lazy `$metrix.resource` (HTML -> structured data, legacy key migration), `<storage/>` | `bar_run` fixture HTML, cache restore, HTTP 500 keeping stale data, transition notifications once, light/dark previews (28 assertions) |
| `world-clock-map` (bar) | `1.2.1` → `1.3.0` (DST follow-up) | Top-level `storage.get` restore (replacing dead `init()`), `$metrix.format.pad2`, `$metrix.t` zh/en, `<storage/>`, `$metrix.zonedTime` IANA lookup with legacy fixed-offset fallback | `bar_run` preference persistence across instances, navigation steps, zh/en; winter/summer DST verified on pre-IANA and IANA `sbmcp` binaries |
| `world-clock` (JS) | `1.2.0` | `ctx.zonedTime` IANA lookup (fixed-offset fallback), declared numeric `dims` + `ctx.view.style` fix | `script_run` winter/summer DST on both `sbmcp` binaries, style dims |
| `ip-dashboard` / `douban-daily-poster` | `1.1.1` / `1.0.2` | Code `version` aligned with `manifest.json` | `node scripts/build-index.mjs --check` (`Validated 24 widgets OK.`) |
| `magpie-quotas` / `magpie-quotas-card` | `1.1.0` / `1.0.2` | `openDetail` removed; non-loopback plain-HTTP Bearer blocked; shared gateway URL normalization + fallback candidates | Offline sandbox regression on both `sbmcp` binaries |
| `wifi-permit` / `makeup-mirror` / `edge-health-glass` | `1.0.1` each | Session-only WiFi password (legacy KV key purged), explicit bridge-unavailable state (no fake IP), sample/template labeling, preserved root ids | Offline `bar_run` regression + refreshed light/dark previews on both `sbmcp` binaries |

Market follow-up commit `04caf4b` (`fix: repair timezone dims, quota security, wifi fallback and version drift`) was pushed to `mcxen/ScriptBoard-Market` `main`; push workflows `Validate & Sync Market Index` and `Community share images` both succeeded on that commit.

## Future host abstraction directions (grounded in remaining repetition)

1. **Declarative `<sources>` custom headers and request bodies:** GraphQL POSTs and bearer-authenticated feeds currently cannot move from `fetch` into `<sources>` without these.
2. **Safe identity migration for mismatched XML `id`s:** 4 community bars carry legacy internal ids; migrating them requires host-level alias mapping to preserve existing storage/cookies.
3. ~~IANA time-zone aware formatting~~: **implemented in v0.3.9** (`src/internal/jshost/tz.go` Go `time.LoadLocation` bridge exposed as `ctx.zonedTime` / `$metrix.zonedTime` and `format.inZone`); clock widgets can now drop hand-rolled DST approximations.
4. **Image loading consolidation:** native `Image` already provides remote download and disk caching; documenting when it suffices (and adding an authenticated image-fetch option for `image.coolapk.com` style CDNs) could retire custom base64 queues in the anime widgets.
5. **Secret storage for WiFi/credentials:** `wifi-permit` 1.0.1 now keeps WiFi passwords in session memory only; host keychain-backed non-Cookie secret storage would let users opt into persistence without bar KV.
