package bar

import (
	"sync"

	"github.com/MoeForge/moejs"
)

var (
	barUIKitOnce   sync.Once
	barUIKitScript *moejs.Script
	barUIKitErr    error
)

func installBarUIKit(rt *moejs.Runtime) error {
	barUIKitOnce.Do(func() {
		barUIKitScript, barUIKitErr = moejs.CompileScript("bar-ui-kit.js", barUIKitJS)
	})
	if barUIKitErr != nil {
		return barUIKitErr
	}
	_, err := rt.RunScript(barUIKitScript)
	return err
}

const barUIKitJS = `(function () {
  function flatten(arr, out) {
    for (var i = 0; i < arr.length; i++) {
      var item = arr[i];
      if (Array.isArray(item)) {
        flatten(item, out);
      } else if (item !== null && item !== undefined && item !== false) {
        out.push(item);
      }
    }
    return out;
  }

  function isVDOMNode(v) {
    return !!(v && typeof v === "object" && !Array.isArray(v) && typeof v.type === "string" && (v.props !== undefined || v.children !== undefined));
  }

  function expandChartTooltips(props) {
    if (!props || typeof props !== "object") return props;
    var fn = typeof props.renderTooltip === "function" ? props.renderTooltip : (typeof props.tooltipContent === "function" ? props.tooltipContent : null);
    if (!fn) return props;
    var rawSeries = Array.isArray(props.series) ? props.series : [];
    if (rawSeries.length === 0) return props;
    var labels = Array.isArray(props.labels) ? props.labels : (Array.isArray(props.dates) ? props.dates : []);
    var cloned = Object.assign({}, props);
    var tooltipNodes = Object.assign({}, props.tooltipNodes && typeof props.tooltipNodes === "object" ? props.tooltipNodes : {});
    var newSeries = [];
    var evalCount = 0;
    var maxEvals = 500;

    function ptVal(rawPt, idx) {
      if (rawPt && typeof rawPt === "object") {
        var x = rawPt.x != null ? Number(rawPt.x) : idx;
        var y = rawPt.y != null ? Number(rawPt.y) : Number(rawPt.value);
        var lbl = rawPt.label != null ? String(rawPt.label) : (rawPt.date != null ? String(rawPt.date) : (labels[idx] != null ? String(labels[idx]) : ""));
        return { x: x, y: y, label: lbl, raw: rawPt };
      }
      return { x: idx, y: Number(rawPt), label: labels[idx] != null ? String(labels[idx]) : "", raw: { x: idx, y: Number(rawPt) } };
    }

    for (var sIdx = 0; sIdx < rawSeries.length; sIdx++) {
      var src = rawSeries[sIdx];
      if (!src || typeof src !== "object") {
        newSeries.push(src);
        continue;
      }
      var pts = Array.isArray(src.points) ? src.points : (Array.isArray(src.values) ? src.values : []);
      var nextPts = [];
      for (var pIdx = 0; pIdx < pts.length; pIdx++) {
        var pv = ptVal(pts[pIdx], pIdx);
        var nextPt = (pts[pIdx] && typeof pts[pIdx] === "object") ? Object.assign({}, pts[pIdx]) : { x: pv.x, y: pv.y };
        if (evalCount < maxEvals) {
          evalCount++;
          var allAtIdx = [];
          for (var j = 0; j < rawSeries.length; j++) {
            var sj = rawSeries[j];
            if (!sj || typeof sj !== "object") continue;
            var jPts = Array.isArray(sj.points) ? sj.points : (Array.isArray(sj.values) ? sj.values : []);
            if (pIdx < jPts.length) {
              var jv = ptVal(jPts[pIdx], pIdx);
              allAtIdx.push({
                index: j,
                id: sj.id != null ? String(sj.id) : String(sj.name || j),
                name: String(sj.name || ""),
                color: sj.color || "",
                x: jv.x,
                y: jv.y,
                value: jv.y,
                label: jv.label,
                point: jv.raw
              });
            }
          }
          try {
            var out = fn({
              index: pIdx,
              x: pv.x,
              y: pv.y,
              value: pv.y,
              label: pv.label,
              date: pv.label,
              point: pv.raw,
              seriesIndex: sIdx,
              seriesId: src.id != null ? String(src.id) : String(src.name || sIdx),
              seriesName: String(src.name || ""),
              seriesColor: src.color || "",
              allSeries: allAtIdx
            });
            if (isVDOMNode(out)) {
              tooltipNodes[sIdx + ":" + pIdx] = out;
            } else if (out !== null && out !== undefined) {
              nextPt.tooltip = out;
            }
          } catch (e) {}
        }
        nextPts.push(nextPt);
      }
      var sCopy = Object.assign({}, src, { points: nextPts });
      newSeries.push(sCopy);
    }
    cloned.series = newSeries;
    if (Object.keys(tooltipNodes).length > 0) {
      cloned.tooltipNodes = tooltipNodes;
    }
    delete cloned.renderTooltip;
    delete cloned.tooltipContent;
    return cloned;
  }

  function h(type, props) {
    var children = [];
    for (var i = 2; i < arguments.length; i++) {
      var arg = arguments[i];
      if (Array.isArray(arg)) {
        flatten(arg, children);
      } else if (arg !== null && arg !== undefined && arg !== false) {
        children.push(arg);
      }
    }
    var resolvedProps = props || {};
    if (type === "Chart") {
      resolvedProps = expandChartTooltips(resolvedProps);
    }
    return {
      type: type,
      props: resolvedProps,
      children: children
    };
  }

  function card(props) {
    var base = {
      background: "surfaceCard",
      borderWidth: 1,
      borderColor: "border",
      radius: 12,
      padding: 12,
      gap: 8,
      fillWidth: true
    };
    var merged = Object.assign(base, props || {});
    var args = ["Column", merged];
    for (var i = 1; i < arguments.length; i++) {
      args.push(arguments[i]);
    }
    return h.apply(null, args);
  }

  function section(title) {
    var header = h("Text", {
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: 0.4,
      textColor: "textMuted"
    }, String(title || ""));
    var args = ["Column", { fillWidth: true, gap: 6 }, header];
    for (var i = 1; i < arguments.length; i++) {
      args.push(arguments[i]);
    }
    return h.apply(null, args);
  }

  function badge(text, tone, props) {
    return h("Badge", Object.assign({ tone: tone || "accent" }, props || {}), String(text == null ? "" : text));
  }

  function dot(color, pulseOrOpts, size) {
    var props = {
      color: color || "success",
      pulse: false,
      size: size || 7
    };
    if (typeof pulseOrOpts === "string") {
      props.animation = pulseOrOpts;
      props.pulse = pulseOrOpts !== "none" && pulseOrOpts !== "";
    } else if (pulseOrOpts && typeof pulseOrOpts === "object") {
      if (pulseOrOpts.animation != null) props.animation = String(pulseOrOpts.animation);
      if (pulseOrOpts.pulse != null) props.pulse = !!pulseOrOpts.pulse;
      if (pulseOrOpts.size != null) props.size = Number(pulseOrOpts.size);
      if (pulseOrOpts.count != null) props.count = Number(pulseOrOpts.count);
      if (pulseOrOpts.speed != null) props.speed = Number(pulseOrOpts.speed);
      if (pulseOrOpts.animate != null) props.animate = !!pulseOrOpts.animate;
    } else {
      props.pulse = !!pulseOrOpts;
    }
    return h("StatusDot", props);
  }

  function dotAnim(opts) {
    opts = opts || {};
    var anim = opts.animation != null ? String(opts.animation) : (opts.pulse === false ? "none" : "pulse");
    return h("StatusDot", {
      color: opts.color || opts.tone || "accent",
      animation: anim,
      pulse: opts.pulse != null ? !!opts.pulse : (anim !== "none" && anim !== ""),
      size: opts.size || 8,
      count: opts.count || 0,
      speed: opts.speed || 1,
      animate: opts.animate !== false
    });
  }

  function iconButton(opts) {
    opts = opts || {};
    var boxSize = opts.boxSize || 26;
    var icSize = opts.size || 14;
    var status = opts.status || (opts.spin ? "loading" : "");
    var iconName = opts.icon ? String(opts.icon) : "";
    var svgStr = opts.svg ? String(opts.svg) : "";
    var fg = opts.color || "textMuted";
    var bg = opts.background || "";
    if (status === "loading") {
      if (!opts.color) fg = "accent";
      if (!opts.background) bg = "accentSurface";
    } else if (status === "ok") {
      svgStr = "";
      iconName = "check";
      if (!opts.color) fg = "success";
      if (!opts.background) bg = "successSurface";
    } else if (status === "error") {
      svgStr = "";
      iconName = "alert-circle";
      if (!opts.color) fg = "danger";
      if (!opts.background) bg = "dangerSurface";
    }
    var iconProps = {
      fontSize: icSize,
      width: icSize,
      height: icSize,
      shrink: 0,
      textColor: fg
    };
    if (svgStr) {
      iconProps.svg = svgStr;
    } else if (iconName) {
      iconProps.name = iconName;
    }
    if (status === "loading" || opts.spin) {
      iconProps.keyframes = {
        duration: 850,
        repeat: -1,
        ease: "linear",
        frames: [{ at: 0, rotate: 0 }, { at: 1, rotate: 360 }]
      };
    }
    var boxProps = {
      width: boxSize,
      height: boxSize,
      shrink: 0,
      radius: 7,
      alignItems: "center",
      justify: "center",
      hover: { background: "surfaceHover" },
      pressed: { background: "surfacePressed" }
    };
    if (bg) {
      boxProps.background = bg;
    }
    if (opts.tooltip) {
      boxProps.tooltip = String(opts.tooltip);
    }
    if (opts.onClick) {
      boxProps.onClick = opts.onClick;
    }
    return h("Column", boxProps, h("Icon", iconProps));
  }

  function topBar(opts) {
    opts = opts || {};
    var leftIcon = null;
    if (opts.svg || opts.icon) {
      var icProps = {
        fontSize: 13,
        width: 13,
        height: 13,
        shrink: 0,
        textColor: opts.iconColor || "textMuted"
      };
      if (opts.svg) {
        icProps.svg = String(opts.svg);
      } else {
        icProps.name = String(opts.icon);
      }
      leftIcon = h("Icon", icProps);
    }
    var rightItems = [];
    if (opts.badge) {
      rightItems.push(badge(opts.badge, opts.badgeTone || "accent"));
    }
    if (Array.isArray(opts.actions)) {
      for (var i = 0; i < opts.actions.length; i++) {
        if (opts.actions[i]) {
          rightItems.push(opts.actions[i]);
        }
      }
    }
    if (opts.externalURL) {
      var extUrl = String(opts.externalURL);
      rightItems.push(iconButton({
        icon: "external-link",
        tooltip: opts.externalTip || extUrl,
        onClick: function () { $metrix.openURL(extUrl); }
      }));
    }
    if (opts.onRefresh) {
      var rStatus = opts.refreshStatus || (opts.loading ? "loading" : "");
      var rTip = opts.refreshTip;
      if (!rTip) {
        if (rStatus === "loading") rTip = "Refreshing...";
        else if (rStatus === "ok") rTip = "Updated";
        else if (rStatus === "error") rTip = "Refresh failed";
        else rTip = "Refresh";
      }
      rightItems.push(iconButton({
        icon: "refresh-cw",
        tooltip: rTip,
        onClick: opts.onRefresh,
        status: rStatus,
        spin: !!opts.loading
      }));
    }
    return h("Row", { fillWidth: true, height: 26, alignItems: "center", gap: 6 },
      leftIcon,
      h("Text", { fontSize: 13, fontWeight: 600, singleLine: true }, String(opts.title || "")),
      opts.subtitle ? h("Text", { fontSize: 12, textColor: "textMuted", singleLine: true, shrink: 1 }, String(opts.subtitle)) : null,
      h("Spacer"),
      rightItems.length ? h("Row", { alignItems: "center", gap: 4, shrink: 0 }, rightItems) : null
    );
  }

  function hero(opts) {
    opts = opts || {};
    var fs = opts.fontSize || 48;
    var fw = opts.fontWeight || 300;
    var ls = opts.letterSpacing != null ? opts.letterSpacing : -2;
    var valueRow = h("Row", { alignItems: "end", gap: 4 },
      h("Text", {
        fontSize: fs,
        fontWeight: fw,
        letterSpacing: ls,
        fontFeatures: "tnum",
        contentTransition: { numeric: true, down: !!opts.down },
        textColor: opts.tone || "text",
        singleLine: true
      }, String(opts.value == null ? "--" : opts.value)),
      opts.unit ? h("Text", {
        fontSize: opts.unitSize || 16,
        fontWeight: 400,
        textColor: "textMuted",
        padding: [0, 0, 7, 0],
        singleLine: true
      }, String(opts.unit)) : null
    );
    var heroDot = null;
    if (opts.dot) {
      heroDot = opts.dot.type ? opts.dot : dotAnim(opts.dot);
    }
    var subRow = (heroDot || opts.label || opts.secondary) ? h("Row", { gap: 6, alignItems: "center", wrap: true },
      heroDot,
      opts.label ? h("Text", { fontSize: 13, fontWeight: 500, singleLine: true }, String(opts.label)) : null,
      opts.secondary ? h("Text", { fontSize: 12, textColor: "textMuted", fontFeatures: "tnum", singleLine: true }, String(opts.secondary)) : null
    ) : null;

    var rightNode = opts.right || null;
    if (!rightNode && (opts.svg || opts.icon)) {
      var icSize = opts.iconSize || 48;
      var icProps = {
        fontSize: icSize,
        width: icSize,
        height: icSize,
        shrink: 0,
        textColor: opts.iconColor || "text"
      };
      if (opts.svg) {
        icProps.svg = String(opts.svg);
      } else {
        icProps.name = String(opts.icon);
      }
      rightNode = h("Icon", icProps);
    }

    var metricStrip = null;
    if (Array.isArray(opts.metrics) && opts.metrics.length > 0) {
      var cells = [];
      for (var i = 0; i < opts.metrics.length; i++) {
        var m = opts.metrics[i] || {};
        var mIc = null;
        if (m.svg || m.icon) {
          var micProps = {
            fontSize: 12,
            width: 12,
            height: 12,
            shrink: 0,
            textColor: m.iconColor || "textMuted"
          };
          if (m.svg) {
            micProps.svg = String(m.svg);
          } else {
            micProps.name = String(m.icon);
          }
          mIc = h("Icon", micProps);
        }
        var itemProps = { gap: 4, alignItems: "center" };
        if (m.tooltip) {
          itemProps.tooltip = String(m.tooltip);
        }
        cells.push(h("Row", itemProps,
          mIc,
          h("Text", {
            fontSize: 12,
            fontWeight: 500,
            fontFeatures: "tnum",
            textColor: m.tone || "text",
            singleLine: true
          }, String(m.value == null ? "--" : m.value))
        ));
      }
      metricStrip = h("Row", { fillWidth: true, gap: 14, wrap: true }, cells);
    }

    return h("Column", { fillWidth: true, gap: 10 },
      h("Row", { fillWidth: true, alignItems: "center", gap: 12 },
        h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 2 },
          valueRow,
          subRow
        ),
        rightNode
      ),
      metricStrip
    );
  }

  function rangeBar(opts) {
    opts = opts || {};
    var minV = Number(opts.min != null ? opts.min : 0);
    var maxV = Number(opts.max != null ? opts.max : 100);
    var lo = Number(opts.low != null ? opts.low : minV);
    var hi = Number(opts.high != null ? opts.high : lo);
    var span = maxV - minV;
    if (!(span > 0)) {
      span = 1;
    }
    var leftPct = ((lo - minV) / span) * 100;
    if (leftPct < 0) leftPct = 0;
    if (leftPct > 96) leftPct = 96;
    var widthPct = ((hi - lo) / span) * 100;
    if (widthPct < 4) widthPct = 4;
    if (widthPct > 100 - leftPct) widthPct = 100 - leftPct;
    var hgt = opts.height || 4;
    var rad = hgt / 2;
    var innerProps = {
      absolute: true,
      top: 0,
      bottom: 0,
      radius: rad,
      leftPercent: leftPct,
      widthPercent: widthPct
    };
    if (opts.toColor) {
      innerProps.gradient = { from: opts.color || "accent", to: opts.toColor, angle: 90 };
    } else {
      innerProps.background = opts.color || "accent";
    }
    return h("Box", {
      grow: 1,
      height: hgt,
      radius: rad,
      clip: true,
      background: opts.trackColor || "surfaceHover"
    }, h("Box", innerProps));
  }

  function rangeRow(opts) {
    opts = opts || {};
    var iconCell = null;
    if (opts.svg || opts.icon) {
      var icProps = {
        fontSize: 15,
        width: 15,
        height: 15,
        shrink: 0,
        textColor: opts.iconColor || "textMuted"
      };
      if (opts.svg) {
        icProps.svg = String(opts.svg);
      } else {
        icProps.name = String(opts.icon);
      }
      iconCell = h("Row", { width: 20, justify: "center", shrink: 0 }, h("Icon", icProps));
    }
    var rowProps = { fillWidth: true, height: 26, alignItems: "center", gap: 8 };
    if (opts.key != null) {
      rowProps.key = opts.key;
    }
    var valW = opts.valWidth != null ? opts.valWidth : 34;
    return h("Row", rowProps,
      h("Text", {
        width: opts.labelWidth || 52,
        fontSize: 13,
        fontWeight: opts.active ? 600 : 500,
        singleLine: true
      }, String(opts.label || "")),
      iconCell,
      opts.tag != null && opts.tag !== ""
        ? h("Text", {
            width: opts.tagWidth || 32,
            fontSize: 11,
            fontWeight: 500,
            textColor: opts.tagColor || "accent",
            fontFeatures: "tnum",
            singleLine: true
          }, String(opts.tag))
        : null,
      h("Text", {
        width: valW,
        fontSize: 12.5,
        textColor: "textMuted",
        textAlign: "end",
        fontFeatures: "tnum",
        singleLine: true
      }, String(opts.lowLabel != null ? opts.lowLabel : (opts.low != null ? opts.low : ""))),
      rangeBar({
        min: opts.min,
        max: opts.max,
        low: opts.low,
        high: opts.high,
        color: opts.color || "accent",
        toColor: opts.toColor,
        height: opts.barHeight || 4,
        trackColor: opts.trackColor
      }),
      h("Text", {
        width: valW,
        fontSize: 12.5,
        fontWeight: 600,
        textAlign: "end",
        fontFeatures: "tnum",
        singleLine: true
      }, String(opts.highLabel != null ? opts.highLabel : (opts.high != null ? opts.high : "")))
    );
  }

  function staleError(message) {
    if (!message) {
      return null;
    }
    return h("Row", {
      fillWidth: true,
      gap: 6,
      alignItems: "center",
      padding: [6, 8],
      radius: 8,
      background: "dangerSurface"
    },
      h("Icon", { name: "alert-circle", fontSize: 12, width: 12, height: 12, shrink: 0, textColor: "danger" }),
      h("Text", { fontSize: 12, textColor: "danger", wrap: true, shrink: 1 }, String(message))
    );
  }

  function header(opts) {
    opts = opts || {};
    var leftIcon = null;
    if (opts.icon) {
      leftIcon = h("Box", {
        width: 30,
        height: 30,
        radius: 9,
        background: opts.iconBg || "accentSurface",
        alignItems: "center",
        justify: "center",
        shrink: 0
      }, h("Icon", {
        name: opts.icon,
        fontSize: 15,
        textColor: opts.iconColor || "accent"
      }));
    }
    var titleCol = h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 1 },
      h("Text", { fontSize: 14, fontWeight: 650, singleLine: true, minWidth: 0 }, String(opts.title || "")),
      opts.subtitle ? h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true, minWidth: 0 }, String(opts.subtitle)) : null
    );
    var rightItems = [];
    if (opts.badge) {
      rightItems.push(badge(opts.badge, opts.badgeTone || "accent"));
    }
    if (Array.isArray(opts.actions)) {
      for (var i = 0; i < opts.actions.length; i++) {
        rightItems.push(opts.actions[i]);
      }
    }
    if (opts.onRefresh) {
      var rStatus = opts.refreshStatus || (opts.loading ? "loading" : "");
      var rTip = opts.refreshTip;
      if (!rTip) {
        if (rStatus === "loading") rTip = "Refreshing...";
        else if (rStatus === "ok") rTip = "Updated";
        else if (rStatus === "error") rTip = "Refresh failed";
        else rTip = "Refresh";
      }
      rightItems.push(iconButton({
        icon: "refresh-cw",
        tooltip: rTip,
        onClick: opts.onRefresh,
        status: rStatus,
        spin: !!opts.loading
      }));
    }
    return h("Row", { fillWidth: true, alignItems: "center", gap: 10 },
      leftIcon,
      titleCol,
      rightItems.length ? h("Row", { alignItems: "center", gap: 6, shrink: 0 }, rightItems) : null
    );
  }

  function metric(opts) {
    opts = opts || {};
    var fs = opts.fontSize || 26;
    var fw = opts.fontWeight || (fs >= 36 ? 300 : 650);
    var txtProps = {
      fontSize: fs,
      fontWeight: fw,
      fontFeatures: "tnum",
      font: opts.mono ? "mono" : undefined,
      textColor: opts.tone || "text",
      contentTransition: { numeric: true, down: !!opts.down },
      singleLine: true
    };
    if (opts.letterSpacing != null) {
      txtProps.letterSpacing = opts.letterSpacing;
    } else if (fs >= 36) {
      txtProps.letterSpacing = -1.5;
    }
    return h("Column", { gap: 2 },
      opts.label ? h("Text", { fontSize: 11, fontWeight: 500, textColor: "textMuted", singleLine: true }, String(opts.label)) : null,
      h("Row", { alignItems: "center", gap: 6 },
        h("Text", txtProps, String(opts.value == null ? "--" : opts.value)),
        opts.unit ? h("Text", { fontSize: 12, fontWeight: 500, textColor: "textMuted" }, String(opts.unit)) : null,
        opts.delta ? badge(opts.delta, opts.deltaTone || "accent") : null
      ),
      opts.sub ? h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true }, String(opts.sub)) : null
    );
  }

  var TILE_PRESETS = {
    pink:          { bg: "pastelPink",     border: "pastelPinkBorder",     wm: "pastelPinkInk",     vivid: false },
    rose:          { bg: "pastelPink",     border: "pastelPinkBorder",     wm: "pastelPinkInk",     vivid: false },
    cream:         { bg: "pastelCream",    border: "pastelCreamBorder",    wm: "pastelCreamInk",    vivid: false },
    amber:         { bg: "pastelCream",    border: "pastelCreamBorder",    wm: "pastelCreamInk",    vivid: false },
    yellow:        { bg: "pastelCream",    border: "pastelCreamBorder",    wm: "pastelCreamInk",    vivid: false },
    mint:          { bg: "pastelMint",     border: "pastelMintBorder",     wm: "pastelMintInk",     vivid: false },
    green:         { bg: "pastelMint",     border: "pastelMintBorder",     wm: "pastelMintInk",     vivid: false },
    lavender:      { bg: "pastelLavender", border: "pastelLavenderBorder", wm: "pastelLavenderInk", vivid: false },
    purple:        { bg: "pastelLavender", border: "pastelLavenderBorder", wm: "pastelLavenderInk", vivid: false },
    sky:           { bg: "pastelSky",      border: "pastelSkyBorder",      wm: "pastelSkyInk",      vivid: false },
    blue:          { bg: "pastelSky",      border: "pastelSkyBorder",      wm: "pastelSkyInk",      vivid: false },
    sand:          { bg: "pastelSand",     border: "pastelSandBorder",     wm: "pastelSandInk",     vivid: false },
    neutral:       { bg: "pastelSand",     border: "pastelSandBorder",     wm: "pastelSandInk",     vivid: false },
    "blue-vivid":  { gradient: { from: "vividBlueFrom",   to: "vividBlueTo",   angle: 145, oklab: true }, border: "vividBlueBorder",   wm: "#FFFFFF", vivid: true },
    "vivid-blue":  { gradient: { from: "vividBlueFrom",   to: "vividBlueTo",   angle: 145, oklab: true }, border: "vividBlueBorder",   wm: "#FFFFFF", vivid: true },
    "green-vivid": { gradient: { from: "vividGreenFrom",  to: "vividGreenTo",  angle: 145, oklab: true }, border: "vividGreenBorder",  wm: "#FFFFFF", vivid: true },
    "vivid-green": { gradient: { from: "vividGreenFrom",  to: "vividGreenTo",  angle: 145, oklab: true }, border: "vividGreenBorder",  wm: "#FFFFFF", vivid: true },
    "amber-vivid": { gradient: { from: "vividAmberFrom",  to: "vividAmberTo",  angle: 145, oklab: true }, border: "vividAmberBorder",  wm: "#FFFFFF", vivid: true },
    "vivid-amber": { gradient: { from: "vividAmberFrom",  to: "vividAmberTo",  angle: 145, oklab: true }, border: "vividAmberBorder",  wm: "#FFFFFF", vivid: true },
    "rose-vivid":  { gradient: { from: "vividRoseFrom",   to: "vividRoseTo",   angle: 145, oklab: true }, border: "vividRoseBorder",   wm: "#FFFFFF", vivid: true },
    "vivid-rose":  { gradient: { from: "vividRoseFrom",   to: "vividRoseTo",   angle: 145, oklab: true }, border: "vividRoseBorder",   wm: "#FFFFFF", vivid: true },
    "purple-vivid":{ gradient: { from: "vividPurpleFrom", to: "vividPurpleTo", angle: 145, oklab: true }, border: "vividPurpleBorder", wm: "#FFFFFF", vivid: true },
    "vivid-purple":{ gradient: { from: "vividPurpleFrom", to: "vividPurpleTo", angle: 145, oklab: true }, border: "vividPurpleBorder", wm: "#FFFFFF", vivid: true }
  };

  function resolveTilePreset(name) {
    if (!name) return null;
    var key = String(name).toLowerCase().trim();
    return TILE_PRESETS[key] || null;
  }

  function colorTile(opts) {
    opts = opts || {};
    var kids = [];
    for (var i = 1; i < arguments.length; i++) {
      var arg = arguments[i];
      if (Array.isArray(arg)) {
        flatten(arg, kids);
      } else if (arg !== null && arg !== undefined && arg !== false) {
        kids.push(arg);
      }
    }
    var preset = resolveTilePreset(opts.preset || opts.style);
    var isVivid = !!(preset && preset.vivid) || !!opts.vivid;
    var radius = opts.radius != null ? opts.radius : 14;

    var boxProps = {
      radius: radius,
      clip: true
    };
    if (opts.key != null) boxProps.key = opts.key;
    if (opts.fillWidth) boxProps.fillWidth = true;
    if (opts.fillHeight) boxProps.fillHeight = true;
    if (opts.fill) boxProps.fill = true;
    if (opts.grow != null) boxProps.grow = opts.grow;
    if (opts.shrink != null) boxProps.shrink = opts.shrink;
    if (opts.basis != null) boxProps.basis = opts.basis;
    if (opts.width != null) boxProps.width = opts.width;
    if (opts.height != null) boxProps.height = opts.height;
    if (opts.minWidth != null) boxProps.minWidth = opts.minWidth;
    if (opts.minHeight != null) boxProps.minHeight = opts.minHeight;
    if (opts.maxWidth != null) boxProps.maxWidth = opts.maxWidth;
    if (opts.maxHeight != null) boxProps.maxHeight = opts.maxHeight;
    if (opts.shadow != null) boxProps.shadow = opts.shadow;
    if (opts.tooltip) boxProps.tooltip = String(opts.tooltip);
    if (opts.onClick) boxProps.onClick = opts.onClick;
    if (opts.hover) boxProps.hover = opts.hover;
    if (opts.pressed) boxProps.pressed = opts.pressed;
    if (opts.rawColor) boxProps.rawColor = true;
    if (opts.adaptColors === false) boxProps.adaptColors = false;

    if (opts.gradient) {
      boxProps.gradient = opts.gradient;
    } else if (opts.background) {
      boxProps.background = opts.background;
    } else if (preset && preset.gradient) {
      boxProps.gradient = preset.gradient;
    } else if (preset && preset.bg) {
      boxProps.background = preset.bg;
    } else {
      boxProps.background = "pastelSand";
    }

    var bordered = opts.bordered !== false;
    var borderCol = opts.borderColor || (preset && preset.border) || (bordered ? "border" : "");
    if (bordered && borderCol) {
      boxProps.borderWidth = opts.borderWidth != null ? opts.borderWidth : 1;
      boxProps.borderColor = borderCol;
    } else if (opts.borderWidth != null && opts.borderWidth > 0) {
      boxProps.borderWidth = opts.borderWidth;
      if (borderCol) boxProps.borderColor = borderCol;
    }

    var wmNode = null;
    if (opts.watermarkSvg || opts.watermarkIcon) {
      var wmSize = opts.watermarkSize != null ? opts.watermarkSize : 54;
      var wmColor = opts.watermarkColor || (preset && preset.wm) || (isVivid ? "#FFFFFF" : "accent");
      var wmOpacity = opts.watermarkOpacity != null ? opts.watermarkOpacity : (isVivid ? 0.20 : 0.20);
      var wmBoxProps = {
        absolute: true,
        opacity: wmOpacity
      };
      if (opts.watermarkTop != null) wmBoxProps.top = opts.watermarkTop;
      if (opts.watermarkLeft != null) wmBoxProps.left = opts.watermarkLeft;
      if (opts.watermarkTop == null && opts.watermarkBottom == null) {
        wmBoxProps.bottom = -8;
      } else if (opts.watermarkBottom != null) {
        wmBoxProps.bottom = opts.watermarkBottom;
      }
      if (opts.watermarkLeft == null && opts.watermarkRight == null) {
        wmBoxProps.right = -6;
      } else if (opts.watermarkRight != null) {
        wmBoxProps.right = opts.watermarkRight;
      }
      if (opts.watermarkRotate != null && opts.watermarkRotate !== 0) {
        wmBoxProps.rotate = opts.watermarkRotate;
      }
      var wmIconProps = {
        size: wmSize,
        width: wmSize,
        height: wmSize,
        textColor: wmColor,
        rawColor: true
      };
      if (opts.watermarkSvg) {
        wmIconProps.svg = String(opts.watermarkSvg);
      } else {
        wmIconProps.name = String(opts.watermarkIcon);
      }
      wmNode = h("Box", wmBoxProps, h("Icon", wmIconProps));
    }

    var pad = opts.padding != null ? opts.padding : [10, 12];
    var isHoriz = opts.layout === "horizontal" || opts.direction === "horizontal";

    if (kids.length > 0) {
      var innerType = isHoriz ? "Row" : "Column";
      var innerProps = {
        fillWidth: true,
        padding: pad,
        gap: opts.gap != null ? opts.gap : (isHoriz ? 10 : 4)
      };
      if (opts.alignItems) innerProps.alignItems = opts.alignItems;
      if (opts.justify) innerProps.justify = opts.justify;
      return h("Box", boxProps, wmNode, h(innerType, innerProps, kids));
    }

    var fg = opts.textColor || (isVivid ? "#FFFFFF" : "text");
    var subFg = opts.subColor || (isVivid ? "rgba(255,255,255,0.84)" : "textMuted");
    var kickerFg = opts.kickerColor || (isVivid ? "rgba(255,255,255,0.88)" : "textMuted");
    var valSize = opts.valueSize || opts.fontSize || 19;
    var rawText = isVivid || !!opts.rawColor;

    var headNode = null;
    if (opts.kicker || opts.dot || opts.icon || opts.badge) {
      headNode = h("Row", { fillWidth: true, alignItems: "center", gap: 5 },
        opts.dot ? dot(opts.dot, !!opts.pulse, 6) : null,
        opts.icon ? h("Icon", { name: opts.icon, fontSize: 12, width: 12, height: 12, shrink: 0, textColor: kickerFg, rawColor: rawText }) : null,
        opts.kicker ? h("Text", { fontSize: 11.5, fontWeight: 600, textColor: kickerFg, singleLine: true, grow: 1, shrink: 1, rawColor: rawText }, String(opts.kicker)) : null,
        opts.badge ? badge(opts.badge, opts.badgeTone || "accent") : null
      );
    }

    var valNode = (opts.value !== undefined && opts.value !== null)
      ? h("Row", { alignItems: "end", gap: 3 },
          h("Text", {
            fontSize: valSize,
            fontWeight: 700,
            letterSpacing: valSize >= 24 ? -0.8 : -0.4,
            fontFeatures: "tnum",
            font: opts.mono ? "mono" : undefined,
            textColor: opts.tone || fg,
            singleLine: true,
            rawColor: rawText
          }, String(opts.value)),
          opts.unit ? h("Text", {
            fontSize: 11,
            fontWeight: 600,
            padding: [0, 0, 2, 0],
            textColor: subFg,
            singleLine: true,
            rawColor: rawText
          }, String(opts.unit)) : null
        )
      : null;

    var labelNode = opts.label
      ? h("Text", { fontSize: 11.5, fontWeight: 600, textColor: fg, singleLine: true, rawColor: rawText }, String(opts.label))
      : null;
    var subNode = opts.sub
      ? h("Text", { fontSize: 10.5, textColor: subFg, singleLine: true, rawColor: rawText }, String(opts.sub))
      : null;

    if (isHoriz) {
      return h("Box", boxProps,
        wmNode,
        h("Row", { fillWidth: true, padding: pad, alignItems: "center", gap: opts.gap != null ? opts.gap : 10 },
          valNode,
          h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 2 },
            headNode,
            labelNode,
            subNode
          )
        )
      );
    }

    return h("Box", boxProps,
      wmNode,
      h("Column", { fillWidth: true, padding: pad, gap: opts.gap != null ? opts.gap : 2 },
        headNode,
        valNode,
        labelNode,
        subNode
      )
    );
  }

  function tileGrid(items, colsOrOpts, opts) {
    items = Array.isArray(items) ? items : [];
    var cols = 2;
    var cfg = opts || {};
    if (typeof colsOrOpts === "number" && colsOrOpts > 0) {
      cols = colsOrOpts;
    } else if (colsOrOpts && typeof colsOrOpts === "object") {
      cfg = colsOrOpts;
      if (cfg.cols > 0) cols = cfg.cols;
      else if (cfg.columns > 0) cols = cfg.columns;
    }
    var gap = cfg.gap != null ? cfg.gap : 8;
    var rows = [];
    for (var i = 0; i < items.length; i += cols) {
      var cells = [];
      for (var c = 0; c < cols; c++) {
        var it = items[i + c];
        if (!it) {
          cells.push(h("Box", { grow: 1, shrink: 1, basis: 0, minWidth: 0 }));
          continue;
        }
        var merged = Object.assign({
          grow: 1,
          shrink: 1,
          basis: 0,
          minWidth: 0
        }, cfg.tileProps || {}, it);
        if (cfg.radius != null && it.radius == null) merged.radius = cfg.radius;
        if (cfg.layout && !it.layout) merged.layout = cfg.layout;
        cells.push(colorTile(merged));
      }
      rows.push(h("Row", { fillWidth: true, gap: gap, alignItems: "stretch" }, cells));
    }
    return h("Column", { fillWidth: true, gap: gap }, rows);
  }

  function statGrid(items, cols, opts) {
    items = Array.isArray(items) ? items : [];
    cols = cols && cols > 0 ? cols : 2;
    opts = opts || {};
    var bordered = !!opts.bordered;
    var gap = opts.gap != null ? opts.gap : 8;
    var rows = [];
    for (var i = 0; i < items.length; i += cols) {
      var cells = [];
      for (var c = 0; c < cols; c++) {
        var it = items[i + c];
        if (!it) {
          cells.push(h("Box", { grow: 1, shrink: 1, basis: 0, minWidth: 0 }));
          continue;
        }
        var hasCustomTile = !!(it.preset || it.background || it.gradient || it.watermarkIcon || it.watermarkSvg || opts.preset);
        if (hasCustomTile) {
          var tileOpts = Object.assign({
            grow: 1,
            shrink: 1,
            basis: 0,
            minWidth: 0,
            radius: opts.radius != null ? opts.radius : 14
          }, opts.preset ? { preset: opts.preset } : {}, it);
          cells.push(colorTile(tileOpts));
          continue;
        }
        var head = h("Row", { fillWidth: true, alignItems: "center", gap: 5 },
          it.dot ? dot(it.dot, !!it.pulse, 6) : null,
          it.icon ? h("Icon", { name: it.icon, fontSize: 12, textColor: it.tone || "textMuted" }) : null,
          h("Text", { fontSize: 11, fontWeight: 500, textColor: "textMuted", singleLine: true, grow: 1, shrink: 1 }, String(it.label || ""))
        );
        var valRow = h("Row", { alignItems: "center", gap: 4 },
          h("Text", {
            fontSize: 16,
            fontWeight: 650,
            fontFeatures: "tnum",
            font: it.mono ? "mono" : undefined,
            textColor: it.tone || "text",
            singleLine: true
          }, String(it.value == null ? "--" : it.value)),
          it.unit ? h("Text", { fontSize: 11, textColor: "textMuted" }, String(it.unit)) : null
        );
        var cellProps = {
          grow: 1,
          shrink: 1,
          basis: 0,
          minWidth: 0,
          background: bordered ? "surfaceCard" : "surfaceSubtle",
          radius: opts.radius != null ? opts.radius : (bordered ? 11 : 10),
          padding: [9, 10],
          gap: 3
        };
        if (bordered) {
          cellProps.borderWidth = 1;
          cellProps.borderColor = "border";
        }
        if (it.onClick) {
          cellProps.onClick = it.onClick;
        }
        cells.push(h("Column", cellProps,
          head,
          valRow,
          it.sub ? h("Text", { fontSize: 10, textColor: "textMuted", singleLine: true }, String(it.sub)) : null
        ));
      }
      rows.push(h("Row", { fillWidth: true, gap: gap, alignItems: "stretch" }, cells));
    }
    return h("Column", { fillWidth: true, gap: gap }, rows);
  }

  function kv(label, value, opts) {
    opts = opts || {};
    return h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
      h("Text", { fontSize: 12, textColor: "textMuted", grow: 1, shrink: 1, singleLine: true }, String(label || "")),
      opts.badge ? badge(opts.badge, opts.badgeTone || "accent") : null,
      h("Text", {
        fontSize: 12,
        fontWeight: 600,
        fontFeatures: "tnum",
        font: opts.mono ? "mono" : undefined,
        textColor: opts.valueColor || "text",
        singleLine: true
      }, String(value == null ? "--" : value))
    );
  }

  function empty(opts) {
    opts = opts || {};
    return h("Column", { grow: 1, fillWidth: true, alignItems: "center", justify: "center", gap: 8, padding: [20, 12] },
      opts.icon ? h("Box", {
        width: 36,
        height: 36,
        radius: 10,
        background: "surfaceSubtle",
        alignItems: "center",
        justify: "center"
      }, h("Icon", { name: opts.icon, fontSize: 18, textColor: "textMuted" })) : null,
      h("Text", { fontSize: 13, fontWeight: 600, textAlign: "center" }, String(opts.title || "Nothing yet")),
      opts.subtitle ? h("Text", { fontSize: 11, textColor: "textMuted", textAlign: "center", wrap: true }, String(opts.subtitle)) : null,
      (opts.actionLabel && opts.onAction) ? h("Button", { variant: "primary", onClick: opts.onAction }, String(opts.actionLabel)) : null
    );
  }

  var SKELETON_VARIANTS = {
    lines: "lines",
    card: "card",
    list: "list",
    grid: "grid",
    hero: "hero",
    weather: "hero",
    article: "article",
    reply: "reply",
    comment: "comment",
    feedrow: "feedRow",
    post: "post",
    feedcard: "feedCard",
    thread: "thread",
    detail: "detail",
    split: "split",
    table: "table",
    colorcard: "colorCard",
    cardrail: "cardRail",
    gallery: "gallery"
  };

  function skeleton(spec, countOrOpts) {
    var props = {};
    if (spec && typeof spec === "object" && !Array.isArray(spec)) {
      props = Object.assign({}, spec);
      if (typeof countOrOpts === "number" && countOrOpts > 0 && props.count == null) {
        props.count = countOrOpts;
      } else if (countOrOpts && typeof countOrOpts === "object" && !Array.isArray(countOrOpts)) {
        props = Object.assign(props, countOrOpts);
      }
      if (typeof props.variant === "string") {
        var normObj = SKELETON_VARIANTS[props.variant.toLowerCase().trim()];
        if (normObj) props.variant = normObj;
      }
      return h("Skeleton", props);
    }
    if (typeof spec === "string") {
      var mapped = SKELETON_VARIANTS[spec.toLowerCase().trim()];
      if (mapped) {
        props.variant = mapped;
        if (typeof countOrOpts === "number" && countOrOpts > 0) {
          props.count = countOrOpts;
        } else if (countOrOpts && typeof countOrOpts === "object" && !Array.isArray(countOrOpts)) {
          props = Object.assign(props, countOrOpts);
          props.variant = mapped;
        }
        return h("Skeleton", props);
      }
      var parsed = Number(spec);
      if (isFinite(parsed) && parsed > 0) {
        props = { variant: "lines", count: parsed };
        if (countOrOpts && typeof countOrOpts === "object" && !Array.isArray(countOrOpts)) {
          props = Object.assign(props, countOrOpts);
        }
        return h("Skeleton", props);
      }
    }
    var n = (typeof spec === "number" && spec > 0) ? spec : 3;
    props = { variant: "lines", count: n };
    if (countOrOpts && typeof countOrOpts === "object" && !Array.isArray(countOrOpts)) {
      props = Object.assign(props, countOrOpts);
    }
    return h("Skeleton", props);
  }

  function footer(leftText) {
    var actions = [];
    for (var i = 1; i < arguments.length; i++) {
      if (arguments[i]) {
        actions.push(arguments[i]);
      }
    }
    return h("Row", { fillWidth: true, alignItems: "center", gap: 8 },
      h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", grow: 1, shrink: 1, singleLine: true }, String(leftText || "")),
      actions.length ? h("Row", { alignItems: "center", gap: 6, shrink: 0 }, actions) : null
    );
  }

  function commandDot(fieldRes, opts) {
    opts = opts || {};
    var pending = !!opts.pending;
    var r = fieldRes || {};
    var color = opts.color || r.color || opts.fallbackColor || "accent";
    if (pending && !opts.color) color = "accent";
    var anim = pending ? "dots" : (opts.animation != null ? String(opts.animation) : (r.animation || "none"));
    var variant = r.variant || "default";
    var size = opts.size || r.dotSize || 8;
    var count = opts.count || r.dotCount || 4;
    var speed = opts.speed || r.speed || 1;
    var animate = opts.animate !== false;

    if (!pending && variant === "badge") {
      var lbl = opts.label != null ? String(opts.label) : (r.statusLabel || r.formattedValue || r.label || "");
      return badge(lbl, color, {
        dot: true,
        dotAnimation: anim,
        dotCount: count,
        dotSpeed: speed
      });
    }
    return dotAnim({
      color: color,
      animation: anim,
      size: size,
      count: count,
      speed: speed,
      animate: animate
    });
  }

  function commandValue(fieldRes, opts) {
    opts = opts || {};
    if (!fieldRes) return null;
    var lbl = opts.label != null ? String(opts.label) : String(fieldRes.label || fieldRes.field || "");
    var tone = fieldRes.color || opts.fallbackColor || "text";
    var valText = String(fieldRes.formattedValue != null ? fieldRes.formattedValue : (fieldRes.value != null ? fieldRes.value : "--"));
    var variant = fieldRes.variant || "default";
    var anim = fieldRes.animation || "none";
    var statusChip = fieldRes.statusLabel ? badge(String(fieldRes.statusLabel), tone) : null;

    if (variant === "badge") {
      return h("Row", { alignItems: "center", gap: 6 },
        lbl && !opts.hideLabel ? h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true }, lbl) : null,
        badge(valText, tone, {
          dot: anim !== "none" && anim !== "",
          dotAnimation: anim,
          dotCount: fieldRes.dotCount || 4,
          dotSpeed: fieldRes.speed || 1
        }),
        statusChip
      );
    }

    if (variant === "matrix" || variant === "bar") {
      var pct = fieldRes.hasFill ? Math.max(0, Math.min(100, (fieldRes.fillFrac || 0) * 100)) : 65;
      return h("Column", { fillWidth: true, gap: 4 },
        h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
          lbl && !opts.hideLabel ? h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true }, lbl) : null,
          h("Spacer"),
          statusChip,
          h("Text", { fontSize: opts.fontSize || 15, fontWeight: 700, fontFeatures: "tnum", textColor: tone, singleLine: true }, valText)
        ),
        h("Progress", {
          value: pct,
          max: 100,
          style: variant === "matrix" ? "matrix" : "gradient",
          color: fieldRes.color || opts.fallbackColor || "accent",
          animate: anim !== "none" && anim !== "",
          height: variant === "matrix" ? 10 : 5
        })
      );
    }

    var inlineDot = (anim && anim !== "none") ? commandDot(fieldRes, { size: opts.dotSize || fieldRes.dotSize || 7 }) : null;
    return h("Row", { alignItems: "center", gap: 6 },
      inlineDot,
      lbl && !opts.hideLabel ? h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true }, lbl) : null,
      h("Text", { fontSize: opts.fontSize || 14, fontWeight: 600, fontFeatures: "tnum", textColor: tone, singleLine: true }, valText),
      statusChip
    );
  }

  function commandFieldStrip(resolvedCmd, opts) {
    opts = opts || {};
    if (!resolvedCmd || !resolvedCmd.fields) return null;
    var order = Array.isArray(resolvedCmd.order) ? resolvedCmd.order : Object.keys(resolvedCmd.fields);
    var excludePrimary = opts.excludePrimary !== false;
    var primaryKey = resolvedCmd.primaryField || "";
    var maxItems = opts.maxItems || 6;
    var cells = [];
    for (var i = 0; i < order.length; i++) {
      var key = order[i];
      if (excludePrimary && key === primaryKey) continue;
      var f = resolvedCmd.fields[key];
      if (!f || f.hidden) continue;
      var lbl = typeof opts.translateLabel === "function" ? opts.translateLabel(f.label || key) : (f.label || key);
      var fVal = String(f.formattedValue != null ? f.formattedValue : (f.value != null ? f.value : "--"));
      cells.push(h("Row", { key: key, alignItems: "center", gap: 5 },
        (f.animation && f.animation !== "none") ? commandDot(f, { size: 6 }) : null,
        h("Text", { fontSize: 11, textColor: "textMuted", singleLine: true }, lbl),
        h("Text", { fontSize: 12, fontWeight: 600, fontFeatures: "tnum", textColor: f.color || "text", singleLine: true }, fVal)
      ));
      if (cells.length >= maxItems) break;
    }
    if (cells.length === 0) return null;
    return h("Row", { fillWidth: true, gap: 12, wrap: true }, cells);
  }

  function createNav(initialRoute, initialParams) {
    var rootName = String(initialRoute || "index");
    var stack = [{ name: rootName, params: initialParams || {} }];
    function trigger() {
      if (typeof $metrix !== "undefined" && $metrix && typeof $metrix.invalidate === "function") {
        $metrix.invalidate();
      }
    }
    var nav = {
      push: function (name, params) {
        if (!name) return;
        stack.push({ name: String(name), params: params || {} });
        trigger();
      },
      pop: function () {
        if (stack.length <= 1) return false;
        stack.pop();
        trigger();
        return true;
      },
      replace: function (name, params) {
        if (!name) return;
        stack[stack.length - 1] = { name: String(name), params: params || {} };
        trigger();
      },
      reset: function (params) {
        stack = [{ name: rootName, params: params || {} }];
        trigger();
      },
      is: function (name) {
        return stack[stack.length - 1].name === String(name);
      }
    };
    Object.defineProperties(nav, {
      current: { get: function () { return stack[stack.length - 1]; } },
      name: { get: function () { return stack[stack.length - 1].name; } },
      params: { get: function () { return stack[stack.length - 1].params || {}; } },
      depth: { get: function () { return stack.length; } },
      canGoBack: { get: function () { return stack.length > 1; } },
      stack: { get: function () { return stack.slice(); } }
    });
    return nav;
  }

  function navBar(opts) {
    opts = opts || {};
    var backLabel = opts.backLabel != null ? String(opts.backLabel) : "";
    var title = opts.title != null ? String(opts.title) : "";
    var subtitle = opts.subtitle != null ? String(opts.subtitle) : "";
    var actions = Array.isArray(opts.actions) ? opts.actions : (opts.actions ? [opts.actions] : []);

    var backBtn = null;
    if (typeof opts.onBack === "function") {
      backBtn = h("Row", {
        alignItems: "center",
        gap: 2,
        height: 26,
        padding: backLabel ? [0, 6, 0, 2] : [0, 5, 0, 5],
        radius: 6,
        hover: { background: "surfaceHover" },
        pressed: { background: "surfacePressed" },
        tooltip: backLabel || "Back",
        onClick: opts.onBack
      },
        h("Icon", { name: "chevron-left", fontSize: 14, width: 14, height: 14, shrink: 0, textColor: "textMuted" }),
        backLabel ? h("Text", { fontSize: 12, fontWeight: 500, textColor: "textMuted", singleLine: true }, backLabel) : null
      );
    }

    var rowChildren = [];
    if (backBtn) rowChildren.push(backBtn);
    if (title) {
      rowChildren.push(h("Text", { fontSize: 13, fontWeight: 600, textColor: "text", singleLine: true, shrink: 1, minWidth: 0 }, title));
    }
    if (subtitle) {
      rowChildren.push(h("Text", { fontSize: 12, textColor: "textMuted", singleLine: true, shrink: 1 }, subtitle));
    }
    rowChildren.push(h("Spacer", {}));
    for (var i = 0; i < actions.length; i++) {
      if (actions[i]) rowChildren.push(actions[i]);
    }
    return h("Row", { fillWidth: true, alignItems: "center", gap: 6, height: 26 }, rowChildren);
  }

  function navRow(opts) {
    var merged = Object.assign({ chevron: true }, opts || {});
    return h("ListRow", merged);
  }

  // navPageHash folds a page signature down to a short stable token so scroll
  // positions can be remembered per page without keys growing with the params.
  function navPageHash(s) {
    var h = 2166136261;
    for (var i = 0; i < s.length; i++) {
      h ^= s.charCodeAt(i);
      h = (h * 16777619) >>> 0;
    }
    return h.toString(36);
  }

  function navPageKey(name, params) {
    var sig = "";
    try {
      sig = JSON.stringify(params || {});
    } catch (e) {
      sig = "";
    }
    if (!sig || sig === "{}") return "page:" + name;
    return "page:" + name + ":" + navPageHash(sig);
  }

  function navStack(nav, routes, opts) {
    opts = opts || {};
    routes = routes || {};
    var cur = nav && nav.current ? nav.current : { name: "index", params: {} };
    var curPageKey = navPageKey(cur.name, cur.params);
    var handler = routes[cur.name];
    if (typeof handler !== "function") {
      var keys = Object.keys(routes);
      if (keys.length > 0 && typeof routes[keys[0]] === "function") {
        handler = routes[keys[0]];
      }
    }
    var rendered = typeof handler === "function" ? handler(cur.params || {}, nav) : null;

    var children = [];
    var pageProps = {};
    if (rendered && typeof rendered === "object" && !rendered.type) {
      // Page descriptor: { title, subtitle, backLabel, actions, showNavBar, body, header }
      var showBar = rendered.showNavBar != null ? !!rendered.showNavBar : !!(nav && nav.canGoBack);
      if (rendered.header) {
        children.push(rendered.header);
      } else if (showBar) {
        children.push(navBar({
          title: rendered.title,
          subtitle: rendered.subtitle,
          backLabel: rendered.backLabel != null ? rendered.backLabel : (opts.backLabel != null ? opts.backLabel : ""),
          actions: rendered.actions,
          onBack: nav && nav.canGoBack ? function () { nav.pop(); } : null
        }));
        if (rendered.divider !== false) {
          children.push(h("Divider", {}));
        }
      }
      if (Array.isArray(rendered.body)) {
        for (var i = 0; i < rendered.body.length; i++) {
          if (rendered.body[i]) children.push(rendered.body[i]);
        }
      } else if (rendered.body) {
        children.push(rendered.body);
      }
      if (rendered.preferredWidth) pageProps.preferredWidth = rendered.preferredWidth;
      if (rendered.preferredHeight) pageProps.preferredHeight = rendered.preferredHeight;
      if (rendered.stableSize != null) pageProps.stableSize = !!rendered.stableSize;
      if (rendered.minHeight != null) pageProps.minHeight = rendered.minHeight;
      if (rendered.maxHeight != null) pageProps.maxHeight = rendered.maxHeight;
      if (rendered.dynamicHeight != null) pageProps.dynamicHeight = !!rendered.dynamicHeight;
      if (rendered.opacity != null) pageProps.opacity = rendered.opacity;
      if (rendered.backgroundTint != null) pageProps.backgroundTint = rendered.backgroundTint;
      if (rendered.blurRadius != null) pageProps.blurRadius = rendered.blurRadius;
    } else if (rendered) {
      children.push(rendered);
    }

    var shortcuts = Object.assign({}, opts.shortcuts || {});
    if (nav && nav.canGoBack && opts.escToBack !== false) {
      var doPop = function () { nav.pop(); };
      if (!shortcuts.Escape) shortcuts.Escape = doPop;
      if (!shortcuts.Back) shortcuts.Back = doPop;
    }

    var rootProps = Object.assign({
      preferredWidth: 300,
      padding: [10, 16, 16, 16],
      gap: 12,
      fillWidth: true,
      safeArea: true
    }, opts.containerProps || {}, pageProps);
    if (opts.preferredWidth) rootProps.preferredWidth = opts.preferredWidth;
    if (opts.preferredHeight) rootProps.preferredHeight = opts.preferredHeight;
    if (opts.stableSize != null) rootProps.stableSize = !!opts.stableSize;
    if (opts.minHeight != null) rootProps.minHeight = opts.minHeight;
    if (opts.maxHeight != null) rootProps.maxHeight = opts.maxHeight;
    if (opts.dynamicHeight != null) rootProps.dynamicHeight = !!opts.dynamicHeight;
    if (opts.opacity != null) rootProps.opacity = opts.opacity;
    if (opts.backgroundTint != null) rootProps.backgroundTint = opts.backgroundTint;
    if (opts.blurRadius != null) rootProps.blurRadius = opts.blurRadius;
    if (opts.padding != null) rootProps.padding = opts.padding;
    if (opts.gap != null) rootProps.gap = opts.gap;
    if (Object.keys(shortcuts).length > 0) {
      rootProps.shortcuts = shortcuts;
    }
    // The host reads this to keep one scroll position per page: a sub page
    // opens at its own offset and going back restores the previous one.
    rootProps.pageKey = curPageKey;
    rootProps.pageDepth = nav && nav.depth || 1;
    return h("Column", rootProps, children);
  }

  function worldMap(opts) {
    return h("WorldMap", Object.assign({
      height: 150,
      style: "dots",
      frameless: true,
      showDayNight: true,
      showCrosshair: true
    }, opts || {}));
  }

  function qrCode(opts) {
    if (typeof opts === "string") opts = { value: opts };
    return h("QRCode", Object.assign({
      size: 104,
      quietZone: 2,
      ec: "L"
    }, opts || {}));
  }

  function stampCard(opts) {
    var kids = [];
    for (var i = 1; i < arguments.length; i++) kids.push(arguments[i]);
    return h("StampCard", Object.assign({
      perforated: true,
      pattern: "guilloche",
      padding: 10,
      gap: 6
    }, opts || {}), kids);
  }

  function pixelGrid(opts) {
    var kids = [];
    for (var i = 1; i < arguments.length; i++) kids.push(arguments[i]);
    return h("PixelGrid", Object.assign({
      cellSize: 3,
      gap: 3,
      motion: "shimmer",
      fadeEdges: true,
      animate: true
    }, opts || {}), kids);
  }

  function segmented(opts) {
    return h("Segmented", Object.assign({}, opts || {}));
  }

  function textSegmented(opts) {
    return h("Segmented", Object.assign({ variant: "text", fillWidth: false }, opts || {}));
  }

  function radioGroup(opts) {
    return h("RadioGroup", Object.assign({}, opts || {}));
  }

  function switchControl(opts) {
    return h("Switch", Object.assign({}, opts || {}));
  }

  function stepper(opts) {
    return h("Stepper", Object.assign({}, opts || {}));
  }

  function chart(opts) {
    return h("Chart", Object.assign({}, opts || {}));
  }

  function trendChart(opts) {
    opts = opts || {};
    return h("Chart", Object.assign({
      type: "trend",
      height: 104,
      curve: "monotone",
      strokeWidth: 2,
      grid: "vertical",
      endDot: true,
      summary: true,
      legend: "auto",
      interactive: true
    }, opts));
  }

  function masterDetail(opts) {
    opts = opts || {};
    var props = Object.assign({}, opts);
    var sidebar = props.sidebar || null;
    var detail = props.detail || null;
    delete props.sidebar;
    delete props.detail;
    if (props.sidebarWidth == null) props.sidebarWidth = 300;
    if (props.collapseWidth == null) props.collapseWidth = 680;
    return h("Split", props, sidebar, detail);
  }

  function markdown(text, props) {
    return h("Markdown", Object.assign({ text: text == null ? "" : String(text) }, props || {}));
  }

  function richText(content, props) {
    if (Array.isArray(content)) {
      return h("RichText", Object.assign({ spans: content }, props || {}));
    }
    return h("RichText", Object.assign({ text: content == null ? "" : String(content) }, props || {}));
  }

  function gallery(items, props) {
    if (items && !Array.isArray(items) && typeof items === "object") {
      return h("Gallery", Object.assign({}, items, props || {}));
    }
    return h("Gallery", Object.assign({ items: Array.isArray(items) ? items : [] }, props || {}));
  }

  function list(itemsOrOpts, props) {
    if (Array.isArray(itemsOrOpts)) {
      return h("List", Object.assign({ items: itemsOrOpts }, props || {}));
    }
    return h("List", Object.assign({}, itemsOrOpts || {}, props || {}));
  }

  function collectionView(opts) {
    opts = opts || {};
    var props = Object.assign({}, opts);
    var gridView = props.gridView || null;
    var listView = props.listView || null;
    delete props.gridView;
    delete props.listView;
    if (gridView || listView) {
      return h("CollectionView", props, gridView, listView);
    }
    var kids = [];
    for (var i = 1; i < arguments.length; i++) kids.push(arguments[i]);
    return h("CollectionView", props, kids);
  }

  function cardGrid(itemsOrOpts, props) {
    if (Array.isArray(itemsOrOpts)) {
      return h("CardGrid", Object.assign({ items: itemsOrOpts }, props || {}));
    }
    var kids = [];
    for (var i = 1; i < arguments.length; i++) kids.push(arguments[i]);
    if (kids.length > 0) {
      return h("CardGrid", Object.assign({}, itemsOrOpts || {}), kids);
    }
    return h("CardGrid", Object.assign({}, itemsOrOpts || {}, props || {}));
  }

  function categoryRail(opts) {
    opts = opts || {};
    var props = Object.assign({}, opts);
    var kids = [];
    for (var i = 1; i < arguments.length; i++) {
      if (arguments[i] !== null && arguments[i] !== undefined && arguments[i] !== false) {
        kids.push(arguments[i]);
      }
    }
    if (Array.isArray(opts.sections)) {
      var cleanSections = [];
      var hasInlineContent = false;
      for (var s = 0; s < opts.sections.length; s++) {
        var sec = opts.sections[s];
        if (sec && typeof sec === "object" && (sec.content !== undefined || sec.body !== undefined)) {
          hasInlineContent = true;
          break;
        }
      }
      var inlineKids = [];
      for (var j = 0; j < opts.sections.length; j++) {
        var rawSec = opts.sections[j];
        if (!rawSec || typeof rawSec !== "object") {
          cleanSections.push(rawSec);
          if (hasInlineContent) inlineKids.push(h("Box", {}));
          continue;
        }
        var copy = Object.assign({}, rawSec);
        var content = copy.content !== undefined ? copy.content : copy.body;
        delete copy.content;
        delete copy.body;
        cleanSections.push(copy);
        if (hasInlineContent) {
          if (Array.isArray(content)) {
            inlineKids.push(h("Column", { fillWidth: true, gap: 12 }, content));
          } else if (content && typeof content === "object") {
            inlineKids.push(content);
          } else {
            inlineKids.push(h("Box", {}));
          }
        }
      }
      props.sections = cleanSections;
      if (hasInlineContent && kids.length === 0) {
        kids = inlineKids;
      }
    }
    return h("CategoryRail", props, kids);
  }

  function cardRail(itemsOrOpts, props) {
    if (Array.isArray(itemsOrOpts)) {
      return h("CardRail", Object.assign({ items: itemsOrOpts }, props || {}));
    }
    var kids = [];
    for (var i = 1; i < arguments.length; i++) kids.push(arguments[i]);
    if (kids.length > 0) {
      return h("CardRail", Object.assign({}, itemsOrOpts || {}), kids);
    }
    return h("CardRail", Object.assign({}, itemsOrOpts || {}, props || {}));
  }

  function keyValue(itemsOrOpts, props) {
    if (Array.isArray(itemsOrOpts)) {
      return h("KeyValue", Object.assign({ items: itemsOrOpts }, props || {}));
    }
    return h("KeyValue", Object.assign({}, itemsOrOpts || {}, props || {}));
  }

  function emptyState(opts) {
    return h("EmptyState", Object.assign({}, opts || {}));
  }

  function video(srcOrOpts, props) {
    if (srcOrOpts && typeof srcOrOpts === "object") {
      return h("Video", Object.assign({}, srcOrOpts, props || {}));
    }
    return h("Video", Object.assign({ src: srcOrOpts == null ? "" : String(srcOrOpts) }, props || {}));
  }

  function avatar(opts) {
    return h("Avatar", Object.assign({ size: 28, shape: "circle" }, opts || {}));
  }

  function popover(opts) {
    opts = opts || {};
    var props = Object.assign({}, opts);
    var trigger = props.trigger || null;
    var content = props.content || null;
    delete props.trigger;
    delete props.content;
    if (props.placement == null) props.placement = "bottom-end";
    return h("Popover", props, trigger, content);
  }

  function menu(itemsOrOpts, props) {
    if (Array.isArray(itemsOrOpts)) {
      var filtered = itemsOrOpts.filter(function (it) { return it !== null && it !== undefined && it !== false; });
      return h("Menu", Object.assign({ items: filtered }, props || {}));
    }
    var merged = Object.assign({}, itemsOrOpts || {}, props || {});
    if (Array.isArray(merged.items)) {
      merged.items = merged.items.filter(function (it) { return it !== null && it !== undefined && it !== false; });
    }
    return h("Menu", merged);
  }

  function pagination(opts) {
    return h("Pagination", Object.assign({ mode: "pagination", page: 1 }, opts || {}));
  }

  function isEmptyValue(data) {
    if (data == null || data === "") return true;
    if (Array.isArray(data)) return data.length === 0;
    return typeof data === "object" && Object.keys(data).length === 0;
  }

  function formatErrorText(err) {
    if (!err) return "";
    if (typeof err === "string") return err;
    if (typeof err === "object") {
      var msg = err.message || err.error || err.detail || "";
      if (err.status && msg && String(msg).indexOf(String(err.status)) === -1) {
        return String(msg) + " (" + err.status + ")";
      }
      if (msg) return String(msg);
      if (err.status) return "HTTP " + err.status;
      if (err.kind) return String(err.kind);
    }
    return String(err);
  }

  function normalizeMediaItems(rawMedia) {
    if (!Array.isArray(rawMedia)) return [];
    var out = [];
    for (var i = 0; i < rawMedia.length; i++) {
      var m = rawMedia[i];
      if (!m) continue;
      if (typeof m === "string") {
        if (m.trim()) out.push(m);
      } else if (typeof m === "object") {
        var src = m.src || m.url || m.thumb || "";
        if (src) {
          var item = Object.assign({}, m);
          if (!item.src) item.src = src;
          out.push(item);
        }
      }
    }
    return out;
  }

  function normalizeChoiceList(raw, defaultLabels) {
    if (!Array.isArray(raw)) return [];
    var out = [];
    for (var i = 0; i < raw.length; i++) {
      var entry = raw[i];
      if (entry == null || entry === false) continue;
      if (typeof entry === "string" || typeof entry === "number") {
        var val = String(entry);
        var lbl = (defaultLabels && defaultLabels[val]) ? defaultLabels[val] : val;
        out.push({ value: val, label: lbl });
      } else if (typeof entry === "object") {
        var v = entry.value != null ? String(entry.value) : (entry.id != null ? String(entry.id) : "");
        if (!v) continue;
        var l = entry.label != null ? String(entry.label) : (entry.title != null ? String(entry.title) : ((defaultLabels && defaultLabels[v]) ? defaultLabels[v] : v));
        var opt = { value: v, label: l };
        if (entry.description != null) opt.description = String(entry.description);
        if (entry.disabled) opt.disabled = true;
        out.push(opt);
      }
    }
    return out;
  }

  function asyncView(opts, content) {
    opts = opts || {};
    var src = (opts.source && typeof opts.source === "object") ? opts.source : null;
    var loading = opts.loading != null ? !!opts.loading : !!(src && src.loading);
    var refreshing = opts.refreshing != null ? !!opts.refreshing : !!(src && src.refreshing);
    var stale = opts.stale != null ? !!opts.stale : !!(src && src.stale);
    var error = opts.error !== undefined ? opts.error : (src ? src.error : null);
    var authRequired = opts.authRequired != null ? !!opts.authRequired : !!(error && typeof error === "object" && error.kind === "auth");
    var onRetry = typeof opts.onRetry === "function"
      ? opts.onRetry
      : (src && typeof src.refresh === "function" ? function () { return src.refresh({ force: true }); } : null);
    var onLogin = typeof opts.onLogin === "function"
      ? opts.onLogin
      : (src && typeof src.login === "function" ? function () { return src.login(); } : null);

    var hasSourceData = src ? !isEmptyValue(src.data) : false;
    var isEmpty = opts.empty != null ? !!opts.empty : (src ? !hasSourceData : false);
    var contentPresent = !(content === null || content === undefined || content === false || (Array.isArray(content) && content.length === 0));
    var hasExisting = opts.empty === false || stale || hasSourceData;
    var hasContent = hasExisting && contentPresent;

    if (loading && (isEmpty || !hasContent)) {
      if (isVDOMNode(opts.skeleton)) {
        return opts.skeleton;
      }
      var skSpec = opts.skeleton != null ? opts.skeleton : "lines";
      var skExtra = {};
      if (opts.skeletonCount != null) skExtra.count = opts.skeletonCount;
      if (opts.key != null) skExtra.key = opts.key;
      return skeleton(skSpec, Object.keys(skExtra).length > 0 ? skExtra : undefined);
    }

    var errMsg = formatErrorText(error);
    if (error && (isEmpty || !hasContent)) {
      var errProps = {
        icon: opts.errorIcon || (authRequired ? "lock" : "alert-circle"),
        title: opts.errorTitle || (authRequired ? "需要登录" : "加载失败"),
        description: errMsg || (authRequired ? "登录凭证已失效或未配置" : "请求未能完成，请稍后重试")
      };
      if (opts.compact) errProps.compact = true;
      if (opts.key != null) errProps.key = opts.key;
      if (authRequired && onLogin) {
        errProps.actionLabel = opts.errorActionLabel || "立即登录";
        errProps.actionVariant = "primary";
        errProps.onAction = onLogin;
      } else if (onRetry) {
        errProps.actionLabel = opts.errorActionLabel || "重试";
        errProps.actionVariant = "soft";
        errProps.onAction = onRetry;
      }
      return h("EmptyState", errProps);
    }

    if (isEmpty) {
      if (isVDOMNode(opts.emptyState)) {
        return opts.emptyState;
      }
      var esProps = Object.assign({
        icon: "inbox",
        title: "暂无内容"
      }, (opts.emptyState && typeof opts.emptyState === "object") ? opts.emptyState : {});
      if (opts.compact && esProps.compact == null) esProps.compact = true;
      if (opts.key != null && esProps.key == null) esProps.key = opts.key;
      return h("EmptyState", esProps);
    }

    var resolved = typeof content === "function" ? content() : content;
    var refreshPill = null;
    if (refreshing) {
      refreshPill = h("Row", {
        alignItems: "center",
        gap: 6,
        padding: [4, 10],
        radius: 999,
        background: "accentSurface"
      },
        dot("accent", "pulse", 6),
        h("Text", { fontSize: 11, fontWeight: 500, textColor: "accent", singleLine: true }, String(opts.refreshingText || "刷新中…"))
      );
    }

    var errorBanner = null;
    if (error) {
      var bannerBg = authRequired ? "warningSurface" : "dangerSurface";
      var bannerFg = authRequired ? "warning" : "danger";
      var bannerIcon = authRequired ? "lock" : "alert-circle";
      errorBanner = h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 6,
        padding: [6, 8],
        radius: 8,
        background: bannerBg
      },
        h("Icon", { name: bannerIcon, fontSize: 12, width: 12, height: 12, shrink: 0, textColor: bannerFg }),
        h("Text", { grow: 1, shrink: 1, fontSize: 11.5, textColor: bannerFg, wrap: true }, errMsg || (authRequired ? "登录凭证已失效" : "刷新失败，当前显示缓存数据")),
        (authRequired && onLogin) ? h("Button", { variant: "primary", onClick: onLogin }, String(opts.errorActionLabel || "立即登录")) : null,
        onRetry ? h("Button", { variant: authRequired ? "ghost" : "soft", onClick: onRetry }, String(opts.retryLabel || "重试")) : null
      );
    }

    var colProps = {
      fillWidth: true,
      gap: opts.gap != null ? opts.gap : 8
    };
    if (opts.key != null) colProps.key = opts.key;
    return h("Column", colProps, refreshPill, errorBanner, resolved);
  }

  function postCard(post, opts) {
    post = post || {};
    opts = opts || {};
    var compact = !!(opts.compact || post.compact);
    var selected = opts.selected != null ? !!opts.selected : !!post.selected;
    var preset = resolveTilePreset(post.preset || opts.preset);
    var isVivid = !!(preset && preset.vivid);
    var fg = isVivid && !selected ? "#FFFFFF" : "text";
    var mutedFg = isVivid && !selected ? "rgba(255,255,255,0.82)" : "textMuted";
    var rawText = isVivid && !selected;

    var cardProps = {
      fillWidth: true,
      radius: opts.radius != null ? opts.radius : (compact ? 10 : 12),
      padding: opts.padding != null ? opts.padding : (compact ? [9, 10] : [12, 14]),
      gap: opts.gap != null ? opts.gap : (compact ? 6 : 8),
      borderWidth: 1
    };
    if (selected) {
      cardProps.background = "accentSurface";
      cardProps.borderColor = "accent";
    } else if (preset && preset.gradient) {
      cardProps.gradient = preset.gradient;
      cardProps.borderColor = preset.border || "border";
    } else if (preset && preset.bg) {
      cardProps.background = preset.bg;
      cardProps.borderColor = preset.border || "border";
    } else {
      cardProps.background = "surfaceCard";
      cardProps.borderColor = "border";
    }
    if (post.key != null) cardProps.key = post.key;
    else if (opts.key != null) cardProps.key = opts.key;

    var onClick = typeof post.onClick === "function" ? post.onClick : (typeof opts.onClick === "function" ? opts.onClick : null);
    if (onClick) {
      cardProps.onClick = onClick;
      cardProps.hover = { background: selected ? "accentSurface" : "surfaceHover" };
      cardProps.pressed = { background: "surfacePressed" };
    }

    var hasAuthorRow = !!(post.author || post.avatar || post.role || post.isOP || post.pinned || post.badge || post.timestamp || post.unread);
    var authorRow = null;
    if (hasAuthorRow) {
      authorRow = h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        (post.avatar || post.author) ? h("Avatar", {
          src: post.avatar || "",
          name: post.author || "",
          size: compact ? 22 : 28,
          shape: "circle"
        }) : null,
        post.unread ? dot("accent", false, 6) : null,
        post.author ? h("Text", {
          fontSize: compact ? 11.5 : 12.5,
          fontWeight: 600,
          textColor: fg,
          rawColor: rawText,
          singleLine: true,
          shrink: 1
        }, String(post.author)) : null,
        (post.role || post.isOP) ? badge(post.role || "OP", post.roleTone || "accent", { fontSize: 10 }) : null,
        post.pinned ? badge(opts.pinnedLabel || "置顶", "warning", { fontSize: 10 }) : null,
        post.badge ? badge(post.badge, post.badgeTone || "accent", { fontSize: 10 }) : null,
        h("Spacer"),
        post.timestamp ? h("Text", {
          fontSize: 11,
          fontFeatures: "tnum",
          textColor: mutedFg,
          rawColor: rawText,
          singleLine: true,
          shrink: 0
        }, String(post.timestamp)) : null
      );
    }

    var titleNode = post.title ? h("Text", {
      fontSize: compact ? 13 : 14.5,
      fontWeight: 650,
      textColor: fg,
      rawColor: rawText,
      wrap: true,
      lineHeight: 1.35
    }, String(post.title)) : null;

    var bodyText = post.excerpt != null ? post.excerpt : post.body;
    var excerptNode = (bodyText != null && String(bodyText) !== "") ? h("Text", {
      fontSize: compact ? 12 : 13,
      textColor: mutedFg,
      rawColor: rawText,
      wrap: true,
      lineHeight: 1.45
    }, String(bodyText)) : null;

    var tagsRow = null;
    if (Array.isArray(post.tags) && post.tags.length > 0) {
      var maxTags = opts.maxTags != null ? opts.maxTags : 4;
      var tagNodes = [];
      for (var t = 0; t < post.tags.length && tagNodes.length < maxTags; t++) {
        var tg = post.tags[t];
        if (!tg) continue;
        if (typeof tg === "string") {
          tagNodes.push(badge(tg, "neutral", { fontSize: 10 }));
        } else if (typeof tg === "object") {
          var tLabel = tg.label != null ? tg.label : (tg.text != null ? tg.text : "");
          if (tLabel) tagNodes.push(badge(String(tLabel), tg.tone || "neutral", { fontSize: 10 }));
        }
      }
      if (tagNodes.length > 0) {
        tagsRow = h("Row", { fillWidth: true, gap: 5, wrap: true }, tagNodes);
      }
    }

    var mediaNode = null;
    var normMedia = normalizeMediaItems(post.media);
    if (normMedia.length > 0) {
      var maxMedia = opts.maxMedia != null ? opts.maxMedia : (compact ? 3 : 6);
      var galProps = {
        items: normMedia,
        layout: compact ? "strip" : "grid",
        maxItems: maxMedia,
        aspectRatio: "4:3",
        gap: "xs",
        radius: 8,
        showCaptions: false,
        lightbox: opts.lightbox !== false
      };
      if (compact) {
        galProps.height = opts.mediaHeight || 64;
      } else {
        galProps.columns = Math.max(1, Math.min(3, normMedia.length));
      }
      if (opts.auth || post.auth) galProps.auth = opts.auth || post.auth;
      mediaNode = h("Gallery", galProps);
    }

    var statsRow = null;
    if (Array.isArray(post.stats) && post.stats.length > 0) {
      var statNodes = [];
      for (var s = 0; s < post.stats.length; s++) {
        var st = post.stats[s];
        if (!st || typeof st !== "object") continue;
        var stColor = st.tone || mutedFg;
        statNodes.push(h("Row", { alignItems: "center", gap: 4 },
          st.icon ? h("Icon", { name: String(st.icon), fontSize: 12, width: 12, height: 12, shrink: 0, textColor: stColor, rawColor: rawText && !st.tone }) : null,
          h("Text", {
            fontSize: 11.5,
            fontWeight: 500,
            fontFeatures: "tnum",
            textColor: stColor,
            rawColor: rawText && !st.tone,
            singleLine: true
          }, String(st.value != null ? st.value : "")),
          st.label ? h("Text", { fontSize: 11, textColor: mutedFg, rawColor: rawText, singleLine: true }, String(st.label)) : null
        ));
      }
      if (statNodes.length > 0) {
        statsRow = h("Row", { fillWidth: true, alignItems: "center", gap: compact ? 10 : 14, wrap: true }, statNodes);
      }
    }

    return h("Column", cardProps, authorRow, titleNode, excerptNode, tagsRow, mediaNode, statsRow);
  }

  function commentList(comments, opts) {
    comments = Array.isArray(comments) ? comments : [];
    opts = opts || {};
    var compact = !!opts.compact;

    var headerNode = null;
    if (opts.title || opts.totalCount != null) {
      var total = opts.totalCount != null ? opts.totalCount : comments.length;
      headerNode = h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        opts.title ? h("Text", { fontSize: 13, fontWeight: 650, textColor: "text", singleLine: true }, String(opts.title)) : null,
        badge(String(total), "neutral", { fontSize: 10 })
      );
    }

    var rootProps = { fillWidth: true, gap: compact ? 6 : 8 };
    if (opts.key != null) rootProps.key = opts.key;

    if (opts.loading && comments.length === 0) {
      return h("Column", rootProps,
        headerNode,
        skeleton({ variant: "comment", count: opts.skeletonCount || 3 })
      );
    }

    if (comments.length === 0) {
      return h("Column", rootProps,
        headerNode,
        h("EmptyState", {
          icon: opts.emptyIcon || "message-square",
          title: opts.emptyTitle || "暂无评论",
          description: opts.emptyDescription || "还没有人发表回复",
          compact: true
        })
      );
    }

    var items = [];
    for (var i = 0; i < comments.length; i++) {
      var c = comments[i];
      if (!c || typeof c !== "object") continue;

      var cHeader = h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        (c.avatar || c.author) ? h("Avatar", {
          src: c.avatar || "",
          name: c.author || "",
          size: compact ? 22 : 26,
          shape: "circle"
        }) : null,
        c.author ? h("Text", { fontSize: compact ? 11.5 : 12.5, fontWeight: 600, textColor: "text", singleLine: true, shrink: 1 }, String(c.author)) : null,
        c.isOP ? badge("OP", "accent", { fontSize: 10 }) : null,
        c.role ? badge(c.role, c.roleTone || "neutral", { fontSize: 10 }) : null,
        c.floor != null ? h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", singleLine: true }, "#" + c.floor) : null,
        h("Spacer"),
        c.timestamp ? h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", singleLine: true, shrink: 0 }, String(c.timestamp)) : null
      );

      var quoteNode = null;
      if (c.quote && typeof c.quote === "object" && (c.quote.text || c.quote.author)) {
        quoteNode = h("Row", {
          fillWidth: true,
          alignItems: "stretch",
          gap: 8,
          padding: [6, 8],
          radius: 6,
          background: "surfaceSubtle"
        },
          h("Box", { width: 2, radius: 1, background: "accent", shrink: 0 }),
          h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 2 },
            c.quote.author ? h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted", singleLine: true }, String(c.quote.author)) : null,
            c.quote.text ? h("Text", { fontSize: 11.5, textColor: "textMuted", wrap: true }, String(c.quote.text)) : null
          )
        );
      }

      var bodyNode = (c.body != null && String(c.body) !== "")
        ? h("Text", { fontSize: compact ? 12 : 13, textColor: "text", wrap: true, lineHeight: 1.45 }, String(c.body))
        : null;

      var cMediaNode = null;
      var normCMedia = normalizeMediaItems(c.media);
      if (normCMedia.length > 0) {
        var cGalProps = {
          items: normCMedia,
          layout: "strip",
          height: compact ? 56 : 72,
          maxItems: 4,
          gap: "xs",
          radius: 6,
          showCaptions: false,
          lightbox: opts.lightbox !== false
        };
        if (opts.auth || c.auth) cGalProps.auth = opts.auth || c.auth;
        cMediaNode = h("Gallery", cGalProps);
      }

      var replyFn = typeof c.onReplyClick === "function" ? c.onReplyClick : (typeof opts.onReplyClick === "function" ? opts.onReplyClick : null);
      var metaRow = null;
      if (c.likes != null || replyFn) {
        metaRow = h("Row", { fillWidth: true, alignItems: "center", gap: 10 },
          c.likes != null ? h("Row", { alignItems: "center", gap: 4 },
            h("Icon", { name: "thumbs-up", fontSize: 11, width: 11, height: 11, shrink: 0, textColor: "textMuted" }),
            h("Text", { fontSize: 11, fontFeatures: "tnum", textColor: "textMuted", singleLine: true }, String(c.likes))
          ) : null,
          h("Spacer"),
          replyFn ? h("Button", {
            variant: "ghost",
            onClick: (function (commentObj, fn) {
              return function () { return fn(commentObj); };
            })(c, replyFn)
          }, String(opts.replyLabel || "回复")) : null
        );
      }

      var subRepliesNode = null;
      var rawReplies = Array.isArray(c.replies) ? c.replies : [];
      var moreCount = Number(c.moreRepliesCount || 0);
      if (rawReplies.length > 0 || moreCount > 0) {
        var subNodes = [];
        for (var r = 0; r < rawReplies.length; r++) {
          var rep = rawReplies[r];
          if (!rep || typeof rep !== "object") continue;
          var repText = rep.text != null ? rep.text : (rep.body != null ? rep.body : "");
          subNodes.push(h("Column", { fillWidth: true, gap: 2 },
            h("Row", { fillWidth: true, alignItems: "center", gap: 5 },
              rep.author ? h("Text", { fontSize: 11.5, fontWeight: 600, textColor: "text", singleLine: true, shrink: 1 }, String(rep.author)) : null,
              rep.isOP ? badge("OP", "accent", { fontSize: 10 }) : null,
              rep.role ? badge(rep.role, rep.roleTone || "neutral", { fontSize: 10 }) : null,
              h("Spacer"),
              rep.timestamp ? h("Text", { fontSize: 10.5, fontFeatures: "tnum", textColor: "textMuted", singleLine: true, shrink: 0 }, String(rep.timestamp)) : null
            ),
            repText !== "" ? h("Text", { fontSize: 12, textColor: "textMuted", wrap: true, lineHeight: 1.4 }, String(repText)) : null
          ));
        }
        if (moreCount > 0) {
          var expandLabel = "查看其余 " + moreCount + " 条回复";
          var expandFn = typeof c.onExpandReplies === "function" ? c.onExpandReplies : (typeof opts.onExpandReplies === "function" ? (function (commentObj, fn) { return function () { return fn(commentObj); }; })(c, opts.onExpandReplies) : null);
          if (expandFn) {
            subNodes.push(h("Button", { variant: "ghost", onClick: expandFn }, expandLabel));
          } else {
            subNodes.push(h("Text", { fontSize: 11, fontWeight: 500, textColor: "accent" }, expandLabel));
          }
        }
        subRepliesNode = h("Row", {
          fillWidth: true,
          alignItems: "stretch",
          gap: 8,
          padding: [4, 0, 0, compact ? 10 : 14]
        },
          h("Box", { width: 2, radius: 1, background: "border", shrink: 0 }),
          h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 6 }, subNodes)
        );
      }

      var cCardProps = {
        fillWidth: true,
        background: "surfaceCard",
        borderWidth: 1,
        borderColor: "border",
        radius: compact ? 8 : 10,
        padding: compact ? [8, 10] : [10, 12],
        gap: compact ? 5 : 6
      };
      if (c.key != null) cCardProps.key = c.key;
      items.push(h("Column", cCardProps, cHeader, quoteNode, bodyNode, cMediaNode, metaRow, subRepliesNode));
    }

    var footerNode = null;
    if (opts.loadingMore) {
      footerNode = skeleton({ variant: "comment", count: 2 });
    } else if (opts.hasMore && typeof opts.onLoadMore === "function") {
      footerNode = h("Button", {
        variant: "soft",
        fillWidth: true,
        onClick: opts.onLoadMore
      }, String(opts.loadMoreLabel || "加载更多评论"));
    }

    return h("Column", rootProps, headerNode, items, footerNode);
  }

  var FILTER_VIEW_LABELS = {
    list: "列表",
    grid: "网格",
    cards: "卡片",
    icons: "图标",
    table: "表格",
    feed: "动态"
  };

  function filterBar(opts) {
    opts = opts || {};

    var searchNode = null;
    if (opts.showSearch !== false && (opts.search !== undefined || typeof opts.onSearch === "function" || opts.searchPlaceholder)) {
      var inputProps = {
        value: opts.search != null ? String(opts.search) : "",
        placeholder: opts.searchPlaceholder || "搜索…",
        grow: 1,
        shrink: 1,
        minWidth: 120
      };
      if (typeof opts.onSearch === "function") inputProps.onChange = opts.onSearch;
      if (typeof opts.onSearchSubmit === "function") inputProps.onSubmit = opts.onSearchSubmit;
      if (opts.searchKey != null) inputProps.key = opts.searchKey;
      searchNode = h("Input", inputProps);
    }

    var tabOptions = normalizeChoiceList(opts.tabs);
    var tabsNode = null;
    if (tabOptions.length > 0) {
      var activeTab = (opts.activeTab != null && String(opts.activeTab) !== "") ? String(opts.activeTab) : tabOptions[0].value;
      var segProps = {
        options: tabOptions,
        value: activeTab,
        variant: opts.tabVariant || "filled",
        fillWidth: false,
        wrap: opts.wrapTabs != null ? !!opts.wrapTabs : true
      };
      if (typeof opts.onTabChange === "function") segProps.onChange = opts.onTabChange;
      if (opts.tabKey != null) segProps.key = opts.tabKey;
      tabsNode = h("Segmented", segProps);
    }

    var viewOptions = normalizeChoiceList(opts.views, FILTER_VIEW_LABELS);
    var viewNode = null;
    if (viewOptions.length > 0) {
      var rawActiveView = opts.activeView != null ? opts.activeView : opts.view;
      var activeView = (rawActiveView != null && String(rawActiveView) !== "") ? String(rawActiveView) : viewOptions[0].value;
      var viewProps = {
        options: viewOptions,
        value: activeView,
        variant: opts.viewVariant || "filled",
        fillWidth: false
      };
      if (typeof opts.onViewChange === "function") viewProps.onChange = opts.onViewChange;
      if (opts.viewKey != null) viewProps.key = opts.viewKey;
      viewNode = h("Segmented", viewProps);
    }

    var sortOptions = normalizeChoiceList(opts.sortOptions || opts.sorts);
    var sortNode = null;
    if (sortOptions.length > 0) {
      var rawSort = opts.sort != null ? opts.sort : opts.activeSort;
      var sortProps = {
        options: sortOptions,
        placeholder: opts.sortPlaceholder || "排序",
        fillWidth: false
      };
      if (rawSort != null && String(rawSort) !== "") sortProps.value = String(rawSort);
      if (typeof opts.onSortChange === "function") sortProps.onChange = opts.onSortChange;
      else if (typeof opts.onSort === "function") sortProps.onChange = opts.onSort;
      if (opts.sortKey != null) sortProps.key = opts.sortKey;
      sortNode = h("Select", sortProps);
    }

    var actionNodes = [];
    if (Array.isArray(opts.actions)) {
      flatten(opts.actions, actionNodes);
    } else if (opts.actions) {
      actionNodes.push(opts.actions);
    }

    var rightGroup = [];
    if (sortNode) rightGroup.push(sortNode);
    if (viewNode) rightGroup.push(viewNode);
    for (var a = 0; a < actionNodes.length; a++) {
      rightGroup.push(actionNodes[a]);
    }

    if (!searchNode && !tabsNode && rightGroup.length === 0) {
      return null;
    }

    var containerProps = { fillWidth: true, gap: opts.gap != null ? opts.gap : 8 };
    if (opts.key != null) containerProps.key = opts.key;

    if (searchNode && tabsNode) {
      var topRow = h("Row", { fillWidth: true, alignItems: "center", gap: 8, wrap: true },
        searchNode,
        rightGroup.length > 0 ? h("Row", { alignItems: "center", gap: 6, shrink: 0 }, rightGroup) : null
      );
      return h("Column", containerProps, topRow, tabsNode);
    }

    return h("Row", {
      fillWidth: true,
      alignItems: "center",
      gap: opts.gap != null ? opts.gap : 8,
      wrap: true,
      key: opts.key != null ? opts.key : undefined
    },
      searchNode,
      tabsNode,
      (!searchNode && rightGroup.length > 0) ? h("Spacer") : null,
      rightGroup.length > 0 ? h("Row", { alignItems: "center", gap: 6, shrink: 0 }, rightGroup) : null
    );
  }

  function authBanner(credIdOrStatus, opts) {
    opts = opts || {};
    var credId = "";
    var st = null;
    var exp = null;
    var info = {};

    if (typeof credIdOrStatus === "string") {
      credId = credIdOrStatus.trim();
      var creds = (typeof $metrix !== "undefined" && $metrix && $metrix.credentials) ? $metrix.credentials : null;
      if (credId && creds) {
        try {
          if (typeof creds.status === "function") st = creds.status(credId);
        } catch (e) {}
        try {
          if (typeof creds.explain === "function") exp = creds.explain(credId);
        } catch (e) {}
      }
      info = {
        id: credId,
        status: (st && st.status) || (exp && exp.status) || "missing",
        title: (st && st.name) || (exp && exp.name) || credId,
        why: (exp && exp.why) || (st && st.lastError) || "",
        recommendation: (exp && exp.recommendation) || "",
        expiringSoon: !!((st && st.expiringSoon) || (exp && exp.expiringSoon)),
        earliestExpiresAt: (st && st.earliestExpiresAt) || (exp && exp.earliestExpiresAt) || 0
      };
      if (creds && typeof creds.login === "function") {
        info.onLogin = function () { return creds.login(credId); };
      }
      if (creds && typeof creds.refresh === "function") {
        info.onRefresh = function () { return creds.refresh(credId); };
      }
      if (creds && typeof creds.cancel === "function") {
        info.onCancel = function () { return creds.cancel(credId); };
      }
      if (typeof $metrix !== "undefined" && $metrix && typeof $metrix.openSettings === "function" && opts.showManage !== false) {
        info.onManage = function () { return $metrix.openSettings("credentials"); };
      }
    } else if (credIdOrStatus && typeof credIdOrStatus === "object") {
      info = Object.assign({}, credIdOrStatus);
    }

    var status = String(opts.status || info.status || "missing").toLowerCase().trim();
    var expiringSoon = opts.expiringSoon != null ? !!opts.expiringSoon : !!info.expiringSoon;
    var title = opts.title != null ? String(opts.title) : (info.title ? String(info.title) : "");
    var why = opts.why != null ? String(opts.why) : (info.why ? String(info.why) : "");
    var message = opts.message != null ? String(opts.message) : (info.message ? String(info.message) : "");
    var recommendation = opts.recommendation != null ? String(opts.recommendation) : (info.recommendation ? String(info.recommendation) : "");
    var onLogin = typeof opts.onLogin === "function" ? opts.onLogin : (typeof info.onLogin === "function" ? info.onLogin : null);
    var onRefresh = typeof opts.onRefresh === "function" ? opts.onRefresh : (typeof info.onRefresh === "function" ? info.onRefresh : null);
    var onCancel = typeof opts.onCancel === "function" ? opts.onCancel : (typeof info.onCancel === "function" ? info.onCancel : null);
    var onManage = typeof opts.onManage === "function" ? opts.onManage : (typeof info.onManage === "function" ? info.onManage : null);
    var compact = !!opts.compact;

    if (status === "ready" && !expiringSoon) {
      if (!opts.showWhenReady) {
        return null;
      }
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 6,
        padding: compact ? [6, 8] : [8, 10],
        radius: 10,
        background: "successSurface",
        borderWidth: 1,
        borderColor: "success",
        key: opts.key != null ? opts.key : undefined
      },
        h("Icon", { name: "check-circle", fontSize: 13, width: 13, height: 13, shrink: 0, textColor: "success" }),
        h("Text", { grow: 1, shrink: 1, fontSize: 12, fontWeight: 500, textColor: "success", singleLine: true }, title ? (title + " · 凭证有效") : "凭证有效"),
        onRefresh ? h("Button", { variant: "ghost", onClick: onRefresh }, String(opts.refreshLabel || "刷新")) : null
      );
    }

    if (status === "authenticating") {
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 8,
        padding: compact ? [7, 9] : [9, 12],
        radius: 10,
        background: "accentSurface",
        borderWidth: 1,
        borderColor: "accent",
        key: opts.key != null ? opts.key : undefined
      },
        dot("accent", "pulse", 7),
        h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 2 },
          h("Text", { fontSize: 12, fontWeight: 600, textColor: "accent", singleLine: true }, title ? (title + " · 正在登录验证…") : "正在登录验证…"),
          (message || why) ? h("Text", { fontSize: 11, textColor: "textMuted", wrap: true }, message || why) : null
        ),
        onCancel ? h("Button", { variant: "ghost", onClick: onCancel }, String(opts.cancelLabel || "取消")) : null
      );
    }

    if (expiringSoon && (status === "ready" || status === "")) {
      var refreshAction = onRefresh || onLogin;
      var detailText = message || why || "";
      if (!detailText && info.earliestExpiresAt > 0) {
        var expMs = info.earliestExpiresAt < 1e12 ? info.earliestExpiresAt * 1000 : info.earliestExpiresAt;
        if (typeof $metrix !== "undefined" && $metrix && $metrix.format && typeof $metrix.format.resetTime === "function") {
          var rem = $metrix.format.resetTime(expMs);
          if (rem && rem !== "—") detailText = "剩余 " + rem;
        }
      }
      return h("Row", {
        fillWidth: true,
        alignItems: "center",
        gap: 8,
        padding: compact ? [6, 8] : [8, 10],
        radius: 10,
        background: "warningSurface",
        borderWidth: 1,
        borderColor: "warning",
        key: opts.key != null ? opts.key : undefined
      },
        h("Icon", { name: "alert-triangle", fontSize: 13, width: 13, height: 13, shrink: 0, textColor: "warning" }),
        h("Column", { grow: 1, shrink: 1, minWidth: 0, gap: 1 },
          h("Text", { fontSize: 12, fontWeight: 600, textColor: "warning", singleLine: true }, title ? (title + " · 凭证即将过期") : "凭证即将过期"),
          detailText ? h("Text", { fontSize: 11, textColor: "textMuted", wrap: true }, detailText) : null
        ),
        refreshAction ? h("Button", { variant: "soft", onClick: refreshAction }, String(opts.refreshLabel || "刷新")) : null
      );
    }

    var isDanger = status === "expired" || status === "error";
    var cardBg = isDanger ? "dangerSurface" : "warningSurface";
    var cardBorder = isDanger ? "danger" : "warning";
    var badgeTone = isDanger ? "danger" : "warning";
    var statusLabel = "需要登录";
    if (status === "missing") statusLabel = "未登录";
    else if (status === "pending_login") statusLabel = "待登录";
    else if (status === "expired") statusLabel = "已过期";
    else if (status === "error") statusLabel = "验证失败";

    var desc = why || message || (status === "expired" ? "登录凭证已过期，请重新登录" : (status === "error" ? "凭证验证失败，请重试或重新登录" : "尚未登录，请先完成账号登录"));
    var showRec = recommendation && recommendation !== desc;

    var btnNodes = [];
    if (onLogin) {
      btnNodes.push(h("Button", { variant: "primary", onClick: onLogin }, String(opts.loginLabel || "立即登录")));
    }
    if (onRefresh) {
      btnNodes.push(h("Button", { variant: "soft", onClick: onRefresh }, String(opts.refreshLabel || "刷新")));
    }
    if (onManage) {
      btnNodes.push(h("Button", { variant: "ghost", onClick: onManage }, String(opts.manageLabel || "凭证管理")));
    }

    return h("Column", {
      fillWidth: true,
      gap: compact ? 6 : 8,
      padding: compact ? [8, 10] : [10, 12],
      radius: 10,
      background: cardBg,
      borderWidth: 1,
      borderColor: cardBorder,
      key: opts.key != null ? opts.key : undefined
    },
      h("Row", { fillWidth: true, alignItems: "center", gap: 6 },
        h("Icon", { name: isDanger ? "alert-circle" : "lock", fontSize: 13, width: 13, height: 13, shrink: 0, textColor: cardBorder }),
        h("Text", { grow: 1, shrink: 1, fontSize: 12.5, fontWeight: 600, textColor: "text", singleLine: true }, title || "登录凭证"),
        badge(statusLabel, badgeTone, { fontSize: 10 })
      ),
      desc ? h("Text", { fontSize: 11.5, textColor: "textMuted", wrap: true, lineHeight: 1.4 }, desc) : null,
      showRec ? h("Text", { fontSize: 11, textColor: "textMuted", wrap: true }, recommendation) : null,
      btnNodes.length > 0 ? h("Row", { fillWidth: true, alignItems: "center", gap: 6, wrap: true }, btnNodes) : null
    );
  }

  function capsule(items, opts) {
    var rawItems = null;
    var cfg = {};
    if (typeof items === "string") {
      cfg = Object.assign({ label: items }, opts || {});
    } else if (Array.isArray(items)) {
      rawItems = items;
      cfg = Object.assign({}, opts || {});
    } else if (items && typeof items === "object") {
      cfg = Object.assign({}, items, opts || {});
      rawItems = Array.isArray(cfg.items) ? cfg.items : (Array.isArray(cfg.options) ? cfg.options : null);
    } else {
      cfg = Object.assign({}, opts || {});
      rawItems = Array.isArray(cfg.items) ? cfg.items : (Array.isArray(cfg.options) ? cfg.options : null);
    }

    var activeVal = cfg.value != null ? String(cfg.value).trim() : (cfg.active != null ? String(cfg.active).trim() : "");
    var out = {};
    if (cfg.label != null && String(cfg.label).trim() !== "") {
      out.label = String(cfg.label).trim();
    }
    if (activeVal !== "") {
      out.value = activeVal;
    }
    var onChange = typeof cfg.onChange === "function" ? cfg.onChange : (typeof cfg.onSelect === "function" ? cfg.onSelect : null);
    if (onChange) {
      out.onChange = onChange;
    }

    if (Array.isArray(rawItems)) {
      var normalized = [];
      for (var i = 0; i < rawItems.length; i++) {
        var entry = rawItems[i];
        if (entry == null || entry === false) continue;
        if (typeof entry === "string" || typeof entry === "number") {
          var s = String(entry).trim();
          if (!s) continue;
          normalized.push({
            id: s,
            label: s,
            active: activeVal !== "" && s === activeVal
          });
        } else if (typeof entry === "object") {
          var id = entry.id != null ? String(entry.id).trim() : (entry.value != null ? String(entry.value).trim() : "");
          var lbl = entry.label != null ? String(entry.label).trim() : (entry.title != null ? String(entry.title).trim() : "");
          if (!id) id = lbl;
          if (!id) id = "item-" + i;
          var icon = entry.icon != null ? String(entry.icon).trim() : "";
          if (!lbl && !icon) lbl = id;
          var itemObj = { id: id };
          if (lbl) itemObj.label = lbl;
          if (icon) itemObj.icon = icon;
          if (entry.badge != null && String(entry.badge).trim() !== "") itemObj.badge = String(entry.badge).trim();
          var isAct = !!entry.active || (activeVal !== "" && id === activeVal);
          if (isAct) itemObj.active = true;
          if (entry.tone != null && String(entry.tone).trim() !== "") itemObj.tone = String(entry.tone).trim();
          if (entry.disabled) itemObj.disabled = true;
          var itemClick = typeof entry.onClick === "function" ? entry.onClick : (typeof entry.onAction === "function" ? entry.onAction : null);
          if (itemClick && !entry.disabled) itemObj.onClick = itemClick;
          normalized.push(itemObj);
        }
      }
      if (normalized.length > 0) {
        out.items = normalized;
      }
    }
    return out;
  }

  function normalizeChromeActions(rawActions) {
    if (!Array.isArray(rawActions) || rawActions.length === 0) return [];
    var flat = [];
    flatten(rawActions, flat);
    var out = [];
    for (var i = 0; i < flat.length; i++) {
      var act = flat[i];
      if (!act || typeof act !== "object") continue;
      var id = act.id != null ? String(act.id).trim() : (act.key != null ? String(act.key).trim() : "");
      var label = act.label != null ? String(act.label).trim() : (act.title != null ? String(act.title).trim() : "");
      var icon = act.icon != null ? String(act.icon).trim() : "";
      if (!label && !icon) continue;
      var obj = {};
      if (id) obj.id = id;
      if (label) obj.label = label;
      if (icon) obj.icon = icon;
      if (act.badge != null && String(act.badge).trim() !== "") obj.badge = String(act.badge).trim();
      if (act.tone != null && String(act.tone).trim() !== "") obj.tone = String(act.tone).trim();
      if (act.active) obj.active = true;
      if (act.disabled) obj.disabled = true;
      if (act.loading) obj.loading = true;
      if (act.tooltip != null && String(act.tooltip).trim() !== "") obj.tooltip = String(act.tooltip).trim();
      var fn = typeof act.onClick === "function" ? act.onClick : (typeof act.onAction === "function" ? act.onAction : null);
      if (fn && !act.disabled) obj.onClick = fn;
      out.push(obj);
    }
    return out;
  }

  // A non-modal toolbar and inspector; selecting an item belongs to the script.
  function floatingMenu(opts) {
    opts = opts || {};
    var key = String(opts.key || "floating-menu"), title = String(opts.title || "Menu");
    var width = Math.max(180, Math.min(480, Number(opts.width) || 284));
    var actions = Array.isArray(opts.actions) ? opts.actions.filter(Boolean) : [];
    var inspector = opts.inspector;
    if (inspector && typeof opts.onClose === "function") {
      var close = opts.onClose;
      inspector = h("Column", {key:String(opts.panelKey || key+":inspector"), fillWidth:true, gap:8, shortcuts:{Escape:close}},
        h("Row",{fillWidth:true,alignItems:"center",gap:8},
          h("Text",{grow:1,minWidth:0,singleLine:true,fontSize:14,fontWeight:650},String(opts.panelTitle || "")),
          h("Button",{key:key+":close",variant:"soft",icon:"x",iconSize:16,width:32,height:32,radius:7,ariaLabel:String(opts.closeLabel || "Close"),tooltip:String(opts.closeLabel || "Close"),onClick:close})),
        inspector);
    }
    return {width:width, title:title, key:key, tone:opts.tone,
      menu: menu(opts.items || [], {key:key+":items",onChange:opts.onSelect}),
      actions: actions.length ? h("Row",{gap:2,alignItems:"center"}, ...actions) : null,
      inspector:inspector || null};
  }

  function detailChrome(spec) {
    spec = spec || {};
    var out = {};
    if (spec.floating && spec.floating.menu) out.floating = spec.floating;
    var rawTopCap = spec.topCapsule !== undefined ? spec.topCapsule : (spec.top && spec.top.capsule);
    if (rawTopCap != null && rawTopCap !== false) {
      var tc = capsule(rawTopCap);
      if ((tc.items && tc.items.length > 0) || tc.label) {
        out.topCapsule = tc;
      }
    }
    var rawTopActs = spec.topActions !== undefined ? spec.topActions : (spec.top && spec.top.actions);
    var topActs = normalizeChromeActions(rawTopActs);
    if (topActs.length > 0) {
      out.topActions = topActs;
    }
    var rawBotCap = spec.bottomCapsule !== undefined ? spec.bottomCapsule : (spec.bottom && spec.bottom.capsule);
    if (rawBotCap != null && rawBotCap !== false) {
      var bc = capsule(rawBotCap);
      if ((bc.items && bc.items.length > 0) || bc.label) {
        out.bottomCapsule = bc;
      }
    }
    var rawBotActs = spec.bottomActions !== undefined ? spec.bottomActions : (spec.bottom && spec.bottom.actions);
    var botActs = normalizeChromeActions(rawBotActs);
    if (botActs.length > 0) {
      out.bottomActions = botActs;
    }
    var rawStatus = spec.bottomStatus !== undefined ? spec.bottomStatus : (spec.bottom && spec.bottom.status);
    if (rawStatus != null && String(rawStatus).trim() !== "") {
      out.bottomStatus = String(rawStatus).trim();
    }
    return out;
  }

  globalThis.h = h;
  globalThis.$ui = {
    h: h,
    input: function (props) { return h("Input", props); },
    textArea: function (props) { return h("TextArea", props); },
    numberInput: function (props) { return h("NumberInput", props); },
    stepper: stepper,
    select: function (props) { return h("Select", props); },
    dropdown: function (props) { return h("Select", props); },
    radioGroup: radioGroup,
    radio: radioGroup,
    "switch": switchControl,
    toggle: switchControl,
    checkbox: function (props) { return h("Checkbox", props); },
    slider: function (props) { return h("Slider", props); },
    table: function (props) { return h("Table", props); },
    masterDetail: masterDetail,
    markdown: markdown,
    richText: richText,
    gallery: gallery,
    list: list,
    collectionView: collectionView,
    cardGrid: cardGrid,
    categoryRail: categoryRail,
    cardRail: cardRail,
    hScroll: cardRail,
    keyValue: keyValue,
    infoRow: keyValue,
    emptyState: emptyState,
    video: video,
    avatar: avatar,
    popover: popover,
    menu: menu,
    pagination: pagination,
    paginator: pagination,
    segmented: segmented,
    textSegmented: textSegmented,
    chart: chart,
    trendChart: trendChart,
    card: card,
    section: section,
    header: header,
    topBar: topBar,
    hero: hero,
    rangeBar: rangeBar,
    rangeRow: rangeRow,
    staleError: staleError,
    iconButton: iconButton,
    metric: metric,
    colorTile: colorTile,
    tile: colorTile,
    tileGrid: tileGrid,
    statGrid: statGrid,
    kv: kv,
    badge: badge,
    dot: dot,
    dotAnim: dotAnim,
    commandDot: commandDot,
    commandValue: commandValue,
    commandFieldStrip: commandFieldStrip,
    createNav: createNav,
    navBar: navBar,
    navRow: navRow,
    navStack: navStack,
    worldMap: worldMap,
    qrCode: qrCode,
    stampCard: stampCard,
    pixelGrid: pixelGrid,
    empty: empty,
    skeleton: skeleton,
    asyncView: asyncView,
    postCard: postCard,
    commentList: commentList,
    filterBar: filterBar,
    authBanner: authBanner,
    capsule: capsule,
    detailChrome: detailChrome,
    floatingMenu: floatingMenu,
    footer: footer,
    divider: function (props) { return h("Divider", props || {}); },
    spacer: function (props) { return h("Spacer", props || {}); }
  };
})();
`
