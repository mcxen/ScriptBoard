package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixtureLogs writes made-up Claude Code logs, so that no test or screenshot
// reads the logs of whoever runs it.
func fixtureLogs(t *testing.T, now time.Time) string {
	t.Helper()
	dir := t.TempDir()
	var lines []string
	models := []string{"claude-opus-5-5", "claude-sonnet-5-5", "claude-haiku-5-5"}
	weights := []int{60, 130, 25}
	id := 0
	for d := 12; d >= 0; d-- {
		for k, m := range models {
			id++
			at := now.AddDate(0, 0, -d).Add(-time.Duration(k) * time.Hour)
			lines = append(lines, fmt.Sprintf(`{"timestamp":%q,"requestId":"r%d","message":{"id":"m%d","model":%q,"usage":{"input_tokens":100,"output_tokens":%d,"cache_creation_input_tokens":5000,"cache_read_input_tokens":%d}}}`,
				at.UTC().Format(time.RFC3339Nano), id, id, m, 3000*weights[k]/10, 40000*weights[k]/10))
		}
	}
	p := filepath.Join(dir, "proj", "s.jsonl")
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A card's size can be changed with the button in its header, and the choice
// is kept.
func TestCardSizeButton(t *testing.T) {
	a := newTestApp(t)
	if got := a.sizeOf("weight"); got != 1 {
		t.Fatalf("default size %d", got)
	}
	a.setSize("weight", 2)
	if got := a.boxOf("weight").Span; got != gridSpans[2] {
		t.Errorf("span %d after setSize(2)", got)
	}
	if got := a.store.Settings().Components["weight"].Home.Box.Span; got != gridSpans[2] {
		t.Errorf("the size was not saved: span %d", got)
	}
	a.setAllSizes(0)
	if got := a.boxOf("weight").Span; got != gridSpans[0] {
		t.Errorf("size %d after setAllSizes(0), want the override gone", got)
	}
}
