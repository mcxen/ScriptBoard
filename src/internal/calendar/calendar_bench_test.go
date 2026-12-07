package calendar

import (
	"testing"
	"time"
)

func BenchmarkMonthLookup42Days(b *testing.B) {
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local)
	days := make([]time.Time, 42)
	for i := range days {
		days[i] = start.AddDate(0, 0, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, d := range days {
			got := Lookup(d)
			if !got.Valid {
				b.Fatal("invalid day")
			}
		}
	}
}
