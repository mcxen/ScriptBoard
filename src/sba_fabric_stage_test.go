package main

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
)

// Opening a new model package's Data Fabric surface is read-only until the user
// runs a declared operation. A plain model must not accidentally acquire one.
func TestSBAFabricStageExplicitOptInAndReadOnlyPreview(t *testing.T) {
	a := newTestApp(t) // temporary store and offline mode
	t.Cleanup(func() { setLang(langZH); setSkin(skinDefault); setThemeMode(themeSystem) })
	setLang(langEN)
	setThemeMode(themeLight)

	const model = `function model(env) { return {count:17}; }`
	const provider = model + `
export function data() {
	return {id:"sba-opt-in-stage", version:"1.0.0", operations:{
		syntheticRead:{kind:"source",outputSchema:"fixture.count.v1",cache:{ttlSeconds:60}}
	}};
}
export function syntheticRead(){ throw Error("operation must not run merely because the preview opened"); }
`
	install := func(id, source string) string {
		t.Helper()
		c := community.SBAContent{
			Manifest: community.SBAManifest{
				Widget: community.Widget{ID: id, Name: id, Version: "1.0.0"},
				Format: sba.Format, FormatVersion: sba.Version, Entry: sba.ModelFile,
				HostAPI: community.RuntimeAPI{Min: 1},
			},
			Definition: sba.Definition{
				IRVersion: sba.Version,
				Provider:  sba.Provider{Adapter: "model-js", Entry: "model.js"},
				Views:     map[string]sba.View{"one": {Type: "text", Fields: []sba.Field{{Key: "count", Label: "Count"}}}},
				Windows:   map[string]sba.WindowBinding{"home": {View: "one"}},
			},
			ProviderSource: source,
		}
		raw, err := community.PackSBA(community.WidgetBundle{Detail: community.WidgetDetail{SBA: &c}})
		if err != nil {
			t.Fatal(err)
		}
		if err = a.importWidgetZipBytes(raw); err != nil {
			t.Fatal(err)
		}
		sc, ok := a.installedCommunityScript(id)
		if !ok || !sc.IsBar() || sc.SBAPackage == "" {
			t.Fatal("fixture was not installed as an SBA model")
		}
		return sc.ID
	}
	optInID := install("sba-opt-in-stage", provider)
	plainID := install("sba-plain-stage", model)
	before := a.store.Settings().Fabric
	if before.Enabled || len(before.Adapters) != 0 {
		t.Fatal("fixture unexpectedly enabled data gateway or a bridge")
	}

	for _, scenario := range []struct {
		name, skin string
		w, h       float32
	}{
		{"paper-desktop", skinDefault, 1280, 930},
		{"mac9-narrow", skinMac9, 390, 844},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			setSkin(scenario.skin)
			tt := ui.NewTester(a.view, scenario.w, scenario.h)
			a.router.Push(componentEditorURL(optInID, "home"))
			settle(tt)
			out, _ := stageOutletFor("data")
			data := fmt.Sprintf(tr("预览：%s"), tr(out.label))
			click(t, tt, data)
			if a.router.Query("surface") != "data" {
				t.Fatal("SBA Data Fabric selector did not route to the existing stage")
			}
			requireText(t, tt, tr("尚无缓存数据"))
			requireText(t, tt, "syntheticRead")
			if _, ok := a.ensureFabricService().PeekOperationReadOnly("sba-opt-in-stage", "syntheticRead"); ok {
				t.Fatal("opening the data preview invoked the source operation")
			}
			if after := a.store.Settings().Fabric; !reflect.DeepEqual(before, after) {
				t.Fatal("opening the data preview changed gateway settings")
			}

			// The model's record is not itself an exported data() declaration.
			a.router.Push(componentEditorURL(plainID, "home"))
			settle(tt)
			absent(t, tt, data)
			requireText(t, tt, "Count: 17")
			a.router.Push(componentEditorURL(plainID, "data"))
			settle(tt)
			requireText(t, tt, tr("未声明数据操作。"))
			absent(t, tt, tr("运行并缓存"))
			if after := a.store.Settings().Fabric; !reflect.DeepEqual(before, after) {
				t.Fatal("unsupported data preview changed gateway settings")
			}
		})
	}
}
