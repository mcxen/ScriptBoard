package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// applyCard3DTouch gives a home card subtle Apple/iOS-style 3D hover tilt,
// tactile press scale-down, and dynamic directional shadow.
func (a *app) applyCard3DTouch(el ui.Element, p palette, disabled bool) {
	if disabled || isMac() {
		return
	}
	const maxTilt = float32(4.5)
	var targetX, targetY, targetElev float32
	targetScale := float32(1.0)

	pressed := el.Pressed()
	px, py, over := el.PointerPosition()
	bounds := el.Bounds()
	if over && bounds.W > 0 && bounds.H > 0 {
		nx := clampF((px/bounds.W)*2-1, -1, 1)
		ny := clampF((py/bounds.H)*2-1, -1, 1)
		if pressed {
			targetX = -ny * (maxTilt * 0.6)
			targetY = nx * (maxTilt * 0.6)
			targetScale = 0.98
			targetElev = 0.25
		} else {
			targetX = -ny * maxTilt
			targetY = nx * maxTilt
			targetScale = 1.012
			targetElev = 1.0
		}
	} else if pressed {
		targetScale = 0.98
		targetElev = 0.2
	}

	dur := 150 * time.Millisecond
	if !over && !pressed {
		dur = 240 * time.Millisecond
	}
	rx := el.Animate("card3d-rx", targetX, dur)
	ry := el.Animate("card3d-ry", targetY, dur)
	sc := el.Animate("card3d-sc", targetScale, dur)
	elev := el.Animate("card3d-elev", targetElev, dur)

	if rx != 0 || ry != 0 || sc != 1.0 {
		el.Perspective(900).RotateX(rx).RotateY(ry).Scale(sc, sc)
	}

	// Dynamic iOS-inspired shadow: soft ambient at rest, lifted & directional on hover, tightened on press.
	baseAlpha := float32(0.06)
	hoverAlpha := float32(0.15)
	if p.dark {
		baseAlpha = 0.22
		hoverAlpha = 0.42
	}
	alpha := clampF(baseAlpha+(hoverAlpha-baseAlpha)*elev, 0, 1)
	sy := 2 + 10*elev
	blur := 8 + 18*elev
	sx := -ry * 1.4 * elev
	el.Shadow(sx, sy, blur, 0, ui.RGBA(0, 0, 0, alpha))
	if elev > 0.05 {
		hiAlpha := clampF(elev*0.20, 0, 1)
		if p.dark {
			hiAlpha = clampF(elev*0.12, 0, 1)
		}
		el.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, hiAlpha))
	}
}
