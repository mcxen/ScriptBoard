// Package store keeps ScriptBoard's data in one JSON file: the scripts, the
// recorded values and the settings. Every change is written at once, through
// a temporary file, so a crash never leaves half a file behind.
package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/feed"
	"scriptboard/src/internal/sba"
)

// Where a script came from.
const (
	// OriginBuiltin: it ships with the app.
	OriginBuiltin = "builtin"
	// OriginCommunity: it was downloaded from the community.
	OriginCommunity = "community"
	// OriginPlugin: it is a local plugin, kept in the plugin folder.
	OriginPlugin = "plugin"
	// OriginUser: the user wrote, copied or imported it.
	OriginUser = "user"
)

// Script is a user's script as stored.
type Script struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
	// Home is an import/default hint and a read compatibility projection. The
	// installed value belongs only to ComponentConfig.Home.Visible.
	Home bool `json:"home,omitempty"`
	// Origin is where the script came from: one of the Origin constants. It is
	// empty on a script saved before origins existed; the app works it out.
	Origin string `json:"origin,omitempty"`
	// CommunityID is the id the script has in the community, for one that was
	// downloaded from it.
	CommunityID        string `json:"communityID,omitempty"`
	CommunityPlatforms string `json:"communityPlatforms,omitempty"`
	CommunityMenuOnly  bool   `json:"communityMenuOnly,omitempty"`
	CommunityVersion   string `json:"communityVersion,omitempty"`
	CommunitySHA256    string `json:"communitySHA256,omitempty"`
	CommunityUpdatedAt int64  `json:"communityUpdatedAt,omitempty"`
	// Position is where a plugin's card sits on the home page (1 is first), and
	// Size its default size (mini, small, medium, large, wide); both come from the
	// plugin's manifest.
	Position int    `json:"position,omitempty"`
	Size     string `json:"size,omitempty"`
	// Kind is what the plugin is: "" a script, KindTable a data table.
	Kind string `json:"kind,omitempty"`
	// Table is the data of a data table, which has no source.
	Table *Table `json:"table,omitempty"`
	// Optional references to authored SBA releases, not editable source or placement state.
	SBAWindows  sba.WindowSet `json:"sbaWindows,omitempty"`
	SBAPrimary  string        `json:"sbaPrimary,omitempty"`
	SBAPackage  string        `json:"sbaPackage,omitempty"`
	SBAPrevious string        `json:"sbaPrevious,omitempty"`
	SBASQLite   bool          `json:"sbaSQLite,omitempty"` // Derived from the installed definition, never a user setting.
}

// KindTable is the Kind of a data-table plugin: rows the user types in or
// imports, shown as a table, a chart and a card.
const KindTable = "table"

// KindBar selects the interactive runtime shared by SBA modules and legacy XML.
const KindBar = "bar"

// Table is the rows of a data table. A table with a Metric is a view of a
// recorded series (weight, gold) and keeps its rows there, not here.
type Table struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	// Metric binds the table to the series recorded under that name, so that
	// what is typed here is what the cards of that metric show.
	Metric string `json:"metric,omitempty"`
}

// IsTable reports whether the plugin is a data table.
func (s Script) IsTable() bool { return s.Kind == KindTable }

// IsBar reports whether the entry is a .bar XML component.
func (s Script) IsBar() bool { return s.Kind == KindBar }

// Clone copies the table, so that editing the copy leaves the original alone.
func (t *Table) Clone() *Table {
	if t == nil {
		return nil
	}
	c := &Table{Metric: t.Metric}
	if t.Columns != nil {
		c.Columns = append([]string{}, t.Columns...)
	}
	if t.Rows != nil {
		c.Rows = make([][]string, len(t.Rows))
		for i, r := range t.Rows {
			c.Rows[i] = append([]string(nil), r...)
		}
	}
	return c
}

// own returns the script with a table of its own, so that what a caller does
// to it does not reach the store.
func (s Script) own() Script {
	s.Table = s.Table.Clone()
	return s
}

