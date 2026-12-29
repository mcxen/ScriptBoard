package main

import (
	"embed"
	"io/fs"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/boardhealth"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

const boardStatusID = "sb-status"

//go:embed status/*
var statusFiles embed.FS

var statusSource = sync.OnceValue(func() string {
	b, _ := statusFiles.ReadFile("status/widget.bar")
	return string(b)
})

var processStart = time.Now()

func (a *app) builtinBoardStatus() (store.Script, error) {
	dir, err := fs.Sub(statusFiles, "status")
	if err != nil {
		return store.Script{}, err
	}
	bundle, err := community.ReadSBADir(dir)
	if err != nil {
		return store.Script{}, err
	}
	raw, err := community.PackSBA(bundle)
	if err != nil {
		return store.Script{}, err
	}
	ref, err := a.stageSBA(raw)
	if err != nil {
		return store.Script{}, err
	}
	sc := store.Script{
		ID: boardStatusID, Name: bundle.Detail.Manifest.Name, Source: bundle.Detail.Source,
		Kind: store.KindBar, Origin: store.OriginBuiltin,
		SBAPackage: ref, CommunityVersion: bundle.Detail.Manifest.Version,
	}
	applySBAViews(&sc, bundle.Detail)
	return sc, nil
}

// A package ID alone must never grant a script access to other components.
func isBoardStatus(sc store.Script) bool {
	return sc.IsBar() && (sc.ID == boardStatusID || sc.CommunityID == boardStatusID) &&
		sc.Source != "" && sc.Source == statusSource()
}

type boardStatusState struct {
	samples  []boardhealth.Sample
	resident bool
	storage  *int64
	lastScan time.Time
	scanning bool
	dataMu   sync.Mutex
	data     map[string]boardhealth.Component
}

// Data operations may finish off the UI thread. Retain only the last counters,
// never the arguments, credentials, payloads or errors.
func (a *app) recordDataRun(id, op string, stats boardhealth.Render, failed bool) {
	state := "ok"
	if failed {
		state = "error"
	}
	b := &a.boardStatus
	b.dataMu.Lock()
	defer b.dataMu.Unlock()
	if b.data == nil {
		b.data = make(map[string]boardhealth.Component)
	}
	b.data[id] = boardhealth.Component{ID: id, Kind: "DATA", Operation: op, Render: stats, State: state}
}

func (a *app) updateBoardSnapshot(sc store.Script, inst *bar.Instance) bool {
	if !isBoardStatus(sc) || !inst.Spec().MatchesSource(sc.Source) {
		return false
	}
	inst.SetBoardStatus(a.boardSnapshot(sc))
	return true
}

func (a *app) boardSnapshot(sc store.Script) *boardhealth.Snapshot {
	if !isBoardStatus(sc) {
		return nil
	}
	b := &a.boardStatus
	now := time.Now()
	if !b.scanning && now.Sub(b.lastScan) >= time.Minute && a.dataDir != "" {
		b.lastScan = now
		if a.win == nil {
			bytes := dirBytes(a.dataDir)
			b.storage = &bytes
		} else {
			b.scanning = true
			go func(dir string) {
				bytes := dirBytes(dir)
				a.postQuiet(func() {
					b.storage, b.scanning = &bytes, false
					if inst := a.barInsts[sc.ID]; !a.quitting && inst != nil && a.updateBoardSnapshot(sc, inst) {
						inst.RefreshRender()
					}
				})
			}(a.dataDir)
		}
	}
	b.sample(now)
	status := &boardhealth.Snapshot{
		PID: os.Getpid(), Version: versionString(), Platform: runtime.GOOS + " / " + runtime.GOARCH,
		Uptime: int64(now.Sub(processStart).Seconds()), Goroutines: runtime.NumGoroutine(),
		Instances: len(a.barInsts), Samples: slices.Clone(b.samples), Resident: b.resident,
		Storage: b.storage, Services: a.boardServices(), Components: a.boardComponents(),
	}
	return status
}

func (b *boardStatusState) sample(now time.Time) {
	m := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
	}
	metrics.Read(m)
	rss := boardhealth.ResidentBytes()
	resident := rss > 0
	if !resident {
		rss = m[1].Value.Uint64() - m[2].Value.Uint64()
	}
	s := boardhealth.Sample{Time: now.UnixMilli(), Memory: rss, Heap: m[0].Value.Uint64()}
	if n := len(b.samples); n > 0 {
		delta := s.Time - b.samples[n-1].Time
		switch {
		case resident != b.resident || delta < 0 || delta > 45000:
			b.samples = nil
		case delta < 5000:
			b.samples = b.samples[:n-1]
		}
	}
	b.resident = resident
	b.samples = append(b.samples, s)
	b.samples = b.samples[max(0, len(b.samples)-41):]
}

