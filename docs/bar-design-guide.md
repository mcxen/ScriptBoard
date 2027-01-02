# ScriptBoard `.bar` 菜单栏组件优雅设计指南

> 本文档面向 `.bar` 组件作者与 AI 助手（MCP `bar_guide` 的完整图文规范版），总结了 ScriptBoard 标志性的 **Apple Native Glass（类天气面板）无框毛玻璃设计语言**、**多级页面导航栈（`$ui.navStack`）** 与 **原生矢量地图（`$ui.worldMap`）** 最佳实践。

---

对接远程 JSON 时，优先使用[声明式数据源](remote-sources.md)和 `$metrix.sourceStatus(source, {lang: env.lang})`。加载、缓存、错误、更新时间和刷新按钮由同一个节点展示，不必再写一套状态机。参见[远程待办示例](examples/remote-source.bar)。

## 1. 核心审美：向内置「天气面板」看齐

ScriptBoard 菜单栏浮窗最耐看的形态，是以内置 `sb-weather`（Weather Bar）与 `world-clock-map` 为代表的 **无框毛玻璃分层（Frameless Glass Layering）**：

| 设计维度 | 推荐做法（Weather Bar 标杆） | 避免做法（反模式） |
| --- | --- | --- |
| **背景与外框** | `<bar ... material="glass">`，外层统一 `preferredWidth: 300`, `padding: [10, 16, 16, 16]`, `gap: 12..14`, `safeArea: true` | 在毛玻璃浮窗里反复套娃带灰底、圆角和边框的 `$ui.card` / `$ui.statGrid` |
| **顶部导航栏** | **26px 极简无框顶栏**：左图标（13px muted）+ 13px Semibold 标题 + 同行 muted 副标题 + 右侧 **26×26 无边框悬停图标微按钮**（`$ui.iconButton`） | 在 26px 顶栏塞蓝色实心大胶囊按钮、多层标题或无关文字按钮 |
| **主数据区（Hero）** | `$ui.hero`：**44–52px 超轻体（`fontWeight: 300`）** + `letterSpacing: -1.6..-2` + `fontFeatures: "tnum"`，右侧配 40–52px 线框图标，下方一行 12px 图标 + 数值微指标 | 小号粗体数字、缺少 `tnum` 导致秒数抖动、下方再堆 3 个灰底小卡片 |
| **层级分隔** | 用 **1px `$ui.divider()`** 把面板自然切分为 3–4 个呼吸感明确的区块 | 用重阴影、厚边框或色块强行分区 |
| **图表与地图** | 面积曲线、`4px` 区间条（`$ui.rangeRow`）或 `frameless: true` 的 `$ui.worldMap`，直接悬浮在毛玻璃表面 | 给图表和地图加粗外框、深色不透明底框 |
| **色彩克制** | 全部使用语义 Token（`text` / `textMuted` / `textFaint` / `accent` / `warning` / `success` / `danger`），自动适配浅色、深色与毛玻璃 | 硬编码 `#000` / `#fff`、滥用霓虹发光或彩虹徽章 |

---

## 2. 菜单栏多级页面导航规范（`$ui.createNav` + `$ui.navStack`）

菜单栏浮窗空间紧凑，适合采用 **「一级总览列表 → 点击钻取二级详情页 → 返回」** 的苹果原生交互结构（适用于世界时钟、服务器/节点延迟、多账号配额、多城市天气、GitHub 通知详情等场景）。

### 2.1 四件套原语

1. **`const nav = $ui.createNav("list")`**
   - 组件内建路由历史栈：`nav.push(name, params)`、`nav.pop()`、`nav.replace(name, params)`、`nav.reset()`；
   - 状态属性：`nav.canGoBack`、`nav.depth`、`nav.current`、`nav.name`、`nav.params`；
   - 每次切换自动调用 `$metrix.invalidate()` 刷新界面。
2. **`$ui.navRow({ icon, iconPlain, iconColor, title, subtitle, value, active, onClick })`**
   - 统一的可钻取列表行：左侧清爽无底框图标（`iconPlain: true`）、主副标题、右侧 `tnum` 等宽数值 + `›` 箭头。
