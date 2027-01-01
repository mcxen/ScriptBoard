# SBA v1：一个组件，一份数据，多种窗口

SBA 是 ScriptBoard 的单组件发布包，扩展名为 `.sba`，容器采用 ZIP。在「组件 → 新建组件 → 新建 SBA 组件」创建一个模块，保存后可以切换 Card、Panel、Detail。[专注计数](../examples/sba/focus)展示操作，[天气手记](../examples/sba/weather-glance)展示同一份数据如何从卡片展开为专用预报页。

## 写一个自适应组件

目录中放置下文的 `manifest.json`、`component.ir.json` 和 `component.js`。新模块只需声明一个入口。省略 `provider.adapter` 和填入 `"sba"` 等价。

```json
{"irVersion": 1, "provider": {"entry": "component.js"}}
```

```js
export default {
  render(env) {
    const count = Number(localStorage.getItem("count") || 0);
    return {
      title: "专注次数", big: count, sub: "目标 8 次",
      lines: ["每完成一次专注，在面板中记录。"],
      panel: h("Button", {
        onClick: () => localStorage.setItem("count", String(count + 1))
      }, "记录一次 · " + count)
    };
  }
};
```

同一实例每次刷新只调用一次 `render(env)`。上例自定义了 Panel，Card 和 Detail 共用自动摘要。省略所有自定义视图时，三处都显示摘要。数值可以用 `big` 或 `value`，包括数字 0。卡片优先显示标题与数值，根据剩余高度显示副标题和逐行文字。面板与详情页保留完整行列表。只返回一棵自定义树且没有摘要时，其余已声明的窗口复用这棵树及其交互。

### 何时需要适配

通常 Detail 只是一张空间更大的 Card。**先写一份 `card`**，宿主用同一个快照、控件和回调，在 Panel 或 Detail 可用的宽度下重新布局。不按比例拉伸文字或图片，也不再调用 provider。卡片的 `preferredWidth` / `preferredHeight` 不决定继承它的详情窗口尺寸。需要重新编排时，才给该窗口单独返回视图：

| 需求 | 写法 |
| --- | --- |
| 只是数字、标题和若干行 | 返回 `title / big / sub / lines`；不用写任何窗口树 |
| Card、Panel、Detail 内容相同 | 返回一棵 `card`；可在树中用 `Adaptive` 随实际可用尺寸换行或增减信息 |
| Panel 要提供操作，Detail 仍是大卡片 | 只加 `panel`。在需要跳转的按钮上用 `onClick: () => $metrix.openDetail()`；不要让整张有其他控件的面板拦截点击 |
| 天气等需要专门的详情页 | 加 `detail`，例如 [天气手记](../examples/sba/weather-glance)：卡片看当前天气，面板切温标、打开预报，详情按宽度把逐时与三日预报堆叠或并排。两者仍来自同一条数据记录 |

对于 IR 声明允许的窗口，**该窗口的显式输出优先**；否则共用一个基础视图，按「作者的 `card` → 自动摘要 → `panel` → `detail` → `desktop`」选择第一项。禁用的窗口既不出现，其独有内容也不参与回退。未写专用 `panel` 并且允许 Detail 时，宿主在面板内提供一个独立的「打开详情页」按钮（在编辑器和市场预览中只切换当前预览），其他控件仍可独立点击。显式 `panel` 不再叠加此按钮；仅需要作者自己提供入口的 Card 也可显式返回同一棵树作为 `panel`。只有 Panel 的旧式模块照样可以在 Detail 看到同一份交互。菜单栏文字、传统 JS / BAR / table / model-js 适配器和投放设置不受此规则影响。这里的默认行为适用于支持统一模块和 Card 优先投影的新宿主，并非 v0.3.16 的能力。

可以分别返回 `card`、`panel`、`detail`，也可以覆盖桌面的 `desktop` 和菜单栏的 `tray`。桌面默认沿用卡片。用 `Adaptive` 让宿主在布局时选择一个分支，例如将以下表达式赋给 `card`。

```js
h("Adaptive", {},
  h("Summary", {title: "专注", big: count}),
  h("Column", {atWidth: 260, atHeight: 136, gap: 8, padding: 16},
    h("Text", {}, "已完成 " + count + " 次"),
    h("Progress", {value: count, max: 8})))
```

