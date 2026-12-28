package barui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"sync"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

// PreviewOptions configures headless PNG rendering of a .bar Snapshot.
type PreviewOptions struct {
	Dark                bool
	Vibrancy            bool
	Surface             string // "panel" (default), "card", or "detail"
	Spec                bar.Spec
	Width               int
	Height              int
	Scale               float32
	Material            string
	PanelOpacity        *float64
	BackgroundTint      string
	BlurRadius          *float64
	LoadingText         string
	IconLookup          func(name string) *ui.SVG
	ImageClient         *http.Client
	ImageCacheDir       string
	AuthImageClient     func(rawURL, credID string) (*http.Client, string, error)
	DefaultImageMaxSide int
	LoadRemoteImages    bool
}

// PreviewResult contains the PNG bytes and layout measurements from
// RenderPreview.
type PreviewResult struct {
	PNG            []byte   `json:"-"`
	Width          int      `json:"width"`
	Height         int      `json:"height"`
	MeasuredHeight int      `json:"measuredHeight"`
	PixelWidth     int      `json:"pixelWidth"`
	PixelHeight    int      `json:"pixelHeight"`
	Scale          float32  `json:"scale"`
	Texts          []string `json:"texts,omitempty"`
}

// VisualAudit summarizes structural, dark/light contrast, and sizing feedback
// for a rendered .bar Snapshot.
type VisualAudit struct {
	OK               bool     `json:"ok"`
	NodeCount        int      `json:"nodeCount"`
	MaxDepth         int      `json:"maxDepth"`
	ActionCount      int      `json:"actionCount"`
	TextCount        int      `json:"textCount"`
	HasVisualization bool     `json:"hasVisualization"`
	HasInteractive   bool     `json:"hasInteractive"`
	Warnings         []string `json:"warnings,omitempty"`
}

// previewMu guards offscreen ui.Tester rendering. It is only ever acquired
// inside a mygo.RunOnMain closure, so a worker never holds it while waiting
// for the main thread and the main thread never deadlocks on it.
var previewMu sync.Mutex

var (
	previewRunnerMu   sync.RWMutex
	previewMainRunner func(func())
)

// SetPreviewMainRunner registers the live window's main-thread dispatcher (mygo.RunOnMain).
// Until registered (go test, sbmcp headless) or after window close, previews run inline.
func SetPreviewMainRunner(r func(func())) {
	previewRunnerMu.Lock()
	previewMainRunner = r
	previewRunnerMu.Unlock()
}

// RunPreviewTester runs fn with previewMu held on the main UI thread when a live
// window has registered a main runner, serializing offscreen ui.Tester frames
// against the live window and other preview renders. mygo's ui.Tester shares
// package-global context stack state with the live window, so running Tester on
// a background goroutine corrupts the window's context stack. Headless callers
// without a registered runner run inline and previewMu still serializes them.
func RunPreviewTester(fn func()) {
	previewRunnerMu.RLock()
	r := previewMainRunner
	previewRunnerMu.RUnlock()
	run := func() {
		previewMu.Lock()
		defer previewMu.Unlock()
		fn()
	}
	if r == nil {
		run()
		return
	}
	r(run)
}

// MeasurePanelHeight lays out snap offscreen at opts.Width (or the panel's
// preferredWidth / default 300px) and returns the clamped content height in
// DIPs so dynamic-height panels can create their vibrancy window directly at
// the measured height instead of opening at height=0 -> 512 default -> resize.
func MeasurePanelHeight(snap bar.Snapshot, th Theme, opts RenderOptions) int {
	if snap.Panel == nil {
		return 0
	}
	size := PanelSizing(snap)
	if !size.DynamicHeight {
		return int(math.Ceil(float64(size.InitialHeight(DefaultPanelHeight))))
	}

	width := opts.Width
	if width <= 0 {
		width = size.Width
	}
	if width <= 0 {
		width = 300
	}
	measureH := float32(960)
	if size.MaxHeight > measureH {
		measureH = size.MaxHeight + 64
	}

	measured := 0
	RunPreviewTester(func() {
		measureOpts := opts
		measureOpts.Width = width
		measureOpts.Offline = true
		measureOpts.ImageClient = nil
		measureOpts.OnAction = nil
		measureOpts.OnActionArg = nil
		measureOpts.ScrollState = nil
		measureOpts.ChartState = nil
		measureOpts.FieldFocus = nil
		measureOpts.OnPanelHeight = func(h int) {
			measured = h
		}

		tt := ui.NewTester(func() {
			ui.Current().DisableAnimations()
			size.Render(snap, th, measureOpts)
		}, width, measureH)
		tt.SetDark(th.Dark)
		tt.SetVibrancy(th.Vibrancy)
		tt.Frame()
		tt.Frame()
	})
	return measured
}

