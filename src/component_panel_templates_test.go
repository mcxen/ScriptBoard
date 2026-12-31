package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestPanelTemplateLabelsCoverAllLocales(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	for _, tpl := range bar.Templates() {
		keys, ok := panelTemplateLabels[tpl.ID]
		if !ok {
			t.Errorf("%s has no localized chooser labels", tpl.ID)
			continue
		}
		for _, locale := range []string{langZH, langEN, langJA, langRU} {
			setLang(locale)
			labels := panelTemplateText(tpl)
			for _, field := range []struct {
				key, label string
			}{{keys.title, labels.title}, {keys.style, labels.style}, {keys.description, labels.description}} {
				if strings.TrimSpace(field.label) == "" {
					t.Errorf("%s [%s]: empty label for %q", tpl.ID, locale, field.key)
				}
				if locale != langZH {
					if v := textTable(locale)[field.key]; v == "" || field.label != v {
						t.Errorf("%s [%s]: missing direct translation for %q", tpl.ID, locale, field.key)
					}
				}
			}
		}
	}

	custom := bar.Template{ID: "custom", Name: "Original title", Style: "Original style", Description: "Original description"}
	if got := panelTemplateText(custom); got != (panelTemplateLabel{custom.Name, custom.Style, custom.Description}) {
		t.Errorf("unknown template labels changed: %#v", got)
	}
}

func TestPanelTemplateChooserLocalesAndDraftIdentity(t *testing.T) {
	t.Cleanup(func() { setLang(langZH) })
	// Use the first visible, offline sample so the exercised click is identical
	// on compact and desktop widths.
	tpl, ok := bar.TemplateByID("native-glass")
	if !ok {
		t.Fatal("missing native-glass fixture")
	}
	for _, tc := range []struct {
		locale, title, style string
		width                float32
	}{
		{langZH, "Apple 原生玻璃", "半透明极简", 1280},
		{langEN, "Apple Native Glass", "Translucent minimal", 1280},
		{langJA, "Apple ネイティブガラス", "半透明ミニマル", 390},
		{langRU, "Нативное стекло Apple", "Полупрозрачный минимализм", 320},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			a := newTestApp(t)
			a.set.Lang = tc.locale
			setLang(tc.locale)
			tt := ui.NewTester(a.view, tc.width, 840)
			a.router.Push("/edit")
			settle(tt)
			count := a.store.ScriptCount()
			click(t, tt, tr("新建组件"))
			click(t, tt, tr("面板模板"))
			requireText(t, tt, tc.title)
			requireText(t, tt, tc.style)
			node, ok := tt.AccessNamed(tc.title)
			if !ok || node.Offscreen || node.Bounds.X < 0 || node.Bounds.X+node.Bounds.W > tc.width+1 {
				t.Fatalf("template selector clipped at width %.0f: %v", tc.width, node.Bounds)
			}
			click(t, tt, tc.title)
			if !strings.HasPrefix(a.draft.ID, tpl.ID+"-") || a.store.ScriptCount() != count {
				t.Fatalf("template selection changed identity or persisted the draft: %q", a.draft.ID)
			}
			want := strings.Replace(tpl.Source, "id=\""+tpl.ID+"\"", "id=\""+a.draft.ID+"\"", 1)
			if a.draft.Source != want {
				t.Fatal("template localization changed its authored source")
			}
		})
	}
}
