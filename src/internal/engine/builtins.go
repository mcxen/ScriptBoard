package engine

import (
	"embed"
	"slices"
	"strings"
	"sync"
)

//go:embed scripts/*.js
var builtinFS embed.FS

// Builtin is a script that ships with the app. ID is its file name without
// the extension, which is also its ID in the store. Optional built-ins remain
// bundled for existing installs (upgrade, trust, restore) and tests, while fresh
// installs only seed the core set.
type Builtin struct {
	ID       string
	Source   string
	Optional bool
}

var optionalBuiltins = map[string]bool{
	"weight":          true,
	"weather":         true,
	"goldk":           true,
	"world-clock":     true,
	"year-countdown":  true,
	"bing":            true,
	"aqi-neon":        true,
	"gold-kv":         true,
	"hs300":           true,
	"btc":             true,
	"token-hub-usage": true,
}

var cachedBuiltins = sync.OnceValue(func() []Builtin {
	order := []string{
		"weight", "cal", "world-clock", "year-countdown",
		"fx", "bing", "weather", "aqi-neon",
		"gold-kv", "goldk", "hs300", "btc",
		"ip-dashboard", "token-hub-usage",
	}
	out := make([]Builtin, 0, len(order))
	for _, id := range order {
		b, err := builtinFS.ReadFile("scripts/" + id + ".js")
		if err != nil {
			panic("missing builtin script " + id + ": " + err.Error())
		}
		trimmed := strings.TrimSpace(id)
		out = append(out, Builtin{
			ID:       trimmed,
			Source:   string(b),
			Optional: optionalBuiltins[trimmed],
		})
	}
	return out
})

// Builtins returns the scripts bundled with the app, in a fixed order.
func Builtins() []Builtin {
	return slices.Clone(cachedBuiltins())
}

// DefaultSource is what a new script starts with.
const DefaultSource = `// 新脚本：render(ctx) 返回要显示的内容。
export function meta() {
  return { name: "新脚本", sources: {} };
}

export function render(ctx) {
  const pts = ctx.metrics.weight ?? [];
  return {
    title: "新脚本",
    big: String(pts.length),
    sub: "条体重记录",
    lines: [],
    chart: null,
  };
}
`

const defaultSourceEN = `// New script: render(ctx) returns what to show.
// ctx.lang is "zh", "en", "ja", or "ru", the language of the user.
export function meta() {
  return { name: "New script", sources: {} };
}

export function render(ctx) {
  const pts = ctx.metrics.weight ?? [];
  return {
    title: "New script",
    big: String(pts.length),
    sub: "weight records",
    lines: [],
    chart: null,
  };
}
`

const defaultSourceJA = `// 新規スクリプト：render(ctx) が表示内容を返します。
// ctx.lang はユーザーの言語（"zh"、"en"、"ja"、"ru"）です。
export function meta() {
  return { name: "新規スクリプト", sources: {} };
}

export function render(ctx) {
  const pts = ctx.metrics.weight ?? [];
  return {
    title: "新規スクリプト",
    big: String(pts.length),
    sub: "件の体重記録",
    lines: [],
    chart: null,
  };
}
`

const defaultSourceRU = `// Новый скрипт: render(ctx) возвращает данные для отображения.
// ctx.lang — язык пользователя ("zh", "en", "ja", "ru").
export function meta() {
  return { name: "Новый скрипт", sources: {} };
}

export function render(ctx) {
  const pts = ctx.metrics.weight ?? [];
  return {
    title: "Новый скрипт",
    big: String(pts.length),
    sub: "записей веса",
    lines: [],
    chart: null,
  };
}
`

// DefaultSourceFor is DefaultSource in the language of the user ("zh", "en", "ja", "ru"),
// falling back to English.
func DefaultSourceFor(lang string) string {
	switch lang {
	case "zh":
		return DefaultSource
	case "ja":
		return defaultSourceJA
	case "ru":
		return defaultSourceRU
	default:
		return defaultSourceEN
	}
}
