package calendar

import "time"

// Holiday is one named day: a traditional Chinese festival, a solar term, or
// an international one. Short is what a calendar cell has room to write.
type Holiday struct {
	ID      string
	ZH, EN  string
	JA, RU  string
	ShortZH string
	ShortEN string
	ShortJA string
	ShortRU string
	Term    bool // 节气, drawn quieter than a festival
}

// Name is the holiday in lang ("zh", "en", "ja", "ru"), falling back to English.
func (h Holiday) Name(lang string) string {
	switch normLang(lang) {
	case "zh":
		return h.ZH
	case "ja":
		if h.JA != "" {
			return h.JA
		}
		return h.EN
	case "ru":
		if h.RU != "" {
			return h.RU
		}
		return h.EN
	default:
		return h.EN
	}
}

// Short is a cell label in lang, falling back to English.
func (h Holiday) Short(lang string) string {
	switch normLang(lang) {
	case "zh":
		if h.ShortZH != "" {
			return h.ShortZH
		}
		return h.ZH
	case "ja":
		if h.ShortJA != "" {
			return h.ShortJA
		}
		if h.JA != "" {
			return h.JA
		}
	case "ru":
		if h.ShortRU != "" {
			return h.ShortRU
		}
		if h.RU != "" {
			return h.RU
		}
	}
	if h.ShortEN != "" {
		return h.ShortEN
	}
	return h.EN
}

func hday(id, zh, en, ja, ru, shortZH, shortEN, shortJA, shortRU string) Holiday {
	return Holiday{
		ID: id, ZH: zh, EN: en, JA: ja, RU: ru,
		ShortZH: shortZH, ShortEN: shortEN, ShortJA: shortJA, ShortRU: shortRU,
	}
}

var (
	newYear       = hday("new-year", "元旦", "New Year's Day", "元日", "Новый год", "元旦", "NY", "元日", "НГ")
	valentines    = hday("valentines", "情人节", "Valentine's Day", "バレンタインデー", "День святого Валентина", "情人", "Val", "バレン", "Вал.")
	womensDay     = hday("womens-day", "妇女节", "Women's Day", "国際女性デー", "Женский день", "妇女", "Women", "女性", "8 Мар")
	arborDay      = hday("arbor-day", "植树节", "Arbor Day", "植樹の日", "День посадки деревьев", "植树", "Arbor", "植樹", "Дерев.")
	aprilFools    = hday("april-fools", "愚人节", "April Fools' Day", "エイプリルフール", "День смеха", "愚人", "Fools", "エイプ", "1 Апр")
	labourDay     = hday("labour-day", "劳动节", "Labour Day", "メーデー", "День труда", "劳动", "Labor", "メーデ", "Труд")
	youthDay      = hday("youth-day", "青年节", "Youth Day", "青年節", "День молодёжи", "青年", "Youth", "青年", "Мол.")
	childrensDay  = hday("childrens-day", "儿童节", "Children's Day", "国際児童デー", "День защиты детей", "儿童", "Kids", "児童", "Дети")
	cpcDay        = hday("cpc-day", "建党节", "CPC Founding Day", "中国共産党創立記念日", "День основания КПК", "建党", "CPC", "建党", "КПК")
	plaDay        = hday("pla-day", "建军节", "PLA Day", "建軍節", "День НОАК", "建军", "PLA", "建軍", "НОАК")
	teachersDay   = hday("teachers-day", "教师节", "Teachers' Day", "教師の日", "День учителя", "教师", "Teach", "教師", "Учит.")
	nationalDay   = hday("national-day", "国庆", "National Day", "国慶節", "День образования КНР", "国庆", "PRC", "国慶", "КНР")
	halloween     = hday("halloween", "万圣节", "Halloween", "ハロウィン", "Хэллоуин", "万圣", "Hall", "ハロ", "Хэл.")
	christmasEve  = hday("christmas-eve", "平安夜", "Christmas Eve", "クリスマスイブ", "Сочельник", "平安夜", "Eve", "イブ", "Соч.")
	christmas     = hday("christmas", "圣诞", "Christmas", "クリスマス", "Рождество", "圣诞", "Xmas", "Xmas", "Рожд.")
	boxingDay     = hday("boxing-day", "节礼日", "Boxing Day", "ボクシング・デー", "День подарков", "节礼", "Box", "Box", "Под.")
	newYearsEve   = hday("new-years-eve", "跨年夜", "New Year's Eve", "大晦日", "Канун Нового года", "跨年", "NYE", "大晦日", "Канун")
	springFest    = hday("spring-festival", "春节", "Spring Festival", "春節", "Праздник весны", "春节", "Chun", "春節", "Весна")
	lanternFest   = hday("lantern", "元宵", "Lantern Festival", "元宵節", "Праздник фонарей", "元宵", "Yuan", "元宵", "Фонар.")
	dragonHead    = hday("dragon-head", "龙抬头", "Dragon Head Raising", "龍抬頭", "День дракона", "龙抬头", "Long", "龍抬", "Драк.")
	dragonBoat    = hday("dragon-boat", "端午", "Dragon Boat Festival", "端午節", "Праздник драконьих лодок", "端午", "Duan", "端午", "Лодки")
	qixi          = hday("qixi", "七夕", "Qixi", "七夕", "Циси", "七夕", "Qixi", "七夕", "Циси")
	ghostFest     = hday("ghost", "中元", "Ghost Festival", "中元節", "Праздник духов", "中元", "Ghost", "中元", "Духи")
	midAutumn     = hday("mid-autumn", "中秋", "Mid-Autumn Festival", "中秋節", "Праздник середины осени", "中秋", "Moon", "中秋", "Осень")
	doubleNinth   = hday("double-ninth", "重阳", "Double Ninth", "重陽の節句", "Праздник двойной девятки", "重阳", "Chong", "重陽", "Чунъян")
	laba          = hday("laba", "腊八", "Laba Festival", "臘八節", "Праздник Лаба", "腊八", "Laba", "臘八", "Лаба")
	littleNewYear = hday("little-new-year", "北方小年", "Little New Year", "小正月", "Малый Новый год", "小年", "Xiao", "小年", "МалНГ")
	lunarEve      = hday("lunar-eve", "除夕", "Lunar New Year's Eve", "旧大晦日", "Канун Праздника весны", "除夕", "Chuxi", "除夕", "Канун")
	qingming      = hday("qingming", "清明", "Qingming", "清明", "Цинмин", "清明", "Qing", "清明", "Цинмин")
	easterDay     = hday("easter", "复活节", "Easter", "イースター", "Пасха", "复活", "Easter", "復活", "Пасха")
	thanksgiving  = hday("thanksgiving", "感恩节", "Thanksgiving", "感謝祭", "День благодарения", "感恩", "Thanks", "感謝", "Благ.")
	mothersDay    = hday("mothers-day", "母亲节", "Mother's Day", "母の日", "День матери", "母亲", "Mom", "母の日", "Мать")
	fathersDay    = hday("fathers-day", "父亲节", "Father's Day", "父の日", "День отца", "父亲", "Dad", "父の日", "Отец")
)

