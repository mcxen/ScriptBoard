// Magpie 供应商额度监控（社区/本地卡片）：
// 通过本地 Magpie 网关（默认 http://127.0.0.1:3425）监控各订阅窗口剩余额度、余额、重置时间、实时并发与 30 日用量。
// API 协议来自开源项目 yetone/magpie（GET /v1/magpie/quotas?kept=1, /api/hello, /v1/magpie/usage, /v1/magpie/concurrency）。
let EN = false;
const t = (zh, en) => (EN ? en : zh);

export function meta(a) {
  EN = !!a && a.lang === "en";
  return {
    name: t("Magpie 额度", "Magpie Quotas"),
    description: t(
      "监控本地 Magpie AI 网关的各供应商订阅窗口、余额、重置时间与 30 日调用统计",
      "Monitor local Magpie AI gateway provider quota windows, balances, reset times, and 30d usage"
    ),
    version: "1.0.1",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "gauge",
    menubar: true,
    dims: [
      {
        key: "view",
        label: t("视图", "View"),
        options: [
          { value: 0, label: t("额度进度", "Quota Bars") },
          { value: 1, label: t("账号明细", "Accounts") },
          { value: 2, label: t("网关状态", "Gateway") },
        ],
      },
    ],
    vars: [
      {
        key: "gateway",
        type: "string",
        label: t("网关地址", "Gateway Origin"),
        default: "http://127.0.0.1:3425",
        placeholder: "http://127.0.0.1:3425",
        help: t("支持本机或远程 Magpie 地址（如 http://127.0.0.1:3425 或 http://host:port/v1/）", "Local or remote Magpie URL (e.g. http://127.0.0.1:3425 or http://host:port/v1/)"),
      },
      {
        key: "apiKey",
        type: "password",
        label: t("网关密钥", "Gateway Key"),
        default: "",
        placeholder: "magpie",
        help: t("远程或受限网关密钥（本机回环可留空）", "Optional Bearer token for remote/restricted gateway"),
      },
    ],
    sources: {
      quotas: {
        url: "{gateway}/v1/magpie/quotas?kept=1",
        headers: { Authorization: "Bearer {apiKey}" },
        fallbacks: [
          "{gateway}/magpie/quotas?kept=1",
          "{gateway}magpie/quotas?kept=1",
          "{gateway}v1/magpie/quotas?kept=1",
        ],
      },
      hello: {
        url: "{gateway}/api/hello",
        headers: { Authorization: "Bearer {apiKey}" },
        fallbacks: ["{gateway}api/hello"],
      },
      usage: {
        url: "{gateway}/v1/magpie/usage",
        headers: { Authorization: "Bearer {apiKey}" },
        fallbacks: [
          "{gateway}/magpie/usage",
          "{gateway}magpie/usage",
          "{gateway}v1/magpie/usage",
        ],
      },
      concurrency: {
        url: "{gateway}/v1/magpie/concurrency",
        headers: { Authorization: "Bearer {apiKey}" },
        fallbacks: [
          "{gateway}/magpie/concurrency",
          "{gateway}magpie/concurrency",
          "{gateway}v1/magpie/concurrency",
        ],
      },
    },
    live: { sources: ["concurrency"], every: 15 },
  };
}

function pad2(n) {
  return n < 10 ? "0" + n : String(n);
}

function clampPct(n) {
  if (typeof n !== "number" || !isFinite(n)) return 0;
  if (n < 0) return 0;
  if (n > 100) return 100;
  return n;
}

function fmtPct(n) {
  if (typeof n !== "number" || !isFinite(n)) return "--";
  const r = Math.round(n * 10) / 10;
  return Math.abs(r - Math.round(r)) < 0.05 ? String(Math.round(r)) : r.toFixed(1);
}

function fmtCost(n) {
  if (typeof n !== "number" || !isFinite(n)) return "--";
  if (n >= 100) return "$" + n.toFixed(0);
  if (n >= 10) return "$" + n.toFixed(1);
  return "$" + n.toFixed(2);
}

function fmtTokens(n) {
  if (typeof n !== "number" || !isFinite(n)) return "--";
  if (n >= 1000000) return (n / 1000000).toFixed(1) + "M";
  if (n >= 1000) return (n / 1000).toFixed(1) + "K";
  return String(Math.round(n));
}

function formatRelative(iso, nowMs) {
  if (!iso) return "--";
  const ts = Date.parse(iso);
  if (isNaN(ts)) return "--";
  const deltaSec = Math.round((ts - nowMs) / 1000);
  const absSec = Math.abs(deltaSec);
  if (absSec < 45) return t("刚刚", "now");
  const units = [
    { s: 86400, zh: "天", en: "d" },
    { s: 3600, zh: "小时", en: "h" },
    { s: 60, zh: "分钟", en: "m" },
  ];
  for (let i = 0; i < units.length; i++) {
    if (absSec >= units[i].s) {
      const n = Math.max(1, Math.round(absSec / units[i].s));
      if (deltaSec >= 0) return EN ? `${n}${units[i].en}` : `${n}${units[i].zh}后`;
      return EN ? `${n}${units[i].en} ago` : `${n}${units[i].zh}前`;
    }
  }
  return t("1分钟", "1m");
}

