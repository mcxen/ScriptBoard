package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type displayInfo struct {
	ID       int64
	Label    string
	Internal bool
	Primary  bool
	Bounds   mygo.Rectangle
	WorkArea mygo.Rectangle
}

func connectedDisplays() []displayInfo {
	ds := mygo.Screen.Displays()
	out := make([]displayInfo, 0, len(ds))
	for _, d := range ds {
		out = append(out, displayInfo{
			ID:       d.ID,
			Label:    d.Label,
			Internal: d.Internal,
			Primary:  d.Primary,
			Bounds:   d.Bounds,
			WorkArea: d.WorkArea,
		})
	}
	return out
}

func displayKindLabel(internal bool) string {
	if internal {
		return tr("内接")
	}
	return tr("外接")
}

func displaysSummary(displays []displayInfo) string {
	if len(displays) == 0 {
		return ""
	}
	var parts []string
	for _, d := range displays {
		name := strings.TrimSpace(d.Label)
		if name == "" {
			name = fmt.Sprintf("#%d", d.ID)
		}
		parts = append(parts, fmt.Sprintf("%s: %s", displayKindLabel(d.Internal), name))
	}
	return strings.Join(parts, " · ")
}

func nearestDisplay(displays []displayInfo, p mygo.Point) (displayInfo, bool) {
	if len(displays) == 0 {
		return displayInfo{}, false
	}
	best := displays[0]
	bestDist := math.Inf(1)
	for _, d := range displays {
		b := d.Bounds
		dx := math.Max(math.Max(float64(b.X-p.X), 0), float64(p.X-(b.X+b.Width)))
		dy := math.Max(math.Max(float64(b.Y-p.Y), 0), float64(p.Y-(b.Y+b.Height)))
		if dist := dx*dx + dy*dy; dist < bestDist {
			best = d
			bestDist = dist
		}
	}
	return best, true
}

func matchingDisplay(displays []displayInfo, r mygo.Rectangle) (displayInfo, bool) {
	if len(displays) == 0 || r.Width <= 0 || r.Height <= 0 {
		return displayInfo{}, false
	}
	best := displays[0]
	bestArea := -1
	for _, d := range displays {
		b := d.Bounds
		w := min(b.X+b.Width, r.X+r.Width) - max(b.X, r.X)
		h := min(b.Y+b.Height, r.Y+r.Height) - max(b.Y, r.Y)
		area := max(w, 0) * max(h, 0)
		if area > bestArea {
			best = d
			bestArea = area
		}
	}
	if bestArea <= 0 {
		return displayInfo{}, false
	}
	return best, true
}

func primaryDisplay(displays []displayInfo) (displayInfo, bool) {
	if len(displays) == 0 {
		return displayInfo{}, false
	}
	for _, d := range displays {
		if d.Primary {
			return d, true
		}
	}
	return displays[0], true
}

