package barui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

// RingState persists smooth arc-length and endpoint-position easing state
// across snapshot rebuilds for a single .bar Ring or Gauge node.
type RingState struct {
	Initialized bool
	CurrentFrac float64
	FromFrac    float64
	TargetFrac  float64
	StartTime   time.Time
	Duration    time.Duration
	Animating   bool
}

// NewRingState constructs an uninitialized RingState ready for first paint.
func NewRingState() *RingState {
	return &RingState{}
}

// SetTarget updates the ring's target fraction [0..1]. On first call (or when
// animate is false / duration <= 0), it snaps immediately without animation;
// on subsequent changes it begins an eased transition from the current position.
func (rs *RingState) SetTarget(frac float64, animate bool, dur time.Duration) {
	if rs == nil {
		return
	}
	if math.IsNaN(frac) || math.IsInf(frac, 0) {
		frac = 0
	}
	if !rs.Initialized {
		rs.Initialized = true
		rs.CurrentFrac = frac
		rs.FromFrac = frac
		rs.TargetFrac = frac
		rs.Animating = false
		return
	}
	if math.Abs(frac-rs.TargetFrac) < 1e-4 {
		return
	}
	if !animate || dur <= 0 {
		rs.CurrentFrac = frac
		rs.FromFrac = frac
		rs.TargetFrac = frac
		rs.Animating = false
		return
	}
	rs.FromFrac = rs.CurrentFrac
	rs.TargetFrac = frac
	rs.StartTime = time.Time{}
	rs.Duration = dur
	rs.Animating = true
}

// Advance evaluates the eased fraction at painter clock time now, honoring
// reduceMotion by snapping immediately to TargetFrac. Returns the display
// fraction and whether another animation frame is needed.
func (rs *RingState) Advance(now time.Time, reduceMotion bool) (float64, bool) {
	if rs == nil {
		return 0, false
	}
	if !rs.Animating || reduceMotion || rs.Duration <= 0 {
		rs.CurrentFrac = rs.TargetFrac
		rs.Animating = false
		return rs.CurrentFrac, false
	}
	if rs.StartTime.IsZero() {
		rs.StartTime = now
	}
	elapsed := now.Sub(rs.StartTime)
	if elapsed <= 0 {
		rs.CurrentFrac = rs.FromFrac
		return rs.CurrentFrac, true
	}
	t := float64(elapsed) / float64(rs.Duration)
	if t >= 1.0 {
		rs.CurrentFrac = rs.TargetFrac
		rs.Animating = false
		return rs.CurrentFrac, false
	}
	// Smooth cubic ease-out: snappy launch, soft watch-like settle.
	inv := 1.0 - t
	eased := 1.0 - inv*inv*inv
	rs.CurrentFrac = rs.FromFrac + (rs.TargetFrac-rs.FromFrac)*eased
	return rs.CurrentFrac, true
}

type ringHandSpec struct {
	AngleDeg float64 // clockwise from 12 o'clock (0 = top, 90 = 3 o'clock)
	Length   float32 // fraction of radius (0.1..1.0)
	Width    float32 // DIP (0 = auto)
	Color    mygostyle.Color
	HasColor bool
}

type ringConfig struct {
	isGauge          bool
	key              string
	value            float64
	minVal           float64
	maxVal           float64
	targetFrac       float64
	size             float32
	autoSize         bool
	startAngleDeg    float64
	sweepAngleDeg    float64
	lineWidth        float32
	hasLineWidth     bool
	lineCap          ui.LineCap
	style            string // solid | gradient | dotted | ticks | radar | clock | matrix
	gradientMode     string // progress | full | track
	dimUnfilled      bool
	colors           []mygostyle.Color
	hasCustomTrack   bool
	trackColor       mygostyle.Color
	surfaceBG        mygostyle.Color
	marker           string // none | dot | ball | triangle | icon
	markerIcon       string
	markerSVG        *ui.SVG
	markerColor      mygostyle.Color
	hasMarkerColor   bool
	markerBg         mygostyle.Color
	hasMarkerBg      bool
	markerSize       float32
	markerPos        string // center | inner | outer
	markerRotate     bool
	markerRotOffset  float64
	dotCount         int
	dotSize          float32
	tickCount        int
	majorEvery       int
	tickLength       float32
	tickWidth        float32
	radarRings       int
	radarSweep       bool
	hours            float64
	minutes          float64
	seconds          float64
	hasClockTime     bool
	showSeconds      bool
	liveClock        bool
	hands            []ringHandSpec
	label            string
	unit             string
	sublabel         string
	centerIcon       string
	centerIconSVG    *ui.SVG
	centerIconColor  mygostyle.Color
	bottomIcon       string
	bottomIconSVG    *ui.SVG
	bottomLabel      string
	bottomColor      mygostyle.Color
	labelColor       mygostyle.Color
	sublabelColor    mygostyle.Color
	animate          bool
	animDuration     time.Duration
	contentTrans     *ui.ContentTransition
	accessLabel      string
}

