package bar

func init() {
	builtinTemplates = append(builtinTemplates, rhythmTrackerTemplate)
}

// BuiltinRhythmBar is ScriptBoard's built-in water and standing rhythm
// component. Its menu bar popover records today's progress, while its detail
// page owns a full-window statistics view with curves, a month calendar and a
// daily log.
const BuiltinRhythmBar = `<bar protocol-version="0"
     version="1.0.0"
     id="sb-rhythm"
     title="节律"
     category="life"
     icon="droplet"
     description="Log water and standing breaks from the menu bar, with streaks, 7/14/30-day curves, a month calendar and a daily log."
     refresh="60s"
     material="glass">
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
    const MAX_DAYS = 400;
    const MAX_EVENTS = 14;
    const WEEK_ZH = ["一", "二", "三", "四", "五", "六", "日"];
    const WEEK_EN = ["M", "T", "W", "T", "F", "S", "S"];
    const MONTH_EN = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

    let lang = "zh";
    let state = loadState();
    let rangeDays = Number($metrix.storage.get(RANGE_KEY)) || 14;
    let viewMode = $metrix.storage.get(VIEW_KEY) || "curves";
    let lastAction = "";
    let lastActionAt = 0;

    if (rangeDays !== 7 && rangeDays !== 14 && rangeDays !== 30) rangeDays = 14;
    if (viewMode !== "curves" && viewMode !== "calendar" && viewMode !== "log") viewMode = "curves";

    function tl(zh, en) { return lang === "en" ? en : zh; }

    function pad2(n) { return n < 10 ? "0" + n : String(n); }

    function clamp(n, lo, hi) { return Math.max(lo, Math.min(hi, n)); }

    function dayKey(d) {
      return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate());
    }

    function todayKey() { return dayKey(new Date()); }

    function addDays(d, n) {
      const x = new Date(d.getTime());
      x.setDate(x.getDate() + n);
      return x;
    }

    function startOfDay(d) {
      const x = new Date(d.getTime());
      x.setHours(0, 0, 0, 0);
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

    function changeWater(ml, c) {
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

    function changeStand(n, c) {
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

    function summarize(days, c) {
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

    function kicker(text) {
      return h("Text", { fontSize: 10, fontWeight: 600, letterSpacing: 0.6, textColor: "textFaint", singleLine: true }, text);
    }

    function metricCard(label, value, unit, sub, tone) {
      return h("Column", {
        grow: 1,
        basis: 150,
        minWidth: 120,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 11,
        padding: [10, 12],
        gap: 3
      },
        h("Text", { fontSize: 10.5, fontWeight: 600, textColor: "textMuted", singleLine: true }, label),
        h("Row", { alignItems: "end", gap: 4 },
          h("Text", { fontSize: 22, fontWeight: 500, fontFeatures: "tnum", letterSpacing: -0.5, textColor: tone || "text", singleLine: true }, String(value)),
          unit ? h("Text", { fontSize: 10.5, textColor: "textMuted", padding: [0, 0, 3, 0], singleLine: true }, unit) : null
        ),
        sub ? h("Text", { fontSize: 10, textColor: "textFaint", singleLine: true }, sub) : null
      );
    }

    function habitCard(opts) {
      return h("Column", {
        grow: 1,
        basis: 0,
        minWidth: 0,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 12,
        padding: [10, 10],
        gap: 7,
        alignItems: "center"
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 4 },
          h("Icon", { name: opts.icon, fontSize: 12, textColor: opts.color }),
          h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted", singleLine: true }, opts.title),
          h("Spacer"),
          h("Text", { fontSize: 10, fontFeatures: "tnum", textColor: "textFaint", singleLine: true }, opts.goal)
        ),
        h("Ring", {
          value: opts.ratio * 100,
          max: 100,
          size: 72,
          thickness: 7,
          style: "solid",
          color: opts.color,
          label: opts.ringLabel,
          sublabel: opts.ringSublabel
        }),
        h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", singleLine: true }, opts.detail),
        h("Row", { fillWidth: true, gap: 5 },
          h("Button", { grow: 1, variant: "soft", onClick: opts.onMinus }, "−"),
          h("Button", { grow: 1, variant: "soft", onClick: opts.onPlus }, opts.plusLabel)
        )
      );
    }

    function eventRow(e) {
      const water = e.k === "w";
      const amount = (e.a > 0 ? "+" : "−") + Math.abs(e.a) + (water ? " ml" : "");
      return h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        h("Text", { width: 42, fontSize: 10.5, fontFeatures: "tnum", textColor: "textFaint", singleLine: true }, formatTime(e.t)),
        h("Icon", { name: water ? "droplet" : "person-standing", fontSize: 11, textColor: water ? "accent" : "success" }),
        h("Text", { fontSize: 11.5, fontFeatures: "tnum", textColor: "textMuted", grow: 1, singleLine: true }, amount),
        h("Text", { fontSize: 10, textColor: "textFaint", singleLine: true }, water ? tl("喝水", "Water") : tl("站立", "Stand"))
      );
    }

    function renderPanel(env) {
      const c = config(env);
      const b = bucket(todayKey(), false);
      const cups = Math.floor(b.w / c.cup);
      const goalCups = Math.ceil(c.waterGoal / c.cup);
      const waterRatio = clamp(b.w / c.waterGoal, 0, 1);
      const standRatio = clamp(b.s / c.standGoal, 0, 1);
      const events = b.ev.slice(0, 4);
      const showLast = lastAction && lastActionAt > startOfDay(new Date()).getTime();

      return h("Column", { preferredWidth: 324, padding: [12, 16, 16, 16], gap: 12, safeArea: true },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: "activity", fontSize: 14, textColor: "accent" }),
          h("Column", { grow: 1, gap: 0, minWidth: 0 },
            h("Text", { fontSize: 13, fontWeight: 650, singleLine: true }, tl("今日节律", "Daily rhythm")),
            h("Text", { fontSize: 10.5, textColor: "textMuted", fontFeatures: "tnum", singleLine: true }, formatDate(new Date()))
          ),
          $ui.iconButton({
            icon: "chart-line",
            color: "textMuted",
            tooltip: tl("统计详情", "Insights"),
            onClick: function () { $metrix.openDetail(); }
          })
        ),
        h("Row", { fillWidth: true, gap: 8, alignItems: "stretch" },
          habitCard({
            icon: "droplet",
            color: "accent",
            title: tl("喝水", "Water"),
            goal: c.waterGoal + " ml",
            ratio: waterRatio,
            ringLabel: cups + "/" + goalCups,
            ringSublabel: tl("杯", "cups"),
            detail: b.w + " / " + c.waterGoal + " ml",
            plusLabel: "+" + c.cup,
            onMinus: function () { changeWater(-c.cup, c); },
            onPlus: function () { changeWater(c.cup, c); }
          }),
          habitCard({
            icon: "person-standing",
            color: "success",
            title: tl("站立", "Stand"),
            goal: c.standGoal + " " + tl("次", ""),
            ratio: standRatio,
            ringLabel: b.s + "/" + c.standGoal,
            ringSublabel: tl("次", "times"),
            detail: b.s + " / " + c.standGoal + " " + tl("次", ""),
            plusLabel: "+1",
            onMinus: function () { changeStand(-1, c); },
            onPlus: function () { changeStand(1, c); }
          })
        ),
        showLast ? h("Row", { fillWidth: true, alignItems: "center", gap: 5 },
          h("Icon", { name: "check", fontSize: 11, textColor: "success" }),
          h("Text", { fontSize: 10.5, textColor: "textMuted", fontFeatures: "tnum", singleLine: true }, lastAction + " · " + formatTime(lastActionAt))
        ) : null,
        $ui.divider(),
        h("Column", { fillWidth: true, gap: 5 },
          kicker(tl("最近记录", "Recent")),
          events.length
            ? events.map(eventRow)
            : h("Text", { fontSize: 11, textColor: "textFaint", wrap: true },
                (b.w || b.s)
                  ? tl("今天的加减记录会显示在这里。", "Today's entries will appear here.")
                  : tl("点 +250 ml 或 +1 开始今天的节律。", "Tap +250 ml or +1 to start today's rhythm."))
        ),
        h("Button", {
          variant: "soft",
          icon: "chart-line",
          onClick: function () { $metrix.openDetail(); }
        }, tl("查看统计详情", "Open insights"))
      );
    }

    function chartCard(opts) {
      return h("Column", {
        grow: 1,
        basis: 420,
        minWidth: 300,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 12,
        padding: [14, 16],
        gap: 9
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: opts.icon, fontSize: 13, textColor: opts.color }),
          h("Text", { fontSize: 12.5, fontWeight: 600, singleLine: true }, opts.title),
          h("Spacer"),
          $ui.badge(opts.goal, opts.tone || "accent")
        ),
        h("Row", { alignItems: "end", gap: 4 },
          h("Text", {
            fontSize: 30,
            fontWeight: 350,
            letterSpacing: -1,
            fontFeatures: "tnum",
            contentTransition: { numeric: true },
            textColor: opts.color,
            singleLine: true
          }, String(opts.value)),
          h("Text", { fontSize: 12, textColor: "textMuted", padding: [0, 0, 4, 0], singleLine: true }, opts.unit),
          h("Spacer"),
          h("Text", { fontSize: 10.5, textColor: "textFaint", singleLine: true }, opts.sub)
        ),
        opts.chart,
        opts.axis
      );
    }

    function axisRow(days) {
      const maxLabels = 8;
      const step = Math.max(1, Math.ceil(days.length / maxLabels));
      const picked = [];
      for (let i = 0; i < days.length; i += step) picked.push(days[i]);
      if (picked[picked.length - 1] !== days[days.length - 1]) picked.push(days[days.length - 1]);
      return h("Row", { fillWidth: true, justify: "spaceBetween" },
        picked.map(function (d) {
          return h("Text", { fontSize: 9.5, textColor: "textFaint", fontFeatures: "tnum", singleLine: true }, shortDate(d.date));
        })
      );
    }

    function waterChart(days, c) {
      return h("Chart", {
        type: "area",
        height: 142,
        fillWidth: true,
        curve: "monotone",
        strokeWidth: 2,
        xDomain: [0, Math.max(1, days.length - 1)],
        referenceLine: { value: c.waterGoal, color: "textMuted" },
        series: [{
          name: "Water",
          color: "accent",
          fill: { from: 0.22, to: 0 },
          points: days.map(function (d, i) { return { x: i, y: d.w }; })
        }]
      });
    }

    function standChart(days, c) {
      return h("Chart", {
        type: "bar",
        height: 116,
        fillWidth: true,
        xDomain: [0, Math.max(1, days.length - 1)],
        referenceLine: { value: c.standGoal, color: "textMuted" },
        series: [{
          name: "Stand",
          color: "success",
          points: days.map(function (d, i) { return { x: i, y: d.s }; })
        }]
      });
    }

    function streakCard(c) {
      const curW = currentStreak("w", c);
      const bestW = bestStreak("w", c);
      const curS = currentStreak("s", c);
      const bestS = bestStreak("s", c);
      function row(iconName, tone, label, cur, best) {
        return h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
          h("Icon", { name: iconName, fontSize: 13, textColor: tone }),
          h("Text", { fontSize: 12, fontWeight: 500, grow: 1, singleLine: true }, label),
          h("Text", { fontSize: 24, fontWeight: 400, fontFeatures: "tnum", textColor: tone, singleLine: true }, String(cur)),
          h("Text", { fontSize: 10.5, textColor: "textMuted", padding: [0, 0, 3, 0], singleLine: true }, tl("天", "d")),
          h("Text", { fontSize: 10.5, textColor: "textFaint", fontFeatures: "tnum", singleLine: true }, tl("最佳 ", "best ") + best + tl(" 天", "d"))
        );
      }
      return h("Column", {
        grow: 1,
        basis: 300,
        minWidth: 260,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 12,
        padding: [14, 16],
        gap: 10
      },
        kicker(tl("连续达标", "Streaks")),
        row("droplet", "accent", tl("喝水", "Water"), curW, bestW),
        $ui.divider(),
        row("person-standing", "success", tl("站立", "Stand"), curS, bestS)
      );
    }

    function rhythmCard(c) {
      const days = rangeSeries(7, c);
      return h("Column", {
        grow: 1,
        basis: 300,
        minWidth: 260,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 12,
        padding: [14, 16],
        gap: 10
      },
        kicker(tl("近 7 天节奏", "Last 7 days")),
        h("Row", { fillWidth: true, gap: 8, alignItems: "end", height: 96 },
          days.map(function (d) {
            const hgt = Math.max(4, Math.round(50 * d.waterRatio));
            return h("Column", { grow: 1, basis: 0, alignItems: "center", gap: 4 },
              h("Box", { fillWidth: true, height: hgt, radius: 3, background: "accent", opacity: 0.9 }),
              h("Box", { width: 5, height: 5, radius: 3, background: d.standDone ? "success" : "border" }),
              h("Text", { fontSize: 9.5, textColor: "textFaint", fontFeatures: "tnum", singleLine: true }, weekdayShort(d.date))
            );
          })
        ),
        h("Text", { fontSize: 10, textColor: "textFaint", singleLine: true },
          tl("柱高为喝水完成度，圆点为站立达标", "Bars show water progress; dots mark stand goals"))
      );
    }

    function legendItem(color, label) {
      return h("Row", { alignItems: "center", gap: 4 },
        h("Box", { width: 5, height: 5, radius: 3, background: color }),
        h("Text", { fontSize: 10.5, textColor: "textMuted", singleLine: true }, label)
      );
    }

    function monthCalendar(c) {
      const now = new Date();
      const first = new Date(now.getFullYear(), now.getMonth(), 1, 12);
      const offset = (first.getDay() + 6) % 7;
      const start = addDays(first, -offset);
      const weeks = [];
      for (let w = 0; w < 6; w++) {
        const cells = [];
        for (let i = 0; i < 7; i++) {
          const d = addDays(start, w * 7 + i);
          const key = dayKey(d);
          const st = dayStats(key, c);
          const inMonth = d.getMonth() === now.getMonth();
          const isToday = key === todayKey();
          cells.push(h("Column", {
            grow: 1,
            basis: 0,
            minHeight: 54,
            padding: [4, 5],
            gap: 3,
            radius: 7,
            background: inMonth ? "surfaceSubtle" : "transparent",
            borderWidth: 1,
            borderColor: isToday ? "accent" : "transparent",
            tooltip: inMonth
              ? shortDate(d) + " · " + tl("水 ", "Water ") + st.w + "/" + c.waterGoal + " ml · " + tl("站 ", "Stand ") + st.s + "/" + c.standGoal
              : null
          },
            inMonth ? h("Text", { fontSize: 10.5, fontFeatures: "tnum", textColor: isToday ? "accent" : "textMuted", singleLine: true }, String(d.getDate())) : null,
            inMonth ? h("Row", { gap: 3 },
              h("Box", { width: 5, height: 5, radius: 3, background: st.waterDone ? "accent" : "border" }),
              h("Box", { width: 5, height: 5, radius: 3, background: st.standDone ? "success" : "border" })
            ) : null
          ));
        }
        weeks.push(h("Row", { fillWidth: true, gap: 4, alignItems: "stretch" }, cells));
      }
      const head = h("Row", { fillWidth: true, gap: 4 },
        WEEK_ZH.map(function (_, i) {
          return h("Text", { grow: 1, basis: 0, fontSize: 9.5, textColor: "textFaint", textAlign: "center", singleLine: true }, lang === "en" ? WEEK_EN[i] : WEEK_ZH[i]);
        })
      );
      return h("Column", { fillWidth: true, gap: 4 }, head, weeks);
    }

    function logRow(d, c) {
      const both = d.waterDone && d.standDone;
      const tone = both ? "success" : d.waterDone ? "accent" : d.standDone ? "success" : "neutral";
      const status = both ? tl("双达标", "Both") : d.waterDone ? tl("喝水", "Water") : d.standDone ? tl("站立", "Stand") : "--";
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 9,
        padding: [8, 2],
        borderWidth: [0, 0, 1, 0],
        borderColor: "border"
      },
        h("Text", { width: 50, fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", singleLine: true }, shortDate(d.date)),
        h("Column", { grow: 1, gap: 2, minWidth: 0 },
          h("Row", { alignItems: "center", gap: 4 },
            h("Icon", { name: "droplet", fontSize: 10, textColor: "accent" }),
            h("Text", { fontSize: 11.5, fontFeatures: "tnum", textColor: "text", singleLine: true }, d.w + " / " + c.waterGoal + " ml")
          ),
          h("Row", { alignItems: "center", gap: 4 },
            h("Icon", { name: "person-standing", fontSize: 10, textColor: "success" }),
            h("Text", { fontSize: 11.5, fontFeatures: "tnum", textColor: "textMuted", singleLine: true }, d.s + " / " + c.standGoal + " " + tl("次", ""))
          )
        ),
        $ui.badge(status, tone)
      );
    }

    function controlsRow(c) {
      return h("Row", { fillWidth: true, alignItems: "center", gap: 8, wrap: true },
        viewMode === "calendar" ? null : h("Segmented", {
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
        }),
        h("Segmented", {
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
        h("Spacer"),
        h("Text", { fontSize: 10.5, textColor: "textFaint", singleLine: true },
          tl("今日 ", "Today ") + formatTime(Date.now()) + " · " + c.waterGoal + " ml / " + c.standGoal + " " + tl("次", "stands"))
      );
    }

    function curvesView(c, days) {
      const sum = summarize(days, c);
      const today = dayStats(todayKey(), c);
      return h("Column", { fillWidth: true, gap: 12 },
        h("Row", { fillWidth: true, wrap: true, gap: 12, alignItems: "stretch" },
          chartCard({
            icon: "droplet",
            color: "accent",
            tone: "accent",
            title: tl("喝水曲线", "Water curve"),
            goal: tl("目标 ", "Goal ") + c.waterGoal + " ml",
            value: today.w,
            unit: "ml",
            sub: tl("平均 ", "avg ") + sum.wAvg + " ml · " + sum.wRate + "%",
            chart: waterChart(days, c),
            axis: axisRow(days)
          }),
          chartCard({
            icon: "person-standing",
            color: "success",
            tone: "success",
            title: tl("站立节律", "Stand rhythm"),
            goal: tl("目标 ", "Goal ") + c.standGoal + " " + tl("次", ""),
            value: today.s,
            unit: tl("次", "×"),
            sub: tl("平均 ", "avg ") + sum.sAvg + " · " + sum.sRate + "%",
            chart: standChart(days, c),
            axis: axisRow(days)
          })
        ),
        h("Row", { fillWidth: true, wrap: true, gap: 12, alignItems: "stretch" },
          streakCard(c),
          rhythmCard(c)
        )
      );
    }

    function calendarView(c) {
      return h("Row", { fillWidth: true, wrap: true, gap: 12, alignItems: "stretch" },
        h("Column", {
          grow: 1,
          basis: 560,
          minWidth: 320,
          background: "surfaceCard",
          borderWidth: 1,
          borderColor: "border",
          radius: 12,
          padding: [14, 16],
          gap: 10
        },
          h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
            h("Icon", { name: "calendar-days", fontSize: 13, textColor: "accent" }),
            h("Text", { fontSize: 12.5, fontWeight: 600, singleLine: true }, tl("本月节律", "This month")),
            h("Spacer"),
            h("Text", { fontSize: 10.5, textColor: "textFaint", fontFeatures: "tnum", singleLine: true },
              new Date().getFullYear() + " · " + pad2(new Date().getMonth() + 1))
          ),
          monthCalendar(c),
          h("Row", { gap: 12, alignItems: "center" },
            legendItem("accent", tl("喝水达标", "Water met")),
            legendItem("success", tl("站立达标", "Stand met"))
          )
        ),
        streakCard(c)
      );
    }

    function logView(c, days) {
      return h("Column", {
        fillWidth: true,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: 12,
        padding: [14, 16],
        gap: 6
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: "chart-bar-big", fontSize: 13, textColor: "accent" }),
          h("Text", { fontSize: 12.5, fontWeight: 600, singleLine: true }, tl("最近 ", "Last ") + rangeDays + tl(" 天记录", " days")),
          h("Spacer"),
          h("Text", { fontSize: 10.5, textColor: "textFaint", singleLine: true }, tl("按日查看", "By day"))
        ),
        h("Column", { fillWidth: true, gap: 0 },
          days.slice().reverse().map(function (d) { return logRow(d, c); })
        )
      );
    }

    function renderDetail(env) {
      const c = config(env);
      const days = rangeSeries(rangeDays, c);
      const today = dayStats(todayKey(), c);
      const hasAny = days.some(function (d) { return d.w > 0 || d.s > 0; });
      const curW = currentStreak("w", c);
      const curS = currentStreak("s", c);
      return h("Column", { fillWidth: true, gap: 16 },
        h("Row", { fillWidth: true, alignItems: "end", gap: 12, wrap: true },
          h("Column", { grow: 1, minWidth: 240, gap: 4 },
            kicker("RHYTHM INSIGHTS"),
            h("Text", { fontSize: 26, fontWeight: 600, letterSpacing: -0.65, singleLine: true }, tl("节律统计", "Rhythm insights")),
            h("Text", { fontSize: 12, textColor: "textMuted", singleLine: true },
              formatDate(new Date()) + " · " + tl("喝水连续 ", "Water streak ") + curW + tl(" 天", "d") + " · " + tl("站立连续 ", "Stand streak ") + curS + tl(" 天", "d"))
          ),
          h("Row", { gap: 6, alignItems: "center" },
            h("Button", { variant: "soft", icon: "droplet", onClick: function () { changeWater(c.cup, c); } }, "+" + c.cup + " ml"),
            h("Button", { variant: "soft", icon: "person-standing", onClick: function () { changeStand(1, c); } }, tl("+1 次", "+1 stand"))
          )
        ),
        h("Row", { fillWidth: true, wrap: true, gap: 10, alignItems: "stretch" },
          metricCard(tl("今日喝水", "Water today"), today.w, "ml", tl("目标 ", "goal ") + c.waterGoal + " ml", "accent"),
          metricCard(tl("喝水连续", "Water streak"), curW, tl("天", "d"), tl("最佳 ", "best ") + bestStreak("w", c) + tl(" 天", "d"), "accent"),
          metricCard(tl("今日站立", "Stands today"), today.s, tl("次", "×"), tl("目标 ", "goal ") + c.standGoal, "success"),
          metricCard(tl("站立连续", "Stand streak"), curS, tl("天", "d"), tl("最佳 ", "best ") + bestStreak("s", c) + tl(" 天", "d"), "success")
        ),
        hasAny ? null : h("Row", { fillWidth: true, alignItems: "center", gap: 6, padding: [8, 10], background: "surfaceSubtle", radius: 8 },
          h("Icon", { name: "info", fontSize: 12, textColor: "textMuted" }),
          h("Text", { fontSize: 11.5, textColor: "textMuted", wrap: true },
            tl("还没有记录。用右上角的 +250 ml 和 +1 开始今天的节律。", "No entries yet. Use +250 ml and +1 above to start today's rhythm."))
        ),
        controlsRow(c),
        viewMode === "calendar" ? calendarView(c) : (viewMode === "log" ? logView(c, days) : curvesView(c, days))
      );
    }

    export default {
      async scheduled() {
        $metrix.invalidate();
      },
      render(env) {
        lang = env && env.lang === "en" ? "en" : "zh";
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
              { label: tl("喝水 +" + c.cup + " ml", "Water +" + c.cup + " ml"), onClick: function () { changeWater(c.cup, c); } },
              { label: tl("站立 +1 次", "Stand +1"), onClick: function () { changeStand(1, c); } },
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
	Style:            "Native Glass / Health Habit Menu Bar",
	Category:         "life",
	Icon:             "droplet",
	Description:      "Record water and standing breaks from the menu bar, with streak tiles, 7/14/30-day curves, a month calendar and a daily log on a custom full-window detail page.",
	RecommendedWidth: 324,
	Tags:             []string{"health", "water", "standing", "habit", "count", "streak", "charts"},
	Features:         []string{"material=\"glass\"", "Ring", "Chart(area)", "Chart(bar)", "$metrix.storage", "custom detail page", "$metrix.openDetail", "Segmented", "month calendar"},
	DesignNotes:      "Daily totals live in one JSON document (400 days cap), with +/− logging from the panel and actions that also work on the full detail page. The detail page reuses Paper & Ink tokens and offers three inspection styles: curves with goal reference lines, a completion month calendar, and a compact daily log.",
	Source:           BuiltinRhythmBar,
}
