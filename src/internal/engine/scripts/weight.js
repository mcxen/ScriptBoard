// 体重记录：每次录入是一个点，用点状图展示；标签是录入的日期和时间。
// 语言：meta({lang}) 和 render(ctx) 都带 lang（"zh"、"en"、"ja"、"ru"）。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

export function meta(a) {
  setLang(a && a.lang);
  return {
    name: t("体重记录", "Weight log", "体重記録", "Дневник веса"),
    description: t("记录体重并画出变化", "Log your weight and chart it", "体重を記録して推移をグラフ表示", "Запись веса и график динамики"),
    version: "1.1.1",
    platforms: ["desktop", "mobile"],
    needs: [],
    icon: "scale",
    inputs: [{ metric: "weight", label: t("体重", "Weight", "体重", "Вес"), unit: "kg", step: 0.1 }],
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
    ],
    sources: {},
  };
}

// 本地日期与时间（由宿主给出时区偏移，不依赖 Date 的时区实现）。
function dayIndex(t, off) {
  return Math.floor((t + off * 1000) / 86400000);
}
function pad(n) {
  return (n < 10 ? "0" : "") + n;
}
// 从 1970-01-01 起的天数换算成 [月, 日]。
function monthDay(z) {
  z += 719468;
  const era = Math.floor(z / 146097);
  const doe = z - era * 146097;
  const yoe = Math.floor((doe - Math.floor(doe / 1460) + Math.floor(doe / 36524) - Math.floor(doe / 146096)) / 365);
  const doy = doe - (365 * yoe + Math.floor(yoe / 4) - Math.floor(yoe / 100));
  const mp = Math.floor((5 * doy + 2) / 153);
  const d = doy - Math.floor((153 * mp + 2) / 5) + 1;
  const m = mp < 10 ? mp + 3 : mp - 9;
  return [m, d];
}
function mmdd(day) {
  const md = monthDay(day);
  return pad(md[0]) + "-" + pad(md[1]);
}
function hhmm(t, off) {
  const s = (((t + off * 1000) % 86400000) + 86400000) % 86400000;
  return pad(Math.floor(s / 3600000)) + ":" + pad(Math.floor((s % 3600000) / 60000));
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const unit = ctx.settings.weightUnit === "斤" ? "斤" : "kg";
  const k = unit === "斤" ? 2 : 1;
  const days = ctx.view.range ?? 0;
  const since = days > 0 ? ctx.now - days * 86400000 : 0;
  const all = (ctx.metrics.weight ?? []).slice().sort((a, b) => a.t - b.t);
  const pts = all.filter((p) => p.t >= since);
  if (pts.length === 0) {
    return {
      title: t("体重", "Weight", "体重", "Вес"),
      icon: "scale",
      big: "--",
      sub: t("还没有记录", "No records yet", "まだ記録がありません", "Пока нет записей"),
      lines: [t("在「编辑」页录入第一条体重", "Record your first weight in Edit", "「編集」ページで最初の体重を記録", "Добавьте первую запись в разделе Правка")],
      chart: null,
    };
  }
  const off = ctx.tzOffset || 0;
  const recent = pts.slice(-40);
  const v = recent.map((p) => p.v * k);
  const labels = recent.map((p) => mmdd(dayIndex(p.t, off)) + " " + hhmm(p.t, off));
  const last = v[v.length - 1];
  // 近一周基线：最后一次称重往前 7 天窗口内的首个有效记录（稀疏记录也不会错位到数月前）。
  const lastT = recent[recent.length - 1].t;
  const weekStart = lastT - 7 * 86400000;
  let week = v[0];
  for (let i = 0; i < recent.length; i++) {
    if (recent[i].t >= weekStart) { week = v[i]; break; }
  }
  const d = last - week;
  return {
    title: `${t("体重", "Weight", "体重", "Вес")} · ${unit}`,
    icon: "scale",
    big: `${last.toFixed(1)} ${unit}`,
    sub: `${t("近一周", "Last week", "直近1週間", "За неделю")} ${d >= 0 ? "+" : ""}${d.toFixed(1)} ${unit}`,
    lines: [
      t(
        `范围内 ${pts.length} 次 · 共 ${all.length} 次记录`,
        `${pts.length} in range · ${all.length} records in all`,
        `期間内 ${pts.length} 件 · 合計 ${all.length} 件`,
        `В периоде: ${pts.length} · всего: ${all.length}`
      ),
    ],
    chart: {
      type: "dot",
      series: [{ name: t("体重", "Weight", "体重", "Вес"), color: "#3B82F6", points: v }],
      labels: labels,
      xLabels: [mmdd(dayIndex(recent[0].t, off)), mmdd(dayIndex(recent[recent.length - 1].t, off))],
    },
    layout: { title: "show" },
  };
}
