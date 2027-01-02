package bar

func init() {
	builtinTemplates = append(builtinTemplates, agyResetsDesktopTemplate)
}

// agyResetsDesktopTemplate is the flagship Desktop Floating Widget showcase
// component built around AgyResets (agyresets.com Gemini quota reset tracker).
// It uses Paper & Ink / Archival Data Palette styling, supports both live API
// polling and deterministic offline sample data, interactive 12W/26W heatmap
// switching, and drill-down announcement timeline inside a floating desktop window.
var agyResetsDesktopTemplate = Template{
	ID:               "agy-resets-desktop",
	Name:             "AgyResets Desktop Widget",
	Style:            "Paper & Ink / Liquid Glass Desktop Pin",
	Category:         "developer",
	Icon:             "rotate-ccw",
	Description:      "Flagship desktop floating widget demo tracking Google Antigravity Gemini quota resets: light tnum hero interval, hairline metric strip, interactive 12W/26W archival heatmap, and drill-down timeline.",
	RecommendedWidth: 344,
	Tags:             []string{"desktop", "widget", "agyresets", "heatmap", "glass", "paper"},
	Features:         []string{"material=\"glass\"", "$ui.topBar", "$ui.hero", "$ui.navStack", "Segmented", "offline sample fallback", "desktop_widget_set"},
	DesignNotes:      "Designed specifically for MyGo 1.0 frameless desktop floating windows (344x396). Uses Archival Data Palette (#23537A weekly, #C26D2D rate limit, #2A7B62 other), zero nested bordered cards, strict tnum readouts, and instant offline fallback so pinning to the desktop always looks sharp.",
	Source: `<bar protocol-version="0"
     version="1.0.0"
     id="agy-resets-desktop"
     title="AgyResets"
     category="developer"
     icon="rotate-ccw"
     description="Desktop floating widget showcase tracking Google Antigravity Gemini quota resets, intervals, 12W/26W heatmap, and announcements (agyresets.com)."
     homepage="https://agyresets.com"
     refresh="15m"
     material="glass">
  <permissions>
    <network origin="https://agyresets.com" />
  </permissions>
  <inputs>
    <input name="weeks" type="select" label="Heatmap Range" default="26">
      <option value="26" label="26 Weeks" />
      <option value="12" label="12 Weeks" />
    </input>
  </inputs>
  <script><![CDATA[
    const API_BASE = "https://agyresets.com/api/v1";
    const WEBSITE_URL = "https://agyresets.com";
    const DAY_MS = 86400000;
    const CACHE_KEY = "agy_resets_desktop_cache_v1";

    const nav = $ui.createNav("overview");

    let rangeWeeks = $metrix.storage.get("weeks") || "";
    let dashboard = loadCached();
    let loading = false;
    let lastError = "";
    let usingSample = false;

    function loadCached() {
      try {
        const raw = $metrix.storage.get(CACHE_KEY);
        if (!raw) return null;
        const parsed = JSON.parse(raw);
        if (parsed && parsed.latest && Array.isArray(parsed.history)) return parsed;
      } catch (_) {}
      return null;
    }

    function saveCached(data) {
      try {
        $metrix.storage.set(CACHE_KEY, JSON.stringify(data));
      } catch (_) {}
    }

    function buildSampleData(nowMs) {
      const offsets = [
        { d: 2, kind: "weekly", author: "antigravity", note: "Scheduled weekly Gemini Pro & Flash quota cycle reset." },
        { d: 9, kind: "weekly", author: "antigravity", note: "Weekly quota window refreshed across desktop & CLI." },
        { d: 13, kind: "rate_limit", author: "statusbot", note: "Temporary peak capacity adjustment & limit recovery." },
        { d: 16, kind: "weekly", author: "antigravity", note: "Regular Monday weekly quota reset completed." },
        { d: 23, kind: "weekly", author: "antigravity", note: "Weekly quota reset announced for all active accounts." },
        { d: 31, kind: "unspecified", author: "antigravity", note: "Maintenance window + early quota bucket replenishment." },
        { d: 38, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 45, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 52, kind: "rate_limit", author: "statusbot", note: "Burst limit lifted after model rollout." },
        { d: 59, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 68, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 75, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 84, kind: "unspecified", author: "antigravity", note: "Quota tier update and fresh reset." },
        { d: 92, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 103, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 112, kind: "rate_limit", author: "statusbot", note: "Rate limit bucket cleared." },
        { d: 121, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 133, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." },
        { d: 147, kind: "weekly", author: "antigravity", note: "Standard weekly reset cycle." }
      ];
      const history = offsets.map(function(item, idx) {
        return {
          id: "sample-" + idx,
          announced_at: new Date(nowMs - item.d * DAY_MS).toISOString(),
          kind: item.kind,
          notes: item.note,
          source: { author: item.author, url: WEBSITE_URL }
        };
      });
      return {
        latest: history[0],
        total: history.length,
        averageDays: 7.4,
        longestDays: 14.0,
        history: history,
        generatedAt: new Date(nowMs).toISOString()
      };
    }

    function pad2(n) {
      return n < 10 ? "0" + n : String(n);
    }

    function nthSundayOfMonthUTC(year, monthIndex, nth) {
      const firstDow = new Date(Date.UTC(year, monthIndex, 1)).getUTCDay();
      const firstSunday = 1 + ((7 - firstDow) % 7);
      return firstSunday + (nth - 1) * 7;
    }

    function isPacificDST(utcMs) {
      const d = new Date(utcMs);
      const y = d.getUTCFullYear();
      const dstStart = Date.UTC(y, 2, nthSundayOfMonthUTC(y, 2, 2), 10, 0, 0);
      const dstEnd = Date.UTC(y, 10, nthSundayOfMonthUTC(y, 10, 1), 9, 0, 0);
      return utcMs >= dstStart && utcMs < dstEnd;
    }

    function toPacificDateKey(utcMs) {
      const offsetHours = isPacificDST(utcMs) ? -7 : -8;
      const d = new Date(utcMs + offsetHours * 3600000);
      return d.getUTCFullYear() + "-" + pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate());
    }

    function todayPacificUTCDate(nowMs) {
      const parts = toPacificDateKey(nowMs).split("-");
      return new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2])));
    }

    function normLang(env) {
      const l = env && env.lang;
      return (l === "zh" || l === "ja" || l === "ru") ? l : "en";
    }
    function tl(lang, zh, en, ja, ru) {
      if (lang === "zh") return zh;
      if (lang === "ja") return ja || en;
      if (lang === "ru") return ru || en;
      return en;
    }

    function formatRelative(iso, nowMs, lang) {
      const ts = Date.parse(iso);
      if (isNaN(ts)) return "--";
      const deltaSec = Math.round((ts - nowMs) / 1000);
      const absSec = Math.abs(deltaSec);
      if (absSec < 45) return tl(lang, "刚刚", "Just now", "たった今", "Только что");
      const units = [
        { s: 31536000, zh: "年", en: "y", ja: "年", ru: "г." },
        { s: 2592000, zh: "个月", en: "mo", ja: "ヶ月", ru: "мес." },
        { s: 604800, zh: "周", en: "w", ja: "週間", ru: "нед." },
        { s: 86400, zh: "天", en: "d", ja: "日", ru: "д." },
        { s: 3600, zh: "小时", en: "h", ja: "時間", ru: "ч." },
        { s: 60, zh: "分钟", en: "m", ja: "分", ru: "мин." }
      ];
      for (let i = 0; i < units.length; i++) {
        if (absSec >= units[i].s) {
          const amount = Math.max(1, Math.abs(Math.round(deltaSec / units[i].s)));
          if (lang === "zh") return amount + " " + units[i].zh + (deltaSec < 0 ? "前" : "后");
          if (lang === "ja") return amount + units[i].ja + (deltaSec < 0 ? "前" : "後");
          if (lang === "ru") return (deltaSec < 0 ? "" : "через ") + amount + " " + units[i].ru + (deltaSec < 0 ? " назад" : "");
          return amount + units[i].en + (deltaSec < 0 ? " ago" : " left");
        }
      }
      return tl(lang, "1 分钟前", "1m ago", "1分前", "1 мин. назад");
    }

    function formatTrayShort(iso, nowMs) {
      const ts = Date.parse(iso);
      if (isNaN(ts)) return "AGY";
      const absSec = Math.abs(Math.round((nowMs - ts) / 1000));
      if (absSec < 60) return "now";
      if (absSec < 3600) return Math.round(absSec / 60) + "m";
      if (absSec < 86400) return Math.round(absSec / 3600) + "h";
      if (absSec < 604800) return Math.round(absSec / 86400) + "d";
      return Math.round(absSec / 604800) + "w";
    }

    function formatLocalDateTime(iso, lang) {
      const ts = Date.parse(iso);
      if (isNaN(ts)) return "--";
      const d = new Date(ts);
      const m = d.getMonth() + 1;
      const day = d.getDate();
      const hh = pad2(d.getHours());
      const mm = pad2(d.getMinutes());
      if (lang === "zh" || lang === "ja") return m + "月" + day + "日 " + hh + ":" + mm;
      if (lang === "ru") return pad2(day) + "." + pad2(m) + " " + hh + ":" + mm;
      return pad2(m) + "/" + pad2(day) + " " + hh + ":" + mm;
    }

    function formatDays(val, lang) {
      if (typeof val !== "number" || !isFinite(val)) return "--";
      const num = Math.abs(val - Math.round(val)) < 0.05 ? String(Math.round(val)) : val.toFixed(1);
      return tl(lang, num + " 天", num + "d", num + "日", num + " д.");
    }

    function kindLabel(kind, lang) {
      if (kind === "weekly") return tl(lang, "每周重置", "Weekly", "週次リセット", "Еженедельно");
      if (kind === "rate_limit") return tl(lang, "触发限流", "Rate limit", "レート制限", "Лимит");
      return tl(lang, "公告重置", "Notice", "告知リセット", "Уведомление");
    }

    function kindTone(kind) {
      if (kind === "weekly") return "accent";
      if (kind === "rate_limit") return "warning";
      return "success";
    }

    // Archival Data Palette (DESIGN.md)
    function kindHex(kind, dark) {
      if (kind === "weekly") return dark ? "#3F76AD" : "#23537A";
      if (kind === "rate_limit") return dark ? "#D99B43" : "#C26D2D";
      return dark ? "#4AA884" : "#2A7B62";
    }

    function calculateLongestGap(records) {
      const tsList = [];
      for (let i = 0; i < records.length; i++) {
        const ts = Date.parse(records[i].announced_at);
        if (!isNaN(ts)) tsList.push(ts);
      }
      tsList.sort(function(a, b) { return a - b; });
      let longest = 0;
      for (let i = 1; i < tsList.length; i++) {
        const gap = (tsList[i] - tsList[i - 1]) / DAY_MS;
        if (gap > longest) longest = gap;
      }
      return longest;
    }

    function buildHeatmap(records, weeks, nowMs) {
      const agg = {};
      for (let i = 0; i < records.length; i++) {
        const r = records[i];
        const ts = Date.parse(r.announced_at);
        if (isNaN(ts)) continue;
        const key = toPacificDateKey(ts);
        const cur = agg[key];
        if (!cur || ts >= cur.ts) {
          agg[key] = { kind: r.kind || "unspecified", ts: ts, count: cur ? cur.count + 1 : 1 };
        } else {
          agg[key] = { kind: cur.kind, ts: cur.ts, count: cur.count + 1 };
        }
      }
      const utcToday = todayPacificUTCDate(nowMs);
      const todayKey = toPacificDateKey(nowMs);
      const mondayOffset = (utcToday.getUTCDay() + 6) % 7;
      const currentMonday = new Date(utcToday.getTime() - mondayOffset * DAY_MS);
      const firstMonday = new Date(currentMonday.getTime() - (weeks - 1) * 7 * DAY_MS);
      const cols = [];
      for (let w = 0; w < weeks; w++) {
        const col = [];
        for (let wd = 0; wd < 7; wd++) {
          const d = new Date(firstMonday.getTime() + (w * 7 + wd) * DAY_MS);
          const key = d.getUTCFullYear() + "-" + pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate());
          const item = agg[key];
          col.push({
            date: key,
            isFuture: key > todayKey,
            kind: item ? item.kind : "",
            count: item ? item.count : 0
          });
        }
        cols.push(col);
      }
      return cols;
    }

    async function refreshData(env) {
      if (loading) return;
      if (env && env.offline) {
        if (!dashboard) {
          dashboard = buildSampleData(Date.now());
          usingSample = true;
        }
        $metrix.invalidate();
        return;
      }
      loading = true;
      $metrix.invalidate();
      try {
        const pair = await Promise.all([
          fetch(API_BASE + "/status", { headers: { Accept: "application/json" } }),
          fetch(API_BASE + "/resets?limit=100", { headers: { Accept: "application/json" } })
        ]);
        if (!pair[0].ok) throw new Error("Status HTTP " + pair[0].status);
        const statusBody = await pair[0].json();
        const resetsBody = pair[1].ok ? await pair[1].json() : { data: [] };
        const data = (statusBody && statusBody.data) || {};
        const latest = data.latest_reset;
        const stats = data.stats || {};
        const history = Array.isArray(resetsBody.data) ? resetsBody.data : [];
        if (!latest) throw new Error("No latest reset record");
        const next = {
          latest: latest,
          total: typeof stats.total === "number" ? stats.total : history.length,
          averageDays: typeof stats.avg_interval_days === "number" ? stats.avg_interval_days : null,
          longestDays: typeof stats.longest_gap_days === "number" ? stats.longest_gap_days : calculateLongestGap(history),
          history: history,
          generatedAt: (statusBody.meta && statusBody.meta.generated_at) || new Date().toISOString()
        };
        dashboard = next;
        usingSample = false;
        lastError = "";
        saveCached(next);
      } catch (err) {
        lastError = err && err.message ? String(err.message) : String(err);
        if (!dashboard) {
          dashboard = buildSampleData(Date.now());
          usingSample = true;
        }
      } finally {
        loading = false;
        $metrix.invalidate();
      }
    }

    function renderHeatmapSection(history, weeks, nowMs, dark, lang) {
      const cols = buildHeatmap(history, weeks, nowMs);
      const cellSize = weeks <= 12 ? 19 : 9.5;
      const cellGap = weeks <= 12 ? 4 : 2;
      const cellRadius = weeks <= 12 ? 3 : 2;

      const legendItem = function(kind, label) {
        return h("Row", { gap: 4, alignItems: "center" },
          h("Box", { width: 7, height: 7, radius: 2, background: kindHex(kind, dark) }),
          h("Text", { fontSize: 10, textColor: "textMuted" }, label)
        );
      };

      return h("Column", { fillWidth: true, gap: 7 },
        h("Row", { fillWidth: true, alignItems: "center" },
          h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted" },
            tl(lang, weeks + " 周重置热力图", weeks + "-week heatmap", weeks + "週間ヒートマップ", "Карта за " + weeks + " нед.")
          ),
          $ui.spacer(),
          h("Row", { gap: 8, alignItems: "center" },
            legendItem("weekly", tl(lang, "每周", "Weekly", "週次", "Еженед.")),
            legendItem("rate_limit", tl(lang, "限流", "Limit", "制限", "Лимит")),
            legendItem("unspecified", tl(lang, "其他", "Other", "その他", "Другое"))
          )
        ),
        h("Row", { gap: cellGap, alignItems: "start", fillWidth: true, justify: "center" },
          ...cols.map(function(col, ci) {
            return h("Column", { key: "w-" + ci, gap: cellGap },
              ...col.map(function(cell, ri) {
                const bg = cell.isFuture
                  ? "transparent"
                  : (cell.kind ? kindHex(cell.kind, dark) : "surfaceSubtle");
                return h("Box", {
                  key: "c-" + ci + "-" + ri,
                  width: cellSize,
                  height: cellSize,
                  radius: cellRadius,
                  background: bg,
                  borderWidth: cell.isFuture ? 1 : (cell.count > 1 ? 1 : 0),
                  borderColor: cell.isFuture ? "border" : "borderStrong"
                });
              })
            );
          })
        )
      );
    }

    function renderOverview(env) {
      const lang = normLang(env);
      const dark = env && env.theme === "dark";
      const nowMs = Date.now();
      const inputWeeks = (env && env.inputs && env.inputs.weeks) || "26";
      const activeWeeksStr = rangeWeeks || inputWeeks;
      const weeks = activeWeeksStr === "12" ? 12 : 26;

      if (!dashboard) {
        dashboard = buildSampleData(nowMs);
        usingSample = true;
      }

      const latest = dashboard.latest;
      const recent = dashboard.history.slice(0, 2);
      const subText = usingSample
        ? tl(lang, "示例", "Sample", "サンプル", "Образец")
        : tl(lang, "实时", "Live", "ライブ", "Лайв");

      return h("Column", { fillWidth: true, gap: 9 },
        $ui.topBar({
          icon: "rotate-ccw",
          title: "AgyResets",
          subtitle: subText,
          badge: kindLabel(latest.kind, lang),
          badgeTone: kindTone(latest.kind),
          externalURL: WEBSITE_URL,
          loading: loading,
          onRefresh: function() { refreshData(env); }
        }),
        lastError && !usingSample ? $ui.staleError(lastError) : null,
        $ui.hero({
          value: formatRelative(latest.announced_at, nowMs, lang),
          fontSize: 34,
          fontWeight: 300,
          letterSpacing: -1.3,
          label: tl(lang, "最近重置 ", "Latest reset ", "最新リセット ", "Последний сброс ") + formatLocalDateTime(latest.announced_at, lang),
          secondary: latest.source && latest.source.author ? ("@" + latest.source.author) : "agyresets.com",
          metrics: [
            { icon: "layers", value: tl(lang, "累计 " + dashboard.total + " 次", "Total " + dashboard.total, "合計 " + dashboard.total + " 回", "Всего " + dashboard.total) },
            { icon: "activity", value: tl(lang, "平均 ", "Avg ", "平均 ", "Ср. ") + formatDays(dashboard.averageDays, lang) },
            { icon: "clock", value: tl(lang, "最长 ", "Max ", "最長 ", "Макс. ") + formatDays(dashboard.longestDays, lang) }
          ]
        }),
        h("Segmented", {
          value: String(weeks),
          options: [
            { value: "12", label: tl(lang, "12 周", "12W", "12週", "12Н") },
            { value: "26", label: tl(lang, "26 周", "26W", "26週", "26Н") }
          ],
          onChange: function(v) {
            rangeWeeks = String(v);
            $metrix.storage.set("weeks", rangeWeeks);
            $metrix.invalidate();
          }
        }),
        renderHeatmapSection(dashboard.history, weeks, nowMs, dark, lang),
        $ui.divider(),
        h("Column", { fillWidth: true, gap: 4 },
          h("Row", { fillWidth: true, alignItems: "center" },
            h("Text", { fontSize: 11, fontWeight: 600, textColor: "textMuted" },
              tl(lang, "近期重置公告", "Recent resets", "最近のリセット告知", "Последние сбросы")
            ),
            $ui.spacer(),
            h("Button", {
              variant: "ghost",
              onClick: function() { nav.push("timeline"); }
            }, tl(lang, "全部 " + dashboard.history.length, "All " + dashboard.history.length, "すべて " + dashboard.history.length, "Все " + dashboard.history.length))
          ),
          ...recent.map(function(item, idx) {
            return $ui.navRow({
              key: "rec-" + idx,
              title: formatLocalDateTime(item.announced_at, lang),
              subtitle: kindLabel(item.kind, lang),
              trailing: formatRelative(item.announced_at, nowMs, lang),
              onClick: function() { nav.push("detail", { item: item }); }
            });
          })
        )
      );
    }

    function renderTimeline(env) {
      const lang = normLang(env);
      const nowMs = Date.now();
      const list = (dashboard && dashboard.history) || [];
      return h("Column", { fillWidth: true, gap: 10 },
        $ui.navBar({
          title: tl(lang, "重置时间线", "Reset Timeline", "リセット履歴", "История сбросов"),
          backLabel: tl(lang, "返回", "Back", "戻る", "Назад"),
          onBack: function() { nav.pop(); }
        }),
        $ui.divider(),
        h("Scroll", { maxHeight: 320, fillWidth: true },
          h("Column", { fillWidth: true, gap: 4 },
            ...list.slice(0, 20).map(function(item, idx) {
              return $ui.navRow({
                key: "tl-" + idx,
                title: formatLocalDateTime(item.announced_at, lang),
                subtitle: kindLabel(item.kind, lang),
                trailing: formatRelative(item.announced_at, nowMs, lang),
                onClick: function() { nav.push("detail", { item: item }); }
              });
            })
          )
        )
      );
    }

    function renderDetail(env, params) {
      const lang = normLang(env);
      const nowMs = Date.now();
      const item = params && params.item;
      if (!item) return renderOverview(env);
      return h("Column", { fillWidth: true, gap: 10 },
        $ui.navBar({
          title: kindLabel(item.kind, lang),
          backLabel: tl(lang, "返回", "Back", "戻る", "Назад"),
          onBack: function() { nav.pop(); }
        }),
        $ui.divider(),
        $ui.metricRow(tl(lang, "公告时间", "Announced", "告知日時", "Объявлено"), formatLocalDateTime(item.announced_at, lang), { mono: true }),
        $ui.metricRow(tl(lang, "距今", "Relative", "経過", "Давность"), formatRelative(item.announced_at, nowMs, lang), { mono: true }),
        item.source && item.source.author ? $ui.metricRow(tl(lang, "来源", "Source", "ソース", "Источник"), "@" + item.source.author) : null,
        item.notes ? h("Text", { fontSize: 12, textColor: "textMuted", wrap: true }, item.notes) : null,
        h("Row", { fillWidth: true, gap: 8, padding: [4, 0, 0, 0] },
          h("Button", {
            variant: "soft",
            icon: "external-link",
            onClick: function() { $metrix.openURL((item.source && item.source.url) || WEBSITE_URL); }
          }, tl(lang, "访问 agyresets.com", "Open agyresets.com", "agyresets.com を開く", "Открыть agyresets.com"))
        )
      );
    }

    export default {
      async scheduled(env) {
        await refreshData(env);
      },
      render(env) {
        const lang = normLang(env);
        const nowMs = Date.now();
        const latest = dashboard && dashboard.latest;
        const trayTitle = latest ? ("AGY " + formatTrayShort(latest.announced_at, nowMs)) : "AGY";
        return {
          tray: {
            title: trayTitle,
            icon: "lucide:rotate-ccw",
            tooltip: tl(lang, "AgyResets — Gemini 配额重置追踪", "AgyResets — Gemini Quota Reset Tracker", "AgyResets — Gemini クオータリセット追跡", "AgyResets — трекер сброса квот Gemini")
          },
          panel: $ui.navStack(nav, {
            overview: function() { return renderOverview(env); },
            timeline: function() { return renderTimeline(env); },
            detail: function(p) { return renderDetail(env, p); }
          }, {
            preferredWidth: 344,
            padding: [10, 16, 16, 16],
            gap: 10
          })
        };
      }
    };
  ]]></script>
</bar>`,
}
