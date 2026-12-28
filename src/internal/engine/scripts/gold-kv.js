// 门市与京东金融实时金价看板：
// - 京东金融实时积存金（浙商金 / 民生金，15s 自动轮询）
// - 金投网（api.jijinhao.com）6 大品牌实时门市足金价（周大福/周生生/老凤祥/金至尊/老庙/周六福）
// - 周大福官方（api2.ctfmall.com）足金饰品、投资金条、工艺金条与换购/回收价
// 支持首页卡片与菜单栏（Menubar）双能力。
// Language: meta({lang}) and render(ctx) both get lang ("zh", "en", "ja", "ru").
let LANG = "zh";
const setLang = (l) => {
  LANG = !l || l === "zh" ? "zh" : l === "ja" || l === "ru" ? l : "en";
};
const t = (zh, en, ja, ru) => (LANG === "zh" ? zh : LANG === "ja" ? (ja || en) : LANG === "ru" ? (ru || en) : en);

const JIJINHAO_BRANDS = [
  { code: "JO_42660", zh: "周大福", en: "Chow Tai Fook", ja: "周大福", ru: "Chow Tai Fook" },
  { code: "JO_42625", zh: "周生生", en: "Chow Sang Sang", ja: "周生生", ru: "Chow Sang Sang" },
  { code: "JO_42657", zh: "老凤祥", en: "Lao Feng Xiang", ja: "老鳳祥", ru: "Lao Feng Xiang" },
  { code: "JO_42632", zh: "金至尊", en: "3D-GOLD", ja: "3D-GOLD", ru: "3D-GOLD" },
  { code: "JO_42634", zh: "老庙黄金", en: "Lao Miao", ja: "老廟黄金", ru: "Lao Miao" },
  { code: "JO_42653", zh: "周六福", en: "Zhou Liu Fu", ja: "周六福", ru: "Zhou Liu Fu" },
];

export function meta(a) {
  setLang(a && a.lang);
  const codes = JIJINHAO_BRANDS.map((b) => b.code).join(",");
  return {
    name: t("门市金价", "Store gold", "店頭金価格", "Цены на золото"),
    description: t(
      "京东金融秒级实时金价、周大福官方牌价与金投网品牌门市金价",
      "JD Finance live gold, Chow Tai Fook official prices & brand store quotes",
      "JD Finance リアルタイム金価格・周大福公式価格・店頭ブランド相場",
      "Биржевое золото JD Finance, официальные цены CTF и ювелирные сети"
    ),
    version: "2.1.1",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "coins",
    menubar: true,
    dims: [
      {
        key: "kind",
        label: t("种类", "Kind", "種類", "Тип"),
        options: [
          { value: 0, label: t("金店", "Stores", "店頭", "Магазины") },
          { value: 1, label: t("周大福官方", "CTF Official", "周大福公式", "CTF Офиц.") },
          { value: 2, label: t("京东实时", "JD Live", "JDライブ", "JD Лайв") },
        ],
      },
    ],
    sources: {
      jd: {
        url: "https://ms.jr.jd.com/gw/generic/hj/h5/m/latestPrice",
        fallbacks: [
          "https://api.jdjygold.com/gw2/generic/jrm/h5/m/stdLatestPrice?productSku=1961543816",
        ],
      },
      jdms: {
        url: "https://api.jdjygold.com/gw2/generic/jrm/h5/m/stdLatestPrice?productSku=1961543816",
      },
      stores: {
        url: "https://api.jijinhao.com/quoteCenter/realTime.htm?codes=" + codes,
        headers: { Referer: "https://quote.cngold.org/" },
      },
      ctf: {
        url: "https://api2.ctfmall.com/gateway/ctfmall-common2-server/common/ctfTodayGoldPrice",
      },
    },
    live: { sources: ["jd", "jdms"], every: 15 },
  };
}

function num(x) {
  const n = typeof x === "number" ? x : parseFloat(x);
  return n === n && isFinite(n) ? n : 0;
}