- 宿主使用视图的可用宽高（逻辑像素）。第一项保底，后续分支中选最后一个同时满足最小宽高的分支。宽高等于阈值时也匹配。高度随内容变化的面板没有固定高度，请用宽度条件。
- JavaScript 构造所有候选节点，宿主只挂载选中的分支。拖动改变布局时复用快照。不要在分支表达式里重复请求数据。
- 默认支持 `home`、`menuBar`、`panel`、`desktop` 和 `detail`。一般只在首页启用。需要限制时，在 IR 顶层写 `"windows": {"home": {}, "panel": {}, "detail": {}}`，其中 `home` 对应返回值的 `card`。未声明的窗口不会通过回退重新出现。清单可写 `presentation.primaryWindow` 指定首选预览。
- 新模块需要支持该入口的客户端。已有 JS、BAR、表格和 model-js 包沿用各自的兼容入口，无需重写源码。[节律](../examples/sba/rhythm)和[饮水记录](../examples/sba/waterlog)分别展示原生 BAR 与 model-js 的用法。

## 先分清三件事

| 层 | 内容 | 谁修改 |
| --- | --- | --- |
| **组件定义（IR）** | 仅一个数据/状态提供者，参数声明、视图和窗口绑定 | 作者；保存源码、打包和升级 |
| **宿主投放配置** | 总开关、用户参数值、位置、次序、大小，以及本机与系统限制 | 用户；开关即时生效，没必要重打包 |
| **窗口呈现** | 同一数据在各处的布局；菜单标题是一行，Panel 是展开面板，桌面悬浮窗可用独立视图 | 作者选择视图，宿主提供窗口、主题、焦点、滚动和输入 |

`home` 是首页卡片，`menuBar` 是系统菜单栏标题或图标，`panel` 是可展开的交互面板，`desktop` 是独立桌面悬浮窗，`detail` 是详情页。`dock` 自 v0.3.14 起不是可投放位置；SBA v1 仍识别旧包中的 `dock` 声明，读取成功不代表可以停靠。包不携带宿主用户数据、社区账户或本机放置配置。一份**实际可用于运行的模型**与完全重写历史来源不同：老 .js/.bar 依旧走其已有执行器；SBA 装载边界统一为 Definition，动态脚本保持原样，不声称可以无损推导旧脚本的静态视图。

## 源目录 = 可读工作稿；.sba = 一个发行快照

```text
waterlog/
├── manifest.json        # 薄清单：稳定 ID、介绍、组件版本、hostApi.min、IR 入口
├── component.ir.json    # 版本化的定义：provider + params + views + windows
├── model.js            # 唯一提供者；也可以是未经改写的 widget.js / widget.bar
├── preview.png         # 可选的预制浅色预览；文件名通过清单指定
├── preview-dark.png    # 可选的预制深色预览
├── README.md           # 可选详情
├── CHANGELOG.md        # 可选人类可读的版本说明
└── mock.json           # 可选离线演示数据；不是用户运行数据
```

`manifest.json` 最小示例：

```json
{
  "format": "scriptboard.package", "formatVersion": 1, "entry": "component.ir.json",
  "id": "waterlog", "name": "饮水记录", "version": "1.0.0", "hostApi": {"min": 1},
  "description": "一眼看见当天饮水量"
}
```

以下是 model-js 兼容示例，同一值展示为可读的首页大字和短小的菜单栏标题。

```json
{
  "irVersion": 1,
  "provider": {"adapter": "model-js", "entry": "model.js"},
  "views": {
    "hero": {"type": "metric", "title": "今日饮水", "fields": [{"key": "total", "suffix": " mL"}]},
    "label": {"type": "text", "fields": [{"key": "total", "suffix": " mL"}]}
  },
  "windows": {"home": {"view": "hero"}, "menuBar": {"view": "label"}},
  "requires": ["windows.v1"]
}
```

```js
function model(env) { return { total: 750 }; }
```

