# `.bar` 远程数据源

在 `<bar>` 的 `<sources>` 中声明 JSON 接口。运行时负责请求、重试和缓存，组件在 `render(env)` 中读取 `$metrix.sources`，按当前状态生成面板。不要在 `render` 中触发刷新，否则刷新引起的重绘可能再次发起请求。

完整示例见 [docs/examples/remote-source.bar](examples/remote-source.bar)。示例把接口地址放在输入项 `baseUrl` 中，通过 `$metrix.sources.main` 读取一条待办。

## 声明数据源

在 `<permissions>` 中用 `<network origin="…"/>` 声明允许访问的来源。即使地址由输入项拼接，最终 URL 也必须在授权范围内。`network` 属性只选择网络模式，无法授予访问权限。

一个 `<sources>` 可包含 1 至 16 个 `<source>`。每个源只使用属性配置，不含子节点。时长带单位，例如 `15s`、`5m`、`1h`，精度为毫秒。

| XML 属性 | 用法与默认值 |
| --- | --- |
| `name` | 必填，组件内唯一。以英文字母或下划线开头，后续可含数字和连字符，最长 64 个字符，禁用 `__proto__`。`name="main"` 对应 `$metrix.sources.main`，含连字符的名称用方括号访问。 |
| `url` | 必填，接口地址。可用 `{{inputs.baseUrl}}` 引用 `<inputs>` 声明的输入项。按原值替换，不执行 JS，也不自动进行 URL 编码。不要把密钥写入 URL。 |
| `method` | 默认且仅支持 `GET`。 |
| `network` | 默认 `auto`，在网络错误或超时后，可用下一次重试尝试直连。`system` 沿用系统网络设置，`direct` 使用直连。 |
| `credential` | 可选，引用 `<credentials>` 中与接口地址匹配的凭据 ID。需要登录的接口可通过 `source.login()` 打开登录入口。 |
| `refresh` | 自动刷新间隔，最小 `1s`，最长 7 天。 |
| `timeout` | 每次请求尝试的超时时间，默认 `15s`，范围为 `1ms` 至 `2m`。 |
| `retries` | 网络错误、超时或 HTTP 5xx 后的重试次数，取值 `0`、`1` 或 `2`，默认 `1`。设为 `0` 可关闭重试。 |
| `cache` | 缓存有效期，最长 365 天。填 `0` 或省略表示不持久化。 |
| `stale-if-error` | 默认 `true`。刷新失败且有可用旧数据时保留旧数据，设为 `false` 可关闭这一行为。 |

不填 `refresh` 时，数据源跟随组件调度，缓存有效期内可复用结果。显式设置 `refresh` 后，数据源按自己的间隔重新请求，即使缓存仍有效。多个数据源独立加载，一个源失败不妨碍其他源显示结果。同一组件原有的 `scheduled(env)` 可以继续执行，不需要在其中重复刷新数据源。关闭实例取消请求和定时器；切换参数会取消旧请求，离线时不会发起网络请求。

启用 `cache` 后，客户端将通过校验的**原始 JSON** 保存到组件结果缓存，不占用 `$metrix.storage`。缓存键按组件、源名、请求模板、所有输入和凭据身份等隔离。启动时优先显示可用快照，未过期则跳过首次请求；过期后重新请求，失败是否保留由 `stale-if-error` 决定。有效期不是自动删除期限，快照由客户端统一清理。**不适合在本地保存的响应请省略 `cache`**；同一实例中仍可在失败时保留上次的成功值。

接口应返回 UTF-8 编码的 JSON，响应体最大为 1 MiB。重定向的每一跳都要符合网络权限。凭据只在目标地址与凭据配置匹配时使用，不隐式附带组件 Cookie。沿用 `<credential>` 的 `<invalidate>` 与 `<recover>` 规则，包括登录失效、业务码匹配和有界重放。`retries` 不会重试认证失败。预览或自定义传输（例如 MCP `mockFetch`）不会因直连或回退绕过宿主限制。

`bar_detail_schema` 的 `manifest.sources` 描述 XML 约束。`bar_check` 和 `bar_detail_validate` 校验声明及离线首帧；`bar_run` 可传 `mockFetch` 模拟网络，例如为示例的 `https://jsonplaceholder.typicode.com/todos/1` 返回 `{"title":"整理书架","completed":false}`。MCP 解析结果中的 `timeoutNs`、`cacheNs`、`refreshNs` 以纳秒表示。

## 读取状态和执行操作

下表中的 `source` 指 `$metrix.sources.main` 这样的数据源对象。

