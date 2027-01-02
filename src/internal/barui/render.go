package barui

import (
	"fmt"
	"maps"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
	"scriptboard/src/internal/controlmodel"
	"scriptboard/src/internal/kubai"
)

// Theme carries resolved semantic palette tokens for rendering a .bar virtual
// DOM tree in Dark or Light mode, with or without desktop window vibrancy.
type Theme struct {
	Dark                 bool
	Vibrancy             bool
	Surface              mygostyle.Color
	SurfaceCard          mygostyle.Color
	SurfaceElevated      mygostyle.Color
	SurfaceSubtle        mygostyle.Color
	SurfaceHover         mygostyle.Color
	SurfacePressed       mygostyle.Color
	Text                 mygostyle.Color
	TextMuted            mygostyle.Color
	TextFaint            mygostyle.Color
	Accent               mygostyle.Color
	AccentSurface        mygostyle.Color
	Success              mygostyle.Color
	SuccessSurface       mygostyle.Color
	Warning              mygostyle.Color
	WarningSurface       mygostyle.Color
	Danger               mygostyle.Color
	DangerSurface        mygostyle.Color
	Purple               mygostyle.Color
	PurpleSurface        mygostyle.Color
	Cyan                 mygostyle.Color
	CyanSurface          mygostyle.Color
	Border               mygostyle.Color
	BorderStrong         mygostyle.Color
	PastelPink           mygostyle.Color
	PastelPinkBorder     mygostyle.Color
	PastelPinkInk        mygostyle.Color
	PastelCream          mygostyle.Color
	PastelCreamBorder    mygostyle.Color
	PastelCreamInk       mygostyle.Color
	PastelMint           mygostyle.Color
	PastelMintBorder     mygostyle.Color
	PastelMintInk        mygostyle.Color
	PastelLavender       mygostyle.Color
	PastelLavenderBorder mygostyle.Color
	PastelLavenderInk    mygostyle.Color
	PastelSky            mygostyle.Color
	PastelSkyBorder      mygostyle.Color
	PastelSkyInk         mygostyle.Color
	PastelSand           mygostyle.Color
	PastelSandBorder     mygostyle.Color
	PastelSandInk        mygostyle.Color
}

// ThemeFor constructs the default light or dark Paper & Ink Theme.
// Surface values match ScriptBoard's card palette (#1C1C1F dark, #FFFFFF light).
func ThemeFor(dark, vibrancy bool) Theme {
	if dark {
		th := Theme{
			Dark:                 true,
			Vibrancy:             vibrancy,
			Surface:              mygostyle.Hex("#1C1C1F"),
			SurfaceCard:          mygostyle.RGBA(255, 255, 255, 0.055),
			SurfaceElevated:      mygostyle.RGBA(255, 255, 255, 0.10),
			SurfaceSubtle:        mygostyle.RGBA(255, 255, 255, 0.042),
			SurfaceHover:         mygostyle.Hex("#27272B"),
			SurfacePressed:       mygostyle.Hex("#323238"),
			Text:                 mygostyle.Hex("#F0EFEA"),
			TextMuted:            mygostyle.Hex("#9D9A93"),
			TextFaint:            mygostyle.Hex("#6E6B65"),
			Accent:               mygostyle.Hex("#3F76AD"),
			AccentSurface:        mygostyle.RGBA(63, 118, 173, 0.17),
			Success:              mygostyle.Hex("#4AA884"),
			SuccessSurface:       mygostyle.RGBA(74, 168, 132, 0.17),
			Warning:              mygostyle.Hex("#D99B43"),
			WarningSurface:       mygostyle.RGBA(217, 155, 67, 0.17),
			Danger:               mygostyle.Hex("#DC6B6B"),
			DangerSurface:        mygostyle.RGBA(220, 107, 107, 0.17),
			Purple:               mygostyle.Hex("#8B8EC4"),
			PurpleSurface:        mygostyle.RGBA(139, 142, 196, 0.17),
			Cyan:                 mygostyle.Hex("#5EA3AA"),
			CyanSurface:          mygostyle.RGBA(94, 163, 170, 0.17),
			Border:               mygostyle.RGBA(255, 255, 255, 0.085),
			BorderStrong:         mygostyle.RGBA(255, 255, 255, 0.16),
			PastelPink:           mygostyle.Hex("#2F1E25"),
			PastelPinkBorder:     mygostyle.Hex("#4A2E3A"),
			PastelPinkInk:        mygostyle.Hex("#F48FB1"),
			PastelCream:          mygostyle.Hex("#2E2718"),
			PastelCreamBorder:    mygostyle.Hex("#4A3E24"),
			PastelCreamInk:       mygostyle.Hex("#F5C443"),
			PastelMint:           mygostyle.Hex("#192C24"),
			PastelMintBorder:     mygostyle.Hex("#28473A"),
			PastelMintInk:        mygostyle.Hex("#4ADE80"),
			PastelLavender:       mygostyle.Hex("#241F33"),
			PastelLavenderBorder: mygostyle.Hex("#3B3254"),
			PastelLavenderInk:    mygostyle.Hex("#A78BFA"),
			PastelSky:            mygostyle.Hex("#192634"),
			PastelSkyBorder:      mygostyle.Hex("#294158"),
			PastelSkyInk:         mygostyle.Hex("#4DA8FF"),
			PastelSand:           mygostyle.Hex("#22242A"),
			PastelSandBorder:     mygostyle.Hex("#31343D"),
			PastelSandInk:        mygostyle.Hex("#94A3B8"),
		}
		if vibrancy {
			th.SurfaceCard = mygostyle.RGBA(255, 255, 255, 0.05)
			th.SurfaceSubtle = mygostyle.RGBA(255, 255, 255, 0.045)
			th.SurfaceHover = mygostyle.RGBA(255, 255, 255, 0.09)
			th.SurfacePressed = mygostyle.RGBA(255, 255, 255, 0.14)
			th.Border = mygostyle.RGBA(255, 255, 255, 0.10)
		}
		return th
	}
	th := Theme{
		Dark:                 false,
		Vibrancy:             vibrancy,
		Surface:              mygostyle.Hex("#FFFFFF"),
		SurfaceCard:          mygostyle.RGBA(28, 25, 23, 0.032),
		SurfaceElevated:      mygostyle.Hex("#FFFFFF"),
		SurfaceSubtle:        mygostyle.RGBA(28, 25, 23, 0.048),
		SurfaceHover:         mygostyle.Hex("#ECEAE4"),
		SurfacePressed:       mygostyle.Hex("#E0DDD5"),
		Text:                 mygostyle.Hex("#181715"),
		TextMuted:            mygostyle.Hex("#625F59"),
		TextFaint:            mygostyle.Hex("#8F8B82"),
		Accent:               mygostyle.Hex("#23537A"),
		AccentSurface:        mygostyle.RGBA(35, 83, 122, 0.11),
		Success:              mygostyle.Hex("#1F7A5A"),
		SuccessSurface:       mygostyle.RGBA(31, 122, 90, 0.12),
		Warning:              mygostyle.Hex("#B46914"),
		WarningSurface:       mygostyle.RGBA(180, 105, 20, 0.12),
		Danger:               mygostyle.Hex("#C53D3D"),
		DangerSurface:        mygostyle.RGBA(197, 61, 61, 0.11),
		Purple:               mygostyle.Hex("#5B5F97"),
		PurpleSurface:        mygostyle.RGBA(91, 95, 151, 0.11),
		Cyan:                 mygostyle.Hex("#3D7A80"),
		CyanSurface:          mygostyle.RGBA(61, 122, 128, 0.11),
		Border:               mygostyle.RGBA(28, 25, 23, 0.085),
		BorderStrong:         mygostyle.RGBA(28, 25, 23, 0.16),
		PastelPink:           mygostyle.Hex("#FDF0F4"),
		PastelPinkBorder:     mygostyle.Hex("#F8DCE5"),
		PastelPinkInk:        mygostyle.Hex("#EB7CA0"),
		PastelCream:          mygostyle.Hex("#FEF9E4"),
		PastelCreamBorder:    mygostyle.Hex("#F5E9B8"),
		PastelCreamInk:       mygostyle.Hex("#E6B422"),
		PastelMint:           mygostyle.Hex("#ECFAF2"),
		PastelMintBorder:     mygostyle.Hex("#CBEFD9"),
		PastelMintInk:        mygostyle.Hex("#34C37A"),
		PastelLavender:       mygostyle.Hex("#F3EEFF"),
		PastelLavenderBorder: mygostyle.Hex("#E1D6FC"),
		PastelLavenderInk:    mygostyle.Hex("#8E72EE"),
		PastelSky:            mygostyle.Hex("#EDF6FF"),
		PastelSkyBorder:      mygostyle.Hex("#CDE3FB"),
		PastelSkyInk:         mygostyle.Hex("#3B9BFF"),
		PastelSand:           mygostyle.Hex("#F7F7F5"),
		PastelSandBorder:     mygostyle.Hex("#E9E7E1"),
		PastelSandInk:        mygostyle.Hex("#8B9BB2"),
	}
	if vibrancy {
		th.SurfaceCard = mygostyle.RGBA(255, 255, 255, 0.56)
		th.SurfaceSubtle = mygostyle.RGBA(28, 25, 23, 0.04)
		th.SurfaceHover = mygostyle.RGBA(28, 25, 23, 0.07)
		th.SurfacePressed = mygostyle.RGBA(28, 25, 23, 0.12)
		th.Border = mygostyle.RGBA(28, 25, 23, 0.085)
	}
	return th
}

// Color resolves a semantic color token, #RGB/#RGBA/#RRGGBB/#RRGGBBAA hex,
// rgb()/rgba(), or CSS named color literal into a raw ui.Color.
func (th Theme) Color(name string, fallback mygostyle.Color) mygostyle.Color {
	s := strings.TrimSpace(name)
	if s == "" {
		return fallback
	}
	if col, ok := th.semanticColor(s); ok {
		return col
	}
	if col, ok := colortheme.Parse(s); ok {
		return col
	}
	return fallback
}

func (th Theme) semanticColor(s string) (mygostyle.Color, bool) {
	switch s {
	case "surface":
		return th.Surface, true
	case "surfaceCard", "card":
		return th.SurfaceCard, true
	case "surfaceElevated", "elevated":
		return th.SurfaceElevated, true
	case "surfaceSubtle", "subtle":
		return th.SurfaceSubtle, true
	case "surfaceHover":
		return th.SurfaceHover, true
	case "surfacePressed":
		return th.SurfacePressed, true
	case "text", "foreground":
		return th.Text, true
	case "textMuted", "muted", "secondary", "textSecondary":
		return th.TextMuted, true
	case "textFaint", "faint":
		return th.TextFaint, true
	case "accent", "primary":
		return th.Accent, true
	case "accentSurface":
		return th.AccentSurface, true
	case "success":
		return th.Success, true
	case "successSurface":
		return th.SuccessSurface, true
	case "warning", "warn":
		return th.Warning, true
	case "warningSurface":
		return th.WarningSurface, true
	case "danger", "error":
		return th.Danger, true
	case "dangerSurface":
		return th.DangerSurface, true
	case "purple":
		return th.Purple, true
	case "purpleSurface":
		return th.PurpleSurface, true
	case "cyan":
		return th.Cyan, true
	case "cyanSurface":
		return th.CyanSurface, true
	case "border", "divider", "borderSubtle":
		return th.Border, true
	case "borderStrong":
		return th.BorderStrong, true
	case "neutral":
		return th.TextMuted, true
	case "neutralSurface":
		return th.SurfaceSubtle, true
	case "pastelPink", "pastelRose":
		return th.PastelPink, true
	case "pastelPinkBorder", "pastelRoseBorder":
		return th.PastelPinkBorder, true
	case "pastelPinkInk", "pastelRoseInk":
		return th.PastelPinkInk, true
	case "pastelCream", "pastelAmber", "pastelYellow":
		return th.PastelCream, true
	case "pastelCreamBorder", "pastelAmberBorder", "pastelYellowBorder":
		return th.PastelCreamBorder, true
	case "pastelCreamInk", "pastelAmberInk", "pastelYellowInk":
		return th.PastelCreamInk, true
	case "pastelMint", "pastelGreen":
		return th.PastelMint, true
	case "pastelMintBorder", "pastelGreenBorder":
		return th.PastelMintBorder, true
	case "pastelMintInk", "pastelGreenInk":
		return th.PastelMintInk, true
	case "pastelLavender", "pastelPurple":
		return th.PastelLavender, true
	case "pastelLavenderBorder", "pastelPurpleBorder":
		return th.PastelLavenderBorder, true
	case "pastelLavenderInk", "pastelPurpleInk":
		return th.PastelLavenderInk, true
	case "pastelSky", "pastelBlue":
		return th.PastelSky, true
	case "pastelSkyBorder", "pastelBlueBorder":
		return th.PastelSkyBorder, true
	case "pastelSkyInk", "pastelBlueInk":
		return th.PastelSkyInk, true
	case "pastelSand", "pastelNeutral":
		return th.PastelSand, true
	case "pastelSandBorder", "pastelNeutralBorder":
		return th.PastelSandBorder, true
	case "pastelSandInk", "pastelNeutralInk":
		return th.PastelSandInk, true
	case "vividBlueFrom":
		if th.Dark {
			return mygostyle.Hex("#2373C2"), true
		}
		return mygostyle.Hex("#4CB3FF"), true
	case "vividBlueTo":
		if th.Dark {
			return mygostyle.Hex("#184F8D"), true
		}
		return mygostyle.Hex("#2B8CF6"), true
	case "vividBlueBorder":
		if th.Dark {
			return mygostyle.Hex("#3489DC"), true
		}
		return mygostyle.Hex("#3CA3FA"), true
	case "vividGreenFrom":
		if th.Dark {
			return mygostyle.Hex("#2C8E4B"), true
		}
		return mygostyle.Hex("#5CD058"), true
	case "vividGreenTo":
		if th.Dark {
			return mygostyle.Hex("#1D6636"), true
		}
		return mygostyle.Hex("#39B54A"), true
	case "vividGreenBorder":
		if th.Dark {
			return mygostyle.Hex("#3FA660"), true
		}
		return mygostyle.Hex("#4CC454"), true
	case "vividAmberFrom":
		if th.Dark {
			return mygostyle.Hex("#B8791F"), true
		}
		return mygostyle.Hex("#FFB84D"), true
	case "vividAmberTo":
		if th.Dark {
			return mygostyle.Hex("#8B5312"), true
		}
		return mygostyle.Hex("#F08A24"), true
	case "vividAmberBorder":
		if th.Dark {
			return mygostyle.Hex("#D49438"), true
		}
		return mygostyle.Hex("#F5A033"), true
	case "vividRoseFrom":
		if th.Dark {
			return mygostyle.Hex("#B34268"), true
		}
		return mygostyle.Hex("#FF7597"), true
	case "vividRoseTo":
		if th.Dark {
			return mygostyle.Hex("#872B4B"), true
		}
		return mygostyle.Hex("#E84B78"), true
	case "vividRoseBorder":
		if th.Dark {
			return mygostyle.Hex("#CC587F"), true
		}
		return mygostyle.Hex("#F26087"), true
	case "vividPurpleFrom":
		if th.Dark {
			return mygostyle.Hex("#644EB3"), true
		}
		return mygostyle.Hex("#9B82FF"), true
	case "vividPurpleTo":
		if th.Dark {
			return mygostyle.Hex("#463487"), true
		}
		return mygostyle.Hex("#7356E8"), true
	case "vividPurpleBorder":
		if th.Dark {
			return mygostyle.Hex("#7D66CC"), true
		}
		return mygostyle.Hex("#876BF2"), true
	case "transparent":
		return mygostyle.Color{}, true
	}
	return mygostyle.Color{}, false
}

