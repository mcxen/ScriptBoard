# SB Data Fabric — Local Data Bridge, Factory & Routing Gateway

[组件详情与数据详情的交互方案](component-details.md) covers navigation, snapshots, and inspection state.

ScriptBoard acts as a **universal local middleware bridge (中间桥梁)**: complex SSO-protected web portals, smart-home APIs (e.g. Mi Home / 米家智能), internal dashboards, cameras, and AI providers are normalized once inside ScriptBoard (with automatic Cookie/WebView/CDP login refresh via `cred.Manager`, TTL caching, and redaction), then:

- **Partly visualized** as Dashboard cards, MenuBar popovers, or Floating widgets
- **Partly exposed** as clean local or private-LAN JSON APIs, live SSE device/event streams, raw video/media stream proxies, or optional protocol adapters (such as OpenAI).

```
Complex Web / API / Camera (with auto-refreshing Cookie/Token)
  -> source component (data())
  -> transform / privacy.filter / router (Pipeline)
  -> ProtocolAdapter mount:
       - http-json    (REST JSON or polled live SSE device stream)
       - stream-proxy (authenticated MJPEG / HLS / binary / SSE video & media bridge)
       - openai       (optional pluggable adapter in fabric/adapters/openai)
```

## 1. Domain-Agnostic Core (`src/internal/fabric/`)

Core `fabric` has **zero coupling** to OpenAI or any single product domain:

- `POST /mcp` — Control plane (`fabric_catalog`, `fabric_invoke`, `pipeline_*`, `fabric_adapter_*`, `fabric_traces`)
- `GET /v1/data` — Discoverable capability catalog (components, pipelines, protocol adapters)
- `GET|POST /v1/data/{component}/{operation}` — Single-component operation call with unified `{data, meta, error}` envelope
- `GET /v1/pipelines` — List pipelines
- `POST /v1/pipelines/{name}:run` — Execute declarative YAML/JSON pipeline
- `GET|POST /v1/pipelines/{name}:stream` — Unified SSE stream (`delta` / `done` / `error`)
- `GET /v1/pipelines/{name}/schema` — Input/output & step graph schema
- `GET /v1/traces` — Sanitized execution traces (never logs request bodies, cookies, or Authorization headers)

## 2. Pluggable Protocol Adapters & LAN Bridges (`FabricAdapterMount`)

Each mounted bridge/adapter declares its own isolated security boundary:

- `network`: `"loopback"` (default, `127.0.0.1` only) or `"lan"` (private RFC1918 LAN clients only; public IPs are always rejected with `403`)
- `auth`: `"key"` (default, Bearer API key required) or `"none"` (explicit opt-in unauthenticated read-only bridge scoped strictly to that single mount — ideal for Home Assistant, TVs, VLC, smart displays, and IoT consumers on your LAN!)

### Built-in Core Bridge Adapters
1. **`http-json`** — Expose any component operation or pipeline as:
   - Standard JSON endpoint (`rawData: true` to unwrap `{data, meta, error}` for downstream apps), OR
   - Live polled SSE device/event stream (`mode: "poll-sse"`, `pollIntervalMs: 3000`, `dedupe: true`), backed by host-managed auto-refreshing cookies!
2. **`stream-proxy`** — Bridge an authenticated upstream video/MJPEG/HLS/binary stream (`upstreamURL` or dynamic URL resolved by a pipeline + `credentialId` for automatic `cred.Manager` Cookie/Token injection & refresh) to a clean local or private-LAN URL, streaming chunks with zero full-body buffering and stripping upstream `Set-Cookie`/auth headers.

### Optional Pluggable Adapters
3. **`openai`** (`src/internal/fabric/adapters/openai/`) — Completely decoupled optional adapter that only activates `/v1/models` and `/v1/chat/completions` when explicitly mounted in `FabricSettings.Adapters` with `protocol: "openai"` and its own `config`.

## 2.5 组件内交互控制与参数表单

- **卡片 / 菜单直接触发**：在 `render()` 的 `actions` 或 `menu` 项使用 `action: "fabric:self/<operation>"` 与 `params: {...}`，用户点击时宿主单次调用本组件的 `data()` 操作，并将当前组件 `vars` 作为 `ctx.vars` 传入。完成后刷新卡片只读数据源并弹出结果 Toast。详见 `docs/development.md` 的「卡片与菜单的一次性触发动作」。
- **Data Detail 参数表单**：`OperationSpec` 支持可选 `inputFields`（字段定义同组件输入参数），在「数据详情」页为写操作（`sink`）或声明了字段的操作生成可视化表单与「执行操作」按钮。调用时把表单值作为 `input`、当前组件参数作为 `ctx.vars` 一次性传入，不写入持久化配置。

## 3. Roadmap / TODO

- [ ] **数据网关加速层与网页数据平滑缓存（Acceleration & Smoothing Cache Layer）**
  - **指定区域持久化缓存（Named Cache Zones）**：支持按业务域将抓取与归一化后的结果缓存至 ScriptBoard 指定存储区域（如 `<dataDir>/fabric-zones/<zone>/`，支持自定义容量、TTL 与淘汰策略），既供 UI 瞬时渲染也供下游网关毫秒级响应。
  - **网页数据平滑与增量合并（Partial Caching & Incremental Smoothing）**：针对高延迟、翻页多或偶发抖动的复杂网页/论坛接口（例如监控论坛帖子与评论区），支持「热点字段短 TTL + 历史评论区长缓存 / 增量分页合并 / Stale-While-Revalidate 后台静默刷新」，平滑上游波动并显著降低响应延迟。
  - **分区预热与后台调度（Zone Pre-warming & Background Refresh）**：结合定时拉取与变更检测，在无请求时后台平滑更新缓存区，下游读取直接命中本地加速层。
- [ ] **原生 WebView 数据取数源（WebView XHR / DOM Extractor Source）**
  - 在现有 `cred.Manager` 静默 WebView 续期能力基础上，将原生 WebView（`WKWebView` / `WebView2`）抽象为按需唤醒的 `webview` 数据源，支持拦截 SPA 页面 XHR/Fetch 原始 JSON 或执行受限 `evaluate()` 抽取渲染后 DOM，结果直接写入 Named Cache Zone，实现「直连快路径 + WebView 破防层 + 平滑缓存区」三层协同。

