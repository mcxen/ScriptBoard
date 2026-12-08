package engine

import (
	"strconv"

	"scriptboard/src/internal/calendar"
)

func normEngineLang(lang string) string {
	switch lang {
	case "zh", "ja", "ru":
		return lang
	default:
		return "en"
	}
}

func finishCalendar(res *Result, in Input) {
	if res == nil || res.Chart == nil || res.Chart.Type != "calendar" {
		return
	}
	lang := normEngineLang(in.Lang)
	day := calendar.Lookup(in.Now)
	if res.Title == "" {
		switch lang {
		case "zh":
			res.Title = "日历"
		case "ja":
			res.Title = "カレンダー"
		case "ru":
			res.Title = "Календарь"
		default:
			res.Title = "Calendar"
		}
	}
	res.Big = strconv.Itoa(day.Time.Day())
	res.Sub = day.Headline(lang)
	res.Stats = calendarStats(day, lang)
	if res.Layout == nil {
		res.Layout = &Layout{Legend: "hide"}
	}
}

func calendarStats(day calendar.Day, lang string) []Stat {
	holiday := "—"
	holidaySub := ""
	if len(day.Holidays) > 0 {
		holiday = day.Holidays[0].Name(lang)
		if len(day.Holidays) > 1 {
			holidaySub = day.Holidays[1].Name(lang)
		}
	}
	var lunarLabel, zodiacLabel, holidayLabel string
	switch lang {
	case "zh":
		lunarLabel, zodiacLabel, holidayLabel = "农历", "生肖", "节日"
	case "ja":
		lunarLabel, zodiacLabel, holidayLabel = "旧暦", "干支", "祝日"
	case "ru":
		lunarLabel, zodiacLabel, holidayLabel = "Лунный", "Зодиак", "Праздник"
	default:
		lunarLabel, zodiacLabel, holidayLabel = "Lunar", "Zodiac", "Holiday"
	}
	lunar := day.LunarDate(lang)
	if lunar == "" {
		lunar = "—"
	}
	zodiac := day.Zodiac(lang)
	if zodiac == "" {
		zodiac = "—"
	}
	return []Stat{
		{Label: lunarLabel, Value: lunar, Sub: day.YearGZ(lang)},
		{Label: zodiacLabel, Value: zodiac},
		{Label: holidayLabel, Value: holiday, Sub: holidaySub},
	}
}