func parseRingConfig(n *bar.Node, th Theme, opts RenderOptions, st renderState) ringConfig {
	props := n.Props
	isGauge := n.Type == "Gauge"
	baseTh := st.themeFor(th)

	cfg := ringConfig{
		isGauge:       isGauge,
		minVal:        0,
		maxVal:        100,
		size:          74,
		startAngleDeg: -90,
		sweepAngleDeg: 360,
		lineCap:       ui.RoundCap,
		style:         "solid",
		gradientMode:  "progress",
		marker:        "none",
		markerPos:     "center",
		markerRotate:  true,
		radarRings:    3,
		radarSweep:    true,
		animate:       true,
		animDuration:  420 * time.Millisecond,
		surfaceBG:     st.pal.Surface,
	}
	if isGauge {
		cfg.size = 84
		cfg.startAngleDeg = 135
		cfg.sweepAngleDeg = 270
		cfg.style = "gradient"
		cfg.marker = "dot"
	}

	// Stable state key for animation & rolling numeric transitions.
	if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
		cfg.key = strings.TrimSpace(k)
	} else if k, ok := PropString(props, "id"); ok && strings.TrimSpace(k) != "" {
		cfg.key = strings.TrimSpace(k)
	} else {
		seq := 0
		if st.ringSeq != nil {
			*st.ringSeq++
			seq = *st.ringSeq
		}
		cfg.key = fmt.Sprintf("ring:%d", seq)
	}

	// Value / min / max / percent.
	if lo, ok := toFloat64(props["min"]); ok && !math.IsNaN(lo) && !math.IsInf(lo, 0) {
		cfg.minVal = lo
	}
	if hi, ok := toFloat64(props["max"]); ok && !math.IsNaN(hi) && !math.IsInf(hi, 0) {
		cfg.maxVal = hi
	}
	if cfg.maxVal <= cfg.minVal {
		cfg.maxVal = cfg.minVal + 100
	}
	if pct, ok := toFloat64(props["percent"]); ok && !math.IsNaN(pct) && !math.IsInf(pct, 0) {
		cfg.minVal = 0
		cfg.maxVal = 100
		cfg.value = pct
	} else if v, ok := toFloat64(props["value"]); ok && !math.IsNaN(v) && !math.IsInf(v, 0) {
		cfg.value = v
	}
	frac := (cfg.value - cfg.minVal) / (cfg.maxVal - cfg.minVal)
	if propBool(props, "clamp", true) {
		frac = math.Max(0, math.Min(1, frac))
	} else {
		frac = math.Max(0, math.Min(2, frac))
	}
	cfg.targetFrac = frac

	// Sizing.
	if rawSize, exists := props["size"]; exists && rawSize != nil {
		if sStr, isStr := rawSize.(string); isStr && strings.EqualFold(strings.TrimSpace(sStr), "auto") {
			cfg.autoSize = true
		} else if sv, ok := PropFloat(props, "size"); ok && sv >= 24 {
			cfg.size = clampF(sv, 24, 360)
		}
	} else if propBool(props, "fillWidth", false) || propBool(props, "fill", false) {
		cfg.autoSize = true
	}

	// Geometry.
	if sa, ok := toFloat64(props["startAngle"]); ok && !math.IsNaN(sa) && !math.IsInf(sa, 0) {
		cfg.startAngleDeg = sa
	}
	if sw, ok := toFloat64(props["sweepAngle"]); ok && !math.IsNaN(sw) && !math.IsInf(sw, 0) {
		if math.Abs(sw) >= 15 {
			cfg.sweepAngleDeg = math.Max(-360, math.Min(360, sw))
		}
	}
	if lw, ok := PropFloat(props, "lineWidth"); ok && lw >= 1 {
		cfg.lineWidth = clampF(lw, 1, 40)
		cfg.hasLineWidth = true
	} else if tv, ok := PropFloat(props, "thickness"); ok && tv >= 1 {
		cfg.lineWidth = clampF(tv, 1, 40)
		cfg.hasLineWidth = true
	}
	capStr, _ := PropString(props, "lineCap")
	if capStr == "" {
		capStr, _ = PropString(props, "cap")
	}
	if strings.EqualFold(strings.TrimSpace(capStr), "butt") {
		cfg.lineCap = ui.ButtCap
	}

	// Style & gradientMode.
	if sv, ok := PropString(props, "style"); ok && strings.TrimSpace(sv) != "" {
		s := strings.ToLower(strings.TrimSpace(sv))
		switch s {
		case "solid", "gradient", "dotted", "ticks", "radar", "clock", "matrix":
			cfg.style = s
		}
	}
	if gm, ok := PropString(props, "gradientMode"); ok && strings.TrimSpace(gm) != "" {
		g := strings.ToLower(strings.TrimSpace(gm))
		if g == "full" || g == "track" || g == "progress" {
			cfg.gradientMode = g
		}
	}
	cfg.dimUnfilled = propBool(props, "dimUnfilled", false)

	// Colors.
	effPal := st.pal
	if cfg.style == "matrix" {
		effPal = colortheme.DefaultPalette(true)
	}
	primaryCol := baseTh.Accent
	if cs, ok := PropString(props, "color"); ok && strings.TrimSpace(cs) != "" {
		primaryCol = th.Resolve(cs, colortheme.RoleAccent, effPal, st.rawColor, primaryCol)
	}
	if rawCols, ok := props["colors"].([]any); ok && len(rawCols) > 0 {
		for _, item := range rawCols {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				c := th.Resolve(s, colortheme.RoleAccent, effPal, st.rawColor, primaryCol)
				cfg.colors = append(cfg.colors, c)
			}
		}
	}
	if len(cfg.colors) == 0 {
		cfg.colors = []mygostyle.Color{primaryCol}
		if ts, ok := PropString(props, "toColor"); ok && strings.TrimSpace(ts) != "" {
			toCol := th.Resolve(ts, colortheme.RoleAccent, effPal, st.rawColor, primaryCol)
			cfg.colors = append(cfg.colors, toCol)
		} else if cfg.style == "gradient" {
			cfg.colors = append(cfg.colors, baseTh.Cyan)
		}
	}

	// Track color.
	if ts, ok := PropString(props, "trackColor"); ok && strings.TrimSpace(ts) != "" {
		cfg.trackColor = th.Resolve(ts, colortheme.RoleSurface, st.pal, st.rawColor, baseTh.SurfaceHover)
		cfg.hasCustomTrack = true
	} else {
		if st.pal.Dark {
			cfg.trackColor = cfg.colors[0].Alpha(0.20)
			if cfg.style == "gradient" && len(cfg.colors) > 2 {
				cfg.trackColor = mygostyle.RGBA(255, 255, 255, 0.13)
			} else if cfg.style == "ticks" || cfg.style == "clock" {
				cfg.trackColor = mygostyle.RGBA(255, 255, 255, 0.18)
			}
		} else {
			cfg.trackColor = cfg.colors[0].Alpha(0.15)
			if cfg.style == "gradient" && len(cfg.colors) > 2 {
				cfg.trackColor = mygostyle.RGBA(28, 25, 23, 0.10)
			} else if cfg.style == "ticks" || cfg.style == "clock" {
				cfg.trackColor = mygostyle.RGBA(28, 25, 23, 0.16)
			}
		}
	}

	// Marker.
	if mk, ok := PropString(props, "marker"); ok && strings.TrimSpace(mk) != "" {
		m := strings.ToLower(strings.TrimSpace(mk))
		switch m {
		case "none", "dot", "icon":
			cfg.marker = m
		case "ball", "orb":
			cfg.marker = "ball"
		case "triangle", "pointer":
			cfg.marker = "triangle"
		}
	}
	if mp, ok := PropString(props, "markerPosition"); ok && strings.TrimSpace(mp) != "" {
		p := strings.ToLower(strings.TrimSpace(mp))
		if p == "center" || p == "inner" || p == "outer" {
			cfg.markerPos = p
		}
	} else if cfg.marker == "triangle" {
		cfg.markerPos = "outer"
	}
	if ms, ok := PropFloat(props, "markerSize"); ok && ms >= 3 {
		cfg.markerSize = clampF(ms, 3, 48)
	}
	if mc, ok := PropString(props, "markerColor"); ok && strings.TrimSpace(mc) != "" {
		cfg.markerColor = th.Resolve(mc, colortheme.RoleAccent, effPal, st.rawColor, cfg.colors[0])
		cfg.hasMarkerColor = true
	}
	if mbg, ok := PropString(props, "markerBg"); ok && strings.TrimSpace(mbg) != "" {
		cfg.markerBg = th.Resolve(mbg, colortheme.RoleSurface, st.pal, st.rawColor, st.pal.Surface)
		cfg.hasMarkerBg = true
	}
	cfg.markerRotate = propBool(props, "markerRotate", true)
	if mro, ok := toFloat64(props["markerRotationOffset"]); ok && !math.IsNaN(mro) && !math.IsInf(mro, 0) {
		cfg.markerRotOffset = mro
	}
	if cfg.marker == "icon" {
		cfg.markerIcon, _ = PropString(props, "markerIcon")
		if svgStr, ok := PropString(props, "markerSvg"); ok && svgStr != "" {
			cfg.markerSVG = ParseSVG(svgStr)
		}
		if cfg.markerSVG == nil && cfg.markerIcon != "" {
			cfg.markerSVG = opts.lookupIcon(cfg.markerIcon)
		}
	}

	// Dotted / Ticks / Radar / Clock options.
	if dc, ok := PropFloat(props, "dotCount"); ok && dc >= 4 {
		cfg.dotCount = int(clampF(dc, 4, 120))
	} else if segs, ok := PropFloat(props, "segments"); ok && segs >= 4 {
		cfg.dotCount = int(clampF(segs, 4, 120))
	}
	if ds, ok := PropFloat(props, "dotSize"); ok && ds >= 2 {
		cfg.dotSize = clampF(ds, 2, 24)
	}
	if tc, ok := PropFloat(props, "tickCount"); ok && tc >= 4 {
		cfg.tickCount = int(clampF(tc, 4, 120))
	}
	if me, ok := PropFloat(props, "majorEvery"); ok && me >= 1 {
		cfg.majorEvery = int(clampF(me, 1, 30))
	}
	if tl, ok := PropFloat(props, "tickLength"); ok && tl >= 2 {
		cfg.tickLength = clampF(tl, 2, 32)
	}
	if tw, ok := PropFloat(props, "tickWidth"); ok && tw >= 0.5 {
		cfg.tickWidth = clampF(tw, 0.5, 8)
	}
	if rr, ok := PropFloat(props, "radarRings"); ok && rr >= 1 {
		cfg.radarRings = int(clampF(rr, 1, 6))
	}
	cfg.radarSweep = propBool(props, "radarSweep", true)

	// Clock props.
	if hVal, ok := toFloat64(props["hours"]); ok && !math.IsNaN(hVal) {
		cfg.hours = hVal
		cfg.hasClockTime = true
	}
	if mVal, ok := toFloat64(props["minutes"]); ok && !math.IsNaN(mVal) {
		cfg.minutes = mVal
		cfg.hasClockTime = true
	}
	if sVal, ok := toFloat64(props["seconds"]); ok && !math.IsNaN(sVal) {
		cfg.seconds = sVal
		cfg.hasClockTime = true
		cfg.showSeconds = true
	}
	if ss, ok := props["showSeconds"].(bool); ok {
		cfg.showSeconds = ss
	}
	cfg.liveClock = propBool(props, "live", false)

	// Custom radial hands.
	if rawHands, ok := props["hands"].([]any); ok && len(rawHands) > 0 {
		for _, item := range rawHands {
			hm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			ang, okA := toFloat64(hm["angle"])
			if !okA || math.IsNaN(ang) {
				continue
			}
			hs := ringHandSpec{AngleDeg: ang, Length: 0.72}
			if l, ok := PropFloat(hm, "length"); ok && l > 0.05 && l <= 1.05 {
				hs.Length = l
			}
			if w, ok := PropFloat(hm, "width"); ok && w > 0.5 && w <= 12 {
				hs.Width = w
			}
			if cs, ok := PropString(hm, "color"); ok && cs != "" {
				hs.Color = th.Resolve(cs, colortheme.RoleAccent, effPal, st.rawColor, st.pal.Text)
				hs.HasColor = true
			}
			cfg.hands = append(cfg.hands, hs)
		}
	}

	// Center & bottom slots.
	cfg.label, _ = PropString(props, "label")
	cfg.unit, _ = PropString(props, "unit")
	cfg.sublabel, _ = PropString(props, "sublabel")
	if cfg.label == "" && propBool(props, "showValue", false) {
		decimals := 0
		if d, ok := PropFloat(props, "decimals"); ok && d >= 0 && d <= 4 {
			decimals = int(d)
		}
		cfg.label = strconv.FormatFloat(cfg.value, 'f', decimals, 64)
	}

	cfg.labelColor = st.pal.Text
	if cfg.style == "matrix" {
		cfg.labelColor = mygostyle.Hex("#F1F4F9")
	}
	if lc, ok := PropString(props, "labelColor"); ok && lc != "" {
		cfg.labelColor = th.Resolve(lc, colortheme.RoleText, effPal, st.rawColor, cfg.labelColor)
	}
	cfg.sublabelColor = st.pal.TextMuted
	if cfg.style == "matrix" {
		cfg.sublabelColor = mygostyle.Hex("#9AA3B5")
	}
	if sc, ok := PropString(props, "sublabelColor"); ok && sc != "" {
		cfg.sublabelColor = th.Resolve(sc, colortheme.RoleText, effPal, st.rawColor, cfg.sublabelColor)
	}

	cfg.centerIcon, _ = PropString(props, "icon")
	if svgStr, ok := PropString(props, "iconSvg"); ok && svgStr != "" {
		cfg.centerIconSVG = ParseSVG(svgStr)
	}
	if cfg.centerIconSVG == nil && cfg.centerIcon != "" {
		cfg.centerIconSVG = opts.lookupIcon(cfg.centerIcon)
	}
	cfg.centerIconColor = cfg.colors[0]
	if ic, ok := PropString(props, "iconColor"); ok && ic != "" {
		cfg.centerIconColor = th.Resolve(ic, colortheme.RoleAccent, effPal, st.rawColor, cfg.centerIconColor)
	}

	cfg.bottomIcon, _ = PropString(props, "bottomIcon")
	if svgStr, ok := PropString(props, "bottomSvg"); ok && svgStr != "" {
		cfg.bottomIconSVG = ParseSVG(svgStr)
	}
	if cfg.bottomIconSVG == nil && cfg.bottomIcon != "" {
		cfg.bottomIconSVG = opts.lookupIcon(cfg.bottomIcon)
	}
	cfg.bottomLabel, _ = PropString(props, "bottomLabel")
	cfg.bottomColor = cfg.colors[0]
	if len(cfg.colors) > 2 {
		cfg.bottomColor = st.pal.TextMuted
	}
	if bc, ok := PropString(props, "bottomColor"); ok && bc != "" {
		cfg.bottomColor = th.Resolve(bc, colortheme.RoleAccent, effPal, st.rawColor, cfg.bottomColor)
	}

	// Animation & contentTransition.
	cfg.animate = propBool(props, "animate", true)
	if durMs, ok := PropFloat(props, "animationDuration"); ok && durMs >= 0 {
		cfg.animDuration = time.Duration(clampF(durMs, 0, 5000)) * time.Millisecond
	} else if durMs, ok := PropFloat(props, "duration"); ok && durMs >= 0 {
		cfg.animDuration = time.Duration(clampF(durMs, 0, 5000)) * time.Millisecond
	}
	if rawCT, exists := props["contentTransition"]; exists {
		cfg.contentTrans = parseContentTransition(rawCT)
	} else if propBool(props, "numericTransition", true) && cfg.animate {
		cfg.contentTrans = &ui.ContentTransition{Numeric: true}
	}

	// Accessibility label.
	if al, ok := PropString(props, "ariaLabel"); ok && al != "" {
		cfg.accessLabel = al
	} else if al, ok := PropString(props, "accessibilityLabel"); ok && al != "" {
		cfg.accessLabel = al
	} else if cfg.label != "" {
		cfg.accessLabel = cfg.label
		if cfg.bottomLabel != "" {
			cfg.accessLabel += " " + cfg.bottomLabel
		} else if cfg.sublabel != "" {
			cfg.accessLabel += " " + cfg.sublabel
		}
	} else {
		cfg.accessLabel = fmt.Sprintf("%.0f%%", math.Round(cfg.targetFrac*100))
	}

	return cfg
}

