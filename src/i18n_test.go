package main

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
		case "中文", "斤", "公斤":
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

	click(t, tt, "Widgets")
	onlyEnglish(t, tt, "edit")
	savePNG(t, tt, "14-en-edit")

	click(t, tt, "Menu bar")
	onlyEnglish(t, tt, "menubar")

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
