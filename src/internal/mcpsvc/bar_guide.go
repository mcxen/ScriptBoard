package mcpsvc

import "strings"

// BarGuide returns the complete reference for developing visually polished .bar
// XML menubar components (design tokens, typography, vibrancy materials, VDOM
// widgets, $ui layout helpers, persistent CookieJar/KV storage, and the MCP
// template + preview workflow).
func BarGuide() string {
	return strings.ReplaceAll(barGuideTemplate, "§", "`")
}

const barGuideTemplate = `# ScriptBoard .bar Menubar Component Guide

A §.bar§ component is an XML bundle containing permissions, user-configurable inputs, and an ES module that runs in an isolated §moejs§ event loop with §fetch§, timers, a per-component persistent §CookieJar§, persistent KV storage, built-in §h§/§$ui§ design helpers, and native Light/Dark/Glass rendering.

---

## 1. Quick-Start Design Workflow (MCP Visual Loop)

1. **Pick a reference style first**: call §bar_templates§ and §bar_template_get§ to inspect the built-in benchmark styles (§native-glass§, §bento-glass§, §quota-ring§, §utility-switchboard§, §ops-feed§, §matrix-minimal§, §world-clock-map§, §wifi-permit§, §sb-rhythm§).
2. **Validate structure & compilation**: call §bar_check§ before saving; it also reports §trayIcon§ kind/validity (including custom SVG and §iconTemplate§).
3. **Test data, Cookies & interactions in sandbox**: call §bar_run§ (with §mockFetch§, §curl§/§cookieHeader§, §useSavedState§, §actionID§ + §actionArg§ for switches/tabs).
4. **Render Light & Dark PNG previews + Visual Audit**: call §bar_preview§ to render real headless screenshots (§lightPath§ / §darkPath§, plus the rasterized menubar glyph at §trayIconPath§) and receive automatic contrast/overflow/layout audit warnings.
5. **Package** — Use §sba_create§ with §manifest: {id, name, version, kind: "bar", presentation: {windows: ["menuBar", "panel", "detail"], primaryWindow: "panel"}}§ and §source§. Match the actual surfaces and XML id. For a requested installation set §install: true§ on a writable app host. Offline decode §packageBase64§ into §filename§. Keep §bar_save§ for existing loose components only.
6. **Control placement**: §enabled§ on §tray_set§ controls the menu bar icon only. Set §paused:true§ to stop a .bar instance, its task watcher and its desktop and dock displays while retaining settings. Use §paused:false§ to resume. Explicitly enabling a menu or dock position also resumes the component unless §paused:true§ is supplied. §home§ selects Overview independently of custom views.

---

## 1.5. Design Standard (Paper & Ink / Apple Native Restraint)

ScriptBoard's flagship visual aesthetic combines **Paper & Ink restraint** with the built-in Weather Bar (§BuiltinWeatherBar§): **frameless glass layering**, **light-weight oversized numerals**, and **discipline with chrome**.
- **Frameless Glass Layering**: Set §material="glass"§ and let the OS translucency do the work. Prefer root §Column({ preferredWidth: 300, padding: [10, 16, 16, 16], gap: 14, safeArea: true })§ separated into 3–4 calm bands by 1px §$ui.divider()§ lines instead of nesting bordered §$ui.card§ containers (avoid "cards-within-cards").
- **26px Minimal Top Bar**: Use §$ui.topBar({ icon, title, subtitle, loading, externalURL, onRefresh })§ for a whisper-quiet 26px header with hoverable 26×26 icon buttons and a spinning refresh icon while §loading: true§. Avoid the §sparkles§ cliché icon in headers or empty states.
- **Oversized Light Hero Typography**: Use §$ui.hero({ value, unit, label, secondary, icon, metrics })§ (§fontSize: 44–52§, §fontWeight: 300§, §letterSpacing: -1.5..-2§, §fontFeatures: "tnum"§, §contentTransition: { numeric: true }§) paired with a crisp right-side wireframe icon or clean Ring and one horizontal line of 12px §tnum§ micro-metrics.
- **Restrained Archival Color**: Default to §text§, §textMuted§, §accent§, §success§, §warning§, and §danger§ semantic tokens (or muted archival tones §#23537A§, §#2A7B62§, §#C26D2D§); avoid unrequested neon glows, LED matrices, or rainbow badges unless explicitly desired.
- **Range Bars & Stale-While-Error**: Use §$ui.rangeRow(...)§ for low/high distributions (latency bounds, temperatures, P50–P99) and §$ui.staleError(lastError)§ to surface refresh failures without wiping cached data.
- **Anti-Patterns (Never Do on Glass)**:
  - Do NOT nest gray-filled bordered §$ui.statGrid§ / §$ui.card§ boxes below a Hero when a 12px §icon + tnum§ micro-metric row (§$ui.hero({ metrics })§) communicates the same data cleanly.
  - Do NOT put solid colored CTA pills (§Button variant="primary"§) in the 26px top bar — use borderless 26×26 §$ui.iconButton§ micro-buttons (e.g. §pin§, §copy§, §refresh-cw§).
  - Do NOT draw heavy outer borders around §WorldMap§ or sparkline §Chart§ on glass — use §frameless: true§ so graphics float directly on OS vibrancy.

---

## 2. XML Structure & §material§

§§§xml
<bar protocol-version="0"
     version="1.0.0"
     id="my-service-bar"
     title="My Service"
     category="developer"
     icon="activity"
     description="Monitors account status with session cookies and glass Bento cards."
     homepage="https://example.com"
     refresh="5m"
     material="glass">
  <permissions>
    <network origin="https://api.example.com" />
    <network origin="https://*.example.com" />
    <command id="net-ping" />
  </permissions>
  <inputs>
    <input name="endpoint" type="string" label="Endpoint" default="https://api.example.com/me" required="true" />
    <input name="mode" type="select" label="Mode" default="compact">
      <option value="compact" label="Compact" />
      <option value="full" label="Full" />
    </input>
    <input name="limit" type="number" label="Limit" default="10" />
    <input name="autoRefresh" type="boolean" label="Auto refresh" default="true" />
    <input name="apiToken" type="password" label="API Token" help="Optional bearer token (redacted by MCP)" />
  </inputs>
  <script><![CDATA[
    export default {
      async scheduled(env) { ... },
      render(env) { return { tray: {...}, panel: {...} }; }
    };
  ]]></script>
</bar>
§§§

### Manifest Attributes & Tags
- §id§ (required): unique lowercase identifier (no §/§, §\§, or §..§).
- §title§, §version§, §category§ (§weather§, §finance§, §system§, §developer§, §productivity§), §icon§ (Lucide name from §icon_catalog§), §description§, §homepage§.
- §refresh§: Go duration (§30s§, §5m§, §1h§) or integer seconds; minimum §10s§, default §15m§.
- §material§: floating window vibrancy backdrop — §"glass"§ (macOS Liquid Glass / translucent), §"popover"§ (default macOS popover translucency), §"hud"§ (dark HUD obsidian material), or §"solid"§ (opaque panel surface). Vibrant panels automatically add a default frosted §surface§ veil (light white in Light mode, translucent dark in Dark mode) so black desktop windows never bleed straight through content.
- Optional backdrop tuning attributes on §<bar>§ (or root §panel§ props):
  - §opacity§ (0..1): controls surface veil concentration without fading text or child elements.
  - §background-tint§ / §backgroundTint§: custom veil color, semantic token (§"surface"§, §"surfaceCard"§), §"transparent"§, or §"light-dark(rgba(255,255,255,0.85), rgba(24,27,34,0.74))"§.
  - §blur-radius§ / §blurRadius§ (0..80 DIPs): controls backdrop blur strength (Gaussian backdrop blur in-surface and clear/regular Liquid Glass selection on macOS 26). Also supported on inner container nodes (§Column§ / §Row§ / §Box§).
- §<permissions>§:
  - §<network origin="https://api.example.com" />§ — exact scheme + host + effective port.
  - Wildcard subdomains are supported: §<network origin="https://*.example.com" />§ matches §app.example.com§ and §v2.api.example.com§ (not the bare apex §example.com§).
- §<inputs>§: §type§ can be §string§, §select§ (with §<option value="..." label="..."/>§), §number§, §boolean§, or §password§ (masked in UI and redacted in MCP read outputs by default).

---

### Declarative remote JSON (optional)

Declare §<permissions><network origin="https://api.example.com"/></permissions>§ and §<sources><source name="main" url="{{inputs.baseUrl}}/api/data" method="GET" timeout="15s" cache="5m" stale-if-error="true" refresh="1m" retries="1" network="auto"/></sources>§. Declare §baseUrl§ in §<inputs>§. Optional §credential§ references a matching §<credential id="...">§. See §bar_detail_schema§ → §manifest.sources§ for limits. Validate with §bar_check§ or §bar_detail_validate§, test with §bar_run§ and §mockFetch§.

Read §const s = $metrix.sources.main§ in render: §s.data§, §s.loading§, §s.refreshing§, §s.error§ (null or {kind,message,status}), §s.fetchedAt§ (epoch ms), §s.cached§, §s.stale§. Use §$metrix.sourceStatus(s,{lang:env.lang})§ for status and actions. §s.refresh({force:true})§ returns a shared Promise; §s.login()§ is available with a credential. The host starts and schedules these requests; do not fetch from render. Optional synchronous §transformSource(name,data)§ on the default export validates and transforms fresh and restored JSON; throw to reject a business error without replacing the cache. §$metrix.format§ provides §percent(ratio,digits)§, §quota(used,total,unit)§, §money(amount,currency,digits)§, §resetTime(epochMs,nowMs)§, §updatedAt(epochMs)§ plus §number(v,decimalsOrOpts)§, §compact(v,{lang,decimals})§ (§万/亿§ or §K/M/B/T§), §bytes(v,{base,decimals})§, §time(ts,opts)§, §dateTime(ts,opts)§, §relative(ts,{now,lang})§, §duration(ms,{lang})§ and §pad2(n)§. Timestamps accept seconds or milliseconds (§|v|<1e12§ means seconds); date/time formatters use a fixed UTC offset (§$metrix.tzOffset()§ returns seconds east of UTC, UTC+8=28800; opts.offset also accepts minutes, UTC+8=480) and never depend on sandbox Intl timezone data. See §docs/remote-sources.md§.

## 3. Script Lifecycle & §env§

Export default object:
- §async scheduled(env)§ (optional): runs on startup, §refresh§ timer, user refresh, and input/cookie updates. Call §$metrix.invalidate()§ when state updates.
- §render(env)§ returns §{ tray, panel, card, detail, detailChrome }§ synchronously. Home and the editor use the optional §card§, falling back to §panel§. Menu and desktop windows use §panel§. Preview Home with §bar_preview({surface:"card"})§. Give controls unique keys across outputs for MCP actions.
- The optional §detail§ becomes the full-window page opened by §$metrix.openDetail()§ (with optional §detailChrome§ mounting top bar tabs/actions and a bottom floating capsule dock). Without it the page shows §panel§, or §card§ for a card-only widget.
- §env§ fields:
  - §env.inputs§: typed map of resolved §<inputs>§ (§number§ parsed to number, §boolean§ to bool, others string).
  - §env.lang§: §"zh"§, §"en"§, §"ja"§, or §"ru"§. The live §$metrix.lang§ getter follows §SetLang§ and §$metrix.t(zh,en)§ localizes strings (Chinese when lang starts with §zh§; otherwise English, falling back to Chinese when §en§ is empty). §sourceStatus§ labels switch automatically.
  - §env.theme§: §"dark"§ or §"light"§.
  - §env.vibrancy§: boolean indicating whether desktop translucent material is active.
  - §env.platform§: §"darwin"§, §"windows"§, or §"linux"§.

---

## 3.5. Tray Spec & Menubar Icon Formats

§render(env)§ returns a §tray§ object that controls the macOS, Windows and Linux menu bar or tray item and the desktop status capsule.

§§§js
tray: {
  title: "12",                         // short menubar text (keep <= 12 chars)
  icon: TRAY_SVG,                      // see formats below
  iconTemplate: true,                  // macOS auto monochrome tinting (default true)
  tooltip: "Douban Daily Poster",
  menu: [{ label: "刷新", onClick: () => refresh() }]
}
§§§

### Optional desktop controls

Add §action: "toggle_desktop"§ only where the component needs it. Choose a keyed tray entry, an inline button or a switch. The switch reads the actual pin state. Its §change§ event sets a boolean, while a button or menu §click§ toggles it. The host handles the event for this component only. Omit custom callbacks on that control.

§§§js
tray: {title: "12", menu: [{key: "float-menu", label: "Desktop widget", action: "toggle_desktop"}]},
panel: h("Column", {padding: 12},
  h("Switch", {key: "float-switch", label: "Show on desktop", action: "toggle_desktop"})),
desktop: h("Text", {}, "12 tasks")
§§§

For a link-style button use §h("Button", {key:"float-button", variant:"ghost", action:"toggle_desktop"}, "Toggle desktop widget")§. For an installed component, §tray_set({id, desktopControl:"button"})§ or §"switch"§ adds a host control without source changes. Its default is §"off"§. Changing this option leaves the desktop pin state alone. The user chooses when to pin. SBA packages need §menuBar§ and §desktop§ in their windows, plus §panel§ for a panel control. Mobile and menu-only components cannot pin.

Check §tray_list§ or §menubar_show§ for §desktopSupported§, §desktopControl§ and §desktopPinned§. Use §bar_run§ or §bar_preview§ with §steps:[{key:"float-switch",event:"change",actionArg:true}]§ to simulate a pin in memory. For a real authored control, use §menubar_action§ with the same fields and §id§ on the writable desktop host. For explicit placement use §desktop_widget_set({id,enabled:true})§. Verify the window with §desktop_widget_list({id})§.

An authored desktop action in the menu or panel takes precedence over the configured host control, including when disabled. §desktopControl:"off"§ removes only the host control.

### Tray icon formats

§icon§ accepts five formats:
- **Kubai**: §"kubai:camera"§ or a style-qualified name like §"kubai:duotone:folder"§. The native tray uses a still PNG. The floating bar and in-app preview animate on hover.
- **Lucide name**: §"lucide:film"§ or §"film"§ (see §icon_catalog§).
- **Inline SVG**: a full §<svg ...>...</svg>§ string (recommended §viewBox="0 0 24 24"§). Prefer §stroke="currentColor"§ so non-template rendering follows the theme.
- **Data URL**: §"data:image/png;base64,..."§ / JPEG / WebP / GIF / SVG.
- **Remote image URL**: §"https://..."§ — loaded asynchronously with RAM + disk cache, so the UI never blocks.

§iconTemplate: true§ converts any raster/SVG source into an **alpha mask** that macOS tints automatically for light/dark menubars. Opaque logos (JPEG or solid-background PNG) are keyed against their corner background tone, so white or black backdrops become transparent. Set the manifest §icon§ attribute to a Lucide name for the app list; use §tray.icon§ for the rich menubar glyph.

### Preparing & previewing a tray icon
- §bar_icon_prepare§ — converts a Lucide §icon§ name, inline SVG, a local file (§filePath§), a remote §url§, or an existing §dataUrl§ into a 36px Retina PNG data URL plus a §previewPath§ PNG. Options: §template§ (default true), §size§ (16..128), §outputPath§.
- §bar_preview§ — renders §trayIconPath§ (36px PNG) and returns §trayIcon { kind, template, width, height, ok }§ alongside the panel screenshots.

---

### Task progress and local checkpoints

- Set §tray.progress§ to a number from 0 to 100 for a compact progress icon and percentage. Explicit §icon§ and §title§ override each default. Use §h("Progress", { value: 2, max: 5 })§ in the panel.
- Start with §bar_template_get({id:"task-board"})§. Declare §<permissions><task/></permissions>§. After saving, §bar_get§ returns §taskPath§ and §replyPath§. Run the local producer separately. Have it atomically replace the component's §task.json§ with a UTF-8 snapshot up to 64 KiB. Use one active run per component. The live host checks every 500 ms, including offline.
- §$metrix.task.read()§ returns null before the first snapshot, or its state with computed §progress§, §estimated§ and §submitted§. Require a fresh §runId§ per run, §completed§ count, §total§ or §steps§ array and §status§ of §running§, §waiting§, §completed§, §failed§ or §cancelled§. Optional §title§, §message§ and §data§ describe the job. With §stepStartedAt§ (epoch ms) and §stepDurationMs§, the estimate stops at 95% of the current step. Only a completed run reaches 100%.
- Example §mockTask§ for §bar_run§ or §bar_preview§ with that template: §{"runId":"demo","status":"waiting","completed":2,"total":5,"requestId":"review","params":{"limit":3,"descending":true}}§. Try §steps:[{key:"param:limit",actionArg:"2"},{key:"param:descending",actionArg:false},{key:"continue"}]§. Sandbox replies stay in memory.
- In a synchronous button callback, §$metrix.task.respond({runId,requestId,params})§ writes §reply.json§ once for a waiting checkpoint. Use a new §requestId§ for each checkpoint. Keep the same parameter names and types (string, number or boolean, up to 32). The producer waits for both IDs to match and validates values before continuing. A request with no parameters supports simple manual confirmation.

## 3.6. Panel Height & Image Transitions

Plain menus such as §panel: h("Column", { preferredWidth: 332, padding: 12 }, ...rows)§ automatically fit their content up to 512 DIPs and scroll beyond that. The available display area can further limit the window. A root with §fill§, §fillHeight§ or positive §grow§, or a panel containing §Scroll§, keeps its existing layout unless you request dynamic sizing. Set §dynamicHeight: false§ to keep the host's default height.

To choose your own limits, use §panel: h("Column", { dynamicHeight: true, minHeight: 120, maxHeight: 480, padding: 12 }, ...rows)§. Explicit dynamic sizing replaces the default 512 DIP cap. Each bound is optional and measured in DIPs. The minimum wins if the bounds conflict. Nested bounds affect only their own element.

§$ui.navStack§ accepts these settings on a page descriptor or in the stack options, with stack options taking precedence. A positive bound without a numeric §preferredHeight§, or §preferredHeight: "auto"§, enables dynamic height. With §dynamicHeight: true§ a numeric §preferredHeight§ only sets the initial size. §stableSize: true§ takes priority and keeps the height fixed.

To keep the same height while data changes, declare a fixed size on the panel root.

§§§js
panel: $ui.navStack(nav, routes, {
  preferredWidth: 336,
  preferredHeight: 512,   // the card fills this height
  stableSize: true,       // never shrink/grow on refresh; overflow scrolls
  padding: [10, 16, 16, 16],
  gap: 11,
  safeArea: true
})
§§§

- §preferredHeight§ alone already fixes the host window; §stableSize: true§ also makes the rendered card fill that height and scroll its content, so clicking refresh cannot change the menu footprint.
- Check §panelSize§ in §bar_check§, §bar_run§ and §bar_preview§ for §width§, §height§, §stable§, §dynamicHeight§ and any declared §minHeight§ or §maxHeight§. The preview's §measuredHeight§ excludes stage padding.
- For long pages, keep the same §preferredHeight§ on every route so switching pages does not resize the panel.

Images crossfade by default (220 ms) whenever their §src§ changes. Tune or disable it:
- §fadeMs: 320§ — custom crossfade duration.
- §contentTransition: false§ or §noTransition: true§ — switch instantly.
- §key: "poster:" + movie.id§ — a stable identity per image slot; without a key the slot is the image's order in the tree. A key also lets an uncached replacement keep the previous picture visible until the new one decodes.

---

## 4. Built-in UI Helpers: §h§ & §$ui§

§globalThis.h§ and §globalThis.$ui§ are pre-installed (you no longer need to define §h§ boilerplate; local §const h = ...§ still works cleanly if defined):
- §h(type, props, ...children)§ — automatically flattens nested arrays and skips §null§/§undefined§/§false§.
- §$ui.header({ icon, iconColor, iconBg, title, subtitle, badge, badgeTone, loading, onRefresh, actions })§ — standard header with tinted icon pill, status badge, and hoverable (optionally spinning) refresh button.
- §$ui.topBar({ icon, iconColor, title, subtitle, badge, badgeTone, externalURL, loading, onRefresh, actions })§ — Weather-bar 26px borderless top bar with muted icon, title/subtitle, optional external link, and spinning refresh button.
- §$ui.hero({ value, unit, label, secondary, icon, iconColor, iconSize, right, metrics, fontSize, fontWeight, letterSpacing, down })§ — Weather-bar light-weight 48px §tnum§ Hero with §contentTransition: { numeric: true }§, right icon/widget slot, and compact 12px §metrics§ strip.
- §$ui.rangeBar({ min, max, low, high, color, toColor, height, trackColor })§ & §$ui.rangeRow({ label, icon, tag, low, high, lowLabel, highLabel, min, max, color, toColor, active })§ — 4px min–max distribution bars.
- §$ui.segmented(opts)§ & §$ui.textSegmented(opts)§ — Segmented switchers; §textSegmented§ renders lightweight fine-text tabs with a 1.5px active underline and no heavy gray tray background.
- §$ui.chart(opts)§ & §$ui.trendChart(opts)§ — Native Paper & Ink trend chart preset with automatic summary header (selected series name, cumulative total, daily average), vertical grid, start/end dates, end dot, clickable legend series switching, and custom click popover (§renderTooltip§ or structured §tooltip§ breakdown).
- §$ui.staleError(message)§ — compact non-destructive top error bar preserving cached content.
- §$ui.iconButton({ icon, svg, tooltip, onClick, spin, color })§ — 26×26 hover/pressed icon button with optional spin animation.
- §$ui.card(props, ...children)§ — container defaulting to §background: "surfaceCard"§, 1px hairline §"border"§, §radius: 12§, §padding: 12§, §gap: 8§ (use sparingly on glass).
- §$ui.section(title, ...children)§ — muted 11px tracked section header + content column.
- §$ui.metric({ label, value, unit, delta, deltaTone, tone, mono, fontSize, fontWeight, down, sub })§ — tabular-numerals (§tnum§) KPI display with §contentTransition: { numeric: true }§ (auto-light 300 weight at §fontSize >= 36§).
- §$ui.colorTile(opts, ...children)§ (alias §$ui.tile§) & §$ui.tileGrid(items, cols = 2, opts)§ — rounded pastel or vibrant-gradient Bento card with optional clipped bottom-right watermark icon/SVG. Built-in Light/Dark adaptive §preset§ values: pastels (§"pink"§, §"cream"§, §"mint"§, §"lavender"§, §"sky"§, §"sand"§) and vivid gradients (§"blue-vivid"§, §"green-vivid"§, §"amber-vivid"§, §"rose-vivid"§, §"purple-vivid"§). Supports §watermarkIcon§ / §watermarkSvg§, §watermarkSize§, §watermarkOpacity§, §watermarkRotate§, §layout: "vertical" | "horizontal"§, §radius§, §onClick§, or custom §children§.
- §$ui.statGrid(items, cols = 2, { bordered, preset, radius, gap })§ — frameless §surfaceSubtle§ multi-column Bento grid (or colorful watermarked tiles when items pass §preset§ / §background§ / §gradient§ / §watermarkIcon§ / §watermarkSvg§); each item supports §{ label, value, unit, sub, tone, dot, pulse, icon, mono, onClick }§.
- §$ui.kv(label, value, { valueColor, badge, badgeTone, mono })§ — aligned key-value row with §tnum§ right value.
- §$ui.badge(text, tone, props)§ (supports §dot: true, dotAnimation: "pulse"|"ripple"|"dots"|"wave"|"orbit"|"blink"|"matrix"§) & §$ui.dot(color, pulseOrAnimOrOpts, size)§ & §$ui.dotAnim({ color, animation, count, size, speed })§
- §$ui.commandDot(resolvedField, opts?)§, §$ui.commandValue(resolvedField, opts?)§ & §$ui.commandFieldStrip(resolvedCmd, opts?)§ — generic host-styled return value & dot animation renderers driven by §$metrix.command.resolve(id, record?)§
- §$ui.gallery(items, props)§ — responsive image grid (container-width breakpoints via §columns§/§minColumnWidth§, §aspectRatio§, §gap§ tiers, §fit§, loading/error placeholders, and fullscreen lightbox), carousel, or horizontal strip.
- §$ui.list(items, props)§ — declarative structured list supporting §variant: "default" | "icon" | "colorCard" | "feed" | "table"§ (§density: "compact"|"standard"|"comfortable"§, pastel/vivid color cards with clipped §watermarkIcon§/§watermarkRotate§, forum feed rows with author/tags/stats, tabular §columns§/§cells§, built-in async §loading§/§refreshing§/§error§/§hasMore§/§loadingMore§/§onLoadMore§/§onRetry§, and empty state).
- §$ui.collectionView(opts)§ — multi-mode collection layout supporting §views: ["grid", "list", "cards", "icons", "table", "feed"]§ for shared §items§ (or 2 custom child views §gridView§/§listView§) with segmented view switcher, per-view configs (§grid§/§list§/§cards§/§icons§/§table§/§feed§), async states, §infinite§ + §onReachEnd§/§onLoadMore§, and scroll-offset & selection preservation.
- §$ui.cardGrid(items, props)§ — responsive multi-column card grid (§columns§/§minColumnWidth§, §variant: "card"|"subtle"|"outlined"|"colorCard"|"pastel"§, async §loading§/§refreshing§/§error§/§hasMore§/§onLoadMore§, data items or custom children).
- §$ui.categoryRail(opts)§ — two-way linked left category rail + right sectioned content (§categories§ with §badge§/§subtitle§/collapsible §group§, §sections§ with inline §content§ or ordered children, click-to-scroll + scroll-spy active highlight, narrow-screen top horizontal strip collapse; platform-managed or controlled via §activeCategory§ + §onSelect§).
- §$ui.cardRail(itemsOrOpts, props)§ / §$ui.hScroll§ — horizontal scrollable card row with next-card §peek§ hint; supports §variant: "rank"§ (leaderboard rows with §01§/§02§/§03§ badges & multi-row stacking via §rows§), §"image"§ (cover + title/subtitle/footer), §"overlay"§ (scrimmed overlay stat + tags), or custom children.
- §$ui.keyValue(itemsOrOpts, props)§ / §$ui.infoRow§ — structured key-value rows or responsive grid (§layout: "row"|"stacked"|"grid"§, §density§, §dividers§, §bordered§).
- §$ui.emptyState(opts)§ — unified empty state with icon badge, title, muted description, and optional CTA (§onAction§).
- §$ui.empty({ icon, title, subtitle, actionLabel, onAction })§ & §$ui.skeleton(linesOrPresetOrOpts, countOrOpts?)§ — 18 layout-matched presets: §lines§, §card§, §list§, §grid§, §hero§, §article§, §reply§, §comment§, §feedRow§, §post§, §feedCard§, §thread§, §detail§, §split§, §table§, §colorCard§, §cardRail§, §gallery§.
- §$ui.asyncView(opts, contentOrFn)§ — unified async state container deriving §loading§/§refreshing§/§stale§/§error§/§empty§ from explicit flags or a declarative §source§ (§$metrix.sources.main§); renders a skeleton on initial load, calm error/auth EmptyState with Retry/Login CTA, non-destructive refreshing pill + stale-error banner when cached content exists, and lazily evaluates §contentOrFn()§ only when renderable.
- §$ui.postCard(post, opts)§ — forum/feed post card with §Avatar§, author/role/OP/pinned/unread markers, title, excerpt, up to 4 tag pills, §Gallery§ media strip/grid, compact icon+§tnum§ §stats§, and optional pastel/vivid §preset§ or §compact§ mode.
- §$ui.commentList(comments, opts)§ — threaded discussion list with floor numbers, author avatars, OP/role badges, quoted blocks (§quote§), inline §media§, like counts, indented nested §replies§, §moreRepliesCount§ + §onExpandReplies§, initial §loading§ skeleton, and §hasMore§ + §onLoadMore§ pagination.
- §$ui.filterBar(opts)§ — composable search input (§search§/§onSearch§), channel/category §tabs§ (§Segmented§), §sortOptions§ (§Select§), view-mode switcher (§views§), and trailing §actions§.
- §$ui.authBanner(credIdOrStatus, opts)§ — credential status banner bound directly to a §credId§ (auto-reading §$metrix.credentials.status/explain§ and wiring §login§/§refresh§/§cancel§/§openSettings§) or an explicit status object (§ready§, §authenticating§, §expiringSoon§, §missing§, §pending_login§, §expired§, §error§).
- §$ui.capsule(items, opts)§ & §$ui.detailChrome(spec)§ — declarative builders for host Detail window chrome (§topCapsule§, §topActions§, §bottomCapsule§, §bottomActions§, §bottomStatus§), returned as top-level §detailChrome§ from §render(env)§.
- §$ui.footer(leftText, ...actions)§, §$ui.divider()§, §$ui.spacer()§

---

## 4.5. Multi-Level Navigation Stack (§$ui.createNav§ & §$ui.navStack§)

Menu bar panels support native multi-level drill-down (e.g. city/node/account list → detail map/chart sub-page → Back / §Esc§). Always use the built-in navigation primitives rather than ad-hoc booleans:

- §const nav = $ui.createNav("list")§ — stateful history stack with §nav.push(name, params)§, §nav.pop()§, §nav.replace(name, params)§, §nav.reset()§, §nav.canGoBack§, §nav.depth§, §nav.current§, §nav.params§ (auto-triggers §$metrix.invalidate()§).
- §$ui.navRow({ icon, iconPlain, iconColor, title, subtitle, value, active, onClick })§ — clickable drill-down §ListRow§ with trailing §chevron-right§ indicator.
- §$ui.navBar({ title, subtitle, backLabel, actions, onBack })§ — Weather-Bar-grade 26px borderless navigation header (hover-tinted §< 返回§ button + title/subtitle + right 26×26 §$ui.iconButton§ slot).
- §$ui.navStack(nav, routes, opts)§ — declarative stack container (§preferredWidth: 300§, optional §preferredHeight§ + §stableSize: true§ for a fixed menu footprint, §padding: [10, 16, 16, 16]§, §gap: 12§, §safeArea: true§). When a sub-page route returns a page descriptor §{ title, subtitle, backLabel, actions, body }§, §navStack§ automatically renders §$ui.navBar§ + §1px Divider§ and registers §Escape§ + §Back§ shortcuts so pressing §Esc§ or swiping Back pops one level before closing the OS flyout.

§§§js
const nav = $ui.createNav("list");
return {
  tray: { title: "BJ 19:24", icon: "lucide:globe" },
  panel: $ui.navStack(nav, {
    list: () => h("Column", { gap: 10 }, [
      $ui.topBar({ icon: "globe", title: "世界时钟" }),
      $ui.divider(),
      ...cities.map(c => $ui.navRow({
        icon: "sun", iconPlain: true, title: c.name, subtitle: c.tz, value: c.time,
        onClick: () => nav.push("map", { id: c.id })
      }))
    ]),
    map: ({ id }) => ({
      title: city.name,
      subtitle: city.region,
      backLabel: "返回",
      actions: [$ui.iconButton({ icon: "pin", onClick: pinCity })],
      body: [
        $ui.hero({ value: city.time, fontSize: 44, label: "白天", secondary: city.tz, icon: "sun", metrics: [...] }),
        $ui.divider(),
        $ui.worldMap({ height: 152, frameless: true, showDayNight: true, showSun: true, markers, onSelect: id => nav.replace("map", { id }) })
      ]
    })
  })
};
§§§

---

## 5. Styling Tokens & Aesthetic Conventions

### Semantic Theme Tokens (Adapt Automatically to Light / Dark / Glass)
Always prefer semantic tokens over hardcoded §#000000§ / §#FFFFFF§:
- **Surfaces**: §surface§, §surfaceCard§ (soft card on top of surface/glass), §surfaceElevated§ (raised active pill/card), §surfaceSubtle§, §surfaceHover§, §surfacePressed§
- **Text**: §text§, §textMuted§, §textFaint§
- **Semantic Accents & Soft Surfaces**: §accent§ / §accentSurface§, §success§ / §successSurface§, §warning§ / §warningSurface§, §danger§ / §dangerSurface§, §purple§ / §purpleSurface§, §cyan§ / §cyanSurface§, §neutral§ / §neutralSurface§
- **Pastel Bento Blocks (Auto Light/Dark)**: §pastelPink§, §pastelCream§, §pastelMint§, §pastelLavender§, §pastelSky§, §pastelSand§ (each with matching §*Border§ and §*Ink§ watermark tokens); vivid gradient stop pairs: §vividBlueFrom/To/Border§, §vividGreenFrom/To/Border§, §vividAmberFrom/To/Border§, §vividRoseFrom/To/Border§, §vividPurpleFrom/To/Border§.
- **Borders**: §border§, §borderStrong§, §transparent§
- Custom CSS colors also supported: §#RGB§, §#RGBA§, §#RRGGBB§, §#RRGGBBAA§, §rgb(r,g,b)§, §rgba(r,g,b,a)§.

### Rich Styling Props
- **Typography (§Text§)**: §fontSize§, §fontWeight§, §letterSpacing§, §font: "mono" | "sans"§, §fontFeatures: "tnum"§ (use §tnum§ for all numbers/timers/percentages!), §contentTransition: { numeric: true, down?: bool, morph?: bool }§, §textColor§, §textAlign§, §textShadow: { x, y, blur, color }§, §padding§, §singleLine§, §wrap§, §opacity§.
- **Containers (§Column§, §Row§, §Box§, §Scroll§)**: §preferredWidth§ (typically 300), §preferredHeight§ + §stableSize§ (fixed menu footprint; overflow scrolls), §padding§ (§n§, §[v,h]§, §[t,r,b,l]§), §safeArea: true§ (adds OS notch/bar insets), §gap§, §radius§ (scalar or §[tl,tr,br,bl]§), §wrap§, §clip§, §opacity§, §rotate§ (degrees), §scale§, §absolute§ + §top/right/bottom/left§, §borderWidth§ (scalar or §[t,r,b,l]§), §borderColor§, §borderStyle: "solid" | "dashed"§, §shadow: "sm" | "md" | { x, y, blur, spread, color }§, §gradient: { from, to, angle, stops, oklab }§, §hover§, §pressed§, §shortcuts: { "CmdOrCtrl+R": fn }§. Main-axis alignment accepts both §justify§ and React-style §justifyContent§ (§justify§ wins when non-empty); values §flex-start/start§, §center§, §flex-end/end§, §space-between/spaceBetween§, §space-around/spaceAround§ and §space-evenly/spaceEvenly§ are normalized (hyphen/camel case and case insensitive).

---

## 6. Supported VDOM Components

- **Layout**: §Column§, §Row§, §Box§, §Scroll§, §Spacer§, §Divider§.
- **Text & Media**:
  - §Text§, §Icon§ (§name§ from §icon_catalog§ or inline §svg§, optional §opacity§, static §rotate§/§scale§, or spin §keyframes§), §Image§ (§src: "https://..."§ or §"data:image/png;base64,..."§, optional §referer§ / §headers§, §width§, §height§, §radius§, §fit: "contain" | "cover"§, async cached with disk+RAM LRU).
  - For native motion use §h("Icon",{name:"kubai:camera",size:20,variant:"line",color:"textMuted",animation:"hover"})§. Modes: hover (default), loop (busy status only), none. Styles: line, duotone, color, soft. Search with §icon_catalog({library:"kubai",query:"camera"})§, preview with §kubai_preview({icon:"kubai:camera"})§. Button.icon and ListRow.icon accept qualified names.
- **Status & Visualization**:
  - §Badge§: §tone§ (§"accent"§|§"success"§|§"warning"§|§"danger"§|§"purple"§|§"cyan"§|§"neutral"§) auto-selects matched soft background + high-contrast text, §dot: true§, §dotAnimation§, §pulse§, optional §background§/§textColor§.
  - §StatusDot§: §color§, §size§ (4..16), §pulse: true§, §animation§ (§"none"§ | §"pulse"§ | §"ripple"§ | §"dots"§ | §"wave"§ | §"orbit"§ | §"blink"§ | §"matrix"§ | §"scanner"§ | §"twinkle"§ | §"bars"§), §count§ (dots/wave/orbit/matrix/scanner/twinkle/bars count), §speed§ (0.25..4.0), §animate§ (default true).
  - §PixelGrid§ (shorthand §$ui.pixelGrid(opts, ...children)§, or container prop §pattern: "blocks"|"shimmer"|"twinkle"|"scan"|"pulse"§): OpenCode-inspired geometric micro-square grid with alive motion (§motion§: §"shimmer"§ | §"twinkle"§ | §"scan"§ | §"pulse"§ | §"none"§, §cellSize§, §gap§, §cellRadius§, §color§, §accentColor§, §baseOpacity§, §peakOpacity§, §speed§, §fadeEdges§, §clearing§, §animate§). Automatically pauses when OS Reduce Motion is enabled.
  - §Progress§: §value§, §max§ (100), §height§, §style§ (§"solid"§ | §"gradient"§ | §"segmented"§ | §"matrix"§), §color§, §toColor§, §segments§, §animate§ (matrix shimmer).
  - §Ring§: circular progress ring — §value§, §max§ (100), §size§ (default 74), §thickness§, §style§ (§"solid"§ | §"gradient"§ | §"matrix"§), §color§, §toColor§, §label§, §sublabel§.
  - §Chart§ (shorthand §$ui.trendChart(opts)§ / §$ui.chart(opts)§): §type§ (§"line"§ | §"area"§ | §"bar"§ | §"sparkline"§ | §"trend"§), §height§, §curve: "monotone"§, §strokeWidth§, §labels§ / §xLabels§ (native start/end dates), §grid§ (§"vertical"§ | §"horizontal"§ | §"both"§ | §"blocks"§ | §"blocks-shimmer"§ | §"blocks-twinkle"§ | §"blocks-scan"§ | §{ style: "blocks", cellSize, gap, motion, speed, fillUnderCurve, fadeEdges }§ | §false§), §animate§ (boolean or §"shimmer"|"twinkle"|"scan"|"pulse"§ or §{ enabled, mode, speed, endDotPulse }§), §endDot§ (boolean or §{ radius, halo, pulse }§), §summary§ (default §true§ for §type: "trend"§ — auto-renders selected series name, cumulative total, and daily average), §legend§ (§"auto"§ | §true§ | §false§) + §seriesMode§ (§"switch"§ | §"focus"§ | §"toggle"§, clickable legend switches active series without needing a dropdown), §interactive§ (hover crosshair + click popover), §tooltips§ / §point.tooltip§ / §renderTooltip(ctx)§ (custom structured breakdown §{ title, value, items: [{ label, value, color, share }], footer }§ or full VDOM node), §valuePrefix§ / §valueSuffix§ / §unit§ / §decimals§ / §compactNumbers§, §xDomain§, §yDomain§, §referenceLine§ (§number§ or §{ value, color, label }§), §onSelect§, §onSeriesChange§, §series: [{ id, name, color, fill: { from, to }, points: [num | { x, y, label, tooltip }] }]§. Reference template: §usage-trend§.
  - §WorldMap§ (shorthand §$ui.worldMap(opts)§): offline native Natural Earth 1:110m world map — §style§ (§"dots"§ default staggered dot-matrix with per-dot solar day/night luminance, or §"vector"§ authentic Natural Earth 1:110m coastlines), §height§ (default 150), §frameless: true§ (transparent borderless glass integration), §showDayNight: true§ (real-time solar terminator), §showSun: true§ (subsolar marker), §showGrid§ (default §false§ for §dots§, §true§ for §vector§), §showCrosshair: true§, §utcMs§ (optional timestamp override), §markers: [{ id, lat, lon, label, active, pulse, color }]§, §arcs: [{ fromLat, fromLon, toLat, toLon, color }]§, §onSelect: id => ...§ (click any marker pin on the map).
- **Interactive Controls** (testable via MCP §bar_run§ / §bar_preview§ / §bar_detail_preview§ with §steps§ or §actionID§ + §actionArg§):
  - §Button§: §variant§ (§"primary"§ | §"danger"§ | §"soft"§ | §"ghost"§), §icon§, §disabled§, §onClick: () => ...§.
  - §Select§ / §$ui.select§ / §$ui.dropdown§: keyboard-accessible dropdown — §label§, §description§, §placeholder§, §value§, §options: [str | { value, label?, description?, disabled? }]§, §disabled§, §onChange: val => ...§. Current §value§ is enum-validated against §options§.
  - §RadioGroup§ / §$ui.radioGroup§ / §$ui.radio§: single-choice enum radio group — §label§, §description§, §value§, §options: [str | { value, label?, description?, disabled? }]§, §direction§ (§"vertical"§ | §"horizontal"§), §variant§ (§"list"§ | §"card"§), §disabled§, §onChange: val => ...§.
  - §Segmented§ / §$ui.segmented§ / §$ui.textSegmented§: §label§, §description§, §value§, §options: [str | { value, label?, disabled? }]§, §variant§ (§"filled"§ | §"text"§ | §"underline"§), §wrap§, §disabled§, §onChange: val => ...§.
  - §Switch§ / §$ui.switch§ / §$ui.toggle§: §checked§, §label§, §description§, §color§, §disabled§, §onChange: nextBool => ...§ (renders inline pill when unlabeled, or full-width setting row when §label§ is set).
  - §Stepper§ / §$ui.stepper§: compact numeric stepper (§−§ / value+unit / §+§) — §label§, §description§, §value§, §min§, §max§, §step§, §unit§, §disabled§, §onChange: nextNum => ...§.
  - §ListRow§: native clickable menu row — §icon§, §iconPlain: true§ (omit tinted box), §iconColor§, §iconBg§, §dot§, §dotAnimation§, §pulse§, §title§, §subtitle§, §value§, §valueColor§, §badge§, §badgeTone§, §shortcut§, §chevron§, §active§, §disabled§, §onClick: () => ...§.
  - §Input§ / §$ui.input§ and §TextArea§ / §$ui.textArea§: §label§, §description§, §placeholder§, §maxLength§, §disabled§, string §value§, §onChange§, §onSubmit§. §Input§ supports §type:"password"§; §TextArea§ supports §rows:1..12§ and Cmd+Enter submission.
  - §NumberInput§ / §$ui.numberInput§ and §Slider§ / §$ui.slider§: numeric §value§, §min§, §max§ (default 0..100), §step§, §description§, §unit§, §showValue§ (Slider), §disabled§, and §onChange(number)§.
  - §Checkbox§ / §$ui.checkbox§: §checked§, §label§, §description§, §disabled§, and §onChange(boolean)§.
  - §Table§ / §$ui.table§ accepts §columns:["name",{key:"count",label:"Count",align:"right",weight:1}]§ and §rows:[{id:"a",name:"A",count:2}]§ or cell arrays. Up to 12 columns and 200 rows. §onSelect(id)§ sends a string id (fallback zero-based index string). Set §selected§ to highlight it. §onSort(key)§ should sort rows in script and update §sortKey§ and §sortDesc§. §emptyText§ handles empty tables.

### Detail Page Development Loop (MCP)
1. Call §bar_detail_schema§ to inspect all Detail node types (§Split§, §Gallery§, §List§, §CollectionView§, §CardGrid§, §KeyValue§, §EmptyState§, §Skeleton§, §Markdown§, §RichText§, §Video§, §Select§, §RadioGroup§, §Segmented§, §Switch§, §Stepper§, etc.), props, layout modes (§centered§ | §split§ | §full§), and design tokens.
2. Declare §surfaces="panel,detail"§ and §detail-layout="centered|split|full"§ on §<bar>§, and return an independent §detail§ tree (plus optional §detailChrome§) from §render(env)§.
3. Call §bar_detail_validate§ to check schema, enum values, numeric bounds, and visual/contrast audit.
4. Call §bar_detail_preview§ (with §viewport: "desktop"§ and §viewport: "narrow"§, plus §steps§) or §bar_preview({ surface: "detail" })§ to inspect Light/Dark screenshots.
5. Call §bar_detail_snapshot§ to inspect a saved or live component's current Detail state, texts, and actions.

### Detail Shell Capsules, Async Split & Multi-Mode Collections
- **Top & Bottom Shell Capsules (§detailChrome§)**: Return §detailChrome: $ui.detailChrome({ topCapsule, topActions, bottomCapsule, bottomActions, bottomStatus })§ alongside §detail§ (or pass via root §chrome§ prop) to mount segmented pill switchers (§$ui.capsule(items, { value, onChange })§) and compact pill action buttons directly in the host Detail top bar and floating bottom dock. Add bottom scroll padding (~76–84 DIP) on scrollable panes when using a bottom dock.
- **Left-List + Right-Content Async §Split§**: Pass §detailKey§ (scopes right-pane scroll state per item), §detailLoading§ + §detailSkeleton§ (§"thread"§ / §"article"§ / §"detail"§), §detailRefreshing§ (non-destructive top pill), §detailError§ + §onRetry§, and §detailEmpty§ / §detailEmptyTitle§ so master-detail workspaces never block or lose scroll position.
- **Multi-Mode §List§ & §CollectionView§**: Switch a shared §items§ array cleanly across §cards§ (pastel color cards via §preset§ + clipped §watermarkIcon§/§watermarkRotate§/§watermarkOpacity§), §icons§ (tinted bordered icon rows), §feed§ (forum post rows with §author§/§avatar§/§timestamp§/§pinned§/§unread§/§tags§/§stats§), and §table§ (tabular §columns§ + §cells§), with built-in §loading§/§refreshing§/§error§/§hasMore§/§loadingMore§/§onLoadMore§/§onRetry§ and §infinite§ + §onReachEnd§. Reference showcase: §docs/examples/forum-hub.bar§.

§§§js
return {
  tray: { title: "广场 6", icon: "lucide:message-square" },
  panel: $ui.navStack(nav, routes, { preferredWidth: 348 }),
  detailChrome: $ui.detailChrome({
    topCapsule: $ui.capsule([
      { id: "all", label: "全部", badge: "6" },
      { id: "dev", label: "开发", icon: "code", badge: "2" }
    ], { value: state.channel, onChange: setChannel }),
    topActions: [{ id: "refresh", label: "刷新", icon: "refresh-cw", onClick: refresh }],
    bottomStatus: "第 1/6 帖 · 128 回复",
    bottomCapsule: $ui.capsule([
      { id: "cards", label: "色卡", icon: "layers" },
      { id: "icons", label: "图标", icon: "sparkles" },
      { id: "feed", label: "信息流", icon: "message-square" },
      { id: "table", label: "表格", icon: "sliders" }
    ], { value: state.viewMode, onChange: setViewMode }),
    bottomActions: [{ id: "like", label: "点赞", icon: "heart", badge: "42", active: liked, tone: liked ? "danger" : "", onClick: toggleLike }]
  }),
  detail: $ui.masterDetail({
    key: "forum-split", layout: "split", preferredWidth: 1140, preferredHeight: 700, sidebarWidth: 376,
    detailKey: selected.id, detailLoading: state.loading, detailSkeleton: "thread",
    detailRefreshing: state.refreshing, detailError: state.error, onRetry: refresh,
    sidebar: $ui.list(items, { variant: listVariant, selected: selected.id, columns, hasMore, onLoadMore, onSelect: pick }),
    detail: $ui.asyncView({ loading: false }, () => detailPane)
  })
};
§§§

Keep values in module state and update them in callbacks. Use unique §key§ props. Inspect §actions§ in §bar_check.preview§ or §bar_run§. Try §bar_template_get({id:"focus-plan"})§, then §bar_run§ or §bar_preview§ with its source and §steps:[{key:"task",event:"change",actionArg:"Write"},{key:"presets",event:"change",actionArg:"deep"},{key:"notify",actionArg:true},{key:"save"}]§. Up to 32 steps share one sandbox. §change§ includes §onSelect§. Other events are §click§, §submit§, §sort§ and §shortcut:Escape§. Use §bar_inputs_set({id,inputs})§ to persist declared XML settings separately.

§menubar_show§ lists live actions. §menubar_action({id,key,event,actionArg})§ invokes one in the running app with real effects. For unkeyed actions send §actionID§ and the exact §updatedAt§ from the current live snapshot. Live operations require the writable desktop MCP server.

---

## 7. Host APIs: Cookies, Storage & §$metrix§

- The Cookie manager appears for §<cookies/>§, cookie credentials, §$metrix.cookies§ use or existing cookies. A network origin alone keeps the section hidden. When a component depends on a session without calling the cookie API directly, declare §<cookies domain="example.com"/>§ alongside its network permission.
- **Web APIs**: §fetch§, §Headers§ (§getSetCookie()§), §Request§, §Response§, §URL§, §URLSearchParams§, §ReadableStream§, §AbortController§, timers, §console§, persisted §localStorage§.
- **Automatic Persistent §CookieJar§** (§<dataDir>/bars/<id>/cookies.json§, §0600§): captures §Set-Cookie§ headers automatically and attaches cookies on subsequent requests; manageable via UI ("Manage cookies") or MCP (§bar_cookies_set/get/clear§).
- **Unified Credential Provider (§<credentials>§ + Keychain Vault)**: Declare declarative auth rules so components never handle Cookie/302/WebView/retry boilerplate themselves:
  §§§xml
  <credentials>
    <credential id="token-hub" type="cookie" origin="https://token-hub.example.com" domains=".example.com" provider="webview" login-url="https://token-hub.example.com/bridge/credits">
      <invalidate status="401,403" />
      <invalidate redirect-host="login.example.com" />
      <invalidate content-type="text/html" body-contains="login" />
      <invalidate json-path="code" json-codes="401,UNAUTHENTICATED" />
      <recover replay="once" silent="true" />
    </credential>
  </credentials>
  §§§
  Legacy attributes (§refresh-on§, §ready-url-includes§, §ready-cookies§, §cookies§, §cookie-key§) remain supported. On invalidation (HTTP status, SSO 3xx §Location§ host, HTML login page, or JSON error code/missing field), the host performs single-flight recovery (hidden silent WebView first when §silent="true"§; background auto-refresh degrades quietly to §pending_login§ without focus-stealing popups; user cancel applies exponential backoff), isolates cookies strictly by domain/path, syncs §CookieJar§, and replays the original request once. Network errors never mark a valid credential expired. Scripts can call §$metrix.credentials§: §status(id?)§, §get(id?)§, §cookies(id)§, §cookie(id, name)§, §header(id)§, §set(id, payload)§, §await ensureReady(id?, opts?)§, §await refresh(id?, opts?)§, §await login(id?, opts?)§ (concurrent calls share one Promise), §cancel(id?)§, §history(id?, limit?)§, and §explain(id?)§. Assistants can inspect/manage via §cred_list§ / §cred_get§ / §cred_save§ / §cred_import§ / §cred_sync_cdp§ / §cred_login§ / §cred_cancel§ / §cred_history§ / §cred_explain§.
- **§$metrix§**:
  - Declare §<permissions><notifications/></permissions>§. In an action or scheduled callback use §await $metrix.notify({title:"Ready",body:"Build complete",id:"build",silent:true})§ with try/catch. Only title is required. Optional subtitle. Limits for id/title/subtitle/body are 64/120/160/1024 characters. The same id replaces a prior notification within the component. Users authorize under the component's Source section and the OS may ask separately. Desktop limit is one per component every 3 seconds. §bar_run§ and §bar_preview§ only return recorded §notifications§. §component_notify({id,title,body,subtitle,notificationID,silent})§ requests real delivery for an authorized saved component.
  - §$metrix.invalidate()§, §$metrix.openURL(url)§, §$metrix.openDetail()§, §$metrix.copy(text)§, §$metrix.log(...args)§
  - §$metrix.lang§ (live getter, §"zh"§/§"en"§) and §$metrix.t(zh, en)§: language-aware text; §SetLang§ updates both and §sourceStatus§ automatically. §$metrix.tzOffset()§ returns host offset in **seconds** east of UTC (UTC+8=28800).
  - §$metrix.zonedTime(ts, ianaZone)§ and §$metrix.format.inZone(ts, ianaZone, opts?)§: DST-aware IANA time zones resolved by host Go §time.LoadLocation§ (embedded §time/tzdata§, no sandbox Intl dependency). §zonedTime§ returns §{year, month, day, hour, minute, second, weekday, offsetSeconds, offsetMinutes, zone, abbreviation}§ (weekday 0=Sunday; offsets signed seconds/minutes east of UTC) or §null§ for an invalid zone. §inZone§ defaults to §YYYY-MM-DD HH:mm:ss§ and accepts §{seconds:false, timeOnly:true, dateOnly:true}§. Prefer these over hand-written fixed UTC offsets for cities (DST shifts New York between UTC-5 and UTC-4).
  - §$metrix.storage§: §get(k)§, §set(k, v)§, §delete(k)§, §clear()§, §keys()§, plus §getJSON(k, fallback)§ (missing or corrupt JSON returns §fallback§) and §setJSON(k, value)§ (§JSON.stringify§ then persist; §undefined§ removes the key, §null§ is stored).
  - §await $metrix.fetchJSON(url, init?)§: §fetch§ + JSON parsing; non-2xx throws an §Error§ with numeric §.status§, invalid JSON throws a readable error.
  - §$metrix.resource(key, { fetch, ttl, storageKey, minInterval })§: per-key SWR controller. Same §key§ returns the same instance; different keys are isolated. State is readable as §r.key§, §r.data§, §r.error§ (§{message,status}§ or null), §r.loading§, §r.updatedAt§ and a §r.state§ snapshot. §await r.load()§ serves fresh cache within §ttl§ otherwise revalidates; §r.refresh(force?)§ de-duplicates concurrent in-flight requests, honors §minInterval§ for non-forced calls, persists §{data,updatedAt}§ under §storageKey + ":" + key§ (default §sb_resource_v1§), restores it on creation, keeps old §data§ and records §error§ on failure, and resolves the controller (it never rejects). §r.clear()§ resets state and persisted cache. Detached refreshes are tracked by the host so §bar_run§/§bar_preview§ §steps§ wait for them before snapshot.
  - §$metrix.cookies§ (permission-checked): §get(url)§, §header(url)§, §set(url, name, value, opts?)§, §delete(url, name)§, §clear(url?)§
  - §$metrix.command§ (requires §<command id="..."/>§ permission): §async run(id, params?)§ -> §Record§ (§{id, commandId, t, trigger, params, ok, exitCode, durationMs, stdout, stderr, json, extracted, error}§), §latest(id)§, §history(id, limit?)§, §style(id)§ -> custom §DisplayStyle§, §resolve(id, record?)§ -> §ResolvedCommand§ (resolves §format§ templates, §valueMap§, §fallback§, §thresholds§ & dot animations configurable via §cmd_style_set§ / §cmd_save§)

§§§js
// Language + formatting
const title = $metrix.t("服务器", "Server");
const n = $metrix.format.number(1234567.5, 1);      // "1,234,567.5"
const ago = $metrix.format.relative(ts, { now: Date.now() });
const when = $metrix.format.dateTime(ts);            // fixed UTC+offset math
const ny = $metrix.format.inZone(ts, "America/New_York", { seconds: false }); // DST-aware
const nyParts = $metrix.zonedTime(ts, "America/New_York"); // offsetMinutes = -300 or -240

// JSON storage
$metrix.storage.setJSON("prefs", { theme: "dark" });
const prefs = $metrix.storage.getJSON("prefs", { theme: "light" });

// SWR resource (persisted, de-duplicated, isolated per key)
const posts = $metrix.resource("posts", {
  ttl: 60_000,
  storageKey: "sb_resource_v1",
  minInterval: 2_000,
  fetch: async () => $metrix.fetchJSON("https://api.example.com/posts"),
});
// in render: posts.loading ? skeleton : posts.error ? errorBox : posts.data
posts.load();          // safe to call from scheduled() or an action
// await posts.refresh(true);  // manual retry; resolves controller, no reject
§§§

---

## 8. Desktop Floating Widgets (MyGo 1.0 Frameless Windows)

Use §menu-only="true"§ on the §<bar>§ root for a desktop tray utility that should stay out of Home, desktop windows, floating bars and docks. Existing components keep their card fallback. The §platforms§ attribute lists supported systems or groups. Local commands and task files require a computer. Camera preview is a macOS menu-only capability. Inspect §availability§ in §bar_check§, §bar_list§ and §bar_get§ before setting placements.

Compatible cards can be pinned directly onto the desktop as a frameless, rounded, draggable floating window (powered by MyGo 1.0):

- **Reference Template**: Call §bar_template_get(id: "agy-resets-desktop")§ to inspect the flagship **AgyResets** desktop widget showcase (344×396, §material="glass"§, Paper & Ink Archival Data Palette, live API + offline sample fallback, interactive §12W/26W§ heatmap, and §$ui.navStack§ timeline drill-down).
- **Desktop placement** — After installing the SBA, call §desktop_widget_set§ with the returned local component ID.
- **Inspect & Manage Live Windows**:
  - §desktop_widget_list(onlyPinned?, id?)§ — list desktop pin states, geometry, materials (§"paper"§, §"vibrancy"§, §"glass"§), and live window bounds.
  - §desktop_widget_set(id, enabled?, width?, height?, x?, y?, resetPosition?, alwaysOnTop?, panel?, allWorkspaces?, clickThrough?, material?, opacity?, locked?, display?)§ — pin, unpin, resize, reposition, switch material/opacity, toggle click-through HUD or non-activating panel mode in real time.

---

## 9. SB Data Fabric (Dual UI + Data/Bridge Component)

Any §.bar§ component can simultaneously act as a **SB Data Fabric** provider by exporting §data()§ and named operation functions (§source§, §transform§, §router§, §sink§, §adapter§) inside §<script>§ (see §docs/examples/open-slum.bar§). Call §fabric_guide§ for the complete contract, §fabric_check§ (or §bar_check§, which reports §dataFabric§) to validate and dry-run operations with §mockFetch§, and §fabric_component_expose§ to wire a saved component into a Pipeline and/or local/LAN JSON, polled-SSE, or media-stream bridge in one step.
`
