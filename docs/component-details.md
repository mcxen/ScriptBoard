# 组件详情与数据详情

首页卡片回答“当前是什么情况”，组件详情回答“这个组件展示了什么”，数据详情回答“某个数据操作最近返回了什么”。编辑和网关管理各自保留原入口。

## Panel 与 Detail

`panel` 和 `detail` 不是同一个页面的两种尺寸，而是两种明确的任务密度：

| Surface | 负责什么 | 典型内容 | 不应承担 |
| --- | --- | --- | --- |
| `panel` | 在菜单栏或桌面悬浮窗中快速查看和操作 | 当前读数、快捷操作、短列表、进入详情 | 长文章、复杂列表与内容的双栏浏览 |
| `detail` | 在独立详情页中查看完整内容和上下文 | 指标总览、文章、图片画廊、表格、双栏列表与内容 | 高频但极轻量的记录操作 |

`.bar` 在根节点显式声明 `surfaces="panel,detail"`，用 `detail-layout="centered|split|full"` 声明详情页布局。一次 `render(env)` 返回独立的 `panel` 与 `detail` 树，二者共享状态但不共享布局。

- 组件有 `detail` 时，组件管理和预览工具栏显示“打开详情页”，点击直接进入详情。
- `.bar` 只有面板、没有自定义详情时，可通过“放大面板”查看 `panel`。只有卡片、只有数据，或 SBA 明确限定的窗口集合中没有 `detail` 时，宿主隐藏通用详情按钮。具体判断见 [barDetailInfo](../src/component_caps.go)。
- 宽屏双栏详情使用 `Split`；窄屏自动折叠为“列表 → 内容 → 返回”，避免把左右两栏硬挤在一起。
- `Markdown` / `RichText` 承担正文，`Image` / `Gallery`（支持容器宽度与图数均衡自适应列数、单图自然比例/小图防拉伸、超长图角标、`maxItems` 多图 `+N` 截断、说明层/图下说明、加载/失败占位与可缩放全屏灯箱）承担图片浏览，`Video` 承担视频播放。视频解码直接使用 MyGo 自带的原生 `ui/video` 播放器；认证视频先经组件凭据下载到受限缓存，再交给同一个播放器。
- 详情页提供平台级声明式布局节点，减少组件作者手写网格/列表样板：`List`（紧凑/标准/宽松密度、缩略图/图标、分割线、选中态与点击回传）、`CollectionView`（同一份数据或自定义双视图在网格/列表间一键切换，支持平台托管与组件受控两种模式，切换保持滚动位置与选中态）、`CardGrid`（自适应卡片组）、`KeyValue`（键值信息行/网格）、`EmptyState`（空状态）与 `Skeleton`（加载骨架）。
- 详情页支持声明式交互控件：`Select`（下拉框，支持禁用项与描述）、`RadioGroup`（单选组枚举，支持 `list`/`card`）、`Segmented`（分段枚举）、`Switch`（支持整行标签与紧凑开关）、`Stepper`（步进器）、`Slider`、`NumberInput`、`Checkbox`、`Input`、`TextArea` 与 `Table`。所有枚举控件与布局节点均与 MCP 校验工具联动。
- 完整的 Detail 样式 Token、节点/控件规格清单与 MCP 开发工具见 [Detail 样式规范与节点清单](detail-style.md)，可运行示例见 [detail-controls-demo.bar](examples/detail-controls-demo.bar) 与 [anime-trending.bar](examples/anime-trending.bar)。

内置 `sb-rhythm` 是本规范的样机：`panel` 只记录喝水和站立，`detail` 左侧是“数据概览 / 补水节奏 / 站立与恢复 / 久坐节律”，右侧显示统计、Markdown 指南或图片画廊。组件没有真实视频内容时不必加入 `Video`，富媒体节点按内容需要使用。

## Panel 与 Detail 联动

从面板打开完整详情时，调用 `$metrix.openDetail({ itemId })`。宿主先把参数交给组件的 `onDetail(params, env)`。从托盘进入时使用独立详情窗，从应用内预览进入时使用主窗口路由。

希望面板保留焦点、已有的独立详情窗跟随选择时，可以这样写。

```js
let selectedId = ""

function selectItem(id) {
  const linked = $metrix.openDetail({ itemId: id, keepPanel: true })
  if (!linked) nav.push("preview", { id })
}

function onDetail(params) {
  if (params && params.itemId) selectedId = params.itemId
}
```

将 `onDetail` 放入组件的 `export default`，将 `selectItem` 绑定到列表行。这里的 `nav` 是面板通过 `$ui.createNav()` 创建的导航栈，需要在 `$ui.navStack` 中提供 `preview` 页面。`keepPanel` 只联动已经打开的独立详情窗，返回值表示该窗口是否已打开。无论返回值如何，组件都会先收到 `onDetail`。

| 交互 | 组件如何标识变化 | 宿主表现 |
| --- | --- | --- |
| 面板钻取和返回 | `$ui.navStack` 自动提供 `pageKey` 和 `pageDepth` | 前进从右侧进入，返回从左侧进入，同层替换轻微上移。各页保留自己的滚动位置 |
| 双栏切换记录 | 根 `Split` 使用稳定的 `detailKey` 或 `selectedKey`，窄屏配合 `activeDetail` 和 `onBack` | 宽屏只过渡右栏，窄屏在列表和详情之间切换 |
| 页签切换 | `detailChrome` 胶囊用 `value` 或 `active` 指示选中项，`Segmented` 提供同一展示区域内唯一且稳定的 `key` | 胶囊内容按页签顺序切换，选中底色或下划线移动，文字位置保持稳定 |

