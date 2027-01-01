(() => {
  const find = (selector) => document.querySelector(selector);
  const all = (selector) => document.querySelectorAll(selector);
  const market = "https://b.xpai.uk/ScriptBoard-Market/";
  const params = new URLSearchParams(location.search);
  const categories = {
    all: ["全部", "All"],
    reading: ["阅读与影音", "Media"],
    network: ["网络", "Network"],
    life: ["日常", "Everyday"],
    dev: ["开发与用量", "Dev tools"],
    finance: ["行情", "Markets"],
  };
  const curated = [
    ["v2ex-reader", "reading", "V2EX 阅读器", "V2EX Reader", "在菜单栏选帖，展开三栏阅读正文和回复。", "Pick a topic in the menu bar and read the full discussion."],
    ["ip-dashboard", "network", "IP 与网络看板", "IP Dashboard", "查看出口 IP、六站点延迟和分流情况。", "See your exit IP, routing and latency across six sites."],
    ["weather-pastel-cards", "life", "晴彩天气", "Pastel Weather", "从逐小时温度切换到未来七天的预报。", "Check hourly conditions and the seven-day forecast."],
    ["world-clock-map", "life", "世界时钟地图", "World Clock Map", "点选城市，对照当地时间和全球昼夜分界线。", "Pick a city to see local time and daylight on the map."],
    ["coolapk-reader", "reading", "酷安阅读器", "CoolAPK Reader", "浏览快讯、图文和回复，支持网页登录或自己的站点 Cookie。", "Read news, posts and replies with optional web or cookie sign-in."],
    ["magpie-quotas", "dev", "Magpie 额度", "Magpie Quotas", "查看 AI 订阅余量、并发和七日使用趋势。", "Track AI quotas, concurrency and weekly usage."],
    ["bing-wallpapers", "reading", "必应每日壁纸", "Bing Wallpapers", "翻阅每日风景，查看拍摄地点与摄影署名。", "Browse daily photos, locations and credits."],
    ["sb-ping-bar", "network", "Ping 延迟监控", "Ping Monitor", "在菜单栏查看往返延迟、抖动和丢包。", "Monitor latency, jitter and packet loss from your menu bar."],
    ["fx-rates", "finance", "实时汇率", "Exchange Rates", "查看十种货币与人民币的双向汇率和走势。", "Compare ten currencies against CNY over time."],
    ["agy-resets", "dev", "AgyResets", "AgyResets", "用热力图查看 Antigravity 的公开额度重置公告。", "Explore public Antigravity quota resets on a heatmap."],
    ["anime-trending", "reading", "动漫热度榜", "Anime Trending", "查看 AniList 当季榜单和下一集播出时间。", "Browse seasonal AniList rankings and upcoming episodes."],
    ["douban-daily-poster", "reading", "豆瓣每日海报", "Douban Daily Poster", "从三套片单中选片，展开查看剧情和演职员。", "Explore film picks, synopses and credits from Douban."],
    ["wifi-permit", "network", "Wi-Fi 通行证", "Wi-Fi Permit", "把本机 Wi-Fi 连接信息排成一张通行证。", "See local Wi-Fi details on a travel-style pass."],
    ["open-slum", "network", "Open SLUM 监控", "Open SLUM Monitor", "查看公开站点状态，关注分组和恢复提醒。", "Follow public site status, groups and recovery alerts."],
    ["aqi-neon", "life", "空气质量", "Air Quality", "查看所在城市的 AQI、PM2.5 和 PM10。", "Check local AQI, PM2.5 and PM10 levels."],
    ["crypto-spot", "finance", "加密货币行情", "Crypto Spot", "查看现货价格、24 小时变化与日 K 线。", "Follow spot prices, daily changes and candles."],
    ["gold-kv", "finance", "黄金实时看板", "Gold Prices", "对比积存金和六家品牌的金价。", "Compare gold quotes and retail prices from six brands."],
    ["world-clock", "life", "世界时钟", "World Clock", "在多时区列表、指针表盘和数字时钟间切换。", "Switch between world, analog and digital clocks."],
    ["year-countdown", "life", "年度与节日倒计时", "Year Countdown", "查看年度进度和下一个周末的倒计时。", "Track the year’s progress and count down to the weekend."],
    ["makeup-mirror", "life", "化妆镜", "Makeup Mirror", "从 macOS 菜单栏打开本机相机，平移或缩放。", "Open a local camera mirror from the macOS menu bar."],
    ["sb-weather-bar", "life", "天气状态栏", "Menu Bar Weather", "快速查看当前天气、12 小时趋势和六日温度。", "See current conditions, hourly trends and six days of temperatures."],
    ["anime-airing", "reading", "动漫放送日历", "Anime Airing Calendar", "查看下一集的播出倒计时与更新日历。", "See the next episode countdown and airing calendar."],
    ["edge-health-glass", "network", "节点健康监控", "Edge Health", "用内置示例数据预览节点状态和延迟布局。", "Preview a network status layout with sample data."],
    ["magpie-quotas-card", "dev", "Magpie 额度卡片", "Magpie Quota Card", "搜索账号明细，查看额度进度和网关状态。", "Search accounts and check quotas and gateway health."],
    ["agy-resets-card", "dev", "AgyResets 卡片", "AgyResets Card", "筛选额度重置时间线，查看 26 周热力图。", "Search reset history and view a 26-week heatmap."],
  ];

  const local = curated.map(([id, category, zh, en, summary, description]) => ({
    id, category, names: [zh, en], copy: [summary, description],
    views: {
      "wifi-permit": ["panel"], "makeup-mirror": ["panel", "detail"],
      "bing-wallpapers": ["card", "detail"],
    }[id] || ["card", "panel", "detail"],
    images: [`./assets/widgets/${id}.webp`, `./assets/widgets/${id}-dark.webp`],
  }));
  let widgets = local;
  let language = 0;
  const text = (zh, en) => language ? en : zh;
  const t = (key) => window.SB_I18N[text("zh", "en")][key];
  const valid = (key, list, fallback) => list.includes(params.get(key)) ? params.get(key) : fallback;
  let category = valid("category", Object.keys(categories), "all");
  let expanded = params.get("all") === "1";
  const input = find("#search");
  input.value = params.get("q") || "";

  function saveFilters(widgetId) {
    const url = new URL(location.href);
    const options = { category: category !== "all" && category, q: input.value.trim(),
      all: expanded && "1",
      widget: widgetId };
    for (const [key, value] of Object.entries(options)) {
      if (value) url.searchParams.set(key, value);
      else url.searchParams.delete(key);
    }
    if (widgetId) url.hash = "community";
    if (url.href !== location.href) history.replaceState(null, "", url);
  }

  const artwork = {
    "world-clock-map": "tokyo", "weather-pastel-cards": "weatherwide",
    "coolapk-reader": "cool",
  };
  const demos = {
    "v2ex-reader": "reader", "ip-dashboard": "ip", "fx-rates": "fx",
    "gold-kv": "gold", "world-clock": "clock", "sb-ping-bar": "clock",
  };
  function scenes(id) {
    const previews = {
      "v2ex-reader": [["card", t("card")], ["panel", t("panel")], ["read0", t("detail")], ["read1", text("切换主题", "Next topic")]],
      "ip-dashboard": [["ip-masked", text("隐藏 IP", "Masked IP")]],
      "world-clock-map": [["tokyo", text("城市面板", "City panel")], ["map", text("昼夜地图", "Daylight map")]],
      "weather-pastel-cards": [["weatherwide", text("七日预报", "Weekly forecast")]],
      "coolapk-reader": [["cool", text("帖子列表", "Post list")]],
    };
    return previews[id] || [];
  }
  function preview(image, widget, source) {
    image.alt = widget.names[language];
    const holder = image.parentElement;
    const missing = () => {
      image.removeAttribute("src");
      image.hidden = true;
      holder.dataset.empty = t("noPreview");
      holder.removeAttribute("href");
    };
    if (!source) return missing();
    delete holder.dataset.empty;
    image.hidden = false;
    image.onerror = missing;
    if (holder.matches("a")) holder.href = source;
    image.src = source;
  }

  const dialog = find("#widget-info");
  let requested = params.get("widget");
  dialog.onclose = () => saveFilters();
  function openRequestedWidget() {
    if (!requested) return;
    const widget = widgets.find(item => item.id === requested);
    if (widget) showWidget(widget);
  }
  function showWidget(widget) {
    requested = null;
    saveFilters(widget.id);
    const gallery = dialog.querySelector(".preview-scenes");
    const buttons = [...dialog.querySelectorAll("[data-mode]")];
    const sources = [...widget.images];
    gallery.replaceChildren();
    for (const [name, label] of scenes(widget.id)) {
      const button = document.createElement("button");
      button.className = "seg-btn";
      button.textContent = label;
      gallery.append(button);
      buttons.push(button);
      sources.push(`./assets/widgets/demo-${name}.webp`);
    }
    gallery.hidden = !gallery.childElementCount;
    dialog.querySelector(".preview-modes").hidden = !widget.images.some(Boolean);
    const select = index => {
      preview(dialog.querySelector("img"), widget, sources[index]);
      buttons.forEach((button, position) => {
        button.classList.toggle("active", index === position);
        button.setAttribute("aria-pressed", String(index === position));
      });
    };
    buttons.forEach((button, index) => {
      button.hidden = !sources[index];
      button.onclick = () => select(index);
    });
    select(sources.findIndex(Boolean));
    find("#widget-title").textContent = widget.names[language];
    dialog.querySelector(".description").textContent = widget.copy[language];
    const outlets = dialog.querySelector(".outlets");
    outlets.hidden = !widget.views.length || widget.id === "v2ex-reader";
    outlets.textContent = widget.views.map(t).join(text("、", ", "));
    const demo = dialog.querySelector(".try-demo");
    demo.hidden = !Object.hasOwn(demos, widget.id);
    demo.textContent = t("tryDemo") + " ↓";
    demo.onclick = () => {
      dialog.close();
      const target = find(`#demo-${demos[widget.id]}`);
      location.hash = target.id;
      target.querySelector("button")?.focus({ preventScroll: true });
      target.scrollIntoView();
    };
    find("#install").href = `${market}w/${widget.id}/${text("", "en.html")}`;
    dialog.showModal();
    dialog.scrollTop = 0;
  }

  function renderGrid() {
    const phrase = input.value.toLowerCase().trim();
    const matches = widgets.filter(widget =>
      (category === "all" || category === widget.category) &&
      [widget.id, ...widget.names, ...widget.copy].join(" ").toLowerCase().includes(phrase));
    const list = find("#catalog");
    const limit = category === "all" && !phrase ? 6 : matches.length;
    const items = expanded ? matches : matches.slice(0, limit);
    const cards = items.map(widget => {
      const button = document.createElement("button");
      button.className = "widget";
      button.dataset.widget = widget.id;
      button.dataset.category = widget.category;
      button.innerHTML = `<span class="thumb"><img loading="lazy" decoding="async" alt=""></span>
        <span class="widget-title"><strong></strong><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14m-6-6 6 6-6 6"/></svg></span>
        <span class="widget-description"></span>`;
      const photo = button.querySelector("img");
      const art = widget.id === "v2ex-reader" && language ? "read0" : artwork[widget.id];
      const dark = ["ip-dashboard", "magpie-quotas"].includes(widget.id);
      preview(photo, widget, art ? `./assets/widgets/demo-${art}.webp` : (widget.images[Number(dark)] || widget.images[0] || widget.images[1]));
      photo.alt = "";
      button.querySelector("strong").textContent = widget.names[language];
      button.querySelector(".widget-description").textContent = widget.copy[language];
      button.onclick = () => showWidget(widget);
      return button;
    });
    list.replaceChildren(...cards);
    find("#total").textContent = matches.length;
    find("#no-results").hidden = !!matches.length;
    const more = find("#more");
    more.hidden = limit >= matches.length;
    more.setAttribute("aria-expanded", String(expanded));
    more.textContent = expanded ? text("收起组件", "Show less") : text(`查看全部 ${matches.length} 个组件`, `Show all ${matches.length} widgets`);
    all("[data-filter]").forEach(button => {
      const selected = button.dataset.filter === category;
      button.setAttribute("aria-pressed", String(selected));
      button.classList.toggle("active", selected);
    });
  }

  async function refreshCatalog() {
    if (!location.protocol.startsWith("http")) return;
    try {
      const response = await fetch("/api/market/index");
      if (!response.ok) return;
      const data = await response.json();
      if (!Array.isArray(data.widgets)) return;
      const current = new Map();
      for (const entry of data.widgets) {
        if (!entry || typeof entry.id !== "string" || !/^[a-z0-9][a-z0-9-]{1,47}$/.test(entry.id)) continue;
        const saved = local.find(widget => widget.id === entry.id);
        const images = [entry.preview, entry.preview_dark].map(file =>
          /^preview(?:-dark)?\.(?:png|jpe?g|webp)$/.test(file) ? `/api/market/widgets/${entry.id}/${file}` : "");
        if (!saved && typeof entry.name !== "string") continue;
        const description = typeof entry.description === "string" ? entry.description : "";
        const widget = saved || {
          id: entry.id, names: [entry.name, entry.name], copy: [description, description], images,
          category: Object.hasOwn(categories, entry.category) ? entry.category : "life",
          views: [],
        };
        const windows = entry.presentation?.windows;
        if (Array.isArray(windows)) {
          widget.views = ["card", "panel", "detail"].filter(view => windows.includes(view === "card" ? "home" : view));
        }
        current.set(entry.id, widget);
      }
      if (current.size && (current.size !== widgets.length || widgets.some(widget => !current.has(widget.id)))) {
        widgets = [
          ...local.filter(widget => current.has(widget.id)),
          ...[...current.values()].filter(widget => !local.includes(widget)),
        ];
        renderGrid();
        openRequestedWidget();
      }
    } catch {
      return;
    }
  }

  function updateCatalog() {
    input.placeholder = t("search");
    find("#market-link").href = market + text("", "en.html");
    const buttons = Object.entries(categories).map(([key, names]) => {
      const button = document.createElement("button");
      button.textContent = names[language];
      button.className = "seg-btn";
      button.dataset.filter = key;
      button.onclick = () => {
        category = key;
        expanded = false;
        saveFilters();
        renderGrid();
      };
      return button;
    });
    find(".filters").replaceChildren(...buttons);
    renderGrid();
  }

  input.oninput = () => {
    expanded = false;
    saveFilters();
    renderGrid();
  };
  find("#reset").onclick = () => {
    category = "all";
    input.value = "";
    input.oninput();
    input.focus();
  };
  find("#more").onclick = () => {
    expanded = !expanded;
    saveFilters();
    renderGrid();
    if (!expanded) find("#community").scrollIntoView();
  };

  const film = find("#film");
  const video = film.querySelector("video");
  find("#watch").onclick = () => {
    film.showModal();
    video.play().catch(() => {});
  };
  film.onclose = () => video.pause();
  for (const modal of [film, dialog]) {
    modal.querySelector(".close").onclick = () => modal.close();
    modal.addEventListener("click", event => {
      const bounds = modal.getBoundingClientRect();
      if (event.target === modal && (event.clientX < bounds.left || event.clientX > bounds.right ||
          event.clientY < bounds.top || event.clientY > bounds.bottom)) modal.close();
    });
  }

  let topic = 0;
  function reader() {
    const stories = [
      [text("一张可以换页的城市漫步地图", "A pocket atlas for city walks"), "paperwalk",
        text("我开始绕远路回家。每晚到家，凭记忆画一条街。", "I started walking home the long way. Each night I drew one street from memory."),
        text("六张对折的纸，一张蓝色封面，一根线。右页画路线，左页留给当天的一句话。", "Six folded sheets, a blue cover and a single thread. The route goes on the right. The left page holds one line about the day."),
        text("内页能调换顺序吗？", "Can you swap the pages around?"),
        text("可以，我把每条街的编号写在了纸边。", "Yes. Each street has a number along the edge.")],
      [text("把计时器做成了一圈光", "A timer made of light"), "tideline",
        text("我想做一只完全安静的桌面计时器。", "I wanted a desk timer that never made a sound."),
        text("一圈细细的光在二十分钟内慢慢变暗。光熄灭的时候，我就起身活动。", "A thin ring of light fades over twenty minutes. When it goes dark, I get up and stretch."),
        text("白天也能看清吗？", "Does it work in daylight?"),
        text("亮度会跟着房间的光线调整。", "The light adjusts to the room.")],
    ];
    const [title, author, intro, body, reply, answer] = stories[topic];
    const root = find("#reader-preview");
    root.innerHTML = `<div class="threads"><strong>V2EX</strong>
      ${stories.map(([headline, user], index) => `<button data-topic="${index}" aria-pressed="${topic === index}">${headline}<small>${user}</small></button>`).join("")}
      </div><article aria-live="polite"><h3>${title}</h3><small>${author}</small><p>${intro}</p><p>${body}</p>
      <h4>${text("回复", "Replies")}</h4><p><b>reedlake</b> ${reply}</p><p><b>${author}</b> ${answer}</p></article>`;
    all("[data-topic]").forEach(button => button.onclick = () => {
      topic = Number(button.dataset.topic);
      reader();
      find(`[data-topic="${topic}"]`).focus({ preventScroll: true });
    });
  }

  window.renderCommunity = lang => {
    language = Number(lang === "en");
    updateCatalog();
    reader();
    openRequestedWidget();
  };
  window.addEventListener("DOMContentLoaded", refreshCatalog);
})();
