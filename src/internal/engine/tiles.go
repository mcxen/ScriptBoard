package engine

type TileBoard struct {
	Hero      Tile         `json:"hero"`
	Items     []Tile       `json:"items,omitempty"`
	Groups    []TileGroup  `json:"groups,omitempty"`
	Shortcuts []Tile       `json:"shortcuts,omitempty"`
	Controls  []CardAction `json:"controls,omitempty"`
	Ranges    []TileRange  `json:"ranges,omitempty"`
	Filters   []TileOption `json:"filters,omitempty"`
}

// TileGroup is a named section of accessory tiles (such as a room or category).
type TileGroup struct {
	Title string `json:"title"`
	Items []Tile `json:"items,omitempty"`
}

type TileRange struct {
	Label  string     `json:"label"`
	Unit   string     `json:"unit"`
	Icon   string     `json:"icon,omitempty"`
	Min    float64    `json:"min"`
	Max    float64    `json:"max"`
	Step   float64    `json:"step"`
	Value  float64    `json:"value"`
	Param  string     `json:"param"`
	Action CardAction `json:"action"`
}

type Tile struct {
	Title    string      `json:"title"`
	Value    string      `json:"value,omitempty"`
	Note     string      `json:"note,omitempty"`
	Icon     string      `json:"icon,omitempty"`
	Tone     string      `json:"tone,omitempty"`
	Progress *float64    `json:"progress,omitempty"`
	Action   *CardAction `json:"action,omitempty"`
	// Detail is a secondary action (e.g. sliders icon) shown on the tile to open
	// fine-grained controls without triggering the primary toggle action.
	Detail *CardAction `json:"detail,omitempty"`
	// State is an optional status tag: "on", "off", "offline" or "warning".
	State string `json:"state,omitempty"`
	// Options are quick preset pills (mode / speed / scene presets) shown under
	// the tile in detail and flyout-panel layouts.
	Options []TileOption `json:"options,omitempty"`
}

type TileOption struct {
	Label   string     `json:"label"`
	Checked bool       `json:"checked,omitempty"`
	Action  CardAction `json:"action"`
}
