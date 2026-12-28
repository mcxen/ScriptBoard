// 霓虹世界时钟：纯离线，支持一键切换多时区世界时钟、霓虹模拟指针表盘与数字大表，也支持放进菜单栏。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("世界时钟", "World clock", "世界時計", "Мировые часы"),
    description: t(
      "支持世界多时区、指针表盘与数字大表，离线可用",
      "World time zones, analog dial and digital clock, offline",
      "複数タイムゾーン・アナログ文字盤・デジタル時計（オフライン対応）",
      "Мировые часовые пояса, аналоговые и цифровые часы, офлайн"
    ),
    version: "1.1.1",
    platforms: ["desktop", "mobile"],
    needs: [],
    icon: "calendar-days",
    menubar: true,
    sources: {},
  };
}

function pad(n) {
  return (n < 10 ? "0" : "") + n;
}

function localHHMM(nowMs, offSec) {
  let s = Math.floor(nowMs / 1000) + (offSec || 0);
  s = ((s % 86400) + 86400) % 86400;
  return pad(Math.floor(s / 3600)) + ":" + pad(Math.floor((s % 3600) / 60));
}

// nthSundayUTC(y, m0, nth) 返回第 nth 个周日的 UTC 毫秒（m0 为 0 起始月份）。
function nthSundayUTC(y, m0, nth) {
  const first = Date.UTC(y, m0, 1);
  const dow = new Date(first).getUTCDay();
  const day = 1 + ((7 - dow) % 7) + (nth - 1) * 7;
  return Date.UTC(y, m0, day, 2, 0, 0, 0);
}
function lastSundayUTC(y, m0) {
  const lastDay = new Date(Date.UTC(y, m0 + 1, 0)).getUTCDate();
  return nthSundayUTC(y, m0, Math.floor((lastDay - 1) / 7) + 1);
}

// fallbackOffset 在旧宿主无 ctx.zonedTime 时按美/欧夏令时规则做纯 UTC 计算。
function fallbackOffset(ms, iana, base) {
  const y = new Date(ms).getUTCFullYear();
  if (iana.indexOf("Europe/") === 0) {
    // 英国夏令时：3 月最后一个周日 01:00 UTC 至 10 月最后一个周日 01:00 UTC
    const start = lastSundayUTC(y, 2) - 3600000;
    const end = lastSundayUTC(y, 9) - 3600000;
    return ms >= start && ms < end ? base + 1 : base;
  }
  if (iana.indexOf("America/") === 0) {
    // 美国夏令时：3 月第 2 个周日 07:00 UTC 至 11 月第 1 个周日 06:00 UTC
    const start = nthSundayUTC(y, 2, 2) + 5 * 3600000;
    const end = nthSundayUTC(y, 10, 1) + 4 * 3600000;
    return ms >= start && ms < end ? base + 1 : base;
  }
  return base;
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const zfn = ctx && typeof ctx.zonedTime === "function" ? ctx.zonedTime : null;
  const zoneOff = (iana, base) => {
    if (zfn) {
      try {
        const p = zfn(ctx.now, iana);
        if (p && typeof p.offsetSeconds === "number") return p.offsetSeconds / 3600;
        if (p && typeof p.offsetMinutes === "number") return p.offsetMinutes / 60;
      } catch (_) {}
    }
    return fallbackOffset(ctx.now, iana, base);
  };
  const modes = ["world", "analog", "digital"];
  const idx = (ctx.view && ctx.view.style) || 0;
  const style = modes[idx] || "world";
  const hhmm = localHHMM(ctx.now, ctx.tzOffset);

  const zones = [
    { label: t("北京 / 上海", "Shanghai", "北京 / 上海", "Пекин / Шанхай"), offset: zoneOff("Asia/Shanghai", 8) },
    { label: t("东京", "Tokyo", "東京", "Токио"), offset: zoneOff("Asia/Tokyo", 9) },
    { label: t("伦敦", "London", "ロンドン", "Лондон"), offset: zoneOff("Europe/London", 0) },
    { label: t("纽约", "New York", "ニューヨーク", "Нью-Йорк"), offset: zoneOff("America/New_York", -5) },
    { label: t("旧金山", "San Francisco", "サンフランシスコ", "Сан-Франциско"), offset: zoneOff("America/Los_Angeles", -8) },
  ];

  return {
    title: t("世界时钟", "World clock", "世界時計", "Мировые часы"),
    icon: "calendar-days",
    big: hhmm,
    sub: "",
    lines: [],
    menubar: {
      title: hhmm,
      tooltip: t("本地时间 ", "Local time ", "現地時刻 ", "Местное время ") + hhmm,
      mono: true,
      click: "open",
      icon: "ring",
    },
    menu: [
      { label: t("复制当前时间", "Copy time", "現在時刻をコピー", "Копировать время"), action: "copy_headline" },
      { separator: true },
      { label: t("打开设置", "Open Settings", "設定を開く", "Открыть настройки"), action: "settings" },
    ],
    chart: {
      type: "clock",
      clock: {
        style: style,
        seconds: true,
        color: "",
        neon: false,
        zones: zones,
      },
    },
    layout: { legend: "hide", summary: "hide" },
  };
}
