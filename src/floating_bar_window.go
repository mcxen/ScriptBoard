package main

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func floatingBarWorkArea(displays []displayInfo, anchor mygo.Rectangle) mygo.Rectangle {
	var work mygo.Rectangle
	bestArea := 0
	for _, display := range displays {
		area := display.WorkArea
		if area.Width <= 0 || area.Height <= 0 {
			area = display.Bounds
		}
		if area.Width <= 0 || area.Height <= 0 {
			continue
		}
		if work.Width == 0 || display.Primary && bestArea == 0 {
			work = area
		}
		overlapWidth := min(anchor.X+anchor.Width, area.X+area.Width) - max(anchor.X, area.X)
		overlapHeight := min(anchor.Y+anchor.Height, area.Y+area.Height) - max(anchor.Y, area.Y)
		overlap := max(0, overlapWidth) * max(0, overlapHeight)
		if overlap > bestArea {
			work, bestArea = area, overlap
		}
	}
	return work
}

func floatingBarPlacement(displays []displayInfo, saved mygo.Rectangle, width, height int) mygo.Rectangle {
	work := floatingBarWorkArea(displays, saved)
	bounds := mygo.Rectangle{X: 400, Y: 12, Width: width, Height: height}
	if work.Width == 0 {
		if saved.Width > 0 {
			bounds.X, bounds.Y = saved.X, saved.Y
		}
		return bounds
	}
	bounds.Width = min(width, max(1, work.Width-16))
	bounds.Height = min(height, work.Height)
	bounds.X, bounds.Y = work.X+(work.Width-bounds.Width)/2, work.Y+10
	if saved.Width > 0 && saved.X < work.X+work.Width && saved.X+saved.Width > work.X &&
		saved.Y < work.Y+work.Height && saved.Y+saved.Height > work.Y {
		bounds.X, bounds.Y = saved.X, saved.Y
	}
	bounds.X = max(work.X, min(bounds.X, work.X+work.Width-bounds.Width))
	bounds.Y = max(work.Y, min(bounds.Y, work.Y+work.Height-bounds.Height))
	return bounds
}

func (a *app) floatingBarPlacement(displays []displayInfo, width, height int) mygo.Rectangle {
	var saved mygo.Rectangle
	if a.set.FloatingBarHasXY {
		saved = mygo.Rectangle{X: a.set.FloatingBarX, Y: a.set.FloatingBarY, Width: width, Height: height}
		if a.floatingBarBounds.Width > 0 {
			saved.Width = a.floatingBarBounds.Width
		}
	}
	return floatingBarPlacement(displays, saved, width, height)
}

func (a *app) resolveFloatingBarPos(displays []displayInfo, width, height int) (int, int) {
	bounds := a.floatingBarPlacement(displays, width, height)
	return bounds.X, bounds.Y
}

func floatingBarWindowOptions(platform string) mygo.WindowOptions {
	opts := mygo.WindowOptions{
		Height:            floatingBarHeight,
		UseContentSize:    true,
		Frameless:         true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Transparent:       true,
		DisableShadow:     true,
		Hidden:            true,
	}
	switch platform {
	case "windows":
		opts.Panel = true
	case "darwin":
		opts.DisableFocus = true
		opts.CornerRadius = floatingBarHeight / 2
		opts.Vibrancy = mygo.VibrancyPopover
	}
	return opts
}

func (a *app) floatingBarWidth() int {
	width := a.floatingBarState.contentWidth.Peek()
	return min(floatingBarMaxWidth, max(floatingBarMinWidth, (width+7)/8*8))
}

func (a *app) layoutFloatingBar() {
	if a.win == nil || a.floatingBarState.contentWidth.Peek() == 0 {
		return
	}
	bounds := a.floatingBarPlacement(connectedDisplays(), a.floatingBarWidth(), floatingBarHeight)
	if bounds == a.floatingBarBounds {
		return
	}
	a.floatingBarBounds = bounds
	if win := a.floatingBarWin; win != nil {
		win.SetBounds(bounds)
		return
	}
	opts := floatingBarWindowOptions(runtime.GOOS)
	opts.Title = appName()
	opts.Width, opts.Height = bounds.Width, bounds.Height
	opts.Position = &mygo.Point{X: bounds.X, Y: bounds.Y}
	opts.Content = ui.View(a.floatingBarView)
	win := mygo.NewWindow(opts)
	a.floatingBarWin = win
	win.OnMove(func() {
		if a.floatingBarWin == win {
			a.floatingBarMoved(win.Bounds())
		}
	})
	win.OnClosed(func() {
		if a.floatingBarWin == win {
			a.floatingBarWin = nil
			a.floatingBarBounds = mygo.Rectangle{}
			a.closeFloatingBar()
		}
	})
	a.floatingBarDisplayOff = mygo.Screen.OnDisplaysChanged(func() {
		if a.floatingBarWin == win {
			a.closeFloatingBarFlyout()
			a.layoutFloatingBar()
		}
	})
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		win.SetVisibleOnAllWorkspaces(true)
	}
	win.ShowInactive()
}

func (a *app) cancelFloatingBarMove() {
	if a.floatingBarMoveTimer != nil {
		a.floatingBarMoveTimer.Stop()
		a.floatingBarMoveTimer = nil
	}
}

func (a *app) floatingBarMoved(bounds mygo.Rectangle) {
	if bounds.X == a.floatingBarBounds.X && bounds.Y == a.floatingBarBounds.Y {
		return
	}
	a.closeFloatingBarFlyout()
	a.floatingBarBounds = bounds
	a.set.FloatingBarHasXY = true
	a.set.FloatingBarX, a.set.FloatingBarY = bounds.X, bounds.Y
	a.cancelFloatingBarMove()
	var timer *time.Timer
	timer = time.AfterFunc(180*time.Millisecond, func() {
		a.postQuiet(func() {
			if a.floatingBarMoveTimer != timer {
				return
			}
			a.floatingBarMoveTimer = nil
			a.layoutFloatingBar()
			a.set.FloatingBarX, a.set.FloatingBarY = a.floatingBarBounds.X, a.floatingBarBounds.Y
			a.persistSettings()
		})
	})
	a.floatingBarMoveTimer = timer
}
