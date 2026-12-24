package fabric

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestInspectDetailFields(t *testing.T) {
	payload := []any{map[string]any{
		"count": 12345.67891,
		"empty": nil,
		"name":  strings.Repeat("设备", 380),
		"tags":  []any{"east", "west"},
	}}
	view := BuildInspectView(nil, payload, "", time.Now())
	if view.RawJSON != "" {
		t.Fatalf("expected BuildInspectView to defer payload JSON serialization, got %d bytes", len(view.RawJSON))
	}
	if view.Items[0].RawJSON != "" {
		t.Fatalf("expected BuildInspectView to defer item JSON serialization, got %d bytes", len(view.Items[0].RawJSON))
	}
	item := &view.Items[0]
	if !item.HasRaw() {
		t.Fatal("expected item.HasRaw() to be true")
	}
	fields := item.DetailFields()
	if len(fields) != 4 || fields[0].Name != "count" || fields[0].Value != "12345.67891" ||
		fields[1].Value != "—" || fields[2].Value != strings.Repeat("设备", 380) ||
		!strings.Contains(fields[3].Value, `"west"`) {
		t.Fatalf("unexpected field projection %+v", fields)
	}
	itemJSON := item.PrettyJSON()
	viewJSON := view.PrettyJSON()
	if itemJSON == "" || viewJSON == "" {
		t.Fatal("expected lazy PrettyJSON to format non-empty JSON")
	}
	if !utf8.ValidString(itemJSON) || !utf8.ValidString(viewJSON) || !utf8.ValidString(formatCompactPrettyJSON("设备", 2)) {
		t.Fatal("truncated JSON preview splits a UTF-8 character")
	}
	if item.RawJSON != itemJSON || view.RawJSON != viewJSON {
		t.Fatal("expected PrettyJSON to memoize result on receiver")
	}
}

func TestBuildInspectViewDeclaredAndFiltered(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	spec := &InspectSpec{
		DefaultView: "items",
		Metrics: []InspectMetric{
			{Label: "Reachable", Path: "reachableCount", Format: "number", Tone: "success"},
			{Label: "Issues", Path: "issueCount", Format: "number", Tone: "danger"},
			{Label: "Ratio", Path: "ratio", Format: "percent", Tone: "accent"},
		},
		Items: &InspectItems{
			Path:     "groups",
			Title:    "name",
			Subtitle: "id",
			Badge:    "status",
			Value:    "domains.length",
			ToneMap: map[string]string{
				"UP":   "success",
				"DOWN": "danger",
			},
		},
		FilterFields: []string{"name", "id", "status"},
	}
	payload := map[string]any{
		"reachableCount": float64(14),
		"issueCount":     float64(2),
		"ratio":          0.875,
		"groups": []any{
			map[string]any{"id": "libgen", "name": "Library Genesis", "status": "UP", "domains": []any{"a", "b", "c"}},
			map[string]any{"id": "scihub", "name": "Sci-Hub", "status": "DOWN", "domains": []any{"d"}},
		},
	}

	view := BuildInspectView(spec, payload, "", now)
	if len(view.Metrics) != 3 {
		t.Fatalf("metrics len = %d, want 3", len(view.Metrics))
	}
	if view.Metrics[0].Value != "14" || view.Metrics[2].Value != "88%" {
		t.Fatalf("unexpected metrics: %+v", view.Metrics)
	}
	if view.TotalItems != 2 || len(view.Items) != 2 {
		t.Fatalf("items = %d/%d, want 2/2", len(view.Items), view.TotalItems)
	}
	if view.Items[0].Value != "3" || view.Items[0].Tone != "success" {
		t.Fatalf("first item = %+v", view.Items[0])
	}
	if view.Items[1].Tone != "danger" {
		t.Fatalf("second item tone = %q, want danger", view.Items[1].Tone)
	}

	filtered := BuildInspectView(spec, payload, "sci", now)
	if filtered.TotalItems != 2 || len(filtered.Items) != 1 || filtered.Items[0].Title != "Sci-Hub" {
		t.Fatalf("filtered = %+v", filtered.Items)
	}
	if len(filtered.Rows) != 1 {
		t.Fatalf("filtered table rows = %d, want 1", len(filtered.Rows))
	}
}

func TestBuildInspectViewZeroConfigAutoInference(t *testing.T) {
	payload := map[string]any{
		"total": float64(5),
		"ok":    true,
		"devices": []any{
			map[string]any{"id": "cam-1", "name": "Living Room Cam", "status": "ONLINE", "latencyMs": float64(18)},
			map[string]any{"id": "plug-2", "name": "Desk Plug", "status": "OFFLINE", "latencyMs": float64(0)},
		},
	}
	view := BuildInspectView(nil, payload, "cam", time.Now())
	if len(view.Metrics) == 0 {
		t.Fatalf("expected inferred metrics")
	}
	if view.TotalItems != 2 || len(view.Items) != 1 {
		t.Fatalf("expected 1/2 filtered inferred items, got %d/%d", len(view.Items), view.TotalItems)
	}
	if view.Items[0].Title != "Living Room Cam" || view.Items[0].Tone != "success" {
		t.Fatalf("unexpected inferred item: %+v", view.Items[0])
	}
}