func renderRingNode(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	cfg := parseRingConfig(n, th, opts, st)

	// Acquire persistent RingState across snapshot updates when provided.
	var rState *RingState
	if opts.RingState != nil {
		rState = opts.RingState(opts.pageScrollKey("ring:" + cfg.key))
	}
	if rState == nil {
		rState = NewRingState()
	}
	rState.SetTarget(cfg.targetFrac, cfg.animate, cfg.animDuration)

	boxAttrs := []mygostyle.Attr{
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	}
	if cfg.autoSize {
		boxAttrs = append(boxAttrs, mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(48))
	} else {
		boxAttrs = append(boxAttrs, mygostyle.Width(cfg.size), mygostyle.Height(cfg.size), mygostyle.NoShrink(true))
	}
	if n.OnClickID != "" {
		boxAttrs = append(boxAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}

	wrap := applySizeProps(ui.Box().Key("ring-box:"+cfg.key).Style(boxAttrs...), n.Props).
		Role(ui.RoleProgress).
		Range(cfg.minVal, cfg.maxVal, cfg.value).
		Label(cfg.accessLabel)

	if cfg.autoSize {
		measured := wrap.Size()
		wrap.Children(func() {
			ui.DynamicOn(func() int {
				w := measured.Get().Width
				if w <= 0 {
					w = cfg.size
				}
				return int(math.Round(float64(clampF(w, 40, 320))))
			}, func(d int) {
				dCfg := cfg
				dCfg.size = float32(d)
				dCfg.autoSize = false
				renderRingBody(n, dCfg, rState, th, opts, st)
			})
		})
	} else {
		wrap.Draw(func(pt *ui.Painter, r ui.Rect) {
			paintRingComplication(pt, r, cfg, rState, st.pal.Dark)
		})
		wrap.Children(func() {
			renderRingSlots(n, cfg, th, opts, st)
		})
	}

	if n.OnClickID != "" {
		wrap.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

func renderRingBody(n *bar.Node, cfg ringConfig, rState *RingState, th Theme, opts RenderOptions, st renderState) {
	inner := ui.Box().
		Key("ring-auto:"+cfg.key).
		Style(
			mygostyle.Width(cfg.size),
			mygostyle.Height(cfg.size),
			mygostyle.NoShrink(true),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
		)
	inner.Draw(func(pt *ui.Painter, r ui.Rect) {
		paintRingComplication(pt, r, cfg, rState, st.pal.Dark)
	})
	inner.Children(func() {
		renderRingSlots(n, cfg, th, opts, st)
	})
}

func (cfg ringConfig) effectiveLineWidth(diameter float32) float32 {
	if cfg.hasLineWidth {
		return clampF(cfg.lineWidth, 1, diameter*0.32)
	}
	switch cfg.style {
	case "ticks":
		return clampF(diameter*0.09, 4.5, 13)
	case "dotted":
		return clampF(diameter*0.085, 4.5, 12)
	case "radar":
		return clampF(diameter*0.075, 4, 11)
	case "clock":
		return clampF(diameter*0.08, 4, 10)
	default:
		return clampF(diameter*0.105, 4.5, 16)
	}
}

func (cfg ringConfig) hasBottomGap() bool {
	if math.Abs(cfg.sweepAngleDeg) >= 325 {
		return false
	}
	// Check if 6 o'clock (90°) falls inside the open gap.
	start := normalizeDeg360(cfg.startAngleDeg)
	sweep := cfg.sweepAngleDeg
	if sweep < 0 {
		start = normalizeDeg360(start + sweep)
		sweep = -sweep
	}
	// Angle 90° relative to start in [0, 360).
	rel := normalizeDeg360(90 - start)
	return rel > sweep
}

func normalizeDeg360(deg float64) float64 {
	m := math.Mod(deg, 360)
	if m < 0 {
		m += 360
	}
	return m
}

func renderRingSlots(n *bar.Node, cfg ringConfig, th Theme, opts RenderOptions, st renderState) {
	diameter := cfg.size
	lw := cfg.effectiveLineWidth(diameter)
	hasBottom := cfg.bottomIconSVG != nil || cfg.bottomLabel != ""
	bottomGap := cfg.hasBottomGap()

	// Custom children slot: inset cleanly inside the inner safe circle.
	if len(n.Children) > 0 {
		inset := lw + clampF(diameter*0.06, 3, 10)
		bottomPad := inset
		if hasBottom && !bottomGap {
			bottomPad += clampF(diameter*0.14, 10, 22)
		}
		ui.Column().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.Padding(inset, inset, bottomPad, inset),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Gap(1),
		).Children(func() {
			for _, ch := range n.Children {
				renderNodeWith(ch, th, opts, st)
			}
		})
	} else if cfg.label != "" || cfg.sublabel != "" || cfg.centerIconSVG != nil {
		// Built-in complication center typography slot.
		padBottom := float32(0)
		if hasBottom && bottomGap {
			padBottom = clampF(diameter*0.06, 2, 10)
		} else if hasBottom && !bottomGap {
			padBottom = clampF(diameter*0.13, 6, 18)
		}
		ui.Column().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Height(mygostyle.Fill),
			mygostyle.Padding(0, lw+2, padBottom, lw+2),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Gap(1),
		).Children(func() {
			if cfg.centerIconSVG != nil {
				icSize := clampF(diameter*0.18, 10, 24)
				ui.Icon(cfg.centerIconSVG).Style(
					mygostyle.FontSize(icSize),
					mygostyle.TextColor(cfg.centerIconColor),
				)
			}
			if cfg.label != "" {
				runeCount := utf8.RuneCountInString(cfg.label)
				scale := float32(0.285)
				switch {
				case runeCount >= 5:
					scale = 0.185
				case runeCount == 4:
					scale = 0.215
				case runeCount == 3:
					scale = 0.245
				}
				if cfg.unit != "" {
					scale *= 0.88
				}
				fs := clampF(diameter*scale, 11.5, 42)
				if customFS, ok := PropFloat(n.Props, "fontSize"); ok && customFS >= 10 {
					fs = customFS
				}
				fw := mygostyle.Weight(700)
				if customFW, ok := PropFloat(n.Props, "fontWeight"); ok && customFW >= 100 {
					fw = mygostyle.Weight(int(customFW))
				}

				if cfg.unit != "" {
					ui.Row().Style(
						mygostyle.Align(mygostyle.End),
						mygostyle.Justify(mygostyle.Center),
						mygostyle.Gap(1.5),
					).Children(func() {
						lblEl := ui.Text(cfg.label).
							Key("ring-val:"+cfg.key).
							Style(
								mygostyle.FontSize(fs),
								mygostyle.FontWeight(fw),
								mygostyle.LetterSpacing(-0.5),
								mygostyle.FontFeatures("tnum"),
								mygostyle.TextColor(cfg.labelColor),
								mygostyle.NoWrap(true),
							)
						if cfg.contentTrans != nil {
							lblEl.ContentTransition(*cfg.contentTrans)
						}
						unitFS := clampF(fs*0.48, 9.5, 16)
						ui.Text(cfg.unit).Style(
							mygostyle.FontSize(unitFS),
							mygostyle.FontWeight(600),
							mygostyle.TextColor(cfg.sublabelColor),
							mygostyle.Padding(0, 0, clampF(fs*0.10, 1, 3), 0),
							mygostyle.NoWrap(true),
						)
					})
				} else {
					lblEl := ui.Text(cfg.label).
						Key("ring-val:"+cfg.key).
						Style(
							mygostyle.FontSize(fs),
							mygostyle.FontWeight(fw),
							mygostyle.LetterSpacing(-0.5),
							mygostyle.FontFeatures("tnum"),
							mygostyle.TextColor(cfg.labelColor),
							mygostyle.NoWrap(true),
						)
					if cfg.contentTrans != nil {
						lblEl.ContentTransition(*cfg.contentTrans)
					}
				}
			}
			if cfg.sublabel != "" {
				subFS := clampF(diameter*0.115, 9.5, 14)
				ui.Text(cfg.sublabel).Style(
					mygostyle.FontSize(subFS),
					mygostyle.FontWeight(600),
					mygostyle.LetterSpacing(0.3),
					mygostyle.TextColor(cfg.sublabelColor),
					mygostyle.NoWrap(true),
				)
			}
		})
	}

	// Bottom complication slot: sits right in the bottom gap for open gauges,
	// or neatly tucked near the lower inner rim on closed rings.
	if hasBottom {
		bottomOffset := float32(1)
		if !bottomGap {
			bottomOffset = lw + clampF(diameter*0.07, 4, 12)
		} else {
			bottomOffset = clampF(diameter*0.015, 0.5, 4)
		}
		icSize := clampF(diameter*0.155, 10, 20)
		lblFS := clampF(diameter*0.115, 9.5, 13.5)
		ui.Row().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Left(0),
			mygostyle.Right(0),
			mygostyle.Bottom(bottomOffset),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Gap(2.5),
		).Children(func() {
			if cfg.bottomIconSVG != nil {
				ui.Icon(cfg.bottomIconSVG).Style(
					mygostyle.FontSize(icSize),
					mygostyle.TextColor(cfg.bottomColor),
				)
			}
			if cfg.bottomLabel != "" {
				ui.Text(cfg.bottomLabel).Style(
					mygostyle.FontSize(lblFS),
					mygostyle.FontWeight(700),
					mygostyle.LetterSpacing(0.3),
					mygostyle.FontFeatures("tnum"),
					mygostyle.TextColor(cfg.bottomColor),
					mygostyle.NoWrap(true),
				)
			}
		})
	}
}

