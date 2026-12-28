package barui

import (
	"sync"
	"sync/atomic"
	"testing"

	"scriptboard/src/internal/bar"
)

// TestRenderPreviewConcurrentWorkers simulates multiple background preview
// workers (community cards, MCP bar_preview) calling RenderPreview and
// MeasurePanelHeight concurrently. Run with -race to guard Tester serialization.
func TestRenderPreviewConcurrentWorkers(t *testing.T) {
	snap := bar.Snapshot{
		Panel: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"preferredWidth": 300, "padding": 12, "gap": 8},
			Children: []*bar.Node{
				{Type: "Text", Props: map[string]any{"text": "Hello concurrent preview", "fontSize": 14}},
				{Type: "Box", Props: map[string]any{"height": 80}},
			},
		},
		Card: &bar.Node{
			Type:  "Column",
			Props: map[string]any{"padding": 12},
			Children: []*bar.Node{
				{Type: "Text", Props: map[string]any{"text": "Card 65.3", "fontSize": 16}},
			},
		},
	}

	var wg sync.WaitGroup
	errCh := make(chan string, 64)
	for w := 0; w < 6; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				dark := (i+id)%2 == 1
				th := ThemeFor(dark, false)
				if h := MeasurePanelHeight(snap, th, RenderOptions{Width: 300}); h <= 0 {
					errCh <- "MeasurePanelHeight returned non-positive height"
					return
				}
				res, err := RenderPreview(snap, PreviewOptions{Dark: dark, Width: 320, Scale: 1})
				if err != nil {
					errCh <- err.Error()
					return
				}
				if len(res.PNG) == 0 || res.PixelWidth <= 0 {
					errCh <- "RenderPreview returned empty PNG"
					return
				}
			}
		}(w)
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Error(msg)
	}
}

// TestRunPreviewTesterUsesRegisteredRunner verifies a registered live-window
// dispatcher is honored and that the lock is released after fn returns.
func TestRunPreviewTesterUsesRegisteredRunner(t *testing.T) {
	defer SetPreviewMainRunner(nil)
	jobs := make(chan func(), 16)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		for fn := range jobs {
			fn()
		}
	}()

	var depth atomic.Int32
	SetPreviewMainRunner(func(fn func()) {
		done := make(chan struct{})
		jobs <- func() {
			defer close(done)
			depth.Add(1)
			defer depth.Add(-1)
			fn()
		}
		<-done
	})

	doneCall := make(chan struct{})
	go func() {
		defer close(doneCall)
		RunPreviewTester(func() {
			if depth.Load() != 1 {
				t.Errorf("fn did not run inside registered runner")
			}
		})
		// A second sequential call must not deadlock on previewMu.
		RunPreviewTester(func() {})
	}()
	<-doneCall
	close(jobs)
	<-workerDone
}
