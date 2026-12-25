# Detail 样式规范与节点清单

本文档面向 `.bar` 组件作者与 AI 助手（与 MCP `bar_detail_schema` 返回的机器可读结构保持一致），定义了 ScriptBoard 详情页（`detail` surface）的共享设计 Token、布局模式行为、全部节点与交互控件规格，以及 MCP 开发验收闭环。

关联文档：[组件详情与数据详情](component-details.md) · [`.bar` 菜单栏设计指南](bar-design-guide.md)

---

## 1. 声明契约与布局模式（`detail-layout`）

在 `.bar` 根节点声明 `surfaces` 与 `detail-layout`，一次 `render(env)` 返回独立的 `panel` 与 `detail` 树（共享状态，不共享布局）：

```xml
<bar id="my-widget" surfaces="panel,detail" detail-layout="split">
  ...
</bar>
```

| `detail-layout` | 默认窗口尺寸 | 内容宽度限制 | 窄屏行为（< 680 DIP） | 适用场景 |
| --- | --- | --- | --- | --- |
| `centered`（默认） | `860 × 640` | `maxWidth: 1120` + 外侧 `20` DIP 留白，外层自带滚动 | 自动收缩至可用宽度，控件按 `MinWidth(0)` / `Wrap` 不溢出 | 仪表盘、文章、表单配置页、单栏报告 |
| `split` | `980 × 680` | 铺满视口（无 `maxWidth`），根节点通常为 `Split` | 宽度低于 `collapseWidth`（默认 `680`）自动折叠为单栏：`activeDetail=false` 显示侧栏，`true` 显示顶部 `36px` 返回栏 + 正文 | 列表 + 内容双栏工作台（如 `sb-rhythm`、`detail-controls-demo.bar`） |
| `full` | `860 × 640` | 铺满视口（无 `maxWidth`） | 由组件内部 `Scroll` / `Row(wrap: true)` 响应适配 | 宽表格、地图、多列自定义工作台 |

根节点支持覆盖尺寸：`preferredWidth`（`320..1440`）、`preferredHeight`（`240..1080`）、`maxWidth`（`320..1600`，仅 `centered`）、`layout`（`centered | split | full`）。

---

## 2. 共享样式 Token（`src/internal/barui/detail_style.go`）

Detail 渲染层与主应用 Paper & Ink 视觉体系（`src/skin.go`）统一，禁止在组件或渲染器中散落硬编码黑白颜色与随意字号。

### 2.1 间距、密度与断点 Token（DIP）

| Token | 常量名 | 值 | 用途 |
| --- | --- | --- | --- |
| 画布留白 | `DetailCanvasPadding` | `20` | `centered` 详情页外边距 |
| 区块间距 | `DetailSectionGap` | `16` | 一级区块 / 卡片之间纵向间距 |
| 组间距 | `DetailGroupGap` | `12` | 卡片内分组、图文与控制行间距 |
| 元素间距 | `DetailItemGap` | `8` | 列表项、Radio 选项、Gallery 网格项间距 |
| 控件间距 | `DetailControlGap` | `6` | 按钮组、视频与标题间、返回栏内间距 |
| 表单标签间距 | `DetailFieldLabelGap` | `4` | 字段标签 / 描述与输入控件之间 |

**语义间距档位（`gap` prop，适用于 `Gallery`、`CardGrid`、`CollectionView`、`Skeleton`）**：

| 档位 | 值（DIP） |
| --- | --- |
| `"none"` | `0` |
| `"xs"` | `4` |
| `"sm"` | `8` |
| `"md"` | `12` |
| `"lg"` | `16` |

**列表密度档位（`density` prop，适用于 `List`、`KeyValue`）**：

| 档位 | 上下内边距 | 左右内边距 | 最小行高 | 缩略图默认尺寸 | 标题字号 |
| --- | --- | --- | --- | --- | --- |
| `"compact"`（紧凑） | `6` | `10` | `36` | `32` | `12.5` |
| `"standard"`（标准，默认） | `10` | `12` | `48` | `40` | `13` |
| `"comfortable"`（宽松） | `14` | `14` | `60` | `48` | `14` |

