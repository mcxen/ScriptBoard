// 必应壁纸：必应每日图片，两页共 16 张（去重），来自 bing.com（无需 key）。
// 图片在卡片里轮播，每张都会缓存到本机并保留历史；每张可以打开来源页或复制链接。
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
    name: t("必应壁纸", "Bing wallpapers", "Bing 壁紙", "Обои Bing"),
    description: t(
      "必应每日图片，可以翻看、收集和打开来源",
      "Bing's daily pictures: browse, keep, open the source",
      "Bing の日替わり画像を閲覧・保存・ソース表示",
      "Ежедневные обои Bing: просмотр, сохранение и источник"
    ),
    version: "1.2.1",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "sparkles",
    sources: {
      // Two pages of eight: the archive's idx is the first picture of each page.
      bing: {
        url: "https://www.bing.com/HPImageArchive.aspx?format=js&n=8&pid=hp&uhd=1&uhdwidth=3840&uhdheight=2160&mkt=zh-CN",
        paging: { param: "idx", start: 0, step: 8, pages: 2, items: "images" },
      },
    },
  };
}

// The picture's id, from its address: the OHR name, or its date.
function idOf(i) {
  const m = /OHR\.([^_&./]+)/i.exec(String(i.urlbase || i.url || ""));
  return m ? m[1] : String(i.startdate || i.url || "");
}

// The copyright text without its credit in brackets: "Hill (© Someone)" is "Hill".
function titleOf(i) {
  const c = String(i.copyright || "").trim();
  return c.replace(/\s*\([^()]*(?:©|\bc\b)[^()]*\)\s*$/i, "").trim() || idOf(i);
}

// A date in the archive's form, 20261119, as 2026-11-19.
function dateOf(i) {
  const d = String(i.startdate || "");
  return d.length === 8 ? d.slice(0, 4) + "-" + d.slice(4, 6) + "-" + d.slice(6, 8) : d;
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const title = t("必应壁纸", "Bing wallpapers", "Bing 壁紙", "Обои Bing");
  const src = ctx.sources.bing;
  if (!src || src.error || !Array.isArray(src)) {
    const why = src && src.error ? String(src.error) : t("无数据", "no data", "データなし", "нет данных");
    return {
      title: title,
      icon: "sparkles",
      big: "--",
      sub: t("未能取到图片：", "Could not fetch pictures: ", "画像を取得できませんでした：", "Не удалось загрузить фото: ") + why,
      lines: [],
      chart: null,
      images: [],
    };
  }
  const seen = {};
  const images = [];
  for (const i of src) {
    const id = idOf(i);
    if (!id || seen[id] || !i.urlbase) continue;
    seen[id] = true;
    const page = i.copyrightlink ? "https://www.bing.com" + i.copyrightlink : "";
    images.push({
      url: "https://www.bing.com" + i.urlbase + "_1920x1080.jpg",
      caption: [dateOf(i), titleOf(i)].filter((x) => x).join(" · "),
      source: page,
    });
  }
  const total = images.length;
  const idx = total > 0 ? (((ctx.page || 0) % total) + total) % total : 0;
  const cur = total > 0 ? images[idx] : null;
  const actions = [];
  if (cur) {
    actions.push({ id: "save", label: t("保存", "Save", "保存", "Сохранить"), icon: "download", action: "save_image" });
    if (ctx.platform && ctx.platform.kind === "mobile") {
      actions.push({ id: "share", label: t("分享", "Share", "共有", "Поделиться"), action: "share_image" });
    }
    if (cur.source) {
      actions.push({ id: "source", label: t("打开来源", "Open source", "ソースを開く", "Источник"), icon: "globe", action: "open_url:" + cur.source });
    }
    actions.push({ id: "copy", label: t("复制链接", "Copy link", "リンクをコピー", "Копировать ссылку"), icon: "copy", action: "copy:" + cur.url });
  }
  return {
    title: title,
    icon: "sparkles",
    big: String(total),
    sub: t("每日一图 · 拖拽或点击翻看", "Daily pictures · swipe or click to browse", "今日の1枚 · スワイプまたはクリックで切り替え", "Фото дня · листайте или нажимайте"),
    lines: [],
    chart: null,
    images: images,
    pager: total > 0 ? {
      key: "images",
      total: total,
      index: idx,
      label: cur.caption,
      showProgress: true,
      drag: true,
      wrap: true,
    } : null,
    actions: actions,
  };
}
