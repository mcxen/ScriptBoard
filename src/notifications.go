package main

import (
	"context"
	"errors"
	"log"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/store"
)

type notificationState struct {
	last  map[string]time.Time
	cards map[string]notify.Message
	show  func(context.Context, mygo.NotificationOptions) error
}

func (a *app) notifyCard(sc store.Script, meta engine.Meta, msg *notify.Message) {
	if msg == nil {
		delete(a.notifications.cards, sc.ID)
		return
	}
	if !slices.Contains(meta.Needs, caps.Notifications) || a.notifications.cards[sc.ID] == *msg {
		return
	}
	if a.notifications.cards == nil {
		a.notifications.cards = make(map[string]notify.Message)
	}
	note := *msg
	a.notifications.cards[sc.ID] = note
	done := a.sendNotification(context.Background(), sc, note)
	go func() {
		if err := <-done; err != nil {
			log.Printf("notification %s: %v", sc.ID, err)
			a.postQuiet(func() {
				if a.notifications.cards[sc.ID] == note {
					delete(a.notifications.cards, sc.ID)
				}
			})
		}
	}()
}

func (a *app) sendNotification(ctx context.Context, sc store.Script, msg notify.Message) <-chan error {
	done := make(chan error, 1)
	a.postQuiet(func() {
		if err := ctx.Err(); err != nil {
			done <- err
			return
		}
		current, ok := a.store.Script(sc.ID)
		if !ok || current.Source != sc.Source || !a.specOf(current).Needing(caps.Notifications) || !a.granted(current, caps.Notifications) ||
			(sc.IsBar() && !a.barPlacement(sc.ID).Enabled) {
			done <- errors.New("notifications are not enabled for this component")
			return
		}
		if err := msg.Validate(); err != nil {
			done <- err
			return
		}
		show := a.notifications.show
		if show == nil {
			if a.win == nil || !mygo.NotificationsSupported() {
				done <- errors.New("system notifications unavailable")
				return
			}
			show = func(ctx context.Context, opts mygo.NotificationOptions) error {
				return mygo.NewNotification(opts).ShowContext(ctx)
			}
		}
		if time.Since(a.notifications.last[sc.ID]) < 3*time.Second {
			done <- errors.New("notification rate limit: wait 3 seconds")
			return
		}
		if a.notifications.last == nil {
			a.notifications.last = make(map[string]time.Time)
		}
		a.notifications.last[sc.ID] = time.Now()
		opts := mygo.NotificationOptions{Title: msg.Title, Body: msg.Body, Subtitle: msg.Subtitle, Silent: msg.Silent, Group: sc.ID}
		if msg.ID != "" {
			opts.ID = sc.ID + ":" + msg.ID
		}
		go func() {
			delivery, cancel := context.WithTimeout(ctx, time.Minute)
			defer cancel()
			done <- show(delivery, opts)
		}()
	})
	return done
}