// resolveTargetDisplay picks the target display (respecting "cursor",
// "internal", or "external"), decides whether an anchored tray flyout to
// trayBounds can be used on that display, and computes a work-area-clamped
// screen position when opening a floating panel window on another display.
func resolveTargetDisplay(displays []displayInfo, pref string, cursor mygo.Point, trayBounds mygo.Rectangle, panelW, panelH int) (target displayInfo, useAnchoredFlyout bool, pos mygo.Point) {
	if len(displays) == 0 {
		return displayInfo{}, trayBounds.Width > 0 && trayBounds.Height > 0, mygo.Point{}
	}
	clicked, hasClicked := nearestDisplay(displays, cursor)
	trayDisp, hasTray := matchingDisplay(displays, trayBounds)
	prim, _ := primaryDisplay(displays)

	switch strings.ToLower(strings.TrimSpace(pref)) {
	case "internal":
		found := false
		for _, d := range displays {
			if d.Internal {
				if !found || d.Primary {
					target = d
					found = true
				}
			}
		}
		if !found {
			if hasClicked {
				target = clicked
			} else {
				target = prim
			}
		}
	case "external":
		found := false
		if hasClicked && !clicked.Internal {
			target = clicked
			found = true
		} else {
			for _, d := range displays {
				if !d.Internal {
					target = d
					found = true
					break
				}
			}
		}
		if !found {
			if hasClicked {
				target = clicked
			} else {
				target = prim
			}
		}
	default: // "" or "cursor"
		switch {
		case hasClicked:
			target = clicked
		case hasTray:
			target = trayDisp
		default:
			target = prim
		}
	}

	useAnchoredFlyout = hasTray && trayDisp.ID == target.ID

	wa := target.WorkArea
	if wa.Width <= 0 || wa.Height <= 0 {
		wa = target.Bounds
	}
	if panelW <= 0 {
		panelW = 300
	}
	if panelH <= 0 {
		panelH = 320
	}

	// Anchor horizontally near cursor if cursor is inside target display (or tray
	// bounds if on target display); otherwise place at top-right of target work area.
	var x, y int
	tb := target.Bounds
	cursorInTarget := cursor.X >= tb.X && cursor.X < tb.X+tb.Width && cursor.Y >= tb.Y && cursor.Y < tb.Y+tb.Height
	switch {
	case useAnchoredFlyout:
		x = trayBounds.X + (trayBounds.Width-panelW)/2
	case cursorInTarget:
		x = cursor.X - panelW/2
	default:
		x = wa.X + wa.Width - panelW - 12
	}

	minX := wa.X + 8
	maxX := wa.X + max(8, wa.Width-panelW-8)
	if minX > maxX {
		minX, maxX = wa.X, wa.X
	}
	x = max(minX, min(x, maxX))

	// If cursor is near bottom taskbar of target display, place panel above;
	// otherwise place near top menu bar edge of target display.
	if cursorInTarget && cursor.Y > tb.Y+tb.Height/2 {
		y = wa.Y + wa.Height - panelH - 8
	} else {
		y = wa.Y + 6
	}
	minY := wa.Y + 6
	maxY := wa.Y + max(6, wa.Height-panelH-6)
	if minY > maxY {
		minY, maxY = wa.Y, wa.Y
	}
	y = max(minY, min(y, maxY))

	return target, useAnchoredFlyout, mygo.Point{X: x, Y: y}
}

func (a *app) recentlyClosedFlyout(id string) bool {
	if a.barFlyoutClosedAt == nil {
		return false
	}
	t, ok := a.barFlyoutClosedAt[id]
	return ok && time.Since(t) < 250*time.Millisecond
}

func (a *app) forgetFlyout(id string) {
	if a.floatingBarFlyoutID != nil && a.floatingBarFlyoutID.Peek() == id {
		a.floatingBarFlyoutID.Set("")
	}
	delete(a.barFlyouts, id)
	delete(a.barFlyoutActive, id)
}

func (a *app) closeComponentFlyout(id string) {
	win := a.barFlyouts[id]
	a.forgetFlyout(id)
	if win != nil && a.win != nil {
		win.Close()
	}
}

func (a *app) markFlyoutClosed(id string) {
	a.forgetFlyout(id)
	if a.barFlyoutClosedAt == nil {
		a.barFlyoutClosedAt = map[string]time.Time{}
	}
	a.barFlyoutClosedAt[id] = time.Now()
}

func barMaterialVibrancy(material string) mygo.Vibrancy {
	return barPanelVibrancy(material, nil)
}

func barPanelVibrancy(material string, blurRadius *float64) mygo.Vibrancy {
	switch strings.ToLower(strings.TrimSpace(material)) {
	case "glass":
		if blurRadius != nil && *blurRadius <= 8 {
			return mygo.VibrancyGlassClear
		}
		return mygo.VibrancyGlass
	case "hud":
		return mygo.VibrancyHUD
	case "solid":
		return mygo.VibrancyNone
	default:
		return mygo.VibrancyPopover
	}
}

func (a *app) openTrayPanelWindow(id string, t *mygo.Tray, pref string, panelW, panelH int, build func()) *mygo.Window {
	view := barViewport{width: panelW, height: panelH}
	return a.openTrayPanelWindowWithMaterial(id, t, pref, view, "popover", func(barViewport) { build() })
}

func (display displayInfo) panelHeight(height int) int {
	available := display.WorkArea.Height
	if available <= 0 {
		available = display.Bounds.Height
	}
	if available > 14 {
		height = min(height, available-14)
	}
	return max(1, height)
}

func panelHeightUpdater(initial int, apply func(int)) func(int) {
	current, pending := initial, initial
	queued := false
	return func(height int) {
		pending = height
		if queued || pending == current {
			return
		}
		queued = true
		ui.Current().Post(func() {
			queued = false
			if pending != current {
				current = pending
				apply(current)
			}
		})
	}
}

func trayFlyoutBackgroundColor(vib mygo.Vibrancy) string {
	if vib == mygo.VibrancyNone {
		return "light-dark(#fbfbfa, #1d1f23)"
	}
	return ""
}