| 成员 | 含义 |
| --- | --- |
| `source.data` | 已解析的 JSON，可直接读取字段。判断是否有值时注意 `0` 和 `false` 也是有效数据。 |
| `source.loading` | 正在加载首份数据。 |
| `source.refreshing` | 正在刷新已有数据。判断是否忙碌可用 `source.loading \|\| source.refreshing`。 |
| `source.cached` | 数据从缓存恢复，可能仍在有效期内。 |
| `source.stale` | 缓存已过期，或刷新失败后保留了旧数据。 |
| `source.fetchedAt` | 上次成功获取数据的 Unix 时间戳，单位为毫秒。未取得数据时为 `0`，有值时可直接传给 `$metrix.format.updatedAt`。 |
| `source.error` | 无错误时为 `null`，出错时为 `{ kind, message, status }`，分别表示错误类别、提示信息和 HTTP 状态码。无 HTTP 状态码时 `status` 为 `0`。 |
| `source.refresh({ force: true })` | 不传 `force` 时可复用有效数据。`force: true` 跳过有效期检查。Promise 成功时返回 `true`，失败或取消返回 `false`。同一源已有请求在进行时复用该请求。按钮回调可直接返回这个 Promise。 |
| `source.login()` | 配置了 `credential` 时可用。在用户点击登录按钮时调用，登录成功后会强制刷新数据。 |

**刷新失败时，`source.error` 和 `source.data` 可以同时有值。** 面板可继续展示上一次成功取得的内容，同时显示错误、缓存标记和 `fetchedAt`。不要用本次渲染时间代替上次成功时间。

`error.kind` 的取值：`offline`（离线）、`permission`（权限或地址不符）、`network`、`timeout`、`canceled`、`auth`（包括 401/403）、`http`、`size`（响应过大）、`json`、`business`、`runtime`。错误文案与请求日志不包含服务端正文、解析后的 URL 或请求头。

## 校验和转换 JSON

需要校验业务字段时，可在组件的默认导出对象上定义 `transformSource(name, data)`。运行时对新响应和从缓存恢复的 JSON 都会调用它。根据 `name` 区分数据源，并同步返回要交给 `source.data` 的值。无需转换的源直接返回 `data`。

如果接口返回 HTTP 成功但业务字段无效，可以抛出异常。抛出异常、返回 `undefined` 或返回 Promise 都会导致转换失败。新响应转换失败时，`source.error.kind` 为 `business`，不会覆盖上次成功的缓存。

## 在面板中显示状态

`$metrix.sourceStatus(source, options)` 返回一个可直接放进面板 `Column` 的节点。它显示加载、刷新、空数据或错误提示，并按状态显示缓存标记、更新时间和操作按钮。它只负责状态，业务内容由组件根据 `source.data` 渲染。

刷新按钮调用 `source.refresh({ force: true })`，请求进行中隐藏。认证失败且数据源声明了 `credential` 时显示登录按钮。渲染节点本身不会发起请求或打开登录窗口。

`options` 可省略。常用配置如下。

| 选项 | 用法 |
| --- | --- |
| `title`、`icon` | 指定标题后使用标准 `$ui.topBar`，刷新按钮移到顶栏；图标可选。 |
| `lang` | 传入 `env.lang` 跟随应用语言。`zh` 使用中文，`en` 使用英文。未指定时优先读取 `$metrix.lang`，缺省为中文。 |
| `labels` | 按需覆盖文案。支持 `loading`、`refreshing`、`empty`、`ready`、`error`、`cached`、`updated`、`refresh`、`login`。`error` 是错误前缀。 |
| `errorMessages` | 按 `source.error.kind` 覆盖错误详情，例如 `{ auth: "请重新登录", timeout: "请求超时" }`。未设置的类别沿用 `source.error.message`。 |
| `empty` | 布尔值，可按业务字段指定空状态。默认将缺失值、`null`、空字符串、空数组和空对象视为空。 |
| `showUpdatedAt`、`showRefresh`、`showLogin` | 默认均为 `true`。面板已有对应信息或按钮时，将相应选项设为 `false` 可避免重复。 |

## 格式化数据

`$metrix.format` 下的函数都返回字符串，无需 `Intl`。数值可以是有限数字或数字字符串，缺失或无效的数值显示为 `—`。`digits` 是保留的小数位数，范围为 `0` 至 `20`。

