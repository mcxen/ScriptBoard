// ScriptBoard Open Community Market — Cloudflare Pages Function
//
// Zero-login, GitHub-backed widget registry:
//   GET  /api/market/health                  -> service health & repo info
//   GET  /api/market/index                   -> list widgets from index.json (supports ?q=&category=&kind=)
//   GET  /api/market/widgets/:id             -> fetch manifest + full .js/.bar source
//   GET  /api/market/widgets/:id/:imgFile    -> fetch preview PNG (preview.png / preview-dark.png)
//   POST /api/market/publish                 -> validate & atomically commit widget + previews + index.json to GitHub
//
// Required Pages secret:
//   GITHUB_TOKEN  (Fine-grained PAT with Contents: Read & Write on GITHUB_REPO)
// Optional env vars:
//   GITHUB_REPO   (default: "mcxen/ScriptBoard-Market")
//   GITHUB_BRANCH (default: "main")
//   PUBLISH_MODE  (default: "direct"; set "pr" to open pull requests instead of direct commit)

const DEFAULT_REPO = "mcxen/ScriptBoard-Market";
const DEFAULT_BRANCH = "main";
const MAX_SOURCE_BYTES = 128 * 1024;
const MAX_PREVIEW_BYTES = 512 * 1024;
const VALID_CATEGORIES = new Set(["finance", "system", "network", "life", "dev", "other"]);
const VALID_PLATFORMS = new Set(["desktop", "mobile", "macos", "windows", "linux", "android", "ios"]);

const CORS_HEADERS = {
  "access-control-allow-origin": "*",
  "access-control-allow-headers": "content-type",
  "access-control-allow-methods": "GET, POST, OPTIONS",
};

// Best-effort per-isolate sliding-window rate limiter (stops spam loops).
const ipHits = new Map();
const RATE_WINDOW_MS = 10 * 60 * 1000;
const RATE_MAX_PUBLISH = 30;

export async function onRequest(context) {
  const { request, env } = context;
  if (request.method === "OPTIONS") {
    return new Response(null, { status: 204, headers: CORS_HEADERS });
  }
  try {
    return await handleRequest(request, env);
  } catch (err) {
    console.error("market api error:", err);
    return fail(500, "社区服务内部错误：" + (err?.message || "unknown"));
  }
}

export async function handleRequest(request, env) {
  const url = new URL(request.url);
  const fullPath = url.pathname.replace(/\/+$/, "") || "/";
  const subPath = fullPath.startsWith("/api/market")
    ? fullPath.slice("/api/market".length) || "/"
    : fullPath;

  const repo = (env.GITHUB_REPO || DEFAULT_REPO).trim();
  const branch = (env.GITHUB_BRANCH || DEFAULT_BRANCH).trim();
  const mode = (env.PUBLISH_MODE || "direct").trim().toLowerCase() === "pr" ? "pr" : "direct";

  if (request.method === "GET" && (subPath === "/health" || subPath === "/api/health")) {
    return json({
      ok: true,
      repo,
      branch,
      mode,
      configured: Boolean(env.GITHUB_TOKEN),
    });
  }

  if (request.method === "GET" && (subPath === "/" || subPath === "/index" || subPath === "/widgets")) {
    return listWidgets(env, repo, branch, url);
  }

  if ((request.method === "GET" || request.method === "HEAD") && subPath === "/snapshot.zip") {
    return getMarketSnapshotZip(env, repo, branch, request.method === "HEAD");
  }

  const previewMatch = subPath.match(/^\/widgets\/([a-z0-9][a-z0-9-]{1,47})\/(preview(?:-dark)?\.(?:png|jpe?g|webp))$/);
  if ((request.method === "GET" || request.method === "HEAD") && previewMatch) {
    return getWidgetPreview(env, repo, branch, previewMatch[1], previewMatch[2], request.method === "HEAD");
  }

  const widgetMatch = subPath.match(/^\/widgets\/([a-z0-9][a-z0-9-]{1,47})$/);
  if (request.method === "GET" && widgetMatch) {
    return getWidget(env, repo, branch, widgetMatch[1], url.origin);
  }

  if (request.method === "POST" && subPath === "/publish") {
    return publishWidget(request, env, repo, branch, mode, url.origin);
  }

  return fail(404, "未找到该社区接口");
}

