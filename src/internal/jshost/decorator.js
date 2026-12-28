/*
 * ctx decorator for the engine JS sandbox.
 *
 * The compiled script's completion value is the decorate function. It is
 * invoked once per engine invoke() with the parsed argv[0] object (meta({lang})
 * or render(ctx)). It only augments object arguments; string/null arguments
 * are returned untouched.
 *
 * Conflict policy (documented in docs):
 *   - ctx.t is installed only when it is not already a function; a component
 *     may later assign its own ctx.t and that assignment wins.
 *   - ctx.format is exposed through an accessor backed by the built-in
 *     formatter object. When a component assigns ctx.format = {...} inside
 *     render, its own keys are copied over the built-ins (component wins)
 *     while missing formatter functions stay available. Assigning a
 *     non-object value (function/string/number) preserves it verbatim.
 */
(function () {
  "use strict";
  var SB = globalThis.__SB;

  return function decorateCtx(ctx) {
    if (ctx === null || ctx === undefined) return ctx;
    if (typeof ctx !== "object" && typeof ctx !== "function") return ctx;

    if (!ctx.lang || typeof ctx.lang !== "string") ctx.lang = "zh";

    var langOfCtx = function () { return ctx.lang || "zh"; };
    var offsetOfCtx = function () { return ctx.tzOffset; };

    if (typeof ctx.t !== "function") {
      ctx.t = SB.makeT(langOfCtx);
    }

    var built = SB.makeFormat({ getLang: langOfCtx, getOffset: offsetOfCtx });
    var merged = {};
    var keys = ["number", "compact", "percent", "money", "bytes", "time",
      "dateTime", "inZone", "relative", "duration", "pad2"];
    for (var i = 0; i < keys.length; i++) merged[keys[i]] = built[keys[i]];

    if (typeof ctx.zonedTime !== "function") {
      ctx.zonedTime = function (value, timeZone) {
        return SB.zonedParts(value, timeZone);
      };
    }

    // Seed from a format object the host/argument may already carry.
    var existing = ctx.format;
    var override = undefined;
    var hasOverride = false;
    if (existing && typeof existing === "object") {
      try {
        Object.keys(existing).forEach(function (k) { merged[k] = existing[k]; });
      } catch (e) { /* non-enumerable host object: ignore seeding */ }
    } else if (existing !== undefined && existing !== null) {
      override = existing;
      hasOverride = true;
    }

    function installAccessor() {
      Object.defineProperty(ctx, "format", {
        configurable: true,
        enumerable: true,
        get: function () { return hasOverride ? override : merged; },
        set: function (value) {
          if (value && typeof value === "object") {
            hasOverride = false;
            try {
              Object.keys(value).forEach(function (k) { merged[k] = value[k]; });
            } catch (e) { /* ignore keys that cannot be read */ }
          } else {
            override = value;
            hasOverride = true;
          }
        }
      });
    }

    try {
      installAccessor();
    } catch (e) {
      // Non-configurable existing property: fall back to a best-effort merge.
      if (existing && typeof existing === "object") {
        for (var j = 0; j < keys.length; j++) {
          if (typeof existing[keys[j]] !== "function") existing[keys[j]] = built[keys[j]];
        }
      }
    }
    return ctx;
  };
})();
