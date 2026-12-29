package community

import (
	"archive/zip"
	"bytes"
	"io"
	"slices"
	"testing"
)

func TestSBAPresentationWithoutReadingRuntime(t *testing.T) {
	b := sampleBundle(t)
	raw, e := PackSBA(b)
	if e != nil {
		t.Fatal(e)
	}
	l, e := ReadPackagePresentation(raw, false)
	if e != nil {
		t.Fatal(e)
	}
	if l.Detail.SBA == nil || l.Detail.SBA.ProviderSource != "" || l.Detail.Source != "" || l.Detail.Readme != "" || l.PreviewLight != nil || l.PreviewDark != nil {
		t.Fatal("listing unnecessarily opened payload")
	}
	out, e := ReadPackagePresentation(raw, true)
	if e != nil || !bytes.Equal(b.PreviewDark, out.PreviewDark) || !bytes.Equal(b.PreviewLight, out.PreviewLight) {
		t.Fatal("catalog images", e)
	}
	if !slices.Equal(out.Detail.SBA.Listing().Windows, b.Detail.SBA.Listing().Windows) {
		t.Fatal("wrong catalog metadata")
	}
	// An intentionally incomplete publisher workspace may still have a public
	// listing. It must never install; listing is not a claim of installability.
	z, _ := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	var buff bytes.Buffer
	w := zip.NewWriter(&buff)
	for _, f := range z.File {
		if f.Name != b.Detail.SBA.Definition.Provider.Entry {
			r, _ := f.Open()
			wf, _ := w.Create(f.Name)
			_, _ = io.Copy(wf, r)
			_ = r.Close()
		}
	}
	_ = w.Close()
	if _, e = ReadPackagePresentation(buff.Bytes(), false); e != nil {
		t.Fatalf("metadata required provider: %v", e)
	}
	if _, e = OpenComponentPackage(buff.Bytes()); e == nil {
		t.Fatal("incomplete component would install")
	}
}

func TestSBACatalogAndInstallAgreeOnArchivePaths(t *testing.T) {
	raw, err := PackSBA(sampleBundle(t))
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	for _, extra := range []string{"", "model.js", "dir/../model.js", "a\\b", "manifest.json"} {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		for _, f := range z.File {
			entry := *f
			entry.Name = "release/" + f.Name
			if err := w.Copy(&entry); err != nil {
				t.Fatal(err)
			}
		}
		if extra != "" {
			if _, err := w.Create("release/" + extra); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		_, catalogErr := ReadPackagePresentation(buf.Bytes(), true)
		_, installErr := OpenComponentPackage(buf.Bytes())
		if (catalogErr != nil) != (extra != "") || (installErr != nil) != (extra != "") {
			t.Errorf("extra %q: catalog=%v, install=%v", extra, catalogErr, installErr)
		}
	}
}