function decorateWidget(w, repo, branch, origin) {
  const out = {
    ...w,
    github_url: `https://github.com/${repo}/tree/${branch}/widgets/${w.id}`,
  };
  if (w.preview) {
    out.preview_url = `${origin}/api/market/widgets/${w.id}/${w.preview}`;
  }
  if (w.preview_dark) {
    out.preview_dark_url = `${origin}/api/market/widgets/${w.id}/${w.preview_dark}`;
  }
  return out;
}

async function listWidgets(env, repo, branch, url) {
  const idx = await fetchIndex(env, repo, branch);
  let widgets = Array.isArray(idx.widgets) ? idx.widgets.slice() : [];

  const q = (url.searchParams.get("q") || "").trim().toLowerCase();
  const category = (url.searchParams.get("category") || "").trim().toLowerCase();
  const kind = (url.searchParams.get("kind") || "").trim().toLowerCase();

  if (kind === "js" || kind === "bar") {
    widgets = widgets.filter((w) => w.kind === kind);
  }
  if (category && category !== "all" && VALID_CATEGORIES.has(category)) {
    widgets = widgets.filter((w) => (w.category || "other") === category);
  }
  if (q) {
    widgets = widgets.filter((w) => {
      const hay = `${w.id || ""} ${w.name || ""} ${w.description || ""} ${w.author || ""} ${w.category || ""}`.toLowerCase();
      return hay.includes(q);
    });
  }

  const limitRaw = parseInt(url.searchParams.get("limit") || "200", 10);
  const limit = Number.isFinite(limitRaw) ? Math.min(200, Math.max(1, limitRaw)) : 200;
  widgets = widgets.slice(0, limit).map((w) => decorateWidget(w, repo, branch, url.origin));

  return json(
    {
      version: 1,
      repo,
      branch,
      updated_at: idx.updated_at || 0,
      widgets,
    },
    200,
    { "cache-control": "public, max-age=15" },
  );
}

async function getWidget(env, repo, branch, id, origin) {
  const manifestRes = await ghRaw(env, repo, `widgets/${id}/manifest.json`, branch);
  if (manifestRes.status === 404) {
    return fail(404, "没有找到该社区组件");
  }
  if (!manifestRes.ok) {
    return fail(502, `读取组件清单失败 (${manifestRes.status})`);
  }
  const manifest = await manifestRes.json();
  const file = manifest.file || (manifest.kind === "bar" ? "widget.bar" : "widget.js");
  const [srcRes, clRes, mockRes, readmeRes] = await Promise.all([
    ghRaw(env, repo, `widgets/${id}/${file}`, branch),
    ghRaw(env, repo, `widgets/${id}/CHANGELOG.md`, branch),
    ghRaw(env, repo, `widgets/${id}/mock.json`, branch),
    ghRaw(env, repo, `widgets/${id}/README.md`, branch),
  ]);
  if (!srcRes.ok) {
    return fail(502, `读取组件源码失败 (${srcRes.status})`);
  }
  const source = await srcRes.text();
  const decorated = decorateWidget(manifest, repo, branch, origin);
  const payload = {
    manifest: decorated,
    source,
    github_url: decorated.github_url,
  };
  if (clRes.ok) {
    const clText = (await clRes.text()).trim();
    if (clText) payload.changelog = clText;
  }
  if (readmeRes.ok) {
    const rmText = (await readmeRes.text()).trim();
    if (rmText) payload.readme = rmText;
  }
  if (mockRes.ok) {
    try {
      payload.mock = await mockRes.json();
    } catch {
      // ignore invalid optional mock.json
    }
  }
  return json(payload, 200, { "cache-control": "public, max-age=30" });
}

function previewContentType(fileName) {
  if (fileName.endsWith(".jpg") || fileName.endsWith(".jpeg")) return "image/jpeg";
  if (fileName.endsWith(".webp")) return "image/webp";
  return "image/png";
}

