package fabric

import (
	"testing"
	"time"

	"scriptboard/src/internal/cache"
)

func TestDataCacheDeletePrefixPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

	st1 := cache.Open(dir)
	dc1 := NewDataCache(st1, func() time.Time { return now })
	dc1.Put("fabric:comp-a:op1:1:111", map[string]any{"v": 1}, now)
	dc1.Put("fabric:comp-b:op1:1:222", map[string]any{"v": 2}, now)

	if removed := dc1.DeletePrefix("fabric:comp-a:"); removed == 0 {
		t.Fatalf("expected DeletePrefix to remove at least 1 entry")
	}

	// Simulate app restart with fresh cache.Store + DataCache instances.
	st2 := cache.Open(dir)
	dc2 := NewDataCache(st2, func() time.Time { return now.Add(time.Second) })
	if _, _, ok := dc2.Get("fabric:comp-a:op1:1:111", time.Hour); ok {
		t.Fatalf("deleted fabric prefix resurrected after restart")
	}
	if v, _, ok := dc2.Get("fabric:comp-b:op1:1:222", time.Hour); !ok || v == nil {
		t.Fatalf("unrelated fabric entry was lost after restart")
	}
}
