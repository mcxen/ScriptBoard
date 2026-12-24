package bar

func init() {
	builtinTemplates = append(builtinTemplates, rhythmTrackerTemplate)
}

// BuiltinRhythmBar is ScriptBoard's built-in water and standing rhythm
// component. Its menu bar popover records today's progress, while its detail
// page owns a full-window statistics view with curves, a month calendar and a
// daily log.
const BuiltinRhythmBar = `<bar protocol-version="0"
     version="1.1.2"
     id="sb-rhythm"
     title="节律"
     category="life"
     icon="droplet"
     description="Log water and standing breaks from the menu bar, with streaks, 7/14/30-day curves, a month calendar and a daily log."
     surfaces="panel,detail"
     detail-layout="split"
     refresh="60s"
     material="hud">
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
    let themeName = "dark";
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
        bg: "#050608",
        panel0: "rgba(18, 21, 28, 0.88)",
        panel1: "rgba(10, 12, 16, 0.78)",
        panel2: "rgba(6, 7, 10, 0.92)",
        well0: "rgba(255, 255, 255, 0.045)",
        well1: "rgba(255, 255, 255, 0.025)",
        well2: "rgba(255, 255, 255, 0.015)",
        border: "rgba(255, 255, 255, 0.085)",
        borderStrong: "rgba(255, 255, 255, 0.16)",
        text: "#f6f7f9",
        secondary: "#a1a8b3",
        muted: "#747b87",
        chip: "rgba(255, 255, 255, 0.075)",
        chip2: "rgba(255, 255, 255, 0.045)",
        water: "#38bdf8",
        waterTo: "#34d399",
        stand: "#f59e0b",
        standTo: "#fde68a",
        waterSoft: "rgba(56, 189, 248, 0.14)",
        standSoft: "rgba(245, 158, 11, 0.14)"
      };
    }

    function hudPalette(mode) {
      const lightAmbient = mode === "light";
      return {
        bg0: lightAmbient ? "rgba(20, 23, 31, 0.84)" : "rgba(18, 21, 28, 0.84)",
        bg1: lightAmbient ? "rgba(11, 13, 19, 0.66)" : "rgba(9, 11, 15, 0.60)",
        bg2: lightAmbient ? "rgba(6, 7, 11, 0.90)" : "rgba(4, 5, 8, 0.92)",
        rimTop: "rgba(255, 255, 255, 0.18)",
        rimMid: "rgba(255, 255, 255, 0.07)",
        rimBot: "rgba(255, 255, 255, 0.03)",
        text: "#f6f8fb",
        secondary: "rgba(241, 245, 249, 0.72)",
        muted: "rgba(226, 232, 240, 0.44)",
        track: "rgba(255, 255, 255, 0.085)",
        wellTop: "rgba(255, 255, 255, 0.05)",
        wellBot: "rgba(255, 255, 255, 0.016)",
        wellRimTop: "rgba(255, 255, 255, 0.12)",
        wellRimBot: "rgba(255, 255, 255, 0.03)",
        ghostBg: "rgba(255, 255, 255, 0.055)",
        ghostHover: "rgba(255, 255, 255, 0.115)",
        ghostPress: "rgba(255, 255, 255, 0.15)",
        ghostBorder: "rgba(255, 255, 255, 0.09)",
        ghostBorderHover: "rgba(255, 255, 255, 0.18)",
        waterFrom: "#0ea5e9",
        waterTo: "#34d399",
        waterAccent: "#38bdf8",
        waterText: "#e0f2fe",
        waterPct: "#7dd3fc",
        waterDone: "#6ee7b7",
        waterTint: "rgba(56, 189, 248, 0.115)",
        waterBtnBg: "rgba(56, 189, 248, 0.16)",
        waterBtnHover: "rgba(56, 189, 248, 0.26)",
        waterBtnPress: "rgba(56, 189, 248, 0.34)",
        waterBtnBorder: "rgba(56, 189, 248, 0.30)",
        waterBtnBorderHover: "rgba(125, 211, 252, 0.48)",
        standFrom: "#f59e0b",
        standTo: "#fde68a",
        standAccent: "#fbbf24",
        standText: "#fef3c7",
        standPct: "#fcd34d",
        standDone: "#fde68a",
        standTint: "rgba(245, 158, 11, 0.105)",
        standBtnBg: "rgba(245, 158, 11, 0.16)",
        standBtnHover: "rgba(245, 158, 11, 0.26)",
        standBtnPress: "rgba(245, 158, 11, 0.34)",
        standBtnBorder: "rgba(245, 158, 11, 0.30)",
        standBtnBorderHover: "rgba(252, 211, 77, 0.48)"
      };
    }

    function hudBackdropGradient(hp) {
      return {
        from: hp.bg0,
        to: hp.bg2,
        angle: 155,
        oklab: true,
        stops: [
          { color: hp.bg0, at: 0 },
          { color: hp.bg1, at: 0.44 },
          { color: hp.bg2, at: 1 }
        ]
      };
    }

    function rimGradient(top, mid, bot) {
      return {
        from: top,
        to: bot,
        angle: 180,
        oklab: false,
        stops: mid
          ? [{ color: top, at: 0 }, { color: mid, at: 0.34 }, { color: bot, at: 1 }]
          : [{ color: top, at: 0 }, { color: bot, at: 1 }]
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

    function setGuide(key) {
      if (key !== "menu" && key !== "overview" && key !== "hydration" && key !== "movement" && key !== "desk") return;
      guideKey = key;
      try { $metrix.storage.set(GUIDE_KEY, key); } catch (e) {}
      $metrix.invalidate();
    }

    function guideArtwork(kind) {
      const palettes = {
        overview: ["#152536", "#2C6672", "#D7E7DF"],
        hydration: ["#123B4A", "#2A7B62", "#D6EEE7"],
        movement: ["#4A2D1D", "#C26D2D", "#F2DDC8"],
        desk: ["#2D2944", "#5B5F97", "#DDDCEC"]
      };
      const p = palettes[kind] || palettes.overview;
      const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="500" viewBox="0 0 1600 500">' +
        '<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop stop-color="' + p[0] + '"/><stop offset="1" stop-color="' + p[1] + '"/></linearGradient></defs>' +
        '<rect width="1600" height="500" fill="url(#g)"/>' +
        '<circle cx="1320" cy="90" r="220" fill="' + p[2] + '" opacity=".13"/>' +
        '<path d="M0 390 C260 300 430 470 700 360 S1190 280 1600 350 V500 H0Z" fill="' + p[2] + '" opacity=".18"/>' +
        '<path d="M110 110 H650 M110 150 H500 M110 190 H590" stroke="' + p[2] + '" stroke-width="14" stroke-linecap="round" opacity=".62"/>' +
        '<rect x="110" y="276" width="360" height="20" rx="10" fill="' + p[2] + '" opacity=".72"/>' +
        '<rect x="110" y="320" width="240" height="20" rx="10" fill="' + p[2] + '" opacity=".42"/>' +
        '</svg>';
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
        h("Text", { fontSize: 14, textColor: pal.muted, singleLine: true, shrink: 1, minWidth: 0 }, label),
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
        h("Row", { fillWidth: true, alignItems: "center", gap: 5, minWidth: 0 },
          h("Icon", { name: opts.icon, fontSize: 13, textColor: opts.color, shrink: 0 }),
          h("Text", { fontSize: 12, fontWeight: 500, textColor: pal.muted, singleLine: true, shrink: 1, minWidth: 0 }, opts.label),
          h("Spacer"),
          opts.actions || null
        ),
        h("Row", { alignItems: "center", gap: 10, fillWidth: true },
          h("Ring", {
            value: opts.ratio * 100,
            max: 100,
            size: ringSize,
            thickness: opts.thickness || 5,
            style: "gradient",
            color: opts.color,
            toColor: opts.toColor || opts.color,
            contentTransition: { numeric: true },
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
      const hp = hudPalette(themeName);
      const b = bucket(todayKey(), false);
      const cups = Math.floor(b.w / c.cup);
      const goalCups = Math.ceil(c.waterGoal / c.cup);
      const waterRatio = clamp(b.w / c.waterGoal, 0, 1);
      const standRatio = clamp(b.s / c.standGoal, 0, 1);
      const waterPct = Math.round((b.w / c.waterGoal) * 100);
      const standPct = Math.round((b.s / c.standGoal) * 100);
      const waterDone = b.w >= c.waterGoal;
      const standDone = b.s >= c.standGoal;
      const bothDone = waterDone && standDone;
      const overallPct = Math.round(((waterRatio + standRatio) / 2) * 100);
      const showLast = lastAction && lastActionAt > startOfDay(new Date()).getTime();
      const days7 = rangeSeries(7, c);
      const seven = summarize(days7, c);
      const curW = currentStreak("w", c);
      const curS = currentStreak("s", c);
      const todayK = todayKey();
      const now = new Date();
      const dateShort = (now.getMonth() + 1) + "/" + now.getDate() + " · " + (lang === "en" ? WEEK_EN[(now.getDay() + 6) % 7] : "周" + WEEK_ZH[(now.getDay() + 6) % 7]);

      function tactileMinus(onClick, tooltip) {
        return h("Row", {
          width: 28,
          height: 28,
          radius: 8,
          alignItems: "center",
          justify: "center",
          background: hp.ghostBg,
          borderWidth: 1,
          borderColor: hp.ghostBorder,
          hover: { background: hp.ghostHover, borderColor: hp.ghostBorderHover },
          pressed: { scale: 0.92, background: hp.ghostPress },
          animate: "snappy",
          tooltip: tooltip,
          onClick: onClick
        },
          h("Icon", { name: "minus", fontSize: 12, textColor: hp.secondary })
        );
      }

      function tactileAdd(opts) {
        return h("Button", {
          grow: 1,
          height: 28,
          radius: 8,
          background: opts.bg,
          borderWidth: 1,
          borderColor: opts.border,
          textColor: opts.textColor,
          hover: { background: opts.hoverBg, borderColor: opts.hoverBorder, y: -0.5 },
          pressed: { scale: 0.96, background: opts.pressBg, y: 0 },
          onClick: opts.onClick
        }, opts.label);
      }

      function metricTile(opts) {
        return h("Column", {
          grow: 1,
          basis: 0,
          minWidth: 0,
          adaptColors: false,
          radius: 13,
          padding: [11, 11, 10, 11],
          gap: 9,
          borderWidth: 1,
          borderGradient: rimGradient(opts.done ? opts.rimDone : opts.rimTop, null, hp.rimBot),
          gradient: {
            from: opts.tint,
            to: "rgba(255, 255, 255, 0.012)",
            angle: 160,
            oklab: true,
            stops: [
              { color: opts.tint, at: 0 },
              { color: "rgba(255, 255, 255, 0.03)", at: 0.48 },
              { color: "rgba(255, 255, 255, 0.012)", at: 1 }
            ]
          }
        },
          h("Row", { fillWidth: true, alignItems: "center", gap: 5 },
            h("Icon", { name: opts.icon, fontSize: 12, textColor: opts.accent, shrink: 0 }),
            h("Text", { fontSize: 12, fontWeight: 500, textColor: hp.secondary, singleLine: true }, opts.title),
            h("Spacer"),
            h("Text", {
              fontSize: 11.5,
              fontWeight: 600,
              fontFeatures: "tnum",
              contentTransition: { numeric: true },
              textColor: opts.done ? opts.doneColor : opts.pctColor,
              singleLine: true
            }, opts.pct + "%")
          ),
          h("Row", { fillWidth: true, justify: "center", padding: [2, 0, 1, 0] },
            h("Ring", {
              value: opts.ratio * 100,
              max: 100,
              size: 76,
              thickness: 6,
              style: "gradient",
              color: opts.from,
              toColor: opts.to,
              trackColor: hp.track,
              label: String(opts.value),
              sublabel: opts.goalSub,
              labelColor: hp.text,
              sublabelColor: hp.muted,
              contentTransition: { numeric: true }
            })
          ),
          h("Row", { fillWidth: true, padding: [0, 1] },
            h("Progress", {
              value: opts.segValue,
              max: opts.segMax,
              style: "segmented",
              segments: opts.segments,
              height: 3.5,
              radius: 2,
              color: opts.from,
              toColor: opts.to,
              trackColor: hp.track,
              animate: true
            })
          ),
          h("Row", { fillWidth: true, gap: 6, alignItems: "center" },
            tactileMinus(opts.onMinus, opts.minusTip),
            tactileAdd({
              label: opts.addLabel,
              bg: opts.btnBg,
              hoverBg: opts.btnHover,
              pressBg: opts.btnPress,
              border: opts.btnBorder,
              hoverBorder: opts.btnBorderHover,
              textColor: opts.btnText,
              onClick: opts.onPlus
            })
          )
        );
      }

      const headerBadge = bothDone
        ? h("Row", {
            padding: [3, 8],
            radius: 999,
            alignItems: "center",
            gap: 4,
            background: "rgba(52, 211, 153, 0.13)",
            borderWidth: 1,
            borderColor: "rgba(52, 211, 153, 0.28)"
          },
            h("Icon", { name: "check", fontSize: 10, textColor: hp.waterDone }),
            h("Text", { fontSize: 11, fontWeight: 600, fontFeatures: "tnum", textColor: hp.waterDone, singleLine: true },
              tl("今日双达标", "All met"))
          )
        : h("Row", {
            padding: [3, 8],
            radius: 999,
            alignItems: "center",
            gap: 4,
            background: hp.ghostBg,
            borderWidth: 1,
            borderColor: hp.ghostBorder
          },
            h("Text", {
              fontSize: 11,
              fontWeight: 600,
              fontFeatures: "tnum",
              contentTransition: { numeric: true },
              textColor: hp.secondary,
              singleLine: true
            }, overallPct + "%")
          );

      const undoBtn = b.ev.length > 0
        ? h("Row", {
            width: 24,
            height: 24,
            radius: 7,
            alignItems: "center",
            justify: "center",
            background: hp.ghostBg,
            borderWidth: 1,
            borderColor: hp.ghostBorder,
            hover: { background: hp.ghostHover, borderColor: hp.ghostBorderHover },
            pressed: { scale: 0.90, background: hp.ghostPress },
            animate: "snappy",
            tooltip: tl("撤销上一条", "Undo last"),
            onClick: function () { undoLast(); }
          },
            h("Icon", { name: "rotate-ccw", fontSize: 11, textColor: hp.secondary })
          )
        : null;

      const weekStrip = h("Column", {
        fillWidth: true,
        adaptColors: false,
        radius: 12,
        padding: [9, 11, 8, 11],
        gap: 7,
        borderWidth: 1,
        borderGradient: rimGradient(hp.wellRimTop, null, hp.wellRimBot),
        gradient: {
          from: hp.wellTop,
          to: hp.wellBot,
          angle: 180,
          oklab: false
        }
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
          h("Text", { fontSize: 11, fontWeight: 500, textColor: hp.muted, singleLine: true }, tl("近 7 天节律", "7-day rhythm")),
          h("Spacer"),
          h("Text", { fontSize: 10.5, textColor: hp.muted, singleLine: true }, tl("连续", "Streak")),
          h("Row", { alignItems: "center", gap: 3, tooltip: tl("喝水连续达标", "Water streak") },
            h("Box", { width: 5, height: 5, radius: 3, background: hp.waterAccent }),
            h("Text", { fontSize: 11, fontWeight: 500, fontFeatures: "tnum", textColor: hp.secondary, singleLine: true },
              curW + tl("天", "d"))
          ),
          h("Row", { alignItems: "center", gap: 3, tooltip: tl("站立连续达标", "Stand streak") },
            h("Box", { width: 5, height: 5, radius: 3, background: hp.standAccent }),
            h("Text", { fontSize: 11, fontWeight: 500, fontFeatures: "tnum", textColor: hp.secondary, singleLine: true },
              curS + tl("天", "d"))
          )
        ),
        h("Row", { fillWidth: true, gap: 4, alignItems: "stretch" },
          days7.map(function (d) {
            const isToday = d.key === todayK;
            const barH = d.w > 0 ? Math.max(5, Math.round(28 * d.waterRatio)) : 3;
            const standCol = d.standDone ? hp.standAccent : (d.s > 0 ? "rgba(251, 191, 36, 0.36)" : "rgba(255, 255, 255, 0.12)");
            const colProps = {
              grow: 1,
              basis: 0,
              alignItems: "center",
              gap: 4,
              padding: [4, 2, 3, 2],
              radius: 8,
              background: isToday ? "rgba(255, 255, 255, 0.065)" : "transparent",
              borderWidth: isToday ? 1 : 0,
              borderColor: "rgba(255, 255, 255, 0.10)",
              tooltip: shortDate(d.date) + " · " + tl("喝水 ", "Water ") + d.w + "/" + c.waterGoal + " ml · " + tl("站立 ", "Stand ") + d.s + "/" + c.standGoal
            };
            if (isToday) {
              colProps.borderGradient = rimGradient("rgba(255, 255, 255, 0.22)", null, "rgba(255, 255, 255, 0.04)");
            }
            return h("Column", colProps,
              h("Column", {
                width: 10,
                height: 28,
                radius: 5,
                background: hp.track,
                justify: "end",
                alignItems: "stretch",
                overflow: "clip"
              },
                h("Box", {
                  fillWidth: true,
                  height: barH,
                  radius: 5,
                  opacity: d.w > 0 ? (isToday ? 1 : (d.waterDone ? 0.92 : 0.65)) : 0.24,
                  gradient: d.waterDone
                    ? { from: hp.waterTo, to: hp.waterFrom, angle: 180, oklab: true }
                    : { from: hp.waterAccent, to: "#0284c7", angle: 180, oklab: true }
                })
              ),
              h("Box", { width: 5, height: 5, radius: 3, background: standCol }),
              h("Text", {
                fontSize: 10.5,
                fontWeight: isToday ? 600 : 400,
                fontFeatures: "tnum",
                textColor: isToday ? hp.text : hp.muted,
                singleLine: true
              }, weekdayShort(d.date))
            );
          })
        )
      );

      return h("Column", {
        preferredWidth: 332,
        preferredHeight: 387,
        dynamicHeight: true,
        fillWidth: true,
        adaptColors: false,
        gradient: hudBackdropGradient(hp),
        borderWidth: 1,
        borderGradient: rimGradient(hp.rimTop, hp.rimMid, hp.rimBot),
        radius: 14,
        padding: [13, 13, 12, 13],
        gap: 11,
        safeArea: true
      },
        h("Row", { fillWidth: true, alignItems: "center", gap: 7 },
          h("StatusDot", {
            size: 6,
            animation: "pulse",
            color: bothDone ? hp.waterTo : (waterDone ? hp.waterAccent : hp.standAccent)
          }),
          h("Row", { grow: 1, minWidth: 0, alignItems: "baseline", gap: 6 },
            h("Text", { fontSize: 13.5, fontWeight: 600, letterSpacing: -0.2, textColor: hp.text, singleLine: true }, tl("今日节律", "Daily rhythm")),
            h("Text", { fontSize: 11.5, fontFeatures: "tnum", textColor: hp.muted, singleLine: true }, dateShort)
          ),
          headerBadge,
          undoBtn
        ),
        h("Row", { fillWidth: true, gap: 9, alignItems: "stretch" },
          metricTile({
            icon: "droplet",
            title: tl("喝水", "Water"),
            accent: hp.waterAccent,
            from: hp.waterFrom,
            to: hp.waterTo,
            tint: hp.waterTint,
            rimTop: "rgba(125, 211, 252, 0.22)",
            rimDone: "rgba(52, 211, 153, 0.36)",
            pctColor: hp.waterPct,
            doneColor: hp.waterDone,
            done: waterDone,
            pct: waterPct,
            ratio: waterRatio,
            value: b.w,
            goalSub: "/ " + c.waterGoal + " ml",
            segValue: cups,
            segMax: goalCups,
            segments: clamp(goalCups, 4, 10),
            addLabel: "+" + c.cup,
            btnBg: hp.waterBtnBg,
            btnHover: hp.waterBtnHover,
            btnPress: hp.waterBtnPress,
            btnBorder: hp.waterBtnBorder,
            btnBorderHover: hp.waterBtnBorderHover,
            btnText: hp.waterText,
            minusTip: tl("减少一杯", "Remove cup"),
            onMinus: function () { changeWater(-c.cup, c); },
            onPlus: function () { changeWater(c.cup, c); }
          }),
          metricTile({
            icon: "person-standing",
            title: tl("站立", "Stand"),
            accent: hp.standAccent,
            from: hp.standFrom,
            to: hp.standTo,
            tint: hp.standTint,
            rimTop: "rgba(252, 211, 77, 0.20)",
            rimDone: "rgba(253, 230, 138, 0.36)",
            pctColor: hp.standPct,
            doneColor: hp.standDone,
            done: standDone,
            pct: standPct,
            ratio: standRatio,
            value: b.s,
            goalSub: "/ " + c.standGoal + " " + tl("次", "×"),
            segValue: b.s,
            segMax: c.standGoal,
            segments: clamp(c.standGoal, 4, 12),
            addLabel: "+1",
            btnBg: hp.standBtnBg,
            btnHover: hp.standBtnHover,
            btnPress: hp.standBtnPress,
            btnBorder: hp.standBtnBorder,
            btnBorderHover: hp.standBtnBorderHover,
            btnText: hp.standText,
            minusTip: tl("减少一次", "Remove stand"),
            onMinus: function () { changeStand(-1, c); },
            onPlus: function () { changeStand(1, c); }
          })
        ),
        weekStrip,
        h("Row", { fillWidth: true, alignItems: "center", gap: 8, padding: [1, 1, 0, 1] },
          h("Row", { grow: 1, minWidth: 0, alignItems: "center", gap: 5 },
            showLast
              ? h("Box", { width: 5, height: 5, radius: 3, background: hp.waterTo, shrink: 0 })
              : null,
            h("Text", {
              fontSize: 11.5,
              fontFeatures: "tnum",
              textColor: showLast ? hp.secondary : hp.muted,
              singleLine: true
            },
              showLast
                ? lastAction + " · " + formatTime(lastActionAt)
                : tl("7日均 ", "7d avg ") + seven.wAvg + " ml · " + cups + "/" + goalCups + tl("杯", " cups"))
          ),
          h("Button", {
            background: hp.ghostBg,
            borderWidth: 1,
            borderColor: hp.ghostBorder,
            textColor: hp.text,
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
            toColor: pal.waterTo || pal.water,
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
            toColor: pal.standTo || pal.stand,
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

    function guideMenuButton() {
      return h("Button", {
        key: "rhythm-guide-menu",
        icon: "list",
        background: pal.chip,
        textColor: pal.text,
        onClick: function () { setGuide("menu"); }
      }, tl("目录", "Contents"));
    }

    function guideSidebar(c, today) {
      return h("Scroll", { key: "rhythm-guide-list", fillWidth: true, fillHeight: true },
        h("Column", {
          fillWidth: true,
          minHeight: 520,
          padding: [18, 14],
          gap: 8
        },
          h("Column", { fillWidth: true, gap: 3, padding: [2, 8, 10, 8] },
            h("Text", { fontSize: 12, textColor: pal.muted, singleLine: true }, tl("节律工作台", "Rhythm workspace")),
            h("Text", { fontSize: 18, fontWeight: 600, textColor: pal.text, singleLine: true }, tl("今日与习惯", "Today & habits")),
            h("Text", { fontSize: 11.5, fontFeatures: "tnum", textColor: pal.muted, singleLine: true },
              today.w + " / " + c.waterGoal + " ml · " + today.s + " / " + c.standGoal + " " + tl("次", "stands"))
          ),
          guideRow("overview", "chart-no-axes-combined", tl("数据概览", "Overview"), tl("曲线、日历与记录", "Curves, calendar & log")),
          h("Divider", {}),
          guideRow("hydration", "droplet", tl("补水节奏", "Hydration rhythm"), tl("目标拆分与补水习惯", "Goals and habits")),
          guideRow("movement", "person-standing", tl("站立与恢复", "Movement & recovery"), tl("短时活动与恢复窗口", "Short activity breaks")),
          guideRow("desk", "armchair", tl("久坐节律", "Desk rhythm"), tl("把提醒放进工作流", "Make reminders work-aware"))
        )
      );
    }

    function guidePage(key, title, subtitle, markdownText, artworkKind) {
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
                src: guideArtwork(artworkKind),
                thumb: guideArtwork(artworkKind),
                title: title,
                caption: subtitle,
                alt: title
              },
              {
                src: guideArtwork("overview"),
                thumb: guideArtwork("overview"),
                title: tl("从面板到详情", "Panel to detail"),
                caption: tl("同一份状态，不同位置使用不同密度。", "One state, different density by surface."),
                alt: tl("节律数据概览", "Rhythm overview")
              }
            ]
          })
        )
      );
    }

    function guideContent(c, days, today, hasAny) {
      if (guideKey === "hydration") {
        return guidePage(
          "hydration",
          tl("补水节奏", "Hydration rhythm"),
          tl("把每日目标拆成几个无需决策的小动作。", "Turn the daily goal into a few no-decision actions."),
          [
            "## " + tl("先固定触发点", "Start with reliable triggers"),
            tl("- 起床后先补一杯水。", "- Drink one cup after waking."),
            tl("- 每完成一段专注工作，再补一杯。", "- Add a cup after each focused work block."),
            tl("- 用杯子容量换算目标，不反复心算。", "- Use cup size to translate the goal without mental arithmetic."),
            "",
            "> " + tl("面板负责快速记录，详情负责解释节奏。", "The panel records quickly; the detail explains the rhythm.")
          ].join("\n"),
          "hydration"
        );
      }
      if (guideKey === "movement") {
        return guidePage(
          "movement",
          tl("站立与恢复", "Movement & recovery"),
          tl("短而稳定的活动，比偶尔一次长时间锻炼更容易形成节律。", "Short, consistent movement builds rhythm more reliably than occasional long sessions."),
          [
            "## " + tl("让动作足够小", "Keep the action small"),
            tl("- 每次起身只完成一分钟舒展。", "- Stand for a one-minute stretch."),
            tl("- 以完成次数为目标，不追踪复杂动作。", "- Track completed breaks instead of complex exercises."),
            tl("- 连续达标后，再逐步增加次数。", "- Increase frequency only after the streak feels stable."),
            "",
            "### " + tl("详情页的角色", "The role of detail"),
            tl("左侧保留记录入口，右侧可以放文字说明、图片和真正需要沉浸查看的内容。", "Keep the log entry on the left; use the right pane for explanations, images and focused content.")
          ].join("\n"),
          "movement"
        );
      }
      if (guideKey === "desk") {
        return guidePage(
          "desk",
          tl("久坐节律", "Desk rhythm"),
          tl("提醒不是打断，而是把恢复动作嵌进已有工作流。", "Reminders should embed recovery into the workflow instead of interrupting it."),
          [
            "## " + tl("三种轻量触发", "Three lightweight triggers"),
            tl("- 会议结束后站立一次。", "- Stand once after a meeting."),
            tl("- 提交或保存一个阶段成果后活动。", "- Move after committing or saving a milestone."),
            tl("- 等待构建、上传或同步时走动。", "- Walk while a build, upload or sync is running."),
            "",
            "> " + tl("没有详情能力的组件可以只放大 Panel；有详情能力的组件才显示明确的详情入口。", "Components without custom detail can enlarge the Panel; custom-detail components get an explicit detail entry.")
          ].join("\n"),
          "desk"
        );
      }

      return h("Scroll", { key: "rhythm-overview-page", fillWidth: true, fillHeight: true },
        h("Column", { fillWidth: true, minHeight: 560, padding: [18, 20, 24, 20], gap: 16 },
          h("Row", { fillWidth: true, justify: "end" }, guideMenuButton()),
          h("Row", { fillWidth: true, justify: "center" }, protocolSummary(c, today)),
          hasAny ? null : h("Row", { fillWidth: true, adaptColors: false, alignItems: "center", gap: 8, padding: [12, 16], background: pal.chip, borderWidth: 1, borderColor: pal.border, radius: 16 },
            h("Icon", { name: "info", fontSize: 12, textColor: pal.muted }),
            h("Text", { fontSize: 12, textColor: pal.muted, wrap: true },
              tl("还没有记录。用右上角的 +250 ml 和 +1 开始今天的节律。", "No entries yet. Use +250 ml and +1 above to start today's rhythm."))
          ),
          controlsRow(c),
          viewMode === "calendar" ? calendarView(c) : (viewMode === "log" ? logView(c, days) : curvesView(c, days))
        )
      );
    }

    function renderDetail(env) {
      const c = config(env);
      const days = rangeSeries(rangeDays, c);
      const today = dayStats(todayKey(), c);
      const hasAny = days.some(function (d) { return d.w > 0 || d.s > 0; });
      return h("Split", {
        key: "rhythm-detail",
        layout: "split",
        preferredWidth: 1120,
        preferredHeight: 760,
        sidebarWidth: 272,
        collapseWidth: 760,
        activeDetail: guideKey !== "menu",
        backLabel: tl("目录", "Contents"),
        onBack: function () { setGuide("menu"); }
      },
        guideSidebar(c, today),
        guideContent(c, days, today, hasAny)
      );
    }

    export default {
      async scheduled() {
        $metrix.invalidate();
      },
      render(env) {
        lang = !env || !env.lang || env.lang === "zh" ? "zh" : "en";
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
	Style:            "Obsidian Translucent Glass / Tactile Rhythm HUD",
	Category:         "life",
	Icon:             "droplet",
	Description:      "Record water and standing breaks from a compact panel, then open a split detail workspace with statistics, habit guides, rich text and an image gallery.",
	RecommendedWidth: 332,
	Tags:             []string{"health", "water", "standing", "habit", "count", "streak", "charts"},
	Features:         []string{"material=\"hud\"", "surfaces=\"panel,detail\"", "detail-layout=\"split\"", "translucent obsidian gradient", "specular borderGradient", "gradient Ring", "segmented Progress", "spring tactile controls", "StatusDot(pulse)", "7-day rhythm strip", "Chart(area)", "Chart(bar)", "$metrix.storage", "$metrix.openDetail", "Split master-detail", "Markdown", "Gallery", "Segmented", "month calendar"},
	DesignNotes:      "Rhythm is the reference .bar for surface ownership: the compact panel performs quick logging, while the split detail page keeps a quiet guide directory on the left and statistics or rich editorial content on the right. It demonstrates Panel-to-Detail navigation without inventing media the component does not naturally need.",
	Source:           BuiltinRhythmBar,
}
