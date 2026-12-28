package jshost

import (
	"math"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // embed IANA database so cross-built desktop/mobile binaries never depend on OS zoneinfo files

	"github.com/MoeForge/moejs"
)

// IANA locations are immutable once loaded; caching them avoids re-parsing
// zoneinfo on every clock tick while bounding memory if a script probes many
// names. Only successful loads are cached.
var tzLocations = struct {
	sync.Mutex
	m map[string]*time.Location
}{m: make(map[string]*time.Location, 64)}

func validZoneName(zone string) bool {
	if len(zone) == 0 || len(zone) > 64 || zone[0] == '/' || zone[0] == '.' {
		return false
	}
	for i := 0; i < len(zone); i++ {
		c := zone[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '+' || c == '-' || c == '/' {
			continue
		}
		return false
	}
	// Reject empty segments ("Asia//Shanghai") and dot traversal ("..").
	for _, part := range strings.Split(zone, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func loadIANAZone(zone string) (*time.Location, bool) {
	if !validZoneName(zone) {
		return nil, false
	}
	tzLocations.Lock()
	if loc, ok := tzLocations.m[zone]; ok {
		tzLocations.Unlock()
		return loc, true
	}
	tzLocations.Unlock()

	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, false
	}
	tzLocations.Lock()
	if len(tzLocations.m) >= 512 {
		tzLocations.m = make(map[string]*time.Location, 64)
	}
	tzLocations.m[zone] = loc
	tzLocations.Unlock()
	return loc, true
}

// ZonedParts returns wall-clock parts and the UTC offset (in seconds) at
// epochMillis in the IANA time zone zone. ok is false for unknown zones.
func ZonedParts(epochMillis int64, zone string) (map[string]any, bool) {
	loc, ok := loadIANAZone(zone)
	if !ok {
		return nil, false
	}
	t := time.UnixMilli(epochMillis).In(loc)
	abbr, offSec := t.Zone()
	return map[string]any{
		"year":          t.Year(),
		"month":         int(t.Month()),
		"day":           t.Day(),
		"hour":          t.Hour(),
		"minute":        t.Minute(),
		"second":        t.Second(),
		"weekday":       int(t.Weekday()), // 0 = Sunday .. 6 = Saturday
		"offsetSeconds": offSec,
		"offsetMinutes": offSec / 60,
		"zone":          zone,
		"abbreviation":  abbr,
	}, true
}

// InstallTZ registers the native __sbZonedTime(ms, zone) callback on rt.
// It is safe to call once per runtime before running helper scripts.
func InstallTZ(rt *moejs.Runtime) error {
	if rt == nil {
		return nil
	}
	fn := rt.Function("zonedTime", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		ms, err := r.ToNumber(moejs.Arg(args, 0))
		if err != nil || math.IsNaN(ms) || math.IsInf(ms, 0) {
			return moejs.Null(), nil
		}
		zs, err := r.ToString(moejs.Arg(args, 1))
		if err != nil {
			return moejs.Null(), nil
		}
		parts, ok := ZonedParts(int64(ms), zs.GoString())
		if !ok {
			return moejs.Null(), nil
		}
		return rt.FromGo(parts)
	})
	return rt.SetGlobal("__sbZonedTime", fn)
}