3. **`$ui.navBar({ title, subtitle, backLabel, actions, onBack })`**
   - 26px 无框二级页顶栏：左侧悬停微亮 `< 返回`、同行标题与淡色副标题、右侧 26×26 `$ui.iconButton` 操作位。
4. **`$ui.navStack(nav, routes, opts)`**
   - 声明式页面分发容器：二级页只需返回 `{ title, subtitle, backLabel, actions, body }`，框架自动渲染 `$ui.navBar` + `1px Divider`；
   - **宿主级快捷键联动**：只要 `nav.canGoBack === true`，自动注册 `Escape` 与 `Back`（鼠标侧键 / macOS 触控板手势），**按 `Esc` 优先退回上一级，回到根页再按 `Esc` 才关闭菜单栏浮窗**。

### 2.2 最小优雅范例（列表 → 地图详情页）

```xml
<bar protocol-version="0" version="1.0.0" id="demo-nav-map"
     title="节点时钟" category="life" icon="globe"
     platforms="desktop,mobile"
     refresh="30s" material="glass">
  <script><![CDATA[
    const NODES = [
      { id: "tokyo",  name: "东京", region: "日本", lat: 35.68, lon: 139.69, tz: "UTC+9", offsetMin: 540 },
      { id: "london", name: "伦敦", region: "英国", lat: 51.51, lon: -0.13,  tz: "UTC+0", offsetMin: 0 }
    ];
    const nav = $ui.createNav("list");
    let pinned = "tokyo";

    export default {
      render() {
        const now = Date.now();
        return {
          tray: { title: "TYO", icon: "lucide:globe" },
          panel: $ui.navStack(nav, {
            list: () => h("Column", { fillWidth: true, gap: 10 },
              $ui.topBar({ icon: "globe", title: "节点列表" }),
              $ui.divider(),
              ...NODES.map(n => $ui.navRow({
                key: n.id,
                icon: "clock",
                iconPlain: true,
                title: n.name,
                subtitle: n.region + " · " + n.tz,
                value: n.tz,
                active: n.id === pinned,
                onClick: () => nav.push("detail", { id: n.id })
              }))
            ),
            detail: ({ id }) => {
              const cur = NODES.find(x => x.id === id) || NODES[0];
              return {
                title: cur.name,
                subtitle: cur.region,
                backLabel: "返回",
                actions: [
                  $ui.iconButton({
                    icon: "pin",
                    color: cur.id === pinned ? "accent" : "textMuted",
                    background: cur.id === pinned ? "accentSurface" : "",
                    tooltip: "设为菜单栏主项",
                    onClick: () => { pinned = cur.id; $metrix.invalidate(); }
                  })
                ],
                body: [
                  $ui.hero({
                    value: cur.tz,
                    fontSize: 44,
                    label: cur.name,
                    secondary: cur.region,
                    icon: "globe",
                    iconSize: 40,
                    metrics: [
                      { icon: "compass", value: cur.lat.toFixed(1) + "°N" },
                      { icon: "map-pin", value: cur.lon.toFixed(1) + "°E" }
                    ]
                  }),
                  $ui.divider(),
                  $ui.worldMap({
                    height: 152,
                    frameless: true,
                    showDayNight: true,
                    showSun: true,
                    utcMs: now,
                    markers: NODES.map(n => ({
                      id: n.id, lat: n.lat, lon: n.lon, label: n.name, active: n.id === cur.id
                    })),
                    onSelect: nextId => nav.replace("detail", { id: nextId })
                  })
                ]
              };
            }
          })
        };
      }
    };
  ]]></script>
</bar>
```

`.bar` 组件可用根节点 `platforms="macos"` 等属性声明适用平台，与 JS `meta().platforms`
使用同一组词：`desktop`、`mobile`、`macos`、`windows`、`linux`、`android`、`ios`。
依赖本机摄像头预览的组件同时声明 `<permissions><camera-preview /></permissions>`；
社区组件安装后会显示适用平台和权限，并在首次使用前要求单独授权。

---

### 2.3 面板高度与图片过渡

普通菜单只需声明内容和宽度，例如 `panel: h("Column", { preferredWidth: 332, padding: 12 }, ...rows)`。菜单栏弹窗会在内容更新或换页后重新测量，默认最多显示 512 DIP，超出部分在面板内滚动。屏幕可用空间更小时，以可用空间为准。

