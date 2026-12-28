package jshost

import (
	"testing"
	"time"
)

func TestZonedPartsDST(t *testing.T) {
	winter := time.Date(2026, 1, 15, 17, 30, 0, 0, time.UTC).UnixMilli()
	summer := time.Date(2026, 7, 15, 17, 30, 0, 0, time.UTC).UnixMilli()

	pw, ok := ZonedParts(winter, "America/New_York")
	if !ok {
		t.Fatal("America/New_York not found in embedded tzdata")
	}
	if pw["hour"] != 12 || pw["offsetMinutes"] != -300 {
		t.Fatalf("winter NY parts = %+v", pw)
	}
	ps, ok := ZonedParts(summer, "America/New_York")
	if !ok {
		t.Fatal("America/New_York summer lookup failed")
	}
	if ps["hour"] != 13 || ps["offsetMinutes"] != -240 {
		t.Fatalf("summer NY parts = %+v", ps)
	}

	// Half-hour offset zone and local-day crossing.
	ph, ok := ZonedParts(time.Date(2026, 1, 1, 16, 30, 0, 0, time.UTC).UnixMilli(), "Asia/Kolkata")
	if !ok || ph["day"] != 1 || ph["hour"] != 22 || ph["minute"] != 0 || ph["offsetMinutes"] != 330 {
		t.Fatalf("Kolkata midnight crossing = %+v ok=%v", ph, ok)
	}
}

func TestZonedPartsInvalidZone(t *testing.T) {
	bad := []string{"", "../etc/passwd", "../../usr/share/zoneinfo/Asia/Shanghai", "/etc/localtime", "No/Such_City_ZZ", "Asia//Tokyo", "Asia/\x00Tokyo"}
	for _, z := range bad {
		if _, ok := ZonedParts(1700000000000, z); ok {
			t.Errorf("expected %q to be rejected", z)
		}
	}
}
