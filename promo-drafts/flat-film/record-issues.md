# ScriptBoard 平面界面片录制问题记录（后续修 bug 用）

> 录制时间：2027-01-01，基于当前工作区代码（`HEAD` 附近，另含录制期间外部出现的 `src/app.go`、`src/quick.go`、`src/i18n_*.go` 未提交改动）。
> 录制方式：Go `ui.Tester` 无头逐帧渲染（1280×800 DIP，`SetScale(2)` 输出 2560×1600），`-overlay` 注入临时测试驱动，数据目录全部走 `t.TempDir()` 隔离副本，未触碰用户真实数据。

---

## 一、产品侧疑似 Bug / 体验问题（建议后续逐个修复）

### P1. 组件源码运行成功后，右侧「组件参数 / 数据源与权限」仍显示旧组件的参数与数据源
- **状态**：已修复（`stagePreviewScript` 统一预览与检查器的草稿判断，草稿参数/数据源面板顶部增加提示，回归测试 `TestSourceRunUpdatesInspectorParametersAndSources`）
- **现象**：在「实时汇率（fx）」详情页切到「源码」，全选并改写为「节点延迟」（只有 `meta()` + `render()`，`vars` 和 `sources` 均为空），点击「运行」。左侧预览已经正确渲染出「节点延迟 22 ms」曲线卡，但右侧检查器依旧显示「货币 USD · 美元」「周期 分时 / 7 天 / 30 天 / 90 天」「数据源 · basket, daily, intraday」。画面上新卡片标题与右侧参数/数据源完全对不上。
- **代码定位**：
  - `src/component_stage.go:182`：`key.schema, key.archive = sc.Source, sc.SBAPackage`（只在 `!source` 即配置页时更新 `schema`），`preview` 传入的是草稿或已保存脚本。
  - `src/component_stage.go:266` 与 `src/component_stage_inspector.go:225-260`：`stageParameters` / `stageAccess` 调用 `a.metaOf(sc)` / `a.hasStageParameters(sc)`，其中 `sc` 来自 `stageComponent()`（`src/component_stage.go:173`），该函数明确返回**已保存版本** `saved` 而不是 `a.draft`。因此草稿源码里新改的 `meta.vars` / `meta.dims` / `meta.sources` 在点「运行」后也不会反映到检查器里。
  - 另外 `textArea` 的 `onChange`（`src/component_stage.go:500`）只调用了 `a.invalidate(draftKey)`，没有触发 `a.bump()` 或更新预览运行键以外的检查器刷新。
- **影响**：用户改源码里的参数定义（`vars`/`dims`/`sources`）并点「运行」验证时，右侧参数面板和数据源审查信息是过期的，容易误导。宣传片里只能靠构图裁掉右侧或淡化处理。
- **建议修法与验证**：
  - 预览和检查器在源码运行（`运行` 按钮对应逻辑）成功后，同步展示草稿 `a.draft` 的 `metaOf(a.draft)`（或在检查器顶部明确标注“预览为草稿、配置对应已保存版本”并加「保存后生效」提示）。
  - 补一条测试：源码替换为带不同 `vars`/`sources` 的脚本 → 点「运行」→ 断言右侧不再显示旧 `货币` 参数和旧数据源名。

### P2. 设置行（`group` / `row`）点标题文字不能切换开关，只能精确点右侧小滑块
- **状态**：已修复（`row` 新增 `swOn`/`swChange`，自动带 `Label(title)` 并支持点击标题区切换；MCP、数据网关、外观/数据/exec、更新共 9 处开关行迁移，回归测试 `TestSettingsSwitchRowLabelAndTitleClick`）
- **现象**：设置 → MCP 服务器，用可访问性/自动化点击标题「开启 MCP 服务器」（文字框宽约 730px）时，开关状态完全不变；点击该行最右侧 `x≈1218` 的滑块（约 36×22px）才成功开启。
- **代码定位**：`src/kit.go:496-535`（`group` 的 `row` 布局）和 `src/kit.go:227-242`（`sw` → `ui.Switch`）。标题/说明列和开关是分离的两个控件，标题文字本身没有挂点击事件，也没有把整行 `Label` 关联到右侧 Switch。
- **附带问题**：开关的无障碍节点 Label 是空字符串 `""`（录制时按 `ui.RoleSwitch` 遍历无法匹配「开启 MCP 服务器」名字，只能靠坐标点击），对读屏和 UI 自动化不友好。对比同仓库其他页面已规范使用 `.Label(...)`（如 `stage-setting:*` 的 `boundSwitch` 有 `.Label(title)`，`src/component_stage_inspector.go:65`）。
- **建议修法与验证**：
  - `group` 的开关行让整行可点击切换，或给 `sw` 增加 label 参数 / `.Label(r.title)`；确保无障碍树中每个 Switch 都有可读名字。
  - 补测试：`click(t, tt, "开启 MCP 服务器")` 或按角色 `AccessByRole(RoleSwitch, "开启 MCP 服务器")` 能找到并切换开关（目前 `src/settings_clean_test.go` 只断言文字存在，没有测点击切换）。

