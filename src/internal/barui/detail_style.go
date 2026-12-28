package barui

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

// Shared Detail design tokens aligned with ScriptBoard's Paper & Ink palette
// and typography scale (src/skin.go).
const (
	// Layout & spacing tokens (DIP)
	DetailCanvasPadding          float32 = 20
	DetailSectionGap             float32 = 16
	DetailGroupGap               float32 = 12
	DetailItemGap                float32 = 8
	DetailControlGap             float32 = 6
	DetailFieldLabelGap          float32 = 4
	DetailGapNone                float32 = 0
	DetailGapXS                  float32 = 4
	DetailGapSM                  float32 = 8
	DetailGapMD                  float32 = 12
	DetailGapLG                  float32 = 16
	DetailGalleryMinColWidth     float32 = 160
	DetailGalleryMinTileHeight   float32 = 72
	DetailGalleryMaxTileHeight   float32 = 380
	DetailGalleryMaxSingleHeight float32 = 440
	DetailCardMinColWidth        float32 = 200
	DetailSplitSidebarWidth      float32 = 300
	DetailSplitCollapseWidth     float32 = 680
	DetailSplitFirstMin          float32 = 180
	DetailSplitFirstMax          float32 = 520
	DetailSplitSecondMin         float32 = 260
	DetailBackBarHeight          float32 = 36
	DetailBackBarPadX            float32 = 12

	// CategoryRail & CardRail tokens (DIP)
	DetailRailWidth         float32 = 136
	DetailRailMinWidth      float32 = 88
	DetailRailMaxWidth      float32 = 280
	DetailRailCollapseWidth float32 = 640
	DetailRailSectionGap    float32 = 20
	DetailRailSpyThreshold  float32 = 36
	DetailCardRailPeek      float32 = 28
	DetailCardRailMinWidth  float32 = 100
	DetailCardRailMaxWidth  float32 = 520

	// Typography hierarchy (DIP)
	DetailFontPageTitle    float32 = 22
	DetailFontSectionTitle float32 = 15
	DetailFontBody         float32 = 14
	DetailFontControl      float32 = 12.5
	DetailFontCaption      float32 = 11.5
	DetailFontLabel        float32 = 11

	// Line heights
	DetailMarkdownLineHeight float32 = 1.6
	DetailRichTextLineHeight float32 = 1.55

	// Radii (DIP)
	DetailRadiusLightbox float32 = 14
	DetailRadiusCard     float32 = 12
	DetailRadiusMedia    float32 = 10
	DetailRadiusControl  float32 = 8
	DetailRadiusItem     float32 = 7
	DetailRadiusPill     float32 = 999

	// Interactive control sizing
	DetailControlMinHeight float32 = 32
	DetailStepperBtnSize   float32 = 28
	DetailRadioDotSize     float32 = 16
	DetailRadioInnerSize   float32 = 8
)

// DetailCanvasBG returns the Paper & Ink detail canvas background color for
// dark or light mode.
func DetailCanvasBG(dark bool) mygostyle.Color {
	if dark {
		return mygostyle.Hex("#131314")
	}
	return mygostyle.Hex("#F5F4F0")
}

// detailChromePalette centralizes dark-surface media overlay colors shared by
// Gallery, Lightbox, and Video controls.
type detailChromePalette struct {
	StageBG       mygostyle.Color
	LightboxBG    mygostyle.Color
	BackdropBG    mygostyle.Color
	ScrimBG       mygostyle.Color
	OverlayBG     mygostyle.Color
	OverlayStrong mygostyle.Color
	OverlayHover  mygostyle.Color
	OverlayBorder mygostyle.Color
	OverlaySubtle mygostyle.Color
	CaptionBG     mygostyle.Color
	Text          mygostyle.Color
	TextPrimary   mygostyle.Color
	TextMuted     mygostyle.Color
	TrackBG       mygostyle.Color
	Danger        mygostyle.Color
}

func detailChrome() detailChromePalette {
	return detailChromePalette{
		StageBG:       mygostyle.Hex("#111216"),
		LightboxBG:    mygostyle.Hex("#0E1015"),
		BackdropBG:    mygostyle.RGBA(8, 10, 14, 0.84),
		ScrimBG:       mygostyle.RGBA(8, 10, 14, 0.34),
		OverlayBG:     mygostyle.RGBA(15, 23, 42, 0.62),
		OverlayStrong: mygostyle.RGBA(15, 23, 42, 0.72),
		OverlayHover:  mygostyle.RGBA(255, 255, 255, 0.14),
		OverlayBorder: mygostyle.RGBA(255, 255, 255, 0.20),
		OverlaySubtle: mygostyle.RGBA(255, 255, 255, 0.12),
		CaptionBG:     mygostyle.RGBA(10, 12, 16, 0.74),
		Text:          mygostyle.Hex("#FFFFFF"),
		TextPrimary:   mygostyle.Hex("#F5F4F0"),
		TextMuted:     mygostyle.Hex("#C8C5BE"),
		TrackBG:       mygostyle.RGBA(255, 255, 255, 0.22),
		Danger:        mygostyle.Hex("#DC6B6B"),
	}
}