function formatLocalClock(iso, tzOff, nowMs) {
  if (!iso) return "--";
  const ts = Date.parse(iso);
  if (isNaN(ts)) return "--";
  const d = new Date(ts + (tzOff || 0) * 1000);
  const n = new Date(nowMs + (tzOff || 0) * 1000);
  const sameDay =
    d.getUTCFullYear() === n.getUTCFullYear() &&
    d.getUTCMonth() === n.getUTCMonth() &&
    d.getUTCDate() === n.getUTCDate();
  if (sameDay) return pad2(d.getUTCHours()) + ":" + pad2(d.getUTCMinutes());
  return pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate()) + " " + pad2(d.getUTCHours()) + ":" + pad2(d.getUTCMinutes());
}

function windowRemaining(w) {
  if (!w) return 0;
  if (typeof w.remaining === "number" && isFinite(w.remaining)) return clampPct(w.remaining);
  if (typeof w.used === "number" && isFinite(w.used)) return clampPct(100 - w.used);
  return 0;
}

function isPercentWindow(w) {
  return !!(w && !w.text && !w.unlimited && w.balance == null);
}

function mainWindows(card) {
  const ws = Array.isArray(card && card.windows) ? card.windows : [];
  const main = ws.filter((w) => !w.aside);
  return main.length > 0 ? main : ws;
}

function primaryWindow(card) {
  const ws = mainWindows(card);
  if (ws.length === 0) return null;
  const pct = ws.filter(isPercentWindow);
  if (pct.length === 0) return ws[0];
  let best = pct[0];
  let bestRem = windowRemaining(best);
  for (let i = 1; i < pct.length; i++) {
    const r = windowRemaining(pct[i]);
    if (r < bestRem) {
      best = pct[i];
      bestRem = r;
    }
  }
  return best;
}

function minRemaining(card) {
  const ws = mainWindows(card).filter(isPercentWindow);
  if (ws.length === 0) return null;
  let m = 100;
  for (let i = 0; i < ws.length; i++) {
    const r = windowRemaining(ws[i]);
    if (r < m) m = r;
  }
  return m;
}

// Archival Data Palette colors (Paper & Ink)
function archivalColor(rem, hasError) {
  if (hasError) return "#B84A4A";
  if (rem == null) return "#23537A";
  if (rem <= 10) return "#B84A4A";
  if (rem <= 30) return "#C26D2D";
  return "#2A7B62";
}

function shortIdentity(card) {
  const raw = String((card && (card.alias || card.user || card.plan)) || "");
  if (!raw) return "";
  const at = raw.indexOf("@");
  if (at > 0) {
    const prefix = raw.slice(0, at);
    return prefix.length > 14 ? prefix.slice(0, 12) + "…" : prefix;
  }
  return raw.length > 16 ? raw.slice(0, 14) + "…" : raw;
}

function shortTag(provider, name) {
  const p = String(provider || "").toLowerCase();
  const map = {
    codex: "CDX",
    claude: "CLD",
    workbuddy: "WB",
    copilot: "CPL",
    zcode: "ZC",
    antigravity: "AGY",
    gemini: "GEM",
    deepseek: "DS",
    openrouter: "OR",
    moonshot: "KIMI",
  };
  if (map[p]) return map[p];
  const raw = String(name || provider || "MGP").replace(/[^A-Za-z0-9]/g, "");
  return (raw.slice(0, 3) || "MGP").toUpperCase();
}