async function getWidgetPreview(env, repo, branch, id, fileName, headOnly = false) {
  const res = await ghRaw(env, repo, `widgets/${id}/${fileName}`, branch);
  if (res.status === 404) {
    return fail(404, "该组件暂未提供预览图");
  }
  if (!res.ok) {
    return fail(502, `读取预览图失败 (${res.status})`);
  }
  const headers = {
    "content-type": previewContentType(fileName),
    "cache-control": "public, max-age=3600",
    ...CORS_HEADERS,
  };
  if (headOnly) {
    return new Response(null, { status: 200, headers });
  }
  const bytes = await res.arrayBuffer();
  return new Response(bytes, { status: 200, headers });
}

async function getMarketSnapshotZip(env, repo, branch, headOnly = false) {
  const res = await ghRaw(env, repo, "market-snapshot.zip", branch);
  if (res.status === 404) {
    return fail(404, "市场尚未生成离线快照包");
  }
  if (!res.ok) {
    return fail(502, `读取离线快照失败 (${res.status})`);
  }
  const headers = {
    "content-type": "application/zip",
    "cache-control": "public, max-age=300",
    ...CORS_HEADERS,
  };
  if (headOnly) {
    return new Response(null, { status: 200, headers });
  }
  const bytes = await res.arrayBuffer();
  return new Response(bytes, { status: 200, headers });
}

function parseBase64Preview(raw, label) {
  if (!raw) return null;
  let b64 = String(raw).trim();
  const idx = b64.indexOf("base64,");
  if (b64.startsWith("data:") && idx >= 0) {
    b64 = b64.slice(idx + 7);
  }
  b64 = b64.replace(/\s+/g, "");
  if (!b64) return null;
  let bin;
  try {
    bin = atob(b64);
  } catch {
    throw new Error(`${label} 不是合法的 Base64 图片数据`);
  }
  if (bin.length > MAX_PREVIEW_BYTES) {
    throw new Error(`${label} 超过 512 KB 限制`);
  }
  const isPNG =
    bin.length >= 16 &&
    bin.charCodeAt(0) === 0x89 &&
    bin.charCodeAt(1) === 0x50 &&
    bin.charCodeAt(2) === 0x4e &&
    bin.charCodeAt(3) === 0x47;
  const isJPEG =
    bin.length >= 16 &&
    bin.charCodeAt(0) === 0xff &&
    bin.charCodeAt(1) === 0xd8 &&
    bin.charCodeAt(2) === 0xff;
  const isWEBP =
    bin.length >= 16 &&
    bin.slice(0, 4) === "RIFF" &&
    bin.slice(8, 12) === "WEBP";
  if (isPNG) return { b64, ext: "png" };
  if (isJPEG) return { b64, ext: "jpg" };
  if (isWEBP) return { b64, ext: "webp" };
  throw new Error(`${label} 必须是 PNG / JPEG / WebP 格式图片`);
}

