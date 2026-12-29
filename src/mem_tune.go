package main

import (
	"os"
	"runtime/debug"
	"strings"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
)

// tuneRuntimeMemory configures Go's GC target and soft memory limit for a
// long-lived UI/tray application so RSS stays compact after startup bursts.
// Explicit GOGC or GOMEMLIMIT environment variables always take precedence.
func tuneRuntimeMemory() {
	if strings.TrimSpace(os.Getenv("GOGC")) == "" {
		if isMobile() {
			debug.SetGCPercent(35)
		} else {
			debug.SetGCPercent(50)
		}
	}
	if strings.TrimSpace(os.Getenv("GOMEMLIMIT")) == "" {
		if isMobile() {
			debug.SetMemoryLimit(128 << 20)
		} else {
			debug.SetMemoryLimit(256 << 20)
		}
	}
}

// scheduleHideMemoryTrim releases transient main-window caches and hibernates
// inactive .bar VMs after the main window stays hidden in the tray for a brief
// grace period, while keeping active menu-bar / desktop widgets untouched.
func (a *app) scheduleHideMemoryTrim() {
	a.hideTrimMu.Lock()
	if a.hideTrimTimer != nil {
		a.hideTrimTimer.Stop()
	}
	a.hideTrimTimer = time.AfterFunc(5*time.Second, func() {
		a.postQuiet(func() {
			if !a.isPaused() {
				return
			}
			a.trimIdleMemory(false)
		})
	})
	a.hideTrimMu.Unlock()
}

func (a *app) cancelHideMemoryTrim() {
	a.hideTrimMu.Lock()
	if a.hideTrimTimer != nil {
		a.hideTrimTimer.Stop()
		a.hideTrimTimer = nil
	}
	a.hideTrimMu.Unlock()
}

// trimIdleMemory drops non-essential in-memory caches and hibernates inactive
// .bar runtimes, then returns freed spans to the OS.
func (a *app) trimIdleMemory(aggressive bool) {
	a.clearBitmapCache()
	a.releaseCommunityPreviews()
	if aggressive || (len(a.barFlyouts) == 0 && len(a.desktopWins) == 0 && len(a.detailWins) == 0) {
		barui.ClearImageCache()
	}
	if a.router == nil || !strings.HasPrefix(a.router.Path(), "/community/") {
		a.closeCommunitySandbox()
	}
	engine.ClearCompileCache()
	bar.ClearModuleCache()
	fabric.ClearInspectCache()
	now := time.Now()
	if a.now != nil {
		now = a.now()
	}
	if a.isPaused() {
		a.hibernateIdleBackgroundBars()
	} else {
		a.hibernateInactiveBars(now, true)
	}
	if aggressive && len(a.shown) > 16 {
		clear(a.shown)
	}
	go debug.FreeOSMemory()
}

// schedulePostStartupMemoryReturn triggers a one-shot OS memory return shortly
// after launch so transient seed/compile/layout allocations are released back
// to the operating system instead of inflating idle RSS.
func schedulePostStartupMemoryReturn() {
	time.AfterFunc(4*time.Second, func() {
		debug.FreeOSMemory()
	})
}