// RenderPreview renders snap offscreen via ui.NewTester and returns a cleanly
// framed PNG suitable for visual inspection by MCP clients or tests.
func RenderPreview(snap bar.Snapshot, opts PreviewOptions) (PreviewResult, error) {
	if opts.Surface == "detail" {
		return renderDetailPreviewLocked(snap, opts)
	}

	size := PanelSizing(snap)
	panelW := opts.Width
	if panelW <= 0 {
		panelW = int(size.Width)
	}
	if panelW <= 0 {
		panelW = 300
	}
	if panelW < 220 {
		panelW = 220
	} else if panelW > 640 {
		panelW = 640
	}

	const pad = 16
	explicitH := opts.Height
	if explicitH > 0 {
		explicitH = min(960, max(120, explicitH))
	} else if !size.DynamicHeight {
		explicitH = min(960, int(math.Ceil(float64(size.CardHeight()))))
	}
	canvasW := panelW + pad*2
	canvasH := 920
	if size.DynamicHeight {
		canvasH = 960 + pad*2
	}
	if explicitH > 0 {
		canvasH = explicitH + pad*2
	}

	scale := opts.Scale
	if scale <= 0 {
		scale = 2
	} else if scale > 3 {
		scale = 3
	}

	th := ThemeFor(opts.Dark, opts.Vibrancy)
	renderOpts := RenderOptions{
		Width:               float32(panelW),
		Material:            opts.Material,
		PanelOpacity:        opts.PanelOpacity,
		BackgroundTint:      opts.BackgroundTint,
		BlurRadius:          opts.BlurRadius,
		LoadingText:         opts.LoadingText,
		IconLookup:          opts.IconLookup,
		ImageClient:         opts.ImageClient,
		ImageCacheDir:       opts.ImageCacheDir,
		AuthImageClient:     opts.AuthImageClient,
		DefaultImageMaxSide: opts.DefaultImageMaxSide,
		DisableLiveMedia:    true,
		Offline:             !opts.LoadRemoteImages && opts.ImageClient == nil && opts.AuthImageClient == nil,
	}
	if (opts.LoadRemoteImages || opts.ImageClient != nil || opts.AuthImageClient != nil) && snap.Panel != nil {
		ctx, cancel := context.WithTimeout(context.Background(), barImageTimeout)
		PreloadImagesWithOptions(ctx, snap.Panel, renderOpts)
		cancel()
	}
	stageBG := s.Hex("#EAEFF6")
	if opts.Dark {
		stageBG = s.Hex("#0B0E14")
	}

	var out PreviewResult
	var outErr error
	RunPreviewTester(func() {
		out, outErr = func() (PreviewResult, error) {
			var panelSize ui.Reader[ui.Size]
			view := func() {
				ui.Current().DisableAnimations()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(stageBG), s.Padding(pad), s.Align(s.Center)).Children(func() {
					card := size.Render(snap, th, renderOpts)
					if size.DynamicHeight {
						panelSize = card.Size()
					}
				})
			}

			tt := ui.NewTester(view, float32(canvasW), float32(canvasH))
			tt.SetDark(opts.Dark)
			tt.SetScale(scale)
			tt.Frame()
			tt.Frame()
			if panelSize != nil && explicitH <= 0 {
				explicitH = min(960, max(1, int(math.Ceil(float64(panelSize.Peek().Height)))))
				canvasH = explicitH + pad*2
				tt.Resize(float32(canvasW), float32(canvasH))
				tt.Frame()
			}

			img := tt.Image()
			if img == nil {
				return PreviewResult{}, fmt.Errorf("failed to render preview image")
			}

			cropped := img
			measuredLogicalH := explicitH
			if explicitH <= 0 {
				cropped, measuredLogicalH = cropStageImage(img, pad, scale)
			}
			b := cropped.Bounds()
			var buf bytes.Buffer
			if err := png.Encode(&buf, cropped); err != nil {
				return PreviewResult{}, err
			}

			logicalH := canvasH
			if explicitH <= 0 {
				logicalH = measuredLogicalH + pad*2
			}
			return PreviewResult{
				PNG:            buf.Bytes(),
				Width:          panelW,
				Height:         logicalH,
				MeasuredHeight: measuredLogicalH,
				PixelWidth:     b.Dx(),
				PixelHeight:    b.Dy(),
				Scale:          scale,
				Texts:          tt.Texts(),
			}, nil
		}()
	})
	return out, outErr
}