func sampleRingColor(colors []mygostyle.Color, t float64) mygostyle.Color {
	if len(colors) == 0 {
		return mygostyle.Hex("#3F76AD")
	}
	if len(colors) == 1 {
		return colors[0]
	}
	if t <= 0 {
		return colors[0]
	}
	if t >= 1 {
		return colors[len(colors)-1]
	}
	scaled := t * float64(len(colors)-1)
	idx := int(scaled)
	if idx >= len(colors)-1 {
		return colors[len(colors)-1]
	}
	local := float32(scaled - float64(idx))
	return colors[idx].Mix(colors[idx+1], local)
}

func paintRingComplication(pt *ui.Painter, r ui.Rect, cfg ringConfig, rState *RingState, dark bool) {
	diameter := min(r.W, r.H)
	if diameter < 16 {
		return
	}
	reduceMotion := pt.ReduceMotion() || pt.Preferences().ReduceMotion
	curFrac, needFrame := rState.Advance(pt.Now(), reduceMotion)
	if needFrame {
		pt.AnimationFrameRate(60)
	}

	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	lw := cfg.effectiveLineWidth(diameter)

	// Reserve clean outer margin for external markers (triangle/ball/icon).
	outerPad := float32(1.5)
	if cfg.marker == "triangle" && cfg.markerPos == "outer" {
		outerPad = clampF(diameter*0.075, 5, 11)
	} else if cfg.marker == "ball" {
		outerPad = clampF(lw*0.35, 2.5, 6)
	} else if cfg.marker == "icon" {
		outerPad = clampF(lw*0.45, 3, 8)
	}
	rad := diameter/2 - lw/2 - outerPad
	if rad <= 5 {
		return
	}

	startRad := cfg.startAngleDeg * math.Pi / 180.0
	sweepRad := cfg.sweepAngleDeg * math.Pi / 180.0
	curAngle := startRad + sweepRad*curFrac

	switch cfg.style {
	case "matrix":
		paintRingMatrix(pt, cx, cy, diameter/2, curFrac, cfg.colors[0])
		return
	case "dotted":
		paintRingDotted(pt, cx, cy, rad, lw, startRad, sweepRad, curFrac, curAngle, cfg, dark)
	case "ticks":
		paintRingTicks(pt, cx, cy, rad, lw, startRad, sweepRad, curFrac, cfg, dark)
	case "radar":
		paintRingRadar(pt, cx, cy, rad, lw, startRad, sweepRad, curFrac, curAngle, cfg, dark)
	case "clock":
		paintRingClock(pt, cx, cy, rad, lw, diameter, cfg, dark, reduceMotion)
	case "gradient":
		paintRingGradient(pt, cx, cy, rad, lw, startRad, sweepRad, curFrac, cfg)
	default: // "solid"
		paintRingSolid(pt, cx, cy, rad, lw, startRad, sweepRad, curFrac, cfg)
	}

	// Custom hands overlay (if specified on any non-clock style too).
	if len(cfg.hands) > 0 {
		paintCustomHands(pt, cx, cy, rad, diameter, cfg.hands, cfg.colors[0], dark)
	}

	// Endpoint marker (for all styles except matrix/clock unless explicitly set).
	if cfg.marker != "" && cfg.marker != "none" && cfg.style != "matrix" {
		paintRingMarker(pt, cx, cy, rad, lw, diameter, curAngle, curFrac, cfg, dark)
	}
}

