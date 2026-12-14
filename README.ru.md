<div align="center">

# ScriptBoard

**Нативное приложение для рабочего стола, строки меню и плавающих дашбордов на лёгких скриптах — без Electron.**

[![CI](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml/badge.svg)](https://github.com/mcxen/ScriptBoard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mcxen/ScriptBoard)](https://github.com/mcxen/ScriptBoard/releases/latest)
[![Website](https://img.shields.io/badge/Website-scriptboard.pages.dev-172554)](https://scriptboard.pages.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-4B5563.svg)](LICENSE)

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [فارسی](README.fa.md) · **Русский**

</div>

---

**ScriptBoard** — кроссплатформенное нативное приложение, созданное на **Go**, **MyGo** и встроенном JavaScript-движке **moejs**. Напишите небольшой ES-модуль или декларативный `.bar`-виджет один раз — и он одновременно отобразится как **карточка на главном дашборде**, **панель или выпадающее меню в строке меню** и **плавающая строка состояния, всегда остающаяся поверх других окон**. Встроенный **MCP-сервер** позволяет ИИ-агентам создавать, проверять и визуально просматривать виджеты.

> Интерактивная демонстрация: [scriptboard.pages.dev](https://scriptboard.pages.dev)

![Главный экран, светлая тема](docs/images/readme-home-light.png)
![Главный экран, тёмная тема](docs/images/readme-home-dark.png)

<details>
<summary>Больше скриншотов (сетевой Bento · управление строкой меню · визуальный и кодовый редактор · маркет сообщества · скин Mac OS 9)</summary>

![Сетевой экран](docs/images/readme-home-network.png)
![Управление строкой меню](docs/images/readme-bar-studio.png)
![Детали компонента и предпросмотр](docs/images/readme-component-detail.png)
![Открытый маркет сообщества](docs/images/readme-community-market.png)
![Главный экран в скине Mac OS 9](docs/images/readme-mac9-home.png)

</details>

## Ключевые возможности

- **Нативное ядро без Electron**: Go + MyGo v1.0 и `moejs` — низкое потребление памяти, быстрый запуск и плавный фоновый опрос.
- **Более 18 встроенных графиков и виджетов**: линейные, площадные, свечные (автоматическая агрегация OHLC), датчик, тепловая карта, мультипанель, индикатор выполнения (включая неон и LED-матрицу), прогресс-кольцо, пончик, чек-лист, KV-панель, обратный отсчёт, мировые и аналоговые часы, сетка активности, интерактивная таблица, сетевой Bento и лунно-солнечный календарь.
- **Единая строка меню, XML `.bar` и плавающая панель**: обычные JS-скрипты и декларативные `.bar`-виджеты, поддержка нескольких дисплеев, Cookie-сессий, боковых доков и кроссплатформенной плавающей панели.
- **Визуальный и кодовый редактор, нативные таблицы данных**: 10 готовых шаблонов с бесшовной заменой совместимых компонентов, живой предпросмотр рядом и таблицы Excel/CSV без кода.
- **Встроенный MCP-сервер для ИИ-агентов**: включите HTTP MCP в *Настройки → MCP-сервер* или запустите `sbmcp` через stdio, чтобы Claude Code, Cursor или Codex могли создавать, проверять, запускать и визуально просматривать виджеты (`bar_preview`, скриншоты светлой и тёмной темы).
- **Устойчивые источники данных и локальная аналитика ИИ**: периодический опрос по нескольким протоколам (`http/curl`, `tcp`, `file`, `exec`) с повторами, резервными URL и предохранителем; плюс локальная аналитика журналов Claude Code.
- **Открытый маркетплейс сообщества и приватность local-first**: маркетплейс на GitHub без входа ([`mcxen/ScriptBoard-Market`](https://github.com/mcxen/ScriptBoard-Market)), отдельные разрешения для каждого скрипта, скины Paper & Ink и классический Mac OS 9, автоматические обновления с подписью Ed25519.

## Скачивание и установка

Скачайте последнюю сборку со страницы [GitHub Releases](https://github.com/mcxen/ScriptBoard/releases/latest):

| Платформа | Пакет |
| --- | --- |
| **macOS** (Apple Silicon и Intel) | `scriptboard-<version>.dmg` |
| **Windows** (amd64 / arm64) | `scriptboard-setup-<version>-amd64.exe`, `…-arm64.exe` |
| **Linux** (amd64 / arm64) | `scriptboard_<version>_amd64.deb`, `…_arm64.deb` или `.tar.gz` |
| **Android** | `scriptboard-<version>.apk` |

- **Первый запуск на macOS**: сборки подписаны ad-hoc без нотаризации. Щёлкните по приложению правой кнопкой мыши → **Открыть** или выполните:
  ```bash
  xattr -dr com.apple.quarantine /Applications/ScriptBoard.app
  ```
- **Windows SmartScreen**: нажмите *Подробнее → Выполнить в любом случае*.
- **Зеркала для скачивания**: в конце примечаний к каждому релизу есть ссылки на зеркало `tvv.tw`; встроенное обновление автоматически проверяет подписи Ed25519.

## Краткий пример

Виджет — это всего две экспортируемые функции ES-модуля; загрузку, кеширование, компоновку, графики и темы берёт на себя нативный хост:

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

## Разработка с помощью ИИ через MCP

Включите **Настройки → MCP-сервер**, чтобы скопировать готовые конфигурации для Claude Code, Cursor или Claude Desktop, либо соберите отдельный stdio-сервер:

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

## Сборка из исходников

Требуется **Go 1.27.3** или новее.

```bash
go run ./src                 # Запустить приложение
go test ./...                # Запустить тесты и создать скриншоты интерфейса
go tool mygo build           # Собрать пакет для текущей платформы
```

## Документация

- [Полное руководство по разработке и архитектуре (на китайском)](docs/development.md) — схемы графиков, спецификация плагинов, источники данных и отказоустойчивость, список инструментов MCP и процесс релиза
- [Руководство по дизайну виджетов строки меню `.bar`](docs/bar-design-guide.md) — декларативная XML-разметка, `$ui.navStack` и `$ui.worldMap`
- [Система дизайна](DESIGN.md) — визуальные токены и типографика Paper & Ink
- [Открытый маркет сообщества](https://github.com/mcxen/ScriptBoard-Market) — публичный репозиторий виджетов

## Лицензия

[MIT](LICENSE) © 2026 mcxen