**响应式断点默认值**：
- `Split` 折叠宽度：`680` DIP（手机宽度 `390` 自动折叠为单栏）
- `CategoryRail` 侧栏默认宽度：`136` DIP（`88..280`），折叠宽度：`640` DIP（`< 640` 自动折叠为顶部横向分类胶囊条）
- `CardRail` 下一张露出提示宽度（`peek`）：`28` DIP（`0..120`），卡宽范围 `100..520` DIP
- `Gallery` 网格最小列宽：`160` DIP（自动按图数均衡 1/2/3/4/9 图排布，不留空白幽灵列；指定 `columns` 时允许降到 `112` DIP 后自动减列，窄屏不溢出）
- `CardGrid` 最小列宽：`200` DIP（窄屏自动折叠为单列）

### 2.2 字号层级（DIP）

| 层级 | 常量名 | 字号 | 推荐字重 | 用途 |
| --- | --- | --- | --- | --- |
| 页面标题 | `DetailFontPageTitle` | `22` | `600` | 详情页顶部主标题 |
| 区块标题 | `DetailFontSectionTitle` | `15` | `600` | 卡片/分节标题 |
| 正文 | `DetailFontBody` | `14` | `400` | `Markdown`（行高 `1.6`）、`RichText`（行高 `1.55`） |
| 控件文字 | `DetailFontControl` | `12.5` | `500` | `Select`、`RadioGroup`、`Switch`、`Stepper`、`Input`、返回按钮、媒体标题 |
| 辅助说明 | `DetailFontCaption` | `11.5` | `400` | 控件 `description`、媒体 `caption`、副标题 |
| 标签 / 微指标 | `DetailFontLabel` | `11` | `500–600` | 表单 `label`、`Segmented`、`Badge`、进度计数（配合 `fontFeatures: "tnum"`） |

> 可读性底线：`AuditDetailSnapshot` 会对 `< 10` DIP 的 `Text` 发出告警。

### 2.3 圆角与控件尺寸（DIP）

| Token | 常量名 | 值 | 用途 |
| --- | --- | --- | --- |
| 弹层 / Lightbox | `DetailRadiusLightbox` | `14` | 画廊全屏灯箱面板 |
| 卡片 | `DetailRadiusCard` | `12` | `$ui.card` 容器 |
| 媒体舞台 | `DetailRadiusMedia` | `10` | `Gallery`、`Video` 舞台与悬浮控制条 |
| 表单控件 | `DetailRadiusControl` | `8` | `Select` 触发器、`RadioGroup(card)`、`Stepper`、`Button` |
| 子项 / 选项 | `DetailRadiusItem` | `7` | 下拉菜单项、返回按钮、`Segmented` 选中块、缩略图 |
| 胶囊 | `DetailRadiusPill` | `999` | `Badge`、计数角标 |
| 控件最小高度 | `DetailControlMinHeight` | `32` | `Select` 触发器高度 |
| 步进按钮 | `DetailStepperBtnSize` | `28` | `Stepper` `−` / `+` 按钮尺寸 |

### 2.4 语义色彩与深浅色适配

- 画布背景由 `DetailCanvasBG(dark)` 统一提供：浅色 `#F5F4F0`，深色 `#131314`。
- 组件内一律使用语义 Token，自动适配浅色、深色与毛玻璃：
  - **表面**：`surface`、`surfaceCard`、`surfaceElevated`、`surfaceSubtle`、`surfaceHover`、`surfacePressed`
  - **文本**：`text`、`textMuted`、`textFaint`
  - **语义色 / 浅底**：`accent` / `accentSurface`、`success` / `successSurface`、`warning` / `warningSurface`、`danger` / `dangerSurface`、`purple` / `purpleSurface`、`cyan` / `cyanSurface`、`neutral` / `neutralSurface`
  - **边框**：`border`、`borderStrong`、`transparent`
- 媒体深色浮层（Gallery 箭头/角标、Lightbox、Video 播放器控制条）统一走 `detailChrome()` 调色板，避免重复硬编码 RGBA。

---

## 3. Detail 节点与控件规格清单

### 3.1 布局节点