// Settings are the app's settings.
type Settings struct {
	// Components owns every component's surface choices and parameters, independent of
	// its source language. Treat returned snapshots as immutable; use UpdateComponent.
	Components map[string]ComponentConfig `json:"components,omitempty"`
	// Dirty IDs are local to a settings snapshot, never serialized. On commit only
	// these entries replace the store's latest configs, preserving concurrent imports.
	componentChanges map[string]bool

	// WeightUnit is "kg" or "斤".
	WeightUnit string `json:"weightUnit"`
	// Lang is "zh", "en", "ja", "ru", or "" to follow the language of the computer.
	Lang string `json:"lang"`
	// Skin is the look of the app: "" the default, "mac9" Mac OS 9.
	Skin string `json:"skin"`
	// ThemeMode is the appearance: "" or "system" follows the system, "light"
	// and "dark" force one.
	ThemeMode string `json:"themeMode"`
	// ContentWidth is how wide a page's content may be: "" (auto: data pages fill
	// the window, text pages keep a reading width), "comfortable", "wide" or
	// "full".
	ContentWidth string `json:"contentWidth"`
	// SidebarCollapsed folds the sidebar into a narrow rail of icons.
	SidebarCollapsed bool `json:"sidebarCollapsed"`
	// FloatingBar controls the always-on-top desktop status capsule (nil = auto:
	// enabled on Windows and Linux where system trays do not show text titles, off on macOS).
	FloatingBar      *bool `json:"floatingBar,omitempty"`
	FloatingBarX     int   `json:"floatingBarX,omitempty"`
	FloatingBarY     int   `json:"floatingBarY,omitempty"`
	FloatingBarHasXY bool  `json:"floatingBarHasXY,omitempty"`
	// Grants are the sensitive features (files, exec, key) the user allowed,
	// by script id. A script that is not built in uses none without one.
	Grants map[string][]string `json:"grants"`
	// UpdateSource is where updates come from: "" automatic (the tvv.tw
	// mirror for Chinese, GitHub otherwise), "github" or "tvv".
	UpdateSource string `json:"updateSource"`
	// BetaUpdates defaults to the channel of the installed build.
	BetaUpdates *bool `json:"betaUpdates,omitempty"`
	// AllowExec lets a data source run a local program (the exec protocol).
	// Off until the user turns it on.
	AllowExec bool `json:"allowExec"`
	// Offline stops network requests; scripts show their sample data.
	Offline bool `json:"offline"`
	// RemindAt is the daily reminder time, "HH:MM". Not wired to
	// notifications yet.
	RemindAt string `json:"remindAt"`
	// CommunityURL is the address of the community Worker, without a slash at
	// the end. Empty means the community is not set up.
	CommunityURL string `json:"communityURL"`
	// Username and Token are the login of the community account. The token is
	// kept in this file on this computer only.
	Username string `json:"username"`
	Token    string `json:"token"`
	// MCP is the Model Context Protocol server the app runs for assistants.
	MCP MCPSettings `json:"mcp"`
	// Fabric is the local SB Data Fabric & Routing Gateway (/v1/data, /v1/pipelines, /v1/chat/completions).
	Fabric FabricSettings `json:"fabric,omitempty"`
	// Usage holds the key and the budgets of each AI usage provider, by ID.
	Usage map[string]UsageConfig `json:"usage"`
	// CardScale scales the home cards and their icons, from about 0.7 to 1.6.
	CardScale float64 `json:"cardScale"`
	// HomeViews holds page descriptors, not component placement lists. ViewLayout
	// projects current membership, ranks, and preset boxes from Components.
	// AccentColor picks the Paper & Ink accent palette: "" / "prussian" (default),
	// "indigo", "emerald", "amber", "coral", or "ink".
	AccentColor string `json:"accentColor,omitempty"`
	// Onboarded records whether the user finished or dismissed first-run setup.
	Onboarded         bool       `json:"onboarded,omitempty"`
	HomeViews         []HomeView `json:"homeViews,omitempty"`
	ActiveHomeView    string     `json:"activeHomeView,omitempty"`
	NetworkViewSeeded bool       `json:"networkViewSeeded,omitempty"`
}

