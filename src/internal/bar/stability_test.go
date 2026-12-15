package bar

import (
	"strings"
	"testing"
	"time"

	"github.com/MoeForge/moejs"
)

func TestRefreshBurst(t *testing.T) {
	for _, kind := range []string{"background", "manual", "inputs"} {
		t.Run(kind, func(t *testing.T) {
			spec := Spec{ID: "burst", Script: `
				let runs = 0, last = "";
				export default {
					scheduled(env) { runs++; last = env.manual ? "manual" : (env.inputs.text || "background"); },
					render() { return { tray: { title: String(runs), tooltip: last } }; }
				}`}
			inst, err := NewInstance(spec, Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer inst.Close()
			if !inst.WaitIdle(time.Second) || inst.Snapshot().Tray.Title != "1" {
				t.Fatal("initial refresh failed")
			}
			entered, release := make(chan struct{}), make(chan struct{})
			inst.loop.RunOnLoop(func(*moejs.Runtime) {
				close(entered)
				<-release
			})
			<-entered
			var lastSeq uint64
			for index := range 50 {
				switch kind {
				case "background":
					inst.Refresh()
				case "manual":
					lastSeq = inst.RefreshManual()
				case "inputs":
					text := "earlier"
					if index == 49 {
						text = kind
					}
					inst.UpdateInputs(map[string]string{"text": text}, "en")
				}
			}
			close(release)
			if !inst.WaitIdle(2 * time.Second) {
				t.Fatal("burst timed out")
			}
			snap := inst.Snapshot()
			if snap.Tray.Title != "2" || snap.Tray.Tooltip != kind || snap.Refreshing || snap.RefreshSeq < lastSeq {
				t.Fatalf("50 requests after one startup run: total runs %s, last %q, seq %d, refreshing %v", snap.Tray.Title, snap.Tray.Tooltip, snap.RefreshSeq, snap.Refreshing)
			}
		})
	}
}

func TestPendingInputsAndManualRefresh(t *testing.T) {
	inst, err := NewInstance(Spec{ID: "pending", Script: `
		let release, runs = 0, active = 0, peak = 0, result;
		export default {
			async scheduled(env) {
				runs++; active++; peak = Math.max(peak, active);
				if (runs === 1) await new Promise(resolve => { release = resolve; });
				result = [runs, peak, env.inputs.text, env.manual].join("/"); active--;
			},
			render() { return {tray:{ title: result },panel:h("Button",{onClick:()=>release()}, "Go")}; }
		}`}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if inst.WaitIdle(20 * time.Millisecond) {
		t.Fatal("unresolved run reported idle")
	}
	seq := inst.RefreshManual()
	for range 50 {
		inst.UpdateInputs(map[string]string{"text": "final"}, "en")
	}
	inst.InvokeAction(inst.Snapshot().Panel.OnClickID)
	if !inst.WaitIdle(2 * time.Second) {
		t.Fatal("pending refresh timed out")
	}
	snap := inst.Snapshot()
	if snap.Tray.Title != "2/1/final/true" || snap.RefreshSeq < seq || snap.Refreshing {
		t.Fatalf("runs/peak/value/manual = %q, seq = %d", snap.Tray.Title, snap.RefreshSeq)
	}
}

func TestInteractionSurvivesReorderButNotRemoval(t *testing.T) {
	inst, err := NewInstance(Spec{ID: "change", Script: `
		let moved = false, result = "";
		export default {
		  render() {
		    return {tray:{title:result}, panel:h("Column",{},
		      !moved && h("Button",{key:"remove", onClick:()=>{moved=true}}, "Remove"),
		      h("Button",{key:"keep",onClick:()=>{result+="K"}}, "Keep"),
		      h("Button",{key:"other",onClick:()=>{result+="X"}}, "Other"))};
		  }
		}`}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if !inst.WaitIdle(time.Second) {
		t.Fatal("startup timed out")
	}
	original := inst.Snapshot()
	dispatch := inst.ActionsFor(original)
	remove, keep := original.Panel.Children[0].OnClickID, original.Panel.Children[1].OnClickID
	dispatch(remove, nil)
	dispatch(remove, nil)
	for range 50 {
		dispatch(keep, nil)
	}
	if !inst.WaitIdle(time.Second) {
		t.Fatal("actions timed out")
	}
	if got := inst.Snapshot().Tray.Title; got != strings.Repeat("K", 50) {
		t.Fatalf("stale callbacks invoked other controls: %q", got)
	}
	inst.Close()
	if !original.Retired() {
		t.Fatal("snapshot remained active after shutdown")
	}
	dispatch(keep, nil)
}