| 节点 | `$ui` 快捷函数 | 核心 Props | 回调 | 布局说明 |
| --- | --- | --- | --- | --- |
| `Split` | `$ui.masterDetail(opts)` | `key`, `layout`, `sidebarWidth`(300, `180..520`), `collapseWidth`(680, `360..1200`), `activeDetail`, `backLabel`, `preferredWidth`, `preferredHeight` | `onBack()` | 必须包含 2 个子节点 `[sidebar, detail]`；宽屏可拖拽分栏，窄屏自动折叠并显示 `36px` 返回栏 |
| `List` | `$ui.list(items, props)` | `key`, `items: [{ id?, title, subtitle?, description?, icon?, thumb?, dot?, trailing?/value?, meta?, badge?, badgeTone?, chevron?, active?, disabled? }]`, `density`(`compact\|standard\|comfortable`), `dividers`(true), `bordered`(false), `selected`, `chevron`, `thumbSize`, `thumbAspect`(`1:1`), `emptyTitle`, `emptyIcon`, `auth` | `onSelect(id)` | 平台负责行高、分割线、hover/pressed/选中高亮与窄屏省略；空数组自动渲染 `EmptyState` |
| `CollectionView` | `$ui.collectionView(opts)` | `key`, `title`, `subtitle`, `showCount`(true), `view`(`grid\|list`), `defaultView`(`grid`), `views`, `items`, `selected`, `defaultSelected`, `grid: { columns, minColumnWidth, aspectRatio, gap, radius, fit, lightbox, showCaption, card }`, `list: { density, dividers, bordered, thumbSize, thumbAspect, chevron }`, `height`/`maxHeight`/`fillHeight`/`scrollable`, `loading`, `emptyTitle` | `onViewChange(view)`, `onSelect(id)` | 同一份数据或两个子视图在网格/列表之间一键切换；内置分段切换栏，切换时保持滚动位置与选中状态（详见第 3.2.1 节） |
| `CardGrid` | `$ui.cardGrid(items, props)` | `key`, `items: [{ id?, title, subtitle?, value?, unit?, delta?, deltaTone?, badge?, icon?, thumb?, description?, footer?, tone?, disabled? }]` 或自定义 `children`, `columns`(`1..6`), `minColumnWidth`(200), `gap`(`none\|xs\|sm\|md\|lg` 或数值), `variant`(`card\|subtle\|outlined`), `radius`(12), `selected` | `onSelect(id)` | 按容器宽度自动计算列数并在窄屏折叠，等宽对齐无溢出 |
| `CategoryRail` | `$ui.categoryRail(opts)` | `key`, `categories: [str \| { id, label, badge?, badgeTone?, subtitle?, icon?, group?, disabled? }]`, `sections: [{ id, title, subtitle?, badge?, badgeTone?, content? }]`, `activeCategory`/`selected`/`value`, `defaultCategory`/`defaultSelected`, `layout`(`full\|split\|centered`, 默认 `full`), `railWidth`(136, `88..280`), `collapseWidth`(640, `360..1200`), `accentColor`(`accent`), `scrollSpy`(true), `defaultCollapsedGroups`, `sectionGap`(20) | `onSelect(categoryId)` | 左侧分类栏 + 右侧分段内容区双向联动：点左定位右、滚右高亮左（scroll-spy）、支持分组折叠，窄屏（`< collapseWidth`）自动折叠为顶部横向滚动胶囊条；选中态可平台托管或组件受控 |
| `CardRail` | `$ui.cardRail` / `$ui.hScroll` | `key`, `variant`(`image\|rank\|overlay`), `items: [{ id?, title, subtitle?, footer?, meta?, src?/thumb?/image?, rank?, badge?, badgeTone?, trailing?/value?, overlayTitle?/percent?, overlaySubtitle?, tags?: string[], active?, disabled? }]` 或自定义 `children`, `cardWidth`(`100..520`), `peek`(28, `0..120`), `gap`(`none\|xs\|sm\|md\|lg` 或数值), `aspectRatio`(`4:3`), `rows`(`1..5`, `rank` 堆叠行数), `radius`(12), `selected`, `auth` | `onSelect(id)` | 横向滚动卡片行，自动按容器宽度计算卡宽并在右侧露出下一张一角（`peek`）提示可滑；支持排行榜卡（`rank`）、图片卡（`image`）与叠字百分比卡（`overlay`）三种变体 |
| `Column` / `Row` / `Box` | `h(...)` / `$ui.card` | `gap`, `padding`, `fillWidth`, `fillHeight`, `maxWidth`, `wrap`, `alignItems`, `justify`, `background`, `radius`, `borderWidth`, `borderColor` | `onClick()` | 窄屏多列容器请设置 `wrap: true` 与子项 `minWidth` |
| `Scroll` | `h("Scroll", ...)` | `key`, `fillWidth`, `fillHeight` | — | 按 `key` 保持滚动位置；`Split` 左右两栏建议各自包裹 `Scroll` |
| `Divider` / `Spacer` | `$ui.divider()` / `$ui.spacer()` | `color` (`Divider`) | — | `1px` 语义分割线 / 弹性占位 |

