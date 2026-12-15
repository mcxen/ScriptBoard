package bar

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scriptboard/src/internal/notify"
)

func TestBarNotificationPermissionAndDelivery(t *testing.T) {
	source := `<bar id="alerts"><permissions><notifications/></permissions><script><![CDATA[
		let status = "initial";
		export default {
			render() {
				return {tray:{title:status}, panel:h("Button",{onClick:async () => {
					await $metrix.notify({title:"Ready", silent:true});
					status = "delivered";
				}}, "Notify")};
			}
		}
	]]></script></bar>`
	for _, scenario := range []string{"accepted", "denied", "undeclared", "invalid"} {
		t.Run(scenario, func(t *testing.T) {
			xml := source
			if scenario == "undeclared" {
				xml = strings.Replace(xml, "<notifications/>", "", 1)
			} else if scenario == "invalid" {
				xml = strings.Replace(xml, "Ready", " ", 1)
			}
			spec, warnings, err := CompileCheck(xml)
			if err != nil || (scenario == "undeclared") != (len(warnings) > 0) {
				t.Fatalf("check: %v %v", warnings, err)
			}
			var calls int
			inst, err := NewInstance(spec, Options{OnNotify: func(_ context.Context, message notify.Message) <-chan error {
				calls++
				done := make(chan error, 1)
				if scenario == "denied" {
					done <- errors.New("denied by system")
				} else {
					done <- nil
				}
				return done
			}})
			if err != nil {
				t.Fatal(err)
			}
			defer inst.Close()
			if !inst.WaitIdle(time.Second) {
				t.Fatal("startup timed out")
			}
			snap, ok := inst.InvokeActionSync(inst.Snapshot().Panel.OnClickID, time.Second)
			if !ok || (scenario == "accepted") != (snap.Error == "" && snap.Tray.Title == "delivered") {
				t.Fatalf("unexpected result: %+v", snap)
			}
			if (calls == 1) != (scenario == "accepted" || scenario == "denied") {
				t.Fatalf("notification calls = %d", calls)
			}
		})
	}
}
