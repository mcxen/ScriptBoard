package barui

import "testing"

func BenchmarkEncodeQR(b *testing.B) {
	payload := "WIFI:T:WPA;S:ScriptBoard-Office-5G;P:paper-and-ink-2026;;"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m, ok := encodeQR(payload, qrECL)
		if !ok || m.size == 0 {
			b.Fatal("encodeQR failed")
		}
	}
}