### 3.2 内容与媒体节点

| 节点 | `$ui` 快捷函数 | 核心 Props | 回调 | 样式与行为 |
| --- | --- | --- | --- | --- |
| `Gallery` | `$ui.gallery(items, props)` | `key`, `items: [url \| {src?/url?, thumb?, title?, caption?, alt?, width?, height?, aspectRatio?}]`, `layout`(`grid\|carousel\|strip`), `columns`(`1..6`), `minColumnWidth`(160), `maxItems`(`0..100`, 超出截断 `+N`), `aspectRatio`(`4:3`/`16:9`/`1:1`/`2:3`/`auto`/数值), `fit`(`cover\|contain\|fill`), `gap`(`none\|xs\|sm\|md\|lg` 或数值), `radius`(10), `lightbox`(true), `showCaptions`(true), `captionMode`(`overlay\|below\|none`), `selected`, `height`(300), `auth` | `onChange(index)` | 网格按容器宽度断点与图片数均衡列数（1/2/3/4/9 图无多余空列），单图自动按解码尺寸保持自然比例并避免小图过度拉伸；超长/宽图自动标「长图/全景」角标，支持 `maxItems` 多图 `+N` 截断与高对比渐暗说明层/图下说明；全屏灯箱支持 `Esc`/`←`/`→`/`Home`/`End`/`+`/`-`/`0`、顶部缩放栏与缩略图切换，并跨刷新保持状态；向后兼容旧 `itemWidth`/`itemHeight` |
| `KeyValue` | `$ui.keyValue` / `$ui.infoRow` | `items: [{ label, value, secondary?, description?, icon?, badge?, badgeTone?, valueColor?, mono? }]` 或单行 `label`/`value`, `layout`(`row\|stacked\|grid`), `density`(`compact\|standard\|comfortable`), `dividers`(true), `bordered`(false), `columns`(`1..4`), `minColumnWidth`(180), `labelWidth` | — | 统一键值信息展示，等宽数字 `tnum`，支持窄屏自动折行或网格坍缩 |
| `EmptyState` | `$ui.emptyState(opts)` | `key`, `icon`, `title`, `description`/`subtitle`, `actionLabel`, `actionVariant`(`primary\|soft\|default\|ghost`), `compact`(false), `bordered`(false) | `onAction()` | 统一空状态容器（图标徽章 + 标题 + 说明 + 可选主按钮） |
| `Skeleton` | `$ui.skeleton(optsOrPreset)` | `variant`(`lines\|card\|list\|grid\|hero`), `count`/`rows`(`1..12`), `columns`(`1..6`), `aspectRatio`(`4:3`), `gap`, `radius`(10), `animate`(true) | — | 声明式加载骨架，与目标布局一致，自动响应 Reduce Motion |
| `Markdown` | `$ui.markdown(text, props)` | `text`, `fontSize`(14), `wrapCode`, `auth` | 链接自动外跳 | 行高 `1.6`，支持标题、列表、表格、代码块、认证内联图 |
| `RichText` | `$ui.richText(spans, props)` | `text`, `spans: [str \| {text, bold, italic, code, strike, underline, color, fontSize, fontWeight, url}]`, `fontSize`(14), `lineHeight`(1.55) | 链接自动外跳 | 行内富文本段落 |
| `Text` / `Icon` / `Badge` / `StatusDot` / `ListRow` | `$ui.badge` / `$ui.dot` / `$ui.navRow` | 同菜单栏组件约定 | `onClick()` (`ListRow`) | 侧栏导航推荐使用 `ListRow({ iconPlain: true, active, chevron })` |
| `Image` | `h("Image", ...)` | `src`, `fit`(`contain\|cover\|fill`), `width`, `height`, `radius`, `placeholderStatus`(false), `alt`, `auth` | — | 详情页默认高分辨率解码（`1280px` / 灯箱 `1600px`）；`placeholderStatus: true` 启用加载/失败占位 |
| `Video` | `$ui.video(srcOrOpts, props)` | `src`, `poster`, `title`, `caption`, `height`(280), `radius`(10), `controls`(true), `autoplay`, `muted`, `loop`, `auth` | — | MyGo 原生解码；`auth: "component"` 先经组件凭据缓存后播放 |

