// AgyResets（社区版）：追踪 Google Antigravity 中 Gemini 配额重置公告。
// 数据来自 agyresets.com 公开只读 API，无需登录或 API Key，与官方无隶属关系。
let EN = false;
const t = (zh, en) => (EN ? en : zh);

const DAY_MS = 86400000;
const HEATMAP_WEEKS = 26;
const WEBSITE_URL = "https://agyresets.com";

export function meta(a) {
  EN = !!a && a.lang === "en";
  return {
    name: "AgyResets",
    description: t(
      "追踪 Google Antigravity Gemini 配额重置公告、26 周热力图与间隔统计（agyresets.com）",
      "Track Google Antigravity Gemini quota reset announcements, 26-week heatmap, and intervals"
    ),
    version: "1.0.0",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "rotate-ccw",
    menubar: true,
    dims: [
      {
        key: "view",
        label: t("视图", "View"),
        options: [
          { value: 0, label: t("26 周热力图", "26w Heatmap") },
          { value: 1, label: t("公告时间线", "Timeline") },
        ],
      },
    ],
    sources: {
      status: "https://agyresets.com/api/v1/status",
      resets: "https://agyresets.com/api/v1/resets?limit=100",
    },
  };
}

function pad2(n) {
  return n < 10 ? "0" + n : String(n);
}

// Pure-math US Pacific (America/Los_Angeles) DST check (no Intl timeZone dependency).
function nthSundayOfMonthUTC(year, monthIndex, nth) {
  const firstDow = new Date(Date.UTC(year, monthIndex, 1)).getUTCDay();
  const firstSunday = 1 + ((7 - firstDow) % 7);
  return firstSunday + (nth - 1) * 7;
}

function isPacificDST(utcMs) {
  const d = new Date(utcMs);
  const y = d.getUTCFullYear();
  const dstStart = Date.UTC(y, 2, nthSundayOfMonthUTC(y, 2, 2), 10, 0, 0);
  const dstEnd = Date.UTC(y, 10, nthSundayOfMonthUTC(y, 10, 1), 9, 0, 0);
  return utcMs >= dstStart && utcMs < dstEnd;
}

function toPacificDateKey(utcMs) {
  const offsetHours = isPacificDST(utcMs) ? -7 : -8;
  const d = new Date(utcMs + offsetHours * 3600000);
  return d.getUTCFullYear() + "-" + pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate());
}

function todayPacificUTCDate(nowMs) {
  const p = toPacificDateKey(nowMs).split("-");
  return new Date(Date.UTC(Number(p[0]), Number(p[1]) - 1, Number(p[2])));
}

function formatRelative(iso, nowMs) {
  const ts = Date.parse(iso);
  if (isNaN(ts)) return "--";
  const deltaSec = Math.round((ts - nowMs) / 1000);
  const absSec = Math.abs(deltaSec);
  if (absSec < 45) return t("刚刚", "Just now");
  const units = [
    { s: 31536000, zh: "年", en: "y" },
    { s: 2592000, zh: "个月", en: "mo" },
    { s: 604800, zh: "周", en: "w" },
    { s: 86400, zh: "天", en: "d" },
    { s: 3600, zh: "小时", en: "h" },
    { s: 60, zh: "分钟", en: "m" },
  ];
  for (let i = 0; i < units.length; i++) {
    if (absSec >= units[i].s) {
      const n = Math.max(1, Math.abs(Math.round(deltaSec / units[i].s)));
      return EN
        ? `${n}${units[i].en}${deltaSec < 0 ? " ago" : " left"}`
        : `${n} ${units[i].zh}${deltaSec < 0 ? "前" : "后"}`;
    }
  }
  return t("1 分钟前", "1m ago");
}

function formatTrayShort(iso, nowMs) {
  const ts = Date.parse(iso);
  if (isNaN(ts)) return "AGY";
  const absSec = Math.abs(Math.round((nowMs - ts) / 1000));
  if (absSec < 60) return "now";
  if (absSec < 3600) return `${Math.round(absSec / 60)}m`;
  if (absSec < 86400) return `${Math.round(absSec / 3600)}h`;
  if (absSec < 604800) return `${Math.round(absSec / 86400)}d`;
  return `${Math.round(absSec / 604800)}w`;
}

function formatLocalDate(iso, tzOffsetSec) {
  const ts = Date.parse(iso);
  if (isNaN(ts)) return "--";
  const d = new Date(ts + (tzOffsetSec || 0) * 1000);
  const m = d.getUTCMonth() + 1;
  const day = d.getUTCDate();
  const hh = pad2(d.getUTCHours());
  const mm = pad2(d.getUTCMinutes());
  return EN ? `${pad2(m)}/${pad2(day)} ${hh}:${mm}` : `${m}月${day}日 ${hh}:${mm}`;
}

function formatDays(val) {
  if (typeof val !== "number" || !isFinite(val)) return "--";
  const s = Math.abs(val - Math.round(val)) < 0.05 ? String(Math.round(val)) : val.toFixed(1);
  return EN ? `${s}d` : `${s} 天`;
}

function kindLabel(kind) {
  if (kind === "weekly") return t("每周重置", "Weekly");
  if (kind === "rate_limit") return t("触发限流", "Rate limit");
  return t("公告重置", "General");
}

function calcLongestGap(records) {
  const tsList = [];
  for (let i = 0; i < records.length; i++) {
    const ts = Date.parse(records[i].announced_at);
    if (!isNaN(ts)) tsList.push(ts);
  }
  tsList.sort((a, b) => a - b);
  let longest = 0;
  for (let i = 1; i < tsList.length; i++) {
    const gap = (tsList[i] - tsList[i - 1]) / DAY_MS;
    if (gap > longest) longest = gap;
  }
  return longest;
}

