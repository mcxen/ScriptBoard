package bar_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
)

// Observe the public JS API through the rendered panel, not the Go source store.
// Count settled Promises on both paths: a failed refresh still has to settle.
const sourcesTestBar = `<bar id="%[1]s">
  <permissions><network origin="%[2]s"/></permissions>
  <inputs>
    <input name="baseUrl" type="string"/>
    <input name="account" type="string"/>
  </inputs>
  <sources>
    <source name="%[3]s" url="{{inputs.baseUrl}}/main" method="GET" retries="0" %[4]s/>
    %[5]s
  </sources>
  <script><![CDATA[
    let settled = 0;
    function read(s) {
      return { data: s.data, loading: s.loading, refreshing: s.refreshing,
               error: s.error, clean: s.error === null, fetchedAt: s.fetchedAt, stale: s.stale };
    }
    export default {
      render() {
        const source = $metrix.sources.%[3]s;
        const view = read(source);
        if ($metrix.sources.peer) view.peer = read($metrix.sources.peer);
        view.settled = settled;
        function force(count) {
          const jobs = [];
          const done = () => { settled++; };
          for (let i = 0; i < count; i++) {
            jobs.push(source.refresh({force:true}).then(done, done));
          }
          return Promise.all(jobs);
        }
        return { panel: h("Button", {onClick: force}, JSON.stringify(view)) };
      }
    };
  ]]></script>
</bar>`

const peerSource = `<source name="peer" url="{{inputs.baseUrl}}/peer" refresh="1h" retries="0"/>`

type sourceView struct {
	Data  *struct{ Value string }
	Error *struct {
		Kind, Message string
		Status        int
	}
	Loading, Refreshing, Clean, Stale bool
	FetchedAt                         int64
	Settled                           int
	Peer                              *sourceView
}

func (v sourceView) ready() bool {
	return !v.Loading && !v.Refreshing && (v.Data != nil || v.Error != nil)
}

func (v sourceView) checkError(t *testing.T, kind string, status int) {
	t.Helper()
	if v.Error == nil || v.Error.Kind != kind || v.Error.Message == "" || (status != 0 && v.Error.Status != status) {
		t.Fatalf("error = %+v, want %s with a message (HTTP %d)", v.Error, kind, status)
	}
}

type sourceFixture struct {
	component, name, account, dir string
	attrs, extra                  string
}

type sourceProbe struct {
	*bar.Instance
	updated <-chan struct{}
}

