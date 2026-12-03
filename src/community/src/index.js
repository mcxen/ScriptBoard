// ScriptBoard Open Community Market — Standalone Cloudflare Worker entrypoint.
// Mirrors website/functions/api/market/[[path]].js for standalone Worker deployments.

import { handleRequest } from "../../../website/functions/api/market/[[path]].js";

const CORS_HEADERS = {
  "access-control-allow-origin": "*",
  "access-control-allow-headers": "content-type",
  "access-control-allow-methods": "GET, POST, OPTIONS",
};

export default {
  async fetch(request, env) {
    if (request.method === "OPTIONS") {
      return new Response(null, { status: 204, headers: CORS_HEADERS });
    }
    try {
      return await handleRequest(request, env);
    } catch (err) {
      console.error("market worker error:", err);
      return new Response(
        JSON.stringify({ ok: false, error: "社区服务内部错误：" + (err?.message || "unknown") }),
        { status: 500, headers: { "content-type": "application/json; charset=utf-8", ...CORS_HEADERS } },
      );
    }
  },
};
