// 日历：月视图由宿主画出；农历和国际节日在点击某一天后展示。
// 不请求网络。语言：meta({lang}) 和 render(ctx) 都带 lang（"zh"、"en"、"ja"、"ru"）。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("日历", "Calendar", "カレンダー", "Календарь"),
    description: t("农历与国际节日", "Lunar dates and holidays", "旧暦と祝日・記念日", "Лунный календарь и праздники"),
    version: "1.0.1",
    platforms: ["desktop", "mobile"],
    needs: [],
    icon: "calendar-days",
    sources: {},
  };
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  return {
    title: t("日历", "Calendar", "カレンダー", "Календарь"),
    icon: "calendar-days",
    big: "",
    sub: "",
    lines: [],
    chart: { type: "calendar" },
    layout: { legend: "hide", title: "show" },
  };
}
