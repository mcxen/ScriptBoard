(function (metrix, ui) {
  var missing = "—";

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