根节点使用 `fill`、`fillHeight`、正数 `grow` 或面板内含 `Scroll` 时，宿主保留原有布局策略。需要由宿主测量这类面板时，可显式设置 `dynamicHeight: true`。希望沿用宿主原有默认高度时，可设 `dynamicHeight: false`。

需要自定义范围时，在 `panel` 根节点声明上下限，单位为 DIP。

```js
panel: h("Column", {
  preferredWidth: 336,
  dynamicHeight: true,
  minHeight: 120,
  maxHeight: 480,
  padding: 12,
  gap: 8
}, ...rows)
```

- 内容不足 120 时保留最小高度，超过 480 时在面板内滚动。上下限可单独设置，窗口还受屏幕可用空间限制。下限大于上限时按下限处理。
- 主轴对齐同时支持 `justify` 与 `justifyContent`（非空 `justify` 优先），取值兼容 `flex-start/start`、`center`、`flex-end/end`、`space-between/spaceBetween`、`space-around/spaceAround`、`space-evenly/spaceEvenly`，大小写与连字符不敏感；`Column`/`Row`/`Box`/`Card`/`Scroll` 内层列均生效。
- 未指定数值 `preferredHeight` 时，任一正数上下限或 `preferredHeight: "auto"` 都会启用动态高度。显式启用动态高度后，512 DIP 的默认上限不再生效，可用 `maxHeight` 指定上限。搭配 `dynamicHeight: true` 时，数值 `preferredHeight` 只用于初始尺寸。`stableSize: true` 优先保持固定高度。
- `$ui.navStack` 的选项和页面描述对象都接受这三个属性。同名选项以 `navStack` 的设置为准。子节点上的 `minHeight` 和 `maxHeight` 只影响该节点。
- `bar_check`、`bar_run` 和 `bar_preview` 返回 `panelSize`。用 `bar_preview` 的 `measuredHeight` 查看实际预览高度，不含外侧留白。

需要在刷新和换页时保持固定高度的面板可以沿用以下写法。

```js
panel: $ui.navStack(nav, routes, {
  preferredWidth: 336,
  preferredHeight: 512,   // 卡片固定高度
  stableSize: true,       // 刷新/换页不收缩、不扩张，超出部分内部滚动
  padding: [10, 16, 16, 16],
  gap: 11,
  safeArea: true
})
```

- 只写 `preferredHeight` 已经能固定宿主窗口；加上 `stableSize: true` 后，渲染卡片也会填满该高度并把溢出内容放进滚动区，点击刷新不会改变菜单占用面积。
- 所有子页面保持同一个 `preferredHeight`，切换列表/详情时也不会改变体积。

图片在 `src` 变化时默认做 220ms 交叉淡入淡出。

- `fadeMs: 320` 调整时长。`contentTransition: false` 或 `noTransition: true` 关闭过渡。
- 给会切换的 `Image` 加稳定 `key`（如 `key: "poster:" + movie.id`），这样新图未解码完成时会先保留旧图，解码后再淡入，不会闪成占位图。

### 2.4 首页卡片、菜单面板与详情页

同一次 `render(env)` 可以为不同位置返回独立布局，共用同一份任务状态。

```js
return {
  tray: { title: "3/5" },
  panel: h("Column", {padding: 16}, h("Text", {}, "正在导出"), h("Progress", {value: 3, max: 5})),
  card: h("Column", {padding: 12}, h("Text", {}, "导出 3/5"), h("Progress", {percent: 60})),
  detail: h("Text", {}, "已导出 3 个文件，还剩 2 个")
};
```

- 首页和编辑器优先显示 `card`，未提供时使用 `panel`。首页保留用户设置的网格尺寸，内容超出时可以滚动。
- 菜单栏浮窗使用 `panel`，弹窗尺寸由 `panel` 根节点控制。桌面悬浮窗优先使用 `desktop`，缺省时依次尝试 `panel` 和 `card`。
- `bar_preview({surface:"card"})` 预览首页卡片，默认预览 `panel`。为不同位置的可交互控件设置唯一的 `key`，便于 MCP 操作。

需要提前告诉宿主组件提供哪些页面时，可在 `<bar>` 根节点声明：

```xml
<bar id="example" surfaces="panel,detail" detail-layout="split">
  ...
</bar>
```

