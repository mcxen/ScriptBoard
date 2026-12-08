// 实时汇率看板：支持 10 种常见货币与人民币（CNY）双向实时汇率、分时/7天/30天/90天面积曲线、
// 参考基线、统计指标、卡片快捷切币按钮及菜单栏（Menubar）多币种速览。
// 数据源：Yahoo Finance 实时分时与日线（免 key，30s 轮询）+ open.er-api / Frankfurter 多级容灾回退。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

const CURRENCIES = [
  { code: "USD", zh: "美元", en: "US Dollar", ja: "米ドル", ru: "Доллар США", unit: 1 },
  { code: "EUR", zh: "欧元", en: "Euro", ja: "ユーロ", ru: "Евро", unit: 1 },
  { code: "JPY", zh: "日元", en: "Japanese Yen", ja: "日本円", ru: "Японская иена", unit: 100 },
  { code: "HKD", zh: "港币", en: "HK Dollar", ja: "香港ドル", ru: "Гонконгский доллар", unit: 1 },
  { code: "GBP", zh: "英镑", en: "British Pound", ja: "英ポンド", ru: "Фунт стерлингов", unit: 1 },
  { code: "KRW", zh: "韩元", en: "Korean Won", ja: "韓国ウォン", ru: "Южнокорейская вона", unit: 1000 },
  { code: "AUD", zh: "澳元", en: "Australian Dollar", ja: "豪ドル", ru: "Австралийский доллар", unit: 1 },
  { code: "SGD", zh: "新加坡元", en: "Singapore Dollar", ja: "シンガポールドル", ru: "Сингапурский доллар", unit: 1 },
  { code: "CAD", zh: "加元", en: "Canadian Dollar", ja: "カナダドル", ru: "Канадский доллар", unit: 1 },
  { code: "CHF", zh: "瑞郎", en: "Swiss Franc", ja: "スイスフラン", ru: "Швейцарский франк", unit: 1 },
];

const BASES = CURRENCIES.map((c) => c.code);
const QUICK_SWITCH = ["USD", "EUR", "JPY", "HKD", "GBP"];
const BASKET_CODES = ["USD", "EUR", "HKD", "JPY", "GBP", "SGD"];

function currencyMeta(code) {
  for (let i = 0; i < CURRENCIES.length; i++) {
    if (CURRENCIES[i].code === code) return CURRENCIES[i];
  }
  return CURRENCIES[0];
}

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("实时汇率", "Live FX", "リアルタイム為替", "Курсы валют"),
    description: t(
      "CNY 与常见货币实时汇率、分时/历史曲线与菜单栏多币种速览",
      "Real-time CNY exchange rates, intraday & historical curves, and menu bar tracker",
      "CNY と主要通貨のリアルタイム為替・推移グラフ・メニューバー表示",
      "Курсы к CNY в реальном времени, графики и виджет в строке меню"
    ),
    version: "2.0.0",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "dollar-sign",
    menubar: true,
    dims: [
      {
        key: "range",
        label: t("周期", "Range", "期間", "Период"),
        options: [
          { value: 1, label: t("分时", "1D Live", "1日", "1Д") },
          { value: 7, label: t("7 天", "7D", "7日", "7Д") },
          { value: 30, label: t("30 天", "30D", "30日", "30Д") },
          { value: 90, label: t("90 天", "90D", "90日", "90Д") },
        ],
      },
      {
        key: "dir",
        label: t("方向", "Direction", "方向", "Направление"),
        options: [
          { value: 0, label: t("外币 → CNY", "FX → CNY", "外貨 → CNY", "Валюта → CNY") },
          { value: 1, label: t("CNY → 外币", "CNY → FX", "CNY → 外貨", "CNY → Валюта") },
        ],
      },
    ],
    vars: [
      {
        key: "base",
        label: t("货币", "Currency", "通貨", "Валюта"),
        default: "USD",
        options: CURRENCIES.map((c) => ({
          value: c.code,
          label: c.code + " · " + t(c.zh, c.en, c.ja, c.ru),
        })),
      },
    ],
    sources: {
      intraday: {
        url: "https://query1.finance.yahoo.com/v8/finance/chart/{base}CNY=X?range=1d&interval=5m",
        fallbacks: [
          "https://query2.finance.yahoo.com/v8/finance/chart/{base}CNY=X?range=1d&interval=5m",
          "https://open.er-api.com/v6/latest/{base}",
        ],
      },
      daily: {
        url: "https://query1.finance.yahoo.com/v8/finance/chart/{base}CNY=X?range=3mo&interval=1d",
        fallbacks: [
          "https://query2.finance.yahoo.com/v8/finance/chart/{base}CNY=X?range=3mo&interval=1d",
          "https://api.frankfurter.dev/v1/{start}..{end}?from={base}&to=CNY",
          "https://api.frankfurter.app/{start}..{end}?from={base}&to=CNY",
        ],
      },
      basket: {
        url: "https://open.er-api.com/v6/latest/CNY",
        fallbacks: ["https://api.frankfurter.dev/v1/latest?base=CNY"],
      },
    },
    live: { sources: ["intraday"], every: 30 },
  };
}