// HomeView is one customizable dashboard view page shown on Home.
type HomeView struct {
	ID        string                        `json:"id"`
	Name      string                        `json:"name"`
	Icon      string                        `json:"icon,omitempty"`
	All       bool                          `json:"all,omitempty"`
	Builtin   bool                          `json:"builtin,omitempty"`
	Scripts   []string                      `json:"scripts,omitempty"`
	Order     []string                      `json:"order,omitempty"`
	SizeMode  int                           `json:"sizeMode,omitempty"` // 0 small, 1 medium, 2 large
	SizeBoxes map[string]map[string]CardBox `json:"sizeBoxes,omitempty"`
}

// BarPlacement records where a .bar component is enabled and displayed.
type BarPlacement struct {
	DesktopControl string `json:"desktopControl,omitempty"`

	Enabled      bool   `json:"enabled"`
	MenuBar      bool   `json:"menuBar,omitempty"`
	MenuBarMode  string `json:"menuBarMode,omitempty"` // "panel" (default), "menu", or "open"
	Display      string `json:"display,omitempty"`     // ""/"cursor" (follow click), "internal", or "external"
	LeftSidebar  bool   `json:"leftSidebar"`
	RightSidebar bool   `json:"rightSidebar"`
	BottomBar    bool   `json:"bottomBar"`
	Shortcut     bool   `json:"shortcut"`
	ShortcutKey  string `json:"shortcutKey,omitempty"`
}

// DesktopWidget configures an independent frameless floating desktop widget
// window powered by MyGo 1.0 (Frameless + Transparent + CornerRadius +
// Vibrancy / Panel / AlwaysOnTop / IgnoreMouseEvents).
type DesktopWidget struct {
	Enabled       bool    `json:"enabled"`
	Width         int     `json:"width,omitempty"`         // DIPs (200..960); 0 uses component default
	Height        int     `json:"height,omitempty"`        // DIPs (110..840); 0 uses component default
	X             int     `json:"x,omitempty"`             // screen X in DIPs
	Y             int     `json:"y,omitempty"`             // screen Y in DIPs
	HasXY         bool    `json:"hasXY,omitempty"`         // true once positioned explicitly
	AlwaysOnTop   bool    `json:"alwaysOnTop"`             // float above regular app windows
	Panel         bool    `json:"panel,omitempty"`         // non-activating floating panel across Spaces/fullscreen
	AllWorkspaces bool    `json:"allWorkspaces,omitempty"` // follow across macOS Spaces / Linux workspaces
	ClickThrough  bool    `json:"clickThrough,omitempty"`  // IgnoreMouseEvents pass-through mode
	Material      string  `json:"material,omitempty"`      // "paper" (default), "vibrancy", or "glass"
	Opacity       float64 `json:"opacity,omitempty"`       // 0.35..1.0 (0 means 1.0)
	Locked        bool    `json:"locked,omitempty"`        // disable window dragging when true
	Display       string  `json:"display,omitempty"`       // ""/"primary", "internal", or "external"
}

// NormalizeDesktopWidget clamps and canonicalizes a DesktopWidget configuration.
func NormalizeDesktopWidget(w DesktopWidget) DesktopWidget {
	if w.Width > 0 {
		if w.Width < 200 {
			w.Width = 200
		}
		if w.Width > 960 {
			w.Width = 960
		}
	}
	if w.Height > 0 {
		if w.Height < 110 {
			w.Height = 110
		}
		if w.Height > 840 {
			w.Height = 840
		}
	}
	switch w.Material {
	case "", "paper", "vibrancy", "glass":
	default:
		w.Material = "paper"
	}
	if w.Material == "" {
		w.Material = "paper"
	}
	if w.Opacity <= 0 || w.Opacity > 1 {
		w.Opacity = 1
	} else if w.Opacity < 0.35 {
		w.Opacity = 0.35
	}
	switch w.Display {
	case "", "primary":
		w.Display = ""
	case "internal", "external":
	default:
		w.Display = ""
	}
	return w
}