func buildArcPath(cx, cy, rad float32, startRad, sweepRad float64, cap ui.LineCap) *ui.Path {
	p := (&ui.Path{}).Cap(cap)
	absDeg := math.Abs(sweepRad) * 180.0 / math.Pi
	steps := max(12, int(math.Ceil(absDeg/4.0)))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		ang := startRad + sweepRad*t
		px := cx + float32(math.Cos(ang))*rad
		py := cy + float32(math.Sin(ang))*rad
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	return p
}

func paintRingSolid(pt *ui.Painter, cx, cy, rad, lw float32, startRad, sweepRad, frac float64, cfg ringConfig) {
	isClosed := math.Abs(cfg.sweepAngleDeg) >= 359.5
	if isClosed {
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), lw, cfg.trackColor)
	} else {
		trackPath := buildArcPath(cx, cy, rad, startRad, sweepRad, cfg.lineCap)
		pt.StrokePath(trackPath, lw, cfg.trackColor)
	}
	if frac <= 0.002 {
		return
	}
	col := cfg.colors[0]
	if isClosed && frac >= 0.998 {
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), lw, col)
		return
	}
	arc := buildArcPath(cx, cy, rad, startRad, sweepRad*min(frac, 1.0), cfg.lineCap)
	pt.StrokePath(arc, lw, col)
}

func paintRingGradient(pt *ui.Painter, cx, cy, rad, lw float32, startRad, sweepRad, frac float64, cfg ringConfig) {
	isClosed := math.Abs(cfg.sweepAngleDeg) >= 359.5
	fullSpectrum := cfg.gradientMode == "full" || cfg.gradientMode == "track"

	if !fullSpectrum {
		if isClosed {
			pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), lw, cfg.trackColor)
		} else {
			trackPath := buildArcPath(cx, cy, rad, startRad, sweepRad, cfg.lineCap)
			pt.StrokePath(trackPath, lw, cfg.trackColor)
		}
		if frac <= 0.002 {
			return
		}
	}

	drawSpan := sweepRad
	maxColorT := 1.0
	if !fullSpectrum {
		f := math.Min(frac, 1.0)
		drawSpan = sweepRad * f
		// Multi-stop gauges (>= 3 stops like AQI) map stops across the whole scale;
		// 2-color gradients stretch smoothly across the active arc.
		if len(cfg.colors) >= 3 {
			maxColorT = f
		}
	}

	absDeg := math.Abs(drawSpan) * 180.0 / math.Pi
	segs := max(24, int(math.Ceil(absDeg/2.5)))
	if segs > 144 {
		segs = 144
	}
	overlap := 0.012
	if drawSpan < 0 {
		overlap = -overlap
	}

	// Paint start round cap first so it blends cleanly under segment 0.
	if cfg.lineCap == ui.RoundCap {
		sx := cx + float32(math.Cos(startRad))*rad
		sy := cy + float32(math.Sin(startRad))*rad
		c0 := sampleRingColor(cfg.colors, 0)
		pt.Fill(ui.Rect{X: sx - lw/2, Y: sy - lw/2, W: lw, H: lw}, c0, lw/2)
	}

	for i := 0; i < segs; i++ {
		t0 := float64(i) / float64(segs)
		t1 := float64(i+1) / float64(segs)
		tMid := (t0 + t1) * 0.5
		a0 := startRad + drawSpan*t0
		a1 := startRad + drawSpan*t1
		if i < segs-1 {
			a1 += overlap
		}
		col := sampleRingColor(cfg.colors, tMid*maxColorT)
		if fullSpectrum && cfg.dimUnfilled && tMid > frac {
			col = col.Alpha(0.28)
		}
		p := (&ui.Path{}).Cap(ui.ButtCap)
		x0 := cx + float32(math.Cos(a0))*rad
		y0 := cy + float32(math.Sin(a0))*rad
		xMid := cx + float32(math.Cos((a0+a1)*0.5))*rad
		yMid := cy + float32(math.Sin((a0+a1)*0.5))*rad
		x1 := cx + float32(math.Cos(a1))*rad
		y1 := cy + float32(math.Sin(a1))*rad
		p.MoveTo(x0, y0).LineTo(xMid, yMid).LineTo(x1, y1)
		pt.StrokePath(p, lw, col)
	}

	if cfg.lineCap == ui.RoundCap {
		endRad := startRad + drawSpan
		ex := cx + float32(math.Cos(endRad))*rad
		ey := cy + float32(math.Sin(endRad))*rad
		cEnd := sampleRingColor(cfg.colors, maxColorT)
		if fullSpectrum && cfg.dimUnfilled && frac < 0.995 {
			cEnd = cEnd.Alpha(0.28)
		}
		pt.Fill(ui.Rect{X: ex - lw/2, Y: ey - lw/2, W: lw, H: lw}, cEnd, lw/2)
	}
}

func paintRingDotted(pt *ui.Painter, cx, cy, rad, lw float32, startRad, sweepRad, frac, curAngle float64, cfg ringConfig, dark bool) {
	isClosed := math.Abs(cfg.sweepAngleDeg) >= 359.5
	count := cfg.dotCount
	if count <= 0 {
		count = int(math.Round(math.Abs(cfg.sweepAngleDeg) / 10.5))
		if count < 14 {
			count = 14
		}
		if count > 40 {
			count = 40
		}
	}
	dotR := clampF(lw*0.44, 1.5, 6.0)
	if cfg.dotSize > 0 {
		dotR = clampF(cfg.dotSize/2, 1.2, 12.0)
	}

	// Keep spacing clean so dots never fuse on compact panel rings.
	arcLen := float32(math.Abs(sweepRad)) * rad
	if count > 1 {
		maxDotR := (arcLen / float32(count)) * 0.36
		if dotR > maxDotR && maxDotR >= 1.2 {
			dotR = maxDotR
		}
	}

	// Clearance zone around icon marker (e.g. plane flying along dotted ring).
	iconClearRad := 0.0
	if cfg.marker == "icon" && rad > 0 {
		icSize := cfg.markerSize
		if icSize <= 0 {
			icSize = clampF(rad*0.36, 12, 22)
		}
		iconClearRad = float64(icSize*0.62) / float64(rad)
	}

	denom := float64(count - 1)
	if isClosed {
		denom = float64(count)
	}
	if denom < 1 {
		denom = 1
	}

	litPos := frac * denom
	for i := 0; i < count; i++ {
		t := float64(i) / denom
		ang := startRad + sweepRad*t

		if iconClearRad > 0 {
			dAng := math.Abs(shortestAngleDiff(ang, curAngle))
			if dAng < iconClearRad {
				continue
			}
		}

		px := cx + float32(math.Cos(ang))*rad
		py := cy + float32(math.Sin(ang))*rad
		activeCol := sampleRingColor(cfg.colors, t)

		// Smooth fractional illumination on the leading edge for buttery animation.
		litAmount := clamp01(litPos - float64(i) + 0.5)
		if frac <= 0.001 {
			litAmount = 0
		} else if frac >= 0.999 {
			litAmount = 1
		}

		if litAmount > 0.02 {
			rDot := dotR * float32(0.84+0.16*litAmount)
			if dark && litAmount > 0.6 {
				haloR := rDot * 1.48
				pt.Fill(ui.Rect{X: px - haloR, Y: py - haloR, W: haloR * 2, H: haloR * 2}, activeCol.Alpha(float32(0.16*litAmount)), haloR)
			}
			col := cfg.trackColor.Mix(activeCol, float32(litAmount))
			pt.Fill(ui.Rect{X: px - rDot, Y: py - rDot, W: rDot * 2, H: rDot * 2}, col, rDot)
		} else {
			rOff := dotR * 0.84
			pt.Fill(ui.Rect{X: px - rOff, Y: py - rOff, W: rOff * 2, H: rOff * 2}, cfg.trackColor, rOff)
		}
	}
}