保持页面标识与业务对象对应，避免将刷新时间、计数或加载状态写入标识。动效由宿主的帧时钟驱动，持续约 135–220 毫秒，快速切换以最后一次操作为准。系统开启减少动态效果时，内容直接切换。离屏 MCP 预览输出最终状态。

## 入口和归属

| 组件类型 | 点开组件 | 查看背后的数据 |
| --- | --- | --- |
| 普通脚本 | `/full/{id}` 展示当前维度下的图表、指标和交互 | 可提取记录时显示“数据表”，“原始数据”展示渲染结果 |
| 原生表格 | 在组件详情中直接筛选、排序和展开记录 | 沿用表格本身，不重复提供同一份表格 |
| `.bar` | 允许打开详情时优先展示 `detail`，其次是 `panel` | 声明 `data()` 后提供独立的“数据详情”入口 |
| 同时提供界面和 `data()` 的脚本 | 先进入组件详情，保留图表、表格等视图 | 点“数据详情”进入 `/full/{id}/data` |
| 纯数据组件 | 从管理页进入数据详情，直接访问 `/full/{id}` 也展示相同内容 | 直接打开选中的操作，无需运行可视化脚本 |

`{id}` 是本机保存的组件 ID。数据服务用 `data().id` 和操作名定位结果。两种 ID 可以不同。卡片上的数值可能经过换算、筛选或聚合，也可能来自独立的 `render()` 调用。只有组件作者能确定两次调用是否使用同一份输入。界面分别标明操作名和数据时间，避免把两份结果当成同一次采集。

## 数据详情

1. 首次打开按操作类型和名称排序，优先选择来源操作。已有选择仍有效时恢复该操作。页面调用 `PeekOperation`，切换操作、视图、筛选和翻页均在本地完成。
2. 操作栏下方显示操作说明、标识、缓存状态和采集时间。没有结果时提供手动运行入口，失败时展示错误并允许重试。写入操作仅允许查看已有结果。网关设置、清缓存、桥接和凭据仍在管理页。
3. 按 `inspect` 声明或推断结果展示指标、条目、表格和 JSON。指标描述整体，筛选计数显示匹配数和总数。每页 60 条，条目和表格共享当前页和展开记录。单击记录查看字段，再点收起。
4. 切换操作时按本机组件、数据组件和操作名分别保留视图、筛选、页码与展开状态。筛选或收到新快照时回到第一页并收起旧记录。返回组件详情保留原先的可视化、数据表或原始数据视图。
5. “复制 JSON”复制该操作完整的未筛选结果。界面会截短大型 JSON 预览。普通组件的数据表按当前筛选和排序复制或导出 CSV。

普通数据表保留点文字复制单元格的操作。点行内空白或右侧箭头展开单条记录。排序后继续跟随原记录，筛选隐藏该记录时同步隐藏详情，清除筛选后恢复。记录内容或列定义改变时收起详情。完全相同的重复行按出现顺序区分。

## 返回与窗口

主窗口按导航历史返回。首页悬浮预览打开数据页时关闭弹层，返回首页。菜单栏独立窗口在窗口内切换，按 Esc 先退回组件详情，显式选择“在主窗口打开”才切到主窗口。编辑器只为已保存且没有本地修改的组件提供数据详情快捷入口。

## 回归验收

- 用不同的脚本 ID 和数据 ID 验证打开页面不执行操作，手动运行后查看第 61 条记录，切换及恢复筛选条件，刷新后旧选择消失。
- 验证普通组件不显示数据操作入口，纯数据组件不调用可视化渲染，写入操作没有运行按钮。
- 用 `.bar` 的两个操作验证工作台、全屏页和数据页共用缓存。用独立窗口验证 Esc 与主窗口导航互不干扰。
- 检查浅色、深色和 390 × 844 手机布局。自动化测试见 `src/data_detail_test.go` 和 `src/fabric_stage_test.go`。

### 右上角悬浮菜单与详情卡

用 `detailChrome.floating` 把工具栏固定在**详情内容区**右上角，不占用系统标题栏，也不会挤压画布。这个插槽可与底部浮条同时使用。可直接导入离线示例 [Field Atlas](examples/field-atlas.bar) 体验。

```js
floating: $ui.floatingMenu({
  key: "stations", title: "Stations", tone: "success", width: 284,
  items, onSelect: id => selectStation(id), // Menu items, including subtitle/badge/disabled
  actions: [refreshButton],                // optional compact .bar controls
  inspector: selected ? stationCard : null, // any ordinary .bar node
  panelTitle: selectedName, panelKey: selectedID,
  onClose: clearSelection, closeLabel: "Close station"
})
```

点击工具栏或聚焦后按 Enter 展开列表；点空白处或按 Esc 收起。选择条目后，列表原位切换为独立详情卡，工具栏和画布保持不动。传入 `onClose` 时，关闭按钮和 Esc 都调用该回调。脚本在选择、关闭时更新自己的状态，再调用 `$metrix.invalidate()`。

工具栏使用固定 `key` 可在刷新时保持展开状态；详情卡用条目 ID 作为 `panelKey` 可分别记录滚动位置。列表与详情卡在小窗口内自动限宽、限高并独立滚动，跟随浅色或深色主题。

浮层采用约 160 ms 入场与 100 ms 退出过渡；列表与详情切换时共享同一表面位置，避免双层卡片叠加。系统启用减少动态效果时直接显示和关闭。退场中的旧画面不再接收输入。