// Palette returns the base colortheme.Palette corresponding to th.
func (th Theme) Palette() colortheme.Palette {
	surf := th.Surface
	if surf.A < 255 {
		surf = colortheme.CompositeOver(surf, colortheme.DefaultPalette(th.Dark).Surface)
	}
	return colortheme.Palette{
		Dark:       th.Dark,
		Surface:    surf,
		SurfaceAlt: th.SurfaceElevated,
		Text:       th.Text,
		TextMuted:  th.TextMuted,
		Border:     th.Border,
	}
}

// Resolve maps semantic tokens directly (respecting surface polarity overrides)
// and adapts literal CSS colors according to role and surface context unless
// rawColor is true.
func (th Theme) Resolve(name string, role colortheme.Role, pal colortheme.Palette, rawColor bool, fallback mygostyle.Color) mygostyle.Color {
	s := strings.TrimSpace(name)
	if s == "" {
		return fallback
	}
	if col, ok := th.semanticColor(s); ok {
		if pal.Dark != th.Dark {
			switch s {
			case "text", "foreground":
				return pal.Text
			case "textMuted", "muted", "secondary":
				return pal.TextMuted
			case "textFaint", "faint":
				return pal.TextMuted.Alpha(0.72)
			case "border", "divider":
				return pal.Border
			}
		}
		return col
	}
	col, ok := colortheme.Parse(s)
	if !ok {
		return fallback
	}
	if rawColor || col.A == 0 {
		return col
	}
	return colortheme.Adapt(col, role, pal)
}

func (th Theme) lookupTone(tone string) (fg, surface mygostyle.Color, ok bool) {
	switch strings.ToLower(strings.TrimSpace(tone)) {
	case "success":
		return th.Success, th.SuccessSurface, true
	case "warning":
		return th.Warning, th.WarningSurface, true
	case "danger", "error":
		return th.Danger, th.DangerSurface, true
	case "purple":
		return th.Purple, th.PurpleSurface, true
	case "cyan":
		return th.Cyan, th.CyanSurface, true
	case "neutral", "muted":
		return th.TextMuted, th.SurfaceSubtle, true
	case "accent", "primary":
		return th.Accent, th.AccentSurface, true
	default:
		return mygostyle.Color{}, mygostyle.Color{}, false
	}
}

func (th Theme) toneColors(tone string) (fg, surface mygostyle.Color) {
	if fg, surface, ok := th.lookupTone(tone); ok {
		return fg, surface
	}
	return th.Accent, th.AccentSurface
}

type renderState struct {
	pal          colortheme.Palette
	rawColor     bool
	scrollSeq    *int
	imgSeq       *int
	chartSeq     *int
	gallerySeq   *int
	popoverSeq   *int
	popoverClose func()
	floatingMenu bool
}

func (st renderState) withProps(props map[string]any) renderState {
	if propBool(props, "rawColor", false) {
		st.rawColor = true
	}
	if props != nil {
		if v, ok := props["adaptColors"].(bool); ok && !v {
			st.rawColor = true
		}
	}
	return st
}

func (st renderState) themeFor(th Theme) Theme {
	if st.pal.Dark != th.Dark {
		return ThemeFor(st.pal.Dark, th.Vibrancy)
	}
	return th
}

func barUITheme(th Theme) *ui.Theme {
	var out ui.Theme
	if th.Dark {
		out = *ui.DarkTheme()
	} else {
		out = *ui.LightTheme()
	}
	out.Dark = th.Dark
	out.Background = th.Surface
	out.Surface = th.SurfaceSubtle
	out.SurfaceHover = th.SurfaceHover
	out.SurfacePressed = th.SurfacePressed
	out.Border = th.Border
	out.Text = th.Text
	out.TextMuted = th.TextMuted
	out.Accent = th.Accent
	out.AccentHover = th.Accent.Mix(out.Text, 0.12)
	out.AccentPressed = th.Accent.Mix(out.Background, 0.14)
	out.AccentText = colortheme.OnColor(th.Accent)
	out.Danger = th.Danger
	out.Warning = th.Warning
	out.Success = th.Success
	return &out
}

// GalleryState persists a Gallery node's active slide index and lightbox open
// flag across component re-renders (e.g. background image loading updates).
type GalleryState struct {
	Index        *ui.Signal[int]
	LightboxOpen *ui.Signal[bool]
	LastPropSel  int
	HasPropSel   bool
	LastFirstSrc string
}

// NewGalleryState creates a GalleryState initialized to index 0, lightbox closed.
func NewGalleryState() *GalleryState {
	return &GalleryState{
		Index:        ui.NewSignal(0),
		LightboxOpen: ui.NewSignal(false),
	}
}

// RenderOptions configures RenderPanel and RenderNode.
type RenderOptions struct {
	Height              float32 // available viewport, zero for content-sized surfaces
	CardHeight          float32 // bounded summary budget, zero outside cards
	Width               float32
	OnPanelHeight       func(int)
	Frameless           bool
	SkipBackdrop        bool
	KeyPrefix           string
	Material            string
	PanelOpacity        *float64
	BackgroundTint      string
	BlurRadius          *float64
	LoadingText         string
	IconLookup          func(name string) *ui.SVG
	OnAction            func(actionID string)
	OnActionArg         func(actionID string, arg any)
	FieldFocus          *FieldFocus
	ScrollState         func(key string) *ui.ScrollState
	ChartState          func(key string) *ChartState
	GalleryState        func(key string) *GalleryState
	Lang                string
	ImageClient         *http.Client
	ImageCacheDir       string
	AuthImageClient     func(rawURL, credID string) (*http.Client, string, error)
	DefaultImageMaxSide int
	OnOpenURL           func(url string)
	SplitState          func(key string) *ui.Signal[float32]
	SplitMotion         mygostyle.Attr
	ViewState           func(key string) *ui.Signal[string]
	SelectionState      func(key string) *ui.Signal[string]
	PopoverState        func(key string) *ui.Signal[bool]
	DisableLiveMedia    bool
	Offline             bool
	// PageKey is the navigation page a nav-stack panel is showing. When set,
	// scroll states are scoped to it, so a sub page opens at the top and going
	// back restores the page's own offset instead of inheriting a sibling's.
	PageKey string
}

// pageScrollKey scopes a scroll key to the page currently on screen.
func (o RenderOptions) pageScrollKey(key string) string {
	if o.PageKey == "" {
		return key
	}
	return o.PageKey + ":" + key
}

// PanelPageKey reports the navigation page name a snapshot's panel is showing.
// It is empty for panels that do not use $ui.navStack.
func PanelPageKey(snap bar.Snapshot) string {
	return NodePageKey(snap.Panel)
}

// NodePageKey reports the navigation page name carried by n's root props.
func NodePageKey(n *bar.Node) string {
	if n == nil {
		return ""
	}
	if k, ok := PropString(n.Props, "pageKey"); ok {
		return strings.TrimSpace(k)
	}
	return ""
}

func (o RenderOptions) lookupIcon(name string) *ui.SVG {
	clean := strings.TrimSpace(strings.TrimPrefix(name, "lucide:"))
	clean = strings.ReplaceAll(clean, ".", "-")
	if clean == "" {
		return nil
	}
	if s := DefaultIcon(clean); s != nil {
		return s
	}
	if o.IconLookup != nil {
		return o.IconLookup(clean)
	}
	return nil
}

func (o RenderOptions) fireAction(actionID string) {
	if actionID == "" {
		return
	}
	if o.OnAction != nil {
		o.OnAction(actionID)
	} else if o.OnActionArg != nil {
		o.OnActionArg(actionID, nil)
	}
}

func (o RenderOptions) fireActionArg(actionID string, arg any) {
	if actionID == "" {
		return
	}
	if o.OnActionArg != nil {
		o.OnActionArg(actionID, arg)
	} else if o.OnAction != nil {
		o.OnAction(actionID)
	}
}

// RenderPanel renders snap.Panel (or snap.Error / loading placeholder) inside
// a rounded menubar panel card.
func RenderPanel(snap bar.Snapshot, th Theme, opts RenderOptions) ui.Element {
	return PanelSizing(snap).Render(snap, th, opts)
}

func (size PanelSize) Render(snap bar.Snapshot, th Theme, opts RenderOptions) ui.Element {
	width := opts.Width
	if width <= 0 {
		width = 300
	}
	if size.Width > 0 && opts.Width <= 0 {
		width = size.Width
	}
	opts.Width = width
	prefH := size.CardHeight()
	if opts.Height <= 0 {
		opts.Height = prefH
	}
	panel := size.Content(ResolveAdaptive(snap.Panel, width, opts.Height))
	dynamic := size.DynamicHeight
	backdrop := ResolvePanelBackdrop(snap, th, opts)
	cardAttrs := []mygostyle.Attr{
		mygostyle.Width(width),
		mygostyle.Radius(14),
		mygostyle.BorderWidth(1),
		mygostyle.BorderColor(backdrop.Border),
		mygostyle.Overflow(mygostyle.Clip),
	}
	border := float32(2)
	if opts.Frameless {
		border = 0
		cardAttrs = []mygostyle.Attr{mygostyle.Width(width), mygostyle.Overflow(mygostyle.Clip)}
	}
	if dynamic && opts.OnPanelHeight != nil {
		cardAttrs = append(cardAttrs, mygostyle.Height(mygostyle.Fill))
	} else if dynamic {
		cardAttrs = append(cardAttrs, mygostyle.MinHeight(size.MinHeight))
		if size.MaxHeight > 0 {
			cardAttrs = append(cardAttrs, mygostyle.MaxHeight(size.MaxHeight))
		}
	} else if prefH > 0 {
		cardAttrs = append(cardAttrs, mygostyle.Height(prefH))
	}
	cardEl := ui.Themed(barUITheme(th)).Style(cardAttrs...)
	if !opts.SkipBackdrop {
		cardEl = backdrop.Apply(cardEl)
	}
	st := renderState{pal: th.Palette(), scrollSeq: new(int), imgSeq: new(int), chartSeq: new(int), gallerySeq: new(int), popoverSeq: new(int)}
	return cardEl.Children(func() {
		scroll := func() {
			sv := ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill))
			if dynamic {
				sv.Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinHeight(0))
			} else {
				sv.Style(mygostyle.Height(mygostyle.Fill))
			}
			if opts.ScrollState != nil {
				if ss := opts.ScrollState(opts.pageScrollKey("panel")); ss != nil {
					sv = sv.TrackScroll(ss)
				}
			}
			sv.Children(func() {
				if dynamic {
					content := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true))
					if opts.OnPanelHeight != nil {
						measured := content.Size()
						ui.Effect(func() {
							if box := measured.Get(); box.Width > 0 {
								opts.OnPanelHeight(max(1, int(math.Ceil(float64(size.ClampHeight(box.Height+border))))))
							}
						})
					}
					content.Children(func() { renderNodeWith(panel, th, opts, st) })
					return
				}
				renderNodeWith(panel, th, opts, st)
			})
		}
		if snap.Panel != nil {
			if dynamic || prefH > 0 && (size.Stable || size.Bounded()) && size.NeedsOuterScroll(panel) {
				scroll()
			} else {
				renderNodeWith(panel, th, opts, st)
			}
		} else if snap.Error != "" {
			ui.Column().Style(mygostyle.Padding(16), mygostyle.Gap(8)).Children(func() {
				ui.Text(snap.Error).Style(mygostyle.FontSize(12), mygostyle.TextColor(th.Danger))
			})
		} else {
			loading := opts.LoadingText
			if loading == "" {
				loading = "Loading..."
			}
			ui.Column().Style(mygostyle.Padding(16), mygostyle.Gap(8)).Children(func() {
				ui.Text(loading).Style(mygostyle.FontSize(12), mygostyle.TextColor(th.TextMuted))
			})
		}
	})
}