func paintRingTicks(pt *ui.Painter, cx, cy, rad, lw float32, startRad, sweepRad, frac float64, cfg ringConfig, dark bool) {
	isClosed := math.Abs(cfg.sweepAngleDeg) >= 359.5
	count := cfg.tickCount
	if count <= 0 {
		if isClosed {
			count = 48
		} else {
			count = 36
		}
	}
	majorEvery := cfg.majorEvery
	if majorEvery <= 0 {
		switch {
		case count%6 == 0:
			majorEvery = 6
		case count%5 == 0:
			majorEvery = 5
		default:
			majorEvery = 4
		}
	}

	tickLen := cfg.tickLength
	if tickLen <= 0 {
		tickLen = clampF(lw*1.25, 5, 16)
	}
	tickW := cfg.tickWidth
	if tickW <= 0 {
		tickW = clampF(rad*0.038, 1.2, 2.4)
	}
	outerR := rad + lw*0.48
	fullSpectrum := cfg.gradientMode == "full" || cfg.gradientMode == "track"

	denom := float64(count - 1)
	if isClosed {
		denom = float64(count)
	}
	if denom < 1 {
		denom = 1
	}
	litPos := frac * denom

	for i := 0; i < count; i++ {
		t := float64(i) / denom
		ang := startRad + sweepRad*t
		isMajor := i%majorEvery == 0 || (!isClosed && i == count-1)

		lenThis := tickLen * 0.68
		wThis := tickW
		if isMajor {
			lenThis = tickLen
			wThis = tickW * 1.32
		}

		rOut := outerR
		rIn := outerR - lenThis
		cosA := float32(math.Cos(ang))
		sinA := float32(math.Sin(ang))
		x0, y0 := cx+cosA*rIn, cy+sinA*rIn
		x1, y1 := cx+cosA*rOut, cy+sinA*rOut

		activeCol := sampleRingColor(cfg.colors, t)
		var col mygostyle.Color
		if fullSpectrum {
			col = activeCol
			if !isMajor {
				col = col.Alpha(0.78)
			}
		} else {
			lit := clamp01(litPos - float64(i) + 0.5)
			if frac <= 0.001 {
				lit = 0
			} else if frac >= 0.999 {
				lit = 1
			}
			if lit > 0.02 {
				col = cfg.trackColor.Mix(activeCol, float32(lit))
			} else {
				col = cfg.trackColor
				if isMajor {
					if dark {
						col = col.Mix(mygostyle.Hex("#FFFFFF"), 0.18)
					} else {
						col = col.Mix(mygostyle.Hex("#000000"), 0.16)
					}
				}
			}
		}

		p := (&ui.Path{}).Cap(ui.RoundCap).MoveTo(x0, y0).LineTo(x1, y1)
		pt.StrokePath(p, wThis, col)
	}
}

func paintRingRadar(pt *ui.Painter, cx, cy, rad, lw float32, startRad, sweepRad, frac, curAngle float64, cfg ringConfig, dark bool) {
	col := cfg.colors[0]
	rings := cfg.radarRings
	if rings < 1 {
		rings = 3
	}

	// Concentric radar guide circles (subtle, expanding outward to rad).
	for i := 1; i <= rings; i++ {
		rf := float32(i) / float32(rings)
		rr := rad * (0.34 + 0.66*rf)
		alpha := float32(0.14 + 0.10*rf)
		if !dark {
			alpha *= 0.85
		}
		strokeW := float32(1.0)
		if i == rings {
			strokeW = 1.25
		}
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rr), strokeW, col.Alpha(alpha))
	}

	// Subtle cardinal radar ticks at outer rim (N/E/S/W) keeping center uncluttered.
	spokeAlpha := float32(0.16)
	if !dark {
		spokeAlpha = 0.13
	}
	for k := 0; k < 4; k++ {
		ang := float64(k) * math.Pi / 2
		r0 := rad * 0.78
		r1 := rad * 0.98
		pt.Line(
			cx+float32(math.Cos(ang))*r0, cy+float32(math.Sin(ang))*r0,
			cx+float32(math.Cos(ang))*r1, cy+float32(math.Sin(ang))*r1,
			1.0, col.Alpha(spokeAlpha),
		)
	}

	// Outer radar track arc.
	isClosed := math.Abs(cfg.sweepAngleDeg) >= 359.5
	if isClosed {
		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), lw*0.72, cfg.trackColor)
	} else {
		pt.StrokePath(buildArcPath(cx, cy, rad, startRad, sweepRad, cfg.lineCap), lw*0.72, cfg.trackColor)
	}

	if frac <= 0.002 {
		return
	}

	// Optional soft radar sweep trail wedge behind the head.
	if cfg.radarSweep {
		trailRad := math.Min(math.Abs(sweepRad*frac), math.Pi/2.8)
		if sweepRad < 0 {
			trailRad = -trailRad
		}
		const wedges = 10
		innerSweepR := rad * 0.48
		for w := 0; w < wedges; w++ {
			f0 := float64(w) / float64(wedges)
			f1 := float64(w+1) / float64(wedges)
			a0 := curAngle - trailRad*(1.0-f0)
			a1 := curAngle - trailRad*(1.0-f1)
			alpha := float32(f1*f1) * 0.16
			if !dark {
				alpha *= 0.8
			}
			sec := &ui.Path{}
			sec.MoveTo(cx+float32(math.Cos(a0))*innerSweepR, cy+float32(math.Sin(a0))*innerSweepR)
			sec.LineTo(cx+float32(math.Cos(a0))*rad, cy+float32(math.Sin(a0))*rad)
			sec.LineTo(cx+float32(math.Cos(a1))*rad, cy+float32(math.Sin(a1))*rad)
			sec.LineTo(cx+float32(math.Cos(a1))*innerSweepR, cy+float32(math.Sin(a1))*innerSweepR)
			sec.Close()
			pt.FillPath(sec, col.Alpha(alpha))
		}
	}

	// Active outer progress arc (supports single color or gradient).
	if len(cfg.colors) > 1 {
		paintRingGradientArcOnly(pt, cx, cy, rad, lw*0.86, startRad, sweepRad*min(frac, 1.0), cfg.colors, cfg.lineCap)
	} else {
		arc := buildArcPath(cx, cy, rad, startRad, sweepRad*min(frac, 1.0), cfg.lineCap)
		pt.StrokePath(arc, lw*0.86, col)
	}

	// Subtle radial scanner arm + glowing blip at head (unless explicit marker replaces it).
	if cfg.marker == "" || cfg.marker == "none" {
		endCol := sampleRingColor(cfg.colors, min(frac, 1.0))
		bx := cx + float32(math.Cos(curAngle))*rad
		by := cy + float32(math.Sin(curAngle))*rad
		rInnerArm := rad * 0.60
		pt.Line(
			cx+float32(math.Cos(curAngle))*rInnerArm,
			cy+float32(math.Sin(curAngle))*rInnerArm,
			bx, by, 1.2, endCol.Alpha(0.55),
		)
		blipR := clampF(lw*0.62, 2.8, 5.5)
		pt.Fill(ui.Rect{X: bx - blipR*1.8, Y: by - blipR*1.8, W: blipR * 3.6, H: blipR * 3.6}, endCol.Alpha(0.24), blipR*1.8)
		pt.Fill(ui.Rect{X: bx - blipR, Y: by - blipR, W: blipR * 2, H: blipR * 2}, endCol, blipR)
		coreR := blipR * 0.42
		pt.Fill(ui.Rect{X: bx - coreR, Y: by - coreR, W: coreR * 2, H: coreR * 2}, mygostyle.Hex("#FFFFFF").Alpha(0.85), coreR)
	}
}

