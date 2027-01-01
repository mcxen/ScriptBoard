// Package sba defines the serializable component ABI. A provider owns data and
// state; a window selects a view. Neither a window nor a view owns a provider.
package sba

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"
)

const Version = 1
const Format = "scriptboard.package"
const ModelFile = "component.ir.json"
const SQLiteKV = "sqlite-kv.v1"

type Provider struct {
	Adapter string `json:"adapter,omitempty"`
	Entry   string `json:"entry"`
}
type Field struct {
	Key    string `json:"key"`
	Label  string `json:"label,omitempty"`
	Suffix string `json:"suffix,omitempty"`
}

// View is a small data projection, not a general programming language. Native
// JS and BAR are opaque adapters; they retain their original dynamic views.
type View struct {
	Type   string  `json:"type"` // text, metric, stack
	Title  string  `json:"title,omitempty"`
	Fields []Field `json:"fields"`
}
type WindowBinding struct {
	View string `json:"view,omitempty"`
}
type Param struct {
	ID      string `json:"id"`
	Type    string `json:"type"` // text or number
	Label   string `json:"label,omitempty"`
	Default string `json:"default,omitempty"`
}
type Definition struct {
	IRVersion  int                        `json:"irVersion"`
	Provider   Provider                   `json:"provider"`
	Storage    string                     `json:"storage,omitempty"`
	Params     []Param                    `json:"params,omitempty"`
	Views      map[string]View            `json:"views,omitempty"`
	Windows    map[string]WindowBinding   `json:"windows,omitempty"`
	Requires   []string                   `json:"requires,omitempty"`
	Extensions map[string]json.RawMessage `json:"extensions,omitempty"`
}

var WindowOrder = []string{"home", "menuBar", "panel", "desktop", "dock", "detail"}

// WindowSet is the installed projection of an explicit IR. An empty set
// leaves native adapters in control of their dynamic views and fallbacks.
type WindowSet string

func (w WindowSet) Allows(key string) bool {
	if w == "" {
		return true
	}
	if key == "menubar" {
		key = "menuBar"
	}
	for name := range strings.FieldsSeq(string(w)) {
		if name == key {
			return true
		}
	}
	return false
}

func (d Definition) WindowSet() WindowSet {
	return WindowSet(strings.Join(d.WindowNames(), " "))
}

func Native(adapter, entry string) Definition {
	return Definition{IRVersion: Version, Provider: Provider{Adapter: adapter, Entry: entry}}
}

// Windows are purely presentational; the host owns availability and placement.
func (d Definition) WindowNames() []string {
	if d.Unified() && len(d.Windows) == 0 {
		return []string{"home", "menuBar", "panel", "desktop", "detail"}
	}
	var names []string
	for _, w := range WindowOrder {
		if _, ok := d.Windows[w]; ok {
			names = append(names, w)
		}
	}
	return names
}

func (d Definition) Validate() error {
	if d.IRVersion != Version {
		return fmt.Errorf("unsupported SBA IR version %d", d.IRVersion)
	}
	if !fs.ValidPath(d.Provider.Entry) || d.Provider.Entry == "." || strings.ContainsAny(d.Provider.Entry, ":\\") {
		return fmt.Errorf("invalid provider entry %q", d.Provider.Entry)
	}
	if d.Storage != "" && (d.Storage != SQLiteKV || !d.Unified() && d.Provider.Adapter != "bar" && d.Provider.Adapter != "model-js") {
		return fmt.Errorf("unsupported storage %q for provider %q", d.Storage, d.Provider.Adapter)
	}
	seen := make(map[string]bool)
	for _, r := range d.Requires {
		if seen[r] {
			return fmt.Errorf("duplicate required feature %q", r)
		}
		seen[r] = true
		if r != "windows.v1" && !(r == SQLiteKV && d.Storage == SQLiteKV) {
			return fmt.Errorf("unsupported required SBA feature %q", r)
		}
	}
	switch d.Provider.Adapter {
	case "js", "bar", "table":
		if len(d.Params)+len(d.Windows)+len(d.Views) != 0 {
			return fmt.Errorf("%s adapter declares its own UI; custom projections require the model-js adapter", d.Provider.Adapter)
		}
	case "", "sba", "model-js":
		if d.Unified() && len(d.Views) != 0 {
			return fmt.Errorf("SBA modules return their views from render(env)")
		}
		if !d.Unified() && (len(d.Windows) == 0 || len(d.Views) == 0) {
			return fmt.Errorf("model-js requires at least one window and view")
		}
		params := map[string]bool{}
		for _, p := range d.Params {
			if !validKey(p.ID) || params[p.ID] || !slices.Contains([]string{"text", "number"}, p.Type) {
				return fmt.Errorf("invalid or duplicate parameter %q", p.ID)
			}
			if p.Type == "number" && p.Default != "" {
				value, err := strconv.ParseFloat(p.Default, 64)
				if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || !json.Valid([]byte(p.Default)) {
					return fmt.Errorf("parameter %q needs a finite numeric default", p.ID)
				}
			}
			params[p.ID] = true
		}
		for win, b := range d.Windows {
			if !slices.Contains(WindowOrder, win) {
				return fmt.Errorf("unknown window %q", win)
			}
			if d.Unified() {
				if b.View != "" || win == "dock" {
					return fmt.Errorf("invalid SBA module window %q", win)
				}
				continue
			}
			if _, ok := d.Views[b.View]; !ok || b.View == "" {
				return fmt.Errorf("window %q refers to missing view %q", win, b.View)
			}
		}
		for id, v := range d.Views {
			if !validKey(id) || !slices.Contains([]string{"text", "metric", "stack"}, v.Type) || len(v.Fields) == 0 {
				return fmt.Errorf("invalid view %q", id)
			}
			if v.Type == "text" && len(v.Fields) != 1 {
				return fmt.Errorf("text view %q requires exactly one field", id)
			}
			for _, f := range v.Fields {
				if !validKey(f.Key) {
					return fmt.Errorf("invalid model field in view %q", id)
				}
			}
		}
	default:
		return fmt.Errorf("unknown SBA provider adapter %q", d.Provider.Adapter)
	}
	return nil
}

// These keys pass through JSON, XML attributes and JS object lookups.
func validKey(k string) bool {
	return k != "" && k == strings.TrimSpace(k) && !strings.ContainsAny(k, "\x00\r\n\t") && k != "__proto__"
}