function pad(n) {
  return (n < 10 ? "0" : "") + n;
}

function fmtHMS(ms, tz) {
  if (!ms || ms <= 0) return "";
  const d = new Date(ms + (tz || 0) * 1000);
  return pad(d.getUTCHours()) + ":" + pad(d.getUTCMinutes()) + ":" + pad(d.getUTCSeconds());
}

function parseJD(src) {
  if (!src || src.error) return null;
  const d = src.resultData && src.resultData.datas;
  if (!d) return null;
  const px = num(d.price);
  if (px <= 0) return null;
  return {
    price: px,
    yesterday: num(d.yesterdayPrice),
    amt: String(d.upAndDownAmt || ""),
    rate: String(d.upAndDownRate || ""),
    time: num(d.time),
    sku: String(d.productSku || ""),
  };
}

function parseJijinhao(src) {
  if (!src || src.error) return [];
  const out = [];
  for (let i = 0; i < JIJINHAO_BRANDS.length; i++) {
    const b = JIJINHAO_BRANDS[i];
    const row = src[b.code];
    if (!row) continue;
    const px = num(row.q1) || num(row.q63);
    if (px <= 0) continue;
    const chg = num(row.q70);
    out.push({
      name: t(b.zh, b.en, b.ja, b.ru),
      v: px,
      chg: chg,
      time: num(row.time),
    });
  }
  return out;
}

function parseCTF(src) {
  if (!src || src.error || !src.data) return null;
  const d = src.data;
  const jewelry = num(d.todayPriceHK);
  const bar = num(d.todayPriceTzjt);
  const craftBar = num(d.todayPriceHgjGong);
  const recycle = num(d.todayPriceHgjShi);
  if (jewelry <= 0 && bar <= 0 && recycle <= 0) return null;
  return {
    jewelry: jewelry,
    bar: bar,
    craftBar: craftBar,
    recycle: recycle,
    updated: String(d.todayDate || d.inputTime || ""),
  };
}

function parseLegacyGold(src) {
  if (!src || src.error) return { rows: [], spot: 0, date: "" };
  const list = src.stores || [];
  const rows = [];
  for (let i = 0; i < list.length; i++) {
    const it = list[i];
    if (!it) continue;
    const v = num(it.price);
    const name = String(it.brand || it.bank || it.type || "");
    if (v > 0 && name) rows.push({ name: name, v: v, chg: 0, time: 0 });
  }
  let spot = 0;
  const metals = src.metals || [];
  for (let i = 0; i < metals.length; i++) {
    const m = metals[i];
    if (m && (m.name === "今日金价" || m.name === "黄金价格")) {
      spot = num(m.sell_price || m.today_price);
      break;
    }
  }
  return { rows: rows, spot: spot, date: String(src.date || "") };
}