- `panel` 是菜单栏等位置的快速操作面，`detail` 是完整内容页；同一次 `render()` 返回的两棵树共享状态、独立布局。
- `detail-layout` 支持 `centered`、`split`、`full`。列表与内容型详情优先用 `$ui.masterDetail()` 或 `Split`，窄屏会折叠为列表、内容和返回。
- 详情富内容可组合 `Markdown` / `RichText`、`Image` / `Gallery` 与 `Video`。`Video` 使用 MyGo 自带原生视频解码；组件没有真实视频时不要为了展示能力硬塞视频。
- 允许打开详情时，有 `detail` 的组件显示“打开详情页”，只有面板的组件显示“放大面板”。仅有卡片或数据的组件没有通用详情按钮。SBA 显式限定窗口时，只有列出 `detail` 才能打开详情。

完整入口、回退规则与 `sb-rhythm` 样机见[组件详情与数据详情](component-details.md)。

### 2.5 显示位置与平台

[组件工作台](component-surfaces.md)分别记录首页、菜单栏和桌面悬浮窗的选择。启用菜单栏不会自动固定到桌面。

| 用途 | 声明 | 可用位置 |
| --- | --- | --- |
| 普通卡片、数据表 | 默认 | 首页、电脑上的桌面悬浮窗 |
| 同时提供读数和交互的组件 | `.bar` 或 JS 的 `menubar: true` | 首页、电脑上的菜单栏与桌面悬浮窗，取决于组件支持的窗口 |
| 只在点击托盘时使用的工具 | `<bar menu-only="true" …>` 或 JS 的 `menubar: true, menuOnly: true` | 仅电脑的系统菜单栏或托盘 |

`platforms` 限定系统，`menu-only` 限定显示位置。`desktop` 表示电脑系统组。宿主将声明与能力要求取交集，本机命令、任务文件和系统通知要求电脑，摄像头预览限 macOS 菜单栏。权限授权另行检查。省略 `card` 的旧 `.bar` 仍可在首页使用 `panel`。

社区先列出本机可用的组件。安装、更新和导入 ZIP 时会核对清单与源码，不兼容的版本仍可查看说明和源码。首次在手机安装兼容的 `.bar` 时会加入总览。已有的显示偏好在不兼容的设备上暂不生效，切回支持的设备后可继续使用。开发时用 `bar_check`、`bar_get` 或 `bar_list` 返回的 `availability` 检查本机可用位置。

`.bar` 控件支持以下属性。

- `Progress` 接受 `value` / `max` 或 `percent`。可设置 `segments`、`color`、`toColor` 和 `ariaLabel`。总量未知时用 `indeterminate: true` 显示动态指示。
- `Table` 通过 `sortKey`、`sortDesc` 和 `selected` 显示排序和选中状态。处理 `onSort` 时由脚本更新行顺序。设置 `height` 或 `maxHeight` 后，表头固定，`scrollKey` 或 `key` 用于记住每页的滚动位置。
- `Segmented` 支持 `variant: "filled"`（默认胶囊底框）、`variant: "text"`（细文字型，无整块灰底，默认紧凑宽度、选中项加粗配 1.5px 细下划线）与 `variant: "underline"`（底轨细线标签页），可用 `$ui.textSegmented({ value, options, onChange })` 直接创建。
- `Chart` / `$ui.trendChart` 原生支持首尾日期（`labels` / `xLabels` / 点位 `label`）、纵向网格（`grid: "vertical" | "horizontal" | "both" | false`）、末端点（`endDot: true`）、悬停准星与点击浮层（`interactive: true`，`tooltips` 数组、点位 `tooltip` 或 `renderTooltip(ctx)` 自定义结构化明细 / VDOM 节点）、图例点击切换序列（`legend: "auto" | true | false`，`seriesMode: "switch" | "focus" | "toggle"`）与趋势摘要头（`type: "trend"` 或 `summary: true`，默认显示选中序列名称、累计值与日均，无需脚本手工拼接辅助说明）。参考模板 `usage-trend`。

---

## 3. 菜单栏单色模板图标（Tray Icon）

菜单栏图标由 `render()` 返回的 `tray` 对象控制。`tray.icon` 支持五种格式，`iconTemplate: true` 时统一转换为 macOS 单色模板（alpha mask），系统会随浅色或深色菜单栏自动着色。

