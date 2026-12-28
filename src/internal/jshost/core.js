/*
 * Shared host-side formatting/i18n core for ScriptBoard JS sandboxes.
 *
 * It is deliberately dependency-free and pure math: date formatting uses a
 * fixed UTC offset instead of the runtime Intl timezone database, so the
 * same output is produced in the engine and .bar sandboxes (and in tests).
 *
 * Timezone offset convention:
 *   - Host wire values (engine ctx.tzOffset, $metrix.tzOffset) are SECONDS
 *     east of UTC, matching engine.Input.TZOffset and time.Zone(): UTC+8 is
 *     28800.
 *   - The formatter also accepts MINUTES (UTC+8 = 480) for convenience; a
 *     numeric value with absolute magnitude > 1000 is treated as seconds,
 *     otherwise as minutes.
 *   - When no offset is supplied, the runtime local offset is used
 *     (Date.getTimezoneOffset), falling back to 480 (UTC+8).
 *
 * Timestamps are epoch milliseconds; numeric values with absolute magnitude
 * below 1e12 are treated as epoch seconds and multiplied by 1000.
 */
(function (global) {
  "use strict";

  var MISSING = "—";
  var SECOND_MS = 1000;
  var MINUTE_MS = 60 * SECOND_MS;
  var HOUR_MS = 60 * MINUTE_MS;
  var DAY_MS = 24 * HOUR_MS;

  function isZh(lang) {
    return /^zh/i.test(String(lang == null ? "" : lang));
  }

  function toNumber(value) {
    if (typeof value === "string" && value.trim() !== "") value = Number(value);
    return typeof value === "number" && isFinite(value) ? value : NaN;
  }

  function pad2(n) {
    n = Math.floor(Number(n) || 0);
    return n < 10 ? "0" + n : String(n);
  }

  function toMs(value) {
    var n = toNumber(value);
    if (!isFinite(n)) return NaN;
    return Math.abs(n) < 1e12 ? n * SECOND_MS : n;
  }

  function localOffsetMinutes() {
    try {
      // getTimezoneOffset is minutes west of UTC; negate to get east.
      return -new Date().getTimezoneOffset();
    } catch (e) {
      return 480;
    }
  }

  // normalizeOffset accepts seconds (host convention) or minutes.
  function normalizeOffset(value) {
    if (value == null || value === "") return localOffsetMinutes();
    var n = toNumber(value);
    if (!isFinite(n)) return localOffsetMinutes();
    if (Math.abs(n) > 1000) return n / 60; // seconds -> minutes
    return n;
  }

  function offsetMinutes(opts, getOffset) {
    if (opts && opts.offset != null) return normalizeOffset(opts.offset);
    if (getOffset) return normalizeOffset(getOffset());
    return localOffsetMinutes();
  }

  function langOf(opts, getLang) {
    if (opts && opts.lang != null && opts.lang !== "") return String(opts.lang);
    if (getLang) return String(getLang() || "zh");
    return "zh";
  }

  function groupInteger(intPart) {
    return String(intPart).replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  }

  function splitSign(value) {
    if (value < 0) return { sign: "-", abs: -value };
    return { sign: "", abs: value };
  }

  // number(value, decimals?) or number(value, {decimals,minDecimals,
  // maxDecimals,grouping}). Invalid values render as the em dash placeholder.
  function formatNumber(value, opts) {
    var n = toNumber(value);
    if (!isFinite(n)) return MISSING;
    var o = typeof opts === "number" ? { decimals: opts } : opts || {};
    var decimals;
    if (o.decimals != null) {
      decimals = Math.max(0, Math.min(20, Math.floor(o.decimals)));
    } else if (o.minDecimals != null || o.maxDecimals != null) {
      var maxD = o.maxDecimals != null ? Math.max(0, Math.min(20, Math.floor(o.maxDecimals))) : 20;
      var minD = o.minDecimals != null ? Math.max(0, Math.min(maxD, Math.floor(o.minDecimals))) : 0;
      decimals = maxD;
      var fixed = n.toFixed(maxD);
      var dot = fixed.indexOf(".");
      if (dot >= 0) {
        var frac = fixed.slice(dot + 1);
        var keep = Math.max(minD, frac.replace(/0+$/, "").length);
        fixed = fixed.slice(0, dot + 1 + keep);
        if (keep === 0) fixed = fixed.slice(0, dot);
      }
      var sign0 = splitSign(Number(fixed));
      var intPart0 = sign0.abs < 1 ? "0" : String(Math.floor(sign0.abs));
      var out0 = sign0.sign + (o.grouping === false ? intPart0 : groupInteger(intPart0));
      if (fixed.indexOf(".") >= 0) out0 += "." + fixed.split(".")[1];
      return out0;
    } else {
      decimals = 0;
    }
    var fixed0 = n.toFixed(decimals);
    var s = splitSign(Number(fixed0));
    var intPart = s.abs < 1 ? "0" : String(Math.floor(s.abs));
    var out = s.sign + (o.grouping === false ? intPart : groupInteger(intPart));
    if (decimals > 0) out += "." + fixed0.split(".")[1];
    return out;
  }

  var COMPACT_ZH = [
    { unit: 1e8, suffix: "亿" },
    { unit: 1e4, suffix: "万" }
  ];
  var COMPACT_EN = [
    { unit: 1e12, suffix: "T" },
    { unit: 1e9, suffix: "B" },
    { unit: 1e6, suffix: "M" },
    { unit: 1e3, suffix: "K" }
  ];

  function trimFixed(n, decimals) {
    var s = n.toFixed(decimals);
    if (s.indexOf(".") >= 0) s = s.replace(/\.?0+$/, "");
    return s;
  }

  function formatCompact(value, opts, getLang) {
    var n = toNumber(value);
    if (!isFinite(n)) return MISSING;
    var o = opts || {};
    var lang = langOf(o, getLang);
    var decimals = o.decimals == null ? 1 : Math.max(0, Math.min(10, Math.floor(o.decimals)));
    var units = isZh(lang) ? COMPACT_ZH : COMPACT_EN;
    var sign = n < 0 ? "-" : "";
    var abs = Math.abs(n);
    for (var i = 0; i < units.length; i++) {
      if (abs >= units[i].unit) {
        return sign + trimFixed(abs / units[i].unit, decimals) + units[i].suffix;
      }
    }
    return sign + formatNumber(abs, { decimals: 0, grouping: o.grouping !== false });
  }

  function formatPercent(ratio, digits) {
    var n = toNumber(ratio);
    if (!isFinite(n)) return MISSING;
    var d = digits == null ? 0 : Math.max(0, Math.min(20, Math.floor(digits)));
    return (n * 100).toFixed(d) + "%";
  }

  var CURRENCY_SYMBOLS = {
    USD: "$", CNY: "¥", JPY: "¥", EUR: "€", GBP: "£",
    HKD: "HK$", TWD: "NT$", KRW: "₩", RUB: "₽", INR: "₹"
  };

  function formatMoney(value, currency, digits) {
    var n = toNumber(value);
    if (!isFinite(n)) return MISSING;
    var code = String(currency || "USD").trim().toUpperCase();
    var prefix = CURRENCY_SYMBOLS[code] || (code.length === 3 ? code + " " : code);
    var d = digits == null ? 2 : Math.max(0, Math.min(20, Math.floor(digits)));
    return (n < 0 ? "-" : "") + prefix + Math.abs(n).toFixed(d);
  }

  function formatBytes(value, opts) {
    var n = toNumber(value);
    if (!isFinite(n)) return MISSING;
    var o = opts || {};
    var base = o.base === 1000 ? 1000 : 1024;
    var units = o.base === 1000
      ? ["B", "KB", "MB", "GB", "TB", "PB"]
      : ["B", "KiB", "MiB", "GiB", "TiB", "PiB"];
    var decimals = o.decimals == null ? 1 : Math.max(0, Math.min(6, Math.floor(o.decimals)));
    var sign = n < 0 ? "-" : "";
    var abs = Math.abs(n);
    if (abs < base) return sign + abs + " B";
    var i = Math.floor(Math.log(abs) / Math.log(base));
    if (i >= units.length) i = units.length - 1;
    return sign + trimFixed(abs / Math.pow(base, i), decimals) + " " + units[i];
  }

  function dateParts(ms, offMin) {
    var d = new Date(ms + offMin * MINUTE_MS);
    return {
      y: d.getUTCFullYear(),
      mo: d.getUTCMonth() + 1,
      d: d.getUTCDate(),
      h: d.getUTCHours(),
      mi: d.getUTCMinutes(),
      s: d.getUTCSeconds()
    };
  }

  function formatTime(value, opts, getOffset) {
    var ms = toMs(value);
    if (!isFinite(ms)) return MISSING;
    var o = opts || {};
    var p = dateParts(ms, offsetMinutes(o, getOffset));
    var out = pad2(p.h) + ":" + pad2(p.mi);
    if (o.seconds !== false) out += ":" + pad2(p.s);
    return out;
  }

  function formatDateTime(value, opts, getOffset) {
    var ms = toMs(value);
    if (!isFinite(ms)) return MISSING;
    var o = opts || {};
    var p = dateParts(ms, offsetMinutes(o, getOffset));
    var date = p.y + "-" + pad2(p.mo) + "-" + pad2(p.d);
    if (o.dateOnly) return date;
    return date + " " + pad2(p.h) + ":" + pad2(p.mi) + (o.seconds === false ? "" : ":" + pad2(p.s));
  }

  function formatRelative(value, opts, getLang, getOffset) {
    var ms = toMs(value);
    if (!isFinite(ms)) return MISSING;
    var o = opts || {};
    var now = o.now != null ? toMs(o.now) : Date.now();
    if (!isFinite(now)) now = Date.now();
    var diff = ms - now;
    var future = diff > 0;
    var abs = Math.abs(diff);
    var lang = langOf(o, getLang);
    var zh = isZh(lang);
    var sec = Math.round(abs / SECOND_MS);
    var min = Math.round(abs / MINUTE_MS);
    var hour = Math.round(abs / HOUR_MS);
    var day = Math.round(abs / DAY_MS);
    var month = Math.round(abs / (30 * DAY_MS));
    var year = Math.round(abs / (365 * DAY_MS));

    function unit(n, zhUnit, enUnit) {
      if (zh) return n + " " + zhUnit + (future ? "后" : "前");
      if (future) return "in " + n + " " + enUnit + (n === 1 ? "" : "s");
      return n + " " + enUnit + (n === 1 ? "" : "s") + " ago";
    }
    if (sec < 45) return zh ? "刚刚" : "just now";
    if (min < 60) return unit(Math.max(1, min), "分钟", "min");
    if (hour < 24) return unit(hour, "小时", "h");
    if (day < 30) return unit(day, "天", "d");
    if (month < 12) return unit(month, "个月", "mo");
    return unit(year, "年", "y");
  }

  function formatDuration(value, opts, getLang) {
    var n = toNumber(value);
    if (!isFinite(n) || n < 0) return MISSING;
    var o = opts || {};
    var lang = langOf(o, getLang);
    var zh = isZh(lang);
    var total = Math.floor(n / SECOND_MS);
    var days = Math.floor(total / 86400);
    var hours = Math.floor((total % 86400) / 3600);
    var mins = Math.floor((total % 3600) / 60);
    var secs = total % 60;
    var parts = [];
    if (zh) {
      if (days) parts.push(days + "天");
      if (hours || days) parts.push(hours + "时");
      if (mins || hours || days) parts.push(mins + "分");
      parts.push(secs + "秒");
    } else {
      if (days) parts.push(days + "d");
      if (hours || days) parts.push(hours + "h");
      if (mins || hours || days) parts.push(mins + "m");
      parts.push(secs + "s");
    }
    if (o.maxUnits && parts.length > o.maxUnits) parts = parts.slice(0, o.maxUnits);
    return parts.join(zh ? "" : " ");
  }

  // makeT returns ctx.t(zh, en) with live lang resolution.
  function makeT(getLang) {
    return function t(zh, en) {
      var z = zh == null ? "" : String(zh);
      var e = en == null ? "" : String(en);
      if (z === "") return e || z;
      if (isZh(getLang ? getLang() : "zh")) return z;
      return e !== "" ? e : z;
    };
  }

  // zonedParts resolves wall-clock parts via the host's Go time.LoadLocation
  // bridge (IANA database embedded in the app, DST-aware). Returns null when
  // the bridge is unavailable or the zone name is invalid.
  function zonedParts(value, timeZone) {
    if (typeof global.__sbZonedTime !== "function") return null;
    var ms = toMs(value);
    var z = String(timeZone == null ? "" : timeZone).trim();
    if (!isFinite(ms) || !z) return null;
    try {
      var p = global.__sbZonedTime(ms, z);
      return p && typeof p === "object" ? p : null;
    } catch (e) {
      return null;
    }
  }

  function formatInZone(value, timeZone, opts) {
    var o = opts || {};
    var p = zonedParts(value, timeZone);
    if (p) {
      var t = pad2(p.hour) + ":" + pad2(p.minute) + (o.seconds === false ? "" : ":" + pad2(p.second));
      var d = p.year + "-" + pad2(p.month) + "-" + pad2(p.day);
      if (o.dateOnly) return d;
      if (o.timeOnly) return t;
      return d + " " + t;
    }
    // Fallback on older hosts without the bridge (or invalid zone): fixed offset.
    var fallbackOpts = {
      offset: o.offset != null ? o.offset : undefined,
      seconds: o.seconds,
      dateOnly: o.dateOnly
    };
    if (o.timeOnly) {
      return formatTime(value, fallbackOpts, null);
    }
    return formatDateTime(value, fallbackOpts, null);
  }

  // makeFormat builds the ctx.format / $metrix.format family. getLang and
  // getOffset are called on every invocation so SetLang / offset changes are
  // observed without rebuilding the object.
  function makeFormat(deps) {
    deps = deps || {};
    var getLang = deps.getLang || null;
    var getOffset = deps.getOffset || null;
    return {
      number: function (v, o) { return formatNumber(v, o); },
      compact: function (v, o) { return formatCompact(v, o, getLang); },
      percent: function (v, d) { return formatPercent(v, d); },
      money: function (v, c, d) { return formatMoney(v, c, d); },
      bytes: function (v, o) { return formatBytes(v, o); },
      time: function (v, o) { return formatTime(v, o, getOffset); },
      dateTime: function (v, o) { return formatDateTime(v, o, getOffset); },
      inZone: formatInZone,
      relative: function (v, o) { return formatRelative(v, o, getLang, getOffset); },
      duration: function (v, o) { return formatDuration(v, o, getLang); },
      pad2: pad2
    };
  }

  global.__SB = {
    MISSING: MISSING,
    isZh: isZh,
    toNumber: toNumber,
    toMs: toMs,
    pad2: pad2,
    normalizeOffset: normalizeOffset,
    localOffsetMinutes: localOffsetMinutes,
    zonedParts: zonedParts,
    formatInZone: formatInZone,
    makeT: makeT,
    makeFormat: makeFormat
  };
})(typeof globalThis !== "undefined" ? globalThis : this);
