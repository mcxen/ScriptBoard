package community

import "testing"

func BenchmarkEmbeddedSnapshotLookup(b *testing.B) {
	if _, _, _, ok := EmbeddedSnapshot(); !ok {
		b.Skip("empty snapshot")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := EmbeddedWidget("agy-resets"); !ok {
			b.Fatal("missing agy-resets")
		}
	}
}
