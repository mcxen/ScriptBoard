package main

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"image/jpeg"
	"scriptboard/src/internal/community"
	"sync"
	"testing"
	"time"
)

func localResizePreviewCatalog(t *testing.T, n int) *app {
	t.Helper()
	a := newTestApp(t)
	a.set.Offline = true
	a.set.ContentWidth = "full"
	a.comm.loaded = true
	a.comm.lastFetchedAt = time.Now()
	m := image.NewRGBA(image.Rect(0, 0, 480, 300))
	for y := range 300 {
		for x := range 480 {
			m.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), uint8((x + y) / 3), 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, m, &jpeg.Options{Quality: 82}); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		w := community.Widget{ID: fmt.Sprintf("fixture%02d", i), Name: fmt.Sprintf("Fixture %02d", i), Kind: "js", Category: "other", Version: "1.0.0", SHA256: fmt.Sprintf("%012x", i+1)}
		a.comm.items = append(a.comm.items, w)
		a.writeCommCachePreviewPNGs(w.ID, commSourceDigest(w), raw.Bytes(), raw.Bytes())
	}
	a.router.Push("/community")
	return a
}

// Deliberately larger than the 18-entry LRU. The 640-DIP breakpoint
// rebuilds the real community route; the exact same visible JPEGs must survive.
func TestCommunityPreviewWindowResizeReusesVisibleJPEGs(t *testing.T) {
	a := localResizePreviewCatalog(t, 24)
	tt := ui.NewTester(a.view, 1000, 630)
	frame := func() {
		for range 4 {
			tt.Frame()
		}
	}
	frame()
	id := func(i int) string { w := a.comm.items[i]; return w.ID + "@" + commSourceDigest(w) }
	first := a.comm.previews[id(0)]
	if first == nil || first.image(false) == nil || a.comm.previews[id(23)] != nil {
		t.Fatalf("initial viewport loaded the wrong set: %v", a.comm.previewOrder)
	}
	img := first.image(false)
	lastCount := len(a.comm.previews)
	for i := range 8 {
		tt.Resize(float32(630+(i%2)*370), 630)
		frame()
		a.bump()
		frame()
	}
	if a.comm.previews[id(0)] != first || first.image(false) != img || a.comm.previews[id(23)] != nil || len(a.comm.previews) != lastCount {
		t.Fatalf("redecoded or prefetched offscreen images: %v", a.comm.previewOrder)
	}
	if w, h := ui.ImageSize(img); w != float32(commPreviewMaxSide()) || h != float32(commPreviewMaxSide()*300/480) {
		t.Fatalf("wrong decoded thumbnail geometry %vx%v", w, h)
	}
	for range 5 {
		tt.Scroll(ui.Point{X: 740, Y: 470}, 0, 440)
		frame()
	}
	if len(a.comm.previews) <= lastCount {
		t.Fatalf("scrolling did not request new visible images: %v", a.comm.previewOrder)
	}
	if len(a.comm.previews) > commPreviewLimit() || a.comm.previewBytes > commPreviewMaxByteBudget() {
		t.Fatalf("cache over budget: %d, %d", len(a.comm.previews), a.comm.previewBytes)
	}
	a.router.Push("/settings")
	frame()
	if len(a.comm.previewLoading) != 0 || len(a.comm.previews) != 0 || a.comm.previewBytes != 0 {
		t.Fatal("leaving catalog retained previews")
	}
}

type manualCommJob struct {
	work  func() commPreviewResult
	apply func(commPreviewResult)
}

func manualCommunityPreviews(a *app) *[]manualCommJob {
	jobs := new([]manualCommJob)
	a.comm.previewExecutor = func(work func() commPreviewResult, apply func(commPreviewResult)) {
		*jobs = append(*jobs, manualCommJob{work, apply})
	}
	return jobs
}

// Drive native dispatch/completion ordering deterministically without opening a
// window, sleeping, or talking to a network. Real JPEGs go through the decoder.
func TestCommunityPreviewPendingWorkIsBoundedAndStaleResultsAreIgnored(t *testing.T) {
	a := localResizePreviewCatalog(t, 24)
	jobs := manualCommunityPreviews(a)
	var first *commPreviewEntry
	for i, w := range a.comm.items {
		e := a.ensureCommunityPreviewTheme(w, false)
		if i == 0 {
			first = e
		}
	}
	if len(*jobs) != commPreviewWorkers || len(a.comm.previewQueue.jobs) != 24-commPreviewWorkers {
		t.Fatalf("unbounded dispatch: started %d queued %d", len(*jobs), len(a.comm.previewQueue.jobs))
	}
	for range 16 {
		if e := a.ensureCommunityPreviewTheme(a.comm.items[0], false); e != first {
			t.Fatal("duplicate in-flight decode")
		}
	}
	// Decode once, then leave while the completed bitmap is still in the UI mailbox.
	late := (*jobs)[0].work()
	if late.light == nil {
		t.Fatal("offline JPEG did not decode")
	}
	a.releaseCommunityPreviews()
	if len(a.comm.previewQueue.jobs) != 0 || len(a.comm.previewLoading) != 0 {
		t.Fatal("obsolete requests remained queued")
	}
	current := a.ensureCommunityPreviewTheme(a.comm.items[0], false)
	(*jobs)[0].apply(late)
	for _, j := range (*jobs)[1:commPreviewWorkers] {
		if r := j.work(); r.light != nil || r.dark != nil {
			t.Fatal("canceled task still decoded")
		}
		j.apply(commPreviewResult{})
	}
	if current == first || len(a.comm.previews) != 0 || a.comm.previewBytes != 0 || !current.loading || first.image(false) != nil {
		t.Fatal("late completion revived or replaced the canceled entry")
	}
	if len(*jobs) != commPreviewWorkers+1 {
		t.Fatalf("new visible job not started: %d", len(*jobs))
	}
	last := (*jobs)[commPreviewWorkers]
	last.apply(last.work())
	if current.light == nil || len(a.comm.previews) != 1 || a.comm.previewQueue.active != 0 || len(a.comm.previewLoading) != 0 {
		t.Fatal("fresh entry did not drain normally")
	}
}