#### 3.2.1 `CollectionView` 布局切换：平台托管 vs 组件受控

`CollectionView` 同时支持 **平台托管** 与 **组件受控** 两种状态管理方式，并支持 **数据驱动** 与 **自定义双子视图** 两种声明形态：

1. **平台托管模式（零状态样板，推荐）**：省略 `view` 与 `selected`，仅提供稳定 `key` 与 `defaultView`（默认 `"grid"`）。平台自动托管视图切换与选中项状态，并在网格 ↔ 列表切换时保持同一滚动容器的滚动位置。

```js
$ui.collectionView({
  key: "anime-collection",
  title: "本季热度榜",
  defaultView: "grid",
  items: shows.map(s => ({
    id: s.id, title: s.title, subtitle: s.meta,
    src: s.cover, badge: "#" + s.rank, trailing: "★ " + s.score
  })),
  height: 520,
  grid: { minColumnWidth: 160, aspectRatio: "2:3", gap: "md" },
  list: { density: "comfortable", thumbAspect: "2:3", bordered: true, chevron: true }
})
```

2. **组件受控模式（可持久化到 `$metrix.storage` 或联动其他区域）**：显式传入 `view` + `onViewChange`（及可选 `selected` + `onSelect`），平台把用户点击回传给脚本。

```js
$ui.collectionView({
  key: "photos",
  title: "相册",
  view: state.view,                // "grid" | "list"
  selected: state.selectedId,
  items: photos,
  height: 480,
  onViewChange: next => { state.view = next; $metrix.storage.set("view", next); $metrix.invalidate(); },
  onSelect: id => { state.selectedId = id; $metrix.invalidate(); }
})
```

3. **自定义双子视图模式**：当网格与列表需要高度定制的节点结构时，可省略 `items` 并直接传 `gridView` 与 `listView`（或两个子节点），平台仍负责顶部切换控件、托管/受控状态与滚动位置保持：

```js
$ui.collectionView({
  key: "custom-switch",
  title: "资源视图",
  defaultView: "grid",
  height: 480,
  gridView: $ui.gallery(photos, { minColumnWidth: 180, aspectRatio: "16:9", gap: "sm" }),
  listView: $ui.list(rows, { density: "standard", bordered: true, onSelect })
})
```

#### 3.2.2 `CategoryRail` + `CardRail` 分类栏联动布局

`CategoryRail` 抽象了类似榜单/目录页的「左侧分类导航栏 + 右侧分段内容区」双向联动模式：

- **双向联动机制**：
  - **点击定位**：点击左侧分类项（或窄屏顶部胶囊），平台根据各分段实测高度计算目标纵向偏移量，调用内容区 `ScrollState.ScrollTo` 定位到对应段，并在滚动动画期间短暂加锁，避免 scroll-spy 闪回中间分段。
  - **滚动联动（scroll-spy）**：通过响应式 `ui.Effect` 订阅右侧 `ScrollState.Y()` 与各分段尺寸，内容区滚动越过阈值（`DetailRailSpyThreshold = 36` DIP，或在触底时自动落到末尾段）即自动切换左侧高亮并确保高亮项在分类栏内可见。
- **平台托管 vs 组件受控**：省略 `activeCategory` 时由平台自动托管选中态（按 `key` 持久化），无需脚本维护选中状态；显式传入 `activeCategory` + `onSelect` 时可由组件受控管理。
- **窄屏折叠**：视口宽度 `< collapseWidth`（默认 `640` DIP）时，左侧竖排栏自动折叠为顶部可横向滚动的分类胶囊条，仍保留点击定位与 scroll-spy 双向联动，不发生横向溢出。
- **横向卡片行（`CardRail` / `$ui.hScroll`）**：内置三种常用卡片变体，并自动按容器宽度与 `peek`（默认 `28` DIP）计算卡宽，让下一张露出一角提示可横向滑动：
  - `variant: "rank"`：排行榜卡，支持 `rows: 1..5` 将多条排名（`01`/`02`/`03` 角标 + 缩略图 + 名称 + 评分/收藏数）堆叠为单列卡片。
  - `variant: "image"`：图片卡（封面图 + 可选角标 + 名称 + 副标题 + 脚注/入选数）。
  - `variant: "overlay"`：叠字图卡（封面图 + 深色渐变蒙层 + 叠加大字指标/百分比与小字说明 + 名称 + 标签行 `tags`）。

