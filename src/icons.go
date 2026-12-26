package main

import (
	"embed"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/kubai"
)

// The icons are Lucide (ISC license, see icons/LICENSE-lucide.txt). Scripts
// name one in the "icon" field of their result; an unknown name falls back to
// a default.

//go:embed icons/*.svg
var iconFS embed.FS

const defaultIcon = "chart-line"

var iconCache = map[string]*ui.SVG{}

// userIconDirs are the folders of icons that come with plugins or were added
// by the user. They are read at run time, so a new icon needs no rebuild.
var userIconDirs []string

// setIconDirs sets the folders icons are looked up in and forgets the icons
// already read.
func setIconDirs(dirs []string) {
	userIconDirs = dirs
	iconCache = map[string]*ui.SVG{}
}

// validIconName keeps an icon name to letters, digits and hyphens, so that a
// name can never reach outside its folder.
var validIconName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// icon returns the SVG named name: a built-in one, then one from the plugin
// or user folders, else the default. It is only called on the main thread.
func icon(name string) *ui.SVG {
	if s, ok := iconCache[name]; ok {
		return s
	}
	if kubai.Has(name) {
		if svg := kubai.SVG(name, style.Hex("#181715")); svg != nil {
			iconCache[name] = svg
			return svg
		}
	} else if validIconName.MatchString(name) {
		if s := loadIcon(name); s != nil {
			iconCache[name] = s
			return s
		}
		if s := lucideByName(name); s != nil {
			iconCache[name] = s
			return s
		}
	}
	if name == defaultIcon {
		panic("missing default icon")
	}
	return icon(defaultIcon)
}

func hasIcon(name string) bool {
	if kubai.Has(name) {
		return true
	}
	if _, ok := iconCache[name]; ok {
		return true
	}
	if !validIconName.MatchString(name) {
		return false
	}
	if s := loadIcon(name); s != nil {
		iconCache[name] = s
		return true
	}
	if s := lucideByName(name); s != nil {
		iconCache[name] = s
		return true
	}
	return false
}

func widgetIcon(name string, size float32, ink style.Color) ui.Element {
	if kubai.Has(name) {
		return kubai.View(name, kubai.Options{Size: size, Color: ink})
	}
	return ui.Icon(icon(name)).Style(style.FontSize(size), style.TextColor(ink))
}

func buttonIcon(button ui.Element, name string, size float32, ink style.Color) {
	mapped := name
	switch name {
	case "refresh-cw":
		mapped = "sync"
	case "trash-2":
		mapped = "trash"
	case "maximize-2":
		mapped = "expand"
	case "panel-left":
		mapped = "panel-left-open"
	}
	if !strings.HasPrefix(mapped, "kubai:") {
		mapped = "kubai:line:" + mapped
	}
	if !kubai.InButton(button, mapped, kubai.Options{Size: size, Color: ink}) {
		widgetIcon(name, size, ink)
	}
}

func loadIcon(name string) *ui.SVG {
	if data, err := iconFS.ReadFile("icons/" + name + ".svg"); err == nil {
		return ui.MustParseSVG(data)
	}
	for _, dir := range userIconDirs {
		data, err := os.ReadFile(filepath.Join(dir, name+".svg"))
		if err != nil {
			continue
		}
		if s, err := ui.ParseSVG(data); err == nil {
			return s
		}
	}
	return nil
}