async function publishWidget(request, env, repo, branch, mode, origin) {
  if (!env.GITHUB_TOKEN) {
    return fail(503, "社区写入凭证尚未配置（缺少 GITHUB_TOKEN）");
  }

  const ip = request.headers.get("cf-connecting-ip") || "unknown";
  if (!allowRate(ip)) {
    return fail(429, "发布过于频繁，请几分钟后再试");
  }

  let body;
  try {
    body = await request.json();
  } catch {
    return fail(400, "请求内容不是合法 JSON");
  }
  if (!body || typeof body !== "object") {
    return fail(400, "请求体不能为空");
  }

  const source = String(body.source ?? "");
  const sourceTrimmed = source.trim();
  if (!sourceTrimmed) {
    return fail(400, "组件源码不能为空");
  }
  const byteLen = new TextEncoder().encode(source).length;
  if (byteLen > MAX_SOURCE_BYTES) {
    return fail(413, "组件源码过大，上限为 128 KB");
  }

  let kind = String(body.kind ?? "").trim().toLowerCase();
  if (!kind) {
    kind = /<bar[\s>]/i.test(sourceTrimmed) ? "bar" : "js";
  }
  if (kind !== "js" && kind !== "bar") {
    return fail(400, "组件类型仅支持 js 或 bar");
  }

  if (kind === "js") {
    const hasMeta = /export\s+(async\s+)?function\s+meta\s*\(|export\s+const\s+meta\b/.test(source);
    const hasRender = /export\s+(async\s+)?function\s+render\s*\(|export\s+const\s+render\b/.test(source);
    if (!hasMeta || !hasRender) {
      return fail(400, "JS 脚本必须导出 meta() 和 render(ctx)");
    }
  } else {
    if (!/<bar[\s>]/i.test(source) || !/<\/bar>/i.test(source) || !/<script[\s>]/i.test(source)) {
      return fail(400, ".bar 组件必须包含 <bar>、</bar> 和 <script>");
    }
  }

  const name = String(body.name ?? "").trim();
  if (name.length < 1 || name.length > 60) {
    return fail(400, "组件名称长度需为 1 到 60 个字符");
  }

  let previewImg = null;
  let previewDarkImg = null;
  try {
    previewImg = parseBase64Preview(body.preview_png, "浅色预览图");
    previewDarkImg = parseBase64Preview(body.preview_dark_png, "深色预览图");
  } catch (err) {
    return fail(400, err.message);
  }
  const changelog = String(body.changelog ?? "").trim().slice(0, 32 * 1024);
  const customReadme = String(body.readme ?? "").trim().slice(0, 64 * 1024);
  let mockText = "";
  if (body.mock !== undefined && body.mock !== null && body.mock !== "") {
    mockText = typeof body.mock === "string" ? body.mock.trim() : JSON.stringify(body.mock, null, 2);
    if (mockText.length > 64 * 1024) {
      return fail(413, "演示 mock 数据过大，上限为 64 KB");
    }
    try {
      JSON.parse(mockText);
    } catch {
      return fail(400, "演示 mock 数据必须是合法 JSON");
    }
  }

  const description = String(body.description ?? "").trim().slice(0, 300);
  const author = (String(body.author ?? "").trim() || "匿名开发者").slice(0, 40);
  const rawCategory = String(body.category ?? "other").trim().toLowerCase();
  const category = VALID_CATEGORIES.has(rawCategory) ? rawCategory : "other";
  const rawIcon = String(body.icon ?? "").trim().toLowerCase();
  const icon = /^[a-z0-9-]{1,40}$/.test(rawIcon) ? rawIcon : kind === "bar" ? "panel-top" : "box";
  const rawVersion = String(body.version ?? "1.0.0").trim();
  const version = /^[0-9A-Za-z._-]{1,24}$/.test(rawVersion) ? rawVersion : "1.0.0";
  const explicitID = String(body.id ?? "").trim().toLowerCase();
  if (explicitID && !/^[a-z0-9][a-z0-9-]{1,47}$/.test(explicitID)) {
    return fail(400, "组件 ID 仅支持小写字母、数字和短横线（2-48 字符）");
  }

  const permissions = detectPermissions(kind, source);
  const platforms = detectPlatforms(kind, source);
  const menuOnly = kind === "bar"
    ? /\bmenu-only\s*=\s*["'](?:true|1)["']/i.test(source.match(/<bar\b[^>]*>/i)?.[0] || "") || permissions.includes("camera-preview")
    : /\bmenubar\s*:\s*true\b/.test(source) && /\bmenuOnly\s*:\s*true\b/.test(source);
  if (!platforms.length && permissions.includes("camera-preview")) platforms.push("macos");
  if (!platforms.length && (menuOnly || permissions.some((name) => ["exec", "files", "notifications"].includes(name)) || (kind === "bar" && /<(?:command|task)\b/i.test(source)))) {
    platforms.push("desktop");
  }
  const digest = await sha256Hex(source);
  const file = kind === "bar" ? "widget.bar" : "widget.js";

  for (let attempt = 0; attempt < 3; attempt++) {
    const refData = await ghJSON(env, `/repos/${repo}/git/ref/heads/${encodeURIComponent(branch)}`);
    if (!refData.ok) {
      return fail(502, `读取仓库分支失败 (${refData.status})`);
    }
    const headSha = refData.data.object.sha;

    const commitData = await ghJSON(env, `/repos/${repo}/git/commits/${headSha}`);
    if (!commitData.ok) {
      return fail(502, `读取仓库提交失败 (${commitData.status})`);
    }
    const baseTreeSha = commitData.data.tree.sha;

    const idx = await fetchIndex(env, repo, headSha);
    const existing = Array.isArray(idx.widgets) ? idx.widgets : [];
    const existingIDs = new Set(existing.map((w) => w.id));

    let id = explicitID;
    if (id) {
      if (existingIDs.has(id)) {
        return fail(409, `组件 ID「${id}」已存在，请换一个 ID 或留空自动生成`);
      }
    } else {
      id = generateUniqueID(name, existingIDs);
    }

    const now = Date.now();
    const manifest = {
      id,
      kind,
      name,
      version,
      author,
      category,
      icon,
      description,
      permissions,
      platforms,
      menuOnly,
      file,
      sha256: digest,
      created_at: now,
      updated_at: now,
    };
    if (previewImg) {
      manifest.preview = `preview.${previewImg.ext}`;
    }
    if (previewDarkImg) {
      manifest.preview_dark = `preview-dark.${previewDarkImg.ext}`;
    }

    const nextWidgets = [manifest, ...existing.filter((w) => w.id !== id)];
    nextWidgets.sort((a, b) => (b.updated_at || 0) - (a.updated_at || 0) || String(a.id).localeCompare(String(b.id)));
    const nextIndex = {
      version: 1,
      repo,
      updated_at: now,
      widgets: nextWidgets,
    };

    const treeItems = [
      {
        path: `widgets/${id}/manifest.json`,
        mode: "100644",
        type: "blob",
        content: JSON.stringify(manifest, null, 2) + "\n",
      },
      {
        path: `widgets/${id}/${file}`,
        mode: "100644",
        type: "blob",
        content: source,
      },
      {
        path: "index.json",
        mode: "100644",
        type: "blob",
        content: JSON.stringify(nextIndex, null, 2) + "\n",
      },
    ];
    if (changelog) {
      treeItems.push({
        path: `widgets/${id}/CHANGELOG.md`,
        mode: "100644",
        type: "blob",
        content: changelog + "\n",
      });
    }
    const readmeText = customReadme || buildWidgetReadme({
      id,
      kind,
      name,
      version,
      author,
      category,
      permissions,
      platforms,
      description,
      changelog,
      preview: manifest.preview || "",
      previewDark: manifest.preview_dark || "",
    });
    treeItems.push({
      path: `widgets/${id}/README.md`,
      mode: "100644",
      type: "blob",
      content: readmeText.trimEnd() + "\n",
    });
    if (mockText) {
      treeItems.push({
        path: `widgets/${id}/mock.json`,
        mode: "100644",
        type: "blob",
        content: mockText + "\n",
      });
    }

    if (previewImg) {
      const blobRes = await ghJSON(env, `/repos/${repo}/git/blobs`, {
        method: "POST",
        body: { content: previewImg.b64, encoding: "base64" },
      });
      if (!blobRes.ok || !blobRes.data?.sha) {
        return fail(502, `上传浅色预览图失败 (${blobRes.status})`);
      }
      treeItems.push({
        path: `widgets/${id}/preview.${previewImg.ext}`,
        mode: "100644",
        type: "blob",
        sha: blobRes.data.sha,
      });
    }
    if (previewDarkImg) {
      const blobRes = await ghJSON(env, `/repos/${repo}/git/blobs`, {
        method: "POST",
        body: { content: previewDarkImg.b64, encoding: "base64" },
      });
      if (!blobRes.ok || !blobRes.data?.sha) {
        return fail(502, `上传深色预览图失败 (${blobRes.status})`);
      }
      treeItems.push({
        path: `widgets/${id}/preview-dark.${previewDarkImg.ext}`,
        mode: "100644",
        type: "blob",
        sha: blobRes.data.sha,
      });
    }

    const treeRes = await ghJSON(env, `/repos/${repo}/git/trees`, {
      method: "POST",
      body: {
        base_tree: baseTreeSha,
        tree: treeItems,
      },
    });
    if (!treeRes.ok) {
      return fail(502, `写入 Git Tree 失败 (${treeRes.status})`);
    }

    const commitMsg = `publish(${kind}): ${name} (${id}) by ${author}`;
    const newCommitRes = await ghJSON(env, `/repos/${repo}/git/commits`, {
      method: "POST",
      body: {
        message: commitMsg,
        tree: treeRes.data.sha,
        parents: [headSha],
      },
    });
    if (!newCommitRes.ok) {
      return fail(502, `创建 Git 提交失败 (${newCommitRes.status})`);
    }
    const newCommitSha = newCommitRes.data.sha;

    if (mode === "pr") {
      const prBranch = `submit/${id}-${randomHex(2)}`;
      const createRef = await ghJSON(env, `/repos/${repo}/git/refs`, {
        method: "POST",
        body: { ref: `refs/heads/${prBranch}`, sha: newCommitSha },
      });
      if (!createRef.ok) {
        return fail(502, `创建投稿分支失败 (${createRef.status})`);
      }
      const prRes = await ghJSON(env, `/repos/${repo}/pulls`, {
        method: "POST",
        body: {
          title: commitMsg,
          head: prBranch,
          base: branch,
          body: `Zero-login submission from ScriptBoard.\n\n- **ID**: \`${id}\`\n- **Kind**: \`${kind}\`\n- **Author**: ${author}\n- **Category**: \`${category}\`\n- **Permissions**: ${permissions.length ? permissions.join(", ") : "none"}\n\n${description}`,
        },
      });
      if (!prRes.ok) {
        return fail(502, `创建投稿 PR 失败 (${prRes.status})`);
      }
      const decorated = decorateWidget(manifest, repo, branch, origin);
      decorated.github_url = prRes.data.html_url;
      return json(
        {
          ok: true,
          id,
          mode: "pr",
          widget: decorated,
          github_url: prRes.data.html_url,
          pr_url: prRes.data.html_url,
          message: "已自动提交审核 PR，合并后即上架",
        },
        201,
      );
    }

    const updateRef = await ghJSON(env, `/repos/${repo}/git/refs/heads/${encodeURIComponent(branch)}`, {
      method: "PATCH",
      body: { sha: newCommitSha, force: false },
    });
    if (updateRef.ok) {
      const decorated = decorateWidget(manifest, repo, branch, origin);
      return json(
        {
          ok: true,
          id,
          mode: "direct",
          widget: decorated,
          github_url: decorated.github_url,
          commit_url: `https://github.com/${repo}/commit/${newCommitSha}`,
          message: "已直接发布到开放社区仓库",
        },
        201,
      );
    }
    if (updateRef.status !== 422 && updateRef.status !== 409) {
      return fail(502, `推送到社区仓库失败 (${updateRef.status})`);
    }
  }

  return fail(409, "社区仓库正忙，请重试发布");
}

async function fetchIndex(env, repo, ref) {
  const res = await ghRaw(env, repo, "index.json", ref);
  if (res.status === 404) {
    return { version: 1, repo, updated_at: 0, widgets: [] };
  }
  if (!res.ok) {
    throw new Error(`GitHub index fetch failed (${res.status})`);
  }
  return await res.json();
}

function ghHeaders(env, accept = "application/vnd.github+json") {
  const headers = {
    accept,
    "user-agent": "ScriptBoard-Market/1.0",
    "x-github-api-version": "2022-11-28",
  };
  if (env.GITHUB_TOKEN) {
    headers.authorization = `Bearer ${env.GITHUB_TOKEN}`;
  }
  return headers;
}

async function ghRaw(env, repo, filePath, ref) {
  const cleanPath = filePath
    .split("/")
    .map((seg) => encodeURIComponent(seg))
    .join("/");
  const url = `https://api.github.com/repos/${repo}/contents/${cleanPath}?ref=${encodeURIComponent(ref)}`;
  return fetch(url, {
    headers: ghHeaders(env, "application/vnd.github.raw+json"),
    cf: { cacheTtl: 0 },
  });
}

async function ghJSON(env, apiPath, opts = {}) {
  const init = {
    method: opts.method || "GET",
    headers: ghHeaders(env),
  };
  if (opts.body !== undefined) {
    init.headers["content-type"] = "application/json";
    init.body = JSON.stringify(opts.body);
  }
  const res = await fetch(`https://api.github.com${apiPath}`, init);
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { raw: text };
  }
  return { ok: res.ok, status: res.status, data };
}

function detectPermissions(kind, source) {
  const perms = new Set();
  if (/https?:\/\/|\bfetch\s*\(|\$http\b|sources\s*:\s*\{[^}]*url/i.test(source)) {
    perms.add("network");
  }
  if (kind === "bar") {
    if (/<notifications\b/i.test(source)) perms.add("notifications");
    if (/<camera-preview\b/i.test(source)) perms.add("camera-preview");
    if (/\$metrix\.exec\b|\$shell\b|<command\b|(?:^|[^\w$.])exec\s*\(/i.test(source)) {
      perms.add("shell");
    }
    if (/<task\b/i.test(source)) perms.add("files");
    if (/\$cookies\b|cookies\s*:/i.test(source)) {
      perms.add("cookies");
    }
  } else {
    if (/\bexec\s*:|protocol\s*:\s*['"]exec['"]|\$metrix\.exec\b/i.test(source)) {
      perms.add("exec");
    }
    if (/\bfile\s*:|protocol\s*:\s*['"]file['"]/i.test(source)) {
      perms.add("files");
    }
  }
  return [...perms];
}

function detectPlatforms(kind, source) {
  const found = new Set();
  const values = [];
  if (kind === "bar") {
    const attr = source.match(/<bar\b[^>]*\bplatforms\s*=\s*["']([^"']+)["']/i);
    if (attr) values.push(...attr[1].split(/[,\s]+/));
  } else {
    const meta = source.match(/\bplatforms\s*:\s*\[([^\]]*)\]/i);
    if (meta) values.push(...meta[1].match(/[a-z0-9]+/gi) || []);
  }
  for (const value of values) {
    const normalized = value.toLowerCase();
    if (VALID_PLATFORMS.has(normalized)) found.add(normalized);
  }
  return [...found];
}

function generateUniqueID(name, existingIDs) {
  let base = name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 36);
  if (base.length < 2) {
    base = "widget";
  }
  if (!existingIDs.has(base)) {
    return base;
  }
  for (let i = 0; i < 10; i++) {
    const candidate = `${base.slice(0, 42)}-${randomHex(2)}`;
    if (!existingIDs.has(candidate)) {
      return candidate;
    }
  }
  return `widget-${randomHex(4)}`;
}

function randomHex(bytes) {
  const arr = crypto.getRandomValues(new Uint8Array(bytes));
  return [...arr].map((b) => b.toString(16).padStart(2, "0")).join("");
}

async function sha256Hex(text) {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

function buildWidgetReadme({ id, kind, name, version, author, category, platforms, permissions, description, changelog, preview, previewDark }) {
  const lines = [
    `# ${name}`,
    "",
  ];
  if (description) {
    lines.push(description, "");
  }
  lines.push(
    "| Field | Value |",
    "| --- | --- |",
    `| ID | \`${id}\` |`,
    `| Kind | \`${kind}\` |`,
    `| Version | \`${version}\` |`,
    `| Author | ${author} |`,
    `| Category | \`${category}\` |`,
    `| Platforms | ${platforms.length ? platforms.map((p) => `\`${p}\``).join(", ") : "all"} |`,
    `| Permissions | ${permissions.length ? permissions.map((p) => `\`${p}\``).join(", ") : "none"} |`,
    "",
  );
  if (preview || previewDark) {
    lines.push("## Preview", "");
    if (preview) lines.push(`![Light Preview](./${preview})`);
    if (previewDark) lines.push(`![Dark Preview](./${previewDark})`);
    lines.push("");
  }
  lines.push(
    "## Install",
    "",
    `Open **ScriptBoard → 社区 (Community)**, search for \`${id}\` (or **${name}**), and click **安装到本地 (Install)**.`,
    "",
  );
  if (changelog) {
    lines.push("## Changelog", "", changelog, "");
  }
  return lines.join("\n");
}

function allowRate(ip) {
  const now = Date.now();
  const arr = (ipHits.get(ip) || []).filter((t) => now - t < RATE_WINDOW_MS);
  if (arr.length >= RATE_MAX_PUBLISH) {
    ipHits.set(ip, arr);
    return false;
  }
  arr.push(now);
  ipHits.set(ip, arr);
  return true;
}

function json(data, status = 200, extraHeaders = {}) {
  return new Response(JSON.stringify(data), {
    status,
    headers: {
      "content-type": "application/json; charset=utf-8",
      ...CORS_HEADERS,
      ...extraHeaders,
    },
  });
}

function fail(status, message) {
  return json({ ok: false, error: message }, status);
}