// RenderNode renders one bar.Node subtree.
func RenderNode(n *bar.Node, th Theme, opts RenderOptions) {
	c := ui.Current()
	if n == nil {
		return
	}
	st := renderState{pal: th.Palette(), scrollSeq: new(int), imgSeq: new(int), chartSeq: new(int), gallerySeq: new(int), popoverSeq: new(int)}
	if c != nil && c.Theme().Dark != th.Dark {
		ui.Themed(barUITheme(th)).Children(func() {
			renderNodeWith(n, th, opts, st)
		})
		return
	}
	renderNodeWith(n, th, opts, st)
}

func renderNodeWith(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	if n != nil && n.Type == "Adaptive" {
		n = ResolveAdaptive(n, resolveContainerWidth(opts), opts.Height)
	}
	if n == nil {
		return
	}
	props := n.Props
	st = st.withProps(props)

	switch n.Type {
	case "Summary":
		renderSummary(n, th, opts)
		return
	case "Spacer":
		ui.Spacer()
		return
	case "Divider":
		col := st.pal.Border
		if cs, ok := PropString(props, "color"); ok {
			col = th.Resolve(cs, colortheme.RoleBorder, st.pal, st.rawColor, col)
		}
		ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.Background(col))
		return
	case "Text":
		renderText(n, th, st)
		return
	case "Icon":
		renderIcon(n, th, opts, st)
		return
	case "Button":
		renderButton(n, th, opts, st)
		return
	case "Badge":
		renderBadge(n, th, st)
		return
	case "Progress":
		renderProgress(n, th, st)
		return
	case "Ring":
		renderRing(n, th, st)
		return
	case "StatusDot":
		renderStatusDot(n, th, st)
		return
	case "Segmented":
		renderSegmented(n, th, opts, st)
		return
	case "Switch":
		renderSwitch(n, th, opts, st)
		return
	case "ListRow":
		renderListRow(n, th, opts, st)
		return
	case "Image":
		renderImage(n, th, opts, st)
		return
	case "Input", "TextArea", "NumberInput", "Select", "Checkbox", "Slider":
		renderField(n, th, opts, st)
		return
	case "RadioGroup":
		renderRadioGroup(n, th, opts, st)
		return
	case "Stepper":
		renderStepper(n, th, opts, st)
		return
	case "Table":
		renderTable(n, th, opts, st)
		return
	case "Chart":
		renderChart(n, th, opts, st)
		return
	case "WorldMap":
		renderWorldMap(n, th, opts, st)
		return
	case "QRCode":
		renderQRCode(n, th, opts, st)
		return
	case "StampCard":
		renderStampCard(n, th, opts, st)
		return
	case "PixelGrid":
		renderPixelGrid(n, th, opts, st)
		return
	case "Split":
		renderSplit(n, th, opts, st)
		return
	case "Markdown":
		renderMarkdown(n, th, opts, st)
		return
	case "RichText":
		renderRichText(n, th, opts, st)
		return
	case "Gallery":
		renderGallery(n, th, opts, st)
		return
	case "List":
		renderList(n, th, opts, st)
		return
	case "CollectionView":
		renderCollectionView(n, th, opts, st)
		return
	case "CardGrid":
		renderCardGrid(n, th, opts, st)
		return
	case "CategoryRail":
		renderCategoryRail(n, th, opts, st)
		return
	case "CardRail":
		renderCardRail(n, th, opts, st)
		return
	case "KeyValue":
		renderKeyValue(n, th, opts, st)
		return
	case "EmptyState":
		renderEmptyState(n, th, opts, st)
		return
	case "Skeleton":
		renderSkeleton(n, th, opts, st)
		return
	case "Video":
		renderVideo(n, th, opts, st)
		return
	case "Avatar":
		renderAvatar(n, th, opts, st)
		return
	case "Popover":
		renderPopover(n, th, opts, st)
		return
	case "Menu":
		renderMenu(n, th, opts, st)
		return
	case "Pagination":
		renderPagination(n, th, opts, st)
		return
	}

	var el ui.Element
	var scrollSS *ui.ScrollState
	switch n.Type {
	case "Row":
		el = ui.Row()
	case "Scroll":
		el = ui.ScrollView()
		if opts.ScrollState != nil {
			key := ""
			if k, ok := PropString(props, "key"); ok && strings.TrimSpace(k) != "" {
				key = strings.TrimSpace(k)
			} else if k, ok := PropString(props, "id"); ok && strings.TrimSpace(k) != "" {
				key = strings.TrimSpace(k)
			} else {
				seq := 0
				if st.scrollSeq != nil {
					*st.scrollSeq++
					seq = *st.scrollSeq
				}
				key = fmt.Sprintf("scroll:%d", seq)
			}
			scrollSS = opts.ScrollState(opts.pageScrollKey(key))
		}
		if scrollSS == nil && (n.OnReachEndID != "" || n.OnStickyChangeID != "" || propBool(props, "bounce", false)) {
			scrollSS = ui.NewScrollState()
		}
		if scrollSS != nil {
			el = el.TrackScroll(scrollSS)
		}
		if n.OnReachEndID != "" && scrollSS != nil {
			threshold := float32(120)
			if t, ok := PropFloat(props, "reachEndThreshold"); ok && t >= 0 {
				threshold = clampF(t, 0, 600)
			} else if t, ok := PropFloat(props, "endReachedThreshold"); ok && t >= 0 {
				threshold = clampF(t, 0, 600)
			}
			reachID := n.OnReachEndID
			ss := scrollSS
			// A rebuilt view inherits the last frame's scroll position. Only a
			// transition into the end zone or new content should request more.
			initial := true
			ui.Watch(func() float32 {
				maxY := ss.MaxY()
				if maxY > 0 && ss.Y() >= maxY-threshold {
					return maxY
				}
				return 0
			}, func(end, prev float32) {
				if !initial && end > prev {
					opts.fireAction(reachID)
				}
				initial = false
			})
		}
		if n.OnStickyChangeID != "" && scrollSS != nil {
			stickyAt, _ := PropFloat(props, "stickyThreshold")
			stickyID := n.OnStickyChangeID
			initial := true
			ui.Watch(func() bool { return scrollSS.Y() > max(0, stickyAt) }, func(passed, _ bool) {
				if !initial {
					opts.fireActionArg(stickyID, passed)
				}
				initial = false
			})
		}
	case "Box":
		el = ui.Box()
	default:
		el = ui.Column()
	}

	el, childPal := applyBoxProps(el, props, th, st, n.OnClickID != "")
	childState := st
	childState.pal = childPal

	for keySpec, aid := range n.Shortcuts {
		aid := aid
		if mod, key, ok := parseShortcutSpec(keySpec); ok {
			el = el.OverlayShortcut(mod, key, func() {
				opts.fireAction(aid)
			})
		}
	}

	if n.OnClickID != "" {
		el = el.Style(mygostyle.Cursor(mygostyle.CursorPointer))
	}

	wantBounce := n.Type == "Scroll" && propBool(props, "bounce", false) && scrollSS != nil
	if wantBounce {
		if c := ui.Current(); c != nil && c.Preferences().ReduceMotion {
			wantBounce = false
		}
	}

	var res ui.Element
	if wantBounce {
		bounceTarget := ui.NewSignal[float32](0)
		bounceAnim := ui.Spring(bounceTarget.Get, ui.Snappy.Spring)
		var cancelReset func()
		c := ui.Current()
		ss := scrollSS
		el = el.OnScroll(func(ev ui.ScrollEvent) bool {
			_, dy := ev.Distance()
			if dy == 0 {
				return false
			}
			y := ss.Y()
			maxY := ss.MaxY()
			atTop := dy < 0 && y <= 0.5
			atBottom := dy > 0 && (maxY <= 0.5 || y >= maxY-0.5)
			if atTop || atBottom {
				next := clampF(bounceTarget.Peek()-dy*0.18, -28, 28)
				bounceTarget.Set(next)
				if cancelReset != nil {
					cancelReset()
				}
				if c != nil {
					cancelReset = c.After(110*time.Millisecond, func() {
						bounceTarget.Set(0)
					})
				} else {
					bounceTarget.Set(0)
				}
			}
			return false
		})
		res = el.Children(func() {
			// The translated column now lays out the scroll view's children.
			innerProps := map[string]any{
				"gap": props["gap"], "alignItems": props["alignItems"],
				"wrap": props["wrap"],
			}
			if jv, ok := justifyProp(props); ok {
				innerProps["justify"] = jv
			}
			content, _ := applyBoxProps(ui.Column(), innerProps, th, childState, false)
			content.Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.NoShrink(true),
				mygostyle.Dynamic(func() mygostyle.Attr {
					return mygostyle.Translate(0, bounceAnim.Get())
				}),
			).Children(func() {
				for _, ch := range n.Children {
					renderNodeWith(ch, th, opts, childState)
				}
			})
		})
	} else {
		res = el.Children(func() {
			for _, ch := range n.Children {
				renderNodeWith(ch, th, opts, childState)
			}
		})
	}
	if n.OnClickID != "" {
		res.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

func renderText(n *bar.Node, th Theme, st renderState) {
	props := n.Props
	txt := n.Text
	if txt == "" && len(n.Children) > 0 {
		var parts []string
		for _, ch := range n.Children {
			if ch.Text != "" {
				parts = append(parts, ch.Text)
			}
		}
		txt = strings.Join(parts, "")
	}
	attrs := make([]mygostyle.Attr, 0, 8)
	fontSize := float32(13)
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		fontSize = fs
	}
	attrs = append(attrs, mygostyle.FontSize(fontSize))
	if lh, ok := PropFloat(props, "lineHeight"); ok && lh > 0 {
		mult := lh
		// Community widgets sometimes pass lineHeight in DIPs (>4) rather than a multiplier.
		if mult > 4 && fontSize > 0 {
			mult = lh / fontSize
		}
		if mult >= 0.8 && mult <= 4 {
			attrs = append(attrs, mygostyle.LineHeight(mult))
		}
	}
	if fw, ok := PropFloat(props, "fontWeight"); ok && fw > 0 {
		attrs = append(attrs, mygostyle.FontWeight(mygostyle.Weight(int(fw))))
	} else if fws, ok := PropString(props, "fontWeight"); ok {
		switch strings.ToLower(strings.TrimSpace(fws)) {
		case "light":
			attrs = append(attrs, mygostyle.FontWeight(300))
		case "normal", "regular":
			attrs = append(attrs, mygostyle.FontWeight(400))
		case "medium":
			attrs = append(attrs, mygostyle.FontWeight(500))
		case "semibold":
			attrs = append(attrs, mygostyle.FontWeight(600))
		case "bold":
			attrs = append(attrs, mygostyle.FontWeight(700))
		}
	}
	if ls, ok := PropFloat(props, "letterSpacing"); ok {
		attrs = append(attrs, mygostyle.LetterSpacing(ls))
	}
	ff, okFF := PropString(props, "font")
	if !okFF || ff == "" {
		ff, okFF = PropString(props, "fontFamily")
	}
	if okFF && ff != "" {
		switch strings.ToLower(strings.TrimSpace(ff)) {
		case "mono", "monospace":
			attrs = append(attrs, mygostyle.Font("monospace"))
		case "sans", "system":
		default:
			attrs = append(attrs, mygostyle.Font(ff))
		}
	}
	if feats := propStringSlice(props, "fontFeatures"); len(feats) > 0 {
		attrs = append(attrs, mygostyle.FontFeatures(strings.Join(feats, ",")))
	}
	col := st.pal.Text
	tc, okTC := PropString(props, "textColor")
	if !okTC || tc == "" {
		tc, okTC = PropString(props, "color")
	}
	if okTC && tc != "" {
		col = th.Resolve(tc, colortheme.RoleText, st.pal, st.rawColor, st.pal.Text)
	}
	attrs = append(attrs, mygostyle.TextColor(col))

	if op, ok := PropFloat(props, "opacity"); ok {
		attrs = append(attrs, mygostyle.Opacity(op))
	}
	if ts, ok := props["textShadow"].(map[string]any); ok {
		x, _ := PropFloat(ts, "x")
		y, _ := PropFloat(ts, "y")
		blur, okB := PropFloat(ts, "blur")
		if !okB {
			blur = 3
		}
		sc := mygostyle.RGBA(0, 0, 0, 0.45)
		if cs, ok := PropString(ts, "color"); ok {
			sc = th.Color(cs, sc)
		}
		attrs = append(attrs, ui.TextShadow(x, y, blur, sc))
	}
	ta, okTA := PropString(props, "textAlign")
	if !okTA || ta == "" {
		ta, okTA = PropString(props, "align")
	}
	if okTA && ta != "" {
		switch ta {
		case "center":
			attrs = append(attrs, mygostyle.TextAlign(mygostyle.Center))
		case "end", "right":
			attrs = append(attrs, mygostyle.TextAlign(mygostyle.End))
		case "start", "left":
			attrs = append(attrs, mygostyle.TextAlign(mygostyle.Start))
		}
	}
	if propBool(props, "singleLine", false) {
		attrs = append(attrs, mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
	} else if ml, ok := PropFloat(props, "maxLines"); ok && ml >= 1 {
		if int(ml) == 1 {
			attrs = append(attrs, mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
		} else {
			attrs = append(attrs, mygostyle.MaxLines(int(ml)), mygostyle.Ellipsis("…"))
		}
	} else if w, ok := props["wrap"].(bool); ok && !w {
		attrs = append(attrs, mygostyle.NoWrap(true))
	}
	if pad, ok := PropFloatSlice(props, "padding"); ok && len(pad) > 0 {
		attrs = append(attrs, mygostyle.Padding(pad[0], pad[1:]...))
	}
	el := ui.Text(txt).Style(attrs...)
	if ct := parseContentTransition(props["contentTransition"]); ct != nil {
		el = el.ContentTransition(*ct)
	}
	applySizeProps(el, props)
}

func renderIcon(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	svgStr, _ := PropString(props, "svg")
	svg := ParseSVG(svgStr)
	size := float32(16)
	if fs, ok := PropFloat(props, "fontSize"); ok && fs > 0 {
		size = fs
	} else if side, ok := PropFloat(props, "size"); ok && side > 0 {
		size = side
	} else if w, ok := PropFloat(props, "width"); ok && w > 0 {
		size = w
	}
	col := st.pal.Text
	if tc, ok := PropString(props, "textColor"); ok {
		col = th.Resolve(tc, colortheme.RoleText, st.pal, st.rawColor, st.pal.Text)
	} else if tone, ok := PropString(props, "color"); ok {
		col = th.Resolve(tone, colortheme.RoleAccent, st.pal, st.rawColor, st.pal.Text)
	}
	name, _ := PropString(props, "name")
	if svg == nil && strings.HasPrefix(name, "kubai:") {
		if side, ok := PropFloat(props, "size"); ok && side > 0 {
			size = side
		}
		if tone, ok := PropString(props, "color"); ok {
			col = th.Resolve(tone, colortheme.RoleAccent, st.pal, st.rawColor, col)
		}
		options := kubai.Options{Size: size, Color: col, Variant: asPropStr(props["variant"]), Animation: asPropStr(props["animation"]), Active: propBool(props, "active", false), Label: asPropStr(props["label"])}
		if element := kubai.View(name, options); element.Valid() {
			var kAttrs []mygostyle.Attr
			if op, ok := PropFloat(props, "opacity"); ok {
				kAttrs = append(kAttrs, mygostyle.Opacity(op))
			}
			if rot, ok := PropFloat(props, "rotate"); ok && rot != 0 {
				kAttrs = append(kAttrs, mygostyle.Rotate(rot))
			}
			if sc, ok := PropFloat(props, "scale"); ok && sc > 0 {
				kAttrs = append(kAttrs, mygostyle.Scale(sc))
			}
			if len(kAttrs) > 0 {
				element = element.Style(kAttrs...)
			}
			applySizeProps(element, props)
			return
		}
	}
	if svg == nil && name != "" {
		svg = opts.lookupIcon(name)
	}
	if svg == nil {
		return
	}
	attrs := []mygostyle.Attr{mygostyle.FontSize(size), mygostyle.TextColor(col)}
	if op, ok := PropFloat(props, "opacity"); ok {
		attrs = append(attrs, mygostyle.Opacity(op))
	}
	if sc, ok := PropFloat(props, "scale"); ok && sc > 0 {
		attrs = append(attrs, mygostyle.Scale(sc))
	}
	if kf, ok := props["keyframes"].(map[string]any); ok {
		durMs := float32(900)
		if d, ok := PropFloat(kf, "duration"); ok && d > 0 {
			durMs = d
		}
		rep := 1
		if r, ok := PropFloat(kf, "repeat"); ok {
			if r < 0 {
				rep = ui.RepeatForever
			} else {
				rep = int(r)
			}
		}
		deg := ui.Keyframes([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: time.Duration(durMs) * time.Millisecond, Value: 360},
		}, ui.KeyframeOptions{Repeat: rep})
		attrs = append(attrs, mygostyle.Rotate(deg.Get))
	} else if rot, ok := PropFloat(props, "rotate"); ok && rot != 0 {
		attrs = append(attrs, mygostyle.Rotate(rot))
	}
	el := ui.Icon(svg).Style(attrs...)
	if ct := parseContentTransition(props["contentTransition"]); ct != nil {
		el = el.ContentTransition(*ct)
	}
	applySizeProps(el, props)
}

func renderButton(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	lbl := n.Text
	if lbl == "" && len(n.Children) > 0 {
		lbl = n.Children[0].Text
	}
	variant, _ := PropString(props, "variant")
	disabled := propBool(props, "disabled", false)

	baseTh := st.themeFor(th)
	fg := baseTh.Accent
	baseBG := baseTh.AccentSurface
	switch variant {
	case "primary":
		baseBG = th.Accent
		fg = colortheme.OnColor(baseBG)
	case "danger":
		baseBG = baseTh.DangerSurface
		fg = baseTh.Danger
	case "ghost":
		baseBG = mygostyle.Transparent
		fg = st.pal.TextMuted
	case "soft":
		baseBG = baseTh.SurfaceSubtle
		fg = st.pal.Text
	}
	bs, hasBG := PropString(props, "background")
	if hasBG {
		baseBG = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, baseBG)
	}
	btnPal := st.pal.WithSurface(baseBG)
	tc, hasTC := PropString(props, "textColor")
	if variant == "primary" {
		fg = colortheme.OnColor(btnPal.Surface)
	} else if hasBG && !hasTC && baseBG.A >= 180 {
		fg = colortheme.OnColor(btnPal.Surface)
	}
	if hasTC {
		fg = th.Resolve(tc, colortheme.RoleText, btnPal, st.rawColor, fg)
	}

	rad := float32(8)
	if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		rad = rv
	}
	attrs := []mygostyle.Attr{
		mygostyle.Padding(6, 12), mygostyle.Radius(rad), mygostyle.Gap(5),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Background(baseBG),
	}
	if bw, ok := PropFloatSlice(props, "borderWidth"); ok && len(bw) > 0 {
		attrs = append(attrs, mygostyle.BorderWidth(bw[0], bw[1:]...))
	}
	if bc, ok := PropString(props, "borderColor"); ok {
		attrs = append(attrs, mygostyle.BorderColor(th.Resolve(bc, colortheme.RoleBorder, st.pal, st.rawColor, st.pal.Border)))
	}
	solidFill := variant == "primary" || (hasBG && !colortheme.IsNeutral(baseBG) && baseBG.A >= 180)
	if !disabled {
		attrs = append(attrs, mygostyle.Cursor(mygostyle.CursorPointer))
		hoverBG, pressBG := baseTh.SurfaceHover, baseTh.SurfacePressed
		if solidFill {
			hoverBG = baseBG.Alpha(0.90)
			pressBG = baseBG.Alpha(0.82)
		}
		hAttrs := []mygostyle.Attr{mygostyle.Background(hoverBG)}
		if hm, ok := props["hover"].(map[string]any); ok {
			if custom, _ := parseStateStyleAttrs(hm, th, st, baseBG); len(custom) > 0 {
				hAttrs = custom
			}
		}
		pAttrs := []mygostyle.Attr{mygostyle.Background(pressBG), mygostyle.Scale(0.97)}
		if pm, ok := props["pressed"].(map[string]any); ok {
			if custom, _ := parseStateStyleAttrs(pm, th, st, baseBG); len(custom) > 0 {
				pAttrs = custom
			}
		}
		attrs = append(attrs,
			mygostyle.Hover(hAttrs...),
			mygostyle.Pressed(pAttrs...),
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true}),
		)
	} else {
		attrs = append(attrs, mygostyle.Opacity(0.5))
	}
	// Explicit labels let icon-only actions expose both a usable name and
	// native keyboard activation without changing legacy button focus order.
	var b ui.Element
	if label, ok := PropString(props, "ariaLabel"); ok && label != "" {
		b = ui.ButtonBase().Label(label).Disabled(disabled)
		if tooltip, ok := PropString(props, "tooltip"); ok && tooltip != "" {
			b = b.Tooltip(tooltip)
		}
	} else {
		b = ui.Row()
	}
	iconName, _ := PropString(props, "icon")
	if iconName != "" && lbl == "" && props["iconSize"] != nil {
		attrs = append(attrs, mygostyle.Padding(0), mygostyle.NoShrink(true))
	}
	b = applySizeProps(b.Style(attrs...), props)
	iconSize := float32(13)
	if sz, ok := PropFloat(props, "iconSize"); ok && sz > 0 {
		iconSize = clampF(sz, 10, 32)
	}
	res := b.Children(func() {
		if iconName != "" {
			renderControlIcon(b, iconName, opts, iconSize, fg, !disabled && n.OnClickID != "")
		}
		if lbl != "" {
			ui.Text(lbl).Style(mygostyle.FontSize(12), mygostyle.FontWeight(600), mygostyle.TextColor(fg), mygostyle.NoWrap(true))
		}
	})
	if !disabled && n.OnClickID != "" {
		res.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

func renderControlIcon(parent ui.Element, name string, opts RenderOptions, size float32, ink mygostyle.Color, interactive bool) {
	if kubai.Has(name) {
		options := kubai.Options{Size: size, Color: ink}
		if interactive {
			kubai.InButton(parent, name, options)
		} else {
			kubai.View(name, options)
		}
		return
	}
	if svg := opts.lookupIcon(name); svg != nil {
		ui.Icon(svg).Style(mygostyle.FontSize(size), mygostyle.TextColor(ink))
	}
}

func renderBadge(n *bar.Node, th Theme, st renderState) {
	props := n.Props
	txt := n.Text
	if txt == "" && len(n.Children) > 0 {
		txt = n.Children[0].Text
	}
	baseTh := st.themeFor(th)
	tone, hasTone := PropString(props, "tone")
	fg, bg := baseTh.Accent, baseTh.AccentSurface
	if hasTone {
		fg, bg = baseTh.toneColors(tone)
	}
	customLiteralBG := false
	if bs, ok := PropString(props, "background"); ok {
		handledSemanticBG := false
		if !hasTone {
			switch bs {
			case "warning":
				bg, fg, handledSemanticBG = baseTh.WarningSurface, baseTh.Warning, true
			case "danger", "error":
				bg, fg, handledSemanticBG = baseTh.DangerSurface, baseTh.Danger, true
			case "success":
				bg, fg, handledSemanticBG = baseTh.SuccessSurface, baseTh.Success, true
			case "accent", "primary":
				bg, fg, handledSemanticBG = baseTh.AccentSurface, baseTh.Accent, true
			}
		}
		if !handledSemanticBG {
			bg = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, bg)
			customLiteralBG = true
		}
	}
	badgePal := st.pal.WithSurface(bg)
	if tc, ok := PropString(props, "textColor"); ok {
		fg = th.Resolve(tc, colortheme.RoleText, badgePal, st.rawColor, fg)
	} else if customLiteralBG {
		if bg.A >= 180 && colortheme.RelativeLuminance(badgePal.Surface) >= 0.35 {
			fg = colortheme.OnColor(badgePal.Surface)
		} else {
			fg = colortheme.EnsureContrast(fg, badgePal.Surface, 4.5)
		}
	}
	fs := float32(11)
	if v, ok := PropFloat(props, "fontSize"); ok && v > 0 {
		fs = v
	}
	showDot := propBool(props, "dot", false)
	dotAnim, _ := PropString(props, "dotAnimation")
	dotPulse := propBool(props, "pulse", false)
	effDotAnim := NormalizeDotAnimation(dotAnim, dotPulse)
	dotSpeed := 1.0
	if sv, ok := PropFloat(props, "dotSpeed"); ok && sv > 0 {
		dotSpeed = float64(sv)
	}
	dotCnt := 0
	if cv, ok := PropFloat(props, "dotCount"); ok && cv > 0 {
		dotCnt = int(cv)
	}
	b := ui.Row().Style(mygostyle.Padding(2, 8), mygostyle.Radius(999), mygostyle.Gap(5), mygostyle.Background(bg), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
	b = applySizeProps(b, props)
	b.Children(func() {
		if showDot {
			if effDotAnim != "none" {
				dw, dh := DotAnimationBoxSize(effDotAnim, 5, dotCnt)
				ui.Box().Style(mygostyle.Width(dw), mygostyle.Height(dh)).Draw(func(pt *ui.Painter, r ui.Rect) {
					PaintDotAnimation(pt, r, effDotAnim, fg, 5, dotCnt, dotSpeed, true)
				})
			} else {
				ui.Box().Style(mygostyle.Width(5), mygostyle.Height(5), mygostyle.Radius(2.5), mygostyle.Background(fg))
			}
		}
		ui.Text(txt).Style(mygostyle.FontSize(fs), mygostyle.FontWeight(600), mygostyle.TextColor(fg), mygostyle.NoWrap(true))
	})
}

func renderProgress(n *bar.Node, th Theme, st renderState) {
	props := n.Props
	progress := controlmodel.ParseProgress(props)
	frac := float32(progress.Fraction)
	pct := float32(progress.Percent)
	accessibilityLabel := progress.AccessibilityLabel()

	style, _ := PropString(props, "style")
	style = strings.ToLower(strings.TrimSpace(style))

	h := float32(6)
	if style == "matrix" || style == "neon" {
		h = 16
	}
	if hv, ok := PropFloat(props, "height"); ok && hv > 0 {
		h = hv
	}
	rad := h / 2
	if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		rad = rv
	}

	baseTh := st.themeFor(th)
	effPal := st.pal
	if style == "matrix" || style == "neon" {
		effPal = colortheme.DefaultPalette(true)
	}
	fillCol := baseTh.Accent
	if fc, ok := PropString(props, "color"); ok {
		fillCol = th.Resolve(fc, colortheme.RoleAccent, effPal, st.rawColor, fillCol)
	}
	toCol := fillCol.Mix(mygostyle.Hex("#FFFFFF"), 0.25)
	if tc, ok := PropString(props, "toColor"); ok {
		toCol = th.Resolve(tc, colortheme.RoleAccent, effPal, st.rawColor, toCol)
	} else if style == "gradient" {
		toCol = fillCol.Mix(baseTh.Cyan, 0.55)
	}
	trackCol := baseTh.SurfaceHover
	if tc, ok := PropString(props, "trackColor"); ok {
		trackCol = th.Resolve(tc, colortheme.RoleSurface, st.pal, st.rawColor, trackCol)
	} else if tc, ok := PropString(props, "background"); ok {
		trackCol = th.Resolve(tc, colortheme.RoleSurface, st.pal, st.rawColor, trackCol)
	}

	if progress.Indeterminate {
		track := ui.ProgressBar(-1.0).Label(accessibilityLabel).Style(mygostyle.Height(h), mygostyle.Radius(rad), mygostyle.Background(trackCol), mygostyle.TextColor(fillCol))
		if propBool(props, "fillWidth", true) {
			track.Style(mygostyle.Width(mygostyle.Fill))
		}
		applySizeProps(track, props)
		return
	}
	if style == "segmented" {
		segs := progress.Segments
		lit := int(math.Round(float64(frac) * float64(segs)))
		_, hasToCol := PropString(props, "toColor")
		animateSeg := propBool(props, "animate", false)
		rowAttrs := []mygostyle.Attr{mygostyle.Height(h), mygostyle.Gap(3), mygostyle.Align(mygostyle.Stretch)}
		if propBool(props, "fillWidth", true) {
			rowAttrs = append(rowAttrs, mygostyle.Width(mygostyle.Fill))
		}
		row := applySizeProps(ui.Row().Style(rowAttrs...), props).Role(ui.RoleProgress).Range(0, 100, pct).Label(accessibilityLabel)
		row.Children(func() {
			for i := 0; i < segs; i++ {
				col := trackCol
				if i < lit {
					if hasToCol && segs > 1 {
						t := float32(i) / float32(segs-1)
						col = fillCol.Mix(toCol, t)
					} else {
						col = fillCol
					}
				}
				segAttrs := []mygostyle.Attr{
					mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0),
					mygostyle.Height(mygostyle.Fill), mygostyle.Radius(rad), mygostyle.Background(col),
				}
				if animateSeg {
					segAttrs = append(segAttrs, ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}))
				}
				ui.Box().Key(fmt.Sprintf("pseg-%d", i)).Style(segAttrs...)
			}
		})
		return
	}

	if style == "matrix" || style == "neon" {
		animate := propBool(props, "animate", false)
		boxAttrs := []mygostyle.Attr{
			mygostyle.Height(h), mygostyle.Radius(6), mygostyle.Background(mygostyle.Hex("#070A10")),
			mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGBA(255, 255, 255, 0.08)), mygostyle.Overflow(mygostyle.Clip),
		}
		if propBool(props, "fillWidth", true) {
			boxAttrs = append(boxAttrs, mygostyle.Width(mygostyle.Fill))
		}
		box := applySizeProps(ui.Box().Style(boxAttrs...), props).Role(ui.RoleProgress).Range(0, 100, pct).Label(accessibilityLabel)
		box.Draw(func(pt *ui.Painter, r ui.Rect) {
			if r.W <= 12 || r.H <= 6 {
				return
			}
			var sec float64
			if animate {
				pt.AnimationFrameRate(24)
				sec = float64(pt.Now().UnixNano()) / 1e9
			}
			padX, padY := float32(6), float32(4)
			innerW := r.W - padX*2
			innerH := r.H - padY*2
			if innerW <= 4 || innerH <= 2 {
				return
			}
			rows := 2
			if innerH < 8 {
				rows = 1
			} else if innerH >= 18 {
				rows = 3
			}
			step := float32(6.5)
			cols := int(innerW / step)
			if cols < 8 {
				cols = 8
			}
			colStep := innerW / float32(cols)
			rowStep := innerH / float32(rows)
			dotR := clampF(min(colStep, rowStep)*0.30, 1.3, 2.8)
			litCols := int(math.Round(float64(frac) * float64(cols)))
			for cxIdx := 0; cxIdx < cols; cxIdx++ {
				cx := r.X + padX + (float32(cxIdx)+0.5)*colStep
				for ryIdx := 0; ryIdx < rows; ryIdx++ {
					cy := r.Y + padY + (float32(ryIdx)+0.5)*rowStep
					if cxIdx < litCols {
						intensity := float32(0.88)
						whiteMix := float32(0.32)
						if animate {
							wave := float32(0.5 + 0.5*math.Sin(sec*3.0-float64(cxIdx)*0.35))
							intensity = 0.72 + 0.28*wave
							whiteMix = 0.20 + 0.35*wave
						}
						paintLED(pt, cx, cy, dotR, fillCol, intensity, whiteMix)
					} else {
						pt.Fill(ui.Rect{X: cx - dotR*0.8, Y: cy - dotR*0.8, W: dotR * 1.6, H: dotR * 1.6}, mygostyle.RGBA(255, 255, 255, 0.08), dotR*0.8)
					}
				}
			}
		})
		return
	}

	trackAttrs := []mygostyle.Attr{mygostyle.Height(h), mygostyle.Radius(rad), mygostyle.Background(trackCol), mygostyle.Overflow(mygostyle.Clip)}
	if propBool(props, "fillWidth", true) {
		trackAttrs = append(trackAttrs, mygostyle.Width(mygostyle.Fill))
	}
	track := applySizeProps(ui.Box().Style(trackAttrs...), props).Role(ui.RoleProgress).Range(0, 100, pct).Label(accessibilityLabel)
	track.Children(func() {
		if pct > 0 {
			barAttrs := []mygostyle.Attr{
				mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Left(0),
				mygostyle.Width(mygostyle.Percent(pct)), mygostyle.Radius(rad),
			}
			if style == "gradient" {
				barAttrs = append(barAttrs, ui.GradientFill(ui.LinearGradient{
					From:  fillCol,
					To:    toCol,
					Angle: 90,
					Oklab: true,
				}))
			} else {
				barAttrs = append(barAttrs, mygostyle.Background(fillCol))
			}
			ui.Box().Style(barAttrs...)
		}
	})
}

