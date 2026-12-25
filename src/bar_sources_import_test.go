package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"scriptboard/src/internal/bar"
)

func TestRemoteSourceExampleImport(t *testing.T) {
	raw, err := os.ReadFile("../docs/examples/remote-source.bar")
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	a.set.Offline = false // newTestApp defaults to offline; all requests use the transport below.
	var hits atomic.Int32
	a.client = &http.Client{Transport: testRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://jsonplaceholder.typicode.com/todos/1" {
			t.Errorf("unexpected endpoint: %s", req.URL)
		}
		hits.Add(1)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"title":"整理书架","completed":false}`))}, nil
	})}
	sc, err := a.importBarSource(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	stored, ok := a.store.Script(sc.ID)
	if !ok || !stored.IsBar() || sc.ID != "remote-source" {
		t.Fatal("not imported as a .bar component")
	}
	check := func(want int32) {
		t.Helper()
		inst, spec, err := a.ensureBarInstance(stored)
		if err != nil || !inst.WaitIdle(3*time.Second) {
			t.Fatal("startup", err)
		}
		snap := inst.Snapshot()
		if len(spec.Sources) != 1 || snap.Error != "" || !strings.Contains(strings.Join(bar.CollectTexts(snap.Panel), " "), "待完成 · 整理书架") || hits.Load() != want {
			t.Fatalf("hits=%d, panel=%v error=%q logs=%v", hits.Load(), bar.CollectTexts(snap.Panel), snap.Error, snap.Logs)
		}
		a.retireBar(sc.ID)
	}
	check(1)
	check(1) // Fresh results are revalidated by transformSource without another GET.
	if a.cache.OwnerSize(sc.ID) == 0 {
		t.Fatal("component cache missing")
	}
	if err := a.cache.ForgetOwner(sc.ID); err != nil {
		t.Fatal(err)
	}
	check(2)
}
