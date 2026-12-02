// 门市与京东金融实时金价看板：融合京东金融秒级实时金价（浙商/民生积存金，15s 自动刷新）
// 与品牌金店、银行金条、黄金回收挂牌价（tmini / 上金所容灾），支持首页卡片与菜单栏双能力。
// Language: meta({lang}) and render(ctx) both get lang ("zh" or "en").
let EN = false;
const t = (zh, en) => (EN ? en : zh);

export function meta(a) {
  EN = !!a && a.lang === "en";
  return {
    name: t("门市金价", "Store gold"),
    description: t(
      "京东金融秒级实时金价与品牌金店、银行金条、回收当日报价",
      "JD Finance live gold spot with store, bank bar and recycle gold prices"
    ),
    version: "2.0.0",
    platforms: ["desktop", "mobile"],
    needs: ["network"],
    icon: "coins",
    menubar: true,
    dims: [
      {
        key: "kind",
        label: t("种类", "Kind"),
        options: [
          { value: 0, label: t("金店", "Stores") },
          { value: 1, label: t("银行金条", "Bank bars") },
          { value: 2, label: t("回收", "Recycle") },
          { value: 3, label: t("京东实时", "JD Live") },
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
      gold: {
        url: "https://tmini.net/api/gold-price?type=json",
        fallbacks: [
          "https://push2.eastmoney.com/api/qt/clist/get?pn=1&pz=30&po=1&np=1&fltt=2&invt=2&fid=f3&fs=m:118&fields=f2,f3,f4,f12,f14,f15,f16,f17,f18",
        ],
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

function rowsOf(list) {
  const out = [];
  if (!list || !list.length) return out;
  for (let i = 0; i < list.length; i++) {
    const it = list[i];
    if (!it) continue;
    const v = num(it.price);
    if (v <= 0) continue;
    const name = String(it.brand || it.bank || it.type || "");
    if (!name) continue;
    out.push({ name: name, v: v });
  }
  return out;
}

const SGE_NAMES = {
  AU9999: ["黄金9999", "Au99.99"],
  AUTD: ["黄金T+D", "Au(T+D)"],
  mAUTD: ["Mini黄金T+D", "mAu(T+D)"],
  AU100: ["黄金100g", "Au100g"],
  iAu999: ["国际版9999", "iAu99.99"],
  SHAU: ["上海金", "SHAU"],
};

function sgeRowsOf(src) {
  const list = src && src.data && src.data.diff;
  const out = [];
  if (!list || !list.length) return out;
  for (let i = 0; i < list.length; i++) {
    const it = list[i];
    if (!it) continue;
    const code = String(it.f12 || "");
    const names = SGE_NAMES[code];
    if (!names) continue;
    const v = num(it.f2) || num(it.f18);
    if (v <= 100 || v >= 5000) continue;
    out.push({ code: code, name: t(names[0], names[1]), v: v });
  }
  out.sort((a, b) => (a.code === "AU9999" ? -1 : b.code === "AU9999" ? 1 : b.v - a.v));
  return out;
}

function spotCNY(metals) {
  if (!metals || !metals.length) return 0;
  for (let i = 0; i < metals.length; i++) {
    const m = metals[i];
    if (!m || !m.unit || String(m.unit).indexOf("元") < 0) continue;
    if (m.name === "今日金价" || m.name === "黄金价格") return num(m.sell_price || m.today_price);
  }
  return 0;
}

export function render(ctx) {
  EN = ctx.lang === "en";
  const tz = ctx.tzOffset || 0;
  const title = t("门市金价看板 · 元/克", "Store gold board · CNY/g");
  const jd = parseJD(ctx.sources && ctx.sources.jd);
  const jdms = parseJD(ctx.sources && ctx.sources.jdms);
  const src = ctx.sources && ctx.sources.gold;
  const hasGoldSrc = !!(src && !src.error);

  if (!jd && !jdms && !hasGoldSrc) {
    const why = (src && src.error) || (ctx.sources && ctx.sources.jd && ctx.sources.jd.error) || t("无数据", "no data");
    return {
      title: title,
      icon: "coins",
      big: "--",
      sub: t("未能取到金价：", "Could not fetch gold: ") + String(why),
      lines: [t("需要网络才能取京东实时金价与门市报价", "Needs the network for JD live gold & store prices")],
      menubar: {
        title: "¥--",
        tooltip: title + ": " + String(why),
        mono: true,
        click: "panel",
        icon: "dot",
        refreshSec: 15,
      },
      menu: [{ label: t("立即刷新", "Refresh now"), action: "refresh" }],
      chart: null,
    };
  }

  const kind = (ctx.view && ctx.view.kind) || 0;
  const tminiSpot = hasGoldSrc ? spotCNY(src.metals) : 0;
  const liveJD = jd || jdms;
  const spot = liveJD ? liveJD.price : tminiSpot;

  let rows = [];
  let kindName = t("金店", "Stores");
  if (kind === 1 && hasGoldSrc) {
    rows = rowsOf(src.banks);
    kindName = t("银行金条", "Bank bars");
  } else if (kind === 2 && hasGoldSrc) {
    rows = rowsOf(src.recycle);
    kindName = t("回收", "Recycle");
  } else if (kind === 3) {
    kindName = t("京东实时", "JD Live");
  } else if (hasGoldSrc) {
    rows = rowsOf(src.stores);
  }
  if (rows.length === 0 && kind !== 3 && hasGoldSrc) {
    const sge = sgeRowsOf(src);
    if (sge.length > 0) {
      rows = sge;
      kindName = t("上海黄金交易所", "Shanghai Gold Exchange");
    }
  }

  const kv = [];
  if (kind === 3 || (kind === 0 && liveJD)) {
    if (jd) {
      kv.push({
        label: t("京东金融 · 浙商金", "JD · Zheshang"),
        value: jd.price.toFixed(2) + t(" 元/克", " CNY/g"),
        badge: jd.rate || jd.amt,
        color: jd.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    if (jdms && (!jd || jdms.sku !== jd.sku)) {
      kv.push({
        label: t("京东金融 · 民生金", "JD · Minsheng"),
        value: jdms.price.toFixed(2) + t(" 元/克", " CNY/g"),
        badge: jdms.rate || jdms.amt,
        color: jdms.amt.indexOf("-") === 0 ? "#C2410C" : "#2A7B62",
      });
    }
    if (kind === 3 && tminiSpot > 0) {
      kv.push({
        label: t("国内现货大盘", "CN Spot"),
        value: tminiSpot.toFixed(2) + t(" 元/克", " CNY/g"),
        badge: jd ? ((tminiSpot - jd.price >= 0 ? "+" : "") + (tminiSpot - jd.price).toFixed(2)) : "",
        color: "#F59E0B",
      });
    }
    if (kind === 3 && liveJD && liveJD.yesterday > 0) {
      kv.push({
        label: t("昨日收盘参考", "Prev close"),
        value: liveJD.yesterday.toFixed(2) + t(" 元/克", " CNY/g"),
        badge: liveJD.amt,
        color: "#6B7280",
      });
    }
  }

  const remain = Math.max(0, 8 - kv.length);
  if (kind !== 3 && remain > 0) {
    for (let i = 0; i < rows.length && i < remain; i++) {
      const r = rows[i];
      let badge = "";
      if (spot > 0) {
        const diff = r.v - spot;
        badge = (diff >= 0 ? "+" : "") + Math.round(diff);
      }
      kv.push({
        label: r.name,
        value: r.v.toFixed(0) + t(" 元/克", " CNY/g"),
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
      sub: t("接口没有返回报价", "The feed returned no prices"),
      lines: [],
      chart: null,
    };
  }

  const lines = [];
  if (liveJD && liveJD.time > 0) {
    lines.push(t("京东金融实时 · ", "JD Finance live · ") + fmtHMS(liveJD.time, tz));
  }
  if (hasGoldSrc && src.date) {
    lines.push(String(src.date) + " · " + kindName);
  }
  if (!liveJD && tminiSpot > 0) {
    lines.push(t("基础金价 ", "Spot ") + tminiSpot.toFixed(2) + t(" 元/克", " CNY/g"));
  }

  const stats = [];
  if (liveJD) {
    const isDown = liveJD.amt.indexOf("-") === 0 || liveJD.rate.indexOf("-") === 0;
    stats.push({ label: t("京东实时", "JD Live"), value: liveJD.price.toFixed(2) });
    if (liveJD.rate || liveJD.amt) {
      stats.push({
        label: t("今日涨跌", "Today"),
        value: (liveJD.rate || liveJD.amt),
        tone: isDown ? "down" : "up",
      });
    }
    if (liveJD.yesterday > 0) {
      stats.push({ label: t("昨收", "Prev"), value: liveJD.yesterday.toFixed(2) });
    }
    if (rows.length > 0 && kind !== 3) {
      stats.push({ label: rows[0].name, value: rows[0].v.toFixed(0) });
    }
  }

  const bigNum = liveJD ? liveJD.price : rows[0].v;
  const bigStr = bigNum.toFixed(2);
  const subStr = liveJD
    ? t("京东金融实时", "JD Finance live") +
      (liveJD.rate ? " · " + liveJD.rate : "") +
      (liveJD.amt ? " (" + liveJD.amt + ")" : "")
    : rows[0].name + " · " + kindName;

  const trayVal = liveJD ? liveJD.price.toFixed(2) : (spot > 0 ? spot.toFixed(0) : rows[0].v.toFixed(0));
  const menu = [];
  if (jd) {
    menu.push({ label: t("京东浙商  ¥", "JD Zheshang  ¥") + jd.price.toFixed(2) + (jd.rate ? "  " + jd.rate : "") });
  }
  if (jdms && (!jd || jdms.sku !== jd.sku)) {
    menu.push({ label: t("京东民生  ¥", "JD Minsheng  ¥") + jdms.price.toFixed(2) + (jdms.rate ? "  " + jdms.rate : "") });
  }
  if (!liveJD && spot > 0) {
    menu.push({ label: t("基础金价  ", "Spot  ") + spot.toFixed(2) + t(" 元/克", " CNY/g") });
  }
  for (let i = 0; i < rows.length && i < 3; i++) {
    menu.push({ label: rows[i].name + "  " + rows[i].v.toFixed(0) + t(" 元/克", " CNY/g") });
  }
  menu.push(
    { separator: true },
    { label: t("复制金价", "Copy gold price"), action: "copy_headline" },
    { label: t("立即刷新", "Refresh now"), action: "refresh" }
  );

  const actions = [
    { id: "g-stores", label: t("金店", "Stores"), style: kind === 0 ? "primary" : "", action: "set_view:kind=0" },
    { id: "g-banks", label: t("银行金条", "Banks"), style: kind === 1 ? "primary" : "", action: "set_view:kind=1" },
    { id: "g-recycle", label: t("回收", "Recycle"), style: kind === 2 ? "primary" : "", action: "set_view:kind=2" },
    { id: "g-jd", label: t("京东实时", "JD Live"), style: kind === 3 ? "primary" : "", action: "set_view:kind=3" },
    { id: "g-copy", label: t("复制", "Copy"), icon: "copy", action: "copy:¥" + bigStr },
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
      click: "panel",
      icon: "dot",
      refreshSec: 15,
    },
    menu: menu,
    actions: actions,
    chart: { type: "kv", kv: kv },
    layout: { legend: "hide" },
  };
}
