// Offline design sample, not a live forecast. All surfaces read this record.
const weather = {now: 18, humidity: 72, wind: 9, hourly: [[12, 19], [15, 21], [18, 17]], daily: [[15, 21], [14, 20], [13, 19]]};
const words = {
  zh: ["杭州", "雨后转晴", "逐时预报", "未来三天", "今天", "明天", "后天", "湿度", "风速", "查看完整预报", "示例预报"],
  en: ["Hangzhou", "Clearing after rain", "Hourly forecast", "Three-day outlook", "Today", "Tomorrow", "Day three", "Humidity", "Wind", "Open full forecast", "Sample forecast"],
  ja: ["杭州", "雨のち晴れ", "時間別予報", "3日間の予報", "今日", "明日", "明後日", "湿度", "風速", "詳しい予報を見る", "サンプル予報"],
  ru: ["Ханчжоу", "После дождя ясно", "По часам", "На три дня", "Сегодня", "Завтра", "Послезавтра", "Влажность", "Ветер", "Открыть прогноз", "Пример прогноза"]
};

export default {
  render(env) {
    const [city, sky, hourly, daily, today, tomorrow, later, humidity, wind, open, sample] = words[env.lang] || words.en;
    const useF = localStorage.getItem("unit") === "F";
    const temp = n => (useF ? Math.round(n * 9 / 5 + 32) : n) + (useF ? "°F" : "°C");
    const ink = (label, size, weight, tone) => h("Text", {fontSize:size, fontWeight:weight, textColor:tone || "text"}, label);
    const line = (left, right) => h("Row", {fillWidth:true, alignItems:"center", gap:8},
      ink(left, 14, 450), h("Spacer"), ink(right, 15, 600));
    const section = (title, rows) => h("Column", {fillWidth:true, grow:1, minWidth:0, gap:12, padding:16, radius:12, background:"surfaceSubtle"},
      ink(title, 12, 650, "textMuted"), ...rows);
    const hours = () => section(hourly, weather.hourly.map(([hour,n]) => line(hour + ":00", temp(n))));
    const days = () => section(daily, weather.daily.map(([lo,hi],i) => line([today,tomorrow,later][i], temp(lo) + " / " + temp(hi))));
    const hero = () => h("Column", {fillWidth:true, gap:5},
      ink(city, 15, 600), ink(temp(weather.now), 38, 650), ink(sky, 14, 450, "textMuted"));
    const metrics = () => h("Row", {fillWidth:true, gap:14, wrap:true},
      ink(humidity + " · " + weather.humidity + "%", 13, 500), ink(wind + " · " + weather.wind + " km/h", 13, 500));
    const compact = h("Summary", {title:city, big:temp(weather.now), sub:sky});
    const card = h("Adaptive", {}, compact,
      h("Column", {atWidth:290, atHeight:140, padding:16, gap:12}, hero(), metrics()));
    const grid = wide => h(wide ? "Row" : "Column", {fillWidth:true, alignItems:"stretch", gap:12}, hours(), days());
    const sheet = wide => h("Column", {atWidth:wide ? 620 : 0, fillWidth:true, padding:16, gap:16},
      ink(sample, 12, 550, "textMuted"), hero(), metrics(), grid(wide));
    return {
      title: city, big: temp(weather.now), sub: sky, card,
      panel: h("Column", {preferredWidth:376, padding:16, gap:12},
        hero(), metrics(), h("Divider"),
        h("Row", {fillWidth:true, gap:8, wrap:true},
          h("Button", {key:"unit", onClick:()=>localStorage.setItem("unit", useF ? "C" : "F")}, useF ? "°C" : "°F"),
          h("Button", {key:"forecast", onClick:()=>$metrix.openDetail()}, open))),
      detail: h("Adaptive", {maxWidth:920}, sheet(false), sheet(true))
    };
  }
};
