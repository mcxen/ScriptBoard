package barui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

func TestTableBoundedScrollAndProgressRanges(t *testing.T) {
	rows := make([]any, 20)
	for index := range rows {
		rows[index] = []any{index}
	}
	scroll := ui.NewScrollState()
	tester := ui.NewTester(func() {
		opts := RenderOptions{PageKey: "jobs", ScrollState: func(key string) *ui.ScrollState {
			if key != "jobs:table:builds" {
				t.Fatalf("unexpected scroll key %q", key)
			}
			return scroll
		}}
		RenderNode(&bar.Node{Type: "Table", Props: map[string]any{
			"columns": []any{"Build"}, "rows": rows, "height": 120, "scrollKey": "builds",
		}}, ThemeFor(false, false), opts)
		for index, style := range []string{"solid", "segmented", "matrix", "unknown"} {
			RenderNode(&bar.Node{Type: "Progress", Props: map[string]any{
				"ariaLabel": fmt.Sprintf("Job %d", index), "style": style,
				"value": 2, "max": 5, "indeterminate": style == "unknown",
			}}, ThemeFor(false, false), opts)
		}
	}, 320, 360)
	tester.Frame()
	tester.Frame()
	if scroll.MaxY() <= 0 {
		t.Fatal("bounded rows should scroll")
	}
	for index, want := range []float64{40, 40, 40, -1} {
		info, ok := tester.AccessNamed(fmt.Sprintf("Job %d", index))
		if !ok || info.Role != ui.RoleProgress || info.Now != want {
			t.Fatalf("progress %d: got %+v", index, info)
		}
	}
}

func TestBarFieldTypingAcrossRenders(t *testing.T) {
	for _, kind := range []string{"Input", "TextArea"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal("")
			submitted := ""
			focus := &FieldFocus{}
			tester := ui.NewTester(func() {
				ui.Dynamic(func() {
					node := &bar.Node{Type: kind, Props: map[string]any{"key": "task", "placeholder": "Task", "value": value.Get(), "maxLength": int64(4)}, OnChangeID: "edit", OnSubmitID: "submit"}
					RenderNode(node, ThemeFor(false, false), RenderOptions{FieldFocus: focus, OnActionArg: func(id string, arg any) {
						if id == "edit" {
							value.Set(arg.(string))
						} else {
							submitted = arg.(string)
						}
					}})
				})
			}, 320, 240)
			tester.Frame()
			if err := tester.Focus("Task"); err != nil {
				t.Fatal(err)
			}
			for _, token := range []string{"A", "B", "字", "CD"} {
				tester.Type(token)
				tester.Frame()
			}
			if kind == "Input" {
				tester.Key(0, ui.KeyEnter)
			} else {
				tester.Key(ui.Cmd, ui.KeyEnter)
			}
			tester.Frame()
			if value.Peek() != "AB字C" || submitted != value.Peek() {
				t.Fatalf("value %q, submit %q", value.Peek(), submitted)
			}
		})
	}
}

func TestBarNativeFieldEvents(t *testing.T) {
	tpl, _ := bar.TemplateByID("focus-plan")
	_, snap, _, err := bar.CheckRender(tpl.Source, "en")
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]string{}
	for _, action := range bar.CollectActions(snap) {
		actions[action.ID] = action.Key + "." + action.Event
	}
	got := map[string]any{}
	tester := ui.NewTester(func() {
		RenderPanel(snap, ThemeFor(false, false), RenderOptions{OnActionArg: func(id string, arg any) {
			got[actions[id]] = arg
		}})
	}, 360, 520)
	tester.Frame()
	for _, label := range []string{"Deep work", "Break", "Notify me on save", "Work", "Study", "+"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("%s: %v (%v)", label, err, tester.Texts())
		}
		tester.Frame()
	}
	for event, expected := range map[string]any{"presets.change": "deep", "presets.sort": "rest", "notify.change": true, "mode.change": "study", "minutes.change": float64(26)} {
		if got[event] != expected {
			t.Errorf("want %s=%v, got %v", event, expected, got)
		}
	}
}

func TestBarNumericFields(t *testing.T) {
	number := ui.NewSignal(float64(12))
	var changes []float64
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			node := &bar.Node{Type: "NumberInput", Props: map[string]any{"value": number.Get()}, OnChangeID: "change"}
			RenderNode(node, ThemeFor(false, false), RenderOptions{OnActionArg: func(_ string, next any) {
				number.Set(next.(float64))
			}})
		})
		slider := &bar.Node{Type: "Slider", Props: map[string]any{"step": 10, "max": 100}, OnChangeID: "change"}
		RenderNode(slider, ThemeFor(false, false), RenderOptions{OnActionArg: func(_ string, next any) {
			changes = append(changes, next.(float64))
		}})
	}, 320, 180)
	tester.Frame()
	tester.ClickAt(ui.Point{X: 30, Y: 14})
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("4")
	tester.Frame()
	tester.Type("2")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if number.Peek() != 42 {
		t.Fatalf("typed number = %v", number.Peek())
	}
	tester.Drag(ui.Point{X: 30, Y: 42}, ui.Point{X: 260, Y: 42})
	tester.Frame()
	if len(changes) != 1 || changes[0] != 80 {
		t.Fatalf("slider updates %v", changes)
	}
}