// CardBox is a home card's place on the grid: its width in columns of a
// 12-column grid, and its height in DIPs at the default scale.
type CardBox struct {
	Span   int     `json:"span"`
	Height float32 `json:"height"`
}

// UsageConfig is what the user tells the app about one AI usage provider.
type UsageConfig struct {
	// Key is the service key of a remote provider; it stays in this file.
	Key string `json:"key"`
	// Budget is what the user allows in a month, or what they put in a
	// balance, in the provider's unit; BlockBudget is the same for a
	// five-hour block. 0 is none.
	Budget      float64 `json:"budget"`
	BlockBudget float64 `json:"blockBudget"`
}

// DefaultMCPPort is the port of the MCP server unless the settings say another.
const DefaultMCPPort = 47831

// MCPSettings are the settings of the MCP server. It is off by default, and
// every request needs the key.
type MCPSettings struct {
	Enabled bool `json:"enabled"`
	// Key is the secret an assistant sends as "Authorization: Bearer <key>".
	Key string `json:"key"`
	// Port is the TCP port; 0 is DefaultMCPPort.
	Port int `json:"port"`
	// LAN listens on every network interface, so other computers and a proxy
	// can reach the server. Off, it listens on this computer only.
	LAN bool `json:"lan"`
	// ReadOnly lets assistants read but not change anything.
	ReadOnly bool `json:"readOnly"`
	// PublicURL is the address the server is reached at from outside, copied
	// into the prompt. Optional.
	PublicURL string `json:"publicURL"`
}

// PortOrDefault is the port to listen on.
func (m MCPSettings) PortOrDefault() int {
	if m.Port == 0 {
		return DefaultMCPPort
	}
	return m.Port
}

// DefaultFabricPort is the default TCP port of SB Data Fabric (shared with the
// local gateway when MCP uses the default port).
const DefaultFabricPort = DefaultMCPPort

// FabricAPIKey grants scoped access to specific Data Fabric components,
// operations, and pipelines.
type FabricAPIKey struct {
	ID         string   `json:"id"`
	Name       string   `json:"name,omitempty"`
	Key        string   `json:"key"`
	Scopes     []string `json:"scopes,omitempty"`   // data:read, data:write, pipeline:run, openai:chat, *
	AllowOps   []string `json:"allowOps,omitempty"` // e.g. ["token-hub-usage.*", "ai-model-gateway", "*"]
	AllowWrite bool     `json:"allowWrite,omitempty"`
}

// FabricAdapterMount declares one pluggable protocol adapter / bridge mounted
// onto the SB Data Fabric gateway (for example: protocol="http-json",
// "stream-proxy", or "openai"). Adapter-specific settings stay inside Config
// so core gateway settings remain completely domain-agnostic.
type FabricAdapterMount struct {
	ID       string         `json:"id"`
	Protocol string         `json:"protocol"`           // e.g. "http-json", "stream-proxy", "openai"
	Enabled  bool           `json:"enabled"`            // whether routes are active
	Prefix   string         `json:"prefix,omitempty"`   // route prefix, e.g. "/v1/endpoints/mijia" or "/v1/streams/cam"
	Pipeline string         `json:"pipeline,omitempty"` // target pipeline ID (optional)
	Network  string         `json:"network,omitempty"`  // "loopback" (default) or "lan" (private RFC1918 LAN only)
	Auth     string         `json:"auth,omitempty"`     // "key" (default) or "none" (explicit opt-in for local/LAN bridges)
	Config   map[string]any `json:"config,omitempty"`   // adapter-specific configuration
}