func renderRing(n *bar.Node, th Theme, st renderState) {
	props := n.Props
	frac := controlmodel.ParseProgress(props).Fraction

	size := float32(74)
	if sv, ok := PropFloat(props, "size"); ok && sv >= 28 {
		size = sv
	}
	thick := float32(7)
	if tv, ok := PropFloat(props, "thickness"); ok && tv >= 2 {
		thick = tv
	}
	style, _ := PropString(props, "style")
	style = strings.ToLower(strings.TrimSpace(style))

	baseTh := st.themeFor(th)
	effPal := st.pal
	if style == "matrix" {
		effPal = colortheme.DefaultPalette(true)
	}
	col := baseTh.Accent
	if cs, ok := PropString(props, "color"); ok {
		col = th.Resolve(cs, colortheme.RoleAccent, effPal, st.rawColor, col)
	}
	toCol := col
	if ts, ok := PropString(props, "toColor"); ok {
		toCol = th.Resolve(ts, colortheme.RoleAccent, effPal, st.rawColor, col)
	} else if style == "gradient" {
		toCol = baseTh.Cyan
	}
	trackCol := baseTh.SurfaceHover
	if ts, ok := PropString(props, "trackColor"); ok {
		trackCol = th.Resolve(ts, colortheme.RoleSurface, st.pal, st.rawColor, trackCol)
	}

	label, _ := PropString(props, "label")
	sublabel, _ := PropString(props, "sublabel")

	wrap := applySizeProps(ui.Box().Style(mygostyle.Width(size), mygostyle.Height(size)), props)
	wrap.Draw(func(pt *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		rad := min(r.W, r.H)/2 - thick/2 - 1
		if rad <= 4 {
			return
		}
		if style == "matrix" {
			discR := min(r.W, r.H) / 2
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
			return
		}

		pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad), thick, trackCol)
		if frac > 0.005 {
			steps := 48
			end := -math.Pi/2 + frac*2*math.Pi
			p := (&ui.Path{}).Cap(ui.RoundCap)
			for i := 0; i <= steps; i++ {
				t := float64(i) / float64(steps)
				ang := -math.Pi/2 + t*(end+math.Pi/2)
				px := cx + float32(math.Cos(ang))*rad
				py := cy + float32(math.Sin(ang))*rad
				if i == 0 {
					p.MoveTo(px, py)
				} else {
					p.LineTo(px, py)
				}
			}
			if style == "gradient" || toCol != col {
				pt.StrokePathGradient(p, thick, ui.LinearGradient{
					From:  col,
					To:    toCol,
					Angle: 120,
					Oklab: true,
				})
			} else {
				pt.StrokePath(p, thick, col)
			}
		}
	})
	wrap.Children(func() {
		if label != "" || sublabel != "" {
			txtCol := st.pal.Text
			if style == "matrix" {
				txtCol = mygostyle.Hex("#F1F4F9")
			}
			if lc, ok := PropString(props, "labelColor"); ok {
				txtCol = th.Resolve(lc, colortheme.RoleText, effPal, st.rawColor, txtCol)
			}
			mutedCol := st.pal.TextMuted
			if style == "matrix" {
				mutedCol = mygostyle.Hex("#9AA3B5")
			}
			if sc, ok := PropString(props, "sublabelColor"); ok {
				mutedCol = th.Resolve(sc, colortheme.RoleText, effPal, st.rawColor, mutedCol)
			}
			ct := parseContentTransition(props["contentTransition"])
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(1)).Children(func() {
				if label != "" {
					fs := clampF(size*0.22, 12, 22)
					lblEl := ui.Text(label).Style(mygostyle.FontSize(fs), mygostyle.FontWeight(700), mygostyle.LetterSpacing(-0.4), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(txtCol), mygostyle.NoWrap(true))
					if ct != nil {
						lblEl = lblEl.ContentTransition(*ct)
					}
				}
				if sublabel != "" {
					ui.Text(sublabel).Style(mygostyle.FontSize(9), mygostyle.FontWeight(600), mygostyle.LetterSpacing(0.3), mygostyle.TextColor(mutedCol), mygostyle.NoWrap(true))
				}
			})
		}
	})
}

