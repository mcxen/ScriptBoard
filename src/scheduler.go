package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/feed"
)

const (
	schedBarInterval      = 15 * time.Second
	schedFeedInterval     = 5 * time.Second
	schedCommandInterval  = 5 * time.Second
	schedMaintInitial     = 10 * time.Second
	schedMaintInterval    = 6 * time.Hour
	schedFeedPruneEvery   = 6 * time.Hour
	schedIdleMaxSleep     = 5 * time.Minute
	schedMinSleep         = 50 * time.Millisecond
)

// componentScheduler unifies background scheduling for all component classes
// (.bar widgets, menu bar items, live .js cards, data feeds, desktop commands,
// and cache maintenance) onto a single shared timer goroutine.
//
// Instead of five separate polling tickers waking independently, it computes
// the earliest enabled deadline and sleeps until work is actually due, while
// dispatching blocking I/O (feeds, commands, cache pruning) asynchronously with
// per-track in-flight guards so slow endpoints never stall other components.
type componentScheduler struct {
	a *app

	wakeCh   chan struct{}
	stopCh   chan struct{}
	stopOnce sync.Once
	started  atomic.Bool

	feedInFlight  atomic.Bool
	cmdInFlight   atomic.Bool
	maintInFlight atomic.Bool
}

func newComponentScheduler(a *app) *componentScheduler {
	return &componentScheduler{
		a:      a,
		wakeCh: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
}

func (s *componentScheduler) Start() {
	if s == nil || !s.started.CompareAndSwap(false, true) {
		return
	}
	go s.run()
}

func (s *componentScheduler) Wake() {
	if s == nil {
		return
	}
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func (s *componentScheduler) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *componentScheduler) run() {
	a := s.a
	now := time.Now()
	barLast := map[string]time.Time{}

	nextLive := time.Time{}
	nextBar := now.Add(schedBarInterval)
	nextFeed := now.Add(schedFeedInterval)
	nextFeedPrune := time.Time{}
	nextCmd := now.Add(schedCommandInterval)
	nextMaint := now.Add(schedMaintInitial)

	timer := time.NewTimer(schedBarInterval)
	defer timer.Stop()

	for {
		now = time.Now()
		liveActive := a.live.on.Load()
		paused := a.isPaused()
		offline := a.set.Offline
		mobile := isMobile()
		hasFeeds := a.store != nil && a.store.FeedCount() > 0
		hasCmds := !mobile && a.store != nil && a.store.CommandCount() > 0

		// 1. Live .js cards (only ticks while at least one live card is visible).
		if liveActive {
			if nextLive.IsZero() {
				nextLive = now.Add(liveTick)
			} else if !now.Before(nextLive) {
				nextLive = now.Add(liveTick)
				a.postQuiet(a.liveCheck)
			}
		} else {
			nextLive = time.Time{}
		}

		// 2. .bar components, menu-bar refresh, warm-pool LRU, and idle hibernation.
		if !now.Before(nextBar) {
			tickNow := now
			nextBar = now.Add(schedBarInterval)
			a.postQuiet(func() {
				for id := range barLast {
					if _, exists := a.store.Script(id); !exists {
						delete(barLast, id)
					}
				}
				a.refreshBarsDue(tickNow, barLast)
				if !isMobile() {
					a.refreshMenuBarDue(tickNow, barLast)
				}
			})
		}

		// 3. Data feeds (only scheduled when feeds exist and app is active).
		if !paused && hasFeeds {
			if nextFeedPrune.IsZero() || !now.Before(nextFeedPrune) {
				nextFeedPrune = now.Add(schedFeedPruneEvery)
				if s.maintInFlight.CompareAndSwap(false, true) {
					go func() {
						defer s.maintInFlight.Store(false)
						a.pruneFeeds()
					}()
				}
			}
			if !offline && !now.Before(nextFeed) {
				nextFeed = now.Add(schedFeedInterval)
				if s.feedInFlight.CompareAndSwap(false, true) {
					go func() {
						defer s.feedInFlight.Store(false)
						a.runner.PollDue(context.Background(), a.store.Feeds(), 4, func(src feed.Source, _ feed.Sample, _ error) {
							id := src.ID
							a.post(func() { a.refreshFeed(id) })
						})
					}()
				}
			}
		} else if !now.Before(nextFeed) {
			nextFeed = now.Add(schedFeedInterval)
		}

		// 4. Desktop scheduled commands (only scheduled when commands exist).
		if hasCmds && !offline {
			if !now.Before(nextCmd) {
				nextCmd = now.Add(schedCommandInterval)
				if s.cmdInFlight.CompareAndSwap(false, true) {
					go func() {
						defer s.cmdInFlight.Store(false)
						a.cmdRunner.PollDue(context.Background(), a.store.Commands(), 4, func(sp cmdrun.Spec, _ cmdrun.Record) {
							id := sp.ID
							a.post(func() { a.refreshCommandConsumers(id) })
						})
					}()
				}
			}
		} else if !now.Before(nextCmd) {
			nextCmd = now.Add(schedCommandInterval)
		}

		// 5. Periodic disk cache maintenance.
		if !paused && !now.Before(nextMaint) {
			nextMaint = now.Add(schedMaintInterval)
			if s.maintInFlight.CompareAndSwap(false, true) {
				go func() {
					defer s.maintInFlight.Store(false)
					a.runCacheMaintenance()
				}()
			}
		}

		// Sleep until the earliest active track deadline.
		wait := schedIdleMaxSleep
		consider := func(t time.Time) {
			if t.IsZero() {
				return
			}
			d := time.Until(t)
			if d < schedMinSleep {
				d = schedMinSleep
			}
			if d < wait {
				wait = d
			}
		}
		if liveActive {
			consider(nextLive)
		}
		consider(nextBar)
		if !paused && hasFeeds && !offline {
			consider(nextFeed)
		}
		if hasCmds && !offline {
			consider(nextCmd)
		}
		if !paused {
			consider(nextMaint)
		}

		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(wait)

		select {
		case <-s.stopCh:
			return
		case <-s.wakeCh:
		case <-timer.C:
		}
	}
}