export function render(ctx) {
  setLang(ctx && ctx.lang);
  const tz = ctx.tzOffset || 0;
  const title = t("门市金价看板 · 元/克", "Store gold board · CNY/g", "店頭金価格 · 元/g", "Золото · CNY/г");

  const jd = parseJD(ctx.sources && ctx.sources.jd);
  const jdms = parseJD(ctx.sources && ctx.sources.jdms);
  const liveJD = jd || jdms;
  const ctf = parseCTF(ctx.sources && ctx.sources.ctf);
  let storeRows = parseJijinhao(ctx.sources && ctx.sources.stores);

  // If jijinhao failed but CTF official succeeded, still show CTF store price.
  if (storeRows.length === 0 && ctf && ctf.jewelry > 0) {
    storeRows = [{ name: t("周大福（官方）", "Chow Tai Fook", "周大福（公式）", "Chow Tai Fook"), v: ctf.jewelry, chg: 0, time: 0 }];
  }
  else if (storeRows.length === 0 && ctf && ctf.bar > 0) {
    storeRows = [{ name: t("周大福 · 金条", "CTF · Gold bar", "周大福 · 金条", "CTF · слитки"), v: ctf.bar, chg: 0, time: 0 }];
  }
  // Legacy mock compatibility (ctx.sources.gold).
  const legacy = parseLegacyGold(ctx.sources && ctx.sources.gold);
  if (storeRows.length === 0 && legacy.rows.length > 0) {
    storeRows = legacy.rows;
  }

  if (!liveJD && !ctf && storeRows.length === 0) {
    const why =
      (ctx.sources &&
        ((ctx.sources.stores && ctx.sources.stores.error) ||
          (ctx.sources.ctf && ctx.sources.ctf.error) ||
          (ctx.sources.jd && ctx.sources.jd.error))) ||
      t("无数据", "no data", "データなし", "нет данных");
    return {
      title: title,
      icon: "coins",
      big: "--",
      sub: t("未能取到金价：", "Could not fetch gold: ", "金価格を取得できませんでした：", "Не удалось получить цены: ") + String(why),
      lines: [t("需要网络才能取京东实时金价与门市报价", "Needs the network for JD live gold & store prices", "金価格の取得にはネットワークが必要です", "Для получения цен на золото нужна сеть")],
      menubar: {
        title: "¥--",
        tooltip: title + ": " + String(why),
        mono: true,
        click: "menu",
        icon: "dot",
        refreshSec: 15,
      },
      menu: [{ label: t("立即刷新", "Refresh now", "今すぐ更新", "Обновить"), action: "refresh" }],
      chart: null,
    };
  }

  const kindRaw = ctx.view && ctx.view.kind;
  const kind = kindRaw === undefined || kindRaw === null || kindRaw === "" ? 0 : Number(kindRaw) || 0;
  const spot = liveJD ? liveJD.price : legacy.spot;
  const kv = [];
  let kindName = t("金店", "Stores", "店頭", "Магазины");
  const unitSuffix = t(" 元/克", " CNY/g", " 元/g", " CNY/г");

  if (kind === 1) {
    kindName = t("周大福官方", "CTF Official", "周大福公式", "CTF Офиц.");
    if (ctf) {
      if (ctf.jewelry > 0) {
        kv.push({
          label: t("周大福 · 足金饰品", "CTF · Jewelry", "周大福 · 純金宝飾", "CTF · Ювелирное"),
          value: ctf.jewelry.toFixed(0) + unitSuffix,
          badge: spot > 0 ? "+" + Math.round(ctf.jewelry - spot) : "",
          color: "#F59E0B",
        });
      }
      if (ctf.bar > 0) {
        kv.push({
          label: t("周大福 · 投资金条", "CTF · Gold Bar", "周大福 · 投資用金塊", "CTF · Слитки"),
          value: ctf.bar.toFixed(0) + unitSuffix,
          badge: spot > 0 ? "+" + Math.round(ctf.bar - spot) : "",
          color: "#D97706",
        });
      }
      if (ctf.craftBar > 0) {
        kv.push({
          label: t("周大福 · 工艺金条", "CTF · Craft Bar", "周大福 · 工芸金塊", "CTF · Сувенирное"),
          value: ctf.craftBar.toFixed(0) + unitSuffix,
          badge: spot > 0 ? "+" + Math.round(ctf.craftBar - spot) : "",
          color: "#B45309",
        });
      }
      if (ctf.recycle > 0) {
        kv.push({
          label: t("周大福 · 换购/回收", "CTF · Trade-in", "周大福 · 買取/下取り", "CTF · Выкуп"),
          value: ctf.recycle.toFixed(0) + unitSuffix,
          badge: spot > 0 ? (ctf.recycle - spot >= 0 ? "+" : "") + Math.round(ctf.recycle - spot) : "",
          color: "#2A7B62",
        });
      }
    }
  } else if (kind === 2) {
    kindName = t("京东实时", "JD Live", "JDライブ", "JD Лайв");
    if (jd) {
      kv.push({
        label: t("京东金融 · 浙商金", "JD · Zheshang", "JD · 浙商金", "JD · Чжэшан"),
        value: jd.price.toFixed(2) + unitSuffix,
        badge: jd.rate || jd.amt,
        color: jd.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    if (jdms && (!jd || jdms.sku !== jd.sku)) {
      kv.push({
        label: t("京东金融 · 民生金", "JD · Minsheng", "JD · 民生金", "JD · Миньшэн"),
        value: jdms.price.toFixed(2) + unitSuffix,
        badge: jdms.rate || jdms.amt,
        color: jdms.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    if (liveJD && liveJD.yesterday > 0) {
      kv.push({
        label: t("昨日收盘参考", "Prev close", "前日終値", "Пред. закр."),
        value: liveJD.yesterday.toFixed(2) + unitSuffix,
        badge: liveJD.amt,
        color: "#6B7280",
      });
    }
    if (ctf && ctf.jewelry > 0) {
      kv.push({
        label: t("周大福官方饰金", "CTF Official", "周大福公式", "CTF Офиц."),
        value: ctf.jewelry.toFixed(0) + unitSuffix,
        badge: spot > 0 ? "+" + Math.round(ctf.jewelry - spot) : "",
        color: "#F59E0B",
      });
    }
  } else {
    // kind === 0: JD live real-time prices + Jijinhao brand stores.
    if (jd) {
      kv.push({
        label: t("京东金融 · 浙商金", "JD · Zheshang", "JD · 浙商金", "JD · Чжэшан"),
        value: jd.price.toFixed(2) + unitSuffix,
        badge: jd.rate || jd.amt,
        color: jd.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    if (jdms && (!jd || jdms.sku !== jd.sku)) {
      kv.push({
        label: t("京东金融 · 民生金", "JD · Minsheng", "JD · 民生金", "JD · Миньшэн"),
        value: jdms.price.toFixed(2) + unitSuffix,
        badge: jdms.rate || jdms.amt,
        color: jdms.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    const remain = Math.max(0, 8 - kv.length);
    for (let i = 0; i < storeRows.length && i < remain; i++) {
      const r = storeRows[i];
      let badge = "";
      if (r.chg !== 0) {
        badge = (r.chg > 0 ? "+" : "") + Math.round(r.chg);
      } else if (spot > 0) {
        const diff = r.v - spot;
        badge = (diff >= 0 ? "+" : "") + Math.round(diff);
      }
      kv.push({
        label: r.name,
        value: r.v.toFixed(0) + unitSuffix,
        badge: badge,
        color: "#F59E0B",
      });
    }
  }

  if (kv.length === 0) {
    return {
      title: title,
      icon: "coins",
      big: "--",
      sub: t("当前视图暂无报价", "No prices in this view", "この表示には価格がありません", "Нет котировок"),
      lines: [],
      chart: null,
    };
  }

  const lines = [];
  if (liveJD && liveJD.time > 0) {
    lines.push(t("京东实时 · ", "JD live · ", "JDライブ · ", "JD Лайв · ") + fmtHMS(liveJD.time, tz));
  }
  if (ctf && ctf.updated) {
    lines.push(t("周大福官方 · ", "CTF official · ", "周大福公式 · ", "CTF Офиц. · ") + ctf.updated);
  } else if (legacy.date) {
    lines.push(legacy.date + " · " + kindName);
  }

  const stats = [];
  if (liveJD) {
    const isDown = liveJD.amt.indexOf("-") === 0 || liveJD.rate.indexOf("-") === 0;
    stats.push({ label: t("京东实时", "JD Live", "JDライブ", "JD Лайв"), value: liveJD.price.toFixed(2) });
    if (liveJD.rate || liveJD.amt) {
      stats.push({
        label: t("今日涨跌", "Today", "本日比", "Сегодня"),
        value: liveJD.rate || liveJD.amt,
        tone: isDown ? "down" : "up",
      });
    }
  }
  if (ctf && ctf.jewelry > 0) {
    stats.push({ label: t("周大福饰金", "CTF Jewelry", "周大福宝飾", "CTF Ювел."), value: ctf.jewelry.toFixed(0) });
  }
  if (ctf && ctf.bar > 0) {
    stats.push({ label: t("周大福金条", "CTF Bar", "周大福金塊", "CTF Слиток"), value: ctf.bar.toFixed(0) });
  }

  let bigNum = liveJD ? liveJD.price : storeRows.length > 0 ? storeRows[0].v : 0;
  if (!bigNum && ctf) {
    bigNum = ctf.jewelry || ctf.bar || ctf.craftBar || ctf.recycle || 0;
  }
  const bigStr = bigNum.toFixed(2);
  const subStr = liveJD
    ? t("京东金融实时", "JD Finance live", "JD Finance ライブ", "JD Finance лайв") +
      (liveJD.rate ? " · " + liveJD.rate : "") +
      (liveJD.amt ? " (" + liveJD.amt + ")" : "")
    : (storeRows.length > 0 ? storeRows[0].name : t("周大福官方", "CTF Official", "周大福公式", "CTF Офиц.")) + " · " + kindName;

  const trayVal = liveJD ? liveJD.price.toFixed(2) : spot > 0 ? spot.toFixed(0) : bigNum.toFixed(0);
  const menu = [];
  if (jd) {
    menu.push({ label: t("京东浙商  ¥", "JD Zheshang  ¥", "JD 浙商  ¥", "JD Чжэшан  ¥") + jd.price.toFixed(2) + (jd.rate ? "  " + jd.rate : "") });
  }
  if (jdms && (!jd || jdms.sku !== jd.sku)) {
    menu.push({ label: t("京东民生  ¥", "JD Minsheng  ¥", "JD 民生  ¥", "JD Миньшэн  ¥") + jdms.price.toFixed(2) + (jdms.rate ? "  " + jdms.rate : "") });
  }
  if (ctf && ctf.jewelry > 0) {
    menu.push({ label: t("周大福饰金  ¥", "CTF Jewelry  ¥", "周大福宝飾  ¥", "CTF Ювел.  ¥") + ctf.jewelry.toFixed(0) + (ctf.bar > 0 ? t(" · 金条 ¥", " · Bar ¥", " · 金塊 ¥", " · Слиток ¥") + ctf.bar.toFixed(0) : "") });
  }
  for (let i = 0; i < storeRows.length && i < 3; i++) {
    menu.push({ label: storeRows[i].name + "  " + storeRows[i].v.toFixed(0) + unitSuffix });
  }
  menu.push(
    { separator: true },
    { label: t("复制金价", "Copy gold price", "金価格をコピー", "Копировать цену"), action: "copy_headline" },
    { label: t("立即刷新", "Refresh now", "今すぐ更新", "Обновить"), action: "refresh" }
  );

  const actions = [
    { id: "g-stores", label: t("金店", "Stores", "店頭", "Магазины"), style: kind === 0 ? "primary" : "", action: "set_view:kind=0" },
    { id: "g-ctf", label: t("周大福官方", "CTF", "周大福", "CTF"), style: kind === 1 ? "primary" : "", action: "set_view:kind=1" },
    { id: "g-jd", label: t("京东实时", "JD Live", "JDライブ", "JD Лайв"), style: kind === 2 ? "primary" : "", action: "set_view:kind=2" },
    { id: "g-copy", label: t("复制", "Copy", "コピー", "Копир."), icon: "copy", action: "copy:¥" + bigStr },
  ];

  return {
    title: title,
    icon: "coins",
    big: bigStr,
    sub: subStr,
    lines: lines,
    stats: stats,
    menubar: {
      title: "¥" + trayVal,
      tooltip: title + " · " + subStr,
      mono: true,
      click: "menu",
      icon: "dot",
      refreshSec: 15,
    },
    menu: menu,
    actions: actions,
    chart: { type: "kv", kv: kv },
    layout: { legend: "hide" },
  };
}
