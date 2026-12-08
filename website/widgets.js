(() => {
  const state = {
    lang: "zh",
    heroKey: "USD",
    fxKey: "USD",
    fxMode: "area", // area | candle | retro
    fxHover: null,
    goldMode: "panel", // panel | menu
    goldTheme: "light", // light | dark
    bentoMasked: false,
    bentoRoute: "Direct",
    bentoProbing: false,
    bentoHoverText: "",
    hudMode: "matrix", // matrix | neon | ring
    clockMode: "world", // world | analog | digital
    pingHost: "223.5.5.5",
    floatActive: "gold",
  };

  const detectLang = () => {
    try {
      const saved = localStorage.getItem("sb_landing_lang");
      if (saved === "zh" || saved === "en") return saved;
    } catch {}
    return (navigator.language || "zh").toLowerCase().startsWith("zh") ? "zh" : "en";
  };

  const t = (key) => {
    const dict = window.SB_I18N[state.lang] || window.SB_I18N.zh;
    return Object.prototype.hasOwnProperty.call(dict, key) ? dict[key] : key;
  };
  const bi = (zh, en) => (state.lang === "zh" ? zh : en);

  const ICO_GOLD = `<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="#b46914" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-1.5px;flex-shrink:0"><circle cx="8" cy="8" r="6"/><path d="M18.09 10.37A6 6 0 1 1 10.34 18"/><path d="M7 6h1v4"/></svg>`;
  const ICO_BOLT = `<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="#1f7a5a" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-1.5px;flex-shrink:0"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>`;
  const ICO_CLOCK = `<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-1.5px;flex-shrink:0"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`;

  // Market datasets (realistic ScriptBoard FX & Gold series)
  const FX_DATA = {
    USD: {
      symbol: "$",
      pair: "USD / CNY",
      unit: "CNY",
      tray: "$ 7.0824",
      price: 7.0824,
      delta: "+0.10%",
      up: true,
      subZh: "美元 · 100 CNY ≈ 14.12 USD",
      subEn: "US Dollar · 100 CNY ≈ 14.12 USD",
      color: "#23537A",
      points: [7.01, 7.024, 7.018, 7.032, 7.028, 7.046, 7.041, 7.055, 7.062, 7.058, 7.071, 7.067, 7.079, 7.0824],
      labels: ["11/20", "11/21", "11/22", "11/23", "11/24", "11/25", "11/26", "11/27", "11/28", "11/29", "11/30", "12/01", "12/02", "12/03"],
    },
    EUR: {
      symbol: "€",
      pair: "EUR / CNY",
      unit: "CNY",
      tray: "€ 7.6940",
      price: 7.694,
      delta: "-0.18%",
      up: false,
      subZh: "欧元 · 100 CNY ≈ 13.00 EUR",
      subEn: "Euro · 100 CNY ≈ 13.00 EUR",
      color: "#2A7B62",
      points: [7.76, 7.752, 7.748, 7.739, 7.745, 7.731, 7.724, 7.729, 7.716, 7.712, 7.705, 7.708, 7.699, 7.694],
      labels: ["11/20", "11/21", "11/22", "11/23", "11/24", "11/25", "11/26", "11/27", "11/28", "11/29", "11/30", "12/01", "12/02", "12/03"],
    },
    JPY: {
      symbol: "¥",
      pair: "100 JPY / CNY",
      unit: "CNY",
      tray: "¥ 4.6820",
      price: 4.682,
      delta: "+0.24%",
      up: true,
      subZh: "日元 · 100 CNY ≈ 2,135 JPY",
      subEn: "Japanese Yen · 100 CNY ≈ 2,135 JPY",
      color: "#C26D2D",
      points: [4.62, 4.632, 4.628, 4.64, 4.645, 4.639, 4.651, 4.658, 4.654, 4.666, 4.671, 4.668, 4.676, 4.682],
      labels: ["11/20", "11/21", "11/22", "11/23", "11/24", "11/25", "11/26", "11/27", "11/28", "11/29", "11/30", "12/01", "12/02", "12/03"],
    },
    HKD: {
      symbol: "HK$",
      pair: "HKD / CNY",
      unit: "CNY",
      tray: "HK$ 0.9102",
      price: 0.9102,
      delta: "+0.05%",
      up: true,
      subZh: "港币 · 100 CNY ≈ 109.87 HKD",
      subEn: "HK Dollar · 100 CNY ≈ 109.87 HKD",
      color: "#5B5F97",
      points: [0.906, 0.907, 0.9068, 0.9075, 0.9079, 0.9082, 0.908, 0.9088, 0.909, 0.9087, 0.9094, 0.9096, 0.9099, 0.9102],
      labels: ["11/20", "11/21", "11/22", "11/23", "11/24", "11/25", "11/26", "11/27", "11/28", "11/29", "11/30", "12/01", "12/02", "12/03"],
    },
    GBP: {
      symbol: "£",
      pair: "GBP / CNY",
      unit: "CNY",
      tray: "£ 9.1840",
      price: 9.184,
      delta: "-0.12%",
      up: false,
      subZh: "英镑 · 100 CNY ≈ 10.89 GBP",
      subEn: "British Pound · 100 CNY ≈ 10.89 GBP",
      color: "#3D7A80",
      points: [9.24, 9.231, 9.235, 9.222, 9.218, 9.225, 9.212, 9.208, 9.201, 9.196, 9.199, 9.191, 9.188, 9.184],
      labels: ["11/20", "11/21", "11/22", "11/23", "11/24", "11/25", "11/26", "11/27", "11/28", "11/29", "11/30", "12/01", "12/02", "12/03"],
    },
  };

  const GOLD_BRANDS = [
    { zh: "周大福", en: "Chow Tai Fook", price: "¥1,518", delta: "+12", color: "#c53d3d" },
    { zh: "周生生", en: "Chow Sang Sang", price: "¥1,516", delta: "+10", color: "#c53d3d" },
    { zh: "六福珠宝", en: "Luk Fook", price: "¥1,515", delta: "+9", color: "#c53d3d" },
    { zh: "老凤祥", en: "Lao Feng Xiang", price: "¥1,512", delta: "+8", color: "#1f7a5a" },
  ];

  const BENTO_ROUTES = {
    Direct: {
      flag: "🇨🇳",
      ip: "203.0.113.42",
      locZh: "上海 · 中国电信",
      locEn: "Shanghai · China Telecom",
      asn: "AS4134 · Residential",
      probes: [
        { name: "Cloudflare", vals: [26, 24, 29, 25, 27, 23, 28, 25, 24, 26, 25, 24] },
        { name: "GitHub", vals: [62, 58, 74, 65, 61, 59, 68, 63, 60, 64, 58, 61] },
        { name: "Google", vals: [148, 152, 144, 160, 155, 149, 158, 151, 147, 153, 150, 146] },
        { name: "OpenAI", vals: [164, 158, 172, 161, 168, 159, 165, 160, 163, 157, 162, 159] },
        { name: "Apple", vals: [31, 29, 34, 30, 28, 32, 31, 29, 30, 28, 31, 29] },
        { name: "Bilibili", vals: [14, 15, 13, 16, 14, 15, 13, 14, 15, 14, 13, 14] },
      ],
    },
    "HK-Edge": {
      flag: "🇭🇰",
      ip: "198.51.100.88",
      locZh: "香港 · HGC Broadband",
      locEn: "Hong Kong · HGC Broadband",
      asn: "AS9304 · Low Latency",
      probes: [
        { name: "Cloudflare", vals: [8, 9, 7, 8, 9, 8, 7, 8, 9, 8, 7, 8] },
        { name: "GitHub", vals: [34, 36, 33, 35, 32, 34, 37, 33, 35, 34, 32, 33] },
        { name: "Google", vals: [19, 21, 18, 20, 19, 22, 18, 20, 19, 21, 19, 18] },
        { name: "OpenAI", vals: [42, 44, 41, 45, 43, 40, 44, 42, 41, 43, 42, 40] },
        { name: "Apple", vals: [12, 14, 11, 13, 12, 13, 11, 12, 13, 12, 11, 12] },
        { name: "Bilibili", vals: [38, 41, 37, 39, 40, 38, 36, 39, 38, 40, 37, 38] },
      ],
    },
    "JP-Tokyo": {
      flag: "🇯🇵",
      ip: "192.0.2.154",
      locZh: "东京 · IIJ Backbone",
      locEn: "Tokyo · IIJ Backbone",
      asn: "AS2497 · Fiber",
      probes: [
        { name: "Cloudflare", vals: [11, 12, 10, 11, 13, 11, 10, 12, 11, 10, 12, 11] },
        { name: "GitHub", vals: [28, 30, 27, 29, 28, 31, 27, 28, 29, 27, 28, 26] },
        { name: "Google", vals: [15, 16, 14, 15, 17, 15, 14, 16, 15, 14, 15, 14] },
        { name: "OpenAI", vals: [31, 33, 30, 32, 29, 31, 33, 30, 31, 30, 32, 29] },
        { name: "Apple", vals: [18, 19, 17, 18, 20, 18, 17, 19, 18, 17, 18, 17] },
        { name: "Bilibili", vals: [68, 72, 65, 70, 69, 67, 71, 66, 68, 69, 66, 67] },
      ],
    },
    "SG-Relay": {
      flag: "🇸🇬",
      ip: "203.0.113.199",
      locZh: "新加坡 · Equinix SG",
      locEn: "Singapore · Equinix SG",
      asn: "AS13335 · Edge",
      probes: [
        { name: "Cloudflare", vals: [6, 7, 6, 8, 7, 6, 7, 6, 8, 6, 7, 6] },
        { name: "GitHub", vals: [44, 46, 43, 45, 42, 44, 47, 43, 45, 44, 42, 43] },
        { name: "Google", vals: [22, 24, 21, 23, 22, 25, 21, 23, 22, 24, 21, 22] },
        { name: "OpenAI", vals: [48, 51, 47, 49, 46, 50, 48, 47, 49, 48, 46, 47] },
        { name: "Apple", vals: [20, 21, 19, 20, 22, 20, 19, 21, 20, 19, 20, 19] },
        { name: "Bilibili", vals: [54, 58, 52, 55, 53, 56, 54, 52, 55, 53, 54, 52] },
      ],
    },
  };

  const PING_HOSTS = {
    "223.5.5.5": { label: "AliDNS", history: [14, 13, 15, 14, 12, 16, 14, 13, 15, 14] },
    "1.1.1.1": { label: "1.1.1.1", history: [24, 26, 23, 25, 24, 27, 25, 24, 23, 25] },
    "8.8.8.8": { label: "8.8.8.8", history: [34, 36, 33, 35, 38, 34, 33, 35, 36, 34] },
    "github.com": { label: "GitHub", history: [61, 58, 66, 62, 59, 64, 60, 63, 59, 61] },
  };

  const HUD_ITEMS = [
    { zh: "CPU 负载", en: "CPU Load", pct: 38, val: "38%", color: "#34d399", to: "#10b981" },
    { zh: "内存占用", en: "Memory", pct: 64, val: "10.2 / 16 GB", color: "#38bdf8", to: "#2563eb" },
    { zh: "Claude 本周配额", en: "Claude Weekly", pct: 76, val: "76%", color: "#f59e0b", to: "#ea580c" },
    { zh: "年度阅读目标", en: "Yearly Reading", pct: 84, val: "21 / 25", color: "#a78bfa", to: "#6366f1" },
  ];

  // =====================================================
  // RENDERERS
  // =====================================================

  function renderHeroStage() {
    const codeEl = document.getElementById("hero-code-body");
    const dimEl = document.getElementById("hero-dim-bar");
    const winEl = document.getElementById("hero-mac-body");
    const trayEl = document.getElementById("hero-tray-text");
    if (!codeEl || !winEl) return;

    const isGold = state.heroKey === "GOLD";
    const fx = FX_DATA[state.heroKey] || FX_DATA.USD;

    const titleStr = isGold ? bi("门市金价", "Retail Gold") : fx.pair;
    const bigStr = isGold ? bi("1506.2 元/克", "1506.2 CNY/g") : fx.price.toFixed(4);
    const trayStr = isGold ? "Au 1506.2" : fx.tray;

    codeEl.innerHTML =
`<span class="tok-k">export function</span> render(ctx) {
  <span class="tok-k">return</span> {
    title: <span class="tok-s">"${titleStr}"</span>,
    big: <span class="tok-s">"${bigStr}"</span>,
    menubar: { title: <span class="tok-s">"${trayStr}"</span> },
    ${isGold ? `kv: brands.slice(<span class="tok-n">0</span>, <span class="tok-n">3</span>),` : `chart: { type: <span class="tok-s">"area"</span>, series },`}
  };
}`;

    const heroOpts = [
      { k: "USD", label: "USD" },
      { k: "EUR", label: "EUR" },
      { k: "JPY", label: "JPY" },
      { k: "GOLD", label: bi("金价", "Gold") },
    ];
    dimEl.innerHTML = heroOpts
      .map(
        (o) =>
          `<button class="hero-dim-pill ${state.heroKey === o.k ? "active" : ""}" data-hero-key="${o.k}">${o.label}</button>`
      )
      .join("");
    dimEl.querySelectorAll("[data-hero-key]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.heroKey = btn.dataset.heroKey;
        renderHeroStage();
      });
    });

    trayEl.textContent = trayStr;

    if (isGold) {
      winEl.innerHTML = `
        <div class="pi-card" style="padding:11px 12px">
          <div class="pi-kicker">
            <span>${bi("门市金价 · 实时", "Retail Gold · Live")}</span>
            <span class="delta-badge delta-up">▲ +0.82%</span>
          </div>
          <div class="pi-hero-row">
            <div><span class="pi-hero-num" style="font-size:24px">1506.2</span><span class="pi-hero-unit">${bi("元/克", "CNY/g")}</span></div>
          </div>
          <div class="kv-list" style="margin-top:6px">
            ${GOLD_BRANDS.slice(0, 3)
              .map(
                (b) => `
              <div class="kv-row" style="padding:4.5px 0;font-size:11px">
                <span class="kv-left"><span class="status-dot" style="background:${b.color}"></span>${bi(b.zh, b.en)}</span>
                <span class="kv-val">${b.price}</span>
              </div>`
              )
              .join("")}
          </div>
        </div>`;
    } else {
      const pts = fx.points;
      const min = Math.min(...pts);
      const max = Math.max(...pts);
      const span = max - min || 1;
      const W = 210,
        H = 54;
      const coords = pts.map((v, i) => [
        (i / (pts.length - 1)) * W,
        H - 6 - ((v - min) / span) * (H - 14),
      ]);
      const dLine = coords.map((p, i) => `${i === 0 ? "M" : "L"}${p[0].toFixed(1)},${p[1].toFixed(1)}`).join(" ");
      const dArea = `${dLine} L${W},${H} L0,${H} Z`;
      winEl.innerHTML = `
        <div class="pi-card" style="padding:11px 12px">
          <div class="pi-kicker">
            <span>${fx.symbol} ${fx.pair}</span>
            <span class="delta-badge ${fx.up ? "delta-up" : "delta-down"}">${fx.up ? "▲" : "▼"} ${fx.delta}</span>
          </div>
          <div class="pi-hero-row">
            <div class="pi-hero-num" style="font-size:24px">${fx.price.toFixed(4)}</div>
          </div>
          <div class="pi-sub" style="font-size:10.5px">${bi(fx.subZh, fx.subEn)}</div>
          <svg viewBox="0 0 ${W} ${H}" style="width:100%;height:54px;margin-top:6px;display:block">
            <defs>
              <linearGradient id="heroGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="${fx.color}" stop-opacity="0.26"/>
                <stop offset="100%" stop-color="${fx.color}" stop-opacity="0.01"/>
              </linearGradient>
            </defs>
            <path d="${dArea}" fill="url(#heroGrad)"/>
            <path d="${dLine}" fill="none" stroke="${fx.color}" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
            <circle cx="${coords[coords.length - 1][0]}" cy="${coords[coords.length - 1][1]}" r="3" fill="${fx.color}"/>
          </svg>
        </div>`;
    }
  }

  function renderFxWidget() {
    const root = document.getElementById("widget-fx");
    if (!root) return;
    const fx = FX_DATA[state.fxKey];
    const pts = fx.points;
    const min = Math.min(...pts);
    const max = Math.max(...pts);
    const avg = pts.reduce((a, b) => a + b, 0) / pts.length;
    const amp = ((max - min) / min) * 100;
    const idx = state.fxHover !== null ? state.fxHover : pts.length - 1;
    const curVal = pts[idx];
    const curLabel = fx.labels[idx];

    const W = 500,
      H = 132,
      padL = 8,
      padR = 46,
      padT = 12,
      padB = 22;
    const innerW = W - padL - padR;
    const innerH = H - padT - padB;
    const span = max - min || 1;
    const xOf = (i) => padL + (i / (pts.length - 1)) * innerW;
    const yOf = (v) => padT + innerH - ((v - min) / span) * innerH;

    let chartSvg = "";
    if (state.fxMode === "candle") {
      const bars = pts
        .map((close, i) => {
          const open = i === 0 ? close * 0.9992 : pts[i - 1];
          const high = Math.max(open, close) + span * 0.09;
          const low = Math.min(open, close) - span * 0.08;
          const x = xOf(i);
          const col = close >= open ? "#c53d3d" : "#1f7a5a";
          const yTop = yOf(Math.max(open, close));
          const yBot = yOf(Math.min(open, close));
          const h = Math.max(3, yBot - yTop);
          return `
            <line x1="${x.toFixed(1)}" y1="${yOf(Math.min(max, high)).toFixed(1)}" x2="${x.toFixed(1)}" y2="${yOf(Math.max(min, low)).toFixed(1)}" stroke="${col}" stroke-width="1.3"/>
            <rect x="${(x - 6).toFixed(1)}" y="${yTop.toFixed(1)}" width="12" height="${h.toFixed(1)}" rx="1.5" fill="${col}" opacity="${state.fxHover === i ? 1 : 0.85}"/>`;
        })
        .join("");
      chartSvg = bars;
    } else if (state.fxMode === "retro") {
      const vGrid = pts
        .map((_, i) => `<line x1="${xOf(i).toFixed(1)}" y1="${padT}" x2="${xOf(i).toFixed(1)}" y2="${padT + innerH}" stroke="rgba(28,25,23,0.11)" stroke-width="1"/>`)
        .join("");
      const dLine = pts.map((v, i) => `${i === 0 ? "M" : "L"}${xOf(i).toFixed(1)},${yOf(v).toFixed(1)}`).join(" ");
      const sqs = pts
        .map((v, i) => `<rect x="${(xOf(i) - 3).toFixed(1)}" y="${(yOf(v) - 3).toFixed(1)}" width="6" height="6" fill="#181715"/>`)
        .join("");
      chartSvg = `${vGrid}<path d="${dLine}" fill="none" stroke="#181715" stroke-width="1.8"/>${sqs}`;
    } else {
      const dLine = pts.map((v, i) => `${i === 0 ? "M" : "L"}${xOf(i).toFixed(1)},${yOf(v).toFixed(1)}`).join(" ");
      const dArea = `${dLine} L${xOf(pts.length - 1).toFixed(1)},${padT + innerH} L${padL},${padT + innerH} Z`;
      chartSvg = `
        <defs>
          <linearGradient id="fxAreaGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="${fx.color}" stop-opacity="0.25"/>
            <stop offset="100%" stop-color="${fx.color}" stop-opacity="0.01"/>
          </linearGradient>
        </defs>
        <path d="${dArea}" fill="url(#fxAreaGrad)"/>
        <path d="${dLine}" fill="none" stroke="${fx.color}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
        <line x1="${padL}" y1="${yOf(pts[pts.length - 1]).toFixed(1)}" x2="${padL + innerW}" y2="${yOf(pts[pts.length - 1]).toFixed(1)}" stroke="${fx.color}" stroke-dasharray="3 3" stroke-opacity="0.45"/>`;
    }

    const hx = xOf(idx);
    const hy = yOf(curVal);
    const crosshair = `
      <line x1="${hx.toFixed(1)}" y1="${padT}" x2="${hx.toFixed(1)}" y2="${padT + innerH}" stroke="rgba(28,25,23,0.28)" stroke-dasharray="3 2"/>
      <line x1="${padL}" y1="${hy.toFixed(1)}" x2="${padL + innerW}" y2="${hy.toFixed(1)}" stroke="rgba(28,25,23,0.18)" stroke-dasharray="3 2"/>
      <circle cx="${hx.toFixed(1)}" cy="${hy.toFixed(1)}" r="4" fill="#ffffff" stroke="${fx.color}" stroke-width="2.2"/>
      <rect x="${padL + innerW + 4}" y="${(hy - 9).toFixed(1)}" width="40" height="17" rx="4" fill="#181715"/>
      <text x="${padL + innerW + 24}" y="${(hy + 3).toFixed(1)}" text-anchor="middle" fill="#fff" font-size="9.5" font-family="Geist Mono, monospace">${curVal.toFixed(curVal < 2 ? 4 : 2)}</text>`;

    const xTicks = [0, 4, 9, 13]
      .map(
        (i) =>
          `<text x="${xOf(i).toFixed(1)}" y="${H - 4}" text-anchor="${i === 0 ? "start" : i === 13 ? "end" : "middle"}" fill="#8f8b82" font-size="9.5" font-family="Geist Mono, monospace">${fx.labels[i]}</text>`
      )
      .join("");

    root.innerHTML = `
      <div class="pi-card">
        <div class="pi-kicker">
          <span>${fx.symbol} ${fx.pair} · ${state.fxHover !== null ? curLabel : bi("近 14 日", "14 Days")}</span>
          <span class="delta-badge ${fx.up ? "delta-up" : "delta-down"}">${fx.up ? "▲" : "▼"} ${fx.delta}</span>
        </div>
        <div class="pi-hero-row">
          <div>
            <span class="pi-hero-num">${curVal.toFixed(4)}</span>
            <span class="pi-hero-unit">${fx.unit}</span>
          </div>
          <span style="font-size:11px;color:#8f8b82">${t("f1HoverTip")}</span>
        </div>
        <div class="pi-sub">${bi(fx.subZh, fx.subEn)}</div>

        <div class="chart-wrap" id="fx-chart-box">
          <svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="none">
            <line x1="${padL}" y1="${padT + innerH}" x2="${padL + innerW}" y2="${padT + innerH}" stroke="rgba(28,25,23,0.08)"/>
            ${chartSvg}
            ${crosshair}
            ${xTicks}
          </svg>
        </div>

        <div class="pi-stats-row">
          <div><div class="pi-stat-k">${t("f1High")}</div><div class="pi-stat-v">${max.toFixed(4)}</div></div>
          <div><div class="pi-stat-k">${t("f1Low")}</div><div class="pi-stat-v">${min.toFixed(4)}</div></div>
          <div><div class="pi-stat-k">${t("f1Avg")}</div><div class="pi-stat-v">${avg.toFixed(4)}</div></div>
          <div><div class="pi-stat-k">${t("f1Amp")}</div><div class="pi-stat-v">${amp.toFixed(2)}%</div></div>
        </div>

        <div class="pi-pills">
          ${Object.keys(FX_DATA)
            .map((k) => `<button class="pi-pill ${state.fxKey === k ? "active" : ""}" data-fx="${k}">${k}</button>`)
            .join("")}
        </div>
      </div>`;

    root.querySelectorAll("[data-fx]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.fxKey = btn.dataset.fx;
        state.fxHover = null;
        renderFxWidget();
      });
    });

    const box = document.getElementById("fx-chart-box");
    const updateHover = (clientX) => {
      const r = box.getBoundingClientRect();
      const rel = Math.max(0, Math.min(1, (clientX - r.left) / (r.width * 0.9)));
      const i = Math.round(rel * (pts.length - 1));
      if (state.fxHover !== i) {
        state.fxHover = i;
        renderFxWidget();
      }
    };
    box.addEventListener("mousemove", (e) => updateHover(e.clientX));
    box.addEventListener("mouseleave", () => {
      if (state.fxHover !== null) {
        state.fxHover = null;
        renderFxWidget();
      }
    });
    box.addEventListener("touchmove", (e) => {
      if (e.touches[0]) updateHover(e.touches[0].clientX);
    }, { passive: true });

    document.querySelectorAll("[data-fx-mode]").forEach((b) => {
      b.classList.toggle("active", b.dataset.fxMode === state.fxMode);
    });
  }

  function renderGoldDualWidget() {
    const left = document.getElementById("widget-gold-card");
    const right = document.getElementById("widget-gold-bar");
    if (!left || !right) return;

    left.innerHTML = `
      <div class="pi-card" style="padding:13px 14px">
        <div class="pi-kicker">
          <span style="display:inline-flex;align-items:center;gap:5px">${ICO_GOLD} ${bi("门市金价", "Retail Gold")}</span>
          <span class="delta-badge delta-up">▲ +0.82%</span>
        </div>
        <div class="pi-hero-row">
          <div><span class="pi-hero-num" style="font-size:26px">1506.2</span><span class="pi-hero-unit">${bi("元/克", "CNY/g")}</span></div>
        </div>
        <div class="pi-sub">${t("f2SpotLabel")} · ${t("f2Updated")}</div>
        <div class="kv-list">
          ${GOLD_BRANDS.map(
            (b) => `
            <div class="kv-row">
              <span class="kv-left"><span class="status-dot" style="background:${b.color}"></span>${bi(b.zh, b.en)}</span>
              <span class="kv-val">${b.price} <span style="color:${b.color};font-size:10.5px;font-weight:500">${b.delta}</span></span>
            </div>`
          ).join("")}
        </div>
      </div>`;

    const isDark = state.goldTheme === "dark";
    const darkCls = isDark ? "dark-mode" : "";
    const bodyHtml =
      state.goldMode === "panel"
        ? `
          <div class="pi-card ${darkCls}" style="padding:12px 13px;box-shadow:0 12px 28px rgba(0,0,0,0.28)">
            <div class="pi-kicker">
              <span style="display:inline-flex;align-items:center;gap:5px;font-weight:600;color:${isDark ? "#f0efea" : "#181715"}">${ICO_GOLD} ${bi("门市金价", "Retail Gold")}</span>
              <span class="delta-badge delta-up" style="font-size:10px">1506.2</span>
            </div>
            <div class="kv-list" style="margin-top:4px">
              ${GOLD_BRANDS.slice(0, 3)
                .map(
                  (b) => `
                <div class="kv-row" style="padding:5px 0">
                  <span>${bi(b.zh, b.en)}</span>
                  <span class="kv-val">${b.price}</span>
                </div>`
                )
                .join("")}
            </div>
          </div>`
        : `
          <div class="menubar-dropdown ${darkCls}">
            <div class="mb-item"><span>${bi("现货实时金价", "Spot Gold")}</span><strong class="tnum">¥1,506.2/g</strong></div>
            <div class="mb-sep"></div>
            ${GOLD_BRANDS.slice(0, 3)
              .map(
                (b) =>
                  `<div class="mb-item"><span>${bi(b.zh, b.en)}</span><span class="tnum" style="opacity:0.78">${b.price}</span></div>`
              )
              .join("")}
            <div class="mb-sep"></div>
            <div class="mb-item" style="opacity:0.72"><span>${bi("复制金价摘要", "Copy Summary")}</span><span>⌘C</span></div>
          </div>`;

    right.innerHTML = `
      <div class="menubar-strip">
        <span>macOS Menu Bar</span>
        <button class="menubar-chip" id="gold-tray-toggle"><span class="tray-dot"></span>${ICO_GOLD} 1506.2</button>
      </div>
      ${bodyHtml}`;

    document.getElementById("gold-tray-toggle")?.addEventListener("click", () => {
      state.goldMode = state.goldMode === "panel" ? "menu" : "panel";
      renderGoldDualWidget();
    });

    document.querySelectorAll("[data-gold-mode]").forEach((b) => {
      b.classList.toggle("active", b.dataset.goldMode === state.goldMode);
    });
    document.querySelectorAll("[data-gold-theme]").forEach((b) => {
      b.classList.toggle("active", b.dataset.goldTheme === state.goldTheme);
    });
  }

  function renderBentoWidget() {
    const root = document.getElementById("widget-bento");
    if (!root) return;
    const r = BENTO_ROUTES[state.bentoRoute];
    const shownIP = state.bentoMasked ? "•••.•••.•••.•••" : r.ip;

    const dotClass = (ms) => {
      if (state.bentoProbing) return "p-pend";
      if (ms < 45) return "p-ok";
      if (ms < 120) return "p-mid";
      return "p-slow";
    };

    root.innerHTML = `
      <div class="pi-card">
        <div class="bento-grid">
          <div style="display:flex;flex-direction:column;justify-content:space-between;gap:10px">
            <div>
              <div class="pi-kicker" style="margin-bottom:4px">
                <span>${r.flag} ${bi("当前出口 IP", "Exit IP")}</span>
                <button class="pi-pill" id="bento-mask-btn" title="${t("f3MaskTitle")}" style="padding:1px 7px;font-size:10.5px">${state.bentoMasked ? bi("显示", "Show") : bi("打码", "Mask")}</button>
              </div>
              <div class="bento-ip tnum">${shownIP}</div>
              <div class="pi-sub" style="margin-top:4px">${bi(r.locZh, r.locEn)}</div>
              <div style="font-family:var(--font-mono);font-size:10.5px;color:#8f8b82;margin-top:2px">${r.asn}</div>
            </div>
            <div style="font-size:11px;color:#625f59;min-height:16px" id="bento-hover-tip">${state.bentoHoverText || bi("悬浮右侧点阵查看单轮延迟", "Hover matrix cells for round ms")}</div>
          </div>

          <div class="probe-rows">
            ${r.probes
              .map((p) => {
                const avg = Math.round(p.vals.reduce((a, b) => a + b, 0) / p.vals.length);
                return `
                <div class="probe-row">
                  <span style="color:#625f59;font-weight:500">${p.name}</span>
                  <div class="probe-dots">
                    ${p.vals
                      .map(
                        (ms, idx) =>
                          `<span class="p-dot ${dotClass(ms)}" data-probe-tip="${p.name} #${idx + 1}: ${ms} ms"></span>`
                      )
                      .join("")}
                  </div>
                  <span class="tnum" style="text-align:right;font-family:var(--font-mono);color:#181715;font-weight:600">${state.bentoProbing ? "--" : avg + "ms"}</span>
                </div>`;
              })
              .join("")}
          </div>
        </div>

        <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;margin-top:12px;padding-top:10px;border-top:1px solid var(--paper-hairline);flex-wrap:wrap">
          <div style="display:flex;align-items:center;gap:5px;flex-wrap:wrap">
            <span style="font-size:11px;color:#8f8b82;margin-right:2px">${t("f3RouteLabel")}</span>
            ${Object.keys(BENTO_ROUTES)
              .map(
                (rk) =>
                  `<button class="pi-pill ${state.bentoRoute === rk ? "active" : ""}" data-route="${rk}">${rk}</button>`
              )
              .join("")}
          </div>
          <button class="pi-pill" id="bento-probe-btn" style="background:#181715;border-color:#181715;color:#fff">${state.bentoProbing ? t("f3Probing") : t("f3ProbeBtn")}</button>
        </div>
      </div>`;

    document.getElementById("bento-mask-btn")?.addEventListener("click", () => {
      state.bentoMasked = !state.bentoMasked;
      renderBentoWidget();
    });

    root.querySelectorAll("[data-route]").forEach((b) => {
      b.addEventListener("click", () => {
        state.bentoRoute = b.dataset.route;
        state.bentoHoverText = "";
        renderBentoWidget();
      });
    });

    root.querySelectorAll("[data-probe-tip]").forEach((dot) => {
      dot.addEventListener("mouseenter", () => {
        const tip = document.getElementById("bento-hover-tip");
        if (tip) tip.textContent = dot.dataset.probeTip;
      });
    });

    document.getElementById("bento-probe-btn")?.addEventListener("click", () => {
      if (state.bentoProbing) return;
      state.bentoProbing = true;
      renderBentoWidget();
      setTimeout(() => {
        // Jitter latencies realistically
        BENTO_ROUTES[state.bentoRoute].probes.forEach((p) => {
          p.vals = p.vals.map((v) => Math.max(5, v + Math.round((Math.random() - 0.5) * 6)));
        });
        state.bentoProbing = false;
        renderBentoWidget();
      }, 420);
    });
  }

  function renderHudWidget() {
    const root = document.getElementById("widget-hud");
    if (!root) return;

    if (state.hudMode === "matrix") {
      const cols = 28;
      const rows = 5;
      root.innerHTML = `
        <div class="hud-card">
          ${HUD_ITEMS.map((it) => {
            const litCols = Math.round((it.pct / 100) * cols);
            let grid = "";
            for (let c = 0; c < cols; c++) {
              const on = c < litCols;
              let cells = "";
              for (let r = 0; r < rows; r++) {
                const bg = on ? `background:${it.color};box-shadow:0 0 6px ${it.color}88;animation-delay:${(c * 45) % 1200}ms` : "";
                cells += `<span class="led-cell ${on ? "on" : ""}" style="${bg}"></span>`;
              }
              grid += `<div class="led-col">${cells}</div>`;
            }
            return `
              <div class="matrix-item">
                <div class="matrix-head"><strong>${bi(it.zh, it.en)}</strong><span class="tnum">${it.val}</span></div>
                <div class="led-bar">${grid}</div>
              </div>`;
          }).join("")}
        </div>`;
    } else if (state.hudMode === "neon") {
      root.innerHTML = `
        <div class="hud-card" style="display:flex;flex-direction:column;gap:14px">
          ${HUD_ITEMS.map(
            (it) => `
            <div>
              <div class="matrix-head" style="margin-bottom:6px"><strong>${bi(it.zh, it.en)}</strong><span class="tnum" style="color:${it.color}">${it.val}</span></div>
              <div class="neon-track">
                <div class="neon-fill" style="width:${it.pct}%;background:linear-gradient(90deg,${it.color},${it.to});box-shadow:0 0 12px ${it.color}aa"></div>
              </div>
            </div>`
          ).join("")}
        </div>`;
    } else {
      // Concentric Apple-Watch style rings
      const rings = HUD_ITEMS.map((it, idx) => {
        const radius = 58 - idx * 12;
        const circ = 2 * Math.PI * radius;
        const dash = (it.pct / 100) * circ;
        return `
          <circle cx="72" cy="72" r="${radius}" fill="none" stroke="${it.color}" stroke-opacity="0.16" stroke-width="8"/>
          <circle cx="72" cy="72" r="${radius}" fill="none" stroke="${it.color}" stroke-width="8" stroke-linecap="round"
            stroke-dasharray="${dash.toFixed(1)} ${circ.toFixed(1)}" transform="rotate(-90 72 72)"/>`;
      }).join("");
      root.innerHTML = `
        <div class="hud-card">
          <div class="rings-stage">
            <svg width="144" height="144" viewBox="0 0 144 144">${rings}</svg>
            <div style="display:flex;flex-direction:column;gap:8px;min-width:170px">
              ${HUD_ITEMS.map(
                (it) => `
                <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;font-size:12px">
                  <span style="display:flex;align-items:center;gap:6px;color:#d4d4d8">
                    <span class="status-dot" style="background:${it.color}"></span>${bi(it.zh, it.en)}
                  </span>
                  <span class="tnum" style="font-family:var(--font-mono);color:#fff;font-weight:600">${it.val}</span>
                </div>`
              ).join("")}
            </div>
          </div>
        </div>`;
    }

    document.querySelectorAll("[data-hud-mode]").forEach((b) => {
      b.classList.toggle("active", b.dataset.hudMode === state.hudMode);
    });
  }

  function formatZoneTime(offsetHours) {
    const now = new Date();
    const utc = now.getTime() + now.getTimezoneOffset() * 60000;
    const d = new Date(utc + offsetHours * 3600000);
    const pad = (n) => String(n).padStart(2, "0");
    return {
      h: d.getHours(),
      m: d.getMinutes(),
      s: d.getSeconds(),
      str: `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`,
    };
  }

  function renderClockWidget() {
    const root = document.getElementById("widget-clock");
    if (!root) return;
    const zones = [
      { zh: "北京 / 上海", en: "Beijing", off: 8 },
      { zh: "东京", en: "Tokyo", off: 9 },
      { zh: "伦敦", en: "London", off: 0 },
      { zh: "纽约", en: "New York", off: -5 },
    ];

    if (state.clockMode === "analog") {
      const bj = formatZoneTime(8);
      const sAng = bj.s * 6;
      const mAng = bj.m * 6 + bj.s * 0.1;
      const hAng = ((bj.h % 12) + bj.m / 60) * 30;
      const ticks = Array.from({ length: 12 }, (_, i) => {
        const a = (i * 30 * Math.PI) / 180;
        const x1 = 60 + Math.sin(a) * 44;
        const y1 = 60 - Math.cos(a) * 44;
        const x2 = 60 + Math.sin(a) * 50;
        const y2 = 60 - Math.cos(a) * 50;
        return `<line x1="${x1.toFixed(1)}" y1="${y1.toFixed(1)}" x2="${x2.toFixed(1)}" y2="${y2.toFixed(1)}" stroke="#8f8b82" stroke-width="${i % 3 === 0 ? 2 : 1}"/>`;
      }).join("");
      root.innerHTML = `
        <div class="pi-card" style="display:flex;flex-direction:column;align-items:center;padding:12px">
          <svg width="120" height="120" viewBox="0 0 120 120">
            <circle cx="60" cy="60" r="54" fill="#faf9f6" stroke="rgba(28,25,23,0.14)" stroke-width="1.5"/>
            ${ticks}
            <line x1="60" y1="60" x2="60" y2="30" stroke="#181715" stroke-width="2.6" stroke-linecap="round" transform="rotate(${hAng} 60 60)"/>
            <line x1="60" y1="60" x2="60" y2="20" stroke="#181715" stroke-width="1.8" stroke-linecap="round" transform="rotate(${mAng} 60 60)"/>
            <line x1="60" y1="68" x2="60" y2="16" stroke="#c53d3d" stroke-width="1.1" stroke-linecap="round" transform="rotate(${sAng} 60 60)"/>
            <circle cx="60" cy="60" r="3" fill="#181715"/>
          </svg>
          <div class="tnum" style="font-family:var(--font-mono);font-size:12px;color:#625f59;margin-top:4px">${bi("北京", "Beijing")} · ${bj.str}</div>
        </div>`;
    } else if (state.clockMode === "digital") {
      const bj = formatZoneTime(8);
      root.innerHTML = `
        <div class="pi-card" style="padding:18px 14px;text-align:center">
          <div style="font-size:11px;color:#8f8b82;margin-bottom:6px">${bi("本地实时 · UTC+8", "Local Live · UTC+8")}</div>
          <div class="tnum" style="font-family:var(--font-mono);font-size:32px;font-weight:350;letter-spacing:-0.03em">${bj.str}</div>
          <div style="font-size:11.5px;color:#625f59;margin-top:8px">${bi("伦敦", "LDN")} ${formatZoneTime(0).str.slice(0, 5)} · ${bi("纽约", "NYC")} ${formatZoneTime(-5).str.slice(0, 5)}</div>
        </div>`;
    } else {
      root.innerHTML = `
        <div class="pi-card" style="padding:11px 13px">
          ${zones
            .map((z) => {
              const tm = formatZoneTime(z.off);
              return `
                <div class="clock-row">
                  <div>
                    <div style="font-size:12px;font-weight:500">${bi(z.zh, z.en)}</div>
                    <div style="font-size:10px;color:#8f8b82">UTC${z.off >= 0 ? "+" + z.off : z.off}</div>
                  </div>
                  <div class="clock-time">${tm.str}</div>
                </div>`;
            })
            .join("")}
        </div>`;
    }

    document.querySelectorAll("[data-clock-mode]").forEach((b) => {
      b.classList.toggle("active", b.dataset.clockMode === state.clockMode);
    });
  }

  function renderPingWidget() {
    const root = document.getElementById("widget-ping");
    if (!root) return;
    const h = PING_HOSTS[state.pingHost];
    const hist = h.history;
    const latest = hist[hist.length - 1];
    const min = Math.min(...hist);
    const max = Math.max(...hist);
    const jitter = Math.max(1, Math.round((max - min) / 3));

    const W = 210,
      H = 38;
    const span = max - min || 1;
    const d = hist
      .map((v, i) => {
        const x = (i / (hist.length - 1)) * W;
        const y = H - 5 - ((v - min) / span) * (H - 10);
        return `${i === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`;
      })
      .join(" ");

    root.innerHTML = `
      <div class="pi-card" style="padding:12px 13px">
        <div class="pi-kicker" style="margin-bottom:6px">
          <span style="display:inline-flex;align-items:center;gap:5px;font-weight:600;color:#181715">${ICO_BOLT} Ping Monitor</span>
          <span style="font-family:var(--font-mono);font-size:10.5px">${state.pingHost}</span>
        </div>
        <div class="pi-pills" style="margin-top:0;margin-bottom:8px">
          ${Object.entries(PING_HOSTS)
            .map(
              ([ip, cfg]) =>
                `<button class="pi-pill ${state.pingHost === ip ? "active" : ""}" data-ping-host="${ip}" style="padding:2px 7px;font-size:10.5px">${cfg.label}</button>`
            )
            .join("")}
        </div>
        <div style="display:flex;align-items:baseline;justify-content:space-between;gap:8px">
          <div><span class="pi-hero-num" style="font-size:26px;color:#1f7a5a">${latest}</span><span class="pi-hero-unit">ms</span></div>
          <button class="pi-pill" id="ping-run-btn" style="background:#23537a;border-color:#23537a;color:#fff;padding:3px 10px">${t("f5PingBtn")}</button>
        </div>
        <svg viewBox="0 0 ${W} ${H}" style="width:100%;height:38px;margin-top:6px;display:block">
          <path d="${d}" fill="none" stroke="#1f7a5a" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
        <div style="display:flex;justify-content:space-between;font-size:10.5px;color:#625f59;margin-top:6px;padding-top:6px;border-top:1px solid var(--paper-hairline);font-family:var(--font-mono)">
          <span>${t("f5Min")} ${min}</span>
          <span>${t("f5Max")} ${max}</span>
          <span>${t("f5Jitter")} ${jitter}</span>
          <span>${t("f5Loss")} 0%</span>
        </div>
      </div>`;

    root.querySelectorAll("[data-ping-host]").forEach((b) => {
      b.addEventListener("click", () => {
        state.pingHost = b.dataset.pingHost;
        renderPingWidget();
      });
    });
    document.getElementById("ping-run-btn")?.addEventListener("click", () => {
      const base = hist[hist.length - 1];
      const next = Math.max(6, base + Math.round((Math.random() - 0.48) * 6));
      hist.push(next);
      if (hist.length > 12) hist.shift();
      renderPingWidget();
    });
  }

  function renderFloatingBarWidget() {
    const root = document.getElementById("widget-floatbar");
    if (!root) return;
    const nowTime = formatZoneTime(8).str.slice(0, 5);
    const pills = [
      { id: "gold", label: `${ICO_GOLD} 1506.2` },
      { id: "fx", label: "$ 7.0824" },
      { id: "ping", label: `${ICO_BOLT} 14ms` },
      { id: "clock", label: `${ICO_CLOCK} ${nowTime}` },
    ];

    const flyoutMap = {
      gold: {
        title: bi("门市金价 · 悬浮浮层", "Retail Gold · Flyout"),
        big: "1506.2",
        unit: bi("元/克", "CNY/g"),
        sub: bi("周大福 ¥1,518 · 周生生 ¥1,516", "CTF ¥1,518 · CSS ¥1,516"),
      },
      fx: {
        title: bi("实时汇率 · 悬浮浮层", "Live FX · Flyout"),
        big: "7.0824",
        unit: "USD/CNY",
        sub: bi("100 CNY ≈ 14.12 USD · EUR 7.6940", "100 CNY ≈ 14.12 USD · EUR 7.6940"),
      },
      ping: {
        title: "Ping Monitor · AliDNS",
        big: "14",
        unit: "ms",
        sub: bi("抖动 1ms · 丢包 0% · 链路正常", "Jitter 1ms · Loss 0% · Healthy"),
      },
      clock: {
        title: bi("世界时钟 · 悬浮浮层", "World Clock · Flyout"),
        big: formatZoneTime(8).str,
        unit: "UTC+8",
        sub: `${bi("东京", "TYO")} ${formatZoneTime(9).str.slice(0, 5)} · ${bi("伦敦", "LDN")} ${formatZoneTime(0).str.slice(0, 5)}`,
      },
    };

    const cur = flyoutMap[state.floatActive] || flyoutMap.gold;

    root.innerHTML = `
      <div class="float-capsule-wrap">
        <div class="float-capsule">
          <span class="tray-dot" style="margin-left:5px;margin-right:2px"></span>
          ${pills
            .map(
              (p) =>
                `<button class="float-pill ${state.floatActive === p.id ? "active" : ""}" data-float-id="${p.id}">${p.label}</button>`
            )
            .join("")}
        </div>
        <div class="float-flyout">
          <div class="pi-card dark-mode" style="padding:12px 14px">
            <div class="pi-kicker"><span>${cur.title}</span><span style="color:#34d399">● Live</span></div>
            <div class="pi-hero-row">
              <div><span class="pi-hero-num" style="font-size:24px">${cur.big}</span><span class="pi-hero-unit" style="color:#9d9a93">${cur.unit}</span></div>
            </div>
            <div class="pi-sub" style="margin-top:4px">${cur.sub}</div>
          </div>
        </div>
        <div style="font-size:11.5px;color:var(--caption)">${t("f6Hint")}</div>
      </div>`;

    root.querySelectorAll("[data-float-id]").forEach((b) => {
      b.addEventListener("click", () => {
        state.floatActive = b.dataset.floatId;
        renderFloatingBarWidget();
      });
    });
  }

  function applyI18n() {
    document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
    document.title = t("pageTitle");

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-html]").forEach((el) => {
      el.innerHTML = t(el.dataset.i18nHtml);
    });
    document.querySelectorAll("[data-i18n-alt]").forEach((el) => {
      el.alt = t(el.dataset.i18nAlt);
    });
    document.querySelectorAll("[data-i18n-aria]").forEach((el) => {
      el.setAttribute("aria-label", t(el.dataset.i18nAria));
    });

    document.querySelectorAll("[data-set-lang]").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.setLang === state.lang);
    });

    renderHeroStage();
    renderFxWidget();
    renderGoldDualWidget();
    renderBentoWidget();
    renderHudWidget();
    renderClockWidget();
    renderPingWidget();
    renderFloatingBarWidget();
  }

  function setupScrollSpy() {
    const links = [...document.querySelectorAll(".side-nav a[href^='#']")];
    const sections = links
      .map((a) => ({ a, el: document.querySelector(a.getAttribute("href")) }))
      .filter((x) => x.el);

    const update = () => {
      const y = window.scrollY + 140;
      let active = sections[0];
      for (const s of sections) {
        if (s.el.offsetTop <= y) active = s;
      }
      sections.forEach((s) => {
        if (s === active) s.a.setAttribute("aria-current", "true");
        else s.a.removeAttribute("aria-current");
      });
    };

    window.addEventListener("scroll", update, { passive: true });
    update();
  }

  function setupCopyBoxes() {
    document.querySelectorAll("[data-copy]").forEach((box) => {
      box.addEventListener("click", async () => {
        const text = box.dataset.copy;
        try {
          await navigator.clipboard.writeText(text);
        } catch {}
        box.classList.add("copied");
        const label = box.querySelector(".copy-lbl");
        if (label) label.textContent = t("copiedBtn");
        setTimeout(() => {
          box.classList.remove("copied");
          if (label) label.textContent = t("copyBtn");
        }, 1600);
      });
    });
  }

  function setupStageToggles() {
    document.querySelectorAll("[data-fx-mode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.fxMode = btn.dataset.fxMode;
        renderFxWidget();
      });
    });
    document.querySelectorAll("[data-gold-mode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.goldMode = btn.dataset.goldMode;
        renderGoldDualWidget();
      });
    });
    document.querySelectorAll("[data-gold-theme]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.goldTheme = btn.dataset.goldTheme;
        renderGoldDualWidget();
      });
    });
    document.querySelectorAll("[data-hud-mode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.hudMode = btn.dataset.hudMode;
        renderHudWidget();
      });
    });
    document.querySelectorAll("[data-clock-mode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.clockMode = btn.dataset.clockMode;
        renderClockWidget();
      });
    });
  }

  function setupClientShowcase() {
    const shots = [...document.querySelectorAll("[data-client-img]")];
    const lightbox = document.getElementById("client-lightbox");
    const lightboxImg = document.getElementById("client-lightbox-img");
    const fullLink = document.querySelector("[data-client-full]");
    if (!shots.length || !lightbox || !lightboxImg) return;

    const closeBtn = lightbox.querySelector("[data-client-close]");
    let lastFocus = null;

    const activeShot = () =>
      shots.find((img) => img.classList.contains("is-active")) || shots[0];

    const setTheme = (theme) => {
      shots.forEach((img) => {
        const on = img.dataset.clientImg === theme;
        img.classList.toggle("is-active", on);
        img.setAttribute("aria-hidden", String(!on));
      });
      document.querySelectorAll("[data-client-theme]").forEach((btn) => {
        const on = btn.dataset.clientTheme === theme;
        btn.classList.toggle("active", on);
        btn.setAttribute("aria-pressed", String(on));
      });
      const shot = activeShot();
      if (fullLink && shot) fullLink.setAttribute("href", shot.getAttribute("src"));
      if (!lightbox.hidden && shot) {
        lightboxImg.src = shot.getAttribute("src");
        lightboxImg.alt = shot.alt;
      }
    };

    const openLightbox = () => {
      const shot = activeShot();
      lightboxImg.src = shot.getAttribute("src");
      lightboxImg.alt = shot.alt;
      lastFocus = document.activeElement;
      lightbox.hidden = false;
      document.body.classList.add("client-lightbox-open");
      closeBtn?.focus();
    };

    const closeLightbox = () => {
      lightbox.hidden = true;
      document.body.classList.remove("client-lightbox-open");
      if (lastFocus && typeof lastFocus.focus === "function") lastFocus.focus();
    };

    document.querySelectorAll("[data-client-theme]").forEach((btn) => {
      btn.addEventListener("click", () => setTheme(btn.dataset.clientTheme));
    });
    document.querySelectorAll("[data-client-open]").forEach((el) => {
      el.addEventListener("click", openLightbox);
    });
    closeBtn?.addEventListener("click", closeLightbox);
    lightbox.addEventListener("click", (e) => {
      if (e.target === lightbox) closeLightbox();
    });
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && !lightbox.hidden) closeLightbox();
    });
  }

  async function hydrateGithubMeta() {
    try {
      const res = await fetch("https://api.github.com/repos/mcxen/ScriptBoard", {
        headers: { Accept: "application/vnd.github+json" },
      });
      if (!res.ok) return;
      const data = await res.json();
      if (typeof data.stargazers_count === "number") {
        const el = document.getElementById("gh-stars");
        if (el) el.textContent = String(data.stargazers_count);
      }
    } catch {}
  }

  document.addEventListener("DOMContentLoaded", () => {
    state.lang = detectLang();
    document.querySelectorAll("[data-set-lang]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.lang = btn.dataset.setLang;
        try {
          localStorage.setItem("sb_landing_lang", state.lang);
        } catch {}
        applyI18n();
      });
    });

    setupStageToggles();
    setupCopyBoxes();
    setupClientShowcase();
    applyI18n();
    setupScrollSpy();
    hydrateGithubMeta();

    // Live 1-second clock tick
    setInterval(() => {
      renderClockWidget();
      if (state.floatActive === "clock") {
        renderFloatingBarWidget();
      }
    }, 1000);
  });
})();