```js
tray: {
  title: "12",                        // 菜单栏文字，建议 <= 12 字符
  icon: TRAY_SVG,
  iconTemplate: true,                 // macOS 自动单色（默认 true）
  tooltip: "豆瓣每日海报",
  menu: [{ label: "刷新", action: () => refresh() }]
}
```

### 可选的单组件桌面悬浮入口

在「组件 → 配置 → 显示位置 → 菜单栏」中，**桌面悬浮入口**默认为「不显示」。选择「按钮」或「开关」可以为当前组件添加入口。用户点击后才会创建独立的 MyGo 桌面挂件。再次点击会关闭该挂件，保留位置、尺寸和材质。添加或移除入口不会改变当前固定状态，也不会控制整条悬浮胶囊。

开发者可直接在所需位置声明 `action: "toggle_desktop"`，自行设置文案、顺序、图标和样式。菜单或面板已声明这个动作时，宿主会省略额外入口，即使作者暂时禁用了控件。配置中的「不显示」仅控制宿主提供的入口。下面的例子提供了菜单项和面板开关，可按需保留其中一种。

```js
export default {
  render() {
    return {
      tray: {
        title: "12",
        menu: [{key: "float-menu", label: "桌面悬浮", action: "toggle_desktop"}]
      },
      panel: h("Column", {padding: 12, gap: 8},
        h("Text", {}, "待办 12 项"),
        h("Switch", {key: "float-switch", label: "在桌面显示", action: "toggle_desktop"})
      ),
      desktop: h("Text", {}, "待办 12 项")
    }
  }
}
```

链接样式可用 `h("Button", {key: "float-button", variant: "ghost", action: "toggle_desktop"}, "切换桌面悬浮")`。开关由宿主管理 `checked`，无需另写 `onChange`。普通 JS 脚本需声明 `meta().menubar: true`，在返回的 `menu` 数组中加入 `{label: "桌面悬浮", action: "toggle_desktop"}`。SBA 的窗口列表需包含 `menuBar` 和 `desktop`，使用自绘面板时还需包含 `panel`。移动端、仅限菜单栏的组件和未声明桌面窗口的 SBA 不支持此操作。

MCP 可用 `tray_set({"id":"tasks","desktopControl":"switch"})` 配置入口，取值为 `off`、`button`、`switch`。用 `menubar_show` 查看 `desktopSupported`、`desktopControl`、`desktopPinned` 和可执行的 `actions`。组件声明的开关可通过 `menubar_action({"id":"tasks","key":"float-switch","event":"change","actionArg":true})` 操作，菜单项和按钮使用 `event:"click"`。在 `bar_run` 或 `bar_preview` 中用相同的 `steps` 模拟交互，仅改变沙箱状态。直接设置固定状态用 `desktop_widget_set`，再用 `desktop_widget_list` 检查 `live.open`。

### 托盘图标格式

| `tray.icon` 格式 | 示例 | 说明 |
| --- | --- | --- |
| Lucide 名称 | `"lucide:film"` / `"film"` | 使用 `icon_catalog` 中已内置的图标 |
| Kubai 名称 | `"kubai:camera"` / `"kubai:color:folder"` | 系统托盘使用静止帧，应用内预览支持悬停动画 |
| 内联 SVG | `'<svg viewBox="0 0 24 24" ...>...</svg>'` | 推荐 `viewBox="0 0 24 24"` 与 `stroke="currentColor"`；彩色填充也会被模板模式转为 alpha 遮罩 |
| Data URL | `"data:image/png;base64,..."` | 支持 PNG / JPEG / WebP / GIF / SVG |
| 远程 URL | `"https://.../icon.png"` | 异步下载 + RAM/磁盘缓存，不阻塞界面；离线时回退缓存 |

要点：

- **单色模板**：任何不透明像素都会成为模板墨色，背景自动透明；不透明位图（JPEG、纯色底 PNG）会按四角背景色做亮度抠图，白底/黑底自动去掉。
- **动态图标**：可在 `render()` 中按状态返回不同 SVG（如播放/暂停、晴/雨），`iconTemplate` 仍保持系统自动着色。
- **固定色图标**：`iconTemplate: false` 时保留原始颜色（Windows/Linux 浮动胶囊同样生效）。
- **尺寸**：宿主按 36px（2x Retina）栅格化，SVG 建议 24×24 视口、线条 2px 左右，避免过细。
- 清单里的 `icon` 属性仍用于应用列表；菜单栏图标请用 `tray.icon`。

