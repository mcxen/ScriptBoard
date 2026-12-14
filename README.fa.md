<div align="center" dir="rtl">

# ScriptBoard

**داشبورد بومی دسکتاپ، نوار منو و پنجرهٔ شناور با اسکریپت‌های سبک — بدون Electron.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · **فارسی** · [Русский](README.ru.md)

</div>

---

**ScriptBoard** یک برنامهٔ بومی چندپلتفرمی است که با **Go**، **MyGo** و موتور جاسازی‌شدهٔ **moejs** ساخته شده است. کافی است یک ماژول کوچک ES یا ویجت XML declarative با پسوند `.bar` بنویسید تا هم‌زمان به‌صورت **کارت داشبورد خانه**، **پنل یا منوی کشویی نوار منو** و **نوار وضعیت شناور همیشه در بالا** نمایش داده شود. یک **سرور MCP** داخلی هم دارد تا عامل‌های کدنویسی هوش مصنوعی بتوانند ویجت‌ها را بسازند، آزمایش کنند و به‌صورت بصری بررسی کنند.

> نمایش تعاملی: [scriptboard.pages.dev](https://scriptboard.pages.dev)

![خانهٔ روشن](docs/images/readme-home-light.png)
![خانهٔ تیره](docs/images/readme-home-dark.png)

<details>
<summary>تصاویر بیشتر (نمای شبکهٔ Bento · مدیریت نوار منو · ویرایشگر بصری و کد · بازار جامعه · پوستهٔ Mac OS 9)</summary>

![نمای شبکه](docs/images/readme-home-network.png)
![مدیریت نوار منو](docs/images/readme-bar-studio.png)
![جزئیات ویجت و پیش‌نمایش](docs/images/readme-component-detail.png)
![بازار جامعهٔ باز](docs/images/readme-community-market.png)
![پوستهٔ Mac OS 9](docs/images/readme-mac9-home.png)

</details>

## نکات برجسته

- **هستهٔ بومی بدون Electron**: با Go + MyGo v1.0 و `moejs` ساخته شده است؛ مصرف حافظهٔ کم، شروع سریع و به‌روزرسانی پس‌زمینهٔ روان.
- **بیش از ۱۸ نمودار و ویجت داخلی**: خطی، ناحیه‌ای، کندل استیک (تجمیع خودکار OHLC)، گیج، نقشهٔ حرارتی، چندپنلی، نوار پیشرفت (شامل نئون و ماتریس LED)، حلقهٔ پیشرفت، دونات، چک‌لیست، پنل KV، شمارش معکوس، ساعت جهانی و عقربه‌ای، شبکهٔ فعالیت روزانه، جدول تعاملی، Bento شبکه و تقویم قمری/شمسی.
- **نوار منوی یکپارچه، XML `.bar` و نوار شناور**: اسکریپت‌های استاندارد JS و ویجت‌های declarative `.bar` را یک‌جا مدیریت کنید؛ با پشتیبانی از چند نمایشگر، نشست‌های Cookie، اتصال به نوار کناری و نوار وضعیت شناور دسکتاپ.
- **ویرایشگر بصری + کد و جدول‌های دادهٔ بومی**: ۱۰ قالب آماده با جای‌گذاری بدون‌اتلاف اجزا، پیش‌نمایش زندهٔ کنار هم و جدول‌های دادهٔ Excel/CSV بدون کدنویسی.
- **سرور MCP داخلی برای عامل‌های هوش مصنوعی**: HTTP MCP را در *تنظیمات → سرور MCP* فعال کنید یا `sbmcp` را روی stdio اجرا کنید تا Claude Code، Cursor یا Codex بتوانند ویجت بسازند، بررسی کنند، اجرا کنند و پیش‌نمایش روشن/تیره بگیرند (`bar_preview`).
- **فیدهای مقاوم و مصرف محلی هوش مصنوعی**: واکشی دوره‌ای چندپروتکلی (`http/curl`، `tcp`، `file`، `exec`) با تلاش مجدد، نشانی‌های جایگزین و مدارشکن؛ به‌همراه تحلیل محلی گزارش‌های Claude Code.
- **بازار جامعهٔ متن‌باز و حریم خصوصی محلی‌محور**: بازار متن‌باز مبتنی بر GitHub ([`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market))، مجوزهای حساس به‌ازای هر اسکریپت، دو پوستهٔ Paper & Ink و Mac OS 9، و به‌روزرسانی خودکار با امضای Ed25519.

## دانلود و نصب

آخرین نسخه را از [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) دریافت کنید:

| پلتفرم | بسته |
| --- | --- |
| **macOS** (Apple Silicon و Intel) | `scriptboard-<version>.dmg` |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`، `…-arm64.exe` |
| **Linux** (amd64 / arm64) | `scriptboard_<version>_amd64.deb`، `…_arm64.deb` یا `.tar.gz` |
| **Android** | `scriptboard-<version>.apk` |

- **اجرای اول macOS**: نسخه‌ها با امضای ad-hoc و بدون notarization منتشر می‌شوند. روی برنامه راست‌کلیک کنید → **Open**، یا اجرا کنید:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: روی *More info → Run anyway* کلیک کنید.
- **دانلود از آینه**: هر انتشار لینک‌های آینهٔ `tvv.tw` را در انتهای یادداشت‌های انتشار دارد و به‌روزرسانی درون‌برنامه‌ای امضاهای Ed25519 را خودکار بررسی می‌کند.

## نمونهٔ کوتاه

یک ویجت فقط دو تابع صادرشدهٔ ماژول ES است — دریافت داده، کش، چیدمان، نمودارها و تم همه توسط میزبان بومی انجام می‌شود:

```js
export function meta() {
  return {
    name: "Gold Price",
    icon: "candlestick-chart",
    sources: { spot: "https://example.com/api/gold" },
  };
}

export function render(ctx) {
  const data = ctx.sources.spot ?? {};
  return {
    title: "Gold Spot (CNY/g)",
    big: Number(data.price || 0).toFixed(2),
    sub: data.change || "",
    chart: { type: "line", series: [{ name: "Price", points: data.points || [] }], labels: data.labels || [] },
  };
}
```

## توسعه با کمک هوش مصنوعی از طریق MCP

برای دریافت تنظیمات آمادهٔ Claude Code، Cursor یا Claude Desktop، **تنظیمات → سرور MCP** را روشن کنید — یا سرور مستقل stdio را بسازید:

```bash
go build -o bin/sbmcp ./src/cmd/sbmcp
```

```json
{
  "mcpServers": {
    "scriptboard": { "command": "/abs/path/to/ScriptBoard/bin/sbmcp" }
  }
}
```

## ساخت از سورس

به **Go 1.27.3** یا بالاتر نیاز دارد.

```bash
go run ./src                 # اجرای اپلیکیشن دسکتاپ
go test ./...                # اجرای تست‌ها و تولید اسکرین‌شات‌های رابط کاربری
go tool mygo build           # ساخت بسته برای پلتفرم فعلی
```

## مستندات

- [مرجع کامل توسعه و معماری (چینی)](docs/development.md) — ساختار نمودارها، مشخصات افزونه‌ها، فیدهای داده و دسترس‌پذیری بالا، فهرست ابزارهای MCP و روند انتشار
- [راهنمای طراحی ویجت نوار منو `.bar`](docs/bar-design-guide.md) — چیدمان XML declarative، `$ui.navStack` و `$ui.worldMap`
- [سیستم طراحی](DESIGN.md) — توکن‌های بصری و قواعد تایپوگرافی Paper & Ink
- [بازار جامعهٔ باز](https://github.com/mcxen/ScriptBoard-Market) — مخزن عمومی ویجت‌ها

## مجوز

[MIT](LICENSE) © 2026 mcxen