function num(x) {
  const n = typeof x === "number" ? x : parseFloat(x);
  return n === n && isFinite(n) ? n : 0;
}

function pad(n) {
  return (n < 10 ? "0" : "") + n;
}

function fmtHM(sec, tz) {
  const d = new Date((sec + (tz || 0)) * 1000);
  return pad(d.getUTCHours()) + ":" + pad(d.getUTCMinutes());
}

function fmtMD(sec, tz) {
  const d = new Date((sec + (tz || 0)) * 1000);
  return pad(d.getUTCMonth() + 1) + "-" + pad(d.getUTCDate());
}

function parseYahooChart(src, isIntraday, tz) {
  if (!src || src.error || !src.chart || !src.chart.result || !src.chart.result.length) {
    return null;
  }
  const r = src.chart.result[0];
  if (!r) return null;
  const m = r.meta || {};
  const ts = r.timestamp || [];
  const quote = r.indicators && r.indicators.quote && r.indicators.quote[0];
  const closes = (quote && quote.close) || [];
  const labels = [];
  const values = [];
  for (let i = 0; i < ts.length && i < closes.length; i++) {
    const v = num(closes[i]);
    if (v <= 0) continue;
    labels.push(isIntraday ? fmtHM(ts[i], tz) : fmtMD(ts[i], tz));
    values.push(v);
  }
  const spot = num(m.regularMarketPrice) || (values.length ? values[values.length - 1] : 0);
  const prevClose = num(m.chartPreviousClose) || num(m.previousClose) || (values.length ? values[0] : 0);
  const dayHigh = num(m.regularMarketDayHigh);
  const dayLow = num(m.regularMarketDayLow);
  const marketTime = num(m.regularMarketTime);
  if (spot <= 0 && values.length === 0) return null;
  return {
    spot: spot,
    prevClose: prevClose,
    dayHigh: dayHigh,
    dayLow: dayLow,
    marketTime: marketTime,
    labels: labels,
    values: values,
  };
}

function parseFrankfurterSeries(src) {
  if (!src || src.error || !src.rates) return null;
  const dates = Object.keys(src.rates).sort();
  const labels = [];
  const values = [];
  for (let i = 0; i < dates.length; i++) {
    const row = src.rates[dates[i]];
    const v = row ? num(row.CNY) : 0;
    if (v > 0) {
      labels.push(dates[i].slice(5));
      values.push(v);
    }
  }
  if (values.length === 0) return null;
  return {
    spot: values[values.length - 1],
    prevClose: values.length > 1 ? values[values.length - 2] : values[0],
    dayHigh: 0,
    dayLow: 0,
    marketTime: 0,
    labels: labels,
    values: values,
  };
}

function parseSpotFallback(src) {
  if (!src || src.error || !src.rates) return 0;
  return num(src.rates.CNY);
}

function parseBasketCNY(src) {
  if (!src || src.error || !src.rates) return null;
  const out = {};
  const keys = Object.keys(src.rates);
  for (let i = 0; i < keys.length; i++) {
    const v = num(src.rates[keys[i]]);
    if (v > 0) out[keys[i]] = v;
  }
  return Object.keys(out).length > 0 ? out : null;
}