func TestServicePeekAndClearOperationCache(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	curNow := now
	svc := NewService(Options{
		DataDir: t.TempDir(),
		Now:     func() time.Time { return curNow },
	})
	svc.RegisterComponent(ComponentRegistration{
		Decl: DataDecl{
			ID:      "sensor-hub",
			Version: "1.0.0",
			Mode:    ModeDataOnly,
			Operations: map[string]OperationSpec{
				"readings": {
					Kind:         KindSource,
					OutputSchema: "sensor.v1",
					Cache:        &CachePolicy{TTLSeconds: 60},
				},
			},
		},
		Handlers: map[string]NativeOpFunc{
			"readings": func(context.Context, *OpCall) (any, error) {
				return map[string]any{
					"count": 2,
					"items": []any{
						map[string]any{"name": "Temp", "value": 23.5, "status": "OK"},
						map[string]any{"name": "Humid", "value": 51, "status": "OK"},
					},
				}, nil
			},
		},
	})

	if _, ok := svc.PeekOperation("sensor-hub", "readings"); ok {
		t.Fatalf("expected empty peek before invocation")
	}
	if _, err := svc.Invoke(context.Background(), "sensor-hub", "readings", nil, InvokeOptions{}); err != nil {
		t.Fatalf("Invoke: %v", err)
	}
	snap, ok := svc.PeekOperation("sensor-hub", "readings")
	if !ok || snap.Stale || snap.Data == nil {
		t.Fatalf("expected fresh peek snapshot, got ok=%v snap=%+v", ok, snap)
	}
	curNow = curNow.Add(120 * time.Second)
	snap, ok = svc.PeekOperation("sensor-hub", "readings")
	if !ok || !snap.Stale {
		t.Fatalf("expected stale peek after TTL expiry, got ok=%v stale=%v", ok, snap.Stale)
	}
	if removed := svc.ClearOperationCache("sensor-hub", "readings"); removed == 0 {
		t.Fatalf("expected ClearOperationCache to remove entries")
	}
	if _, ok := svc.PeekOperation("sensor-hub", "readings"); ok {
		t.Fatalf("expected empty peek after ClearOperationCache")
	}
}

func TestServicePeekOperationReadOnly(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	curNow := now
	svc := NewService(Options{
		DataDir: t.TempDir(),
		Now:     func() time.Time { return curNow },
	})
	svc.RegisterComponent(ComponentRegistration{
		Decl: DataDecl{
			ID:      "sensor-ro",
			Version: "1.0.0",
			Mode:    ModeDataOnly,
			Operations: map[string]OperationSpec{
				"readings": {
					Kind:  KindSource,
					Cache: &CachePolicy{TTLSeconds: 60},
				},
			},
		},
		Handlers: map[string]NativeOpFunc{
			"readings": func(context.Context, *OpCall) (any, error) {
				return map[string]any{"count": 2}, nil
			},
		},
	})
	if _, ok := svc.PeekOperationReadOnly("sensor-ro", "readings"); ok {
		t.Fatalf("expected empty read-only peek before invocation")
	}
	if _, err := svc.Invoke(context.Background(), "sensor-ro", "readings", nil, InvokeOptions{}); err != nil {
		t.Fatalf("Invoke: %v", err)
	}
	snap, ok := svc.PeekOperationReadOnly("sensor-ro", "readings")
	if !ok || snap.Stale || snap.Data == nil {
		t.Fatalf("expected fresh read-only snapshot, got ok=%v snap=%+v", ok, snap)
	}
	curNow = curNow.Add(120 * time.Second)
	snap, ok = svc.PeekOperationReadOnly("sensor-ro", "readings")
	if !ok || !snap.Stale {
		t.Fatalf("expected stale read-only snapshot after TTL expiry, got ok=%v stale=%v", ok, snap.Stale)
	}
	svc.ClearOperationCache("sensor-ro", "readings")
	if _, ok := svc.PeekOperationReadOnly("sensor-ro", "readings"); ok {
		t.Fatalf("expected empty read-only peek after ClearOperationCache")
	}
}