// FabricSettings configures the local SB Data Fabric & Routing Gateway.
// It listens on 127.0.0.1 by default and requires explicit API keys.
type FabricSettings struct {
	Enabled        bool                 `json:"enabled"`
	Key            string               `json:"key,omitempty"`            // primary data-plane key (sbfk-...)
	Keys           []FabricAPIKey       `json:"keys,omitempty"`           // additional scoped API keys
	Port           int                  `json:"port,omitempty"`           // 0 shares DefaultFabricPort (47831)
	LAN            bool                 `json:"lan,omitempty"`            // false = 127.0.0.1 only
	AllowWrite     bool                 `json:"allowWrite,omitempty"`     // allow write/sink operations on primary key
	PublicURL      string               `json:"publicURL,omitempty"`      // optional external URL for copyable snippets
	MaxConcurrency int                  `json:"maxConcurrency,omitempty"` // 0 defaults to 16
	Adapters       []FabricAdapterMount `json:"adapters,omitempty"`       // pluggable protocol adapter mounts
}

// PortOrDefault returns the TCP port the Data Fabric gateway listens on.
func (f FabricSettings) PortOrDefault() int {
	if f.Port == 0 {
		return DefaultFabricPort
	}
	return f.Port
}

type file struct {
	// Kept outside Settings so an old preferences snapshot cannot re-run setup.
	CoreBuiltinsReady bool                      `json:"coreBuiltinsReady,omitempty"`
	Seeded            bool                      `json:"seeded"`
	Scripts           []Script                  `json:"scripts"`
	Metrics           map[string][]engine.Point `json:"metrics"`
	Settings          Settings                  `json:"settings"`
	Feeds             []feed.Source             `json:"feeds"`
	Commands          []cmdrun.Spec             `json:"commands,omitempty"`
}

// Store is the app's data. It is safe for concurrent use.
type Store struct {
	path string
	mu   sync.Mutex
	f    file
	rev  atomic.Uint64
}

// Revision returns a monotonically increasing version counter incremented on
// every store mutation so UI layout caches can validate without cloning scripts.
func (s *Store) Revision() uint64 {
	if s == nil {
		return 0
	}
	return s.rev.Load()
}

// ScriptCount returns the number of stored scripts without cloning slices.
func (s *Store) ScriptCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.f.Scripts)
}

// FeedCount returns the number of configured data feeds without cloning slices.
func (s *Store) FeedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.f.Feeds)
}

// CommandCount returns the number of configured command tasks without cloning slices.
func (s *Store) CommandCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.f.Commands)
}

// Open loads the data in dir, creating an empty store when there is none.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "data.json")}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}

// Reload re-reads data.json from disk, updating the in-memory store.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var next file
	var old struct{ Settings legacyComponentSettings }
	b, err := os.ReadFile(s.path)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &next); err != nil {
			return err
		}
		if err := json.Unmarshal(b, &old); err != nil {
			return err
		}
	case errors.Is(err, fs.ErrNotExist):
	default:
		return err
	}
	if next.Metrics == nil {
		next.Metrics = map[string][]engine.Point{}
	}
	if next.Settings.WeightUnit == "" {
		next.Settings.WeightUnit = "kg"
		if next.Settings.RemindAt == "" {
			next.Settings.RemindAt = "20:00"
		}
	}
	if next.Settings.CardScale == 0 {
		next.Settings.CardScale = 1
	}
	if next.migrateComponents(old.Settings) {
		return s.commitLocked(next)
	}
	s.f = next
	s.rev.Add(1)
	return nil
}

// Path is the file the data lives in.
func (s *Store) Path() string { return s.path }

// Seeded reports whether this store was previously initialized on disk.
func (s *Store) Seeded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Seeded
}

// CoreBuiltinsReady reports whether this library has had its one-time
// starter set installed or migrated, even if the user has since emptied it.
func (s *Store) CoreBuiltinsReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.CoreBuiltinsReady
}

