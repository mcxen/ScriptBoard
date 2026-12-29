package bar

func init() {
	builtinTemplates = append(builtinTemplates, rhythmTrackerTemplate)
}

// BuiltinRhythmBar is ScriptBoard's built-in water and standing rhythm
// component. Its menu bar popover records today's progress, while its detail
// page owns a full-window statistics view with curves, a month calendar and a
// daily log.
const BuiltinRhythmBar = `<bar protocol-version="0"
     version="1.2.0"
     id="sb-rhythm"
     title="节律"
     category="life"
     icon="droplet"
     description="Log water and standing breaks from the menu bar, with streaks, 7/14/30-day curves, a month calendar and a daily log."
     surfaces="panel,detail"
     detail-layout="split"
     refresh="60s">
  <inputs>
    <input name="waterGoal" type="number" label="Daily water goal (ml)" default="2000" />
    <input name="standGoal" type="number" label="Daily stands" default="6" />
    <input name="cup" type="select" label="Cup size" default="250">
      <option value="200" label="200 ml" />
      <option value="250" label="250 ml" />
      <option value="300" label="300 ml" />
      <option value="350" label="350 ml" />
      <option value="500" label="500 ml" />
    </input>
  </inputs>
  <script><![CDATA[
    const STORE_KEY = "rhythm_v1";
    const RANGE_KEY = "rhythm_range_v1";
    const VIEW_KEY = "rhythm_view_v1";
    const GUIDE_KEY = "rhythm_guide_v1";
    const MAX_DAYS = 400;
    const MAX_EVENTS = 14;
    const WEEK_ZH = ["一", "二", "三", "四", "五", "六", "日"];
    const WEEK_EN = ["M", "T", "W", "T", "F", "S", "S"];
    const MONTH_EN = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

    let lang = "zh";
    let pal = paletteFor("dark");
    let state = loadState();
    let rangeDays = Number($metrix.storage.get(RANGE_KEY)) || 14;
    let viewMode = $metrix.storage.get(VIEW_KEY) || "curves";
    let guideKey = $metrix.storage.get(GUIDE_KEY) || "overview";
    let lastAction = "";
    let lastActionAt = 0;

    if (rangeDays !== 7 && rangeDays !== 14 && rangeDays !== 30) rangeDays = 14;
    if (viewMode !== "curves" && viewMode !== "calendar" && viewMode !== "log") viewMode = "curves";
    if (guideKey !== "menu" && guideKey !== "overview" && guideKey !== "hydration" && guideKey !== "movement" && guideKey !== "desk") guideKey = "overview";

    function paletteFor(mode) {
      return mode === "light" ? {
        paper: "#F5F4F0", card: "#FFFFFF", line: "#E3E1DA", track: "#EBEAE5",
        text: "#181715", muted: "#625F59", water: "#23537A", stand: "#26725C",
        waterTint: "#E8F0F7", standTint: "#E4F2EB"
      } : {
        paper: "#131314", card: "#1C1C1F", line: "#343438", track: "#363639",
        text: "#F0EFEA", muted: "#AEABA4", water: "#89BBE7", stand: "#6DC6A3",
        waterTint: "#20364A", standTint: "#193C33"
      };
    }

    function tl(zh, en) { return lang === "en" ? en : zh; }

    function pad2(n) { return n < 10 ? "0" + n : String(n); }

    function clamp(n, lo, hi) { return Math.max(lo, Math.min(hi, n)); }

    function setGuide(key) {
      if (key !== "menu" && key !== "overview" && key !== "hydration" && key !== "movement" && key !== "desk") return;
      guideKey = key;
      try { $metrix.storage.set(GUIDE_KEY, key); } catch (e) {}
      $metrix.invalidate();
    }

    function guideArtwork(kind) {
      const blue = kind === "hydration";
      const color = blue ? pal.water : pal.stand;
      const shapes = [0, 1, 2].map(function (i) {
        const x = 160 + i * 320;
        let mark;
        if (blue) {
          const level = 16 + i * 38;
          mark = '<path d="M-60 -60 H60 L46 64 H-46Z"/>' +
            '<rect x="-44" y="' + (56 - level) + '" width="88" height="' + level + '" rx="4" fill="' + color + '" stroke="none" opacity=".36"/>';
        } else if (kind === "desk") {
          mark = '<circle cx="0" cy="0" r="64"/><path d="M0 -46 V0 L' +
            ['38 -18', '38 22', '0 42'][i] + '"/>';
        } else if (kind === "movement") {
          mark = '<circle cx="0" cy="' + (i ? -54 : -30) + '" r="15"/>' + [
            '<path d="M0 -5 V30 H48 V68 M0 8 H45 M-18 6 V48 H22 M-18 48 V68"/>',
            '<path d="M0 -27 V18 M-32 68 L0 18 L32 68 M-44 8 L0 -18 L44 8"/>',
            '<path d="M0 -27 V18 M-32 68 L0 18 L32 68 M-57 -63 L0 -18 L57 -63"/>'
          ][i];
        } else {
          mark = '<path d="M-65 66 H65"/><rect x="-45" y="' + (2 - i * 30) +
            '" width="28" height="' + (50 + i * 30) + '" rx="4" fill="' + pal.water +
            '" stroke="none"/><rect x="12" y="' + (20 - i * 32) + '" width="28" height="' +
            (32 + i * 32) + '" rx="4" fill="' + pal.stand + '" stroke="none"/>';
        }
        return '<g transform="translate(' + x + ' 120)">' + mark +
          (i < 2 ? '<path d="M138 0 H182 M168 -14 L182 0 L168 14" opacity=".40"/>' : '') + '</g>';
      });
      const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="960" height="240" viewBox="0 0 960 240">' +
        '<rect width="960" height="240" fill="' + (blue ? pal.waterTint : pal.standTint) + '"/>' +
        '<g fill="none" stroke="' + color + '" stroke-width="7" stroke-linejoin="round" stroke-linecap="round">' +
        shapes.join("") + '</g></svg>';
      return "data:image/svg+xml;charset=utf-8," + encodeURIComponent(svg);
    }

    function dayKey(d) {
      return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate());
    }

    function todayKey() { return dayKey(new Date()); }

    function addDays(d, n) {
      const x = new Date(d.getTime());
      x.setDate(x.getDate() + n);
      return x;
    }

    function loadState() {
      try {
        const raw = $metrix.storage.get(STORE_KEY);
        if (raw) {
          const parsed = JSON.parse(raw);
          if (parsed && parsed.days && typeof parsed.days === "object") {
            return { v: 1, days: parsed.days };
          }
        }
      } catch (e) {}
      return { v: 1, days: {} };
    }

    function trimState() {
      const keys = Object.keys(state.days).sort();
      if (keys.length > MAX_DAYS) {
        for (let i = 0; i < keys.length - MAX_DAYS; i++) delete state.days[keys[i]];
      }
    }

    function saveState() {
      try {
        trimState();
        $metrix.storage.set(STORE_KEY, JSON.stringify(state));
      } catch (e) {}
    }

    function bucket(key, create) {
      let b = state.days[key];
      if (!b) {
        if (!create) return { w: 0, s: 0, ev: [] };
        b = { w: 0, s: 0, ev: [] };
        state.days[key] = b;
      }
      if (typeof b.w !== "number") b.w = 0;
      if (typeof b.s !== "number") b.s = 0;
      if (!Array.isArray(b.ev)) b.ev = [];
      return b;
    }

    function pushEvent(kind, amount) {
      const b = bucket(todayKey(), true);
      b.ev.unshift({ k: kind, a: amount, t: Date.now() });
      if (b.ev.length > MAX_EVENTS) b.ev.length = MAX_EVENTS;
    }

    function config(env) {
      const inputs = (env && env.inputs) || {};
      return {
        waterGoal: clamp(Math.round(Number(inputs.waterGoal) || 2000), 250, 8000),
        standGoal: clamp(Math.round(Number(inputs.standGoal) || 6), 1, 24),
        cup: clamp(Math.round(Number(inputs.cup) || 250), 100, 750)
      };
    }

    function changeWater(ml) {
      const b = bucket(todayKey(), true);
      const actual = ml > 0 ? Math.round(ml) : -Math.min(b.w, Math.round(-ml));
      if (!actual) return;
      b.w = Math.max(0, b.w + actual);
      pushEvent("w", actual);
      lastAction = (actual > 0 ? "+" : "−") + Math.abs(actual) + " ml";
      lastActionAt = Date.now();
      saveState();
      $metrix.invalidate();
    }

    function changeStand(n) {
      const b = bucket(todayKey(), true);
      const actual = n > 0 ? Math.round(n) : -Math.min(b.s, Math.round(-n));
      if (!actual) return;
      b.s = Math.max(0, b.s + actual);
      pushEvent("s", actual);
      lastAction = (actual > 0 ? "+" : "−") + Math.abs(actual) + " " + tl("次", "stand");
      lastActionAt = Date.now();
      saveState();
      $metrix.invalidate();
    }

    function undoLast() {
      const b = bucket(todayKey(), false);
      if (!b.ev.length) return;
      const e = b.ev.shift();
      if (e.k === "w") b.w = Math.max(0, b.w - e.a);
      else b.s = Math.max(0, b.s - e.a);
      lastAction = tl("已撤销上一条", "Undid the last entry");
      lastActionAt = Date.now();
      saveState();
      $metrix.invalidate();
    }

    function dayStats(key, c) {
      const b = state.days[key] || {};
      const w = Number(b.w) || 0;
      const s = Number(b.s) || 0;
      return {
        w: w,
        s: s,
        waterRatio: clamp(w / c.waterGoal, 0, 1),
        standRatio: clamp(s / c.standGoal, 0, 1),
        waterDone: w >= c.waterGoal,
        standDone: s >= c.standGoal
      };
    }

    function rangeSeries(n, c) {
      const out = [];
      const now = new Date();
      for (let i = n - 1; i >= 0; i--) {
        const d = addDays(now, -i);
        const key = dayKey(d);
        const st = dayStats(key, c);
        out.push({ key: key, date: d, w: st.w, s: st.s, waterRatio: st.waterRatio, standRatio: st.standRatio, waterDone: st.waterDone, standDone: st.standDone });
      }
      return out;
    }

    function currentStreak(metric, c) {
      let d = new Date();
      let run = 0;
      for (let i = 0; i < MAX_DAYS; i++) {
        const st = dayStats(dayKey(d), c);
        const met = metric === "w" ? st.waterDone : st.standDone;
        if (met) run++;
        else if (i !== 0) break;
        d = addDays(d, -1);
      }
      return run;
    }

    function bestStreak(metric, c) {
      const keys = Object.keys(state.days).sort();
      let best = 0;
      let run = 0;
      for (let i = 0; i < keys.length; i++) {
        if (run) {
          const previous = keys[i - 1].split("-");
          const next = new Date(+previous[0], +previous[1] - 1, +previous[2] + 1, 12);
          if (keys[i] !== dayKey(next)) run = 0;
        }
        const st = dayStats(keys[i], c);
        if (metric === "w" ? st.waterDone : st.standDone) {
          run++;
          if (run > best) best = run;
        } else {
          run = 0;
        }
      }
      return best;
    }

    function summarize(days) {
      let wSum = 0;
      let sSum = 0;
      let wDays = 0;
      let sDays = 0;
      for (let i = 0; i < days.length; i++) {
        wSum += days[i].w;
        sSum += days[i].s;
        if (days[i].waterDone) wDays++;
        if (days[i].standDone) sDays++;
      }
      const n = Math.max(1, days.length);
      return {
        wAvg: Math.round(wSum / n),
        sAvg: Math.round((sSum / n) * 10) / 10,
        wRate: Math.round((wDays / n) * 100),
        sRate: Math.round((sDays / n) * 100)
      };
    }

    function weekdayShort(d) {
      const i = (d.getDay() + 6) % 7;
      return lang === "en" ? WEEK_EN[i] : WEEK_ZH[i];
    }

    function shortDate(d) {
      return (d.getMonth() + 1) + "/" + d.getDate();
    }

    function formatDate(d) {
      if (lang === "en") {
        const wd = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"][d.getDay()];
        return wd + ", " + MONTH_EN[d.getMonth()] + " " + d.getDate();
      }
      return d.getFullYear() + "年" + (d.getMonth() + 1) + "月" + d.getDate() + "日 · " + ["周日", "周一", "周二", "周三", "周四", "周五", "周六"][d.getDay()];
    }

    function formatTime(ts) {
      const d = new Date(ts);
      return pad2(d.getHours()) + ":" + pad2(d.getMinutes());
    }

    function label(value, size, color, weight) {
      return h("Text", {
        fontSize: size || 12, fontWeight: weight || 400, textColor: color || pal.muted,
        fontFeatures: "tnum", singleLine: true
      }, String(value));
    }

    function rule() {
      return h("Box", { fillWidth: true, height: 1, background: pal.line });
    }

    function heading(icon, title, color) {
      return h("Row", { gap: 6, alignItems: "center" },
        h("Icon", { name: icon, fontSize: 15, textColor: color }),
        label(title, 14, pal.text, 600)
      );
    }

    function pair(left, right) {
      return h("Row", { fillWidth: true, gap: 14, wrap: true, alignItems: "stretch" }, left, right);
    }

    function card() {
      return h("Column", {
        grow: 1, basis: 298, minWidth: 0, gap: 14, padding: 18,
        background: pal.card, borderWidth: 1, borderColor: pal.line, radius: 12
      }, Array.prototype.slice.call(arguments));
    }

    function metric(c, water) {
      return {
        water: water,
        icon: water ? "droplet" : "person-standing",
        title: water ? tl("喝水", "Water") : tl("站立", "Stand"),
        unit: water ? "ml" : tl("次", "stands"),
        color: water ? pal.water : pal.stand,
        tint: water ? pal.waterTint : pal.standTint,
        goal: water ? c.waterGoal : c.standGoal,
        step: water ? c.cup : 1,
        change: function (n) { if (water) changeWater(n * c.cup); else changeStand(n); }
      };
    }

    function metricView(m, today, compact) {
      const value = m.water ? today.w : today.s;
      const ratio = Math.min(1, value / m.goal);
      const pct = ratio === 1 ? tl("已达标", "Goal met") : Math.min(99, Math.round(100 * ratio)) + "%";
      const delta = "+" + m.step + (compact ? "" : m.water ? " ml" : tl(" 次", " stand"));
      const minus = m.water ? tl("减少一杯", "Remove a cup") : tl("减少一次站立", "Remove a stand");
      const plus = m.water ? tl("喝水 ", "Water ") + m.step + " ml" : tl("站立一次", "Log a stand");
      const segments = Math.ceil(m.goal / m.step);
      const content = [
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          heading(m.icon, m.title, m.color),
          h("Spacer"),
          label(pct, 12, m.color, 600)
        ),
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Row", { alignItems: "end", gap: 5, wrap: true, shrink: 1, minWidth: 0 },
            h("Text", { fontSize: compact ? 25 : 32, fontWeight: 600, letterSpacing: -0.6,
              fontFeatures: "tnum", textColor: pal.text, contentTransition: { numeric: true }, singleLine: true }, String(value)),
            h("Box", { padding: [0, 0, 4, 0] }, label("/ " + m.goal + " " + m.unit, compact ? 12 : 13))
          ),
          h("Spacer"),
          h("Button", { key: m.water ? "rhythm-minus-water" : "rhythm-minus-stand",
            icon: "minus", iconSize: 14, ariaLabel: minus, tooltip: minus,
            width: 32, height: 32, radius: 8, disabled: !value,
            variant: "ghost", borderWidth: 1, borderColor: pal.line, textColor: pal.muted,
            onClick: function () { m.change(-1); } }),
          h("Button", { textColor: m.color, background: m.tint, minWidth: compact ? 64 : 82, height: 32,
            ariaLabel: plus, tooltip: plus, onClick: function () { m.change(1); } }, delta)
        ),
        h("Progress", {
          value: value, max: m.goal, height: 7, radius: 2, color: m.color, trackColor: pal.track,
          style: m.goal % m.step === 0 && value % m.step === 0 && segments <= 16 ? "segmented" : "solid",
          segments: segments
        })
      ];
      if (compact) return h("Column", { fillWidth: true, gap: 6 }, content);
      return card(content);
    }

    function weekStrip(c, compact) {
      const days = rangeSeries(7, c);
      const both = days.filter(function (d) { return d.waterDone && d.standDone; }).length;
      const size = compact ? 36 : 54;
      const empty = !days.some(function (d) { return d.w || d.s; });
      function bar(ratio, color) {
        return h("Box", {
          width: compact ? 7 : 9, height: Math.max(3, Math.round(ratio * size)),
          background: ratio ? color : pal.track, radius: 2
        });
      }
      return h("Column", { fillWidth: true, gap: compact ? 8 : 14 },
        h("Row", { fillWidth: true, alignItems: "center" },
          label(tl("近 7 天节奏", "Last 7 days"), compact ? 13 : 14, pal.text, 600),
          h("Spacer"),
          label(tl("双达标 ", "Both goals  ") + both + " / 7")
        ),
        empty ? h("Column", { fillWidth: true, height: size + 21, alignItems: "center", justify: "center",
          background: pal.paper, radius: 8 }, label(tl("记下第一杯水或第一次站立", "Log a cup or stand to begin"))) :
        h("Row", { fillWidth: true, gap: 4 },
          days.map(function (d, i) {
            const active = i === 6;
            return h("Column", { grow: 1, basis: 0, gap: 5, alignItems: "center",
              tooltip: shortDate(d.date) + " · " + d.w + " ml · " + d.s + " " + tl("次", "stands") },
              h("Row", { alignItems: "end", height: size, gap: 3 },
                bar(d.waterRatio, pal.water), bar(d.standRatio, pal.stand)
              ),
              label(active ? tl("今", "Now") : weekdayShort(d.date), 12, active ? pal.text : pal.muted, active ? 600 : 400)
            );
          })
        )
      );
    }

    function undoButton(b) {
      return h("Button", {
        key: "rhythm-undo", icon: "rotate-ccw", variant: "ghost", textColor: pal.muted, disabled: !b.ev.length,
        ariaLabel: tl("撤销上一次", "Undo last"), onClick: undoLast
      }, tl("撤销", "Undo"));
    }

    function renderPanel(env) {
      const c = config(env);
      const today = bucket(todayKey(), false);
      const last = today.ev[0];
      const recent = lastAction && Date.now() - lastActionAt < 60000;
      const feedback = recent ? lastAction : last ? tl("上次 ", "Last ") + formatTime(last.t) : "";
      return h("Column", {
        preferredWidth: 332, preferredHeight: 408, dynamicHeight: true,
        fillWidth: true, adaptColors: false, safeArea: true,
        background: pal.card, borderWidth: 1, borderColor: pal.line, radius: 14,
        padding: [14, 16, 12, 16], gap: 12
      },
        h("Row", { fillWidth: true, gap: 7, alignItems: "center" },
          h("Icon", { name: "activity", fontSize: 18, textColor: pal.water }),
          label(tl("今日节律", "Daily rhythm"), 16, pal.text, 600),
          h("Spacer"),
          label(formatDate(new Date()))
        ),
        rule(),
        metricView(metric(c, true), today, true),
        metricView(metric(c, false), today, true),
        rule(),
        weekStrip(c, true),
        rule(),
        h("Row", { fillWidth: true, alignItems: "center", gap: 4 },
          undoButton(today),
          label(feedback),
          h("Spacer"),
          h("Button", { background: pal.paper, textColor: pal.text, icon: "chart-line",
            ariaLabel: tl("统计详情", "Insights"), onClick: function () { $metrix.openDetail(); }
          }, tl("统计详情", "Insights"))
        )
      );
    }

    function chartCard(m, days, average, rate) {
      const values = days.map(function (d) { return m.water ? d.w : d.s; });
      const top = Math.max(m.goal, Math.max.apply(null, values));
      const labels = [0, 1, 2, 3].map(function (i) {
        return label(shortDate(days[Math.round(i * (days.length - 1) / 3)].date));
      });
      return card(
        h("Row", { fillWidth: true, alignItems: "center" },
          heading(m.icon, m.water ? tl("喝水曲线", "Water curve") : tl("站立节律", "Stand rhythm"), m.color),
          h("Spacer"),
          label(tl("达标率 ", "Goal rate ") + rate + "%", 12, m.color, 600)
        ),
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          label(tl("日均", "Daily avg")),
          label(average + " " + m.unit, 17, pal.text, 600),
          h("Spacer"),
          label(tl("目标 ", "Goal ") + m.goal + " " + m.unit)
        ),
        !values.some(function (v) { return v > 0; }) ? h("Column", { fillWidth: true, height: 114, background: pal.paper, radius: 8,
          alignItems: "center", justify: "center" },
          label(m.water ? tl("这段时间还没有喝水记录", "No water entries in this range") :
            tl("这段时间还没有站立记录", "No stands in this range"))
        ) : h("Chart", {
          type: m.water ? "area" : "bar", height: 114, fillWidth: true, curve: "monotone",
          strokeWidth: 2, xDomain: [0, days.length - 1], yDomain: [0, top * 1.12],
          referenceLine: { value: m.goal, color: pal.muted },
          series: [{
            name: m.title, color: m.color, fill: { from: 0.18, to: 0 },
            points: values.map(function (v, i) { return { x: i, y: v }; })
          }]
        }),
        h("Row", { fillWidth: true, justify: "spaceBetween" }, labels)
      );
    }

    function streakCard(c) {
      function row(m) {
        const key = m.water ? "w" : "s";
        return h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: m.icon, textColor: m.color, fontSize: 15 }),
          label(m.title, 13, pal.text),
          h("Spacer"),
          label(currentStreak(key, c) + tl(" 天", "d"), 17, pal.text, 600),
          label(tl("最佳 ", "Best ") + bestStreak(key, c) + tl(" 天", "d"))
        );
      }
      return card(
        label(tl("连续达标", "Streaks"), 14, pal.text, 600),
        row(metric(c, true)), rule(), row(metric(c, false))
      );
    }

    function legendItem(color, label) {
      return h("Row", { alignItems: "center", gap: 4 },
        h("Box", { width: 5, height: 5, radius: 3, background: color }),
        h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true }, label)
      );
    }

    function monthCalendar(c) {
      const now = new Date();
      const first = new Date(now.getFullYear(), now.getMonth(), 1, 12);
      const offset = (first.getDay() + 6) % 7;
      const start = addDays(first, -offset);
      const weeks = [];
      const n = new Date(now.getFullYear(), now.getMonth() + 1, 0).getDate();
      const current = todayKey();
      for (let w = 0; w * 7 < n + offset; w++) {
        const cells = [];
        for (let i = 0; i < 7; i++) {
          const d = addDays(start, w * 7 + i);
          const key = dayKey(d);
          const st = dayStats(key, c);
          const inMonth = d.getMonth() === now.getMonth();
          const isToday = key === current;
          cells.push(h("Column", {
            grow: 1,
            basis: 0,
            minHeight: 54,
            padding: [4, 5],
            gap: 3,
            radius: 7,
            background: inMonth ? pal.paper : "transparent",
            borderWidth: 1,
            borderColor: isToday ? pal.water : "transparent",
            tooltip: inMonth
              ? shortDate(d) + " · " + tl("水 ", "Water ") + st.w + "/" + c.waterGoal + " ml · " + tl("站 ", "Stand ") + st.s + "/" + c.standGoal
              : null
          },
            inMonth ? h("Text", { fontSize: 12, fontFeatures: "tnum", textColor: isToday ? pal.water : pal.muted, singleLine: true }, String(d.getDate())) : null,
            inMonth && key <= current ? h("Column", { fillWidth: true, gap: 4 },
              h("Progress", { value: st.w, max: c.waterGoal, height: 4, color: pal.water, trackColor: pal.line }),
              h("Progress", { value: st.s, max: c.standGoal, height: 4, color: pal.stand, trackColor: pal.line })
            ) : null
          ));
        }
        weeks.push(h("Row", { fillWidth: true, gap: 4, alignItems: "stretch" }, cells));
      }
      const head = h("Row", { fillWidth: true, gap: 4 },
        WEEK_ZH.map(function (_, i) {
          return h("Text", { grow: 1, basis: 0, fontSize: 12, textColor: pal.muted, textAlign: "center", singleLine: true }, lang === "en" ? WEEK_EN[i] : WEEK_ZH[i]);
        })
      );
      return h("Column", { fillWidth: true, gap: 4 }, head, weeks);
    }

    function controlsRow() {
      return h("Row", { fillWidth: true, alignItems: "center", gap: 8, wrap: true, justify: "spaceBetween" },
        h("Segmented", {
          key: "rhythm-view", fillWidth: false, width: 210,
          title: tl("视图", "View"),
          value: viewMode,
          options: [
            { value: "curves", label: tl("曲线", "Curves") },
            { value: "calendar", label: tl("月历", "Calendar") },
            { value: "log", label: tl("明细", "Log") }
          ],
          onChange: function (v) {
            viewMode = String(v);
            $metrix.storage.set(VIEW_KEY, viewMode);
            $metrix.invalidate();
          }
        }),
        viewMode === "calendar" ? null : h("Segmented", {
          key: "rhythm-range", variant: "inline", fontSize: 13, gap: 14, color: pal.water,
          title: tl("范围", "Range"),
          value: String(rangeDays),
          options: [
            { value: "7", label: tl("7 天", "7D") },
            { value: "14", label: tl("14 天", "14D") },
            { value: "30", label: tl("30 天", "30D") }
          ],
          onChange: function (v) {
            rangeDays = Number(v) || 14;
            $metrix.storage.set(RANGE_KEY, String(rangeDays));
            $metrix.invalidate();
          }
        })
      );
    }

    function curvesView(c, days) {
      const avg = summarize(days);
      return h("Column", { fillWidth: true, gap: 14 },
        pair(chartCard(metric(c, true), days, avg.wAvg, avg.wRate), chartCard(metric(c, false), days, avg.sAvg, avg.sRate)),
        pair(streakCard(c), card(weekStrip(c, false)))
      );
    }

    function sheet() {
      return h("Column", { fillWidth: true, background: pal.card, borderColor: pal.line, borderWidth: 1,
        radius: 12, padding: 16, gap: 12 }, Array.prototype.slice.call(arguments));
    }

    function calendarView(c) {
      const now = new Date();
      return sheet(
        h("Row", { fillWidth: true, alignItems: "center" },
          heading("calendar-days", tl("本月节律", "This month"), pal.water),
          h("Spacer"),
          label(now.getFullYear() + " / " + pad2(now.getMonth() + 1))
        ),
        monthCalendar(c),
        h("Row", { gap: 12, alignItems: "center" },
          legendItem(pal.water, tl("喝水进度", "Water progress")),
          legendItem(pal.stand, tl("站立进度", "Stand progress"))
        )
      );
    }

    function logView(c, days) {
      function row(a, b, d, e, color) {
        return h("Row", { fillWidth: true, alignItems: "center", gap: 4 },
          [a, b, d, e].map(function (text, i) {
            return h("Text", { grow: 1, basis: 0, singleLine: true, fontFeatures: "tnum",
              fontSize: 12, textColor: i === 3 || !color ? color || pal.muted : pal.text,
              textAlign: i ? "right" : "left" }, text);
          })
        );
      }
      return sheet(
        label(tl("最近 ", "Last ") + rangeDays + tl(" 天记录", " days"), 14, pal.text, 600),
        row(tl("日期", "Date"), tl("喝水", "Water"), tl("站立", "Stands"), tl("达标", "Goals")),
        days.slice().reverse().map(function (d) {
          const status = d.waterDone && d.standDone ? tl("双达标", "Both") : d.waterDone ? tl("喝水", "Water") : d.standDone ? tl("站立", "Stand") : "—";
          return h("Column", { key: d.key, fillWidth: true, gap: 10 },
            rule(),
            row(d.key === todayKey() ? tl("今天", "Today") : shortDate(d.date),
              d.w + " ml", String(d.s), status, d.standDone ? pal.stand : d.waterDone ? pal.water : pal.muted)
          );
        })
      );
    }

    function overview(c, days, today) {
      return h("Scroll", { key: "rhythm-overview-page", fillWidth: true, fillHeight: true },
        h("Column", { fillWidth: true, padding: [20, 20, 24, 20], gap: 16, adaptColors: false },
          h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
            h("Column", { gap: 4 },
              label(tl("节律统计", "Rhythm insights"), 24, pal.text, 600),
              label(formatDate(new Date()), 13)
            ),
            h("Spacer"),
            undoButton(bucket(todayKey(), false))
          ),
          pair(metricView(metric(c, true), today, false), metricView(metric(c, false), today, false)),
          controlsRow(),
          viewMode === "calendar" ? calendarView(c) : viewMode === "log" ? logView(c, days) : curvesView(c, days)
        )
      );
    }

    function guideRow(key, iconName, title, subtitle) {
      return h("ListRow", {
        key: "rhythm-guide-" + key,
        title: title,
        subtitle: subtitle,
        icon: iconName,
        active: guideKey === key,
        chevron: guideKey !== key,
        onClick: function () { setGuide(key); }
      });
    }

    function recentEntries() {
      const events = bucket(todayKey(), false).ev;
      if (!events.length) return null;
      return h("Column", { fillWidth: true, gap: 12, padding: [14, 8] },
        rule(),
        label(tl("今天的记录", "Today’s entries"), 12, pal.muted, 600),
        events.slice(0, 5).map(function (event) {
          const water = event.k === "w";
          return h("Row", { fillWidth: true, alignItems: "center", gap: 7 },
            h("Icon", { name: water ? "droplet" : "person-standing", textColor: water ? pal.water : pal.stand, fontSize: 14 }),
            label((event.a > 0 ? "+" : "") + event.a + (water ? " ml" : tl(" 次", " ×")), 13, pal.text),
            h("Spacer"),
            label(formatTime(event.t))
          );
        })
      );
    }

    function guideSidebar(c, today) {
      return h("Scroll", { key: "rhythm-guide-list", fillWidth: true, fillHeight: true },
        h("Column", { fillWidth: true, adaptColors: false, padding: [20, 12], gap: 8 },
          h("Column", { fillWidth: true, gap: 8, padding: [4, 8, 12, 8] },
            heading("activity", tl("今日节律", "Daily rhythm"), pal.water),
            label(today.w + " / " + c.waterGoal + " ml · " + today.s + " / " + c.standGoal + " " + tl("次", "stands"))
          ),
          guideRow("overview", "chart-column", tl("数据概览", "Overview"), tl("曲线、月历与明细", "Trends, calendar and log")),
          h("Box", { padding: [14, 8, 0, 8] }, label(tl("习惯指南", "Habit guides"), 12, pal.muted, 600)),
          guideRow("hydration", "droplet", tl("补水节奏", "Hydration"), tl("把目标拆成每一杯", "One cup at a time")),
          guideRow("movement", "person-standing", tl("站立与恢复", "Movement"), tl("从一分钟舒展开始", "One-minute stretches")),
          guideRow("desk", "calendar-days", tl("久坐节律", "Desk rhythm"), tl("在工作间隙起身", "Break up long sessions")),
          recentEntries()
        )
      );
    }

    function guidePage(key, title, subtitle, markdownText, artworkKind) {
      const illustration = guideArtwork(artworkKind);
      const summary = guideArtwork("overview");
      return h("Scroll", { key: "rhythm-guide-" + key + "-page", fillWidth: true, fillHeight: true },
        h("Column", {
          fillWidth: true,
          minHeight: 560,
          padding: [24, 26, 30, 26],
          gap: 18
        },
          h("Column", { fillWidth: true, gap: 4 },
            h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true }, tl("节律指南", "Rhythm guide")),
            h("Text", { fontSize: 24, fontWeight: 600, letterSpacing: -0.5, textColor: pal.text, singleLine: true }, title),
            h("Text", { fontSize: 13, textColor: pal.muted, wrap: true }, subtitle)
          ),
          h("Markdown", {
            key: "rhythm-guide-" + key + "-copy",
            text: markdownText,
            fontSize: 14,
            fillWidth: true
          }),
          h("Gallery", {
            key: "rhythm-guide-" + key + "-gallery",
            layout: "carousel",
            height: 280,
            radius: 14,
            gap: 10,
            fillWidth: true,
            items: [
              {
                src: illustration,
                thumb: illustration,
                title: title,
                caption: subtitle,
                alt: title
              },
              {
                src: summary,
                thumb: summary,
                title: tl("从面板到详情", "Panel to detail"),
                caption: tl("随手记下每一杯水和每一次起身，周末再回顾。", "Record each cup and break, then look back over your week."),
                alt: tl("节律数据概览", "Rhythm overview")
              }
            ]
          })
        )
      );
    }

    function guideContent(c, days, today) {
      if (guideKey === "hydration") {
        return guidePage(
          "hydration",
          tl("补水节奏", "Hydration rhythm"),
          tl("每天的目标是 ", "Daily goal: ") + c.waterGoal + " ml" + tl("，每杯 ", ", cup size: ") + c.cup + " ml",
          [
            "## " + tl("先固定触发点", "Start with reliable triggers"),
            tl("- 起床后先补一杯水。", "- Drink one cup after waking."),
            tl("- 每完成一段专注工作，再补一杯。", "- Add a cup after each focused work block."),
            tl("- 用杯子容量换算目标，不反复心算。", "- Use cup size to translate the goal without mental arithmetic."),
            "",
            "> " + tl("面板负责快速记录。想看哪天喝得少，可以打开月历。", "Log each cup in the panel. Open the calendar to spot low days.")
          ].join("\n"),
          "hydration"
        );
      }
      if (guideKey === "movement") {
        return guidePage(
          "movement",
          tl("站立与恢复", "Movement & recovery"),
          tl("今天计划起身 ", "Your goal today is ") + c.standGoal + tl(" 次，从一分钟的舒展开始。", " standing breaks. Start with a one-minute stretch."),
          [
            "## " + tl("让动作足够小", "Keep the action small"),
            tl("- 每次起身只完成一分钟舒展。", "- Stand for a one-minute stretch."),
            tl("- 以完成次数为目标，不追踪复杂动作。", "- Track completed breaks instead of complex exercises."),
            tl("- 连续达标后，再逐步增加次数。", "- Increase frequency only after the streak feels stable."),
            "",
            "### " + tl("记录小习惯", "Logging a break"),
            tl("每次回到座位就记一次。记重了，可以撤销上一条。", "Log a stand when you return to your seat. Use Undo if you log twice.")
          ].join("\n"),
          "movement"
        );
      }
      if (guideKey === "desk") {
        return guidePage(
          "desk",
          tl("久坐节律", "Desk rhythm"),
          tl("挑一个每天重复的动作，提醒自己起身走走。", "Use a daily routine as your cue to get up and move."),
          [
            "## " + tl("试试这三个时机", "Three moments to try"),
            tl("- 会议结束后站立一次。", "- Stand once after a meeting."),
            tl("- 提交或保存一个阶段成果后活动。", "- Move after committing or saving a milestone."),
            tl("- 等待构建、上传或同步时走动。", "- Walk while a build, upload or sync is running."),
            "",
            "> " + tl("先选一个最常遇到的时机，坚持一周，再从曲线里看看哪几天容易忘记。", "Pick one regular cue. After a week, check the trend to see which days you tend to miss.")
          ].join("\n"),
          "desk"
        );
      }

      return overview(c, days, today);
    }

    function renderDetail(env) {
      const c = config(env);
      const days = rangeSeries(rangeDays, c);
      const today = dayStats(todayKey(), c);
      return h("Split", {
        key: "rhythm-detail",
        layout: "split",
        preferredWidth: 1120,
        preferredHeight: 760,
        sidebarWidth: 238,
        collapseWidth: 760,
        activeDetail: guideKey !== "menu",
        detailKey: guideKey,
        backLabel: tl("目录", "Contents"),
        onBack: function () { setGuide("menu"); }
      },
        guideSidebar(c, today),
        guideContent(c, days, today)
      );
    }

    export default {
      async scheduled() {
        $metrix.invalidate();
      },
      render(env) {
        lang = !env || !env.lang || env.lang === "zh" ? "zh" : "en";
        pal = paletteFor(env && env.theme);
        const c = config(env);
        const b = bucket(todayKey(), false);
        const cups = Math.floor(b.w / c.cup);
        const goalCups = Math.ceil(c.waterGoal / c.cup);
        const trayTitle = Math.min(cups, 99) + "/" + goalCups + " · " + Math.min(b.s, 99) + "/" + c.standGoal;
        return {
          tray: {
            title: trayTitle,
            icon: "lucide:droplet",
            tooltip: tl(
              "喝水 " + b.w + "/" + c.waterGoal + " ml · 站立 " + b.s + "/" + c.standGoal + " 次",
              "Water " + b.w + "/" + c.waterGoal + " ml · Stand " + b.s + "/" + c.standGoal
            ),
            menu: [
              { label: tl("喝水 +" + c.cup + " ml", "Water +" + c.cup + " ml"), onClick: function () { changeWater(c.cup); } },
              { label: tl("站立 +1 次", "Stand +1"), onClick: function () { changeStand(1); } },
              { separator: true },
              { label: tl("统计详情", "Insights"), onClick: function () { $metrix.openDetail(); } },
              { label: tl("撤销上一次", "Undo last"), onClick: function () { undoLast(); } }
            ]
          },
          panel: renderPanel(env),
          detail: renderDetail(env)
        };
      }
    };
  ]]></script>
</bar>`

var rhythmTrackerTemplate = Template{
	ID:               "sb-rhythm",
	Name:             "Water & Stand Rhythm Tracker",
	Style:            "Paper & Ink / Daily Rhythm",
	Category:         "life",
	Icon:             "droplet",
	Description:      "Record water and standing breaks from a compact panel, then open a split detail workspace with statistics, habit guides, rich text and an image gallery.",
	RecommendedWidth: 332,
	Tags:             []string{"health", "water", "standing", "habit", "count", "streak", "charts"},
	Features:         []string{"surfaces=\"panel,detail\"", "detail-layout=\"split\"", "light and dark palettes", "segmented Progress", "7-day rhythm strip", "Chart(area)", "Chart(bar)", "$metrix.storage", "$metrix.openDetail", "Split master-detail", "Markdown", "Gallery", "Segmented", "month calendar"},
	DesignNotes:      "The compact panel and split detail view share logging controls, ink colors and daily goals. Detail adds a date range, charts, a calendar, daily records and habit guides.",
	Source:           BuiltinRhythmBar,
}
