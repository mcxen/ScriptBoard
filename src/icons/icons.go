// Package icons exposes ScriptBoard's built-in SVG and Lucide icon lookup to
// packages that cannot import the desktop main package (such as mcpsvc).
package icons

import (
	"embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/kubai"
)

//go:embed *.svg
var svgFS embed.FS

var (
	mu    sync.Mutex
	cache = map[string]*ui.SVG{}
	miss  = map[string]bool{}
)

// Lookup resolves an icon name using the same sources as the desktop icon
// loader: bundled SVGs, the Lucide table, then Kubai's line icon catalog.
// It is safe to call from any goroutine and never panics on unknown names.
func Lookup(name string) *ui.SVG {
	clean := strings.TrimSpace(name)
	clean = strings.TrimPrefix(clean, "lucide:")
	if clean == "" {
		return nil
	}
	mu.Lock()
	if svg, ok := cache[clean]; ok {
		mu.Unlock()
		return svg
	}
	if miss[clean] {
		mu.Unlock()
		return nil
	}
	mu.Unlock()

	svg := load(clean)

	mu.Lock()
	defer mu.Unlock()
	if svg != nil {
		cache[clean] = svg
	} else {
		miss[clean] = true
	}
	return svg
}

func load(clean string) *ui.SVG {
	if data, err := svgFS.ReadFile(clean + ".svg"); err == nil {
		if svg, err := ui.ParseSVG(data); err == nil {
			return svg
		}
	}
	if svg := lucideByName(clean); svg != nil {
		return svg
	}
	for _, full := range []string{"kubai:line:" + clean, "kubai:color:" + clean} {
		if kubai.Has(full) {
			if svg := kubai.SVG(full, style.Hex("#181715")); svg != nil {
				return svg
			}
		}
	}
	return nil
}