func renderDetailPreviewLocked(snap bar.Snapshot, opts PreviewOptions) (PreviewResult, error) {
	ds := DetailSizing(snap, opts.Spec)
	width := opts.Width
	if width <= 0 {
		width = int(math.Ceil(float64(ds.Width)))
	}
	if width < 320 {
		width = 320
	} else if width > 1440 {
		width = 1440
	}
	height := opts.Height
	if height <= 0 {
		height = int(math.Ceil(float64(ds.Height)))
	}
	if height < 240 {
		height = 240
	} else if height > 1080 {
		height = 1080
	}
	scale := opts.Scale
	if scale <= 0 {
		scale = 2
	} else if scale > 3 {
		scale = 3
	}
	th := ThemeFor(opts.Dark, false)
	canvasBG := DetailCanvasBG(opts.Dark)
	defaultMaxSide := opts.DefaultImageMaxSide
	if defaultMaxSide <= 0 {
		defaultMaxSide = DefaultDetailImageSide
	}
	renderOpts := RenderOptions{
		Width:               float32(width),
		IconLookup:          opts.IconLookup,
		ImageClient:         opts.ImageClient,
		ImageCacheDir:       opts.ImageCacheDir,
		AuthImageClient:     opts.AuthImageClient,
		DefaultImageMaxSide: defaultMaxSide,
		DisableLiveMedia:    true,
		Offline:             !opts.LoadRemoteImages && opts.ImageClient == nil && opts.AuthImageClient == nil,
	}
	target := snap.Detail
	if target == nil {
		if snap.Panel != nil {
			target = snap.Panel
		} else {
			target = snap.Card
		}
	}
	if (opts.LoadRemoteImages || opts.ImageClient != nil || opts.AuthImageClient != nil) && target != nil {
		ctx, cancel := context.WithTimeout(context.Background(), barImageTimeout)
		PreloadImagesWithOptions(ctx, target, renderOpts)
		cancel()
	}

	view := func() {
		ui.Current().DisableAnimations()
		ui.Themed(barUITheme(th)).Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(canvasBG),
		).Children(func() {
			if target == nil {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("No detail view").Style(s.FontSize(13), s.TextColor(th.TextMuted))
				})
				return
			}
			if snap.Detail != nil {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					if snap.DetailChrome.HasTop() {
						barBG := th.Surface
						if th.Dark {
							barBG = s.Hex("#1E1F24")
						} else {
							barBG = s.Hex("#FAFAF8")
						}
						ui.Row().Style(
							s.Width(s.Fill),
							s.Height(42),
							s.Padding(0, 16),
							s.Align(s.Center),
							s.Gap(10),
							s.Background(barBG),
							s.BorderWidth(0, 0, 1, 0),
							s.BorderColor(th.Border),
							s.NoShrink(true),
						).Children(func() {
							title := opts.Spec.Title
							if title == "" {
								title = opts.Spec.ID
							}
							if title != "" {
								ui.Text(title).Style(s.FontSize(13), s.FontWeight(650), s.TextColor(th.Text), s.NoWrap(true))
							}
							ui.Spacer()
							if snap.DetailChrome.TopCapsule != nil {
								RenderDetailCapsule(snap.DetailChrome.TopCapsule, th, renderOpts, "preview-top")
							}
							ui.Spacer()
							if len(snap.DetailChrome.TopActions) > 0 {
								ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
									RenderDetailChromeActions(snap.DetailChrome.TopActions, th, renderOpts, "preview-top")
								})
							}
						})
					}
					ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Shrink(1), s.MinHeight(0)).Children(func() {
						switch ds.Layout {
						case "split", "full":
							RenderNode(snap.Detail, th, renderOpts)
						default:
							maxW := ds.MaxWidth
							if maxW <= 0 {
								maxW = DefaultDetailMaxWidth
							}
							ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(DetailCanvasPadding)).Children(func() {
									ui.Column().Style(s.Width(s.Fill), s.MaxWidth(maxW)).Children(func() {
										RenderNode(snap.Detail, th, renderOpts)
									})
								})
							})
						}
						if c := snap.DetailChrome; c != nil && c.Floating != nil {
							usable := float32(height)
							if c.HasTop() {
								usable -= 42
							}
							RenderDetailFloating(c.Floating, th, renderOpts, float32(width), usable, c.HasBottom())
						}
						if snap.DetailChrome.HasBottom() {
							RenderDetailBottomDock(snap.DetailChrome, th, renderOpts, "preview-dock")
						}
					})
				})
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20), s.Gap(10)).Children(func() {
				ui.Text("Panel fallback preview").Style(s.FontSize(12), s.TextColor(th.TextMuted))
				RenderPanel(snap, th, RenderOptions{
					Width:               360,
					IconLookup:          opts.IconLookup,
					ImageClient:         opts.ImageClient,
					ImageCacheDir:       opts.ImageCacheDir,
					AuthImageClient:     opts.AuthImageClient,
					DefaultImageMaxSide: defaultMaxSide,
					DisableLiveMedia:    true,
					Offline:             renderOpts.Offline,
				})
			})
		})
	}

	var out PreviewResult
	var outErr error
	RunPreviewTester(func() {
		tt := ui.NewTester(view, float32(width), float32(height))
		tt.SetDark(opts.Dark)
		tt.SetScale(scale)
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		if img == nil {
			outErr = fmt.Errorf("failed to render detail preview image")
			return
		}
		b := img.Bounds()
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			outErr = err
			return
		}
		out = PreviewResult{
			PNG:            buf.Bytes(),
			Width:          width,
			Height:         height,
			MeasuredHeight: height,
			PixelWidth:     b.Dx(),
			PixelHeight:    b.Dy(),
			Scale:          scale,
			Texts:          tt.Texts(),
		}
	})
	return out, outErr
}

