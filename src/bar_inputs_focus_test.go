package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/store"
)

func TestBarAndScriptInputsKeepFocusWhileTyping(t *testing.T) {
	const barXML = `<bar id="focus-bar" title="Focus Bar" version="1.0.0" refresh="1m" material="glass">
  <inputs>
    <input name="baseUrl" type="string" label="网关地址" default="initial-url" />
    <input name="apiKey" type="password" label="网关密钥" default="secret-ph" />
  </inputs>
  <script><![CDATA[
    export default {
      render(env) {
        return {
          tray: { title: "OK" },
          panel: { type: "Column", props: { preferredWidth: 300 }, children: [{ type: "Text", children: ["Preview Panel"] }] }
        };
      }
    };
  ]]></script>
</bar>`

	const scriptJS = `export function meta() {
  return {
    name: "Focus JS",
    icon: "gauge",
    menubar: true,
    vars: [
      { key: "gateway", label: "服务地址", type: "text", default: "js-init-url", placeholder: "js-init-url" },
      { key: "token", label: "访问令牌", type: "password", default: "", placeholder: "enter-token-ph" }
    ]
  };
}
export function render(ctx) {
  return {
    title: "JS Card",
    big: "GW: " + (ctx.vars.gateway || "empty"),
    sub: "ok"
  };
}`

	typeSlowlyAndVerify := func(t *testing.T, tt *ui.Tester, target, typed string, bumpFn func()) {
		t.Helper()
		if err := tt.Focus(target); err != nil {
			t.Fatalf("focus %q: %v", target, err)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Frame()
		for _, r := range typed {
			tt.Type(string(r))
			tt.Frame()
		}
		if bumpFn != nil {
			bumpFn()
			tt.Frame()
		}
		for _, r := range "://ok" {
			tt.Type(string(r))
			tt.Frame()
		}
	}

	t.Run("bar_in_bar_view", func(t *testing.T) {
		t.Cleanup(func() {
			setLang(langZH)
			setThemeMode(themeSystem)
		})
		a := newTestApp(t)
		t.Cleanup(a.closeBarInstances)
		a.set.Offline = true
		if _, err := a.importBarSource(barXML); err != nil {
			t.Fatalf("importBarSource: %v", err)
		}
		a.selectBarComponent("focus-bar")

		tt := ui.NewTester(a.view, 1280, 820)
		settle(tt)
		click(t, tt, "菜单管理")
		settle(tt)

		typeSlowlyAndVerify(t, tt, "initial-url", "https", func() {
			a.bumpBar()
			a.bump()
		})
		if got := a.barInputDrafts["focus-bar"]["baseUrl"]; got != "https://ok" {
			t.Fatalf("bar draft = %q, want %q", got, "https://ok")
		}
		click(t, tt, "应用")
		settle(tt)
		if got := a.set.ScriptVars["focus-bar"]["baseUrl"]; got != "https://ok" {
			t.Fatalf("saved baseUrl = %q, want %q", got, "https://ok")
		}
	})

	t.Run("bar_in_editor", func(t *testing.T) {
		t.Cleanup(func() {
			setLang(langZH)
			setThemeMode(themeSystem)
		})
		a := newTestApp(t)
		t.Cleanup(a.closeBarInstances)
		a.set.Offline = true
		if _, err := a.importBarSource(barXML); err != nil {
			t.Fatalf("importBarSource: %v", err)
		}
		tt := ui.NewTester(a.view, 1280, 820)
		a.openEditor("focus-bar")
		a.editorRouteID = "focus-bar"
		a.router.Push("/edit/focus-bar")
		a.bump()
		settle(tt)

		typeSlowlyAndVerify(t, tt, "initial-url", "http", func() {
			a.bumpBar()
			a.bump()
		})
		if got := a.barInputDrafts["focus-bar"]["baseUrl"]; got != "http://ok" {
			t.Fatalf("editor bar draft = %q, want %q", got, "http://ok")
		}
		click(t, tt, "应用")
		settle(tt)
		if got := a.set.ScriptVars["focus-bar"]["baseUrl"]; got != "http://ok" {
			t.Fatalf("editor saved baseUrl = %q, want %q", got, "http://ok")
		}
	})

	t.Run("script_in_bar_view", func(t *testing.T) {
		t.Cleanup(func() {
			setLang(langZH)
			setThemeMode(themeSystem)
		})
		a := newTestApp(t)
		t.Cleanup(a.closeBarInstances)
		a.set.Offline = true
		if err := a.store.SaveScript(store.Script{
			ID: "focus-js", Name: "Focus JS", Source: scriptJS, Home: true, Origin: store.OriginUser,
		}); err != nil {
			t.Fatalf("SaveScript: %v", err)
		}
		a.setBarPlacement("focus-js", store.BarPlacement{Enabled: true})
		a.selectBarComponent("focus-js")

		tt := ui.NewTester(a.view, 1280, 820)
		settle(tt)
		click(t, tt, "菜单管理")
		settle(tt)

		typeSlowlyAndVerify(t, tt, "js-init-url", "https", func() {
			a.bumpBar()
			a.bump()
		})
		if got := a.barInputDrafts["focus-js"]["gateway"]; got != "https://ok" {
			t.Fatalf("script bar view draft = %q, want %q", got, "https://ok")
		}
		click(t, tt, "应用")
		settle(tt)
		if got := a.set.ScriptVars["focus-js"]["gateway"]; got != "https://ok" {
			t.Fatalf("script bar view saved gateway = %q, want %q", got, "https://ok")
		}

		// Also verify password var input retains typed characters across mid-edit bump.
		typeSlowlyAndVerify(t, tt, "enter-token-ph", "magpie", func() {
			a.bumpBar()
			a.bump()
		})
		if got := a.barInputDrafts["focus-js"]["token"]; got != "magpie://ok" {
			t.Fatalf("script bar view password draft = %q, want %q", got, "magpie://ok")
		}
		click(t, tt, "应用")
		settle(tt)
		if got := a.set.ScriptVars["focus-js"]["token"]; got != "magpie://ok" {
			t.Fatalf("script bar view saved token = %q, want %q", got, "magpie://ok")
		}
	})

	t.Run("script_in_editor", func(t *testing.T) {
		t.Cleanup(func() {
			setLang(langZH)
			setThemeMode(themeSystem)
		})
		a := newTestApp(t)
		t.Cleanup(a.closeBarInstances)
		a.set.Offline = true
		if err := a.store.SaveScript(store.Script{
			ID: "focus-js", Name: "Focus JS", Source: scriptJS, Home: true, Origin: store.OriginUser,
		}); err != nil {
			t.Fatalf("SaveScript: %v", err)
		}

		tt := ui.NewTester(a.view, 1280, 820)
		a.openEditor("focus-js")
		a.editorRouteID = "focus-js"
		a.router.Push("/edit/focus-js")
		a.bump()
		settle(tt)

		typeSlowlyAndVerify(t, tt, "js-init-url", "https", func() {
			a.bump()
		})
		if got := a.barInputDrafts["focus-js"]["gateway"]; got != "https://ok" {
			t.Fatalf("script editor draft = %q, want %q", got, "https://ok")
		}
		click(t, tt, "应用")
		settle(tt)
		if got := a.set.ScriptVars["focus-js"]["gateway"]; got != "https://ok" {
			t.Fatalf("script editor saved gateway = %q, want %q", got, "https://ok")
		}
	})
}
