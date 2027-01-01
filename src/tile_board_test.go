package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"
)

func TestTileBoardDispatch(t *testing.T) {
	host := newTestApp(t)
	host.set.Offline = false
	if err := host.store.SetSettings(host.set); err != nil {
		t.Fatal(err)
	}
	script := store.Script{ID: "comm-tile-test", Name: "Lights", Home: true, Origin: store.OriginCommunity, Source: `
export function meta() { return {name:"Lights", vars:[{key:"did",default:"01"}]}; }
export function data() { return {id:"lights",operations:{power:{kind:"sink"}}}; }
export function power(input) { return {message:input.did}; }
export function render(ctx) {
  return {title:"Lights",sub:"Living room",layout:{title:"show"},tiles:ctx.features.tileBoard && {
    hero:{title:"Ceiling",value:"68%",progress:68,icon:"lightbulb",tone:"amber",
      action:{label:"Turn off",action:"fabric:self/power",params:{did:"{did}",on:false}}},
    items:[{title:"Lamp",value:"Online",icon:"lamp",tone:"mint",action:{label:"Pick lamp",action:"set_var:did=02"}}],
    shortcuts:[{title:"Cinema",icon:"film",tone:"blue",action:{label:"Run cinema",action:"fabric:self/power",params:{scene:"cinema"}}}]
  }};
}`}
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	calls := make(chan map[string]any, 4)
	host.actionRunner = ActionRunner{RunFabric: func(ctx context.Context, id, operation string, input any, options fabric.InvokeOptions) (fabric.Envelope, error) {
		calls <- input.(map[string]any)
		return fabric.Envelope{Data: map[string]any{"message": "Done"}}, nil
	}}
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			host.trackUI()
			host.card(script, store.CardBox{Span: 8, Height: 400}, 8, 392)
		})
	}, 392, 400)
	settle(tester)
	requireText(t, tester, "68%")
	if len(calls) != 0 {
		t.Fatal("render dispatched an action")
	}
	click(t, tester, "Pick lamp")
	if host.currentSettings().ParamsFor(script.ID)["did"] != "02" {
		t.Fatal("selection was not saved")
	}
	for _, label := range []string{"Turn off", "Run cinema"} {
		click(t, tester, label)
		waitUntil(t, time.Second, func() bool { return len(calls) == 1 && !host.isFabricOpBusy("lights", "power") })
		input := <-calls
		if label == "Turn off" && (input["did"] != "02" || input["on"] != false) || label == "Run cinema" && input["scene"] != "cinema" {
			t.Fatalf("wrong action payload %v", input)
		}
	}
}

func TestTileRangeCommitsOnlyOnApply(t *testing.T) {
	host := newTestApp(t)
	host.set.Offline = false
	if err := host.store.SetSettings(host.set); err != nil {
		t.Fatal(err)
	}
	script := store.Script{ID: "range-card", Name: "Light", Home: true, Origin: store.OriginUser, Source: `
export function meta() { return {name:"Light"}; }
export function data() { return {id:"range-card",operations:{level:{kind:"sink"}}}; }
export function level(input) { return input; }
export function render(ctx) {
  return {title:"Light",layout:{title:"show"},tiles:ctx.features.tileBoard && {
    hero:{title:"Desk lamp",value:"40%",tone:"amber"},
    ranges:[{label:"Brightness",unit:"%",min:1,max:100,step:1,value:40,param:"propValue",
      action:{label:"Apply brightness",action:"fabric:self/level",params:{propName:"brightness"}}}]
  }};
}`}
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	calls := make(chan map[string]any, 2)
	host.actionRunner = ActionRunner{RunFabric: func(ctx context.Context, id, operation string, input any, options fabric.InvokeOptions) (fabric.Envelope, error) {
		calls <- input.(map[string]any)
		return fabric.Envelope{Data: map[string]any{"message": "ok"}}, nil
	}}
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			host.trackUI()
			host.card(script, store.CardBox{Span: 8, Height: 330}, 8, 392)
		})
	}, 392, 330)
	settle(tester)
	_, hasSlider := tester.AccessNamed("Brightness")
	if !hasSlider {
		t.Fatal("brightness slider not rendered")
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyRight)
	settle(tester)
	requireText(t, tester, "42%")
	if len(calls) != 0 {
		t.Fatal("moving slider sent an immediate control command")
	}
	click(t, tester, "Apply brightness")
	waitUntil(t, 3*time.Second, func() bool { return len(calls) == 1 && !host.isFabricOpBusy("range-card", "level") })
	payload := <-calls
	if payload["propName"] != "brightness" || payload["propValue"] != float64(42) {
		t.Fatalf("unexpected slider payload: %#v", payload)
	}
}

