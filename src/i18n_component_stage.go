package main

// Keep the four supported stage vocabularies adjacent. Existing application
// translations take precedence when the same term is also used by other views.
func init() {
	for key, t := range map[string][3]string{
		"首页卡片预览":   {"Home card preview", "ホームカードのプレビュー", "Предпросмотр карточки на главной"},
		"组件预览窗口":   {"Component preview viewport", "コンポーネントのプレビュー領域", "Область предпросмотра компонента"},
		"显示位置设置":   {"Surface settings", "表示先の設定", "Параметры области"},
		"窗口宽度":     {"Window width", "ウィンドウの幅", "Ширина окна"},
		"窗口高度":     {"Window height", "ウィンドウの高さ", "Высота окна"},
		"主显示器":     {"Primary display", "メインディスプレイ", "Основной экран"},
		"不透明度":     {"Opacity", "不透明度", "Непрозрачность"},
		"管理此组件的会话": {"Manage this component’s session", "このコンポーネントのセッションを管理", "Управление сеансом компонента"},
		"数据工厂设置":   {"Data Fabric settings", "データファクトリの設定", "Настройки Data Fabric"},
		"未启用":      {"Off", "無効", "Выключено"},
		"切换组件启用状态": {"Toggle component enabled", "コンポーネントの有効状態を切り替える", "Переключить состояние компонента"},
		"预览：%s":    {"Preview %s", "%sをプレビュー", "Предпросмотр: %s"},
		"在应用内面板预览，也可在首页显示。": {"Preview in the app panel or show it on Home.", "アプリ内パネルでプレビューでき、ホームにも表示できます。", "Доступны предпросмотр в панели приложения и показ на главной."},
		"组件源码":    {"Component source", "コンポーネントのソース", "Исходный код компонента"},
		"组件工作台":   {"Component workspace", "コンポーネントワークスペース", "Рабочая область компонента"},
		"配置":      {"Configuration", "構成", "Настройка"},
		"组件参数":    {"Component parameters", "コンポーネントのパラメータ", "Параметры компонента"},
		"数据源与权限":  {"Data sources & permissions", "データソースと権限", "Источники данных и разрешения"},
		"首页卡片":    {"Home card", "ホームカード", "Карточка на главной"},
		"应用内面板":   {"In-app panel", "アプリ内パネル", "Панель приложения"},
		"停靠栏":     {"Dock", "ドック", "Закреплённая панель"},
		"配置预览":    {"Configuration preview", "構成プレビュー", "Предпросмотр настройки"},
		"此位置不可用":  {"This surface is unavailable", "この表示先は利用できません", "Эта область недоступна"},
		"数据源":     {"Data sources", "データソース", "Источники данных"},
		"实时预览：%s": {"Live preview: %s", "ライブプレビュー：%s", "Предпросмотр: %s"},
		"显示位置：%s": {"Show on %s", "表示先：%s", "Показывать: %s"},
		"切换只改变预览，显示开关立即生效。":  {"Select a surface to preview it. Visibility switches apply immediately.", "表示先を選ぶとプレビューが切り替わります。表示スイッチはすぐに反映されます。", "Выберите область для просмотра. Переключатели видимости действуют сразу."},
		"更改保留在草稿中，保存后才会应用。":  {"Changes stay in your draft until you save.", "変更は保存するまで下書きのままです。", "Изменения останутся в черновике до сохранения."},
		"先保存组件，再设置显示位置。":     {"Save this component before choosing its placements.", "表示先を設定する前にコンポーネントを保存してください。", "Сначала сохраните компонент, затем выберите области показа."},
		"先保存组件，再设置输入参数。":     {"Save this component before setting its inputs.", "入力を設定する前にコンポーネントを保存してください。", "Сначала сохраните компонент, затем настройте его параметры."},
		"没有声明额外的数据源或权限。":     {"No additional data sources or permissions declared.", "追加のデータソースや権限は宣言されていません。", "Дополнительные источники и разрешения не объявлены."},
		"此组件没有可配置参数。":        {"This component has no configurable inputs.", "このコンポーネントには変更できる入力がありません。", "У этого компонента нет настраиваемых параметров."},
		"声明的联网范围：%d 项":       {"Declared network scopes: %d", "宣言済みのネットワーク範囲：%d 件", "Заявленных сетевых разрешений: %d"},
		"未声明数据操作。":           {"No data operations declared.", "データ操作は宣言されていません。", "Операции с данными не объявлены."},
		"应用内预览不会在系统菜单栏添加图标。": {"Previewing this panel does not add an icon to the system menu bar.", "このパネルをプレビューしてもシステムのメニューバーにアイコンは追加されません。", "Этот предпросмотр не добавляет значок в системное меню."},
		"卡片尺寸":    {"Card size", "カードサイズ", "Размер карточки"},
		"首页视图":    {"Home views", "ホームのビュー", "Виды главной страницы"},
		"尺寸预设：%s": {"Size preset: %s", "サイズプリセット：%s", "Профиль размеров: %s"},
		"窗口材质":    {"Window material", "ウィンドウの素材", "Материал окна"},
		"窗口尺寸":    {"Window size", "ウィンドウのサイズ", "Размер окна"},
		"停靠位置":    {"Dock position", "ドックの位置", "Положение панели"},
		"不显示":     {"Hidden", "非表示", "Скрыто"},
		"多个位置":    {"Multiple positions", "複数の位置", "Несколько положений"},
		"详情布局":    {"Detail layout", "詳細レイアウト", "Макет подробностей"},
		"自定义":     {"Custom", "カスタム", "Свой размер"},
		"代码":      {"Code", "コード", "Код"},
	} {
		if _, ok := enText[key]; !ok {
			enText[key] = t[0]
		}
		if _, ok := jaText[key]; !ok {
			jaText[key] = t[1]
		}
		if _, ok := ruText[key]; !ok {
			ruText[key] = t[2]
		}
	}
}
