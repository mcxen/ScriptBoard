//go:build linux && !android

package main

import (
	_ "embed"
	"os"

	"github.com/egoist/mygo/ui"
)

// Preview is opt-in; never installs a font or forces a CJK region.
//
//go:embed assets/fonts/board-sans/BoardSans.ttf
var boardSansFont []byte

var linuxPreviewReady bool

func loadLinuxPreviewFont() error {
	if os.Getenv("SCRIPTBOARD_LINUX_FONT") != "board-sans" {
		return nil
	}
	if err := ui.RegisterFont(boardSansFont, ""); err != nil {
		return err
	}
	linuxPreviewReady = true
	return nil
}

func linuxPreviewFontFamily() string {
	if linuxPreviewReady {
		return "Board Sans, system-ui"
	}
	return ""
}
