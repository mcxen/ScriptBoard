package calendar

import "time"

// jieqi is the 24 solar terms, in order from 小寒. 清明 is the public holiday
// already named qingming; the others are quieter 节气.
var jieqi = []Holiday{
	term("xiaohan", "小寒", "Minor Cold", "小寒", "Малые холода", "小寒", "Cold", "小寒", "М.Хол"),
	term("dahan", "大寒", "Major Cold", "大寒", "Большие холода", "大寒", "Cold", "大寒", "Б.Хол"),
	term("lichun", "立春", "Start of Spring", "立春", "Начало весны", "立春", "Spring", "立春", "Весна"),
	term("yushui", "雨水", "Rain Water", "雨水", "Дождевая вода", "雨水", "Rain", "雨水", "Дожди"),
	term("jingzhe", "惊蛰", "Awakening of Insects", "啓蟄", "Пробуждение насекомых", "惊蛰", "Bugs", "啓蟄", "Проб."),
	term("chunfen", "春分", "Spring Equinox", "春分", "Весеннее равноденствие", "春分", "Equi", "春分", "Равн."),
	qingming,
	term("guyu", "谷雨", "Grain Rain", "穀雨", "Хлебные дожди", "谷雨", "Grain", "穀雨", "Хл.Д."),
	term("lixia", "立夏", "Start of Summer", "立夏", "Начало лета", "立夏", "Sum", "立夏", "Лето"),
	term("xiaoman", "小满", "Grain Buds", "小満", "Малое созревание", "小满", "Buds", "小満", "Созр."),
	term("mangzhong", "芒种", "Grain in Ear", "芒種", "Колошение хлебов", "芒种", "Ear", "芒種", "Колос"),
	term("xiazhi", "夏至", "Summer Solstice", "夏至", "Летнее солнцестояние", "夏至", "Sol", "夏至", "Солн."),
	term("xiaoshu", "小暑", "Minor Heat", "小暑", "Малая жара", "小暑", "Heat", "小暑", "М.Жар"),
	term("dashu", "大暑", "Major Heat", "大暑", "Большая жара", "大暑", "Heat", "大暑", "Б.Жар"),
	term("liqiu", "立秋", "Start of Autumn", "立秋", "Начало осени", "立秋", "Aut", "立秋", "Осень"),
	term("chushu", "处暑", "End of Heat", "処暑", "Прекращение жары", "处暑", "Heat", "処暑", "Пр.Ж."),
	term("bailu", "白露", "White Dew", "白露", "Белые росы", "白露", "Dew", "白露", "Росы"),
	term("qiufen", "秋分", "Autumn Equinox", "秋分", "Осеннее равноденствие", "秋分", "Equi", "秋分", "Равн."),
	term("hanlu", "寒露", "Cold Dew", "寒露", "Холодные росы", "寒露", "Dew", "寒露", "Х.Рос"),
	term("shuangjiang", "霜降", "Frost", "霜降", "Выпадение инея", "霜降", "Frost", "霜降", "Иней"),
	term("lidong", "立冬", "Start of Winter", "立冬", "Начало зимы", "立冬", "Win", "立冬", "Зима"),
	term("xiaoxue", "小雪", "Minor Snow", "小雪", "Малый снег", "小雪", "Snow", "小雪", "М.Сн"),
	term("daxue", "大雪", "Major Snow", "大雪", "Большой снег", "大雪", "Snow", "大雪", "Б.Сн"),
	term("dongzhi", "冬至", "Winter Solstice", "冬至", "Зимнее солнцестояние", "冬至", "Sol", "冬至", "Солн."),
}

func term(id, zh, en, ja, ru, shortZH, shortEN, shortJA, shortRU string) Holiday {
	h := hday(id, zh, en, ja, ru, shortZH, shortEN, shortJA, shortRU)
	h.Term = true
	return h
}

// sTermInfo is minutes from 1900 小寒 for each term, from jjonline/calendar.js.
var sTermInfo = []int64{
	0, 21208, 42467, 63836, 85337, 107014, 128867, 150921,
	173149, 195551, 218072, 240693, 263343, 285989, 308563, 331033,
	353350, 375494, 397447, 419210, 440795, 462224, 483532, 504758,
}

func termOn(year int, civil time.Time) (Holiday, bool) {
	if year < minYear || year > maxYear {
		return Holiday{}, false
	}
	for n, h := range jieqi {
		if sameDate(civil, solarTermDate(year, n)) {
			return h, true
		}
	}
	return Holiday{}, false
}

// solarTermDate is term n (0 = 小寒) of year, UTC civil date.
func solarTermDate(year, n int) time.Time {
	if n < 0 || n >= len(sTermInfo) {
		return time.Time{}
	}
	const yearMs = 31556925974.7
	base := time.Date(1900, 1, 6, 2, 5, 0, 0, time.UTC).UnixMilli()
	ms := int64(yearMs*float64(year-1900)) + sTermInfo[n]*60000 + base
	t := time.UnixMilli(ms).UTC()
	return utcDate(t.Year(), int(t.Month()), t.Day())
}
