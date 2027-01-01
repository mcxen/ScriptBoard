package main

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// Local Lucide icon helpers replacing the external lobe-mygo/pkg/lucide
// dependency so ScriptBoard has zero pre-1.0 third-party UI dependencies.

const (
	lucideSVGOpen  = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`
	lucideSVGClose = `</svg>`
)

var (
	lucideMu    sync.Mutex
	lucideCache = map[string]*ui.SVG{}
)

func loadLucide(name, shapes string) *ui.SVG {
	lucideMu.Lock()
	defer lucideMu.Unlock()
	if svg, ok := lucideCache[name]; ok {
		return svg
	}
	svg := ui.MustParseSVG([]byte(lucideSVGOpen + shapes + lucideSVGClose))
	lucideCache[name] = svg
	return svg
}

func lucideChevronDown() *ui.SVG {
	return loadLucide("chevron-down", `<path d="m6 9 6 6 6-6"/>`)
}

func lucideExternalLink() *ui.SVG {
	return loadLucide("external-link", `<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`)
}

func lucideFilePlus2() *ui.SVG {
	return loadLucide("file-plus-2", `<path d="M11.35 22H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.706.706l3.588 3.588A2.4 2.4 0 0 1 20 8v5.35"/><path d="M14 2v5a1 1 0 0 0 1 1h5"/><path d="M14 19h6"/><path d="M17 16v6"/>`)
}

func lucideFolderPlus() *ui.SVG {
	return loadLucide("folder-plus", `<path d="M12 10v6"/><path d="M9 13h6"/><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
}

func lucideMoon() *ui.SVG {
	return loadLucide("moon", `<path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401"/>`)
}

func lucideMoreHorizontal() *ui.SVG {
	return loadLucide("more-horizontal", `<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`)
}

func lucideShare2() *ui.SVG {
	return loadLucide("share-2", `<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><line x1="8.59" x2="15.42" y1="13.51" y2="17.49"/><line x1="15.41" x2="8.59" y1="6.51" y2="10.49"/>`)
}

func lucideSun() *ui.SVG {
	return loadLucide("sun", `<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>`)
}

func lucideWifi() *ui.SVG {
	return loadLucide("wifi", `<path d="M12 20h.01"/><path d="M2 8.82a15 15 0 0 1 20 0"/><path d="M5 12.859a10 10 0 0 1 14 0"/><path d="M8.5 16.429a5 5 0 0 1 7 0"/>`)
}

func lucideWifiOff() *ui.SVG {
	return loadLucide("wifi-off", `<path d="M12 20h.01"/><path d="M8.5 16.429a5 5 0 0 1 7 0"/><path d="M5 12.859a10 10 0 0 1 5.17-2.69"/><path d="M19 12.859a10 10 0 0 0-2.007-1.523"/><path d="M2 8.82a15 15 0 0 1 4.177-2.643"/><path d="M22 8.82a15 15 0 0 0-11.288-3.764"/><path d="m2 2 20 20"/>`)
}

func lucideList() *ui.SVG {
	return loadLucide("list", `<path d="M3 12h.01"/><path d="M3 18h.01"/><path d="M3 6h.01"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M8 6h13"/>`)
}

func lucideTable2() *ui.SVG {
	return loadLucide("table-2", `<path d="M9 3H5a2 2 0 0 0-2 2v4m6-6h10a2 2 0 0 1 2 2v4M9 3v18m0 0h10a2 2 0 0 0 2-2V9M9 21H5a2 2 0 0 1-2-2V9m0 0h18"/>`)
}

func lucideBraces() *ui.SVG {
	return loadLucide("braces", `<path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5c0 1.1.9 2 2 2h1"/><path d="M16 21h1a2 2 0 0 0 2-2v-5c0-1.1.9-2 2-2a2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1"/>`)
}

func lucideTerminal() *ui.SVG {
	return loadLucide("terminal", `<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>`)
}

func lucideEye() *ui.SVG {
	return loadLucide("eye", `<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>`)
}

func lucideDatabase() *ui.SVG {
	return loadLucide("database", `<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5V19A9 3 0 0 0 21 19V5"/><path d="M3 12A9 3 0 0 0 21 12"/>`)
}

func lucideRadio() *ui.SVG {
	return loadLucide("radio", `<path d="M4.9 19.1C1 15.2 1 8.8 4.9 4.9"/><path d="M7.8 16.2c-2.3-2.3-2.3-6.1 0-8.5"/><circle cx="12" cy="12" r="2"/><path d="M16.2 7.8c2.3 2.3 2.3 6.1 0 8.5"/><path d="M19.1 4.9C23 8.8 23 15.1 19.1 19"/>`)
}

func lucideChevronUp() *ui.SVG {
	return loadLucide("chevron-up", `<path d="m18 15-6-6-6 6"/>`)
}

func lucideChevronLeft() *ui.SVG {
	return loadLucide("chevron-left", `<path d="m15 18-6-6 6-6"/>`)
}