### Kubai 动态图标

在「组件管理 → 可视化 → 更换图标」中切换线性、双色、彩色，按英文名称或已有中文标签搜索，悬停预览，选中后保存。普通脚本的 `meta().icon` 和 `menubar.icon` 也可以直接使用 `kubai:line:download` 等名称。

```js
h("Icon", {name: "kubai:camera", size: 20, variant: "line", color: "textMuted", animation: "hover"})
h("Icon", {name: "kubai:loader-circle", size: 16, animation: busy ? "loop" : "none"})
h("Button", {icon: "kubai:duotone:folder", onClick: openFolder}, "打开")
h("ListRow", {icon: "kubai:color:download", title: "下载", onClick: download})
```

`kubai:名称` 优先匹配线性图标，找不到时尝试双色、彩色。带样式的名称优先于 `variant`。线性用 `line`，双色用 `duotone`，彩色用 `color`，彩色的柔和模式用 `soft`。不同风格的名称集合有差异。支持切换姿态的彩色图标可设 `active: true`。`label` 提供无障碍名称。

默认 `hover` 在悬停时播放，`none` 保持静止。仅在任务执行时使用 `loop`。系统开启减少动态效果时图标静止。系统托盘可随脚本状态切换 `tray.icon`，不逐帧刷新。

### MCP 图标工具

- `icon_catalog({library:"kubai", query:"camera", variant:"line", offset:0, limit:30})` 可搜索图标，结果包含可直接使用的完整名称。省略 `library` 保持原有 Lucide 目录。
- `kubai_preview({icon:"kubai:camera", size:72, dark:false})` 生成本地 GIF 文件，返回 `previewPath`。`bar_icon_prepare` 可生成对应的静态 PNG。

- `bar_icon_prepare({ icon | svg | filePath | url | dataUrl, template, size, outputPath })`：把 Lucide 名称或任意图片源转换为 Retina PNG Data URL，并写出 `previewPath` 供肉眼检查；`size` 支持 16–128。
- `bar_preview`：除 `lightPath` / `darkPath` 外，还会输出 `trayIconPath`（36px PNG）与 `trayIcon { kind, template, width, height, ok }`。
- `bar_check`：静态校验 `tray.icon`，返回 `trayIcon.valid` 并在无效时写入 `warnings`。

---

## 4. 原生矢量地图 `$ui.worldMap` / `h("WorldMap")` 参数一览

纯 Skia 离线绘制，无需任何外部瓦片或网络权限，自动适配浅色、深色与毛玻璃：

| 属性 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `style` | `"dots" \| "vector"` | `"dots"` | `"dots"`：Apple/Stripe 风格交错点阵世界地图（每个点按实时太阳高度角自动区分白昼/暮光金/夜半球亮度）；`"vector"`：Natural Earth 1:110m 真实海岸线矢量轮廓 |
| `height` | `number` | `150` | 地图高度（DIP），建议 `140–164` |
| `frameless` | `boolean` | `true`（经由 `$ui.worldMap`） | 透明无边框融入毛玻璃面板；设为 `false` 显示浅海洋底与 1px 细框 |
| `showDayNight` | `boolean` | `true` | 按当前 UTC 时间实时计算并绘制地球昼夜晨昏线与夜半球阴影 |
| `showSun` | `boolean` | `false` | 标出当前太阳直射点 |
| `showGrid` | `boolean` | `true` | 极淡经纬参考线（赤道与本初子午线略深） |
| `showCrosshair` | `boolean` | `true` | 选中标记点的经纬十字辅助线 |
| `markers` | `Array` | `[]` | `[{ id, lat, lon, label, active, pulse, color }]`，`active: true` 自动带脉冲光环与防裁切标签胶囊 |
| `arcs` | `Array` | `[]` | `[{ fromLat, fromLon, toLat, toLon, color }]`，虚线弧线连接两点（适合 IP / Ping 链路展示） |
| `onSelect` | `(id) => void` | — | 点击地图上任意标记点时触发，配合 `nav.replace(...)` 实现地图内秒切城市/节点 |

