package main

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/store"
)

func TestComponentNotificationGrants(t *testing.T) {
	app := newTestApp(t)
	tpl, _ := bar.TemplateByID("focus-plan")
	sc := store.Script{ID: tpl.ID, Source: tpl.Source, Name: tpl.Name, Kind: store.KindBar, Origin: store.OriginUser}
	if err := app.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	sent := make(chan mygo.NotificationOptions, 3)
	app.notifications.show = func(_ context.Context, opts mygo.NotificationOptions) error { sent <- opts; return nil }
	note := notify.Message{Title: "Hello", Body: "World", ID: "sample", Silent: true}
	send := func() error { return app.mcpNotifyComponent(t.Context(), sc.ID, note) }
	if err := send(); err == nil {
		t.Fatal("ungranted delivery")
	}
	app.setGrant(sc.ID, caps.Notifications, true)
	if err := send(); err != nil {
		t.Fatal(err)
	}
	if got := <-sent; got.ID != "focus-plan:sample" || !got.Silent || got.Group != sc.ID || got.Body != note.Body {
		t.Fatalf("%+v", got)
	}
	if err := send(); err == nil {
		t.Fatal("no rate limit")
	}
	delete(app.notifications.last, sc.ID)
	app.setGrant(sc.ID, caps.Notifications, false)
	if err := send(); err == nil {
		t.Fatal("revoked delivery")
	}
}

func TestDesktopCardNotification(t *testing.T) {
	app := newTestApp(t)
	sc := store.Script{ID: "test-notice", Name: "Test", Origin: store.OriginUser, Source: `export function meta(){return {name:"Test",platforms:["desktop"],needs:["notifications"]}}
	export function render(){return {big:"42",notification:{title:"Card",body:"42"}}}`}
	if err := app.store.SaveScript(sc); err != nil {
		t.Fatal(err)
	}
	sent := make(chan string, 2)
	app.notifications.show = func(_ context.Context, opts mygo.NotificationOptions) error { sent <- opts.Title; return nil }
	app.setGrant(sc.ID, caps.Notifications, true)
	state := app.ensure(sc.ID, sc, nil)
	if state.err != nil {
		t.Fatal(state.err)
	}
	select {
	case title := <-sent:
		if title != "Card" {
			t.Fatal(title)
		}
	case <-time.After(time.Second):
		t.Fatal("no card notification")
	}
	delete(app.notifications.last, sc.ID)
	app.invalidate(sc.ID)
	app.ensure(sc.ID, sc, nil)
	if !app.notifications.last[sc.ID].IsZero() {
		t.Fatal("duplicate notification")
	}
}