function buildContribCells(records, nowMs) {
  const agg = {};
  for (let i = 0; i < records.length; i++) {
    const r = records[i];
    const ts = Date.parse(r.announced_at);
    if (isNaN(ts)) continue;
    const key = toPacificDateKey(ts);
    const cur = agg[key];
    if (!cur) {
      agg[key] = { kind: r.kind || "unspecified", ts: ts, count: 1 };
    } else {
      const isLatest = ts >= cur.ts;
      agg[key] = {
        kind: isLatest ? (r.kind || "unspecified") : cur.kind,
        ts: isLatest ? ts : cur.ts,
        count: cur.count + 1,
      };
    }
  }

  const utcToday = todayPacificUTCDate(nowMs);
  const mondayOffset = (utcToday.getUTCDay() + 6) % 7;
  const currentMonday = new Date(utcToday.getTime() - mondayOffset * DAY_MS);
  const firstMonday = new Date(currentMonday.getTime() - (HEATMAP_WEEKS - 1) * 7 * DAY_MS);

  const cells = [];
  for (let w = 0; w < HEATMAP_WEEKS; w++) {
    for (let wd = 0; wd < 7; wd++) {
      const d = new Date(firstMonday.getTime() + (w * 7 + wd) * DAY_MS);
      const key = `${d.getUTCFullYear()}-${pad2(d.getUTCMonth() + 1)}-${pad2(d.getUTCDate())}`;
      const item = agg[key];
      cells.push({
        date: key,
        value: item ? item.count : 0,
        label: item ? `${key} · ${kindLabel(item.kind)}` : key,
      });
    }
  }
  return cells;
}

export function render(ctx) {
  EN = ctx.lang === "en";
  const nowMs = ctx.now || Date.now();
  const tzOff = ctx.tzOffset || 0;
  const statusSrc = ctx.sources && ctx.sources.status;
  const resetsSrc = ctx.sources && ctx.sources.resets;

  if (!statusSrc || statusSrc.error || !statusSrc.data || !statusSrc.data.latest_reset) {
    const errMsg = (statusSrc && statusSrc.error) || t("无法连接 agyresets.com", "Unable to reach agyresets.com");
    return {
      title: "AgyResets",
      icon: "rotate-ccw",
      big: "--",
      sub: t("数据获取失败", "Fetch failed"),
      lines: [String(errMsg)],
      chart: null,
      layout: { title: "show" },
    };
  }

  const latest = statusSrc.data.latest_reset;
  const st = statusSrc.data.stats || {};
  const history = (resetsSrc && !resetsSrc.error && Array.isArray(resetsSrc.data)) ? resetsSrc.data : [latest];
  const total = typeof st.total === "number" ? st.total : history.length;
  const avgDays = typeof st.avg_interval_days === "number" ? st.avg_interval_days : null;
  const longestDays = typeof st.longest_gap_days === "number" ? st.longest_gap_days : calcLongestGap(history);

  const rel = formatRelative(latest.announced_at, nowMs);
  const localTime = formatLocalDate(latest.announced_at, tzOff);
  const view = (ctx.view && ctx.view.view) || 0;
  const stale = ctx.sourceInfo && ctx.sourceInfo.status && ctx.sourceInfo.status.stale;

  const stats = [
    { label: t("累计重置", "Total"), value: EN ? String(total) : `${total} 次` },
    { label: t("平均间隔", "Average"), value: formatDays(avgDays) },
    { label: t("最长间隔", "Longest"), value: formatDays(longestDays) },
  ];

  const chart =
    view === 1
      ? {
          type: "table",
          table: {
            searchable: true,
            compact: 4,
            columns: [
              { title: t("时间", "Time"), align: "left", format: "text", width: 2 },
              { title: t("类型", "Kind"), align: "left", format: "badge", width: 2 },
              { title: t("说明", "Note"), align: "left", format: "text", width: 4 },
              { title: t("来源", "Source"), align: "right", format: "text", width: 2 },
            ],
            rows: history.map((r) => [
              formatLocalDate(r.announced_at, tzOff),
              kindLabel(r.kind),
              r.note || (r.text ? r.text.replace(/\s+/g, " ").slice(0, 60) : "--"),
              r.source && r.source.author ? `@${r.source.author}` : "--",
            ]),
          },
        }
      : {
          type: "contrib",
          contrib: {
            cells: buildContribCells(history, nowMs),
            color: "#23537A",
            max: 2,
            weeks: HEATMAP_WEEKS,
            unit: t(" 次", "x"),
          },
        };

  return {
    title: "AgyResets",
    icon: "rotate-ccw",
    big: rel,
    sub: `${t("最近重置", "Latest")} · ${localTime} · ${kindLabel(latest.kind)}`,
    lines: stale ? [t("离线缓存数据", "Cached offline snapshot")] : [],
    stats: stats,
    chart: chart,
    layout: { title: "show", stats: "bottom" },
    menubar: {
      title: formatTrayShort(latest.announced_at, nowMs),
      tooltip: `AgyResets · ${rel} · ${t("累计", "Total")} ${total}`,
      mono: true,
      click: "open",
      icon: "pulse",
      refreshSec: 900,
    },
    menu: [
      { label: `${t("最近重置", "Latest")}: ${rel} (${localTime})` },
      { label: `${t("累计", "Total")}: ${total} · ${t("平均", "Avg")}: ${formatDays(avgDays)} · ${t("最长", "Max")}: ${formatDays(longestDays)}` },
      { separator: true },
      { label: t("打开 agyresets.com", "Open agyresets.com"), url: WEBSITE_URL },
      { label: t("刷新数据", "Refresh"), action: "refresh" },
    ],
  };
}