func lucideCheck() *ui.SVG {
	return loadLucide("check", `<path d="M20 6 9 17l-5-5"/>`)
}

func lucideCircleAlert() *ui.SVG {
	return loadLucide("circle-alert", `<circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/>`)
}

func lucideSearch() *ui.SVG {
	return loadLucide("search", `<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
}

func lucideShieldAlert() *ui.SVG {
	return loadLucide("shield-alert", `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="M12 8v4"/><path d="M12 16h.01"/>`)
}

func lucideCode2() *ui.SVG {
	return loadLucide("code-2", `<path d="m18 16 4-4-4-4"/><path d="m6 8-4 4 4 4"/><path d="m14.5 4-5 16"/>`)
}

func lucidePower() *ui.SVG {
	return loadLucide("power", `<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>`)
}

func lucideArrowUpCircle() *ui.SVG {
	return loadLucide("arrow-up-circle", `<circle cx="12" cy="12" r="10"/><path d="m16 12-4-4-4 4"/><path d="M12 16V8"/>`)
}

func lucideChevronsUpDown() *ui.SVG {
	return loadLucide("chevrons-up-down", `<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`)
}

func lucideChevronsDownUp() *ui.SVG {
	return loadLucide("chevrons-down-up", `<path d="m7 20 5-5 5 5"/><path d="m7 4 5 5 5-5"/>`)
}

// lucideByName returns a built-in local Lucide SVG by icon name, or nil if unknown.
func lucideByName(name string) *ui.SVG {
	switch name {
	case "sliders-horizontal":
		return loadLucide(name, `<line x1="21" x2="14" y1="4" y2="4"/><line x1="10" x2="3" y1="4" y2="4"/><line x1="21" x2="12" y1="12" y2="12"/><line x1="8" x2="3" y1="12" y2="12"/><line x1="21" x2="16" y1="20" y2="20"/><line x1="12" x2="3" y1="20" y2="20"/><line x1="14" x2="14" y1="2" y2="6"/><line x1="8" x2="8" y1="10" y2="14"/><line x1="16" x2="16" y1="18" y2="22"/>`)
	case "fan":
		return loadLucide(name, `<path d="M10.827 16.379a6.082 6.082 0 0 1-8.618-7.002l5.412 1.45a6.082 6.082 0 0 1 7.002-8.618l-1.45 5.412a6.082 6.082 0 0 1 8.618 7.002l-5.412-1.45a6.082 6.082 0 0 1-7.002 8.618l1.45-5.412Z"/><circle cx="12" cy="12" r="2"/>`)
	case "lightbulb":
		return loadLucide(name, `<path d="M9 17c0-4-4-4-4-9a7 7 0 0 1 14 0c0 5-4 5-4 9H9Zm0 3h6m-5 3h4"/>`)
	case "plug":
		return loadLucide(name, `<path d="M9 2v6m6-6v6M5 8h14M6 8v3a6 6 0 0 0 12 0V8m-6 9v5"/>`)
	case "speaker":
		return loadLucide(name, `<rect x="5" y="2" width="14" height="20" rx="3"/><circle cx="12" cy="14" r="4"/><path d="M12 6h.01"/>`)
	case "lamp":
		return loadLucide(name, `<path d="M8 3h8l4 10H4L8 3Zm4 10v8m-5 0h10m0-8v4"/>`)
	case "snowflake":
		return loadLucide(name, `<path d="M12 2v20M3.34 7l17.32 10M3.34 17 20.66 7M9 4l3 3 3-3M9 20l3-3 3 3M4 10l4-.5L7 5.5m10 13-1-4 4-.5M4 14l4 .5-1 4m10-13-1 4 4 .5"/>`)
	case "chevron-down":
		return lucideChevronDown()
	case "chevron-up":
		return lucideChevronUp()
	case "chevron-left":
		return lucideChevronLeft()
	case "chevrons-up-down":
		return lucideChevronsUpDown()
	case "chevrons-down-up":
		return lucideChevronsDownUp()
	case "check":
		return lucideCheck()
	case "circle-alert":
		return lucideCircleAlert()
	case "search":
		return lucideSearch()
	case "shield-alert":
		return lucideShieldAlert()
	case "code-2":
		return lucideCode2()
	case "power":
		return lucidePower()
	case "arrow-up-circle":
		return lucideArrowUpCircle()
	case "wifi":
		return lucideWifi()
	case "wifi-off":
		return lucideWifiOff()
	case "terminal":
		return lucideTerminal()
	case "database":
		return lucideDatabase()
	case "radio":
		return lucideRadio()
	case "external-link":
		return lucideExternalLink()
	case "list":
		return lucideList()
	case "table-2":
		return lucideTable2()
	case "braces":
		return lucideBraces()
	case "eye":
		return lucideEye()
	case "more-horizontal":
		return lucideMoreHorizontal()
	case "share-2":
		return lucideShare2()
	case "moon":
		return lucideMoon()
	case "sun":
		return lucideSun()
	}
	return nil
}