func cropStageImage(img *image.RGBA, pad int, scale float32) (*image.RGBA, int) {
	b := img.Bounds()
	bg := img.RGBAAt(b.Min.X, b.Min.Y)
	diff := func(a, c uint8) int {
		if a > c {
			return int(a - c)
		}
		return int(c - a)
	}
	lastY := b.Min.Y
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		found := false
		for x := b.Min.X; x < b.Max.X; x++ {
			px := img.RGBAAt(x, y)
			if diff(px.R, bg.R) > 3 || diff(px.G, bg.G) > 3 || diff(px.B, bg.B) > 3 {
				found = true
				break
			}
		}
		if found {
			lastY = y
			break
		}
	}
	padPx := int(float32(pad) * scale)
	bottomY := lastY + padPx + 2
	minH := padPx*2 + int(60*scale)
	if bottomY < b.Min.Y+minH {
		bottomY = b.Min.Y + minH
	}
	if bottomY > b.Max.Y {
		bottomY = b.Max.Y
	}
	sub, ok := img.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, bottomY)).(*image.RGBA)
	if !ok {
		return img, int(float32(b.Dy())/scale) - pad*2
	}
	panelPx := (lastY - b.Min.Y + 1) - padPx
	if panelPx < 0 {
		panelPx = 0
	}
	measuredDIP := int(float32(panelPx) / scale)
	return sub, measuredDIP
}