// InitializeBuiltins commits starter components, legacy removals and their
// dashboard changes together. Never replace an existing user component.
func (s *Store) InitializeBuiltins(settings Settings, remove []string, add []Script) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.f.CoreBuiltinsReady {
		return nil
	}
	next := s.f
	next.Settings = settings.mergeComponents(s.f.Settings)
	next.Seeded, next.CoreBuiltinsReady = true, true
	add = slices.DeleteFunc(slices.Clone(add), func(sc Script) bool {
		return slices.ContainsFunc(next.Scripts, func(old Script) bool { return old.ID == sc.ID })
	})
	next.applyScriptChanges(remove, add)
	return s.commitLocked(next)
}

// Scripts returns every script, in order.
func (s *Store) Scripts() []Script {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Script, len(s.f.Scripts))
	for i, sc := range s.f.Scripts {
		out[i] = s.projectScript(sc)
	}
	return out
}

// Script returns the script with id.
func (s *Store) Script(id string) (Script, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sc := range s.f.Scripts {
		if sc.ID == id {
			return s.projectScript(sc), true
		}
	}
	return Script{}, false
}

// SaveScript adds sc, or replaces the script with the same ID.
func (s *Store) SaveScript(sc Script) error {
	return s.SaveComponent(sc, nil)
}

func (s *Store) SaveComponent(sc Script, settings *Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.f
	next.Scripts = slices.Clone(next.Scripts)
	if settings != nil {
		next.Settings = settings.mergeComponents(s.f.Settings)
	}
	next.Settings.ensureConfig(sc)
	sc = sc.own()
	sc.Home = false
	for index := range next.Scripts {
		if next.Scripts[index].ID == sc.ID {
			next.Scripts[index] = sc
			return s.commitLocked(next)
		}
	}
	next.Scripts = append(next.Scripts, sc)
	return s.commitLocked(next)
}

// CommunityScripts returns a map of communityID -> Script without deep-cloning
// unrelated table scripts.
func (s *Store) CommunityScripts() map[string]Script {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]Script)
	for _, sc := range s.f.Scripts {
		if sc.CommunityID != "" {
			if _, exists := out[sc.CommunityID]; !exists {
				out[sc.CommunityID] = s.projectScript(sc)
			}
		}
	}
	return out
}

// ApplyScriptChanges deletes deleteIDs and upserts upsert in a single atomic
// commit, avoiding repeated full-file rewrites during startup migrations.
func (s *Store) ApplyScriptChanges(deleteIDs []string, upsert []Script) error {
	if len(deleteIDs) == 0 && len(upsert) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.f
	next.applyScriptChanges(deleteIDs, upsert)
	return s.commitLocked(next)
}

func (next *file) applyScriptChanges(deleteIDs []string, upsert []Script) {
	next.Scripts = slices.Clone(next.Scripts)
	if len(deleteIDs) > 0 {
		delSet := make(map[string]bool, len(deleteIDs))
		for _, id := range deleteIDs {
			delSet[id] = true
			next.Settings.RemoveComponent(id)
		}
		next.Scripts = slices.DeleteFunc(next.Scripts, func(sc Script) bool { return delSet[sc.ID] })
	}
	for _, sc := range upsert {
		next.Settings.ensureConfig(sc)
		sc = sc.own()
		sc.Home = false
		replaced := false
		for i := range next.Scripts {
			if next.Scripts[i].ID == sc.ID {
				next.Scripts[i] = sc
				replaced = true
				break
			}
		}
		if !replaced {
			next.Scripts = append(next.Scripts, sc)
		}
	}
}

// DeleteScript removes the script with id, if there is one.
func (s *Store) DeleteScript(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.f
	next.Scripts = slices.DeleteFunc(slices.Clone(next.Scripts), func(sc Script) bool { return sc.ID == id })
	next.Settings.RemoveComponent(id)
	return s.commitLocked(next)
}

// Feeds returns every data source, in the order they were added.
func (s *Store) Feeds() []feed.Source {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]feed.Source(nil), s.f.Feeds...)
}

