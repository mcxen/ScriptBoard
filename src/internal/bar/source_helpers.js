(function (metrix, ui) {
  var missing = "—";

  // Live host language. The Go runtime exposes a lock-free getLang() native
  // function; define a configurable getter on $metrix so $metrix.t and
  // sourceStatus follow SetLang without rebuilding the helper bundle.
  function currentLang() {
    try {
      if (typeof metrix.getLang === "function") {
        var l = metrix.getLang();
        if (l) return String(l);
      }
    } catch (e) { /* fall through */ }
    return "zh";
  }
  try {
    Object.defineProperty(metrix, "lang", {
      configurable: true,
      enumerable: true,
      get: currentLang
    });
  } catch (e) {
    metrix.lang = currentLang();
  }

  // $metrix.t(zh, en): Chinese when lang starts with "zh"; otherwise English
  // with fallback to Chinese when en is empty. Non-string args are stringified.
  metrix.t = function (zh, en) {
    var z = zh == null ? "" : String(zh);
    var e = en == null ? "" : String(en);
    if (z === "") return e || z;
    return /^zh/i.test(currentLang()) ? z : (e !== "" ? e : z);
  };

  function number(value) {
    if (typeof value === "string" && value.trim()) value = Number(value);
    return typeof value === "number" && isFinite(value) ? value : NaN;
  }

  function precision(digits, fallback) {
    var n = number(digits);
    return isFinite(n) ? Math.max(0, Math.min(20, Math.floor(n))) : fallback;
  }

  function percent(ratio, digits) {
    var value = number(ratio) * 100;
    return isFinite(value) ? value.toFixed(precision(digits, 0)) + "%" : missing;
  }

  function quota(used, total, unit) {
    used = number(used);
    total = number(total);
    if (!isFinite(used) || !isFinite(total)) return missing;
    return used + " / " + total + (unit ? " " + unit : "");
  }

  var symbols = { USD: "$", CNY: "¥", JPY: "¥", EUR: "€", GBP: "£" };

  function money(value, currency, digits) {
    value = number(value);
    if (!isFinite(value)) return missing;
    var code = String(currency || "USD").trim().toUpperCase();
    var prefix = symbols[code] || (code.length === 3 ? code + " " : code);
    return (value < 0 ? "-" : "") + prefix + Math.abs(value).toFixed(precision(digits, 2));
  }

  function resetTime(epochMs, nowMs) {
    var now = nowMs == null ? Date.now() : number(nowMs);
    var seconds = Math.ceil((number(epochMs) - now) / 1000);
    if (!isFinite(seconds)) return missing;
    if (seconds < 60) return Math.max(0, seconds) + "s";
    var minutes = Math.floor(seconds / 60);
    var hours = Math.floor(minutes / 60);
    if (hours >= 24) return Math.floor(hours / 24) + "d " + hours % 24 + "h";
    if (hours) return hours + "h " + minutes % 60 + "m";
    return minutes + "m " + seconds % 60 + "s";
  }

  function pad(n) {
    return n < 10 ? "0" + n : String(n);
  }

  function updatedAt(epochMs) {
    var date = new Date(number(epochMs));
    if (!isFinite(date.getTime())) return missing;
    var time = pad(date.getHours()) + ":" + pad(date.getMinutes()) + ":" + pad(date.getSeconds());
    var today = new Date();
    if (date.toDateString() === today.toDateString()) return time;
    return date.getFullYear() + "-" + pad(date.getMonth() + 1) + "-" + pad(date.getDate()) + " " + time;
  }

  metrix.format = Object.assign(metrix.format || {}, {
    percent: percent, quota: quota, money: money, resetTime: resetTime, updatedAt: updatedAt
  });

  // Extended formatters share the pure-math core with the engine sandbox.
  // Legacy percent/quota/money/resetTime/updatedAt above are never replaced.
  if (globalThis.__SB) {
    var sharedFormat = globalThis.__SB.makeFormat({
      getLang: currentLang,
      getOffset: function () {
        try {
          return typeof metrix.tzOffset === "function" ? metrix.tzOffset() : undefined;
        } catch (e) {
          return undefined;
        }
      }
    });
    ["number", "compact", "bytes", "time", "dateTime", "inZone", "relative", "duration", "pad2"].forEach(function (k) {
      if (typeof metrix.format[k] !== "function") metrix.format[k] = sharedFormat[k];
    });
    if (typeof metrix.format.percent !== "function") metrix.format.percent = sharedFormat.percent;
    if (typeof metrix.format.money !== "function") metrix.format.money = sharedFormat.money;
    if (typeof metrix.zonedTime !== "function") metrix.zonedTime = globalThis.__SB.zonedParts;
  }

  // Host WaitIdle tracking for detached promises (best-effort no-op when the
  // native hooks are absent, e.g. static CheckRender).
  function asyncBegin() {
    try { if (typeof metrix.__asyncBegin === "function") metrix.__asyncBegin(); } catch (e) {}
  }
  function asyncEnd() {
    try { if (typeof metrix.__asyncEnd === "function") metrix.__asyncEnd(); } catch (e) {}
  }

  // $metrix.fetchJSON(url, init): fetch plus JSON parsing. Non-2xx responses
  // throw an Error carrying `.status`; a non-JSON body throws a readable error.
  metrix.fetchJSON = function (url, init) {
    asyncBegin();
    var pending;
    try {
      pending = Promise.resolve(fetch(url, init));
    } catch (e) {
      asyncEnd();
      return Promise.reject(e);
    }
    return pending.then(function (res) {
      if (!res || !res.ok) {
        var err = new Error("HTTP " + (res ? res.status : 0) + (res && res.statusText ? " " + res.statusText : ""));
        err.status = res ? res.status : 0;
        throw err;
      }
      return res.json().catch(function (e) {
        throw new Error("Invalid JSON response from " + url + (e && e.message ? ": " + e.message : ""));
      });
    }).then(function (v) { asyncEnd(); return v; }, function (e) { asyncEnd(); throw e; });
  };

  // $metrix.resource(key, options) returns a per-key SWR controller. Same key
  // returns the same instance; different keys keep isolated state (a stale
  // request for tab A can never write tab B).
  //
  // options:
  //   fetch(key) -> data | Promise<data | Response>  (required)
  //   ttl          fresh-cache lifetime ms (default 0 = always revalidate)
  //   storageKey   persistence namespace (default "sb_resource_v1")
  //   minInterval  minimum ms between non-forced requests (default 0)
  //
  // Controller readable state: key, data, error ({message,status}|null),
  // loading, updatedAt (epoch ms), plus a `state` snapshot object.
  // Methods: load() (use fresh cache when within ttl, otherwise refresh),
  // refresh(force?) (in-flight de-duplicated; resolves the controller and
  // never rejects — failures are stored on state.error while old data is kept),
  // clear() (reset state + persisted cache).
  var resourceRegistry = new Map();

  function resourceNotify() {
    try {
      if (typeof metrix.invalidate === "function") metrix.invalidate();
    } catch (e) { /* rendering is best-effort from background settles */ }
  }

  metrix.resource = function (key, options) {
    key = String(key == null ? "" : key);
    if (resourceRegistry.has(key)) return resourceRegistry.get(key);

    options = options || {};
    var fetchFn = options.fetch;
    var ttl = Number(options.ttl) || 0;
    var minInterval = Number(options.minInterval) || 0;
    var storageKey = options.storageKey || "sb_resource_v1";
    var persistKey = storageKey + ":" + key;

    var state = { key: key, data: null, error: null, loading: false, updatedAt: 0 };
    var inflight = null;
    var lastFetchAt = 0;

    function persist() {
      try {
        if (metrix.storage && typeof metrix.storage.setJSON === "function") {
          metrix.storage.setJSON(persistKey, { data: state.data, updatedAt: state.updatedAt });
        }
      } catch (e) { /* persistence is best-effort */ }
    }

    function restore() {
      try {
        if (metrix.storage && typeof metrix.storage.getJSON === "function") {
          var saved = metrix.storage.getJSON(persistKey, null);
          if (saved && typeof saved === "object") {
            state.data = saved.data == null ? null : saved.data;
            state.updatedAt = Number(saved.updatedAt) || 0;
          }
        }
      } catch (e) { /* corrupt cache: start empty */ }
    }

    function normalizeResult(value) {
      if (value && typeof value === "object" &&
          typeof value.json === "function" && typeof value.status === "number") {
        if (!value.ok) {
          var err = new Error("HTTP " + value.status + (value.statusText ? " " + value.statusText : ""));
          err.status = value.status;
          return Promise.reject(err);
        }
        return value.json();
      }
      return value;
    }

    function runFetch(force) {
      if (inflight) return inflight; // concurrent calls share one request
      var now = Date.now();
      if (!force && minInterval > 0 && lastFetchAt && now - lastFetchAt < minInterval) {
        return Promise.resolve(controller);
      }
      if (typeof fetchFn !== "function") {
        state.error = { message: "resource fetch option is not a function", status: 0 };
        resourceNotify();
        return Promise.resolve(controller);
      }
      state.loading = true;
      state.error = null;
      resourceNotify();
      lastFetchAt = now;
      asyncBegin();

      var pending;
      try {
        pending = Promise.resolve(fetchFn(key));
      } catch (e) {
        pending = Promise.reject(e);
      }

      inflight = pending.then(normalizeResult).then(function (data) {
        state.data = data;
        state.updatedAt = Date.now();
        state.error = null;
        persist();
        return controller;
      }, function (err) {
        // Keep the last good data; surface the error without rejecting.
        state.error = {
          message: (err && err.message) || String(err),
          status: err && err.status ? err.status : 0
        };
        return controller;
      }).then(function (c) {
        state.loading = false;
        inflight = null;
        asyncEnd();
        resourceNotify();
        return c;
      });
      return inflight;
    }

    var controller = {
      key: key,
      get data() { return state.data; },
      get error() { return state.error; },
      get loading() { return state.loading; },
      get updatedAt() { return state.updatedAt; },
      get state() {
        return {
          key: state.key, data: state.data, error: state.error,
          loading: state.loading, updatedAt: state.updatedAt
        };
      },
      load: function () {
        if (state.data != null && ttl > 0 && state.updatedAt &&
            Date.now() - state.updatedAt < ttl) {
          return Promise.resolve(controller);
        }
        return runFetch(false);
      },
      refresh: function (force) { return runFetch(force === true); },
      clear: function () {
        state.data = null;
        state.error = null;
        state.loading = false;
        state.updatedAt = 0;
        try {
          if (metrix.storage && typeof metrix.storage.delete === "function") {
            metrix.storage.delete(persistKey);
          }
        } catch (e) { /* ignore */ }
        resourceNotify();
        return controller;
      }
    };

    restore();
    resourceRegistry.set(key, controller);
    return controller;
  };

  var zh = {
    loading: "加载中…", refreshing: "刷新中…", empty: "暂无数据", ready: "已就绪",
    error: "请求失败", authError: "需要登录", cached: "缓存", updated: "更新于",
    refresh: "刷新", retry: "重试", login: "登录"
  };
  var en = {
    loading: "Loading…", refreshing: "Refreshing…", empty: "No data", ready: "Ready",
    error: "Request failed", authError: "Sign-in required", cached: "Cached", updated: "Updated",
    refresh: "Refresh", retry: "Retry", login: "Sign in"
  };

  function isEmpty(data) {
    if (data == null || data === "") return true;
    if (Array.isArray(data)) return data.length === 0;
    return typeof data === "object" && Object.keys(data).length === 0;
  }

  metrix.sourceStatus = function (source, options) {
    source = source || {};
    options = options || {};
    var lang = options.lang || metrix.lang || "zh";
    var labels = Object.assign({}, /^zh/i.test(lang) ? zh : en, options.labels);
    var empty = options.empty == null ? isEmpty(source.data) : options.empty;
    var error = source.error;
    var loading = source.loading || source.refreshing;
    var status = [];
    if (loading) status.push(source.refreshing ? labels.refreshing : labels.loading);
    else if (!error && empty) status.push(labels.empty);
    if (source.cached || source.stale) status.push(labels.cached);
    if (options.showUpdatedAt !== false && source.fetchedAt > 0) {
      var time = updatedAt(source.fetchedAt);
      if (time !== missing) status.push(labels.updated + " " + time);
    }
    if (!status.length && !error) status.push(labels.ready);

    var isAuthErr = !!(error && error.kind === "auth");
    var message = "";
    if (error) {
      var prefix = isAuthErr ? labels.authError : labels.error;
      message = prefix + (error.status ? " (" + error.status + ")" : "");
      var detail = (options.errorMessages && options.errorMessages[error.kind]) || error.message;
      if (detail && detail !== prefix) message += " · " + detail;
    }
    var h = ui.h;
    var login = options.showLogin !== false && isAuthErr && typeof source.login === "function";
    var canRefresh = typeof source.refresh === "function";
    var retry = options.showRetry !== false && !loading && !!error && canRefresh;
    var refresh = options.showRefresh !== false && !loading && !error && canRefresh;
    function reload() { return source.refresh({ force: true }); }
    var title = options.title && ui.topBar({
      title: options.title, icon: options.icon, loading: loading,
      refreshStatus: loading ? "loading" : error ? "error" : "",
      refreshTip: labels.refresh, onRefresh: (!loading && options.showRefresh !== false && canRefresh) ? reload : null
    });
    if (title) refresh = false;

    var errorBanner = null;
    if (error) {
      var errIcon = isAuthErr ? "lock" : "alert-circle";
      var errBg = isAuthErr ? "warningSurface" : "dangerSurface";
      var errFg = isAuthErr ? "warning" : "danger";
      errorBanner = h("Row", {
        fillWidth: true,
        gap: 6,
        alignItems: "center",
        padding: [6, 8],
        radius: 8,
        background: errBg
      },
        h("Icon", { name: errIcon, fontSize: 12, width: 12, height: 12, shrink: 0, textColor: errFg }),
        h("Text", { grow: 1, shrink: 1, fontSize: 12, textColor: errFg, wrap: true }, message),
        login ? h("Button", { variant: "primary", onClick: function () { return source.login(); } }, labels.login) : null,
        retry ? h("Button", { variant: isAuthErr ? "ghost" : "soft", onClick: reload }, labels.retry) : null
      );
    }

    return h("Column", { fillWidth: true, gap: 6 },
      title || null,
      errorBanner,
      status.length || refresh ? h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        h("Text", { grow: 1, shrink: 1, wrap: true, fontSize: 11, fontFeatures: "tnum", textColor: "textMuted" }, status.join(" · ")),
        refresh ? h("Button", { variant: "ghost", onClick: reload }, labels.refresh) : null
      ) : null
    );
  };
})($metrix, $ui);
