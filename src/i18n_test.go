package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
)

var cjk = regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)

// onlyEnglish fails for any Chinese on the page except the names of the
// choices that are always shown in their own language.
func onlyEnglish(t *testing.T, tt *ui.Tester, page string) {
	t.Helper()
	for _, s := range tt.Texts() {
		if !cjk.MatchString(s) {
			continue
		}
		switch s {
		case "中文", "日本語", "斤", "公斤":
			continue
		}
		t.Errorf("%s: Chinese text on the English page: %q", page, s)
	}
}

func TestEnglish(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	a.set.Lang = langEN
	setLang(langEN)
	tt := ui.NewTester(a.view, 1100, 760)
	settle(tt)
	requireText(t, tt, "Home")
	requireText(t, tt, "ScriptBoard")
	requireText(t, tt, "Overview")
	onlyEnglish(t, tt, "home")
	savePNG(t, tt, "14-en-home")

	click(t, tt, "Components")
	onlyEnglish(t, tt, "edit")
	savePNG(t, tt, "14-en-edit")

	absent(t, tt, "Placement matrix")

	click(t, tt, "Community")
	onlyEnglish(t, tt, "community")

	click(t, tt, "Settings")
	requireText(t, tt, "Language")
	onlyEnglish(t, tt, "settings")
	savePNG(t, tt, "14-en-settings")
}

func TestLanguageSwitch(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1100, 760)
	click(t, tt, "设置")
	requireText(t, tt, "语言")
	click(t, tt, "English")
	if got := a.store.Settings().Lang; got != langEN {
		t.Fatalf("stored language %q, want en", got)
	}
	requireText(t, tt, "Language")
	requireText(t, tt, "ScriptBoard")

	click(t, tt, "日本語")
	if got := a.store.Settings().Lang; got != langJA {
		t.Fatalf("stored language %q, want ja", got)
	}
	requireText(t, tt, "言語")
	requireText(t, tt, "ScriptBoard")

	click(t, tt, "Русский")
	if got := a.store.Settings().Lang; got != langRU {
		t.Fatalf("stored language %q, want ru", got)
	}
	requireText(t, tt, "Язык")
	requireText(t, tt, "ScriptBoard")

	click(t, tt, "中文")
	requireText(t, tt, "语言")
	requireText(t, tt, "盯盯板")
	if strings.Contains(strings.Join(tt.Texts(), " "), "Offline mode") {
		t.Errorf("English text left after switching back to Chinese: %v", tt.Texts())
	}
}

func TestEnglishScripts(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	setLang(langEN)
	for _, sc := range a.store.Scripts() {
		res, err := a.execute(sc, nil)
		if err != nil {
			t.Errorf("%s: %v", sc.ID, err)
			continue
		}
		for _, s := range append([]string{res.Title, res.Big, res.Sub}, res.Lines...) {
			if cjk.MatchString(s) {
				t.Errorf("%s: Chinese in the English result: %q", sc.ID, s)
			}
		}
		for _, st := range res.Stats {
			if cjk.MatchString(st.Label) || cjk.MatchString(st.Value) || cjk.MatchString(st.Sub) {
				t.Errorf("%s: Chinese stat in English result: %+v", sc.ID, st)
			}
		}
		if res.Chart != nil {
			for _, sr := range res.Chart.Series {
				if cjk.MatchString(sr.Name) {
					t.Errorf("%s: Chinese series name %q", sc.ID, sr.Name)
				}
			}
			for _, kv := range res.Chart.KV {
				if cjk.MatchString(kv.Label) || cjk.MatchString(kv.Value) || cjk.MatchString(kv.Sub) || cjk.MatchString(kv.Badge) {
					t.Errorf("%s: Chinese KV item %+v", sc.ID, kv)
				}
			}
			if res.Chart.Bento != nil && res.Chart.Bento.Probes != nil {
				for _, pr := range res.Chart.Bento.Probes.Items {
					if cjk.MatchString(pr.Name) || cjk.MatchString(pr.Text) {
						t.Errorf("%s: Chinese bento probe %+v", sc.ID, pr)
					}
				}
			}
		}
		m, err := a.metaOf(sc)
		if err != nil {
			t.Errorf("%s: %v", sc.ID, err)
			continue
		}
		for _, d := range m.Dims {
			if cjk.MatchString(d.Label) {
				t.Errorf("%s: Chinese dimension %q", sc.ID, d.Label)
			}
			for _, o := range d.Options {
				if cjk.MatchString(o.Label) {
					t.Errorf("%s: Chinese option %q", sc.ID, o.Label)
				}
			}
		}
	}
}