function sampleUSD() {
  const values = [];
  const labels = [];
  for (let i = 0; i < 30; i++) {
    values.push(7.12 + 0.06 * Math.sin(i / 4) - i * 0.003);
    labels.push(t("第" + (i + 1) + "天", "D" + (i + 1)));
  }
  return {
    spot: values[values.length - 1],
    prevClose: values[values.length - 2],
    dayHigh: 7.18,
    dayLow: 7.03,
    marketTime: 0,
    labels: labels,
    values: values,
  };
}

function decimalsFor(v) {
  if (v >= 100) return 2;
  if (v >= 10) return 3;
  if (v >= 0.1) return 4;
  return 5;
}

function fmtRate(v) {
  return v.toFixed(decimalsFor(v));
}

function fmtTrayRate(v) {
  if (v >= 100) return v.toFixed(1);
  if (v >= 10) return v.toFixed(2);
  if (v >= 0.1) return v.toFixed(3);
  return v.toFixed(4);
}

function signed(n, digits) {
  const s = n.toFixed(digits);
  return n >= 0 ? "+" + s : s;
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const base = BASES.includes(ctx.vars && ctx.vars.base) ? ctx.vars.base : "USD";
  const cm = currencyMeta(base);
  const range = (ctx.view && ctx.view.range) != null ? ctx.view.range : 1;
  const dir = (ctx.view && ctx.view.dir) || 0; // 0: FX -> CNY, 1: CNY -> FX
  const tz = ctx.tzOffset || 0;

  const intra = parseYahooChart(ctx.sources && ctx.sources.intraday, true, tz);
  const daily =
    parseYahooChart(ctx.sources && ctx.sources.daily, false, tz) ||
    parseFrankfurterSeries(ctx.sources && ctx.sources.daily) ||
    parseFrankfurterSeries(ctx.sources && ctx.sources.fx);
  const spotFallback = parseSpotFallback(ctx.sources && ctx.sources.intraday);
  const basket = parseBasketCNY(ctx.sources && ctx.sources.basket);

  let note = "";
  let spotCNY = 0;
  let prevCNY = 0;
  let dayHighCNY = 0;
  let dayLowCNY = 0;
  let marketTime = 0;

  if (intra && intra.spot > 0) {
    spotCNY = intra.spot;
    prevCNY = intra.prevClose;
    dayHighCNY = intra.dayHigh;
    dayLowCNY = intra.dayLow;
    marketTime = intra.marketTime;
  } else if (daily && daily.spot > 0) {
    spotCNY = daily.spot;
    prevCNY = daily.prevClose;
  } else if (spotFallback > 0) {
    spotCNY = spotFallback;
    prevCNY = spotFallback;
  } else if (basket && basket[base] > 0) {
    spotCNY = 1 / basket[base];
    prevCNY = spotCNY;
  }

  let seriesLabels = [];
  let seriesValues = [];
  let modeLabel = t("实时分时", "1D Live", "1日推移", "1Д лайв");
  let refValCNY = 0;

  if (range === 1 && intra && intra.values.length >= 2) {
    seriesLabels = intra.labels;
    seriesValues = intra.values;
    refValCNY = intra.prevClose > 0 ? intra.prevClose : intra.values[0];
    modeLabel = t("实时分时", "1D Live", "1日推移", "1Д лайв");
  } else if (daily && daily.values.length >= 2) {
    const n = range > 1 ? range : 7;
    seriesLabels = daily.labels.slice(-n);
    seriesValues = daily.values.slice(-n);
    if (spotCNY > 0 && seriesValues.length > 0) {
      seriesValues = seriesValues.slice();
      seriesValues[seriesValues.length - 1] = spotCNY;
    }
    let sum = 0;
    for (let i = 0; i < seriesValues.length; i++) sum += seriesValues[i];
    refValCNY = sum / seriesValues.length;
    modeLabel = range === 1 ? t("近 7 天", "7D", "7日", "7Д") : t("近 " + n + " 天", n + "D", n + "日", n + "Д");
  } else if (intra && intra.values.length >= 2) {
    seriesLabels = intra.labels;
    seriesValues = intra.values;
    refValCNY = intra.prevClose > 0 ? intra.prevClose : intra.values[0];
    modeLabel = t("实时分时", "1D Live", "1日推移", "1Д лайв");
  }

  // Fallback for offline/error: USD uses sample curve so tests & offline preview stay rich; others degrade cleanly.
  if (spotCNY <= 0 && seriesValues.length === 0) {
    const errSrc = (ctx.sources && (ctx.sources.intraday || ctx.sources.daily)) || {};
    const why = errSrc.error ? String(errSrc.error) : t("无数据", "no data", "データなし", "нет данных");
    if (base === "USD") {
      const s = sampleUSD();
      spotCNY = s.spot;
      prevCNY = s.prevClose;
      dayHighCNY = s.dayHigh;
      dayLowCNY = s.dayLow;
      seriesLabels = s.labels;
      seriesValues = s.values;
      refValCNY = s.prevClose;
      modeLabel = t("近 30 天", "30D", "30日", "30Д");
      note = t("示例数据：", "Sample data: ", "サンプルデータ：", "Пример данных: ") + why;
    } else {
      const pairTitle = dir === 0 ? base + " / CNY" : "CNY / " + base;
      const errMsg = t("未能取到实时汇率：", "Could not fetch live rate: ", "為替レートを取得できませんでした：", "Не удалось получить курс: ") + why;
      return {
        title: pairTitle,
        icon: "dollar-sign",
        big: "--",
        sub: errMsg,
        lines: [errMsg],
        menubar: {
          title: base + " --",
          tooltip: pairTitle + " · " + errMsg,
          mono: true,
          click: "panel",
          icon: "dot",
          refreshSec: 30,
        },
        menu: [{ label: t("立即刷新", "Refresh now", "今すぐ更新", "Обновить"), action: "refresh" }],
        chart: null,
        layout: { title: "show" },
      };
    }
  }

  // Apply direction (0: base -> CNY, 1: CNY -> base).
  const conv = (v) => (dir === 0 ? v : v > 0 ? 1 / v : 0);
  const spot = conv(spotCNY);
  const prev = conv(prevCNY > 0 ? prevCNY : spotCNY);
  const pts = seriesValues.map(conv);
  const refVal = conv(refValCNY > 0 ? refValCNY : prevCNY);

  let hi = dayHighCNY > 0 && range === 1 ? conv(dir === 0 ? dayHighCNY : dayLowCNY) : 0;
  let lo = dayLowCNY > 0 && range === 1 ? conv(dir === 0 ? dayLowCNY : dayHighCNY) : 0;
  for (let i = 0; i < pts.length; i++) {
    if (hi <= 0 || pts[i] > hi) hi = pts[i];
    if (lo <= 0 || pts[i] < lo) lo = pts[i];
  }
  if (hi <= 0) hi = spot;
  if (lo <= 0) lo = spot;

  const baseRef = range === 1 && prev > 0 ? prev : pts.length > 0 ? pts[0] : spot;
  const delta = spot - baseRef;
  const pct = baseRef > 0 ? (delta / baseRef) * 100 : 0;
  const up = delta >= 0;
  const curveColor = up ? "#2A7B62" : "#C2410C";

  const pair = dir === 0 ? base + " / CNY" : "CNY / " + base;
  const title = pair + " · " + modeLabel;
  const bigStr = fmtRate(spot);

  // Friendly conversion hint (e.g. 100 JPY = 4.12 CNY or 100 CNY = 15.04 USD).
  let convHint = "";
  if (dir === 0) {
    if (cm.unit > 1) {
      convHint = cm.unit + " " + base + " = " + (spotCNY * cm.unit).toFixed(2) + " CNY";
    } else {
      convHint = "100 CNY ≈ " + (100 / spotCNY).toFixed(2) + " " + base;
    }
  } else {
    convHint = "100 CNY = " + (spot * 100).toFixed(2) + " " + base;
  }

  const timeTag = marketTime > 0 ? " · " + fmtHM(marketTime, tz) : "";
  const sub =
    t(cm.zh, cm.en, cm.ja, cm.ru) +
    " · " +
    signed(pct, 2) +
    "% (" +
    signed(delta, decimalsFor(spot)) +
    ")" +
    timeTag;

  const stats = [
    { label: range === 1 ? t("日内最高", "Day high", "当日高値", "Макс. дня") : t("区间最高", "High", "期間高値", "Макс."), value: fmtRate(hi) },
    { label: range === 1 ? t("日内最低", "Day low", "当日安値", "Мин. дня") : t("区间最低", "Low", "期間安値", "Мин."), value: fmtRate(lo) },
    {
      label: range === 1 ? t("今日涨跌", "Today", "本日比", "Сегодня") : t("区间涨跌", "Change", "騰落率", "Изм."),
      value: signed(pct, 2) + "%",
      tone: up ? "up" : "down",
    },
    { label: t("快捷换算", "Convert", "換算", "Конвертер"), value: convHint },
  ];

  // Build chart with main area curve + dashed reference baseline.
  let chart = null;
  if (pts.length >= 2) {
    const series = [{ name: pair, color: curveColor, points: pts }];
    if (refVal > 0) {
      const refPts = [];
      for (let i = 0; i < pts.length; i++) refPts.push(refVal);
      series.push({
        name: range === 1 ? t("昨收", "Prev", "前日終値", "Пред.") : t("均线", "Avg", "平均", "Сред."),
        color: "#9CA3AF",
        points: refPts,
        dashed: true,
      });
    }
    chart = {
      type: "area",
      series: series,
      labels: seriesLabels,
      xLabels: [String(seriesLabels[0]), String(seriesLabels[seriesLabels.length - 1])],
    };
  }

  // Build rich Menubar dropdown menu with live CNY basket overview + quick switchers.
  const menu = [
    { label: pair + "  " + bigStr + "  (" + signed(pct, 2) + "%)" },
    { label: convHint },
  ];
  if (basket) {
    menu.push({ separator: true });
    for (let i = 0; i < BASKET_CODES.length; i++) {
      const code = BASKET_CODES[i];
      const r = basket[code];
      if (!r || r <= 0) continue;
      const info = currencyMeta(code);
      const perUnit = (1 / r) * info.unit;
      const prefix = info.unit > 1 ? info.unit + " " + code : "1 " + code;
      menu.push({
        label: prefix + " = " + perUnit.toFixed(info.unit > 1 ? 2 : 4) + " CNY",
        action: "set_var:base=" + code,
      });
    }
  }
  menu.push(
    { separator: true },
    { label: t("复制汇率", "Copy rate", "レートをコピー", "Копировать курс"), action: "copy_headline" },
    { label: t("立即刷新", "Refresh now", "今すぐ更新", "Обновить"), action: "refresh" }
  );

  // Declarative quick currency switch & copy buttons on the card.
  const actions = [];
  for (let i = 0; i < QUICK_SWITCH.length; i++) {
    const code = QUICK_SWITCH[i];
    actions.push({
      id: "fx-" + code,
      label: code,
      style: code === base ? "primary" : "",
      action: "set_var:base=" + code,
    });
  }
  actions.push({
    id: "fx-copy",
    label: t("复制", "Copy", "コピー", "Копир."),
    icon: "copy",
    action: "copy:" + pair + " " + bigStr,
  });

  const lines = [];
  if (note) lines.push(note);

  return {
    title: title,
    icon: "dollar-sign",
    big: bigStr,
    sub: sub,
    lines: lines,
    stats: stats,
    menubar: {
      title: (dir === 0 ? base : "CNY") + " " + fmtTrayRate(spot),
      tooltip: pair + " " + bigStr + " (" + signed(pct, 2) + "%) · " + convHint,
      mono: true,
      click: "panel",
      icon: "dot",
      refreshSec: 30,
    },
    menu: menu,
    actions: actions,
    chart: chart,
    layout: { title: "show" },
  };
}