func renderStatusDot(n *bar.Node, th Theme, st renderState) {
	props := n.Props
	colName, _ := PropString(props, "color")
	col := th.Resolve(colName, colortheme.RoleAccent, st.pal, st.rawColor, st.themeFor(th).Success)
	size := float32(7)
	if sv, ok := PropFloat(props, "size"); ok && sv >= 4 {
		size = sv
	}
	animStr, _ := PropString(props, "animation")
	pulse := propBool(props, "pulse", false)
	effAnim := NormalizeDotAnimation(animStr, pulse)
	count := 0
	if cv, ok := PropFloat(props, "count"); ok && cv > 0 {
		count = int(cv)
	}
	speed := 1.0
	if spv, ok := PropFloat(props, "speed"); ok && spv > 0 {
		speed = float64(spv)
	}
	animate := propBool(props, "animate", true)

	bw, bh := DotAnimationBoxSize(effAnim, size, count)
	box := applySizeProps(ui.Box().Style(mygostyle.Width(bw), mygostyle.Height(bh)), props)
	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		PaintDotAnimation(pt, r, effAnim, col, size, count, speed, animate)
	})
}

func renderSegmented(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	curVal, _ := PropString(props, "value")
	items, _ := bar.ParseChoiceOptions(props["options"])
	if len(items) == 0 {
		return
	}

	baseTh := st.themeFor(th)
	disabled := propBool(props, "disabled", false)
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")
	variantRaw, _ := PropString(props, "variant")
	if variantRaw == "" {
		variantRaw, _ = PropString(props, "style")
	}
	variant := strings.ToLower(strings.TrimSpace(variantRaw))
	isText := variant == "text" || variant == "plain" || variant == "minimal" || variant == "ghost" || variant == "inline" || variant == "underline"
	isUnderline := variant == "underline"
	wrapItems := propBool(props, "wrap", false)
	key, _ := PropString(props, "key")
	highlight := selectionHighlight{scope: opts.KeyPrefix, control: key}

	fire := func(val string) {
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, val)
		} else if n.OnClickID != "" {
			opts.fireActionArg(n.OnClickID, val)
		}
	}

	renderInner := func() {
		if isText {
			fontSize := DetailFontLabel
			if fs, ok := PropFloat(props, "fontSize"); ok && fs >= 9 && fs <= 18 {
				fontSize = fs
			}
			gap := float32(10)
			if g, ok := PropFloat(props, "gap"); ok && g >= 0 {
				gap = g
			}
			sep, _ := PropString(props, "separator")
			showIndicator := propBool(props, "indicator", true)
			activeCol := st.pal.Text
			if tone, ok := PropString(props, "color"); ok && tone != "" {
				activeCol = th.Resolve(tone, colortheme.RoleAccent, st.pal, st.rawColor, activeCol)
			} else if tone, ok := PropString(props, "tone"); ok && tone != "" {
				activeCol = th.Resolve(tone, colortheme.RoleAccent, st.pal, st.rawColor, activeCol)
			}
			indicatorCol := activeCol
			if ic, ok := PropString(props, "indicatorColor"); ok && ic != "" {
				indicatorCol = th.Resolve(ic, colortheme.RoleAccent, st.pal, st.rawColor, indicatorCol)
			}

			rowAttrs := []mygostyle.Attr{
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(gap),
				mygostyle.MinWidth(0),
			}
			if !wrapItems {
				rowAttrs = append(rowAttrs, mygostyle.NoShrink(true))
			} else {
				rowAttrs = append(rowAttrs, mygostyle.Wrap(true))
			}
			if propBool(props, "fillWidth", false) {
				rowAttrs = append(rowAttrs, mygostyle.Width(mygostyle.Fill))
			}
			if isUnderline {
				rowAttrs = append(rowAttrs, mygostyle.BorderWidth(0, 0, 1, 0), mygostyle.BorderColor(st.pal.Border))
			}
			if disabled {
				rowAttrs = append(rowAttrs, mygostyle.Opacity(0.5))
			}

			row := applySizeProps(ui.Row().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal).Style(rowAttrs...), props)
			if label != "" {
				row.Label(label)
			}
			row.Children(func() {
				for idx, it := range items {
					it := it
					itemDisabled := disabled || it.Disabled
					if idx > 0 && sep != "" {
						ui.Text(sep).Style(
							mygostyle.FontSize(fontSize-0.5),
							mygostyle.TextColor(baseTh.TextFaint),
							mygostyle.NoWrap(true),
						)
					}
					active := it.Value == curVal
					btnAttrs := []mygostyle.Attr{
						mygostyle.Direction(mygostyle.Vertical),
						mygostyle.Align(mygostyle.Center),
						mygostyle.Justify(mygostyle.Center),
						mygostyle.Gap(2.5),
						mygostyle.Padding(2, 1),
						mygostyle.NoShrink(true),
					}
					if itemDisabled {
						if !disabled {
							btnAttrs = append(btnAttrs, mygostyle.Opacity(0.42))
						}
					} else {
						btnAttrs = append(btnAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
					}
					if propBool(props, "fillWidth", false) {
						btnAttrs = append(btnAttrs, mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
					}
					fg := st.pal.TextMuted
					if active {
						fg = activeCol
					}
					txtAttrs := []mygostyle.Attr{
						mygostyle.FontSize(fontSize),
						mygostyle.FontWeight(500),
						mygostyle.FontFeatures("tnum"),
						mygostyle.TextColor(fg),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					}
					if !active && !itemDisabled {
						txtAttrs = append(txtAttrs, mygostyle.Hover(mygostyle.TextColor(st.pal.Text)))
					}
					btn := ui.ButtonBase().
						Key(fmt.Sprintf("seg-text-%d-%s", idx, it.Value)).
						Role(ui.RoleRadio).
						Label(it.Label).
						Disabled(itemDisabled).
						Style(btnAttrs...).Children(func() {
						ui.Text(it.Label).Style(txtAttrs...)
						if showIndicator {
							barCol := mygostyle.Transparent
							var motion mygostyle.Attr
							if active {
								barCol = indicatorCol
								motion = highlight.transition()
							}
							ui.Box().Style(
								motion,
								mygostyle.Width(mygostyle.Fill),
								mygostyle.Height(1.5),
								mygostyle.Radius(1),
								mygostyle.Background(barCol),
							)
						}
					})
					if !active && !itemDisabled {
						btn.OnClick(func() { fire(it.Value) })
					}
				}
			})
			return
		}

		trayAttrs := []mygostyle.Attr{
			mygostyle.Padding(2),
			mygostyle.Radius(9),
			mygostyle.Gap(2),
			mygostyle.MinWidth(0),
			mygostyle.Background(baseTh.SurfaceSubtle),
		}
		if !baseTh.Vibrancy {
			trayAttrs = append(trayAttrs, mygostyle.BorderWidth(1), mygostyle.BorderColor(st.pal.Border))
		}
		if propBool(props, "fillWidth", true) {
			trayAttrs = append(trayAttrs, mygostyle.Width(mygostyle.Fill))
		}
		if wrapItems {
			trayAttrs = append(trayAttrs, mygostyle.Wrap(true))
		}
		if disabled {
			trayAttrs = append(trayAttrs, mygostyle.Opacity(0.5))
		}
		tray := applySizeProps(ui.Row().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal).Style(trayAttrs...), props)
		if label != "" {
			tray.Label(label)
		}
		tray.Children(func() {
			for idx, it := range items {
				it := it
				itemDisabled := disabled || it.Disabled
				active := it.Value == curVal
				btnAttrs := []mygostyle.Attr{
					mygostyle.Padding(5, 8),
					mygostyle.Radius(DetailRadiusItem),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Justify(mygostyle.Center),
					mygostyle.MinWidth(0),
				}
				if !wrapItems {
					btnAttrs = append(btnAttrs, mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.Basis(0))
				}
				if itemDisabled {
					if !disabled {
						btnAttrs = append(btnAttrs, mygostyle.Opacity(0.42))
					}
				} else {
					btnAttrs = append(btnAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
				}
				fg := st.pal.TextMuted
				if active {
					fg = st.pal.Text
				} else if !itemDisabled {
					btnAttrs = append(btnAttrs, mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)))
				}
				btn := ui.ButtonBase().
					Key(fmt.Sprintf("seg-%d-%s", idx, it.Value)).
					Role(ui.RoleRadio).
					Label(it.Label).
					Disabled(itemDisabled).
					Style(btnAttrs...).Children(func() {
					if active {
						highlight.draw(baseTh.SurfaceElevated, DetailRadiusItem)
					}
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(4), mygostyle.MinWidth(0)).Children(func() {
						if it.Icon != "" {
							if ic := opts.lookupIcon(it.Icon); ic != nil {
								ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(fg), mygostyle.NoShrink(true))
							}
						}
						if it.Label != "" {
							ui.Text(it.Label).Style(
								mygostyle.FontSize(DetailFontLabel),
								mygostyle.FontWeight(600),
								mygostyle.TextColor(fg),
								mygostyle.SingleLine(true),
								mygostyle.Ellipsis("…"),
							)
						}
					})
				})
				if !active && !itemDisabled {
					btn.OnClick(func() { fire(it.Value) })
				}
			}
		})
	}

	if label == "" && description == "" {
		renderInner()
		return
	}
	fieldWrapper(n, propBool(props, "fillWidth", !isText)).Children(func() {
		renderFieldHeader(label, description, "", st)
		renderInner()
	})
}