// Messages from the usage packages are translated where scripts read them.
func TestUsageMessagesFollowTheLanguage(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	setLang(langEN)
	r := a.usageReport("claude-code", time.Now())
	for k, v := range r {
		if s, ok := v.(string); ok && (k == "note" || k == "error") && cjk.MatchString(s) {
			t.Errorf("usage %s in Chinese on the English page: %q", k, s)
		}
	}
}

// Every newly upgraded surface (all 7 Settings tabs, FullView Visual/Table/Raw
// modes, upgraded Data Table editor, and Visual Editor table + tray config)
// renders purely in English with zero leaked Chinese strings.
func TestEnglishAcrossAllNewSurfaces(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	a.set.Lang = langEN
	setLang(langEN)

	// 1. All 6 Settings tabs in the standalone Settings window.
	stWin := ui.NewTester(a.settingsView, 780, 640)
	settle(stWin)
	for _, tab := range []string{"Appearance", "Data", "Data sources", "MCP server", "Community", "About"} {
		if tab != "Appearance" {
			click(t, stWin, tab)
		}
		onlyEnglish(t, stWin, "settings:"+tab)
	}

	// 2. Full view across Visual, Data table, and Raw data modes.
	tt := ui.NewTester(a.view, 1100, 760)
	a.router.Push("/full/weight")
	settle(tt)
	onlyEnglish(t, tt, "full:visual")
	click(t, tt, "Data table")
	onlyEnglish(t, tt, "full:table")
	click(t, tt, "Raw data")
	onlyEnglish(t, tt, "full:raw")

	// 3. Swappable progressBar component full view in English.
	a.router.Push("/full/aqi-neon")
	settle(tt)
	onlyEnglish(t, tt, "full:progressBar")

	// 4. Upgraded Data Table plugin editor in English.
	a.router.Push("/edit/weight-data")
	settle(tt)
	onlyEnglish(t, tt, "editor:table")

	// 5. Visual script editor with table template & menubar options in English.
	a.newScript()
	a.applyTemplate("table")
	a.visual.cfg.Menubar = true
	a.applyVisualConfig()
	a.router.Push("/edit/" + a.draft.ID)
	settle(tt)
	onlyEnglish(t, tt, "editor:visual-table")
}

// Dark mode visual verification across tabbed Settings and multi-mode FullView.
func TestDarkModeVisualAudit(t *testing.T) {
	t.Cleanup(func() { setThemeMode(themeSystem); setSkin(skinDefault) })
	a := newTestApp(t)
	seedOptionalBuiltin(t, a, "weight")
	setThemeMode(themeDark)

	stWin := ui.NewTester(a.settingsView, 780, 640)
	settle(stWin)
	click(t, stWin, "MCP 服务器")
	savePNG(t, stWin, "31-settings-tabs-dark")

	tt := ui.NewTester(a.view, 1100, 760)
	a.router.Push("/full/weight")
	settle(tt)
	click(t, tt, "数据表")
	savePNG(t, tt, "31-fullview-table-dark")
	click(t, tt, "原始数据")
	savePNG(t, tt, "31-fullview-raw-dark")
}

func TestBilingualMetaErrorsAndFitText(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })

	setLang(langZH)
	if got := trMeta("Target Host"); got != "目标主机" {
		t.Errorf("trMeta(Target Host) in zh = %q, want 目标主机", got)
	}
	if got := trMeta("Location"); got != "城市 / 坐标" {
		t.Errorf("trMeta(Location) in zh = %q, want 城市 / 坐标", got)
	}

	setLang(langEN)
	if got := trMeta("Target Host"); got != "Target Host" {
		t.Errorf("trMeta(Target Host) in en = %q, want Target Host", got)
	}
	if got := tr("作者"); got != "Author" {
		t.Errorf("tr(作者) = %q, want Author", got)
	}
	if got := tr("网络名称"); got != "Network Name" {
		t.Errorf("tr(网络名称) = %q, want Network Name", got)
	}
	if got := trMsg("工作表是空的"); got != "The worksheet is empty" {
		t.Errorf("trMsg(工作表是空的) = %q", got)
	}
	if got := trMsg(`目标主机格式无效："bad host"`); got != `Invalid target host: "bad host"` {
		t.Errorf("trMsg(invalid host) = %q", got)
	}

	// fitText distinguishes wide uppercase/M/W from narrow i/l and CJK runes.
	wide := fitText("WWWWWWWWWW", 60, 12)
	narrow := fitText("iiiiiiiiii", 60, 12)
	if wide == "WWWWWWWWWW" {
		t.Errorf("expected wide uppercase string to truncate within 60 DIPs, got %q", wide)
	}
	if narrow != "iiiiiiiiii" {
		t.Errorf("expected narrow lowercase string to fit within 60 DIPs, got %q", narrow)
	}
	if got := fitText("Network Monitor", 72, 12); !strings.HasSuffix(got, "…") {
		t.Errorf("expected Network Monitor to truncate at 72 DIPs, got %q", got)
	}
}