func TestCommunityPreviewCompletionOnlyRedrawsItsCard(t *testing.T) {
	a := localResizePreviewCatalog(t, 24)
	jobs := manualCommunityPreviews(a)
	tt := ui.NewTester(a.view, 1000, 630)
	for range 3 {
		tt.Frame()
	}
	rev := a.ensureRev().Peek()
	n := len(*jobs)
	if n == 0 || n > commPreviewWorkers {
		t.Fatalf("expected visible requests, got %d", n)
	}
	w := a.comm.items[0]
	e := a.ensureCommunityPreviewTheme(w, false)
	before := e.changed.Peek()
	j := (*jobs)[0]
	j.apply(j.work())
	for range 3 {
		tt.Frame()
	}
	if a.ensureRev().Peek() != rev || e.changed.Peek() != before+1 || len(*jobs) != n || e.light == nil {
		t.Fatalf("completion wasn't local: global rev %d→%d jobs %d→%d", rev, a.ensureRev().Peek(), n, len(*jobs))
	}
}

func TestCommunityPreviewThemeSwitchWhileInFlight(t *testing.T) {
	a := localResizePreviewCatalog(t, 1)
	jobs := manualCommunityPreviews(a)
	w := a.comm.items[0]
	dark := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.DynamicOn(dark.Get, func(d bool) {
			a.communityPreviewView(w, d, func(e *commPreviewEntry) {
				if img := e.image(d); img != nil {
					ui.Image(func() ui.ImageSource { return img })
				}
			})
		})
	}, 400, 240)
	e := a.ensureCommunityPreviewTheme(w, false)
	dark.Set(true)
	tt.Frame()
	if len(*jobs) != 1 {
		t.Fatal("switch spawned a duplicate initial decode")
	}
	j := (*jobs)[0]
	j.apply(j.work())
	tt.Frame()
	if len(*jobs) != 2 {
		t.Fatalf("missing dark follow-up: %d jobs", len(*jobs))
	}
	j = (*jobs)[1]
	j.apply(j.work())
	tt.Frame()
	if e.dark == nil || e.light == nil || e.dark == e.light || e.loading || a.comm.previewQueue.active != 0 {
		t.Fatal("separate theme variants failed to settle")
	}
	for range 3 {
		dark.Set(false)
		tt.Frame()
		dark.Set(true)
		tt.Frame()
	}
	if len(*jobs) != 2 {
		t.Fatal("theme toggling redecoded already cached variants")
	}
}

// Three waves of real background JPEG workers, synchronized rather than timed.
// This exercises the same postQuiet/main-thread handoff the native window uses.
func TestCommunityPreviewAsyncDragSettles(t *testing.T) {
	a := localResizePreviewCatalog(t, 24)
	var workers sync.WaitGroup
	started := 0
	a.comm.previewExecutor = func(work func() commPreviewResult, apply func(commPreviewResult)) {
		started++
		workers.Add(1)
		go func() { defer workers.Done(); r := work(); a.postQuiet(func() { apply(r) }) }()
	}
	tt := ui.NewTester(a.view, 1000, 630)
	frame := func() {
		for range 3 {
			tt.Frame()
		}
	}
	frame()
	for wave := range 3 {
		for i := range 8 {
			tt.Resize(float32(630+(i%2)*370), 630)
			frame()
		}
		for range 4 {
			workers.Wait()
			a.drainHeadlessPosts()
			frame()
		}
		if a.comm.previewQueue.active != 0 || len(a.comm.previewQueue.jobs) != 0 || len(a.comm.previewLoading) != 0 {
			t.Fatalf("wave %d did not go idle", wave)
		}
		if n := len(a.comm.previews); n == 0 || started != n {
			t.Fatalf("wave %d: %d JPEG jobs for %d visible/near-visible keys", wave, started, n)
		}
	}
}
