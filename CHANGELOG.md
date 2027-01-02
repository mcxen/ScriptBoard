# Changelog

## 0.3.17-beta.4

### 简体中文

- **首页添加组件入口重做**：桌面端顶栏右侧（编辑布局模式下也常驻）与手机端顶部新增带文字的「添加组件」/「添加」按钮；标签栏旁的 `+` 专用于「新建视图」，移除含义模糊的铅笔图标。在「总览」选择「从组件库添加」时直奔组件搜索与勾选列表，底部左侧保留「新建组件」入口；空状态不再跳转离开首页。
- **统一首页与组件右键菜单**：首页画布右键调整为「刷新 / 编辑布局 → 添加组件 → 视图」；合并 JS、数据表与 `.bar` 卡片菜单为统一实现，五档尺寸收拢为紧凑横向分段行，并将可逆的「从总览移除」与红色的「删除组件」分开分级。同步统一组件目录卡片菜单与共享菜单的勾选模型与文案（「编辑组件」「刷新数据」「创建副本」「还原内置版本」），避免 `.sba` 双重导出项。
- **设置界面精简与桌面悬浮条恢复**：移除设置顶栏重复的离线/明暗开关与版本号，按功能重新分组、对齐缓存容量列并改用整行可点击导航与复制路径图标，Mac OS 9 下隐藏强调色选项；恢复跨平台桌面悬浮状态胶囊条（「桌面悬浮条」开关并入「界面与语言」）。

### English

- **Clearer Add widget flow on Home**: Added a visibly labeled `Add widget` (`Add` on phone) button in the Home toolbar—kept visible during layout editing—while separating the tab-bar `+` button strictly for `New view`. Picking widgets for `Overview` now opens straight to the searchable checklist without view name/icon fields, and empty states open the picker in place instead of navigating away.
- **Unified Home & component context menus**: Reordered the Home canvas menu around refresh/layout actions first, then adding widgets and managing views. Consolidated JS, table, and `.bar` card menus into one builder with a compact 5-size horizontal row, consistent surface checkmarks, and neutral `Remove from Overview` separated from destructive `Delete component`. Aligned directory and shared menu labels (`Edit widget`, `Refresh data`, `Duplicate`, `Restore built-in`) and removed duplicate `.sba` export rows.
- **Streamlined Settings & desktop status capsule**: Removed duplicate quick toggles and version text from the Settings top bar, split groups cleanly, aligned cache byte columns with disabled zero-byte clear buttons, switched source links to clickable chevron rows, added copy-path icon buttons in About, and hid accent swatches under Mac OS 9. Restored the cross-platform desktop floating status bar toggle under `Interface & language`.

### 日本語

- **ホームのウィジェット追加導線を改善**：デスクトップのツールバー（レイアウト編集モード中も表示）とモバイル上部に「ウィジェットを追加」ボタンを追加し、タブ横の `+` を「新規ビュー」専用に分離しました。「概要」の選択モーダルは名前・アイコン設定を省いて一覧を即表示し、空状態からもその場で追加できます。
- **ホームとコンポーネントの右クリックメニューを統一**：キャンバスメニューは更新・レイアウト編集・追加・ビュー操作の順に整理し、JS / テーブル / `.bar` カードメニューを共通実装へ統合。5 段階サイズを横並びセグメントにまとめ、「概要から削除」（通常色）と「コンポーネントを削除」（危険色）を明確に分離しました。一覧メニューの文言と `.sba` 重複エクスポートも整理しました。
- **設定画面の簡素化とフローティングバー復活**：設定トップバーの重複トグルとバージョン表示を削除し、キャッシュ容量列の整列、クリック可能な行、パスコピーアイコン、Mac OS 9 でのアクセント非表示を実施。クロスプラットフォームのフローティングバー設定を「インターフェースと言語」に配置しました。

### Русский

- **Удобное добавление виджетов на главную**: на панели главной страницы (включая режим редактирования макета) и на телефоне появилась кнопка с подписью «Добавить виджет», а `+` рядом с вкладками теперь создаёт только «Новый вид». Для «Обзора» окно выбора открывается сразу со списком виджетов без полей имени и иконки; пустые состояния открывают выбор прямо на месте.
- **Единые контекстные меню**: меню пустого холста сгруппировано по действиям обновления, макета, добавления и видов. Меню карточек JS, таблиц и `.bar` объединены в общую реализацию с компактной строкой из 5 размеров, едиными отметками поверхностей и разделением обратимого «Убрать из обзора» и опасного «Удалить компонент». Выровнены подписи в каталоге и убран дублирующийся экспорт `.sba`.
- **Упрощённые настройки и плавающая панель**: из верхней панели настроек убраны дублирующиеся переключатели и версия, выровнены размеры кэша, ссылки источников данных сделаны кликабельными строками, добавлены кнопки копирования пути и скрыт выбор акцента в Mac OS 9. Восстановлен переключатель плавающей строки состояния для настольных ОС.

## 0.3.17-beta.3

### 简体中文

- **组件编辑器分栏与交互优化**：宽屏「源码」模式新增左侧实时分栏预览（支持收起/展开），并在分栏工具栏中对齐「组件参数」与「数据源与权限」快捷跳转；顶部栏新增组件切换器、`未保存` 状态与「放弃修改」确认弹窗，支持 `Cmd/Ctrl+S` 保存与 `Cmd/Ctrl+Enter` / `Cmd/Ctrl+R` 原地运行预览。
- **配置面板与可视化编辑器整理**：停用组件显示快捷「立即启用」提示并在隔离草稿下保留预览；菜单栏主题切换覆盖 JS `panel`/`menubar`；详情缩放栏在 `100%` 高亮、自适应拉伸模式下禁用缩放按钮；桌面与包信息采用更平铺的键值行布局并折叠「包详情」；可视化编辑器增加 Lucide 图标搜索弹窗、自定义 `#RRGGBB` 色值输入、清单/倒计时/Bento 等卡片显示样式自动展开，以及宽表横向滚动和列删除。
- **列表视觉降噪与缺陷修复**：组件卡片移除重复说明与默认状态彩签，仅保留异常或状态提示；运行草稿后右侧参数与数据源同步刷新；修复分组开关行可访问标签、体重快速录入输入框与测试剪贴板阻塞问题。
- **磁贴卡片、社区版本过滤与性能优化**：优化 Paper & Ink `tileBoard` 布局并按 `minAppVersion` 过滤社区组件；修复 `barui` 文本属性、内置组件排版裁切与天气 `100%` 截断问题，消除 `MatchesSource` SHA-256 额外分配并预分配 `renderText` 属性切片。

### English

- **Component editor split preview & workflow polish**: Wide desktop `Source` mode now shows a collapsible live split preview alongside the editor, with aligned `Parameters` and `Sources & access` jump controls. Added a top-bar component switcher, `Unsaved` status next to `Save`, a `Discard changes` confirmation flow, and `Cmd/Ctrl+S` / `Cmd/Ctrl+Enter` / `Cmd/Ctrl+R` shortcuts.
- **Cleaner inspector & visual editor controls**: Disabled components show a quick `Enable now` banner while still previewing unsaved drafts in isolation. Menu bar theme switching now works for JS `panel`/`menubar` scripts too, detail zoom controls highlight `100%` and disable during stretch mode, and inspector/package details use flatter key-value rows with collapsible package metadata. The visual editor adds a searchable Lucide icon popover, custom `#RRGGBB` color inputs, auto-opened card styling sections, and horizontal scrolling with column removal for wide tables.
- **Calmer card chrome & fixes**: Removed redundant descriptions and default green/rainbow badges on component cards. Running drafts now syncs previewed parameters and data sources into the inspector; also improved accessible labels on switch rows, replaced weight quick-entry steppers with a plain text input, and updated README/website copy.
- **TileBoard layout, community version filtering & performance**: Refined Paper & Ink `tileBoard` layout and filtered community widgets by `minAppVersion`. Fixed `barui` text properties, built-in layout clipping, and weather `100%` truncation; removed SHA-256 allocations in `MatchesSource` and pre-sized `renderText` attributes.

### 日本語

- **コンポーネントエディタの分割プレビューと操作性改善**：ワイド画面のソース編集で折りたたみ可能なライブ分割プレビューに対応し、パラメーター・データソースへのジャンプ操作を整列しました。トップバーにコンポーネント切替、「未保存」表示、「変更を破棄」確認ダイアログ、`Cmd/Ctrl+S` と `Cmd/Ctrl+Enter` / `Cmd/Ctrl+R` ショートカットを追加しました。
- **インスペクターとビジュアルエディタの整理**：無効化されたコンポーネントに「今すぐ有効化」バーを表示し、下書きのプレビューも継続できます。JS `panel`/`menubar` のメニューバーテーマ切替、詳細ズームの `100%` 強調とストレッチ時の無効化、パッケージ詳細の折りたたみ、Lucide アイコン検索ポップオーバー、`#RRGGBB` 色入力、横スクロール可能なテーブル編集と列削除を追加しました。
- **一覧表示の整理と不具合修正**：コンポーネントカードの重複説明と既定状態バッジを削減しました。下書き実行後のパラメーター・データソース同期、スイッチ行のアクセシビリティラベル、体重クイック入力の改善、README と公式サイト文言の更新を行いました。
- **タイルレイアウト・バージョン絞り込み・性能改善**：Paper & Ink の `tileBoard` レイアウトを調整し、コミュニティウィジェットの `minAppVersion` フィルタリングを追加しました。`barui` のテキスト属性や内蔵レイアウトの見切れ、天気 `100%` の切り詰めを修正し、`MatchesSource` の SHA-256 割り当て削減と `renderText` の事前確保を行いました。

### Русский

- **Раздельный предпросмотр и удобство редактора компонентов**: в широком режиме исходного кода добавлен сворачиваемый живой предпросмотр с выровненными кнопками перехода к параметрам и источникам данных. В верхней панели появились переключатель компонентов, индикатор несохранённых изменений, подтверждение сброса и горячие клавиши `Cmd/Ctrl+S`, `Cmd/Ctrl+Enter` и `Cmd/Ctrl+R`.
- **Инспектор и визуальный редактор**: для отключённых компонентов добавлена панель быстрого включения с сохранением изолированного предпросмотра черновика. Переключение темы строки меню теперь доступно и для JS `panel`/`menubar`; масштабирование превью подсвечивает `100%` и отключается в режиме растягивания; детали пакета свёрнуты в раскрывающийся блок. В визуальном редакторе появились поиск иконок Lucide, ввод `#RRGGBB` и горизонтальная прокрутка широких таблиц с удалением столбцов.
- **Спокойное оформление карточек и исправления**: убраны дублирующиеся описания и лишние стандартные бейджи. После запуска черновика параметры и источники данных синхронизируются в инспекторе; улучшены подписи строк переключателей, поле быстрого ввода веса и тексты README/сайта.
- **Плиточная раскладка, фильтрация версий и производительность**: доработана раскладка Paper & Ink `tileBoard` и добавлена фильтрация виджетов сообщества по `minAppVersion`. Исправлены свойства текста `barui`, обрезка встроенных макетов и усечение `100%` в погоде; устранены лишние выделения памяти SHA-256 в `MatchesSource` и добавлено предварительное выделение атрибутов `renderText`.

## 0.3.17-beta.2

### 简体中文

- **晴彩天气风格彩色磁贴卡片与滑块调节**：新增通用 `tiles` 卡片模型与渲染器（大读数 Hero、双列彩色磁贴、实心快捷场景栏、亮度/色温滑块），拖动滑块仅预览、点击应用才单次下发；新增灯具/插座/音箱/雪花等图标。米家智控升级 v2.1.0 采用该视觉，明确区分在线与电源状态并在控制后自动回读。

- **JS 卡片按钮与菜单一键触发控制（一次性动作）**：新增 `fabric:self/<操作>` 与 `command:<命令ID>` 声明式动作，支持 `params` 参数与 `{varKey}` 模板替换。仅在用户点击时异步单次执行，弹 Toast 回执并强制刷新只读数据源；严格校验本组件 `data()` 归属与 `exec` 授权，绝不重放开关机指令。`ctx.features.triggerActions` 供组件做新旧客户端兼容回退。
- **数据详情写操作参数表单**：`data()` 操作支持声明 `inputFields` 自动生成表单，写操作不再只读，可在数据详情页填写一次性参数并点击「执行操作」直接下发并查看结果。
- **通用协议与加密基础能力（不含厂商定制）**：新增沙箱加密原语 `crypto`（SHA-1/256/512、HMAC、RC4-drop1024、随机数、gzip 解压、base64/hex 编码）、本机 0600 权限密钥保护的加密键值存储 `kv`（按组件 ID 隔离）、`meta().sources` 函数式数据源（`{ fetch: "fn", args, ttl }`）与原生矢量二维码 `result.qr`。组件可纯 JS 实现自有鉴权签名、扫码登录与加密接口调用，无需 Python 或外部桥接进程。
- **卡片底部动作按钮防裁切**：修复固定高度卡片中底部 `actions` 按钮被 KV/列表内容挤出卡片边界而看不见或点不到的问题（预留按钮高度并限制紧凑列表行数）。

- **防全卡连带刷新**：单次触发按钮按 `targetDid/propName` 细粒度互斥锁，后台刷新期间不再锁死全部磁贴按钮；写操作后按 `meta().refreshSources` 只定向回读受影响的数据源（`ForceOnly`），其他数据源保持缓存不重拉，新增通用 `set_vars` 批量参数更新与 `optionsFrom` 从数据源生成参数下拉/多选项。

- **菜单与社区预览**：右键菜单在后台刷新期间保持在点击位置。官网支持搜索社区组件、切换深浅色预览和观看演示短片。

### English

- **Interactive tiles** support device controls and scene shortcuts. Preview brightness and color temperature with sliders and press Apply to send the change once.
- **Generic crypto, encrypted KV, function sources & native QR primitives**: added sandbox `crypto` (SHA-1/256/512, HMAC, RC4-drop1024, randomBytes, gunzip, base64/hex), encrypted `kv` storage scoped by script ID with a local mode-0600 key file, `{ fetch, args, ttl }` custom function sources with host caching/TTL, and native vector QR output via `result.qr` (`ctx.features.crypto/secureStorage/customSources/nativeQR`).

- **One-shot trigger buttons & menu actions on JS cards**: `fabric:self/<operation>` and `command:<id>` actions run asynchronously once on user click with templated `params`, show toast feedback, and refresh only read-only sources (never replaying write commands). Includes strict per-component and `exec` permission checks plus `ctx.features.triggerActions` for progressive enhancement.
- **Parameter forms for write operations in Data Detail**: declare `inputFields` on `data()` operations to render an editable form and an explicit run button that passes one-shot input values to `Invoke`.
- **Fix clipped footer card buttons**: card `actions` footer buttons now reserve space inside fixed-height card boxes instead of being pushed off-screen by long KV lists.
- **Menus and community previews** stay anchored during background refreshes. Search community widgets on the website, switch between light and dark previews, and watch the demo.

### 日本語

- **操作できるタイル**：カードから機器を操作できます。明るさや色温度はスライダーで確認し、「適用」を押したときに一度だけ送信します。
- **スクリプトとデータ**：カードやメニューから操作を実行し、関連するデータだけを再取得できます。データ詳細画面に入力フォームを追加しました。関数によるデータ取得、スクリプトごとの暗号化ストレージ、QR コード表示にも対応しました。
- **メニューとコミュニティ**：バックグラウンドの更新中も右クリックメニューの位置を維持します。公式サイトでコンポーネントを検索し、ライトモードとダークモードのプレビューを確認できます。

### Русский

- **Интерактивные плитки** позволяют управлять устройствами из карточки. Яркость и цветовую температуру можно настроить ползунком. Команда отправляется один раз при нажатии кнопки применения.
- **Сценарии и данные** поддерживают разовые действия из карточек и меню, выборочное обновление источников и формы ввода параметров. Добавлены функции загрузки данных, зашифрованное хранилище для каждого сценария и отображение QR-кодов.
- **Меню и компоненты сообщества**. Контекстное меню сохраняет положение при фоновых обновлениях. На сайте можно искать компоненты и просматривать их в светлой и тёмной темах.

## 0.3.17-beta.1

### 简体中文