---

## 5. 表单、表格与系统通知

普通联网组件无需显示 Cookie 管理。需要手工管理会话的 `.bar` 可在 `<permissions>` 中声明 `<cookies domain="example.com"/>`，普通脚本可在 `meta()` 中声明 `cookieSession: true`。使用 `$metrix.cookies`、配置 Cookie 凭据或已有有效 Cookie 时也会显示管理入口。

从 `bar_template_get({"id":"focus-plan"})` 取得完整示例。把用户输入保存在模块状态里，在 `onChange` 中更新它。需要跨次启动保留的值可以在提交时写入 `$metrix.storage`（`getJSON(key, fallback)` / `setJSON(key, value)` 可直接存取对象）；自定义异步请求可用 `$metrix.resource(key, { fetch, ttl, storageKey, minInterval })` 获得 SWR 缓存、并发去重、按 key 隔离与失败保留旧数据，或用 `$metrix.fetchJSON(url, init)` 发起带状态码错误的 JSON 请求。每个交互控件都应有唯一的 `key`。多语言文案用 `$metrix.t("中文", "English")`，它随 `$metrix.lang`（即 `SetLang`）实时切换。

| 控件 | 参数和事件 |
| --- | --- |
| `$ui.input`、`$ui.textArea` | `value`、`label`、`placeholder`、`maxLength`、`onChange(text)`、`onSubmit(text)`。多行用 `rows` 和 Cmd+Enter 提交。单行可用 `type:"password"`，MCP 节点会隐藏该字段值。 |
| `$ui.numberInput`、`$ui.slider` | `value`、`min`、`max`、`step` 和 `onChange(number)`。默认范围为 0 至 100。 |
| `$ui.select`、`$ui.checkbox` | 下拉框用字符串或 `{value,label}` 选项，返回字符串值。复选框用 `checked` 和 `onChange(boolean)`。 |
| `$ui.table` | `columns` 可用列名或 `{key,label,weight,align}`，`rows` 可用对象或数组。最多显示 12 列、200 行。`onSelect(id)` 返回行 ID 字符串，缺省时返回从 0 开始的行号字符串。`selected` 高亮选中行。`onSort(key)` 由脚本重排数据并设置 `sortKey`、`sortDesc`。 |

在 `<permissions>` 中声明 `<notifications/>` 后，用户可在组件的「来源」区授权或撤销系统通知。只在 `scheduled` 或事件回调中调用 `await $metrix.notify({title:"任务完成", body:"已保存", id:"task", silent:true})`，用 `try/catch` 处理拒绝和限流。相同 ID 替换该组件的旧通知。桌面端每个组件 3 秒内最多发送一次，首次还可能需要系统授权。

将模板源码和这组 `steps` 传给 `bar_run` 或 `bar_preview`，可以在同一沙箱中连续测试最多 32 个动作。两者只在 `notifications` 中记录通知。

```json
[
  {"key":"task","event":"change","actionArg":"写文章"},
  {"key":"presets","event":"sort","actionArg":"minutes"},
  {"key":"presets","event":"change","actionArg":"deep"},
  {"key":"notify","actionArg":true},
  {"key":"save"}
]
```

`bar_inputs_set` 只更新 `<inputs>` 声明的配置。操作正在运行的面板时，先用 `menubar_show` 获取 `actions`，再用 `menubar_action` 传入组件 `id` 和一个动作。按编号操作还需传入最新的 `updatedAt`。`component_notify` 可为已授权组件发送真实通知。这两个实时工具需要桌面端可写 MCP 服务。

### 5.1 跟踪本地脚本并在中途确认

在「组件 → 新建组件 → 面板模板」中选择 **Task Board**，保存组件后在仓库根目录运行[五步示例](examples/task_board.py)。

```sh
python3 docs/examples/task_board.py
```

脚本在去重后停在 40%。点开菜单栏面板，把「结果数量」改成 2，取消「从大到小排序」，点「继续执行」。脚本读取回执，接着排序、选取和生成报告，最终显示 `[2, 3]`。默认等待 600 秒，超时显示失败。`Ctrl+C` 会记录取消。

