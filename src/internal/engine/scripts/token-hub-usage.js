// TokenHub 周期额度组件（UI + SB Data Fabric 双能力组件）：
// 1. 通过 meta() + render(ctx) 提供首页卡片与菜单栏额度展示
// 2. 通过 data() + quota() + normalize() 向 /v1/data/token-hub-usage/* 和 Pipeline 提供统一额度数据
let EN = false;
const t = (zh, en) => (EN ? en : zh);

const DEFAULT_ENDPOINT = "https://token-hub.alibaba-inc.com/bridge/usage/credits";

export function data() {
  return {
    id: "token-hub-usage",
    version: "1.0.0",
    description: "TokenHub 周期额度和用量数据源与标准化组件",
    credentials: [
      {
        id: "token-hub",
        name: "TokenHub",
        type: "cookie",
        origin: "https://token-hub.alibaba-inc.com",
        provider: "webview",
        loginUrl: "https://token-hub.alibaba-inc.com/bridge/usage",
        invalidate: [
          { status: [401, 403] },
          { redirectHosts: ["login.alibaba-inc.com"] },
        ],
      },
    ],
    operations: {
      quota: {
        kind: "source",
        description: "TokenHub 周期额度和用量",
        outputSchema: "tokenhub.quota.v1",
        cache: { ttlSeconds: 30 },
        credentials: ["token-hub"],
        inspect: {
          defaultView: "items",
          metrics: [
            { label: "Remaining", path: "remaining", format: "number", tone: "success" },
            { label: "Used", path: "used", format: "number" },
            { label: "Total", path: "total", format: "number" },
            { label: "Left", path: "remainingRatio", format: "percent", tone: "accent" },
          ],
          items: {
            path: "models",
            title: "id",
            value: "used",
            meta: "limit",
          },
          filterFields: ["id"],
        },
      },
      normalize: {
        kind: "transform",
        description: "将 TokenHub 原始额度转换为统一 ai.quota.v1 结构",
        inputSchema: "tokenhub.quota.v1",
        outputSchema: "ai.quota.v1",
        inspect: {
          defaultView: "items",
          metrics: [
            { label: "Remaining", path: "remaining", format: "number", tone: "success" },
            { label: "Used", path: "used", format: "number" },
            { label: "Total", path: "total", format: "number" },
            { label: "Left", path: "remainingRatio", format: "percent", tone: "accent" },
          ],
          items: {
            path: "models",
            title: "id",
            value: "used",
            meta: "limit",
          },
          filterFields: ["id"],
        },
      },
    },
  };
}

export function normalize(input, context) {
  const root = input && input.data && typeof input.data === "object" ? input.data : (input || {});
  const total = Number(root.total ?? root.limit ?? root.quota ?? root.creditsTotal ?? 0) || 0;
  const used = Number(root.used ?? root.consumed ?? root.creditsUsed ?? 0) || 0;
  const hasRem = root.remaining != null || root.credits != null || root.balance != null;
  const rawRem = hasRem ? Number(root.remaining ?? root.credits ?? root.balance ?? 0) : Math.max(0, total - used);
  const remaining = isFinite(rawRem) ? Math.max(0, rawRem) : 0;
  const effectiveTotal = total > 0 ? total : used + remaining;
  const models = Array.isArray(root.models)
    ? root.models
        .filter((m) => m && (m.id || m.name))
        .map(({ id, name, used: mUsed, limit, supportsVision }) => {
          const out = {
            id: id || name,
            used: Number(mUsed || 0),
          };
          if (limit != null) out.limit = Number(limit);
          if (typeof supportsVision === "boolean") out.supportsVision = supportsVision;
          return out;
        })
    : [];
  return {
    provider: "token-hub",
    total: effectiveTotal,
    used,
    remaining,
    remainingRatio: effectiveTotal > 0 ? remaining / effectiveTotal : 0,
    models,
  };
}

export async function quota(input, context) {
  const endpoint =
    (input && input.endpoint) ||
    (context && context.vars && context.vars.endpoint) ||
    DEFAULT_ENDPOINT;
  const resp = await fetch(endpoint, { headers: { Accept: "application/json" } });
  if (!resp.ok) {
    throw new Error(`TokenHub HTTP ${resp.status}`);
  }
  const raw = await resp.json();
  return normalize(raw, context);
}

export function meta(a) {
  EN = !!a && a.lang === "en";
  return {
    name: t("TokenHub 额度", "TokenHub Quota"),
    description: t(
      "监控 TokenHub 周期剩余额度与模型消耗，同时作为 SB Data Fabric 数据源服务网关路由",
      "Monitor TokenHub cycle credits and model usage, also serving SB Data Fabric routing"
    ),
    version: "1.0.0",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "gauge",
    category: "network",
    menubar: true,
    vars: [
      {
        key: "endpoint",
        type: "string",
        label: t("额度接口地址", "Quota Endpoint"),
        default: DEFAULT_ENDPOINT,
        placeholder: DEFAULT_ENDPOINT,
        options: [
          { value: DEFAULT_ENDPOINT, label: t("默认 TokenHub", "Default TokenHub") },
        ],
      },
    ],
    credentials: [
      {
        id: "token-hub",
        name: "TokenHub",
        type: "cookie",
        origin: "https://token-hub.alibaba-inc.com",
        provider: "webview",
        loginUrl: "https://token-hub.alibaba-inc.com/bridge/usage",
        invalidate: [
          { status: [401, 403] },
          { redirectHosts: ["login.alibaba-inc.com"] },
        ],
      },
    ],
    sources: {
      quota: "{endpoint}",
    },
  };
}

function fmtNum(n) {
  if (typeof n !== "number" || !isFinite(n)) return "--";
  if (n >= 1000000) return (n / 1000000).toFixed(2) + "M";
  if (n >= 1000) return (n / 1000).toFixed(1) + "K";
  return String(Math.round(n * 10) / 10);
}

export function render(ctx) {
  const raw = ctx && ctx.sources ? ctx.sources.quota : null;
  if (!raw || raw.error) {
    return {
      title: t("TokenHub 额度", "TokenHub Quota"),
      layout: { title: "show" },
      big: "--",
      sub: raw && raw.error ? String(raw.error) : t("请先在凭据管理中登录 TokenHub", "Sign in to TokenHub in Credentials"),
      menubar: { text: "TH --" },
      lines: [],
      chart: null,
    };
  }
  const norm = normalize(raw, ctx);
  const pct = norm.total > 0 ? Math.round((norm.remaining / norm.total) * 100) : 0;
  const lines = [
    { label: t("已用", "Used"), value: fmtNum(norm.used) },
    { label: t("总额", "Total"), value: fmtNum(norm.total) },
    { label: t("剩余占比", "Remaining"), value: `${pct}%` },
  ];
  for (let i = 0; i < Math.min(norm.models.length, 4); i++) {
    const m = norm.models[i];
    lines.push({ label: m.id, value: fmtNum(m.used) });
  }
  return {
    title: t("TokenHub 额度", "TokenHub Quota"),
    layout: { title: "show" },
    big: fmtNum(norm.remaining),
    sub: t(`剩余 ${pct}% · ${norm.models.length} 个模型`, `${pct}% left · ${norm.models.length} models`),
    menubar: { text: `TH ${pct}%` },
    lines,
    chart: null,
  };
}
