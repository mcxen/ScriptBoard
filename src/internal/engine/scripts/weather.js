// 七日天气：所选城市的最高、最低气温，来自 open-meteo（无需 key）。
// 网络失败时诚实显示 -- 与原因，不伪造气温数据。
// 语言：meta({lang}) 和 render(ctx) 都带 lang（"zh"、"en"、"ja"、"ru"）。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
// 城市是 vars 里的一个变量：要加城市，在 CITIES 里加一行即可。
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

// value 是接口需要的坐标，直接填进地址的 {city} 位置。
const CITIES = [
  { value: "latitude=31.23&longitude=121.47", zh: "上海", en: "Shanghai", ja: "上海", ru: "Шанхай" },
  { value: "latitude=39.90&longitude=116.41", zh: "北京", en: "Beijing", ja: "北京", ru: "Пекин" },
  { value: "latitude=23.13&longitude=113.26", zh: "广州", en: "Guangzhou", ja: "広州", ru: "Гуанчжоу" },
  { value: "latitude=22.54&longitude=114.06", zh: "深圳", en: "Shenzhen", ja: "深セン", ru: "Шэньчжэнь" },
  { value: "latitude=30.27&longitude=120.15", zh: "杭州", en: "Hangzhou", ja: "杭州", ru: "Ханчжоу" },
  { value: "latitude=30.57&longitude=104.07", zh: "成都", en: "Chengdu", ja: "成都", ru: "Чэнду" },
];

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("七日天气", "7-day weather", "7日間天気", "Погода на 7 дней"),
    description: t("所选城市未来七日气温", "A city's temperatures for the next seven days", "選択した都市の7日間気温予報", "Прогноз температуры на 7 дней"),
    version: "1.1.2",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "cloud-sun",
    vars: [
      {
        key: "city",
        label: t("城市", "City", "都市", "Город"),
        default: CITIES[0].value,
        options: CITIES.map((c) => ({ value: c.value, label: t(c.zh, c.en, c.ja, c.ru) })),
      },
    ],
    sources: {
      wx: "https://api.open-meteo.com/v1/forecast?{city}&daily=temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=7",
    },
  };
}

// 缺失值（null）沿用上一个有效值；前导缺失回填首个有效值，避免制造虚假的 0° 尖峰。
function filled(arr) {
  const out = [];
  let prev = 0;
  for (let i = 0; i < arr.length; i++) {
    if (typeof arr[i] === "number") { prev = arr[i]; break; }
  }
  for (let i = 0; i < arr.length; i++) {
    const x = arr[i];
    if (typeof x === "number") prev = x;
    out.push(prev);
  }
  return out;
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const city = CITIES.find((c) => c.value === (ctx.vars && ctx.vars.city)) || CITIES[0];
  const place = t(city.zh, city.en, city.ja, city.ru);
  const src = ctx.sources && ctx.sources.wx;
  let days = null;
  if (src && !src.error && src.daily && Array.isArray(src.daily.time) && src.daily.time.length > 0 &&
      Array.isArray(src.daily.temperature_2m_max) && src.daily.temperature_2m_max.length > 0 &&
      Array.isArray(src.daily.temperature_2m_min) && src.daily.temperature_2m_min.length > 0) {
    days = {
      time: src.daily.time,
      max: filled(src.daily.temperature_2m_max),
      min: filled(src.daily.temperature_2m_min),
    };
  }
  if (!days) {
    const why = src && src.error ? String(src.error) : t("暂无数据", "No data yet", "データなし", "Нет данных");
    const msg = t("未能取到天气：", "Could not fetch weather: ", "天気を取得できませんでした：", "Не удалось получить погоду: ") + why;
    return {
      title: t("七日天气 · ", "7-day weather · ", "7日間天気 · ", "Погода 7д · ") + place,
      icon: "cloud-sun",
      big: "--",
      sub: msg,
      lines: [msg],
      chart: null,
      layout: { title: "show", delta: "hide" },
    };
  }
  const hi = days.max[0];
  const lo = days.min[0];
  return {
    title: t("七日天气 · ", "7-day weather · ", "7日間天気 · ", "Погода 7д · ") + place,
    icon: "cloud-sun",
    big: `${Math.round(hi)}°`,
    sub: `${t("今天", "Today", "今日", "Сегодня")} ${Math.round(lo)}° ~ ${Math.round(hi)}°`,
    lines: [],
    chart: {
      type: "line",
      series: [
        { name: t("最高", "High", "最高", "Макс."), color: "#C26D2D", points: days.max },
        { name: t("最低", "Low", "最低", "Мин."), color: "#4D7EA8", points: days.min },
      ],
      labels: days.time,
      xLabels: [String(days.time[0]), String(days.time[days.time.length - 1])],
    },
    layout: { title: "show", delta: "hide" },
  };
}
