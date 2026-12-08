package main

import (
	s "github.com/egoist/mygo/style"

	"scriptboard/src/internal/colortheme"
	"scriptboard/src/internal/engine"
)

func paletteToColorTheme(p palette) colortheme.Palette {
	surf := p.card
	if surf.A == 0 || surf == s.Transparent {
		surf = colortheme.DefaultPalette(p.dark).Surface
	} else if surf.A < 255 {
		surf = colortheme.CompositeOver(surf, colortheme.DefaultPalette(p.dark).Surface)
	}
	return colortheme.Palette{
		Dark:       p.dark,
		Surface:    surf,
		SurfaceAlt: p.canvas,
		Text:       p.text,
		TextMuted:  p.muted,
		Border:     p.border,
	}
}

func adaptColor(col s.Color, role colortheme.Role, p palette) s.Color {
	return colortheme.Adapt(col, role, paletteToColorTheme(p))
}

func adaptTextColor(col s.Color, dark bool) s.Color {
	return colortheme.Adapt(col, colortheme.RoleText, colortheme.DefaultPalette(dark))
}

func adaptAccentColor(col s.Color, dark bool) s.Color {
	return colortheme.Adapt(col, colortheme.RoleAccent, colortheme.DefaultPalette(dark))
}

func parseCustomColor(raw string) (s.Color, bool) {
	col, ok := colortheme.Parse(raw)
	if !ok || col.A == 0 {
		return s.Color{}, false
	}
	return col, true
}

func parseColorRole(raw string, role colortheme.Role, p palette, fallback s.Color) s.Color {
	col, ok := parseCustomColor(raw)
	if !ok {
		return fallback
	}
	return adaptColor(col, role, p)
}

func onColor(bg s.Color) s.Color {
	return colortheme.OnColor(bg)
}

func accentFor(res engine.Result, fallback s.Color, dark bool) s.Color {
	return adaptAccentColor(accentOf(res, fallback), dark)
}