```js
$ui.categoryRail({
  key: "food-guide",
  accentColor: "warning",
  categories: [
    { id: "city", label: "全城", subtitle: "2026" },
    { id: "square", label: "扫街广场", badge: "热", badgeTone: "warning" },
    { id: "top", label: "状元榜", subtitle: "心选好店", group: "精选榜单" }
  ],
  sections: [
    {
      id: "city",
      title: "当地特色菜",
      content: $ui.cardRail(rankItems, { variant: "rank", rows: 3, onSelect })
    },
    {
      id: "square",
      title: "热门聚集地",
      content: $ui.cardRail(streetItems, { variant: "image", aspectRatio: "16:10", onSelect })
    },
    {
      id: "top",
      title: "此刻宜享",
      content: $ui.cardRail(statItems, { variant: "overlay", aspectRatio: "4:3", onSelect })
    }
  ]
})
```

#### 3.2.3 常用布局节点示例片段

```js
// 1. 响应式图片网格（自动断点列数 + 16:9 裁剪 + 灯箱 + 加载/失败占位）
$ui.gallery(photos, {
  layout: "grid",
  minColumnWidth: 180,
  aspectRatio: "16:9",
  gap: "md",
  lightbox: true
})

// 2. 卡片组 + 键值信息行
$ui.cardGrid([
  { id: "cpu", icon: "cpu", title: "处理器", value: "24%", badge: "正常", badgeTone: "success" },
  { id: "mem", icon: "memory-stick", title: "内存", value: "11.2", unit: "GB", delta: "+0.4 GB" }
], { columns: 2, minColumnWidth: 200, gap: "md" })

$ui.keyValue([
  { icon: "server", label: "环境", value: "staging", badge: "在线", badgeTone: "success" },
  { icon: "clock", label: "超时", value: "30s", mono: true }
], { layout: "grid", columns: 2, bordered: true })

// 3. 空状态与骨架屏
$ui.skeleton({ variant: "grid", count: 6, columns: 3, aspectRatio: "4:3" })
$ui.emptyState({ icon: "image", title: "暂无图片", description: "点击刷新拉取最新内容", actionLabel: "刷新", onAction: refresh })
```

### 3.2.1 浮层、折叠与毛玻璃滚动边沿（借鉴 egoist/mygo-music）

| 节点 | `$ui` 快捷函数 | 核心 Props | 回传参数 | 说明 |
| --- | --- | --- | --- | --- |
| `Scroll` | `h('Scroll', ...)` | `key`, `scrollEdge`(`none\|soft\|hard`), `edgeHeight`(`12..96`, 默认 `28`), `fillWidth`, `fillHeight` | — | 滚动容器；开启 `scrollEdge` 后在内容滚过顶/底边界时自动渐显 macOS 风格淡出（`soft`）或毛玻璃边沿（`hard`） |
| `FloatingBar` | `$ui.floatingBar(opts, content, bar)` | `key`, `position`(`bottom\|top`), `height`(`32..240`, 默认 `72`), `edge`(`hard\|soft\|glass\|none`), `scrollContent`(默认 `true`) | — | 浮动顶/底栏容器（借鉴 MyGo Music `playerBar + ScrollEdge`）：要求 2 个子节点 `[content, bar]`，内容自动预留边沿内边距并在毛玻璃栏下方滚动 |
| `Collapsible` | `$ui.collapsible(opts, ...children)` | `key`, `title`(必填), `subtitle`, `badge`, `badgeTone`, `icon`, `variant`(`plain\|card\|sidebar`), `open`, `defaultOpen`(默认 `true`), `disabled` | `onChange(open: boolean)` | 可折叠区块/侧栏分组（借鉴 MyGo Music `myPlaylists`）：原生 `RoleDisclosure` + `Expanded` 无障碍语义，支持受控与非受控模式 |
| `Popover` | `$ui.popover(opts, trigger, content)` | `key`, `side`(`top\|bottom\|left\|right`), `align`(`start\|center\|end`), `offset`(`0..32`, 默认 `8`), `width`(`48..560`), `maxHeight`(`60..600`), `open`, `disabled` | `onChange(open: boolean)` | 轻量锚定浮层弹窗（借鉴 MyGo Music 音量/账户/队列弹层）：要求 2 个子节点 `[trigger, content]`，基于 `ui.PopoverBase` 自动翻转、`Esc`/外部点击关闭并恢复焦点 |