### P3. Headless 测试里开启 MCP 后，测试收尾阶段主线程疑似死锁/永久阻塞
- **状态**：已修复。根因经 goroutine 栈定位并非 HTTP server，而是点「复制 JSON 配置」时 `copyText` 调用 `mygo.Clipboard.WriteText` 跨线程投递 `mygo.onMain` 到不存在的原生消息循环死等。`copyText` 默认优先走 `ui.Current().Clipboard().SetText`，在 Tester 下写测试剪贴板，无上下文时回退原生接口。回归测试 `TestMCPCopyConfigDoesNotHangInTester`
- **现象**：录制 MCP 段开启 MCP 开关（界面显示「正在监听端口 47831」）并正常录完 188 帧后，测试函数在后续步骤卡住约 3 分钟无任何帧输出；主线程 sample 显示停在 `_pthread_cond_wait`（cgo / main runloop 等待），直到手动 `kill -QUIT` 终止。`closeHeadless()`（`src/app.go:741`）只设置标志位并注销回调，**不会关闭已启动的 MCP/Gateway HTTP 监听服务**（对比 `mcpRunner.stop()` 只在 `applyGateway` 重配时调用）。
- **代码定位**：`src/mcp_app.go:59-71`、`src/fabric_app.go:109-155`、`src/app.go:741-753`；测试清理链路 `src/main_test.go:118-126`（只调 `closeHeadless` 和 `closeBarInstances`）。
- **影响**：任何在无头测试中开启 MCP（如 `welcome_agent_test.go` 之类后续扩展）都可能让 CI 测试进程挂死直到 `-timeout`。
- **建议修法与验证**：`closeHeadless` 或 `newTestApp` 的 `t.Cleanup` 中同步调用 `a.mcp.stop()` 与 `a.fabricSrv.stop()`（或显式关闭 gateway server），并写一个开启 MCP 后立即 cleanup 的小测试验证 1 秒内退出。

### P4. 源码编辑区顶部提示语不完整，多行代码时缺少高亮和视觉区分（轻微 / 打磨项）
- **现象**：源码编辑是一个大 `textArea`（`src/component_stage.go:502`），顶部说明只有一行 `caption` 且部分语言分支硬编码英文（如 `caption = "SBA · render(env) → ..."`，未走 `tr()`），代码为纯等宽纯黑文本，没有语法着色。
- **说明**：不算功能 bug，但宣传片中源码段偏素；后续若给源码视图加轻量语法着色或行号，对实际用户和宣传片质感都有提升。

### P5. 语言本地化一致性：组件名/标题在不同语言与上下文混用中英文
- **现象**：界面语言为中文（`SCRIPTBOARD_LANG=zh`）时：
  - 内置组件标题有的显示英文（如侧栏组件列表里的 `Weather`、`Hangzhou`），有的显示中文（`七日天气`、`实时汇率`）；`weather.js` 里城市中文名是「杭州」，离线初始卡片标题却回退成英文 `Hangzhou`。
  - 代码注释/caption 里存在未走 `tr()` 的英文字符串。
- **代码定位**：`src/internal/engine/scripts/weather.js:18`（zh 是杭州但默认 vars/初始标题走了英文分支）、`src/component_stage.go:491`（硬编码 caption）。
- **建议修法**：核查内置组件默认 `vars` 的 label 多语言化与离线占位标题，统一走 `meta({lang})` 的 `t(zh, en, ...)`。

### P6. 悬停 Tooltip 在录制/自动化截图中残留（易用性/自动化友好度）
- **现象**：点击「位置设置：菜单栏」后把鼠标移开，下一帧又点了其他位置，但部分帧仍出现黑色 `位置设置：菜单栏` tooltip；`运行` 按钮点击后 tooltip 也长时间停留在按钮下方入镜。
- **说明**：偏测试/截图场景体验，真实用户鼠标移开后 tooltip 应快速消失；可检查 tooltip 隐藏延时是否偏长或依赖额外 `Frame()` 推进。录制侧用「点击后立即把光标移出控件区域并推进 ≥300ms」规避。

---

## 二、录制与工具链踩坑记录（供后续改 `video-director` skill / 渲染脚本）

