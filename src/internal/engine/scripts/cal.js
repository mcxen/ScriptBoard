// 日历：月视图由宿主画出；农历和国际节日在点击某一天后展示；支持菜单栏显示今日日期与星期。
// 不请求网络。语言：meta({lang}) 和 render(ctx) 都带 lang（"zh"、"en"、"ja"、"ru"）。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

const WEEKDAYS = [
  { zh: "周日", en: "Sun", ja: "日", ru: "Вс" },
  { zh: "周一", en: "Mon", ja: "月", ru: "Пн" },
  { zh: "周二", en: "Tue", ja: "火", ru: "Вт" },
  { zh: "周三", en: "Wed", ja: "水", ru: "Ср" },
  { zh: "周四", en: "Thu", ja: "木", ru: "Чт" },
  { zh: "周五", en: "Fri", ja: "金", ru: "Пт" },
  { zh: "周六", en: "Sat", ja: "土", ru: "Сб" },
];
const MONTHS_EN = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const MONTHS_RU = ["янв", "фев", "мар", "апр", "май", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"];

function civilFromDays(z) {
  z += 719468;
  const era = Math.floor(z / 146097);
  const doe = z - era * 146097;
  const yoe = Math.floor((doe - Math.floor(doe / 1460) + Math.floor(doe / 36524) - Math.floor(doe / 146096)) / 365);
  const y = yoe + era * 400;
  const doy = doe - (365 * yoe + Math.floor(yoe / 4) - Math.floor(yoe / 100));
  const mp = Math.floor((5 * doy + 2) / 153);
  const d = doy - Math.floor((153 * mp + 2) / 5) + 1;
  const m = mp < 10 ? mp + 3 : mp - 9;
  return { y: y + (m <= 2 ? 1 : 0), m, d };
}

function pad(n) { return (n < 10 ? "0" : "") + n; }

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("日历", "Calendar", "カレンダー", "Календарь"),
    description: t("农历与国际节日，支持菜单栏今日速览", "Lunar dates, holidays, and menu bar date", "旧暦・祝日とメニューバー日付表示", "Лунный календарь, праздники и дата в строке меню"),
    version: "1.1.0",
    platforms: ["desktop", "mobile"],
    needs: [],
    icon: "calendar-days",
    menubar: true,
    sources: {},
  };
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const now = (ctx && ctx.now) || Date.now();
  const off = (ctx && ctx.tzOffset) || 0;
  const days = Math.floor((now + off * 1000) / 86400000);
  const c = civilFromDays(days);
  const dow = (((days + 4) % 7) + 7) % 7;
  const wd = WEEKDAYS[dow];
  const wdLabel = t(wd.zh, wd.en, wd.ja, wd.ru);
  const trayTitle = LANG === "zh"
    ? `${c.m}/${c.d} ${wdLabel}`
    : LANG === "ja"
      ? `${c.m}/${c.d} (${wdLabel})`
      : LANG === "ru"
        ? `${c.d} ${MONTHS_RU[c.m - 1]} ${wdLabel}`
        : `${MONTHS_EN[c.m - 1]} ${c.d} ${wdLabel}`;
  const fullDate = `${c.y}-${pad(c.m)}-${pad(c.d)} · ${wdLabel}`;
  return {
    title: t("日历", "Calendar", "カレンダー", "Календарь"),
    icon: "calendar-days",
    big: "",
    sub: "",
    lines: [],
    chart: { type: "calendar" },
    layout: { legend: "hide", title: "show" },
    menubar: {
      title: trayTitle,
      icon: "calendar-days",
      tooltip: t("日历", "Calendar", "カレンダー", "Календарь") + " · " + fullDate,
      items: [
        { label: fullDate, disabled: true },
        { type: "separator" },
        { label: t("打开日历详情", "Open calendar", "カレンダーを開く", "Открыть календарь"), action: "open" },
      ],
    },
  };
}
