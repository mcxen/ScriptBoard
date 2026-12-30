package main

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

// Keep the legacy definitions available for restore and upgrades without
// automatically installing them alongside the starter set.
type builtinBarDef struct {
	id, src           string
	optional, packSBA bool
	windows           []string
	primary           string
}

var builtinBars = []builtinBarDef{
	{id: "sb-weather", src: bar.BuiltinWeatherBar, packSBA: true, windows: []string{"menuBar", "panel", "home", "desktop", "detail"}, primary: "panel"},
	{id: "sb-rhythm", src: bar.BuiltinRhythmBar, windows: []string{"menuBar", "panel", "detail"}, primary: "panel"},
	{id: "sb-ping", src: bar.BuiltinPingBar, optional: true, packSBA: true, windows: []string{"menuBar", "panel", "home", "desktop", "detail"}, primary: "panel"},
	{id: "sb-mirror", src: bar.BuiltinMirrorBar, optional: true, windows: []string{"menuBar", "panel"}, primary: "panel"},
}

func (a *app) newBuiltinBar(d builtinBarDef) (store.Script, error) {
	home := slices.Contains(d.windows, "home") && (d.id != "sb-ping" || !isMobile())
	if d.packSBA {
		return a.builtinBarSBA(d.src, home, d.windows, d.primary)
	}
	sp, err := bar.Parse(d.src)
	if err != nil {
		return store.Script{}, err
	}
	return store.Script{
		ID: sp.ID, Name: sp.Title, Source: d.src, Home: home, Kind: store.KindBar, Origin: store.OriginBuiltin,
		SBAWindows: sba.WindowSet(strings.Join(d.windows, " ")), SBAPrimary: d.primary,
	}, nil
}

// seed runs once, independently of how many components are left. Later starts
// refresh installed sources only, even after deletion of the last component.
func (a *app) seed() error {
	if a.store.CoreBuiltinsReady() {
		return nil
	}
	settings := a.store.Settings()
	settings.NetworkViewSeeded = true
	if a.store.Seeded() {
		return a.trimBuiltinSet(settings)
	}
	var scripts []store.Script
	for _, b := range engine.Builtins() {
		if b.Optional {
			continue
		}
		s, err := engine.Compile(b.ID+".js", b.Source)
		if err != nil {
			return fmt.Errorf("builtin %s: %w", b.ID, err)
		}
		scripts = append(scripts, store.Script{
			ID: b.ID, Name: s.Meta.Name, Source: b.Source, Home: true, Origin: store.OriginBuiltin,
			Size: s.Meta.DefaultSize,
		})
	}
	for _, d := range builtinBars {
		if d.optional {
			continue
		}
		sc, err := a.newBuiltinBar(d)
		if err != nil {
			return err
		}
		scripts = append(scripts, sc)
	}
	status, err := a.builtinBoardStatus()
	if err != nil {
		return err
	}
	return a.store.InitializeBuiltins(settings, nil, append(scripts, status))
}

// The previous starter set included a two-card Network view. Compare the
// complete saved layout, so renaming, resizing or using that view keeps it.
func (a *app) trimBuiltinSet(settings store.Settings) error {
	net := slices.IndexFunc(settings.HomeViews, func(v store.HomeView) bool { return v.ID == homeViewNetworkID })
	defaultNet := false
	if net >= 0 && settings.ActiveHomeView != homeViewNetworkID {
		layout := settings.ViewLayout(settings.HomeViews[net])
		// ViewLayout projects an unset order as an empty slice.
		if len(layout.Order) == 0 {
			layout.Order = nil
		}
		defaultNet = reflect.DeepEqual(layout, defaultNetworkView())
	}
	compare := settings
	if defaultNet {
		compare.RemoveViewLayout(homeViewNetworkID)
	}
	var remove, archives []string
	for _, id := range []string{"fx", "ip-dashboard", "sb-ping", "sb-mirror"} {
		sc, ok := a.store.Script(id)
		if !ok || !a.untouchedStarter(sc, compare) {
			continue
		}
		remove = append(remove, id)
		if sc.SBAPackage != "" {
			archives = append(archives, sc.SBAPackage)
		}
	}
	if defaultNet && slices.Contains(remove, "sb-ping") && slices.Contains(remove, "ip-dashboard") {
		settings.HomeViews = slices.Delete(slices.Clone(settings.HomeViews), net, net+1)
	}
	// Older versions created a companion table for the weight script on
	// every launch. Complete that migration once, then respect removals.
	var add []store.Script
	if sc, ok := a.store.Script("weight"); ok && a.originOf(sc) == store.OriginBuiltin {
		add = append(add, weightDataTable())
	}
	if err := a.store.InitializeBuiltins(settings, remove, add); err != nil {
		return err
	}
	a.dropUnreferencedSBA(archives...)
	return nil
}

func weightDataTable() store.Script {
	return store.Script{ID: "weight-data", Name: "体重数据", Kind: store.KindTable,
		Origin: store.OriginBuiltin, Table: &store.Table{Metric: "weight"}}
}

func (a *app) untouchedStarter(sc store.Script, settings store.Settings) bool {
	if sc.Origin != store.OriginBuiltin || sc.CommunityID != "" || sc.CommunitySHA256 != "" ||
		sc.SBAPrevious != "" || sc.SBASQLite || sc.Table != nil || sc.Position != 0 || len(settings.Grants[sc.ID]) != 0 {
		return false
	}
	src, ok := builtinSourceFor(sc.ID)
	if !ok || sc.Source != src {
		return false
	}
	switch sc.ID {
	case "sb-ping", "sb-mirror":
		sp, err := bar.Parse(src)
		if err != nil || !sc.IsBar() || sc.Name != sp.Title || sc.Size != "" ||
			(sc.CommunityVersion != "" && sc.CommunityVersion != sp.Version) {
			return false
		}
		if sc.ID == "sb-ping" {
			if _, exists, err := a.cmdHistory.Latest(cmdrun.BuiltinPingID); exists || err != nil {
				return false
			}
		}
		sc.Home = sc.ID == "sb-ping" && !isMobile()
	default:
		s, err := engine.Compile(sc.ID+".js", src)
		if err != nil || sc.Kind != "" || sc.Name != s.Meta.Name || sc.Size != s.Meta.DefaultSize || sc.SBAPackage != "" {
			return false
		}
		sc.Home = true
	}
	cfg := settings.Config(sc)
	if len(cfg.Home.Views) == 0 {
		cfg.Home.Views = nil
	}
	if !reflect.DeepEqual(cfg, store.Settings{}.Config(sc)) {
		return false
	}
	entries, err := os.ReadDir(bar.ComponentDataDir(a.dataDir, sc.ID))
	return os.IsNotExist(err) || err == nil && len(entries) == 0
}