func TestTileBoardWriteRefreshesOnlyProperties(t *testing.T) {
	host := newTestApp(t)
	host.set.Offline = false
	if err := host.store.SetSettings(host.set); err != nil {
		t.Fatal(err)
	}
	script := store.Script{ID: "lamp-card", Name: "Lamp", Home: true, Origin: store.OriginUser, Source: `
export function meta() {
  return {name:"Lamp", refreshSources:["props"], sources:{
    auth:{fetch:"auth",ttl:60}, props:{fetch:"props",ttl:60}
  }};
}
export function data() { return {id:"lamp",operations:{toggle:{kind:"sink"}}}; }
function count(key) {
  const next = Number(kv.get(key)) + 1;
  kv.set(key, String(next));
  return next;
}
export function auth() { return count("auth"); }
export function props() { return {reads:count("reads"), writes:kv.get("writes") || "0"}; }
export function toggle() { return count("writes"); }
export function render(ctx) {
  const {auth, props} = ctx.sources;
  return {tiles:{hero:{title:"Lamp", value:[auth,props.reads,props.writes].join("/"),
    action:{label:"Toggle",action:"fabric:self/toggle"}}}};
}`}
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			host.trackUI()
			host.card(script, store.CardBox{Span: 8, Height: 400}, 8, 392)
		})
	}, 392, 400)
	settle(tester)
	requireText(t, tester, "1/1/0")
	click(t, tester, "Toggle")
	waitUntil(t, 3*time.Second, func() bool {
		settle(tester)
		return tester.HasText("1/2/1")
	})
}

func TestTileBoardMarketPreview(t *testing.T) {
	directory := os.Getenv("SB_TILE_WIDGET")
	if directory == "" {
		t.Skip("set SB_TILE_WIDGET to render a JS tile board using mock.json")
	}
	read := func(name string) []byte {
		raw, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	var fixture struct{ Sources map[string]json.RawMessage }
	if err := json.Unmarshal(read("mock.json"), &fixture); err != nil {
		t.Fatal(err)
	}
	source := string(read("widget.js"))
	compiled, err := engine.CompileLang("widget.js", source, "zh")
	if err != nil {
		t.Fatal(err)
	}
	script := store.Script{ID: "tile-preview", Name: compiled.Meta.Name, Source: source, Home: true}
	host := newTestApp(t)
	host.set.Offline = false
	if err := host.store.SetSettings(host.set); err != nil {
		t.Fatal(err)
	}
	if err := host.store.SaveScript(script); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { setThemeMode(themeSystem) })
	for _, mode := range []string{themeLight, themeDark} {
		setThemeMode(mode)
		for _, size := range []struct {
			name          string
			width, height float32
			span          int
		}{
			{"large", 392, 400, 8}, {"medium", 300, 208, 4}, {"small", 170, 128, 3}, {"wide", 640, 208, 12}, {"detail", 760, 560, 8}, {"phone", 358, 400, 8},
		} {
			for index, option := range compiled.Meta.Dims[0].Options {
				host.dims[script.ID] = []int{index}
				_, view := host.viewOf(script.ID, compiled.Meta.Dims)
				result, err := compiled.Run(t.Context(), engine.Input{Now: host.now(), Lang: "zh", Theme: mode, Vars: engine.ResolveVars(compiled.Meta.Vars, nil), Sources: fixture.Sources, View: view})
				if err != nil || result.Tiles == nil {
					t.Fatalf("view %s: %v", option.Label, err)
				}
				run := &runState{res: result}
				host.runs[host.runKeyOf(script.ID, script, compiled.Meta, view)] = run
				tester := ui.NewTester(func() {
					applySkin()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(pal().canvas)).Children(func() {
						if size.name == "detail" {
							host.fullViewBody(script, compiled.Meta, run, size.width, 0, false)
						} else {
							host.card(script, store.CardBox{Span: size.span, Height: size.height}, size.span, size.width)
						}
					})
				}, size.width+32, size.height+32)
				tester.SetScale(2)
				settle(tester)
				savePNG(t, tester, fmt.Sprintf("%s-%d-%s", size.name, index, mode))
			}
		}
	}
}
