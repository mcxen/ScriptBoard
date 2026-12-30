// Package iconcat is the catalog of the icons that ship with the app, by
// category, so that a script's icon, the editor and an assistant (over MCP)
// pick from one list. The SVG of each name is in the app's icons folder; a
// test there checks that every name in the catalog has one.
package iconcat

// Item is one icon: its name, as a script writes it, and its labels.
type Item struct {
	Name string
	Zh   string
	En   string
	Ja   string
	Ru   string
}

// Label returns the icon label in lang ("zh", "en", "ja", "ru").
func (it Item) Label(lang string) string {
	switch lang {
	case "en":
		return it.En
	case "ja":
		if it.Ja != "" {
			return it.Ja
		}
		return it.En
	case "ru":
		if it.Ru != "" {
			return it.Ru
		}
		return it.En
	default:
		return it.Zh
	}
}

// Group is a category of icons.
type Group struct {
	Key   string
	Zh    string
	En    string
	Ja    string
	Ru    string
	Items []Item
}

// Label returns the group label in lang ("zh", "en", "ja", "ru").
func (g Group) Label(lang string) string {
	switch lang {
	case "en":
		return g.En
	case "ja":
		if g.Ja != "" {
			return g.Ja
		}
		return g.En
	case "ru":
		if g.Ru != "" {
			return g.Ru
		}
		return g.En
	default:
		return g.Zh
	}
}

// Categories are the shipped icons, grouped; a script uses one name from here
// for meta().icon.
var Categories = []Group{
	{Key: "weather", Zh: "天气", En: "Weather", Ja: "天気", Ru: "Погода", Items: []Item{
		{"sun", "晴", "Sun", "晴れ", "Солнце"},
		{"cloud-sun", "多云", "Cloudy", "曇り", "Облачно"},
		{"cloud-rain", "雨", "Rain", "雨", "Дождь"},
		{"wind", "风", "Wind", "風", "Ветер"},
		{"thermometer", "气温", "Temperature", "気温", "Температура"},
		{"zap", "雷雨", "Storm", "雷雨", "Гроза"},
	}},
	{Key: "finance", Zh: "财经", En: "Finance", Ja: "金融", Ru: "Финансы", Items: []Item{
		{"dollar-sign", "汇率", "Exchange rate", "為替", "Курс валют"},
		{"circle-dollar-sign", "币价", "Crypto", "暗号資産", "Крипто"},
		{"coins", "金币", "Coins", "コイン", "Монеты"},
		{"wallet", "钱包", "Wallet", "ウォレット", "Кошелёк"},
		{"hand-coins", "积存", "Savings", "積立", "Накопления"},
		{"gem", "金价", "Gold", "金価格", "Золото"},
		{"trending-up", "上涨", "Up", "上昇", "Рост"},
		{"trending-down", "下跌", "Down", "下落", "Падение"},
		{"candlestick-chart", "K 线", "Candles", "ローソク足", "Свечи"},
		{"gauge", "额度", "Quota", "クオータ", "Квота"},
	}},
	{Key: "charts", Zh: "图表", En: "Charts", Ja: "チャート", Ru: "Графики", Items: []Item{
		{"chart-line", "曲线", "Line", "折れ線", "Линия"},
		{"chart-column", "柱状", "Columns", "棒グラフ", "Столбцы"},
		{"chart-bar-big", "大柱状", "Big bars", "横棒", "Полосы"},
		{"chart-scatter", "散点", "Scatter", "散布図", "Точки"},
		{"activity", "活动", "Activity", "アクティビティ", "Активность"},
		{"file-spreadsheet", "表格", "Spreadsheet", "表", "Таблица"},
	}},
	{Key: "time", Zh: "时间", En: "Time", Ja: "時間", Ru: "Время", Items: []Item{
		{"calendar-days", "日历", "Calendar", "カレンダー", "Календарь"},
		{"bell", "提醒", "Reminder", "リマインダー", "Напоминание"},
	}},
	{Key: "body", Zh: "身体与生活", En: "Body and life", Ja: "健康と生活", Ru: "Здоровье и жизнь", Items: []Item{
		{"scale", "体重", "Weight", "体重", "Вес"},
		{"thermometer", "体温", "Temperature", "体温", "Температура"},
		{"activity", "心率", "Heart", "心拍", "Пульс"},
	}},
	{Key: "ai", Zh: "智能", En: "AI", Ja: "AI", Ru: "ИИ", Items: []Item{
		{"bot", "助手", "Assistant", "アシスタント", "Ассистент"},
		{"sparkles", "用量", "Usage", "使用量", "Расход"},
		{"zap", "速度", "Speed", "速度", "Скорость"},
	}},
	{Key: "data", Zh: "数据与网络", En: "Data and network", Ja: "データと通信", Ru: "Данные и сеть", Items: []Item{
		{"image", "图片", "Image", "画像", "Изображение"},
		{"camera", "相机", "Camera", "カメラ", "Камера"},
		{"map-pin", "地点", "Location", "場所", "Место"},
		{"link", "链接", "Link", "リンク", "Ссылка"},
		{"globe", "网络", "Web", "ネットワーク", "Сеть"},
		{"download", "下载", "Download", "ダウンロード", "Скачать"},
		{"upload", "上传", "Upload", "アップロード", "Загрузить"},
		{"refresh-cw", "刷新", "Refresh", "更新", "Обновить"},
		{"rotate-ccw", "重置", "Reset", "リセット", "Сброс"},
		{"users", "社区", "Community", "コミュニティ", "Сообщество"},
		{"user-round", "账号", "Account", "アカウント", "Аккаунт"},
		{"log-in", "登录", "Sign in", "ログイン", "Войти"},
		{"log-out", "退出", "Sign out", "ログアウト", "Выйти"},
	}},
	{Key: "interface", Zh: "界面", En: "Interface", Ja: "UI", Ru: "Интерфейс", Items: []Item{
		{"house", "首页", "Home", "ホーム", "Главная"},
		{"layout-grid", "总览", "Overview", "概要", "Обзор"},
		{"panel-left", "侧栏", "Sidebar", "サイドバー", "Панель"},
		{"settings", "设置", "Settings", "設定", "Настройки"},
		{"pencil-line", "编辑", "Edit", "編集", "Правка"},
		{"copy", "复制", "Copy", "コピー", "Копировать"},
		{"plus", "添加", "Add", "追加", "Добавить"},
		{"minus", "减", "Minus", "マイナス", "Минус"},
		{"x", "关闭", "Close", "閉じる", "Закрыть"},
		{"chevron-right", "展开", "Expand", "展開", "Раскрыть"},
		{"info", "说明", "Info", "情報", "Инфо"},
		{"square", "方块", "Square", "四角", "Квадрат"},
		{"maximize-2", "大小", "Size", "サイズ", "Размер"},
	}},
}

// Has reports whether name is in the catalog.
func Has(name string) bool {
	for _, g := range Categories {
		for _, it := range g.Items {
			if it.Name == name {
				return true
			}
		}
	}
	return false
}

// Names is every icon name in the catalog, in order, each once.
func Names() []string {
	var out []string
	seen := map[string]bool{}
	for _, g := range Categories {
		for _, it := range g.Items {
			if !seen[it.Name] {
				seen[it.Name] = true
				out = append(out, it.Name)
			}
		}
	}
	return out
}