func (a *app) boardServices() map[string]string {
	service := func(on, running, failed bool) string {
		switch {
		case !on:
			return "off"
		case failed:
			return "error"
		case running:
			return "ok"
		default:
			return "pending"
		}
	}
	a.mcp.mu.Lock()
	mcp := service(a.set.MCP.Enabled, a.mcp.srv != nil, a.mcp.err != "")
	a.mcp.mu.Unlock()
	a.fabricSrv.mu.Lock()
	fabric := service(a.set.Fabric.Enabled, a.fabricSrv.srv != nil || a.fabricSrv.shared && mcp == "ok", a.fabricSrv.err != "")
	a.fabricSrv.mu.Unlock()
	return map[string]string{
		"scheduler": service(true, a.sched != nil && a.sched.started.Load(), false),
		"mcp":       mcp, "fabric": fabric,
		"sharing": service(a.monitor.config.Enabled && !a.set.Offline && !isMobile(), a.monitor.service != nil, a.monitor.serviceError != ""),
	}
}

func (a *app) boardComponents() []boardhealth.Component {
	// Multiple parameter combinations can have a result. Pick the latest
	// completed one, giving an in-flight refresh precedence.
	latest := make(map[string]*runState)
	for key, st := range a.runs {
		id, _, _ := strings.Cut(key, "|")
		if st == nil || id == draftKey {
			continue
		}
		old := latest[id]
		if old == nil || st.loading || st.updating || (!old.loading && !old.updating && st.finished.After(old.finished)) {
			latest[id] = st
		}
	}
	scripts := a.store.Scripts()
	out := make([]boardhealth.Component, 0, len(scripts))
	for _, sc := range scripts {
		if sc.IsTable() || isBoardStatus(sc) {
			continue
		}
		c := boardhealth.Component{ID: sc.ID, Name: sc.Name, Kind: "JS", State: "idle"}
		if sc.Origin == store.OriginBuiltin {
			c.Name = trMeta(c.Name)
		}
		if c.Name == "" {
			c.Name = sc.ID
		}
		if sc.IsBar() {
			c.Kind = "BAR"
			if inst := a.barInsts[sc.ID]; inst != nil {
				snap := inst.Snapshot()
				c.Report, c.Render = snap.Health, snap.RenderStats
				switch {
				case snap.Refreshing || inst.Refreshing():
					c.State = "busy"
				case snap.Error != "" || latestLogError(snap.Logs) != "":
					c.State = "error"
				case !snap.UpdatedAt.IsZero():
					c.State = "ok"
				default:
					c.State = "pending"
				}
			} else if cached, ok := a.barCachedSnaps[sc.ID]; ok {
				c.State = "sleep"
				c.Render = cached.snap.RenderStats
			}
		} else if st := latest[sc.ID]; st != nil {
			c.Report, c.Render = st.res.Health, st.res.RenderStats
			switch {
			case st.loading || st.updating:
				c.State = "busy"
			case st.err != nil || latestLogError(st.res.Logs) != "":
				c.State = "error"
			case st.res.Stale:
				c.State = "warn"
			default:
				c.State = "ok"
			}
		}
		b := &a.boardStatus
		b.dataMu.Lock()
		data, ok := b.data[sc.ID]
		b.dataMu.Unlock()
		if ok && data.At > c.At && c.State != "busy" && c.State != "error" {
			data.Name = c.Name
			data.Report = c.Report
			c = data
		}
		if !a.set.Config(sc).Enabled {
			c.State = "off"
			c.Report = nil
		}
		if c.Report != nil && (c.State == "ok" || c.State == "warn") {
			if c.Report.Status == "error" || c.Report.Status == "warn" {
				c.State = c.Report.Status
			}
		}
		out = append(out, c)
	}
	return out
}
