package cache

import (
	"fmt"
	"testing"
)

func seedBenchCache(b *testing.B, n int) *Store {
	b.Helper()
	s := Open(b.TempDir())
	for i := 0; i < n; i++ {
		_ = s.Put(fmt.Sprintf("https://example.com/api/%d", i), []byte(fmt.Sprintf(`{"v":%d}`, i)), t0)
		_ = s.PutResultOf("script-a", fmt.Sprintf("key-%d", i), []byte(fmt.Sprintf(`{"big":"%d"}`, i)), t0)
	}
	return s
}

func BenchmarkStoreSize200(b *testing.B) {
	s := seedBenchCache(b, 100) // ~300 files (src + hist + res)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if s.Size() == 0 {
			b.Fatal("zero size")
		}
	}
}

func BenchmarkStorePutResultOf200(b *testing.B) {
	s := seedBenchCache(b, 100)
	payload := []byte(`{"big":"65.3","sub":"ok"}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.PutResultOf("script-a", "hot-key", payload, t0); err != nil {
			b.Fatal(err)
		}
	}
}
