# 社区组件宣传片 · One widget. Three ways to use it.

[文档目录](README.md) · [MyGo 渲染命令](../tools/promo/README.md#community-widgets) · [市场清单快照](https://github.com/mcxen/ScriptBoard-Market/blob/d661af94e9c02b6de76cf1ee792f3a1f83ad8f7a/index.json)

这支 48 秒的英文短片围绕一个动作展开。用户从首页看见感兴趣的帖子，在菜单栏选中它，再在详情页读完讨论。场景切换时，观众能靠相同的标题、作者和头像认出那条帖子。

## 分镜与卖点

| 时间 | 画面和操作 | 观众能看见的特点 |
| --- | --- | --- |
| 00:00–00:04 | 社区组件从两侧进入，读帖、天气、时钟和网络面板同屏 | 社区组件各有自己的布局和操作方式 |
| 00:04–00:07 | V2EX Reader 的 **Card** 展示前两条标题 | 在首页扫一眼热门话题 |
| 00:07–00:11 | 点击菜单栏 V2EX，**Panel** 向下展开到五条主题，选择第一条 | 下拉面板可以直接选帖并打开详情 |
| 00:11–00:16 | **Detail** 展开为频道、主题列表、正文与回复三栏，再选第二条 | 匿名阅读公开内容，切帖时列表仍在手边 |
| 00:16–00:20 | 窗口收窄，保留第二条主题及评论 | 同一个阅读器按宽度重排，窄屏一次专注一层内容 |
| 00:20–00:29 | IP Dashboard 从卡片进入详情，打开 Hide IP，点选出口 | 六站点、每站十二次采样，显示延迟和超时。遮住地址后仍能查看出口位置、运营商和关联站点 |
| 00:29–00:34 | World Clock Map 从城市列表选中东京，再展开地图 | 本地时间、时差与昼夜分界线一起看 |
| 00:34–00:38 | Pastel Weather 从紧凑面板切到横向看板 | 眼前温度、分时趋势与七天预报各有合适的显示空间 |
| 00:38–00:43 | CoolAPK Reader 旁边依次显示 WebView 登录和用户自己的站点 Cookie | 支持登录的组件可以展示用户有权访问的内容。两种方式可选，具体取决于站点和组件 |
| 00:43–00:48 | 同一 V2EX 主题的 Card、Panel、Detail 并排出现，收尾为 ScriptBoard 标志与官网 | 一个组件适配三种阅读深度 |

## 选片依据

逐一核对了 `ScriptBoard-Market` 的 `d661af9` 快照中 25 份清单和对应的脚本入口，其中 15 个 `.bar`、10 个 JS。22 份清单同时声明 `home`、`panel`、`detail`。具备三个入口的组件也可能复用布局，选片优先考虑能清晰演示操作前后变化的组件。下表按使用场景分组，未按安装量排名。

| 场景 | 组件 ID | 选择理由 |
| --- | --- | --- |
| 轻量阅读 | `v2ex-reader` 1.1.1、`coolapk-reader` 1.2.1 | V2EX 有独立卡片、列表和三栏详情，适合做主线。酷安单独解释可选登录 |
| 轻量网络看板 | `ip-dashboard` 1.2.2、`edge-health-glass` 1.1.1、`sb-ping-bar`、`wifi-permit`、`open-slum` | IP 看板能连续演示查看、遮罩、展开。Edge Health 只在片头展示示例布局。其他三项适合单独介绍监测 |
| 多时区与计划 | `world-clock-map` 1.5.1、`world-clock`、`year-countdown` | 地图把选中城市的结果直接呈现在地理位置上 |
| 天气与空气 | `weather-pastel-cards` 1.3.1、`sb-weather-bar`、`aqi-neon` | 彩色天气面板展开后，温度和预报的布局变化最清楚 |
| 用量与配额 | `agy-resets`、`agy-resets-card`、`magpie-quotas`、`magpie-quotas-card` | 热力图、时间线和额度趋势适合开发者专题 |
| 行情 | `fx-rates`、`gold-kv`、`crypto-spot` | 分时曲线、周期切换和报价可另做一组对照 |
| 生活与媒体 | `anime-airing`、`anime-trending`、`douban-daily-poster`、`bing-wallpapers`、`makeup-mirror` | 海报、图库和相机预览各有独立场景。本片集中在读帖和看板 |

## 演示范围

- 组件画面来自 ScriptBoard 的离线渲染。V2EX 使用虚构英文帖子和回复。预览中先触发 `panel-topics` 的 `change`，再点击 `choose:700002`，并用同一选择渲染窄屏。
- IP 看板使用仓库测试数据，片中延迟和地址仅作示例。天气组件开启内置演示模式。时钟显示采集画面时的时间。
- V2EX 只读公开内容，不需要 Cookie。酷安使用离线示例列表，禁用了定时取数。登录方式由字幕说明，圆点为动画，未使用任何真实账户或 Cookie。
- 指针、菜单栏示意、镜头和窗口过渡由 MyGo 合成。安装后可用的窗口取决于[组件配置和平台](component-surfaces.md)。
