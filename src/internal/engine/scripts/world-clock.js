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
    version: "1.1.0",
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

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const modes = ["world", "analog", "digital"];
  const idx = (ctx.view && ctx.view.style) || 0;
  const style = modes[idx] || "world";
  const hhmm = localHHMM(ctx.now, ctx.tzOffset);

  const zones = [
    { label: t("北京 / 上海", "Shanghai", "北京 / 上海", "Пекин / Шанхай"), offset: 8 },
    { label: t("东京", "Tokyo", "東京", "Токио"), offset: 9 },
    { label: t("伦敦", "London", "ロンドン", "Лондон"), offset: 0 },
    { label: t("纽约", "New York", "ニューヨーク", "Нью-Йорк"), offset: -5 },
    { label: t("旧金山", "San Francisco", "サンフランシスコ", "Сан-Франциско"), offset: -8 },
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
