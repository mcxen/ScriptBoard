package main

import (
	"os"
	"os/exec"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
)

// Supported languages: 中文 (zh), English (en), 日本語 (ja), and Русский (ru).
// The source text of the UI is Chinese; tr maps it through the per-language
// table (enText, jaText, ruText), falling back to English if a string has no
// entry in the active language, and returning it as-is otherwise.

const (
	langZH = "zh"
	langEN = "en"
	langJA = "ja"
	langRU = "ru"
)

// lang is the language in use: langZH, langEN, langJA, or langRU.
var lang atomic.Value

func init() { lang.Store(langZH) }

// curLang is the language in use.
func curLang() string { return lang.Load().(string) }

// setLang picks the language: "zh", "en", "ja", "ru", or "" to follow the system.
func setLang(choice string) {
	resolved := langZH
	switch choice {
	case langZH, langEN, langJA, langRU:
		resolved = choice
	default:
		resolved = systemLang()
	}
	lang.Store(resolved)
	langSig.Set(resolved)
	locale := ""
	switch choice {
	case langZH:
		locale = "zh-Hans"
	case langEN:
		locale = "en"
	case langJA:
		locale = "ja"
	case langRU:
		locale = "ru"
	}
	mygo.App.SetLocale(locale)
}

func parseLocaleLang(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" || v == "c" || v == "posix" {
		return "", false
	}
	switch {
	case strings.HasPrefix(v, "zh"):
		return langZH, true
	case strings.HasPrefix(v, "ja"):
		return langJA, true
	case strings.HasPrefix(v, "ru"):
		return langRU, true
	default:
		return langEN, true
	}
}

// systemLang reads the language of the computer: the LANG family of variables,
// then the macOS locale. Supported prefixes map to zh, ja, ru; anything else is English.
func systemLang() string {
	for _, k := range []string{"SCRIPTBOARD_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if l, ok := parseLocaleLang(os.Getenv(k)); ok {
			return l
		}
	}
	if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
		if l, ok := parseLocaleLang(string(out)); ok {
			return l
		}
	}
	return langEN
}

func textTable(l string) map[string]string {
	switch l {
	case langEN:
		return enText
	case langJA:
		return jaText
	case langRU:
		return ruText
	default:
		return nil
	}
}

// tr translates a UI string, falling back to English when a non-Chinese
// language has no localized entry.
func tr(s string) string {
	l := curLang()
	if l == langZH {
		return s
	}
	if tbl := textTable(l); tbl != nil {
		if v, ok := tbl[s]; ok {
			return v
		}
	}
	if l != langEN {
		if e, ok := enText[s]; ok {
			return e
		}
	}
	return s
}

// trAll translates a list of strings.
func trAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = tr(s)
	}
	return out
}

// trMeta translates component metadata that may originate in either Chinese
// (builtin JS scripts) or English (builtin .bar bundles). Missing localizations
// fall back to English.
func trMeta(s string) string {
	if s == "" {
		return s
	}
	l := curLang()
	if l == langZH {
		if z, ok := zhMetaText[s]; ok {
			return z
		}
		return s
	}
	if tbl := textTable(l); tbl != nil {
		if v, ok := tbl[s]; ok {
			return v
		}
	}
	if l != langEN {
		if e, ok := enText[s]; ok {
			return e
		}
	}
	return s
}

var zhMetaText = map[string]string{
	"Memory alert (MiB)":                                             "内存提醒阈值 (MiB)",
	"Set to 0 to turn off memory alerts.":                            "设为 0 可关闭内存提醒。",
	"Local ScriptBoard health, memory trends and component reports.": "查看本机 ScriptBoard 的运行状态、内存趋势和组件上报。",
	"Ping Monitor":          "Ping 监控",
	"Daily water goal (ml)": "每日饮水目标 (ml)",
	"Daily stands":          "每日站立次数",
	"Cup size":              "每杯容量",
	"Quickly ping hosts from this machine to inspect RTT latency, jitter, packet loss, and history.": "快速 Ping 检测本机到目标主机的延迟、抖动、丢包率与历史趋势。",
	"Target Host": "目标主机",
	"Hostname or IP address (for example 223.5.5.5, 1.1.1.1, github.com).": "主机名或 IP 地址（例如 223.5.5.5、1.1.1.1、github.com）。",
	"Ping Count": "发包数",
	"1 packet":   "1 个包",
	"3 packets":  "3 个包",
	"5 packets":  "5 个包",
	"Current conditions, 12-hour and 6-day forecasts for any city, via Open-Meteo.": "通过 Open-Meteo 获取任意城市的实时天气、12 小时曲线与 6 日预报。",
	"Location": "城市 / 坐标",
	"City name, or coordinates such as 52.52,13.41.": "城市名或经纬度坐标（如 52.52,13.41）。",
	"Units":              "单位",
	"Metric (°C, km/h)":  "公制 (°C, km/h)",
	"Imperial (°F, mph)": "英制 (°F, mph)",
}

// appName is the name of the app in the language in use.
func appName() string {
	if curLang() == langZH {
		return "盯盯板"
	}
	return "ScriptBoard"
}
