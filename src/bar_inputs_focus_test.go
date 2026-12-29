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

	typeSlowlyAndVerify := func(t *testing.T, tt *ui.Tester, a *app, id, key, target, typed string, bumpFn func()) {
		t.Helper()
		if err := tt.Focus(parameterControlLabel(target)); err != nil {
			t.Fatalf("focus %q: %v", target, err)
		}
		focus := tt.Access().Focus
		if focus == 0 {
			t.Fatalf("parameter %q has no focused node", key)
		}
		var want string
		check := func() {
			t.Helper()
			if tt.Access().Focus != focus {
				t.Fatalf("parameter %q lost focus after %q", key, want)
			}
			if got := a.store.Settings().Components[id].Params[key]; got != want {
				t.Fatalf("persisted parameter %s=%q after typing %q, without Apply or blur", key, got, want)
			}
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Frame()
		for _, r := range typed {
			tt.Type(string(r))
			tt.Frame()
			want += string(r)
			check()
		}
		if bumpFn != nil {
			bumpFn()
			tt.Frame()
			check()
		}
		for _, r := range "://ok" {
			tt.Type(string(r))
			tt.Frame()
			want += string(r)
			check()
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
		a.router.Push("/bar/focus-bar")
		settle(tt)
		settle(tt)

		click(t, tt, "组件参数")
		typeSlowlyAndVerify(t, tt, a, "focus-bar", "baseUrl", "网关地址", "https", func() {
			a.bumpBar()
			a.bump()
		})
		absent(t, tt, "应用")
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

		click(t, tt, "组件参数")
		typeSlowlyAndVerify(t, tt, a, "focus-bar", "baseUrl", "网关地址", "http", func() {
			a.bumpBar()
			a.bump()
		})
		absent(t, tt, "应用")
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
		a.router.Push("/bar/focus-js")
		settle(tt)
		settle(tt)

		click(t, tt, "组件参数")
		typeSlowlyAndVerify(t, tt, a, "focus-js", "gateway", "服务地址", "https", func() {
			a.bumpBar()
			a.bump()
		})
		absent(t, tt, "应用")

		// Also verify password var input retains typed characters across mid-edit bump.
		typeSlowlyAndVerify(t, tt, a, "focus-js", "token", "访问令牌", "magpie", func() {
			a.bumpBar()
			a.bump()
		})
		absent(t, tt, "应用")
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

		click(t, tt, "组件参数")
		typeSlowlyAndVerify(t, tt, a, "focus-js", "gateway", "服务地址", "https", func() {
			a.bump()
		})
		absent(t, tt, "应用")
	})
}