func renderSwitch(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	checked := propBool(props, "checked", false)
	disabled := propBool(props, "disabled", false)
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")
	key, _ := PropString(props, "key")
	baseTh := st.themeFor(th)
	onCol := baseTh.Accent
	if cs, ok := PropString(props, "color"); ok {
		onCol = th.Resolve(cs, colortheme.RoleAccent, st.pal, st.rawColor, onCol)
	}
	trackCol := baseTh.SurfaceHover
	borderCol := st.pal.Border
	if checked {
		trackCol = onCol
		borderCol = trackCol
	}

	onSig := ui.NewSignal(checked)
	fire := func() {
		next := onSig.Peek()
		if n.OnChangeID != "" {
			opts.fireActionArg(n.OnChangeID, next)
		} else if n.OnClickID != "" {
			opts.fireActionArg(n.OnClickID, next)
		}
	}

	renderPill := func(sw ui.Element) {
		sw.Children(func() {
			thumbAttrs := []mygostyle.Attr{
				mygostyle.Position(mygostyle.Absolute), mygostyle.Top(2),
				mygostyle.Width(14), mygostyle.Height(14), mygostyle.Radius(7),
				mygostyle.Background(mygostyle.Hex("#FFFFFF")),
				mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 1, Blur: 2, Color: mygostyle.RGBA(0, 0, 0, 0.28)}),
			}
			if checked {
				thumbAttrs = append(thumbAttrs, mygostyle.Right(2))
			} else {
				thumbAttrs = append(thumbAttrs, mygostyle.Left(2))
			}
			ui.Box().Style(thumbAttrs...)
		})
	}

	pillAttrs := []mygostyle.Attr{
		mygostyle.Width(36), mygostyle.Height(20), mygostyle.Radius(10),
		mygostyle.Background(trackCol), mygostyle.BorderWidth(1), mygostyle.BorderColor(borderCol),
		mygostyle.NoShrink(true),
	}
	if !disabled {
		pillAttrs = append(pillAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	} else {
		pillAttrs = append(pillAttrs, mygostyle.Opacity(0.5))
	}

	if label == "" && description == "" {
		sw := applySizeProps(ui.SwitchBase(onSig).Disabled(disabled).Style(pillAttrs...), props)
		if key != "" {
			sw.Key(key)
		}
		if !disabled {
			sw.OnChange(fire)
		}
		renderPill(sw)
		return
	}

	rowAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.SpaceBetween),
		mygostyle.Gap(DetailGroupGap),
		mygostyle.Padding(4, 0),
	}
	if !disabled {
		rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	} else {
		rowAttrs = append(rowAttrs, mygostyle.Opacity(0.5))
	}
	sw := applySizeProps(ui.SwitchBase(onSig).Disabled(disabled).Style(rowAttrs...), props)
	if key != "" {
		sw.Key(key)
	}
	if label != "" {
		sw.Label(label)
	}
	if !disabled {
		sw.OnChange(fire)
	}
	sw.Children(func() {
		ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
			if label != "" {
				ui.Text(label).Style(
					mygostyle.FontSize(DetailFontControl),
					mygostyle.FontWeight(500),
					mygostyle.TextColor(st.pal.Text),
					mygostyle.Wrap(true),
				)
			}
			if description != "" {
				ui.Text(description).Style(
					mygostyle.FontSize(DetailFontCaption),
					mygostyle.TextColor(st.pal.TextMuted),
					mygostyle.Wrap(true),
				)
			}
		})
		pill := ui.Box().Style(
			mygostyle.Width(36), mygostyle.Height(20), mygostyle.Radius(10),
			mygostyle.Background(trackCol), mygostyle.BorderWidth(1), mygostyle.BorderColor(borderCol),
			mygostyle.NoShrink(true),
		)
		renderPill(pill)
	})
}