- **model-js**：每次原生 render 只调用一次 `model(env)`，各窗口都投影这一份记录。不表示进程一辈子只调用一次，也不表示不同编辑预览/进程共享一个 JS 对象。各窗口不另设 provider、轮询或执行入口。v1 只接受同步记录及 `text` / `metric` / `stack` 三种投影视图，参数类型只有 `text` 与 `number`。既有 `.bar` 脚本可继续用原生交互/动态布局，不必改写成精简视图。纯菜单栏投影只生成标题与提示，不生成原生排版树。
- **Native**：`js`、`bar`、`table` 适配器保留原有源码/读写入口；窗口使用该类型的原有效果（列表里显示 `viewPolicy: native`），不猜测动态源码中究竟有哪些窗口。原生作者可在发布清单显式声明 `presentation.windows` 以及 `presentation.detailLayout`，供市场在不运行源码时显示；这只是作者对原生输出的描述，不是第二套布局或开关。新建原生 `.bar` 可返回独立的 `desktop` 树；未提供时，桌面悬浮窗优先用 `panel`，再回退到 `card`。
- **三种版本不是一回事**：`formatVersion` 是外壳格式，`irVersion` 是组件描述结构，`version` 是作者发布的组件版本。未来的必需特性放 `requires`；未知必需特性或者不支持的格式/IR/宿主 API 不能静默降级。可选作者元数据放 `extensions` 中的命名空间键，例如 `"acme.label": {"style": "small"}`；读写可往返保留。v1 不会替一个未知扩展执行代码。
- **表格**：仅传作者的列模板，如 `{"columns":["日期","备注"]}`；不会随包导出实际行或指标绑定。有已有行或指标绑定时，拒绝直接换列，避免覆盖本地表。v1 不提供自动数据迁移脚本。

## 预览与发布校验

作者可在清单中设置 `presentation.primaryWindow`。例如节律的声明如下。

```json
"presentation": {
  "windows": ["menuBar", "panel", "detail"],
  "primaryWindow": "panel",
  "detailLayout": "split"
}
```

原生适配器的首选窗口必须列在 `presentation.windows` 中。`model-js` 只填 `primaryWindow`，可选窗口由 IR 的 `windows` 决定。工作台优先使用宿主可呈现且已声明的用户所选窗口，再考虑作者的首选窗口。`dock` 只作旧包兼容读取，不出现在当前宿主的投放或预览选项中。新包请不要声明 `dock`，也不要将它设为首选；若旧包只声明 `dock`，请新增一个受支持的窗口后重新打包。

在客户端社区中，带预览图的本地 SBA 默认先展示图片。只有一种配色时会沿用该图。没有图片时可先看说明或表格列。进入实时预览才创建独立运行实例，切换窗口沿用同一份临时数据。作者预览图不会被试用时的记录替换。

- 清单、IR 和列模板拒绝未知字段及尾随 JSON。扩展信息放入 `extensions`。参数 ID、视图名和字段键不能有首尾空格或使用 `__proto__`，非空数字默认值须为有限 JSON 数字的字符串表示。
- 压缩包可有一层外目录。资源名使用规范相对路径，文件不能重名。每个文件解压后至多 2 MiB，整包至多 16 MiB。
- 读取预览时检查 PNG、JPEG 或 WebP 文件头，每边不超过 8192 像素，面积不超过 8,388,608 像素。仅查看元数据时跳过图片与脚本。

## 作者：打包、提取展示、比较版本

在 ScriptBoard 仓库根目录运行（Go 版本见 go.mod）。CLI 不需要远端账户或运行市场服务。

```sh
go run ./src/cmd/sba pack -in examples/sba/focus -out focus.sba
go run ./src/cmd/sba inspect -in focus.sba
go run ./src/cmd/sba pack -in examples/sba/waterlog -out waterlog.sba
go run ./src/cmd/sba inspect -in waterlog.sba
go run ./src/cmd/sba catalog -in waterlog.sba -out ./catalog-1.1.0
go run ./src/cmd/sba wrap -in ./old-component.zip -out converted.sba
go run ./src/cmd/sba wrap -in ./widget.js -id my-widget -name "My widget" -version 1.0.0 -out my-widget.sba
```

`catalog` 将 `listing.json` 和包内声明的明/暗图片写到新建或空目录；对于 SBA，inspect 只解压清单和 IR，catalog 再额外打开已声明的图片；两者都不打开 provider、文档或 mock，不执行作者代码、生成截图或附送源文件。市场介绍不证明包的运行内容完整；实际导入会另行校验。没有图就只写 JSON。原始 .bar 的包装方法同 JS；核实是列模板的 JSON 可用相同入口包装。旧版社区 ZIP 可直接导入或转换；不能把包含很多组件的市场快照当成一个组件。