func onlyRussian(t *testing.T, tt *ui.Tester, page string) {
	t.Helper()
	for _, s := range tt.Texts() {
		if !cjk.MatchString(s) {
			continue
		}
		switch s {
		case "中文", "日本語", "斤", "公斤":
			continue
		}
		t.Errorf("%s: CJK text on the Russian page: %q", page, s)
	}
}

func TestTranslationParityAndPlaceholders(t *testing.T) {
	verbRe := regexp.MustCompile(`%(?:\[\d+\])?[-+# 0]*\d*(?:\.\d+)?[dfsvewqtxX%]`)
	extractVerbs := func(s string) string {
		raw := verbRe.FindAllString(s, -1)
		out := make([]string, 0, len(raw))
		for _, v := range raw {
			if v == "%%" {
				continue
			}
			if strings.Contains(v, "]") {
				idx := strings.Index(v, "]")
				v = "%" + v[idx+1:]
			}
			v = strings.ReplaceAll(v, "%q", "%s")
			v = strings.ReplaceAll(v, "%02d", "%d")
			out = append(out, v)
		}
		// Sort so reordered positional arguments like %[3]s, %[1]d match %d, %s.
		for i := 0; i < len(out); i++ {
			for j := i + 1; j < len(out); j++ {
				if out[j] < out[i] {
					out[i], out[j] = out[j], out[i]
				}
			}
		}
		return strings.Join(out, ",")
	}

	for k, en := range enText {
		ja, ok := jaText[k]
		if !ok || ja == "" {
			t.Errorf("jaText missing or empty for key %q", k)
		}
		ru, ok := ruText[k]
		if !ok || ru == "" {
			t.Errorf("ruText missing or empty for key %q", k)
		}
		enV := extractVerbs(en)
		jaV := extractVerbs(ja)
		ruV := extractVerbs(ru)
		if enV != jaV {
			t.Errorf("placeholder mismatch in jaText[%q]: en=%s ja=%s (%q)", k, enV, jaV, ja)
		}
		if enV != ruV {
			t.Errorf("placeholder mismatch in ruText[%q]: en=%s ru=%s (%q)", k, enV, ruV, ru)
		}
	}

	for k := range msgEN {
		if v, ok := msgJA[k]; !ok || v == "" {
			t.Errorf("msgJA missing %q", k)
		}
		if v, ok := msgRU[k]; !ok || v == "" {
			t.Errorf("msgRU missing %q", k)
		}
	}
	for k := range wrapEN {
		if v, ok := wrapJA[k]; !ok || v == "" {
			t.Errorf("wrapJA missing %q", k)
		}
		if v, ok := wrapRU[k]; !ok || v == "" {
			t.Errorf("wrapRU missing %q", k)
		}
	}
}

