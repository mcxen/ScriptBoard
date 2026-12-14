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
    let themeName = "dark";
    let pal = paletteFor("dark");
    let state = loadState();
    let rangeDays = Number($metrix.storage.get(RANGE_KEY)) || 14;
    let viewMode = $metrix.storage.get(VIEW_KEY) || "curves";
    let lastAction = "";
    let lastActionAt = 0;

    if (rangeDays !== 7 && rangeDays !== 14 && rangeDays !== 30) rangeDays = 14;
    if (viewMode !== "curves" && viewMode !== "calendar" && viewMode !== "log") viewMode = "curves";

    function paletteFor(mode) {
      if (mode === "light") {
        return {
          bg: "#f1f1f1",
          panel0: "#ffffff",
          panel1: "#fafafa",
          panel2: "#ffffff",
          well0: "#f4f4f4",
          well1: "#fbfbfb",
          well2: "#ffffff",
          border: "#e4e4e4",
          borderStrong: "#d4d4d4",
          text: "#0d0d0d",
          secondary: "#4b4b4b",
          muted: "#6a6a6a",
          chip: "#ececec",
          chip2: "#e8e8e8",
          water: "#0a7d55",
          stand: "#b25c15",
          waterSoft: "#edf2ee",
          standSoft: "#f6efe9"
        };
      }
      return {
        bg: "#000000",
        panel0: "#0d0d0d",
        panel1: "#141414",
        panel2: "#191919",
        well0: "#101010",
        well1: "#151515",
        well2: "#191919",
        border: "#1c1c1c",
        borderStrong: "#262626",
        text: "#f5f5f5",
        secondary: "#a1a1a1",
        muted: "#737373",
        chip: "#212121",
        chip2: "#191919",
        water: "#34d399",
        stand: "#ffb37a",
        waterSoft: "#161a17",
        standSoft: "#1f1a15"
      };
    }

    function panelGradient() {
      return {
        from: pal.panel0,
        to: pal.panel2,
        angle: 100,
        oklab: false,
        stops: [
          { color: pal.panel0, at: 0 },
          { color: pal.panel1, at: 0.55 },
          { color: pal.panel2, at: 1 }
        ]
      };
    }

    function wellGradient() {
      return {
        from: pal.well0,
        to: pal.well2,
        angle: 100,
        oklab: false,
        stops: [
          { color: pal.well0, at: 0 },
          { color: pal.well1, at: 0.6 },
          { color: pal.well2, at: 1 }
        ]
      };
    }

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
      return h("Text", { fontSize: 12, fontWeight: 600, letterSpacing: 0.4, textColor: pal.muted, singleLine: true }, text);
    }

    function pill(text) {
      return h("Row", {
        padding: [3, 8],
        background: pal.chip,
        borderWidth: 1,
        borderColor: pal.border,
        radius: 999,
        alignItems: "center"
      },
        h("Text", { fontSize: 12, fontWeight: 500, textColor: pal.secondary, singleLine: true }, text)
      );
    }

    function statusPill(text, color) {
      return h("Row", {
        padding: [3, 8],
        background: pal.chip,
        borderWidth: 1,
        borderColor: pal.border,
        radius: 999,
        alignItems: "center",
        gap: 4
      },
        h("Box", { width: 6, height: 6, radius: 3, background: color }),
        h("Text", { fontSize: 12, fontWeight: 500, textColor: pal.secondary, singleLine: true }, text)
      );
    }

    function protocolCard(props) {
      var merged = Object.assign({
        fillWidth: true,
        adaptColors: false,
        gradient: panelGradient(),
        borderWidth: 1,
        borderColor: pal.border,
        radius: 20,
        padding: [16, 16],
        gap: 14
      }, props || {});
      var args = ["Column", merged];
      for (var i = 1; i < arguments.length; i++) args.push(arguments[i]);
      return h.apply(null, args);
    }

    function paramRow(label, value, secondary, last, compact) {
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 8,
        padding: compact ? [9, 1] : [11, 2],
        borderWidth: last ? 0 : [0, 0, 1, 0],
        borderColor: pal.border
      },
        h("Row", { alignItems: "center", gap: 3, shrink: 1, minWidth: 0 },
          h("Text", { fontSize: 14, textColor: pal.muted, singleLine: true }, label),
          h("Icon", { name: "info", fontSize: 12, textColor: pal.muted, shrink: 0 })
        ),
        h("Spacer"),
        h("Row", { alignItems: "center", gap: 4, shrink: 0 },
          h("Text", { fontSize: 14, fontWeight: 500, fontFeatures: "tnum", textColor: pal.text, singleLine: true }, value),
          secondary ? h("Text", { fontSize: 14, fontFeatures: "tnum", textColor: pal.muted, singleLine: true }, secondary) : null
        )
      );
    }

    function gaugeBlock(opts) {
      var ringSize = opts.ringSize || 56;
      var valueSize = opts.valueSize || 20;
      var colProps = {
        minWidth: opts.minWidth || 0,
        fillWidth: !!opts.fullWidth,
        gap: 8
      };
      if (opts.fullWidth) {
        colProps.shrink = 0;
      } else {
        colProps.grow = 1;
        colProps.basis = opts.basis || 0;
      }
      return h("Column", colProps,
        h("Row", { fillWidth: true, alignItems: "center", gap: 4, minWidth: 0 },
          h("Icon", { name: opts.icon, fontSize: 13, textColor: pal.text, shrink: 0 }),
          h("Text", { fontSize: 12, fontWeight: 500, textColor: pal.muted, singleLine: true, shrink: 1, minWidth: 0 }, opts.label),
          h("Icon", { name: "info", fontSize: 12, textColor: pal.muted, shrink: 0 }),
          h("Spacer"),
          opts.actions || null
        ),
        h("Row", { alignItems: "center", gap: 8, fillWidth: true },
          h("Ring", {
            value: opts.ratio * 100,
            max: 100,
            size: ringSize,
            thickness: opts.thickness || 5,
            style: "solid",
            color: opts.color,
            label: Math.round(opts.ratio * 100) + "%"
          }),
          h("Column", { grow: 1, minWidth: 0, gap: 1 },
            h("Row", { alignItems: "baseline", gap: 3, wrap: true },
              h("Text", {
                fontSize: valueSize,
                fontWeight: 600,
                fontFeatures: "tnum",
                contentTransition: { numeric: true },
                textColor: pal.text,
                singleLine: true
              }, String(opts.value)),
              h("Text", { fontSize: valueSize, textColor: pal.muted, singleLine: true }, opts.ofLabel),
              h("Text", { fontSize: valueSize, fontWeight: 600, fontFeatures: "tnum", textColor: pal.text, singleLine: true }, String(opts.goal))
            ),
            h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true }, opts.sub)
          )
        )
      );
    }

    function renderPanel(env) {
      const c = config(env);
      const b = bucket(todayKey(), false);
      const cups = Math.floor(b.w / c.cup);
      const goalCups = Math.ceil(c.waterGoal / c.cup);
      const waterRatio = clamp(b.w / c.waterGoal, 0, 1);
      const standRatio = clamp(b.s / c.standGoal, 0, 1);
      const showLast = lastAction && lastActionAt > startOfDay(new Date()).getTime();
      const seven = summarize(rangeSeries(7, c), c);
      const waterPct = Math.round(waterRatio * 100);
      const standPct = Math.round(standRatio * 100);
      const curW = currentStreak("w", c);
      const curS = currentStreak("s", c);

      return protocolCard({ preferredWidth: 324, padding: [16, 16, 16, 16], gap: 16, safeArea: true },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: "activity", fontSize: 14, textColor: pal.text }),
          h("Column", { grow: 1, gap: 0, minWidth: 0 },
            h("Text", { fontSize: 16, fontWeight: 600, textColor: pal.text, singleLine: true }, tl("今日节律", "Daily rhythm")),
            h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true }, formatDate(new Date()))
          ),
          $ui.iconButton({
            icon: "chart-line",
            color: pal.muted,
            tooltip: tl("统计详情", "Insights"),
            onClick: function () { $metrix.openDetail(); }
          })
        ),
        gaugeBlock({
          icon: "droplet",
          color: pal.water,
          label: tl("喝水", "Water"),
          ratio: waterRatio,
          value: b.w,
          ofLabel: tl(" / ", " of "),
          goal: c.waterGoal + " ml",
          sub: cups + " / " + goalCups + " " + tl("杯", "cups"),
          fullWidth: true,
          actions: h("Row", { gap: 4, shrink: 0 },
            h("Button", { background: pal.chip, textColor: pal.text, onClick: function () { changeWater(-c.cup, c); } }, "−"),
            h("Button", { background: pal.chip, textColor: pal.text, onClick: function () { changeWater(c.cup, c); } }, "+" + c.cup)
          )
        }),
        gaugeBlock({
          icon: "person-standing",
          color: pal.stand,
          label: tl("站立", "Stand"),
          ratio: standRatio,
          value: b.s,
          ofLabel: tl(" / ", " of "),
          goal: c.standGoal + " " + tl("次", ""),
          sub: standPct + "%",
          fullWidth: true,
          actions: h("Row", { gap: 4, shrink: 0 },
            h("Button", { background: pal.chip, textColor: pal.text, onClick: function () { changeStand(-1, c); } }, "−"),
            h("Button", { background: pal.chip, textColor: pal.text, onClick: function () { changeStand(1, c); } }, "+1")
          )
        }),
        h("Column", {
          fillWidth: true,
          gradient: wellGradient(),
          borderWidth: 1,
          borderColor: pal.border,
          radius: 16,
          padding: [6, 12],
          gap: 0
        },
          paramRow(tl("喝水进度", "Water"), b.w + " / " + c.waterGoal + " ml", waterPct + "%", false, true),
          paramRow(tl("站立进度", "Stand"), b.s + " / " + c.standGoal + " " + tl("次", "×"), standPct + "%", false, true),
          paramRow(tl("连续达标", "Streak"), curW + " / " + curS + " " + tl("天", "d"), tl("最佳 ", "best ") + bestStreak("w", c) + " / " + bestStreak("s", c), true, true)
        ),
        h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
          h("Column", { grow: 1, minWidth: 0, gap: 1 },
            h("Text", { fontSize: 12, textColor: pal.secondary, fontFeatures: "tnum", singleLine: true },
              showLast
                ? tl("最近 ", "Latest ") + formatTime(lastActionAt) + " · " + lastAction
                : tl("近 7 天平均 ", "7-day avg ") + seven.wAvg + " ml · " + seven.wRate + "%"),
            h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true },
              tl("参数来自喝水与站立记录", "Parameters from water and stand logs"))
          ),
          h("Button", {
            background: pal.chip,
            textColor: pal.text,
            icon: "chart-line",
            onClick: function () { $metrix.openDetail(); }
          }, tl("统计详情", "Insights"))
        )
      );
    }

    function chartCard(opts) {
      return h("Column", {
        grow: 1,
        basis: 420,
        minWidth: 300,
        adaptColors: false,
        gradient: panelGradient(),
        borderWidth: 1,
        borderColor: pal.border,
        radius: 20,
        padding: [20, 20],
        gap: 12
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: opts.icon, fontSize: 13, textColor: opts.color }),
          h("Text", { fontSize: 16, fontWeight: 600, textColor: pal.text, singleLine: true }, opts.title),
          h("Spacer"),
          pill(opts.goal)
        ),
        h("Row", { alignItems: "end", gap: 4 },
          h("Text", {
            fontSize: 20,
            fontWeight: 600,
            fontFeatures: "tnum",
            contentTransition: { numeric: true },
            textColor: pal.text,
            singleLine: true
          }, String(opts.value)),
          h("Text", { fontSize: 12, textColor: pal.muted, padding: [0, 0, 3, 0], singleLine: true }, opts.unit),
          h("Spacer"),
          h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true }, opts.sub)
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
          return h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true }, shortDate(d.date));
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
        referenceLine: { value: c.waterGoal, color: pal.muted },
        series: [{
          name: "Water",
          color: pal.water,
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
        referenceLine: { value: c.standGoal, color: pal.muted },
        series: [{
          name: "Stand",
          color: pal.stand,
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
          h("Text", { fontSize: 14, fontWeight: 500, textColor: pal.muted, grow: 1, singleLine: true }, label),
          h("Text", { fontSize: 20, fontWeight: 600, fontFeatures: "tnum", textColor: pal.text, singleLine: true }, String(cur)),
          h("Text", { fontSize: 12, textColor: pal.muted, padding: [0, 0, 3, 0], singleLine: true }, tl("天", "d")),
          h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true }, tl("最佳 ", "best ") + best + tl(" 天", "d"))
        );
      }
      return h("Column", {
        grow: 1,
        basis: 300,
        minWidth: 260,
        adaptColors: false,
        gradient: panelGradient(),
        borderWidth: 1,
        borderColor: pal.border,
        radius: 20,
        padding: [20, 20],
        gap: 12
      },
        kicker(tl("连续达标", "Streaks")),
        row("droplet", pal.water, tl("喝水", "Water"), curW, bestW),
        h("Box", { fillWidth: true, height: 1, background: pal.border }),
        row("person-standing", pal.stand, tl("站立", "Stand"), curS, bestS)
      );
    }

    function rhythmCard(c) {
      const days = rangeSeries(7, c);
      return h("Column", {
        grow: 1,
        basis: 300,
        minWidth: 260,
        adaptColors: false,
        gradient: panelGradient(),
        borderWidth: 1,
        borderColor: pal.border,
        radius: 20,
        padding: [20, 20],
        gap: 12
      },
        kicker(tl("近 7 天节奏", "Last 7 days")),
        h("Row", { fillWidth: true, gap: 8, alignItems: "end", height: 96 },
          days.map(function (d) {
            const hgt = Math.max(4, Math.round(50 * d.waterRatio));
            return h("Column", { grow: 1, basis: 0, alignItems: "center", gap: 4 },
              h("Box", { fillWidth: true, height: hgt, radius: 3, background: pal.water, opacity: 0.9 }),
              h("Box", { width: 5, height: 5, radius: 3, background: d.standDone ? pal.stand : pal.borderStrong }),
              h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true }, weekdayShort(d.date))
            );
          })
        ),
        h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true },
          tl("柱高为喝水完成度，圆点为站立达标", "Bars show water progress; dots mark stand goals"))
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
            background: inMonth ? pal.chip2 : "transparent",
            borderWidth: 1,
            borderColor: isToday ? pal.water : "transparent",
            tooltip: inMonth
              ? shortDate(d) + " · " + tl("水 ", "Water ") + st.w + "/" + c.waterGoal + " ml · " + tl("站 ", "Stand ") + st.s + "/" + c.standGoal
              : null
          },
            inMonth ? h("Text", { fontSize: 12, fontFeatures: "tnum", textColor: isToday ? pal.water : pal.muted, singleLine: true }, String(d.getDate())) : null,
            inMonth ? h("Row", { gap: 3 },
              h("Box", { width: 5, height: 5, radius: 3, background: st.waterDone ? pal.water : pal.borderStrong }),
              h("Box", { width: 5, height: 5, radius: 3, background: st.standDone ? pal.stand : pal.borderStrong })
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

    function logRow(d, c) {
      const both = d.waterDone && d.standDone;
      const tone = both ? pal.water : d.waterDone ? pal.water : d.standDone ? pal.stand : pal.muted;
      const status = both ? tl("双达标", "Both") : d.waterDone ? tl("喝水", "Water") : d.standDone ? tl("站立", "Stand") : "--";
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 9,
        padding: [11, 2],
        borderWidth: [0, 0, 1, 0],
        borderColor: pal.border
      },
        h("Text", { width: 54, fontSize: 12, fontFeatures: "tnum", textColor: pal.muted, singleLine: true }, shortDate(d.date)),
        h("Column", { grow: 1, gap: 2, minWidth: 0 },
          h("Row", { alignItems: "center", gap: 5 },
            h("Icon", { name: "droplet", fontSize: 12, textColor: pal.water }),
            h("Text", { fontSize: 14, fontFeatures: "tnum", textColor: pal.text, singleLine: true }, d.w + " / " + c.waterGoal + " ml")
          ),
          h("Row", { alignItems: "center", gap: 5 },
            h("Icon", { name: "person-standing", fontSize: 12, textColor: pal.stand }),
            h("Text", { fontSize: 13, fontFeatures: "tnum", textColor: pal.muted, singleLine: true }, d.s + " / " + c.standGoal + " " + tl("次", ""))
          )
        ),
        statusPill(status, tone)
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
        h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true },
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
            color: pal.water,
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
            color: pal.stand,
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
          adaptColors: false,
          gradient: panelGradient(),
          borderWidth: 1,
          borderColor: pal.border,
          radius: 20,
          padding: [20, 20],
          gap: 12
        },
          h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
            h("Icon", { name: "calendar-days", fontSize: 14, textColor: pal.text }),
            h("Text", { fontSize: 16, fontWeight: 600, textColor: pal.text, singleLine: true }, tl("本月节律", "This month")),
            h("Spacer"),
            h("Text", { fontSize: 12, textColor: pal.muted, fontFeatures: "tnum", singleLine: true },
              new Date().getFullYear() + " · " + pad2(new Date().getMonth() + 1))
          ),
          monthCalendar(c),
          h("Row", { gap: 12, alignItems: "center" },
            legendItem(pal.water, tl("喝水达标", "Water met")),
            legendItem(pal.stand, tl("站立达标", "Stand met"))
          )
        ),
        streakCard(c)
      );
    }

    function logView(c, days) {
      return h("Column", {
        fillWidth: true,
        adaptColors: false,
        gradient: panelGradient(),
        borderWidth: 1,
        borderColor: pal.border,
        radius: 20,
        padding: [20, 20],
        gap: 8
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          h("Icon", { name: "chart-bar-big", fontSize: 14, textColor: pal.text }),
          h("Text", { fontSize: 16, fontWeight: 600, textColor: pal.text, singleLine: true }, tl("最近 ", "Last ") + rangeDays + tl(" 天记录", " days")),
          h("Spacer"),
          h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true }, tl("按日查看", "By day"))
        ),
        h("Column", { fillWidth: true, gap: 0 },
          days.slice().reverse().map(function (d) { return logRow(d, c); })
        )
      );
    }

    function protocolSummary(c, today) {
      const seven = summarize(rangeSeries(7, c), c);
      const curW = currentStreak("w", c);
      const curS = currentStreak("s", c);
      const bestW = bestStreak("w", c);
      const bestS = bestStreak("s", c);
      const waterPct = Math.round(today.waterRatio * 100);
      const standPct = Math.round(today.standRatio * 100);
      const cups = Math.floor(today.w / c.cup);
      const goalCups = Math.ceil(c.waterGoal / c.cup);

      return protocolCard({ padding: [24, 24], gap: 24, radius: 20, maxWidth: 768 },
        h("Row", { fillWidth: true, alignItems: "end", gap: 12, wrap: true },
          h("Column", { grow: 1, minWidth: 240, gap: 4 },
            h("Text", { fontSize: 16, fontWeight: 600, textColor: pal.text, singleLine: true }, tl("节律统计", "Rhythm insights")),
            h("Text", { fontSize: 12, textColor: pal.muted, wrap: true },
              tl("今日参数来自喝水与站立两类记录。", "Today's parameters come from water and standing logs."))
          ),
          h("Row", { gap: 6, alignItems: "center" },
            h("Button", { background: pal.chip, textColor: pal.text, icon: "droplet", onClick: function () { changeWater(c.cup, c); } }, "+" + c.cup + " ml"),
            h("Button", { background: pal.chip, textColor: pal.text, icon: "person-standing", onClick: function () { changeStand(1, c); } }, tl("+1 次", "+1 stand"))
          )
        ),
        h("Row", { fillWidth: true, wrap: true, gap: 20, alignItems: "stretch" },
          gaugeBlock({
            icon: "droplet",
            color: pal.water,
            label: tl("喝水", "Water"),
            ratio: today.waterRatio,
            value: today.w,
            ofLabel: tl(" / ", " of "),
            goal: c.waterGoal + " ml",
            sub: cups + " / " + goalCups + " " + tl("杯", "cups"),
            ringSize: 56,
            thickness: 5,
            valueSize: 20,
            basis: 300,
            minWidth: 240
          }),
          gaugeBlock({
            icon: "person-standing",
            color: pal.stand,
            label: tl("站立", "Stand"),
            ratio: today.standRatio,
            value: today.s,
            ofLabel: tl(" / ", " of "),
            goal: c.standGoal + " " + tl("次", ""),
            sub: standPct + "%",
            ringSize: 56,
            thickness: 5,
            valueSize: 20,
            basis: 300,
            minWidth: 240
          })
        ),
        h("Row", {
          fillWidth: true,
          wrap: true,
          gap: 32,
          alignItems: "stretch",
          gradient: wellGradient(),
          borderWidth: 1,
          borderColor: pal.border,
          radius: 16,
          padding: [20, 24]
        },
          h("Column", {
            grow: 1,
            basis: 300,
            minWidth: 240,
            gap: 0
          },
            paramRow(tl("喝水目标", "Water goal"), c.waterGoal + " ml", goalCups + tl(" 杯", " cups"), false, false),
            paramRow(tl("今日喝水", "Water today"), today.w + " ml", waterPct + "%", false, false),
            paramRow(tl("喝水连续", "Water streak"), curW + " " + tl("天", "d"), tl("最佳 ", "best ") + bestW + tl(" 天", "d"), false, false),
            paramRow(tl("近 7 天平均", "7-day avg"), seven.wAvg + " ml", seven.wRate + "%", true, false)
          ),
          h("Column", {
            grow: 1,
            basis: 300,
            minWidth: 240,
            gap: 0
          },
            paramRow(tl("站立目标", "Stand goal"), c.standGoal + " " + tl("次", "×"), tl("今日 ", "today ") + today.s + " " + tl("次", "×"), false, false),
            paramRow(tl("今日站立", "Stands today"), today.s + " " + tl("次", "×"), standPct + "%", false, false),
            paramRow(tl("站立连续", "Stand streak"), curS + " " + tl("天", "d"), tl("最佳 ", "best ") + bestS + tl(" 天", "d"), false, false),
            paramRow(tl("近 7 天达标", "7-day rate"), seven.sRate + "%", tl("平均 ", "avg ") + seven.sAvg + " " + tl("次", "×"), true, false)
          )
        )
      );
    }

    function renderDetail(env) {
      const c = config(env);
      const days = rangeSeries(rangeDays, c);
      const today = dayStats(todayKey(), c);
      const hasAny = days.some(function (d) { return d.w > 0 || d.s > 0; });
      return h("Column", { fillWidth: true, gap: 16 },
        h("Row", { fillWidth: true, justify: "center" }, protocolSummary(c, today)),
        hasAny ? null : h("Row", { fillWidth: true, adaptColors: false, alignItems: "center", gap: 8, padding: [12, 16], background: pal.chip, borderWidth: 1, borderColor: pal.border, radius: 16 },
          h("Icon", { name: "info", fontSize: 12, textColor: pal.muted }),
          h("Text", { fontSize: 12, textColor: pal.muted, wrap: true },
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
        themeName = env && env.theme === "light" ? "light" : "dark";
        pal = paletteFor(themeName);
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
	Style:            "Protocol Parameters / Native Glass Habit Card",
	Category:         "life",
	Icon:             "droplet",
	Description:      "Record water and standing breaks from the menu bar, with streak tiles, 7/14/30-day curves, a month calendar and a daily log on a custom full-window detail page.",
	RecommendedWidth: 324,
	Tags:             []string{"health", "water", "standing", "habit", "count", "streak", "charts"},
	Features:         []string{"material=\"glass\"", "gradient panel", "donut gauges", "inset parameter well", "Ring", "Chart(area)", "Chart(bar)", "$metrix.storage", "custom detail page", "$metrix.openDetail", "Segmented", "month calendar"},
	DesignNotes:      "Adapted from the UImaxxing Protocol Parameters card: a single gradient panel, two donut gauges with tnum values, and an inset parameter well instead of nested cards. The narrow menubar keeps compact rows and quick +/− controls; the full detail page expands the same hierarchy into two gauges, two-column parameter wells, curves, calendar and log.",
	Source:           BuiltinRhythmBar,
}
