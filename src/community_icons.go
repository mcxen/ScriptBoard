package main

import (
	"fmt"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type communityIconFamily string

const (
	commFamFinance communityIconFamily = "finance"
	commFamNetwork communityIconFamily = "network"
	commFamDev     communityIconFamily = "dev"
	commFamMedia   communityIconFamily = "media"
	commFamLife    communityIconFamily = "life"
)

type commFamPalette struct {
	fg, bg, border s.Color
}

func communityFamilyPalette(fam communityIconFamily, dark bool) commFamPalette {
	switch fam {
	case commFamFinance:
		if dark {
			return commFamPalette{fg: s.Hex("#DFB062"), bg: s.RGBA(223, 176, 98, 0.15), border: s.RGBA(223, 176, 98, 0.22)}
		}
		return commFamPalette{fg: s.Hex("#8E6019"), bg: s.Hex("#F6EFE0"), border: s.RGBA(142, 96, 25, 0.16)}
	case commFamNetwork:
		if dark {
			return commFamPalette{fg: s.Hex("#75AEE6"), bg: s.RGBA(117, 174, 230, 0.15), border: s.RGBA(117, 174, 230, 0.22)}
		}
		return commFamPalette{fg: s.Hex("#23537A"), bg: s.Hex("#EBF1F6"), border: s.RGBA(35, 83, 122, 0.16)}
	case commFamDev:
		if dark {
			return commFamPalette{fg: s.Hex("#A7A5E8"), bg: s.RGBA(167, 165, 232, 0.15), border: s.RGBA(167, 165, 232, 0.22)}
		}
		return commFamPalette{fg: s.Hex("#46457F"), bg: s.Hex("#EEEDF6"), border: s.RGBA(70, 69, 127, 0.16)}
	case commFamMedia:
		if dark {
			return commFamPalette{fg: s.Hex("#6DC5A5"), bg: s.RGBA(109, 197, 165, 0.15), border: s.RGBA(109, 197, 165, 0.22)}
		}
		return commFamPalette{fg: s.Hex("#246650"), bg: s.Hex("#E9F2EE"), border: s.RGBA(36, 102, 80, 0.16)}
	default: // commFamLife
		if dark {
			return commFamPalette{fg: s.Hex("#E39589"), bg: s.RGBA(227, 149, 137, 0.15), border: s.RGBA(227, 149, 137, 0.22)}
		}
		return commFamPalette{fg: s.Hex("#93473C"), bg: s.Hex("#F6ECEA"), border: s.RGBA(147, 71, 60, 0.16)}
	}
}

func communityFamilyFromCategory(cat string) communityIconFamily {
	switch cat {
	case "finance":
		return commFamFinance
	case "network", "system":
		return commFamNetwork
	case "dev":
		return commFamDev
	default:
		return commFamLife
	}
}

type communityIconDef struct {
	fam      communityIconFamily
	innerSVG string
}

// communityIconDefs holds the 25 bespoke SF Symbols-style hierarchical duotone
// SVGs for all ScriptBoard-Market widgets (5 restrained Paper & Ink color families).
var communityIconDefs = map[string]communityIconDef{
	// Finance · 赭金
	"gold-kv": {
		fam:      commFamFinance,
		innerSVG: `<path d="M4.2 18.2h15.6a.8.8 0 0 0 .75-1.08l-1.6-4.4a1 1 0 0 0-.94-.66H5.99a1 1 0 0 0-.94.66l-1.6 4.4a.8.8 0 0 0 .75 1.08Z" fill="currentColor"/><path d="M7.9 12.2h8.2l-1.45-4.3a1 1 0 0 0-.95-.68h-3.4a1 1 0 0 0-.95.68L7.9 12.2Z" fill="currentColor" fill-opacity="0.34"/>`,
	},
	"fx-rates": {
		fam:      commFamFinance,
		innerSVG: `<rect x="3" y="4" width="18" height="16" rx="4.5" fill="currentColor" fill-opacity="0.16"/><path d="M6.8 9.2h10.4M14.2 6.5l3 2.7-3 2.7M17.2 14.8H6.8M9.8 12.1l-3 2.7 3 2.7" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"/>`,
	},
	"crypto-spot": {
		fam:      commFamFinance,
		innerSVG: `<path d="M12 3.2 18.6 12 12 15.2 5.4 12 12 3.2Z" fill="currentColor"/><path d="M12 16.5 18.4 13.3 12 20.8 5.6 13.3 12 16.5Z" fill="currentColor" fill-opacity="0.42"/>`,
	},

	// Network & System · 普鲁士蓝
	"sb-ping-bar": {
		fam:      commFamNetwork,
		innerSVG: `<rect x="3" y="4" width="18" height="16" rx="4.5" fill="currentColor" fill-opacity="0.16"/><polyline points="5.5,12.5 8.2,12.5 10.2,8.2 12.8,15.8 14.9,10.5 16.4,12.5 18.5,12.5" fill="none" stroke="currentColor" stroke-width="1.95" stroke-linecap="round" stroke-linejoin="round"/>`,
	},
	"open-slum": {
		fam:      commFamNetwork,
		innerSVG: `<rect x="4" y="4" width="7" height="7" rx="2" fill="currentColor"/><rect x="13" y="4" width="7" height="7" rx="2" fill="currentColor" fill-opacity="0.30"/><rect x="4" y="13" width="7" height="7" rx="2" fill="currentColor" fill-opacity="0.30"/><rect x="13" y="13" width="7" height="7" rx="2" fill="currentColor"/>`,
	},
	"ip-dashboard": {
		fam:      commFamNetwork,
		innerSVG: `<circle cx="12" cy="12" r="8.5" fill="currentColor" fill-opacity="0.20"/><path d="M12 3.5c2.2 0 4 3.8 4 8.5s-1.8 8.5-4 8.5-4-3.8-4-8.5 1.8-8.5 4-8.5Z" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M4 12h16" fill="none" stroke="currentColor" stroke-width="1.6"/><circle cx="17.2" cy="6.8" r="2.6" fill="currentColor"/>`,
	},
	"edge-health-glass": {
		fam:      commFamNetwork,
		innerSVG: `<path d="M12 3.4 19.2 6.2v5.2c0 4.7-3 7.9-7.2 9.3-4.2-1.4-7.2-4.6-7.2-9.3V6.2L12 3.4Z" fill="currentColor" fill-opacity="0.22"/><path d="M8.8 12.1l2.1 2.1 4.4-4.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`,
	},
	"wifi-permit": {
		fam:      commFamNetwork,
		innerSVG: `<path d="M4 9.5a11.3 11.3 0 0 1 16 0" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-opacity="0.34"/><path d="M7.4 13a6.5 6.5 0 0 1 9.2 0" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/><circle cx="12" cy="17.3" r="2.2" fill="currentColor"/>`,
	},

	// Dev & AI Quotas · 灰靛
	"magpie-quotas": {
		fam:      commFamDev,
		innerSVG: `<path d="M4.8 16.8a7.4 7.4 0 1 1 14.4 0" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-opacity="0.25"/><path d="M4.8 16.8a7.4 7.4 0 0 1 11.2-6.3" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"/><circle cx="12" cy="16.6" r="2.3" fill="currentColor"/>`,
	},
	"magpie-quotas-card": {
		fam:      commFamDev,
		innerSVG: `<rect x="3.5" y="5" width="17" height="14" rx="3.2" fill="currentColor" fill-opacity="0.18"/><rect x="6.5" y="8.8" width="7.2" height="2.4" rx="1.2" fill="currentColor"/><rect x="6.5" y="13" width="11" height="2.4" rx="1.2" fill="currentColor" fill-opacity="0.48"/>`,
	},
	"agy-resets": {
		fam:      commFamDev,
		innerSVG: `<circle cx="12" cy="12" r="8.2" fill="currentColor" fill-opacity="0.16"/><path d="M7.3 12a4.8 4.8 0 1 1 1.4 3.4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/><path d="M7.2 8.7V12h3.3" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`,
	},
	"agy-resets-card": {
		fam:      commFamDev,
		innerSVG: `<rect x="4" y="4" width="16" height="16" rx="3.8" fill="currentColor" fill-opacity="0.18"/><path d="M12 8.1a3.9 3.9 0 1 1-2.8 1.2" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/><circle cx="12" cy="12" r="1.5" fill="currentColor"/>`,
	},

	// Reading & Media · 松烟绿
	"v2ex-reader": {
		fam:      commFamMedia,
		innerSVG: `<rect x="3" y="3.5" width="18" height="17" rx="4.5" fill="currentColor" fill-opacity="0.18"/><path d="M7.2 8 11 16.3 14.8 8" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/><circle cx="17" cy="15.3" r="1.6" fill="currentColor"/>`,
	},
	"coolapk-reader": {
		fam:      commFamMedia,
		innerSVG: `<rect x="3.5" y="3.5" width="17" height="17" rx="5.2" fill="currentColor" fill-opacity="0.20"/><path d="M15.2 8.8a4.4 4.4 0 1 0 0 6.4" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"/>`,
	},
	"douban-daily-poster": {
		fam:      commFamMedia,
		innerSVG: `<rect x="4.8" y="3.5" width="14.4" height="17" rx="3" fill="currentColor" fill-opacity="0.20"/><rect x="7.8" y="6.8" width="8.4" height="6.2" rx="1.4" fill="currentColor"/><rect x="7.8" y="15" width="5.6" height="2" rx="1" fill="currentColor" fill-opacity="0.6"/>`,
	},
	"bing-wallpapers": {
		fam:      commFamMedia,
		innerSVG: `<rect x="3.5" y="4.5" width="17" height="15" rx="3.4" fill="currentColor" fill-opacity="0.20"/><circle cx="8.8" cy="9.3" r="1.8" fill="currentColor"/><path d="M4.2 17.5a2.6 2.6 0 0 0 2.1 1.3h11.4a2.6 2.6 0 0 0 2.1-1.3l-4.2-4.8a1.2 1.2 0 0 0-1.8 0l-1.9 2.1-2-2.2a1.2 1.2 0 0 0-1.8 0l-3.9 4.9Z" fill="currentColor"/>`,
	},
	"anime-trending": {
		fam:      commFamMedia,
		innerSVG: `<path d="M12.6 3.2c.8 3.2-1.8 4.8-1.8 7.3 0 1.1.8 2 1.9 2 .9 0 1.6-.6 1.9-1.5 2 1.8 2.9 3.6 2.9 5.5A5.5 5.5 0 0 1 6.5 16.5c0-3.8 2.8-6.6 6.1-13.3Z" fill="currentColor" fill-opacity="0.28"/><path d="M12.4 11.8c.4 1.6-.9 2.3-.9 3.5a2 2 0 0 0 4 0c0-1.3-.9-2.2-1.9-3.1-.1.5-.6.7-1.2-.4Z" fill="currentColor"/>`,
	},
	"anime-airing": {
		fam:      commFamMedia,
		innerSVG: `<rect x="3.8" y="5.2" width="16.4" height="14.6" rx="3.2" fill="currentColor" fill-opacity="0.20"/><rect x="3.8" y="5.2" width="16.4" height="4.4" rx="1.6" fill="currentColor" fill-opacity="0.40"/><polygon points="10.3,12 15.2,14.8 10.3,17.6" fill="currentColor"/>`,
	},

	// Life & Environment · 陶土
	"world-clock": {
		fam:      commFamLife,
		innerSVG: `<circle cx="12" cy="12" r="8.6" fill="currentColor" fill-opacity="0.20"/><path d="M12 7.2V12l3.4 2.1" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/>`,
	},
	"world-clock-map": {
		fam:      commFamLife,
		innerSVG: `<path d="M12 3.2a6.4 6.4 0 0 1 6.4 6.4c0 4.5-6.4 11.2-6.4 11.2S5.6 14.1 5.6 9.6A6.4 6.4 0 0 1 12 3.2Z" fill="currentColor" fill-opacity="0.24"/><circle cx="12" cy="9.6" r="2.7" fill="currentColor"/>`,
	},
	"weather-pastel-cards": {
		fam:      commFamLife,
		innerSVG: `<circle cx="15.2" cy="8.6" r="3.4" fill="currentColor"/><path d="M7.4 18.6h9.2a3.4 3.4 0 0 0 .35-6.78 4.6 4.6 0 0 0-8.85-1.1 3.7 3.7 0 0 0-.7 7.88Z" fill="currentColor" fill-opacity="0.34"/>`,
	},
	"sb-weather-bar": {
		fam:      commFamLife,
		innerSVG: `<path d="M9.6 13.6V6a2.4 2.4 0 0 1 4.8 0v7.6a3.9 3.9 0 1 1-4.8 0Z" fill="currentColor" fill-opacity="0.24"/><circle cx="12" cy="16.6" r="2.2" fill="currentColor"/><rect x="11.1" y="9.8" width="1.8" height="6.2" rx="0.9" fill="currentColor"/>`,
	},
	"aqi-neon": {
		fam:      commFamLife,
		innerSVG: `<circle cx="12" cy="12" r="8.4" fill="currentColor" fill-opacity="0.16"/><path d="M6.8 9.8h7.6a1.7 1.7 0 1 0-1.6-2.3M6.8 13.2h9.6a1.7 1.7 0 1 1-1.6 2.3" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"/>`,
	},
	"year-countdown": {
		fam:      commFamLife,
		innerSVG: `<path d="M7 4.5h10M7 19.5h10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/><path d="M8.2 5.2c0 3.4 3.8 4.4 3.8 6.8s-3.8 3.4-3.8 6.8h7.6c0-3.4-3.8-4.4-3.8-6.8s3.8-3.4 3.8-6.8Z" fill="currentColor" fill-opacity="0.22"/><path d="M9.4 17.6h5.2c0-1.8-1.4-2.8-2.6-3.5-1.2.7-2.6 1.7-2.6 3.5Z" fill="currentColor"/>`,
	},
	"makeup-mirror": {
		fam:      commFamLife,
		innerSVG: `<ellipse cx="12" cy="11" rx="6" ry="7.2" fill="currentColor" fill-opacity="0.22"/><path d="M9.5 8.1l1.8-1.8M9.2 11.3l3.9-3.9" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/><path d="M12 18.2v2M9 20.5h6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>`,
	},
}

var (
	communitySVGOnce sync.Once
	communitySVGs    map[string]*ui.SVG
)

func communityIconSVG(id string) (*ui.SVG, communityIconFamily, bool) {
	communitySVGOnce.Do(func() {
		communitySVGs = make(map[string]*ui.SVG, len(communityIconDefs))
		for k, def := range communityIconDefs {
			raw := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none">%s</svg>`, def.innerSVG)
			communitySVGs[k] = ui.MustParseSVG([]byte(raw))
		}
	})
	def, ok := communityIconDefs[id]
	if !ok {
		return nil, "", false
	}
	return communitySVGs[id], def.fam, true
}

// communityIconBadge renders the SF Symbols-style hierarchical duotone squircle
// badge used on Community Market cards, detail headers, and empty preview frames.
func communityIconBadge(id, fallbackIcon, kind, category string, size float32) ui.Element {
	svg, fam, hasBespoke := communityIconSVG(id)
	if !hasBespoke {
		fam = communityFamilyFromCategory(category)
		svg = icon(safeCommunityIcon(fallbackIcon, kind))
	}
	iconSize := size * 0.56
	if isMac() {
		return ui.Box().Style(
			s.Width(size), s.Height(size), s.NoShrink(true),
			s.Background(macFace), s.BorderWidth(1), s.BorderColor(macBlack),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(svg).Style(s.FontSize(iconSize), s.TextColor(macBlack))
		})
	}
	p := pal()
	fp := communityFamilyPalette(fam, p.dark)
	radius := size * 0.275
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(radius), s.NoShrink(true),
		s.Background(fp.bg), s.BorderWidth(1), s.BorderColor(fp.border),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Icon(svg).Style(s.FontSize(iconSize), s.TextColor(fp.fg))
	})
}

// communityIconInline renders just the crisp duotone icon glyph without a badge tile.
func communityIconInline(id, fallbackIcon, kind, category string, size float32) ui.Element {
	svg, fam, hasBespoke := communityIconSVG(id)
	if !hasBespoke {
		fam = communityFamilyFromCategory(category)
		svg = icon(safeCommunityIcon(fallbackIcon, kind))
	}
	ink := communityFamilyPalette(fam, pal().dark).fg
	if isMac() {
		ink = macBlack
	}
	return ui.Icon(svg).Style(s.FontSize(size), s.TextColor(ink), s.NoShrink(true))
}