func TestRussianAndJapaneseSurfaces(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })

	// Russian across main pages, settings tabs, full view, and editors.
	aRU := newTestApp(t)
	seedOptionalBuiltin(t, aRU, "weight")
	aRU.set.Lang = langRU
	setLang(langRU)

	tt := ui.NewTester(aRU.view, 1100, 760)
	settle(tt)
	requireText(t, tt, "Главная")
	requireText(t, tt, "ScriptBoard")
	requireText(t, tt, "Обзор")
	onlyRussian(t, tt, "ru:home")

	click(t, tt, "Компоненты")
	onlyRussian(t, tt, "ru:edit")
	aRU.router.Push(componentEditorURL("weight", "menubar"))
	settle(tt)
	onlyRussian(t, tt, "ru:menubar-workbench")

	click(t, tt, "Сообщество")
	onlyRussian(t, tt, "ru:community")

	stWin := ui.NewTester(aRU.settingsView, 780, 640)
	settle(stWin)
	requireText(t, stWin, "Язык")
	for _, tab := range []string{"Внешний вид", "Данные", "Источники", "MCP-сервер", "Сообщество", "О программе"} {
		if tab != "Внешний вид" {
			click(t, stWin, tab)
		}
		onlyRussian(t, stWin, "ru:settings:"+tab)
	}

	aRU.router.Push("/full/weight")
	settle(tt)
	onlyRussian(t, tt, "ru:full:visual")
	click(t, tt, "Таблица данных")
	onlyRussian(t, tt, "ru:full:table")
	click(t, tt, "Исходник")
	onlyRussian(t, tt, "ru:full:raw")

	aRU.router.Push("/edit/weight-data")
	settle(tt)
	onlyRussian(t, tt, "ru:editor:table")

	// Japanese across main pages and settings tabs.
	aJA := newTestApp(t)
	seedOptionalBuiltin(t, aJA, "weight")
	aJA.set.Lang = langJA
	setLang(langJA)

	ttJA := ui.NewTester(aJA.view, 1100, 760)
	settle(ttJA)
	requireText(t, ttJA, "ホーム")
	requireText(t, ttJA, "ScriptBoard")
	requireText(t, ttJA, "概要")

	click(t, ttJA, "コンポーネント")
	requireText(t, ttJA, "コンポーネント")
	aJA.router.Push(componentEditorURL("weight", "menubar"))
	settle(ttJA)
	requireText(t, ttJA, "メニューバー")
	click(t, ttJA, "コミュニティ")

	stJA := ui.NewTester(aJA.settingsView, 780, 640)
	settle(stJA)
	requireText(t, stJA, "言語")
	for _, tab := range []string{"外観", "データ", "データソース", "MCP サーバー", "コミュニティ", "情報"} {
		if tab != "外観" {
			click(t, stJA, tab)
		}
	}
}

func TestRussianAndJapaneseScripts(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)

	setLang(langRU)
	for _, sc := range a.store.Scripts() {
		res, err := a.execute(sc, nil)
		if err != nil {
			t.Errorf("ru %s: %v", sc.ID, err)
			continue
		}
		for _, s := range append([]string{res.Title, res.Big, res.Sub}, res.Lines...) {
			if cjk.MatchString(s) {
				t.Errorf("ru %s: CJK in Russian result: %q", sc.ID, s)
			}
		}
		for _, st := range res.Stats {
			if cjk.MatchString(st.Label) || cjk.MatchString(st.Value) || cjk.MatchString(st.Sub) {
				t.Errorf("ru %s: CJK stat in Russian result: %+v", sc.ID, st)
			}
		}
		m, err := a.metaOf(sc)
		if err != nil {
			t.Errorf("ru %s meta: %v", sc.ID, err)
			continue
		}
		for _, d := range m.Dims {
			if cjk.MatchString(d.Label) {
				t.Errorf("ru %s: CJK dim %q", sc.ID, d.Label)
			}
			for _, o := range d.Options {
				if cjk.MatchString(o.Label) {
					t.Errorf("ru %s: CJK option %q", sc.ID, o.Label)
				}
			}
		}
	}

	setLang(langJA)
	for _, sc := range a.store.Scripts() {
		res, err := a.execute(sc, nil)
		if err != nil {
			t.Errorf("ja %s: %v", sc.ID, err)
			continue
		}
		if res.Title == "" && sc.ID != "cal" {
			t.Errorf("ja %s: empty title", sc.ID)
		}
	}
}

func TestLocaleParsingAndEnglishFallback(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })

	cases := []struct {
		env  string
		want string
	}{
		{"zh_CN.UTF-8", langZH},
		{"ja_JP.UTF-8", langJA},
		{"ru_RU.UTF-8", langRU},
		{"en_US.UTF-8", langEN},
		{"fr_FR.UTF-8", langEN},
	}
	for _, tc := range cases {
		got, ok := parseLocaleLang(tc.env)
		if !ok || got != tc.want {
			t.Errorf("parseLocaleLang(%q) = (%q, %v), want (%q, true)", tc.env, got, ok, tc.want)
		}
	}

	// Unsupported component/metadata strings fall back to English in non-ZH languages.
	setLang(langJA)
	if got := trMeta("Some Custom English Title"); got != "Some Custom English Title" {
		t.Errorf("trMeta fallback in ja = %q", got)
	}
	if got := trMeta("Target Host"); got != "対象ホスト" {
		t.Errorf("trMeta(Target Host) in ja = %q", got)
	}
	setLang(langRU)
	if got := trMeta("Target Host"); got != "Целевой хост" {
		t.Errorf("trMeta(Target Host) in ru = %q", got)
	}
	if got := trMsg("工作表是空的"); got != "Лист пуст" {
		t.Errorf("trMsg in ru = %q", got)
	}
}