func paintRingGradientArcOnly(pt *ui.Painter, cx, cy, rad, lw float32, startRad, drawSpan float64, colors []mygostyle.Color, cap ui.LineCap) {
	absDeg := math.Abs(drawSpan) * 180.0 / math.Pi
	segs := max(20, int(math.Ceil(absDeg/3.0)))
	if segs > 120 {
		segs = 120
	}
	overlap := 0.012
	if drawSpan < 0 {
		overlap = -overlap
	}
	if cap == ui.RoundCap {
		sx := cx + float32(math.Cos(startRad))*rad
		sy := cy + float32(math.Sin(startRad))*rad
		pt.Fill(ui.Rect{X: sx - lw/2, Y: sy - lw/2, W: lw, H: lw}, sampleRingColor(colors, 0), lw/2)
	}
	for i := 0; i < segs; i++ {
		t0 := float64(i) / float64(segs)
		t1 := float64(i+1) / float64(segs)
		a0 := startRad + drawSpan*t0
		a1 := startRad + drawSpan*t1
		if i < segs-1 {
			a1 += overlap
		}
		col := sampleRingColor(colors, (t0+t1)*0.5)
		p := (&ui.Path{}).Cap(ui.ButtCap).
			MoveTo(cx+float32(math.Cos(a0))*rad, cy+float32(math.Sin(a0))*rad).
			LineTo(cx+float32(math.Cos(a1))*rad, cy+float32(math.Sin(a1))*rad)
		pt.StrokePath(p, lw, col)
	}
	if cap == ui.RoundCap {
		endRad := startRad + drawSpan
		ex := cx + float32(math.Cos(endRad))*rad
		ey := cy + float32(math.Sin(endRad))*rad
		pt.Fill(ui.Rect{X: ex - lw/2, Y: ey - lw/2, W: lw, H: lw}, sampleRingColor(colors, 1), lw/2)
	}
}

func paintRingClock(pt *ui.Painter, cx, cy, rad, lw, diameter float32, cfg ringConfig, dark, reduceMotion bool) {
	dialR := diameter/2 - 1.5
	faceCol := mygostyle.RGBA(255, 255, 255, 0.045)
	rimCol := mygostyle.RGBA(255, 255, 255, 0.14)
	majorTickCol := mygostyle.Hex("#F0EFEA")
	minorTickCol := mygostyle.RGBA(255, 255, 255, 0.28)
	handCol := mygostyle.Hex("#F5F5F7")
	innerHandCol := mygostyle.Hex("#1C1C1F")
	if !dark {
		faceCol = mygostyle.RGBA(28, 25, 23, 0.035)
		rimCol = mygostyle.RGBA(28, 25, 23, 0.14)
		majorTickCol = mygostyle.Hex("#181715")
		minorTickCol = mygostyle.RGBA(28, 25, 23, 0.24)
		handCol = mygostyle.Hex("#181715")
		innerHandCol = mygostyle.Hex("#FFFFFF")
	}
	accentCol := cfg.colors[0]

	// Watch dial background & crisp outer bezel rim.
	pt.Fill(ui.Rect{X: cx - dialR, Y: cy - dialR, W: dialR * 2, H: dialR * 2}, faceCol, dialR)
	pt.StrokePath((&ui.Path{}).Circle(cx, cy, dialR-0.5), 1.1, rimCol)

	// 60 minute ticks + 12 bold hour ticks (Apple Watch Meridian / Chronograph style).
	tickOuter := dialR - clampF(diameter*0.055, 3, 7)
	minorLen := clampF(diameter*0.042, 2.2, 5.5)
	majorLen := clampF(diameter*0.095, 5.0, 11.5)
	minorW := clampF(diameter*0.011, 0.8, 1.3)
	majorW := clampF(diameter*0.022, 1.5, 2.6)

	for i := 0; i < 60; i++ {
		ang := -math.Pi/2 + float64(i)*(2*math.Pi/60.0)
		isHour := i%5 == 0
		isCardinal := i%15 == 0
		tLen := minorLen
		tW := minorW
		tCol := minorTickCol
		if isHour {
			tLen = majorLen
			tW = majorW
			tCol = majorTickCol
			if isCardinal {
				tW *= 1.15
			}
		}
		cosA, sinA := float32(math.Cos(ang)), float32(math.Sin(ang))
		p := (&ui.Path{}).Cap(ui.RoundCap).
			MoveTo(cx+cosA*(tickOuter-tLen), cy+sinA*(tickOuter-tLen)).
			LineTo(cx+cosA*tickOuter, cy+sinA*tickOuter)
		pt.StrokePath(p, tW, tCol)
	}

	// Resolve clock time.
	hours, mins, secs := 10.0, 9.0, 30.0
	if cfg.hasClockTime {
		hours = cfg.hours
		mins = cfg.minutes
		secs = cfg.seconds
	} else if cfg.liveClock {
		now := pt.Now()
		hours = float64(now.Hour() % 12)
		mins = float64(now.Minute())
		secs = float64(now.Second()) + float64(now.Nanosecond())/1e9
		if !reduceMotion {
			if cfg.showSeconds {
				pt.AnimationFrameRate(12)
			} else {
				pt.RepaintAfter(time.Second)
			}
		}
	}

	hourAng := -math.Pi/2 + (math.Mod(hours, 12.0)+mins/60.0)*(2*math.Pi/12.0)
	minAng := -math.Pi/2 + (mins+secs/60.0)*(2*math.Pi/60.0)
	secAng := -math.Pi/2 + secs*(2*math.Pi/60.0)

	// Sculpted hour hand (thin stem + rounded Apple Watch capsule blade).
	hourLen := tickOuter * 0.54
	hourW := clampF(diameter*0.056, 2.8, 6.2)
	paintWatchHand(pt, cx, cy, hourAng, hourLen, hourW, handCol, innerHandCol)

	// Sculpted minute hand.
	minLen := tickOuter * 0.80
	minW := clampF(diameter*0.044, 2.2, 4.8)
	paintWatchHand(pt, cx, cy, minAng, minLen, minW, handCol, innerHandCol)

	// Optional sweep second hand with counterweight tail.
	if cfg.showSeconds {
		secLen := tickOuter * 0.88
		tailLen := tickOuter * 0.18
		secW := clampF(diameter*0.015, 1.1, 1.8)
		cosS, sinS := float32(math.Cos(secAng)), float32(math.Sin(secAng))
		p := (&ui.Path{}).Cap(ui.RoundCap).
			MoveTo(cx-cosS*tailLen, cy-sinS*tailLen).
			LineTo(cx+cosS*secLen, cy+sinS*secLen)
		pt.StrokePath(p, secW, accentCol)
	}

	// Center pivot cap with inner jewel.
	capR := clampF(diameter*0.044, 2.4, 5.0)
	pt.Fill(ui.Rect{X: cx - capR, Y: cy - capR, W: capR * 2, H: capR * 2}, accentCol, capR)
	jewelR := capR * 0.42
	pt.Fill(ui.Rect{X: cx - jewelR, Y: cy - jewelR, W: jewelR * 2, H: jewelR * 2}, innerHandCol, jewelR)
}

func paintWatchHand(pt *ui.Painter, cx, cy float32, ang float64, length, width float32, bodyCol, innerCol mygostyle.Color) {
	cosA, sinA := float32(math.Cos(ang)), float32(math.Sin(ang))
	stemEnd := length * 0.24
	// Stem from pivot.
	stem := (&ui.Path{}).Cap(ui.RoundCap).
		MoveTo(cx, cy).
		LineTo(cx+cosA*stemEnd, cy+sinA*stemEnd)
	pt.StrokePath(stem, max(1.4, width*0.42), bodyCol)
	// Capsule blade.
	blade := (&ui.Path{}).Cap(ui.RoundCap).
		MoveTo(cx+cosA*stemEnd, cy+sinA*stemEnd).
		LineTo(cx+cosA*length, cy+sinA*length)
	pt.StrokePath(blade, width, bodyCol)
	// Subtle hollow/lume inner slit on larger dials for Apple Watch realism.
	if width >= 3.6 {
		inStart := stemEnd + width*0.35
		inEnd := length - width*0.35
		if inEnd > inStart+1.5 {
			slit := (&ui.Path{}).Cap(ui.RoundCap).
				MoveTo(cx+cosA*inStart, cy+sinA*inStart).
				LineTo(cx+cosA*inEnd, cy+sinA*inEnd)
			pt.StrokePath(slit, width*0.34, innerCol.Alpha(0.72))
		}
	}
}