export function render(ctx) {
  EN = ctx && ctx.lang === "en";
  const nowMs = (ctx && ctx.now) || Date.now();
  const tzOff = (ctx && ctx.tzOffset) || 0;
  const qSrc = ctx && ctx.sources && ctx.sources.quotas;
  const helloSrc = ctx && ctx.sources && ctx.sources.hello;
  const usageSrc = ctx && ctx.sources && ctx.sources.usage;
  const concSrc = ctx && ctx.sources && ctx.sources.concurrency;
  const rawGateway = String((ctx && ctx.vars && ctx.vars.gateway) || "http://127.0.0.1:3425").trim().replace(/\/+$/, "");
  const gatewayUrl = rawGateway.replace(/\/v1$/i, "") || "http://127.0.0.1:3425";

  if (!qSrc || qSrc.error || !Array.isArray(qSrc.data)) {
    const errMsg = (qSrc && qSrc.error) || t(`无法连接 ${gatewayUrl}`, `Cannot reach ${gatewayUrl}`);
    if (typeof log === "function") log("[error] " + gatewayUrl + " -> " + errMsg);
    return {
      title: t("Magpie 额度", "Magpie Quotas"),
      icon: "gauge",
      big: "--",
      sub: t("Magpie 未连接", "Magpie unreachable"),
      lines: [String(errMsg)],
      chart: null,
      layout: { title: "show" },
    };
  }
  if (typeof log === "function") log("OK " + gatewayUrl + " -> " + qSrc.data.length + " accounts");

  const cards = qSrc.data;
  const active = cards.find((c) => c.last) || cards[0] || null;
  const version = helloSrc && !helloSrc.error && helloSrc.version ? String(helloSrc.version) : "";
  const activeReq = concSrc && !concSrc.error && typeof concSrc.requests === "number" ? concSrc.requests : 0;
  const usageCalls = usageSrc && !usageSrc.error && typeof usageSrc.calls === "number" ? usageSrc.calls : null;
  const usageCost = usageSrc && !usageSrc.error && typeof usageSrc.cost === "number" ? usageSrc.cost : null;
  const usageTokens = usageSrc && !usageSrc.error && typeof usageSrc.input === "number"
    ? (usageSrc.input + (usageSrc.output || 0))
    : null;

  let big = "--";
  let sub = t("暂未配置供应商", "No providers configured");
  let trayTitle = "--";
  if (active) {
    const pw = primaryWindow(active);
    const who = shortIdentity(active);
    const label = (active.name || active.provider || "") + (active.plan ? " · " + active.plan : "");
    if (pw && isPercentWindow(pw)) {
      const rem = windowRemaining(pw);
      big = fmtPct(rem) + "%";
      trayTitle = shortTag(active.provider, active.name) + " " + Math.round(rem) + "%";
      sub = label + (who ? " (" + who + ")" : "") + " · " + pw.name + " · " + formatRelative(pw.resetsAt, nowMs);
    } else if (pw && pw.balance != null) {
      big = String(pw.balanceText || pw.balance);
      trayTitle = big.slice(0, 10);
      sub = label + (who ? " · " + who : "");
    } else if (active.balance) {
      big = String(active.balance);
      trayTitle = big.slice(0, 10);
      sub = label + (who ? " · " + who : "");
    } else {
      sub = label;
    }
  }

  const lowCount = cards.filter((c) => {
    const r = minRemaining(c);
    return (r != null && r <= 30) || !!c.error;
  }).length;

  const stats = [
    { label: t("账号", "Accounts"), value: String(cards.length) },
    { label: t("低额度", "Low ≤30%"), value: String(lowCount) },
    { label: t("并发", "In-Flight"), value: String(activeReq) },
  ];
  if (usageCost != null && usageCost > 0) {
    stats.push({ label: t("30日估算", "30d Cost"), value: fmtCost(usageCost) });
  } else if (usageCalls != null) {
    stats.push({ label: t("30日请求", "30d Calls"), value: String(usageCalls) });
  }

  const view = (ctx && ctx.view && ctx.view.view) || 0;
  let outChart = null;
  let outProgressBar = null;

  if (view === 1) {
    const rows = [];
    for (let i = 0; i < cards.length; i++) {
      const c = cards[i];
      const ws = mainWindows(c);
      const who = shortIdentity(c) || c.plan || "--";
      if (c.kind === "balance" && c.balance && ws.length === 0) {
        rows.push([
          (c.last ? "● " : "") + (c.name || c.provider),
          who,
          t("余额", "Balance"),
          String(c.balance),
          c.error ? t("异常", "Error") : "--",
        ]);
        continue;
      }
      if (ws.length === 0) {
        rows.push([
          (c.last ? "● " : "") + (c.name || c.provider),
          who,
          "--",
          c.error ? t("异常", "Error") : "--",
          "--",
        ]);
        continue;
      }
      for (let j = 0; j < ws.length; j++) {
        const w = ws[j];
        const val = isPercentWindow(w)
          ? (fmtPct(windowRemaining(w)) + "%")
          : (w.balance != null ? String(w.balanceText || w.balance) : String(w.display || "--"));
        const rst = w.resetsAt ? formatLocalClock(w.resetsAt, tzOff, nowMs) : (w.runsOutAt ? formatLocalClock(w.runsOutAt, tzOff, nowMs) : "--");
        rows.push([
          (c.last && j === 0 ? "● " : "") + (c.name || c.provider),
          who,
          String(w.name || "--"),
          val,
          rst,
        ]);
      }
    }
    outChart = {
      type: "table",
      table: {
        searchable: true,
        compact: 5,
        striped: true,
        columns: [
          { title: t("供应商", "Provider"), align: "left", format: "text", width: 2 },
          { title: t("账号", "Account"), align: "left", format: "text", width: 2 },
          { title: t("窗口", "Window"), align: "left", format: "text", width: 2 },
          { title: t("剩余/余额", "Left"), align: "right", format: "badge", width: 2 },
          { title: t("重置", "Reset"), align: "right", format: "text", width: 2 },
        ],
        rows: rows,
      },
    };
  } else if (view === 2) {
    const kvItems = [
      {
        label: "Magpie",
        value: version ? "v" + version : t("在线", "Online"),
        sub: gatewayUrl,
        status: "ok",
      },
      {
        label: t("实时并发", "In-Flight Requests"),
        value: String(activeReq),
        sub: concSrc && concSrc.waiting ? t(`排队 ${concSrc.waiting}`, `${concSrc.waiting} waiting`) : t("空闲或直通中", "Gateway active"),
        status: activeReq > 0 ? "info" : "ok",
      },
      {
        label: t("30 日调用", "30d Requests"),
        value: usageCalls != null ? String(usageCalls) : "--",
        sub: usageTokens != null ? fmtTokens(usageTokens) + " tokens" : "",
        status: "info",
      },
      {
        label: t("30 日估算成本", "30d API Cost"),
        value: usageCost != null ? fmtCost(usageCost) : "--",
        sub: usageSrc && usageSrc.credits ? `${Math.round(usageSrc.credits)} credits` : "",
        status: "info",
      },
    ];
    for (let i = 0; i < cards.length; i++) {
      const c = cards[i];
      const pw = primaryWindow(c);
      const rem = pw && isPercentWindow(pw) ? windowRemaining(pw) : null;
      const val = rem != null ? `${fmtPct(rem)}%` : (c.balance || (pw && pw.display) || "--");
      kvItems.push({
        label: (c.name || c.provider) + (c.plan ? " · " + c.plan : ""),
        value: val,
        sub: shortIdentity(c) + (pw && pw.resetsAt ? " · " + formatRelative(pw.resetsAt, nowMs) : ""),
        badge: c.last ? t("当前", "ACTIVE") : "",
        status: c.error ? "err" : (rem != null && rem <= 10 ? "err" : (rem != null && rem <= 30 ? "warn" : "ok")),
      });
    }
    outChart = { type: "kv", kv: kvItems };
  } else {
    const items = [];
    for (let i = 0; i < cards.length; i++) {
      const c = cards[i];
      const ws = mainWindows(c).filter(isPercentWindow);
      const who = shortIdentity(c);
      for (let j = 0; j < ws.length; j++) {
        const w = ws[j];
        const rem = Math.round(windowRemaining(w) * 10) / 10;
        const prefix = (c.last && j === 0 ? "● " : "") + (c.name || c.provider);
        const tag = who ? who : (c.plan || "");
        const itemName = tag ? `${prefix} (${tag}) · ${w.name}` : `${prefix} · ${w.name}`;
        items.push({
          name: itemName,
          value: rem,
          max: 100,
          unit: "%",
          color: archivalColor(rem, !!c.error),
        });
      }
    }
    if (items.length > 0) {
      outProgressBar = {
        style: "solid",
        height: 6,
        items: items,
      };
    } else {
      // Fallback to KV when only balance-type keys exist
      outChart = {
        type: "kv",
        kv: cards.map((c) => ({
          label: c.name || c.provider,
          value: c.balance || "--",
          sub: shortIdentity(c),
          status: c.error ? "err" : "ok",
        })),
      };
    }
  }

  const menu = [];
  for (let i = 0; i < Math.min(cards.length, 6); i++) {
    const c = cards[i];
    const pw = primaryWindow(c);
    const val = pw && isPercentWindow(pw)
      ? `${fmtPct(windowRemaining(pw))}% (${pw.name})`
      : (c.balance || (pw && pw.display) || "--");
    menu.push({ label: `${c.last ? "● " : ""}${c.name || c.provider} · ${shortIdentity(c) || c.plan || ""} — ${val}` });
  }
  if (menu.length > 0) menu.push({ separator: true });
  menu.push({ label: t("打开 Magpie Web", "Open Magpie Web"), url: gatewayUrl });
  menu.push({ label: t("刷新数据", "Refresh"), action: "refresh" });

  const res = {
    title: t("Magpie 额度", "Magpie Quotas"),
    icon: "gauge",
    big: big,
    sub: sub,
    lines: version ? [`Magpie v${version} · ${cards.length} ${t("个账号", "accounts")}`] : [],
    stats: stats,
    chart: outChart,
    layout: { title: "show", stats: "bottom" },
    menubar: {
      title: trayTitle,
      tooltip: `Magpie ${version ? "v" + version : ""} · ${sub}`,
      mono: true,
      click: "panel",
      icon: "pulse",
      refreshSec: 60,
    },
    menu: menu,
  };
  if (outProgressBar) res.progressBar = outProgressBar;
  return res;
}