func startSources(t *testing.T, server *httptest.Server, f sourceFixture) sourceProbe {
	t.Helper()
	xml := fmt.Sprintf(sourcesTestBar, cmp.Or(f.component, "test-sources"), server.URL, cmp.Or(f.name, "main"), f.attrs, f.extra)
	spec, err := bar.Parse(xml)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	updated := make(chan struct{}, 1)
	inst, err := bar.NewInstance(spec, bar.Options{
		Client: server.Client(), DataDir: f.dir,
		Inputs: map[string]string{"baseUrl": server.URL, "account": f.account},
		OnUpdate: func(bar.Snapshot) {
			select {
			case updated <- struct{}{}:
			default:
			}
		},
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	t.Cleanup(inst.Close)
	if s := inst.Snapshot(); s.Error != "" || s.Panel == nil || s.Panel.OnClickID == "" {
		t.Fatalf("initial render: error=%q panel=%+v", s.Error, s.Panel)
	}
	return sourceProbe{inst, updated}
}

func (p sourceProbe) wait(t *testing.T, match func(sourceView) bool) sourceView {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		s := p.Snapshot()
		if s.Error != "" || s.Panel == nil {
			t.Fatalf("source failure escaped into component: error=%q logs=%v", s.Error, s.Logs)
		}
		var v sourceView
		if err := json.Unmarshal([]byte(s.Panel.Text), &v); err != nil {
			t.Fatalf("invalid source view %q: %v", s.Panel.Text, err)
		}
		if match(v) {
			return v
		}
		select {
		case <-p.updated:
		case <-deadline:
			t.Fatalf("timed out waiting for source update: panel=%s logs=%v", s.Panel.Text, s.Logs)
		}
	}
}

func sourceServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func sourceEvent[T any](t *testing.T, ch <-chan T, what string) (v T) {
	t.Helper()
	select {
	case v = <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
	return v
}

func TestSourcesParallelStartupAndPartialFailure(t *testing.T) {
	started := make(chan string, 2)
	release := make(chan struct{})
	server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- r.URL.Path:
		case <-t.Context().Done():
			return
		}
		select {
		case <-release:
		case <-r.Context().Done():
			return
		case <-t.Context().Done():
			return
		}
		if r.URL.Path == "/peer" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"value":"ok"}`)
	})
	before := time.Now().UnixMilli()
	p := startSources(t, server, sourceFixture{extra: peerSource})
	// Neither handler can finish until both have started, regardless of RTT.
	paths := map[string]bool{}
	for range 2 {
		paths[sourceEvent(t, started, "both startup requests")] = true
	}
	if !paths["/main"] || !paths["/peer"] {
		t.Fatalf("unexpected startup requests: %v", paths)
	}
	p.wait(t, func(v sourceView) bool { return v.Loading && v.Peer != nil && v.Peer.Loading })
	close(release)
	v := p.wait(t, func(v sourceView) bool { return v.ready() && v.Peer != nil && v.Peer.ready() })
	v.Peer.checkError(t, "http", 503)
	if v.Peer.Data != nil || !v.Clean || v.Data == nil || v.Data.Value != "ok" || v.Stale || v.FetchedAt < before || v.FetchedAt > time.Now().UnixMilli() {
		t.Fatalf("bad partial result or fetchedAt (want epoch ms): %s", p.Snapshot().Panel.Text)
	}
}

func TestSourcesForceRefreshCoalesces(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n > 1 {
			select {
			case <-release:
			case <-r.Context().Done():
				return
			case <-t.Context().Done():
				return
			}
		}
		fmt.Fprintf(w, `{"value":"%d"}`, n)
	})
	p := startSources(t, server, sourceFixture{attrs: `cache="5m"`, dir: t.TempDir()})
	p.wait(t, sourceView.ready)
	p.InvokeActionWithArg(p.Snapshot().Panel.OnClickID, 3)
	v := p.wait(t, func(v sourceView) bool { return v.Refreshing })
	if v.Data == nil || v.Data.Value != "1" || v.Settled == 3 {
		t.Fatalf("refresh lost previous data or settled early: %s", p.Snapshot().Panel.Text)
	}
	close(release)
	v = p.wait(t, func(v sourceView) bool { return v.Settled == 3 && v.ready() })
	if calls.Load() != 2 || !v.Clean || v.Data == nil || v.Data.Value != "2" {
		t.Fatalf("want one forced request bypassing fresh cache, calls=%d panel=%s", calls.Load(), p.Snapshot().Panel.Text)
	}
}

func TestSourcesErrorKinds(t *testing.T) {
	for _, tc := range []struct {
		status int
		kind   string
	}{{401, "auth"}, {403, "auth"}, {200, "json"}} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			var calls atomic.Int32
			server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `not JSON`)
			})
			p := startSources(t, server, sourceFixture{})
			v := p.wait(t, sourceView.ready)
			v.checkError(t, tc.kind, tc.status)
			if calls.Load() != 1 || v.Data != nil || v.Stale {
				t.Fatalf("unexpected retry or fallback: calls=%d panel=%s", calls.Load(), p.Snapshot().Panel.Text)
			}
		})
	}
}

func TestSourcesTimeoutAndCloseCancel(t *testing.T) {
	for _, test := range []string{"timeout", "close"} {
		t.Run(test, func(t *testing.T) {
			started, canceled := make(chan struct{}), make(chan struct{})
			var calls atomic.Int32
			server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) != 1 {
					t.Error("unexpected retry with retries=0")
					return
				}
				close(started)
				select {
				case <-r.Context().Done():
					close(canceled)
				case <-t.Context().Done():
				}
			})
			attrs := `timeout="15s"`
			if test == "timeout" {
				attrs = `timeout="50ms"`
			}
			p := startSources(t, server, sourceFixture{attrs: attrs})
			sourceEvent(t, started, "request to start")
			if test == "close" {
				p.Close()
			} else {
				v := p.wait(t, sourceView.ready)
				v.checkError(t, "timeout", 0)
			}
			sourceEvent(t, canceled, "request cancellation")
		})
	}
}

func TestSourcesStaleIfErrorAndRecovery(t *testing.T) {
	for _, keep := range []bool{true, false} {
		t.Run(fmt.Sprintf("keep=%t", keep), func(t *testing.T) {
			var calls atomic.Int32
			server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if n == 2 {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				fmt.Fprintf(w, `{"value":"%d"}`, n)
			})
			attrs := fmt.Sprintf(`cache="5m" stale-if-error="%t"`, keep)
			p := startSources(t, server, sourceFixture{attrs: attrs, dir: t.TempDir()})
			first := p.wait(t, sourceView.ready)
			p.InvokeActionWithArg(p.Snapshot().Panel.OnClickID, 1)
			failed := p.wait(t, func(v sourceView) bool { return v.Settled == 1 && v.ready() })
			failed.checkError(t, "http", 502)
			if failed.Stale != keep || (failed.Data != nil) != keep {
				t.Fatalf("wrong stale-if-error behavior: %s", p.Snapshot().Panel.Text)
			}
			if keep && (failed.Data.Value != "1" || failed.FetchedAt != first.FetchedAt) {
				t.Fatalf("lost last good response or timestamp: %s", p.Snapshot().Panel.Text)
			}
			p.InvokeActionWithArg(p.Snapshot().Panel.OnClickID, 1)
			fresh := p.wait(t, func(v sourceView) bool { return v.Settled == 2 && v.ready() })
			if !fresh.Clean || fresh.Stale || fresh.Data == nil || fresh.Data.Value != "3" {
				t.Fatalf("did not recover: %s", p.Snapshot().Panel.Text)
			}
		})
	}
}

func TestSourcesCacheRestoreAndIsolation(t *testing.T) {
	var offline atomic.Bool
	server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
		if offline.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"value":"original"}`)
	})
	seed := sourceFixture{dir: t.TempDir(), component: "one", name: "main", account: "alice", attrs: `cache="5m" stale-if-error="true"`}
	p := startSources(t, server, seed)
	first := p.wait(t, sourceView.ready)
	if !first.Clean || first.Data == nil || first.Data.Value != "original" {
		t.Fatalf("could not prime cache: %s", p.Snapshot().Panel.Text)
	}
	p.Close()
	offline.Store(true)

	// Use the same directory and URL, changing exactly one cache key at a time.
	for _, key := range []string{"input", "component", "source", "restore"} {
		t.Run(key, func(t *testing.T) {
			f := seed
			switch key {
			case "input":
				f.account = "bob"
			case "component":
				f.component = "two"
			case "source":
				f.name = "other"
			}
			p := startSources(t, server, f)
			v := p.wait(t, sourceView.ready)
			if key == "restore" {
				if v.Data == nil || v.Data.Value != "original" || v.FetchedAt != first.FetchedAt {
					t.Fatalf("cache not restored: %s", p.Snapshot().Panel.Text)
				}
				return
			}
			v.checkError(t, "http", 503)
			if v.Data != nil || v.Stale || v.FetchedAt != 0 {
				t.Fatalf("cache leaked across %s: %s", key, p.Snapshot().Panel.Text)
			}
		})
	}
}

func TestSourcesRefreshSchedule(t *testing.T) {
	var main, peer atomic.Int32
	server := sourceServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/peer" {
			peer.Add(1)
			fmt.Fprint(w, `{"value":"peer"}`)
			return
		}
		fmt.Fprintf(w, `{"value":"%d"}`, main.Add(1))
	})
	before := time.Now()
	p := startSources(t, server, sourceFixture{attrs: `refresh="1s"`, extra: peerSource})
	p.wait(t, func(v sourceView) bool {
		return v.ready() && v.Data != nil && v.Data.Value == "2" && v.Peer != nil && v.Peer.ready()
	})
	if time.Since(before) < time.Second || peer.Load() != 1 {
		t.Fatalf("unexpected refresh schedule: elapsed=%v main=%d peer=%d", time.Since(before), main.Load(), peer.Load())
	}
}