func renderListRow(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)
	title, _ := PropString(props, "title")
	if title == "" {
		title = n.Text
	}
	subtitle, _ := PropString(props, "subtitle")
	value, _ := PropString(props, "value")
	badge, _ := PropString(props, "badge")
	badgeTone, _ := PropString(props, "badgeTone")
	dotName, hasDot := PropString(props, "dot")
	iconName, _ := PropString(props, "icon")
	shortcut, _ := PropString(props, "shortcut")
	chevron := propBool(props, "chevron", false)
	active := propBool(props, "active", false)
	disabled := propBool(props, "disabled", false)
	pulse := propBool(props, "pulse", false)
	dotAnim, _ := PropString(props, "dotAnimation")
	effDotAnim := NormalizeDotAnimation(dotAnim, pulse)
	dotSpeed := 1.0
	if sv, ok := PropFloat(props, "dotSpeed"); ok && sv > 0 {
		dotSpeed = float64(sv)
	}
	dotCnt := 0
	if cv, ok := PropFloat(props, "dotCount"); ok && cv > 0 {
		dotCnt = int(cv)
	}

	clickable := !disabled && n.OnClickID != ""
	rowAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(9), mygostyle.Padding(7, 9), mygostyle.Radius(9),
	}
	if clickable {
		rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}
	if active {
		rowAttrs = append(rowAttrs, mygostyle.Background(baseTh.AccentSurface))
	} else if clickable {
		rowAttrs = append(rowAttrs,
			mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
			mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
		)
	}
	if disabled {
		rowAttrs = append(rowAttrs, mygostyle.Opacity(0.5))
	}
	row := applySizeProps(ui.Row().Style(rowAttrs...), props)

	valCol := st.pal.TextMuted
	if vc, ok := PropString(props, "valueColor"); ok {
		valCol = th.Resolve(vc, colortheme.RoleText, st.pal, st.rawColor, valCol)
	}
	hasIcon := kubai.Has(iconName) || opts.lookupIcon(iconName) != nil
	chevSVG := opts.lookupIcon("chevron-right")

	childrenRes := row.Children(func() {
		if hasDot && dotName != "" {
			dotCol := th.Resolve(dotName, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Success)
			dw, dh := DotAnimationBoxSize(effDotAnim, 7, dotCnt)
			ui.Box().Style(mygostyle.Width(dw), mygostyle.Height(dh)).Draw(func(pt *ui.Painter, r ui.Rect) {
				PaintDotAnimation(pt, r, effDotAnim, dotCol, 7, dotCnt, dotSpeed, true)
			})
		}
		if hasIcon {
			icTone, hasIcTone := PropString(props, "iconColor")
			plain := propBool(props, "iconPlain", false)
			if ib, ok := PropString(props, "iconBg"); ok && strings.EqualFold(strings.TrimSpace(ib), "transparent") {
				plain = true
			}
			if plain {
				icFg := st.pal.TextMuted
				if hasIcTone && icTone != "" {
					if tfg, _, ok := baseTh.lookupTone(icTone); ok {
						icFg = tfg
					} else {
						icFg = th.Resolve(icTone, colortheme.RoleAccent, st.pal, st.rawColor, st.pal.TextMuted)
					}
				}
				ui.Box().Style(mygostyle.Width(18), mygostyle.Height(18), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
					renderControlIcon(row, iconName, opts, 15, icFg, clickable)
				})
			} else {
				icFg, icBg := baseTh.toneColors(icTone)
				if icTone != "" {
					if _, _, ok := baseTh.lookupTone(icTone); !ok {
						icFg = th.Resolve(icTone, colortheme.RoleAccent, st.pal, st.rawColor, baseTh.Accent)
						icBg = icFg.Alpha(0.15)
					}
				}
				if ib, ok := PropString(props, "iconBg"); ok {
					icBg = th.Resolve(ib, colortheme.RoleSurface, st.pal, st.rawColor, icBg)
					if icBg.A > 0 && !hasIcTone {
						icFg = colortheme.OnColor(st.pal.WithSurface(icBg).Surface)
					}
				}
				ui.Box().Style(mygostyle.Width(24), mygostyle.Height(24), mygostyle.Radius(7), mygostyle.Background(icBg), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
					renderControlIcon(row, iconName, opts, 13, icFg, clickable)
				})
			}
		}
		ui.Column().Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Gap(1)).Children(func() {
			ui.Text(title).Style(mygostyle.FontSize(12.5), mygostyle.FontWeight(550), mygostyle.TextColor(st.pal.Text), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			if subtitle != "" {
				ui.Text(subtitle).Style(mygostyle.FontSize(10.5), mygostyle.TextColor(st.pal.TextMuted), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"))
			}
		})
		if badge != "" {
			bt := badgeTone
			if bt == "" {
				bt = "accent"
			}
			bfg, bbg := baseTh.toneColors(bt)
			ui.Row().Style(mygostyle.Padding(2, 6), mygostyle.Radius(999), mygostyle.Background(bbg), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				ui.Text(badge).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(bfg), mygostyle.NoWrap(true))
			})
		}
		if value != "" {
			ui.Text(value).Style(mygostyle.FontSize(11.5), mygostyle.FontWeight(600), mygostyle.FontFeatures("tnum"), mygostyle.TextColor(valCol), mygostyle.NoWrap(true))
		}
		if shortcut != "" {
			ui.Row().Style(mygostyle.Padding(2, 5), mygostyle.Radius(5), mygostyle.Background(baseTh.SurfaceSubtle), mygostyle.BorderWidth(1), mygostyle.BorderColor(st.pal.Border), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				ui.Text(shortcut).Style(mygostyle.FontSize(10), mygostyle.Font("monospace"), mygostyle.TextColor(st.pal.TextMuted), mygostyle.NoWrap(true))
			})
		}
		if chevron && chevSVG != nil {
			ui.Icon(chevSVG).Style(mygostyle.FontSize(13), mygostyle.TextColor(baseTh.TextFaint))
		}
	})
	if clickable {
		childrenRes.OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

func paintLED(pt *ui.Painter, cx, cy, dotR float32, col mygostyle.Color, intensity, whiteMix float32) {
	white := mygostyle.Hex("#FFFFFF")
	rOuter := dotR * 1.65
	pt.Fill(ui.Rect{X: cx - rOuter, Y: cy - rOuter, W: rOuter * 2, H: rOuter * 2}, col.Alpha(0.22*intensity), rOuter)
	body := col.Mix(white, whiteMix*0.75).Alpha(min(intensity, 1))
	pt.Fill(ui.Rect{X: cx - dotR, Y: cy - dotR, W: dotR * 2, H: dotR * 2}, body, dotR)
	if whiteMix > 0.25 {
		coreR := dotR * 0.48
		pt.Fill(ui.Rect{X: cx - coreR, Y: cy - coreR, W: coreR * 2, H: coreR * 2}, white.Alpha(0.75), coreR)
	}
}

func applyBoxProps(el ui.Element, props map[string]any, th Theme, st renderState, clickable bool) (ui.Element, colortheme.Palette) {
	c := ui.Current()
	childPal := st.pal
	if props == nil {
		return el, childPal
	}
	el = applySizeProps(el, props)
	var attrs []mygostyle.Attr

	if gap, ok := PropFloat(props, "gap"); ok {
		attrs = append(attrs, mygostyle.Gap(gap))
	}
	var padTop, padRight, padBottom, padLeft float32
	hasPad := false
	if pad, ok := PropFloatSlice(props, "padding"); ok && len(pad) > 0 {
		hasPad = true
		switch len(pad) {
		case 1:
			padTop, padRight, padBottom, padLeft = pad[0], pad[0], pad[0], pad[0]
		case 2:
			padTop, padRight, padBottom, padLeft = pad[0], pad[1], pad[0], pad[1]
		case 3:
			padTop, padRight, padBottom, padLeft = pad[0], pad[1], pad[2], pad[1]
		default:
			padTop, padRight, padBottom, padLeft = pad[0], pad[1], pad[2], pad[3]
		}
	}
	if c != nil && propBool(props, "safeArea", false) {
		safe := c.SafeArea()
		bt, br, bb, bl := padTop, padRight, padBottom, padLeft
		attrs = append(attrs, mygostyle.Dynamic(func() mygostyle.Attr {
			in := safe.Get()
			return mygostyle.Padding(bt+in.Top, br+in.Right, bb+in.Bottom, bl+in.Left)
		}))
	} else if hasPad {
		attrs = append(attrs, mygostyle.Padding(padTop, padRight, padBottom, padLeft))
	}
	if rad, ok := PropFloatSlice(props, "radius"); ok && len(rad) > 0 {
		attrs = append(attrs, mygostyle.Radius(rad[0], rad[1:]...))
	}
	if ai, ok := PropString(props, "alignItems"); ok {
		if a, ok := parseAlign(ai); ok {
			attrs = append(attrs, mygostyle.Align(a))
		}
	}
	if j, ok := justifyProp(props); ok {
		if a, ok := parseJustify(j); ok {
			attrs = append(attrs, mygostyle.Justify(a))
		}
	}
	if propBool(props, "wrap", false) {
		attrs = append(attrs, mygostyle.Wrap(true))
	}
	if propBool(props, "clip", false) {
		attrs = append(attrs, mygostyle.Overflow(mygostyle.Clip))
	}
	if op, ok := PropFloat(props, "opacity"); ok {
		attrs = append(attrs, mygostyle.Opacity(op))
	}
	if rot, ok := PropFloat(props, "rotate"); ok && rot != 0 {
		attrs = append(attrs, mygostyle.Rotate(rot))
	}
	if sc, ok := PropFloat(props, "scale"); ok && sc > 0 {
		attrs = append(attrs, mygostyle.Scale(sc))
	}
	if propBool(props, "absolute", false) {
		attrs = append(attrs, mygostyle.Position(mygostyle.Absolute))
	}
	if v, ok := PropFloat(props, "top"); ok {
		attrs = append(attrs, mygostyle.Top(v))
	}
	if v, ok := PropFloat(props, "right"); ok {
		attrs = append(attrs, mygostyle.Right(v))
	}
	if v, ok := PropFloat(props, "bottom"); ok {
		attrs = append(attrs, mygostyle.Bottom(v))
	}
	if v, ok := PropFloat(props, "left"); ok {
		attrs = append(attrs, mygostyle.Left(v))
	}
	if v, ok := PropFloat(props, "leftPercent"); ok {
		attrs = append(attrs, mygostyle.Left(mygostyle.Percent(v)))
	}
	if v, ok := PropFloat(props, "widthPercent"); ok {
		attrs = append(attrs, mygostyle.Width(mygostyle.Percent(v)))
	}
	if v, ok := PropFloat(props, "topPercent"); ok {
		attrs = append(attrs, mygostyle.Top(mygostyle.Percent(v)))
	}
	if v, ok := PropFloat(props, "heightPercent"); ok {
		attrs = append(attrs, mygostyle.Height(mygostyle.Percent(v)))
	}
	if bw, ok := PropFloatSlice(props, "borderWidth"); ok && len(bw) > 0 {
		attrs = append(attrs, mygostyle.BorderWidth(bw[0], bw[1:]...))
	}
	if bs, ok := PropString(props, "borderStyle"); ok && strings.EqualFold(bs, "dashed") {
		attrs = append(attrs, mygostyle.BorderStyle(mygostyle.Dashed))
	}
	if bc, ok := PropString(props, "borderColor"); ok {
		attrs = append(attrs, mygostyle.BorderColor(th.Resolve(bc, colortheme.RoleBorder, st.pal, st.rawColor, st.pal.Border)))
	}
	if tip, ok := PropString(props, "tooltip"); ok && tip != "" {
		el = el.Tooltip(tip)
	}

	if shStr, ok := PropString(props, "shadow"); ok {
		switch strings.ToLower(strings.TrimSpace(shStr)) {
		case "sm":
			attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 1, Blur: 4, Color: mygostyle.RGBA(0, 0, 0, 0.14)}))
		case "md":
			attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 4, Blur: 12, Color: mygostyle.RGBA(0, 0, 0, 0.22)}))
		}
	} else if sm, ok := props["shadow"].(map[string]any); ok {
		x, _ := PropFloat(sm, "x")
		y, _ := PropFloat(sm, "y")
		blur, okB := PropFloat(sm, "blur")
		if !okB {
			blur = 8
		}
		spread, _ := PropFloat(sm, "spread")
		sc := mygostyle.RGBA(0, 0, 0, 0.20)
		if cs, ok := PropString(sm, "color"); ok {
			sc = th.Color(cs, sc)
		}
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{X: x, Y: y, Blur: blur, Spread: spread, Color: sc}))
	}

	if bgm, ok := props["borderGradient"].(map[string]any); ok {
		lg, _, _ := parseLinearGradient(bgm, colortheme.RoleBorder, th, st)
		attrs = append(attrs, ui.BorderGradient(lg))
	}

	var bg mygostyle.Color
	hasBG := false
	blurR, hasBlur := panelBlurProp(props)
	if hasBlur {
		blurR = clampBlurRadius(blurR)
	}
	if gm, ok := props["gradient"].(map[string]any); ok {
		lg, fromCol, toCol := parseLinearGradient(gm, colortheme.RoleSurface, th, st)
		childPal = st.pal.WithSurface(fromCol.Mix(toCol, 0.5))
		attrs = append(attrs, ui.GradientFill(lg))
	} else {
		if bs, ok := PropString(props, "background"); ok {
			bg = th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, mygostyle.Transparent)
			hasBG = true
		} else if ts, ok := panelTintProp(props); ok {
			bg = parseTintColor(ts, th, mygostyle.Transparent)
			hasBG = true
		}
		if blurR > 0 {
			el = el.Material(backdropMaterial{
				blur: glass.Blur{Radius: blurR},
				tint: bg,
			})
			if bg.A > 0 {
				childPal = st.pal.WithSurface(bg)
			}
		} else if patSpec, hasPat := parseContainerPattern(props, th, st); hasPat {
			el = el.Material(pixelGridMaterial{
				bg:   bg,
				spec: patSpec,
			})
			if bg.A > 0 {
				childPal = st.pal.WithSurface(bg)
			}
		} else if hasBG {
			attrs = append(attrs, mygostyle.Background(bg))
			if bg.A > 0 {
				childPal = st.pal.WithSurface(bg)
			}
		}
	}

	hasPoseState := false
	if clickable || props["hover"] != nil || props["pressed"] != nil {
		if hm, ok := props["hover"].(map[string]any); ok {
			hAttrs, pose := parseStateStyleAttrs(hm, th, st, bg)
			if pose {
				hasPoseState = true
			}
			if len(hAttrs) > 0 {
				attrs = append(attrs, mygostyle.Hover(hAttrs...))
			}
		}
		if pm, ok := props["pressed"].(map[string]any); ok {
			pAttrs, pose := parseStateStyleAttrs(pm, th, st, bg)
			if pose {
				hasPoseState = true
			}
			if len(pAttrs) > 0 {
				attrs = append(attrs, mygostyle.Pressed(pAttrs...))
			}
		}
	}
	if tr := parseBoxTransition(props["animate"]); tr != nil {
		attrs = append(attrs, ui.Animate(tr))
	} else if hasPoseState {
		attrs = append(attrs, ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true}))
	}
	if len(attrs) > 0 {
		el = el.Style(attrs...)
	}
	return el, childPal
}

func parseLinearGradient(gm map[string]any, role colortheme.Role, th Theme, st renderState) (ui.LinearGradient, mygostyle.Color, mygostyle.Color) {
	baseTh := st.themeFor(th)
	fromCol := baseTh.Accent
	if fs, ok := PropString(gm, "from"); ok {
		fromCol = th.Resolve(fs, role, st.pal, st.rawColor, fromCol)
	}
	toCol := baseTh.Cyan
	if ts, ok := PropString(gm, "to"); ok {
		toCol = th.Resolve(ts, role, st.pal, st.rawColor, toCol)
	}
	angle := float32(135)
	if av, ok := PropFloat(gm, "angle"); ok {
		angle = av
	}
	lg := ui.LinearGradient{
		From:  fromCol,
		To:    toCol,
		Angle: angle,
		Oklab: propBool(gm, "oklab", true),
	}
	if rawStops, ok := gm["stops"].([]any); ok && len(rawStops) > 0 {
		for _, rs := range rawStops {
			if stMap, ok := rs.(map[string]any); ok {
				sc := baseTh.Accent
				if cs, ok := PropString(stMap, "color"); ok {
					sc = th.Resolve(cs, role, st.pal, st.rawColor, sc)
				}
				at, _ := PropFloat(stMap, "at")
				lg.Stops = append(lg.Stops, ui.GradientStop{Color: sc, At: at})
			}
		}
	}
	return lg, fromCol, toCol
}