func paintCustomHands(pt *ui.Painter, cx, cy, rad, diameter float32, hands []ringHandSpec, defaultCol mygostyle.Color, dark bool) {
	for _, h := range hands {
		ang := (h.AngleDeg - 90.0) * math.Pi / 180.0
		length := rad * h.Length
		w := h.Width
		if w <= 0 {
			w = clampF(diameter*0.032, 1.8, 4.0)
		}
		col := defaultCol
		if h.HasColor {
			col = h.Color
		}
		p := (&ui.Path{}).Cap(ui.RoundCap).
			MoveTo(cx, cy).
			LineTo(cx+float32(math.Cos(ang))*length, cy+float32(math.Sin(ang))*length)
		pt.StrokePath(p, w, col)
	}
	pivR := clampF(diameter*0.036, 2, 4.2)
	pt.Fill(ui.Rect{X: cx - pivR, Y: cy - pivR, W: pivR * 2, H: pivR * 2}, defaultCol, pivR)
}

func paintRingMarker(pt *ui.Painter, cx, cy, rad, lw, diameter float32, curAngle, frac float64, cfg ringConfig, dark bool) {
	colorT := clamp01(frac)
	if len(cfg.colors) == 2 && cfg.gradientMode == "progress" {
		colorT = 1.0
	}
	baseCol := sampleRingColor(cfg.colors, colorT)
	if cfg.hasMarkerColor {
		baseCol = cfg.markerColor
	}

	cosA := float32(math.Cos(curAngle))
	sinA := float32(math.Sin(curAngle))

	switch cfg.marker {
	case "dot":
		dotR := clampF(lw*0.46, 2.8, 7.5)
		if cfg.markerSize > 0 {
			dotR = cfg.markerSize / 2
		}
		mx := cx + cosA*rad
		my := cy + sinA*rad
		haloW := clampF(dotR*0.42, 1.5, 3.0)
		// Surface cutout halo gives the iconic Apple Watch AQI gap around the dot.
		haloR := dotR + haloW
		pt.Fill(ui.Rect{X: mx - haloR, Y: my - haloR, W: haloR * 2, H: haloR * 2}, cfg.surfaceBG, haloR)
		dotCol := baseCol
		if !cfg.hasMarkerColor {
			if dark {
				dotCol = mygostyle.Hex("#FFFFFF")
			} else {
				dotCol = mygostyle.Hex("#181715")
			}
		}
		pt.Fill(ui.Rect{X: mx - dotR, Y: my - dotR, W: dotR * 2, H: dotR * 2}, dotCol, dotR)

	case "ball":
		ballR := clampF(lw*0.76, 4.2, 11.0)
		if cfg.markerSize > 0 {
			ballR = cfg.markerSize / 2
		}
		mx := cx + cosA*rad
		my := cy + sinA*rad
		// Soft ambient glow.
		glowR := ballR * 1.65
		pt.Fill(ui.Rect{X: mx - glowR, Y: my - glowR, W: glowR * 2, H: glowR * 2}, baseCol.Alpha(0.24), glowR)
		// Crisp surface cutout ring.
		cutR := ballR + clampF(ballR*0.28, 1.3, 2.5)
		pt.Fill(ui.Rect{X: mx - cutR, Y: my - cutR, W: cutR * 2, H: cutR * 2}, cfg.surfaceBG, cutR)
		// Main sphere body.
		pt.Fill(ui.Rect{X: mx - ballR, Y: my - ballR, W: ballR * 2, H: ballR * 2}, baseCol, ballR)
		// Subtle top-left specular sheen.
		specR := ballR * 0.34
		sx := mx - ballR*0.26
		sy := my - ballR*0.26
		pt.Fill(ui.Rect{X: sx - specR, Y: sy - specR, W: specR * 2, H: specR * 2}, mygostyle.Hex("#FFFFFF").Alpha(0.75), specR)

	case "triangle":
		triSize := clampF(diameter*0.092, 5.5, 13.0)
		if cfg.markerSize > 0 {
			triSize = cfg.markerSize
		}
		halfBase := triSize * 0.56
		var tipR, baseR float32
		switch cfg.markerPos {
		case "inner":
			// Inside the ring pointing outward toward the tick.
			tipR = rad - lw*0.56
			baseR = tipR - triSize
		case "center":
			// Straddling the centerline pointing inward.
			tipR = rad - triSize*0.35
			baseR = rad + triSize*0.65
		default: // "outer"
			// Outside the tick ring pointing inward toward center.
			tipR = rad + lw*0.58
			baseR = tipR + triSize
		}
		perpCos := float32(-math.Sin(curAngle))
		perpSin := float32(math.Cos(curAngle))

		tipX := cx + cosA*tipR
		tipY := cy + sinA*tipR
		bMidX := cx + cosA*baseR
		bMidY := cy + sinA*baseR
		b1X := bMidX + perpCos*halfBase
		b1Y := bMidY + perpSin*halfBase
		b2X := bMidX - perpCos*halfBase
		b2Y := bMidY - perpSin*halfBase

		tri := (&ui.Path{}).Join(ui.RoundJoin).
			MoveTo(tipX, tipY).
			LineTo(b1X, b1Y).
			LineTo(b2X, b2Y).
			Close()
		pt.StrokePath(tri, 1.8, cfg.surfaceBG)
		pt.FillPath(tri, baseCol)

	case "icon":
		if cfg.markerSVG == nil {
			return
		}
		icSize := clampF(diameter*0.175, 11, 24)
		if cfg.markerSize > 0 {
			icSize = cfg.markerSize
		}
		rPlace := rad
		switch cfg.markerPos {
		case "outer":
			rPlace = rad + lw*0.35
		case "inner":
			rPlace = rad - lw*0.35
		}
		mx := cx + cosA*rPlace
		my := cy + sinA*rPlace

		if cfg.hasMarkerBg {
			bgR := icSize * 0.62
			pt.Fill(ui.Rect{X: mx - bgR, Y: my - bgR, W: bgR * 2, H: bgR * 2}, cfg.markerBg, bgR)
		}

		icCol := baseCol
		if !cfg.hasMarkerColor {
			icCol = cfg.colors[0]
		}
		icRect := ui.Rect{X: mx - icSize/2, Y: my - icSize/2, W: icSize, H: icSize}

		if cfg.markerRotate {
			curDeg := curAngle * 180.0 / math.Pi
			rotDeg := curDeg + 180.0 + cfg.markerRotOffset
			if cfg.sweepAngleDeg < 0 {
				rotDeg = curDeg + cfg.markerRotOffset
			}
			m := ui.Rotation(float32(rotDeg)).Around(mx, my)
			pt.Transform(m, func() {
				pt.Icon(cfg.markerSVG, icRect, icCol)
			})
		} else {
			pt.Icon(cfg.markerSVG, icRect, icCol)
		}
	}
}

func paintRingMatrix(pt *ui.Painter, cx, cy, discR float32, frac float64, col mygostyle.Color) {
	pt.Fill(ui.Rect{X: cx - discR, Y: cy - discR, W: discR * 2, H: discR * 2}, mygostyle.Hex("#070A10"), discR)
	pt.StrokePath((&ui.Path{}).Circle(cx, cy, discR-0.5), 1, mygostyle.RGBA(255, 255, 255, 0.08))
	rings := 2
	dotsPerRing := 22
	band := clampF(discR*0.24, 6, 12)
	outerR := discR - 4.5
	dotR := clampF(band/float32(rings)*0.30, 1.3, 2.4)
	for i := 0; i < dotsPerRing; i++ {
		ang := -math.Pi/2 + (float64(i)/float64(dotsPerRing))*2*math.Pi
		lit := float64(i)/float64(dotsPerRing) < frac
		for rr := 0; rr < rings; rr++ {
			ringR := outerR - float32(rr)*(band/float32(rings)) - dotR
			px := cx + float32(math.Cos(ang))*ringR
			py := cy + float32(math.Sin(ang))*ringR
			if lit {
				paintLED(pt, px, py, dotR, col, 0.92, 0.35)
			} else {
				pt.Fill(ui.Rect{X: px - dotR*0.8, Y: py - dotR*0.8, W: dotR * 1.6, H: dotR * 1.6}, mygostyle.RGBA(255, 255, 255, 0.09), dotR*0.8)
			}
		}
	}
}

func shortestAngleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2*math.Pi)
	if d < 0 {
		d += 2 * math.Pi
	}
	return d - math.Pi
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
