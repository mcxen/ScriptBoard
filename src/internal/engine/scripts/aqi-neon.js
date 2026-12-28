// 空气质量霓虹条：复制自空气质量，改用独立霓虹/分段进度条直出 US AQI、PM2.5、PM10，
// 并按空气质量等级自动切换绿 / 黄 / 橙 / 红霓虹色，无多余图表与详情控件。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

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
    name: t("空气质量", "Air quality", "空気質", "Качество воздуха"),
    description: t(
      "用进度条展示所选城市的 US AQI、PM2.5 与 PM10 等级",
      "Progress bars for US AQI, PM2.5 and PM10",
      "選択した都市の US AQI・PM2.5・PM10 をバー表示",
      "Шкалы US AQI, PM2.5 и PM10 для выбранного города"
    ),
    version: "1.1.1",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "wind",
    vars: [
      {
        key: "city",
        label: t("城市", "City", "都市", "Город"),
        default: CITIES[0].value,
        options: CITIES.map((c) => ({ value: c.value, label: t(c.zh, c.en, c.ja, c.ru) })),
      },
    ],
    dims: [
      {
        key: "style",
        label: t("进度条样式", "Bar style", "バースタイル", "Стиль шкалы"),
        options: [
          { value: 0, label: t("霓虹", "Neon", "ネオン", "Неон") },
          { value: 1, label: t("分段", "Segmented", "セグメント", "Сегменты") },
        ],
      },
    ],
    sources: {
      air: "https://air-quality-api.open-meteo.com/v1/air-quality?{city}&current=pm2_5,pm10,us_aqi&timezone=auto",
    },
  };
}

function num(x) {
  const n = typeof x === "number" ? x : parseFloat(x);
  return n === n ? n : 0;
}

function levelInfo(aqi) {
  if (aqi <= 50) return { label: t("优", "Good", "良好", "Хорошо"), color: "#00F5D4", to: "#22C55E" };
  if (aqi <= 100) return { label: t("良", "Moderate", "普通", "Умеренно"), color: "#38BDF8", to: "#00F5D4" };
  if (aqi <= 150) return { label: t("轻度污染", "Sensitive", "敏感層に影響", "Умеренно вредно"), color: "#F59E0B", to: "#FB923C" };
  if (aqi <= 200) return { label: t("中度污染", "Unhealthy", "健康に影響", "Вредно"), color: "#FB923C", to: "#FF2A85" };
  return { label: t("重度污染", "Hazardous", "危険", "Опасно"), color: "#FF2A85", to: "#A855F7" };
}

function pmColor(v, good, warn) {
  if (v <= good) return ["#00F5D4", "#22C55E"];
  if (v <= warn) return ["#F59E0B", "#FB923C"];
  return ["#FF2A85", "#A855F7"];
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const city = CITIES.find((c) => c.value === (ctx.vars && ctx.vars.city)) || CITIES[0];
  const place = t(city.zh, city.en, city.ja, city.ru);
  const title = t(place + "空气 · 霓虹指标", place + " air · neon", place + "の空気質 · ネオン", "Воздух · " + place);
  const src = ctx.sources && ctx.sources.air;
  if (!src || src.error) {
    const why = src && src.error ? String(src.error) : t("无数据", "no data", "データなし", "нет данных");
    return {
      title: title,
      icon: "wind",
      big: "--",
      sub: t("未能取到空气质量：", "Could not fetch air quality: ", "空気質を取得できませんでした：", "Не удалось получить AQI: ") + why,
      lines: [t("需要网络才能取实时空气质量", "Needs the network for live air quality", "リアルタイム空気質の取得にはネットワークが必要です", "Для получения AQI требуется сеть")],
      chart: null,
    };
  }
  const cur = src.current || {};
  const aqi = num(cur.us_aqi);
  const pm25 = num(cur.pm2_5);
  const pm10 = num(cur.pm10);
  if (aqi <= 0 && pm25 <= 0 && pm10 <= 0) {
    return {
      title: title,
      icon: "wind",
      big: "--",
      sub: t("接口没有返回空气质量", "The feed returned no air quality", "フィードから空気質データが返されませんでした", "Источник не вернул данные"),
      lines: [],
      chart: null,
    };
  }

  // 当 US AQI 缺测（0）但 PM2.5/PM10 有值时，按 PM 档位推等级，避免把污染误报为「优」。
  let pmDerivedAqi = 0;
  if (aqi <= 0) {
    if (pm25 > 0) pmDerivedAqi = pm25 <= 12 ? 25 : pm25 <= 35.4 ? 75 : pm25 <= 55.4 ? 125 : pm25 <= 150.4 ? 175 : 225;
    else pmDerivedAqi = pm10 <= 54 ? 25 : pm10 <= 154 ? 75 : pm10 <= 254 ? 125 : 225;
  }
  const lv = levelInfo(aqi > 0 ? aqi : pmDerivedAqi);
  const c25 = pmColor(pm25, 35, 75);
  const c10 = pmColor(pm10, 50, 150);
  const style = Number(ctx.view && ctx.view.style) === 1 ? "segmented" : "neon";
  const items = [];
  if (aqi > 0) {
    items.push({ name: "US AQI", value: Math.round(aqi), max: 300, unit: "", color: lv.color, to: lv.to });
  }
  if (pm25 > 0) {
    items.push({ name: "PM2.5", value: Math.round(pm25 * 10) / 10, max: 150, unit: " µg/m³", color: c25[0], to: c25[1] });
  }
  if (pm10 > 0) {
    items.push({ name: "PM10", value: Math.round(pm10 * 10) / 10, max: 250, unit: " µg/m³", color: c10[0], to: c10[1] });
  }

  return {
    title: title,
    icon: "wind",
    big: aqi > 0 ? "AQI " + Math.round(aqi) : pm25.toFixed(1),
    sub: place + " · " + lv.label,
    lines: cur.time ? [String(cur.time).replace("T", " ")] : [],
    progressBar: {
      style: style,
      height: 10,
      track: "dark",
      glow: 1.0,
      segments: 12,
      items: items,
    },
    layout: { legend: "hide" },
  };
}
