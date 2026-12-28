// 金价 K 线：把金价录入交给宿主，按周期聚合成 K 线（秒、分、时、日、周、月）。
// 维度：范围（天）与周期。没有录入时不造数。
// 语言：meta({lang}) 和 render(ctx) 都带 lang（"zh"、"en"、"ja"、"ru"）。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

// The periods, in seconds; -1 is a calendar month, grouped by the host.
const PERIODS = [
  { value: 86400, zh: "日", en: "Day", ja: "日", ru: "День" },
  { value: 604800, zh: "周", en: "Week", ja: "週", ru: "Неделя" },
  { value: -1, zh: "月", en: "Month", ja: "月", ru: "Месяц" },
  { value: 3600, zh: "时", en: "Hour", ja: "時", ru: "Час" },
  { value: 60, zh: "分", en: "Minute", ja: "分", ru: "Мин" },
  { value: 1, zh: "秒", en: "Second", ja: "秒", ru: "Сек" },
];

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("金价 K 线", "Gold candles", "金価格ローソク足", "Свечи золота"),
    description: t("把你录入的金价按周期聚合成 K 线", "Candles of the gold prices you record, by period", "記録した金価格を期間ごとにローソク足へ集計", "Свечной график по вашим записям цены золота"),
    version: "1.1.1",
    platforms: ["desktop", "mobile"],
    needs: [],
    icon: "candlestick-chart",
    inputs: [{ metric: "gold", label: t("金价", "Gold", "金価格", "Золото"), unit: t("元/克", "CNY/g", "元/g", "CNY/г"), step: 0.1 }],
    dims: [
      {
        key: "range",
        label: t("范围", "Range", "期間", "Период"),
        options: [
          { value: 7, label: t("7 天", "7 days", "7日", "7 дней") },
          { value: 30, label: t("30 天", "30 days", "30日", "30 дней") },
          { value: 0, label: t("全部", "All", "すべて", "Все") },
        ],
      },
      {
        key: "period",
        label: t("周期", "Period", "足種", "Таймфрейм"),
        options: PERIODS.map((p) => ({ value: p.value, label: t(p.zh, p.en, p.ja, p.ru) })),
      },
    ],
    sources: {},
  };
}

// The name of the period in the language of the user.
function periodName(value) {
  const p = PERIODS.find((x) => x.value === value) ?? PERIODS[0];
  return t(p.zh, p.en, p.ja, p.ru);
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const pv = Number(ctx.view && ctx.view.period != null ? ctx.view.period : 86400);
  const period = Number.isFinite(pv) ? Math.round(pv) : 86400;
  const rv = Number(ctx.view && ctx.view.range != null ? ctx.view.range : 0);
  const range = Number.isFinite(rv) ? rv : 0;
  const since = range > 0 ? ctx.now - range * 86400000 : 0;
  const ticks = (ctx.metrics.gold ?? [])
    .slice()
    .sort((a, b) => a.t - b.t)
    .filter((p) => p.t >= since);
  const unit = periodName(period);
  const titleStr = t(
    `金价 · ${unit}K（元/克）`,
    `Gold · ${unit}K (CNY/g)`,
    `金価格 · ${unit}足（元/g）`,
    `Золото · ${unit} (CNY/г)`
  );

  if (ticks.length === 0) {
    return {
      title: titleStr,
      icon: "candlestick-chart",
      big: "--",
      sub: t("还没有录入", "Nothing recorded yet", "まだ記録がありません", "Пока нет записей"),
      lines: [t("在「编辑」页录入金价", "Record gold prices in Edit", "「編集」ページで金価格を記録", "Добавьте цену золота в разделе Правка")],
      chart: null,
      layout: { title: "show" },
    };
  }
  const last = ticks[ticks.length - 1].v;
  const prev = ticks.length > 1 ? ticks[ticks.length - 2].v : last;
  const pct = prev === 0 ? 0 : ((last - prev) / prev) * 100;
  return {
    title: titleStr,
    icon: "candlestick-chart",
    big: last.toFixed(2),
    sub: `${t("较前一根", "vs previous", "前足比", "к пред.")} ${pct >= 0 ? "+" : ""}${pct.toFixed(2)}%`,
    lines: [t("悬浮查看每根的开高低收", "Hover a candle for its open, high, low and close", "カーソルを合わせて四本値を表示", "Наведите на свечу, чтобы увидеть OHLC")],
    chart: { type: "candle", ticks: ticks, period: period, limit: 60 },
    layout: { title: "show" },
  };
}