Git 仓库保留每一版的**完整源树**。公共组件库可用 `<id>/vX.Y.Z` 标签；单组件仓库也可用 `vX.Y.Z`。发布者从已经选定的版本目录构建，再把明确的标签/提交写入发布包（**不自动验证当前工作树与 Git 相同**）：

```sh
# 在作者已经 checkout 相应版本的本地仓库取得完整提交 ID：
git rev-parse 'waterlog-example/v1.1.0^{commit}'
# 从 ScriptBoard CLI 所在目录运行；将 FULL_COMMIT 换为上一步结果。
go run ./src/cmd/sba pack -in /path/to/widgets/waterlog-example -out waterlog-1.1.0.sba \
    -tag waterlog-example/v1.1.0 -revision FULL_COMMIT
python3 tools/sba_history/history.py --repo /path/to/author-repo \
    --component waterlog-example --path widgets/waterlog-example --output-dir /path/to/history
```

输出 `releases.json`（版本、日期、说明、Git 版本、前一版）以及每两个相邻稳定版本之间的 `diffs/*.patch`；每个差异只涉及当前组件的文件。将历史和市场预览放在发布包旁边，**不把 .git、其他版本源码、二进制历史写入每个 .sba**。只有数字形式的稳定 `MAJOR.MINOR.PATCH` 标签进入 v1 的历史索引；预发布和 build 元数据不进入。详见[历史工具说明](../tools/sba_history/README.md)。

## 包体与速度

可给 `sba pack` 显式增加 `-optimize-previews`。对于 PNG，仅无损重新压缩已有的图像扫描数据，整包确实更小时才采用；不降低分辨率或色彩，不把照片统一降为有损图。作者已优化的 PNG 可能完全不变。宿主保存现成的可运行源码，所以一个已经安装的普通组件不需要在每次显示时重新解压它的 .sba。详见[离线旧/新对照实测与复现命令](sba-bench.md)与[真实节律专项及最终 SQLite 优化复测](sba-rhythm-bench.md)；市场列表提速并不等于所有组件或应用启动加速。

## 可选数据能力：SQLite 状态库

在 `component.ir.json` 顶层声明 `"storage": "sqlite-kv.v1"`（可同时给 `requires` 加同名项）。v1 只在 `bar` / `model-js` 提供者上开放，与包名/预览目录分开。参考 [可点击的离线计数器](../examples/sba/sqlite-counter)：

```js
const n = Number(localStorage.getItem("count") || 0);
const add = () => localStorage.setItem("count", String(n + 1));
```