func checkBarSnapshotNoCJK(t *testing.T, label string, snap bar.Snapshot) {
	t.Helper()
	check := func(field, s string) {
		if cjk.MatchString(s) {
			t.Errorf("%s (%s): unexpected CJK text %q", label, field, s)
		}
	}
	if snap.Tray != nil {
		check("tray.title", snap.Tray.Title)
		check("tray.tooltip", snap.Tray.Tooltip)
		for i, mi := range snap.Tray.Menu {
			if !mi.Separator {
				check(fmt.Sprintf("tray.menu[%d].label", i), mi.Label)
			}
		}
	}
	for _, part := range []struct {
		name string
		node *bar.Node
	}{
		{"panel", snap.Panel},
		{"card", snap.Card},
		{"detail", snap.Detail},
	} {
		if part.node == nil {
			continue
		}
		for _, txt := range bar.CollectTexts(part.node) {
			check(part.name, txt)
		}
	}
}

func TestRuntimeLanguageSwitchClearsStaleChinese(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	a := newTestApp(t)
	t.Cleanup(a.closeBarInstances)
	a.set.Lang = langZH
	setLang(langZH)

	tt := ui.NewTester(a.view, 1100, 760)
	settle(tt)

	// Seed a stale Chinese result into a.shown and ensure bar instances start in zh.
	if a.shown == nil {
		a.shown = map[string]engine.Result{}
	}
	for _, sc := range a.store.Scripts() {
		if sc.IsBar() {
			continue
		}
		a.shown[runKey(sc.ID, nil, nil)] = engine.Result{Title: "旧中文标题", Big: "旧中文值", Sub: "旧中文说明"}
		break
	}
	for _, id := range []string{"sb-ping", "sb-rhythm"} {
		sc, ok := a.store.Script(id)
		if !ok {
			t.Fatalf("missing builtin bar %s", id)
		}
		inst, _, err := a.ensureBarInstance(sc)
		if err != nil {
			t.Fatalf("ensureBarInstance(%s): %v", id, err)
		}
		if !inst.WaitIdle(3 * time.Second) {
			t.Fatalf("%s did not settle in zh", id)
		}
	}

	// Switching to ru and en must drop stale Chinese immediately and render zero CJK.
	for _, tc := range []struct {
		name  string
		apply func()
		check func(*ui.Tester, string)
	}{
		{
			name:  "zh->ru",
			apply: func() { a.applyLangChoice(langRU) },
			check: func(tt *ui.Tester, page string) { onlyRussian(t, tt, page) },
		},
		{
			name:  "ru->en",
			apply: func() { a.applyLangChoice(langEN) },
			check: func(tt *ui.Tester, page string) { onlyEnglish(t, tt, page) },
		},
		{
			name: "en->fr(fallback)",
			apply: func() {
				lang.Store("fr")
				langSig.Set("fr")
				a.invalidateForLang()
				for _, inst := range a.barInsts {
					if inst != nil {
						inst.SetLang("fr")
					}
				}
			},
			check: func(tt *ui.Tester, page string) { onlyEnglish(t, tt, page) },
		},
	} {
		tc.apply()
		if len(a.shown) != 0 {
			t.Fatalf("%s: expected a.shown to be cleared, got %d entries", tc.name, len(a.shown))
		}
		settle(tt)
		tc.check(tt, tc.name+":home")
		for _, id := range []string{"sb-ping", "sb-rhythm"} {
			inst := a.barInsts[id]
			if inst == nil {
				t.Fatalf("%s: bar instance %s missing", tc.name, id)
			}
			if !inst.WaitIdle(3 * time.Second) {
				t.Fatalf("%s: bar instance %s did not settle", tc.name, id)
			}
			checkBarSnapshotNoCJK(t, tc.name+":"+id, inst.Snapshot())
		}
	}
}

