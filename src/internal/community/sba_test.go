package community

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"scriptboard/src/internal/sba"
)

func sampleBundle(t *testing.T) WidgetBundle {
	t.Helper()
	b, err := ReadSBADir(os.DirFS("../../../examples/sba/waterlog"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func nativeBundle(t *testing.T, k, s string) WidgetBundle {
	t.Helper()
	return WidgetBundle{Detail: WidgetDetail{Manifest: Widget{ID: "demo", Name: "Demo", Kind: k, Version: "1.0.0"}, Source: s}}
}

func TestSBAOfflinePackageRoundTrip(t *testing.T) {
	b := sampleBundle(t)
	blob, e := PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	rest, e := OpenComponentPackage(blob)
	if e != nil {
		t.Fatal(e)
	}
	c := rest.Detail.SBA
	if c == nil || c.ProviderSource != b.Detail.SBA.ProviderSource || rest.Detail.Manifest.Kind != "bar" || !strings.Contains(rest.Detail.Source, "function model(") {
		t.Fatal("adapter lost original source or runtime target")
	}
	if !bytes.Equal(rest.PreviewDark, b.PreviewDark) || !bytes.Equal(rest.PreviewLight, b.PreviewLight) || len(c.Definition.Extensions["example.notes"]) == 0 {
		t.Fatal("lost optional resources")
	}
	paths := c.Listing().Windows
	if c.Listing().PrimaryWindow != "home" || !slices.Equal(paths, sba.WindowOrder) {
		t.Fatal(paths)
	}
	again, e := PackSBA(rest)
	if e != nil || !bytes.Equal(again, blob) {
		t.Fatalf("non-deterministic publication: %v", e)
	}
	z, _ := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	for _, f := range z.File {
		if strings.Contains(f.Name, ".git") || strings.HasSuffix(f.Name, ".sba") {
			t.Fatal(f.Name)
		}
	}
}
func TestSBALegacyAndUnexecutedSource(t *testing.T) {
	for _, tt := range []struct{ k, s string }{{"bar", "<bar id=\"native\">untouched</bar>"}, {"js", "throw Error('Never run while listing'); export function meta(){return {name:'Native'}}"}} {
		t.Run(tt.k, func(t *testing.T) {
			before := nativeBundle(t, tt.k, tt.s)
			legacy, e := PackWidgetZip(before)
			if e != nil {
				t.Fatal(e)
			}
			opened, e := OpenComponentPackage(legacy)
			if e != nil || opened.Detail.SBA != nil || opened.Detail.Source != tt.s {
				t.Fatal(e)
			}
			blob, e := PackSBA(opened)
			if e != nil {
				t.Fatal(e)
			}
			r, e := OpenComponentPackage(blob)
			if e != nil || r.Detail.Source != tt.s || r.Detail.Manifest.Kind != tt.k || r.Detail.SBA.Listing().ViewPolicy != "native" {
				t.Fatal(e)
			}
		})
	}
}
func TestSBARejectsUnusableDefinitionsAndResources(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*WidgetBundle)
	}{
		{"future_envelope", func(b *WidgetBundle) { b.Detail.SBA.Manifest.FormatVersion = 4 }},
		{"future_host", func(b *WidgetBundle) { b.Detail.SBA.Manifest.HostAPI.Min = 2 }},
		{"future_ir", func(b *WidgetBundle) { b.Detail.SBA.Definition.IRVersion = 4 }},
		{"missing_view", func(b *WidgetBundle) { delete(b.Detail.SBA.Definition.Views, "compact") }},
		{"unknown_required_feature", func(b *WidgetBundle) { b.Detail.SBA.Definition.Requires = []string{"other.plugin/12"} }},
		{"conflicting_source_alias", func(b *WidgetBundle) { b.Detail.SBA.Manifest.File = "different.js" }},
		{"missing_preview", func(b *WidgetBundle) { b.PreviewLight = nil }},
		{"unknown_primary", func(b *WidgetBundle) { b.Detail.SBA.Manifest.Presentation.PrimaryWindow = "invalid" }},
		{"duplicate_binding_source", func(b *WidgetBundle) { b.Detail.SBA.Manifest.Presentation.Windows = []string{"panel"} }},
		{"id_with_slash", func(b *WidgetBundle) { b.Detail.SBA.Manifest.ID = "example/demo" }},
		{"duplicate_feature", func(b *WidgetBundle) { b.Detail.SBA.Definition.Requires = []string{"windows.v1", "windows.v1"} }},
		{"invalid_number", func(b *WidgetBundle) { b.Detail.SBA.Definition.Params[0].Default = "NaN" }},
		{"reserved_key", func(b *WidgetBundle) { b.Detail.SBA.Definition.Params[0].ID = "__proto__" }},
		{"blank_key", func(b *WidgetBundle) { b.Detail.SBA.Definition.Views["compact"].Fields[0].Key = " " }},
		{"invalid_preview", func(b *WidgetBundle) { b.PreviewLight = []byte("not an image") }},
		{"conflicting_image_path", func(b *WidgetBundle) { b.Detail.SBA.Manifest.PreviewDark = b.Detail.SBA.Manifest.Preview }},
		{"duplicate_params", func(b *WidgetBundle) {
			p := b.Detail.SBA.Definition.Params[0]
			b.Detail.SBA.Definition.Params = append(b.Detail.SBA.Definition.Params, p)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := sampleBundle(t)
			tt.change(&b)
			if _, e := PackSBA(b); e == nil {
				t.Fatal("accepted incompatible definition")
			}
		})
	}
}
func TestSBATableTemplatesNoPersonalRows(t *testing.T) {
	for _, s := range []string{`{"columns":["Day"],"rows":[["my own row"]]}`, `{"columns":[""],"metric":"personal"}`, `{"rows":[]}`} {
		if _, e := PackSBA(nativeBundle(t, "table", s)); e == nil {
			t.Fatal("not a table template", s)
		}
	}
	b, e := PackSBA(nativeBundle(t, "table", `{"columns":["Day"]}`))
	if e != nil {
		t.Fatal(e)
	}
	r, e := OpenComponentPackage(b)
	if e != nil || r.Detail.Manifest.Kind != "table" {
		t.Fatal(e)
	}
}
func TestSBARejectsProviderInsideWindow(t *testing.T) {
	// Unknown required behavior must not silently get ignored; namespaced
	// optional metadata belongs under extensions instead.
	b := sampleBundle(t)
	buf, _ := PackSBA(b)
	z, _ := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	f := fstest.MapFS{}
	for _, v := range z.File {
		r, _ := v.Open()
		raw, _ := io.ReadAll(r)
		r.Close()
		f[v.Name] = &fstest.MapFile{Data: raw}
	}
	var m map[string]any
	raw, _ := fs.ReadFile(f, sba.ModelFile)
	if e := json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	m["windows"].(map[string]any)["home"].(map[string]any)["provider"] = map[string]any{"entry": "other.js"}
	f[sba.ModelFile].Data, _ = json.Marshal(m)
	if _, e := ReadSBADir(f); e == nil {
		t.Fatal("accepted two providers")
	}
}