// AuditSnapshot inspects a rendered Snapshot and Spec for visual layout,
// accessibility, and Light/Dark theme pitfalls.
func AuditSnapshot(snap bar.Snapshot, spec bar.Spec) VisualAudit {
	var a VisualAudit
	if snap.Error != "" {
		a.Warnings = append(a.Warnings, fmt.Sprintf("runtime error present: %s", snap.Error))
	}
	if snap.Tray != nil && utf8.RuneCountInString(snap.Tray.Title) > 12 {
		a.Warnings = append(a.Warnings, fmt.Sprintf("tray.title %q (%d chars) exceeds 12 chars and will truncate in macOS menu bar", snap.Tray.Title, utf8.RuneCountInString(snap.Tray.Title)))
	}
	if snap.Tray != nil && snap.Tray.Icon != "" {
		if kind, err := ValidateTrayIcon(snap.Tray.Icon, nil); err != nil {
			a.Warnings = append(a.Warnings, fmt.Sprintf("tray.icon (%s) is invalid: %v", kind, err))
		}
	}
	if snap.Panel == nil {
		a.Warnings = append(a.Warnings, "panel is empty; component has no floating popover UI")
		a.OK = len(a.Warnings) == 0
		return a
	}

	if _, ok := PropFloat(snap.Panel.Props, "preferredWidth"); !ok {
		a.Warnings = append(a.Warnings, "root panel omits preferredWidth (defaults to 300px; set preferredWidth explicitly for predictable framing)")
	}

	hardcodedWarned := false
	tinyFontWarned := false
	borderedCards := 0
	actionsSeen := map[string]bool{}
	var walk func(n *bar.Node, depth int, inheritedRaw bool)
	walk = func(n *bar.Node, depth int, inheritedRaw bool) {
		if n == nil {
			return
		}
		a.NodeCount++
		if depth > a.MaxDepth {
			a.MaxDepth = depth
		}
		for _, id := range []string{n.OnClickID, n.OnChangeID, n.OnSubmitID, n.OnSortID, n.OnSeriesChangeID} {
			if id != "" && !actionsSeen[id] {
				actionsSeen[id] = true
				a.ActionCount++
			}
		}
		switch n.Type {
		case "Text":
			a.TextCount++
			if fs, ok := PropFloat(n.Props, "fontSize"); ok && fs > 0 && fs < 10 && !tinyFontWarned {
				tinyFontWarned = true
				a.Warnings = append(a.Warnings, fmt.Sprintf("fontSize %.1f on Text %q is below 10px readability floor", fs, n.Text))
			}
		case "Ring", "Progress", "PixelGrid":
			a.HasVisualization = true
		case "Chart":
			a.HasVisualization = true
			if n.OnChangeID != "" || n.OnSeriesChangeID != "" || propBool(n.Props, "interactive", false) {
				a.HasInteractive = true
			}
		case "Table":
			a.HasVisualization = true
			a.HasInteractive = a.HasInteractive || n.OnSortID != "" || n.OnChangeID != ""
		case "Button", "Segmented", "Switch", "ListRow", "Input", "TextArea", "NumberInput", "Select", "Checkbox", "Slider", "RadioGroup", "Stepper":
			a.HasInteractive = true
		}

		if bg, ok := PropString(n.Props, "background"); ok && (bg == "surfaceCard" || bg == "card") {
			if bw, okB := PropFloatSlice(n.Props, "borderWidth"); okB {
				hasBorder := false
				for _, v := range bw {
					if v > 0 {
						hasBorder = true
						break
					}
				}
				if hasBorder {
					borderedCards++
				}
			}
		}

		isRaw := inheritedRaw || propBool(n.Props, "rawColor", false)
		if v, ok := n.Props["adaptColors"].(bool); ok && !v {
			isRaw = true
		}
		if !isRaw {
			for _, key := range []string{"background", "textColor", "color", "borderColor", "valueColor", "iconBg"} {
				if raw, ok := PropString(n.Props, key); ok {
					if colortheme.IsHardcodedAdaptiveHazard(raw) && !hardcodedWarned {
						hardcodedWarned = true
						a.Warnings = append(a.Warnings, fmt.Sprintf("hardcoded %q color %q breaks Light/Dark adaptation; prefer semantic tokens (surfaceCard, text, textMuted, accent)", key, raw))
					}
				}
			}
		}
		for _, ch := range n.Children {
			walk(ch, depth+1, isRaw)
		}
	}
	walk(snap.Panel, 1, false)

	if snap.Tray != nil {
		for _, m := range snap.Tray.Menu {
			if m.ActionID != "" && !actionsSeen[m.ActionID] {
				actionsSeen[m.ActionID] = true
				a.ActionCount++
			}
		}
	}
	if a.MaxDepth > 12 {
		a.Warnings = append(a.Warnings, fmt.Sprintf("deep VDOM nesting (depth %d); consider extracting $ui.card / ListRow / $ui.statGrid", a.MaxDepth))
	}
	if borderedCards > 4 {
		a.Warnings = append(a.Warnings, fmt.Sprintf("panel contains %d bordered surfaceCard containers; prefer frameless spacing and $ui.divider() for native translucency", borderedCards))
	}
	_ = spec
	a.OK = len(a.Warnings) == 0
	return a
}