func parseStateStyleAttrs(m map[string]any, th Theme, st renderState, fallbackBG mygostyle.Color) ([]mygostyle.Attr, bool) {
	var out []mygostyle.Attr
	pose := false
	if bs, ok := PropString(m, "background"); ok {
		out = append(out, mygostyle.Background(th.Resolve(bs, colortheme.RoleSurface, st.pal, st.rawColor, fallbackBG)))
	}
	if bc, ok := PropString(m, "borderColor"); ok {
		out = append(out, mygostyle.BorderColor(th.Resolve(bc, colortheme.RoleBorder, st.pal, st.rawColor, st.pal.Border)))
	}
	if sc, ok := PropFloat(m, "scale"); ok && sc > 0 {
		out = append(out, mygostyle.Scale(sc))
		pose = true
	}
	if y, ok := PropFloat(m, "y"); ok {
		out = append(out, mygostyle.Y(y))
		pose = true
	}
	if op, ok := PropFloat(m, "opacity"); ok {
		out = append(out, mygostyle.Opacity(op))
	}
	return out, pose
}

func parseBoxTransition(v any) *ui.Transition {
	switch x := v.(type) {
	case bool:
		if x {
			return &ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true}
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "snappy":
			return &ui.Transition{Animation: ui.Snappy, Colors: true, Opacity: true, Pose: true}
		case "smooth":
			return &ui.Transition{Animation: ui.Smooth, Colors: true, Opacity: true, Pose: true}
		case "bouncy":
			return &ui.Transition{Animation: ui.Bouncy, Colors: true, Opacity: true, Pose: true}
		}
	case map[string]any:
		tr := &ui.Transition{Animation: ui.Snappy}
		if ms, ok := PropFloat(x, "duration"); ok && ms > 0 {
			tr.Animation = ui.Animation{Duration: time.Duration(ms) * time.Millisecond, Ease: ui.EaseOut}
		} else if preset, ok := PropString(x, "preset"); ok {
			switch strings.ToLower(strings.TrimSpace(preset)) {
			case "smooth":
				tr.Animation = ui.Smooth
			case "bouncy":
				tr.Animation = ui.Bouncy
			}
		}
		tr.Colors = propBool(x, "colors", true)
		tr.Opacity = propBool(x, "opacity", true)
		tr.Pose = propBool(x, "pose", true)
		tr.Size = propBool(x, "size", false)
		tr.Width = propBool(x, "width", false)
		tr.Height = propBool(x, "height", false)
		return tr
	}
	return nil
}

func applySizeProps(el ui.Element, props map[string]any) ui.Element {
	if props == nil {
		return el
	}
	var attrs []mygostyle.Attr
	size := controlmodel.DimensionsFromProps(props)
	if size.Fill {
		attrs = append(attrs, mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
	}
	if size.FillWidth {
		attrs = append(attrs, mygostyle.Width(mygostyle.Fill))
	}
	if size.FillHeight {
		attrs = append(attrs, mygostyle.Height(mygostyle.Fill))
	}
	if size.Width > 0 {
		attrs = append(attrs, mygostyle.Width(float32(size.Width)))
	}
	if size.Height > 0 {
		attrs = append(attrs, mygostyle.Height(float32(size.Height)))
	}
	if size.MinWidth > 0 {
		attrs = append(attrs, mygostyle.MinWidth(float32(size.MinWidth)))
	}
	if size.MinHeight > 0 {
		attrs = append(attrs, mygostyle.MinHeight(float32(size.MinHeight)))
	}
	if size.MaxWidth > 0 {
		attrs = append(attrs, mygostyle.MaxWidth(float32(size.MaxWidth)))
	}
	if size.MaxHeight > 0 {
		attrs = append(attrs, mygostyle.MaxHeight(float32(size.MaxHeight)))
	}
	if v, ok := PropFloat(props, "grow"); ok {
		attrs = append(attrs, mygostyle.Grow(v))
	}
	if v, ok := PropFloat(props, "shrink"); ok {
		attrs = append(attrs, mygostyle.Shrink(v))
	}
	if v, ok := PropFloat(props, "basis"); ok {
		attrs = append(attrs, mygostyle.Basis(v))
	}
	if len(attrs) > 0 {
		el = el.Style(attrs...)
	}
	return el
}

// justifyProp resolves the main-axis alignment prop. Components historically
// used `justify`, while React-style JSX/design docs use `justifyContent`;
// `justify` wins when present and non-blank, otherwise `justifyContent`.
func justifyProp(props map[string]any) (string, bool) {
	if props == nil {
		return "", false
	}
	if v, ok := PropString(props, "justify"); ok && strings.TrimSpace(v) != "" {
		return v, true
	}
	if v, ok := PropString(props, "justifyContent"); ok && strings.TrimSpace(v) != "" {
		return v, true
	}
	return "", false
}

// parseJustify maps CSS/flex and camelCase aliases to mygo alignment enums.
// mygo/style exposes SpaceBetween, SpaceAround and SpaceEvenly; the latter two
// are mapped directly (no nearest-value fallback needed on the pinned
// version). Matching is case-insensitive and ignores hyphens, so
// "space-between", "spaceBetween" and "spacebetween" all work.
func parseJustify(s string) (mygostyle.Alignment, bool) {
	switch normalizeAlignToken(s) {
	case "start", "flexstart":
		return mygostyle.Start, true
	case "center":
		return mygostyle.Center, true
	case "end", "flexend":
		return mygostyle.End, true
	case "stretch":
		return mygostyle.Stretch, true
	case "spacebetween":
		return mygostyle.SpaceBetween, true
	case "spacearound":
		return mygostyle.SpaceAround, true
	case "spaceevenly":
		return mygostyle.SpaceEvenly, true
	default:
		return 0, false
	}
}

// parseAlign parses cross-axis alignment (alignItems). It shares the token
// normalization and accepts the same aliases as parseJustify.
func parseAlign(s string) (mygostyle.Alignment, bool) {
	return parseJustify(s)
}

func normalizeAlignToken(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", "")
}

func parseShortcutSpec(s string) (ui.Modifiers, ui.Key, bool) {
	parts := strings.Split(s, "+")
	if len(parts) == 0 {
		return 0, 0, false
	}
	var mod ui.Modifiers
	for i := 0; i < len(parts)-1; i++ {
		switch strings.ToLower(strings.TrimSpace(parts[i])) {
		case "cmdorctrl", "cmd", "ctrl", "meta", "super":
			mod |= ui.Cmd
		case "alt", "opt", "option":
			mod |= ui.Alt
		case "shift":
			mod |= ui.Shift
		}
	}
	k := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	if len(k) == 1 && k[0] >= 'A' && k[0] <= 'Z' {
		return mod, ui.KeyA + ui.Key(k[0]-'A'), true
	}
	switch k {
	case "ESC", "ESCAPE":
		return mod, ui.KeyEscape, true
	case "BACK":
		return mod, ui.KeyBack, true
	case "BACKSPACE":
		return mod, ui.KeyBackspace, true
	case "ENTER", "RETURN":
		return mod, ui.KeyEnter, true
	case "LEFT":
		return mod, ui.KeyLeft, true
	case "RIGHT":
		return mod, ui.KeyRight, true
	case "UP":
		return mod, ui.KeyUp, true
	case "DOWN":
		return mod, ui.KeyDown, true
	}
	return 0, 0, false
}

// PropString extracts a scalar string property from a VDOM prop map.
func PropString(m map[string]any, key string) (string, bool) {
	if m == nil {
		return "", false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	switch x := v.(type) {
	case string:
		return x, true
	case int64:
		return strconv.FormatInt(x, 10), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	default:
		return fmt.Sprint(x), true
	}
}

func asPropStr(v any) string {
	s, _ := v.(string)
	return s
}

func propStringSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case string:
		if strings.TrimSpace(x) == "" {
			return nil
		}
		return []string{strings.TrimSpace(x)}
	case []any:
		var out []string
		for _, it := range x {
			if s := strings.TrimSpace(fmt.Sprint(it)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func propBool(m map[string]any, key string, fallback bool) bool {
	if m == nil {
		return fallback
	}
	b, ok := m[key].(bool)
	if !ok {
		return fallback
	}
	return b
}

// PropFloat reads a numeric float32 property from a VDOM prop map.
func parseContentTransition(v any) *ui.ContentTransition {
	switch x := v.(type) {
	case bool:
		if x {
			return &ui.ContentTransition{}
		}
	case map[string]any:
		return &ui.ContentTransition{
			Numeric: propBool(x, "numeric", false),
			Morph:   propBool(x, "morph", false),
		}
	}
	return nil
}

func PropFloat(m map[string]any, key string) (float32, bool) {
	if m == nil {
		return 0, false
	}
	f, ok := toFloat64(m[key])
	if !ok {
		return 0, false
	}
	return float32(f), true
}

// PropBool reads a boolean from a VDOM prop map.
func PropBool(m map[string]any, key string, fallback bool) bool {
	if m == nil {
		return fallback
	}
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	b, ok := v.(bool)
	if !ok {
		return fallback
	}
	return b
}

const DefaultPanelHeight = 512

type PanelSize struct {
	Width         float32 `json:"width"`
	Height        float32 `json:"height"`
	Stable        bool    `json:"stable"`
	MinHeight     float32 `json:"minHeight,omitempty"`
	MaxHeight     float32 `json:"maxHeight,omitempty"`
	DynamicHeight bool    `json:"dynamicHeight"`
}

func (size PanelSize) Bounded() bool {
	return size.MinHeight > 0 || size.MaxHeight > 0
}

func (size PanelSize) NeedsOuterScroll(panel *bar.Node) bool {
	return !size.DynamicHeight && (size.Stable || panel != nil && !NodeFillsHeight(panel) && !HasScrollNode(panel))
}

func (size PanelSize) InitialHeight(fallback int) float32 {
	if size.Height > 0 {
		return size.Height
	}
	return size.ClampHeight(float32(fallback))
}

func (size PanelSize) CardHeight() float32 {
	if size.DynamicHeight {
		return 0
	}
	if size.Stable || size.Bounded() {
		return size.InitialHeight(DefaultPanelHeight)
	}
	return size.Height
}

func (size PanelSize) Content(panel *bar.Node) *bar.Node {
	if panel == nil {
		return nil
	}
	stripBackdrop := hasPanelBackdropProps(panel.Props)
	if !size.DynamicHeight && !size.Bounded() && !stripBackdrop {
		return panel
	}
	content := *panel
	content.Props = maps.Clone(panel.Props)
	if size.DynamicHeight || size.Bounded() {
		delete(content.Props, "minHeight")
		delete(content.Props, "maxHeight")
	}
	if size.DynamicHeight {
		if PropBool(content.Props, "fill", false) {
			content.Props["fillWidth"] = true
		}
		delete(content.Props, "fill")
		delete(content.Props, "fillHeight")
		delete(content.Props, "grow")
	}
	if stripBackdrop {
		stripPanelBackdropProps(content.Props)
	}
	return &content
}

func (size PanelSize) ClampHeight(height float32) float32 {
	if size.MaxHeight > 0 {
		height = min(height, size.MaxHeight)
	}
	return max(size.MinHeight, height)
}

func PanelSizing(snap bar.Snapshot) PanelSize {
	panel := snap.Panel
	size := NodeSizing(panel)
	if panel == nil || size.Stable || size.Height > 0 || size.DynamicHeight || size.Bounded() {
		return size
	}
	grow, _ := PropFloat(panel.Props, "grow")
	if PropBool(panel.Props, "dynamicHeight", true) && !NodeFillsHeight(panel) && grow <= 0 && !HasScrollNode(panel) {
		size.DynamicHeight = true
		size.MaxHeight = DefaultPanelHeight
	}
	return size
}

func NodeSizing(node *bar.Node) PanelSize {
	if node == nil {
		return PanelSize{}
	}
	props := node.Props
	dimensions := controlmodel.DimensionsFromProps(props)
	positive := func(key string) float32 {
		value, ok := PropFloat(props, key)
		if !ok || !(value > 0) || math.IsInf(float64(value), 0) {
			return 0
		}
		return value
	}
	size := PanelSize{
		Width:     positive("preferredWidth"),
		Height:    positive("preferredHeight"),
		Stable:    PropBool(props, "stableSize", false),
		MinHeight: float32(dimensions.MinHeight),
		MaxHeight: float32(dimensions.MaxHeight),
	}
	auto := props["preferredHeight"] == "auto" || size.Height == 0 && size.Bounded()
	size.DynamicHeight = !size.Stable && PropBool(props, "dynamicHeight", auto)
	if size.Height > 0 {
		size.Height = size.ClampHeight(size.Height)
	}
	return size
}

func PanelSizeHints(snap bar.Snapshot) (width, height float32, stable bool) {
	size := PanelSizing(snap)
	return size.Width, size.Height, size.Stable
}

// HasScrollNode reports whether n or any descendant is a Scroll container.
func HasScrollNode(n *bar.Node) bool {
	if n == nil {
		return false
	}
	if n.Type == "Scroll" {
		return true
	}
	for _, ch := range n.Children {
		if HasScrollNode(ch) {
			return true
		}
	}
	return false
}

// NodeFillsHeight reports whether n declares fill or fillHeight on itself.
func NodeFillsHeight(n *bar.Node) bool {
	if n == nil || n.Props == nil {
		return false
	}
	return PropBool(n.Props, "fill", false) || PropBool(n.Props, "fillHeight", false)
}

// PropFloatSlice reads either a single number or a numeric array from a VDOM prop map.
func PropFloatSlice(m map[string]any, key string) ([]float32, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	if f, ok := toFloat64(v); ok {
		return []float32{float32(f)}, true
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]float32, 0, len(arr))
	for _, it := range arr {
		if f, ok := toFloat64(it); ok {
			out = append(out, float32(f))
		}
	}
	return out, len(out) > 0
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	default:
		return 0, false
	}
}

func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
