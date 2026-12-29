package mcpsvc

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"scriptboard/src/internal/community"
)

type sbaTestHost struct {
	raw       []byte
	previous  []byte
	installed SBAInstalled
	calls     int
}

func (h *sbaTestHost) InstallSBA(_ context.Context, raw []byte, id string) (SBAInstalled, error) {
	h.calls++
	b, e := community.OpenComponentPackage(raw)
	if e != nil {
		return SBAInstalled{}, e
	}
	h.previous = h.raw
	h.raw = raw
	h.installed = SBAInstalled{ID: id, ComponentID: "local-id", Version: b.Detail.SBA.Manifest.Version, HasPrevious: h.previous != nil}
	return h.installed, nil
}
func (h *sbaTestHost) ListSBA(context.Context) ([]SBAInstalled, error) {
	if h.raw == nil {
		return nil, nil
	}
	return []SBAInstalled{h.installed}, nil
}
func (h *sbaTestHost) ExportSBA(_ context.Context, _ string, prev bool) ([]byte, error) {
	if prev {
		return h.previous, nil
	}
	return h.raw, nil
}
func TestSBAMCPAttachedArtifacts(t *testing.T) {
	blob := func(ver string) []byte {
		b, e := community.PackSBA(community.WidgetBundle{Detail: community.WidgetDetail{Manifest: community.Widget{ID: "test-sba", Name: "Test", Version: ver, Kind: "table"}, Source: `{"columns":["Day"]}`, Readme: "private authored notes"}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	b1, b2 := blob("1.0.0"), blob("2.0.0")
	args := func(b []byte) map[string]any {
		return map[string]any{"packageBase64": base64.StdEncoding.EncodeToString(b)}
	}
	h := &sbaTestHost{}
	ro := false
	srv := Server{SBAHost: h, ReadOnly: func() bool { return ro }}
	check := func(s Server, name string, a map[string]any, wantErr bool) string {
		t.Helper()
		out, err := callMCPTool(t, s, name, a)
		if err != wantErr {
			t.Fatalf("%s: %v %s", name, err, out)
		}
		return out
	}
	found := map[string]bool{}
	for _, tool := range AllTools() {
		found[tool.Name] = true
	}
	for _, n := range []string{"sba_inspect", "sba_install", "sba_list", "sba_export"} {
		if !found[n] {
			t.Fatal("missing tool", n)
		}
	}
	out := check(Server{}, "sba_inspect", args(b1), false)
	if !strings.Contains(out, `"adapter": "table"`) || strings.Contains(out, "private authored notes") || strings.Contains(out, "columns") {
		t.Fatal(out)
	}
	check(Server{}, "sba_install", args(b1), true)
	check(Server{}, "sba_list", nil, true)
	check(Server{}, "sba_export", map[string]any{"id": "test-sba"}, true)
	check(srv, "sba_inspect", map[string]any{"packageBase64": "?"}, true)
	check(srv, "sba_inspect", map[string]any{"file": "/not-allowed"}, true)
	check(srv, "sba_install", args([]byte("invalid archive")), true)
	ro = true
	check(srv, "sba_install", args(b1), true)
	check(srv, "sba_inspect", args(b1), false)
	check(srv, "sba_list", nil, false)
	if h.calls != 0 {
		t.Fatal("mutation callback invoked")
	}
	ro = false
	check(srv, "sba_install", args(b1), false)
	check(srv, "sba_install", args(b2), false)
	ro = true
	out = check(srv, "sba_list", nil, false)
	if !strings.Contains(out, `"hasPrevious": true`) || !strings.Contains(out, "2.0.0") {
		t.Fatal(out)
	}
	for _, prev := range []bool{false, true} {
		out = check(srv, "sba_export", map[string]any{"id": "test-sba", "previous": prev}, false)
		var v struct {
			PackageBase64 string `json:"packageBase64"`
		}
		if e := json.Unmarshal([]byte(out), &v); e != nil {
			t.Fatal(e)
		}
		got, e := base64.StdEncoding.DecodeString(v.PackageBase64)
		if e != nil {
			t.Fatal(e)
		}
		want := b2
		if prev {
			want = b1
		}
		if !bytes.Equal(want, got) {
			t.Fatal("archive changed")
		}
	}
}
