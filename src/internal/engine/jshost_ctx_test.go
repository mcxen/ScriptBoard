package engine

import (
	"context"
	"strings"
	"testing"
	"time"
)

const ctxDecoratorScript = `
export function meta(ctx) {
  return {
    name: ctx.t("中文名", "English Name"),
    version: ctx.format.number(1234.5, 2),
    sources: {}
  };
}
export function render(ctx) {
  return {
    title: ctx.t("标题", "Title"),
    big: ctx.format.compact(12345, { lang: ctx.lang }),
    sub: ctx.format.dateTime(1700000000000, { offset: 480 }),
    lines: [
      ctx.format.pad2(7),
      ctx.format.percent(0.5),
      ctx.format.bytes(2048),
      ctx.format.duration(3725000, { lang: ctx.lang }),
      ctx.format.relative(1700000000000 - 60000, { now: 1700000000000, lang: ctx.lang }),
      ctx.format.number(1234567, { decimals: 1 }),
      ctx.format.money(12.5, "CNY", 1)
    ],
    chart: null
  };
}
`

func TestCtxDecoratorTAndFormatZh(t *testing.T) {
	s, err := CompileLang("ctx-zh.js", ctxDecoratorScript, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if s.Meta.Name != "中文名" || s.Meta.Version != "1,234.50" {
		t.Fatalf("meta zh = %+v", s.Meta)
	}
	res, err := s.Run(context.Background(), Input{Now: time.UnixMilli(1700000000000), Lang: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "标题" {
		t.Errorf("title = %q", res.Title)
	}
	if res.Big != "1.2万" {
		t.Errorf("compact zh = %q, want 1.2万", res.Big)
	}
	if res.Sub != "2023-11-15 06:13:20" {
		t.Errorf("dateTime = %q, want 2023-11-15 06:13:20", res.Sub)
	}
	wantLines := []string{"07", "50%", "2 KiB", "1时2分5秒", "1 分钟前", "1,234,567.0", "¥12.5"}
	if len(res.Lines) != len(wantLines) {
		t.Fatalf("lines = %v", res.Lines)
	}
	for i, want := range wantLines {
		if res.Lines[i] != want {
			t.Errorf("line[%d] = %q, want %q (all=%v)", i, res.Lines[i], want, res.Lines)
		}
	}
}

func TestCtxDecoratorTAndFormatEn(t *testing.T) {
	s, err := CompileLang("ctx-en.js", ctxDecoratorScript, "en")
	if err != nil {
		t.Fatal(err)
	}
	if s.Meta.Name != "English Name" {
		t.Fatalf("meta en name = %q", s.Meta.Name)
	}
	res, err := s.Run(context.Background(), Input{Now: time.UnixMilli(1700000000000), Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "Title" {
		t.Errorf("title = %q", res.Title)
	}
	if res.Big != "12.3K" {
		t.Errorf("compact en = %q, want 12.3K", res.Big)
	}
	if len(res.Lines) < 5 || res.Lines[3] != "1h 2m 5s" || res.Lines[4] != "1 min ago" {
		t.Errorf("en lines = %v", res.Lines)
	}
}

func TestCtxDecoratorNonObjectArgSafe(t *testing.T) {
	s, err := Compile("echo.js", `export function meta(){return {name:"echo",sources:{}}}; export function echo(x){ return x; }`)
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{`"hello"`, `null`, `42`, `true`} {
		var out any
		if _, err := s.invoke(context.Background(), "echo", arg, &out); err != nil {
			t.Fatalf("arg %s: %v", arg, err)
		}
	}
}

func TestCtxDecoratorPreservesExistingMembers(t *testing.T) {
	s, err := Compile("conflict.js", `
export function meta(){return {name:"conflict",sources:{}}};
export function render(ctx) {
  ctx.t = function () { return "custom-t"; };
  ctx.format = { number: function () { return "custom-num"; } };
  return { title: ctx.t(), big: ctx.format.number(), sub: ctx.format.pad2(3), lines: [], chart: null };
}`)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run(context.Background(), Input{Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "custom-t" || res.Big != "custom-num" || res.Sub != "03" {
		t.Fatalf("conflict result = %+v", res)
	}
}

func TestCtxDecoratorIANAZoneBridge(t *testing.T) {
	s, err := CompileLang("iana.js", `
export function meta(ctx) {
  return { name: "tz-" + ctx.format.inZone(1780000000000, "Asia/Tokyo", { seconds: false }), sources: {} };
}
export function render(ctx) {
  const w = ctx.zonedTime(Date.UTC(2026, 0, 15, 17, 30), "America/New_York");
  const s = ctx.zonedTime(Date.UTC(2026, 6, 15, 17, 30), "America/New_York");
  return {
    title: ctx.format.inZone(Date.UTC(2026, 0, 15, 17, 30), "America/New_York", { seconds: false }),
    big: String(w.offsetMinutes) + "/" + String(s.offsetMinutes),
    sub: ctx.format.inZone(1700000000000, "Invalid/Zone", { offset: 480, seconds: false }),
    lines: [ctx.zonedTime(1700000000000, "../etc/passwd") === null ? "null-ok" : "bad"],
    chart: null
  };
}`, "en")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(s.Meta.Name, "tz-") {
		t.Fatalf("meta name = %q", s.Meta.Name)
	}
	res, err := s.Run(context.Background(), Input{Now: time.UnixMilli(1700000000000), Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "2026-01-15 12:30" || res.Big != "-300/-240" || res.Sub != "2023-11-15 06:13" {
		t.Fatalf("iana render = %+v", res)
	}
	if len(res.Lines) != 1 || res.Lines[0] != "null-ok" {
		t.Fatalf("invalid zone lines = %v", res.Lines)
	}
}

func TestCtxDecoratorSecondsOffset(t *testing.T) {
	// Host convention is seconds east of UTC (UTC+8 = 28800).
	s, err := Compile("tz.js", `export function meta(){return {name:"tz",sources:{}}}; export function render(ctx){
	  return { title: ctx.format.time(1700000000000), big: "", sub: "", lines: [], chart: null };
	}`)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run(context.Background(), Input{Now: time.UnixMilli(1700000000000), TZOffset: 28800})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.Title, "06:13:20") {
		t.Errorf("time with seconds offset = %q, want 06:13:20", res.Title)
	}
}