// Feed returns the data source with id.
func (s *Store) Feed(id string) (feed.Source, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.f.Feeds {
		if f.ID == id {
			return f, true
		}
	}
	return feed.Source{}, false
}

// SaveFeed adds a data source, or replaces the one with the same ID.
func (s *Store) SaveFeed(src feed.Source) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.f.Feeds {
		if s.f.Feeds[i].ID == src.ID {
			s.f.Feeds[i] = src
			return s.saveLocked()
		}
	}
	s.f.Feeds = append(s.f.Feeds, src)
	return s.saveLocked()
}

// DeleteFeed removes a data source. Its samples are kept in their file.
func (s *Store) DeleteFeed(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.f.Feeds[:0]
	for _, f := range s.f.Feeds {
		if f.ID != id {
			kept = append(kept, f)
		}
	}
	s.f.Feeds = kept
	return s.saveLocked()
}

// Commands returns every saved command spec, in order.
func (s *Store) Commands() []cmdrun.Spec {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]cmdrun.Spec, len(s.f.Commands))
	for i, c := range s.f.Commands {
		out[i] = c.Clone()
	}
	return out
}

// Command returns the saved command spec with id.
func (s *Store) Command(id string) (cmdrun.Spec, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.f.Commands {
		if c.ID == id {
			return c.Clone(), true
		}
	}
	return cmdrun.Spec{}, false
}

// SaveCommand adds sp or replaces the existing command with the same ID.
func (s *Store) SaveCommand(sp cmdrun.Spec) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp = sp.Clone()
	for i := range s.f.Commands {
		if s.f.Commands[i].ID == sp.ID {
			s.f.Commands[i] = sp
			return s.saveLocked()
		}
	}
	s.f.Commands = append(s.f.Commands, sp)
	return s.saveLocked()
}

// DeleteCommand removes a command spec by id. History files are managed separately.
func (s *Store) DeleteCommand(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.f.Commands[:0]
	for _, c := range s.f.Commands {
		if c.ID != id {
			kept = append(kept, c)
		}
	}
	s.f.Commands = kept
	return s.saveLocked()
}

// Metrics returns a copy of every recorded value, by metric name.
func (s *Store) Metrics() map[string][]engine.Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string][]engine.Point, len(s.f.Metrics))
	for name, pts := range s.f.Metrics {
		out[name] = append([]engine.Point(nil), pts...)
	}
	return out
}

// Series returns the values of one metric, oldest first.
func (s *Store) Series(metric string) []engine.Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]engine.Point(nil), s.f.Metrics[metric]...)
}

// SetSeries replaces the values of metric, oldest first.
func (s *Store) SetSeries(metric string, pts []engine.Point) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.f.Metrics[metric] = append([]engine.Point(nil), pts...)
	return s.saveLocked()
}

// Append records a value of metric.
func (s *Store) Append(metric string, p engine.Point) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.f.Metrics[metric] = append(s.f.Metrics[metric], p)
	return s.saveLocked()
}

// Settings returns the settings.
func (s *Store) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Settings
}

// SetSettings replaces the settings and writes immediately to disk.
func (s *Store) SetSettings(v Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.f
	next.Settings = v.mergeComponents(s.f.Settings)
	return s.commitLocked(next)
}

// SetSettingsMemory updates the in-memory settings immediately without writing
// to disk; callers schedule Flush to coalesce high-frequency UI changes.
func (s *Store) SetSettingsMemory(v Settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.f.Settings = v.mergeComponents(s.f.Settings)
	s.rev.Add(1)
}

// Flush writes the current in-memory store state to disk atomically.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commitLocked(s.f)
}

func (s *Store) saveLocked() error {
	return s.commitLocked(s.f)
}

func (s *Store) commitLocked(next file) error {
	next.Settings.componentChanges = nil
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".data-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(b)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	s.f = next
	s.rev.Add(1)
	return nil
}