var solarFixed = map[[2]int]Holiday{
	{1, 1}:   newYear,
	{2, 14}:  valentines,
	{3, 8}:   womensDay,
	{3, 12}:  arborDay,
	{4, 1}:   aprilFools,
	{5, 1}:   labourDay,
	{5, 4}:   youthDay,
	{6, 1}:   childrensDay,
	{7, 1}:   cpcDay,
	{8, 1}:   plaDay,
	{9, 10}:  teachersDay,
	{10, 1}:  nationalDay,
	{10, 31}: halloween,
	{12, 24}: christmasEve,
	{12, 25}: christmas,
	{12, 26}: boxingDay,
	{12, 31}: newYearsEve,
}

var lunarFixed = map[[2]int]Holiday{
	{1, 1}:   springFest,
	{1, 15}:  lanternFest,
	{2, 2}:   dragonHead,
	{5, 5}:   dragonBoat,
	{7, 7}:   qixi,
	{7, 15}:  ghostFest,
	{8, 15}:  midAutumn,
	{9, 9}:   doubleNinth,
	{12, 8}:  laba,
	{12, 23}: littleNewYear,
}

func holidaysOn(civil time.Time, lunar Day) []Holiday {
	var out []Holiday
	y, m, d := civil.Date()
	if lunar.Valid && !lunar.Leap {
		if h, ok := lunarFixed[[2]int{lunar.LunarMonth, lunar.LunarDay}]; ok {
			out = append(out, h)
		}
		if lunar.LunarMonth == 12 && lunar.LunarDay == lastLunarDay(lunar.LunarYear) {
			out = append(out, lunarEve)
		}
	}
	if h, ok := solarFixed[[2]int{int(m), d}]; ok {
		out = append(out, h)
	}
	if h, ok := termOn(y, civil); ok && !hasID(out, h.ID) {
		out = append(out, h)
	}
	if sameDate(civil, easterDate(y)) {
		out = append(out, easterDay)
	}
	if sameDate(civil, thanksgivingDate(y)) {
		out = append(out, thanksgiving)
	}
	if sameDate(civil, nthWeekday(y, time.May, time.Sunday, 2)) {
		out = append(out, mothersDay)
	}
	if sameDate(civil, nthWeekday(y, time.June, time.Sunday, 3)) {
		out = append(out, fathersDay)
	}
	return out
}

func hasID(hs []Holiday, id string) bool {
	for _, h := range hs {
		if h.ID == id {
			return true
		}
	}
	return false
}

func sameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func nthWeekday(year int, month time.Month, weekday time.Weekday, n int) time.Time {
	d := utcDate(year, int(month), 1)
	offset := (int(weekday) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset+7*(n-1))
}

// easterDate is Easter Sunday of year, Anonymous Gregorian algorithm.
func easterDate(year int) time.Time {
	a := year % 19
	b := year / 100
	c := year % 100
	dd := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - dd - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return utcDate(year, month, day)
}

func thanksgivingDate(year int) time.Time {
	d := utcDate(year, 11, 1)
	offset := (int(time.Thursday) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset+21)
}