// renderDetailCaption renders a consistent title + muted caption block beneath
// media widgets (Gallery carousel, Video).
func renderDetailCaption(title, caption string, st renderState) {
	if title == "" && caption == "" {
		return
	}
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
		if title != "" {
			ui.Text(title).Style(
				mygostyle.FontSize(DetailFontControl),
				mygostyle.FontWeight(600),
				mygostyle.TextColor(st.pal.Text),
			)
		}
		if caption != "" {
			ui.Text(caption).Style(
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(st.pal.TextMuted),
				mygostyle.Wrap(true),
			)
		}
	})
}

// renderFieldHeader renders a unified form field label, optional trailing
// readout (e.g. slider value), and optional muted description.
func renderFieldHeader(label, description, trailing string, st renderState) {
	if label == "" && description == "" && trailing == "" {
		return
	}
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
		if label != "" || trailing != "" {
			ui.Row().Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Gap(DetailControlGap),
			).Children(func() {
				if label != "" {
					ui.Text(label).Style(
						mygostyle.Grow(1),
						mygostyle.Shrink(1),
						mygostyle.MinWidth(0),
						mygostyle.FontSize(DetailFontLabel),
						mygostyle.FontWeight(500),
						mygostyle.TextColor(st.pal.TextMuted),
						mygostyle.SingleLine(true),
						mygostyle.Ellipsis("…"),
					)
				}
				if trailing != "" {
					ui.Text(trailing).Style(
						mygostyle.FontSize(DetailFontLabel),
						mygostyle.FontWeight(600),
						mygostyle.FontFeatures("tnum"),
						mygostyle.TextColor(st.pal.Text),
						mygostyle.NoWrap(true),
					)
				}
			})
		}
		if description != "" {
			ui.Text(description).Style(
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(st.pal.TextMuted),
				mygostyle.Wrap(true),
			)
		}
	})
}

// fieldWrapper builds the shared outer column container for Detail/Panel form
// controls with consistent gap, width, key, and disabled dimming.
func fieldWrapper(node *bar.Node, defaultFillWidth bool) ui.Element {
	props := node.Props
	wrap := ui.Column().Style(mygostyle.Gap(DetailFieldLabelGap), mygostyle.MinWidth(0))
	if propBool(props, "fillWidth", defaultFillWidth) {
		wrap.Style(mygostyle.Width(mygostyle.Fill))
	}
	if key, ok := PropString(props, "key"); ok && key != "" {
		wrap.Key("field:" + key)
	}
	return applySizeProps(wrap, props)
}

type listDensitySpec struct {
	PadY      float32
	PadX      float32
	Gap       float32
	ThumbSize float32
	IconBox   float32
	IconSize  float32
	TitleSize float32
	SubSize   float32
	MinHeight float32
}

func densitySpecFor(raw any) listDensitySpec {
	d, _ := bar.NormalizeDensity(raw)
	switch d {
	case "compact":
		return listDensitySpec{
			PadY:      6,
			PadX:      10,
			Gap:       8,
			ThumbSize: 32,
			IconBox:   24,
			IconSize:  13,
			TitleSize: DetailFontControl,
			SubSize:   DetailFontLabel,
			MinHeight: 36,
		}
	case "comfortable":
		return listDensitySpec{
			PadY:      14,
			PadX:      14,
			Gap:       12,
			ThumbSize: 48,
			IconBox:   32,
			IconSize:  16,
			TitleSize: DetailFontBody,
			SubSize:   12,
			MinHeight: 60,
		}
	default:
		return listDensitySpec{
			PadY:      10,
			PadX:      12,
			Gap:       10,
			ThumbSize: 40,
			IconBox:   28,
			IconSize:  14,
			TitleSize: 13,
			SubSize:   DetailFontCaption,
			MinHeight: 48,
		}
	}
}

func resolveDetailGap(props map[string]any, key string, fallback float32) float32 {
	if props == nil {
		return fallback
	}
	if v, set, ok := bar.ParseGapToken(props[key]); set && ok {
		return v
	}
	return fallback
}

// ComputeResponsiveColumns calculates how many grid columns fit inside availW
// without horizontal overflow. When explicitCols > 0, it caps columns by the
// container's minimum readable column width so phone viewports collapse safely.
func ComputeResponsiveColumns(availW float32, explicitCols int, minColW float32, maxCols int, gap float32) int {
	if maxCols < 1 {
		maxCols = 6
	}
	if availW <= 0 {
		availW = 640
	}
	if minColW <= 0 {
		minColW = DetailGalleryMinColWidth
	}
	if gap < 0 {
		gap = 0
	}
	fit := int((availW + gap) / (minColW + gap))
	if fit < 1 {
		fit = 1
	}
	if fit > maxCols {
		fit = maxCols
	}
	if explicitCols > 0 {
		want := explicitCols
		if want > maxCols {
			want = maxCols
		}
		// Never exceed what fits cleanly without cramped overflow on narrow viewports.
		if want > fit {
			return fit
		}
		return want
	}
	return fit
}