func TestNonChineseBarBuiltinsAndTemplatesNeverShowCJK(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })

	type barCase struct {
		name string
		src  string
	}
	cases := []barCase{
		{"builtin:ping", bar.BuiltinPingBar},
		{"builtin:weather", bar.BuiltinWeatherBar},
		{"builtin:rhythm", bar.BuiltinRhythmBar},
		{"builtin:mirror", bar.BuiltinMirrorBar},
	}
	for _, tpl := range bar.Templates() {
		if tpl.Source == "" {
			continue
		}
		cases = append(cases, barCase{"template:" + tpl.ID, tpl.Source})
	}

	// Non-CJK languages (en, ru, and unknown fallback "fr") must have zero CJK
	// in translated metadata, tray labels/tooltips/menus, and rendered nodes.
	for _, l := range []string{langEN, langRU, "fr"} {
		lang.Store(l)
		langSig.Set(l)
		for _, bc := range cases {
			sp, snap, _, err := bar.CheckRender(bc.src, l)
			if err != nil {
				t.Errorf("%s (%s): CheckRender failed: %v", bc.name, l, err)
				continue
			}
			if title := trMeta(sp.Title); cjk.MatchString(title) {
				t.Errorf("%s (%s): CJK in trMeta(title): %q (raw %q)", bc.name, l, title, sp.Title)
			}
			if desc := trMeta(sp.Description); cjk.MatchString(desc) {
				t.Errorf("%s (%s): CJK in trMeta(description): %q (raw %q)", bc.name, l, desc, sp.Description)
			}
			checkBarSnapshotNoCJK(t, bc.name+" ("+l+")", snap)
		}
	}

	// Japanese must still compile and render without errors (Kanji is valid in ja).
	setLang(langJA)
	for _, bc := range cases {
		if _, _, _, err := bar.CheckRender(bc.src, langJA); err != nil {
			t.Errorf("%s (ja): CheckRender failed: %v", bc.name, err)
		}
	}
}

func TestPreI18nBuiltinsAutoUpgrade(t *testing.T) {
	// Every previousBuiltins fingerprint must be a valid unique 64-char SHA-256 hex digest.
	for id, digests := range previousBuiltins {
		seen := map[string]bool{}
		for _, d := range digests {
			if len(d) != 64 {
				t.Errorf("previousBuiltins[%q] has invalid digest length %d: %q", id, len(d), d)
				continue
			}
			if _, err := hex.DecodeString(d); err != nil {
				t.Errorf("previousBuiltins[%q] has non-hex digest %q: %v", id, d, err)
			}
			if seen[d] {
				t.Errorf("previousBuiltins[%q] has duplicate digest %q", id, d)
			}
			seen[d] = true
		}
	}

	// All 13 built-in JS scripts shipped before 0f5ab8c must carry upgrade fingerprints.
	for _, id := range []string{
		"aqi-neon", "bing", "btc", "cal", "fx", "gold-kv", "goldk",
		"hs300", "ip-dashboard", "weather", "weight", "world-clock", "year-countdown",
	} {
		if len(previousBuiltins[id]) == 0 {
			t.Errorf("previousBuiltins missing pre-i18n fingerprints for %q", id)
		}
	}

	// refreshBuiltin accepts a registered digest and rejects a user-edited copy.
	const testID = "test-pre-i18n"
	oldSrc := "/* shipped before i18n */"
	editedSrc := "/* user customized */"
	oldSum := sha256.Sum256([]byte(oldSrc))
	previousBuiltins[testID] = []string{hex.EncodeToString(oldSum[:])}
	t.Cleanup(func() { delete(previousBuiltins, testID) })
	if !refreshBuiltin(testID, oldSrc) {
		t.Errorf("refreshBuiltin returned false for matching previousBuiltins digest")
	}
	if refreshBuiltin(testID, editedSrc) {
		t.Errorf("refreshBuiltin returned true for user-edited script")
	}

	// ensureBuiltinBars upgrades legacy sb-ping without $metrix.command.resolve
	// and leaves a customized sb-ping untouched.
	a := newTestApp(t)
	sc, ok := a.store.Script("sb-ping")
	if !ok {
		t.Fatal("missing sb-ping")
	}
	legacyPing := strings.ReplaceAll(bar.BuiltinPingBar, "$metrix.command.resolve", "null")
	sc.Source = legacyPing
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinBars(); err != nil {
		t.Fatal(err)
	}
	got, _ := a.store.Script("sb-ping")
	if got.Source != bar.BuiltinPingBar {
		t.Errorf("legacy sb-ping was not auto-upgraded")
	}

	customPing := strings.Replace(bar.BuiltinPingBar, "Ping Monitor", "My Ping", 1)
	sc.Source = customPing
	if err := a.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	if err := a.ensureBuiltinBars(); err != nil {
		t.Fatal(err)
	}
	got, _ = a.store.Script("sb-ping")
	if got.Source != customPing {
		t.Errorf("customized sb-ping should not be overwritten")
	}
}
