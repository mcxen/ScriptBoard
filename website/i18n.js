window.SB_I18N = {
  zh: {
    pageTitle: "盯盯板 ScriptBoard — 写一段脚本，长出你的桌面与菜单栏仪表盘",
    brandName: "盯盯板 · ScriptBoard",
    brandShort: "盯盯板",
    navOverview: "概览",
    navClient: "客户端全貌",
    navGetStarted: "开始使用",
    navFeatures: "高级组件",
    navMenubar: "菜单栏与悬浮条",
    navEditor: "可视化与脚本",
    navMcp: "MCP 与 AI 联动",
    navHowItWorks: "工作原理",
    navPrivacy: "隐私与安全",
    navPlatforms: "支持平台",
    navPricing: "开源免费",
    navResources: "资源",
    navDocs: "完整文档",
    navReleases: "下载安装包",
    navCommunity: "组件规范",
    navMore: "语言",

    heroTitlePrefix: "用轻量脚本，构建你的",
    heroTitleBrand: "ScriptBoard",
    heroTitleSuffix: "桌面与菜单栏看板",
    heroDesc:
      "用 Go 原生驱动，零 Electron 负担。一段 ES 模块或 .bar 组件，即可同时渲染为<u>首页数据卡片</u>、<u>菜单栏浮动面板</u>与<u>桌面置顶悬浮条</u>。内置 18+ 专业图表与交互组件，并自带 MCP 服务器让 AI 帮你写、测、看效果。",
    heroCtaDownload: "下载 v0.1.34",
    heroCtaGithub: "GitHub 仓库",
    heroStageCodeTag: "script · fx-live.js",
    heroStageWinTag: "实时渲染",
    heroHintClick: "点下方币种实时联动右侧预览",

    clientTitle: "客户端全貌",
    clientIntro:
      "一屏看清桌面客户端的完整布局：左侧导航、顶部视图与组件栏、可拖拽缩放的 Bento 卡片网格，以及浅色 / 深色两套 Paper & Ink 外观。",
    clientLight: "浅色",
    clientDark: "深色",
    clientThemeAria: "客户端截图主题",
    clientLightboxLabel: "客户端全貌大图",
    clientWindowTitle: "盯盯板 — 总览",
    clientZoomHint: "点击查看原图",
    clientZoomAria: "客户端全貌，点击放大",
    clientClose: "关闭",
    clientAltLight: "ScriptBoard 桌面客户端浅色首页全貌截图",
    clientAltDark: "ScriptBoard 桌面客户端深色首页全貌截图",
    clientCaption: "首页总览 · 14 个内置组件 · 1340 × 880。点击图片可放大查看完整界面。",
    clientFullLink: "打开原图 ↗",

    gsTitle: "开始使用",
    gsIntro:
      "单文件原生应用，一分钟装好即用。内置汇率、门市金价、世界时钟、IP 网络看板、Ping Monitor、日历、体重与 K 线等开箱即用组件。",
    gsStep1: "<strong>下载对应平台安装包：</strong>提供 macOS（Apple 芯片 / Intel）、Windows（amd64 / arm64）、Linux 与 Android 安装包。",
    gsStep2: "<strong>macOS 首次打开提示：</strong>应用使用临时签名（ad hoc），拖入「应用程序」后如遇拦截，在终端执行一次：",
    gsStep3: "<strong>国内高速镜像：</strong>每个 GitHub Release 页面末尾均附带 <a class=\"inline-link\" href=\"https://github.com/mcxen/ScriptBoard/releases/latest\" target=\"_blank\" rel=\"noopener noreferrer\">tvv.tw 加速镜像</a>，应用内设置也可自动切换更新源，全程 Ed25519 签名校验。",
    gsDlMac: "macOS 通用版",
    gsDlWin: "Windows 安装包",
    gsDlLinux: "Linux 包",
    gsDlAndroid: "Android APK",
    copyBtn: "复制",
    copiedBtn: "已复制",

    featTitle: "高级组件",
    featIntro:
      "以下均为 ScriptBoard 真实支持的组件形态与交互——直接点击、悬浮或切换模式体验。",

    f1Tag: "chart · area / candle / retro",
    f1Title: "实时行情、K 线与十字线巡检",
    f1Desc:
      "支持折线、面积、K 线、空心 K 线、美国线及三种复古像素样式。鼠标滑过图表即可实时跟随十字线、高亮单点并联动顶部等宽大数字与区间涨跌；支持点击币种或维度即时切换。",
    f1ModeArea: "面积图",
    f1ModeCandle: "K 线",
    f1ModeRetro: "复古网格",
    f1High: "日内最高",
    f1Low: "日内最低",
    f1Avg: "区间均值",
    f1Amp: "区间振幅",
    f1HoverTip: "悬浮曲线查看十字线与点位详情",

    f2TagCard: "首页卡片 · gold-kv.js",
    f2TagBar: "菜单栏 · 浮动面板 / 下拉菜单",
    f2Title: "一处脚本，桌面卡片与菜单栏双形态",
    f2Desc:
      "同一个组件可同时作为首页卡片与顶部菜单栏常驻项。点击菜单栏图标可按需设为「浮动面板」、「原生下拉菜单」或「打开详情」，并支持浅色 / 深色毛玻璃外观实时预览。",
    f2ModePanel: "浮动面板",
    f2ModeMenu: "下拉菜单",
    f2ThemeLight: "浅色",
    f2ThemeDark: "深色",
    f2SpotLabel: "实时现货金价",
    f2Updated: "刚刚更新",

    f3Tag: "bento · ip-dashboard.js",
    f3Title: "Bento 嵌套看板：IP 与 12 轮网络连通性矩阵",
    f3Desc:
      "内置 netprobe 并发探测能力：左侧显示出口 IP（支持一键隐私打码）、归属地与 ASN；右侧实时绘制 6 站点 × 12 轮延迟点阵，悬浮每个小格可看精确毫秒数；底部一键切换分流节点或重新探测。",
    f3ProbeBtn: "立即探测",
    f3Probing: "探测中…",
    f3MaskTitle: "切换 IP 隐私打码",
    f3RouteLabel: "分流出口",

    f4Tag: "progressBar · matrix / neon / ring",
    f4Title: "LED 点阵发光矩阵、霓虹灯管与完成度环",
    f4Desc:
      "面向系统遥测与目标追踪的高密度视觉组件。默认保持 Paper & Ink 克制风格，需要仪表盘氛围时可显式开启 7 行深色 LED 点阵（支持呼吸流光）、霓虹灯管或 Apple Watch 式同心完成度环。",
    f4ModeMatrix: "LED 点阵",
    f4ModeNeon: "霓虹灯管",
    f4ModeRing: "完成度环",

    f5TagLeft: "clock · world-clock.js",
    f5TagRight: ".bar · Ping Monitor",
    f5Title: "实时多时区时钟与 .bar 交互式运维组件",
    f5Desc:
      "时钟组件支持世界多时区、指针表盘与大字数字三种形态秒级跳动。右侧为原生 .bar XML 组件，支持自定义输入参数、点击即测 RTT 延迟与抖动曲线，并具备持久化存储与 Cookie 会话能力。",
    f5World: "世界",
    f5Analog: "指针",
    f5Digital: "数字",
    f5PingBtn: "Ping",
    f5Min: "最小",
    f5Max: "最大",
    f5Jitter: "抖动",
    f5Loss: "丢包",

    f6Tag: "floatingBar · desktop capsule",
    f6Title: "桌面置顶悬浮条，一眼扫过全部关键指标",
    f6Desc:
      "除了 macOS 顶部菜单栏，ScriptBoard 还提供跨平台桌面置顶胶囊条（Windows 默认开启，macOS / Linux 可选），自动汇总已开启的菜单栏组件，点击任意胶囊即在下方展开交互浮层。",
    f6Hint: "点击胶囊中的任意指标展开实时浮层",

    mbTitle: "菜单栏、.bar 组件与 Cookie 会话",
    mbIntro:
      "不只限于静态读数：ScriptBoard 把普通 JS 脚本与声明式 .bar XML 组件统一纳入「菜单管理」，支持多形态停靠与受控登录态。",
    mbList1: "<strong>双格式统一：</strong>普通 ES 模块脚本（导出 <code>menubar</code> 与 <code>menu</code>）和 <code>.bar</code> XML 组件共享同一套菜单栏、侧栏停靠、快捷键与浮动面板引擎。",
    mbList2: "<strong>内置 Cookie 会话管理：</strong>支持直接粘贴 <code>curl</code> 命令或 Cookie 字符串并按域名隔离注入请求，也可通过内置凭据提供器完成需要登录的数据抓取。",
    mbList3: "<strong>多显示器自适应：</strong>支持「跟随点击」、「内接显示器」或「外接显示器」定位，浮窗贴合屏幕边缘不遮挡工作区。",

    edTitle: "可视化 + 源码双模式，与内置数据表",
    edIntro:
      "不会写代码也能做高级组件；会写代码则拥有完整自由度。",
    edList1: "<strong>10 套可视化组件模板：</strong>包含进度条、完成度环、环形占比、待办清单、状态面板、交互表格、倒计时、世界时钟、打卡热力格与折线图，支持兼容组件<strong>原地无损互换</strong>。",
    edList2: "<strong>双览实时预览：</strong>详情页左侧专注表单或源码，右侧同时支持「中卡 / 大卡 / 菜单面板 / 双览」即时预览。",
    edList3: "<strong>内置数据表：</strong>无需写脚本，直接导入 Excel（.xlsx）或 CSV（兼容 GBK）或从表格粘贴数据，自动生成趋势图表与首页卡片，支持排序、筛选与带 BOM 的 CSV 导出。",

    mcpTitle: "内置 MCP 服务器，让 AI 直接开发组件",
    mcpIntro:
      "在「设置 → MCP 服务器」一键启动本地 MCP 服务，让 Claude Code、Cursor、Codex 等 AI 助手直接读写组件、执行校验、甚至截图自检明暗双主题视觉效果。",
    mcpList1: "<strong>开发闭环工具：</strong>提供 <code>plugin_guide</code>、<code>bar_guide</code>、<code>script_check</code>、<code>bar_check</code>、<code>bar_run</code> 与 <code>bar_preview</code>，AI 写完自动跑通数据并检查排版。",
    mcpList2: "<strong>快速接入：</strong>在 AI 客户端添加本地 MCP 入口即可直连当前工作区：",

    hiwTitle: "工作原理",
    hiwIntro:
      "ScriptBoard 基于 Go + MyGo 原生界面引擎与内置 moejs 轻量 JavaScript 运行时构建，脚本只负责声明数据与结构，渲染、动画、主题与全屏交互由原生宿主统一完成。",
    hiwList1: "<strong>零浏览器壳负担：</strong>相比 Electron 应用占用极低内存与 CPU，冷启动秒开，常驻后台毫无压力。",
    hiwList2: "<strong>数据与表现解耦：</strong>脚本返回标准化 JSON（<code>big</code>、<code>sub</code>、<code>chart</code>、<code>progressBar</code>、<code>bento</code>、<code>menubar</code> 等），宿主自动适配桌面大屏、菜单栏小窗与手机排版。",
    hiwList3: "<strong>离线缓存与降级：</strong>每个网络数据源均保留本地缓存，离线模式或接口波动时优雅展示上次数据与更新时间，不白屏、不卡顿。",

    privTitle: "隐私与安全",
    privIntro:
      "所有脚本、数据表、凭据与网络请求均运行在你自己的设备上，无任何强制云账号或埋点追踪。",
    privList1: "<strong>显式按脚本授权：</strong>非内置脚本若声明需要读取本机文件（<code>files</code>）或执行命令（<code>command</code>），必须在编辑器中经你手动点击授权后才会放行，且可随时一键撤销。",
    privList2: "<strong>数据留在本地：</strong>行情历史、体重记录、Cookie 会话与个人脚本均保存在本机数据目录；联网仅访问脚本明确声明的数据源。",
    privList3: "<strong>Ed25519 签名更新：</strong>自动更新包强制校验发布者公钥签名，即便通过第三方加速镜像下载也无法篡改。",

    platTitle: "支持平台与双外观",
    platIntro:
      "一套代码库覆盖桌面与移动端，内建克制的 Paper & Ink 现代纸墨风与情怀满格的经典 Mac OS 9 像素皮肤。",
    platList1: "<strong>桌面端：</strong>macOS（Apple Silicon & Intel）、Windows（amd64 & arm64）、Linux（.deb & .tar.gz），支持 12 列自由拖拽编辑布局与 70%–160% 全局缩放。",
    platList2: "<strong>移动端：</strong>Android（.apk）自适应双列卡片与底部标签栏，支持长按菜单与离线查看。",
    platList3: "<strong>双语言与双外观：</strong>界面与内置脚本完整支持中文 / English 实时切换，深浅主题跟随系统，并可一键切换 Mac OS 9 复古界面。",

    priceTitle: "开源免费",
    priceIntro:
      "完全免费，基于开源协议发布在 GitHub。无需订阅，无需绑定账号，你可以直接下载二进制包，也可以自行编译或贡献社区组件。",
    priceList1: "<strong>安装包：</strong>GitHub Releases 永久免费提供全平台构建与镜像加速。",
    priceList2: "<strong>二次开发：</strong>使用 Go 与 MyGo 工具链即可在本地构建运行，欢迎提交 PR 与组件模板。",

    footerDocs: "完整文档",
    footerReleases: "历史版本",
    footerGithub: "GitHub",
    footerNote: "盯盯板 · ScriptBoard — 开源原生桌面与菜单栏脚本看板。使用 Go、MyGo 与 moejs 构建。",
  },

  en: {
    pageTitle: "ScriptBoard — Turn Lightweight Scripts into Native Desktop & Menu Bar Widgets",
    brandName: "ScriptBoard",
    brandShort: "ScriptBoard",
    navOverview: "Overview",
    navClient: "Client overview",
    navGetStarted: "Get started",
    navFeatures: "Widgets",
    navMenubar: "Menu bar & Dock",
    navEditor: "Visual & Code",
    navMcp: "MCP & AI",
    navHowItWorks: "How it works",
    navPrivacy: "Privacy & security",
    navPlatforms: "Platforms",
    navPricing: "Open source",
    navResources: "Resources",
    navDocs: "Documentation",
    navReleases: "Releases",
    navCommunity: "Widget spec",
    navMore: "Language",

    heroTitlePrefix: "Build your desktop & menu bar board with",
    heroTitleBrand: "ScriptBoard",
    heroTitleSuffix: "",
    heroDesc:
      "A native Go application with zero Electron overhead. Write a tiny ES module or .bar component and render it simultaneously as a <u>home dashboard card</u>, a <u>menu bar floating panel</u>, and a <u>desktop floating status bar</u>. Ships with 18+ rich charts & widgets plus a built-in MCP server for AI agents.",
    heroCtaDownload: "Download v0.1.34",
    heroCtaGithub: "Star on GitHub",
    heroStageCodeTag: "script · fx-live.js",
    heroStageWinTag: "Live render",
    heroHintClick: "Click a currency below to drive the live preview",

    clientTitle: "The whole client, at a glance",
    clientIntro:
      "See the complete desktop layout in one frame: navigation rail, view and widget toolbar, resizable Bento grid, and both Paper & Ink appearances.",
    clientLight: "Light",
    clientDark: "Dark",
    clientThemeAria: "Client screenshot theme",
    clientLightboxLabel: "Full client overview",
    clientWindowTitle: "ScriptBoard — Overview",
    clientZoomHint: "Click to view full size",
    clientZoomAria: "Full client overview, click to enlarge",
    clientClose: "Close",
    clientAltLight: "Full ScriptBoard desktop client home screen in light appearance",
    clientAltDark: "Full ScriptBoard desktop client home screen in dark appearance",
    clientCaption: "Home overview · 14 built-in widgets · 1340 × 880. Click the image to inspect the full interface.",
    clientFullLink: "Open original ↗",

    gsTitle: "Get started",
    gsIntro:
      "Install a single native binary in under a minute. Built-in widgets for Live FX, Gold Prices, World Clock, IP & Network Board, Ping Monitor, Calendar, Weight, and K-Line charts work out of the box.",
    gsStep1: "<strong>Download for your platform:</strong> native builds for macOS (Universal Apple Silicon & Intel), Windows (amd64 & arm64), Linux, and Android.",
    gsStep2: "<strong>macOS first launch:</strong> builds are ad-hoc signed. After dragging into Applications, clear quarantine once if Gatekeeper prompts:",
    gsStep3: "<strong>Built-in auto-updates:</strong> every release is signed with Ed25519 keys and includes both GitHub and <a class=\"inline-link\" href=\"https://github.com/mcxen/ScriptBoard/releases/latest\" target=\"_blank\" rel=\"noopener noreferrer\">tvv.tw mirror links</a>.",
    gsDlMac: "macOS Universal",
    gsDlWin: "Windows Setup",
    gsDlLinux: "Linux Package",
    gsDlAndroid: "Android APK",
    copyBtn: "Copy",
    copiedBtn: "Copied",

    featTitle: "Advanced widgets",
    featIntro:
      "Every preview below models a real ScriptBoard widget engine — click tabs, hover charts, mask IPs, or trigger live probes directly.",

    f1Tag: "chart · area / candle / retro",
    f1Title: "Live market telemetry, candlesticks & crosshair inspection",
    f1Desc:
      "Area, line, OHLC candlesticks, hollow candles, and three retro pixel styles. Hover anywhere across the chart to track exact values with a vertical crosshair, live tabular numerals, and instant currency switching.",
    f1ModeArea: "Area",
    f1ModeCandle: "Candle",
    f1ModeRetro: "Retro Grid",
    f1High: "Day High",
    f1Low: "Day Low",
    f1Avg: "Average",
    f1Amp: "Amplitude",
    f1HoverTip: "Hover chart to inspect point & crosshair readout",

    f2TagCard: "Home card · gold-kv.js",
    f2TagBar: "Menu bar · panel / dropdown",
    f2Title: "One script, dual surfaces: Home card + Menu bar",
    f2Desc:
      "The same widget lives on your home grid and in the top menu bar. Switch click behavior between a translucent Floating Panel, native Dropdown Menu, or Full Detail view — with live Light and Dark appearance preview.",
    f2ModePanel: "Floating panel",
    f2ModeMenu: "Dropdown",
    f2ThemeLight: "Light",
    f2ThemeDark: "Dark",
    f2SpotLabel: "Live Spot Gold",
    f2Updated: "Updated just now",

    f3Tag: "bento · ip-dashboard.js",
    f3Title: "Bento network board: IP & 12-round latency matrix",
    f3Desc:
      "Powered by ScriptBoard's native netprobe engine. View exit IP (with one-click privacy masking), geolocation & ASN on the left, a 6-site × 12-round connectivity dot matrix on the right, and switchable routing pills below.",
    f3ProbeBtn: "Probe now",
    f3Probing: "Probing…",
    f3MaskTitle: "Toggle IP privacy mask",
    f3RouteLabel: "Exit route",

    f4Tag: "progressBar · matrix / neon / ring",
    f4Title: "LED dot-matrix, neon tubes & concentric rings",
    f4Desc:
      "High-density telemetry widgets for system metrics, goals, and quotas. Clean Paper & Ink by default, with explicit opt-in modes for 7-row glowing LED dot matrices, neon tubes, and Apple Watch–style concentric completion rings.",
    f4ModeMatrix: "LED Matrix",
    f4ModeNeon: "Neon Tube",
    f4ModeRing: "Concentric Rings",

    f5TagLeft: "clock · world-clock.js",
    f5TagRight: ".bar · Ping Monitor",
    f5Title: "Ticking world clock & interactive .bar monitors",
    f5Desc:
      "Real-time multi-timezone clocks with world list, analog dial, and digital hero views. Paired with native .bar XML widgets featuring configurable inputs, live RTT/jitter sparklines, persistent storage, and cookie sessions.",
    f5World: "World",
    f5Analog: "Analog",
    f5Digital: "Digital",
    f5PingBtn: "Ping",
    f5Min: "Min",
    f5Max: "Max",
    f5Jitter: "Jitter",
    f5Loss: "Loss",

    f6Tag: "floatingBar · desktop capsule",
    f6Title: "Always-on-top floating status bar",
    f6Desc:
      "Beyond the macOS menu bar, ScriptBoard ships a cross-platform floating status capsule (enabled by default on Windows, optional on macOS & Linux). Click any live ticker pill to open its interactive flyout right below.",
    f6Hint: "Click any ticker pill in the capsule to open its flyout",

    mbTitle: "Menu bar, .bar widgets & Cookie sessions",
    mbIntro:
      "More than static readouts: ScriptBoard unifies ES module scripts and declarative .bar XML panels under one Menu Bar Manager.",
    mbList1: "<strong>Unified capabilities:</strong> both standard JS scripts (exporting <code>menubar</code> & <code>menu</code>) and <code>.bar</code> XML widgets share menu bar placement, sidebar docks, shortcuts, and floating panels.",
    mbList2: "<strong>Built-in Cookie sessions:</strong> paste a <code>curl</code> command or Cookie string once to attach domain-scoped headers automatically, or connect credential providers for authenticated endpoints.",
    mbList3: "<strong>Multi-display aware:</strong> anchor panels to Follow Click, Built-in Display, or External Display so overlays never get lost across monitors.",

    edTitle: "Visual + Code editor & native Data Tables",
    edIntro:
      "Build polished widgets without writing code — or drop straight into clean ES modules whenever you want full control.",
    edList1: "<strong>10 visual templates:</strong> progress bars, rings, donuts, checklists, KV panels, tables, countdowns, world clocks, contribution grids, and line charts — with lossless <strong>in-place component swapping</strong>.",
    edList2: "<strong>Dual live preview:</strong> edit visually or in code on the left while previewing Medium Card, Large Card, Menu Panel, or Dual View on the right.",
    edList3: "<strong>Native data tables:</strong> import Excel (.xlsx) or CSV files (including GBK encoding) or paste spreadsheet cells directly to auto-generate charts and home cards.",

    mcpTitle: "Built-in MCP server for AI agents",
    mcpIntro:
      "Toggle the local MCP server in Settings → MCP Server to let Claude Code, Cursor, or Codex author, validate, execute, and visually inspect your widgets.",
    mcpList1: "<strong>Closed-loop widget tools:</strong> exposes <code>plugin_guide</code>, <code>bar_guide</code>, <code>script_check</code>, <code>bar_check</code>, <code>bar_run</code>, and <code>bar_preview</code> (with light/dark screenshots).",
    mcpList2: "<strong>Connect in seconds:</strong> point any MCP-capable coding agent to ScriptBoard's local server:",

    hiwTitle: "How it works",
    hiwIntro:
      "Built in Go with MyGo native UI rendering and the embedded moejs JavaScript runtime. Scripts only describe data and structure; the native host handles layout, charts, theming, and full-screen inspection.",
    hiwList1: "<strong>No browser shell bloat:</strong> tiny memory footprint, instant cold start, and smooth background polling without running Chromium.",
    hiwList2: "<strong>Declarative rendering:</strong> scripts return structured JSON (<code>big</code>, <code>sub</code>, <code>chart</code>, <code>progressBar</code>, <code>bento</code>, <code>menubar</code>), adapting cleanly to desktop, menu bar, and phone viewports.",
    hiwList3: "<strong>Offline resilient:</strong> every remote source caches locally so widgets stay legible with freshness timestamps when offline.",

    privTitle: "Privacy and security",
    privIntro:
      "Everything runs locally on your machine. No ScriptBoard cloud account, no telemetry, and no hidden tracking.",
    privList1: "<strong>Explicit per-script grants:</strong> user or community scripts requesting local file access (<code>files</code>) or commands (<code>command</code>) stay blocked until you explicitly grant permission — and can be revoked anytime.",
    privList2: "<strong>Local-first storage:</strong> metrics, tables, cookies, and custom scripts remain in your local app data directory.",
    privList3: "<strong>Ed25519 signed updates:</strong> auto-updates verify cryptographic signatures against the embedded public key before installing.",

    platTitle: "Works everywhere, in two skins",
    platIntro:
      "One codebase across desktop and mobile, featuring the quiet Paper & Ink default theme and a pixel-authentic Classic Mac OS 9 skin.",
    platList1: "<strong>Desktop:</strong> macOS (Apple Silicon & Intel), Windows (amd64 & arm64), and Linux (.deb & .tar.gz) with a 12-column drag-and-resize grid and 70%–160% UI scale.",
    platList2: "<strong>Mobile:</strong> Android (.apk) with responsive 2-column cards, bottom navigation bar, and touch sheets.",
    platList3: "<strong>Bilingual & themed:</strong> instant Chinese / English switching across chrome and built-in scripts, system-synced Light/Dark themes, plus Mac OS 9 mode.",

    priceTitle: "Pricing",
    priceIntro:
      "Free and open source on GitHub. No subscriptions, no paywalls, and no account required.",
    priceList1: "<strong>Binaries:</strong> free prebuilt installers for all platforms on GitHub Releases.",
    priceList2: "<strong>Hackable:</strong> build from source with Go and MyGo, fork your own widgets, or contribute templates via pull request.",

    footerDocs: "Full documentation",
    footerReleases: "Releases",
    footerGithub: "GitHub",
    footerNote: "ScriptBoard — Open-source native desktop & menu bar script dashboard. Built with Go, MyGo, and moejs.",
  },
};