// ComputeGalleryColumns calculates balanced grid columns for a Gallery of
// itemCount images inside availW. When explicitCols == 0 (auto mode), it never
// pads empty columns beyond itemCount and balances common social/editorial photo
// counts (4 -> 2x2 when 3 cols would leave an orphan; 6 and 9 -> 3-col grids
// instead of 5+1 or 4+4+1) while collapsing cleanly on narrow screens.
func ComputeGalleryColumns(availW float32, itemCount int, explicitCols int, minColW float32, maxCols int, gap float32) int {
	fit := ComputeResponsiveColumns(availW, explicitCols, minColW, maxCols, gap)
	if itemCount <= 0 {
		return fit
	}
	if explicitCols > 0 {
		return fit
	}
	if itemCount == 1 {
		return 1
	}
	if fit > itemCount {
		fit = itemCount
	}
	switch itemCount {
	case 4:
		if fit == 3 {
			return 2
		}
	case 6:
		if fit == 4 || fit == 5 {
			return 3
		}
	case 9:
		if fit == 4 || fit == 5 {
			return 3
		}
	}
	return fit
}

// resolveContainerWidth reads available layout width for responsive grids from
// RenderOptions or the active MyGo context, defaulting to 640 DIP.
func resolveContainerWidth(opts RenderOptions) float32 {
	if opts.Width > 0 {
		return opts.Width
	}
	if c := ui.Current(); c != nil {
		if w := c.Size().Get().Width; w > 0 {
			return w
		}
	}
	return 640
}

// splitGeometry is shared by the live Split and its loading silhouette.
type splitGeometry struct{ sidebar, collapse float32 }

func resolveSplitGeometry(props map[string]any) splitGeometry {
	g := splitGeometry{DetailSplitSidebarWidth, DetailSplitCollapseWidth}
	if w, ok := PropFloat(props, "sidebarWidth"); ok && w > 0 {
		g.sidebar = clampF(w, DetailSplitFirstMin, DetailSplitFirstMax)
	}
	if w, ok := PropFloat(props, "collapseWidth"); ok && w > 0 {
		g.collapse = clampF(w, 360, 1200)
	}
	return g
}
func (g splitGeometry) collapsed(w float32) bool { return w < g.collapse }
func (g splitGeometry) maxFirst(w float32) float32 {
	return min(DetailSplitFirstMax, max(DetailSplitFirstMin, w-DetailSplitSecondMin))
}
func (g splitGeometry) first(w, desired float32) float32 {
	return clampF(desired, DetailSplitFirstMin, g.maxFirst(w))
}

// CollectionGridGeometry keeps media placeholders and populated cards on the same grid.
type collectionGridGeometry struct {
	cols              int
	gap, radius, imgH float32
	showCaption       bool
}

func resolveCollectionGridGeometry(props map[string]any, availW float32) collectionGridGeometry {
	gap := resolveDetailGap(props, "gap", DetailGroupGap)
	radius := DetailRadiusMedia
	if r, ok := PropFloat(props, "radius"); ok && r >= 0 {
		radius = r
	}
	explicitCols := 0
	minColW := DetailGalleryMinColWidth
	if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
		explicitCols = int(clampF(c, 1, 6))
		minColW = 120
	}
	if mw, ok := PropFloat(props, "minColumnWidth"); ok && mw >= 60 {
		minColW = clampF(mw, 60, 600)
	}
	aspect := float32(4.0 / 3.0)
	if r, _, ok := bar.ParseAspectRatio(props["aspectRatio"]); ok && r > 0 {
		aspect = float32(r)
	}
	cols := ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gap)
	tileW := max(float32(80), (availW-gap*float32(cols-1))/float32(cols))
	return collectionGridGeometry{cols, gap, radius, clampF(tileW/aspect, 84, 380), propBool(props, "showCaption", true)}
}

func resolveCardColumns(props map[string]any, availW, gap float32) int {
	explicitCols := 0
	minColW := DetailCardMinColWidth
	if c, ok := PropFloat(props, "columns"); ok && c >= 1 {
		explicitCols = int(clampF(c, 1, 6))
		minColW = 160
	}
	if mw, ok := PropFloat(props, "minColumnWidth"); ok && mw >= 100 {
		minColW = clampF(mw, 100, 600)
	}
	return ComputeResponsiveColumns(availW, explicitCols, minColW, 6, gap)
}
func listThumbnailGeometry(props map[string]any, spec listDensitySpec) (float32, float32) {
	h := spec.ThumbSize
	if ts, ok := PropFloat(props, "thumbSize"); ok && ts >= 20 {
		h = clampF(ts, 20, 120)
	}
	aspect := float32(1)
	if r, _, ok := bar.ParseAspectRatio(props["thumbAspect"]); ok && r > 0 {
		aspect = float32(r)
	}
	return clampF(h*aspect, 20, 160), h
}

func feedThumbnailGeometry(baseH float32) (float32, float32) {
	return clampF(baseH*1.6, 60, 96), clampF(baseH*1.2, 48, 76)
}
