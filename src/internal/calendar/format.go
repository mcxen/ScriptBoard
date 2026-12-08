package calendar

import (
	"fmt"
	"strconv"
	"time"
)

var (
	ganZH = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	zhiZH = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
	ganEN = []string{"Jia", "Yi", "Bing", "Ding", "Wu", "Ji", "Geng", "Xin", "Ren", "Gui"}
	zhiEN = []string{"Zi", "Chou", "Yin", "Mao", "Chen", "Si", "Wu", "Wei", "Shen", "You", "Xu", "Hai"}
	ganRU = []string{"Цзя", "И", "Бин", "Дин", "У", "Цзи", "Гэн", "Синь", "Жэнь", "Гуй"}
	zhiRU = []string{"Цзы", "Чоу", "Инь", "Мао", "Чэнь", "Сы", "У", "Вэй", "Шэнь", "Ю", "Сюй", "Хай"}

	zodiacZH = []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	zodiacJA = []string{"鼠", "牛", "虎", "兎", "龍", "蛇", "馬", "羊", "猿", "鶏", "犬", "猪"}
	zodiacEN = []string{"Rat", "Ox", "Tiger", "Rabbit", "Dragon", "Snake", "Horse", "Goat", "Monkey", "Rooster", "Dog", "Pig"}
	zodiacRU = []string{"Крыса", "Бык", "Тигр", "Кролик", "Дракон", "Змея", "Лошадь", "Коза", "Обезьяна", "Петух", "Собака", "Свинья"}

	monthZH = []string{"正", "二", "三", "四", "五", "六", "七", "八", "九", "十", "冬", "腊"}
	nStr1   = []string{"日", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	nStr2   = []string{"初", "十", "廿", "卅"}

	weekZH = []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	weekJA = []string{"日曜", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜"}
	weekRU = []string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"}

	monthsRU = []string{
		"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
		"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
	}
	monthsRUGen = []string{
		"", "января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
)

func normLang(lang string) string {
	switch lang {
	case "zh", "ja", "ru":
		return lang
	default:
		return "en"
	}
}

// YearGZ is the stem-branch of the lunar year: 甲辰 / Jia-Chen / Цзя-Чэнь.
func (d Day) YearGZ(lang string) string {
	if !d.Valid {
		return ""
	}
	ganKey := (d.LunarYear - 3) % 10
	zhiKey := (d.LunarYear - 3) % 12
	if ganKey == 0 {
		ganKey = 10
	}
	if zhiKey == 0 {
		zhiKey = 12
	}
	switch normLang(lang) {
	case "zh", "ja":
		return ganZH[ganKey-1] + zhiZH[zhiKey-1]
	case "ru":
		return ganRU[ganKey-1] + "-" + zhiRU[zhiKey-1]
	default:
		return ganEN[ganKey-1] + "-" + zhiEN[zhiKey-1]
	}
}

// Zodiac is the animal of the lunar year: 龙 / 龍 / Dragon / Дракон.
func (d Day) Zodiac(lang string) string {
	if !d.Valid {
		return ""
	}
	i := (d.LunarYear - 4) % 12
	if i < 0 {
		i += 12
	}
	switch normLang(lang) {
	case "zh":
		return zodiacZH[i]
	case "ja":
		return zodiacJA[i]
	case "ru":
		return zodiacRU[i]
	default:
		return zodiacEN[i]
	}
}

// LunarMonthName is 正月 / 1st month, with 闰 / leap when this day is in a leap month.
func (d Day) LunarMonthName(lang string) string {
	if !d.Valid || d.LunarMonth < 1 || d.LunarMonth > 12 {
		return ""
	}
	switch normLang(lang) {
	case "zh":
		name := monthZH[d.LunarMonth-1] + "月"
		if d.Leap {
			return "闰" + name
		}
		return name
	case "ja":
		name := strconv.Itoa(d.LunarMonth) + "月"
		if d.Leap {
			return "閏" + name
		}
		return name
	case "ru":
		name := fmt.Sprintf("%d-й мес.", d.LunarMonth)
		if d.Leap {
			return "високосный " + name
		}
		return name
	default:
		name := ordinal(d.LunarMonth) + " month"
		if d.Leap {
			return "leap " + name
		}
		return name
	}
}

// LunarDayName is 初一 / 1日 / 1-й д. / 1st.
func (d Day) LunarDayName(lang string) string {
	if !d.Valid {
		return ""
	}
	switch normLang(lang) {
	case "zh":
		return chinaDay(d.LunarDay)
	case "ja":
		return strconv.Itoa(d.LunarDay) + "日"
	case "ru":
		return fmt.Sprintf("%d-й д.", d.LunarDay)
	default:
		return ordinal(d.LunarDay)
	}
}

func chinaDay(d int) string {
	switch d {
	case 10:
		return "初十"
	case 20:
		return "二十"
	case 30:
		return "三十"
	default:
		return nStr2[d/10] + nStr1[d%10]
	}
}

func ordinal(n int) string {
	v := strconv.Itoa(n)
	if n%100 >= 11 && n%100 <= 13 {
		return v + "th"
	}
	switch n % 10 {
	case 1:
		return v + "st"
	case 2:
		return v + "nd"
	case 3:
		return v + "rd"
	default:
		return v + "th"
	}
}

// LunarDate is 正月初一 / 1月1日 / 1-й мес. 1-й д. / 1st month 1st.
func (d Day) LunarDate(lang string) string {
	if !d.Valid {
		return ""
	}
	switch normLang(lang) {
	case "zh", "ja":
		return d.LunarMonthName(lang) + d.LunarDayName(lang)
	default:
		return d.LunarMonthName(lang) + " " + d.LunarDayName(lang)
	}
}

// LunarLine is 甲辰年正月初一 / 甲辰年 1月1日 / Цзя-Чэнь, 1-й мес. 1-й д. / Jia-Chen, 1st month 1st.
func (d Day) LunarLine(lang string) string {
	if !d.Valid {
		return ""
	}
	switch normLang(lang) {
	case "zh":
		return d.YearGZ(lang) + "年" + d.LunarDate(lang)
	case "ja":
		return d.YearGZ(lang) + "年 " + d.LunarDate(lang)
	default:
		return d.YearGZ(lang) + ", " + d.LunarDate(lang)
	}
}

// WeekdayName is 周六 / 土曜 / Сб / Sat.
func (d Day) WeekdayName(lang string) string {
	w := d.Time.Weekday()
	switch normLang(lang) {
	case "zh":
		return weekZH[int(w)]
	case "ja":
		return weekJA[int(w)]
	case "ru":
		return weekRU[int(w)]
	default:
		s := w.String()
		if len(s) >= 3 {
			return s[:3]
		}
		return s
	}
}

// SolarLine is 2024年2月10日 / 10 февраля 2024 / 10 February 2024.
func (d Day) SolarLine(lang string) string {
	y, m, day := d.Time.Date()
	switch normLang(lang) {
	case "zh", "ja":
		return fmt.Sprintf("%d年%d月%d日", y, m, day)
	case "ru":
		return fmt.Sprintf("%d %s %d", day, monthsRUGen[m], y)
	default:
		return fmt.Sprintf("%d %s %d", day, m.String(), y)
	}
}

// MonthTitle is 2024年2月 / Февраль 2024 / February 2024.
func MonthTitle(t time.Time, lang string) string {
	switch normLang(lang) {
	case "zh", "ja":
		return fmt.Sprintf("%d年%d月", t.Year(), t.Month())
	case "ru":
		return monthsRU[t.Month()] + " " + strconv.Itoa(t.Year())
	default:
		return t.Month().String() + " " + strconv.Itoa(t.Year())
	}
}

// Headline is the card's sub line: a holiday when there is one, otherwise the
// lunar date and the weekday.
func (d Day) Headline(lang string) string {
	lunar := d.LunarDate(lang)
	if len(d.Holidays) > 0 {
		name := d.Holidays[0].Name(lang)
		if lunar != "" {
			return name + " · " + lunar
		}
		return name
	}
	if lunar == "" {
		return d.WeekdayName(lang)
	}
	switch normLang(lang) {
	case "zh":
		return "农历" + lunar + " · " + d.WeekdayName(lang)
	case "ja":
		return "旧暦" + lunar + " · " + d.WeekdayName(lang)
	case "ru":
		return "Лунный " + lunar + " · " + d.WeekdayName(lang)
	default:
		return "Lunar " + lunar + " · " + d.WeekdayName(lang)
	}
}

// CellCaption is the second line of a month cell: a holiday's short name, or
// the lunar day (the month's name on the first day). Empty when non-Chinese and
// there is no holiday, so a compact grid stays a grid of numbers.
func (d Day) CellCaption(lang string) string {
	nl := normLang(lang)
	for _, h := range d.Holidays {
		if nl != "zh" && h.Term {
			continue
		}
		return h.Short(lang)
	}
	if !d.Valid {
		return ""
	}
	if nl != "zh" {
		return ""
	}
	if d.LunarDay == 1 {
		return d.LunarMonthName(lang)
	}
	return d.LunarDayName(lang)
}

// EmptyHoliday is the quiet line when the day has none.
func EmptyHoliday(lang string) string {
	switch normLang(lang) {
	case "zh":
		return "这一天没有国际或传统节日"
	case "ja":
		return "この日に祝日・記念日はありません"
	case "ru":
		return "В этот день нет праздников"
	default:
		return "No holiday on this day"
	}
}

// HasHoliday reports whether a holiday of this id falls on the day.
func (d Day) HasHoliday(id string) bool {
	for _, h := range d.Holidays {
		if h.ID == id {
			return true
		}
	}
	return false
}
