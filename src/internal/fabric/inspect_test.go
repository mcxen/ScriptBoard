package fabric

import (
	"context"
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
	item := view.Items[0]
	fields := item.DetailFields()
	if len(fields) != 4 || fields[0].Name != "count" || fields[0].Value != "12345.67891" ||
		fields[1].Value != "—" || fields[2].Value != strings.Repeat("设备", 380) ||
		!strings.Contains(fields[3].Value, `"west"`) {
		t.Fatalf("unexpected field projection %+v", fields)
	}
	if !utf8.ValidString(item.RawJSON) || !utf8.ValidString(formatCompactPrettyJSON("设备", 2)) {
		t.Fatal("truncated JSON preview splits a UTF-8 character")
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
