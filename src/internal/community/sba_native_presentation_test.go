package community

import (
	"slices"
	"testing"
)

func TestSBANativeDeclaredPresentationUsesMetadataOnly(t *testing.T) {
	b := nativeBundle(t, "bar", "<bar>source stays opaque</bar>")
	c, e := AdaptSource(b.Detail.Manifest, b.Detail.Source)
	if e != nil {
		t.Fatal(e)
	}
	c.Manifest.Presentation = &SBAPresentation{Windows: []string{"detail", "menuBar", "panel"}, DetailLayout: "split"}
	b.Detail.SBA = c
	raw, e := PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	out, e := ReadPackagePresentation(raw, false)
	if e != nil {
		t.Fatal(e)
	}
	l := out.Detail.SBA.Listing()
	if l.ViewPolicy != "native" || !slices.Equal(l.Windows, []string{"menuBar", "panel", "detail"}) || l.DetailLayout != "split" || out.Detail.SBA.ProviderSource != "" {
		t.Fatalf("bad native listing: %+v", l)
	}
	c.Manifest.Presentation.Windows = []string{"panel"}
	if _, e := PackSBA(b); e == nil {
		t.Fatal("declared detail layout without detail")
	}
	c.Manifest.Presentation = &SBAPresentation{Windows: []string{"panel", "panel"}}
	if _, e := PackSBA(b); e == nil {
		t.Fatal("duplicate declaration")
	}
}