容器通用材质属性（`Column` / `Row` / `Box`）：`material` 支持 `"none" | "glass" | "glassClear" | "scrollEdgeTop" | "scrollEdgeBottom"`（配合 `edgeHard: boolean`，默认 `true`），直接映射 MyGo 原生 `glass.Glass` / `glass.ScrollEdge`。

`List` 自动滚动属性：`autoScroll` 支持 `"none" | "nearest" | "center" | "start"`（默认 `"none"`），在 `Scroll` 容器内选中项变化时调用原生 `ScrollIntoView` 平滑滚入可视区域，适用于播放队列、实时日志、同步歌词/字幕列表。

### 3.3 详情页交互控件（声明式 + Actions 回传 + 校验联动）

所有交互控件均通过声明式属性渲染，值变化经现有 `actions`（`onChange` / `onClick` / `onSubmit` / `onSort`）回传给脚本；支持 `disabled`、深浅色、窄屏不溢出与键盘/焦点可达，建议设置唯一 `key`。

| 节点 | `$ui` 快捷函数 | 核心 Props | 回传参数 | 枚举/范围校验与键盘可达 |
| --- | --- | --- | --- | --- |
| `Select` | `$ui.select` / `$ui.dropdown` | `key`, `label`, `description`, `placeholder`, `value`, `options: [str \| {value, label?, description?, disabled?}]`, `disabled`, `fillWidth`(true) | `onChange(value: string)` | 非空 `value` 必须在 `options` 中，禁用项不可选；`Enter/Space/↑/↓` 展开，方向键/`Home`/`End`/首字母导航，`Esc` 关闭 |
| `RadioGroup` | `$ui.radioGroup` / `$ui.radio` | `key`, `label`, `description`, `value`, `options: [str \| {value, label?, description?, disabled?}]`, `direction`(`vertical\|horizontal`), `variant`(`list\|card`), `disabled`, `fillWidth`(true) | `onChange(value: string)` | `value` 必须在 `options` 中，禁用项不可选；整组单 `Tab` 焦点，方向键/`Home`/`End` 切换，`horizontal` 自动折行 |
| `Segmented` | `$ui.segmented` / `$ui.textSegmented` | `key`, `label`, `description`, `value`, `options: [str \| {value, label?, disabled?}]`, `variant`(`filled\|text\|underline`), `wrap`(false), `disabled`, `fillWidth` | `onChange(value: string)` | `value` 必须在 `options` 中，支持单项 `disabled` 与整组弱化，`FocusGroup(Horizontal)` 焦点可达 |
| `Switch` | `$ui.switch` / `$ui.toggle` | `key`, `checked`, `label`, `description`, `color`(`accent`), `disabled` | `onChange(next: boolean)` | 无 `label` 渲染 `36×20` 紧凑开关；有 `label`/`description` 渲染整行设置项；原生 `SwitchBase` 支持 `Tab` + `Space`/`Enter` |
| `Stepper` | `$ui.stepper` | `key`, `label`, `description`, `value`, `min`(0), `max`(100), `step`(1), `unit`, `disabled` | `onChange(next: number)` | 校验 `max > min`、`step > 0` 与 `value ∈ [min, max]`；到达边界自动禁用 `−`/`+`，支持 `←`/`↓`/`→`/`↑`/`Home`/`End` |
| `Slider` | `$ui.slider` | `key`, `label`, `description`, `value`, `min`(0), `max`(100), `step`, `unit`, `showValue`, `disabled` | `onChange(next: number)` | 校验范围与正步长；支持拖拽与方向键/`Home`/`End` |
| `Scrubber` | `$ui.scrubber` | `key`, `label`, `description`, `value`, `duration`(必填), `buffered`, `showTimes`(true), `showRemaining`(false), `step`(5), `disabled` | `onChange(next: number)` | 媒体进度条（借鉴 MyGo Music）：拖拽仅预览、松手提交、取消回滚；支持缓冲段、`tnum` 时间码与方向键/`Home`/`End` |
| `Transport` | `$ui.transport` | `key`, `playing`, `shuffle`, `repeat`(`off\|all\|one`), `size`(18), `disabled` | `onAction(role: 'shuffle'\|'prev'\|'play'\|'next'\|'repeat')` | 标准播控按钮组（借鉴 MyGo Music）：图标比例 `0.62 / 0.85 / 1.25`、`shuffle`/`repeat` 激活着色、`repeat: "one"` 切换图标 |
| `NumberInput` | `$ui.numberInput` | `key`, `label`, `description`, `value`, `min`(0), `max`(100), `step`(1), `disabled` | `onChange(next: number)` | 校验范围与正步长；支持直接输入、`Enter` 提交、上下键与步进按钮 |
| `Checkbox` | `$ui.checkbox` | `key`, `label`, `description`, `checked`, `disabled` | `onChange(next: boolean)` | 校验 `checked` 为布尔值；支持 `Tab` + `Space` |
| `Input` / `TextArea` | `$ui.input` / `$ui.textArea` | `key`, `label`, `description`, `value`, `placeholder`, `maxLength`, `type`(`text\|password`), `rows`(`1..12`), `disabled` | `onChange(text)` / `onSubmit(text)` | 跨渲染自动保持光标与选区；`password` 不输出到 MCP 快照 |
| `Button` | `h("Button", ...)` | `key`, `variant`(`default\|primary\|soft\|ghost\|danger`), `icon`, `disabled` | `onClick()` | 语义色彩与按压动效 |
| `Table` | `$ui.table` | `key`, `columns`, `rows`, `selected`, `sortKey`, `sortDesc`, `height`, `emptyText` | `onSelect(rowId)` / `onSort(colKey)` | 校验非空 `columns`；定高自动固定表头 |

