package main

import (
	_ "embed"
	"errors"
	"sync"

	"github.com/egoist/mygo/ui"
)

// The pixel face of the Mac OS 9 skin: Fusion Pixel 12px, by TakWolf, under
// the SIL Open Font License 1.1 (src/assets/fonts). It has a 12 DIP design
// grid, so the Platinum text is drawn at its own size and stays sharp.
//
//go:embed assets/fonts/fusion-pixel-12px-proportional-zh_hans.ttf
var platinumFont []byte

var (
	platinumFontOnce sync.Once
	platinumFontErr  error
)

// ensurePlatinumFont registers the bundled 6.8 MB pixel font lazily the first
// time the Mac OS 9 skin is selected so default-skin launches never parse or
// retain its native glyph tables.
func ensurePlatinumFont() error {
	platinumFontOnce.Do(func() {
		platinumFontErr = ui.RegisterFont(platinumFont, "")
	})
	return platinumFontErr
}

// registerSkinFonts makes required startup UI faces available to Font(family).
// It is called once before the window opens; the Mac OS 9 pixel font is
// registered lazily on demand via ensurePlatinumFont.
func registerSkinFonts() error {
	var err error
	if curSkin() == skinMac9 {
		err = ensurePlatinumFont()
	}
	return errors.Join(err, loadLinuxPreviewFont())
}
