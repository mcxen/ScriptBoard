<div align="center" dir="rtl">

# ScriptBoard

**داشبورد بومی دسکتاپ، نوار منو و پنجرهٔ شناور با Go برای اسکریپت‌های جاوااسکریپت و `.bar`.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![Market](https://img.shields.io/badge/Community%20Market-Browse%20Widgets-2A7B62)](https://b.xpai.uk/ScriptBoard-Market/)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · **فارسی** · [Русский](README.ru.md)

</div>

---

<div dir="rtl">

اگر برای پیگیری نرخ ارز، تأخیر سرورها، سهمیهٔ API یا وضعیت کارهای محلی مدام بین تب‌های مرورگر، ابزارهای نوار منو و اسکریپت‌های پراکنده جابه‌جا می‌شوید، **ScriptBoard** همهٔ آن‌ها را در یک برنامهٔ بومی جمع می‌کند. با نوشتن یک ماژول کوتاه جاوااسکریپت یا فایل اعلانی `.bar` می‌توانید همان ویجت را در **صفحهٔ اصلی**، **پنل نوار منو** و **پنجرهٔ شناور دسکتاپ** نمایش دهید.

این کلاینت با Go، رابط بومی MyGo و موتور داخلی `moejs` ساخته شده و Chromium یا Node.js همراه آن بسته‌بندی نمی‌شود. سرور داخلی MCP نیز به ابزارهایی مانند Claude Code، Cursor و Codex اجازه می‌دهد ویجت بسازند، بررسی کنند و پیش‌نمایش روشن و تیره بگیرند.

[دانلود](#دانلود-و-نصب) · [مثال سریع](#مثال-سریع) · [مقایسه و اندازه‌گیری‌ها](#مقایسه-و-اندازه‌گیری‌ها) · [فهرست مستندات](docs/README.md) · [تغییرات](CHANGELOG.md)

> نمایش تعاملی: [scriptboard.pages.dev](https://scriptboard.pages.dev) · بازار جامعه: [ScriptBoard Market](https://b.xpai.uk/ScriptBoard-Market/)

</div>

![خانهٔ روشن](docs/images/readme-home-light.png)
![خانهٔ تیره](docs/images/readme-home-dark.png)

<div dir="rtl">

<sub>نکته: نصب تازه فقط چهار ویجت پایه (تقویم، آب‌وهوا، ریتم و وضعیت ScriptBoard) دارد و هرکدام از بخش <b>Components → More actions → Delete widget</b> قابل حذف است؛ با راه‌اندازی مجدد یا به‌روزرسانی دوباره نصب نمی‌شود. تصاویر بالا چیدمان سفارشی‌شده با ویجت‌های بیشتر را نشان می‌دهند.</sub>

</div>

<details>
<summary>تصاویر بیشتر (نمای شبکهٔ Bento · مدیریت نوار منو · ویرایشگر بصری و کد · بازار جامعه · پوستهٔ Mac OS 9)</summary>

![نمای شبکه](docs/images/readme-home-network.png)
![مدیریت نوار منو](docs/images/readme-bar-studio.png)
![جزئیات ویجت و پیش‌نمایش](docs/images/readme-component-detail.png)
![بازار جامعهٔ باز](docs/images/readme-community-market.png)
![پوستهٔ Mac OS 9](docs/images/readme-mac9-home.png)

</details>

<div dir="rtl">

## مقایسه و اندازه‌گیری‌ها

مقایسهٔ عینی ScriptBoard با روش‌های رایج پایش و ساخت داشبورد شخصی:

| معیار | ScriptBoard | داشبوردهای مبتنی بر Electron | ابزارهای نوار منو (xbar / SwiftBar) | اسکریپت‌های Python + cron |
| --- | --- | --- | --- | --- |
| **رابط و زمان اجرا** | Go + رابط بومی MyGo + موتور داخلی `moejs` | همراه با Chromium + Node.js | فقط منوی بومی سیستم | بدون رابط داخلی (ترمینال یا وب جداگانه) |
| **حجم نصاب دسکتاپ** | **16–23 MB** تک‌معماری؛ **36.7 MB** نسخهٔ جامع macOS | معمولاً 80–150+ MB | معمولاً کمتر از 10 MB | نیازمند محیط Python و وابستگی‌ها |
| **حجم به‌روزرسانی تفاضلی** | **1.6–4.3 MB** (`.delta` با امضای Ed25519) | بستهٔ کامل یا تفاضلی بزرگ | دانلود کامل | به‌روزرسانی دستی |
| **محل‌های نمایش** | یک ویجت برای صفحهٔ اصلی، نوار منو، پنجرهٔ شناور و نمای جزئیات | عمدتاً پنجرهٔ دسکتاپ | فقط منوی کشویی نوار منو | ترمینال یا سرویس وب جداگانه |
| **سکوهای پشتیبانی‌شده** | macOS، Windows، Linux، Android | دسکتاپ | فقط macOS | چندسکویی (بدون رابط واحد) |
| **واکشی داده و نشست** | `http/tcp/file/exec`، SQLite محلی، تمدید کوکی با Keychain/WebView، درگاه محلی Data Fabric | وابسته به برنامه | بر عهدهٔ هر اسکریپت | مدیریت دستی سرویس، تلاش مجدد و کوکی |
| **توسعه با هوش مصنوعی** | MCP داخلی (HTTP / `sbmcp`) با بررسی سندباکس و پیش‌نمایش روشن/تیره | نیازمند اتصال بیرونی | بدون حلقهٔ پیش‌نمایش داخلی | حساس به تفاوت محیط محلی |

### داده‌های اندازه‌گیری‌شده

- **حجم بسته و به‌روزرسانی تفاضلی (`v0.3.16`)**: نصاب Windows معادل `18.4 MB` (amd64) و `16.3 MB` (arm64)، بسته‌های Linux `.deb` / `.rpm` / `.tar.gz` حدود `21.4–23.0 MB`، بستهٔ جامع macOS `.dmg` معادل `36.7 MB` و بستهٔ تفاضلی `.delta` از `v0.3.15` به `v0.3.16` معادل `1.6–4.3 MB`.
- **بنچمارک آفلاین بارگذاری `.sba`** (Linux amd64، Go 1.27.3، `GOMAXPROCS=2`، `CGO_ENABLED=0`؛ اندازه‌گیری خواندن بسته تا نخستین اسنپ‌شات VM، نه زمان شروع کل فرایند سیستم‌عامل یا نرخ فریم GPU):
  - میانهٔ بارگذاری سرد ویجت سبک `.sba`: **1.15–2.12 ms**؛ بازرندر گرم: **0.04–0.09 ms** ([گزارش و دستور بازتولید](docs/sba-bench.md)).
  - ویجت کامل (`Rhythm` با ۳۱ روز دادهٔ SQLite و نماهای سینی، پنل و جزئیات): میانهٔ بارگذاری سرد **14.41 ms** شامل **0.45 ms** برای باز کردن و خواندن SQLite ([بنچمارک Rhythm](docs/sba-rhythm-bench.md)).
  - فهرست‌گیری فقط فراداده از `.sba` (بدون استخراج کد و تصاویر): میانهٔ **0.08–0.32 ms** — حدود **۵ تا ۹ برابر** سریع‌تر از خواندن کامل ZIP قدیمی.

## امکانات اصلی

- **یک ویجت، چند محل نمایش**: صفحهٔ اصلی، نوار منو، پنجرهٔ شناور دسکتاپ و نمای جزئیات را در همان [فضای کاری ویجت](docs/component-surfaces.md) تنظیم و در یک فایل `.sba` بسته‌بندی کنید.
- **نمودارها، قالب‌ها و جدول‌های دادهٔ داخلی**: بیش از ۱۸ نمودار و ویجت (خطی، ناحیه‌ای، کندل استیک OHLC، گیج، نقشهٔ حرارتی، نوار پیشرفت نئون/LED، چک‌لیست، شمارش معکوس، ساعت جهانی و عقربه‌ای، جدول تعاملی، Bento شبکه و تقویم)، ۱۰ قالب بصری با تعویض بدون‌اتلاف و جدول‌های Excel/CSV بدون کدنویسی.
- **واکشی زمان‌بندی‌شده، درگاه محلی و داشبورد از راه دور**: واکشی `http/curl`، `tcp`، `file` و `exec` با تلاش مجدد، نشانی جایگزین و مدارشکن؛ SQLite محلی؛ تحلیل مصرف محلی Claude Code؛ [داشبورد دستگاه‌های راه دور](docs/monitor.md) و [Data Fabric](docs/data-fabric.md) برای ارائهٔ داده‌ها روی HTTP/SSE محلی.
- **جریان کار MCP برای ابزارهای هوش مصنوعی**: HTTP MCP را در تنظیمات فعال کنید یا `sbmcp` را روی stdio اجرا کنید تا Claude Code، Cursor یا Codex ویجت بسازند و پیش‌نمایش روشن/تیره بگیرند (`bar_preview`).
- **محلی‌محور و جزئیات کاربردی**: داده‌ها و نشست‌ها روی دستگاه شما می‌مانند؛ [بازار جامعه](https://github.com/mcxen/ScriptBoard-Market) روی GitHub بدون نیاز به ورود در دسترس است؛ دسترسی هر اسکریپت به فایل و فرمان جداگانه تأیید می‌شود؛ دو پوستهٔ Paper & Ink و Mac OS 9 و به‌روزرسانی با امضای Ed25519 دارد؛ روی macOS آینهٔ محلی نوار منو نیز در دسترس است (بزرگ‌نمایی ۱ تا ۴ برابر، قطع دوربین هنگام بستن، بدون ضبط صدا یا تصویر).

## دانلود و نصب

آخرین نسخه را از [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest) دریافت کنید:

| سکو | بسته | حجم تقریبی (`v0.3.16`) |
| --- | --- | --- |
| **macOS** (Apple Silicon و Intel) | `scriptboard-<version>.dmg` | 36.7 MB |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`، `…-arm64.exe` | 18.4 MB / 16.3 MB |
| **Linux** (amd64 / arm64) | `.deb`، `.rpm` یا `.tar.gz` | 21.4–23.0 MB |
| **Android** | `scriptboard-<version>.apk` | Multi-ABI APK |

- **نخستین اجرا در macOS**: بسته‌ها با امضای ad-hoc و بدون notarization منتشر می‌شوند. پس از انتقال به Applications، راست‌کلیک ← **Open** را بزنید یا یک بار اجرا کنید:

</div>

```bash
xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
```

<div dir="rtl">

- **Windows SmartScreen**: روی *More info ← Run anyway* کلیک کنید.
- **آینه‌های دانلود**: در انتهای هر انتشار پیوند آینهٔ `tvv.tw` قرار دارد و به‌روزرسانی داخلی امضای Ed25519 را بررسی می‌کند.

## مثال سریع

یک اسکریپت جدید بسازید و کد زیر را ذخیره کنید. این نمونه کاملاً آفلاین اجرا می‌شود و **22 ms** را همراه با نمودار خطی شش‌نقطه‌ای نمایش می‌دهد.

</div>

```js
export function meta() {
  return { name: "Edge latency", icon: "activity" };
}

export function render() {
  const points = [18, 26, 17, 21, 28, 22];
  return {
    title: "Edge latency",
    big: `${points[points.length - 1]} ms`,
    chart: { type: "line", series: [{ name: "Latency", points }] },
  };
}
```

<div dir="rtl">

## توسعه با هوش مصنوعی از طریق MCP

در **تنظیمات ← سرور MCP** پیکربندی آمادهٔ Claude Code، Cursor یا Claude Desktop را کپی کنید یا سرور مستقل stdio را بسازید:

</div>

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

<div dir="rtl">

## ساخت از کد منبع

نیازمند **Go 1.27.3+** است.

</div>

```bash
go run ./src                 # اجرای برنامهٔ دسکتاپ
go test ./...                # اجرای آزمون‌ها و تولید تصاویر رابط کاربری
go tool mygo build           # ساخت بسته برای سکوی فعلی
```

<div dir="rtl">

## مستندات

- [فهرست مستندات (中文)](docs/README.md) · [داشبورد از راه دور](docs/monitor.md) · [Data Fabric](docs/data-fabric.md)
- [مرجع کامل توسعه و معماری (中文)](docs/development.md)
- [بسته‌های SBA](docs/sba.md) · [بنچمارک‌ها](docs/sba-bench.md) · [بنچمارک Rhythm](docs/sba-rhythm-bench.md)
- [راهنمای طراحی ویجت نوار منو `.bar`](docs/bar-design-guide.md)
- [سامانهٔ طراحی (`DESIGN.md`)](DESIGN.md)
- [بازار جامعه](https://github.com/mcxen/ScriptBoard-Market)

## مجوز

[MIT](LICENSE) © 2026 mcxen

</div>