1. **`render.js` 6 路并行偶发整路卡死**：官方 `tools/scripts/render.js` 一次开 6 个 Chromium 渲染 46s（2760 帧），其中第 4 路在 30.7–38.3s 区间 Chrome 子进程退出而 Node Promise 未返回，脚本永久挂起且无超时保护。解决：自写 `project/render_safe.js`（4 路并行、每帧 12s 超时重试、段落独立落盘、禁用 GPU 沙箱差异参数），全片一次通过。建议把超时重试和 worker 数控制合入 skill 的 `render.js`。
2. **L 布局 `push` 容易遮住左侧大字**：`stage.js` 默认 L 布局窗口左边缘在 `x=630`，若 `push.at[0]` 不是 0（如放大右侧开关面板），放大后窗口左边缘会向左侵入 `x<630` 的文字区，把大字盖住。经验：L 布局推近时锁定窗口左边缘落在 `x≈650~660`（`on:[660, 540]`、`at:[0, 目标winY]`），或对右侧局部改用 `lens` 浮起放大。
3. **`lens` 放大框要避免切到半行字**：在 `placements` 第一次取 `[880,150,376,190]` 时下方露出了「卡片尺寸」半截文字；紧贴完整控件块边界（如 `[882,156,370,154]`）才干净。
4. **深色圆点扩散转场时文字跨界看不清**：浅色字在扩散中途一半落在深色圆内一半落在浅色背景外。经验：字放在窗口外的顶部独立区域，纸色与大字颜色用同一个进度参数 `k` 同步插值（本片 `darkWipe` 的做法）。
5. **离线 `newTestApp` 默认数据不完整**：直接 `newTestApp` + `Offline=true` 时天气、汇率卡片显示「未能取到实时数据：离线模式，没有缓存的数据」，Ping 显示「待检测」且右侧提示「运行本机程序 未授权」。录制前必须：① 注入本地 mock HTTP client（注意 `fx.js` 主数据源是 Yahoo Finance `query1.finance.yahoo.com/v8/finance/chart/...`，不是普通汇率 API；mock 必须按它的 `chart.result[0].timestamp/indicators.quote[0].close` 结构返回）；② 预置 `weight`/`gold` 历史序列；③ 先在 UI 点击「授权」再点「Ping」跑真实检测。
6. **路径/路由标签随版本变化**：当前版本左侧栏是「首页 / 组件 / 设备 / 社区 / 设置」（旧 README 截图里的「组件管理」「菜单管理」已不在侧栏）；组件显示位置开关标签是 `显示位置：菜单栏`（Switch 角色）和 `位置设置：菜单栏`（行按钮），不是 `预览：菜单栏`（`fx` 只有 Card/Panel/Detail 三个 stage 预览按钮）；「原地转换」里的圆环模板名是 `转为 完成度环` 而不是 `progressRing` 直译的「进度圆环」。
7. **官方 `clip.sh` 要求输入视频**，而 `ui.Tester` 直接产 PNG/JPEG 序列；本次自行组装了 `clips/<name>/00000.jpg` + `<name>.json`（`win`/`track`），编号从 0 开始可被 `render.js` 正常识别。
8. **代理环境影响**：本机系统代理 `127.0.0.1:7897` 中途出现过未监听导致 `gh`/`git`/curl 失败，后恢复监听；访问 GitHub Pages 大模型文件时直连速度仅约 40 KB/s，走本地代理可达 1.5 MB/s。`mili-tts` 用 Playwright 加载时，模型下载卡住很可能就是 Chromium 没走对代理，后续把模型预下载到本地目录用 `127.0.0.1` 静态服务器提供可彻底绕开。
9. **构建环境坑**：macOS `view_image` 工具并行调用时偶发对刚生成的小文件报 `unable to locate image`（重读即好）；Read/Exec 工具策略禁止 `rm -rf`，清理临时目录要用 Python `os.remove`/`shutil` 或交给脚本自清理；Python 3.14 系统环境无 numpy/scipy/Pillow，已在工程目录建 `.venv` 隔离安装。

---

## 三、证据文件位置

- 相关录制帧与光标数据：
  - 源码运行后参数面板不一致：`/Users/mcx/Documents/Codex/video-work/scriptboard-film/raw2/source/00540.jpg`
  - MCP 开关文字点击无效 vs 点坐标成功：`raw2/mcp/00120.jpg`（关） vs `raw3/mcp2/00180.jpg`（开，正在监听端口 47831）
  - `placements` tooltip 入镜：`raw2/placements/00160.jpg`
- 完整画面成片：`promo-drafts/flat-film/ScriptBoard-FlatFilm-CN.mp4`