### 3.4 选项与枚举约束约定（与 `<inputs>` 一致）

`Select`、`RadioGroup`、`Segmented` 的 `options` 与 `<inputs><input type="select"><option value="..." label="..."/>` 保持同一约定：

```js
options: [
  { value: "dev", label: "开发环境", description: "本地调试" },
  { value: "prod", label: "生产环境" },
  { value: "legacy", label: "旧集群", disabled: true }
]
```

- 也可简写为字符串数组 `["dev", "prod"]`（`label` 默认等于 `value`）。
- 校验规则（`bar_detail_validate`、`bar_check`、`bar_run`/`bar_detail_preview` 的 `steps` 均执行）：
  - `options` 不能为空，不允许重复或空 `value`。
  - 当前 `value` 若不在声明的 `options` 中，校验阶段直接报 `invalid_enum_value` 错误。
  - 当前 `value` 指向 `disabled: true` 项时，报 `disabled_enum_value` 告警。
  - 通过 `steps` / `actionArg` 回传非法值或指向禁用项时，直接拒绝执行并返回错误。

---

## 4. MCP Detail 开发闭环

| 工具名 | 用途 | 关键参数 |
| --- | --- | --- |
| `bar_detail_schema` | 查询全部 Detail 节点 schema、props、枚举约束、`$ui` helper、布局模式与设计 Token | `category`(`all\|layout\|content\|media\|interactive\|visualization`), `nodeType`, `includeTokens` |
| `bar_detail_validate` | 校验 `.bar` 源码或已保存组件的 Detail 定义（manifest、节点类型、枚举合法性、数值范围、视觉对比度审计） | `source` 或 `id`, `lang`, `theme`, `inputs`, `storage`, `strict` |
| `bar_detail_preview` | 无头渲染 Detail 浅色/深色 PNG 截图（支持桌面与 `viewport: "narrow"` 390×844 窄屏验证 `Split` 折叠），支持 `steps` 交互验证 | `source` 或 `id`, `theme`, `viewport`(`desktop\|narrow\|custom`), `width`, `height`, `steps`, `outputDir` |
| `bar_detail_snapshot` | 读取已保存或运行中组件的当前 Detail 快照（含 VDOM 树、可见文本、`detailActions`、`surfaces`、`validation`） | `id`, `lang`, `theme`, `includeTree` |
| `bar_preview` | 也支持 `surface: "detail"`（与 `panel` / `card` 统一入口） | `surface: "panel" \| "card" \| "detail"` |

参考可运行示例：[detail-controls-demo.bar](examples/detail-controls-demo.bar) · [anime-trending.bar](examples/anime-trending.bar)（`CollectionView` 网格/列表切换 + `List` + `CardGrid` + `KeyValue`） · [rail-demo.bar](examples/rail-demo.bar)（`CategoryRail` 分类栏双向联动 + `CardRail` 三种横向卡片变体） · [mygo-music-demo.bar](examples/mygo-music-demo.bar)（**仅作平台能力示例演示，不作为正式组件发布**：展示 `Scrubber` + `Transport` 在 Panel 与 Split Detail 中的组合）