| 函数 | 规则 | 示例结果 |
| --- | --- | --- |
| `percent(ratio, digits)` | 比例乘以 100 后添加 `%`，默认保留 0 位小数。允许超过 100%。 | `percent(0.125, 1)` → `12.5%` |
| `quota(used, total, unit)` | 按已用量、总量和可选单位排列。 | `quota(3, 10, "GB")` → `3 / 10 GB` |
| `money(value, currency, digits)` | 默认 `USD`、2 位小数。`USD`、`CNY`、`JPY`、`EUR`、`GBP` 使用货币符号，其他三字母代码保留在金额前。 | `money(12.5, "CNY")` → `¥12.50` |
| `resetTime(epochMs, nowMs)` | 计算到重置时间的倒计时。两个参数均为毫秒时间戳，省略 `nowMs` 时使用当前时间，已到期显示 `0s`。 | `resetTime(5400000, 0)` → `1h 30m` |
| `updatedAt(epochMs)` | 按本地时间显示 `HH:mm:ss`，非当天加上 `YYYY-MM-DD` 日期。 | 当天上午九点零五分零三秒显示 `09:05:03`。 |
| `number(v, decimalsOrOpts)` | 千分位分组；第二参可为固定小数位数字，或 `{decimals,minDecimals,maxDecimals,grouping}`。 | `number(1234567.5,1)` → `1,234,567.5` |
| `compact(v, {lang,decimals})` | 中文 `万/亿`，英文 `K/M/B/T`，默认 1 位小数。 | `compact(12345)` → `1.2万`；`compact(12345,{lang:"en"})` → `12.3K` |
| `bytes(v, {base,decimals})` | 默认 1024 进制 `B/KiB/MiB/...`；`base:1000` 使用 SI 单位。 | `bytes(2048)` → `2 KiB` |
| `time(ts, opts)` / `dateTime(ts, opts)` | 固定 UTC 偏移的纯数学格式化（不依赖沙箱 `Intl` 时区）；`opts.offset` 为分钟，缺省取 `$metrix.tzOffset()`（宿主秒，UTC+8=28800）或运行时本地偏移。 | `dateTime(1700000000000,{offset:480})` → `2023-11-15 06:13:20` |
| `inZone(ts, ianaZone, opts)` / `$metrix.zonedTime(ts, ianaZone)` | 由宿主 Go `time.LoadLocation`（内嵌 `time/tzdata`）解析真实 IANA 时区，自动处理夏令时。`inZone` 默认 `YYYY-MM-DD HH:mm:ss`（支持 `seconds:false`、`timeOnly`、`dateOnly`）；`zonedTime` 返回 `{year, month, day, hour, minute, second, weekday, offsetSeconds, offsetMinutes, zone, abbreviation}`，未知时区返回 `null`。 | `inZone(ts, "America/New_York", {seconds:false})` |
| `relative(ts, {now,lang})` | 相对时间，中文 `刚刚/x分钟前`，英文 `just now/x min ago`。 | `relative(ts,{now:Date.now()})` |
| `duration(ms, {lang})` | 时长，中文 `1时2分5秒`，英文 `1h 2m 5s`。 | `duration(3725000,{lang:"en"})` → `1h 2m 5s` |
| `pad2(n)` | 两位补零。 | `pad2(7)` → `07` |

时间戳自动区分秒/毫秒：绝对值 `< 1e12` 视为秒并乘以 1000。旧的 `updatedAt` 仍按运行时本地时区显示，保持兼容；新代码建议使用 `time` / `dateTime` 以获得确定偏移。

## 多语言、JSON 存储与请求

- `$metrix.lang` 是实时 getter，`SetLang` 后自动变化；`$metrix.t(zh, en)` 在 `lang` 以 `zh` 开头时返回中文，否则返回英文（`en` 为空回退中文）。`sourceStatus` 的空态/错误文案随语言自动切换。
- `$metrix.storage.getJSON(key, fallback)`：键不存在或 JSON 解析失败时返回 `fallback`；`$metrix.storage.setJSON(key, value)` 先 `JSON.stringify` 再持久化，`undefined` 会删除该键，`null` 存为字面量 `null`。
- `await $metrix.fetchJSON(url, init?)`：封装 `fetch` 与 JSON 解析；非 2xx 抛出带数字 `status` 属性的 `Error`，响应不是合法 JSON 时抛出可读错误。

## `$metrix.resource(key, options)` SWR 控制器

用于组件内自定义请求（区别于声明式 `<sources>`：后者由宿主调度与缓存）。同一 `key` 返回同一控制器实例，不同 `key` 状态完全隔离，切 tab 的旧请求不会回写新 tab。

```js
const posts = $metrix.resource("posts", {
  ttl: 60_000,                 // 新鲜缓存毫秒；0 表示总是重新校验
  storageKey: "sb_resource_v1",// 持久化命名空间，实际键为 storageKey + ":" + key
  minInterval: 2_000,          // 非强制刷新的最小间隔（防连点）
  fetch: async () => $metrix.fetchJSON("https://api.example.com/posts"),
});

// 渲染期只读状态（配合 $metrix.invalidate() 重绘）：
// posts.loading / posts.data / posts.error ({message,status}|null)
// posts.updatedAt（毫秒）/ posts.key / posts.state（只读快照）
posts.load();                 // 缓存新鲜且在 ttl 内直接 resolve，否则 refresh(false)
await posts.refresh(true);    // 强制刷新；并发 in-flight 去重；resolve 控制器本身，不 reject
posts.clear();                // 清空状态与持久化缓存
```

- 创建控制器时自动从 `storageKey + ":" + key` 恢复 `{data, updatedAt}`；每次成功写入并持久化。
- 请求失败时保留旧 `data`，仅写入 `error` 并触发 `$metrix.invalidate()`；`refresh`/`load` 捕获错误后仍 resolve 控制器，避免 unhandled rejection。
- `fetch` 可返回数据、`Promise<data>`，或 `Response`/`Promise<Response>`（自动 `ok` 检查与 `.json()`）。
- 控制器发起的后台请求会被宿主 `WaitIdle` 跟踪，MCP `bar_run` / `bar_preview` 的 `steps` 会等待其结束后再返回快照，避免详情骨架屏假死。