- 复用既有 `localStorage` / `$metrix.storage` API（包括字符串和 JSON 形式）；普通 .bar 不声明该能力，继续用原有 JSON。启用后，多个窗口复用一个实例及其内存读缓存；写入事务落到当前组件专属的真实 SQLite 文件。沿用现有每组件键数量/体积上限。用户数据不会进入 IR、.sba、预览图或 Git 历史。包既不能指定任意 DB 文件，也不能提交原始 SQL；它不是通用关系查询/FTS 或随包分发用户数据库。
- 首次从旧安装升级时，在同一事务内初始化表、复制已有 JSON KV、记入 SQLite 数据版本；后续启动不重复导入，原始 JSON 不改动。原包升级不修改用户数据；若较旧版本不再声明 SQLite，保留使用中的版本并明确报错。卸载组件保留数据库，以便同一稳定组件 ID 重装恢复。两个不同组件的存储互不共享。
- SQLite 仅在组件实际要求时加载。利用项目已依赖的 FFI 和系统 SQLite；不添加 Go 模块版本、不拉取新运行时，也不注册新的编辑器。实际运行验证为 Linux x86-64，库为系统的 `libsqlite3.so.0`；macOS（`/usr/lib/libsqlite3.dylib`）与 Windows（`winsqlite3.dll`）提供 amd64/arm64 加载入口，不能把交叉编译当作本机验证。Android、iOS 和其他未支持体系结构，以及系统库缺失时，导入带此能力的组件会明确失败，绝不假装已转用 JSON。参见 [SQLite 预编译语句](https://www.sqlite.org/c3ref/stmt.html)。
- 当前没有跨设备数据库同步、任意数据表 SQL 或自动移除用户数据的按钮。这些不是 v1 已有能力。

## 现有数据中心（SB Data Fabric）

SBA 使用原有 Data Center，不是新增服务。原生 JS、原生 .bar 或 model-js 可通过作者明确导出的 `data().operations` 注册数据操作，也可只做 UI，不注册。真实节律原版没有该声明，所以不把用户饮水、站立记录暴露为服务。参见[数据中心支持范围](sba-data-center.md)和[可安装的本地计算示例](../examples/sba/data-center-readout)：同一个函数让菜单显示 30，同一输入在数据中心返回 30；这不是跨运行环境自动共享储存。

## 内置的运行状态组件

[ScriptBoard · 运行状态](../src/status/README.md) 从菜单栏展示当前客户端的内存趋势、JS 渲染和数据操作、服务状态与组件上报。普通 JS 和原生 BAR 可在 `render` 的返回值中附加 `health: { status: "warn", message: "数据有延迟" }`。宿主只向与内置源码一致的状态组件提供本机汇总快照，社区沙箱使用标为「演示」的示例数据。

## MCP 客户端

先用 `tools/list` 检查 [SBA MCP 接口](sba-mcp.md) 是否提供 `sba_create`。此工具已进入主分支，v0.3.15 正式版尚不提供；该版本先在本地用上文的 `sba pack` 生成 `.sba`。工具可用时，传入 `manifest`、`source` 和可选 `definition` 即可打包；未请求安装时，把返回的 `packageBase64` 解码为 `filename`。

已有包可用 `sba_inspect` 检查，用 `sba_install` 安装。`sba_list` 用于查看已安装组件，`sba_export` 可取回当前或上一个版本的原始包。附件上限为 5 MiB。

## 使用者：安装和保留上一版

- 将一个或多个 `.sba` 文件直接拖入桌面主窗口，即走相同安装/升级流程；不同文件失败互不影响。系统的「打开方式 → ScriptBoard」也接入相同入口。正常安装完成后可从提示点「查看」。
- 桌面端「社区 → 导入组件包」识别 `.sba` 及仍在使用的旧 ZIP。社区详情可以导出为 `.sba`，或为旧宿主导出其支持的脚本 ZIP。旧宿主不能读取新 `.sba`；如要用新窗口能力，需要当前这套宿主。
- 以稳定发布 ID 对齐已安装的组件；无效更新不会替换当前可用版本。已安装的 SBA 源码若在本地被编辑，更新会保留本地修改、提示先备份，而不是静默覆盖。导出的安装**原包**不是附带本地编辑的草稿。
- 宿主在市场缓存之外保留安装时的完整原包和上一版原包（最多两份），应用重启后仍可取。若发行包与内置 .bar 标识相同，内置版照常保留；SBA 副本在组件管理中标为 `(SBA)`，重复安装升级这个副本，而不擅自复制内置版的私人数据。原有同 ID 的社区副本则就地升级。桌面社区详情里可「导出安装时的原包」或「导出上一版原包」，再通过正常导入入口安装所选版本。还原不会绕过表格列/本地源码检查。保留的是组件版本，不复制用户历史或宿主偏好。
- `src/internal/sba` 定义与降级到现有渲染协议；`src/internal/community/sba.go` 负责构建/读取发布包；`src/cmd/sba` 是作者工具。可编辑的完整源码请以作者 Git 工作树为准。v1 不提供任意私有 ZIP 文件或额外脚本路径的通用运行能力。

## 参考而非复刻

- [W3C EPUB 3.3：OCF 容器](https://www.w3.org/TR/epub-33/#sec-ocf)：参考一个归档搭配明确入口/资源文件的分工；SBA 不伪装 EPUB，也不复制其 XML 或媒体类型约束。
- [VS Code：Extension Manifest](https://code.visualstudio.com/api/references/extension-manifest) / [Contribution Points](https://code.visualstudio.com/api/references/contribution-points)：借鉴作者声明扩展位置、宿主管理展示的思想；窗口只声明绑定，不变成可独立运行的插件。
- [AppStream Metadata Quickstart](https://www.freedesktop.org/software/appstream/docs/chap-Quickstart.html)：参考适合软件目录使用的短说明和截图，把包的可展示资料与运行入口分开。
