package main

import (
	"sync/atomic"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skins change the whole look of the app: colors, radius, fonts and the
// shape of cards and controls. The default skin is Paper & Ink (Apple / Swiss
// Editorial); Mac OS 9 is the gray-white, square, pixel-edged look of the
// classic Mac. The skin is global: every page follows it at once.

const (
	skinDefault = ""     // the app's own look
	skinMac9    = "mac9" // the classic Mac OS 9 look
)

var skinNames = []string{skinDefault, skinMac9}

// skin is the skin in use, set from the settings and changed on the settings
// page.
var skin atomic.Value

func init() { skin.Store(skinDefault) }

// curSkin is the skin in use.
func curSkin() string { return skin.Load().(string) }

// setSkin picks a skin. An unknown name is the default.
func setSkin(name string) {
	resolved := skinDefault
	for _, sn := range skinNames {
		if sn == name {
			resolved = name
			break
		}
	}
	if resolved == skinMac9 {
		_ = ensurePlatinumFont()
	}
	skin.Store(resolved)
	skinSig.Set(resolved)
}

// skinTokens holds the semantic Paper & Ink / Platinum design tokens for one
// appearance without any external UI-kit dependency.
type skinTokens struct {
	Dark            bool
	BgLayout        s.Color
	BgContainer     s.Color
	BgElevated      s.Color
	Border          s.Color
	BorderSecondary s.Color
	Text            s.Color
	TextSecondary   s.Color
	TextTertiary    s.Color
	TextQuaternary  s.Color
	TextLightSolid  s.Color
	Fill            s.Color
	FillSecondary   s.Color
	FillTertiary    s.Color
	FillQuaternary  s.Color
	Primary         s.Color
	PrimaryHover    s.Color
	PrimaryActive   s.Color
	PrimaryFG       s.Color
	Success         s.Color
	Warning         s.Color
	Error           s.Color
	Info            s.Color
	Selection       s.Color
	BorderRadius    float32
	FontSize        float32
}

func (t skinTokens) uiTheme() *ui.Theme {
	surface := t.BgContainer
	surfaceHover := t.FillQuaternary
	surfacePressed := t.FillTertiary
	if t.Dark {
		surfaceHover = t.FillSecondary
		surfacePressed = t.Fill
	}
	return &ui.Theme{
		Dark:            t.Dark,
		Background:      t.BgLayout,
		Surface:         surface,
		SurfaceHover:    surfaceHover,
		SurfacePressed:  surfacePressed,
		Border:          t.Border,
		Text:            t.Text,
		TextMuted:       t.TextSecondary,
		Accent:          t.Primary,
		AccentHover:     t.PrimaryHover,
		AccentPressed:   t.PrimaryActive,
		AccentText:      t.PrimaryFG,
		Danger:          t.Error,
		Warning:         t.Warning,
		Success:         t.Success,
		Selection:       t.Selection,
		Focus:           t.Primary.Alpha(0.55),
		FocusRingWidth:  2,
		FocusRingOffset: 2,
		Scrollbar:       t.TextQuaternary,
		ScrollbarWidth:  6,
		Radius:          t.BorderRadius,
		Spacing:         4,
		FontSize:        t.FontSize,
	}
}

type skinConfig struct {
	light, dark           skinTokens
	lightTheme, darkTheme *ui.Theme
}

func newSkinConfig(light, dark skinTokens) *skinConfig {
	return &skinConfig{
		light:      light,
		dark:       dark,
		lightTheme: light.uiTheme(),
		darkTheme:  dark.uiTheme(),
	}
}

func (cfg *skinConfig) tokens(dark bool) skinTokens {
	if dark {
		return cfg.dark
	}
	return cfg.light
}

func (cfg *skinConfig) theme(dark bool) *ui.Theme {
	if dark {
		return cfg.darkTheme
	}
	return cfg.lightTheme
}

// brandDefault is the app's own look: Paper & Ink (Apple / Swiss Editorial)
// with warm archival daylight paper, neutral charcoal ink in dark mode, and a
// calm Prussian ink primary accent.
var brandDefaultLight = skinTokens{
	Dark:            false,
	BgLayout:        s.Hex("#F5F4F0"),
	BgContainer:     s.Hex("#FFFFFF"),
	BgElevated:      s.Hex("#FFFFFF"),
	BorderSecondary: s.RGBA(28, 25, 23, 0.085),
	Border:          s.RGBA(28, 25, 23, 0.14),
	Text:            s.Hex("#181715"),
	TextSecondary:   s.Hex("#625F59"),
	TextTertiary:    s.Hex("#8F8B82"),
	TextQuaternary:  s.RGBA(28, 25, 23, 0.24),
	TextLightSolid:  s.Hex("#FFFFFF"),
	Fill:            s.RGBA(28, 25, 23, 0.11),
	FillSecondary:   s.RGBA(28, 25, 23, 0.08),
	FillTertiary:    s.RGBA(28, 25, 23, 0.055),
	FillQuaternary:  s.RGBA(28, 25, 23, 0.042),
	Primary:         s.Hex("#23537A"),
	PrimaryHover:    s.Hex("#1B4363"),
	PrimaryActive:   s.Hex("#15354F"),
	PrimaryFG:       s.Hex("#FFFFFF"),
	Success:         s.Hex("#1F7A5A"),
	Warning:         s.Hex("#B46914"),
	Error:           s.Hex("#C53D3D"),
	Info:            s.Hex("#23537A"),
	Selection:       s.RGBA(35, 83, 122, 0.22),
	BorderRadius:    radControl,
	FontSize:        13.5,
}

var brandDefaultDark = skinTokens{
	Dark:            true,
	BgLayout:        s.Hex("#131314"),
	BgContainer:     s.Hex("#1C1C1F"),
	BgElevated:      s.Hex("#242428"),
	BorderSecondary: s.RGBA(255, 255, 255, 0.075),
	Border:          s.RGBA(255, 255, 255, 0.13),
	Text:            s.Hex("#F0EFEA"),
	TextSecondary:   s.Hex("#9D9A93"),
	TextTertiary:    s.Hex("#6E6B65"),
	TextQuaternary:  s.RGBA(255, 255, 255, 0.22),
	TextLightSolid:  s.Hex("#FFFFFF"),
	Fill:            s.RGBA(255, 255, 255, 0.16),
	FillSecondary:   s.RGBA(255, 255, 255, 0.11),
	FillTertiary:    s.RGBA(255, 255, 255, 0.075),
	FillQuaternary:  s.RGBA(255, 255, 255, 0.048),
	Primary:         s.Hex("#3F76AD"),
	PrimaryHover:    s.Hex("#5187BE"),
	PrimaryActive:   s.Hex("#326394"),
	PrimaryFG:       s.Hex("#FFFFFF"),
	Success:         s.Hex("#4AA884"),
	Warning:         s.Hex("#D99B43"),
	Error:           s.Hex("#DC6B6B"),
	Info:            s.Hex("#3F76AD"),
	Selection:       s.RGBA(63, 118, 173, 0.30),
	BorderRadius:    radControl,
	FontSize:        13.5,
}

var brandDefault = newSkinConfig(brandDefaultLight, brandDefaultDark)

const (
	accentPrussian = ""
	accentIndigo   = "indigo"
	accentEmerald  = "emerald"
	accentAmber    = "amber"
	accentCoral    = "coral"
	accentInk      = "ink"
)

type accentPreset struct {
	key         string
	label       string
	light       s.Color
	lightHover  s.Color
	lightActive s.Color
	lightFG     s.Color
	dark        s.Color
	darkHover   s.Color
	darkActive  s.Color
	darkFG      s.Color
}

var accentPresets = []accentPreset{
	{
		key: accentPrussian, label: "普鲁士蓝",
		light: s.Hex("#23537A"), lightHover: s.Hex("#1B4363"), lightActive: s.Hex("#15354F"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#3F76AD"), darkHover: s.Hex("#5187BE"), darkActive: s.Hex("#326394"), darkFG: s.Hex("#FFFFFF"),
	},
	{
		key: accentIndigo, label: "深靛蓝",
		light: s.Hex("#3B49B8"), lightHover: s.Hex("#2F3B99"), lightActive: s.Hex("#252F7D"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#6C7CEB"), darkHover: s.Hex("#8290F2"), darkActive: s.Hex("#5968D8"), darkFG: s.Hex("#FFFFFF"),
	},
	{
		key: accentEmerald, label: "松石绿",
		light: s.Hex("#1F7A5A"), lightHover: s.Hex("#186248"), lightActive: s.Hex("#124C37"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#2E8565"), darkHover: s.Hex("#3A9774"), darkActive: s.Hex("#246D52"), darkFG: s.Hex("#FFFFFF"),
	},
	{
		key: accentAmber, label: "琥珀棕",
		light: s.Hex("#9C570F"), lightHover: s.Hex("#82470B"), lightActive: s.Hex("#693908"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#D48C32"), darkHover: s.Hex("#E09B45"), darkActive: s.Hex("#BC7822"), darkFG: s.Hex("#181715"),
	},
	{
		key: accentCoral, label: "陶土红",
		light: s.Hex("#B54332"), lightHover: s.Hex("#973628"), lightActive: s.Hex("#7D2B20"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#CE5E4D"), darkHover: s.Hex("#DC7161"), darkActive: s.Hex("#B84C3C"), darkFG: s.Hex("#FFFFFF"),
	},
	{
		key: accentInk, label: "纯墨黑",
		light: s.Hex("#181715"), lightHover: s.Hex("#2C2A26"), lightActive: s.Hex("#0E0D0C"), lightFG: s.Hex("#FFFFFF"),
		dark: s.Hex("#EAE8E3"), darkHover: s.Hex("#F5F4F0"), darkActive: s.Hex("#D5D2CB"), darkFG: s.Hex("#181715"),
	},
}

var accentColorVal atomic.Value

func init() { accentColorVal.Store(accentPrussian) }

func normalizeAccentColor(name string) string {
	for _, ap := range accentPresets {
		if ap.key == name {
			return ap.key
		}
	}
	return accentPrussian
}

func curAccentColor() string { return accentColorVal.Load().(string) }

func setAccentColor(name string) {
	resolved := normalizeAccentColor(name)
	accentColorVal.Store(resolved)
	accentSig.Set(resolved)
}

func accentPresetFor(name string) accentPreset {
	resolved := normalizeAccentColor(name)
	for _, ap := range accentPresets {
		if ap.key == resolved {
			return ap
		}
	}
	return accentPresets[0]
}

// brandMac9 is the Mac OS 9 look. It is a light look: the dark appearance uses
// the same colors, so a dark system does not turn the classic Mac dark.
var brandMac9 = func() *skinConfig {
	t := skinTokens{
		Dark:            false,
		BgLayout:        s.Hex("#CCCCCC"),
		BgContainer:     s.Hex("#EEEEEE"),
		BgElevated:      s.Hex("#FFFFFF"),
		BorderSecondary: s.Hex("#888888"),
		Border:          s.Hex("#555555"),
		Text:            s.Hex("#111111"),
		TextSecondary:   s.Hex("#444444"),
		TextTertiary:    s.Hex("#777777"),
		TextQuaternary:  s.Hex("#888888"),
		TextLightSolid:  s.Hex("#FFFFFF"),
		Fill:            s.Hex("#CCCCCC"),
		FillSecondary:   s.Hex("#D8D8D8"),
		FillTertiary:    s.Hex("#DDDDDD"),
		FillQuaternary:  s.Hex("#EEEEEE"),
		Primary:         s.Hex("#3D4E80"),
		PrimaryHover:    s.Hex("#34446E"),
		PrimaryActive:   s.Hex("#2B3A5F"),
		PrimaryFG:       s.Hex("#FFFFFF"),
		Success:         s.Hex("#1F7A5A"),
		Warning:         s.Hex("#B46914"),
		Error:           s.Hex("#C53D3D"),
		Info:            s.Hex("#3D4E80"),
		Selection:       s.Hex("#CCCCFF"),
		BorderRadius:    0,
		FontSize:        12,
	}
	return newSkinConfig(t, t)
}()

// brandDefaultConfigs holds Paper & Ink skinConfig variants keyed by accent color.
var brandDefaultConfigs = func() map[string]*skinConfig {
	out := make(map[string]*skinConfig, len(accentPresets))
	for _, ap := range accentPresets {
		light := brandDefaultLight
		light.Primary = ap.light
		light.PrimaryHover = ap.lightHover
		light.PrimaryActive = ap.lightActive
		light.PrimaryFG = ap.lightFG
		light.Info = ap.light
		light.Selection = ap.light.Alpha(0.22)

		dark := brandDefaultDark
		dark.Primary = ap.dark
		dark.PrimaryHover = ap.darkHover
		dark.PrimaryActive = ap.darkActive
		dark.PrimaryFG = ap.darkFG
		dark.Info = ap.dark
		dark.Selection = ap.dark.Alpha(0.30)

		out[ap.key] = newSkinConfig(light, dark)
	}
	return out
}()

// brandFor is the skin config of a skin name and active accent color.
func brandFor(name string) *skinConfig {
	if name == skinMac9 {
		return brandMac9
	}
	if cfg, ok := brandDefaultConfigs[curAccentColor()]; ok {
		return cfg
	}
	return brandDefault
}

// activeTokens returns the resolved skinTokens for the active window context.
func activeTokens() skinTokens {
	c := ui.Current()
	if curSkin() == skinMac9 {
		return brandMac9.tokens(false)
	}
	if c != nil && c.Theme() != nil {
		return brandFor(curSkin()).tokens(c.Theme().Dark)
	}
	dark := false
	switch curThemeMode() {
	case themeDark:
		dark = true
	case themeSystem:
		dark = mygo.Theme.IsDark()
	}
	return brandFor(curSkin()).tokens(dark)
}

// Appearances: the system's, or one of the two forced.
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

// themeModes are the appearance choices, in the order of the settings row.
var themeModes = []string{themeSystem, themeLight, themeDark}

var themeMode atomic.Value

func init() { themeMode.Store(themeSystem) }

// curThemeMode is the appearance in use.
func curThemeMode() string { return themeMode.Load().(string) }

// setThemeMode picks an appearance. An unknown name follows the system.
func setThemeMode(name string) {
	resolved := themeSystem
	switch name {
	case themeLight, themeDark:
		resolved = name
	}
	themeMode.Store(resolved)
	themeModeSig.Set(resolved)
}

// applySkin makes the window use the skin's theme in the appearance chosen:
// the system's unless the user forced light or dark.
func applySkin() {
	c := ui.Current()
	if c == nil {
		return
	}
	sk := curSkin()
	setTypeScale(sk == skinMac9)
	cfg := brandFor(sk)
	if sk == skinMac9 {
		c.SetTheme(cfg.theme(false))
		return
	}
	switch curThemeMode() {
	case themeLight:
		c.SetTheme(cfg.theme(false))
	case themeDark:
		c.SetTheme(cfg.theme(true))
	default:
		c.SetThemes(cfg.lightTheme, cfg.darkTheme)
	}
}

func nativeThemeSource() mygo.ThemeSource {
	if curSkin() == skinMac9 {
		return mygo.ThemeLight
	}
	switch curThemeMode() {
	case themeLight:
		return mygo.ThemeLight
	case themeDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

func applyNativeThemeSource() {
	want := nativeThemeSource()
	if mygo.Theme.Source() != want {
		mygo.Theme.SetSource(want)
	}
}

// skinFont is the font family of the skin's text, as s.Font takes it;
// The default skin honors the system font unless an optional Linux face is ready.
func skinFont() string {
	if curSkin() == skinMac9 {
		// The bundled pixel face is Platinum's own (Fusion Pixel 12px, OFL);
		// Geneva and the system's face follow if it is not registered.
		return "Fusion Pixel 12px Prop zh-Hans, Geneva, system-ui"
	}
	return linuxPreviewFontFamily()
}

// skinBackground paints the page's background: a gray-white gradient for the
// Mac OS 9 skin, the layout color otherwise.
func skinBackground(el ui.Element) ui.Element {
	c := ui.Current()
	if f := skinFont(); f != "" {
		el = el.Style(s.Font(f))
	}
	if isMac() {
		return macDesktop(el)
	}
	if c != nil && c.Vibrancy().Get() {
		return el
	}
	return el.Style(s.Background(pal().sidebar))
}

// skinCard is a card of the skin: a crisp Paper & Ink surface with whisper-light
// paper elevation by default, or a square beveled panel in Mac OS 9.
func skinCard() ui.Element {
	if isMac() {
		return macBevel(ui.Column().Style(s.Radius(0), s.Background(macPanel)), false)
	}
	p := pal()
	sh := s.RGBA(28, 25, 23, 0.035)
	if p.dark {
		sh = s.RGBA(0, 0, 0, 0.18)
	}
	return ui.Column().Style(
		s.Radius(radCard),
		s.Background(p.card),
		s.BorderWidth(1),
		s.BorderColor(p.border),
		s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: sh}),
	)
}

// setTypeScale sets the type sizes of the skin. The default has the app's
// scale. Mac OS 9 uses its 12 DIP pixel grid for all text, and 24 for the
// counts: the pixel font has no other sizes that stay sharp.
func setTypeScale(mac bool) {
	if mac {
		fsTitle, fsHeading, fsBody, fsSmall, fsTiny = 12, 12, 12, 12, 12
		fsCaption, fsLabel, fsSubtitle, fsEmphasis, fsBodyLarge, fsCount = 12, 12, 12, 12, 12, 24
		return
	}
	fsTitle, fsHeading, fsBody, fsSmall, fsTiny = 22, 15, 13.5, 12, 11
	fsCaption, fsLabel, fsSubtitle, fsEmphasis, fsBodyLarge, fsCount = 12, 12, 18, 15, 14, 20
}

func init() { setTypeScale(false) }
