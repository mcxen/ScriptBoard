package barui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPruneAuthVideoCacheLimitAndTTL(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()

	// Expired file (> 24h)
	expired := filepath.Join(dir, "expired.mp4")
	if err := os.WriteFile(expired, make([]byte, 1024), 0o600); err != nil {
		t.Fatal(err)
	}
	oldTime := now.Add(-30 * time.Hour)
	_ = os.Chtimes(expired, oldTime, oldTime)

	// 6 fresh files (10 KiB each), limit maxFiles=5, maxBytes=35 KiB.
	var newest string
	for i := 0; i < 6; i++ {
		p := filepath.Join(dir, fmt.Sprintf("v%d.mp4", i))
		if err := os.WriteFile(p, make([]byte, 10<<10), 0o600); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(time.Duration(i-6) * time.Minute)
		_ = os.Chtimes(p, mt, mt)
		newest = p
	}

	pruneAuthVideoCache(dir, newest, 35<<10, 5, 24*time.Hour)

	if _, err := os.Stat(expired); !os.IsNotExist(err) {
		t.Fatalf("expired video should have been deleted")
	}
	if _, err := os.Stat(newest); err != nil {
		t.Fatalf("keepPath newest video was unexpectedly deleted: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, e := range entries {
		fi, _ := e.Info()
		total += fi.Size()
	}
	if len(entries) > 5 || total > 35<<10 {
		t.Fatalf("video cache exceeded limits: files=%d bytes=%d", len(entries), total)
	}
}

func TestPruneDiskCacheBytesAndTTL(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()

	expired := filepath.Join(dir, "old.img")
	_ = os.WriteFile(expired, make([]byte, 4<<10), 0o644)
	_ = os.Chtimes(expired, now.Add(-10*24*time.Hour), now.Add(-10*24*time.Hour))

	for i := 0; i < 5; i++ {
		p := filepath.Join(dir, fmt.Sprintf("f%d.img", i))
		_ = os.WriteFile(p, make([]byte, 10<<10), 0o644)
		mt := now.Add(time.Duration(i-5) * time.Minute)
		_ = os.Chtimes(p, mt, mt)
	}

	PruneDiskCache(dir, 4, 25<<10, 7*24*time.Hour)

	if _, err := os.Stat(expired); !os.IsNotExist(err) {
		t.Fatalf("expired .img should have been removed")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, e := range entries {
		fi, _ := e.Info()
		total += fi.Size()
	}
	if len(entries) > 4 || total > 25<<10 {
		t.Fatalf("disk image cache exceeded limits: files=%d bytes=%d", len(entries), total)
	}
}

func TestNormalizeImageKeyAndBoundedFailMap(t *testing.T) {
	ClearImageCache()
	bigData := "data:image/png;base64," + strings.Repeat("A", 50000)
	k := normalizeImageKey(bigData)
	if !strings.HasPrefix(k, "data-sha256:") || len(k) > 64 {
		t.Fatalf("expected compact sha256 key, got len=%d %q", len(k), k)
	}
	if got := normalizeImageKey("https://example.com/a.png"); got != "https://example.com/a.png" {
		t.Fatalf("non-data URL altered: %q", got)
	}

	imgCacheMu.Lock()
	now := time.Now()
	for i := 0; i < barImageFailCacheLimit+50; i++ {
		recordImageFailLocked(fmt.Sprintf("k-%d", i), now.Add(time.Duration(i)*time.Millisecond))
	}
	n := len(imgFailedAt)
	imgCacheMu.Unlock()
	if n > barImageFailCacheLimit {
		t.Fatalf("imgFailedAt grew to %d > limit %d", n, barImageFailCacheLimit)
	}
	ClearImageCache()
}