**文件位置**　点击面板的「复制任务文件路径」，或通过 `bar_get` 读取 `taskPath` 与 `replyPath`。默认使用 ScriptBoard 数据目录下的 `bars/task-board/task.json` 和同目录的 `reply.json`。使用自定义数据目录或多个组件时，可运行 `python3 docs/examples/task_board.py --task-file "复制的完整路径"`。每个组件同时跟踪一个任务。脚本应自己保存需要长期保留的记录，删除组件会删除其数据目录。

**脚本写入**　脚本或数据库适配程序将最新状态写成 UTF-8 JSON，先写同目录临时文件，再用 `os.replace` 替换 `task.json`。文件最大 64 KiB。组件每 500 毫秒检查一次文件变动，不需要联网，也不用设置高频 `scheduled()`。中间需要人工决定的步骤应停在 `waiting`，不能只写一次便继续运行。

```json
{
  "runId": "report-20261217-001",
  "title": "样本分析",
  "status": "waiting",
  "completed": 2,
  "total": 5,
  "steps": ["读取样本", "去除重复值", "排序", "选取结果", "生成报告"],
  "message": "请确认结果数量和排序方式",
  "requestId": "review-1",
  "params": {"limit": 3, "descending": true},
  "paramLabels": {"limit": "结果数量", "descending": "从大到小排序"}
}
```

- 每次运行使用新的 `runId`。`completed` 是已完成的步骤数，`total` 是总数，也可由 `steps` 数组长度推导。`steps` 可省略，模板最多显示 32 行。自定义看板还可读 `data` 对象。
- `running` 默认按实际完成数显示。若写入当前步骤开始时间 `stepStartedAt`（Unix 毫秒）和预计时长 `stepDurationMs`，面板会显示带 `≈` 的估计值，最多推进当前步骤的 95%。单段计时可用 `total: 1`。只有 `completed` 状态显示 100%。脚本失败或取消时写 `failed` 或 `cancelled`，在 `message` 里说明原因。
- `waiting` 时给每个确认点指定新的 `requestId`。`params` 可省略，或包含最多 32 个字符串、数字、布尔值字段。确认期间保持字段定义不变。组件只在点击继续时写 `reply.json`。脚本核对两个 ID，并校验参数取值范围后再继续。下一步由脚本写入新的 `running` 状态。

```json
{"runId":"report-20261217-001","requestId":"review-1","params":{"limit":2,"descending":false}}
```

**自定义组件**　在 `<permissions>` 中声明 `<task/>`，通过 `$metrix.task.read()` 取得本组件的最新状态。无文件返回 `null`，文件有误时返回 `status: "invalid"`。`progress` 是 0 至 100 的整数，`estimated` 表示估算中，`submitted` 表示已提交本次回执。在同步点击回调中调用 `$metrix.task.respond({runId, requestId, params})`。接口不接受任意文件路径，也不启动外部程序。

即使不接入本地任务文件，也可以用 `tray: {progress: 40}` 显示菜单栏进度图标和百分比，或用 `h("Progress", {value: 2, max: 5})` 绘制面板进度条。显式 `tray.title` 和 `tray.icon` 优先。`bar_run` 与 `bar_preview` 支持把上面的状态对象传给 `mockTask`，配合 `steps` 测试 `param:limit`、`param:descending` 和 `continue`，模拟回执不会写入磁盘。

## 6. 发布前自检清单（推荐走 MCP 闭环）

1. **参考标杆模板**：运行 `bar_templates` / `bar_template_get("world-clock-map")` 或 `bar_template_get("native-glass")`；
2. **静态与沙箱校验**：调用 `bar_check`（零警告）→ `bar_run` 测试点击钻取与返回；
3. **明暗双主题视觉体检**：调用 `bar_preview` 检查 `lightPath`、`darkPath` 截图与 `trayIconPath` 菜单栏图标：
   - 顶栏是否保持 26px 克制，无多余大色块按钮？
   - Hero 数字是否开启 `tnum`、字重轻盈、无裁切？
   - 是否去除了不必要的灰底嵌套小卡片？
   - 二级页是否支持 `< 返回` 点击与 `Esc` 键盘回退？
4. **一键分享到社区**：在应用内打开「社区 → 发布组件」，无需登录即可直接发布到开放 GitHub 市场 [`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)。
