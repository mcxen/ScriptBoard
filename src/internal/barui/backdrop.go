package barui

import (
	"math"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

const (
	// DefaultVibrantLightOpacity is the default frosted white surface veil alpha
	// applied over vibrant light panels so dark windows behind the flyout never
	// bleed straight through the content area.
	DefaultVibrantLightOpacity float32 = 0.82
	// DefaultVibrantDarkOpacity is the default translucent dark surface veil
	// applied over vibrant dark panels.
	DefaultVibrantDarkOpacity float32 = 0.74
	// DefaultVibrantHUDOpacity is the default obsidian veil alpha for HUD panels.
	DefaultVibrantHUDOpacity float32 = 0.78
	// maxBackdropBlurRadius caps Gaussian backdrop blur in DIPs.
	maxBackdropBlurRadius float32 = 80
)

// PanelBackdrop captures the resolved surface veil, card border, and Gaussian
// backdrop blur for a rendered .bar panel.
type PanelBackdrop struct {
	Surface       mygostyle.Color
	Border        mygostyle.Color
	BlurRadius    float32
	HasExplicitBG bool
	HasOverride   bool
}

// backdropMaterial composes a Gaussian backdrop blur with an optional tinted
// surface veil in a single ui.Material pass.
type backdropMaterial struct {
	blur glass.Blur
	tint mygostyle.Color
}

func (m backdropMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if m.blur.Radius > 0 {
		m.blur.PaintMaterial(p, box, radii)
	}
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

// Apply attaches the resolved backdrop blur and/or surface veil to el.
func (b PanelBackdrop) Apply(el ui.Element) ui.Element {
	if b.BlurRadius > 0 {
		return el.Material(backdropMaterial{
			blur: glass.Blur{Radius: b.BlurRadius},
			tint: b.Surface,
		})
	}
	if b.Surface.A > 0 {
		return el.Style(mygostyle.Background(b.Surface))
	}
	return el
}

// PanelBlurRadius returns the effective blurRadius declared on snap's root
// panel node, falling back to fallback (e.g. Spec.BlurRadius). Nil means unset.
func PanelBlurRadius(snap bar.Snapshot, fallback *float64) *float64 {
	if snap.Panel != nil && snap.Panel.Props != nil {
		if r, ok := panelBlurProp(snap.Panel.Props); ok {
			v := float64(clampBlurRadius(r))
			return &v
		}
	}
	if fallback != nil {
		v := float64(clampBlurRadius(float32(*fallback)))
		return &v
	}
	return nil
}

// ResolvePanelBackdrop resolves the panel surface veil and backdrop blur from
// built-in material/theme defaults, manifest RenderOptions, and root panel
// node props (highest priority).
func ResolvePanelBackdrop(snap bar.Snapshot, th Theme, opts RenderOptions) PanelBackdrop {
	mat := strings.ToLower(strings.TrimSpace(opts.Material))
	var baseRGB mygostyle.Color
	var defaultAlpha float32
	borderCol := th.Border

	switch {
	case mat == "hud":
		baseRGB = mygostyle.RGB(10, 11, 15)
		defaultAlpha = 0.94
		if th.Vibrancy {
			defaultAlpha = DefaultVibrantHUDOpacity
		}
		borderCol = mygostyle.RGBA(255, 255, 255, 0.12)
	case mat == "solid" || !th.Vibrancy:
		baseRGB = th.Surface
		defaultAlpha = 1
	default:
		if th.Dark {
			baseRGB = mygostyle.RGB(24, 27, 34)
			defaultAlpha = DefaultVibrantDarkOpacity
		} else {
			baseRGB = mygostyle.RGB(255, 255, 255)
			defaultAlpha = DefaultVibrantLightOpacity
		}
	}

	tintStr := strings.TrimSpace(opts.BackgroundTint)
	var opacityVal float32
	hasOpacity := false
	if opts.PanelOpacity != nil {
		opacityVal = clampOpacity(float32(*opts.PanelOpacity))
		hasOpacity = true
	}
	var blurRadius float32
	if opts.BlurRadius != nil {
		blurRadius = clampBlurRadius(float32(*opts.BlurRadius))
	}

	if snap.Panel != nil && snap.Panel.Props != nil {
		props := snap.Panel.Props
		if s, ok := panelTintProp(props); ok {
			tintStr = s
		}
		if op, ok := panelOpacityProp(props); ok {
			opacityVal = clampOpacity(op)
			hasOpacity = true
		}
		if r, ok := panelBlurProp(props); ok {
			blurRadius = clampBlurRadius(r)
		}
	}

	hasOverride := tintStr != "" || hasOpacity
	hasExplicitBG := panelHasExplicitBackdrop(snap.Panel)

	var surface mygostyle.Color
	switch {
	case tintStr != "":
		surface = parseTintColor(tintStr, th, baseRGB.Alpha(defaultAlpha))
		if hasOpacity {
			surface = surface.Alpha(opacityVal)
		}
	case hasOpacity:
		surface = baseRGB.Alpha(opacityVal)
	case opts.Frameless && hasExplicitBG:
		// Respect components (e.g. HUD obsidian panels) that explicitly paint
		// their own full-bleed root gradient/background unless they also pass
		// backgroundTint or opacity.
		surface = mygostyle.Transparent
	default:
		surface = baseRGB.Alpha(defaultAlpha)
	}

	return PanelBackdrop{
		Surface:       surface,
		Border:        borderCol,
		BlurRadius:    blurRadius,
		HasExplicitBG: hasExplicitBG,
		HasOverride:   hasOverride,
	}
}

func panelHasExplicitBackdrop(panel *bar.Node) bool {
	if panel == nil || panel.Props == nil {
		return false
	}
	if _, ok := panel.Props["gradient"].(map[string]any); ok {
		return true
	}
	if bg, ok := PropString(panel.Props, "background"); ok {
		trimmed := strings.TrimSpace(bg)
		if trimmed != "" && !strings.EqualFold(trimmed, "transparent") && !strings.EqualFold(trimmed, "none") {
			return true
		}
	}
	return false
}

func panelOpacityProp(props map[string]any) (float32, bool) {
	for _, key := range []string{"opacity", "panelOpacity", "surfaceOpacity", "backgroundOpacity"} {
		if v, ok := PropFloat(props, key); ok && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) {
			return v, true
		}
	}
	return 0, false
}

func panelTintProp(props map[string]any) (string, bool) {
	for _, key := range []string{"backgroundTint", "background-tint"} {
		if v, ok := PropString(props, key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

func panelBlurProp(props map[string]any) (float32, bool) {
	for _, key := range []string{"blurRadius", "backdropBlur", "blur-radius"} {
		if v, ok := PropFloat(props, key); ok && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) {
			return v, true
		}
	}
	return 0, false
}

func hasPanelBackdropProps(props map[string]any) bool {
	if props == nil {
		return false
	}
	for _, key := range []string{
		"opacity", "panelOpacity", "surfaceOpacity", "backgroundOpacity",
		"backgroundTint", "background-tint",
		"blurRadius", "backdropBlur", "blur-radius",
	} {
		if _, ok := props[key]; ok {
			return true
		}
	}
	return false
}

func stripPanelBackdropProps(props map[string]any) {
	for _, key := range []string{
		"opacity", "panelOpacity", "surfaceOpacity", "backgroundOpacity",
		"backgroundTint", "background-tint",
		"blurRadius", "backdropBlur", "blur-radius",
	} {
		delete(props, key)
	}
}

func clampOpacity(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 1
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampBlurRadius(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	if v > maxBackdropBlurRadius {
		return maxBackdropBlurRadius
	}
	return v
}

func parseTintColor(raw string, th Theme, fallback mygostyle.Color) mygostyle.Color {
	s := strings.TrimSpace(raw)
	if s == "" {
		return fallback
	}
	if strings.EqualFold(s, "transparent") || strings.EqualFold(s, "none") {
		return mygostyle.Transparent
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "light-dark(") && strings.HasSuffix(s, ")") {
		inner := s[len("light-dark(") : len(s)-1]
		if lightPart, darkPart, ok := splitTopLevelPair(inner); ok {
			chosen := lightPart
			if th.Dark {
				chosen = darkPart
			}
			return parseTintColor(chosen, th, fallback)
		}
	}
	return th.Color(s, fallback)
}

func splitTopLevelPair(s string) (string, string, bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
			}
		}
	}
	return "", "", false
}