func trayFlyoutOptions(t *mygo.Tray, panelW, panelH int, vib mygo.Vibrancy, build func()) mygo.FlyoutOptions {
	return mygo.FlyoutOptions{
		Tray:      t,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     panelW,
		Height:    panelH,
		Focusable: true,
		Hidden:    runtime.GOOS == "darwin",
		// Keep Popover false: on macOS, MyGo's tray NSPopover calls
		// activateIgnoringOtherApps:YES, which raises ScriptBoard's main window
		// over the user's active app. A non-popover Flyout uses a nonactivating
		// NSPanel at NSPopUpMenuWindowLevel so only the menu bar panel opens.
		Popover:         false,
		Vibrancy:        vib,
		BackgroundColor: trayFlyoutBackgroundColor(vib),
		Shadow:          true,
		CornerRadius:    14,
		Content:         ui.View(build),
	}
}

func trayPanelWindowOptions(pos mygo.Point, panelW, panelH int, vib mygo.Vibrancy, content mygo.Content) mygo.WindowOptions {
	return mygo.WindowOptions{
		Panel:             true,
		Frameless:         true,
		Transparent:       vib != mygo.VibrancyNone,
		Vibrancy:          vib,
		BackgroundColor:   trayFlyoutBackgroundColor(vib),
		CornerRadius:      14,
		Width:             panelW,
		Height:            panelH,
		X:                 pos.X,
		Y:                 pos.Y,
		UseContentSize:    true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Hidden:            runtime.GOOS == "darwin",
		Content:           content,
	}
}

func (a *app) openTrayPanelWindowWithMaterial(id string, t *mygo.Tray, pref string, view barViewport, material string, build func(barViewport)) *mygo.Window {
	return a.openTrayPanelWindowWithBackdrop(id, t, pref, view, material, nil, build)
}

func (a *app) openTrayPanelWindowWithBackdrop(id string, t *mygo.Tray, pref string, view barViewport, material string, blurRadius *float64, build func(barViewport)) *mygo.Window {
	view, build = a.withDesktopControl(id, view, build)
	displays := connectedDisplays()
	cursor := mygo.Screen.CursorScreenPoint()
	trayBounds := t.Bounds()
	target, useAnchoredFlyout, _ := resolveTargetDisplay(displays, pref, cursor, trayBounds, view.width, view.height)
	if os.Getenv("SCRIPTBOARD_FLYOUT_FORCE") != "" {
		useAnchoredFlyout = true
	}

	vib := barPanelVibrancy(material, blurRadius)
	var win *mygo.Window
	panelBounds := func(height int) mygo.Rectangle {
		_, _, pos := resolveTargetDisplay(displays, pref, cursor, trayBounds, view.width, height)
		return mygo.Rectangle{X: pos.X, Y: pos.Y, Width: view.width, Height: height}
	}
	view.height = target.panelHeight(view.height)
	resize := panelHeightUpdater(view.height, func(height int) {
		if win == nil || a.barFlyouts[id] != win {
			return
		}
		if useAnchoredFlyout {
			win.SetSize(view.width, height)
			return
		}
		win.SetBounds(panelBounds(height))
	})
	view.resize = func(height int) { resize(target.panelHeight(height)) }
	if useAnchoredFlyout {
		win = mygo.NewFlyout(trayFlyoutOptions(t, view.width, view.height, vib, func() { build(view) }))
		win.OnClosed(func() {
			if a.barFlyouts[id] == win {
				a.markFlyoutClosed(id)
			}
		})
		if runtime.GOOS == "darwin" {
			// Join all Spaces (including full-screen apps) before showing so opening
			// the flyout from another Space never switches to the main window's Space.
			win.SetVisibleOnAllWorkspaces(true)
			win.OnReadyToShow(win.Show)
		}
		return win
	}

	bounds := panelBounds(view.height)
	pos := mygo.Point{X: bounds.X, Y: bounds.Y}
	win = mygo.NewWindow(trayPanelWindowOptions(pos, bounds.Width, bounds.Height, vib, ui.View(func() {
		build(view)
		ui.Shortcut(0, ui.KeyEscape, func() {
			if win != nil {
				win.Close()
			}
		})
	})))
	win.OnBlur(func() {
		win.Close()
	})
	win.OnClosed(func() {
		if a.barFlyouts[id] == win {
			a.markFlyoutClosed(id)
		}
	})
	win.SetPosition(pos.X, pos.Y)
	if runtime.GOOS == "darwin" {
		win.SetVisibleOnAllWorkspaces(true)
		win.OnReadyToShow(win.Show)
	}
	return win
}