- **首次体验 Beta** 请从本页下载安装。正式版默认关闭 Beta 更新，手动安装本版后默认开启。可在「设置 → 更新 → 接收 Beta 版更新」切换，关闭后不会降级。
- **统一 SBA 组件** 在「组件 → 新建组件 → 新建 SBA 组件」创建一个模块。卡片、面板和详情页共享数据，可分别定制，也可自动生成摘要。已有 JS 和 `.bar` 组件仍可使用。
- **自适应布局** 通过 `Adaptive` 按可用宽高切换布局。首页刷新时会复用内容和布局未变的卡片。可从 [专注计数示例](https://github.com/mcxen/ScriptBoard/tree/v0.3.17-beta.1/examples/sba/focus) 开始。

### English

- **Try the beta** by installing it from this page. Stable builds default to stable updates. This beta opts in by default. Switch channels in Settings → Updates. Turning off beta updates keeps your installed version.
- **Unified SBA components** share one data source across the card, panel and detail views. Start with automatic summaries or customize each view. Existing JS and `.bar` components remain supported.
- **Adaptive layouts** use `Adaptive` to choose a layout for the available width and height. Home reuses unchanged cards during unrelated updates. See the [focus counter example](https://github.com/mcxen/ScriptBoard/tree/v0.3.17-beta.1/examples/sba/focus).

### 日本語

- **ベータ版を初めて使う場合** は、このページからダウンロードしてインストールしてください。ベータ版の更新は正式版では初期設定でオフ、このベータ版ではオンです。設定の更新欄でオフにしても、現在のバージョンは維持されます。
- **SBA コンポーネントの統合** により、カード、パネル、詳細画面がデータを共有します。自動生成の要約を使うことも、画面ごとに表示を変更することもできます。従来の JS と `.bar` にも対応しています。
- **自動レイアウト** では、`Adaptive` が表示領域の幅と高さに応じてレイアウトを切り替えます。ホームでは変更のないカードを再利用します。[集中カウンターの例](https://github.com/mcxen/ScriptBoard/tree/v0.3.17-beta.1/examples/sba/focus)もご覧ください。

### Русский

- **Чтобы попробовать бета-версию**, установите её с этой страницы. В стабильных версиях бета-обновления по умолчанию выключены, в этой бета-версии включены. В настройках обновлений их можно отключить без отката на предыдущую версию.
- **Единый компонент SBA** использует общие данные для карточки, панели и подробного представления. Можно использовать автоматическую сводку или настроить каждое представление отдельно. Существующие компоненты JS и `.bar` по-прежнему поддерживаются.
- **Адаптивная вёрстка** с `Adaptive` учитывает доступную ширину и высоту. При обновлении главной страницы неизменившиеся карточки используются повторно. См. [пример счётчика](https://github.com/mcxen/ScriptBoard/tree/v0.3.17-beta.1/examples/sba/focus).

## 0.3.16

### 简体中文

- **25 套社区组件 SF 双层柔填定制图标**：重构全部 25 个社区市场组件图标为统一的 24×24 SF Symbols 风格双层柔填 SVG（剪影 + 半透明副层），收拢为 5 组低饱和纸墨家族色（金融 · 赭金 / 网络系统 · 普鲁士蓝 / AI 额度 · 灰靛 / 阅读媒体 · 松烟绿 / 生活时间 · 陶土），同步接入社区卡片、详情侧栏、预览占位与 `/welcome` 引导页，并适配浅色、深色与 Mac OS 9 风格。
- **统一组件创建工作流与模板多语言完善**：整合组件创建入口，清晰分离实时预览与展示位置配置；补齐全部面板模板的多语言本地化与 SBA 兼容性说明，强化通过 MCP 创建 SBA 包及完整社区安装校验。
- **响应式壁纸画廊与精简内置组件**：新增响应式壁纸卡片与完整照片详情视图，保留精选初始内置组件并尊重用户删除记录。

### English

- **25 bespoke SF Duotone squircle icons for Community Market**: Redesign all 25 market widget icons as unified 24×24 hierarchical duotone SVGs organized into 5 calm Paper & Ink color families (Finance, Network/System, Dev/AI Quotas, Reading/Media, Life/Time), applied across community cards, detail headers, empty previews, and `/welcome` with Light, Dark, and Mac OS 9 support.
- **Unified component creation & localized panel templates**: Streamline component creation and separate live previews from placement settings; localize all panel templates and clarify SBA compatibility, plus create SBA packages via MCP with complete community install checks.
- **Responsive wallpaper gallery & curated starter built-ins**: Add responsive wallpaper cards with full photo details, keep a curated starter set of built-ins, and preserve user removals.

### 日本語

- **コミュニティ市場向け 25 種の SF デュオトーンアイコン**：全 25 ウィジェットのアイコンを 24×24 の階層型デュオトーン SVG と 5 つの落ち着いた Paper & Ink カラーファミリーで統一し、カード・詳細画面・プレビュー・`/welcome` に適用（ライト / ダーク / Mac OS 9 対応）。
- **コンポーネント作成フローの統合とテンプレート多言語化**：作成フローを整理しライブプレビューと配置設定を分離。パネルテンプレートの多言語化、SBA 互換性表記の明確化、MCP 経由の SBA パッケージ作成に対応しました。
- **レスポンシブ壁紙ギャラリーと内蔵コンポーネント整理**：レスポンシブな壁紙カードと写真詳細を追加し、厳選された初期内蔵コンポーネントを維持しつつユーザーの削除状態を尊重します。

### Русский

- **25 авторских иконок SF Duotone для каталога сообщества**: все 25 иконок виджетов перерисованы в едином стиле 24×24 duotone SVG и разделены на 5 спокойных цветовых семейств Paper & Ink; обновлены карточки, страницы деталей, заглушки превью и `/welcome` (светлая, тёмная и Mac OS 9 темы).
- **Единое создание компонентов и локализация шаблонов**: объединены сценарии создания, живой предпросмотр отделён от настроек размещения; локализованы все шаблоны панелей, уточнена совместимость с SBA, добавлено создание SBA-пакетов через MCP.
- **Адаптивная галерея обоев и подборка встроенных компонентов**: добавлены адаптивные карточки обоев с подробным просмотром фото и сохранение удаления встроенных компонентов пользователем.
## 0.3.15

### 简体中文

- **全新首次启动引导页（`/welcome`）与品牌强调色**：新用户首次启动可依次完成主题强调色（普鲁士蓝、深靛蓝、松石绿、琥珀棕、陶土红、纯墨黑，支持即时预览并在设置页同步调整）、社区精选组件（加载时与弱网/离线均可随时跳过）以及外观风格（Paper & Ink / Mac OS 9、浅色/深色/跟随系统）三步引导；老版本升级自动跳过，设置页保留「打开欢迎引导」入口。
- **「想要更多组件吗？」AI Agent 引导与 MCP 交互增强**：社区与组件页面右上角新增 `?` 帮助按钮，集成 Claude Code、Cursor、Codex、Gemini、Antigravity、Windsurf、Copilot 及国产 WorkBuddy、千问办公、豆包工作等矢量品牌图标，支持场景化提示词切换与一键开启 MCP 并复制配置。MCP 服务端新增 `prompts/list`、`prompts/get` 与 `bar_design_brief` 工具，支持 AI Agent 在开发前先与用户确认意图、数据源、展示窗口及界面形态。
- **单色 Bento 品牌视觉体系与社区 SBA v1 支持**：统一客户端品牌标识、菜单栏图标、`sb-status` 图标（v1.1.1）与四格旋转缩放 Bento 加载动画；社区市场同步支持 SBA v1 清单及 `component.ir.json` 元数据。

### English

- **First-run onboarding (`/welcome`) & accent color palettes**: New non-offline launches guide users through 3 steps—6 Paper & Ink accent colors (also selectable in Settings), curated community widgets (skippable anytime during loading or offline), and appearance/style (Paper & Ink / Mac OS 9, system/light/dark). Existing stores auto-skip onboarding, and Settings keeps an entry to reopen it.
- **"Want more widgets?" AI Agent guide & interactive MCP prompts**: Add a `?` help button in the top-right bar of Community and Components featuring vector logos for Claude Code, Cursor, Codex, Gemini, Antigravity, Windsurf, Copilot, WorkBuddy, Qwen Work, and Doubao Work, preset prompt modes, and one-click MCP enable + copy. Upgrade `mcpsvc` with `prompts/list`, `prompts/get`, and `bar_design_brief` so agents clarify intent, data source, target windows, and UI mode before coding.
- **Monochrome Bento brand system & Market SBA v1 support**: Unify the Monochrome Bento logo, tray mark, `sb-status` icon (v1.1.1), and animated Bento loader; support SBA v1 manifest and `component.ir.json` metadata in the Community Market client.

### 日本語

- **初回ウェルカムガイド（`/welcome`）とアクセントカラー**：新規起動時に 6 色のアクセントカラー（設定画面でも変更可能）、おすすめコミュニティウィジェット（読み込み中・オフラインでもいつでもスキップ可能）、外観スタイル（Paper & Ink / Mac OS 9・ライト/ダーク）の 3 ステップ案内を表示します。既存環境では自動スキップされ、設定から再表示できます。
- **「もっとウィジェットが必要ですか？」AI Agent ガイドと MCP 強化**：コミュニティ・コンポーネント画面右上に `?` ボタンを追加し、Claude Code・Cursor・Codex・Gemini・Antigravity・Windsurf・Copilot・WorkBuddy・Qwen Work・Doubao Work のロゴ、プロンプト切替、ワンクリック MCP 有効化・コピーを実装。MCP サーバーに `prompts/list`・`prompts/get`・`bar_design_brief` を追加しました。
- **モノクロ Bento ブランド体系と SBA v1 対応**：アプリアイコン、メニューバーアイコン、`sb-status`（v1.1.1）、回転・伸縮 Bento ローダーを統一し、コミュニティ市場の SBA v1 マニフェストおよび `component.ir.json` メタデータに対応しました。

### Русский

- **Приветственный мастер (`/welcome`) и акцентные цвета**: при первом запуске доступны 3 шага — выбор из 6 акцентных цветов (также в настройках), установка популярных виджетов (пропуск доступен в любой момент и в офлайне) и выбор стиля/темы (Paper & Ink / Mac OS 9, светлая/тёмная). Существующие установки пропускают мастер автоматически.
- **Гид «Нужно больше виджетов?» с AI Agent и улучшения MCP**: добавлена кнопка `?` в правом верхнем углу разделов «Сообщество» и «Компоненты» с логотипами Claude Code, Cursor, Codex, Gemini, Antigravity, Windsurf, Copilot, WorkBuddy, Qwen Work и Doubao Work, готовыми промптами и включением MCP в один клик. В MCP добавлены `prompts/list`, `prompts/get` и `bar_design_brief`.
- **Монохромная бренд-система Bento и поддержка SBA v1**: единый логотип Bento, иконка строки меню, `sb-status` (v1.1.1) и анимированный загрузчик Bento; добавлена поддержка манифеста SBA v1 и `component.ir.json` в клиенте маркета.

## 0.3.14

### 简体中文

- **严格按 SBA 声明展示窗口裁剪能力**：严格校验 `.sba` 包声明的 `presentation.windows`，未适配详情页的组件不再强行打开独立详情页或放大面板；详情工作台展示 SBA 适配器、版本、绑定关系与 SQLite 占用，并补齐桌面悬浮窗控制（浮动面板/穿透/位置重置）、一键回退上一版及内置组件还原。
- **组件管理交互、详情去重与右键菜单全面优化**：精简组件详情页重复入口（仅保留顶栏单一详情按钮），移除冗余底部操作；组件目录新增搜索一键清除、空筛选重置、分组全部展开/收起及空白处右键菜单；统一卡片快捷与右键菜单图标、勾选语义和精简结构，并修复桌面悬浮窗右键刷新 `.bar`/SBA 组件及移除残留侧栏文案。
- **精简与升级内置组件，清除悬浮条/侧栏死代码**：移除默认演示脚本（`weight`、旧 `weather`、`goldk`）并自动清理未修改的旧版记录与空表；升级 `sb-weather`（v1.1.0）、`sb-ping`（v1.3.0）、`sb-status`（v1.1.0）和四语 `cal`（v1.1.0），自动升级时同步刷新 SBA 包定义；彻底移除已废弃的桌面悬浮条与侧边停靠栏代码。

### English

- **Enforce SBA-declared display windows**: Respect `presentation.windows` strictly across detail stages, tray menus, and `/full/{id}` routes instead of forcing unadapted detail panels; show SBA package metadata, desktop window controls (panel mode, click-through, position reset), one-click version rollback, and built-in restore.
- **Component Manager, Detail deduplication & context menu polish**: Remove duplicate detail/manage buttons inside `/edit/{id}` (keeping one unified detail action in the top bar); add one-click search clear, empty-filter reset, expand/collapse-all groups, and directory canvas context menu; unify component card context menus with consistent icons, checkmark semantics, and streamlined actions, and fix desktop widget right-click refresh for `.bar`/SBA components.
- **Built-in cleanup, upgrades & dead code removal**: Remove default demo built-ins (`weight`, legacy `weather`, `goldk`) with edit-preserving startup cleanup; upgrade `sb-weather` (v1.1.0), `sb-ping` (v1.3.0), `sb-status` (v1.1.0), and 4-language `cal` (v1.1.0) with automatic SBA repack on upgrade; remove dead floating bar and sidebar dock UI/runtime code.

### 日本語

- **SBA 宣言ウィンドウの厳密な適用**：`presentation.windows` に基づき未対応の詳細画面を強制表示しないようにし、詳細画面では SBA パッケージ情報、デスクトップウィンドウ設定（パネルモード・クリック透過・位置リセット）、ワンクリックのロールバック、内蔵コンポーネント復元をサポートしました。
- **コンポーネント管理・詳細画面・コンテキストメニューの改善**：`/edit/{id}` 内の重複した詳細・管理ボタンを整理してトップバーの単一ボタンへ統一し、検索クリア・フィルタリセット・一括展開/折りたたみ・ディレクトリ空白部右クリックメニューを追加。カード右クリックメニューのアイコンとチェック表記を統一し、デスクトップウィジェットの `.bar`/SBA 更新不具合も修正しました。
- **内蔵コンポーネントの整理・更新と不要コード削除**：サンプル用内蔵スクリプト（`weight`・旧 `weather`・`goldk`）を整理して未編集分を自動削除し、`sb-weather`（v1.1.0）・`sb-ping`（v1.3.0）・`sb-status`（v1.1.0）・`cal`（v1.1.0）を更新。廃止済みのフローティングバーとサイドドックの死コードを削除しました。

### Русский

- **Строгое соблюдение окон, объявленных в SBA**: `presentation.windows` теперь строго управляет отображением страниц деталей, меню строки состояния и `/full/{id}`; добавлены сведения о пакете SBA, настройки виджета рабочего стола (режим панели, сквозной клик, сброс позиции), откат версии в один клик и восстановление встроенных компонентов.
- **Оптимизация управления компонентами, удаления дублей и контекстных меню**: убраны дублирующие кнопки деталей и управления на `/edit/{id}`; в каталоге добавлены быстрая очистка поиска, сброс фильтра, сворачивание/разворачивание всех групп и меню пустой области; унифицированы иконки и флажки контекстных меню, а также исправлено обновление `.bar`/SBA с рабочего стола.
- **Очистка и обновление встроенных компонентов, удаление мёртвого кода**: удалены демонстрационные встроенные скрипты (`weight`, старый `weather`, `goldk`) с сохранением пользовательских правок; обновлены `sb-weather` (v1.1.0), `sb-ping` (v1.3.0), `sb-status` (v1.1.0) и `cal` (v1.1.0); полностью удалён устаревший код плавающей панели и боковых доков.

## 0.3.13

### 简体中文

- 精简组件工作台，使用组件名称作标题，移除重复说明和空白参数卡片，并将常用预览与设置操作收在一行。
- 详情预览按组件窗口尺寸等比缩放，可放大、缩小、滚动查看或按可用宽度重新排版。预览与设置之间可拖动调整比例，双击恢复默认。
- 新增 ScriptBoard 运行状态内置 SBA 组件，汇总进程、内存和服务健康信息，并提供可视化面板。

### English

- Simplified the component editor with the component name as its title, removed repeated helper text and empty parameter cards, and grouped preview and settings controls.
- Detail previews now fit the component’s preferred window size, with zoom, scrolling, and reflow to the available width. Drag the divider to resize the preview and double-click to reset it.
- Added a built-in ScriptBoard health SBA component that summarizes process, memory, and service status in a visual panel.

### 日本語

- コンポーネント名を画面タイトルにし、重複した説明や空のパラメータカードを整理しました。プレビューと設定の操作もまとめました。
- 詳細プレビューをコンポーネントの推奨ウィンドウサイズに合わせて表示します。拡大・縮小、スクロール、表示幅に合わせた再配置に対応し、仕切りをドラッグして幅を調整、ダブルクリックで初期幅に戻せます。
- プロセス、メモリ、サービスの状態をまとめて視覚的に表示する ScriptBoard 内蔵ヘルス SBA コンポーネントを追加しました。

### Русский

- Упрощена рабочая область компонентов: заголовком стало имя компонента, повторяющиеся подсказки и пустые карточки параметров удалены, а управление предпросмотром и настройками сгруппировано.
- Предпросмотр подробностей подстраивается под рекомендуемый размер окна компонента. Доступны масштабирование, прокрутка и перестроение по ширине области. Перетащите разделитель, чтобы изменить ширину, и дважды щёлкните, чтобы вернуть исходную.
- Добавлен встроенный компонент SBA для наглядного контроля процессов, памяти и состояния служб ScriptBoard.

## 0.3.12

### 简体中文

- 新增 SBA 组件包及窗口配置，优化组件工作台和社区预览。重做内置节律的饮水、站立面板和统计详情，支持深浅色及窄屏，并保留已有记录和用户修改的组件。
- 修复拖动窗口跨越宽窄布局时，社区市场反复解码整份目录预览图造成的卡顿。现在只加载可见及即将进入视野的缩略图，同一张图的请求会合并；完成时只更新对应卡片，离开页面后不再接收旧结果。保留原有清晰度和缓存上限。
- 恢复普通脚本组件在工作台中的调试日志和错误详情。Cookie 会话信息仍需主动展开后查看。

### English

- Added SBA component packages and window configuration, with improved component workspace and community previews. Redesigned the built-in Rhythm panel and statistics for light, dark, and narrow layouts while preserving existing records and user-edited components.
- Fixed community-marketplace stalls when a window resize switches between the narrow and wide layouts. Only thumbnails in or near the viewport are loaded. Requests share pending work, completions update their own card, and leaving the page discards stale results. Thumbnail resolution and cache limits are unchanged.
- Restored debug logs and error details for regular script components in the workspace. Cookie session details remain behind an explicit action.

### 日本語

- SBA コンポーネントパッケージとウィンドウ設定を追加し、ワークスペースとコミュニティのプレビューを改善しました。内蔵「節律」の記録パネルと統計画面を明暗表示と狭い画面に合わせて刷新し、既存の記録とユーザーの変更を保持します。
- ウインドウの幅を変えて表示レイアウトが切り替わる際に、コミュニティマーケットが全サムネイルを再デコードして動作が重くなる問題を修正しました。表示中とその周辺の画像だけを読み込み、同じ画像の要求はまとめます。完了時は対象カードのみを更新し、ページを離れた後の結果は破棄します。画質とキャッシュ上限は変更していません。
- 通常のスクリプトコンポーネントで、ワークスペースのデバッグログとエラー詳細を再び表示します。Cookie セッションの詳細は、明示的に開いた後に表示されます。

### Русский

- Добавлены пакеты компонентов SBA и настройки окон, улучшены рабочая область и предпросмотр сообщества. Обновлены панель и статистика встроенного компонента Rhythm для светлой и тёмной тем и узких экранов. Существующие записи и изменения пользователя сохраняются.
- Исправлены зависания каталога сообщества при переключении между узкой и широкой раскладками во время изменения размера окна. Теперь загружаются только миниатюры в области просмотра и рядом с ней. Повторные запросы объединяются; результат обновляет только нужную карточку и отбрасывается после ухода со страницы. Разрешение миниатюр и лимиты кеша прежние.
- В рабочую область возвращены журналы отладки и сведения об ошибках обычных скриптовых компонентов. Данные Cookie-сеанса по-прежнему отображаются только после явного открытия.

## 0.3.11

### 简体中文

- **核心内存与启动性能大幅优化**：统一引入按字节限额的 LRU 位图与社区预览缩放解码（桌面 280px / 移动 220px）及离页自动释放；社区快照改为按需流式读取，图标目录重构为零指针紧凑哈希表，Mac OS 9 的 6.8 MB 像素字体改为按需注册；补充 JS 模块编译缓存、Data Fabric 快速词法预判、Store 零分配版本号与启动/最小化托盘后的内存回收及 GC 调优。实测社区页堆内存由 ~50 MB 降至 ~21 MB，最小化托盘后约 16 MB（后台 goroutine 由 11 降至 3）。
- **统一组件调度器与 `.bar` 暖池休眠**：将原先 5 条独立后台轮询循环合并为单一 `componentScheduler`（单 goroutine + 单可复用定时器）；新增共享 `.bar` JS VM 暖池（桌面上限 4、移动上限 2），超出上限的组件以轻量快照保活休眠并支持点击透明唤醒重映射动作。
- **Android 兼容性与滚动修复**：修复内嵌滚动劫持、SAF 导出、平台权限守卫、紧凑菜单刷新隔离及预览焦点与布局抖动；修复无 `<command>` 权限的旧版 `shell` 标签误判阻塞问题。
- **Linux 字体预览（可选）**：支持通过 `SCRIPTBOARD_LINUX_FONT=board-sans` 启用内置无衬线拉丁字形预览并保留按语言回退的系统汉字渲染。
- **Detail 悬浮菜单**：详情内容区右上角新增可选悬浮工具栏、下拉菜单和独立详情卡，不挤压正文；支持主题一致的 Lucide 图标、键盘操作与 Esc 逐层关闭、焦点恢复和窄屏滚动。打开、关闭及菜单到详情卡的动画遵循系统减少动态效果设置。
- **加载布局优化**：Split 的骨架与实际页面共用折叠阈值和侧栏宽度；CollectionView 网格骨架继承列数、媒体比例和间距，列表继承密度与缩略图尺寸，彩色卡片继承列数。补齐 18 种骨架文档并保留现有 API。
- **社区浏览**：纳入 main 上已有的紧凑桌面筛选、Paper & Ink 卡片样式及安装位置引导。

### English

- **Major memory and startup performance optimizations**: Switched card/community previews to downscaled decoding with byte-budgeted LRU caches (280px desktop / 220px mobile) and automatic release on route leave; made the embedded community snapshot lazy/streaming, rebuilt the Kubai icon catalog as a zero-pointer compact hash table, and loaded the 6.8 MB Mac OS 9 pixel font lazily on demand. Added shared JS module compile caches, fast lexical Data Fabric pre-checks, zero-alloc store revisions, post-startup/tray-hide memory trimming, and Go GC tuning. Measured community-page heap dropped from ~50 MB to ~21 MB and tray-idle heap to ~16 MB (background goroutines reduced from 11 to 3).
- **Unified component scheduler and `.bar` warm-VM pool**: Consolidated 5 independent polling loops into a single `componentScheduler` (1 goroutine, 1 reusable timer). Added a shared `.bar` JS VM warm pool (cap 4 desktop / 2 mobile) that hibernates older widgets with compact snapshots and transparently wakes/remaps actions on click.
- **Android compatibility and scroll fixes**: Resolved scroll hijacking, SAF exports, platform capability guards, compact menu refresh isolation, and preview/layout jank; ignored stale legacy `shell` labels when verified `.bar` sources declare no command permissions.
- **Linux opt-in font preview**: Added `SCRIPTBOARD_LINUX_FONT=board-sans` preview support with locale-aware system Han fallback.
- **Detail floating menu**: Added an optional upper-right floating toolbar, dropdown and independent inspector card that overlays rather than displaces content. Unified Lucide icons, keyboard interaction, layered Esc dismissal, focus restoration and narrow-screen scrolling; transitions respect Reduce Motion.
- **Loading layout alignment**: Split skeletons share the live layout's breakpoint and sidebar width. CollectionView placeholders inherit grid columns, media proportions and spacing, list density and thumbnail dimensions, and color-card column counts. Documented all 18 skeleton variants while preserving the existing API.
- **Community browsing**: Includes the compact desktop filters, Paper & Ink card styling and installation placement guidance already on main.

### 日本語

- **メモリ消費量と起動性能の大幅改善**: コミュニティプレビューを縮小デコード（デスクトップ 280px / モバイル 220px）とバイト制限 LRU キャッシュに変更し、画面離脱時に自動解放。埋め込みスナップショットの遅延読み込み、ゼロポインタのアイコンカタログ化、6.8 MB の Mac OS 9 ピクセルフォントのオンデマンド登録を実装。さらに JS モジュールキャッシュ、Data Fabric の高速判定、Store のゼロアロケーション更新番号、トレイ最小化時のメモリ解放と GC 調整を追加し、コミュニティ画面のヒープを約 50 MB → 約 21 MB、待機時を約 16 MB に削減（バックグラウンド goroutine は 11 → 3）。
- **統合スケジューラーと `.bar` ウォームプール**: 5 本の独立ポーリングループを単一 goroutine・単一再利用タイマーの `componentScheduler` に統合。`.bar` JS VM のウォームプール（デスクトップ最大 4 / モバイル最大 2）を導入し、休眠中は軽量スナップショットを保持しつつ操作時に透過的に復帰。
- **Android 互換性とスクロール修正**: スクロール競合、SAF エクスポート、プラットフォーム権限制御、コンパクトメニュー更新分離、プレビュー焦点とレイアウト揺れを修正。コマンド権限のない旧式 `shell` ラベルによる誤ブロックも解消。
- **Linux オプションフォントプレビュー**: `SCRIPTBOARD_LINUX_FONT=board-sans` によるオプトイン表示と、ロケールに応じたシステム漢字フォールバックに対応。
- **Detail フローティングメニュー**: 本文を押しのけない右上のオプションツールバー、ドロップダウン、独立した詳細カードを追加。Lucide アイコン、キーボード操作、Esc による段階的な閉じ方、フォーカス復元、狭い画面でのスクロールに対応。アニメーションは視差効果を減らす設定に従う。
- **読み込みレイアウトの改善**: Split のスケルトンと実際の画面で折りたたみ幅とサイドバー幅を共通化。CollectionView の骨格にグリッドの列数・画像比率・間隔、リスト密度・サムネイル寸法、カラーカードの列数を反映。既存 API を維持したまま 18 種の骨格を文書化。
- **コミュニティ閲覧**: main のコンパクトなデスクトップフィルター、Paper & Ink カードスタイル、インストール先の案内を収録。

### Русский

- **Значительная оптимизация памяти и запуска**: Превью сообщества переведены на уменьшенное декодирование (280px на десктопе / 220px на мобильных) с LRU-кэшем по объёму байт и автоосвобождением при уходе со страницы; встроенный снимок каталога читается лениво, каталог иконок переписан в компактную хэш-таблицу без указателей, а пиксельный шрифт Mac OS 9 (6,8 МБ) загружается по требованию. Добавлены кэш компиляции JS-модулей, быстрая проверка Data Fabric, ревизии хранилища без аллокаций, очистка памяти при сворачивании в трей и настройка GC. Куча страницы сообщества снижена с ~50 МБ до ~21 МБ, в простое в трее — до ~16 МБ (фоновых goroutine: 11 → 3).
- **Единый планировщик компонентов и пул `.bar`**: 5 независимых циклов опроса объединены в один `componentScheduler` (1 goroutine и 1 переиспользуемый таймер). Добавлен общий пул прогретых JS VM для `.bar` (лимит 4 на десктопе / 2 на мобильных) с усыплением по лёгким снимкам и прозрачным пробуждением при нажатии.
- **Совместимость Android и прокрутка**: Исправлены перехват прокрутки, экспорт SAF, проверки платформенных возможностей, изоляция компактного меню и рывки превью/макета; устаревшие метки `shell` больше не блокируют виджеты без прав команд.
- **Предпросмотр шрифта Linux (опционально)**: Поддержка `SCRIPTBOARD_LINUX_FONT=board-sans` с системным откатом для иероглифов по локали.
- **Плавающее меню Detail**: Добавлены необязательная панель инструментов в правом верхнем углу, выпадающее меню и отдельная карточка сведений поверх содержимого. Единые значки Lucide, клавиатурное управление, поэтапное закрытие через Esc, восстановление фокуса и прокрутка на узких экранах; анимация учитывает настройку уменьшения движения.
- **Согласованные каркасы загрузки**: Split использует общие с реальным макетом порог сворачивания и ширину боковой панели. Заглушки CollectionView наследуют число столбцов, пропорции медиа и интервалы сетки, плотность списка, размер миниатюр и число столбцов цветных карточек. Документированы все 18 вариантов с сохранением существующего API.
- **Просмотр сообщества**: Включены компактные фильтры для десктопа, оформление карточек Paper & Ink и подсказки о месте установки из main.

## 0.3.10

### 简体中文

- **社区页并发安全与稳定性**：修复社区市场实时预览在后台 worker 线程操作 UI 构建栈导致的偶发崩溃与数据竞争，预览统一在主线程串行执行且网络预载放在锁外；图表渲染改为响应式 `ui.Watch` 同步，消除渲染期写入 signal 告警。`-race` 下社区预览全包测试与带 24 个已装社区插件的桌面进程实测 0 条 DATA RACE。
- **首页与卡片视觉细节**：修复步进器数值被 `+`/`-` 按钮裁切、天气卡片误导性大百分比涨跌角标（增加 `layout.delta` 开关）、日历农历小字行距挤压、常驻「详情」按钮遮挡正文标题；组件管理中已最新的社区卡片不再重复显示两个「社区」标签。
- **内置脚本真实性与四语契约**：修复金价 K 线字符串 `period` 导致整卡反序列化失败、BTC 字符串 `range` 使实时模式失效、IP 看板分组分类英文残留与字符串 `group` 失效，以及内置 Ping 解析不到延迟时误报「不可达」（改为中性警告态）；修复 Token 用量卡 `lines` 类型错误与多语言混串，汇率与天气移除断网伪造曲线（改为诚实报错与缓存提示，补全曲线前导值回填），金价在周大福仅有金条价时提供兜底展示，AQI 低值缺测时按 PM2.5/PM10 折算等级避免污染误报「优」，世界时钟改用真实 IANA 夏令时偏移，体重周涨跌按时间窗口取基线；老用户内置脚本按历史指纹自动升级。
- **MCP 与组件创作体验**：`bar_run`/`bar_preview`/`bar_detail_preview` 支持 `ja`/`ru` 四语透传；修复预览与托盘图标校验缺少 Lucide 回退导致图标丢失或未知图标假通过的问题；托盘菜单兼容 `action`/`onClick` 回调；`bar_detail_validate strict` 不再因信息性 `detail_fallback` 阻塞；`script_run` 新增 `metrics`、`settings`、`now`、`netprobe` 入参；引擎与组件注册表正式支持 `area` 面积图。
- **镜像入口与多语言界面**：社区化妆镜（含 `<camera-preview>` 权限且根 id 为 `sb-mirror` 的演进版本）在显式授权摄像头后支持原生相机浮层；补齐日语/俄语界面词条与设置侧栏短标签（避免日语「データゲートウェイ」截断省略号），桌面完成中/英/日/俄、浅色/深色、Mac OS 9 风格及全部主页面与设置子页实测。
- **社区市场 24 插件多轮联合优化**：与 ScriptBoard-Market 协作完成 41 个组件（17 内置 + 24 社区）的功能契约、视觉响应式与性能安全多轮遍历优化，修复假数据兜底、菜单点击类型、时区夏令时、窄宽截断与详情空态等问题，并逐轮升级组件版本与市场索引。

### English

- **Community page concurrency and stability**: Fixed intermittent crashes and data races caused by background workers mutating the global UI build stack during live community previews; previews now serialize on the main thread with network image preloading outside the lock. Charts sync via `ui.Watch` to eliminate render-time signal write warnings. Race-detector package tests and a desktop session with 24 installed community widgets recorded zero data races.
- **Home and card visual polish**: Fixed stepper values clipped by `+`/`-` controls, misleading weather change badges (added `layout.delta`), cramped lunar calendar subtext, and pinned "Details" buttons overlapping card titles; up-to-date community cards no longer show duplicate "Community" chips in Component Management.
- **Honest fallback and i18n for built-in widgets**: Coerced string `period`/`range`/`group` dims (preventing a K-line render crash, BTC live-view regression, and IP group filter miss), localized IP dashboard category labels, and made `sb-ping` show a neutral warning instead of "Unreachable" when RTT cannot be parsed. Fixed Token usage `lines` contract and mixed-locale strings; removed fabricated offline curves for FX and weather in favor of explicit errors and cache status; added fallback rows when Chow Tai Fook only reports bar gold; derived reference AQI levels from PM2.5/PM10 when primary AQI is missing; used real IANA DST offsets for world clocks; anchored weekly weight deltas to the 7-day window; legacy installs auto-upgrade via historical source fingerprints.
- **MCP and widget authoring**: `bar_run`/`bar_preview`/`bar_detail_preview` honor `ja` and `ru`; fixed missing Lucide icon lookup in previews and tray icon validation (unknown icons now fail validation instead of silently passing); tray menus accept `action` as well as `onClick`; `bar_detail_validate strict` ignores informational `detail_fallback`; `script_run` accepts `metrics`, `settings`, `now`, and `netprobe`; registered the `area` chart type.
- **Mirror entry and localized UI**: Community makeup-mirror versions declaring `<camera-preview>` with root `sb-mirror` can use the native camera flyout once camera permission is granted; added Japanese/Russian translations and shortened the Japanese gateway sidebar tab so it no longer truncates. Verified Chinese/English/Japanese/Russian, light/dark, and Mac OS 9 styles across main pages and all settings tabs.
- **Market-wide optimization**: Partnered with ScriptBoard-Market on multi-round contract, visual responsiveness, performance, and security passes across all 41 widgets (17 built-in + 24 market), fixing fake offline fallbacks, menubar click modes, DST math, narrow-width truncation, and empty detail states, with bumped versions and a rebuilt market index.

### 日本語

- **コミュニティページの並行処理安全**: ライブプレビュー時にバックグラウンドスレッドが UI 構築スタックを操作して発生するクラッシュと競合状態を修正。プレビューをメインスレッドで直列化し、画像プリロードをロック外へ移動。チャートは `ui.Watch` で同期し、レンダー中の signal 書き込み警告を解消。`-race` 単体テストと 24 個の市場コンポーネントを入れた実機テストで DATA RACE 0 件を確認。
- **ホームカードの見た目改善**: ステッパー数値の `+`/`-` による欠け、天気カードの誤解を招く変動バッジ（`layout.delta` 追加）、旧暦小文字の行間圧迫、「詳細」ボタンとタイトルの重なりを修正。最新状態のコミュニティカードで「コミュニティ」チップが二重表示されないように改善。
- **内蔵ウィジェットの信頼性と多言語化**: Token 使用量の `lines` 型不一致を修正し、為替・天気のオフライン偽データ曲線を撤廃（エラーとキャッシュ状態を明示）。周大福で金条のみ値段がある場合のフォールバック、PM2.5/PM10 からの参考 AQI 推定、世界時計の IANA 夏時間オフセット、体重の週間変化の基準点補正を実施。既存利用者の内蔵スクリプトもフィンガープリント照合で自動更新。
- **MCP と開発者体験**: `bar_run`/`bar_preview`/`bar_detail_preview` が日本語・ロシア語に対応。プレビューとトレイアイコンの Lucide 解決を修正し、未知アイコンを検証エラーに変更。トレイメニューの `action`/`onClick` 両対応、`strict` 検証での情報用 `detail_fallback` 除外、`script_run` への `metrics`/`settings`/`now` 追加、`area` グラフ登録を行った。
- **ミラー入口と UI 多言語**: `<camera-preview>` 権限を明示した `sb-mirror` 系コミュニティ版ミラーもカメラ許可後にネイティブ浮動パネルを利用可能に。日本語・ロシア語の翻訳漏れを補い、設定サイドバーの日本語「ゲートウェイ」表記が省略されないよう修正。中・英・日・露、ライト/ダーク、Mac OS 9 スタイルの実機検証を完了。
- **市場 24 コンポーネントの多段階最適化**: ScriptBoard-Market と連携し、全 41 コンポーネント（内蔵 17＋市場 24）の契約・視覚・性能・セキュリティ検証を複数ラウンド実施。偽フォールバック、メニュー種別、夏時間計算、狭幅での文字欠け、空の詳細表示を修正し、バージョンと市場インデックスを更新。

### Русский

- **Безопасность многопоточности в «Сообществе»**: Устранены сбои и состояния гонки из-за изменения общего стека построения UI фоновыми потоками при живом предпросмотре. Предпросмотр выполняется последовательно в главном потоке, предзагрузка изображений вынесена за пределы блокировки. Графики синхронизируются через `ui.Watch`, устраняя предупреждения записи в signal во время рендера. Тесты с `-race` и сессия с 24 установленными виджетами прошли с 0 отчётов DATA RACE.
- **Внешний вид карточек**: Исправлено обрезание значений степперов кнопками `+`/`-`, вводящий в заблуждение бейдж изменения погоды (добавлен `layout.delta`), сжатые подписи лунного календаря и наложение кнопки «Подробнее» на заголовки. У актуальных карточек сообщества больше не дублируется чип «Сообщество».
- **Достоверные данные и локализация встроенных скриптов**: Исправлен тип `lines` в карточке квот и смешение языков; удалены фиктивные офлайн-графики валют и погоды (честные ошибки и кэш-статус); добавлен резервный показ слитков Chow Tai Fook, расчёт справочного AQI по PM2.5/PM10 при отсутствии основного индекса, точные смещения IANA DST для мировых часов и недельная база веса по окну в 7 дней. Старые встроенные скрипты обновляются по отпечаткам версий.
- **MCP и создание компонентов**: `bar_run`/`bar_preview`/`bar_detail_preview` поддерживают `ja` и `ru`; исправлен поиск иконок Lucide в превью и проверке иконок трея (неизвестные иконки теперь дают ошибку проверки); меню трея принимает и `action`, и `onClick`; `strict` в `bar_detail_validate` не блокируется на информационном `detail_fallback`; в `script_run` добавлены `metrics`, `settings`, `now`; зарегистрирован тип графика `area`.
- **Зеркало и многоязычный интерфейс**: Обновлённые версии зеркала из сообщества с правом `<camera-preview>` и корнем `sb-mirror` используют нативную камеру после разрешения доступа. Дополнены японский и русский переводы, короткая вкладка шлюза на японском больше не обрезается. Проверены китайский, английский, японский и русский языки, светлая/тёмная темы и стиль Mac OS 9.
- **Многоэтапная доработка 24 виджетов маркета**: Совместно с ScriptBoard-Market проведено несколько раундов проверки контрактов, визуала и адаптивности, производительности и безопасности для всех 41 компонента (17 встроенных и 24 из маркета), исправлены ложные офлайн-данные, режимы меню, расчёт летнего времени, обрезание текста и пустые состояния деталей, обновлены версии и индекс маркета.

## 0.3.9

本版本包含 `0.3.8` 的全部改动（此前 `0.3.8` 标签因更新日志缺少四语小节未能发布安装包）。

### 简体中文

- **社区组件底层能力抽象**：`.js` 卡片的 `meta(ctx)` 与 `render(ctx)` 统一注入 `ctx.t(zh, en)` 与 `ctx.format`；`.bar` 新增实时 `$metrix.lang` / `$metrix.t`、`storage.getJSON/setJSON`、`fetchJSON` 和按 key 隔离的 SWR `$metrix.resource`，减少组件手写请求、缓存与多语言样板。
- **IANA 时区与夏令时支持**：新增 `ctx.zonedTime` / `$metrix.zonedTime` 与 `format.inZone`，由宿主 Go `time.LoadLocation`（内嵌时区数据库）解析真实时区，自动处理夏令时。
- **布局与交互预览修复**：`Row`/`Column`/`Box` 等兼容 `justifyContent` 与 `space-around` / `space-evenly` 对齐；修复 MCP 预览/运行 steps 的乐观锁冲突与后台 Promise 排空，支持对异步点击行为做真实预览测试。
- **桌面与图库体验**：统一组件发现与预览链路，新增卡片动效与自适应图片画廊（`image_deck`），修复 Lucide 图标缺失回退、凭证编辑弹窗固定底栏与视觉克制问题。
- **酷安与社区组件生态**：酷安阅读器修复 Token 盐、列表参数、登录地址与 Cookie 冲突，新增回复降级、楼中楼与风控冷却；6 个非酷安社区组件首批迁移到新宿主抽象。

### English

- **Shared host helpers for community widgets**: `.js` card `meta(ctx)` and `render(ctx)` now receive `ctx.t(zh, en)` and `ctx.format`; `.bar` gains live `$metrix.lang` / `$metrix.t`, `storage.getJSON/setJSON`, `fetchJSON`, and per-key isolated SWR `$metrix.resource` controllers.
- **IANA time zones and DST**: Added `ctx.zonedTime` / `$metrix.zonedTime` and `format.inZone`, resolved by the host's Go `time.LoadLocation` with an embedded tz database for exact daylight-saving handling.
- **Layout & preview ergonomics**: `justifyContent` and `space-around`/`space-evenly` are now honored; MCP preview/run `steps` avoid optimistic-lock races and drain detached background Promises for reliable async interaction previews.
- **Desktop & gallery polish**: Unified component discovery and previews, card motion and adaptive image decks, Lucide icon fallbacks, and credential modal layout refinements.
- **Coolapk & market updates**: Coolapk reader fixes token salt, list params, login URL and cookie handling with hot-reply fallback and rate-limit cooldown; six other community widgets adopt the new host helpers.

### 日本語

- **コミュニティ共通ホスト機能**: `.js` の `meta(ctx)` / `render(ctx)` に `ctx.t(zh, en)` と `ctx.format` を注入し、`.bar` にリアルタイム `$metrix.lang` / `$metrix.t`、`storage.getJSON/setJSON`、`fetchJSON`、キー単位に分離された SWR `$metrix.resource` を追加。
- **IANA タイムゾーン対応**: `ctx.zonedTime` / `$metrix.zonedTime` と `format.inZone` を追加。Go の `time.LoadLocation`（タイムゾーンデータ内包）による夏時間の正確な処理に対応。
- **レイアウトとプレビュー修正**: `justifyContent` と `space-around` / `space-evenly` をサポート。MCP プレビュー `steps` の競合を解消し、非同期アクション完了を待機するよう改善。
- **デスクトップとギャラリーの改善**: コンポーネント検出・プレビューの統一、カードモーションと画像デッキ、Lucide アイコンのフォールバック、資格情報モーダルのレイアウト改善。
- **Coolapk と市場コンポーネント更新**: Coolapk リーダーのトークン salt・一覧パラメータ・ログイン URL を修正し、返信フォールバックを追加。他 6 つの市場コンポーネントも新ホスト API へ移行。

### Русский

- **Общие возможности хоста для виджетов**: в `.js` объекты `meta(ctx)` и `render(ctx)` получают `ctx.t(zh, en)` и `ctx.format`; в `.bar` добавлены `lang`/`$metrix.t`, `storage.getJSON/setJSON`, `fetchJSON` и изолированные SWR-контроллеры `$metrix.resource`.
- **Часовые пояса IANA и переход на летнее время**: добавлены `ctx.zonedTime` / `$metrix.zonedTime` и `format.inZone` на базе Go `time.LoadLocation` со встроенной базой часовых поясов.
- **Раскладка и предпросмотр**: поддержаны `justifyContent`, `space-around` и `space-evenly`; исправлены гонки блокировок и ожидание фоновых Promise в шагах MCP-предпросмотра.
- **Рабочий стол и галерея**: унифицированы поиск компонентов и предпросмотр, добавлены анимация карточек и адаптивная галерея, исправлены резервные иконки Lucide и модальное окно учётных данных.
- **Coolapk и сообщество**: исправлены salt токена, параметры списков, адрес входа и работа с Cookie Coolapk, добавлено резервное получение ответов; ещё шесть виджетов переведены на новые API хоста.

## 0.3.8

- **Lucide icon fallback fix**: Added `lucideByName` lookup in [`src/icons.go`](src/icons.go) and missing local Lucide SVGs (`wifi`, `terminal`, `database`, `search`, `chevron-up`, `chevron-left`, `chevron-down`, `shield-alert`, `circle-alert`, `check`) in [`src/lucide_icons.go`](src/lucide_icons.go) so icons no longer silently fall back to `chart-line`.
- **Credential modal & UI restraint**: Refactored the add/edit credential form into a centered modal with progressive disclosure (`高级选项`), tooltip help, pinned footer buttons when expanded, and fixed `chevron-down` icon.
- **UI polish**: Lowered per-card `立即执行` buttons on `/commands` to secondary style (keeping one solid primary button per view), updated `/feeds` empty-state button reference, standardized straight-line charts with square markers and isolated points, and removed selection font-weight shifts.

## 0.3.7

### 简体中文

- **Detail 胶囊外壳与顶部/底部控制栏**：Detail 全面支持 `detailChrome`（`topCapsule`、`topActions`、`bottomCapsule`、`bottomActions`、`bottomStatus`）与 `$ui.capsule` / `$ui.detailChrome`，可在主窗口顶栏与独立详情窗标题栏居中嵌入胶囊切换器与操作按钮，并在底部悬浮磨砂胶囊停靠栏。
- **左列表右内容 Split、多视图集合与骨架/异步加载**：`Split` 新增 `detailLoading`/`detailSkeleton`/`detailRefreshing`/`detailError`/`onRetry`/`detailKey` 异步状态与切换自动回顶；`List` 与 `CollectionView` 统一支持 **色卡（`colorCard`/`cards`）**、**图标列表（`icon`/`icons`）**、**论坛信息流（`feed`）**、**表格（`table`）** 及网格/列表切换与触底分页加载；新增 18 种语义化 `Skeleton` 预设及 `$ui.asyncView`、`$ui.postCard`、`$ui.commentList`、`$ui.filterBar`、`$ui.authBanner`，并附带「社区广场 (`forum-hub`)」Panel + 宽屏 Split Detail 旗舰示例。
- **凭证管理全链路优化**：支持 Cookie 过期检测与即将过期预警、过滤过期 Cookie、`UsedBy` 组件来源追踪、非破坏式规格合并、`ClearBackoff` 清除退避重试、静默刷新升级交互登录，以及主窗口/详情窗顶栏「凭证健康状态胶囊」、内联登录恢复条和完整的四语国际化适配。

### English

- **Detail Shell Capsules & Top/Bottom Chrome**: Added `detailChrome` (`topCapsule`, `topActions`, `bottomCapsule`, `bottomActions`, `bottomStatus`) and `$ui.capsule` / `$ui.detailChrome` helpers, rendering centered pill switchers and action buttons in both the main window top bar and standalone Detail title bar alongside a floating frosted bottom capsule dock.
- **Split Async Loading, Multi-View Collections & Skeleton Presets**: Enhanced `Split` with `detailLoading`/`detailSkeleton`/`detailRefreshing`/`detailError`/`onRetry`/`detailKey` and automatic scroll reset; unified `List` and `CollectionView` across **Color Cards (`colorCard`/`cards`)**, **Icon Lists (`icon`/`icons`)**, **Forum Feeds (`feed`)**, **Tables (`table`)**, and Grid/List with infinite load-more; added 18 semantic `Skeleton` presets, `$ui.asyncView`/`$ui.postCard`/`$ui.commentList`/`$ui.filterBar`/`$ui.authBanner`, and the new `forum-hub` Panel + wide Split Detail example.
- **End-to-End Credential Management Upgrade**: Added live cookie expiry & expiring-soon detection, expired cookie filtering, `UsedBy` consumer tracking, non-destructive spec registration, `ClearBackoff`, silent-to-interactive login upgrade, host-level Credential Health Pill, inline Detail recovery strip, and full 4-language i18n parity.

### 日本語

- **Detail シェルカプセル＆上下クローム**: `detailChrome`（`topCapsule`、`topActions`、`bottomCapsule`、`bottomActions`、`bottomStatus`）および `$ui.capsule` / `$ui.detailChrome` を追加。メインウィンドウ上部バーと独立詳細ウィンドウのタイトルバーに中央カプセルと操作ボタンを配置し、下部にフロート式のすりガラスドックを表示します。
- **Split 非同期ロード・多視点コレクション・スケルトン**: `Split` に `detailLoading`/`detailSkeleton`/`detailRefreshing`/`detailError`/`onRetry`/`detailKey` と切替時の自動スクロールリセットを追加。`List` と `CollectionView` で **カラーカード（`colorCard`/`cards`）**、**アイコンリスト（`icon`/`icons`）**、**フォーラムフィード（`feed`）**、**テーブル（`table`）** および無限スクロールに対応し、18 種の `Skeleton` プリセット、`$ui.asyncView`/`$ui.postCard`/`$ui.commentList`/`$ui.filterBar`/`$ui.authBanner`、`forum-hub` サンプルを同梱しました。
- **認証情報管理の全面強化**: Cookie 有効期限／期限切れ間近の検知、期限切れ Cookie の除外、`UsedBy` 利用元追跡、非破壊スペック更新、`ClearBackoff`、サイレント更新から対話ログインへの昇格、トップバー認証ヘルスカプセルとインライン復旧バーを実装しました。

### Русский

- **Капсулы оболочки Detail и верхняя/нижняя панель**: добавлены `detailChrome` (`topCapsule`, `topActions`, `bottomCapsule`, `bottomActions`, `bottomStatus`) и `$ui.capsule` / `$ui.detailChrome` — центрированные переключатели-капсулы и кнопки действий в заголовках главного окна и окна деталей, а также плавающий нижний док.
- **Асинхронный Split, многорежимные коллекции и скелетоны**: `Split` получил состояния `detailLoading`/`detailSkeleton`/`detailRefreshing`/`detailError`/`onRetry`/`detailKey` и автосброс прокрутки; `List` и `CollectionView` поддерживают **цветные карточки (`colorCard`/`cards`)**, **списки с иконками (`icon`/`icons`)**, **ленту форума (`feed`)**, **таблицы (`table`)** и дозагрузку; добавлены 18 пресетов `Skeleton`, `$ui.asyncView`/`$ui.postCard`/`$ui.commentList`/`$ui.filterBar`/`$ui.authBanner` и пример `forum-hub`.
- **Улучшенное управление учётными данными**: проверка срока действия cookie и фильтрация просроченных, отслеживание `UsedBy`, неразрушающее обновление спецификаций, `ClearBackoff`, повышение тихого обновления до интерактивного входа, индикатор состояния учётных данных в шапке и встроенная панель восстановления.

## 0.3.6

### 简体中文

- **浅色圆角色块与底层水印体系**：内置自动适配深浅模式的柔彩（`pastelPink`/`Cream`/`Mint`/`Lavender`/`Sky`/`Sand` 及对应边框与水印色）和高饱和渐变语义 Token；新增 `$ui.colorTile` / `$ui.tileGrid` 并增强 `$ui.statGrid`，容器与 `Icon` 支持静态 `rotate`、`scale` 与 `opacity`，一行即可做出带倾斜底层裁切水印的 Bento 色块卡；新增含横向宽屏 Detail 仪表盘的「晴彩天气」示例组件。
- **声明式远端数据源与 Detail 增强**：`.bar` 组件支持声明式远端数据源；Detail 新增头像、浮层、分页器与骨架屏等组件能力，优化图片画廊与详情窗隔离体验。
- **社区更新管理与缓存清理**：社区市场新增组件更新角标、一键全部更新、并行市场拉取以及本地缓存自动清理与手动清理设置。

### English

- **Pastel Color Tiles & Watermark Primitives**: Added Light/Dark adaptive pastel semantic tokens (`pastelPink`/`Cream`/`Mint`/`Lavender`/`Sky`/`Sand` with matching borders and watermark inks) and vivid gradient stops; introduced `$ui.colorTile` / `$ui.tileGrid`, enhanced `$ui.statGrid`, and added static `rotate`, `scale`, and `Icon.opacity` support for clipped tilted watermarks. Includes the new `weather-pastel-cards` example with a wide horizontal Detail dashboard.
- **Declarative Remote Data Sources & Detail Extras**: Added declarative remote data sources for `.bar` components, Detail avatar/popover/paginator/skeleton additions, and improved gallery & detail window isolation.
- **Community Updates & Cache Management**: Added community update badges, one-click update all, parallel market fetching, automatic cache pruning, and cache cleanup settings.

### 日本語

- **パステル色ブロックとウォーターマーク機能**: ライト／ダーク自動対応のパステルセマンティックトークン（`pastelPink`/`Cream`/`Mint`/`Lavender`/`Sky`/`Sand` 等）と鮮やかグラデーションを追加。`$ui.colorTile` / `$ui.tileGrid` 新設と `$ui.statGrid` 強化に加え、コンテナ・`Icon` の静的 `rotate`・`scale`・`opacity` に対応。ワイド横レイアウトの Detail 画面付き「晴彩天気」サンプルを同梱。
- **宣言的リモートデータソースと Detail 強化**: `.bar` の宣言的リモートデータソース、Detail のアバター／ポップオーバー／ページネータ／スケルトン、ギャラリーと詳細ウィンドウの分離を改善。
- **コミュニティ更新管理とキャッシュ整理**: 更新バッジ、一括更新、並列マーケット取得、自動キャッシュ整理と設定画面を追加。

### Русский

- **Пастельные карточки и водяные знаки**: добавлены адаптивные пастельные токены (`pastelPink`/`Cream`/`Mint`/`Lavender`/`Sky`/`Sand` с рамками и цветами водяных знаков) и яркие градиенты; появились `$ui.colorTile` / `$ui.tileGrid`, расширен `$ui.statGrid`, а контейнеры и `Icon` получили статические `rotate`, `scale` и `opacity`. Добавлен пример `weather-pastel-cards` с широким горизонтальным Detail-экраном.
- **Декларативные источники данных и улучшения Detail**: поддержка декларативных удалённых источников данных в `.bar`, новые элементы Detail (аватар, поповер, пагинатор, скелетон), улучшенная галерея и изоляция окна деталей.
- **Обновления сообщества и очистка кэша**: индикаторы обновлений, массовое обновление, параллельная загрузка маркета и автоматическая/ручная очистка локального кэша.

## 0.3.5

### 简体中文

- **分类栏布局**：Detail 新增 CategoryRail 分类栏（左侧窄栏分类、徽标、副标题、可折叠分组）与 CardRail 横向卡片行（排名卡、图片卡、百分比覆盖卡、下一张探出），点击分类滚动到对应区块，滚动内容自动同步左栏高亮，窄屏自动折叠为顶部条；含 rail-demo 示例组件，MCP schema 同步更新。

### English

- **Category rail layout**: Detail gains CategoryRail (narrow left category rail with badges, subtitles and collapsible groups) and CardRail horizontal card rows (rank cards, image cards, percentage-overlay cards, peek-next); clicking a category scrolls to its section and scrolling content syncs the rail highlight, collapsing to a top strip on narrow screens. Includes the rail-demo example and updated MCP schema.

### 日本語

- **カテゴリレールレイアウト**: Detail に CategoryRail（左の細いカテゴリ欄、バッジ、サブタイトル、折りたたみグループ）と CardRail 横カード行（順位カード、画像カード、割合オーバーレイ、次のカードの覗き見）を追加。カテゴリをクリックすると該当セクションへスクロールし、スクロールで左欄のハイライトが同期。狭画面では上部バーに折りたたみ。rail-demo 例と MCP スキーマ更新を含む。

### Русский

- **Макет с панелью категорий**: в Detail добавлены CategoryRail (узкая левая панель категорий с бейджами, подзаголовками и сворачиваемыми группами) и CardRail — горизонтальные ряды карточек (рейтинговые, с изображениями, с процентным оверлеем, выглядывание следующей); клик по категории прокручивает к разделу, прокрутка синхронизирует подсветку панели, на узком экране панель сворачивается в верхнюю полосу. Включает пример rail-demo и обновлённую MCP-схему.

## 0.3.4

### 简体中文

- **Detail 样式与交互控件**：详情页样式统一为共享 token（间距、字号、卡片、分割线、按钮，深色模式与窄屏折叠）；新增下拉选择、单选组、分段枚举、开关、步进器、滑杆等声明式交互控件，支持禁用项与枚举校验。
- **Detail 布局能力**：新增图片网格（列数自适应、灯箱、占位）、列表布局（密度档位、选中态）、网格/列表切换（状态保持）、卡片组、键值行、空状态与加载骨架，组件只需声明数据。
- **MCP 详情开发接口**：AI 可通过 MCP 查询 detail 节点 schema、校验组件详情定义并预览渲染，方便 AI 开发组件。

### English

- **Detail styles and interactive controls**: Detail styling unified into shared tokens (spacing, typography, cards, dividers, buttons, dark mode, narrow-screen folding); new declarative controls — dropdown select, radio group, segmented enum, switch, stepper and slider — with disabled options and enum validation.
- **Detail layout nodes**: Image grid (responsive columns, lightbox, placeholders), list layout (density tiers, selection), grid/list switching with state retention, card grid, key-value rows, empty state and skeleton loading; components only declare data.
- **MCP detail development API**: AI tools can query the detail node schema, validate component detail definitions and preview renders over MCP.

### 日本語

- **詳細スタイルと操作コントロール**: 詳細ページのスタイルを共有トークンに統一（余白、文字、カード、区切り、ボタン、ダークモード、狭画面）。ドロップダウン、ラジオ、分段列挙、スイッチ、ステッパー、スライダーを追加し、無効項目と列挙検証に対応。
- **詳細レイアウト**: 画像グリッド（列数自動、ライトボックス、プレースホルダ）、リスト（密度、選択状態）、グリッド/リスト切替（状態保持）、カードグリッド、キー値行、空状態、スケルトンを追加。
- **MCP 詳細開発 API**: AI が MCP 経由で詳細ノードのスキーマ取得、定義検証、プレビューを行えます。

### Русский

- **Стили деталей и интерактивные элементы**: стили страницы деталей унифицированы в общие токены (отступы, типографика, карточки, разделители, кнопки, тёмная тема, узкий экран); добавлены выпадающий список, радиогруппа, сегментный переключатель, свитч, степпер и слайдер с отключёнными пунктами и проверкой перечислений.
- **Макеты деталей**: сетка изображений (адаптивные колонки, лайтбокс, заглушки), список (плотность, выделение), переключение сетка/список с сохранением состояния, сетка карточек, строки ключ-значение, пустое состояние и скелетон.
- **MCP API для разработки деталей**: ИИ-инструменты могут запрашивать схему узлов деталей, проверять определения и предпросматривать рендер через MCP.

## 0.3.3

### 简体中文

- **数据详情大结果性能优化**：JSON 序列化改为按需执行并限制重复编码，数据工厂检视与缓存查询减少不必要快照复制，筛选、分页和展开大型结果更轻量。
- **组件详情刷新隔离**：菜单栏组件详情不再跟随无关的全局刷新信号重建，减少打开详情后的无效渲染和交互抖动。
- **回归覆盖增强**：补充数据详情、缓存、检视推断和组件详情刷新隔离测试，覆盖大结果、状态恢复和重复渲染场景。

### English

- **Faster Large Data Details**: JSON serialization is lazy and avoids repeated encoding; Data Fabric inspection and cache lookups reduce unnecessary snapshot copies, keeping filtering, paging and expanded records lightweight.
- **Isolated Component Detail Refreshes**: Menu-bar component details no longer rebuild on unrelated global refresh signals, reducing wasted renders and interaction jitter.
- **Stronger Regression Coverage**: Added data-detail, cache, inspection-inference and detail-refresh isolation tests for large payloads, state restoration and repeated rendering.

### 日本語

- **大きなデータ詳細の高速化**: JSON 直列化を遅延・重複排除し、データファクトリ検視とキャッシュ取得の不要なスナップショットコピーを削減。絞り込み、ページ表示、レコード展開を軽量化しました。
- **コンポーネント詳細の更新分離**: メニューバーのコンポーネント詳細が無関係な全体更新シグナルで再構築されなくなり、不要な再描画と操作の揺れを抑制します。
- **回帰テスト強化**: 大きな結果、状態復元、再描画を含むデータ詳細・キャッシュ・検視推定・詳細更新分離のテストを追加しました。

### Русский

- **Ускорение больших детальных данных**: JSON сериализуется лениво и без повторного кодирования; проверка Data Fabric и чтение кэша уменьшают лишние копии снимков, облегчая фильтрацию, страницы и раскрытые записи.
- **Изоляция обновлений деталей компонента**: детали компонентов меню больше не перестраиваются из-за не связанных глобальных сигналов обновления.
- **Расширенные регрессионные тесты**: добавлены тесты больших данных, кэша, вывода проверки и изоляции обновлений деталей.

## 0.3.2

### 简体中文

- **Detail 入口更容易找到**：菜单管理与组件管理顶栏的详情入口改为带「详情」文字的按钮；编辑器草稿未保存时也不再隐藏入口；首页卡片新增「详情 / 放大面板」入口，card-only 与 data-only 组件不显示。

### English

- **Easier-to-find Detail entry**: The menu manager and component manager top bars now show a labeled "Details" button; the editor keeps the entry visible with unsaved drafts; home cards gain a "Details / Enlarge panel" entry, hidden for card-only and data-only components.

### 日本語

- **Detail 入口を見つけやすく**：メニュー管理とコンポーネント管理のトップバーに「詳細」ラベル付きボタンを表示。未保存の下書きでも入口を隠さず、ホームカードにも「詳細 / パネルを拡大」入口を追加しました。

### Русский

- **Более заметный вход в Detail**: в верхней панели управления меню и компонентами теперь кнопка с подписью «Подробно»; в редакторе вход не скрывается при несохранённом черновике; на карточках главного экрана добавлен вход «Подробно / Увеличить панель».

## 0.3.1

### 简体中文

- **修复 Rhythm 详情控件可达性**：移除宽屏和窄屏都冗余的目录按钮，保留 Split 返回栏的“目录”导航，避免 Linux 构建中统计视图控件被推到测试视口外。

### English

- **Fixed Rhythm detail controls**: Removed the redundant contents button on both wide and compact layouts, keeping the Split back bar as the single contents navigation so statistics controls remain reachable in Linux builds.

### 日本語

- **Rhythm 詳細操作の修正**: 広幅・狭幅で冗長だった目次ボタンを削除し、Split の戻るバーを唯一の目次導線に統合。Linux ビルドで統計操作がビュー外へ押し出される問題を解消しました。

### Русский

- **Исправление элементов управления Rhythm**: удалена избыточная кнопка оглавления, а навигация через кнопку «Назад» Split осталась единственной; элементы статистики больше не выходят за пределы вида в Linux-сборках.

## 0.3.0

### 简体中文

- **明确 Panel 与 Detail 的组件契约**：`.bar` 可声明 `surfaces="panel,detail"` 与 `detail-layout="centered|split|full"`；组件管理根据是否提供自定义详情显示“打开详情页”或“放大面板”，并完善详情窗口、菜单栏入口、窄屏折叠与返回导航。
- **富内容组件详情与 Rhythm 样机**：新增 `Split`、`Markdown`、`RichText`、`Image`、`Gallery`、`Video` 详情节点；视频使用 MyGo 自带原生解码并支持认证缓存，`sb-rhythm` 以左侧目录、右侧统计/文字/图片画廊演示 Panel→Detail 的完整交互，不为样机硬塞视频。
- **数据详情与记录明细一体化**：数据操作可无副作用读取缓存，支持指标、条目、表格、JSON、筛选、分页、复制完整 JSON、CSV 导出与每条记录展开；原生表格补齐选中、排序、筛选、重复行和刷新后的记录跟踪，组件详情与数据详情之间保留独立状态和窗口返回行为。

### English

- **Explicit Panel and Detail Contracts**: `.bar` components can declare `surfaces="panel,detail"` and `detail-layout="centered|split|full"`. Component management now clearly opens custom details or enlarges a panel fallback, with consistent detail windows, menu-bar entry points, compact collapse and back navigation.
- **Rich Component Details and the Rhythm Reference**: Added `Split`, `Markdown`, `RichText`, `Image`, `Gallery` and `Video` detail nodes. Video uses MyGo's native decoder with authenticated caching, while `sb-rhythm` demonstrates Panel→Detail navigation with a directory, statistics, text and image gallery—without inventing video content.
- **Unified Data and Record Details**: Data operations expose side-effect-free cache reads plus metrics, entries, tables, JSON, filtering, pagination, full JSON copy, CSV export and expandable records. Native tables now track selection through sorting, filtering, duplicate rows and refreshes, while component and data details preserve independent state and window-return behavior.

### 日本語

- **Panel と Detail の契約を明確化**: `.bar` は `surfaces="panel,detail"` と `detail-layout="centered|split|full"` を宣言できます。コンポーネント管理ではカスタム詳細を開くか、Panel フォールバックを拡大するかが明確になり、詳細ウィンドウ、メニューバー入口、狭幅時の折りたたみと戻る操作も統一しました。
- **リッチな詳細と Rhythm 見本**: `Split`、`Markdown`、`RichText`、`Image`、`Gallery`、`Video` に対応。動画は MyGo 標準デコーダーと認証キャッシュを使用し、`sb-rhythm` はディレクトリ・統計・文章・画像ギャラリーで Panel→Detail を実演します。無理な動画素材は追加していません。
- **データ詳細とレコード詳細の統合**: キャッシュの副作用なし読み取り、指標・項目・テーブル・JSON・絞り込み・ページング・JSON コピー・CSV 書き出し・レコード展開に対応。ネイティブテーブルは並べ替え、絞り込み、重複行、更新後も選択を追跡し、コンポーネント詳細とデータ詳細の状態・ウィンドウ復帰を分離しました。

### Русский

- **Явный контракт Panel и Detail**: компоненты `.bar` могут объявлять `surfaces="panel,detail"` и `detail-layout="centered|split|full"`. Управление компонентами теперь открывает пользовательскую детальную страницу или увеличивает Panel, сохраняя единую логику окон, меню, компактного режима и возврата.
- **Насыщенные детали и эталон Rhythm**: добавлены `Split`, `Markdown`, `RichText`, `Image`, `Gallery` и `Video`; видео использует нативный декодер MyGo и кэш с авторизацией. `sb-rhythm` показывает переход Panel→Detail через каталог, статистику, текст и галерею без искусственного видеоконтента.
- **Единые данные и записи**: операции данных получили чтение кэша без побочных эффектов, метрики, записи, таблицы, JSON, фильтры, страницы, копирование JSON, экспорт CSV и раскрываемые строки. Нативные таблицы сохраняют выбор при сортировке, фильтрации, дублях и обновлении, а состояния детальных страниц и возврат в окна разделены.

## 0.2.1

### 简体中文

- **纯数据模式与声明式缓存检视协议（`inspect`）**：`data()` 支持声明 `mode: "data-only"` 与每个操作的 `inspect` 配置（关键指标 `metrics`、可筛选条目/表格 `items`、`toneMap` 与 `filterFields`），未声明时自动零配置推断；新增本地无副作用缓存读取（`PeekOperation`）与按操作清缓存（`ClearOperationCache`），并升级 `open-slum.bar` 与 `token-hub-usage.js` 示范声明。
- **Paper & Ink 数据工厂中场与双能力无缝切换**：在工作台（`/bar`）和详情编辑页（`/edit/{id}`）集成可复用的数据工厂中场，顶栏为双能力组件提供 `[ 预览 | 数据 ]` 一键切换（`⌘1` / `⌘2`）及精简上下文图标按钮，中场采用开放式 KPI 指标带、紧凑本地缓存筛选与纵向对齐条目列表，底部固定接口路径与 5 个快捷图标按钮（运行、复制地址、复制 `curl`、清缓存、数据网关设置）。
- **纯数据组件独立流与性能/文档完善**：左侧目录新增「数据组件」分组，组件管理页新增「数据」筛选与纯数据新建入口；纯数据组件自动隐藏视觉卡片与菜单栏摆放项，仅保留数据暴露（一键快捷桥接 / 本机与 LAN / 密钥与免鉴权）、凭据与近期追踪；优化 `.bar` 数据能力探测热路径缓存，并新增桌面级数据中间层技术文档。

### English

- **Pure-Data Mode & Declarative Cache Inspection (`inspect`)**: Added `mode: "data-only"` and optional per-operation `inspect` specs (`metrics`, filterable `items`/table projections, `toneMap`, `filterFields`) with zero-config auto-inference when omitted, plus side-effect-free `PeekOperation` / `ClearOperationCache` APIs and `inspect` declarations for `open-slum.bar` and `token-hub-usage.js`.
- **Paper & Ink Data Fabric Middle Stage & Dual-Mode Switching**: Added a clean Swiss Editorial Data Fabric stage across `/bar` and `/edit/{id}` with a top-bar `[ Preview | Data ]` toggle (`⌘1` / `⌘2`), contextual icon actions, an airy KPI metric band, instant local cache filtering, aligned expandable entry rows, and a quiet bottom action bar (endpoint path, scope badge, and Run / Copy URL / Copy `curl` / Clear cache / Gateway icon buttons).
- **Pure-Data Authoring Flow & Performance Polish**: Added a dedicated Data Components rail section and `/edit` Data filter + quick pure-data template; pure-data components hide irrelevant visual card/menubar chrome and surface Data Exposure (one-click bridge, Loopback/LAN, API key/No auth), credentials, and recent traces; added raw-source memoization in `InspectBar` and desktop data-middleware documentation.

### 日本語

- **データ専用モード＆宣言的キャッシュ検視（`inspect`）**：`data()` に `mode: "data-only"` と操作ごとの `inspect` 定義（KPI 指標・絞り込み可能な項目/テーブル・`toneMap`・`filterFields`）を追加。未指定時は自動推定し、ネットワーク通信なしのキャッシュ参照（`PeekOperation`）とクリアに対応しました。
- **Paper & Ink データファクトリ中場＆デュアルモード切替**：ワークベンチ（`/bar`）と詳細編集（`/edit/{id}`）に洗練されたデータファクトリ画面を統合。トップバーの `[ プレビュー | データ ]` 切替（`⌘1`/`⌘2`）、開放的な KPI 帯、ローカル即時絞り込み、整列済みリスト、ボトムのアイコン操作バー（実行・URL コピー・`curl` コピー・キャッシュ削除・設定）を備えました。
- **データ専用コンポーネント管理＆高速化**：左レールに「データコンポーネント」グループと一覧の「データ」フィルタを追加。視覚配置項目を隠し、データ公開（クイックブリッジ・ローカル/LAN・認証設定）と最近のトレースに集中できるようにし、`.bar` 能力判定のキャッシュも最適化しました。

### Русский

- **Режим «только данные» и декларативный `inspect`**: добавлены `mode: "data-only"` и опциональные спецификации `inspect` (`metrics`, фильтруемые `items`/таблицы, `toneMap`, `filterFields`) с автоопределением, чтение локального кэша без сетевых запросов (`PeekOperation`) и его очистка (`ClearOperationCache`).
- **Сцена фабрики данных Paper & Ink и переключение режимов**: в `/bar` и `/edit/{id}` добавлено переключение `[ Просмотр | Данные ]` (`⌘1` / `⌘2`) в верхней панели, аккуратная полоса KPI-метрик, мгновенный локальный фильтр, выровненный список записей с раскрытием JSON и нижняя панель иконок (запуск, URL, `curl`, очистка кэша, настройки шлюза).
- **Управление компонентами данных и оптимизация**: добавлены раздел «Компоненты данных», фильтр «Данные» и шаблон создания; для чистых компонентов данных скрыты лишние визуальные настройки, оставлены публикация моста, учётные данные и последние вызовы, а также ускорено кэширование разбора `.bar`.

## 0.2.0

### 简体中文

- **SB Data Fabric 本地数据工厂与路由网关**：新增领域无关的数据面 `/v1/data`、`/v1/pipelines/{name}:run|:stream|/schema` 与 `/v1/traces`，支持组件通过独立 `export function data()` 声明 `source`/`transform`/`router`/`sink`/`adapter` 能力，与 UI `meta()` 解耦并共享凭据库、TTL 缓存与 Single-Flight 并发合并。
- **可插拔协议适配器与内网免鉴权桥接**：内置 `http-json`（支持 REST JSON 与定时拉取 `poll-sse` 实时设备事件流）和 `stream-proxy`（自动注入与刷新 Cookie 的视频流/MJPEG/HLS 零缓冲桥接并剥离上游 `Set-Cookie`），支持按挂载点配置 `network: "loopback" | "lan"` 与 `auth: "key" | "none"`；OpenAI 协议适配器解耦为独立可选子包 `src/internal/fabric/adapters/openai`。
- **菜单栏示范组件 & MCP 组件数据工厂化**：升级 `docs/examples/open-slum.bar` 同时提供菜单栏监控与 `/v1/data/open-slum/snapshot|issues` 网页规范化能力；新增 MCP 工具 `fabric_guide`、`fabric_check`、`fabric_config_get/set`、`fabric_component_expose`、`fabric_adapter_list/save/delete`、`pipeline_*` 及「数据网关」设置页，支持一键把组件配置为数据工厂与内网桥接并热生效。

### English

- **SB Data Fabric (Local Data Factory & Routing Gateway)**: Added a domain-agnostic data plane (`/v1/data`, `/v1/pipelines/{name}:run|:stream|/schema`, `/v1/traces`) with decoupled component `export function data()` declarations (`source`/`transform`/`router`/`sink`/`adapter`), scoped API keys, TTL caching with single-flight deduplication, and sanitized tracing.
- **Pluggable Protocol Adapters & Local/LAN Bridges**: Added core `http-json` (REST JSON & polled `poll-sse` live device/event streams) and `stream-proxy` (zero-buffer authenticated video/MJPEG/HLS stream proxy backed by auto-refreshing `cred.Manager` cookies with upstream `Set-Cookie` stripping), with per-mount `network: "loopback" | "lan"` and `auth: "key" | "none"` controls. Decoupled OpenAI compatibility into an optional pluggable adapter package (`src/internal/fabric/adapters/openai`).
- **Menubar Showcase & MCP Data-Fabric-ification**: Upgraded `docs/examples/open-slum.bar` as a dual UI + HTML-to-API Data Fabric showcase; added MCP control-plane tools (`fabric_guide`, `fabric_check`, `fabric_config_get/set`, `fabric_component_expose`, `fabric_adapter_*`, `pipeline_*`), automatic `dataFabric` checks in `bar_check`/`script_check`, and a clean Data Gateway settings tab with live hot-reload.

### 日本語

- **SB Data Fabric（ローカルデータファクトリ＆ルーティングゲートウェイ）**：ドメイン非依存のデータ面（`/v1/data`、`/v1/pipelines/{name}:run|:stream|/schema`、`/v1/traces`）を追加。UI の `meta()` から独立した `export function data()` 契約、スコープ付き API キー、TTL キャッシュ＋Single-Flight、サニタイズ済みトレースに対応しました。
- **プラガブルプロトコルアダプタ＆LAN ブリッジ**：`http-json`（REST JSON / `poll-sse` リアルタイムイベントストリーム）および `stream-proxy`（Cookie 自動更新付き動画・MJPEG/HLS ストリーム中継）を標準搭載し、マウント単位で `network`（`loopback`/`lan`）と `auth`（`key`/`none`）を設定可能。OpenAI アダプタは独立パッケージへ分離しました。
- **メニューバー見本＆MCP データファクトリ化**：`docs/examples/open-slum.bar` を UI＋データ両対応へ拡張し、`fabric_guide` / `fabric_check` / `fabric_config_*` / `fabric_component_expose` / `fabric_adapter_*` などの MCP ツールと「データゲートウェイ」設定タブを追加しました。

### Русский

- **SB Data Fabric (локальная фабрика данных и маршрутизатор)**: добавлен независимый от предметной области слой данных (`/v1/data`, `/v1/pipelines/{name}:run|:stream|/schema`, `/v1/traces`), декларация `export function data()` отдельно от UI `meta()`, ключи с областями доступа, TTL-кэш с single-flight и очищенные трассировки.
- **Подключаемые адаптеры протоколов и LAN-мосты**: встроены `http-json` (REST JSON и потоковый `poll-sse`) и `stream-proxy` (проксирование видео/MJPEG/HLS-потоков с автообновлением cookie через `cred.Manager` и очисткой `Set-Cookie`), с настройкой `network` (`loopback`/`lan`) и `auth` (`key`/`none`) на уровне каждого моста; OpenAI-адаптер вынесен в отдельный подключаемый пакет.
- **Эталонный компонент и MCP-инструменты**: `docs/examples/open-slum.bar` обновлён для одновременной работы как виджет и источник данных; добавлены MCP-инструменты `fabric_guide`, `fabric_check`, `fabric_config_*`, `fabric_component_expose`, `fabric_adapter_*` и вкладка настроек «Шлюз данных».

## 0.1.51

### 简体中文

- 彻底修复 Linux CI 上 `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` 的失败：移除测试中硬编码覆盖 `tt.SetVibrancy(...)` 的 `ui.NewSignal(true)`，并在独立宿主中验证 non-vibrant（Linux）测量路径同样保持零二次 resize。

### English

- Fixed the remaining Linux CI failure in `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening`: replaced the hardcoded `ui.NewSignal(true)` `vibOverride` that bypassed `tt.SetVibrancy(...)`, and added an isolated subtest verifying the non-vibrant (Linux) measurement path also settles with zero post-open resizes.

### 日本語

- Linux CI の `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` の失敗を完全に修正しました。`tt.SetVibrancy(...)` を上書きしていた固定の `ui.NewSignal(true)` を解消し、非 vibrant（Linux）経路でも開いた後のリサイズが 0 回になることを独立サブテストで検証するようにしました。

### Русский

- Полностью исправлен сбой Linux CI в `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening`: убран жёстко заданный `ui.NewSignal(true)`, который перекрывал `tt.SetVibrancy(...)`, и добавлен изолированный подтест, подтверждающий отсутствие повторного изменения размера в режиме без vibrancy (Linux).

## 0.1.50

### 简体中文

- 修复切换为俄语 / 日语或其它非中文语言时界面与组件残留中文的问题：补充未修改旧版内置脚本（13 个 JS 内置组件与 `sb-ping`、`sb-rhythm`）的自动升级指纹（保留用户修改副本）；切换语言时清空旧内存结果缓存并同步刷新菜单栏、托盘提示及所有已打开窗口标题。
- 统一非中文语言的英文兜底策略：无系统语言信息时默认回退英文；修复 `sb-rhythm`、`usage-trend`、`world-clock-map`、`wifi-permit`、`douban-daily-poster` 在非 `zh` 语言下的中文硬编码与元数据缺失。
- 新增多语言 CI 门禁测试，确保运行时切换语言、内置组件与模板在非中文环境下零 CJK 残留，并修复 Linux 下 `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` 因未匹配边框高度导致的 CI 失败。

### English

- Fixed stale Chinese text appearing in widgets and UI after switching to Russian, Japanese, or other non-Chinese languages: added auto-upgrade fingerprints for unmodified pre-i18n built-ins (13 JS scripts plus `sb-ping` and `sb-rhythm`, preserving user edits); switching languages now clears cached in-memory results and refreshes menu bar items, tray tooltips, and all open window titles.
- Standardized English fallback across non-Chinese locales: `systemLang()` now falls back to English when no locale is detected, and fixed hardcoded Chinese / missing metadata translations in `sb-rhythm`, `usage-trend`, `world-clock-map`, `wifi-permit`, and `douban-daily-poster`.
- Added strict CI regression tests preventing CJK leakage in non-Chinese runtime switches, built-in `.bar` components, and templates, and fixed the Linux CI failure in `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` caused by a bordered vs. frameless height mismatch.

### 日本語

- ロシア語・日本語など中国語以外の言語へ切り替えた際に中国語が残る問題を修正しました。未編集の旧内蔵コンポーネント（JS 13 種と `sb-ping`・`sb-rhythm`）の自動更新フィンガープリントを追加（編集済みは保持）し、言語切替時に旧キャッシュを破棄してメニューバー・トレイ・開いている全ウィンドウタイトルを同期更新します。
- 非中国語時の英語フォールバックを統一しました。システム言語が取得できない場合は英語を既定とし、`sb-rhythm`・`usage-trend`・`world-clock-map`・`wifi-permit`・`douban-daily-poster` の中国語ハードコードとメタデータ翻訳漏れを修正しました。
- 言語切替および内蔵 `.bar` / テンプレートでの CJK 混入を検出する CI 回帰テストを追加し、Linux でボーダー有無の高さ不一致により失敗していた `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` を修正しました。

### Русский

- Исправлено отображение оставшегося китайского текста после переключения на русский, японский и другие некитайские языки: добавлены отпечатки автообновления для неизменённых старых встроенных компонентов (13 JS-скриптов, а также `sb-ping` и `sb-rhythm` с сохранением пользовательских правок); при смене языка очищается кэш результатов в памяти и обновляются меню-бар, подсказка трея и заголовки всех открытых окон.
- Унифицирован переход на английский язык для неподдерживаемых локалей: `systemLang()` теперь использует английский по умолчанию, исправлен жёстко заданный китайский текст и недостающие переводы метаданных в `sb-rhythm`, `usage-trend`, `world-clock-map`, `wifi-permit` и `douban-daily-poster`.
- Добавлены строгие CI-тесты, исключающие появление CJK в некитайских режимах, и исправлен сбой Linux CI в `TestBarFlyoutViewportMeasuresDynamicHeightBeforeOpening` из-за несовпадения высоты окна с рамкой и без неё.

## 0.1.49

### 简体中文

- 优化菜单栏组件默认显示位置：桌面端从首页或文件选择器导入 `.bar` 组件、`menuOnly: true` 脚本时不再强制添加到首页（移动端无系统菜单栏仍默认显示在首页）；重导已有 `.bar` 和复制组件时会保留原有的首页显示设置。
- 关闭主窗口改为隐藏到最小应用托盘图标，不再最小化停留在 Dock/任务栏；macOS 下同步隐藏 Dock 图标，点击托盘图标可随时恢复主窗口或退出，移除最后一个菜单栏组件也不会强行拉起主窗口。
- 从菜单栏查看组件详情（`.bar` 托盘菜单、脚本 `open` 动作与 `click: "open"` 模式、以及面板内 `$metrix.openDetail()`）改为打开独立详情窗口，不再强制唤醒主窗口；同时尊重脚本声明的 `click: "panel"`，并为 macOS 非锚定托盘面板补齐跨桌面显示与隐藏启动支持。

### English

- Refined default placement for menu bar components: importing `.bar` components or `menuOnly: true` scripts on desktop no longer forces them onto Home (mobile still falls back to Home when no system menu bar is available). Re-importing an existing `.bar` component and duplicating components now preserve their existing Home setting.
- Closing the main window now hides it to a minimal app tray icon instead of minimizing it to the Dock/taskbar. On macOS the Dock icon hides while dismissed and returns when reopened; removing the last menu bar widget no longer forces the main window open.
- Viewing component details from the menu bar (`.bar` tray menu, script `open` action / `click: "open"` mode, and `$metrix.openDetail()` from a tray or floating-bar panel) now opens a standalone detail window without raising the hidden main window. Also honors declared `click: "panel"` and enables cross-Space display with hidden launch for non-anchored macOS tray panels.

### 日本語

- メニューバーコンポーネントの既定表示位置を改善し、デスクトップで `.bar` や `menuOnly: true` スクリプトをインポートしてもホームへ強制追加しないようにしました（システムメニューバーのないモバイルでは従来どおりホームに表示）。再インポートや複製時も元のホーム表示設定を保持します。
- メインウィンドウを閉じると Dock / タスクバーに最小化せず、最小限のアプリアイコンとしてトレイに格納するようにしました。macOS では格納中に Dock アイコンも非表示になり、トレイからいつでも復元・終了できます。最後のメニューバー項目を外してもメインウィンドウを強制表示しません。
- メニューバーからの詳細表示（`.bar` トレイメニュー、スクリプトの `open` アクション / `click: "open"` モード、パネル内の `$metrix.openDetail()`）を独立した詳細ウィンドウで開くようにし、非表示のメインウィンドウを起こさないようにしました。`click: "panel"` の指定も反映し、macOS の非アンカー型トレイパネルの全ワークスペース表示・非表示起動にも対応しました。

### Русский

- Улучшено размещение компонентов строки меню по умолчанию: импорт `.bar` и скриптов `menuOnly: true` на компьютере больше не добавляет их принудительно на главную (на мобильных устройствах без системного трея они по-прежнему попадают на главную). Повторный импорт и дублирование сохраняют текущую настройку показа на главной.
- Закрытие главного окна теперь сворачивает приложение в минимальную иконку в трее вместо минимизации в Dock / панель задач. На macOS иконка в Dock скрывается и возвращается при повторном открытии окна; удаление последнего виджета из строки меню больше не открывает главное окно принудительно.
- Открытие подробностей из строки меню (меню трея `.bar`, действие `open` и режим `click: "open"` у скриптов, а также `$metrix.openDetail()` из панели) теперь запускает отдельное окно деталей без показа скрытого главного окна. Также учитывается `click: "panel"`, а для неприкреплённых панелей трея на macOS добавлена поддержка отображения на всех рабочих столах и скрытого запуска.

## 0.1.48

### 简体中文

- 新增统一小方块网格绘制能力，支持静态网格、闪烁、扫描、呼吸与柔光效果，并适配系统减少动态效果设置。
- 趋势图支持曲线下方的方块网格填充、边缘柔化与末端点呼吸动效；新增独立 `PixelGrid` 组件及容器 `pattern` 属性。
- `StatusDot` 与命令显示样式新增方块扫描、闪烁和条形预设，并完善对应组件文档与 MCP 指南。

### English

- Added a shared pixel-grid renderer with static, twinkle, scan, pulse and shimmer modes, including support for the system Reduce Motion setting.
- Trend charts can now fill beneath curves with animated pixel grids, softened edges and a pulsing end dot. Added the standalone `PixelGrid` component and container `pattern` property.
- Added block scanner, twinkle and bars presets for `StatusDot` and command display styles, with matching component documentation and MCP guidance.

### 日本語

- 静的表示、きらめき、スキャン、脈動、シマーに対応する共通ピクセルグリッド描画機能を追加し、システムの「視差効果を減らす」設定にも対応しました。
- トレンドチャートで曲線下のピクセルグリッド塗りつぶし、端のフェード、終点の脈動を利用できます。独立した `PixelGrid` コンポーネントとコンテナの `pattern` 属性も追加しました。
- `StatusDot` とコマンド表示スタイルにブロックスキャナー、きらめき、バーのプリセットを追加し、関連ドキュメントと MCP ガイドを更新しました。

### Русский

- Добавлен общий рендерер пиксельной сетки со статическим режимом, мерцанием, сканированием, пульсацией и мягким свечением; поддерживается системный режим уменьшения движения.
- Графики тренда теперь поддерживают заливку пиксельной сеткой под кривой, плавное затухание у краёв и пульсирующую конечную точку. Добавлены отдельный компонент `PixelGrid` и свойство контейнера `pattern`.
- Для `StatusDot` и стилей отображения команд добавлены пресеты блочного сканера, мерцания и полос; обновлены документация компонентов и руководство MCP.

## 0.1.47

### 简体中文

- 将登录态维护升级为 ScriptBoard 系统级能力：新增统一认证状态机（有效 / 刷新中 / 待用户登录 / 已失效 / 异常），严格区分网络错误（保留现有登录态与缓存）、HTTP 鉴权失败、SSO 302 跳转、HTML 登录页与 JSON 业务错误码。
- `<credential>` 支持声明式 `<invalidate>`（`status`、`redirect-host`、`content-type`/`body-contains`、`json-path`/`json-codes`/`json-field-missing`）与 `<recover replay="once" silent="true" />` 策略，兼容旧属性配置；请求级自动单飞恢复并重放原请求，且不再误跟随未恢复的 SSO 跳转页。
- 修复并强化 Cookie 域隔离：按 `(domain, path, name)` 与 RFC 6265 精确匹配，杜绝同名 Cookie 跨域覆盖与无关域泄漏；WebView 会话按站点与可选 `account` 隔离。
- 新增静默 WebView 刷新与用户降级保护：先隐藏窗口静默续签，失败时后台自动刷新静默落入「待用户登录」不抢焦点弹窗，用户取消后指数退避；区分自动刷新/手动刷新/手动登录，避免刷新与重放循环。
- 运行时 `$metrix.credentials` 新增 `ensureReady()`、`refresh()`、`cancel()`、`history()`、`explain()`（并发调用复用同一个 Promise）；新增默认脱敏的认证历史记录与 `cred_history` / `cred_explain` MCP 诊断工具。

### English

- Upgraded session and login maintenance into a host-managed system capability with a unified auth state machine (`ready`, `authenticating`, `pending_login`, `expired`, `error`), distinguishing transient network failures (preserving valid sessions and cached data) from HTTP auth errors, SSO 302 redirects, HTML login pages, and JSON error payloads.
- `<credential>` now supports declarative `<invalidate>` (`status`, `redirect-host`, `content-type`/`body-contains`, `json-path`/`json-codes`/`json-field-missing`) and `<recover replay="once" silent="true" />` rules (fully backward-compatible), performing single-flight recovery and bounded request replay without following unresolved SSO redirects.
- Hardened Cookie domain isolation using RFC 6265 `(domain, path, name)` matching to prevent cross-domain overwrites and leaks, with WebView sessions isolated per site and optional `account`.
- Added hidden silent WebView renewal before prompting: background auto-refreshes quietly transition to `pending_login` instead of stealing focus, user cancellations apply exponential backoff, and request-level recovery no longer double-triggers active component refreshes.
- Extended `$metrix.credentials` with `ensureReady()`, `refresh()`, `cancel()`, `history()`, and `explain()` (reusing one in-flight Promise per credential), plus redacted auth event history and `cred_history` / `cred_explain` MCP diagnostic tools.

### 日本語

- ログイン状態の維持を ScriptBoard のシステム機能へ強化し、統一認証ステートマシン（有効・更新中・ログイン待ち・期限切れ・異常）を導入しました。ネットワーク障害（既存のログイン状態とキャッシュを保持）、HTTP 認証エラー、SSO 302 リダイレクト、HTML ログイン画面、JSON エラーコードを明確に区別します。
- `<credential>` に宣言的な `<invalidate>`（`status`、`redirect-host`、`content-type`、`json-path`/`json-codes` 等）と `<recover replay="once" silent="true" />` を追加し、シングルーフライト復帰とリクエスト再送を自動化しました。
- Cookie を `(domain, path, name)` と RFC 6265 に基づき厳密にドメイン分離し、同名 Cookie のドメイン間上書きや漏えいを防止しました。WebView セッションもサイトおよび任意の `account` ごとに分離します。
- 非表示 WebView によるサイレント更新を優先し、失敗時のバックグラウンド自動更新はポップアップを出さず「ログイン待ち」へ移行、ユーザーキャンセル時は指数バックオフを適用します。
- `$metrix.credentials` に `ensureReady()` / `refresh()` / `cancel()` / `history()` / `explain()`（同時呼び出しで同一 Promise を共有）を追加し、機密情報をマスクした認証履歴と `cred_history` / `cred_explain` MCP ツールを提供しました。

### Русский

- Обслуживание сессий и авторизации вынесено на системный уровень ScriptBoard: добавлен единый конечный автомат (`ready`, `authenticating`, `pending_login`, `expired`, `error`), разделяющий сетевые сбои (с сохранением сессии и кеша), ошибки HTTP, редиректы SSO 302, HTML-страницы входа и коды ошибок JSON.
- В `<credential>` добавлены декларативные правила `<invalidate>` (`status`, `redirect-host`, `content-type`, `json-path`/`json-codes` и др.) и `<recover replay="once" silent="true" />` с single-flight восстановлением и контролируемым повтором исходного запроса.
- Усилена доменная изоляция Cookie по `(domain, path, name)` согласно RFC 6265, исключающая перезапись одноимённых Cookie между доменами и утечки; сессии WebView изолируются по сайту и опциональному `account`.
- Добавлено тихое фоновое обновление в скрытом WebView с переходом в `pending_login` без навязчивых окон при фоновом обновлении и экспоненциальным отложенным повтором после отмены пользователем.
- В `$metrix.credentials` добавлены `ensureReady()`, `refresh()`, `cancel()`, `history()`, `explain()` (с переиспользованием одного Promise), а также обезличенная история авторизации и MCP-инструменты `cred_history` / `cred_explain`.

## 0.1.46

### 简体中文

- 全面增强 `.bar` 菜单栏组件 `Chart` 图表能力：原生支持首尾日期（`labels` / `xLabels`）、纵向/横向网格（`grid`）、三层光晕末端点（`endDot`）、悬停准星读数胶囊与点击浮层。
- 图表点击浮层支持结构化来源明细（`{ title, value, items, footer }`）及完整自定义 VDOM（`renderTooltip(ctx)` / `tooltips`），可按天展示各来源拆分，并支持点击同点收起、外部点击与 `Esc` 关闭。
- 新增可点击图例切换序列（`legend` + `seriesMode: "switch" | "focus" | "toggle"`）与趋势图默认摘要头（`$ui.trendChart` / `type: "trend"` / `summary: true`），自动展示选中序列名称、累计值与日均，无需组件额外放下拉框或拼接辅助说明。
- `Segmented` 新增细文字型 `variant: "text"` 与 `variant: "underline"`（及 `$ui.textSegmented`），去掉整块灰底，默认紧凑宽度配 `1.5px` 细下划线；内置 `usage-trend` 参考模板。
- 统一各平台组件显示位置与社区兼容性判断，安装、更新与导入流程自动核对平台与权限要求。

### English

- Upgraded `.bar` menu bar `Chart` components with native start/end date labels (`labels` / `xLabels`), vertical/horizontal grids (`grid`), polished terminal end dots (`endDot`), hover crosshair readouts, and click popovers.
- Chart click popovers support both structured breakdown data (`{ title, value, items, footer }`) and custom VDOM trees (`renderTooltip(ctx)` / `tooltips`) for per-day source details, with toggle-on-reclick, outside-click, and `Esc` dismissal.
- Added clickable legend series switching (`legend` + `seriesMode: "switch" | "focus" | "toggle"`) and automatic trend chart summary headers (`$ui.trendChart` / `type: "trend"` / `summary: true`) displaying the active series name, cumulative total, and daily average without manual caption concatenation or extra dropdowns.
- Added lightweight text-style `Segmented` variants (`variant: "text"` and `"underline"`, plus `$ui.textSegmented`) without a full-width gray tray, along with the new `usage-trend` reference template.
- Unified component placement and cross-platform community compatibility checks across desktop and mobile.

### 日本語

- `.bar` メニューバーコンポーネントの `Chart` 機能を強化し、開始・終了日付（`labels` / `xLabels`）、縦横グリッド（`grid`）、終端ドット（`endDot`）、ホバークロスヘアとクリックポップオーバーに標準対応しました。
- クリックポップオーバーは構造化内訳（`{ title, value, items, footer }`）とカスタム VDOM（`renderTooltip(ctx)` / `tooltips`）の両方に対応し、日別のソース内訳をわかりやすく表示できます。
- 凡例クリックによる系列切り替え（`legend` / `seriesMode`）と、選択中の系列名・累計値・日平均を自動表示するトレンドサマリーヘッダー（`$ui.trendChart` / `type: "trend"`）を追加し、追加のドロップダウンや補助テキスト結合を不要にしました。
- グレーの背景枠を持たない細文字型 `Segmented`（`variant: "text"` / `"underline"`、`$ui.textSegmented`）と、`usage-trend` リファレンステンプレートを追加しました。
- プラットフォーム間のコンポーネント配置とコミュニティ互換性チェックを統一しました。

### Русский

- Расширены возможности `Chart` в `.bar`-компонентах строки меню: добавлена встроенная поддержка начальной и конечной дат (`labels` / `xLabels`), вертикальной/горизонтальной сетки (`grid`), конечной точки (`endDot`), перекрестия при наведении и всплывающей карточки по клику.
- Всплывающая карточка поддерживает структурированную детализацию (`{ title, value, items, footer }`) и произвольный VDOM (`renderTooltip(ctx)` / `tooltips`) для отображения разбивки по источникам за день.
- Добавлено переключение серий кликом по легенде (`legend` / `seriesMode`) и автоматический заголовок тренда (`$ui.trendChart` / `type: "trend"`) с именем выбранной серии, суммой и средним за день без лишних выпадающих списков и ручной склейки подписей.
- Добавлен лёгкий текстовый вариант `Segmented` (`variant: "text"` / `"underline"` и `$ui.textSegmented`) без сплошной серой подложки, а также эталонный шаблон `usage-trend`.
- Унифицированы размещение компонентов и проверка совместимости каталога сообщества на разных платформах.

## 0.1.45

### 简体中文

- 新增 macOS 菜单栏「化妆镜」，点击即开启本机摄像头实时镜像；关闭面板立即停止，不录音、不保存、不上传画面。
- 化妆镜采用 Apple TV 质感双环方向盘：旋转外环、滚动或捏合可连续调整 1–4 倍，内环移动画面，中心按钮回中，支持拖拽、水平镜像与复位。
- 镜面可在组件设置中选择 340 × 256、400 × 320 或 480 × 384；默认改为更大的 400 × 320。
- `.bar` 组件新增统一的 `platforms` 平台标记和 `camera-preview` 本机摄像头权限；化妆镜标记为 macOS，社区组件安装后需单独授权。
- 重构设备页连接、权限、共享设置和本地共享内容布局，修复表单输入框挤压；节律菜单浮窗高度与内置升级逻辑同步完善。

### English

- Added a macOS Menu Bar Makeup Mirror with a live local camera preview. Closing the panel immediately stops it; no audio, saved frames or uploaded video.
- The mirror uses an Apple TV-inspired dual-ring controller: turn the outer ring, scroll or pinch for continuous 1–4× zoom; use the inner ring to pan and the center to recenter, with drag, horizontal mirroring and reset.
- Mirror size is configurable at 340 × 256, 400 × 320 or 480 × 384, with the larger 400 × 320 as the new default.
- `.bar` widgets now share unified `platforms` metadata and the `camera-preview` local-camera capability. Makeup Mirror is marked macOS-only, and installed community widgets require separate approval.
- Reorganized device connection, permissions, sharing settings and local monitor content, fixing squeezed form fields. The rhythm Menu Bar flyout height and built-in upgrade behavior were also refined.

### 日本語

- macOS のメニューバーに「メイクミラー」を追加し、クリックで端末内カメラのライブ鏡映像を表示します。パネルを閉じると即座に停止し、音声録音、画像保存、映像送信は行いません。
- Apple TV を思わせる二重リング操作盤を採用しました。外側のリング回転、スクロール、ピンチで 1～4 倍を連続調整し、内側のリングで移動、中央ボタンで中央に戻します。ドラッグ、左右反転、リセットにも対応します。
- ミラーは 340 × 256、400 × 320、480 × 384 から選択でき、初期値はより大きな 400 × 320 です。
- `.bar` コンポーネントに共通の `platforms` 情報と `camera-preview` 端末内カメラ権限を追加しました。メイクミラーは macOS 専用と表示され、インストールしたコミュニティコンポーネントには個別承認が必要です。
- デバイス画面の接続、権限、共有設定、ローカル共有項目を整理し、フォームの入力欄の圧迫を修正しました。Rhythm のメニューバー高さと内蔵コンポーネントの更新処理も改善しました。

### Русский

- Добавлено зеркало для строки меню macOS с живым предпросмотром локальной камеры. Закрытие панели сразу останавливает камеру; звук не записывается, кадры не сохраняются и не отправляются.
- Используется стильный двухкольцевой контрол в духе Apple TV: вращение внешнего кольца, прокрутка и щипок непрерывно меняют масштаб от 1× до 4×; внутреннее кольцо перемещает изображение, центральная кнопка возвращает его по центру. Также поддерживаются перетаскивание, горизонтальное отражение и сброс.
- Размер зеркала выбирается: 340 × 256, 400 × 320 или 480 × 384; новое значение по умолчанию — 400 × 320.
- Компоненты `.bar` получили единые метаданные `platforms` и разрешение `camera-preview` для локальной камеры. Makeup Mirror отмечен как macOS-only, а установленные компоненты сообщества требуют отдельного разрешения.
- Переработаны подключение, разрешения, настройки общего доступа и локальные мониторы на странице устройств; исправлено сжатие полей формы. Также улучшены высота меню Rhythm и обновление встроенных компонентов.

## 0.1.44

### 简体中文

- 接入 Kubai Icons 原生动态图标，覆盖侧边栏、工具栏、刷新状态、悬浮条、远程看板和 `.bar` 组件。
- 图标选择器支持线性、双色、彩色三种风格，可搜索中英文名称、分页浏览、悬停查看动画并直接保存。
- 新增 `kubai_preview` MCP 工具，可生成动态图标 GIF；`icon_catalog` 可搜索 Kubai 图标，`bar_icon_prepare` 可生成静态 PNG。
- 图标数据随应用离线内置并附带许可文件，支持系统减少动态效果和任务状态循环动画。

### English

- Added native Kubai Icons animations across navigation, toolbar, refresh status, floating bars, remote monitors and `.bar` widgets.
- The icon picker supports line, two-tone and color styles with multilingual search, pagination, hover previews and direct selection.
- Added the `kubai_preview` MCP tool for animated GIFs. `icon_catalog` can search Kubai icons and `bar_icon_prepare` can create static PNGs.
- Icon data and license notices ship offline with the app, with reduced-motion support and bounded task-state looping.

### 日本語

- Kubai Icons のネイティブ動的アイコンを、サイドバー、ツールバー、更新状態、フローティングバー、リモートモニター、`.bar` ウィジェットに追加しました。
- アイコン選択では線画、2色、カラーのスタイルを切り替え、日本語・英語の検索、ページ送り、ホバープレビュー、直接保存ができます。
- 動的 GIF を生成する `kubai_preview` MCP ツールを追加しました。`icon_catalog` で Kubai アイコンを検索でき、`bar_icon_prepare` で静止 PNG を作れます。
- アイコンデータとライセンス表示はアプリに同梱され、アニメーション低減設定とタスク状態のループ演出に対応します。

### Русский

- Добавлены нативные анимации Kubai Icons для навигации, панели инструментов, статуса обновления, плавающих панелей, удалённых мониторов и компонентов `.bar`.
- Выбор значков поддерживает линейный, двухцветный и цветной стили, поиск на китайском и английском, страницы, предпросмотр при наведении и сохранение.
- Добавлен инструмент MCP `kubai_preview` для анимированных GIF. `icon_catalog` ищет значки Kubai, а `bar_icon_prepare` создаёт статичные PNG.
- Данные значков и лицензии поставляются офлайн вместе с приложением; поддерживается уменьшение движения и ограниченные циклы статусов задач.

## 0.1.43

### 简体中文

- 新增「设备」页。macOS、Windows 和 Linux 可以开启本机共享，其他设备可搜索局域网或填写 HTTPS 地址连接。
- 将远程任务、传感器和自定义来源固定到首页、菜单栏或桌面悬浮窗。桌面端可在浏览器中预览并共享摄像头、窗口或选区的定时快照。
- 只读和操作密钥分开管理。获得操作权限后，可在任务检查点修改参数、提交确认或执行任务声明的操作。
- 新增 12 个 `monitor_*` MCP 工具和 Python 示例，支持发布任务状态、连接设备和接收操作回执。

### English

- The new Devices page lets macOS, Windows and Linux computers share monitors. Discover servers on the LAN or connect to an HTTPS address.
- Pin remote tasks, sensors and custom sources to Home, the menu bar or the desktop. Preview and share periodic snapshots of a camera, window or selected region in your desktop browser.
- Separate read and control keys let you grant view-only access or allow parameter changes and declared actions at task checkpoints.
- Added 12 `monitor_*` MCP tools and a Python example for publishing status, pairing devices and receiving control requests.

### 日本語

- 「デバイス」画面を追加しました。macOS、Windows、Linux で共有を有効にし、他の端末から LAN 内を検索するか、HTTPS アドレスを指定して接続できます。
- リモートタスク、センサー、独自のデータソースをホーム、メニューバー、デスクトップに固定できます。パソコンのブラウザーでカメラ、ウィンドウ、選択範囲をプレビューし、定期的に画像を共有できます。
- 閲覧キーと操作キーを分けました。操作権限がある場合は、タスクの確認時にパラメーターの変更や定義済みの操作を行えます。
- 状態の公開、端末の接続、操作要求の受信に使える 12 個の `monitor_*` MCP ツールと Python のサンプルを追加しました。

### Русский

- На новой странице «Устройства» можно включить общий доступ в macOS, Windows и Linux. Другие устройства могут найти сервер в локальной сети или подключиться по адресу HTTPS.
- Закрепляйте задачи, датчики и собственные источники на главной странице, в строке меню или на рабочем столе. В браузере на компьютере можно проверить изображение с камеры, окна или выбранной области и включить периодическую передачу снимков.
- Ключи чтения и управления разделены. С ключом управления можно менять параметры и подтверждать предусмотренные задачей действия в контрольных точках.
- Добавлены 12 инструментов MCP `monitor_*` и пример на Python для публикации состояния, подключения устройств и получения запросов на управление.

## 0.1.42

### 简体中文

- `.bar` 组件可以为首页单独设计卡片，菜单栏仍显示完整面板。已有组件无需修改。编辑器和 MCP 均可预览首页卡片。
- 在「组件管理」中编辑源码、权限、凭据和 Cookie，在「菜单管理」中设置显示位置、点击方式和快捷键。两处都能调整运行参数。
- 进度条支持进度未知时的动态指示，限定高度的表格可以滚动查看，图表可指定纵轴范围。
- 桌面更新说明会按界面语言显示简体中文、英语、日语或俄语，缺少翻译时回退到英语。

### English

- `.bar` widgets can now show a compact Home card and a separate menu bar panel. Existing widgets keep their current layout. Preview Home cards in the editor or via MCP.
- Edit source, permissions, credentials and cookies in Widgets. Set display locations, click behavior and shortcuts in Menu bar. Both views let you adjust live inputs.
- Progress bars can indicate work with no known end time. Tables with a height limit can scroll, and charts support a fixed Y-axis range.
- Desktop release notes follow the interface language in Simplified Chinese, English, Japanese and Russian, with English as the fallback.

### 日本語

- `.bar` ウィジェットでホーム用のカードとメニューバー用のパネルを個別に作成できます。既存のウィジェットはそのまま使えます。エディターと MCP でカードをプレビューできます。
- ソース、権限、認証情報、Cookie は「ウィジェット」で、表示場所、クリック時の動作、ショートカットは「メニューバー」で設定できます。実行時の入力値はどちらからでも変更できます。
- 完了時刻が未定の処理にも進捗表示を追加しました。高さを制限した表をスクロールでき、グラフの縦軸の範囲も指定できます。
- デスクトップの更新内容は画面の言語に合わせて簡体字中国語、英語、日本語、ロシア語で表示されます。翻訳がない場合は英語で表示されます。

### Русский

- Для виджетов `.bar` можно задать отдельную карточку на главной странице и панель в строке меню. Существующие виджеты сохранят свой вид. Карточку можно просмотреть в редакторе и через MCP.
- Исходный код, разрешения, учётные данные и файлы cookie настраиваются в разделе «Виджеты». Места отображения, действия по щелчку и сочетания клавиш доступны в разделе «Строка меню». Входные параметры можно менять в обоих разделах.
- Для задач с неизвестной длительностью появился индикатор работы. Таблицы с ограниченной высотой можно прокручивать, а для графиков можно задать диапазон по оси Y.
- Описание обновлений на компьютере отображается на языке интерфейса. Поддерживаются упрощённый китайский, английский, японский и русский. Если перевода нет, используется английский.

## 0.1.41

### 简体中文

- 组件面板支持动态高度、任务进度和本地检查点。
- 统一组件保存、停用、位置和删除逻辑，首页、菜单栏和桌面组件共享状态。
- 优化悬浮条边缘，新增社区组件分享和 Open SLUM 示例。

### English

- Adaptive Components & Local Task Progress (`src/internal/bar/task.go`, `src/internal/bar/template_task_board.go`, `src/internal/barui/render.go`, `src/internal/barui/preview.go`, `src/bar_render.go`, `src/bar_menubar.go`, `src/home.go`, `src/desktop_widget.go`):
  - `.bar` panels support declarative `minHeight`, `maxHeight` and dynamic content height, with menu-bar flyouts, home cards, desktop widgets and previews sharing the same sizing rules.
  - Added the `Task Board` component and local `task.json` / `reply.json` workflow for automatic progress, estimated step timing, manual checkpoints and editable parameters.
  - Shared component state now updates every surface together; each surface keeps its own scroll and focus state.
- Component Lifecycle & Atomic Management (`src/internal/store/store.go`, `src/internal/store/components.go`, `src/internal/mcpsvc/tools_ext.go`, `src/internal/mcpsvc/tools_bar.go`, `src/mcp_app.go`, `src/component_actions.go`):
  - Save and delete operations validate before writing and preserve user settings, custom names, Overview membership and placements unless explicitly changed.
  - Unified placement and pause semantics across menu bar, docks, shortcuts, custom home views and desktop widgets. Pausing stops instances and task watchers while retaining configuration.
  - Normalized JS menu modes and preserved script-defined click behavior; menu panels now support executable actions and submenus.
- Platform & Community Polish (`src/floating_bar.go`, `src/community_share.go`, `src/main.go`, `docs/examples/open-slum.bar`, `website/functions/api/market/[[path]].js`):
  - Refined the non-macOS floating capsule geometry and antialiasing, and unified full-page detail entry points.
  - Added `scriptboard://widget/` sharing links, community share dialogs and the Open SLUM monitoring example.

### 日本語

- コンポーネントパネルが動的高さ、タスク進捗、ローカルチェックポイントに対応しました。
- 保存、停止、配置、削除を統一し、ホーム、メニューバー、デスクトップで状態を共有します。
- フローティングバーの縁を改善し、コミュニティ共有と Open SLUM サンプルを追加しました。

### Русский

- Панели компонентов поддерживают динамическую высоту, прогресс задач и локальные контрольные точки.
- Сохранение, приостановка, размещение и удаление унифицированы; состояние синхронизируется между Home, меню и рабочим столом.
- Улучшены края плавающей панели, добавлены обмен компонентами и пример Open SLUM.

## 0.1.40

- Component Hot-Reload & Theme Stability (`src/editor.go`, `src/bar_view.go`, `src/bar_manager.go`, `src/floating_bar.go`, `src/mcp_app.go`, `src/internal/bar/runtime.go`, `src/mcp_app_bar_test.go`):
  - **Isolated Editor Draft Previews**: Added `barEditorSnapshot` and `editorBase` tracking so opening or editing a `.bar` component in `/edit/<id>` no longer replaces the live menu bar runtime in `a.barInsts` when `a.draft` differs from the saved store (including after MCP `bar_save` updates), eliminating the `retireBar` <-> `ensureBarInstance` infinite rebuild loop.
  - **Live Surface Theme Lock & Clean Reactivity**: Prevented `SetTheme` (in-app preview override or light-mode views) from ping-ponging against `SetAppearance` on active `material="hud"` flyouts, desktop widgets, or floating bars. Removed view-time `bumpBarFor` mutation from `ensureBarInstance`, guarded stale `OnUpdate` callbacks, used atomic `CompareAndSwap` consumption for `renderQueued`, and made `menubar_show` snapshots quiet (`postQuiet`).

## 0.1.39

- Component Stability (`src/internal/bar/runtime.go`, `src/internal/bar/vdom.go`, `src/bar_manager.go`, `src/bar_menubar.go`, `src/internal/bar/stability_test.go`):
  - Coalesced queued component refreshes so a burst of 50 requests runs one latest update instead of replaying every intermediate request. Pending input changes now use the newest values, and stale action callbacks cannot trigger a control after the component was replaced or retired.
  - Unified component source replacement, tray/flyout cleanup and action dispatch through one lifecycle path, removing the old source-signature cache and repeated wrapper calls.
- Interactive Components & Cookie Sessions (`src/internal/barui/fields.go`, `src/internal/bar/table.go`, `src/internal/bar/template_focus_plan.go`, `src/component_caps.go`, `src/bar_view.go`):
  - Added stable multi-line text, number, select, checkbox, slider and sortable table controls to `.bar` components and preserved focus across redraws.
  - Cookie management now appears only for cookie credentials, `$metrix.cookies`, explicit cookie declarations or existing session data; ordinary network and API-key-only components stay clean.
- MCP Component Control (`src/internal/mcpsvc/tools_bar.go`, `src/internal/mcpsvc/bar_interactions.go`, `src/internal/mcpsvc/bar_guide.go`):
  - Added `bar_inputs_set`, `menubar_action`, `component_notify`, multi-step sandbox actions and live action discovery, with tests for permission boundaries and notification simulation.

## 0.1.38

- Unified Component Actions (`src/component_actions.go`, `src/topbar.go`, `src/bar_view.go`, `src/home.go`, `src/kit.go`, `src/menubar.go`, `src/chrome.go`, `src/editor.go`, `src/editor_phone.go`, `src/plugin_spec.go`, `src/table_app.go`, `src/nav.go`, `src/i18n_en.go`, `src/i18n_ja.go`, `src/i18n_ru.go`, `src/component_actions_test.go`):
  - **One Delete Flow**: Deleting a component from the editor, its Home card, the menu manager rail or the top bar now opens the same confirmation dialog, which names the component and what goes with it (menu bar icon, places, Home card, local data). The old "click the same button a second time" confirm, which differed page by page, is gone; built-in components offer Restore instead of Delete.
  - **One Menu Bar Switch**: `componentInMenuBar` / `setComponentInMenuBar` give `.bar` components and scripts the same wording and state in the card menu, the top bar pill (`菜单栏` / `不在菜单栏`) and the rail, and turning it on for a stopped `.bar` component also starts it, so the switch the user flips actually shows something.
  - **Shared ⋯ Menu, Right-Click & Places**: `componentMoreItems` backs the top bar's more menu, the rail's new right-click menu and the `.bar` card menu, so exporting (a `.bar` source or a script) and deleting sit in the same place with the same labels. Rail dots now name the places a component takes on hover, the placement fields moved under `更多位置` (`More places`), stopped components say why their places are paused, and the rail explains why a script without `menubar: true` is not listed.
- Menubar Page Scroll (`src/internal/bar/uikit.go`, `src/internal/barui/render.go`, `src/bar_menubar.go`, `src/bar_render.go`, `src/desktop_widget.go`, `src/bar_nav_scroll_test.go`):
  - **One Scroll Position Per `$ui.navStack` Page**: `$ui.navStack` now stamps a `pageKey` on its root, and `barui.RenderOptions.PageKey` / `barFlyoutScrollKey` scope every tracked scroll state (the flyout's outer scroll, a `stableSize` panel's scroll, inner `Scroll` nodes, the desktop widget) to that page, so a Menubar sub page opens at its own top instead of inheriting the list's offset, scrolling one page no longer moves the other, and going back restores the page's own position. Panels without `$ui.navStack` keep their previous keys and behaviour.
- Rhythm HUD & Declarative Motion (`src/internal/bar/template_rhythm.go`, `src/internal/barui/render.go`, `src/internal/barui/icons.go`, `src/internal/barui/rhythm_test.go`):
  - **Surface & Motion Props**: `.bar` boxes and rows can now declare `gradient` (from/to/angle with stops and oklab interpolation), `borderGradient`, per-side `borderWidth`, `hover` / `pressed` poses (background, border color, scale, y, opacity) and `animate` presets (`snappy` / `smooth` / `bouncy`, or an explicit duration), so a component expresses depth and tactile press feedback without host code.
  - **Obsidian Rhythm Panel**: The water & standing tracker's menu bar panel is rebuilt on those props — translucent obsidian gradient with a specular hairline rim, dual concentric ring tiles with segmented cup/stand tracks, spring press feedback, a tabular 7-day cadence strip and a compact last-action line, with the 7/14/30-day curves, month calendar and daily log unchanged on the detail page.

## 0.1.37

- Menubar Scroll Preservation & Per-Component Reactivity (`src/bar_menubar.go`, `src/internal/barui/render.go`, `src/desktop_widget.go`, `src/reactivity.go`, `src/app.go`, `src/bar_scroll_preservation_test.go`):
  - **Persistent Outer ScrollView & `TrackScroll`**: Hoisted the Menubar flyout's outer `ui.ScrollView()` outside the inner content `ui.Dynamic` via `ui.DynamicOn` and attached persistent `ScrollState` across `barFlyoutView`, `barui.RenderPanel` (`stableSize`), and `desktopWidgetView`, preventing long Menubar panels from jumping back to the top on refreshes.
  - **Per-Component Bar Signals & Quiet Schedulers**: Isolated `.bar` flyout and preview stage reactivity with `barItemRevs` / `postBarFor` / `trackBarComponentUI(id)`, switched idle `barLoop` and `menuBarLoop` checks to `postQuiet`, and removed vibrancy ping-pong calls in docked/floating bar views.
- Automatic Network Debug Logs & True Manual Live Refresh (`src/internal/bar/runtime.go`, `src/bar_manager.go`, `src/bar_view.go`, `src/internal/engine/fetch.go`, `docs/examples/magpie-quotas.bar`, `src/bar_magpie_refresh_logs_test.go`):
  - **Automatic Request & Error Logging**: Added sanitized HTTP transport and permission-block logging to `.bar` runtimes and source fetch logging (plus cache-fallback log preservation) to `.js` scripts so fetch failures always surface in `调试日志` even when scripts catch errors internally. Fixed `engine.doRequest` to retain the primary URL's error rather than overwriting it with malformed fallback parse errors.
  - **True Manual Live Refresh**: Added `Instance.RefreshManual()` (`env.manual = true`), monotonic `RefreshSeq` completion tracking, `pendingManual` queueing, 25s `.bar` fetch timeout, `ActionID` inclusion in tray `menuSig`, and updated `magpie-quotas.bar` (`v1.0.2`) so clicking any Refresh button forces a real live `/v1/magpie/quotas` fetch with `Cache-Control: no-cache` instead of returning `?kept=1` snapshots.

## 0.1.36

- Menubar Settings Stability & `SetTheme` Isolation (`src/vars_app.go`, `src/bar_view.go`, `src/internal/bar/runtime.go`, `src/bar_controls_debug_test.go`):
  - **Persistent Select & Switch Bindings**: Replaced rebuilding `ui.Dynamic(a.trackBarUI)` wrappers in `barPlacementSection`, `scriptMenuPlacementSection`, `barInputsSection` (`select`/`boolean`), and `varRow` option pickers with `boundSelect` / `boundSwitch` (`ui.Watch`-synced signals) and structural `ui.DynamicOn` splits so background `.bar` refreshes cannot close open dropdowns or cancel switch clicks.
  - **Preview Theme Isolation**: Added `Instance.SetTheme` and switched `barSnapshotForTheme` to preserve `vibrancy`, stopping `SetAppearance` update loops when Menubar flyouts or desktop widgets are active.
- Menubar Debug Logs & Detailed `fetch` Errors (`src/bar_view.go`, `src/internal/bar/runtime.go`, `docs/examples/magpie-quotas.bar`, `docs/examples/magpie-quotas.js`):
  - **Debug Logs Inspector Card**: Added collapsible `调试日志` (`Debug logs`) section in Menubar views displaying runtime/network error details (`snap.Error`, `st.err`, refresh errors, `[error]` log lines), captured `$metrix.log` / `console` / `log` entries, and Copy / Clear / Retry actions.
  - **Root-Cause Error Unwrapping**: `extractJSError` and `magpie-quotas.bar` now unwrap `Error.cause` (e.g. `offline mode is enabled`, `network origin`, `ECONNREFUSED`) instead of hiding behind generic `fetch failed`.

## 0.1.35

- Stable Input Focus While Editing Component Parameters (`src/vars_app.go`, `src/bar_view.go`, `src/editor.go`, `src/bar_manager.go`, `src/app.go`, `src/bar_inputs_focus_test.go`):
  - **Persistent Draft Signals & Isolated Splits**: `.bar` `<inputs>`, `.js` `vars`, and Cookie input fields keep persistent draft signals, toggle the Apply button in-place without calling `a.bump()` per keystroke, and isolate input sections from background component refreshes across `/bar` and `/edit`.
- Magpie Monitor Widgets & Wildcard Network Permissions (`docs/examples/magpie-quotas.bar`, `docs/examples/magpie-quotas.js`, `src/internal/bar/parse.go`, `src/internal/barui/magpie_quotas_test.go`):
  - **Magpie Quota Monitors**: Added `.bar` and `.js` Magpie provider quota monitors with local and remote gateway URL/key inputs, pool drill-down, and 7-day trend chart.
  - **Wildcard Scheme Origins**: `.bar` `<network>` permissions now support `http://*` and `https://*` alongside exact/wildcard host patterns.
- Community Market `README.md` Support (`website/functions/api/market/[[path]].js`, `src/internal/community/client.go`, `src/internal/community/package.go`):
  - Generates and preserves `README.md` when publishing or packaging community widgets.
- Rhythm & Desktop Widget Refinements (`src/internal/bar/template_rhythm.go`, `src/bar_menubar.go`, `src/floating_bar.go`, `README.ru.md`):
  - Includes water/stand rhythm tracker updates, Douban poster/UI polish, and Russian README translation.

## 0.1.34

- Stable Panel Size for Refresh (`src/internal/barui/render.go`, `src/bar_menubar.go`, `src/floating_bar.go`, `src/internal/bar/uikit.go`):
  - **Declarative `stableSize`**: A `.bar` panel can declare `preferredHeight` + `stableSize: true`; the host fills that height and scrolls overflow, so refreshing data or switching pages cannot resize the menu.
  - Applied to the menu bar flyout, desktop floating capsule, home card renderer, and `$ui.navStack`; previews and MCP use the same size hints.
  - The Douban Daily Poster now stays at `336×464` across refresh and poster changes.
- Image Crossfades (`src/internal/barui/image.go`):
  - Images crossfade over 220 ms when their `src` changes; the previous picture stays visible until the replacement decodes, avoiding placeholder flashes.
  - `fadeMs` tunes the duration; `contentTransition: false` / `noTransition: true` disables it. Stable image `key` props keep each fade in the correct slot.
- MCP & Docs (`src/internal/mcpsvc/tools_bar.go`, `src/internal/mcpsvc/bar_guide.go`, `docs/bar-design-guide.md`):
  - `bar_check` / `bar_run` / `bar_preview` report `panelSize { width, height, stable }`; stable panels preview at their declared fixed height.
  - Documents the stable-size contract and image transition options.
- Community: Updated `douban-daily-poster` to 1.0.1 with the stable panel and crossfade fixes.

## 0.1.33

- Monochrome Template Tray Icons (`src/internal/barui/tray_icon.go`, `src/bar_menubar.go`, `src/floating_bar.go`, `src/bar_view.go`, `src/community.go`, `src/component_caps.go`, `src/bar_manager.go`):
  - **Four Tray Icon Formats**: `tray.icon` now accepts Lucide names, inline SVG, raster/SVG data URLs, and remote image URLs, rendered to a 36px Retina menubar PNG.
  - **macOS Monochrome Template**: `iconTemplate: true` converts any source into an alpha mask that automatically follows light/dark menubar tinting; opaque logos (JPEG or solid-background PNG) are keyed against their corner background tone.
  - **Async Remote Icons**: Remote icons load through the existing RAM + disk image cache without blocking the UI, with fallback to the manifest icon while loading or on failure.
  - Applied consistently to the native menu bar, desktop floating capsule, in-app `.bar` stage previews, and community sandbox previews. The Douban Daily Poster now ships a custom template SVG tray glyph.
- MCP Icon Tooling & Guides (`src/internal/mcpsvc/tools_bar.go`, `src/internal/mcpsvc/bar_guide.go`, `src/internal/mcpsvc/guide.go`, `docs/bar-design-guide.md`):
  - New `bar_icon_prepare` converts a Lucide name, inline SVG, local file, remote URL, or data URL into a Retina PNG data URL plus a visual preview file.
  - `bar_check` / `bar_run` report `trayIcon` kind, template, source, and validity; `bar_preview` writes `trayIconPath` and audits icon rendering.
  - Documents the four tray icon formats, monochrome conversion rules, and the icon MCP workflow.
- Community Market: Published `douban-daily-poster` 1.0.0 with Light/Dark previews and changelog.

## 0.1.32

- Async Remote Images & Douban Daily Poster `.bar` Component (`src/internal/barui/image.go`, `src/internal/bar/template_douban_poster.go`, `docs/examples/douban-daily-poster.bar`, `src/bar_render.go`):
  - **Non-Blocking Multi-Tier Image Cache for `.bar` Popovers**: Enables `<Image src="https://...">` in menu bar dropdowns, floating bars, desktop widgets, and previews with zero UI-thread blocking, 4-worker concurrency limit, automatic cancellation on unmount/rapid switching, in-flight deduplication, 24 MiB / 64-entry scaled RAM LRU cache, 7-day atomic disk cache with offline fallback, and `Referer` / custom header support (auto-injecting Douban CDN Referer).
  - **Douban Daily Poster (`douban-daily-poster`)**: New built-in `.bar` template and importable example showing live Douban movie poster covers, ratings, quotes, and synopses across Top 250, Hidden Gems, and Trending pools, with category switching, prev/next/random poster controls, and a full detail drill-down page.
- Scroll Position Preservation Across Component Pages (`src/app.go`, `src/kit.go`, `src/pagewidth.go`, `src/editor.go`, `src/editor_phone.go`, `src/bar_view.go`, `src/fullview.go`, `src/home.go`, `src/community.go`):
  - **Persistent `ui.ScrollState` Tracking**: Preserves user scroll offset across reactive state bumps and live data refreshes on `/edit`, `/bar`, `/full`, `/community`, `/feeds`, `/commands`, `/credentials`, and `/settings` pages instead of snapping back to top.
- Desktop Widgets & Multilingual UI (`src/desktop_widget.go`, `src/internal/mcpsvc/tools_desktop.go`, `src/i18n_ja.go`, `src/i18n_ru.go`):
  - **Pinned `.bar` Desktop Widgets**: Adds desktop widget pinning, glass/vibrancy/paper material support, MCP management tools, and `agy-resets-desktop` / anime `.bar` templates.
  - **Japanese & Russian UI**: Adds full Japanese and Russian localizations with English fallback across app chrome, calendar, and built-in scripts.

## 0.1.31

- MyGo 1.0 (`v1.0.0-beta.4`) Retained UI Migration & Cleanup (`go.mod`, `src/`, `src/internal/`):
  - **Retained Reactive UI**: Migrates all desktop, mobile, menu bar, community, and settings views to MyGo `v1.0.0-beta.4` retained reactive primitives (`ui.Dynamic`, `ui.DynamicOn`, `ui.For`, `ui.Watch`, `ui.Signal`, `style.Dynamic`, `mobile.Zoomable`, `mobile.ActionSheet`), achieving zero-allocation steady frames (`~2.5 µs/frame`, `0 B/op`).
  - **Zero `lobe-mygo` Dependency**: Replaces external `github.com/lobehub/lobe-mygo` helpers with native MyGo 1.0 primitives and local Lucide icon helpers (`src/lucide_icons.go`), passing `go tool mygo vet .` with zero issues.
  - **Layout, Drag & Concurrency Stability**: Preserves card corner resize drag identity across size classes via keyed `ui.For` slots (`src/layout.go`), protects editor route drafts from redundant reloads (`src/topbar.go`), eliminates untracked signal reads (`src/kit.go`), and safely marshals headless background callbacks in test runs (`src/app.go`, `src/reactivity.go`).

## 0.1.30

- Mobile Layout & Touch Polish (`src/quick.go`, `src/kit.go`, `src/home.go`, `src/home_views.go`, `src/settings.go`, `src/community.go`, `src/fullview.go`, `src/pagewidth.go`, `src/nav.go`):
  - **Quick-Entry Alignment on Phone Cards**: Introduces compact `numberInputCompact` (`NoControls: true`) for narrow two-column cards so quick-entry inputs and `记录` buttons never overlap.
  - **Compressed Mobile Masthead & Scrollable Strips**: Condenses the phone Home header into two clean rows with horizontally scrollable view tabs (`Scrollbars(false)`), removes desktop scrollbar thumbs from mobile Settings/Community strips, fixes narrow card title width calculation when no delta chip is shown, and prevents touch hover toolbars from covering narrow card headers/chips.
  - **Refined Modals & Full View**: Improves mobile View Editor search/action layout, Community detail tab scrolling, Full View hero spacing, and bottom tab bar stable keys.
- Mobile Performance, Memory & Battery (`src/app.go`, `src/mobile.go`, `src/images_ui.go`, `src/icons.go`, `src/bar_manager.go`, `src/live_app.go`, `src/feeds.go`, `src/layout.go`, `src/table_app.go`):
  - **Zero-Allocation Frame Hot Paths**: Eliminates per-frame multi-KB JS source key concatenations in `metaOf`, caches `barIconName` via `hasIcon` (28.6× speedup, 0 allocs), adds zero-alloc fast paths for `runKey`/`viewOf`/`orderedHome`, and skips desktop dock scanning on mobile/compact screens.
  - **Background Pause & Desktop-Loop Suppression**: Pauses `liveLoop`/`feedLoop`/`barLoop` while hidden/backgrounded (`Window.OnHide`/`OnShow`, `Power.OnResume`) and skips desktop-only plugin/command/menubar background loops on mobile.
  - **Bounded LRU Bitmap Cache & Low-Memory Eviction**: Uses mobile-scaled decode targets (`640px` cards / `1440px` gallery), caps decoded bitmaps with a 24-entry mobile LRU cache, offloads image decoding off the UI thread in live windows, and wires `App.OnMemoryWarning` to release cached bitmaps/previews cleanly.
- Release Pipeline Reliability (`.github/workflows/release.yml`):
  - **Upload Race Retry**: Adds jittered retry around `mygo build -upload` to recover cleanly from concurrent GitHub Release `SHA256SUMS` asset updates.

## 0.1.29

- Community Marketplace Offline Snapshots, Previews & Bundles (`src/community.go`, `src/community_preview.go`, `src/internal/community/`, `website/functions/api/market/[[path]].js`):
  - **Embedded Offline Snapshot (`snapshot.zip`)**: Bundles compressed Light/Dark JPEG previews, `CHANGELOG.md`, and `mock.json` for community widgets so Community Market browsing and previews work immediately even offline (including `AgyResets`).
  - **Hybrid Folder & `.zip` Widget Bundles**: Adds `PackWidgetZip` / `UnpackWidgetZip` support, changelog display on detail pages, and fixed detail sandbox rendering with live mock data & language context.
- Home Edit-Mode Alignment, Dashed Borders & NetProbe Persistence (`src/home.go`, `src/layout.go`, `src/netprobe_app.go`, `src/app.go`):
  - **Unified Card Heights & Magnetic Snapping**: Aligns quick-entry input cards (e.g. Weight / Volume) with standard cards on the exact same `heightStep` grid and adds sibling-height magnetic snapping (`±10` DIP) during resize.
  - **Clean Dashed-Border Edit Chrome**: Replaces boxed resize arrows with a unified `1px` dashed outline (zero layout shift), minimal unboxed corner L-arc grip, and compact circular remove badge.
  - **NetProbe Disk Cache & Offline Fallback**: Persists `ip-dashboard` probe results under `<dataDir>/cache/` and seeds fallback sample telemetry on first boot or offline startup instead of showing an empty "No data" block.
- 100x+ Core Performance Optimizations (`src/internal/community/snapshot.go`, `src/internal/cache/cache.go`, `src/internal/barui/qrcode.go`, `src/internal/engine/engine.go`, `src/internal/calendar/lunar.go`):
  - **Hot-Path Memoization & O(1) Indexing**: Adds `sync.Once` + O(1) map indexing for embedded market snapshots, incremental size tracking + O(1) pruning + read-through memory cache in `cache.Store`, `encodeQR` memoization, immutable `CompileLang` script caching, and binary-search + 512-day cached lunar/holiday lookups (verified with benchmarks).
- Cross-Platform Built-In `net-wifi` Upgrade (`src/commands.go`, `src/internal/cmdrun/builtin_wifi.go`, `src/internal/cmdrun/exec.go`):
  - **macOS `scutil` Fallback & Windows Support**: Adds macOS `scutil` `CachedScanRecord` SSID extraction when macOS redacts SSIDs, native Windows PowerShell `netsh wlan` inspection, and automatic upgrade for unmodified built-in `net-wifi` entries.

## 0.1.28

- Home Bottom-Row Resizable Widths (`src/layout.go`, `src/home_layout_test.go`, `src/responsive_test.go`, `src/card_layout_test.go`):
  - **Preserve Trailing Card Widths**: Updates `packRows()` so non-last rows continue filling trailing gaps while the bottom row preserves each card's own column span, allowing trailing widgets to be freely resized via corner drag or size menu instead of being forced to full row width.
- Component Directory Grid Alignment (`src/editor.go`):
  - **Equal-Width Directory Cards**: Applies `Shrink(1).Basis(0).MinWidth(0)` to component directory grid cards and spacers so multi-column cards stay evenly sized without text overflow.
- Community Examples & Tests (`docs/examples/agy-resets.bar`, `docs/examples/agy-resets.js`, `src/internal/barui/agy_resets_test.go`):
  - **AgyResets Reference Widgets**: Adds Apple Native Glass `.bar` (26-week color-coded heatmap + `$ui.navStack` timeline/detail drill-down) and cross-platform `.js` card examples with automated check and preview tests.

## 0.1.27

- Home Multi-View & Layout State Structural Refactoring (`src/app.go`, `src/home.go`, `src/home_views.go`, `src/home_overlays.go`, `src/layout.go`, `src/pagewidth.go`):
  - **Split UI Persistence vs Script Invalidation**: Adds `persistSettings()` for layout, view/preset switching, sidebar collapse, floating bar positioning, legend toggles, and UI-only preferences so switching views or resizing cards never drops cached script runs (`saveSettings()` remains reserved for execution-affecting settings).
  - **Cross-Window & Dock Width Isolation**: Eliminates the shared global `capNow` race between the main window and standalone settings window, computes `contentW()` directly per route while deducting desktop left/right dock widths (`dockInsets()`), and adapts mobile edit-mode floating pill offsets to `c.SafeArea()`.
  - **Multi-View Lifecycle & Cleanups**: Prevents custom view card resizing/resetting from polluting Overview legacy `CardBoxes`, keeps new/duplicated/imported widgets synced to the active custom view, and purges stale view references, layout boxes, menus, and animation ticks (`clearScriptTicks`) on component deletion.
- Unified Workspace Overlays & Feedback (`src/nav.go`, `src/bar_view.go`, `src/bar_manager.go`, `src/quick.go`, `src/transfer.go`, `src/live_app.go`):
  - **Unified Toast & Overlay Hygiene**: Routes Home quick-entry, remove-from-view, and Home import feedback through `pushToast()` without leaking `a.status` across routes; replaces package-global `barMoreOpen` with `PopoverBase`, upgrades `barShortcutOverlay` to `ui.DialogBase`, consolidates `.bar` snapshots via `barSnapshotForTheme()`, and collects docked bar groups in a single pass (`collectDockGroups()`).
- Curated Core Built-In Set (`src/internal/engine/builtins.go`, `src/app.go`):
  - **Streamlined First-Run Dashboard**: Marks secondary showcase scripts as optional bundled built-ins while keeping them available for existing installs, restoration, and targeted tests.

## 0.1.26

- Built-In Read-Only `net-wifi` Command (`src/internal/cmdrun/builtin_wifi.go`, `src/internal/cmdrun/builtin_ping.go`, `src/internal/cmdrun/exec.go`, `src/commands.go`, `src/i18n_en.go`):
  - **Cross-Platform Local Wi-Fi Inspection**: Adds a trusted, read-only built-in `net-wifi` command that inspects SSID, LAN IP, gateway, subnet mask, DNS, MAC, PHY standard, band/channel, RSSI, transmit rate, security mode, and DHCP lease without ever reading keychain passwords.
- Offline Native `QRCode` & `StampCard` `.bar` VDOM Primitives (`src/internal/barui/qrcode.go`, `src/internal/barui/stampcard.go`, `src/internal/barui/render.go`, `src/internal/bar/uikit.go`, `src/internal/mcpsvc/tools_ext.go`):
  - **Pure-Go Offline `QRCode` (`$ui.qrCode`)**: Implements an ISO/IEC 18004 Byte-mode QR encoder (V1–V10, UTF-8, EC L/M, inverted mode, pixel-aligned Skia rendering) with zero external dependencies.
  - **Archival `StampCard` (`$ui.stampCard`)**: Renders serrated postage-stamp / passport-visa silhouettes with monochrome hexagonal guilloché security contour lines that adapt automatically to Light & Dark themes.
- Passport-Style `wifi-permit` `.bar` Template & Example (`src/internal/bar/templates.go`, `docs/examples/wifi-permit.bar`):
  - **Scannable Plain-Text & Wi-Fi Join QR Permit**: Showcases the new primitives with a monochrome `ENTRY PERMISSION` Wi-Fi card featuring dynamic signal flag bars, bilingual network telemetry, gateway stamp box, and one-click toggle between structured plain-text QR and standard `WIFI:` join QR.

## 0.1.25

- Main Interface Interaction & Visual Upgrade (`src/home.go`, `src/home_views.go`, `src/home_overlays.go`, `src/card_cover.go`, `src/fullview.go`, `src/kit.go`, `src/chrome.go`, `src/nav.go`):
  - **Eliminated Top-Expanding Panels**: Replaces inline top-expanding view editors and edit-mode top banners with centered Paper & Ink floating modals (`paperModal`) and a non-shifting bottom floating edit bar (`homeEditFloatingBar`).
  - **Multi-Modal Card Viewing & Unified Actions**: Adds a centered floating large preview modal (`homePreviewModal` / `barPreviewModal`) for both `.js` and `.bar` Home cards (triggered via the unified `24×24` `悬浮大图预览` button or context/more menu) alongside one-click `新页面打开` full-page navigation, plus unified `28px` top-bar control baselines and `24×24` card hover action capsules.
  - **Dual-Trigger `+` Menu & Canvas Context Menu**: Clicking or right-clicking the top-bar `+` button opens a unified Paper & Ink action menu (`新建视图`, `管理当前视图组件`, `新建脚本组件`, `新建数据表`, `导入脚本 / .bar`, `去社区市场`); right-clicking empty Home canvas space offers quick view/layout/refresh actions.
- Dedicated Community Marketplace Pages & Local Preview Sandbox (`src/community.go`, `src/community_preview.go`, `src/internal/community/client.go`, `website/functions/api/market/`):
  - **Dedicated Detail & Zero-Login Publish Routes**: Moves community widget details (`/community/{id}`) and zero-login publishing (`/community/publish`) onto full dedicated pages with isolated live sandboxes, Light/Dark local autonomous preview caching, permission inspection, and unified non-intrusive toast notifications.

## 0.1.24

- Zero-Login Open GitHub Widget Marketplace (`src/community.go`, `src/internal/community/`, `src/chrome.go`, `src/settings.go`, `website/functions/api/market/`):
  - **Open GitHub Registry (`mcxen/ScriptBoard-Market`)**: Replaces D1/login/admin moderation with a transparent public GitHub widget repository + stateless Cloudflare Pages Function gateway (`https://scriptboard.pages.dev/api/market/*`) for instant zero-login direct publishing (`.js` & `.bar`) with atomic commits, permission detection, SHA-256 checksums, and optional PR mode toggle.
  - **Marketplace UX Upgrade**: Adds search, kind (`.js` / `.bar`) and category filters, inline source & permission review drawer (highlighting local Shell/File capabilities), in-place install & update without duplication, and zero-login direct publish with local widget quick-fill.
- Menu Bar Multi-Level Navigation & Native Vector `WorldMap` (`src/internal/bar/uikit.go`, `src/internal/bar/templates.go`, `src/internal/barui/worldmap.go`, `src/bar_display.go`, `src/floating_bar.go`, `src/internal/mcpsvc/`):
  - **Reusable `$ui` NavStack Abstraction**: Adds `$ui.createNav`, `$ui.navStack`, `$ui.navBar`, and `$ui.navRow` for multi-level drill-down inside menu bar panels, with layered `Escape` / `Back` shortcut handling that pops sub-pages before closing the flyout.
  - **Offline Vector `WorldMap` Node & `world-clock-map` Template**: Adds native Skia-rendered `WorldMap` VDOM node with real-time solar day/night terminator, subsolar point, crosshairs, geodesic arcs, and clickable city pins (`onSelect`), showcased by the new `world-clock-map` `.bar` template.
- Component Detail Icon Toolbar & Mac OS 9 Platinum Overhaul (`src/chrome.go`, `src/editor.go`, `src/skin_mac9.go`, `src/kit.go`, `src/progress_view.go`, `src/card_cover.go`, `src/calendar_view.go`, `src/widgets_view.go`):
  - **Top-Right Lucide Toolbar**: Moves component detail actions (Run/Refresh, Duplicate, Export, Restore, Reset Data, Delete, Save) to compact top-right Lucide icon buttons and collapses secondary layout/advanced sections.
  - **Unified Mac OS 9 Platinum Chrome & Widgets**: Unifies Mac OS 9 top control bar and Finder sidebar without duplicate bars or nested framing, and adapts progress bars, chips, cover cards, calendar cells, and countdown badges to crisp square Platinum geometry.

## 0.1.23

- Unified Component Cookie Sessions & Editor Context Menu (`src/app.go`, `src/bar_manager.go`, `src/bar_view.go`, `src/editor.go`):
  - **Component Manager Right-Click Menu**: Adds `editorCardContextMenu` to Component Manager gallery cards with quick actions for Edit, Edit Source, Show on Home, Menu Bar toggle, Configure in Menu Bar Manager, Duplicate, Export, Restore, and Delete.
  - **Unified Cookie Sessions Across Scripts & `.bar`**: Extends persistent `CookieJar` management (`componentCookiesSection`) and automatic runtime `Cookie` header injection to regular JS scripts in addition to `.bar` components, with live refresh on import/clear.
- Home Edit Mode Top Toolbar & Floating Bar (`src/chrome.go`, `src/home.go`, `src/floating_bar.go`, `src/menubar.go`, `src/bar_menubar.go`):
  - **Streamlined Edit Controls**: Moves `+ Add widget` and `Reset preset` (`重置本尺寸`) directly into the top Home toolbar during layout edit mode and removes redundant buttons from the bottom hint bar.
  - **Floating Bar & Polish**: Adds floating bar support (`src/floating_bar.go`), refines `gold-kv` and fetch handling, and removes card 3D hover tilt in favor of crisp flat Paper & Ink framing.

## 0.1.22

- Generalized Widget Interactions & 3D Touch Cards (`src/internal/engine/engine.go`, `src/card_interactions.go`, `src/card_3d.go`, `src/home.go`, `src/images_ui.go`, `src/internal/engine/scripts/bing.js`):
  - **Declarative Actions, Progress & Drag-to-Turn Pager**: Extends `engine.Result` with generic `actions` (`CardAction`), `pager` (`Pager` with clickable progress dots/bar and horizontal swipe/drag page turning), and host-managed `ctx.page`, removing hardcoded wallpaper button logic in favor of declarative `bing.js` v1.2.0.
  - **3D Hover Tilt & iOS Tactile Shadows**: Adds smooth `mygo@v0.10.0` `Perspective` / `RotateX` / `RotateY` hover tilt, `0.98x` tactile press scale, and directional dynamic shadows with top rim highlight on Home cards.
- Unified Component Capabilities, Dual Preview & Platform Abstractions (`src/component_caps.go`, `src/widget_registry.go`, `src/editor.go`, `src/bar_view.go`, `src/internal/engine/scripts/gold-kv.js`, `src/internal/engine/scripts/fx.js`):
  - **Dual-Surface Widgets & Live Editor Dual Preview**: Upgrades `gold-kv` (`v1.2.0`) and `fx` (Live FX) with Menubar support, adds unified `capabilitiesOf` / `resolveScriptMenuBar` fault-tolerant tray normalization, and adds a simultaneous `双览` (`Both`) Home-card + Menu-bar preview mode alongside simulated OS tray pills in both script and `.bar` editors.
  - **First-Class Platform Metadata & Deduplication**: Promotes `meta().category` and `meta().defaultSize` to first-class script capabilities (removing hardcoded built-in size/ID switches), unifies `isSelfHeroResult` in `widget_registry.go`, and adopts `mygo@v0.10.0` `ui.Split` / `ui.SplitPercent`, `ui.CollapsibleBase`, and `c.Toast` across Component and Menu Bar Managers.

## 0.1.21

- Built-in Component Streamlining & Settings Cleanup (`src/app.go`, `src/settings.go`, `src/bar_manager.go`, `src/internal/engine/builtins.go`):
  - **Built-in Cleanup**: Removes redundant and niche built-in scripts (`goldacc-kv`, `fxcny-table`, `cnwx-kv`, `weight-contrib`, `ai-claude-neon`, `ai-balance-neon`) and `sb-weather`, registering SHA-256 fingerprints in `retiredBuiltins` to clean up unmodified legacy copies automatically.
  - **Settings Streamlining**: Removes component-coupled settings (`AI 用量` tab and `体重单位` row) from Settings, keeping global appearance, data, data sources, MCP, community, and about tabs focused.
- Categorized Component Manager & Collapsible Inspector Controls (`src/editor.go`, `src/editor_phone.go`, `src/bar_view.go`, `src/nav.go`):
  - **Component Manager Categories & Toolbar Consolidation**: Groups components by domain/origin (`自定义与插件`, `金融行情`, `生活与天气`, `网络与监控`, `数据表`) with collapsible sections across desktop and mobile, and tucks secondary editor actions (`复制`, `还原`, `导出`, `重置数据`, `删除`) under `更多操作`.
  - **Menu Bar Manager Consolidation**: Groups the left rail into `.bar 组件` and `脚本菜单` collapsible sections, tucks secondary dock placements (`左侧栏`, `右侧栏`, `底部侧栏`, `快捷键`) under `侧栏与快捷键`, and collapses `来源` cards by default.
  - **Navigation & Image Polish**: Prevents redundant route-change re-selection jitter (`editorRouteID` / `barRouteID`), ellipsizes overflowing card headlines, and applies ImgBot lossless PNG optimizations.

## 0.1.20

- Ego Browser Cookie Sync & End-to-End Cancellation (`src/internal/cred`, `src/internal/mcpsvc`, `/credentials`, `.bar` inspector):
  - **Reliable Ego Browser Cookie Extraction**: Rewrites the `ego-browser nodejs` script to create an isolated `taskSpace`, call `page.cdp("Network.getCookies" / "Network.getAllCookies")`, embed target URLs and cookie allowlists directly via JSON literals instead of uninherited `process.env` variables, parse stdout via `__SB_EGO_COOKIES__:` markers cleanly, clean up via `task.finish({ keep: [] })` in `finally`, use a 30s default timeout (`timeoutSec` up to `120` in `cred_sync_cdp`), preserve real Ego error diagnostics (removing silent `127.0.0.1:9222` masking and unexpected `WebView` fallbacks), and match explicitly requested SSO cookies across sibling auth domains.
  - **Full Cancellation & UI Stop Controls**: Adds `Manager.Cancel(id)`, `Manager.CancelAll()`, `Manager.IsAuthenticating(id)`, and tracked `Manager.SyncCookies`; propagates HTTP `/mcp` request cancellation (`Server.HandleContext`) cleanly into CDP WebSockets (`context.AfterFunc`) and Ego subprocesses (`WaitDelay`); adds the `cred_cancel` MCP tool with `ReadOnly` guards; adds **"终止"** / **Stop** controls on `/credentials` cards, handoff banners, and `.bar` inspector rows (for both UI- and MCP-initiated syncs); and guards `onCredentialUpdated` against triggering 401 refresh loops before credentials become ready.
- Multi-View Home, Fused macOS Title Bar & Per-Size Layout Memory (`src/home.go`, `src/home_views.go`, `src/chrome.go`, `src/nav.go`, `src/layout.go`, `src/internal/store/store.go`):
  - **Fused Titlebar & Custom Home Views**: Integrates macOS traffic-light titlebar chrome cleanly into the top bar, adds customizable multi-view Home pages with a built-in Network Diagnostics (`网络排查`) view featuring `sb-ping` and `ip-dashboard`, and remembers independent card grid layouts per S/M/L size preset with full English localization parity.

## 0.1.19

- Developer-Empowered Credential Provider (`src/internal/cred`, `src/internal/engine`, `src/internal/bar`, `src/internal/mcpsvc`, `/credentials`):
  - **Flexible `Spec` & Full `RuntimeData` Exposure**: Adds `cookies` (optional cookie allowlist; empty keeps all), `cookieKey` (map one cookie into a custom request header), and `domains` (`<credential domains="..." cookies="..." cookie-key="..."/>`), makes `origin` optional, allows safe custom credential IDs and any `100`–`599` `refreshOn` status code (such as `302`), and exposes full `cred.RuntimeData` (`cookies`, `cookieHeader`, `token`, `username`, `headerName`, `headerValue`, `status`) to JS scripts via `ctx.credentials[id]` plus `{cred.<id>.cookie.<name>}`, `{cred.<id>.cookieHeader}`, `{cred.<id>.token}`, and `{cred.<id>.header}` template expansion in `meta().sources` and `sourceHeaders`.
  - **Expanded `.bar` `$metrix.credentials` API**: Keeps `status(id?)`, updates `await $metrix.credentials.login(id)` to settle with `cred.RuntimeData`, and adds `get(id?)`, `cookies(id)`, `cookie(id, name)`, `header(id)`, and `set(id, payload)` with `CookieJar` synchronization.
  - **Isolated Per-Credential WebView & Multi-Domain Imports**: Uses an isolated `cred-<id>` session with SSO popup window support (`SetWindowOpenHandler`), removes over-defensive domain rejections across manual Cookie / Netscape / curl imports and WebView capture (`SelectCookies(..., false)`), reduces login cooldown to `3s`, clears session data when clearing or deleting credentials, lets any credential card be deleted cleanly in `/credentials`, and exposes domain/cookie fields in the editor form with full English parity.
  - **MCP & Documentation Updates**: Supports `domains`, `cookies`, `cookieKey`, and optional `origin` in `cred_save`, adds opt-in `includeSecrets` (default `false` remains redacted) to `cred_get`, and updates `plugin_guide` / `bar_guide`.

## 0.1.18

- Unified Credential Provider (`src/internal/cred`, `/credentials`):
  - **Keychain AES-256-GCM Vault**: Stores the 32-byte master key in the OS credential store (`mygo.Secrets`, falling back cleanly to `file-encrypted` on headless environments) and seals sensitive payloads (including multi-kilobyte enterprise cookie sets) in `credentials.vault` (`0600`), while `credentials.json` holds only non-secret redacted metadata.
  - **Built-in Restricted WebView SSO Login (`webview`)**: Opens an ephemeral isolated MyGo session (`Untrusted: true`, custom Safari user-agent suffix), observes only URL, page title, load state, and origin-authorized cookies (`ready: { urlIncludes, hasCookies, titleIncludes }`) without injecting input listeners or logging form keystrokes, persists encrypted secrets, closes the login window, and automatically retries failed `401`/`403` requests once with single-flight deduplication and cancel cooldowns.
  - **System Browser Takeover (`browser`), Manual Import (`manual`), and Ego/CDP Sync (`ego` / `cdp`)**: Starts an ephemeral `127.0.0.1` loopback HTTP callback & Paper & Ink local handoff form with random `state` token; supports pasting Cookie headers, curl commands, Netscape `cookies.txt` (including `#HttpOnly_`), Bearer tokens, custom headers, and Basic Auth without touching Chrome SQLite databases; optionally extracts origin-scoped cookies from running `ego-browser` or local Chromium CDP endpoints.
  - **Plugin, `.bar`, UI & MCP Integration**: Supports `meta().credentials` (`ctx.credentials`) in scripts and `<credentials><credential .../></credentials>` (`$metrix.credentials`) in `.bar` components with `CookieJar` synchronization; adds `/credentials` management UI (`Settings -> Data sources -> Credentials`) plus `.bar` inspector controls; adds `cred_list`, `cred_get`, `cred_save`, `cred_import`, `cred_delete`, `cred_sync_cdp`, and `cred_login` MCP tools with strict redaction and `ReadOnly` guards.
- Paper & Ink UI Taste Redesign & `DESIGN.md`:
  - Adopts a calm archival light/dark Paper & Ink palette (`#F7F6F3` / `#161618` / `#2A7B62` / `#23537A`), refines card chrome, Home/sidebar/chart/bento/.bar framing, tabular-numeral typography, built-in script palettes, and full English localization parity.

## 0.1.17

- Host command runner & scheduler (`src/internal/cmdrun`, `/commands`): supports macOS/Linux `sh`, `bash`, `zsh`, `pwsh`, `psh`, `exec`, and custom interpreters with login-shell `PATH` discovery, safe environment-passed parameters (`SB_PARAM_<KEY>` / password masking), JSON/regex/line/raw field extraction, manual and interval execution, per-command JSONL history, and built-in/user `AllowExec` permission gating.
- Customizable return-value presentation & 24fps dot animations: adds `DisplayStyle` (`variant`, `animation`, `color`, `unit`, `prefix`, `suffix`, `format` templates with sibling/param tokens, `valueMap`, `fallback`, `thresholds`, `primaryField`, and per-field `fields` overrides) + unified `ResolveRecord` resolver across `/commands`, script `ctx.commands[id].resolved`, and `.bar` `$metrix.command.resolve()` with reusable `$ui.commandDot`, `$ui.commandValue`, `$ui.commandFieldStrip`, and 24fps animated dot modes (`pulse`, `ripple`, `dots`, `wave`, `orbit`, `blink`, `matrix`).
- Built-in desktop Network Ping Monitor (`net-ping` + `sb-ping` `.bar`): pings preset or custom hosts directly from Home and Menu Bar with threshold-aware radar ripple / multi-dot animations, latency/jitter/packet-loss metrics, RTT trend chart, and trigger-tagged history.
- Complete command MCP toolchain (`src/internal/mcpsvc`): adds `cmd_list`, `cmd_get`, `cmd_save`, `cmd_style_set`, `cmd_delete`, `cmd_test`, `cmd_run`, `cmd_history`, and `cmd_history_clear` with `ReadOnly` guards, `mockCommands` / `mockCommandStyles` sandbox support in `bar_run`, `bar_preview`, and `script_run`, live UI/menubar hot reload, and updated guides.

## 0.1.16

- Unified component refresh progress & completion feedback across Home cards, Cover cards, Hover bars, Full View, Menu Bar flyout cards, and Component Studio: adds animated spinning states, determinate multi-step progress rings/bars, timed green `✓` success and red `!` error/stale-cache indicators, and full English localization.
- `.bar` runtime & UIKit refresh lifecycle: exposes `Snapshot.Refreshing` and `env.refreshing` across `scheduled()` runs, adds `status` (`"loading"` / `"ok"` / `"error"`) rendering to `$ui.iconButton`, `topBar`, and `header`, and tracks manual refresh outcomes in the built-in Weather `.bar`.
- Zero-layout-shift refresh polish: stabilizes refresh button geometry across Modern and Mac OS 9 skins in Chinese and English, adds `shrink: 0` guards on `.bar` icon buttons, removes the transient `"更新中…"` row during in-place Home card refreshes, and adds automated layout-invariance tests (`TestRefreshZeroLayoutShift`).

## 0.1.15

- Role-aware dark mode color & contrast adaptation engine (`src/internal/colortheme`): adds WCAG 2.1 contrast enforcement across semantic roles (`RoleText`, `RoleMuted`, `RoleSurface`, `RoleBorder`, `RoleAccent`), automatic neutral light/dark inversion, pastel badge surface tinting, nested surface polarity tracking (`WithSurface`), `OnColor` ink selection, and unified CSS hex / `rgb()` / `rgba()` / named color parsing.
- `.bar` renderer & audit upgrades (`src/internal/barui`): routes all VDOM node colors through role-aware `Theme.Resolve` with nested container surface propagation, `rawColor`/`adaptColors` opt-out, subtree `ui.Themed` isolation for light/dark previews and native inputs, and expanded hardcoded neutral-color hazard checks in `AuditSnapshot`.
- Script widget, chart & Bento dark-mode fixes: fixes `readableTextColor` dark-mode inversion and adapts custom hex/CSS colors across `kv`, `checklist`, `countdown`, `clock`, `donut`, `contrib`, `progressBar`, `progressRing`, `barh`, `line` charts, and card accents; isolates opposite-polarity Bento `theme` overrides inside themed containers; exposes `ctx.theme` and `ctx.dark` to script `render(ctx)`.
- Native OS appearance & live sync: applies `mygo.Theme.SetSource` on launch and Settings changes, listens to `mygo.Theme.OnUpdated` for live refreshes across the main window, settings window, open tray flyouts, and active `.bar` instances, syncs `.bar` appearance prior to `Snapshot()`, keeps Mac OS 9 light under Dark Mode, and splits Android widget light/dark XML color resources.

## 0.1.14

- Native mobile experience powered by MyGo v0.10.0 (iOS & Android parity):
  - Unified `isMobile()` detection (`caps.Mobile`) so iOS shares the touch card controls, in-window Settings navigation, `⌘,` desktop guard removal, and Menu Bar mobile placement hints alongside Android.
  - Pull-to-refresh (`ui.PullToRefresh`) on Home, Detail (`FullView`), and Community scroll containers to refresh cards, scripts, or the approved script list with a swipe down.
  - Long-press native bottom action sheet (`Element.LongPressed` + `mobile.ActionSheet`) on Home cards for quick refresh, cycling card size, toggling chart legends, swapping visual views, editing, sharing, or removing from Home.
  - Pinch-to-zoom & double-tap wallpaper gallery (`mobile.Zoomable` with scale reset pill and auto-reset on photo change) plus native share sheet (`mygo.Share`) across wallpapers, card actions, compact detail headers, script transfer panels, and mobile editor, alongside `mygo.Dialog.SaveCopy` for saving images on phones.
  - Mobile polish & ergonomics: keyboard-aware and bottom safe-area inset handling on the phone `tabBar`, `mygo.Haptics` feedback on tab switches, long presses, quick entries, saves, and shares, `mygo.SystemBars` light/dark style synchronization, mobile keyboard/autocorrect/autofill hints on inputs, and `OnSaveState`/`RestoredState` route and tab preservation across OS background termination.
- Responsive phone & narrow-card layout fixes: refines narrow-width card sizing and text truncation across quick-entry inputs, countdowns, world clock, calendar compact weekday headers, donut/checklist/KV/bento/progress/table/matrix widgets, plus multi-display & phone collision tests.
- macOS menu bar focus fix: opening a `.bar` tray flyout uses `Popover: false` with non-activating panel placement on macOS so ScriptBoard's main window is no longer raised when clicking a menu bar item.

## 0.1.13

- Apple-native `.bar` design system, `$ui` UIKit & `barui` renderer: introduces shared `src/internal/barui` renderer (with `contentTransition`, container `safeArea`, borderless vibrancy segmented controls, plain list icons, and 14 new Lucide wireframe icons), `$ui` helper toolkit (`iconButton`, `topBar`, `hero`, `rangeBar`, `rangeRow`, `staleError`, `skeleton`), 6 curated Weather-bar styled templates led by `native-glass`, and updated MCP `bar_guide`, `bar_template_*` & `bar_preview` layout auditing.
- Full-app Weather-bar UI harmonization: unifies the app around cool-neutral Light/Dark tokens with OS `VibrancySidebar` support on desktop main and settings windows, unified `navRow` / `ghostIconBtn` / native checkmark context popovers, light-weight tabular-numeric (`tnum`) hero figures with `ContentTransition` on Home cards and Full View, Weather-style script flyout cards, split-pane desktop Component Editor, and refined Settings & Community layouts while keeping the Mac OS 9 skin intact.
- Cross-platform menubar polish: wires `Vibrancy` into single-screen `mygo.NewFlyout` for Windows 11 Acrylic tray backdrops, renders `.bar` panels interactively inside Home cards, and detects Android in Menu Bar placement settings to hide desktop-only switches with a mobile hint.

## 0.1.12

- `.bar` persistent CookieJar, KV storage & expanded runtime: adds per-component `CookieJar` (`cookies.json`, `0600`) with automatic `Set-Cookie` capture/reuse, `KVStore` (`storage.json`, `0600`), `$metrix.{cookies,storage,copy}`, `localStorage`, wildcard subdomain network permissions (`https://*.example.com`), `Badge` and `Progress` VDOM nodes, `Button` variants, render-only refresh support, and desktop Cookie session manager (`curl` / `Cookie:` import, refresh and clear) with English localization.
- Full MCP `.bar` & feed development toolchain: adds `bar_guide`, `bar_list`, `bar_get`, `bar_delete`, `bar_check`, `bar_run` (isolated sandbox with `mockFetch` / `Set-Cookie`, seed cookies/curl, `useSavedState`, `allowNetwork`, and `actionID` click testing), `bar_cookies_{get,set,clear}`, `bar_storage_{get,set,clear}`, and `feed_{list,get,save,delete,test}`, with secret redaction by default, `ReadOnly` guards, `bar_save` compile validation, and full tool listing in `mcpPrompt`.
- Engine caching, script variables & MCP reload fixes: includes hashed headers in `Request.CacheKey()` so Cookie/Authorization changes never serve stale cache, adds free-text and `password` script variables with `{var}` expansion in `SourceHeaders`, fixes `reloadFromMCP()` to restart modified `.bar` instances and clean up deleted ones, fixes `/bar/{id}` frame-reset of component UI state, and unifies local plugin IDs on `plugin-` (with `plugin:` alias compatibility).

## 0.1.11

- IP & Network Bento dashboard: new reusable nested `bento` component (Hero IP, 6-target 12-dot connectivity probes, split-routing exit IP pills, IP quality inspector, hide-IP mask toggle and split-routing detail table), host `netprobe` capability with system/environment proxy support, built-in `ip-dashboard` script and visual editor Bento template.
- `.bar` component runtime & Menu Bar studio: adds `.bar` XML bundle runtime, tray flyouts, Component Manager (`组件管理`) and Menu Bar Manager (`菜单管理`) tabs, internal/external display placement, sidebar/shortcut dock placements, MCP menubar tools, flyout jitter fix, and a fix for script menu card light/dark preview theme inheritance.
- Redesigned visual component editor & built-in cleanup: splits visual editing into 3 focused tabs (`内容` / `样式` / `更多`), streamlines chart/widget styles, and retires unmodified legacy duplicate built-in scripts automatically on startup.
- Matrix LED dot-matrix widget family: adds glowing LED dot-matrix styles with breathing and flowing shimmer across `progressBar`, `donut`, `progressRing`, `gauge`, `contrib` and `clock`, selectable in the detail view and visual editor.
- Settings tabs, pluggable components, interactive tables & rich tray: Settings split into 7 left-sidebar tabs (desktop/Mac OS 9) and horizontal tab strip (mobile); single-source `WidgetSpecs`, `ExtractTable` and pluggable `ComponentView` registry with runtime view swapping; native interactive `table` widget, 3-mode detail viewer (Visual / Data Table / Raw Data) and built-in `fxcny-table` script; upgraded data-table editor (filter, any-column sort, numeric summaries, row duplicate, JSON import/export); interactive chart legend toggles, keyboard scrubbing and widget interactions; expanded Tray/MenuBar API and 9 new MCP tools (`widget_catalog`, `script_run`, `table_*`, `tray_*`, `app_info`).

## 0.1.10

- Universal source fallback: any entry in `meta.sources` can declare an ordered fallback chain (array of sources or `{url, ..., fallback: [...]}`) so scripts automatically try secondary endpoints on failure across regular fetches, caching, live polling and MCP checks; built-in `gold`, `fx`, `fxcny`, `btc` and `cnwx` use fallback endpoints.
- Standalone `progressBar` widget and 6 new non-plot widgets: `progressBar` renders without chart chrome on cards and full views and supports `neon`, `gradient`, `solid` and `segmented` bar styles; new widget types `kv`, `statGrid`, `countdown`, `clock` (digital and analog), `contrib` (activity heatmap) and `sparkGrid` expand non-chart dashboards.
- Visual script editor: desktop and phone script editors now offer a visual configuration mode alongside source code to choose widget types, progress styles, layout options and colors directly.
- 10 new built-in showcase scripts (`ai-claude-neon`, `ai-balance-neon`, `goldacc-kv`, `fxcny-kv`, `gold-kv`, `aqi-neon`, `cnwx-kv`, `weight-contrib`, `year-countdown`, `world-clock`), plus calendar cards (`cal` with lunar dates, solar terms and holidays), China live weather (`cnwx`) and Android home-screen script widgets (`ScriptWidgets`).
- Home layout drag-to-resize fix: edit mode hides the hover bar, anchors a dedicated bottom-right resize handle with stable keys and uses a flat wrapping grid so dragging across row wraps or size classes never loses pointer capture.
- Image detail gallery & component detail polish: Bing wallpaper and image full views are photo-first on a dark cinema stage with native Save Image support and a horizontal filmstrip; detail pages across all 18 widget types were audited and refined (analog clock slanted hands, quick-entry bar in detail view, enhanced `contrib`/`countdown`/`clock`/`panels`/`gauge`/`barh` views, and a cleaner compact `grid` chart style).
- Standalone Settings window fix: clicking Settings in the default desktop sidebar now opens the dedicated Settings window instead of navigating inside the main window; Settings sits cleanly in the sidebar utility footer with `⌘,` / `Ctrl+,` shortcut, applies skin and light/dark theme modes, closes on `Esc`, and fixes the main container height under the title bar.

## 0.1.9

- Menu bar, more to build with: a menu entry can be a submenu, run an action (`refresh`, `open` the card, `window`), open a web link or copy text, and can have a subtitle, a badge, a check mark, or be disabled. An item can draw its title in a monospaced font (`menubar.mono`), and open the card on a click with the menu on a right click (`menubar.click: "open"`).
- MCP knows the menu bar: `plugin_save` takes `menubar` (the card is put in the bar when the plugin first appears; the user decides after that), `plugin_list` shows it, and `script_check` warns about a menu on a card that did not ask for the bar, a link that is not http, an unknown action and a title that will be cut.
- Closing the main window minimizes it instead of quitting: the app keeps running, with its menu bar items and the runs of its cards, and the Dock or taskbar icon brings the window back. It quits with Cmd-Q or the menu's Quit on a Mac, Ctrl+Q elsewhere, the Quit of a menu bar item, or the new Quit in Settings → About. The settings window still closes as a window does.
- Settings open in a window of their own on a computer, at a width that suits them; the main window stays where it was, and asking again brings the window forward. A phone keeps the page. The window has its title once, in its title row.
- Settings, tidied: the daily reminder (it was only saved, never used), the tech stack row and the plugin group's two lines of explanation are gone; the language moved under appearance; the data file and the plugin folder moved into About, which now shows the real version (it said 0.1.0); the MCP server shows its port, keys and the buttons that copy its configuration only once it is on, and the four copy buttons are one row.
- Content width is a setting (设置 → 外观 → 内容宽度): auto (pages of data, the home cards and the detail page, fill the window; text pages such as settings keep a reading width), comfortable, wide, or full. A page that is capped sits in the middle of the window, and what is sized from the page (the card grid, the statistics tiles, a picture) follows the same cap. Before, the detail page stopped at a fixed width with blank space on its right, and its tiles wrapped.
- A wide card with selectors and a value to type in no longer spills over the next card: its chart takes what the rest of the content leaves, and the card grows when that is too little.
- Cards are their content: no title row at rest. The name shows with the buttons in a small panel at the top right while the pointer is on the card, and the change chip sits on the summary line. A script can ask for the row back: `layout: {title: "show"}`.
- Cards show their buttons (refresh, size) only while the pointer is on them; a touch screen has no pointer and shows them all the time. A script can ask for them to stay: `layout: {actions: "always"}`.
- A card with pictures is the picture, edge to edge. Its title, caption, arrows, source and copy-link actions, and buttons show over the picture while the pointer is on the card. A script that wants the picture among its other contents says `layout: {image: "inline"}`. The edit layout, the mini size and the full view keep their layouts.
- Progress rings: a `progressRing` chart takes the same `progress` list as `progress` and draws a thin ring for each item, with round ends, a faint track in the ring's own color and an arc that deepens along its length (a medium card has room for three). Everything is adjustable with `ring: {layout, size, thickness, cap, track, fill, center, align, valign}`, and each item can have a `color` and a `to`. `layout: "concentric"` nests the rings in one, as Apple's activity rings are, with a legend, and a value over its maximum goes round a second time.
- A card with no headline or summary no longer keeps an empty line for them, and a progress chart sits right under the summary instead of at the bottom of the card.

## 0.1.7

- Refresh keeps what a card showed: while a card's run is asked again (refresh, a feed's poll, a metric recorded, a table edit, an AI usage update) the card keeps its last result, pictures and figures, marked as updating, instead of going blank. The editor's previews are not kept.
- Live lines: a script can ask for a source every few seconds while its card is on screen (`meta()` `live: {sources, every}`, 5 seconds at least) and draw the source's history as a line that moves. The built-in crypto card's view is live by default (the ticker every 5 seconds, the last 15 minutes); the daily candles are one choice away. Built-in crypto is 1.2.0.
- Menu bar: a script that asks for it (`meta()` `menubar: true`) can show a card in the menu bar (macOS) or notification area, as an icon of its own. The user picks the cards from the card's right-click menu. The icon shows the headline beside it on macOS (the script can give its own title and tooltip), and the card's menu has the script's items (web links only), refresh, the window and quit. With a card in the bar, closing the window hides it and the app keeps running.
- Charts: a `progress` chart shows completion as bars (`progress: [{name, value, max, unit}]`): each bar says "3 / 10 · 30%", or its percentage when there is no maximum. It draws on every card size with a chart; a medium card has room for two bars and says how many more it leaves out, while large cards and the full view show them all.
- Layout: a result can set `layout: {legend, summary, stats}`. The legend (a multi-series chart's names) and the summary line can be hidden; the stats are their own block under the chart. The right-click menu of a card hides or shows its legend, and the choice is kept. A medium card with progress bars shows no stats block; its full view does.
- Plugins: `plugin_save` takes `position` (where the card sits on the home page; leave it out to put it last) and `size` (mini, small, medium, large or wide). A card the user has moved or resized keeps its own place and size.
- MCP: `script_check` warns about a chart type the host does not draw; `plugin_list` shows each plugin's position and size.

## 0.1.6

- Built-in scripts are 1.1.0: unedited installed copies of the previous versions update on start; edited copies are kept.
- Android: the app looks for a newer release when it starts, and offers its APK in the update settings. mygo cannot install updates on a phone, so the APK is installed by hand.
- Phone settings: the AI usage rows stack their inputs under the title instead of squeezing it.
- Sources in full: a source is an address, or `{url, method, headers, query, body, paging}`, so a POST with a body, a login cookie, or a query works. Paging: `paging: {param, start, step, pages, items}` reads a list over several pages and joins them.
- Icons: a catalog of the shipped icons by category (`icon_catalog` over MCP); `script_check` warns about an icon that does not exist.
- Results can carry `stats` (label, value, sub): a card shows them as a row under the headline, the full view as tiles. A live result's chart shows no percentage change.

## 0.1.5

- New built-in: 汇率 · CNY（fxcny），外币兑人民币的汇率走势。
- Built-in scripts that switch: weather and air quality (city), the exchange rate (currency), the crypto price (coin), and the index candles (CSI 300, CSI 500, STAR 50, SSE, SZSE, ChiNext). Each keeps its old default. Unedited copies of the previous versions update on start; edited copies are kept.
- Switchable variables: a script declares `vars` (a city, a currency pair) in `meta()`, and each `{key}` in a source is filled with the value the user picked on the card or the full view. Each value has its own cache and history; `ctx.vars` gives the value to `render`. No code is needed beyond the config.
- Reset data: a script's full view and editor have 「重置数据」 (two clicks), which clears its cached responses and history for every value of its variables, its saved results, and its data source samples.
- The full view's details are folded into one line (「关于 · 自建 · 电脑与手机 · 展开」); the reset is among them.
- Home layout: an edit mode (「编辑布局」). Drag a card to move it, drag its bottom-right corner to resize it (width snaps to columns, height in steps of 16). The layout is saved. The size guide strip above the cards is gone; the right-click menu stays.
- The home grid uses the whole window: a wide window no longer leaves a blank strip on the right, and a row's last card fills what the row has left.

## 0.1.4

- Dark mode: series colors are lifted on dark cards, and the connecting line of dot charts is clearer.
- Offline messages follow the app language.
- Mac OS 9 on a phone: the desktop menu bar and window buttons are no longer shown.
- Sources can send headers, so a login-protected source gets its cookie: `sourceHeaders: { name: { Cookie: "…" } }` in `meta()`.

## 0.1.3

- Look: a calmer palette (cool neutrals, a steadier blue), one type scale (11, 12, 14, 16, 20, 24), settings on the same white surface as the cards, and chart colors that are the same everywhere. Built-in scripts that were never edited take the new colors on start.
- Phone: the first frame is laid out for a phone, not the desktop; the card-size control sits under the title; wide settings controls stack under their label; a long chart-style list is a dropdown; charts say "tap" rather than "hover".
- Code: one stats tile row for charts and gauges, one page header, one section-title and home-switch helper in place of the copies.
- Phone editor, redone: the editor is a list of scripts and data tables, and the thing you pick opens on its own screen with Save at the top and a switch between the editor (source, or the rows) and the preview. A table's rows are cards of labelled fields, eight to a page; the columns are edited on request.
- Data-table plugins: a plugin can be a table instead of a script (Edit → + Data table). It is edited as rows (cells, add and delete rows and columns, sort by time, pages of 40), imported from Excel (.xlsx), CSV or TSV (GBK too) or pasted, joined or replacing, and exported as CSV; its numbers become a chart and a home card. The editor shows a script as source and a table as rows, never both; the "record data" panel of the script editor is gone. The built-in Weight data and Gold data tables edit the recorded values the cards read.
- Local cache and offline: every source response is kept on the device (fresh for a minute; a failed request falls back to the last one), offline mode serves it, and a card opens at once from its last result and updates behind it, saying how old it is. Scripts can ask for the history of a source with `meta.history` (`ctx.history`) and see `ctx.sourceInfo`. Settings show the cache size and clear it.
- Platforms are isolated by system: a script can be for `macos`, `windows`, `linux`, `android` or `ios` (or `desktop`, `mobile`); one for Windows has no card, and does not run, anywhere else.
- Permissions: a script that is not built in uses the computer's files, programs or a service key only after the user allows it, per script and per feature; a built-in script is trusted while unchanged. Data sources that read a file or run a program count too.
- The host provides the system-specific parts: scripts get `ctx.platform` and `ctx.granted`, and Claude Code's log folders are found per system (including `CLAUDE_CONFIG_DIR`).
- MCP: a `plugin_guide` tool with the full plugin reference, generated from the contract.

## 0.1.2

- Plugin contract: every script declares its version, the platforms it runs on (computer, phone) and the features it needs (network, local files, programs, a key); the host adds what it sees the script use, and warns when they disagree. A script this device cannot run has no home card and says why. Claude Code usage is computer only.
- Origins: built-in, community, local plugin and own scripts are marked in the editor and the full view; built-in scripts can be restored, own and community scripts deleted.
- MCP: `script_check`, `plugin_list` and `plugin_save` report the contract and its warnings.
- New built-in widgets: Shanghai air, Bitcoin, bank gold (accumulation plans) and CSI 300; sources are fetched in parallel.

## 0.1.1

- Mac OS 9 skin, after AvaMedia's Platinum: pixel font (Fusion Pixel 12px, OFL), Platinum colors, bevelled controls, category strips, lavender selection.
- Appearance: style (default or Mac OS 9) and light, dark or system; settings are kept.
- Charts: combo (curve with rings), heat table (click a cell for its detail), stacked panels with a shared crosshair; K-line periods by second, minute, hour, day, week and month; hollow candles and OHLC bars.
- Numbers ease to their new value; the full view follows the point under the pointer, with its date and O/H/L/C.
- Window: macOS traffic lights in a title row, and Windows/Linux minimize, maximize and close (as notes does).
- The sidebar folds into an icon rail; Escape goes back a page.
- Editor: copy a script as a new home card; home-card switches are in the editor.
- Fixes: home cards keep the chosen chart style; the quick-entry button stays on medium cards.

## 0.1.0

First release.

- Home cards drawn from scripts: line, area, dot, bar, step, candle, remaining-amount ring and horizontal bar charts; cards of different sizes; click to refresh; full-screen view with crosshair and statistics.
- Scripts are ES modules run in moejs (`meta()` and `render(ctx)`), with an editor, import and export, and local plugins that need no login.
- Data sources: curl, http(s), tcp, file and exec protocols, hour and day aggregation, retries, fallback requests, circuit breaker and health status.
- AI usage: Claude Code local logs and the balances of DeepSeek, Moonshot, SiliconFlow and OpenRouter.
- Chinese (盯盯板) and English (ScriptBoard) interface.
- MCP server (HTTP with a key, or stdio) for building plugins and icons with an assistant.
- Community on Cloudflare Workers: download without login, upload with login and review.
- Signed updates from GitHub releases, with a tvv.tw mirror option.
