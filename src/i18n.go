package main

import (
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
)

// Two languages: 中文 and English. The source text of the UI is Chinese;
// tr maps it to English through the table in i18n_en.go when English is the
// language in use, and returns it as it is otherwise. A string with no entry
// in the table also shows as it is, so a missed string is untranslated, never
// blank.

const (
	langZH = "zh"
	langEN = "en"
)

// lang is the language in use: langZH or langEN.
var lang atomic.Value

func init() { lang.Store(langZH) }

// curLang is the language in use.
func curLang() string { return lang.Load().(string) }

// setLang picks the language: "zh", "en", or "" to follow the system.
func setLang(choice string) {
	resolved := langZH
	switch choice {
	case langZH, langEN:
		resolved = choice
	default:
		resolved = systemLang()
	}
	lang.Store(resolved)
	langSig.Set(resolved)
}

// systemLang reads the language of the computer: the LANG family of variables,
// then the macOS locale. Anything that is not Chinese is English.
func systemLang() string {
	for _, k := range []string{"SCRIPTBOARD_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.ToLower(os.Getenv(k)); v != "" && v != "c" && v != "posix" {
			if strings.HasPrefix(v, "zh") {
				return langZH
			}
			return langEN
		}
	}
	if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(string(out))), "zh") {
			return langZH
		}
		return langEN
	}
	return langZH
}

// tr translates a UI string.
func tr(s string) string {
	if curLang() == langEN {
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
// (builtin JS scripts) or English (builtin .bar bundles).
func trMeta(s string) string {
	if s == "" {
		return s
	}
	if curLang() == langEN {
		if e, ok := enText[s]; ok {
			return e
		}
		return s
	}
	if z, ok := zhMetaText[s]; ok {
		return z
	}
	return s
}

var zhMetaText = map[string]string{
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
	"Units":            "单位",
	"Metric (°C, km/h)": "公制 (°C, km/h)",
	"Imperial (°F, mph)": "英制 (°F, mph)",
}

// appName is the name of the app in the language in use.
func appName() string {
	if curLang() == langEN {
		return "ScriptBoard"
	}
	return "盯盯板"
}