func TestInspectCacheMemoization(t *testing.T) {
	baseTime := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	spec := &InspectSpec{
		Items: &InspectItems{Path: "items", Title: "name", Subtitle: "room"},
	}
	payload := map[string]any{
		"items": []any{
			map[string]any{"name": "Alpha", "room": "R1"},
			map[string]any{"name": "Beta", "room": "R2"},
		},
	}

	var cache InspectCache
	v1 := cache.Get(spec, payload, "trace-1", baseTime, "", baseTime)
	if len(v1.Items) != 2 || v1.RawJSON != "" {
		t.Fatalf("unexpected initial view: items=%d rawLen=%d", len(v1.Items), len(v1.RawJSON))
	}
	// Populate lazy JSON on the cached view and verify subsequent cache hit retains it.
	raw := v1.PrettyJSON()
	if raw == "" {
		t.Fatal("expected non-empty PrettyJSON")
	}
	v2 := cache.Get(spec, payload, "trace-1", baseTime, "", baseTime.Add(30*time.Second))
	if v2 != v1 || v2.RawJSON != raw {
		t.Fatal("expected cache hit to reuse InspectView and memoized PrettyJSON")
	}

	// Filter change invalidates projection.
	v3 := cache.Get(spec, payload, "trace-1", baseTime, "beta", baseTime.Add(30*time.Second))
	if len(v3.Items) != 1 || v3.Items[0].Title != "Beta" || v3.RawJSON != "" {
		t.Fatalf("expected filter change to rebuild cleanly, got items=%+v rawLen=%d", v3.Items, len(v3.RawJSON))
	}

	// Version change invalidates projection.
	payload2 := map[string]any{
		"items": []any{map[string]any{"name": "Gamma", "room": "R3"}},
	}
	v4 := cache.Get(spec, payload2, "trace-2", baseTime, "", baseTime.Add(30*time.Second))
	if len(v4.Items) != 1 || v4.Items[0].Title != "Gamma" {
		t.Fatalf("expected version change to rebuild, got %+v", v4.Items)
	}

	// Relative-time metrics refresh when now advances to a new second.
	relSpec := &InspectSpec{
		Metrics: []InspectMetric{{Label: "Age", Path: "updatedAt", Format: "relative"}},
	}
	relPayload := map[string]any{"updatedAt": baseTime.Format(time.RFC3339)}
	vr1 := cache.Get(relSpec, relPayload, "trace-rel", baseTime, "", baseTime.Add(5*time.Second))
	if vr1.Metrics[0].Value != "5s" {
		t.Fatalf("got %q, want 5s", vr1.Metrics[0].Value)
	}
	vr2 := cache.Get(relSpec, relPayload, "trace-rel", baseTime, "", baseTime.Add(12*time.Second))
	if vr2.Metrics[0].Value != "12s" {
		t.Fatalf("expected relative metric to refresh on new second, got %q", vr2.Metrics[0].Value)
	}
}

func makeBenchmarkInspectPayload(n int) (*InspectSpec, map[string]any) {
	spec := &InspectSpec{
		DefaultView: "items",
		Metrics: []InspectMetric{
			{Label: "Total", Path: "total", Format: "number"},
			{Label: "Online", Path: "online", Format: "number", Tone: "success"},
		},
		Items: &InspectItems{
			Path:     "items",
			Title:    "name",
			Subtitle: "room",
			Badge:    "status",
			Value:    "latency",
			Meta:     "serial",
			ToneMap:  map[string]string{"ONLINE": "success", "DEGRADED": "warning"},
		},
		FilterFields: []string{"name", "room", "serial", "status"},
	}
	items := make([]any, n)
	notes := strings.Repeat("x", 250)
	for i := 0; i < n; i++ {
		status := "ONLINE"
		if i%10 == 0 {
			status = "DEGRADED"
		}
		items[i] = map[string]any{
			"name":    fmt.Sprintf("Device %d", i+1),
			"room":    fmt.Sprintf("Room %d", i+1),
			"serial":  fmt.Sprintf("SN-%04d", i+1),
			"status":  status,
			"latency": fmt.Sprintf("%d ms", 10+(i%90)),
			"notes":   notes,
		}
	}
	payload := map[string]any{
		"total":  n,
		"online": n - (n+9)/10,
		"items":  items,
	}
	return spec, payload
}

func BenchmarkBuildInspectViewDetail(b *testing.B) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	for _, count := range []int{500, 2000} {
		spec, payload := makeBenchmarkInspectPayload(count)
		b.Run(fmt.Sprintf("cold_lazy/items=%d/nofilter", count), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = BuildInspectView(spec, payload, "", now)
			}
		})
		b.Run(fmt.Sprintf("cold_lazy/items=%d/filter", count), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = BuildInspectView(spec, payload, "Device 20", now)
			}
		})
		b.Run(fmt.Sprintf("cached_frame/items=%d/nofilter", count), func(b *testing.B) {
			var cache InspectCache
			_ = cache.Get(spec, payload, "trace-bench", now, "", now)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = cache.Get(spec, payload, "trace-bench", now, "", now)
			}
		})
		b.Run(fmt.Sprintf("cached_frame/items=%d/json_view", count), func(b *testing.B) {
			var cache InspectCache
			v := cache.Get(spec, payload, "trace-bench", now, "", now)
			_ = v.PrettyJSON()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cur := cache.Get(spec, payload, "trace-bench", now, "", now)
				_ = cur.PrettyJSON()
			}
		})
	}
}
